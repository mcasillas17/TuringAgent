package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

const (
	defaultApprovalTTL              = 65 * time.Second
	approvalExpiryRoundingMargin    = time.Second
	approvalWaitPollTransportMargin = 5 * time.Second
	maxConcurrentRunsLimit          = 128
	maxHeartbeatInterval            = 30 * time.Second
	defaultMaxToolIterations        = 5
	maxToolIterationsLimit          = 64
)

// defaultLocalModel is the model the local route advertises when nothing is
// configured. The orchestrator has the same default; a test in
// turing-backend/tests holds the two services to the same resolution.
const defaultLocalModel = "qwen2.5:7b"

// defaultOllamaURL is where the Ollama engine is reached from the runtime's
// container when nothing is configured.
const defaultOllamaURL = "http://host.docker.internal:11434"

// defaultDS4URL and defaultDS4Model are the defaults for the first-class ds4
// local engine when TURING_LOCAL_ENGINE=ds4 or TURING_DS4_URL is configured.
const (
	defaultDS4URL   = "http://host.docker.internal:8000/v1"
	defaultDS4Model = "deepseek-chat"
)

// defaultOllamaKeepAlive must stay ABOVE the approval wait
// (TURING_APPROVAL_WAIT_TIMEOUT_MS, 71s by default). A shorter value evicts the
// model in the middle of a single run while the user is deciding whether to
// approve a tool call, throwing away the KV cache for the whole conversation
// prefix and charging a multi-second reload on the resumed answer. Still far
// tighter than Ollama's own 5 minutes, so an idle machine gets its memory back.
const defaultOllamaKeepAlive = "2m"

// LocalEngineConfig describes one configured local inference engine on this
// machine (Ollama, DS4, or custom local OpenAI-compatible).
type LocalEngineConfig struct {
	EngineID            string
	Protocol            string
	URL                 string
	APIKey              string
	Label               string
	Model               string
	ContextWindowTokens int
	MaxOutputTokens     int
	VisionEnabled       bool
	OllamaKeepAlive     string
	IsDefault           bool
}

type Config struct {
	OrchestratorGRPCAddr string
	RuntimeToken         string
	WorkerID             string
	// LocalEngine is the primary local engine configured via TURING_LOCAL_ENGINE:
	// llm.LocalEngineOllama, llm.LocalEngineDS4, or llm.LocalEngineOpenAI.
	// LocalEngineURL passed egress.ParseLocalEndpoint; LocalEngineAPIKey is set
	// only for OpenAI-compatible engines (ds4/openai); LocalEngineLabel is
	// display text the runtime advertises and never routes on.
	LocalEngine              string
	LocalEngineURL           string
	LocalEngineAPIKey        string
	LocalEngineLabel         string
	LocalModel               string
	LocalContextWindowTokens int
	LocalMaxOutputTokens     int
	LocalVisionEnabled       bool
	OllamaKeepAlive          string
	// LocalEngines lists all configured local engines on this machine, with the
	// primary default engine first (IsDefault == true), followed by any
	// side-by-side engines configured via TURING_DS4_* / TURING_OLLAMA_*.
	LocalEngines []LocalEngineConfig
	// DeprecatedKeys holds one sentence for each OLLAMA_* setting that was read
	// because its TURING_LOCAL_* replacement was unset, for the runtime to log.
	DeprecatedKeys            []string
	OpenAIBaseURL             string
	OpenAIAPIKey              string
	OpenAIModel               string
	OpenAIContextWindowTokens int
	OpenAIMaxOutputTokens     int
	OpenAIVisionEnabled       bool
	// AgentAPIKeys maps an external agent's credential_ref to its API key.
	// This is the only place a third-party key exists in the whole system: it
	// is never written to SQLite, never crosses the orchestrator, and never
	// reaches a client.
	AgentAPIKeys map[string]string
	// HarnessProfiles holds optional host-operator-configured external agent
	// harness profiles loaded from TURING_HARNESS_PROFILES_JSON (empty by default).
	HarnessProfiles []harness.Profile
	// HarnessMCPBridge holds the optional loopback Turing MCP bridge config
	// loaded from TURING_HARNESS_MCP_BRIDGE_{URL,TOKEN,ALLOWED_TOOLS} (nil by default).
	HarnessMCPBridge        *harness.MCPBridgeConfig
	MCPSystemBaseURL        string
	MCPFilesBaseURL         string
	MCPSystemToken          string
	MCPFilesToken           string
	MCPClientEra            mcpwire.ClientEra
	SessionSummariesEnabled bool
	MaxConcurrentRuns       int
	MaxToolCallsPerRun      int
	MaxToolIterations       int
	HeartbeatInterval       time.Duration
	ModelTimeout            time.Duration
	ToolTimeout             time.Duration
	ApprovalTimeout         time.Duration
	TotalToolTimeout        time.Duration
}

