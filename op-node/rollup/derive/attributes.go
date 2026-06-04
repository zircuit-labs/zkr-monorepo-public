package derive

import (
	"context"
	"fmt"
	"math/big"

	l1types "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/common/hexutil"
	"github.com/zircuit-labs/l2-geth/core/types"

	"github.com/zircuit-labs/zkr-monorepo/op-bindings/predeploys"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
)

// L1ReceiptsFetcher fetches L1 header info and receipts for the payload attributes derivation (the info tx and deposits)
type L1ReceiptsFetcher interface {
	InfoByHash(ctx context.Context, hash common.Hash) (eth.BlockInfo, error)
	FetchReceipts(ctx context.Context, blockHash common.Hash) (eth.BlockInfo, l1types.Receipts, error)
}

type SystemConfigL2Fetcher interface {
	SystemConfigByL2Hash(ctx context.Context, hash common.Hash) (eth.SystemConfig, error)
}

// FetchingAttributesBuilder fetches inputs for the building of L2 payload attributes on the fly.
type FetchingAttributesBuilder struct {
	rollupCfg     *rollup.Config
	l1ChainConfig *params.ChainConfig
	l1            L1ReceiptsFetcher
	l2            SystemConfigL2Fetcher
	// whether to skip the L1 origin timestamp check - only for testing purposes
	testSkipL1OriginCheck bool
}

func NewFetchingAttributesBuilder(rollupCfg *rollup.Config, l1ChainConfig *params.ChainConfig, l1 L1ReceiptsFetcher, l2 SystemConfigL2Fetcher) *FetchingAttributesBuilder {
	return &FetchingAttributesBuilder{
		rollupCfg:     rollupCfg,
		l1:            l1,
		l2:            l2,
		l1ChainConfig: l1ChainConfig,
	}
}

// TestSkipL1OriginCheck skips the L1 origin timestamp check for testing purposes.
// Must not be used in production!
func (ba *FetchingAttributesBuilder) TestSkipL1OriginCheck() {
	ba.testSkipL1OriginCheck = true
}

