package skillfiles

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuarantineStageScanDiffInstallRollbackAndIsolation(t *testing.T) {
	root := t.TempDir()
	store := New(root)

	skillMD := `---
name: PDF Helper
description: Extracts text from PDFs safely.
license: Apache-2.0
compatibility: Portable Agent Skill
allowed-tools: Bash(git:*) files.update
requires:
  - files.read
---
Read references before summarizing.
`
	staged, err := store.StageImport("docs/pdf-helper", []BundleFile{
		{Path: "SKILL.md", Content: []byte(skillMD)},
		{Path: "references/guide.md", Content: []byte("Use plain text extraction.\n")},
		{Path: "scripts/extract.py", Content: []byte("print('inert')\n"), Executable: true},
	}, "https://example.com/skills/pdf-helper", "", "import")
	if err != nil {
		t.Fatalf("StageImport: %v", err)
	}
	if staged.ImportID == "" || staged.BundleHash == "" || !staged.Diff.IsNewSkill {
		t.Fatalf("unexpected staged import: %+v", staged)
	}

	// Staged bundle must NOT be discoverable by Scan().
	scanned, err := store.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(scanned) != 0 {
		t.Fatalf("Scan leaked quarantined skill: %+v", scanned)
	}

	// Verify scanner flagged allowed-tools and inert script, and execute bit was stripped on disk.
	var sawAllowed, sawScript bool
	for _, f := range staged.Findings {
		if f.Code == "untrusted_allowed_tools" && f.Severity == FindingSeverityWarning {
			sawAllowed = true
		}
		if f.Code == "unsupported_executable" && f.Path == "scripts/extract.py" {
			sawScript = true
		}
	}
	if !sawAllowed || !sawScript {
		t.Fatalf("findings = %+v, want allowed-tools and unsupported_executable", staged.Findings)
	}
	stagedScript := filepath.Join(root, QuarantineDirName, stagedSubdir, staged.ImportID, bundleSubdir, "scripts", "extract.py")
	stInfo, err := os.Lstat(stagedScript)
	if err != nil {
		t.Fatal(err)
	}
	if stInfo.Mode().Perm()&0o111 != 0 {
		t.Fatalf("staged script kept execute bits: %v", stInfo.Mode().Perm())
	}

	// Re-staging the exact same bundle returns the same import ID idempotently.
	again, err := store.StageImport("docs/pdf-helper", []BundleFile{
		{Path: "SKILL.md", Content: []byte(skillMD)},
		{Path: "references/guide.md", Content: []byte("Use plain text extraction.\n")},
		{Path: "scripts/extract.py", Content: []byte("print('inert')\n"), Executable: true},
	}, "https://example.com/skills/pdf-helper", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	if again.ImportID != staged.ImportID {
		t.Fatalf("re-stage created duplicate import %q != %q", again.ImportID, staged.ImportID)
	}

	// Wrong expected bundle hash refuses install.
	if _, err := store.InstallStaged(staged.ImportID, "deadbeef", nil); !errors.Is(err, ErrSkillStaleContent) {
		t.Fatalf("wrong hash install err = %v, want ErrSkillStaleContent", err)
	}

	// Install with reviewed bundle hash succeeds and produces a rollback snapshot.
	installed, err := store.InstallStaged(staged.ImportID, staged.BundleHash, nil)
	if err != nil {
		t.Fatalf("InstallStaged: %v", err)
	}
	if installed.RollbackID == "" || installed.IdempotentNoChange {
		t.Fatalf("installed = %+v", installed)
	}

	// Now Scan finds the installed skill.
	scanned, err = store.Scan()
	if err != nil || len(scanned) != 1 || scanned[0].ID != "docs/pdf-helper" {
		t.Fatalf("post-install scan = %+v, %v", scanned, err)
	}

	// Re-importing the exact same installed bundle reports IdempotentNoChange.
	noop, err := store.StageImport("docs/pdf-helper", []BundleFile{
		{Path: "SKILL.md", Content: []byte(skillMD)},
		{Path: "references/guide.md", Content: []byte("Use plain text extraction.\n")},
		{Path: "scripts/extract.py", Content: []byte("print('inert')\n"), Executable: true},
	}, "https://example.com/skills/pdf-helper", "", "import")
	if err != nil || !noop.IdempotentNoChange {
		t.Fatalf("idempotent re-import = %+v, %v", noop, err)
	}

	// Rollback with a stale current bundle hash is refused.
	if _, err := store.RollbackInstall(installed.RollbackID, "wrong-hash", nil); !errors.Is(err, ErrSkillStaleContent) {
		t.Fatalf("stale rollback err = %v, want ErrSkillStaleContent", err)
	}

	// Rollback of a brand-new install removes the skill folder cleanly.
	rb, err := store.RollbackInstall(installed.RollbackID, installed.BundleHash, nil)
	if err != nil || !rb.Removed {
		t.Fatalf("rollback = %+v, %v", rb, err)
	}
	scanned, err = store.Scan()
	if err != nil || len(scanned) != 0 {
		t.Fatalf("post-rollback scan = %+v, %v", scanned, err)
	}
}

func TestQuarantineRefusesHostilePathsReservedIDsAndSymlinkedQuarantine(t *testing.T) {
	root := t.TempDir()
	store := New(root)
	validMD := []byte("---\nname: Safe\ndescription: Valid\n---\nBody.\n")

	cases := []struct {
		name      string
		skillID   string
		files     []BundleFile
		sourceURL string
	}{
		{
			name:    "path traversal file",
			skillID: "docs/safe",
			files: []BundleFile{
				{Path: "SKILL.md", Content: validMD},
				{Path: "../escape.md", Content: []byte("nope")},
			},
		},
		{
			name:    "absolute file path",
			skillID: "docs/safe",
			files: []BundleFile{
				{Path: "SKILL.md", Content: validMD},
				{Path: "/etc/passwd", Content: []byte("nope")},
			},
		},
		{
			name:    "nested SKILL.md",
			skillID: "docs/safe",
			files: []BundleFile{
				{Path: "SKILL.md", Content: validMD},
				{Path: "references/SKILL.md", Content: validMD},
			},
		},
		{
			name:    "reserved quarantine category",
			skillID: QuarantineDirName + "/evil",
			files:   []BundleFile{{Path: "SKILL.md", Content: validMD}},
		},
		{
			name:    "hidden category",
			skillID: ".hidden/evil",
			files:   []BundleFile{{Path: "SKILL.md", Content: validMD}},
		},
		{
			name:      "source URL with credentials",
			skillID:   "docs/safe",
			files:     []BundleFile{{Path: "SKILL.md", Content: validMD}},
			sourceURL: "https://user:secret@example.com/skill",
		},
		{
			name:    "oversized SKILL.md",
			skillID: "docs/safe",
			files:   []BundleFile{{Path: "SKILL.md", Content: []byte(strings.Repeat("a", maxSkillFileBytes+1))}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := store.StageImport(tc.skillID, tc.files, tc.sourceURL, "", "import"); !errors.Is(err, ErrSkillInvalidBundle) {
				t.Fatalf("StageImport(%s) = %v, want ErrSkillInvalidBundle", tc.name, err)
			}
		})
	}

	// Planting a symlink at .turing-quarantine must fail closed.
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, QuarantineDirName)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.StageImport("docs/safe", []BundleFile{{Path: "SKILL.md", Content: validMD}}, "", "", "import"); !errors.Is(err, ErrSkillConfinement) {
		t.Fatalf("symlinked quarantine err = %v, want ErrSkillConfinement", err)
	}
}

