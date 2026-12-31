package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	systemtools "github.com/project-turing/mcp-system/internal/tools"
)

func decodeResult(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var envelope struct {
		JSONRPC string         `json:"jsonrpc"`
		Result  map[string]any `json:"result"`
		Error   *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	if envelope.Error != nil {
		t.Fatalf("response = %s, want a result", body)
	}
	if envelope.JSONRPC != "2.0" {
		t.Fatalf("jsonrpc = %q", envelope.JSONRPC)
	}
	return envelope.Result
}

func TestInitializeNegotiatesTheSupportedRevisionAndAdvertisesOnlyTools(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callSystemMCP(t, handler, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q,"capabilities":{},"clientInfo":{"name":"stock","version":"1"}}}`,
		supportedProtocolVersion))
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	result := decodeResult(t, body)
	if result["protocolVersion"] != supportedProtocolVersion {
		t.Fatalf("protocolVersion = %v, want %q", result["protocolVersion"], supportedProtocolVersion)
	}
	capabilities, ok := result["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("capabilities = %#v", result["capabilities"])
	}
	if _, present := capabilities["tools"]; !present {
		t.Fatalf("capabilities = %#v, want a tools capability", capabilities)
	}
	for _, unimplemented := range []string{"resources", "prompts", "logging", "completions", "experimental", "tasks"} {
		if _, present := capabilities[unimplemented]; present {
			t.Errorf("capabilities advertise %q, which this server does not implement", unimplemented)
		}
	}
	tools, _ := capabilities["tools"].(map[string]any)
	if _, present := tools["listChanged"]; present {
		t.Error("tools.listChanged is advertised but no notification is ever sent")
	}
	info, ok := result["serverInfo"].(map[string]any)
	if !ok || info["name"] == "" || info["version"] == "" {
		t.Fatalf("serverInfo = %#v, want a named implementation", result["serverInfo"])
	}
}

func TestThisServerSpeaksThePinnedRevision(t *testing.T) {
	// Both operands are literals in this module, so this cannot see mcp-files or
	// mcpwire and must not claim to: it pins only that nobody edits this file's
	// constants by accident. The cross-module invariant — that mcpwire,
	// mcp-files and mcp-system name the same revisions — is enforced from the
	// root module by TestEveryModuleNamesTheSameMCPRevision in
	// tools/docs/versions_test.go, which is the only place that can read all
	// three files.
	if supportedProtocolVersion != "2025-11-25" {
		t.Fatalf("supportedProtocolVersion = %q, want the pinned legacy revision", supportedProtocolVersion)
	}
	if modernProtocolVersion != "2026-07-28" {
		t.Fatalf("modernProtocolVersion = %q, want the pinned modern revision", modernProtocolVersion)
	}
}

func TestInitializeAnswersAnUnsupportedRequestWithTheRevisionItSpeaks(t *testing.T) {
	handler := newHandler("system-token")
	_, body := callSystemMCP(t, handler,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01","capabilities":{}}}`)
	result := decodeResult(t, body)
	if result["protocolVersion"] != supportedProtocolVersion {
		t.Fatalf("protocolVersion = %v, want the revision this server speaks", result["protocolVersion"])
	}
}

func TestInitializeRefusesMalformedParams(t *testing.T) {
	handler := newHandler("system-token")
	for name, params := range map[string]string{
		"missing version":     `{"capabilities":{}}`,
		"non-string version":  `{"protocolVersion":20251125}`,
		"unknown params key":  `{"protocolVersion":"2025-11-25","surprise":1}`,
		"non-object caps":     `{"protocolVersion":"2025-11-25","capabilities":[]}`,
		"non-object clientIn": `{"protocolVersion":"2025-11-25","clientInfo":"stock"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, body := callSystemMCP(t, handler,
				`{"jsonrpc":"2.0","id":1,"method":"initialize","params":`+params+`}`)
			assertRPCErrorCode(t, body, -32602)
		})
	}
}

func TestInitializedNotificationIsAcceptedWithoutABody(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callSystemMCP(t, handler, `{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`)
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", status)
	}
	if len(body) != 0 {
		t.Fatalf("body = %s, want none", body)
	}
}

func TestPingAnswersAnEmptyResult(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":9,"method":"ping"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if result := decodeResult(t, body); len(result) != 0 {
		t.Fatalf("ping result = %#v, want an empty object", result)
	}
}

func TestPingRequiresTheBundledCredential(t *testing.T) {
	handler := newHandler("system-token")
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}
}

func TestCancellationIsAcceptedEvenThoughNothingCanBeStopped(t *testing.T) {
	// Every tool this server exposes computes its answer without blocking and
	// without a context, so there is nothing a cancellation could interrupt.
	// The specification lets a receiver ignore a cancellation it cannot act on;
	// what it must not do is fail, so the notification is accepted as one.
	handler := newHandler("system-token")
	status, body := callSystemMCP(t, handler,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1,"reason":"user cancelled"}}`)
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", status)
	}
	if len(body) != 0 {
		t.Fatalf("body = %s, want none", body)
	}
}

