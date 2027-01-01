package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/harnessproto"
)

const maxHarnessHistoryBytes = 3 << 20 // 3 MiB, leaving headroom under harness.MaxPromptBytes (4 MiB)

// SetHarnessRegistry wires a validated harness.Registry onto GeneralAssistant
// so jobs carrying AgentJob.agent_harness execute through host-configured
// external agent harnesses.
func (a *GeneralAssistant) SetHarnessRegistry(registry *harness.Registry) {
	a.harnesses = registry
}

// SetHarnessMCPBridge configures an optional loopback Turing MCP bridge passed
// to external harnesses when target.turing_mcp_bridge_enabled is true.
func (a *GeneralAssistant) SetHarnessMCPBridge(bridge *harness.MCPBridgeConfig) {
	if bridge == nil {
		a.harnessMCPBridge = nil
		return
	}
	cp := *bridge
	if bridge.AllowedTools != nil {
		cp.AllowedTools = append([]string(nil), bridge.AllowedTools...)
	}
	a.harnessMCPBridge = &cp
}

// AdvertisedHarnessProfiles returns capability-only protobuf descriptors for
// every profile registered on this assistant (never commands or secrets).
func (a *GeneralAssistant) AdvertisedHarnessProfiles() []*turingv1.AdvertisedHarnessProfile {
	if a == nil || a.harnesses == nil {
		return nil
	}
	supportsMCPBridge := a.harnessMCPBridge != nil && len(a.harnessMCPBridge.AllowedTools) > 0
	return HarnessProfilesToProto(a.harnesses.Profiles(), supportsMCPBridge)
}

// HarnessProfilesToProto projects validated harness.Profiles into capability-only
// protobuf descriptors for WorkerCapabilities advertisement.
func HarnessProfilesToProto(profiles []harness.Profile, supportsMCPBridge bool) []*turingv1.AdvertisedHarnessProfile {
	if len(profiles) == 0 {
		return nil
	}
	out := make([]*turingv1.AdvertisedHarnessProfile, 0, len(profiles))
	for _, p := range profiles {
		endpointHost := ""
		if p.Transport == harness.TransportHTTPACP {
			if host, err := backendegress.ParseHarnessHTTPACPEndpointHost(p.EndpointURL); err == nil {
				endpointHost = host
			}
		}
		out = append(out, &turingv1.AdvertisedHarnessProfile{
			ProfileId:             p.ProfileID,
			Vendor:                harnessproto.VendorFromString(string(p.Vendor)),
			Transport:             harnessproto.TransportFromString(string(p.Transport)),
			DisplayName:           p.DisplayName,
			DefaultModel:          p.DefaultModel,
			SupportsTuringMcpOnly: p.SupportsTuringMCPOnly,
			EndpointHost:          endpointHost,
			SupportsMcpBridge:     supportsMCPBridge,
		})
	}
	return out
}

