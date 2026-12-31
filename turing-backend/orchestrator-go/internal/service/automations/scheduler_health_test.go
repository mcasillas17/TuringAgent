package automations

import (
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestSchedulerTickHealthThresholdCorruptQuietAndErrorPrecedence(t *testing.T) {
	h := newSchedulerHarness(t)
	ctx := h.ctx
	tracker := health.NewTracker()
	scheduler := NewScheduler(h.repo, h.bus, nil, repository.AutomationRunDefaults{
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err := scheduler.AttachHealth(ctx, tracker, true); err != nil {
		t.Fatal(err)
	}

	server := New(h.repo)
	server.SetQuietHealthNotifier(scheduler.RefreshQuietHealth)

	// Healthy tick -> ready.
	if err := scheduler.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady {
		t.Fatalf("healthy tick = %+v, want ready", got)
	}

	// Corrupt quiet setting is an error needing a person, NEVER paused.
	if _, err := h.database.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, revision, updated_at)
		VALUES ('unattended_quiet', 'corrupt-json', 4, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Tick(ctx); err != nil {
		t.Fatalf("tick with corrupt quiet failed unexpectedly: %v", err)
	}
	got := tracker.Snapshot().Components[0]
	if got.State != health.StateError || got.Remedy != health.RemedyNeedsPerson || got.ReasonCode != health.ReasonQuietSettingCorrupt {
		t.Fatalf("corrupt quiet = %+v, want error needs_person quiet_setting_corrupt (never paused)", got)
	}

	// Operator repairs the corrupt quiet setting to quiet=true -> clears error and shows paused (owner_quiet).
	if _, err := server.SetUnattendedQuiet(ctx, &turingv1.SetUnattendedQuietRequest{Quiet: true, Revision: 4}); err != nil {
		t.Fatalf("repair quiet: %v", err)
	}
	got = tracker.Snapshot().Components[0]
	if got.State != health.StatePaused || got.ReasonCode != health.ReasonOwnerQuiet || got.Remedy != health.RemedyNone {
		t.Fatalf("after repairing corrupt quiet to on = %+v, want paused owner_quiet", got)
	}

	// Turning quiet off returns scheduler to ready.
	if _, err := server.SetUnattendedQuiet(ctx, &turingv1.SetUnattendedQuietRequest{Quiet: false, Revision: 5}); err != nil {
		t.Fatal(err)
	}
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady {
		t.Fatalf("after quiet off = %+v, want ready", got)
	}

	// Simulate 3 consecutive tick failures (closed DB) -> error restart_may_fix,
	// and turning quiet on MUST NOT mask that active error.
	if err := h.database.Close(); err != nil {
		t.Fatal(err)
	}
	_ = scheduler.Tick(ctx)
	_ = scheduler.Tick(ctx)
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady {
		t.Fatalf("after 2 failed ticks = %+v, want still ready", got)
	}
	_ = scheduler.Tick(ctx)
	got = tracker.Snapshot().Components[0]
	if got.State != health.StateError || got.Remedy != health.RemedyRestartMayFix || got.ReasonCode != health.ReasonSchedulerTickFailed {
		t.Fatalf("after 3 failed ticks = %+v, want error restart_may_fix", got)
	}
	// Owner quiet must not mask the active scheduler error.
	scheduler.RefreshQuietHealth(true)
	if got := tracker.Snapshot().Components[0]; got.State != health.StateError || got.ReasonCode != health.ReasonSchedulerTickFailed {
		t.Fatalf("quiet masked active scheduler error: %+v", got)
	}
	_ = time.Second
}
