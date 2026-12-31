package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/project-turing/mcp-system/internal/jsonrpc"
	systemtools "github.com/project-turing/mcp-system/internal/tools"
)

const expectedSystemRequestLimit = 1024 * 1024
const expectedSystemResponseLimit = 1024 * 1024
const expectedSystemAggregateResultLimit = 4 * 1024 * 1024
const expectedSystemToolCallsPerRun = 10

func TestHTTPServerConfiguresConnectionTimeouts(t *testing.T) {
	server := newHTTPServer(":7100", http.NotFoundHandler())

	if server.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v, want 5s", server.ReadHeaderTimeout)
	}
	if server.ReadTimeout != 30*time.Second {
		t.Fatalf("ReadTimeout = %v, want 30s", server.ReadTimeout)
	}
	if server.WriteTimeout != 2*time.Minute {
		t.Fatalf("WriteTimeout = %v, want 2m", server.WriteTimeout)
	}
	if server.IdleTimeout != 60*time.Second {
		t.Fatalf("IdleTimeout = %v, want 60s", server.IdleTimeout)
	}
}

func TestMcpHandlerRequiresBearerToken(t *testing.T) {
	handler := newHandler("system-token")

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized without bearer token, got %d", res.Code)
	}
}

func TestHealthEndpointIsAvailableWithoutBearerToken(t *testing.T) {
	handler := newHandler("system-token")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("health status = %d, want %d", res.Code, http.StatusNoContent)
	}
}

func TestHealthcheckProbeAcceptsReadyEndpoint(t *testing.T) {
	server := httptest.NewServer(newHandler("system-token"))
	defer server.Close()

	if err := checkHealth(context.Background(), server.URL+"/healthz"); err != nil {
		t.Fatalf("checkHealth failed: %v", err)
	}
}

func TestMcpHandlerListsSystemTools(t *testing.T) {
	handler := newHandler("system-token")

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer system-token")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected OK, got %d: %s", res.Code, res.Body.String())
	}
	if !bytes.Contains(res.Body.Bytes(), []byte(`"system.health"`)) {
		t.Fatalf("expected tools/list response to include system.health, got %s", res.Body.String())
	}
}

func TestMcpHandlerCallsSystemTool(t *testing.T) {
	handler := newHandler("system-token")

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.echo","arguments":{"text":"hello"}}}`))
	req.Header.Set("Authorization", "Bearer system-token")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected OK, got %d: %s", res.Code, res.Body.String())
	}
	if !bytes.Contains(res.Body.Bytes(), []byte(`"text":"hello"`)) {
		t.Fatalf("expected system.echo result, got %s", res.Body.String())
	}
}

func TestMcpHandlerRejectsOversizedRequestBody(t *testing.T) {
	handler := newHandler("system-token")
	for name, body := range map[string]string{
		"valid JSON":      `{"jsonrpc":"2.0","id":1,"method":"tools/list","padding":"` + strings.Repeat("x", expectedSystemRequestLimit) + `"}`,
		"early malformed": `x` + strings.Repeat(" ", expectedSystemRequestLimit),
	} {
		t.Run(name, func(t *testing.T) {
			status, response := callSystemMCP(t, handler, body)
			if status != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, want %d; response=%s", status, http.StatusRequestEntityTooLarge, response)
			}
			assertRPCErrorCode(t, response, -32600)
		})
	}
}

func TestMcpResponseWriterRejectsOversizedEncodedResponse(t *testing.T) {
	response := httptest.NewRecorder()

	writeJSONRPC(response, jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      float64(1),
		Result:  map[string]any{"text": strings.Repeat("\x01", expectedSystemResponseLimit)},
	})

	if response.Body.Len() > expectedSystemResponseLimit {
		t.Fatalf("response body = %d bytes, exceeds %d-byte cap", response.Body.Len(), expectedSystemResponseLimit)
	}
	assertRPCErrorCode(t, response.Body.Bytes(), -32603)
}

