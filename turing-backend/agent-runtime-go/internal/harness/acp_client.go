package harness

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	acpClientName           = "turing-agent-runtime"
	acpClientVersion        = "1.0.0"
	defaultACPSetupTimeout  = 30 * time.Second
	acpCancelNotifyTimeout  = 2 * time.Second
	maxHTTPACPResponseBytes = DefaultMaxLineBytes
	maxHTTPErrorReadBytes   = 64 * 1024
)

// ClientOptions configures runtime dependencies shared across ACP and CLI
// harness adapters.
type ClientOptions struct {
	HTTPClient          *http.Client
	LookupIP            egress.LookupIP
	LookPath            LookPathFunc
	EnvLookup           EnvLookup
	GracePeriod         time.Duration
	PostExitDrain       time.Duration
	MaxLineBytes        int
	MaxTotalOutputBytes int64
	MaxStderrBytes      int
	SetupTimeout        time.Duration
}

// ACPClient is an outbound Agent Client Protocol (ACP) JSON-RPC 2.0 client
// supporting both stdio subprocesses (TransportACPStdio) and HTTP/SSE bridges
// (TransportHTTPACP).
type ACPClient struct {
	opts ClientOptions
}

var _ Executor = (*ACPClient)(nil)

// NewACPClient builds an outbound ACP client with optional overrides.
func NewACPClient(opts ClientOptions) *ACPClient {
	return &ACPClient{opts: opts}
}

type acpRPCMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *acpRPCError    `json:"error,omitempty"`
}

type acpRPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

type acpRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type acpRPCNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type acpRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *acpRPCError    `json:"error,omitempty"`
}

// Execute runs one ACP session turn over TransportACPStdio or TransportHTTPACP.
func (c *ACPClient) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	return c.executeWithOverrides(ctx, profile, req, nil, nil)
}

func (c *ACPClient) executeWithOverrides(
	ctx context.Context,
	profile Profile,
	req RunRequest,
	extraArgs []string,
	envOverrides map[string]string,
) (<-chan RunEvent, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	mode, err := NormalizeGovernanceMode(req.GovernanceMode)
	if err != nil {
		return nil, err
	}
	if mode == GovernanceTuringMCPOnly && !profile.SupportsTuringMCPOnly {
		return nil, fmt.Errorf("profile %q does not support %s governance mode", profile.ProfileID, GovernanceTuringMCPOnly)
	}
	req.GovernanceMode = mode

	switch profile.Transport {
	case TransportACPStdio:
		return c.executeStdio(ctx, profile, req, extraArgs, envOverrides)
	case TransportHTTPACP:
		return c.executeHTTP(ctx, profile, req)
	default:
		return nil, fmt.Errorf("ACPClient does not support transport %q", profile.Transport)
	}
}

func (c *ACPClient) executeStdio(
	ctx context.Context,
	profile Profile,
	req RunRequest,
	extraArgs []string,
	envOverrides map[string]string,
) (<-chan RunEvent, error) {
	resolvedCmd, err := profile.ResolveCommand(c.opts.LookPath)
	if err != nil {
		return nil, err
	}
	workDir := profile.WorkDir
	var cleanupWorkDir func()
	if workDir != "" {
		if err := ValidateWorkDir(workDir); err != nil {
			return nil, err
		}
	} else {
		workDir, cleanupWorkDir, err = NewEphemeralDir("turing-acp-work")
		if err != nil {
			return nil, err
		}
	}

	env, envSecrets, err := BuildScrubbedEnv(profile, c.opts.EnvLookup, envOverrides)
	if err != nil {
		if cleanupWorkDir != nil {
			cleanupWorkDir()
		}
		return nil, err
	}
	redactor := buildRunRedactor(req, envSecrets)

	runTimeout := req.EffectiveTimeout(profile)
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)

	var activeSessionMu sync.Mutex
	var activeSessionID string
	var procRef atomic.Pointer[ManagedProcess]

	sendCancelNotification := func() {
		activeSessionMu.Lock()
		sid := activeSessionID
		activeSessionMu.Unlock()
		proc := procRef.Load()
		if sid == "" || proc == nil {
			return
		}
		_ = writeACPLine(proc, acpRPCNotification{
			JSONRPC: "2.0",
			Method:  "session/cancel",
			Params:  map[string]any{"sessionId": sid},
		})
	}

	args := make([]string, 0, len(profile.FixedArgs)+len(extraArgs))
	args = append(args, profile.FixedArgs...)
	args = append(args, extraArgs...)

	proc, err := StartProcess(runCtx, ProcessConfig{
		Command:             resolvedCmd,
		Args:                args,
		Dir:                 workDir,
		Env:                 env,
		GracePeriod:         c.opts.GracePeriod,
		PostExitDrain:       c.opts.PostExitDrain,
		MaxLineBytes:        c.opts.MaxLineBytes,
		MaxTotalOutputBytes: c.opts.MaxTotalOutputBytes,
		MaxStderrBytes:      c.opts.MaxStderrBytes,
		OnCancel:            sendCancelNotification,
	})
	if err != nil {
		cancelRun()
		if cleanupWorkDir != nil {
			cleanupWorkDir()
		}
		return nil, errors.New(redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes))
	}
	procRef.Store(proc)

	setupTimeout := c.opts.SetupTimeout
	if setupTimeout <= 0 {
		setupTimeout = defaultACPSetupTimeout
	}

	out := make(chan RunEvent, 32)
	emitter := newEventEmitter(ctx, out)
	go func() {
		defer close(out)
		defer cancelRun()
		if cleanupWorkDir != nil {
			defer cleanupWorkDir()
		}
		defer func() {
			proc.CloseStdin()
			select {
			case <-proc.Done():
			case <-time.After(100 * time.Millisecond):
				proc.Terminate()
			}
			_ = proc.Wait()
		}()

		var reqSeq atomic.Int64
		state := &acpTurnState{}

		replyFn := func(resp acpRPCResponse) error {
			return writeACPLine(proc, resp)
		}

		// Bound initialize + session setup with SetupTimeout so a hung handshake
		// cannot stall for the entire run timeout.
		setupDone := make(chan struct{})
		var setupTimedOut atomic.Bool
		go func() {
			timer := time.NewTimer(setupTimeout)
			defer timer.Stop()
			select {
			case <-setupDone:
			case <-runCtx.Done():
			case <-timer.C:
				setupTimedOut.Store(true)
				proc.Terminate()
			}
		}()

		stopSetupTimer := func() {
			select {
			case <-setupDone:
			default:
				close(setupDone)
			}
		}
		defer stopSetupTimer()

		// 1. initialize (suppress any pre-turn session/update notifications)
		initID := reqSeq.Add(1)
		if err := writeACPLine(proc, acpRPCRequest{
			JSONRPC: "2.0",
			ID:      initID,
			Method:  "initialize",
			Params:  acpInitializeParams(),
		}); err != nil {
			emitProcessFailure(emitter, runCtx, proc, redactor, ErrCodeProtocolError, fmt.Sprintf("write initialize: %v", err), false)
			return
		}
		initResult, rpcErr, readErr := c.readStdioUntilResponse(runCtx, proc, initID, req, state, emitter, redactor, replyFn, false)
		if setupTimedOut.Load() {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: ErrCodeTimeout, Message: "ACP initialize timed out", Retryable: true})
			return
		}
		if readErr != nil {
			emitReadError(emitter, runCtx, proc, redactor, readErr)
			return
		}
		if rpcErr != nil {
			emitACPRPCError(emitter, redactor, rpcErr)
			return
		}
		if capErrCode, capErrMsg := validateACPCapabilities(initResult, req); capErrCode != "" {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: capErrCode, Message: capErrMsg})
			return
		}

		// 2. session/new or session/load (suppress replayed history updates!)
		sessReqID := reqSeq.Add(1)
		method, params := acpSessionOpenRequest(req, workDir)
		if err := writeACPLine(proc, acpRPCRequest{
			JSONRPC: "2.0",
			ID:      sessReqID,
			Method:  method,
			Params:  params,
		}); err != nil {
			emitProcessFailure(emitter, runCtx, proc, redactor, ErrCodeProtocolError, fmt.Sprintf("write %s: %v", method, err), false)
			return
		}
		sessResult, rpcErr, readErr := c.readStdioUntilResponse(runCtx, proc, sessReqID, req, state, emitter, redactor, replyFn, false)
		stopSetupTimer()
		if setupTimedOut.Load() {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: ErrCodeTimeout, Message: fmt.Sprintf("ACP %s timed out", method), Retryable: true})
			return
		}
		if readErr != nil {
			emitReadError(emitter, runCtx, proc, redactor, readErr)
			return
		}
		if rpcErr != nil {
			emitACPRPCError(emitter, redactor, rpcErr)
			return
		}
		sessionID := extractACPSessionID(sessResult, req.ExternalSessionID)
		if sessionID == "" {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeProtocolError,
				Message: "ACP harness returned empty sessionId",
			})
			return
		}
		activeSessionMu.Lock()
		activeSessionID = sessionID
		activeSessionMu.Unlock()
		state.externalSessionID = sessionID
		emitter.Emit(runCtx, RunEvent{
			Type:              EventTypeStatus,
			ExternalSessionID: sessionID,
			Message:           "acp session ready",
		})

		// 3. session/prompt (live updates enabled)
		promptID := reqSeq.Add(1)
		if err := writeACPLine(proc, acpRPCRequest{
			JSONRPC: "2.0",
			ID:      promptID,
			Method:  "session/prompt",
			Params:  acpPromptParams(sessionID, profile, req),
		}); err != nil {
			emitProcessFailure(emitter, runCtx, proc, redactor, ErrCodeProtocolError, fmt.Sprintf("write session/prompt: %v", err), false)
			return
		}
		promptResult, rpcErr, readErr := c.readStdioUntilResponse(runCtx, proc, promptID, req, state, emitter, redactor, replyFn, true)
		if readErr != nil {
			emitReadError(emitter, runCtx, proc, redactor, readErr)
			return
		}
		if rpcErr != nil {
			emitACPRPCError(emitter, redactor, rpcErr)
			return
		}
		emitACPCompletion(emitter, redactor, promptResult, state)
	}()

	return out, nil
}

