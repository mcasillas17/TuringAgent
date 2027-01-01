package teamfiles

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
)

// init.sh copies these tracked templates into team/ on a fresh install, so a
// template the loader rejects would ship a broken specialist to every user.
// F8 also requires shippedTemplates in editor.go to stay byte-for-byte in sync
// with scripts/team-templates/ so "Default updated" classification stays honest.
func TestShippedSeedTemplatesLoadAsSpecified(t *testing.T) {
	root := filepath.Join("..", "..", "..", "scripts", "team-templates")
	profiles, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	for id, embedded := range shippedTemplates {
		diskBytes, readErr := os.ReadFile(filepath.Join(root, id, agentFileName))
		if readErr != nil {
			t.Fatalf("read shipped template %s: %v", id, readErr)
		}
		if string(diskBytes) != embedded {
			t.Fatalf("scripts/team-templates/%s/AGENT.md drifted from teamfiles.shippedTemplates (update shippedTemplates and append the new hash to shippedTemplateHashHistory)", id)
		}
		currentHash := rootedfile.ContentHash(diskBytes)
		history := shippedTemplateHashHistory[id]
		if len(history) == 0 || history[len(history)-1] != currentHash {
			t.Fatalf("shippedTemplateHashHistory[%q] must end with current hash %s (append new hash while keeping all historical hashes intact)", id, currentHash)
		}
		seen := make(map[string]bool, len(history))
		for _, h := range history {
			if seen[h] {
				t.Fatalf("shippedTemplateHashHistory[%q] contains duplicate hash %s", id, h)
			}
			seen[h] = true
		}
	}
	type want struct {
		tools        []string
		requires     []string
		memory       string
		maxToolCalls int
	}
	expected := map[string]want{
		"dev": {
			tools:  []string{"files.*", "github.*", "system.*"},
			memory: MemoryNone,
		},
		"inbox": {
			tools:    []string{"caldav.*", "gcal.*", "gmail.*", "imap.*", "m365.*", "slack.*"},
			requires: []string{"caldav.*|gcal.*|gmail.*|imap.*|m365.*|slack.*"},
			memory:   MemoryRead,
		},
		"research": {
			tools:        []string{"files.*", "memory.read", "memory.search", "skill_view", "skills_list", "system.time", "web.*"},
			memory:       MemoryRead,
			maxToolCalls: 10,
		},
	}
	if len(profiles) != len(expected) {
		t.Fatalf("seed profiles = %d, want %d", len(profiles), len(expected))
	}
	for _, profile := range profiles {
		if profile.ParseError != "" {
			t.Fatalf("seed %s does not load: %s", profile.ID, profile.ParseError)
		}
		w, ok := expected[profile.ID]
		if !ok {
			t.Fatalf("unexpected seed %q", profile.ID)
		}
		if !slices.Equal(profile.Tools, w.tools) || !slices.Equal(profile.Requires, w.requires) ||
			profile.Memory != w.memory || profile.MaxToolCalls != w.maxToolCalls || profile.Model != "" ||
			len(profile.Skills) != 0 || profile.Emoji == "" || profile.Instructions == "" {
			t.Fatalf("seed %s = %+v", profile.ID, profile)
		}
	}
}
