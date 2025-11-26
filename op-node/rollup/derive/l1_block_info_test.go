package derive

import (
	"context"
	crand "crypto/rand"
	"math/big"
	"math/rand"
	"testing"

	l1types "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testlog"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testutils"

	l1eip4844 "github.com/ethereum/go-ethereum/consensus/misc/eip4844"
	l1params "github.com/ethereum/go-ethereum/params"
	l1 "github.com/zircuit-labs/zkr-monorepo/op-service/sources/l1"
	l1eth "github.com/zircuit-labs/zkr-monorepo/op-service/sources/l1/eth"
)

var (
	MockDepositContractAddr               = common.HexToAddress("0xdeadbeefdeadbeefdeadbeefdeadbeef00000000")
	_                       eth.BlockInfo = (*testutils.MockBlockInfo)(nil)
)

type infoTest struct {
	name    string
	mkInfo  func(rng *rand.Rand) *testutils.MockBlockInfo
	mkL1Cfg func(rng *rand.Rand, l1Info eth.BlockInfo) eth.SystemConfig
	seqNr   func(rng *rand.Rand) uint64
}

func randomL1Cfg(rng *rand.Rand, l1Info eth.BlockInfo) eth.SystemConfig {
	return eth.SystemConfig{
		BatcherAddr: testutils.RandomAddress(rng),
		Overhead:    [32]byte{},
		Scalar:      [32]byte{},
		GasLimit:    1234567,
	}
}

