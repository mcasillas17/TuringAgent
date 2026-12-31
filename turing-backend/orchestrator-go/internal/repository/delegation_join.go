package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

const (
	// Match mcp-files' real sandbox path bounds (safe_fs.go) so promoted child
	// artifacts use the same physical path limits as mcp-files itself.
	maxSandboxPhysicalPathBytes = 4096
	maxSandboxPhysicalPathDepth = 64
)

// joinedDelegation is one finished task as its join reports it.
type joinedDelegation struct {
	id, childSessionID, childRunID, profileID string
	displayName, emoji, externalAgentName     string
	state, outcomeReason, errorCode           string
	cancellationCode, finishedAt, result      string
	// egressConsent and egressTools are the consent the task asked for, if
	// any, and the tools it covered.
	egressConsent, egressToolsJSON string
	handoffFilesJSON               string
	returnFiles                    []string
	omittedReturnFiles             int
}

// maybeJoinTx is the join, run inside the transaction that terminalizes
// runID, whether runID is a child or the parent that delegated. It acts only
// once the parent's conversation is active, the parent has completed, it has
// a delegation not yet joined, and every one of its delegations has finished;
// otherwise it writes nothing and returns no error, so the terminalization
// that called it still commits.
//
// When it acts it writes, in this transaction: the results in the parent's
// conversation as a role-system delegation_results message, unframed; one
// delegation.finished per delegation; the continuation run that answers for
// Turing from the results; and every delegation marked joined, so it cannot
// run twice. It returns the continuation's run ID and the events to publish.
//
// Everything it reads is in the database. What the continuation may use was
// frozen onto the parent beside its roster, and it pins what the parent
// pinned, because it finishes the parent's turn.
func maybeJoinTx(ctx context.Context, tx *sql.Tx, runID string) (string, []Event, error) {
	parentRunID := runID
	var parent sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT parent_run_id FROM delegations WHERE child_run_id = ?`, runID).Scan(&parent)
	switch {
	case err == nil:
		parentRunID = parent.String
	case !errors.Is(err, sql.ErrNoRows):
		return "", nil, err
	}
	// A run that neither delegated nor started deferred MCP operations stops
	// at one indexed check.
	var unjoined bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM delegations WHERE parent_run_id = ? AND joined = 0)
			OR EXISTS(SELECT 1 FROM mcp_deferred_operations WHERE parent_run_id = ? AND joined = 0)`,
		parentRunID, parentRunID).Scan(&unjoined); err != nil {
		return "", nil, err
	}
	if !unjoined {
		return "", nil, nil
	}
	var status, sessionID, traceID, provider, model, deletionState string
	var outstanding bool
	err = tx.QueryRowContext(ctx, `
		SELECT run.status, run.session_id, run.trace_id, run.model_provider, run.model_name, session.deletion_state,
			(EXISTS(SELECT 1 FROM delegations d JOIN agent_runs child ON child.id = d.child_run_id
				WHERE d.parent_run_id = run.id AND child.status NOT IN ('completed', 'failed', 'cancelled'))
			OR EXISTS(SELECT 1 FROM mcp_deferred_operations op
				WHERE op.parent_run_id = run.id AND op.status IN ('pending', 'working', 'cancel_requested')))
		FROM agent_runs run JOIN sessions session ON session.id = run.session_id
		WHERE run.id = ?`, parentRunID).Scan(&status, &sessionID, &traceID, &provider, &model, &deletionState, &outstanding)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if deletionState != "active" || status != lifecycleCompleted || outstanding {
		return "", nil, nil
	}
	// MCPP-005 and agent-team continuations are local-model only: neither
	// original consent nor child consent authorizes a new remote-provider run.
	if provider != backendegress.LocalProvider {
		return "", nil, nil
	}

	delegations, err := joinedDelegationsTx(ctx, tx, parentRunID)
	if err != nil {
		return "", nil, err
	}
	deferredOps, err := joinedMCPDeferredOperationsTx(ctx, tx, parentRunID)
	if err != nil {
		return "", nil, err
	}
	totalItems := len(delegations) + len(deferredOps)
	if totalItems == 0 {
		return "", nil, nil
	}
	continuation, err := runTeamContinuation(ctx, tx, parentRunID)
	if err != nil {
		return "", nil, err
	}
	resultMaxBytes := continuation.ResultMaxBytes
	if resultMaxBytes <= 0 {
		resultMaxBytes = backendegress.DefaultDelegationResultMaxBytes
	}
	// The frozen cap was validated against the delegation limit configured
	// when the parent was enqueued, and a restart can raise that limit or the
	// turn may mix delegations with deferred MCP operations. Cutting each
	// result to what totalItems leave room for keeps the per-result cut the
	// only one; the frame's own 64 KiB bound is the backstop.
	resultMaxBytes = max(min(resultMaxBytes, backendegress.DelegationResultBudget(totalItems)), 1)
	tools := continuation.Tools
	if tools == nil {
		tools = []string{}
	}
	continuationRunID := ids.New("run")
	remainingReturn := backendegress.DelegationReturnMaxFiles
	for i := range delegations {
		if delegations[i].state != lifecycleCompleted {
			continue
		}
		authored, omitted, err := childAuthoredSandboxArtifactsTx(
			ctx, tx,
			delegations[i].childSessionID,
			delegations[i].childRunID,
			handoffPathSet(delegations[i].handoffFilesJSON),
			remainingReturn,
		)
		if err != nil {
			return "", nil, err
		}
		delegations[i].omittedReturnFiles = omitted
		for _, art := range authored {
			targetLogical := path.Join(backendegress.DelegationReturnDirPrefix, delegations[i].id, art.LogicalPath)
			if !returnArtifactFits(sessionID, continuationRunID, targetLogical) {
				delegations[i].omittedReturnFiles++
				continue
			}
			delegations[i].returnFiles = append(delegations[i].returnFiles, targetLogical)
			remainingReturn--
		}
	}
	content := joinedResultsContent(delegations, deferredOps, resultMaxBytes)
	userText, err := backendegress.FrameRetrievedContent(backendegress.DelegationResultsFraming(), []byte(content))
	if err != nil {
		return "", nil, err
	}

	anchor, err := insertSessionAnchorTx(ctx, tx, sessionID, continuationRunID,
		"system", backendegress.DelegationResultsContentType, content)
	if err != nil {
		return "", nil, err
	}
	var events []Event
	for _, delegation := range delegations {
		if _, err := tx.ExecContext(ctx, `
			UPDATE delegations SET joined = 1, finished_at = ?, result_bytes = ?, error_code = ? WHERE id = ?`,
			nullableText(delegation.finishedAt), len(delegation.result), nullableText(delegation.code()), delegation.id); err != nil {
			return "", nil, err
		}
		payload, err := json.Marshal(map[string]any{
			"delegationId":      delegation.id,
			"parentRunId":       parentRunID,
			"childRunId":        delegation.childRunID,
			"childSessionId":    delegation.childSessionID,
			"profileId":         delegation.profileID,
			"displayName":       delegation.displayName,
			"emoji":             delegation.emoji,
			"state":             delegation.state,
			"summary":           specialistName(delegation.emoji, delegation.displayName) + " " + delegation.outcome(),
			"continuationRunId": continuationRunID,
		})
		if err != nil {
			return "", nil, err
		}
		finished, err := appendRunEventTx(ctx, tx, sessionID, parentRunID, traceID,
			"delegation.finished", string(payload), anchor.CreatedAt)
		if err != nil {
			return "", nil, err
		}
		events = append(events, finished)
	}
	for _, op := range deferredOps {
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations SET joined = 1, updated_at = ? WHERE id = ?`,
			anchor.CreatedAt, op.ID); err != nil {
			return "", nil, err
		}
		op.Joined = true
		op.ContinuationRunID = continuationRunID
		op.UpdatedAt = anchor.CreatedAt
		payload, err := json.Marshal(mcpOperationEventPayload(op))
		if err != nil {
			return "", nil, err
		}
		finished, err := appendRunEventTx(ctx, tx, sessionID, parentRunID, traceID,
			"mcp.operation.finished", string(payload), anchor.CreatedAt)
		if err != nil {
			return "", nil, err
		}
		events = append(events, finished)
	}

	inherited, err := continuationInheritanceTx(ctx, tx, parentRunID, tools)
	if err != nil {
		return "", nil, err
	}
	continuationPayload := map[string]any{
		"userText":                       userText,
		"requestedTools":                 tools,
		"requiredContextTokens":          inherited.requiredContextTokens,
		"minimumWorkerMaxConcurrentRuns": 0,
		"skills":                         inherited.skills,
		"externalAgent":                  nil,
		// No egress decision: a consent the parent carried never covers a
		// turn that holds a specialist's output.
		"egressDecision":            nil,
		"selectedTools":             tools,
		"pinnedPersona":             inherited.persona,
		"pinnedProfile":             inherited.profile,
		"memorySnapshotFingerprint": inherited.fingerprint,
		// Specialist text must not choose what the continuation may call
		// or steer a recall query.
		"enforceSelectedTools": true,
		"skipAutomaticRecall":  true,
		// Only a worker that frames a join as data may replay one.
		"minimumTeamProtocolVersion": 1,
	}
	if inherited.memoryPolicy != nil {
		policy := *inherited.memoryPolicy
		policy.Recall = false
		continuationPayload["memoryPolicy"] = policy
	}
	queued, err := insertQueuedRunTx(ctx, tx, queuedRun{
		runID: continuationRunID, sessionID: sessionID, anchor: anchor, continuesRunID: parentRunID,
		modelProvider: provider, model: model,
		payload: continuationPayload,
	})
	if err != nil {
		return "", nil, err
	}
	return continuationRunID, append(events, queued), nil
}

func joinedDelegationsTx(ctx context.Context, tx *sql.Tx, parentRunID string) ([]joinedDelegation, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.child_session_id, d.child_run_id, d.profile_id,
			COALESCE(json_extract(job.payload_json, '$.agentProfile.displayName'), d.profile_id),
			COALESCE(json_extract(job.payload_json, '$.agentProfile.emoji'), ''),
			COALESCE(json_extract(job.payload_json, '$.externalAgent.displayName'), ''),
			child.status, child.outcome_reason, COALESCE(child.error_code, ''),
			COALESCE(child.cancellation_reason, ''), COALESCE(child.finished_at, ''), COALESCE(reply.content, ''),
			d.egress_consent, d.egress_tools_json, d.handoff_files_json
		FROM delegations d
		JOIN agent_runs child ON child.id = d.child_run_id
		LEFT JOIN jobs job ON job.run_id = child.id
		LEFT JOIN messages reply ON reply.id = child.assistant_message_id
		WHERE d.parent_run_id = ? AND d.joined = 0
		ORDER BY d.created_at, d.id`, parentRunID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var delegations []joinedDelegation
	for rows.Next() {
		var d joinedDelegation
		if err := rows.Scan(&d.id, &d.childSessionID, &d.childRunID, &d.profileID, &d.displayName, &d.emoji,
			&d.externalAgentName, &d.state, &d.outcomeReason, &d.errorCode, &d.cancellationCode, &d.finishedAt,
			&d.result, &d.egressConsent, &d.egressToolsJSON, &d.handoffFilesJSON); err != nil {
			return nil, err
		}
		delegations = append(delegations, d)
	}
	return delegations, rows.Err()
}

