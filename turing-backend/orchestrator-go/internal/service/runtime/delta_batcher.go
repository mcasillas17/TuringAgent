package runtime

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	deltaTimerFlushTimeout   = 5 * time.Second
	deltaBarrierFlushTimeout = 5 * time.Second
	maxDeltaTimerRetries     = 3
)

// DeltaBatchConfig controls time- and byte-bounded coalescing of streamed
// message.delta events before SQLite persistence (TUR-011). Coalescing is
// active only when both FlushInterval and MaxBytes are positive; the zero
// value flushes every delta synchronously.
type DeltaBatchConfig struct {
	FlushInterval time.Duration
	MaxBytes      int
}

func (c DeltaBatchConfig) enabled() bool {
	return c.FlushInterval > 0 && c.MaxBytes > 0
}

type deltaChunk struct {
	messageID string
	text      string
}

type deltaRunState struct {
	// flushMu serializes persist+publish for one runID so timer flushes and
	// explicit flush barriers (non-delta event, tool beacon, approval,
	// terminal update, cancel, disconnect) can never commit out of order.
	// Strict lock order: flushMu -> deltaBatcher.mu (never reversed).
	flushMu sync.Mutex

	sessionID    string
	messageID    string
	hasPending   bool
	buf          strings.Builder
	retryQueue   []deltaChunk
	timer        *time.Timer
	timerRetries int
	generation   uint64
	// syncFlushes > 0 indicates a terminal flush barrier (such as CancelRun or
	// parent failure stopping child runs) is in flight for this run, forcing
	// any newly arriving deltas to write synchronously rather than buffering.
	syncFlushes int
}

type deltaBatcher struct {
	cfg     DeltaBatchConfig
	persist func(ctx context.Context, runID, messageID, delta string) error

	mu     sync.Mutex
	runs   map[string]*deltaRunState
	closed bool
	wg     sync.WaitGroup
}

func newDeltaBatcher(cfg DeltaBatchConfig, persist func(ctx context.Context, runID, messageID, delta string) error) *deltaBatcher {
	return &deltaBatcher{
		cfg:     cfg,
		persist: persist,
		runs:    make(map[string]*deltaRunState),
	}
}

func (b *deltaBatcher) currentConfig() DeltaBatchConfig {
	if b == nil {
		return DeltaBatchConfig{}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cfg
}

func (b *deltaBatcher) enabled() bool {
	return b.currentConfig().enabled()
}

// UpdateConfig applies a new coalescing configuration live (OPS-002). Any
// already-buffered runs are flushed on a detached bounded context so disabling
// coalescing or cancelling the settings RPC never strands buffered text
// (Issue 8).
func (b *deltaBatcher) UpdateConfig(ctx context.Context, next DeltaBatchConfig) {
	if b == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	b.mu.Lock()
	b.cfg = next
	if b.closed || len(b.runs) == 0 {
		b.mu.Unlock()
		return
	}
	runIDs := make([]string, 0, len(b.runs))
	for runID := range b.runs {
		runIDs = append(runIDs, runID)
	}
	b.mu.Unlock()

	flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), deltaBarrierFlushTimeout)
	defer cancel()
	for _, runID := range runIDs {
		_ = b.flushRun(flushCtx, "", runID, false)
	}
}

// HasBuffered reports whether runID already holds un-flushed text. Used by
// handleDeltaEvent to validate run liveness once per batch rather than issuing
// a SQLite read for every streamed fragment.
func (b *deltaBatcher) HasBuffered(runID string) bool {
	return b.BufferedBytes(runID) > 0
}