func TestParseL1InfoDepositTxData(t *testing.T) {
	randomSeqNr := func(rng *rand.Rand) uint64 {
		return rng.Uint64()
	}
	// Go 1.18 will have native fuzzing for us to use, until then, we cover just the below cases
	cases := []infoTest{
		{"random", testutils.MakeBlockInfo(nil), randomL1Cfg, randomSeqNr},
		{"zero basefee", testutils.MakeBlockInfo(func(l *testutils.MockBlockInfo) {
			l.InfoBaseFee = new(big.Int)
		}), randomL1Cfg, randomSeqNr},
		{"zero time", testutils.MakeBlockInfo(func(l *testutils.MockBlockInfo) {
			l.InfoTime = 0
		}), randomL1Cfg, randomSeqNr},
		{"zero num", testutils.MakeBlockInfo(func(l *testutils.MockBlockInfo) {
			l.InfoNum = 0
		}), randomL1Cfg, randomSeqNr},
		{"zero seq", testutils.MakeBlockInfo(nil), randomL1Cfg, func(rng *rand.Rand) uint64 {
			return 0
		}},
		{"all zero", func(rng *rand.Rand) *testutils.MockBlockInfo {
			return &testutils.MockBlockInfo{InfoBaseFee: new(big.Int)}
		}, randomL1Cfg, func(rng *rand.Rand) uint64 {
			return 0
		}},
	}
	var rollupCfg rollup.Config
	for i, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rng := rand.New(rand.NewSource(int64(1234 + i)))
			info := testCase.mkInfo(rng)
			l1Cfg := testCase.mkL1Cfg(rng, info)
			seqNr := testCase.seqNr(rng)
			depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, l1Cfg, seqNr, info, 0, nil)
			require.NoError(t, err)
			res, err := L1BlockInfoFromBytes(&rollupCfg, info.Time(), depTx.Data)
			require.NoError(t, err, "expected valid deposit info")
			assert.Equal(t, res.Number, info.NumberU64())
			assert.Equal(t, res.Time, info.Time())
			assert.True(t, res.BaseFee.Sign() >= 0)
			assert.Equal(t, res.BaseFee.Bytes(), info.BaseFee().Bytes())
			assert.Equal(t, res.BlockHash, info.Hash())
			assert.Equal(t, res.SequenceNumber, seqNr)
			assert.Equal(t, res.BatcherAddr, l1Cfg.BatcherAddr)
			assert.EqualValues(t, res.L1FeeOverhead, l1Cfg.Overhead)
			assert.EqualValues(t, res.L1FeeScalar, l1Cfg.Scalar)
		})
	}
	t.Run("no data", func(t *testing.T) {
		_, err := L1BlockInfoFromBytes(&rollupCfg, 0, nil)
		assert.Error(t, err)
	})
	t.Run("not enough data", func(t *testing.T) {
		_, err := L1BlockInfoFromBytes(&rollupCfg, 0, []byte{1, 2, 3, 4})
		assert.Error(t, err)
	})
	t.Run("too much data", func(t *testing.T) {
		_, err := L1BlockInfoFromBytes(&rollupCfg, 0, make([]byte, 4+32+32+32+32+32+1))
		assert.Error(t, err)
	})
	t.Run("invalid selector", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		info := testutils.MakeBlockInfo(nil)(rng)
		depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, randomL1Cfg(rng, info), randomSeqNr(rng), info, 0, nil)
		require.NoError(t, err)
		_, err = crand.Read(depTx.Data[0:4])
		require.NoError(t, err)
		_, err = L1BlockInfoFromBytes(&rollupCfg, info.Time(), depTx.Data)
		require.ErrorContains(t, err, "function signature")
	})
	t.Run("regolith", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		info := testutils.MakeBlockInfo(nil)(rng)
		zero := uint64(0)
		rollupCfg := rollup.Config{
			RegolithTime: &zero,
		}
		depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, randomL1Cfg(rng, info), randomSeqNr(rng), info, 0, nil)
		require.NoError(t, err)
		require.False(t, depTx.IsSystemTransaction)
		require.Equal(t, depTx.Gas, uint64(RegolithSystemTxGas))
	})
	t.Run("ecotone", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		info := testutils.MakeBlockInfo(nil)(rng)
		zero := uint64(0)
		rollupCfg := rollup.Config{
			RegolithTime: &zero,
			EcotoneTime:  &zero,
		}
		depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, randomL1Cfg(rng, info), randomSeqNr(rng), info, 1, nil)
		require.NoError(t, err)
		require.False(t, depTx.IsSystemTransaction)
		require.Equal(t, depTx.Gas, uint64(RegolithSystemTxGas))
		require.Equal(t, L1InfoEcotoneLen, len(depTx.Data))
	})
	t.Run("first-block ecotone", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		info := testutils.MakeBlockInfo(nil)(rng)
		zero := uint64(2)
		rollupCfg := rollup.Config{
			RegolithTime: &zero,
			EcotoneTime:  &zero,
			BlockTime:    2,
		}
		depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, randomL1Cfg(rng, info), randomSeqNr(rng), info, 2, nil)
		require.NoError(t, err)
		require.False(t, depTx.IsSystemTransaction)
		require.Equal(t, depTx.Gas, uint64(RegolithSystemTxGas))
		require.Equal(t, L1InfoBedrockLen, len(depTx.Data))
	})
	t.Run("genesis-block ecotone", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1234))
		info := testutils.MakeBlockInfo(nil)(rng)
		zero := uint64(0)
		rollupCfg := rollup.Config{
			RegolithTime: &zero,
			EcotoneTime:  &zero,
			BlockTime:    2,
		}
		depTx, err := L1InfoDeposit(&rollupCfg, l1params.MergedTestChainConfig, randomL1Cfg(rng, info), randomSeqNr(rng), info, 0, nil)
		require.NoError(t, err)
		require.False(t, depTx.IsSystemTransaction)
		require.Equal(t, depTx.Gas, uint64(RegolithSystemTxGas))
		require.Equal(t, L1InfoEcotoneLen, len(depTx.Data))
	})
}

func TestL1BlockInfoMarshalBinaryBedrock(t *testing.T) {
	testCases := []struct {
		Name string
		Info *L1BlockInfo
	}{
		{
			Name: "without exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:            123,
				Time:              1715828406,
				BaseFee:           big.NewInt(11223344),
				BlockHash:         common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:    45678,
				BatcherAddr:       common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				L1FeeOverhead:     [32]byte{},
				L1FeeScalar:       [32]byte{},
				DepositExclusions: nil,
			}),
		},
		{
			Name: "with exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:            123,
				Time:              1715828406,
				BaseFee:           big.NewInt(11223344),
				BlockHash:         common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:    45678,
				BatcherAddr:       common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				L1FeeOverhead:     [32]byte{},
				L1FeeScalar:       [32]byte{},
				DepositExclusions: RandomBitmapNonEmpty(5),
			}),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			bin, err := testCase.Info.marshalBinaryBedrock()
			require.NoError(t, err)

			info := NewL1BlockInfo(&types.L1Info{})
			err = info.unmarshalBinaryBedrock(bin)
			require.NoError(t, err)

			require.Equal(t, testCase.Info, info)
		})
	}
}

