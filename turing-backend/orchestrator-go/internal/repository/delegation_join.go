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
	id, childSessionID, childRunID, resultRunID, profileID string
	displayName, emoji, externalAgentName                  string
	askedByDelegationID, askedByProfileID                  string
	askedByDisplayName, askedByEmoji, rootRunID            string
	depth                                                  int
	state, outcomeReason, errorCode                        string
	cancellationCode, finishedAt, result                   string
	// egressConsent and egressTools are the consent the task asked for, if
	// any, and the tools it covered.
	egressConsent, egressToolsJSON string
	selectedTools                  []string
	handoffFiles                   []string
	handoffFilesJSON               string
	handoffState                   string
	toolCallCount                  int
	returnFiles                    []string
	omittedReturnFiles             int
}

// maybeJoinTx is the join, run inside the transaction that terminalizes
// runID, whether runID is a child, a specialist continuation, or the parent
// that delegated. It supports both Turing -> specialist joins and brokered
// specialist -> peer specialist joins (AGT-004) without Turing spending a
// relay model call.
func maybeJoinTx(ctx context.Context, tx *sql.Tx, runID string) (string, []Event, error) {
	// 1. Check once whether runID itself owns unjoined delegations or deferred
	// MCP operations (O(1) via indexed parent_run_id lookups). Only a completed
	// run can join its own children; a failed or cancelled specialist run
	// settles its stopped children and must still join upward to its own parent!
	var hasOwnUnjoined bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM delegations WHERE parent_run_id = ? AND joined = 0)
			OR EXISTS(SELECT 1 FROM mcp_deferred_operations WHERE parent_run_id = ? AND joined = 0)`,
		runID, runID).Scan(&hasOwnUnjoined); err != nil {
		return "", nil, err
	}
	if hasOwnUnjoined {
		var ownStatus string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM agent_runs WHERE id = ?`, runID).Scan(&ownStatus); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", nil, nil
			}
			return "", nil, err
		}
		if ownStatus == lifecycleCompleted {
			return tryJoinParentTx(ctx, tx, runID)
		}
	}
	// 2. Otherwise, check via indexed unique keys whether runID is the active
	// run (child_run_id with no result_run_id yet, or result_run_id) of an
	// unjoined delegation, and try joining its parent run.
	var parentRunID string
	err := tx.QueryRowContext(ctx, `
		SELECT parent_run_id FROM delegations
		WHERE child_run_id = ? AND result_run_id IS NULL AND joined = 0`, runID).Scan(&parentRunID)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `
			SELECT parent_run_id FROM delegations
			WHERE result_run_id = ? AND joined = 0`, runID).Scan(&parentRunID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	return tryJoinParentTx(ctx, tx, parentRunID)
}

