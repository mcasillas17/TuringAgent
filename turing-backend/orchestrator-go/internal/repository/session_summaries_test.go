package repository

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestSessionSummariesSaveListAndInvalidateOnForgettingAndSessionDelete(t *testing.T) {
	ctx := context.Background()
	repo := New(openTestDB(t))

	sess, err := repo.CreateSession(ctx, "long chat")
	if err != nil {
		t.Fatal(err)
	}
	other, err := repo.CreateSession(ctx, "other chat")
	if err != nil {
		t.Fatal(err)
	}
	m1 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "first question", "first answer")
	m2 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "second question", "second answer")
	m3 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "third question", "third answer")
	otherTurn := enqueueCompletedTurn(t, ctx, repo, other.SessionID, "other q", "other a")

	// Cross-session source message IDs are refused.
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:        sess.SessionID,
		UpToSequence:     m2.assistantSeq,
		UpToMessageID:    m2.assistantID,
		SummaryText:      "bad cross-session",
		SourceMessageIDs: []string{m1.userID, otherTurn.userID, m2.assistantID},
		EstimatedTokens:  20,
	}); !errors.Is(err, ErrSessionSummaryInvalid) {
		t.Fatalf("cross-session summary err = %v, want ErrSessionSummaryInvalid", err)
	}

	// Valid summary citing turns 1 and 2.
	saved, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:        sess.SessionID,
		UpToSequence:     m2.assistantSeq,
		UpToMessageID:    m2.assistantID,
		SummaryText:      "Discussed first and second questions.",
		SourceMessageIDs: []string{m1.userID, m1.assistantID, m2.userID, m2.assistantID},
		EstimatedTokens:  42,
		ModelProvider:    "ollama",
		ModelName:        "qwen2.5:7b",
	})
	if err != nil {
		t.Fatalf("SaveSessionSummary: %v", err)
	}
	wantSources := []string{m1.userID, m1.assistantID, m2.userID, m2.assistantID}
	if !reflect.DeepEqual(saved.SourceMessageIDs, wantSources) {
		t.Fatalf("SourceMessageIDs = %v, want %v", saved.SourceMessageIDs, wantSources)
	}

	// ListSessionSummaries before m3 returns the summary; before m2 excludes it.
	listedBeforeM3, err := repo.ListSessionSummaries(ctx, sess.SessionID, m3.userID, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(listedBeforeM3) != 1 || listedBeforeM3[0].SummaryID != saved.SummaryID {
		t.Fatalf("ListSessionSummaries before m3 = %+v, want [%s]", listedBeforeM3, saved.SummaryID)
	}
	listedBeforeM2, err := repo.ListSessionSummaries(ctx, sess.SessionID, m2.userID, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(listedBeforeM2) != 0 {
		t.Fatalf("ListSessionSummaries before m2 = %+v, want empty", listedBeforeM2)
	}

	// MEM-011 + MEM-014 invariant: forgetting any source message (m1)
	// immediately deletes every derived summary citing it!
	delRes, err := repo.DeleteMessage(ctx, sess.SessionID, m1.userID)
	if err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	if delRes.DeletedSummaryCount != 1 {
		t.Fatalf("DeletedSummaryCount = %d, want 1", delRes.DeletedSummaryCount)
	}
	afterForget, err := repo.ListSessionSummaries(ctx, sess.SessionID, "", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterForget) != 0 {
		t.Fatalf("expected 0 summaries after forgetting source message, got %d", len(afterForget))
	}

	// Save a fresh summary over m2, then delete the whole session and verify
	// cascade removes all summary + source rows cleanly.
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:        sess.SessionID,
		UpToSequence:     m2.assistantSeq,
		UpToMessageID:    m2.assistantID,
		SummaryText:      "Second question summary.",
		SourceMessageIDs: []string{m2.userID, m2.assistantID},
		EstimatedTokens:  18,
	}); err != nil {
		t.Fatalf("SaveSessionSummary 2: %v", err)
	}
	if _, err := repo.BeginSessionDeletion(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AdvanceSessionDeletion(ctx, sess.SessionID, nil); err != nil {
		t.Fatal(err)
	}
	var sumCount, srcCount int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_summaries WHERE session_id = ?`, sess.SessionID).Scan(&sumCount); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_summary_sources WHERE session_id = ?`, sess.SessionID).Scan(&srcCount); err != nil {
		t.Fatal(err)
	}
	if sumCount != 0 || srcCount != 0 {
		t.Fatalf("session deletion left derived summaries behind: summaries=%d sources=%d", sumCount, srcCount)
	}
}