func TestAnUnsupportedProtocolVersionHeaderIsRefused(t *testing.T) {
	handler := newHandler("system-token")
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	request.Header.Set("Authorization", "Bearer system-token")
	request.Header.Set("Mcp-Protocol-Version", "2099-01-01")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
	if !strings.Contains(response.Body.String(), modernProtocolVersion) || !strings.Contains(response.Body.String(), supportedProtocolVersion) {
		t.Fatalf("body = %s, want both supported revisions (%s and %s) named", response.Body.String(), modernProtocolVersion, supportedProtocolVersion)
	}
}

func TestASupportedProtocolVersionHeaderIsAccepted(t *testing.T) {
	handler := newHandler("system-token")
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	request.Header.Set("Authorization", "Bearer system-token")
	request.Header.Set("Mcp-Protocol-Version", supportedProtocolVersion)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
}

func TestARequestCarryingAnOriginHeaderIsForbidden(t *testing.T) {
	handler := newHandler("system-token")
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	request.Header.Set("Authorization", "Bearer system-token")
	request.Header.Set("Origin", "https://evil.example")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.Code)
	}
}

func TestGetAndDeleteOnTheMCPEndpointAreRefused(t *testing.T) {
	handler := newHandler("system-token")
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		request := httptest.NewRequest(method, "/mcp", nil)
		request.Header.Set("Authorization", "Bearer system-token")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s status = %d, want 405", method, response.Code)
		}
	}
}

func TestNoSessionIsEverAssigned(t *testing.T) {
	handler := newHandler("system-token")
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q}}`, supportedProtocolVersion)))
	request.Header.Set("Authorization", "Bearer system-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if got := response.Header().Get("Mcp-Session-Id"); got != "" {
		t.Fatalf("Mcp-Session-Id = %q, want none", got)
	}
}

func TestUnknownMethodsStillFailAsProtocolErrors(t *testing.T) {
	handler := newHandler("system-token")
	for _, method := range []string{"resources/list", "prompts/list", "sampling/createMessage", "server/discover"} {
		_, body := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"`+method+`"}`)
		assertRPCErrorCode(t, body, -32601)
	}
}

func TestEverySystemToolCarriesAnAnnotation(t *testing.T) {
	for _, tool := range systemtools.List() {
		name, _ := tool["name"].(string)
		annotations, ok := tool["annotations"].(map[string]any)
		if !ok {
			t.Errorf("%s has no annotations", name)
			continue
		}
		if _, present := annotations["readOnlyHint"]; !present {
			t.Errorf("%s annotations = %#v, want a readOnlyHint", name, annotations)
		}
	}
}

func TestAToolsListCursorIsRefusedRatherThanSilentlyIgnored(t *testing.T) {
	handler := newHandler("system-token")
	_, body := callSystemMCP(t, handler,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"cursor":"anything"}}`)
	assertRPCErrorCode(t, body, -32602)

	// An empty cursor is the absent case a client may still spell out.
	status, _ := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{"cursor":""}}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d for an empty cursor, want 200", status)
	}
}

func TestOperationPhaseMethodsAreServedWithoutAPriorInitialize(t *testing.T) {
	// This server keeps no session and so cannot enforce handshake ordering.
	// That is deliberate and safe only because initialization confers no
	// authority — the bearer is the gate. This pins the documented behaviour in
	// both directions: it answers without a handshake, and it still refuses an
	// unauthenticated caller.
	handler := newHandler("system-token")
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"system.time","arguments":{}}}`,
	} {
		status, response := callSystemMCP(t, handler, body)
		if status != http.StatusOK {
			t.Fatalf("status = %d for %s without a handshake, want 200", status, body)
		}
		if bytes.Contains(response, []byte(`"error"`)) {
			t.Fatalf("response = %s, want a result", response)
		}
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d for an unauthenticated pre-initialize call, want 401", response.Code)
	}
}