func (c *ACPClient) readStdioUntilResponse(
	ctx context.Context,
	proc *ManagedProcess,
	targetID int64,
	req RunRequest,
	state *acpTurnState,
	emitter *eventEmitter,
	redactor *SecretRedactor,
	reply func(acpRPCResponse) error,
	emitUpdates bool,
) (json.RawMessage, *acpRPCError, error) {
	for {
		line, err := proc.ReadLine()
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			result, rpcErr, matched, parseErr := c.handleIncomingACPMessage(ctx, trimmed, targetID, req, state, emitter, redactor, reply, emitUpdates)
			if parseErr != nil {
				return nil, nil, parseErr
			}
			if matched {
				return result, rpcErr, nil
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, nil, io.ErrUnexpectedEOF
			}
			return nil, nil, err
		}
	}
}

func (c *ACPClient) executeHTTP(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	endpoint, err := egress.ParseKeyedEndpoint(profile.EndpointURL)
	if err != nil {
		return nil, err
	}
	// Never transmit a loopback Turing MCP bearer token to a remote HTTPS host
	// that cannot even dial loopback.
	if endpoint.Class == egress.EndpointHTTPS && req.TuringMCPBridge != nil {
		return nil, errors.New("cannot attach loopback Turing MCP bridge credentials to a remote HTTPS ACP endpoint")
	}

	var authToken string
	var extraSecrets []string
	if profile.EndpointAuthEnvVar != "" {
		lookup := c.opts.EnvLookup
		if lookup == nil {
			lookup = OSEnvLookup
		}
		if val, ok := lookup(profile.EndpointAuthEnvVar); ok && strings.TrimSpace(val) != "" {
			authToken = strings.TrimSpace(val)
			extraSecrets = append(extraSecrets, authToken)
		}
	}
	redactor := buildRunRedactor(req, extraSecrets)

	httpClient, closeIdle := c.buildHTTPClient(endpoint)
	runTimeout := req.EffectiveTimeout(profile)
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)

	workDir := profile.WorkDir
	if workDir == "" {
		workDir = os.TempDir()
	}

	out := make(chan RunEvent, 32)
	emitter := newEventEmitter(ctx, out)
	go func() {
		defer close(out)
		defer cancelRun()
		if closeIdle != nil {
			defer closeIdle()
		}

		var reqSeq atomic.Int64
		state := &acpTurnState{}

		setupTimeout := c.opts.SetupTimeout
		if setupTimeout <= 0 {
			setupTimeout = defaultACPSetupTimeout
		}

		// Best-effort session/cancel on cancellation once sessionID is known.
		var sessionIDMu sync.Mutex
		var activeSessionID string
		cancelDone := make(chan struct{})
		defer close(cancelDone)
		go func() {
			select {
			case <-cancelDone:
				return
			case <-runCtx.Done():
				sessionIDMu.Lock()
				sid := activeSessionID
				sessionIDMu.Unlock()
				if sid == "" {
					return
				}
				c.sendHTTPCancel(endpoint.Canonical, httpClient, authToken, sid)
			}
		}()

		replyHTTP := func(resp acpRPCResponse) error {
			rCtx, rCancel := context.WithTimeout(runCtx, setupTimeout)
			defer rCancel()
			_, _, err := c.doHTTPJSONRPC(rCtx, httpClient, endpoint.Canonical, authToken, resp, true, redactor)
			return err
		}

		// 1. initialize
		initCtx, initCancel := context.WithTimeout(runCtx, setupTimeout)
		initID := reqSeq.Add(1)
		initMsg, initStatus, err := c.doHTTPJSONRPC(initCtx, httpClient, endpoint.Canonical, authToken, acpRPCRequest{
			JSONRPC: "2.0",
			ID:      initID,
			Method:  "initialize",
			Params:  acpInitializeParams(),
		}, false, redactor)
		initCancel()
		if err != nil {
			emitHTTPTransportError(emitter, runCtx, redactor, err, initStatus)
			return
		}
		if initMsg.Error != nil {
			emitACPRPCError(emitter, redactor, initMsg.Error)
			return
		}
		if capErrCode, capErrMsg := validateACPCapabilities(initMsg.Result, req); capErrCode != "" {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: capErrCode, Message: capErrMsg})
			return
		}

		// 2. session/new or session/load (replayed history updates are ignored)
		sessCtx, sessCancel := context.WithTimeout(runCtx, setupTimeout)
		sessID := reqSeq.Add(1)
		method, params := acpSessionOpenRequest(req, workDir)
		sessMsg, sessStatus, err := c.doHTTPJSONRPC(sessCtx, httpClient, endpoint.Canonical, authToken, acpRPCRequest{
			JSONRPC: "2.0",
			ID:      sessID,
			Method:  method,
			Params:  params,
		}, false, redactor)
		sessCancel()
		if err != nil {
			emitHTTPTransportError(emitter, runCtx, redactor, err, sessStatus)
			return
		}
		if sessMsg.Error != nil {
			emitACPRPCError(emitter, redactor, sessMsg.Error)
			return
		}
		sessionID := extractACPSessionID(sessMsg.Result, req.ExternalSessionID)
		if sessionID == "" {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeProtocolError,
				Message: "HTTP ACP harness returned empty sessionId",
			})
			return
		}
		sessionIDMu.Lock()
		activeSessionID = sessionID
		sessionIDMu.Unlock()
		state.externalSessionID = sessionID
		emitter.Emit(runCtx, RunEvent{
			Type:              EventTypeStatus,
			ExternalSessionID: sessionID,
			Message:           "acp session ready",
		})

		// 3. session/prompt (supports both application/json and text/event-stream)
		promptID := reqSeq.Add(1)
		payload, err := json.Marshal(acpRPCRequest{
			JSONRPC: "2.0",
			ID:      promptID,
			Method:  "session/prompt",
			Params:  acpPromptParams(sessionID, profile, req),
		})
		if err != nil {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: ErrCodeProtocolError, Message: "marshal session/prompt failed"})
			return
		}

		httpReq, err := http.NewRequestWithContext(runCtx, http.MethodPost, endpoint.Canonical, bytes.NewReader(payload))
		if err != nil {
			emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: ErrCodeProtocolError, Message: redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes)})
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Accept", "text/event-stream, application/json")
		applyBearerAuthHeader(httpReq, authToken)

		resp, err := httpClient.Do(httpReq)
		if err != nil {
			emitHTTPTransportError(emitter, runCtx, redactor, err, 0)
			return
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			snippet := readRedactedErrorSnippet(resp.Body, redactor)
			emitHTTPStatusError(emitter, redactor, resp.StatusCode, snippet)
			return
		}

		contentType := strings.ToLower(resp.Header.Get("Content-Type"))
		if strings.Contains(contentType, "text/event-stream") {
			c.consumeHTTPACPSSE(runCtx, resp.Body, promptID, req, state, emitter, redactor, replyHTTP)
			return
		}

		// Direct JSON response (single object or JSON-RPC batch array).
		maxResp := c.opts.MaxLineBytes
		if maxResp <= 0 {
			maxResp = maxHTTPACPResponseBytes
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxResp)+1))
		if err != nil {
			emitHTTPTransportError(emitter, runCtx, redactor, err, resp.StatusCode)
			return
		}
		if len(body) > maxResp {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeOutputLimitExceeded,
				Message: fmt.Sprintf("HTTP ACP response exceeds %d-byte limit", maxResp),
			})
			return
		}
		trimmed := bytes.TrimSpace(body)
		if len(trimmed) == 0 {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodePrematureEOF,
				Message: "HTTP ACP endpoint returned empty response body",
			})
			return
		}
		var messages []json.RawMessage
		if trimmed[0] == '[' {
			if err := json.Unmarshal(trimmed, &messages); err != nil {
				emitter.EmitTerminal(RunEvent{Type: EventTypeError, Code: ErrCodeProtocolError, Message: "malformed JSON-RPC batch from HTTP ACP endpoint"})
				return
			}
		} else {
			messages = []json.RawMessage{trimmed}
		}
		for _, raw := range messages {
			result, rpcErr, matched, parseErr := c.handleIncomingACPMessage(runCtx, raw, promptID, req, state, emitter, redactor, replyHTTP, true)
			if parseErr != nil {
				emitter.EmitTerminal(RunEvent{
					Type:    EventTypeError,
					Code:    ErrCodeProtocolError,
					Message: redactor.RedactAndTruncate(parseErr.Error(), MaxErrorMessageBytes),
				})
				return
			}
			if matched {
				if rpcErr != nil {
					emitACPRPCError(emitter, redactor, rpcErr)
					return
				}
				emitACPCompletion(emitter, redactor, result, state)
				return
			}
		}
		emitter.EmitTerminal(RunEvent{
			Type:    EventTypeError,
			Code:    ErrCodePrematureEOF,
			Message: "HTTP ACP endpoint returned no final session/prompt response",
		})
	}()

	return out, nil
}

