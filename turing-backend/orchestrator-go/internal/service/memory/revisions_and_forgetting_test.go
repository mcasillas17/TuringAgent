package memory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPromoteMemoryCandidateWithEditedContentAndInitialRevision(t *testing.T) {
	service, repo, vault, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)
	candidate, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      repository.MemoryCandidateKindBelief,
		Title:     "Coffee",
		Body:      "User drinks espresso.",
	})
	if err != nil {
		t.Fatalf("CreateMemoryCandidate: %v", err)
	}

	// Stale CAS with edited_content is refused.
	if _, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           candidate.CandidateID,
		ExpectedCandidateHash: "sha256:stale",
		EditedContent:         "User drinks cortados.",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale edited promotion = %v, want FailedPrecondition", err)
	}

	promoted, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           candidate.CandidateID,
		ExpectedCandidateHash: candidate.ContentHash,
		EditedContent:         "User drinks oat-milk cortados.",
	})
	if err != nil {
		t.Fatalf("PromoteMemoryCandidate with edited_content: %v", err)
	}
	note := promoted.GetNote()
	if !strings.Contains(note.GetContent(), "User drinks oat-milk cortados.") {
		t.Fatalf("promoted note content = %q, want edited text", note.GetContent())
	}
	if strings.Contains(note.GetContent(), "espresso") {
		t.Fatalf("promoted note still has original prose: %q", note.GetContent())
	}
	if note.GetCurrentRevisionId() == "" || note.GetRevisionCount() != 1 {
		t.Fatalf("promoted note revision metadata = id:%q count:%d, want non-empty id & count 1",
			note.GetCurrentRevisionId(), note.GetRevisionCount())
	}
	if _, err := os.Stat(filepath.Join(vault.Root(), candidate.InboxPath)); !os.IsNotExist(err) {
		t.Fatalf("inbox file still exists after edited promotion: %v", err)
	}

	revs, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{
		NoteId: note.GetNoteId(),
	})
	if err != nil {
		t.Fatalf("ListMemoryNoteRevisions: %v", err)
	}
	if len(revs.GetRevisions()) != 1 {
		t.Fatalf("revision count = %d, want 1", len(revs.GetRevisions()))
	}
	rev := revs.GetRevisions()[0]
	if rev.GetAction() != turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_PROMOTED ||
		rev.GetPostimageHash() != note.GetContentHash() ||
		rev.GetPreimageHash() != "" {
		t.Fatalf("unexpected initial revision: %+v", rev)
	}
}

