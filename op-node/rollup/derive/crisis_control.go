package derive

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	l1common "github.com/ethereum/go-ethereum/common"
	l1types "github.com/ethereum/go-ethereum/core/types"
	ethereum "github.com/zircuit-labs/l2-geth"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/l2-geth/log"

	"github.com/hashicorp/go-multierror"
	"github.com/zircuit-labs/zkr-monorepo/op-node/bindings"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/sync"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/retry"
)

type CrisisControlRequestValidity uint8

const (
	// CrisisControlRequestInvalid means the request was deemed invalid
	CrisisControlRequestInvalid = iota
	// CrisisControlRequestError means the validity could not be determined because of an error
	CrisisControlRequestError
	// CrisisControlRequestValid means the request is valid
	CrisisControlRequestValid
)

type CrisisControlL1Fetcher interface {
	FetchReceipts(ctx context.Context, blockHash common.Hash) (eth.BlockInfo, l1types.Receipts, error)
}

// StartCrisisControlEvent signals ...
type StartCrisisControlEvent struct {
	CrisisControl
}

func (ev StartCrisisControlEvent) String() string {
	return "start-crisis-control"
}

// This should only return crisis control params if the node is currently undergoing a crisis control action.
// If we are inside a crisis control interval without an ongoing crisis control, we will not have the end block and the valid check will fail.
// If we are past the interval, the CrisisControlRequestValidity call would return valid, however we will return earlier already since we are past the interval
func GetActiveCrisisControlRequest(ctx context.Context, currentBlock eth.L2BlockRef, cfg *rollup.Config, l2Source sync.L2Chain, l1Source L1Fetcher, logger log.Logger) (*rollup.CrisisControlParams, error) {
	if !cfg.IsTaurus(currentBlock.Time) {
		return nil, nil
	}

	var ccRegistry *bindings.CrisisControlRegistryCaller
	var result error
	if ccRegistry, result = bindings.NewCrisisControlRegistryCaller(l1common.Address(cfg.CrisisControlRegistryContractAddress), l1Source); result != nil {
		result = multierror.Append(result, fmt.Errorf("unable to construct new crisis control registry filter with address %v", cfg.CrisisControlRegistryContractAddress))
		return nil, result
	}

	numEntries, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (*big.Int, error) {
		return ccRegistry.NumEntries(nil)
	})
	if err != nil {
		return nil, err
	}

	// go through each index from the back
	for i := numEntries.Int64() - 1; i >= 0; i-- {
		rawEntry, err := ccRegistry.GetEntry(nil, big.NewInt(i))
		if err != nil {
			return nil, err
		}

		// create an entry without the transaction hashes first since we don't need them to
		// check if a request is valid
		entry := rollup.CrisisControlParamsFromEntry(rawEntry)

		// we are already past this entry. Since we iterate over the entries from the back,
		// we know we are done already. The last modified block is entry.EndNum, so if
		// this is reached, it does not require any special derivation rules
		if currentBlock.Number >= entry.EndNum {
			return nil, nil
		}

		// if we're not inside the interval or right before, this entry definitely doesn't apply
		if currentBlock.Number != entry.StartNum-1 && !entry.IsInsideInterval(currentBlock.Number) {
			continue
		}

		// this checks that we have the L2 block with the request end hash, so if we are inside the
		// interval but have not reached the end block yet, it will return invalid and then is checked
		// once we derive from L1 and parse the receipts
		validity, err := GetCrisisControlRequestValidity(ctx, &entry, cfg, l2Source, nil)
		switch validity {
		case CrisisControlRequestError:
			return nil, err
		case CrisisControlRequestInvalid:
			logger.Warn("GetActiveCrisisControlRequest found invalid request", "err", err)
			continue
		case CrisisControlRequestValid:
			// valid
		}

		// the entry is valid, we need to fetch the transaction hashes by fetching the receipts for that entry
		l1Block, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L1BlockRef, error) {
			return l1Source.L1BlockRefByNumber(ctx, rawEntry.BlockNumber)
		})
		if err != nil {
			return nil, err
		}
		_, receipts, err := l1Source.FetchReceipts(ctx, l1Block.Hash)
		if err != nil {
			return nil, err
		}

		params, err := CrisisControlRequestFromReceipts(receipts, cfg)
		if err != nil {
			return nil, err
		}

		if params == nil {
			logger.Warn("GetActiveCrisisControlRequest could not find receipt from entry", "l1_block_num", rawEntry.BlockNumber)
			continue
		}

		// check validity again to ensure the smart contract calls actually returned good data and it matches the entry
		// we built from the receipts
		validity, err = GetCrisisControlRequestValidity(ctx, params, cfg, l2Source, nil)
		switch validity {
		case CrisisControlRequestError:
			return nil, err
		case CrisisControlRequestInvalid:
			logger.Warn("GetActiveCrisisControlRequest found invalid request", "err", err)
			continue
		case CrisisControlRequestValid:
			// valid
		}

		// fill in tx hashes
		if err := FillCrisisControlTxHashes(ctx, l1Source, cfg, params); err != nil {
			return nil, err
		}

		return params, nil
	}

	return nil, nil
}

