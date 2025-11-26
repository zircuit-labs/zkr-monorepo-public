package sequencing

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/rand" // nosemgrep
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/common/hexutil"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/l2-geth/log"

	"github.com/zircuit-labs/zkr-monorepo/op-bindings/predeploys"
	"github.com/zircuit-labs/zkr-monorepo/op-node/metrics"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/conductor"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/derive"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup/engine"
	"github.com/zircuit-labs/zkr-monorepo/op-service/clock"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
	"github.com/zircuit-labs/zkr-monorepo/op-service/event"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testlog"
	"github.com/zircuit-labs/zkr-monorepo/op-service/testutils"
)

type FakeAttributesBuilder struct {
	cfg *rollup.Config
	rng *rand.Rand
}

// used to put the L1 origin into the data-tx, without all the deposit-tx complexity, for testing purposes.
func encodeID(id eth.BlockID) []byte {
	var out [32 + 8]byte
	copy(out[:32], id.Hash[:])
	binary.BigEndian.PutUint64(out[32:], id.Number)
	return out[:]
}

func decodeID(data []byte) eth.BlockID {
	return eth.BlockID{
		Hash:   common.Hash(data[:32]),
		Number: binary.BigEndian.Uint64(data[32:]),
	}
}

func (m *FakeAttributesBuilder) PreparePayloadAttributes(ctx context.Context,
	l2Parent eth.L2BlockRef, epoch eth.BlockID, exclusions *types.Bitmap,
) (attrs *eth.PayloadAttributes, err error) {
	gasLimit := eth.Uint64Quantity(30_000_000)
	attrs = &eth.PayloadAttributes{
		Timestamp:             eth.Uint64Quantity(l2Parent.Time + m.cfg.BlockTime),
		PrevRandao:            eth.Bytes32(testutils.RandomHash(m.rng)),
		SuggestedFeeRecipient: predeploys.SequencerFeeVaultAddr,
		Withdrawals:           nil,
		ParentBeaconBlockRoot: nil,
		Transactions:          []eth.Data{encodeID(epoch)}, // simplified replacement for L1-info tx.
		NoTxPool:              false,
		GasLimit:              &gasLimit,
	}

	if m.cfg.IsEcotone(uint64(attrs.Timestamp)) {
		r := testutils.RandomHash(m.rng)
		attrs.ParentBeaconBlockRoot = &r
	}
	return attrs, nil
}

var _ derive.AttributesBuilder = (*FakeAttributesBuilder)(nil)

type FakeL1OriginSelector struct {
	request    eth.L2BlockRef
	l1OriginFn func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error)
}

func (f *FakeL1OriginSelector) FindL1Origin(ctx context.Context, l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
	f.request = l2Head
	return f.l1OriginFn(l2Head)
}

var _ L1OriginSelectorIface = (*FakeL1OriginSelector)(nil)

type BasicSequencerStateListener struct {
	active bool
}

func (b *BasicSequencerStateListener) SequencerStarted() error {
	b.active = true
	return nil
}

func (b *BasicSequencerStateListener) SequencerStopped() error {
	b.active = false
	return nil
}

var _ SequencerStateListener = (*BasicSequencerStateListener)(nil)

// FakeConductor is a no-op conductor that assumes this node is the leader sequencer.
type FakeConductor struct {
	closed    bool
	leader    bool
	committed *eth.ExecutionPayloadEnvelope
}

var _ conductor.SequencerConductor = &FakeConductor{}

func (c *FakeConductor) Enabled(ctx context.Context) bool {
	return true
}

func (c *FakeConductor) Leader(ctx context.Context) (bool, error) {
	return c.leader, nil
}

func (c *FakeConductor) CommitUnsafePayload(ctx context.Context, payload *eth.ExecutionPayloadEnvelope) error {
	c.committed = payload
	return nil
}

func (c *FakeConductor) OverrideLeader(ctx context.Context) error {
	c.leader = true
	return nil
}

func (c *FakeConductor) Close() {
	c.closed = true
}

type FakeAsyncGossip struct {
	payload *eth.ExecutionPayloadEnvelope
	started bool
	stopped bool
}

