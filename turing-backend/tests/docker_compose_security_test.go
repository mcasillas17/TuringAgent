package tests

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type composeDocument struct {
	Include  yaml.Node                 `yaml:"include"`
	Services map[string]composeService `yaml:"services"`
	Networks map[string]yaml.Node      `yaml:"networks"`
}

type composeService struct {
	Image             string             `yaml:"image"`
	Restart           string             `yaml:"restart"`
	Build             yaml.Node          `yaml:"build"`
	User              string             `yaml:"user"`
	ReadOnly          bool               `yaml:"read_only"`
	CapDrop           []string           `yaml:"cap_drop"`
	CapAdd            []string           `yaml:"cap_add"`
	SecurityOpt       []string           `yaml:"security_opt"`
	Privileged        bool               `yaml:"privileged"`
	Volumes           []string           `yaml:"volumes"`
	Tmpfs             []string           `yaml:"tmpfs"`
	VolumesFrom       []string           `yaml:"volumes_from"`
	Devices           []string           `yaml:"devices"`
	DeviceCgroupRules []string           `yaml:"device_cgroup_rules"`
	GPUs              yaml.Node          `yaml:"gpus"`
	Runtime           string             `yaml:"runtime"`
	Deploy            yaml.Node          `yaml:"deploy"`
	PID               string             `yaml:"pid"`
	IPC               string             `yaml:"ipc"`
	UsernsMode        string             `yaml:"userns_mode"`
	GroupAdd          []string           `yaml:"group_add"`
	Ports             []string           `yaml:"ports"`
	Expose            []string           `yaml:"expose"`
	Networks          []string           `yaml:"networks"`
	NetworkMode       string             `yaml:"network_mode"`
	Links             []string           `yaml:"links"`
	ExternalLinks     []string           `yaml:"external_links"`
	Environment       map[string]*string `yaml:"environment"`
	EnvironmentFile   yaml.Node          `yaml:"env_file"`
	Extends           yaml.Node          `yaml:"extends"`
	Secrets           yaml.Node          `yaml:"secrets"`
	DependsOn         yaml.Node          `yaml:"depends_on"`
	ExtraHosts        []string           `yaml:"extra_hosts"`
	Healthcheck       yaml.Node          `yaml:"healthcheck"`
}

type composeRuntimePolicy struct {
	user       string
	volumes    []string
	tmpfs      []string
	ports      []string
	expose     []string
	networks   []string
	extraHosts []string
}

