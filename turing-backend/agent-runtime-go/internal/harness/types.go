package harness

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// Vendor is the closed set of supported external agent harness vendors.
type Vendor string

const (
	VendorClaude      Vendor = "claude"
	VendorCodex       Vendor = "codex"
	VendorCopilot     Vendor = "copilot"
	VendorAntigravity Vendor = "antigravity"
	VendorACPCustom   Vendor = "acp_custom"
)

// Valid reports whether v is a member of the closed Vendor enum.
func (v Vendor) Valid() bool {
	switch v {
	case VendorClaude, VendorCodex, VendorCopilot, VendorAntigravity, VendorACPCustom:
		return true
	default:
		return false
	}
}

// ParseVendor parses and validates a closed Vendor identifier.
func ParseVendor(raw string) (Vendor, error) {
	v := Vendor(strings.TrimSpace(raw))
	if !v.Valid() {
		return "", fmt.Errorf("unsupported harness vendor %q", raw)
	}
	return v, nil
}

// Transport is the closed set of supported harness execution transports.
type Transport string

const (
	TransportACPStdio Transport = "acp_stdio"
	TransportCLIExec  Transport = "cli_exec"
	TransportHTTPACP  Transport = "http_acp"
)

// Valid reports whether t is a member of the closed Transport enum.
func (t Transport) Valid() bool {
	switch t {
	case TransportACPStdio, TransportCLIExec, TransportHTTPACP:
		return true
	default:
		return false
	}
}

// ParseTransport parses and validates a closed Transport identifier.
func ParseTransport(raw string) (Transport, error) {
	t := Transport(strings.TrimSpace(raw))
	if !t.Valid() {
		return "", fmt.Errorf("unsupported harness transport %q", raw)
	}
	return t, nil
}

// GovernanceMode controls tool and permission authority during a harness run.
type GovernanceMode string

const (
	// GovernanceTuringMCPOnly disables or restricts the harness's built-in host
	// tools and configures Turing's scoped loopback MCP endpoint as the sole
	// tool surface so Turing retains approval, sandbox, and audit authority.
	GovernanceTuringMCPOnly GovernanceMode = "turing_mcp_only"

	// GovernanceHarnessManagedDisclosed is an explicit opt-in mode where the
	// harness's own built-in tools are permitted under elevated egress and
	// governance disclosure.
	GovernanceHarnessManagedDisclosed GovernanceMode = "harness_managed_disclosed"
)

// Valid reports whether g is a member of the closed GovernanceMode enum.
func (g GovernanceMode) Valid() bool {
	switch g {
	case GovernanceTuringMCPOnly, GovernanceHarnessManagedDisclosed:
		return true
	default:
		return false
	}
}

// ParseGovernanceMode parses a GovernanceMode string, rejecting unknown values.
func ParseGovernanceMode(raw string) (GovernanceMode, error) {
	g := GovernanceMode(strings.TrimSpace(raw))
	if !g.Valid() {
		return "", fmt.Errorf("unsupported harness governance mode %q", raw)
	}
	return g, nil
}

// NormalizeGovernanceMode defaults an empty mode to GovernanceTuringMCPOnly
// and rejects any unrecognized non-empty value.
func NormalizeGovernanceMode(raw GovernanceMode) (GovernanceMode, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return GovernanceTuringMCPOnly, nil
	}
	return ParseGovernanceMode(trimmed)
}

// Closed RunEvent.Type values emitted by harness executors.
const (
	EventTypeDelta      = "delta"
	EventTypeToolStart  = "tool_start"
	EventTypeToolResult = "tool_result"
	EventTypeStatus     = "status"
	EventTypeCompleted  = "completed"
	EventTypeError      = "error"
)

// Typed harness error codes used on error RunEvents.
const (
	ErrCodeInvalidRequest      = "harness_invalid_request"
	ErrCodeGovernanceViolation = "harness_governance_violation"
	ErrCodeSpawnFailed         = "harness_spawn_failed"
	ErrCodeProtocolError       = "harness_protocol_error"
	ErrCodeOutputLimitExceeded = "harness_output_limit_exceeded"
	ErrCodeTimeout             = "harness_timeout"
	ErrCodeCancelled           = "harness_cancelled"
	ErrCodePrematureEOF        = "harness_premature_eof"
	ErrCodeAuthFailed          = "harness_auth_failed"
	ErrCodeUnavailable         = "harness_unavailable"
	ErrCodeProcessFailed       = "harness_process_failed"
)

