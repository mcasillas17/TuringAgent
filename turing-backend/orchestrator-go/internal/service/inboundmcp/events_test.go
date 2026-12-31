package inboundmcp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

func makeWebhookSecret(t *testing.T) (string, []byte) {
	t.Helper()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return webhooksign.SecretPrefix + base64.StdEncoding.EncodeToString(raw), raw
}

// tlsClientRoutedToServer returns an *http.Client that trusts srv's TLS cert
// and dials srv's local address for any public test hostname such as
// https://hooks.example.com/..., allowing ParseWebhookURL to keep enforcing
// strict public HTTPS validation during tests.
func tlsClientRoutedToServer(srv *httptest.Server) *http.Client {
	base := srv.Client()
	tr := base.Transport.(*http.Transport).Clone()
	tr.DisableKeepAlives = true
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, srv.Listener.Addr().String())
	}
	return &http.Client{
		Transport: tr,
		Timeout:   5 * time.Second,
	}
}

type capturedWebhook struct {
	Headers http.Header
	Body    []byte
	Parsed  map[string]any
}

type mockWebhookReceiver struct {
	srv      *httptest.Server
	mu       sync.Mutex
	verifies int
	events   []capturedWebhook
	eventCh  chan capturedWebhook
	verifyFn func(w http.ResponseWriter, r *http.Request, body []byte, parsed map[string]any)
	eventFn  func(w http.ResponseWriter, r *http.Request, body []byte, parsed map[string]any)
}

func newMockWebhookReceiver(t *testing.T) *mockWebhookReceiver {
	t.Helper()
	m := &mockWebhookReceiver{
		eventCh: make(chan capturedWebhook, 64),
	}
	m.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var parsed map[string]any
		_ = json.Unmarshal(body, &parsed)

		if parsed["type"] == "verification" {
			m.mu.Lock()
			m.verifies++
			fn := m.verifyFn
			m.mu.Unlock()
			if fn != nil {
				fn(w, r, body, parsed)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"challenge": parsed["challenge"]})
			return
		}

		captured := capturedWebhook{
			Headers: r.Header.Clone(),
			Body:    body,
			Parsed:  parsed,
		}
		m.mu.Lock()
		m.events = append(m.events, captured)
		fn := m.eventFn
		m.mu.Unlock()

		select {
		case m.eventCh <- captured:
		default:
		}
		if fn != nil {
			fn(w, r, body, parsed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func (m *mockWebhookReceiver) verifyCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.verifies
}

func (m *mockWebhookReceiver) waitEvent(t *testing.T, timeout time.Duration) capturedWebhook {
	t.Helper()
	select {
	case ev := <-m.eventCh:
		return ev
	case <-time.After(timeout):
		t.Fatalf("timed out after %v waiting for webhook event", timeout)
		return capturedWebhook{}
	}
}

func verifyCapturedSignature(t *testing.T, cap capturedWebhook, key []byte) bool {
	t.Helper()
	webhookID := cap.Headers.Get("webhook-id")
	tsRaw := cap.Headers.Get("webhook-timestamp")
	sig := cap.Headers.Get("webhook-signature")
	ts, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		t.Fatalf("invalid webhook-timestamp %q: %v", tsRaw, err)
	}
	return webhooksign.Verify(key, webhookID, ts, cap.Body, sig)
}

