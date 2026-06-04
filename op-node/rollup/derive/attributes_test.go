package derive

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"testing"

	l1common "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/params"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"

	"github.com/zircuit-labs/zkr-monorepo/op-bindings/predeploys"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testutils"
)

func TestPreparePayloadAttributes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	l1Fetcher := testutils.NewMockL1Reader(ctrl)

	// test sysCfg, only init the necessary fields
	cfg := &rollup.Config{
		BlockTime:              2,
		L1ChainID:              big.NewInt(101),
		L2ChainID:              big.NewInt(102),
		DepositContractAddress: common.Address{0xbb},
		L1SystemConfigAddress:  common.Address{0xcc},
	}

	testSysCfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
	}

	t.Run("inconsistent next height origin", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoNum = l2Parent.L1Origin.Number + 1
		epoch := l1Info.ID()
		l1Fetcher.EXPECT().
			FetchReceipts(gomock.Any(), epoch.Hash).
			Return(l1Info, nil, nil).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		_, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NotNil(t, err, "inconsistent L1 origin error expected")
		require.ErrorIs(t, err, ErrReset, "inconsistent L1 origin transition must be handled like a critical error with reorg")
	})
	t.Run("inconsistent equal height origin", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoNum = l2Parent.L1Origin.Number
		epoch := l1Info.ID()
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		_, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NotNil(t, err, "inconsistent L1 origin error expected")
		require.ErrorIs(t, err, ErrReset, "inconsistent L1 origin transition must be handled like a critical error with reorg")
	})
	t.Run("rpc fail Fetch", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		epoch := l2Parent.L1Origin
		epoch.Number += 1
		mockRPCErr := errors.New("mock rpc error")
		l1Fetcher.EXPECT().
			FetchReceipts(gomock.Any(), epoch.Hash).
			Return(nil, nil, mockRPCErr).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		_, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.ErrorIs(t, err, mockRPCErr, "mock rpc error expected")
		require.ErrorIs(t, err, ErrTemporary, "rpc errors should not be critical, it is not necessary to reorg")
	})
	t.Run("rpc fail InfoByHash", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		epoch := l2Parent.L1Origin
		mockRPCErr := errors.New("mock rpc error")
		l1Fetcher.EXPECT().
			InfoByHash(gomock.Any(), epoch.Hash).
			Return(nil, mockRPCErr).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		_, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.ErrorIs(t, err, mockRPCErr, "mock rpc error expected")
		require.ErrorIs(t, err, ErrTemporary, "rpc errors should not be critical, it is not necessary to reorg")
	})
	t.Run("next origin without deposits", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoParentHash = l2Parent.L1Origin.Hash
		l1Info.InfoNum = l2Parent.L1Origin.Number + 1
		epoch := l1Info.ID()
		l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, 0, l1Info, nil, 0)
		require.NoError(t, err)
		l1Fetcher.EXPECT().
			FetchReceipts(gomock.Any(), epoch.Hash).
			Return(l1Info, nil, nil).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NoError(t, err)
		require.NotNil(t, attrs)
		require.Nil(t, attrs.EIP1559Params) // should be nil prior to Holocene
		require.Equal(t, l2Parent.Time+cfg.BlockTime, uint64(attrs.Timestamp))
		require.Equal(t, eth.Bytes32(l1Info.InfoMixDigest), attrs.PrevRandao)
		require.Equal(t, predeploys.SequencerFeeVaultAddr, attrs.SuggestedFeeRecipient)
		require.Equal(t, 1, len(attrs.Transactions))
		require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))
		require.True(t, attrs.NoTxPool)
	})
	t.Run("next origin with deposits", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoParentHash = l2Parent.L1Origin.Hash
		l1Info.InfoNum = l2Parent.L1Origin.Number + 1

		receipts, depositTxs, err := makeReceipts(rng, l1common.Hash(l1Info.InfoHash), cfg.DepositContractAddress, []receiptData{
			{goodReceipt: true, DepositLogs: []bool{true, false}},
			{goodReceipt: true, DepositLogs: []bool{true}},
			{goodReceipt: false, DepositLogs: []bool{true}},
			{goodReceipt: false, DepositLogs: []bool{false}},
		})
		require.NoError(t, err)
		usedDepositTxs, err := encodeDeposits(depositTxs)
		require.NoError(t, err)

		epoch := l1Info.ID()
		l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, 0, l1Info, nil, 0)
		require.NoError(t, err)

		l2Txs := append(append(make([]eth.Data, 0), l1InfoTx), usedDepositTxs...)

		l1Fetcher.EXPECT().
			FetchReceipts(gomock.Any(), epoch.Hash).
			Return(l1Info, receipts, nil).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NoError(t, err)
		require.NotNil(t, attrs)
		require.Equal(t, l2Parent.Time+cfg.BlockTime, uint64(attrs.Timestamp))
		require.Equal(t, eth.Bytes32(l1Info.InfoMixDigest), attrs.PrevRandao)
		require.Equal(t, predeploys.SequencerFeeVaultAddr, attrs.SuggestedFeeRecipient)
		require.Equal(t, len(l2Txs), len(attrs.Transactions), "Expected txs to equal l1 info tx + user deposit txs")
		require.Equal(t, l2Txs, attrs.Transactions)
		require.True(t, attrs.NoTxPool)
	})
	t.Run("same origin again", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoHash = l2Parent.L1Origin.Hash
		l1Info.InfoNum = l2Parent.L1Origin.Number

		epoch := l1Info.ID()
		l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, l2Parent.SequenceNumber+1, l1Info, nil, 0)
		require.NoError(t, err)

		l1Fetcher.EXPECT().
			InfoByHash(gomock.Any(), epoch.Hash).
			Return(l1Info, nil).
			Times(1)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NoError(t, err)
		require.NotNil(t, attrs)
		require.Equal(t, l2Parent.Time+cfg.BlockTime, uint64(attrs.Timestamp))
		require.Equal(t, eth.Bytes32(l1Info.InfoMixDigest), attrs.PrevRandao)
		require.Equal(t, predeploys.SequencerFeeVaultAddr, attrs.SuggestedFeeRecipient)
		require.Equal(t, 1, len(attrs.Transactions))
		require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))
		require.True(t, attrs.NoTxPool)
	})

	t.Run("holocene 1559 params", func(t *testing.T) {
		cfgCopy := *cfg // copy, we are making regolith config modifications
		cfg := &cfgCopy
		baseTime := uint64(1000)
		cfg.HoloceneTime = &baseTime

		rng := rand.New(rand.NewSource(1234))
		l1Fetcher := &testutils.MockL1Source{}
		defer l1Fetcher.AssertExpectations(t)
		l2Parent := testutils.RandomL2BlockRef(rng)
		l1CfgFetcher := &testutils.MockL2Client{}
		eip1559Params := eth.Bytes8([]byte{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8})
		testSysCfg := eth.SystemConfig{
			BatcherAddr:   common.Address{42},
			Overhead:      [32]byte{},
			Scalar:        [32]byte{},
			EIP1559Params: eip1559Params,
		}
		l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
		defer l1CfgFetcher.AssertExpectations(t)
		l1Info := testutils.RandomBlockInfo(rng)
		l1Info.InfoParentHash = l2Parent.L1Origin.Hash
		l1Info.InfoNum = l2Parent.L1Origin.Number + 1
		epoch := l1Info.ID()
		l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, 0, l1Info, nil, 0)
		require.NoError(t, err)
		l1Fetcher.ExpectFetchReceipts(epoch.Hash, l1Info, nil, nil)
		attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
		attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
		require.NoError(t, err)
		require.Equal(t, eip1559Params, *attrs.EIP1559Params)
		require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))
	})

	// Test that the payload attributes builder changes the deposit format based on L2-time-based regolith activation
	t.Run("regolith", func(t *testing.T) {
		testCases := []struct {
			name         string
			l1Time       uint64
			l2ParentTime uint64
			regolithTime uint64
			regolith     bool
		}{
			{"exactly", 900, 1000 - cfg.BlockTime, 1000, true},
			{"almost", 900, 1000 - cfg.BlockTime - 1, 1000, false},
			{"inactive", 700, 700, 1000, false},
			{"l1 time before regolith", 1000, 1001, 1001, true},
			{"l1 time way before regolith", 1000, 2000, 2000, true},
			{"l1 time before regoltih and l2 after", 1000, 3000, 2000, true},
		}
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				cfgCopy := *cfg // copy, we are making regolith config modifications
				cfg := &cfgCopy
				rng := rand.New(rand.NewSource(1234))
				l2Parent := testutils.RandomL2BlockRef(rng)
				cfg.RegolithTime = &tc.regolithTime
				l2Parent.Time = tc.l2ParentTime

				l1CfgFetcher := &testutils.MockL2Client{}
				l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
				defer l1CfgFetcher.AssertExpectations(t)

				l1Info := testutils.RandomBlockInfo(rng)
				l1Info.InfoParentHash = l2Parent.L1Origin.Hash
				l1Info.InfoNum = l2Parent.L1Origin.Number + 1
				l1Info.InfoTime = tc.l1Time

				epoch := l1Info.ID()
				time := tc.regolithTime
				if !tc.regolith {
					time--
				}
				l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, 0, l1Info, nil, time)
				require.NoError(t, err)
				l1Fetcher.EXPECT().
					FetchReceipts(gomock.Any(), epoch.Hash).
					Return(l1Info, nil, nil).
					Times(1)
				attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
				attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
				require.NoError(t, err)
				require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))
			})
		}
	})

	t.Run("hyrax", func(t *testing.T) {
		baseTime := uint64(1000)
		t.Run("l1 origin change", func(t *testing.T) {
			cfgCopy := *cfg // copy, we are making regolith config modifications
			cfg := &cfgCopy
			cfg.HyraxTime = &baseTime

			rng := rand.New(rand.NewSource(1234))
			l1Fetcher := &testutils.MockL1Source{}
			defer l1Fetcher.AssertExpectations(t)

			l2Parent := testutils.RandomL2BlockRef(rng)
			l2Parent.Time = baseTime + 1

			l1CfgFetcher := &testutils.MockL2Client{}
			defer l1CfgFetcher.AssertExpectations(t)

			attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)

			l1Info := testutils.RandomBlockInfo(rng)
			l1Info.InfoParentHash = l2Parent.L1Origin.Hash
			l1Info.InfoNum = l2Parent.L1Origin.Number + 1
			l1Info.InfoTime = l2Parent.Time

			epoch := l1Info.ID()

			// New epoch, l1 origin changed and isHyrax
			l1InfoTx, err := L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, 0, l1Info, nil, l2Parent.Time)
			require.NoError(t, err)
			l1Fetcher.ExpectFetchReceipts(epoch.Hash, l1Info, nil, nil)
			l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)

			attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
			require.NoError(t, err)
			require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))

			// Same epoch, l1 origin didn't changed and isHyrax
			epoch.Number = l2Parent.L1Origin.Number
			epoch.Hash = l2Parent.L1Origin.Hash
			l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
			l1Fetcher.ExpectInfoByHash(epoch.Hash, l1Info, nil)
			attrs, err = attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
			require.NoError(t, err)
			require.Equal(t, 0, len(attrs.Transactions))

			// Same epoch, l1 origin didn't changed and not isHyrax
			*cfg.HyraxTime += 100
			l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, testSysCfg, nil)
			l1Fetcher.ExpectInfoByHash(epoch.Hash, l1Info, nil)

			l1InfoTx, err = L1InfoDepositBytes(cfg, params.MergedTestChainConfig, testSysCfg, l2Parent.SequenceNumber+1, l1Info, nil, l2Parent.Time)
			require.NoError(t, err)

			attrs, err = attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
			require.NoError(t, err)
			require.Equal(t, 1, len(attrs.Transactions))
			require.Equal(t, l1InfoTx, []byte(attrs.Transactions[0]))
		})
	})
}

