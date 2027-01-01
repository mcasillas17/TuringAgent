package testkit

import (
	"context"
	"net/http"
	"sort"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/agent"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/mcp"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/orchestrator"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/worker"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/grpc"
)

type WorkerConfig struct {
	Conn               *grpc.ClientConn
	RuntimeToken       string
	WorkerID           string
	MaxConcurrentRuns  int
	MaxToolCallsPerRun int
	MaxToolIterations  int
	ModelTimeout       time.Duration
	ToolTimeout        time.Duration
	ApprovalTimeout    time.Duration
	TotalToolTimeout   time.Duration
	OpenAIBaseURL      string
	OpenAIAPIKey       string
	OpenAIModel        string
	// OllamaBaseURL, when set, adds the local route on Ollama, serving
	// LocalModel (default llama3.2), which a test needs for anything only a
	// local route gets, such as Turing's team. LocalOpenAIBaseURL instead puts
	// the local route on an OpenAI-compatible engine at that URL; it wins when
	// both are set. LocalEngineLabel is the engine the worker advertises.
	OllamaBaseURL               string
	LocalOpenAIBaseURL          string
	LocalEngineAPIKey           string
	DS4BaseURL                  string
	DS4Model                    string
	LocalModel                  string
	LocalEngineLabel            string
	ContextWindowTokens         int
	MaxOutputTokens             int
	MCPSystemBaseURL            string
	MCPFilesBaseURL             string
	MCPSystemToken              string
	MCPFilesToken               string
	DiscoveredTools             []*turingv1.DiscoveredTool
	RemoteEgressDecisionVersion int32
	// TeamProtocolVersion is what RunWorkerWithExecutor advertises; a custom
	// executor opts in only if it honors the contract. RunWorker's own
	// GeneralAssistant always advertises agent.TeamProtocolVersion.
	TeamProtocolVersion int32
	// ExternalAgentAPIKeys configures credential refs -> API keys for external
	// agent routing (Anthropic, Gemini, OpenAI Responses, OpenAI Chat/xAI).
	// When non-empty, RunWorker installs NewExternalAgentProviderFunc and
	// advertises the sorted credential ref names.
	ExternalAgentAPIKeys map[string]string
	// ExternalAgentHTTPClient overrides http.DefaultClient for external agents.
	ExternalAgentHTTPClient *http.Client
	// EnableRecall wires the real cross-session memory.Recaller into
	// GeneralAssistant.
	EnableRecall bool
	// LocalSupportsVision and OpenAISupportsVision declare vision capability
	// on the models advertised by RunWorker / RunWorkerWithExecutor.
	LocalSupportsVision  bool
	OpenAISupportsVision bool
	// EnableSessionSummaries opts into strictly local token-aware source-linked
	// session summaries (MEM-014).
	EnableSessionSummaries bool
	// HarnessProfiles registers host-configured external agent harness profiles
	// on the worker so tests can exercise local engines, cloud model providers,
	// and external agent harnesses through one worker or alongside a dedicated
	// harness worker.
	HarnessProfiles  []harnessworker.Profile
	HarnessMCPBridge *harnessworker.MCPBridgeConfig
}

type WorkerExecutor interface {
	Execute(context.Context, *turingv1.AgentJob, func(*turingv1.RuntimeUpdate) error) error
}

