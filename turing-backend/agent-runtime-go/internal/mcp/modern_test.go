package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

type observedHTTPRequest struct {
	Method      string
	Params      map[string]any
	Headers     http.Header
	RawProtocol string
}

// wrapObserveHTTP records every incoming JSON-RPC POST request (method, params,
// and headers) before delegating to next.
func wrapObserveHTTP(next http.Handler) (http.Handler, func() []observedHTTPRequest) {
	var mu sync.Mutex
	var recorded []observedHTTPRequest
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}
		var env struct {
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		_ = json.Unmarshal(body, &env)
		mu.Lock()
		recorded = append(recorded, observedHTTPRequest{
			Method:      env.Method,
			Params:      env.Params,
			Headers:     r.Header.Clone(),
			RawProtocol: r.Header.Get(mcpwire.ProtocolVersionHeader),
		})
		mu.Unlock()
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
	return handler, func() []observedHTTPRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]observedHTTPRequest(nil), recorded...)
	}
}

func newSDKPeer(t *testing.T, serverOpts *sdk.ServerOptions, httpOpts *sdk.StreamableHTTPOptions) (*httptest.Server, func() []observedHTTPRequest) {
	t.Helper()
	server := sdk.NewServer(&sdk.Implementation{Name: "sdk-peer", Version: "1.0.0"}, serverOpts)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "stock.echo",
		Description: "Echo the supplied text.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdk.CallToolRequest, in stockEchoInput) (*sdk.CallToolResult, any, error) {
		return &sdk.CallToolResult{
			Content: []sdk.Content{&sdk.TextContent{Text: "echo:" + in.Text}},
		}, nil, nil
	})
	handler, observed := wrapObserveHTTP(sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server }, httpOpts,
	))
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	return httpServer, observed
}

func TestModernOnlySDKPeerFailsWithTyped32022InLegacyAndSucceedsInDual(t *testing.T) {
	peer, observed := newSDKPeer(
		t,
		&sdk.ServerOptions{SupportedProtocolVersions: []string{mcpwire.ModernProtocolVersion}},
		&sdk.StreamableHTTPOptions{Stateless: true},
	)

	// Legacy client receives typed non-retryable -32022 error with supported versions preserved.
	legacyClient := NewClientWithOptions(peer.URL, "", peer.Client(), ClientOptions{Era: mcpwire.ClientEraLegacy})
	_, err := legacyClient.ListTools(context.Background())
	if err == nil {
		t.Fatal("legacy client ListTools against modern-only SDK peer succeeded, want -32022")
	}
	if Retryable(err) {
		t.Fatalf("legacy client error %v reported retryable, want non-retryable", err)
	}
	var peerErr *mcpwire.PeerHTTPError
	if !errors.As(err, &peerErr) || peerErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("error = %T %v, want *mcpwire.PeerHTTPError with HTTP 400", err, err)
	}
	var rpcErr JSONRPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != mcpwire.CodeUnsupportedProtocolVersion {
		t.Fatalf("error = %T %v, want JSONRPCError %d", err, err, mcpwire.CodeUnsupportedProtocolVersion)
	}
	supported, ok := rpcErr.SupportedVersions()
	if !ok || !reflect.DeepEqual(supported, []string{mcpwire.ModernProtocolVersion}) {
		t.Fatalf("SupportedVersions() = (%v, %t), want ([%s], true)", supported, ok, mcpwire.ModernProtocolVersion)
	}

	// Dual-era client negotiates 2026-07-28 via server/discover, lists/calls tools, and pings via server/discover.
	dualClient := NewClientWithOptions(peer.URL, "bearer-tok", peer.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
	tools, err := dualClient.ListTools(context.Background())
	if err != nil {
		t.Fatalf("dual ListTools: %v", err)
	}
	if len(tools) != 1 || tools[0]["name"] != "stock.echo" {
		t.Fatalf("tools = %#v, want stock.echo", tools)
	}
	if dualClient.connection.Era() != mcpwire.EraModern || dualClient.connection.Version() != mcpwire.ModernProtocolVersion {
		t.Fatalf("connection = (%q, %q), want (modern, %q)", dualClient.connection.Era(), dualClient.connection.Version(), mcpwire.ModernProtocolVersion)
	}

	res, err := dualClient.CallTool(context.Background(), "stock.echo", map[string]any{"text": "modern"}, "app-cap", "prov-cap")
	if err != nil {
		t.Fatalf("dual CallTool: %v", err)
	}
	content, _ := res["content"].([]any)
	if len(content) != 1 || content[0].(map[string]any)["text"] != "echo:modern" {
		t.Fatalf("CallTool result = %#v, want echo:modern", res)
	}

	if err := dualClient.Ping(context.Background()); err != nil {
		t.Fatalf("dual Ping: %v", err)
	}

	// Verify modern wire headers and _meta on the dual client's requests (skip the first legacy initialize).
	reqs := observed()
	dualReqs := reqs[1:]
	wantMethods := []string{
		mcpwire.MethodServerDiscover,
		mcpwire.MethodToolsList,
		mcpwire.MethodToolsCall,
		mcpwire.MethodServerDiscover,
	}
	if len(dualReqs) != len(wantMethods) {
		t.Fatalf("dual requests count = %d, want %d", len(dualReqs), len(wantMethods))
	}
	for i, wantMethod := range wantMethods {
		req := dualReqs[i]
		if req.Method != wantMethod {
			t.Errorf("request %d method = %q, want %q", i, req.Method, wantMethod)
		}
		if got := req.Headers.Get(mcpwire.ProtocolVersionHeader); got != mcpwire.ModernProtocolVersion {
			t.Errorf("request %d %s = %q, want %q", i, mcpwire.ProtocolVersionHeader, got, mcpwire.ModernProtocolVersion)
		}
		if got := req.Headers.Get(mcpwire.MethodHeader); got != wantMethod {
			t.Errorf("request %d %s = %q, want %q", i, mcpwire.MethodHeader, got, wantMethod)
		}
		if got := req.Headers.Get(mcpwire.SessionHeader); got != "" {
			t.Errorf("request %d unexpectedly sent %s = %q on modern era", i, mcpwire.SessionHeader, got)
		}
		meta, _ := req.Params["_meta"].(map[string]any)
		if meta == nil || meta[mcpwire.MetaKeyProtocolVersion] != mcpwire.ModernProtocolVersion {
			t.Errorf("request %d missing modern _meta protocolVersion: %#v", i, req.Params)
		}
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		if len(caps) != 0 {
			t.Errorf("request %d advertised client capabilities %#v; runtime must never advertise tasks", i, caps)
		}
		if wantMethod == mcpwire.MethodToolsCall {
			if got := req.Headers.Get(mcpwire.NameHeader); got != "stock.echo" {
				t.Errorf("tools/call %s = %q, want stock.echo", mcpwire.NameHeader, got)
			}
			if meta["approvalToken"] != "app-cap" || meta["provenanceToken"] != "prov-cap" {
				t.Errorf("tools/call _meta lost Turing capability tokens: %#v", meta)
			}
		}
	}
}