// code is the error code a finished delegation records: the failure's, or
// the cancellation's, and none for a completed task.
func (d joinedDelegation) code() string {
	switch d.state {
	case lifecycleFailed:
		return d.errorCode
	case lifecycleCancelled:
		return d.cancellationCode
	}
	return ""
}

// outcome is how a task ended, in the orchestrator's words, and which tools
// the user declined to let it use. It says nothing of whether the task ran
// without them: one declined and then cancelled never ran at all.
func (d joinedDelegation) outcome() string {
	outcome := delegationStatePhraseFor(d.state, d.outcomeReason, d.code(), d.externalAgentName)
	var declined []string
	if d.egressConsent == egressConsentDeclined && d.code() != runoutcome.CodeEgressConsentDeclined &&
		json.Unmarshal([]byte(d.egressToolsJSON), &declined) == nil && len(declined) > 0 {
		outcome += "; you declined its use of " + strings.Join(declined, ", ")
	}
	return outcome
}

// joinedResultsContent formats the unframed join body across specialist
// delegations, deferred remote MCP operations, or a mix of both. When only
// delegations exist it preserves delegationResultsContent byte-for-byte.
func joinedResultsContent(delegations []joinedDelegation, deferredOps []MCPDeferredOperation, resultMaxBytes int) string {
	if len(deferredOps) == 0 {
		return delegationResultsContent(delegations, resultMaxBytes)
	}
	var content strings.Builder
	switch {
	case len(delegations) == 0:
		fmt.Fprintf(&content, "Results of the %d remote MCP operation(s) Turing started, in the order they were requested.", len(deferredOps))
	default:
		fmt.Fprintf(&content, "Results of the %d delegated task(s) and %d remote MCP operation(s), in the order they were requested.", len(delegations), len(deferredOps))
	}
	for _, d := range delegations {
		appendDelegationResultSection(&content, d, resultMaxBytes)
	}
	for _, op := range deferredOps {
		appendDeferredOperationResultSection(&content, op, resultMaxBytes)
	}
	return content.String()
}

