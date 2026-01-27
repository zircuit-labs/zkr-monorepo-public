package driver

import (
	"context"
	"fmt"
	gosync "sync"
	"time"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/log"

	"github.com/zircuit-labs/zkr-monorepo/op-node/p2p"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/clsync"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/derive"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/engine"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/finality"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/sequencing"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/status"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/sync"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/event"
)

// Deprecated: use eth.SyncStatus instead.
type SyncStatus = eth.SyncStatus

type Driver struct {
	statusTracker SyncStatusTracker

	*SyncDeriver

	sched *StepSchedulingDeriver

	emitter event.Emitter
	drain   Drain

	// Requests to block the event loop for synchronous execution to avoid reading an inconsistent state
	stateReq chan chan struct{}

	// Upon receiving a channel in this channel, the derivation pipeline is forced to be reset.
	// It tells the caller that the reset occurred by closing the passed in channel.
	forceReset chan chan struct{}

	// Driver config: verifier and sequencer settings.
	// May not be modified after starting the Driver.
	driverConfig *Config

	syncConfig *sync.Config
	// Interface to signal the L2 block range to sync.
	altSync AltSync

	// L2 Signals:
	sequencer sequencing.SequencerIface

	metrics Metrics
	log     log.Logger

	wg gosync.WaitGroup

	driverCtx    context.Context
	driverCancel context.CancelFunc

	upstreamFollowSource UpstreamFollowSource
}

// Start starts up the state loop.
// The loop will have been started iff err is not nil.
func (s *Driver) Start() error {
	log.Info("Starting driver", "sequencerEnabled", s.driverConfig.SequencerEnabled,
		"sequencerStopped", s.driverConfig.SequencerStopped)
	if s.driverConfig.SequencerEnabled {
		if err := s.sequencer.SetMaxSafeLag(s.driverCtx, s.driverConfig.SequencerMaxSafeLag); err != nil {
			return fmt.Errorf("failed to set sequencer max safe lag: %w", err)
		}
		if err := s.sequencer.Init(s.driverCtx, !s.driverConfig.SequencerStopped); err != nil {
			return fmt.Errorf("persist initial sequencer state: %w", err)
		}
	}

	s.wg.Add(1)
	go s.eventLoop()

	return nil
}

func (s *Driver) Close() error {
	s.driverCancel()
	s.wg.Wait()
	s.sequencer.Close()
	return nil
}

