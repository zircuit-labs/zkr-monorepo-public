package derive

import (
	"context"
	"math/big"
	"math/rand"
	"testing"

	"github.com/ethereum/go-ethereum/params"
	"github.com/stretchr/testify/require"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/l2-geth/log"
	"go.uber.org/mock/gomock"

	"github.com/zircuit-labs/zkr-monorepo/op-bindings/predeploys"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testlog"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testutils"
)

func createEmptyTransactions(n int) ([]eth.Data, []common.Hash) {
	var (
		txs      []eth.Data
		txHashes []common.Hash
		signer   = types.HomesteadSigner{}
	)

	for i := range n {
		tx, err := types.NewTransaction(
			uint64(i),
			common.HexToAddress("095e7baea6a6c7c4c2dfeb977efac326af552d87"),
			big.NewInt(0), 0, big.NewInt(0),
			nil,
		).WithSignature(
			signer,
			common.Hex2Bytes("98ff921201554726367d2be8c804a7ff89ccf285ebc57dff8ae4c44b9c19ac4a8887321be575c8095f789dd4c743dfe42c1820f9231f98a962b210e3ac2452a301"),
		)
		if err != nil {
			panic(err)
		}
		txB, err := tx.MarshalBinary()
		if err != nil {
			panic(err)
		}
		txs = append(txs, txB)
		txHashes = append(txHashes, tx.Hash())
	}
	return txs, txHashes
}

// TestAttributesQueue checks that it properly uses the PreparePayloadAttributes function
// (which is well tested) and that it properly sets NoTxPool and adds in the candidate
// transactions.
func TestAttributesQueue(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// test config, only init the necessary fields
	cfg := &rollup.Config{
		BlockTime:              2,
		L1ChainID:              big.NewInt(101),
		L2ChainID:              big.NewInt(102),
		DepositContractAddress: common.Address{0xbb},
		L1SystemConfigAddress:  common.Address{0xcc},
	}
	rng := rand.New(rand.NewSource(1234))
	l1Info := testutils.RandomBlockInfo(rng)

	l1Fetcher := testutils.NewMockL1Reader(ctrl)
	l1Fetcher.EXPECT().
		InfoByHash(gomock.Any(), l1Info.InfoHash).
		Return(l1Info, nil).
		Times(2)

	safeHead := testutils.RandomL2BlockRef(rng)
	safeHead.L1Origin = l1Info.ID()
	safeHead.Time = l1Info.InfoTime

	batch := SingularBatch{
		ParentHash:   safeHead.Hash,
		EpochNum:     rollup.Epoch(l1Info.InfoNum),
		EpochHash:    l1Info.InfoHash,
		Timestamp:    safeHead.Time + cfg.BlockTime,
		Transactions: []eth.Data{eth.Data("foobar"), eth.Data("example")},
	}

	parentL1Cfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
		GasLimit:    1234,
	}
	expectedL1Cfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
		GasLimit:    1234,
	}

	l2Fetcher := &testutils.MockL2Client{}
	l2Fetcher.ExpectSystemConfigByL2Hash(safeHead.Hash, parentL1Cfg, nil)

	rollupCfg := rollup.Config{}
	l1InfoTx, err := L1InfoDepositBytes(&rollupCfg, params.MergedTestChainConfig, expectedL1Cfg, safeHead.SequenceNumber+1, l1Info, nil, 0)
	require.NoError(t, err)
	l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, params.MergedTestChainConfig, expectedL1Cfg, safeHead.SequenceNumber+1, l1Info, safeHead.Time+cfg.BlockTime, nil)
	require.NoError(t, err)

	attrs := eth.PayloadAttributes{
		Timestamp:             eth.Uint64Quantity(safeHead.Time + cfg.BlockTime),
		PrevRandao:            eth.Bytes32(l1Info.InfoMixDigest),
		SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
		Transactions:          []eth.Data{l1InfoTx, eth.Data("foobar"), eth.Data("example")},
		NoTxPool:              true,
		GasLimit:              (*eth.Uint64Quantity)(&expectedL1Cfg.GasLimit),
		L1Info:                l1BlockInfo.L1Info,
	}
	attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l2Fetcher)

	aq := NewAttributesQueue(testlog.Logger(t, log.LevelError), cfg, attrBuilder, nil)

	actual, err := aq.createNextAttributes(context.Background(), &batch, safeHead, nil)

	require.NoError(t, err)
	require.Equal(t, attrs, *actual)

	l2Fetcher.ExpectSystemConfigByL2Hash(safeHead.Hash, parentL1Cfg, nil)

	attrs = eth.PayloadAttributes{
		Timestamp:             eth.Uint64Quantity(safeHead.Time + cfg.BlockTime),
		PrevRandao:            eth.Bytes32(l1Info.InfoMixDigest),
		SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
		Transactions:          []eth.Data{eth.Data("foobar"), eth.Data("example")},
		NoTxPool:              true,
		GasLimit:              (*eth.Uint64Quantity)(&expectedL1Cfg.GasLimit),
		L1Info:                l1BlockInfo.L1Info,
	}

	cfg.HyraxTime = new(uint64)
	attrBuilder = NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l2Fetcher)

	aq = NewAttributesQueue(testlog.Logger(t, log.LevelError), cfg, attrBuilder, nil)

	actual, err = aq.createNextAttributes(context.Background(), &batch, safeHead, nil)

	require.NoError(t, err)
	require.Equal(t, attrs, *actual)
}

