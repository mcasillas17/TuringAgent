package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// CopilotAdapter executes turns against GitHub Copilot CLI over ACP
// (TransportACPStdio, e.g. `copilot --acp`, or TransportHTTPACP) or structured
// CLI execution (TransportCLIExec).
type CopilotAdapter struct {
	opts ClientOptions
	acp  *ACPClient
}

var _ Executor = (*CopilotAdapter)(nil)

// NewCopilotAdapter creates a CopilotAdapter sharing opts.
func NewCopilotAdapter(opts ClientOptions) *CopilotAdapter {
	return &CopilotAdapter{
		opts: opts,
		acp:  NewACPClient(opts),
	}
}

// Execute runs a Copilot turn under the profile's configured transport.
func (a *CopilotAdapter) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	if profile.Vendor != VendorCopilot {
		return nil, fmt.Errorf("CopilotAdapter requires vendor %q, got %q", VendorCopilot, profile.Vendor)
	}
	switch profile.Transport {
	case TransportACPStdio:
		mode, err := NormalizeGovernanceMode(req.GovernanceMode)
		if err != nil {
			return nil, err
		}
		var extraArgs []string
		var envOverrides map[string]string
		if model := req.EffectiveModel(profile); model != "" && !slices.Contains(profile.FixedArgs, "--model") {
			extraArgs = append(extraArgs, "--model", model)
		}
		if mode == GovernanceTuringMCPOnly {
			// Enforce process-spawn denial and built-in tool/MCP lockdown on
			// Copilot ACP too so read-only built-in host tools cannot bypass
			// session/request_permission.
			envOverrides = map[string]string{"COPILOT_ALLOW_PROCESS_SPAWN": "0"}
			if !slices.Contains(profile.FixedArgs, "--disable-builtin-mcps") {
				extraArgs = append(extraArgs, "--disable-builtin-mcps")
			}
			if !slices.Contains(profile.FixedArgs, "--no-custom-instructions") {
				extraArgs = append(extraArgs, "--no-custom-instructions")
			}
			extraArgs = append(extraArgs,
				"--deny-tool", "shell",
				"--deny-tool", "write",
				"--deny-tool", "read",
				"--deny-tool", "url",
			)
			extraArgs = append(extraArgs, copilotAvailableToolsArgs(req.TuringMCPBridge)...)
			extraArgs = append(extraArgs, copilotAllowToolArgs(req.TuringMCPBridge)...)
		}
		return a.acp.executeWithOverrides(ctx, profile, req, extraArgs, envOverrides)
	case TransportHTTPACP:
		return a.acp.Execute(ctx, profile, req)
	case TransportCLIExec:
		return a.executeCLI(ctx, profile, req)
	default:
		return nil, fmt.Errorf("CopilotAdapter does not support transport %q", profile.Transport)
	}
}

func (a *CopilotAdapter) executeCLI(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	return runCLIExec(ctx, a.opts, profile, req, func(cfgDir string) (cliExecPlan, error) {
		mode, err := NormalizeGovernanceMode(req.GovernanceMode)
		if err != nil {
			return cliExecPlan{}, err
		}
		args := make([]string, 0, len(profile.FixedArgs)+24)
		args = append(args, profile.FixedArgs...)
		args = append(args, "--output-format", "json", "--no-ask-user", "--no-custom-instructions")

		if model := req.EffectiveModel(profile); model != "" {
			args = append(args, "--model", model)
		}
		if !req.EphemeralSession {
			if sid := strings.TrimSpace(req.ExternalSessionID); sid != "" {
				args = append(args, "--resume", sid)
			}
		}

		var envOverrides map[string]string
		if mode == GovernanceTuringMCPOnly {
			// Block child process spawning, disable built-in MCPs, deny native
			// host tools (including read/url), and restrict --available-tools
			// strictly to Turing's MCP bridge so ambient ~/.copilot servers
			// and native read tools are unavailable to the model.
			envOverrides = map[string]string{"COPILOT_ALLOW_PROCESS_SPAWN": "0"}
			args = append(args,
				"--disable-builtin-mcps",
				"--deny-tool", "shell",
				"--deny-tool", "write",
				"--deny-tool", "read",
				"--deny-tool", "url",
			)
			args = append(args, copilotAvailableToolsArgs(req.TuringMCPBridge)...)
			if req.TuringMCPBridge != nil {
				cfgPath, err := writeStandardMCPConfigJSON(cfgDir, req.TuringMCPBridge)
				if err != nil {
					return cliExecPlan{}, err
				}
				args = append(args, "--additional-mcp-config", "@"+cfgPath)
				args = append(args, copilotAllowToolArgs(req.TuringMCPBridge)...)
			}
		} else if req.TuringMCPBridge != nil {
			cfgPath, err := writeStandardMCPConfigJSON(cfgDir, req.TuringMCPBridge)
			if err != nil {
				return cliExecPlan{}, err
			}
			args = append(args, "--additional-mcp-config", "@"+cfgPath)
		}

		state := &copilotStreamState{}
		return cliExecPlan{
			Args:         args,
			EnvOverrides: envOverrides,
			StdinData:    []byte(buildCompositePrompt(req)),
			ParseLine:    state.parseLine,
		}, nil
	})
}

