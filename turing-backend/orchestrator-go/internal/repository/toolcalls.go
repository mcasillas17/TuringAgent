package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

var (
	ErrToolCallConflict          = errors.New("tool call conflict")
	ErrToolCallNotFound          = errors.New("tool call not found")
	ErrToolCallInvalidTransition = errors.New("tool call transition is invalid")
	// ErrToolAuthorizationFenced reports that tool or approval authorization
	// lost a race against cancellation, terminalization, ownership loss, state
	// version advance, or session deletion inside the authorization transaction.
	ErrToolAuthorizationFenced = errors.New("tool authorization fenced")
	// ErrToolNotSelected reports that a tool lies outside the run's enforced
	// frozen tool selection.
	ErrToolNotSelected = errors.New("tool is not selected for this run")
)

// ToolAuthorizationFence is the transactional guard checked inside the same
// SQLite transaction that records a tool call and/or creates an approval
// (TUR-025). Active run lifecycle (running/waiting_approval) and active
// session/parent deletion state are always enforced.
type ToolAuthorizationFence struct {
	ExpectedStateVersion int64
	WorkerID             string
	AssignmentAttemptID  string
}

func isActiveRunLifecycle(lifecycle string) bool {
	return lifecycle == lifecycleRunning || lifecycle == lifecycleWaitingApproval
}

// checkToolAuthorizationFenceTx verifies inside tx that runID is still active,
// its session (and any parent session) is not deleting, its state version has
// not moved past ExpectedStateVersion, and its worker/attempt ownership still
// matches. Any mismatch fails closed with ErrToolAuthorizationFenced.
func checkToolAuthorizationFenceTx(ctx context.Context, tx *sql.Tx, runID string, fence ToolAuthorizationFence) (runRow, error) {
	row, err := readRunRow(ctx, tx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, ErrRunNotActive)
	}
	if err != nil {
		return runRow{}, err
	}
	if err := requireActiveSessionTx(ctx, tx, row.sessionID); err != nil {
		if errors.Is(err, ErrSessionDeleting) || errors.Is(err, ErrSessionNotFound) {
			return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, err)
		}
		return runRow{}, err
	}
	if !isActiveRunLifecycle(row.lifecycle) {
		return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, ErrRunNotActive)
	}
	if fence.ExpectedStateVersion > 0 && row.stateVersion != fence.ExpectedStateVersion {
		return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, ErrRunTransitionConflict)
	}
	if fence.WorkerID != "" && row.workerID != fence.WorkerID {
		return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, ErrRunTransitionConflict)
	}
	if fence.AssignmentAttemptID != "" && row.attemptID != fence.AssignmentAttemptID {
		return runRow{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, ErrRunTransitionConflict)
	}
	return row, nil
}

type ToolCallRecord struct {
	ToolCallID      string
	RunID           string
	Status          string
	ApprovalID      string
	ModelToolCallID string
}

type ToolCallBeforeResult struct {
	Record           ToolCallRecord
	Inserted         bool
	DelegationEvents []Event
}

type ToolCallBeforeEvent struct {
	SessionID   string
	TraceID     string
	Type        string
	PayloadJSON string
}

type ToolCallAfterRecord struct {
	ToolCallID      string
	RunID           string
	ServerName      string
	ToolName        string
	ModelToolCallID string
	ArgsHash        string
	WorkerID        string
	Status          string
	ResultSummary   string
	ErrorCode       string
	ErrorMessage    string
	DurationMS      int64
}

func (r *Repository) RecordToolCallBefore(ctx context.Context, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string) error {
	_, err := r.RecordToolCallBeforeNew(ctx, record, agentID, serverName, toolName, argsJSON, argsHash)
	return err
}

func (r *Repository) RecordToolCallBeforeNew(ctx context.Context, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string) (ToolCallBeforeResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ToolCallBeforeResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := recordToolCallBeforeTx(ctx, tx, record, agentID, serverName, toolName, argsJSON, argsHash)
	if err != nil {
		return ToolCallBeforeResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ToolCallBeforeResult{}, err
	}
	return result, nil
}

