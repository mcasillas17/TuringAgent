package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	acpAdapterName      = "turing-acp"
	acpAdapterVersion   = "0.1.0"
	maxJSONRPCLineBytes = 2 << 20 // 2 MiB
	defaultRPCTimeout   = 15 * time.Second
	maxLoadHistoryPages = 200
	loadHistoryPageSize = 100
	maxAttentionPages   = 20
)

// JSON-RPC 2.0 & Turing ACP error codes.
const (
	codeParseError           = -32700
	codeInvalidRequest       = -32600
	codeMethodNotFound       = -32601
	codeInvalidParams        = -32602
	codeInternalError        = -32603
	codeBackendError         = -32000
	codeUnauthenticated      = -32001
	codeBackendUnavailable   = -32002
	codePermissionDenied     = -32003
	codeNotFound             = -32004
	codeFailedPrecondition   = -32005
	codeAlreadyExists        = -32006
	codeSessionBusy          = -32009
	codeRemoteEgressRequired = -32010
)

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcServerRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type rpcNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type activeTurn struct {
	runID           string
	sentToBackend   bool
	cancelRequested bool
	cancelSent      bool
	cancelIdemKey   string
	cancel          context.CancelFunc
}

type pendingPermission struct {
	approvalID  string
	argsHash    string
	previewHash string
}

type sessionFollower struct {
	cancel  context.CancelFunc
	seenSeq int64
}

// Adapter speaks newline-delimited JSON-RPC 2.0 (ACP-001) over stdio and
// translates requests onto Turing's authenticated public gRPC API.
type Adapter struct {
	backend Backend
	in      io.Reader
	out     io.Writer

	writeMu sync.Mutex

	turnsMu sync.Mutex
	turns   map[string]*activeTurn

	permsMu sync.Mutex
	perms   map[string]pendingPermission
	permSeq atomic.Int64

	followMu  sync.Mutex
	followers map[string]*sessionFollower

	wg sync.WaitGroup
}

// NewAdapter builds an ACP stdio adapter around backend.
func NewAdapter(backend Backend, in io.Reader, out io.Writer) *Adapter {
	return &Adapter{
		backend:   backend,
		in:        in,
		out:       out,
		turns:     make(map[string]*activeTurn),
		perms:     make(map[string]pendingPermission),
		followers: make(map[string]*sessionFollower),
	}
}

// Serve reads newline-delimited JSON-RPC messages until stdin closes (EOF) or
// ctx is cancelled. Closing stdin tears down only local stream subscriptions
// and never calls CancelRun, preserving durable orchestrator runs.
func (a *Adapter) Serve(ctx context.Context) error {
	serveCtx, cancelServe := context.WithCancel(ctx)
	defer func() {
		cancelServe()
		a.cancelLocalStreams()
		a.wg.Wait()
	}()

	reader := bufio.NewReaderSize(a.in, 64*1024)
	for {
		line, tooLong, err := readBoundedLine(reader, maxJSONRPCLineBytes)
		if tooLong {
			a.sendError(json.RawMessage("null"), &rpcError{
				Code:    codeInvalidRequest,
				Message: fmt.Sprintf("request exceeds %d-byte limit", maxJSONRPCLineBytes),
			})
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			continue
		}
		if err != nil && len(line) == 0 {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			a.dispatchLine(serveCtx, trimmed)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func readBoundedLine(r *bufio.Reader, limit int) (line []byte, tooLong bool, err error) {
	for {
		chunk, readErr := r.ReadSlice('\n')
		if errors.Is(readErr, bufio.ErrBufferFull) {
			if len(line)+len(chunk) > limit {
				// Drain the remainder of the oversized line cleanly.
				for errors.Is(readErr, bufio.ErrBufferFull) {
					_, readErr = r.ReadSlice('\n')
				}
				return nil, true, readErr
			}
			line = append(line, chunk...)
			continue
		}
		if len(line)+len(chunk) > limit {
			return nil, true, readErr
		}
		line = append(line, chunk...)
		return line, false, readErr
	}
}

func (a *Adapter) cancelLocalStreams() {
	a.turnsMu.Lock()
	for _, turn := range a.turns {
		if turn.cancel != nil {
			turn.cancel()
		}
	}
	a.turnsMu.Unlock()

	a.followMu.Lock()
	for _, follower := range a.followers {
		if follower.cancel != nil {
			follower.cancel()
		}
	}
	a.followMu.Unlock()
}

func (a *Adapter) dispatchLine(ctx context.Context, raw []byte) {
	var msg rpcMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		a.sendError(json.RawMessage("null"), &rpcError{Code: codeParseError, Message: "invalid JSON"})
		return
	}
	if msg.JSONRPC != "2.0" {
		id := msg.ID
		if len(id) == 0 {
			id = json.RawMessage("null")
		}
		a.sendError(id, &rpcError{Code: codeInvalidRequest, Message: "jsonrpc must be 2.0"})
		return
	}
	// Client response to an agent-initiated JSON-RPC request (such as
	// session/request_permission).
	if strings.TrimSpace(msg.Method) == "" {
		if len(bytes.TrimSpace(msg.ID)) == 0 {
			a.sendError(json.RawMessage("null"), &rpcError{Code: codeInvalidRequest, Message: "method is required"})
			return
		}
		a.handleClientResponse(ctx, msg.ID, msg.Result, msg.Error)
		return
	}

	isNotification := len(bytes.TrimSpace(msg.ID)) == 0
	if msg.Method == "session/prompt" {
		if isNotification {
			return
		}
		a.startPromptAsync(ctx, msg.ID, msg.Params)
		return
	}

	result, rpcErr := a.handleMethod(ctx, msg.Method, msg.Params)
	if isNotification {
		return
	}
	if rpcErr != nil {
		a.sendError(msg.ID, rpcErr)
		return
	}
	a.sendResult(msg.ID, result)
}

func (a *Adapter) handleClientResponse(ctx context.Context, rawID, rawResult json.RawMessage, respErr *rpcError) {
	var reqID string
	if err := json.Unmarshal(rawID, &reqID); err != nil || reqID == "" {
		return
	}
	a.permsMu.Lock()
	perm, ok := a.perms[reqID]
	if ok {
		delete(a.perms, reqID)
	}
	a.permsMu.Unlock()
	if !ok {
		return
	}

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
		defer cancel()
		if respErr != nil {
			_, _ = a.backend.DenyApproval(rpcCtx, &turingv1.DenyApprovalRequest{
				ApprovalId: perm.approvalID,
				Reason:     "denied by editor client",
			})
			return
		}
		var body struct {
			Outcome struct {
				Outcome  string `json:"outcome"`
				OptionID string `json:"optionId"`
			} `json:"outcome"`
		}
		if err := json.Unmarshal(rawResult, &body); err != nil {
			return
		}
		if body.Outcome.Outcome == "selected" && body.Outcome.OptionID == "allow_once" {
			_, _ = a.backend.ApproveApproval(rpcCtx, &turingv1.ApproveApprovalRequest{
				ApprovalId:  perm.approvalID,
				ArgsHash:    perm.argsHash,
				PreviewHash: perm.previewHash,
			})
			return
		}
		if body.Outcome.Outcome == "cancelled" || body.Outcome.OptionID == "reject_once" {
			_, _ = a.backend.DenyApproval(rpcCtx, &turingv1.DenyApprovalRequest{
				ApprovalId: perm.approvalID,
				Reason:     "denied in editor",
			})
		}
	}()
}

func (a *Adapter) handleMethod(ctx context.Context, method string, rawParams json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		return a.handleInitialize(ctx, rawParams)
	case "notifications/initialized", "initialized":
		return map[string]any{}, nil
	case "ping":
		return map[string]any{}, nil
	case "turing/health":
		return a.handleHealth(ctx)
	case "session/new":
		return a.handleSessionNew(ctx, rawParams)
	case "session/load":
		return a.handleSessionLoad(ctx, rawParams)
	case "session/list":
		return a.handleSessionList(ctx, rawParams)
	case "session/cancel":
		return a.handleSessionCancel(ctx, rawParams)
	case "turing/approvals/list", "session/approvals":
		return a.handleApprovalsList(ctx, rawParams)
	case "turing/approvals/get":
		return a.handleApprovalGet(ctx, rawParams)
	case "turing/approvals/approve":
		return a.handleApprovalApprove(ctx, rawParams)
	case "turing/approvals/deny":
		return a.handleApprovalDeny(ctx, rawParams)
	default:
		return nil, &rpcError{Code: codeMethodNotFound, Message: fmt.Sprintf("unknown method %q", method)}
	}
}

