package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// CodexAdapter executes turns against OpenAI's Codex CLI (TransportCLIExec) or
// an ACP-enabled Codex bridge (TransportACPStdio / TransportHTTPACP).
type CodexAdapter struct {
	opts ClientOptions
	acp  *ACPClient
}

var _ Executor = (*CodexAdapter)(nil)

// NewCodexAdapter creates a CodexAdapter sharing opts.
func NewCodexAdapter(opts ClientOptions) *CodexAdapter {
	return &CodexAdapter{
		opts: opts,
		acp:  NewACPClient(opts),
	}
}

// Execute runs a Codex turn under the profile's configured transport.
func (a *CodexAdapter) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	if profile.Vendor != VendorCodex {
		return nil, fmt.Errorf("CodexAdapter requires vendor %q, got %q", VendorCodex, profile.Vendor)
	}
	switch profile.Transport {
	case TransportACPStdio, TransportHTTPACP:
		return a.acp.Execute(ctx, profile, req)
	case TransportCLIExec:
		return a.executeCLI(ctx, profile, req)
	default:
		return nil, fmt.Errorf("CodexAdapter does not support transport %q", profile.Transport)
	}
}

const codexBridgeTokenEnvVar = "HARNESS_MCP_BRIDGE_TOKEN"

func (a *CodexAdapter) executeCLI(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	return runCLIExec(ctx, a.opts, profile, req, func(_ string) (cliExecPlan, error) {
		mode, err := NormalizeGovernanceMode(req.GovernanceMode)
		if err != nil {
			return cliExecPlan{}, err
		}
		resuming := !req.EphemeralSession && strings.TrimSpace(req.ExternalSessionID) != ""
		args := make([]string, 0, len(profile.FixedArgs)+32)
		args = append(args, profile.FixedArgs...)
		args = append(args, "exec")
		if resuming {
			args = append(args, "resume")
		}
		args = append(args, "--json", "--skip-git-repo-check")

		if model := req.EffectiveModel(profile); model != "" {
			args = append(args, "--model", model)
		}
		if req.EphemeralSession {
			args = append(args, "--ephemeral")
		}

		var envOverrides map[string]string
		if mode == GovernanceTuringMCPOnly {
			// Keep the real CODEX_HOME so saved OAuth credentials and `codex
			// exec resume` session rollouts continue to work, while always
			// ignoring user config/rules, locking sandbox + web search, and
			// disabling all native host tools.
			args = append(args,
				"--ignore-user-config",
				"--ignore-rules",
				"-c", `sandbox_mode="read-only"`,
				"-c", `web_search="disabled"`,
				"--disable", "shell_tool",
				"--disable", "view_image",
				"--disable", "multi_agent",
				"--disable", "apps",
				"--disable", "plugins",
				"--disable", "hooks",
			)
		}
		if req.TuringMCPBridge != nil {
			// Pass only non-secret MCP config on argv; deliver the bearer token
			// strictly via environment variable referenced by bearer_token_env_var
			// (automatically scrubbed into SecretRedactor by BuildScrubbedEnv).
			serverKey := codexServerConfigKey(req.TuringMCPBridge.NormalizedServerName())
			args = append(args,
				"-c", fmt.Sprintf("mcp_servers.%s.url=%q", serverKey, req.TuringMCPBridge.EndpointURL),
				"-c", fmt.Sprintf("mcp_servers.%s.bearer_token_env_var=%q", serverKey, codexBridgeTokenEnvVar),
			)
			if len(req.TuringMCPBridge.AllowedTools) > 0 {
				args = append(args, "-c", fmt.Sprintf("mcp_servers.%s.enabled_tools=%s", serverKey, formatTOMLStringArray(req.TuringMCPBridge.AllowedTools)))
			}
			envOverrides = map[string]string{codexBridgeTokenEnvVar: req.TuringMCPBridge.BearerToken}
		}

		if resuming {
			args = append(args, strings.TrimSpace(req.ExternalSessionID))
		}
		// Read prompt from stdin rather than argv.
		args = append(args, "-")

		state := &codexStreamState{streamedItems: make(map[string]bool)}
		return cliExecPlan{
			Args:          args,
			EnvOverrides:  envOverrides,
			StdinData:     []byte(buildCompositePrompt(req)),
			ParseLine:     state.parseLine,
			FallbackError: func() string { return state.lastError },
		}, nil
	})
}

func codexServerConfigKey(name string) string {
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return fmt.Sprintf("%q", name)
	}
	return name
}

func formatTOMLStringArray(items []string) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, item := range items {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q", item)
	}
	b.WriteByte(']')
	return b.String()
}

type codexStreamState struct {
	threadID      string
	streamedItems map[string]bool
	lastError     string
}

