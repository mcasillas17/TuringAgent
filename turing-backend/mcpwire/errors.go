package mcpwire

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxErrorBodyBytes bounds how much of a non-2xx peer HTTP response body
	// ParsePeerHTTPError reads so a hostile endpoint cannot force unbounded
	// buffering on an error path.
	MaxErrorBodyBytes int64 = 16 * 1024

	// MaxErrorSnippetBytes bounds the plain-text excerpt surfaced when a
	// non-2xx HTTP response does not carry a JSON-RPC error object.
	MaxErrorSnippetBytes = 256

	// MaxErrorMessageBytes bounds a JSON-RPC error message surfaced from a peer.
	MaxErrorMessageBytes = 512

	// MaxSupportedVersionsListed bounds the number of versions parsed out of a
	// -32022 error's data.supported array.
	MaxSupportedVersionsListed = 32
)

var (
	// ErrPrematureStreamClosure reports an SSE response stream that closed
	// before delivering a JSON-RPC response. It is distinct from normal
	// completion and from context cancellation, and is never a license to
	// replay a potentially executed mutation.
	ErrPrematureStreamClosure = errors.New("MCP event stream closed prematurely without a response")

	// ErrLegacyTaskRequiredTool reports a tool descriptor whose
	// execution.taskSupport is "required" when the client cannot invoke it
	// (legacy 2025-11-25 experimental tasks, or modern when Tasks is disabled).
	ErrLegacyTaskRequiredTool = errors.New("MCP tool requires unsupported legacy experimental tasks")

	// ErrInvalidToolExecution reports a malformed tool execution metadata block.
	ErrInvalidToolExecution = errors.New("MCP tool execution metadata is invalid")

	// ErrUnexpectedInputRequired reports a modern resultType="input_required"
	// response when interactive input is not supported.
	ErrUnexpectedInputRequired = errors.New("MCP server requested unsupported interactive input")

	// ErrUnexpectedTaskResult reports a modern resultType="task" response when
	// the io.modelcontextprotocol/tasks capability was not enabled.
	ErrUnexpectedTaskResult = errors.New("MCP server returned a task handle without tasks support enabled")

	// ErrUnsupportedResultType reports a modern response carrying an unknown or
	// malformed resultType discriminator.
	ErrUnsupportedResultType = errors.New("MCP server returned an unsupported resultType")

	// ErrTaskOutcomeUnknown reports a remote MCP task whose final outcome could
	// not be established (expired handle, lost auth, exhausted wait, or revoked
	// dispatch custody). Never treated as rolled back or cleanly cancelled.
	ErrTaskOutcomeUnknown = errors.New("MCP remote task outcome is unknown")

	// ErrElicitationURLModeUnsupported reports a peer that sent a URL-mode
	// elicitation request (or included a url parameter) when URL-mode
	// elicitation is not explicitly enabled. Form-only callers refuse URL-mode
	// flows fail-closed and never downgrade them to a form.
	ErrElicitationURLModeUnsupported = errors.New("MCP URL-mode elicitation is not supported and cannot be downgraded to a form")

	// ErrElicitationInvalidURL reports a URL-mode elicitation whose target URL
	// fails HTTPS-only, length, structural, IDNA, or public-address SSRF
	// hardening. The raw URL and its query parameters are never interpolated.
	ErrElicitationInvalidURL = errors.New("MCP URL-mode elicitation URL is invalid or refused")

	// ErrElicitationNonPublicHost reports a URL-mode elicitation targeting a
	// loopback, private, link-local, multicast, CGNAT, special-use, or local/
	// internal destination host.
	ErrElicitationNonPublicHost = errors.New("MCP URL-mode elicitation destination host is not a public address")

	// ErrElicitationSensitiveFieldRefused reports a form elicitation request
	// asking for sensitive credentials (passwords, API keys, tokens, payment
	// credentials, private keys) that MCP requires to use URL mode.
	ErrElicitationSensitiveFieldRefused = errors.New("MCP form elicitation requested sensitive credential input, which MCP requires to use URL mode")

	// ErrElicitationUnsupportedRequestMethod reports an input_required entry
	// whose method is not elicitation/create (e.g. sampling or roots).
	ErrElicitationUnsupportedRequestMethod = errors.New("MCP input_required contained an unsupported server-to-client request method")

	// ErrElicitationInvalidSchema reports a malformed, nested, or over-bound
	// form elicitation requestedSchema or input_required envelope.
	ErrElicitationInvalidSchema = errors.New("MCP form elicitation schema or payload is invalid")

	// ErrElicitationInvalidResponse reports user form answers that do not
	// match the elicitation's requestedSchema or input keys.
	ErrElicitationInvalidResponse = errors.New("MCP form elicitation response does not satisfy the requested schema")

	// ErrElicitationRoundsExceeded reports a peer that exceeded the maximum
	// allowed number of interactive elicitation rounds for one operation.
	ErrElicitationRoundsExceeded = errors.New("MCP elicitation exceeded maximum allowed rounds")

	// ErrElicitationMutatingToolRefused reports a peer returning input_required
	// for an approval_required mutating tool (excluded fail-closed in MCPP-007).
	ErrElicitationMutatingToolRefused = errors.New("MCP interactive elicitation is not permitted for approval-required mutating tools")
)

