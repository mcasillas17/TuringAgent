package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	egress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

const (
	defaultMaxResponseBytes int64 = 1024 * 1024
	redactedSecretMarker          = "[redacted]"
)

type ClientOptions struct {
	Era mcpwire.ClientEra
}

type Client struct {
	endpoint         string
	token            string
	httpClient       *http.Client
	maxResponseBytes int64
	era              mcpwire.ClientEra
	mu               sync.Mutex
	nextID           int64
	toolParamHeaders map[string][]mcpwire.ParamHeaderBinding
	// connection is the lifecycle state — handshake completion, negotiated
	// revision, assigned session — shared with the orchestrator's registry
	// client so the ordering and session-loss rules exist in one place.
	connection mcpwire.Connection
}

// cancellationNotifyTimeout bounds the best-effort notifications/cancelled a
// cancelled call sends. It runs on a context detached from the caller's own,
// which is already cancelled by then, and is never allowed to keep the caller
// waiting for long.
const cancellationNotifyTimeout = 2 * time.Second

// clientImplementationVersion is this client's own version, sent as
// clientInfo.version in the handshake. It is Turing's implementation version,
// not the protocol revision.
const clientImplementationVersion = "1.0.0"

// idempotentMCPMethods may be replayed once after a lost session. tools/call
// is deliberately absent: a call whose delivery is ambiguous may already have
// executed and committed on the server, and repeating it automatically would
// risk performing the mutation twice while looking like recovery.
var idempotentMCPMethods = map[string]struct{}{
	"tools/list":                 {},
	mcpwire.MethodPing:           {},
	mcpwire.MethodServerDiscover: {},
}

type RetryableError interface {
	error
	Retryable() bool
}

type classifiedError struct {
	err       error
	retryable bool
}

func (e classifiedError) Error() string   { return e.err.Error() }
func (e classifiedError) Unwrap() error   { return e.err }
func (e classifiedError) Retryable() bool { return e.retryable }

type JSONRPCError = mcpwire.JSONRPCError

type ToolCallError struct {
	Result map[string]any
}

func (e ToolCallError) Error() string {
	message := "MCP tool call failed"
	content, ok := e.Result["content"].([]any)
	if !ok {
		return message
	}
	for _, item := range content {
		block, ok := item.(map[string]any)
		if !ok || block["type"] != "text" {
			continue
		}
		text, ok := block["text"].(string)
		if ok && strings.TrimSpace(text) != "" {
			return message + ": " + text
		}
	}
	return message
}

func Retryable(err error) bool {
	var classified RetryableError
	return errors.As(err, &classified) && classified.Retryable()
}

// NewClient builds a client for one endpoint. httpClient is required and a nil
// one is refused rather than defaulted: egress.NoRedirectClient would otherwise
// substitute http.DefaultClient, which has no timeouts, and the call would
// succeed with nothing saying so. The registry client refuses it for the same
// reason.
func NewClient(endpoint string, token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		panic("mcp: NewClient requires an http.Client")
	}
	// The redirect policy is applied here rather than at each construction site
	// so that no caller can build an MCP client that follows a peer-chosen
	// redirect. The bundled clients are built with http.DefaultClient, whose
	// CheckRedirect is nil — Go's follow-up-to-ten default — and a followed
	// redirect would replay the approval-bearing tools/call body to a URL the
	// peer picked. Copying the client leaves the caller's own value untouched.
	return newClient(endpoint, token, egress.NoRedirectClient(httpClient), ClientOptions{Era: mcpwire.ClientEraLegacy})
}

// NewClientWithOptions builds a client configured with explicit protocol-era
// options while enforcing the same nil-client and no-redirect invariants.
func NewClientWithOptions(endpoint string, token string, httpClient *http.Client, opts ClientOptions) *Client {
	if httpClient == nil {
		panic("mcp: NewClientWithOptions requires an http.Client")
	}
	return newClient(endpoint, token, egress.NoRedirectClient(httpClient), opts)
}

func newClient(endpoint string, token string, httpClient *http.Client, opts ClientOptions) *Client {
	era := opts.Era
	if era == "" {
		era = mcpwire.ClientEraLegacy
	}
	return &Client{
		endpoint:         endpoint,
		token:            token,
		httpClient:       httpClient,
		maxResponseBytes: defaultMaxResponseBytes,
		era:              era,
		nextID:           mcpwire.StartingRequestID(),
	}
}

