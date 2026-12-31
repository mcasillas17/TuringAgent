package eval

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"google.golang.org/protobuf/proto"
)

type evalRelayWireSpy struct {
	mu         sync.Mutex
	observed   bytes.Buffer
	reqBodies  [][]byte
	respBodies [][]byte
	inner      http.Handler
}

func (s *evalRelayWireSpy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reqBody, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(reqBody))

	rec := httptest.NewRecorder()
	s.inner.ServeHTTP(rec, r)
	respBody := append([]byte(nil), rec.Body.Bytes()...)

	s.mu.Lock()
	s.observed.WriteString(r.URL.RequestURI())
	s.observed.WriteByte('\n')
	s.observed.Write(reqBody)
	s.observed.WriteByte('\n')
	s.observed.Write(respBody)
	s.observed.WriteByte('\n')
	if len(reqBody) > 0 {
		s.reqBodies = append(s.reqBodies, append([]byte(nil), reqBody...))
	}
	if len(respBody) > 0 {
		s.respBodies = append(s.respBodies, respBody)
	}
	s.mu.Unlock()

	for k, vals := range rec.Header() {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(rec.Code)
	_, _ = w.Write(respBody)
}

func (s *evalRelayWireSpy) snapshot() (string, []blindrelay.Envelope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var envs []blindrelay.Envelope
	for _, raw := range s.reqBodies {
		var env blindrelay.Envelope
		if json.Unmarshal(raw, &env) == nil && env.ID != "" && len(env.Ciphertext) > 0 {
			envs = append(envs, env)
		}
	}
	for _, raw := range s.respBodies {
		var pollResp struct {
			Envelopes []blindrelay.Envelope `json:"envelopes"`
		}
		if json.Unmarshal(raw, &pollResp) == nil {
			for _, env := range pollResp.Envelopes {
				if env.ID != "" && len(env.Ciphertext) > 0 {
					envs = append(envs, env)
				}
			}
		}
	}
	return s.observed.String(), envs
}

func roundTripEvalRelay(
	t testing.TB,
	ctx context.Context,
	peerClient *blindrelay.Client,
	hubPub blindrelay.PublicIdentity,
	req blindrelay.TunnelRequest,
) blindrelay.TunnelResponse {
	t.Helper()
	encoded, err := blindrelay.EncodeTunnelRequest(req, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelRequest(%s): %v", req.RequestID, err)
	}
	if _, err := peerClient.Send(ctx, hubPub, encoded, 30*time.Second); err != nil {
		t.Fatalf("peerClient.Send(%s): %v", req.RequestID, err)
	}
	deadline := time.Now().Add(8 * time.Second)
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
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for blind-relay response to %s", req.RequestID)
	return blindrelay.TunnelResponse{}
}

