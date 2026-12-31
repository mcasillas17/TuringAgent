package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
)

type approvalPushExecutor struct {
	poster      func(context.Context, *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error)
	resumer     func(context.Context, tools.ApprovalResume) error
	waiter      func(context.Context, string, func(context.Context, string) (string, error)) (string, error)
	waitTimeout time.Duration

	fallbackCalls atomic.Int32
	fallbackToken string
	mcpCalls      atomic.Int32
	mcpTokens     chan string
	results       chan error
}

func newApprovalPushExecutor(waitTimeout time.Duration, fallbackToken string) *approvalPushExecutor {
	return &approvalPushExecutor{
		waitTimeout:   waitTimeout,
		fallbackToken: fallbackToken,
		mcpTokens:     make(chan string, 8),
		results:       make(chan error, 4),
	}
}

func (e *approvalPushExecutor) SetToolBeaconPoster(post func(context.Context, *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error)) {
	e.poster = post
}

func (e *approvalPushExecutor) SetApprovalResumer(resume func(context.Context, tools.ApprovalResume) error) {
	e.resumer = resume
}

func (e *approvalPushExecutor) SetApprovalWaiter(wait func(context.Context, string, func(context.Context, string) (string, error)) (string, error)) {
	e.waiter = wait
}

func (e *approvalPushExecutor) Execute(ctx context.Context, job *turingv1.AgentJob, _ func(*turingv1.RuntimeUpdate) error) error {
	runner := &tools.Runner{
		PostBeacon:       e.poster,
		WaitApprovalPush: e.waiter,
		WaitApproval: func(ctx context.Context, _ string) (string, error) {
			e.fallbackCalls.Add(1)
			if e.fallbackToken != "" {
				return e.fallbackToken, nil
			}
			<-ctx.Done()
			return "", ctx.Err()
		},
		ResumeApproved:      e.resumer,
		ApprovalWaitTimeout: e.waitTimeout,
	}
	_, err := runner.Run(ctx, tools.RunInput{
		AgentID:    turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		RunID:      job.GetRunId(),
		TraceID:    job.GetTraceId(),
		ServerName: "files",
		ToolName:   "files.create",
		MCPClient:  recordingPushMCPClient{calls: &e.mcpCalls, tokens: e.mcpTokens},
	})
	e.results <- err
	return err
}

type recordingPushMCPClient struct {
	calls  *atomic.Int32
	tokens chan string
}

func (c recordingPushMCPClient) CallTool(_ context.Context, _ string, _ map[string]any, tokens ...string) (map[string]any, error) {
	c.calls.Add(1)
	tok := ""
	if len(tokens) > 0 {
		tok = tokens[0]
	}
	select {
	case c.tokens <- tok:
	default:
	}
	return map[string]any{"ok": true}, nil
}

func startApprovalPushWorker(t *testing.T, workerID string, waitTimeout time.Duration, fallbackInterval time.Duration, fallbackToken string) (*Worker, *fakeStream, *approvalPushExecutor, *turingv1.AgentJob, chan error) {
	t.Helper()
	executor := newApprovalPushExecutor(waitTimeout, fallbackToken)
	stream := newFakeStream()
	w := New(Options{
		WorkerID:                     workerID,
		AgentID:                      turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		MaxConcurrentRuns:            1,
		HeartbeatInterval:            time.Hour,
		FallbackApprovalPollInterval: fallbackInterval,
	}, &fakeRuntimeClient{stream: stream}, executor)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("push worker did not exit")
		}
	})
	<-stream.sent // WorkerReady
	job := &turingv1.AgentJob{
		JobId:                "job_push",
		RunId:                "run_push",
		TraceId:              "trace_push",
		AgentId:              turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		Attempt:              2,
		ExpectedStateVersion: 4,
		AssignmentAttemptId:  "attempt_push_2",
	}
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_RunAssigned{RunAssigned: job}}
	return w, stream, executor, job, done
}

func awaitBeforeBeacon(t *testing.T, stream *fakeStream) *turingv1.ToolCallBeacon {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case update := <-stream.sent:
			if b := update.GetToolBeacon(); b != nil && b.GetPhase() == turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE {
				return b
			}
		case <-deadline:
			t.Fatal("timed out waiting for BEFORE beacon")
		}
	}
}

