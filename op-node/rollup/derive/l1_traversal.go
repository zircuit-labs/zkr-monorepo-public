package derive

import (
	"context"
	"errors"
	"fmt"
	"io"

	l1ethereum "github.com/ethereum/go-ethereum"
	l1types "github.com/ethereum/go-ethereum/core/types"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/log"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/retry"
)

// L1 Traversal fetches the next L1 block and exposes it through the progress API

type L1BlockRefByNumberFetcher interface {
	L1BlockRefByNumber(context.Context, uint64) (eth.L1BlockRef, error)
	FetchReceipts(ctx context.Context, blockHash common.Hash) (eth.BlockInfo, l1types.Receipts, error)
}

type L1Traversal struct {
	block     eth.L1BlockRef
	done      bool
	l1Blocks  L1BlockRefByNumberFetcher
	log       log.Logger
	sysCfg    eth.SystemConfig
	cfg       *rollup.Config
	ccRequest *rollup.CrisisControlParams
}

var _ ResettableStage = (*L1Traversal)(nil)

func NewL1Traversal(log log.Logger, cfg *rollup.Config, l1Blocks L1BlockRefByNumberFetcher) *L1Traversal {
	return &L1Traversal{
		log:      log,
		l1Blocks: l1Blocks,
		cfg:      cfg,
	}
}

func (l1t *L1Traversal) Origin() eth.L1BlockRef {
	return l1t.block
}

// NextL1Block returns the next block. It does not advance, but it can only be
// called once before returning io.EOF
func (l1t *L1Traversal) NextL1Block(_ context.Context) (eth.L1BlockRef, error) {
	if !l1t.done {
		l1t.done = true
		return l1t.block, nil
	} else {
		return eth.L1BlockRef{}, io.EOF
	}
}

// AdvanceL1Block advances the internal state of L1 Traversal
func (l1t *L1Traversal) AdvanceL1Block(ctx context.Context) error {
	origin := l1t.block
	nextL1Origin, err := l1t.l1Blocks.L1BlockRefByNumber(ctx, origin.Number+1)
	if errors.Is(err, l1ethereum.NotFound) {
		l1t.log.Debug("can't find next L1 block info (yet)", "number", origin.Number+1, "origin", origin)
		return io.EOF
	} else if err != nil {
		return NewTemporaryError(fmt.Errorf("failed to find L1 block info by number, at origin %s next %d: %w", origin, origin.Number+1, err))
	}
	if l1t.block.Hash != nextL1Origin.ParentHash {
		return NewResetError(fmt.Errorf("detected L1 reorg from %s to %s with conflicting parent %s", l1t.block, nextL1Origin, nextL1Origin.ParentID()))
	}

	// Parse L1 receipts of the given block and update the L1 system configuration
	_, receipts, err := l1t.l1Blocks.FetchReceipts(ctx, nextL1Origin.Hash)
	if err != nil {
		return NewTemporaryError(fmt.Errorf("failed to fetch receipts of L1 block %s (parent: %s) for L1 sysCfg update: %w", nextL1Origin, origin, err))
	}
	if err := UpdateSystemConfigWithL1Receipts(&l1t.sysCfg, receipts, l1t.cfg, nextL1Origin.Time); err != nil {
		// if UpdateSystemConfigWithL1Receipts returns an error, it is because one or more of the receipts are malformed or invalid
		// failure to apply is just informational, so we just log the error and continue
		l1t.log.Warn("failed to fully update L1 sysCfg with receipts from block", "block", nextL1Origin, "error", err)
	}

	// append any requests from the current L1 block
	if l1t.ccRequest, err = GetCrisisControlRequestFromReceipts(l1t.log, receipts, l1t.cfg, nextL1Origin.Time); err != nil {
		// there really should not be an error here and if there is, something must be wrong and we stop
		return NewCriticalError(fmt.Errorf("failed to update L1 crisis control requests with receipts from block %s: %w", nextL1Origin, err))
	}

	l1t.block = nextL1Origin
	l1t.done = false

	return nil
}

// Reset sets the internal L1 block to the supplied base.
func (l1t *L1Traversal) Reset(ctx context.Context, base eth.L1BlockRef, cfg eth.SystemConfig) error {
	l1t.block = base
	l1t.done = false
	l1t.sysCfg = cfg
	l1t.ccRequest = nil
	l1t.log.Info("completed reset of derivation pipeline", "origin", base)
	return io.EOF
}

func (l1c *L1Traversal) SystemConfig() eth.SystemConfig {
	return l1c.sysCfg
}

// Checks any pending ccRequest and either removes them if it is invalid or returns it if valid
func (l1c *L1Traversal) GetValidCrisisControlRequest(ctx context.Context, l2Source L2Source) (*rollup.CrisisControlParams, error) {
	safeHead, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L2BlockRef, error) { return l2Source.L2BlockRefByLabel(ctx, eth.Safe) })
	if err != nil {
		return nil, err
	}

	for l1c.ccRequest != nil {
		ccRequest := l1c.ccRequest

		validity, err := GetCrisisControlRequestValidity(ctx, ccRequest, l1c.cfg, l2Source, &safeHead)
		// CrisisControlRequestError means the validity could not be checked due to an error and err will
		// contain information about the error that prevented the check
		if validity == CrisisControlRequestError {
			return nil, err
		}

		if validity == CrisisControlRequestValid {
			// need to fill in the tx hashes before we can remove it so errors don't mean it goes missing
			if err := FillCrisisControlTxHashes(ctx, l1c.l1Blocks, l1c.cfg, ccRequest); err != nil {
				return nil, err
			}
		}

		// only remove it once we checked it without an error
		l1c.ccRequest = nil

		if validity == CrisisControlRequestInvalid {
			l1c.log.Warn("Dropping crisis control request because it is invalid", "l2StartNum", ccRequest.StartNum, "reason", err)
			continue
		}

		// the request is valid
		return ccRequest, nil
	}
	// did not find any valid requests
	return nil, nil
}
