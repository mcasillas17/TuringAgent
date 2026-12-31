package repository

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

// MaxAttentionPageLimit is the Needs-you queue's page ceiling, the audit
// API's.
const MaxAttentionPageLimit = 100

var (
	ErrAttentionInvalidLimit = errors.New("attention page limit must be between 1 and 100")
	// ErrAttentionOccurrenceStale is a dismissal naming an occurrence that is
	// not the automation's latest failing one: a stale screen must not hide a
	// newer failure.
	ErrAttentionOccurrenceStale = errors.New("that occurrence is no longer the automation's latest failure")
)

// AttentionCursor is a position in the queue's total order: stage rank, then
// since descending, then source kind, then source id.
type AttentionCursor struct {
	Rank       int
	SinceNanos int64
	Kind       attention.Kind
	ID         string
}

// AttentionQuery is one page's read. After and Watermark come from the
// previous page; the first page has neither.
type AttentionQuery struct {
	After *AttentionCursor
	// Watermark is the first page's read time. A later page leaves out every
	// row whose since is after it.
	Watermark int64
	Limit     int
}

// AttentionRow is one owner obligation: the ids its action needs, the
// conditions its source established, and its sort key. It holds no tool
// arguments, message content or transcripts.
type AttentionRow struct {
	Kind       attention.Kind
	Conditions attention.Conditions
	SinceNanos int64
	// ID is the source id the order breaks ties by: the approval, delegation
	// or automation id, or the deletion receipt's session.
	ID                     string
	SessionID              string
	SessionTitle           string
	ApprovalID             string
	RunID                  string
	DelegationID           string
	AutomationID           string
	AutomationName         string
	OccurrenceKey          string
	Cause                  string
	WatchID                string
	WatchName              string
	WatchThreadID          string
	Repository             string
	IssueNumber            int32
	EventKind              string
	ElicitationID          string
	OperationID            string
	ServerName             string
	ToolName               string
	ReminderID             string
	ReminderTitle          string
	ReminderDueNanos       int64
	ReminderDeliveryStatus string
	SkillProposalID        string
	SkillID                string
	SkillImportID          string
	SkillProposalKind      string
	ToolCandidateID        string
	ToolCandidateName      string
	ToolCandidateSHA256    string
	ToolCandidateRuntime   string
}

// Cursor is the row's place in the queue's total order. An unclassifiable
// row keeps its source's place.
func (row AttentionRow) Cursor() AttentionCursor {
	return AttentionCursor{
		Rank: attention.Rank(attention.SourceStage(row.Kind)), SinceNanos: row.SinceNanos, Kind: row.Kind, ID: row.ID,
	}
}

// AttentionPage is at most Limit rows in order, whether more follow, and the
// watermark every later page of the pass applies.
type AttentionPage struct {
	Rows      []AttentionRow
	More      bool
	Watermark int64
}

