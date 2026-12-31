package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

var ErrDelegationNotFound = errors.New("delegation not found")

// DelegationRecord is a delegation as its card shows it.
type DelegationRecord struct {
	ID                  string
	ParentSessionID     string
	ParentRunID         string
	RootRunID           string
	ChildSessionID      string
	ChildRunID          string
	ActiveRunID         string
	ProfileID           string
	DisplayName         string
	Emoji               string
	AskedByDelegationID string
	AskedByProfileID    string
	AskedByDisplayName  string
	AskedByEmoji        string
	Depth               int
	// Task is what Turing (or a peer specialist) asked for, as the model wrote
	// it; empty for a delegation made before it was recorded.
	Task string
	// State is the child run's status, with recovering shown as running.
	State string
	// ApprovalID is the approval the task is waiting on, while it waits.
	ApprovalID string
	// ErrorCode is how a failed or cancelled task ended.
	ErrorCode string
	// Joined says the task's result went back to its parent's conversation,
	// and ContinuationRunID is the run that answered from it.
	Joined            bool
	ContinuationRunID string
	CreatedAt         string
	FinishedAt        string
	// Summary is one line in the orchestrator's words, never a model's.
	Summary string
	// EgressTools are the tools that leave the machine the task asked
	// consent for; EgressConsent is where that consent stands (pending,
	// granted, declined, or empty when none was needed); EgressRequired says
	// declining ends the task.
	EgressTools               []string
	EgressConsent             string
	EgressRequired            bool
	ExternalAgentID           string
	ExternalAgentName         string
	ExternalAgentEndpointHost string
	Model                     string
	// AGT-003 structured planning, scope, handoff artifacts, and correlation.
	SelectedTools   []string
	HandoffFiles    []string
	HandoffState    string
	ReturnArtifacts []string
	TraceID         string
	StepSummary     string
	ToolCallCount   int

	resultRunID      string
	handoffFilesJSON string
	outcomeReason    string
	waitingOnPeers   bool
}

// delegationViewSelect reads delegations as their cards show them. The
// specialist's name comes from the job its task was frozen into, so a later
// edit to the profile does not rewrite it. Effective run state follows
// COALESCE(d.result_run_id, d.child_run_id) so a specialist continuation
// synthesizing brokered team.ask replies drives the card honestly.
const delegationViewSelect = `
	SELECT d.id, d.parent_session_id, d.parent_run_id, d.root_run_id,
		d.child_session_id, d.child_run_id, COALESCE(d.result_run_id, d.child_run_id),
		COALESCE(d.result_run_id, ''),
		d.profile_id,
		COALESCE(json_extract(job.payload_json, '$.agentProfile.displayName'), d.profile_id),
		COALESCE(json_extract(job.payload_json, '$.agentProfile.emoji'), ''),
		COALESCE(d.asked_by_delegation_id, ''),
		COALESCE(asker.profile_id, ''),
		COALESCE(json_extract(asker_job.payload_json, '$.agentProfile.displayName'), COALESCE(asker.profile_id, '')),
		COALESCE(json_extract(asker_job.payload_json, '$.agentProfile.emoji'), ''),
		d.depth,
		d.task, eff.status, eff.outcome_reason,
		CASE eff.status
			WHEN 'failed' THEN COALESCE(eff.error_code, '')
			WHEN 'cancelled' THEN COALESCE(eff.cancellation_reason, '')
			ELSE COALESCE(d.error_code, '') END,
		CASE WHEN eff.status = 'waiting_approval' THEN COALESCE((
			SELECT a.id FROM approvals a WHERE a.run_id = eff.id AND a.status = 'pending'
			ORDER BY a.created_at DESC, a.id DESC LIMIT 1), '') ELSE '' END,
		d.joined,
		COALESCE((SELECT c.id FROM agent_runs c WHERE c.continues_run_id = d.parent_run_id), ''),
		d.created_at, COALESCE(eff.finished_at, COALESCE(d.finished_at, '')),
		d.egress_tools_json, d.egress_consent, d.egress_required,
		COALESCE(json_extract(job.payload_json, '$.externalAgent.agentId'), ''),
		COALESCE(json_extract(job.payload_json, '$.externalAgent.displayName'), ''),
		COALESCE(json_extract(job.payload_json, '$.externalAgent.baseUrl'), ''),
		eff.model_name,
		COALESCE(json_extract(job.payload_json, '$.selectedTools'), '[]'),
		d.handoff_files_json,
		d.handoff_state,
		COALESCE(root_run.trace_id, eff.trace_id),
		(SELECT COUNT(*) FROM tool_calls tc
			WHERE tc.run_id = d.child_run_id
				OR (d.result_run_id IS NOT NULL AND tc.run_id = d.result_run_id)),
		CASE WHEN d.result_run_id IS NULL AND eff.status = 'completed' AND EXISTS (
			SELECT 1 FROM delegations sub WHERE sub.parent_run_id = d.child_run_id AND sub.joined = 0
		) THEN 1 ELSE 0 END
	FROM delegations d
	JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
	LEFT JOIN agent_runs root_run ON root_run.id = d.root_run_id
	LEFT JOIN jobs job ON job.run_id = d.child_run_id
	LEFT JOIN delegations asker ON asker.id = d.asked_by_delegation_id
	LEFT JOIN jobs asker_job ON asker_job.run_id = asker.child_run_id`

