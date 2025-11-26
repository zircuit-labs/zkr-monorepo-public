package eth

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"sync"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"
)

type BlockVersion int

const ( // iota is reset to 0
	BlockV1 BlockVersion = iota
	BlockV2
	BlockV3
	BlockV4
	BlockV5
)

// ExecutionPayload and ExecutionPayloadEnvelope are the only SSZ types we have to marshal/unmarshal,
// so instead of importing a SSZ lib we implement the bare minimum.
// This is more efficient than RLP, and matches the L1 consensus-layer encoding of ExecutionPayload.

var (
	// The payloads are small enough to read and write at once.
	// But this happens often enough that we want to avoid re-allocating buffers for this.
	payloadBufPool = sync.Pool{New: func() any {
		x := make([]byte, 0, 100_000)
		return &x
	}}

	// ErrExtraDataTooLarge occurs when the ExecutionPayload's ExtraData field
	// is too large to be properly represented in SSZ.
	ErrExtraDataTooLarge = errors.New("extra data too large")

	ErrBadTransactionOffset = errors.New("transactions offset is smaller than extra data offset, aborting")
	ErrBadWithdrawalsOffset = errors.New("withdrawals offset is smaller than transaction offset, aborting")
	ErrScopeTooSmall        = errors.New("scope too small to decode execution payload")

	ErrMissingData = errors.New("execution payload envelope is missing data")
)

const (
	// All fields (4s are offsets to dynamic data)
	blockV1FixedPart = 32 + 20 + 32 + 32 + 256 + 32 + 8 + 8 + 8 + 8 + 4 + 32 + 32 + 4

	// V1 + Withdrawals offset
	blockV2FixedPart = blockV1FixedPart + 4

	//  V2 + L1Info offset
	blockV3FixedPart = blockV2FixedPart + 4

	// V3 + BlobGasUed + ExcessBlobGas
	blockV4FixedPart = blockV3FixedPart + 8 + 8

	// V4 + WithdrawalsRoot
	blockV5FixedPart = blockV4FixedPart + 32

	withdrawalSize = 8 + 8 + 20 + 8

	// MAX_TRANSACTIONS_PER_PAYLOAD in consensus spec
	maxTransactionsPerPayload = 1 << 20

	// MAX_WITHDRAWALS_PER_PAYLOAD	 in consensus spec
	maxWithdrawalsPerPayload = 1 << 4

	l1InfoFixedSize = 8 + 8 + 32 + 8 + 20 + 32 + 32 + 4 + 4 + 4 + 4

	executionPayloadEnvelopeFixedSize = 32 + 4 + 4 + 4
)

func (v BlockVersion) HasBlobProperties() bool {
	return v == BlockV4 || v == BlockV5
}

func (v BlockVersion) HasWithdrawals() bool {
	return v != BlockV1
}

func (v BlockVersion) HasL1Info() bool {
	return (v == BlockV3 || v == BlockV4) && v != BlockV5
}

func (v BlockVersion) HasParentBeaconBlockRoot() bool {
	return v == BlockV5
}

func (v BlockVersion) HasWithdrawalsRoot() bool {
	return v == BlockV5
}

func executionPayloadFixedPart(version BlockVersion) uint32 {
	fixedPart := blockV1FixedPart
	if version.HasWithdrawals() {
		fixedPart += 4
	}
	if version.HasL1Info() {
		fixedPart += 4
	}
	if version.HasBlobProperties() {
		fixedPart += 8 + 8
	}
	if version.HasWithdrawalsRoot() {
		fixedPart += 32
	}
	return uint32(fixedPart)
}

func (payload *ExecutionPayload) inferVersion() BlockVersion {
	if payload.WithdrawalsRoot != nil && *payload.WithdrawalsRoot != types.EmptyWithdrawalsHash {
		return BlockV5
	} else if payload.ExcessBlobGas != nil && payload.BlobGasUsed != nil {
		return BlockV4
	} else if payload.L1Info != nil {
		return BlockV3
	} else if payload.Withdrawals != nil {
		return BlockV2
	} else {
		return BlockV1
	}
}

func (payload *ExecutionPayload) SizeSSZ() (full uint32) {
	return executionPayloadFixedPart(payload.inferVersion()) + uint32(len(payload.ExtraData)) + payload.transactionSize() + payload.withdrawalSize() + payload.l1InfoSize()
}