func TestDockerComposeKeepsServiceSecretsLeastPrivilege(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	compose := string(data)

	orchestrator := composeServiceBlock(t, compose, "turing-orchestrator")
	requireNoEnvFile(t, "turing-orchestrator", orchestrator)
	requireContainsAll(t, "turing-orchestrator", orchestrator,
		"TURING_CLIENT_API_KEY:",
		"TURING_RUNTIME_TOKEN:",
		"TURING_APPROVAL_CONSUMER_TOKEN:",
		"TURING_MCP_FILES_CLEANUP_TOKEN:",
		"TURING_MCP_FILES_CLEANUP_TOKEN:",
		"MCP_FILES_BASE_URL:",
		// The orchestrator uses this internal-only URL only to reconcile
		// session-owned sandbox namespaces after deletion.
		"MCP_FILES_BASE_URL:",
		"TURING_APPROVAL_JWT_SECRET:",
		"TURING_EGRESS_SIGNING_SECRET:",
		"DATABASE_PATH:",
		"DATABASE_ENCRYPTION:",
		"SKILLS_ROOT:",
		"MEMORY_ROOT: /memory",
		// Display only: the host directory the vault is bound from, so the
		// client can name a folder the user can actually open. No file
		// operation and no confinement check ever reads it.
		"MEMORY_DISPLAY_ROOT: ${MEMORY_DISPLAY_ROOT:-}",
		"TEAM_ROOT: /team",
		// The orchestrator never calls OpenAI or mcp-files through its normal
		// bearer: it only reports
		// through GetConfig whether each is configured, so it holds a
		// Compose-derived boolean instead of the actual secret value.
		"MCP_FILES_ENABLED:",
		"OPENAI_ENABLED:",
		"TURING_AGENT_API_KEYS:",
		"TURING_WEB_ENABLED:",
		"TURING_WEB_SEARCH_PROVIDER:",
		"TURING_WEB_SEARCH_ENDPOINT:",
		"TURING_WEB_SEARCH_API_KEY:",
		"TURING_WEB_ALLOWED_DOMAINS:",
		"TURING_WEB_DENIED_DOMAINS:",
		"TURING_WEB_MAX_RESPONSE_BYTES:",
		"TURING_WEB_TIMEOUT_MS:",
	)
	requireContainsNone(t, "turing-orchestrator", orchestrator,
		"ORCHESTRATOR_GRPC_ADDR:",
		"MCP_SYSTEM_BASE_URL:",
		"FILES_SANDBOX_ROOT:",
		// A single shared internal token let a compromised approval consumer
		// present the runtime's own credential; this must never come back.
		"TURING_INTERNAL_TOKEN:",
		// Dead here even before the split: the orchestrator never calls
		// mcp-system and never used the token's value, only its presence.
		"MCP_SYSTEM_TOKEN_GENERAL:",
		// The orchestrator never calls mcp-files through its normal bearer or
		// OpenAI itself, so it must
		// never hold the bearer token or API key those calls would need.
		"MCP_FILES_TOKEN_GENERAL:",
		"OPENAI_API_KEY:",
		// The local engine's key is the runtime's alone: only it calls the
		// engine.
		"TURING_LOCAL_ENGINE_API_KEY:",
		"TURING_DS4_API_KEY:",
		// Harness profile command specs and MCP bridge tokens belong strictly to
		// workers; the orchestrator only gates TURING_AGENT_HARNESS_ENABLED.
		"TURING_HARNESS_PROFILES_JSON:",
		"TURING_HARNESS_MCP_BRIDGE_URL:",
		"TURING_HARNESS_MCP_BRIDGE_TOKEN:",
		"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS:",
	)

	agent := composeServiceBlock(t, compose, "turing-agent-runtime-general")
	requireNoEnvFile(t, "turing-agent-runtime-general", agent)
	requireContainsAll(t, "turing-agent-runtime-general", agent,
		"TURING_RUNTIME_TOKEN:",
		"ORCHESTRATOR_GRPC_ADDR:",
		"MCP_SYSTEM_BASE_URL:",
		"MCP_FILES_BASE_URL:",
		"MCP_SYSTEM_TOKEN_GENERAL:",
		"MCP_FILES_TOKEN_GENERAL:",
		"OLLAMA_BASE_URL:",
		"OLLAMA_CONTEXT_WINDOW_TOKENS:",
		"OLLAMA_MAX_OUTPUT_TOKENS:",
		"TURING_LOCAL_ENGINE:",
		"TURING_LOCAL_ENGINE_URL:",
		"TURING_LOCAL_ENGINE_API_KEY:",
		"OPENAI_API_KEY:",
		"OPENAI_CONTEXT_WINDOW_TOKENS:",
		"OPENAI_MAX_OUTPUT_TOKENS:",
		"TURING_AGENT_API_KEYS:",
	)
	requireContainsNone(t, "turing-agent-runtime-general", agent,
		"TURING_CLIENT_API_KEY:",
		"TURING_APPROVAL_JWT_SECRET:",
		// The runtime identity may claim jobs and read session history; it
		// must never hold the approval consumer's credential, or a
		// compromised runtime could impersonate mcp-files.
		"TURING_APPROVAL_CONSUMER_TOKEN:",
		"TURING_EGRESS_SIGNING_SECRET:",
		"TURING_MCP_FILES_CLEANUP_TOKEN:",
		// The vault is the orchestrator's alone. The runtime receives the
		// pinned snapshot on the job and framed tool results over gRPC; a
		// MEMORY_ROOT here would mean a second process reading the user's
		// persona, profile and beliefs off disk outside that contract.
		"MEMORY_ROOT:",
		// Web search credentials and web fetch configuration stay strictly in
		// the orchestrator, which owns SSRF enforcement and untrusted framing.
		"TURING_WEB_ENABLED:",
		"TURING_WEB_SEARCH_PROVIDER:",
		"TURING_WEB_SEARCH_ENDPOINT:",
		"TURING_WEB_SEARCH_API_KEY:",
		"TURING_WEB_ALLOWED_DOMAINS:",
		"TURING_WEB_DENIED_DOMAINS:",
		"TURING_WEB_MAX_RESPONSE_BYTES:",
		"TURING_WEB_TIMEOUT_MS:",
		// And the display path is no more theirs to know: it names the folder
		// on the user's own machine, and only the service that answers "where
		// is my memory?" has any reason to hold it.
		"MEMORY_DISPLAY_ROOT:",
		// Specialist profiles are read by the orchestrator alone; the runtime
		// never reads team/ off disk.
		"TEAM_ROOT:",
		// Public TLS credentials belong solely to the orchestrator's public
		// listener.
		"TURING_PUBLIC_TLS_CERT_FILE:",
		"TURING_PUBLIC_TLS_KEY_FILE:",
		"TURING_PUBLIC_TLS_CLIENT_CA_FILE:",
		// Blind-relay hub keys and configuration belong solely to the
		// orchestrator; workers never decrypt or poll the relay.
		"TURING_BLIND_RELAY_ENABLED:",
		"TURING_BLIND_RELAY_URL:",
		"TURING_BLIND_RELAY_HUB_KEY_FILE:",
		"TURING_BLIND_RELAY_PEERS_FILE:",
		// Sandboxed executable tool configuration stays strictly in the
		// orchestrator, which owns the confined out-of-process runner.
		"TURING_XTOOLS_ENABLED:",
		"TURING_XTOOLS_TIMEOUT_MS:",
		"TURING_XTOOLS_MAX_OUTPUT_BYTES:",
		"TURING_XTOOLS_WORKSPACE_ROOT:",
		"TURING_XTOOLS_SANDBOX_MODE:",
		"TURING_XTOOLS_CONTAINER_RUNTIME:",
		"TURING_XTOOLS_CONTAINER_IMAGE:",
		"TURING_XTOOLS_CONTAINER_USER:",
		"TURING_XTOOLS_CONTAINER_MEMORY_MB:",
		"TURING_XTOOLS_CONTAINER_CPUS:",
		"TURING_XTOOLS_CONTAINER_PIDS_LIMIT:",
		"TURING_XTOOLS_CONTAINER_TMPFS_MB:",
		"TURING_XTOOLS_CONTAINER_NETWORK:",
		// Agent harness feature gating belongs strictly to the orchestrator.
		"TURING_AGENT_HARNESS_ENABLED:",
	)

	system := composeServiceBlock(t, compose, "turing-mcp-system")
	requireNoEnvFile(t, "turing-mcp-system", system)
	requireContainsAll(t, "turing-mcp-system", system, "MCP_SYSTEM_TOKEN_GENERAL:")
	requireContainsNone(t, "turing-mcp-system", system,
		"TURING_CLIENT_API_KEY:",
		"TURING_RUNTIME_TOKEN:",
		"TURING_APPROVAL_CONSUMER_TOKEN:",
		"TURING_APPROVAL_JWT_SECRET:",
		"TURING_EGRESS_SIGNING_SECRET:",
		"OPENAI_API_KEY:",
		"OLLAMA_CONTEXT_WINDOW_TOKENS:",
		"OLLAMA_MAX_OUTPUT_TOKENS:",
		"TURING_LOCAL_ENGINE_API_KEY:",
		"TURING_LOCAL_ENGINE_URL:",
		"TURING_LOCAL_MODEL:",
		"TURING_DS4_API_KEY:",
		"TURING_DS4_URL:",
		"TURING_OLLAMA_URL:",
		"OPENAI_CONTEXT_WINDOW_TOKENS:",
		"OPENAI_MAX_OUTPUT_TOKENS:",
		// A tool server has no reason to hold a user's third-party API keys,
		// and it is the container most exposed to what a model asks for.
		"TURING_AGENT_API_KEYS:",
		"TURING_HARNESS_MCP_BRIDGE_URL:",
		"TURING_HARNESS_MCP_BRIDGE_TOKEN:",
		"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS:",
		// The vault under either of its names, same as the runtime and
		// mcp-files: the mount path is a confinement boundary and the display
		// path names a folder on the user's own machine.
		"MEMORY_ROOT:",
		"MEMORY_DISPLAY_ROOT:",
	)

	files := composeServiceBlock(t, compose, "turing-mcp-files")
	requireNoEnvFile(t, "turing-mcp-files", files)
	requireContainsAll(t, "turing-mcp-files", files,
		"build:",
		"context: ../..",
		"dockerfile: turing-backend/mcp-files/Dockerfile",
		"MCP_FILES_TOKEN_GENERAL:",
		"TURING_APPROVAL_JWT_SECRET:",
		"TURING_APPROVAL_CONSUMER_TOKEN:",
		"ORCHESTRATOR_GRPC_ADDR:",
		"FILES_SANDBOX_ROOT: /sandbox",
	)
	requireContainsNone(t, "turing-mcp-files", files,
		"TURING_CLIENT_API_KEY:",
		"TURING_EGRESS_SIGNING_SECRET:",
		"OPENAI_API_KEY:",
		"OLLAMA_CONTEXT_WINDOW_TOKENS:",
		"OLLAMA_MAX_OUTPUT_TOKENS:",
		"TURING_LOCAL_ENGINE_API_KEY:",
		"TURING_LOCAL_ENGINE_URL:",
		"TURING_LOCAL_MODEL:",
		"TURING_DS4_API_KEY:",
		"TURING_DS4_URL:",
		"TURING_OLLAMA_URL:",
		"OPENAI_CONTEXT_WINDOW_TOKENS:",
		"OPENAI_MAX_OUTPUT_TOKENS:",
		"TURING_AGENT_API_KEYS:",
		"TURING_HARNESS_MCP_BRIDGE_URL:",
		"TURING_HARNESS_MCP_BRIDGE_TOKEN:",
		"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS:",
		"ORCHESTRATOR_INTERNAL_BASE_URL:",
		"${FILES_SANDBOX_ROOT",
		// The sandbox and the vault are separate confinement domains owned by
		// separate processes. mcp-files must not learn where the vault is,
		// under either name.
		"MEMORY_ROOT:",
		"MEMORY_DISPLAY_ROOT:",
		"TEAM_ROOT:",
		// mcp-files may only consume approvals; it must never hold the
		// runtime's credential, or a compromised mcp-files could claim jobs
		// and read conversation history through RuntimeService/SessionService.
		"TURING_RUNTIME_TOKEN:",
	)

	allowedEnvironment := map[string][]string{
		"turing-orchestrator": {
			"TURING_CLIENT_API_KEY",
			"TURING_RUNTIME_TOKEN",
			"TURING_APPROVAL_CONSUMER_TOKEN",
			"TURING_MCP_FILES_CLEANUP_TOKEN",
			"MCP_FILES_BASE_URL",
			"MCP_FILES_ENABLED",
			"OPENAI_ENABLED",
			"TURING_APPROVAL_JWT_SECRET",
			"TURING_EGRESS_SIGNING_SECRET",
			"TURING_CURSOR_HMAC_SECRET",
			"TURING_INTEGRATION_KEY",
			"ORCHESTRATOR_PUBLIC_PORT",
			"ORCHESTRATOR_INTERNAL_PORT",
			"TURING_PUBLIC_TLS_CERT_FILE",
			"TURING_PUBLIC_TLS_KEY_FILE",
			"TURING_PUBLIC_TLS_CLIENT_CA_FILE",
			"DATABASE_PATH",
			"DATABASE_ENCRYPTION",
			"SKILLS_ROOT",
			"MEMORY_ROOT",
			"MEMORY_DISPLAY_ROOT",
			"TEAM_ROOT",
			"MCP_CONFIG_ROOT",
			"OLLAMA_MODEL",
			"OLLAMA_CONTEXT_WINDOW_TOKENS",
			"TURING_LOCAL_ENGINE",
			"TURING_LOCAL_MODEL",
			"TURING_LOCAL_CONTEXT_WINDOW_TOKENS",
			"TURING_LOCAL_VISION_ENABLED",
			"TURING_DS4_MODEL",
			"TURING_DS4_CONTEXT_WINDOW_TOKENS",
			"TURING_OLLAMA_MODEL",
			"TURING_OLLAMA_CONTEXT_WINDOW_TOKENS",
			"TURING_LOCAL_EMBEDDINGS_ENABLED",
			"TURING_LOCAL_EMBEDDINGS_ENGINE",
			"TURING_LOCAL_EMBEDDINGS_URL",
			"TURING_LOCAL_EMBEDDINGS_MODEL",
			"TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS",
			"TURING_TOOL_EVIDENCE_ALLOWLIST",
			"TURING_TOOL_EVIDENCE_MAX_BYTES",
			"TURING_SESSION_SUMMARIES_ENABLED",
			"OPENAI_BASE_URL",
			"OPENAI_MODEL",
			"OPENAI_CONTEXT_WINDOW_TOKENS",
			"OPENAI_VISION_ENABLED",
			"TURING_AGENT_API_KEYS",
			"TURING_JOB_TIMEOUT_MS",
			"TURING_JOB_REAPER_INTERVAL_MS",
			// TUR-010's queue bounds. They carry no secret and belong to the
			// orchestrator alone: nothing else owns queue state, so no worker
			// or tool server has any reason to be told how long work waits.
			"TURING_QUEUE_NO_WORKER_TIMEOUT_MS",
			"TURING_QUEUE_MAX_WAIT_MS",
			"TURING_QUEUE_TIMEOUT_POLICY",
			// TUR-011's delta coalescing bounds belong to the orchestrator alone,
			// since it owns SQLite persistence of streamed message.delta events.
			"TURING_DELTA_FLUSH_INTERVAL_MS",
			"TURING_DELTA_FLUSH_MAX_BYTES",
			"TURING_AUTOMATION_TICK_MS",
			"TURING_JOB_MAX_ATTEMPTS",
			"TURING_MAX_CONCURRENT_RUNS_GENERAL",
			"TURING_ATTENDED_RESERVE_SLOTS",
			"TURING_MAX_TOOL_CALLS_PER_RUN",
			"TURING_APPROVAL_TIMEOUT_MS",
			// Delegation is the orchestrator's decision alone: it builds the
			// roster and creates every child, so no worker needs the flag.
			"TURING_AGENT_TEAM_ENABLED",
			"TURING_PROACTIVE_AUTO_ENABLED",
			"TURING_MAX_DELEGATIONS_PER_RUN",
			"TURING_DELEGATION_RESULT_MAX_BYTES",
			// Orchestrator-owned web search & fetch tools: all outbound web
			// requests, SSRF enforcement, domain policy, and search credentials
			// stay strictly inside the orchestrator.
			"TURING_WEB_ENABLED",
			"TURING_WEB_SEARCH_PROVIDER",
			"TURING_WEB_SEARCH_ENDPOINT",
			"TURING_WEB_SEARCH_API_KEY",
			"TURING_WEB_ALLOWED_DOMAINS",
			"TURING_WEB_DENIED_DOMAINS",
			"TURING_WEB_MAX_RESPONSE_BYTES",
			"TURING_WEB_TIMEOUT_MS",
			"TURING_MCP_CLIENT_ERA",
			"TURING_MCP_TASKS_ENABLED",
			"TURING_MCP_DEFERRED_RESULTS_ENABLED",
			"TURING_MCP_DEFERRED_TIMEOUT_MS",
			"TURING_MCP_ELICITATION_ENABLED",
			"TURING_MCP_URL_ELICITATION_ENABLED",
			// Opt-in loopback-only inbound MCP server (MCPX-001/MCPX-002),
			// OAuth 2.1 host bridge, and inbound A2A v1.0 server (A2A-002)
			// live strictly in the orchestrator; workers and MCP servers never
			// expose them.
			"TURING_MCP_SERVER_ENABLED",
			"TURING_MCP_SERVER_PORT",
			"TURING_MCP_SERVER_ALLOWED_ORIGINS",
			"TURING_MCP_SERVER_PUBLIC_URL",
			"TURING_MCP_OAUTH_ENABLED",
			"TURING_MCP_OAUTH_DCR_ENABLED",
			"TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS",
			"TURING_INBOUND_A2A_ENABLED",
			"TURING_INBOUND_A2A_PORT",
			"TURING_INBOUND_A2A_PUBLIC_URL",
			"TURING_INBOUND_A2A_ALLOWED_ORIGINS",
			// Channel gateway identity and opt-in Slack Socket Mode / Telegram
			// long-polling adapters (CHN-001, CHN-SL-001, CHN-TG-001) stay
			// strictly in the orchestrator.
			"TURING_CHANNEL_GATEWAY_TOKEN",
			"TURING_SLACK_SOCKET_MODE_ENABLED",
			"TURING_TELEGRAM_POLLING_ENABLED",
			"TURING_WHATSAPP_ENABLED",
			"TURING_TEAMS_ENABLED",
			// Local-first voice STT/TTS endpoints and audio retention (MOD-003)
			// stay strictly in the orchestrator.
			"TURING_VOICE_STT_URL",
			"TURING_VOICE_STT_MODEL",
			"TURING_VOICE_TTS_URL",
			"TURING_VOICE_TTS_MODEL",
			"TURING_VOICE_TTS_VOICE",
			"TURING_VOICE_TIMEOUT_MS",
			"TURING_VOICE_AUDIO_TTL_SECONDS",
			// Opt-in outbound-only blind-relay hub bridge (MOB-002 / MCPX-002)
			// stays strictly in the orchestrator.
			"TURING_BLIND_RELAY_ENABLED",
			"TURING_BLIND_RELAY_URL",
			"TURING_BLIND_RELAY_HUB_KEY_FILE",
			"TURING_BLIND_RELAY_PEERS_FILE",
			"TURING_BLIND_RELAY_POLL_INTERVAL_MS",
			"TURING_BLIND_RELAY_REQUEST_TIMEOUT_MS",
			"TURING_BLIND_RELAY_ENVELOPE_TTL_MS",
			"TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES",
			// Opt-in sandboxed executable custom tool runtime (XTOOL-001/002)
			// stays strictly in the orchestrator with zero Docker socket access.
			"TURING_XTOOLS_ENABLED",
			"TURING_XTOOLS_TIMEOUT_MS",
			"TURING_XTOOLS_MAX_OUTPUT_BYTES",
			"TURING_XTOOLS_WORKSPACE_ROOT",
			"TURING_XTOOLS_SANDBOX_MODE",
			"TURING_XTOOLS_CONTAINER_RUNTIME",
			"TURING_XTOOLS_CONTAINER_IMAGE",
			"TURING_XTOOLS_CONTAINER_USER",
			"TURING_XTOOLS_CONTAINER_MEMORY_MB",
			"TURING_XTOOLS_CONTAINER_CPUS",
			"TURING_XTOOLS_CONTAINER_PIDS_LIMIT",
			"TURING_XTOOLS_CONTAINER_TMPFS_MB",
			"TURING_XTOOLS_CONTAINER_NETWORK",
			// Opt-in external agent harness provider routing (orchestrator only).
			"TURING_AGENT_HARNESS_ENABLED",
		},
		"turing-agent-runtime-general": {
			"TURING_RUNTIME_TOKEN",
			"ORCHESTRATOR_GRPC_ADDR",
			"TURING_WORKER_ID",
			"TURING_JOB_TIMEOUT_MS",
			"TURING_MAX_CONCURRENT_RUNS_GENERAL",
			"TURING_MAX_TOOL_CALLS_PER_RUN",
			"TURING_MAX_TOOL_ITERATIONS",
			"TURING_MODEL_TIMEOUT_MS",
			"TURING_TOOL_TIMEOUT_MS",
			"TURING_APPROVAL_TIMEOUT_MS",
			"TURING_APPROVAL_WAIT_TIMEOUT_MS",
			"TURING_TOOL_TOTAL_TIMEOUT_MS",
			"MCP_SYSTEM_BASE_URL",
			"MCP_FILES_BASE_URL",
			"MCP_SYSTEM_TOKEN_GENERAL",
			"MCP_FILES_TOKEN_GENERAL",
			"TURING_MCP_CLIENT_ERA",
			"TURING_SESSION_SUMMARIES_ENABLED",
			"OLLAMA_BASE_URL",
			"OLLAMA_MODEL",
			"OLLAMA_CONTEXT_WINDOW_TOKENS",
			"OLLAMA_MAX_OUTPUT_TOKENS",
			"OLLAMA_KEEP_ALIVE",
			"TURING_LOCAL_ENGINE",
			"TURING_LOCAL_ENGINE_URL",
			"TURING_LOCAL_ENGINE_API_KEY",
			"TURING_LOCAL_ENGINE_LABEL",
			"TURING_LOCAL_MODEL",
			"TURING_LOCAL_CONTEXT_WINDOW_TOKENS",
			"TURING_LOCAL_MAX_OUTPUT_TOKENS",
			"TURING_LOCAL_VISION_ENABLED",
			"TURING_DS4_URL",
			"TURING_DS4_MODEL",
			"TURING_DS4_API_KEY",
			"TURING_DS4_CONTEXT_WINDOW_TOKENS",
			"TURING_DS4_MAX_OUTPUT_TOKENS",
			"TURING_DS4_VISION_ENABLED",
			"TURING_OLLAMA_URL",
			"TURING_OLLAMA_MODEL",
			"TURING_OLLAMA_CONTEXT_WINDOW_TOKENS",
			"TURING_OLLAMA_MAX_OUTPUT_TOKENS",
			"TURING_OLLAMA_VISION_ENABLED",
			"OPENAI_BASE_URL",
			"OPENAI_API_KEY",
			"OPENAI_MODEL",
			"OPENAI_CONTEXT_WINDOW_TOKENS",
			"OPENAI_MAX_OUTPUT_TOKENS",
			"OPENAI_VISION_ENABLED",
			"TURING_AGENT_API_KEYS",
			"TURING_HARNESS_PROFILES_JSON",
			"TURING_HARNESS_MCP_BRIDGE_URL",
			"TURING_HARNESS_MCP_BRIDGE_TOKEN",
			"TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS",
		},
		"turing-mcp-system": {
			"MCP_SYSTEM_TOKEN_GENERAL",
		},
		"turing-mcp-files": {
			"MCP_FILES_TOKEN_GENERAL",
			"TURING_APPROVAL_JWT_SECRET",
			"TURING_APPROVAL_CONSUMER_TOKEN",
			"TURING_MCP_FILES_CLEANUP_TOKEN",
			"ORCHESTRATOR_GRPC_ADDR",
			"FILES_SANDBOX_ROOT",
		},
	}
	document := decodeComposeDocument(t, compose)
	for _, serviceName := range sortedServiceNames(document) {
		service := document.Services[serviceName]
		allowed, known := allowedEnvironment[serviceName]
		if !known {
			t.Errorf("%s has no explicit environment policy", serviceName)
			continue
		}
		if yamlNodePresent(service.EnvironmentFile) {
			t.Errorf("%s uses env_file instead of explicit environment entries", serviceName)
		}
		if yamlNodePresent(service.Secrets) {
			t.Errorf("%s uses unapproved Compose secrets", serviceName)
		}
		for _, vol := range service.Volumes {
			if strings.Contains(strings.ToLower(vol), "docker.sock") {
				t.Errorf("%s mounts a Docker socket (%q), violating XTOOL-001 confinement", serviceName, vol)
			}
		}
		actual := make([]string, 0, len(service.Environment))
		for name, value := range service.Environment {
			actual = append(actual, name)
			if value == nil {
				t.Errorf("%s inherits %s from the host environment", serviceName, name)
			}
		}
		sort.Strings(actual)
		sort.Strings(allowed)
		if !equalStrings(actual, allowed) {
			t.Errorf("%s environment = %v, want %v", serviceName, actual, allowed)
		}
	}
}

