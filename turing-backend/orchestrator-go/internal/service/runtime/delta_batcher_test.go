package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newDeltaBatchHarness(t *testing.T, batchCfg DeltaBatchConfig) *harness {
	t.Helper()
	h := newHarnessWithDispatch(t, DispatchConfig{
		MaxConcurrentRuns: 2,
		DeltaBatch:        batchCfg,
	})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h.service.CloseDeltaBatcher(ctx)
	})
	return h
}

func recvAssignedJob(t *testing.T, stream turingv1.RuntimeService_ConnectWorkerClient, wantRunID string) *turingv1.AgentJob {
	t.Helper()
	for {
		cmd, err := stream.Recv()
		if err != nil {
			t.Fatalf("stream.Recv waiting for RunAssigned %s: %v", wantRunID, err)
		}
		if assigned := cmd.GetRunAssigned(); assigned != nil {
			if wantRunID == "" || assigned.GetRunId() == wantRunID {
				return assigned
			}
		}
	}
}

func deltaPayload(t *testing.T, messageID, delta string) *turingv1.RuntimeUpdate {
	t.Helper()
	fields := map[string]any{"delta": delta}
	if messageID != "" {
		fields["messageId"] = messageID
	}
	return &turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_Event{
			Event: &turingv1.TuringEvent{
				Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
				Payload: mustStruct(t, fields),
			},
		},
	}
}

func sendDelta(t *testing.T, stream turingv1.RuntimeService_ConnectWorkerClient, runID, messageID, delta string) {
	t.Helper()
	upd := deltaPayload(t, messageID, delta)
	upd.GetEvent().RunId = runID
	if err := stream.Send(upd); err != nil {
		t.Fatalf("send delta: %v", err)
	}
}

func readDeltaEvents(t *testing.T, repo *repository.Repository, sessionID, runID string) ([]repository.Event, string) {
	t.Helper()
	var (
		after int64
		all   []repository.Event
	)
	for {
		page, _, err := repo.ReplayEvents(context.Background(), sessionID, after, 500)
		if err != nil {
			t.Fatalf("ReplayEvents: %v", err)
		}
		all = append(all, page...)
		if len(page) < 500 {
			break
		}
		after = page[len(page)-1].Sequence
	}
	var (
		deltas []repository.Event
		joined strings.Builder
	)
	for _, ev := range all {
		if !ev.RunID.Valid || ev.RunID.String != runID || ev.Type != "message.delta" {
			continue
		}
		deltas = append(deltas, ev)
		var decoded map[string]any
		if err := json.Unmarshal([]byte(ev.PayloadJSON), &decoded); err != nil {
			t.Fatalf("unmarshal delta payload %q: %v", ev.PayloadJSON, err)
		}
		text, _ := decoded["delta"].(string)
		if !utf8.ValidString(text) {
			t.Fatalf("persisted delta contains invalid UTF-8: %q", text)
		}
		joined.WriteString(text)
	}
	return deltas, joined.String()
}

