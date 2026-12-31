package app

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

type holdingMultiSlotExecutor struct {
	mu       sync.Mutex
	assigned map[string]struct{}
	started  chan string
	release  chan struct{}
}

func newHoldingMultiSlotExecutor() *holdingMultiSlotExecutor {
	return &holdingMultiSlotExecutor{
		assigned: map[string]struct{}{},
		started:  make(chan string, 16),
		release:  make(chan struct{}),
	}
}

func (e *holdingMultiSlotExecutor) Execute(
	ctx context.Context,
	job *turingv1.AgentJob,
	emit func(*turingv1.RuntimeUpdate) error,
) error {
	e.mu.Lock()
	e.assigned[job.GetRunId()] = struct{}{}
	e.mu.Unlock()
	e.started <- job.GetRunId()

	select {
	case <-e.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	return emit(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                job.GetRunId(),
				AssistantMessageId:   job.GetAssistantMessageId(),
				Content:              "done",
				ExpectedStateVersion: job.GetExpectedStateVersion(),
			},
		},
	})
}

// Verifies that app.New wires Config.AttendedReserveSlots into RuntimeService's
// DispatchConfig end-to-end: at concurrency 2 with reserve 1, two due
// automations dispatch only one run while the 2nd slot stays open for an
// arriving owner chat turn.
func TestAppNewWiresAttendedReserveSlotsToRuntimeDispatch(t *testing.T) {
	ctx := context.Background()
	application, err := New(config.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "consumer-token",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		DatabasePath:             filepath.Join(t.TempDir(), "reserve-wiring.db"),
		SkillsRoot:               t.TempDir(),
		TeamRoot:                 t.TempDir(),
		MCPConfigRoot:            t.TempDir(),
		LocalModel:               "llama3.2",
		LocalContextWindowTokens: 32768,
		JobTimeoutMS:             60000,
		JobMaxAttempts:           3,
		MaxConcurrentRunsGeneral: 2,
		AttendedReserveSlots:     1,
		MaxToolCallsPerRun:       10,
		ApprovalTTLMS:            65000,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)

	internalConn := newBufconnClient(t, application.InternalServer)
	exec := newHoldingMultiSlotExecutor()
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorkerWithExecutor(workerCtx, runtimetestkit.WorkerConfig{
			Conn:                internalConn,
			RuntimeToken:        "runtime-token",
			WorkerID:            "worker-reserve-wiring",
			MaxConcurrentRuns:   2,
			OllamaBaseURL:       "http://127.0.0.1:11434",
			LocalModel:          "llama3.2",
			TeamProtocolVersion: 1,
		}, exec)
	}()
	t.Cleanup(func() {
		close(exec.release)
		stopWorker()
		<-workerDone
	})

	waitFor(t, "2-slot worker registration", func() bool {
		return application.RuntimeService.ValidateRouting(ctx, repository.RoutingRequirements{
			AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
		}) == nil
	})

	// Fire two unattended automations while concurrency=2 and reserve=1.
	defaults := repository.AutomationRunDefaults{
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	}
	fired := make([]repository.AutomationFire, 0, 2)
	for _, name := range []string{"Auto A", "Auto B"} {
		auto, err := application.Repository.CreateAutomation(ctx, repository.AutomationInput{
			Name: name, Prompt: "digest",
			Schedule: repository.Schedule{Kind: repository.ScheduleInterval, Interval: 5 * time.Minute},
			Enabled:  true,
		})
		if err != nil {
			t.Fatal(err)
		}
		dueAt, err := time.Parse(time.RFC3339Nano, auto.NextDueAt)
		if err != nil {
			t.Fatal(err)
		}
		fire, ok, err := application.Repository.ClaimDueAutomation(ctx, dueAt, defaults)
		if err != nil || !ok {
			t.Fatalf("ClaimDueAutomation(%s): ok=%v err=%v", name, ok, err)
		}
		fired = append(fired, fire)
	}
	if err := application.RuntimeService.DispatchPending(ctx); err != nil {
		t.Fatal(err)
	}

	// Exactly one automation must start; the 2nd must wait because slot 2 is reserved.
	select {
	case firstRun := <-exec.started:
		if firstRun != fired[0].RunID {
			t.Fatalf("first started run = %q, want %q", firstRun, fired[0].RunID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("first automation never dispatched")
	}
	select {
	case secondRun := <-exec.started:
		t.Fatalf("2nd automation %q dispatched into reserved attended slot (app.New reserve wiring broken)", secondRun)
	case <-time.After(100 * time.Millisecond):
	}

	// An owner chat turn immediately claims the reserved 2nd slot.
	sess, err := application.Repository.CreateSession(ctx, "Owner")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := application.Repository.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := application.RuntimeService.DispatchPending(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case started := <-exec.started:
		if started != owner.RunID {
			t.Fatalf("2nd started run = %q, want owner turn %q", started, owner.RunID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("owner turn never dispatched into reserved slot")
	}
}