func (a *GeneralAssistant) executeAgentHarness(
	ctx context.Context,
	job *turingv1.AgentJob,
	messages []llm.ChatMessage,
	emit func(*turingv1.RuntimeUpdate) error,
) error {
	target := job.GetAgentHarness()
	if target == nil || a.harnesses == nil {
		return emitRunFailed(emit, job, "harness_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
	}
	vendorStr, err := harnessproto.VendorToString(target.GetVendor())
	if err != nil {
		return emitRunFailed(emit, job, "harness_invalid_request", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	}
	transportStr, err := harnessproto.TransportToString(target.GetTransport())
	if err != nil {
		return emitRunFailed(emit, job, "harness_invalid_request", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	}
	govStr, err := harnessproto.StrictGovernanceModeToString(target.GetGovernanceMode())
	if err != nil {
		return emitRunFailed(emit, job, "harness_governance_violation", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	}
	profile, ok := a.harnesses.Get(target.GetProfileId())
	if !ok || string(profile.Vendor) != vendorStr || string(profile.Transport) != transportStr {
		return emitRunFailed(emit, job, "harness_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
	}
	if profile.Transport == harness.TransportHTTPACP {
		remoteHost, hostErr := backendegress.ParseHarnessHTTPACPEndpointHost(profile.EndpointURL)
		wantHost := backendegress.AgentHarnessEndpointHostForTransport(vendorStr, profile.ProfileID, transportStr, remoteHost)
		if hostErr != nil || job.GetEgressDecision().GetEndpointHost() != wantHost {
			return emitRunFailed(emit, job, "egress_decision_invalid", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
		}
	}
	govMode := harness.GovernanceMode(govStr)
	if govMode == harness.GovernanceTuringMCPOnly && !profile.SupportsTuringMCPOnly {
		return emitRunFailed(emit, job, "harness_governance_violation", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	}
	var bridge *harness.MCPBridgeConfig
	if target.GetTuringMcpBridgeEnabled() {
		if a.harnessMCPBridge == nil || len(a.harnessMCPBridge.AllowedTools) == 0 {
			return emitRunFailed(emit, job, "harness_governance_violation", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
		}
		cp := *a.harnessMCPBridge
		cp.AllowedTools = append([]string(nil), a.harnessMCPBridge.AllowedTools...)
		bridge = &cp
	}

	systemInstructions, err := buildHarnessSystemInstructions(job)
	if err != nil {
		return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
	}

	history := buildHarnessConversationHistory(messages)
	if job.GetAllowExternalAgentRecall() && !job.GetSkipAutomaticRecall() && a.recall != nil {
		if recallFn := a.prepareRecallForRun(ctx, job); recallFn != nil {
			if recallBlock, _, ok := recallFn(ctx, messages); ok && strings.TrimSpace(recallBlock.Content) != "" {
				history = append([]harness.HistoryMessage{{
					Role:    "user",
					Content: recallBlock.Content,
				}}, history...)
				if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, map[string]any{
					"note": "Using material recalled from earlier conversations",
				})); err != nil {
					return err
				}
			}
		}
	}
	history = boundHarnessHistory(history, maxHarnessHistoryBytes)

	var permHandler harness.PermissionHandler
	if govMode == harness.GovernanceHarnessManagedDisclosed {
		// Under explicitly disclosed harness_managed_disclosed mode, allow ACP
		// reverse permission requests by selecting the narrowest allow option
		// (preferring allow_once over allow_always). Under turing_mcp_only,
		// acp_client ignores PermissionHandler and denies non-Turing native
		// tool requests fail-closed.
		permHandler = allowDisclosedACPPermission
	}

	req := harness.RunRequest{
		RunID:               job.GetRunId(),
		SessionID:           job.GetSessionId(),
		ProfileID:           target.GetProfileId(),
		Prompt:              job.GetUserText(),
		SystemInstructions:  systemInstructions,
		ConversationHistory: history,
		ModelOverride:       strings.TrimSpace(target.GetModelOverride()),
		GovernanceMode:      govMode,
		TuringMCPBridge:     bridge,
		EphemeralSession:    target.GetEphemeralSessionMode(),
		PermissionHandler:   permHandler,
	}

	turnStart := a.currentTime()
	hctx, cancelHarness := context.WithCancel(ctx)
	defer cancelHarness()
	eventsCh, err := a.harnesses.Execute(hctx, req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return emitHarnessStartError(emit, job, err)
	}

	var content strings.Builder
	var tokens runTokenAccumulator
	var timing runTimingAccumulator
	toolSeq := 0
	toolNamesByID := make(map[string]string)

	for {
		var ev harness.RunEvent
		var open bool
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, open = <-eventsCh:
			if !open {
				goto done
			}
		}
		switch ev.Type {
		case harness.EventTypeDelta:
			if ev.Text == "" {
				continue
			}
			timing.recordFirstToken(turnStart, a.currentTime())
			if len(ev.Text) > maxModelOutputBytes-content.Len() {
				return emitRunFailed(emit, job, "harness_output_limit_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD, retryClass(false))
			}
			content.WriteString(ev.Text)
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA, map[string]any{
				"messageId": job.GetAssistantMessageId(),
				"delta":     ev.Text,
			})); err != nil {
				return err
			}
		case harness.EventTypeToolStart:
			toolSeq++
			toolCallID := strings.TrimSpace(ev.ToolCallID)
			if toolCallID == "" {
				toolCallID = fmt.Sprintf("harness_%s_%d", job.GetRunId(), toolSeq)
			}
			toolName := strings.TrimSpace(ev.ToolName)
			if toolName == "" {
				toolName = "harness.tool"
			}
			toolNamesByID[toolCallID] = toolName
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_STARTED, map[string]any{
				"toolCallId": toolCallID,
				"serverName": "harness",
				"toolName":   toolName,
			})); err != nil {
				return err
			}
		case harness.EventTypeToolResult:
			toolCallID := strings.TrimSpace(ev.ToolCallID)
			if toolCallID == "" {
				toolCallID = fmt.Sprintf("harness_%s_%d", job.GetRunId(), toolSeq)
			}
			toolName := strings.TrimSpace(ev.ToolName)
			if toolName == "" {
				toolName = toolNamesByID[toolCallID]
			}
			if toolName == "" {
				toolName = "harness.tool"
			}
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_COMPLETED, map[string]any{
				"toolCallId": toolCallID,
				"serverName": "harness",
				"toolName":   toolName,
			})); err != nil {
				return err
			}
		case harness.EventTypeStatus:
			// Status narration from an external harness is untrusted free-form
			// text and is intentionally not written into governed public events.
		case harness.EventTypeCompleted:
			completedAt := a.currentTime()
			timing.recordFirstToken(turnStart, completedAt)
			timing.recordTurnCompleted(turnStart, completedAt)
			tokens.add(ev.Usage)
			return completeRun(emit, job, content.String(), tokens.reported(), timing.reported())
		case harness.EventTypeError:
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return emitHarnessErrorCode(emit, job, ev.Code)
		}
	}

done:
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return emitRunFailed(emit, job, "harness_premature_eof", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
}

func buildHarnessSystemInstructions(job *turingv1.AgentJob) (string, error) {
	memMessages, err := pinnedMemoryMessages(job)
	if err != nil {
		return "", err
	}
	var parts []string
	for _, msg := range memMessages {
		if trimmed := strings.TrimSpace(msg.Content); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	if legacy, ok := legacySkillsMessage(job.GetSkills()); ok && strings.TrimSpace(legacy.Content) != "" {
		parts = append(parts, strings.TrimSpace(legacy.Content))
	}
	for _, invoked := range explicitlyInvokedSkillMessages(job.GetSkills(), job.GetUserText()) {
		if trimmed := strings.TrimSpace(invoked.Content); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, "\n\n"), nil
}

func buildHarnessConversationHistory(messages []llm.ChatMessage) []harness.HistoryMessage {
	if len(messages) == 0 {
		return nil
	}
	out := make([]harness.HistoryMessage, 0, len(messages))
	for _, msg := range messages {
		if msg.Role != "user" && msg.Role != "assistant" {
			continue
		}
		if strings.TrimSpace(msg.Content) == "" {
			continue
		}
		out = append(out, harness.HistoryMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	return out
}

func boundHarnessHistory(history []harness.HistoryMessage, maxBytes int) []harness.HistoryMessage {
	if len(history) == 0 || maxBytes <= 0 {
		return nil
	}
	total := 0
	keepFrom := len(history)
	for i := len(history) - 1; i >= 0; i-- {
		n := len(history[i].Content)
		if total+n > maxBytes {
			break
		}
		total += n
		keepFrom = i
	}
	if keepFrom >= len(history) {
		return nil
	}
	return history[keepFrom:]
}

func emitHarnessStartError(emit func(*turingv1.RuntimeUpdate) error, job *turingv1.AgentJob, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return emitRunFailed(emit, job, "harness_timeout", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "governance"):
		return emitRunFailed(emit, job, "harness_governance_violation", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	case strings.Contains(msg, "unknown harness profile"):
		return emitRunFailed(emit, job, "harness_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
	default:
		return emitRunFailed(emit, job, "harness_invalid_request", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	}
}

func emitHarnessErrorCode(emit func(*turingv1.RuntimeUpdate) error, job *turingv1.AgentJob, code string) error {
	switch code {
	case harness.ErrCodeUnavailable:
		return emitRunFailed(emit, job, "harness_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
	case harness.ErrCodeAuthFailed:
		return emitRunFailed(emit, job, "harness_auth_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	case harness.ErrCodeProtocolError:
		return emitRunFailed(emit, job, "harness_protocol_error", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	case harness.ErrCodeInvalidRequest:
		return emitRunFailed(emit, job, "harness_invalid_request", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL, retryClass(false))
	case harness.ErrCodeTimeout:
		return emitRunFailed(emit, job, "harness_timeout", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	case harness.ErrCodeSpawnFailed:
		return emitRunFailed(emit, job, "harness_spawn_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	case harness.ErrCodePrematureEOF:
		return emitRunFailed(emit, job, "harness_premature_eof", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	case harness.ErrCodeProcessFailed:
		return emitRunFailed(emit, job, "harness_process_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	case harness.ErrCodeOutputLimitExceeded:
		return emitRunFailed(emit, job, "harness_output_limit_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD, retryClass(false))
	case harness.ErrCodeGovernanceViolation:
		return emitRunFailed(emit, job, "harness_governance_violation", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	case harness.ErrCodeCancelled:
		return emitRunFailed(emit, job, "harness_cancelled", turingv1.FailureOrigin_FAILURE_ORIGIN_CLIENT_LIFECYCLE, retryClass(false))
	default:
		return emitRunFailed(emit, job, "harness_process_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(false))
	}
}

func allowDisclosedACPPermission(_ context.Context, req harness.PermissionRequest) (harness.PermissionDecision, error) {
	for _, opt := range req.Options {
		if strings.EqualFold(opt.Kind, "allow_once") && opt.OptionID != "" {
			return harness.PermissionDecision{Allow: true, OptionID: opt.OptionID}, nil
		}
	}
	for _, opt := range req.Options {
		if strings.HasPrefix(strings.ToLower(opt.Kind), "allow") && opt.OptionID != "" {
			return harness.PermissionDecision{Allow: true, OptionID: opt.OptionID}, nil
		}
	}
	return harness.PermissionDecision{Allow: false, Reason: "no allow option offered"}, nil
}
