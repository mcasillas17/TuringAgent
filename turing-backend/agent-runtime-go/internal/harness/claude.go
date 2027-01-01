package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

// ClaudeAdapter executes turns against Anthropic's Claude Code CLI
// (TransportCLIExec) or an ACP-enabled Claude bridge (TransportACPStdio /
// TransportHTTPACP).
type ClaudeAdapter struct {
	opts ClientOptions
	acp  *ACPClient
}

var _ Executor = (*ClaudeAdapter)(nil)

// NewClaudeAdapter creates a ClaudeAdapter sharing opts.
func NewClaudeAdapter(opts ClientOptions) *ClaudeAdapter {
	return &ClaudeAdapter{
		opts: opts,
		acp:  NewACPClient(opts),
	}
}

// Execute runs a Claude Code turn under the profile's configured transport.
func (a *ClaudeAdapter) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	if profile.Vendor != VendorClaude {
		return nil, fmt.Errorf("ClaudeAdapter requires vendor %q, got %q", VendorClaude, profile.Vendor)
	}
	switch profile.Transport {
	case TransportACPStdio, TransportHTTPACP:
		return a.acp.Execute(ctx, profile, req)
	case TransportCLIExec:
		return a.executeCLI(ctx, profile, req)
	default:
		return nil, fmt.Errorf("ClaudeAdapter does not support transport %q", profile.Transport)
	}
}

func (a *ClaudeAdapter) executeCLI(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	return runCLIExec(ctx, a.opts, profile, req, func(cfgDir string) (cliExecPlan, error) {
		mode, err := NormalizeGovernanceMode(req.GovernanceMode)
		if err != nil {
			return cliExecPlan{}, err
		}
		args := make([]string, 0, len(profile.FixedArgs)+16)
		args = append(args, profile.FixedArgs...)
		args = append(args, "--print", "--output-format", "stream-json", "--verbose", "--include-partial-messages")

		if req.EphemeralSession {
			args = append(args, "--no-session-persistence")
		} else if sid := strings.TrimSpace(req.ExternalSessionID); sid != "" {
			args = append(args, "--resume", sid)
		}
		if model := req.EffectiveModel(profile); model != "" {
			args = append(args, "--model", model)
		}

		if mode == GovernanceTuringMCPOnly {
			// Disable Claude's built-in host tools and slash commands, and
			// isolate MCP config strictly to Turing's ephemeral loopback MCP
			// bridge config file.
			args = append(args, "--tools", "", "--strict-mcp-config", "--disable-slash-commands")
			if req.TuringMCPBridge != nil {
				cfgPath, err := writeStandardMCPConfigJSON(cfgDir, req.TuringMCPBridge)
				if err != nil {
					return cliExecPlan{}, err
				}
				args = append(args, "--mcp-config", cfgPath)
				// Allow Turing's scoped MCP server prefix without rewriting
				// individual dotted tool names; Turing's loopback MCP server
				// itself enforces exact AllowedTools and approval policy.
				args = append(args, "--allowedTools", "mcp__"+req.TuringMCPBridge.NormalizedServerName())
			}
		} else if req.TuringMCPBridge != nil {
			cfgPath, err := writeStandardMCPConfigJSON(cfgDir, req.TuringMCPBridge)
			if err != nil {
				return cliExecPlan{}, err
			}
			args = append(args, "--mcp-config", cfgPath)
		}

		state := &claudeStreamState{}
		return cliExecPlan{
			Args:      args,
			StdinData: []byte(buildCompositePrompt(req)),
			ParseLine: state.parseLine,
		}, nil
	})
}

type claudeStreamState struct {
	sessionID       string
	streamedInMsg   bool
	emittedAnyDelta bool
	lastReportedUse *llm.TokenUsage
}

func (s *claudeStreamState) parseLine(ctx context.Context, line []byte, emitter *eventEmitter, redactor *SecretRedactor) (bool, error) {
	return s.parseLineDepth(ctx, line, emitter, redactor, 0)
}