func (c *Client) ListTools(ctx context.Context) (tools []map[string]any, err error) {
	defer func() {
		err = classifyListToolsError(err)
	}()

	tools, err = mcpwire.CollectTools(func(params map[string]any) (map[string]any, error) {
		return c.request(ctx, "tools/list", params)
	})
	if err != nil {
		return nil, err
	}
	bindings := make(map[string][]mcpwire.ParamHeaderBinding)
	for index, raw := range tools {
		if err := mcpwire.CheckToolExecutionSupport(raw, false); err != nil {
			return nil, nonRetryableError(fmt.Errorf("MCP tools/list tool %d: %w", index, err))
		}
		if name, ok := raw["name"].(string); ok && strings.TrimSpace(name) != "" {
			if schema, ok := raw["inputSchema"].(map[string]any); ok && schema != nil {
				if extracted := mcpwire.ExtractParamHeaderAnnotations(schema); len(extracted) > 0 {
					bindings[name] = extracted
				}
			}
		}
	}
	c.setToolParamHeaders(bindings)
	return tools, nil
}

// CallTool sends one MCP tools/call. tokens are the server-issued capabilities
// for this call, in order: the approval token (empty for a safe tool), then the
// provenance capability (empty for a server that is issued none). They are
// forwarded verbatim under _meta; the runtime never mints or edits one, and
// omitting _meta entirely when there is nothing to send keeps servers that
// reject unknown _meta keys working unchanged.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]any, tokens ...string) (map[string]any, error) {
	if args == nil {
		args = map[string]any{}
	}
	params := map[string]any{"name": name, "arguments": args}
	meta := map[string]any{}
	if len(tokens) > 0 && tokens[0] != "" {
		meta["approvalToken"] = tokens[0]
	}
	if len(tokens) > 1 && tokens[1] != "" {
		meta["provenanceToken"] = tokens[1]
	}
	if len(meta) > 0 {
		params["_meta"] = meta
	}
	result, err := c.request(ctx, "tools/call", params)
	if err != nil {
		return nil, err
	}
	if _, err := mcpwire.ClassifyToolResult(result, c.connection.Era(), false); err != nil {
		return nil, nonRetryableError(err)
	}
	if isError, ok := result["isError"].(bool); ok && isError {
		return nil, nonRetryableError(ToolCallError{Result: result})
	}
	return unwrapCallToolResult(result), nil
}

// unwrapCallToolResult reduces a conforming CallToolResult to the tool's own
// data.
//
// The result carries the payload twice: in `structuredContent`, and serialized
// into a sibling `content` text block for clients that read only unstructured
// content. Callers here want the structured form, and unwrapping it keeps every
// existing caller seeing exactly the map it saw before the bundled servers
// started answering in the protocol's own shape. A peer that sends no
// structuredContent is passed through untouched.
//
// Both client paths call this, and that is the point: a bundled tool and a
// third-party tool are the same kind of call to the model, so they must not
// disagree about the shape of the same protocol object. Handing one path the
// envelope would also spend the run's bounded tool-call summary on a duplicated,
// re-escaped copy of data the other path delivers once.
func unwrapCallToolResult(result map[string]any) map[string]any {
	// Non-empty only: a peer whose tool declares an output schema may send an
	// empty structured object beside a populated content block, and this helper
	// governs third-party peers as well as the bundled servers, so replacing the
	// result with {} would erase an answer the peer actually gave.
	if structured, ok := result["structuredContent"].(map[string]any); ok && len(structured) > 0 {
		return structured
	}
	if structured, present := result["structuredContent"]; present && structured != nil {
		if _, isMap := structured.(map[string]any); !isMap {
			return map[string]any{"structuredContent": structured}
		}
	}
	return result
}

// Ping performs the MCP liveness round trip. On legacy peers it sends `ping`;
// on modern 2026-07-28 peers, where `ping` was removed, it sends
// `server/discover`.
//
// It exists for the protocol surface CON-001 scopes, and its callers today are
// the conformance fixtures, which use it to show this client can ping a stock
// server. Nothing in production calls it: bundled-server liveness comes from the
// containers' own healthchecks, not from here. Said plainly so the method is not
// mistaken for a liveness mechanism the product depends on.
func (c *Client) Ping(ctx context.Context) error {
	if err := c.ensureInitialized(ctx); err != nil {
		return err
	}
	if c.connection.Era() == mcpwire.EraModern {
		_, err := c.request(ctx, mcpwire.MethodServerDiscover, map[string]any{})
		return err
	}
	_, err := c.request(ctx, mcpwire.MethodPing, map[string]any{})
	return err
}

