package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
)

func TestHostHarnessWorkerCLIValidationAndListProfiles(t *testing.T) {
	t.Run("list-profiles from env JSON", func(t *testing.T) {
		raw := `[{"profile_id":"claude-local","vendor":"claude","display_name":"Claude Code","transport":"cli_exec","command":"/usr/bin/true","supports_turing_mcp_only":true}]`
		var stdout, stderr bytes.Buffer
		code := runMain([]string{"--list-profiles"}, func(k string) string {
			if k == "TURING_HARNESS_PROFILES_JSON" {
				return raw
			}
			return ""
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr=%q", code, stderr.String())
		}
		var profiles []harnessworker.Profile
		if err := json.Unmarshal(stdout.Bytes(), &profiles); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(profiles) != 1 || profiles[0].ProfileID != "claude-local" {
			t.Fatalf("profiles = %+v", profiles)
		}
	})

	t.Run("list-profiles from profiles-file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "profiles.json")
		raw := `[{"profile_id":"copilot-local","vendor":"copilot","display_name":"Copilot","transport":"acp_stdio","command":"/usr/bin/true","supports_turing_mcp_only":true}]`
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := runMain([]string{"--profiles-file", path, "--list-profiles"}, func(string) string { return "" }, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr=%q", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "copilot-local") {
			t.Fatalf("unexpected stdout: %q", stdout.String())
		}
	})

	t.Run("refuses startup without runtime token or profiles", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runMain(nil, func(string) string { return "" }, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		if !strings.Contains(stderr.String(), "TURING_RUNTIME_TOKEN") {
			t.Fatalf("expected TURING_RUNTIME_TOKEN error, got %q", stderr.String())
		}
	})

	t.Run("refuses MCP bridge without explicit allowed tools", func(t *testing.T) {
		raw := `[{"profile_id":"claude-local","vendor":"claude","display_name":"Claude Code","transport":"cli_exec","command":"/usr/bin/true","supports_turing_mcp_only":true}]`
		var stdout, stderr bytes.Buffer
		code := runMain(nil, func(k string) string {
			switch k {
			case "TURING_HARNESS_PROFILES_JSON":
				return raw
			case "TURING_RUNTIME_TOKEN":
				return "runtime-tok"
			case "TURING_HARNESS_MCP_BRIDGE_URL":
				return "http://127.0.0.1:3002/mcp"
			case "TURING_HARNESS_MCP_BRIDGE_TOKEN":
				return "bridge-tok"
			default:
				return ""
			}
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS") {
			t.Fatalf("exit=%d stderr=%q, want exit 1 mentioning TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS", code, stderr.String())
		}
	})
}
