package blindrelay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTunnelRouteAllowlistsAndTraversalDefense(t *testing.T) {
	allowedMCP := [][2]string{
		{http.MethodPost, "/mcp"},
		{http.MethodPost, "/"},
		{http.MethodGet, "/.well-known/oauth-protected-resource"},
		{http.MethodGet, "/.well-known/oauth-protected-resource/mcp"},
		{http.MethodGet, "/.well-known/oauth-authorization-server"},
		{http.MethodGet, "/oauth/authorize?response_type=code&client_id=c1"},
		{http.MethodGet, "/oauth/authorize/resume?request_id=r1"},
		{http.MethodPost, "/oauth/token"},
		{http.MethodPost, "/oauth/revoke"},
		{http.MethodPost, "/oauth/register"},
	}
	for _, tc := range allowedMCP {
		if err := ValidateMCPRoute(tc[0], tc[1]); err != nil {
			t.Errorf("ValidateMCPRoute(%s, %s) unexpected error: %v", tc[0], tc[1], err)
		}
	}

	deniedMCP := [][2]string{
		{http.MethodGet, "/mcp"},
		{http.MethodDelete, "/mcp"},
		{http.MethodPost, "/mcp?foo=bar"},
		{http.MethodPost, "/mcp/../oauth/token"},
		{http.MethodPost, "//mcp"},
		{http.MethodPost, "/%2e%2e/mcp"},
		{http.MethodPost, "/oauth%2ftoken"},
		{http.MethodPost, "/admin/debug"},
		{http.MethodGet, "/oauth/authorize#frag"},
		{http.MethodPost, "/.well-known/agent-card.json"},
	}
	for _, tc := range deniedMCP {
		if err := ValidateMCPRoute(tc[0], tc[1]); !errors.Is(err, ErrTunnelRouteForbidden) {
			t.Errorf("ValidateMCPRoute(%s, %s) = %v, want ErrTunnelRouteForbidden", tc[0], tc[1], err)
		}
	}

	allowedA2A := [][2]string{
		{http.MethodGet, "/.well-known/agent-card.json"},
		{http.MethodGet, "/v1/card"},
		{http.MethodPost, "/message:send"},
		{http.MethodGet, "/tasks/task_123-abc.1"},
		{http.MethodPost, "/tasks/task_123-abc.1:cancel"},
	}
	for _, tc := range allowedA2A {
		if err := ValidateA2ARoute(tc[0], tc[1]); err != nil {
			t.Errorf("ValidateA2ARoute(%s, %s) unexpected error: %v", tc[0], tc[1], err)
		}
	}

	deniedA2A := [][2]string{
		{http.MethodPost, "/.well-known/agent-card.json"},
		{http.MethodGet, "/message:send"},
		{http.MethodGet, "/tasks/.."},
		{http.MethodGet, "/tasks/a/b"},
		{http.MethodPost, "/tasks/task_123"},
		{http.MethodGet, "/tasks/task_123:cancel"},
		{http.MethodGet, "/v1/card?x=1"},
		{http.MethodPost, "/mcp"},
	}
	for _, tc := range deniedA2A {
		if err := ValidateA2ARoute(tc[0], tc[1]); !errors.Is(err, ErrTunnelRouteForbidden) {
			t.Errorf("ValidateA2ARoute(%s, %s) = %v, want ErrTunnelRouteForbidden", tc[0], tc[1], err)
		}
	}

	if err := ValidateGRPCMethod("/turing.v1.HealthService/Check"); err != nil {
		t.Errorf("ValidateGRPCMethod valid method failed: %v", err)
	}
	for _, bad := range []string{
		"/other.v1.Service/Call",
		"/turing.v1.HealthService/Check/Extra",
		"/turing.v1.HealthService/",
		"/turing.v1.123Bad/Check",
		"turing.v1.HealthService/Check",
	} {
		if err := ValidateGRPCMethod(bad); !errors.Is(err, ErrTunnelRouteForbidden) {
			t.Errorf("ValidateGRPCMethod(%q) = %v, want ErrTunnelRouteForbidden", bad, err)
		}
	}
}

