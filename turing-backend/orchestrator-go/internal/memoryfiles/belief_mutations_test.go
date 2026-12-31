package memoryfiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPromoteToBeliefsWithEditedBodyPreservesFrontmatterAndEnforcesCAS(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	vault, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}

	inbox, err := vault.CreateInboxNote(ctx, CreateInboxNoteRequest{
		Kind:         KindBelief,
		Title:        "Editor preference",
		Body:         "User prefers Emacs.",
		Sensitivity:  SensitivityLocalOnly,
		EvidenceRefs: []string{"sess_1"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Missing CAS hash is refused when EditedBody is provided.
	if _, err := vault.PromoteToBeliefs(ctx, PromoteToBeliefsRequest{
		SourceRelPath: inbox.RelPath,
		Mode:          PromoteManagedCandidate,
		Kind:          KindBelief,
		EditedBody:    "User prefers Neovim.",
	}); !errors.Is(err, ErrUnboundDecision) {
		t.Fatalf("PromoteToBeliefs without CAS hash err = %v, want ErrUnboundDecision", err)
	}

	// Stale CAS hash is refused.
	if _, err := vault.PromoteToBeliefs(ctx, PromoteToBeliefsRequest{
		SourceRelPath:       inbox.RelPath,
		Mode:                PromoteManagedCandidate,
		Kind:                KindBelief,
		ExpectedContentHash: "wrong-hash",
		EditedBody:          "User prefers Neovim.",
	}); !errors.Is(err, ErrStaleContent) {
		t.Fatalf("PromoteToBeliefs stale CAS err = %v, want ErrStaleContent", err)
	}

	// Valid CAS replaces only the body while preserving frontmatter and removing inbox file.
	belief, err := vault.PromoteToBeliefs(ctx, PromoteToBeliefsRequest{
		SourceRelPath:       inbox.RelPath,
		Mode:                PromoteManagedCandidate,
		Kind:                KindBelief,
		ExpectedContentHash: inbox.ContentHash,
		EditedBody:          "User prefers Neovim for Go editing.",
	})
	if err != nil {
		t.Fatalf("PromoteToBeliefs with EditedBody: %v", err)
	}
	if belief.NoteID != inbox.NoteID {
		t.Fatalf("belief.NoteID = %q, want %q", belief.NoteID, inbox.NoteID)
	}
	if !strings.Contains(belief.Content, "User prefers Neovim for Go editing.") {
		t.Fatalf("belief.Content = %q, want edited body", belief.Content)
	}
	if strings.Contains(belief.Content, "Emacs") {
		t.Fatalf("belief.Content still contains old body: %q", belief.Content)
	}
	parsed, err := ParseNote(belief.RelPath, belief.Content)
	if err != nil {
		t.Fatalf("ParseNote promoted belief: %v", err)
	}
	if parsed.ID != inbox.NoteID || parsed.Kind != KindBelief || parsed.Sensitivity != SensitivityLocalOnly || len(parsed.Refs) != 1 || parsed.Refs[0] != "sess_1" {
		t.Fatalf("frontmatter not preserved: %+v", parsed)
	}
	if _, err := os.Stat(filepath.Join(root, inbox.RelPath)); !os.IsNotExist(err) {
		t.Fatalf("inbox file still exists after edited promotion: err=%v", err)
	}
}

func TestRewriteRestoreAndRemoveBeliefNote(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	vault, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}

	inbox, err := vault.CreateInboxNote(ctx, CreateInboxNoteRequest{
		Kind:         KindBelief,
		Title:        "Timezone",
		Body:         "User is in PST.",
		Sensitivity:  SensitivityRemoteOK,
		EvidenceRefs: []string{"sess_tz"},
	})
	if err != nil {
		t.Fatal(err)
	}
	belief, err := vault.PromoteToBeliefs(ctx, PromoteToBeliefsRequest{
		SourceRelPath:       inbox.RelPath,
		Mode:                PromoteManagedCandidate,
		Kind:                KindBelief,
		ExpectedContentHash: inbox.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	// RewriteBeliefBody enforces CAS and refuses paths outside beliefs/.
	if _, err := vault.RewriteBeliefBody(ctx, RewriteBeliefBodyRequest{
		RelPath:             "profile.md",
		Body:                "injected",
		ExpectedContentHash: belief.ContentHash,
	}); !errors.Is(err, ErrConfinement) {
		t.Fatalf("RewriteBeliefBody outside beliefs/ err = %v, want ErrConfinement", err)
	}
	if _, err := vault.RewriteBeliefBody(ctx, RewriteBeliefBodyRequest{
		RelPath:             belief.RelPath,
		Body:                "User is in CET.",
		ExpectedContentHash: "stale-hash",
	}); !errors.Is(err, ErrStaleContent) {
		t.Fatalf("RewriteBeliefBody stale CAS err = %v, want ErrStaleContent", err)
	}

	rewritten, err := vault.RewriteBeliefBody(ctx, RewriteBeliefBodyRequest{
		RelPath:             belief.RelPath,
		Body:                "User is in CET.",
		ExpectedContentHash: belief.ContentHash,
	})
	if err != nil {
		t.Fatalf("RewriteBeliefBody: %v", err)
	}
	if !rewritten.Changed || !strings.Contains(rewritten.Content, "User is in CET.") {
		t.Fatalf("unexpected rewritten note: %+v", rewritten)
	}

	// RestoreBeliefContent restores the original snapshot cleanly.
	restored, err := vault.RestoreBeliefContent(ctx, RestoreBeliefContentRequest{
		RelPath:             belief.RelPath,
		ExpectedNoteID:      belief.NoteID,
		Content:             belief.Content,
		ExpectedContentHash: rewritten.ContentHash,
	})
	if err != nil {
		t.Fatalf("RestoreBeliefContent: %v", err)
	}
	if restored.Content != belief.Content || restored.ContentHash != belief.ContentHash {
		t.Fatalf("restored mismatch: got hash %q, want %q", restored.ContentHash, belief.ContentHash)
	}

	// RemoveBeliefNote refuses paths outside beliefs/, missing CAS, and stale CAS.
	if err := vault.RemoveBeliefNote(ctx, RemoveBeliefNoteRequest{
		RelPath:             "persona.md",
		ExpectedContentHash: restored.ContentHash,
	}); !errors.Is(err, ErrConfinement) {
		t.Fatalf("RemoveBeliefNote persona.md err = %v, want ErrConfinement", err)
	}
	if err := vault.RemoveBeliefNote(ctx, RemoveBeliefNoteRequest{
		RelPath:             belief.RelPath,
		ExpectedContentHash: "wrong",
	}); !errors.Is(err, ErrStaleContent) {
		t.Fatalf("RemoveBeliefNote stale err = %v, want ErrStaleContent", err)
	}

	// Valid RemoveBeliefNote deletes the file cleanly and is idempotent.
	if err := vault.RemoveBeliefNote(ctx, RemoveBeliefNoteRequest{
		RelPath:             belief.RelPath,
		ExpectedContentHash: restored.ContentHash,
	}); err != nil {
		t.Fatalf("RemoveBeliefNote: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, belief.RelPath)); !os.IsNotExist(err) {
		t.Fatalf("belief file still exists after RemoveBeliefNote: err=%v", err)
	}
	if err := vault.RemoveBeliefNote(ctx, RemoveBeliefNoteRequest{
		RelPath:             belief.RelPath,
		ExpectedContentHash: restored.ContentHash,
	}); err != nil {
		t.Fatalf("second RemoveBeliefNote (idempotent) failed: %v", err)
	}
}
