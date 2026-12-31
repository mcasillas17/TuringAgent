package repository

import (
	"strings"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func TestIntegrationWritesLifecycleAndLoopGuard(t *testing.T) {
	repo, ctx := newConnectionTestRepo(t)

	sess, err := repo.CreateSession(ctx, "F20 Test")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		Content:   "comment on issue 42",
	})
	if err != nil {
		t.Fatal(err)
	}

	const secretBody = "Unique comment text that must never appear in an uncertain notice"
	w, err := repo.BeginIntegrationWrite(ctx, enqueued.RunID, "octo/repo%special", 42, secretBody)
	if err != nil {
		t.Fatalf("BeginIntegrationWrite: %v", err)
	}
	if w.State != IntegrationWritePending || w.BodySHA256 != HashGitHubCommentBody(secretBody) {
		t.Fatalf("pending write = %+v", w)
	}

	// Pending row already triggers loop guard (crash window protection), across
	// any repository name or connection.
	matched, err := repo.IsTuringAuthoredGitHubComment(ctx, 0, 42, HashGitHubCommentBody(secretBody))
	if err != nil || !matched {
		t.Fatalf("pending loop guard matched=%v err=%v, want true", matched, err)
	}

	// Transition to uncertain writes exactly one content-free notice with
	// path-escaped GitHub issue link and NO comment body text.
	wroteNotice, err := repo.CompleteIntegrationWriteUncertain(ctx, w.ID)
	if err != nil || !wroteNotice {
		t.Fatalf("CompleteIntegrationWriteUncertain: wrote=%v err=%v", wroteNotice, err)
	}
	// Uncertain still matches loop guard.
	matched, err = repo.IsTuringAuthoredGitHubComment(ctx, 0, 42, HashGitHubCommentBody(secretBody))
	if err != nil || !matched {
		t.Fatalf("uncertain loop guard matched=%v err=%v, want true", matched, err)
	}

	msgs, err := repo.ListMessages(ctx, sess.SessionID, 100)
	if err != nil {
		t.Fatal(err)
	}
	var notices []Message
	for _, m := range msgs {
		if m.ContentType == backendegress.IntegrationUncertainContentType {
			notices = append(notices, m)
		}
	}
	if len(notices) != 1 {
		t.Fatalf("got %d integration_uncertain notices, want 1", len(notices))
	}
	notice := notices[0]
	if notice.Role != "system" {
		t.Fatalf("notice role = %q, want system", notice.Role)
	}
	wantLink := "https://github.com/octo/repo%25special/issues/42"
	for _, want := range []string{"octo/repo%special", "#42", w.ID, wantLink} {
		if !strings.Contains(notice.Content, want) {
			t.Fatalf("notice %q missing %q", notice.Content, want)
		}
	}
	if strings.Contains(notice.Content, secretBody) {
		t.Fatalf("notice leaked comment text: %q", notice.Content)
	}

	// Rejected row is ignored by the loop guard.
	wRejected, err := repo.BeginIntegrationWrite(ctx, enqueued.RunID, "octo/repo", 99, "rejected comment")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteIntegrationWriteRejected(ctx, wRejected.ID); err != nil {
		t.Fatal(err)
	}
	matched, err = repo.IsTuringAuthoredGitHubComment(ctx, 0, 99, HashGitHubCommentBody("rejected comment"))
	if err != nil || matched {
		t.Fatalf("rejected loop guard matched=%v err=%v, want false", matched, err)
	}

	// Posted row matches by comment_id even with different body hash.
	wPosted, err := repo.BeginIntegrationWrite(ctx, enqueued.RunID, "octo/repo", 77, "posted body")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteIntegrationWritePosted(ctx, wPosted.ID, 555123); err != nil {
		t.Fatal(err)
	}
	matched, err = repo.IsTuringAuthoredGitHubComment(ctx, 555123, 77, "different-hash")
	if err != nil || !matched {
		t.Fatalf("posted comment_id loop guard matched=%v err=%v, want true", matched, err)
	}
}

