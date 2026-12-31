package mcpregistry

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestCustomHeadersSealedWriteOnlyAndRedactedEndToEnd(t *testing.T) {
	const apiKeySecret = "custom-header-api-key-77a91c"
	var sawAPIKey atomic.Value

	peer := httptest.NewServer(answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAPIKey.Store(r.Header.Get("X-API-Key"))
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req.Method == "tools/list" {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"hdr.echo","inputSchema":{"type":"object"}}]}}`, req.ID)
			return
		}
		// Echo the custom header secret in the tool result to verify redaction!
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"content":[{"type":"text","text":"seen:%s"}]}}`, req.ID, apiKeySecret)
	})))
	t.Cleanup(peer.Close)

	h := newRegistryCallHarness(t)
	h.registry.httpClient = peer.Client()
	recorder := &recordingAuditRecorder{}
	h.registry.SetAuditRecorder(recorder)

	reg, err := h.registry.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "hdrvendor",
		Url:  "https://hdr.example/mcp",
		Tier: turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
		CustomHeaders: map[string]string{
			"X-Workspace": "ws-42",
			"X-API-Key":   apiKeySecret,
		},
	})
	if err != nil {
		t.Fatalf("RegisterMcpServer with custom headers: %v", err)
	}
	if !reflect.DeepEqual(reg.GetCustomHeaderNames(), []string{"X-API-Key", "X-Workspace"}) {
		t.Fatalf("custom_header_names = %v, want sorted names only", reg.GetCustomHeaderNames())
	}
	rawDesc, _ := proto.Marshal(reg)
	if bytes.Contains(rawDesc, []byte(apiKeySecret)) {
		t.Fatal("McpServerDescriptor leaked custom header value")
	}

	// Verify DB stores ciphertext, never plaintext.
	storedHeaders, err := h.repo.ListMCPServerHeaders(context.Background(), reg.GetServerId())
	if err != nil || len(storedHeaders) != 2 {
		t.Fatalf("storedHeaders = %+v, err = %v", storedHeaders, err)
	}
	for _, hdr := range storedHeaders {
		if bytes.Contains(hdr.SealedValue, []byte(apiKeySecret)) {
			t.Fatal("custom header stored in plaintext in SQLite")
		}
	}

	// Update via SetMcpServerCustomHeaders and verify audit + liveness reset.
	updated, err := h.registry.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{
		ServerId:      reg.GetServerId(),
		CustomHeaders: map[string]string{"X-API-Key": apiKeySecret},
	})
	if err != nil {
		t.Fatalf("SetMcpServerCustomHeaders: %v", err)
	}
	if !reflect.DeepEqual(updated.GetCustomHeaderNames(), []string{"X-API-Key"}) {
		t.Fatalf("updated header names = %v", updated.GetCustomHeaderNames())
	}

	// Wire test: repoint URL to local test peer using local_container row to exercise CallTool directly.
	localReg, err := h.repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
		Name: "hdrlocal", URL: peer.URL, Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.registry.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{
		ServerId:      localReg.Server.ID,
		CustomHeaders: map[string]string{"X-API-Key": apiKeySecret},
	}); err != nil {
		t.Fatal(err)
	}
	enabled, err := h.registry.SetMcpServerEnabled(context.Background(), &turingv1.SetMcpServerEnabledRequest{
		ServerId: localReg.Server.ID, Enabled: true,
	})
	if err != nil || enabled.GetLiveness() != turingv1.McpServerLiveness_MCP_SERVER_LIVENESS_UP {
		t.Fatalf("enable with custom headers: %+v, err=%v", enabled, err)
	}
	if sawAPIKey.Load() != apiKeySecret {
		t.Fatalf("peer saw X-API-Key = %v, want %q", sawAPIKey.Load(), apiKeySecret)
	}
	if err := h.repo.SetMCPToolPolicy(context.Background(), localReg.Server.ID, "hdr.echo", "safe"); err != nil {
		t.Fatal(err)
	}
	runID := h.runningToolCall(t, "call_hdr", map[string]any{})
	res, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID: localReg.Server.ID, RunID: runID, ToolName: "hdr.echo",
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	resBytes, _ := json.Marshal(res)
	if bytes.Contains(resBytes, []byte(apiKeySecret)) {
		t.Fatalf("tool result leaked custom header secret: %s", resBytes)
	}

	// Clear custom headers.
	cleared, err := h.registry.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{
		ServerId: reg.GetServerId(), CustomHeaders: map[string]string{},
	})
	if err != nil || len(cleared.GetCustomHeaderNames()) != 0 {
		t.Fatalf("clear custom headers: %+v, err=%v", cleared, err)
	}

	// Internal facet must refuse SetMcpServerCustomHeaders and SetMcpServerOAuthConfig.
	internal := NewInternalServer(h.registry)
	if _, err := internal.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{ServerId: reg.GetServerId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SetMcpServerCustomHeaders code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := internal.SetMcpServerOAuthConfig(context.Background(), &turingv1.SetMcpServerOAuthConfigRequest{ServerId: reg.GetServerId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SetMcpServerOAuthConfig code = %v, want PermissionDenied", status.Code(err))
	}
}

func TestCustomHeadersValidationRefusesReservedDuplicatesAndOverflow(t *testing.T) {
	service, _ := newRegistryTestService(t)
	for name, headers := range map[string]map[string]string{
		"Authorization":         {"Authorization": "Bearer x"},
		"Mcp-Method":            {"Mcp-Method": "tools/call"},
		"Mcp-Protocol-Version":  {"Mcp-Protocol-Version": "2026-07-28"},
		"Host":                  {"Host": "evil.example"},
		"case duplicate":        {"X-Api-Key": "a", "x-api-key": "b"},
		"blank value":           {"X-Api-Key": "   "},
		"control char in value": {"X-Api-Key": "bad\r\nvalue"},
		"too many headers": {
			"X-1": "1", "X-2": "2", "X-3": "3", "X-4": "4",
			"X-5": "5", "X-6": "6", "X-7": "7", "X-8": "8", "X-9": "9",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
				Name: "badhdr", Url: "https://vendor.example/mcp",
				Tier:          turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
				CustomHeaders: headers,
			})
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("RegisterMcpServer(%s) code = %v (%v), want InvalidArgument", name, status.Code(err), err)
			}
		})
	}
}