// The services own the local engine's defaults and read an old OLLAMA_* name
// only while its TURING_LOCAL_* replacement is empty, so Compose must pass
// each one through empty when unset: a default here would make a fresh
// install read a deprecated key, or hide an old .env's value behind a new
// one.
func TestLocalEngineKeysHaveNoComposeDefault(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	compose := string(data)
	for _, service := range []string{"turing-orchestrator", "turing-agent-runtime-general"} {
		block := composeServiceBlock(t, compose, service)
		for _, line := range strings.Split(block, "\n") {
			key, value, found := strings.Cut(strings.TrimSpace(line), ": ")
			localKey := strings.HasPrefix(key, "TURING_LOCAL_") || strings.HasPrefix(key, "TURING_DS4_") || strings.HasPrefix(key, "TURING_OLLAMA_") ||
				key == "OLLAMA_BASE_URL" || key == "OLLAMA_MODEL" ||
				key == "OLLAMA_CONTEXT_WINDOW_TOKENS" || key == "OLLAMA_MAX_OUTPUT_TOKENS"
			if !found || !localKey {
				continue
			}
			if value != "${"+key+":-}" {
				t.Fatalf("%s passes %s as %q, want ${%s:-}", service, key, value, key)
			}
		}
	}
}

func TestEveryBackendImageRunsAsExplicitNonRootUser(t *testing.T) {
	composePath := filepath.Join("..", "infra", "docker-compose.yml")
	tests := map[string]struct {
		context  string
		path     string
		user     string
		snippets []string
	}{
		"turing-orchestrator": {
			context: filepath.Join("..", ".."),
			path:    filepath.Join("..", "orchestrator-go", "Dockerfile"),
			user:    "turing-orchestrator:turing-orchestrator",
			snippets: []string{
				"groupadd --gid 1000 turing-orchestrator",
				"useradd --uid 1000 --gid 1000",
			},
		},
		"turing-agent-runtime-general": {
			context: filepath.Join("..", ".."),
			path:    filepath.Join("..", "agent-runtime-go", "Dockerfile"),
			user:    "turing-agent-runtime:turing-agent-runtime",
			snippets: []string{
				"groupadd --gid 1000 turing-agent-runtime",
				"useradd --uid 1000 --gid 1000",
			},
		},
		"turing-mcp-system": {
			context: filepath.Join("..", "mcp-system"),
			path:    filepath.Join("..", "mcp-system", "Dockerfile"),
			user:    "mcp-system:mcp-system",
			snippets: []string{
				"addgroup -g 1000 -S mcp-system",
				"adduser -u 1000 -S -G mcp-system mcp-system",
			},
		},
		"turing-mcp-files": {
			context: filepath.Join("..", ".."),
			path:    filepath.Join("..", "mcp-files", "Dockerfile"),
			user:    "mcp-files:mcp-files",
			snippets: []string{
				"addgroup -g 1000 -S mcp-files",
				"adduser -u 1000 -S -G mcp-files mcp-files",
			},
		},
	}
	composeData, err := os.ReadFile(composePath)
	if err != nil {
		t.Fatal(err)
	}
	document := decodeComposeDocument(t, string(composeData))
	for _, serviceName := range sortedServiceNames(document) {
		t.Run(serviceName, func(t *testing.T) {
			test, known := tests[serviceName]
			if !known {
				t.Fatalf("%s has no Dockerfile non-root policy", serviceName)
			}
			contextPath, dockerfilePath, err := composeBuildPaths(composePath, document.Services[serviceName].Build)
			if err != nil {
				t.Fatalf("%s build: %v", serviceName, err)
			}
			expectedContext, err := filepath.Abs(test.context)
			if err != nil {
				t.Fatal(err)
			}
			if contextPath != expectedContext {
				t.Errorf("%s build context = %q, want %q", serviceName, contextPath, expectedContext)
			}
			expectedPath, err := filepath.Abs(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if dockerfilePath != expectedPath {
				t.Errorf("%s builds %q, want %q", serviceName, dockerfilePath, expectedPath)
			}
			data, err := os.ReadFile(dockerfilePath)
			if err != nil {
				t.Fatal(err)
			}
			dockerfile := string(data)
			for _, snippet := range test.snippets {
				if !strings.Contains(dockerfile, snippet) {
					t.Errorf("%s Dockerfile missing %q", serviceName, snippet)
				}
			}
			if got := dockerfileFinalUser(dockerfile); got != test.user {
				t.Errorf("%s final runtime USER = %q, want %q", serviceName, got, test.user)
			}
			if dockerfileDeclaresVolume(dockerfile) {
				t.Errorf("%s Dockerfile declares VOLUME and bypasses the Compose writable-storage allowlist", serviceName)
			}
		})
	}
}

func TestBuiltBackendImagesDeclareNoWritableVolumes(t *testing.T) {
	if os.Getenv("TURING_DOCKER_SECURITY_LIVE") != "1" {
		t.Skip("set TURING_DOCKER_SECURITY_LIVE=1 to build and inspect backend images")
	}
	project := fmt.Sprintf("tur005-image-security-%d", os.Getpid())
	composeArgs := []string{
		"compose",
		"--project-name", project,
		"--env-file", filepath.Join("..", ".env.example"),
		"-f", filepath.Join("..", "infra", "docker-compose.yml"),
	}
	environment := append(os.Environ(),
		fmt.Sprintf("HOST_UID=%d", os.Getuid()),
		fmt.Sprintf("HOST_GID=%d", os.Getgid()),
	)
	runDocker := func(input string, args ...string) string {
		t.Helper()
		command := exec.Command("docker", args...)
		command.Env = environment
		if input != "" {
			command.Stdin = strings.NewReader(input)
		}
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("docker %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}

	runDocker("", append(composeArgs, "build", "--quiet")...)
	images := strings.Fields(runDocker("", append(composeArgs, "config", "--images")...))
	if len(images) != 4 {
		t.Fatalf("built image count = %d (%v), want 4", len(images), images)
	}
	t.Cleanup(func() {
		for _, image := range images {
			_ = exec.Command("docker", "image", "rm", image).Run()
		}
	})
	for _, image := range images {
		if volumes := dockerImageDeclaredVolumes(t, image); volumes != "null" && volumes != "{}" {
			t.Errorf("%s declares inherited writable volumes: %s", image, volumes)
		}
	}

	fixture := project + "-declared-volume"
	t.Cleanup(func() { _ = exec.Command("docker", "image", "rm", fixture).Run() })
	runDocker("FROM alpine:3.20\nVOLUME /probe\n", "build", "--quiet", "--tag", fixture, "-")
	if volumes := dockerImageDeclaredVolumes(t, fixture); volumes == "null" || volumes == "{}" {
		t.Fatalf("volume detector missed fixture image metadata: %s", volumes)
	}
}

func TestEveryComposeServiceUsesLeastPrivilegeRuntime(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	document := decodeComposeDocument(t, string(data))
	for _, violation := range composeInheritanceViolations(document) {
		t.Error(violation)
	}
	for _, violation := range composeNetworkDefinitionViolations(document, []string{"net-files", "net-mcp-registry", "net-system"}) {
		t.Error(violation)
	}
	policies := map[string]composeRuntimePolicy{
		"turing-orchestrator": {
			user:       "${HOST_UID:?Use scripts/compose.sh to launch}:${HOST_GID:?Use scripts/compose.sh to launch}",
			volumes:    []string{"../data:/app/data", "../skills:/skills", "../mcp:/mcp:ro", "../memory:/memory", "../team:/team:ro"},
			tmpfs:      []string{"/dev/shm:ro,nosuid,nodev,noexec,size=64k"},
			ports:      []string{"127.0.0.1:${ORCHESTRATOR_PUBLIC_PORT:-3000}:${ORCHESTRATOR_PUBLIC_PORT:-3000}"},
			expose:     []string{"3001"},
			networks:   []string{"net-system", "net-files", "net-mcp-registry"},
			extraHosts: []string{"host.docker.internal:host-gateway"},
		},
		"turing-agent-runtime-general": {
			user:       "turing-agent-runtime:turing-agent-runtime",
			tmpfs:      []string{"/dev/shm:ro,nosuid,nodev,noexec,size=64k"},
			networks:   []string{"net-system", "net-files"},
			extraHosts: []string{"host.docker.internal:host-gateway"},
		},
		"turing-mcp-system": {
			user:     "mcp-system:mcp-system",
			tmpfs:    []string{"/dev/shm:ro,nosuid,nodev,noexec,size=64k"},
			expose:   []string{"7100"},
			networks: []string{"net-system"},
		},
		"turing-mcp-files": {
			user:     "${HOST_UID:?Use scripts/compose.sh to launch}:${HOST_GID:?Use scripts/compose.sh to launch}",
			volumes:  []string{"../sandbox:/sandbox"},
			tmpfs:    []string{"/dev/shm:ro,nosuid,nodev,noexec,size=64k"},
			expose:   []string{"7110"},
			networks: []string{"net-files"},
		},
	}

	serviceNames := sortedServiceNames(document)
	if len(serviceNames) == 0 {
		t.Fatal("docker-compose.yml has no backend services")
	}
	for _, serviceName := range serviceNames {
		service := document.Services[serviceName]
		policy, known := policies[serviceName]
		if !known {
			t.Errorf("%s has no explicit container security policy", serviceName)
			continue
		}
		for _, violation := range composeRuntimePolicyViolations(serviceName, service, policy) {
			t.Error(violation)
		}
	}
}

func TestDecodeComposeDocumentResolvesSecurityRelevantYAMLForms(t *testing.T) {
	compose := `
services:
  base: &hardening
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
  guarded: # inline comments remain part of the service map
    <<: *hardening
    user: "1000:1000"
    "cap_add": [SYS_ADMIN]
    "volumes": ["/etc:/host-etc"]
    volumes_from: [another]
    environment:
      # comments do not truncate the environment policy
      "TURING_AGENT_API_KEYS": ${TURING_AGENT_API_KEYS:-}
    "env_file": [".env"]
    secrets: [api_key]
`
	document := decodeComposeDocument(t, compose)
	service := document.Services["guarded"]
	if !service.ReadOnly ||
		!equalStrings(service.CapDrop, []string{"ALL"}) ||
		!equalStrings(service.SecurityOpt, []string{"no-new-privileges:true"}) ||
		!equalStrings(service.CapAdd, []string{"SYS_ADMIN"}) ||
		!equalStrings(service.Volumes, []string{"/etc:/host-etc"}) ||
		!equalStrings(service.VolumesFrom, []string{"another"}) {
		t.Fatalf("decoded security policy = %+v", service)
	}
	if _, ok := service.Environment["TURING_AGENT_API_KEYS"]; !ok {
		t.Fatal("quoted environment key was not decoded")
	}
	if !yamlNodePresent(service.EnvironmentFile) || !yamlNodePresent(service.Secrets) {
		t.Fatal("env_file or secrets escaped structured decoding")
	}
}

func TestComposeInheritanceCannotBypassSecurityPolicy(t *testing.T) {
	tests := map[string]struct {
		compose string
		want    string
	}{
		"top-level include": {
			compose: `
include: [inherited-compose.yml]
services:
  guarded:
    image: alpine
`,
			want: "top-level include",
		},
		"service extends": {
			compose: `
services:
  guarded:
    extends:
      file: inherited-compose.yml
      service: inherited
    image: alpine
`,
			want: "guarded uses extends",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			document := decodeComposeDocument(t, test.compose)
			violations := composeInheritanceViolations(document)
			if !strings.Contains(strings.Join(violations, "\n"), test.want) {
				t.Fatalf("composeInheritanceViolations() = %v, want a violation containing %q", violations, test.want)
			}
		})
	}
}

func TestComposeRuntimePolicyRejectsPrivilegeAndExposureBypasses(t *testing.T) {
	policy := composeRuntimePolicy{
		user:     "app:app",
		expose:   []string{"7100"},
		networks: []string{"internal"},
	}
	tests := map[string]struct {
		compose string
		want    []string
	}{
		"missing identity and extra access": {
			compose: `
services:
  guarded:
    image: alpine:3.20
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    devices: ["/dev/kvm:/dev/kvm"]
    device_cgroup_rules: ["c 195:* rmw"]
    gpus: all
    runtime: nvidia
    deploy:
      resources:
        reservations:
          devices:
            - driver: nvidia
              capabilities: [gpu]
    pid: host
    ipc: host
    userns_mode: host
    group_add: ["0"]
    extra_hosts: ["host.docker.internal:host-gateway"]
    ports: ["7100:7100"]
    network_mode: host
`,
			want: []string{
				"missing Compose user",
				"unapproved image",
				"devices",
				"device cgroup rules",
				"GPU access",
				"container runtime",
				"deploy resources",
				"pid namespace",
				"IPC namespace",
				"user namespace",
				"supplementary groups",
				"host aliases",
				"ports",
				"expose",
				"networks",
				"network_mode",
			},
		},
		"root identity": {
			compose: `
services:
  guarded:
    user: "0:0"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    expose: ["7100"]
    networks: [internal]
`,
			want: []string{"uses root Compose user"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			document := decodeComposeDocument(t, test.compose)
			violations := strings.Join(composeRuntimePolicyViolations("guarded", document.Services["guarded"], policy), "\n")
			for _, want := range test.want {
				if !strings.Contains(violations, want) {
					t.Errorf("violations %q do not contain %q", violations, want)
				}
			}
		})
	}
}

func TestDecodeComposeDocumentRejectsUnknownServiceKeys(t *testing.T) {
	_, err := parseComposeDocument(`
services:
  guarded:
    image: alpine
    unreviewed_privilege_path: enabled
`)
	if err == nil {
		t.Fatal("parseComposeDocument accepted an unknown service key")
	}
}

func TestComposeNetworkDefinitionsRemainProjectScoped(t *testing.T) {
	document := decodeComposeDocument(t, `
services:
  guarded:
    image: alpine
    networks: [internal]
networks:
  internal:
    external: true
`)
	violations := strings.Join(composeNetworkDefinitionViolations(document, []string{"internal"}), "\n")
	if !strings.Contains(violations, "must use an empty project-scoped definition") {
		t.Fatalf("network violations = %q, want an external-network rejection", violations)
	}
}

func TestComposeDockerfilePathSupportsCanonicalBuildForms(t *testing.T) {
	composePath := filepath.Join(string(filepath.Separator), "repo", "turing-backend", "infra", "docker-compose.yml")
	document := decodeComposeDocument(t, `
services:
  scalar:
    build: ../mcp-system
  mapping:
    build:
      context: ../..
      dockerfile: turing-backend/orchestrator-go/Dockerfile
  targeted:
    build:
      context: ../..
      dockerfile: turing-backend/orchestrator-go/Dockerfile
      target: build
`)
	tests := map[string]string{
		"scalar":  filepath.Join(string(filepath.Separator), "repo", "turing-backend", "mcp-system", "Dockerfile"),
		"mapping": filepath.Join(string(filepath.Separator), "repo", "turing-backend", "orchestrator-go", "Dockerfile"),
	}
	for serviceName, want := range tests {
		got, err := composeDockerfilePath(composePath, document.Services[serviceName].Build)
		if err != nil {
			t.Fatalf("%s build: %v", serviceName, err)
		}
		if got != want {
			t.Errorf("%s Dockerfile = %q, want %q", serviceName, got, want)
		}
	}
	if _, err := composeDockerfilePath(composePath, document.Services["targeted"].Build); err == nil {
		t.Fatal("composeDockerfilePath accepted a non-default target stage")
	}
}

func TestComposeBuildPathsExposeBroadenedContext(t *testing.T) {
	composePath := filepath.Join(string(filepath.Separator), "repo", "turing-backend", "infra", "docker-compose.yml")
	document := decodeComposeDocument(t, `
services:
  canonical:
    build:
      context: ../..
      dockerfile: turing-backend/orchestrator-go/Dockerfile
  broadened:
    build:
      context: ../../..
      dockerfile: repo/turing-backend/orchestrator-go/Dockerfile
`)
	canonicalContext, canonicalDockerfile, err := composeBuildPaths(composePath, document.Services["canonical"].Build)
	if err != nil {
		t.Fatal(err)
	}
	broadenedContext, broadenedDockerfile, err := composeBuildPaths(composePath, document.Services["broadened"].Build)
	if err != nil {
		t.Fatal(err)
	}
	if canonicalDockerfile != broadenedDockerfile {
		t.Fatalf("fixture Dockerfiles differ: %q != %q", canonicalDockerfile, broadenedDockerfile)
	}
	if canonicalContext == broadenedContext {
		t.Fatalf("broadened context = canonical context %q", canonicalContext)
	}
}

func TestDockerfileFinalUserUsesLastRuntimeStageInstruction(t *testing.T) {
	for name, dockerfile := range map[string]string{
		"space separated": "FROM alpine AS build\nUSER builder\nFROM alpine\nUSER app\nUSER root\n",
		"tab separated":   "FROM alpine AS build\nUSER builder\nFROM alpine\nUSER app\nUSER\troot\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := dockerfileFinalUser(dockerfile); got != "root" {
				t.Fatalf("dockerfileFinalUser() = %q, want root", got)
			}
		})
	}
	if !dockerfileDeclaresVolume("FROM alpine\nVOLUME /tmp\nUSER app\n") {
		t.Fatal("dockerfileDeclaresVolume missed a writable image volume")
	}
}