// request runs one operation-phase call: it makes sure the connection has been
// initialized, then performs the round trip, recovering from a lost session
// exactly once and only for a method that is safe to replay.
func (c *Client) request(ctx context.Context, method string, params map[string]any) (map[string]any, error) {
	if err := c.ensureInitialized(ctx); err != nil {
		return nil, err
	}
	result, err := c.call(ctx, method, params)
	if err == nil || !errors.Is(err, mcpwire.ErrSessionLost) {
		return result, err
	}
	if _, replayable := idempotentMCPMethods[method]; !replayable {
		return nil, err
	}
	if err := c.ensureInitialized(ctx); err != nil {
		return nil, err
	}
	return c.call(ctx, method, params)
}

// ensureInitialized negotiates the protocol era once per connection: legacy
// mode performs the `initialize` request and `notifications/initialized`
// notification; dual mode probes modern `server/discover` first and falls back
// to the legacy handshake only for legacy peers.
//
// The ordering and the locking live in mcpwire.Connection, which both MCP
// clients share: the connection only becomes usable once negotiation has
// completed, so a concurrent caller cannot slip a tool call in between.
// A failure leaves it uninitialized and the next call retries negotiation;
// nothing is cached that a restarted or re-credentialed peer could be served
// from.
func (c *Client) ensureInitialized(ctx context.Context) error {
	legacyHandshake := func() (string, error) {
		result, err := c.call(ctx, mcpwire.MethodInitialize,
			mcpwire.InitializeParams("turing-agent-runtime", clientImplementationVersion))
		if err != nil {
			return "", err
		}
		version, err := mcpwire.NegotiatedVersion(result)
		if err != nil {
			return "", nonRetryableError(err)
		}
		return version, nil
	}
	announceLegacy := func() error {
		return c.notify(ctx, mcpwire.NotificationInitialized, map[string]any{})
	}

	// A handshake discarded because it raced a concurrent Invalidate is
	// transient: nothing was published, and the next caller runs a fresh one.
	// Classified at the source rather than at one consumer, so tools/list and
	// tools/call agree — unclassified it falls through to nonRetryableError and
	// fails the whole run's tool discovery permanently.
	var err error
	switch c.era {
	case "", mcpwire.ClientEraLegacy:
		err = c.connection.EnsureInitialized(ctx, legacyHandshake, announceLegacy)
	case mcpwire.ClientEraDual:
		err = c.connection.EnsureNegotiated(
			ctx,
			func() (mcpwire.ProtocolEra, string, error) {
				result, probeErr := c.callModernProbe(
					ctx,
					mcpwire.MethodServerDiscover,
					mcpwire.DiscoverParams("turing-agent-runtime", clientImplementationVersion, false),
				)
				if probeErr == nil {
					outcome, version, negErr := mcpwire.NegotiateDiscoverResult(result)
					if negErr != nil {
						return mcpwire.EraUnknown, "", nonRetryableError(negErr)
					}
					if outcome == mcpwire.DiscoverModern {
						return mcpwire.EraModern, version, nil
					}
				} else if !mcpwire.ShouldFallbackFromDiscoverError(probeErr) {
					return mcpwire.EraUnknown, "", probeErr
				}
				version, initErr := legacyHandshake()
				if initErr != nil {
					return mcpwire.EraUnknown, "", initErr
				}
				return mcpwire.EraLegacy, version, nil
			},
			announceLegacy,
		)
	default:
		return nonRetryableError(fmt.Errorf("unsupported MCP client era %q", c.era))
	}
	if errors.Is(err, mcpwire.ErrConnectionInvalidated) {
		return retryableError(err)
	}
	return err
}

// notify sends a JSON-RPC notification. A conforming server answers 202 with
// no body, so there is nothing to decode and no id to match.
func (c *Client) notify(ctx context.Context, method string, params map[string]any) error {
	payload, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	if err != nil {
		return nonRetryableError(err)
	}
	resp, err := c.send(ctx, payload)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.statusError(resp, c.redactionSecrets(params)...)
	}
	return nil
}

// send performs the HTTP POST that carries one JSON-RPC message, with the
// headers the Streamable HTTP transport requires: both accepted media types,
// the bearer credential, and — once negotiated — the protocol version and the
// server-assigned session.
func (c *Client) send(ctx context.Context, payload []byte) (*http.Response, error) {
	return c.sendWithHeaders(ctx, payload, nil)
}

