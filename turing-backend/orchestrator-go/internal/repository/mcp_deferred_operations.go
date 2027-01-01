package repository

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

const (
	MCPDeferredStatusPending         = "pending"
	MCPDeferredStatusWorking         = "working"
	MCPDeferredStatusCancelRequested = "cancel_requested"
	MCPDeferredStatusCompleted       = "completed"
	MCPDeferredStatusFailed          = "failed"
	MCPDeferredStatusCancelled       = "cancelled"
	MCPDeferredStatusUnknownOutcome  = "unknown_outcome"

	MCPDeferredCancelNone         = "none"
	MCPDeferredCancelRequested    = "requested"
	MCPDeferredCancelAcknowledged = "acknowledged"
	MCPDeferredCancelConfirmed    = "confirmed"
	MCPDeferredCancelUncertain    = "uncertain"
	MCPDeferredCancelRevoked      = "revoked"

	// MaxDeferredOperationsPerRun caps how many durable remote MCP operations
	// one parent turn may launch so every result fits in the single 64 KiB
	// join frame alongside any delegated specialist tasks.
	MaxDeferredOperationsPerRun = 16

	maxDeferredStoredResultBytes = 256 * 1024
)

var (
	ErrMCPDeferredOperationNotFound         = errors.New("remote MCP operation not found")
	ErrMCPDeferredOperationArgumentsChanged = errors.New("this tool call already started a remote MCP operation with different arguments")
	ErrMCPDeferredOperationCapReached       = errors.New("this run has started as many deferred remote MCP operations as it may")
	ErrMCPDeferredOperationIneligible       = errors.New("this run is not eligible for deferred remote MCP operations")
)

// MCPDeferredOperation is the durable orchestrator record for one deferred
// remote MCP task (MCPP-005). SealedTaskID is populated only for internal
// poller/cancel custody reads and MUST NEVER be exposed in logs, events, chat,
// or public RPCs.
type MCPDeferredOperation struct {
	ID                        string
	SessionID                 string
	SessionDeletionGeneration int64
	ParentRunID               string
	ParentToolCallID          string
	DispatchAttemptID         string
	ApprovalID                string
	ArgsHash                  string
	PreviewHash               string
	MCPServerID               string
	ServerName                string
	ToolName                  string
	ExpectedPolicy            string
	Unattended                bool
	PinnedEndpoint            string
	PinnedEndpointHost        string
	CredentialGeneration      string
	AllowedMethods            []string
	SealedTaskID              []byte
	Status                    string
	CancelState               string
	CancelRequestedAt         string
	CancelReceiptSummary      string
	StatusMessage             string
	Summary                   string
	ResultJSON                string
	ResultIsError             bool
	ErrorCode                 string
	ResultBytes               int
	PollIntervalMS            int64
	TransientErrorCount       int
	NextPollAt                string
	NextPollAtNS              int64
	DeadlineAt                string
	DeadlineAtNS              int64
	PollLeaseOwner            string
	PollLeaseExpiresAtNS      int64
	Joined                    bool
	ContinuationRunID         string
	PendingElicitationID      string
	PendingElicitationMode    string
	CreatedAt                 string
	UpdatedAt                 string
	FinishedAt                string
}

func (op MCPDeferredOperation) IsTerminal() bool {
	return isTerminalMCPDeferredStatus(op.Status)
}

// EffectiveStatus returns the public card state of op: a working/pending
// deferred operation with a pending MCPP-007 elicitation reports
// waiting_input without relaxing the underlying SQLite status constraint.
func (op MCPDeferredOperation) EffectiveStatus() string {
	if (op.Status == MCPDeferredStatusPending || op.Status == MCPDeferredStatusWorking) &&
		op.PendingElicitationID != "" {
		return MCPDeferredStatusWaitingInput
	}
	return op.Status
}

// EffectiveSummary returns the orchestrator-authored card summary for op's
// effective public state.
func (op MCPDeferredOperation) EffectiveSummary() string {
	if op.EffectiveStatus() == MCPDeferredStatusWaitingInput {
		if op.PendingElicitationMode == mcpwire.ElicitationModeURL {
			label := strings.TrimSpace(op.ToolName)
			if op.ServerName != "" {
				label = op.ServerName + "/" + op.ToolName
			}
			return label + " is waiting for an external browser step"
		}
		return MCPDeferredOperationSummary(op.ServerName, op.ToolName, MCPDeferredStatusWaitingInput, false, "")
	}
	return op.Summary
}

func (op MCPDeferredOperation) AllowsMethod(method string) bool {
	return slices.Contains(op.AllowedMethods, method)
}

func isTerminalMCPDeferredStatus(status string) bool {
	switch status {
	case MCPDeferredStatusCompleted,
		MCPDeferredStatusFailed,
		MCPDeferredStatusCancelled,
		MCPDeferredStatusUnknownOutcome:
		return true
	default:
		return false
	}
}

type CreateMCPDeferredOperationInput struct {
	OperationID          string
	ParentRunID          string
	ParentToolCallID     string
	DispatchAttemptID    string
	ApprovalID           string
	ArgsHash             string
	PreviewHash          string
	MCPServerID          string
	ServerName           string
	ServerTier           MCPServerTier
	ToolName             string
	ExpectedPolicy       string
	PinnedEndpoint       string
	PinnedEndpointHost   string
	CredentialGeneration [32]byte
	AllowedMethods       []string
	SealedTaskID         []byte
	StatusMessage        string
	PollIntervalMS       int64
	NextPollAt           time.Time
	DeadlineAt           time.Time
	Now                  time.Time
}

type CreateMCPDeferredOperationResult struct {
	Operation MCPDeferredOperation
	Replayed  bool
	Events    []Event
}

type MCPDeferredOperationTransitionResult struct {
	Operation         MCPDeferredOperation
	Events            []Event
	ContinuationRunID string
}

type MCPDeferredCustodyCheck struct {
	Authorized      bool
	SessionDeleting bool
	RevokeCode      string
	Operation       MCPDeferredOperation
	Server          MCPServerRecord
}

type RescheduleMCPDeferredPollInput struct {
	OperationID         string
	PollerID            string
	Status              string
	StatusMessage       string
	PollIntervalMS      int64
	TransientErrorCount int
	NextPollAt          time.Time
	DeadlineAt          time.Time
	Now                 time.Time
}

type FinalizeMCPDeferredOperationInput struct {
	OperationID          string
	PollerID             string
	Status               string
	CancelState          string
	CancelReceiptSummary string
	StatusMessage        string
	Summary              string
	ResultJSON           string
	ResultIsError        bool
	ErrorCode            string
	Now                  time.Time
}

