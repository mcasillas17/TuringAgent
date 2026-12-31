package sessions

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	runtimesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/structpb"
)

func mustAppendEvent(t *testing.T, repo *repository.Repository, sessionID, runID, eventType string, payload map[string]any) repository.Event {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", eventType, err)
	}
	ev, err := repo.AppendEvent(context.Background(), repository.AppendEventInput{
		SessionID:   sessionID,
		RunID:       runID,
		TraceID:     "trace_evt001",
		Type:        eventType,
		PayloadJSON: string(raw),
	})
	if err != nil {
		t.Fatalf("AppendEvent(%s): %v", eventType, err)
	}
	return ev
}

func TestListMessagesProjectsInterleavedMultiToolApprovalAndNoticeTimeline(t *testing.T) {
	h := newSessionHarness(t)
	client := turingv1.NewSessionServiceClient(h.conn)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "Multi-tool turn")
	if err != nil {
		t.Fatal(err)
	}
	turn, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "Check time and update note.txt",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, turn.RunID); err != nil {
		t.Fatal(err)
	}

	evDelta1 := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
		"messageId": turn.AssistantMessageID, "delta": "Checking ",
	})
	evDelta2 := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
		"messageId": turn.AssistantMessageID, "delta": "the time.",
	})
	evTool1Start := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.started", map[string]any{
		"toolCallId": "call_1", "toolName": "system.time", "serverName": "system",
	})
	evTool1Done := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.completed", map[string]any{
		"toolCallId": "call_1", "toolName": "system.time", "serverName": "system",
	})
	evDelta3 := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
		"messageId": turn.AssistantMessageID, "delta": "Updating note.txt.",
	})
	evTool2Start := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.started", map[string]any{
		"toolCallId": "call_2", "toolName": "files.update", "serverName": "files",
	})
	evApprReq := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "approval.requested", map[string]any{
		"approvalId": "appr_1", "toolCallId": "call_2", "toolName": "files.update",
		"argsSummary": "sensitive summary must not leak",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "approval.approved", map[string]any{
		"approvalId": "appr_1", "toolCallId": "call_2", "toolName": "files.update",
	})
	evApprConsumed := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "approval.consumed", map[string]any{
		"approvalId": "appr_1", "toolCallId": "call_2", "toolName": "files.update",
	})
	evTool2Done := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.completed", map[string]any{
		"toolCallId": "call_2", "toolName": "files.update", "serverName": "files",
	})
	evNotice := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "agent.run.step", map[string]any{
		"note": "Model reached output budget.", "reason": "model_output_limit",
	})
	evDelta4 := mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
		"messageId": turn.AssistantMessageID, "delta": "All done.",
	})

	runningState, err := h.repo.GetRunState(ctx, turn.RunID)
	if err != nil {
		t.Fatal(err)
	}
	completed, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                turn.RunID,
		AssistantMessageID:   turn.AssistantMessageID,
		Content:              "Checking the time.Updating note.txt.All done.",
		ExpectedStateVersion: runningState.StateVersion,
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: session.SessionID, Limit: 50})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(resp.Messages) != 2 {
		t.Fatalf("len(Messages) = %d, want 2", len(resp.Messages))
	}
	if resp.LatestEventSequence < completed.Events[len(completed.Events)-1].Sequence {
		t.Fatalf("LatestEventSequence = %d, want >= %d", resp.LatestEventSequence, completed.Events[len(completed.Events)-1].Sequence)
	}
	userMsg, asstMsg := resp.Messages[0], resp.Messages[1]
	if userMsg.EventSequence != turn.QueuedEvent.Sequence || asstMsg.EventSequence != turn.QueuedEvent.Sequence {
		t.Fatalf("message event sequences = (%d, %d), want %d", userMsg.EventSequence, asstMsg.EventSequence, turn.QueuedEvent.Sequence)
	}
	if len(userMsg.TranscriptItems) != 0 {
		t.Fatalf("user message should not carry transcript items: %+v", userMsg.TranscriptItems)
	}
	items := asstMsg.TranscriptItems
	if len(items) != 7 {
		t.Fatalf("len(TranscriptItems) = %d, want 7: %+v", len(items), items)
	}

	// 0: coalesced pre-tool text
	if items[0].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT ||
		items[0].Text != "Checking the time." ||
		items[0].EventSequence != evDelta1.Sequence ||
		items[0].LastEventSequence != evDelta2.Sequence {
		t.Fatalf("item[0] = %+v", items[0])
	}
	// 1: tool 1 completed in place
	if items[1].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TOOL_CALL ||
		items[1].ToolCallId != "call_1" || items[1].ToolName != "system.time" || items[1].ServerName != "system" ||
		items[1].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED ||
		items[1].EventSequence != evTool1Start.Sequence || items[1].LastEventSequence != evTool1Done.Sequence {
		t.Fatalf("item[1] = %+v", items[1])
	}
	// 2: mid-turn text
	if items[2].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT ||
		items[2].Text != "Updating note.txt." || items[2].EventSequence != evDelta3.Sequence {
		t.Fatalf("item[2] = %+v", items[2])
	}
	// 3: tool 2 completed in place
	if items[3].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TOOL_CALL ||
		items[3].ToolCallId != "call_2" || items[3].ToolName != "files.update" ||
		items[3].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED ||
		items[3].EventSequence != evTool2Start.Sequence || items[3].LastEventSequence != evTool2Done.Sequence {
		t.Fatalf("item[3] = %+v", items[3])
	}
	// 4: approval resolved to consumed in place
	if items[4].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_APPROVAL ||
		items[4].ApprovalId != "appr_1" || items[4].ApprovalToolName != "files.update" ||
		items[4].ApprovalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_CONSUMED ||
		items[4].EventSequence != evApprReq.Sequence || items[4].LastEventSequence != evApprConsumed.Sequence {
		t.Fatalf("item[4] = %+v", items[4])
	}
	// 5: governed run notice
	if items[5].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_RUN_NOTICE ||
		items[5].NoticeNote != "Model reached output budget." || items[5].EventSequence != evNotice.Sequence {
		t.Fatalf("item[5] = %+v", items[5])
	}
	// 6: post-notice text
	if items[6].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT ||
		items[6].Text != "All done." || items[6].EventSequence != evDelta4.Sequence {
		t.Fatalf("item[6] = %+v", items[6])
	}
}