func (r *Repository) RecordToolCallBeforeWithEvent(ctx context.Context, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string, eventInput ToolCallBeforeEvent) (ToolCallBeforeResult, Event, error) {
	return r.recordToolCallBeforeWithEvent(ctx, record, agentID, serverName, toolName, argsJSON, argsHash, eventInput, nil)
}

// RecordToolCallBeforeWithEventFenced records a tool-before row and its
// lifecycle event in the same transaction that verifies active run/session
// lifecycle, state version, and worker/attempt ownership (TUR-025).
func (r *Repository) RecordToolCallBeforeWithEventFenced(ctx context.Context, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string, eventInput ToolCallBeforeEvent, fence ToolAuthorizationFence) (ToolCallBeforeResult, Event, error) {
	return r.recordToolCallBeforeWithEvent(ctx, record, agentID, serverName, toolName, argsJSON, argsHash, eventInput, &fence)
}

func (r *Repository) recordToolCallBeforeWithEvent(ctx context.Context, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string, eventInput ToolCallBeforeEvent, fence *ToolAuthorizationFence) (ToolCallBeforeResult, Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ToolCallBeforeResult{}, Event{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if fence != nil {
		if _, err := checkToolAuthorizationFenceTx(ctx, tx, record.RunID, *fence); err != nil {
			return ToolCallBeforeResult{}, Event{}, err
		}
	}
	result, err := recordToolCallBeforeTx(ctx, tx, record, agentID, serverName, toolName, argsJSON, argsHash)
	if err != nil {
		return ToolCallBeforeResult{}, Event{}, err
	}
	exists, err := toolCallEventExistsTx(ctx, tx, result.Record.RunID, eventInput.Type, result.Record.ToolCallID)
	if err != nil {
		return ToolCallBeforeResult{}, Event{}, err
	}
	var event Event
	createdAt := now()
	if !exists {
		event, err = appendRunEventTx(ctx, tx, eventInput.SessionID, result.Record.RunID, eventInput.TraceID, eventInput.Type, eventInput.PayloadJSON, createdAt)
		if err != nil {
			return ToolCallBeforeResult{}, Event{}, err
		}
	}
	if result.Inserted {
		delegationEvents, err := reportDelegationTx(ctx, tx, result.Record.RunID, createdAt)
		if err != nil {
			return ToolCallBeforeResult{}, Event{}, err
		}
		result.DelegationEvents = delegationEvents
	}
	if err := tx.Commit(); err != nil {
		return ToolCallBeforeResult{}, Event{}, err
	}
	return result, event, nil
}

func recordToolCallBeforeTx(ctx context.Context, tx *sql.Tx, record ToolCallRecord, agentID string, serverName string, toolName string, argsJSON string, argsHash string) (ToolCallBeforeResult, error) {
	status := record.Status
	if status == "" {
		status = "requested"
	}
	var existingRunID, existingAgentID, existingServerName, existingToolName, existingArgsHash, existingStatus string
	var existingModelToolCallID, existingApprovalID sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT run_id, agent_id, server_name, tool_name, args_hash, model_tool_call_id, status, approval_id
		FROM tool_calls WHERE id = ?
	`, record.ToolCallID).Scan(
		&existingRunID, &existingAgentID, &existingServerName, &existingToolName,
		&existingArgsHash, &existingModelToolCallID, &existingStatus, &existingApprovalID,
	)
	if err == nil {
		if existingRunID == record.RunID && existingAgentID == agentID && existingServerName == serverName && existingToolName == toolName && existingArgsHash == argsHash && nullableStringValue(existingModelToolCallID) == record.ModelToolCallID {
			record.Status = existingStatus
			record.ApprovalID = nullableStringValue(existingApprovalID)
			return ToolCallBeforeResult{Record: record}, nil
		}
		return ToolCallBeforeResult{}, ErrToolCallConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return ToolCallBeforeResult{}, err
	}
	var approvalID any
	if record.ApprovalID != "" {
		approvalID = record.ApprovalID
	}
	mcpServerID, err := lookupMCPServerIDByNameTx(ctx, tx, serverName)
	if err != nil {
		return ToolCallBeforeResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, model_tool_call_id, args_json, args_hash, status, approval_id, mcp_server_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, record.ToolCallID, record.RunID, agentID, serverName, toolName, nullableText(record.ModelToolCallID), argsJSON, argsHash, status, approvalID, mcpServerID, now()); err != nil {
		return ToolCallBeforeResult{}, err
	}
	if status == "allowed" {
		if err := recordToolCallFlowTaintTx(ctx, tx, record.RunID, serverName, toolName, mcpServerID); err != nil {
			return ToolCallBeforeResult{}, err
		}
	}
	record.Status = status
	return ToolCallBeforeResult{Record: record, Inserted: true}, nil
}

// lookupMCPServerIDByNameTx resolves serverName to its *current*
// mcp_servers row id, at the exact moment a tool_calls row is inserted —
// never reused from an earlier read, and never simply the name itself.
// This is the immutable identity binding a later approval for this call
// relies on (see ApprovalRecord.MCPServerID/approvalByID and
// ApprovalEnforcer.ConsumeApprovalForThirdParty): a server name can be
// freely reused after its original row is deleted and a new, unrelated
// server registered under that same name, but this column, once written,
// never silently repoints to the new one — DeleteMcpServer's own
// ON DELETE SET NULL only ever clears it. Returns nil (SQL NULL) for a
// pseudo-server name ("skills", "integrations" — neither ever has an
// mcp_servers row at all) or any other name that does not currently
// resolve to one, exactly the same fail-closed state a genuinely deleted
// server's future tool calls are left in.
func lookupMCPServerIDByNameTx(ctx context.Context, tx *sql.Tx, serverName string) (any, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM mcp_servers WHERE name = ?`, serverName).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return id, nil
}