func awaitAfterBeaconAndAccept(t *testing.T, stream *fakeStream, callID string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case update := <-stream.sent:
			if b := update.GetToolBeacon(); b != nil && b.GetPhase() == turingv1.ToolCallPhase_TOOL_CALL_PHASE_AFTER && b.GetToolCallId() == callID {
				stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ToolPolicyDecision{
					ToolPolicyDecision: &turingv1.ToolPolicyDecision{
						ToolCallId:      callID,
						Phase:           turingv1.ToolCallPhase_TOOL_CALL_PHASE_AFTER,
						Decision:        turingv1.ToolPolicyDecision_DECISION_ALLOW,
						RunStateVersion: 6,
					},
				}}
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for AFTER beacon")
		}
	}
}

// TestPushedApprovalWakesExactWaiterWithoutPollingAndIgnoresDuplicates proves
// TUR-012 on the worker:
//   - A matching pushed RuntimeApprovalUpdated wakes the tool waiter immediately
//     with ZERO fallback poll calls.
//   - Mismatched identity updates (wrong run_id, wrong assignment_attempt_id,
//     wrong attempt, stale state_version) are ignored and never wake the waiter.
//   - Duplicate and late identical pushes never invoke the tool twice.
func TestPushedApprovalWakesExactWaiterWithoutPollingAndIgnoresDuplicates(t *testing.T) {
	_, stream, executor, job, _ := startApprovalPushWorker(t, "worker-push-exact", 5*time.Second, 5*time.Second, "")

	before := awaitBeforeBeacon(t, stream)
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ToolPolicyDecision{
		ToolPolicyDecision: &turingv1.ToolPolicyDecision{
			ToolCallId:      before.GetToolCallId(),
			Phase:           turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Decision:        turingv1.ToolPolicyDecision_DECISION_APPROVAL_REQUIRED,
			ApprovalId:      "appr_push_exact",
			RunStateVersion: 5,
		},
	}}

	// Send mismatched waiter identities first — NONE of these may wake the waiter.
	mismatches := []*turingv1.RuntimeApprovalUpdated{
		{ApprovalId: "appr_push_exact", ApprovalToken: "wrong-run", Status: "approved", StateVersion: 5, RunId: "run_other", AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: job.GetAttempt()},
		{ApprovalId: "appr_push_exact", ApprovalToken: "wrong-att", Status: "approved", StateVersion: 5, RunId: job.GetRunId(), AssignmentAttemptId: "attempt_other", Attempt: job.GetAttempt()},
		{ApprovalId: "appr_push_exact", ApprovalToken: "wrong-num", Status: "approved", StateVersion: 5, RunId: job.GetRunId(), AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: 1},
		{ApprovalId: "appr_push_exact", ApprovalToken: "stale-ver", Status: "approved", StateVersion: 4, RunId: job.GetRunId(), AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: job.GetAttempt()},
	}
	for _, bad := range mismatches {
		stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: bad}}
	}
	select {
	case update := <-stream.sent:
		t.Fatalf("mismatched approval update unexpectedly woke waiter: %+v", update)
	case <-time.After(60 * time.Millisecond):
	}
	if got := executor.fallbackCalls.Load(); got != 0 {
		t.Fatalf("fallback poll count while waiting for push = %d, want 0", got)
	}

	// Send the exact matching push PLUS duplicate deliveries.
	matching := &turingv1.RuntimeApprovalUpdated{
		ApprovalId:          "appr_push_exact",
		ApprovalToken:       "pushed-jwt-token",
		Status:              "approved",
		StateVersion:        5,
		RunId:               job.GetRunId(),
		AssignmentAttemptId: job.GetAssignmentAttemptId(),
		Attempt:             job.GetAttempt(),
	}
	started := time.Now()
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: matching}}
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: matching}}

	// Worker wakes immediately and sends ApprovalResumeReady.
	var ready *turingv1.RuntimeApprovalResumeReady
	deadline := time.After(500 * time.Millisecond)
	for ready == nil {
		select {
		case update := <-stream.sent:
			ready = update.GetApprovalResumeReady()
		case <-deadline:
			t.Fatal("pushed approval did not wake waiter promptly")
		}
	}
	if elapsed := time.Since(started); elapsed > 500*time.Millisecond {
		t.Fatalf("push wakeup latency = %v, want immediate (<500ms, no 1s polling)", elapsed)
	}
	if ready.GetApprovalId() != "appr_push_exact" || ready.GetExpectedStateVersion() != 5 {
		t.Fatalf("ready = %+v", ready)
	}

	// Accept resume; send a late duplicate push as well.
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalResumeAccepted{
		ApprovalResumeAccepted: &turingv1.RuntimeApprovalResumeAccepted{
			RunId:               job.GetRunId(),
			ApprovalId:          "appr_push_exact",
			StateVersion:        6,
			AssignmentAttemptId: job.GetAssignmentAttemptId(),
		},
	}}
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: matching}}

	select {
	case tok := <-executor.mcpTokens:
		if tok != "pushed-jwt-token" {
			t.Fatalf("MCP tool token = %q, want pushed-jwt-token", tok)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for MCP tool call")
	}

	awaitAfterBeaconAndAccept(t, stream, before.GetToolCallId())
	if err := <-executor.results; err != nil {
		t.Fatalf("executor result = %v, want nil", err)
	}
	if got := executor.fallbackCalls.Load(); got != 0 {
		t.Fatalf("fallback poll count = %d, want 0 on push path", got)
	}
	if got := executor.mcpCalls.Load(); got != 1 {
		t.Fatalf("MCP tool call count = %d, want exactly 1 despite duplicate pushes", got)
	}
}

