package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
)

func newSkillProposalRepo(t *testing.T) (*Repository, string) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	repo := New(database)
	repo.SetSkillStore(skillfiles.New(root))
	return repo, root
}

func TestSkillCandidateProposalQuarantineAttentionAcceptAndRollback(t *testing.T) {
	ctx := context.Background()
	repo, root := newSkillProposalRepo(t)

	sess, err := repo.CreateSession(ctx, "Learn workflow")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		AgentID:   "general_assistant",
		Content:   "Always review PRs with a 4-point checklist.",
	})
	if err != nil {
		t.Fatal(err)
	}

	candidateMD := "---\nname: PR Checklist\ndescription: Four-point review checklist\nrequires:\n  - files.read\n---\nCheck correctness, security, tests, and clarity.\n"
	prop, replayed, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:                 SkillProposalKindCandidate,
		SkillID:              "engineering/pr-checklist",
		SkillMD:              candidateMD,
		References:           map[string]string{"references/rubric.md": "# Rubric\nBe thorough.\n"},
		SourceSessionID:      sess.SessionID,
		SourceRunID:          enqueued.RunID,
		SourceToolCallID:     "tc_cand_1",
		SourceMessageIDs:     []string{enqueued.UserMessageID},
		Rationale:            "User explicitly taught a reusable 4-point PR review workflow.",
		EvidenceSummary:      "Explicit teach instruction in chat.",
		RepeatedWorkflowRuns: 2,
	})
	if err != nil {
		t.Fatalf("CreateSkillProposal: %v", err)
	}
	if replayed {
		t.Fatal("first proposal unexpectedly marked replayed")
	}
	if prop.Status != SkillProposalStatusPending || !prop.CapabilityChanged || prop.Staged == nil {
		t.Fatalf("proposal = %+v", prop)
	}

	// Replay with same (run_id, tool_call_id) returns the same proposal idempotently.
	again, replayed2, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:             SkillProposalKindCandidate,
		SkillID:          "engineering/pr-checklist",
		SkillMD:          candidateMD,
		SourceSessionID:  sess.SessionID,
		SourceRunID:      enqueued.RunID,
		SourceToolCallID: "tc_cand_1",
		Rationale:        "User explicitly taught a reusable 4-point PR review workflow.",
	})
	if err != nil || !replayed2 || again.ProposalID != prop.ProposalID {
		t.Fatalf("replay = %+v (replayed=%v, err=%v)", again, replayed2, err)
	}

	// Draft MUST NOT be discoverable in active skills/ before acceptance.
	skills, err := repo.ListSkills(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Fatalf("quarantined candidate leaked into ListSkills: %+v", skills)
	}
	if _, err := os.Stat(filepath.Join(root, "engineering", "pr-checklist", "SKILL.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("candidate wrote directly into active skills/: %v", err)
	}

	// Pending candidate surfaces in AttentionService Needs-you queue.
	page, err := repo.ListAttention(ctx, AttentionQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	foundRow := false
	for _, row := range page.Rows {
		if row.Kind == attention.KindSkillProposal && row.SkillProposalID == prop.ProposalID {
			foundRow = true
			if row.SkillID != "engineering/pr-checklist" || row.SkillProposalKind != SkillProposalKindCandidate || row.Cause != "capability_changed" {
				t.Fatalf("unexpected attention row: %+v", row)
			}
		}
	}
	if !foundRow {
		t.Fatalf("skill proposal missing from ListAttention: %+v", page.Rows)
	}

	// Cross-session forged message ID must fail closed.
	otherSess, err := repo.CreateSession(ctx, "Other")
	if err != nil {
		t.Fatal(err)
	}
	otherEnq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: otherSess.SessionID,
		AgentID:   "general_assistant",
		Content:   "Private message",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:             SkillProposalKindCandidate,
		SkillID:          "engineering/forged",
		SkillMD:          candidateMD,
		SourceSessionID:  sess.SessionID,
		SourceRunID:      enqueued.RunID,
		SourceToolCallID: "tc_forged",
		SourceMessageIDs: []string{otherEnq.UserMessageID},
		Rationale:        "Forged evidence test",
	}); !errors.Is(err, ErrSkillProposalInvalidEvidence) {
		t.Fatalf("forged message evidence = %v, want ErrSkillProposalInvalidEvidence", err)
	}

	// Accept installs DISABLED with ZERO grants and clears Needs-you row.
	accepted, installedSkill, rollbackID, requiresRegrant, err := repo.AcceptSkillProposal(ctx, prop.ProposalID, prop.BundleHash)
	if err != nil {
		t.Fatalf("AcceptSkillProposal: %v", err)
	}
	if accepted.Status != SkillProposalStatusInstalled || rollbackID == "" || !requiresRegrant {
		t.Fatalf("accepted = %+v, rollback=%q, regrant=%v", accepted, rollbackID, requiresRegrant)
	}
	if installedSkill.Enabled || len(installedSkill.GrantedCapabilities) != 0 || len(installedSkill.MissingCapabilities) != 1 {
		t.Fatalf("installed candidate must start disabled with zero grants: %+v", installedSkill)
	}
	pageAfter, err := repo.ListAttention(ctx, AttentionQuery{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range pageAfter.Rows {
		if row.SkillProposalID == prop.ProposalID {
			t.Fatalf("accepted proposal still in Needs-you queue: %+v", row)
		}
	}

	// Rollback removes newly installed candidate cleanly.
	rolledProp, _, removed, err := repo.RollbackSkillProposal(ctx, prop.ProposalID, "")
	if err != nil || !removed || rolledProp.Status != SkillProposalStatusRolledBack {
		t.Fatalf("RollbackSkillProposal = %+v, removed=%v, err=%v", rolledProp, removed, err)
	}
}

func TestSkillImprovementProposalHashBindingCapabilityChangeAndRollback(t *testing.T) {
	ctx := context.Background()
	repo, root := newSkillProposalRepo(t)

	// Install v1 skill and grant + enable it.
	v1Dir := filepath.Join(root, "writing", "tone")
	if err := os.MkdirAll(v1Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	v1MD := "---\nname: Tone\ndescription: Keep prose crisp\nrequires:\n  - files.read\n---\nWrite short sentences.\n"
	if err := os.WriteFile(filepath.Join(v1Dir, "SKILL.md"), []byte(v1MD), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSkillGrant(ctx, "writing/tone", "files.read", true); err != nil {
		t.Fatal(err)
	}
	v1Skill, err := repo.SetSkillEnabled(ctx, "writing/tone", true)
	if err != nil {
		t.Fatal(err)
	}

	sess, err := repo.CreateSession(ctx, "Improve tone")
	if err != nil {
		t.Fatal(err)
	}

	// Wrong base_revision_sha256 fails closed.
	v2MD := "---\nname: Tone\ndescription: Keep prose crisp and active\nrequires:\n  - files.read\n  - files.update\n---\nWrite short active sentences.\n"
	if _, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:               SkillProposalKindImprovement,
		SkillID:            "writing/tone",
		SkillMD:            v2MD,
		BaseRevisionSHA256: strings.Repeat("0", 64),
		SourceSessionID:    sess.SessionID,
		Rationale:          "Active voice improves clarity.",
		EvidenceSummary:    "Repeated edits replacing passive phrasing.",
	}); !errors.Is(err, ErrSkillProposalBaseMismatch) {
		t.Fatalf("stale base hash = %v, want ErrSkillProposalBaseMismatch", err)
	}

	// Valid improvement with matching base_revision_sha256 stages into quarantine.
	prop, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:               SkillProposalKindImprovement,
		SkillID:            "writing/tone",
		SkillMD:            v2MD,
		BaseRevisionSHA256: v1Skill.ContentHash,
		SourceSessionID:    sess.SessionID,
		Rationale:          "Active voice improves clarity and supports inline draft updates.",
		EvidenceSummary:    "3 sessions needed manual active-voice rewrites.",
		RegressionExamples: []SkillRegressionExample{
			{
				Input:            "Draft status update",
				ExpectedBehavior: "Use active verbs and bullet points",
				ObservedIssue:    "Passive voice hid ownership",
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateSkillProposal(improvement): %v", err)
	}
	if !prop.CapabilityChanged || len(prop.AddedRequires) != 1 || prop.AddedRequires[0] != "files.update" {
		t.Fatalf("capability delta = changed:%v added:%v", prop.CapabilityChanged, prop.AddedRequires)
	}
	if prop.BaseSkillMD != v1MD || prop.ProposedSkillMD != v2MD {
		t.Fatalf("side-by-side raw SKILL.md mismatch: base=%q proposed=%q", prop.BaseSkillMD, prop.ProposedSkillMD)
	}

	// Active SKILL.md bytes on disk MUST remain unchanged before approval.
	liveBytes, err := os.ReadFile(filepath.Join(v1Dir, "SKILL.md"))
	if err != nil || string(liveBytes) != v1MD {
		t.Fatalf("active SKILL.md mutated before approval: %q", string(liveBytes))
	}

	// Accept swaps v2 in disabled with zero grants (re-requiring capability grants!).
	accepted, v2Skill, rollbackID, requiresRegrant, err := repo.AcceptSkillProposal(ctx, prop.ProposalID, prop.BundleHash)
	if err != nil {
		t.Fatalf("AcceptSkillProposal: %v", err)
	}
	if !requiresRegrant || rollbackID == "" || accepted.RollbackID != rollbackID {
		t.Fatalf("accept result: regrant=%v rollback=%q prop=%+v", requiresRegrant, rollbackID, accepted)
	}
	if v2Skill.Enabled || len(v2Skill.GrantedCapabilities) != 0 || len(v2Skill.MissingCapabilities) != 2 {
		t.Fatalf("v2 skill must be disabled with zero grants: %+v", v2Skill)
	}

	// One-click rollback restores v1 bytes (and stays disabled fail-closed).
	rolled, restored, removed, err := repo.RollbackSkillProposal(ctx, prop.ProposalID, "")
	if err != nil || removed || rolled.Status != SkillProposalStatusRolledBack {
		t.Fatalf("RollbackSkillProposal = %+v, removed=%v, err=%v", rolled, removed, err)
	}
	if restored.Body != "Write short sentences." || restored.Enabled {
		t.Fatalf("restored v1 skill = %+v", restored)
	}
}

func TestDeletingSessionWithdrawsPendingSkillProposals(t *testing.T) {
	ctx := context.Background()
	repo, _ := newSkillProposalRepo(t)
	sess, err := repo.CreateSession(ctx, "Transient")
	if err != nil {
		t.Fatal(err)
	}
	prop, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:            SkillProposalKindCandidate,
		SkillID:         "writing/transient",
		SkillMD:         "---\nname: Transient\ndescription: Temporary draft\nrequires: []\n---\nBody.\n",
		SourceSessionID: sess.SessionID,
		Rationale:       "Temporary draft",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.BeginSessionDeletion(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	after, err := repo.GetSkillProposal(ctx, prop.ProposalID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != SkillProposalStatusWithdrawn {
		t.Fatalf("proposal status after session deletion = %q, want withdrawn", after.Status)
	}
	staged, _, err := repo.ListStagedSkillImports()
	if err != nil {
		t.Fatal(err)
	}
	if len(staged) != 0 {
		t.Fatalf("withdrawn proposal quarantine files survived session deletion: %+v", staged)
	}
}

func TestSkillProposalsEdgeCasesSyncLimitsAndConcurrency(t *testing.T) {
	ctx := context.Background()
	repo, root := newSkillProposalRepo(t)
	sess, err := repo.CreateSession(ctx, "Edge cases")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		AgentID:   "general_assistant",
		Content:   "Test edge cases",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Reject non-reference path and SKILL.md key inside references.
	for _, badRef := range []string{"SKILL.md", "scripts/run.sh", "notes.txt"} {
		if _, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
			Kind:            SkillProposalKindCandidate,
			SkillID:         "writing/bad-ref",
			SkillMD:         "---\nname: Bad\ndescription: Bad ref\nrequires: []\n---\nBody.\n",
			References:      map[string]string{badRef: "x"},
			SourceSessionID: sess.SessionID,
			Rationale:       "Should reject bad ref path",
		}); !errors.Is(err, skillfiles.ErrSkillInvalidBundle) {
			t.Fatalf("bad reference %q = %v, want ErrSkillInvalidBundle", badRef, err)
		}
	}

	// Oversized CJK regression_examples (>16 KiB UTF-8 JSON) returns ErrSkillProposalInvalidInput (not DB CHECK Internal).
	cjk500 := strings.Repeat("漢", 500)
	bigExamples := make([]SkillRegressionExample, 7)
	for i := range bigExamples {
		bigExamples[i] = SkillRegressionExample{
			Input:            cjk500,
			ExpectedBehavior: cjk500,
			ObservedIssue:    cjk500,
		}
	}
	if _, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:               SkillProposalKindCandidate,
		SkillID:            "writing/huge-cjk",
		SkillMD:            "---\nname: Huge\ndescription: Huge CJK\nrequires: []\n---\nBody.\n",
		SourceSessionID:    sess.SessionID,
		Rationale:          "Big CJK examples",
		RegressionExamples: bigExamples,
	}); !errors.Is(err, ErrSkillProposalInvalidInput) {
		t.Fatalf("oversized CJK examples = %v, want ErrSkillProposalInvalidInput", err)
	}

	// Enforce 3-per-run cap.
	var created []SkillProposal
	for i := range MaxSkillProposalsPerRun {
		p, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
			Kind:             SkillProposalKindCandidate,
			SkillID:          "writing/cap-" + string(rune('a'+i)),
			SkillMD:          "---\nname: Cap\ndescription: Cap skill\nrequires: []\n---\nBody " + string(rune('a'+i)) + ".\n",
			SourceSessionID:  sess.SessionID,
			SourceRunID:      enq.RunID,
			SourceToolCallID: "tc_cap_" + string(rune('a'+i)),
			Rationale:        "Cap test",
		})
		if err != nil {
			t.Fatalf("proposal %d: %v", i, err)
		}
		created = append(created, p)
	}
	if _, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:             SkillProposalKindCandidate,
		SkillID:          "writing/cap-overflow",
		SkillMD:          "---\nname: Overflow\ndescription: Over cap\nrequires: []\n---\nBody.\n",
		SourceSessionID:  sess.SessionID,
		SourceRunID:      enq.RunID,
		SourceToolCallID: "tc_cap_overflow",
		Rationale:        "Over cap",
	}); !errors.Is(err, ErrSkillProposalCapReached) {
		t.Fatalf("4th proposal in same run = %v, want ErrSkillProposalCapReached", err)
	}

	// RejectSkillProposal discards quarantine and prevents subsequent accept.
	rej, err := repo.RejectSkillProposal(ctx, created[0].ProposalID)
	if err != nil || rej.Status != SkillProposalStatusDiscarded {
		t.Fatalf("RejectSkillProposal = %+v, %v", rej, err)
	}
	if _, _, _, _, err := repo.AcceptSkillProposal(ctx, created[0].ProposalID, created[0].BundleHash); !errors.Is(err, ErrSkillProposalNotPending) {
		t.Fatalf("accepting discarded proposal = %v, want ErrSkillProposalNotPending", err)
	}

	// Direct DiscardStagedSkillImport syncs the linked skill_proposals row.
	if err := repo.DiscardStagedSkillImport(ctx, created[1].ImportID); err != nil {
		t.Fatalf("DiscardStagedSkillImport: %v", err)
	}
	syncedDiscard, err := repo.GetSkillProposal(ctx, created[1].ProposalID)
	if err != nil || syncedDiscard.Status != SkillProposalStatusDiscarded {
		t.Fatalf("direct discard sync = %+v, %v", syncedDiscard, err)
	}

	// Concurrent ListSkillProposals + AcceptSkillProposal must never deadlock (Issue 1).
	done := make(chan error, 1)
	go func() {
		for range 15 {
			if _, listErr := repo.ListSkillProposals(ctx, "", ""); listErr != nil {
				done <- listErr
				return
			}
		}
		done <- nil
	}()
	accepted, _, rbID, _, err := repo.AcceptSkillProposal(ctx, created[2].ProposalID, created[2].BundleHash)
	if err != nil {
		t.Fatalf("concurrent AcceptSkillProposal: %v", err)
	}
	if listErr := <-done; listErr != nil {
		t.Fatalf("concurrent ListSkillProposals: %v", listErr)
	}

	// Pruning the rollback directory clears RollbackID from ListSkillProposals/GetSkillProposal (Issue 9).
	if err := os.RemoveAll(filepath.Join(root, skillfiles.QuarantineDirName, "rollbacks", rbID)); err != nil {
		t.Fatal(err)
	}
	afterPrune, err := repo.GetSkillProposal(ctx, accepted.ProposalID)
	if err != nil || afterPrune.RollbackID != "" {
		t.Fatalf("expected pruned RollbackID to be cleared, got %q (err=%v)", afterPrune.RollbackID, err)
	}

	// Idempotent install against an already-installed identical bundle resolves the proposal (Issue 5).
	pDup, _, err := repo.CreateSkillProposal(ctx, CreateSkillProposalInput{
		Kind:            SkillProposalKindCandidate,
		SkillID:         "writing/idem-test",
		SkillMD:         "---\nname: Idem\ndescription: Same bytes\nrequires: []\n---\nSame body.\n",
		SourceSessionID: sess.SessionID,
		Rationale:       "Idem test",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Manually install identical bytes before accepting the proposal.
	idemDir := filepath.Join(root, "writing", "idem-test")
	if err := os.MkdirAll(idemDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(idemDir, "SKILL.md"), []byte("---\nname: Idem\ndescription: Same bytes\nrequires: []\n---\nSame body.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	idemAcc, _, _, _, err := repo.AcceptSkillProposal(ctx, pDup.ProposalID, pDup.BundleHash)
	if err != nil || idemAcc.Status != SkillProposalStatusInstalled {
		t.Fatalf("idempotent AcceptSkillProposal = %+v, %v", idemAcc, err)
	}
}