func TestDeltaBatching1000FragmentsBoundedWritesAndByteIdenticalReplay(t *testing.T) {
	const (
		fragmentCount = 1000
		maxBytes      = 1024
	)
	h := newDeltaBatchHarness(t, DeltaBatchConfig{
		FlushInterval: 200 * time.Millisecond,
		MaxBytes:      maxBytes,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	stream := connectWorkerCapabilities(t, h, "worker-batch-1000", "reg-batch-1000", &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "llama3.2",
			MaxContextTokens: 8192,
		}},
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns: 1,
	})
	defer func() { _ = stream.CloseSend() }()

	enqueued := h.enqueueRun(t, "1000 fragment batch")
	if err := h.service.DispatchPending(ctx); err != nil {
		t.Fatalf("DispatchPending: %v", err)
	}
	job := recvAssignedJob(t, stream, enqueued.RunID)

	var expected strings.Builder
	tokens := []string{"tok", " ", "🌍", "日本語", "\n", "—", "42", "abc"}
	for i := range fragmentCount {
		frag := fmt.Sprintf("%s%d ", tokens[i%len(tokens)], i)
		expected.WriteString(frag)
		sendDelta(t, stream, job.GetRunId(), job.GetAssistantMessageId(), frag)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                job.GetRunId(),
				AssistantMessageId:   job.GetAssistantMessageId(),
				Content:              expected.String(),
				ExpectedStateVersion: job.GetExpectedStateVersion(),
			},
		},
	}); err != nil {
		t.Fatalf("send RunCompleted: %v", err)
	}

	// Wait for terminal commit.
	deadline := time.Now().Add(5 * time.Second)
	for {
		run, err := h.repo.GetRun(ctx, enqueued.RunID)
		if err != nil {
			t.Fatalf("GetRun: %v", err)
		}
		if run.Status == "completed" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("run status = %q, want completed", run.Status)
		}
		time.Sleep(10 * time.Millisecond)
	}

	deltas, replayedText := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
	if len(deltas) == 0 {
		t.Fatal("expected at least one persisted message.delta row")
	}
	// 1,000 fragments (~8-9 KiB total) with 1 KiB byte cap should produce ~10 writes,
	// orders of magnitude fewer than 1,000.
	maxExpectedWrites := (expected.Len()/maxBytes)*2 + 5
	if len(deltas) > maxExpectedWrites || len(deltas) >= 100 {
		t.Fatalf("persisted %d message.delta rows for %d fragments (total %d bytes), want <= %d",
			len(deltas), fragmentCount, expected.Len(), maxExpectedWrites)
	}
	if replayedText != expected.String() {
		t.Fatalf("replayed delta text length = %d, want %d (byte mismatch)", len(replayedText), expected.Len())
	}

	// Verify strict ordering: every message.delta precedes message.completed and agent.run.completed.
	events, _, err := h.repo.ReplayEvents(ctx, enqueued.SessionID, 0, 500)
	if err != nil {
		t.Fatalf("ReplayEvents: %v", err)
	}
	var lastDeltaSeq, msgCompletedSeq, runCompletedSeq int64
	for _, ev := range events {
		if !ev.RunID.Valid || ev.RunID.String != enqueued.RunID {
			continue
		}
		switch ev.Type {
		case "message.delta":
			lastDeltaSeq = ev.Sequence
		case "message.completed":
			msgCompletedSeq = ev.Sequence
		case "agent.run.completed":
			runCompletedSeq = ev.Sequence
		}
	}
	if lastDeltaSeq == 0 || msgCompletedSeq == 0 || runCompletedSeq == 0 {
		t.Fatalf("missing lifecycle sequences: delta=%d msgCompleted=%d runCompleted=%d",
			lastDeltaSeq, msgCompletedSeq, runCompletedSeq)
	}
	if lastDeltaSeq >= msgCompletedSeq || msgCompletedSeq >= runCompletedSeq {
		t.Fatalf("ordering violated: lastDelta=%d msgCompleted=%d runCompleted=%d",
			lastDeltaSeq, msgCompletedSeq, runCompletedSeq)
	}
}

func TestDeltaBatchingTimeBoundedFlushWithoutTerminalEvent(t *testing.T) {
	h := newDeltaBatchHarness(t, DeltaBatchConfig{
		FlushInterval: 30 * time.Millisecond,
		MaxBytes:      64 * 1024,
	})
	enqueued := h.createRunningRunResult(t, "time flush")
	ch, unsubscribe := h.bus.Subscribe(enqueued.SessionID)
	defer unsubscribe()

	for _, frag := range []string{"Hello", ", ", "streaming", " ", "world!"} {
		upd := deltaPayload(t, enqueued.AssistantMessageID, frag)
		upd.GetEvent().RunId = enqueued.RunID
		if err := h.service.applyUpdate(context.Background(), upd); err != nil {
			t.Fatalf("applyUpdate(%q): %v", frag, err)
		}
	}

	// Must not have flushed synchronously yet (well below 64 KiB).
	select {
	case ev := <-ch:
		if ev.Type == "message.delta" {
			var decoded map[string]any
			_ = json.Unmarshal([]byte(ev.PayloadJSON), &decoded)
			if decoded["delta"] != "Hello, streaming world!" {
				t.Fatalf("unexpected partial immediate flush: %s", ev.PayloadJSON)
			}
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for time-bounded delta flush on bus")
	}

	deltas, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
	if len(deltas) != 1 {
		t.Fatalf("persisted %d delta rows, want 1 coalesced row", len(deltas))
	}
	if joined != "Hello, streaming world!" {
		t.Fatalf("joined = %q, want %q", joined, "Hello, streaming world!")
	}
}

func TestDeltaBatchingByteBoundedFlushNeverSplitsUTF8(t *testing.T) {
	h := newDeltaBatchHarness(t, DeltaBatchConfig{
		FlushInterval: 10 * time.Second,
		MaxBytes:      10,
	})
	enqueued := h.createRunningRunResult(t, "byte flush utf8")

	fragments := []string{"🌍🌎", "日本語", "ok", "0123456789abcdef", "end"}
	for _, frag := range fragments {
		upd := deltaPayload(t, enqueued.AssistantMessageID, frag)
		upd.GetEvent().RunId = enqueued.RunID
		if err := h.service.applyUpdate(context.Background(), upd); err != nil {
			t.Fatalf("applyUpdate(%q): %v", frag, err)
		}
	}
	// Before terminal, byte threshold must already have flushed the earlier fragments.
	midDeltas, _ := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
	if len(midDeltas) < 2 {
		t.Fatalf("expected byte-bounded flushes before terminal, got %d rows", len(midDeltas))
	}

	// Terminal flushes the final buffered "end".
	if err := h.service.applyUpdate(context.Background(), &turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:              enqueued.RunID,
				AssistantMessageId: enqueued.AssistantMessageID,
				Content:            strings.Join(fragments, ""),
			},
		},
	}); err != nil {
		t.Fatalf("RunCompleted: %v", err)
	}
	_, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
	if joined != strings.Join(fragments, "") {
		t.Fatalf("joined = %q, want %q", joined, strings.Join(fragments, ""))
	}
}