func TestMCPComposeServicesUseRuntimeHardening(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	compose := string(data)

	for _, serviceName := range []string{"turing-mcp-system", "turing-mcp-files"} {
		block := composeServiceBlock(t, compose, serviceName)
		requireContainsAll(t, serviceName, block,
			"read_only: true",
			"cap_drop:",
			"- ALL",
			"security_opt:",
			"- no-new-privileges:true",
		)
	}

	files := composeServiceBlock(t, compose, "turing-mcp-files")
	requireContainsAll(t, "turing-mcp-files", files, "- ../sandbox:/sandbox")
	if strings.Contains(files, "../sandbox:/sandbox:ro") {
		t.Fatal("turing-mcp-files sandbox mount is read-only")
	}
}

func TestBindMountComposeServicesRequireValidatedHostIdentity(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, serviceName := range []string{"turing-orchestrator", "turing-mcp-files"} {
		service := composeServiceBlock(t, string(data), serviceName)
		requireContainsAll(t, serviceName, service,
			"${HOST_UID:?",
			"${HOST_GID:?",
		)
		if strings.Contains(service, "HOST_UID:-") || strings.Contains(service, "HOST_GID:-") {
			t.Errorf("%s permits a fallback identity instead of requiring validated host IDs", serviceName)
		}
	}
}