func (c *Client) sendWithHeaders(ctx context.Context, payload []byte, applyHeaders func(*http.Request)) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nonRetryableError(err)
	}
	mcpwire.SetRequestHeaders(req, c.token, &c.connection)
	if applyHeaders != nil {
		applyHeaders(req)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctxErr := directContextError(ctx, err); ctxErr != nil {
			return nil, ctxErr
		}
		// A refused redirect is a deliberate security decision, not a transient
		// transport fault: the peer will redirect again on every attempt, so
		// reporting it retryable would tell a user to wait for something that
		// cannot change. Every other Do failure is genuinely worth retrying.
		var blocked *egress.RedirectBlockedError
		if errors.As(err, &blocked) {
			return nil, nonRetryableError(err)
		}
		return nil, retryableError(err)
	}
	return resp, nil
}

// statusError parses and classifies a non-2xx response, recognizing HTTP 404 on
// a sessioned legacy request as session loss and otherwise preserving the
// decoded peer error body with caller credentials redacted before truncation.
func (c *Client) statusError(resp *http.Response, secrets ...string) error {
	if mcpwire.SessionLost(resp) {
		c.connection.Invalidate()
		return classifiedError{err: mcpwire.ErrSessionLost}
	}
	redactor := newSecretRedactor(secrets)
	var redact func(string) string
	if redactor.active() {
		redact = redactor.redactString
	}
	peerErr := mcpwire.ParsePeerHTTPErrorRedacted(resp, redact)
	if redactor.active() {
		peerErr.BodySnippet = redactor.redactString(peerErr.BodySnippet)
		if peerErr.JSONRPC != nil {
			peerErr.JSONRPC.Message = redactor.redactString(peerErr.JSONRPC.Message)
			peerErr.JSONRPC.Data = redactor.redactRawJSON(peerErr.JSONRPC.Data)
		}
	}
	return classifiedError{err: peerErr, retryable: peerErr.Retryable()}
}

// call performs one JSON-RPC request/response round trip without any lifecycle
// handling of its own, so ensureInitialized can use it for the handshake
// itself without recursing.
func (c *Client) call(ctx context.Context, method string, params map[string]any) (map[string]any, error) {
	return c.callInternal(ctx, method, params, c.connection.Era() == mcpwire.EraModern)
}

// callModernProbe performs a modern 2026-07-28 probe request before the
// connection has been published as EraModern (used for server/discover).
func (c *Client) callModernProbe(ctx context.Context, method string, params map[string]any) (map[string]any, error) {
	return c.callInternal(ctx, method, params, true)
}