func (payload *ExecutionPayload) withdrawalSize() uint32 {
	if payload.Withdrawals == nil {
		return 0
	}

	return uint32(len(*payload.Withdrawals) * withdrawalSize)
}

func (payload *ExecutionPayload) transactionSize() uint32 {
	// One offset to each transaction
	result := uint32(len(payload.Transactions)) * 4
	// Each transaction
	for _, tx := range payload.Transactions {
		result += uint32(len(tx))
	}
	return result
}

func getL1InfoSize(l1Info *types.L1Info) uint32 {
	if l1Info == nil {
		return 0
	}
	result := l1InfoFixedSize

	result += len(l1Info.BaseFee.Bytes())
	result += len(l1Info.BlobBaseFee.Bytes())

	if l1Info.DepositExclusions != nil {
		result += len(l1Info.DepositExclusions.MustBytes())
	}
	return uint32(result)
}

func (payload *ExecutionPayload) l1InfoSize() uint32 {
	return getL1InfoSize(payload.L1Info)
}

// marshalBytes32LE returns the value of z as a 32-byte little-endian array.
func marshalBytes32LE(out []byte, z *Uint256Quantity) {
	_ = out[31] // bounds check hint to compiler
	binary.LittleEndian.PutUint64(out[0:8], z[0])
	binary.LittleEndian.PutUint64(out[8:16], z[1])
	binary.LittleEndian.PutUint64(out[16:24], z[2])
	binary.LittleEndian.PutUint64(out[24:32], z[3])
}

func unmarshalBytes32LE(in []byte, z *Uint256Quantity) {
	_ = in[31] // bounds check hint to compiler
	z[0] = binary.LittleEndian.Uint64(in[0:8])
	z[1] = binary.LittleEndian.Uint64(in[8:16])
	z[2] = binary.LittleEndian.Uint64(in[16:24])
	z[3] = binary.LittleEndian.Uint64(in[24:32])
}

// MarshalSSZ encodes the ExecutionPayload as SSZ type
func (payload *ExecutionPayload) MarshalSSZ(w io.Writer) (n int, err error) {
	version := payload.inferVersion()
	fixedSize := executionPayloadFixedPart(version)
	transactionSize := payload.transactionSize()
	withdrawalsSize := payload.withdrawalSize()
	l1InfoSize := payload.l1InfoSize()

	// Cast to uint32 to enable 32-bit MIPS support where math.MaxUint32-executionPayloadFixedPart is too big for int
	// In that case, len(payload.ExtraData) can't be longer than an int so this is always false anyway.
	extraDataSize := uint32(len(payload.ExtraData))
	if extraDataSize > math.MaxUint32-fixedSize {
		return 0, ErrExtraDataTooLarge
	}

	scope := payload.SizeSSZ()

	buf := *payloadBufPool.Get().(*[]byte)
	if uint32(cap(buf)) < scope {
		buf = make([]byte, scope)
	} else {
		buf = buf[:scope]
	}
	defer payloadBufPool.Put(&buf)

	offset := uint32(0)
	copy(buf[offset:offset+32], payload.ParentHash[:])
	offset += 32
	copy(buf[offset:offset+20], payload.FeeRecipient[:])
	offset += 20
	copy(buf[offset:offset+32], payload.StateRoot[:])
	offset += 32
	copy(buf[offset:offset+32], payload.ReceiptsRoot[:])
	offset += 32
	copy(buf[offset:offset+256], payload.LogsBloom[:])
	offset += 256
	copy(buf[offset:offset+32], payload.PrevRandao[:])
	offset += 32
	binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(payload.BlockNumber))
	offset += 8
	binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(payload.GasLimit))
	offset += 8
	binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(payload.GasUsed))
	offset += 8
	binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(payload.Timestamp))
	offset += 8
	// offset to ExtraData
	binary.LittleEndian.PutUint32(buf[offset:offset+4], fixedSize)
	offset += 4
	marshalBytes32LE(buf[offset:offset+32], &payload.BaseFeePerGas)
	offset += 32
	copy(buf[offset:offset+32], payload.BlockHash[:])
	offset += 32
	// offset to Transactions
	binary.LittleEndian.PutUint32(buf[offset:offset+4], fixedSize+extraDataSize)
	offset += 4

	if payload.Withdrawals == nil && offset != fixedSize {
		panic("transactions - fixed part size is inconsistent")
	}

	if version.HasWithdrawals() {
		binary.LittleEndian.PutUint32(buf[offset:offset+4], fixedSize+extraDataSize+transactionSize)
		offset += 4
	}

	if version.HasL1Info() {
		if payload.L1Info == nil {
			return 0, errors.New("cannot encode payload without l1 info")
		}

		binary.LittleEndian.PutUint32(buf[offset:offset+4], fixedSize+extraDataSize+transactionSize+withdrawalsSize)
		offset += 4
	}

	if version >= BlockV4 {
		if payload.BlobGasUsed == nil || payload.ExcessBlobGas == nil {
			return 0, errors.New("cannot encode ecotone payload without dencun header attributes")
		}
		binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(*payload.BlobGasUsed))
		offset += 8
		binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(*payload.ExcessBlobGas))
		offset += 8
	}

	if version.HasWithdrawalsRoot() {
		if payload.WithdrawalsRoot == nil {
			return 0, errors.New("cannot encode tenrec payload without withdrawals root")
		}
		copy(buf[offset:offset+32], payload.WithdrawalsRoot[:])
		offset += 32
	}

	if payload.Withdrawals != nil && offset != fixedSize {
		panic("withdrawals - fixed part size is inconsistent")
	}

	// dynamic value 1: ExtraData
	copy(buf[offset:offset+extraDataSize], payload.ExtraData[:])
	offset += extraDataSize
	// dynamic value 2: Transactions
	marshalTransactions(buf[offset:offset+transactionSize], payload.Transactions)
	offset += transactionSize
	// dynamic value 3: Withdrawals
	if payload.Withdrawals != nil {
		marshalWithdrawals(buf[offset:offset+withdrawalsSize], *payload.Withdrawals)
		offset += withdrawalsSize
	}
	// dynamic value 4: L1Info
	if version.HasL1Info() {
		err = marshalL1Info(buf[offset:offset+l1InfoSize], payload.L1Info)
		if err != nil {
			return 0, err
		}
	}

	return w.Write(buf)
}