func TestTunnelEncodeDecodeAndHeaderFiltering(t *testing.T) {
	src := http.Header{
		"Authorization":        {"Bearer tmcp_secret"},
		"Content-Type":         {"application/json"},
		"Mcp-Protocol-Version": {"2026-07-28"},
		"Cookie":               {"turing_mcp_oauth=abc"},
		"X-Forwarded-For":      {"1.2.3.4"},
		"Host":                 {"evil.example"},
		"Connection":           {"keep-alive"},
		"Origin":               {"https://chatgpt.com"},
	}
	filteredMCP := FilterTunnelRequestHeaders(TunnelTargetMCP, src)
	if _, leaked := filteredMCP["X-Forwarded-For"]; leaked {
		t.Fatal("X-Forwarded-For leaked through MCP filter")
	}
	if _, leaked := filteredMCP["Host"]; leaked {
		t.Fatal("Host leaked through MCP filter")
	}
	if len(filteredMCP["Authorization"]) != 1 || len(filteredMCP["Cookie"]) != 1 || len(filteredMCP["Mcp-Protocol-Version"]) != 1 {
		t.Fatalf("expected MCP headers missing: %+v", filteredMCP)
	}
	filteredA2A := FilterTunnelRequestHeaders(TunnelTargetA2A, src)
	if _, leaked := filteredA2A["Cookie"]; leaked {
		t.Fatal("Cookie must not be forwarded to A2A")
	}

	req := TunnelRequest{
		RequestID: "req_001",
		Target:    TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   filteredMCP,
		Body:      []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
	}
	raw, err := EncodeTunnelRequest(req, DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelRequest: %v", err)
	}
	env, err := DecodeTunnelEnvelope(raw, DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("DecodeTunnelEnvelope: %v", err)
	}
	if env.Kind != TunnelKindRequest || env.Request == nil || env.Request.RequestID != "req_001" {
		t.Fatalf("decoded envelope = %+v", env)
	}

	// Oversized body fails closed.
	bigReq := req
	bigReq.Body = []byte(strings.Repeat("a", MaxTunnelBodyBytes(DefaultMaxPayloadBytes)+1024))
	if _, err := EncodeTunnelRequest(bigReq, DefaultMaxPayloadBytes); !errors.Is(err, ErrTunnelPayloadLimit) {
		t.Fatalf("oversized request err = %v, want ErrTunnelPayloadLimit", err)
	}

	// Unknown JSON fields fail closed.
	if _, err := DecodeTunnelEnvelope([]byte(`{"version":1,"kind":"request","extra":true}`), DefaultMaxPayloadBytes); !errors.Is(err, ErrInvalidTunnelMessage) {
		t.Fatalf("unknown field err = %v, want ErrInvalidTunnelMessage", err)
	}
}