// TestApprovalWaitFallsBackToPollingWhenPushIsAbsent proves that fallback
// polling stays active as the reconnect/legacy safety net when no push arrives
// within FallbackApprovalPollInterval.
func TestApprovalWaitFallsBackToPollingWhenPushIsAbsent(t *testing.T) {
	_, stream, executor, job, _ := startApprovalPushWorker(t, "worker-push-fallback", 5*time.Second, 30*time.Millisecond, "polled-fallback-token")

	before := awaitBeforeBeacon(t, stream)
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ToolPolicyDecision{
		ToolPolicyDecision: &turingv1.ToolPolicyDecision{
			ToolCallId:      before.GetToolCallId(),
			Phase:           turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Decision:        turingv1.ToolPolicyDecision_DECISION_APPROVAL_REQUIRED,
			ApprovalId:      "appr_fallback",
			RunStateVersion: 5,
		},
	}}

	// Wait until the fallback poller has run (after the 30ms fallback window).
	deadline := time.Now().Add(2 * time.Second)
	for executor.fallbackCalls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if executor.fallbackCalls.Load() < 1 {
		t.Fatal("expected fallback poller to run when push was absent")
	}

	// Token alone still obeys the resume gate until the orchestrator delivers
	// the decision command (via TUR-024 redelivery).
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{
		ApprovalUpdated: &turingv1.RuntimeApprovalUpdated{
			ApprovalId:          "appr_fallback",
			Status:              "approved",
			StateVersion:        5,
			RunId:               job.GetRunId(),
			AssignmentAttemptId: job.GetAssignmentAttemptId(),
			Attempt:             job.GetAttempt(),
		},
	}}
	// Expect Ready, then accept it.
	readyDeadline := time.After(2 * time.Second)
	for {
		select {
		case update := <-stream.sent:
			if update.GetApprovalResumeReady() != nil {
				goto accepted
			}
		case <-readyDeadline:
			t.Fatal("timed out waiting for Ready after redelivered decision")
		}
	}
accepted:
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalResumeAccepted{
		ApprovalResumeAccepted: &turingv1.RuntimeApprovalResumeAccepted{
			RunId:               job.GetRunId(),
			ApprovalId:          "appr_fallback",
			StateVersion:        6,
			AssignmentAttemptId: job.GetAssignmentAttemptId(),
		},
	}}
	select {
	case tok := <-executor.mcpTokens:
		if tok != "polled-fallback-token" {
			t.Fatalf("MCP tool token = %q, want polled-fallback-token", tok)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for MCP tool call")
	}
	awaitAfterBeaconAndAccept(t, stream, before.GetToolCallId())
	if err := <-executor.results; err != nil {
		t.Fatalf("executor result = %v, want nil", err)
	}
}