func RunWorker(ctx context.Context, cfg WorkerConfig) error {
	client := orchestrator.New(cfg.Conn, cfg.RuntimeToken)
	openAIProvider, err := llm.NewOpenAICompatibleWithLimits(
		cfg.OpenAIBaseURL,
		cfg.OpenAIAPIKey,
		http.DefaultClient,
		cfg.contextWindowTokens(),
		cfg.maxOutputTokens(),
	)
	if err != nil {
		return err
	}
	providers := map[turingv1.ModelProvider]llm.Provider{
		turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE: openAIProvider,
	}
	localProviders := make(map[string]llm.Provider)
	defaultLocalEngineID := ""
	if engine, url := cfg.localEngine(); url != "" {
		apiKey := ""
		if engine == llm.LocalEngineOpenAI {
			apiKey = cfg.LocalEngineAPIKey
		}
		local, err := llm.NewLocal(llm.LocalOptions{
			Engine: engine, BaseURL: url, APIKey: apiKey, Client: http.DefaultClient,
			ContextWindowTokens: cfg.contextWindowTokens(), MaxOutputTokens: cfg.maxOutputTokens(),
		})
		if err != nil {
			return err
		}
		providers[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA] = local
		localProviders[engine] = local
		defaultLocalEngineID = engine
	}
	if cfg.DS4BaseURL != "" {
		ds4Provider, err := llm.NewLocal(llm.LocalOptions{
			Engine: llm.LocalEngineDS4, BaseURL: cfg.DS4BaseURL, Client: http.DefaultClient,
			ContextWindowTokens: cfg.contextWindowTokens(), MaxOutputTokens: cfg.maxOutputTokens(),
		})
		if err != nil {
			return err
		}
		if _, hasPrimary := providers[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA]; !hasPrimary {
			providers[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA] = ds4Provider
			defaultLocalEngineID = llm.LocalEngineDS4
		}
		localProviders[llm.LocalEngineDS4] = ds4Provider
	}

	toolRunner := &tools.Runner{
		WaitApproval: func(ctx context.Context, approvalID string) (string, error) {
			return client.WaitForApprovalToken(ctx, approvalID, 10*time.Millisecond, cfg.approvalTimeout())
		},
		ApprovalWaitTimeout: cfg.approvalTimeout(),
	}
	toolset := &agent.GeneralAssistantTools{
		Runner:             toolRunner,
		MaxToolCallsPerRun: cfg.MaxToolCallsPerRun,
		MaxToolIterations:  cfg.MaxToolIterations,
		ModelTimeout:       cfg.modelTimeout(),
		ToolTimeout:        cfg.toolTimeout(),
		TotalToolTimeout:   cfg.totalToolTimeout(),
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
		// As in production: the orchestrator lists no memory tools while
		// memory is off or it has no vault.
		MemoryTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewMemoryClient(client), nil
		},
		SkillTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewSkillClient(client), nil
		},
		WebTools: func(context.Context) (agent.ToolLister, error) {
			return mcp.NewWebClient(client), nil
		},
		Team:                    client,
		MemoryTraces:            client,
		ToolEvidence:            client,
		Attachments:             client,
		SessionSummariesEnabled: cfg.EnableSessionSummaries,
		LocalModel:              cfg.localModel(),
	}
	// A test without an MCP server leaves it out rather than discovering
	// tools from a server that is not there.
	if cfg.MCPSystemBaseURL != "" {
		toolset.SystemMCP = mcp.NewClient(cfg.MCPSystemBaseURL, cfg.MCPSystemToken, http.DefaultClient)
	}
	if cfg.MCPFilesBaseURL != "" {
		toolset.FilesMCP = mcp.NewClient(cfg.MCPFilesBaseURL, cfg.MCPFilesToken, http.DefaultClient)
	}
	if cfg.EnableRecall {
		toolset.Recall = memory.NewRecaller(client)
	}
	executor := agent.NewGeneralAssistant(providers, client, toolset)
	if len(localProviders) > 0 {
		executor.SetLocalProviders(defaultLocalEngineID, localProviders)
	}
	if len(cfg.ExternalAgentAPIKeys) > 0 {
		extClient := cfg.ExternalAgentHTTPClient
		if extClient == nil {
			extClient = http.DefaultClient
		}
		executor.SetExternalAgentProvider(agent.NewExternalAgentProviderFunc(
			cfg.ExternalAgentAPIKeys,
			cfg.contextWindowTokens(),
			cfg.maxOutputTokens(),
			extClient,
		))
	}
	if len(cfg.HarnessProfiles) > 0 {
		reg, err := harness.NewRegistry(cfg.HarnessProfiles)
		if err != nil {
			return err
		}
		executor.SetHarnessRegistry(reg)
		if cfg.HarnessMCPBridge != nil {
			executor.SetHarnessMCPBridge(cfg.HarnessMCPBridge)
		}
	}
	opts := generalAssistantWorkerOptions(cfg, executor.AdvertisedTools)
	if advertised := executor.AdvertisedHarnessProfiles(); len(advertised) > 0 {
		opts.SupportsAgentHarnesses = true
		opts.AdvertisedHarnessProfiles = advertised
	}
	runtimeWorker := worker.New(opts, runtimeClientAdapter{client: client}, executor)
	return runtimeWorker.Run(ctx)
}