func marshalWithdrawals(out []byte, withdrawals types.Withdrawals) {
	offset := uint32(0)

	for _, withdrawal := range withdrawals {
		binary.LittleEndian.PutUint64(out[offset:offset+8], withdrawal.Index)
		offset += 8
		binary.LittleEndian.PutUint64(out[offset:offset+8], withdrawal.Validator)
		offset += 8
		copy(out[offset:offset+20], withdrawal.Address[:])
		offset += 20
		binary.LittleEndian.PutUint64(out[offset:offset+8], withdrawal.Amount)
		offset += 8
	}
}

func marshalTransactions(out []byte, txs []Data) {
	offset := uint32(0)
	txOffset := uint32(len(txs)) * 4
	for _, tx := range txs {
		binary.LittleEndian.PutUint32(out[offset:offset+4], txOffset)
		offset += 4
		nextTxOffset := txOffset + uint32(len(tx))
		copy(out[txOffset:nextTxOffset], tx)
		txOffset = nextTxOffset
	}
}

func marshalL1Info(out []byte, l1Info *types.L1Info) error {
	if l1Info == nil {
		return nil
	}

	offset := uint32(0)
	binary.LittleEndian.PutUint64(out[offset:offset+8], l1Info.Number)
	offset += 8
	binary.LittleEndian.PutUint64(out[offset:offset+8], l1Info.Time)
	offset += 8
	copy(out[offset:offset+32], l1Info.BlockHash[:])
	offset += 32
	binary.LittleEndian.PutUint64(out[offset:offset+8], l1Info.SequenceNumber)
	offset += 8
	copy(out[offset:offset+20], l1Info.BatcherAddr[:])
	offset += 20
	copy(out[offset:offset+32], l1Info.L1FeeOverhead[:])
	offset += 32
	copy(out[offset:offset+32], l1Info.L1FeeScalar[:])
	offset += 32
	binary.LittleEndian.PutUint32(out[offset:offset+4], l1Info.BaseFeeScalar)
	offset += 4
	binary.LittleEndian.PutUint32(out[offset:offset+4], l1Info.BlobBaseFeeScalar)
	offset += 4
	baseFeeBytes := l1Info.BaseFee.Bytes()
	binary.LittleEndian.PutUint32(out[offset:offset+4], l1InfoFixedSize+uint32(len(baseFeeBytes)))
	offset += 4
	blobBaseFeeBytes := l1Info.BlobBaseFee.Bytes()
	binary.LittleEndian.PutUint32(out[offset:offset+4], l1InfoFixedSize+uint32(len(baseFeeBytes))+uint32(len(blobBaseFeeBytes)))
	offset += 4
	if offset != l1InfoFixedSize {
		panic("l1 info - fixed part size is inconsistent")
	}

	copy(out[offset:offset+uint32(len(baseFeeBytes))], baseFeeBytes)
	offset += uint32(len(baseFeeBytes))

	copy(out[offset:offset+uint32(len(blobBaseFeeBytes))], blobBaseFeeBytes)
	offset += uint32(len(blobBaseFeeBytes))

	if l1Info.DepositExclusions != nil {
		if l1Info.DepositExclusions.Len() == 0 {
			return fmt.Errorf("Unable to marshal DepositExclusions with length 0")
		}
		copy(out[offset:], l1Info.DepositExclusions.MustBytes())
	}

	return nil
}