// TestPreparePayloadAttributesMonoFeeGasLimit reproduces the canonical Garfield testnet header
// sequence around the "Garfield" upgrade: prevRandao is zeroed at block 3 while the gas limit
// stays at the 30M system-config value, and the gas limit only drops to 10M at block 4 (MonoFee).
// This exercises the decoupling of the MonoFee gas-limit cap from prevrandao-disabling, which is
// what lets a from-genesis derivation match canonical. Values verified against
// https://garfield-testnet.zircuit.com (block 3 = 30M/prevRandao 0, block 4 = 10M/prevRandao 0).
func TestPreparePayloadAttributesMonoFeeGasLimit(t *testing.T) {
	const (
		blockTime    = uint64(2)
		prevRandaoTs = uint64(1740336485) // genesis+5 -> first applies at block 3 (ts 1740336486)
		monoFeeTs    = uint64(1740336488) // genesis+8 -> first applies at block 4 (ts 1740336488)
		tenrecTs     = uint64(1754920800)
		sysGasLimit  = uint64(30_000_000)
		monoGasLimit = uint64(10_000_000)
	)

	prd, mf, tn := prevRandaoTs, monoFeeTs, tenrecTs
	cfg := &rollup.Config{
		BlockTime:               blockTime,
		L1ChainID:               big.NewInt(101),
		L2ChainID:               big.NewInt(102),
		DepositContractAddress:  common.Address{0xbb},
		L1SystemConfigAddress:   common.Address{0xcc},
		PrevRandaoDisablingTime: &prd,
		MonoFeeTime:             &mf,
		TenrecTime:              &tn,
	}
	sysCfg := eth.SystemConfig{
		BatcherAddr: common.Address{42},
		GasLimit:    sysGasLimit,
	}

	cases := []struct {
		name        string
		blockTs     uint64
		wantGas     uint64
		wantZeroRnd bool
	}{
		{"block2 pre-fork", 1740336484, sysGasLimit, false},
		{"block3 prevrandao only, still 30M", 1740336486, sysGasLimit, true},
		{"block4 monofee gas cap 10M", 1740336488, monoGasLimit, true},
		{"block5 monofee gas cap 10M", 1740336490, monoGasLimit, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			rng := rand.New(rand.NewSource(1234))

			l2Parent := testutils.RandomL2BlockRef(rng)
			l2Parent.Time = tc.blockTs - blockTime

			l1CfgFetcher := &testutils.MockL2Client{}
			l1CfgFetcher.ExpectSystemConfigByL2Hash(l2Parent.Hash, sysCfg, nil)
			defer l1CfgFetcher.AssertExpectations(t)

			l1Info := testutils.RandomBlockInfo(rng)
			l1Info.InfoParentHash = l2Parent.L1Origin.Hash
			l1Info.InfoNum = l2Parent.L1Origin.Number + 1
			l1Info.InfoMixDigest = common.Hash{0x42} // nonzero L1 randao
			epoch := l1Info.ID()

			l1Fetcher := testutils.NewMockL1Reader(ctrl)
			l1Fetcher.EXPECT().
				FetchReceipts(gomock.Any(), epoch.Hash).
				Return(l1Info, nil, nil).
				Times(1)

			attrBuilder := NewFetchingAttributesBuilder(cfg, params.MergedTestChainConfig, l1Fetcher, l1CfgFetcher)
			attrBuilder.TestSkipL1OriginCheck()
			attrs, err := attrBuilder.PreparePayloadAttributes(context.Background(), l2Parent, epoch, nil)
			require.NoError(t, err)
			require.NotNil(t, attrs)

			require.Equal(t, tc.blockTs, uint64(attrs.Timestamp))
			require.NotNil(t, attrs.GasLimit)
			require.Equal(t, tc.wantGas, uint64(*attrs.GasLimit), "unexpected gas limit at ts %d", tc.blockTs)
			if tc.wantZeroRnd {
				require.Equal(t, eth.Bytes32{}, attrs.PrevRandao, "prevRandao should be zeroed at ts %d", tc.blockTs)
			} else {
				require.Equal(t, eth.Bytes32(l1Info.InfoMixDigest), attrs.PrevRandao, "prevRandao should be the L1 randao at ts %d", tc.blockTs)
			}
		})
	}
}

func encodeDeposits(deposits []*types.DepositTx) (out []eth.Data, err error) {
	for i, tx := range deposits {
		opaqueTx, err := types.NewTx(tx).MarshalBinary()
		if err != nil {
			return nil, fmt.Errorf("bad deposit %d: %w", i, err)
		}
		out = append(out, opaqueTx)
	}
	return
}
