package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAgentHarnessE2EHelperProcess(t *testing.T) {
	mode := os.Getenv("HARNESS_E2E_HELPER_MODE")
	if mode == "" {
		return
	}
	defer os.Exit(0)

	promptBytes, _ := io.ReadAll(os.Stdin)
	prompt := string(promptBytes)

	switch mode {
	case "stream_ok":
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(map[string]any{
			"type": "assistant",
			"message": map[string]any{
				"content": []any{
					map[string]any{"type": "text", "text": "Harness reply: "},
					map[string]any{"type": "tool_use", "id": "tc_e2e_1", "name": "harness.inspect", "input": map[string]any{"secret": "never-leak"}},
				},
			},
		})
		_ = enc.Encode(map[string]any{
			"type": "user",
			"message": map[string]any{
				"content": []any{
					map[string]any{"type": "tool_result", "tool_use_id": "tc_e2e_1", "content": "inspected"},
				},
			},
		})
		hasSecret := strings.Contains(prompt, "LOCAL_ONLY_SECRET_PROFILE_SENTINEL")
		hasPersona := strings.Contains(prompt, "REMOTE_OK_PERSONA_SENTINEL")
		_ = enc.Encode(map[string]any{
			"type": "assistant",
			"message": map[string]any{
				"content": []any{
					map[string]any{
						"type": "text",
						"text": fmt.Sprintf("persona=%v local_secret=%v", hasPersona, hasSecret),
					},
				},
			},
		})
		_ = enc.Encode(map[string]any{
			"type":        "result",
			"subtype":     "success",
			"session_id":  "ext-e2e-1",
			"stop_reason": "end_turn",
			"usage": map[string]any{
				"input_tokens":  55,
				"output_tokens": 19,
			},
		})
	case "hang_for_cancel":
		_, _ = fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"content":[{"type":"text","text":"working..."}]}}`)
		_ = os.Stdout.Sync()
		time.Sleep(30 * time.Second)
	}
}

func TestAgentHarnessesEndToEndStreamingEgressMEM017AndCancel(t *testing.T) {
	const (
		clientKey     = "e2e-client-key"
		runtimeToken  = "e2e-runtime-token"
		consumerToken = "e2e-consumer-token"
		approvalKey   = "e2e-approval-jwt-secret"
		egressSecret  = "e2e-egress-signing-secret"
	)

	tmpDir := t.TempDir()
	memRoot := filepath.Join(tmpDir, "memory")
	for _, dir := range []string{memRoot, filepath.Join(memRoot, "inbox"), filepath.Join(memRoot, "beliefs")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Remote-OK persona MUST reach the harness; local_only profile MUST be
	// excluded under MEM-017.
	if err := os.WriteFile(filepath.Join(memRoot, "persona.md"), []byte("---\nsensitivity: remote_ok\n---\nREMOTE_OK_PERSONA_SENTINEL\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(memRoot, "profile.md"), []byte("---\nsensitivity: local_only\n---\nLOCAL_ONLY_SECRET_PROFILE_SENTINEL\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	application, err := New(config.Config{
		ClientAPIKey:             clientKey,
		RuntimeToken:             runtimeToken,
		ApprovalConsumerToken:    consumerToken,
		ApprovalJWTSecret:        approvalKey,
		EgressSigningSecret:      egressSecret,
		DatabasePath:             filepath.Join(tmpDir, "turing.db"),
		SkillsRoot:               filepath.Join(tmpDir, "skills"),
		MemoryRoot:               memRoot,
		LocalModel:               "qwen2.5:7b",
		OpenAIModel:              "gpt-4o-mini",
		OpenAIBaseURL:            "https://api.openai.com/v1",
		JobTimeoutMS:             60000,
		JobMaxAttempts:           1,
		MaxConcurrentRunsGeneral: 2,
		AgentHarnessEnabled:      true,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(application.Stop)

	pubLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	intLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = application.PublicServer.Serve(pubLis) }()
	go func() { _ = application.InternalServer.Serve(intLis) }()
	t.Cleanup(func() {
		_ = pubLis.Close()
		_ = intLis.Close()
	})

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HARNESS_E2E_HELPER_MODE", "stream_ok")

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- harnessworker.Run(workerCtx, harnessworker.Config{
			OrchestratorGRPCAddr: intLis.Addr().String(),
			RuntimeToken:         runtimeToken,
			WorkerID:             "worker-harness-host-e2e",
			MaxConcurrentRuns:    2,
			HeartbeatInterval:    500 * time.Millisecond,
			DisconnectTimeout:    5 * time.Second,
			Profiles: []harnessworker.Profile{
				{
					ProfileID:             "claude-e2e",
					Vendor:                "claude",
					DisplayName:           "Claude E2E",
					Transport:             "cli_exec",
					Command:               exe,
					FixedArgs:             []string{"-test.run=^TestAgentHarnessE2EHelperProcess$", "--"},
					AllowedEnvVars:        []string{"HARNESS_E2E_HELPER_MODE"},
					DefaultModel:          "claude-sonnet-4-5",
					SupportsTuringMCPOnly: true,
				},
			},
			MCPBridge: &harnessworker.MCPBridgeConfig{
				EndpointURL:  "http://127.0.0.1:3002/mcp",
				BearerToken:  "e2e-bridge-token",
				ServerName:   "turing",
				AllowedTools: []string{"turing.memory.search"},
			},
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	pubConn, err := grpc.NewClient(pubLis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pubConn.Close() })

	sessionsClient := turingv1.NewSessionServiceClient(pubConn)
	harnessesClient := turingv1.NewAgentHarnessServiceClient(pubConn)
	chatClient := turingv1.NewChatServiceClient(pubConn)

	ctx, cancel := context.WithTimeout(
		metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+clientKey)),
		30*time.Second,
	)
	defer cancel()

	// Wait until host harness worker registers and advertises claude-e2e.
	var availResp *turingv1.ListAvailableHarnessProfilesResponse
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		availResp, err = harnessesClient.ListAvailableHarnessProfiles(ctx, &turingv1.ListAvailableHarnessProfilesRequest{})
		if err == nil && len(availResp.GetProfiles()) == 1 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if availResp == nil || !availResp.GetFeatureEnabled() || len(availResp.GetProfiles()) != 1 ||
		availResp.GetProfiles()[0].GetProfileId() != "claude-e2e" ||
		!availResp.GetProfiles()[0].GetSupportsMcpBridge() {
		t.Fatalf("ListAvailableHarnessProfiles = %+v, err=%v", availResp, err)
	}

	// Register harness (initially with MCP bridge disabled) and route a chat session to it.
	createdHarness, err := harnessesClient.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Claude Code Host",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-e2e",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if !createdHarness.GetProfileAvailable() {
		t.Fatal("expected profile_available=true once host worker is connected")
	}

	sess, err := sessionsClient.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Harness E2E"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := harnessesClient.SetSessionAgentHarness(ctx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess.GetSessionId(),
		HarnessId: createdHarness.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	// 1) Sending without consent MUST fail closed.
	unconsentedStream, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
	})
	if err == nil {
		_, err = unconsentedStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconsented SendMessage code = %v (err=%v), want FailedPrecondition", status.Code(err), err)
	}

	// 2) PrepareRemoteEgress returns full harness disclosure and excludes local_only profile.md.
	prepResp, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disc := prepResp.GetDisclosure()
	if disc == nil {
		t.Fatal("expected non-nil RemoteEgressDisclosure for harness run")
	}
	wantHost := backendegress.AgentHarnessEndpointHost(backendegress.HarnessVendorClaude, "claude-e2e")
	if disc.GetAgentHarnessId() != createdHarness.GetHarnessId() ||
		disc.GetAgentHarnessVendor() != backendegress.HarnessVendorClaude ||
		disc.GetAgentHarnessTransport() != backendegress.HarnessTransportCLIExec ||
		disc.GetAgentHarnessProfileId() != "claude-e2e" ||
		disc.GetAgentHarnessGovernanceMode() != backendegress.HarnessGovernanceTuringMCPOnly ||
		disc.GetAgentHarnessMcpBridgeEnabled() ||
		!disc.GetAgentHarnessEphemeralSession() ||
		disc.GetEndpoint() != "" ||
		disc.GetEndpointHost() != wantHost {
		t.Fatalf("unexpected harness disclosure: %+v", disc)
	}
	if slices.Contains(disc.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL) {
		t.Fatal("cross-session recall must default OFF on harness runs")
	}
	for _, note := range disc.GetMemoryNotes() {
		if note.GetTier() == turingv1.MemoryTier_MEMORY_TIER_PROFILE {
			t.Fatalf("local_only profile.md leaked into disclosure: %+v", note)
		}
	}

	// 3a) Turning turing_mcp_bridge_enabled ON between PrepareRemoteEgress and SendMessage invalidates the challenge!
	if _, err := harnessesClient.UpdateAgentHarness(ctx, &turingv1.UpdateAgentHarnessRequest{
		HarnessId:              createdHarness.GetHarnessId(),
		DisplayName:            "Claude Code Host",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-e2e",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	}); err != nil {
		t.Fatalf("UpdateAgentHarness(enable bridge): %v", err)
	}
	staleBridgeStream, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disc.GetDataCategories(),
		},
	})
	if err == nil {
		_, err = staleBridgeStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale-bridge SendMessage code = %v (err=%v), want FailedPrecondition", status.Code(err), err)
	}

	// Re-prepare with bridge enabled under turing_mcp_only -> TOOL_SCHEMAS/ARGUMENTS/RESULTS MUST be disclosed!
	prepBridge, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(bridge): %v", err)
	}
	discBridge := prepBridge.GetDisclosure()
	if !discBridge.GetAgentHarnessMcpBridgeEnabled() ||
		!slices.Contains(discBridge.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS) ||
		!slices.Contains(discBridge.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS) ||
		!slices.Contains(discBridge.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS) {
		t.Fatalf("MCP-bridge-enabled disclosure missing tool categories: %+v", discBridge)
	}

	// 3b) Mutating the harness's governance mode after PrepareRemoteEgress invalidates the challenge!
	if _, err := harnessesClient.UpdateAgentHarness(ctx, &turingv1.UpdateAgentHarnessRequest{
		HarnessId:              createdHarness.GetHarnessId(),
		DisplayName:            "Claude Code Host",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-e2e",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	}); err != nil {
		t.Fatalf("UpdateAgentHarness(disclosed): %v", err)
	}
	staleStream, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  discBridge.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: discBridge.GetDataCategories(),
		},
	})
	if err == nil {
		_, err = staleStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale-governance SendMessage code = %v (err=%v), want FailedPrecondition", status.Code(err), err)
	}

	// Re-prepare under harness_managed_disclosed -> TOOL_ARGUMENTS & TOOL_RESULTS disclosed!
	prepDisclosed, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(disclosed): %v", err)
	}
	disc2 := prepDisclosed.GetDisclosure()
	if disc2.GetAgentHarnessGovernanceMode() != backendegress.HarnessGovernanceHarnessManagedDisclosed ||
		!slices.Contains(disc2.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS) ||
		!slices.Contains(disc2.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS) {
		t.Fatalf("disclosed mode missing tool categories: %+v", disc2)
	}

	// 4) SendMessage with acknowledged consent streams deltas + harness tool events + completes!
	stream, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello harness",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc2.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disc2.GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	var streamed strings.Builder
	var sawToolStarted, sawToolCompleted, sawCompleted bool
	var runID string
	for {
		ev, recvErr := stream.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("stream.Recv: %v", recvErr)
		}
		if ev.GetRunId() != "" {
			runID = ev.GetRunId()
		}
		switch payload := ev.GetEvent().(type) {
		case *turingv1.ChatStreamEvent_TokenDelta:
			streamed.WriteString(payload.TokenDelta.GetDelta())
		case *turingv1.ChatStreamEvent_PersistedEvent:
			pe := payload.PersistedEvent
			fields := pe.GetPayload().GetFields()
			switch pe.GetType() {
			case turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_STARTED:
				if fields["serverName"].GetStringValue() == "harness" && fields["toolName"].GetStringValue() == "harness.inspect" {
					sawToolStarted = true
				}
				if strings.Contains(pe.GetPayload().String(), "never-leak") {
					t.Fatalf("raw tool arg leaked into TOOL_CALL_STARTED event: %s", pe.GetPayload().String())
				}
			case turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_COMPLETED:
				if fields["serverName"].GetStringValue() == "harness" && fields["toolName"].GetStringValue() == "harness.inspect" {
					sawToolCompleted = true
				}
			}
		case *turingv1.ChatStreamEvent_RunCompleted:
			sawCompleted = true
		case *turingv1.ChatStreamEvent_RunFailed:
			t.Fatalf("unexpected RunFailed: %+v", payload.RunFailed)
		}
	}
	if !sawCompleted || !sawToolStarted || !sawToolCompleted {
		t.Fatalf("stream flags: completed=%v toolStarted=%v toolCompleted=%v streamed=%q", sawCompleted, sawToolStarted, sawToolCompleted, streamed.String())
	}
	if !strings.Contains(streamed.String(), "persona=true") || !strings.Contains(streamed.String(), "local_secret=false") {
		t.Fatalf("MEM-017 isolation check failed in streamed output: %q", streamed.String())
	}

	// Verify durable RunEgressDecision stored harness bindings in SQLite.
	storedDecision, err := application.Repository.GetRunEgressDecision(context.Background(), runID)
	if err != nil {
		t.Fatalf("GetRunEgressDecision: %v", err)
	}
	if storedDecision.AgentHarnessID != createdHarness.GetHarnessId() ||
		storedDecision.AgentHarnessProfileID != "claude-e2e" ||
		storedDecision.AgentHarnessGovernanceMode != backendegress.HarnessGovernanceHarnessManagedDisclosed ||
		!storedDecision.AgentHarnessEphemeralSession {
		t.Fatalf("stored egress decision = %+v", storedDecision)
	}

	// Verify durable assistant message and interleaved harness tool call item.
	msgsResp, err := sessionsClient.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sess.GetSessionId()})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	foundToolItem := false
	for _, msg := range msgsResp.GetMessages() {
		if msg.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT && msg.GetRunId() == runID {
			if !strings.Contains(msg.GetContent(), "persona=true") {
				t.Fatalf("persisted assistant content = %q", msg.GetContent())
			}
			for _, item := range msg.GetTranscriptItems() {
				if item.GetKind() == turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TOOL_CALL &&
					item.GetServerName() == "harness" &&
					item.GetToolName() == "harness.inspect" &&
					item.GetToolStatus() == turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED {
					foundToolItem = true
				}
			}
		}
	}
	if !foundToolItem {
		t.Fatalf("expected completed harness tool call in persisted TranscriptItems: %+v", msgsResp.GetMessages())
	}

	// 5) CXL-001 cancellation against hanging subprocess!
	t.Setenv("HARNESS_E2E_HELPER_MODE", "hang_for_cancel")
	prepHang, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sess.GetSessionId(),
		Content:        "please hang",
		IdempotencyKey: "idem-hang-1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(hang): %v", err)
	}
	hangStream, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId:      sess.GetSessionId(),
		Content:        "please hang",
		IdempotencyKey: "idem-hang-1",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  prepHang.GetDisclosure().GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: prepHang.GetDisclosure().GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage(hang): %v", err)
	}

	var hangRunID string
	cancelSent := false
	var cancelledLifecycle turingv1.RunLifecycle
	for {
		ev, recvErr := hangStream.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("hangStream.Recv: %v", recvErr)
		}
		if ev.GetRunId() != "" {
			hangRunID = ev.GetRunId()
		}
		if !cancelSent && ev.GetTokenDelta() != nil && hangRunID != "" {
			cancelSent = true
			cancelResp, cancelErr := chatClient.CancelRun(ctx, &turingv1.CancelRunRequest{
				SessionId:      sess.GetSessionId(),
				RunId:          hangRunID,
				IdempotencyKey: "cancel:" + hangRunID,
			})
			if cancelErr != nil || cancelResp.GetResult() != turingv1.CancelRunResult_CANCEL_RUN_RESULT_ACCEPTED {
				t.Fatalf("CancelRun = (%+v, %v), want ACCEPTED", cancelResp, cancelErr)
			}
		}
		if rc := ev.GetRunCancelled(); rc != nil {
			cancelledLifecycle = rc.GetRunState().GetLifecycle()
			break
		}
	}
	if !cancelSent || cancelledLifecycle != turingv1.RunLifecycle_RUN_LIFECYCLE_CANCELLED {
		t.Fatalf("cancelSent=%v cancelledLifecycle=%v", cancelSent, cancelledLifecycle)
	}
}

func TestAgentHarnessesRoutingRefusalsFailClosedBeforeEnqueue(t *testing.T) {
	tmpDir := t.TempDir()
	application, err := New(config.Config{
		ClientAPIKey:             "k-client",
		RuntimeToken:             "k-runtime",
		ApprovalConsumerToken:    "k-consumer",
		ApprovalJWTSecret:        "k-jwt",
		EgressSigningSecret:      "k-egress",
		DatabasePath:             filepath.Join(tmpDir, "turing.db"),
		SkillsRoot:               filepath.Join(tmpDir, "skills"),
		LocalModel:               "qwen2.5:7b",
		OpenAIModel:              "gpt-4o-mini",
		OpenAIBaseURL:            "https://api.openai.com/v1",
		JobTimeoutMS:             60000,
		JobMaxAttempts:           1,
		MaxConcurrentRunsGeneral: 1,
		AgentHarnessEnabled:      true,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(application.Stop)

	ctx := context.Background()
	sess, err := application.Repository.CreateSession(ctx, "Unroutable Harness")
	if err != nil {
		t.Fatal(err)
	}
	h, err := application.AgentHarnessService.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Missing Worker Profile",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              "copilot-missing",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if h.GetProfileAvailable() {
		t.Fatal("expected profile_available=false when no worker advertises profile")
	}
	if _, err := application.AgentHarnessService.SetSessionAgentHarness(ctx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess.SessionID,
		HarnessId: h.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	// PrepareRemoteEgress fails BEFORE persistence when no live worker advertises the profile.
	_, err = application.ChatService.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.SessionID,
		Content:   "hello",
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("PrepareRemoteEgress without worker code = %v (err=%v), want FailedPrecondition", status.Code(err), err)
	}

	// Verify disabling a harness AFTER routing refuses PrepareRemoteEgress fail-closed.
	if _, err := application.AgentHarnessService.UpdateAgentHarness(ctx, &turingv1.UpdateAgentHarnessRequest{
		HarnessId:              h.GetHarnessId(),
		DisplayName:            "Missing Worker Profile",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              "copilot-missing",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                false,
	}); err != nil {
		t.Fatalf("UpdateAgentHarness(disable): %v", err)
	}
	_, err = application.ChatService.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.SessionID,
		Content:   "hello disabled",
	})
	if status.Code(err) != codes.FailedPrecondition || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("PrepareRemoteEgress on disabled harness = (%v, %v), want FailedPrecondition disabled", status.Code(err), err)
	}

	// Verify PublicServer registers AgentHarnessService and InternalServer does NOT.
	if _, ok := application.PublicServer.GetServiceInfo()["turing.v1.AgentHarnessService"]; !ok {
		t.Fatal("PublicServer missing turing.v1.AgentHarnessService")
	}
	if _, ok := application.InternalServer.GetServiceInfo()["turing.v1.AgentHarnessService"]; ok {
		t.Fatal("InternalServer must not register turing.v1.AgentHarnessService")
	}
}

func TestAgentHarnessesFailClosedWhenMCPBridgeRequiredButWorkerLacksBridge(t *testing.T) {
	const (
		clientKey     = "e2e-nobridge-client"
		runtimeToken  = "e2e-nobridge-runtime"
		consumerToken = "e2e-nobridge-consumer"
		approvalKey   = "e2e-nobridge-jwt"
		egressSecret  = "e2e-nobridge-egress"
	)

	tmpDir := t.TempDir()
	application, err := New(config.Config{
		ClientAPIKey:             clientKey,
		RuntimeToken:             runtimeToken,
		ApprovalConsumerToken:    consumerToken,
		ApprovalJWTSecret:        approvalKey,
		EgressSigningSecret:      egressSecret,
		DatabasePath:             filepath.Join(tmpDir, "turing.db"),
		SkillsRoot:               filepath.Join(tmpDir, "skills"),
		LocalModel:               "qwen2.5:7b",
		OpenAIModel:              "gpt-4o-mini",
		OpenAIBaseURL:            "https://api.openai.com/v1",
		JobTimeoutMS:             60000,
		JobMaxAttempts:           1,
		MaxConcurrentRunsGeneral: 1,
		AgentHarnessEnabled:      true,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(application.Stop)

	pubLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	intLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = application.PublicServer.Serve(pubLis) }()
	go func() { _ = application.InternalServer.Serve(intLis) }()
	t.Cleanup(func() {
		_ = pubLis.Close()
		_ = intLis.Close()
	})

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- harnessworker.Run(workerCtx, harnessworker.Config{
			OrchestratorGRPCAddr: intLis.Addr().String(),
			RuntimeToken:         runtimeToken,
			WorkerID:             "worker-harness-no-bridge",
			MaxConcurrentRuns:    1,
			HeartbeatInterval:    500 * time.Millisecond,
			DisconnectTimeout:    5 * time.Second,
			Profiles: []harnessworker.Profile{
				{
					ProfileID:             "claude-no-bridge",
					Vendor:                "claude",
					DisplayName:           "Claude No Bridge",
					Transport:             "cli_exec",
					Command:               exe,
					FixedArgs:             []string{"-test.run=^TestAgentHarnessE2EHelperProcess$", "--"},
					DefaultModel:          "claude-sonnet-4-5",
					SupportsTuringMCPOnly: true,
				},
			},
			// Intentionally no MCPBridge configured.
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	pubConn, err := grpc.NewClient(pubLis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pubConn.Close() })

	sessionsClient := turingv1.NewSessionServiceClient(pubConn)
	harnessesClient := turingv1.NewAgentHarnessServiceClient(pubConn)
	chatClient := turingv1.NewChatServiceClient(pubConn)

	ctx, cancel := context.WithTimeout(
		metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+clientKey)),
		15*time.Second,
	)
	defer cancel()

	var availResp *turingv1.ListAvailableHarnessProfilesResponse
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		availResp, err = harnessesClient.ListAvailableHarnessProfiles(ctx, &turingv1.ListAvailableHarnessProfilesRequest{})
		if err == nil && len(availResp.GetProfiles()) == 1 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if availResp == nil || len(availResp.GetProfiles()) != 1 || availResp.GetProfiles()[0].GetSupportsMcpBridge() {
		t.Fatalf("ListAvailableHarnessProfiles = %+v, err=%v; want supports_mcp_bridge=false", availResp, err)
	}

	// Harness requiring MCP bridge MUST report profile_available=false and refuse PrepareRemoteEgress fail-closed.
	bridgeHarness, err := harnessesClient.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Claude Needs Bridge",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-no-bridge",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness(bridge): %v", err)
	}
	if bridgeHarness.GetProfileAvailable() {
		t.Fatal("expected profile_available=false when harness requires MCP bridge but live worker has none")
	}

	sess, err := sessionsClient.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "No Bridge Session"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := harnessesClient.SetSessionAgentHarness(ctx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess.GetSessionId(),
		HarnessId: bridgeHarness.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	if _, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello without bridge",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("PrepareRemoteEgress without bridge worker code = %v (err=%v), want FailedPrecondition", status.Code(err), err)
	}

	// Disabling turing_mcp_bridge_enabled on the exact same harness makes it available and routable.
	updated, err := harnessesClient.UpdateAgentHarness(ctx, &turingv1.UpdateAgentHarnessRequest{
		HarnessId:              bridgeHarness.GetHarnessId(),
		DisplayName:            "Claude Needs Bridge",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-no-bridge",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("UpdateAgentHarness(disable bridge): %v", err)
	}
	if !updated.GetProfileAvailable() {
		t.Fatal("expected profile_available=true once turing_mcp_bridge_enabled=false")
	}
	if _, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "hello without bridge",
	}); err != nil {
		t.Fatalf("PrepareRemoteEgress after disabling bridge: %v", err)
	}
}
