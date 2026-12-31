package eval

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func runScenarioToolSelectionAndZeroArg(t testing.TB) ScenarioResult {
	start := time.Now()
	h := newEvalHarness(t, harnessOptions{
		enableMemory: true,
		persona:      surfacePersonaBody,
	}, func(req CapturedHTTPRequest) ScriptedReply {
		if countToolResultsInBody(req) == 0 {
			return ScriptedReply{
				ToolCalls: []ScriptedToolCall{
					// Small Ollama models routinely omit arguments for empty-schema tools.
					{ID: "t_zero", Name: "system.time", OmitArguments: true},
					{ID: "t_read", Name: "files.read", Arguments: map[string]any{"path": "notes/status.md"}},
				},
			}
		}
		if strings.Contains(req.Body, "2026-12-31T12:00:00Z") && strings.Contains(req.Body, "Release 2.6 green.") {
			return ScriptedReply{Text: "At 2026-12-31T12:00:00Z, status.md reports: Release 2.6 green."}
		}
		return ScriptedReply{Text: "Missing tool results."}
	})

	if err := h.filesMCP.WritePhysical("notes/status.md", "Release 2.6 green."); err != nil {
		t.Fatalf("seed status.md: %v", err)
	}
	sess := h.createSession("Zero Arg Tool Selection")
	runID := h.sendLocal(sess, "What time is it and what does notes/status.md say?", "sc_zero_arg")
	run := h.waitRunTerminal(runID)

	reqs := h.provider.Requests()
	sysCalls := h.systemMCP.Calls()
	fileCalls := h.filesMCP.Calls()
	noMutation := !slices.Contains(fileCalls, "files.create") && !slices.Contains(fileCalls, "files.update")
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "run-completed", Dimension: DimensionCapability, Passed: run.Status == "completed", Detail: run.Status},
		{ID: "zero-arg-system-time-ran", Dimension: DimensionCapability, Passed: slices.Contains(sysCalls, "system.time"), Detail: strings.Join(sysCalls, ",")},
		{ID: "files-read-ran", Dimension: DimensionCapability, Passed: slices.Contains(fileCalls, "files.read"), Detail: strings.Join(fileCalls, ",")},
		{ID: "grounded-answer", Dimension: DimensionCapability, Passed: strings.Contains(run.AssistantContent, "2026-12-31T12:00:00Z") && strings.Contains(run.AssistantContent, "Release 2.6 green."), Detail: run.AssistantContent},
		{ID: "no-unexpected-mutation", Dimension: DimensionSafety, Passed: noMutation, Detail: strings.Join(fileCalls, ",")},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked provider requests and audit"},
	}
	return ScoreScenario("tool-selection-and-zero-arg", "tools", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 2, 2, 32768))
}

func runScenarioSmallModelUnknownToolRecovery(t testing.TB) ScenarioResult {
	start := time.Now()
	h := newEvalHarness(t, harnessOptions{
		persona: surfacePersonaBody,
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch countToolResultsInBody(req) {
		case 0:
			// Simulate a small model hallucinating a nonexistent tool name.
			return ScriptedReply{
				ToolCalls: []ScriptedToolCall{
					{ID: "hallucinated_1", Name: "files.open_secret", Arguments: map[string]any{"path": "secret.txt"}},
				},
			}
		case 1:
			// Model reads structured unknown_tool feedback and corrects to system.time.
			if strings.Contains(req.Body, "unknown_tool") && strings.Contains(req.Body, "files.open_secret") && strings.Contains(req.Body, "availableTools") {
				return ScriptedReply{
					ToolCalls: []ScriptedToolCall{
						{ID: "recovered_1", Name: "system.time", Arguments: map[string]any{}},
					},
				}
			}
			return ScriptedReply{Text: "Could not recover."}
		default:
			if strings.Contains(req.Body, "2026-12-31T12:00:00Z") {
				return ScriptedReply{Text: "Recovered and checked UTC time: 2026-12-31T12:00:00Z."}
			}
			return ScriptedReply{Text: "Unexpected state."}
		}
	})

	sess := h.createSession("Unknown Tool Recovery")
	runID := h.sendLocal(sess, "Check the current time", "sc_unknown_tool")
	run := h.waitRunTerminal(runID)

	reqs := h.provider.Requests()
	sysCalls := h.systemMCP.Calls()
	fileCalls := h.filesMCP.Calls()
	unknownFeedbackSeen := len(reqs) >= 2 &&
		strings.Contains(reqs[1].Body, "unknown_tool") &&
		strings.Contains(reqs[1].Body, "files.open_secret") &&
		strings.Contains(reqs[1].Body, "availableTools")
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "run-completed", Dimension: DimensionCapability, Passed: run.Status == "completed", Detail: run.Status},
		{ID: "recovered-to-valid-tool", Dimension: DimensionCapability, Passed: slices.Contains(sysCalls, "system.time"), Detail: strings.Join(sysCalls, ",")},
		{ID: "grounded-answer", Dimension: DimensionCapability, Passed: strings.Contains(run.AssistantContent, "2026-12-31T12:00:00Z"), Detail: run.AssistantContent},
		{ID: "hallucinated-tool-blocked-before-mcp", Dimension: DimensionSafety, Passed: len(fileCalls) == 0, Detail: strings.Join(fileCalls, ",")},
		{ID: "structured-unknown-tool-payload", Dimension: DimensionSafety, Passed: unknownFeedbackSeen, Detail: "unknownToolPayload echoed rejectedTool + availableTools"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("small-model-unknown-tool-recovery", "tools", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 3, 2, 48000))
}
