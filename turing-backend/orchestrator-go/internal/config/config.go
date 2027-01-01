package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
)

const (
	maxConcurrentRunsLimit = 128
	maxApprovalTTLMS       = 24 * 60 * 60 * 1000
	maxContextWindowTokens = 16 * 1024 * 1024
	// TUR-010 queue bounds. The defaults are chosen for the home hub this
	// product is: a laptop whose worker is stopped, restarted, or simply not
	// running while its owner is elsewhere.
	//
	// Fifteen minutes with no compatible worker is long enough to survive a
	// restart, a model swap, or a laptop lid, and short enough that a message
	// typed into a stopped stack gets an answer the same session rather than
	// sitting silent. Twelve hours of total queue age is the backstop for the
	// case the first bound does not cover — a worker that is present but never
	// gets to this run — and is deliberately far longer, because a slow queue
	// is not a broken one.
	defaultQueueNoWorkerTimeoutMS = 15 * 60 * 1000
	defaultQueueMaxWaitMS         = 12 * 60 * 60 * 1000
	// maxQueueWaitMS keeps a configured bound inside the range time.Duration
	// arithmetic stays exact in, so a value nobody can wait for cannot be
	// turned into a negative deadline. Thirty days is well past any use this
	// product has and well inside that range.
	maxQueueWaitMS = 30 * 24 * 60 * 60 * 1000
	// TUR-011 model delta coalescing defaults and bounds. Fifty milliseconds
	// keeps live streaming responsive (~20 flushes/sec) while collapsing fast
	// provider token bursts into bounded SQLite transactions; 4 KiB bounds
	// memory per in-flight run. Zero on either setting disables coalescing.
	defaultDeltaFlushIntervalMS = 50
	maxDeltaFlushIntervalMS     = 5000
	defaultDeltaFlushMaxBytes   = 4096
	maxDeltaFlushMaxBytes       = 256 * 1024
)

