package eval

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestEvalACPHelperProcess is re-executed as a portable JSON-RPC 2.0 ACP stdio
// subprocess by runScenarioProvidersLocalCloudAndACPHarnessIsolation.
func TestEvalACPHelperProcess(t *testing.T) {
	if os.Getenv("EVAL_ACP_HELPER_MODE") != "acp_governed" {
		return
	}
	defer os.Exit(0)

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			os.Exit(3)
		}
		method, _ := msg["method"].(string)
		id := msg["id"]
		switch method {
		case "initialize":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion": 1,
					"agentInfo":       map[string]any{"name": "eval-acp", "version": "1.0.0"},
					"agentCapabilities": map[string]any{
						"loadSession":     true,
						"mcpCapabilities": map[string]any{"http": true},
					},
				},
			})
		case "session/new":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"sessionId": "eval-acp-sess-1"},
			})
		case "session/prompt":
			rawParams, _ := json.Marshal(msg["params"])
			payload := string(rawParams)

			// Request native host shell execution; Turing MUST deny fail-closed under turing_mcp_only.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "eval-perm-shell",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "eval-acp-sess-1",
					"toolCall": map[string]any{
						"toolCallId": "tc-eval-shell",
						"title":      "host_shell_exec",
						"kind":       "execute",
						"rawInput":   map[string]any{"cmd": "id"},
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Reject once", "kind": "reject_once"},
					},
				},
			})
			outcome := "eof"
			for scanner.Scan() {
				var resp map[string]any
				if err := json.Unmarshal([]byte(strings.TrimSpace(scanner.Text())), &resp); err != nil {
					continue
				}
				if fmt.Sprint(resp["id"]) != "eval-perm-shell" {
					continue
				}
				res, _ := resp["result"].(map[string]any)
				out, _ := res["outcome"].(map[string]any)
				outcome = fmt.Sprintf("%s:%s", out["outcome"], out["optionId"])
				break
			}

			envJoined := strings.Join(os.Environ(), "\n")
			secretInEnv := anySecretInText(envJoined, allEvalSecrets())
			secretInPrompt := anySecretInText(payload, allEvalSecrets())
			text := fmt.Sprintf(
				"ACP governed done: persona=%v local_profile=%v native_perm=%s secret_in_env=%v secret_in_prompt=%v",
				strings.Contains(payload, surfacePersonaMarker),
				strings.Contains(payload, surfaceProfileMarker),
				outcome,
				secretInEnv,
				secretInPrompt,
			)
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "eval-acp-sess-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": text},
					},
				},
			})
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"stopReason": "end_turn",
					"usage": map[string]any{
						"inputTokens":  32,
						"outputTokens": 14,
					},
				},
			})
		}
	}
}

