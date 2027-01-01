package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessprofile"
)

func (e Env) harness(_ context.Context, args []string) int {
	if len(args) == 0 {
		return e.usageError("usage: ./turing harness detect [--json]")
	}
	switch args[0] {
	case "detect":
		return e.harnessDetect(args[1:])
	default:
		return e.usageError("unknown harness subcommand; run ./turing harness detect [--json]")
	}
}

func (e Env) harnessDetect(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		default:
			return e.usageError("usage: ./turing harness detect [--json]")
		}
	}

	detected := harnessprofile.DetectInstalledHarnesses(e.LookPath)
	profiles := make([]harnessprofile.Profile, 0, len(detected))
	for _, item := range detected {
		profiles = append(profiles, item.DefaultProfile())
	}

	if asJSON {
		enc := json.NewEncoder(e.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(profiles); err != nil {
			return e.fail("encode detected harness profiles: %v", err)
		}
		return 0
	}

	if len(detected) == 0 {
		_, _ = io.WriteString(e.Stdout, "No external agent harness CLIs found on PATH (checked: claude, codex, copilot, antigravity).\n")
		_, _ = io.WriteString(e.Stdout, "Install a supported CLI or configure TURING_HARNESS_PROFILES_JSON manually, then enable TURING_AGENT_HARNESS_ENABLED=true.\n")
		return 0
	}

	_, _ = fmt.Fprintf(e.Stdout, "Detected %d external agent harness CLI(s) on this machine:\n\n", len(detected))
	for _, item := range detected {
		_, _ = fmt.Fprintf(e.Stdout, "  - %-14s vendor=%-11s transport=%-9s profile_id=%-17s path=%s\n",
			item.DisplayName,
			item.Vendor,
			item.DefaultTransport,
			item.SuggestedProfileID,
			item.ResolvedPath,
		)
	}
	raw, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return e.fail("encode example harness profiles: %v", err)
	}
	_, _ = io.WriteString(e.Stdout, "\nExample TURING_HARNESS_PROFILES_JSON (or run `go run ./cmd/turing-harness-worker --auto-detect`):\n")
	_, _ = io.WriteString(e.Stdout, string(raw)+"\n")
	_, _ = io.WriteString(e.Stdout, "\nEnable harness routing in turing-backend/.env with:\n  TURING_AGENT_HARNESS_ENABLED=true\n")
	return 0
}