func (f *FakeAsyncGossip) Gossip(payload *eth.ExecutionPayloadEnvelope) {
	f.payload = payload
}

func (f *FakeAsyncGossip) Get() *eth.ExecutionPayloadEnvelope {
	return f.payload
}

func (f *FakeAsyncGossip) Clear() {
	f.payload = nil
}

func (f *FakeAsyncGossip) Stop() {
	f.stopped = true
}

func (f *FakeAsyncGossip) Start() {
	f.started = true
}

var _ AsyncGossiper = (*FakeAsyncGossip)(nil)

// TestSequencer_StartStop runs through start/stop state back and forth to test state changes.
func TestSequencer_StartStop(t *testing.T) {
	logger := testlog.Logger(t, log.LevelError)
	seq, deps := createSequencer(logger)
	emitter := &testutils.MockEmitter{}
	seq.AttachEmitter(emitter)

	// Allow the sequencer to be the leader.
	// This is checked, since we start sequencing later, after initialization.
	// Also see issue #11121 for context: the conductor is checked by the infra, when initialized in active state.
	deps.conductor.leader = true

	emitter.ExpectOnce(engine.ForkchoiceRequestEvent{})
	require.NoError(t, seq.Init(context.Background(), false))
	emitter.AssertExpectations(t)
	require.False(t, deps.conductor.closed, "conductor is ready")
	require.True(t, deps.asyncGossip.started, "async gossip is always started on initialization")
	require.False(t, deps.seqState.active, "sequencer not active yet")

	// latest refs should all be empty
	require.Equal(t, common.Hash{}, seq.latest.Ref.Hash)
	require.Equal(t, common.Hash{}, seq.latestSealed.Hash)
	require.Equal(t, common.Hash{}, seq.latestHead.Hash)

	// update the latestSealed
	envelope := &eth.ExecutionPayloadEnvelope{
		ExecutionPayload: &eth.ExecutionPayload{},
	}
	emitter.ExpectOnce(engine.PayloadProcessEvent{
		Envelope: envelope,
		Ref:      eth.L2BlockRef{Hash: common.Hash{0xaa}},
	})
	seq.OnEvent(context.Background(), engine.BuildSealedEvent{
		Envelope: envelope,
		Ref:      eth.L2BlockRef{Hash: common.Hash{0xaa}},
	})
	require.Equal(t, common.Hash{0xaa}, seq.latest.Ref.Hash)
	require.Equal(t, common.Hash{0xaa}, seq.latestSealed.Hash)
	require.Equal(t, common.Hash{}, seq.latestHead.Hash)

	// update latestHead
	emitter.AssertExpectations(t)
	seq.OnEvent(context.Background(), engine.ForkchoiceUpdateEvent{
		UnsafeL2Head:    eth.L2BlockRef{Hash: common.Hash{0xaa}},
		SafeL2Head:      eth.L2BlockRef{},
		FinalizedL2Head: eth.L2BlockRef{},
	})
	require.Equal(t, common.Hash{0xaa}, seq.latest.Ref.Hash)
	require.Equal(t, common.Hash{0xaa}, seq.latestSealed.Hash)
	require.Equal(t, common.Hash{0xaa}, seq.latestHead.Hash)

	require.False(t, seq.Active())
	// no action scheduled
	_, ok := seq.NextAction()
	require.False(t, ok)

	require.NoError(t, seq.Start(context.Background(), common.Hash{0xaa}))
	require.True(t, seq.Active())
	require.True(t, deps.seqState.active, "sequencer signaled it is active")

	// sequencer is active now, it should schedule work
	_, ok = seq.NextAction()
	require.True(t, ok)

	// can't activate again before stopping
	err := seq.Start(context.Background(), common.Hash{0xaa})
	require.ErrorIs(t, err, ErrSequencerAlreadyStarted)

	head, err := seq.Stop(context.Background())
	require.NoError(t, err)
	require.Equal(t, head, common.Hash{0xaa})
	require.False(t, deps.seqState.active, "sequencer signaled it is no longer active")

	_, err = seq.Stop(context.Background())
	require.ErrorIs(t, err, ErrSequencerAlreadyStopped)

	// need to resume from the last head
	err = seq.Start(context.Background(), common.Hash{0xbb})
	require.ErrorContains(t, err, "block hash does not match")

	// can start again from head that it left
	err = seq.Start(context.Background(), head)
	require.NoError(t, err)
}