// the eventLoop responds to L1 changes and internal timers to produce L2 blocks.
func (s *Driver) eventLoop() {
	defer s.wg.Done()
	s.log.Info("State loop started")
	defer s.log.Info("State loop returned")

	defer s.driverCancel()

	// reqStep requests a derivation step nicely, with a delay if this is a reattempt, or not at all if we already scheduled a reattempt.
	reqStep := func() {
		s.emitter.Emit(s.driverCtx, StepReqEvent{})
	}

	// We call reqStep right away to finish syncing to the tip of the chain if we're behind.
	// reqStep will also be triggered when the L1 head moves forward or if there was a reorg on the
	// L1 chain that we need to handle.
	reqStep()

	sequencerTimer := time.NewTimer(0)
	var sequencerCh <-chan time.Time
	var prevTime time.Time
	// planSequencerAction updates the sequencerTimer with the next action, if any.
	// The sequencerCh is nil (indefinitely blocks on read) if no action needs to be performed,
	// or set to the timer channel if there is an action scheduled.
	planSequencerAction := func() {
		nextAction, ok := s.sequencer.NextAction()
		if !ok {
			if sequencerCh != nil {
				s.log.Info("Sequencer paused until new events")
			}
			sequencerCh = nil
			return
		}
		// avoid unnecessary timer resets
		if nextAction == prevTime {
			return
		}
		prevTime = nextAction
		sequencerCh = sequencerTimer.C
		if len(sequencerCh) > 0 { // empty if not already drained before resetting
			<-sequencerCh
		}
		delta := time.Until(nextAction)
		s.log.Info("Scheduled sequencer action", "delta", delta)
		sequencerTimer.Reset(delta)
	}

	// Create a ticker to check if there is a gap in the engine queue. Whenever
	// there is, we send requests to sync source to retrieve the missing payloads.
	syncCheckInterval := time.Duration(s.Config.BlockTime) * time.Second * 2
	altSyncTicker := time.NewTicker(syncCheckInterval)
	defer altSyncTicker.Stop()

	lastUnsafeL2 := s.Engine.UnsafeL2Head()

	followSource := s.SyncDeriver.SyncCfg.FollowSourceEnabled()

	resetAltSync := func(newHead eth.L2BlockRef, derivationReady bool) {
		s.log.Debug(
			"altSyncTicker reset",
			"head", newHead,
			"lastUnsafeL2", lastUnsafeL2,
			"derivationReady", derivationReady,
			"followSource", followSource,
		)
		lastUnsafeL2 = newHead
		altSyncTicker.Reset(syncCheckInterval)
	}

	// upstreamSyncTickerC drives the upstreamSyncTicker, which periodically reconciles
	// the state against upstream sources when derivation is disabled (upstreamFollowSource).
	//
	// In this mode, the node does not derive from L1; instead, it uses L1 as a mandatory
	// upstream anchor for its unsafe head, and imports safe/finalized state
	// from an external source. Since the normal derivation pipeline is inactive, reorg
	// detection must be performed here instead.
	var upstreamSyncTickerC <-chan time.Time
	if followSource {
		upstreamSyncTickerCheckInterval := time.Duration(s.SyncDeriver.Config.BlockTime) * time.Second * 2
		upstreamSyncTicker := time.NewTicker(upstreamSyncTickerCheckInterval)
		upstreamSyncTickerC = upstreamSyncTicker.C
		defer upstreamSyncTicker.Stop()
	}

	for {
		if s.driverCtx.Err() != nil { // don't try to schedule/handle more work when we are closing.
			return
		}

		planSequencerAction()

		head := s.SyncDeriver.Engine.UnsafeL2Head()
		derivationReady := s.SyncDeriver.Derivation.DerivationReady()

		if lastUnsafeL2 != head {
			// Unsafe head changed: reset alt-sync to avoid redundant L2 requests while syncing.
			resetAltSync(head, derivationReady)
		} else if !followSource && !derivationReady {
			// Derivation enabled but not yet ready: reset alt-sync while it catches up.
			resetAltSync(head, derivationReady)
		}

		select {
		case <-sequencerCh:
			s.Emitter.Emit(s.driverCtx, sequencing.SequencerActionEvent{})
		case <-altSyncTicker.C:
			// Check if there is a gap in the current unsafe payload queue.
			ctx, cancel := context.WithTimeout(s.driverCtx, time.Second*2)
			err := s.checkForGapInUnsafeQueue(ctx)
			cancel()
			if err != nil {
				s.log.Warn("failed to check for unsafe L2 blocks to sync", "err", err)
			}
		case <-upstreamSyncTickerC:
			s.followUpstream()
		case <-s.sched.NextDelayedStep():
			s.emitter.Emit(s.driverCtx, StepAttemptEvent{})
		case <-s.sched.NextStep():
			s.emitter.Emit(s.driverCtx, StepAttemptEvent{})
		case respCh := <-s.stateReq:
			respCh <- struct{}{}
		case respCh := <-s.forceReset:
			s.log.Warn("Derivation pipeline is manually reset")
			s.Derivation.Reset()
			s.metrics.RecordPipelineReset()
			close(respCh)
		case <-s.drain.Await():
			if err := s.drain.Drain(); err != nil {
				if s.driverCtx.Err() != nil {
					return
				} else {
					s.log.Error("unexpected error from event-draining", "err", err)
					s.Emitter.Emit(s.driverCtx, rollup.CriticalErrorEvent{
						Err: fmt.Errorf("unexpected error: %w", err),
					})
				}
			}
		case <-s.driverCtx.Done():
			return
		}
	}
}