func mcpDeferredOperationSelect(sealedExpr string) string {
	return `
	SELECT op.id, op.session_id, op.session_deletion_generation, op.parent_run_id,
		op.parent_tool_call_id, op.dispatch_attempt_id, op.approval_id, op.args_hash, op.preview_hash,
		op.mcp_server_id, op.server_name, op.tool_name, op.expected_policy, op.unattended,
		op.pinned_endpoint, op.pinned_endpoint_host, op.credential_generation, op.allowed_methods_json,
		` + sealedExpr + `,
		op.status, op.cancel_state, COALESCE(op.cancel_requested_at, ''), op.cancel_receipt_summary,
		op.status_message, op.summary, op.result_json, op.result_is_error, op.error_code, op.result_bytes,
		op.poll_interval_ms, op.transient_error_count, op.next_poll_at, op.next_poll_at_ns,
		op.deadline_at, op.deadline_at_ns, COALESCE(op.poll_lease_owner, ''), COALESCE(op.poll_lease_expires_at_ns, 0),
		op.joined,
		COALESCE((SELECT c.id FROM agent_runs c WHERE c.continues_run_id = op.parent_run_id), ''),
		COALESCE((SELECT e.id FROM mcp_elicitation_requests e WHERE e.operation_id = op.id AND e.status = 'pending' LIMIT 1), ''),
		COALESCE((SELECT e.elicitation_mode FROM mcp_elicitation_requests e WHERE e.operation_id = op.id AND e.status = 'pending' LIMIT 1), ''),
		op.created_at, op.updated_at, COALESCE(op.finished_at, '')
	FROM mcp_deferred_operations op`
}

var (
	mcpDeferredOperationPublicSelect   = mcpDeferredOperationSelect("NULL")
	mcpDeferredOperationInternalSelect = mcpDeferredOperationSelect("op.sealed_task_id")
)

func scanMCPDeferredOperation(scan func(...any) error) (MCPDeferredOperation, error) {
	var op MCPDeferredOperation
	var allowedJSON string
	var sealed []byte
	if err := scan(
		&op.ID, &op.SessionID, &op.SessionDeletionGeneration, &op.ParentRunID,
		&op.ParentToolCallID, &op.DispatchAttemptID, &op.ApprovalID, &op.ArgsHash, &op.PreviewHash,
		&op.MCPServerID, &op.ServerName, &op.ToolName, &op.ExpectedPolicy, &op.Unattended,
		&op.PinnedEndpoint, &op.PinnedEndpointHost, &op.CredentialGeneration, &allowedJSON,
		&sealed,
		&op.Status, &op.CancelState, &op.CancelRequestedAt, &op.CancelReceiptSummary,
		&op.StatusMessage, &op.Summary, &op.ResultJSON, &op.ResultIsError, &op.ErrorCode, &op.ResultBytes,
		&op.PollIntervalMS, &op.TransientErrorCount, &op.NextPollAt, &op.NextPollAtNS,
		&op.DeadlineAt, &op.DeadlineAtNS, &op.PollLeaseOwner, &op.PollLeaseExpiresAtNS,
		&op.Joined, &op.ContinuationRunID, &op.PendingElicitationID, &op.PendingElicitationMode, &op.CreatedAt, &op.UpdatedAt, &op.FinishedAt,
	); err != nil {
		return MCPDeferredOperation{}, err
	}
	if len(sealed) > 0 {
		op.SealedTaskID = append([]byte(nil), sealed...)
	}
	if err := json.Unmarshal([]byte(allowedJSON), &op.AllowedMethods); err != nil {
		return MCPDeferredOperation{}, err
	}
	return op, nil
}

// MCPDeferredOperationSummary builds the orchestrator-authored one-line summary
// shown on a remote operation card and in stream events. Never trusts raw model
// or peer prose.
func MCPDeferredOperationSummary(serverName, toolName, status string, resultIsError bool, errorCode string) string {
	label := strings.TrimSpace(toolName)
	if serverName != "" {
		label = serverName + "/" + toolName
	}
	switch status {
	case MCPDeferredStatusPending:
		return label + " started asynchronously"
	case MCPDeferredStatusWorking:
		return label + " is running remotely"
	case MCPDeferredStatusWaitingInput:
		return label + " is waiting for your form input"
	case MCPDeferredStatusCancelRequested:
		return label + " cancellation requested"
	case MCPDeferredStatusCompleted:
		if resultIsError {
			return label + " completed with a tool error"
		}
		return label + " completed"
	case MCPDeferredStatusFailed:
		if errorCode == "unsupported_input_required" {
			return label + " requested interactive input, which is not supported"
		}
		if errorCode != "" {
			return label + " failed (" + errorCode + ")"
		}
		return label + " failed"
	case MCPDeferredStatusCancelled:
		return label + " was cancelled"
	case MCPDeferredStatusUnknownOutcome:
		switch errorCode {
		case "parent_run_ended":
			return label + " was stopped because Turing's turn ended (remote outcome unknown)"
		case "authorization_revoked", "mcp_server_revoked":
			return label + " polling stopped because server authorization changed (remote outcome unknown)"
		case "deadline_exceeded":
			return label + " timed out before completion (remote outcome unknown)"
		case "cancel_raced_completion":
			return label + " cancellation raced with remote completion (remote effect may have occurred)"
		case "cancel_unconfirmed":
			return label + " cancellation could not be confirmed (remote outcome unknown)"
		case "task_expired_or_unknown":
			return label + " handle expired or was unknown on the remote server (remote outcome unknown)"
		case "auth_refused":
			return label + " authentication was refused while polling (remote outcome unknown)"
		default:
			return label + " ended with an unknown remote outcome"
		}
	default:
		return label + " (" + status + ")"
	}
}

func mcpOperationEventPayload(op MCPDeferredOperation) map[string]any {
	payload := map[string]any{
		"operationId":          op.ID,
		"parentRunId":          op.ParentRunID,
		"serverId":             op.MCPServerID,
		"serverName":           op.ServerName,
		"toolName":             op.ToolName,
		"endpointHost":         op.PinnedEndpointHost,
		"state":                op.EffectiveStatus(),
		"cancelState":          op.CancelState,
		"cancelReceiptSummary": op.CancelReceiptSummary,
		"summary":              op.EffectiveSummary(),
		"statusMessage":        op.StatusMessage,
		"resultIsError":        op.ResultIsError,
		"errorCode":            op.ErrorCode,
		"joined":               op.Joined,
		"createdAt":            op.CreatedAt,
		"updatedAt":            op.UpdatedAt,
		"deadlineAt":           op.DeadlineAt,
	}
	if op.PendingElicitationID != "" {
		payload["pendingElicitationId"] = op.PendingElicitationID
	}
	if op.FinishedAt != "" {
		payload["finishedAt"] = op.FinishedAt
	}
	if op.ContinuationRunID != "" {
		payload["continuationRunId"] = op.ContinuationRunID
	}
	return payload
}

// MCPDeferredOperationForToolCall looks up an existing deferred operation for
// the same (parent_run_id, parent_tool_call_id) before tools/call executes so
// a retried call returns its original receipt without repeating tools/call.
func (r *Repository) MCPDeferredOperationForToolCall(ctx context.Context, parentRunID, toolCallID string) (MCPDeferredOperation, bool, error) {
	return mcpDeferredOperationForToolCallTx(ctx, r.db, parentRunID, toolCallID)
}