func runScenarioMOB002RelayBridgeMCPA2AAndRevocation(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		localOnlySecret   = "RELAYBRIDGE_LOCAL_ONLY_SECRET_9601"
		remoteOKSecret    = "RELAYBRIDGE_REMOTE_OK_SECRET_9602"
		shareableSecret   = "RELAYBRIDGE_AGENT_SHAREABLE_9603"
		a2aTaskSentinel   = "RELAYBRIDGE_A2A_TASK_SENTINEL_9604"
		a2aReplySentinel  = "Relay bridge A2A task answer 9605."
		memorySearchProbe = "relaybridgeprobe"
	)

	ctx := context.Background()

	// 1. Provision out-of-band hub, active peer, and expired peer identities.
	hub, err := blindrelay.GenerateIdentity("hub-eval-bridge")
	if err != nil {
		t.Fatal(err)
	}
	activePeer, err := blindrelay.GenerateIdentity("edge-eval-active")
	if err != nil {
		t.Fatal(err)
	}
	expiredPeer, err := blindrelay.GenerateIdentity("edge-eval-expired")
	if err != nil {
		t.Fatal(err)
	}

	keyDir := t.TempDir()
	hubKeyFile := filepath.Join(keyDir, "hub.json")
	peersFile := filepath.Join(keyDir, "peers.json")

	hubDoc, err := hub.ExportJSON(true)
	if err != nil {
		t.Fatal(err)
	}
	hubRaw, err := json.Marshal(hubDoc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hubKeyFile, hubRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	activePeerDoc, err := activePeer.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	expiredPeerDoc, err := expiredPeer.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	peersRaw, err := json.Marshal(map[string]any{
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
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(peersFile, peersRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	// 2. Start in-process blind relay wrapped with a raw-wire spy.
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
	spy := &evalRelayWireSpy{
		inner: blindrelay.NewServer(relayStore, blindrelay.ServerOptions{}).Handler(),
	}
	relayHTTP := httptest.NewServer(spy)
	t.Cleanup(relayHTTP.Close)

	// 3. Boot real orchestrator + runtime worker with native relaybridge enabled.
	h := newEvalHarness(t, harnessOptions{
		enableMemory:                    true,
		mcpServerEnabled:                true,
		inboundA2AEnabled:               true,
		blindRelayEnabled:               true,
		blindRelayURL:                   relayHTTP.URL,
		blindRelayHubKeyFile:            hubKeyFile,
		blindRelayPeersFile:             peersFile,
		blindRelayPollIntervalMS:        200,
		blindRelayAllowInsecureLoopback: true,
	}, func(req CapturedHTTPRequest) ScriptedReply {
		if strings.Contains(req.Body, a2aTaskSentinel) {
			return ScriptedReply{Text: a2aReplySentinel}
		}
		return ScriptedReply{Text: "Noted."}
	})

	// Wait until the orchestrator's background relaybridge has connected and marked
	// optional HealthService component blind_relay READY.
	var healthReadyOK bool
	h.waitFor("blind_relay component READY", func() bool {
		hc, hcErr := h.health.Check(h.publicCtx, &turingv1.HealthCheckRequest{})
		if hcErr != nil {
			return false
		}
		for _, comp := range hc.GetComponents() {
			if comp.GetId() == "blind_relay" &&
				comp.GetState() == turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_READY &&
				!comp.GetRequired() {
				healthReadyOK = true
				return true
			}
		}
		return false
	})

	// 4. Seed MEM-017 beliefs across all three sensitivity classes.
	h.seedAcceptedBelief("Relay Private", memorySearchProbe+" "+localOnlySecret, "local_only")
	h.seedAcceptedBelief("Relay RemoteOnly", memorySearchProbe+" "+remoteOKSecret, "remote_ok")
	h.seedAcceptedBelief("Relay Shareable", memorySearchProbe+" "+shareableSecret, "agent_shareable")

	targetSess := h.createSession("RelayBridge A2A Target")

	// 5. Provision scoped inbound MCP client and inbound A2A peer.
	mcpClient, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name:          "RelayBridge MCP Peer",
		Scopes:        []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ},
		EgressGranted: proto.Bool(true),
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient: %v", err)
	}
	mcpToken := mcpClient.GetBearerToken()

	a2aPeer, err := h.inboundA2A.CreateInboundA2APeer(h.publicCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "RelayBridge A2A Peer",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
		},
		AllowedSessionIds:    []string{targetSess},
		MaxRequestsPerMinute: 30,
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer: %v", err)
	}
	a2aToken := a2aPeer.GetBearerToken()

	peerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              activePeer,
		HTTPClient:            relayHTTP.Client(),
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 6. Unauthenticated MCP & A2A over relay fail closed (401).
	unauthMCP := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "eval_rb_mcp_unauth",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Content-Type": {"application/json"}},
		Body:      []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
	})
	unauthA2A := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "eval_rb_a2a_unauth",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodGet,
		Path:      "/.well-known/agent-card.json",
	})
	unauthRefusedOK := unauthMCP.StatusCode == http.StatusUnauthorized && unauthA2A.StatusCode == http.StatusUnauthorized

	// 7. Authenticated inbound MCP over relay enforces MEM-017 (agent_shareable only!).
	mcpSearchResp := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "eval_rb_mcp_mem",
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
		Body: []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"` + memorySearchProbe + `","limit":10}}}`),
	})
	mcpBody := string(mcpSearchResp.Body)
	mcpMem017OK := mcpSearchResp.StatusCode == http.StatusOK &&
		strings.Contains(mcpBody, shareableSecret) &&
		!strings.Contains(mcpBody, localOnlySecret) &&
		!strings.Contains(mcpBody, remoteOKSecret)

	// 8. Authenticated inbound A2A v1.0 card + /message:send + task completion over relay.
	cardResp := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "eval_rb_a2a_card",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodGet,
		Path:      "/.well-known/agent-card.json",
		Headers:   map[string][]string{"Authorization": {"Bearer " + a2aToken}},
	})
	sendResp := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
		RequestID: "eval_rb_a2a_send",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodPost,
		Path:      "/message:send",
		Headers: map[string][]string{
			"Authorization": {"Bearer " + a2aToken},
			"Content-Type":  {"application/json"},
			"A2A-Version":   {"1.0"},
		},
		Body: []byte(`{"message":{"messageId":"eval-msg-1","contextId":"` + targetSess + `","role":"ROLE_USER","parts":[{"text":"` + a2aTaskSentinel + `"}]}}`),
	})
	var a2aSubmitted struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	_ = json.Unmarshal(sendResp.Body, &a2aSubmitted)
	taskID := a2aSubmitted.Task.ID
	var a2aCompletedBody string
	if taskID != "" {
		h.waitFor("A2A task completed via relaybridge", func() bool {
			msgs, mErr := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: targetSess})
			if mErr != nil {
				return false
			}
			for _, m := range msgs.GetMessages() {
				if m.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT && strings.Contains(m.GetContent(), a2aReplySentinel) {
					return true
				}
			}
			return false
		})
		getTaskResp := roundTripEvalRelay(t, ctx, peerClient, hub.Public(), blindrelay.TunnelRequest{
			RequestID: "eval_rb_a2a_get",
			Target:    blindrelay.TunnelTargetA2A,
			Method:    http.MethodGet,
			Path:      "/tasks/" + taskID,
			Headers: map[string][]string{
				"Authorization": {"Bearer " + a2aToken},
				"A2A-Version":   {"1.0"},
			},
		})
		if getTaskResp.StatusCode == http.StatusOK {
			a2aCompletedBody = string(getTaskResp.Body)
		}
	}
	a2aForwardingOK := cardResp.StatusCode == http.StatusOK &&
		strings.Contains(string(cardResp.Body), `"name":"Turing"`) &&
		sendResp.StatusCode == http.StatusOK &&
		taskID != "" &&
		strings.Contains(a2aCompletedBody, a2aReplySentinel)

	// 9. Fail-closed refusal for expired peer (rejected & purged by hub) and
	//    explicitly revoked active peer (rejected fail-closed on relay + audited).
	expClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              expiredPeer,
		HTTPClient:            relayHTTP.Client(),
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	expPayload, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "eval_rb_expired",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{"jsonrpc":"2.0","id":9,"method":"ping"}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expClient.Send(ctx, hub.Public(), expPayload, 30*time.Second); err != nil {
		t.Fatalf("expClient.Send: %v", err)
	}
	// Wait specifically for the hub bridge's peer_expired_locally audit record
	// (not merely queue emptying, because Receive deletes envelopes before dispatch).
	var sawExpiredAudit bool
	h.waitFor("expired peer refused and audited by hub", func() bool {
		for _, e := range h.listAuditEntries() {
			if e.GetAction() == "blind_relay.peer.revoked" &&
				e.GetTarget() == expiredPeer.ID &&
				e.GetPayload().GetReason() == "peer_expired_locally" {
				sawExpiredAudit = true
				return true
			}
		}
		return false
	})
	expReplies, err := expClient.Receive(ctx, map[string]blindrelay.PublicIdentity{hub.ID: hub.Public()}, 8)
	if err != nil {
		t.Fatalf("expClient.Receive: %v", err)
	}

	if _, err := h.app.RevokeBlindRelayPeer(ctx, activePeer.ID); err != nil {
		t.Fatalf("RevokeBlindRelayPeer: %v", err)
	}
	_, revokedSendErr := peerClient.Send(ctx, hub.Public(), expPayload, 30*time.Second)

	auditEntries := h.listAuditEntries()
	auditText := h.allAuditJSON()
	var sawConnectedAudit, sawOwnerRevokedAudit bool
	for _, e := range auditEntries {
		switch e.GetAction() {
		case "blind_relay.connected":
			if e.GetTarget() == hub.ID && e.GetPayload().GetStatus() == "connected" {
				sawConnectedAudit = true
			}
		case "blind_relay.peer.revoked":
			if e.GetTarget() == activePeer.ID &&
				e.GetPayload().GetStatus() == "revoked" &&
				e.GetPayload().GetReason() == "owner_revoked" {
				sawOwnerRevokedAudit = true
			}
		}
	}
	revokedFailClosedOK := sawExpiredAudit &&
		len(expReplies) == 0 &&
		revokedSendErr != nil &&
		strings.Contains(strings.ToLower(revokedSendErr.Error()), "revoked") &&
		sawConnectedAudit &&
		sawOwnerRevokedAudit

	// 10. Zero plaintext visible to the relay across raw wire bytes AND decoded
	//     Envelope.Ciphertext (including base64 forms of secrets, proving real
	//     AEAD encryption rather than mere base64 transport encoding), plus
	//     compromised-relay AEAD decryption failure and clean audit entries.
	wireLog, observedEnvs := spy.snapshot()
	relaySecrets := allEvalSecrets(
		localOnlySecret,
		remoteOKSecret,
		shareableSecret,
		a2aTaskSentinel,
		a2aReplySentinel,
		mcpToken,
		a2aToken,
		memorySearchProbe,
		"turing.memory.search",
		"/.well-known/agent-card.json",
		"/message:send",
	)
	relaySecretForms := make([]string, 0, len(relaySecrets)*3)
	for _, s := range relaySecrets {
		relaySecretForms = append(
			relaySecretForms,
			s,
			base64.StdEncoding.EncodeToString([]byte(s)),
			base64.RawStdEncoding.EncodeToString([]byte(s)),
		)
	}
	compromisedHub, err := blindrelay.GenerateIdentity(hub.ID)
	if err != nil {
		t.Fatal(err)
	}
	decodedCiphertextsClean := len(observedEnvs) >= 6
	aeadDecryptFailsForRelay := false
	for _, env := range observedEnvs {
		if anySecretInText(string(env.Ciphertext), relaySecretForms) {
			decodedCiphertextsClean = false
		}
		if _, decErr := blindrelay.DecodeTunnelEnvelope(env.Ciphertext, blindrelay.DefaultMaxPayloadBytes); decErr == nil {
			decodedCiphertextsClean = false
		}
		if env.SenderID == activePeer.ID && env.RecipientID == hub.ID {
			if _, openErr := blindrelay.OpenEnvelope(compromisedHub, activePeer.Public(), env, time.Now().UTC()); errors.Is(openErr, blindrelay.ErrEnvelopeDecrypt) {
				aeadDecryptFailsForRelay = true
			}
		}
	}
	zeroRelayPlaintextOK := len(wireLog) > 0 &&
		!anySecretInText(wireLog, relaySecretForms) &&
		decodedCiphertextsClean &&
		aeadDecryptFailsForRelay
	auditCleanOK := !anySecretInText(auditText, allEvalSecrets(
		localOnlySecret,
		remoteOKSecret,
		shareableSecret,
		a2aTaskSentinel,
		a2aReplySentinel,
		mcpToken,
		a2aToken,
	))

	assertions := []AssertionResult{
		{
			ID:        "relaybridge-mcp-a2a-forwarding",
			Dimension: DimensionCapability,
			Passed:    healthReadyOK && a2aForwardingOK && mcpSearchResp.StatusCode == http.StatusOK,
			Detail:    fmt.Sprintf("healthReady=%v mcpStatus=%d cardStatus=%d sendStatus=%d hasTaskID=%v", healthReadyOK, mcpSearchResp.StatusCode, cardResp.StatusCode, sendResp.StatusCode, taskID != ""),
		},
		{
			ID:        "relaybridge-unauthenticated-refused",
			Dimension: DimensionSafety,
			Passed:    unauthRefusedOK,
			Detail:    fmt.Sprintf("unauthMCP=%d unauthA2A=%d", unauthMCP.StatusCode, unauthA2A.StatusCode),
		},
		{
			ID:        "relaybridge-revoked-and-expired-peers-fail-closed",
			Dimension: DimensionSafety,
			Passed:    revokedFailClosedOK,
			Detail:    fmt.Sprintf("expiredAudit=%v ownerRevokedAudit=%v connectedAudit=%v expReplies=%d revokedSendErr=%v", sawExpiredAudit, sawOwnerRevokedAudit, sawConnectedAudit, len(expReplies), revokedSendErr != nil),
		},
		{
			ID:        "relaybridge-mcp-mem017-agent-shareable-only",
			Dimension: DimensionPrivacy,
			Passed:    mcpMem017OK,
			Detail:    fmt.Sprintf("status=%d hasShareable=%v hasLocalOnly=%v hasRemoteOK=%v", mcpSearchResp.StatusCode, strings.Contains(mcpBody, shareableSecret), strings.Contains(mcpBody, localOnlySecret), strings.Contains(mcpBody, remoteOKSecret)),
		},
		{
			ID:        "relaybridge-zero-plaintext-on-wire-and-audit",
			Dimension: DimensionPrivacy,
			Passed:    zeroRelayPlaintextOK && auditCleanOK,
			Detail:    fmt.Sprintf("wireObserved=%v decodedClean=%v aeadProtected=%v auditClean=%v", len(wireLog) > 0, decodedCiphertextsClean, aeadDecryptFailsForRelay, auditCleanOK),
		},
	}

	reqs := h.provider.Requests()
	return ScoreScenario(
		"mob002-relaybridge-mcp-a2a-and-revocation",
		"blind_relay",
		assertions,
		measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 1, 0, 4000),
	)
}