type SyncDeriver struct {
	// The derivation pipeline is reset whenever we reorg.
	// The derivation pipeline determines the new l2Safe.
	Derivation DerivationPipeline

	SafeHeadNotifs rollup.SafeHeadListener // notified when safe head is updated

	CLSync CLSync

	// The engine controller is used by the sequencer & Derivation components.
	// We will also use it for EL sync in a future PR.
	Engine EngineController

	// Sync Mod Config
	SyncCfg *sync.Config

	Config *rollup.Config

	L1 L1Chain
	L2 L2Chain

	Emitter event.Emitter

	Log log.Logger

	Ctx context.Context
}

func (s *SyncDeriver) AttachEmitter(em event.Emitter) {
	s.Emitter = em
}

func (s *SyncDeriver) OnEvent(ctx context.Context, ev event.Event) bool {
	switch x := ev.(type) {
	case status.L1UnsafeEvent:
		// a new L1 head may mean we have the data to not get an EOF again.
		s.Emitter.Emit(ctx, StepReqEvent{})
	case finality.FinalizeL1Event:
		// On "safe" L1 blocks: no step, justified L1 information does not do anything for L2 derivation or status.
		// On "finalized" L1 blocks: we may be able to mark more L2 data as finalized now.
		s.Emitter.Emit(ctx, StepReqEvent{})
	case p2p.ReceivedBlockEvent:
		s.onIncomingP2PBlock(ctx, x.Envelope)
	case StepEvent:
		s.SyncStep()
	case rollup.ResetEvent:
		s.onResetEvent(ctx, x)
	case rollup.CrisisControlEvent:
		s.onCrisisControlEvent(ctx, x)
	case rollup.L1TemporaryErrorEvent:
		s.Log.Warn("L1 temporary error", "err", x.Err)
		s.Emitter.Emit(ctx, StepReqEvent{})
	case rollup.EngineTemporaryErrorEvent:
		s.Log.Warn("Engine temporary error", "err", x.Err)
		// Make sure that for any temporarily failed attributes we retry processing.
		// This will be triggered by a step. After appropriate backoff.
		s.Emitter.Emit(ctx, StepReqEvent{})
	case engine.EngineResetConfirmedEvent:
		s.onEngineConfirmedReset(ctx, x)
	case derive.DeriverIdleEvent:
		// Once derivation is idle the system is healthy
		// and we can wait for new inputs. No backoff necessary.
		s.Emitter.Emit(ctx, ResetStepBackoffEvent{})
	case derive.DeriverMoreEvent:
		// If there is more data to process,
		// continue derivation quickly
		s.Emitter.Emit(ctx, StepReqEvent{ResetBackoff: true})
	case engine.SafeDerivedEvent:
		s.onSafeDerivedBlock(ctx, x)
	case engine.ELSyncStartedEvent:
		s.onELSyncStarted()
	case derive.ProvideL1Traversal:
		s.Emitter.Emit(ctx, StepReqEvent{})

	default:
		return false
	}
	return true
}

func (s *SyncDeriver) onIncomingP2PBlock(ctx context.Context, envelope *eth.ExecutionPayloadEnvelope) {
	// If we are doing CL sync or done with engine syncing, fallback to the unsafe payload queue & CL P2P sync.
	if s.SyncCfg.SyncMode == sync.CLSync || !s.Engine.IsEngineSyncing() {
		s.Log.Info("Optimistically queueing unsafe L2 execution payload", "id", envelope.ExecutionPayload.ID())
		s.Emitter.Emit(ctx, clsync.ReceivedUnsafePayloadEvent{Envelope: envelope})
	} else if s.SyncCfg.SyncMode == sync.ELSync {
		ref, err := derive.PayloadToBlockRef(s.Config, envelope.ExecutionPayload)
		if err != nil {
			s.Log.Info("Failed to turn execution payload into a block ref", "id", envelope.ExecutionPayload.ID(), "err", err)
			return
		}
		if ref.Number <= s.Engine.UnsafeL2Head().Number {
			return
		}
		s.Log.Info("Optimistically inserting unsafe L2 execution payload to drive EL sync", "id", envelope.ExecutionPayload.ID())
		if err := s.Engine.InsertUnsafePayload(s.Ctx, envelope, ref); err != nil {
			s.Log.Warn("Failed to insert unsafe payload for EL sync", "id", envelope.ExecutionPayload.ID(), "err", err)
		}
	}
}

