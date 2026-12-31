package repository

import (
	"context"
	"errors"
	"path"
	"strings"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func claimWithTeamWorker(t *testing.T, repo *Repository, workerID string) (Job, error) {
	t.Helper()
	return repo.ClaimNextCompatibleJobWithLimit(
		context.Background(),
		"general_assistant",
		workerID,
		0,
		time.Hour,
		&WorkerRoutingCapabilities{
			Models:              []RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 8192}},
			Tools:               []string{"files/files.read", "files/files.create"},
			MaxConcurrentRuns:   1,
			TeamProtocolVersion: 1,
		},
		func(RoutingRequirements) bool { return true },
	)
}

func seedParentOwnedArtifact(t *testing.T, repo *Repository, sessionID, runID, logicalPath string) SandboxArtifact {
	t.Helper()
	ctx := context.Background()
	physical := OwnedSandboxPath(sessionID, runID, logicalPath)
	reserved, _, err := repo.ReserveSandboxArtifact(ctx, ReserveSandboxArtifactInput{
		SessionID:          sessionID,
		RunID:              runID,
		LogicalPath:        logicalPath,
		PhysicalPath:       physical,
		DeletionGeneration: 0,
	})
	if err != nil {
		t.Fatalf("ReserveSandboxArtifact(%s): %v", logicalPath, err)
	}
	finalized, err := repo.FinalizeSandboxArtifact(ctx, FinalizeSandboxArtifactInput{
		ArtifactID:  reserved.ArtifactID,
		SessionID:   sessionID,
		RunID:       runID,
		LogicalPath: logicalPath,
	})
	if err != nil {
		t.Fatalf("FinalizeSandboxArtifact(%s): %v", logicalPath, err)
	}
	return finalized
}

// F24: IncludeUserMessage attaches the owner's own triggering chat message as
// a separate bounded OWNER_REQUEST frame below DELEGATION_BRIEF.
func TestCreateDelegationIncludeUserMessageFramesOwnerTriggerOnly(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	ownerWords := "Tidy the draft but keep my warm, direct tone and cite only 2024 figures."
	parent := enqueueAndClaimParent(t, repo, ownerWords)

	brief, err := backendegress.FrameDelegationBrief("Review draft.md", "Check citations")
	if err != nil {
		t.Fatal(err)
	}
	withOwner, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-with-owner",
		ArgsHash:            "sha256:with-owner",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Work carefully."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read"},
		Brief:               brief,
		Task:                "Review draft.md",
		IncludeUserMessage:  true,
	})
	if err != nil {
		t.Fatalf("CreateDelegation(with owner): %v", err)
	}

	messages, err := repo.ListMessages(ctx, withOwner.Delegation.ChildSessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	gotBrief := messages[0].Content
	if !strings.Contains(gotBrief, "BEGIN TURING_RETRIEVED_DELEGATION_BRIEF_") {
		t.Fatalf("brief missing DELEGATION_BRIEF frame: %q", gotBrief)
	}
	if !strings.Contains(gotBrief, "BEGIN TURING_RETRIEVED_OWNER_REQUEST_") || !strings.Contains(gotBrief, ownerWords) {
		t.Fatalf("brief missing OWNER_REQUEST frame with owner words: %q", gotBrief)
	}
	if strings.Index(gotBrief, "TURING_RETRIEVED_OWNER_REQUEST_") < strings.Index(gotBrief, "END TURING_RETRIEVED_DELEGATION_BRIEF_") {
		t.Fatalf("OWNER_REQUEST must appear as a separate frame below DELEGATION_BRIEF: %q", gotBrief)
	}

	// Default (IncludeUserMessage: false) omits OWNER_REQUEST.
	withoutOwner, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-without-owner",
		ArgsHash:            "sha256:without-owner",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Work carefully."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read"},
		Brief:               brief,
		Task:                "Review draft.md",
		IncludeUserMessage:  false,
	})
	if err != nil {
		t.Fatalf("CreateDelegation(without owner): %v", err)
	}
	messages2, err := repo.ListMessages(ctx, withoutOwner.Delegation.ChildSessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(messages2[0].Content, "OWNER_REQUEST") {
		t.Fatalf("brief unexpectedly contained OWNER_REQUEST when IncludeUserMessage is false")
	}
}