func TestSequencerBuild(t *testing.T) {
	logger := testlog.Logger(t, log.LevelError)
	seq, deps := createSequencer(logger)
	testClock := clock.NewSimpleClock()
	seq.timeNow = testClock.Now
	testClock.SetTime(30000)
	emitter := &testutils.MockEmitter{}
	seq.AttachEmitter(emitter)

	// Init will request a forkchoice update
	emitter.ExpectOnce(engine.ForkchoiceRequestEvent{})
	require.NoError(t, seq.Init(context.Background(), true))
	emitter.AssertExpectations(t)
	require.True(t, seq.Active(), "started in active mode")

	// It will request a forkchoice update, it needs the head before being able to build on top of it
	emitter.ExpectOnce(engine.ForkchoiceRequestEvent{})
	seq.OnEvent(context.Background(), SequencerActionEvent{})
	emitter.AssertExpectations(t)

	// Now send the forkchoice data, for the sequencer to learn what to build on top of.
	head := eth.L2BlockRef{
		Hash:   common.Hash{0x22},
		Number: 100,
		L1Origin: eth.BlockID{
			Hash:   common.Hash{0x11, 0xa},
			Number: 1000,
		},
		Time: uint64(testClock.Now().Unix()),
	}
	seq.OnEvent(context.Background(), engine.ForkchoiceUpdateEvent{UnsafeL2Head: head})
	emitter.AssertExpectations(t)

	// pretend we progress to the next L1 origin, catching up with the L2 time
	l1Origin := eth.L1BlockRef{
		Hash:       common.Hash{0x11, 0xb},
		ParentHash: common.Hash{0x11, 0xa},
		Number:     1001,
		Time:       29998,
	}
	deps.l1OriginSelector.l1OriginFn = func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
		return l1Origin, nil
	}
	var sentAttributes *derive.AttributesWithParent
	emitter.ExpectOnceRun(func(ev event.Event) {
		x, ok := ev.(engine.BuildStartEvent)
		require.True(t, ok)
		require.Equal(t, head, x.Attributes.Parent)
		require.Equal(t, head.Time+deps.cfg.BlockTime, uint64(x.Attributes.Attributes.Timestamp))
		require.Equal(t, eth.L1BlockRef{}, x.Attributes.DerivedFrom)
		sentAttributes = x.Attributes
	})
	seq.OnEvent(context.Background(), SequencerActionEvent{})
	emitter.AssertExpectations(t)

	// pretend we are already 150ms into the block-window when starting building
	startedTime := time.Unix(int64(head.Time), 0).Add(time.Millisecond * 150)
	testClock.Set(startedTime)
	payloadInfo := eth.PayloadInfo{
		ID:        eth.PayloadID{0x42},
		Timestamp: head.Time + deps.cfg.BlockTime,
	}
	seq.OnEvent(context.Background(), engine.BuildStartedEvent{
		Info:         payloadInfo,
		BuildStarted: startedTime,
		Parent:       head,
		Concluding:   false,
		DerivedFrom:  eth.L1BlockRef{},
	})
	// The sealing should now be scheduled as next action.
	// We expect to seal just before the block-time boundary, leaving enough time for the sealing itself.
	sealTargetTime, ok := seq.NextAction()
	require.True(t, ok)
	buildDuration := sealTargetTime.Sub(time.Unix(int64(head.Time), 0))
	require.Equal(t, (time.Duration(deps.cfg.BlockTime)*time.Second)-sealingDuration, buildDuration)

	// Now trigger the sequencer to start sealing
	emitter.ExpectOnce(engine.BuildSealEvent{
		Info:         payloadInfo,
		BuildStarted: startedTime,
		Concluding:   false,
		DerivedFrom:  eth.L1BlockRef{},
	})
	seq.OnEvent(context.Background(), SequencerActionEvent{})
	emitter.AssertExpectations(t)
	_, ok = seq.NextAction()
	require.False(t, ok, "cannot act until sealing completes/fails")

	payloadEnvelope := &eth.ExecutionPayloadEnvelope{
		ParentBeaconBlockRoot: sentAttributes.Attributes.ParentBeaconBlockRoot,
		ExecutionPayload: &eth.ExecutionPayload{
			ParentHash:   head.Hash,
			FeeRecipient: sentAttributes.Attributes.SuggestedFeeRecipient,
			BlockNumber:  eth.Uint64Quantity(sentAttributes.Parent.Number + 1),
			BlockHash:    common.Hash{0x12, 0x34},
			Timestamp:    sentAttributes.Attributes.Timestamp,
			Transactions: sentAttributes.Attributes.Transactions,
			// Not all attributes matter to sequencer. We can leave these nil.
		},
	}
	payloadRef := eth.L2BlockRef{
		Hash:           payloadEnvelope.ExecutionPayload.BlockHash,
		Number:         uint64(payloadEnvelope.ExecutionPayload.BlockNumber),
		ParentHash:     payloadEnvelope.ExecutionPayload.ParentHash,
		Time:           uint64(payloadEnvelope.ExecutionPayload.Timestamp),
		L1Origin:       l1Origin.ID(),
		SequenceNumber: 0,
	}
	emitter.ExpectOnce(engine.PayloadProcessEvent{
		Concluding:  false,
		DerivedFrom: eth.L1BlockRef{},
		Envelope:    payloadEnvelope,
		Ref:         payloadRef,
	})
	// And report back the sealing result to the engine
	seq.OnEvent(context.Background(), engine.BuildSealedEvent{
		Concluding:  false,
		DerivedFrom: eth.L1BlockRef{},
		Info:        payloadInfo,
		Envelope:    payloadEnvelope,
		Ref:         payloadRef,
	})
	// The sequencer should start processing the payload
	emitter.AssertExpectations(t)
	// But also optimistically give it to the conductor and the async gossip
	require.Equal(t, payloadEnvelope, deps.conductor.committed, "must commit to conductor")
	require.Equal(t, payloadEnvelope, deps.asyncGossip.payload, "must send to async gossip")
	_, ok = seq.NextAction()
	require.False(t, ok, "optimistically published, but not ready to sequence next, until local processing completes")

	// Mock that the processing was successful
	seq.OnEvent(context.Background(), engine.PayloadSuccessEvent{
		Concluding:  false,
		DerivedFrom: eth.L1BlockRef{},
		Envelope:    payloadEnvelope,
		Ref:         payloadRef,
	})
	require.Nil(t, deps.asyncGossip.payload, "async gossip should have cleared,"+
		" after previous publishing and now having persisted the block ourselves")
	_, ok = seq.NextAction()
	require.False(t, ok, "published and processed, but not canonical yet. Cannot proceed until then.")

	// Once the forkchoice update identifies the processed block
	// as canonical we can proceed to the next sequencer cycle iteration.
	// Pretend we only completed processing the block 120 ms into the next block time window.
	// (This is why we publish optimistically)
	testClock.Set(time.Unix(int64(payloadRef.Time), 0).Add(time.Millisecond * 120))
	seq.OnEvent(context.Background(), engine.ForkchoiceUpdateEvent{
		UnsafeL2Head:    payloadRef,
		SafeL2Head:      eth.L2BlockRef{},
		FinalizedL2Head: eth.L2BlockRef{},
	})
	nextTime, ok := seq.NextAction()
	require.True(t, ok, "ready to build next block")
	require.Equal(t, testClock.Now(), nextTime, "start asap on the next block")
}