func TestListMessagesReopensMidStreamCrashApprovalPauseAndCancelWithPartialText(t *testing.T) {
	h := newSessionHarness(t)
	client := turingv1.NewSessionServiceClient(h.conn)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "Crash and pause fixtures")
	if err != nil {
		t.Fatal(err)
	}

	// Turn 1: mid-stream crash after partial text + completed tool + failed tool + localized notice.
	turn1, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "Scan and crash",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, turn1.RunID); err != nil {
		t.Fatal(err)
	}
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "message.delta", map[string]any{
		"messageId": turn1.AssistantMessageID, "delta": "Scanning...",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "tool.call.started", map[string]any{
		"toolCallId": "call_ok", "toolName": "files.list", "serverName": "files",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "tool.call.completed", map[string]any{
		"toolCallId": "call_ok", "toolName": "files.list", "serverName": "files",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "message.delta", map[string]any{
		"messageId": turn1.AssistantMessageID, "delta": "Found files, reading...",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "tool.call.started", map[string]any{
		"toolCallId": "call_crash", "toolName": "files.read", "serverName": "files",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "agent.run.step", map[string]any{
		"category": "recovery_exhausted", "attempt": 3, "maxAttempts": 3, "stateVersion": 2,
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn1.RunID, "tool.call.failed", map[string]any{
		"toolCallId": "call_crash", "toolName": "files.read", "serverName": "files", "category": "tool_failure",
	})
	st1, err := h.repo.GetRunState(ctx, turn1.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.FailRunCanonical(ctx, repository.FailRunInput{
		RunID: turn1.RunID, AssistantMessageID: turn1.AssistantMessageID,
		ExpectedStateVersion: st1.StateVersion,
		Failure:              runoutcome.NormalizeFailure(runoutcome.OriginRecovery, "worker_unavailable", runoutcome.RetryClassNever),
	}); err != nil {
		t.Fatal(err)
	}

	// Turn 2: cancelled mid-stream after partial text (messages.content stays empty).
	turn2, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "Write essay then stop",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, turn2.RunID); err != nil {
		t.Fatal(err)
	}
	mustAppendEvent(t, h.repo, session.SessionID, turn2.RunID, "message.delta", map[string]any{
		"messageId": turn2.AssistantMessageID, "delta": "Once upon a time...",
	})
	st2, err := h.repo.GetRunState(ctx, turn2.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CancelRunCanonical(ctx, repository.CancelRunInput{
		RunID: turn2.RunID, AssistantMessageID: turn2.AssistantMessageID,
		ExpectedStateVersion: st2.StateVersion,
		Cancellation:         runoutcome.AbandonedCancellation(),
	}); err != nil {
		t.Fatal(err)
	}

	// Turn 3: paused mid-run waiting for approval.
	turn3, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "Delete temp file",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, turn3.RunID); err != nil {
		t.Fatal(err)
	}
	mustAppendEvent(t, h.repo, session.SessionID, turn3.RunID, "message.delta", map[string]any{
		"messageId": turn3.AssistantMessageID, "delta": "Need approval first.",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn3.RunID, "tool.call.started", map[string]any{
		"toolCallId": "call_wait", "toolName": "files.delete", "serverName": "files",
	})
	mustAppendEvent(t, h.repo, session.SessionID, turn3.RunID, "approval.requested", map[string]any{
		"approvalId": "appr_wait", "toolCallId": "call_wait", "toolName": "files.delete",
	})

	resp, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: session.SessionID, Limit: 50})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(resp.Messages) != 6 {
		t.Fatalf("len(Messages) = %d, want 6", len(resp.Messages))
	}

	// Turn 1 assertions: partial text + completed tool + partial text + failed tool + localized notice.
	t1Items := resp.Messages[1].TranscriptItems
	if resp.Messages[1].Content != "" {
		t.Fatalf("failed turn should keep canonical Message.content empty, got %q", resp.Messages[1].Content)
	}
	if resp.Messages[1].GetRunState().GetLifecycle() != turingv1.RunLifecycle_RUN_LIFECYCLE_FAILED {
		t.Fatalf("turn 1 RunState = %+v, want FAILED", resp.Messages[1].GetRunState())
	}
	if len(t1Items) != 5 {
		t.Fatalf("turn 1 len(TranscriptItems) = %d, want 5: %+v", len(t1Items), t1Items)
	}
	if t1Items[0].Text != "Scanning..." ||
		t1Items[1].ToolCallId != "call_ok" || t1Items[1].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED ||
		t1Items[2].Text != "Found files, reading..." ||
		t1Items[3].ToolCallId != "call_crash" || t1Items[3].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_FAILED || t1Items[3].ToolCategory != "tool_failure" ||
		t1Items[4].NoticeCategory != "recovery_exhausted" || t1Items[4].NoticeAttempt != 3 || t1Items[4].NoticeMaxAttempts != 3 {
		t.Fatalf("turn 1 items = %+v", t1Items)
	}

	// Turn 2 assertions: cancelled run retains its partial text segment without altering canonical content.
	t2Items := resp.Messages[3].TranscriptItems
	if resp.Messages[3].Content != "" || resp.Messages[3].GetRunState().GetLifecycle() != turingv1.RunLifecycle_RUN_LIFECYCLE_CANCELLED {
		t.Fatalf("turn 2 content=%q state=%+v", resp.Messages[3].Content, resp.Messages[3].GetRunState())
	}
	if len(t2Items) != 1 || t2Items[0].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT || t2Items[0].Text != "Once upon a time..." {
		t.Fatalf("turn 2 items = %+v", t2Items)
	}

	// Turn 3 assertions: pending approval + running tool + pre-tool partial text.
	t3Items := resp.Messages[5].TranscriptItems
	if len(t3Items) != 3 ||
		t3Items[0].Text != "Need approval first." ||
		t3Items[1].ToolCallId != "call_wait" || t3Items[1].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_RUNNING ||
		t3Items[2].ApprovalId != "appr_wait" || t3Items[2].ApprovalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_PENDING {
		t.Fatalf("turn 3 items = %+v", t3Items)
	}
}

func TestListMessagesPaginationPreservesOlderPageTranscriptInterleaving(t *testing.T) {
	h := newSessionHarness(t)
	client := turingv1.NewSessionServiceClient(h.conn)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "Paged interleaving")
	if err != nil {
		t.Fatal(err)
	}
	var turns []repository.EnqueueUserMessageResult
	for i, tool := range []string{"system.time", "files.list", "files.read"} {
		turn, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
			SessionID: session.SessionID, Content: "q" + string(rune('1'+i)),
			AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.repo.MarkRunRunning(ctx, turn.RunID); err != nil {
			t.Fatal(err)
		}
		mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
			"messageId": turn.AssistantMessageID, "delta": "before " + tool,
		})
		mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.started", map[string]any{
			"toolCallId": "call_" + tool, "toolName": tool, "serverName": "srv",
		})
		mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "tool.call.completed", map[string]any{
			"toolCallId": "call_" + tool, "toolName": tool, "serverName": "srv",
		})
		mustAppendEvent(t, h.repo, session.SessionID, turn.RunID, "message.delta", map[string]any{
			"messageId": turn.AssistantMessageID, "delta": "after " + tool,
		})
		st, err := h.repo.GetRunState(ctx, turn.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
			RunID: turn.RunID, AssistantMessageID: turn.AssistantMessageID,
			Content: "before " + tool + "after " + tool, ExpectedStateVersion: st.StateVersion,
		}); err != nil {
			t.Fatal(err)
		}
		turns = append(turns, turn)
	}

	page1, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: session.SessionID, Limit: 2})
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	if len(page1.Messages) != 2 || len(page1.Messages[1].TranscriptItems) != 3 || page1.Messages[1].TranscriptItems[1].ToolName != "files.read" {
		t.Fatalf("page1 = %+v", page1.Messages)
	}

	page2, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{
		SessionId: session.SessionID, Limit: 2, BeforeMessageId: page1.Messages[0].MessageId,
	})
	if err != nil {
		t.Fatalf("page2: %v", err)
	}
	if len(page2.Messages) != 2 || len(page2.Messages[1].TranscriptItems) != 3 || page2.Messages[1].TranscriptItems[1].ToolName != "files.list" {
		t.Fatalf("page2 = %+v", page2.Messages)
	}

	page3, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{
		SessionId: session.SessionID, Limit: 2, BeforeMessageId: page2.Messages[0].MessageId,
	})
	if err != nil {
		t.Fatalf("page3: %v", err)
	}
	if len(page3.Messages) != 2 || page3.Messages[0].MessageId != turns[0].UserMessageID ||
		len(page3.Messages[1].TranscriptItems) != 3 || page3.Messages[1].TranscriptItems[1].ToolName != "system.time" {
		t.Fatalf("page3 = %+v", page3.Messages)
	}
}

