package repository

import (
	"context"
	"strings"
	"testing"
)

func TestEnqueueUserMessagePersistsDurableEventSequenceAnchor(t *testing.T) {
	database := openTestDB(t)
	repo := New(database)
	ctx := context.Background()

	session, err := repo.CreateSession(ctx, "Interleaved")
	if err != nil {
		t.Fatal(err)
	}
	first, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "turn 1", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "turn 2", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	messages, err := repo.ListMessages(ctx, session.SessionID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 4 {
		t.Fatalf("len(messages) = %d, want 4", len(messages))
	}
	if messages[0].EventSequence != first.QueuedEvent.Sequence || messages[1].EventSequence != first.QueuedEvent.Sequence {
		t.Fatalf("turn 1 event_sequence = (%d, %d), want %d",
			messages[0].EventSequence, messages[1].EventSequence, first.QueuedEvent.Sequence)
	}
	if messages[2].EventSequence != second.QueuedEvent.Sequence || messages[3].EventSequence != second.QueuedEvent.Sequence {
		t.Fatalf("turn 2 event_sequence = (%d, %d), want %d",
			messages[2].EventSequence, messages[3].EventSequence, second.QueuedEvent.Sequence)
	}
	if messages[2].EventSequence <= messages[1].EventSequence {
		t.Fatalf("turn 2 anchor %d must exceed turn 1 anchor %d", messages[2].EventSequence, messages[1].EventSequence)
	}
}

func TestListTranscriptPageIsPageScopedAtomicAndUsesIndex(t *testing.T) {
	database := openTestDB(t)
	repo := New(database)
	ctx := context.Background()

	session, err := repo.CreateSession(ctx, "Paged transcript")
	if err != nil {
		t.Fatal(err)
	}
	var turns []EnqueueUserMessageResult
	for _, prompt := range []string{"turn 1", "turn 2", "turn 3"} {
		enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
			SessionID: session.SessionID, Content: prompt, AgentID: "general_assistant",
			ModelProvider: "ollama", Model: "llama3.2",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.MarkRunRunning(ctx, enqueued.RunID); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.AppendEvent(ctx, AppendEventInput{
			SessionID:   session.SessionID,
			RunID:       enqueued.RunID,
			TraceID:     "trace",
			Type:        "message.delta",
			PayloadJSON: `{"messageId":"` + enqueued.AssistantMessageID + `","delta":"` + prompt + ` reply"}`,
		}); err != nil {
			t.Fatal(err)
		}
		turns = append(turns, enqueued)
	}

	// Verify EXPLAIN QUERY PLAN uses idx_events_session_run_seq without scanning events.
	query, args := pageRunEventsQuery(session.SessionID, []string{turns[0].RunID, turns[1].RunID})
	planRows, err := database.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatalf("explain pageRunEventsQuery: %v", err)
	}
	defer func() { _ = planRows.Close() }()
	var plan []string
	for planRows.Next() {
		var id, parent, notused int
		var detail string
		if err := planRows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, strings.TrimSpace(detail))
	}
	joined := strings.Join(plan, "\n")
	if !strings.Contains(joined, "idx_events_session_run_seq") {
		t.Fatalf("pageRunEventsQuery did not use idx_events_session_run_seq:\n%s", joined)
	}
	for _, step := range plan {
		if strings.HasPrefix(step, "SCAN events") {
			t.Fatalf("pageRunEventsQuery scanned events table:\n%s", joined)
		}
	}

	// Newest page of 2 messages contains only turn 3 and only turn 3's events.
	newest, err := repo.ListTranscriptPage(ctx, session.SessionID, "", 2)
	if err != nil {
		t.Fatalf("ListTranscriptPage newest: %v", err)
	}
	if len(newest.Messages) != 2 || newest.Messages[1].RunID != turns[2].RunID {
		t.Fatalf("newest messages = %+v, want turn 3", newest.Messages)
	}
	if len(newest.EventsByRun) != 1 || len(newest.EventsByRun[turns[2].RunID]) == 0 {
		t.Fatalf("newest eventsByRun keys = %d, want only turn 3", len(newest.EventsByRun))
	}
	if _, leaked := newest.EventsByRun[turns[0].RunID]; leaked {
		t.Fatalf("newest page leaked turn 1 events")
	}
	if newest.LatestEventSequence <= 0 {
		t.Fatalf("LatestEventSequence = %d, want > 0", newest.LatestEventSequence)
	}
	for _, ev := range newest.EventsByRun[turns[2].RunID] {
		if ev.Sequence > newest.LatestEventSequence {
			t.Fatalf("event sequence %d exceeded snapshot LatestEventSequence %d", ev.Sequence, newest.LatestEventSequence)
		}
	}

	// Older page before turn 3 contains turn 1 and turn 2, with only their events.
	older, err := repo.ListTranscriptPage(ctx, session.SessionID, turns[2].UserMessageID, 4)
	if err != nil {
		t.Fatalf("ListTranscriptPage older: %v", err)
	}
	if len(older.Messages) != 4 {
		t.Fatalf("older len = %d, want 4", len(older.Messages))
	}
	if len(older.EventsByRun[turns[0].RunID]) == 0 || len(older.EventsByRun[turns[1].RunID]) == 0 {
		t.Fatalf("older page missing run events: %+v", older.EventsByRun)
	}
	if _, leaked := older.EventsByRun[turns[2].RunID]; leaked {
		t.Fatalf("older page leaked turn 3 events")
	}
}

