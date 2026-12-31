package runtime

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

type recordingBundledObserver struct {
	mu          sync.Mutex
	discoveries []int
	outcomes    []struct {
		server       string
		succeeded    bool
		infraFailure bool
	}
}

func (r *recordingBundledObserver) NotifyBundledDiscovery(_ context.Context, connectedWorkers int) {
	r.mu.Lock()
	r.discoveries = append(r.discoveries, connectedWorkers)
	r.mu.Unlock()
}

func (r *recordingBundledObserver) RecordBundledToolOutcome(serverName string, succeeded bool, infraFailure bool) {
	r.mu.Lock()
	r.outcomes = append(r.outcomes, struct {
		server       string
		succeeded    bool
		infraFailure bool
	}{server: serverName, succeeded: succeeded, infraFailure: infraFailure})
	r.mu.Unlock()
}

func findRuntimeHealth(t *testing.T, snap health.Snapshot, id health.ComponentID) health.ComponentSnapshot {
	t.Helper()
	for _, comp := range snap.Components {
		if comp.ID == id {
			return comp
		}
	}
	t.Fatalf("component %q not found in %+v", id, snap.Components)
	return health.ComponentSnapshot{}
}

func newRuntimeHealthServer(t *testing.T, clock *time.Time) (*Server, *health.Tracker, *recordingBundledObserver) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "runtime_health.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	bus := events.NewBus(16)
	srv := NewWithConfig(repo, bus, DispatchConfig{
		MaxConcurrentRuns: 1,
		LeaseDuration:     30 * time.Second,
		MaxAttempts:       3,
	}, nil)
	var mu sync.Mutex
	srv.healthNow = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return *clock
	}
	srv.healthStartupGrace = 10 * time.Second
	tracker := health.NewTrackerWithClock(srv.healthNow)
	if err := srv.AttachHealth(tracker); err != nil {
		t.Fatal(err)
	}
	observer := &recordingBundledObserver{}
	srv.SetBundledMCPHealthObserver(observer)
	return srv, tracker, observer
}

func TestWorkerHealthDegradesOnStartupGraceExpiredIdleLeaseAndRecoversOnHeartbeat(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	srv, tracker, _ := newRuntimeHealthServer(t, &now)

	// Within startup grace: stays starting (ok: true).
	srv.RefreshHealth(ctx)
	if snap := tracker.Snapshot(); !snap.OK || findRuntimeHealth(t, snap, health.ComponentWorker).State != health.StateStarting {
		t.Fatalf("within startup grace = %+v, want starting ok:true", snap)
	}

	// Past startup grace with no worker ever connected -> degraded (ok: false).
	now = now.Add(15 * time.Second)
	srv.RefreshHealth(ctx)
	if snap := tracker.Snapshot(); snap.OK || findRuntimeHealth(t, snap, health.ComponentWorker).State != health.StateDegraded {
		t.Fatalf("past startup grace = %+v, want degraded ok:false", snap)
	}

	// Register a worker advertising ONLY OpenAI (no local model): worker ready,
	// local_engine degraded with needs_person (local_model_not_advertised).
	w := &worker{
		commands:      make(chan workerCommand, 4),
		done:          make(chan struct{}),
		maxConcurrent: 1,
		assignments:   map[string]assignment{},
		lastHeartbeat: now,
		capabilities: &registeredWorkerCapabilities{
			models: []registeredModelCapability{{provider: "openai_compatible", model: "gpt-4o-mini"}},
		},
	}
	srv.mu.Lock()
	srv.workers["w1"] = w
	srv.mu.Unlock()

	srv.RefreshHealth(ctx)
	snap := tracker.Snapshot()
	if got := findRuntimeHealth(t, snap, health.ComponentWorker); got.State != health.StateReady {
		t.Fatalf("worker after connect = %+v, want ready", got)
	}
	if got := findRuntimeHealth(t, snap, health.ComponentLocalEngine); got.State != health.StateDegraded ||
		got.ReasonCode != health.ReasonLocalModelNotAdvertised || got.Remedy != health.RemedyNeedsPerson {
		t.Fatalf("local_engine without local model = %+v, want degraded needs_person local_model_not_advertised", got)
	}

	// Add local model -> local_engine clears degraded and becomes ready.
	w.mu.Lock()
	w.capabilities.models = append(w.capabilities.models, registeredModelCapability{provider: "ollama", model: "qwen2.5:7b"})
	w.mu.Unlock()
	srv.RefreshHealth(ctx)
	if snap := tracker.Snapshot(); !snap.OK || snap.Readiness != health.ReadinessReady {
		t.Fatalf("with local model = %+v, want ready ok:true", snap)
	}

	// Idle worker stops heartbeating past LeaseDuration -> worker degrades!
	now = now.Add(35 * time.Second)
	srv.RefreshHealth(ctx)
	if snap := tracker.Snapshot(); snap.OK || findRuntimeHealth(t, snap, health.ComponentWorker).State != health.StateDegraded {
		t.Fatalf("after expired idle heartbeat = %+v, want degraded ok:false", snap)
	}

	// Heartbeat resumes -> RefreshHealth restores worker to ready!
	w.mu.Lock()
	w.lastHeartbeat = now
	w.mu.Unlock()
	srv.RefreshHealth(ctx)
	if snap := tracker.Snapshot(); !snap.OK || findRuntimeHealth(t, snap, health.ComponentWorker).State != health.StateReady {
		t.Fatalf("after resumed heartbeat = %+v, want ready ok:true", snap)
	}
}