func TestDualEraStatelessSDKPeerNegotiatesModern(t *testing.T) {
	peer, observed := newSDKPeer(t, nil, &sdk.StreamableHTTPOptions{Stateless: true})
	client := NewClientWithOptions(peer.URL, "", peer.Client(), ClientOptions{Era: mcpwire.ClientEraDual})

	tools, err := client.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 1 || tools[0]["name"] != "stock.echo" {
		t.Fatalf("tools = %#v", tools)
	}
	if client.connection.Era() != mcpwire.EraModern || client.connection.Version() != mcpwire.ModernProtocolVersion {
		t.Fatalf("negotiated = (%q, %q), want (modern, %q)", client.connection.Era(), client.connection.Version(), mcpwire.ModernProtocolVersion)
	}

	if _, err := client.CallTool(context.Background(), "stock.echo", map[string]any{"text": "dual"}); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	for _, req := range observed() {
		if req.Method == mcpwire.MethodInitialize || req.Method == mcpwire.NotificationInitialized {
			t.Fatalf("dual client unexpectedly fell back to legacy %q against dual-era stateless peer", req.Method)
		}
	}
}

func TestLegacyStatefulSDKPeersFallBackCleanlyInDualMode(t *testing.T) {
	cases := []struct {
		name       string
		serverOpts *sdk.ServerOptions
	}{
		{
			name:       "stateful default versions (discover excludes 2026-07-28)",
			serverOpts: nil,
		},
		{
			name:       "stateful legacy-only 2025-11-25 (discover returns -32022)",
			serverOpts: &sdk.ServerOptions{SupportedProtocolVersions: []string{mcpwire.ProtocolVersion}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			peer, observed := newSDKPeer(t, tc.serverOpts, &sdk.StreamableHTTPOptions{Stateless: false})
			client := NewClientWithOptions(peer.URL, "", peer.Client(), ClientOptions{Era: mcpwire.ClientEraDual})

			tools, err := client.ListTools(context.Background())
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}
			if len(tools) != 1 || tools[0]["name"] != "stock.echo" {
				t.Fatalf("tools = %#v", tools)
			}
			if client.connection.Era() != mcpwire.EraLegacy || client.connection.Version() != mcpwire.ProtocolVersion {
				t.Fatalf("negotiated = (%q, %q), want (legacy, %q)", client.connection.Era(), client.connection.Version(), mcpwire.ProtocolVersion)
			}

			res, err := client.CallTool(context.Background(), "stock.echo", map[string]any{"text": "legacy"})
			if err != nil {
				t.Fatalf("CallTool: %v", err)
			}
			content, _ := res["content"].([]any)
			if len(content) != 1 || content[0].(map[string]any)["text"] != "echo:legacy" {
				t.Fatalf("result = %#v", res)
			}

			if err := client.Ping(context.Background()); err != nil {
				t.Fatalf("Ping: %v", err)
			}

			reqs := observed()
			gotMethods := make([]string, len(reqs))
			for i, r := range reqs {
				gotMethods[i] = r.Method
			}
			want := []string{
				mcpwire.MethodServerDiscover,
				mcpwire.MethodInitialize,
				mcpwire.NotificationInitialized,
				mcpwire.MethodToolsList,
				mcpwire.MethodToolsCall,
				mcpwire.MethodPing,
			}
			if !reflect.DeepEqual(gotMethods, want) {
				t.Fatalf("methods = %v, want %v", gotMethods, want)
			}
			// Legacy initialize must not carry Mcp-Protocol-Version or Mcp-Session-Id.
			if reqs[1].Headers.Get(mcpwire.ProtocolVersionHeader) != "" || reqs[1].Headers.Get(mcpwire.SessionHeader) != "" {
				t.Fatalf("fallback initialize carried unexpected headers: version=%q session=%q",
					reqs[1].Headers.Get(mcpwire.ProtocolVersionHeader), reqs[1].Headers.Get(mcpwire.SessionHeader))
			}
			// Subsequent legacy calls must carry the assigned session id and 2025-11-25.
			for _, idx := range []int{2, 3, 4, 5} {
				if reqs[idx].Headers.Get(mcpwire.ProtocolVersionHeader) != mcpwire.ProtocolVersion {
					t.Errorf("request %d (%s) version = %q, want %q", idx, reqs[idx].Method, reqs[idx].Headers.Get(mcpwire.ProtocolVersionHeader), mcpwire.ProtocolVersion)
				}
				if reqs[idx].Headers.Get(mcpwire.SessionHeader) == "" {
					t.Errorf("request %d (%s) missing %s", idx, reqs[idx].Method, mcpwire.SessionHeader)
				}
			}
		})
	}
}