// JSONRPCError represents a structured JSON-RPC 2.0 error returned by a peer
// either inside a 2xx response or a non-2xx HTTP error body.
type JSONRPCError struct {
	Code    int64
	Message string
	Data    json.RawMessage
}

func (e JSONRPCError) Error() string {
	return fmt.Sprintf("MCP error %d: %s", e.Code, e.Message)
}

// IsModernReservedCode reports whether Code lies in the MCP 2026-07-28 reserved
// protocol/negotiation error range (-32099..-32020). These errors describe
// header mismatches, missing client capabilities, or unsupported protocol
// versions and must never be classified as transient retryable faults.
func (e JSONRPCError) IsModernReservedCode() bool {
	return e.Code >= CodeModernReservedMin && e.Code <= CodeModernReservedMax
}

// IsRetryableJSONRPCError reports whether a JSON-RPC error code represents a
// potentially transient server fault. Modern reserved codes (-32099..-32020)
// are explicitly excluded.
func IsRetryableJSONRPCError(code int64) bool {
	return code == -32603 || (code >= -32019 && code <= -32000)
}

// SupportedVersions extracts data.supported from a -32022 unsupported protocol
// version error, when present and well-formed.
func (e JSONRPCError) SupportedVersions() ([]string, bool) {
	if e.Code != CodeUnsupportedProtocolVersion || len(e.Data) == 0 {
		return nil, false
	}
	var payload struct {
		Supported []string `json:"supported"`
	}
	if err := json.Unmarshal(e.Data, &payload); err != nil || len(payload.Supported) == 0 {
		return nil, false
	}
	limit := len(payload.Supported)
	if limit > MaxSupportedVersionsListed {
		limit = MaxSupportedVersionsListed
	}
	versions := make([]string, 0, limit)
	for _, version := range payload.Supported[:limit] {
		if version != "" && ConformingPeerHeaderValue(version) {
			versions = append(versions, version)
		}
	}
	if len(versions) == 0 {
		return nil, false
	}
	return versions, true
}

// PeerHTTPError preserves a non-2xx HTTP response from an MCP peer, including
// any decoded JSON-RPC error object or bounded plain-text snippet, instead of
// discarding the response body. Callers that hold credentials must supply a
// redact callback to ParsePeerHTTPErrorRedacted so secrets are stripped BEFORE
// truncation.
type PeerHTTPError struct {
	StatusCode  int
	JSONRPC     *JSONRPCError
	BodySnippet string
	RetryAfter  time.Duration
}

func (e *PeerHTTPError) Error() string {
	if e == nil {
		return "MCP HTTP error"
	}
	if e.JSONRPC != nil {
		return fmt.Sprintf("MCP HTTP %d (error %d: %s)", e.StatusCode, e.JSONRPC.Code, e.JSONRPC.Message)
	}
	if e.BodySnippet != "" {
		return fmt.Sprintf("MCP HTTP %d: %s", e.StatusCode, e.BodySnippet)
	}
	return fmt.Sprintf("MCP HTTP %d", e.StatusCode)
}

func (e *PeerHTTPError) Unwrap() error {
	if e == nil || e.JSONRPC == nil {
		return nil
	}
	return *e.JSONRPC
}

// Retryable reports whether this HTTP error represents a transient fault.
// Recognized modern JSON-RPC protocol errors (-32099..-32020) are never
// retryable regardless of HTTP status.
func (e *PeerHTTPError) Retryable() bool {
	if e == nil {
		return false
	}
	if e.JSONRPC != nil && e.JSONRPC.IsModernReservedCode() {
		return false
	}
	return e.StatusCode == http.StatusRequestTimeout ||
		e.StatusCode == http.StatusTooManyRequests ||
		(e.StatusCode >= http.StatusInternalServerError && e.StatusCode < 600)
}

// ParsePeerHTTPError reads a bounded prefix of a non-2xx HTTP response body and
// decodes any structured JSON-RPC error or sanitized text excerpt.
func ParsePeerHTTPError(resp *http.Response) *PeerHTTPError {
	return ParsePeerHTTPErrorRedacted(resp, nil)
}