// Parse receipts to get the crisis control request if there is any in this block.
// The smart contract enforces that there can only be a single request per block, so `receipts` should be from a single block as well.
func CrisisControlRequestFromReceipts(receipts l1types.Receipts, cfg *rollup.Config) (*rollup.CrisisControlParams, error) {
	var ccRegistry *bindings.CrisisControlRegistryFilterer
	var result error
	if ccRegistry, result = bindings.NewCrisisControlRegistryFilterer(l1common.Address(cfg.CrisisControlRegistryContractAddress), nil); result != nil {
		result = multierror.Append(result, fmt.Errorf("unable to construct new crisis control registry filter with address %v", cfg.CrisisControlRegistryContractAddress))
		return nil, result
	}

	for _, rec := range receipts {
		if rec.Status != types.ReceiptStatusSuccessful {
			continue
		}
		for _, receiptLog := range rec.Logs {
			// this check is required since the filterer weirdly enough does not ensure this
			if receiptLog.Address != l1common.Address(cfg.CrisisControlRegistryContractAddress) {
				continue
			}
			if cc, err := ccRegistry.ParseNewCrisisControl(*receiptLog); err == nil {
				ccRequest := rollup.CrisisControlParamsFromEntry(cc.Entry)
				return &ccRequest, nil
			}
		}
	}
	return nil, nil
}

func GetCrisisControlRequestFromReceipts(logger log.Logger, receipts l1types.Receipts, cfg *rollup.Config, l1Time uint64) (*rollup.CrisisControlParams, error) {
	if !cfg.IsTaurus(l1Time) {
		return nil, nil
	}
	request, err := CrisisControlRequestFromReceipts(receipts, cfg)
	if err != nil {
		return nil, err
	}

	if request != nil {
		logger.Info("Got new crisis control",
			"startNum", request.StartNum,
			"startHash", request.StartHash,
			"endNum", request.EndNum,
			"endHash", request.EndHash,
			"len(txs)", len(request.FilteredTxs),
			"txhash_l1blocknumbers", request.TxHashL1BlockNumbers,
		)
	}

	return request, nil
}

// checks that a crisis control request is valid for the current l2 by performing some general sanity checks on the data and
// ensuring that the `l2Source` has the start and end blocks at the specified block numbers.
// If this function returns
//   - CrisisControlRequestInvalid, the error contains more information about why it was deemed invalid.
//   - CrisisControlRequestValid, the error must be nil
//   - CrisisControlRequestError, the validity could not be checked due to the returned error
//
// this does not check that the blocks are part of the canonical chain to allow checking cc requests during
// an ongoing crisis control, e.g. if op-node restarts/crashes during a crisis control
// `safeHead` must be supplied if checking a request from receipts to ensure that the request only includes at least
// "safe" blocks, i.e. ones that can be derived from L1. This is deterministic for the derivation since we parse
// the receipts after L1 traversal, which means all batches prior to the block that contains the cc request
// receipt have already been processed by the node.
// ccRequest.FilteredTxs should only be used for determining validity if the code calling this function is
// updated to add them before the call.
func GetCrisisControlRequestValidity(ctx context.Context, ccRequest *rollup.CrisisControlParams, cfg *rollup.Config, l2Source sync.L2Chain, safeHead *eth.L2BlockRef) (CrisisControlRequestValidity, error) {
	// don't allow genesis modifications
	if ccRequest.StartNum == 0 {
		return CrisisControlRequestInvalid, errors.New("StartNum is zero")
	}

	// start must come before end + start and end cannot be the same
	if ccRequest.StartNum >= ccRequest.EndNum {
		return CrisisControlRequestInvalid, errors.New("StartNum >= EndNum")
	}

	// the request MUST NOT exceed the safe head to be valid
	if safeHead != nil && safeHead.Number < ccRequest.EndNum {
		return CrisisControlRequestInvalid, fmt.Errorf("safeHead.Number %v < request.EndNum %v", safeHead.Number, ccRequest.EndNum)
	}

	// there MUST be entries for the tx hashes
	if len(ccRequest.TxHashL1BlockNumbers) == 0 {
		return CrisisControlRequestInvalid, errors.New("TxHashL1BlockNumbers empty")
	}

	// all of them must be ascending
	for i := 0; i < len(ccRequest.TxHashL1BlockNumbers)-1; i++ {
		if ccRequest.TxHashL1BlockNumbers[i] > ccRequest.TxHashL1BlockNumbers[i+1] {
			return CrisisControlRequestInvalid, fmt.Errorf("tx hash l1 block numbers not ascending block[%d] > block[%d] (%d > %d)",
				i, i+1, ccRequest.TxHashL1BlockNumbers[i], ccRequest.TxHashL1BlockNumbers[i+1])
		}
	}

	// check if we have the L2 block by hash at all and whether it matches the block number.
	// this might retrieve non-canonical blocks but that is by design to also recognize valid
	// requests if the node was restarted during a crisis control (since the blocks will still exist)
	checkBlocks := func(hash common.Hash, blockNumber uint64) (CrisisControlRequestValidity, error) {
		l2Block, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L2BlockRef, error) { return l2Source.L2BlockRefByHash(ctx, hash) })
		if err != nil {
			// not found means the hash does not exist, so it's invalid, e.g. due to a typo
			if errors.Is(err, ethereum.NotFound) {
				return CrisisControlRequestInvalid, fmt.Errorf("block with hash %v not found", hash)
			}
			return CrisisControlRequestError, err
		}
		// make sure the number matches the hash
		if l2Block.Number != blockNumber {
			return CrisisControlRequestInvalid, fmt.Errorf("L2 block with hash %v has number %v, expected %v", hash, l2Block.Number, blockNumber)
		}
		// ensure that the fork is active for the block range
		if !cfg.IsTaurus(l2Block.Time) {
			return CrisisControlRequestInvalid, fmt.Errorf("L2 block before fork activation: %v", l2Block.Hash)
		}
		return CrisisControlRequestValid, nil
	}

	if valid, err := checkBlocks(ccRequest.StartHash, ccRequest.StartNum); valid != CrisisControlRequestValid {
		return valid, err
	}
	if valid, err := checkBlocks(ccRequest.EndHash, ccRequest.EndNum); valid != CrisisControlRequestValid {
		return valid, err
	}

	return CrisisControlRequestValid, nil
}

