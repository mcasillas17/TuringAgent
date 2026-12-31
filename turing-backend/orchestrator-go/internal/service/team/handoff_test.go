package team

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeArtifactCopier struct {
	requests []ArtifactCopyRequest
	cleanups []string
	err      error
	onCopy   func(ArtifactCopyRequest)
}

func (f *fakeArtifactCopier) CopySessionArtifacts(_ context.Context, req ArtifactCopyRequest) error {
	f.requests = append(f.requests, req)
	if f.onCopy != nil {
		f.onCopy(req)
	}
	return f.err
}

func (f *fakeArtifactCopier) CleanupSessionArtifacts(_ context.Context, sessionID string, _ int64) error {
	f.cleanups = append(f.cleanups, sessionID)
	return nil
}

func (h *harness) seedParentArtifact(t *testing.T, runID, logicalPath string) string {
	t.Helper()
	ctx := context.Background()
	sessionID, err := h.repo.ParentSessionForRun(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	physical := repository.OwnedSandboxPath(sessionID, runID, logicalPath)
	reserved, _, err := h.repo.ReserveSandboxArtifact(ctx, repository.ReserveSandboxArtifactInput{
		SessionID: sessionID, RunID: runID, LogicalPath: logicalPath, PhysicalPath: physical, DeletionGeneration: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.FinalizeSandboxArtifact(ctx, repository.FinalizeSandboxArtifactInput{
		ArtifactID: reserved.ArtifactID, SessionID: sessionID, RunID: runID, LogicalPath: logicalPath,
	}); err != nil {
		t.Fatal(err)
	}
	return physical
}

func TestCallTeamToolHandoffFilesAndIncludeUserMessage(t *testing.T) {
	h := newHarness(t)
	copier := &fakeArtifactCopier{}
	h.server.SetArtifactCopier(copier)
	d := h.delegatingRun(t, "safe")
	sourcePhysical := h.seedParentArtifact(t, d.runID, "notes/draft.md")

	resp, err := h.delegate(d, "call-handoff-1", "", map[string]any{
		"agent":                "research",
		"task":                 "Review the draft",
		"context":              "Focus on the 2024 metrics.",
		"files":                []any{"notes/draft.md"},
		"include_user_message": true,
	})
	if err != nil {
		t.Fatalf("CallTeamTool: %v", err)
	}
	delegationID := resp.GetResult().AsMap()["delegation_id"].(string)
	if len(copier.requests) != 1 || len(copier.requests[0].Files) != 1 {
		t.Fatalf("copier requests = %+v, want 1 file copy", copier.requests)
	}
	req := copier.requests[0]
	if req.Files[0].LogicalPath != "notes/draft.md" || req.Files[0].SourcePhysicalPath != sourcePhysical {
		t.Fatalf("copied file spec = %+v", req.Files[0])
	}

	view, err := h.repo.GetDelegation(context.Background(), delegationID)
	if err != nil {
		t.Fatal(err)
	}
	messages, err := h.repo.ListMessages(context.Background(), view.ChildSessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	brief := messages[0].Content
	if !strings.Contains(brief, "Files (read-only copies from Turing's workspace):\n- notes/draft.md") {
		t.Fatalf("brief missing handed-off file listing: %q", brief)
	}
	if !strings.Contains(brief, "BEGIN TURING_RETRIEVED_OWNER_REQUEST_") {
		t.Fatalf("brief missing OWNER_REQUEST frame: %q", brief)
	}
	artifacts, err := h.repo.SessionSandboxArtifacts(context.Background(), view.ChildSessionID)
	if err != nil || len(artifacts) != 1 || artifacts[0].State != repository.SandboxArtifactStateReady {
		t.Fatalf("child artifacts = %+v, %v; want 1 ready row", artifacts, err)
	}
}

func TestCallTeamToolRejectsInvalidHandoffArgumentsBeforeSpendingApproval(t *testing.T) {
	h := newHarness(t)
	h.server.SetArtifactCopier(&fakeArtifactCopier{})
	d := h.delegatingRun(t, "approval_required")
	h.seedParentArtifact(t, d.runID, "draft.md")

	invalidCases := map[string]map[string]any{
		"non-bool include_user_message": {"agent": "research", "task": "t", "include_user_message": "yes"},
		"non-array files":               {"agent": "research", "task": "t", "files": "draft.md"},
		"too many files":                {"agent": "research", "task": "t", "files": []any{"a", "b", "c", "d", "e", "f", "g", "h", "i"}},
		"traversal path":                {"agent": "research", "task": "t", "files": []any{"../secret.txt"}},
		"absolute path":                 {"agent": "research", "task": "t", "files": []any{"/etc/passwd"}},
		"sessions path":                 {"agent": "research", "task": "t", "files": []any{"Sessions/other/runs/r/files/a.txt"}},
		"staging prefix":                {"agent": "research", "task": "t", "files": []any{".turing-create-abc"}},
		"duplicate case-folded paths":   {"agent": "research", "task": "t", "files": []any{"draft.md", "DRAFT.md"}},
		"missing parent artifact":       {"agent": "research", "task": "t", "files": []any{"not-created.md"}},
	}
	for name, args := range invalidCases {
		t.Run(name, func(t *testing.T) {
			if _, err := h.delegate(d, "call-"+name, "appr-1", args); err == nil {
				t.Fatalf("accepted %s", name)
			}
			if len(d.approvals.calls) != 0 {
				t.Fatalf("%s spent an approval before refusing", name)
			}
		})
	}
}

func TestCallTeamToolRefusesFileHandoffForSpecialistWithoutFileToolOrDisabledPolicy(t *testing.T) {
	t.Run("specialist without files tool", func(t *testing.T) {
		h := newHarness(t)
		h.server.SetArtifactCopier(&fakeArtifactCopier{})
		noFilesFrontmatter := "name: Clock\nemoji: \"⏱️\"\ndescription: Time only\ntools:\n  - system.time\n"
		d := h.delegatingRunAs(t, "approval_required", noFilesFrontmatter)
		h.seedParentArtifact(t, d.runID, "draft.md")

		_, err := h.delegate(d, "call-no-files", "appr-1", map[string]any{
			"agent": "research", "task": "check draft", "files": []any{"draft.md"},
		})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("err = %v, want FailedPrecondition", err)
		}
		if len(d.approvals.calls) != 0 {
			t.Fatal("spent approval when specialist lacked file-reading tool")
		}
	})

	t.Run("files.read disabled by policy", func(t *testing.T) {
		h := newHarness(t)
		h.server.SetArtifactCopier(&fakeArtifactCopier{})
		d := h.delegatingRun(t, "approval_required")
		h.seedParentArtifact(t, d.runID, "draft.md")
		if err := h.repo.SetToolPolicyByName(context.Background(), "files", "files.read", "disabled"); err != nil {
			t.Fatal(err)
		}

		_, err := h.delegate(d, "call-disabled-read", "appr-1", map[string]any{
			"agent": "research", "task": "check draft", "files": []any{"draft.md"},
		})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("err = %v, want FailedPrecondition", err)
		}
	})
}

func TestCallTeamToolFailsChildAndKeepsManifestOnCopyError(t *testing.T) {
	h := newHarness(t)
	h.server.SetArtifactCopier(&fakeArtifactCopier{err: errors.New("mcp-files unavailable")})
	d := h.delegatingRun(t, "safe")
	h.seedParentArtifact(t, d.runID, "draft.md")

	_, err := h.delegate(d, "call-copy-err", "", map[string]any{
		"agent": "research", "task": "read draft", "files": []any{"draft.md"},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("err = %v, want FailedPrecondition", err)
	}
	existing, found, err := h.repo.DelegationForToolCall(context.Background(), d.runID, "call-copy-err")
	if err != nil || !found {
		t.Fatalf("DelegationForToolCall = %+v, %v, %v", existing, found, err)
	}
	if existing.State != "failed" || existing.HandoffState != repository.DelegationHandoffStateFailed {
		t.Fatalf("delegation after copy error = state %q handoff %q, want failed/failed", existing.State, existing.HandoffState)
	}
	artifacts, err := h.repo.SessionSandboxArtifacts(context.Background(), existing.ChildSessionID)
	if err != nil || len(artifacts) != 1 {
		t.Fatalf("child manifest rows = %+v, %v; want reservation preserved for cleanup", artifacts, err)
	}
	// Replay of failed handoff returns FailedPrecondition consistently.
	if _, err := h.delegate(d, "call-copy-err", "", map[string]any{
		"agent": "research", "task": "read draft", "files": []any{"draft.md"},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("replay err = %v, want FailedPrecondition", err)
	}
}

func TestCallTeamToolReplayFinishesInterruptedPendingHandoff(t *testing.T) {
	h := newHarness(t)
	copier := &fakeArtifactCopier{}
	h.server.SetArtifactCopier(copier)
	d := h.delegatingRun(t, "approval_required")
	h.seedParentArtifact(t, d.runID, "draft.md")

	args := map[string]any{"agent": "research", "task": "check draft", "files": []any{"draft.md"}}
	if _, err := h.delegate(d, "call-replay-pending", "appr-1", args); err != nil {
		t.Fatalf("initial CallTeamTool: %v", err)
	}
	existing, found, err := h.repo.DelegationForToolCall(context.Background(), d.runID, "call-replay-pending")
	if err != nil || !found {
		t.Fatalf("DelegationForToolCall = %+v, %v, %v", existing, found, err)
	}
	// Simulate crash before CompleteDelegationHandoff ran.
	if _, err := h.database.ExecContext(context.Background(), `UPDATE delegations SET handoff_state = 'pending' WHERE id = ?`, existing.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.database.ExecContext(context.Background(), `UPDATE sandbox_artifacts SET state = 'writing', finalized_at = NULL WHERE session_id = ?`, existing.ChildSessionID); err != nil {
		t.Fatal(err)
	}
	copier.requests = nil
	approvalsBefore := len(d.approvals.calls)

	if _, err := h.delegate(d, "call-replay-pending", "appr-1", args); err != nil {
		t.Fatalf("replay CallTeamTool: %v", err)
	}
	if len(d.approvals.calls) != approvalsBefore {
		t.Fatal("replay spent approval again")
	}
	if len(copier.requests) != 1 {
		t.Fatalf("replay copier calls = %d, want 1 idempotent recovery copy", len(copier.requests))
	}
	reloaded, _, err := h.repo.DelegationForToolCall(context.Background(), d.runID, "call-replay-pending")
	if err != nil || reloaded.HandoffState != repository.DelegationHandoffStateReady {
		t.Fatalf("reloaded handoff_state = %q, %v; want ready", reloaded.HandoffState, err)
	}
}

func TestPrepareContinuationArtifactsCopiesAndFinalizesChildOutputs(t *testing.T) {
	h := newHarness(t)
	copier := &fakeArtifactCopier{}
	h.server.SetArtifactCopier(copier)
	d := h.delegatingRun(t, "safe")
	h.seedParentArtifact(t, d.runID, "draft.md")

	resp, err := h.delegate(d, "call-child-out", "", map[string]any{
		"agent": "research", "task": "write report", "files": []any{"draft.md"},
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID := resp.GetResult().AsMap()["delegation_id"].(string)
	view, err := h.repo.GetDelegation(context.Background(), delegationID)
	if err != nil {
		t.Fatal(err)
	}
	// Complete parent, claim child, seed a child-authored output file, complete child -> join queues continuation.
	ctx := context.Background()
	parentRun, err := h.repo.GetRun(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	parentState, err := h.repo.GetRunState(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: d.runID, AssistantMessageID: parentRun.AssistantMessageID,
		Content: "Delegated.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	childClaim, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "team-worker-child", 0, 1e12,
		&repository.WorkerRoutingCapabilities{
			Models:              []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
			Tools:               builtinTools,
			MaxConcurrentRuns:   1,
			TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || childClaim.RunID != view.ChildRunID {
		t.Fatalf("claim child = %+v, %v; want %s", childClaim, err, view.ChildRunID)
	}
	h.seedParentArtifact(t, childClaim.RunID, "report.md")
	childRun, err := h.repo.GetRun(ctx, view.ChildRunID)
	if err != nil {
		t.Fatal(err)
	}
	childState, err := h.repo.GetRunState(ctx, view.ChildRunID)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: view.ChildRunID, AssistantMessageID: childRun.AssistantMessageID,
		Content: "Report written.", ExpectedStateVersion: childState.StateVersion,
	})
	if err != nil || joined.ContinuationRunID == "" {
		t.Fatalf("CompleteRunCanonical(child) = %+v, %v", joined, err)
	}

	copier.requests = nil
	if err := h.server.PrepareContinuationArtifacts(ctx, repository.Job{
		SessionID:      view.ParentSessionID,
		RunID:          joined.ContinuationRunID,
		ContinuesRunID: d.runID,
	}); err != nil {
		t.Fatalf("PrepareContinuationArtifacts: %v", err)
	}
	if len(copier.requests) != 1 || len(copier.requests[0].Files) != 1 {
		t.Fatalf("return copier requests = %+v, want 1 copy", copier.requests)
	}
	file := copier.requests[0].Files[0]
	if file.LogicalPath != "report.md" || file.TargetLogicalPath != "delegations/"+delegationID+"/report.md" {
		t.Fatalf("return copy file = %+v", file)
	}
	parentArtifacts, err := h.repo.SessionSandboxArtifacts(ctx, view.ParentSessionID)
	if err != nil {
		t.Fatal(err)
	}
	foundReady := false
	for _, art := range parentArtifacts {
		if art.RunID == joined.ContinuationRunID && art.State == repository.SandboxArtifactStateReady &&
			art.Policy == repository.SandboxArtifactPolicyDeleteOnSessionDelete {
			foundReady = true
		}
	}
	if !foundReady {
		t.Fatalf("parent continuation artifact not finalized ready: %+v", parentArtifacts)
	}
}

// Issue 3: Concurrent session deletion during either parent->child or
// child->parent artifact copy triggers immediate post-copy namespace cleanup
// so no files can survive withdrawal.
func TestDeletionDuringArtifactCopyTriggersImmediateCleanupBackstop(t *testing.T) {
	t.Run("parent to child deletion race", func(t *testing.T) {
		h := newHarness(t)
		d := h.delegatingRun(t, "safe")
		h.seedParentArtifact(t, d.runID, "draft.md")

		copier := &fakeArtifactCopier{}
		copier.onCopy = func(req ArtifactCopyRequest) {
			if _, err := h.repo.BeginDelegationSessionDeletion(context.Background(), req.TargetSessionID); err != nil {
				t.Errorf("BeginDelegationSessionDeletion: %v", err)
			}
		}
		h.server.SetArtifactCopier(copier)

		_, err := h.delegate(d, "call-race-p2c", "", map[string]any{
			"agent": "research", "task": "check draft", "files": []any{"draft.md"},
		})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("err = %v, want FailedPrecondition", err)
		}
		if len(copier.cleanups) != 1 || copier.cleanups[0] != copier.requests[0].TargetSessionID {
			t.Fatalf("cleanup backstop calls = %v, want [%s]", copier.cleanups, copier.requests[0].TargetSessionID)
		}
	})

	t.Run("child to parent deletion race", func(t *testing.T) {
		h := newHarness(t)
		ctx := context.Background()
		copier := &fakeArtifactCopier{}
		h.server.SetArtifactCopier(copier)
		d := h.delegatingRun(t, "safe")

		resp, err := h.delegate(d, "call-race-c2p", "", map[string]any{
			"agent": "research", "task": "write report",
		})
		if err != nil {
			t.Fatal(err)
		}
		delegationID := resp.GetResult().AsMap()["delegation_id"].(string)
		view, err := h.repo.GetDelegation(ctx, delegationID)
		if err != nil {
			t.Fatal(err)
		}
		parentRun, _ := h.repo.GetRun(ctx, d.runID)
		parentState, _ := h.repo.GetRunState(ctx, d.runID)
		if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
			RunID: d.runID, AssistantMessageID: parentRun.AssistantMessageID,
			Content: "Delegated.", ExpectedStateVersion: parentState.StateVersion,
		}); err != nil {
			t.Fatal(err)
		}
		childClaim, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "team-worker-race", 0, 1e12,
			&repository.WorkerRoutingCapabilities{
				Models: []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
				Tools:  builtinTools, MaxConcurrentRuns: 1, TeamProtocolVersion: 1,
			}, func(repository.RoutingRequirements) bool { return true })
		if err != nil || childClaim.RunID != view.ChildRunID {
			t.Fatalf("claim child = %+v, %v", childClaim, err)
		}
		h.seedParentArtifact(t, childClaim.RunID, "report.md")
		childRun, _ := h.repo.GetRun(ctx, view.ChildRunID)
		childState, _ := h.repo.GetRunState(ctx, view.ChildRunID)
		joined, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
			RunID: view.ChildRunID, AssistantMessageID: childRun.AssistantMessageID,
			Content: "Done.", ExpectedStateVersion: childState.StateVersion,
		})
		if err != nil || joined.ContinuationRunID == "" {
			t.Fatalf("join = %+v, %v", joined, err)
		}

		// Delete parent mid-copy during PrepareContinuationArtifacts.
		copier.requests = nil
		copier.cleanups = nil
		copier.onCopy = func(req ArtifactCopyRequest) {
			if _, delErr := h.repo.BeginSessionDeletion(ctx, req.TargetSessionID); delErr != nil {
				t.Errorf("BeginSessionDeletion: %v", delErr)
			}
		}
		err = h.server.PrepareContinuationArtifacts(ctx, repository.Job{
			SessionID: view.ParentSessionID, RunID: joined.ContinuationRunID, ContinuesRunID: d.runID,
		})
		if !errors.Is(err, repository.ErrSessionDeleting) {
			t.Fatalf("PrepareContinuationArtifacts during deletion = %v, want ErrSessionDeleting", err)
		}
		if len(copier.cleanups) != 1 || copier.cleanups[0] != view.ParentSessionID {
			t.Fatalf("parent cleanup backstop calls = %v, want [%s]", copier.cleanups, view.ParentSessionID)
		}
	})
}
