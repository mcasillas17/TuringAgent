package mcpregistry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func newModernOnlyStockPeer(t *testing.T) *httptest.Server {
	t.Helper()
	server := sdk.NewServer(&sdk.Implementation{Name: "modern-stock-vendor", Version: "2.0.0"}, &sdk.ServerOptions{
		SupportedProtocolVersions: []string{mcpwire.ModernProtocolVersion},
	})
	sdk.AddTool(server, &sdk.Tool{
		Name:        "modern.lookup",
		Description: "Look up a modern vendor record.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in stockLookupInput) (*sdk.CallToolResult, any, error) {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "modern:" + in.Query}}}, nil, nil
	})
	handler := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{
		Stateless: true,
	})
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	return httpServer
}

func newDualEraStockPeer(t *testing.T) *httptest.Server {
	t.Helper()
	server := sdk.NewServer(&sdk.Implementation{Name: "dual-stock-vendor", Version: "2.0.0"}, nil)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "dual.lookup",
		Description: "Look up a dual-era vendor record.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in stockLookupInput) (*sdk.CallToolResult, any, error) {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "dual:" + in.Query}}}, nil, nil
	})
	handler := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{
		Stateless: true,
	})
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	return httpServer
}

func TestRegistryClientDualEraMatrixAgainstStockSDKPeers(t *testing.T) {
	t.Run("legacy client surfaces typed -32022 error against modern-only peer", func(t *testing.T) {
		peer := newModernOnlyStockPeer(t)
		client := newMCPClientWithOptions(peer.URL, "", peer.Client(), mcpClientOptions{era: mcpwire.ClientEraLegacy})
		_, err := client.listTools(context.Background())
		if err == nil {
			t.Fatal("expected legacy client to fail against modern-only peer")
		}
		var rpcErr mcpwire.JSONRPCError
		if !errors.As(err, &rpcErr) || rpcErr.Code != mcpwire.CodeUnsupportedProtocolVersion {
			t.Fatalf("err = %T (%v), want typed JSONRPCError -32022", err, err)
		}
	})

	t.Run("dual client negotiates 2026-07-28 against modern-only peer", func(t *testing.T) {
		peer := newModernOnlyStockPeer(t)
		client := newMCPClientWithOptions(peer.URL, "", peer.Client(), mcpClientOptions{era: mcpwire.ClientEraDual})
		tools, err := client.listTools(context.Background())
		if err != nil {
			t.Fatalf("listTools against modern-only peer: %v", err)
		}
		if client.connection.Era() != mcpwire.EraModern {
			t.Fatalf("era = %q, want modern", client.connection.Era())
		}
		if len(tools) != 1 || tools[0]["name"] != "modern.lookup" {
			t.Fatalf("tools = %#v", tools)
		}
		res, err := client.callTool(context.Background(), "modern.lookup", map[string]any{"query": "ok"})
		if err != nil {
			t.Fatalf("callTool against modern-only peer: %v", err)
		}
		content, _ := res["content"].([]any)
		if len(content) != 1 || content[0].(map[string]any)["text"] != "modern:ok" {
			t.Fatalf("result = %#v", res)
		}
	})

	t.Run("dual client negotiates 2026-07-28 against dual-era peer", func(t *testing.T) {
		peer := newDualEraStockPeer(t)
		client := newMCPClientWithOptions(peer.URL, "", peer.Client(), mcpClientOptions{era: mcpwire.ClientEraDual})
		tools, err := client.listTools(context.Background())
		if err != nil {
			t.Fatalf("listTools against dual-era peer: %v", err)
		}
		if client.connection.Era() != mcpwire.EraModern {
			t.Fatalf("era = %q, want modern", client.connection.Era())
		}
		if len(tools) != 1 || tools[0]["name"] != "dual.lookup" {
			t.Fatalf("tools = %#v", tools)
		}
	})

	t.Run("dual client falls back cleanly to 2025-11-25 against legacy stateful peer", func(t *testing.T) {
		peer := newStockRegistryPeer(t)
		client := newMCPClientWithOptions(peer.URL, "", peer.Client(), mcpClientOptions{era: mcpwire.ClientEraDual})
		defer client.releaseSession()

		tools, err := client.listTools(context.Background())
		if err != nil {
			t.Fatalf("listTools against legacy stateful peer: %v", err)
		}
		if client.connection.Era() != mcpwire.EraLegacy {
			t.Fatalf("era = %q, want legacy fallback", client.connection.Era())
		}
		if len(tools) != 1 || tools[0]["name"] != "vendor.lookup" {
			t.Fatalf("tools = %#v", tools)
		}
		if _, err := client.callTool(context.Background(), "vendor.lookup", map[string]any{"query": "legacy"}); err != nil {
			t.Fatalf("callTool after legacy fallback: %v", err)
		}
	})
}