func TestSessionSummaryFencingSupersessionPruningAndContentOverwriteInvalidation(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)

	sess, err := repo.CreateSession(ctx, "Summary fencing test")
	if err != nil {
		t.Fatal(err)
	}
	t1 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "msg one", "reply one")
	t2 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "msg two", "reply two")

	// Start an active run so we can verify stale assignment_attempt_id fencing.
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "msg three",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, 60_000_000_000, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           sess.SessionID,
		RunID:               enq.RunID,
		AssignmentAttemptID: "wrong-attempt",
		UpToSequence:        t1.assistantSeq,
		UpToMessageID:       t1.assistantID,
		SummaryText:         "Stale attempt summary",
		SourceMessageIDs:    []string{t1.userID, t1.assistantID},
	}); !errors.Is(err, ErrAssignmentFenced) {
		t.Fatalf("stale attempt err = %v, want ErrAssignmentFenced", err)
	}

	// Valid attempt persists s1, then a newer s2 prunes superseded s1 cleanly.
	s1, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           sess.SessionID,
		RunID:               enq.RunID,
		AssignmentAttemptID: claimed.AssignmentAttemptID,
		UpToSequence:        t1.assistantSeq,
		UpToMessageID:       t1.assistantID,
		SummaryText:         "Summary through turn 1",
		SourceMessageIDs:    []string{t1.userID, t1.assistantID},
	})
	if err != nil {
		t.Fatalf("save s1: %v", err)
	}
	s2, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           sess.SessionID,
		RunID:               enq.RunID,
		AssignmentAttemptID: claimed.AssignmentAttemptID,
		UpToSequence:        t2.assistantSeq,
		UpToMessageID:       t2.assistantID,
		SummaryText:         "Summary through turn 2",
		SourceMessageIDs:    []string{t1.userID, t1.assistantID, t2.userID, t2.assistantID},
	})
	if err != nil {
		t.Fatalf("save s2: %v", err)
	}
	listed, err := repo.ListSessionSummaries(ctx, sess.SessionID, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].SummaryID != s2.SummaryID || listed[0].SummaryID == s1.SummaryID {
		t.Fatalf("expected superseded s1 pruned leaving only s2, got %+v", listed)
	}

	// Overwriting a cited message's content (e.g. 30-day watch excerpt expiry)
	// invalidates every derived summary citing it via the AFTER UPDATE trigger.
	if _, err := database.ExecContext(ctx, `UPDATE messages SET content = '[removed: expired]' WHERE id = ?`, t1.userID); err != nil {
		t.Fatal(err)
	}
	afterUpdate, err := repo.ListSessionSummaries(ctx, sess.SessionID, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterUpdate) != 0 {
		t.Fatalf("expected summary invalidated after cited message content overwrite, got %+v", afterUpdate)
	}
}

type completedTurnIDs struct {
	userID       string
	assistantID  string
	assistantSeq int64
}

func enqueueCompletedTurn(t *testing.T, ctx context.Context, repo *Repository, sessionID, userText, assistantText string) completedTurnIDs {
	t.Helper()
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sessionID,
		Content:       userText,
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, 60_000_000_000, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID:                enq.RunID,
		AssistantMessageID:   enq.AssistantMessageID,
		Content:              assistantText,
		ExpectedStateVersion: claimed.ExpectedStateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	var seq int64
	if err := repo.db.QueryRowContext(ctx, `SELECT sequence FROM messages WHERE id = ?`, enq.AssistantMessageID).Scan(&seq); err != nil {
		t.Fatal(err)
	}
	return completedTurnIDs{userID: enq.UserMessageID, assistantID: enq.AssistantMessageID, assistantSeq: seq}
}