func appendDeferredOperationResultSection(content *strings.Builder, op MCPDeferredOperation, resultMaxBytes int) {
	toolLabel := utf8Prefix(op.ServerName, 128) + "/" + utf8Prefix(op.ToolName, 128)
	outcome := deferredOperationOutcomePhrase(op)
	fmt.Fprintf(content, "\n\n## Remote MCP %s (operation %s): %s\n", toolLabel, utf8Prefix(op.ID, 64), utf8Prefix(outcome, 256))
	body := strings.TrimSpace(op.ResultJSON)
	if body == "" {
		if op.CancelReceiptSummary != "" {
			body = op.CancelReceiptSummary
		} else if op.StatusMessage != "" {
			body = op.StatusMessage
		}
	}
	switch result := utf8Prefix(body, resultMaxBytes); {
	case strings.TrimSpace(body) == "":
		content.WriteString("(no result)")
	case len(result) < len(body):
		content.WriteString(result)
		fmt.Fprintf(content, "\n[Result cut: %d of %d bytes kept.]", len(result), len(body))
	default:
		content.WriteString(result)
	}
}

func deferredOperationOutcomePhrase(op MCPDeferredOperation) string {
	switch op.Status {
	case MCPDeferredStatusCompleted:
		if op.ResultIsError {
			return "completed (tool returned an error)"
		}
		return "completed"
	case MCPDeferredStatusFailed:
		if op.ErrorCode == "unsupported_input_required" {
			return "failed (remote server requested unsupported interactive input)"
		}
		if op.ErrorCode != "" {
			return "failed (" + op.ErrorCode + ")"
		}
		return "failed"
	case MCPDeferredStatusCancelled:
		return "cancelled"
	case MCPDeferredStatusUnknownOutcome:
		if op.ErrorCode != "" {
			return "unknown outcome (" + op.ErrorCode + ")"
		}
		return "unknown outcome"
	default:
		return op.Status
	}
}

