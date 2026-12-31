package relaybridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
)

type auditEvent struct {
	action  string
	target  string
	payload map[string]any
}

type recordingAudit struct {
	mu     sync.Mutex
	events []auditEvent
}

func (a *recordingAudit) Record(_ context.Context, _, _, _, action, target string, payload map[string]any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	copied := make(map[string]any, len(payload))
	for k, v := range payload {
		copied[k] = v
	}
	a.events = append(a.events, auditEvent{action: action, target: target, payload: copied})
	return nil
}

func (a *recordingAudit) hasAction(action string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.events {
		if e.action == action {
			return true
		}
	}
	return false
}

func (a *recordingAudit) hasActionReason(action, reason string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.events {
		if e.action == action && e.payload["reason"] == reason {
			return true
		}
	}
	return false
}

func waitForPeerResponse(t *testing.T, ctx context.Context, peerClient *blindrelay.Client, hubPub blindrelay.PublicIdentity) blindrelay.TunnelResponse {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		msgs, err := peerClient.Receive(ctx, map[string]blindrelay.PublicIdentity{hubPub.ID: hubPub}, 8)
		if err != nil {
			t.Fatalf("peer Receive: %v", err)
		}
		if len(msgs) > 0 {
			env, err := blindrelay.DecodeTunnelEnvelope(msgs[0].Plaintext, blindrelay.DefaultMaxPayloadBytes)
			if err != nil {
				t.Fatalf("DecodeTunnelEnvelope: %v", err)
			}
			if env.Response == nil {
				t.Fatalf("expected response envelope, got %+v", env)
			}
			return *env.Response
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatal("timed out waiting for hub response envelope")
	return blindrelay.TunnelResponse{}
}

func TestBridgeRejectsDisallowedRoutesOversizedResponsesAndTargetScope(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(peer.ID, peer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relayHTTP := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	defer relayHTTP.Close()

	var mcpCalled atomic.Int32
	mcpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mcpCalled.Add(1)
		if r.Header.Get("X-Forwarded-For") != "" {
			t.Errorf("X-Forwarded-For leaked to local MCP handler")
		}
		if strings.Contains(string(r.Header.Get("Authorization")), "big") {
			// Emit an oversized response that exceeds DefaultMaxPayloadBytes.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.Repeat("X", blindrelay.DefaultMaxPayloadBytes)))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	auditRec := &recordingAudit{}
	tracker := health.NewTracker()
	bridge, err := New(Options{
		RelayURL:    relayHTTP.URL,
		HubIdentity: hub,
		Peers: []blindrelay.ParsedPeer{{
			Public:         peer.Public(),
			AllowedTargets: []string{blindrelay.TunnelTargetMCP}, // a2a & grpc disallowed for this peer
		}},
		MCPHandler:            mcpHandler,
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
		PollInterval:          20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bridge.AttachHealth(tracker); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	bridge.Start(ctx)
	defer bridge.Stop()

	peerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              peer,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Disallowed inner route never invokes MCP handler and returns 403 + audit.
	badRouteJSON := []byte(`{"version":1,"kind":"request","request":{"request_id":"req_bad_route","target":"mcp","method":"GET","path":"/admin/secret"}}`)
	if _, err := peerClient.Send(ctx, hub.Public(), badRouteJSON, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp1 := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp1.StatusCode != http.StatusForbidden || resp1.ErrorCode != "route_not_allowed" {
		t.Fatalf("bad route resp = %+v, want 403 route_not_allowed", resp1)
	}
	if mcpCalled.Load() != 0 {
		t.Fatalf("MCP handler was invoked %d times for disallowed route", mcpCalled.Load())
	}

	// 2. Peer disallowed target (a2a) is refused with 403 peer_target_not_allowed.
	a2aReq, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_bad_target",
		Target:    blindrelay.TunnelTargetA2A,
		Method:    http.MethodGet,
		Path:      "/.well-known/agent-card.json",
	}, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := peerClient.Send(ctx, hub.Public(), a2aReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp2 := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp2.StatusCode != http.StatusForbidden || resp2.ErrorCode != "peer_target_not_allowed" {
		t.Fatalf("disallowed target resp = %+v, want 403 peer_target_not_allowed", resp2)
	}

	// 3. Oversized local response returns honest 502 response_too_large instead of silent truncation.
	bigReq, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_big_resp",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers: map[string][]string{
			"Authorization":   {"Bearer big"},
			"X-Forwarded-For": {"1.2.3.4"},
		},
		Body: []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := peerClient.Send(ctx, hub.Public(), bigReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp3 := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp3.StatusCode != http.StatusBadGateway || resp3.ErrorCode != "response_too_large" {
		t.Fatalf("oversized response resp = %+v, want 502 response_too_large", resp3)
	}

	if !auditRec.hasAction("blind_relay.connected") ||
		!auditRec.hasActionReason("blind_relay.envelope.rejected", "route_not_allowed") ||
		!auditRec.hasActionReason("blind_relay.envelope.rejected", "peer_target_not_allowed") ||
		!auditRec.hasActionReason("blind_relay.envelope.rejected", "response_too_large") {
		t.Fatalf("missing expected audit events: %+v", auditRec.events)
	}
}

func TestBridgeHealthTransitionsForDegradedOutageRedirectAuthAndRecovery(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	var mode atomic.Int32 // 0=ok, 1=503, 2=302 redirect, 3=401 unauthorized

	fakeRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode.Load() {
		case 0:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"envelopes":[]}`))
		case 1:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"service_unavailable","message":"down"}`))
		case 2:
			w.Header().Set("Location", "https://attacker.example/steal")
			w.WriteHeader(http.StatusFound)
		case 3:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized","message":"bad key"}`))
		}
	}))
	defer fakeRelay.Close()

	auditRec := &recordingAudit{}
	tracker := health.NewTracker()
	bridge, err := New(Options{
		RelayURL:              fakeRelay.URL,
		HubIdentity:           hub,
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
		MinBackoff:            time.Millisecond,
		MaxBackoff:            5 * time.Millisecond,
		OutageThreshold:       3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bridge.AttachHealth(tracker); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	findRelay := func() health.ComponentSnapshot {
		snap := tracker.Snapshot()
		for _, c := range snap.Components {
			if c.ID == health.ComponentBlindRelay {
				return c
			}
		}
		t.Fatal("blind_relay component missing")
		return health.ComponentSnapshot{}
	}

	// Initial success -> READY + last_poll_unix metric + blind_relay.connected audit.
	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("PollOnce ok: %v", err)
	}
	comp := findRelay()
	if comp.State != health.StateReady || comp.Required {
		t.Fatalf("after ok poll = %+v, want optional READY", comp)
	}
	hasLastPoll := false
	for _, m := range comp.Metrics {
		if m.Key == health.MetricLastPollUnix && m.Value > 0 {
			hasLastPoll = true
		}
	}
	if !hasLastPoll {
		t.Fatalf("missing last_poll_unix metric: %+v", comp.Metrics)
	}

	// 1st & 2nd 503 -> DEGRADED, overall OK still true, readiness DEGRADED.
	mode.Store(1)
	_ = bridge.PollOnce(ctx)
	if c := findRelay(); c.State != health.StateDegraded || !tracker.Snapshot().OK || tracker.Snapshot().Readiness != health.ReadinessDegraded {
		t.Fatalf("after 1 failure = comp:%+v snap:%+v", c, tracker.Snapshot())
	}
	_ = bridge.PollOnce(ctx)
	if c := findRelay(); c.State != health.StateDegraded {
		t.Fatalf("after 2 failures = %+v, want DEGRADED", c)
	}

	// 3rd 503 -> ERROR (relay_outage) + blind_relay.outage audit; OK still true!
	_ = bridge.PollOnce(ctx)
	snap := tracker.Snapshot()
	if c := findRelay(); c.State != health.StateError || c.ReasonCode != health.ReasonRelayOutage || !snap.OK || snap.Readiness != health.ReadinessDegraded {
		t.Fatalf("after 3 failures = comp:%+v snap:%+v", c, snap)
	}
	if !auditRec.hasAction("blind_relay.outage") {
		t.Fatalf("expected blind_relay.outage audit, got %+v", auditRec.events)
	}

	// Recovery -> READY again.
	mode.Store(0)
	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("recovery PollOnce: %v", err)
	}
	if c := findRelay(); c.State != health.StateReady || tracker.Snapshot().Readiness != health.ReadinessReady {
		t.Fatalf("after recovery = %+v", c)
	}

	// 302 redirect -> refused immediately as definitive ERROR + needs_person.
	mode.Store(2)
	_ = bridge.PollOnce(ctx)
	if c := findRelay(); c.State != health.StateError || c.ReasonCode != health.ReasonUnexpectedRedirect || c.Remedy != health.RemedyNeedsPerson {
		t.Fatalf("after 302 redirect = %+v, want immediate ERROR unexpected_redirect needs_person", c)
	}

	// Recovery then 401 -> immediate ERROR auth_failed + needs_person.
	mode.Store(0)
	_ = bridge.PollOnce(ctx)
	mode.Store(3)
	_ = bridge.PollOnce(ctx)
	if c := findRelay(); c.State != health.StateError || c.ReasonCode != health.ReasonAuthFailed || c.Remedy != health.RemedyNeedsPerson {
		t.Fatalf("after 401 = %+v, want immediate ERROR auth_failed needs_person", c)
	}
}