func scanDelegationRecord(scan func(...any) error) (DelegationRecord, error) {
	var record DelegationRecord
	var status, egressToolsJSON, externalBaseURL, selectedToolsJSON string
	var waitingOnPeers int
	if err := scan(&record.ID, &record.ParentSessionID, &record.ParentRunID, &record.RootRunID,
		&record.ChildSessionID, &record.ChildRunID, &record.ActiveRunID, &record.resultRunID,
		&record.ProfileID, &record.DisplayName, &record.Emoji,
		&record.AskedByDelegationID, &record.AskedByProfileID, &record.AskedByDisplayName, &record.AskedByEmoji,
		&record.Depth,
		&record.Task, &status, &record.outcomeReason,
		&record.ErrorCode, &record.ApprovalID, &record.Joined, &record.ContinuationRunID,
		&record.CreatedAt, &record.FinishedAt, &egressToolsJSON, &record.EgressConsent, &record.EgressRequired,
		&record.ExternalAgentID, &record.ExternalAgentName, &externalBaseURL, &record.Model,
		&selectedToolsJSON, &record.handoffFilesJSON, &record.HandoffState, &record.TraceID, &record.ToolCallCount,
		&waitingOnPeers); err != nil {
		return DelegationRecord{}, err
	}
	if externalBaseURL != "" {
		record.ExternalAgentEndpointHost = ExternalAgentEndpointHost(externalBaseURL)
	}
	if err := json.Unmarshal([]byte(egressToolsJSON), &record.EgressTools); err != nil {
		return DelegationRecord{}, err
	}
	if selectedToolsJSON != "" && selectedToolsJSON != "null" {
		if err := json.Unmarshal([]byte(selectedToolsJSON), &record.SelectedTools); err != nil {
			return DelegationRecord{}, err
		}
	}
	if record.handoffFilesJSON != "" && record.handoffFilesJSON != "null" {
		if err := json.Unmarshal([]byte(record.handoffFilesJSON), &record.HandoffFiles); err != nil {
			return DelegationRecord{}, err
		}
	}
	record.waitingOnPeers = waitingOnPeers == 1
	if record.waitingOnPeers {
		record.State = lifecycleRunning
		record.FinishedAt = ""
		record.Summary = specialistName(record.Emoji, record.DisplayName) + " is waiting on peers"
	} else if stoppedState, stoppedReason, stoppedCode, ok := stoppedWaitingDelegationOutcome(status, record.ErrorCode); ok {
		record.State = stoppedState
		record.outcomeReason = stoppedReason
		record.ErrorCode = stoppedCode
		record.Summary = delegationSummaryFor(record.Emoji, record.DisplayName, record.State, record.outcomeReason, record.ErrorCode, record.ExternalAgentName)
	} else {
		record.State = displayedState(status, record.EgressConsent)
		record.Summary = delegationSummaryFor(record.Emoji, record.DisplayName, record.State, record.outcomeReason, record.ErrorCode, record.ExternalAgentName)
	}
	record.StepSummary = delegationStepSummary(record)
	return record, nil
}