func (c *Client) callInternal(ctx context.Context, method string, params map[string]any, modern bool) (map[string]any, error) {
	id := c.nextRequestID()
	secrets := c.redactionSecrets(params)
	redactor := newSecretRedactor(secrets)

	wireParams := params
	var applyHeaders func(*http.Request)
	if modern {
		version := c.connection.Version()
		if version == "" {
			version = mcpwire.ModernProtocolVersion
		}
		wireParams = mcpwire.ModernRequestParams(
			params,
			version,
			"turing-agent-runtime",
			clientImplementationVersion,
			false,
		)
		var (
			headerName   string
			hasName      bool
			paramHeaders map[string]string
		)
		if method == mcpwire.MethodToolsCall {
			if toolName, ok := params["name"].(string); ok {
				headerName = toolName
				hasName = true
				if args, ok := params["arguments"].(map[string]any); ok {
					if bindings := c.toolParamHeadersFor(toolName); len(bindings) > 0 {
						paramHeaders = mcpwire.BuildParamHeaders(bindings, args)
					}
				}
			}
		}
		applyHeaders = func(req *http.Request) {
			mcpwire.SetModernRequestHeaders(req, version, method, headerName, hasName, paramHeaders)
		}
	}

	payload, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": wireParams})
	if err != nil {
		return nil, nonRetryableError(err)
	}
	resp, err := c.sendWithHeaders(ctx, payload, applyHeaders)
	if err != nil {
		if !modern && mcpwire.CancelledMidRequest(ctx, method) {
			go c.notifyCancelled(id, "the caller's context ended")
		}
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.statusError(resp, secrets...)
	}
	if resp.StatusCode == http.StatusAccepted {
		return nil, nonRetryableError(errors.New("MCP request was accepted without a response"))
	}
	message, err := mcpwire.ReadResponseMessage(resp.Header.Get("Content-Type"), resp.Body, c.maxResponseBytes)
	if err != nil {
		if ctxErr := directContextError(ctx, err); ctxErr != nil {
			// A peer that has already sent headers and is streaming its answer
			// fails here rather than at the POST.
			if !modern && mcpwire.CancelledMidRequest(ctx, method) {
				go c.notifyCancelled(id, "the caller's context ended")
			}
			return nil, ctxErr
		}
		return nil, nonRetryableError(err)
	}
	obj, err := decodeLimitedObject(bytes.NewReader(message), c.maxResponseBytes)
	if err != nil {
		return nil, err
	}
	if !modern {
		if session := resp.Header.Get(mcpwire.SessionHeader); session != "" && method == mcpwire.MethodInitialize {
			if !c.connection.AdoptSession(session) {
				return nil, nonRetryableError(mcpwire.ErrUnusableSessionID)
			}
		}
	}
	if version, ok := obj["jsonrpc"].(string); !ok || version != "2.0" {
		return nil, nonRetryableError(errors.New("MCP response jsonrpc must be \"2.0\""))
	}
	responseID, ok := obj["id"].(json.Number)
	if !ok {
		return nil, nonRetryableError(errors.New("MCP response id must be a request ID"))
	}
	responseIDValue, err := responseID.Int64()
	if err != nil || responseIDValue != id {
		return nil, nonRetryableError(fmt.Errorf("MCP response id does not match request ID %d", id))
	}
	result, hasResult := obj["result"]
	rawErr, hasError := obj["error"]
	if hasResult && hasError {
		return nil, nonRetryableError(errors.New("MCP response must not contain both result and error"))
	}
	if hasError {
		errorObj, ok := rawErr.(map[string]any)
		if !ok {
			return nil, nonRetryableError(errors.New("MCP error"))
		}
		codeNumber, ok := errorObj["code"].(json.Number)
		if !ok {
			return nil, nonRetryableError(errors.New("MCP error code must be an integer"))
		}
		code, err := codeNumber.Int64()
		if err != nil {
			return nil, nonRetryableError(errors.New("MCP error code must be an integer"))
		}
		message, ok := errorObj["message"].(string)
		if !ok || message == "" {
			return nil, nonRetryableError(errors.New("MCP error"))
		}
		message = redactor.redactString(message)
		var data json.RawMessage
		if rawData, present := errorObj["data"]; present && rawData != nil {
			data = redactor.encodeRedactedJSON(rawData)
		}
		rpcErr := JSONRPCError{Code: code, Message: message, Data: data}
		return nil, classifiedError{err: rpcErr, retryable: mcpwire.IsRetryableJSONRPCError(code)}
	}
	if !hasResult {
		return nil, nonRetryableError(errors.New("MCP response must contain result or error"))
	}
	resultObj, ok := result.(map[string]any)
	if !ok {
		return nil, nonRetryableError(errors.New("MCP response result must be an object"))
	}
	return resultObj, nil
}

// notifyCancelled tells the peer that an in-flight request has been abandoned.
//
// It is best effort, and call sites start it in its own goroutine. The caller's
// own context is already cancelled and a failure to deliver changes nothing it
// sees — but running it inline would hold the tool call open for the full
// timeout while the peer decides how slowly to answer, delaying the runner from
// recording the cancelled call's outcome and continuing the run. This client has
// no session to release, so nothing has to be ordered after it.
//
// Cancellation asks a server to stop working and free resources — it never
// asserts that a mutation the server already committed has been undone.
func (c *Client) notifyCancelled(requestID int64, reason string) {
	if !c.connection.Ready() || c.connection.Era() == mcpwire.EraModern {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(context.Background()), cancellationNotifyTimeout)
	defer cancel()
	_ = c.notify(ctx, mcpwire.NotificationCancelled, map[string]any{
		"requestId": requestID,
		"reason":    reason,
	})
}

func (c *Client) nextRequestID() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	return id
}

func (c *Client) setToolParamHeaders(bindings map[string][]mcpwire.ParamHeaderBinding) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.toolParamHeaders = bindings
}

func (c *Client) toolParamHeadersFor(toolName string) []mcpwire.ParamHeaderBinding {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.toolParamHeaders[toolName]
}

func (c *Client) redactionSecrets(params map[string]any) []string {
	var secrets []string
	if c.token != "" {
		secrets = append(secrets, c.token)
	}
	if meta, ok := params["_meta"].(map[string]any); ok {
		for _, key := range []string{"approvalToken", "provenanceToken"} {
			if value, ok := meta[key].(string); ok && value != "" {
				secrets = append(secrets, value)
			}
		}
	}
	return secrets
}