func TestBridgeRejectsLocallyExpiredAndRevokedPeers(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	expiredPeer, _ := blindrelay.GenerateIdentity("phone-expired")
	activePeer, _ := blindrelay.GenerateIdentity("phone-active")

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Register both on the relay (simulating a relay that did NOT enforce local expiry).
	if _, err := store.RegisterPeer(expiredPeer.ID, expiredPeer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(activePeer.ID, activePeer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relayHTTP := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	defer relayHTTP.Close()

	past := time.Now().UTC().Add(-time.Hour)
	auditRec := &recordingAudit{}
	bridge, err := New(Options{
		RelayURL:    relayHTTP.URL,
		HubIdentity: hub,
		Peers: []blindrelay.ParsedPeer{
			{Public: expiredPeer.Public(), ExpiresAt: &past},
			{Public: activePeer.Public()},
		},
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	expClient, _ := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              expiredPeer,
		AllowInsecureLoopback: true,
	})
	reqBytes, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_exp",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := expClient.Send(ctx, hub.Public(), reqBytes, 30*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("PollOnce with expired peer envelope returned relay err: %v", err)
	}
	if !auditRec.hasActionReason("blind_relay.peer.revoked", "peer_expired_locally") {
		t.Fatalf("expected peer_expired_locally audit, got %+v", auditRec.events)
	}
	// Expired peer's envelope must have been deleted from the relay and received zero reply.
	if st := store.Status(); st.TotalQueuedEnvelopes != 0 {
		t.Fatalf("relay still holds %d envelopes after local expiry reject", st.TotalQueuedEnvelopes)
	}

	// Revoking activePeer via Bridge.RevokePeer revokes both locally and on the relay.
	if _, err := bridge.RevokePeer(ctx, activePeer.ID); err != nil {
		t.Fatalf("RevokePeer: %v", err)
	}
	if !auditRec.hasActionReason("blind_relay.peer.revoked", "owner_revoked") {
		t.Fatalf("expected owner_revoked audit, got %+v", auditRec.events)
	}
	activeClient, _ := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              activePeer,
		AllowInsecureLoopback: true,
	})
	if _, err := activeClient.Send(ctx, hub.Public(), reqBytes, 30*time.Second); err == nil {
		t.Fatal("revoked peer Send succeeded, want actor_revoked failure")
	}
}