func TestMcpResponseWriterDropsOversizedIDFromFallback(t *testing.T) {
	response := httptest.NewRecorder()

	writeJSONRPC(response, jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      strings.Repeat("x", expectedSystemResponseLimit),
		Result:  map[string]any{"text": "ok"},
	})

	if response.Body.Len() > expectedSystemResponseLimit {
		t.Fatalf("response body = %d bytes, exceeds %d-byte cap", response.Body.Len(), expectedSystemResponseLimit)
	}
	var envelope struct {
		ID any `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.ID != nil {
		t.Fatalf("fallback response id = %#v, want null", envelope.ID)
	}
}

func TestEchoCharacterBoundaryFitsTransportAndAggregateBudgets(t *testing.T) {
	result, err := systemtools.Call("system.echo", map[string]any{
		"text": strings.Repeat("\x01", systemtools.MaxEchoCharacters),
	})
	if err != nil {
		t.Fatal(err)
	}
	encodedResult, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	encodedResponse, err := json.Marshal(jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      float64(1),
		// The shape the server actually sends: callToolResult carries the same
		// payload twice, once structured and once serialized-and-escaped, so
		// measuring the bare map would guard a response that is never emitted.
		Result: callToolResult(result),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(encodedResponse) > expectedSystemResponseLimit {
		t.Fatalf("worst-case echo response = %d bytes, exceeds %d-byte MCP cap", len(encodedResponse), expectedSystemResponseLimit)
	}
	// The guide publishes this exact figure in its budget table, and names this
	// test as the guard for it. Asserting the number is what makes that column
	// mean what a reader assumes: change the escaping, the fixture bound, or
	// callToolResult, and the doc row has to move with it.
	if len(encodedResponse) != 852104 {
		{
			t.Errorf(
				"worst-case envelope = %d bytes, but docs/mcp-security-and-integration.md publishes 852104; "+
					"update the guide's budget table if this change is intended",
				len(encodedResponse),
			)
		}
	}
	// Pin the duplication itself, so this guard cannot quietly go back to
	// measuring a shape the server never sends. For this worst case the
	// envelope is 852,104 bytes (81% of the cap) against a 393,227-byte bare
	// result — 2.17x, because the serialized copy is escaped a second time.
	if len(encodedResponse) < 2*len(encodedResult) {
		t.Errorf(
			"transport envelope = %d bytes for a %d-byte result: the measured shape no longer carries both "+
				"the structured and the serialized copy, so this budget guard understates what the server sends",
			len(encodedResponse), len(encodedResult),
		)
	}
	// The run-aggregate leg deliberately stays on the bare result: the runtime
	// client unwraps structuredContent, so what accumulates across a run's tool
	// calls is this map, not the transport envelope.
	if len(encodedResult)*expectedSystemToolCallsPerRun > expectedSystemAggregateResultLimit {
		t.Fatalf(
			"%d worst-case echo results total %d bytes, exceed %d-byte run aggregate",
			expectedSystemToolCallsPerRun,
			len(encodedResult)*expectedSystemToolCallsPerRun,
			expectedSystemAggregateResultLimit,
		)
	}

	modernEncoded, err := json.Marshal(jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      float64(1),
		Result:  attachModernResultMeta(callToolResult(result)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(modernEncoded) > expectedSystemResponseLimit {
		t.Fatalf("modern worst-case echo response = %d bytes, exceeds %d-byte MCP cap", len(modernEncoded), expectedSystemResponseLimit)
	}
}

func TestMcpResponseWriterKeepsTheRequestIDWhenOnlyTheResultIsOversized(t *testing.T) {
	// An over-cap result is answered with -32603 and the result discarded. That
	// is only a *bounded* failure if the caller can tell which call failed: a
	// conforming client matches responses by id, and Turing's own client reports
	// a confusing "MCP response id must be a request ID" for a null one. The id
	// is never the cause of the overrun — decodeID refuses anything over 256
	// bytes — so it must survive.
	response := httptest.NewRecorder()

	writeJSONRPC(response, jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      float64(7),
		Result:  map[string]any{"content": strings.Repeat("x", expectedSystemResponseLimit)},
	})

	if response.Body.Len() > expectedSystemResponseLimit {
		t.Fatalf("response body = %d bytes, exceeds %d-byte cap", response.Body.Len(), expectedSystemResponseLimit)
	}
	var envelope struct {
		ID    any            `json:"id"`
		Error map[string]any `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.ID != float64(7) {
		t.Fatalf("fallback response id = %#v, want the request id 7 so the caller can correlate the failure", envelope.ID)
	}
	if code, _ := envelope.Error["code"].(float64); code != -32603 {
		t.Fatalf("fallback error = %#v, want -32603", envelope.Error)
	}
}