func toolCallEventExistsTx(ctx context.Context, tx *sql.Tx, runID string, eventType string, toolCallID string) (bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT payload_json FROM events WHERE run_id = ? AND type = ?`, runID, eventType)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var payloadJSON string
		if err := rows.Scan(&payloadJSON); err != nil {
			return false, err
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return false, err
		}
		if recordedToolCallID, _ := payload["toolCallId"].(string); recordedToolCallID == toolCallID {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (r *Repository) RecordToolCallAfterWithEvent(ctx context.Context, record ToolCallAfterRecord, eventType string, payloadJSON string) (bool, Event, error) {
	if record.Status == "" {
		record.Status = "completed"
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, Event{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var serverName, toolName, argsHash, currentStatus, resultSummary, errorCode, errorMessage, runStatus, sessionID, traceID, workerID string
	var toolCompletedAt, runFinishedAt string
	var modelToolCallID, approvalID, mcpServerID sql.NullString
	var durationMS int64
	err = tx.QueryRowContext(ctx, `
		SELECT tc.server_name, tc.tool_name, tc.args_hash, tc.model_tool_call_id, tc.status,
			tc.approval_id, tc.mcp_server_id, COALESCE(tc.result_summary, ''), COALESCE(tc.error_code, ''), COALESCE(tc.error_message, ''), COALESCE(tc.duration_ms, 0),
			ar.status, ar.session_id, ar.trace_id, COALESCE(ar.worker_id, ''),
			COALESCE(tc.completed_at, ''), COALESCE(ar.finished_at, '')
		FROM tool_calls tc
		JOIN agent_runs ar ON ar.id = tc.run_id
		WHERE tc.id = ? AND tc.run_id = ?
	`, record.ToolCallID, record.RunID).Scan(
		&serverName, &toolName, &argsHash, &modelToolCallID, &currentStatus, &approvalID, &mcpServerID,
		&resultSummary, &errorCode, &errorMessage, &durationMS,
		&runStatus, &sessionID, &traceID, &workerID, &toolCompletedAt, &runFinishedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return false, Event{}, ErrToolCallNotFound
	}
	if err != nil {
		return false, Event{}, err
	}
	if serverName != record.ServerName || toolName != record.ToolName || nullableStringValue(modelToolCallID) != record.ModelToolCallID {
		return false, Event{}, ErrToolCallInvalidTransition
	}
	if record.ArgsHash != "" && argsHash != record.ArgsHash {
		return false, Event{}, ErrToolCallInvalidTransition
	}
	if record.WorkerID != "" && workerID != record.WorkerID {
		return false, Event{}, ErrToolCallInvalidTransition
	}
	cleanup, err := terminalApprovalCleanupAllowed(ctx, tx, approvalID, currentStatus, record.Status)
	if err != nil {
		return false, Event{}, err
	}
	if cleanup {
		if err := tx.Commit(); err != nil {
			return false, Event{}, err
		}
		return false, Event{}, nil
	}
	safeCleanup, err := terminalSafeToolCallCleanupAllowed(ctx, tx, approvalID, currentStatus, runStatus, workerID, resultSummary, toolCompletedAt, runFinishedAt, record)
	if err != nil {
		return false, Event{}, err
	}
	if safeCleanup {
		if err := tx.Commit(); err != nil {
			return false, Event{}, err
		}
		return false, Event{}, nil
	}
	committedCorrection, err := terminalCommittedToolCallCorrectionAllowed(
		ctx, tx, approvalID, currentStatus, runStatus, workerID, toolCompletedAt, runFinishedAt, record,
	)
	if err != nil {
		return false, Event{}, err
	}
	if committedCorrection {
		result, err := tx.ExecContext(ctx, `
			UPDATE tool_calls
			SET status = 'completed', result_summary = ?, error_code = NULL, error_message = NULL,
				duration_ms = ?, completed_at = ?
			WHERE id = ? AND run_id = ? AND status = 'failed'
		`, nullableText(record.ResultSummary), record.DurationMS, now(), record.ToolCallID, record.RunID)
		if err != nil {
			return false, Event{}, err
		}
		if err := expectOneRowErr(result, ErrToolCallInvalidTransition); err != nil {
			return false, Event{}, err
		}
		event, err := appendRunEventTx(ctx, tx, sessionID, record.RunID, traceID, eventType, payloadJSON, now())
		if err != nil {
			return false, Event{}, err
		}
		if err := tx.Commit(); err != nil {
			return false, Event{}, err
		}
		return true, event, nil
	}
	if !isOpenToolCallStatus(currentStatus) {
		if currentStatus == record.Status && resultSummary == record.ResultSummary && errorCode == record.ErrorCode && errorMessage == record.ErrorMessage && durationMS == record.DurationMS {
			if err := tx.Commit(); err != nil {
				return false, Event{}, err
			}
			return false, Event{}, nil
		}
		return false, Event{}, ErrToolCallInvalidTransition
	}
	if record.Status == "completed" && !toolCallCanComplete(currentStatus) {
		return false, Event{}, ErrToolCallInvalidTransition
	}
	// Recovering is included: a tool call reported by a worker whose ownership
	// became uncertain is the side-effect evidence recovery needs most.
	if runStatus != lifecycleRunning && runStatus != lifecycleWaitingApproval && runStatus != lifecycleRecovering {
		return false, Event{}, ErrToolCallInvalidTransition
	}
	if currentStatus == "approval_required" && record.Status == "completed" {
		if err := approvalAllowsCompletion(ctx, tx, approvalID); err != nil {
			return false, Event{}, err
		}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE tool_calls
		SET status = ?, result_summary = ?, error_code = ?, error_message = ?, duration_ms = ?, completed_at = ?
		WHERE id = ? AND run_id = ? AND status IN ('requested', 'allowed', 'approval_required')
	`, record.Status, nullableText(record.ResultSummary), nullableText(record.ErrorCode), nullableText(record.ErrorMessage), record.DurationMS, now(), record.ToolCallID, record.RunID)
	if err != nil {
		return false, Event{}, err
	}
	if err := expectOneRowErr(result, ErrToolCallInvalidTransition); err != nil {
		return false, Event{}, err
	}
	if record.Status == "completed" {
		var srvID any
		if mcpServerID.Valid {
			srvID = mcpServerID.String
		}
		if err := recordToolCallFlowTaintTx(ctx, tx, record.RunID, serverName, toolName, srvID); err != nil {
			return false, Event{}, err
		}
	}
	event, err := appendRunEventTx(ctx, tx, sessionID, record.RunID, traceID, eventType, payloadJSON, now())
	if err != nil {
		return false, Event{}, err
	}
	if err := tx.Commit(); err != nil {
		return false, Event{}, err
	}
	return true, event, nil
}