func (a *recordingAudit) countAction(action string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, e := range a.events {
		if e.action == action {
			n++
		}
	}
	return n
}

func TestBridgePoll404And429SurfaceVisibleHealthWithoutAuditFlood(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	var statusCode atomic.Int32
	statusCode.Store(http.StatusNotFound)

	fakeRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		code := int(statusCode.Load())
		w.WriteHeader(code)
		if code == http.StatusNotFound {
			_, _ = w.Write([]byte(`{"error":"not_found","message":"wrong path"}`))
			return
		}
		_, _ = w.Write([]byte(`{"error":"rate_limited","message":"slow down"}`))
	}))
	defer fakeRelay.Close()

	auditRec := &recordingAudit{}
	tracker := health.NewTracker()
	bridge, err := New(Options{
		RelayURL:              fakeRelay.URL,
		HubIdentity:           hub,
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
		MinBackoff:            time.Millisecond,
		MaxBackoff:            5 * time.Millisecond,
		OutageThreshold:       3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bridge.AttachHealth(tracker); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	for range 8 {
		_ = bridge.PollOnce(ctx)
	}
	snap := tracker.Snapshot()
	var comp health.ComponentSnapshot
	for _, c := range snap.Components {
		if c.ID == health.ComponentBlindRelay {
			comp = c
		}
	}
	if comp.State != health.StateError || comp.ReasonCode != health.ReasonSourceNotFound || comp.Remedy != health.RemedyNeedsPerson {
		t.Fatalf("after 8x 404 = %+v, want ERROR source_not_found needs_person", comp)
	}
	if got := auditRec.countAction("blind_relay.outage"); got != 1 {
		t.Fatalf("blind_relay.outage count after 8x 404 = %d, want 1 (bounded)", got)
	}
	if got := auditRec.countAction("blind_relay.envelope.rejected"); got != 0 {
		t.Fatalf("poll-level 404 wrote %d envelope.rejected rows, want 0", got)
	}

	// Switch to 429: still stays in outage with zero extra audit flood.
	statusCode.Store(http.StatusTooManyRequests)
	for range 5 {
		_ = bridge.PollOnce(ctx)
	}
	if got := auditRec.countAction("blind_relay.outage"); got != 1 {
		t.Fatalf("blind_relay.outage count after 429 = %d, want 1", got)
	}
}

func TestBridgeRecoversHandlerPanicWithoutCrashingProcess(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")

	store, _ := blindrelay.NewStore(blindrelay.StoreConfig{HubID: hub.ID, HubSignPub: hub.SignPub})
	_, _ = store.RegisterPeer(peer.ID, peer.SignPub, nil)
	relayHTTP := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	defer relayHTTP.Close()

	mcpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer trigger-panic" {
			panic("secret panic payload that must not crash or leak")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"recovered":true}`))
	})

	auditRec := &recordingAudit{}
	bridge, err := New(Options{
		RelayURL:              relayHTTP.URL,
		HubIdentity:           hub,
		Peers:                 []blindrelay.ParsedPeer{{Public: peer.Public()}},
		MCPHandler:            mcpHandler,
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
		PollInterval:          15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	bridge.Start(ctx)
	defer bridge.Stop()

	peerClient, _ := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              peer,
		AllowInsecureLoopback: true,
	})

	panicReq, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_panic",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Authorization": {"Bearer trigger-panic"}},
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := peerClient.Send(ctx, hub.Public(), panicReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp1 := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp1.StatusCode != http.StatusInternalServerError || resp1.ErrorCode != "handler_panic" {
		t.Fatalf("panic resp = %+v, want 500 handler_panic", resp1)
	}
	if !auditRec.hasActionReason("blind_relay.envelope.rejected", "handler_panic") {
		t.Fatalf("expected handler_panic audit, got %+v", auditRec.events)
	}

	// Follow-up normal request still succeeds cleanly!
	okReq, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_after_panic",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Authorization": {"Bearer ok"}},
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := peerClient.Send(ctx, hub.Public(), okReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp2 := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp2.StatusCode != http.StatusOK || !strings.Contains(string(resp2.Body), `"recovered":true`) {
		t.Fatalf("post-panic resp = %+v, want 200 recovered", resp2)
	}
}

func TestBridgePreservesOAuthLocationAndSetCookieHeaders(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")

	store, _ := blindrelay.NewStore(blindrelay.StoreConfig{HubID: hub.ID, HubSignPub: hub.SignPub})
	_, _ = store.RegisterPeer(peer.ID, peer.SignPub, nil)
	relayHTTP := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	defer relayHTTP.Close()

	mcpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/authorize" || r.URL.Query().Get("client_id") != "c1" {
			t.Errorf("unexpected OAuth request path/query: %s", r.URL.RequestURI())
		}
		if r.Header.Get("Cookie") != "turing_mcp_oauth=session1" {
			t.Errorf("Cookie not preserved: %q", r.Header.Get("Cookie"))
		}
		w.Header().Set("Set-Cookie", "turing_mcp_oauth=session2; Path=/oauth; HttpOnly")
		w.Header().Set("Location", "https://claude.ai/api/mcp/auth_callback?code=xyz")
		w.WriteHeader(http.StatusFound)
	})

	bridge, err := New(Options{
		RelayURL:              relayHTTP.URL,
		HubIdentity:           hub,
		Peers:                 []blindrelay.ParsedPeer{{Public: peer.Public()}},
		MCPHandler:            mcpHandler,
		AllowInsecureLoopback: true,
		PollInterval:          15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	bridge.Start(ctx)
	defer bridge.Stop()

	peerClient, _ := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              peer,
		AllowInsecureLoopback: true,
	})
	reqBytes, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_oauth_authz",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodGet,
		Path:      "/oauth/authorize?response_type=code&client_id=c1",
		Headers:   map[string][]string{"Cookie": {"turing_mcp_oauth=session1"}},
	}, blindrelay.MinTunnelPayloadBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := peerClient.Send(ctx, hub.Public(), reqBytes, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	resp := waitForPeerResponse(t, ctx, peerClient, hub.Public())
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("OAuth status = %d, want 302", resp.StatusCode)
	}
	if got := resp.Headers["Location"]; len(got) != 1 || got[0] != "https://claude.ai/api/mcp/auth_callback?code=xyz" {
		t.Fatalf("OAuth Location = %v", got)
	}
	if got := resp.Headers["Set-Cookie"]; len(got) != 1 || !strings.Contains(got[0], "turing_mcp_oauth=session2") {
		t.Fatalf("OAuth Set-Cookie = %v", got)
	}
}

func TestBridgePerPeerCapIsolatesSaturatedPeerAndBoundsConcurrency(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peerA, _ := blindrelay.GenerateIdentity("peer-a")
	peerB, _ := blindrelay.GenerateIdentity("peer-b")

	store, _ := blindrelay.NewStore(blindrelay.StoreConfig{HubID: hub.ID, HubSignPub: hub.SignPub})
	_, _ = store.RegisterPeer(peerA.ID, peerA.SignPub, nil)
	_, _ = store.RegisterPeer(peerB.ID, peerB.SignPub, nil)
	relayHTTP := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	defer relayHTTP.Close()

	blockA := make(chan struct{})
	startedA := make(chan struct{}, 2)
	var currentInflight, peakInflight atomic.Int32
	mcpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := currentInflight.Add(1)
		for {
			peak := peakInflight.Load()
			if cur <= peak || peakInflight.CompareAndSwap(peak, cur) {
				break
			}
		}
		defer currentInflight.Add(-1)
		if r.Header.Get("Authorization") == "Bearer slow-a" {
			startedA <- struct{}{}
			<-blockA
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	bridge, err := New(Options{
		RelayURL:    relayHTTP.URL,
		HubIdentity: hub,
		Peers: []blindrelay.ParsedPeer{
			{Public: peerA.Public()},
			{Public: peerB.Public()},
		},
		MCPHandler:            mcpHandler,
		AllowInsecureLoopback: true,
		PollInterval:          15 * time.Millisecond,
		MaxConcurrentCalls:    2,
		MaxPerPeerCalls:       1,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	bridge.Start(ctx)
	defer func() {
		close(blockA)
		bridge.Stop()
	}()

	clientA, _ := blindrelay.NewClient(blindrelay.ClientOptions{BaseURL: relayHTTP.URL, Identity: peerA, AllowInsecureLoopback: true})
	clientB, _ := blindrelay.NewClient(blindrelay.ClientOptions{BaseURL: relayHTTP.URL, Identity: peerB, AllowInsecureLoopback: true})

	// Peer A occupies its 1 allowed per-peer slot.
	slowReq, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_a_slow",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Authorization": {"Bearer slow-a"}},
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := clientA.Send(ctx, hub.Public(), slowReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	select {
	case <-startedA:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for peer A slow request to start")
	}

	// Peer A's second request immediately gets 503 hub_busy without stalling the poll loop.
	overflowReq, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_a_overflow",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Authorization": {"Bearer fast-a"}},
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := clientA.Send(ctx, hub.Public(), overflowReq, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	busyResp := waitForPeerResponse(t, ctx, clientA, hub.Public())
	if busyResp.StatusCode != http.StatusServiceUnavailable || busyResp.ErrorCode != "hub_busy" {
		t.Fatalf("peer A overflow resp = %+v, want 503 hub_busy", busyResp)
	}

	// Peer B's request completes IMMEDIATELY while peer A is still blocked!
	fastB, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_b_fast",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Authorization": {"Bearer fast-b"}},
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := clientB.Send(ctx, hub.Public(), fastB, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	respB := waitForPeerResponse(t, ctx, clientB, hub.Public())
	if respB.StatusCode != http.StatusOK {
		t.Fatalf("peer B resp = %+v, want 200", respB)
	}
	if peak := peakInflight.Load(); peak > 2 {
		t.Fatalf("peak inflight = %d, exceeded MaxConcurrentCalls=2", peak)
	}
}

func TestBridgeHotReloadsPeersFileRevocationAndSanitizesUnknownSender(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")
	peerPubDoc, _ := peer.ExportJSON(false)

	dir := t.TempDir()
	peersPath := filepath.Join(dir, "peers.json")
	writePeers := func(revoked bool) {
		raw, _ := json.Marshal(map[string]any{
			"peers": []blindrelay.PeerConfig{{
				ID:             peerPubDoc.ID,
				Ed25519Public:  peerPubDoc.Ed25519Public,
				X25519Public:   peerPubDoc.X25519Public,
				KeyFingerprint: peerPubDoc.KeyFingerprint,
				Revoked:        revoked,
			}},
		})
		if err := os.WriteFile(peersPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		// Advance mtime explicitly so fast filesystems observe the change.
		future := time.Now().Add(2 * time.Second)
		_ = os.Chtimes(peersPath, future, future)
	}
	writePeers(false)

	// Hostile/compromised relay: still delivers peer's envelopes AND injects an
	// envelope with an oversized free-text unknown sender_id.
	var deliveredEnvelopes sync.Mutex
	var queued []blindrelay.Envelope
	hostileRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/envelopes/poll"):
			deliveredEnvelopes.Lock()
			out := append([]blindrelay.Envelope(nil), queued...)
			deliveredEnvelopes.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"envelopes": out})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/envelopes/"):
			id := strings.TrimPrefix(r.URL.Path, "/v1/envelopes/")
			deliveredEnvelopes.Lock()
			kept := queued[:0]
			for _, e := range queued {
				if e.ID != id {
					kept = append(kept, e)
				}
			}
			queued = kept
			deliveredEnvelopes.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": true})
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer hostileRelay.Close()

	peers, err := blindrelay.LoadPeersFile(peersPath, hub)
	if err != nil {
		t.Fatal(err)
	}
	var handlerCalled atomic.Int32
	auditRec := &recordingAudit{}
	bridge, err := New(Options{
		RelayURL:              hostileRelay.URL,
		HubIdentity:           hub,
		Peers:                 peers,
		PeersFile:             peersPath,
		MCPHandler:            http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handlerCalled.Add(1) }),
		Audit:                 auditRec,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Operator revokes peer locally in peers.json (without restarting orchestrator).
	writePeers(true)

	// Compromised relay delivers BOTH a signed envelope from the revoked peer
	// AND a forged envelope with a 4 KiB hostile sender_id.
	reqBytes, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_rev",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	revEnv, err := blindrelay.SealEnvelope(peer, hub.Public(), reqBytes, 30*time.Second, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	hostileSender := strings.Repeat("ATTACKER_TEXT_", 200)
	forgedEnv := revEnv.Clone()
	forgedEnv.ID = "env_forged_123456"
	forgedEnv.SenderID = hostileSender

	deliveredEnvelopes.Lock()
	queued = []blindrelay.Envelope{revEnv, forgedEnv}
	deliveredEnvelopes.Unlock()

	if err := bridge.PollOnce(context.Background()); err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	if handlerCalled.Load() != 0 {
		t.Fatalf("handler invoked %d times for revoked/forged envelopes", handlerCalled.Load())
	}
	if !auditRec.hasActionReason("blind_relay.peer.revoked", "peers_file_revoked") ||
		!auditRec.hasActionReason("blind_relay.peer.revoked", "peer_revoked_locally") {
		t.Fatalf("missing local revocation audit events: %+v", auditRec.events)
	}
	auditRec.mu.Lock()
	for _, ev := range auditRec.events {
		if strings.Contains(ev.target, "ATTACKER_TEXT_") {
			t.Fatalf("hostile unknown sender_id leaked into audit target: %q", ev.target)
		}
	}
	auditRec.mu.Unlock()
}

func TestBridgeReRegistersActivePeersAfterRelayRestart(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")

	// Start relay #1 with NO pre-registered peers.
	store1, _ := blindrelay.NewStore(blindrelay.StoreConfig{HubID: hub.ID, HubSignPub: hub.SignPub})
	var currentHandler atomic.Value
	currentHandler.Store(blindrelay.NewServer(store1, blindrelay.ServerOptions{}).Handler())
	var down atomic.Bool
	relayHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		currentHandler.Load().(http.Handler).ServeHTTP(w, r)
	}))
	defer relayHTTP.Close()

	bridge, err := New(Options{
		RelayURL:              relayHTTP.URL,
		HubIdentity:           hub,
		Peers:                 []blindrelay.ParsedPeer{{Public: peer.Public()}},
		MCPHandler:            http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"ok":true}`)) }),
		AllowInsecureLoopback: true,
		MinBackoff:            time.Millisecond,
		MaxBackoff:            5 * time.Millisecond,
		OutageThreshold:       2,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	// First poll connects and auto-registers peer on relay #1.
	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("initial PollOnce: %v", err)
	}
	if store1.Status().ActivePeers != 1 {
		t.Fatalf("store1 active peers = %d, want 1", store1.Status().ActivePeers)
	}

	// Simulate relay outage + fresh relay restart (empty in-memory store2).
	down.Store(true)
	_ = bridge.PollOnce(ctx)
	store2, _ := blindrelay.NewStore(blindrelay.StoreConfig{HubID: hub.ID, HubSignPub: hub.SignPub})
	currentHandler.Store(blindrelay.NewServer(store2, blindrelay.ServerOptions{}).Handler())
	down.Store(false)

	// Next poll reconnects and auto-re-registers peer on store2!
	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("reconnect PollOnce: %v", err)
	}
	if store2.Status().ActivePeers != 1 {
		t.Fatalf("store2 active peers after reconnect = %d, want 1", store2.Status().ActivePeers)
	}

	// Peer can immediately send through restarted relay!
	peerClient, _ := blindrelay.NewClient(blindrelay.ClientOptions{BaseURL: relayHTTP.URL, Identity: peer, AllowInsecureLoopback: true})
	reqBytes, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_post_restart",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)
	if _, err := peerClient.Send(ctx, hub.Public(), reqBytes, 30*time.Second); err != nil {
		t.Fatalf("peer Send after relay restart failed: %v", err)
	}
}