// BufferedBytes returns the content-free byte count currently buffered (or
// awaiting retry) for runID.
func (b *deltaBatcher) BufferedBytes(runID string) int {
	if b == nil || runID == "" {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.runs[runID]
	if state == nil {
		return 0
	}
	total := 0
	for _, chunk := range state.retryQueue {
		total += len(chunk.text)
	}
	if state.hasPending {
		total += state.buf.Len()
	}
	return total
}

func (state *deltaRunState) hasQueuedWorkLocked() bool {
	return state.hasPending || len(state.retryQueue) > 0
}

func (state *deltaRunState) isIdleLocked() bool {
	return !state.hasQueuedWorkLocked() && state.timer == nil && state.syncFlushes == 0
}

// Add appends one provider text fragment to runID's buffer. Whole fragments
// are never split mid-rune. When the buffer reaches MaxBytes, messageID
// changes, prior chunks are awaiting retry, or a terminal sync barrier is
// active, pending text is flushed synchronously under runID's flushMu;
// otherwise an anchored FlushInterval timer guarantees bounded latency.
func (b *deltaBatcher) Add(ctx context.Context, runID, sessionID, messageID, delta string) error {
	if b == nil {
		return nil
	}

	b.mu.Lock()
	if b.closed || !b.cfg.enabled() {
		hasExisting := b.runs[runID] != nil
		b.mu.Unlock()
		if hasExisting {
			if err := b.flushRun(ctx, sessionID, runID, false); err != nil {
				return err
			}
		}
		return b.persist(ctx, runID, messageID, delta)
	}
	state := b.getOrCreateLocked(runID)
	if sessionID != "" && state.sessionID == "" {
		state.sessionID = sessionID
	}
	// Fast path: no terminal barrier, no failed chunks awaiting retry, same
	// message (or empty buffer), and strictly below MaxBytes.
	if state.syncFlushes == 0 && len(state.retryQueue) == 0 &&
		(!state.hasPending || state.messageID == messageID) &&
		state.buf.Len()+len(delta) < b.cfg.MaxBytes {
		state.messageID = messageID
		state.buf.WriteString(delta)
		state.hasPending = true
		b.armTimerLocked(runID, state)
		b.mu.Unlock()
		return nil
	}
	b.mu.Unlock()

	// Slow path: byte threshold reached, messageId changed, retry queue
	// non-empty, or terminal flush barrier active. Serialize all flushes for
	// this run through state.flushMu so FIFO order holds even when a timer
	// flush was already in flight.
	state.flushMu.Lock()
	defer state.flushMu.Unlock()

	var toPersist []deltaChunk
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return b.persist(ctx, runID, messageID, delta)
	}
	if !b.cfg.enabled() {
		toPersist = append(toPersist, b.popAllLocked(state)...)
		toPersist = append(toPersist, deltaChunk{messageID: messageID, text: delta})
		b.mu.Unlock()
		return b.persistChunksLocked(ctx, runID, state, toPersist, false)
	}
	if current, exists := b.runs[runID]; !exists {
		b.runs[runID] = state
	} else if current != state {
		b.mu.Unlock()
		return b.Add(ctx, runID, sessionID, messageID, delta)
	}
	if sessionID != "" && state.sessionID == "" {
		state.sessionID = sessionID
	}

	if len(state.retryQueue) > 0 {
		toPersist = append(toPersist, state.retryQueue...)
		state.retryQueue = nil
	}

	switch {
	case state.syncFlushes > 0:
		if state.hasPending {
			toPersist = append(toPersist, b.popBufLocked(state))
		} else {
			b.stopTimerLocked(state)
		}
		toPersist = append(toPersist, deltaChunk{messageID: messageID, text: delta})
	case state.hasPending && state.messageID != messageID:
		toPersist = append(toPersist, b.popBufLocked(state))
		if len(delta) >= b.cfg.MaxBytes {
			toPersist = append(toPersist, deltaChunk{messageID: messageID, text: delta})
		} else {
			state.messageID = messageID
			state.buf.WriteString(delta)
			state.hasPending = true
			b.armTimerLocked(runID, state)
		}
	case state.hasPending && state.buf.Len()+len(delta) > b.cfg.MaxBytes:
		// Flush existing batch intact (<= MaxBytes) before buffering or
		// flushing the new fragment without splitting any UTF-8 rune.
		toPersist = append(toPersist, b.popBufLocked(state))
		if len(delta) >= b.cfg.MaxBytes {
			toPersist = append(toPersist, deltaChunk{messageID: messageID, text: delta})
		} else {
			state.messageID = messageID
			state.buf.WriteString(delta)
			state.hasPending = true
			b.armTimerLocked(runID, state)
		}
	case state.buf.Len()+len(delta) >= b.cfg.MaxBytes:
		state.messageID = messageID
		state.buf.WriteString(delta)
		state.hasPending = true
		toPersist = append(toPersist, b.popBufLocked(state))
	default:
		// A timer flushed while we waited for flushMu; buffer the new delta.
		state.messageID = messageID
		state.buf.WriteString(delta)
		state.hasPending = true
		b.armTimerLocked(runID, state)
	}
	b.mu.Unlock()

	return b.persistChunksLocked(ctx, runID, state, toPersist, false)
}