func TestRegistryClientRecognizedModernErrorsDoNotFallbackToLegacy(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int64
		data string
	}{
		{"header mismatch -32020", mcpwire.CodeHeaderMismatch, ""},
		{"missing capabilities -32021", mcpwire.CodeMissingRequiredClientCapabilities, ""},
		{"future-only -32022", mcpwire.CodeUnsupportedProtocolVersion, `,"data":{"supported":["2027-01-01"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var methods []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				methods = append(methods, req.Method)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":%d,"message":"modern refusal"%s}}`, req.ID, tc.code, tc.data)
			}))
			t.Cleanup(srv.Close)

			client := newMCPClientWithOptions(srv.URL, "", srv.Client(), mcpClientOptions{era: mcpwire.ClientEraDual})
			_, err := client.listTools(context.Background())
			if err == nil {
				t.Fatal("expected refusal")
			}
			if len(methods) != 1 || methods[0] != mcpwire.MethodServerDiscover {
				t.Fatalf("methods = %v, must not fall back to legacy initialize on %s", methods, tc.name)
			}
			var rpcErr mcpwire.JSONRPCError
			if !errors.As(err, &rpcErr) || rpcErr.Code != tc.code {
				t.Fatalf("err = %v, want code %d", err, tc.code)
			}
		})
	}
}