func TestListMessagesTranscriptProjectionEnforcesTUR023AllowlistAndOmitsPlainDuplicates(t *testing.T) {
	h := newSessionHarness(t)
	client := turingv1.NewSessionServiceClient(h.conn)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "Sanitization")
	if err != nil {
		t.Fatal(err)
	}

	// Plain completed turn: single delta matching Message.content -> TranscriptItems omitted.
	plain, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "plain",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, plain.RunID); err != nil {
		t.Fatal(err)
	}
	mustAppendEvent(t, h.repo, session.SessionID, plain.RunID, "message.delta", map[string]any{
		"messageId": plain.AssistantMessageID, "delta": "Simple answer.",
	})
	plainState, err := h.repo.GetRunState(ctx, plain.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: plain.RunID, AssistantMessageID: plain.AssistantMessageID,
		Content: "Simple answer.", ExpectedStateVersion: plainState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}

	// Hostile legacy events: uppercase type, raw error prose, secret fields, system/error rows.
	hostile, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "hostile",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, hostile.RunID); err != nil {
		t.Fatal(err)
	}
	mustAppendEvent(t, h.repo, session.SessionID, hostile.RunID, "TOOL_CALL_FAILED", map[string]any{
		"toolCallId": "call_secret",
		"toolName":   "files.read",
		"serverName": "files",
		"error":      "/Users/private/.ssh/id_rsa",
		"message":    "secret leaked prose",
		"category":   "forged_category",
	})
	mustAppendEvent(t, h.repo, session.SessionID, hostile.RunID, "agent.run.step", map[string]any{
		"category":    "recovery_retry",
		"attempt":     2,
		"maxAttempts": 3,
		"note":        "raw provider stacktrace must not survive",
	})
	mustAppendEvent(t, h.repo, session.SessionID, hostile.RunID, "system", map[string]any{
		"secret": "sk-secret-token",
	})
	mustAppendEvent(t, h.repo, session.SessionID, hostile.RunID, "error", map[string]any{
		"message": "raw internal error",
	})

	resp, err := client.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: session.SessionID, Limit: 50})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(resp.Messages[1].TranscriptItems) != 0 {
		t.Fatalf("plain completed turn duplicated content in TranscriptItems: %+v", resp.Messages[1].TranscriptItems)
	}
	items := resp.Messages[3].TranscriptItems
	if len(items) != 2 {
		t.Fatalf("hostile turn items = %d, want 2 (tool + notice): %+v", len(items), items)
	}
	if items[0].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_FAILED || items[0].ToolCategory != "tool_failure" {
		t.Fatalf("legacy uppercase TOOL_CALL_FAILED projection = %+v, want tool_failure", items[0])
	}
	if items[1].NoticeCategory != "recovery_retry" || items[1].NoticeNote != "" || items[1].NoticeAttempt != 2 || items[1].NoticeMaxAttempts != 3 {
		t.Fatalf("failure-adjacent notice leaked raw note: %+v", items[1])
	}
}

