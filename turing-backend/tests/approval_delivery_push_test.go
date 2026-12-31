package tests

import (
	"context"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestEndToEndLostApprovalNotificationRecoversAndExecutesOnce exercises the
// full gRPC stack (real App + real testkit worker + fake MCP server) for
// TUR-024 + TUR-012:
//  1. Post-commit notification from ApproveApproval is dropped on purpose.
//  2. The durable approval_deliveries row survives as 'pending'.
//  3. RuntimeService.DeliverPendingApprovalDecisions recovers and pushes the
//     decision directly to the waiting worker stream without 1-second polling.
//  4. Duplicate post-delivery notifications preserve single consumption and
//     never execute files.create twice.
func TestEndToEndLostApprovalNotificationRecoversAndExecutesOnce(t *testing.T) {
	harness := newGRPCHarness(t, withFilesCreateTool())
	defer harness.close()

	wasDropped := harness.app.DropNextApprovalNotification()

	sessionID := harness.createSession(t, "e2e lost approval recovery")
	ctx, cancel := context.WithTimeout(harness.clientContext(), 15*time.Second)
	defer cancel()

	stream, err := harness.chat.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId:     sessionID,
		Content:       "/tool files.create",
		ContentType:   "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:         "fake-model",
	})
	if err != nil {
		t.Fatal(err)
	}

	var (
		approvalID string
		runID      string
		gotEvents  []*turingv1.ChatStreamEvent
	)
	for {
		event, err := stream.Recv()
		if err != nil {
			t.Fatalf("stream.Recv: %v", err)
		}
		gotEvents = append(gotEvents, event)
		if persisted := event.GetPersistedEvent(); persisted != nil && persisted.Type == turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED {
			approvalID = stringField(persisted.Payload, "approvalId")
			runID = persisted.GetRunId()
			if approvalID == "" || runID == "" {
				t.Fatalf("missing approvalId/runId on approval.requested: %+v", persisted)
			}
			// ApproveApproval commits the decision + durable delivery row,
			// while our dropper swallows the post-commit notification.
			if _, err := harness.approvals.ApproveApproval(harness.clientContext(), &turingv1.ApproveApprovalRequest{
				ApprovalId: approvalID,
			}); err != nil {
				t.Fatalf("ApproveApproval: %v", err)
			}
			if !wasDropped() {
				t.Fatal("expected initial post-commit notification to be dropped")
			}
			deliveryStatus, token, err := harness.app.GetApprovalDeliveryStatus(context.Background(), approvalID)
			if err != nil {
				t.Fatalf("GetApprovalDeliveryStatus: %v", err)
			}
			if deliveryStatus != "pending" {
				t.Fatalf("delivery status after dropped notification = %q, want pending", deliveryStatus)
			}
			// Recover from the durable ledger and push directly to the waiting worker.
			if err := harness.app.DeliverPendingApprovalDecisions(context.Background()); err != nil {
				t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
			}
			// Send an extra duplicate notification too — must preserve single consumption.
			_ = harness.app.NotifyApprovalUpdated(context.Background(), runID, approvalID, "approved", token)
		}
		if event.GetRunCompleted() != nil {
			break
		}
	}

	assertPersistedTypes(t, gotEvents,
		turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_APPROVED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_CONSUMED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_COMPLETED,
	)

	// Verify files.create ran ONCE and approval cannot be consumed a second time.
	var toolCalls int
	for _, req := range harness.filesMCP.recordedRequests() {
		if req.method == "tools/call" {
			toolCalls++
		}
	}
	if toolCalls != 1 {
		t.Fatalf("files.create tools/call count = %d, want exactly 1", toolCalls)
	}
	if _, err := harness.runtimeApprovals.ConsumeApproval(harness.internalContext(), &turingv1.ConsumeApprovalRequest{
		ApprovalId: approvalID,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("second ConsumeApproval err = %v, want FailedPrecondition", err)
	}

	// Ledger row must be durably marked 'delivered'.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		deliveryStatus, _, err := harness.app.GetApprovalDeliveryStatus(context.Background(), approvalID)
		if err == nil && deliveryStatus == "delivered" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	deliveryStatus, _, _ := harness.app.GetApprovalDeliveryStatus(context.Background(), approvalID)
	t.Fatalf("final delivery status = %q, want delivered", deliveryStatus)
}
