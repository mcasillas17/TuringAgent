package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// TestMaintenanceLoopExpiresDueApprovalsAndSweepsDeliveryLedger verifies that
// app.New registers both ApprovalService.ExpireDueApprovals and
// RuntimeService.DeliverPendingApprovalDecisions on the shared maintenance loop.
func TestMaintenanceLoopExpiresDueApprovalsAndSweepsDeliveryLedger(t *testing.T) {
	ticks := make(chan time.Time, 4)
	origTicks := maintenanceTicks
	maintenanceTicks = func(time.Duration) (<-chan time.Time, func()) {
		return ticks, func() {}
	}
	t.Cleanup(func() { maintenanceTicks = origTicks })

	application, err := New(config.Config{
		ClientAPIKey:          "test-client-key",
		RuntimeToken:          "test-runtime-token",
		ApprovalConsumerToken: "test-consumer-token",
		ApprovalJWTSecret:     "test-approval-secret",
		EgressSigningSecret:   "test-egress-secret",
		DatabasePath:          filepath.Join(t.TempDir(), "turing.db"),
		SkillsRoot:            t.TempDir(),
		LocalModel:            "qwen2.5:7b",
		JobReaperIntervalMS:   0, // maintenance loop still runs when reaper is off
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	defer application.Stop()

	ctx := context.Background()
	session, err := application.Repository.CreateSession(ctx, "maintenance approval sweep")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := application.Repository.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "sweep me", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Repository.MarkRunRunning(ctx, enqueued.RunID); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano)
	approval, _, err := application.Repository.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
		"files.create", `{"path":"expired.txt"}`, "sha256:exp", past)
	if err != nil {
		t.Fatal(err)
	}

	// Trigger one maintenance tick: ExpireDueApprovals expires the approval
	// and writes an 'expired' delivery ledger row; DeliverPendingApprovalDecisions
	// sees no live waiter and marks it 'gone' (run has execution_active = 0).
	ticks <- time.Now()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		got, err := application.Repository.GetApproval(ctx, approval.ApprovalID)
		if err == nil && got.Status == "expired" {
			rec, delErr := application.Repository.GetApprovalDelivery(ctx, approval.ApprovalID)
			if delErr == nil && rec.DeliveryStatus == repository.ApprovalDeliveryGone {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	got, _ := application.Repository.GetApproval(ctx, approval.ApprovalID)
	rec, _ := application.Repository.GetApprovalDelivery(ctx, approval.ApprovalID)
	t.Fatalf("after maintenance tick: approval=%q delivery=%q, want expired/gone", got.Status, rec.DeliveryStatus)
}