func TestSupersedeAndRevertMemoryNoteRevisions(t *testing.T) {
	service, repo, _, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)

	candA, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      repository.MemoryCandidateKindBelief,
		Title:     "Primary editor",
		Body:      "User prefers VS Code for Go.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promotedA, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           candA.CandidateID,
		ExpectedCandidateHash: candA.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	noteA := promotedA.GetNote()

	candB, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      repository.MemoryCandidateKindBelief,
		Title:     "Old editor",
		Body:      "User prefers Sublime Text.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promotedB, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           candB.CandidateID,
		ExpectedCandidateHash: candB.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	noteB := promotedB.GetNote()

	// Stale CAS hash on SupersedeMemoryNote is refused.
	if _, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:              noteA.GetNoteId(),
		ExpectedContentHash: "sha256:stale",
		NewContent:          "User prefers Neovim for Go.",
	}); status.Code(err) != codes.Aborted {
		t.Fatalf("stale supersede error = %v, want Aborted", err)
	}

	// Supersede noteA in place AND mark noteB superseded by noteA.
	superseded, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:              noteA.GetNoteId(),
		ExpectedContentHash: noteA.GetContentHash(),
		NewContent:          "User switched to Neovim for Go.",
		Reason:              "updated preference",
		SupersedesNoteId:    noteB.GetNoteId(),
	})
	if err != nil {
		t.Fatalf("SupersedeMemoryNote: %v", err)
	}
	if !strings.Contains(superseded.GetNote().GetContent(), "User switched to Neovim for Go.") {
		t.Fatalf("superseded content = %q", superseded.GetNote().GetContent())
	}
	if superseded.GetRevision().GetRevisionNumber() != 2 ||
		superseded.GetRevision().GetAction() != turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_SUPERSEDED ||
		superseded.GetRevision().GetPreimageHash() != noteA.GetContentHash() ||
		superseded.GetRevision().GetSupersedesNoteId() != noteB.GetNoteId() {
		t.Fatalf("unexpected supersession revision: %+v", superseded.GetRevision())
	}

	// Deterministic current-belief selection: noteB is excluded from search and read.
	hits, err := repo.SearchMemoryNotes(ctx, "Sublime", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("superseded noteB still returned by SearchMemoryNotes: %+v", hits)
	}
	if _, err := repo.ReadMemoryBelief(ctx, noteB.GetNoteId()); err == nil {
		t.Fatal("ReadMemoryBelief succeeded for superseded noteB, want refusal")
	}

	// Search finds the updated Neovim prose and no longer matches VS Code.
	neovimHits, err := repo.SearchMemoryNotes(ctx, "Neovim", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(neovimHits) != 1 || neovimHits[0].NoteID != noteA.GetNoteId() {
		t.Fatalf("SearchMemoryNotes(Neovim) = %+v, want noteA", neovimHits)
	}

	// Revert noteA back to revision 1: appends immutable revision #3 and restores VS Code.
	revsBefore, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{
		NoteId: noteA.GetNoteId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(revsBefore.GetRevisions()) != 2 {
		t.Fatalf("revisions len = %d, want 2", len(revsBefore.GetRevisions()))
	}
	rev1ID := revsBefore.GetRevisions()[1].GetRevisionId()

	reverted, err := service.RevertMemoryNoteRevision(ctx, &turingv1.RevertMemoryNoteRevisionRequest{
		NoteId:              noteA.GetNoteId(),
		TargetRevisionId:    rev1ID,
		ExpectedContentHash: superseded.GetNote().GetContentHash(),
		Reason:              "accidental update",
	})
	if err != nil {
		t.Fatalf("RevertMemoryNoteRevision: %v", err)
	}
	if !strings.Contains(reverted.GetNote().GetContent(), "User prefers VS Code for Go.") {
		t.Fatalf("reverted content = %q, want VS Code", reverted.GetNote().GetContent())
	}
	if reverted.GetRevision().GetRevisionNumber() != 3 ||
		reverted.GetRevision().GetAction() != turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_REVERTED ||
		reverted.GetRevision().GetPostimageHash() != noteA.GetContentHash() {
		t.Fatalf("unexpected revert revision: %+v", reverted.GetRevision())
	}

	// History remained immutable (all 3 revisions present).
	revsAfter, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{
		NoteId: noteA.GetNoteId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(revsAfter.GetRevisions()) != 3 {
		t.Fatalf("revisions after revert = %d, want 3", len(revsAfter.GetRevisions()))
	}
}

func TestDeleteMemoryNoteRemovesVaultFileIndexRevisionsAndScrubsAudit(t *testing.T) {
	service, repo, vault, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)
	cand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      repository.MemoryCandidateKindBelief,
		Title:     "Forgettable secret",
		Body:      "User prefers secretphrase9911.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promoted, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           cand.CandidateID,
		ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	note := promoted.GetNote()

	// Add a sensitivity override on this note to verify it is purged too.
	if _, err := service.SetMemorySensitivityOverride(ctx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
		TargetId:        note.GetNoteId(),
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL,
		Destination:     "api.openai.com",
		Allowed:         true,
	}); err != nil {
		t.Fatal(err)
	}

	// Stale CAS hash is refused.
	if _, err := service.DeleteMemoryNote(ctx, &turingv1.DeleteMemoryNoteRequest{
		NoteId:              note.GetNoteId(),
		ExpectedContentHash: "sha256:stale",
	}); status.Code(err) != codes.Aborted {
		t.Fatalf("stale DeleteMemoryNote = %v, want Aborted", err)
	}

	delResp, err := service.DeleteMemoryNote(ctx, &turingv1.DeleteMemoryNoteRequest{
		NoteId:              note.GetNoteId(),
		ExpectedContentHash: note.GetContentHash(),
	})
	if err != nil || !delResp.GetDeleted() {
		t.Fatalf("DeleteMemoryNote = (%+v, %v), want deleted=true", delResp, err)
	}
	if _, err := os.Stat(filepath.Join(vault.Root(), note.GetPath())); !os.IsNotExist(err) {
		t.Fatalf("deleted belief file still exists: %v", err)
	}

	// Reconcile (simulating restart) must not resurrect the belief.
	if _, err := repo.ReconcileMemoryVault(ctx); err != nil {
		t.Fatal(err)
	}
	hits, err := repo.SearchMemoryNotes(ctx, "secretphrase9911", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("deleted belief still found by SearchMemoryNotes: %+v", hits)
	}
	if _, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{
		NoteId: note.GetNoteId(),
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("ListMemoryNoteRevisions after delete = %v, want NotFound", err)
	}
	overrides, err := service.ListMemorySensitivityOverrides(ctx, &turingv1.ListMemorySensitivityOverridesRequest{
		TargetKind: turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
		TargetId:   note.GetNoteId(),
	})
	if err != nil || len(overrides.GetOverrides()) != 0 {
		t.Fatalf("note overrides after delete = (%+v, %v), want empty", overrides, err)
	}
}