func (a *Adapter) handleInitialize(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		ProtocolVersion any `json:"protocolVersion"`
	}
	if len(bytes.TrimSpace(rawParams)) > 0 {
		if err := json.Unmarshal(rawParams, &params); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid initialize params"}
		}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	healthResp, err := a.backend.CheckHealth(rpcCtx)
	if err != nil {
		return nil, mapGRPCError(err)
	}
	version := params.ProtocolVersion
	if version == nil {
		version = 1
	}
	return map[string]any{
		"protocolVersion": version,
		"agentInfo": map[string]any{
			"name":    acpAdapterName,
			"version": acpAdapterVersion,
		},
		"agentCapabilities": map[string]any{
			"loadSession": true,
			"promptCapabilities": map[string]any{
				"image":           false,
				"audio":           false,
				"embeddedContext": false,
			},
			"turingApprovals":   true,
			"turingDelegations": true,
		},
		"health": map[string]any{
			"ok":        healthResp.GetOk(),
			"readiness": healthResp.GetReadiness().String(),
		},
	}, nil
}

func (a *Adapter) handleHealth(ctx context.Context) (any, *rpcError) {
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.CheckHealth(rpcCtx)
	if err != nil {
		return nil, mapGRPCError(err)
	}
	return map[string]any{
		"ok":        resp.GetOk(),
		"readiness": resp.GetReadiness().String(),
	}, nil
}

func (a *Adapter) handleSessionNew(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		Title      string            `json:"title"`
		Cwd        string            `json:"cwd"`
		MCPServers []json.RawMessage `json:"mcpServers"`
		Meta       json.RawMessage   `json:"_meta"`
	}
	if len(bytes.TrimSpace(rawParams)) > 0 {
		if err := decodeStrictParams(rawParams, &params); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid session/new params"}
		}
	}
	// ACP-001 invariant: editor sessions cannot widen workspace roots, tool
	// policy, or MCP server registrations. cwd and _meta are accepted only for
	// ACP v1 protocol compatibility and never widen Turing's sandbox root.
	if len(params.MCPServers) > 0 {
		return nil, &rpcError{
			Code:    codeInvalidParams,
			Message: "ACP adapter cannot register or widen MCP servers; configure MCP servers in Turing",
		}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.CreateSession(rpcCtx, &turingv1.CreateSessionRequest{
		Title: strings.TrimSpace(params.Title),
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	a.ensureSessionFollower(ctx, resp.GetSessionId(), 0)
	out := map[string]any{
		"sessionId": resp.GetSessionId(),
	}
	if resp.GetCreatedAt() != nil {
		out["createdAt"] = resp.GetCreatedAt().AsTime().UTC().Format(time.RFC3339Nano)
	}
	return out, nil
}

func (a *Adapter) handleSessionLoad(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		SessionID  string            `json:"sessionId"`
		Cwd        string            `json:"cwd"`
		MCPServers []json.RawMessage `json:"mcpServers"`
		Limit      int32             `json:"limit"`
		Meta       json.RawMessage   `json:"_meta"`
	}
	if err := decodeStrictParams(rawParams, &params); err != nil || strings.TrimSpace(params.SessionID) == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "sessionId is required"}
	}
	if len(params.MCPServers) > 0 {
		return nil, &rpcError{
			Code:    codeInvalidParams,
			Message: "ACP adapter cannot register or widen MCP servers; configure MCP servers in Turing",
		}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	session, err := a.backend.GetSession(rpcCtx, &turingv1.GetSessionRequest{SessionId: params.SessionID})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	allMessages, latestSeq, rpcErr := a.loadFullMessageHistory(rpcCtx, params.SessionID, params.Limit)
	if rpcErr != nil {
		return nil, rpcErr
	}
	for _, msg := range allMessages {
		updateKind := "agent_message_chunk"
		if msg.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_USER {
			updateKind = "user_message_chunk"
		}
		a.sendSessionUpdate(params.SessionID, map[string]any{
			"sessionUpdate": updateKind,
			"content": map[string]any{
				"type": "text",
				"text": msg.GetContent(),
			},
			"_meta": map[string]any{
				"turing": map[string]any{
					"messageId": msg.GetMessageId(),
					"runId":     msg.GetRunId(),
				},
			},
		})
	}
	if delegations, delErr := a.backend.ListDelegations(rpcCtx, &turingv1.ListDelegationsRequest{
		ParentSessionId: params.SessionID,
	}); delErr == nil {
		for _, del := range delegations.GetDelegations() {
			a.sendSessionUpdate(params.SessionID, delegationProtoUpdate(del))
		}
	}
	a.ensureSessionFollower(ctx, params.SessionID, latestSeq)
	return map[string]any{
		"sessionId":           session.GetSessionId(),
		"title":               session.GetTitle(),
		"status":              session.GetStatus(),
		"latestEventSequence": latestSeq,
	}, nil
}

