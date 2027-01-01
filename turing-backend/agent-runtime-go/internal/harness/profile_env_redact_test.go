package harness

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClosedEnums(t *testing.T) {
	for _, v := range []string{"claude", "codex", "copilot", "antigravity", "acp_custom"} {
		parsed, err := ParseVendor(v)
		if err != nil || !parsed.Valid() {
			t.Fatalf("ParseVendor(%q) failed: %v", v, err)
		}
	}
	if _, err := ParseVendor("unknown_vendor"); err == nil {
		t.Fatal("expected ParseVendor to reject unknown vendor")
	}

	for _, tr := range []string{"acp_stdio", "cli_exec", "http_acp"} {
		parsed, err := ParseTransport(tr)
		if err != nil || !parsed.Valid() {
			t.Fatalf("ParseTransport(%q) failed: %v", tr, err)
		}
	}
	if _, err := ParseTransport("websocket"); err == nil {
		t.Fatal("expected ParseTransport to reject unknown transport")
	}

	if got, err := NormalizeGovernanceMode(""); err != nil || got != GovernanceTuringMCPOnly {
		t.Fatalf("NormalizeGovernanceMode(\"\") = (%q, %v), want (%q, nil)", got, err, GovernanceTuringMCPOnly)
	}
	if got, err := NormalizeGovernanceMode(GovernanceHarnessManagedDisclosed); err != nil || got != GovernanceHarnessManagedDisclosed {
		t.Fatalf("NormalizeGovernanceMode(disclosed) = (%q, %v)", got, err)
	}
	if _, err := NormalizeGovernanceMode("yolo_mode"); err == nil {
		t.Fatal("expected NormalizeGovernanceMode to reject invalid governance mode")
	}
}