func approvalAllowsCompletion(ctx context.Context, tx *sql.Tx, approvalID sql.NullString) error {
	if !approvalID.Valid {
		return ErrToolCallInvalidTransition
	}
	var approvalStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM approvals WHERE id = ?`, approvalID.String).Scan(&approvalStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrToolCallInvalidTransition
		}
		return err
	}
	if approvalStatus != "consumed" {
		return ErrToolCallInvalidTransition
	}
	return nil
}

// marshalToolLifecyclePayload builds a tool-call lifecycle projection.
//
// category is an allowlisted outcome class, not a sentence. The old "error"
// key carried whatever a provider, a tool server, or a worker said, and that
// string was published to clients; a closed category says the same useful thing
// — this failed, or policy refused it — with nothing to smuggle.
func marshalToolLifecyclePayload(toolCallID string, serverName string, toolName string, category runoutcome.Reason) (string, error) {
	payload := map[string]any{
		"toolCallId": toolCallID,
		"toolName":   toolName,
	}
	if serverName != "" {
		payload["serverName"] = serverName
	}
	if category != "" && category != runoutcome.ReasonNone {
		payload["category"] = string(category)
	}
	return marshalEventPayload(payload)
}

// marshalEventPayload is the one place a durable event payload is encoded, so
// no writer has to remember to convert the error.
func marshalEventPayload(payload map[string]any) (string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func isOpenToolCallStatus(status string) bool {
	switch status {
	case "requested", "allowed", "approval_required":
		return true
	default:
		return false
	}
}

func terminalApprovalCleanupAllowed(ctx context.Context, tx *sql.Tx, approvalID sql.NullString, currentStatus string, recordStatus string) (bool, error) {
	if recordStatus != "failed" || !approvalID.Valid {
		return false, nil
	}
	var approvalStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM approvals WHERE id = ?`, approvalID.String).Scan(&approvalStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return (currentStatus == "denied" && approvalStatus == "denied") ||
		(currentStatus == "failed" && approvalStatus == "expired"), nil
}