type secretRedactor struct {
	needles  []string
	replacer *strings.Replacer
}

func newSecretRedactor(secrets []string) secretRedactor {
	seen := make(map[string]struct{}, len(secrets)*4)
	add := func(value string) {
		if value != "" {
			seen[value] = struct{}{}
		}
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		add(secret)
		add(mcpwire.SanitizePeerText(secret, len(secret)*3))
		add(jsonEscapedInner(secret, false))
		add(jsonEscapedInner(secret, true))
	}
	if len(seen) == 0 {
		return secretRedactor{}
	}
	needles := make([]string, 0, len(seen))
	for needle := range seen {
		needles = append(needles, needle)
	}
	sort.Slice(needles, func(i, j int) bool {
		if len(needles[i]) != len(needles[j]) {
			return len(needles[i]) > len(needles[j])
		}
		return needles[i] < needles[j]
	})
	pairs := make([]string, 0, len(needles)*2)
	for _, needle := range needles {
		pairs = append(pairs, needle, redactedSecretMarker)
	}
	return secretRedactor{
		needles:  needles,
		replacer: strings.NewReplacer(pairs...),
	}
}

func (r secretRedactor) active() bool {
	return r.replacer != nil
}

func (r secretRedactor) redactString(s string) string {
	if !r.active() || s == "" {
		return s
	}
	return r.replacer.Replace(s)
}

func (r secretRedactor) containsAny(s string) bool {
	if !r.active() || s == "" {
		return false
	}
	for _, needle := range r.needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func (r secretRedactor) redactRawJSON(raw json.RawMessage) json.RawMessage {
	if !r.active() || len(raw) == 0 {
		return raw
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil
	}
	return r.encodeRedactedJSON(decoded)
}

func (r secretRedactor) encodeRedactedJSON(value any) json.RawMessage {
	if value == nil {
		return nil
	}
	if r.active() {
		value = r.redactJSONValue(value)
	}
	encoded, err := json.Marshal(value)
	if err != nil || int64(len(encoded)) > mcpwire.MaxErrorBodyBytes {
		return nil
	}
	if r.containsAny(string(encoded)) {
		return nil
	}
	return json.RawMessage(encoded)
}

func (r secretRedactor) redactJSONValue(value any) any {
	switch typed := value.(type) {
	case string:
		return r.redactString(typed)
	case json.Number:
		if r.containsAny(typed.String()) {
			return redactedSecretMarker
		}
		return typed
	case bool:
		if r.containsAny(strconv.FormatBool(typed)) {
			return redactedSecretMarker
		}
		return typed
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = r.redactJSONValue(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, v := range typed {
			out[r.redactString(k)] = r.redactJSONValue(v)
		}
		return out
	default:
		return typed
	}
}

func jsonEscapedInner(value string, escapeHTML bool) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(escapeHTML)
	if err := enc.Encode(value); err != nil {
		return ""
	}
	encoded := strings.TrimSuffix(buf.String(), "\n")
	if len(encoded) < 2 {
		return ""
	}
	return encoded[1 : len(encoded)-1]
}

func decodeLimitedObject(reader io.Reader, maxBytes int64) (map[string]any, error) {
	limited := io.LimitReader(reader, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, retryableError(err)
	}
	if int64(len(data)) > maxBytes {
		return nil, nonRetryableError(errors.New("MCP response too large"))
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	obj, err := safejson.DecodeObject(decoder)
	if err != nil {
		return nil, nonRetryableError(err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = errors.New("MCP response contains multiple JSON values")
		}
		return nil, nonRetryableError(fmt.Errorf("MCP response contains trailing data: %w", err))
	}
	return obj, nil
}

func classifyListToolsError(err error) error {
	if err == nil {
		return nil
	}
	// Background, deliberately: this runs deferred, where the caller's context
	// is out of scope, and the question here is only what the *error* is, not
	// whether the caller has since gone away. directContextError checks the
	// context first and then falls back to errors.Is, so a Background context
	// selects exactly that fallback. Every call site that does have the
	// caller's context passes it.
	if direct := directContextError(context.Background(), err); direct != nil {
		return direct
	}
	var classified RetryableError
	if errors.As(err, &classified) {
		return err
	}
	return nonRetryableError(err)
}

func directContextError(ctx context.Context, err error) error {
	if ctx != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	default:
		return nil
	}
}

func retryableError(err error) error {
	return classifiedError{err: err, retryable: true}
}

func nonRetryableError(err error) error {
	return classifiedError{err: err}
}