func TestMCPEventsListAndSubscribeValidation(t *testing.T) {
	receiver := newMockWebhookReceiver(t)
	f := newTestFixture(t, func(opts *Options) {
		opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
	})

	sess, err := f.repo.CreateSession(context.Background(), "Allowed Events Session")
	if err != nil {
		t.Fatal(err)
	}

	_, noScopeToken := f.createClient(t, "No Events Scope", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, []string{sess.SessionID})
	_, subToken := f.createClient(t, "Events Subscriber", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, []string{sess.SessionID})

	// Without events:subscribe scope -> -32003 on all three methods.
	for _, method := range []string{"events/list", "events/subscribe", "events/unsubscribe"} {
		mustRPCError(t, f.postMCP(t, "/mcp", noScopeToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":%q,"params":{}}`, method)), -32003)
	}

	// events/list in modern 2026-07-28 mode returns all 4 events + resultType=complete.
	listRec := f.postMCP(t, "/mcp", subToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "events/list",
	}, `{"jsonrpc":"2.0","id":2,"method":"events/list"}`)
	listRes := mustRPCResult(t, listRec)
	if listRes["resultType"] != "complete" {
		t.Fatalf("events/list resultType = %v, want complete", listRes["resultType"])
	}
	evDefs := listRes["events"].([]any)
	if len(evDefs) != 4 {
		t.Fatalf("events/list len = %d, want 4", len(evDefs))
	}
	seen := map[string]bool{}
	for _, item := range evDefs {
		def := item.(map[string]any)
		seen[def["name"].(string)] = true
		if def["inputSchema"] == nil || def["payloadSchema"] == nil {
			t.Fatalf("event def missing schemas: %v", def)
		}
	}
	for _, want := range []string{"run.completed", "delegation.finished", "automation.completed", "attention.changed"} {
		if !seen[want] {
			t.Fatalf("events/list missing %q", want)
		}
	}

	validSecret, _ := makeWebhookSecret(t)

	// Invalid inputs rejected with -32602 or -32003.
	badSubscribes := []struct {
		name     string
		body     string
		wantCode int
	}{
		{
			name:     "unknown event",
			body:     fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"events/subscribe","params":{"name":"run.unknown","delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":%q}}}`, validSecret),
			wantCode: -32602,
		},
		{
			name:     "unknown argument key",
			body:     fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"events/subscribe","params":{"name":"attention.changed","arguments":{"extra":"x"},"delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":%q}}}`, validSecret),
			wantCode: -32602,
		},
		{
			name:     "disallowed session_id",
			body:     fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"events/subscribe","params":{"name":"run.completed","arguments":{"session_id":"sess_forbidden"},"delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":%q}}}`, validSecret),
			wantCode: -32003,
		},
		{
			name:     "non-HTTPS url",
			body:     fmt.Sprintf(`{"jsonrpc":"2.0","id":6,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"http://hooks.example.com/a","secret":%q}}}`, validSecret),
			wantCode: -32602,
		},
		{
			name:     "private IP literal url",
			body:     fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://127.0.0.1/a","secret":%q}}}`, validSecret),
			wantCode: -32602,
		},
		{
			name:     "invalid whsec secret",
			body:     `{"jsonrpc":"2.0","id":8,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":"not_a_whsec_secret"}}}`,
			wantCode: -32602,
		},
		{
			name:     "short whsec secret",
			body:     `{"jsonrpc":"2.0","id":9,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":"whsec_c2hvcnQ="}}}`,
			wantCode: -32602,
		},
	}
	for _, tc := range badSubscribes {
		t.Run(tc.name, func(t *testing.T) {
			mustRPCError(t, f.postMCP(t, "/mcp", subToken, nil, tc.body), tc.wantCode)
		})
	}

	// Mcp-Name mismatch on events/subscribe and events/unsubscribe -> HTTP 400 + -32020.
	subMismatch := f.postMCP(t, "/mcp", subToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "events/subscribe",
		"Mcp-Name":             "run.completed",
	}, fmt.Sprintf(`{"jsonrpc":"2.0","id":10,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":%q}}}`, validSecret))
	if subMismatch.Code != http.StatusBadRequest {
		t.Fatalf("events/subscribe Mcp-Name mismatch status = %d, want 400", subMismatch.Code)
	}
	mustRPCError(t, subMismatch, -32020)

	unsubMismatch := f.postMCP(t, "/mcp", subToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "events/unsubscribe",
		"Mcp-Name":             "run.completed",
	}, `{"jsonrpc":"2.0","id":101,"method":"events/unsubscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/a"}}}`)
	if unsubMismatch.Code != http.StatusBadRequest {
		t.Fatalf("events/unsubscribe Mcp-Name mismatch status = %d, want 400", unsubMismatch.Code)
	}
	mustRPCError(t, unsubMismatch, -32020)

	// Unconfigured sealer refuses subscription rather than storing plaintext.
	fNoSealer := newTestFixture(t, func(opts *Options) {
		opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
	})
	fNoSealer.server.sealer = nil
	_, noSealerTok := fNoSealer.createClient(t, "No Sealer", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)
	mustRPCError(t, fNoSealer.postMCP(t, "/mcp", noSealerTok, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":11,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/a","secret":%q}}
	}`, validSecret)), -32603)
}

func TestMCPEventsVerificationSSRFAndLimits(t *testing.T) {
	secret, secretKey := makeWebhookSecret(t)

	// 1. SSRF private-IP DNS resolution refusal with real NewSafeHTTPClient.
	fSSRF := newTestFixture(t, func(opts *Options) {
		opts.LookupIP = func(_ context.Context, _ string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("10.0.0.5")}}, nil
		}
	})
	_, ssrfToken := fSSRF.createClient(t, "SSRF Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)
	ssrfErr := mustRPCError(t, fSSRF.postMCP(t, "/mcp", ssrfToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":1,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://internal.example.com/hook","secret":%q}}
	}`, secret)), -32015)
	if strings.Contains(fmt.Sprint(ssrfErr), secret) {
		t.Fatal("webhook secret leaked in SSRF error")
	}

	// 2. Callback verification signature verification, failure modes, redirect refusal, caching, deterministic ID, TTL, cap 16, unsubscribe.
	var verifiedSigOK atomic.Bool
	receiver := newMockWebhookReceiver(t)
	receiver.verifyFn = func(w http.ResponseWriter, r *http.Request, body []byte, parsed map[string]any) {
		ts, err := strconv.ParseInt(r.Header.Get("webhook-timestamp"), 10, 64)
		if err == nil &&
			webhooksign.Verify(secretKey, r.Header.Get("webhook-id"), ts, body, r.Header.Get("webhook-signature")) &&
			strings.HasPrefix(r.Header.Get("X-MCP-Subscription-Id"), "sub_") &&
			strings.HasPrefix(parsed["challenge"].(string), "chal_") {
			verifiedSigOK.Store(true)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"challenge": parsed["challenge"]})
	}

	f := newTestFixture(t, func(opts *Options) {
		opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
	})
	client, subToken := f.createClient(t, "Verified Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)

	// Redirect refused -> -32015.
	receiver.mu.Lock()
	origVerify := receiver.verifyFn
	receiver.verifyFn = func(w http.ResponseWriter, r *http.Request, _ []byte, _ map[string]any) {
		http.Redirect(w, r, "https://other.example.com/redirected", http.StatusFound)
	}
	receiver.mu.Unlock()
	mustRPCError(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":2,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/redirect","secret":%q}}
	}`, secret)), -32015)

	// Wrong challenge refused -> -32015 and writes a redacted audit row without leaking secret.
	receiver.mu.Lock()
	receiver.verifyFn = func(w http.ResponseWriter, _ *http.Request, _ []byte, _ map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"challenge": "chal_wrong"})
	}
	receiver.mu.Unlock()
	mustRPCError(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/badchal","secret":%q}}
	}`, secret)), -32015)

	foundVerifyFailAudit := false
	for _, entry := range f.audit.snapshot() {
		if entry.action == "inbound_mcp.tool.called" && entry.target == "events/subscribe" && entry.payload["status"] == "verification_failed" {
			foundVerifyFailAudit = true
			break
		}
	}
	if !foundVerifyFailAudit {
		t.Fatal("expected redacted audit row for failed events/subscribe callback verification")
	}
	if strings.Contains(f.audit.allText(), secret) {
		t.Fatal("webhook signing secret leaked into audit log on verification failure")
	}

	// Restore valid verification.
	receiver.mu.Lock()
	receiver.verifyFn = origVerify
	receiver.mu.Unlock()

	beforeVerifies := receiver.verifyCount()
	// Subscribe with explicit null ttlMs -> refreshBefore: null (no expiry).
	sub1Res := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "events/subscribe",
	}, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":4,"method":"events/subscribe",
		"params":{"name":"attention.changed","ttlMs":null,"delivery":{"mode":"webhook","url":"https://hooks.example.com/main?token=hide","secret":%q}}
	}`, secret)))
	if !verifiedSigOK.Load() {
		t.Fatal("verification handshake did not carry valid Standard Webhooks signature and challenge")
	}
	subID1 := sub1Res["id"].(string)
	if !strings.HasPrefix(subID1, "sub_") || sub1Res["refreshBefore"] != nil || sub1Res["resultType"] != "complete" {
		t.Fatalf("unexpected sub1 result: %#v", sub1Res)
	}
	if receiver.verifyCount() != beforeVerifies+1 {
		t.Fatalf("verify count = %d, want %d", receiver.verifyCount(), beforeVerifies+1)
	}

	// Re-subscribe identical tuple within verification cache TTL -> deterministic same ID, NO extra network verify, ttlMs clamped to 5m min.
	sub1Again := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":5,"method":"events/subscribe",
		"params":{"name":"attention.changed","ttlMs":1000,"delivery":{"mode":"webhook","url":"https://hooks.example.com/main?token=hide","secret":%q}}
	}`, secret)))
	if sub1Again["id"] != subID1 {
		t.Fatalf("deterministic ID mismatch: got %v, want %s", sub1Again["id"], subID1)
	}
	if receiver.verifyCount() != beforeVerifies+1 {
		t.Fatalf("verification cache missed: verify count = %d, want %d", receiver.verifyCount(), beforeVerifies+1)
	}
	refreshAt, err := time.Parse(time.RFC3339Nano, sub1Again["refreshBefore"].(string))
	if err != nil || !refreshAt.Equal(f.clock.Now().Add(minSubscriptionTTL)) {
		t.Fatalf("clamped min ttl refreshBefore = %v, want %v", refreshAt, f.clock.Now().Add(minSubscriptionTTL))
	}

	// ttlMs above 30 days is clamped to 30 days.
	sub1MaxTTL := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":50,"method":"events/subscribe",
		"params":{"name":"attention.changed","ttlMs":999999999999,"delivery":{"mode":"webhook","url":"https://hooks.example.com/main?token=hide","secret":%q}}
	}`, secret)))
	maxRefreshAt, err := time.Parse(time.RFC3339Nano, sub1MaxTTL["refreshBefore"].(string))
	if err != nil || !maxRefreshAt.Equal(f.clock.Now().Add(maxSubscriptionTTL)) {
		t.Fatalf("clamped max ttl refreshBefore = %v, want %v", maxRefreshAt, f.clock.Now().Add(maxSubscriptionTTL))
	}

	// Unsubscribe by {name, arguments, delivery}.
	mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, `{
		"jsonrpc":"2.0","id":6,"method":"events/unsubscribe",
		"params":{"name":"attention.changed","arguments":{},"delivery":{"mode":"webhook","url":"https://hooks.example.com/main?token=hide"}}
	}`))
	subRow, err := f.repo.GetInboundMCPEventSubscription(context.Background(), subID1)
	if err != nil || subRow.Status != repository.InboundMCPSubscriptionStatusRevoked {
		t.Fatalf("expected revoked subscription, got %+v, %v", subRow, err)
	}

	// Fill up to MaxEventSubscriptionsPerClient (16) with 5m TTL, then verify 17th is refused.
	var createdIDs []string
	for i := range repository.MaxEventSubscriptionsPerClient {
		res := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":%d,"method":"events/subscribe",
			"params":{"name":"attention.changed","ttlMs":300000,"delivery":{"mode":"webhook","url":"https://hooks.example.com/cap/%d","secret":%q}}
		}`, 100+i, i, secret)))
		createdIDs = append(createdIDs, res["id"].(string))
	}
	mustRPCError(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":200,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/cap/overflow","secret":%q}}
	}`, secret)), -32003)

	// Unsubscribe by {id} frees a slot.
	mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":201,"method":"events/unsubscribe",
		"params":{"id":%q}
	}`, createdIDs[0])))
	mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":202,"method":"events/subscribe",
		"params":{"name":"attention.changed","ttlMs":300000,"delivery":{"mode":"webhook","url":"https://hooks.example.com/cap/overflow","secret":%q}}
	}`, secret)))

	// Advancing the clock past the 5m TTL retires expired subscriptions and frees the 16-per-client cap.
	f.clock.Advance(6 * time.Minute)
	mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":203,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/cap/after-expiry","secret":%q}}
	}`, secret)))

	// Revoking client invalidates verification cache.
	if _, err := f.server.RevokeInboundMcpClient(context.Background(), &turingv1.RevokeInboundMcpClientRequest{
		ClientId: client.GetClientId(),
	}); err != nil {
		t.Fatal(err)
	}
	f.server.verifyMu.Lock()
	remaining := len(f.server.verifyCache)
	f.server.verifyMu.Unlock()
	if remaining != 0 {
		t.Fatalf("verification cache not invalidated on client revoke: %d entries left", remaining)
	}
}