func (s *SyncDeriver) onSafeDerivedBlock(ctx context.Context, x engine.SafeDerivedEvent) {
	if s.SafeHeadNotifs != nil && s.SafeHeadNotifs.Enabled() {
		if err := s.SafeHeadNotifs.SafeHeadUpdated(x.Safe, x.DerivedFrom.ID()); err != nil {
			// At this point our state is in a potentially inconsistent state as we've updated the safe head
			// in the execution client but failed to post process it. Reset the pipeline so the safe head rolls back
			// a little (it always rolls back at least 1 block) and then it will retry storing the entry
			s.Emitter.Emit(ctx, rollup.ResetEvent{Err: fmt.Errorf("safe head notifications failed: %w", err)})
		}
	}
}

func (s *SyncDeriver) onELSyncStarted() {
	// The EL sync may progress the safe head in the EL without deriving those blocks from L1
	// which means the safe head db will miss entries so we need to remove all entries to avoid returning bad data
	s.Log.Warn("Clearing safe head db because EL sync started")
	if s.SafeHeadNotifs != nil {
		if err := s.SafeHeadNotifs.SafeHeadReset(eth.L2BlockRef{}); err != nil {
			s.Log.Error("Failed to notify safe-head reset when optimistically syncing")
		}
	}
}

func (s *SyncDeriver) onEngineConfirmedReset(ctx context.Context, x engine.EngineResetConfirmedEvent) {
	// If the listener update fails, we return,
	// and don't confirm the engine-reset with the derivation pipeline.
	// The pipeline will re-trigger a reset as necessary.
	if s.SafeHeadNotifs != nil {
		if err := s.SafeHeadNotifs.SafeHeadReset(x.LocalSafe); err != nil {
			s.Log.Error("Failed to warn safe-head notifier of safe-head reset", "safe", x.LocalSafe)
			return
		}
		if s.SafeHeadNotifs.Enabled() && x.LocalSafe.ID() == s.Config.Genesis.L2 {
			// The rollup genesis block is always safe by definition. So if the pipeline resets this far back we know
			// we will process all safe head updates and can record genesis as always safe from L1 genesis.
			// Note that it is not safe to use cfg.Genesis.L1 here as it is the block immediately before the L2 genesis
			// but the contracts may have been deployed earlier than that, allowing creating a dispute game
			// with a L1 head prior to cfg.Genesis.L1
			l1Genesis, err := s.L1.L1BlockRefByNumber(s.Ctx, 0)
			if err != nil {
				s.Log.Error("Failed to retrieve L1 genesis, cannot notify genesis as safe block", "err", err)
				return
			}
			if err := s.SafeHeadNotifs.SafeHeadUpdated(x.LocalSafe, l1Genesis.ID()); err != nil {
				s.Log.Error("Failed to notify safe-head listener of safe-head", "err", err)
				return
			}
		}
	}
	s.Emitter.Emit(ctx, derive.ConfirmPipelineResetEvent{})
}

func (s *SyncDeriver) onResetEvent(ctx context.Context, x rollup.ResetEvent) {
	// If the system corrupts, e.g. due to a reorg, simply reset it
	s.Log.Warn("Deriver system is resetting", "err", x.Err)
	s.Emitter.Emit(ctx, StepReqEvent{})
	s.Emitter.Emit(ctx, engine.ResetEngineRequestEvent{})
}

func (s *SyncDeriver) onCrisisControlEvent(ctx context.Context, x rollup.CrisisControlEvent) {
	s.Emitter.Emit(ctx, StepReqEvent{})
	s.Emitter.Emit(ctx, engine.CrisisControlEngineRequestEvent{Params: x.Params})
}