// F24 provenance fence: a continuation run or an unattended automation run
// never exposes its anchor (nor searches earlier messages) as OWNER_REQUEST.
func TestParentOwnerTriggerMessageExcludesNonOwnerAnchors(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	parent := enqueueAndClaimParent(t, repo, "Owner wrote this earlier.")

	// Simulate an unattended job flag on parent: must be rejected.
	if _, err := repo.db.ExecContext(ctx, `UPDATE jobs SET unattended = 1 WHERE run_id = ?`, parent.RunID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := parentOwnerTriggerMessageTx(ctx, repo.db, parent.RunID); err != nil || ok {
		t.Fatalf("unattended run admitted as owner trigger: ok=%v err=%v", ok, err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE jobs SET unattended = 0 WHERE run_id = ?`, parent.RunID); err != nil {
		t.Fatal(err)
	}

	// Simulate a non-text anchor content_type (e.g. watch_event / delegation_brief): must be rejected.
	if _, err := repo.db.ExecContext(ctx, `UPDATE messages SET content_type = 'watch_event' WHERE id = ?`, parent.UserMessageID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := parentOwnerTriggerMessageTx(ctx, repo.db, parent.RunID); err != nil || ok {
		t.Fatalf("watch_event anchor admitted as owner trigger: ok=%v err=%v", ok, err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE messages SET content_type = 'text' WHERE id = ?`, parent.UserMessageID); err != nil {
		t.Fatal(err)
	}

	// Simulate a continuation run: must be rejected even though an earlier owner message exists in the session.
	contAnchor, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	anchor, err := insertSessionAnchorTx(ctx, contAnchor, parent.SessionID, "run_cont_check", "system", backendegress.DelegationResultsContentType, "specialist output")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := insertQueuedRunTx(ctx, contAnchor, queuedRun{
		runID: "run_cont_check", sessionID: parent.SessionID, anchor: anchor, continuesRunID: parent.RunID,
		modelProvider: "ollama", model: "qwen2.5:7b", payload: map[string]any{"userText": "framed"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := contAnchor.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := parentOwnerTriggerMessageTx(ctx, repo.db, "run_cont_check"); err != nil || ok {
		t.Fatalf("continuation run admitted as owner trigger: ok=%v err=%v", ok, err)
	}
}

// Parent -> child artifact handoff reserves child manifest rows atomically,
// fences claim until CompleteDelegationHandoff, and handles FailDelegationHandoff
// cleanly without losing manifest tracking.
func TestDelegationArtifactHandoffClaimFenceAndLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	parent := enqueueAndClaimParent(t, repo, "Check my draft")
	seedParentOwnedArtifact(t, repo, parent.SessionID, parent.RunID, "notes/draft.md")

	brief, err := backendegress.FrameDelegationBriefWithFiles("Inspect draft", "", []string{"notes/draft.md"})
	if err != nil {
		t.Fatal(err)
	}
	// Missing file is rejected before creating anything.
	if _, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-missing",
		ArgsHash:            "sha256:missing",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Read."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read"},
		Brief:               brief,
		Task:                "Inspect draft",
		HandoffFiles:        []string{"notes/does-not-exist.md"},
	}); !errors.Is(err, ErrDelegationHandoffArtifactNotFound) {
		t.Fatalf("CreateDelegation(missing file) = %v, want ErrDelegationHandoffArtifactNotFound", err)
	}

	// Valid handoff reserves child artifact and holds child claim at pending.
	created, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-handoff",
		ArgsHash:            "sha256:handoff",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Read."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read"},
		Brief:               brief,
		Task:                "Inspect draft",
		HandoffFiles:        []string{"notes/draft.md"},
	})
	if err != nil {
		t.Fatalf("CreateDelegation(handoff): %v", err)
	}
	if created.Delegation.HandoffState != DelegationHandoffStatePending || len(created.HandoffCopies) != 1 {
		t.Fatalf("created handoff = state %q copies %+v", created.Delegation.HandoffState, created.HandoffCopies)
	}

	// While handoff_state is pending, no worker may claim the child.
	if claimed, err := claimWithTeamWorker(t, repo, "worker-blocked"); err != nil || claimed.JobID != "" {
		t.Fatalf("claim while handoff pending = %+v, %v; want nothing claimed", claimed, err)
	}

	// Child manifest already has a durable 'writing' reservation with delete_on_session_delete.
	artifacts, err := repo.SessionSandboxArtifacts(ctx, created.Delegation.ChildSessionID)
	if err != nil || len(artifacts) != 1 || artifacts[0].State != SandboxArtifactStateWriting ||
		artifacts[0].Policy != SandboxArtifactPolicyDeleteOnSessionDelete {
		t.Fatalf("child artifacts before complete = %+v, %v", artifacts, err)
	}

	// CompleteDelegationHandoff finalizes the manifest row and opens the claim fence.
	if err := repo.CompleteDelegationHandoff(ctx, created.Delegation.ID, created.Delegation.ChildSessionID,
		created.Delegation.ChildRunID, []string{created.HandoffCopies[0].ArtifactID}); err != nil {
		t.Fatalf("CompleteDelegationHandoff: %v", err)
	}
	artifacts, err = repo.SessionSandboxArtifacts(ctx, created.Delegation.ChildSessionID)
	if err != nil || len(artifacts) != 1 || artifacts[0].State != SandboxArtifactStateReady {
		t.Fatalf("child artifacts after complete = %+v, %v", artifacts, err)
	}
	claimed, err := claimWithTeamWorker(t, repo, "worker-ready")
	if err != nil || claimed.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim after complete = %+v, %v; want child %s", claimed, err, created.Delegation.ChildRunID)
	}

	// A second delegation whose handoff fails transitions child to failed and retains its manifest reservation.
	created2, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-handoff-fail",
		ArgsHash:            "sha256:handoff-fail",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Read."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read"},
		Brief:               brief,
		Task:                "Inspect draft again",
		HandoffFiles:        []string{"notes/draft.md"},
	})
	if err != nil {
		t.Fatal(err)
	}
	failRes, err := repo.FailDelegationHandoff(ctx, created2.Delegation.ID, created2.Delegation.ChildRunID)
	if err != nil {
		t.Fatalf("FailDelegationHandoff: %v", err)
	}
	if failRes.State.Lifecycle != lifecycleFailed {
		t.Fatalf("failed child lifecycle = %q, want failed", failRes.State.Lifecycle)
	}
	retained, err := repo.SessionSandboxArtifacts(ctx, created2.Delegation.ChildSessionID)
	if err != nil || len(retained) != 1 || retained[0].Policy != SandboxArtifactPolicyDeleteOnSessionDelete {
		t.Fatalf("failed handoff must keep manifest reservation for deletion, got %+v, %v", retained, err)
	}
}