func TestListTranscriptPageSkipsUnverifiedRunCorrelation(t *testing.T) {
	database := openTestDB(t)
	repo := New(database)
	ctx := context.Background()

	sessionA, err := repo.CreateSession(ctx, "A")
	if err != nil {
		t.Fatal(err)
	}
	sessionB, err := repo.CreateSession(ctx, "B")
	if err != nil {
		t.Fatal(err)
	}
	runA, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sessionA.SessionID, Content: "secret", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Clear the original assistant message's run_id and seed a bogus assistant
	// row in sessionB claiming sessionA's run_id (simulating corrupt/legacy
	// cross-session mismatch where agent_runs.session_id != messages.session_id).
	if _, err := database.ExecContext(ctx, `UPDATE messages SET run_id = NULL WHERE id = ?`, runA.AssistantMessageID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, event_sequence, created_at)
		VALUES ('msg_forged', ?, ?, 'assistant', '', 'text', 1, 0, '2026-10-01T00:00:00.000000000Z')
	`, sessionB.SessionID, runA.RunID); err != nil {
		t.Fatal(err)
	}

	page, err := repo.ListTranscriptPage(ctx, sessionB.SessionID, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 1 || page.Messages[0].RunState != nil {
		t.Fatalf("forged row must not carry RunState: %+v", page.Messages)
	}
	if len(page.EventsByRun) != 0 {
		t.Fatalf("forged row must not receive any run events: %+v", page.EventsByRun)
	}
}

func TestDelegationAnchorAndStopNoticePersistEventSequence(t *testing.T) {
	database := openTestDB(t)
	repo := New(database)
	ctx := context.Background()

	session, err := repo.CreateSession(ctx, "Delegation anchors")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "ask specialists", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Write a continuation anchor + queued run and an orchestrator stop notice
	// through the exact production tx helpers and assert both record non-zero,
	// monotonic event_sequence anchors.
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	anchor, err := insertSessionAnchorTx(ctx, tx, session.SessionID, "run_cont_anchor", "system", "delegation_results", "specialist summary")
	if err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	queuedCont, err := insertQueuedRunTx(ctx, tx, queuedRun{
		runID:          "run_cont_anchor",
		sessionID:      session.SessionID,
		anchor:         anchor,
		modelProvider:  "ollama",
		model:          "llama3.2",
		continuesRunID: parent.RunID,
	})
	if err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := insertSessionMessageTx(ctx, tx, session.SessionID, "system", "delegation_notice", "stopped"); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	messages, err := repo.ListMessages(ctx, session.SessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 5 {
		t.Fatalf("len(messages) = %d, want 5", len(messages))
	}
	// Continuation anchor & placeholder both match the continuation's queued event sequence.
	if messages[2].EventSequence != queuedCont.Sequence || messages[3].EventSequence != queuedCont.Sequence {
		t.Fatalf("continuation event_sequence = (%d, %d), want %d",
			messages[2].EventSequence, messages[3].EventSequence, queuedCont.Sequence)
	}
	// Orchestrator-authored delegation_notice records the session's current event sequence.
	if messages[4].EventSequence != queuedCont.Sequence {
		t.Fatalf("delegation_notice event_sequence = %d, want %d", messages[4].EventSequence, queuedCont.Sequence)
	}
}
