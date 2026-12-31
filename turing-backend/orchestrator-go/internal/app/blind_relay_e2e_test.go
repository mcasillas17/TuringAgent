package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	relaybridgesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/relaybridge"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

// relayWireSpy wraps blindrelay.Server to capture every raw HTTP request and
// response byte observed by the blind relay so the test can prove zero
// plaintext sentinels or bearer credentials ever touch the relay.
type relayWireSpy struct {
	mu       sync.Mutex
	observed bytes.Buffer
	down     atomic.Bool
	inner    http.Handler
}

func (s *relayWireSpy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.down.Load() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"relay_down","message":"simulated outage"}`))
		return
	}
	reqBody, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(reqBody))

	rec := httptest.NewRecorder()
	s.inner.ServeHTTP(rec, r)

	s.mu.Lock()
	s.observed.WriteString(r.URL.RequestURI())
	s.observed.WriteByte('\n')
	s.observed.Write(reqBody)
	s.observed.WriteByte('\n')
	s.observed.Write(rec.Body.Bytes())
	s.observed.WriteByte('\n')
	s.mu.Unlock()

	for k, vals := range rec.Header() {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(rec.Code)
	_, _ = w.Write(rec.Body.Bytes())
}

func (s *relayWireSpy) snapshot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.observed.String()
}

func roundTripRelay(t *testing.T, ctx context.Context, peerClient *blindrelay.Client, hubPub blindrelay.PublicIdentity, req blindrelay.TunnelRequest) blindrelay.TunnelResponse {
	t.Helper()
	encoded, err := blindrelay.EncodeTunnelRequest(req, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelRequest(%s): %v", req.RequestID, err)
	}
	if _, err := peerClient.Send(ctx, hubPub, encoded, 30*time.Second); err != nil {
		t.Fatalf("peerClient.Send(%s): %v", req.RequestID, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		msgs, err := peerClient.Receive(ctx, map[string]blindrelay.PublicIdentity{hubPub.ID: hubPub}, 16)
		if err != nil {
			t.Fatalf("peerClient.Receive(%s): %v", req.RequestID, err)
		}
		for _, m := range msgs {
			env, err := blindrelay.DecodeTunnelEnvelope(m.Plaintext, blindrelay.DefaultMaxPayloadBytes)
			if err != nil {
				t.Fatalf("DecodeTunnelEnvelope: %v", err)
			}
			if env.Response != nil && env.Response.RequestID == req.RequestID {
				return *env.Response
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for blind-relay response to %s", req.RequestID)
	return blindrelay.TunnelResponse{}
}

func TestAppBlindRelayEndToEndMCPMEM017A2ASec001ZeroPlaintextRevocationAndOutage(t *testing.T) {
	ctx := context.Background()

	// 1. Generate out-of-band hub, active peer, and expired peer identities.
	hub, err := blindrelay.GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	activePeer, err := blindrelay.GenerateIdentity("remote-edge-1")
	if err != nil {
		t.Fatal(err)
	}
	expiredPeer, err := blindrelay.GenerateIdentity("remote-expired-1")
	if err != nil {
		t.Fatal(err)
	}

	keyDir := t.TempDir()
	hubKeyFile := filepath.Join(keyDir, "hub.json")
	peersFile := filepath.Join(keyDir, "peers.json")

	hubDoc, _ := hub.ExportJSON(true)
	hubRaw, _ := json.Marshal(hubDoc)
	if err := os.WriteFile(hubKeyFile, hubRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	activePeerDoc, _ := activePeer.ExportJSON(false)
	expiredPeerDoc, _ := expiredPeer.ExportJSON(false)
	peersRaw, _ := json.Marshal(map[string]any{
		"peers": []blindrelay.PeerConfig{
			{
				ID:             activePeerDoc.ID,
				Ed25519Public:  activePeerDoc.Ed25519Public,
				X25519Public:   activePeerDoc.X25519Public,
				KeyFingerprint: activePeerDoc.KeyFingerprint,
			},
			{
				ID:             expiredPeerDoc.ID,
				Ed25519Public:  expiredPeerDoc.Ed25519Public,
				X25519Public:   expiredPeerDoc.X25519Public,
				KeyFingerprint: expiredPeerDoc.KeyFingerprint,
				ExpiresAt:      time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
			},
		},
	})
	if err := os.WriteFile(peersFile, peersRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	// 2. Start standalone opaque-envelope blind relay with wire-level spy.
	relayStore, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := relayStore.RegisterPeer(activePeer.ID, activePeer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := relayStore.RegisterPeer(expiredPeer.ID, expiredPeer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	spy := &relayWireSpy{
		inner: blindrelay.NewServer(relayStore, blindrelay.ServerOptions{}).Handler(),
	}
	relayHTTP := httptest.NewServer(spy)
	defer relayHTTP.Close()

	origHook := blindRelayOptions
	blindRelayOptions = func() relaybridgesvc.Options {
		return relaybridgesvc.Options{
			PollInterval:    20 * time.Millisecond,
			MinBackoff:      15 * time.Millisecond,
			MaxBackoff:      30 * time.Millisecond,
			OutageThreshold: 3,
		}
	}
	t.Cleanup(func() { blindRelayOptions = origHook })

	// 3. Boot real orchestrator App with ZERO public TCP listeners opened.
	memRoot := t.TempDir()
	for _, sub := range []string{"inbox", "beliefs"} {
		if err := os.MkdirAll(filepath.Join(memRoot, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	application, err := New(config.Config{
		ClientAPIKey:                    "desktop-loopback-secret-key",
		RuntimeToken:                    "runtime-token",
		ApprovalConsumerToken:           "approval-consumer-token",
		ApprovalJWTSecret:               "approval-secret",
		EgressSigningSecret:             "egress-secret",
		IntegrationKey:                  strings.Repeat("ab", 32),
		DatabasePath:                    filepath.Join(t.TempDir(), "turing.db"),
		MemoryRoot:                      memRoot,
		LocalModel:                      "qwen2.5:7b",
		LocalContextWindowTokens:        32768,
		OpenAIModel:                     "gpt-4o-mini",
		OpenAIContextWindowTokens:       32768,
		JobTimeoutMS:                    30000,
		JobMaxAttempts:                  3,
		MaxToolCallsPerRun:              10,
		ApprovalTTLMS:                   65000,
		MCPServerEnabled:                true,
		MCPServerPort:                   3002,
		InboundA2AEnabled:               true,
		InboundA2APort:                  3003,
		BlindRelayEnabled:               true,
		BlindRelayURL:                   relayHTTP.URL,
		BlindRelayHubKeyFile:            hubKeyFile,
		BlindRelayPeersFile:             peersFile,
		BlindRelayPollIntervalMS:        200,
		BlindRelayRequestTimeoutMS:      10000,
		BlindRelayEnvelopeTTLMS:         30000,
		BlindRelayMaxPayloadBytes:       blindrelay.DefaultMaxPayloadBytes,
		BlindRelayAllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(application.Stop)

	// Verify 100% unary public gRPC method parity between PublicServer and RelayBridge.
	relayMethods := application.RelayBridge.UnaryGRPCMethods()
	for svcName, info := range application.PublicServer.GetServiceInfo() {
		for _, m := range info.Methods {
			full := "/" + svcName + "/" + m.Name
			if m.IsClientStream || m.IsServerStream {
				if _, present := relayMethods[full]; present {
					t.Fatalf("streaming method %s must not be exposed on blind relay unary dispatcher", full)
				}
				continue
			}
			if _, present := relayMethods[full]; !present {
				t.Fatalf("public unary method %s missing from blind relay unary dispatcher", full)
			}
		}
	}

	publicConn := newBufconnClient(t, application.PublicServer)
	internalConn := newBufconnClient(t, application.InternalServer)
	clientCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer desktop-loopback-secret-key"))
	runtimeCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer runtime-token"))

	// Connect a local runtime worker so A2A routing validation and local chat
	// dispatch execute end-to-end.
	workerCtx, cancelWorker := context.WithCancel(runtimeCtx)
	t.Cleanup(cancelWorker)
	runtimeClient := turingv1.NewRuntimeServiceClient(internalConn)
	workerStream, err := runtimeClient.ConnectWorker(workerCtx)
	if err != nil {
		t.Fatalf("ConnectWorker: %v", err)
	}
	if err := workerStream.Send(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_WorkerReady{
		WorkerReady: &turingv1.RuntimeWorkerReady{
			WorkerId:            "worker-relay-e2e",
			RegistrationId:      "reg-relay-e2e-1",
			AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
			Capabilities: &turingv1.WorkerCapabilities{
				MaxConcurrentRuns:           2,
				RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
				TeamProtocolVersion:         1,
				AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
				Models: []*turingv1.ModelCapability{{
					Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
					Model:            "qwen2.5:7b",
					MaxContextTokens: 32768,
				}},
				Tools: []*turingv1.DiscoveredTool{
					{ServerName: "system", ToolName: "system.time", Schema: &structpb.Struct{}},
				},
			},
		},
	}}); err != nil {
		t.Fatalf("send WorkerReady: %v", err)
	}
	if accepted, err := workerStream.Recv(); err != nil || accepted.GetWorkerAccepted() == nil {
		t.Fatalf("WorkerAccepted = (%v, %v)", accepted, err)
	}

	sessionsClient := turingv1.NewSessionServiceClient(publicConn)
	chatClient := turingv1.NewChatServiceClient(publicConn)
	healthClient := turingv1.NewHealthServiceClient(publicConn)
	auditClient := turingv1.NewAuditServiceClient(publicConn)
	inboundMCPClient := turingv1.NewInboundMcpServiceClient(publicConn)
	inboundA2AClient := turingv1.NewInboundA2AServiceClient(publicConn)
	deviceClient := turingv1.NewDeviceServiceClient(publicConn)

	// 4. Seed MEM-017 beliefs: one local_only (must NEVER leak) and one agent_shareable.
	seedSess, err := sessionsClient.CreateSession(clientCtx, &turingv1.CreateSessionRequest{Title: "Vault seed"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	const privateSentinel = "PRIVATE_LOCAL_ONLY_VAULT_SENTINEL_9911"
	const shareableSentinel = "SHAREABLE_AGENT_VAULT_SENTINEL_2244"
	const a2aSentinel = "A2A_REMOTE_TASK_SENTINEL_7733"

	privateCand, err := application.Repository.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: seedSess.GetSessionId(),
		Kind:      "belief",
		Title:     "Private vault note",
		Body:      "vaultquery " + privateSentinel,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Repository.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           privateCand.CandidateID,
		ExpectedCandidateHash: privateCand.ContentHash,
	}); err != nil {
		t.Fatal(err)
	}

	shareCand, err := application.Repository.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: seedSess.GetSessionId(),
		Kind:      "belief",
		Title:     "Shareable vault note",
		Body:      "vaultquery " + shareableSentinel,
	})
	if err != nil {
		t.Fatal(err)
	}
	shareNote, err := application.Repository.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           shareCand.CandidateID,
		ExpectedCandidateHash: shareCand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Repository.SetMemoryNoteSensitivity(ctx, shareNote.NoteID, backendegress.SensitivityAgentShareable); err != nil {
		t.Fatal(err)
	}

	// 5. Provision scoped MCP client, A2A peer, and SEC-001 paired device.
	mcpCreated, err := inboundMCPClient.CreateInboundMcpClient(clientCtx, &turingv1.CreateInboundMcpClientRequest{
		Name:          "Remote Dots",
		Scopes:        []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ},
		EgressGranted: proto.Bool(true),
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient: %v", err)
	}
	mcpToken := mcpCreated.GetBearerToken()

	a2aCreated, err := inboundA2AClient.CreateInboundA2APeer(clientCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Remote Gemini",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
		},
		AllowedSessionIds:    []string{seedSess.GetSessionId()},
		MaxRequestsPerMinute: 30,
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer: %v", err)
	}
	a2aToken := a2aCreated.GetBearerToken()

	pairChallenge, err := deviceClient.CreatePairingChallenge(clientCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Remote Phone",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ},
		TtlSeconds:  120,
	})
	if err != nil {
		t.Fatalf("CreatePairingChallenge: %v", err)
	}
	devPub, devPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pairSig := ed25519.Sign(devPriv, repository.DevicePairingSignPayload(pairChallenge.GetChallengeId(), pairChallenge.GetChallengeNonce(), devPub))
	pairedDevice, err := deviceClient.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: pairChallenge.GetChallengeId(),
		PairingCode: pairChallenge.GetPairingCode(),
		PublicKey:   devPub,
		Signature:   pairSig,
	})
	if err != nil {
		t.Fatalf("CompletePairing: %v", err)
	}
	deviceToken := pairedDevice.GetAccessToken()

	peerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              activePeer,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// (a1) Inbound MCP over blind relay: unauthenticated rejected; authenticated obeys MEM-017!
	unauthMCP := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_mcp_unauth",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Content-Type": {"application/json"}},
		Body:      []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
	})
	if unauthMCP.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated MCP over relay = %d, want 401", unauthMCP.StatusCode)
	}

	searchBody := []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"vaultquery","limit":10}}}`)
	mcpResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_mcp_mem_search",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers: map[string][]string{
			"Authorization":        {"Bearer " + mcpToken},
			"Content-Type":         {"application/json"},
			"Accept":               {"application/json, text/event-stream"},
			"Mcp-Protocol-Version": {"2026-07-28"},
			"Mcp-Method":           {"tools/call"},
			"Mcp-Name":             {"turing.memory.search"},
		},
		Body: searchBody,
	})
	if mcpResp.StatusCode != http.StatusOK {
		t.Fatalf("MCP turing.memory.search status = %d, body = %s", mcpResp.StatusCode, string(mcpResp.Body))
	}
	if !strings.Contains(string(mcpResp.Body), shareableSentinel) {
		t.Fatalf("MCP response missing agent_shareable belief: %s", string(mcpResp.Body))
	}
	if strings.Contains(string(mcpResp.Body), privateSentinel) {
		t.Fatalf("MEM-017 VIOLATION: local_only belief leaked over blind relay MCP: %s", string(mcpResp.Body))
	}

	// (a2) Inbound A2A v1.0 over blind relay: card read + message:send.
	unauthA2A := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_a2a_unauth",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodGet,
		Path:      "/.well-known/agent-card.json",
	})
	if unauthA2A.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated A2A card = %d, want 401", unauthA2A.StatusCode)
	}

	cardResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_a2a_card",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodGet,
		Path:      "/.well-known/agent-card.json",
		Headers:   map[string][]string{"Authorization": {"Bearer " + a2aToken}},
	})
	if cardResp.StatusCode != http.StatusOK || !strings.Contains(string(cardResp.Body), `"name":"Turing"`) {
		t.Fatalf("A2A card = (%d, %s)", cardResp.StatusCode, string(cardResp.Body))
	}

	sendMsgBody := []byte(`{"message":{"messageId":"msg-1","contextId":"` + seedSess.GetSessionId() + `","role":"ROLE_USER","parts":[{"text":"` + a2aSentinel + `"}]}}`)
	a2aSendResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_a2a_send",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodPost,
		Path:      "/message:send",
		Headers: map[string][]string{
			"Authorization": {"Bearer " + a2aToken},
			"Content-Type":  {"application/json"},
			"A2A-Version":   {"1.0"},
		},
		Body: sendMsgBody,
	})
	if a2aSendResp.StatusCode != http.StatusOK || !strings.Contains(string(a2aSendResp.Body), `"id":`) {
		t.Fatalf("A2A /message:send = (%d, %s)", a2aSendResp.StatusCode, string(a2aSendResp.Body))
	}

	// (a3) Unary public gRPC over blind relay: desktop key rejected, scope enforced, paired device succeeds, streaming refused.
	healthReqBytes, _ := proto.Marshal(&turingv1.HealthCheckRequest{})
	desktopKeyGRPC := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_desktop_key",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.HealthService_Check_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer desktop-loopback-secret-key"}},
		Body:      healthReqBytes,
	})
	if codes.Code(desktopKeyGRPC.GRPCCode) != codes.Unauthenticated {
		t.Fatalf("desktop loopback API key over blind relay = %v, want Unauthenticated", codes.Code(desktopKeyGRPC.GRPCCode))
	}

	createSessBytes, _ := proto.Marshal(&turingv1.CreateSessionRequest{Title: "Forbidden"})
	outOfScopeGRPC := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_scope_denied",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.SessionService_CreateSession_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + deviceToken}},
		Body:      createSessBytes,
	})
	if codes.Code(outOfScopeGRPC.GRPCCode) != codes.PermissionDenied {
		t.Fatalf("read-only device calling CreateSession = %v, want PermissionDenied", codes.Code(outOfScopeGRPC.GRPCCode))
	}

	streamGRPC := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_stream_denied",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.EventService_SubscribeSessionEvents_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + deviceToken}},
	})
	if codes.Code(streamGRPC.GRPCCode) != codes.PermissionDenied || streamGRPC.ErrorCode != "grpc_method_not_allowed" {
		t.Fatalf("streaming RPC over blind relay = %+v, want PermissionDenied grpc_method_not_allowed", streamGRPC)
	}

	pairedGRPC := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_health_ok",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.HealthService_Check_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + deviceToken}},
		Body:      healthReqBytes,
	})
	if codes.Code(pairedGRPC.GRPCCode) != codes.OK {
		t.Fatalf("paired device HealthService.Check = %v (%s)", codes.Code(pairedGRPC.GRPCCode), pairedGRPC.GRPCMessage)
	}
	var remoteHealth turingv1.HealthCheckResponse
	if err := proto.Unmarshal(pairedGRPC.Body, &remoteHealth); err != nil {
		t.Fatalf("unmarshal HealthCheckResponse: %v", err)
	}
	relayComp := findProtoComponent(t, &remoteHealth, "blind_relay")
	if relayComp.GetState() != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_READY || relayComp.GetRequired() {
		t.Fatalf("blind_relay component = %+v, want optional READY", relayComp)
	}

	// (a4) ChatService/SendMessage over blind relay: requires idempotency_key + DEVICE_SCOPE_CHAT,
	// returns single-ack RunQueued ChatStreamEvent, and leaks zero plaintext to the relay!
	chatChallenge, err := deviceClient.CreatePairingChallenge(clientCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Remote Chat Phone",
		Scopes: []turingv1.DeviceScope{
			turingv1.DeviceScope_DEVICE_SCOPE_READ,
			turingv1.DeviceScope_DEVICE_SCOPE_CHAT,
		},
		TtlSeconds: 120,
	})
	if err != nil {
		t.Fatalf("CreatePairingChallenge (chat): %v", err)
	}
	chatDevPub, chatDevPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	chatPairSig := ed25519.Sign(chatDevPriv, repository.DevicePairingSignPayload(chatChallenge.GetChallengeId(), chatChallenge.GetChallengeNonce(), chatDevPub))
	chatPaired, err := deviceClient.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: chatChallenge.GetChallengeId(),
		PairingCode: chatChallenge.GetPairingCode(),
		PublicKey:   chatDevPub,
		Signature:   chatPairSig,
	})
	if err != nil {
		t.Fatalf("CompletePairing (chat): %v", err)
	}
	chatToken := chatPaired.GetAccessToken()

	const relayChatSentinel = "RELAY_CHAT_MESSAGE_SECRET_7744"
	noIdemSendBytes, _ := proto.Marshal(&turingv1.SendMessageRequest{
		SessionId:     seedSess.GetSessionId(),
		Content:       relayChatSentinel,
		ContentType:   "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
	})
	noIdemResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_send_no_idem",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.ChatService_SendMessage_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + chatToken}},
		Body:      noIdemSendBytes,
	})
	if codes.Code(noIdemResp.GRPCCode) != codes.InvalidArgument {
		t.Fatalf("SendMessage without idempotency_key over relay = %v, want InvalidArgument", codes.Code(noIdemResp.GRPCCode))
	}

	readOnlySendBytes, _ := proto.Marshal(&turingv1.SendMessageRequest{
		SessionId:      seedSess.GetSessionId(),
		Content:        relayChatSentinel,
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		IdempotencyKey: "idem-relay-readonly-1",
	})
	readOnlySendResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_send_readonly",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.ChatService_SendMessage_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + deviceToken}},
		Body:      readOnlySendBytes,
	})
	if codes.Code(readOnlySendResp.GRPCCode) != codes.PermissionDenied {
		t.Fatalf("read-only device SendMessage over relay = %v, want PermissionDenied", codes.Code(readOnlySendResp.GRPCCode))
	}

	desktopSendResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_send_desktop_key",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.ChatService_SendMessage_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer desktop-loopback-secret-key"}},
		Body:      readOnlySendBytes,
	})
	if codes.Code(desktopSendResp.GRPCCode) != codes.Unauthenticated {
		t.Fatalf("desktop key SendMessage over relay = %v, want Unauthenticated", codes.Code(desktopSendResp.GRPCCode))
	}

	chatSendBytes, _ := proto.Marshal(&turingv1.SendMessageRequest{
		SessionId:      seedSess.GetSessionId(),
		Content:        relayChatSentinel,
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		IdempotencyKey: "idem-relay-chat-1",
	})
	chatSendResp := roundTripRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "req_grpc_send_ok",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    turingv1.ChatService_SendMessage_FullMethodName,
		Headers:   map[string][]string{"Authorization": {"Bearer " + chatToken}},
		Body:      chatSendBytes,
	})
	if codes.Code(chatSendResp.GRPCCode) != codes.OK {
		t.Fatalf("paired chat device SendMessage over relay = %v (%s)", codes.Code(chatSendResp.GRPCCode), chatSendResp.GRPCMessage)
	}
	var queuedEvent turingv1.ChatStreamEvent
	if err := proto.Unmarshal(chatSendResp.Body, &queuedEvent); err != nil {
		t.Fatalf("unmarshal ChatStreamEvent: %v", err)
	}
	if queuedEvent.GetRunQueued() == nil || queuedEvent.GetRunQueued().GetRunId() == "" {
		t.Fatalf("SendMessage relay response missing RunQueued: %+v", &queuedEvent)
	}

	// (b) ZERO plaintext sentinels or bearer credentials observed on the blind relay wire!
	wireLog := spy.snapshot()
	for _, secret := range []string{
		shareableSentinel,
		privateSentinel,
		a2aSentinel,
		relayChatSentinel,
		mcpToken,
		a2aToken,
		deviceToken,
		chatToken,
		"desktop-loopback-secret-key",
		"turing.memory.search",
		"vaultquery",
	} {
		if strings.Contains(wireLog, secret) {
			t.Fatalf("ZERO-PLAINTEXT VIOLATION: blind relay observed %q in raw wire traffic", secret)
		}
	}

	// (c) Expired and revoked peer traffic fails closed.
	expClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              expiredPeer,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	expPayload, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_from_expired",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := expClient.Send(ctx, hub.Public(), expPayload, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	// Wait for hub poll loop to reject and delete the expired peer's envelope.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && relayStore.Status().TotalQueuedEnvelopes > 0 {
		time.Sleep(15 * time.Millisecond)
	}
	if relayStore.Status().TotalQueuedEnvelopes != 0 {
		t.Fatalf("expired peer envelope was not purged: %+v", relayStore.Status())
	}

	// Revoke activePeer through the hub bridge -> subsequent sends fail closed on the relay.
	if _, err := application.RelayBridge.RevokePeer(ctx, activePeer.ID); err != nil {
		t.Fatalf("RevokePeer: %v", err)
	}
	if _, err := peerClient.Send(ctx, hub.Public(), expPayload, 30*time.Second); err == nil {
		t.Fatal("revoked peer Send succeeded, want actor_revoked failure")
	}

	// (d) Relay outage degrades visibly in HealthService WITHOUT affecting local chat!
	spy.down.Store(true)
	outageObserved := false
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		hc, err := healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
		if err != nil {
			t.Fatalf("HealthService.Check during relay outage: %v", err)
		}
		comp := findProtoComponent(t, hc, "blind_relay")
		if comp.GetState() == turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR &&
			comp.GetReasonCode() == "relay_outage" &&
			hc.GetOk() &&
			hc.GetReadiness() == turingv1.ReadinessStatus_READINESS_STATUS_DEGRADED {
			outageObserved = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !outageObserved {
		hc, _ := healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
		t.Fatalf("expected visible blind_relay outage with ok=true readiness=DEGRADED, got %+v", hc)
	}

	// Local chat continues working normally during blind relay outage.
	localSess, err := sessionsClient.CreateSession(clientCtx, &turingv1.CreateSessionRequest{Title: "Local during outage"})
	if err != nil {
		t.Fatalf("local CreateSession during relay outage: %v", err)
	}
	sendCtx, cancelSend := context.WithCancel(clientCtx)
	defer cancelSend()
	sendStream, err := chatClient.SendMessage(sendCtx, &turingv1.SendMessageRequest{
		SessionId:     localSess.GetSessionId(),
		Content:       "Local chat works while blind relay is down",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
	})
	if err != nil {
		t.Fatalf("local SendMessage during relay outage: %v", err)
	}
	acceptedEvent, err := sendStream.Recv()
	if err != nil || acceptedEvent.GetRunId() == "" {
		t.Fatalf("local SendMessage first event = (%+v, %v)", acceptedEvent, err)
	}
	cancelSend()

	// Verify all four content-free blind_relay.* audit actions were recorded and projected cleanly.
	auditResp, err := auditClient.ListAuditEntries(clientCtx, &turingv1.ListAuditEntriesRequest{
		Page: &turingv1.PageRequest{Limit: 100},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	seenActions := map[string]bool{}
	for _, entry := range auditResp.GetEntries() {
		seenActions[entry.GetAction()] = true
		for _, secret := range []string{shareableSentinel, privateSentinel, a2aSentinel, mcpToken, a2aToken, deviceToken} {
			if strings.Contains(entry.String(), secret) {
				t.Fatalf("audit entry %s leaked secret %q", entry.GetAction(), secret)
			}
		}
	}
	for _, wantAction := range []string{
		"blind_relay.connected",
		"blind_relay.outage",
		"blind_relay.envelope.rejected",
		"blind_relay.peer.revoked",
	} {
		if !seenActions[wantAction] {
			t.Errorf("missing audit action %q (seen: %v)", wantAction, seenActions)
		}
	}
}