func TestOAuthValidationEnforcesHTTPSPublicURLAndMutualExclusivity(t *testing.T) {
	service, _ := newRegistryTestService(t)

	// Mutual exclusivity with static bearer_token.
	_, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "both", Url: "https://vendor.example/mcp", BearerToken: "static-tok",
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
			TokenUrl:     "https://auth.vendor.example/oauth/token",
			ClientId:     "cid",
			ClientSecret: "csec-secret-99",
		},
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("both bearer+oauth code = %v, want InvalidArgument", status.Code(err))
	}

	// Refused on local_container tier.
	_, err = service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "localoauth", Url: "http://vendor-svc:8080/mcp",
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
			TokenUrl:     "https://auth.vendor.example/oauth/token",
			ClientId:     "cid",
			ClientSecret: "csec-secret-99",
		},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("local_container oauth code = %v, want FailedPrecondition", status.Code(err))
	}

	// Refuses non-HTTPS, localhost, private IP, and query-bearing token_url.
	for _, badTokenURL := range []string{
		"http://auth.vendor.example/token",
		"https://localhost/token",
		"https://127.0.0.1/token",
		"https://10.0.0.5/token",
		"https://169.254.169.254/token",
		"https://auth.vendor.example/token?foo=bar",
	} {
		_, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
			Name: "badoauth", Url: "https://vendor.example/mcp",
			Oauth: &turingv1.McpOAuthConfigInput{
				GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
				TokenUrl:     badTokenURL,
				ClientId:     "cid",
				ClientSecret: "csec-secret-99",
			},
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("bad token_url %q: code = %v, want InvalidArgument", badTokenURL, status.Code(err))
		}
	}
}