// loadFullMessageHistory replays the complete session history in chronological
// order (per ACP v1 session/load) by paging backwards via BeforeMessageId when
// no explicit positive limit is specified.
func (a *Adapter) loadFullMessageHistory(ctx context.Context, sessionID string, explicitLimit int32) ([]*turingv1.Message, int64, *rpcError) {
	if explicitLimit > 0 {
		limit := min(explicitLimit, 200)
		resp, err := a.backend.ListMessages(ctx, &turingv1.ListMessagesRequest{
			SessionId: sessionID,
			Limit:     limit,
		})
		if err != nil {
			return nil, 0, mapGRPCError(err)
		}
		return resp.GetMessages(), resp.GetLatestEventSequence(), nil
	}
	var pages [][]*turingv1.Message
	var latestSeq int64
	beforeID := ""
	for pageNum := range maxLoadHistoryPages {
		resp, err := a.backend.ListMessages(ctx, &turingv1.ListMessagesRequest{
			SessionId:       sessionID,
			Limit:           loadHistoryPageSize,
			BeforeMessageId: beforeID,
		})
		if err != nil {
			return nil, 0, mapGRPCError(err)
		}
		if pageNum == 0 {
			latestSeq = resp.GetLatestEventSequence()
		}
		msgs := resp.GetMessages()
		if len(msgs) == 0 {
			break
		}
		pages = append(pages, msgs)
		if len(msgs) < loadHistoryPageSize {
			break
		}
		nextBefore := msgs[0].GetMessageId()
		if nextBefore == "" || nextBefore == beforeID {
			break
		}
		beforeID = nextBefore
	}
	slices.Reverse(pages)
	var all []*turingv1.Message
	for _, p := range pages {
		all = append(all, p...)
	}
	return all, latestSeq, nil
}

func (a *Adapter) handleSessionList(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		Limit  int32  `json:"limit"`
		Cursor string `json:"cursor"`
	}
	if len(bytes.TrimSpace(rawParams)) > 0 {
		if err := decodeStrictParams(rawParams, &params); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid session/list params"}
		}
	}
	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.ListSessions(rpcCtx, &turingv1.ListSessionsRequest{
		Page: &turingv1.PageRequest{
			Limit:  limit,
			Cursor: params.Cursor,
		},
		Filter: turingv1.SessionListFilter_SESSION_LIST_FILTER_ACTIVE,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	sessions := make([]map[string]any, 0, len(resp.GetSessions()))
	for _, s := range resp.GetSessions() {
		entry := map[string]any{
			"sessionId": s.GetSessionId(),
			"title":     s.GetTitle(),
			"status":    s.GetStatus(),
		}
		if s.GetUpdatedAt() != nil {
			entry["updatedAt"] = s.GetUpdatedAt().AsTime().UTC().Format(time.RFC3339Nano)
		}
		sessions = append(sessions, entry)
	}
	return map[string]any{
		"sessions":   sessions,
		"nextCursor": resp.GetPage().GetNextCursor(),
	}, nil
}

type promptConsentParam struct {
	Challenge                  string   `json:"challenge"`
	AcknowledgedDataCategories []string `json:"acknowledgedDataCategories"`
	Acknowledged               bool     `json:"acknowledged"`
}

type promptParams struct {
	SessionID           string              `json:"sessionId"`
	Prompt              json.RawMessage     `json:"prompt"`
	IdempotencyKey      string              `json:"idempotencyKey"`
	ModelProvider       string              `json:"modelProvider"`
	Model               string              `json:"model"`
	RemoteEgressConsent *promptConsentParam `json:"remoteEgressConsent"`
	Meta                json.RawMessage     `json:"_meta"`
}

func (a *Adapter) startPromptAsync(ctx context.Context, id json.RawMessage, rawParams json.RawMessage) {
	var params promptParams
	if err := decodeStrictParams(rawParams, &params); err != nil {
		a.sendError(id, &rpcError{Code: codeInvalidParams, Message: "invalid session/prompt params"})
		return
	}
	sessionID := strings.TrimSpace(params.SessionID)
	if sessionID == "" {
		a.sendError(id, &rpcError{Code: codeInvalidParams, Message: "sessionId is required"})
		return
	}
	content, err := extractPromptText(params.Prompt)
	if err != nil {
		a.sendError(id, &rpcError{Code: codeInvalidParams, Message: err.Error()})
		return
	}
	provider, err := parseModelProvider(params.ModelProvider)
	if err != nil {
		a.sendError(id, &rpcError{Code: codeInvalidParams, Message: err.Error()})
		return
	}
	var consent *turingv1.RemoteEgressConsent
	if params.RemoteEgressConsent != nil {
		parsedConsent, err := parseEgressConsent(params.RemoteEgressConsent)
		if err != nil {
			a.sendError(id, &rpcError{Code: codeInvalidParams, Message: err.Error()})
			return
		}
		consent = parsedConsent
	}

	turnCtx, cancelTurn := context.WithCancel(ctx)
	turn := &activeTurn{cancel: cancelTurn}
	a.turnsMu.Lock()
	if _, busy := a.turns[sessionID]; busy {
		a.turnsMu.Unlock()
		cancelTurn()
		a.sendError(id, &rpcError{Code: codeSessionBusy, Message: "a prompt is already streaming for this session"})
		return
	}
	a.turns[sessionID] = turn
	a.turnsMu.Unlock()

	releaseTurn := func() {
		cancelTurn()
		a.turnsMu.Lock()
		if a.turns[sessionID] == turn {
			delete(a.turns, sessionID)
		}
		a.turnsMu.Unlock()
	}

	idCopy := append(json.RawMessage(nil), id...)
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		defer releaseTurn()
		result, rpcErr := a.runPromptTurn(ctx, turnCtx, turn, sessionID, content, params.IdempotencyKey, provider, strings.TrimSpace(params.Model), consent)
		// Clear the active turn BEFORE emitting the JSON-RPC response so a
		// client sending a follow-up prompt (such as a consented resend)
		// immediately upon receiving the response never races with -32009.
		releaseTurn()
		if ctx.Err() != nil {
			// Editor stdin closed; do not write to closed stdout or cancel the durable run.
			return
		}
		if rpcErr != nil {
			a.sendError(idCopy, rpcErr)
			return
		}
		a.sendResult(idCopy, result)
	}()
}

