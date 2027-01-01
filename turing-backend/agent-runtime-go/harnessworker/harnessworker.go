// Package harnessworker exposes the host-runnable external agent harness worker
// lifecycle and host CLI discovery helpers without leaking agent-runtime-go's
// internal packages to sibling commands (cmd/turing and cmd/turing-harness-worker).
package harnessworker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/agent"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/orchestrator"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/worker"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// Profile re-exports harness.Profile for host-worker and CLI configuration.
type Profile = harness.Profile

// DetectedHarness re-exports harness.DetectedHarness for ./turing harness detect
// and host-worker --auto-detect discovery.
type DetectedHarness = harness.DetectedHarness

// MCPBridgeConfig re-exports harness.MCPBridgeConfig for optional loopback
// Turing MCP bridge attachment.
type MCPBridgeConfig = harness.MCPBridgeConfig

// ParseProfilesJSON parses and strictly validates a JSON array of harness
// Profiles without executing any binaries.
func ParseProfilesJSON(raw string) ([]Profile, error) {
	return harness.ParseProfilesJSON(raw)
}

// ParseMCPBridgeEnv parses and validates TURING_HARNESS_MCP_BRIDGE_* env vars.
func ParseMCPBridgeEnv(getenv func(string) string) (*MCPBridgeConfig, error) {
	return harness.ParseMCPBridgeEnv(getenv)
}

// DetectInstalledHarnesses probes PATH (using lookPath, defaulting to
// exec.LookPath) for known external agent harness binaries without executing
// them.
func DetectInstalledHarnesses(lookPath func(string) (string, error)) []DetectedHarness {
	return harness.DetectInstalledHarnesses(lookPath)
}

// Config configures one standalone host harness worker instance.
type Config struct {
	OrchestratorGRPCAddr string
	RuntimeToken         string
	WorkerID             string
	MaxConcurrentRuns    int
	HeartbeatInterval    time.Duration
	DisconnectTimeout    time.Duration
	Profiles             []Profile
	MCPBridge            *MCPBridgeConfig
}

// Validate checks Config before making any network connection.
func (c Config) Validate() error {
	if strings.TrimSpace(c.OrchestratorGRPCAddr) == "" {
		return errors.New("ORCHESTRATOR_GRPC_ADDR is required")
	}
	if strings.TrimSpace(c.RuntimeToken) == "" {
		return errors.New("TURING_RUNTIME_TOKEN is required")
	}
	if strings.TrimSpace(c.WorkerID) == "" {
		return errors.New("worker ID is required")
	}
	if c.MaxConcurrentRuns < 1 || c.MaxConcurrentRuns > 128 {
		return errors.New("max_concurrent_runs must be between 1 and 128")
	}
	if len(c.Profiles) == 0 {
		return errors.New("at least one harness profile is required (set TURING_HARNESS_PROFILES_JSON or pass --auto-detect)")
	}
	if _, err := harness.NewRegistry(c.Profiles); err != nil {
		return fmt.Errorf("validate harness profiles: %w", err)
	}
	if c.MCPBridge != nil {
		if err := c.MCPBridge.Validate(); err != nil {
			return fmt.Errorf("validate MCP bridge config: %w", err)
		}
		if len(c.MCPBridge.AllowedTools) == 0 {
			return errors.New("validate MCP bridge config: allowed_tools must list explicit tool names when MCP bridge is configured")
		}
	}
	return nil
}

// BuildWorker constructs a harness-only Worker bound to an orchestrator Client
// (exported for deterministic in-process tests and host main.go).
func BuildWorker(cfg Config, client *orchestrator.Client, opts ...harness.RegistryOption) (*worker.Worker, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if client == nil {
		return nil, errors.New("orchestrator client is required")
	}
	reg, err := harness.NewRegistry(cfg.Profiles, opts...)
	if err != nil {
		return nil, err
	}
	executor := agent.NewGeneralAssistant(nil, client, nil)
	executor.SetHarnessRegistry(reg)
	if cfg.MCPBridge != nil {
		executor.SetHarnessMCPBridge(cfg.MCPBridge)
	}
	heartbeat := cfg.HeartbeatInterval
	if heartbeat <= 0 {
		heartbeat = 30 * time.Second
	}
	disconnectTimeout := cfg.DisconnectTimeout
	if disconnectTimeout <= 0 {
		disconnectTimeout = 30 * time.Second
	}
	workerOpts := worker.Options{
		WorkerID:                    cfg.WorkerID,
		AgentID:                     turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		MaxConcurrentRuns:           cfg.MaxConcurrentRuns,
		HeartbeatInterval:           heartbeat,
		DisconnectCleanupTimeout:    disconnectTimeout,
		RemoteEgressDecisionVersion: int32(backendegress.DecisionVersion),
		TeamProtocolVersion:         agent.TeamProtocolVersion,
		SupportsAttachments:         false,
		SupportsAgentHarnesses:      true,
		AdvertisedHarnessProfiles:   executor.AdvertisedHarnessProfiles(),
	}
	return worker.New(workerOpts, runtimeClientAdapter{client: client}, executor), nil
}

// Run dials the orchestrator's internal runtime gRPC endpoint and serves
// external agent harness jobs with bounded exponential reconnect backoff until
// ctx is cancelled or the orchestrator requests shutdown.
func Run(ctx context.Context, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	client, err := orchestrator.Dial(ctx, cfg.OrchestratorGRPCAddr, cfg.RuntimeToken)
	if err != nil {
		return fmt.Errorf("dial orchestrator at %s: %w", cfg.OrchestratorGRPCAddr, err)
	}
	defer func() { _ = client.Close() }()

	w, err := BuildWorker(cfg, client)
	if err != nil {
		return err
	}
	return serveLoop(ctx, w.Run)
}

type runtimeClientAdapter struct {
	client *orchestrator.Client
}

func (a runtimeClientAdapter) ConnectWorker(ctx context.Context) (worker.RuntimeStream, error) {
	return a.client.ConnectWorker(ctx)
}

const (
	initialBackoff        = 500 * time.Millisecond
	maxBackoff            = 30 * time.Second
	healthyStreamDuration = time.Minute
)

func serveLoop(ctx context.Context, run func(context.Context) error) error {
	backoff := initialBackoff
	for {
		started := time.Now()
		err := run(ctx)
		if ctx.Err() != nil {
			log.Printf("harness worker stopping: %v", ctx.Err())
			return nil
		}
		if err == nil {
			log.Print("harness worker stopped at the orchestrator's request")
			return nil
		}
		if errors.Is(err, worker.ErrInvalidConfig) {
			return err
		}
		if time.Since(started) >= healthyStreamDuration {
			backoff = initialBackoff
		}
		half := backoff / 2
		delay := half + time.Duration(rand.Int63n(int64(half)+1))
		log.Printf("harness worker disconnected (%v); reconnecting in %s", err, delay.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}