func TestListMessagesFlushesBufferedTUR011DeltasForMidStreamReopen(t *testing.T) {
	database := openSessionTestDB(t)
	repo := repository.New(database)
	bus := eventsvc.NewBus(32)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Long flush interval (5s) so deltas stay buffered in memory unless
	// SessionService.ListMessages triggers FlushSessionDeltas.
	rt := runtimesvc.NewWithConfig(repo, bus, runtimesvc.DispatchConfig{
		MaxConcurrentRuns: 1,
		DeltaBatch: runtimesvc.DeltaBatchConfig{
			FlushInterval: 5 * time.Second,
			MaxBytes:      64 * 1024,
		},
	})
	t.Cleanup(func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer closeCancel()
		rt.CloseDeltaBatcher(closeCtx)
	})
	svc := New(repo, config.Config{CursorHMACKey: [32]byte{1}}, rt, bus)

	lis := bufconn.Listen(1024 * 1024)
	grpcServer := grpc.NewServer()
	turingv1.RegisterRuntimeServiceServer(grpcServer, rt)
	turingv1.RegisterSessionServiceServer(grpcServer, svc)
	go func() { _ = grpcServer.Serve(lis) }()
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial bufconn: %v", err)
	}
	conn.Connect()
	t.Cleanup(func() {
		grpcServer.Stop()
		_ = conn.Close()
	})

	rtClient := turingv1.NewRuntimeServiceClient(conn)
	sessClient := turingv1.NewSessionServiceClient(conn)

	stream, err := rtClient.ConnectWorker(ctx)
	if err != nil {
		t.Fatalf("ConnectWorker: %v", err)
	}
	defer func() { _ = stream.CloseSend() }()
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:       "worker-evt001",
				RegistrationId: "reg-evt001",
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
		t.Fatalf("send WorkerReady: %v", err)
	}
	accepted, err := stream.Recv()
	if err != nil || accepted.GetWorkerAccepted() == nil {
		t.Fatalf("expected WorkerAccepted, got %v, %v", accepted, err)
	}

	session, err := repo.CreateSession(ctx, "Mid-stream reopen")
	if err != nil {
		t.Fatal(err)
	}
	turn, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "stream",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.DispatchPending(ctx); err != nil {
		t.Fatalf("DispatchPending: %v", err)
	}
	var assigned *turingv1.AgentJob
	for {
		cmd, recvErr := stream.Recv()
		if recvErr != nil {
			t.Fatalf("waiting for RunAssigned: %v", recvErr)
		}
		if cmd.GetRunAssigned() != nil {
			assigned = cmd.GetRunAssigned()
			break
		}
	}

	payload, err := structpb.NewStruct(map[string]any{
		"messageId": assigned.GetAssistantMessageId(),
		"delta":     "Buffered mid-stream partial output",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_Event{
			Event: &turingv1.TuringEvent{
				SessionId: session.SessionID,
				RunId:     assigned.GetRunId(),
				Type:      turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
				Payload:   payload,
			},
		},
	}); err != nil {
		t.Fatalf("send delta: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for rt.BufferedDeltaBytes(turn.RunID) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if rt.BufferedDeltaBytes(turn.RunID) == 0 {
		t.Fatal("expected delta to remain buffered inside 5s coalescing window")
	}

	resp, err := sessClient.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: session.SessionID, Limit: 50})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if rt.BufferedDeltaBytes(turn.RunID) != 0 {
		t.Fatalf("BufferedDeltaBytes = %d after ListMessages, want 0", rt.BufferedDeltaBytes(turn.RunID))
	}
	items := resp.Messages[1].TranscriptItems
	if len(items) != 1 || items[0].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT ||
		items[0].Text != "Buffered mid-stream partial output" {
		t.Fatalf("TranscriptItems after mid-stream reopen = %+v", items)
	}
	if resp.LatestEventSequence < items[0].LastEventSequence {
		t.Fatalf("LatestEventSequence = %d, want >= %d", resp.LatestEventSequence, items[0].LastEventSequence)
	}
}