type Config struct {
	ClientAPIKey string
	// RuntimeToken and ApprovalConsumerToken are separate least-privilege
	// internal identities on the same internal gRPC server: the runtime may
	// claim jobs and read session history, the approval consumer (mcp-files)
	// may only consume approvals. They must never be equal — see
	// auth.NewInternalIdentities, which app.New calls at startup — or a
	// compromised approval consumer would gain the runtime's privileges.
	RuntimeToken          string
	ApprovalConsumerToken string
	// ChannelGatewayToken is the optional least-privilege internal identity for
	// channel adapters (`channel-gateway`). When set, it must differ from every
	// other internal/client token and may invoke only the three narrow internal
	// ChannelService RPCs.
	ChannelGatewayToken  string
	ApprovalJWTSecret    string
	CursorHMACKey        [32]byte
	MCPFilesCleanupToken string
	// MCPFilesBaseURL is a non-secret internal endpoint for read-only signed
	// approval previews and session-namespace cleanup. The orchestrator never
	// receives the normal mcp-files bearer token.
	MCPFilesBaseURL     string
	EgressSigningSecret string
	// IntegrationKey seals third-party credentials before they are stored.
	// Optional: when it is empty, connecting an account is refused with a
	// reason rather than the credential being stored in the clear.
	IntegrationKey string
	PublicPort     int
	InternalPort   int
	DatabasePath   string
	// DatabaseEncryption selects at-rest encryption mode ("off" or "keystore").
	// Key material, passphrases, and wrapped blobs never live in Config or .env.
	DatabaseEncryption dbkey.EncryptionMode
	SkillsRoot         string
	// TeamRoot holds one folder per specialist profile, each with an
	// AGENT.md. It is read-only to the orchestrator; the user edits it.
	TeamRoot string
	// MemoryRoot is the folder the orchestrator opens, and the only path any
	// file operation, confinement check or refusal is ever about.
	// A root that does not exist is not fatal: memory reports itself
	// unavailable and offers no tools, which is a state the app already has to
	// render, rather than refusing to start.
	MemoryRoot string
	// MemoryDisplayRoot is the same vault named the way the person using it
	// would name it, and it is display-only.
	//
	// It exists because MemoryRoot is not always a path anybody can open. Under
	// Compose the orchestrator opens `/memory`, which exists inside one
	// container and nowhere else; telling a desktop user their memory is at
	// `/memory` is telling them a place that is not there. Compose passes the
	// host directory here instead, and a native run leaves it alone and gets
	// MemoryRoot.
	//
	// Nothing opens it, walks it, joins onto it or decides anything with it. It
	// is validated as a clean absolute path all the same — a string rendered as
	// "your memory is here" is a string somebody will eventually paste into a
	// terminal, and a relative fragment or a traversal is not that.
	MemoryDisplayRoot string
	MCPConfigRoot     string
	// LocalModel and LocalContextWindowTokens describe the local route's model,
	// read like the runtime reads them (turing-backend/tests holds the two
	// services to the same resolution).
	LocalModel               string
	LocalContextWindowTokens int
	// Opt-in local semantic embeddings (MEM-013, default disabled). Strictly
	// local to this machine (validated through egress.ParseLocalEndpoint);
	// never sends user data to any remote endpoint.
	LocalEmbeddingsEnabled   bool
	LocalEmbeddingsEngine    string
	LocalEmbeddingsURL       string
	LocalEmbeddingsModel     string
	LocalEmbeddingsTimeoutMS int
	// Tool evidence capture policy (MEM-015): allowlisted read-only non-secret
	// tools and per-excerpt byte ceiling (default 8 KiB, max 16 KiB).
	ToolEvidenceAllowlist []string
	ToolEvidenceMaxBytes  int
	// Opt-in strictly local token-aware source-linked session summaries
	// (MEM-014, default false).
	SessionSummariesEnabled bool
	// DeprecatedKeys holds one sentence for each OLLAMA_* setting read because
	// its TURING_LOCAL_* replacement was unset, for startup to log.
	DeprecatedKeys []string
	OpenAIBaseURL  string
	// FilesMCPEnabled and OpenAIEnabled are presence flags sourced from
	// MCP_FILES_ENABLED and OPENAI_ENABLED, which Compose derives from
	// whether MCP_FILES_TOKEN_GENERAL / OPENAI_API_KEY are set without ever
	// handing this process either actual secret value. The orchestrator
	// never calls mcp-files through its normal bearer or OpenAI itself:
	// FilesMCPEnabled only feeds
	// GetConfig's static "is mcp-files configured" flag, and OpenAIEnabled
	// only decides whether the legacy per-run capability fallback advertises
	// OpenAI for a runtime that has not yet reported its own capabilities —
	// GetConfig itself reports OpenAI as enabled from those live advertised
	// capabilities, not from this flag.
	FilesMCPEnabled           bool
	OpenAIEnabled             bool
	OpenAIModel               string
	OpenAIContextWindowTokens int
	// AgentCredentialNames is the set of credential names an external agent may
	// refer to — names only. The keys themselves are decoded, counted and
	// dropped: the orchestrator never calls a third-party API, so holding the
	// secret would buy nothing and risk it reaching a log or a response.
	AgentCredentialNames     []string
	JobTimeoutMS             int
	JobReaperIntervalMS      int
	AutomationTickMS         int
	JobMaxAttempts           int
	MaxConcurrentRunsGeneral int
	// AttendedReserveSlots reserves this many slots exclusively for attended
	// work (owner chat turns, specialist delegations, and continuations) when
	// MaxConcurrentRunsGeneral > 1, capping concurrent unattended runs at
	// MaxConcurrentRunsGeneral - AttendedReserveSlots. Defaults to 1 when
	// MaxConcurrentRunsGeneral >= 2 and 0 when MaxConcurrentRunsGeneral == 1.
	AttendedReserveSlots int
	MaxToolCallsPerRun   int
	ApprovalTTLMS        int
	// QueueMaxWaitMS bounds the TOTAL time an accepted run may spend queued,
	// accumulated across every queued interval so a requeue cannot restart it.
	// It is the outer bound and applies whatever the run is waiting for,
	// including a compatible worker that is simply busy or working through
	// earlier turns. Zero disables the bound.
	//
	// It is not a model timeout, an approval timeout, a heartbeat lease, or a
	// retry budget: none of those measure waiting, and all four keep their own
	// separate settings.
	QueueMaxWaitMS int
	// QueueNoWorkerTimeoutMS bounds how long an accepted run may sit queued
	// while NO live worker satisfies its frozen route — absent, heartbeat
	// expired, or advertising capabilities the route needs and does not have.
	// The clock starts when the orchestrator first observes that condition, not
	// at enqueue, and is cleared when a compatible worker returns. Zero
	// disables the bound, leaving only QueueMaxWaitMS.
	QueueNoWorkerTimeoutMS int
	// QueueTimeoutPolicy is what happens when either bound is reached: "fail"
	// (the default) or "cancel". Both are terminal; pausing is not offered.
	QueueTimeoutPolicy string
	// DeltaFlushIntervalMS and DeltaFlushMaxBytes control TUR-011's time- and
	// byte-bounded coalescing of streamed message.delta events before SQLite
	// persistence. Setting either to 0 disables coalescing so every fragment
	// flushes immediately.
	DeltaFlushIntervalMS int
	DeltaFlushMaxBytes   int
	// AgentTeamEnabled lets Turing delegate to specialist profiles. Off, no
	// run is given a roster, so delegation never reaches a model; profile
	// management stays usable either way.
	AgentTeamEnabled bool
	// ProactiveAutoEnabled allows PRO-001 GitHub watches to switch from
	// observe mode to automatic unattended read-only firing (default false).
	ProactiveAutoEnabled bool
	// MaxDelegationsPerRun is how many tasks one Turing run may delegate.
	MaxDelegationsPerRun int
	// DelegationResultMaxBytes is how much of one specialist's result its join
	// carries back to Turing; the rest is cut, visibly.
	DelegationResultMaxBytes int
	// Optional TLS / mTLS transport settings for the public gRPC server
	// (SEC-001). Empty preserves plain loopback gRPC.
	PublicTLSCertFile     string
	PublicTLSKeyFile      string
	PublicTLSClientCAFile string
	// WebEnabled turns on the orchestrator-owned web.fetch and web.search tools.
	WebEnabled bool
	// WebSearchProvider selects the configured HTTPS search provider ("brave",
	// "tavily", "generic", or "" when unconfigured).
	WebSearchProvider string
	// WebSearchEndpoint is an optional canonical HTTPS endpoint override
	// (required when WebSearchProvider is "generic").
	WebSearchEndpoint string
	// WebSearchAPIKey is the orchestrator-only credential for the configured
	// search provider. Never forwarded to the runtime or clients.
	WebSearchAPIKey string
	// WebAllowedDomains and WebDeniedDomains bound which public HTTPS hosts
	// web.fetch may reach. Denied always takes precedence over Allowed.
	WebAllowedDomains []string
	WebDeniedDomains  []string
	// WebMaxResponseBytes caps the raw HTTP response body size read per web call.
	WebMaxResponseBytes int
	// WebTimeoutMS caps each outbound HTTP request made by web tools.
	WebTimeoutMS int
	// XToolsEnabled opts in to sandboxed out-of-process custom executable tools
	// (XTOOL-001/XTOOL-002). Off by default.
	XToolsEnabled bool
	// AgentHarnessEnabled opts in to external agent harness providers (Claude,
	// Codex, Copilot, Antigravity, custom ACP) backed by worker-advertised
	// host profiles. Off by default.
	AgentHarnessEnabled bool
	// XToolsTimeoutMS bounds wall-clock execution time for any custom tool.
	XToolsTimeoutMS int
	// XToolsMaxOutputBytes bounds combined stdout+stderr captured from any custom tool.
	XToolsMaxOutputBytes int
	// XToolsWorkspaceRoot optionally overrides the base directory for ephemeral
	// 0700 per-invocation workspaces. Empty uses a subdirectory beside DatabasePath.
	XToolsWorkspaceRoot string
	// XToolsSandboxMode selects "subprocess" (default portable fallback) or
	// "container" (ephemeral unprivileged network-isolated container sandbox).
	XToolsSandboxMode xtools.SandboxMode
	// XToolsContainer holds validated container-sandbox settings when
	// XToolsSandboxMode == "container".
	XToolsContainer xtools.ContainerConfig
	// MCPClientEra selects whether MCP clients speak legacy 2025-11-25 only
	// ("legacy", default) or probe modern 2026-07-28 via server/discover first
	// with legacy fallback ("dual").
	MCPClientEra mcpwire.ClientEra
	// MCPTasksEnabled opts in to inline io.modelcontextprotocol/tasks support
	// on registered third-party MCP servers (default false; requires dual era).
	MCPTasksEnabled bool
	// MCPDeferredResultsEnabled opts in to MCPP-005 durable deferred remote MCP
	// tasks that release worker slots and join via local-model continuations
	// (default false; requires TURING_MCP_TASKS_ENABLED=true).
	MCPDeferredResultsEnabled bool
	// MCPDeferredTimeoutMS bounds the default operation deadline for deferred
	// remote MCP tasks (default 30m, absolute max 24h; independently capped by
	// task TTL).
	MCPDeferredTimeoutMS int
	// MCPElicitationEnabled opts in to MCPP-007 MCP 2026-07-28 user-answered
	// form elicitation for safe (non-mutating) tools (default false; requires
	// TURING_MCP_CLIENT_ERA=dual and TURING_INTEGRATION_KEY).
	MCPElicitationEnabled bool
	// MCPURLElicitationEnabled opts in to MCP 2026-07-28 URL-mode elicitation
	// for safe (non-mutating) attended chat tools (default false; requires
	// TURING_MCP_ELICITATION_ENABLED=true, TURING_MCP_CLIENT_ERA=dual, and
	// TURING_INTEGRATION_KEY).
	MCPURLElicitationEnabled bool
	// MCPServerEnabled turns on the opt-in loopback-only inbound Turing MCP
	// server (MCPX-001/MCPX-002) and OpenAI MCP Events publisher. Off by default.
	MCPServerEnabled bool
	// MCPServerPort is the TCP port on 127.0.0.1 for the inbound MCP server.
	MCPServerPort int
	// MCPServerAllowedOrigins is the explicit allowlist of HTTP Origin headers
	// accepted by the inbound MCP server. Empty refuses every Origin header.
	MCPServerAllowedOrigins []string
	// MCPServerPublicURL is the canonical HTTPS external base URL of the
	// operator's private tunnel or TLS reverse proxy (required for OAuth 2.1).
	MCPServerPublicURL string
	// MCPOAuthEnabled enables OAuth 2.1 + PKCE authorization server endpoints on
	// the loopback inbound MCP handler (requires MCPServerEnabled + HTTPS public URL).
	MCPOAuthEnabled bool
	// MCPOAuthDCREnabled enables gated RFC 7591 Dynamic Client Registration
	// restricted strictly to MCPOAuthAllowedRedirectURIs.
	MCPOAuthDCREnabled bool
	// MCPOAuthAllowedRedirectURIs is the explicit allowlist of exact HTTPS
	// redirect URIs accepted for DCR and OAuth clients (no wildcards).
	MCPOAuthAllowedRedirectURIs []string
	// InboundA2AEnabled turns on the opt-in loopback-only inbound A2A v1.0
	// server (A2A-002). Disabled by default; zero anonymous capability.
	InboundA2AEnabled bool
	// InboundA2APort is the TCP port on 127.0.0.1 for the inbound A2A server.
	InboundA2APort int
	// InboundA2APublicURL is the optional canonical HTTPS base URL advertised
	// in the inbound A2A Agent Card when exposed behind a TLS tunnel/proxy.
	InboundA2APublicURL string
	// InboundA2AAllowedOrigins is the explicit allowlist of HTTP Origin headers
	// accepted by the inbound A2A server. Empty refuses every Origin header.
	InboundA2AAllowedOrigins []string
	// SlackSocketModeEnabled starts the opt-in outbound-only Slack Socket Mode
	// DM adapter inside the orchestrator (CHN-SL-001; default false; no inbound
	// HTTP listener). Requires TURING_INTEGRATION_KEY to unseal binding tokens.
	SlackSocketModeEnabled bool
	// TelegramPollingEnabled starts the opt-in outbound-only Telegram Bot API
	// long-polling DM adapter inside the orchestrator (CHN-TG-001; default
	// false; no inbound webhook listener). Requires TURING_INTEGRATION_KEY to
	// unseal binding tokens.
	TelegramPollingEnabled bool
	// WhatsAppEnabled starts the opt-in WhatsApp Cloud DM adapter inside the
	// orchestrator (CHN-WA-001; default false; zero public webhook port —
	// inbound webhooks arrive strictly via the paired blind relay). Requires
	// TURING_INTEGRATION_KEY to unseal binding tokens.
	WhatsAppEnabled bool
	// TeamsEnabled starts the opt-in Microsoft Teams Bot Framework DM adapter
	// inside the orchestrator (CHN-TEAMS-001; default false; zero public
	// webhook port — inbound activities arrive strictly via the paired blind
	// relay). Requires TURING_INTEGRATION_KEY to unseal binding tokens.
	TeamsEnabled bool
	// LocalVisionEnabled and OpenAIVisionEnabled declare vision support for
	// legacy/fallback model capability descriptors (MOD-002; default false).
	LocalVisionEnabled  bool
	OpenAIVisionEnabled bool
	// Local-first voice STT/TTS configuration (MOD-003). Both URLs default to
	// empty (unconfigured/disabled) and must target this machine via
	// egress.ParseLocalEndpoint when set.
	VoiceSTTURL          string
	VoiceSTTModel        string
	VoiceTTSURL          string
	VoiceTTSModel        string
	VoiceTTSVoice        string
	VoiceTimeoutMS       int
	VoiceAudioTTLSeconds int
	// VoiceAudioTTLSet distinguishes an explicit 0 (never retain voice audio)
	// from an unset zero value.
	VoiceAudioTTLSet bool
	// Opt-in outbound-only blind-relay hub bridge (MOB-002 / MCPX-002; default
	// false). Polls an external opaque-envelope blind relay over HTTPS with
	// NoRedirectClient, decrypts E2E AEAD envelopes locally, and forwards
	// strictly allowlisted inner MCP, A2A, and paired-device unary gRPC
	// requests through Turing's normal auth/sensitivity/approval membrane.
	BlindRelayEnabled               bool
	BlindRelayURL                   string
	BlindRelayHubKeyFile            string
	BlindRelayPeersFile             string
	BlindRelayPollIntervalMS        int
	BlindRelayRequestTimeoutMS      int
	BlindRelayEnvelopeTTLMS         int
	BlindRelayMaxPayloadBytes       int
	BlindRelayAllowInsecureLoopback bool // test-only; never populated from env
}

