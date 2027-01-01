package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
)

func openXToolsTestRepo(t *testing.T) *Repository {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return New(database)
}

func TestXToolCandidateRevisionBoundLifecycleAndAttentionProjection(t *testing.T) {
	ctx := context.Background()
	repo := openXToolsTestRepo(t)
	src1 := "echo hello\n"
	hash1 := xtools.SourceSHA256(src1)

	created, err := repo.CreateXToolCandidate(ctx, NewXToolCandidate{
		Name:            "word_count",
		DisplayName:     "Word Count",
		Description:     "Counts words from stdin",
		Runtime:         string(xtools.RuntimePosixSh),
		InputSchemaJSON: `{"type":"object","properties":{"text":{"type":"string"}}}`,
		SourceCode:      src1,
		SourceSHA256:    hash1,
		DeclaredEnv:     []string{"FORMAT_MODE=compact"},
		TimeoutMS:       5000,
		MaxOutputBytes:  4096,
		Origin:          XToolOriginModel,
	})
	if err != nil {
		t.Fatalf("CreateXToolCandidate: %v", err)
	}
	if created.Status != XToolStatusPendingReview || created.Enabled || created.ApprovedSourceSHA256 != "" {
		t.Fatalf("new candidate must be inert & disabled: %+v", created)
	}

	// Pending candidate appears in Needs-you under KindToolCandidate / PersonProposal.
	page, err := repo.ListAttention(ctx, AttentionQuery{Limit: 50})
	if err != nil {
		t.Fatalf("ListAttention: %v", err)
	}
	foundInAttention := false
	for _, row := range page.Rows {
		if row.Kind == attention.KindToolCandidate && row.ToolCandidateID == created.CandidateID {
			foundInAttention = true
			if !row.Conditions.PendingToolCandidate || row.ToolCandidateSHA256 != hash1 || row.ToolCandidateRuntime != "posix_sh" {
				t.Fatalf("unexpected attention row: %+v", row)
			}
		}
	}
	if !foundInAttention {
		t.Fatalf("pending tool candidate missing from ListAttention: %+v", page.Rows)
	}

	// Enabling before approval fails closed.
	if _, err := repo.SetXToolCandidateEnabled(ctx, created.CandidateID, true, hash1); !errors.Is(err, ErrXToolNotApproved) {
		t.Fatalf("enable before approve err = %v, want ErrXToolNotApproved", err)
	}
	// Approving with wrong SHA-256 fails closed.
	if _, err := repo.ApproveXToolCandidate(ctx, created.CandidateID, "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "client", "owner-1"); !errors.Is(err, ErrXToolHashMismatch) {
		t.Fatalf("approve wrong hash err = %v, want ErrXToolHashMismatch", err)
	}
	// Approving with exact SHA-256 succeeds, and keeps enabled=false (XTOOL-002).
	approved, err := repo.ApproveXToolCandidate(ctx, created.CandidateID, hash1, "client", "owner-1")
	if err != nil {
		t.Fatalf("ApproveXToolCandidate: %v", err)
	}
	if approved.Status != XToolStatusApproved || approved.Enabled || approved.ApprovedSourceSHA256 != hash1 {
		t.Fatalf("approved candidate state = %+v, want approved+disabled+matching hash", approved)
	}

	// Approved candidate leaves Needs-you.
	page, err = repo.ListAttention(ctx, AttentionQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range page.Rows {
		if row.Kind == attention.KindToolCandidate && row.ToolCandidateID == created.CandidateID {
			t.Fatalf("approved candidate still appeared in Needs-you: %+v", row)
		}
	}

	// Enabling with mismatched SHA-256 fails; exact SHA-256 succeeds.
	if _, err := repo.SetXToolCandidateEnabled(ctx, created.CandidateID, true, "0000000000000000000000000000000000000000000000000000000000000000"); !errors.Is(err, ErrXToolHashMismatch) {
		t.Fatalf("enable wrong hash err = %v, want ErrXToolHashMismatch", err)
	}
	enabled, err := repo.SetXToolCandidateEnabled(ctx, created.CandidateID, true, hash1)
	if err != nil || !enabled.Enabled {
		t.Fatalf("SetXToolCandidateEnabled(true): %v (%+v)", err, enabled)
	}
	live, err := repo.ListEnabledApprovedXToolCandidates(ctx)
	if err != nil || len(live) != 1 || live[0].CandidateID != created.CandidateID {
		t.Fatalf("ListEnabledApprovedXToolCandidates = %+v, err=%v", live, err)
	}

	// Updating source invalidates approval, disables execution, stores previous
	// source for diff review, and resurfaces candidate in Needs-you.
	src2 := "echo hello v2\n"
	hash2 := xtools.SourceSHA256(src2)
	edited, err := repo.UpdateXToolCandidate(ctx, UpdateXToolCandidateInput{
		CandidateID:     created.CandidateID,
		DisplayName:     "Word Count v2",
		Description:     "Counts words v2",
		Runtime:         string(xtools.RuntimePosixSh),
		InputSchemaJSON: `{"type":"object","properties":{"text":{"type":"string"}}}`,
		SourceCode:      src2,
		SourceSHA256:    hash2,
		DeclaredEnv:     []string{"FORMAT_MODE=compact"},
		TimeoutMS:       5000,
		MaxOutputBytes:  4096,
	})
	if err != nil {
		t.Fatalf("UpdateXToolCandidate: %v", err)
	}
	if edited.Status != XToolStatusPendingReview || edited.Enabled || edited.ApprovedSourceSHA256 != "" {
		t.Fatalf("edit must invalidate approval & disable tool: %+v", edited)
	}
	if edited.PreviousSourceCode != src1 || edited.PreviousSourceSHA256 != hash1 {
		t.Fatalf("previous source not preserved: %+v", edited)
	}
	live, err = repo.ListEnabledApprovedXToolCandidates(ctx)
	if err != nil || len(live) != 0 {
		t.Fatalf("edited candidate should not be live: %+v, err=%v", live, err)
	}

	// Rejecting disables and hides from Needs-you.
	rejected, err := repo.RejectXToolCandidate(ctx, created.CandidateID, hash2, "unsafe logic")
	if err != nil || rejected.Status != XToolStatusRejected || rejected.Enabled || rejected.RejectionReason != "unsafe logic" {
		t.Fatalf("RejectXToolCandidate = %+v, err=%v", rejected, err)
	}
	if _, err := repo.DeleteXToolCandidate(ctx, created.CandidateID); err != nil {
		t.Fatalf("DeleteXToolCandidate: %v", err)
	}
}

func TestAutomationsRefuseXTools(t *testing.T) {
	ctx := context.Background()
	repo := openXToolsTestRepo(t)
	_, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:   "Try xtool",
		Prompt: "run custom tool",
		Schedule: Schedule{
			Kind:     ScheduleInterval,
			Interval: 10 * time.Minute,
		},
		AllowedTools: []AutomationTool{{ServerName: XToolServerName, ToolName: "xtools.word_count"}},
	})
	if !errors.Is(err, ErrAutomationXToolUnsupported) {
		t.Fatalf("CreateAutomation(xtools) err = %v, want ErrAutomationXToolUnsupported", err)
	}
}