// generalAssistantWorkerOptions advertises what the production worker does:
// GeneralAssistant validates egress decisions and honors the specialist-job
// contract.
func generalAssistantWorkerOptions(cfg WorkerConfig, discoverTools func(context.Context) ([]*turingv1.DiscoveredTool, error)) worker.Options {
	maxToolCalls := cfg.MaxToolCallsPerRun
	if maxToolCalls <= 0 {
		maxToolCalls = agent.DefaultMaxToolCallsPerRun
	}
	maxToolIterations := cfg.MaxToolIterations
	if maxToolIterations <= 0 {
		maxToolIterations = agent.DefaultMaxToolIterations
	}
	var credRefs []string
	if len(cfg.ExternalAgentAPIKeys) > 0 {
		credRefs = make([]string, 0, len(cfg.ExternalAgentAPIKeys))
		for ref := range cfg.ExternalAgentAPIKeys {
			credRefs = append(credRefs, ref)
		}
		sort.Strings(credRefs)
	}
	return worker.Options{
		WorkerID:                    cfg.WorkerID,
		AgentID:                     turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		MaxConcurrentRuns:           cfg.MaxConcurrentRuns,
		DisconnectCleanupTimeout:    cfg.totalToolTimeout(),
		Models:                      cfg.models(),
		ExternalAgentCredentialRefs: credRefs,
		SupportsExternalAgents:      len(credRefs) > 0,
		SupportsAttachments:         true,
		DefaultLocalEngineID:        cfg.defaultLocalEngineID(),
		RemoteEgressDecisionVersion: int32(backendegress.DecisionVersion),
		TeamProtocolVersion:         agent.TeamProtocolVersion,
		MaxToolCallsPerRun:          int32(maxToolCalls),
		MaxToolIterations:           int32(maxToolIterations),
		DiscoverTools:               discoverTools,
	}
}

func (cfg WorkerConfig) contextWindowTokens() int {
	if cfg.ContextWindowTokens > 0 {
		return cfg.ContextWindowTokens
	}
	return llm.DefaultContextWindowTokens
}

func (cfg WorkerConfig) maxOutputTokens() int {
	if cfg.MaxOutputTokens > 0 {
		return cfg.MaxOutputTokens
	}
	return llm.DefaultMaxOutputTokens
}

func RunWorkerWithExecutor(ctx context.Context, cfg WorkerConfig, executor WorkerExecutor) error {
	client := orchestrator.New(cfg.Conn, cfg.RuntimeToken)
	var discoverTools func(context.Context) ([]*turingv1.DiscoveredTool, error)
	if cfg.DiscoveredTools != nil {
		discoverTools = func(context.Context) ([]*turingv1.DiscoveredTool, error) {
			return cfg.DiscoveredTools, nil
		}
	}
	runtimeWorker := worker.New(executorWorkerOptions(cfg, discoverTools), runtimeClientAdapter{client: client}, executor)
	return runtimeWorker.Run(ctx)
}