func TestRepositoryDockerignoreExcludesSensitiveAndGeneratedContent(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".dockerignore"))
	if err != nil {
		t.Fatal(err)
	}
	lines := make(map[string]bool)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			lines[line] = true
		}
	}
	for _, pattern := range []string{
		".git",
		".worktrees",
		".copilot",
		".env",
		".env.*",
		"**/.env",
		"**/.env.*",
		"**/.runtime",
		"**/data",
		"**/data.backup-*",
		"**/data.worktree-backup-*",
		"turing-backend/skills",
		"turing-backend/memory",
		"turing-backend/team",
		"**/sandbox",
		"**/node_modules",
		"**/.dart_tool",
		"**/build",
		"**/dist",
		"**/coverage",
		"**/*.log",
		"**/*.pem",
		"**/*.key",
		"**/*.cert",
	} {
		if !lines[pattern] {
			t.Errorf(".dockerignore missing %q", pattern)
		}
	}
	for _, overbroad := range []string{"**/skills", "**/memory", "memory", "**/team", "team"} {
		if lines[overbroad] {
			t.Errorf(".dockerignore uses overbroad runtime-state pattern %q", overbroad)
		}
	}
	for _, requiredInput := range []string{"go.mod", "go.sum", "gen", "turing-backend"} {
		if lines[requiredInput] {
			t.Errorf(".dockerignore excludes required Dockerfile input %q", requiredInput)
		}
	}
}