func TestXToolRepositoryTestSummaryAndCrossCandidateRollbackIsolation(t *testing.T) {
	ctx := context.Background()
	repo := openXToolsTestRepo(t)

	srcA := "echo a\n"
	hashA := xtools.SourceSHA256(srcA)
	candA, err := repo.CreateXToolCandidate(ctx, NewXToolCandidate{
		Name:            "tool_a",
		DisplayName:     "Tool A",
		Description:     "First tool",
		Runtime:         string(xtools.RuntimePosixSh),
		InputSchemaJSON: `{"type":"object","properties":{}}`,
		SourceCode:      srcA,
		SourceSHA256:    hashA,
		TimeoutMS:       3000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	srcB := "echo b\n"
	hashB := xtools.SourceSHA256(srcB)
	candB, err := repo.CreateXToolCandidate(ctx, NewXToolCandidate{
		Name:            "tool_b",
		DisplayName:     "Tool B",
		Description:     "Second tool",
		Runtime:         string(xtools.RuntimePosixSh),
		InputSchemaJSON: `{"type":"object","properties":{}}`,
		SourceCode:      srcB,
		SourceSHA256:    hashB,
		TimeoutMS:       3000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Recording test summary with wrong hash fails closed.
	if _, err := repo.RecordXToolCandidateTest(ctx, RecordXToolCandidateTestInput{
		CandidateID:  candA.CandidateID,
		SourceSHA256: hashB,
		Passed:       true,
		PassedCount:  1,
		SandboxMode:  "subprocess",
	}); !errors.Is(err, ErrXToolHashMismatch) {
		t.Fatalf("RecordXToolCandidateTest wrong hash = %v, want ErrXToolHashMismatch", err)
	}

	if _, err := repo.ApproveXToolCandidate(ctx, candA.CandidateID, hashA, "client", "owner-1"); err != nil {
		t.Fatal(err)
	}
	revsA, hasMore, err := repo.ListXToolRevisions(ctx, candA.CandidateID, 10)
	if err != nil || hasMore || len(revsA) != 1 || revsA[0].ActorID != "owner-1" {
		t.Fatalf("ListXToolRevisions(A) = %+v, hasMore=%v, err=%v", revsA, hasMore, err)
	}

	// No-op rollback to the already-current approved revision is refused.
	if _, _, err := repo.RollbackXToolCandidate(ctx, RollbackXToolCandidateInput{
		CandidateID:                 candA.CandidateID,
		TargetRevisionID:            revsA[0].RevisionID,
		ExpectedCurrentSourceSHA256: hashA,
		MaxTimeoutMS:                10000,
		MaxOutputBytes:              16384,
	}); !errors.Is(err, ErrXToolRollbackNoOp) {
		t.Fatalf("no-op rollback err = %v, want ErrXToolRollbackNoOp", err)
	}

	// Settings-only edit (same source_sha256, newer updated_at) rejects stale
	// test summary persistence via ExpectedUpdatedAt CAS check.
	staleUpdatedAt := candA.UpdatedAt
	time.Sleep(2 * time.Millisecond)
	if _, err := repo.UpdateXToolCandidate(ctx, UpdateXToolCandidateInput{
		CandidateID:     candA.CandidateID,
		DisplayName:     "Tool A",
		Description:     "Settings changed only",
		Runtime:         string(xtools.RuntimePosixSh),
		InputSchemaJSON: `{"type":"object","properties":{}}`,
		SourceCode:      srcA,
		SourceSHA256:    hashA,
		DeclaredEnv:     []string{"NEW_VAR=1"},
		TimeoutMS:       4000,
		MaxOutputBytes:  2048,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RecordXToolCandidateTest(ctx, RecordXToolCandidateTestInput{
		CandidateID:       candA.CandidateID,
		SourceSHA256:      hashA,
		ExpectedUpdatedAt: staleUpdatedAt,
		Passed:            true,
		PassedCount:       1,
		SandboxMode:       "subprocess",
	}); !errors.Is(err, ErrXToolHashMismatch) {
		t.Fatalf("RecordXToolCandidateTest after settings-only edit = %v, want ErrXToolHashMismatch", err)
	}

	// Approving edited settings adds Revision 2; limit=1 returns hasMore=true.
	if _, err := repo.ApproveXToolCandidate(ctx, candA.CandidateID, hashA, "client", "owner-1"); err != nil {
		t.Fatal(err)
	}
	paged, pageHasMore, err := repo.ListXToolRevisions(ctx, candA.CandidateID, 1)
	if err != nil || len(paged) != 1 || !pageHasMore || paged[0].RevisionNumber != 2 {
		t.Fatalf("paged revisions = %+v hasMore=%v err=%v, want rev 2 + hasMore", paged, pageHasMore, err)
	}

	// Cannot roll back candidate B using a revision belonging to candidate A.
	if _, _, err := repo.RollbackXToolCandidate(ctx, RollbackXToolCandidateInput{
		CandidateID:                 candB.CandidateID,
		TargetRevisionID:            revsA[0].RevisionID,
		ExpectedCurrentSourceSHA256: hashB,
		MaxTimeoutMS:                10000,
		MaxOutputBytes:              16384,
	}); !errors.Is(err, ErrXToolRevisionNotFound) {
		t.Fatalf("cross-candidate rollback err = %v, want ErrXToolRevisionNotFound", err)
	}
}