func TestQuarantineWorksWithUnwritableTMPDIRAndShowsReferenceFileDiffs(t *testing.T) {
	// Issue 1: Compose runs orchestrator with read_only: true and no writable /tmp.
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))

	root := t.TempDir()
	store := New(root)
	baseMD := []byte("---\nname: Guide\ndescription: Helps\n---\nRead reference.\n")
	first, err := store.StageImport("docs/guide", []BundleFile{
		{Path: "SKILL.md", Content: baseMD},
		{Path: "references/guide.md", Content: []byte("Rule 1\n")},
	}, "", "", "import")
	if err != nil {
		t.Fatalf("StageImport under unwritable TMPDIR: %v", err)
	}
	listed, _, err := store.ListStagedImports()
	if err != nil || len(listed) != 1 {
		t.Fatalf("ListStagedImports under unwritable TMPDIR = %+v, %v", listed, err)
	}
	if _, err := store.InstallStaged(first.ImportID, first.BundleHash, nil); err != nil {
		t.Fatalf("InstallStaged under unwritable TMPDIR: %v", err)
	}
	// PreviewEdit also works without /tmp.
	doc, err := store.GetDocument("docs/guide")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.PreviewEdit("docs/guide", string(baseMD)+"More.\n", doc.ContentHash); err != nil {
		t.Fatalf("PreviewEdit under unwritable TMPDIR: %v", err)
	}

	// Issue 5: Updating ONLY references/guide.md surfaces FileDiffs even when SKILL.md is unchanged.
	refOnly, err := store.StageImport("docs/guide", []BundleFile{
		{Path: "SKILL.md", Content: baseMD},
		{Path: "references/guide.md", Content: []byte("Rule 1\nRule 2\n")},
	}, "", "", "import")
	if err != nil {
		t.Fatalf("StageImport reference-only update: %v", err)
	}
	if refOnly.Diff.SkillMDDiff != "" {
		t.Fatalf("expected empty SkillMDDiff, got %q", refOnly.Diff.SkillMDDiff)
	}
	if len(refOnly.Diff.ModifiedFiles) != 1 || refOnly.Diff.ModifiedFiles[0] != "references/guide.md" {
		t.Fatalf("modified files = %v", refOnly.Diff.ModifiedFiles)
	}
	if len(refOnly.Diff.FileDiffs) != 1 || refOnly.Diff.FileDiffs[0].Path != "references/guide.md" || !strings.Contains(refOnly.Diff.FileDiffs[0].Diff, "+Rule 2") {
		t.Fatalf("file diffs = %+v", refOnly.Diff.FileDiffs)
	}
}

