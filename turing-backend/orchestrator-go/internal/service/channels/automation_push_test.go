package channels

import (
	"context"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

func TestF14AutomationResultPushRespectsOwnerPolicyQuietFenceAndSingleDestination(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	bus := events.NewBus(32)
	svc := New(repo, nil, bus, nil, nil, Options{LocalModel: "qwen2.5:7b"})

	dmSess, err := repo.CreateSession(ctx, "slack-owner")
	if err != nil {
		t.Fatal(err)
	}
	binding, err := repo.CreateChannelBinding(ctx, repository.NewChannelBinding{
		BindingID:            "chb_auto_test",
		Platform:             repository.ChannelPlatformSlack,
		DisplayName:          "Owner Slack DM",
		WorkspaceID:          "T1",
		OwnerUserID:          "U1",
		DMChannelID:          "D1",
		SessionID:            dmSess.SessionID,
		AppTokenCiphertext:   []byte("app"),
		BotTokenCiphertext:   []byte("bot"),
		AllowPointerFallback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	makeAutomationRun := func(name, policy, bindingID string, failed bool) (string, string) {
		t.Helper()
		auto, err := repo.CreateAutomation(ctx, repository.AutomationInput{
			Name:                   name,
			Prompt:                 "Daily report",
			Schedule:               repository.Schedule{Kind: repository.ScheduleInterval, Interval: time.Hour},
			Enabled:                true,
			ResultPushPolicy:       policy,
			ResultChannelBindingID: bindingID,
		})
		if err != nil {
			t.Fatal(err)
		}
		fire, found, err := repo.ClaimDueAutomation(ctx, time.Now().UTC().Add(2*time.Hour), repository.AutomationRunDefaults{
			AgentID:       "general_assistant",
			ModelProvider: "ollama",
			Model:         "qwen2.5:7b",
		})
		if err != nil || !found || fire.RunID == "" {
			t.Fatalf("ClaimDueAutomation(%s) = (%+v, %v, %v)", name, fire, found, err)
		}
		claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, time.Minute, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if failed {
			if _, err := repo.FailRunCanonical(ctx, repository.FailRunInput{
				RunID:                fire.RunID,
				AssistantMessageID:   claimed.AssistantMessageID,
				ExpectedStateVersion: claimed.ExpectedStateVersion,
				Failure:              runoutcome.NormalizeFailure(runoutcome.OriginProviderProtocol, "model_unavailable", runoutcome.RetryClassNever),
			}); err != nil {
				t.Fatal(err)
			}
			return fire.SessionID, fire.RunID
		}
		if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
			RunID:                fire.RunID,
			AssistantMessageID:   claimed.AssistantMessageID,
			Content:              "All checks passed.",
			ExpectedStateVersion: claimed.ExpectedStateVersion,
		}); err != nil {
			t.Fatal(err)
		}
		_ = auto
		return fire.SessionID, fire.RunID
	}

	// 1. Default policy (failures_only): quiet successful daily report sends NOTHING!
	sess1, run1 := makeAutomationRun("Daily quiet report", repository.AutomationResultPushFailuresOnly, binding.BindingID, false)
	svc.handleBusEvent(ctx, events.Event{Type: "agent.run.completed", SessionID: sess1, RunID: run1})
	dels, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil || len(dels) != 0 {
		t.Fatalf("failures_only completed run must push 0 deliveries, got %d (err=%v)", len(dels), err)
	}

	// 2. Default policy (failures_only): failed run DOES push failure notice!
	sess2, run2 := makeAutomationRun("Daily failing check", repository.AutomationResultPushFailuresOnly, binding.BindingID, true)
	svc.handleBusEvent(ctx, events.Event{Type: "agent.run.failed", SessionID: sess2, RunID: run2})
	dels, err = repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil || len(dels) != 1 || dels[0].Reason != repository.ChannelDeliveryReasonUsableResult || dels[0].RunID != run2 {
		t.Fatalf("failures_only failed run deliveries = %+v (err=%v), want 1 usable_result", dels, err)
	}

	// 3. Policy "never": even a failed run pushes NOTHING.
	sess3, run3 := makeAutomationRun("Silent check", repository.AutomationResultPushNever, binding.BindingID, true)
	svc.handleBusEvent(ctx, events.Event{Type: "agent.run.failed", SessionID: sess3, RunID: run3})
	dels, err = repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil || len(dels) != 1 {
		t.Fatalf("never policy must push 0 new deliveries, total got %d", len(dels))
	}

	// 4. Policy "always": completed run pushes usable_result.
	sess4, run4 := makeAutomationRun("Always push summary", repository.AutomationResultPushAlways, binding.BindingID, false)
	svc.handleBusEvent(ctx, events.Event{Type: "agent.run.completed", SessionID: sess4, RunID: run4})
	dels, err = repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil || len(dels) != 2 || dels[0].RunID != run4 {
		t.Fatalf("always policy completed run deliveries = %+v, want 2 total with run4", dels)
	}

	// 5. Quiet switch fences unattended automation result pushes even under "always".
	sess5, run5 := makeAutomationRun("Quiet fenced summary", repository.AutomationResultPushAlways, binding.BindingID, false)
	if _, _, err := repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
		t.Fatal(err)
	}
	svc.handleBusEvent(ctx, events.Event{Type: "agent.run.completed", SessionID: sess5, RunID: run5})
	dels, err = repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil || len(dels) != 2 {
		t.Fatalf("quiet-fenced automation push must enqueue 0 new deliveries, got %d total", len(dels))
	}

	// 6. Pushed automation deliveries are owned by the automation's OWN session
	// (not binding.SessionID), so deleting the automation's conversation
	// cascades its queued delivery away cleanly!
	var run4DeliverySession string
	for _, d := range dels {
		if d.RunID == run4 {
			run4DeliverySession = d.SessionID
		}
	}
	if run4DeliverySession != sess4 {
		t.Fatalf("automation delivery session_id = %q, want automation's own session %q (not binding session %q)",
			run4DeliverySession, sess4, binding.SessionID)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sess4); err != nil {
		t.Fatal(err)
	}
	delsAfterDelete, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range delsAfterDelete {
		if d.RunID == run4 {
			t.Fatalf("deleting automation session must cascade its pushed delivery: %+v", d)
		}
	}

	// 7. Restart reconciliation recovers terminal automation runs whose events
	// were missed while the watcher was stopped (and stays idempotent + quiet-fenced).
	if _, _, err := repo.SetUnattendedQuiet(ctx, false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DrainUnattendedQuiet(ctx); err != nil {
		t.Fatal(err)
	}
	sess6, run6 := makeAutomationRun("Missed restart failure", repository.AutomationResultPushFailuresOnly, binding.BindingID, true)
	_ = sess6
	if err := svc.ReconcileCompletedChannelRuns(ctx); err != nil {
		t.Fatalf("ReconcileCompletedChannelRuns: %v", err)
	}
	// Calling again is strictly idempotent (zero duplicate rows).
	if err := svc.ReconcileCompletedChannelRuns(ctx); err != nil {
		t.Fatalf("ReconcileCompletedChannelRuns second pass: %v", err)
	}
	delsReconciled, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	run6Count := 0
	for _, d := range delsReconciled {
		if d.RunID == run6 {
			run6Count++
		}
	}
	if run6Count != 1 {
		t.Fatalf("expected exactly 1 reconciled delivery for run6, got %d (%+v)", run6Count, delsReconciled)
	}
	// Quiet-suppressed run5 must NEVER be sent after quiet is lifted!
	for _, d := range delsReconciled {
		if d.RunID == run5 {
			t.Fatalf("quiet-suppressed run5 must never be re-enqueued after quiet lifts: %+v", d)
		}
	}

	// 8. Prune-then-reconcile: after 7-day channel_deliveries retention pruning
	// removes run6's sent ledger row, reconciliation MUST NOT re-send run6!
	if _, err := database.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = 'sent', platform_message_id = 'ts-run6', expires_at = '2020-01-01T00:00:00.000000000Z'
		WHERE run_id = ?
	`, run6); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.PruneExpiredChannelRecords(ctx, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReconcileCompletedChannelRuns(ctx); err != nil {
		t.Fatalf("ReconcileCompletedChannelRuns after prune: %v", err)
	}
	delsAfterPrune, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range delsAfterPrune {
		if d.RunID == run6 {
			t.Fatalf("7-day pruned run6 must never be re-sent by reconciliation: %+v", d)
		}
	}

	// 9. Adding a channel binding + 'always' to an automation with prior
	// historical runs MUST NOT flood old runs on reconciliation!
	histAuto, err := repo.CreateAutomation(ctx, repository.AutomationInput{
		Name:             "Historical automation",
		Prompt:           "Old work",
		Schedule:         repository.Schedule{Kind: repository.ScheduleInterval, Interval: time.Hour},
		Enabled:          true,
		ResultPushPolicy: repository.AutomationResultPushFailuresOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	histFire, found, err := repo.ClaimDueAutomation(ctx, time.Now().UTC().Add(2*time.Hour), repository.AutomationRunDefaults{
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil || !found {
		t.Fatalf("claim historical run: (%+v, %v, %v)", histFire, found, err)
	}
	histClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, time.Minute, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                histFire.RunID,
		AssistantMessageID:   histClaimed.AssistantMessageID,
		Content:              "Old historical output",
		ExpectedStateVersion: histClaimed.ExpectedStateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateAutomation(ctx, histAuto.AutomationID, repository.AutomationInput{
		Name:                   histAuto.Name,
		Prompt:                 histAuto.Prompt,
		Schedule:               histAuto.Schedule,
		ResultPushPolicy:       repository.AutomationResultPushAlways,
		ResultChannelBindingID: binding.BindingID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReconcileCompletedChannelRuns(ctx); err != nil {
		t.Fatal(err)
	}
	delsAfterBind, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range delsAfterBind {
		if d.RunID == histFire.RunID {
			t.Fatalf("enabling channel push must not retroactively flood historical run %s: %+v", histFire.RunID, d)
		}
	}
}
