package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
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

func TestSessionSummaryDelegationExclusionContentHashRaceAuditAndConcurrency(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)

	// 1. Delegation child sessions are strictly excluded from summaries.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, created_at, updated_at)
		VALUES ('sess_deleg_sum', 'Child', 'active', 'delegation', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_ds1', 'sess_deleg_sum', 'user', 'Brief', 'delegation_brief', 1, '2026-12-31T00:00:01Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID: "sess_deleg_sum", UpToSequence: 1, UpToMessageID: "msg_ds1",
		SummaryText: "Child summary", SourceMessageIDs: []string{"msg_ds1"},
	}); !errors.Is(err, ErrDelegationSessionReadOnly) {
		t.Fatalf("SaveSessionSummary on delegation = %v, want ErrDelegationSessionReadOnly", err)
	}
	if _, err := repo.ListSessionSummaries(ctx, "sess_deleg_sum", "", 5); !errors.Is(err, ErrDelegationSessionReadOnly) {
		t.Fatalf("ListSessionSummaries on delegation = %v, want ErrDelegationSessionReadOnly", err)
	}

	// 2. Content-free audit rows & SourceContentHashes fetch-to-save race guard.
	sess, err := repo.CreateSession(ctx, "Audit and hash race")
	if err != nil {
		t.Fatal(err)
	}
	t1 := enqueueCompletedTurn(t, ctx, repo, sess.SessionID, "original text", "original reply")
	origUserSum := sha256.Sum256([]byte("original text"))
	origAssistantSum := sha256.Sum256([]byte("original reply"))
	origUserHash := hex.EncodeToString(origUserSum[:])
	origAssistantHash := hex.EncodeToString(origAssistantSum[:])

	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           sess.SessionID,
		UpToSequence:        t1.assistantSeq,
		UpToMessageID:       t1.assistantID,
		SummaryText:         "SENTINEL_SUMMARY_TEXT_NEVER_IN_AUDIT",
		SourceMessageIDs:    []string{t1.userID, t1.assistantID},
		SourceContentHashes: []string{origUserHash, origAssistantHash},
		ModelProvider:       "ollama",
	}); err != nil {
		t.Fatalf("SaveSessionSummary with matching hashes: %v", err)
	}

	var savedAudit string
	if err := database.QueryRowContext(ctx, `
		SELECT payload_json FROM audit_logs WHERE action = 'session.summary.saved' AND target = ?
	`, sess.SessionID).Scan(&savedAudit); err != nil {
		t.Fatalf("read saved audit: %v", err)
	}
	if strings.Contains(savedAudit, "SENTINEL_SUMMARY_TEXT") {
		t.Fatalf("session.summary.saved audit leaked prose: %s", savedAudit)
	}

	// Simulate in-place content rewrite (e.g. 30-day watch excerpt expiry) between
	// fetch and SaveSessionSummary -> stale SourceContentHashes must be refused!
	if _, err := database.ExecContext(ctx, `UPDATE messages SET content = '[removed: expired]' WHERE id = ?`, t1.userID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           sess.SessionID,
		UpToSequence:        t1.assistantSeq,
		UpToMessageID:       t1.assistantID,
		SummaryText:         "Stale summary of expired text",
		SourceMessageIDs:    []string{t1.userID, t1.assistantID},
		SourceContentHashes: []string{origUserHash, origAssistantHash},
		ModelProvider:       "ollama",
	}); !errors.Is(err, ErrSessionSummarySourceChanged) {
		t.Fatalf("SaveSessionSummary with stale hash = %v, want ErrSessionSummarySourceChanged", err)
	}

	// 2b. Rolling-extension TOCTOU guard: S1 cites watch message m1; watch sweep
	// overwrites m1 (deleting S1 and auditing session.summary.invalidated with
	// reason=watch_excerpt_expired); an in-flight rolling extension sending an
	// empty inherited hash for m1 must be refused with ErrSessionSummarySourceChanged!
	watchSess, err := repo.CreateSession(ctx, "Watch sweep audit")
	if err != nil {
		t.Fatal(err)
	}
	w1Enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: watchSess.SessionID, Content: "Secret third-party watch comment",
		ContentType: backendegress.WatchEventContentType, AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, w1Enq.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: w1Enq.RunID, AssistantMessageID: w1Enq.AssistantMessageID,
		Content: "Triaged.", ExpectedStateVersion: 2,
	}); err != nil {
		t.Fatal(err)
	}
	w2 := enqueueCompletedTurn(t, ctx, repo, watchSess.SessionID, "follow-up", "follow-up reply")
	var watchJobID string
	if err := database.QueryRowContext(ctx, `SELECT id FROM jobs WHERE run_id = ?`, w1Enq.RunID).Scan(&watchJobID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO watch_event_expiries (message_id, job_id, expires_at)
		VALUES (?, ?, '2026-01-01T00:00:00Z')
	`, w1Enq.UserMessageID, watchJobID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:        watchSess.SessionID,
		UpToSequence:     2,
		UpToMessageID:    w1Enq.AssistantMessageID,
		SummaryText:      "Summary S1 citing watch comment.",
		SourceMessageIDs: []string{w1Enq.UserMessageID, w1Enq.AssistantMessageID},
		ModelProvider:    "ollama",
	}); err != nil {
		t.Fatal(err)
	}
	swept, err := repo.SweepExpiredWatchEventCopies(ctx, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), 10)
	if err != nil || swept != 1 {
		t.Fatalf("SweepExpiredWatchEventCopies = (%d, %v), want (1, nil)", swept, err)
	}
	var sweepAuditPayload string
	if err := database.QueryRowContext(ctx, `
		SELECT payload_json FROM audit_logs
		WHERE action = 'session.summary.invalidated' AND actor_type = 'system' AND target = ?
	`, watchSess.SessionID).Scan(&sweepAuditPayload); err != nil {
		t.Fatalf("expected system session.summary.invalidated audit on watch sweep: %v", err)
	}
	if !strings.Contains(sweepAuditPayload, `"watch_excerpt_expired"`) {
		t.Fatalf("watch sweep audit payload = %q, want watch_excerpt_expired", sweepAuditPayload)
	}
	w2UserSum := sha256.Sum256([]byte("follow-up"))
	w2AsstSum := sha256.Sum256([]byte("follow-up reply"))
	if _, err := repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
		SessionID:           watchSess.SessionID,
		UpToSequence:        w2.assistantSeq,
		UpToMessageID:       w2.assistantID,
		SummaryText:         "Stale rolling S2 inheriting expired S1.",
		SourceMessageIDs:    []string{w1Enq.UserMessageID, w1Enq.AssistantMessageID, w2.userID, w2.assistantID},
		SourceContentHashes: []string{"", "", hex.EncodeToString(w2UserSum[:]), hex.EncodeToString(w2AsstSum[:])},
		ModelProvider:       "ollama",
	}); !errors.Is(err, ErrSessionSummarySourceChanged) {
		t.Fatalf("rolling extension after watch sweep = %v, want ErrSessionSummarySourceChanged", err)
	}

	// 3. Concurrent DeleteMessage + SaveSessionSummary under -race must never
	// leave a summary covering the deleted message!
	for iter := range 10 {
		rs, err := repo.CreateSession(ctx, fmt.Sprintf("Race %d", iter))
		if err != nil {
			t.Fatal(err)
		}
		rt1 := enqueueCompletedTurn(t, ctx, repo, rs.SessionID, "turn one", "reply one")
		rt2 := enqueueCompletedTurn(t, ctx, repo, rs.SessionID, "turn two", "reply two")

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, _ = repo.DeleteMessage(ctx, rs.SessionID, rt2.assistantID)
		}()
		go func() {
			defer wg.Done()
			<-start
			_, _ = repo.SaveSessionSummary(ctx, SaveSessionSummaryInput{
				SessionID:        rs.SessionID,
				UpToSequence:     rt2.assistantSeq,
				UpToMessageID:    rt2.assistantID,
				SummaryText:      "Concurrent summary",
				SourceMessageIDs: []string{rt1.userID, rt1.assistantID, rt2.userID, rt2.assistantID},
				ModelProvider:    "ollama",
			})
		}()
		close(start)
		wg.Wait()

		var surviving int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_summaries WHERE session_id = ?`, rs.SessionID).Scan(&surviving); err != nil {
			t.Fatal(err)
		}
		if surviving != 0 {
			t.Fatalf("iter %d: surviving summaries = %d after concurrent DeleteMessage + SaveSessionSummary, want 0", iter, surviving)
		}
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