// copilotAvailableToolsArgs maps Turing MCP bridge tools to Copilot CLI's
// sanitized MCP tool naming scheme (`<server>-<tool>`, non-alnum replaced by
// `-`, capped at 64 chars). When bridge is nil, passes `--available-tools ""`
// so zero built-in or ambient tools are exposed. When AllowedTools is empty
// with a bridge, omits `--available-tools` (relying on `--deny-tool` +
// `--disable-builtin-mcps` + `COPILOT_ALLOW_PROCESS_SPAWN=0`) so dynamically
// discovered tools on Turing's server remain callable.
func copilotAvailableToolsArgs(bridge *MCPBridgeConfig) []string {
	if bridge == nil {
		return []string{"--available-tools", ""}
	}
	if len(bridge.AllowedTools) == 0 {
		return nil
	}
	serverName := bridge.NormalizedServerName()
	args := make([]string, 0, len(bridge.AllowedTools)*2)
	for _, tool := range bridge.AllowedTools {
		args = append(args, "--available-tools", copilotSanitizedMCPToolName(serverName, tool))
	}
	return args
}

func copilotAllowToolArgs(bridge *MCPBridgeConfig) []string {
	if bridge == nil {
		return nil
	}
	serverName := bridge.NormalizedServerName()
	if len(bridge.AllowedTools) == 0 {
		return []string{"--allow-tool", serverName}
	}
	args := make([]string, 0, len(bridge.AllowedTools)*2)
	for _, tool := range bridge.AllowedTools {
		args = append(args, "--allow-tool", fmt.Sprintf("%s(%s)", serverName, tool))
	}
	return args
}