func TestPeerHTTPErrorsPreserveBodyAndRedactAllSecrets(t *testing.T) {
	const (
		bearerToken     = `bearer-"sec\ret-111`
		approvalToken   = `approval-"cap\222`
		provenanceToken = `provenance-"cap\333`
	)

	assertNoSecrets := func(t *testing.T, label, text string) {
		t.Helper()
		for _, secret := range []string{bearerToken, approvalToken, provenanceToken} {
			if strings.Contains(text, secret) {
				t.Fatalf("%s leaked raw secret %q: %s", label, secret, text)
			}
			if escaped := jsonEscapedInner(secret, false); escaped != "" && strings.Contains(text, escaped) {
				t.Fatalf("%s leaked JSON-escaped secret %q: %s", label, escaped, text)
			}
		}
	}

	t.Run("plain-text non-2xx HTTP error preserves snippet and redacts secrets", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, "denied for %s / %s / %s", bearerToken, approvalToken, provenanceToken)
		})))
		defer server.Close()

		client := NewClient(server.URL, bearerToken, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, approvalToken, provenanceToken)
		if err == nil {
			t.Fatal("CallTool succeeded, want HTTP 401 error")
		}
		if Retryable(err) {
			t.Fatal("401 must not be retryable")
		}
		var peerErr *mcpwire.PeerHTTPError
		if !errors.As(err, &peerErr) || peerErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("error = %T %v, want *mcpwire.PeerHTTPError 401", err, err)
		}
		if !strings.Contains(peerErr.BodySnippet, "denied for") || !strings.Contains(peerErr.BodySnippet, redactedSecretMarker) {
			t.Fatalf("BodySnippet = %q, want preserved text with redaction marker", peerErr.BodySnippet)
		}
		assertNoSecrets(t, "err.Error()", err.Error())
		assertNoSecrets(t, "BodySnippet", peerErr.BodySnippet)
	})

	t.Run("JSON-RPC non-2xx HTTP error redacts message while keeping clean supported versions", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      answeredID(r),
				"error": map[string]any{
					"code":    mcpwire.CodeUnsupportedProtocolVersion,
					"message": fmt.Sprintf("rejected bearer=%s approval=%s prov=%s", bearerToken, approvalToken, provenanceToken),
					"data": map[string]any{
						"supported": []string{mcpwire.ModernProtocolVersion},
					},
				},
			})
			_, _ = w.Write(payload)
		})))
		defer server.Close()

		client := NewClient(server.URL, bearerToken, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, approvalToken, provenanceToken)
		if err == nil || Retryable(err) {
			t.Fatalf("CallTool err = %v (retryable=%t), want non-retryable -32022", err, Retryable(err))
		}
		var peerErr *mcpwire.PeerHTTPError
		if !errors.As(err, &peerErr) || peerErr.JSONRPC == nil {
			t.Fatalf("error = %T %v, want *mcpwire.PeerHTTPError with JSONRPC", err, err)
		}
		var rpcErr JSONRPCError
		if !errors.As(err, &rpcErr) || rpcErr.Code != mcpwire.CodeUnsupportedProtocolVersion {
			t.Fatalf("rpcErr = %+v, want -32022", rpcErr)
		}
		supported, ok := rpcErr.SupportedVersions()
		if !ok || !reflect.DeepEqual(supported, []string{mcpwire.ModernProtocolVersion}) {
			t.Fatalf("SupportedVersions = (%v, %t), want [%s]", supported, ok, mcpwire.ModernProtocolVersion)
		}
		assertNoSecrets(t, "err.Error()", err.Error())
		assertNoSecrets(t, "JSONRPC.Message", peerErr.JSONRPC.Message)
		assertNoSecrets(t, "JSONRPC.Data", string(peerErr.JSONRPC.Data))
	})

	t.Run("JSON-RPC non-2xx HTTP error drops tainted data containing secrets", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      answeredID(r),
				"error": map[string]any{
					"code":    mcpwire.CodeUnsupportedProtocolVersion,
					"message": fmt.Sprintf("rejected bearer=%s", bearerToken),
					"data": map[string]any{
						"supported": []string{mcpwire.ModernProtocolVersion},
						"echo":      []string{bearerToken, approvalToken, provenanceToken},
					},
				},
			})
			_, _ = w.Write(payload)
		})))
		defer server.Close()

		client := NewClient(server.URL, bearerToken, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, approvalToken, provenanceToken)
		if err == nil || Retryable(err) {
			t.Fatalf("CallTool err = %v (retryable=%t), want non-retryable -32022", err, Retryable(err))
		}
		var peerErr *mcpwire.PeerHTTPError
		if !errors.As(err, &peerErr) || peerErr.JSONRPC == nil {
			t.Fatalf("error = %T %v, want *mcpwire.PeerHTTPError with JSONRPC", err, err)
		}
		assertNoSecrets(t, "err.Error()", err.Error())
		assertNoSecrets(t, "JSONRPC.Message", peerErr.JSONRPC.Message)
		assertNoSecrets(t, "JSONRPC.Data", string(peerErr.JSONRPC.Data))
	})

	t.Run("2xx JSON-RPC error redacts message and data", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      answeredID(r),
				"error": map[string]any{
					"code":    -32000,
					"message": fmt.Sprintf("failed for %s %s %s", bearerToken, approvalToken, provenanceToken),
					"data": map[string]any{
						"bearer": bearerToken,
						"app":    approvalToken,
						"prov":   provenanceToken,
					},
				},
			})
			_, _ = w.Write(payload)
		})))
		defer server.Close()

		client := NewClient(server.URL, bearerToken, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, approvalToken, provenanceToken)
		if err == nil {
			t.Fatal("CallTool succeeded, want JSON-RPC error")
		}
		var rpcErr JSONRPCError
		if !errors.As(err, &rpcErr) {
			t.Fatalf("err = %T %v, want JSONRPCError", err, err)
		}
		assertNoSecrets(t, "err.Error()", err.Error())
		assertNoSecrets(t, "rpcErr.Message", rpcErr.Message)
		assertNoSecrets(t, "rpcErr.Data", string(rpcErr.Data))
	})
}

