package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

const MaxIntegrationApprovalRenderBytes = 32 * 1024

var (
	ErrApprovalExpired         = errors.New("approval expired")
	ErrApprovalAlreadyConsumed = errors.New("approval already consumed")
)

type ApprovalRecord struct {
	ApprovalID string
	RunID      string
	ToolCallID string
	AgentID    string
	ServerName string
	// MCPServerID is the mcp_servers.id its tool_calls row was bound to
	// at insert time (see repository.recordToolCallBeforeTx/
	// lookupMCPServerIDByNameTx) — empty for a tool call with no
	// tool_call_id at all (an approval created ahead of any tool call),
	// for one whose server_name is a pseudo-server ("skills",
	// "integrations", neither of which ever has an mcp_servers row), or
	// for one whose original server has since been deleted
	// (ON DELETE SET NULL clears this without deleting the tool_calls
	// row itself). This is the immutable identity
	// ApprovalEnforcer.ConsumeApprovalForThirdParty binds a third-party
	// dispatch to — never re-derived from ServerName, which a server
	// name reused after deletion would make ambiguous.
	MCPServerID     string
	ToolName        string
	ArgsJSON        string
	ArgsHash        string
	Status          string
	ApprovalToken   string
	ApprovalComment sql.NullString
	DenialReason    sql.NullString
	ExpiresAt       string
	ModelToolCallID string
}

type ApprovalTerminalization struct {
	Approval       ApprovalRecord
	ApprovalEvent  Event
	ToolEvent      Event
	RunFailedEvent Event
	// DelegationEvents, StoppedTasks and ContinuationRunID are what the run's
	// failure did to delegation: a task reporting it failed, a turn stopping
	// the tasks it started, or a join when it was a task's last to finish.
	DelegationEvents  []Event
	StoppedTasks      []string
	ContinuationRunID string
	Changed           bool
}

// ToolCallApprovalAuthInput carries the tool call, started event, approval
// metadata, and transactional fence committed together by
// AuthorizeToolCallWithApproval (TUR-025).
type ToolCallApprovalAuthInput struct {
	ToolCall           ToolCallRecord
	AgentID            string
	ServerName         string
	ToolName           string
	ArgsJSON           string
	ArgsHash           string
	ExpiresAt          string
	StartedEvent       ToolCallBeforeEvent
	Fence              ToolAuthorizationFence
	CheckToolSelection bool
}

// ToolCallApprovalAuthResult reports the single-transaction outcome of
// AuthorizeToolCallWithApproval. Events contains tool.call.started (if
// newly emitted), approval.requested (if newly created), and any delegation
// updates in commit order.
type ToolCallApprovalAuthResult struct {
	ToolCall        ToolCallBeforeResult
	Approval        ApprovalRecord
	ApprovalCreated bool
	Events          []Event
	StateVersion    int64
}

// AuthorizeToolCallWithApproval verifies active run/session/version/owner
// fencing, optional frozen tool selection, tool-call recording, started-event
// emission, approval creation, and the running -> waiting_approval transition
// inside ONE SQLite transaction (TUR-025). If cancellation, failure,
// completion, ownership loss, state-version advance, or session deletion wins
// the race, the transaction rolls back leaving zero tool rows, zero approvals,
// and zero events.
func (r *Repository) AuthorizeToolCallWithApproval(ctx context.Context, input ToolCallApprovalAuthInput) (ToolCallApprovalAuthResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ToolCallApprovalAuthResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := checkToolAuthorizationFenceTx(ctx, tx, input.ToolCall.RunID, input.Fence)
	if err != nil {
		return ToolCallApprovalAuthResult{}, err
	}
	if input.CheckToolSelection {
		selection, selErr := runToolSelectionTx(ctx, tx, input.ToolCall.RunID)
		if selErr != nil && !errors.Is(selErr, sql.ErrNoRows) {
			return ToolCallApprovalAuthResult{}, selErr
		}
		if selErr == nil && !selection.Allows(input.ServerName+"/"+input.ToolName) {
			return ToolCallApprovalAuthResult{}, ErrToolNotSelected
		}
	}

	recorded, err := recordToolCallBeforeTx(ctx, tx, input.ToolCall, input.AgentID, input.ServerName, input.ToolName, input.ArgsJSON, input.ArgsHash)
	if err != nil {
		return ToolCallApprovalAuthResult{}, err
	}
	var events []Event
	if input.StartedEvent.Type != "" {
		exists, err := toolCallEventExistsTx(ctx, tx, recorded.Record.RunID, input.StartedEvent.Type, recorded.Record.ToolCallID)
		if err != nil {
			return ToolCallApprovalAuthResult{}, err
		}
		if !exists {
			startedEvent, err := appendRunEventTx(ctx, tx, input.StartedEvent.SessionID, recorded.Record.RunID, input.StartedEvent.TraceID, input.StartedEvent.Type, input.StartedEvent.PayloadJSON, now())
			if err != nil {
				return ToolCallApprovalAuthResult{}, err
			}
			events = append(events, startedEvent)
		}
	}
	if !recorded.Inserted && recorded.Record.Status != "requested" && (recorded.Record.Status != "approval_required" || recorded.Record.ApprovalID != "") {
		var existing ApprovalRecord
		if recorded.Record.ApprovalID != "" {
			existing, err = approvalByID(ctx, tx, recorded.Record.ApprovalID)
			if err != nil {
				return ToolCallApprovalAuthResult{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return ToolCallApprovalAuthResult{}, err
		}
		return ToolCallApprovalAuthResult{
			ToolCall:        recorded,
			Approval:        existing,
			ApprovalCreated: false,
			Events:          events,
			StateVersion:    row.stateVersion,
		}, nil
	}

	approval, approvalEvents, created, stateVersion, err := createApprovalInTx(
		ctx, tx, row, input.ToolCall.RunID, input.ToolCall.ToolCallID, input.AgentID,
		input.ToolName, input.ArgsJSON, input.ArgsHash, input.ExpiresAt,
	)
	if err != nil {
		return ToolCallApprovalAuthResult{}, err
	}
	if created {
		recorded.Record.Status = "approval_required"
		recorded.Record.ApprovalID = approval.ApprovalID
	}
	if err := tx.Commit(); err != nil {
		return ToolCallApprovalAuthResult{}, err
	}
	return ToolCallApprovalAuthResult{
		ToolCall:        recorded,
		Approval:        approval,
		ApprovalCreated: created,
		Events:          append(events, approvalEvents...),
		StateVersion:    stateVersion,
	}, nil
}

// CreateApprovalWithEvent is CreateApprovalWithEvents for a caller that wants
// only the approval.requested event.
func (r *Repository) CreateApprovalWithEvent(ctx context.Context, runID string, toolCallID string, agentID string, toolName string, argsJSON string, argsHash string, expiresAt string) (ApprovalRecord, Event, error) {
	record, events, err := r.CreateApprovalWithEvents(ctx, runID, toolCallID, agentID, toolName, argsJSON, argsHash, expiresAt)
	if err != nil || len(events) == 0 {
		return record, Event{}, err
	}
	return record, events[0], nil
}

// CreateApprovalWithEvents records an approval and moves its run to waiting.
// The first event is approval.requested; any after it are the delegation
// update a waiting task reports on its parent's stream. An approval that
// already existed returns no events.
func (r *Repository) CreateApprovalWithEvents(ctx context.Context, runID string, toolCallID string, agentID string, toolName string, argsJSON string, argsHash string, expiresAt string) (ApprovalRecord, []Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ApprovalRecord{}, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	row, err := checkToolAuthorizationFenceTx(ctx, tx, runID, ToolAuthorizationFence{})
	if err != nil {
		return ApprovalRecord{}, nil, err
	}
	record, events, _, _, err := createApprovalInTx(ctx, tx, row, runID, toolCallID, agentID, toolName, argsJSON, argsHash, expiresAt)
	if err != nil {
		return ApprovalRecord{}, nil, err
	}
	if err := tx.Commit(); err != nil {
		return ApprovalRecord{}, nil, err
	}
	return record, events, nil
}

func createApprovalInTx(
	ctx context.Context,
	tx *sql.Tx,
	row runRow,
	runID string,
	toolCallID string,
	agentID string,
	toolName string,
	argsJSON string,
	argsHash string,
	expiresAt string,
) (ApprovalRecord, []Event, bool, int64, error) {
	createdAt := now()
	record := ApprovalRecord{
		ApprovalID: ids.New("appr"),
		RunID:      runID,
		ToolCallID: toolCallID,
		AgentID:    agentID,
		ToolName:   toolName,
		ArgsJSON:   argsJSON,
		ArgsHash:   argsHash,
		Status:     "pending",
		ExpiresAt:  expiresAt,
	}
	var nullableToolCallID any
	if toolCallID != "" {
		nullableToolCallID = toolCallID
	}
	result, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO approvals (id, run_id, tool_call_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?)`, record.ApprovalID, runID, nullableToolCallID, agentID, toolName, argsJSON, argsHash, expiresAt, createdAt)
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	if inserted == 0 {
		var existingID string
		if err := tx.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id = ? AND tool_call_id = ?`, runID, toolCallID).Scan(&existingID); err != nil {
			return ApprovalRecord{}, nil, false, 0, err
		}
		existing, err := approvalByID(ctx, tx, existingID)
		if err != nil {
			return ApprovalRecord{}, nil, false, 0, err
		}
		if existing.AgentID != agentID || existing.ToolName != toolName || existing.ArgsHash != argsHash {
			return ApprovalRecord{}, nil, false, 0, errors.New("approval tool context conflicts with existing approval")
		}
		return existing, nil, false, row.stateVersion, nil
	}
	if toolCallID != "" {
		result, err = tx.ExecContext(ctx, `UPDATE tool_calls SET approval_id = ?, status = 'approval_required' WHERE id = ? AND run_id = ?`, record.ApprovalID, toolCallID, runID)
		if err != nil {
			return ApprovalRecord{}, nil, false, 0, err
		}
		if err := expectOneRow(result, "tool call not found"); err != nil {
			return ApprovalRecord{}, nil, false, 0, err
		}
	}
	record, err = approvalByID(ctx, tx, record.ApprovalID)
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	// approval.requested IS the lifecycle event for running -> waiting approval,
	// so it carries the resulting state instead of a second state-changed event
	// landing beside it.
	requestPayload, err := approvalLifecyclePayloadTx(ctx, tx, record, row.traceID, "approval.requested")
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	if row.lifecycle == lifecycleRunning {
		transition, err := awaitApprovalTransitionTx(ctx, tx, runID, row.stateVersion, record.ApprovalID, requestPayload)
		if err != nil {
			return ApprovalRecord{}, nil, false, 0, err
		}
		var event Event
		if len(transition.Events) > 0 {
			event = transition.Events[0]
		}
		return record, append([]Event{event}, transition.Delegation...), true, transition.State.StateVersion, nil
	}
	// The run was already waiting on an earlier approval, so its lifecycle
	// did not change. Validate correlation and announce the request inside
	// this transaction carrying the run state as it stands.
	if err := validateRunCorrelationLink(row.link()); err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	event, err := appendApprovalRunStateEventTx(ctx, tx, record, "approval.requested", row.state(), createdAt)
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	// A task's card shows its newest pending approval, so it changed.
	reported, err := reportDelegationTx(ctx, tx, runID, createdAt)
	if err != nil {
		return ApprovalRecord{}, nil, false, 0, err
	}
	return record, append([]Event{event}, reported...), true, row.stateVersion, nil
}