func (a *Adapter) runPromptTurn(
	serveCtx context.Context,
	turnCtx context.Context,
	turn *activeTurn,
	sessionID, content, idempotencyKey string,
	provider turingv1.ModelProvider,
	model string,
	consent *turingv1.RemoteEgressConsent,
) (any, *rpcError) {
	if idempotencyKey == "" {
		idempotencyKey = newRandomKey("acp-send")
	}

	// TUR-003 invariant: never bypass remote egress disclosure. When no
	// consent is attached, preflight PrepareRemoteEgress first and fail closed
	// with the server-signed disclosure if anything would leave the machine.
	if consent == nil {
		preCtx, cancelPre := context.WithTimeout(turnCtx, defaultRPCTimeout)
		preResp, err := a.backend.PrepareRemoteEgress(preCtx, &turingv1.PrepareRemoteEgressRequest{
			SessionId:      sessionID,
			Content:        content,
			ContentType:    "text",
			AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ModelProvider:  provider,
			Model:          model,
			IdempotencyKey: idempotencyKey,
		})
		cancelPre()
		if a.isEarlyCancelRequested(turn) {
			return map[string]any{"stopReason": "cancelled"}, nil
		}
		if err != nil {
			return nil, mapGRPCError(err)
		}
		if disclosure := preResp.GetDisclosure(); disclosure != nil {
			return nil, &rpcError{
				Code:    codeRemoteEgressRequired,
				Message: "remote egress consent is required before sending this prompt",
				Data: map[string]any{
					"idempotencyKey": idempotencyKey,
					"disclosure":     disclosureToMap(disclosure),
				},
			}
		}
	}

	a.turnsMu.Lock()
	if turn.cancelRequested {
		a.turnsMu.Unlock()
		return map[string]any{"stopReason": "cancelled"}, nil
	}
	turn.sentToBackend = true
	a.turnsMu.Unlock()

	stream, err := a.backend.SendMessage(turnCtx, &turingv1.SendMessageRequest{
		SessionId:           sessionID,
		Content:             content,
		ContentType:         "text",
		AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:       provider,
		Model:               model,
		IdempotencyKey:      idempotencyKey,
		RemoteEgressConsent: consent,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}

	var lastRunID string
	var maxSeq int64
	var sawDelegation bool
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			if sawDelegation {
				a.ensureSessionFollower(serveCtx, sessionID, maxSeq)
			}
			return map[string]any{
				"stopReason": "end_turn",
				"runId":      lastRunID,
			}, nil
		}
		if err != nil {
			return nil, mapGRPCError(err)
		}
		if seq := event.GetSequence(); seq > maxSeq {
			maxSeq = seq
			a.advanceFollowerWatermark(sessionID, seq)
		}
		if runID := event.GetRunId(); runID != "" {
			lastRunID = runID
			a.bindRunIDAndFlushEarlyCancel(serveCtx, sessionID, turn, runID)
		}

		switch payload := event.GetEvent().(type) {
		case *turingv1.ChatStreamEvent_RunQueued:
			if payload.RunQueued.GetRunId() != "" {
				lastRunID = payload.RunQueued.GetRunId()
				a.bindRunIDAndFlushEarlyCancel(serveCtx, sessionID, turn, lastRunID)
			}
		case *turingv1.ChatStreamEvent_RunStarted:
			// Lifecycle state tracked internally; standard ACP stream uses
			// message chunks, tool calls, and plan updates.
		case *turingv1.ChatStreamEvent_TokenDelta:
			a.sendSessionUpdate(sessionID, map[string]any{
				"sessionUpdate": "agent_message_chunk",
				"content": map[string]any{
					"type": "text",
					"text": payload.TokenDelta.GetDelta(),
				},
				"_meta": map[string]any{
					"turing": map[string]any{
						"messageId": payload.TokenDelta.GetMessageId(),
						"runId":     lastRunID,
					},
				},
			})
		case *turingv1.ChatStreamEvent_ToolCallStarted:
			a.sendSessionUpdate(sessionID, map[string]any{
				"sessionUpdate": "tool_call",
				"toolCallId":    payload.ToolCallStarted.GetToolCallId(),
				"title":         payload.ToolCallStarted.GetToolName(),
				"kind":          acpToolKind(payload.ToolCallStarted.GetToolName()),
				"status":        "in_progress",
				"_meta": map[string]any{
					"turing": map[string]any{
						"serverName": payload.ToolCallStarted.GetServerName(),
						"toolName":   payload.ToolCallStarted.GetToolName(),
					},
				},
			})
		case *turingv1.ChatStreamEvent_ToolCallCompleted:
			a.sendSessionUpdate(sessionID, map[string]any{
				"sessionUpdate": "tool_call_update",
				"toolCallId":    payload.ToolCallCompleted.GetToolCallId(),
				"status":        "completed",
				"_meta": map[string]any{
					"turing": map[string]any{
						"serverName": payload.ToolCallCompleted.GetServerName(),
						"toolName":   payload.ToolCallCompleted.GetToolName(),
					},
				},
			})
		case *turingv1.ChatStreamEvent_ToolCallFailed:
			a.sendSessionUpdate(sessionID, map[string]any{
				"sessionUpdate": "tool_call_update",
				"toolCallId":    payload.ToolCallFailed.GetToolCallId(),
				"status":        "failed",
				"_meta": map[string]any{
					"turing": map[string]any{
						"serverName": payload.ToolCallFailed.GetServerName(),
						"toolName":   payload.ToolCallFailed.GetToolName(),
					},
				},
			})
		case *turingv1.ChatStreamEvent_ApprovalRequested:
			a.emitApprovalRequest(serveCtx, sessionID, lastRunID, payload.ApprovalRequested.GetApprovalId(), payload.ApprovalRequested.GetToolName(), payload.ApprovalRequested.GetArgsSummary())
		case *turingv1.ChatStreamEvent_ApprovalApproved:
			a.clearPendingPermission(payload.ApprovalApproved.GetApprovalId())
			a.sendSessionUpdate(sessionID, approvalResolutionUpdate(payload.ApprovalApproved.GetApprovalId(), payload.ApprovalApproved.GetToolName(), "in_progress", "approved"))
		case *turingv1.ChatStreamEvent_ApprovalDenied:
			a.clearPendingPermission(payload.ApprovalDenied.GetApprovalId())
			a.sendSessionUpdate(sessionID, approvalResolutionUpdate(payload.ApprovalDenied.GetApprovalId(), payload.ApprovalDenied.GetToolName(), "failed", "denied"))
		case *turingv1.ChatStreamEvent_ApprovalExpired:
			a.clearPendingPermission(payload.ApprovalExpired.GetApprovalId())
			a.sendSessionUpdate(sessionID, approvalResolutionUpdate(payload.ApprovalExpired.GetApprovalId(), payload.ApprovalExpired.GetToolName(), "failed", "expired"))
		case *turingv1.ChatStreamEvent_ApprovalConsumed:
			a.clearPendingPermission(payload.ApprovalConsumed.GetApprovalId())
			a.sendSessionUpdate(sessionID, approvalResolutionUpdate(payload.ApprovalConsumed.GetApprovalId(), payload.ApprovalConsumed.GetToolName(), "in_progress", "consumed"))
		case *turingv1.ChatStreamEvent_PersistedEvent:
			if update := persistedEventUpdate(payload.PersistedEvent); update != nil {
				sawDelegation = true
				a.sendSessionUpdate(sessionID, update)
			}
		case *turingv1.ChatStreamEvent_RunCompleted:
			if sawDelegation {
				a.ensureSessionFollower(serveCtx, sessionID, maxSeq)
			}
			return map[string]any{
				"stopReason":         "end_turn",
				"runId":              payload.RunCompleted.GetRunId(),
				"assistantMessageId": payload.RunCompleted.GetAssistantMessageId(),
			}, nil
		case *turingv1.ChatStreamEvent_RunCancelled:
			return map[string]any{
				"stopReason": "cancelled",
				"runId":      payload.RunCancelled.GetRunId(),
				"reason":     payload.RunCancelled.GetReason(),
			}, nil
		case *turingv1.ChatStreamEvent_RunFailed:
			return map[string]any{
				"stopReason": "error",
				"runId":      payload.RunFailed.GetRunId(),
				"errorCode":  payload.RunFailed.GetCode(),
				"message":    payload.RunFailed.GetMessage(),
			}, nil
		}
	}
}

