package cli

import (
	"bytes"
	"encoding/json"
	"errors"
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