func mcpDeferredOperationForToolCallTx(ctx context.Context, q rowQuerier, parentRunID, toolCallID string) (MCPDeferredOperation, bool, error) {
	if parentRunID == "" || toolCallID == "" {
		return MCPDeferredOperation{}, false, nil
	}
	op, err := scanMCPDeferredOperation(q.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.parent_run_id = ? AND op.parent_tool_call_id = ?`,
		parentRunID, toolCallID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredOperation{}, false, nil
	}
	if err != nil {
		return MCPDeferredOperation{}, false, err
	}
	return op, true, nil
}

// CanDeferMCPTaskForRun reports whether a live tool call satisfies all MCPP-005
// eligibility gates (local-model attended chat turn, not a continuation, active
// assignment attempt, and remote deferred-polling consent when remote_url).
func (r *Repository) CanDeferMCPTaskForRun(
	ctx context.Context,
	runID string,
	attemptID string,
	serverTier MCPServerTier,
	serverName string,
	serverURL string,
	toolName string,
) (bool, error) {
	if runID == "" || attemptID == "" {
		return false, nil
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	eligible, err := runEligibleForDeferredMCPTx(ctx, tx, runID, attemptID, serverTier, serverName, serverURL, toolName)
	if err != nil {
		return false, err
	}
	return eligible, tx.Commit()
}

func runEligibleForDeferredMCPTx(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	attemptID string,
	serverTier MCPServerTier,
	serverName string,
	serverURL string,
	toolName string,
) (bool, error) {
	if current, err := delegationAssignmentCurrent(ctx, tx, runID, attemptID); err != nil || !current {
		return false, err
	}
	var provider, sessionKind, deletionState string
	var externalAgentName, continuesRunID sql.NullString
	var unattended bool
	err := tx.QueryRowContext(ctx, `
		SELECT r.model_provider, r.external_agent_name, r.continues_run_id,
			s.kind, s.deletion_state, j.unattended
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		JOIN jobs j ON j.run_id = r.id
		WHERE r.id = ?`, runID).
		Scan(&provider, &externalAgentName, &continuesRunID, &sessionKind, &deletionState, &unattended)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if provider != backendegress.LocalProvider ||
		externalAgentName.Valid ||
		continuesRunID.Valid ||
		sessionKind != "chat" ||
		deletionState != "active" ||
		unattended {
		return false, nil
	}
	if serverTier == MCPServerTierRemoteURL {
		allowed, err := runAllowsRemoteMCPTx(ctx, tx, runID, serverName, serverURL, toolName, true)
		if err != nil || !allowed {
			return false, err
		}
	}
	return true, nil
}

// CreateMCPDeferredOperation durably persists an authorized deferred remote
// MCP operation record and appends its mcp.operation.started event in one
// transaction.
func (r *Repository) CreateMCPDeferredOperation(ctx context.Context, input CreateMCPDeferredOperationInput) (CreateMCPDeferredOperationResult, error) {
	if input.OperationID == "" || input.ParentRunID == "" || input.ParentToolCallID == "" || input.DispatchAttemptID == "" {
		return CreateMCPDeferredOperationResult{}, errors.New("operation, run, tool call, and dispatch attempt are required")
	}
	if len(input.SealedTaskID) == 0 {
		return CreateMCPDeferredOperationResult{}, errors.New("sealed task handle is required")
	}
	if input.MCPServerID == "" || input.ServerName == "" || input.ToolName == "" || input.PinnedEndpoint == "" {
		return CreateMCPDeferredOperationResult{}, errors.New("server, tool, and pinned endpoint are required")
	}
	allowedMethods := input.AllowedMethods
	if len(allowedMethods) == 0 {
		allowedMethods = []string{"tasks/get", "tasks/cancel"}
	}
	allowedJSON, err := json.Marshal(allowedMethods)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nextPollAt := input.NextPollAt.UTC()
	if nextPollAt.IsZero() {
		nextPollAt = nowTime.Add(5 * time.Second)
	}
	deadlineAt := input.DeadlineAt.UTC()
	if deadlineAt.IsZero() {
		deadlineAt = nowTime.Add(30 * time.Minute)
	}
	pollIntervalMS := input.PollIntervalMS
	if pollIntervalMS <= 0 {
		pollIntervalMS = 5000
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, found, err := mcpDeferredOperationForToolCallTx(ctx, tx, input.ParentRunID, input.ParentToolCallID); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	} else if found {
		if existing.ArgsHash != input.ArgsHash {
			return CreateMCPDeferredOperationResult{}, ErrMCPDeferredOperationArgumentsChanged
		}
		if err := tx.Commit(); err != nil {
			return CreateMCPDeferredOperationResult{}, err
		}
		return CreateMCPDeferredOperationResult{Operation: existing, Replayed: true}, nil
	}

	eligible, err := runEligibleForDeferredMCPTx(
		ctx, tx,
		input.ParentRunID, input.DispatchAttemptID,
		input.ServerTier, input.ServerName, input.PinnedEndpoint, input.ToolName,
	)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	if !eligible {
		return CreateMCPDeferredOperationResult{}, ErrMCPDeferredOperationIneligible
	}

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_deferred_operations WHERE parent_run_id = ?`, input.ParentRunID).Scan(&count); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	if count >= MaxDeferredOperationsPerRun {
		return CreateMCPDeferredOperationResult{}, ErrMCPDeferredOperationCapReached
	}

	// Re-verify server, endpoint, credential generation, and tool policy inside
	// the write transaction so nothing rotated or disabled underneath creation.
	credGen, currentURL, serverEnabled, err := mcpServerCredentialGenerationTx(ctx, tx, input.MCPServerID)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	if !serverEnabled || currentURL != input.PinnedEndpoint || credGen != input.CredentialGeneration {
		return CreateMCPDeferredOperationResult{}, errors.New("MCP server endpoint or credentials changed before deferred operation persisted")
	}
	var toolOK bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools
			WHERE mcp_server_id = ? AND tool_name = ? AND present = 1 AND enabled = 1 AND policy = ?
		)`, input.MCPServerID, input.ToolName, input.ExpectedPolicy).Scan(&toolOK); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	if !toolOK {
		return CreateMCPDeferredOperationResult{}, errors.New("MCP tool was disabled or its policy changed before deferred operation persisted")
	}

	var sessionID, traceID string
	if err := tx.QueryRowContext(ctx, `SELECT session_id, trace_id FROM agent_runs WHERE id = ?`, input.ParentRunID).Scan(&sessionID, &traceID); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	deletionGen, err := sessionDeletionGeneration(ctx, tx, sessionID)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}

	previewHash := input.PreviewHash
	if previewHash == "" && input.ApprovalID != "" {
		_ = tx.QueryRowContext(ctx, `SELECT preview_hash FROM approval_previews WHERE approval_id = ?`, input.ApprovalID).Scan(&previewHash)
	}

	createdAt := FormatTimestamp(nowTime)
	nextPollAtStr := FormatTimestamp(nextPollAt)
	deadlineAtStr := FormatTimestamp(deadlineAt)
	summary := MCPDeferredOperationSummary(input.ServerName, input.ToolName, MCPDeferredStatusPending, false, "")
	credGenHex := hex.EncodeToString(input.CredentialGeneration[:])

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO mcp_deferred_operations (
			id, session_id, session_deletion_generation, parent_run_id, parent_tool_call_id,
			dispatch_attempt_id, approval_id, args_hash, preview_hash,
			mcp_server_id, server_name, tool_name, expected_policy, unattended,
			pinned_endpoint, pinned_endpoint_host, credential_generation, allowed_methods_json,
			sealed_task_id, status, cancel_state, status_message, summary,
			poll_interval_ms, transient_error_count, next_poll_at, next_poll_at_ns,
			deadline_at, deadline_at_ns, joined, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, 0,
			?, ?, ?, ?,
			?, 'pending', 'none', ?, ?,
			?, 0, ?, ?,
			?, ?, 0, ?, ?
		)
	`,
		input.OperationID, sessionID, deletionGen, input.ParentRunID, input.ParentToolCallID,
		input.DispatchAttemptID, input.ApprovalID, input.ArgsHash, previewHash,
		input.MCPServerID, input.ServerName, input.ToolName, input.ExpectedPolicy,
		input.PinnedEndpoint, input.PinnedEndpointHost, credGenHex, string(allowedJSON),
		input.SealedTaskID, input.StatusMessage, summary,
		pollIntervalMS, nextPollAtStr, nextPollAt.UnixNano(),
		deadlineAtStr, deadlineAt.UnixNano(), createdAt, createdAt,
	); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	payloadJSON, err := json.Marshal(mcpOperationEventPayload(op))
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	startedEvent, err := appendRunEventTx(ctx, tx, sessionID, input.ParentRunID, traceID,
		"mcp.operation.started", string(payloadJSON), createdAt)
	if err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CreateMCPDeferredOperationResult{}, err
	}
	return CreateMCPDeferredOperationResult{
		Operation: op,
		Events:    []Event{startedEvent},
	}, nil
}