// delegationResultsContent is a join's stored, unframed content: each task in
// the order it was asked for, who did it, how it ended, and its result, cut
// to resultMaxBytes on a character boundary with the cut said out loud. The
// header and the cut notice fit DelegationResultHeaderBytes, so the whole
// fits the one frame configuration validated it against.
func delegationResultsContent(delegations []joinedDelegation, resultMaxBytes int) string {
	var content strings.Builder
	fmt.Fprintf(&content, "Results of the %d task(s) Turing delegated, in the order they were asked for.", len(delegations))
	for _, d := range delegations {
		appendDelegationResultSection(&content, d, resultMaxBytes)
	}
	return content.String()
}

func appendDelegationResultSection(content *strings.Builder, d joinedDelegation, resultMaxBytes int) {
	who := strings.TrimSpace(utf8Prefix(d.emoji, 32) + " " + utf8Prefix(d.displayName, 256))
	fmt.Fprintf(content, "\n\n## %s (%s): %s\n", who, utf8Prefix(d.profileID, 128), utf8Prefix(d.outcome(), 256))
	filesNote := ""
	textBudget := resultMaxBytes
	if len(d.returnFiles) > 0 || d.omittedReturnFiles > 0 {
		switch {
		case len(d.returnFiles) > 0 && d.omittedReturnFiles > 0:
			filesNote = fmt.Sprintf(
				"\n\nFiles created (read-only copies): %s (+ %d additional file(s) not promoted)",
				strings.Join(d.returnFiles, ", "), d.omittedReturnFiles,
			)
		case len(d.returnFiles) > 0:
			filesNote = "\n\nFiles created (read-only copies): " + strings.Join(d.returnFiles, ", ")
		default:
			filesNote = fmt.Sprintf(
				"\n\nFiles created: %d file(s) not promoted (join return limit reached or path ineligible)",
				d.omittedReturnFiles,
			)
		}
		if maxNote := resultMaxBytes / 2; maxNote > 0 && len(filesNote) > maxNote {
			filesNote = utf8Prefix(filesNote, maxNote)
		}
		textBudget = max(resultMaxBytes-len(filesNote), 1)
	}
	switch result := utf8Prefix(d.result, textBudget); {
	case strings.TrimSpace(d.result) == "":
		content.WriteString("(no result)")
	case len(result) < len(d.result):
		content.WriteString(result)
		fmt.Fprintf(content, "\n[Result cut: %d of %d bytes kept.]", len(result), len(d.result))
	default:
		content.WriteString(result)
	}
	content.WriteString(filesNote)
}