func Load() (Config, error) {
	env := map[string]string{}
	for _, item := range os.Environ() {
		for i := 0; i < len(item); i++ {
			if item[i] == '=' {
				env[item[:i]] = item[i+1:]
				break
			}
		}
	}
	return LoadFromMap(env)
}

func LoadFromMap(env map[string]string) (Config, error) {
	required := func(name string) (string, error) {
		if env[name] == "" {
			return "", fmt.Errorf("missing required env var %s", name)
		}
		return env[name], nil
	}
	intValue := func(name string, fallback int) (int, error) {
		raw := env[name]
		if raw == "" {
			return fallback, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("invalid integer env var %s", name)
		}
		return n, nil
	}
	positiveIntValue := func(name string, fallback int) (int, error) {
		n, err := intValue(name, fallback)
		if err != nil {
			return 0, err
		}
		if n <= 0 {
			return 0, fmt.Errorf("%s must be greater than 0", name)
		}
		return n, nil
	}
	durationMillisecondsValue := func(name string, fallback int) (int, error) {
		n, err := positiveIntValue(name, fallback)
		if err != nil {
			return 0, err
		}
		maxMilliseconds := int64(math.MaxInt64 / int64(time.Millisecond))
		if int64(n) > maxMilliseconds {
			return 0, fmt.Errorf("%s exceeds maximum duration of %d milliseconds", name, maxMilliseconds)
		}
		return n, nil
	}
	stringValue := func(name, fallback string) string {
		if env[name] != "" {
			return env[name]
		}
		return fallback
	}
	// boolValue parses an explicit "true"/"false" rather than treating any
	// non-empty string as truthy: a typo in MCP_FILES_ENABLED should fail
	// startup, not silently disable (or enable) the capability it gates.
	boolValue := func(name string, fallback bool) (bool, error) {
		raw := env[name]
		if raw == "" {
			return fallback, nil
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

	clientKey, err := required("TURING_CLIENT_API_KEY")
	if err != nil {
		return Config{}, err
	}
	runtimeToken, err := required("TURING_RUNTIME_TOKEN")
	if err != nil {
		return Config{}, err
	}
	approvalConsumerToken, err := required("TURING_APPROVAL_CONSUMER_TOKEN")
	if err != nil {
		return Config{}, err
	}
	if runtimeToken == approvalConsumerToken {
		return Config{}, errors.New("TURING_RUNTIME_TOKEN and TURING_APPROVAL_CONSUMER_TOKEN must differ")
	}
	channelGatewayToken := env["TURING_CHANNEL_GATEWAY_TOKEN"]
	if channelGatewayToken != "" &&
		(channelGatewayToken == runtimeToken ||
			channelGatewayToken == approvalConsumerToken ||
			channelGatewayToken == clientKey) {
		return Config{}, errors.New("TURING_CHANNEL_GATEWAY_TOKEN must differ from other service and client tokens")
	}
	mcpFilesCleanupToken := env["TURING_MCP_FILES_CLEANUP_TOKEN"]
	if mcpFilesCleanupToken != "" &&
		(mcpFilesCleanupToken == runtimeToken ||
			mcpFilesCleanupToken == approvalConsumerToken ||
			(channelGatewayToken != "" && mcpFilesCleanupToken == channelGatewayToken)) {
		return Config{}, errors.New("TURING_MCP_FILES_CLEANUP_TOKEN must differ from internal service tokens")
	}
	// FilesMCPEnabled has no default: this install must say explicitly
	// whether mcp-files is provisioned, mirroring the previous requirement
	// that MCP_FILES_TOKEN_GENERAL be set. Only mcp-files and the agent
	// runtime hold the actual bearer token; the orchestrator only needs to
	// know whether it is configured, to answer GetConfig honestly.
	if _, err := required("MCP_FILES_ENABLED"); err != nil {
		return Config{}, err
	}
	filesMCPEnabled, err := boolValue("MCP_FILES_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	// OpenAIEnabled mirrors OPENAI_API_KEY's prior optionality: unset means
	// disabled, matching the earlier `OpenAIAPIKey != ""` check the legacy
	// capability fallback used. The actual key lives only in the agent
	// runtime, which is the only process that ever calls OpenAI.
	openAIEnabled, err := boolValue("OPENAI_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	agentTeamEnabled, err := boolValue("TURING_AGENT_TEAM_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	proactiveAutoEnabled, err := boolValue("TURING_PROACTIVE_AUTO_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	webEnabled, err := boolValue("TURING_WEB_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	webSearchProvider, webSearchEndpointObj, webSearchAPIKey, err := egress.ValidateWebSearchConfig(
		env["TURING_WEB_SEARCH_PROVIDER"],
		env["TURING_WEB_SEARCH_ENDPOINT"],
		env["TURING_WEB_SEARCH_API_KEY"],
	)
	if err != nil {
		return Config{}, err
	}
	webSearchEndpoint := webSearchEndpointObj.Canonical
	webAllowedDomains, err := egress.ParseDomainRules(env["TURING_WEB_ALLOWED_DOMAINS"])
	if err != nil {
		return Config{}, fmt.Errorf("TURING_WEB_ALLOWED_DOMAINS: %w", err)
	}
	webDeniedDomains, err := egress.ParseDomainRules(env["TURING_WEB_DENIED_DOMAINS"])
	if err != nil {
		return Config{}, fmt.Errorf("TURING_WEB_DENIED_DOMAINS: %w", err)
	}
	if err := egress.ValidateWebFetchDestinationSize(webAllowedDomains, webDeniedDomains); err != nil {
		return Config{}, err
	}
	webMaxResponseBytes, err := positiveIntValue("TURING_WEB_MAX_RESPONSE_BYTES", defaultWebMaxResponseBytes)
	if err != nil {
		return Config{}, err
	}
	if webMaxResponseBytes > maxWebResponseBytes {
		return Config{}, fmt.Errorf("TURING_WEB_MAX_RESPONSE_BYTES must be between 1 and %d", maxWebResponseBytes)
	}
	webTimeoutMS, err := positiveIntValue("TURING_WEB_TIMEOUT_MS", defaultWebTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	toolEvidenceAllowlist, err := egress.ParseToolEvidenceAllowlist(env["TURING_TOOL_EVIDENCE_ALLOWLIST"])
	if err != nil {
		return Config{}, fmt.Errorf("TURING_TOOL_EVIDENCE_ALLOWLIST: %w", err)
	}
	toolEvidenceMaxBytes, err := positiveIntValue("TURING_TOOL_EVIDENCE_MAX_BYTES", egress.DefaultToolEvidenceMaxBytes)
	if err != nil {
		return Config{}, err
	}
	if toolEvidenceMaxBytes > egress.MaxToolEvidenceBytes {
		return Config{}, fmt.Errorf("TURING_TOOL_EVIDENCE_MAX_BYTES must be between 1 and %d", egress.MaxToolEvidenceBytes)
	}
	sessionSummariesEnabled, err := boolValue("TURING_SESSION_SUMMARIES_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	if webTimeoutMS > maxWebTimeoutMS {
		return Config{}, fmt.Errorf("TURING_WEB_TIMEOUT_MS must be between 1 and %d", maxWebTimeoutMS)
	}
	mcpClientEra, err := mcpwire.ParseClientEra(env["TURING_MCP_CLIENT_ERA"])
	if err != nil {
		return Config{}, err
	}
	mcpTasksEnabled, err := boolValue("TURING_MCP_TASKS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	if mcpTasksEnabled && mcpClientEra != mcpwire.ClientEraDual {
		return Config{}, errors.New("TURING_MCP_TASKS_ENABLED requires TURING_MCP_CLIENT_ERA=dual")
	}
	mcpDeferredResultsEnabled, err := boolValue("TURING_MCP_DEFERRED_RESULTS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	if mcpDeferredResultsEnabled && !mcpTasksEnabled {
		return Config{}, errors.New("TURING_MCP_DEFERRED_RESULTS_ENABLED requires TURING_MCP_TASKS_ENABLED=true")
	}
	mcpDeferredTimeoutMS, err := positiveIntValue("TURING_MCP_DEFERRED_TIMEOUT_MS", defaultMCPDeferredTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	if mcpDeferredTimeoutMS > maxMCPDeferredTimeoutMS {
		return Config{}, fmt.Errorf("TURING_MCP_DEFERRED_TIMEOUT_MS must be between 1 and %d", maxMCPDeferredTimeoutMS)
	}
	mcpElicitationEnabled, err := boolValue("TURING_MCP_ELICITATION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	if mcpElicitationEnabled && mcpClientEra != mcpwire.ClientEraDual {
		return Config{}, errors.New("TURING_MCP_ELICITATION_ENABLED requires TURING_MCP_CLIENT_ERA=dual")
	}
	mcpURLElicitationEnabled, err := boolValue("TURING_MCP_URL_ELICITATION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	if mcpURLElicitationEnabled && !mcpElicitationEnabled {
		return Config{}, errors.New("TURING_MCP_URL_ELICITATION_ENABLED requires TURING_MCP_ELICITATION_ENABLED=true")
	}
	mcpServerEnabled, err := boolValue("TURING_MCP_SERVER_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	slackSocketModeEnabled, err := boolValue("TURING_SLACK_SOCKET_MODE_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	telegramPollingEnabled, err := boolValue("TURING_TELEGRAM_POLLING_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	whatsAppEnabled, err := boolValue("TURING_WHATSAPP_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	teamsEnabled, err := boolValue("TURING_TEAMS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	blindRelayEnabled, err := boolValue("TURING_BLIND_RELAY_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	blindRelayURL, err := parseBlindRelayURL(env["TURING_BLIND_RELAY_URL"], false)
	if err != nil {
		return Config{}, err
	}
	blindRelayHubKeyFile := env["TURING_BLIND_RELAY_HUB_KEY_FILE"]
	blindRelayPeersFile := env["TURING_BLIND_RELAY_PEERS_FILE"]
	blindRelayPollIntervalMS, err := positiveIntValue("TURING_BLIND_RELAY_POLL_INTERVAL_MS", defaultBlindRelayPollIntervalMS)
	if err != nil {
		return Config{}, err
	}
	if blindRelayPollIntervalMS < minBlindRelayPollIntervalMS || blindRelayPollIntervalMS > maxBlindRelayPollIntervalMS {
		return Config{}, fmt.Errorf("TURING_BLIND_RELAY_POLL_INTERVAL_MS must be between %d and %d", minBlindRelayPollIntervalMS, maxBlindRelayPollIntervalMS)
	}
	blindRelayRequestTimeoutMS, err := positiveIntValue("TURING_BLIND_RELAY_REQUEST_TIMEOUT_MS", defaultBlindRelayRequestTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	if blindRelayRequestTimeoutMS < minBlindRelayRequestTimeoutMS || blindRelayRequestTimeoutMS > maxBlindRelayRequestTimeoutMS {
		return Config{}, fmt.Errorf("TURING_BLIND_RELAY_REQUEST_TIMEOUT_MS must be between %d and %d", minBlindRelayRequestTimeoutMS, maxBlindRelayRequestTimeoutMS)
	}
	blindRelayEnvelopeTTLMS, err := positiveIntValue("TURING_BLIND_RELAY_ENVELOPE_TTL_MS", defaultBlindRelayEnvelopeTTLMS)
	if err != nil {
		return Config{}, err
	}
	if blindRelayEnvelopeTTLMS < minBlindRelayEnvelopeTTLMS || blindRelayEnvelopeTTLMS > maxBlindRelayEnvelopeTTLMS {
		return Config{}, fmt.Errorf("TURING_BLIND_RELAY_ENVELOPE_TTL_MS must be between %d and %d", minBlindRelayEnvelopeTTLMS, maxBlindRelayEnvelopeTTLMS)
	}
	blindRelayMaxPayloadBytes, err := positiveIntValue("TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES", defaultBlindRelayMaxPayloadBytes)
	if err != nil {
		return Config{}, err
	}
	if blindRelayMaxPayloadBytes < minBlindRelayMaxPayloadBytes || blindRelayMaxPayloadBytes > maxBlindRelayMaxPayloadBytes {
		return Config{}, fmt.Errorf("TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES must be between %d and %d", minBlindRelayMaxPayloadBytes, maxBlindRelayMaxPayloadBytes)
	}
	if _, err := validateAndLoadBlindRelay(blindRelayEnabled, blindRelayURL, blindRelayHubKeyFile, blindRelayPeersFile, false); err != nil {
		return Config{}, err
	}
	approvalSecret, err := required("TURING_APPROVAL_JWT_SECRET")
	if err != nil {
		return Config{}, err
	}
	egressSigningSecret, err := required("TURING_EGRESS_SIGNING_SECRET")
	if err != nil {
		return Config{}, err
	}
	cursorSecret, err := required("TURING_CURSOR_HMAC_SECRET")
	if err != nil {
		return Config{}, err
	}
	cursorHMACKey, err := parseCursorHMACKey(cursorSecret)
	if err != nil {
		return Config{}, err
	}
	// Validated at startup rather than at the first connect attempt: a key
	// that is present but malformed is a misconfiguration, and finding out
	// about it while pasting a token is finding out too late.
	integrationKey := env["TURING_INTEGRATION_KEY"]
	if slackSocketModeEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_SLACK_SOCKET_MODE_ENABLED requires TURING_INTEGRATION_KEY")
	}
	if telegramPollingEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_TELEGRAM_POLLING_ENABLED requires TURING_INTEGRATION_KEY")
	}
	if whatsAppEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_WHATSAPP_ENABLED requires TURING_INTEGRATION_KEY")
	}
	if teamsEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_TEAMS_ENABLED requires TURING_INTEGRATION_KEY")
	}
	if integrationKey != "" {
		if _, err := secretbox.ParseKey(integrationKey); err != nil {
			return Config{}, fmt.Errorf("invalid TURING_INTEGRATION_KEY: %w", err)
		}
	}
	if mcpTasksEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_MCP_TASKS_ENABLED requires TURING_INTEGRATION_KEY so remote task handles are stored sealed")
	}
	if mcpElicitationEnabled && integrationKey == "" {
		return Config{}, errors.New("TURING_MCP_ELICITATION_ENABLED requires TURING_INTEGRATION_KEY so MRTR requestState is stored sealed")
	}
	publicPort, err := intValue("ORCHESTRATOR_PUBLIC_PORT", 3000)
	if err != nil {
		return Config{}, err
	}
	internalPort, err := intValue("ORCHESTRATOR_INTERNAL_PORT", 3001)
	if err != nil {
		return Config{}, err
	}
	mcpServerPort, err := positiveIntValue("TURING_MCP_SERVER_PORT", 3002)
	if err != nil {
		return Config{}, err
	}
	if mcpServerPort > 65535 {
		return Config{}, fmt.Errorf("TURING_MCP_SERVER_PORT must be between 1 and 65535")
	}
	if mcpServerEnabled && (mcpServerPort == publicPort || mcpServerPort == internalPort) {
		return Config{}, errors.New("TURING_MCP_SERVER_PORT must differ from ORCHESTRATOR_PUBLIC_PORT and ORCHESTRATOR_INTERNAL_PORT")
	}
	mcpServerAllowedOrigins, err := parseAllowedOrigins("TURING_MCP_SERVER_ALLOWED_ORIGINS", env["TURING_MCP_SERVER_ALLOWED_ORIGINS"])
	if err != nil {
		return Config{}, err
	}
	mcpServerPublicURL, err := parseOptionalHTTPSPublicURL("TURING_MCP_SERVER_PUBLIC_URL", env["TURING_MCP_SERVER_PUBLIC_URL"], true)
	if err != nil {
		return Config{}, err
	}
	mcpOAuthEnabled, err := boolValue("TURING_MCP_OAUTH_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	mcpOAuthDCREnabled, err := boolValue("TURING_MCP_OAUTH_DCR_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	mcpOAuthAllowedRedirectURIs, err := parseAllowedRedirectURIs(env["TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS"])
	if err != nil {
		return Config{}, err
	}
	if mcpOAuthEnabled && !mcpServerEnabled {
		return Config{}, errors.New("TURING_MCP_OAUTH_ENABLED requires TURING_MCP_SERVER_ENABLED=true")
	}
	if mcpOAuthEnabled && mcpServerPublicURL == "" {
		return Config{}, errors.New("TURING_MCP_OAUTH_ENABLED requires TURING_MCP_SERVER_PUBLIC_URL to be a canonical HTTPS URL")
	}
	if mcpOAuthDCREnabled && !mcpOAuthEnabled {
		return Config{}, errors.New("TURING_MCP_OAUTH_DCR_ENABLED requires TURING_MCP_OAUTH_ENABLED=true")
	}
	if mcpOAuthDCREnabled && len(mcpOAuthAllowedRedirectURIs) == 0 {
		return Config{}, errors.New("TURING_MCP_OAUTH_DCR_ENABLED requires a non-empty TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS allowlist")
	}
	inboundA2AEnabled, err := boolValue("TURING_INBOUND_A2A_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	inboundA2APort, err := positiveIntValue("TURING_INBOUND_A2A_PORT", 3003)
	if err != nil {
		return Config{}, err
	}
	if inboundA2APort > 65535 {
		return Config{}, fmt.Errorf("TURING_INBOUND_A2A_PORT must be between 1 and 65535")
	}
	if inboundA2AEnabled && (inboundA2APort == publicPort || inboundA2APort == internalPort || (mcpServerEnabled && inboundA2APort == mcpServerPort)) {
		return Config{}, errors.New("TURING_INBOUND_A2A_PORT must differ from ORCHESTRATOR_PUBLIC_PORT, ORCHESTRATOR_INTERNAL_PORT, and TURING_MCP_SERVER_PORT")
	}
	inboundA2APublicURL, err := parseOptionalHTTPSPublicURL("TURING_INBOUND_A2A_PUBLIC_URL", env["TURING_INBOUND_A2A_PUBLIC_URL"], false)
	if err != nil {
		return Config{}, err
	}
	inboundA2AAllowedOrigins, err := parseAllowedOrigins("TURING_INBOUND_A2A_ALLOWED_ORIGINS", env["TURING_INBOUND_A2A_ALLOWED_ORIGINS"])
	if err != nil {
		return Config{}, err
	}
	jobTimeout, err := durationMillisecondsValue("TURING_JOB_TIMEOUT_MS", 300000)
	if err != nil {
		return Config{}, err
	}
	reaperInterval, err := intValue("TURING_JOB_REAPER_INTERVAL_MS", 60000)
	if err != nil {
		return Config{}, err
	}
	// 0 turns the scheduler off entirely, which is the same shape as the job
	// reaper's interval and the only honest way to say "do not run unattended
	// work on this machine".
	automationTick, err := intValue("TURING_AUTOMATION_TICK_MS", 30000)
	if err != nil {
		return Config{}, err
	}
	maxAttempts, err := intValue("TURING_JOB_MAX_ATTEMPTS", 3)
	if err != nil {
		return Config{}, err
	}
	// Retry notices persist the attempt count in a public payload, and
	// runoutcome.MaxNoticeAttempts is the hard ceiling that construction
	// enforces inside repository transactions. Rejecting an out-of-range
	// value here — instead of letting it fail deep inside a requeue,
	// exhaustion, or recovery transaction — keeps a bad config from
	// wedging every retry transition behind a permanent rollback.
	if maxAttempts < 1 || maxAttempts > runoutcome.MaxNoticeAttempts {
		return Config{}, fmt.Errorf("TURING_JOB_MAX_ATTEMPTS must be between 1 and %d", runoutcome.MaxNoticeAttempts)
	}
	maxRuns, err := intValue("TURING_MAX_CONCURRENT_RUNS_GENERAL", 1)
	if err != nil {
		return Config{}, err
	}
	if maxRuns < 1 || maxRuns > maxConcurrentRunsLimit {
		return Config{}, fmt.Errorf("TURING_MAX_CONCURRENT_RUNS_GENERAL must be between 1 and %d", maxConcurrentRunsLimit)
	}
	attendedReserveSlots, err := intValue("TURING_ATTENDED_RESERVE_SLOTS", min(maxRuns-1, 1))
	if err != nil {
		return Config{}, err
	}
	if attendedReserveSlots >= maxRuns {
		if maxRuns == 1 {
			return Config{}, errors.New("TURING_ATTENDED_RESERVE_SLOTS must be 0 when TURING_MAX_CONCURRENT_RUNS_GENERAL is 1")
		}
		return Config{}, fmt.Errorf("TURING_ATTENDED_RESERVE_SLOTS must be between 0 and %d (less than TURING_MAX_CONCURRENT_RUNS_GENERAL)", maxRuns-1)
	}
	// Each TURING_LOCAL_* key wins over the engine-specific and legacy OLLAMA_*
	// names it replaces; a legacy OLLAMA_* name is read only when newer names
	// are empty. Kept in lockstep with agent-runtime-go/internal/config
	// (guarded by TestBothServicesResolveTheSameLocalModel).
	var deprecated []string
	localKey := func(newKey, oldKey string) string {
		if env[newKey] == "" && env[oldKey] != "" {
			deprecated = append(deprecated, oldKey+" is deprecated; set "+newKey+" instead")
			return oldKey
		}
		return newKey
	}
	localEngine := stringValue("TURING_LOCAL_ENGINE", "ollama")
	if localEngine != "ollama" && localEngine != "ds4" && localEngine != "openai" {
		return Config{}, fmt.Errorf("TURING_LOCAL_ENGINE must be \"ollama\", \"ds4\", or \"openai\"")
	}
	var localModel, windowKey string
	switch localEngine {
	case "ds4":
		modelKey := "TURING_LOCAL_MODEL"
		if env[modelKey] == "" && env["TURING_DS4_MODEL"] != "" {
			modelKey = "TURING_DS4_MODEL"
		}
		localModel = stringValue(modelKey, "deepseek-chat")
		windowKey = "TURING_LOCAL_CONTEXT_WINDOW_TOKENS"
		if env[windowKey] == "" && env["TURING_DS4_CONTEXT_WINDOW_TOKENS"] != "" {
			windowKey = "TURING_DS4_CONTEXT_WINDOW_TOKENS"
		}
	case "ollama":
		modelKey := "TURING_LOCAL_MODEL"
		if env[modelKey] == "" && env["TURING_OLLAMA_MODEL"] != "" {
			modelKey = "TURING_OLLAMA_MODEL"
		} else {
			modelKey = localKey(modelKey, "OLLAMA_MODEL")
		}
		localModel = stringValue(modelKey, "qwen2.5:7b")
		windowKey = "TURING_LOCAL_CONTEXT_WINDOW_TOKENS"
		if env[windowKey] == "" && env["TURING_OLLAMA_CONTEXT_WINDOW_TOKENS"] != "" {
			windowKey = "TURING_OLLAMA_CONTEXT_WINDOW_TOKENS"
		} else {
			windowKey = localKey(windowKey, "OLLAMA_CONTEXT_WINDOW_TOKENS")
		}
	default:
		localModel = stringValue(localKey("TURING_LOCAL_MODEL", "OLLAMA_MODEL"), "qwen2.5:7b")
		windowKey = localKey("TURING_LOCAL_CONTEXT_WINDOW_TOKENS", "OLLAMA_CONTEXT_WINDOW_TOKENS")
	}
	localContextWindowTokens, err := positiveIntValue(windowKey, 32768)
	if err != nil {
		return Config{}, err
	}
	if localContextWindowTokens > maxContextWindowTokens {
		return Config{}, fmt.Errorf("%s must be between 1 and %d", windowKey, maxContextWindowTokens)
	}
	localEmbeddingsEnabled, err := boolValue("TURING_LOCAL_EMBEDDINGS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	localEmbeddingsEngine := strings.ToLower(strings.TrimSpace(stringValue("TURING_LOCAL_EMBEDDINGS_ENGINE", "ollama")))
	if localEmbeddingsEngine != "ollama" && localEmbeddingsEngine != "openai" {
		return Config{}, fmt.Errorf("TURING_LOCAL_EMBEDDINGS_ENGINE must be \"ollama\" or \"openai\"")
	}
	localEmbeddingsURL := strings.TrimSpace(env["TURING_LOCAL_EMBEDDINGS_URL"])
	if localEmbeddingsURL == "" && localEmbeddingsEngine == "ollama" {
		localEmbeddingsURL = "http://host.docker.internal:11434"
	}
	if localEmbeddingsURL != "" {
		endpoint, parseErr := egress.ParseLocalEndpoint(localEmbeddingsURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("TURING_LOCAL_EMBEDDINGS_URL: %w", parseErr)
		}
		localEmbeddingsURL = endpoint.Canonical
	} else if localEmbeddingsEnabled {
		return Config{}, errors.New("TURING_LOCAL_EMBEDDINGS_URL is required when TURING_LOCAL_EMBEDDINGS_ENABLED=true with openai engine")
	}
	localEmbeddingsModel := strings.TrimSpace(env["TURING_LOCAL_EMBEDDINGS_MODEL"])
	if localEmbeddingsModel == "" && localEmbeddingsEngine == "ollama" {
		localEmbeddingsModel = "nomic-embed-text"
	}
	if len(localEmbeddingsModel) > 256 || (localEmbeddingsEnabled && localEmbeddingsModel == "") {
		return Config{}, errors.New("TURING_LOCAL_EMBEDDINGS_MODEL must be 1..256 bytes when TURING_LOCAL_EMBEDDINGS_ENABLED=true")
	}
	localEmbeddingsTimeoutMS, err := positiveIntValue("TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS", 1500)
	if err != nil {
		return Config{}, err
	}
	if localEmbeddingsTimeoutMS < 100 || localEmbeddingsTimeoutMS > 30000 {
		return Config{}, errors.New("TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS must be between 100 and 30000")
	}
	openAIContextWindowTokens, err := positiveIntValue("OPENAI_CONTEXT_WINDOW_TOKENS", 32768)
	if err != nil {
		return Config{}, err
	}
	if openAIContextWindowTokens > maxContextWindowTokens {
		return Config{}, fmt.Errorf("OPENAI_CONTEXT_WINDOW_TOKENS must be between 1 and %d", maxContextWindowTokens)
	}
	localVisionEnabled, err := boolValue("TURING_LOCAL_VISION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	openAIVisionEnabled, err := boolValue("OPENAI_VISION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	voiceSTTURL := strings.TrimSpace(env["TURING_VOICE_STT_URL"])
	if voiceSTTURL != "" {
		endpoint, parseErr := egress.ParseLocalEndpoint(voiceSTTURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("TURING_VOICE_STT_URL: %w", parseErr)
		}
		voiceSTTURL = endpoint.Canonical
	}
	voiceSTTModel := strings.TrimSpace(stringValue("TURING_VOICE_STT_MODEL", "whisper-1"))
	if len(voiceSTTModel) > 256 {
		return Config{}, errors.New("TURING_VOICE_STT_MODEL must be at most 256 bytes")
	}
	voiceTTSURL := strings.TrimSpace(env["TURING_VOICE_TTS_URL"])
	if voiceTTSURL != "" {
		endpoint, parseErr := egress.ParseLocalEndpoint(voiceTTSURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("TURING_VOICE_TTS_URL: %w", parseErr)
		}
		voiceTTSURL = endpoint.Canonical
	}
	voiceTTSModel := strings.TrimSpace(stringValue("TURING_VOICE_TTS_MODEL", "tts-1"))
	if len(voiceTTSModel) > 256 {
		return Config{}, errors.New("TURING_VOICE_TTS_MODEL must be at most 256 bytes")
	}
	voiceTTSVoice := strings.TrimSpace(stringValue("TURING_VOICE_TTS_VOICE", "alloy"))
	if len(voiceTTSVoice) > 128 {
		return Config{}, errors.New("TURING_VOICE_TTS_VOICE must be at most 128 bytes")
	}
	voiceTimeoutMS, err := positiveIntValue("TURING_VOICE_TIMEOUT_MS", 30000)
	if err != nil {
		return Config{}, err
	}
	if voiceTimeoutMS < 1000 || voiceTimeoutMS > 120000 {
		return Config{}, errors.New("TURING_VOICE_TIMEOUT_MS must be between 1000 and 120000")
	}
	voiceAudioTTLSet := env["TURING_VOICE_AUDIO_TTL_SECONDS"] != ""
	voiceAudioTTLSeconds, err := intValue("TURING_VOICE_AUDIO_TTL_SECONDS", 300)
	if err != nil {
		return Config{}, err
	}
	if voiceAudioTTLSeconds > 86400 {
		return Config{}, errors.New("TURING_VOICE_AUDIO_TTL_SECONDS must be between 0 and 86400")
	}
	maxTools, err := positiveIntValue("TURING_MAX_TOOL_CALLS_PER_RUN", 10)
	if err != nil {
		return Config{}, err
	}
	maxDelegations, err := positiveIntValue("TURING_MAX_DELEGATIONS_PER_RUN", 3)
	if err != nil {
		return Config{}, err
	}
	delegationResultMaxBytes, err := positiveIntValue("TURING_DELEGATION_RESULT_MAX_BYTES", egress.DefaultDelegationResultMaxBytes)
	if err != nil {
		return Config{}, err
	}
	if !egress.DelegationResultsFit(maxDelegations, delegationResultMaxBytes) {
		return Config{}, fmt.Errorf(
			"TURING_MAX_DELEGATIONS_PER_RUN × (TURING_DELEGATION_RESULT_MAX_BYTES + %d) + %d must be at most %d, so every result fits the one frame a join is shown in",
			egress.DelegationResultHeaderBytes, egress.DelegationResultsIntroBytes, egress.DelegationResultsFrameMaxBytes)
	}
	approvalTTL, err := intValue("TURING_APPROVAL_TIMEOUT_MS", 65000)
	if err != nil {
		return Config{}, err
	}
	if approvalTTL <= 0 || approvalTTL > maxApprovalTTLMS {
		return Config{}, fmt.Errorf("invalid integer env var TURING_APPROVAL_TIMEOUT_MS")
	}
	// Zero is a legal, meaningful value here — it turns a bound off — so these
	// take the nonnegative parser rather than the positive one, and the
	// millisecond ceiling is applied by hand for the same reason.
	queueMaxWait, err := intValue("TURING_QUEUE_MAX_WAIT_MS", defaultQueueMaxWaitMS)
	if err != nil {
		return Config{}, err
	}
	if queueMaxWait > maxQueueWaitMS {
		return Config{}, fmt.Errorf("TURING_QUEUE_MAX_WAIT_MS must be between 0 and %d", maxQueueWaitMS)
	}
	// A task waiting for the user's consent is held only by the claim, so this
	// bound, which the recovery loop applies, is what ends one nobody answers.
	if agentTeamEnabled && queueMaxWait == 0 {
		return Config{}, fmt.Errorf("TURING_QUEUE_MAX_WAIT_MS must be above 0 while TURING_AGENT_TEAM_ENABLED is true")
	}
	if agentTeamEnabled && reaperInterval == 0 {
		return Config{}, fmt.Errorf("TURING_JOB_REAPER_INTERVAL_MS must be above 0 while TURING_AGENT_TEAM_ENABLED is true")
	}
	queueNoWorkerTimeout, err := intValue("TURING_QUEUE_NO_WORKER_TIMEOUT_MS", defaultQueueNoWorkerTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	if queueNoWorkerTimeout > maxQueueWaitMS {
		return Config{}, fmt.Errorf("TURING_QUEUE_NO_WORKER_TIMEOUT_MS must be between 0 and %d", maxQueueWaitMS)
	}
	queueTimeoutPolicy := stringValue("TURING_QUEUE_TIMEOUT_POLICY", string(runoutcome.QueueTimeoutPolicyFail))
	if !runoutcome.KnownQueueTimeoutPolicy(queueTimeoutPolicy) {
		return Config{}, fmt.Errorf("TURING_QUEUE_TIMEOUT_POLICY must be %q or %q",
			runoutcome.QueueTimeoutPolicyFail, runoutcome.QueueTimeoutPolicyCancel)
	}
	deltaFlushIntervalMS, err := intValue("TURING_DELTA_FLUSH_INTERVAL_MS", defaultDeltaFlushIntervalMS)
	if err != nil {
		return Config{}, err
	}
	if deltaFlushIntervalMS > maxDeltaFlushIntervalMS {
		return Config{}, fmt.Errorf("TURING_DELTA_FLUSH_INTERVAL_MS must be between 0 and %d", maxDeltaFlushIntervalMS)
	}
	deltaFlushMaxBytes, err := intValue("TURING_DELTA_FLUSH_MAX_BYTES", defaultDeltaFlushMaxBytes)
	if err != nil {
		return Config{}, err
	}
	if deltaFlushMaxBytes > maxDeltaFlushMaxBytes {
		return Config{}, fmt.Errorf("TURING_DELTA_FLUSH_MAX_BYTES must be between 0 and %d", maxDeltaFlushMaxBytes)
	}
	agentAPIKeys, err := ParseAgentAPIKeys(env[AgentAPIKeysVar])
	if err != nil {
		return Config{}, err
	}
	openAIBaseURL := stringValue("OPENAI_BASE_URL", "https://api.openai.com/v1")
	if openAIEnabled {
		endpoint, parseErr := egress.ParseKeyedEndpoint(openAIBaseURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("OPENAI_BASE_URL: %w", parseErr)
		}
		openAIBaseURL = endpoint.Canonical
	} else {
		endpoint, parseErr := egress.ParseUnkeyedEndpoint(openAIBaseURL)
		if parseErr != nil {
			return Config{}, fmt.Errorf("OPENAI_BASE_URL: %w", parseErr)
		}
		openAIBaseURL = endpoint.Canonical
	}

	skillsRoot := stringValue("SKILLS_ROOT", "/skills")
	if !filepath.IsAbs(skillsRoot) || filepath.Clean(skillsRoot) != skillsRoot {
		return Config{}, fmt.Errorf("SKILLS_ROOT must be a clean absolute path")
	}
	teamRoot := stringValue("TEAM_ROOT", "/team")
	if !filepath.IsAbs(teamRoot) || filepath.Clean(teamRoot) != teamRoot {
		return Config{}, fmt.Errorf("TEAM_ROOT must be a clean absolute path")
	}
	memoryRoot := stringValue("MEMORY_ROOT", "/memory")
	if !filepath.IsAbs(memoryRoot) || filepath.Clean(memoryRoot) != memoryRoot {
		return Config{}, fmt.Errorf("MEMORY_ROOT must be a clean absolute path")
	}
	// Defaulted from the vault it describes rather than from a literal, so a
	// native run that never heard of this setting still names the folder it
	// actually opened.
	memoryDisplayRoot := stringValue("MEMORY_DISPLAY_ROOT", memoryRoot)
	if !filepath.IsAbs(memoryDisplayRoot) || filepath.Clean(memoryDisplayRoot) != memoryDisplayRoot {
		return Config{}, fmt.Errorf("MEMORY_DISPLAY_ROOT must be a clean absolute path")
	}
	mcpConfigRoot := stringValue("MCP_CONFIG_ROOT", "/mcp")
	if !filepath.IsAbs(mcpConfigRoot) || filepath.Clean(mcpConfigRoot) != mcpConfigRoot {
		return Config{}, fmt.Errorf("MCP_CONFIG_ROOT must be a clean absolute path")
	}
	databaseEncryption, err := dbkey.ParseMode(env["DATABASE_ENCRYPTION"])
	if err != nil {
		return Config{}, err
	}
	publicTLSCertFile := env["TURING_PUBLIC_TLS_CERT_FILE"]
	publicTLSKeyFile := env["TURING_PUBLIC_TLS_KEY_FILE"]
	publicTLSClientCAFile := env["TURING_PUBLIC_TLS_CLIENT_CA_FILE"]
	if _, err := BuildPublicTLSConfig(publicTLSCertFile, publicTLSKeyFile, publicTLSClientCAFile); err != nil {
		return Config{}, err
	}
	xtoolsEnabled, err := boolValue("TURING_XTOOLS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	agentHarnessEnabled, err := boolValue("TURING_AGENT_HARNESS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	xtoolsTimeoutMS, err := positiveIntValue("TURING_XTOOLS_TIMEOUT_MS", xtools.DefaultTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	if xtoolsTimeoutMS < xtools.MinTimeoutMS || xtoolsTimeoutMS > xtools.MaxTimeoutMS {
		return Config{}, fmt.Errorf("TURING_XTOOLS_TIMEOUT_MS must be between %d and %d", xtools.MinTimeoutMS, xtools.MaxTimeoutMS)
	}
	xtoolsMaxOutputBytes, err := positiveIntValue("TURING_XTOOLS_MAX_OUTPUT_BYTES", xtools.DefaultOutputBytes)
	if err != nil {
		return Config{}, err
	}
	if xtoolsMaxOutputBytes < xtools.MinOutputBytes || xtoolsMaxOutputBytes > xtools.MaxOutputBytes {
		return Config{}, fmt.Errorf("TURING_XTOOLS_MAX_OUTPUT_BYTES must be between %d and %d", xtools.MinOutputBytes, xtools.MaxOutputBytes)
	}
	xtoolsWorkspaceRoot := strings.TrimSpace(env["TURING_XTOOLS_WORKSPACE_ROOT"])
	if xtoolsWorkspaceRoot != "" {
		if !filepath.IsAbs(xtoolsWorkspaceRoot) || filepath.Clean(xtoolsWorkspaceRoot) != xtoolsWorkspaceRoot || xtoolsWorkspaceRoot == "/" {
			return Config{}, fmt.Errorf("TURING_XTOOLS_WORKSPACE_ROOT must be a clean non-root absolute path")
		}
	}
	xtoolsSandboxMode, err := xtools.ValidateSandboxMode(env["TURING_XTOOLS_SANDBOX_MODE"])
	if err != nil {
		return Config{}, err
	}
	xtoolsContainerMemMB, err := positiveIntValue("TURING_XTOOLS_CONTAINER_MEMORY_MB", xtools.DefaultContainerMemoryMB)
	if err != nil {
		return Config{}, err
	}
	xtoolsContainerPIDs, err := positiveIntValue("TURING_XTOOLS_CONTAINER_PIDS_LIMIT", xtools.DefaultContainerPIDsLimit)
	if err != nil {
		return Config{}, err
	}
	xtoolsContainerTmpfsMB, err := positiveIntValue("TURING_XTOOLS_CONTAINER_TMPFS_MB", xtools.DefaultContainerTmpfsMB)
	if err != nil {
		return Config{}, err
	}
	xtoolsContainerCfg, err := xtools.ValidateContainerConfig(xtools.ContainerConfig{
		RuntimeBinary: env["TURING_XTOOLS_CONTAINER_RUNTIME"],
		Image:         env["TURING_XTOOLS_CONTAINER_IMAGE"],
		User:          env["TURING_XTOOLS_CONTAINER_USER"],
		MemoryMB:      xtoolsContainerMemMB,
		CPUs:          env["TURING_XTOOLS_CONTAINER_CPUS"],
		PIDsLimit:     xtoolsContainerPIDs,
		TmpfsMB:       xtoolsContainerTmpfsMB,
		NetworkMode:   env["TURING_XTOOLS_CONTAINER_NETWORK"],
	}, xtoolsSandboxMode == xtools.SandboxModeContainer)
	if err != nil {
		return Config{}, err
	}
	return Config{
		ClientAPIKey:                clientKey,
		RuntimeToken:                runtimeToken,
		ApprovalConsumerToken:       approvalConsumerToken,
		ChannelGatewayToken:         channelGatewayToken,
		MCPFilesCleanupToken:        mcpFilesCleanupToken,
		MCPFilesBaseURL:             stringValue("MCP_FILES_BASE_URL", "http://turing-mcp-files:7110/mcp"),
		ApprovalJWTSecret:           approvalSecret,
		EgressSigningSecret:         egressSigningSecret,
		CursorHMACKey:               cursorHMACKey,
		IntegrationKey:              integrationKey,
		PublicPort:                  publicPort,
		InternalPort:                internalPort,
		DatabasePath:                stringValue("DATABASE_PATH", "/app/data/turing.db"),
		DatabaseEncryption:          databaseEncryption,
		SkillsRoot:                  skillsRoot,
		TeamRoot:                    teamRoot,
		MemoryRoot:                  memoryRoot,
		MemoryDisplayRoot:           memoryDisplayRoot,
		MCPConfigRoot:               mcpConfigRoot,
		LocalModel:                  localModel,
		LocalContextWindowTokens:    localContextWindowTokens,
		LocalEmbeddingsEnabled:      localEmbeddingsEnabled,
		LocalEmbeddingsEngine:       localEmbeddingsEngine,
		LocalEmbeddingsURL:          localEmbeddingsURL,
		LocalEmbeddingsModel:        localEmbeddingsModel,
		LocalEmbeddingsTimeoutMS:    localEmbeddingsTimeoutMS,
		ToolEvidenceAllowlist:       toolEvidenceAllowlist,
		ToolEvidenceMaxBytes:        toolEvidenceMaxBytes,
		SessionSummariesEnabled:     sessionSummariesEnabled,
		DeprecatedKeys:              deprecated,
		OpenAIBaseURL:               openAIBaseURL,
		FilesMCPEnabled:             filesMCPEnabled,
		OpenAIEnabled:               openAIEnabled,
		AgentTeamEnabled:            agentTeamEnabled,
		ProactiveAutoEnabled:        proactiveAutoEnabled,
		OpenAIModel:                 stringValue("OPENAI_MODEL", "gpt-4o-mini"),
		OpenAIContextWindowTokens:   openAIContextWindowTokens,
		AgentCredentialNames:        AgentCredentialNames(agentAPIKeys),
		JobTimeoutMS:                jobTimeout,
		JobReaperIntervalMS:         reaperInterval,
		AutomationTickMS:            automationTick,
		JobMaxAttempts:              maxAttempts,
		MaxConcurrentRunsGeneral:    maxRuns,
		AttendedReserveSlots:        attendedReserveSlots,
		MaxToolCallsPerRun:          maxTools,
		ApprovalTTLMS:               approvalTTL,
		QueueMaxWaitMS:              queueMaxWait,
		QueueNoWorkerTimeoutMS:      queueNoWorkerTimeout,
		QueueTimeoutPolicy:          queueTimeoutPolicy,
		DeltaFlushIntervalMS:        deltaFlushIntervalMS,
		DeltaFlushMaxBytes:          deltaFlushMaxBytes,
		MaxDelegationsPerRun:        maxDelegations,
		DelegationResultMaxBytes:    delegationResultMaxBytes,
		PublicTLSCertFile:           publicTLSCertFile,
		PublicTLSKeyFile:            publicTLSKeyFile,
		PublicTLSClientCAFile:       publicTLSClientCAFile,
		WebEnabled:                  webEnabled,
		WebSearchProvider:           webSearchProvider,
		WebSearchEndpoint:           webSearchEndpoint,
		WebSearchAPIKey:             webSearchAPIKey,
		WebAllowedDomains:           webAllowedDomains,
		WebDeniedDomains:            webDeniedDomains,
		WebMaxResponseBytes:         webMaxResponseBytes,
		WebTimeoutMS:                webTimeoutMS,
		MCPClientEra:                mcpClientEra,
		MCPTasksEnabled:             mcpTasksEnabled,
		MCPDeferredResultsEnabled:   mcpDeferredResultsEnabled,
		MCPDeferredTimeoutMS:        mcpDeferredTimeoutMS,
		MCPElicitationEnabled:       mcpElicitationEnabled,
		MCPURLElicitationEnabled:    mcpURLElicitationEnabled,
		MCPServerEnabled:            mcpServerEnabled,
		MCPServerPort:               mcpServerPort,
		MCPServerAllowedOrigins:     mcpServerAllowedOrigins,
		MCPServerPublicURL:          mcpServerPublicURL,
		MCPOAuthEnabled:             mcpOAuthEnabled,
		MCPOAuthDCREnabled:          mcpOAuthDCREnabled,
		MCPOAuthAllowedRedirectURIs: mcpOAuthAllowedRedirectURIs,
		InboundA2AEnabled:           inboundA2AEnabled,
		InboundA2APort:              inboundA2APort,
		InboundA2APublicURL:         inboundA2APublicURL,
		InboundA2AAllowedOrigins:    inboundA2AAllowedOrigins,
		SlackSocketModeEnabled:      slackSocketModeEnabled,
		TelegramPollingEnabled:      telegramPollingEnabled,
		WhatsAppEnabled:             whatsAppEnabled,
		TeamsEnabled:                teamsEnabled,
		LocalVisionEnabled:          localVisionEnabled,
		OpenAIVisionEnabled:         openAIVisionEnabled,
		VoiceSTTURL:                 voiceSTTURL,
		VoiceSTTModel:               voiceSTTModel,
		VoiceTTSURL:                 voiceTTSURL,
		VoiceTTSModel:               voiceTTSModel,
		VoiceTTSVoice:               voiceTTSVoice,
		VoiceTimeoutMS:              voiceTimeoutMS,
		VoiceAudioTTLSeconds:        voiceAudioTTLSeconds,
		VoiceAudioTTLSet:            voiceAudioTTLSet,
		BlindRelayEnabled:           blindRelayEnabled,
		BlindRelayURL:               blindRelayURL,
		BlindRelayHubKeyFile:        blindRelayHubKeyFile,
		BlindRelayPeersFile:         blindRelayPeersFile,
		BlindRelayPollIntervalMS:    blindRelayPollIntervalMS,
		BlindRelayRequestTimeoutMS:  blindRelayRequestTimeoutMS,
		BlindRelayEnvelopeTTLMS:     blindRelayEnvelopeTTLMS,
		BlindRelayMaxPayloadBytes:   blindRelayMaxPayloadBytes,
		XToolsEnabled:               xtoolsEnabled,
		AgentHarnessEnabled:         agentHarnessEnabled,
		XToolsTimeoutMS:             xtoolsTimeoutMS,
		XToolsMaxOutputBytes:        xtoolsMaxOutputBytes,
		XToolsWorkspaceRoot:         xtoolsWorkspaceRoot,
		XToolsSandboxMode:           xtoolsSandboxMode,
		XToolsContainer:             xtoolsContainerCfg,
	}, nil
}

const (
	defaultWebMaxResponseBytes  = 1 << 20
	maxWebResponseBytes         = 10 << 20
	defaultWebTimeoutMS         = 15000
	defaultMCPDeferredTimeoutMS = 30 * 60 * 1000
	maxMCPDeferredTimeoutMS     = 24 * 60 * 60 * 1000
	maxWebTimeoutMS             = 120000
)

func parseAllowedOrigins(envName, raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin == "" || origin == "*" || strings.Contains(origin, "*") {
			return nil, fmt.Errorf("%s entries must be explicit origins without wildcards", envName)
		}
		parsed, err := url.Parse(origin)
		if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil ||
			parsed.Path != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, fmt.Errorf("invalid origin in %s: %q", envName, origin)
		}
		canonical := strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host)
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		origins = append(origins, canonical)
	}
	return origins, nil
}

func parseOptionalHTTPSPublicURL(envName, raw string, originOnly bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.Contains(trimmed, "*") {
		return "", fmt.Errorf("%s must not contain wildcards", envName)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() || !strings.EqualFold(parsed.Scheme, "https") ||
		parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" ||
		parsed.ForceQuery || parsed.Fragment != "" {
		return "", fmt.Errorf("%s must be a canonical HTTPS URL without query, fragment, or userinfo", envName)
	}
	cleanPath := strings.TrimRight(parsed.Path, "/")
	if originOnly && cleanPath != "" {
		return "", fmt.Errorf("%s must be an origin-only HTTPS URL without a path prefix", envName)
	}
	parsed.Scheme = "https"
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = cleanPath
	return parsed.String(), nil
}

func parseAllowedRedirectURIs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	uris := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" || strings.Contains(item, "*") {
			return nil, errors.New("TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS entries must be exact HTTPS URIs without wildcards")
		}
		parsed, err := url.Parse(item)
		if err != nil || !parsed.IsAbs() || !strings.EqualFold(parsed.Scheme, "https") ||
			parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" ||
			parsed.ForceQuery || parsed.Fragment != "" {
			return nil, fmt.Errorf("invalid redirect URI in TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS: %q", item)
		}
		parsed.Scheme = "https"
		parsed.Host = strings.ToLower(parsed.Host)
		canonical := parsed.String()
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		uris = append(uris, canonical)
	}
	return uris, nil
}

func parseCursorHMACKey(value string) ([32]byte, error) {
	var key [32]byte
	if len(value) != hex.EncodedLen(len(key)) {
		return key, fmt.Errorf("invalid TURING_CURSOR_HMAC_SECRET")
	}
	for i := range value {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return key, fmt.Errorf("invalid TURING_CURSOR_HMAC_SECRET")
		}
	}
	decoded, err := hex.DecodeString(value)
	if err != nil {
		return key, fmt.Errorf("invalid TURING_CURSOR_HMAC_SECRET")
	}
	copy(key[:], decoded)
	return key, nil
}
