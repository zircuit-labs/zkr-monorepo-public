package derive

import (
	"context"
	"testing"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"

	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testutils"
)

func TestCrisisControlRequestValidity(t *testing.T) {
	blocks := testutils.GenerateRandomChain(10)
	// start the fork on block 5
	taurusTime := uint64(20)
	cfg := &rollup.Config{
		Genesis: rollup.Genesis{
			L2Time: 10,
		},
		BlockTime:  2,
		TaurusTime: &taurusTime,
	}

	tests := []struct {
		name      string
		ccRequest rollup.CrisisControlParams
		safeHead  *eth.L2BlockRef
		result    CrisisControlRequestValidity
		wantErr   bool
	}{
		{
			name: "invalid due to genesis crisis control",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    0,
				EndNum:      3,
				StartHash:   blocks[0].Hash(),
				EndHash:     blocks[3].Hash(),
				TxHashL1BlockNumbers: []uint64{3},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: nil,
			result:   CrisisControlRequestInvalid,
			wantErr:  true,
		},
		{
			name: "valid",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    5,
				EndNum:      7,
				StartHash:   blocks[5].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{3},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: nil,
			result:   CrisisControlRequestValid,
			wantErr:  false,
		},
		{
			name: "valid with non-nil safe head",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    5,
				EndNum:      7,
				StartHash:   blocks[5].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{3},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: &eth.L2BlockRef{
				Hash:   blocks[8].Hash(), // safe head is > endNum
				Number: 8,
			},
			result:  CrisisControlRequestValid,
			wantErr: false,
		},
		{
			name: "invalid with endNum exceeding safeHead",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    5,
				EndNum:      7,
				StartHash:   blocks[5].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{3},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: &eth.L2BlockRef{
				Hash:   blocks[6].Hash(),
				Number: 6,
			},
			result:  CrisisControlRequestInvalid,
			wantErr: true,
		},
		{
			name: "invalid with start num less than fork",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    4,
				EndNum:      7,
				StartHash:   blocks[4].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{3},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: nil,
			result:   CrisisControlRequestInvalid,
			wantErr:  true,
		},
		{
			name: "invalid without tx hash l1 blocks",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    4,
				EndNum:      7,
				StartHash:   blocks[4].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: nil,
			result:   CrisisControlRequestInvalid,
			wantErr:  true,
		},
		{
			name: "invalid non-ascending tx hash l1 blocks",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    4,
				EndNum:      7,
				StartHash:   blocks[4].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{5, 4},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: nil,
			result:   CrisisControlRequestInvalid,
			wantErr:  true,
		},
		{
			name: "valid with repeating ascending tx hash l1 blocks",
			ccRequest: rollup.CrisisControlParams{
				StartNum:    5,
				EndNum:      7,
				StartHash:   blocks[5].Hash(),
				EndHash:     blocks[7].Hash(),
				TxHashL1BlockNumbers: []uint64{4, 4, 5, 5, 6},
				FilteredTxs: make(map[common.Hash]struct{}),
			},
			safeHead: &eth.L2BlockRef{
				Hash:   blocks[8].Hash(), // safe head is > endNum
				Number: 8,
			},
			result:   CrisisControlRequestValid,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Log("testing " + tt.name)

			mockL2Source := &testutils.MockL2Client{}
			actualStartBlockRef := eth.L2BlockRef{
				Hash:   blocks[tt.ccRequest.StartNum].Hash(),
				Number: tt.ccRequest.StartNum,
				Time:   cfg.Genesis.L2Time + tt.ccRequest.StartNum*cfg.BlockTime,
			}
			actualEndBlockRef := eth.L2BlockRef{
				Hash:   blocks[tt.ccRequest.EndNum].Hash(),
				Number: tt.ccRequest.EndNum,
				Time:   cfg.Genesis.L2Time + tt.ccRequest.EndNum*cfg.BlockTime,
			}
			mockL2Source.ExpectL2BlockRefByHash(tt.ccRequest.StartHash, actualStartBlockRef, nil)
			mockL2Source.ExpectL2BlockRefByHash(tt.ccRequest.EndHash, actualEndBlockRef, nil)

			actual, err := GetCrisisControlRequestValidity(context.Background(), &tt.ccRequest, cfg, mockL2Source, tt.safeHead)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetCrisisControlRequestValidity() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if actual != tt.result {
				t.Errorf("GetCrisisControlRequestValidity() = %v, want %v", actual, tt.result)
			}
		})
	}
}