func handoffPathSet(filesJSON string) map[string]struct{} {
	if filesJSON == "" || filesJSON == "[]" {
		return nil
	}
	var files []string
	if err := json.Unmarshal([]byte(filesJSON), &files); err != nil || len(files) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(files))
	for _, f := range files {
		set[path.Clean("/" + f)[1:]] = struct{}{}
	}
	return set
}

func returnArtifactFits(parentSessionID, continuationRunID, targetLogicalPath string) bool {
	physical := OwnedSandboxPath(parentSessionID, continuationRunID, targetLogicalPath)
	return len(physical) <= maxSandboxPhysicalPathBytes && len(strings.Split(physical, "/")) <= maxSandboxPhysicalPathDepth
}

// ContinuationReturnHandoffs discovers finalized child-authored sandbox files
// from completed delegations of continuesRunID, reserves manifest rows for them
// on the parent continuation run, and returns the copy specifications along
// with the parent session's deletion generation at reservation time. When no
// child wrote any file, it writes nothing and returns nil.
func (r *Repository) ContinuationReturnHandoffs(
	ctx context.Context,
	parentSessionID, continuationRunID, continuesRunID string,
) ([]DelegationArtifactCopy, int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.child_session_id, d.child_run_id, d.handoff_files_json
		FROM delegations d
		JOIN agent_runs child ON child.id = d.child_run_id
		WHERE d.parent_run_id = ? AND d.joined = 1 AND child.status = 'completed'
		ORDER BY d.created_at, d.id`, continuesRunID)
	if err != nil {
		return nil, 0, err
	}
	type childInfo struct {
		id, sessionID, runID, handoffJSON string
	}
	var children []childInfo
	for rows.Next() {
		var c childInfo
		if err := rows.Scan(&c.id, &c.sessionID, &c.runID, &c.handoffJSON); err != nil {
			return nil, 0, errors.Join(err, rows.Close())
		}
		children = append(children, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, 0, err
	}

	remaining := backendegress.DelegationReturnMaxFiles
	type planned struct {
		sourceSessionID    string
		logicalPath        string
		targetLogicalPath  string
		sourcePhysicalPath string
		targetPhysicalPath string
	}
	var plans []planned
	for _, child := range children {
		if remaining <= 0 {
			break
		}
		authored, _, err := childAuthoredSandboxArtifactsTx(
			ctx, tx, child.sessionID, child.runID, handoffPathSet(child.handoffJSON), remaining,
		)
		if err != nil {
			return nil, 0, err
		}
		for _, art := range authored {
			targetLogical := path.Join(backendegress.DelegationReturnDirPrefix, child.id, art.LogicalPath)
			if !returnArtifactFits(parentSessionID, continuationRunID, targetLogical) {
				continue
			}
			plans = append(plans, planned{
				sourceSessionID:    child.sessionID,
				logicalPath:        art.LogicalPath,
				targetLogicalPath:  targetLogical,
				sourcePhysicalPath: art.PhysicalPath,
				targetPhysicalPath: OwnedSandboxPath(parentSessionID, continuationRunID, targetLogical),
			})
			remaining--
			if remaining <= 0 {
				break
			}
		}
	}
	if len(plans) == 0 {
		return nil, 0, nil
	}
	generation, err := sessionDeletionGeneration(ctx, tx, parentSessionID)
	if err != nil {
		return nil, 0, err
	}
	copies := make([]DelegationArtifactCopy, 0, len(plans))
	for _, plan := range plans {
		reserved, _, err := reserveSandboxArtifactTx(ctx, tx, ReserveSandboxArtifactInput{
			SessionID:          parentSessionID,
			RunID:              continuationRunID,
			LogicalPath:        plan.targetLogicalPath,
			PhysicalPath:       plan.targetPhysicalPath,
			DeletionGeneration: generation,
		})
		if err != nil {
			return nil, 0, err
		}
		copies = append(copies, DelegationArtifactCopy{
			ArtifactID:         reserved.ArtifactID,
			SourceSessionID:    plan.sourceSessionID,
			LogicalPath:        plan.logicalPath,
			TargetLogicalPath:  plan.targetLogicalPath,
			SourcePhysicalPath: plan.sourcePhysicalPath,
			TargetPhysicalPath: plan.targetPhysicalPath,
		})
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return copies, generation, nil
}

// FailUnsentContinuationArtifacts fails a claimed-but-unsent continuation run
// whose child -> parent artifact promotion failed, releasing its pending_send
// execution in the same transaction so the worker stays healthy and dispatch
// moves on to other chats immediately.
func (r *Repository) FailUnsentContinuationArtifacts(ctx context.Context, assignment Assignment) (RunTransitionResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RunTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var unsent bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM agent_runs run
			JOIN jobs job ON job.run_id = run.id
			WHERE run.id = ? AND run.continues_run_id IS NOT NULL
				AND run.status = 'running' AND run.execution_active = 1
				AND run.execution_state = 'pending_send'
				AND run.execution_attempt_id = ? AND run.worker_id = ?
				AND job.id = ? AND job.status = 'in_progress' AND job.assignment_attempt_id = ?
		)`, assignment.RunID, assignment.AttemptID, assignment.WorkerID, assignment.JobID, assignment.AttemptID).Scan(&unsent)
	if err != nil {
		return RunTransitionResult{}, err
	}
	if !unsent {
		return RunTransitionResult{}, ErrAssignmentFenced
	}
	// failRunTx (with PreserveExecution: false) already releases the run's
	// pending_send execution and marks the job failed in this transaction.
	result, err := failRunTx(ctx, tx, FailRunInput{
		RunID:              assignment.RunID,
		Failure:            runoutcome.ArtifactHandoffFailedFailure(),
		allowedFrom:        []string{lifecycleRunning},
		resolveVersionInTx: true,
	})
	if err != nil {
		return RunTransitionResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return RunTransitionResult{}, err
	}
	return result, nil
}

