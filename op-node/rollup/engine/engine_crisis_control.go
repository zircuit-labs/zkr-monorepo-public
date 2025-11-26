package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"

	ethereum "github.com/zircuit-labs/l2-geth"
	"github.com/zircuit-labs/l2-geth/log"

	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/derive"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/sync"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/event"
	"github.com/zircuit-labs/zkr-monorepo/op-service/retry"
)

type CrisisControlEngineRequestEvent struct {
	Params rollup.CrisisControlParams
}

func (ev CrisisControlEngineRequestEvent) String() string {
	return "crisis-control-engine-request"
}

type EngineCrisisControlDeriver struct {
	ctx        context.Context
	log        log.Logger
	cfg        *rollup.Config
	l1         sync.L1Chain
	l2         sync.L2Chain
	ccRequests []derive.CrisisControl

	emitter event.Emitter
}

func NewEngineCrisisControlDeriver(ctx context.Context, log log.Logger, cfg *rollup.Config,
	l1 sync.L1Chain, l2 sync.L2Chain, syncCfg *sync.Config,
) *EngineCrisisControlDeriver {
	return &EngineCrisisControlDeriver{
		ctx:        ctx,
		log:        log,
		cfg:        cfg,
		l1:         l1,
		l2:         l2,
		ccRequests: make([]derive.CrisisControl, 0),
	}
}

func (d *EngineCrisisControlDeriver) AttachEmitter(em event.Emitter) {
	d.emitter = em
}

func (d *EngineCrisisControlDeriver) OnEvent(ctx context.Context, ev event.Event) bool {
	switch x := ev.(type) {
	case CrisisControlEngineRequestEvent:
		d.onCrisisControlEngineRequest(ctx, x)
	case InvalidPayloadAttributesEvent:
		d.onInvalidPayloadAttributes(ctx, x)
	default:
		return false
	}
	return true
}

func (d *EngineCrisisControlDeriver) onCrisisControlEngineRequest(ctx context.Context, x CrisisControlEngineRequestEvent) {
	// if we have the same request already it means we just re-derived the event again
	// and already acted on it.
	// we initially only kept the last request to check against duplicates but this does
	// not work for edge cases where there are two (or more) subsequent requests and the
	// L1 block is reset on the second request far enough back where it will hit the first
	// request receipt again. If this happens and we only compare against the lastest request,
	// we will end up in a loop
	if slices.ContainsFunc(d.ccRequests, func(cc derive.CrisisControl) bool { return cc.Params.Equals(x.Params) }) {
		d.log.Warn("ignoring duplicate crisis control request", "request", x.Params)
		return
	}

	// first collect all of the L2 headers for the interval to ensure we have the hashes
	// for the derivation from L1
	blocks, err := derive.FindOldBlockHeaders(d.ctx, d.l2, d.log, x.Params)
	if err != nil {
		d.emitter.Emit(ctx, rollup.CriticalErrorEvent{Err: fmt.Errorf("unable to find old block headers for crisis control: %w", err)})
		return
	}

	ccActive, err := d.IsCrisisControlAlreadyActive(x.Params)
	if err != nil {
		d.emitter.Emit(ctx, rollup.CriticalErrorEvent{Err: fmt.Errorf("unable to determine if crisis control is already active: %w", err)})
		return
	}

	prevFinalizedBlock, err := d.GetPreviouslyFinalizedBlock(ccActive, blocks)
	if err != nil {
		d.emitter.Emit(ctx, rollup.CriticalErrorEvent{Err: fmt.Errorf("unable to find previously finalized block for crisis control: %w", err)})
		return
	}

	d.ccRequests = append(d.ccRequests, derive.CrisisControl{OldBlocks: blocks, Params: x.Params, PrevFinalizedBlock: prevFinalizedBlock})
	// send out the parameters for the request
	d.emitter.Emit(ctx, derive.StartCrisisControlEvent{CrisisControl: d.ccRequests[len(d.ccRequests)-1]})

	// if we are mid request there is nothing to do but log it
	if ccActive {
		d.log.Info("No reset required for crisis control")
	} else {
		d.log.Info("Resetting to start block for crisis control")
		// determine the finalized block to use for the reset
		// we use the current finalized block if it is a block that comes before
		// the request start block or the request start block otherwise
		finalizedBlock := prevFinalizedBlock
		if finalizedBlock.Number > blocks[0].Number {
			finalizedBlock = blocks[0]
		}

		// reset the chain back to the initial block
		d.emitter.Emit(ctx, rollup.ForceResetEvent{
			LocalUnsafe: blocks[0],
			LocalSafe:   blocks[0],
			CrossSafe:   blocks[0],
			Finalized:   finalizedBlock,
		})
	}
}