func populateDelegationReturnArtifacts(ctx context.Context, q rowsQuerier, record *DelegationRecord) error {
	// Return artifacts are promoted strictly on joined, completed root-turn
	// delegations (never brokered team.ask children and never before join),
	// sharing DelegationReturnMaxFiles across the turn's delegations through
	// the exact same planner used by maybeJoinTx and ContinuationReturnHandoffs.
	if !record.Joined || record.State != lifecycleCompleted ||
		record.ContinuationRunID == "" || record.AskedByDelegationID != "" || record.Depth != 1 {
		record.ReturnArtifacts = nil
		record.StepSummary = delegationStepSummary(*record)
		return nil
	}
	byID, err := joinedTurnReturnArtifactsByDelegation(ctx, q, record.ParentSessionID, record.ParentRunID, record.ContinuationRunID)
	if err != nil {
		return err
	}
	record.ReturnArtifacts = byID[record.ID]
	record.StepSummary = delegationStepSummary(*record)
	return nil
}

func populateDelegationsReturnArtifacts(ctx context.Context, q rowsQuerier, records []DelegationRecord) error {
	type turnKey struct {
		parentSessionID   string
		parentRunID       string
		continuationRunID string
	}
	cache := make(map[turnKey]map[string][]string)
	for i := range records {
		rec := &records[i]
		if !rec.Joined || rec.State != lifecycleCompleted ||
			rec.ContinuationRunID == "" || rec.AskedByDelegationID != "" || rec.Depth != 1 {
			rec.ReturnArtifacts = nil
			rec.StepSummary = delegationStepSummary(*rec)
			continue
		}
		key := turnKey{
			parentSessionID:   rec.ParentSessionID,
			parentRunID:       rec.ParentRunID,
			continuationRunID: rec.ContinuationRunID,
		}
		byID, ok := cache[key]
		if !ok {
			var err error
			byID, err = joinedTurnReturnArtifactsByDelegation(ctx, q, key.parentSessionID, key.parentRunID, key.continuationRunID)
			if err != nil {
				return err
			}
			cache[key] = byID
		}
		rec.ReturnArtifacts = byID[rec.ID]
		rec.StepSummary = delegationStepSummary(*rec)
	}
	return nil
}

