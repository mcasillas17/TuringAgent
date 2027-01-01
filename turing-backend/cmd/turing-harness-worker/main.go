// Command turing-harness-worker runs a lightweight host-side runtime worker
// that connects to Turing's internal gRPC runtime port and executes external
// agent harness jobs (Claude Code, Codex, Copilot, Antigravity, or custom ACP)
// using explicitly configured or opted-in host profiles without giving Docker
// or the orchestrator host shell access.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
)

func main() {
	os.Exit(runMain(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func runMain(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("turing-harness-worker", flag.ContinueOnError)
	fs.SetOutput(stderr)

	orchestratorAddr := fs.String("orchestrator-addr", defaultString(getenv("ORCHESTRATOR_GRPC_ADDR"), "127.0.0.1:3001"), "Orchestrator internal gRPC address (or ORCHESTRATOR_GRPC_ADDR)")
	workerID := fs.String("worker-id", defaultString(getenv("TURING_WORKER_ID"), "worker-harness-host"), "Worker identity registered with the orchestrator (or TURING_WORKER_ID)")
	profilesFile := fs.String("profiles-file", "", "Optional path to a JSON file containing host harness profiles (alternative to TURING_HARNESS_PROFILES_JSON)")
	autoDetect := fs.Bool("auto-detect", false, "Explicitly opt in to auto-detecting installed Claude/Codex/Copilot/Antigravity CLIs on host PATH")
	maxConcurrent := fs.Int("max-concurrent-runs", 2, "Maximum concurrent harness runs (1..128)")
	heartbeatInterval := fs.Duration("heartbeat-interval", 30*time.Second, "Worker heartbeat interval")
	listProfiles := fs.Bool("list-profiles", false, "Print resolved harness profiles as JSON and exit without connecting")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "unexpected positional arguments: %v\n", fs.Args())
		return 2
	}

	profiles, err := loadProfiles(*profilesFile, *autoDetect, getenv, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "load harness profiles: %v\n", err)
		return 1
	}

	if *listProfiles {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(profiles); err != nil {
			_, _ = fmt.Fprintf(stderr, "encode profiles: %v\n", err)
			return 1
		}
		return 0
	}

	var bridge *harnessworker.MCPBridgeConfig
	bridgeURL := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_URL"))
	bridgeToken := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_TOKEN"))
	bridgeToolsRaw := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS"))
	if bridgeURL != "" || bridgeToken != "" || bridgeToolsRaw != "" {
		var allowedTools []string
		for _, part := range strings.Split(bridgeToolsRaw, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				allowedTools = append(allowedTools, trimmed)
			}
		}
		if len(allowedTools) == 0 {
			_, _ = fmt.Fprintln(stderr, "invalid harness worker configuration: TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS must list explicit tool names when MCP bridge is configured")
			return 1
		}
		bridge = &harnessworker.MCPBridgeConfig{
			EndpointURL:  bridgeURL,
			BearerToken:  bridgeToken,
			ServerName:   "turing",
			AllowedTools: allowedTools,
		}
	}

	cfg := harnessworker.Config{
		OrchestratorGRPCAddr: strings.TrimSpace(*orchestratorAddr),
		RuntimeToken:         strings.TrimSpace(getenv("TURING_RUNTIME_TOKEN")),
		WorkerID:             strings.TrimSpace(*workerID),
		MaxConcurrentRuns:    *maxConcurrent,
		HeartbeatInterval:    *heartbeatInterval,
		Profiles:             profiles,
		MCPBridge:            bridge,
	}
	if err := cfg.Validate(); err != nil {
		_, _ = fmt.Fprintf(stderr, "invalid harness worker configuration: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := harnessworker.Run(ctx, cfg); err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-harness-worker failed: %v\n", err)
		return 1
	}
	return 0
}

func loadProfiles(profilesFile string, autoDetect bool, getenv func(string) string, lookPath func(string) (string, error)) ([]harnessworker.Profile, error) {
	var rawJSON string
	switch {
	case strings.TrimSpace(profilesFile) != "":
		data, err := os.ReadFile(strings.TrimSpace(profilesFile))
		if err != nil {
			return nil, fmt.Errorf("read --profiles-file: %w", err)
		}
		rawJSON = string(data)
	case strings.TrimSpace(getenv("TURING_HARNESS_PROFILES_JSON")) != "":
		rawJSON = getenv("TURING_HARNESS_PROFILES_JSON")
	}

	profiles, err := harnessworker.ParseProfilesJSON(rawJSON)
	if err != nil {
		return nil, err
	}

	if autoDetect {
		seen := make(map[string]struct{}, len(profiles))
		for _, p := range profiles {
			seen[strings.ToLower(p.ProfileID)] = struct{}{}
		}
		for _, det := range harnessworker.DetectInstalledHarnesses(lookPath) {
			p := det.DefaultProfile()
			if _, exists := seen[strings.ToLower(p.ProfileID)]; exists {
				continue
			}
			seen[strings.ToLower(p.ProfileID)] = struct{}{}
			profiles = append(profiles, p)
		}
	}
	return profiles, nil
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}