func (c *ACPClient) consumeHTTPACPSSE(
	ctx context.Context,
	body io.Reader,
	promptID int64,
	req RunRequest,
	state *acpTurnState,
	emitter *eventEmitter,
	redactor *SecretRedactor,
	reply func(acpRPCResponse) error,
) {
	maxEvent := c.opts.MaxLineBytes
	if maxEvent <= 0 {
		maxEvent = maxHTTPACPResponseBytes
	}
	maxTotal := c.opts.MaxTotalOutputBytes
	if maxTotal <= 0 {
		maxTotal = DefaultMaxTotalOutputSize
	}

	limited := &countingReader{r: body, limit: maxTotal}
	scanner := newBoundedSSEScanner(limited, maxEvent)
	for {
		data, ok, err := scanner.Next()
		if err != nil {
			if ctx.Err() != nil {
				emitContextError(emitter, ctx)
				return
			}
			code := ErrCodeProtocolError
			if errors.Is(err, ErrLineTooLong) || errors.Is(err, ErrOutputLimitExceeded) {
				code = ErrCodeOutputLimitExceeded
			}
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    code,
				Message: redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes),
			})
			return
		}
		if !ok {
			if ctx.Err() != nil {
				emitContextError(emitter, ctx)
				return
			}
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodePrematureEOF,
				Message: "HTTP ACP SSE stream ended before session/prompt completed",
			})
			return
		}
		trimmed := strings.TrimSpace(data)
		if trimmed == "" || trimmed == "[DONE]" {
			continue
		}
		result, rpcErr, matched, parseErr := c.handleIncomingACPMessage(ctx, []byte(trimmed), promptID, req, state, emitter, redactor, reply, true)
		if parseErr != nil {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeProtocolError,
				Message: redactor.RedactAndTruncate(parseErr.Error(), MaxErrorMessageBytes),
			})
			return
		}
		if matched {
			if rpcErr != nil {
				emitACPRPCError(emitter, redactor, rpcErr)
				return
			}
			emitACPCompletion(emitter, redactor, result, state)
			return
		}
	}
}