func TestOnlyLifecycleNotificationsAreAccepted(t *testing.T) {
	// A tools/call with no id parses as a notification. Serving it would run
	// the tool and answer a bare 202 the caller cannot read; only the two
	// lifecycle notifications may arrive without an id.
	for method, want := range map[string]bool{
		"notifications/initialized": true,
		"notifications/cancelled":   true,
		"tools/call":                false,
		"tools/list":                false,
		"ping":                      false,
		"initialize":                false,
		"resources/list":            false,
	} {
		if got := notificationAllowed(method); got != want {
			t.Errorf("notificationAllowed(%q) = %t, want %t", method, got, want)
		}
	}
}

func TestANotificationShapedToolCallIsDroppedNotServed(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callSystemMCP(t, handler,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"system.echo","arguments":{"text":"x"}}}`)
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", status)
	}
	if len(body) != 0 {
		t.Fatalf("body = %s, want none", body)
	}
}

func TestLifecycleNotificationsSentAsRequestsAreProtocolErrors(t *testing.T) {
	// `notifications/*` methods have no request form. Answering an id-bearing
	// one with a result is an unsupported protocol shape quietly succeeding.
	handler := newHandler("system-token")
	for _, method := range []string{"notifications/initialized", "notifications/cancelled"} {
		_, body := callSystemMCP(t, handler,
			`{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":{"requestId":1}}`)
		assertRPCErrorCode(t, body, -32601)
	}
}

func TestSystemAcceptsAStockProgressTokenAndRefusesUnknownMetaKeys(t *testing.T) {
	// The mcp-system half. This server previously accepted any `_meta` key, so
	// a capability it does not expect was ignored rather than refused. It
	// covers this server only — the mcp-files half is
	// TestFilesAcceptsAStockProgressTokenAndRefusesUnknownMetaKeys, in the other
	// module.
	handler := newHandler("system-token")

	_, accepted := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{},"_meta":{"progressToken":"p-1"}}}`)

	// The claim under test is narrow and deliberately so: progressToken must
	// not be rejected *as an unknown _meta key*. Whatever else the call needs
	// — a provenance capability, valid arguments — is a separate gate and is
	// asserted elsewhere.
	var envelope struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(accepted, &envelope); err != nil {
		t.Fatalf("decode %q: %v", accepted, err)
	}
	if envelope.Error != nil && envelope.Error.Message == "unknown _meta key" {
		t.Errorf("a stock client's progressToken was refused as an unknown _meta key: %s", accepted)
	}

	_, refused := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{},"_meta":{"unexpectedCapability":"x"}}}`)
	assertRPCErrorCode(t, refused, -32602)
}

func TestSystemToolsStillWorkWhenTheirPolicyIsRaisedToApprovalRequired(t *testing.T) {
	// A user may raise a system tool to approval_required — UpdateToolPolicyByName
	// blocks only *lowering* a bundled mutating tool to safe — and any newly
	// discovered tool defaults to approval_required. The runtime then forwards
	// the minted approval token to every non-caller-enforced client, this server
	// included, because runner.go hands CallTool the token for whatever client
	// the tool routes through.
	//
	// So refusing approvalToken here would take a supported configuration and
	// make it permanently unusable: the user is prompted, approves, the token is
	// minted, and the call is then rejected at the server. This server does not
	// verify approvals — the orchestrator's policy decision and consumption are
	// the gate — so the token is accepted and ignored.
	handler := newHandler("system-token")

	_, response := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{},"_meta":{"approvalToken":"minted-after-the-user-approved"}}}`)
	var envelope struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		t.Fatalf("decode %q: %v", response, err)
	}
	if envelope.Error != nil {
		t.Fatalf("an approved system tool call was refused: %s", response)
	}

	// A provenance capability is still refused: this server writes nothing into
	// the sandbox and is issued none, which is exactly what provenance.go relies
	// on when it declines to send one here.
	_, provenance := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{},"_meta":{"provenanceToken":"not-for-this-server"}}}`)
	assertRPCErrorCode(t, provenance, -32602)
}

func TestAPostThatAcceptsNeitherMediaTypeIsRefused(t *testing.T) {
	// mcpwire documents that a conforming server refuses a POST which accepts
	// neither media type; this server has to be one. An absent Accept header is
	// left alone, and */* is honoured, so ordinary clients are unaffected.
	handler := newHandler("system-token")

	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	request.Header.Set("Authorization", "Bearer system-token")
	request.Header.Set("Accept", "text/plain")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d for an unsatisfiable Accept, want 400", response.Code)
	}

	// Media types are case-insensitive, so a client spelling them differently is
	// still naming types this server answers with.
	for _, accept := range []string{
		"", "application/json", "text/event-stream", "application/json, text/event-stream", "*/*",
		"Application/JSON, Text/Event-Stream", "APPLICATION/JSON", "Text/Event-Stream",
	} {
		request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		request.Header.Set("Authorization", "Bearer system-token")
		if accept != "" {
			request.Header.Set("Accept", accept)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code == http.StatusBadRequest {
			t.Errorf("Accept %q was refused; it names a type this server answers with", accept)
		}
	}
}