// PreparePayloadAttributes prepares a PayloadAttributes template that is ready to build a L2 block with deposits only, on top of the given l2Parent, with the given epoch as L1 origin.
// The template defaults to NoTxPool=true, and no sequencer transactions: the caller has to modify the template to add transactions,
// by setting NoTxPool=false as sequencer, or by appending batch transactions as verifier.
// The severity of the error is returned; a crit=false error means there was a temporary issue, like a failed RPC or time-out.
// A crit=true error means the input arguments are inconsistent or invalid.
func (ba *FetchingAttributesBuilder) PreparePayloadAttributes(ctx context.Context, l2Parent eth.L2BlockRef, epoch eth.BlockID, exclusions *types.Bitmap) (attrs *eth.PayloadAttributes, err error) {
	var l1Info eth.BlockInfo
	var depositTxs []hexutil.Bytes
	var seqNumber uint64

	sysConfig, err := ba.l2.SystemConfigByL2Hash(ctx, l2Parent.Hash)
	if err != nil {
		return nil, NewTemporaryError(fmt.Errorf("failed to retrieve L2 parent block: %w", err))
	}

	nextL2Time := l2Parent.Time + ba.rollupCfg.BlockTime

	l1OriginChanged := l2Parent.L1Origin.Number != epoch.Number
	// If the L1 origin changed in this block, then we are in the first block of the epoch. In this
	// case we need to fetch all transaction receipts from the L1 origin block so we can scan for
	// user deposits.
	if l1OriginChanged {
		info, receipts, err := ba.l1.FetchReceipts(ctx, epoch.Hash)
		if err != nil {
			return nil, NewTemporaryError(fmt.Errorf("failed to fetch L1 block info and receipts: %w", err))
		}
		if l2Parent.L1Origin.Hash != info.ParentHash() {
			return nil, NewResetError(
				fmt.Errorf("cannot create new block with L1 origin %s (parent %s) on top of L1 origin %s",
					epoch, info.ParentHash(), l2Parent.L1Origin))
		}

		deposits, err := DeriveDeposits(receipts, ba.rollupCfg.DepositContractAddress, exclusions)
		if err != nil {
			// deposits may never be ignored. Failing to process them is a critical error.
			return nil, NewCriticalError(fmt.Errorf("failed to derive some deposits: %w", err))
		}
		// errors from UpdateSystemConfigWithL1Receipts are ignored as they represent malformed or invalid updates
		// and there is no recovery mechanism for malformed updates, we must process past them.
		_ = UpdateSystemConfigWithL1Receipts(&sysConfig, receipts, ba.rollupCfg, info.Time())

		l1Info = info
		depositTxs = deposits
		seqNumber = 0
	} else {
		if l2Parent.L1Origin.Hash != epoch.Hash {
			return nil, NewResetError(fmt.Errorf("cannot create new block with L1 origin %s in conflict with L1 origin %s", epoch, l2Parent.L1Origin))
		}
		info, err := ba.l1.InfoByHash(ctx, epoch.Hash)
		if err != nil {
			return nil, NewTemporaryError(fmt.Errorf("failed to fetch L1 block info: %w", err))
		}
		l1Info = info
		depositTxs = nil
		seqNumber = l2Parent.SequenceNumber + 1
	}

	// Sanity check the L1 origin was correctly selected to maintain the time invariant between L1 and L2
	if !ba.testSkipL1OriginCheck && nextL2Time < l1Info.Time() {
		return nil, NewResetError(fmt.Errorf("cannot build L2 block on top %s for time %d before L1 origin %s at time %d",
			l2Parent, nextL2Time, eth.ToBlockID(l1Info), l1Info.Time()))
	}

	var upgradeTxs []hexutil.Bytes
	if ba.rollupCfg.IsEcotoneActivationBlock(nextL2Time) {
		upgradeTxs, err = EcotoneNetworkUpgradeTransactions()
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to build ecotone network upgrade txs: %w", err))
		}
	}

	if ba.rollupCfg.IsIsthmusActivationBlock(nextL2Time) {
		isthmus, err := IsthmusNetworkUpgradeTransactions()
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to build isthmus network upgrade txs: %w", err))
		}
		upgradeTxs = append(upgradeTxs, isthmus...)
	}

	if ba.rollupCfg.IsTaurusActivationBlock(nextL2Time) {
		isthmus, err := TaurusNetworkUpgradeTransactions()
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to build taurus network upgrade txs: %w", err))
		}
		upgradeTxs = append(upgradeTxs, isthmus...)
	}

	if ba.rollupCfg.IsFjordActivationBlock(nextL2Time) {
		fjord, err := FjordNetworkUpgradeTransactions()
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to build fjord network upgrade txs: %w", err))
		}
		upgradeTxs = append(upgradeTxs, fjord...)
	}

	if ba.rollupCfg.IsTenrecActivationBlock(nextL2Time) {
		tenrec, err := TenrecNetworkUpgradeTransactions()
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to build tenrec network upgrade txs: %w", err))
		}
		upgradeTxs = append(upgradeTxs, tenrec...)
	}

	txs := make([]hexutil.Bytes, 0, 1+len(depositTxs)+len(upgradeTxs))

	// Post Hyrax activation, we only include a system transaction when the L1 origin changes
	if !ba.rollupCfg.IsHyrax(nextL2Time) || l1OriginChanged {
		l1InfoTx, err := L1InfoDepositBytes(ba.rollupCfg, ba.l1ChainConfig, sysConfig, seqNumber, l1Info, exclusions, nextL2Time)
		if err != nil {
			return nil, NewCriticalError(fmt.Errorf("failed to create l1InfoTx: %w", err))
		}

		txs = append(txs, l1InfoTx)
	}

	txs = append(txs, depositTxs...)
	txs = append(txs, upgradeTxs...)

	var withdrawals *types.Withdrawals
	if ba.rollupCfg.IsCanyon(nextL2Time) {
		withdrawals = &types.Withdrawals{}
	}

	var parentBeaconRoot *common.Hash

	if ba.rollupCfg.IsTenrec(nextL2Time) {
		parentBeaconRoot = l1Info.ParentBeaconRoot()
		if parentBeaconRoot == nil { // default to zero hash if there is no beacon-block-root available
			parentBeaconRoot = new(common.Hash)
		}
	}

	l1BlockInfo, err := L1BlockInfoFromParts(ba.rollupCfg, ba.l1ChainConfig, sysConfig, seqNumber, l1Info, nextL2Time, exclusions)
	if err != nil {
		return nil, fmt.Errorf("failed to create L1 block info: %w", err)
	}

	payloadAttributes := &eth.PayloadAttributes{
		Timestamp:             hexutil.Uint64(nextL2Time),
		PrevRandao:            eth.Bytes32(l1Info.MixDigest()),
		SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
		Transactions:          txs,
		NoTxPool:              true,
		GasLimit:              (*eth.Uint64Quantity)(&sysConfig.GasLimit),
		Withdrawals:           withdrawals,
		ParentBeaconBlockRoot: parentBeaconRoot,
	}

	if !ba.rollupCfg.IsTenrec(nextL2Time) {
		payloadAttributes.L1Info = l1BlockInfo.L1Info
	}

	if ba.rollupCfg.IsHolocene(nextL2Time) {
		payloadAttributes.EIP1559Params = new(eth.Bytes8)
		*payloadAttributes.EIP1559Params = sysConfig.EIP1559Params
	}

	if ba.rollupCfg.IsPrevRandaoDisabling(nextL2Time) {
		// mixHash fix for our prover
		payloadAttributes.PrevRandao = eth.Bytes32(common.BigToHash(big.NewInt(0)))
	}

	if ba.rollupCfg.IsMonoFee(nextL2Time) {
		// MonoFee caps the L2 block gas limit. This must activate at the same point as
		// l2-geth's params.MonoFeeBlock, which is gated separately from prevrandao-disabling:
		// on Garfield testnet MonoFee is one block after prevrandao-disabling, while on
		// mainnet the two coincide. Keeping the gas-limit override on its own MonoFeeTime
		// (rather than prevrandao_disabling_time) is what lets a from-genesis derivation
		// reproduce canonical block 3 (30M, prevRandao zeroed) and block 4 (10M).
		var monoFeeGasLimit uint64 = 10_000_000
		payloadAttributes.GasLimit = (*eth.Uint64Quantity)(&monoFeeGasLimit)
	}

	return payloadAttributes, nil
}