func terminalSafeToolCallCleanupAllowed(ctx context.Context, tx *sql.Tx, approvalID sql.NullString, currentStatus string, runStatus string, workerID string, resultSummary string, toolCompletedAt string, runFinishedAt string, record ToolCallAfterRecord) (bool, error) {
	if approvalID.Valid ||
		currentStatus != "failed" ||
		record.Status != "failed" ||
		record.WorkerID == "" ||
		record.WorkerID != workerID ||
		record.ResultSummary != resultSummary ||
		toolCompletedAt == "" ||
		toolCompletedAt != runFinishedAt {
		return false, nil
	}
	switch runStatus {
	case "completed", "failed", "cancelled":
	default:
		return false, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload_json FROM events WHERE run_id = ? AND type = 'tool.call.failed'`, record.RunID)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var payloadJSON string
		if err := rows.Scan(&payloadJSON); err != nil {
			return false, err
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return false, err
		}
		if toolCallID, _ := payload["toolCallId"].(string); toolCallID == record.ToolCallID {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return false, nil
}

func terminalCommittedToolCallCorrectionAllowed(ctx context.Context, tx *sql.Tx, approvalID sql.NullString, currentStatus string, runStatus string, workerID string, toolCompletedAt string, runFinishedAt string, record ToolCallAfterRecord) (bool, error) {
	if !approvalID.Valid ||
		currentStatus != "failed" ||
		record.Status != "completed" ||
		record.WorkerID == "" ||
		record.WorkerID != workerID ||
		toolCompletedAt == "" ||
		toolCompletedAt != runFinishedAt {
		return false, nil
	}
	switch runStatus {
	case "completed", "failed", "cancelled":
	default:
		return false, nil
	}
	if err := approvalAllowsCompletion(ctx, tx, approvalID); err != nil {
		if errors.Is(err, ErrToolCallInvalidTransition) {
			return false, nil
		}
		return false, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload_json FROM events WHERE run_id = ? AND type = 'tool.call.failed'`, record.RunID)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var payloadJSON string
		if err := rows.Scan(&payloadJSON); err != nil {
			return false, err
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return false, err
		}
		if toolCallID, _ := payload["toolCallId"].(string); toolCallID == record.ToolCallID {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return false, nil
}

func toolCallCanComplete(status string) bool {
	return status == "allowed" || status == "approval_required"
}

func nullableStringValue(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}