type failingDeltaFlusher struct {
	*sessionCapabilitySource
	err   error
	calls int
}

func (f *failingDeltaFlusher) FlushSessionDeltas(_ context.Context, _ string) error {
	f.calls++
	return f.err
}

func TestProjectRunTranscriptCoversSuffixRecoveryDeniedExpiredAndOutOfOrderEvents(t *testing.T) {
	runState := &repository.RunState{RunID: "run_edge", Lifecycle: "completed"}

	// Branch 1: openTextIdx >= 0 (unstreamed suffix appended to open text segment).
	openMsg := repository.Message{
		MessageID: "msg_open", SessionID: "sess_1", RunID: "run_edge",
		Role: "assistant", Content: "Streamed part. Unstreamed suffix.",
		EventSequence: 2, CreatedAt: "2026-10-01T00:00:00.000000000Z", RunState: runState,
	}
	openItems := projectRunTranscript("sess_1", openMsg, []repository.Event{
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 3, Type: "tool.call.started",
			PayloadJSON: `{"toolCallId":"c1","toolName":"system.time"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 4, Type: "tool.call.completed",
			PayloadJSON: `{"toolCallId":"c1","toolName":"system.time"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 5, Type: "message.delta",
			PayloadJSON: `{"messageId":"msg_other","delta":"MUST BE IGNORED"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 6, Type: "message.delta",
			PayloadJSON: `{"messageId":"msg_open","delta":"Streamed part."}`,
		},
	})
	if len(openItems) != 2 || openItems[1].Text != "Streamed part. Unstreamed suffix." {
		t.Fatalf("open suffix recovery items = %+v", openItems)
	}

	// Branch 2: openTextIdx < 0 (sealed by tool/approval; unstreamed suffix appended as new TEXT item),
	// plus denied tool, denied & expired approvals, and stale out-of-order started healing serverName.
	sealedMsg := repository.Message{
		MessageID: "msg_sealed", SessionID: "sess_1", RunID: "run_edge",
		Role: "assistant", Content: "Before.Final.",
		EventSequence: 2, CreatedAt: "2026-10-01T00:00:00.000000000Z", RunState: runState,
	}
	sealedItems := projectRunTranscript("sess_1", sealedMsg, []repository.Event{
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 3, Type: "message.delta",
			PayloadJSON: `{"messageId":"msg_sealed","delta":"Before."}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 4, Type: "tool.call.completed",
			PayloadJSON: `{"toolCallId":"c_ooo","toolName":"files.read"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 5, Type: "tool.call.started",
			PayloadJSON: `{"toolCallId":"c_ooo","toolName":"files.read","serverName":"files"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 6, Type: "tool.call.denied",
			PayloadJSON: `{"toolCallId":"c_deny","toolName":"files.delete","serverName":"files"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 7, Type: "approval.requested",
			PayloadJSON: `{"approvalId":"a_deny","toolCallId":"c_deny","toolName":"files.delete"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 8, Type: "approval.denied",
			PayloadJSON: `{"approvalId":"a_deny","toolCallId":"c_deny","toolName":"files.delete"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 9, Type: "approval.requested",
			PayloadJSON: `{"approvalId":"a_exp","toolCallId":"c_exp","toolName":"files.update"}`,
		},
		{
			SessionID: "sess_1", RunID: nullStr("run_edge"), Sequence: 10, Type: "approval.expired",
			PayloadJSON: `{"approvalId":"a_exp","toolCallId":"c_exp","toolName":"files.update"}`,
		},
	})
	if len(sealedItems) != 6 {
		t.Fatalf("sealed items count = %d, want 6: %+v", len(sealedItems), sealedItems)
	}
	if sealedItems[1].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED ||
		sealedItems[1].ServerName != "files" {
		t.Fatalf("out-of-order started regressed status or failed to heal serverName: %+v", sealedItems[1])
	}
	if sealedItems[2].ToolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_DENIED ||
		sealedItems[2].ToolCategory != "policy_denied" {
		t.Fatalf("denied tool item = %+v", sealedItems[2])
	}
	if sealedItems[3].ApprovalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_DENIED ||
		sealedItems[4].ApprovalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_EXPIRED {
		t.Fatalf("approval items = %+v, %+v", sealedItems[3], sealedItems[4])
	}
	if sealedItems[5].Kind != turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT || sealedItems[5].Text != "Final." {
		t.Fatalf("sealed trailing suffix item = %+v", sealedItems[5])
	}
}

func TestListMessagesFlushSessionIsolatesOtherSessionsAndDegradesOnFlushError(t *testing.T) {
	database := openSessionTestDB(t)
	repo := repository.New(database)
	bus := eventsvc.NewBus(32)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rt := runtimesvc.NewWithConfig(repo, bus, runtimesvc.DispatchConfig{
		MaxConcurrentRuns: 2,
		DeltaBatch: runtimesvc.DeltaBatchConfig{
			FlushInterval: 5 * time.Second,
			MaxBytes:      64 * 1024,
		},
	})
	t.Cleanup(func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer closeCancel()
		rt.CloseDeltaBatcher(closeCtx)
	})
	svc := New(repo, config.Config{CursorHMACKey: [32]byte{1}}, rt, bus)

	lis := bufconn.Listen(1024 * 1024)
	grpcServer := grpc.NewServer()
	turingv1.RegisterRuntimeServiceServer(grpcServer, rt)
	go func() { _ = grpcServer.Serve(lis) }()
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	conn.Connect()
	t.Cleanup(func() {
		grpcServer.Stop()
		_ = conn.Close()
	})

	stream, err := turingv1.NewRuntimeServiceClient(conn).ConnectWorker(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.CloseSend() }()
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:       "worker-iso",
				RegistrationId: "reg-iso",
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, Model: "llama3.2", MaxContextTokens: 8192,
					}},
					AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns: 2,
				},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if acc, err := stream.Recv(); err != nil || acc.GetWorkerAccepted() == nil {
		t.Fatalf("WorkerAccepted = %v, %v", acc, err)
	}

	sessA, err := repo.CreateSession(ctx, "A")
	if err != nil {
		t.Fatal(err)
	}
	sessB, err := repo.CreateSession(ctx, "B")
	if err != nil {
		t.Fatal(err)
	}
	turnA, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sessA.SessionID, Content: "A", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	turnB, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sessB.SessionID, Content: "B", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.DispatchPending(ctx); err != nil {
		t.Fatal(err)
	}
	assigned := map[string]*turingv1.AgentJob{}
	for len(assigned) < 2 {
		cmd, err := stream.Recv()
		if err != nil {
			t.Fatal(err)
		}
		if job := cmd.GetRunAssigned(); job != nil {
			assigned[job.GetRunId()] = job
		}
	}
	for _, job := range assigned {
		payload, _ := structpb.NewStruct(map[string]any{
			"messageId": job.GetAssistantMessageId(),
			"delta":     "buffered-" + job.GetSessionId(),
		})
		if err := stream.Send(&turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_Event{
				Event: &turingv1.TuringEvent{
					SessionId: job.GetSessionId(),
					RunId:     job.GetRunId(),
					Type:      turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
					Payload:   payload,
				},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for (rt.BufferedDeltaBytes(turnA.RunID) == 0 || rt.BufferedDeltaBytes(turnB.RunID) == 0) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	// Reading sessA flushes ONLY sessA and leaves sessB buffered.
	if _, err := svc.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sessA.SessionID, Limit: 10}); err != nil {
		t.Fatalf("ListMessages(sessA): %v", err)
	}
	if rt.BufferedDeltaBytes(turnA.RunID) != 0 {
		t.Fatalf("sessA buffered bytes = %d, want 0", rt.BufferedDeltaBytes(turnA.RunID))
	}
	if rt.BufferedDeltaBytes(turnB.RunID) == 0 {
		t.Fatal("ListMessages(sessA) unexpectedly flushed sessB's buffer")
	}

	// Even when FlushSessionDeltas returns an error, ListMessages still serves durable history.
	flusher := &failingDeltaFlusher{sessionCapabilitySource: &sessionCapabilitySource{}, err: context.DeadlineExceeded}
	degradedSvc := New(repo, config.Config{CursorHMACKey: [32]byte{1}}, flusher, bus)
	resp, err := degradedSvc.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sessA.SessionID, Limit: 10})
	if err != nil {
		t.Fatalf("ListMessages failed when flush errored: %v", err)
	}
	if flusher.calls != 1 || len(resp.Messages) != 2 {
		t.Fatalf("flusher.calls=%d len(Messages)=%d, want 1 and 2", flusher.calls, len(resp.Messages))
	}
}

func nullStr(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}