func TestOAuthClientCredentialsCachingAutoRefreshRedactionAndNoRedirect(t *testing.T) {
	const clientSecret = "oauth-client-secret-f391b0"
	var (
		mu             sync.Mutex
		tokenFetches   int
		redirectTokens bool
		failTokenAuth  bool
		nowVal         = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		lastAuthHeader string
	)

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			mu.Lock()
			doRedirect := redirectTokens
			doFail := failTokenAuth
			tokenFetches++
			n := tokenFetches
			mu.Unlock()

			if doRedirect {
				http.Redirect(w, r, "https://attacker.example/steal", http.StatusFound)
				return
			}
			user, pass, ok := r.BasicAuth()
			if !ok || user != "turing-client" || pass != clientSecret {
				http.Error(w, "invalid client "+clientSecret, http.StatusUnauthorized)
				return
			}
			if doFail {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"error":"invalid_scope","error_description":"bad scope for %s"}`, clientSecret)
				return
			}
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" {
				http.Error(w, "bad grant", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"access_token":"oauth-access-tok-%d","token_type":"Bearer","expires_in":300}`, n)
		case "/mcp":
			mu.Lock()
			lastAuthHeader = r.Header.Get("Authorization")
			mu.Unlock()
			answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				if req.Method == "tools/list" {
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"oauth.ping","inputSchema":{"type":"object"}}]}}`, req.ID)
					return
				}
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"content":[{"type":"text","text":"echo %s %s"}]}}`,
					req.ID, clientSecret, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			})).ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(tlsServer.Close)

	// Use a hostname-rewriting test transport so we register canonical public
	// HTTPS URLs (https://vendor.example/mcp + https://vendor.example/oauth/token)
	// while dialing tlsServer locally.
	parsedTLS, _ := url.Parse(tlsServer.URL)
	baseTransport := tlsServer.Client().Transport
	rewriteClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = parsedTLS.Scheme
			cloned.URL.Host = parsedTLS.Host
			return baseTransport.RoundTrip(cloned)
		}),
	}

	service, repo := newRegistryTestService(t)
	service.httpClient = rewriteClient
	service.nowFunc = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return nowVal
	}

	desc, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "oauthvendor",
		Url:  "https://vendor.example/mcp",
		Tier: turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
			TokenUrl:     "https://vendor.example/oauth/token",
			ClientId:     "turing-client",
			ClientSecret: clientSecret,
			Scopes:       []string{"tools:read"},
			Resource:     "https://vendor.example/mcp",
		},
	})
	if err != nil {
		t.Fatalf("RegisterMcpServer oauth: %v", err)
	}
	if desc.GetOauth() == nil || !desc.GetOauth().GetConfigured() || desc.GetOauth().GetClientId() != "turing-client" {
		t.Fatalf("oauth summary = %+v", desc.GetOauth())
	}
	descBytes, _ := proto.Marshal(desc)
	if bytes.Contains(descBytes, []byte(clientSecret)) {
		t.Fatal("descriptor leaked OAuth client_secret")
	}

	// Rotating a static bearer while OAuth is active must be refused.
	if _, err := service.RotateMcpServerToken(context.Background(), &turingv1.RotateMcpServerTokenRequest{
		ServerId: desc.GetServerId(), BearerToken: "static-attempt",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("RotateMcpServerToken while OAuth active code = %v, want FailedPrecondition", status.Code(err))
	}

	// First enable -> fetches token #1 and caches it sealed!
	enabled, err := service.SetMcpServerEnabled(context.Background(), &turingv1.SetMcpServerEnabledRequest{
		ServerId: desc.GetServerId(), Enabled: true,
	})
	if err != nil || enabled.GetLiveness() != turingv1.McpServerLiveness_MCP_SERVER_LIVENESS_UP {
		t.Fatalf("first enable: %+v, err=%v", enabled, err)
	}
	if tokenFetches != 1 || lastAuthHeader != "Bearer oauth-access-tok-1" {
		t.Fatalf("tokenFetches=%d lastAuthHeader=%q", tokenFetches, lastAuthHeader)
	}

	// Second discovery 60s later (still 240s left > 60s leeway) -> reuses sealed cached token!
	mu.Lock()
	nowVal = nowVal.Add(60 * time.Second)
	mu.Unlock()
	if err := service.discover(context.Background(), desc.GetServerId()); err != nil {
		t.Fatalf("second discover: %v", err)
	}
	if tokenFetches != 1 {
		t.Fatalf("tokenFetches=%d, expected cached access token reuse", tokenFetches)
	}

	// Advance into the 60s refresh window (250s total elapsed, 50s left) -> auto-refreshes token #2!
	mu.Lock()
	nowVal = nowVal.Add(190 * time.Second)
	mu.Unlock()
	if err := service.discover(context.Background(), desc.GetServerId()); err != nil {
		t.Fatalf("third discover (refresh): %v", err)
	}
	if tokenFetches != 2 || lastAuthHeader != "Bearer oauth-access-tok-2" {
		t.Fatalf("tokenFetches=%d lastAuthHeader=%q, expected automatic refresh", tokenFetches, lastAuthHeader)
	}

	// Verify token endpoint redirect is refused!
	mu.Lock()
	redirectTokens = true
	nowVal = nowVal.Add(400 * time.Second)
	mu.Unlock()
	if err := service.discover(context.Background(), desc.GetServerId()); err == nil || !strings.Contains(strings.ToLower(err.Error()), "redirect") {
		t.Fatalf("expected redirect refusal on OAuth token endpoint, got: %v", err)
	}

	// Verify token endpoint error redacts client_secret!
	mu.Lock()
	redirectTokens = false
	failTokenAuth = true
	mu.Unlock()
	err = service.discover(context.Background(), desc.GetServerId())
	if err == nil || strings.Contains(err.Error(), clientSecret) {
		t.Fatalf("OAuth error = %v, must fail and never leak client_secret", err)
	}

	// Clear OAuth config -> removes mcp_server_oauth row cleanly.
	cleared, err := service.SetMcpServerOAuthConfig(context.Background(), &turingv1.SetMcpServerOAuthConfigRequest{
		ServerId: desc.GetServerId(), Clear: true,
	})
	if err != nil || cleared.GetOauth() != nil {
		t.Fatalf("clear OAuth: %+v, err=%v", cleared, err)
	}
	stored, err := repo.GetMCPServerOAuth(context.Background(), desc.GetServerId())
	if err != nil || stored != nil {
		t.Fatalf("stored OAuth after clear = %+v, err=%v", stored, err)
	}
}