func TestRestageAfterInstalledChangeProducesFreshInstallableEntry(t *testing.T) {
	// Issue 9: If installed skill changes after staging, re-staging the same
	// bundle must create a new entry bound to the updated installed hash.
	root := t.TempDir()
	store := New(root)
	v1 := []byte("---\nname: Tone\ndescription: v1\n---\nv1.\n")
	v2 := []byte("---\nname: Tone\ndescription: v2\n---\nv2.\n")
	v3 := []byte("---\nname: Tone\ndescription: v3\n---\nv3.\n")

	s1, err := store.StageImport("writing/tone", []BundleFile{{Path: "SKILL.md", Content: v1}}, "", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.InstallStaged(s1.ImportID, s1.BundleHash, nil); err != nil {
		t.Fatal(err)
	}
	// Stage v3 against v1.
	staleStage, err := store.StageImport("writing/tone", []BundleFile{{Path: "SKILL.md", Content: v3}}, "", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	// Edit installed skill to v2 before installing v3.
	doc, err := store.GetDocument("writing/tone")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveDocument("writing/tone", string(v2), doc.ContentHash, false, nil); err != nil {
		t.Fatal(err)
	}
	// Original staged import is now stale and refused.
	if _, err := store.InstallStaged(staleStage.ImportID, staleStage.BundleHash, nil); !errors.Is(err, ErrSkillStaleContent) {
		t.Fatalf("stale staged install = %v, want ErrSkillStaleContent", err)
	}
	// Re-staging v3 creates a fresh entry bound to v2 that installs cleanly!
	freshStage, err := store.StageImport("writing/tone", []BundleFile{{Path: "SKILL.md", Content: v3}}, "", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	if freshStage.ImportID == staleStage.ImportID {
		t.Fatalf("expected fresh import ID after installed bundle changed, got same %q", freshStage.ImportID)
	}
	if _, err := store.InstallStaged(freshStage.ImportID, freshStage.BundleHash, nil); err != nil {
		t.Fatalf("fresh install failed: %v", err)
	}
}

func TestRecoverInterruptedSwapRollbackMissingTargetAndPruning(t *testing.T) {
	// Issue 10: Interrupted swap leaves target missing and backup in .swap-*.
	root := t.TempDir()
	store := New(root)
	v1 := []byte("---\nname: Notes\ndescription: v1\n---\nv1.\n")
	v2 := []byte("---\nname: Notes\ndescription: v2\n---\nv2.\n")

	s1, err := store.StageImport("writing/notes", []BundleFile{{Path: "SKILL.md", Content: v1}}, "", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.InstallStaged(s1.ImportID, s1.BundleHash, nil); err != nil {
		t.Fatal(err)
	}
	// Simulate crash mid-swap: move live dir into .turing-quarantine/.swap-crash/bundle with swap.json.
	swapDir := filepath.Join(root, QuarantineDirName, ".swap-crash")
	if err := os.MkdirAll(swapDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFileAtomic(filepath.Join(swapDir, swapMetadataFile), swapMetadata{SkillID: "writing/notes"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, "writing", "notes"), filepath.Join(swapDir, bundleSubdir)); err != nil {
		t.Fatal(err)
	}
	if err := store.RecoverInterruptedSwaps(); err != nil {
		t.Fatalf("RecoverInterruptedSwaps: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "writing", "notes", "SKILL.md")); err != nil {
		t.Fatalf("expected recovered SKILL.md: %v", err)
	}

	// Install v2 to create a rollback snapshot, then simulate missing target -> RollbackInstall still recovers!
	s2, err := store.StageImport("writing/notes", []BundleFile{{Path: "SKILL.md", Content: v2}}, "", "", "import")
	if err != nil {
		t.Fatal(err)
	}
	inst2, err := store.InstallStaged(s2.ImportID, s2.BundleHash, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "writing", "notes")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RollbackInstall(inst2.RollbackID, inst2.BundleHash, nil); err != nil {
		t.Fatalf("RollbackInstall with missing target: %v", err)
	}
	doc, err := store.GetDocument("writing/notes")
	if err != nil || doc.RawContent != string(v1) {
		t.Fatalf("restored doc = %+v, %v", doc, err)
	}

	// Verify rollback pruning keeps at most maxSkillRollbacks (20) snapshots.
	for i := 0; i < maxSkillRollbacks+4; i++ {
		content := "---\nname: Notes\ndescription: iter\n---\nbody " + strings.Repeat("x", i+1) + "\n"
		cur, readErr := store.GetDocument("writing/notes")
		if readErr != nil {
			t.Fatal(readErr)
		}
		if _, err := store.SaveDocument("writing/notes", content, cur.ContentHash, false, nil); err != nil {
			t.Fatal(err)
		}
	}
	_, rollbacks, err := store.ListStagedImports()
	if err != nil {
		t.Fatal(err)
	}
	if len(rollbacks) > maxSkillRollbacks {
		t.Fatalf("rollback count = %d, want <= %d", len(rollbacks), maxSkillRollbacks)
	}
}