func TestRegistryDiscoveryRejectsLegacyTaskRequiredTool(t *testing.T) {
	srv := httptest.NewServer(answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"vendor.slow","inputSchema":{"type":"object"},"execution":{"taskSupport":"required"}}]}}`, req.ID)
	})))
	t.Cleanup(srv.Close)

	service, repo := newRegistryTestService(t)
	service.httpClient = srv.Client()
	reg, err := repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
		Name: "legacy-tasks", URL: srv.URL, Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		t.Fatal(err)
	}
	desc, err := service.SetMcpServerEnabled(context.Background(), &turingv1.SetMcpServerEnabledRequest{
		ServerId: reg.Server.ID, Enabled: true,
	})
	if err != nil {
		t.Fatalf("SetMcpServerEnabled: %v", err)
	}
	if desc.GetLiveness() != turingv1.McpServerLiveness_MCP_SERVER_LIVENESS_DOWN {
		t.Fatalf("liveness = %v, want DOWN when tool requires legacy experimental tasks", desc.GetLiveness())
	}
	if len(desc.GetTools()) != 0 {
		t.Fatalf("tools = %+v, task-required legacy tool must never be persisted or offered", desc.GetTools())
	}
	if !strings.Contains(desc.GetStatusMessage(), "legacy experimental tasks") {
		t.Fatalf("status = %q", desc.GetStatusMessage())
	}
}

func TestRegistryCallDistinguishesPrematureSSEClosureWithoutReplaying(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("id: evt-secret-99\nretry: 1500\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\",\"params\":{}}\n\n"))
	})))
	t.Cleanup(srv.Close)

	client := newMCPClient(srv.URL, "bearer-secret", srv.Client())
	_, err := client.callTool(context.Background(), "vendor.mutate", map[string]any{"x": 1})
	if !errors.Is(err, mcpwire.ErrPrematureStreamClosure) {
		t.Fatalf("err = %v, want ErrPrematureStreamClosure", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("tools/call count = %d, must NOT replay after premature stream closure", calls.Load())
	}
	if strings.Contains(err.Error(), "evt-secret-99") {
		t.Fatalf("error leaked peer event id: %q", err.Error())
	}
}

func TestRegistryModernClientFailsClosedOnInputRequiredAndUnexpectedTaskAndMirrorsParamHeaders(t *testing.T) {
	var gotMethod, gotName, gotParamHeader string
	mode := "input_required"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params map[string]any  `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req.Method == mcpwire.MethodServerDiscover {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			return
		}
		gotMethod = r.Header.Get(mcpwire.MethodHeader)
		gotName = r.Header.Get(mcpwire.NameHeader)
		gotParamHeader = r.Header.Get("Mcp-Param-Tenant")
		switch mode {
		case "input_required":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"input_required","requestState":"opaque-state-secret"}}`, req.ID)
		case "task":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"unexpected-task-secret","status":"working"}}`, req.ID)
		case "array_structured":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","content":[{"type":"text","text":"[1,\"tok-secret\"]"}],"structuredContent":[1,"tok-secret"]}}`, req.ID)
		}
	}))
	t.Cleanup(srv.Close)

	bindings := mcpwire.ExtractParamHeaderAnnotations(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"tenant": map[string]any{"type": "string", "x-mcp-header": "Tenant"},
		},
	})
	client := newMCPClientWithOptions(srv.URL, "tok-secret", srv.Client(), mcpClientOptions{
		era:               mcpwire.ClientEraDual,
		tasksEnabled:      false,
		toolParamBindings: map[string][]mcpwire.ParamHeaderBinding{"vendor.op": bindings},
	})

	_, err := client.callTool(context.Background(), "vendor.op", map[string]any{"tenant": "acme"})
	if !errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
		t.Fatalf("input_required err = %v, want ErrUnexpectedInputRequired", err)
	}
	if strings.Contains(err.Error(), "opaque-state-secret") {
		t.Fatalf("leaked requestState: %v", err)
	}
	if gotMethod != "tools/call" || gotName != "vendor.op" || gotParamHeader != "acme" {
		t.Fatalf("modern headers = (method=%q, name=%q, param=%q)", gotMethod, gotName, gotParamHeader)
	}

	mode = "task"
	_, err = client.callTool(context.Background(), "vendor.op", map[string]any{"tenant": "acme"})
	if !errors.Is(err, mcpwire.ErrUnexpectedTaskResult) {
		t.Fatalf("unexpected task err = %v, want ErrUnexpectedTaskResult", err)
	}
	if strings.Contains(err.Error(), "unexpected-task-secret") {
		t.Fatalf("leaked taskId: %v", err)
	}

	mode = "array_structured"
	res, err := client.callTool(context.Background(), "vendor.op", map[string]any{"tenant": "acme"})
	if err != nil {
		t.Fatalf("array structuredContent callTool: %v", err)
	}
	arr, ok := res["structuredContent"].([]any)
	if !ok || len(arr) != 2 || arr[1] != "[redacted]" {
		t.Fatalf("structuredContent = %#v, want redacted array", res["structuredContent"])
	}
}

func TestRegistryDiscoveryWithTasksEnabledStillRejectsTaskRequiredToolOnLegacyFallback(t *testing.T) {
	srv := httptest.NewServer(answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req.Method == mcpwire.MethodServerDiscover {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"Server not initialized"}}`, req.ID)
			return
		}
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"legacy.slow","inputSchema":{"type":"object"},"execution":{"taskSupport":"required"}}]}}`, req.ID)
	})))
	t.Cleanup(srv.Close)

	service, repo := newRegistryTestService(t)
	service.httpClient = srv.Client()
	service.SetClientEra(mcpwire.ClientEraDual)
	service.SetTasksEnabled(true)

	reg, err := repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
		Name: "legacy-fallback", URL: srv.URL, Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		t.Fatal(err)
	}
	desc, err := service.SetMcpServerEnabled(context.Background(), &turingv1.SetMcpServerEnabledRequest{
		ServerId: reg.Server.ID, Enabled: true,
	})
	if err != nil {
		t.Fatalf("SetMcpServerEnabled: %v", err)
	}
	if desc.GetLiveness() != turingv1.McpServerLiveness_MCP_SERVER_LIVENESS_DOWN {
		t.Fatalf("liveness = %v, want DOWN when legacy fallback peer offers task-required tool", desc.GetLiveness())
	}
	if len(desc.GetTools()) != 0 {
		t.Fatalf("tools = %+v, must never persist task-required legacy tool after legacy fallback", desc.GetTools())
	}
}

func TestRegistryClientDualModeFallsBackOnLegacyHTTP400Minus32000AndRedactsLongSecretsBeforeTruncation(t *testing.T) {
	longSecret := "bearer-" + strings.Repeat("Z", 320) + "-tail"
	straddle := "STRADDLE_SECRET_987654321"

	// 1. Legacy peer answering HTTP 400 + JSON-RPC -32000 ("Server not initialized") on server/discover.
	legacy400 := httptest.NewServer(answerMCPHandshake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req.Method == mcpwire.MethodServerDiscover {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"Server not initialized"}}`, req.ID)
			return
		}
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"ts.tool","inputSchema":{"type":"object"}}]}}`, req.ID)
	})))
	t.Cleanup(legacy400.Close)

	dual := newMCPClientWithOptions(legacy400.URL, "", legacy400.Client(), mcpClientOptions{era: mcpwire.ClientEraDual})
	tools, err := dual.listTools(context.Background())
	if err != nil || len(tools) != 1 || dual.connection.Era() != mcpwire.EraLegacy {
		t.Fatalf("HTTP 400 -32000 fallback = (tools=%v, era=%q, err=%v)", tools, dual.connection.Era(), err)
	}

	// 2. Non-2xx error echoing a >256B secret and a secret straddling the 256B cut.
	leaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(strings.Repeat("p", 245) + straddle + " " + longSecret))
	}))
	t.Cleanup(leaky.Close)

	c := newMCPClientWithOptions(leaky.URL, longSecret, leaky.Client(), mcpClientOptions{
		customHeaders: map[string]string{"X-API-Key": straddle},
	})
	_, err = c.listTools(context.Background())
	if err == nil {
		t.Fatal("expected 401 failure")
	}
	if strings.Contains(err.Error(), "STRADDLE") || strings.Contains(err.Error(), "ZZZZZZ") {
		t.Fatalf("HTTP error leaked secret prefix across truncation boundary: %q", err.Error())
	}
}