func TestDeltaBatchingStrictOrderingAcrossNonDeltaToolApprovalFailureAndDisconnect(t *testing.T) {
	t.Run("non-delta step and approval-required tool beacon flush buffered text first", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		enqueued := h.createRunningRunResult(t, "ordering step and tool")
		ctx := context.Background()
		_, baselineSeq, err := h.repo.ReplayEvents(ctx, enqueued.SessionID, 0, 100)
		if err != nil {
			t.Fatal(err)
		}

		// Buffer first text batch.
		for _, frag := range []string{"Part ", "one. "} {
			upd := deltaPayload(t, enqueued.AssistantMessageID, frag)
			upd.GetEvent().RunId = enqueued.RunID
			if err := h.service.applyUpdate(ctx, upd); err != nil {
				t.Fatal(err)
			}
		}
		// Non-delta event must flush Part one first.
		if err := h.service.applyUpdate(ctx, &turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_Event{
				Event: &turingv1.TuringEvent{
					RunId:   enqueued.RunID,
					Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP,
					Payload: mustStruct(t, map[string]any{"note": "Step notice"}),
				},
			},
		}); err != nil {
			t.Fatal(err)
		}
		// Buffer second text batch.
		for _, frag := range []string{"Part ", "two."} {
			upd := deltaPayload(t, enqueued.AssistantMessageID, frag)
			upd.GetEvent().RunId = enqueued.RunID
			if err := h.service.applyUpdate(ctx, upd); err != nil {
				t.Fatal(err)
			}
		}
		// Tool beacon requiring approval must flush Part two before tool.call.started and approval.requested.
		if err := h.service.applyUpdate(ctx, &turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_ToolBeacon{
				ToolBeacon: &turingv1.ToolCallBeacon{
					Phase:      turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
					RunId:      enqueued.RunID,
					TraceId:    enqueued.TraceID,
					AgentId:    turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
					ToolCallId: "tc_order_1",
					ServerName: "files",
					ToolName:   "files.update",
					Args:       mustStruct(t, map[string]any{"path": "a.txt", "content": "x"}),
				},
			},
		}); err != nil {
			t.Fatal(err)
		}

		events, _, err := h.repo.ReplayEvents(ctx, enqueued.SessionID, baselineSeq, 100)
		if err != nil {
			t.Fatal(err)
		}
		var order []string
		for _, ev := range events {
			if ev.RunID.Valid && ev.RunID.String == enqueued.RunID {
				order = append(order, ev.Type)
			}
		}
		want := []string{"message.delta", "agent.run.step", "message.delta", "tool.call.started", "approval.requested"}
		if strings.Join(order, ",") != strings.Join(want, ",") {
			t.Fatalf("event order = %v, want %v", order, want)
		}
		_, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if joined != "Part one. Part two." {
			t.Fatalf("joined = %q, want %q", joined, "Part one. Part two.")
		}
	})

	t.Run("run_failed flushes pending text before agent.run.failed", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		enqueued := h.createRunningRunResult(t, "ordering failure")
		ctx := context.Background()

		for _, frag := range []string{"Partial ", "before failure"} {
			upd := deltaPayload(t, enqueued.AssistantMessageID, frag)
			upd.GetEvent().RunId = enqueued.RunID
			if err := h.service.applyUpdate(ctx, upd); err != nil {
				t.Fatal(err)
			}
		}
		if err := h.service.applyUpdate(ctx, &turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_RunFailed{
				RunFailed: &turingv1.RuntimeRunFailed{
					RunId:               enqueued.RunID,
					Code:                "model_stream_error",
					FailureOrigin:       turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT,
					AutomaticRetryClass: turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_NEVER,
				},
			},
		}); err != nil {
			t.Fatal(err)
		}

		events, _, err := h.repo.ReplayEvents(ctx, enqueued.SessionID, enqueued.QueuedEvent.Sequence, 100)
		if err != nil {
			t.Fatal(err)
		}
		var deltaSeq, failSeq int64
		for _, ev := range events {
			if !ev.RunID.Valid || ev.RunID.String != enqueued.RunID {
				continue
			}
			switch ev.Type {
			case "message.delta":
				deltaSeq = ev.Sequence
			case "agent.run.failed":
				failSeq = ev.Sequence
			}
		}
		if deltaSeq == 0 || failSeq == 0 || deltaSeq >= failSeq {
			t.Fatalf("expected delta before failure: deltaSeq=%d failSeq=%d", deltaSeq, failSeq)
		}
		_, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if joined != "Partial before failure" {
			t.Fatalf("joined = %q, want %q", joined, "Partial before failure")
		}
	})

	t.Run("messageId change flushes prior message buffer first", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		enqueued := h.createRunningRunResult(t, "messageId switch")
		ctx := context.Background()

		for _, item := range [][2]string{{"msg_a", "alpha"}, {"msg_a", "-1"}, {"msg_b", "beta"}} {
			upd := deltaPayload(t, item[0], item[1])
			upd.GetEvent().RunId = enqueued.RunID
			if err := h.service.applyUpdate(ctx, upd); err != nil {
				t.Fatal(err)
			}
		}
		if err := h.service.FlushRunDeltas(ctx, enqueued.SessionID, enqueued.RunID); err != nil {
			t.Fatal(err)
		}
		deltas, _ := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if len(deltas) != 2 {
			t.Fatalf("got %d delta rows, want 2 (one per messageId)", len(deltas))
		}
		var first, second map[string]any
		_ = json.Unmarshal([]byte(deltas[0].PayloadJSON), &first)
		_ = json.Unmarshal([]byte(deltas[1].PayloadJSON), &second)
		if first["messageId"] != "msg_a" || first["delta"] != "alpha-1" ||
			second["messageId"] != "msg_b" || second["delta"] != "beta" {
			t.Fatalf("deltas = %v, %v", first, second)
		}
	})

	t.Run("worker disconnect flushes buffered text before reconciliation", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		streamCtx, cancelStream := context.WithCancel(h.internalContext())
		stream, err := h.runtimeClient(t).ConnectWorker(streamCtx)
		if err != nil {
			cancelStream()
			t.Fatalf("ConnectWorker: %v", err)
		}
		if err := stream.Send(&turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_WorkerReady{
				WorkerReady: &turingv1.RuntimeWorkerReady{
					WorkerId:            "worker-disconnect-flush",
					AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
					MaxConcurrentRuns:   1,
					RegistrationId:      "reg-disconnect-flush",
					ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
					Capabilities: &turingv1.WorkerCapabilities{
						Models: []*turingv1.ModelCapability{{
							Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
							Model:            "llama3.2",
							MaxContextTokens: 8192,
						}},
						AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
						MaxConcurrentRuns: 1,
					},
				},
			},
		}); err != nil {
			cancelStream()
			t.Fatalf("send WorkerReady: %v", err)
		}
		if cmd, err := stream.Recv(); err != nil || cmd.GetWorkerAccepted() == nil {
			cancelStream()
			t.Fatalf("WorkerAccepted = %+v, err = %v", cmd, err)
		}

		enqueued := h.enqueueRun(t, "disconnect flush")
		if err := h.service.DispatchPending(ctx); err != nil {
			cancelStream()
			t.Fatal(err)
		}
		job := recvAssignedJob(t, stream, enqueued.RunID)

		sendDelta(t, stream, job.GetRunId(), job.GetAssistantMessageId(), "before ")
		sendDelta(t, stream, job.GetRunId(), job.GetAssistantMessageId(), "disconnect")
		// Wait until both deltas are buffered in the server.
		deadline := time.Now().Add(2 * time.Second)
		for h.service.BufferedDeltaBytes(enqueued.RunID) < len("before disconnect") {
			if time.Now().After(deadline) {
				t.Fatalf("buffered bytes = %d, want %d", h.service.BufferedDeltaBytes(enqueued.RunID), len("before disconnect"))
			}
			time.Sleep(5 * time.Millisecond)
		}

		// Disconnect worker abruptly.
		_ = stream.CloseSend()
		cancelStream()
		h.service.WaitForWorkerStreams()

		deltas, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if len(deltas) != 1 || joined != "before disconnect" {
			t.Fatalf("after disconnect: %d deltas (%q), want 1 (%q)", len(deltas), joined, "before disconnect")
		}
	})

	t.Run("cancelled run rejects late delta with FailedPrecondition", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		enqueued := h.createRunningRunResult(t, "cancelled late delta")
		cancelRunFixture(t, h, enqueued.RunID)

		upd := deltaPayload(t, enqueued.AssistantMessageID, "too late")
		upd.GetEvent().RunId = enqueued.RunID
		err := h.service.applyUpdate(context.Background(), upd)
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("late delta err = %v, want FailedPrecondition", err)
		}
		deltas, _ := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if len(deltas) != 0 {
			t.Fatalf("persisted %d delta rows for cancelled run, want 0", len(deltas))
		}
	})
}