// awaitApprovalTransitionTx commits running -> waiting approval guarded by the
// exact expectedVersion observed inside the same transaction.
//
// Recovering is deliberately not an allowed source. A run whose worker
// ownership is unproven cannot promise to make the call the user would be
// authorizing, and a second pending approval on a run nobody owns is a decision
// the user makes for nothing. Queued is not a source either: there is no worker
// yet to have asked.
func awaitApprovalTransitionTx(ctx context.Context, tx *sql.Tx, runID string, expectedVersion int64, approvalID string, payload ...map[string]any) (RunTransitionResult, error) {
	transition := runTransition{
		runID:            runID,
		expectedVersion:  expectedVersion,
		transactionLocal: expectedVersion == unresolvedStateVersion,
		allowedFrom:      []string{lifecycleRunning},
		to:               lifecycleWaitingApproval,
		reason:           runoutcome.ReasonNone,
		identity:         runTransitionIdentity{approvalID: approvalID},
	}
	if len(payload) == 1 {
		transition.eventType = "approval.requested"
		transition.eventPayload = payload[0]
	}
	return applyRunTransitionTx(ctx, tx, transition, nil)
}

// ResumeApprovedRunInput is the trigger identity a worker must prove to move a
// run out of waiting-approval.
//
// Every field is part of that identity rather than a hint: the run the resume
// is about, the approval the decision belongs to, the worker the orchestrator
// authenticated, the assignment attempt that still owns the run, and the
// version the worker computed its readiness against. A resume missing any of
// them could be a fenced predecessor's, and a fenced predecessor resuming a run
// somebody else now owns is the exact failure this transition exists to refuse.
type ResumeApprovedRunInput struct {
	RunID                string
	ApprovalID           string
	WorkerID             string
	AssignmentAttemptID  string
	ExpectedStateVersion int64
}

// ResumeApprovedRun returns a waiting-approval run to running.
//
// Persisting a decision, minting its token, or delivering it to a worker does
// not do this: none of them is the worker saying it has restored the paused
// attempt and is ready to act. This is that statement, and it is guarded like
// every other lifecycle change — one version forward, from waiting-approval
// only, for the exact worker and attempt the row still records.
//
// The approval is guarded twice over, because it is the only part of the
// trigger the run row cannot vouch for. It has to still authorize something,
// which pending, denied and expired do not; and it is committed into the
// transition's own event so the duplicate rule can tell the resume that
// actually moved this run from a second one arriving behind it. Without that,
// a run with two outstanding authorizations answers the second Ready with the
// first one's acceptance.
//
// A repeat of the identical resume is the write-free duplicate the shared core
// already recognizes, which is what lets a worker that lost the acceptance ask
// again and be told the same thing rather than fenced.
func (r *Repository) ResumeApprovedRun(ctx context.Context, input ResumeApprovedRunInput) (RunTransitionResult, error) {
	return r.runInTransition(ctx, runTransition{
		runID:           input.RunID,
		expectedVersion: input.ExpectedStateVersion,
		allowedFrom:     []string{lifecycleWaitingApproval},
		to:              lifecycleRunning,
		reason:          runoutcome.ReasonNone,
		identity: runTransitionIdentity{
			workerID:            input.WorkerID,
			assignmentAttemptID: input.AssignmentAttemptID,
			approvalID:          input.ApprovalID,
		},
		requiresAuthorizedApproval: true,
		durableApprovalIdentity:    true,
		eventPayload:               map[string]any{approvalIdentityPayloadKey: input.ApprovalID},
	}, func(ctx context.Context, tx *sql.Tx, _ RunState, at string) ([]Event, error) {
		return nil, markApprovalDeliveryConfirmedTx(ctx, tx, input.ApprovalID, input.ExpectedStateVersion, at)
	})
}

func (r *Repository) GetApproval(ctx context.Context, approvalID string) (ApprovalRecord, error) {
	return approvalByID(ctx, r.db, approvalID)
}