// ListMCPDeferredOperations returns every deferred remote MCP operation for an
// active chat session, in creation order, with sealed_task_id omitted.
func (r *Repository) ListMCPDeferredOperations(ctx context.Context, sessionID string) ([]MCPDeferredOperation, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var kind string
	err = tx.QueryRowContext(ctx,
		`SELECT kind FROM sessions WHERE id = ? AND deletion_state = 'active'`, sessionID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && kind != "chat") {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, mcpDeferredOperationPublicSelect+`
		JOIN sessions parent ON parent.id = op.session_id AND parent.deletion_state = 'active'
		WHERE op.session_id = ?
		ORDER BY op.created_at, op.id`, sessionID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	ops := make([]MCPDeferredOperation, 0)
	for rows.Next() {
		op, err := scanMCPDeferredOperation(rows.Scan)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ops, tx.Commit()
}

// GetMCPDeferredOperation returns one public remote MCP operation record,
// unless its owning conversation is missing or being deleted.
func (r *Repository) GetMCPDeferredOperation(ctx context.Context, operationID string) (MCPDeferredOperation, error) {
	op, err := scanMCPDeferredOperation(r.db.QueryRowContext(ctx, mcpDeferredOperationPublicSelect+`
		JOIN sessions parent ON parent.id = op.session_id AND parent.deletion_state = 'active' AND parent.kind = 'chat'
		WHERE op.id = ?`, operationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredOperation{}, ErrMCPDeferredOperationNotFound
	}
	return op, err
}

// CountActiveMCPDeferredOperations returns how many deferred remote MCP
// operations are currently non-terminal across active sessions.
func (r *Repository) CountActiveMCPDeferredOperations(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM mcp_deferred_operations op
		JOIN sessions s ON s.id = op.session_id AND s.deletion_state = 'active'
		WHERE op.status IN ('pending', 'working', 'cancel_requested')`).Scan(&count)
	return count, err
}

// NextMCPDeferredPollTime returns the earliest scheduled poll or deadline
// timestamp among active deferred operations, honoring pacing and backoff for
// pending, working, and cancel_requested operations alike.
func (r *Repository) NextMCPDeferredPollTime(ctx context.Context) (time.Time, bool, error) {
	var hasOversizedPollDelay bool
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM mcp_deferred_operations op
			JOIN sessions s ON s.id = op.session_id AND s.deletion_state = 'active'
			WHERE op.status IN ('pending', 'working', 'cancel_requested')
				AND op.next_poll_at_ns > op.deadline_at_ns
		)`).Scan(&hasOversizedPollDelay); err != nil {
		return time.Time{}, false, err
	}
	if hasOversizedPollDelay {
		return time.Now().UTC(), true, nil
	}
	var earliest sql.NullInt64
	if err := r.db.QueryRowContext(ctx, `
		SELECT MIN(
			CASE
				WHEN EXISTS (
					SELECT 1 FROM mcp_elicitation_requests e
					WHERE e.operation_id = op.id AND e.status = 'pending'
				) AND op.status <> 'cancel_requested' THEN
					MIN(op.deadline_at_ns, COALESCE((SELECT MIN(e.expires_at_ns) FROM mcp_elicitation_requests e WHERE e.operation_id = op.id AND e.status = 'pending'), op.deadline_at_ns))
				WHEN op.deadline_at_ns < op.next_poll_at_ns THEN op.deadline_at_ns
				ELSE op.next_poll_at_ns
			END
		)
		FROM mcp_deferred_operations op
		JOIN sessions s ON s.id = op.session_id AND s.deletion_state = 'active'
		WHERE op.status IN ('pending', 'working', 'cancel_requested')`).Scan(&earliest); err != nil {
		return time.Time{}, false, err
	}
	if !earliest.Valid {
		return time.Time{}, false, nil
	}
	return time.Unix(0, earliest.Int64).UTC(), true, nil
}

// ClaimDueMCPDeferredOperations atomically leases a bounded set of due
// operations for one poller pass, enforcing global and per-server concurrency
// limits and immediately skipping withdrawing sessions.
func (r *Repository) ClaimDueMCPDeferredOperations(
	ctx context.Context,
	pollerID string,
	nowTime time.Time,
	leaseDuration time.Duration,
	maxGlobal int,
	maxPerServer int,
) ([]MCPDeferredOperation, error) {
	if pollerID == "" || maxGlobal <= 0 || maxPerServer <= 0 {
		return nil, nil
	}
	nowTime = nowTime.UTC()
	nowNS := nowTime.UnixNano()
	leaseExpiresNS := nowTime.Add(leaseDuration).UnixNano()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Count currently valid in-flight leases across all pollers.
	activeGlobal := 0
	activePerServer := map[string]int{}
	leaseRows, err := tx.QueryContext(ctx, `
		SELECT mcp_server_id, COUNT(*)
		FROM mcp_deferred_operations
		WHERE status IN ('pending', 'working', 'cancel_requested')
			AND poll_lease_expires_at_ns IS NOT NULL
			AND poll_lease_expires_at_ns > ?
		GROUP BY mcp_server_id`, nowNS)
	if err != nil {
		return nil, err
	}
	for leaseRows.Next() {
		var srvID string
		var cnt int
		if err := leaseRows.Scan(&srvID, &cnt); err != nil {
			return nil, errors.Join(err, leaseRows.Close())
		}
		activePerServer[srvID] = cnt
		activeGlobal += cnt
	}
	if err := errors.Join(leaseRows.Err(), leaseRows.Close()); err != nil {
		return nil, err
	}
	if activeGlobal >= maxGlobal {
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, nil
	}

	rows, err := tx.QueryContext(ctx, mcpDeferredOperationInternalSelect+`
		JOIN sessions s ON s.id = op.session_id
			AND s.deletion_state = 'active'
			AND COALESCE((SELECT lifecycle_version FROM session_deletions WHERE session_id = s.id), 0) = op.session_deletion_generation
		WHERE op.status IN ('pending', 'working', 'cancel_requested')
			AND (op.poll_lease_expires_at_ns IS NULL OR op.poll_lease_expires_at_ns <= ?)
			AND (
				op.deadline_at_ns <= ?
				OR (
					(op.status = 'cancel_requested' OR NOT EXISTS (
						SELECT 1 FROM mcp_elicitation_requests e
						WHERE e.operation_id = op.id AND e.status = 'pending' AND e.expires_at_ns > ?
					))
					AND (op.next_poll_at_ns > op.deadline_at_ns OR op.next_poll_at_ns <= ?)
				)
			)
		ORDER BY
			CASE WHEN op.status = 'cancel_requested' THEN 0 ELSE 1 END,
			op.next_poll_at_ns ASC,
			op.id ASC`,
		nowNS, nowNS, nowNS, nowNS)
	if err != nil {
		return nil, err
	}
	var candidates []MCPDeferredOperation
	for rows.Next() {
		op, err := scanMCPDeferredOperation(rows.Scan)
		if err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		candidates = append(candidates, op)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}

	claimed := make([]MCPDeferredOperation, 0, min(len(candidates), maxGlobal-activeGlobal))
	for _, op := range candidates {
		if activeGlobal >= maxGlobal {
			break
		}
		if activePerServer[op.MCPServerID] >= maxPerServer {
			continue
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET poll_lease_owner = ?, poll_lease_expires_at_ns = ?
			WHERE id = ?
				AND status IN ('pending', 'working', 'cancel_requested')
				AND (poll_lease_expires_at_ns IS NULL OR poll_lease_expires_at_ns <= ?)`,
			pollerID, leaseExpiresNS, op.ID, nowNS)
		if err != nil {
			return nil, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if affected != 1 {
			continue
		}
		op.PollLeaseOwner = pollerID
		op.PollLeaseExpiresAtNS = leaseExpiresNS
		claimed = append(claimed, op)
		activeGlobal++
		activePerServer[op.MCPServerID]++
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return claimed, nil
}

// ReleaseMCPDeferredOperationLease clears a poller lease without changing the
// operation's schedule (used when a poller exits early or ctx is cancelled).
func (r *Repository) ReleaseMCPDeferredOperationLease(ctx context.Context, operationID, pollerID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE mcp_deferred_operations
		SET poll_lease_owner = NULL, poll_lease_expires_at_ns = NULL
		WHERE id = ? AND COALESCE(poll_lease_owner, '') = ?`, operationID, pollerID)
	return err
}

// VerifyMCPDeferredOperationCustody re-checks every operation-authorization
// invariant (including explicit deadline expiry unless allowExpiredCancel is
// true for the single deadline-expiry best-effort cancel) in one read
// transaction BEFORE sending tasks/get or tasks/cancel AND before committing
// any result.
func (r *Repository) VerifyMCPDeferredOperationCustody(
	ctx context.Context,
	operationID string,
	method string,
	nowTime time.Time,
	allowExpiredCancel bool,
) (MCPDeferredCustodyCheck, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}
	defer func() { _ = tx.Rollback() }()

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationInternalSelect+` WHERE op.id = ?`, operationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredCustodyCheck{SessionDeleting: true}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}
	if op.IsTerminal() {
		return MCPDeferredCustodyCheck{Operation: op}, tx.Commit()
	}

	var sessionDeletionState string
	var currentGen int64
	err = tx.QueryRowContext(ctx, `
		SELECT s.deletion_state, COALESCE((SELECT lifecycle_version FROM session_deletions WHERE session_id = s.id), 0)
		FROM sessions s WHERE s.id = ?`, op.SessionID).Scan(&sessionDeletionState, &currentGen)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (sessionDeletionState != "active" || currentGen != op.SessionDeletionGeneration)) {
		return MCPDeferredCustodyCheck{Operation: op, SessionDeleting: true}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}

	if !op.AllowsMethod(method) {
		return MCPDeferredCustodyCheck{Operation: op, RevokeCode: "authorization_revoked"}, tx.Commit()
	}

	var parentStatus string
	err = tx.QueryRowContext(ctx, `SELECT status FROM agent_runs WHERE id = ?`, op.ParentRunID).Scan(&parentStatus)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (parentStatus == lifecycleFailed || parentStatus == lifecycleCancelled)) {
		return MCPDeferredCustodyCheck{Operation: op, RevokeCode: "parent_run_ended"}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}

	server, err := mcpServerByID(ctx, tx, op.MCPServerID)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredCustodyCheck{Operation: op, RevokeCode: "mcp_server_revoked"}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}
	credGen, currentURL, serverEnabled, err := mcpServerCredentialGenerationTx(ctx, tx, op.MCPServerID)
	if err != nil {
		return MCPDeferredCustodyCheck{}, err
	}
	if !serverEnabled || currentURL != op.PinnedEndpoint || hex.EncodeToString(credGen[:]) != op.CredentialGeneration {
		return MCPDeferredCustodyCheck{Operation: op, Server: server, RevokeCode: "authorization_revoked"}, tx.Commit()
	}

	var toolOK bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools
			WHERE mcp_server_id = ? AND tool_name = ? AND present = 1 AND enabled = 1 AND policy = ?
		)`, op.MCPServerID, op.ToolName, op.ExpectedPolicy).Scan(&toolOK); err != nil {
		return MCPDeferredCustodyCheck{}, err
	}
	if !toolOK {
		return MCPDeferredCustodyCheck{Operation: op, Server: server, RevokeCode: "authorization_revoked"}, tx.Commit()
	}

	if server.Tier == MCPServerTierRemoteURL {
		allowed, err := runAllowsRemoteMCPTx(ctx, tx, op.ParentRunID, op.ServerName, currentURL, op.ToolName, true)
		if err != nil {
			return MCPDeferredCustodyCheck{}, err
		}
		if !allowed {
			return MCPDeferredCustodyCheck{Operation: op, Server: server, RevokeCode: "authorization_revoked"}, tx.Commit()
		}
	}

	if !allowExpiredCancel && nowTime.UTC().UnixNano() >= op.DeadlineAtNS {
		return MCPDeferredCustodyCheck{Operation: op, Server: server, RevokeCode: "deadline_exceeded"}, tx.Commit()
	}

	return MCPDeferredCustodyCheck{
		Authorized: true,
		Operation:  op,
		Server:     server,
	}, tx.Commit()
}

// RescheduleMCPDeferredOperationPoll updates an in-flight operation's next
// poll timestamp, status message, and deadline (capped by TTL), emitting
// mcp.operation.updated whenever the displayed state changes.
func (r *Repository) RescheduleMCPDeferredOperationPoll(ctx context.Context, input RescheduleMCPDeferredPollInput) (MCPDeferredOperationTransitionResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && op.IsTerminal()) {
		return MCPDeferredOperationTransitionResult{Operation: op}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, op.SessionID, op.ParentRunID, op.SessionDeletionGeneration)
	if err != nil || !active {
		return MCPDeferredOperationTransitionResult{Operation: op}, err
	}

	nextStatus := input.Status
	if nextStatus == "" {
		nextStatus = MCPDeferredStatusWorking
	}
	// Never regress cancel_requested back to working/pending.
	if op.Status == MCPDeferredStatusCancelRequested {
		nextStatus = MCPDeferredStatusCancelRequested
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	updatedAt := FormatTimestamp(nowTime)
	nextPollAt := input.NextPollAt.UTC()
	// If a user requested cancel while our ordinary tasks/get poll was in
	// flight and tasks/cancel has not been sent yet, keep next_poll_at due
	// immediately instead of deferring the cancel behind the ordinary poll
	// interval.
	if op.Status == MCPDeferredStatusCancelRequested &&
		op.CancelState == MCPDeferredCancelRequested &&
		input.Status != MCPDeferredStatusCancelRequested {
		if nowTime.Before(nextPollAt) {
			nextPollAt = nowTime
		}
	}
	deadlineAt := input.DeadlineAt.UTC()
	if deadlineAt.IsZero() || deadlineAt.UnixNano() > op.DeadlineAtNS {
		deadlineAt = time.Unix(0, op.DeadlineAtNS).UTC()
	}
	summary := MCPDeferredOperationSummary(op.ServerName, op.ToolName, nextStatus, false, "")
	if op.Status == MCPDeferredStatusCancelRequested && op.Summary != "" {
		summary = op.Summary
	}

	changed := op.Status != nextStatus || op.StatusMessage != input.StatusMessage || op.Summary != summary
	res, err := tx.ExecContext(ctx, `
		UPDATE mcp_deferred_operations
		SET status = ?, status_message = ?, summary = ?,
			poll_interval_ms = ?, transient_error_count = ?,
			next_poll_at = ?, next_poll_at_ns = ?,
			deadline_at = ?, deadline_at_ns = ?,
			poll_lease_owner = NULL, poll_lease_expires_at_ns = NULL,
			updated_at = ?
		WHERE id = ?
			AND status IN ('pending', 'working', 'cancel_requested')
			AND (? = '' OR COALESCE(poll_lease_owner, '') = ?)`,
		nextStatus, input.StatusMessage, summary,
		input.PollIntervalMS, input.TransientErrorCount,
		FormatTimestamp(nextPollAt), nextPollAt.UnixNano(),
		FormatTimestamp(deadlineAt), deadlineAt.UnixNano(),
		updatedAt, input.OperationID, input.PollerID, input.PollerID)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	if affected == 0 {
		latest, readErr := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
			mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
		if readErr != nil {
			return MCPDeferredOperationTransitionResult{}, readErr
		}
		return MCPDeferredOperationTransitionResult{Operation: latest}, tx.Commit()
	}

	updated, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	var events []Event
	if changed {
		payloadJSON, err := json.Marshal(mcpOperationEventPayload(updated))
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, err
		}
		ev, err := appendRunEventTx(ctx, tx, op.SessionID, op.ParentRunID, traceID,
			"mcp.operation.updated", string(payloadJSON), updatedAt)
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, err
		}
		events = append(events, ev)
	}
	if err := tx.Commit(); err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	return MCPDeferredOperationTransitionResult{Operation: updated, Events: events}, nil
}

// RequestCancelMCPDeferredOperation marks a non-terminal operation
// cancel_requested in SQLite and attempts to claim its poll lease for
// cancelOwner so the RPC handler and background poller never dispatch duplicate
// concurrent tasks/cancel calls. Returns (result, alreadyTerminal,
// acquiredLease, err).
func (r *Repository) RequestCancelMCPDeferredOperation(
	ctx context.Context,
	operationID string,
	cancelOwner string,
	leaseDuration time.Duration,
	nowTime time.Time,
) (MCPDeferredOperationTransitionResult, bool, bool, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowTime = nowTime.UTC()
	nowNS := nowTime.UnixNano()
	leaseExpiresNS := nowTime.Add(leaseDuration).UnixNano()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	defer func() { _ = tx.Rollback() }()

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx, mcpDeferredOperationPublicSelect+`
		JOIN sessions parent ON parent.id = op.session_id AND parent.deletion_state = 'active' AND parent.kind = 'chat'
		WHERE op.id = ?`, operationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredOperationTransitionResult{}, false, false, ErrMCPDeferredOperationNotFound
	}
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	if op.IsTerminal() {
		if err := tx.Commit(); err != nil {
			return MCPDeferredOperationTransitionResult{}, false, false, err
		}
		return MCPDeferredOperationTransitionResult{Operation: op}, true, false, nil
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, op.SessionID, op.ParentRunID, op.SessionDeletionGeneration)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	if !active {
		return MCPDeferredOperationTransitionResult{}, false, false, ErrMCPDeferredOperationNotFound
	}

	ts := FormatTimestamp(nowTime)
	summary := MCPDeferredOperationSummary(op.ServerName, op.ToolName, MCPDeferredStatusCancelRequested, false, "")
	receipt := op.CancelReceiptSummary
	cancelState := op.CancelState
	if op.Status != MCPDeferredStatusCancelRequested {
		cancelState = MCPDeferredCancelRequested
		receipt = "Cancellation requested; notifying the remote server."
	}
	cancelRequestedAt := op.CancelRequestedAt
	if cancelRequestedAt == "" {
		cancelRequestedAt = ts
	}

	canAcquireLease := cancelOwner != "" && (op.PollLeaseExpiresAtNS == 0 || op.PollLeaseExpiresAtNS <= nowNS)
	nextPollAt := ts
	nextPollAtNS := nowNS
	if op.Status == MCPDeferredStatusCancelRequested && op.CancelState == MCPDeferredCancelAcknowledged {
		// Preserve existing paced confirmation schedule on duplicate cancel calls.
		nextPollAt = op.NextPollAt
		nextPollAtNS = op.NextPollAtNS
	}

	if canAcquireLease {
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET status = 'cancel_requested',
				cancel_state = ?,
				cancel_requested_at = ?,
				cancel_receipt_summary = ?,
				summary = ?,
				next_poll_at = ?,
				next_poll_at_ns = ?,
				poll_lease_owner = ?,
				poll_lease_expires_at_ns = ?,
				updated_at = ?
			WHERE id = ? AND status IN ('pending', 'working', 'cancel_requested')`,
			cancelState, cancelRequestedAt, receipt, summary,
			nextPollAt, nextPollAtNS, cancelOwner, leaseExpiresNS, ts, operationID); err != nil {
			return MCPDeferredOperationTransitionResult{}, false, false, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET status = 'cancel_requested',
				cancel_state = ?,
				cancel_requested_at = ?,
				cancel_receipt_summary = ?,
				summary = ?,
				next_poll_at = ?,
				next_poll_at_ns = ?,
				updated_at = ?
			WHERE id = ? AND status IN ('pending', 'working', 'cancel_requested')`,
			cancelState, cancelRequestedAt, receipt, summary,
			nextPollAt, nextPollAtNS, ts, operationID); err != nil {
			return MCPDeferredOperationTransitionResult{}, false, false, err
		}
	}
	elicitEvents, err := cancelPendingMCPElicitationsForOperationTx(ctx, tx, operationID, "Remote operation cancellation was requested.", ts)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	updated, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, operationID).Scan)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	var events []Event
	events = append(events, elicitEvents...)
	if op.Status != MCPDeferredStatusCancelRequested {
		payloadJSON, err := json.Marshal(mcpOperationEventPayload(updated))
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, false, false, err
		}
		ev, err := appendRunEventTx(ctx, tx, op.SessionID, op.ParentRunID, traceID,
			"mcp.operation.updated", string(payloadJSON), ts)
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, false, false, err
		}
		events = append(events, ev)
	}
	if err := tx.Commit(); err != nil {
		return MCPDeferredOperationTransitionResult{}, false, false, err
	}
	return MCPDeferredOperationTransitionResult{Operation: updated, Events: events}, false, canAcquireLease, nil
}

// RecordMCPDeferredCancelAcknowledged records that the remote peer accepted
// tasks/cancel without yet proving terminal cancellation (remote work may still
// complete).
func (r *Repository) RecordMCPDeferredCancelAcknowledged(
	ctx context.Context,
	operationID string,
	pollerID string,
	receiptSummary string,
	nextPollAt time.Time,
	deadlineAt time.Time,
	pollIntervalMS int64,
	nowTime time.Time,
) (MCPDeferredOperationTransitionResult, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowTime = nowTime.UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, operationID).Scan)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && op.IsTerminal()) {
		return MCPDeferredOperationTransitionResult{Operation: op}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, op.SessionID, op.ParentRunID, op.SessionDeletionGeneration)
	if err != nil || !active {
		return MCPDeferredOperationTransitionResult{Operation: op}, err
	}
	ts := FormatTimestamp(nowTime)
	if deadlineAt.IsZero() || deadlineAt.UnixNano() > op.DeadlineAtNS {
		deadlineAt = time.Unix(0, op.DeadlineAtNS).UTC()
	}
	if nextPollAt.IsZero() {
		nextPollAt = nowTime.Add(5 * time.Second)
	}
	if pollIntervalMS <= 0 {
		pollIntervalMS = op.PollIntervalMS
	}

	changed := op.CancelState != MCPDeferredCancelAcknowledged || op.CancelReceiptSummary != receiptSummary
	res, err := tx.ExecContext(ctx, `
		UPDATE mcp_deferred_operations
		SET cancel_state = 'acknowledged',
			cancel_receipt_summary = ?,
			poll_interval_ms = ?,
			next_poll_at = ?,
			next_poll_at_ns = ?,
			deadline_at = ?,
			deadline_at_ns = ?,
			poll_lease_owner = NULL,
			poll_lease_expires_at_ns = NULL,
			updated_at = ?
		WHERE id = ?
			AND status = 'cancel_requested'
			AND (? = '' OR COALESCE(poll_lease_owner, '') = ?)`,
		receiptSummary, pollIntervalMS,
		FormatTimestamp(nextPollAt.UTC()), nextPollAt.UTC().UnixNano(),
		FormatTimestamp(deadlineAt.UTC()), deadlineAt.UTC().UnixNano(),
		ts, operationID, pollerID, pollerID)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	if affected == 0 {
		latest, readErr := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
			mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, operationID).Scan)
		if readErr != nil {
			return MCPDeferredOperationTransitionResult{}, readErr
		}
		return MCPDeferredOperationTransitionResult{Operation: latest}, tx.Commit()
	}
	updated, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, operationID).Scan)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	var events []Event
	if changed {
		payloadJSON, err := json.Marshal(mcpOperationEventPayload(updated))
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, err
		}
		ev, err := appendRunEventTx(ctx, tx, op.SessionID, op.ParentRunID, traceID,
			"mcp.operation.updated", string(payloadJSON), ts)
		if err != nil {
			return MCPDeferredOperationTransitionResult{}, err
		}
		events = append(events, ev)
	}
	if err := tx.Commit(); err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	return MCPDeferredOperationTransitionResult{Operation: updated, Events: events}, nil
}

// FinalizeMCPDeferredOperation is the single guarded terminal writer for a
// deferred remote MCP operation. It verifies session ownership/generation,
// preserves local cancellation intent if a cancel raced with remote completion,
// purges sealed_task_id, appends mcp.operation.updated, and runs maybeJoinTx in
// the same transaction so mixed delegations + remote MCP operations join
// exactly once.
func (r *Repository) FinalizeMCPDeferredOperation(ctx context.Context, input FinalizeMCPDeferredOperationInput) (MCPDeferredOperationTransitionResult, error) {
	if !isTerminalMCPDeferredStatus(input.Status) {
		return MCPDeferredOperationTransitionResult{}, fmt.Errorf("invalid terminal remote operation status %q", input.Status)
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	op, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPDeferredOperationTransitionResult{}, tx.Commit()
	}
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	if op.IsTerminal() {
		if err := tx.Commit(); err != nil {
			return MCPDeferredOperationTransitionResult{}, err
		}
		return MCPDeferredOperationTransitionResult{Operation: op}, nil
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, op.SessionID, op.ParentRunID, op.SessionDeletionGeneration)
	if err != nil || !active {
		// Session is deleting/withdrawn: commit no result and emit no event.
		return MCPDeferredOperationTransitionResult{Operation: op}, err
	}

	status := input.Status
	cancelState := input.CancelState
	if cancelState == "" {
		cancelState = op.CancelState
	}
	cancelReceipt := input.CancelReceiptSummary
	if cancelReceipt == "" {
		cancelReceipt = op.CancelReceiptSummary
	}
	errorCode := input.ErrorCode
	resultJSON := input.ResultJSON
	resultIsError := input.ResultIsError
	if len(resultJSON) > maxDeferredStoredResultBytes {
		resultJSON = utf8Prefix(resultJSON, maxDeferredStoredResultBytes)
	}

	// Preserve local cancellation/abandonment: if cancel was already requested
	// and the remote task still reported completed, NEVER mark it completed.
	if op.Status == MCPDeferredStatusCancelRequested && status == MCPDeferredStatusCompleted {
		status = MCPDeferredStatusUnknownOutcome
		cancelState = MCPDeferredCancelUncertain
		errorCode = "cancel_raced_completion"
		resultJSON = ""
		resultIsError = false
		cancelReceipt = "Cancellation was requested, but the remote server reported the task completed; the remote effect may have occurred."
	}

	// A terminal operation must never retain an in-progress cancellation state
	// (`requested` or `acknowledged`). Resolve it honestly to `uncertain` (or
	// `confirmed` if remote confirmed `cancelled`).
	if cancelState == MCPDeferredCancelRequested || cancelState == MCPDeferredCancelAcknowledged {
		switch status {
		case MCPDeferredStatusCancelled:
			cancelState = MCPDeferredCancelConfirmed
			if input.CancelReceiptSummary == "" {
				cancelReceipt = "Remote server confirmed the operation was cancelled."
			}
		case MCPDeferredStatusFailed:
			cancelState = MCPDeferredCancelUncertain
			if input.CancelReceiptSummary == "" {
				cancelReceipt = "Cancellation was requested, and the remote operation ended in failure."
			}
		default:
			cancelState = MCPDeferredCancelUncertain
			if input.CancelReceiptSummary == "" {
				cancelReceipt = "Cancellation was requested, but confirmation did not complete; the remote outcome is unknown."
			}
		}
	}

	summary := input.Summary
	if summary == "" {
		summary = MCPDeferredOperationSummary(op.ServerName, op.ToolName, status, resultIsError, errorCode)
	}
	ts := FormatTimestamp(nowTime)

	res, err := tx.ExecContext(ctx, `
		UPDATE mcp_deferred_operations
		SET status = ?,
			cancel_state = ?,
			cancel_receipt_summary = ?,
			status_message = ?,
			summary = ?,
			result_json = ?,
			result_is_error = ?,
			error_code = ?,
			result_bytes = ?,
			sealed_task_id = NULL,
			poll_lease_owner = NULL,
			poll_lease_expires_at_ns = NULL,
			updated_at = ?,
			finished_at = ?
		WHERE id = ?
			AND status IN ('pending', 'working', 'cancel_requested')
			AND (? = '' OR COALESCE(poll_lease_owner, '') = ?)`,
		status, cancelState, cancelReceipt, input.StatusMessage, summary,
		resultJSON, resultIsError, errorCode, len(resultJSON),
		ts, ts, input.OperationID, input.PollerID, input.PollerID)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	if affected == 0 {
		latest, readErr := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
			mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
		if readErr != nil {
			return MCPDeferredOperationTransitionResult{}, readErr
		}
		return MCPDeferredOperationTransitionResult{Operation: latest}, tx.Commit()
	}

	elicitEvents, err := cancelPendingMCPElicitationsForOperationTx(ctx, tx, input.OperationID, "Remote operation reached a terminal state.", ts)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	updated, err := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
		mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	payloadJSON, err := json.Marshal(mcpOperationEventPayload(updated))
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	updatedEvent, err := appendRunEventTx(ctx, tx, op.SessionID, op.ParentRunID, traceID,
		"mcp.operation.updated", string(payloadJSON), ts)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	events := append(elicitEvents, updatedEvent)

	continuationRunID, joinedEvents, err := maybeJoinTx(ctx, tx, op.ParentRunID)
	if err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	events = append(events, joinedEvents...)
	if continuationRunID != "" {
		updated.Joined = true
		updated.ContinuationRunID = continuationRunID
	}

	if err := tx.Commit(); err != nil {
		return MCPDeferredOperationTransitionResult{}, err
	}
	return MCPDeferredOperationTransitionResult{
		Operation:         updated,
		Events:            events,
		ContinuationRunID: continuationRunID,
	}, nil
}

func deferredOpSessionActiveTx(ctx context.Context, tx *sql.Tx, sessionID, parentRunID string, expectedGen int64) (bool, string, error) {
	var deletionState, traceID string
	var currentGen int64
	err := tx.QueryRowContext(ctx, `
		SELECT s.deletion_state,
			COALESCE((SELECT lifecycle_version FROM session_deletions WHERE session_id = s.id), 0),
			r.trace_id
		FROM sessions s
		JOIN agent_runs r ON r.session_id = s.id AND r.id = ?
		WHERE s.id = ?`, parentRunID, sessionID).Scan(&deletionState, &currentGen, &traceID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return deletionState == "active" && currentGen == expectedGen, traceID, nil
}

// abandonMCPDeferredOperationsTx runs inside applyRunTransitionTx whenever a
// parent run fails or is cancelled. Every non-terminal deferred remote MCP
// operation owned by runID is immediately marked unknown_outcome, its sealed
// task handle is purged, continuation is suppressed (joined = 1), and
// mcp.operation.finished is appended while the session is active.
func abandonMCPDeferredOperationsTx(ctx context.Context, tx *sql.Tx, parentRunID, at string) ([]Event, error) {
	rows, err := tx.QueryContext(ctx, mcpDeferredOperationPublicSelect+`
		WHERE op.parent_run_id = ?
			AND op.status IN ('pending', 'working', 'cancel_requested')
		ORDER BY op.created_at, op.id`, parentRunID)
	if err != nil {
		return nil, err
	}
	var pending []MCPDeferredOperation
	for rows.Next() {
		op, err := scanMCPDeferredOperation(rows.Scan)
		if err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		pending = append(pending, op)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if len(pending) == 0 {
		return nil, nil
	}

	var sessionID, deletionState, traceID string
	if err := tx.QueryRowContext(ctx, `
		SELECT s.id, s.deletion_state, r.trace_id
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		WHERE r.id = ?`, parentRunID).Scan(&sessionID, &deletionState, &traceID); err != nil {
		return nil, err
	}

	var events []Event
	var labels []string
	for _, op := range pending {
		summary := MCPDeferredOperationSummary(op.ServerName, op.ToolName, MCPDeferredStatusUnknownOutcome, false, "parent_run_ended")
		cancelState := op.CancelState
		cancelReceipt := op.CancelReceiptSummary
		if cancelState == MCPDeferredCancelRequested || cancelState == MCPDeferredCancelAcknowledged {
			cancelState = MCPDeferredCancelUncertain
			cancelReceipt = "Turing's turn ended before cancellation was confirmed; the remote outcome is unknown."
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET status = 'unknown_outcome',
				cancel_state = ?,
				cancel_receipt_summary = ?,
				error_code = 'parent_run_ended',
				summary = ?,
				sealed_task_id = NULL,
				poll_lease_owner = NULL,
				poll_lease_expires_at_ns = NULL,
				joined = 1,
				updated_at = ?,
				finished_at = ?
			WHERE id = ?`,
			cancelState, cancelReceipt, summary, at, at, op.ID); err != nil {
			return nil, err
		}
		elicitEvents, err := cancelPendingMCPElicitationsForOperationTx(ctx, tx, op.ID, "Parent turn ended before form input was completed.", at)
		if err != nil {
			return nil, err
		}
		events = append(events, elicitEvents...)
		op.Status = MCPDeferredStatusUnknownOutcome
		op.PendingElicitationID = ""
		op.CancelState = cancelState
		op.CancelReceiptSummary = cancelReceipt
		op.ErrorCode = "parent_run_ended"
		op.Summary = summary
		op.Joined = true
		op.UpdatedAt = at
		op.FinishedAt = at

		label := op.ServerName + "/" + op.ToolName
		if !slices.Contains(labels, label) {
			labels = append(labels, label)
		}
		if deletionState == "active" {
			payloadJSON, err := json.Marshal(mcpOperationEventPayload(op))
			if err != nil {
				return nil, err
			}
			ev, err := appendRunEventTx(ctx, tx, sessionID, parentRunID, traceID,
				"mcp.operation.finished", string(payloadJSON), at)
			if err != nil {
				return nil, err
			}
			events = append(events, ev)
			auditPayload, err := json.Marshal(map[string]any{
				"serverName":   op.ServerName,
				"toolName":     op.ToolName,
				"endpointHost": op.PinnedEndpointHost,
				"status":       op.Status,
				"errorCode":    op.ErrorCode,
			})
			if err != nil {
				return nil, err
			}
			if err := recordAuditTx(ctx, tx, parentRunID, "system", "", "mcp.operation.finished", op.ID, string(auditPayload)); err != nil {
				return nil, err
			}
		}
	}
	if deletionState == "active" && len(labels) > 0 {
		if err := insertSessionMessageTx(ctx, tx, sessionID, "system", backendegress.DelegationNoticeContentType,
			"Turing's turn ended before these remote MCP operations finished, so polling was stopped (remote outcome unknown): "+
				strings.Join(labels, ", ")+"."); err != nil {
			return nil, err
		}
	}
	return events, nil
}

func hasMCPDeferredOperationsTx(ctx context.Context, tx *sql.Tx, runID string) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM mcp_deferred_operations WHERE parent_run_id = ?)`, runID).Scan(&exists)
	return exists, err
}

func joinedMCPDeferredOperationsTx(ctx context.Context, tx *sql.Tx, parentRunID string) ([]MCPDeferredOperation, error) {
	rows, err := tx.QueryContext(ctx, mcpDeferredOperationPublicSelect+`
		WHERE op.parent_run_id = ? AND op.joined = 0
		ORDER BY op.created_at, op.id`, parentRunID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ops []MCPDeferredOperation
	for rows.Next() {
		op, err := scanMCPDeferredOperation(rows.Scan)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	return ops, rows.Err()
}