func TestInternalFacetRefusesNewPublicMemoryRPCs(t *testing.T) {
	service, _, _, ctx := newMemoryService(t)
	internal := NewInternalServer(service)

	if _, err := internal.SetMemoryAutoExtractEnabled(ctx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SetMemoryAutoExtractEnabled = %v, want PermissionDenied", err)
	}
	if _, err := internal.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{NoteId: "n1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListMemoryNoteRevisions = %v, want PermissionDenied", err)
	}
	if _, err := internal.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{NoteId: "n1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SupersedeMemoryNote = %v, want PermissionDenied", err)
	}
	if _, err := internal.RevertMemoryNoteRevision(ctx, &turingv1.RevertMemoryNoteRevisionRequest{NoteId: "n1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal RevertMemoryNoteRevision = %v, want PermissionDenied", err)
	}
	if _, err := internal.DeleteMemoryNote(ctx, &turingv1.DeleteMemoryNoteRequest{NoteId: "n1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal DeleteMemoryNote = %v, want PermissionDenied", err)
	}
	_ = memoryfiles.BeliefsDirName
}

func TestSupersedeWithCandidateAndReconciledExternalVaultEdit(t *testing.T) {
	service, repo, vault, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)

	origCand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Database", Body: "User uses MySQL.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promoted, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId: origCand.CandidateID, ExpectedCandidateHash: origCand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	note := promoted.GetNote()

	// Contradiction candidate supersedes the existing belief and consumes the inbox item.
	updateCand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Database update", Body: "User migrated to PostgreSQL.",
	})
	if err != nil {
		t.Fatal(err)
	}
	superseded, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:                note.GetNoteId(),
		ExpectedContentHash:   note.GetContentHash(),
		CandidateId:           updateCand.CandidateID,
		ExpectedCandidateHash: updateCand.ContentHash,
		Reason:                "contradiction proposal accepted",
	})
	if err != nil {
		t.Fatalf("SupersedeMemoryNote with candidate: %v", err)
	}
	if !strings.Contains(superseded.GetNote().GetContent(), "PostgreSQL") {
		t.Fatalf("superseded content = %q, want PostgreSQL", superseded.GetNote().GetContent())
	}
	if _, err := os.Stat(filepath.Join(vault.Root(), updateCand.InboxPath)); !os.IsNotExist(err) {
		t.Fatalf("consumed candidate inbox file still exists: %v", err)
	}

	// Simulate hand-editing the belief file in Obsidian and reconciling:
	// records a 'reconciled' revision that can be reverted!
	absPath := filepath.Join(vault.Root(), superseded.GetNote().GetPath())
	raw, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatal(err)
	}
	handEdited := strings.Replace(string(raw), "User migrated to PostgreSQL.", "User hand-edited to SQLite.", 1)
	if err := os.WriteFile(absPath, []byte(handEdited), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ReconcileMemoryVault(ctx); err != nil {
		t.Fatal(err)
	}
	revs, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{
		NoteId: note.GetNoteId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(revs.GetRevisions()) != 3 {
		t.Fatalf("revision count after external edit = %d, want 3", len(revs.GetRevisions()))
	}
	if revs.GetRevisions()[0].GetAction() != turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_RECONCILED {
		t.Fatalf("latest revision action = %v, want RECONCILED", revs.GetRevisions()[0].GetAction())
	}
}

func TestRevertPreservesTightenedSensitivityAndDeletingSupersederDoesNotReactivate(t *testing.T) {
	service, repo, _, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)

	candA, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Editor A", Body: "User uses VS Code.", Sensitivity: "remote_ok",
	})
	if err != nil {
		t.Fatal(err)
	}
	noteA := mustPromote(t, service, ctx, candA)

	// Tighten sensitivity from remote_ok to local_only.
	tightened, err := service.SetMemoryNoteSensitivity(ctx, &turingv1.SetMemoryNoteSensitivityRequest{
		NoteId:      noteA.GetNoteId(),
		Sensitivity: turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Supersede noteA, then revert to revision 1: sensitivity MUST stay local_only!
	supA, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:              tightened.GetNoteId(),
		ExpectedContentHash: tightened.GetContentHash(),
		NewContent:          "User uses Neovim.",
	})
	if err != nil {
		t.Fatal(err)
	}
	revsA, err := service.ListMemoryNoteRevisions(ctx, &turingv1.ListMemoryNoteRevisionsRequest{NoteId: noteA.GetNoteId()})
	if err != nil {
		t.Fatal(err)
	}
	rev1ID := revsA.GetRevisions()[len(revsA.GetRevisions())-1].GetRevisionId()
	revertedA, err := service.RevertMemoryNoteRevision(ctx, &turingv1.RevertMemoryNoteRevisionRequest{
		NoteId:              noteA.GetNoteId(),
		TargetRevisionId:    rev1ID,
		ExpectedContentHash: supA.GetNote().GetContentHash(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if revertedA.GetNote().GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY {
		t.Fatalf("sensitivity after revert = %v, want LOCAL_ONLY (must not silently widen to remote_ok)",
			revertedA.GetNote().GetSensitivity())
	}

	// Now create noteB superseding noteA, then delete noteB: noteA MUST stay
	// superseded (not silently reactivated) until explicitly reverted.
	candB, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Editor B", Body: "User uses Helix.",
	})
	if err != nil {
		t.Fatal(err)
	}
	noteB := mustPromote(t, service, ctx, candB)
	supB, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:              noteB.GetNoteId(),
		ExpectedContentHash: noteB.GetContentHash(),
		NewContent:          "User exclusively uses Helix.",
		SupersedesNoteId:    noteA.GetNoteId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	// Editing an already superseded note must be refused.
	if _, err := service.SupersedeMemoryNote(ctx, &turingv1.SupersedeMemoryNoteRequest{
		NoteId:              noteA.GetNoteId(),
		ExpectedContentHash: revertedA.GetNote().GetContentHash(),
		NewContent:          "Sneaky reactivate.",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("SupersedeMemoryNote on superseded note = %v, want FailedPrecondition", err)
	}
	// Delete noteB.
	if _, err := service.DeleteMemoryNote(ctx, &turingv1.DeleteMemoryNoteRequest{
		NoteId:              noteB.GetNoteId(),
		ExpectedContentHash: supB.GetNote().GetContentHash(),
	}); err != nil {
		t.Fatal(err)
	}
	// noteA must STILL be excluded from SearchMemoryNotes and ReadMemoryBelief.
	hits, err := repo.SearchMemoryNotes(ctx, "VS Code", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("deleting superseder silently reactivated noteA: hits=%+v err=%v", hits, err)
	}
	if _, err := repo.ReadMemoryBelief(ctx, noteA.GetNoteId()); err == nil {
		t.Fatal("ReadMemoryBelief succeeded on noteA after deleting superseder")
	}
	// Explicitly reverting noteA reactivates it.
	if _, err := service.RevertMemoryNoteRevision(ctx, &turingv1.RevertMemoryNoteRevisionRequest{
		NoteId:              noteA.GetNoteId(),
		TargetRevisionId:    rev1ID,
		ExpectedContentHash: revertedA.GetNote().GetContentHash(),
	}); err != nil {
		t.Fatalf("explicit revert to reactivate noteA failed: %v", err)
	}
	if _, err := repo.ReadMemoryBelief(ctx, noteA.GetNoteId()); err != nil {
		t.Fatalf("ReadMemoryBelief after explicit revert failed: %v", err)
	}
}

func TestDeleteMemoryNoteResolvesExternallyRenamedFile(t *testing.T) {
	service, repo, vault, ctx := newMemoryService(t)
	_, sessionID := newRun(t, repo, ctx)
	cand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Renamed note", Body: "User likes renamedtoken7766.",
	})
	if err != nil {
		t.Fatal(err)
	}
	note := mustPromote(t, service, ctx, cand)

	// Simulate user renaming the belief file in Obsidian without a reconcile yet.
	oldAbs := filepath.Join(vault.Root(), note.GetPath())
	newAbs := filepath.Join(vault.Root(), memoryfiles.BeliefsDirName, "my-renamed-belief.md")
	if err := os.Rename(oldAbs, newAbs); err != nil {
		t.Fatal(err)
	}
	if _, err := service.DeleteMemoryNote(ctx, &turingv1.DeleteMemoryNoteRequest{
		NoteId:              note.GetNoteId(),
		ExpectedContentHash: note.GetContentHash(),
	}); err != nil {
		t.Fatalf("DeleteMemoryNote after rename: %v", err)
	}
	if _, err := os.Stat(newAbs); !os.IsNotExist(err) {
		t.Fatalf("renamed belief file survived DeleteMemoryNote: %v", err)
	}
	if _, err := repo.ReconcileMemoryVault(ctx); err != nil {
		t.Fatal(err)
	}
	hits, err := repo.SearchMemoryNotes(ctx, "renamedtoken7766", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("deleted renamed belief resurrected after reconcile: %+v %v", hits, err)
	}
}

func mustPromote(t *testing.T, service *Server, ctx context.Context, cand repository.MemoryCandidate) *turingv1.MemoryNote {
	t.Helper()
	resp, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId: cand.CandidateID, ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatalf("PromoteMemoryCandidate: %v", err)
	}
	return resp.GetNote()
}