func FillCrisisControlTxHashes(ctx context.Context, l1Fetcher L1BlockRefByNumberFetcher, cfg *rollup.Config, ccRequest *rollup.CrisisControlParams) error {
	var ccRegistry *bindings.CrisisControlRegistryFilterer
	var result error
	if ccRegistry, result = bindings.NewCrisisControlRegistryFilterer(l1common.Address(cfg.CrisisControlRegistryContractAddress), nil); result != nil {
		result = multierror.Append(result, fmt.Errorf("unable to construct new crisis control registry filter with address %v", cfg.CrisisControlRegistryContractAddress))
		return result
	}

	for curIdx, l1BlockNum := range ccRequest.TxHashL1BlockNumbers {
		// fetch block ref first to get a hash
		blockHash, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L1BlockRef, error) {
			return l1Fetcher.L1BlockRefByNumber(ctx, l1BlockNum)
		})
		if err != nil {
			return err
		}
		receipts, err := retry.Do(ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (l1types.Receipts, error) {
			_, receipts, err := l1Fetcher.FetchReceipts(ctx, blockHash.Hash)
			return receipts, err
		})
		if err != nil {
			return err
		}

		findTxHashForIndex := func() [][32]byte {
			for _, rec := range receipts {
				if rec.Status != types.ReceiptStatusSuccessful {
					continue
				}
				for _, receiptLog := range rec.Logs {
					// this check is required since the filterer weirdly enough does not ensure this
					if receiptLog.Address != l1common.Address(cfg.CrisisControlRegistryContractAddress) {
						continue
					}
					if hashes, err := ccRegistry.ParseTxHashes(*receiptLog); err == nil {
						if int(hashes.Index.Uint64()) == curIdx {
							return hashes.TxHashes
						}
					}
				}
			}
			return nil
		}

		txHashes := findTxHashForIndex()
		if txHashes == nil {
			return fmt.Errorf("could not find TxHashes receipt for block %d with index %d", l1BlockNum, curIdx)
		}
		for _, txHash := range txHashes {
			ccRequest.FilteredTxs[txHash] = struct{}{}
		}
	}
	return nil
}

func FindOldBlockHeaders(ctx context.Context, l2 sync.L2Chain, logger log.Logger, ccParams rollup.CrisisControlParams) ([]eth.L2BlockRef, error) {
	// if we get start=5, end=10, we need the 7 blocks 4, 5, 6, 7, 8, 9, 10
	// end - start + 2 = 10 - 5 + 2 = 7
	size := ccParams.EndNum - ccParams.StartNum + 2
	blocks := make([]eth.L2BlockRef, size)

	curHash := ccParams.EndHash
	// iterate over all of the block numbers from the back to follow the chain
	for blockNum := ccParams.EndNum; blockNum >= (ccParams.StartNum - 1); blockNum-- {
		block, err := l2.L2BlockRefByHash(ctx, curHash)
		if err != nil {
			return nil, err
		}
		// sanity check
		if block.Number != blockNum {
			return nil, NewCriticalError(errors.New("unexpected block number"))
		}
		// we start adding them from the back
		idx := size - 1 - (ccParams.EndNum - blockNum)
		blocks[idx] = block
		curHash = block.ParentHash
	}

	return blocks, nil
}