func copilotSanitizedMCPToolName(serverName, toolName string) string {
	raw := serverName + "-" + toolName
	var b strings.Builder
	b.Grow(min(len(raw), 64))
	for _, r := range raw {
		if b.Len() >= 64 {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

type copilotStreamState struct {
	sessionID     string
	streamedInMsg bool
}

func (s *copilotStreamState) parseLine(ctx context.Context, line []byte, emitter *eventEmitter, redactor *SecretRedactor) (bool, error) {
	var header struct {
		Type       string `json:"type"`
		SessionID  string `json:"sessionId"`
		SessionSnk string `json:"session_id"`
	}
	if err := json.Unmarshal(line, &header); err != nil {
		return false, fmt.Errorf("malformed copilot json line: %w", err)
	}
	if sid := firstNonEmpty(header.SessionID, header.SessionSnk); sid != "" {
		s.sessionID = sid
	}

	switch header.Type {
	case "session.start", "status":
		var ev struct {
			Message string `json:"message"`
			Data    struct {
				SessionID string `json:"sessionId"`
				Message   string `json:"message"`
			} `json:"data"`
		}
		_ = json.Unmarshal(line, &ev)
		if ev.Data.SessionID != "" {
			s.sessionID = ev.Data.SessionID
		}
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeStatus,
			Code:              header.Type,
			ExternalSessionID: s.sessionID,
			Message:           firstNonEmpty(ev.Message, ev.Data.Message, "copilot session started"),
		})
	case "assistant.message_delta", "delta":
		var ev struct {
			Delta string `json:"delta"`
			Text  string `json:"text"`
			Data  struct {
				DeltaContent string `json:"deltaContent"`
			} `json:"data"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed copilot delta event: %w", err)
		}
		text := firstNonEmptyExact(ev.Data.DeltaContent, ev.Delta, ev.Text)
		if text != "" {
			s.streamedInMsg = true
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              text,
				ExternalSessionID: s.sessionID,
			})
		}
	case "assistant.message":
		var ev struct {
			Content string `json:"content"`
			Text    string `json:"text"`
			Data    struct {
				Content string `json:"content"`
			} `json:"data"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed copilot assistant.message event: %w", err)
		}
		text := firstNonEmptyExact(ev.Data.Content, ev.Content, ev.Text)
		if text != "" && !s.streamedInMsg {
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              text,
				ExternalSessionID: s.sessionID,
			})
		}
		// Reset per message so subsequent assistant messages (e.g., after a
		// tool call) are never dropped when deltas are absent.
		s.streamedInMsg = false
	case "tool.execution_start", "tool_start":
		s.streamedInMsg = false
		var ev struct {
			ToolCallID string          `json:"toolCallId"`
			ToolName   string          `json:"toolName"`
			Args       json.RawMessage `json:"arguments"`
			Data       struct {
				ToolCallID string          `json:"toolCallId"`
				ToolName   string          `json:"toolName"`
				Arguments  json.RawMessage `json:"arguments"`
			} `json:"data"`
		}
		_ = json.Unmarshal(line, &ev)
		rawArgs := ev.Data.Arguments
		if len(rawArgs) == 0 {
			rawArgs = ev.Args
		}
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeToolStart,
			ToolCallID:        firstNonEmpty(ev.Data.ToolCallID, ev.ToolCallID),
			ToolName:          firstNonEmpty(ev.Data.ToolName, ev.ToolName),
			ToolArgsJSON:      redactor.RedactAndTruncate(extractJSONOrString(rawArgs), MaxToolSummaryBytes),
			ExternalSessionID: s.sessionID,
		})
	case "tool.execution_complete", "tool_result":
		s.streamedInMsg = false
		var ev struct {
			ToolCallID string          `json:"toolCallId"`
			ToolName   string          `json:"toolName"`
			Result     json.RawMessage `json:"result"`
			Data       struct {
				ToolCallID string          `json:"toolCallId"`
				ToolName   string          `json:"toolName"`
				Result     json.RawMessage `json:"result"`
			} `json:"data"`
		}
		_ = json.Unmarshal(line, &ev)
		rawRes := ev.Data.Result
		if len(rawRes) == 0 {
			rawRes = ev.Result
		}
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeToolResult,
			ToolCallID:        firstNonEmpty(ev.Data.ToolCallID, ev.ToolCallID),
			ToolName:          firstNonEmpty(ev.Data.ToolName, ev.ToolName),
			ToolResultSummary: redactor.RedactAndTruncate(extractJSONOrString(rawRes), MaxToolSummaryBytes),
			ExternalSessionID: s.sessionID,
		})
	case "result", "session.idle", "completed":
		var ev struct {
			Usage    json.RawMessage `json:"usage"`
			Message  string          `json:"message"`
			ExitCode *int            `json:"exitCode"`
			Data     struct {
				Message string          `json:"message"`
				Usage   json.RawMessage `json:"usage"`
			} `json:"data"`
		}
		_ = json.Unmarshal(line, &ev)
		if ev.ExitCode != nil && *ev.ExitCode != 0 {
			msg := firstNonEmpty(ev.Message, ev.Data.Message, fmt.Sprintf("copilot failed with exitCode %d", *ev.ExitCode))
			emitter.EmitTerminal(RunEvent{
				Type:              EventTypeError,
				Code:              ErrCodeProcessFailed,
				Message:           redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
				ExternalSessionID: s.sessionID,
			})
			return true, nil
		}
		usage := parseReportedUsage(ev.Usage)
		if !usage.Reported() {
			usage = parseReportedUsage(ev.Data.Usage)
		}
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeCompleted,
			FinishReason:      "end_turn",
			ExternalSessionID: s.sessionID,
			Usage:             usage,
		})
		return true, nil
	case "error", "session.error":
		var ev struct {
			Message string `json:"message"`
			Data    struct {
				Message string `json:"message"`
			} `json:"data"`
		}
		_ = json.Unmarshal(line, &ev)
		msg := firstNonEmpty(ev.Message, ev.Data.Message, "copilot execution failed")
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeError,
			Code:              ErrCodeProcessFailed,
			Message:           redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
			ExternalSessionID: s.sessionID,
		})
		return true, nil
	}
	return false, nil
}