// UnmarshalSSZ decodes the ExecutionPayload as SSZ type
func (payload *ExecutionPayload) UnmarshalSSZ(version BlockVersion, scope uint32, r io.Reader) error {
	fixedSize := executionPayloadFixedPart(version)

	if scope < fixedSize {
		return fmt.Errorf("scope too small to decode execution payload: %d, version is: %v", scope, version)
	}

	buf := *payloadBufPool.Get().(*[]byte)
	if uint32(cap(buf)) < scope {
		buf = make([]byte, scope)
	} else {
		buf = buf[:scope]
	}
	defer payloadBufPool.Put(&buf)

	if _, err := io.ReadFull(r, buf); err != nil {
		return fmt.Errorf("failed to read fixed-size part of ExecutionPayload: %w", err)
	}
	offset := uint32(0)
	copy(payload.ParentHash[:], buf[offset:offset+32])
	offset += 32
	copy(payload.FeeRecipient[:], buf[offset:offset+20])
	offset += 20
	copy(payload.StateRoot[:], buf[offset:offset+32])
	offset += 32
	copy(payload.ReceiptsRoot[:], buf[offset:offset+32])
	offset += 32
	copy(payload.LogsBloom[:], buf[offset:offset+256])
	offset += 256
	copy(payload.PrevRandao[:], buf[offset:offset+32])
	offset += 32
	payload.BlockNumber = Uint64Quantity(binary.LittleEndian.Uint64(buf[offset : offset+8]))
	offset += 8
	payload.GasLimit = Uint64Quantity(binary.LittleEndian.Uint64(buf[offset : offset+8]))
	offset += 8
	payload.GasUsed = Uint64Quantity(binary.LittleEndian.Uint64(buf[offset : offset+8]))
	offset += 8
	payload.Timestamp = Uint64Quantity(binary.LittleEndian.Uint64(buf[offset : offset+8]))
	offset += 8
	extraDataOffset := binary.LittleEndian.Uint32(buf[offset : offset+4])
	if extraDataOffset != fixedSize {
		return fmt.Errorf("unexpected extra data offset: %d <> %d", extraDataOffset, fixedSize)
	}
	offset += 4
	unmarshalBytes32LE(buf[offset:offset+32], &payload.BaseFeePerGas)
	offset += 32
	copy(payload.BlockHash[:], buf[offset:offset+32])
	offset += 32

	transactionsOffset := binary.LittleEndian.Uint32(buf[offset : offset+4])
	if transactionsOffset < extraDataOffset {
		return ErrBadTransactionOffset
	}
	offset += 4

	if version == BlockV1 && offset != fixedSize {
		panic("fixed part size is inconsistent")
	}

	withdrawalsOffset := scope
	if version.HasWithdrawals() {
		withdrawalsOffset = binary.LittleEndian.Uint32(buf[offset : offset+4])
		offset += 4

		if withdrawalsOffset < transactionsOffset {
			return ErrBadWithdrawalsOffset
		}
		if withdrawalsOffset > scope {
			return fmt.Errorf("withdrawals offset is too large: %d", withdrawalsOffset)
		}
	}

	l1InfoOffset := scope
	if version.HasL1Info() {
		l1InfoOffset = binary.LittleEndian.Uint32(buf[offset : offset+4])
		offset += 4
	}

	if version.HasBlobProperties() {
		blobGasUsed := binary.LittleEndian.Uint64(buf[offset : offset+8])
		payload.BlobGasUsed = (*Uint64Quantity)(&blobGasUsed)
		offset += 8
		excessBlobGas := binary.LittleEndian.Uint64(buf[offset : offset+8])
		payload.ExcessBlobGas = (*Uint64Quantity)(&excessBlobGas)
		offset += 8
	}

	if version.HasWithdrawalsRoot() {
		withdrawalsRoot := common.Hash{}
		copy(withdrawalsRoot[:], buf[offset:offset+32])
		payload.WithdrawalsRoot = &withdrawalsRoot
		offset += 32
	}

	_ = offset // for future extensions: we keep the offset accurate for extensions

	if transactionsOffset > extraDataOffset+32 || transactionsOffset > scope {
		return fmt.Errorf("extra-data is too large: %d", transactionsOffset-extraDataOffset)
	}

	extraDataSize := transactionsOffset - extraDataOffset
	payload.ExtraData = make(BytesMax32, extraDataSize)
	copy(payload.ExtraData, buf[extraDataOffset:transactionsOffset])

	txs, err := unmarshalTransactions(buf[transactionsOffset:withdrawalsOffset])
	if err != nil {
		return fmt.Errorf("failed to unmarshal transactions list: %w", err)
	}
	payload.Transactions = txs

	if version.HasWithdrawals() {
		withdrawals, err := unmarshalWithdrawals(buf[withdrawalsOffset:l1InfoOffset])
		if err != nil {
			return fmt.Errorf("failed to unmarshal withdrawals list: %w", err)
		}
		payload.Withdrawals = &withdrawals
	}

	if version.HasL1Info() {
		l1Info := unmarshalL1Info(buf[l1InfoOffset:])
		payload.L1Info = l1Info
	}

	return nil
}