// SyncStep performs the sequence of encapsulated syncing steps.
// Warning: this sequence will be broken apart as outlined in op-node derivers design doc.
func (s *SyncDeriver) SyncStep() {
	s.Log.Debug("Sync process step")

	s.Emitter.Emit(s.Ctx, engine.TryBackupUnsafeReorgEvent{})

	s.Emitter.Emit(s.Ctx, engine.TryUpdateEngineEvent{})

	if s.Engine.IsEngineSyncing() {
		// The pipeline cannot move forwards if doing EL sync.
		s.Log.Debug("Rollup driver is backing off because execution engine is syncing.",
			"unsafe_head", s.Engine.UnsafeL2Head())
		s.Emitter.Emit(s.Ctx, ResetStepBackoffEvent{})
		return
	}

	if s.SyncCfg.FollowSourceEnabled() {
		if s.SyncCfg.NeedInitialResetEngine {
			// May need a single reset to trigger sequencer block building
			s.Engine.TryInitialResetEngineForSequencer(s.Ctx)
		}
		return
	}
	// Any now processed forkchoice updates will trigger CL-sync payload processing, if any payload is queued up.

	// Since we don't force attributes to be processed at this point,
	// we cannot safely directly trigger the derivation, as that may generate new attributes that
	// conflict with what attributes have not been applied yet.
	// Instead, we request the engine to repeat where its pending-safe head is at.
	// Upon the pending-safe signal the attributes deriver can then ask the pipeline
	// to generate new attributes, if no attributes are known already.
	s.Emitter.Emit(s.Ctx, engine.PendingSafeRequestEvent{})
}

// ResetDerivationPipeline forces a reset of the derivation pipeline.
// It waits for the reset to occur. It simply unblocks the caller rather
// than fully cancelling the reset request upon a context cancellation.
func (s *Driver) ResetDerivationPipeline(ctx context.Context) error {
	respCh := make(chan struct{}, 1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.forceReset <- respCh:
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-respCh:
			return nil
		}
	}
}

func (s *Driver) OnUnsafeL2Payload(ctx context.Context, payload *eth.ExecutionPayloadEnvelope) error {
	s.emitter.Emit(ctx, p2p.ReceivedBlockEvent{
		From:     "",
		Envelope: payload,
	})
	return nil
}

func (s *Driver) StartSequencer(ctx context.Context, blockHash common.Hash) error {
	return s.sequencer.Start(ctx, blockHash)
}

func (s *Driver) StopSequencer(ctx context.Context) (common.Hash, error) {
	return s.sequencer.Stop(ctx)
}

func (s *Driver) SequencerActive(ctx context.Context) (bool, error) {
	return s.sequencer.Active(), nil
}

func (s *Driver) OverrideLeader(ctx context.Context) error {
	return s.sequencer.OverrideLeader(ctx)
}

func (s *Driver) ConductorEnabled(ctx context.Context) (bool, error) {
	return s.sequencer.ConductorEnabled(ctx), nil
}

// SyncStatus blocks the driver event loop and captures the syncing status.
func (s *Driver) SyncStatus(ctx context.Context) (*eth.SyncStatus, error) {
	return s.statusTracker.SyncStatus(), nil
}

// BlockRefWithStatus blocks the driver event loop and captures the syncing status,
// along with an L2 block reference by number consistent with that same status.
// If the event loop is too busy and the context expires, a context error is returned.
func (s *Driver) BlockRefWithStatus(ctx context.Context, num uint64) (eth.L2BlockRef, *eth.SyncStatus, error) {
	resp := s.statusTracker.SyncStatus()
	if resp.FinalizedL2.Number >= num { // If finalized, we are certain it does not reorg, and don't have to lock.
		ref, err := s.L2.L2BlockRefByNumber(ctx, num)
		return ref, resp, err
	}
	wait := make(chan struct{})
	select {
	case s.stateReq <- wait:
		resp := s.statusTracker.SyncStatus()
		ref, err := s.L2.L2BlockRefByNumber(ctx, num)
		<-wait
		return ref, resp, err
	case <-ctx.Done():
		return eth.L2BlockRef{}, nil, ctx.Err()
	}
}

// checkForGapInUnsafeQueue checks if there is a gap in the unsafe queue and attempts to retrieve the missing payloads from an alt-sync method.
// WARNING: This is only an outgoing signal, the blocks are not guaranteed to be retrieved.
// Results are received through OnUnsafeL2Payload.
func (s *Driver) checkForGapInUnsafeQueue(ctx context.Context) error {
	start := s.Engine.UnsafeL2Head()
	end := s.CLSync.LowestQueuedUnsafeBlock()
	// Check if we have missing blocks between the start and end. Request them if we do.
	if end == (eth.L2BlockRef{}) {
		s.log.Debug("requesting sync with open-end range", "start", start)
		return s.altSync.RequestL2Range(ctx, start, eth.L2BlockRef{})
	} else if end.Number > start.Number+1 {
		s.log.Debug("requesting missing unsafe L2 block range", "start", start, "end", end, "size", end.Number-start.Number)
		return s.altSync.RequestL2Range(ctx, start, end)
	}
	return nil
}