func (s *codexStreamState) parseLine(ctx context.Context, line []byte, emitter *eventEmitter, redactor *SecretRedactor) (bool, error) {
	var header struct {
		Type     string `json:"type"`
		ThreadID string `json:"thread_id"`
	}
	if err := json.Unmarshal(line, &header); err != nil {
		return false, fmt.Errorf("malformed codex jsonl line: %w", err)
	}
	if header.ThreadID != "" {
		s.threadID = header.ThreadID
	}

	switch header.Type {
	case "thread.started":
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeStatus,
			Code:              "thread_started",
			ExternalSessionID: s.threadID,
			Message:           "codex thread started",
		})
	case "turn.started":
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeStatus,
			Code:              "turn_started",
			ExternalSessionID: s.threadID,
			Message:           "codex turn started",
		})
	case "agent_message_delta":
		var ev struct {
			Delta string `json:"delta"`
			Item  struct {
				ID string `json:"id"`
			} `json:"item"`
		}
		_ = json.Unmarshal(line, &ev)
		if ev.Delta != "" {
			if ev.Item.ID != "" {
				s.streamedItems[ev.Item.ID] = true
			}
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              ev.Delta,
				ExternalSessionID: s.threadID,
			})
		}
	case "item.started", "item.updated", "item.completed":
		var ev struct {
			Delta string `json:"delta"`
			Item  struct {
				ID               string          `json:"id"`
				Type             string          `json:"type"`
				Text             string          `json:"text"`
				Delta            string          `json:"delta"`
				Content          json.RawMessage `json:"content"`
				Name             string          `json:"name"`
				Tool             string          `json:"tool"`
				Server           string          `json:"server"`
				Command          string          `json:"command"`
				Arguments        json.RawMessage `json:"arguments"`
				Result           json.RawMessage `json:"result"`
				Output           string          `json:"output"`
				AggregatedOutput string          `json:"aggregated_output"`
				Status           string          `json:"status"`
			} `json:"item"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed codex %s event: %w", header.Type, err)
		}
		switch header.Type {
		case "item.started":
			switch ev.Item.Type {
			case "mcp_tool_call", "command_execution", "tool_call":
				toolName := codexToolName(ev.Item.Server, ev.Item.Tool, ev.Item.Name, ev.Item.Command)
				argsJSON := redactor.RedactAndTruncate(extractJSONOrString(ev.Item.Arguments), MaxToolSummaryBytes)
				if argsJSON == "" && ev.Item.Command != "" {
					argsJSON = redactor.RedactAndTruncate(ev.Item.Command, MaxToolSummaryBytes)
				}
				emitter.Emit(ctx, RunEvent{
					Type:              EventTypeToolStart,
					ToolCallID:        ev.Item.ID,
					ToolName:          toolName,
					ToolArgsJSON:      argsJSON,
					ExternalSessionID: s.threadID,
				})
			}
		case "item.updated":
			if ev.Item.Type == "agent_message" || ev.Item.Type == "message" {
				delta := firstNonEmptyExact(ev.Item.Delta, ev.Delta)
				if delta != "" {
					if ev.Item.ID != "" {
						s.streamedItems[ev.Item.ID] = true
					}
					emitter.Emit(ctx, RunEvent{
						Type:              EventTypeDelta,
						Text:              delta,
						ExternalSessionID: s.threadID,
					})
				}
			}
		case "item.completed":
			switch ev.Item.Type {
			case "agent_message", "message":
				text := extractACPContentText(ev.Item.Content, ev.Item.Text)
				if text != "" && !s.streamedItems[ev.Item.ID] {
					emitter.Emit(ctx, RunEvent{
						Type:              EventTypeDelta,
						Text:              text,
						ExternalSessionID: s.threadID,
					})
				}
			case "mcp_tool_call", "command_execution", "tool_call":
				toolName := codexToolName(ev.Item.Server, ev.Item.Tool, ev.Item.Name, ev.Item.Command)
				summary := firstNonEmptyExact(
					extractJSONOrString(ev.Item.Result),
					ev.Item.AggregatedOutput,
					ev.Item.Output,
				)
				emitter.Emit(ctx, RunEvent{
					Type:              EventTypeToolResult,
					ToolCallID:        ev.Item.ID,
					ToolName:          toolName,
					ToolResultSummary: redactor.RedactAndTruncate(summary, MaxToolSummaryBytes),
					Code:              ev.Item.Status,
					ExternalSessionID: s.threadID,
				})
			}
		}
	case "turn.completed":
		var ev struct {
			Usage json.RawMessage `json:"usage"`
		}
		_ = json.Unmarshal(line, &ev)
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeCompleted,
			FinishReason:      "end_turn",
			ExternalSessionID: s.threadID,
			Usage:             parseReportedUsage(ev.Usage),
		})
		return true, nil
	case "turn.failed":
		var ev struct {
			Message string          `json:"message"`
			Error   json.RawMessage `json:"error"`
		}
		_ = json.Unmarshal(line, &ev)
		msg := extractCodexError(ev.Error, firstNonEmpty(ev.Message, s.lastError))
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeError,
			Code:              ErrCodeProcessFailed,
			Message:           redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
			ExternalSessionID: s.threadID,
		})
		return true, nil
	case "error":
		// Codex emits non-terminal "error" lines during retries and ahead of
		// "turn.failed"; record as status so a single run never emits multiple
		// terminal events.
		var ev struct {
			Message string          `json:"message"`
			Error   json.RawMessage `json:"error"`
		}
		_ = json.Unmarshal(line, &ev)
		msg := redactor.RedactAndTruncate(extractCodexError(ev.Error, ev.Message), MaxErrorMessageBytes)
		s.lastError = msg
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeStatus,
			Code:              "codex_error",
			Message:           msg,
			ExternalSessionID: s.threadID,
		})
	}
	return false, nil
}

func codexToolName(server, tool, name, command string) string {
	if server != "" && tool != "" {
		return server + "/" + tool
	}
	if n := firstNonEmpty(tool, name); n != "" {
		return n
	}
	if command != "" {
		return "command_execution"
	}
	return "tool"
}

func extractCodexError(raw json.RawMessage, fallback string) string {
	if len(raw) > 0 {
		var obj struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(raw, &obj); err == nil && strings.TrimSpace(obj.Message) != "" {
			return obj.Message
		}
		if s := extractJSONOrString(raw); s != "" {
			return s
		}
	}
	return firstNonEmpty(fallback, "codex turn failed")
}