// executorWorkerOptions advertises only the versions a custom executor's
// config opts into.
func executorWorkerOptions(cfg WorkerConfig, discoverTools func(context.Context) ([]*turingv1.DiscoveredTool, error)) worker.Options {
	return worker.Options{
		WorkerID:                    cfg.WorkerID,
		AgentID:                     turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		MaxConcurrentRuns:           cfg.MaxConcurrentRuns,
		DisconnectCleanupTimeout:    cfg.totalToolTimeout(),
		Models:                      cfg.models(),
		DefaultLocalEngineID:        cfg.defaultLocalEngineID(),
		DiscoverTools:               discoverTools,
		RemoteEgressDecisionVersion: cfg.RemoteEgressDecisionVersion,
		TeamProtocolVersion:         cfg.TeamProtocolVersion,
		MaxToolCallsPerRun:          int32(cfg.MaxToolCallsPerRun),
		MaxToolIterations:           int32(cfg.MaxToolIterations),
	}
}

func (cfg WorkerConfig) modelTimeout() time.Duration {
	if cfg.ModelTimeout > 0 {
		return cfg.ModelTimeout
	}
	return 120 * time.Second
}

func (cfg WorkerConfig) toolTimeout() time.Duration {
	if cfg.ToolTimeout > 0 {
		return cfg.ToolTimeout
	}
	return 30 * time.Second
}

func (cfg WorkerConfig) approvalTimeout() time.Duration {
	if cfg.ApprovalTimeout > 0 {
		return cfg.ApprovalTimeout
	}
	return 5 * time.Second
}

func (cfg WorkerConfig) totalToolTimeout() time.Duration {
	if cfg.TotalToolTimeout > 0 {
		return cfg.TotalToolTimeout
	}
	return 30 * time.Second
}

func (cfg WorkerConfig) models() []*turingv1.ModelCapability {
	model := cfg.OpenAIModel
	if model == "" {
		model = "gpt-4o-mini"
	}
	models := []*turingv1.ModelCapability{{
		Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:            model,
		MaxContextTokens: int32(cfg.contextWindowTokens()),
		SupportsVision:   cfg.OpenAISupportsVision,
	}}
	if engine, url := cfg.localEngine(); url != "" {
		localModel := cfg.localModel()
		label := cfg.LocalEngineLabel
		if label == "" {
			if engine == llm.LocalEngineOpenAI {
				label = "OpenAI-compatible"
			} else {
				label = "Ollama"
			}
		}
		kind := turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA
		if engine == llm.LocalEngineOpenAI {
			kind = turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE
		}
		models = append(models, &turingv1.ModelCapability{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            localModel,
			MaxContextTokens: int32(cfg.contextWindowTokens()),
			Engine:           label,
			EngineId:         engine,
			EngineKind:       kind,
			SupportsVision:   cfg.LocalSupportsVision,
		})
	}
	if cfg.DS4BaseURL != "" {
		ds4Model := cfg.DS4Model
		if ds4Model == "" {
			ds4Model = "deepseek-chat"
		}
		models = append(models, &turingv1.ModelCapability{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            ds4Model,
			MaxContextTokens: int32(cfg.contextWindowTokens()),
			Engine:           "ds4",
			EngineId:         llm.LocalEngineDS4,
			EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
			SupportsVision:   cfg.LocalSupportsVision,
		})
	}
	return models
}

func (cfg WorkerConfig) defaultLocalEngineID() string {
	if engine, url := cfg.localEngine(); url != "" {
		return engine
	}
	if cfg.DS4BaseURL != "" {
		return llm.LocalEngineDS4
	}
	return ""
}

func (cfg WorkerConfig) localModel() string {
	if cfg.LocalModel != "" {
		return cfg.LocalModel
	}
	return "llama3.2"
}

// localEngine is the local route's engine and address, or no address when the
// test configured none.
func (cfg WorkerConfig) localEngine() (string, string) {
	if cfg.LocalOpenAIBaseURL != "" {
		return llm.LocalEngineOpenAI, cfg.LocalOpenAIBaseURL
	}
	return llm.LocalEngineOllama, cfg.OllamaBaseURL
}

type runtimeClientAdapter struct{ client *orchestrator.Client }

func (a runtimeClientAdapter) ConnectWorker(ctx context.Context) (worker.RuntimeStream, error) {
	return a.client.ConnectWorker(ctx)
}