func TestJSONRPCRetryClassificationExcludesModernReservedRange(t *testing.T) {
	tests := []struct {
		code      int64
		status    int
		retryable bool
	}{
		{code: -32020, status: http.StatusOK, retryable: false},
		{code: -32021, status: http.StatusOK, retryable: false},
		{code: -32022, status: http.StatusOK, retryable: false},
		{code: -32099, status: http.StatusOK, retryable: false},
		// Even wrapped in HTTP 500, reserved modern codes must stay non-retryable.
		{code: -32020, status: http.StatusInternalServerError, retryable: false},
		{code: -32022, status: http.StatusBadRequest, retryable: false},
		// Legacy transient codes remain retryable.
		{code: -32000, status: http.StatusOK, retryable: true},
		{code: -32019, status: http.StatusOK, retryable: true},
		{code: -32603, status: http.StatusOK, retryable: true},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("http_%d_code_%d", tc.status, tc.code), func(t *testing.T) {
			server := newListToolsServer(t, func(req listToolsRequest) (int, string, error) {
				return tc.status, fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":%d,"message":"peer error"}}`, req.ID, tc.code), nil
			})
			client := NewClient(server.URL, "", server.Client())
			_, err := client.ListTools(context.Background())
			server.assertNoHandlerErrors(t)
			if err == nil {
				t.Fatal("ListTools returned nil error")
			}
			if got := Retryable(err); got != tc.retryable {
				t.Fatalf("Retryable(%v) = %t, want %t", err, got, tc.retryable)
			}
			var rpcErr JSONRPCError
			if !errors.As(err, &rpcErr) || rpcErr.Code != tc.code {
				t.Fatalf("errors.As(JSONRPCError) = (%+v), want code %d", rpcErr, tc.code)
			}
		})
	}
}

func TestListToolsRejectsLegacyTaskRequiredTool(t *testing.T) {
	t.Run("required rejected permanently without leaking bearer", func(t *testing.T) {
		const secret = `secret-"bearer\tok`
		server := newListToolsServer(t, func(req listToolsRequest) (int, string, error) {
			body, err := listToolsResponse(req.ID, []map[string]any{{
				"name":      secret,
				"execution": map[string]any{"taskSupport": "required"},
			}}, nil)
			return http.StatusOK, body, err
		})
		client := NewClient(server.URL, secret, server.Client())
		_, err := client.ListTools(context.Background())
		server.assertNoHandlerErrors(t)
		if !errors.Is(err, mcpwire.ErrLegacyTaskRequiredTool) {
			t.Fatalf("err = %v, want ErrLegacyTaskRequiredTool", err)
		}
		if Retryable(err) {
			t.Fatal("task-required legacy tool error must not be retryable")
		}
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaked peer tool name / bearer: %v", err)
		}
	})

	t.Run("optional and forbidden accepted", func(t *testing.T) {
		server := newListToolsServer(t, func(req listToolsRequest) (int, string, error) {
			body, err := listToolsResponse(req.ID, []map[string]any{
				{"name": "opt", "execution": map[string]any{"taskSupport": "optional"}},
				{"name": "forb", "execution": map[string]any{"taskSupport": "forbidden"}},
			}, nil)
			return http.StatusOK, body, err
		})
		client := NewClient(server.URL, "", server.Client())
		tools, err := client.ListTools(context.Background())
		server.assertNoHandlerErrors(t)
		if err != nil || len(tools) != 2 {
			t.Fatalf("ListTools = (%#v, %v), want 2 tools", tools, err)
		}
	})
}