func TestL1BlockInfoMarshalBinaryEcotone(t *testing.T) {
	testCases := []struct {
		Name string
		Info *L1BlockInfo
	}{
		{
			Name: "without exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:            123,
				Time:              1715828406,
				BaseFee:           big.NewInt(11223344),
				BlockHash:         common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:    45678,
				BatcherAddr:       common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				BlobBaseFee:       big.NewInt(9988),
				BaseFeeScalar:     789,
				BlobBaseFeeScalar: 234,
				DepositExclusions: nil,
			}),
		},
		{
			Name: "with exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:            123,
				Time:              1715828406,
				BaseFee:           big.NewInt(11223344),
				BlockHash:         common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:    45678,
				BatcherAddr:       common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				BlobBaseFee:       big.NewInt(9988),
				BaseFeeScalar:     789,
				BlobBaseFeeScalar: 234,
				DepositExclusions: RandomBitmapNonEmpty(5),
			}),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			bin, err := testCase.Info.marshalBinaryEcotone()
			require.NoError(t, err)

			info := NewL1BlockInfo(&types.L1Info{})
			err = info.unmarshalBinaryEcotone(bin)
			require.NoError(t, err)

			require.Equal(t, testCase.Info, info)
		})
	}
}

func TestL1BlockInfoMarshalBinaryIsthmus(t *testing.T) {
	testCases := []struct {
		Name string
		Info *L1BlockInfo
	}{
		{
			Name: "without exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:              123,
				Time:                1715828406,
				BaseFee:             big.NewInt(11223344),
				BlockHash:           common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:      45678,
				BatcherAddr:         common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				BlobBaseFee:         big.NewInt(9988),
				BaseFeeScalar:       789,
				BlobBaseFeeScalar:   234,
				OperatorFeeScalar:   10000,
				OperatorFeeConstant: 1337,
				DepositExclusions:   nil,
			}),
		},
		{
			Name: "with exclusions",
			Info: NewL1BlockInfo(&types.L1Info{
				Number:              123,
				Time:                1715828406,
				BaseFee:             big.NewInt(11223344),
				BlockHash:           common.HexToHash("0x36cb48eea9f188c92cbe4507062cde28f9da66b690ea76f1dc7b725896878313"),
				SequenceNumber:      45678,
				BatcherAddr:         common.HexToAddress("0x492c193f068B11ee52a017577805188e45aF517a"),
				BlobBaseFee:         big.NewInt(9988),
				BaseFeeScalar:       789,
				BlobBaseFeeScalar:   234,
				OperatorFeeScalar:   10000,
				OperatorFeeConstant: 1337,
				DepositExclusions:   RandomBitmapNonEmpty(5),
			}),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			bin, err := testCase.Info.marshalBinaryIsthmus()
			require.NoError(t, err)

			info := NewL1BlockInfo(&types.L1Info{})
			err = info.unmarshalBinaryIsthmus(bin)
			require.NoError(t, err)

			require.Equal(t, testCase.Info, info)
		})
	}
}