func (a *Adapter) isEarlyCancelRequested(turn *activeTurn) bool {
	a.turnsMu.Lock()
	defer a.turnsMu.Unlock()
	return turn.cancelRequested
}

func (a *Adapter) bindRunIDAndFlushEarlyCancel(ctx context.Context, sessionID string, turn *activeTurn, runID string) {
	a.turnsMu.Lock()
	turn.runID = runID
	shouldCancel := turn.cancelRequested && !turn.cancelSent
	idemKey := turn.cancelIdemKey
	if shouldCancel {
		turn.cancelSent = true
	}
	a.turnsMu.Unlock()
	if !shouldCancel {
		return
	}
	if idemKey == "" {
		idemKey = newRandomKey("acp-cancel")
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
		defer cancel()
		_, _ = a.backend.CancelRun(rpcCtx, &turingv1.CancelRunRequest{
			SessionId:      sessionID,
			RunId:          runID,
			IdempotencyKey: idemKey,
		})
	}()
}

// ensureSessionFollower attaches one background EventService.SubscribeSessionEvents
// follower per session so post-turn specialist delegations, specialist approvals,
// and continuation answers reach the editor even after the parent SendMessage
// stream ends. Closing stdin tears down only this local subscription.
func (a *Adapter) ensureSessionFollower(ctx context.Context, sessionID string, afterSequence int64) {
	if sessionID == "" {
		return
	}
	a.followMu.Lock()
	if existing, ok := a.followers[sessionID]; ok {
		if afterSequence > existing.seenSeq {
			existing.seenSeq = afterSequence
		}
		a.followMu.Unlock()
		return
	}
	followCtx, cancel := context.WithCancel(ctx)
	follower := &sessionFollower{cancel: cancel, seenSeq: afterSequence}
	a.followers[sessionID] = follower
	a.followMu.Unlock()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		defer func() {
			cancel()
			a.followMu.Lock()
			if a.followers[sessionID] == follower {
				delete(a.followers, sessionID)
			}
			a.followMu.Unlock()
		}()
		stream, err := a.backend.SubscribeSessionEvents(followCtx, &turingv1.SubscribeSessionEventsRequest{
			SessionId:     sessionID,
			AfterSequence: afterSequence,
		})
		if err != nil || stream == nil {
			return
		}
		for {
			ev, err := stream.Recv()
			if err != nil {
				return
			}
			if ev == nil {
				continue
			}
			a.followMu.Lock()
			if ev.GetSequence() > 0 && ev.GetSequence() <= follower.seenSeq {
				a.followMu.Unlock()
				continue
			}
			if ev.GetSequence() > follower.seenSeq {
				follower.seenSeq = ev.GetSequence()
			}
			a.followMu.Unlock()

			// Skip events for the run currently being streamed by SendMessage
			// to avoid duplicate notifications.
			if a.isActiveRun(sessionID, ev.GetRunId()) {
				continue
			}
			a.forwardSessionEvent(followCtx, sessionID, ev)
		}
	}()
}

func (a *Adapter) advanceFollowerWatermark(sessionID string, seq int64) {
	a.followMu.Lock()
	if f, ok := a.followers[sessionID]; ok && seq > f.seenSeq {
		f.seenSeq = seq
	}
	a.followMu.Unlock()
}

func (a *Adapter) isActiveRun(sessionID, runID string) bool {
	if runID == "" {
		return false
	}
	a.turnsMu.Lock()
	defer a.turnsMu.Unlock()
	active := a.turns[sessionID]
	return active != nil && active.runID == runID
}

func (a *Adapter) forwardSessionEvent(ctx context.Context, sessionID string, ev *turingv1.TuringEvent) {
	switch ev.GetType() {
	case turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_STARTED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_UPDATED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_FINISHED:
		if update := persistedEventUpdate(ev); update != nil {
			a.sendSessionUpdate(sessionID, update)
		}
		if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_UPDATED {
			payload := ev.GetPayload().AsMap()
			if approvalID, _ := payload["approvalId"].(string); approvalID != "" {
				childRunID, _ := payload["activeRunId"].(string)
				if childRunID == "" {
					childRunID, _ = payload["childRunId"].(string)
				}
				a.emitApprovalRequest(ctx, sessionID, childRunID, approvalID, "", "")
			}
		}
	case turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA:
		payload := ev.GetPayload().AsMap()
		if delta, _ := payload["delta"].(string); delta != "" {
			msgID, _ := payload["messageId"].(string)
			a.sendSessionUpdate(sessionID, map[string]any{
				"sessionUpdate": "agent_message_chunk",
				"content": map[string]any{
					"type": "text",
					"text": delta,
				},
				"_meta": map[string]any{
					"turing": map[string]any{
						"messageId": msgID,
						"runId":     ev.GetRunId(),
					},
				},
			})
		}
	case turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED:
		payload := ev.GetPayload().AsMap()
		if approvalID, _ := payload["approvalId"].(string); approvalID != "" {
			toolName, _ := payload["toolName"].(string)
			argsSummary, _ := payload["argsSummary"].(string)
			a.emitApprovalRequest(ctx, sessionID, ev.GetRunId(), approvalID, toolName, argsSummary)
		}
	}
}