func TestMCPEventsKeyRotationDualSignature(t *testing.T) {
	secretA, keyA := makeWebhookSecret(t)
	secretB, keyB := makeWebhookSecret(t)

	receiver := newMockWebhookReceiver(t)
	f := newTestFixture(t, func(opts *Options) {
		opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
	})
	_, subToken := f.createClient(t, "Rotating Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)

	// Subscribe with secret A.
	resA := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":1,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/rotate","secret":%q}}
	}`, secretA)))

	// Re-subscribe same tuple with secret B (starts 5m dual-signature grace window).
	resB := mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":2,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/rotate","secret":%q}}
	}`, secretB)))
	if resA["id"] != resB["id"] {
		t.Fatalf("rotated subscription changed id: %v vs %v", resA["id"], resB["id"])
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.server.StartPublisher(ctx)
	defer f.server.StopPublisher()

	// Within 5m grace window: event carries dual signatures valid under BOTH keyB and keyA.
	f.bus.PublishAttentionChanged()
	ev1 := receiver.waitEvent(t, 2*time.Second)
	if !verifyCapturedSignature(t, ev1, keyB) {
		t.Fatal("rotated webhook missing valid signature under new key B")
	}
	if !verifyCapturedSignature(t, ev1, keyA) {
		t.Fatal("rotated webhook missing dual signature under previous key A within grace window")
	}

	// Refreshing again with secret B inside the 5-minute rotation window MUST still
	// preserve dual-signing with both key B and key A.
	f.clock.Advance(time.Minute)
	mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"events/subscribe",
		"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/rotate","secret":%q}}
	}`, secretB)))
	f.bus.PublishAttentionChanged()
	evRefresh := receiver.waitEvent(t, 2*time.Second)
	if !verifyCapturedSignature(t, evRefresh, keyB) || !verifyCapturedSignature(t, evRefresh, keyA) {
		t.Fatal("refreshing with key B inside rotation window dropped dual signature for key A")
	}

	// After 5m grace window expires: ONLY key B verifies.
	f.clock.Advance(secretRotationGrace)
	f.bus.PublishAttentionChanged()
	ev2 := receiver.waitEvent(t, 2*time.Second)
	if !verifyCapturedSignature(t, ev2, keyB) {
		t.Fatal("post-grace webhook missing valid signature under new key B")
	}
	if verifyCapturedSignature(t, ev2, keyA) {
		t.Fatal("post-grace webhook unexpectedly still signed with expired key A")
	}
}

func TestMCPEventsPublisherEndToEnd(t *testing.T) {
	secret, key := makeWebhookSecret(t)
	receiver := newMockWebhookReceiver(t)
	f := newTestFixture(t, func(opts *Options) {
		opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
	})
	ctx := context.Background()

	sessAllowed, err := f.repo.CreateSession(ctx, "Allowed Events Chat")
	if err != nil {
		t.Fatal(err)
	}
	sessDenied, err := f.repo.CreateSession(ctx, "Denied Events Chat")
	if err != nil {
		t.Fatal(err)
	}

	_, subToken := f.createClient(t, "E2E Subscriber", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, []string{sessAllowed.SessionID})

	// Subscribe to all 4 event types.
	for i, subReq := range []string{
		fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"events/subscribe","params":{"name":"run.completed","arguments":{"session_id":%q},"delivery":{"mode":"webhook","url":"https://hooks.example.com/run","secret":%q}}}`, 1, sessAllowed.SessionID, secret),
		fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"events/subscribe","params":{"name":"delegation.finished","delivery":{"mode":"webhook","url":"https://hooks.example.com/del","secret":%q}}}`, 2, secret),
		fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"events/subscribe","params":{"name":"automation.completed","arguments":{"automation_id":"auto_digest"},"delivery":{"mode":"webhook","url":"https://hooks.example.com/auto","secret":%q}}}`, 3, secret),
		fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/attn","secret":%q}}}`, 4, secret),
	} {
		mustRPCResult(t, f.postMCP(t, "/mcp", subToken, nil, subReq))
		_ = i
	}

	pubCtx, pubCancel := context.WithCancel(ctx)
	defer pubCancel()
	// StartPublisher / StopPublisher are idempotent.
	f.server.StartPublisher(pubCtx)
	f.server.StartPublisher(pubCtx)
	defer func() {
		f.server.StopPublisher()
		f.server.StopPublisher()
	}()

	// 1. Real run completed in allowed session AND linked to automation_runs -> emits run.completed, automation.completed, and attention.changed.
	enq, err := f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sessAllowed.SessionID,
		Content:       "daily digest",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at)
		VALUES (?, 'auto_digest', 'Daily Digest', '[]', ?)
	`, enq.RunID, repository.FormatTimestamp(f.clock.Now())); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `UPDATE messages SET content = 'Digest ready!' WHERE id = ?`, enq.AssistantMessageID); err != nil {
		t.Fatal(err)
	}

	f.bus.Publish(events.Event{
		EventID:   "ev_run_1",
		SessionID: sessAllowed.SessionID,
		RunID:     enq.RunID,
		Type:      "agent.run.completed",
	})

	// Also publish an automation run.completed in a DISALLOWED session — must NOT be delivered
	// as run.completed OR automation.completed!
	deniedEnq, err := f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sessDenied.SessionID,
		Content:       "secret automation in disallowed session",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at)
		VALUES (?, 'auto_digest', 'Daily Digest', '[]', ?)
	`, deniedEnq.RunID, repository.FormatTimestamp(f.clock.Now())); err != nil {
		t.Fatal(err)
	}
	f.bus.Publish(events.Event{
		EventID:   "ev_run_denied",
		SessionID: sessDenied.SessionID,
		RunID:     deniedEnq.RunID,
		Type:      "agent.run.completed",
	})

	// 2. Delegation finished in allowed session.
	delPayload, _ := json.Marshal(map[string]any{
		"delegationId":      "del_1",
		"parentRunId":       enq.RunID,
		"childRunId":        "run_child_1",
		"profileId":         "research",
		"displayName":       "Research",
		"state":             "completed",
		"summary":           "🔬 Research completed",
		"continuationRunId": "run_cont_1",
	})
	f.bus.Publish(events.Event{
		EventID:     "ev_del_1",
		SessionID:   sessAllowed.SessionID,
		RunID:       enq.RunID,
		Type:        "delegation.finished",
		PayloadJSON: string(delPayload),
	})

	gotByEvent := map[string]capturedWebhook{}
	deadline := time.After(3 * time.Second)
	for len(gotByEvent) < 4 {
		select {
		case cap := <-receiver.eventCh:
			if !verifyCapturedSignature(t, cap, key) {
				t.Fatalf("invalid webhook signature on event %v", cap.Parsed)
			}
			// OpenAI MCP Events wire contract: eventId, name, timestamp, data, cursor (no top-level "type").
			if _, hasType := cap.Parsed["type"]; hasType {
				t.Fatalf("application event must not carry top-level type field: %v", cap.Parsed)
			}
			if cap.Parsed["eventId"] != cap.Headers.Get("webhook-id") {
				t.Fatalf("eventId %v != webhook-id %q", cap.Parsed["eventId"], cap.Headers.Get("webhook-id"))
			}
			if _, hasCursor := cap.Parsed["cursor"]; !hasCursor || cap.Parsed["cursor"] != nil {
				t.Fatalf("expected cursor: null in event envelope, got %#v", cap.Parsed)
			}
			if tsStr, _ := cap.Parsed["timestamp"].(string); tsStr == "" {
				t.Fatalf("missing timestamp in event envelope: %#v", cap.Parsed)
			}
			evName := cap.Parsed["name"].(string)
			data := cap.Parsed["data"].(map[string]any)
			if (evName == "run.completed" || evName == "automation.completed") && data["session_id"] == sessDenied.SessionID {
				t.Fatalf("delivered %s for a disallowed session", evName)
			}
			gotByEvent[evName] = cap
		case <-deadline:
			t.Fatalf("timed out waiting for all 4 event types; received=%v", gotByEvent)
		}
	}

	// Drain briefly to guarantee no delayed disallowed-session automation.completed arrives.
	time.Sleep(50 * time.Millisecond)
	for {
		select {
		case extra := <-receiver.eventCh:
			evName, _ := extra.Parsed["name"].(string)
			data, _ := extra.Parsed["data"].(map[string]any)
			if (evName == "run.completed" || evName == "automation.completed") && data["session_id"] == sessDenied.SessionID {
				t.Fatalf("delayed delivery of %s for disallowed session", evName)
			}
		default:
			goto checkedDrain
		}
	}
