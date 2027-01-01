package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessprofile"
)

func TestHarnessDetectCommand(t *testing.T) {
	t.Run("no binaries found", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		env := Env{
			Stdout:  &stdout,
			Stderr:  &stderr,
			Geteuid: func() int { return 1000 },
			LookPath: func(string) (string, error) {
				return "", errors.New("not found")
			},
		}
		if code := Main([]string{"harness", "detect"}, env); code != 0 {
			t.Fatalf("exit code = %d, stderr=%q", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "No external agent harness CLIs found") {
			t.Fatalf("unexpected stdout: %q", stdout.String())
		}
	})

	t.Run("detected claude and copilot text and json", func(t *testing.T) {
		fakeLookPath := func(name string) (string, error) {
			switch name {
			case "claude":
				return "/usr/local/bin/claude", nil
			case "copilot":
				return "/opt/homebrew/bin/copilot", nil
			default:
				return "", errors.New("not found")
			}
		}

		var textOut, textErr bytes.Buffer
		env := Env{
			Stdout:   &textOut,
			Stderr:   &textErr,
			Geteuid:  func() int { return 1000 },
			LookPath: fakeLookPath,
		}
		if code := Main([]string{"harness", "detect"}, env); code != 0 {
			t.Fatalf("text exit code = %d, stderr=%q", code, textErr.String())
		}
		for _, want := range []string{"Claude Code", "GitHub Copilot", "claude-local", "copilot-local", "TURING_AGENT_HARNESS_ENABLED=true"} {
			if !strings.Contains(textOut.String(), want) {
				t.Fatalf("stdout missing %q:\n%s", want, textOut.String())
			}
		}

		var jsonOut, jsonErr bytes.Buffer
		env.Stdout = &jsonOut
		env.Stderr = &jsonErr
		if code := Main([]string{"harness", "detect", "--json"}, env); code != 0 {
			t.Fatalf("json exit code = %d, stderr=%q", code, jsonErr.String())
		}
		var profiles []harnessprofile.Profile
		if err := json.Unmarshal(jsonOut.Bytes(), &profiles); err != nil {
			t.Fatalf("unmarshal json output: %v\n%s", err, jsonOut.String())
		}
		if len(profiles) != 2 || profiles[0].ProfileID != "claude-local" || profiles[1].ProfileID != "copilot-local" {
			t.Fatalf("unexpected profiles: %+v", profiles)
		}
	})

	t.Run("unknown subcommand returns usage error", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		env := Env{Stdout: &stdout, Stderr: &stderr, Geteuid: func() int { return 1000 }}
		if code := Main([]string{"harness", "bogus"}, env); code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
	})
}

