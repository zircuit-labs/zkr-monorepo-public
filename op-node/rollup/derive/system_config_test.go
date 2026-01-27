package derive

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zircuit-labs/l2-geth/accounts/abi"
	"github.com/zircuit-labs/l2-geth/common"

	l1common "github.com/ethereum/go-ethereum/common"
	l1types "github.com/ethereum/go-ethereum/core/types"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
)

var (
	// ABI encoding helpers
	dynBytes, _ = abi.NewType("bytes", "", nil)
	address, _  = abi.NewType("address", "", nil)
	uint256T, _ = abi.NewType("uint256", "", nil)
	addressArgs = abi.Arguments{
		{Type: address},
	}
	bytesArgs = abi.Arguments{
		{Type: dynBytes},
	}
	twoUint256 = abi.Arguments{
		{Type: uint256T},
		{Type: uint256T},
	}
	oneUint256 = abi.Arguments{
		{Type: uint256T},
	}
	operatorFeeParams = []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x5, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7, 0xd, 0x8}
	eip1559Params     = []byte{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8}
)

// TestProcessSystemConfigUpdateLogEvent tests the parsing of an event and mutating the
// SystemConfig. The hook will build the ABI encoded data dynamically. All tests create
// a new SystemConfig and apply a log against it and then assert that the mutated system
// config is equal to the defined system config in the test.
func TestProcessSystemConfigUpdateLogEvent(t *testing.T) {
	tests := []struct {
		name   string
		log    *l1types.Log
		config eth.SystemConfig
		hook   func(*testing.T, *l1types.Log) *l1types.Log
		err    bool
		// forks (optional)
		ecotoneTime *uint64
		l1Time      uint64
	}{
		{
			// The log data is ignored by consensus and no modifications to the
			// system config occur.
			name: "SystemConfigUpdateUnsafeBlockSigner",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateUnsafeBlockSigner,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				addr := common.Address{}
				data, err := addressArgs.Pack(&addr)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{},
			err:    false,
		},
		{
			// The batcher address should be updated.
			name: "SystemConfigUpdateBatcher",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateBatcher,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				addr := common.Address{19: 0xaa}
				addrData, err := addressArgs.Pack(&addr)
				require.NoError(t, err)
				data, err := bytesArgs.Pack(addrData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				BatcherAddr: common.Address{19: 0xaa},
			},
			err: false,
		},
		{
			// The overhead and the scalar should be updated.
			name: "SystemConfigUpdateGasConfig",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateFeeScalars,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				overhead := big.NewInt(0xff)
				scalar := big.NewInt(0xaa)
				numberData, err := twoUint256.Pack(overhead, scalar)
				require.NoError(t, err)
				data, err := bytesArgs.Pack(numberData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				Overhead: eth.Bytes32{31: 0xff},
				Scalar:   eth.Bytes32{31: 0xaa},
			},
			err: false,
		},
		{
			// The gas limit should be updated.
			name: "SystemConfigUpdateGasLimit",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateGasLimit,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				gasLimit := big.NewInt(0xbb)
				numberData, err := oneUint256.Pack(gasLimit)
				require.NoError(t, err)
				data, err := bytesArgs.Pack(numberData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				GasLimit: 0xbb,
			},
			err: false,
		},
		{
			// The ecotone scalars should be updated
			name: "SystemConfigUpdateGasConfigEcotone",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateFeeScalars,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				scalarData := common.Hash{0: 1, 24 + 3: 0xb3, 28 + 3: 0xbb}
				scalar := scalarData.Big()
				overhead := big.NewInt(0xff)
				numberData, err := twoUint256.Pack(overhead, scalar)
				require.NoError(t, err)
				data, err := bytesArgs.Pack(numberData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				Scalar: eth.Bytes32{0: 1, 24 + 3: 0xb3, 28 + 3: 0xbb},
			},
			err:         false,
			ecotoneTime: new(uint64), // activate ecotone
			l1Time:      200,
		},
		{
			name: "SystemConfigOneTopic",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				return log
			},
			config: eth.SystemConfig{},
			err:    true,
		},
		{
			name: "SystemConfigUpdateOperatorFeeParams",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateOperatorFeeParams,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				numberData, err := oneUint256.Pack(new(big.Int).SetBytes(operatorFeeParams))
				require.NoError(t, err)
				data, err := bytesArgs.Pack(numberData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				OperatorFeeParams: eth.Bytes32(operatorFeeParams),
			},
			err: false,
		},
		{
			name: "SystemConfigUpdateEIP1559Params",
			log: &l1types.Log{
				Topics: []l1common.Hash{
					ConfigUpdateEventABIHash,
					ConfigUpdateEventVersion0,
					SystemConfigUpdateEIP1559Params,
				},
			},
			hook: func(t *testing.T, log *l1types.Log) *l1types.Log {
				numberData, err := oneUint256.Pack(new(big.Int).SetBytes(eip1559Params))
				require.NoError(t, err)
				data, err := bytesArgs.Pack(numberData)
				require.NoError(t, err)
				log.Data = data
				return log
			},
			config: eth.SystemConfig{
				EIP1559Params: eth.Bytes8(eip1559Params),
			},
			err: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := eth.SystemConfig{}
			rollupCfg := rollup.Config{EcotoneTime: test.ecotoneTime}

			err := ProcessSystemConfigUpdateLogEvent(&config, test.hook(t, test.log), &rollupCfg, test.l1Time)
			if test.err {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, config, test.config)
		})
	}
}