func TestMcpHandlerStrictlyValidatesJSONRPCEnvelope(t *testing.T) {
	handler := newHandler("system-token")
	tests := []struct {
		name string
		body string
		code int
	}{
		{name: "malformed JSON", body: `{`, code: -32700},
		{name: "root array", body: `[]`, code: -32600},
		{name: "wrong version", body: `{"jsonrpc":"1.0","id":1,"method":"tools/list"}`, code: -32600},
		{name: "null id", body: `{"jsonrpc":"2.0","id":null,"method":"tools/list"}`, code: -32600},
		{name: "boolean id", body: `{"jsonrpc":"2.0","id":true,"method":"tools/list"}`, code: -32600},
		{name: "fractional id", body: `{"jsonrpc":"2.0","id":1.5,"method":"tools/list"}`, code: -32600},
		{name: "missing method", body: `{"jsonrpc":"2.0","id":1}`, code: -32600},
		{name: "empty method", body: `{"jsonrpc":"2.0","id":1,"method":""}`, code: -32600},
		{name: "array params", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":[]}`, code: -32602},
		{name: "null params", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":null}`, code: -32602},
		{name: "unknown envelope field", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list","extra":true}`, code: -32600},
		{name: "second object", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list"} {}`, code: -32600},
		{name: "trailing garbage", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list"} garbage`, code: -32700},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, response := callSystemMCP(t, handler, test.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; response=%s", status, response)
			}
			assertRPCErrorCode(t, response, test.code)
		})
	}
}

func TestMcpHandlerAcceptsNotificationWithoutResponse(t *testing.T) {
	handler := newHandler("system-token")

	status, response := callSystemMCP(t, handler, `{"jsonrpc":"2.0","method":"tools/list"}`)

	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202; response=%s", status, response)
	}
	if len(response) != 0 {
		t.Fatalf("notification response = %q, want empty body", response)
	}
}

func TestMcpHandlerRejectsNonObjectToolArguments(t *testing.T) {
	handler := newHandler("system-token")
	for _, arguments := range []string{`null`, `"text"`, `[]`, `1`, `true`} {
		t.Run(arguments, func(t *testing.T) {
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":` + arguments + `}}`
			status, response := callSystemMCP(t, handler, body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; response=%s", status, response)
			}
			assertRPCErrorCode(t, response, -32602)
		})
	}
}

func TestMcpHandlerRejectsMalformedToolCallParams(t *testing.T) {
	handler := newHandler("system-token")
	for name, params := range map[string]string{
		"missing name":        `{}`,
		"non-string name":     `{"name":1}`,
		"empty name":          `{"name":" "}`,
		"non-object metadata": `{"name":"system.health","_meta":[]}`,
		"unknown parameter":   `{"name":"system.health","unexpected":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":` + params + `}`
			status, response := callSystemMCP(t, handler, body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; response=%s", status, response)
			}
			assertRPCErrorCode(t, response, -32602)
		})
	}
}

func TestMcpHandlerMapsToolArgumentErrorsToInvalidParams(t *testing.T) {
	handler := newHandler("system-token")
	for name, body := range map[string]string{
		"unknown argument":    `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{"unexpected":true}}}`,
		"wrong argument type": `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.echo","arguments":{"text":1}}}`,
		"unknown tool":        `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.missing"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			status, response := callSystemMCP(t, handler, body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; response=%s", status, response)
			}
			assertRPCErrorCode(t, response, -32602)
		})
	}
}

func TestMcpHandlerRejectsMalformedToolsListParams(t *testing.T) {
	handler := newHandler("system-token")
	for name, params := range map[string]string{
		"non-string cursor":   `{"cursor":1}`,
		"non-object metadata": `{"_meta":[]}`,
		"unknown parameter":   `{"unexpected":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":` + params + `}`
			status, response := callSystemMCP(t, handler, body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; response=%s", status, response)
			}
			assertRPCErrorCode(t, response, -32602)
		})
	}
}

func TestMcpHandlerAllowsOmittedToolArguments(t *testing.T) {
	handler := newHandler("system-token")

	status, response := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":"request-1","method":"tools/call","params":{"name":"system.health"}}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; response=%s", status, response)
	}
	var envelope struct {
		ID     string         `json:"id"`
		Result map[string]any `json:"result"`
		Error  map[string]any `json:"error"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.ID != "request-1" || envelope.Result == nil || envelope.Error != nil {
		t.Fatalf("response = %s, want successful correlated result", response)
	}
}

func callSystemMCP(t *testing.T, handler http.Handler, body string) (int, []byte) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+"system-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response.Code, response.Body.Bytes()
}

func assertRPCErrorCode(t *testing.T, response []byte, want int) {
	t.Helper()
	var envelope struct {
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		t.Fatalf("decode response %q: %v", response, err)
	}
	if envelope.Error == nil || envelope.Error.Code != want {
		t.Fatalf("response = %s, want JSON-RPC error code %d", response, want)
	}
}
