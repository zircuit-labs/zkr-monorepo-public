package derive

import (
	"encoding/binary"
	"fmt"

	"github.com/zircuit-labs/l2-geth/consensus/misc/eip1559"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
)

// PayloadToBlockRef extracts the essential L2BlockRef information from an execution payload,
// falling back to genesis information if necessary.
func PayloadToBlockRef(rollupCfg *rollup.Config, payload *eth.ExecutionPayload) (eth.L2BlockRef, error) {
	genesis := &rollupCfg.Genesis
	var l1Origin eth.BlockID
	var sequenceNumber uint64
	if uint64(payload.BlockNumber) == genesis.L2.Number {
		if payload.BlockHash != genesis.L2.Hash {
			return eth.L2BlockRef{}, fmt.Errorf("expected L2 genesis hash to match L2 block at genesis block number %d: %s <> %s", genesis.L2.Number, payload.BlockHash, genesis.L2.Hash)
		}
		l1Origin = genesis.L1
		sequenceNumber = 0
	} else {
		if payload.L1Info == nil {
			info, err := L1InfoFromExecutionPayload(rollupCfg, payload)
			if err != nil {
				return eth.L2BlockRef{}, fmt.Errorf("failed to derive L1 block info from execution payload: %w", err)
			}
			l1Origin = eth.BlockID{Hash: info.BlockHash, Number: info.Number}
			sequenceNumber = info.SequenceNumber
		} else {
			l1Origin = eth.BlockID{Hash: payload.L1Info.BlockHash, Number: payload.L1Info.Number}
			sequenceNumber = payload.L1Info.SequenceNumber
		}
	}

	return eth.L2BlockRef{
		Hash:           payload.BlockHash,
		Number:         uint64(payload.BlockNumber),
		ParentHash:     payload.ParentHash,
		Time:           uint64(payload.Timestamp),
		L1Origin:       l1Origin,
		SequenceNumber: sequenceNumber,
	}, nil
}

func PayloadToSystemConfig(rollupCfg *rollup.Config, payload *eth.ExecutionPayload) (eth.SystemConfig, error) {
	if uint64(payload.BlockNumber) == rollupCfg.Genesis.L2.Number {
		if payload.BlockHash != rollupCfg.Genesis.L2.Hash {
			return eth.SystemConfig{}, fmt.Errorf(
				"expected L2 genesis hash to match L2 block at genesis block number %d: %s <> %s",
				rollupCfg.Genesis.L2.Number, payload.BlockHash, rollupCfg.Genesis.L2.Hash)
		}
		return rollupCfg.Genesis.SystemConfig, nil
	}

	var info *L1BlockInfo

	if payload.L1Info == nil {
		var err error
		info, err = L1InfoFromExecutionPayload(rollupCfg, payload)
		if err != nil {
			return eth.SystemConfig{}, fmt.Errorf("failed to derive L1 block info from execution payload: %w", err)
		}
	} else {
		// Copy the L1Info to avoid modifying the original.
		l1Info := *payload.L1Info
		info = NewL1BlockInfo(&l1Info)
	}

	if isEcotoneButNotFirstBlock(rollupCfg, uint64(payload.Timestamp)) {
		// Translate Ecotone values back into encoded scalar if needed.
		// We do not know if it was derived from a v0 or v1 scalar,
		// but v1 is fine, a 0 blob base fee has the same effect.
		info.L1FeeScalar[0] = 1
		binary.BigEndian.PutUint32(info.L1FeeScalar[24:28], info.BlobBaseFeeScalar)
		binary.BigEndian.PutUint32(info.L1FeeScalar[28:32], info.BaseFeeScalar)
	}

	r := eth.SystemConfig{
		BatcherAddr: info.BatcherAddr,
		Overhead:    info.L1FeeOverhead,
		Scalar:      info.L1FeeScalar,
		GasLimit:    uint64(payload.GasLimit),
	}

	if rollupCfg.IsHolocene(uint64(payload.Timestamp)) {
		if err := eip1559.ValidateHoloceneExtraData(payload.ExtraData); err != nil {
			return eth.SystemConfig{}, err
		}
		d, e := eip1559.DecodeHoloceneExtraData(payload.ExtraData)
		copy(r.EIP1559Params[:], eip1559.EncodeHolocene1559Params(d, e))
	}

	if rollupCfg.IsIsthmus(uint64(payload.Timestamp)) {
		r.OperatorFeeParams = eth.EncodeOperatorFeeParams(eth.OperatorFeeParams{
			Scalar:   info.OperatorFeeScalar,
			Constant: info.OperatorFeeConstant,
		})
	}

	return r, nil
}
