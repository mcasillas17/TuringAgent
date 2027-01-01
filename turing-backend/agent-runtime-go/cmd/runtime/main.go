package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"sort"
	"syscall"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/agent"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/mcp"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/orchestrator"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/worker"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
)

// checks are the subcommands that validate without serving. The Dockerfile's
// org.turing.checks label must list exactly these; a test enforces it.
var checks = []servicecmd.Check{
	{Name: "config", Run: checkConfig},
	{Name: "engine", Run: checkEngine, Success: "the engine is usable for Turing"},
}

// offlineClient is the HTTP client check-config builds providers with. It
// refuses every request, so the check can never reach an engine.
var offlineClient = &http.Client{Transport: refuseRequests{}}

// errOffline is what every request through offlineClient fails with.
var errOffline = errors.New("check-config makes no network requests")

type refuseRequests struct{}

func (refuseRequests) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errOffline
}

func main() {
	os.Exit(servicecmd.Main(os.Args[1:], os.Environ(), checks, run, os.Stdout, os.Stderr))
}

// checkConfig is startup without the connections: the loader run() starts
// with, then the provider construction it performs after dialing the
// orchestrator, which this never does.
func checkConfig(environ []string, _ io.Writer) ([]string, error) {
	env := servicecmd.EnvMap(environ)
	cfg, err := config.LoadFromEnv(func(key string) string { return env[key] })
	if err != nil {
		return nil, err
	}
	if _, err := buildProviders(cfg, offlineClient, offlineClient); err != nil {
		return nil, err
	}
	if _, err := buildLocalProviders(cfg, offlineClient); err != nil {
		return nil, err
	}
	if len(cfg.HarnessProfiles) > 0 {
		if _, err := harness.NewRegistry(cfg.HarnessProfiles); err != nil {
			return nil, err
		}
	}
	return cfg.DeprecatedKeys, nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	client, err := orchestrator.Dial(ctx, cfg.OrchestratorGRPCAddr, cfg.RuntimeToken)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	reportDeprecatedKeys(cfg)
	local, remote := workerClients()
	providers, err := buildProviders(cfg, local, remote)
	if err != nil {
		return err
	}
	localProviders, err := buildLocalProviders(cfg, local)
	if err != nil {
		return err
	}
	toolRunner := &tools.Runner{
		WaitApproval: func(ctx context.Context, approvalID string) (string, error) {
			return client.WaitForApprovalToken(ctx, approvalID, worker.DefaultFallbackApprovalPollInterval, cfg.ApprovalTimeout)
		},
		// One budget covers waiting for the decision and waiting for the
		// orchestrator to accept the resume it permits.
		ApprovalWaitTimeout: cfg.ApprovalTimeout,
	}
	toolset := generalAssistantTools(cfg, client, toolRunner)
	executor := agent.NewGeneralAssistant(providers, client, toolset)
	executor.SetLocalProviders(cfg.DefaultLocalEngineID(), localProviders)
	// The only place a third-party API key exists at runtime. It is read from
	// this process's environment and used to build a per-job client; nothing
	// puts it back on a job, an event, or a response.
	executor.SetExternalAgentProvider(agent.NewExternalAgentProviderFunc(
		cfg.AgentAPIKeys,
		cfg.OpenAIContextWindowTokens,
		cfg.OpenAIMaxOutputTokens,
		http.DefaultClient,
	))
	advertisedHarnesses, err := configureHarnesses(cfg, executor, nil)
	if err != nil {
		return err
	}
	opts := workerOptions(cfg, executor.AdvertisedTools)
	opts.Models = discoverAdvertisedModels(ctx, cfg, local)
	if len(advertisedHarnesses) > 0 {
		opts.SupportsAgentHarnesses = true
		opts.AdvertisedHarnessProfiles = advertisedHarnesses
	}
	runtimeWorker := worker.New(opts, runtimeClientAdapter{client: client}, executor)
	return serve(ctx, runtimeWorker)
}