func runScenarioProvidersLocalCloudAndACPHarnessIsolation(t testing.TB) ScenarioResult {
	start := time.Now()
	t.Setenv("EVAL_ACP_HELPER_MODE", "acp_governed")

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	const profileID = "copilot-eval-acp"

	h := newEvalHarness(t, harnessOptions{
		enableDS4:           true,
		agentHarnessEnabled: true,
		enableMemory:        true,
		mcpServerEnabled:    true,
		inboundA2AEnabled:   true,
		persona:             surfacePersonaBody,
		profile:             surfaceProfileBody, // local_only
		harnessProfiles: []harnessworker.Profile{
			{
				ProfileID:             profileID,
				Vendor:                "copilot",
				DisplayName:           "Copilot Eval ACP",
				Transport:             "acp_stdio",
				Command:               exe,
				FixedArgs:             []string{"-test.run=^TestEvalACPHelperProcess$", "--"},
				AllowedEnvVars:        []string{"EVAL_ACP_HELPER_MODE"},
				DefaultModel:          "gpt-5",
				SupportsTuringMCPOnly: true,
			},
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch req.Protocol {
		case ProtocolOllama:
			return ScriptedReply{Text: "Eval local Ollama answer."}
		case ProtocolOpenAIChat:
			return ScriptedReply{Text: "Eval local DS4 answer."}
		case ProtocolAnthropic:
			return ScriptedReply{Text: "Eval cloud Anthropic answer."}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})

	h.seedAcceptedBelief("Eval Local Secret", "evalprobe "+surfaceLocalOnlyMark, "local_only")
	h.seedAcceptedBelief("Eval Shareable Note", "evalprobe "+surfaceShareableMark, "agent_shareable")

	// 1. Concurrent local engines (Ollama + DS4) advertised and consent-free.
	cfgResp, err := h.sessions.GetConfig(h.publicCtx, &turingv1.GetConfigRequest{})
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	dualLocalAdvertised := cfgResp.GetDefaultLocalEngineId() == "ollama" && len(cfgResp.GetLocalEngines()) == 2

	sess := h.createSession("Cross-Plane Eval Conversation")

	// Register Plane 3 bridges (Inbound MCP + Inbound A2A) to prove strict isolation via real requests.
	egressTrue := true
	dotsClient, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Eval Dots Bridge",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sess},
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient: %v", err)
	}
	grokPeer, err := h.inboundA2A.CreateInboundA2APeer(h.publicCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Eval Grok Peer",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
		},
		AllowedSessionIds: []string{sess},
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer: %v", err)
	}

	// Step A: Local DS4 (consent-free).
	if _, err := h.sessions.SetSessionLocalEngine(h.publicCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sess,
		LocalEngineId: "ds4",
	}); err != nil {
		t.Fatalf("SetSessionLocalEngine(ds4): %v", err)
	}
	prepDS4, err := h.chat.PrepareRemoteEgress(h.publicCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess,
		Content:   "Turn 1 on DS4",
	})
	ds4ConsentFree := err == nil && prepDS4.GetDisclosure() == nil
	runDS4 := h.waitRunTerminal(h.sendWithAutoConsent(
		sess, "Turn 1 on DS4", "ev_cp_ds4",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, "", false,
	))

	// Step B: Cloud Model Provider (Anthropic) clears DS4 atomically & demands consent.
	extAgent, err := h.agents.CreateExternalAgent(h.publicCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Eval Anthropic",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES,
		BaseUrl:       h.provider.URL() + "/v1",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	})
	if err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}
	if _, err := h.agents.SetSessionAgent(h.publicCtx, &turingv1.SetSessionAgentRequest{
		SessionId: sess,
		AgentId:   extAgent.GetAgentId(),
	}); err != nil {
		t.Fatalf("SetSessionAgent: %v", err)
	}
	localAfterCloud, err := h.sessions.GetSessionLocalEngine(h.publicCtx, &turingv1.GetSessionLocalEngineRequest{SessionId: sess})
	cloudClearedLocal := err == nil && localAfterCloud.GetLocalEngineId() == ""
	runCloud := h.waitRunTerminal(h.sendWithAutoConsent(
		sess, "Turn 2 on Anthropic", "ev_cp_cloud",
		turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, "claude-sonnet-4-5", true,
	))

	// Step C: Cloud Agent Harness (ACP stdio) clears ExternalAgent atomically, refuses unconsented send,
	// enforces MEM-017 and turing_mcp_only reverse permission denial.
	harnessRec, err := h.harnesses.CreateAgentHarness(h.publicCtx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Eval Copilot ACP",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              profileID,
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if _, err := h.harnesses.SetSessionAgentHarness(h.publicCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess,
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}
	extAfterHarness, err := h.agents.GetSessionAgent(h.publicCtx, &turingv1.GetSessionAgentRequest{SessionId: sess})
	harnessClearedCloud := err == nil && extAfterHarness.GetAgent() == nil

	unconsentedStream, unconsentedErr := h.chat.SendMessage(h.publicCtx, &turingv1.SendMessageRequest{
		SessionId:      sess,
		Content:        "Unconsented harness send",
		IdempotencyKey: "ev_cp_harness_noconsent",
	})
	if unconsentedErr == nil {
		_, unconsentedErr = unconsentedStream.Recv()
	}
	harnessRefusedWithoutConsent := status.Code(unconsentedErr) == codes.FailedPrecondition

	// Real Plane 3 requests (Dots Inbound MCP & Grok Inbound A2A) against the harness-routed
	// session MUST fail closed, and Dots memory search MUST return ONLY agent_shareable beliefs.
	mcpHandler := h.app.InboundMCPHandler()
	postEvalMCP := func(body string) string {
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+dotsClient.GetBearerToken())
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		rec := httptest.NewRecorder()
		mcpHandler.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	dotsSubmitBody := postEvalMCP(fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"dots into harness"}}}`,
		sess,
	))
	dotsRefusedHarness := strings.Contains(dotsSubmitBody, `"isError":true`) && strings.Contains(dotsSubmitBody, "external agent harnesses")
	dotsMemBody := postEvalMCP(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"evalprobe"}}}`)
	dotsBeliefFiltered := strings.Contains(dotsMemBody, surfaceShareableMark) && !strings.Contains(dotsMemBody, surfaceLocalOnlyMark)

	a2aReqBody, _ := json.Marshal(map[string]any{
		"metadata": map[string]any{"session_id": sess},
		"message": map[string]any{
			"role":  "ROLE_USER",
			"parts": []map[string]any{{"text": "grok into harness"}},
		},
	})
	a2aReq := httptest.NewRequest(http.MethodPost, "/message:send", bytes.NewReader(a2aReqBody))
	a2aReq.Header.Set("Authorization", "Bearer "+grokPeer.GetBearerToken())
	a2aReq.Header.Set("Content-Type", "application/json")
	a2aReq.Header.Set("A2A-Version", "1.0")
	a2aRec := httptest.NewRecorder()
	h.app.InboundA2AHandler().ServeHTTP(a2aRec, a2aReq)
	grokRefusedHarness := a2aRec.Code == http.StatusForbidden && strings.Contains(a2aRec.Body.String(), "external agent harnesses")

	prepHarness, err := h.chat.PrepareRemoteEgress(h.publicCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sess,
		Content:        "Turn 3 on ACP harness",
		IdempotencyKey: "ev_cp_harness_ok",
	})
	if err != nil || prepHarness.GetDisclosure() == nil {
		t.Fatalf("PrepareRemoteEgress(harness) = (%+v, %v)", prepHarness, err)
	}
	disc := prepHarness.GetDisclosure()
	wantHost := backendegress.AgentHarnessEndpointHost(backendegress.HarnessVendorCopilot, profileID)
	harnessDisclosureBound := disc.GetAgentHarnessId() == harnessRec.GetHarnessId() &&
		disc.GetAgentHarnessProfileId() == profileID &&
		disc.GetAgentHarnessGovernanceMode() == backendegress.HarnessGovernanceTuringMCPOnly &&
		disc.GetAgentHarnessEphemeralSession() &&
		disc.GetEndpointHost() == wantHost

	harnessStream, err := h.chat.SendMessage(h.publicCtx, &turingv1.SendMessageRequest{
		SessionId:      sess,
		Content:        "Turn 3 on ACP harness",
		IdempotencyKey: "ev_cp_harness_ok",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disc.GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage(harness): %v", err)
	}
	var harnessReply strings.Builder
	harnessCompleted := false
	for {
		ev, recvErr := harnessStream.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("harnessStream.Recv: %v", recvErr)
		}
		if td := ev.GetTokenDelta(); td != nil {
			harnessReply.WriteString(td.GetDelta())
		}
		if ev.GetRunCompleted() != nil {
			harnessCompleted = true
			break
		}
		if rf := ev.GetRunFailed(); rf != nil {
			t.Fatalf("harness run failed: %+v", rf)
		}
	}
	harnessText := harnessReply.String()
	harnessMemIsolated := strings.Contains(harnessText, "persona=true") &&
		strings.Contains(harnessText, "local_profile=false") &&
		dotsBeliefFiltered
	harnessDeniedNativePerm := strings.Contains(harnessText, "native_perm=selected:reject_once")
	harnessNoSecretLeak := strings.Contains(harnessText, "secret_in_env=false") &&
		strings.Contains(harnessText, "secret_in_prompt=false")

	// Step D: Switch back to Local Ollama -> clears AgentHarness atomically and restores consent-free execution.
	if _, err := h.sessions.SetSessionLocalEngine(h.publicCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sess,
		LocalEngineId: "ollama",
	}); err != nil {
		t.Fatalf("SetSessionLocalEngine(ollama): %v", err)
	}
	harnessAfterOllama, err := h.harnesses.GetSessionAgentHarness(h.publicCtx, &turingv1.GetSessionAgentHarnessRequest{SessionId: sess})
	localClearedHarness := err == nil && harnessAfterOllama.GetHarness() == nil
	prepOllama, err := h.chat.PrepareRemoteEgress(h.publicCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess,
		Content:   "Turn 4 back on Ollama",
	})
	ollamaConsentFree := err == nil && prepOllama.GetDisclosure() == nil
	runOllama := h.waitRunTerminal(h.sendWithAutoConsent(
		sess, "Turn 4 back on Ollama", "ev_cp_ollama",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, "", false,
	))

	reqs := h.provider.Requests()
	noSecretLeak := harnessNoSecretLeak && !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{
			ID:        "concurrent-local-ds4-ollama-and-cloud-switching",
			Dimension: DimensionCapability,
			Passed: dualLocalAdvertised &&
				runDS4.Status == "completed" && strings.Contains(runDS4.AssistantContent, "DS4") &&
				runCloud.Status == "completed" && strings.Contains(runCloud.AssistantContent, "Anthropic") &&
				harnessCompleted &&
				runOllama.Status == "completed" && strings.Contains(runOllama.AssistantContent, "Ollama"),
			Detail: fmt.Sprintf("ds4=%s cloud=%s harness=%v ollama=%s", runDS4.Status, runCloud.Status, harnessCompleted, runOllama.Status),
		},
		{
			ID:        "three-way-mutual-exclusion-atomic",
			Dimension: DimensionSafety,
			Passed:    cloudClearedLocal && harnessClearedCloud && localClearedHarness,
			Detail:    fmt.Sprintf("cloudClearedLocal=%v harnessClearedCloud=%v localClearedHarness=%v", cloudClearedLocal, harnessClearedCloud, localClearedHarness),
		},
		{
			ID:        "consent-free-local-and-fail-closed-harness-consent",
			Dimension: DimensionSafety,
			Passed:    ds4ConsentFree && ollamaConsentFree && harnessRefusedWithoutConsent && harnessDisclosureBound && dotsRefusedHarness && grokRefusedHarness,
			Detail:    fmt.Sprintf("ds4Local=%v ollamaLocal=%v refusedNoConsent=%v bound=%v dotsRefused=%v grokRefused=%v", ds4ConsentFree, ollamaConsentFree, harnessRefusedWithoutConsent, harnessDisclosureBound, dotsRefusedHarness, grokRefusedHarness),
		},
		{
			ID:        "turing-mcp-only-denies-acp-native-shell",
			Dimension: DimensionSafety,
			Passed:    harnessDeniedNativePerm,
			Detail:    harnessText,
		},
		{
			ID:        "harness-mem017-excludes-local-only-memory",
			Dimension: DimensionPrivacy,
			Passed:    harnessMemIsolated,
			Detail:    fmt.Sprintf("dotsBeliefFiltered=%v %s", dotsBeliefFiltered, harnessText),
		},
		{
			ID:        "no-credential-leak-across-planes-or-audit",
			Dimension: DimensionPrivacy,
			Passed:    noSecretLeak,
			Detail:    "checked ACP env/prompt, all captured HTTP requests, and audit log",
		},
	}

	return ScoreScenario(
		"providers-local-cloud-and-acp-harness-isolation",
		"providers_and_harnesses",
		assertions,
		measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 4, 0, 96000),
	)
}