type sequencerTestDeps struct {
	cfg              *rollup.Config
	attribBuilder    *FakeAttributesBuilder
	l1OriginSelector *FakeL1OriginSelector
	seqState         *BasicSequencerStateListener
	conductor        *FakeConductor
	asyncGossip      *FakeAsyncGossip
}

func createSequencer(log log.Logger) (*Sequencer, *sequencerTestDeps) {
	rng := rand.New(rand.NewSource(123))
	cfg := &rollup.Config{
		Genesis: rollup.Genesis{
			L1: eth.BlockID{
				Hash:   testutils.RandomHash(rng),
				Number: 3000000,
			},
			L2: eth.BlockID{
				Hash:   testutils.RandomHash(rng),
				Number: 0,
			},
			L2Time:       10000000,
			SystemConfig: eth.SystemConfig{},
		},
		BlockTime:               2,
		MaxSequencerDrift:       15 * 60,
		RegolithTime:            new(uint64),
		CanyonTime:              new(uint64),
		DeltaTime:               new(uint64),
		EcotoneTime:             new(uint64),
		L2CancunTime:            new(uint64),
		HyraxTime:               new(uint64),
		PrevRandaoDisablingTime: new(uint64),
		IsthmusTime:             new(uint64),
		FjordTime:               new(uint64),
		GraniteTime:             new(uint64),
		HoloceneTime:            new(uint64),
		TenrecTime:              new(uint64),
	}
	deps := &sequencerTestDeps{
		cfg:           cfg,
		attribBuilder: &FakeAttributesBuilder{cfg: cfg, rng: rng},
		l1OriginSelector: &FakeL1OriginSelector{
			l1OriginFn: func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
				panic("override this")
			},
		},
		seqState:    &BasicSequencerStateListener{},
		conductor:   &FakeConductor{},
		asyncGossip: &FakeAsyncGossip{},
	}
	seq := NewSequencer(context.Background(), log, cfg, deps.attribBuilder,
		deps.l1OriginSelector, deps.seqState, deps.conductor,
		deps.asyncGossip, metrics.NoopMetrics)
	// We create mock payloads, with the epoch-id as tx[0], rather than proper L1Block-info deposit tx.
	seq.toBlockRef = func(rollupCfg *rollup.Config, payload *eth.ExecutionPayload) (eth.L2BlockRef, error) {
		return eth.L2BlockRef{
			Hash:           payload.BlockHash,
			Number:         uint64(payload.BlockNumber),
			ParentHash:     payload.ParentHash,
			Time:           uint64(payload.Timestamp),
			L1Origin:       decodeID(payload.Transactions[0]),
			SequenceNumber: 0,
		}, nil
	}
	return seq, deps
}