// determines if the attributes are in the latest crisis control request interval
func (d *EngineCrisisControlDeriver) AttrsInCurrentCrisisControlInterval(attrs *derive.AttributesWithParent) bool {
	if len(d.ccRequests) == 0 {
		return false
	}

	if attrs.DerivedFrom == (eth.L1BlockRef{}) {
		// from sequencing
		return false
	}

	ccRequest := d.ccRequests[len(d.ccRequests)-1]
	return attrs.Parent.Number >= ccRequest.Params.StartNum &&
		attrs.Parent.Number < ccRequest.Params.EndNum;
}

func (d *EngineCrisisControlDeriver) onInvalidPayloadAttributes(ctx context.Context, x InvalidPayloadAttributesEvent) {

	if !d.AttrsInCurrentCrisisControlInterval(x.Attributes) {
		return
	}

	ccRequest := d.ccRequests[len(d.ccRequests)-1]
	// if we get an invalid payload during derivation inside the crisis control interval,
	// the request becomes invalid and we restore the pre-request blocks
	if x.Attributes.Parent.Number >= ccRequest.Params.StartNum &&
		x.Attributes.Parent.Number < ccRequest.Params.EndNum {
		last := len(ccRequest.OldBlocks) - 1

		d.log.Warn("got invalid payload inside of crisis control interval, trying to reset to pre-request blocks",
			"reset_start", ccRequest.OldBlocks[0],
			"reset_end", ccRequest.OldBlocks[last])

		// if the previous finalized block came before the crisis control start,
		// reset to this block instead of using the potentially newer request.Start block
		finalizedBlockReset := ccRequest.PrevFinalizedBlock
		if finalizedBlockReset.Number > ccRequest.OldBlocks[0].Number {
			finalizedBlockReset = ccRequest.OldBlocks[0]
		}

		// reset to the start state of the crisis control to undo any potential changes during the request
		d.emitter.Emit(ctx, rollup.ForceResetEvent{
			LocalUnsafe: ccRequest.OldBlocks[0],
			LocalSafe:   ccRequest.OldBlocks[0],
			CrossSafe:   ccRequest.OldBlocks[0],
			Finalized:   finalizedBlockReset,
		})

		// then immediately forward to the old blocks we had prior to the request
		d.emitter.Emit(ctx, rollup.ForceResetEvent{
			LocalUnsafe: ccRequest.OldBlocks[last],
			LocalSafe:   ccRequest.OldBlocks[last],
			CrossSafe:   ccRequest.OldBlocks[last],
			Finalized:   ccRequest.PrevFinalizedBlock,
		})
	}
}

// determine whether a crisis control is already active (means we must have restarted op-node mid crisis control derivation).
func (d *EngineCrisisControlDeriver) IsCrisisControlAlreadyActive(params rollup.CrisisControlParams) (bool, error) {
	// check if we have the EndNum of the request. If we do not, we must have an active crisis control already
	endBlock, err := retry.Do(d.ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L2BlockRef, error) { return d.l2.L2BlockRefByNumber(d.ctx, params.EndNum) })
	if err != nil {
		d.log.Debug("Got error from L2BlockRefByNumber", "err", err)
		// if we don't have this block, it means we must be inside the crisis control
		if errors.Is(err, ethereum.NotFound) {
			return true, nil
		}
		return false, err
	} else {
		d.log.Debug("Got end block by number", "endblock_hash", endBlock.Hash, "request_hash", params.EndHash)
		// if we have the end block, check if the block hash matches the pre-request hash.
		// in case it does not match, we must be mid crisis control already
		return endBlock.Hash != params.EndHash, nil
	}
}

func (d *EngineCrisisControlDeriver) GetPreviouslyFinalizedBlock(ccActive bool, oldBlocks []eth.L2BlockRef) (eth.L2BlockRef, error) {
	finalizedBlock, err := retry.Do(d.ctx, retry.DefaultApiRetries, retry.FastExponential(), func() (eth.L2BlockRef, error) { return d.l2.L2BlockRefByLabel(d.ctx, eth.Finalized) })
	if err != nil {
		return eth.L2BlockRef{}, err
	}
	// no crisis control active so we can just take the current one as is
	if !ccActive {
		return finalizedBlock, nil
	}

	// we have an active crisis control, so we cannot determine the pre-request finalized block.
	// Since it is not easy to determine the L1 block an L2 batch is based on, we just use the start
	// block of the request for best effort here. This is only relevant in an edge case where
	// all of the following conditions hold
	// 1) the start block of the request is not yet finalized
	// 2) op-node restarts during the crisis control derivation
	// 3) the crisis control derivation encounters an invalid payload, triggering a reset back to the pre-request state
	return oldBlocks[0], err
}