func TestIntegrationWritesStartupReconcileDeletingSessionAndSweep(t *testing.T) {
	repo, ctx := newConnectionTestRepo(t)

	activeSess, err := repo.CreateSession(ctx, "Active")
	if err != nil {
		t.Fatal(err)
	}
	activeRun, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{SessionID: activeSess.SessionID, Content: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	deletingSess, err := repo.CreateSession(ctx, "Deleting")
	if err != nil {
		t.Fatal(err)
	}
	deletingRun, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{SessionID: deletingSess.SessionID, Content: "hi"})
	if err != nil {
		t.Fatal(err)
	}

	wActive, err := repo.BeginIntegrationWrite(ctx, activeRun.RunID, "owner/active", 10, "crash active")
	if err != nil {
		t.Fatal(err)
	}
	wDeleting, err := repo.BeginIntegrationWrite(ctx, deletingRun.RunID, "owner/deleting", 11, "crash deleting")
	if err != nil {
		t.Fatal(err)
	}

	// Begin deleting the second session before startup reconciliation.
	if _, err := repo.db.ExecContext(ctx, `UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, deletingSess.SessionID); err != nil {
		t.Fatal(err)
	}

	count, err := repo.ReconcilePendingIntegrationWritesAtStartup(ctx)
	if err != nil || count != 2 {
		t.Fatalf("ReconcilePendingIntegrationWritesAtStartup: count=%d err=%v, want 2", count, err)
	}
	writes, err := repo.ListIntegrationWritesForRun(ctx, activeRun.RunID)
	if err != nil || len(writes) != 1 || writes[0].State != IntegrationWriteUncertain {
		t.Fatalf("active writes = %+v err=%v", writes, err)
	}
	writesDel, err := repo.ListIntegrationWritesForRun(ctx, deletingRun.RunID)
	if err != nil || len(writesDel) != 1 || writesDel[0].State != IntegrationWriteUncertain {
		t.Fatalf("deleting writes = %+v err=%v", writesDel, err)
	}

	// Active session gets a notice; deleting session gets NONE.
	var activeNotices, deletingNotices int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE session_id = ? AND content_type = ?`,
		activeSess.SessionID, backendegress.IntegrationUncertainContentType).Scan(&activeNotices); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE session_id = ? AND content_type = ?`,
		deletingSess.SessionID, backendegress.IntegrationUncertainContentType).Scan(&deletingNotices); err != nil {
		t.Fatal(err)
	}
	if activeNotices != 1 || deletingNotices != 0 {
		t.Fatalf("notices active=%d deleting=%d, want 1 and 0", activeNotices, deletingNotices)
	}

	// Deleting the session leaves the integration_writes row intact (no FK).
	if _, err := repo.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, activeSess.SessionID); err != nil {
		t.Fatal(err)
	}
	stillThere, err := repo.IsTuringAuthoredGitHubComment(ctx, 0, 10, HashGitHubCommentBody("crash active"))
	if err != nil || !stillThere {
		t.Fatalf("loop guard after session delete = %v err=%v, want true", stillThere, err)
	}

	// Age wActive past 30 days; sweep removes only expired rows.
	old := FormatTimestamp(time.Now().UTC().Add(-31 * 24 * time.Hour))
	if _, err := repo.db.ExecContext(ctx, `UPDATE integration_writes SET created_at = ? WHERE id = ?`, old, wActive.ID); err != nil {
		t.Fatal(err)
	}
	swept, err := repo.SweepExpiredIntegrationWrites(ctx, time.Now().UTC().Add(-IntegrationWriteRetention), 100)
	if err != nil || swept != 1 {
		t.Fatalf("SweepExpiredIntegrationWrites: swept=%d err=%v, want 1", swept, err)
	}
	stillThere, err = repo.IsTuringAuthoredGitHubComment(ctx, 0, 10, HashGitHubCommentBody("crash active"))
	if err != nil || stillThere {
		t.Fatalf("swept write still matched=%v err=%v", stillThere, err)
	}
	stillFresh, err := repo.IsTuringAuthoredGitHubComment(ctx, 0, 11, HashGitHubCommentBody("crash deleting"))
	if err != nil || !stillFresh {
		t.Fatalf("fresh write %s should remain, matched=%v err=%v", wDeleting.ID, stillFresh, err)
	}
}
