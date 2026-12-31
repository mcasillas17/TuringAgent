package mcpwire

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestIsRetryableJSONRPCErrorExcludesModernReservedRange(t *testing.T) {
	for _, code := range []int64{-32020, -32021, -32022, -32050, -32099} {
		if IsRetryableJSONRPCError(code) {
			t.Errorf("code %d must NOT be retryable", code)
		}
		if !(JSONRPCError{Code: code}).IsModernReservedCode() {
			t.Errorf("code %d must be flagged as modern reserved", code)
		}
	}
	for _, code := range []int64{-32603, -32000, -32019} {
		if !IsRetryableJSONRPCError(code) {
			t.Errorf("code %d should remain retryable", code)
		}
	}
	for _, code := range []int64{-32700, -32600, -32601, -32602} {
		if IsRetryableJSONRPCError(code) {
			t.Errorf("code %d must NOT be retryable", code)
		}
	}
}

func TestParsePeerHTTPErrorPreservesJSONRPCAndTextBodies(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body: io.NopCloser(strings.NewReader(
			`{"jsonrpc":"2.0","id":1,"error":{"code":-32022,"message":"unsupported version","data":{"supported":["2025-11-25"]}}}`,
		)),
	}
	peerErr := ParsePeerHTTPError(resp)
	if peerErr.StatusCode != http.StatusBadRequest || peerErr.JSONRPC == nil {
		t.Fatalf("peerErr = %+v, want decoded JSONRPC error", peerErr)
	}
	var rpcErr JSONRPCError
	if !errors.As(peerErr, &rpcErr) || rpcErr.Code != CodeUnsupportedProtocolVersion {
		t.Fatalf("errors.As(JSONRPCError) = %+v, want -32022", rpcErr)
	}
	versions, ok := rpcErr.SupportedVersions()
	if !ok || !reflect.DeepEqual(versions, []string{"2025-11-25"}) {
		t.Fatalf("SupportedVersions = %v, %v", versions, ok)
	}
	if peerErr.Retryable() {
		t.Fatal("400 with -32022 must not be retryable")
	}

	// Even a 500 carrying a modern reserved error code must never be retryable.
	resp500 := &http.Response{
		StatusCode: http.StatusInternalServerError,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,"error":{"code":-32020,"message":"header mismatch"}}`)),
	}
	if ParsePeerHTTPError(resp500).Retryable() {
		t.Fatal("500 with -32020 must not be retryable")
	}

	// Plain-text body is bounded and sanitized to a single line.
	plain := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Header:     http.Header{"Content-Type": []string{"text/plain"}},
		Body:       io.NopCloser(strings.NewReader("unauthorized\r\n" + strings.Repeat("a", 500))),
	}
	plainErr := ParsePeerHTTPError(plain)
	if plainErr.JSONRPC != nil || !strings.HasPrefix(plainErr.BodySnippet, "unauthorized ") || len(plainErr.BodySnippet) > MaxErrorSnippetBytes {
		t.Fatalf("plainErr = %+v", plainErr)
	}
}

func TestReadSSEResponseDistinguishesPrematureClosureWithEventID(t *testing.T) {
	stream := "id: evt-1\nretry: 3000\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\",\"params\":{}}\n\n"
	_, err := ReadResponseMessage("text/event-stream", strings.NewReader(stream), 4096)
	if !errors.Is(err, ErrPrematureStreamClosure) {
		t.Fatalf("err = %v, want ErrPrematureStreamClosure", err)
	}
	var premature *PrematureStreamClosureError
	if !errors.As(err, &premature) {
		t.Fatalf("err = %T, want *PrematureStreamClosureError", err)
	}
	if !premature.SawEventID || !premature.SawRetryHint || premature.EventsSkipped != 1 {
		t.Fatalf("premature = %+v", premature)
	}
	if strings.Contains(err.Error(), "evt-1") {
		t.Fatalf("error echoed peer event id: %q", err.Error())
	}
}

func TestNegotiateDiscoverResultAndFallbackClassification(t *testing.T) {
	outcome, version, err := NegotiateDiscoverResult(map[string]any{
		"resultType":        "complete",
		"supportedVersions": []any{"2026-07-28", "2025-11-25"},
		"capabilities":      map[string]any{"tools": map[string]any{}},
	})
	if err != nil || outcome != DiscoverModern || version != ModernProtocolVersion {
		t.Fatalf("got (%v, %q, %v), want (DiscoverModern, %q, nil)", outcome, version, err, ModernProtocolVersion)
	}

	outcome, _, err = NegotiateDiscoverResult(map[string]any{
		"supportedVersions": []any{"2025-11-25"},
		"capabilities":      map[string]any{"tools": map[string]any{}},
	})
	if err != nil || outcome != DiscoverFallbackLegacy {
		t.Fatalf("got (%v, %v), want fallback to legacy", outcome, err)
	}

	if _, _, err := NegotiateDiscoverResult(map[string]any{
		"supportedVersions": []any{"2026-07-28"},
		"capabilities":      map[string]any{},
	}); !errors.Is(err, ErrToolsNotAdvertised) {
		t.Fatalf("err = %v, want ErrToolsNotAdvertised", err)
	}

	// Recognized modern errors do NOT fall back to legacy.
	if ShouldFallbackFromDiscoverError(JSONRPCError{Code: CodeHeaderMismatch, Message: "mismatch"}) {
		t.Fatal("-32020 must not fall back to legacy")
	}
	if ShouldFallbackFromDiscoverError(JSONRPCError{Code: CodeMissingRequiredClientCapabilities, Message: "missing"}) {
		t.Fatal("-32021 must not fall back to legacy")
	}
	if ShouldFallbackFromDiscoverError(JSONRPCError{Code: CodeUnsupportedProtocolVersion, Message: "unsupported", Data: json.RawMessage(`{"supported":["2027-01-01"]}`)}) {
		t.Fatal("-32022 naming only unsupported future version must not fall back to legacy")
	}
	// -32022 naming 2025-11-25 DOES fall back cleanly.
	if !ShouldFallbackFromDiscoverError(JSONRPCError{Code: CodeUnsupportedProtocolVersion, Message: "stateful", Data: json.RawMessage(`{"supported":["2025-11-25"]}`)}) {
		t.Fatal("-32022 naming 2025-11-25 should fall back to legacy")
	}
	// -32022 without data.supported is a recognized modern error and must NOT fall back.
	if ShouldFallbackFromDiscoverError(JSONRPCError{Code: CodeUnsupportedProtocolVersion, Message: "unsupported"}) {
		t.Fatal("-32022 without supported list must not fall back to legacy")
	}
	// Legacy servers answering HTTP 400 with non-reserved JSON-RPC -32000 / -32001 DO fall back.
	for _, code := range []int64{-32000, -32001} {
		err400 := &PeerHTTPError{StatusCode: http.StatusBadRequest, JSONRPC: &JSONRPCError{Code: code, Message: "Server not initialized"}}
		if !ShouldFallbackFromDiscoverError(err400) {
			t.Fatalf("HTTP 400 with legacy JSON-RPC %d should fall back to legacy", code)
		}
		// On HTTP 500, -32000 must NOT fall back.
		err500 := &PeerHTTPError{StatusCode: http.StatusInternalServerError, JSONRPC: &JSONRPCError{Code: code, Message: "internal"}}
		if ShouldFallbackFromDiscoverError(err500) {
			t.Fatalf("HTTP 500 with JSON-RPC %d must not fall back", code)
		}
	}
	// Auth failure MUST NOT fall back.
	if ShouldFallbackFromDiscoverError(&PeerHTTPError{StatusCode: http.StatusUnauthorized}) {
		t.Fatal("401 must not fall back to legacy")
	}
	// Legacy HTTP 400 (unknown header) or -32601 DOES fall back.
	if !ShouldFallbackFromDiscoverError(&PeerHTTPError{StatusCode: http.StatusBadRequest}) {
		t.Fatal("plain HTTP 400 should fall back to legacy")
	}
	if !ShouldFallbackFromDiscoverError(JSONRPCError{Code: -32601, Message: "method not found"}) {
		t.Fatal("-32601 should fall back to legacy")
	}
}

func TestParsePeerHTTPErrorRedactedStripsLongAndStraddlingSecretsBeforeTruncation(t *testing.T) {
	longSecret := "jwt-" + strings.Repeat("S", 320) + "-end"
	straddlingSecret := "STRADDLE_SECRET_TOKEN_XYZ_999"
	redact := func(s string) string {
		s = strings.ReplaceAll(s, longSecret, "[redacted]")
		s = strings.ReplaceAll(s, straddlingSecret, "[redacted]")
		return s
	}

	// Plain text body with secret > MaxErrorSnippetBytes (256) and secret straddling 256 boundary.
	body := strings.Repeat("a", 245) + straddlingSecret + " " + longSecret
	resp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Header:     http.Header{"Content-Type": []string{"text/plain"}, "Retry-After": []string{"4"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
	peerErr := ParsePeerHTTPErrorRedacted(resp, redact)
	if peerErr.RetryAfter != 4*time.Second {
		t.Fatalf("RetryAfter = %v, want 4s", peerErr.RetryAfter)
	}
	if strings.Contains(peerErr.BodySnippet, "STRADDLE") || strings.Contains(peerErr.BodySnippet, "SSSSSS") {
		t.Fatalf("BodySnippet leaked secret prefix before truncation: %q", peerErr.BodySnippet)
	}

	// JSON-RPC error message with secret > MaxErrorMessageBytes (512).
	rpcBody := `{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"` + strings.Repeat("x", 500) + straddlingSecret + " " + longSecret + `"}}`
	resp2 := &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(rpcBody)),
	}
	peerErr2 := ParsePeerHTTPErrorRedacted(resp2, redact)
	if peerErr2.JSONRPC == nil {
		t.Fatalf("expected JSONRPC error, got %+v", peerErr2)
	}
	if strings.Contains(peerErr2.JSONRPC.Message, "STRADDLE") || strings.Contains(peerErr2.JSONRPC.Message, "SSSSSS") {
		t.Fatalf("JSONRPC.Message leaked secret prefix: %q", peerErr2.JSONRPC.Message)
	}

	// Task statusMessage & failed error with long taskId (> 256 bytes) must redact before truncation!
	longTaskID := "task-" + strings.Repeat("T", 320) + "-tail"
	taskState, err := ParseTaskGetResultRedacted(map[string]any{
		"resultType":    "complete",
		"taskId":        longTaskID,
		"status":        "failed",
		"statusMessage": "running " + longTaskID,
		"error":         map[string]any{"code": json.Number("-32603"), "message": strings.Repeat("m", 500) + longTaskID},
	}, nil)
	if err != nil {
		t.Fatalf("ParseTaskGetResultRedacted: %v", err)
	}
	if strings.Contains(taskState.StatusMessage, "TTTTTT") || strings.Contains(taskState.Error.Message, "TTTTTT") {
		t.Fatalf("task state leaked long taskId prefix: status=%q err=%q", taskState.StatusMessage, taskState.Error.Message)
	}

	// DurationFromMillis must saturate instead of wrapping negative on huge values.
	if d := DurationFromMillis(9_223_372_036_854_775_000); d <= 0 {
		t.Fatalf("DurationFromMillis overflowed to %v", d)
	}
}

func TestCheckToolExecutionSupportRejectsLegacyTaskRequiredTools(t *testing.T) {
	required := map[string]any{
		"name":      "slow.job",
		"execution": map[string]any{"taskSupport": "required"},
	}
	if err := CheckToolExecutionSupport(required, false); !errors.Is(err, ErrLegacyTaskRequiredTool) {
		t.Fatalf("err = %v, want ErrLegacyTaskRequiredTool", err)
	}
	if err := CheckToolExecutionSupport(required, true); err != nil {
		t.Fatalf("with tasks allowed, err = %v", err)
	}
	for _, support := range []string{"optional", "forbidden"} {
		tool := map[string]any{"name": "ok", "execution": map[string]any{"taskSupport": support}}
		if err := CheckToolExecutionSupport(tool, false); err != nil {
			t.Fatalf("taskSupport=%q: %v", support, err)
		}
	}
	if err := CheckToolExecutionSupport(map[string]any{"execution": "bad"}, false); !errors.Is(err, ErrInvalidToolExecution) {
		t.Fatalf("bad execution: err = %v", err)
	}
}

func TestClassifyToolResultAndTasksCodecs(t *testing.T) {
	if _, err := ClassifyToolResult(map[string]any{"resultType": "input_required"}, EraModern, true); !errors.Is(err, ErrUnexpectedInputRequired) {
		t.Fatalf("input_required err = %v", err)
	}
	if _, err := ClassifyToolResult(map[string]any{"resultType": "task"}, EraModern, false); !errors.Is(err, ErrUnexpectedTaskResult) {
		t.Fatalf("task without capability err = %v", err)
	}
	if rt, err := ClassifyToolResult(map[string]any{"resultType": "task"}, EraModern, true); err != nil || rt != ResultTypeTask {
		t.Fatalf("task with capability = (%q, %v)", rt, err)
	}

	created, err := ParseTaskCreateResult(map[string]any{
		"resultType":     "task",
		"taskId":         "opaque-handle-1",
		"status":         "working",
		"pollIntervalMs": json.Number("1000"),
	})
	if err != nil || created.TaskID != "opaque-handle-1" || created.Status != TaskStatusWorking {
		t.Fatalf("created = %+v, err = %v", created, err)
	}
	if got := NextTaskPollDelay(created.PollIntervalMs); got != MinTaskPollInterval {
		t.Fatalf("NextTaskPollDelay(1000ms) = %v, want floor %v", got, MinTaskPollInterval)
	}
	if got := NextTaskPollDelay(nil); got != DefaultTaskPollInterval {
		t.Fatalf("NextTaskPollDelay(nil) = %v, want default %v", got, DefaultTaskPollInterval)
	}
	large := int64(120_000)
	if got := NextTaskPollDelay(&large); got != 120*time.Second {
		t.Fatalf("NextTaskPollDelay(120s) = %v, must not cap downward", got)
	}
}

func TestParamHeaderValidationAndEncoding(t *testing.T) {
	validSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"tenant": map[string]any{"type": "string", "x-mcp-header": "Tenant-Id"},
			"count":  map[string]any{"type": "integer", "x-mcp-header": "Count"},
			"nested": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"flag": map[string]any{"type": "boolean", "x-mcp-header": "Flag"},
				},
			},
		},
	}
	if err := ValidateParamHeaderAnnotations(validSchema); err != nil {
		t.Fatalf("valid schema rejected: %v", err)
	}
	bindings := ExtractParamHeaderAnnotations(validSchema)
	headers := BuildParamHeaders(bindings, map[string]any{
		"tenant": "café",
		"count":  json.Number("7"),
		"nested": map[string]any{"flag": true},
	})
	if decoded, ok := DecodeHeaderValue(headers["Mcp-Param-Tenant-Id"]); !ok || decoded != "café" {
		t.Fatalf("Mcp-Param-Tenant-Id = %q (decoded=%q, ok=%v)", headers["Mcp-Param-Tenant-Id"], decoded, ok)
	}
	if headers["Mcp-Param-Count"] != "7" || headers["Mcp-Param-Flag"] != "true" {
		t.Fatalf("headers = %+v", headers)
	}

	// Non-properties placement must fail.
	badSchema := map[string]any{
		"type": "object",
		"anyOf": []any{
			map[string]any{"properties": map[string]any{"x": map[string]any{"type": "string", "x-mcp-header": "X"}}},
		},
	}
	if err := ValidateParamHeaderAnnotations(badSchema); err == nil {
		t.Fatal("expected anyOf x-mcp-header to be rejected")
	}

	// External $ref must fail.
	if err := ValidateToolSchemaRefs(map[string]any{"$ref": "https://evil.example/schema.json"}); err == nil {
		t.Fatal("expected external $ref to be rejected")
	}
	if err := ValidateToolSchemaRefs(map[string]any{"$ref": "#/$defs/item"}); err != nil {
		t.Fatalf("local $ref rejected: %v", err)
	}
}

func TestConnectionEnsureNegotiatedModernSkipsAnnounceAndOmitsSession(t *testing.T) {
	var conn Connection
	announced := false
	err := conn.EnsureNegotiated(context.Background(), func() (ProtocolEra, string, error) {
		return EraModern, ModernProtocolVersion, nil
	}, func() error {
		announced = true
		return nil
	})
	if err != nil {
		t.Fatalf("EnsureNegotiated: %v", err)
	}
	if announced {
		t.Fatal("modern negotiation must not send legacy notifications/initialized")
	}
	if !conn.Ready() || conn.Era() != EraModern || conn.Version() != ModernProtocolVersion {
		t.Fatalf("conn state = (ready=%v, era=%q, version=%q)", conn.Ready(), conn.Era(), conn.Version())
	}
	req, _ := http.NewRequest(http.MethodPost, "http://example.test/mcp", nil)
	SetRequestHeaders(req, "tok", &conn)
	if req.Header.Get(ProtocolVersionHeader) != ModernProtocolVersion {
		t.Fatalf("version header = %q", req.Header.Get(ProtocolVersionHeader))
	}
	if req.Header.Get(SessionHeader) != "" {
		t.Fatalf("session header unexpectedly set on modern connection")
	}
}