func (c *ACPClient) doHTTPJSONRPC(
	ctx context.Context,
	httpClient *http.Client,
	endpointURL string,
	authToken string,
	bodyObj any,
	expectNoResponse bool,
	redactor *SecretRedactor,
) (acpRPCMessage, int, error) {
	payload, err := json.Marshal(bodyObj)
	if err != nil {
		return acpRPCMessage{}, 0, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(payload))
	if err != nil {
		return acpRPCMessage{}, 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	applyBearerAuthHeader(httpReq, authToken)

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return acpRPCMessage{}, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := readRedactedErrorSnippet(resp.Body, redactor)
		return acpRPCMessage{}, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, snippet)
	}
	if expectNoResponse || resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusAccepted {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return acpRPCMessage{}, resp.StatusCode, nil
	}
	maxResp := c.opts.MaxLineBytes
	if maxResp <= 0 {
		maxResp = maxHTTPACPResponseBytes
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxResp)+1))
	if err != nil {
		return acpRPCMessage{}, resp.StatusCode, err
	}
	if len(raw) > maxResp {
		return acpRPCMessage{}, resp.StatusCode, ErrOutputLimitExceeded
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return acpRPCMessage{}, resp.StatusCode, nil
	}
	// Handle both single JSON-RPC object and JSON-RPC batch (e.g. session/load
	// returning replayed notifications alongside the final load response).
	if trimmed[0] == '[' {
		var batch []acpRPCMessage
		if err := json.Unmarshal(trimmed, &batch); err != nil {
			return acpRPCMessage{}, resp.StatusCode, fmt.Errorf("invalid JSON-RPC batch response: %w", err)
		}
		for _, item := range batch {
			if strings.TrimSpace(item.Method) == "" && (len(bytes.TrimSpace(item.ID)) > 0 || item.Error != nil) {
				return item, resp.StatusCode, nil
			}
		}
		return acpRPCMessage{}, resp.StatusCode, errors.New("JSON-RPC batch contained no response object")
	}
	var msg acpRPCMessage
	if err := json.Unmarshal(trimmed, &msg); err != nil {
		return acpRPCMessage{}, resp.StatusCode, fmt.Errorf("invalid JSON-RPC response: %w", err)
	}
	return msg, resp.StatusCode, nil
}

func (c *ACPClient) sendHTTPCancel(endpointURL string, httpClient *http.Client, authToken, sessionID string) {
	cancelCtx, cancel := context.WithTimeout(context.Background(), acpCancelNotifyTimeout)
	defer cancel()
	_, _, _ = c.doHTTPJSONRPC(cancelCtx, httpClient, endpointURL, authToken, acpRPCNotification{
		JSONRPC: "2.0",
		Method:  "session/cancel",
		Params:  map[string]any{"sessionId": sessionID},
	}, true, nil)
}

func (c *ACPClient) buildHTTPClient(endpoint egress.Endpoint) (*http.Client, func()) {
	if c.opts.HTTPClient != nil {
		return egress.NoRedirectClient(c.opts.HTTPClient), nil
	}
	lookup := c.opts.LookupIP
	if lookup == nil {
		lookup = net.DefaultResolver.LookupIPAddr
	}
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy:               nil, // Refuse ambient HTTP_PROXY SSRF bypasses.
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     30 * time.Second,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if endpoint.Class == egress.EndpointHTTPS {
				resolved, err := egress.ResolvePublicAddress(ctx, addr, lookup)
				if err != nil {
					return nil, err
				}
				return dialer.DialContext(ctx, network, resolved)
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
	return egress.NoRedirectClient(&http.Client{Transport: transport}), transport.CloseIdleConnections
}

type acpTurnState struct {
	externalSessionID string
	usage             *llm.TokenUsage
}

func (c *ACPClient) handleIncomingACPMessage(
	ctx context.Context,
	raw []byte,
	targetID int64,
	req RunRequest,
	state *acpTurnState,
	emitter *eventEmitter,
	redactor *SecretRedactor,
	reply func(acpRPCResponse) error,
	emitUpdates bool,
) (result json.RawMessage, rpcErr *acpRPCError, matched bool, err error) {
	var msg acpRPCMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, nil, false, fmt.Errorf("malformed ACP JSON-RPC message: %w", err)
	}
	if msg.JSONRPC != "2.0" {
		return nil, nil, false, fmt.Errorf("invalid ACP jsonrpc version %q", msg.JSONRPC)
	}

	hasID := len(bytes.TrimSpace(msg.ID)) > 0 && string(bytes.TrimSpace(msg.ID)) != "null"

	// Response to one of our outgoing requests.
	if strings.TrimSpace(msg.Method) == "" {
		if !hasID {
			if msg.Error != nil {
				return nil, msg.Error, true, nil
			}
			return nil, nil, false, errors.New("ACP JSON-RPC message missing method and id")
		}
		var numericID int64
		if err := json.Unmarshal(msg.ID, &numericID); err == nil && numericID == targetID {
			return msg.Result, msg.Error, true, nil
		}
		return nil, nil, false, nil
	}

	// Notification from harness (no id).
	if !hasID {
		if emitUpdates && msg.Method == "session/update" {
			handleACPSessionUpdate(ctx, msg.Params, state, emitter, redactor)
		}
		return nil, nil, false, nil
	}

	// Bidirectional reverse request from harness (both method and id present).
	switch msg.Method {
	case "session/request_permission":
		resp, statusEv := handleACPPermissionRequest(ctx, msg.ID, msg.Params, req, redactor)
		if emitUpdates && statusEv != nil {
			emitter.Emit(ctx, *statusEv)
		}
		if err := reply(resp); err != nil {
			return nil, nil, false, fmt.Errorf("reply to session/request_permission: %w", err)
		}
	default:
		// Fail closed on all non-permission reverse host requests (fs/*, terminal/*, etc.).
		if emitUpdates {
			emitter.Emit(ctx, RunEvent{
				Type:    EventTypeStatus,
				Code:    "reverse_rpc_denied",
				Message: fmt.Sprintf("refused reverse ACP method %q under Turing governance policy", msg.Method),
			})
		}
		if err := reply(acpRPCResponse{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Error: &acpRPCError{
				Code:    -32601,
				Message: fmt.Sprintf("method %q is disabled by Turing governance policy", msg.Method),
			},
		}); err != nil {
			return nil, nil, false, fmt.Errorf("reply to reverse ACP request %q: %w", msg.Method, err)
		}
	}
	return nil, nil, false, nil
}

func validateACPCapabilities(initResult json.RawMessage, req RunRequest) (string, string) {
	if len(bytes.TrimSpace(initResult)) == 0 {
		return ErrCodeProtocolError, "ACP initialize returned empty result"
	}
	var body struct {
		ProtocolVersion   json.RawMessage `json:"protocolVersion"`
		AgentCapabilities struct {
			LoadSession     bool `json:"loadSession"`
			MCPCapabilities struct {
				HTTP bool `json:"http"`
			} `json:"mcpCapabilities"`
		} `json:"agentCapabilities"`
	}
	if err := json.Unmarshal(initResult, &body); err != nil {
		return ErrCodeProtocolError, "ACP initialize returned malformed result"
	}
	if len(bytes.TrimSpace(body.ProtocolVersion)) > 0 {
		var numericVersion int
		if err := json.Unmarshal(body.ProtocolVersion, &numericVersion); err == nil && numericVersion != 1 {
			return ErrCodeProtocolError, fmt.Sprintf("unsupported ACP protocolVersion %d (expected 1)", numericVersion)
		}
	}
	// Per ACP v1, missing loadSession defaults to false; clients MUST NOT send
	// session/load unless loadSession is explicitly advertised as true.
	if !req.EphemeralSession && strings.TrimSpace(req.ExternalSessionID) != "" {
		if !body.AgentCapabilities.LoadSession {
			return ErrCodeProtocolError, "ACP harness does not advertise loadSession capability for session resume"
		}
	}
	// Per ACP v1, missing mcpCapabilities.http defaults to false; fail closed
	// rather than silently dropping Turing's MCP bridge.
	if req.TuringMCPBridge != nil {
		if !body.AgentCapabilities.MCPCapabilities.HTTP {
			return ErrCodeGovernanceViolation, "ACP harness does not advertise mcpCapabilities.http required for Turing MCP bridge"
		}
	}
	return "", ""
}