func unmarshalWithdrawals(in []byte) (types.Withdrawals, error) {
	result := types.Withdrawals{} // empty list by default, intentionally non-nil

	if len(in)%withdrawalSize != 0 {
		return nil, errors.New("invalid withdrawals data")
	}

	withdrawalCount := len(in) / withdrawalSize

	if withdrawalCount > maxWithdrawalsPerPayload {
		return nil, fmt.Errorf("too many withdrawals: %d > %d", withdrawalCount, maxWithdrawalsPerPayload)
	}

	offset := 0

	for range withdrawalCount {
		withdrawal := &types.Withdrawal{}

		withdrawal.Index = binary.LittleEndian.Uint64(in[offset : offset+8])
		offset += 8

		withdrawal.Validator = binary.LittleEndian.Uint64(in[offset : offset+8])
		offset += 8

		copy(withdrawal.Address[:], in[offset:offset+20])
		offset += 20

		withdrawal.Amount = binary.LittleEndian.Uint64(in[offset : offset+8])
		offset += 8

		result = append(result, withdrawal)
	}

	return result, nil
}

func unmarshalTransactions(in []byte) (txs []Data, err error) {
	scope := uint32(len(in))
	if scope == 0 { // empty txs list
		return make([]Data, 0), nil
	}
	if scope < 4 {
		return nil, fmt.Errorf("not enough scope to read first tx offset: %d", scope)
	}
	offset := uint32(0)
	firstTxOffset := binary.LittleEndian.Uint32(in[offset : offset+4])
	offset += 4
	if firstTxOffset%4 != 0 {
		return nil, fmt.Errorf("invalid first tx offset: %d, not a multiple of offset size", firstTxOffset)
	}
	if firstTxOffset > scope {
		return nil, fmt.Errorf("invalid first tx offset: %d, out of scope %d", firstTxOffset, scope)
	}
	txCount := firstTxOffset / 4
	if txCount > maxTransactionsPerPayload {
		return nil, fmt.Errorf("too many transactions: %d > %d", txCount, maxTransactionsPerPayload)
	}
	txs = make([]Data, txCount)
	currentTxOffset := firstTxOffset
	for i := range txCount {
		nextTxOffset := scope
		if i+1 < txCount {
			nextTxOffset = binary.LittleEndian.Uint32(in[offset : offset+4])
			offset += 4
		}
		if nextTxOffset < currentTxOffset || nextTxOffset > scope {
			return nil, fmt.Errorf("tx %d has bad next offset: %d, current is %d, scope is %d", i, nextTxOffset, currentTxOffset, scope)
		}
		currentTxSize := nextTxOffset - currentTxOffset
		txs[i] = make(Data, currentTxSize)
		copy(txs[i], in[currentTxOffset:nextTxOffset])
		currentTxOffset = nextTxOffset
	}
	return txs, nil
}