func (a *Adapter) emitApprovalRequest(ctx context.Context, sessionID, runID, approvalID, toolName, argsSummary string) {
	if approvalID == "" {
		return
	}
	detailCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	details, err := a.backend.GetApprovalDetails(detailCtx, &turingv1.GetApprovalDetailsRequest{
		ApprovalId: approvalID,
	})
	cancel()

	toolCallID := approvalID
	turingMeta := map[string]any{
		"approvalId":  approvalID,
		"runId":       runID,
		"toolName":    toolName,
		"argsSummary": argsSummary,
	}
	var argsHash, previewHash string
	toolCall := map[string]any{
		"toolCallId": toolCallID,
		"title":      toolName,
		"kind":       acpToolKind(toolName),
		"status":     "pending",
	}
	if err == nil && details != nil {
		if details.GetToolCallId() != "" {
			toolCallID = details.GetToolCallId()
			toolCall["toolCallId"] = toolCallID
		}
		if details.GetToolName() != "" {
			toolName = details.GetToolName()
			toolCall["title"] = toolName
			toolCall["kind"] = acpToolKind(toolName)
		}
		argsHash = details.GetArgsHash()
		previewHash = details.GetPreviewHash()
		turingMeta["details"] = approvalDetailsToMap(details)
		if details.GetArgumentsJson() != "" {
			toolCall["rawInput"] = details.GetArgumentsJson()
		}
		if fp := details.GetFilePreview(); fp != nil {
			toolCall["content"] = []map[string]any{
				{
					"type":    "diff",
					"path":    fp.GetLogicalPath(),
					"oldText": fp.GetBeforeText(),
					"newText": fp.GetAfterText(),
				},
			}
		}
	}

	// 1. Emit standard ACP tool_call_update carrying Turing approval metadata.
	a.sendSessionUpdate(sessionID, map[string]any{
		"sessionUpdate": "tool_call_update",
		"toolCallId":    toolCallID,
		"title":         toolName,
		"status":        "pending",
		"_meta": map[string]any{
			"turing": turingMeta,
		},
	})

	// 2. Send bidirectional ACP v1 session/request_permission so standard ACP
	// editors can present allow/deny UI natively while preserving server-bound
	// argsHash and previewHash verification on ApproveApproval.
	permID := fmt.Sprintf("turing-perm-%d", a.permSeq.Add(1))
	a.permsMu.Lock()
	a.perms[permID] = pendingPermission{
		approvalID:  approvalID,
		argsHash:    argsHash,
		previewHash: previewHash,
	}
	a.permsMu.Unlock()

	a.writeJSON(rpcServerRequest{
		JSONRPC: "2.0",
		ID:      permID,
		Method:  "session/request_permission",
		Params: map[string]any{
			"sessionId": sessionID,
			"toolCall":  toolCall,
			"options": []map[string]any{
				{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
				{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
			},
			"_meta": map[string]any{
				"turing": turingMeta,
			},
		},
	})
}

func (a *Adapter) clearPendingPermission(approvalID string) {
	if approvalID == "" {
		return
	}
	a.permsMu.Lock()
	for id, perm := range a.perms {
		if perm.approvalID == approvalID {
			delete(a.perms, id)
		}
	}
	a.permsMu.Unlock()
}

func approvalResolutionUpdate(approvalID, toolName, acpStatus, turingStatus string) map[string]any {
	return map[string]any{
		"sessionUpdate": "tool_call_update",
		"toolCallId":    approvalID,
		"title":         toolName,
		"status":        acpStatus,
		"_meta": map[string]any{
			"turing": map[string]any{
				"approvalId":     approvalID,
				"toolName":       toolName,
				"approvalStatus": turingStatus,
			},
		},
	}
}

func (a *Adapter) handleSessionCancel(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		SessionID      string `json:"sessionId"`
		RunID          string `json:"runId"`
		IdempotencyKey string `json:"idempotencyKey"`
	}
	if err := decodeStrictParams(rawParams, &params); err != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: "invalid session/cancel params"}
	}
	sessionID := strings.TrimSpace(params.SessionID)
	runID := strings.TrimSpace(params.RunID)
	if sessionID == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "sessionId is required"}
	}
	idem := strings.TrimSpace(params.IdempotencyKey)
	if idem == "" {
		idem = newRandomKey("acp-cancel")
	}

	if runID == "" {
		a.turnsMu.Lock()
		active := a.turns[sessionID]
		if active != nil {
			runID = active.runID
			if runID == "" {
				// Early cancel during PrepareRemoteEgress or before first
				// stream event: record cancel intent so runPromptTurn aborts
				// before SendMessage or fires CancelRun as soon as runID arrives.
				active.cancelRequested = true
				active.cancelIdemKey = idem
				abortPreSend := !active.sentToBackend && active.cancel != nil
				cancelFn := active.cancel
				a.turnsMu.Unlock()
				if abortPreSend {
					cancelFn()
				}
				return map[string]any{
					"sessionId": sessionID,
					"status":    "cancel_pending",
				}, nil
			}
			active.cancelRequested = true
			active.cancelSent = true
			active.cancelIdemKey = idem
		}
		a.turnsMu.Unlock()
	}
	if runID == "" {
		return nil, &rpcError{Code: codeNotFound, Message: "no active run found for session; provide runId explicitly"}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.CancelRun(rpcCtx, &turingv1.CancelRunRequest{
		SessionId:      sessionID,
		RunId:          runID,
		IdempotencyKey: idem,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	return map[string]any{
		"sessionId": sessionID,
		"runId":     runID,
		"result":    resp.GetResult().String(),
		"progress":  resp.GetProgress().String(),
	}, nil
}

func (a *Adapter) handleApprovalsList(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		SessionID string `json:"sessionId"`
		Limit     int32  `json:"limit"`
		Cursor    string `json:"cursor"`
	}
	if len(bytes.TrimSpace(rawParams)) > 0 {
		if err := decodeStrictParams(rawParams, &params); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid approvals list params"}
		}
	}
	pageSize := params.Limit
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 100
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()

	filterSession := strings.TrimSpace(params.SessionID)
	approvals := make([]map[string]any, 0)
	cursor := strings.TrimSpace(params.Cursor)
	var nextCursor string

	// ListAttention returns rows strictly ordered by stage first, with
	// ATTENTION_STAGE_PERSON_APPROVAL = 1 at the front. Page until the approval
	// stage ends or pages are exhausted so filtered session queries never miss
	// items on later pages.
	for range maxAttentionPages {
		attention, err := a.backend.ListAttention(rpcCtx, &turingv1.ListAttentionRequest{
			Page: &turingv1.PageRequest{Limit: pageSize, Cursor: cursor},
		})
		if err != nil {
			return nil, mapGRPCError(err)
		}
		pastApprovalStage := false
		for _, row := range attention.GetRows() {
			if row.GetStage() != turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL {
				if row.GetStage() > turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL {
					pastApprovalStage = true
					break
				}
				continue
			}
			if row.GetApprovalId() == "" {
				continue
			}
			if filterSession != "" && row.GetSessionId() != filterSession {
				continue
			}
			entry := map[string]any{
				"approvalId":   row.GetApprovalId(),
				"sessionId":    row.GetSessionId(),
				"sessionTitle": row.GetSessionTitle(),
				"runId":        row.GetRunId(),
				"delegationId": row.GetDelegationId(),
			}
			if details, detailErr := a.backend.GetApprovalDetails(rpcCtx, &turingv1.GetApprovalDetailsRequest{
				ApprovalId: row.GetApprovalId(),
			}); detailErr == nil && details != nil {
				entry["details"] = approvalDetailsToMap(details)
			}
			approvals = append(approvals, entry)
		}
		next := attention.GetPage().GetNextCursor()
		if pastApprovalStage || next == "" || next == cursor {
			nextCursor = ""
			break
		}
		cursor = next
		nextCursor = next
	}
	return map[string]any{
		"approvals":  approvals,
		"nextCursor": nextCursor,
	}, nil
}