func handleACPPermissionRequest(
	ctx context.Context,
	rawID json.RawMessage,
	rawParams json.RawMessage,
	req RunRequest,
	redactor *SecretRedactor,
) (acpRPCResponse, *RunEvent) {
	var params struct {
		SessionID string `json:"sessionId"`
		ToolCall  struct {
			ToolCallID string          `json:"toolCallId"`
			Title      string          `json:"title"`
			Kind       string          `json:"kind"`
			RawInput   json.RawMessage `json:"rawInput"`
			Meta       struct {
				MCPServer string `json:"mcpServer"`
				Server    string `json:"serverName"`
				ToolName  string `json:"toolName"`
				Turing    struct {
					ServerName string `json:"serverName"`
					ToolName   string `json:"toolName"`
				} `json:"turing"`
			} `json:"_meta"`
		} `json:"toolCall"`
		Options []struct {
			OptionID string `json:"optionId"`
			Name     string `json:"name"`
			Kind     string `json:"kind"`
		} `json:"options"`
		Meta struct {
			MCPServer  string `json:"mcpServer"`
			ServerName string `json:"serverName"`
			ToolName   string `json:"toolName"`
		} `json:"_meta"`
	}

	_ = json.Unmarshal(rawParams, &params)

	metaToolName := firstNonEmpty(
		params.ToolCall.Meta.Turing.ToolName,
		params.ToolCall.Meta.ToolName,
		params.Meta.ToolName,
	)
	displayToolName := firstNonEmpty(metaToolName, params.ToolCall.Title)
	mcpServer := firstNonEmpty(
		params.ToolCall.Meta.MCPServer,
		params.ToolCall.Meta.Server,
		params.ToolCall.Meta.Turing.ServerName,
		params.Meta.MCPServer,
		params.Meta.ServerName,
	)

	options := make([]PermissionOption, 0, len(params.Options))
	for _, opt := range params.Options {
		options = append(options, PermissionOption{
			OptionID: opt.OptionID,
			Name:     opt.Name,
			Kind:     opt.Kind,
		})
	}

	isTuringMCP := isAllowedTuringMCPPermission(req.TuringMCPBridge, mcpServer, params.ToolCall.Kind, metaToolName, params.ToolCall.Title)

	permReq := PermissionRequest{
		RequestID:   strings.Trim(string(bytes.TrimSpace(rawID)), `"`),
		SessionID:   params.SessionID,
		ToolCallID:  params.ToolCall.ToolCallID,
		ToolName:    displayToolName,
		ToolKind:    params.ToolCall.Kind,
		MCPServer:   mcpServer,
		RawInput:    redactor.RedactAndTruncate(string(params.ToolCall.RawInput), MaxToolSummaryBytes),
		Options:     options,
		IsTuringMCP: isTuringMCP,
	}

	var allow bool
	var chosenOption string
	var reason string

	switch req.GovernanceMode {
	case GovernanceTuringMCPOnly:
		if !isTuringMCP {
			allow = false
			reason = "denied non-Turing host permission request under turing_mcp_only governance"
		} else if optID := findAllowOnceOption(options); optID != "" {
			allow = true
			chosenOption = optID
			reason = "allowed Turing MCP tool dispatch (Turing MCP endpoint enforces approval)"
		} else {
			allow = false
			reason = "denied permission request fail-closed: no allow_once option offered"
		}
	case GovernanceHarnessManagedDisclosed:
		if req.PermissionHandler == nil {
			allow = false
			reason = "denied permission request fail-closed: no permission handler configured"
		} else {
			decision, err := req.PermissionHandler(ctx, permReq)
			if err != nil || !decision.Allow {
				allow = false
				if decision.Reason != "" {
					reason = redactor.RedactAndTruncate(decision.Reason, MaxErrorMessageBytes)
				} else {
					reason = "denied by permission handler"
				}
			} else {
				optID := decision.OptionID
				if optID == "" {
					optID = findAllowOnceOption(options)
				}
				if optID == "" {
					allow = false
					reason = "denied permission request fail-closed: handler allowed without a valid optionId"
				} else {
					allow = true
					chosenOption = optID
					reason = "allowed by permission handler"
				}
			}
		}
	default:
		allow = false
		reason = "denied permission request fail-closed"
	}

	var outcome map[string]any
	if allow {
		outcome = map[string]any{
			"outcome":  "selected",
			"optionId": chosenOption,
		}
	} else if rejectOpt := findRejectOption(options); rejectOpt != "" {
		outcome = map[string]any{
			"outcome":  "selected",
			"optionId": rejectOpt,
		}
	} else {
		outcome = map[string]any{
			"outcome": "cancelled",
		}
	}

	code := "permission_denied"
	if allow {
		code = "permission_allowed"
	}
	statusEv := &RunEvent{
		Type:       EventTypeStatus,
		ToolCallID: permReq.ToolCallID,
		ToolName:   permReq.ToolName,
		Code:       code,
		Message:    reason,
	}

	return acpRPCResponse{
		JSONRPC: "2.0",
		ID:      rawID,
		Result: map[string]any{
			"outcome": outcome,
		},
	}, statusEv
}

// isAllowedTuringMCPPermission positively verifies that a reverse permission
// request targets the configured Turing MCP server using structured metadata —
// NEVER trusting agent-authored toolCall.title alone — and unconditionally
// refuses native host mutating/execution kinds (execute, edit, delete, move).
func isAllowedTuringMCPPermission(bridge *MCPBridgeConfig, mcpServer, toolKind, metaToolName, title string) bool {
	if bridge == nil {
		return false
	}
	// Never auto-approve native host shell/file mutation kinds.
	switch strings.ToLower(strings.TrimSpace(toolKind)) {
	case "execute", "edit", "delete", "move":
		return false
	}
	// Structured server metadata is mandatory; title alone can be spoofed by
	// an untrusted prompt/model.
	expectedServer := bridge.NormalizedServerName()
	if mcpServer == "" || mcpServer != expectedServer {
		return false
	}

	candidateTool := firstNonEmpty(metaToolName, title)
	if candidateTool == "" {
		return false
	}
	resolvedTool := candidateTool
	mcpPrefix := "mcp__" + expectedServer + "__"
	if strings.HasPrefix(resolvedTool, mcpPrefix) {
		resolvedTool = strings.TrimPrefix(resolvedTool, mcpPrefix)
	} else if strings.HasPrefix(resolvedTool, expectedServer+"/") {
		resolvedTool = strings.TrimPrefix(resolvedTool, expectedServer+"/")
	}

	if len(bridge.AllowedTools) == 0 {
		return true
	}
	return slices.Contains(bridge.AllowedTools, resolvedTool) ||
		slices.Contains(bridge.AllowedTools, candidateTool)
}