// DefaultLocalEngineID returns the canonical engine_id of the primary local
// engine ("ollama", "ds4", or "openai").
func (c Config) DefaultLocalEngineID() string {
	for _, eng := range c.LocalEngines {
		if eng.IsDefault {
			return eng.EngineID
		}
	}
	if c.LocalEngine != "" {
		return c.LocalEngine
	}
	return llm.LocalEngineOllama
}

// ResolvedLocalEngines returns all configured local engines. For synthetic
// Config literals constructed in tests without populating LocalEngines, it
// synthesizes the primary entry from the top-level Local* fields.
func (c Config) ResolvedLocalEngines() []LocalEngineConfig {
	if len(c.LocalEngines) > 0 {
		return append([]LocalEngineConfig(nil), c.LocalEngines...)
	}
	engine := c.LocalEngine
	if engine == "" {
		engine = llm.LocalEngineOllama
	}
	return []LocalEngineConfig{{
		EngineID:            engine,
		Protocol:            engine,
		URL:                 c.LocalEngineURL,
		APIKey:              c.LocalEngineAPIKey,
		Label:               c.LocalEngineLabel,
		Model:               c.LocalModel,
		ContextWindowTokens: c.LocalContextWindowTokens,
		MaxOutputTokens:     c.LocalMaxOutputTokens,
		VisionEnabled:       c.LocalVisionEnabled,
		OllamaKeepAlive:     c.OllamaKeepAlive,
		IsDefault:           true,
	}}
}

func Load() (Config, error) {
	return LoadFromEnv(os.Getenv)
}