func TestPeersAndIdentityFileValidationRefusesSymlinksAndCollisions(t *testing.T) {
	dir := t.TempDir()
	hub, err := GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	peer1, err := GenerateIdentity("edge-1")
	if err != nil {
		t.Fatal(err)
	}

	hubDoc, err := hub.ExportJSON(true)
	if err != nil {
		t.Fatal(err)
	}
	hubPath := filepath.Join(dir, "hub.json")
	rawHub, _ := json.Marshal(hubDoc)
	if err := os.WriteFile(hubPath, rawHub, 0o600); err != nil {
		t.Fatal(err)
	}
	loadedHub, err := LoadIdentityFile(hubPath)
	if err != nil || loadedHub.ID != "hub-home" {
		t.Fatalf("LoadIdentityFile = (%+v, %v)", loadedHub, err)
	}

	// Symlinked identity file MUST be refused.
	symHub := filepath.Join(dir, "hub-link.json")
	if err := os.Symlink(hubPath, symHub); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIdentityFile(symHub); err == nil {
		t.Fatal("expected symlinked hub identity file to be refused")
	}

	// Group/world-readable private key file (0644) MUST be refused.
	looseHub := filepath.Join(dir, "hub-loose.json")
	if err := os.WriteFile(looseHub, rawHub, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIdentityFile(looseHub); err == nil || !strings.Contains(err.Error(), "chmod 0600") {
		t.Fatalf("0644 identity file err = %v, want chmod 0600 refusal", err)
	}

	// LoadPublicIdentityFile MUST refuse a file containing private keys!
	if _, err := LoadPublicIdentityFile(hubPath); !errors.Is(err, ErrInvalidIdentity) || !strings.Contains(err.Error(), "private keys") {
		t.Fatalf("LoadPublicIdentityFile on private key file = %v, want private-key refusal", err)
	}

	// MinTunnelPayloadBytes round-trips a realistic MCP request & response.
	minReq := TunnelRequest{
		RequestID: "req_min_cap",
		Target:    TunnelTargetMCP,
		Method:    http.MethodPost,
		Path:      "/mcp",
		Headers:   map[string][]string{"Content-Type": {"application/json"}, "Authorization": {"Bearer tmcp_tok"}},
		Body:      []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"hello"}}}`),
	}
	encMinReq, err := EncodeTunnelRequest(minReq, MinTunnelPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelRequest at MinTunnelPayloadBytes: %v", err)
	}
	if _, err := DecodeTunnelEnvelope(encMinReq, MinTunnelPayloadBytes); err != nil {
		t.Fatalf("DecodeTunnelEnvelope req at MinTunnelPayloadBytes: %v", err)
	}
	encMinResp, err := EncodeTunnelResponse(TunnelResponse{
		RequestID:  "req_min_cap",
		Target:     TunnelTargetMCP,
		StatusCode: http.StatusOK,
		Headers:    map[string][]string{"Content-Type": {"application/json"}},
		Body:       []byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"ok"}]}}`),
	}, MinTunnelPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelResponse at MinTunnelPayloadBytes: %v", err)
	}
	if _, err := DecodeTunnelEnvelope(encMinResp, MinTunnelPayloadBytes); err != nil {
		t.Fatalf("DecodeTunnelEnvelope resp at MinTunnelPayloadBytes: %v", err)
	}

	// Public-only file load works and validates fingerprint.
	hubPubDoc, err := hub.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	hubPubPath := filepath.Join(dir, "hub-pub.json")
	rawHubPub, _ := json.Marshal(hubPubDoc)
	if err := os.WriteFile(hubPubPath, rawHubPub, 0o600); err != nil {
		t.Fatal(err)
	}
	loadedPub, err := LoadPublicIdentityFile(hubPubPath)
	if err != nil || loadedPub.ID != "hub-home" || !loadedPub.SignPub.Equal(hub.SignPub) {
		t.Fatalf("LoadPublicIdentityFile = (%+v, %v)", loadedPub, err)
	}

	// Peers bundle with valid peer.
	peer1PubDoc, _ := peer1.ExportJSON(false)
	exp := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	peersJSON, _ := json.Marshal(map[string]any{
		"peers": []PeerConfig{{
			ID:             peer1PubDoc.ID,
			Ed25519Public:  peer1PubDoc.Ed25519Public,
			X25519Public:   peer1PubDoc.X25519Public,
			KeyFingerprint: peer1PubDoc.KeyFingerprint,
			ExpiresAt:      exp,
			AllowedTargets: []string{"mcp", "a2a"},
		}},
	})
	peersPath := filepath.Join(dir, "peers.json")
	if err := os.WriteFile(peersPath, peersJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	peers, err := LoadPeersFile(peersPath, hub)
	if err != nil || len(peers) != 1 || !peers[0].AllowsTarget(TunnelTargetMCP) || peers[0].AllowsTarget(TunnelTargetGRPC) {
		t.Fatalf("LoadPeersFile = (%+v, %v)", peers, err)
	}

	// Hub key collision in peers file is refused.
	badPeersJSON, _ := json.Marshal([]PeerConfig{{
		ID:            "impostor",
		Ed25519Public: hubPubDoc.Ed25519Public,
		X25519Public:  peer1PubDoc.X25519Public,
	}})
	if _, err := ParsePeersJSON(badPeersJSON, hub); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("hub key collision err = %v, want ErrInvalidIdentity", err)
	}

	// Unknown allowed_target is refused.
	badTargetJSON, _ := json.Marshal([]PeerConfig{{
		ID:             peer1PubDoc.ID,
		Ed25519Public:  peer1PubDoc.Ed25519Public,
		X25519Public:   peer1PubDoc.X25519Public,
		AllowedTargets: []string{"internal"},
	}})
	if _, err := ParsePeersJSON(badTargetJSON, hub); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("unknown target err = %v, want ErrInvalidIdentity", err)
	}
}

func TestReceivePoll4xxAdvancesClientBackoffAndOutageState(t *testing.T) {
	hub, _ := GenerateIdentity("hub-home")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not_found","message":"wrong path"}`))
	}))
	defer srv.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:               srv.URL,
		Identity:              hub,
		AllowInsecureLoopback: true,
		MinBackoff:            time.Millisecond,
		MaxBackoff:            10 * time.Millisecond,
		OutageThreshold:       2,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Receive(context.Background(), nil, 10); err == nil {
		t.Fatal("expected 404 poll error")
	}
	if st := client.Status(); st.State != StateDegraded || st.ConsecutiveFailures != 1 || st.CurrentBackoff <= 0 {
		t.Fatalf("after 1st 404 poll = %+v, want degraded with backoff", st)
	}
	if _, err := client.Receive(context.Background(), nil, 10); err == nil {
		t.Fatal("expected 2nd 404 poll error")
	}
	if st := client.Status(); st.State != StateOutage || st.ConsecutiveFailures != 2 {
		t.Fatalf("after 2nd 404 poll = %+v, want outage", st)
	}
}