// findAllowOnceOption strictly matches an allow_once option and NEVER upgrades
// a one-time approval into allow_always.
func findAllowOnceOption(options []PermissionOption) string {
	for _, opt := range options {
		if strings.EqualFold(opt.Kind, "allow_once") || strings.EqualFold(opt.OptionID, "allow_once") {
			return opt.OptionID
		}
	}
	return ""
}

func findRejectOption(options []PermissionOption) string {
	for _, want := range []string{"reject_once", "reject", "deny"} {
		for _, opt := range options {
			if strings.EqualFold(opt.Kind, want) || strings.EqualFold(opt.OptionID, want) {
				return opt.OptionID
			}
		}
	}
	for _, want := range []string{"reject", "deny"} {
		for _, opt := range options {
			if strings.Contains(strings.ToLower(opt.Kind), want) || strings.Contains(strings.ToLower(opt.OptionID), want) {
				return opt.OptionID
			}
		}
	}
	return ""
}

func handleACPSessionUpdate(
	ctx context.Context,
	rawParams json.RawMessage,
	state *acpTurnState,
	emitter *eventEmitter,
	redactor *SecretRedactor,
) {
	var envelope struct {
		SessionID string          `json:"sessionId"`
		Update    json.RawMessage `json:"update"`
	}
	if err := json.Unmarshal(rawParams, &envelope); err != nil {
		return
	}
	updateRaw := envelope.Update
	if len(bytes.TrimSpace(updateRaw)) == 0 {
		updateRaw = rawParams
	}

	var update struct {
		SessionUpdate string          `json:"sessionUpdate"`
		Type          string          `json:"type"`
		Content       json.RawMessage `json:"content"`
		Text          string          `json:"text"`
		ToolCallID    string          `json:"toolCallId"`
		Title         string          `json:"title"`
		ToolName      string          `json:"toolName"`
		Status        string          `json:"status"`
		RawInput      json.RawMessage `json:"rawInput"`
		RawOutput     json.RawMessage `json:"rawOutput"`
		Usage         json.RawMessage `json:"usage"`
		InputTokens   *int64          `json:"inputTokens"`
		OutputTokens  *int64          `json:"outputTokens"`
		Meta          struct {
			Turing struct {
				ToolName string `json:"toolName"`
			} `json:"turing"`
		} `json:"_meta"`
	}
	if err := json.Unmarshal(updateRaw, &update); err != nil {
		return
	}

	kind := update.SessionUpdate
	if kind == "" {
		kind = update.Type
	}
	toolName := firstNonEmpty(update.Meta.Turing.ToolName, update.ToolName, update.Title)

	switch kind {
	case "agent_message_chunk":
		text := extractACPContentText(update.Content, update.Text)
		if text != "" {
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeDelta,
				Text:              text,
				ExternalSessionID: state.externalSessionID,
			})
		}
	case "tool_call":
		argsJSON := ""
		if len(bytes.TrimSpace(update.RawInput)) > 0 {
			argsJSON = redactor.RedactAndTruncate(extractJSONOrString(update.RawInput), MaxToolSummaryBytes)
		}
		emitter.Emit(ctx, RunEvent{
			Type:              EventTypeToolStart,
			ToolCallID:        update.ToolCallID,
			ToolName:          toolName,
			ToolArgsJSON:      argsJSON,
			ExternalSessionID: state.externalSessionID,
		})
	case "tool_call_update":
		status := strings.ToLower(strings.TrimSpace(update.Status))
		summary := firstNonEmptyExact(
			extractJSONOrString(update.RawOutput),
			extractACPContentText(update.Content, update.Text),
		)
		summary = redactor.RedactAndTruncate(summary, MaxToolSummaryBytes)
		switch status {
		case "completed", "failed", "error", "denied", "cancelled":
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeToolResult,
				ToolCallID:        update.ToolCallID,
				ToolName:          toolName,
				ToolResultSummary: summary,
				Code:              status,
				ExternalSessionID: state.externalSessionID,
			})
		default:
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeStatus,
				ToolCallID:        update.ToolCallID,
				ToolName:          toolName,
				Code:              status,
				Message:           summary,
				ExternalSessionID: state.externalSessionID,
			})
		}
	case "usage", "usage_update":
		if u := parseReportedUsage(update.Usage); u.Reported() {
			state.usage = u
		} else if u := parseReportedUsage(updateRaw); u.Reported() {
			state.usage = u
		} else if update.InputTokens != nil || update.OutputTokens != nil {
			state.usage = &llm.TokenUsage{
				InputTokens:  update.InputTokens,
				OutputTokens: update.OutputTokens,
			}
		}
	default:
		if kind != "" {
			emitter.Emit(ctx, RunEvent{
				Type:              EventTypeStatus,
				Code:              kind,
				Message:           redactor.RedactAndTruncate(extractACPContentText(update.Content, update.Text), MaxErrorMessageBytes),
				ExternalSessionID: state.externalSessionID,
			})
		}
	}
}

func acpInitializeParams() map[string]any {
	return map[string]any{
		"protocolVersion": 1,
		"clientInfo": map[string]any{
			"name":    acpClientName,
			"version": acpClientVersion,
		},
		"clientCapabilities": map[string]any{
			"fs": map[string]any{
				"readTextFile":  false,
				"writeTextFile": false,
			},
			"terminal": false,
		},
	}
}

func acpSessionOpenRequest(req RunRequest, workDir string) (string, map[string]any) {
	mcpServers := make([]map[string]any, 0, 1)
	if req.TuringMCPBridge != nil {
		mcpServers = append(mcpServers, map[string]any{
			"name": req.TuringMCPBridge.NormalizedServerName(),
			"type": "http",
			"url":  req.TuringMCPBridge.EndpointURL,
			"headers": []map[string]string{
				{
					"name":  "Authorization",
					"value": "Bearer " + req.TuringMCPBridge.BearerToken,
				},
			},
		})
	}
	params := map[string]any{
		"cwd":        workDir,
		"mcpServers": mcpServers,
	}
	if !req.EphemeralSession && strings.TrimSpace(req.ExternalSessionID) != "" {
		params["sessionId"] = strings.TrimSpace(req.ExternalSessionID)
		return "session/load", params
	}
	return "session/new", params
}

func acpPromptParams(sessionID string, profile Profile, req RunRequest) map[string]any {
	params := map[string]any{
		"sessionId": sessionID,
		"prompt": []map[string]any{
			{
				"type": "text",
				"text": buildCompositePrompt(req),
			},
		},
	}
	if model := req.EffectiveModel(profile); model != "" {
		// Pass model via ACP-standard _meta so strict ACP peers do not reject
		// unknown top-level session/prompt fields.
		params["_meta"] = map[string]any{
			"turing": map[string]any{
				"model": model,
			},
		}
	}
	return params
}