// BeginSyncFlush flushes all currently buffered text for runID and holds a
// synchronous-flush barrier until the returned release function is called.
// While held, any new deltas arriving for runID bypass buffering and write
// directly through SQLite so cancellation/terminal commits never lose
// in-flight fragments.
func (b *deltaBatcher) BeginSyncFlush(ctx context.Context, sessionID, runID string) (func(), error) {
	noop := func() {}
	if b == nil || runID == "" {
		return noop, nil
	}
	b.mu.Lock()
	if b.closed || (!b.cfg.enabled() && b.runs[runID] == nil) {
		b.mu.Unlock()
		return noop, nil
	}
	state := b.runs[runID]
	if state != nil && sessionID != "" && state.sessionID != "" && state.sessionID != sessionID {
		b.mu.Unlock()
		return noop, nil
	}
	if state == nil {
		state = b.getOrCreateLocked(runID)
	}
	state.syncFlushes++
	b.mu.Unlock()

	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() {
			b.mu.Lock()
			if state.syncFlushes > 0 {
				state.syncFlushes--
			}
			if b.runs[runID] == state && state.isIdleLocked() {
				delete(b.runs, runID)
			}
			b.mu.Unlock()
		})
	}

	flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), deltaBarrierFlushTimeout)
	defer cancel()
	err := b.flushState(flushCtx, runID, state, false)
	return release, err
}

// FlushRun synchronously persists any buffered text for runID (in strict FIFO
// order with any in-flight timer flush). When removeAfter is true, the run's
// map entry is removed once flushed and idle so finished runs retain no state.
func (b *deltaBatcher) FlushRun(ctx context.Context, runID string, removeAfter bool) error {
	return b.flushRun(ctx, "", runID, removeAfter)
}

// FlushRunForSession flushes buffered text for runID only when sessionID is
// empty or matches the session recorded for runID's buffer.
func (b *deltaBatcher) FlushRunForSession(ctx context.Context, sessionID, runID string, removeAfter bool) error {
	return b.flushRun(ctx, sessionID, runID, removeAfter)
}