func TestPrematureSSEClosureIsNonRetryableAndNeverReplaysToolCall(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "id: evt-42\nretry: 1500\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\",\"params\":{}}\n\n")
	})))
	defer server.Close()

	client := NewClient(server.URL, "", server.Client())
	_, err := client.CallTool(context.Background(), "files.create", map[string]any{"path": "a.txt"})
	if err == nil {
		t.Fatal("CallTool succeeded on premature SSE EOF")
	}
	if !errors.Is(err, mcpwire.ErrPrematureStreamClosure) {
		t.Fatalf("err = %v, want ErrPrematureStreamClosure", err)
	}
	var premature *mcpwire.PrematureStreamClosureError
	if !errors.As(err, &premature) || !premature.SawEventID || !premature.SawRetryHint || premature.EventsSkipped != 1 {
		t.Fatalf("premature = %+v, want SawEventID=true SawRetryHint=true EventsSkipped=1", premature)
	}
	if Retryable(err) {
		t.Fatal("premature SSE closure must never be retryable")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("tools/call dispatched %d times, want exactly 1 (never replayed)", got)
	}
}

func TestDualDiscoverDoesNotFallBackOnModernOrAuthOrServerErrors(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		retryable bool
		wantIs    error
	}{
		{
			name:      "HTTP 401 unauthorized",
			status:    http.StatusUnauthorized,
			body:      "invalid token",
			retryable: false,
		},
		{
			name:      "HTTP 503 server error",
			status:    http.StatusServiceUnavailable,
			body:      "temporarily unavailable",
			retryable: true,
		},
		{
			name:      "-32020 header mismatch",
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":%s,"error":{"code":-32020,"message":"header mismatch"}}`,
			retryable: false,
		},
		{
			name:      "-32021 missing required client capabilities",
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":%s,"error":{"code":-32021,"message":"missing capability"}}`,
			retryable: false,
		},
		{
			name:      "-32022 future-only version",
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":%s,"error":{"code":-32022,"message":"unsupported","data":{"supported":["2027-01-01"]}}}`,
			retryable: false,
		},
		{
			name:      "-32022 without data.supported",
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":%s,"error":{"code":-32022,"message":"unsupported"}}`,
			retryable: false,
		},
		{
			name:      "-32022 with empty data object",
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":%s,"error":{"code":-32022,"message":"unsupported","data":{}}}`,
			retryable: false,
		},
		{
			name:      "discover declares no tools capability",
			status:    http.StatusOK,
			body:      `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"resources":{}}}}`,
			retryable: false,
			wantIs:    mcpwire.ErrToolsNotAdvertised,
		},
		{
			name:      "discover returns non-complete resultType",
			status:    http.StatusOK,
			body:      `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"input_required","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`,
			retryable: false,
			wantIs:    mcpwire.ErrUnsupportedResultType,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var methods []string
			var mu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var env struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&env)
				mu.Lock()
				methods = append(methods, env.Method)
				mu.Unlock()
				body := tc.body
				if strings.Contains(body, "%s") {
					body = fmt.Sprintf(body, env.ID)
					w.Header().Set("Content-Type", "application/json")
				} else {
					w.Header().Set("Content-Type", "text/plain")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()

			client := NewClientWithOptions(server.URL, "", server.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
			_, err := client.ListTools(context.Background())
			if err == nil {
				t.Fatal("ListTools succeeded, want refusal")
			}
			if Retryable(err) != tc.retryable {
				t.Fatalf("Retryable(%v) = %t, want %t", err, Retryable(err), tc.retryable)
			}
			if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
				t.Fatalf("err = %v, want errors.Is(%v)", err, tc.wantIs)
			}
			mu.Lock()
			gotMethods := append([]string(nil), methods...)
			mu.Unlock()
			if !reflect.DeepEqual(gotMethods, []string{mcpwire.MethodServerDiscover}) {
				t.Fatalf("methods = %v, must NOT fall back to initialize", gotMethods)
			}
		})
	}
}

func TestModernCancellationDoesNotSendLegacyCancelledNotification(t *testing.T) {
	started := make(chan struct{})
	var sawCancelled atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var env struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&env)
		switch env.Method {
		case mcpwire.MethodServerDiscover:
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w,
				`{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":[%q],"capabilities":{"tools":{}}}}`,
				env.ID, mcpwire.ModernProtocolVersion)
		case mcpwire.MethodToolsCall:
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			close(started)
			<-r.Context().Done()
		case mcpwire.NotificationCancelled:
			sawCancelled.Store(true)
			w.WriteHeader(http.StatusAccepted)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := NewClientWithOptions(server.URL, "", server.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := client.CallTool(ctx, "slow.tool", nil)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(testChannelTimeout):
		t.Fatal("timed out waiting for modern tools/call")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("CallTool err = %v, want context.Canceled", err)
	}
	time.Sleep(50 * time.Millisecond)
	if sawCancelled.Load() {
		t.Fatal("modern client sent legacy notifications/cancelled; stream close is modern cancellation")
	}
}