func tryJoinParentTx(ctx context.Context, tx *sql.Tx, parentRunID string) (string, []Event, error) {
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
	var status, sessionID, sessionKind, traceID, provider, model, deletionState string
	var outstanding bool
	err := tx.QueryRowContext(ctx, `
		SELECT run.status, run.session_id, session.kind, run.trace_id, run.model_provider, run.model_name, session.deletion_state,
			(EXISTS(
				SELECT 1 FROM delegations d
				JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
				WHERE d.parent_run_id = run.id
					AND (
						eff.status NOT IN ('completed', 'failed', 'cancelled')
						OR (d.result_run_id IS NULL AND eff.status = 'completed' AND EXISTS (
							SELECT 1 FROM delegations sub WHERE sub.parent_run_id = d.child_run_id AND sub.joined = 0
						))
					)
			)
			OR EXISTS(SELECT 1 FROM mcp_deferred_operations op
				WHERE op.parent_run_id = run.id AND op.status IN ('pending', 'working', 'cancel_requested')))
		FROM agent_runs run JOIN sessions session ON session.id = run.session_id
		WHERE run.id = ?`, parentRunID).Scan(&status, &sessionID, &sessionKind, &traceID, &provider, &model, &deletionState, &outstanding)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if deletionState != "active" || status != lifecycleCompleted || outstanding {
		return "", nil, nil
	}

	// Determine whether parentRunID is a specialist run (joining brokered
	// team.ask results into its own delegation session) or a root chat turn.
	var parentDelegationID string
	eventSessionID := sessionID
	eventRunID := parentRunID
	eventTraceID := traceID
	isSpecialistParent := sessionKind == "delegation"
	if isSpecialistParent {
		var rootSessionID, rootRunID, parentErrCode string
		err := tx.QueryRowContext(ctx, `
			SELECT id, parent_session_id, root_run_id, COALESCE(error_code, '')
			FROM delegations WHERE child_run_id = ?`, parentRunID).
			Scan(&parentDelegationID, &rootSessionID, &rootRunID, &parentErrCode)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, nil
		}
		if err != nil {
			return "", nil, err
		}
		// Never queue a specialist continuation if this delegation itself was
		// already stopped (for example while waiting on peers).
		if parentErrCode != "" {
			return "", nil, nil
		}
		var rootDeletionState, rootTraceID string
		if err := tx.QueryRowContext(ctx, `
			SELECT s.deletion_state, r.trace_id
			FROM agent_runs r JOIN sessions s ON s.id = r.session_id
			WHERE r.id = ?`, rootRunID).Scan(&rootDeletionState, &rootTraceID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", nil, nil
			}
			return "", nil, err
		}
		if rootDeletionState != "active" {
			return "", nil, nil
		}
		// Never queue a specialist continuation after any ancestor run in the
		// chain has failed or been cancelled.
		ancestorEnded, err := hasEndedAncestorTx(ctx, tx, parentDelegationID)
		if err != nil {
			return "", nil, err
		}
		if ancestorEnded {
			return "", nil, nil
		}
		eventSessionID = rootSessionID
		eventRunID = rootRunID
		eventTraceID = rootTraceID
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
	contProvider, contModel := provider, model
	if !isSpecialistParent && continuation.ModelProvider != "" && continuation.Model != "" {
		contProvider, contModel = continuation.ModelProvider, continuation.Model
	}
	// Continuations carry no egress decision and must never send specialist
	// results off-machine to a remote model. If a non-local provider ever
	// reaches this backstop, settle the join without queuing a continuation
	// rather than rolling back the child run's terminal transition.
	queueContinuation := contProvider == backendegress.LocalProvider
	continuationRunID := ""
	if queueContinuation {
		continuationRunID = ids.New("run")
	}
	if !isSpecialistParent && queueContinuation {
		candidates := make([]returnArtifactCandidate, 0, len(delegations))
		indexByID := make(map[string]int, len(delegations))
		for i := range delegations {
			if delegations[i].state != lifecycleCompleted {
				continue
			}
			indexByID[delegations[i].id] = i
			candidates = append(candidates, returnArtifactCandidate{
				delegationID:   delegations[i].id,
				childSessionID: delegations[i].childSessionID,
				childRunID:     delegations[i].childRunID,
				resultRunID:    delegations[i].resultRunID,
				handoffJSON:    delegations[i].handoffFilesJSON,
			})
		}
		planned, omittedByID, err := planTurnReturnArtifacts(ctx, tx, sessionID, continuationRunID, candidates)
		if err != nil {
			return "", nil, err
		}
		for id, omitted := range omittedByID {
			if idx, ok := indexByID[id]; ok {
				delegations[idx].omittedReturnFiles = omitted
			}
		}
		for _, item := range planned {
			if idx, ok := indexByID[item.delegationID]; ok {
				delegations[idx].returnFiles = append(delegations[idx].returnFiles, item.targetLogicalPath)
			}
		}
	}
	var content string
	if len(deferredOps) > 0 {
		content = joinedResultsContent(delegations, deferredOps, resultMaxBytes)
	} else {
		content = delegationResultsContentFor(delegations, resultMaxBytes, isSpecialistParent)
	}
	var anchorCreatedAt string
	var anchor sessionAnchor
	if queueContinuation {
		anchor, err = insertSessionAnchorTx(ctx, tx, sessionID, continuationRunID,
			"system", backendegress.DelegationResultsContentType, content)
		if err != nil {
			return "", nil, err
		}
		anchorCreatedAt = anchor.CreatedAt
	} else {
		if err := insertSessionMessageTx(ctx, tx, sessionID, "system",
			backendegress.DelegationResultsContentType, content); err != nil {
			return "", nil, err
		}
		anchorCreatedAt = now()
	}
	var events []Event
	for _, delegation := range delegations {
		if _, err := tx.ExecContext(ctx, `
			UPDATE delegations SET joined = 1, finished_at = ?, result_bytes = ?, error_code = ? WHERE id = ?`,
			nullableText(delegation.finishedAt), len(delegation.result), nullableText(delegation.code()), delegation.id); err != nil {
			return "", nil, err
		}
		finishedStepSummary := delegationStepSummary(DelegationRecord{
			State:           delegation.state,
			Joined:          true,
			HandoffState:    delegation.handoffState,
			HandoffFiles:    delegation.handoffFiles,
			ReturnArtifacts: delegation.returnFiles,
			ToolCallCount:   delegation.toolCallCount,
		})
		finishedMap := map[string]any{
			"delegationId":      delegation.id,
			"parentRunId":       parentRunID,
			"rootRunId":         eventRunID,
			"childRunId":        delegation.childRunID,
			"activeRunId":       effectiveRunIDFor(delegation.childRunID, delegation.resultRunID),
			"childSessionId":    delegation.childSessionID,
			"profileId":         delegation.profileID,
			"displayName":       delegation.displayName,
			"emoji":             delegation.emoji,
			"state":             delegation.state,
			"summary":           specialistName(delegation.emoji, delegation.displayName) + " " + delegation.outcome(),
			"stepSummary":       finishedStepSummary,
			"traceId":           eventTraceID,
			"selectedTools":     append([]string{}, delegation.selectedTools...),
			"handoffFiles":      append([]string{}, delegation.handoffFiles...),
			"handoffState":      delegation.handoffState,
			"toolCallCount":     delegation.toolCallCount,
			"continuationRunId": continuationRunID,
			"depth":             delegation.depth,
		}
		if len(delegation.returnFiles) > 0 {
			finishedMap["returnArtifacts"] = append([]string{}, delegation.returnFiles...)
		}
		if code := delegation.code(); code != "" {
			finishedMap["errorCode"] = code
		}
		if delegation.askedByDelegationID != "" {
			finishedMap["askedByDelegationId"] = delegation.askedByDelegationID
			finishedMap["askedByProfileId"] = delegation.askedByProfileID
			finishedMap["askedByDisplayName"] = delegation.askedByDisplayName
			finishedMap["askedByEmoji"] = delegation.askedByEmoji
		}
		payload, err := json.Marshal(finishedMap)
		if err != nil {
			return "", nil, err
		}
		finished, err := appendRunEventTx(ctx, tx, eventSessionID, eventRunID, eventTraceID,
			"delegation.finished", string(payload), anchorCreatedAt)
		if err != nil {
			return "", nil, err
		}
		events = append(events, finished)
	}
	for _, op := range deferredOps {
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations SET joined = 1, updated_at = ? WHERE id = ?`,
			anchorCreatedAt, op.ID); err != nil {
			return "", nil, err
		}
		op.Joined = true
		op.ContinuationRunID = continuationRunID
		op.UpdatedAt = anchorCreatedAt
		payload, err := json.Marshal(mcpOperationEventPayload(op))
		if err != nil {
			return "", nil, err
		}
		finished, err := appendRunEventTx(ctx, tx, sessionID, parentRunID, traceID,
			"mcp.operation.finished", string(payload), anchorCreatedAt)
		if err != nil {
			return "", nil, err
		}
		events = append(events, finished)
	}
	if !queueContinuation {
		return "", events, nil
	}
	userText, err := backendegress.FrameRetrievedContent(backendegress.DelegationResultsFraming(), []byte(content))
	if err != nil {
		return "", nil, err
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
	if isSpecialistParent && len(inherited.agentProfile) > 0 {
		continuationPayload["agentProfile"] = inherited.agentProfile
	}
	if inherited.memoryPolicy != nil {
		policy := *inherited.memoryPolicy
		policy.Recall = false
		policy.ExternalRecall = false
		policy.ExternalDelegation = false
		continuationPayload["memoryPolicy"] = policy
	}
	contLocalEngineID := strings.TrimSpace(continuation.LocalEngineID)
	if contLocalEngineID == "" && contProvider == provider && contModel == model {
		contLocalEngineID = inherited.localEngineID
	}
	if contProvider == backendegress.LocalProvider && contLocalEngineID != "" {
		continuationPayload["localEngineId"] = contLocalEngineID
	}
	var contFrozenCaps *ProviderCapabilityRecord
	if contProvider == provider && contModel == model {
		contFrozenCaps = inherited.frozenCapabilities
		if inherited.reasoningEffort != "" {
			continuationPayload["reasoningEffort"] = inherited.reasoningEffort
		}
		if inherited.requiredMaxOutputTokens > 0 {
			continuationPayload["requiredMaxOutputTokens"] = inherited.requiredMaxOutputTokens
		}
		if len(inherited.requiredModalities) > 0 {
			continuationPayload["requiredModalities"] = inherited.requiredModalities
		}
	}
	queued, err := insertQueuedRunTx(ctx, tx, queuedRun{
		runID: continuationRunID, sessionID: sessionID, anchor: anchor, continuesRunID: parentRunID,
		modelProvider: contProvider, model: contModel,
		frozenCapabilities: contFrozenCaps,
		payload:            continuationPayload,
	})
	if err != nil {
		return "", nil, err
	}
	events = append(events, queued)
	if isSpecialistParent {
		if _, err := tx.ExecContext(ctx, `UPDATE delegations SET result_run_id = ? WHERE id = ?`,
			continuationRunID, parentDelegationID); err != nil {
			return "", nil, err
		}
		updated, err := reportDelegationTx(ctx, tx, continuationRunID, anchor.CreatedAt)
		if err != nil {
			return "", nil, err
		}
		events = append(events, updated...)
	}
	return continuationRunID, events, nil
}

func effectiveRunIDFor(childRunID, resultRunID string) string {
	if resultRunID != "" {
		return resultRunID
	}
	return childRunID
}

func hasEndedAncestorTx(ctx context.Context, tx *sql.Tx, delegationID string) (bool, error) {
	var ended bool
	err := tx.QueryRowContext(ctx, `
		WITH RECURSIVE anc(id, asked_by_delegation_id, parent_run_id, root_run_id) AS (
			SELECT id, asked_by_delegation_id, parent_run_id, root_run_id
			FROM delegations WHERE id = ?
			UNION ALL
			SELECT d.id, d.asked_by_delegation_id, d.parent_run_id, d.root_run_id
			FROM delegations d JOIN anc ON d.id = anc.asked_by_delegation_id
		)
		SELECT EXISTS(
			SELECT 1 FROM anc
			JOIN agent_runs r ON r.id = anc.parent_run_id OR r.id = anc.root_run_id
			WHERE r.status IN ('failed', 'cancelled')
		)`, delegationID).Scan(&ended)
	return ended, err
}

func joinedDelegationsTx(ctx context.Context, tx *sql.Tx, parentRunID string) ([]joinedDelegation, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.child_session_id, d.child_run_id, COALESCE(d.result_run_id, ''), d.profile_id,
			COALESCE(json_extract(job.payload_json, '$.agentProfile.displayName'), d.profile_id),
			COALESCE(json_extract(job.payload_json, '$.agentProfile.emoji'), ''),
			COALESCE(json_extract(job.payload_json, '$.externalAgent.displayName'), ''),
			COALESCE(d.asked_by_delegation_id, ''),
			COALESCE(asker.profile_id, ''),
			COALESCE(json_extract(asker_job.payload_json, '$.agentProfile.displayName'), COALESCE(asker.profile_id, '')),
			COALESCE(json_extract(asker_job.payload_json, '$.agentProfile.emoji'), ''),
			d.root_run_id,
			d.depth,
			eff.status, eff.outcome_reason, COALESCE(eff.error_code, ''),
			COALESCE(eff.cancellation_reason, ''), COALESCE(d.error_code, ''),
			COALESCE(eff.finished_at, COALESCE(d.finished_at, '')), COALESCE(reply.content, ''),
			d.egress_consent, d.egress_tools_json,
			COALESCE(json_extract(job.payload_json, '$.selectedTools'), '[]'),
			d.handoff_files_json, d.handoff_state,
			(SELECT COUNT(*) FROM tool_calls tc
				WHERE tc.run_id = d.child_run_id
					OR (d.result_run_id IS NOT NULL AND tc.run_id = d.result_run_id))
		FROM delegations d
		JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
		LEFT JOIN jobs job ON job.run_id = d.child_run_id
		LEFT JOIN delegations asker ON asker.id = d.asked_by_delegation_id
		LEFT JOIN jobs asker_job ON asker_job.run_id = asker.child_run_id
		LEFT JOIN messages reply ON reply.id = eff.assistant_message_id
		WHERE d.parent_run_id = ? AND d.joined = 0
		ORDER BY d.created_at, d.id`, parentRunID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var delegations []joinedDelegation
	for rows.Next() {
		var d joinedDelegation
		var delegationErrCode, selectedToolsJSON string
		if err := rows.Scan(&d.id, &d.childSessionID, &d.childRunID, &d.resultRunID, &d.profileID, &d.displayName, &d.emoji,
			&d.externalAgentName, &d.askedByDelegationID, &d.askedByProfileID, &d.askedByDisplayName, &d.askedByEmoji,
			&d.rootRunID, &d.depth, &d.state, &d.outcomeReason, &d.errorCode, &d.cancellationCode, &delegationErrCode, &d.finishedAt,
			&d.result, &d.egressConsent, &d.egressToolsJSON, &selectedToolsJSON, &d.handoffFilesJSON, &d.handoffState, &d.toolCallCount); err != nil {
			return nil, err
		}
		if selectedToolsJSON != "" && selectedToolsJSON != "null" {
			if err := json.Unmarshal([]byte(selectedToolsJSON), &d.selectedTools); err != nil {
				return nil, err
			}
		}
		if d.handoffFilesJSON != "" && d.handoffFilesJSON != "null" {
			if err := json.Unmarshal([]byte(d.handoffFilesJSON), &d.handoffFiles); err != nil {
				return nil, err
			}
		}
		if stoppedState, stoppedReason, stoppedCode, ok := stoppedWaitingDelegationOutcome(d.state, delegationErrCode); ok {
			d.state = stoppedState
			d.outcomeReason = stoppedReason
			d.cancellationCode = stoppedCode
		}
		delegations = append(delegations, d)
	}
	return delegations, rows.Err()
}