func TestWorkerDiscoveryFailureReachesErrorAfterThreeFailures(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	srv, tracker, _ := newRuntimeHealthServer(t, &now)

	srv.recordWorkerDiscoveryFailed()
	srv.recordWorkerDiscoveryFailed()
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentWorker); got.State == health.StateError {
		t.Fatalf("2 discovery failures should not be error: %+v", got)
	}
	srv.recordWorkerDiscoveryFailed()
	got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentWorker)
	if got.State != health.StateError || got.ReasonCode != health.ReasonWorkerDiscoveryFailed || got.Remedy != health.RemedyRestartMayFix {
		t.Fatalf("3 discovery failures = %+v, want error restart_may_fix worker_discovery_failed", got)
	}
}

func TestLocalEngineDebugToolDoesNotClearErrorAndFailureCodesClassifyProperly(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	srv, tracker, _ := newRuntimeHealthServer(t, &now)
	localRun := repository.Run{ModelProvider: "ollama"}

	// 1. model_provider_unavailable -> immediate error needs_person.
	srv.recordLocalProviderFailed(localRun, "model_provider_unavailable")
	got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine)
	if got.State != health.StateError || got.Remedy != health.RemedyNeedsPerson || got.ReasonCode != health.ReasonProviderUnconfigured {
		t.Fatalf("model_provider_unavailable = %+v, want error needs_person provider_unconfigured", got)
	}

	// 2. Debug `/tool system.time` completion (no ProviderTiming, no TokenUsage)
	// MUST NOT clear the active local_engine error.
	srv.recordLocalProviderCompleted(localRun, &turingv1.RuntimeRunCompleted{
		RunId: "run_debug", Content: `{"time":"now"}`,
	})
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateError {
		t.Fatalf("debug /tool completion cleared local_engine error: %+v", got)
	}

	// 3. Zero model_turns explicitly also MUST NOT clear.
	zeroTurns := int32(0)
	srv.recordLocalProviderCompleted(localRun, &turingv1.RuntimeRunCompleted{
		RunId: "run_zero", ProviderTiming: &turingv1.RunProviderTiming{ModelTurns: &zeroTurns},
	})
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateError {
		t.Fatalf("zero-turn completion cleared local_engine error: %+v", got)
	}

	// 4. Real model turn clears the error.
	oneTurn := int32(1)
	srv.recordLocalProviderCompleted(localRun, &turingv1.RuntimeRunCompleted{
		RunId: "run_real", ProviderTiming: &turingv1.RunProviderTiming{ModelTurns: &oneTurn},
	})
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateReady {
		t.Fatalf("real model completion = %+v, want ready", got)
	}

	// 5. Alternating model_request_failed + model_timeout -> error restart_may_fix at 3,
	// then upgrades to needs_person on 3rd model_request_failed.
	srv.recordLocalProviderFailed(localRun, "model_request_failed")
	srv.recordLocalProviderFailed(localRun, "model_timeout")
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateReady {
		t.Fatalf("2 mixed failures = %+v, want ready", got)
	}
	srv.recordLocalProviderFailed(localRun, "model_request_failed")
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateError || got.Remedy != health.RemedyRestartMayFix {
		t.Fatalf("3 mixed failures = %+v, want error restart_may_fix", got)
	}
	srv.recordLocalProviderFailed(localRun, "model_unavailable")
	srv.recordLocalProviderFailed(localRun, "model_request_failed")
	if got := findRuntimeHealth(t, tracker.Snapshot(), health.ComponentLocalEngine); got.State != health.StateError || got.Remedy != health.RemedyNeedsPerson {
		t.Fatalf("3rd model_request_failed = %+v, want error needs_person", got)
	}
}

func TestBundledToolOutcomesIgnoreOrdinaryToolErrorsAndCountOnlyTransportFailures(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	srv, _, observer := newRuntimeHealthServer(t, &now)

	// Ordinary JSON-RPC / missing-file tool error ("mcp_call_failed") must NOT
	// be forwarded as an infrastructure failure.
	srv.recordBundledToolOutcome("files", "failed", "mcp_call_failed")
	srv.recordBundledToolOutcome("files", "failed", "mcp_call_failed")
	srv.recordBundledToolOutcome("files", "failed", "mcp_call_failed")
	if len(observer.outcomes) != 0 {
		t.Fatalf("ordinary mcp_call_failed forwarded to MCP health: %+v", observer.outcomes)
	}

	// Genuine transport failure IS forwarded as infraFailure=true.
	srv.recordBundledToolOutcome("files", "failed", "mcp_transport_failed")
	srv.recordBundledToolOutcome("files", "completed", "")
	if len(observer.outcomes) != 2 || !observer.outcomes[0].infraFailure || !observer.outcomes[1].succeeded {
		t.Fatalf("outcomes = %+v, want [infraFailure, succeeded]", observer.outcomes)
	}
}