// ListAttention reads one page of the queue in one read transaction. Each
// source reads at most Limit+1 rows after the cursor in its own bounded,
// indexed read, and the page is the first Limit of their merge.
//
// The first page records the current time as the pass's watermark. A later
// page reads the same sources with the same predicates but leaves out rows
// whose since is after the watermark, so a row that became due mid-pass is
// left to the next first page, which its attention.changed hint triggers,
// and never lands among pages already shown. Every page re-reads every row's
// current state: the cursor carries no authority.
func (r *Repository) ListAttention(ctx context.Context, query AttentionQuery) (AttentionPage, error) {
	if query.Limit <= 0 || query.Limit > MaxAttentionPageLimit {
		return AttentionPage{}, ErrAttentionInvalidLimit
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return AttentionPage{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixNano()
	if query.After == nil {
		query.Watermark = now
	}
	var rows []AttentionRow
	for _, source := range attentionSources {
		statement, args, read := source.statement(query, now)
		if !read {
			continue
		}
		sourceRows, err := readAttentionRows(ctx, tx, source.kind, statement, args)
		if err != nil {
			return AttentionPage{}, err
		}
		rows = append(rows, sourceRows...)
	}
	if err := tx.Commit(); err != nil {
		return AttentionPage{}, err
	}
	slices.SortFunc(rows, func(a, b AttentionRow) int {
		x, y := a.Cursor(), b.Cursor()
		return cmp.Or(cmp.Compare(x.Rank, y.Rank), cmp.Compare(y.SinceNanos, x.SinceNanos),
			cmp.Compare(x.Kind, y.Kind), strings.Compare(x.ID, y.ID))
	})
	page := AttentionPage{Rows: rows, Watermark: query.Watermark}
	if len(rows) > query.Limit {
		page.Rows, page.More = rows[:query.Limit], true
	}
	return page, nil
}

// DismissAttention hides one automation's failing occurrence from the queue
// until a newer one. In one transaction it reads the automation's latest
// occurrence and refuses a key that is not it, or an occurrence that is not
// failing, so a stale screen cannot hide a newer failure. Only automations
// can be dismissed: an id that names no automation is not found.
func (r *Repository) DismissAttention(ctx context.Context, automationID string, occurrenceKey string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var failing bool
	var current string
	err = tx.QueryRowContext(ctx, automationOccurrenceQuery, automationID).Scan(&failing, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAutomationNotFound
	}
	if err != nil {
		return err
	}
	if !failing || current == "" || current != occurrenceKey {
		return ErrAttentionOccurrenceStale
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE automations SET attention_dismissed_occurrence = ? WHERE id = ?`, occurrenceKey, automationID); err != nil {
		return err
	}
	return tx.Commit()
}

// latestRemoteEgressBlockRowID selects automation a's latest
// automation.remote_egress_blocked record newer than its last run: one seek
// on idx_audit_remote_egress_blocked. ClaimDueAutomation writes one when it
// blocks an occurrence before any run exists.
const latestRemoteEgressBlockRowID = `(
		SELECT candidate.rowid
		FROM audit_logs candidate
		WHERE candidate.action = 'automation.remote_egress_blocked'
			AND candidate.actor_id = a.id
			AND candidate.actor_type = 'automation'
			AND candidate.created_at > COALESCE(a.last_run_at, '')
		ORDER BY candidate.created_at DESC, candidate.rowid DESC
		LIMIT 1
	)`

// automationOccurrenceFrom joins automation a's latest occurrence: its latest
// remote-egress block newer than its last run (blocked) when there is one,
// otherwise its last run (run), whose conversation must still be active.
const automationOccurrenceFrom = `
	FROM automations a
	LEFT JOIN audit_logs blocked ON blocked.rowid = ` + latestRemoteEgressBlockRowID + `
	LEFT JOIN agent_runs run ON blocked.id IS NULL AND run.id = a.last_run_id
	LEFT JOIN sessions run_session ON run_session.id = run.session_id AND run_session.deletion_state = 'active'`

// automationOccurrenceKey is the occurrence key, stated once: the latest
// block's audit id, else the last run's id. Run and audit ids carry distinct
// prefixes, so the two kinds of key never collide.
const automationOccurrenceKey = `COALESCE(blocked.id, a.last_run_id, '')`

// automationOccurrenceFailing says the latest occurrence failed or was
// blocked. A run the owner cancelled did neither: its committed outcome says
// so, and nobody needs to act on it. Neither did a run the owner's quiet
// switch cancelled (owner_quiet, TUR-028a), which is the owner's own choice,
// not an obligation. A run whose conversation is being deleted is the
// owner's withdrawal, not a failure, and its row goes with the conversation.
const automationOccurrenceFailing = `(blocked.id IS NOT NULL OR (run_session.id IS NOT NULL AND (
		(run.status = 'failed' AND COALESCE(run.error_code, '') <> '` + WatchGrantRevokedCode + `')
		OR (run.status = 'cancelled'
			AND COALESCE(run.outcome_reason, '') <> '` + string(runoutcome.ReasonUserCancelled) + `'
			AND COALESCE(run.cancellation_reason, '') <> '` + runoutcome.CodeOwnerQuiet + `'))))`

// automationOccurrenceQuery is DismissAttention's read of one automation:
// whether it is enabled with a failing latest occurrence, and that
// occurrence's key.
const automationOccurrenceQuery = `
	SELECT a.enabled = 1 AND ` + automationOccurrenceFailing + `, ` + automationOccurrenceKey +
	automationOccurrenceFrom + `
	WHERE a.id = ?`

// attentionColumns is every source's select list, in readAttentionRows'
// order. qualifies is the source's condition as its read established it.
const attentionColumns = `source_id, since_ns, qualifies, session_id, session_title, approval_id, run_id,
	delegation_id, automation_id, automation_name, occurrence_key, cause,
	watch_id, watch_name, watch_thread_id, repository, issue_number, event_kind,
	elicitation_id, operation_id, server_name, tool_name,
	reminder_id, reminder_title, reminder_due_ns, reminder_delivery_status,
	skill_proposal_id, skill_id, skill_import_id, skill_proposal_kind,
	tool_candidate_id, tool_candidate_name, tool_candidate_sha256, tool_candidate_runtime`

type attentionSource struct {
	kind attention.Kind
	// read is the source's select of attentionColumns, with its arguments for
	// the read time now.
	read func(now int64) (string, []any)
}

// attentionSources are the queue's sources in kind order.
var attentionSources = []attentionSource{
	{kind: attention.KindApproval, read: approvalAttentionRead},
	{kind: attention.KindDelegation, read: consentAttentionRead},
	{kind: attention.KindAutomation, read: automationAttentionRead},
	{kind: attention.KindDeletion, read: deletionAttentionRead},
	{kind: attention.KindWatch, read: watchAttentionRead},
	{kind: attention.KindProposal, read: proposalAttentionRead},
	{kind: attention.KindMCPElicitation, read: mcpElicitationAttentionRead},
	{kind: attention.KindReminder, read: reminderAttentionRead},
	{kind: attention.KindToolCandidate, read: toolCandidateAttentionRead},
	{kind: attention.KindSkillProposal, read: skillProposalAttentionRead},
}

// approvalAttentionRead lists pending approvals by idx_approvals_status. A
// delegated task's appears under its parent conversation. An expiry that
// cannot be read keeps the approval listed, unclassified, because whether it
// is still pending cannot be told.
func approvalAttentionRead(now int64) (string, []any) {
	expires := sqliteTimestampNanos("a.expires_at")
	return `
		SELECT a.id AS source_id,
			COALESCE(` + sqliteTimestampNanos("a.created_at") + `, 0) AS since_ns,
			COALESCE(` + expires + ` > ?, 0) AS qualifies,
			s.id AS session_id, COALESCE(s.title, '') AS session_title,
			a.id AS approval_id, a.run_id AS run_id, COALESCE(d.id, '') AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, '' AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM approvals a
		JOIN agent_runs run ON run.id = a.run_id
		LEFT JOIN delegations d ON d.child_run_id = a.run_id OR d.result_run_id = a.run_id
		JOIN sessions s ON s.id = COALESCE(d.parent_session_id, run.session_id)
		WHERE a.status = 'pending'
			AND s.deletion_state = 'active'
			AND (` + expires + ` IS NULL OR ` + expires + ` > ?)`, []any{now, now}
}

// consentAttentionRead lists tasks held for consent by
// idx_delegations_consent_pending, named because the planner would otherwise
// drive from every queued run. A task that stopped waiting keeps its pending
// mark but is no longer queued.
func consentAttentionRead(int64) (string, []any) {
	return `
		SELECT d.id AS source_id,
			COALESCE(` + sqliteTimestampNanos("d.created_at") + `, 0) AS since_ns,
			1 AS qualifies,
			s.id AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, d.child_run_id AS run_id, d.id AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, '' AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM delegations d INDEXED BY idx_delegations_consent_pending
		JOIN agent_runs child ON child.id = d.child_run_id
		JOIN sessions s ON s.id = d.parent_session_id
		WHERE d.egress_consent = 'pending'
			AND child.status = 'queued'
			AND s.deletion_state = 'active'`, nil
}

// automationAttentionRead lists enabled automations whose latest occurrence
// failed or was blocked, unless the owner dismissed that occurrence. A
// failure stays until it is succeeded, dismissed or its automation disabled,
// however old it is.
func automationAttentionRead(int64) (string, []any) {
	return `
		SELECT a.id AS source_id,
			COALESCE(` + sqliteTimestampNanos("COALESCE(blocked.created_at, run.finished_at, run.created_at)") + `, 0) AS since_ns,
			1 AS qualifies,
			COALESCE(s.id, '') AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, CASE WHEN blocked.id IS NULL THEN COALESCE(a.last_run_id, '') ELSE '' END AS run_id,
			'' AS delegation_id, a.id AS automation_id, a.name AS automation_name,
			` + automationOccurrenceKey + ` AS occurrence_key,
			CASE
				WHEN blocked.id IS NOT NULL THEN
					COALESCE(CASE WHEN json_valid(blocked.payload_json) THEN json_extract(blocked.payload_json, '$.code') END, '')
				WHEN run.status = 'failed' THEN COALESCE(run.error_code, '')
				ELSE COALESCE(run.cancellation_reason, '')
			END AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime` + automationOccurrenceFrom + `
		LEFT JOIN sessions s ON s.id = a.session_id AND s.deletion_state = 'active'
		WHERE a.enabled = 1
			AND ` + automationOccurrenceFailing + `
			AND COALESCE(a.attention_dismissed_occurrence, '') <> ` + automationOccurrenceKey, nil
}

// deletionAttentionRead lists the owner's deletion receipts held failed and
// retryable, the ones PendingSessionDeletionReceipts lists; a child's is its
// parent's to finish. A receipt's since is its begin: its quiesce deadline
// less the quiesce lease.
func deletionAttentionRead(int64) (string, []any) {
	return `
		SELECT d.session_id AS source_id,
			COALESCE(` + sqliteTimestampNanos("d.quiesce_deadline_at") + ` - ?, 0) AS since_ns,
			1 AS qualifies,
			d.session_id AS session_id, '' AS session_title,
			'' AS approval_id, '' AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, COALESCE(d.error_code, '') AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM session_deletions d
		WHERE d.state = 'failed_external'
			AND d.retryable = 1
			AND d.parent_session_id IS NULL`, []any{sessionDeletionQuiesceLease.Nanoseconds()}
}

// watchAttentionRead lists enabled proactive GitHub watches suspended by a
// definitive source failure (401, unexpected redirect, unavailable connection,
// or 3 consecutive access failures) via idx_watches_suspended_attention.
func watchAttentionRead(int64) (string, []any) {
	return `
		SELECT w.id AS source_id,
			COALESCE(` + sqliteTimestampNanos("COALESCE(w.suspended_at, w.updated_at)") + `, 0) AS since_ns,
			1 AS qualifies,
			'' AS session_id, '' AS session_title,
			'' AS approval_id, '' AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, COALESCE(w.suspended_cause, '') AS cause,
			w.id AS watch_id, w.name AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM watches w
		WHERE w.enabled = 1
			AND w.suspended = 1
			AND w.deleting = 0`, nil
}

// proposalAttentionRead lists open, undismissed PRO-001 watch proposals whose
// backing excerpt is still held, via idx_watch_threads_open_proposals. Never
// reads excerpt text: only summary identifiers for the queue.
func proposalAttentionRead(int64) (string, []any) {
	return `
		SELECT t.id AS source_id,
			COALESCE(` + sqliteTimestampNanos("COALESCE(t.proposal_opened_at, t.updated_at)") + `, 0) AS since_ns,
			1 AS qualifies,
			COALESCE(s.id, '') AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, '' AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, COALESCE(t.proposal_reason, '') AS cause,
			w.id AS watch_id, w.name AS watch_name, t.id AS watch_thread_id,
			COALESCE(r.display_name, t.repo_display_name, '') AS repository,
			t.issue_number AS issue_number,
			COALESCE(e.event_kind, '') AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM watch_threads t
		JOIN watches w ON w.id = t.watch_id AND w.deleting = 0
		JOIN watch_events e ON e.id = t.proposal_event_id AND e.excerpt_held = 1 AND e.dismiss_generation >= t.dismiss_generation
		LEFT JOIN watch_repositories r ON r.watch_id = t.watch_id AND r.repo_id = t.repo_id
		LEFT JOIN sessions s ON s.id = t.session_id AND s.deletion_state = 'active'
		WHERE t.proposal_status = 'open'
			AND t.dismissed_at IS NULL`, nil
}

// mcpElicitationAttentionRead lists pending, unexpired MCP 2026-07-28
// user-answered form elicitation requests on active chat conversations.
func mcpElicitationAttentionRead(now int64) (string, []any) {
	return `
		SELECT e.id AS source_id,
			e.created_at_ns AS since_ns,
			1 AS qualifies,
			s.id AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, e.run_id AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, '' AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			e.id AS elicitation_id, COALESCE(e.operation_id, '') AS operation_id,
			e.server_name AS server_name, e.tool_name AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM mcp_elicitation_requests e
		JOIN sessions s ON s.id = e.session_id AND s.deletion_state = 'active' AND s.kind = 'chat'
		WHERE e.status = 'pending'
			AND e.expires_at_ns > ?`, []any{now}
}

// reminderAttentionRead lists due or missed-delivery PRS-001 reminders via
// idx_reminders_attention. Projects summary metadata only (never reminder body).
func reminderAttentionRead(int64) (string, []any) {
	return `
		SELECT r.id AS source_id,
			r.due_at_ns AS since_ns,
			1 AS qualifies,
			COALESCE(s.id, '') AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, '' AS run_id, '' AS delegation_id,
			COALESCE(r.automation_id, '') AS automation_id, '' AS automation_name, '' AS occurrence_key,
			COALESCE(r.delivery_reason_code, '') AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			r.id AS reminder_id, r.title AS reminder_title, r.due_at_ns AS reminder_due_ns,
			COALESCE(r.delivery_status, '') AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM reminders r
		LEFT JOIN sessions s ON s.id = r.session_id AND s.deletion_state = 'active'
		WHERE r.status = 'due'`, nil
}

// skillProposalAttentionRead lists pending self-authored skill candidates
// (SKL-003) and skill improvement proposals (SKL-004) staged in SKL-002
// quarantine, via idx_skill_proposals_pending_attention. Carries only summary
// identifiers — never SKILL.md bytes or transcripts.
func skillProposalAttentionRead(int64) (string, []any) {
	return `
		SELECT p.id AS source_id,
			p.created_at_ns AS since_ns,
			1 AS qualifies,
			COALESCE(s.id, '') AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, p.source_run_id AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key,
			CASE WHEN p.capability_changed = 1 THEN 'capability_changed' ELSE '' END AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, '' AS server_name, '' AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			p.id AS skill_proposal_id, p.skill_id AS skill_id, p.import_id AS skill_import_id,
			p.proposal_kind AS skill_proposal_kind,
			'' AS tool_candidate_id, '' AS tool_candidate_name, '' AS tool_candidate_sha256, '' AS tool_candidate_runtime
		FROM skill_proposals p
		JOIN sessions s ON s.id = p.source_session_id AND s.deletion_state = 'active'
		WHERE p.status = 'pending'`, nil
}

// toolCandidateAttentionRead lists staged, inert XTOOL-002 tool candidates
// awaiting owner review via idx_xtool_candidates_pending_attention. Never
// returns source code: only summary identifiers and SHA-256 revision.
func toolCandidateAttentionRead(int64) (string, []any) {
	return `
		SELECT c.id AS source_id,
			c.created_at_ns AS since_ns,
			1 AS qualifies,
			COALESCE(s.id, '') AS session_id, COALESCE(s.title, '') AS session_title,
			'' AS approval_id, COALESCE(c.proposed_by_run_id, '') AS run_id, '' AS delegation_id,
			'' AS automation_id, '' AS automation_name, '' AS occurrence_key, c.origin AS cause,
			'' AS watch_id, '' AS watch_name, '' AS watch_thread_id, '' AS repository, 0 AS issue_number, '' AS event_kind,
			'' AS elicitation_id, '' AS operation_id, 'xtools' AS server_name, ('xtools.' || c.name) AS tool_name,
			'' AS reminder_id, '' AS reminder_title, 0 AS reminder_due_ns, '' AS reminder_delivery_status,
			'' AS skill_proposal_id, '' AS skill_id, '' AS skill_import_id, '' AS skill_proposal_kind,
			c.id AS tool_candidate_id, c.display_name AS tool_candidate_name,
			c.source_sha256 AS tool_candidate_sha256, c.runtime AS tool_candidate_runtime
		FROM xtool_candidates c
		LEFT JOIN sessions s ON s.id = c.proposed_by_session_id AND s.deletion_state = 'active'
		WHERE c.status = 'pending_review'`, nil
}

// statement is the source's read for one page: its rows after the cursor in
// the total order, at or before the watermark on a later page, at most
// Limit+1. Within a source the stage rank and kind are constants, so it
// compares its rank with the cursor's first: an earlier stage reads nothing
// and a later one every row. In the cursor's stage it compares since before
// kind, because since is the order's second key and kind its third. read is
// false when the source has nothing after the cursor.
func (s attentionSource) statement(query AttentionQuery, now int64) (string, []any, bool) {
	inner, args := s.read(now)
	var where []string
	if after := query.After; after != nil {
		rank := attention.Rank(attention.SourceStage(s.kind))
		switch {
		case rank < after.Rank:
			return "", nil, false
		case rank > after.Rank:
		case s.kind < after.Kind:
			where = append(where, `since_ns < ?`)
			args = append(args, after.SinceNanos)
		case s.kind == after.Kind:
			where = append(where, `(since_ns < ? OR (since_ns = ? AND source_id > ?))`)
			args = append(args, after.SinceNanos, after.SinceNanos, after.ID)
		default:
			where = append(where, `since_ns <= ?`)
			args = append(args, after.SinceNanos)
		}
		where = append(where, `since_ns <= ?`)
		args = append(args, query.Watermark)
	}
	statement := `SELECT ` + attentionColumns + ` FROM (` + inner + `)`
	if len(where) > 0 {
		statement += ` WHERE ` + strings.Join(where, ` AND `)
	}
	statement += ` ORDER BY since_ns DESC, source_id ASC LIMIT ?`
	return statement, append(args, query.Limit+1), true
}

func readAttentionRows(ctx context.Context, tx *sql.Tx, kind attention.Kind, statement string, args []any) ([]AttentionRow, error) {
	rows, err := tx.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var read []AttentionRow
	for rows.Next() {
		row := AttentionRow{Kind: kind}
		var qualifies bool
		if err := rows.Scan(&row.ID, &row.SinceNanos, &qualifies, &row.SessionID, &row.SessionTitle, &row.ApprovalID,
			&row.RunID, &row.DelegationID, &row.AutomationID, &row.AutomationName, &row.OccurrenceKey, &row.Cause,
			&row.WatchID, &row.WatchName, &row.WatchThreadID, &row.Repository, &row.IssueNumber, &row.EventKind,
			&row.ElicitationID, &row.OperationID, &row.ServerName, &row.ToolName,
			&row.ReminderID, &row.ReminderTitle, &row.ReminderDueNanos, &row.ReminderDeliveryStatus,
			&row.SkillProposalID, &row.SkillID, &row.SkillImportID, &row.SkillProposalKind,
			&row.ToolCandidateID, &row.ToolCandidateName, &row.ToolCandidateSHA256, &row.ToolCandidateRuntime); err != nil {
			return nil, err
		}
		switch kind {
		case attention.KindApproval:
			row.Conditions.PendingApproval = qualifies
		case attention.KindDelegation:
			row.Conditions.PendingConsent = qualifies
		case attention.KindMCPElicitation:
			row.Conditions.PendingInput = qualifies
		case attention.KindAutomation:
			row.Conditions.BlockedAutomation = qualifies
		case attention.KindDeletion:
			row.Conditions.RetryableDeletion = qualifies
		case attention.KindWatch:
			row.Conditions.SuspendedWatch = qualifies
		case attention.KindProposal:
			row.Conditions.OpenProposal = qualifies
		case attention.KindReminder:
			row.Conditions.DueReminder = qualifies
		case attention.KindSkillProposal:
			row.Conditions.PendingSkillProposal = qualifies
		case attention.KindToolCandidate:
			row.Conditions.PendingToolCandidate = qualifies
		}
		read = append(read, row)
	}
	return read, rows.Err()
}