func TestUpdateSystemConfigWithL1Receipts_Atomicity(t *testing.T) {
	t.Run("applies all updates when all receipts well-formed", func(t *testing.T) {
		sysCfg := eth.SystemConfig{}
		l1Addr := common.Address{19: 0x42}
		cfg := rollup.Config{
			L1SystemConfigAddress: common.Address(l1Addr),
		}
		// Build a well-formed Batcher update
		newBatcher := common.Address{19: 0xaa}
		addrData, err := addressArgs.Pack(&newBatcher)
		require.NoError(t, err)
		batcherData, err := bytesArgs.Pack(addrData)
		require.NoError(t, err)
		batcherLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateBatcher,
			},
			Data: batcherData,
		}
		// Build a well-formed GasLimit update
		gasLimit := big.NewInt(0xbb)
		gasDataEnc, err := oneUint256.Pack(gasLimit)
		require.NoError(t, err)
		gasData, err := bytesArgs.Pack(gasDataEnc)
		require.NoError(t, err)
		gasLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateGasLimit,
			},
			Data: gasData,
		}
		receipts := []*l1types.Receipt{
			{
				Status: l1types.ReceiptStatusSuccessful,
				Logs:   []*l1types.Log{batcherLog},
			},
			{
				Status: l1types.ReceiptStatusSuccessful,
				Logs:   []*l1types.Log{gasLog},
			},
		}
		err = UpdateSystemConfigWithL1Receipts(&sysCfg, receipts, &cfg, 0)
		require.NoError(t, err)
		require.Equal(t, newBatcher, sysCfg.BatcherAddr)
		require.Equal(t, uint64(0xbb), sysCfg.GasLimit)
	})

	t.Run("all valid updates apply, any invalid updates are not applied and return errors", func(t *testing.T) {
		// Start with a non-zero initial config so we can detect accidental partial updates
		initial := eth.SystemConfig{
			BatcherAddr: common.Address{19: 0x11},
			GasLimit:    0x1234,
		}
		sysCfg := initial
		l1Addr := common.Address{19: 0x43}
		cfg := rollup.Config{
			L1SystemConfigAddress: l1Addr,
		}
		// Well-formed Batcher update (would change value if applied)
		newBatcher := common.Address{19: 0xaa}
		addrData, err := addressArgs.Pack(&newBatcher)
		require.NoError(t, err)
		batcherData, err := bytesArgs.Pack(addrData)
		require.NoError(t, err)
		batcherLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateBatcher,
			},
			Data: batcherData,
		}
		// Malformed GasLimit update (invalid data to trigger parse failure)
		malformedGasLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateGasLimit,
			},
			Data: []byte{0x00}, // insufficient bytes for pointer/length -> parse error
		}
		receipts := []*l1types.Receipt{
			{
				Status: l1types.ReceiptStatusSuccessful,
				Logs:   []*l1types.Log{batcherLog},
			},
			{
				Status: l1types.ReceiptStatusSuccessful,
				Logs:   []*l1types.Log{malformedGasLog},
			},
		}
		err = UpdateSystemConfigWithL1Receipts(&sysCfg, receipts, &cfg, 0)
		// Error should be returned due to malformed update, but valid updates should apply
		require.Error(t, err)
		// Confirm valid update applied
		require.Equal(t, newBatcher, sysCfg.BatcherAddr)
		// Confirm invalid update did not apply; GasLimit remains unchanged
		require.Equal(t, initial.GasLimit, sysCfg.GasLimit)
	})

	t.Run("applies multiple updates within a single receipt", func(t *testing.T) {
		sysCfg := eth.SystemConfig{}
		l1Addr := common.Address{19: 0x44}
		cfg := rollup.Config{
			L1SystemConfigAddress: l1Addr,
		}
		// Build well-formed Batcher update
		newBatcher := common.Address{19: 0xbb}
		addrData, err := addressArgs.Pack(&newBatcher)
		require.NoError(t, err)
		batcherData, err := bytesArgs.Pack(addrData)
		require.NoError(t, err)
		batcherLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateBatcher,
			},
			Data: batcherData,
		}
		// Build well-formed GasLimit update
		gasLimit := big.NewInt(0xcc)
		gasDataEnc, err := oneUint256.Pack(gasLimit)
		require.NoError(t, err)
		gasData, err := bytesArgs.Pack(gasDataEnc)
		require.NoError(t, err)
		gasLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateGasLimit,
			},
			Data: gasData,
		}
		receipts := []*l1types.Receipt{
			{
				Status: l1types.ReceiptStatusSuccessful,
				Logs:   []*l1types.Log{batcherLog, gasLog},
			},
		}
		err = UpdateSystemConfigWithL1Receipts(&sysCfg, receipts, &cfg, 0)
		require.NoError(t, err)
		require.Equal(t, newBatcher, sysCfg.BatcherAddr)
		require.Equal(t, uint64(0xcc), sysCfg.GasLimit)
	})

	t.Run("applies updates across multiple receipts within the same block", func(t *testing.T) {
		sysCfg := eth.SystemConfig{}
		l1Addr := common.Address{19: 0x45}
		cfg := rollup.Config{
			L1SystemConfigAddress: l1Addr,
		}
		blockHash := l1common.Hash{0: 0xaa}
		blockNumber := big.NewInt(12345)
		// Build well-formed Batcher update (tx 0)
		newBatcher := common.Address{19: 0xcc}
		addrData, err := addressArgs.Pack(&newBatcher)
		require.NoError(t, err)
		batcherData, err := bytesArgs.Pack(addrData)
		require.NoError(t, err)
		batcherLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateBatcher,
			},
			Data: batcherData,
		}
		// Build well-formed GasLimit update (tx 1)
		gasLimit := big.NewInt(0xdd)
		gasDataEnc, err := oneUint256.Pack(gasLimit)
		require.NoError(t, err)
		gasData, err := bytesArgs.Pack(gasDataEnc)
		require.NoError(t, err)
		gasLog := &l1types.Log{
			Address: l1common.Address(l1Addr),
			Topics: []l1common.Hash{
				ConfigUpdateEventABIHash,
				ConfigUpdateEventVersion0,
				SystemConfigUpdateGasLimit,
			},
			Data: gasData,
		}
		require.NoError(t, err)
		receipts := []*l1types.Receipt{
			{
				Status:           l1types.ReceiptStatusSuccessful,
				BlockHash:        blockHash,
				BlockNumber:      blockNumber,
				TransactionIndex: 0,
				Logs:             []*l1types.Log{batcherLog},
			},
			{
				Status:           l1types.ReceiptStatusSuccessful,
				BlockHash:        blockHash,
				BlockNumber:      blockNumber,
				TransactionIndex: 1,
				Logs:             []*l1types.Log{gasLog},
			},
		}
		err = UpdateSystemConfigWithL1Receipts(&sysCfg, receipts, &cfg, 0)
		require.NoError(t, err)
		require.Equal(t, newBatcher, sysCfg.BatcherAddr)
		require.Equal(t, uint64(0xdd), sysCfg.GasLimit)
	})
}
