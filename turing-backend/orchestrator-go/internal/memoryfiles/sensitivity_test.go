package memoryfiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSensitivityFrontmatterParsingDefaultsAndRefusal(t *testing.T) {
	t.Run("omitted defaults to local_only for beliefs and remote_ok for pins", func(t *testing.T) {
		parsed, err := ParseNote("beliefs/plain.md", "---\ntitle: Plain\n---\nBody\n")
		if err != nil {
			t.Fatalf("ParseNote: %v", err)
		}
		if parsed.Sensitivity != "" {
			t.Fatalf("raw sensitivity = %q, want empty when omitted", parsed.Sensitivity)
		}
		if got := parsed.Sensitivity.EffectiveForBelief(); got != SensitivityLocalOnly {
			t.Fatalf("EffectiveForBelief = %q, want %q", got, SensitivityLocalOnly)
		}
		if got := parsed.Sensitivity.EffectiveForPinned(); got != SensitivityRemoteOK {
			t.Fatalf("EffectiveForPinned = %q, want %q", got, SensitivityRemoteOK)
		}
	})

	t.Run("valid classes round-trip", func(t *testing.T) {
		for _, want := range []NoteSensitivity{SensitivityLocalOnly, SensitivityRemoteOK, SensitivityAgentShareable} {
			parsed, err := ParseNote("beliefs/note.md", "---\nsensitivity: "+string(want)+"\n---\nBody\n")
			if err != nil {
				t.Fatalf("ParseNote(%s): %v", want, err)
			}
			if parsed.Sensitivity != want {
				t.Fatalf("sensitivity = %q, want %q", parsed.Sensitivity, want)
			}
		}
	})

	t.Run("invalid sensitivity fails closed as a per-note parse error", func(t *testing.T) {
		for _, content := range []string{
			"---\nsensitivity: public\n---\nBody\n",
			"---\nsensitivity: [local_only]\n---\nBody\n",
		} {
			if _, err := ParseNote("beliefs/bad.md", content); !errors.Is(err, ErrNoteParse) {
				t.Fatalf("ParseNote(%q) err = %v, want ErrNoteParse", content, err)
			}
		}
	})
}

func TestCreateInboxNoteDefaultsToLocalOnlyAndRewriteSplicesSensitivityPreservingComments(t *testing.T) {
	ctx := context.Background()
	vault := newTestVault(t)

	created, err := vault.CreateInboxNote(ctx, CreateInboxNoteRequest{
		Kind:         KindBelief,
		Title:        "Secret",
		Body:         "Local note.",
		EvidenceRefs: []string{"sess_1"},
	})
	if err != nil {
		t.Fatalf("CreateInboxNote: %v", err)
	}
	if created.Sensitivity != SensitivityLocalOnly {
		t.Fatalf("created sensitivity = %q, want %q", created.Sensitivity, SensitivityLocalOnly)
	}
	if !strings.Contains(created.Content, `sensitivity: "local_only"`) {
		t.Fatalf("created content missing sensitivity frontmatter:\n%s", created.Content)
	}

	beliefPath := filepath.Join(vault.Root(), BeliefsDirName, "custom.md")
	original := "---\n# keep my comment\nid: \"" + created.NoteID + "\"\ncustom_key: keep-me\n---\n\nUser prose.\n"
	if err := os.WriteFile(beliefPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	rewritten, err := vault.RewriteFrontmatterRefs(ctx, RewriteFrontmatterRefsRequest{
		RelPath:     BeliefsDirName + "/custom.md",
		Sensitivity: SensitivityRemoteOK,
	})
	if err != nil {
		t.Fatalf("RewriteFrontmatterRefs: %v", err)
	}
	if !rewritten.Changed {
		t.Fatal("expected sensitivity splice to report Changed=true")
	}
	if !strings.Contains(rewritten.Content, "# keep my comment") || !strings.Contains(rewritten.Content, "custom_key: keep-me") {
		t.Fatalf("splice lost user frontmatter:\n%s", rewritten.Content)
	}
	parsed, err := ParseNote(BeliefsDirName+"/custom.md", rewritten.Content)
	if err != nil {
		t.Fatalf("ParseNote after splice: %v", err)
	}
	if parsed.Sensitivity != SensitivityRemoteOK {
		t.Fatalf("parsed sensitivity = %q, want %q", parsed.Sensitivity, SensitivityRemoteOK)
	}
	if strings.TrimSpace(parsed.Body) != "User prose." {
		t.Fatalf("body = %q, want User prose.", parsed.Body)
	}
}

func TestPinnedDocumentsReadFrontmatterSensitivityAndFailClosedOnMalformedFrontmatter(t *testing.T) {
	ctx := context.Background()
	vault := newTestVault(t)

	// Explicit local_only frontmatter strips metadata from the pinned prompt
	// body while retaining the whole document in the editor view.
	personaRaw := "---\nsensitivity: local_only\n---\n\nSpeak plainly.\n"
	if err := os.WriteFile(filepath.Join(vault.Root(), PersonaFileName), []byte(personaRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	pinned := vault.LoadPersona(ctx)
	if !pinned.Available || pinned.Sensitivity != SensitivityLocalOnly {
		t.Fatalf("pinned = %+v, want available local_only", pinned)
	}
	if pinned.Content != "Speak plainly.\n" {
		t.Fatalf("pinned content = %q, want frontmatter stripped from prompt body", pinned.Content)
	}
	editable := vault.EditablePersona(ctx)
	if !editable.Available || editable.Sensitivity != SensitivityLocalOnly || editable.Content != personaRaw {
		t.Fatalf("editable = %+v, want full raw document with sensitivity", editable)
	}

	// Malformed sensitivity frontmatter fails closed (unavailable).
	if err := os.WriteFile(filepath.Join(vault.Root(), ProfileFileName), []byte("---\nsensitivity: invalid_class\n---\n\nAbout me.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	badProfile := vault.LoadProfile(ctx)
	if badProfile.Available || badProfile.Reason != UnavailableContentParse {
		t.Fatalf("bad profile = %+v, want unavailable content_parse_failed", badProfile)
	}
}