func TestL1BlockInfoBlobBaseFeeCalculations(t *testing.T) {
	// Common setup for all tests
	blobGasUsed := uint64(13)
	excessBlobGas := uint64(10000000)
	blockTime := uint64(12345)
	rng := rand.New(rand.NewSource(1234))
	blockHash := testutils.RandomHash(rng)
	logger := testlog.Logger(t, log.LvlInfo)
	rcpts := l1types.Receipts{
		&l1types.Receipt{},
	}

	// Create header with necessary blob parameters and configurable requestHash (for Prague detection)
	createHeader := func(pragueEnabled bool) *l1types.Header {
		rng := rand.New(rand.NewSource(1234))
		requestHash := testutils.RandomL1Hash(rng)
		header := &l1types.Header{
			Number:        big.NewInt(100),
			GasLimit:      10,
			GasUsed:       11,
			Time:          blockTime,
			BaseFee:       big.NewInt(12),
			BlobGasUsed:   &blobGasUsed,
			ExcessBlobGas: &excessBlobGas,
		}

		if pragueEnabled {
			// Set RequestsHash for block after Prague
			header.RequestsHash = &requestHash
		}

		return header
	}

	// Helper function to set up common test components
	setupTest := func(t *testing.T, pragueEnabled bool) (*gomock.Controller, *l1types.Block, l1eth.BlockInfo, *testutils.MockL1DataSource) {
		ctrl := gomock.NewController(t)
		header := createHeader(pragueEnabled)
		l1block := l1types.NewBlockWithHeader(header)
		l1blockInfo := l1eth.BlockToInfo(l1block)
		l1datasource := testutils.NewMockL1DataSource(ctrl)
		return ctrl, l1block, l1blockInfo, l1datasource
	}

	t.Run("Default blobBaseFee calculation when PectraBlobScheduleTime is not set", func(t *testing.T) {
		t.Run("Prague is active (RequestsHash non-nil)", func(t *testing.T) {
			ctx := context.Background()
			pragueEnabled := true
			ctrl, l1block, l1blockInfo, l1datasource := setupTest(t, pragueEnabled)
			defer ctrl.Finish()

			// Setup mocks for L1 client
			l1datasource.EXPECT().FetchReceipts(gomock.Any(), gomock.Any()).Return(l1blockInfo, rcpts, nil)

			// Using actual L1DataReader
			l1Fetcher := l1.NewL1DataReader(l1datasource, logger)
			info, _, _ := l1Fetcher.FetchReceipts(ctx, blockHash)

			// Create rollup config without PectraBlobScheduleTime
			zero := uint64(2)
			rollupCfg := rollup.Config{
				RegolithTime: &zero,
				EcotoneTime:  &zero,
				BlockTime:    2,
			}
			l1Cfg := randomL1Cfg(rng, info)
			l2Parent := testutils.RandomL2BlockRef(rng)

			l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, l1params.MergedTestChainConfig, l1Cfg, 0, info, l2Parent.Time, nil)
			require.NoError(t, err)

			// Calculate expected result using standard calculation - Post Prague
			cancunTime := uint64(0)
			pragueTime := uint64(0)
			expectedBlobBaseFee := l1eip4844.CalcBlobFee(&l1params.ChainConfig{
				LondonBlock:        common.Big0,
				CancunTime:         &cancunTime,
				PragueTime:         &pragueTime,
				BlobScheduleConfig: l1params.DefaultBlobSchedule,
			}, l1block.Header())

			require.NotNil(t, l1BlockInfo.BlobBaseFee)
			require.Equal(t, expectedBlobBaseFee.String(), l1BlockInfo.BlobBaseFee.String())
		})

		t.Run("Prague is not active (RequestsHash nil)", func(t *testing.T) {
			ctx := context.Background()
			pragueEnabled := false
			ctrl, l1block, l1blockInfo, l1datasource := setupTest(t, pragueEnabled) // Prague not active
			defer ctrl.Finish()

			l1datasource.EXPECT().FetchReceipts(gomock.Any(), gomock.Any()).Return(l1blockInfo, rcpts, nil)

			l1Fetcher := l1.NewL1DataReader(l1datasource, logger)
			info, _, _ := l1Fetcher.FetchReceipts(ctx, blockHash)

			// Create rollup config without PectraBlobScheduleTime
			zero := uint64(2)
			rollupCfg := rollup.Config{
				RegolithTime: &zero,
				EcotoneTime:  &zero,
				BlockTime:    2,
			}

			l1Cfg := randomL1Cfg(rng, info)
			l2Parent := testutils.RandomL2BlockRef(rng)

			// No pragueTime set - matches what CalcBlobFeeDefault does when RequestsHash is nil
			cancunTime := uint64(0)
			l1ChainConfig := l1params.ChainConfig{
				LondonBlock: common.Big0,
				CancunTime:  &cancunTime,
				// PragueTime: nil, // Prague not active
				BlobScheduleConfig: l1params.DefaultBlobSchedule,
			}
			l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, &l1ChainConfig, l1Cfg, 0, info, l2Parent.Time, nil)
			require.NoError(t, err)

			// Calculate expected result using standard calculation without Prague
			expectedBlobBaseFee := l1eip4844.CalcBlobFee(&l1ChainConfig, l1block.Header())

			require.NotNil(t, l1BlockInfo.BlobBaseFee)
			require.Equal(t, expectedBlobBaseFee.String(), l1BlockInfo.BlobBaseFee.String())
		})
	})

	t.Run("When PectraBlobScheduleTime is set", func(t *testing.T) {
		t.Run("Should use Cancun blob fee calculation before PectraBlobScheduleTime (block time < PectraBlobScheduleTime)", func(t *testing.T) {
			ctx := context.Background()
			pragueEnabled := true
			ctrl, l1block, l1blockInfo, l1datasource := setupTest(t, pragueEnabled)
			defer ctrl.Finish()

			l1datasource.EXPECT().FetchReceipts(gomock.Any(), gomock.Any()).Return(l1blockInfo, rcpts, nil)

			l1Fetcher := l1.NewL1DataReader(l1datasource, logger)
			info, _, _ := l1Fetcher.FetchReceipts(ctx, blockHash)

			// Set up rollup config with PectraBlobScheduleTime greater than block time
			regolithTime := uint64(2)
			ecotoneTime := uint64(2)
			pectraTime := uint64(20000) // > blockTime (12345)
			rollupCfg := rollup.Config{
				RegolithTime:           &regolithTime,
				EcotoneTime:            &ecotoneTime,
				PectraBlobScheduleTime: &pectraTime,
				BlockTime:              2,
			}

			l1Cfg := randomL1Cfg(rng, info)
			l2Parent := testutils.RandomL2BlockRef(rng)

			// Execute the function under test
			l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, l1params.MergedTestChainConfig, l1Cfg, 0, info, l2Parent.Time, nil)
			require.NoError(t, err)

			// Calculate expected blob fee using CalcBlobFeeDefault - Cancun blob fee calculation
			expectedBlobBaseFee := l1eth.CalcBlobFeeCancun(*l1block.Header().ExcessBlobGas)

			require.NotNil(t, l1BlockInfo.BlobBaseFee)
			require.Equal(t, expectedBlobBaseFee.String(), l1BlockInfo.BlobBaseFee.String())
		})

		t.Run("Should use Pectra blob base fee calculation after PectraBlobScheduleTime (block time > PectraBlobScheduleTime)", func(t *testing.T) {
			ctx := context.Background()
			pragueEnabled := true
			ctrl, l1block, l1blockInfo, l1datasource := setupTest(t, pragueEnabled)
			defer ctrl.Finish()

			l1datasource.EXPECT().FetchReceipts(gomock.Any(), gomock.Any()).Return(l1blockInfo, rcpts, nil)

			l1Fetcher := l1.NewL1DataReader(l1datasource, logger)
			info, _, _ := l1Fetcher.FetchReceipts(ctx, blockHash)

			// Set up rollup config with PectraBlobScheduleTime less than block time
			regolithTime := uint64(2)
			ecotoneTime := uint64(2)
			pectraTime := uint64(5000) // < blockTime (12345)
			rollupCfg := rollup.Config{
				RegolithTime:           &regolithTime,
				EcotoneTime:            &ecotoneTime,
				PectraBlobScheduleTime: &pectraTime,
				BlockTime:              2,
			}

			l1Cfg := randomL1Cfg(rng, info)
			l2Parent := testutils.RandomL2BlockRef(rng)

			l1BlockInfo, err := L1BlockInfoFromParts(&rollupCfg, l1params.MergedTestChainConfig, l1Cfg, 0, info, l2Parent.Time, nil)
			require.NoError(t, err)

			// Calculate expected blob fee using CalcBlobFeeDefault - Pectra blob fee calculation
			expectedDefaultBlobBaseFee := l1eth.CalcBlobFeeDefault(l1block.Header())

			require.NotNil(t, l1BlockInfo.BlobBaseFee)
			require.Equal(t, expectedDefaultBlobBaseFee.String(), l1BlockInfo.BlobBaseFee.String())
		})
	})
}
