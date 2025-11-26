package testutils

import (
	"context"
	"math/big"

	l1ethereum "github.com/ethereum/go-ethereum"
	l1common "github.com/ethereum/go-ethereum/common"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
)

type MockL1Source struct {
	MockEthClient
}

func (m *MockL1Source) L1BlockRefByLabel(ctx context.Context, label eth.BlockLabel) (eth.L1BlockRef, error) {
	out := m.Mock.Called(label)
	return out.Get(0).(eth.L1BlockRef), out.Error(1)
}

func (m *MockL1Source) ExpectL1BlockRefByLabel(label eth.BlockLabel, ref eth.L1BlockRef, err error) {
	m.Mock.On("L1BlockRefByLabel", label).Once().Return(ref, err)
}

func (m *MockL1Source) L1BlockRefByNumber(ctx context.Context, num uint64) (eth.L1BlockRef, error) {
	out := m.Mock.Called(num)
	return out.Get(0).(eth.L1BlockRef), out.Error(1)
}

func (m *MockL1Source) ExpectL1BlockRefByNumber(num uint64, ref eth.L1BlockRef, err error) {
	m.Mock.On("L1BlockRefByNumber", num).Once().Return(ref, err)
}

func (m *MockL1Source) L1BlockRefByHash(ctx context.Context, hash common.Hash) (eth.L1BlockRef, error) {
	out := m.Mock.Called(hash)
	return out.Get(0).(eth.L1BlockRef), out.Error(1)
}

func (m *MockL1Source) ExpectL1BlockRefByHash(hash common.Hash, ref eth.L1BlockRef, err error) {
	m.Mock.On("L1BlockRefByHash", hash).Once().Return(ref, err)
}

func (m *MockL1Source) CodeAt(ctx context.Context, contract l1common.Address, blockNumber *big.Int) ([]byte, error) {
	out := m.Mock.Called(contract, blockNumber)
	return out.Get(0).([]byte), out.Error(1)
}

func (m *MockL1Source) CallContract(ctx context.Context, call l1ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	out := m.Mock.Called(call, blockNumber)
	return out.Get(0).([]byte), out.Error(1)
}