checkedDrain:

	runPayload := gotByEvent["run.completed"].Parsed["data"].(map[string]any)
	if runPayload["run_id"] != enq.RunID || runPayload["has_output"] != true {
		t.Fatalf("unexpected run.completed data: %v", runPayload)
	}
	autoPayload := gotByEvent["automation.completed"].Parsed["data"].(map[string]any)
	if autoPayload["automation_id"] != "auto_digest" || autoPayload["automation_name"] != "Daily Digest" {
		t.Fatalf("unexpected automation.completed data: %v", autoPayload)
	}
	delOut := gotByEvent["delegation.finished"].Parsed["data"].(map[string]any)
	if delOut["delegation_id"] != "del_1" || delOut["profile_id"] != "research" || delOut["continuation_run_id"] != "run_cont_1" {
		t.Fatalf("unexpected delegation.finished data: %v", delOut)
	}
	attnPayload := gotByEvent["attention.changed"].Parsed["data"].(map[string]any)
	if attnPayload["reason"] != "attention_queue_changed" {
		t.Fatalf("unexpected attention.changed data: %v", attnPayload)
	}
}

func TestMCPEventsPublisherRetriesStatusCodesAndRevocation(t *testing.T) {
	secret, key := makeWebhookSecret(t)

	// Case 1: 500 -> 500 -> 200 retry succeeds with identical webhook-id across attempts.
	t.Run("retries on 500 and succeeds with same eventId", func(t *testing.T) {
		var attempts atomic.Int32
		var seenIDs sync.Map
		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, r *http.Request, _ []byte, _ map[string]any) {
			seenIDs.Store(r.Header.Get("webhook-id"), true)
			n := attempts.Add(1)
			if n < 3 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		}
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
			opts.RetryBackoffs = []time.Duration{5 * time.Millisecond, 10 * time.Millisecond}
		})
		_, tok := f.createClient(t, "Retry Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/retry","secret":%q}}
		}`, secret)))

		f.server.StartPublisher(context.Background())
		defer f.server.StopPublisher()

		f.bus.PublishAttentionChanged()
		ev1 := receiver.waitEvent(t, 2*time.Second)
		ev2 := receiver.waitEvent(t, 2*time.Second)
		ev3 := receiver.waitEvent(t, 2*time.Second)

		id1 := ev1.Headers.Get("webhook-id")
		if id1 == "" || ev2.Headers.Get("webhook-id") != id1 || ev3.Headers.Get("webhook-id") != id1 {
			t.Fatalf("webhook-id changed across retries: %q %q %q", id1, ev2.Headers.Get("webhook-id"), ev3.Headers.Get("webhook-id"))
		}
		if !verifyCapturedSignature(t, ev3, key) {
			t.Fatal("final retry signature invalid")
		}
		f.server.StopPublisher()
		if !f.audit.hasAction("inbound_mcp.event.delivered") {
			t.Fatal("expected inbound_mcp.event.delivered audit after retry success")
		}
	})

	// Case 2: 410 Gone does NOT retry and auto-revokes the subscription.
	t.Run("410 auto-revokes with no retry", func(t *testing.T) {
		var attempts atomic.Int32
		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, _ *http.Request, _ []byte, _ map[string]any) {
			attempts.Add(1)
			w.WriteHeader(http.StatusGone)
		}
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
			opts.RetryBackoffs = []time.Duration{5 * time.Millisecond, 10 * time.Millisecond}
		})
		_, tok := f.createClient(t, "Gone Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		subRes := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/gone","secret":%q}}
		}`, secret)))
		subID := subRes["id"].(string)

		f.server.StartPublisher(context.Background())
		f.bus.PublishAttentionChanged()
		receiver.waitEvent(t, 2*time.Second)
		time.Sleep(40 * time.Millisecond)
		f.server.StopPublisher()

		if attempts.Load() != 1 {
			t.Fatalf("410 attempts = %d, want 1 (no retry)", attempts.Load())
		}
		sub, err := f.repo.GetInboundMCPEventSubscription(context.Background(), subID)
		if err != nil || sub.Status != repository.InboundMCPSubscriptionStatusRevoked {
			t.Fatalf("expected auto-revoked subscription after 410, got %+v, %v", sub, err)
		}
		if !f.audit.hasAction("inbound_mcp.event.delivery_failed") {
			t.Fatal("expected inbound_mcp.event.delivery_failed audit on 410")
		}
	})

	// Case 3: 413 does NOT retry.
	t.Run("413 stops immediately with no retry", func(t *testing.T) {
		var attempts atomic.Int32
		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, _ *http.Request, _ []byte, _ map[string]any) {
			attempts.Add(1)
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		}
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
			opts.RetryBackoffs = []time.Duration{5 * time.Millisecond, 10 * time.Millisecond}
		})
		_, tok := f.createClient(t, "Large Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/large","secret":%q}}
		}`, secret)))

		f.server.StartPublisher(context.Background())
		f.bus.PublishAttentionChanged()
		receiver.waitEvent(t, 2*time.Second)
		time.Sleep(40 * time.Millisecond)
		f.server.StopPublisher()

		if attempts.Load() != 1 {
			t.Fatalf("413 attempts = %d, want 1 (no retry)", attempts.Load())
		}
		if !f.audit.hasAction("inbound_mcp.event.delivery_failed") {
			t.Fatal("expected inbound_mcp.event.delivery_failed audit on 413")
		}
	})

	// Case 4: Client revocation during retry backoff halts further attempts immediately.
	t.Run("client revocation stops pending retries immediately", func(t *testing.T) {
		var attempts atomic.Int32
		firstSeen := make(chan struct{}, 1)
		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, _ *http.Request, _ []byte, _ map[string]any) {
			if attempts.Add(1) == 1 {
				select {
				case firstSeen <- struct{}{}:
				default:
				}
			}
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
			opts.RetryBackoffs = []time.Duration{80 * time.Millisecond, 80 * time.Millisecond}
		})
		client, tok := f.createClient(t, "Revoke Mid-Retry", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/revoke-mid","secret":%q}}
		}`, secret)))

		f.server.StartPublisher(context.Background())
		f.bus.PublishAttentionChanged()
		<-firstSeen

		// Revoke client before retry backoff elapses.
		if _, err := f.server.RevokeInboundMcpClient(context.Background(), &turingv1.RevokeInboundMcpClientRequest{
			ClientId: client.GetClientId(),
		}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(150 * time.Millisecond)
		f.server.StopPublisher()

		if attempts.Load() != 1 {
			t.Fatalf("attempts after client revocation = %d, want 1", attempts.Load())
		}
	})

	// Case 5: Hard 256 KiB payload ceiling refuses oversized delivery without network call.
	t.Run("oversized event payload exceeds 256 KiB ceiling", func(t *testing.T) {
		var attempts atomic.Int32
		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, _ *http.Request, _ []byte, _ map[string]any) {
			attempts.Add(1)
			w.WriteHeader(http.StatusOK)
		}
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
		})
		_, tok := f.createClient(t, "Payload Ceiling", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		subRes := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/ceiling","secret":%q}}
		}`, secret)))
		sub, err := f.repo.GetInboundMCPEventSubscription(context.Background(), subRes["id"].(string))
		if err != nil {
			t.Fatal(err)
		}
		sched := newDeliveryScheduler()
		f.server.trySubmitJob(context.Background(), sched, sub, repository.MCPEventAttentionChanged, map[string]any{
			"oversized": strings.Repeat("x", webhooksign.MaxEventPayloadBytes+10),
		}, f.clock.Now())
		if len(sched.ready) != 0 || attempts.Load() != 0 {
			t.Fatalf("oversized payload should never be enqueued or sent: ready=%d attempts=%d", len(sched.ready), attempts.Load())
		}
		if !f.audit.hasAction("inbound_mcp.event.delivery_failed") {
			t.Fatal("expected inbound_mcp.event.delivery_failed audit for oversized payload")
		}
	})

	// Case 6: Queue full records inbound_mcp.event.delivery_failed with reason "queue_full".
	t.Run("queue full records delivery_failed audit", func(t *testing.T) {
		receiver := newMockWebhookReceiver(t)
		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
		})
		_, tok := f.createClient(t, "Queue Full Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		subRes := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/qfull","secret":%q}}
		}`, secret)))
		sub, err := f.repo.GetInboundMCPEventSubscription(context.Background(), subRes["id"].(string))
		if err != nil {
			t.Fatal(err)
		}
		sched := newDeliveryScheduler()
		// Fill active slot + maxPendingPerSubscription backlog, then overflow by 1.
		for range 1 + maxPendingPerSubscription + 1 {
			f.server.trySubmitJob(context.Background(), sched, sub, repository.MCPEventAttentionChanged, map[string]any{"reason": "burst"}, f.clock.Now())
		}
		foundQueueFull := false
		for _, entry := range f.audit.snapshot() {
			if entry.action == "inbound_mcp.event.delivery_failed" && entry.payload["reason"] == "queue_full" {
				foundQueueFull = true
				break
			}
		}
		if !foundQueueFull {
			t.Fatal("expected inbound_mcp.event.delivery_failed audit with reason=queue_full")
		}
	})

	// Case 7: Hanging callback on client A does not starve healthy client B.
	t.Run("hanging callback does not starve other subscriptions", func(t *testing.T) {
		hangStarted := make(chan struct{}, 1)
		releaseHang := make(chan struct{})
		healthyCh := make(chan string, 32)
		var hangActive atomic.Int32
		var hangMaxConcurrent atomic.Int32

		receiver := newMockWebhookReceiver(t)
		receiver.eventFn = func(w http.ResponseWriter, r *http.Request, _ []byte, _ map[string]any) {
			if r.URL.Path == "/hang" {
				cur := hangActive.Add(1)
				for {
					prev := hangMaxConcurrent.Load()
					if cur <= prev || hangMaxConcurrent.CompareAndSwap(prev, cur) {
						break
					}
				}
				select {
				case hangStarted <- struct{}{}:
				default:
				}
				<-releaseHang
				hangActive.Add(-1)
				w.WriteHeader(http.StatusOK)
				return
			}
			healthyCh <- r.Header.Get("webhook-id")
			w.WriteHeader(http.StatusOK)
		}
		t.Cleanup(func() {
			select {
			case <-releaseHang:
			default:
				close(releaseHang)
			}
		})

		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
		})
		_, tokA := f.createClient(t, "Hanging Client A", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		_, tokB := f.createClient(t, "Healthy Client B", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)

		mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/hang","secret":%q}}
		}`, secret)))
		mustRPCResult(t, f.postMCP(t, "/mcp", tokB, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":2,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/healthy","secret":%q}}
		}`, secret)))

		f.server.StartPublisher(context.Background())

		// Publish 8 events (double publisherWorkerCount) while Client A hangs on the first.
		const burst = 8
		for range burst {
			f.bus.PublishAttentionChanged()
		}

		// Wait until Client A's worker is actively hanging.
		select {
		case <-hangStarted:
		case <-time.After(2 * time.Second):
			t.Fatal("Client A never started hanging request")
		}

		// Healthy Client B must receive ALL 8 events promptly while Client A is still blocked!
		deadline := time.After(2 * time.Second)
		for i := range burst {
			select {
			case <-healthyCh:
			case <-deadline:
				t.Fatalf("healthy Client B starved: received only %d/%d events while Client A hung", i, burst)
			}
		}
		if got := hangMaxConcurrent.Load(); got != 1 {
			t.Fatalf("hanging subscription max concurrent workers = %d, want 1", got)
		}

		close(releaseHang)
		f.server.StopPublisher()
	})

	// Case 8: Callback URL with trailing slash is preserved and delivered unchanged.
	t.Run("trailing slash callback URL delivered unchanged", func(t *testing.T) {
		var verifyPath, deliveryPath string
		var pathMu sync.Mutex
		receiver := newMockWebhookReceiver(t)
		receiver.verifyFn = func(w http.ResponseWriter, r *http.Request, _ []byte, parsed map[string]any) {
			pathMu.Lock()
			verifyPath = r.URL.Path
			pathMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"challenge": parsed["challenge"]})
		}
		receiver.eventFn = func(w http.ResponseWriter, r *http.Request, _ []byte, _ map[string]any) {
			pathMu.Lock()
			deliveryPath = r.URL.Path
			pathMu.Unlock()
			w.WriteHeader(http.StatusOK)
		}

		f := newTestFixture(t, func(opts *Options) {
			opts.HTTPClient = tlsClientRoutedToServer(receiver.srv)
		})
		client, tok := f.createClient(t, "Slash Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		}, nil)
		mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"events/subscribe",
			"params":{"name":"attention.changed","delivery":{"mode":"webhook","url":"https://hooks.example.com/events/?token=abc","secret":%q}}
		}`, secret)))

		listed, err := f.server.ListInboundMcpEventSubscriptions(context.Background(), &turingv1.ListInboundMcpEventSubscriptionsRequest{
			ClientId: client.GetClientId(),
		})
		if err != nil || len(listed.GetSubscriptions()) != 1 {
			t.Fatalf("ListInboundMcpEventSubscriptions = %+v, %v", listed, err)
		}
		if got := listed.GetSubscriptions()[0].GetCallbackUrl(); got != "https://hooks.example.com/events/" {
			t.Fatalf("redacted trailing-slash callback_url = %q, want %q", got, "https://hooks.example.com/events/")
		}

		f.server.StartPublisher(context.Background())
		f.bus.PublishAttentionChanged()
		receiver.waitEvent(t, 2*time.Second)
		f.server.StopPublisher()

		pathMu.Lock()
		gotVerify, gotDeliver := verifyPath, deliveryPath
		pathMu.Unlock()
		if gotVerify != "/events/" || gotDeliver != "/events/" {
			t.Fatalf("trailing slash lost: verifyPath=%q deliveryPath=%q, want /events/", gotVerify, gotDeliver)
		}
	})
}