func TestSetDepositExclusionBitmap(t *testing.T) {
	rng := rand.New(rand.NewSource(1234))

	for range 10000 {
		// generate 10 random transactions
		txCount := 10
		txsEncoded := make([]hexutil.Bytes, 0, txCount)
		txHashes := make([]common.Hash, 0, txCount)
		for range txCount {
			tx := testutils.RandomDepositTx(rng)
			txEncoded, err := tx.MarshalBinary()
			if err != nil {
				panic("tx Marshal binary" + err.Error())
			}
			txsEncoded = append(txsEncoded, hexutil.Bytes(txEncoded))
			txHashes = append(txHashes, tx.Hash())
		}

		expectedBitmap := *derive.EmptyBitmap(0)
		rejectedTransactions := make([]common.Hash, 0)
		// randomly exclude up to 4 transactions (does not matter if duplicate)
		for range 4 {
			idx := rng.Intn(txCount)
			rejectedTransactions = append(rejectedTransactions, txHashes[idx])
			expectedBitmap.Set(idx)
		}

		// build the bitmap and check that it matches
		depositExclusions := *derive.EmptyBitmap(0)
		require.NoError(t, SetDepositExclusionBitmap(depositExclusions, txsEncoded, rejectedTransactions))
		t.Log("1st iter")
		t.Logf("Expected bitmap:    %v\n", expectedBitmap)
		t.Logf("Deposit exclusions: %v\n", depositExclusions)
		require.Equal(t, expectedBitmap, depositExclusions)

		// second iteration, remove the excluded transactions from the input and reuse the bitmap
		for i := txCount - 1; i >= 0; i-- {
			if expectedBitmap.Test(i) {
				txsEncoded = slices.Delete(txsEncoded, i, i+1)
			}
		}

		// randomly exclude up to 4 more (duplicates just means some variation in the outcome)
		rejectedTransactions = make([]common.Hash, 0)
		for range 4 {
			idx := rng.Intn(txCount)
			rejectedTransactions = append(rejectedTransactions, txHashes[idx])
			expectedBitmap.Set(idx)
		}
		require.NoError(t, SetDepositExclusionBitmap(depositExclusions, txsEncoded, rejectedTransactions))
		t.Log("2nd iter")
		t.Logf("Expected bitmap:    %v\n", expectedBitmap)
		t.Logf("Deposit exclusions: %v\n", depositExclusions)
		require.Equal(t, depositExclusions, expectedBitmap)
	}
}