func extractACPSessionID(rawResult json.RawMessage, fallback string) string {
	var body struct {
		SessionID string `json:"sessionId"`
		Session   string `json:"session_id"`
	}
	_ = json.Unmarshal(rawResult, &body)
	return firstNonEmpty(body.SessionID, body.Session, fallback)
}

func emitACPCompletion(emitter *eventEmitter, redactor *SecretRedactor, rawResult json.RawMessage, state *acpTurnState) {
	var body struct {
		StopReason string          `json:"stopReason"`
		StopSnake  string          `json:"stop_reason"`
		ErrorCode  string          `json:"errorCode"`
		Message    string          `json:"message"`
		Usage      json.RawMessage `json:"usage"`
	}
	_ = json.Unmarshal(rawResult, &body)

	stopReason := firstNonEmpty(body.StopReason, body.StopSnake, "end_turn")
	if u := parseReportedUsage(body.Usage); u.Reported() {
		state.usage = u
	}

	switch strings.ToLower(stopReason) {
	case "cancelled", "canceled":
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeError,
			Code:              ErrCodeCancelled,
			Message:           redactor.RedactAndTruncate(firstNonEmpty(body.Message, "harness turn cancelled"), MaxErrorMessageBytes),
			ExternalSessionID: state.externalSessionID,
		})
	case "error", "failed":
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeError,
			Code:              firstNonEmpty(body.ErrorCode, ErrCodeProtocolError),
			Message:           redactor.RedactAndTruncate(firstNonEmpty(body.Message, "harness returned error stopReason"), MaxErrorMessageBytes),
			ExternalSessionID: state.externalSessionID,
		})
	default:
		emitter.EmitTerminal(RunEvent{
			Type:              EventTypeCompleted,
			FinishReason:      stopReason,
			ExternalSessionID: state.externalSessionID,
			Usage:             state.usage,
		})
	}
}

func writeACPLine(proc *ManagedProcess, msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return proc.WriteStdin(data)
}

// extractACPContentText extracts text from plain strings, single ACP content
// objects, arrays of text blocks, and ACP v1 nested tool content wrappers
// ({"type":"content","content":{"type":"text","text":"..."}}) without trimming
// whitespace.
func extractACPContentText(raw json.RawMessage, fallback string) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return fallback
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
	}
	if trimmed[0] == '{' {
		var obj struct {
			Type    string          `json:"type"`
			Text    string          `json:"text"`
			Content json.RawMessage `json:"content"`
		}
		if err := json.Unmarshal(trimmed, &obj); err == nil {
			if obj.Text != "" {
				return obj.Text
			}
			if len(bytes.TrimSpace(obj.Content)) > 0 {
				if inner := extractACPContentText(obj.Content, ""); inner != "" {
					return inner
				}
			}
		}
	}
	if trimmed[0] == '[' {
		var blocks []struct {
			Type    string          `json:"type"`
			Text    string          `json:"text"`
			Content json.RawMessage `json:"content"`
		}
		if err := json.Unmarshal(trimmed, &blocks); err == nil {
			var b strings.Builder
			for _, blk := range blocks {
				if blk.Text != "" {
					b.WriteString(blk.Text)
				} else if len(bytes.TrimSpace(blk.Content)) > 0 {
					b.WriteString(extractACPContentText(blk.Content, ""))
				}
			}
			if b.Len() > 0 {
				return b.String()
			}
		}
	}
	return fallback
}

func extractJSONOrString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return ""
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
	}
	return string(trimmed)
}

// parseReportedUsage extracts ONLY explicitly reported token counts from a
// JSON usage object. Missing fields stay nil; counts are never estimated.
func parseReportedUsage(raw json.RawMessage) *llm.TokenUsage {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var u struct {
		InputTokens              *int64 `json:"input_tokens"`
		InputTokensCamel         *int64 `json:"inputTokens"`
		PromptTokens             *int64 `json:"prompt_tokens"`
		OutputTokens             *int64 `json:"output_tokens"`
		OutputTokensCamel        *int64 `json:"outputTokens"`
		CompletionTokens         *int64 `json:"completion_tokens"`
		CacheReadInputTokens     *int64 `json:"cache_read_input_tokens"`
		CacheReadTokens          *int64 `json:"cache_read_tokens"`
		CacheReadTokensCamel     *int64 `json:"cacheReadTokens"`
		CachedInputTokens        *int64 `json:"cached_input_tokens"`
		CacheCreationInputTokens *int64 `json:"cache_creation_input_tokens"`
		CacheCreationTokens      *int64 `json:"cache_creation_tokens"`
		CacheCreationTokensCamel *int64 `json:"cacheCreationTokens"`
	}
	if err := json.Unmarshal(raw, &u); err != nil {
		return nil
	}
	usage := &llm.TokenUsage{
		InputTokens:         firstNonNilInt64(u.InputTokens, u.InputTokensCamel, u.PromptTokens),
		OutputTokens:        firstNonNilInt64(u.OutputTokens, u.OutputTokensCamel, u.CompletionTokens),
		CacheReadTokens:     firstNonNilInt64(u.CacheReadInputTokens, u.CacheReadTokens, u.CacheReadTokensCamel, u.CachedInputTokens),
		CacheCreationTokens: firstNonNilInt64(u.CacheCreationInputTokens, u.CacheCreationTokens, u.CacheCreationTokensCamel),
	}
	if !usage.Reported() {
		return nil
	}
	return usage
}

func firstNonNilInt64(vals ...*int64) *int64 {
	for _, v := range vals {
		if v != nil {
			val := *v
			return &val
		}
	}
	return nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func buildRunRedactor(req RunRequest, envSecrets []string) *SecretRedactor {
	secrets := make([]string, 0, len(envSecrets)+len(req.ExtraSecrets)+1)
	secrets = append(secrets, envSecrets...)
	secrets = append(secrets, req.ExtraSecrets...)
	if req.TuringMCPBridge != nil && req.TuringMCPBridge.BearerToken != "" {
		secrets = append(secrets, req.TuringMCPBridge.BearerToken)
	}
	return NewSecretRedactor(secrets...)
}

func applyBearerAuthHeader(req *http.Request, token string) {
	if token == "" {
		return
	}
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		req.Header.Set("Authorization", token)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
}

// readRedactedErrorSnippet reads up to 64 KiB and redacts secrets BEFORE
// truncating to MaxErrorMessageBytes so secrets straddling the truncation
// boundary can never leave an unredacted prefix behind.
func readRedactedErrorSnippet(r io.Reader, redactor *SecretRedactor) string {
	data, _ := io.ReadAll(io.LimitReader(r, maxHTTPErrorReadBytes))
	text := strings.TrimSpace(string(data))
	if redactor != nil {
		return redactor.RedactAndTruncate(text, MaxErrorMessageBytes)
	}
	return truncateUTF8(text, MaxErrorMessageBytes)
}

func emitACPRPCError(emitter *eventEmitter, redactor *SecretRedactor, rpcErr *acpRPCError) {
	code := ErrCodeProtocolError
	retryable := false
	switch rpcErr.Code {
	case -32000, -32001, -32003:
		// ACP v1 -32000 = AUTH_REQUIRED; -32001 / -32003 = unauthenticated/permission denied.
		code = ErrCodeAuthFailed
	case -32009:
		// Session busy / transient contention.
		code = ErrCodeUnavailable
		retryable = true
	}
	msg := redactor.RedactAndTruncate(fmt.Sprintf("ACP RPC error (%d): %s", rpcErr.Code, rpcErr.Message), MaxErrorMessageBytes)
	emitter.EmitTerminal(RunEvent{
		Type:      EventTypeError,
		Code:      code,
		Message:   msg,
		Retryable: retryable,
	})
}

func emitContextError(emitter *eventEmitter, ctx context.Context) {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		emitter.EmitTerminal(RunEvent{
			Type:      EventTypeError,
			Code:      ErrCodeTimeout,
			Message:   "harness execution timed out",
			Retryable: true,
		})
		return
	}
	emitter.EmitTerminal(RunEvent{
		Type:    EventTypeError,
		Code:    ErrCodeCancelled,
		Message: "harness execution cancelled",
	})
}

