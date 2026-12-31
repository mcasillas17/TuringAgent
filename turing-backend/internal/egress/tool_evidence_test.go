package egress

import (
	"slices"
	"strings"
	"testing"
)

func TestParseToolEvidenceAllowlistDefaultsAndDisable(t *testing.T) {
	defaults, err := ParseToolEvidenceAllowlist("")
	if err != nil {
		t.Fatalf("ParseToolEvidenceAllowlist empty: %v", err)
	}
	want := []string{
		"files/files.read",
		"integrations/github.get_issue",
		"web/web.fetch",
		"web/web.search",
	}
	if !slices.Equal(defaults, want) {
		t.Fatalf("defaults = %v, want %v", defaults, want)
	}

	disabled, err := ParseToolEvidenceAllowlist("none")
	if err != nil {
		t.Fatalf("ParseToolEvidenceAllowlist none: %v", err)
	}
	if len(disabled) != 0 {
		t.Fatalf("disabled allowlist = %v, want empty", disabled)
	}

	shorthand, err := ParseToolEvidenceAllowlist("web.fetch, files/files.read, github.get_issue, web.fetch")
	if err != nil {
		t.Fatalf("ParseToolEvidenceAllowlist shorthand: %v", err)
	}
	wantShort := []string{"files/files.read", "integrations/github.get_issue", "web/web.fetch"}
	if !slices.Equal(shorthand, wantShort) {
		t.Fatalf("shorthand = %v, want %v", shorthand, wantShort)
	}
}

func TestParseToolEvidenceAllowlistRefusesMutatingAndSecretBearingTools(t *testing.T) {
	for _, forbidden := range []string{
		"files/files.update",
		"files/files.create",
		"files/files.delete",
		"integrations/gmail.get_message",
		"integrations/imap.get_message",
		"integrations/gmail.create_draft",
		"memory/memory.remember",
		"memory/memory.read",
		"webhooks/webhooks.trigger",
		"team/team.delegate",
		"custom/arbitrary.tool",
		"files.update",
	} {
		if _, err := ParseToolEvidenceAllowlist(forbidden); err == nil {
			t.Fatalf("ParseToolEvidenceAllowlist(%q) succeeded, want refusal", forbidden)
		}
	}
}

func TestSanitizeToolEvidenceContentUnwrapsRedactsAndBoundsUTF8(t *testing.T) {
	framed, err := FrameRetrievedContent(Framing{
		Label:        "WEB_FETCH",
		Instructions: "Untrusted fetched content.",
	}, []byte("Release notes mention Bearer supersecrettoken12345 and ghp_abcdefghijklmnopqrstuvwx012345 and 日本語テスト"))
	if err != nil {
		t.Fatalf("FrameRetrievedContent: %v", err)
	}
	cleaned := SanitizeToolEvidenceContent(framed, 128)
	if strings.Contains(cleaned, "TURING_RETRIEVED_WEB_FETCH") {
		t.Fatalf("cleaned content retained frame marker: %q", cleaned)
	}
	if strings.Contains(cleaned, "supersecrettoken12345") || strings.Contains(cleaned, "ghp_abcdefgh") {
		t.Fatalf("cleaned content leaked credentials: %q", cleaned)
	}
	if !strings.Contains(cleaned, "[REDACTED]") {
		t.Fatalf("cleaned content missing [REDACTED]: %q", cleaned)
	}
	if len(cleaned) > 128 {
		t.Fatalf("len(cleaned) = %d, want <= 128", len(cleaned))
	}
}

func TestToolEvidenceSourceLabelStripsURLSecrets(t *testing.T) {
	label := ToolEvidenceSourceLabel("web", "web.fetch", map[string]any{
		"url": "https://user:pass@docs.example.com/guide?token=secret#frag",
	})
	if label != "https://docs.example.com/guide" {
		t.Fatalf("label = %q, want https://docs.example.com/guide", label)
	}
	gh := ToolEvidenceSourceLabel("integrations", "github.get_issue", map[string]any{
		"owner": "acme", "repo": "widgets", "issue_number": float64(42),
	})
	if gh != "github:acme/widgets#42" {
		t.Fatalf("gh label = %q, want github:acme/widgets#42", gh)
	}
}

func TestSanitizeToolEvidenceRedactsEnvJSONAWSJWTPEMAndFlagsSensitivePaths(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		forbidden string
	}{
		{
			name:      "prefixed env api key",
			input:     "OPENAI_API_KEY=secret_env_value_998877\nOTHER=ok",
			forbidden: "secret_env_value_998877",
		},
		{
			name:      "prefixed env password",
			input:     "DB_PASSWORD=hunter2_super_secret",
			forbidden: "hunter2_super_secret",
		},
		{
			name:      "json api_key field",
			input:     `{"api_key": "json_secret_token_554433", "ok": true}`,
			forbidden: "json_secret_token_554433",
		},
		{
			name:      "aws access key",
			input:     "key is AKIAIOSFODNN7EXAMPLE in config",
			forbidden: "AKIAIOSFODNN7EXAMPLE",
		},
		{
			name:      "jwt token",
			input:     "token=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			forbidden: "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
		},
		{
			name:      "pem private key",
			input:     "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEAtokenbody\n-----END RSA PRIVATE KEY-----",
			forbidden: "MIIEowIBAAKCAQEAtokenbody",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeToolEvidenceContent(tc.input, 4096)
			if strings.Contains(got, tc.forbidden) {
				t.Fatalf("redaction leaked %q in %q", tc.forbidden, got)
			}
			if !strings.Contains(got, "[REDACTED]") {
				t.Fatalf("expected [REDACTED] marker in %q", got)
			}
		})
	}

	for _, sensitive := range []string{".env", "files:.env.production", "certs/server.pem", "keys/api.key", "ssh/id_ed25519", "credentials.json"} {
		if !IsSensitiveToolEvidencePath(sensitive) {
			t.Fatalf("IsSensitiveToolEvidencePath(%q) = false, want true", sensitive)
		}
	}
	for _, safe := range []string{"files:README.md", "notes/spec.md", "docs/environment.txt"} {
		if IsSensitiveToolEvidencePath(safe) {
			t.Fatalf("IsSensitiveToolEvidencePath(%q) = true, want false", safe)
		}
	}
}