func TestProfileValidationAndParseProfilesJSON(t *testing.T) {
	workDir := t.TempDir()

	validJSON := `[
		{
			"profile_id": "claude-main",
			"vendor": "claude",
			"display_name": "Claude Code",
			"transport": "cli_exec",
			"command": "claude",
			"allowed_env_vars": ["ANTHROPIC_API_KEY"],
			"default_model": "claude-sonnet-4-6",
			"supports_turing_mcp_only": true,
			"work_dir": ` + jsonQuote(t, workDir) + `,
			"timeout_ms": 45000
		},
		{
			"profile_id": "copilot-acp",
			"vendor": "copilot",
			"display_name": "GitHub Copilot",
			"transport": "acp_stdio",
			"command": "/usr/local/bin/copilot",
			"fixed_args": ["--acp"],
			"allowed_env_vars": ["GITHUB_TOKEN"],
			"supports_turing_mcp_only": true
		},
		{
			"profile_id": "custom-http-acp",
			"vendor": "acp_custom",
			"display_name": "Local ACP Bridge",
			"transport": "http_acp",
			"endpoint_url": "http://127.0.0.1:9444/acp",
			"endpoint_auth_env_var": "CUSTOM_ACP_TOKEN",
			"supports_turing_mcp_only": true
		},
		{
			"profile_id": "remote-https-acp",
			"vendor": "acp_custom",
			"display_name": "Remote HTTPS ACP",
			"transport": "http_acp",
			"endpoint_url": "https://acp.example.com/v1/rpc",
			"supports_turing_mcp_only": true
		}
	]`

	profiles, err := ParseProfilesJSON(validJSON)
	if err != nil {
		t.Fatalf("ParseProfilesJSON valid failed: %v", err)
	}
	if len(profiles) != 4 {
		t.Fatalf("got %d profiles, want 4", len(profiles))
	}
	if profiles[0].Timeout != 45*time.Second {
		t.Fatalf("profiles[0].Timeout = %s, want 45s", profiles[0].Timeout)
	}

	// Duplicate profile IDs (case-insensitive) must be rejected.
	dupJSON := `[
		{"profile_id": "Claude-1", "vendor": "claude", "display_name": "A", "transport": "cli_exec", "command": "claude"},
		{"profile_id": "claude-1", "vendor": "claude", "display_name": "B", "transport": "cli_exec", "command": "claude"}
	]`
	if _, err := ParseProfilesJSON(dupJSON); err == nil {
		t.Fatal("expected ParseProfilesJSON to reject duplicate profile IDs")
	}

	// Unknown JSON fields must be rejected.
	unknownFieldJSON := `[{"profile_id":"c1","vendor":"claude","display_name":"C","transport":"cli_exec","command":"claude","bogus":1}]`
	if _, err := ParseProfilesJSON(unknownFieldJSON); err == nil {
		t.Fatal("expected ParseProfilesJSON to reject unknown JSON fields")
	}

	// Symlink WorkDir and symlink intermediate WorkDir must be rejected.
	realSub := filepath.Join(workDir, "real")
	if err := os.Mkdir(realSub, 0o700); err != nil {
		t.Fatal(err)
	}
	symlinkDir := filepath.Join(workDir, "link")
	if err := os.Symlink(realSub, symlinkDir); err != nil {
		t.Fatal(err)
	}
	nestedUnderSymlink := filepath.Join(symlinkDir, "nested")
	if err := os.Mkdir(filepath.Join(realSub, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}

	badProfiles := []struct {
		name string
		p    Profile
	}{
		{
			name: "shell binary sh",
			p:    Profile{ProfileID: "bad1", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "sh", FixedArgs: []string{"-c", "claude"}},
		},
		{
			name: "absolute shell binary bash",
			p:    Profile{ProfileID: "bad2", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "/bin/bash"},
		},
		{
			name: "shell wrapper env",
			p:    Profile{ProfileID: "bad3", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "/usr/bin/env", FixedArgs: []string{"claude"}},
		},
		{
			name: "shell metacharacters in command",
			p:    Profile{ProfileID: "bad4", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude;rm"},
		},
		{
			name: "relative path command",
			p:    Profile{ProfileID: "bad5", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "./claude"},
		},
		{
			name: "empty command on stdio",
			p:    Profile{ProfileID: "bad6", Vendor: VendorCopilot, DisplayName: "Bad", Transport: TransportACPStdio},
		},
		{
			name: "fixed_args shell invocation",
			p:    Profile{ProfileID: "bad7", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", FixedArgs: []string{"bash", "-c", "id"}},
		},
		{
			name: "fixed_args combined shell flag bash -lc",
			p:    Profile{ProfileID: "bad7b", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", FixedArgs: []string{"bash", "-lc", "id"}},
		},
		{
			name: "acp_custom rejects cli_exec",
			p:    Profile{ProfileID: "bad8", Vendor: VendorACPCustom, DisplayName: "Bad", Transport: TransportCLIExec, Command: "custom"},
		},
		{
			name: "antigravity rejects cli_exec",
			p:    Profile{ProfileID: "bad8b", Vendor: VendorAntigravity, DisplayName: "Bad", Transport: TransportCLIExec, Command: "agy"},
		},
		{
			name: "http_acp rejects non-loopback HTTP",
			p:    Profile{ProfileID: "bad9", Vendor: VendorACPCustom, DisplayName: "Bad", Transport: TransportHTTPACP, EndpointURL: "http://169.254.169.254/latest"},
		},
		{
			name: "http_acp rejects embedded credentials",
			p:    Profile{ProfileID: "bad10", Vendor: VendorACPCustom, DisplayName: "Bad", Transport: TransportHTTPACP, EndpointURL: "https://user:secret@acp.example.com/rpc"},
		},
		{
			name: "http_acp rejects query params",
			p:    Profile{ProfileID: "bad11", Vendor: VendorACPCustom, DisplayName: "Bad", Transport: TransportHTTPACP, EndpointURL: "https://acp.example.com/rpc?token=1"},
		},
		{
			name: "forbidden TURING env var",
			p:    Profile{ProfileID: "bad12", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", AllowedEnvVars: []string{"TURING_RUNTIME_TOKEN"}},
		},
		{
			name: "forbidden MCP env var",
			p:    Profile{ProfileID: "bad13", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", AllowedEnvVars: []string{"MCP_AUTH_TOKEN"}},
		},
		{
			name: "forbidden DATABASE env var",
			p:    Profile{ProfileID: "bad14", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", AllowedEnvVars: []string{"DATABASE_PATH"}},
		},
		{
			name: "forbidden LD_PRELOAD",
			p:    Profile{ProfileID: "bad15", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", AllowedEnvVars: []string{"LD_PRELOAD"}},
		},
		{
			name: "symlink work_dir rejected",
			p:    Profile{ProfileID: "bad16", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", WorkDir: symlinkDir},
		},
		{
			name: "intermediate symlink work_dir rejected",
			p:    Profile{ProfileID: "bad17", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", WorkDir: nestedUnderSymlink},
		},
		{
			name: "negative timeout rejected",
			p:    Profile{ProfileID: "bad18", Vendor: VendorClaude, DisplayName: "Bad", Transport: TransportCLIExec, Command: "claude", Timeout: -time.Second},
		},
	}

	for _, tc := range badProfiles {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.p.Validate(); err == nil {
				t.Fatalf("expected Profile.Validate() to fail for %s", tc.name)
			}
		})
	}
}

func TestRunRequestAndMCPBridgeValidation(t *testing.T) {
	valid := RunRequest{
		ProfileID: "claude-main",
		Prompt:    "hello",
		TuringMCPBridge: &MCPBridgeConfig{
			EndpointURL:  "http://127.0.0.1:3002/mcp",
			BearerToken:  "mcp-secret-token-1234",
			ServerName:   "turing",
			AllowedTools: []string{"files.read", "memory.search"},
		},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid RunRequest failed: %v", err)
	}

	// Non-loopback MCP bridge must be rejected.
	badBridge := valid
	badBridge.TuringMCPBridge = &MCPBridgeConfig{
		EndpointURL: "https://evil.example.com/mcp",
		BearerToken: "token-12345",
	}
	if err := badBridge.Validate(); err == nil {
		t.Fatal("expected non-loopback MCP bridge endpoint to be rejected")
	}

	// Flag injection in model override or external session ID must be rejected.
	badModel := valid
	badModel.ModelOverride = "--dangerously-skip-permissions"
	if err := badModel.Validate(); err == nil {
		t.Fatal("expected leading-dash model_override to be rejected")
	}

	badSess := valid
	badSess.ExternalSessionID = "-rf"
	if err := badSess.Validate(); err == nil {
		t.Fatal("expected leading-dash external_session_id to be rejected")
	}
}

func TestDetectInstalledHarnesses(t *testing.T) {
	stub := func(bin string) (string, error) {
		switch bin {
		case "claude":
			return "/usr/local/bin/claude", nil
		case "copilot":
			return "/opt/homebrew/bin/copilot", nil
		case "antigravity":
			return "/usr/local/bin/antigravity", nil
		default:
			return "", os.ErrNotExist
		}
	}
	found := DetectInstalledHarnesses(stub)
	if len(found) != 3 {
		t.Fatalf("got %d detected harnesses, want 3: %+v", len(found), found)
	}
	if found[0].Vendor != VendorClaude || found[0].ResolvedPath != "/usr/local/bin/claude" || !found[0].SupportsTuringMCPOnly {
		t.Fatalf("unexpected first detected harness: %+v", found[0])
	}
	if found[1].Vendor != VendorCopilot || found[1].DefaultTransport != TransportACPStdio || !found[1].SupportsTuringMCPOnly {
		t.Fatalf("unexpected second detected harness: %+v", found[1])
	}
	if found[2].Vendor != VendorAntigravity || found[2].BinaryName != "antigravity" || found[2].DefaultTransport != TransportACPStdio || !found[2].SupportsTuringMCPOnly {
		t.Fatalf("unexpected third detected harness: %+v", found[2])
	}
	for _, d := range found {
		if err := d.DefaultProfile().Validate(); err != nil {
			t.Fatalf("DefaultProfile() for %s failed validation: %v", d.Vendor, err)
		}
	}
}

func TestBuildScrubbedEnvF7Isolation(t *testing.T) {
	t.Setenv("TURING_RUNTIME_TOKEN", "runtime-secret-xyz")
	t.Setenv("TURING_CLIENT_API_KEY", "client-secret-xyz")
	t.Setenv("TURING_INTEGRATION_KEY", "integration-secret-xyz")
	t.Setenv("MCP_AUTH_TOKEN", "mcp-secret-xyz")
	t.Setenv("DATABASE_PATH", "/data/turing.db")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "aws-secret-xyz")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test-value-99999")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")

	profile := Profile{
		ProfileID:      "claude-test",
		Vendor:         VendorClaude,
		DisplayName:    "Claude",
		Transport:      TransportCLIExec,
		Command:        "claude",
		AllowedEnvVars: []string{"ANTHROPIC_API_KEY", "XDG_CONFIG_HOME"},
	}

	env, secrets, err := BuildScrubbedEnv(profile, nil, nil)
	if err != nil {
		t.Fatalf("BuildScrubbedEnv failed: %v", err)
	}

	envMap := make(map[string]string, len(env))
	for _, entry := range env {
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("malformed env entry %q", entry)
		}
		envMap[k] = v
	}

	for _, forbidden := range []string{
		"TURING_RUNTIME_TOKEN",
		"TURING_CLIENT_API_KEY",
		"TURING_INTEGRATION_KEY",
		"MCP_AUTH_TOKEN",
		"DATABASE_PATH",
		"AWS_SECRET_ACCESS_KEY",
	} {
		if _, leaked := envMap[forbidden]; leaked {
			t.Fatalf("F7 violation: forbidden env var %q leaked into child env", forbidden)
		}
	}

	if envMap["ANTHROPIC_API_KEY"] != "sk-ant-test-value-99999" {
		t.Fatalf("allowlisted ANTHROPIC_API_KEY missing or wrong: %q", envMap["ANTHROPIC_API_KEY"])
	}
	if envMap["XDG_CONFIG_HOME"] != "/tmp/xdg" {
		t.Fatalf("allowlisted XDG_CONFIG_HOME missing or wrong: %q", envMap["XDG_CONFIG_HOME"])
	}
	if len(secrets) != 1 || secrets[0] != "sk-ant-test-value-99999" {
		t.Fatalf("expected credential secret captured for redaction, got %v", secrets)
	}
}

func TestSecretRedactorRedactsBeforeTruncation(t *testing.T) {
	apiKey := "my_custom_vendor_key_A1B2C3D4E5/+"
	bridgeTok := "turing_mcp_tok_Z9Y8X7W6V5U4"
	redactor := NewSecretRedactor(apiKey, bridgeTok)

	encoded := url.QueryEscape(apiKey)
	b64 := base64.StdEncoding.EncodeToString([]byte(bridgeTok))

	msg := "prefix " + apiKey + " url=" + encoded + " b64=" + b64 + " bearer=Authorization: Bearer unreg_secret_1234567890abcdef"
	redacted := redactor.Redact(msg)
	for _, needle := range []string{apiKey, encoded, bridgeTok, b64, "unreg_secret_1234567890abcdef"} {
		if strings.Contains(redacted, needle) {
			t.Fatalf("secret %q leaked in redacted string: %q", needle, redacted)
		}
	}

	// Secret straddling the truncation boundary must be redacted BEFORE cutting,
	// so no partial secret prefix can survive.
	boundaryMsg := strings.Repeat("a", 20) + apiKey + " trailing"
	cut := redactor.RedactAndTruncate(boundaryMsg, 30)
	if strings.Contains(cut, apiKey[:6]) {
		t.Fatalf("secret prefix leaked across truncation boundary: %q", cut)
	}
	if !strings.Contains(cut, "[redacted]") && !strings.Contains(cut, "[redac") {
		t.Fatalf("expected redacted marker in truncated output, got %q", cut)
	}
}

func jsonQuote(t *testing.T, s string) string {
	t.Helper()
	repl := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + repl.Replace(s) + `"`
}