// The user's vault is runtime state and must stay out of every build context;
// the Go packages that happen to be named "memory" are source the images are
// built from. An unanchored **/memory pattern cannot tell them apart, so the
// exclusion is repository-scoped and this test pins both halves: the exact
// scoped line, and the packages it must not reach. The package assertions are
// filesystem checks on purpose — an enumeration that named directories which no
// longer exist would keep passing while protecting nothing.
func TestDockerignoreKeepsMemoryPackagesInTheBuildContext(t *testing.T) {
	lines := ignoreFileLines(t, ".dockerignore")
	const vault = "turing-backend/memory"
	if !lines[vault] {
		t.Errorf(".dockerignore missing the repository-scoped vault exclusion %q", vault)
	}
	for _, pattern := range []string{"**/memory", "memory", "**/memory/**", "*/memory"} {
		if lines[pattern] {
			t.Errorf(".dockerignore pattern %q also hides the Go packages named memory", pattern)
		}
	}
	for _, buildInput := range []string{
		filepath.Join("..", "agent-runtime-go", "internal", "memory"),
		filepath.Join("..", "orchestrator-go", "internal", "service", "memory"),
		filepath.Join("..", "orchestrator-go", "internal", "memoryfiles"),
	} {
		info, err := os.Stat(buildInput)
		if err != nil || !info.IsDir() {
			t.Errorf("%s is not a directory in this repository: %v", buildInput, err)
			continue
		}
		relative := filepath.ToSlash(filepath.Join("turing-backend", strings.TrimPrefix(filepath.ToSlash(buildInput), "../")))
		for line := range lines {
			if dockerignoreLineHides(line, relative) {
				t.Errorf(".dockerignore line %q excludes required build input %q", line, relative)
			}
		}
	}
}

// dockerignoreLineHides reports whether an ignore line excludes the given
// repository-relative directory, either by naming it or by naming one of its
// parents. Docker matches patterns per path component, so an unanchored
// "**/memory" hides every directory whose last component is memory.
func dockerignoreLineHides(line string, target string) bool {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "./"), "/")
	if line == "" || strings.HasPrefix(line, "!") {
		return false
	}
	components := strings.Split(target, "/")
	for index := range components {
		prefix := strings.Join(components[:index+1], "/")
		if line == prefix {
			return true
		}
		if strings.HasPrefix(line, "**/") && strings.TrimPrefix(line, "**/") == components[index] {
			return true
		}
	}
	return false
}