func callModernSystemMCP(t *testing.T, handler http.Handler, method string, name string, params map[string]any, headers map[string][]string) (int, []byte) {
	t.Helper()
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
	}
	if params != nil {
		payload["params"] = params
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(encoded))
	request.Header.Set("Authorization", "Bearer system-token")
	request.Header.Set(protocolVersionHeader, modernProtocolVersion)
	request.Header.Set(methodHeader, method)
	if name != "" {
		request.Header.Set(nameHeader, name)
	}
	for k, vals := range headers {
		request.Header.Del(k)
		for _, v := range vals {
			request.Header.Add(k, v)
		}
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response.Code, response.Body.Bytes()
}

func modernSystemMeta(extra map[string]any) map[string]any {
	meta := map[string]any{
		metaKeyProtocolVersion:    modernProtocolVersion,
		metaKeyClientCapabilities: map[string]any{},
		metaKeyClientInfo:         map[string]any{"name": "modern-test", "version": "1.0.0"},
	}
	for k, v := range extra {
		meta[k] = v
	}
	return meta
}

func assertModernServerInfo(t *testing.T, result map[string]any) {
	t.Helper()
	if result["resultType"] != resultTypeComplete {
		t.Fatalf("resultType = %#v, want %q", result["resultType"], resultTypeComplete)
	}
	meta, ok := result["_meta"].(map[string]any)
	if !ok {
		t.Fatalf("_meta = %#v, want object", result["_meta"])
	}
	info, ok := meta[metaKeyServerInfo].(map[string]any)
	if !ok {
		t.Fatalf("_meta.%s = %#v, want object", metaKeyServerInfo, meta[metaKeyServerInfo])
	}
	if info["name"] != serverImplementation || info["version"] != serverVersion {
		t.Fatalf("serverInfo = %#v, want %s %s", info, serverImplementation, serverVersion)
	}
}

func TestModernServerDiscoverReturnsCompleteResultAndAdvertisesOnlyTools(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
		"_meta": modernSystemMeta(nil),
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", status, body)
	}
	result := decodeResult(t, body)
	assertModernServerInfo(t, result)
	if result["ttlMs"] != float64(0) {
		t.Fatalf("ttlMs = %#v, want 0", result["ttlMs"])
	}
	if result["cacheScope"] != "public" {
		t.Fatalf("cacheScope = %#v, want public", result["cacheScope"])
	}
	versions, ok := result["supportedVersions"].([]any)
	if !ok || len(versions) != 2 || versions[0] != modernProtocolVersion || versions[1] != supportedProtocolVersion {
		t.Fatalf("supportedVersions = %#v, want [%s %s]", result["supportedVersions"], modernProtocolVersion, supportedProtocolVersion)
	}
	caps, ok := result["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("capabilities = %#v, want object", result["capabilities"])
	}
	if _, hasTools := caps["tools"]; !hasTools {
		t.Fatalf("capabilities = %#v, want tools", caps)
	}
	for _, unimplemented := range []string{"tasks", "extensions", "resources", "prompts", "logging", "completions", "experimental"} {
		if _, present := caps[unimplemented]; present {
			t.Errorf("server/discover advertises %q, which this server must not advertise", unimplemented)
		}
	}

	// Optional clientInfo may be omitted and progressToken is allowed.
	status, body = callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
		"_meta": map[string]any{
			metaKeyProtocolVersion:    modernProtocolVersion,
			metaKeyClientCapabilities: map[string]any{},
			"progressToken":           "p-1",
		},
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", status, body)
	}
	_ = decodeResult(t, body)

	// Unknown top-level param and unknown _meta keys are rejected.
	_, unknownParam := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
		"_meta":    modernSystemMeta(nil),
		"surprise": true,
	}, nil)
	assertRPCErrorCode(t, unknownParam, -32602)

	for _, badKey := range []string{"unexpected", "approvalToken", "provenanceToken", "io.modelcontextprotocol/tasks"} {
		_, badMeta := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": modernSystemMeta(map[string]any{badKey: "x"}),
		}, nil)
		assertRPCErrorCode(t, badMeta, -32602)
	}
}