const (
	DefaultHarnessTimeout = 10 * time.Minute
	MaxHarnessTimeout     = 2 * time.Hour
	MaxPromptBytes        = 4 << 20 // 4 MiB
	MaxErrorMessageBytes  = 4096
	MaxToolSummaryBytes   = 16 * 1024
)

var (
	validIdentifierPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)
	validToolNamePattern   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,127}$`)
)

// HistoryMessage carries one prior conversation turn already filtered by the
// caller under MEM-017 sensitivity rules.
type HistoryMessage struct {
	Role    string
	Content string
}

// MCPBridgeConfig configures Turing's scoped loopback MCP server passed to an
// external harness so tool calls route back through Turing's approval membrane.
type MCPBridgeConfig struct {
	EndpointURL  string
	BearerToken  string
	ServerName   string
	AllowedTools []string
}

// NormalizedServerName returns ServerName or the default "turing".
func (c *MCPBridgeConfig) NormalizedServerName() string {
	if c == nil {
		return ""
	}
	name := strings.TrimSpace(c.ServerName)
	if name == "" {
		return "turing"
	}
	return name
}

// Validate checks that the MCP bridge endpoint is a local loopback endpoint,
// carries a clean bearer token, and lists only valid tool identifiers.
func (c *MCPBridgeConfig) Validate() error {
	if c == nil {
		return nil
	}
	if _, err := egress.ParseLocalEndpoint(c.EndpointURL); err != nil {
		return fmt.Errorf("mcp bridge endpoint_url must be a clean loopback URL: %w", err)
	}
	if strings.TrimSpace(c.BearerToken) == "" {
		return errors.New("mcp bridge bearer_token is required")
	}
	if !isCleanSingleLineToken(c.BearerToken, 4096) {
		return errors.New("mcp bridge bearer_token contains forbidden characters or exceeds limit")
	}
	name := c.NormalizedServerName()
	if !validIdentifierPattern.MatchString(name) {
		return fmt.Errorf("mcp bridge server_name %q is invalid", name)
	}
	for _, tool := range c.AllowedTools {
		if !validToolNamePattern.MatchString(tool) {
			return fmt.Errorf("mcp bridge allowed tool name %q is invalid", tool)
		}
	}
	return nil
}

// ParseMCPBridgeEnv parses and validates the optional loopback Turing MCP
// bridge environment variables (TURING_HARNESS_MCP_BRIDGE_URL,
// TURING_HARNESS_MCP_BRIDGE_TOKEN, and TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS).
// Returns (nil, nil) when all three variables are unset/empty, and fails closed
// when any variable is set without a complete, valid configuration.
func ParseMCPBridgeEnv(getenv func(string) string) (*MCPBridgeConfig, error) {
	bridgeURL := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_URL"))
	bridgeToken := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_TOKEN"))
	bridgeToolsRaw := strings.TrimSpace(getenv("TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS"))
	if bridgeURL == "" && bridgeToken == "" && bridgeToolsRaw == "" {
		return nil, nil
	}
	var allowedTools []string
	seen := make(map[string]struct{})
	for _, part := range strings.Split(bridgeToolsRaw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		allowedTools = append(allowedTools, trimmed)
	}
	if len(allowedTools) == 0 {
		return nil, errors.New("TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS must list explicit tool names when MCP bridge is configured")
	}
	bridge := &MCPBridgeConfig{
		EndpointURL:  bridgeURL,
		BearerToken:  bridgeToken,
		ServerName:   "turing",
		AllowedTools: allowedTools,
	}
	if err := bridge.Validate(); err != nil {
		return nil, fmt.Errorf("TURING_HARNESS_MCP_BRIDGE: %w", err)
	}
	return bridge, nil
}

// PermissionOption describes one choice presented by an ACP harness in a
// reverse session/request_permission RPC.
type PermissionOption struct {
	OptionID string
	Name     string
	Kind     string
}

// PermissionRequest captures an ACP harness's reverse permission prompt.
type PermissionRequest struct {
	RequestID   string
	SessionID   string
	ToolCallID  string
	ToolName    string
	ToolKind    string
	MCPServer   string
	RawInput    string
	Options     []PermissionOption
	IsTuringMCP bool
}

// PermissionDecision is the client's decision returned to the harness.
type PermissionDecision struct {
	Allow    bool
	OptionID string
	Reason   string
}

// PermissionHandler optionally decides reverse ACP permission requests when
// running under GovernanceHarnessManagedDisclosed. Under
// GovernanceTuringMCPOnly, non-Turing-MCP native permission requests are always
// denied fail-closed regardless of this handler.
type PermissionHandler func(ctx context.Context, req PermissionRequest) (PermissionDecision, error)

// RunRequest carries all inputs for one external harness execution turn.
type RunRequest struct {
	RunID               string
	SessionID           string
	ProfileID           string
	Prompt              string
	SystemInstructions  string
	ConversationHistory []HistoryMessage
	ModelOverride       string
	GovernanceMode      GovernanceMode
	TuringMCPBridge     *MCPBridgeConfig
	EphemeralSession    bool
	ExternalSessionID   string
	Timeout             time.Duration
	PermissionHandler   PermissionHandler
	ExtraSecrets        []string
}

// Validate checks request invariants before spawning any subprocess or making
// any network call.
func (r RunRequest) Validate() error {
	if strings.TrimSpace(r.Prompt) == "" {
		return errors.New("prompt is required")
	}
	if !utf8.ValidString(r.Prompt) || len(r.Prompt) > MaxPromptBytes {
		return fmt.Errorf("prompt must be valid UTF-8 and at most %d bytes", MaxPromptBytes)
	}
	if !utf8.ValidString(r.SystemInstructions) || len(r.SystemInstructions) > MaxPromptBytes {
		return fmt.Errorf("system_instructions must be valid UTF-8 and at most %d bytes", MaxPromptBytes)
	}
	if _, err := NormalizeGovernanceMode(r.GovernanceMode); err != nil {
		return err
	}
	if r.TuringMCPBridge != nil {
		if err := r.TuringMCPBridge.Validate(); err != nil {
			return err
		}
	}
	if r.ModelOverride != "" {
		if err := validateModelName(r.ModelOverride); err != nil {
			return fmt.Errorf("model_override: %w", err)
		}
	}
	if r.ExternalSessionID != "" {
		if err := validateFlagSafeIdentifier(r.ExternalSessionID, 256); err != nil {
			return fmt.Errorf("external_session_id: %w", err)
		}
	}
	if r.Timeout < 0 || r.Timeout > MaxHarnessTimeout {
		return fmt.Errorf("timeout must be between 0 and %s", MaxHarnessTimeout)
	}
	totalHistoryBytes := 0
	for i, msg := range r.ConversationHistory {
		switch msg.Role {
		case "user", "assistant", "system":
		default:
			return fmt.Errorf("conversation_history[%d] has unsupported role %q", i, msg.Role)
		}
		if !utf8.ValidString(msg.Content) {
			return fmt.Errorf("conversation_history[%d] contains invalid UTF-8", i)
		}
		totalHistoryBytes += len(msg.Content)
		if totalHistoryBytes > MaxPromptBytes {
			return fmt.Errorf("conversation_history exceeds %d-byte limit", MaxPromptBytes)
		}
	}
	return nil
}

// EffectiveModel returns ModelOverride when set, falling back to profile.DefaultModel.
func (r RunRequest) EffectiveModel(profile Profile) string {
	if m := strings.TrimSpace(r.ModelOverride); m != "" {
		return m
	}
	return strings.TrimSpace(profile.DefaultModel)
}

// EffectiveTimeout returns the run timeout, falling back to
// profile.EffectiveTimeout() and then DefaultHarnessTimeout.
func (r RunRequest) EffectiveTimeout(profile Profile) time.Duration {
	if r.Timeout > 0 {
		return r.Timeout
	}
	if d := profile.EffectiveTimeout(); d > 0 {
		return d
	}
	return DefaultHarnessTimeout
}

// RunEvent is one unified streaming event produced by a harness executor.
type RunEvent struct {
	Type              string
	Text              string
	ToolCallID        string
	ToolName          string
	ToolArgsJSON      string
	ToolResultSummary string
	ExternalSessionID string
	FinishReason      string
	Code              string
	Message           string
	Retryable         bool
	// Usage holds ONLY counts explicitly reported by the harness; nil means
	// unreported. Counts are never estimated or inferred.
	Usage *llm.TokenUsage
}

// Executor executes one turn against a configured harness Profile and streams
// normalized RunEvents until completion, cancellation, or error.
type Executor interface {
	Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error)
}

func validateModelName(name string) error {
	return validateFlagSafeIdentifier(name, 128)
}

// validateFlagSafeIdentifier rejects leading dashes (preventing CLI flag
// injection), whitespace, NUL bytes, and control characters.
func validateFlagSafeIdentifier(value string, maxLen int) error {
	if value == "" || len(value) > maxLen {
		return fmt.Errorf("must be 1..%d bytes", maxLen)
	}
	if strings.HasPrefix(value, "-") {
		return errors.New("must not start with '-'")
	}
	if !utf8.ValidString(value) {
		return errors.New("must be valid UTF-8")
	}
	for _, r := range value {
		if r == 0 || unicode.IsControl(r) || unicode.IsSpace(r) {
			return errors.New("contains forbidden whitespace or control characters")
		}
	}
	return nil
}

func isCleanSingleLineToken(value string, maxLen int) bool {
	if value == "" || len(value) > maxLen || !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if r == 0 || unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func sendEvent(ctx context.Context, out chan<- RunEvent, ev RunEvent) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case out <- ev:
		return true
	case <-ctx.Done():
		return false
	}
}

// eventEmitter guarantees that a single harness execution emits at most one
// terminal event (EventTypeCompleted or EventTypeError) and never drops that
// terminal event for a live, non-cancelled consumer.
type eventEmitter struct {
	out          chan<- RunEvent
	parentCtx    context.Context
	terminalSent bool
}

func newEventEmitter(parentCtx context.Context, out chan<- RunEvent) *eventEmitter {
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	return &eventEmitter{out: out, parentCtx: parentCtx}
}

func (e *eventEmitter) TerminalSent() bool {
	return e.terminalSent
}

func (e *eventEmitter) Emit(ctx context.Context, ev RunEvent) bool {
	if e.terminalSent {
		return false
	}
	if ev.Type == EventTypeCompleted || ev.Type == EventTypeError {
		return e.EmitTerminal(ev)
	}
	return sendEvent(ctx, e.out, ev)
}

func (e *eventEmitter) EmitTerminal(ev RunEvent) bool {
	if e.terminalSent {
		return false
	}
	e.terminalSent = true
	// While parentCtx is alive, block until the consumer reads so a slow
	// consumer never loses the terminal event. Once parentCtx is cancelled,
	// bound the final delivery so an abandoned channel cannot leak the goroutine.
	if e.parentCtx.Err() == nil {
		select {
		case e.out <- ev:
			return true
		case <-e.parentCtx.Done():
		}
	}
	select {
	case e.out <- ev:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

// firstNonEmptyExact returns the first non-empty string WITHOUT trimming
// whitespace, preserving leading/trailing spaces and newline-only chunks in
// streamed model output.
func firstNonEmptyExact(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// buildCompositePrompt formats optional system instructions, MEM-017-filtered
// conversation history, and the current user prompt into a clean prompt string
// delivered over stdin or ACP session/prompt (never CLI argv).
func buildCompositePrompt(req RunRequest) string {
	if strings.TrimSpace(req.SystemInstructions) == "" && len(req.ConversationHistory) == 0 {
		return req.Prompt
	}
	var b strings.Builder
	if sys := strings.TrimSpace(req.SystemInstructions); sys != "" {
		b.WriteString("<system_instructions>\n")
		b.WriteString(sys)
		b.WriteString("\n</system_instructions>\n\n")
	}
	if len(req.ConversationHistory) > 0 {
		b.WriteString("<conversation_history>\n")
		for _, msg := range req.ConversationHistory {
			b.WriteString("[")
			b.WriteString(msg.Role)
			b.WriteString("]: ")
			b.WriteString(msg.Content)
			b.WriteString("\n")
		}
		b.WriteString("</conversation_history>\n\n")
	}
	b.WriteString(req.Prompt)
	return b.String()
}