func (r *Repository) GetApprovalByToolCall(ctx context.Context, runID string, toolCallID string) (ApprovalRecord, error) {
	var approvalID string
	if err := r.db.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id = ? AND tool_call_id = ?`, runID, toolCallID).Scan(&approvalID); err != nil {
		return ApprovalRecord{}, err
	}
	return approvalByID(ctx, r.db, approvalID)
}

func (r *Repository) ApproveApprovalWithEvent(ctx context.Context, approvalID string, approvalToken string, approvalComment sql.NullString, decidedAt string, previewHashes ...string) (ApprovalTerminalization, error) {
	return r.approveApproval(ctx, approvalID, approvalToken, approvalComment, decidedAt, previewHashes, nil)
}

// ErrUnattendedApprovalUnrecorded refuses an unattended approval whose audit
// row could not be written in its transaction: the run or its session is
// gone. That row is the only witness that nobody was asked, so without it
// nothing is granted.
var ErrUnattendedApprovalUnrecorded = errors.New("unattended approval could not be recorded")

// ApproveUnattendedApprovalWithEvent approves a pending approval on the
// strength of an automation's grant, re-checked in the transaction that flips
// it. It reads, in that transaction and from the approval's own server and
// tool, the run's frozen grant, the automation row and the pair's place on
// its current allowlist, so a revocation committed at any point before this
// one — after the beacon checked, during the preview refresh, while the token
// was signed — refuses the approval with ErrAutomationGrantRevoked, and one
// committed after it meets a call already approved, as a cancellation does.
//
// In the same transaction it refuses, with ErrUnattendedRepeatBlocked, a
// call the run has already made: one it spent an approval on, with the same
// server, tool and arguments. A run requeued after its first attempt made a
// mutation replays its history and may ask for the same call again; nobody is
// present to notice, so it is not granted twice. That also refuses a
// deliberate identical repeat within one attempt, and of any
// approval-required tool, reads included; the run fails visibly.
//
// It then performs exactly ApproveApprovalWithEvent's update and event, and
// writes the automation's approval.approved audit row in the same
// transaction, under RecordAuditForExistingRun's condition (the run exists and
// its session is active). The approval and its only record commit together or
// not at all, so the audit trail never claims an approval that did not happen
// and an unrecordable one is not granted (ErrUnattendedApprovalUnrecorded).
func (r *Repository) ApproveUnattendedApprovalWithEvent(ctx context.Context, approvalID string, approvalToken string, previewHash string) (ApprovalTerminalization, error) {
	var grant AutomationRunGrant
	return r.approveApproval(ctx, approvalID, approvalToken, sql.NullString{}, "", []string{previewHash}, &approvalGuard{
		beforeApprove: func(ctx context.Context, tx *sql.Tx, record ApprovalRecord) error {
			state, unattended, err := unattendedGrantState(ctx, tx, record.RunID, record.ServerName, record.ToolName)
			if err != nil {
				return err
			}
			if !unattended {
				return ErrRunNotUnattended
			}
			if record.ServerName == "memory" && !IsAutomationAllowedMemoryTool(record.ToolName) {
				return ErrAutomationMemoryToolUnsupported
			}
			if record.ServerName == "skills" && strings.HasPrefix(strings.ToLower(record.ToolName), "skills.") {
				return ErrAutomationSkillProposalToolUnsupported
			}
			if err := state.Check(record.ServerName, record.ToolName); err != nil {
				return err
			}
			var repeated bool
			if err := tx.QueryRowContext(ctx, unattendedRepeatQuery,
				record.RunID, record.ServerName, record.ToolName, record.ArgsHash).Scan(&repeated); err != nil {
				return err
			}
			if repeated {
				return ErrUnattendedRepeatBlocked
			}
			grant = state.Grant
			return nil
		},
		afterApprove: func(ctx context.Context, tx *sql.Tx, record ApprovalRecord) error {
			payload, err := safejson.MarshalCanonical(map[string]any{
				"toolName":       record.ToolName,
				"unattended":     true,
				"automationId":   grant.AutomationID,
				"automationName": grant.AutomationName,
			})
			if err != nil {
				return err
			}
			recorded, err := recordAuditForExistingRun(ctx, tx, record.RunID, "automation", grant.AutomationID, "approval.approved", record.ApprovalID, string(payload))
			if err != nil {
				return fmt.Errorf("%w: %w", ErrUnattendedApprovalUnrecorded, err)
			}
			if !recorded {
				return ErrUnattendedApprovalUnrecorded
			}
			return nil
		},
	})
}

// unattendedRepeatQuery reports whether a run has already spent an approval on
// the same server, tool and argument hash. approvals has neither a server
// column nor a run-scoped index, so the lookup starts from the run's tool
// calls on idx_tool_calls_run and reaches each call's approval through its
// unique tool_call_id. CROSS JOIN fixes that order: SQLite never reorders it,
// so statistics cannot turn it into a walk of every consumed approval.
const unattendedRepeatQuery = `
	SELECT EXISTS(
		SELECT 1
		FROM tool_calls tc
		CROSS JOIN approvals a ON a.tool_call_id = tc.id
		WHERE tc.run_id = ?
			AND tc.server_name = ?
			AND tc.tool_name = ?
			AND tc.args_hash = ?
			AND a.status = 'consumed'
	)`

// approvalGuard adds checks and writes to an approval's own transaction. Its
// hooks run only when the approval actually moves from pending to approved:
// beforeApprove ahead of the update, afterApprove once the update and its
// event are written. Either refusing rolls the whole decision back.
type approvalGuard struct {
	beforeApprove func(context.Context, *sql.Tx, ApprovalRecord) error
	afterApprove  func(context.Context, *sql.Tx, ApprovalRecord) error
}

func (r *Repository) approveApproval(ctx context.Context, approvalID string, approvalToken string, approvalComment sql.NullString, decidedAt string, previewHashes []string, guard *approvalGuard) (ApprovalTerminalization, error) {
	if decidedAt == "" {
		decidedAt = now()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if len(previewHashes) > 0 {
		if err := checkPreviewDecision(ctx, tx, approvalID, previewHashes[0]); err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	record, err := approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if record.Status == "approved" {
		if err := tx.Commit(); err != nil {
			return ApprovalTerminalization{}, err
		}
		return ApprovalTerminalization{Approval: record}, nil
	}
	if record.Status != "pending" {
		return ApprovalTerminalization{}, errors.New("approval is not pending")
	}
	if approvalExpiredAtDecision(record.ExpiresAt, decidedAt) {
		return ApprovalTerminalization{Approval: record}, ErrApprovalExpired
	}
	if guard != nil && guard.beforeApprove != nil {
		if err := guard.beforeApprove(ctx, tx, record); err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE approvals
		SET status = 'approved',
			approval_jti = ?,
			approval_token = ?,
			approval_comment = ?,
			decided_at = ?
		WHERE id = ? AND status = 'pending'
	`, approvalID, approvalToken, nullableString(approvalComment), decidedAt, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := expectOneRow(result, "approval is not pending"); err != nil {
		return ApprovalTerminalization{}, err
	}
	record, err = approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	// Approving records a decision; it does not resume the run.
	//
	// Persisting the approval and minting its token are both things the
	// orchestrator does to itself, and the worker they are for may not even be
	// reachable. The row leaves waiting-approval only when that worker proves
	// it restored the paused attempt and the guarded resume commits — see
	// ResumeApprovedRun. Moving it here used to mean a run could report itself
	// running while the only process that could act on the approval had
	// already gone.
	//
	// The decision still has to be announced inside this transaction, or every
	// client goes on asking the user to authorize something they already
	// authorized. It carries the run state as it stands, so the projection can
	// never disagree with the row it describes.
	row, err := readRunRow(ctx, tx, record.RunID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := requireActiveSessionTx(ctx, tx, row.sessionID); err != nil {
		if errors.Is(err, ErrSessionDeleting) || errors.Is(err, ErrSessionNotFound) {
			return ApprovalTerminalization{}, fmt.Errorf("%w: %w", ErrToolAuthorizationFenced, err)
		}
		return ApprovalTerminalization{}, err
	}
	// A decision may only be recorded for a run that could still act on it.
	// Waiting-approval is the ordinary case; running covers a run an earlier
	// decision already resumed while it still held this second authorization.
	// Anything else — recovering, queued, or terminal — has no attempt that
	// could make the call the user is being asked to authorize.
	if row.lifecycle != lifecycleWaitingApproval && row.lifecycle != lifecycleRunning {
		return ApprovalTerminalization{}, errors.New("run is not waiting for approval")
	}
	event, err := appendApprovalRunStateEventTx(ctx, tx, record, "approval.approved", row.state(), decidedAt)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	// A waiting task's card names its newest pending approval, so deciding
	// that one changed it, though the task waits on until its worker resumes.
	var delegation []Event
	if row.lifecycle == lifecycleWaitingApproval {
		if delegation, err = reportDelegationTx(ctx, tx, record.RunID, decidedAt); err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	if guard != nil && guard.afterApprove != nil {
		if err := guard.afterApprove(ctx, tx, record); err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	if _, err := upsertApprovalDeliveryTx(ctx, tx, ApprovalDeliveryKey{
		ApprovalID:   record.ApprovalID,
		RunID:        record.RunID,
		AssignmentID: row.attemptID,
		StateVersion: row.stateVersion,
	}, "approved", decidedAt); err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := tx.Commit(); err != nil {
		return ApprovalTerminalization{}, err
	}
	return ApprovalTerminalization{Approval: record, ApprovalEvent: event, Changed: true, DelegationEvents: delegation}, nil
}

func (r *Repository) ExpireApprovalWithEvent(ctx context.Context, approvalID string, decidedAt string) (ApprovalTerminalization, error) {
	return r.terminalizeApproval(ctx, approvalID, sql.NullString{}, decidedAt, "expired",
		runoutcome.NormalizeFailure(runoutcome.OriginApprovalExpiry, "approval_expired", runoutcome.RetryClassNever),
		"failed", "approval.expired", false)
}

func (r *Repository) DenyApprovalWithEvent(ctx context.Context, approvalID string, denialReason sql.NullString, decidedAt string) (ApprovalTerminalization, error) {
	// approval_denied is not an allowlisted failure code, and it is not meant to
	// be: a user refusing a tool call is a policy outcome, not a system fault.
	return r.terminalizeApproval(ctx, approvalID, denialReason, decidedAt, "denied",
		runoutcome.NormalizeFailure(runoutcome.OriginToolPolicy, "tool_policy_decision_failed", runoutcome.RetryClassNever),
		"denied", "approval.denied", true)
}

func (r *Repository) FailApprovalDeliveryWithEvent(ctx context.Context, approvalID string, decidedAt string) (ApprovalTerminalization, error) {
	return r.terminalizeApproval(ctx, approvalID, sql.NullString{}, decidedAt, "denied",
		runoutcome.NormalizeFailure(runoutcome.OriginApprovalTransport, "approval_delivery_failed", runoutcome.RetryClassNever),
		"failed", "approval.denied", false)
}

func (r *Repository) terminalizeApproval(
	ctx context.Context,
	approvalID string,
	denialReason sql.NullString,
	decidedAt string,
	approvalStatus string,
	failure runoutcome.Failure,
	toolCallStatus string,
	approvalEventType string,
	expireAtDeadline bool,
) (ApprovalTerminalization, error) {
	if decidedAt == "" {
		decidedAt = now()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	defer func() { _ = tx.Rollback() }()
	record, err := approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if record.Status == approvalStatus {
		if err := tx.Commit(); err != nil {
			return ApprovalTerminalization{}, err
		}
		return ApprovalTerminalization{Approval: record}, nil
	}
	approvedExpiration := approvalStatus == "expired" && record.Status == "approved"
	if record.Status != "pending" && !approvedExpiration {
		return ApprovalTerminalization{}, errors.New("approval is not pending")
	}
	if expireAtDeadline && approvalExpiredAtDecision(record.ExpiresAt, decidedAt) {
		approvalStatus = "expired"
		failure = runoutcome.NormalizeFailure(runoutcome.OriginApprovalExpiry, "approval_expired", runoutcome.RetryClassNever)
		toolCallStatus = "failed"
		approvalEventType = "approval.expired"
	}
	errorCode := failure.Code()
	category := failure.Reason()
	var sessionID, traceID, runStatus string
	if err := tx.QueryRowContext(ctx, `SELECT session_id, trace_id, status FROM agent_runs WHERE id = ?`, record.RunID).Scan(&sessionID, &traceID, &runStatus); err != nil {
		return ApprovalTerminalization{}, err
	}
	lateRuntimeFailure := runStatus == lifecycleFailed
	// Recovering is accepted for the same reason the recovery scan sees it: a
	// run fenced out of waiting-approval still holds this pending approval, and
	// refusing to close it here would leave the user's decision stranded.
	awaitingDecision := runStatus == lifecycleWaitingApproval || runStatus == lifecycleRecovering
	if !awaitingDecision && !lateRuntimeFailure && (!approvedExpiration || runStatus != lifecycleRunning) {
		return ApprovalTerminalization{}, errors.New("run not found for approval")
	}
	if lateRuntimeFailure {
		if err := validateLateApprovalRuntimeFailure(ctx, tx, record); err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	approvalStatusPredicate := "status = 'pending'"
	if approvedExpiration {
		approvalStatusPredicate = "status = 'approved'"
	}
	storedDenialReason := sql.NullString{}
	if approvalStatus == "denied" {
		storedDenialReason = denialReason
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE approvals
		SET status = ?,
			approval_jti = CASE WHEN ? = 'expired' THEN NULL ELSE approval_jti END,
			approval_token = CASE WHEN ? = 'expired' THEN NULL ELSE approval_token END,
			denial_reason = ?,
			decided_at = ?
		WHERE id = ? AND `+approvalStatusPredicate,
		approvalStatus,
		approvalStatus,
		approvalStatus,
		nullableString(storedDenialReason),
		decidedAt,
		approvalID,
	)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := expectOneRow(result, "approval is not pending"); err != nil {
		return ApprovalTerminalization{}, err
	}
	toolCallChanged := false
	toolCallServerName := ""
	if record.ToolCallID != "" {
		result, err = tx.ExecContext(ctx, `
			UPDATE tool_calls
			SET status = ?, error_code = ?, error_message = NULL, completed_at = ?
			WHERE id = ? AND run_id = ? AND status IN ('requested', 'allowed', 'approval_required')
		`, toolCallStatus, errorCode, decidedAt, record.ToolCallID, record.RunID)
		if err != nil {
			return ApprovalTerminalization{}, err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return ApprovalTerminalization{}, err
		}
		toolCallChanged = changed == 1
		if changed != 1 {
			var currentStatus string
			if err := tx.QueryRowContext(ctx, `SELECT status FROM tool_calls WHERE id = ? AND run_id = ?`, record.ToolCallID, record.RunID).Scan(&currentStatus); err != nil {
				return ApprovalTerminalization{}, err
			}
			if !isTerminalToolCallStatus(currentStatus) {
				return ApprovalTerminalization{}, errors.New("tool call not found for approval")
			}
		}
		if toolCallChanged {
			if err := tx.QueryRowContext(ctx, `SELECT server_name FROM tool_calls WHERE id = ? AND run_id = ?`, record.ToolCallID, record.RunID).Scan(&toolCallServerName); err != nil {
				return ApprovalTerminalization{}, err
			}
		}
	}
	record, err = approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	var approvalEvent Event
	if approvalEventType != "" {
		approvalEvent, err = appendApprovalLifecycleEventTx(ctx, tx, record, approvalEventType, decidedAt)
		if err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	var toolEvent Event
	if toolCallChanged {
		payloadJSON, err := marshalToolLifecyclePayload(record.ToolCallID, toolCallServerName, record.ToolName, category)
		if err != nil {
			return ApprovalTerminalization{}, err
		}
		toolEventType := "tool.call.failed"
		if toolCallStatus == "denied" {
			toolEventType = "tool.call.denied"
		}
		toolEvent, err = appendRunEventTx(ctx, tx, sessionID, record.RunID, traceID, toolEventType, payloadJSON, decidedAt)
		if err != nil {
			return ApprovalTerminalization{}, err
		}
	}
	var event Event
	var delegationEvents []Event
	var stopped []string
	var continuation string
	if !lateRuntimeFailure {
		// Recovering is a legal source here: a run fenced out of waiting
		// approval still holds the pending approval, and leaving it
		// unterminalizable would strand the user's decision forever. An
		// already-approved authorization that expires may also be terminalized
		// from running.
		allowedFrom := []string{lifecycleWaitingApproval, lifecycleRecovering}
		if approvedExpiration {
			allowedFrom = append(allowedFrom, lifecycleRunning)
		}
		terminal, err := failRunTx(ctx, tx, FailRunInput{
			RunID:                   record.RunID,
			Failure:                 failure,
			allowedFrom:             allowedFrom,
			resolveVersionInTx:      true,
			leaveExecutionUntouched: true,
		})
		if err != nil {
			if errors.Is(err, ErrRunNotFailable) || errors.Is(err, ErrRunTransitionConflict) {
				return ApprovalTerminalization{}, errors.New("run not found for approval")
			}
			return ApprovalTerminalization{}, err
		}
		for _, appended := range terminal.Events {
			if appended.Type == "agent.run.failed" {
				event = appended
			}
		}
		delegationEvents, stopped, continuation = terminal.Delegation, terminal.StoppedTasks, terminal.ContinuationRunID
	}
	postRow, err := readRunRow(ctx, tx, record.RunID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if _, err := upsertApprovalDeliveryTx(ctx, tx, ApprovalDeliveryKey{
		ApprovalID:   record.ApprovalID,
		RunID:        record.RunID,
		AssignmentID: postRow.attemptID,
		StateVersion: postRow.stateVersion,
	}, approvalStatus, decidedAt); err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := tx.Commit(); err != nil {
		return ApprovalTerminalization{}, err
	}
	return ApprovalTerminalization{
		Approval: record, ApprovalEvent: approvalEvent, ToolEvent: toolEvent, RunFailedEvent: event,
		DelegationEvents: delegationEvents, StoppedTasks: stopped, ContinuationRunID: continuation, Changed: true,
	}, nil
}

func approvalExpiredAtDecision(expiresAt string, decidedAt string) bool {
	expiry, err := time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil {
		return true
	}
	decision, err := time.Parse(time.RFC3339Nano, decidedAt)
	if err != nil {
		return true
	}
	return !expiry.After(decision)
}

func validateLateApprovalRuntimeFailure(ctx context.Context, tx *sql.Tx, record ApprovalRecord) error {
	if record.ToolCallID != "" {
		var toolCallStatus string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM tool_calls WHERE id = ? AND run_id = ?`, record.ToolCallID, record.RunID).Scan(&toolCallStatus); err != nil {
			return err
		}
		if toolCallStatus != "failed" {
			return errors.New("run failed before approval terminalization is inconsistent")
		}
	}
	var jobStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM jobs WHERE run_id = ?`, record.RunID).Scan(&jobStatus); err != nil {
		return err
	}
	if jobStatus != "failed" {
		return errors.New("run failed before approval terminalization is inconsistent")
	}
	var failedEvents int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id = ? AND type = 'agent.run.failed'`, record.RunID).Scan(&failedEvents); err != nil {
		return err
	}
	if failedEvents != 1 {
		return errors.New("run failed before approval terminalization is inconsistent")
	}
	return nil
}

func isTerminalToolCallStatus(status string) bool {
	switch status {
	case "completed", "failed", "denied":
		return true
	default:
		return false
	}
}

func (r *Repository) ConsumeApprovalWithEvent(ctx context.Context, approvalID string, consumedAt string) (ApprovalTerminalization, error) {
	if consumedAt == "" {
		consumedAt = now()
	}
	consumedTime, err := time.Parse(time.RFC3339Nano, consumedAt)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	defer func() { _ = tx.Rollback() }()
	current, err := approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if current.Status == "consumed" {
		return ApprovalTerminalization{Approval: current}, ErrApprovalAlreadyConsumed
	}
	if current.Status != "approved" {
		return ApprovalTerminalization{}, errors.New("approval is not approved")
	}
	// Guard active run and active session inside the consumption transaction
	// so a run that left active lifecycle or whose session started deleting
	// can never consume an approval (TUR-025).
	activeRow, err := checkToolAuthorizationFenceTx(ctx, tx, current.RunID, ToolAuthorizationFence{})
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE approvals
		SET status = 'consumed', consumed_at = ?
		WHERE id = ?
			AND status = 'approved'
			AND `+sqliteTimestampNanos("expires_at")+` > ?
	`, consumedAt, approvalID, consumedTime.UTC().UnixNano())
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if changed != 1 {
		if approvalExpiredAtDecision(current.ExpiresAt, consumedAt) {
			if err := tx.Rollback(); err != nil {
				return ApprovalTerminalization{}, err
			}
			transition, terminalizeErr := r.ExpireApprovalWithEvent(ctx, approvalID, consumedAt)
			if terminalizeErr != nil {
				return ApprovalTerminalization{}, terminalizeErr
			}
			return transition, ErrApprovalExpired
		}
		return ApprovalTerminalization{}, errors.New("approval is not approved")
	}
	record, err := approvalByID(ctx, tx, approvalID)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	event, err := appendApprovalLifecycleEventTx(ctx, tx, record, "approval.consumed", consumedAt)
	if err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := markApprovalDeliveryConfirmedTx(ctx, tx, record.ApprovalID, activeRow.stateVersion, consumedAt); err != nil {
		return ApprovalTerminalization{}, err
	}
	if err := tx.Commit(); err != nil {
		return ApprovalTerminalization{}, err
	}
	return ApprovalTerminalization{Approval: record, ApprovalEvent: event, Changed: true}, nil
}

type approvalQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func approvalByID(ctx context.Context, q approvalQuerier, approvalID string) (ApprovalRecord, error) {
	var record ApprovalRecord
	var toolCallID sql.NullString
	var approvalToken sql.NullString
	var approvalComment sql.NullString
	var denialReason sql.NullString
	var modelToolCallID sql.NullString
	var mcpServerID sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT a.id, a.run_id, a.tool_call_id, a.agent_id, COALESCE(tc.server_name, ''), a.tool_name,
			CASE WHEN length(CAST(a.args_json AS BLOB))<=131072 THEN a.args_json ELSE '' END, a.args_hash,
			a.status, a.approval_token, a.approval_comment, a.denial_reason, a.expires_at, tc.model_tool_call_id, tc.mcp_server_id
		FROM approvals a
		LEFT JOIN tool_calls tc ON tc.id = a.tool_call_id
		WHERE a.id = ?
	`, approvalID).Scan(
		&record.ApprovalID,
		&record.RunID,
		&toolCallID,
		&record.AgentID,
		&record.ServerName,
		&record.ToolName,
		&record.ArgsJSON,
		&record.ArgsHash,
		&record.Status,
		&approvalToken,
		&approvalComment,
		&denialReason,
		&record.ExpiresAt,
		&modelToolCallID,
		&mcpServerID,
	)
	if err != nil {
		return ApprovalRecord{}, err
	}
	if toolCallID.Valid {
		record.ToolCallID = toolCallID.String
	}
	if approvalToken.Valid {
		record.ApprovalToken = approvalToken.String
	}
	record.ApprovalComment = approvalComment
	record.DenialReason = denialReason
	if modelToolCallID.Valid {
		record.ModelToolCallID = modelToolCallID.String
	}
	if mcpServerID.Valid {
		record.MCPServerID = mcpServerID.String
	}
	return record, nil
}

// approvalFailureCategory is the repository's alias for the shared rule that
// maps an approval event type to the one category it may carry. The rule lives
// in runoutcome so the live writers here and the migration that rewrites
// historical rows cannot answer the question differently.
func approvalFailureCategory(eventType string) (runoutcome.Reason, bool) {
	return runoutcome.ApprovalFailureCategory(eventType)
}

// approvalLifecyclePayload is the shared approval projection. It is built
// separately from the append so an approval event that IS a run lifecycle
// transition can be emitted by the guarded transition core, carrying the
// resulting run state, instead of being appended beside it.
func approvalLifecyclePayload(approval ApprovalRecord, traceID string, eventType string) map[string]any {
	payload := map[string]any{
		"approvalId": approval.ApprovalID,
		"toolName":   approval.ToolName,
		"runId":      approval.RunID,
		"traceId":    traceID,
	}
	// tool_call_id is nullable, and the migration drops identity keys that are
	// empty rather than publishing a blank one. Emitting "" here would make a
	// freshly written approval failure distinguishable from a rewritten one on
	// exactly the key a client uses to join the event to its tool call.
	if approval.ToolCallID != "" {
		payload["toolCallId"] = approval.ToolCallID
	}
	if eventType == "approval.requested" {
		payload["argsSummary"] = approvalArgsSummary(approval.ArgsJSON)
	}
	if approval.ModelToolCallID != "" {
		payload["modelToolCallId"] = approval.ModelToolCallID
	}
	if category, ok := approvalFailureCategory(eventType); ok {
		payload["category"] = string(category)
	}
	return payload
}

func approvalLifecyclePayloadTx(ctx context.Context, tx *sql.Tx, approval ApprovalRecord, traceID string, eventType string) (map[string]any, error) {
	payload := approvalLifecyclePayload(approval, traceID, eventType)
	if eventType != "approval.requested" {
		return payload, nil
	}
	var serverName string
	if approval.ToolCallID != "" {
		_ = tx.QueryRowContext(ctx, `SELECT server_name FROM tool_calls WHERE id = ?`, approval.ToolCallID).Scan(&serverName)
	}
	if serverName != "integrations" || !integrationApprovalRenderSupported(approval.ToolName) {
		return payload, nil
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(approval.ArgsJSON), &args); err != nil {
		return nil, err
	}
	render, err := buildIntegrationApprovalRender(ctx, tx, approval.ToolName, args)
	if err != nil {
		return nil, err
	}
	payload["fullArguments"] = render
	return payload, nil
}

// terminalApproval is the identity of one approval that a run-level cleanup is
// ending. The two cleanups that revoke approvals in bulk — a run reaching a
// terminal state, and a recovery discarding an authorization it can no longer
// trust — read approvals directly rather than through ApprovalRecord, so this
// carries just the identity the projection is allowed to publish.
type terminalApproval struct {
	id, toolCallID, toolName, modelToolCallID string
}

// appendApprovalTerminalEventTx writes the terminal projection for one approval
// revoked by a run-level cleanup.
//
// Both cleanups used to hand-build this payload and label it with a category
// borrowed from whatever was failing around them — the run's own failure
// reason in one case, side_effect_uncertain in the other. Neither described the
// approval: an approval swept up by a terminal run or a lost lease expired,
// full stop. Routing both through one helper means the category comes from the
// event type, exactly as it does for the decided approvals, so a reader cannot
// tell whether an approval.expired was written by a decision path or a cleanup.
func appendApprovalTerminalEventTx(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	runID string,
	traceID string,
	approval terminalApproval,
	eventType string,
	createdAt string,
) (Event, error) {
	category, ok := approvalFailureCategory(eventType)
	if !ok {
		return Event{}, fmt.Errorf("%q is not an approval failure event", eventType)
	}
	payload := map[string]any{
		"approvalId": approval.id,
		"toolName":   approval.toolName,
		"category":   string(category),
	}
	if approval.toolCallID != "" {
		payload["toolCallId"] = approval.toolCallID
	}
	if approval.modelToolCallID != "" {
		payload["modelToolCallId"] = approval.modelToolCallID
	}
	payloadJSON, err := marshalEventPayload(payload)
	if err != nil {
		return Event{}, err
	}
	return appendRunEventTx(ctx, tx, sessionID, runID, traceID, eventType, payloadJSON, createdAt)
}

func appendApprovalLifecycleEventTx(ctx context.Context, tx *sql.Tx, approval ApprovalRecord, eventType string, createdAt string) (Event, error) {
	var sessionID, traceID string
	if err := tx.QueryRowContext(ctx, `SELECT session_id, trace_id FROM agent_runs WHERE id = ?`, approval.RunID).Scan(&sessionID, &traceID); err != nil {
		return Event{}, err
	}
	payload, err := approvalLifecyclePayloadTx(ctx, tx, approval, traceID, eventType)
	if err != nil {
		return Event{}, err
	}
	payloadJSON, err := marshalEventPayload(payload)
	if err != nil {
		return Event{}, err
	}
	return appendRunEventTx(ctx, tx, sessionID, approval.RunID, traceID, eventType, payloadJSON, createdAt)
}

// appendApprovalRunStateEventTx announces an approval lifecycle event on a run
// whose lifecycle did not change, carrying the state that is actually current.
//
// It is the fallback for the two events that normally ARE run transitions:
// when a run already has a pending approval, a second request does not move it
// to waiting approval, and when an earlier decision already resumed it, a
// second decision does not move it to running. The approval row still changed,
// so the event is owed — and it carries the same snapshot the transition-borne
// event would have carried, so one event type never arrives sometimes with a
// run state and sometimes without.
//
// The state must be the one the guarded transition just reported, read under
// the same transaction, rather than a fresh read that could disagree with it.
func appendApprovalRunStateEventTx(ctx context.Context, tx *sql.Tx, approval ApprovalRecord, eventType string, state RunState, createdAt string) (Event, error) {
	var sessionID, traceID string
	if err := tx.QueryRowContext(ctx, `SELECT session_id, trace_id FROM agent_runs WHERE id = ?`, approval.RunID).Scan(&sessionID, &traceID); err != nil {
		return Event{}, err
	}
	payload, err := approvalLifecyclePayloadTx(ctx, tx, approval, traceID, eventType)
	if err != nil {
		return Event{}, err
	}
	payloadJSON, err := marshalRunStatePayload(payload, state)
	if err != nil {
		return Event{}, err
	}
	return appendRunEventTx(ctx, tx, sessionID, approval.RunID, traceID, eventType, payloadJSON, createdAt)
}

type approvalRenderQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (r *Repository) IntegrationApprovalRender(ctx context.Context, toolName string, args map[string]any) (string, error) {
	return buildIntegrationApprovalRender(ctx, r.db, toolName, args)
}

func integrationApprovalRenderSupported(toolName string) bool {
	switch toolName {
	case "github.create_comment",
		"gmail.create_draft",
		"gcal.create_event",
		"caldav.create_event",
		"caldav.update_event",
		"caldav.delete_event",
		"notion.create_page",
		"notion.update_page",
		"notion.append_blocks",
		"m365.create_draft",
		"slack.post_message":
		return true
	default:
		return false
	}
}

func buildIntegrationApprovalRender(ctx context.Context, queryer approvalRenderQueryer, toolName string, args map[string]any) (string, error) {
	if toolName == "gmail.create_draft" {
		return buildGmailDraftApprovalRender(ctx, queryer, args)
	}
	connectionID, ok := args["connection_id"].(string)
	if !ok || connectionID == "" {
		return "", errors.New("connection_id is required")
	}
	switch toolName {
	case "github.create_comment":
		owner, ownerOK := args["owner"].(string)
		repo, repoOK := args["repo"].(string)
		body, bodyOK := args["body"].(string)
		number, numberOK := args["issue_number"].(float64)
		if !ownerOK || !repoOK || !bodyOK || !numberOK || owner == "" || repo == "" || number < 1 || number != float64(int(number)) {
			return "", errors.New("GitHub comment approval arguments are invalid")
		}
		if owner != strings.TrimSpace(owner) || repo != strings.TrimSpace(repo) {
			return "", errors.New("GitHub comment approval destination is not normalized")
		}
		var displayName string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'github' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
			return "", err
		}
		return fmt.Sprintf("Connection: %s (%s)\nDestination: api.github.com/%s/%s/issues/%d\nAction: create issue comment\n\nFull comment body:\n%s", displayName, connectionID, owner, repo, int(number), body), nil

	case "caldav.create_event":
		calHref, calOK := args["calendar_href"].(string)
		summary, sumOK := args["summary"].(string)
		start, startOK := args["start"].(string)
		end, endOK := args["end"].(string)
		if !calOK || !sumOK || !startOK || !endOK || calHref == "" || strings.TrimSpace(summary) == "" || strings.TrimSpace(start) == "" || strings.TrimSpace(end) == "" {
			return "", errors.New("CalDAV create_event approval arguments are invalid")
		}
		if calHref != strings.TrimSpace(calHref) {
			return "", errors.New("CalDAV calendar_href is not normalized")
		}
		var displayName, endpoint string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name, endpoint FROM integration_connections WHERE id = ? AND provider = 'caldav' AND status = 'connected'`, connectionID).Scan(&displayName, &endpoint); err != nil {
			return "", err
		}
		canonical, _, _, err := CanonicalCalDAVEndpoint(endpoint)
		if err != nil {
			return "", err
		}
		uid, _ := args["uid"].(string)
		classVal, _ := args["class"].(string)
		location, _ := args["location"].(string)
		description, _ := args["description"].(string)
		return fmt.Sprintf("Connection: %s (%s)\nDestination: %s (calendar %s)\nAction: create CalDAV event (If-None-Match: *)\nUID: %s\nSummary: %s\nStart: %s\nEnd: %s\nClass: %s\nLocation: %s\n\nDescription:\n%s", displayName, connectionID, canonical, calHref, uid, summary, start, end, classVal, location, description), nil

	case "caldav.update_event":
		eventHref, hrefOK := args["event_href"].(string)
		etag, etagOK := args["etag"].(string)
		summary, sumOK := args["summary"].(string)
		start, startOK := args["start"].(string)
		end, endOK := args["end"].(string)
		if !hrefOK || !etagOK || !sumOK || !startOK || !endOK || eventHref == "" || strings.TrimSpace(etag) == "" || strings.TrimSpace(summary) == "" || strings.TrimSpace(start) == "" || strings.TrimSpace(end) == "" {
			return "", errors.New("CalDAV update_event approval arguments require event_href, etag, summary, start, and end")
		}
		if eventHref != strings.TrimSpace(eventHref) {
			return "", errors.New("CalDAV event_href is not normalized")
		}
		var displayName, endpoint string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name, endpoint FROM integration_connections WHERE id = ? AND provider = 'caldav' AND status = 'connected'`, connectionID).Scan(&displayName, &endpoint); err != nil {
			return "", err
		}
		canonical, _, _, err := CanonicalCalDAVEndpoint(endpoint)
		if err != nil {
			return "", err
		}
		uid, _ := args["uid"].(string)
		classVal, _ := args["class"].(string)
		location, _ := args["location"].(string)
		description, _ := args["description"].(string)
		return fmt.Sprintf("Connection: %s (%s)\nDestination: %s (event %s)\nAction: update CalDAV event (If-Match: %s; omitted properties such as recurrence, attendees, alarms, and class are preserved from the server)\nUID: %s\nSummary: %s\nStart: %s\nEnd: %s\nClass: %s\nLocation: %s\n\nDescription:\n%s", displayName, connectionID, canonical, eventHref, etag, uid, summary, start, end, classVal, location, description), nil

	case "caldav.delete_event":
		eventHref, hrefOK := args["event_href"].(string)
		etag, etagOK := args["etag"].(string)
		if !hrefOK || !etagOK || eventHref == "" || strings.TrimSpace(etag) == "" {
			return "", errors.New("CalDAV delete_event approval arguments require event_href and etag")
		}
		if eventHref != strings.TrimSpace(eventHref) {
			return "", errors.New("CalDAV event_href is not normalized")
		}
		var displayName, endpoint string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name, endpoint FROM integration_connections WHERE id = ? AND provider = 'caldav' AND status = 'connected'`, connectionID).Scan(&displayName, &endpoint); err != nil {
			return "", err
		}
		canonical, _, _, err := CanonicalCalDAVEndpoint(endpoint)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Connection: %s (%s)\nDestination: %s (event %s)\nAction: delete CalDAV event (If-Match: %s)", displayName, connectionID, canonical, eventHref, etag), nil

	case "notion.create_page":
		parentID, parentOK := args["parent_page_id"].(string)
		title, titleOK := args["title"].(string)
		if !parentOK || !titleOK || parentID == "" || strings.TrimSpace(title) == "" {
			return "", errors.New("notion create_page approval arguments require parent_page_id and title")
		}
		if parentID != strings.TrimSpace(parentID) {
			return "", errors.New("notion parent_page_id is not normalized")
		}
		var displayName string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'notion' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
			return "", err
		}
		content, _ := args["content"].(string)
		if countNotionParagraphBlocks(content) > 25 {
			return "", errors.New("notion create_page content exceeds the 25-block ceiling")
		}
		return fmt.Sprintf("Connection: %s (%s)\nDestination: api.notion.com/v1/pages (parent %s)\nAction: create Notion page\nTitle: %s\n\nContent:\n%s", displayName, connectionID, parentID, title, content), nil

	case "notion.update_page":
		pageID, pageOK := args["page_id"].(string)
		if !pageOK || pageID == "" || pageID != strings.TrimSpace(pageID) {
			return "", errors.New("notion update_page approval arguments require normalized page_id")
		}
		title, hasTitle := args["title"].(string)
		archived, hasArchived := args["archived"].(bool)
		if (!hasTitle || strings.TrimSpace(title) == "") && !hasArchived {
			return "", errors.New("notion update_page requires title or archived")
		}
		var displayName string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'notion' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
			return "", err
		}
		return fmt.Sprintf("Connection: %s (%s)\nDestination: api.notion.com/v1/pages/%s\nAction: update Notion page\nTitle: %s\nArchived set: %t (%t)", displayName, connectionID, pageID, title, hasArchived, archived), nil

	case "notion.append_blocks":
		pageID, pageOK := args["page_id"].(string)
		blocks, blocksOK := args["blocks"].([]any)
		if !pageOK || !blocksOK || pageID == "" || pageID != strings.TrimSpace(pageID) || len(blocks) == 0 {
			return "", errors.New("notion append_blocks approval arguments require page_id and non-empty blocks")
		}
		var displayName string
		if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'notion' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
			return "", err
		}
		encoded, err := json.MarshalIndent(blocks, "", "  ")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Connection: %s (%s)\nDestination: api.notion.com/v1/blocks/%s/children\nAction: append %d Notion block(s)\n\nBlocks:\n%s", displayName, connectionID, pageID, len(blocks), string(encoded)), nil

	case "gcal.create_event":
		return buildGCalCreateEventApprovalRender(ctx, queryer, connectionID, args)

	case "m365.create_draft":
		return buildM365DraftApprovalRender(ctx, queryer, connectionID, args)

	case "slack.post_message":
		return buildSlackPostMessageApprovalRender(ctx, queryer, connectionID, args)

	default:
		return "", errors.New("integration approval render is not defined for this tool")
	}
}

func buildGCalCreateEventApprovalRender(ctx context.Context, queryer approvalRenderQueryer, connectionID string, args map[string]any) (string, error) {
	calID, calOK := args["calendar_id"].(string)
	summary, sumOK := args["summary"].(string)
	start, startOK := args["start"].(string)
	end, endOK := args["end"].(string)
	if !calOK || !sumOK || !startOK || !endOK || calID == "" || calID != strings.TrimSpace(calID) ||
		strings.TrimSpace(summary) == "" || strings.TrimSpace(start) == "" || strings.TrimSpace(end) == "" {
		return "", errors.New("google calendar create_event approval arguments are invalid")
	}
	if hasApprovalHeaderInjection(calID) || hasApprovalHeaderInjection(summary) || hasApprovalHeaderInjection(start) || hasApprovalHeaderInjection(end) {
		return "", errors.New("google calendar create_event approval arguments contain invalid control characters")
	}
	visibility, _ := args["visibility"].(string)
	location, _ := args["location"].(string)
	description, _ := args["description"].(string)
	if hasApprovalHeaderInjection(visibility) || hasApprovalHeaderInjection(location) {
		return "", errors.New("google calendar create_event approval arguments contain invalid control characters")
	}
	var attendees []string
	if rawAttendees, present := args["attendees"]; present && rawAttendees != nil {
		slice, ok := rawAttendees.([]any)
		if !ok {
			return "", errors.New("google calendar create_event attendees must be an array")
		}
		for _, item := range slice {
			addr, ok := item.(string)
			if !ok || strings.TrimSpace(addr) == "" || hasApprovalHeaderInjection(addr) {
				return "", errors.New("google calendar create_event attendee is invalid")
			}
			attendees = append(attendees, strings.TrimSpace(addr))
		}
	}
	var displayName string
	if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'google_workspace' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Connection: %s (%s)\nDestination: www.googleapis.com/calendar/v3/calendars/%s/events\nAction: create Google Calendar event\nSummary: %s\nStart: %s\nEnd: %s\n", displayName, connectionID, calID, strings.TrimSpace(summary), strings.TrimSpace(start), strings.TrimSpace(end))
	if strings.TrimSpace(visibility) != "" {
		fmt.Fprintf(&b, "Visibility: %s\n", strings.TrimSpace(visibility))
	}
	if strings.TrimSpace(location) != "" {
		fmt.Fprintf(&b, "Location: %s\n", strings.TrimSpace(location))
	}
	if len(attendees) > 0 {
		fmt.Fprintf(&b, "Attendees: %s\n", strings.Join(attendees, ", "))
	}
	fmt.Fprintf(&b, "\nDescription:\n%s", description)
	return b.String(), nil
}

func buildM365DraftApprovalRender(ctx context.Context, queryer approvalRenderQueryer, connectionID string, args map[string]any) (string, error) {
	to, toOK := args["to"].(string)
	subject, subjectOK := args["subject"].(string)
	body, bodyOK := args["body"].(string)
	if !toOK || !subjectOK || !bodyOK || strings.TrimSpace(to) == "" || strings.TrimSpace(subject) == "" || strings.TrimSpace(body) == "" {
		return "", errors.New("microsoft 365 draft approval arguments are invalid")
	}
	if hasApprovalHeaderInjection(to) || hasApprovalHeaderInjection(subject) {
		return "", errors.New("microsoft 365 draft approval header contains invalid control characters")
	}
	var cc string
	if raw, present := args["cc"]; present && raw != nil {
		v, ok := raw.(string)
		if !ok || hasApprovalHeaderInjection(v) {
			return "", errors.New("microsoft 365 draft cc is invalid")
		}
		cc = strings.TrimSpace(v)
	}
	var displayName, accountLabel string
	if err := queryer.QueryRowContext(ctx, `SELECT display_name, account_label FROM integration_connections WHERE id = ? AND provider = 'microsoft_365' AND status = 'connected'`, connectionID).Scan(&displayName, &accountLabel); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Connection: %s (%s)\nAccount: %s\nDestination: graph.microsoft.com/v1.0/me/messages (draft only — will not send)\nAction: create Microsoft 365 Outlook draft\nTo: %s\n", displayName, connectionID, accountLabel, strings.TrimSpace(to))
	if cc != "" {
		fmt.Fprintf(&b, "Cc: %s\n", cc)
	}
	fmt.Fprintf(&b, "Subject: %s\nRetention: Draft persists in your Outlook Drafts folder under tenant Microsoft 365 retention policies until deleted there.\n\nFull draft body:\n%s", strings.TrimSpace(subject), body)
	return b.String(), nil
}

func buildSlackPostMessageApprovalRender(ctx context.Context, queryer approvalRenderQueryer, connectionID string, args map[string]any) (string, error) {
	channelID, chOK := args["channel_id"].(string)
	text, textOK := args["text"].(string)
	if !chOK || !textOK || channelID == "" || channelID != strings.TrimSpace(channelID) || strings.TrimSpace(text) == "" {
		return "", errors.New("slack post_message approval arguments require normalized channel_id and text")
	}
	if hasApprovalHeaderInjection(channelID) {
		return "", errors.New("slack post_message channel_id contains invalid control characters")
	}
	var threadTS string
	if raw, present := args["thread_ts"]; present && raw != nil {
		v, ok := raw.(string)
		if !ok || v != strings.TrimSpace(v) || hasApprovalHeaderInjection(v) {
			return "", errors.New("slack post_message thread_ts is invalid")
		}
		threadTS = v
	}
	var displayName, accountLabel string
	if err := queryer.QueryRowContext(ctx, `SELECT display_name, account_label FROM integration_connections WHERE id = ? AND provider = 'slack' AND status = 'connected'`, connectionID).Scan(&displayName, &accountLabel); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Connection: %s (%s)\nWorkspace: %s\nDestination: slack.com/api/chat.postMessage (channel %s)\nAction: post Slack message\n", displayName, connectionID, accountLabel, channelID)
	if threadTS != "" {
		fmt.Fprintf(&b, "Thread: %s\n", threadTS)
	}
	fmt.Fprintf(&b, "\nFull message text:\n%s", text)
	return b.String(), nil
}

func countNotionParagraphBlocks(content string) int {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	total := 0
	for _, part := range strings.Split(normalized, "\n\n") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		runes := len([]rune(trimmed))
		total += (runes + 1999) / 2000
	}
	return total
}

func hasApprovalHeaderInjection(s string) bool {
	return strings.ContainsAny(s, "\r\n\x00")
}

func buildGmailDraftApprovalRender(ctx context.Context, queryer approvalRenderQueryer, args map[string]any) (string, error) {
	connectionID, ok := args["connection_id"].(string)
	if !ok || strings.TrimSpace(connectionID) == "" {
		return "", errors.New("connection_id is required")
	}
	to, toOK := args["to"].(string)
	subject, subjectOK := args["subject"].(string)
	body, bodyOK := args["body"].(string)
	if !toOK || !subjectOK || !bodyOK || strings.TrimSpace(to) == "" || strings.TrimSpace(subject) == "" || strings.TrimSpace(body) == "" {
		return "", errors.New("gmail draft approval arguments are invalid")
	}
	if hasApprovalHeaderInjection(to) || hasApprovalHeaderInjection(subject) {
		return "", errors.New("gmail draft approval header contains invalid control characters")
	}
	var cc, threadID, inReplyTo string
	if raw, present := args["cc"]; present && raw != nil {
		v, ok := raw.(string)
		if !ok || hasApprovalHeaderInjection(v) {
			return "", errors.New("gmail draft cc is invalid")
		}
		cc = strings.TrimSpace(v)
	}
	if raw, present := args["thread_id"]; present && raw != nil {
		v, ok := raw.(string)
		if !ok || hasApprovalHeaderInjection(v) {
			return "", errors.New("gmail draft thread_id is invalid")
		}
		threadID = strings.TrimSpace(v)
	}
	if raw, present := args["in_reply_to"]; present && raw != nil {
		v, ok := raw.(string)
		if !ok || hasApprovalHeaderInjection(v) {
			return "", errors.New("gmail draft in_reply_to is invalid")
		}
		inReplyTo = strings.TrimSpace(v)
	}
	var displayName string
	if err := queryer.QueryRowContext(ctx, `SELECT display_name FROM integration_connections WHERE id = ? AND provider = 'google_workspace' AND status = 'connected'`, connectionID).Scan(&displayName); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Connection: %s (%s)\nDestination: gmail.googleapis.com (draft only — will not send)\nAction: create Gmail draft\nTo: %s\n", displayName, connectionID, strings.TrimSpace(to))
	if cc != "" {
		fmt.Fprintf(&b, "Cc: %s\n", cc)
	}
	fmt.Fprintf(&b, "Subject: %s\n", strings.TrimSpace(subject))
	if threadID != "" {
		fmt.Fprintf(&b, "Thread: %s\n", threadID)
	}
	if inReplyTo != "" {
		fmt.Fprintf(&b, "In-Reply-To: %s\n", inReplyTo)
	}
	fmt.Fprintf(&b, "\nFull draft body:\n%s", body)
	return b.String(), nil
}

func approvalArgsSummary(argsJSON string) string {
	var args map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &args); err == nil {
		if path, ok := args["path"].(string); ok && path != "" {
			return "Requested change to " + path
		}
	}
	return "Requested tool use"
}

func expectOneRow(result sql.Result, message string) error {
	return expectOneRowErr(result, errors.New(message))
}

func expectOneRowErr(result sql.Result, noRowsErr error) error {
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return noRowsErr
	}
	return nil
}