func childAuthoredSandboxArtifactsForDelegation(
	ctx context.Context,
	q rowsQuerier,
	childSessionID, childRunID, resultRunID string,
	handoffPaths map[string]struct{},
	limit int,
) ([]ChildAuthoredArtifact, int, error) {
	first, omitted, err := childAuthoredSandboxArtifactsTx(ctx, q, childSessionID, childRunID, handoffPaths, limit)
	if err != nil || resultRunID == "" || resultRunID == childRunID {
		return first, omitted, err
	}
	remaining := limit - len(first)
	if remaining <= 0 {
		extra, extraOmitted, err := childAuthoredSandboxArtifactsTx(ctx, q, childSessionID, resultRunID, handoffPaths, 0)
		return first, omitted + len(extra) + extraOmitted, err
	}
	second, secondOmitted, err := childAuthoredSandboxArtifactsTx(ctx, q, childSessionID, resultRunID, handoffPaths, remaining)
	if err != nil {
		return nil, 0, err
	}
	return append(first, second...), omitted + secondOmitted, nil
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
	return delegationResultsContentFor(delegations, resultMaxBytes, false)
}

func delegationResultsContentFor(delegations []joinedDelegation, resultMaxBytes int, forSpecialist bool) string {
	var content strings.Builder
	if forSpecialist {
		fmt.Fprintf(&content, "Results of the %d peer request(s) you asked, in the order they were requested.", len(delegations))
	} else {
		fmt.Fprintf(&content, "Results of the %d task(s) Turing delegated, in the order they were asked for.", len(delegations))
	}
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

type returnArtifactCandidate struct {
	delegationID   string
	childSessionID string
	childRunID     string
	resultRunID    string
	handoffJSON    string
}

type plannedReturnArtifact struct {
	delegationID       string
	sourceSessionID    string
	logicalPath        string
	targetLogicalPath  string
	sourcePhysicalPath string
	targetPhysicalPath string
}

// planTurnReturnArtifacts is the single shared rule deciding which
// child-authored sandbox files from one root chat turn's completed delegations
// are promoted into continuationRunID under the turn-wide
// DelegationReturnMaxFiles cap and returnArtifactFits path bounds. Used by
// maybeJoinTx, ContinuationReturnHandoffs, and DelegationRecord reads so live
// events, file copies, and reopened cards can never disagree.
func planTurnReturnArtifacts(
	ctx context.Context,
	q rowsQuerier,
	parentSessionID, continuationRunID string,
	children []returnArtifactCandidate,
) ([]plannedReturnArtifact, map[string]int, error) {
	if parentSessionID == "" || continuationRunID == "" || len(children) == 0 {
		return nil, nil, nil
	}
	remaining := backendegress.DelegationReturnMaxFiles
	omittedByID := make(map[string]int, len(children))
	var plans []plannedReturnArtifact
	for _, child := range children {
		authored, omitted, err := childAuthoredSandboxArtifactsForDelegation(
			ctx, q,
			child.childSessionID, child.childRunID, child.resultRunID,
			handoffPathSet(child.handoffJSON),
			remaining,
		)
		if err != nil {
			return nil, nil, err
		}
		omittedByID[child.delegationID] = omitted
		for _, art := range authored {
			targetLogical := path.Join(backendegress.DelegationReturnDirPrefix, child.delegationID, art.LogicalPath)
			if !returnArtifactFits(parentSessionID, continuationRunID, targetLogical) {
				omittedByID[child.delegationID]++
				continue
			}
			plans = append(plans, plannedReturnArtifact{
				delegationID:       child.delegationID,
				sourceSessionID:    child.childSessionID,
				logicalPath:        art.LogicalPath,
				targetLogicalPath:  targetLogical,
				sourcePhysicalPath: art.PhysicalPath,
				targetPhysicalPath: OwnedSandboxPath(parentSessionID, continuationRunID, targetLogical),
			})
			remaining--
		}
	}
	return plans, omittedByID, nil
}

// joinedTurnReturnArtifactsByDelegation computes the exact promoted return
// artifact paths for every joined root-turn delegation under parentRunID.
func joinedTurnReturnArtifactsByDelegation(
	ctx context.Context,
	q rowsQuerier,
	parentSessionID, parentRunID, continuationRunID string,
) (map[string][]string, error) {
	if parentSessionID == "" || parentRunID == "" || continuationRunID == "" {
		return nil, nil
	}
	rows, err := q.QueryContext(ctx, `
		SELECT d.id, d.child_session_id, d.child_run_id, COALESCE(d.result_run_id, ''), d.handoff_files_json
		FROM delegations d
		JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
		WHERE d.parent_run_id = ?
			AND d.joined = 1
			AND d.asked_by_delegation_id IS NULL
			AND d.depth = 1
			AND eff.status = 'completed'
		ORDER BY d.created_at, d.id`, parentRunID)
	if err != nil {
		return nil, err
	}
	var children []returnArtifactCandidate
	for rows.Next() {
		var c returnArtifactCandidate
		if err := rows.Scan(&c.delegationID, &c.childSessionID, &c.childRunID, &c.resultRunID, &c.handoffJSON); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		children = append(children, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	plans, _, err := planTurnReturnArtifacts(ctx, q, parentSessionID, continuationRunID, children)
	if err != nil {
		return nil, err
	}
	byID := make(map[string][]string, len(children))
	for _, item := range plans {
		byID[item.delegationID] = append(byID[item.delegationID], item.targetLogicalPath)
	}
	return byID, nil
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
		SELECT d.id, d.child_session_id, d.child_run_id, COALESCE(d.result_run_id, ''), d.handoff_files_json
		FROM delegations d
		JOIN agent_runs eff ON eff.id = COALESCE(d.result_run_id, d.child_run_id)
		WHERE d.parent_run_id = ?
			AND d.joined = 1
			AND d.asked_by_delegation_id IS NULL
			AND d.depth = 1
			AND eff.status = 'completed'
		ORDER BY d.created_at, d.id`, continuesRunID)
	if err != nil {
		return nil, 0, err
	}
	var children []returnArtifactCandidate
	for rows.Next() {
		var c returnArtifactCandidate
		if err := rows.Scan(&c.delegationID, &c.childSessionID, &c.childRunID, &c.resultRunID, &c.handoffJSON); err != nil {
			return nil, 0, errors.Join(err, rows.Close())
		}
		children = append(children, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, 0, err
	}

	plans, _, err := planTurnReturnArtifacts(ctx, tx, parentSessionID, continuationRunID, children)
	if err != nil {
		return nil, 0, err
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
	skills                  json.RawMessage
	agentProfile            json.RawMessage
	persona                 PinnedPersonaSnapshot
	profile                 PinnedProfileSnapshot
	memoryPolicy            *EffectiveMemoryPolicy
	frozenCapabilities      *ProviderCapabilityRecord
	fingerprint             string
	requiredContextTokens   int
	requiredMaxOutputTokens int
	requiredModalities      []string
	reasoningEffort         string
	localEngineID           string
}

// continuationInheritanceTx reads the parent's frozen skills, pinned persona
// and profile, optional specialist profile, frozen capabilities, and context/
// capability requirements, and fingerprints the pins against the continuation's own tools.
func continuationInheritanceTx(ctx context.Context, tx *sql.Tx, parentRunID string, tools []string) (continuationInheritance, error) {
	var skills, agentProfile, persona, profile, memoryPolicy, frozenCaps, modalitiesJSON, reasoningEffort, localEngineID sql.NullString
	var inherited continuationInheritance
	if err := tx.QueryRowContext(ctx, `
		SELECT json_extract(payload_json, '$.skills'), json_extract(payload_json, '$.agentProfile'),
			json_extract(payload_json, '$.pinnedPersona'), json_extract(payload_json, '$.pinnedProfile'),
			json_extract(payload_json, '$.memoryPolicy'),
			json_extract(payload_json, '$.frozenCapabilities'),
			COALESCE(json_extract(payload_json, '$.requiredContextTokens'), 0),
			COALESCE(json_extract(payload_json, '$.requiredMaxOutputTokens'), 0),
			json_extract(payload_json, '$.requiredModalities'),
			COALESCE(json_extract(payload_json, '$.reasoningEffort'), ''),
			COALESCE(json_extract(payload_json, '$.localEngineId'), '')
		FROM jobs WHERE run_id = ?`, parentRunID).Scan(
		&skills, &agentProfile, &persona, &profile, &memoryPolicy, &frozenCaps,
		&inherited.requiredContextTokens, &inherited.requiredMaxOutputTokens,
		&modalitiesJSON, &reasoningEffort, &localEngineID,
	); err != nil {
		return continuationInheritance{}, err
	}
	if localEngineID.Valid {
		inherited.localEngineID = strings.TrimSpace(localEngineID.String)
	}
	if frozenCaps.Valid && frozenCaps.String != "" && frozenCaps.String != "null" {
		if parsed := unmarshalProviderCapabilitiesJSON(frozenCaps.String); parsed != nil {
			inherited.frozenCapabilities = parsed
		}
	}
	if modalitiesJSON.Valid && modalitiesJSON.String != "" && modalitiesJSON.String != "null" {
		var mods []string
		if json.Unmarshal([]byte(modalitiesJSON.String), &mods) == nil && len(mods) > 0 {
			inherited.requiredModalities = mods
		}
	}
	if reasoningEffort.Valid {
		inherited.reasoningEffort = strings.TrimSpace(reasoningEffort.String)
	}
	// The parent's skills exactly as frozen; a parent with none carries null,
	// and so does its continuation.
	if skills.Valid {
		inherited.skills = json.RawMessage(skills.String)
	}
	if agentProfile.Valid && agentProfile.String != "" && agentProfile.String != "null" {
		inherited.agentProfile = json.RawMessage(agentProfile.String)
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