func TestAttributesQueueWithCrisisControl(t *testing.T) {
	// test config, only init the necessary fields
	cfg := &rollup.Config{
		BlockTime:              2,
		L1ChainID:              big.NewInt(101),
		L2ChainID:              big.NewInt(102),
		DepositContractAddress: common.Address{0xbb},
		L1SystemConfigAddress:  common.Address{0xcc},
		HyraxTime:              new(uint64),
	}
	rng := rand.New(rand.NewSource(1234))
	l1Info := testutils.RandomBlockInfo(rng)

	safeHead := testutils.RandomL2BlockRef(rng)
	safeHead.L1Origin = l1Info.ID()
	safeHead.Time = l1Info.InfoTime
	txs, txHashes := createEmptyTransactions(2)
	batch := SingularBatch{
		ParentHash:   safeHead.Hash,
		EpochNum:     rollup.Epoch(l1Info.InfoNum),
		EpochHash:    l1Info.InfoHash,
		Timestamp:    safeHead.Time + cfg.BlockTime,
		Transactions: txs,
	}

	parentL1Cfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
		GasLimit:    1234,
	}
	expectedL1Cfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
		GasLimit:    1234,
	}
	l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, params.MergedTestChainConfig, expectedL1Cfg, safeHead.SequenceNumber+1, l1Info, safeHead.Time+cfg.BlockTime, nil)
	require.NoError(t, err)

	tests := []struct {
		name          string
		crisisControl *CrisisControl
		result        eth.PayloadAttributes
		wantErr       bool
	}{
		{
			name:          "No crisis control",
			crisisControl: nil,
			result: eth.PayloadAttributes{
				Timestamp:             eth.Uint64Quantity(safeHead.Time + cfg.BlockTime),
				PrevRandao:            eth.Bytes32(l1Info.InfoMixDigest),
				SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
				Transactions:          txs,
				NoTxPool:              true,
				GasLimit:              (*eth.Uint64Quantity)(&expectedL1Cfg.GasLimit),
				L1Info:                l1BlockInfo.L1Info,
			},
			wantErr: false,
		},
		{
			name: "With valid crisis control",
			crisisControl: &CrisisControl{
				OldBlocks: []eth.L2BlockRef{
					{}, safeHead,
				},
				Params: rollup.CrisisControlParams{
					StartNum: safeHead.Number,
					EndNum:   safeHead.Number + 100,
					FilteredTxs: map[common.Hash]struct{}{
						txHashes[0]: {}, // adding first tx in the crisis control request
					},
				},
			},
			result: eth.PayloadAttributes{
				Timestamp:             eth.Uint64Quantity(safeHead.Time + cfg.BlockTime),
				PrevRandao:            eth.Bytes32(l1Info.InfoMixDigest),
				SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
				Transactions:          []eth.Data{txs[1]},
				NoTxPool:              true,
				GasLimit:              (*eth.Uint64Quantity)(&expectedL1Cfg.GasLimit),
				L1Info:                l1BlockInfo.L1Info,
			},
			wantErr: false,
		},
		{
			name: "With safeHead not in the crisis control bound",
			crisisControl: &CrisisControl{
				OldBlocks: []eth.L2BlockRef{
					{}, safeHead,
				},
				Params: rollup.CrisisControlParams{
					StartNum: safeHead.Number + 10,
					EndNum:   safeHead.Number + 100,
					FilteredTxs: map[common.Hash]struct{}{
						txHashes[0]: {}, // adding first tx in the crisis control request
					},
				},
			},
			result: eth.PayloadAttributes{
				Timestamp:             eth.Uint64Quantity(safeHead.Time + cfg.BlockTime),
				PrevRandao:            eth.Bytes32(l1Info.InfoMixDigest),
				SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
				Transactions:          txs,
				NoTxPool:              true,
				GasLimit:              (*eth.Uint64Quantity)(&expectedL1Cfg.GasLimit),
				L1Info:                l1BlockInfo.L1Info,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Logf("Testing %s", tt.name)
		l1Fetcher := &testutils.MockL1Source{}
		l1Fetcher.ExpectInfoByHash(l1Info.InfoHash, l1Info, nil)
		l2Fetcher := &testutils.MockL2Client{}
		l2Fetcher.ExpectSystemConfigByL2Hash(safeHead.Hash, parentL1Cfg, nil)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l2Fetcher)
		aq := NewAttributesQueue(testlog.Logger(t, log.LevelError), cfg, attrBuilder, nil)
		actual, err := aq.createNextAttributes(context.Background(), &batch, safeHead, tt.crisisControl)
		if tt.wantErr {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.result, *actual)
		}
		l1Fetcher.AssertExpectations(t)
	}
}