func LoadFromEnv(getenv func(string) string) (Config, error) {
	runtimeToken := getenv("TURING_RUNTIME_TOKEN")
	if runtimeToken == "" {
		return Config{}, errors.New("missing required env var TURING_RUNTIME_TOKEN")
	}
	local, err := loadLocalEngine(getenv)
	if err != nil {
		return Config{}, err
	}
	openAIContextWindowTokens, openAIMaxOutputTokens, err := providerContextLimits(
		getenv,
		"OPENAI_CONTEXT_WINDOW_TOKENS",
		"OPENAI_MAX_OUTPUT_TOKENS",
	)
	if err != nil {
		return Config{}, err
	}
	openAIVisionEnabled, err := boolValue(getenv, "OPENAI_VISION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	maxConcurrentRuns, err := intValue(getenv, "TURING_MAX_CONCURRENT_RUNS_GENERAL", 1)
	if err != nil {
		return Config{}, err
	}
	if maxConcurrentRuns < 1 || maxConcurrentRuns > maxConcurrentRunsLimit {
		return Config{}, fmt.Errorf("TURING_MAX_CONCURRENT_RUNS_GENERAL must be between 1 and %d", maxConcurrentRunsLimit)
	}
	maxToolCalls, err := intValue(getenv, "TURING_MAX_TOOL_CALLS_PER_RUN", 10)
	if err != nil {
		return Config{}, err
	}
	if maxToolCalls <= 0 {
		return Config{}, errors.New("TURING_MAX_TOOL_CALLS_PER_RUN must be greater than 0")
	}
	maxToolIterations, err := intValue(getenv, "TURING_MAX_TOOL_ITERATIONS", defaultMaxToolIterations)
	if err != nil {
		return Config{}, err
	}
	if maxToolIterations < 1 || maxToolIterations > maxToolIterationsLimit {
		return Config{}, fmt.Errorf("TURING_MAX_TOOL_ITERATIONS must be between 1 and %d", maxToolIterationsLimit)
	}
	jobTimeout, err := durationMillisecondsValue(getenv, "TURING_JOB_TIMEOUT_MS", 300000)
	if err != nil {
		return Config{}, err
	}
	heartbeatInterval := jobTimeout / 3
	if heartbeatInterval > maxHeartbeatInterval {
		heartbeatInterval = maxHeartbeatInterval
	}
	modelTimeout, err := durationMillisecondsValue(getenv, "TURING_MODEL_TIMEOUT_MS", 120000)
	if err != nil {
		return Config{}, err
	}
	toolTimeout, err := durationMillisecondsValue(getenv, "TURING_TOOL_TIMEOUT_MS", 30000)
	if err != nil {
		return Config{}, err
	}
	approvalTTL, err := durationMillisecondsValue(getenv, "TURING_APPROVAL_TIMEOUT_MS", defaultApprovalTTL.Milliseconds())
	if err != nil {
		return Config{}, err
	}
	approvalTimeout, err := approvalWaitTimeout(getenv, approvalTTL)
	if err != nil {
		return Config{}, err
	}
	totalToolTimeout, err := durationMillisecondsValue(getenv, "TURING_TOOL_TOTAL_TIMEOUT_MS", 180000)
	if err != nil {
		return Config{}, err
	}
	if totalToolTimeout <= approvalTimeout || toolTimeout > (totalToolTimeout-approvalTimeout)/3 {
		return Config{}, errors.New("TURING_TOOL_TOTAL_TIMEOUT_MS must cover approval and tool lifecycle stages")
	}
	openAIBaseURL, err := endpointURLValue(getenv, "OPENAI_BASE_URL", "https://api.openai.com/v1")
	if err != nil {
		return Config{}, err
	}
	openAIAPIKey := getenv("OPENAI_API_KEY")
	if openAIAPIKey != "" {
		endpoint, parseErr := egress.ParseKeyedEndpoint(openAIBaseURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("OPENAI_BASE_URL: %w", parseErr)
		}
		openAIBaseURL = endpoint.Canonical
	}
	mcpSystemBaseURL, err := endpointURLValue(getenv, "MCP_SYSTEM_BASE_URL", "http://turing-mcp-system:7100/mcp")
	if err != nil {
		return Config{}, err
	}
	mcpFilesBaseURL, err := endpointURLValue(getenv, "MCP_FILES_BASE_URL", "http://turing-mcp-files:7110/mcp")
	if err != nil {
		return Config{}, err
	}
	mcpClientEra, err := mcpwire.ParseClientEra(getenv("TURING_MCP_CLIENT_ERA"))
	if err != nil {
		return Config{}, err
	}
	sessionSummariesEnabled, err := boolValue(getenv, "TURING_SESSION_SUMMARIES_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	agentAPIKeys, err := parseAgentAPIKeys(getenv(agentAPIKeysVar))
	if err != nil {
		return Config{}, err
	}
	harnessProfiles, err := harness.ParseProfilesJSON(getenv("TURING_HARNESS_PROFILES_JSON"))
	if err != nil {
		return Config{}, fmt.Errorf("TURING_HARNESS_PROFILES_JSON: %w", err)
	}
	harnessMCPBridge, err := harness.ParseMCPBridgeEnv(getenv)
	if err != nil {
		return Config{}, err
	}
	return Config{
		OrchestratorGRPCAddr:      grpcAddr(getenv),
		RuntimeToken:              runtimeToken,
		WorkerID:                  defaultString(getenv("TURING_WORKER_ID"), "worker-general-go"),
		LocalEngine:               local.LocalEngine,
		LocalEngineURL:            local.LocalEngineURL,
		LocalEngineAPIKey:         local.LocalEngineAPIKey,
		LocalEngineLabel:          local.LocalEngineLabel,
		LocalModel:                local.LocalModel,
		LocalContextWindowTokens:  local.LocalContextWindowTokens,
		LocalMaxOutputTokens:      local.LocalMaxOutputTokens,
		LocalVisionEnabled:        local.LocalVisionEnabled,
		LocalEngines:              local.LocalEngines,
		DeprecatedKeys:            local.DeprecatedKeys,
		OllamaKeepAlive:           local.OllamaKeepAlive,
		OpenAIBaseURL:             openAIBaseURL,
		OpenAIAPIKey:              openAIAPIKey,
		OpenAIModel:               defaultString(getenv("OPENAI_MODEL"), "gpt-4o-mini"),
		OpenAIContextWindowTokens: openAIContextWindowTokens,
		OpenAIMaxOutputTokens:     openAIMaxOutputTokens,
		OpenAIVisionEnabled:       openAIVisionEnabled,
		AgentAPIKeys:              agentAPIKeys,
		HarnessProfiles:           harnessProfiles,
		HarnessMCPBridge:          harnessMCPBridge,
		MCPSystemBaseURL:          mcpSystemBaseURL,
		MCPFilesBaseURL:           mcpFilesBaseURL,
		MCPSystemToken:            getenv("MCP_SYSTEM_TOKEN_GENERAL"),
		MCPFilesToken:             getenv("MCP_FILES_TOKEN_GENERAL"),
		MCPClientEra:              mcpClientEra,
		SessionSummariesEnabled:   sessionSummariesEnabled,
		MaxConcurrentRuns:         maxConcurrentRuns,
		MaxToolCallsPerRun:        maxToolCalls,
		MaxToolIterations:         maxToolIterations,
		HeartbeatInterval:         heartbeatInterval,
		ModelTimeout:              modelTimeout,
		ToolTimeout:               toolTimeout,
		ApprovalTimeout:           approvalTimeout,
		TotalToolTimeout:          totalToolTimeout,
	}, nil
}

// loadLocalEngine reads the primary local engine and any optional side-by-side
// local engines (TURING_DS4_* and TURING_OLLAMA_*). Each TURING_LOCAL_* key
// wins over the OLLAMA_* name it replaces; the old name is read only when the
// new one is empty, and is reported in DeprecatedKeys. Every local URL must
// satisfy egress.ParseLocalEndpoint.
func loadLocalEngine(getenv func(string) string) (Config, error) {
	var local Config
	local.LocalEngine = defaultString(getenv("TURING_LOCAL_ENGINE"), llm.LocalEngineOllama)
	if local.LocalEngine != llm.LocalEngineOllama &&
		local.LocalEngine != llm.LocalEngineDS4 &&
		local.LocalEngine != llm.LocalEngineOpenAI {
		return Config{}, fmt.Errorf("TURING_LOCAL_ENGINE must be %q, %q, or %q", llm.LocalEngineOllama, llm.LocalEngineDS4, llm.LocalEngineOpenAI)
	}
	urlKey := "TURING_LOCAL_ENGINE_URL"
	defaultURL := defaultOllamaURL
	switch local.LocalEngine {
	case llm.LocalEngineOllama:
		if getenv(urlKey) == "" && getenv("TURING_OLLAMA_URL") != "" {
			urlKey = "TURING_OLLAMA_URL"
		} else {
			urlKey = localKey(getenv, urlKey, "OLLAMA_BASE_URL", &local.DeprecatedKeys)
		}
	case llm.LocalEngineDS4:
		defaultURL = defaultDS4URL
		if getenv(urlKey) == "" && getenv("TURING_DS4_URL") != "" {
			urlKey = "TURING_DS4_URL"
		}
	case llm.LocalEngineOpenAI:
		if getenv(urlKey) == "" {
			// An OpenAI-compatible engine has no conventional address, and an
			// Ollama URL left in place from before is not one.
			return Config{}, fmt.Errorf("TURING_LOCAL_ENGINE_URL is required when TURING_LOCAL_ENGINE is %q", llm.LocalEngineOpenAI)
		}
	}
	engineURL, err := endpointURLValue(getenv, urlKey, defaultURL)
	if err != nil {
		return Config{}, err
	}
	endpoint, err := egress.ParseLocalEndpoint(engineURL)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", urlKey, err)
	}
	local.LocalEngineURL = endpoint.Canonical
	local.LocalEngineAPIKey = getenv("TURING_LOCAL_ENGINE_API_KEY")
	if local.LocalEngineAPIKey == "" && local.LocalEngine == llm.LocalEngineDS4 {
		local.LocalEngineAPIKey = getenv("TURING_DS4_API_KEY")
	}
	if local.LocalEngineAPIKey != "" && local.LocalEngine == llm.LocalEngineOllama {
		return Config{}, fmt.Errorf("TURING_LOCAL_ENGINE_API_KEY applies only when TURING_LOCAL_ENGINE is %q or %q", llm.LocalEngineDS4, llm.LocalEngineOpenAI)
	}
	local.LocalEngineLabel = getenv("TURING_LOCAL_ENGINE_LABEL")
	switch {
	case local.LocalEngineLabel == "" && local.LocalEngine == llm.LocalEngineOllama:
		local.LocalEngineLabel = "Ollama"
	case local.LocalEngineLabel == "" && local.LocalEngine == llm.LocalEngineDS4:
		local.LocalEngineLabel = "ds4"
	case local.LocalEngineLabel == "":
		local.LocalEngineLabel = "OpenAI-compatible"
	default:
		if err := egress.ValidateEngineLabel(local.LocalEngineLabel); err != nil {
			return Config{}, fmt.Errorf("TURING_LOCAL_ENGINE_LABEL %w", err)
		}
	}
	switch local.LocalEngine {
	case llm.LocalEngineDS4:
		modelKey := "TURING_LOCAL_MODEL"
		if getenv(modelKey) == "" && getenv("TURING_DS4_MODEL") != "" {
			modelKey = "TURING_DS4_MODEL"
		}
		local.LocalModel = defaultString(getenv(modelKey), defaultDS4Model)
		ctxKey := "TURING_LOCAL_CONTEXT_WINDOW_TOKENS"
		if getenv(ctxKey) == "" && getenv("TURING_DS4_CONTEXT_WINDOW_TOKENS") != "" {
			ctxKey = "TURING_DS4_CONTEXT_WINDOW_TOKENS"
		}
		outKey := "TURING_LOCAL_MAX_OUTPUT_TOKENS"
		if getenv(outKey) == "" && getenv("TURING_DS4_MAX_OUTPUT_TOKENS") != "" {
			outKey = "TURING_DS4_MAX_OUTPUT_TOKENS"
		}
		local.LocalContextWindowTokens, local.LocalMaxOutputTokens, err = providerContextLimits(getenv, ctxKey, outKey)
		if err != nil {
			return Config{}, err
		}
		visionKey := "TURING_LOCAL_VISION_ENABLED"
		if getenv(visionKey) == "" && getenv("TURING_DS4_VISION_ENABLED") != "" {
			visionKey = "TURING_DS4_VISION_ENABLED"
		}
		local.LocalVisionEnabled, err = boolValue(getenv, visionKey, false)
		if err != nil {
			return Config{}, err
		}
	case llm.LocalEngineOllama:
		modelKey := "TURING_LOCAL_MODEL"
		if getenv(modelKey) == "" && getenv("TURING_OLLAMA_MODEL") != "" {
			modelKey = "TURING_OLLAMA_MODEL"
		} else {
			modelKey = localKey(getenv, modelKey, "OLLAMA_MODEL", &local.DeprecatedKeys)
		}
		local.LocalModel = defaultString(getenv(modelKey), defaultLocalModel)
		ctxKey := "TURING_LOCAL_CONTEXT_WINDOW_TOKENS"
		if getenv(ctxKey) == "" && getenv("TURING_OLLAMA_CONTEXT_WINDOW_TOKENS") != "" {
			ctxKey = "TURING_OLLAMA_CONTEXT_WINDOW_TOKENS"
		} else {
			ctxKey = localKey(getenv, ctxKey, "OLLAMA_CONTEXT_WINDOW_TOKENS", &local.DeprecatedKeys)
		}
		outKey := "TURING_LOCAL_MAX_OUTPUT_TOKENS"
		if getenv(outKey) == "" && getenv("TURING_OLLAMA_MAX_OUTPUT_TOKENS") != "" {
			outKey = "TURING_OLLAMA_MAX_OUTPUT_TOKENS"
		} else {
			outKey = localKey(getenv, outKey, "OLLAMA_MAX_OUTPUT_TOKENS", &local.DeprecatedKeys)
		}
		local.LocalContextWindowTokens, local.LocalMaxOutputTokens, err = providerContextLimits(getenv, ctxKey, outKey)
		if err != nil {
			return Config{}, err
		}
		visionKey := "TURING_LOCAL_VISION_ENABLED"
		if getenv(visionKey) == "" && getenv("TURING_OLLAMA_VISION_ENABLED") != "" {
			visionKey = "TURING_OLLAMA_VISION_ENABLED"
		}
		local.LocalVisionEnabled, err = boolValue(getenv, visionKey, false)
		if err != nil {
			return Config{}, err
		}
	default:
		local.LocalModel = defaultString(getenv(localKey(getenv, "TURING_LOCAL_MODEL", "OLLAMA_MODEL", &local.DeprecatedKeys)), defaultLocalModel)
		local.LocalContextWindowTokens, local.LocalMaxOutputTokens, err = providerContextLimits(
			getenv,
			localKey(getenv, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS", "OLLAMA_CONTEXT_WINDOW_TOKENS", &local.DeprecatedKeys),
			localKey(getenv, "TURING_LOCAL_MAX_OUTPUT_TOKENS", "OLLAMA_MAX_OUTPUT_TOKENS", &local.DeprecatedKeys),
		)
		if err != nil {
			return Config{}, err
		}
		local.LocalVisionEnabled, err = boolValue(getenv, "TURING_LOCAL_VISION_ENABLED", false)
		if err != nil {
			return Config{}, err
		}
	}

	// Validate keep-alive whenever any configured engine (primary or sidecar)
	// speaks Ollama.
	hasSidecarOllama := local.LocalEngine != llm.LocalEngineOllama && getenv("TURING_OLLAMA_URL") != ""
	if local.LocalEngine == llm.LocalEngineOllama || hasSidecarOllama {
		keepAlive := defaultString(getenv("OLLAMA_KEEP_ALIVE"), defaultOllamaKeepAlive)
		if _, err := llm.EncodeOllamaKeepAlive(keepAlive); err != nil {
			return Config{}, fmt.Errorf("OLLAMA_KEEP_ALIVE: %w", err)
		}
		local.OllamaKeepAlive = keepAlive
	}

	primaryKeepAlive := ""
	if local.LocalEngine == llm.LocalEngineOllama {
		primaryKeepAlive = local.OllamaKeepAlive
	}
	local.LocalEngines = []LocalEngineConfig{{
		EngineID:            local.LocalEngine,
		Protocol:            local.LocalEngine,
		URL:                 local.LocalEngineURL,
		APIKey:              local.LocalEngineAPIKey,
		Label:               local.LocalEngineLabel,
		Model:               local.LocalModel,
		ContextWindowTokens: local.LocalContextWindowTokens,
		MaxOutputTokens:     local.LocalMaxOutputTokens,
		VisionEnabled:       local.LocalVisionEnabled,
		OllamaKeepAlive:     primaryKeepAlive,
		IsDefault:           true,
	}}

	// Optional side-by-side DS4 local engine.
	if local.LocalEngine != llm.LocalEngineDS4 {
		ds4Ctx, ds4Out, err := providerContextLimits(getenv, "TURING_DS4_CONTEXT_WINDOW_TOKENS", "TURING_DS4_MAX_OUTPUT_TOKENS")
		if err != nil {
			return Config{}, err
		}
		ds4Vision, err := boolValue(getenv, "TURING_DS4_VISION_ENABLED", false)
		if err != nil {
			return Config{}, err
		}
		if rawDS4URL := getenv("TURING_DS4_URL"); rawDS4URL != "" {
			parsedURL, err := endpointURLValue(getenv, "TURING_DS4_URL", "")
			if err != nil {
				return Config{}, err
			}
			ds4Endpoint, err := egress.ParseLocalEndpoint(parsedURL)
			if err != nil {
				return Config{}, fmt.Errorf("TURING_DS4_URL: %w", err)
			}
			local.LocalEngines = append(local.LocalEngines, LocalEngineConfig{
				EngineID:            llm.LocalEngineDS4,
				Protocol:            llm.LocalEngineDS4,
				URL:                 ds4Endpoint.Canonical,
				APIKey:              getenv("TURING_DS4_API_KEY"),
				Label:               "ds4",
				Model:               defaultString(getenv("TURING_DS4_MODEL"), defaultDS4Model),
				ContextWindowTokens: ds4Ctx,
				MaxOutputTokens:     ds4Out,
				VisionEnabled:       ds4Vision,
				IsDefault:           false,
			})
		}
	}

	// Optional side-by-side Ollama local engine.
	if local.LocalEngine != llm.LocalEngineOllama {
		ollamaCtx, ollamaOut, err := providerContextLimits(getenv, "TURING_OLLAMA_CONTEXT_WINDOW_TOKENS", "TURING_OLLAMA_MAX_OUTPUT_TOKENS")
		if err != nil {
			return Config{}, err
		}
		ollamaVision, err := boolValue(getenv, "TURING_OLLAMA_VISION_ENABLED", false)
		if err != nil {
			return Config{}, err
		}
		if rawOllamaURL := getenv("TURING_OLLAMA_URL"); rawOllamaURL != "" {
			parsedURL, err := endpointURLValue(getenv, "TURING_OLLAMA_URL", "")
			if err != nil {
				return Config{}, err
			}
			ollamaEndpoint, err := egress.ParseLocalEndpoint(parsedURL)
			if err != nil {
				return Config{}, fmt.Errorf("TURING_OLLAMA_URL: %w", err)
			}
			local.LocalEngines = append(local.LocalEngines, LocalEngineConfig{
				EngineID:            llm.LocalEngineOllama,
				Protocol:            llm.LocalEngineOllama,
				URL:                 ollamaEndpoint.Canonical,
				Label:               "Ollama",
				Model:               defaultString(getenv("TURING_OLLAMA_MODEL"), defaultLocalModel),
				ContextWindowTokens: ollamaCtx,
				MaxOutputTokens:     ollamaOut,
				VisionEnabled:       ollamaVision,
				OllamaKeepAlive:     local.OllamaKeepAlive,
				IsDefault:           false,
			})
		}
	}
	return local, nil
}

// localKey is the key to read for one local setting: the new name unless it is
// empty and the deprecated one is not.
func localKey(getenv func(string) string, newKey, oldKey string, deprecated *[]string) string {
	if getenv(newKey) == "" && getenv(oldKey) != "" {
		*deprecated = append(*deprecated, oldKey+" is deprecated; set "+newKey+" instead")
		return oldKey
	}
	return newKey
}

func providerContextLimits(
	getenv func(string) string,
	contextName string,
	outputName string,
) (int, int, error) {
	contextWindowTokens, err := nonNegativeInt32Value(getenv, contextName, llm.DefaultContextWindowTokens)
	if err != nil {
		return 0, 0, err
	}
	maxOutputTokens, err := nonNegativeInt32Value(getenv, outputName, llm.DefaultMaxOutputTokens)
	if err != nil {
		return 0, 0, err
	}
	if err := llm.ValidateContextLimits(contextWindowTokens, maxOutputTokens); err != nil {
		return 0, 0, fmt.Errorf("%s/%s: %w", contextName, outputName, err)
	}
	return contextWindowTokens, maxOutputTokens, nil
}

func endpointURLValue(getenv func(string) string, name string, defaultValue string) (string, error) {
	value := defaultString(getenv(name), defaultValue)
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("%s must be an absolute http or https URL with a non-empty host and no query or fragment", name)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if !parsed.IsAbs() || parsed.Hostname() == "" ||
		(scheme != "http" && scheme != "https") ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", fmt.Errorf("%s must be an absolute http or https URL with a non-empty host and no query or fragment", name)
	}
	return value, nil
}

func grpcAddr(getenv func(string) string) string {
	if value := getenv("ORCHESTRATOR_GRPC_ADDR"); value != "" {
		return value
	}
	if value := getenv("ORCHESTRATOR_INTERNAL_GRPC_ADDR"); value != "" {
		return value
	}
	return "turing-orchestrator:3001"
}

func intValue(getenv func(string) string, name string, defaultValue int) (int, error) {
	value := getenv(name)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return parsed, nil
}

func boolValue(getenv func(string) string, name string, defaultValue bool) (bool, error) {
	raw := getenv(name)
	if raw == "" {
		return defaultValue, nil
	}
	switch raw {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%s must be \"true\" or \"false\"", name)
	}
}

