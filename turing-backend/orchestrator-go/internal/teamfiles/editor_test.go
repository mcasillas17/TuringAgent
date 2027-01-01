package teamfiles

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassifyDefaultDetectsCurrentHistoricalEditedAndCustom(t *testing.T) {
	currentResearch, ok := ShippedTemplate("research")
	if !ok {
		t.Fatal("missing shipped research template")
	}
	if got := ClassifyDefault("research", []byte(currentResearch)); got != DefaultStatusCurrent {
		t.Fatalf("current research = %q, want %q", got, DefaultStatusCurrent)
	}
	// Exact #150 initial research/AGENT.md content (historical hash recorded in pastTemplateHashes).
	oldResearch := `---
name: Research
emoji: "🔬"
description: Researches topics against local knowledge and reports findings.
version: 1
model: ""
tools:
  - memory.search
  - memory.read
  - files.*
  - skills_list
  - skill_view
  - system.time
skills: []
memory: read
requires: []
max_tool_calls: 12
---
You are Research, a specialist working for Turing. You receive a brief, not a
conversation. Work only on the brief, cite what you read, and return a concise
result Turing can relay to the user. You cannot ask the user questions; if the
brief is ambiguous, say what you assumed.
`
	if got := ClassifyDefault("research", []byte(oldResearch)); got != DefaultStatusUnchangedOldDefault {
		t.Fatalf("historical research = %q, want %q", got, DefaultStatusUnchangedOldDefault)
	}
	editedResearch := strings.Replace(currentResearch, "concise", "brief", 1)
	if got := ClassifyDefault("research", []byte(editedResearch)); got != DefaultStatusEdited {
		t.Fatalf("edited research = %q, want %q", got, DefaultStatusEdited)
	}
	if got := ClassifyDefault("planner", []byte(currentResearch)); got != DefaultStatusCustom {
		t.Fatalf("custom profile = %q, want %q", got, DefaultStatusCustom)
	}
	// Exact #150 Gmail-only inbox/AGENT.md classifies as unchanged_old_default.
	oldInbox := `---
name: Inbox
emoji: "📨"
description: Triages, summarizes and drafts your communication.
version: 1
model: ""
tools:
  - gmail.*
skills: []
memory: read
requires:
  - gmail.*
---
You are Inbox, a communication specialist working for Turing. You receive a
brief, not a conversation. Triage, summarize and draft; never send, accept or
delete anything on your own. You cannot ask the user questions; if the brief is
ambiguous, say what you assumed.
`
	if got := ClassifyDefault("inbox", []byte(oldInbox)); got != DefaultStatusUnchangedOldDefault {
		t.Fatalf("historical inbox = %q, want %q", got, DefaultStatusUnchangedOldDefault)
	}
	currentInbox, ok := ShippedTemplate("inbox")
	if !ok {
		t.Fatal("missing shipped inbox template")
	}
	if got := ClassifyDefault("inbox", []byte(currentInbox)); got != DefaultStatusCurrent {
		t.Fatalf("current inbox = %q, want %q", got, DefaultStatusCurrent)
	}
}

func TestProfileEditorCompareAndSetReadOnlyAndConfinement(t *testing.T) {
	root := t.TempDir()
	store := New(root)
	if !store.Writable() {
		t.Fatal("expected temp dir to be writable")
	}

	v1 := "---\nname: Planner\nemoji: \"🗺️\"\ndescription: Plans tasks\ntools: [files.read]\nmemory: none\n---\nPlan carefully.\n"
	created, err := store.SaveDocument("planner", v1, "", true, nil)
	if err != nil || created.Stale || !created.Changed {
		t.Fatalf("create planner = %+v, %v", created, err)
	}
	if created.Document.ContentHash == "" || created.Document.Profile.Revision == "" {
		t.Fatalf("missing hash/revision: %+v", created.Document)
	}

	// Duplicate create fails CAS with stale=true and current bytes.
	dup, err := store.SaveDocument("planner", v1, "", true, nil)
	if err != nil || !dup.Stale || dup.Changed || dup.Document.RawContent != v1 {
		t.Fatalf("duplicate create = %+v, %v", dup, err)
	}

	// Valid CAS edit updates bytes and computes diff.
	v2 := "---\nname: Planner\nemoji: \"🗺️\"\ndescription: Plans tasks\ntools: [files.read, system.time]\nmemory: none\n---\nPlan carefully.\n"
	preview, err := store.PreviewEdit("planner", v2, created.Document.ContentHash)
	if err != nil || preview.Stale || !strings.Contains(preview.Diff, "+tools: [files.read, system.time]") {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	updated, err := store.SaveDocument("planner", v2, created.Document.ContentHash, false, nil)
	if err != nil || updated.Stale || !updated.Changed {
		t.Fatalf("update planner = %+v, %v", updated, err)
	}

	// Stale save from v1 hash writes nothing and returns v2 bytes + hash (F8b).
	stale, err := store.SaveDocument("planner", v1, created.Document.ContentHash, false, nil)
	if err != nil || !stale.Stale || stale.Changed {
		t.Fatalf("stale save = %+v, %v", stale, err)
	}
	if stale.Document.RawContent != v2 || stale.Document.ContentHash != updated.Document.ContentHash {
		t.Fatalf("stale save did not return current bytes: %+v", stale.Document)
	}

	// Reserved ID "turing" is rejected.
	if _, err := store.SaveDocument("turing", v1, "", true, nil); !errors.Is(err, ErrProfileInvalid) {
		t.Fatalf("reserved ID err = %v, want ErrProfileInvalid", err)
	}

	// Read-only TEAM_ROOT refuses saves cleanly with ErrTeamRootReadOnly.
	roRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(roRoot, "planner"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roRoot, "planner", agentFileName), []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(roRoot, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roRoot, 0o700) })

	roStore := New(roRoot)
	if roStore.Writable() {
		t.Fatal("0500 team root reported writable")
	}
	if _, err := roStore.SaveDocument("planner", v2, created.Document.ContentHash, false, nil); !errors.Is(err, ErrTeamRootReadOnly) {
		t.Fatalf("read-only save err = %v, want ErrTeamRootReadOnly", err)
	}
}