func TestCallToolFailsClosedOnUnexpectedResultTypes(t *testing.T) {
	tests := []struct {
		name       string
		resultType string
		wantErr    error
	}{
		{name: "input_required", resultType: mcpwire.ResultTypeInputRequired, wantErr: mcpwire.ErrUnexpectedInputRequired},
		{name: "task", resultType: mcpwire.ResultTypeTask, wantErr: mcpwire.ErrUnexpectedTaskResult},
		{name: "unknown", resultType: "streaming_partial", wantErr: mcpwire.ErrUnsupportedResultType},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var env struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&env)
				w.Header().Set("Content-Type", "application/json")
				switch env.Method {
				case mcpwire.MethodServerDiscover:
					_, _ = fmt.Fprintf(w,
						`{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":[%q],"capabilities":{"tools":{}}}}`,
						env.ID, mcpwire.ModernProtocolVersion)
				case mcpwire.MethodToolsCall:
					_, _ = fmt.Fprintf(w,
						`{"jsonrpc":"2.0","id":%s,"result":{"resultType":%q,"taskId":"t-1","status":"working","content":[]}}`,
						env.ID, tc.resultType)
				}
			}))
			defer server.Close()

			client := NewClientWithOptions(server.URL, "", server.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
			_, err := client.CallTool(context.Background(), "modern.tool", nil)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("CallTool err = %v, want %v", err, tc.wantErr)
			}
			if Retryable(err) {
				t.Fatalf("CallTool err = %v must be non-retryable", err)
			}
		})
	}
}

func TestUnwrapCallToolResultPreservesArbitraryJSONStructuredContent(t *testing.T) {
	unitCases := []struct {
		name  string
		value any
	}{
		{name: "array", value: []any{"a", json.Number("2")}},
		{name: "empty array", value: []any{}},
		{name: "string", value: "hello"},
		{name: "bool true", value: true},
		{name: "bool false", value: false},
		{name: "json number", value: json.Number("42")},
		{name: "float64", value: float64(3.5)},
	}
	for _, tc := range unitCases {
		t.Run(tc.name, func(t *testing.T) {
			unwrapped := unwrapCallToolResult(map[string]any{
				"resultType":        "complete",
				"content":           []any{map[string]any{"type": "text", "text": "fallback"}},
				"structuredContent": tc.value,
			})
			if len(unwrapped) != 1 || !reflect.DeepEqual(unwrapped["structuredContent"], tc.value) {
				t.Fatalf("unwrapCallToolResult = %#v, want {\"structuredContent\": %#v}", unwrapped, tc.value)
			}
		})
	}

	// End-to-end through CallTool with array structuredContent on modern peer.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var env struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&env)
		w.Header().Set("Content-Type", "application/json")
		switch env.Method {
		case mcpwire.MethodServerDiscover:
			_, _ = fmt.Fprintf(w,
				`{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":[%q],"capabilities":{"tools":{}}}}`,
				env.ID, mcpwire.ModernProtocolVersion)
		case mcpwire.MethodToolsCall:
			_, _ = fmt.Fprintf(w,
				`{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","content":[{"type":"text","text":"[1,2]"}],"structuredContent":[1,2]}}`,
				env.ID)
		}
	}))
	defer server.Close()

	client := NewClientWithOptions(server.URL, "", server.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
	got, err := client.CallTool(context.Background(), "list.ids", nil)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	want := map[string]any{"structuredContent": []any{json.Number("1"), json.Number("2")}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CallTool result = %#v, want %#v", got, want)
	}
}