func delegationStepSummary(record DelegationRecord) string {
	switch {
	case record.HandoffState == DelegationHandoffStatePending &&
		(record.State == lifecycleQueued || record.State == DelegationWaitingConsent):
		if len(record.HandoffFiles) == 1 {
			return "Preparing 1 handoff file"
		}
		if len(record.HandoffFiles) > 1 {
			return fmt.Sprintf("Preparing %d handoff files", len(record.HandoffFiles))
		}
		return "Preparing sandbox handoff"
	case record.HandoffState == DelegationHandoffStateFailed && record.State == lifecycleFailed:
		return "Sandbox handoff failed"
	case record.State == DelegationWaitingConsent:
		if record.ExternalAgentID != "" && len(record.EgressTools) > 0 {
			return "Awaiting consent for remote agent and egress tools"
		}
		if record.ExternalAgentID != "" {
			return "Awaiting consent for remote agent"
		}
		return "Awaiting consent for egress tools"
	case record.State == lifecycleQueued:
		if len(record.HandoffFiles) > 0 && record.HandoffState == DelegationHandoffStateReady {
			return "Handoff ready · queued for specialist"
		}
		return "Queued for specialist"
	case record.waitingOnPeers:
		return "Waiting on peer specialist"
	case record.State == lifecycleWaitingApproval:
		return "Awaiting approval for tool action"
	case record.State == lifecycleRunning:
		if record.ActiveRunID != "" && record.ActiveRunID != record.ChildRunID {
			return "Synthesizing peer results"
		}
		if record.ToolCallCount == 1 {
			return "Executing (1 tool call)"
		}
		if record.ToolCallCount > 1 {
			return fmt.Sprintf("Executing (%d tool calls)", record.ToolCallCount)
		}
		return "Executing delegated task"
	case record.State == lifecycleCompleted:
		if record.Joined {
			if len(record.ReturnArtifacts) == 1 {
				return "Handed back with 1 artifact"
			}
			if len(record.ReturnArtifacts) > 1 {
				return fmt.Sprintf("Handed back with %d artifacts", len(record.ReturnArtifacts))
			}
			return "Handed back to parent turn"
		}
		if len(record.ReturnArtifacts) == 1 {
			return "Completed with 1 artifact · awaiting join"
		}
		if len(record.ReturnArtifacts) > 1 {
			return fmt.Sprintf("Completed with %d artifacts · awaiting join", len(record.ReturnArtifacts))
		}
		return "Completed · awaiting join"
	case record.State == lifecycleCancelled:
		return "Stopped"
	default:
		return "Failed"
	}
}

// stoppedWaitingDelegationOutcome projects a delegation whose initial run had
// already completed while waiting on peer asks, and which was then stopped
// before a specialist continuation ran.
func stoppedWaitingDelegationOutcome(runStatus, delegationErrorCode string) (state, outcomeReason, code string, stopped bool) {
	if runStatus != lifecycleCompleted {
		return "", "", "", false
	}
	switch delegationErrorCode {
	case runoutcome.CodeParentRunEnded:
		return lifecycleCancelled, string(runoutcome.ReasonAbandoned), delegationErrorCode, true
	case runoutcome.CodeUserCancelled:
		return lifecycleCancelled, string(runoutcome.ReasonUserCancelled), delegationErrorCode, true
	default:
		return "", "", "", false
	}
}