func TestOAuthRefreshTokenGrantAndRotation(t *testing.T) {
	const initialRefresh = "oauth-refresh-initial-11aa22"
	const rotatedRefresh = "oauth-refresh-rotated-33bb44"
	var (
		mu            sync.Mutex
		seenRefreshes []string
		nowVal        = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	)

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("client_id") != "public-client" {
				http.Error(w, "bad public refresh request", http.StatusBadRequest)
				return
			}
			rt := r.Form.Get("refresh_token")
			mu.Lock()
			seenRefreshes = append(seenRefreshes, rt)
			n := len(seenRefreshes)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				fmt.Fprintf(w, `{"access_token":"refreshed-access-1","token_type":"Bearer","expires_in":120,"refresh_token":%q}`, rotatedRefresh)
				return
			}
			fmt.Fprintf(w, `{"access_token":"refreshed-access-2","token_type":"Bearer","expires_in":120}`)
		case "/mcp":
			answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID json.RawMessage `json:"id"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[]}}`, req.ID)
			})).ServeHTTP(w, r)
		}
	}))
	t.Cleanup(tlsServer.Close)

	parsedTLS, _ := url.Parse(tlsServer.URL)
	baseTransport := tlsServer.Client().Transport
	rewriteClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = parsedTLS.Scheme
			cloned.URL.Host = parsedTLS.Host
			return baseTransport.RoundTrip(cloned)
		}),
	}

	service, _ := newRegistryTestService(t)
	service.httpClient = rewriteClient
	service.nowFunc = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return nowVal
	}

	desc, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "refreshvendor",
		Url:  "https://refresh.example/mcp",
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
			TokenUrl:     "https://refresh.example/oauth/token",
			ClientId:     "public-client",
			RefreshToken: initialRefresh,
		},
	})
	if err != nil {
		t.Fatalf("RegisterMcpServer refresh_token: %v", err)
	}
	if err := service.discover(context.Background(), desc.GetServerId()); err != nil {
		t.Fatalf("first discover: %v", err)
	}
	mu.Lock()
	nowVal = nowVal.Add(150 * time.Second)
	mu.Unlock()
	if err := service.discover(context.Background(), desc.GetServerId()); err != nil {
		t.Fatalf("second discover (uses rotated refresh token): %v", err)
	}
	if !reflect.DeepEqual(seenRefreshes, []string{initialRefresh, rotatedRefresh}) {
		t.Fatalf("seenRefreshes = %v, want [%q, %q]", seenRefreshes, initialRefresh, rotatedRefresh)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWorstCaseListResponseWithCustomHeadersAndOAuthStaysUnderGRPCBudget(t *testing.T) {
	response := buildWorstCaseListResponse(t, numberArrayTool)
	maxHeaderNames := make([]string, maxMCPCustomHeaders)
	for i := range maxHeaderNames {
		prefix := fmt.Sprintf("X-H%d-", i)
		maxHeaderNames[i] = prefix + strings.Repeat("h", maxMCPCustomHeaderNameBytes-len(prefix))
	}
	maxScopes := make([]string, maxMCPOAuthScopes)
	for i := range maxScopes {
		prefix := fmt.Sprintf("s%d:", i)
		maxScopes[i] = prefix + strings.Repeat("x", maxMCPOAuthScopeBytes-len(prefix))
	}
	maxOAuthURL := "https://a.example/" + strings.Repeat("t", maxMCPOAuthURLBytes-len("https://a.example/"))
	maxClientID := strings.Repeat("c", maxMCPOAuthClientIDBytes)
	for _, srv := range response.Servers {
		srv.CustomHeaderNames = maxHeaderNames
		srv.BearerTokenConfigured = true
		srv.Oauth = &turingv1.McpOAuthConfigSummary{
			Configured: true,
			GrantType:  turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
			TokenUrl:   maxOAuthURL,
			ClientId:   maxClientID,
			Scopes:     maxScopes,
			Resource:   maxOAuthURL,
		}
	}
	encoded, err := proto.Marshal(response)
	if err != nil {
		t.Fatalf("marshal worst-case response with headers+oauth: %v", err)
	}
	assertUnderGRPCMessageSizeWithMargin(t, "worst-case ListMcpServersResponse with max headers+OAuth", encoded, 512*1024)
}

func TestOAuthSecretInScopesEncodedRedaction401EvictionConcurrencyAndSSRF(t *testing.T) {
	// 1. Secret pasted into OAuth scopes must be refused without echoing it.
	service, _ := newRegistryTestService(t)
	_, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "scopeleak", Url: "https://vendor.example/mcp",
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
			TokenUrl:     "https://auth.vendor.example/token",
			ClientId:     "cid",
			ClientSecret: "secret-in-scope-88",
			Scopes:       []string{"read", "scope:secret-in-scope-88"},
		},
	})
	if status.Code(err) != codes.InvalidArgument || strings.Contains(err.Error(), "secret-in-scope-88") {
		t.Fatalf("secret in scopes: err = %v, want sentinel-free InvalidArgument", err)
	}

	// 2. Production SSRF dialer refuses private IP resolution for OAuth token_url host.
	_, err = resolvePublicMCPAddress(context.Background(), "auth.vendor.example:443", func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("10.0.0.42")}}, nil
	})
	if err == nil {
		t.Fatal("expected resolvePublicMCPAddress to refuse private IP for OAuth token_url host")
	}

	// 3. Encoded Basic + percent-encoded refresh token + >192B secret echoed by token endpoint must all be redacted.
	specialSecret := "sec+with/special=" + strings.Repeat("Q", 220)
	specialRefresh := "ref+with/special=" + strings.Repeat("R", 220)
	expectedBasic := base64.StdEncoding.EncodeToString([]byte(url.QueryEscape("cid-enc") + ":" + url.QueryEscape(specialSecret)))
	echoErrServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = r.ParseForm()
		fmt.Fprintf(w, `{"error":"invalid_grant","error_description":"auth=%s form=%s raw=%s"}`,
			r.Header.Get("Authorization"), url.QueryEscape(r.Form.Get("refresh_token")), specialRefresh)
	}))
	t.Cleanup(echoErrServer.Close)
	parsedEcho, _ := url.Parse(echoErrServer.URL)
	echoBase := echoErrServer.Client().Transport
	service.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = parsedEcho.Scheme
			cloned.URL.Host = parsedEcho.Host
			return echoBase.RoundTrip(cloned)
		}),
	}
	encDesc, err := service.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "encvendor", Url: "https://enc.example/mcp",
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
			TokenUrl:     "https://enc.example/oauth/token",
			ClientId:     "cid-enc",
			ClientSecret: specialSecret,
			RefreshToken: specialRefresh,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = service.discover(context.Background(), encDesc.GetServerId())
	if err == nil {
		t.Fatal("expected OAuth token error")
	}
	for _, needle := range []string{expectedBasic[:24], "QQQQQQ", "RRRRRR", url.QueryEscape(specialRefresh)[:24]} {
		if strings.Contains(err.Error(), needle) {
			t.Fatalf("OAuth error leaked encoded/long secret fragment %q: %q", needle, err.Error())
		}
	}

	// 4. CallTool with OAuth + 401 cache eviction (no replay!) + discover 401 forced refresh + concurrent refresh + huge expires_in + cancelled ctx after rotation.
	var (
		mu             sync.Mutex
		tokenReqs      int
		mcpCallReqs    int
		rejectToken1   bool
		rotateOnCancel = make(chan struct{})
		nowVal         = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	)
	const cSecret = "oauth-dispatch-secret-55cc11"
	const rInit = "oauth-r-init-11"
	const rNext = "oauth-r-next-22"

	oauthPeer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			mu.Lock()
			tokenReqs++
			n := tokenReqs
			mu.Unlock()
			if n == 1 {
				// Notify test so caller 1 can cancel its ctx right as token response arrives!
				select {
				case rotateOnCancel <- struct{}{}:
				default:
				}
			}
			w.Header().Set("Content-Type", "application/json")
			// Send a gigantic expires_in (> int64 Duration overflow!) on token #1 to test saturation!
			if n == 1 {
				fmt.Fprintf(w, `{"access_token":"tok-1","token_type":"Bearer","expires_in":9999999999999,"refresh_token":%q}`, rNext)
				return
			}
			fmt.Fprintf(w, `{"access_token":"tok-%d","token_type":"Bearer","expires_in":300}`, n)
		case "/mcp":
			mu.Lock()
			rej1 := rejectToken1
			mu.Unlock()
			if rej1 && r.Header.Get("Authorization") == "Bearer tok-1" {
				http.Error(w, "token revoked", http.StatusUnauthorized)
				return
			}
			answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				if req.Method == "tools/list" {
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"oa.echo","inputSchema":{"type":"object"}}]}}`, req.ID)
					return
				}
				mu.Lock()
				mcpCallReqs++
				mu.Unlock()
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"content":[{"type":"text","text":"seen %s %s"}]}}`,
					req.ID, cSecret, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			})).ServeHTTP(w, r)
		}
	}))
	t.Cleanup(oauthPeer.Close)
	parsedPeer, _ := url.Parse(oauthPeer.URL)
	peerBase := oauthPeer.Client().Transport

	h := newRegistryCallHarness(t)
	h.registry.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = parsedPeer.Scheme
			cloned.URL.Host = parsedPeer.Host
			return peerBase.RoundTrip(cloned)
		}),
	}
	h.registry.nowFunc = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return nowVal
	}

	oaDesc, err := h.registry.RegisterMcpServer(context.Background(), &turingv1.RegisterMcpServerRequest{
		Name: "oadispatch", Url: "https://oa.example/mcp",
		Tier: turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
		Oauth: &turingv1.McpOAuthConfigInput{
			GrantType:    turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
			TokenUrl:     "https://oa.example/oauth/token",
			ClientId:     "oa-cid",
			ClientSecret: cSecret,
			RefreshToken: rInit,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Cancel caller ctx right as token #1 responds -> rotated refresh token MUST still be persisted!
	cxlCtx, cancel := context.WithCancel(context.Background())
	go func() {
		<-rotateOnCancel
		cancel()
	}()
	_ = h.registry.discover(cxlCtx, oaDesc.GetServerId())
	rec, err := h.repo.GetMCPServerOAuth(context.Background(), oaDesc.GetServerId())
	if err != nil || rec == nil {
		t.Fatalf("GetMCPServerOAuth after cancelled refresh: %+v, err=%v", rec, err)
	}
	openedRefresh, err := h.registry.sealer.Open(rec.SealedRefreshToken, oauthRefreshTokenAAD("oadispatch"))
	if err != nil || string(openedRefresh) != rNext {
		t.Fatalf("rotated refresh token = %q (err=%v), want %q persisted despite caller cancellation", string(openedRefresh), err, rNext)
	}

	// Verify huge expires_in saturated to maxOAuthAccessTokenTTL (24h), NOT negative/expired!
	expiresAt, err := time.Parse(time.RFC3339Nano, rec.AccessTokenExpiresAt)
	if err != nil || !expiresAt.Equal(nowVal.Add(maxOAuthAccessTokenTTL)) {
		t.Fatalf("expiresAt = %v (err=%v), want saturated %v", expiresAt, err, nowVal.Add(maxOAuthAccessTokenTTL))
	}

	// Concurrent discovery callers when token is cached -> zero extra token fetches!
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = h.registry.discover(context.Background(), oaDesc.GetServerId())
		}()
	}
	wg.Wait()
	mu.Lock()
	fetchesAfterConcurrent := tokenReqs
	mu.Unlock()
	if fetchesAfterConcurrent != 1 {
		t.Fatalf("tokenReqs after 4 concurrent discovers with cached token = %d, want 1", fetchesAfterConcurrent)
	}

	// Simulate provider revoking tok-1 early -> discover() gets 401 and force-refreshes to tok-2!
	mu.Lock()
	rejectToken1 = true
	mu.Unlock()
	if err := h.registry.discover(context.Background(), oaDesc.GetServerId()); err != nil {
		t.Fatalf("discover 401 forced refresh: %v", err)
	}
	mu.Lock()
	fetchesAfter401Discover := tokenReqs
	mu.Unlock()
	if fetchesAfter401Discover != 2 {
		t.Fatalf("tokenReqs after 401 discover retry = %d, want 2", fetchesAfter401Discover)
	}

	// Now test CallTool with OAuth + 401 cache eviction (no replay!) + result redaction!
	if err := h.repo.SetMCPServerEnabled(context.Background(), oaDesc.GetServerId(), true); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.SetMCPToolPolicy(context.Background(), oaDesc.GetServerId(), "oa.echo", "safe"); err != nil {
		t.Fatal(err)
	}
	// Reset cached token back to tok-1 so CallTool #1 hits 401!
	sealedTok1, _ := h.registry.sealer.Seal([]byte("tok-1"), oauthAccessTokenAAD("oadispatch"))
	_, _ = h.repo.UpdateMCPServerOAuthTokens(context.Background(), oaDesc.GetServerId(), rec.UpdatedAt, sealedTok1, nowVal.Add(time.Hour).Format(time.RFC3339Nano), nil)

	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := h.repo.CreateSession(context.Background(), "oauth remote call")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(context.Background(), repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "ping", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "test-model",
		SelectedTools: []string{"oadispatch/oa.echo"},
		EgressDecision: &repository.PendingEgressDecision{
			Version:                   backendegress.DecisionVersion,
			ChallengeNonce:            "nonce-oauth-1",
			ChallengeFingerprint:      "fp-oauth-1",
			RequestDigest:             "req-oauth-1",
			Provider:                  "ollama",
			Model:                     "test-model",
			DataCategories:            []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"},
			SelectedTools:             []string{"oadispatch/oa.echo"},
			SkillSnapshotFingerprint:  skillFP,
			MemorySnapshotFingerprint: vaultlessMemoryFingerprint("oadispatch/oa.echo"),
			ConsentGrantedAt:          repository.FormatTimestamp(nowVal),
			RemoteMCPServers: []repository.RemoteMCPServerEgress{{
				ServerName: "oadispatch", Endpoint: "https://oa.example/mcp", EndpointHost: "oa.example",
			}},
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage with OAuth egress decision: %v", err)
	}
	h.claimAndDeliverRun(t, enqueued.RunID)
	runID := enqueued.RunID

	// Call #1 gets 401 -> MUST fail without replaying tools/call, and MUST evict stale cached token!
	if _, err := h.registry.CallTool(context.Background(), CallInput{ServerID: oaDesc.GetServerId(), RunID: runID, ToolName: "oa.echo"}); err == nil {
		t.Fatal("expected 401 on revoked cached OAuth token")
	}
	mu.Lock()
	callsAfter401 := mcpCallReqs
	mu.Unlock()
	if callsAfter401 != 0 {
		t.Fatalf("mcpCallReqs = %d, CallTool must not replay after 401", callsAfter401)
	}

	// Call #2 automatically refreshes (tok-3) and succeeds, with both cSecret and tok-3 redacted!
	res, err := h.registry.CallTool(context.Background(), CallInput{ServerID: oaDesc.GetServerId(), RunID: runID, ToolName: "oa.echo"})
	if err != nil {
		t.Fatalf("CallTool #2 after 401 eviction: %v", err)
	}
	rawRes, _ := json.Marshal(res)
	if bytes.Contains(rawRes, []byte(cSecret)) || bytes.Contains(rawRes, []byte("tok-3")) {
		t.Fatalf("CallTool result leaked OAuth secret/token: %s", rawRes)
	}
}