// ParsePeerHTTPErrorRedacted is ParsePeerHTTPError with caller-supplied secret
// redaction applied to the full bounded body / JSON-RPC message BEFORE any
// truncation, so long or boundary-straddling secrets cannot leak a prefix.
func ParsePeerHTTPErrorRedacted(resp *http.Response, redact func(string) string) *PeerHTTPError {
	peerErr := &PeerHTTPError{}
	if resp == nil {
		return peerErr
	}
	peerErr.StatusCode = resp.StatusCode
	peerErr.RetryAfter = parseRetryAfterHeader(resp.Header.Get("Retry-After"))
	if resp.Body == nil {
		return peerErr
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxErrorBodyBytes))
	if err != nil || len(raw) == 0 {
		return peerErr
	}
	if rpcErr := decodePeerErrorEnvelope(resp.Header.Get("Content-Type"), raw, redact); rpcErr != nil {
		peerErr.JSONRPC = rpcErr
		return peerErr
	}
	bodyText := string(raw)
	if redact != nil {
		bodyText = redact(bodyText)
	}
	peerErr.BodySnippet = SanitizePeerText(bodyText, MaxErrorSnippetBytes)
	return peerErr
}

func parseRetryAfterHeader(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil && seconds > 0 {
		return DurationFromMillis(seconds * 1000)
	}
	if when, err := http.ParseTime(raw); err == nil {
		if delta := time.Until(when); delta > 0 {
			return delta
		}
	}
	return 0
}

func decodePeerErrorEnvelope(contentType string, raw []byte, redact func(string) string) *JSONRPCError {
	payload := raw
	if strings.Contains(strings.ToLower(contentType), sseMediaType) {
		extracted, err := readSSEResponse(bytes.NewReader(raw), MaxErrorBodyBytes)
		if err != nil {
			return nil
		}
		payload = extracted
	}
	var envelope struct {
		JSONRPC string `json:"jsonrpc"`
		Error   *struct {
			Code    *int64          `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return nil
	}
	if envelope.Error == nil || envelope.Error.Code == nil {
		return nil
	}
	rawMsg := envelope.Error.Message
	if redact != nil {
		rawMsg = redact(rawMsg)
	}
	message := SanitizePeerText(rawMsg, MaxErrorMessageBytes)
	if message == "" {
		message = "MCP error"
	}
	var data json.RawMessage
	if len(envelope.Error.Data) > 0 && int64(len(envelope.Error.Data)) <= MaxErrorBodyBytes {
		rawData := string(envelope.Error.Data)
		if redact == nil || redact(rawData) == rawData {
			data = append(json.RawMessage(nil), envelope.Error.Data...)
		}
	}
	return &JSONRPCError{
		Code:    *envelope.Error.Code,
		Message: message,
		Data:    data,
	}
}

// SanitizePeerText normalizes a peer-provided error string to valid, single-line
// UTF-8 within limit bytes with control characters replaced by spaces.
func SanitizePeerText(raw string, limit int) string {
	valid := strings.ToValidUTF8(raw, "\uFFFD")
	var b strings.Builder
	b.Grow(min(len(valid), limit))
	lastSpace := true
	for _, r := range valid {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
		if b.Len() >= limit {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if len(out) <= limit {
		return out
	}
	out = out[:limit]
	for !utf8.ValidString(out) {
		out = out[:len(out)-1]
	}
	return strings.TrimSpace(out)
}

// PrematureStreamClosureError reports that an SSE response stream ended before
// delivering a JSON-RPC response. SawEventID / SawRetryHint distinguish a
// legacy disconnect-polling closure (which Turing deliberately does not resume)
// from an ordinary stream interruption.
type PrematureStreamClosureError struct {
	SawEventID    bool
	SawRetryHint  bool
	EventsSkipped int
	Cause         error
}

func (e *PrematureStreamClosureError) Error() string {
	if e != nil && e.SawEventID {
		return "MCP event stream closed prematurely without a response (peer sent an event id; SSE resume is unsupported and remote outcome may be uncertain)"
	}
	return "MCP event stream closed prematurely without a response"
}

func (e *PrematureStreamClosureError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.Cause != nil && !errors.Is(e.Cause, io.EOF) {
		return []error{ErrPrematureStreamClosure, e.Cause}
	}
	return []error{ErrPrematureStreamClosure}
}

// TaskFailedError reports a remote MCP task that reached status="failed" with
// a JSON-RPC error object (distinct from a completed tool result with isError).
// It never carries the opaque taskId.
type TaskFailedError struct {
	RPCError JSONRPCError
}

func (e TaskFailedError) Error() string {
	return fmt.Sprintf("MCP remote task failed (%d): %s", e.RPCError.Code, e.RPCError.Message)
}

func (e TaskFailedError) Unwrap() error {
	return e.RPCError
}

// TaskCancelledError reports a remote MCP task that reached status="cancelled".
// It never carries the opaque taskId.
type TaskCancelledError struct {
	StatusMessage string
}

func (e TaskCancelledError) Error() string {
	if e.StatusMessage != "" {
		return "MCP remote task cancelled: " + e.StatusMessage
	}
	return "MCP remote task was cancelled"
}