// unmarshalL1Info decodes the L1Info as SSZ type
func unmarshalL1Info(in []byte) *types.L1Info {
	scope := len(in)
	if scope == 0 {
		return nil
	}

	l1Info := &types.L1Info{}
	offset := uint32(0)
	l1Info.Number = binary.LittleEndian.Uint64(in[offset : offset+8])
	offset += 8
	l1Info.Time = binary.LittleEndian.Uint64(in[offset : offset+8])
	offset += 8
	copy(l1Info.BlockHash[:], in[offset:offset+32])
	offset += 32
	l1Info.SequenceNumber = binary.LittleEndian.Uint64(in[offset : offset+8])
	offset += 8
	copy(l1Info.BatcherAddr[:], in[offset:offset+20])
	offset += 20
	copy(l1Info.L1FeeOverhead[:], in[offset:offset+32])
	offset += 32
	copy(l1Info.L1FeeScalar[:], in[offset:offset+32])
	offset += 32
	l1Info.BaseFeeScalar = binary.LittleEndian.Uint32(in[offset : offset+4])
	offset += 4
	l1Info.BlobBaseFeeScalar = binary.LittleEndian.Uint32(in[offset : offset+4])
	offset += 4
	blobBaseFeeOffset := binary.LittleEndian.Uint32(in[offset : offset+4])
	offset += 4
	depositExclusionsOffset := binary.LittleEndian.Uint32(in[offset : offset+4])
	offset += 4

	l1Info.BaseFee = new(big.Int).SetBytes(in[offset:blobBaseFeeOffset])
	l1Info.BlobBaseFee = new(big.Int).SetBytes(in[blobBaseFeeOffset:depositExclusionsOffset])

	l1Info.DepositExclusions = types.MustBitmap(in[depositExclusionsOffset:])

	return l1Info
}

// UnmarshalSSZ decodes the ExecutionPayloadEnvelope as SSZ type
func (envelope *ExecutionPayloadEnvelope) UnmarshalSSZ(version BlockVersion, scope uint32, r io.Reader) error {
	if scope < common.HashLength {
		return fmt.Errorf("%w: %d", ErrScopeTooSmall, scope)
	}

	data := make([]byte, common.HashLength)
	n, err := r.Read(data)
	if err != nil || n != common.HashLength {
		return err
	}

	envelope.ParentBeaconBlockRoot = &common.Hash{}
	copy(envelope.ParentBeaconBlockRoot[:], data)

	// We stored the offsets of the variable length types in their position in the object, so we read those first
	data = make([]byte, 4)
	n, err = r.Read(data)
	if err != nil || n != 4 {
		return err
	}
	executionPayloadOffset := binary.LittleEndian.Uint32(data)

	data = make([]byte, 4)
	n, err = r.Read(data)
	if err != nil || n != 4 {
		return err
	}
	rejectPayloadMOffset := binary.LittleEndian.Uint32(data)

	data = make([]byte, 4)
	n, err = r.Read(data)
	if err != nil || n != 4 {
		return err
	}
	executionErrOffset := binary.LittleEndian.Uint32(data)

	var payload ExecutionPayload
	err = payload.UnmarshalSSZ(version, rejectPayloadMOffset-executionPayloadOffset, r)
	if err != nil {
		return err
	}

	envelope.ExecutionPayload = &payload

	// We calulcate the rejectedPayloadSize and ensure that it has a valid size
	rejectedPayloadSize := executionErrOffset - rejectPayloadMOffset
	if rejectedPayloadSize%32 != 0 {
		return fmt.Errorf("Invalid rejected payload size")
	}

	// If size==0 then this field was not present in the original object and should be nil
	if rejectedPayloadSize != 0 {
		numRejectedTransactions := rejectedPayloadSize / 32
		envelope.RejectedPayloadM = &RejectedPayloadMeta{TxsRejectedBySLS: make([]common.Hash, numRejectedTransactions)}
		for i := 0; i < int(numRejectedTransactions); i++ {
			bytes := make([]byte, 32)
			_, err = r.Read(bytes)
			if err != nil {
				return err
			}
			hash := common.Hash{}
			copy(hash[:], bytes)
			envelope.RejectedPayloadM.TxsRejectedBySLS[i] = hash
		}
	}

	// The size of this object should be the remaining
	executionErrSize := scope - executionErrOffset

	// If size==0 then this field was not present in the original object and should be nil
	if executionErrSize != 0 {
		bytes := make([]byte, executionErrSize)
		_, err = r.Read(bytes)
		if err != nil {
			return err
		}
		envelope.ExecutionErr = &ExecutionErr{Err: string(bytes)}
	}

	return nil
}

