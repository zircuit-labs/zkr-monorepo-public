package engine

import (
	"context"
	"fmt"

	"github.com/zircuit-labs/l2-geth/log"

	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/derive"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/sync"
	"github.com/zircuit-labs/zkr-monorepo/op-service/event"
)

// ResetEngineRequestEvent requests the EngineResetDeriver to walk
// the L2 chain backwards until it finds a plausible unsafe head,
// and find an L2 safe block that is guaranteed to still be from the L1 chain.
type ResetEngineRequestEvent struct{}

func (ev ResetEngineRequestEvent) String() string {
	return "reset-engine-request"
}

type EngineResetDeriver struct {
	ctx     context.Context
	log     log.Logger
	cfg     *rollup.Config
	l1      derive.L1Fetcher
	l2      sync.L2Chain
	syncCfg *sync.Config

	// on startup, we check the smart contract once on engine reset
	checkedCrisisControlRequests bool

	emitter event.Emitter
}

func NewEngineResetDeriver(ctx context.Context, log log.Logger, cfg *rollup.Config,
	l1 derive.L1Fetcher, l2 sync.L2Chain, syncCfg *sync.Config,
) *EngineResetDeriver {
	return &EngineResetDeriver{
		ctx:     ctx,
		log:     log,
		cfg:     cfg,
		l1:      l1,
		l2:      l2,
		syncCfg: syncCfg,
	}
}

func (d *EngineResetDeriver) AttachEmitter(em event.Emitter) {
	d.emitter = em
}

func (d *EngineResetDeriver) OnEvent(ctx context.Context, ev event.Event) bool {
	switch ev.(type) {
	case ResetEngineRequestEvent:
		result, err := sync.FindL2Heads(d.ctx, d.cfg, d.l1, d.l2, d.log, d.syncCfg)
		if err != nil {
			d.emitter.Emit(ctx, rollup.ResetEvent{Err: fmt.Errorf("failed to find the L2 Heads to start from: %w", err)})
			return true
		}

		d.emitter.Emit(ctx, rollup.ForceResetEvent{
			LocalUnsafe: result.Unsafe,
			CrossUnsafe: result.Unsafe,
			LocalSafe:   result.Safe,
			CrossSafe:   result.Safe,
			Finalized:   result.Finalized,
		})

		if !d.checkedCrisisControlRequests {
			d.log.Info("Checking for active crisis control requests on startup")
			ccRequest, err := derive.GetActiveCrisisControlRequest(d.ctx, result.Safe, d.cfg, d.l2, d.l1, d.log)
			if err != nil {
				d.emitter.Emit(ctx, rollup.ResetEvent{Err: fmt.Errorf("failed to get active crisis control request: %w", err)})
				return true
			}

			d.checkedCrisisControlRequests = true
			if ccRequest != nil {
				d.log.Info("Detected active crisis control request on startup")
				d.emitter.Emit(ctx, CrisisControlEngineRequestEvent{Params: *ccRequest})
			} else {
				d.log.Info("No active crisis control request on startup found")
			}
		}
	default:
		return false
	}
	return true
}