func TestBridgeSkipsDispatchWhenEnvelopeExpiresBeforeHandlerRuns(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	peer, _ := blindrelay.GenerateIdentity("edge-1")

	now := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	var called atomic.Int32
	auditRec := &recordingAudit{}
	bridge, err := New(Options{
		RelayURL:    "https://relay.example.com",
		HubIdentity: hub,
		Peers:       []blindrelay.ParsedPeer{{Public: peer.Public()}},
		MCPHandler:  http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called.Add(1) }),
		Audit:       auditRec,
		Now:         func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	reqBytes, _ := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "req_stale",
		Target:    blindrelay.TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Body:      []byte(`{}`),
	}, blindrelay.DefaultMaxPayloadBytes)

	bridge.handleReceivedMessage(context.Background(), blindrelay.ReceivedMessage{
		EnvelopeID:    "env_stale",
		SenderID:      peer.ID,
		CreatedAtUnix: now.Add(-20 * time.Second).Unix(),
		ExpiresAtUnix: now.Add(-5 * time.Second).Unix(),
		Plaintext:     reqBytes,
	})
	if called.Load() != 0 {
		t.Fatalf("expired envelope invoked handler %d times, want 0", called.Load())
	}
	if !auditRec.hasActionReason("blind_relay.envelope.rejected", "envelope_expired") {
		t.Fatalf("expected envelope_expired audit, got %+v", auditRec.events)
	}
}