func TestDeltaBatcherTransientPersistFailureRetainsTextInOrder(t *testing.T) {
	t.Run("timer flush retries after transient error without dropping text", func(t *testing.T) {
		var (
			mu        sync.Mutex
			attempts  int
			persisted []string
			done      = make(chan struct{}, 1)
		)
		batcher := newDeltaBatcher(DeltaBatchConfig{
			FlushInterval: 15 * time.Millisecond,
			MaxBytes:      1024,
		}, func(_ context.Context, _, _, delta string) error {
			mu.Lock()
			defer mu.Unlock()
			attempts++
			if attempts == 1 {
				return errors.New("transient sqlite busy")
			}
			persisted = append(persisted, delta)
			select {
			case done <- struct{}{}:
			default:
			}
			return nil
		})
		defer batcher.Close(context.Background())

		if err := batcher.Add(context.Background(), "run_1", "sess_1", "msg_1", "first "); err != nil {
			t.Fatalf("Add 1: %v", err)
		}
		if err := batcher.Add(context.Background(), "run_1", "sess_1", "msg_1", "second"); err != nil {
			t.Fatalf("Add 2: %v", err)
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for timer retry to persist failed chunk")
		}
		mu.Lock()
		got := strings.Join(persisted, "")
		gotAttempts := attempts
		mu.Unlock()
		if gotAttempts < 2 {
			t.Fatalf("attempts = %d, want >= 2", gotAttempts)
		}
		if got != "first second" {
			t.Fatalf("persisted text = %q, want %q", got, "first second")
		}
	})

	t.Run("barrier flush failure preserves failed chunk ahead of later fragments", func(t *testing.T) {
		var (
			failNext  atomic.Bool
			mu        sync.Mutex
			persisted []deltaChunk
		)
		failNext.Store(true)
		batcher := newDeltaBatcher(DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      1024,
		}, func(_ context.Context, _, msgID, delta string) error {
			if failNext.Load() {
				return errors.New("transient disk busy")
			}
			mu.Lock()
			persisted = append(persisted, deltaChunk{messageID: msgID, text: delta})
			mu.Unlock()
			return nil
		})
		defer batcher.Close(context.Background())

		if err := batcher.Add(context.Background(), "run_1", "sess_1", "msg_1", "chunk-1 "); err != nil {
			t.Fatal(err)
		}
		if err := batcher.FlushRun(context.Background(), "run_1", false); err == nil {
			t.Fatal("expected first FlushRun to surface transient persist error")
		}
		if got := batcher.BufferedBytes("run_1"); got != len("chunk-1 ") {
			t.Fatalf("BufferedBytes after failed flush = %d, want %d", got, len("chunk-1 "))
		}

		// Recovery succeeds: a new fragment with a different messageId must
		// persist chunk-1 BEFORE chunk-2.
		failNext.Store(false)
		if err := batcher.Add(context.Background(), "run_1", "sess_1", "msg_2", "chunk-2"); err != nil {
			t.Fatalf("Add after recovery: %v", err)
		}
		if err := batcher.FlushRun(context.Background(), "run_1", true); err != nil {
			t.Fatalf("FlushRun after recovery: %v", err)
		}

		mu.Lock()
		defer mu.Unlock()
		if len(persisted) != 2 ||
			persisted[0].messageID != "msg_1" || persisted[0].text != "chunk-1 " ||
			persisted[1].messageID != "msg_2" || persisted[1].text != "chunk-2" {
			t.Fatalf("persisted chunks = %+v, want [msg_1:'chunk-1 ' msg_2:'chunk-2']", persisted)
		}
	})
}