func TestSequencerStartBuildingBlock(t *testing.T) {
	tests := []struct {
		name                     string
		fastBlock                bool
		expectNoTxPool           bool
		initialDepositExclusions *types.Bitmap
		expectReset              bool
	}{
		{
			name:           "FastBlock disables txpool",
			fastBlock:      true,
			expectNoTxPool: true,
			expectReset:    false,
		},
		{
			name:           "NormalBlock allows txpool",
			fastBlock:      false,
			expectNoTxPool: false,
			expectReset:    false,
		},
		{
			name:                     "FastBlock with empty exclusions resets bitmap",
			fastBlock:                true,
			expectNoTxPool:           true,
			initialDepositExclusions: derive.EmptyBitmap(0),
			expectReset:              true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := testlog.Logger(t, log.LevelDebug)
			seq, deps := createSequencer(logger)

			// Fixed time
			testClock := clock.NewSimpleClock()
			seq.timeNow = testClock.Now
			now := time.Unix(10000000, 0)
			testClock.Set(now)

			// Head block
			head := eth.L2BlockRef{
				Hash:   common.Hash{0x42},
				Number: 42,
				L1Origin: eth.BlockID{
					Hash:   common.Hash{0x99},
					Number: 100,
				},
				Time: uint64(now.Unix()),
			}
			seq.latestHead = head

			var originalBitmap *types.Bitmap
			if tt.initialDepositExclusions != nil {
				originalBitmap = tt.initialDepositExclusions
				seq.latest.DepositExclusions = tt.initialDepositExclusions
				seq.latest.Onto = head
			}

			// L1 origin
			deps.l1OriginSelector.l1OriginFn = func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
				return eth.L1BlockRef{
					Hash:       common.Hash{0x99, 0x1},
					ParentHash: l2Head.L1Origin.Hash,
					Number:     l2Head.L1Origin.Number + 1,
					Time:       l2Head.Time - 1,
				}, nil
			}

			emitter := &testutils.MockEmitter{}
			seq.AttachEmitter(emitter)

			emitter.ExpectOnceRun(func(ev event.Event) {
				startEv, ok := ev.(engine.BuildStartEvent)
				require.True(t, ok, "expected BuildStartEvent")
				require.Equal(t, tt.expectNoTxPool, startEv.Attributes.Attributes.NoTxPool, "NoTxPool mismatch")
				require.Equal(t, head, startEv.Attributes.Parent, "parent mismatch")
				require.True(t, startEv.IsSequencing)
			})

			seq.startBuildingBlock(tt.fastBlock)
			emitter.AssertExpectations(t)

			if tt.expectReset {
				require.NotSame(t, originalBitmap, seq.latest.DepositExclusions, "expected deposit exclusions to be reset (new instance)")
			}
		})
	}
}

