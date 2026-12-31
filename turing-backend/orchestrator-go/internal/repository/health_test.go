package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
)

func TestDatabaseHealthProbeHonorsThresholdAndDefinitiveClose(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	tracker := health.NewTracker()
	if err := repo.ClaimDatabaseHealth(tracker); err != nil {
		t.Fatalf("ClaimDatabaseHealth: %v", err)
	}
	if err := repo.ProbeDatabaseHealth(ctx); err != nil {
		t.Fatalf("initial probe: %v", err)
	}
	if snap := tracker.Snapshot(); !snap.OK || snap.Readiness != health.ReadinessReady {
		t.Fatalf("initial snapshot = %+v, want ready", snap)
	}

	// Simulate transient ping errors: 2 stay ready, 3rd transitions to error.
	var pingErr error
	repo.dbPing = func(context.Context) error { return pingErr }
	pingErr = errors.New("sqlite busy: transient lock")
	_ = repo.ProbeDatabaseHealth(ctx)
	_ = repo.ProbeDatabaseHealth(ctx)
	if snap := tracker.Snapshot(); !snap.OK || snap.Components[0].State != health.StateReady {
		t.Fatalf("after 2 transient failures = %+v, want still ready", snap)
	}
	_ = repo.ProbeDatabaseHealth(ctx)
	if snap := tracker.Snapshot(); snap.OK || snap.Readiness != health.ReadinessUnhealthy ||
		snap.Components[0].State != health.StateError || snap.Components[0].Remedy != health.RemedyRestartMayFix {
		t.Fatalf("after 3 transient failures = %+v, want unhealthy error restart_may_fix", snap)
	}

	// Recovery clears the error on own success.
	pingErr = nil
	if err := repo.ProbeDatabaseHealth(ctx); err != nil {
		t.Fatalf("recovery probe: %v", err)
	}
	if snap := tracker.Snapshot(); !snap.OK || snap.Components[0].State != health.StateReady {
		t.Fatalf("after recovery = %+v, want ready", snap)
	}

	// Definitive closed connection fails immediately without waiting for 3.
	pingErr = sql.ErrConnDone
	_ = repo.ProbeDatabaseHealth(ctx)
	if snap := tracker.Snapshot(); snap.OK || snap.Components[0].State != health.StateError ||
		snap.Components[0].ReasonCode != health.ReasonDatabaseClosed || snap.Components[0].Remedy != health.RemedyRestartMayFix {
		t.Fatalf("after definitive close = %+v, want immediate error database_closed restart_may_fix", snap)
	}
}