// configureHarnesses filters host harness profiles resolvable in this runtime
// environment, wires the optional loopback Turing MCP bridge BEFORE projecting
// advertised capabilities, and returns the capability-only profile descriptors.
func configureHarnesses(
	cfg config.Config,
	executor *agent.GeneralAssistant,
	lookPath func(string) (string, error),
) ([]*turingv1.AdvertisedHarnessProfile, error) {
	if cfg.HarnessMCPBridge != nil {
		executor.SetHarnessMCPBridge(cfg.HarnessMCPBridge)
	}
	runnableHarnesses := make([]harness.Profile, 0, len(cfg.HarnessProfiles))
	for _, prof := range cfg.HarnessProfiles {
		if err := prof.ValidateWithLookup(lookPath); err != nil {
			log.Printf("skipping unresolvable harness profile %q in this runtime environment: %v", prof.ProfileID, err)
			continue
		}
		runnableHarnesses = append(runnableHarnesses, prof)
	}
	if len(runnableHarnesses) == 0 {
		return nil, nil
	}
	harnessRegistry, err := harness.NewRegistry(runnableHarnesses)
	if err != nil {
		return nil, fmt.Errorf("configure agent harness registry: %w", err)
	}
	executor.SetHarnessRegistry(harnessRegistry)
	return executor.AdvertisedHarnessProfiles(), nil
}

// generalAssistantTools is what GeneralAssistant runs with: the bundled and
// registered MCP servers, integrations, memory and the team, each over the
// orchestrator connection where the orchestrator enforces it.
func generalAssistantTools(cfg config.Config, client *orchestrator.Client, toolRunner *tools.Runner) *agent.GeneralAssistantTools {
	mcpOpts := mcp.ClientOptions{Era: cfg.MCPClientEra}
	return &agent.GeneralAssistantTools{
		SystemMCP: mcp.NewClientWithOptions(cfg.MCPSystemBaseURL, cfg.MCPSystemToken, http.DefaultClient, mcpOpts),
		// The orchestrator client is the Searcher: recall queries SearchMessages
		// across the user's earlier sessions. NewRecaller rather than a struct
		// literal, because an unset budget would silently recall nothing.
		Recall:             memory.NewRecaller(client),
		FilesMCP:           mcp.NewClientWithOptions(cfg.MCPFilesBaseURL, cfg.MCPFilesToken, http.DefaultClient, mcpOpts),
		Runner:             toolRunner,
		MaxToolCallsPerRun: cfg.MaxToolCallsPerRun,
		MaxToolIterations:  cfg.MaxToolIterations,
		ModelTimeout:       cfg.ModelTimeout,
		ToolTimeout:        cfg.ToolTimeout,
		TotalToolTimeout:   cfg.TotalToolTimeout,
		RegisteredMCPServers: func(ctx context.Context) (map[string]agent.ToolLister, error) {
			clients, err := mcp.NewRegistryClients(ctx, client)
			if err != nil {
				return nil, err
			}
			servers := make(map[string]agent.ToolLister, len(clients))
			for name, registered := range clients {
				servers[name] = registered
			}
			return servers, nil
		},
		IntegrationTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewIntegrationClient(client), nil
		},
		WebhookTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewWebhookClient(client), nil
		},
		XToolTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewXToolClient(client), nil
		},
		A2ATools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewA2AClient(client), nil
		},
		// Rebuilt with the registry rather than held, so flipping the memory
		// toggle takes the tools away from this worker without a restart.
		MemoryTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewMemoryClient(client), nil
		},
		SkillTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewSkillClient(client), nil
		},
		WebTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewWebClient(client), nil
		},
		// Turing is offered the team tool its run was given, and delegates
		// through the same internal connection.
		Team:         client,
		MemoryTraces: client,
		ToolEvidence: client,
		// Verified attachment bytes are fetched on demand per run attempt.
		Attachments:             client,
		SessionSummariesEnabled: cfg.SessionSummariesEnabled,
		LocalModel:              cfg.LocalModel,
	}
}

