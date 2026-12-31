package teamfiles

import (
	"strings"
	"testing"
)

func TestExternalAgentFrontmatterParsingAndRevision(t *testing.T) {
	base := scanOne(t, researchProfile)
	if base.ParseError != "" {
		t.Fatalf("base ParseError = %q", base.ParseError)
	}
	if base.ExternalAgent != "" {
		t.Fatalf("base ExternalAgent = %q, want empty", base.ExternalAgent)
	}

	// Setting external_agent parses cleanly and changes the authority revision.
	withClaude := strings.Replace(researchProfile, `model: ""`, `external_agent: "Claude Sonnet"`, 1)
	claude := scanOne(t, withClaude)
	if claude.ParseError != "" {
		t.Fatalf("claude ParseError = %q", claude.ParseError)
	}
	if claude.ExternalAgent != "Claude Sonnet" {
		t.Fatalf("ExternalAgent = %q, want Claude Sonnet", claude.ExternalAgent)
	}
	if claude.Revision == base.Revision {
		t.Fatal("adding external_agent must change the authority revision hash")
	}

	// Changing external_agent to another destination changes the authority revision.
	withGemini := strings.Replace(researchProfile, `model: ""`, `external_agent: "Gemini Pro"`, 1)
	gemini := scanOne(t, withGemini)
	if gemini.ParseError != "" {
		t.Fatalf("gemini ParseError = %q", gemini.ParseError)
	}
	if gemini.Revision == claude.Revision {
		t.Fatal("changing external_agent must change the authority revision hash")
	}

	// Declaring both model and external_agent is rejected as ambiguous.
	both := strings.Replace(researchProfile, `model: ""`, "model: qwen2.5:7b\nexternal_agent: Claude", 1)
	parsedBoth := scanOne(t, both)
	if !strings.Contains(parsedBoth.ParseError, "cannot declare both model and external_agent") {
		t.Fatalf("ParseError = %q, want mutual exclusivity error", parsedBoth.ParseError)
	}

	// Control characters and overlong values in external_agent are rejected.
	withControl := strings.Replace(researchProfile, `model: ""`, "external_agent: \"Claude\\x07\"", 1)
	parsedControl := scanOne(t, withControl)
	if parsedControl.ParseError == "" {
		t.Fatal("expected control character in external_agent to fail parse")
	}
	overlong := strings.Replace(researchProfile, `model: ""`, "external_agent: "+strings.Repeat("a", maxExternalAgentRunes+1), 1)
	parsedOverlong := scanOne(t, overlong)
	if parsedOverlong.ParseError == "" {
		t.Fatal("expected overlong external_agent to fail parse")
	}
}
