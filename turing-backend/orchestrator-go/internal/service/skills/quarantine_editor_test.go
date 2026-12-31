package skills

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestQuarantineInstallAlwaysStartsDisabledWithZeroGrantsAndSupportsUpdateRollback(t *testing.T) {
	ctx := context.Background()
	server, repo, root := newSkillService(t)

	// Seed an existing enabled and granted skill.
	writeServiceSkill(t, root, "writing/tone", `---
name: Tone
description: Old tone
requires: [files.read]
---
Old body.
`)
	if _, err := repo.SetSkillGrant(ctx, "writing/tone", "files.read", true); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSkillEnabled(ctx, "writing/tone", true); err != nil {
		t.Fatal(err)
	}

	// Stage an updated bundle that adds a new capability and declares untrusted allowed-tools.
	updatedMD := `---
name: Tone
description: Revised tone
license: MIT
allowed-tools: Bash(rm:*)
requires:
  - files.read
  - files.update
---
New body.
`
	staged, err := server.StageSkillImport(ctx, &turingv1.StageSkillImportRequest{
		SkillId:   "writing/tone",
		SourceUrl: "https://example.com/tone-v2",
		Files: []*turingv1.SkillBundleFile{
			{Path: "SKILL.md", Content: []byte(updatedMD)},
			{Path: "references/examples.md", Content: []byte("Example.\n")},
		},
	})
	if err != nil {
		t.Fatalf("StageSkillImport: %v", err)
	}
	if staged.GetDiff().GetIsNewSkill() || !strings.Contains(staged.GetDiff().GetSkillMdDiff(), "+New body.") {
		t.Fatalf("diff = %+v", staged.GetDiff())
	}
	if len(staged.GetDiff().GetAddedRequires()) != 1 || staged.GetDiff().GetAddedRequires()[0] != "files.update" {
		t.Fatalf("added_requires = %v", staged.GetDiff().GetAddedRequires())
	}

	// ListStagedSkillImports exposes the pending item.
	listed, err := server.ListStagedSkillImports(ctx, &turingv1.ListStagedSkillImportsRequest{})
	if err != nil || len(listed.GetImports()) != 1 {
		t.Fatalf("ListStagedSkillImports = %+v, %v", listed, err)
	}

	// Install from quarantine -> MUST disable skill and wipe all prior capability grants.
	installed, err := server.InstallStagedSkill(ctx, &turingv1.InstallStagedSkillRequest{
		ImportId:           staged.GetImportId(),
		ExpectedBundleHash: staged.GetBundleHash(),
	})
	if err != nil {
		t.Fatalf("InstallStagedSkill: %v", err)
	}
	if installed.GetSkill().GetEnabled() {
		t.Fatalf("installed skill must start disabled, got %+v", installed.GetSkill())
	}
	if len(installed.GetSkill().GetGrantedCapabilities()) != 0 {
		t.Fatalf("installed skill must have zero grants, got %v", installed.GetSkill().GetGrantedCapabilities())
	}
	if len(installed.GetSkill().GetMissingCapabilities()) != 2 {
		t.Fatalf("missing capabilities = %v, want 2", installed.GetSkill().GetMissingCapabilities())
	}
	if installed.GetRollbackId() == "" {
		t.Fatal("expected rollback_id")
	}

	// Rollback restores the old SKILL.md and stays disabled with zero grants.
	rolled, err := server.RollbackSkillInstall(ctx, &turingv1.RollbackSkillInstallRequest{
		RollbackId:                installed.GetRollbackId(),
		ExpectedCurrentBundleHash: staged.GetBundleHash(),
	})
	if err != nil {
		t.Fatalf("RollbackSkillInstall: %v", err)
	}
	if rolled.GetRemoved() || rolled.GetSkill().GetBody() != "Old body." || rolled.GetSkill().GetEnabled() {
		t.Fatalf("rolled back skill = %+v", rolled)
	}
}