func TestSequencerOnPayloadSealRejectedTxsEvent(t *testing.T) {
	tests := []struct {
		name            string
		blockFailedSLS  bool
		rejectedTxs     []common.Hash
		expectFastBlock bool
	}{
		{
			name:            "BlockFailedSLS true, no rejected txs – fast build",
			blockFailedSLS:  true,
			rejectedTxs:     nil,
			expectFastBlock: true,
		},
		{
			name:            "BlockFailedSLS true, with rejected txs – still fast build",
			blockFailedSLS:  true,
			rejectedTxs:     []common.Hash{{0x01}},
			expectFastBlock: true,
		},
		{
			name:            "BlockFailedSLS false, with rejected txs – slow build",
			blockFailedSLS:  false,
			rejectedTxs:     []common.Hash{{0x01}},
			expectFastBlock: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := testlog.Logger(t, log.LevelDebug)
			seq, _ := createSequencer(logger)

			seq.timeNow = time.Now
			tx := testutils.RandomDepositTx(rand.New(rand.NewSource(1234)))
			txEncoded, err := tx.MarshalBinary()
			require.NoError(t, err)

			head := eth.L2BlockRef{
				Hash:   common.Hash{0x42},
				Number: 123,
				Time:   uint64(seq.timeNow().Unix()),
				L1Origin: eth.BlockID{
					Hash:   common.Hash{0x01},
					Number: 1000,
				},
			}
			seq.latestHead = head

			seq.latest = BuildingState{
				Onto:              head,
				DepositExclusions: derive.EmptyBitmap(1),
				Attributes: &derive.AttributesWithParent{
					Attributes: &eth.PayloadAttributes{
						Transactions: []hexutil.Bytes{txEncoded},
					},
				},
			}

			seq.l1OriginSelector = &FakeL1OriginSelector{
				l1OriginFn: func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
					return eth.L1BlockRef{
						Hash:       common.Hash{0x02},
						ParentHash: l2Head.L1Origin.Hash,
						Number:     1001,
						Time:       l2Head.Time - 1,
					}, nil
				},
			}

			emitter := &testutils.MockEmitter{}
			seq.AttachEmitter(emitter)

			emitter.ExpectOnceRun(func(ev event.Event) {
				startEv, ok := ev.(engine.BuildStartEvent)
				require.True(t, ok, "expected BuildStartEvent")
				require.Equal(t, tt.expectFastBlock, startEv.Attributes.Attributes.NoTxPool, "NoTxPool mismatch")
			})

			seq.onPayloadSealRejectedTxsEvent(engine.PayloadSealRejectedTxsEvent{
				RejectedPayloadM: &eth.RejectedPayloadMeta{
					BlockFailedSLS:   tt.blockFailedSLS,
					TxsRejectedBySLS: tt.rejectedTxs,
				},
			})

			emitter.AssertExpectations(t)
		})
	}
}

func TestSequencerL1TemporaryErrorEvent(t *testing.T) {
	logger := testlog.Logger(t, log.LevelError)
	seq, deps := createSequencer(logger)
	testClock := clock.NewSimpleClock()
	seq.timeNow = testClock.Now
	testClock.SetTime(30000)
	emitter := &testutils.MockEmitter{}
	seq.AttachEmitter(emitter)

	testCtx := context.Background()
	// Init will request a forkchoice update
	emitter.ExpectOnce(engine.ForkchoiceRequestEvent{})
	require.NoError(t, seq.Init(testCtx, true))
	emitter.AssertExpectations(t)
	require.True(t, seq.Active(), "started in active mode")

	// It will request a forkchoice update, it needs the head before being able to build on top of it
	emitter.ExpectOnce(engine.ForkchoiceRequestEvent{})
	seq.OnEvent(context.Background(), SequencerActionEvent{})
	emitter.AssertExpectations(t)

	// Now send the forkchoice data, for the sequencer to learn what to build on top of.
	head := eth.L2BlockRef{
		Hash:   common.Hash{0x22},
		Number: 100,
		L1Origin: eth.BlockID{
			Hash:   common.Hash{0x11, 0xa},
			Number: 1000,
		},
		Time: uint64(testClock.Now().Unix()),
	}
	seq.OnEvent(context.Background(), engine.ForkchoiceUpdateEvent{UnsafeL2Head: head})
	emitter.AssertExpectations(t)

	// force FindL1Origin to return an error
	deps.l1OriginSelector.l1OriginFn = func(l2Head eth.L2BlockRef) (eth.L1BlockRef, error) {
		return eth.L1BlockRef{}, fmt.Errorf("l1OriginFn error")
	}

	emitter.ExpectOnceRun(func(ev event.Event) {
		_, ok := ev.(rollup.L1TemporaryErrorEvent)
		require.True(t, ok)
	})

	sealTargetTime1, ok1 := seq.NextAction()
	seq.OnEvent(context.Background(), SequencerActionEvent{})
	emitter.AssertExpectations(t)

	// FindL1Origin error will updating d.nextAction
	sealTargetTime2, ok2 := seq.NextAction()

	require.True(t, ok1 == ok2 && sealTargetTime2.After(sealTargetTime1))
}