func TestHarnessStatusCommand(t *testing.T) {
	t.Run("disabled with empty profiles and detected host CLIs", func(t *testing.T) {
		h := newHarness(t)
		h.writeEnv(fullEnv())
		h.LookPath = func(name string) (string, error) {
			if name == "claude" {
				return "/usr/local/bin/claude", nil
			}
			return "", errors.New("not found")
		}

		if code := h.run("harness", "status"); code != 0 {
			t.Fatalf("exit = %d, want 0; out:\n%s\nerr:\n%s", code, h.out, h.errOut)
		}
		out := h.out.String()
		for _, want := range []string{
			"Routing:     off",
			"Profiles:    0 configured",
			"MCP bridge:  not configured",
			"Host CLIs:   1 detected on PATH",
			"Claude Code",
			"available to add",
			"claude-local",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q:\n%s", want, out)
			}
		}
		h.noSecrets()
	})

	t.Run("enabled with stdio and http_acp profiles, MCP bridge, and zero secret leakage", func(t *testing.T) {
		h := newHarness(t)
		const bridgeToken = "sk-CANARY-BRIDGE-SECRET-TOKEN"
		binDir := t.TempDir()
		claudeBin := filepath.Join(binDir, "claude")
		if err := os.WriteFile(claudeBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		copilotBin := filepath.Join(binDir, "copilot")
		if err := os.WriteFile(copilotBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}

		h.writeEnv(fullEnv(
			"TURING_AGENT_HARNESS_ENABLED=true",
			`TURING_HARNESS_PROFILES_JSON=[`+
				`{"profile_id":"claude-local","vendor":"claude","display_name":"Claude Code","transport":"cli_exec","command":"`+claudeBin+`","fixed_args":["--secret","CANARY-ARG"],"default_model":"claude-sonnet-4","supports_turing_mcp_only":true},`+
				`{"profile_id":"codex-missing","vendor":"codex","display_name":"Codex","transport":"cli_exec","command":"codex","supports_turing_mcp_only":false},`+
				`{"profile_id":"remote-acp","vendor":"acp_custom","display_name":"Custom ACP","transport":"http_acp","endpoint_url":"https://acp.example.com/v1/acp","endpoint_auth_env_var":"ACP_TOKEN","supports_turing_mcp_only":true}`+
				`]`,
			"TURING_HARNESS_MCP_BRIDGE_URL=http://127.0.0.1:3002/mcp",
			"TURING_HARNESS_MCP_BRIDGE_TOKEN="+bridgeToken,
			"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS=turing.memory.search, turing.memory.read",
		))
		h.LookPath = func(name string) (string, error) {
			switch name {
			case "claude":
				return claudeBin, nil
			case "copilot":
				return copilotBin, nil
			default:
				return "", errors.New("not found")
			}
		}

		if code := h.run("harness", "status"); code != 0 {
			t.Fatalf("exit = %d, want 0; out:\n%s\nerr:\n%s", code, h.out, h.errOut)
		}
		out := h.out.String()
		for _, want := range []string{
			"Routing:     on (TURING_AGENT_HARNESS_ENABLED=true)",
			"Profiles:    3 configured",
			"claude-local",
			"vendor=claude",
			"transport=cli_exec",
			"default_model=claude-sonnet-4",
			"turing_mcp_only=true",
			"command=resolved",
			"codex-missing",
			"command=not found on PATH",
			"remote-acp",
			"endpoint=valid (acp.example.com)",
			"MCP bridge:  configured (from .env; host=127.0.0.1:3002, token=set, allowed_tools=2)",
			"Host CLIs:   2 detected on PATH",
			"Claude Code",
			"configured (claude-local)",
			"GitHub Copilot",
			"available to add",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q:\n%s", want, out)
			}
		}
		h.noSecrets()
		h.noOutputContains(bridgeToken, "CANARY-ARG", claudeBin, copilotBin)
	})

	t.Run("production nil LookPath resolves existing absolute command and flags missing absolute command", func(t *testing.T) {
		h := newHarness(t)
		h.LookPath = nil
		binDir := t.TempDir()
		existingBin := filepath.Join(binDir, "claude")
		if err := os.WriteFile(existingBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		missingBin := filepath.Join(binDir, "does-not-exist-codex")
		h.writeEnv(fullEnv(
			"TURING_AGENT_HARNESS_ENABLED=false",
			`TURING_HARNESS_PROFILES_JSON=[`+
				`{"profile_id":"claude-exists","vendor":"claude","display_name":"Claude","transport":"cli_exec","command":"`+existingBin+`"},`+
				`{"profile_id":"codex-absent","vendor":"codex","display_name":"Codex","transport":"cli_exec","command":"`+missingBin+`"}`+
				`]`,
		))

		if code := h.run("harness", "status"); code != 0 {
			t.Fatalf("exit = %d, want 0; out:\n%s", code, h.out)
		}
		out := h.out.String()
		var sawExists, sawAbsent bool
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "  - claude-exists ") {
				sawExists = true
				if !strings.Contains(line, "command=resolved") {
					t.Errorf("claude-exists line = %q, want command=resolved", line)
				}
			}
			if strings.HasPrefix(line, "  - codex-absent ") {
				sawAbsent = true
				if !strings.Contains(line, "command=not found on PATH") {
					t.Errorf("codex-absent line = %q, want command=not found on PATH", line)
				}
			}
		}
		if !sawExists || !sawAbsent {
			t.Fatalf("missing expected profile lines (sawExists=%v, sawAbsent=%v):\n%s", sawExists, sawAbsent, out)
		}
		h.noOutputContains(existingBin, missingBin)
	})

	t.Run("reads MCP bridge fallback from host environment without mixing sources or leaking token", func(t *testing.T) {
		h := newHarness(t)
		const bridgeToken = "sk-CANARY-HOST-ENV-BRIDGE-TOKEN"
		h.writeEnv(fullEnv("TURING_AGENT_HARNESS_ENABLED=true"))
		h.LookPath = func(string) (string, error) { return "", errors.New("not found") }
		h.Getenv = func(key string) string {
			switch key {
			case "TURING_HARNESS_MCP_BRIDGE_URL":
				return "http://127.0.0.1:3002/mcp"
			case "TURING_HARNESS_MCP_BRIDGE_TOKEN":
				return bridgeToken
			case "TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS":
				return "turing.memory.search"
			default:
				return ""
			}
		}

		if code := h.run("harness", "status"); code != 0 {
			t.Fatalf("exit = %d, want 0; out:\n%s", code, h.out)
		}
		out := h.out.String()
		if !strings.Contains(out, "MCP bridge:  configured (from shell env; host=127.0.0.1:3002, token=set, allowed_tools=1)") {
			t.Errorf("stdout missing bridge summary:\n%s", out)
		}
		if !strings.Contains(out, "warning: TURING_AGENT_HARNESS_ENABLED=true, but no profiles are configured") {
			t.Errorf("stdout missing zero-profile warning:\n%s", out)
		}
		h.noOutputContains(bridgeToken)

		// Never merge URL from .env with token from shell env.
		h2 := newHarness(t)
		h2.LookPath = func(string) (string, error) { return "", errors.New("not found") }
		h2.writeEnv(fullEnv(
			"TURING_AGENT_HARNESS_ENABLED=true",
			"TURING_HARNESS_MCP_BRIDGE_URL=http://127.0.0.1:3002/mcp",
			"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS=turing.memory.search",
		))
		h2.Getenv = func(key string) string {
			if key == "TURING_HARNESS_MCP_BRIDGE_TOKEN" {
				return bridgeToken
			}
			return ""
		}
		if code := h2.run("harness", "status"); code != 1 {
			t.Fatalf("split-source bridge exit = %d, want 1; out:\n%s", code, h2.out)
		}
		if !strings.Contains(h2.out.String(), "MCP bridge:  malformed (from .env; host=127.0.0.1:3002, token=missing, allowed_tools=1)") {
			t.Errorf("split-source bridge stdout:\n%s", h2.out)
		}
		h2.noOutputContains(bridgeToken)
	})

	t.Run("invalid TURING_HARNESS_PROFILES_JSON exits 1", func(t *testing.T) {
		for _, enabled := range []string{"false", "true"} {
			t.Run("enabled="+enabled, func(t *testing.T) {
				h := newHarness(t)
				h.LookPath = func(string) (string, error) { return "", errors.New("not found") }
				h.writeEnv(fullEnv(
					"TURING_AGENT_HARNESS_ENABLED="+enabled,
					"TURING_HARNESS_PROFILES_JSON={broken",
				))

				if code := h.run("harness", "status"); code != 1 {
					t.Fatalf("exit = %d, want 1; out:\n%s", code, h.out)
				}
				if !strings.Contains(h.out.String(), "Profiles:    INVALID") {
					t.Errorf("stdout = %q, want Profiles: INVALID", h.out)
				}
			})
		}
	})

	t.Run("malformed MCP bridge branches exit 1 when enabled and 0 when disabled without leaking secrets", func(t *testing.T) {
		const secretToken = "sk-CANARY-MALFORMED-BRIDGE"
		for _, tc := range []struct {
			enabled  string
			wantCode int
		}{
			{"true", 1},
			{"false", 0},
		} {
			t.Run("enabled="+tc.enabled, func(t *testing.T) {
				h := newHarness(t)
				h.LookPath = func(string) (string, error) { return "", errors.New("not found") }
				h.writeEnv(fullEnv(
					"TURING_AGENT_HARNESS_ENABLED="+tc.enabled,
					"TURING_HARNESS_MCP_BRIDGE_URL=https://evil.example.com/mcp?secret=CANARY-URL-SECRET",
					"TURING_HARNESS_MCP_BRIDGE_TOKEN="+secretToken,
				))

				if code := h.run("harness", "status"); code != tc.wantCode {
					t.Fatalf("exit = %d, want %d; out:\n%s", code, tc.wantCode, h.out)
				}
				out := h.out.String()
				if !strings.Contains(out, "MCP bridge:  malformed (from .env; url=invalid, token=set, allowed_tools=0 (missing))") {
					t.Errorf("stdout missing malformed bridge line:\n%s", out)
				}
				h.noOutputContains(secretToken, "CANARY-URL-SECRET", "evil.example.com")
			})
		}

		// Invalid token (embedded space) and invalid tool name (shell metachars).
		h := newHarness(t)
		h.LookPath = func(string) (string, error) { return "", errors.New("not found") }
		h.writeEnv(fullEnv("TURING_AGENT_HARNESS_ENABLED=true"))
		h.Getenv = func(key string) string {
			switch key {
			case "TURING_HARNESS_MCP_BRIDGE_URL":
				return "http://127.0.0.1:3002/mcp"
			case "TURING_HARNESS_MCP_BRIDGE_TOKEN":
				return "bad CANARY-SPACED-TOKEN"
			case "TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS":
				return "turing.memory.search,bad tool;CANARY-BAD-TOOL"
			default:
				return ""
			}
		}
		if code := h.run("harness", "status"); code != 1 {
			t.Fatalf("invalid token/tools exit = %d, want 1; out:\n%s", code, h.out)
		}
		if !strings.Contains(h.out.String(), "MCP bridge:  malformed (from shell env; host=127.0.0.1:3002, token=invalid, allowed_tools=invalid)") {
			t.Errorf("invalid token/tools stdout:\n%s", h.out)
		}
		h.noOutputContains("CANARY-SPACED-TOKEN", "CANARY-BAD-TOOL")
	})

	t.Run("malformed or non-canonical TURING_AGENT_HARNESS_ENABLED exits 1", func(t *testing.T) {
		for _, val := range []string{"TRUE", "True", "sometimes"} {
			t.Run(val, func(t *testing.T) {
				h := newHarness(t)
				h.LookPath = func(string) (string, error) { return "", errors.New("not found") }
				h.writeEnv(fullEnv("TURING_AGENT_HARNESS_ENABLED=" + val))

				if code := h.run("harness", "status"); code != 1 {
					t.Fatalf("val=%q: exit = %d, want 1; out:\n%s", val, code, h.out)
				}
				if !strings.Contains(h.out.String(), "Routing:     INVALID") {
					t.Errorf("val=%q: stdout = %q", val, h.out)
				}
			})
		}
	})

	t.Run("missing dotenv exits 1 and unexpected args exit 2", func(t *testing.T) {
		h := newHarness(t)
		h.removeEnv()
		if code := h.run("harness", "status"); code != 1 {
			t.Fatalf("missing .env exit = %d, want 1", code)
		}

		h2 := newHarness(t)
		if code := h2.run("harness", "status", "extra"); code != 2 {
			t.Fatalf("extra arg exit = %d, want 2", code)
		}
	})
}