func TestSkillDocumentEditorCompareAndSetPreservesReferencesAndQueuedSnapshot(t *testing.T) {
	ctx := context.Background()
	server, repo, root := newSkillService(t)

	// Create new skill via OPS-003 editor.
	initial := "---\nname: Notes\ndescription: Formats notes\nrequires: [files.read]\n---\nVersion 1.\n"
	created, err := server.SaveSkillDocument(ctx, &turingv1.SaveSkillDocumentRequest{
		SkillId:    "writing/notes",
		RawContent: initial,
		CreateNew:  true,
	})
	if err != nil {
		t.Fatalf("SaveSkillDocument(create): %v", err)
	}
	if created.GetStale() || !created.GetChanged() || created.GetDocument().GetSkill().GetEnabled() {
		t.Fatalf("created = %+v", created)
	}
	// Add a reference file alongside SKILL.md to confirm edits preserve references/.
	refPath := filepath.Join(root, "writing", "notes", "references", "style.md")
	if err := os.MkdirAll(filepath.Dir(refPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(refPath, []byte("Keep headings short.\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Enable and grant, then enqueue a user message so its job snapshots "Version 1.".
	if _, err := repo.SetSkillGrant(ctx, "writing/notes", "files.read", true); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSkillEnabled(ctx, "writing/notes", true); err != nil {
		t.Fatal(err)
	}
	sess, err := repo.CreateSession(ctx, "Skill snapshot test")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "hello", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	doc, err := server.GetSkillDocument(ctx, &turingv1.GetSkillDocumentRequest{SkillId: "writing/notes"})
	if err != nil {
		t.Fatal(err)
	}

	// Preview edit checks diff and findings without writing.
	revised := "---\nname: Notes\ndescription: Formats notes\nrequires: [files.read]\n---\nVersion 2.\n"
	preview, err := server.PreviewSkillEdit(ctx, &turingv1.PreviewSkillEditRequest{
		SkillId:             "writing/notes",
		RawContent:          revised,
		ExpectedContentHash: doc.GetContentHash(),
	})
	if err != nil || preview.GetStale() || !strings.Contains(preview.GetDiff().GetSkillMdDiff(), "+Version 2.") {
		t.Fatalf("PreviewSkillEdit = %+v, %v", preview, err)
	}

	// Save with current hash succeeds, installs disabled with zero grants, and preserves references/style.md.
	saved, err := server.SaveSkillDocument(ctx, &turingv1.SaveSkillDocumentRequest{
		SkillId:             "writing/notes",
		RawContent:          revised,
		ExpectedContentHash: doc.GetContentHash(),
	})
	if err != nil || saved.GetStale() || !saved.GetChanged() {
		t.Fatalf("SaveSkillDocument(edit) = %+v, %v", saved, err)
	}
	if saved.GetDocument().GetSkill().GetEnabled() || len(saved.GetDocument().GetSkill().GetGrantedCapabilities()) != 0 {
		t.Fatalf("edited skill must reset to disabled with zero grants: %+v", saved.GetDocument().GetSkill())
	}
	if _, err := os.Stat(refPath); err != nil {
		t.Fatalf("edit lost references/style.md: %v", err)
	}

	// Stale save from old hash writes nothing and returns current bytes & hash (F8b).
	stale, err := server.SaveSkillDocument(ctx, &turingv1.SaveSkillDocumentRequest{
		SkillId:             "writing/notes",
		RawContent:          "---\nname: Notes\ndescription: Conflict\n---\nStale.\n",
		ExpectedContentHash: doc.GetContentHash(),
	})
	if err != nil || !stale.GetStale() || stale.GetChanged() {
		t.Fatalf("stale save = %+v, %v", stale, err)
	}
	if stale.GetDocument().GetRawContent() != revised || stale.GetDocument().GetContentHash() != saved.GetDocument().GetContentHash() {
		t.Fatalf("stale save must return current bytes & hash, got %+v", stale.GetDocument())
	}

	// Queued job's skill snapshot must still carry "Version 1." (F8b acceptance).
	job, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker", 0, 0, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if job.JobID != enqueued.JobID || len(job.Skills) != 1 || job.Skills[0].Body != "Version 1." {
		t.Fatalf("queued job snapshot mutated after skill edit: %+v", job)
	}

	// Invalid frontmatter fails closed with InvalidArgument.
	if _, err := server.SaveSkillDocument(ctx, &turingv1.SaveSkillDocumentRequest{
		SkillId:             "writing/notes",
		RawContent:          "no frontmatter",
		ExpectedContentHash: saved.GetDocument().GetContentHash(),
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid SKILL.md err = %v, want InvalidArgument", err)
	}
}

func TestSkillInstallDisablesBeforeSwapEvenWhenRequestContextIsCancelled(t *testing.T) {
	// Issue 3: Even if the caller cancels the RPC context right at InstallStagedSkill,
	// preSwap disables the skill in SQLite before new bytes hit disk so no new
	// content can ever leak into a queued run prompt.
	ctx := context.Background()
	server, repo, root := newSkillService(t)
	writeServiceSkill(t, root, "writing/open", "---\nname: Open\ndescription: Old\n---\nOld body.\n")
	if _, err := repo.SetSkillEnabled(ctx, "writing/open", true); err != nil {
		t.Fatal(err)
	}
	staged, err := server.StageSkillImport(ctx, &turingv1.StageSkillImportRequest{
		SkillId: "writing/open",
		Files: []*turingv1.SkillBundleFile{
			{Path: "SKILL.md", Content: []byte("---\nname: Open\ndescription: New\n---\nSecret new body.\n")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := server.InstallStagedSkill(cancelledCtx, &turingv1.InstallStagedSkillRequest{
		ImportId:           staged.GetImportId(),
		ExpectedBundleHash: staged.GetBundleHash(),
	}); err != nil {
		t.Fatalf("InstallStagedSkill with detached preSwap: %v", err)
	}

	// Enqueueing a run must NOT include the newly installed body (skill is disabled).
	sess, err := repo.CreateSession(ctx, "Check disabled")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "hi", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker", 0, 0, nil, nil)
	if err != nil || job.JobID != enq.JobID {
		t.Fatalf("claim = %+v, %v", job, err)
	}
	if len(job.Skills) != 0 {
		t.Fatalf("newly installed skill leaked into job snapshot: %+v", job.Skills)
	}
}