func (s *claudeStreamState) parseLineDepth(ctx context.Context, line []byte, emitter *eventEmitter, redactor *SecretRedactor, depth int) (bool, error) {
	// Decode envelope type first so unknown/newer CLI event types with
	// unexpected shapes never abort the run.
	var header struct {
		Type      string `json:"type"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(line, &header); err != nil {
		return false, fmt.Errorf("malformed claude stream-json line: %w", err)
	}
	if header.SessionID != "" {
		s.sessionID = header.SessionID
	}

	switch header.Type {
	case "system":
		var ev struct {
			Subtype string `json:"subtype"`
		}
		_ = json.Unmarshal(line, &ev)
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeStatus,
			Code:              ev.Subtype,
			ExternalSessionID: s.sessionID,
			Message:           firstNonEmpty(ev.Subtype, "system"),
		})
	case "stream_event":
		var ev struct {
			Event json.RawMessage `json:"event"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed claude stream_event: %w", err)
		}
		if depth == 0 && len(bytes.TrimSpace(ev.Event)) > 0 {
			return s.parseLineDepth(ctx, ev.Event, emitter, redactor, depth+1)
		}
	case "content_block_delta":
		var ev struct {
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed claude content_block_delta: %w", err)
		}
		if ev.Delta.Text != "" {
			s.streamedInMsg = true
			s.emittedAnyDelta = true
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              ev.Delta.Text,
				ExternalSessionID: s.sessionID,
			})
		}
	case "message_start", "message_delta":
		var ev struct {
			Usage   json.RawMessage `json:"usage"`
			Message struct {
				Usage json.RawMessage `json:"usage"`
			} `json:"message"`
		}
		_ = json.Unmarshal(line, &ev)
		if u := parseReportedUsage(ev.Usage); u.Reported() {
			s.lastReportedUse = u
		} else if u := parseReportedUsage(ev.Message.Usage); u.Reported() {
			s.lastReportedUse = u
		}
	case "assistant":
		var ev struct {
			Message struct {
				Content json.RawMessage `json:"content"`
				Usage   json.RawMessage `json:"usage"`
			} `json:"message"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed claude assistant event: %w", err)
		}
		if u := parseReportedUsage(ev.Message.Usage); u.Reported() {
			s.lastReportedUse = u
		}
		s.handleAssistantContent(ctx, ev.Message.Content, emitter, redactor)
		s.streamedInMsg = false
	case "user":
		var ev struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		_ = json.Unmarshal(line, &ev)
		trimmedContent := bytes.TrimSpace(ev.Message.Content)
		if len(trimmedContent) > 0 && trimmedContent[0] == '[' {
			var blocks []struct {
				Type      string          `json:"type"`
				ToolUseID string          `json:"tool_use_id"`
				Content   json.RawMessage `json:"content"`
			}
			if err := json.Unmarshal(trimmedContent, &blocks); err == nil {
				for _, block := range blocks {
					if block.Type == "tool_result" {
						summary := redactor.RedactAndTruncate(extractACPContentText(block.Content, extractJSONOrString(block.Content)), MaxToolSummaryBytes)
						emitter.Emit(ctx, RunEvent{
							Type:              EventTypeToolResult,
							ToolCallID:        block.ToolUseID,
							ToolResultSummary: summary,
							ExternalSessionID: s.sessionID,
						})
					}
				}
			}
		}
	case "result":
		var ev struct {
			Subtype string          `json:"subtype"`
			IsError bool            `json:"is_error"`
			Result  string          `json:"result"`
			Error   string          `json:"error"`
			Usage   json.RawMessage `json:"usage"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			return false, fmt.Errorf("malformed claude result event: %w", err)
		}
		usage := parseReportedUsage(ev.Usage)
		if !usage.Reported() {
			usage = s.lastReportedUse
		}
		if ev.IsError || strings.HasPrefix(strings.ToLower(ev.Subtype), "error") {
			errMsg := firstNonEmpty(ev.Result, ev.Error, "claude execution failed")
			emitter.EmitTerminal(RunEvent{
				Type:              EventTypeError,
				Code:              ErrCodeProcessFailed,
				Message:           redactor.RedactAndTruncate(errMsg, MaxErrorMessageBytes),
				ExternalSessionID: s.sessionID,
			})
			return true, nil
		}
		if ev.Result != "" && !s.emittedAnyDelta {
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              ev.Result,
				ExternalSessionID: s.sessionID,
			})
		}
		finishReason := firstNonEmpty(ev.Subtype, "end_turn")
		if finishReason == "success" {
			finishReason = "end_turn"
		}
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeCompleted,
			FinishReason:      finishReason,
			ExternalSessionID: s.sessionID,
			Usage:             usage,
		})
		return true, nil
	case "error":
		var ev struct {
			Error  string `json:"error"`
			Result string `json:"result"`
		}
		_ = json.Unmarshal(line, &ev)
		errMsg := firstNonEmpty(ev.Error, ev.Result, "claude error event")
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeError,
			Code:              ErrCodeProcessFailed,
			Message:           redactor.RedactAndTruncate(errMsg, MaxErrorMessageBytes),
			ExternalSessionID: s.sessionID,
		})
		return true, nil
	}
	return false, nil
}

func (s *claudeStreamState) handleAssistantContent(ctx context.Context, rawContent json.RawMessage, emitter *eventEmitter, redactor *SecretRedactor) {
	trimmed := bytes.TrimSpace(rawContent)
	if len(trimmed) == 0 {
		return
	}
	// Support string content form permitted by Anthropic SDK types.
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err == nil && text != "" && !s.streamedInMsg {
			s.emittedAnyDelta = true
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              text,
				ExternalSessionID: s.sessionID,
			})
		}
		return
	}
	if trimmed[0] != '[' {
		return
	}
	var blocks []struct {
		Type  string          `json:"type"`
		Text  string          `json:"text"`
		ID    string          `json:"id"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	}
	if err := json.Unmarshal(trimmed, &blocks); err != nil {
		return
	}
	for _, block := range blocks {
		switch block.Type {
		case "text":
			if block.Text != "" && !s.streamedInMsg {
				s.emittedAnyDelta = true
				emitter.Emit(ctx, RunEvent{
					Type:              EventTypeDelta,
					Text:              block.Text,
					ExternalSessionID: s.sessionID,
				})
			}
		case "tool_use":
			argsJSON := redactor.RedactAndTruncate(extractJSONOrString(block.Input), MaxToolSummaryBytes)
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeToolStart,
				ToolCallID:        block.ID,
				ToolName:          block.Name,
				ToolArgsJSON:      argsJSON,
				ExternalSessionID: s.sessionID,
			})
		}
	}
}