// FlushSession synchronously flushes any currently buffered delta text for
// active runs belonging to sessionID. When no run in sessionID holds buffered
// text, it returns immediately without touching SQLite.
func (b *deltaBatcher) FlushSession(ctx context.Context, sessionID string) error {
	if !b.enabled() || sessionID == "" {
		return nil
	}
	type flushTarget struct {
		runID string
		state *deltaRunState
	}
	b.mu.Lock()
	var targets []flushTarget
	for runID, state := range b.runs {
		if state.sessionID == sessionID && state.hasQueuedWorkLocked() {
			targets = append(targets, flushTarget{runID: runID, state: state})
		}
	}
	b.mu.Unlock()

	var firstErr error
	for _, target := range targets {
		if err := b.flushState(ctx, target.runID, target.state, false); err != nil && !isIgnorableDeltaFlushError(err) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (b *deltaBatcher) flushRun(ctx context.Context, sessionID, runID string, removeAfter bool) error {
	if b == nil || runID == "" {
		return nil
	}
	b.mu.Lock()
	state := b.runs[runID]
	if state == nil {
		b.mu.Unlock()
		return nil
	}
	if sessionID != "" && state.sessionID != "" && state.sessionID != sessionID {
		b.mu.Unlock()
		return nil
	}
	b.mu.Unlock()

	return b.flushState(ctx, runID, state, removeAfter)
}

func (b *deltaBatcher) flushState(ctx context.Context, runID string, state *deltaRunState, removeAfter bool) error {
	state.flushMu.Lock()
	defer state.flushMu.Unlock()

	b.mu.Lock()
	chunks := b.popAllLocked(state)
	b.mu.Unlock()

	persistErr := b.persistChunksLocked(ctx, runID, state, chunks, false)

	if removeAfter {
		b.mu.Lock()
		if b.runs[runID] == state && state.isIdleLocked() {
			delete(b.runs, runID)
		}
		b.mu.Unlock()
	}
	return persistErr
}

// Close flushes all remaining buffered deltas, stops every pending timer, and
// waits for all timer callbacks to exit so nothing writes after shutdown.
func (b *deltaBatcher) Close(ctx context.Context) {
	if b == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	b.mu.Lock()
	runIDs := make([]string, 0, len(b.runs))
	for runID := range b.runs {
		runIDs = append(runIDs, runID)
	}
	b.mu.Unlock()

	for _, runID := range runIDs {
		_ = b.FlushRun(ctx, runID, true)
	}

	b.mu.Lock()
	b.closed = true
	for runID, state := range b.runs {
		b.stopTimerLocked(state)
		state.buf.Reset()
		state.hasPending = false
		state.retryQueue = nil
		delete(b.runs, runID)
	}
	b.mu.Unlock()

	b.wg.Wait()
}

func (b *deltaBatcher) flushOnTimer(runID string, gen uint64) {
	defer b.wg.Done()

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	state := b.runs[runID]
	if state == nil || state.generation != gen || !state.hasQueuedWorkLocked() {
		b.mu.Unlock()
		return
	}
	b.mu.Unlock()

	state.flushMu.Lock()
	defer state.flushMu.Unlock()

	b.mu.Lock()
	if b.closed || state.generation != gen || !state.hasQueuedWorkLocked() {
		b.mu.Unlock()
		return
	}
	state.timer = nil
	state.generation++
	chunks := b.takeQueuedChunksLocked(state)
	b.mu.Unlock()

	flushCtx, cancel := context.WithTimeout(context.Background(), deltaTimerFlushTimeout)
	defer cancel()
	_ = b.persistChunksLocked(flushCtx, runID, state, chunks, true)
}

// persistChunksLocked must be called while holding state.flushMu (and NOT b.mu).
// Any chunk that fails with a transient error (anything other than an inactive
// or missing run) is restored to the front of state.retryQueue so accepted text
// is never silently dropped.
func (b *deltaBatcher) persistChunksLocked(ctx context.Context, runID string, state *deltaRunState, chunks []deltaChunk, fromTimer bool) error {
	for i, chunk := range chunks {
		if err := b.persist(ctx, runID, chunk.messageID, chunk.text); err != nil {
			if isIgnorableDeltaFlushError(err) {
				b.clearState(runID, state)
				return err
			}
			remaining := chunks[i:]
			b.mu.Lock()
			// Prepend failed chunks ahead of any newer retryQueue entries so
			// FIFO order is preserved even if newer text arrived concurrently.
			requeued := make([]deltaChunk, 0, len(remaining)+len(state.retryQueue))
			requeued = append(requeued, remaining...)
			requeued = append(requeued, state.retryQueue...)
			state.retryQueue = requeued
			if fromTimer {
				state.timerRetries++
				log.Printf("flush coalesced deltas for run %s (retry %d/%d): %v", runID, state.timerRetries, maxDeltaTimerRetries, err)
				if state.timerRetries < maxDeltaTimerRetries {
					b.armTimerLocked(runID, state)
				}
			} else {
				state.timerRetries = 0
				b.armTimerLocked(runID, state)
			}
			b.mu.Unlock()
			return err
		}
	}
	if len(chunks) > 0 {
		b.mu.Lock()
		state.timerRetries = 0
		b.mu.Unlock()
	}
	return nil
}

func (b *deltaBatcher) clearState(runID string, state *deltaRunState) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopTimerLocked(state)
	state.buf.Reset()
	state.hasPending = false
	state.retryQueue = nil
	state.timerRetries = 0
	if b.runs[runID] == state && state.syncFlushes == 0 {
		delete(b.runs, runID)
	}
}

func (b *deltaBatcher) getOrCreateLocked(runID string) *deltaRunState {
	state, ok := b.runs[runID]
	if !ok {
		state = &deltaRunState{}
		b.runs[runID] = state
	}
	return state
}

// armTimerLocked starts an anchored flush timer for the first buffered fragment
// of a batch. Subsequent fragments in the same batch do not reset it so flush
// latency stays bounded by FlushInterval under continuous streaming.
func (b *deltaBatcher) armTimerLocked(runID string, state *deltaRunState) {
	if state.timer != nil || b.closed {
		return
	}
	interval := b.cfg.FlushInterval
	if interval <= 0 {
		interval = 50 * time.Millisecond
	}
	state.generation++
	gen := state.generation
	b.wg.Add(1)
	state.timer = time.AfterFunc(interval, func() {
		b.flushOnTimer(runID, gen)
	})
}

func (b *deltaBatcher) stopTimerLocked(state *deltaRunState) {
	if state.timer != nil {
		if state.timer.Stop() {
			b.wg.Done()
		}
		state.timer = nil
	}
	state.generation++
}

func (b *deltaBatcher) popBufLocked(state *deltaRunState) deltaChunk {
	b.stopTimerLocked(state)
	chunk := deltaChunk{messageID: state.messageID, text: state.buf.String()}
	state.buf.Reset()
	state.hasPending = false
	return chunk
}

func (b *deltaBatcher) takeQueuedChunksLocked(state *deltaRunState) []deltaChunk {
	var chunks []deltaChunk
	if len(state.retryQueue) > 0 {
		chunks = append(chunks, state.retryQueue...)
		state.retryQueue = nil
	}
	if state.hasPending {
		chunks = append(chunks, deltaChunk{messageID: state.messageID, text: state.buf.String()})
		state.buf.Reset()
		state.hasPending = false
	}
	return chunks
}

func (b *deltaBatcher) popAllLocked(state *deltaRunState) []deltaChunk {
	b.stopTimerLocked(state)
	return b.takeQueuedChunksLocked(state)
}

// extractCoalesceableDelta recognizes canonical streamed message.delta
// payloads carrying only "delta" (string) and optional "messageId"/"message_id"
// (string). Any non-canonical shape falls back to the synchronous event path
// after flushing buffered text.
func extractCoalesceableDelta(payload *structpb.Struct) (messageID string, delta string, ok bool) {
	if payload == nil {
		return "", "", false
	}
	fields := payload.GetFields()
	if len(fields) == 0 {
		return "", "", false
	}
	var hasDelta bool
	for key, val := range fields {
		if val == nil {
			return "", "", false
		}
		strVal, isStr := val.GetKind().(*structpb.Value_StringValue)
		if !isStr {
			return "", "", false
		}
		switch key {
		case "delta":
			delta = strVal.StringValue
			hasDelta = true
		case "messageId":
			messageID = strVal.StringValue
		case "message_id":
			if messageID == "" {
				messageID = strVal.StringValue
			}
		default:
			return "", "", false
		}
	}
	return messageID, delta, hasDelta
}

func buildCoalescedDeltaEvent(runID, messageID, delta string) (*turingv1.TuringEvent, error) {
	fields := map[string]any{"delta": delta}
	if messageID != "" {
		fields["messageId"] = messageID
	}
	structPayload, err := structpb.NewStruct(fields)
	if err != nil {
		return nil, err
	}
	return &turingv1.TuringEvent{
		RunId:   runID,
		Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
		Payload: structPayload,
	}, nil
}