func emitReadError(emitter *eventEmitter, ctx context.Context, proc *ManagedProcess, redactor *SecretRedactor, err error) {
	if ctx.Err() != nil {
		emitContextError(emitter, ctx)
		return
	}
	switch {
	case errors.Is(err, ErrLineTooLong), errors.Is(err, ErrOutputLimitExceeded):
		emitter.EmitTerminal(RunEvent{
			Type:    EventTypeError,
			Code:    ErrCodeOutputLimitExceeded,
			Message: redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes),
		})
	case errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, io.EOF):
		exit := proc.Wait()
		detail := "harness process closed stdout before completing turn"
		if exit.Stderr != "" {
			detail += ": " + exit.Stderr
		}
		code := ErrCodePrematureEOF
		if exit.ExitCode != 0 && exit.Stderr != "" {
			code = ErrCodeProcessFailed
		}
		emitter.EmitTerminal(RunEvent{
			Type:    EventTypeError,
			Code:    code,
			Message: redactor.RedactAndTruncate(detail, MaxErrorMessageBytes),
		})
	default:
		emitProcessFailure(emitter, ctx, proc, redactor, ErrCodeProtocolError, err.Error(), false)
	}
}

func emitProcessFailure(emitter *eventEmitter, ctx context.Context, proc *ManagedProcess, redactor *SecretRedactor, code, msg string, retryable bool) {
	if ctx.Err() != nil {
		emitContextError(emitter, ctx)
		return
	}
	stderr := ""
	if proc != nil {
		stderr = strings.TrimSpace(proc.Stderr())
	}
	full := msg
	if stderr != "" {
		full = full + " (stderr: " + stderr + ")"
	}
	emitter.EmitTerminal(RunEvent{
		Type:      EventTypeError,
		Code:      code,
		Message:   redactor.RedactAndTruncate(full, MaxErrorMessageBytes),
		Retryable: retryable,
	})
}

func emitHTTPTransportError(emitter *eventEmitter, ctx context.Context, redactor *SecretRedactor, err error, statusCode int) {
	if ctx.Err() != nil {
		emitContextError(emitter, ctx)
		return
	}
	if statusCode > 0 {
		emitHTTPStatusError(emitter, redactor, statusCode, err.Error())
		return
	}
	err = egress.RedactRedirectError(err)
	code := ErrCodeUnavailable
	retryable := true
	var redirectErr *egress.RedirectBlockedError
	if errors.As(err, &redirectErr) || errors.Is(err, egress.ErrNonPublicAddress) {
		code = ErrCodeGovernanceViolation
		retryable = false
	} else if errors.Is(err, ErrOutputLimitExceeded) {
		code = ErrCodeOutputLimitExceeded
		retryable = false
	}
	emitter.EmitTerminal(RunEvent{
		Type:      EventTypeError,
		Code:      code,
		Message:   redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes),
		Retryable: retryable,
	})
}

func emitHTTPStatusError(emitter *eventEmitter, redactor *SecretRedactor, statusCode int, bodySnippet string) {
	code := ErrCodeProtocolError
	retryable := false
	switch {
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		code = ErrCodeAuthFailed
	case statusCode == http.StatusRequestTimeout || statusCode == http.StatusTooManyRequests || (statusCode >= 500 && statusCode < 600):
		code = ErrCodeUnavailable
		retryable = true
	}
	msg := fmt.Sprintf("HTTP ACP status %d", statusCode)
	if bodySnippet != "" {
		msg += ": " + bodySnippet
	}
	emitter.EmitTerminal(RunEvent{
		Type:      EventTypeError,
		Code:      code,
		Message:   redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
		Retryable: retryable,
	})
}

type countingReader struct {
	r     io.Reader
	read  int64
	limit int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	if c.read >= c.limit {
		return 0, ErrOutputLimitExceeded
	}
	remaining := c.limit - c.read
	if int64(len(p)) > remaining+1 {
		p = p[:remaining+1]
	}
	n, err := c.r.Read(p)
	c.read += int64(n)
	if c.read > c.limit {
		return 0, ErrOutputLimitExceeded
	}
	return n, err
}

type boundedSSEScanner struct {
	reader   *bufio.Reader
	maxEvent int
	first    bool
}

func newBoundedSSEScanner(r io.Reader, maxEvent int) *boundedSSEScanner {
	return &boundedSSEScanner{
		reader:   bufio.NewReaderSize(r, 64*1024),
		maxEvent: maxEvent,
		first:    true,
	}
}

func (s *boundedSSEScanner) Next() (string, bool, error) {
	var dataLines []string
	dataBytes := 0
	for {
		lineBytes, err := readBoundedSSELine(s.reader, s.maxEvent)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", false, err
		}
		if len(lineBytes) == 0 && errors.Is(err, io.EOF) {
			if len(dataLines) > 0 {
				return strings.Join(dataLines, "\n"), true, nil
			}
			return "", false, nil
		}
		line := strings.TrimRight(string(lineBytes), "\r\n")
		if s.first {
			line = strings.TrimPrefix(line, "\uFEFF")
			s.first = false
		}
		if line == "" {
			if len(dataLines) > 0 {
				return strings.Join(dataLines, "\n"), true, nil
			}
			if errors.Is(err, io.EOF) {
				return "", false, nil
			}
			continue
		}
		if !strings.HasPrefix(line, ":") {
			field, val, found := strings.Cut(line, ":")
			if !found {
				val = ""
			}
			val = strings.TrimPrefix(val, " ")
			if field == "data" {
				add := len(val)
				if len(dataLines) > 0 {
					add++
				}
				if dataBytes+add > s.maxEvent {
					return "", false, ErrLineTooLong
				}
				dataLines = append(dataLines, val)
				dataBytes += add
			}
		}
		if errors.Is(err, io.EOF) {
			if len(dataLines) > 0 {
				return strings.Join(dataLines, "\n"), true, nil
			}
			return "", false, nil
		}
	}
}

func readBoundedSSELine(r *bufio.Reader, limit int) ([]byte, error) {
	var line []byte
	for {
		chunk, err := r.ReadSlice('\n')
		if len(line)+len(chunk) > limit {
			return nil, ErrLineTooLong
		}
		line = append(line, chunk...)
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return line, err
	}
}