// workerOptions is what this process advertises. Its executor is
// GeneralAssistant, which validates egress decisions and honors the
// specialist-job contract, so both versions are claimed.
func workerOptions(cfg config.Config, discoverTools func(context.Context) ([]*turingv1.DiscoveredTool, error)) worker.Options {
	return worker.Options{
		WorkerID:                    cfg.WorkerID,
		AgentID:                     turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		MaxConcurrentRuns:           cfg.MaxConcurrentRuns,
		HeartbeatInterval:           cfg.HeartbeatInterval,
		DisconnectCleanupTimeout:    cfg.TotalToolTimeout,
		Models:                      advertisedModels(cfg),
		ExternalAgentCredentialRefs: agentCredentialRefs(cfg.AgentAPIKeys),
		SupportsExternalAgents:      len(cfg.AgentAPIKeys) > 0,
		SupportsAttachments:         true,
		DefaultLocalEngineID:        cfg.DefaultLocalEngineID(),
		RemoteEgressDecisionVersion: int32(backendegress.DecisionVersion),
		TeamProtocolVersion:         agent.TeamProtocolVersion,
		MaxToolCallsPerRun:          int32(cfg.MaxToolCallsPerRun),
		MaxToolIterations:           int32(cfg.MaxToolIterations),
		DiscoverTools:               discoverTools,
	}
}

