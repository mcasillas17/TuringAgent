package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestAgentHarnessHelperProcess(t *testing.T) {
	mode := os.Getenv("HARNESS_TEST_HELPER_MODE")
	if mode == "" {
		return
	}
	defer os.Exit(0)

	// Read prompt from stdin (claude cli_exec passes composite prompt on stdin).
	promptBytes, _ := io.ReadAll(os.Stdin)
	prompt := strings.TrimSpace(string(promptBytes))

	switch mode {
	case "claude_stream":
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(map[string]any{
			"type": "assistant",
			"message": map[string]any{
				"content": []any{
					map[string]any{"type": "text", "text": "Hello from harness! "},
					map[string]any{"type": "tool_use", "id": "tc_h1", "name": "harness.read_file", "input": map[string]any{"path": "README.md"}},
				},
			},
		})
		_ = enc.Encode(map[string]any{
			"type": "user",
			"message": map[string]any{
				"content": []any{
					map[string]any{"type": "tool_result", "tool_use_id": "tc_h1", "content": "ok"},
				},
			},
		})
		_ = enc.Encode(map[string]any{
			"type": "assistant",
			"message": map[string]any{
				"content": []any{
					map[string]any{"type": "text", "text": "Echo: " + prompt},
				},
			},
		})
		_ = enc.Encode(map[string]any{
			"type":        "result",
			"subtype":     "success",
			"session_id":  "ext-sess-1",
			"stop_reason": "end_turn",
			"usage": map[string]any{
				"input_tokens":  42,
				"output_tokens": 17,
			},
		})
	case "claude_hang":
		_, _ = fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"content":[{"type":"text","text":"starting..."}]}}`)
		_ = os.Stdout.Sync()
		time.Sleep(30 * time.Second)
	}
}

func validHarnessJob(t *testing.T, gov turingv1.AgentHarnessGovernanceMode) *turingv1.AgentJob {
	t.Helper()
	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	govStr := backendegress.HarnessGovernanceTuringMCPOnly
	cats := []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	}
	if gov == turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED {
		govStr = backendegress.HarnessGovernanceHarnessManagedDisclosed
	}
	job := &turingv1.AgentJob{
		JobId:               "job_h1",
		RunId:               "run_h1",
		SessionId:           "sess_h1",
		UserMessageId:       "msg_u1",
		AssistantMessageId:  "msg_a1",
		AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		TraceId:             "trace_h1",
		ModelProvider:       turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:               "claude-sonnet-4-5",
		UserText:            "say hi",
		SkipAutomaticRecall: true,
		AgentHarness: &turingv1.AgentHarnessTarget{
			HarnessId:              "harness_1",
			DisplayName:            "Claude Code",
			Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
			Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
			ProfileId:              "claude-local",
			ModelOverride:          "claude-sonnet-4-5",
			GovernanceMode:         gov,
			TuringMcpBridgeEnabled: true,
			EphemeralSessionMode:   true,
		},
		EgressDecision: &turingv1.RunEgressDecision{
			DecisionId:                   "egress_h1",
			Version:                      int32(backendegress.DecisionVersion),
			Provider:                     turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:                        "claude-sonnet-4-5",
			Endpoint:                     "",
			EndpointHost:                 backendegress.AgentHarnessEndpointHost(backendegress.HarnessVendorClaude, "claude-local"),
			DataCategories:               cats,
			ConsentGrantedAt:             timestamppb.Now(),
			ChallengeFingerprint:         "fp-h1",
			SkillSnapshotFingerprint:     skillFP,
			RequestDigest:                "digest-h1",
			AgentHarnessId:               "harness_1",
			AgentHarnessVendor:           backendegress.HarnessVendorClaude,
			AgentHarnessTransport:        backendegress.HarnessTransportCLIExec,
			AgentHarnessProfileId:        "claude-local",
			AgentHarnessGovernanceMode:   govStr,
			AgentHarnessMcpBridgeEnabled: true,
			AgentHarnessEphemeralSession: true,
		},
	}
	bindRuntimeMemory(job)
	return job
}

func TestValidateEgressDecisionShapeForAgentHarnessFailClosed(t *testing.T) {
	okJob := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	if err := validateEgressDecisionShape(okJob); err != nil {
		t.Fatalf("valid harness job rejected: %v", err)
	}

	okDisclosed := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED)
	if err := validateEgressDecisionShape(okDisclosed); err != nil {
		t.Fatalf("valid disclosed harness job rejected: %v", err)
	}

	// Missing egress decision MUST fail closed.
	noConsent := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	noConsent.EgressDecision = nil
	if err := validateEgressDecisionShape(noConsent); err == nil {
		t.Fatal("expected harness job without egress decision to fail closed")
	}

	// Mismatched profile_id MUST fail closed.
	mismatchProfile := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	mismatchProfile.EgressDecision.AgentHarnessProfileId = "other-profile"
	if err := validateEgressDecisionShape(mismatchProfile); err == nil {
		t.Fatal("expected mismatched profile_id to fail closed")
	}

	// Mismatched ephemeral_session_mode MUST fail closed.
	mismatchEphemeral := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	mismatchEphemeral.EgressDecision.AgentHarnessEphemeralSession = false
	if err := validateEgressDecisionShape(mismatchEphemeral); err == nil {
		t.Fatal("expected mismatched ephemeral_session_mode to fail closed")
	}

	// Mismatched turing_mcp_bridge_enabled MUST fail closed.
	mismatchBridge := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	mismatchBridge.EgressDecision.AgentHarnessMcpBridgeEnabled = false
	if err := validateEgressDecisionShape(mismatchBridge); err == nil {
		t.Fatal("expected mismatched turing_mcp_bridge_enabled to fail closed")
	}

	// Mismatched transport MUST fail closed.
	mismatchTransport := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	mismatchTransport.EgressDecision.AgentHarnessTransport = backendegress.HarnessTransportACPStdio
	if err := validateEgressDecisionShape(mismatchTransport); err == nil {
		t.Fatal("expected mismatched transport to fail closed")
	}

	// Local-only pinned persona without explicit override MUST fail closed (MEM-017).
	localOnlyMem := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	localOnlyMem.PinnedPersona = &turingv1.PinnedPersonaSnapshot{
		PersonaId:   "persona.md",
		DisplayName: "Persona",
		Body:        "TOP SECRET LOCAL PERSONA",
		ContentHash: "hash1",
		Withheld:    false,
		Sensitivity: turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY,
	}
	localOnlyMem.EgressDecision.MemoryProfileApplicable = true
	localOnlyMem.EgressDecision.DataCategories = append(localOnlyMem.EgressDecision.DataCategories,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE)
	bindRuntimeMemory(localOnlyMem)
	if err := validateEgressDecisionShape(localOnlyMem); err == nil {
		t.Fatal("expected local_only pinned persona without override to fail closed")
	}

	// Harness + ExternalAgent together MUST fail closed.
	both := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
	both.ExternalAgent = &turingv1.ExternalAgentTarget{AgentId: "ext_1"}
	if err := validateEgressDecisionShape(both); err == nil {
		t.Fatal("expected job with both external_agent and agent_harness to fail closed")
	}
}

type staticMessageClient struct {
	messages []llm.ChatMessage
}

func (s staticMessageClient) FetchMessages(context.Context, string, string) ([]llm.ChatMessage, error) {
	return s.messages, nil
}

func TestGeneralAssistantExecutesAgentHarnessStreamingToolEventsAndCancel(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("streams deltas, tool events, and reported token usage", func(t *testing.T) {
		t.Setenv("HARNESS_TEST_HELPER_MODE", "claude_stream")
		reg, err := harness.NewRegistry([]harness.Profile{{
			ProfileID:             "claude-local",
			Vendor:                harness.VendorClaude,
			DisplayName:           "Claude Code",
			Transport:             harness.TransportCLIExec,
			Command:               exe,
			FixedArgs:             []string{"-test.run=^TestAgentHarnessHelperProcess$", "--"},
			AllowedEnvVars:        []string{"HARNESS_TEST_HELPER_MODE"},
			SupportsTuringMCPOnly: true,
		}})
		if err != nil {
			t.Fatal(err)
		}

		assistant := NewGeneralAssistant(nil, staticMessageClient{messages: []llm.ChatMessage{
			{Role: "user", Content: "prior question"},
			{Role: "assistant", Content: "prior answer"},
		}}, nil)
		assistant.SetHarnessRegistry(reg)
		if adv := assistant.AdvertisedHarnessProfiles(); len(adv) != 1 || adv[0].GetSupportsMcpBridge() {
			t.Fatalf("AdvertisedHarnessProfiles without bridge = %+v, want SupportsMcpBridge=false", adv)
		}
		assistant.SetHarnessMCPBridge(&harness.MCPBridgeConfig{
			EndpointURL:  "http://127.0.0.1:3002/mcp",
			BearerToken:  "test-bridge-token",
			ServerName:   "turing",
			AllowedTools: []string{"turing.memory.search"},
		})
		if adv := assistant.AdvertisedHarnessProfiles(); len(adv) != 1 || !adv[0].GetSupportsMcpBridge() {
			t.Fatalf("AdvertisedHarnessProfiles with bridge = %+v, want SupportsMcpBridge=true", adv)
		}

		job := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
		var deltas strings.Builder
		var toolStarted, toolCompleted bool
		var completed *turingv1.RuntimeRunCompleted

		err = assistant.Execute(context.Background(), job, func(update *turingv1.RuntimeUpdate) error {
			if ev := update.GetEvent(); ev != nil {
				switch ev.GetType() {
				case turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA:
					deltas.WriteString(ev.GetPayload().GetFields()["delta"].GetStringValue())
				case turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_STARTED:
					if ev.GetPayload().GetFields()["serverName"].GetStringValue() == "harness" {
						toolStarted = true
					}
				case turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_COMPLETED:
					if ev.GetPayload().GetFields()["serverName"].GetStringValue() == "harness" {
						toolCompleted = true
					}
				}
			}
			if rc := update.GetRunCompleted(); rc != nil {
				completed = rc
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if completed == nil {
			t.Fatal("expected RuntimeRunCompleted")
		}
		if !toolStarted || !toolCompleted {
			t.Fatalf("expected harness tool start & completed events, got started=%v completed=%v", toolStarted, toolCompleted)
		}
		if !strings.Contains(completed.GetContent(), "Hello from harness!") || !strings.Contains(completed.GetContent(), "say hi") {
			t.Fatalf("unexpected content: %q", completed.GetContent())
		}
		if completed.GetTokenUsage() == nil || completed.GetTokenUsage().GetInputTokens() != 42 || completed.GetTokenUsage().GetOutputTokens() != 17 {
			t.Fatalf("unexpected reported token usage: %+v", completed.GetTokenUsage())
		}
	})

	t.Run("cancels subprocess cleanly on context cancellation", func(t *testing.T) {
		t.Setenv("HARNESS_TEST_HELPER_MODE", "claude_hang")
		reg, err := harness.NewRegistry([]harness.Profile{{
			ProfileID:             "claude-local",
			Vendor:                harness.VendorClaude,
			DisplayName:           "Claude Code",
			Transport:             harness.TransportCLIExec,
			Command:               exe,
			FixedArgs:             []string{"-test.run=^TestAgentHarnessHelperProcess$", "--"},
			AllowedEnvVars:        []string{"HARNESS_TEST_HELPER_MODE"},
			SupportsTuringMCPOnly: true,
		}}, harness.WithGracePeriod(100*time.Millisecond), harness.WithPostExitDrain(100*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		assistant := NewGeneralAssistant(nil, staticMessageClient{}, nil)
		assistant.SetHarnessRegistry(reg)
		assistant.SetHarnessMCPBridge(&harness.MCPBridgeConfig{
			EndpointURL:  "http://127.0.0.1:3002/mcp",
			BearerToken:  "test-bridge-token",
			ServerName:   "turing",
			AllowedTools: []string{"turing.memory.search"},
		})

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		job := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
		start := time.Now()
		err = assistant.Execute(ctx, job, func(update *turingv1.RuntimeUpdate) error {
			if ev := update.GetEvent(); ev != nil && ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA {
				cancel()
			}
			return nil
		})
		if err == nil || ctx.Err() == nil {
			t.Fatalf("expected context cancellation error, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("cancellation took too long: %s", elapsed)
		}
	})

	t.Run("cancels child process group promptly on early emit error", func(t *testing.T) {
		t.Setenv("HARNESS_TEST_HELPER_MODE", "claude_hang")
		reg, err := harness.NewRegistry([]harness.Profile{{
			ProfileID:             "claude-local",
			Vendor:                harness.VendorClaude,
			DisplayName:           "Claude Code",
			Transport:             harness.TransportCLIExec,
			Command:               exe,
			FixedArgs:             []string{"-test.run=^TestAgentHarnessHelperProcess$", "--"},
			AllowedEnvVars:        []string{"HARNESS_TEST_HELPER_MODE"},
			SupportsTuringMCPOnly: true,
		}}, harness.WithGracePeriod(100*time.Millisecond), harness.WithPostExitDrain(100*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		assistant := NewGeneralAssistant(nil, staticMessageClient{}, nil)
		assistant.SetHarnessRegistry(reg)
		assistant.SetHarnessMCPBridge(&harness.MCPBridgeConfig{
			EndpointURL:  "http://127.0.0.1:3002/mcp",
			BearerToken:  "test-bridge-token",
			ServerName:   "turing",
			AllowedTools: []string{"turing.memory.search"},
		})

		job := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
		start := time.Now()
		err = assistant.Execute(context.Background(), job, func(update *turingv1.RuntimeUpdate) error {
			if ev := update.GetEvent(); ev != nil && ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA {
				return io.ErrClosedPipe
			}
			return nil
		})
		if err != io.ErrClosedPipe {
			t.Fatalf("expected io.ErrClosedPipe, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("early-return subprocess cleanup took too long: %s", elapsed)
		}
	})

	t.Run("fails closed when turing_mcp_bridge_enabled is true but worker lacks configured MCP bridge", func(t *testing.T) {
		t.Setenv("HARNESS_TEST_HELPER_MODE", "claude_stream")
		reg, err := harness.NewRegistry([]harness.Profile{{
			ProfileID:             "claude-local",
			Vendor:                harness.VendorClaude,
			DisplayName:           "Claude Code",
			Transport:             harness.TransportCLIExec,
			Command:               exe,
			FixedArgs:             []string{"-test.run=^TestAgentHarnessHelperProcess$", "--"},
			AllowedEnvVars:        []string{"HARNESS_TEST_HELPER_MODE"},
			SupportsTuringMCPOnly: true,
		}})
		if err != nil {
			t.Fatal(err)
		}

		for _, tc := range []struct {
			name   string
			bridge *harness.MCPBridgeConfig
		}{
			{name: "nil bridge", bridge: nil},
			{name: "empty allowed tools", bridge: &harness.MCPBridgeConfig{
				EndpointURL: "http://127.0.0.1:3002/mcp",
				BearerToken: "test-bridge-token",
				ServerName:  "turing",
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				recaller := &fakeRecaller{block: llm.ChatMessage{Role: "user", Content: "Recalled snippet"}, ok: true}
				assistant := NewGeneralAssistant(nil, staticMessageClient{}, &GeneralAssistantTools{Recall: recaller})
				assistant.SetHarnessRegistry(reg)
				assistant.SetHarnessMCPBridge(tc.bridge)
				if adv := assistant.AdvertisedHarnessProfiles(); len(adv) != 1 || adv[0].GetSupportsMcpBridge() {
					t.Fatalf("AdvertisedHarnessProfiles = %+v, want SupportsMcpBridge=false", adv)
				}

				job := validHarnessJob(t, turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY)
				job.SkipAutomaticRecall = false
				job.AllowExternalAgentRecall = true
				job.EgressDecision.RecallApplicable = true
				job.EgressDecision.DataCategories = append(job.EgressDecision.DataCategories,
					turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL)
				var failed *turingv1.RuntimeRunFailed
				var sawDelta, sawStep bool
				err := assistant.Execute(context.Background(), job, func(update *turingv1.RuntimeUpdate) error {
					if ev := update.GetEvent(); ev != nil {
						if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA {
							sawDelta = true
						}
						if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP {
							sawStep = true
						}
					}
					if rf := update.GetRunFailed(); rf != nil {
						failed = rf
					}
					return nil
				})
				if err != nil {
					t.Fatalf("Execute returned error: %v", err)
				}
				if sawDelta || sawStep {
					t.Fatalf("harness emitted delta=%v step=%v before failing closed on missing MCP bridge", sawDelta, sawStep)
				}
				if failed == nil || failed.GetCode() != "harness_governance_violation" ||
					failed.GetFailureOrigin() != turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY {
					t.Fatalf("RunFailed = %+v, want harness_governance_violation/TOOL_POLICY", failed)
				}
			})
		}
	})
}