func TestModernParamHeaderMirroringAgainstSDKPeerNeverOverwritesReservedHeaders(t *testing.T) {
	server := sdk.NewServer(
		&sdk.Implementation{Name: "param-header-peer", Version: "1.0.0"},
		&sdk.ServerOptions{SupportedProtocolVersions: []string{mcpwire.ModernProtocolVersion}},
	)
	server.AddTool(&sdk.Tool{
		Name:        "tenant.query",
		Description: "Query a tenant with x-mcp-header parameter mirroring.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"tenant": map[string]any{"type": "string", "x-mcp-header": "Tenant-Id"},
				"note":   map[string]any{"type": "string", "x-mcp-header": "Note"},
				"empty":  map[string]any{"type": "string", "x-mcp-header": "Empty-Val"},
				"absent": map[string]any{"type": "string", "x-mcp-header": "Absent-Val"},
				"limit":  map[string]any{"type": "integer", "x-mcp-header": "Limit"},
				"dryRun": map[string]any{"type": "boolean", "x-mcp-header": "Dry-Run"},
				// Attempting to mirror a parameter named "Authorization" or "Mcp-Method"
				// must only produce Mcp-Param-Authorization / Mcp-Param-Mcp-Method,
				// never overwriting Authorization or Mcp-Method!
				"authLabel": map[string]any{"type": "string", "x-mcp-header": "Authorization"},
				"methodTag": map[string]any{"type": "string", "x-mcp-header": "Mcp-Method"},
				"nested": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"region": map[string]any{"type": "string", "x-mcp-header": "Region"},
					},
				},
			},
		},
	}, func(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		return &sdk.CallToolResult{
			Content: []sdk.Content{&sdk.TextContent{Text: "ok"}},
			StructuredContent: map[string]any{
				"status": "validated",
			},
		}, nil
	})

	handler, observed := wrapObserveHTTP(sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{Stateless: true},
	))
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)

	const bearer = "real-bearer-secret"
	client := NewClientWithOptions(httpServer.URL, bearer, httpServer.Client(), ClientOptions{Era: mcpwire.ClientEraDual})

	if _, err := client.ListTools(context.Background()); err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	result, err := client.CallTool(context.Background(), "tenant.query", map[string]any{
		"tenant":    "acme-corp",
		"note":      " café ",
		"empty":     "",
		"limit":     25,
		"dryRun":    true,
		"authLabel": "not-a-bearer",
		"methodTag": "not-tools-call",
		"nested":    map[string]any{"region": "us-west"},
	})
	if err != nil {
		t.Fatalf("CallTool against SDK v1.9.0 with x-mcp-header validation failed: %v", err)
	}
	if result["status"] != "validated" {
		t.Fatalf("CallTool result = %#v, want status=validated", result)
	}

	reqs := observed()
	callReq := reqs[len(reqs)-1]
	if callReq.Method != mcpwire.MethodToolsCall {
		t.Fatalf("last method = %q, want tools/call", callReq.Method)
	}
	// Reserved headers remain intact.
	if got := callReq.Headers.Get("Authorization"); got != "Bearer "+bearer {
		t.Errorf("Authorization = %q, want Bearer %s (must never be overwritten)", got, bearer)
	}
	if got := callReq.Headers.Get(mcpwire.MethodHeader); got != mcpwire.MethodToolsCall {
		t.Errorf("%s = %q, want %q (must never be overwritten)", mcpwire.MethodHeader, got, mcpwire.MethodToolsCall)
	}
	// Param headers are mirrored under Mcp-Param-*.
	if got := callReq.Headers.Get("Mcp-Param-Tenant-Id"); got != "acme-corp" {
		t.Errorf("Mcp-Param-Tenant-Id = %q, want acme-corp", got)
	}
	if got := callReq.Headers.Get("Mcp-Param-Limit"); got != "25" {
		t.Errorf("Mcp-Param-Limit = %q, want 25", got)
	}
	if got := callReq.Headers.Get("Mcp-Param-Dry-Run"); got != "true" {
		t.Errorf("Mcp-Param-Dry-Run = %q, want true", got)
	}
	if got := callReq.Headers.Get("Mcp-Param-Region"); got != "us-west" {
		t.Errorf("Mcp-Param-Region = %q, want us-west", got)
	}
	if got := callReq.Headers.Get("Mcp-Param-Authorization"); got != "not-a-bearer" {
		t.Errorf("Mcp-Param-Authorization = %q, want not-a-bearer", got)
	}
	if got := callReq.Headers.Get("Mcp-Param-Mcp-Method"); got != "not-tools-call" {
		t.Errorf("Mcp-Param-Mcp-Method = %q, want not-tools-call", got)
	}
	if values, present := callReq.Headers["Mcp-Param-Empty-Val"]; !present || len(values) != 1 || values[0] != "" {
		t.Errorf("Mcp-Param-Empty-Val = (%v, %t), want present empty header", values, present)
	}
	if _, present := callReq.Headers["Mcp-Param-Absent-Val"]; present {
		t.Errorf("Mcp-Param-Absent-Val unexpectedly sent for absent parameter")
	}
	decodedNote, ok := mcpwire.DecodeHeaderValue(callReq.Headers.Get("Mcp-Param-Note"))
	if !ok || decodedNote != " café " {
		t.Errorf("Mcp-Param-Note = %q (decoded %q, ok=%t), want %q", callReq.Headers.Get("Mcp-Param-Note"), decodedNote, ok, " café ")
	}
}

func TestDualFallsBackOnPlainHTTP400AndMethodNotFoundDiscoverErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		ct     string
		body   string
	}{
		{
			name:   "plain HTTP 400 unknown protocol header",
			status: http.StatusBadRequest,
			ct:     "text/plain",
			body:   "unsupported Mcp-Protocol-Version header",
		},
		{
			name:   "JSON-RPC -32601 method not found",
			status: http.StatusOK,
			ct:     "application/json",
			body:   `{"jsonrpc":"2.0","id":%s,"error":{"code":-32601,"message":"method not found"}}`,
		},
		{
			name:   "HTTP 400 JSON-RPC -32000 Server not initialized",
			status: http.StatusBadRequest,
			ct:     "application/json",
			body:   `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"Server not initialized"}}`,
		},
		{
			name:   "HTTP 400 JSON-RPC -32001 legacy pre-initialize rejection",
			status: http.StatusBadRequest,
			ct:     "application/json",
			body:   `{"jsonrpc":"2.0","id":%s,"error":{"code":-32001,"message":"not initialized"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newLifecycleServer(t, func(index int, request recordedRequest) (int, string, string) {
				if request.Method == mcpwire.MethodServerDiscover {
					body := tc.body
					if strings.Contains(body, "%s") {
						body = fmt.Sprintf(body, request.ID)
					}
					return tc.status, tc.ct, body
				}
				return answerLifecycle(func(_ int, req recordedRequest) (int, string, string) {
					return http.StatusOK, "application/json", fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"legacy.tool"}]}}`, req.ID)
				})(index, request)
			})

			client := NewClientWithOptions(server.URL, "", server.Client(), ClientOptions{Era: mcpwire.ClientEraDual})
			tools, err := client.ListTools(context.Background())
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}
			if len(tools) != 1 || tools[0]["name"] != "legacy.tool" {
				t.Fatalf("tools = %#v", tools)
			}
			want := []string{
				mcpwire.MethodServerDiscover,
				mcpwire.MethodInitialize,
				mcpwire.NotificationInitialized,
				mcpwire.MethodToolsList,
			}
			if got := methodsOf(server.recorded()); !reflect.DeepEqual(got, want) {
				t.Fatalf("methods = %v, want %v", got, want)
			}
		})
	}
}