func (a *Adapter) handleApprovalGet(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		ApprovalID     string `json:"approvalId"`
		RefreshPreview bool   `json:"refreshPreview"`
	}
	if err := decodeStrictParams(rawParams, &params); err != nil || strings.TrimSpace(params.ApprovalID) == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "approvalId is required"}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	details, err := a.backend.GetApprovalDetails(rpcCtx, &turingv1.GetApprovalDetailsRequest{
		ApprovalId:     strings.TrimSpace(params.ApprovalID),
		RefreshPreview: params.RefreshPreview,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	return approvalDetailsToMap(details), nil
}

func (a *Adapter) handleApprovalApprove(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		ApprovalID  string `json:"approvalId"`
		ArgsHash    string `json:"argsHash"`
		PreviewHash string `json:"previewHash"`
		Comment     string `json:"comment"`
	}
	if err := decodeStrictParams(rawParams, &params); err != nil || strings.TrimSpace(params.ApprovalID) == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "approvalId is required"}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.ApproveApproval(rpcCtx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  strings.TrimSpace(params.ApprovalID),
		ArgsHash:    strings.TrimSpace(params.ArgsHash),
		PreviewHash: strings.TrimSpace(params.PreviewHash),
		Comment:     params.Comment,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	return map[string]any{
		"approvalId": resp.GetApprovalId(),
		"status":     resp.GetStatus().String(),
	}, nil
}

func (a *Adapter) handleApprovalDeny(ctx context.Context, rawParams json.RawMessage) (any, *rpcError) {
	var params struct {
		ApprovalID string `json:"approvalId"`
		Reason     string `json:"reason"`
	}
	if err := decodeStrictParams(rawParams, &params); err != nil || strings.TrimSpace(params.ApprovalID) == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "approvalId is required"}
	}
	rpcCtx, cancel := context.WithTimeout(ctx, defaultRPCTimeout)
	defer cancel()
	resp, err := a.backend.DenyApproval(rpcCtx, &turingv1.DenyApprovalRequest{
		ApprovalId: strings.TrimSpace(params.ApprovalID),
		Reason:     params.Reason,
	})
	if err != nil {
		return nil, mapGRPCError(err)
	}
	return map[string]any{
		"approvalId": resp.GetApprovalId(),
		"status":     resp.GetStatus().String(),
	}, nil
}