func TestDeltaBatcherTimerRacingBarrierPreservesStrictFIFO(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	var (
		mu        sync.Mutex
		persisted []string
		callNum   int
	)
	batcher := newDeltaBatcher(DeltaBatchConfig{
		FlushInterval: 15 * time.Millisecond,
		MaxBytes:      1024,
	}, func(_ context.Context, _, _, delta string) error {
		mu.Lock()
		callNum++
		n := callNum
		mu.Unlock()
		if n == 1 {
			close(firstStarted)
			<-releaseFirst
		}
		mu.Lock()
		persisted = append(persisted, delta)
		mu.Unlock()
		return nil
	})
	defer batcher.Close(context.Background())

	if err := batcher.Add(context.Background(), "run_race", "sess_1", "msg_1", "chunk-1:"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timer flush did not start")
	}

	// While timer flush #1 is blocked in persist, buffer chunk-2 and issue a
	// synchronous barrier flush; it must block until chunk-1 commits.
	if err := batcher.Add(context.Background(), "run_race", "sess_1", "msg_1", "chunk-2"); err != nil {
		t.Fatal(err)
	}
	barrierDone := make(chan error, 1)
	go func() {
		barrierDone <- batcher.FlushRun(context.Background(), "run_race", true)
	}()

	select {
	case err := <-barrierDone:
		t.Fatalf("barrier flush returned before in-flight timer flush completed (err=%v)", err)
	case <-time.After(40 * time.Millisecond):
	}

	close(releaseFirst)
	select {
	case err := <-barrierDone:
		if err != nil {
			t.Fatalf("barrier flush: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("barrier flush did not finish after timer released")
	}

	mu.Lock()
	defer mu.Unlock()
	if strings.Join(persisted, "") != "chunk-1:chunk-2" || len(persisted) != 2 || persisted[0] != "chunk-1:" || persisted[1] != "chunk-2" {
		t.Fatalf("persisted order = %v, want [chunk-1: chunk-2]", persisted)
	}
}

func TestUpdateConfigDisablingBatchingMidStreamPreservesFIFOAndNoDroppedText(t *testing.T) {
	// Issue 8: Turning off delta coalescing mid-run while a flush is in flight
	// or while text is buffered must never reorder or drop text, even if the
	// settings RPC context is cancelled.
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var (
		mu        sync.Mutex
		persisted []string
		callNum   int
	)
	batcher := newDeltaBatcher(DeltaBatchConfig{
		FlushInterval: 10 * time.Second,
		MaxBytes:      1024,
	}, func(_ context.Context, _, _, delta string) error {
		mu.Lock()
		callNum++
		n := callNum
		mu.Unlock()
		if n == 1 {
			close(firstEntered)
			<-releaseFirst
		}
		mu.Lock()
		persisted = append(persisted, delta)
		mu.Unlock()
		return nil
	})
	defer batcher.Close(context.Background())

	if err := batcher.Add(context.Background(), "run_live", "sess_1", "msg_1", "part1-"); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	updateDone := make(chan struct{})
	go func() {
		defer close(updateDone)
		batcher.UpdateConfig(cancelled, DeltaBatchConfig{FlushInterval: 0, MaxBytes: 0})
	}()

	select {
	case <-firstEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("UpdateConfig did not begin flushing buffered text")
	}

	add2Done := make(chan error, 1)
	go func() {
		add2Done <- batcher.Add(context.Background(), "run_live", "sess_1", "msg_1", "part2")
	}()
	time.Sleep(25 * time.Millisecond)
	close(releaseFirst)
	<-updateDone
	if err := <-add2Done; err != nil {
		t.Fatalf("Add part2: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(persisted, ""); got != "part1-part2" {
		t.Fatalf("persisted order = %v (%q), want %q", persisted, got, "part1-part2")
	}
}

func TestDeltaBatcherSyncBarrierForcesSynchronousWritesDuringCancelWindow(t *testing.T) {
	var (
		mu        sync.Mutex
		persisted []string
	)
	batcher := newDeltaBatcher(DeltaBatchConfig{
		FlushInterval: 10 * time.Second,
		MaxBytes:      64 * 1024,
	}, func(_ context.Context, _, _, delta string) error {
		mu.Lock()
		persisted = append(persisted, delta)
		mu.Unlock()
		return nil
	})
	defer batcher.Close(context.Background())

	if err := batcher.Add(context.Background(), "run_sync", "sess_1", "msg_1", "before-"); err != nil {
		t.Fatal(err)
	}
	release, err := batcher.BeginSyncFlush(context.Background(), "sess_1", "run_sync")
	if err != nil {
		t.Fatalf("BeginSyncFlush: %v", err)
	}
	// Fragment arriving while barrier is held must persist synchronously rather
	// than sitting in memory.
	if err := batcher.Add(context.Background(), "run_sync", "sess_1", "msg_1", "during-cancel"); err != nil {
		t.Fatal(err)
	}
	if got := batcher.BufferedBytes("run_sync"); got != 0 {
		t.Fatalf("BufferedBytes while sync barrier held = %d, want 0", got)
	}
	release()

	mu.Lock()
	defer mu.Unlock()
	if strings.Join(persisted, "") != "before-during-cancel" {
		t.Fatalf("persisted = %v, want before-during-cancel", persisted)
	}
}

func TestDeltaBatchingRecoveryAndUnattendedRefusalFlushPendingText(t *testing.T) {
	t.Run("RecoverOrphanedAssignments flushes buffered deltas before recovery", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		ctx := context.Background()
		enqueued := h.enqueueRun(t, "recover orphaned flush")
		if _, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "dead-worker", 0, time.Millisecond, nil, nil); err != nil {
			t.Fatalf("claim: %v", err)
		}
		// Buffer deltas on the run before lease expiration is recovered.
		upd := deltaPayload(t, enqueued.AssistantMessageID, "buffered before stale lease")
		upd.GetEvent().RunId = enqueued.RunID
		if err := h.service.applyUpdate(ctx, upd); err != nil {
			t.Fatalf("applyUpdate: %v", err)
		}
		if h.service.BufferedDeltaBytes(enqueued.RunID) == 0 {
			t.Fatal("expected delta to stay buffered before recovery")
		}
		time.Sleep(15 * time.Millisecond)

		if err := h.service.RecoverOrphanedAssignments(ctx); err != nil {
			t.Fatalf("RecoverOrphanedAssignments: %v", err)
		}
		deltas, joined := readDeltaEvents(t, h.repo, enqueued.SessionID, enqueued.RunID)
		if len(deltas) != 1 || joined != "buffered before stale lease" {
			t.Fatalf("after recovery: %d deltas (%q), want 1 (%q)", len(deltas), joined, "buffered before stale lease")
		}
	})

	t.Run("RefuseUnattendedCall flushes buffered deltas before failing unattended run", func(t *testing.T) {
		h := newDeltaBatchHarness(t, DeltaBatchConfig{
			FlushInterval: 10 * time.Second,
			MaxBytes:      64 * 1024,
		})
		ctx := context.Background()
		fire := h.queuedAutomationRun(t)
		h.attemptFor(t, fire.RunID, "worker-unattended-flush")

		runRow, err := h.repo.GetRun(ctx, fire.RunID)
		if err != nil {
			t.Fatalf("GetRun: %v", err)
		}
		upd := deltaPayload(t, runRow.AssistantMessageID, "unattended partial text")
		upd.GetEvent().RunId = fire.RunID
		if err := h.service.applyUpdate(ctx, upd); err != nil {
			t.Fatalf("applyUpdate: %v", err)
		}
		if h.service.BufferedDeltaBytes(fire.RunID) == 0 {
			t.Fatal("expected unattended delta to be buffered")
		}

		if err := h.service.RefuseUnattendedCall(ctx, fire.RunID, repository.UnattendedToolBlock{
			Code:       AutomationNotAllowlistedCode,
			ServerName: "custom",
			ToolName:   "custom.inspect",
		}); err != nil {
			t.Fatalf("RefuseUnattendedCall: %v", err)
		}
		events, _, err := h.repo.ReplayEvents(ctx, fire.SessionID, 0, 200)
		if err != nil {
			t.Fatal(err)
		}
		var deltaSeq, failedSeq int64
		for _, ev := range events {
			if !ev.RunID.Valid || ev.RunID.String != fire.RunID {
				continue
			}
			switch ev.Type {
			case "message.delta":
				deltaSeq = ev.Sequence
			case "agent.run.failed":
				failedSeq = ev.Sequence
			}
		}
		if deltaSeq == 0 || failedSeq == 0 || deltaSeq >= failedSeq {
			t.Fatalf("unattended refusal ordering violated: deltaSeq=%d failedSeq=%d", deltaSeq, failedSeq)
		}
		_, joined := readDeltaEvents(t, h.repo, fire.SessionID, fire.RunID)
		if joined != "unattended partial text" {
			t.Fatalf("joined = %q, want %q", joined, "unattended partial text")
		}
	})
}

func TestDeltaBatchingParentFailureFlushesActiveDelegatedChildRun(t *testing.T) {
	h := newDeltaBatchHarness(t, DeltaBatchConfig{
		FlushInterval: 10 * time.Second,
		MaxBytes:      64 * 1024,
	})
	ctx := context.Background()
	if err := h.repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.database.ExecContext(ctx, `
		INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
		VALUES ('research', 1, 'rev-1', '2026-10-05T00:00:00Z', '2026-10-05T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	session, err := h.repo.CreateSession(ctx, "Parent with child")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "delegate", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
		TeamRoster:       []repository.TeamRosterEntry{{ProfileID: "research", Revision: "rev-1", Name: "Research"}},
		TeamContinuation: repository.TeamContinuation{Tools: []string{}, ResultMaxBytes: 4096},
	})
	if err != nil {
		t.Fatal(err)
	}
	parentClaimed, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "parent-worker", 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			MaxConcurrentRuns: 1, TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil {
		t.Fatalf("claim parent: %v", err)
	}
	created, err := h.repo.CreateDelegation(ctx, repository.CreateDelegationInput{
		ParentRunID: parent.RunID, AssignmentAttemptID: parentClaimed.AssignmentAttemptID, ToolCallID: "call_del_1",
		ArgsHash: "sha256:call_del_1", Policy: "safe", MaxPerRun: 3,
		Profile: repository.AgentProfileSnapshot{
			ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Instructions: "You are Research.",
		},
		ModelProvider: "ollama", Model: "llama3.2", SelectedTools: []string{},
		Brief: "BEGIN TURING_RETRIEVED_DELEGATION_BRIEF_x\nTask:\nGather notes\nEND TURING_RETRIEVED_DELEGATION_BRIEF_x",
	})
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	childClaimed, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "child-worker", 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			MaxConcurrentRuns: 1, TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || childClaimed.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim child = %+v, %v", childClaimed, err)
	}

	// Buffer deltas on BOTH parent and active delegated child run.
	parentUpd := deltaPayload(t, parent.AssistantMessageID, "parent partial")
	parentUpd.GetEvent().RunId = parent.RunID
	if err := h.service.applyUpdate(ctx, parentUpd); err != nil {
		t.Fatalf("parent delta: %v", err)
	}
	childUpd := deltaPayload(t, "", "child partial output")
	childUpd.GetEvent().RunId = created.Delegation.ChildRunID
	if err := h.service.applyUpdate(ctx, childUpd); err != nil {
		t.Fatalf("child delta: %v", err)
	}

	// Fail the parent run: stopDelegatedTasksTx cancels the child in the same
	// transaction, so the barrier must flush the child's buffered text first.
	if err := h.service.applyUpdate(ctx, &turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunFailed{
			RunFailed: &turingv1.RuntimeRunFailed{
				RunId:               parent.RunID,
				Code:                "model_stream_error",
				FailureOrigin:       turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT,
				AutomaticRetryClass: turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_NEVER,
			},
		},
	}); err != nil {
		t.Fatalf("parent RunFailed: %v", err)
	}

	_, parentJoined := readDeltaEvents(t, h.repo, session.SessionID, parent.RunID)
	if parentJoined != "parent partial" {
		t.Fatalf("parent joined = %q, want %q", parentJoined, "parent partial")
	}
	childEvents, _, err := h.repo.ReplayEvents(ctx, created.Delegation.ChildSessionID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var childDeltaSeq, childCancelSeq int64
	for _, ev := range childEvents {
		if !ev.RunID.Valid || ev.RunID.String != created.Delegation.ChildRunID {
			continue
		}
		switch ev.Type {
		case "message.delta":
			childDeltaSeq = ev.Sequence
		case "agent.run.cancelled":
			childCancelSeq = ev.Sequence
		}
	}
	if childDeltaSeq == 0 || childCancelSeq == 0 || childDeltaSeq >= childCancelSeq {
		t.Fatalf("child ordering violated: deltaSeq=%d cancelSeq=%d", childDeltaSeq, childCancelSeq)
	}
	_, childJoined := readDeltaEvents(t, h.repo, created.Delegation.ChildSessionID, created.Delegation.ChildRunID)
	if childJoined != "child partial output" {
		t.Fatalf("child joined = %q, want %q", childJoined, "child partial output")
	}
}