func nonNegativeInt32Value(getenv func(string) string, name string, defaultValue int) (int, error) {
	value, err := intValue(getenv, name, defaultValue)
	if err != nil {
		return 0, err
	}
	if value < 0 || int64(value) > math.MaxInt32 {
		return 0, fmt.Errorf("%s must be between 0 and %d", name, int64(math.MaxInt32))
	}
	return value, nil
}

func durationMillisecondsValue(getenv func(string) string, name string, defaultValue int64) (time.Duration, error) {
	value := getenv(name)
	if value == "" {
		value = strconv.FormatInt(defaultValue, 10)
	}
	milliseconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		var numberError *strconv.NumError
		if errors.As(err, &numberError) && errors.Is(numberError.Err, strconv.ErrRange) {
			return 0, fmt.Errorf("%s exceeds maximum duration of %d milliseconds", name, maxDurationMilliseconds())
		}
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if milliseconds <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", name)
	}
	maxMilliseconds := maxDurationMilliseconds()
	if milliseconds > maxMilliseconds {
		return 0, fmt.Errorf("%s exceeds maximum duration of %d milliseconds", name, maxMilliseconds)
	}
	return time.Duration(milliseconds) * time.Millisecond, nil
}

func approvalWaitTimeout(getenv func(string) string, approvalTTL time.Duration) (time.Duration, error) {
	margin := approvalExpiryRoundingMargin + approvalWaitPollTransportMargin
	if approvalTTL > time.Duration(math.MaxInt64)-margin {
		return 0, fmt.Errorf("TURING_APPROVAL_TIMEOUT_MS must leave room for approval wait margin")
	}
	minimum := approvalTTL + margin
	timeout, err := durationMillisecondsValue(getenv, "TURING_APPROVAL_WAIT_TIMEOUT_MS", minimum.Milliseconds())
	if err != nil {
		return 0, err
	}
	if timeout < minimum {
		return 0, fmt.Errorf("TURING_APPROVAL_WAIT_TIMEOUT_MS must cover effective approval expiry plus poll and transport margin")
	}
	return timeout, nil
}

func maxDurationMilliseconds() int64 {
	return int64(math.MaxInt64 / int64(time.Millisecond))
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