func composeServiceBlock(t *testing.T, compose string, serviceName string) string {
	t.Helper()
	allLines := strings.Split(compose, "\n")
	start := -1
	for index, line := range allLines {
		if name, ok := composeServiceHeader(line); ok && name == serviceName {
			start = index
			break
		}
	}
	if start == -1 {
		t.Fatalf("service %q not found", serviceName)
	}
	var block []string
	for _, line := range allLines[start+1:] {
		if _, ok := composeServiceHeader(line); ok {
			break
		}
		block = append(block, line)
	}
	return strings.Join(block, "\n")
}

func decodeComposeDocument(t *testing.T, compose string) composeDocument {
	t.Helper()
	document, err := parseComposeDocument(compose)
	if err != nil {
		t.Fatalf("decode docker-compose.yml: %v", err)
	}
	if len(document.Services) == 0 {
		t.Fatal("docker-compose.yml has no backend services")
	}
	return document
}

func parseComposeDocument(compose string) (composeDocument, error) {
	var document composeDocument
	decoder := yaml.NewDecoder(strings.NewReader(compose))
	decoder.KnownFields(true)
	if err := decoder.Decode(&document); err != nil {
		return composeDocument{}, err
	}
	return document, nil
}

func sortedServiceNames(document composeDocument) []string {
	names := make([]string, 0, len(document.Services))
	for name := range document.Services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func yamlNodePresent(node yaml.Node) bool {
	return node.Kind != 0
}

func composeInheritanceViolations(document composeDocument) []string {
	var violations []string
	if yamlNodePresent(document.Include) {
		violations = append(violations, "docker-compose.yml uses top-level include; keep every backend service in the guarded Compose file")
	}
	for _, serviceName := range sortedServiceNames(document) {
		if yamlNodePresent(document.Services[serviceName].Extends) {
			violations = append(violations, serviceName+" uses extends; define its complete policy in the guarded service block")
		}
	}
	return violations
}

func composeNetworkDefinitionViolations(document composeDocument, expected []string) []string {
	actual := make([]string, 0, len(document.Networks))
	for name := range document.Networks {
		actual = append(actual, name)
	}
	sort.Strings(actual)
	want := append([]string(nil), expected...)
	sort.Strings(want)

	var violations []string
	if !equalStrings(actual, want) {
		violations = append(violations, fmt.Sprintf("Compose networks = %v, want %v", actual, want))
	}
	for _, name := range actual {
		definition := document.Networks[name]
		if name == "net-mcp-registry" && registryNetworkDefinitionValid(definition) {
			continue
		}
		empty := !yamlNodePresent(definition) ||
			(definition.Kind == yaml.ScalarNode && definition.Tag == "!!null") ||
			(definition.Kind == yaml.MappingNode && len(definition.Content) == 0)
		if !empty {
			violations = append(violations, name+" must use an empty project-scoped definition")
		}
	}
	return violations
}

func registryNetworkDefinitionValid(definition yaml.Node) bool {
	var policy struct {
		Internal bool `yaml:"internal"`
		IPAM     struct {
			Config []struct {
				Subnet string `yaml:"subnet"`
			} `yaml:"config"`
		} `yaml:"ipam"`
	}
	if err := definition.Decode(&policy); err != nil ||
		!policy.Internal ||
		len(policy.IPAM.Config) != 1 ||
		policy.IPAM.Config[0].Subnet != "172.31.254.0/24" {
		return false
	}
	if definition.Kind != yaml.MappingNode || len(definition.Content) != 4 {
		return false
	}
	return definition.Content[0].Value == "internal" &&
		definition.Content[2].Value == "ipam"
}

func composeRuntimePolicyViolations(serviceName string, service composeService, policy composeRuntimePolicy) []string {
	var violations []string
	if service.Image != "" {
		violations = append(violations, fmt.Sprintf("%s uses unapproved image %q instead of its pinned build", serviceName, service.Image))
	}
	if !service.ReadOnly {
		violations = append(violations, serviceName+" read_only = false, want true")
	}
	if !equalStrings(service.CapDrop, []string{"ALL"}) {
		violations = append(violations, fmt.Sprintf("%s cap_drop = %v, want [ALL]", serviceName, service.CapDrop))
	}
	if len(service.CapAdd) != 0 {
		violations = append(violations, fmt.Sprintf("%s cap_add = %v, want none", serviceName, service.CapAdd))
	}
	if !equalStrings(service.SecurityOpt, []string{"no-new-privileges:true"}) {
		violations = append(violations, fmt.Sprintf("%s security_opt = %v, want [no-new-privileges:true]", serviceName, service.SecurityOpt))
	}
	if service.Privileged {
		violations = append(violations, serviceName+" enables privileged mode")
	}

	switch {
	case strings.TrimSpace(service.User) == "":
		violations = append(violations, serviceName+" is missing Compose user")
	case composeUserIsRoot(service.User):
		violations = append(violations, fmt.Sprintf("%s uses root Compose user %q", serviceName, service.User))
	case service.User != policy.user:
		violations = append(violations, fmt.Sprintf("%s Compose user = %q, want %q", serviceName, service.User, policy.user))
	}

	if !equalStrings(service.Volumes, policy.volumes) {
		violations = append(violations, fmt.Sprintf("%s volume mounts = %v, want %v", serviceName, service.Volumes, policy.volumes))
	}
	if !equalStrings(service.Tmpfs, policy.tmpfs) {
		violations = append(violations, fmt.Sprintf("%s tmpfs mounts = %v, want %v", serviceName, service.Tmpfs, policy.tmpfs))
	}
	if len(service.VolumesFrom) != 0 {
		violations = append(violations, fmt.Sprintf("%s inherits unapproved volumes from %v", serviceName, service.VolumesFrom))
	}
	if len(service.Devices) != 0 {
		violations = append(violations, fmt.Sprintf("%s exposes unapproved devices: %v", serviceName, service.Devices))
	}
	if len(service.DeviceCgroupRules) != 0 {
		violations = append(violations, fmt.Sprintf("%s adds unapproved device cgroup rules: %v", serviceName, service.DeviceCgroupRules))
	}
	if yamlNodePresent(service.GPUs) {
		violations = append(violations, serviceName+" requests unapproved GPU access")
	}
	if service.Runtime != "" {
		violations = append(violations, fmt.Sprintf("%s selects unapproved container runtime %q", serviceName, service.Runtime))
	}
	if yamlNodePresent(service.Deploy) {
		violations = append(violations, serviceName+" uses unapproved deploy resources")
	}
	if service.PID != "" {
		violations = append(violations, fmt.Sprintf("%s shares unapproved pid namespace %q", serviceName, service.PID))
	}
	if service.IPC != "" {
		violations = append(violations, fmt.Sprintf("%s shares unapproved IPC namespace %q", serviceName, service.IPC))
	}
	if service.UsernsMode != "" {
		violations = append(violations, fmt.Sprintf("%s selects unapproved user namespace mode %q", serviceName, service.UsernsMode))
	}
	if len(service.GroupAdd) != 0 {
		violations = append(violations, fmt.Sprintf("%s adds unapproved supplementary groups: %v", serviceName, service.GroupAdd))
	}

	if !equalStrings(service.Ports, policy.ports) {
		violations = append(violations, fmt.Sprintf("%s ports = %v, want %v", serviceName, service.Ports, policy.ports))
	}
	if !equalStrings(service.Expose, policy.expose) {
		violations = append(violations, fmt.Sprintf("%s expose = %v, want %v", serviceName, service.Expose, policy.expose))
	}
	if !equalStrings(service.Networks, policy.networks) {
		violations = append(violations, fmt.Sprintf("%s networks = %v, want %v", serviceName, service.Networks, policy.networks))
	}
	if service.NetworkMode != "" {
		violations = append(violations, fmt.Sprintf("%s uses unapproved network_mode %q", serviceName, service.NetworkMode))
	}
	if len(service.Links) != 0 {
		violations = append(violations, fmt.Sprintf("%s uses unapproved links: %v", serviceName, service.Links))
	}
	if len(service.ExternalLinks) != 0 {
		violations = append(violations, fmt.Sprintf("%s uses unapproved external_links: %v", serviceName, service.ExternalLinks))
	}
	if !equalStrings(service.ExtraHosts, policy.extraHosts) {
		violations = append(violations, fmt.Sprintf("%s host aliases = %v, want %v", serviceName, service.ExtraHosts, policy.extraHosts))
	}
	return violations
}

func composeUserIsRoot(user string) bool {
	user = strings.Trim(strings.TrimSpace(user), `"'`)
	name, _, _ := strings.Cut(user, ":")
	return name == "root" || name == "0"
}

func composeDockerfilePath(composePath string, build yaml.Node) (string, error) {
	_, dockerfilePath, err := composeBuildPaths(composePath, build)
	return dockerfilePath, err
}

func composeBuildPaths(composePath string, build yaml.Node) (string, string, error) {
	if !yamlNodePresent(build) {
		return "", "", fmt.Errorf("missing build configuration")
	}

	context := ""
	dockerfile := ""
	switch build.Kind {
	case yaml.ScalarNode:
		if build.Tag == "!!null" {
			return "", "", fmt.Errorf("build configuration is null")
		}
		context = build.Value
	case yaml.MappingNode:
		for index := 0; index < len(build.Content); index += 2 {
			key := build.Content[index].Value
			value := build.Content[index+1]
			switch key {
			case "context", "dockerfile":
				if value.Kind != yaml.ScalarNode || value.Tag == "!!null" {
					return "", "", fmt.Errorf("build %s must be a string", key)
				}
				if key == "context" {
					context = value.Value
				} else {
					dockerfile = value.Value
				}
			case "target":
				return "", "", fmt.Errorf("build target is not allowed")
			case "dockerfile_inline":
				return "", "", fmt.Errorf("inline Dockerfiles are not allowed")
			case "args":
				if err := validateComposeBuildArgs(*value); err != nil {
					return "", "", err
				}
			default:
				return "", "", fmt.Errorf("unapproved build key %q", key)
			}
		}
	default:
		return "", "", fmt.Errorf("build configuration must be a path or mapping")
	}
	if context == "" {
		return "", "", fmt.Errorf("build context is empty")
	}
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	if filepath.IsAbs(context) || filepath.IsAbs(dockerfile) {
		return "", "", fmt.Errorf("build context and Dockerfile must be repository-relative")
	}
	contextPath, err := filepath.Abs(filepath.Join(filepath.Dir(composePath), context))
	if err != nil {
		return "", "", err
	}
	return contextPath, filepath.Join(contextPath, dockerfile), nil
}

func validateComposeBuildArgs(args yaml.Node) error {
	if args.Kind != yaml.MappingNode {
		return fmt.Errorf("build args must use mapping syntax")
	}
	for index := 0; index < len(args.Content); index += 2 {
		name := args.Content[index].Value
		value := args.Content[index+1]
		if name != "GOFLAGS" || value.Kind != yaml.ScalarNode || value.Value != "-tags=sqlite_fts5,libsqlite3" {
			return fmt.Errorf("unapproved build argument %q", name)
		}
	}
	return nil
}

func dockerfileFinalUser(dockerfile string) string {
	user := ""
	for _, line := range strings.Split(dockerfile, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			user = ""
		case "USER":
			user = strings.Join(fields[1:], " ")
		}
	}
	return user
}