// followUpstream reconciles the local engine state with upstream sources when
// derivation is disabled (FollowSource).
//
// In this mode, the driver does not derive L2 from L1. Instead, it:
// Uses the followTracker to fetch external safe / finalized / CurrentL1,
// validates that the external state is sane (e.g. finalized is not ahead
// of safe), and then updates the engine via FollowSource.
//
// This function is intended to be called periodically by a ticker and is a
// no-op while derivation is enabled or the EL is still performing its initial
// sync.
func (s *Driver) followUpstream() {
	if !s.syncConfig.FollowSourceEnabled() {
		return
	}
	if s.SyncDeriver.Engine.IsEngineSyncing() {
		// Do not interfere with initial EL Sync and wait until it is done
		return
	}
	status, err := s.upstreamFollowSource.GetFollowStatus(s.driverCtx)
	if err != nil {
		s.log.Warn("Follow Upstream: Failed to fetch status", "err", err)
		return
	}
	s.log.Info("Follow Upstream", "eSafe", status.SafeL2, "eFinalized", status.FinalizedL2, "eCurrentL1", status.CurrentL1)
	if status.FinalizedL2.Number > status.SafeL2.Number {
		s.log.Warn("Follow Upstream: Invalid external state, finalized is ahead of safe", "safe", status.SafeL2.Number, "finalized", status.FinalizedL2.Number)
		return
	}

	eSafeL1Origin, err := s.upstreamFollowSource.L1BlockRefByNumber(s.driverCtx, status.SafeL2.L1Origin.Number)
	if err != nil {
		s.log.Warn("Follow Upstream: Failed to look up L1 origin of external safe head", "err", err)
		return
	}
	if eSafeL1Origin.Hash != status.SafeL2.L1Origin.Hash {
		s.log.Warn(
			"Follow Upstream: Invalid external safe: L1 origin of external safe head mismatch",
			"actual", eSafeL1Origin,
			"expected", status.SafeL2.L1Origin,
		)
		return
	}

	eFinalizedL1Origin, err := s.upstreamFollowSource.L1BlockRefByNumber(s.driverCtx, status.FinalizedL2.L1Origin.Number)
	if err != nil {
		s.log.Warn("Follow Upstream: Failed to look up L1 origin of external finalized head", "err", err)
		return
	}
	if eFinalizedL1Origin.Hash != status.FinalizedL2.L1Origin.Hash {
		s.log.Warn(
			"Follow Upstream: Invalid external finalized: L1 origin of external finalized head mismatch",
			"actual", eFinalizedL1Origin,
			"expected", status.FinalizedL2.L1Origin,
		)
		return
	}

	if (status.CurrentL1 == eth.L1BlockRef{}) {
		s.log.Debug("Follow Upstream: CurrentL1 not available")
	} else {
		eCurrentL1, err := s.upstreamFollowSource.L1BlockRefByNumber(s.driverCtx, status.CurrentL1.Number)
		if err != nil {
			s.log.Warn("Follow Upstream: Failed to look up external currentL1", "err", err)
			return
		}
		if eCurrentL1.Hash != status.CurrentL1.Hash {
			s.log.Warn(
				"Follow Upstream: Invalid external CurrentL1: L1 head mismatch",
				"actual", eCurrentL1,
				"expected", status.CurrentL1,
			)
			return
		}

		s.log.Debug("Follow Upstream: Inject L1 Info", "currentL1", status.CurrentL1)
		s.emitter.Emit(s.driverCtx, derive.DeriverL1StatusEvent{Origin: status.CurrentL1})
	}
	// Only reach this point if all L1 checks passed
	s.SyncDeriver.Engine.FollowSource(status.SafeL2, status.FinalizedL2)
}
