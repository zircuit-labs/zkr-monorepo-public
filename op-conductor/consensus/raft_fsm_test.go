package consensus

import (
	"bytes"
	"io"
	"math/big"
	"testing"

	"github.com/bits-and-blooms/bitset"
	"github.com/hashicorp/raft"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/common/hexutil"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/l2-geth/log"

	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testlog"
)

type Bytes32 [32]byte

func createPayloadEnvelope(blockNum uint64) *eth.ExecutionPayloadEnvelope {
	hash := common.HexToHash("0x12345")
	one := hexutil.Uint64(1)

	return &eth.ExecutionPayloadEnvelope{
		ParentBeaconBlockRoot: &hash,
		ExecutionPayload: &eth.ExecutionPayload{
			BlockNumber:     eth.Uint64Quantity(blockNum),
			BlockHash:       common.HexToHash("0x888"),
			Withdrawals:     &types.Withdrawals{{Index: 1, Validator: 2, Address: common.HexToAddress("0x123"), Amount: 3}},
			ExcessBlobGas:   &one,
			BlobGasUsed:     &one,
			WithdrawalsRoot: &hash,
		},
	}
}

func TestUnsafeHeadTracker(t *testing.T) {
	t.Parallel()

	tracker := &UnsafeHeadTracker{
		log:        testlog.Logger(t, log.LevelDebug),
		unsafeHead: createPayloadEnvelope(222),
	}

	t.Run("Apply", func(t *testing.T) {
		t.Parallel()
		data := createPayloadEnvelope(333)

		var buf bytes.Buffer
		_, err := data.MarshalSSZ(&buf)
		require.NoError(t, err)

		l := raft.Log{Data: buf.Bytes()}
		require.Nil(t, tracker.Apply(&l))
		require.Equal(t, hexutil.Uint64(333), tracker.unsafeHead.ExecutionPayload.BlockNumber)
	})

	t.Run("Snapshot", func(t *testing.T) {
		t.Parallel()
		snapshot, err := tracker.Snapshot()
		require.NoError(t, err)

		sink := new(raft.DiscardSnapshotSink)

		err = snapshot.Persist(sink)
		require.NoError(t, err)
	})

	t.Run("Restore", func(t *testing.T) {
		t.Parallel()
		data := createPayloadEnvelope(333)

		mrc, err := NewMockReadCloser(data)
		require.NoError(t, err)
		err = tracker.Restore(mrc)
		require.NoError(t, err)
		require.Equal(t, hexutil.Uint64(333), tracker.unsafeHead.ExecutionPayload.BlockNumber)
	})
}

type MockReadCloser struct {
	currentPosition int
	data            *eth.ExecutionPayloadEnvelope
	buffer          []byte
}

func NewMockReadCloser(data *eth.ExecutionPayloadEnvelope) (*MockReadCloser, error) {
	mrc := &MockReadCloser{
		currentPosition: 0,
		data:            data,
		buffer:          make([]byte, 0),
	}

	var buf bytes.Buffer
	if _, err := data.MarshalSSZ(&buf); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal execution payload envelope")
	}
	mrc.buffer = buf.Bytes()

	return mrc, nil
}

func (m *MockReadCloser) Read(p []byte) (n int, err error) {
	if m.currentPosition >= len(m.buffer) {
		return 0, io.EOF
	}

	end := m.currentPosition + len(p)
	if end > len(m.buffer) {
		end = len(m.buffer)
		err = io.EOF
	}
	n = copy(p, m.buffer[m.currentPosition:end])
	m.currentPosition = end
	return n, err
}

func (m *MockReadCloser) Close() error {
	return nil
}

func createL1Info() *types.L1Info {
	depositExclusions := types.NewBitmap(bitset.New(3))
	depositExclusions.Set(2)
	return &types.L1Info{
		Number:            33,
		BaseFee:           big.NewInt(3),
		Time:              33,
		BlockHash:         common.HexToHash("0x123"),
		SequenceNumber:    3,
		BatcherAddr:       common.HexToAddress("0x123"),
		L1FeeOverhead:     Bytes32(common.HexToHash("0xabc")),
		L1FeeScalar:       Bytes32(common.HexToHash("0xabc")),
		BlobBaseFee:       big.NewInt(3),
		BaseFeeScalar:     3,
		BlobBaseFeeScalar: 3,
		DepositExclusions: depositExclusions,
	}
}