// utf8Prefix is the longest prefix of value within maxBytes that ends on a
// character boundary.
func utf8Prefix(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}

// continuationInheritance is what a continuation takes from its parent's job.
type continuationInheritance struct {
	skills                json.RawMessage
	persona               PinnedPersonaSnapshot
	profile               PinnedProfileSnapshot
	memoryPolicy          *EffectiveMemoryPolicy
	fingerprint           string
	requiredContextTokens int
}

// continuationInheritanceTx reads the parent's frozen skills, pinned persona
// and profile, and context requirement, and fingerprints the pins against the
// continuation's own tools.
func continuationInheritanceTx(ctx context.Context, tx *sql.Tx, parentRunID string, tools []string) (continuationInheritance, error) {
	var skills, persona, profile, memoryPolicy sql.NullString
	var inherited continuationInheritance
	if err := tx.QueryRowContext(ctx, `
		SELECT json_extract(payload_json, '$.skills'), json_extract(payload_json, '$.pinnedPersona'),
			json_extract(payload_json, '$.pinnedProfile'), json_extract(payload_json, '$.memoryPolicy'),
			COALESCE(json_extract(payload_json, '$.requiredContextTokens'), 0)
		FROM jobs WHERE run_id = ?`, parentRunID).Scan(&skills, &persona, &profile, &memoryPolicy, &inherited.requiredContextTokens); err != nil {
		return continuationInheritance{}, err
	}
	// The parent's skills exactly as frozen; a parent with none carries null,
	// and so does its continuation.
	if skills.Valid {
		inherited.skills = json.RawMessage(skills.String)
	}
	// A pin the parent did not carry is withheld, never invented.
	inherited.persona = PinnedPersonaSnapshot{Withheld: true}
	if persona.Valid {
		if err := json.Unmarshal([]byte(persona.String), &inherited.persona); err != nil {
			return continuationInheritance{}, err
		}
	}
	inherited.profile = PinnedProfileSnapshot{Withheld: true}
	if profile.Valid {
		if err := json.Unmarshal([]byte(profile.String), &inherited.profile); err != nil {
			return continuationInheritance{}, err
		}
	}
	if memoryPolicy.Valid {
		var policy EffectiveMemoryPolicy
		if err := json.Unmarshal([]byte(memoryPolicy.String), &policy); err != nil {
			return continuationInheritance{}, err
		}
		inherited.memoryPolicy = &policy
	}
	fingerprint, err := backendegress.MemorySnapshotFingerprint(
		continuationMemoryPreimage(inherited.persona, inherited.profile, tools))
	if err != nil {
		return continuationInheritance{}, err
	}
	inherited.fingerprint = fingerprint
	return inherited, nil
}

// continuationMemoryPreimage rebuilds the preimage the parent's pins came
// from, bound to the continuation's tools.
func continuationMemoryPreimage(persona PinnedPersonaSnapshot, profile PinnedProfileSnapshot, tools []string) backendegress.MemorySnapshot {
	return backendegress.MemorySnapshot{
		PersonaID:                  persona.PersonaID,
		PersonaDisplayName:         persona.DisplayName,
		PersonaBody:                persona.Body,
		PersonaContentHash:         persona.ContentHash,
		PersonaWithheld:            persona.Withheld,
		PersonaSensitivity:         persona.Sensitivity,
		PersonaSensitivityOverride: persona.SensitivityOverride,
		ProfileID:                  profile.ProfileID,
		ProfileBody:                profile.Body,
		ProfileContentHash:         profile.ContentHash,
		ProfileWithheld:            profile.Withheld,
		ProfileSensitivity:         profile.Sensitivity,
		ProfileSensitivityOverride: profile.SensitivityOverride,
		MemoryToolsSelected:        backendegress.SelectedToolsIncludeMemory(tools),
	}.Canonical()
}