func TestNewClientWithOptionsEnforcesNilAndNoRedirectGuards(t *testing.T) {
	t.Run("nil http client panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("NewClientWithOptions accepted nil http.Client")
			}
		}()
		NewClientWithOptions("http://127.0.0.1:1", "", nil, ClientOptions{Era: mcpwire.ClientEraDual})
	})

	t.Run("applies no-redirect without mutating caller client", func(t *testing.T) {
		caller := &http.Client{Timeout: 5 * time.Second}
		client := NewClientWithOptions("http://127.0.0.1:1", "", caller, ClientOptions{Era: mcpwire.ClientEraDual})
		if client.httpClient == caller || caller.CheckRedirect != nil {
			t.Fatal("NewClientWithOptions did not clone caller's http.Client")
		}
		if err := refusedRedirect(client.httpClient); err == nil {
			t.Fatal("NewClientWithOptions permitted redirects")
		}
	})
}

func TestPeerHTTPErrorRedactsLongAndBoundaryStraddlingSecretsBeforeTruncation(t *testing.T) {
	// Secrets longer than MaxErrorSnippetBytes (256) / MaxErrorMessageBytes (512)
	// or straddling those exact truncation boundaries must be redacted BEFORE
	// truncation so no secret prefix can survive in err.Error().
	longBearer := "LONGBEARER_PREFIX_" + strings.Repeat("B", mcpwire.MaxErrorMessageBytes+80) + "_SUFFIX"
	longApproval := "LONGAPPROVAL_PREFIX_" + strings.Repeat("A", mcpwire.MaxErrorSnippetBytes+80) + "_SUFFIX"
	straddlePlaintext := "STRADDLE_PLAIN_PREFIX_" + strings.Repeat("P", 48) + "_END"
	straddleJSONRPC := "STRADDLE_RPC_PREFIX_" + strings.Repeat("R", 48) + "_END"

	assertNoPrefixLeak := func(t *testing.T, got string, secret string) {
		t.Helper()
		for _, fragment := range []string{
			secret,
			secret[:16],
			secret[len(secret)/2 : len(secret)/2+16],
			secret[len(secret)-16:],
		} {
			if strings.Contains(got, fragment) {
				t.Fatalf("error leaked secret fragment %q: %s", fragment, got)
			}
		}
	}

	t.Run("plain-text body with secret longer than 256B snippet cap", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, "rejected: %s", longApproval)
		})))
		defer server.Close()

		client := NewClient(server.URL, "short-bearer", server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, longApproval)
		if err == nil {
			t.Fatal("CallTool succeeded, want HTTP 401")
		}
		if !strings.Contains(err.Error(), redactedSecretMarker) {
			t.Fatalf("err = %q, want redaction marker", err.Error())
		}
		assertNoPrefixLeak(t, err.Error(), longApproval)
	})

	t.Run("plain-text body with secret straddling 256B boundary", func(t *testing.T) {
		prefix := strings.Repeat("x", mcpwire.MaxErrorSnippetBytes-16)
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "%s %s trailing", prefix, straddlePlaintext)
		})))
		defer server.Close()

		client := NewClient(server.URL, straddlePlaintext, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil)
		if err == nil {
			t.Fatal("CallTool succeeded, want HTTP 400")
		}
		if !strings.Contains(err.Error(), redactedSecretMarker) {
			t.Fatalf("err = %q, want redaction marker", err.Error())
		}
		assertNoPrefixLeak(t, err.Error(), straddlePlaintext)
	})

	t.Run("JSON-RPC error message with secret longer than 512B message cap", func(t *testing.T) {
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      answeredID(r),
				"error": map[string]any{
					"code":    -32020,
					"message": "bad bearer: " + longBearer,
				},
			})
			_, _ = w.Write(payload)
		})))
		defer server.Close()

		client := NewClient(server.URL, longBearer, server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil)
		if err == nil {
			t.Fatal("CallTool succeeded, want HTTP 400 JSON-RPC error")
		}
		if !strings.Contains(err.Error(), redactedSecretMarker) {
			t.Fatalf("err = %q, want redaction marker", err.Error())
		}
		assertNoPrefixLeak(t, err.Error(), longBearer)
	})

	t.Run("JSON-RPC error message with secret straddling 512B boundary", func(t *testing.T) {
		prefix := strings.Repeat("m", mcpwire.MaxErrorMessageBytes-16)
		server := httptest.NewServer(answerHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			payload, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      answeredID(r),
				"error": map[string]any{
					"code":    -32020,
					"message": prefix + " " + straddleJSONRPC + " trailing",
				},
			})
			_, _ = w.Write(payload)
		})))
		defer server.Close()

		client := NewClient(server.URL, "short-bearer", server.Client())
		_, err := client.CallTool(context.Background(), "files.write", nil, "", straddleJSONRPC)
		if err == nil {
			t.Fatal("CallTool succeeded, want HTTP 400 JSON-RPC error")
		}
		if !strings.Contains(err.Error(), redactedSecretMarker) {
			t.Fatalf("err = %q, want redaction marker", err.Error())
		}
		assertNoPrefixLeak(t, err.Error(), straddleJSONRPC)
	})
}