// ListDelegations is every task a conversation delegated, in the order they
// were asked for. A conversation that does not exist, is being deleted, or is
// a specialist's own is not found. The check and the read are one snapshot, so
// a deletion beginning between them cannot leak what it is withdrawing.
func (r *Repository) ListDelegations(ctx context.Context, parentSessionID string) ([]DelegationRecord, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var kind string
	err = tx.QueryRowContext(ctx,
		`SELECT kind FROM sessions WHERE id = ? AND deletion_state = 'active'`, parentSessionID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && kind != "chat") {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	records, err := activeDelegationsTx(ctx, tx, parentSessionID)
	if err != nil {
		return nil, err
	}
	return records, tx.Commit()
}

// activeDelegationsTx reads a conversation's delegations, and none while the
// conversation is being deleted.
func activeDelegationsTx(ctx context.Context, tx *sql.Tx, parentSessionID string) ([]DelegationRecord, error) {
	rows, err := tx.QueryContext(ctx, delegationViewSelect+`
		JOIN sessions parent ON parent.id = d.parent_session_id AND parent.deletion_state = 'active'
		WHERE d.parent_session_id = ? ORDER BY d.created_at, d.id`, parentSessionID)
	if err != nil {
		return nil, err
	}
	records := []DelegationRecord{}
	for rows.Next() {
		record, err := scanDelegationRecord(rows.Scan)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		records = append(records, record)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if err := populateDelegationsReturnArtifacts(ctx, tx, records); err != nil {
		return nil, err
	}
	return records, nil
}

// GetDelegation is one delegation, unless its conversation is being deleted.
func (r *Repository) GetDelegation(ctx context.Context, delegationID string) (DelegationRecord, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return DelegationRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	record, err := scanDelegationRecord(tx.QueryRowContext(ctx, delegationViewSelect+`
		JOIN sessions parent ON parent.id = d.parent_session_id AND parent.deletion_state = 'active'
		WHERE d.id = ?`, delegationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return DelegationRecord{}, ErrDelegationNotFound
	}
	if err != nil {
		return DelegationRecord{}, err
	}
	if err := populateDelegationReturnArtifacts(ctx, tx, &record); err != nil {
		return DelegationRecord{}, err
	}
	return record, tx.Commit()
}

func delegationByChildRunTx(ctx context.Context, tx *sql.Tx, childRunID string) (DelegationRecord, bool, error) {
	// Resolve by indexed unique keys first so non-delegation runs never scan
	// agent_runs through a COALESCE join.
	var delegationID string
	err := tx.QueryRowContext(ctx, `SELECT id FROM delegations WHERE child_run_id = ?`, childRunID).Scan(&delegationID)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `SELECT id FROM delegations WHERE result_run_id = ?`, childRunID).Scan(&delegationID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return DelegationRecord{}, false, nil
	}
	if err != nil {
		return DelegationRecord{}, false, err
	}
	record, err := scanDelegationRecord(tx.QueryRowContext(ctx, delegationViewSelect+`
		WHERE d.id = ?`, delegationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return DelegationRecord{}, false, nil
	}
	if err != nil {
		return DelegationRecord{}, false, err
	}
	if err := populateDelegationReturnArtifacts(ctx, tx, &record); err != nil {
		return DelegationRecord{}, false, err
	}
	return record, true, nil
}

// displayedState is a task's run status as a card shows it, given where its
// consent stands: a run whose worker is being recovered is still working, as
// far as anyone watching can tell, and a queued one held for consent waits
// for the user.
func displayedState(status, consent string) string {
	switch {
	case status == lifecycleRecovering:
		return lifecycleRunning
	case status == lifecycleQueued && consent == egressConsentPending:
		return DelegationWaitingConsent
	}
	return status
}

func delegationStatePhraseFor(state, outcomeReason, code, externalAgentName string) string {
	switch state {
	case lifecycleQueued:
		return "is queued"
	case DelegationWaitingConsent:
		return "is waiting for your consent"
	case lifecycleRunning:
		return "is working"
	case lifecycleWaitingApproval:
		return "is waiting for your approval"
	case lifecycleCompleted:
		return "completed"
	case lifecycleCancelled:
		switch {
		case outcomeReason == string(runoutcome.ReasonUserCancelled):
			return "was cancelled by you"
		case code == runoutcome.CodeParentRunEnded:
			return "was stopped because Turing's turn ended"
		case code == runoutcome.CodeEgressConsentDeclined:
			if externalAgentName != "" {
				return "was not run because you declined sending it to " + externalAgentName
			}
			return "was not run because you declined the tools it needs"
		case code == runoutcome.CodeProfileGrantRevoked:
			return "was not run because its profile was disabled or changed"
		}
		return "was cancelled (" + code + ")"
	default:
		return "failed (" + code + ")"
	}
}

func delegationSummaryFor(emoji, displayName, state, outcomeReason, code, externalAgentName string) string {
	return specialistName(emoji, displayName) + " " + delegationStatePhraseFor(state, outcomeReason, code, externalAgentName)
}

func specialistName(emoji, displayName string) string {
	return strings.TrimSpace(emoji + " " + displayName)
}

// delegationUpdatedTx reports a task's change of state on its parent's
// stream, in the transaction that made it: one delegation.updated whenever
// what the task's card shows changes. Recovering shows as running, so losing
// and regaining a worker reports nothing. Once the parent's conversation is
// being deleted its stream takes no new event, so nothing is reported; the
// transition itself still commits.
func delegationUpdatedTx(ctx context.Context, tx *sql.Tx, runID, from, to, at string) ([]Event, error) {
	// A run's transition leaves its consent as it was, so only the status
	// can change what the card shows.
	if displayedState(from, "") == displayedState(to, "") {
		return nil, nil
	}
	return reportDelegationTx(ctx, tx, runID, at)
}

// reportDelegationTx appends one delegation.updated carrying the card of the
// task runID runs as it now stands, unless runID is no task or its parent's
// conversation is being deleted.
func reportDelegationTx(ctx context.Context, tx *sql.Tx, runID, at string) ([]Event, error) {
	record, found, err := delegationByChildRunTx(ctx, tx, runID)
	if err != nil || !found {
		return nil, err
	}
	eventRunID := record.RootRunID
	if eventRunID == "" {
		eventRunID = record.ParentRunID
	}
	var deletionState, traceID string
	if err := tx.QueryRowContext(ctx, `
		SELECT session.deletion_state, run.trace_id FROM agent_runs run
		JOIN sessions session ON session.id = run.session_id WHERE run.id = ?`, eventRunID).
		Scan(&deletionState, &traceID); err != nil {
		return nil, err
	}
	if deletionState != "active" {
		return nil, nil
	}
	payload := map[string]any{
		"delegationId":   record.ID,
		"parentRunId":    record.ParentRunID,
		"rootRunId":      eventRunID,
		"childRunId":     record.ChildRunID,
		"activeRunId":    record.ActiveRunID,
		"childSessionId": record.ChildSessionID,
		"profileId":      record.ProfileID,
		"displayName":    record.DisplayName,
		"emoji":          record.Emoji,
		"state":          record.State,
		"summary":        record.Summary,
		"stepSummary":    record.StepSummary,
		"traceId":        traceID,
		"selectedTools":  append([]string{}, record.SelectedTools...),
		"handoffFiles":   append([]string{}, record.HandoffFiles...),
		"handoffState":   record.HandoffState,
		"toolCallCount":  record.ToolCallCount,
		"egressTools":    append([]string{}, record.EgressTools...),
		"egressConsent":  record.EgressConsent,
		"egressRequired": record.EgressRequired,
		"model":          record.Model,
		"depth":          record.Depth,
	}
	if len(record.ReturnArtifacts) > 0 {
		payload["returnArtifacts"] = append([]string{}, record.ReturnArtifacts...)
	}
	if record.ErrorCode != "" {
		payload["errorCode"] = record.ErrorCode
	}
	if record.AskedByDelegationID != "" {
		payload["askedByDelegationId"] = record.AskedByDelegationID
		payload["askedByProfileId"] = record.AskedByProfileID
		payload["askedByDisplayName"] = record.AskedByDisplayName
		payload["askedByEmoji"] = record.AskedByEmoji
	}
	if record.ExternalAgentID != "" {
		payload["externalAgentId"] = record.ExternalAgentID
		payload["externalAgentName"] = record.ExternalAgentName
		payload["externalAgentEndpointHost"] = record.ExternalAgentEndpointHost
	}
	if record.ApprovalID != "" {
		payload["approvalId"] = record.ApprovalID
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	event, err := appendRunEventTx(ctx, tx, record.ParentSessionID, eventRunID, traceID,
		"delegation.updated", string(payloadJSON), at)
	if err != nil {
		return nil, err
	}
	return []Event{event}, nil
}

// ActiveDelegationChildRunIDs returns the active run IDs of unjoined
// delegations spawned under parentRunID (including brokered team.ask
// descendants and specialist continuations). Used by terminal flush barriers
// (TUR-011) so buffered child deltas flush before a parent failure or
// cancellation stops delegated tasks.
func (r *Repository) ActiveDelegationChildRunIDs(ctx context.Context, parentRunID string) ([]string, error) {
	if parentRunID == "" {
		return nil, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(d.result_run_id, d.child_run_id)
		FROM delegations d
		JOIN agent_runs r ON r.id = COALESCE(d.result_run_id, d.child_run_id)
		WHERE (d.parent_run_id = ? OR d.root_run_id = ?)
		  AND d.joined = 0
		  AND r.status IN ('running', 'waiting_approval')
		ORDER BY d.created_at, d.id
	`, parentRunID, parentRunID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var childRunIDs []string
	for rows.Next() {
		var childRunID string
		if err := rows.Scan(&childRunID); err != nil {
			return nil, err
		}
		childRunIDs = append(childRunIDs, childRunID)
	}
	return childRunIDs, rows.Err()
}

// stopDelegatedTasksTx stops the tasks a run delegated (and recursively any
// brokered team.ask sub-tasks under them) that have not finished, inside the
// transaction in which the run failed or was cancelled. Each is cancelled as
// the orchestrator giving up on it, never as the user's doing, and reports its
// own last state. While a root chat conversation is active, one notice there
// says whose work was stopped; a conversation being deleted takes no new
// message. Nothing is joined: only a completed run is.
//
// It returns every stopped run across the subtree, which a worker may still be
// executing, and every event the stopping appended, in any session.
func stopDelegatedTasksTx(ctx context.Context, tx *sql.Tx, runID string) ([]string, []Event, error) {
	// Fast-path O(1) index probe so runs that never delegated skip joining
	// agent_runs altogether.
	var hasChildren bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM delegations WHERE parent_run_id = ?)`, runID).Scan(&hasChildren); err != nil {
		return nil, nil, err
	}
	if !hasChildren {
		return nil, nil, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.child_run_id,
			COALESCE(d.result_run_id, d.child_run_id),
			eff.status,
			CASE WHEN d.result_run_id IS NULL AND eff.status = 'completed' AND EXISTS (
				SELECT 1 FROM delegations sub WHERE sub.parent_run_id = d.child_run_id AND sub.joined = 0
			) THEN 1 ELSE 0 END,
			COALESCE(json_extract(job.payload_json, '$.agentProfile.displayName'), d.profile_id),
			COALESCE(json_extract(job.payload_json, '$.agentProfile.emoji'), '')
		FROM delegations d
		JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
		LEFT JOIN jobs job ON job.run_id = d.child_run_id
		WHERE d.parent_run_id = ?
			AND (
				eff.status NOT IN ('completed', 'failed', 'cancelled')
				OR (d.result_run_id IS NULL AND eff.status = 'completed' AND EXISTS (
					SELECT 1 FROM delegations sub WHERE sub.parent_run_id = d.child_run_id AND sub.joined = 0
				))
			)
		ORDER BY d.created_at, d.id`, runID)
	if err != nil {
		return nil, nil, err
	}
	type childStop struct {
		delegationID   string
		childRunID     string
		effRunID       string
		waitingOnPeers bool
	}
	var targets []childStop
	var names []string
	for rows.Next() {
		var item childStop
		var effStatus, displayName, emoji string
		var waiting int
		if err := rows.Scan(&item.delegationID, &item.childRunID, &item.effRunID, &effStatus, &waiting, &displayName, &emoji); err != nil {
			return nil, nil, errors.Join(err, rows.Close())
		}
		item.waitingOnPeers = waiting == 1
		targets = append(targets, item)
		if name := specialistName(emoji, displayName); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, nil, err
	}
	if len(targets) == 0 {
		return nil, nil, nil
	}
	var allStopped []string
	var events []Event
	stoppedAt := now()
	for _, target := range targets {
		if target.waitingOnPeers {
			// The child's first run already completed while waiting on its
			// brokered team.ask peers: recursively stop those peers, mark the
			// orphaned sub-delegations and this waiting delegation settled so
			// its card does not stay stuck in "running / waiting on peers",
			// and report its stopped state on the root chat stream.
			subStopped, subEvents, err := stopDelegatedTasksTx(ctx, tx, target.childRunID)
			if err != nil {
				return nil, nil, err
			}
			allStopped = append(allStopped, subStopped...)
			events = append(events, subEvents...)
			if _, err := tx.ExecContext(ctx, `
				UPDATE delegations
				SET joined = 1,
					error_code = COALESCE(NULLIF(error_code, ''), ?),
					finished_at = COALESCE(finished_at, ?)
				WHERE parent_run_id = ? AND joined = 0`,
				runoutcome.CodeParentRunEnded, stoppedAt, target.childRunID); err != nil {
				return nil, nil, err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE delegations
				SET joined = 1,
					error_code = COALESCE(NULLIF(error_code, ''), ?),
					finished_at = COALESCE(finished_at, ?)
				WHERE id = ? AND joined = 0`,
				runoutcome.CodeParentRunEnded, stoppedAt, target.delegationID); err != nil {
				return nil, nil, err
			}
			updated, err := reportDelegationTx(ctx, tx, target.childRunID, stoppedAt)
			if err != nil {
				return nil, nil, err
			}
			events = append(events, updated...)
			continue
		}
		cancelled, err := cancelRunTx(ctx, tx, CancelRunInput{
			RunID: target.effRunID, Cancellation: runoutcome.ParentEndedCancellation(), resolveVersionInTx: true,
		})
		if err != nil {
			return nil, nil, err
		}
		allStopped = append(allStopped, target.effRunID)
		allStopped = append(allStopped, cancelled.StoppedTasks...)
		events = append(events, cancelled.Events...)
	}
	var sessionID, sessionKind, deletionState string
	if err := tx.QueryRowContext(ctx, `
		SELECT session.id, session.kind, session.deletion_state FROM agent_runs run
		JOIN sessions session ON session.id = run.session_id WHERE run.id = ?`, runID).
		Scan(&sessionID, &sessionKind, &deletionState); err != nil {
		return nil, nil, err
	}
	if sessionKind == "delegation" {
		// A failed or cancelled specialist run will never join its stopped
		// peer asks; mark them settled so its card and ancestors stay consistent.
		if _, err := tx.ExecContext(ctx, `
			UPDATE delegations
			SET joined = 1,
				error_code = COALESCE(NULLIF(error_code, ''), ?),
				finished_at = COALESCE(finished_at, ?)
			WHERE parent_run_id = ? AND joined = 0`,
			runoutcome.CodeParentRunEnded, stoppedAt, runID); err != nil {
			return nil, nil, err
		}
	}
	if sessionKind == "chat" && deletionState == "active" && len(allStopped) > 0 {
		if err := insertSessionMessageTx(ctx, tx, sessionID, "system", backendegress.DelegationNoticeContentType,
			"Turing's turn ended before these specialists finished, so their work was stopped: "+
				strings.Join(names, ", ")+"."); err != nil {
			return nil, nil, err
		}
	}
	return allStopped, events, nil
}

// insertSessionMessageTx writes one orchestrator-authored message at the end
// of a session, belonging to no run, and moves the session's activity time to
// it. Like an anchor, it derives no title and publishes nothing.
func insertSessionMessageTx(ctx context.Context, tx *sql.Tx, sessionID, role, contentType, content string) error {
	next, created, err := nextMessageSlotTx(ctx, tx, sessionID, time.Now().UTC())
	if err != nil {
		return err
	}
	eventSequence, err := latestEventSequenceTx(ctx, tx, sessionID)
	if err != nil {
		return err
	}
	createdAt := FormatTimestamp(created)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, event_sequence, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ids.New("msg"), sessionID, role, content, contentType, next, eventSequence, createdAt); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE sessions SET updated_at = ? WHERE id = ?`, createdAt, sessionID)
	return err
}