// MarshalSSZ encodes the ExecutionPayload as SSZ type
func (envelope *ExecutionPayloadEnvelope) MarshalSSZ(w io.Writer) (n int, err error) {
	if envelope.ExecutionPayload == nil {
		return 0, ErrMissingData
	}

	if envelope.ParentBeaconBlockRoot == nil {
		envelope.ParentBeaconBlockRoot = &common.Hash{}
	}

	// write parent beacon block root
	hashSize, err := w.Write(envelope.ParentBeaconBlockRoot[:])
	if err != nil || hashSize != common.HashLength {
		return 0, errors.New("unable to write parent beacon block hash")
	}

	// According to SSZ spec:  types with variable lengths, the actual data gets replaced by an "offset" value in that element's position in the serialized object.
	// https://ethereum.org/en/developers/docs/data-structures-and-encoding/ssz/#serialization
	// Therefore we first determine the size of each type with variable length and insert the offset of the element in the object position.
	payloadSize := envelope.ExecutionPayload.SizeSSZ()

	var rejectPayloadMSize uint32
	if envelope.RejectedPayloadM != nil {
		rejectPayloadMSize = envelope.RejectedPayloadM.SizeSSZ()
	}

	var executionErrSize uint32
	if envelope.ExecutionErr != nil {
		executionErrSize = envelope.ExecutionErr.SizeSSZ()
	}

	payloadOffset := make([]byte, 4)
	binary.LittleEndian.PutUint32(payloadOffset, executionPayloadEnvelopeFixedSize)
	_, err = w.Write(payloadOffset)
	if err != nil {
		return 0, errors.New("unable to write execution payload offset")
	}

	rejectPayloadMOffset := make([]byte, 4)
	binary.LittleEndian.PutUint32(rejectPayloadMOffset, executionPayloadEnvelopeFixedSize+payloadSize)
	_, err = w.Write(rejectPayloadMOffset)
	if err != nil {
		return 0, errors.New("unable to write rejected payload offset")
	}

	executionErrOffset := make([]byte, 4)
	binary.LittleEndian.PutUint32(executionErrOffset, executionPayloadEnvelopeFixedSize+payloadSize+rejectPayloadMSize)
	_, err = w.Write(executionErrOffset)
	if err != nil {
		return 0, errors.New("unable to write execution err offset")
	}

	_, err = envelope.ExecutionPayload.MarshalSSZ(w)
	if err != nil {
		return 0, err
	}

	if envelope.RejectedPayloadM != nil {
		_, err := envelope.RejectedPayloadM.MarshalSSZ(w)
		if err != nil {
			return 0, err
		}
	}

	if envelope.ExecutionErr != nil {
		_, err := envelope.ExecutionErr.MarshalSSZ(w)
		if err != nil {
			return 0, err
		}
	}

	return executionPayloadEnvelopeFixedSize + int(payloadSize+rejectPayloadMSize+executionErrSize), nil
}

func (r *RejectedPayloadMeta) MarshalSSZ(w io.Writer) (n int, err error) {
	offset := int(0)
	for _, t := range r.TxsRejectedBySLS {
		n, err := w.Write(t[:])
		if err != nil {
			return 0, errors.New("unable to write tx rejected by CCC")
		}
		offset += n
	}
	return offset, nil
}

func (r *RejectedPayloadMeta) SizeSSZ() (full uint32) {
	return uint32(len(r.TxsRejectedBySLS)) * 32
}

func (r *ExecutionErr) MarshalSSZ(w io.Writer) (n int, err error) {
	return w.Write([]byte(r.Err))
}

func (r *ExecutionErr) SizeSSZ() (fill uint32) {
	return uint32(len(r.Err))
}