func TestQueuePressureReportsAttendedUnattendedAgeAndInFlight(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	now := time.Now().UTC()

	empty, err := repo.QueuePressure(ctx, now)
	if err != nil {
		t.Fatalf("empty QueuePressure: %v", err)
	}
	if empty.QueuedTotal != 0 || empty.InFlightRuns != 0 || empty.OldestQueuedAgeMs != nil {
		t.Fatalf("empty pressure = %+v, want all zeroes and nil oldest age", empty)
	}

	// Enqueue one attended run, one unattended automation run, one running run,
	// and one waiting_approval run so every QueuePressure counter is exercised.
	sess1, err := repo.CreateSession(ctx, "Attended")
	if err != nil {
		t.Fatal(err)
	}
	att, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess1.SessionID, Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Backdate attended queued_since_ns by 5 seconds and mark unroutable.
	fiveSecAgo := now.Add(-5 * time.Second).UnixNano()
	if _, err := repo.db.ExecContext(ctx,
		`UPDATE agent_runs SET queued_since_ns = ?, queue_unroutable_since_ns = ? WHERE id = ?`,
		fiveSecAgo, fiveSecAgo, att.RunID); err != nil {
		t.Fatal(err)
	}

	// Real unattended queued run via automation fire.
	auto, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:     "Nightly Digest",
		Prompt:   "Summarize status",
		Schedule: Schedule{Kind: ScheduleInterval, Interval: time.Hour},
		Enabled:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE automations SET next_due_at = ? WHERE id = ?`, FormatTimestamp(now.Add(-time.Minute)), auto.AutomationID); err != nil {
		t.Fatal(err)
	}
	fire, found, err := repo.ClaimDueAutomation(ctx, now, AutomationRunDefaults{
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil || !found || fire.RunID == "" {
		t.Fatalf("ClaimDueAutomation = %+v, found=%v, err=%v", fire, found, err)
	}

	sess2, err := repo.CreateSession(ctx, "Running")
	if err != nil {
		t.Fatal(err)
	}
	run2, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess2.SessionID, Content: "active", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE jobs SET status = 'in_progress' WHERE run_id = ?`, run2.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE agent_runs SET status = 'running', execution_active = 1, queued_since_ns = NULL WHERE id = ?`, run2.RunID); err != nil {
		t.Fatal(err)
	}

	sess3, err := repo.CreateSession(ctx, "Waiting Approval")
	if err != nil {
		t.Fatal(err)
	}
	run3, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess3.SessionID, Content: "needs approval", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE jobs SET status = 'in_progress' WHERE run_id = ?`, run3.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE agent_runs SET status = 'waiting_approval', execution_active = 1, queued_since_ns = NULL WHERE id = ?`, run3.RunID); err != nil {
		t.Fatal(err)
	}

	pressure, err := repo.QueuePressure(ctx, now)
	if err != nil {
		t.Fatalf("QueuePressure: %v", err)
	}
	if pressure.QueuedTotal != 2 || pressure.QueuedAttended != 1 || pressure.QueuedUnattended != 1 {
		t.Fatalf("queued counts = %+v, want total=2 attended=1 unattended=1", pressure)
	}
	if pressure.UnroutableQueued != 1 || pressure.InFlightRuns != 2 || pressure.WaitingApprovalRuns != 1 {
		t.Fatalf("unroutable/in-flight/waiting = %+v, want 1/2/1", pressure)
	}
	if pressure.OldestQueuedAgeMs == nil || *pressure.OldestQueuedAgeMs < 4900 || *pressure.OldestQueuedAgeMs > 5100 {
		t.Fatalf("oldest_queued_age_ms = %v, want ~5000", pressure.OldestQueuedAgeMs)
	}
}

func TestCompleteRunPersistsCacheTokensAndProviderTimingIntoTelemetry(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	sess, err := repo.CreateSession(ctx, "Timing")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "measure", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, enqueued.RunID); err != nil {
		t.Fatal(err)
	}
	// Seed a known queue_waited_ns so average_queue_wait_ms is deterministic.
	if _, err := repo.db.ExecContext(ctx, `UPDATE agent_runs SET queue_waited_ns = ? WHERE id = ?`, int64(250*time.Millisecond), enqueued.RunID); err != nil {
		t.Fatal(err)
	}

	in, out, cacheRead, cacheWrite := int64(500), int64(80), int64(320), int64(64)
	provDur, ttft := int64(900), int64(140)
	turns := int32(2)
	run, err := repo.GetRun(ctx, enqueued.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID:                enqueued.RunID,
		AssistantMessageID:   enqueued.AssistantMessageID,
		Content:              "measured reply",
		ExpectedStateVersion: run.StateVersion,
		Usage: &RunTokenUsage{
			InputTokens:         &in,
			OutputTokens:        &out,
			CacheReadTokens:     &cacheRead,
			CacheCreationTokens: &cacheWrite,
		},
		Timing: &RunProviderTiming{
			ProviderDurationMs: &provDur,
			FirstTokenMs:       &ttft,
			ModelTurns:         &turns,
		},
	}); err != nil {
		t.Fatalf("CompleteRunCanonical: %v", err)
	}

	summary, err := repo.TelemetrySummary(ctx, time.Now().UTC().Add(time.Minute), 7)
	if err != nil {
		t.Fatalf("TelemetrySummary: %v", err)
	}
	if summary.Tokens.CacheReadTokens == nil || *summary.Tokens.CacheReadTokens != 320 {
		t.Fatalf("cache_read_tokens = %v, want 320", summary.Tokens.CacheReadTokens)
	}
	if summary.Tokens.CacheCreationTokens == nil || *summary.Tokens.CacheCreationTokens != 64 {
		t.Fatalf("cache_creation_tokens = %v, want 64", summary.Tokens.CacheCreationTokens)
	}
	if summary.Runs.AverageProviderDurationMs == nil || *summary.Runs.AverageProviderDurationMs != 900 {
		t.Fatalf("avg provider duration = %v, want 900", summary.Runs.AverageProviderDurationMs)
	}
	if summary.Runs.AverageFirstTokenMs == nil || *summary.Runs.AverageFirstTokenMs != 140 {
		t.Fatalf("avg first token = %v, want 140", summary.Runs.AverageFirstTokenMs)
	}
	if summary.Runs.AverageQueueWaitMs == nil || *summary.Runs.AverageQueueWaitMs != 250 {
		t.Fatalf("avg queue wait = %v, want 250", summary.Runs.AverageQueueWaitMs)
	}
	if len(summary.Models) != 1 || summary.Models[0].CacheReadTokens == nil || *summary.Models[0].CacheReadTokens != 320 ||
		summary.Models[0].AverageProviderDurationMs == nil || *summary.Models[0].AverageProviderDurationMs != 900 ||
		summary.Models[0].AverageFirstTokenMs == nil || *summary.Models[0].AverageFirstTokenMs != 140 {
		t.Fatalf("model usage = %+v, want cache & timing populated", summary.Models)
	}
}