func TestModernToolsListReturnsTypedCompleteResultAndEnforcesMetaAllowlist(t *testing.T) {
	handler := newHandler("system-token")
	status, body := callModernSystemMCP(t, handler, "tools/list", "", map[string]any{
		"_meta": modernSystemMeta(map[string]any{"progressToken": 7}),
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", status, body)
	}
	result := decodeResult(t, body)
	assertModernServerInfo(t, result)
	if result["ttlMs"] != float64(0) || result["cacheScope"] != "public" {
		t.Fatalf("cache fields = ttlMs:%v cacheScope:%v, want 0/public", result["ttlMs"], result["cacheScope"])
	}
	listed, ok := result["tools"].([]any)
	if !ok || len(listed) != 4 {
		t.Fatalf("tools = %#v, want 4 tools", result["tools"])
	}

	for _, badKey := range []string{"unexpected", "provenanceToken", "io.modelcontextprotocol/extra"} {
		_, badMeta := callModernSystemMCP(t, handler, "tools/list", "", map[string]any{
			"_meta": modernSystemMeta(map[string]any{badKey: "x"}),
		}, nil)
		assertRPCErrorCode(t, badMeta, -32602)
	}
}

func TestModernToolsCallReturnsTypedCompleteResultAndRejectsProvenanceToken(t *testing.T) {
	handler := newHandler("system-token")

	// Plain Mcp-Name succeeds with approvalToken and progressToken.
	status, body := callModernSystemMCP(t, handler, "tools/call", "system.echo", map[string]any{
		"name":      "system.echo",
		"arguments": map[string]any{"text": "hello"},
		"_meta":     modernSystemMeta(map[string]any{"approvalToken": "tok", "progressToken": "p-1"}),
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", status, body)
	}
	result := decodeResult(t, body)
	assertModernServerInfo(t, result)
	structured, ok := result["structuredContent"].(map[string]any)
	if !ok || structured["text"] != "hello" {
		t.Fatalf("structuredContent = %#v, want text=hello", result["structuredContent"])
	}

	// Base64-encoded Mcp-Name decodes and succeeds.
	b64Name := "=?base64?" + base64.StdEncoding.EncodeToString([]byte("system.health")) + "?="
	status, body = callModernSystemMCP(t, handler, "tools/call", b64Name, map[string]any{
		"name":      "system.health",
		"arguments": map[string]any{},
		"_meta":     modernSystemMeta(nil),
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("base64 Mcp-Name status = %d, want 200; body=%s", status, body)
	}
	assertModernServerInfo(t, decodeResult(t, body))

	// provenanceToken MUST still be rejected on modern 2026-07-28 calls,
	// along with any other unknown _meta key (no io.modelcontextprotocol/* wildcard).
	for _, badKey := range []string{"provenanceToken", "unexpectedCapability", "io.modelcontextprotocol/extra", "io.modelcontextprotocol/tasks"} {
		_, badMeta := callModernSystemMCP(t, handler, "tools/call", "system.health", map[string]any{
			"name":      "system.health",
			"arguments": map[string]any{},
			"_meta":     modernSystemMeta(map[string]any{badKey: "x"}),
		}, nil)
		assertRPCErrorCode(t, badMeta, -32602)
	}

	// Legacy calls still reject modern _meta keys.
	_, legacyWithModernMeta := callSystemMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system.health","arguments":{},"_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}}`)
	assertRPCErrorCode(t, legacyWithModernMeta, -32602)
}

func TestModernHeaderAndMetaValidation(t *testing.T) {
	handler := newHandler("system-token")

	t.Run("repeated Mcp-Protocol-Version header", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": modernSystemMeta(nil),
		}, map[string][]string{
			protocolVersionHeader: {modernProtocolVersion, modernProtocolVersion},
		})
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeHeaderMismatch))
	})

	t.Run("missing Mcp-Protocol-Version header with modern _meta", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": modernSystemMeta(nil),
		}, map[string][]string{
			protocolVersionHeader: nil,
		})
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeHeaderMismatch))
	})

	t.Run("missing _meta protocolVersion with modern header", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": map[string]any{metaKeyClientCapabilities: map[string]any{}},
		}, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, -32602)
	})

	t.Run("empty _meta protocolVersion with modern header", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": map[string]any{
				metaKeyProtocolVersion:    "",
				metaKeyClientCapabilities: map[string]any{},
			},
		}, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, -32602)
	})

	t.Run("non-string _meta protocolVersion", func(t *testing.T) {
		_, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": map[string]any{
				metaKeyProtocolVersion:    20260728,
				metaKeyClientCapabilities: map[string]any{},
			},
		}, nil)
		assertRPCErrorCode(t, body, -32602)
	})

	t.Run("header vs _meta protocolVersion mismatch (modern header, legacy meta)", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, "tools/list", "", map[string]any{
			"_meta": map[string]any{
				metaKeyProtocolVersion:    supportedProtocolVersion,
				metaKeyClientCapabilities: map[string]any{},
			},
		}, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeHeaderMismatch))
	})

	t.Run("header vs _meta protocolVersion mismatch (legacy header, modern meta)", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, "tools/list", "", map[string]any{
			"_meta": modernSystemMeta(nil),
		}, map[string][]string{
			protocolVersionHeader: {supportedProtocolVersion},
		})
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeHeaderMismatch))
	})

	t.Run("unsupported _meta protocolVersion returns -32022 with data.supported", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": map[string]any{
				metaKeyProtocolVersion:    "2099-01-01",
				metaKeyClientCapabilities: map[string]any{},
			},
		}, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeUnsupportedProtocolVersion))
		var envelope struct {
			Error struct {
				Data struct {
					Supported []string `json:"supported"`
					Requested string   `json:"requested"`
				} `json:"data"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.Data.Requested != "2099-01-01" {
			t.Fatalf("data.requested = %q, want 2099-01-01", envelope.Error.Data.Requested)
		}
		if len(envelope.Error.Data.Supported) != 2 ||
			envelope.Error.Data.Supported[0] != modernProtocolVersion ||
			envelope.Error.Data.Supported[1] != supportedProtocolVersion {
			t.Fatalf("data.supported = %v, want [%s %s]", envelope.Error.Data.Supported, modernProtocolVersion, supportedProtocolVersion)
		}
	})

	t.Run("unsupported header and _meta protocolVersion returns typed -32022 with data.supported", func(t *testing.T) {
		status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
			"_meta": map[string]any{
				metaKeyProtocolVersion:    "2099-01-01",
				metaKeyClientCapabilities: map[string]any{},
			},
		}, map[string][]string{
			protocolVersionHeader: {"2099-01-01"},
		})
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", status, body)
		}
		assertRPCErrorCode(t, body, int(codeUnsupportedProtocolVersion))
		var envelope struct {
			Error struct {
				Data struct {
					Supported []string `json:"supported"`
					Requested string   `json:"requested"`
				} `json:"data"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.Data.Requested != "2099-01-01" {
			t.Fatalf("data.requested = %q, want 2099-01-01", envelope.Error.Data.Requested)
		}
		if len(envelope.Error.Data.Supported) != 2 ||
			envelope.Error.Data.Supported[0] != modernProtocolVersion ||
			envelope.Error.Data.Supported[1] != supportedProtocolVersion {
			t.Fatalf("data.supported = %v, want [%s %s]", envelope.Error.Data.Supported, modernProtocolVersion, supportedProtocolVersion)
		}
	})

	t.Run("missing or malformed clientCapabilities and clientInfo", func(t *testing.T) {
		for name, meta := range map[string]map[string]any{
			"missing clientCapabilities": {metaKeyProtocolVersion: modernProtocolVersion},
			"array clientCapabilities":   {metaKeyProtocolVersion: modernProtocolVersion, metaKeyClientCapabilities: []any{}},
			"null clientCapabilities":    {metaKeyProtocolVersion: modernProtocolVersion, metaKeyClientCapabilities: nil},
			"non-object clientInfo":      {metaKeyProtocolVersion: modernProtocolVersion, metaKeyClientCapabilities: map[string]any{}, metaKeyClientInfo: "bad"},
			"null clientInfo":            {metaKeyProtocolVersion: modernProtocolVersion, metaKeyClientCapabilities: map[string]any{}, metaKeyClientInfo: nil},
		} {
			t.Run(name, func(t *testing.T) {
				_, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{"_meta": meta}, nil)
				assertRPCErrorCode(t, body, -32602)
			})
		}
	})

	t.Run("Mcp-Method missing, repeated, or mismatched", func(t *testing.T) {
		for name, vals := range map[string][]string{
			"missing":       nil,
			"empty":         {""},
			"repeated":      {methodServerDiscover, methodServerDiscover},
			"wrong method":  {"tools/list"},
			"case mismatch": {"SERVER/DISCOVER"},
		} {
			t.Run(name, func(t *testing.T) {
				status, body := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
					"_meta": modernSystemMeta(nil),
				}, map[string][]string{methodHeader: vals})
				if status != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", status, body)
				}
				assertRPCErrorCode(t, body, int(codeHeaderMismatch))
			})
		}
	})

	t.Run("Mcp-Name missing, repeated, mismatched, or invalid base64", func(t *testing.T) {
		wrongB64 := "=?base64?" + base64.StdEncoding.EncodeToString([]byte("system.time")) + "?="
		for name, vals := range map[string][]string{
			"missing":        nil,
			"repeated":       {"system.health", "system.health"},
			"wrong plain":    {"system.time"},
			"wrong base64":   {wrongB64},
			"invalid base64": {"=?base64?not!valid!base64?="},
		} {
			t.Run(name, func(t *testing.T) {
				status, body := callModernSystemMCP(t, handler, "tools/call", "", map[string]any{
					"name":      "system.health",
					"arguments": map[string]any{},
					"_meta":     modernSystemMeta(nil),
				}, map[string][]string{nameHeader: vals})
				if status != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", status, body)
				}
				assertRPCErrorCode(t, body, int(codeHeaderMismatch))
			})
		}
	})

	t.Run("modern notification with mismatched Mcp-Method is rejected", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(
			`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`))
		request.Header.Set("Authorization", "Bearer system-token")
		request.Header.Set(protocolVersionHeader, modernProtocolVersion)
		request.Header.Set(methodHeader, "notifications/initialized")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", response.Code, response.Body.String())
		}
		assertRPCErrorCode(t, response.Body.Bytes(), int(codeHeaderMismatch))
	})

	t.Run("modern notification with matching or absent Mcp-Method is accepted", func(t *testing.T) {
		for _, hdr := range []string{"", "notifications/cancelled"} {
			request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(
				`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`))
			request.Header.Set("Authorization", "Bearer system-token")
			request.Header.Set(protocolVersionHeader, modernProtocolVersion)
			if hdr != "" {
				request.Header.Set(methodHeader, hdr)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusAccepted {
				t.Fatalf("Mcp-Method=%q status = %d, want 202; body=%s", hdr, response.Code, response.Body.String())
			}
		}
	})
}

func TestModernRemovedLifecycleMethodsReturnMethodNotFound(t *testing.T) {
	handler := newHandler("system-token")
	for _, tc := range []struct {
		method string
		params map[string]any
	}{
		{
			method: "initialize",
			params: map[string]any{
				"protocolVersion": modernProtocolVersion,
				"capabilities":    map[string]any{},
				"_meta":           modernSystemMeta(nil),
			},
		},
		{
			method: "ping",
			params: map[string]any{
				"_meta": modernSystemMeta(nil),
			},
		},
	} {
		t.Run(tc.method, func(t *testing.T) {
			status, body := callModernSystemMCP(t, handler, tc.method, "", tc.params, nil)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200; body=%s", status, body)
			}
			assertRPCErrorCode(t, body, -32601)
		})
	}
}

func TestModernRequestCarryingOriginHeaderIsStillForbidden(t *testing.T) {
	handler := newHandler("system-token")
	status, _ := callModernSystemMCP(t, handler, methodServerDiscover, "", map[string]any{
		"_meta": modernSystemMeta(nil),
	}, map[string][]string{
		"Origin": {"https://evil.example"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status)
	}
}