// TestMismatchedDeniedAndExpiredPushesDoNotCancelActiveRun proves that a
// denied or expired RuntimeApprovalUpdated naming the wrong run, wrong
// assignment_attempt_id, wrong attempt, or a stale state_version is rejected
// and never cancels the active run.
func TestMismatchedDeniedAndExpiredPushesDoNotCancelActiveRun(t *testing.T) {
	_, stream, executor, job, _ := startApprovalPushWorker(t, "worker-mismatch-deny", 5*time.Second, 5*time.Second, "")

	before := awaitBeforeBeacon(t, stream)
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ToolPolicyDecision{
		ToolPolicyDecision: &turingv1.ToolPolicyDecision{
			ToolCallId:      before.GetToolCallId(),
			Phase:           turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Decision:        turingv1.ToolPolicyDecision_DECISION_APPROVAL_REQUIRED,
			ApprovalId:      "appr_mismatch_deny",
			RunStateVersion: 5,
		},
	}}

	mismatchedTerminals := []*turingv1.RuntimeApprovalUpdated{
		{ApprovalId: "appr_mismatch_deny", Status: "denied", StateVersion: 5, RunId: "run_other", AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: job.GetAttempt()},
		{ApprovalId: "appr_mismatch_deny", Status: "expired", StateVersion: 5, RunId: job.GetRunId(), AssignmentAttemptId: "attempt_other", Attempt: job.GetAttempt()},
		{ApprovalId: "appr_mismatch_deny", Status: "denied", StateVersion: 5, RunId: job.GetRunId(), AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: 1},
		{ApprovalId: "appr_mismatch_deny", Status: "expired", StateVersion: 4, RunId: job.GetRunId(), AssignmentAttemptId: job.GetAssignmentAttemptId(), Attempt: job.GetAttempt()},
	}
	for _, bad := range mismatchedTerminals {
		stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: bad}}
	}
	select {
	case unexpected := <-stream.sent:
		t.Fatalf("mismatched terminal approval push disturbed active run: %+v", unexpected)
	case <-time.After(60 * time.Millisecond):
	}

	// Matching approval still succeeds cleanly on the untouched run.
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{
		ApprovalUpdated: &turingv1.RuntimeApprovalUpdated{
			ApprovalId:          "appr_mismatch_deny",
			ApprovalToken:       "valid-token",
			Status:              "approved",
			StateVersion:        5,
			RunId:               job.GetRunId(),
			AssignmentAttemptId: job.GetAssignmentAttemptId(),
			Attempt:             job.GetAttempt(),
		},
	}}
	deadline := time.After(2 * time.Second)
	for {
		select {
		case update := <-stream.sent:
			if update.GetApprovalResumeReady() != nil {
				goto sendAccepted
			}
		case <-deadline:
			t.Fatal("timed out waiting for Ready after mismatched terminal pushes")
		}
	}
sendAccepted:
	stream.recv <- &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalResumeAccepted{
		ApprovalResumeAccepted: &turingv1.RuntimeApprovalResumeAccepted{
			RunId: job.GetRunId(), ApprovalId: "appr_mismatch_deny", StateVersion: 6, AssignmentAttemptId: job.GetAssignmentAttemptId(),
		},
	}}
	select {
	case tok := <-executor.mcpTokens:
		if tok != "valid-token" {
			t.Fatalf("token = %q, want valid-token", tok)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for MCP call")
	}
	awaitAfterBeaconAndAccept(t, stream, before.GetToolCallId())
	if err := <-executor.results; err != nil {
		t.Fatalf("executor result = %v, want nil", err)
	}
}

// TestFallbackPollCadenceNeverPollsEverySecond proves TUR-012 over an extended
// wait: the fallback poller uses the configured FallbackApprovalPollInterval
// rather than resuming 1-second polling, and a late push still wakes
// immediately and cancels the fallback poll loop.
func TestFallbackPollCadenceNeverPollsEverySecond(t *testing.T) {
	const fallbackInterval = 80 * time.Millisecond
	var polls atomic.Int32

	w := New(Options{
		WorkerID:                     "worker-cadence",
		MaxConcurrentRuns:            1,
		FallbackApprovalPollInterval: fallbackInterval,
	}, nil, nil)
	w.rememberApproval("appr_cadence", "run_cadence")

	// Realistic looping fallback poller using the exact same fallbackInterval
	// (mirroring cmd/runtime/main.go using DefaultFallbackApprovalPollInterval).
	fallback := func(ctx context.Context, _ string) (string, error) {
		ticker := time.NewTicker(fallbackInterval)
		defer ticker.Stop()
		for {
			polls.Add(1)
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-ticker.C:
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Deliver a late push after 210ms (2.6x fallbackInterval): fallback starts
	// at ~80ms (poll #1) and ticks once at ~160ms (poll #2); push wakes at 210ms.
	go func() {
		time.Sleep(210 * time.Millisecond)
		_ = w.handleApprovalUpdated(ctx, nil, &turingv1.RuntimeApprovalUpdated{
			ApprovalId:    "appr_cadence",
			ApprovalToken: "late-pushed-token",
			Status:        "approved",
			StateVersion:  5,
		})
	}()

	tok, err := w.waitApprovalDecision(ctx, "appr_cadence", fallback)
	if err != nil || tok != "late-pushed-token" {
		t.Fatalf("waitApprovalDecision = %q, %v; want late-pushed-token, nil", tok, err)
	}
	if got := polls.Load(); got < 1 || got > 3 {
		t.Fatalf("fallback poll count over 210ms with 80ms interval = %d, want between 1 and 3", got)
	}
}