// Child -> parent return handoff promotes only child-authored files (never
// echoing back parent handoffs), and joined specialist findings are discoverable
// by cross-session SearchMessages until the parent chat is deleted.
func TestJoinPromotesChildAuthoredArtifactsAndSupportsCrossSessionRecallWithWithdrawal(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	parent := enqueueAndClaimParent(t, repo, "Audit 2024 figures")
	seedParentOwnedArtifact(t, repo, parent.SessionID, parent.RunID, "draft.md")

	brief, err := backendegress.FrameDelegationBriefWithFiles("Audit draft", "", []string{"draft.md"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID:         parent.RunID,
		AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID:          "call-return",
		ArgsHash:            "sha256:return",
		Policy:              "safe",
		MaxPerRun:           3,
		Profile:             AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Read."},
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		SelectedTools:       []string{"files/files.read", "files/files.create"},
		Brief:               brief,
		Task:                "Audit draft",
		HandoffFiles:        []string{"draft.md"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteDelegationHandoff(ctx, created.Delegation.ID, created.Delegation.ChildSessionID,
		created.Delegation.ChildRunID, []string{created.HandoffCopies[0].ArtifactID}); err != nil {
		t.Fatal(err)
	}
	// Parent finishes its turn first.
	parentState, err := repo.GetRunState(ctx, parent.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: parent.RunID, AssistantMessageID: parent.AssistantMessageID,
		Content: "Asked Research to audit.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}

	// Child claims, writes a new file 'audit-report.md', and completes with a unique finding token.
	childJob, err := claimWithTeamWorker(t, repo, "worker-child")
	if err != nil || childJob.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim child = %+v, %v", childJob, err)
	}
	seedParentOwnedArtifact(t, repo, created.Delegation.ChildSessionID, created.Delegation.ChildRunID, "audit-report.md")
	childState, err := repo.GetRunState(ctx, childJob.RunID)
	if err != nil {
		t.Fatal(err)
	}
	childDone, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: childJob.RunID, AssistantMessageID: childJob.AssistantMessageID,
		Content: "Specialist finding: quartzbeacon42 confirmed in 2024 ledger.", ExpectedStateVersion: childState.StateVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	if childDone.ContinuationRunID == "" {
		t.Fatal("expected join to queue continuation run")
	}

	// ContinuationReturnHandoffs discovers audit-report.md (NOT draft.md) and reserves it on the parent continuation.
	contJob, err := claimWithTeamWorker(t, repo, "worker-cont")
	if err != nil || contJob.RunID != childDone.ContinuationRunID || contJob.ContinuesRunID != parent.RunID {
		t.Fatalf("claim continuation = %+v, %v; want run %s continues %s", contJob, err, childDone.ContinuationRunID, parent.RunID)
	}
	returns, _, err := repo.ContinuationReturnHandoffs(ctx, contJob.SessionID, contJob.RunID, contJob.ContinuesRunID)
	if err != nil {
		t.Fatalf("ContinuationReturnHandoffs: %v", err)
	}
	wantTarget := path.Join(backendegress.DelegationReturnDirPrefix, created.Delegation.ID, "audit-report.md")
	if len(returns) != 1 || returns[0].LogicalPath != "audit-report.md" || returns[0].TargetLogicalPath != wantTarget {
		t.Fatalf("returns = %+v, want one copy for audit-report.md -> %s", returns, wantTarget)
	}
	if !strings.Contains(contJob.UserText, wantTarget) {
		t.Fatalf("continuation brief missing promoted return path %q: %q", wantTarget, contJob.UserText)
	}

	// Cross-session recall search from a future chat discovers the joined delegation_results row in Chat A,
	// never the hidden child delegation session, and withdraws immediately on parent deletion.
	futureChat, err := repo.CreateSession(ctx, "Future chat")
	if err != nil {
		t.Fatal(err)
	}
	hits, err := repo.SearchMessages(ctx, "", futureChat.SessionID, "quartzbeacon42", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].SessionID != parent.SessionID || hits[0].Role != "system" ||
		hits[0].ContentType != backendegress.DelegationResultsContentType {
		t.Fatalf("cross-session SearchMessages hits = %+v, want 1 delegation_results row from parent chat %s", hits, parent.SessionID)
	}
	if _, err := repo.BeginSessionDeletion(ctx, parent.SessionID); err != nil {
		t.Fatal(err)
	}
	afterDelete, err := repo.SearchMessages(ctx, "", futureChat.SessionID, "quartzbeacon42", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterDelete) != 0 {
		t.Fatalf("SearchMessages returned %d hits after parent deletion began, want 0", len(afterDelete))
	}
}

// Issue 2: FailStalePendingDelegationHandoffs never touches a live running
// parent's pending handoff, and sweeps stranded pending handoffs once the
// parent is no longer actively executing (e.g. after restart/completion).
func TestFailStalePendingDelegationHandoffsRecoversStrandedChildren(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	parent := enqueueAndClaimParent(t, repo, "Check my notes")
	seedParentOwnedArtifact(t, repo, parent.SessionID, parent.RunID, "notes.md")

	brief, err := backendegress.FrameDelegationBriefWithFiles("Read notes", "", []string{"notes.md"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID: parent.RunID, AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID: "call-stale", ArgsHash: "sha256:stale", Policy: "safe", MaxPerRun: 3,
		Profile:       AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Read."},
		ModelProvider: "ollama", Model: "qwen2.5:7b", SelectedTools: []string{"files/files.read"},
		Brief: brief, Task: "Read notes", HandoffFiles: []string{"notes.md"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// While parent is actively running, the sweep must leave the in-flight handoff alone.
	liveBatch, err := repo.FailStalePendingDelegationHandoffs(ctx)
	if err != nil || len(liveBatch.Failed) != 0 {
		t.Fatalf("sweep during active parent = %+v, %v; want nothing failed", liveBatch, err)
	}

	// Once parent finishes (execution_active=0, completed), the stranded pending handoff is swept and triggers join!
	parentState, err := repo.GetRunState(ctx, parent.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: parent.RunID, AssistantMessageID: parent.AssistantMessageID,
		Content: "Asked Research.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}

	staleBatch, err := repo.FailStalePendingDelegationHandoffs(ctx)
	if err != nil {
		t.Fatalf("FailStalePendingDelegationHandoffs: %v", err)
	}
	if len(staleBatch.Failed) != 1 || staleBatch.Failed[0] != created.Delegation.ChildRunID {
		t.Fatalf("staleBatch.Failed = %v, want [%s]", staleBatch.Failed, created.Delegation.ChildRunID)
	}
	if len(staleBatch.ContinuationRunIDs) != 1 {
		t.Fatalf("staleBatch.ContinuationRunIDs = %v, want 1 joined continuation", staleBatch.ContinuationRunIDs)
	}
	reloaded, found, err := repo.DelegationForToolCall(ctx, parent.RunID, "call-stale")
	if err != nil || !found || reloaded.HandoffState != DelegationHandoffStateFailed || reloaded.State != lifecycleFailed {
		t.Fatalf("reloaded delegation = %+v, %v, %v; want failed/failed", reloaded, found, err)
	}
}

// Issue 4: Child return promotion accepts paths within mcp-files' real 4096-byte/64-depth
// bounds, skips case-only collisions, caps at DelegationReturnMaxFiles (4), and
// announces omitted files in the join content instead of dropping them silently.
func TestJoinReturnHandoffHonorsRealBoundsSkipsCaseCollisionsAndReportsOmittedCount(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationTestRepo(t)
	parent := enqueueAndClaimParent(t, repo, "Generate reports")

	brief, err := backendegress.FrameDelegationBrief("Generate reports", "")
	if err != nil {
		t.Fatal(err)
	}
	created, err := repo.CreateDelegation(ctx, CreateDelegationInput{
		ParentRunID: parent.RunID, AssignmentAttemptID: parent.AssignmentAttemptID,
		ToolCallID: "call-many", ArgsHash: "sha256:many", Policy: "safe", MaxPerRun: 3,
		Profile:       AgentProfileSnapshot{ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬", Instructions: "Write."},
		ModelProvider: "ollama", Model: "qwen2.5:7b", SelectedTools: []string{"files/files.create"},
		Brief: brief, Task: "Generate reports",
	})
	if err != nil {
		t.Fatal(err)
	}
	parentState, err := repo.GetRunState(ctx, parent.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: parent.RunID, AssistantMessageID: parent.AssistantMessageID,
		Content: "Delegated.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	childJob, err := claimWithTeamWorker(t, repo, "worker-many")
	if err != nil || childJob.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim child = %+v, %v", childJob, err)
	}

	// Seed 6 files: a 180-byte path (> old 130B ceiling, valid in mcp-files' 4096B ceiling),
	// a case-only collision (Report.md + report.md), and 4 more files (total > DelegationReturnMaxFiles = 4).
	longPath := "nested/" + strings.Repeat("segment-", 22) + "summary.md"
	for _, p := range []string{longPath, "Report.md", "report.md", "extra1.md", "extra2.md", "extra3.md"} {
		seedParentOwnedArtifact(t, repo, created.Delegation.ChildSessionID, created.Delegation.ChildRunID, p)
	}
	childState, err := repo.GetRunState(ctx, childJob.RunID)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
		RunID: childJob.RunID, AssistantMessageID: childJob.AssistantMessageID,
		Content: "Generated 6 files.", ExpectedStateVersion: childState.StateVersion,
	})
	if err != nil || joined.ContinuationRunID == "" {
		t.Fatalf("CompleteRunCanonical = %+v, %v", joined, err)
	}

	contJob, err := claimWithTeamWorker(t, repo, "worker-cont-many")
	if err != nil || contJob.RunID != joined.ContinuationRunID {
		t.Fatalf("claim cont = %+v, %v", contJob, err)
	}
	returns, _, err := repo.ContinuationReturnHandoffs(ctx, contJob.SessionID, contJob.RunID, contJob.ContinuesRunID)
	if err != nil {
		t.Fatalf("ContinuationReturnHandoffs: %v", err)
	}
	if len(returns) != backendegress.DelegationReturnMaxFiles {
		t.Fatalf("promoted count = %d, want %d", len(returns), backendegress.DelegationReturnMaxFiles)
	}
	if returns[0].LogicalPath != longPath {
		t.Fatalf("first promoted path = %q, want long path %q (must fit real 4096B mcp-files bound)", returns[0].LogicalPath, longPath)
	}
	for _, item := range returns {
		if item.LogicalPath == "report.md" {
			t.Fatalf("case-only collision report.md was not skipped: %+v", returns)
		}
	}
	if !strings.Contains(contJob.UserText, "+ 2 additional file(s) not promoted") {
		t.Fatalf("continuation brief missing honest omitted-file count: %q", contJob.UserText)
	}
}

func newDelegationTestRepo(t *testing.T) *Repository {
	t.Helper()
	repo, ctx := newTitleTestRepo(t)
	if err := repo.UpsertTools(ctx, []DiscoveredTool{
		{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "files", ToolName: "files.read", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "files", ToolName: "files.create", SchemaJSON: `{}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
		VALUES ('research', 1, 'rev-1', ?, ?)`, now(), now()); err != nil {
		t.Fatal(err)
	}
	return repo
}

func enqueueAndClaimParent(t *testing.T, repo *Repository, userText string) Job {
	t.Helper()
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Parent chat")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: userText, ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
		TeamRoster: []TeamRosterEntry{{
			ProfileID: "research", Revision: "rev-1", Name: "Research", Emoji: "🔬", Description: "Looks things up",
		}},
		TeamContinuation: TeamContinuation{
			Tools:          []string{"files/files.read"},
			ResultMaxBytes: backendegress.DefaultDelegationResultMaxBytes,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := claimWithTeamWorker(t, repo, "worker-parent-"+enqueued.RunID)
	if err != nil || claimed.RunID != enqueued.RunID {
		t.Fatalf("claim parent = %+v, %v", claimed, err)
	}
	return claimed
}