func dockerfileDeclaresVolume(dockerfile string) bool {
	for _, line := range strings.Split(dockerfile, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && !strings.HasPrefix(fields[0], "#") && strings.EqualFold(fields[0], "VOLUME") {
			return true
		}
	}
	return false
}

func dockerImageDeclaredVolumes(t *testing.T, image string) string {
	t.Helper()
	command := exec.Command("docker", "image", "inspect", "--format", "{{json .Config.Volumes}}", image)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("inspect image %s: %v\n%s", image, err, output)
	}
	return strings.TrimSpace(string(output))
}

func composeServiceHeader(line string) (string, bool) {
	line = yamlLineWithoutComment(line)
	if !strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "    ") {
		return "", false
	}
	trimmed := strings.TrimSpace(line)
	if !strings.HasSuffix(trimmed, ":") {
		return "", false
	}
	name := strings.Trim(strings.TrimSuffix(trimmed, ":"), `"'`)
	return name, name != ""
}

func yamlLineWithoutComment(line string) string {
	var singleQuoted, doubleQuoted, escaped bool
	for index, character := range line {
		switch {
		case escaped:
			escaped = false
		case character == '\\' && doubleQuoted:
			escaped = true
		case character == '\'' && !doubleQuoted:
			singleQuoted = !singleQuoted
		case character == '"' && !singleQuoted:
			doubleQuoted = !doubleQuoted
		case character == '#' && !singleQuoted && !doubleQuoted &&
			(index == 0 || line[index-1] == ' ' || line[index-1] == '\t'):
			return strings.TrimRight(line[:index], " \t")
		}
	}
	return strings.TrimRight(line, " \t")
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}
	return true
}

// requireContainsNone must flag a secret used as a real environment key, but
// must not flag the same name appearing only inside a different key's
// Compose interpolation expression (the mechanism the orchestrator uses to
// receive a derived boolean instead of the actual OpenAI/mcp-files secret).
func TestRequireContainsNoneDistinguishesEnvironmentKeysFromInterpolationValues(t *testing.T) {
	leaked := &recordingTB{}
	requireContainsNone(leaked, "svc", "  OPENAI_API_KEY: ${OPENAI_API_KEY}", "OPENAI_API_KEY:")
	if !leaked.failed {
		t.Fatal("requireContainsNone did not flag OPENAI_API_KEY used as a real environment key")
	}

	notLeaked := &recordingTB{}
	requireContainsNone(notLeaked, "svc", "  OPENAI_ENABLED: ${OPENAI_API_KEY:+true}", "OPENAI_API_KEY:")
	if notLeaked.failed {
		t.Fatal("requireContainsNone false-positived on OPENAI_API_KEY inside a different key's interpolation value")
	}
}

// recordingTB is a minimal testing.TB stand-in that records whether Fatalf
// was called instead of aborting the goroutine, so a helper's failure path
// can be asserted on without the check itself failing this test.
type recordingTB struct {
	testing.TB
	failed bool
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Fatalf(string, ...any) {
	r.failed = true
}

func requireNoEnvFile(t *testing.T, serviceName string, block string) {
	t.Helper()
	if strings.Contains(block, "env_file:") {
		t.Fatalf("%s uses env_file and receives the whole .env; use explicit environment entries", serviceName)
	}
}

func requireContainsAll(t *testing.T, serviceName string, block string, snippets ...string) {
	t.Helper()
	for _, snippet := range snippets {
		if !strings.Contains(block, snippet) {
			t.Fatalf("%s missing required policy %q", serviceName, snippet)
		}
	}
}

// requireContainsNone asserts a service's Compose block never uses a snippet.
// A snippet ending in ":" is treated as a YAML mapping key and matched only
// at the start of a line (ignoring leading whitespace): that distinguishes a
// forbidden environment key (e.g. "OPENAI_API_KEY: ${OPENAI_API_KEY}") from
// the same name appearing only inside a different key's interpolation
// expression (e.g. "OPENAI_ENABLED: ${OPENAI_API_KEY:+true}", which never
// hands the container the secret itself). Snippets not ending in ":" keep
// plain substring matching, for checks about a value rather than a key.
func requireContainsNone(t testing.TB, serviceName string, block string, snippets ...string) {
	t.Helper()
	for _, snippet := range snippets {
		if !strings.HasSuffix(snippet, ":") {
			if strings.Contains(block, snippet) {
				t.Fatalf("%s exposes unnecessary secret/config %q", serviceName, snippet)
			}
			continue
		}
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), snippet) {
				t.Fatalf("%s exposes unnecessary secret/config %q", serviceName, snippet)
			}
		}
	}
}

// The in-process reconnect loop covers stream failures; the restart policy
// covers what it cannot — a panic, an OOM kill, or a fatal config error at
// startup. Without it a service that exits stays down until someone notices,
// which is the failure this was added to end. Asserted here so it cannot be
// removed silently.
func TestComposeServicesRestartUnlessStopped(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "infra", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	compose := string(data)
	for _, serviceName := range []string{
		"turing-orchestrator",
		"turing-agent-runtime-general",
		"turing-mcp-system",
		"turing-mcp-files",
	} {
		block := composeServiceBlock(t, compose, serviceName)
		requireContainsAll(t, serviceName, block, "restart: unless-stopped")
		// "always" would fight an operator who deliberately stopped a service.
		if strings.Contains(block, "restart: always") {
			t.Fatalf("%s uses restart: always; unless-stopped is required", serviceName)
		}
	}
}