func (a *Adapter) sendResult(id json.RawMessage, result any) {
	a.writeJSON(rpcResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func (a *Adapter) sendError(id json.RawMessage, rpcErr *rpcError) {
	a.writeJSON(rpcResponse{JSONRPC: "2.0", ID: id, Error: rpcErr})
}

func (a *Adapter) sendSessionUpdate(sessionID string, update map[string]any) {
	a.writeJSON(rpcNotification{
		JSONRPC: "2.0",
		Method:  "session/update",
		Params: map[string]any{
			"sessionId": sessionID,
			"update":    update,
		},
	})
}

func (a *Adapter) writeJSON(v any) {
	encoded, err := json.Marshal(v)
	if err != nil {
		return
	}
	encoded = append(encoded, '\n')
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	_, _ = a.out.Write(encoded)
}

func decodeStrictParams(raw json.RawMessage, dst any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return errors.New("params required")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data in params")
	}
	return nil
}

func extractPromptText(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", errors.New("prompt is required")
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return "", errors.New("invalid prompt string")
		}
		if strings.TrimSpace(text) == "" {
			return "", errors.New("prompt text must not be empty")
		}
		return text, nil
	}
	var blocks []struct {
		Type  string `json:"type"`
		Text  string `json:"text"`
		URI   string `json:"uri"`
		Name  string `json:"name"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(trimmed, &blocks); err != nil {
		return "", errors.New("prompt must be a string or an array of text/resource_link content blocks")
	}
	var parts []string
	for _, block := range blocks {
		switch block.Type {
		case "", "text":
			if block.Text != "" {
				parts = append(parts, block.Text)
			}
		case "resource_link":
			// Represent resource_link as plain text reference only; never read
			// host files outside Turing's sandbox.
			label := strings.TrimSpace(block.Title)
			if label == "" {
				label = strings.TrimSpace(block.Name)
			}
			uri := strings.TrimSpace(block.URI)
			switch {
			case label != "" && uri != "":
				parts = append(parts, fmt.Sprintf("[resource: %s (%s)]", label, uri))
			case uri != "":
				parts = append(parts, fmt.Sprintf("[resource: %s]", uri))
			case label != "":
				parts = append(parts, fmt.Sprintf("[resource: %s]", label))
			}
		default:
			return "", fmt.Errorf("unsupported prompt content block type %q", block.Type)
		}
	}
	joined := strings.Join(parts, "\n")
	if strings.TrimSpace(joined) == "" {
		return "", errors.New("prompt text must not be empty")
	}
	return joined, nil
}

func parseModelProvider(raw string) (turingv1.ModelProvider, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "local", "ollama":
		return turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, nil
	case "openai_compatible", "remote":
		return turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, nil
	default:
		return turingv1.ModelProvider_MODEL_PROVIDER_UNSPECIFIED, fmt.Errorf("unsupported modelProvider %q", raw)
	}
}

func parseEgressConsent(param *promptConsentParam) (*turingv1.RemoteEgressConsent, error) {
	if strings.TrimSpace(param.Challenge) == "" {
		return nil, errors.New("remoteEgressConsent.challenge is required")
	}
	categories := make([]turingv1.EgressDataCategory, 0, len(param.AcknowledgedDataCategories))
	for _, name := range param.AcknowledgedDataCategories {
		cat, ok := parseEgressCategory(name)
		if !ok {
			return nil, fmt.Errorf("unknown egress data category %q", name)
		}
		categories = append(categories, cat)
	}
	return &turingv1.RemoteEgressConsent{
		Challenge:                  strings.TrimSpace(param.Challenge),
		AcknowledgedDataCategories: categories,
		Acknowledged:               param.Acknowledged,
	}, nil
}

func parseEgressCategory(name string) (turingv1.EgressDataCategory, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(name))
	if !strings.HasPrefix(normalized, "EGRESS_DATA_CATEGORY_") {
		normalized = "EGRESS_DATA_CATEGORY_" + normalized
	}
	val, ok := turingv1.EgressDataCategory_value[normalized]
	if !ok || val == 0 {
		return turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_UNSPECIFIED, false
	}
	return turingv1.EgressDataCategory(val), true
}

func disclosureToMap(d *turingv1.RemoteEgressDisclosure) map[string]any {
	cats := make([]string, 0, len(d.GetDataCategories()))
	for _, cat := range d.GetDataCategories() {
		cats = append(cats, cat.String())
	}
	out := map[string]any{
		"challenge":      d.GetChallenge(),
		"provider":       d.GetProvider().String(),
		"model":          d.GetModel(),
		"endpoint":       d.GetEndpoint(),
		"endpointHost":   d.GetEndpointHost(),
		"dataCategories": cats,
		"selectedTools":  d.GetSelectedTools(),
	}
	if d.GetExternalAgentId() != "" {
		out["externalAgentId"] = d.GetExternalAgentId()
	}
	if d.GetAgentHarnessId() != "" {
		out["agentHarnessId"] = d.GetAgentHarnessId()
		out["agentHarnessVendor"] = d.GetAgentHarnessVendor()
		out["agentHarnessTransport"] = d.GetAgentHarnessTransport()
		out["agentHarnessProfileId"] = d.GetAgentHarnessProfileId()
		out["agentHarnessGovernanceMode"] = d.GetAgentHarnessGovernanceMode()
		out["agentHarnessEphemeralSession"] = d.GetAgentHarnessEphemeralSession()
		out["agentHarnessMcpBridgeEnabled"] = d.GetAgentHarnessMcpBridgeEnabled()
	}
	if d.GetExpiresAt() != nil {
		out["expiresAt"] = d.GetExpiresAt().AsTime().UTC().Format(time.RFC3339Nano)
	}
	return out
}

func approvalDetailsToMap(d *turingv1.ApprovalDetails) map[string]any {
	out := map[string]any{
		"approvalId":    d.GetApprovalId(),
		"sessionId":     d.GetSessionId(),
		"runId":         d.GetRunId(),
		"toolCallId":    d.GetToolCallId(),
		"serverName":    d.GetServerName(),
		"toolName":      d.GetToolName(),
		"argsHash":      d.GetArgsHash(),
		"previewHash":   d.GetPreviewHash(),
		"expiresAt":     d.GetExpiresAt(),
		"status":        d.GetStatus().String(),
		"previewState":  d.GetPreviewState().String(),
		"argumentsJson": d.GetArgumentsJson(),
		"canApprove":    d.GetCanApprove(),
		"canDeny":       d.GetCanDeny(),
	}
	if fp := d.GetFilePreview(); fp != nil {
		out["filePreview"] = map[string]any{
			"logicalPath":  fp.GetLogicalPath(),
			"operation":    fp.GetOperation(),
			"beforeExists": fp.GetBeforeExists(),
			"beforeHash":   fp.GetBeforeHash(),
			"afterHash":    fp.GetAfterHash(),
			"unifiedDiff":  fp.GetUnifiedDiff(),
		}
	}
	return out
}

func acpToolKind(toolName string) string {
	lower := strings.ToLower(toolName)
	switch {
	case strings.Contains(lower, "read"), strings.Contains(lower, "list"), strings.Contains(lower, "get"):
		return "read"
	case strings.Contains(lower, "update"), strings.Contains(lower, "write"), strings.Contains(lower, "create"), strings.Contains(lower, "patch"):
		return "edit"
	case strings.Contains(lower, "delete"), strings.Contains(lower, "remove"):
		return "delete"
	case strings.Contains(lower, "search"), strings.Contains(lower, "fetch"):
		return "search"
	default:
		return "other"
	}
}

func acpPlanStatus(state string) string {
	switch state {
	case "completed":
		return "completed"
	case "running", "waiting_approval", "waiting_consent":
		return "in_progress"
	default:
		return "pending"
	}
}

func delegationPlanContent(specialist, task, stepSummary, summary string) string {
	label := strings.TrimSpace(specialist)
	if task != "" {
		if label != "" {
			label += ": " + task
		} else {
			label = task
		}
	}
	if stepSummary != "" {
		if label != "" {
			label += " — " + stepSummary
		} else {
			label = stepSummary
		}
	} else if summary != "" && label == "" {
		label = summary
	}
	if label == "" {
		return "Delegated task"
	}
	return label
}

func delegationProtoUpdate(del *turingv1.Delegation) map[string]any {
	specialist := strings.TrimSpace(del.GetEmoji() + " " + del.GetDisplayName())
	return map[string]any{
		"sessionUpdate": "plan",
		"entries": []map[string]any{
			{
				"content":  delegationPlanContent(specialist, del.GetTask(), del.GetStepSummary(), del.GetSummary()),
				"priority": "medium",
				"status":   acpPlanStatus(del.GetState()),
			},
		},
		"_meta": map[string]any{
			"turing": map[string]any{
				"delegationId":    del.GetDelegationId(),
				"parentRunId":     del.GetParentRunId(),
				"childRunId":      del.GetChildRunId(),
				"specialist":      specialist,
				"task":            del.GetTask(),
				"state":           del.GetState(),
				"summary":         del.GetSummary(),
				"stepSummary":     del.GetStepSummary(),
				"selectedTools":   del.GetSelectedTools(),
				"handoffFiles":    del.GetHandoffFiles(),
				"handoffState":    del.GetHandoffState(),
				"returnArtifacts": del.GetReturnArtifacts(),
				"traceId":         del.GetTraceId(),
			},
		},
	}
}

func persistedEventUpdate(ev *turingv1.TuringEvent) map[string]any {
	if ev == nil {
		return nil
	}
	switch ev.GetType() {
	case turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_STARTED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_UPDATED,
		turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_FINISHED:
		payload := ev.GetPayload().AsMap()
		turingMeta := map[string]any{
			"eventType": ev.GetType().String(),
			"traceId":   ev.GetTraceId(),
		}
		for _, key := range []string{
			"delegationId", "parentRunId", "childRunId", "displayName", "emoji",
			"task", "state", "summary", "stepSummary", "selectedTools",
			"handoffFiles", "handoffState", "returnArtifacts", "approvalId", "continuationRunId",
		} {
			if value, ok := payload[key]; ok {
				turingMeta[key] = value
			}
		}
		emoji, _ := payload["emoji"].(string)
		displayName, _ := payload["displayName"].(string)
		task, _ := payload["task"].(string)
		stepSummary, _ := payload["stepSummary"].(string)
		summary, _ := payload["summary"].(string)
		state, _ := payload["state"].(string)
		specialist := strings.TrimSpace(emoji + " " + displayName)
		return map[string]any{
			"sessionUpdate": "plan",
			"entries": []map[string]any{
				{
					"content":  delegationPlanContent(specialist, task, stepSummary, summary),
					"priority": "medium",
					"status":   acpPlanStatus(state),
				},
			},
			"_meta": map[string]any{
				"turing": turingMeta,
			},
		}
	default:
		return nil
	}
}

func mapGRPCError(err error) *rpcError {
	st, ok := status.FromError(err)
	if !ok {
		return &rpcError{Code: codeBackendError, Message: "backend request failed"}
	}
	switch st.Code() {
	case codes.Unauthenticated:
		return &rpcError{Code: codeUnauthenticated, Message: "authentication failed: " + st.Message()}
	case codes.PermissionDenied:
		return &rpcError{Code: codePermissionDenied, Message: "permission denied: " + st.Message()}
	case codes.NotFound:
		return &rpcError{Code: codeNotFound, Message: st.Message()}
	case codes.FailedPrecondition:
		return &rpcError{Code: codeFailedPrecondition, Message: st.Message()}
	case codes.InvalidArgument:
		return &rpcError{Code: codeInvalidParams, Message: st.Message()}
	case codes.AlreadyExists:
		return &rpcError{Code: codeAlreadyExists, Message: st.Message()}
	case codes.Unavailable:
		return &rpcError{Code: codeBackendUnavailable, Message: "orchestrator unavailable: " + st.Message()}
	default:
		return &rpcError{Code: codeBackendError, Message: st.Message()}
	}
}

func newRandomKey(prefix string) string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(buf[:])
}