func agentCredentialRefs(keys map[string]string) []string {
	refs := make([]string, 0, len(keys))
	for ref := range keys {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	return refs
}

// reportDeprecatedKeys logs, once each, the OLLAMA_* settings configuration
// fell back to because their TURING_LOCAL_* replacement was unset.
func reportDeprecatedKeys(cfg config.Config) {
	for _, deprecated := range cfg.DeprecatedKeys {
		log.Print(deprecated)
	}
}

// newLocalProvider is the primary local route's engine as the worker serves
// with it. check-engine probes the provider this builds, so what it proves is
// what a chat will run on.
func newLocalProvider(cfg config.Config, client *http.Client) (llm.Provider, error) {
	local, err := llm.NewLocal(llm.LocalOptions{
		Engine: cfg.LocalEngine, BaseURL: cfg.LocalEngineURL, APIKey: cfg.LocalEngineAPIKey,
		KeepAlive: cfg.OllamaKeepAlive, Client: client,
		ContextWindowTokens: cfg.LocalContextWindowTokens, MaxOutputTokens: cfg.LocalMaxOutputTokens,
	})
	if err != nil {
		return nil, fmt.Errorf("configure the local engine: %w", err)
	}
	return local, nil
}

// buildLocalProviders builds one consent-free local llm.Provider for every
// configured local engine (primary plus optional side-by-side engines).
func buildLocalProviders(cfg config.Config, client *http.Client) (map[string]llm.Provider, error) {
	engines := cfg.ResolvedLocalEngines()
	providers := make(map[string]llm.Provider, len(engines))
	for _, eng := range engines {
		provider, err := llm.NewLocal(llm.LocalOptions{
			Engine:              eng.Protocol,
			BaseURL:             eng.URL,
			APIKey:              eng.APIKey,
			KeepAlive:           eng.OllamaKeepAlive,
			Client:              client,
			ContextWindowTokens: eng.ContextWindowTokens,
			MaxOutputTokens:     eng.MaxOutputTokens,
		})
		if err != nil {
			return nil, fmt.Errorf("configure local engine %q: %w", eng.EngineID, err)
		}
		providers[eng.EngineID] = provider
	}
	return providers, nil
}

// workerClients are the HTTP clients the worker's providers use. The local
// engine's is check-engine's own, which never goes through a proxy, so what
// the check proves is the path a chat takes; the remote model may need the
// proxy the container is given.
func workerClients() (local, remote *http.Client) {
	return newEngineClient(), http.DefaultClient
}

// buildProviders is the local route's engine under the local provider, which
// uses localClient, and, when a key is configured, the remote
// OpenAI-compatible provider beside it, which uses remoteClient.
func buildProviders(cfg config.Config, localClient, remoteClient *http.Client) (map[turingv1.ModelProvider]llm.Provider, error) {
	local, err := newLocalProvider(cfg, localClient)
	if err != nil {
		return nil, err
	}
	providers := map[turingv1.ModelProvider]llm.Provider{turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: local}
	if cfg.OpenAIAPIKey != "" {
		remote, err := llm.NewOpenAICompatibleWithLimits(
			cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, remoteClient, cfg.OpenAIContextWindowTokens, cfg.OpenAIMaxOutputTokens,
		)
		if err != nil {
			return nil, fmt.Errorf("configure OpenAI-compatible provider: %w", err)
		}
		providers[turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE] = remote
	}
	return providers, nil
}

func localEngineKindProto(protocol string) turingv1.LocalEngineKind {
	switch protocol {
	case llm.LocalEngineOllama:
		return turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA
	case llm.LocalEngineDS4:
		return turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4
	case llm.LocalEngineOpenAI:
		return turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE
	default:
		return turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_UNSPECIFIED
	}
}

func buildAdvertisedModels(cfg config.Config, localCapsByEngine map[string]llm.ProviderCapabilities) []*turingv1.ModelCapability {
	engines := cfg.ResolvedLocalEngines()
	models := make([]*turingv1.ModelCapability, 0, len(engines)+1)
	for _, eng := range engines {
		localCaps, ok := localCapsByEngine[eng.EngineID]
		if !ok {
			localCaps = llm.ConservativeCapabilities(eng.Protocol, eng.ContextWindowTokens, eng.MaxOutputTokens)
		}
		localProto := localCaps.ToProto()
		if eng.VisionEnabled {
			ensureProtoModality(localProto, turingv1.ModelModality_MODEL_MODALITY_VISION)
		}
		localSupportsVision := eng.VisionEnabled ||
			slices.Contains(localProto.GetSupportedModalities(), turingv1.ModelModality_MODEL_MODALITY_VISION)
		models = append(models, &turingv1.ModelCapability{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            eng.Model,
			MaxContextTokens: int32(localCaps.ContextWindowTokens),
			Engine:           eng.Label,
			EngineId:         eng.EngineID,
			EngineKind:       localEngineKindProto(eng.Protocol),
			SupportsVision:   localSupportsVision,
			Capabilities:     localProto,
		})
	}
	if cfg.OpenAIAPIKey != "" {
		openAICaps := llm.ConservativeCapabilities("openai_compatible", cfg.OpenAIContextWindowTokens, cfg.OpenAIMaxOutputTokens)
		openAIProto := openAICaps.ToProto()
		if cfg.OpenAIVisionEnabled {
			ensureProtoModality(openAIProto, turingv1.ModelModality_MODEL_MODALITY_VISION)
		}
		openAISupportsVision := cfg.OpenAIVisionEnabled ||
			slices.Contains(openAIProto.GetSupportedModalities(), turingv1.ModelModality_MODEL_MODALITY_VISION)
		models = append(models, &turingv1.ModelCapability{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:            cfg.OpenAIModel,
			MaxContextTokens: int32(openAICaps.ContextWindowTokens),
			SupportsVision:   openAISupportsVision,
			Capabilities:     openAIProto,
		})
	}
	return models
}

func ensureProtoModality(rec *turingv1.ProviderCapabilityRecord, mod turingv1.ModelModality) {
	if rec == nil {
		return
	}
	for _, existing := range rec.SupportedModalities {
		if existing == mod {
			return
		}
	}
	rec.SupportedModalities = append(rec.SupportedModalities, mod)
}

func advertisedModels(cfg config.Config) []*turingv1.ModelCapability {
	engines := cfg.ResolvedLocalEngines()
	capsByEngine := make(map[string]llm.ProviderCapabilities, len(engines))
	for _, eng := range engines {
		capsByEngine[eng.EngineID] = llm.ConservativeCapabilities(eng.Protocol, eng.ContextWindowTokens, eng.MaxOutputTokens)
	}
	return buildAdvertisedModels(cfg, capsByEngine)
}

func discoverAdvertisedModels(ctx context.Context, cfg config.Config, localClient *http.Client) []*turingv1.ModelCapability {
	engines := cfg.ResolvedLocalEngines()
	capsByEngine := make(map[string]llm.ProviderCapabilities, len(engines))
	for _, eng := range engines {
		capsByEngine[eng.EngineID] = llm.DiscoverLocalCapabilities(
			ctx,
			eng.Protocol,
			eng.URL,
			eng.APIKey,
			eng.Model,
			eng.ContextWindowTokens,
			eng.MaxOutputTokens,
			localClient,
		)
	}
	return buildAdvertisedModels(cfg, capsByEngine)
}

const (
	initialBackoff = 500 * time.Millisecond
	maxBackoff     = 30 * time.Second
	// A stream that served this long was healthy, so whatever ended it is a
	// fresh problem: retry promptly rather than inherit the delay an earlier bad
	// patch had climbed to.
	healthyStreamDuration = time.Minute
)

// serve keeps the worker connected.
//
// Worker.Run owns exactly one stream: it connects, registers, serves, and on the
// way out cancels active runs, drains them and stops the outbound writer.
// Retrying around it reuses that teardown as written, and leaves Run testable as
// the single-stream function every existing test drives.
func serve(ctx context.Context, runtimeWorker *worker.Worker) error {
	return serveWith(ctx, runtimeWorker.Run, healthyStreamDuration, time.After)
}

// serveWith is serve's loop over an arbitrary attempt function. healthyFor and
// sleep are injected so a test can exercise the backoff growth and the
// reset-after-a-healthy-stream branch without waiting real seconds — otherwise
// both are unreachable and could be deleted with the suite still green.
func serveWith(
	ctx context.Context,
	run func(context.Context) error,
	healthyFor time.Duration,
	sleep func(time.Duration) <-chan time.Time,
) error {
	backoff := initialBackoff
	for {
		started := time.Now()
		err := run(ctx)
		if !shouldReconnect(ctx, err) {
			if ctx.Err() != nil {
				log.Printf("runtime worker stopping: %v", ctx.Err())
			} else {
				log.Print("runtime worker stopped at the orchestrator's request")
			}
			return nil
		}
		if time.Since(started) >= healthyFor {
			backoff = initialBackoff
		}
		delay := jitter(backoff)
		log.Printf("runtime worker disconnected (%v); reconnecting in %s", err, delay.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			// Shutting down mid-backoff is a clean exit, not a failure.
			return nil
		case <-sleep(delay):
		}
		backoff = nextBackoff(backoff)
	}
}

// shouldReconnect reports whether a Worker.Run return warrants another attempt.
//
// A nil error means the worker stopped deliberately — the orchestrator sent a
// shutdown command — and must not be restarted. A cancelled context means the
// process was signalled. Everything else is a transport or orchestrator problem
// the runtime is expected to ride out.
func shouldReconnect(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	// Worker.Run validates its configuration before touching the network. Those
	// failures cannot succeed on retry, and looping them forever would keep the
	// process alive, never exit non-zero, and so never let the restart policy or
	// an operator see the fault.
	if errors.Is(err, worker.ErrInvalidConfig) {
		return false
	}
	return err != nil
}

func nextBackoff(current time.Duration) time.Duration {
	next := current * 2
	if next > maxBackoff {
		return maxBackoff
	}
	return next
}

// jitter spreads retries over [d/2, d] so a runtime and an orchestrator
// restarting together do not re-collide on a fixed rhythm. The floor keeps a
// tight failure loop from spinning. This is scheduling, not secrets.
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	half := d / 2
	return half + time.Duration(rand.Int63n(int64(half)+1))
}

// discoverToolsFor adapts the agent's tool snapshot to the handshake. The
// orchestrator persists it as its registry and derives policy from it, so it
// must come from the same discovery the agent executes against.
type runtimeClientAdapter struct{ client *orchestrator.Client }

func (a runtimeClientAdapter) ConnectWorker(ctx context.Context) (worker.RuntimeStream, error) {
	return a.client.ConnectWorker(ctx)
}
