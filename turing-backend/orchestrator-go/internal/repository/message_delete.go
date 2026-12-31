package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

var (
	// ErrMessageNotFound reports a message id that does not exist inside the
	// named conversation.
	ErrMessageNotFound = errors.New("message not found")
	// ErrMessageAnchoredToActiveRun refuses single-message deletion while a
	// run referencing the message (or its continuation / child delegation) is
	// still active.
	ErrMessageAnchoredToActiveRun = errors.New("message is anchored to an active run")
	// ErrMessageDelegationPending refuses message deletion until delegated
	// child sessions spawned by the message's run have been withdrawn.
	ErrMessageDelegationPending = errors.New("message run has delegated child sessions pending withdrawal")
	// ErrMessageHasSandboxArtifacts refuses deleting a user turn whose run owns
	// sandbox files so those files cannot be orphaned on disk when the run row
	// is removed (mcp-files cleanup is session-scoped).
	ErrMessageHasSandboxArtifacts = errors.New("message run owns sandbox artifacts; delete the session to clean them up")
	// ErrMessageDerivedVaultFileModified refuses removing an inbox proposal
	// whose bytes on disk no longer match the manifest hash Turing wrote.
	ErrMessageDerivedVaultFileModified = errors.New("a derived inbox proposal file was modified in the vault")
)

// DeleteMessageResult summarizes a single-message forgetting operation.
type DeleteMessageResult struct {
	SessionID             string
	MessageID             string
	DeletedMessageIDs     []string
	DeletedCandidateCount int
	WithdrawnNoteCount    int
	DeletedSummaryCount   int
	TitleChanged          bool
	SessionUpdatedEvent   *Event
}

type messageDeletePlan struct {
	deleteMessageIDs []string
	deleteRunIDs     []string
	detachRunIDs     []string
}

type derivedCandidateForDelete struct {
	candidate    MemoryCandidate
	expectedHash string
}

// MessageDeletionDelegationChildren inspects a candidate message deletion and
// returns any child delegation session IDs spawned by runs anchored on the
// message, refusing early if any direct, continuation, or child run is active.
func (r *Repository) MessageDeletionDelegationChildren(ctx context.Context, sessionID string, messageID string) ([]string, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return nil, err
	}
	plan, err := buildMessageDeletePlanTx(ctx, tx, sessionID, messageID)
	if err != nil {
		return nil, err
	}
	if len(plan.deleteRunIDs) == 0 {
		return nil, tx.Commit()
	}
	hasSandbox, err := runsHaveSandboxArtifactsTx(ctx, tx, plan.deleteRunIDs)
	if err != nil {
		return nil, err
	}
	if hasSandbox {
		return nil, ErrMessageHasSandboxArtifacts
	}
	children, activeChild, err := delegationChildrenForRunsTx(ctx, tx, plan.deleteRunIDs)
	if err != nil {
		return nil, err
	}
	if activeChild {
		return nil, ErrMessageAnchoredToActiveRun
	}
	return children, tx.Commit()
}

// DeleteMessage withdraws one message from an active chat session (MEM-011),
// respecting run-anchor invariants and cascading cleanly through messages_fts,
// run job payloads/events, derived memory candidates (manifest-bound inbox
// removal), message-linked memory evidence & non-current revisions, audit
// payloads, and derived session titles (including scrubbing old session.updated
// events and persisting a canonical replacement event).
//
// Lock order strictly follows sessionDecisionLocks -> vault.locks (never
// acquiring memoryVaultMutex or memoryCandidateLocks while holding
// sessionDecisionLocks).
func (r *Repository) DeleteMessage(ctx context.Context, sessionID string, messageID string) (DeleteMessageResult, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(messageID) == "" {
		return DeleteMessageResult{}, ErrMessageNotFound
	}
	unlockSession, err := lockSessionDecision(ctx, sessionID)
	if err != nil {
		return DeleteMessageResult{}, err
	}
	defer unlockSession()

	cleaned := map[string]derivedCandidateForDelete{}
	cleanedAttachments := map[string]Attachment{}
	const maxCandidateConvergenceAttempts = 3
	for attempt := 0; attempt < maxCandidateConvergenceAttempts; attempt++ {
		// Phase 1: plan inside a short read-only transaction (no filesystem I/O
		// while SQLite is open).
		plan, derivedCandidates, boundAttachments, err := r.planMessageDeletion(ctx, sessionID, messageID)
		if err != nil {
			return DeleteMessageResult{}, err
		}

		// Phase 2a: remove inbox files for newly seen derived candidates BEFORE
		// touching attachment blobs or DB rows. Inbox removal can refuse fail-
		// closed when the user edited a note in their vault, so doing it first
		// guarantees a refused message deletion never destroys attachments.
		if len(derivedCandidates) > 0 && r.memoryVault == nil {
			return DeleteMessageResult{}, ErrMemoryVaultUnavailable
		}
		for _, item := range derivedCandidates {
			if _, done := cleaned[item.candidate.CandidateID]; done {
				continue
			}
			if item.expectedHash == "" {
				return DeleteMessageResult{}, ErrMessageDerivedVaultFileModified
			}
			if err := r.memoryVault.RemoveInboxNote(ctx, retiredCandidateRemoval(item.candidate.InboxPath, item.expectedHash)); err != nil {
				r.recordUnremovedVaultFile(ctx, item.candidate, item.expectedHash, err)
				return DeleteMessageResult{}, ErrMessageDerivedVaultFileModified
			}
			if err := sweepDecidedResidue(ctx, r.memoryVault, item.expectedHash); err != nil {
				log.Printf("clear reserved copies of message-deleted candidate %s: %v", item.candidate.CandidateID, err)
				return DeleteMessageResult{}, err
			}
			cleaned[item.candidate.CandidateID] = item
		}

		// Phase 2b: remove confined attachment blobs BEFORE dropping DB rows,
		// failing closed when the store is unavailable or unlink fails so
		// deleted message media can never survive on disk.
		if len(boundAttachments) > 0 && r.attachmentStore == nil {
			return DeleteMessageResult{}, ErrAttachmentStoreUnavailable
		}
		for _, att := range boundAttachments {
			if _, done := cleanedAttachments[att.AttachmentID]; done {
				continue
			}
			if err := r.attachmentStore.Remove(att.StorageRelPath); err != nil {
				return DeleteMessageResult{}, err
			}
			cleanedAttachments[att.AttachmentID] = att
		}

		// Phase 3: atomic transactional withdrawal. Re-checks derived
		// candidates and bound attachments inside the write tx; if a concurrent
		// writer committed one between Phase 1 and Phase 3, roll back and loop
		// to clean its file before committing.
		result, retry, err := r.commitMessageDeletionTx(ctx, sessionID, messageID, plan, cleaned, cleanedAttachments)
		if err != nil {
			return DeleteMessageResult{}, err
		}
		if retry {
			continue
		}
		return result, nil
	}
	return DeleteMessageResult{}, ErrMessageDerivedVaultFileModified
}

func (r *Repository) commitMessageDeletionTx(
	ctx context.Context,
	sessionID string,
	messageID string,
	_ messageDeletePlan,
	cleaned map[string]derivedCandidateForDelete,
	cleanedAttachments map[string]Attachment,
) (DeleteMessageResult, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return DeleteMessageResult{}, false, err
	}
	plan, err := buildMessageDeletePlanTx(ctx, tx, sessionID, messageID)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	if len(plan.deleteRunIDs) > 0 {
		hasSandbox, err := runsHaveSandboxArtifactsTx(ctx, tx, plan.deleteRunIDs)
		if err != nil {
			return DeleteMessageResult{}, false, err
		}
		if hasSandbox {
			return DeleteMessageResult{}, false, ErrMessageHasSandboxArtifacts
		}
		children, activeChild, err := delegationChildrenForRunsTx(ctx, tx, plan.deleteRunIDs)
		if err != nil {
			return DeleteMessageResult{}, false, err
		}
		if activeChild {
			return DeleteMessageResult{}, false, ErrMessageAnchoredToActiveRun
		}
		if len(children) > 0 {
			return DeleteMessageResult{}, false, ErrMessageDelegationPending
		}
	}

	// Re-query derived candidates and bound attachments inside the write
	// transaction so a concurrent write cannot orphan a file on disk.
	currentAttachments, err := loadMessageAttachmentsTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	for _, att := range currentAttachments {
		if _, ok := cleanedAttachments[att.AttachmentID]; !ok {
			return DeleteMessageResult{}, true, nil
		}
	}
	currentCandidates, err := loadDerivedCandidatesTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	for _, item := range currentCandidates {
		if _, ok := cleaned[item.candidate.CandidateID]; !ok {
			return DeleteMessageResult{}, true, nil
		}
	}

	// Withdraw beliefs whose ONLY surviving evidence came from the deleted
	// message(s), and purge non-current revision snapshots citing those messages.
	withdrawnNotes, err := withdrawMemoryNotesLosingMessageEvidenceTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	if err := purgeSupersededRevisionsForMessagesTx(ctx, tx, plan.deleteMessageIDs); err != nil {
		return DeleteMessageResult{}, false, err
	}

	// Delete derived candidates and their vault_artifacts manifest entries.
	deletedCandidates := 0
	for _, item := range cleaned {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM vault_artifacts WHERE session_id = ? AND vault_path = ?
		`, sessionID, item.candidate.InboxPath); err != nil {
			return DeleteMessageResult{}, false, err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM memory_candidates WHERE id = ?`, item.candidate.CandidateID)
		if err != nil {
			return DeleteMessageResult{}, false, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			deletedCandidates++
		}
	}

	// Scrub audit payloads correlated to deleted runs or targeting deleted messages.
	if err := scrubMessageAuditPayloadsTx(ctx, tx, plan.deleteRunIDs, plan.deleteMessageIDs); err != nil {
		return DeleteMessageResult{}, false, err
	}

	// Detach assistant-only runs (when user deleted only an assistant reply).
	for _, runID := range plan.detachRunIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE agent_runs
			SET assistant_message_id = NULL,
			    assistant_content_sha256 = ?,
			    outcome_reason = CASE WHEN status = 'completed' THEN 'completed_no_content' ELSE outcome_reason END
			WHERE id = ?
		`, emptyAssistantContentSHA256, runID); err != nil {
			return DeleteMessageResult{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM events
			WHERE run_id = ? AND type IN ('message.delta', 'message.completed')
		`, runID); err != nil {
			return DeleteMessageResult{}, false, err
		}
		// Deleting an assistant reply also withdraws any attributed tool
		// evidence captured by its run (triggers tool_evidence_fts_ad).
		if _, err := tx.ExecContext(ctx, `DELETE FROM tool_evidence WHERE run_id = ?`, runID); err != nil {
			return DeleteMessageResult{}, false, err
		}
	}

	// Delete runs anchored on the deleted user message(s). This cascades jobs
	// (removing frozen user_text in payload_json), events, tool_calls,
	// approvals, run_egress_decisions, send_message_idempotency, etc.
	if len(plan.deleteRunIDs) > 0 {
		placeholders, args := sqlInClause(plan.deleteRunIDs)
		if _, err := tx.ExecContext(ctx, `DELETE FROM agent_runs WHERE id IN (`+placeholders+`)`, args...); err != nil {
			return DeleteMessageResult{}, false, err
		}
	}

	// MEM-014: explicitly invalidate and delete every durable session summary
	// citing any message being forgotten before removing message rows.
	deletedSummaries, err := deleteDerivedSessionSummariesTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}

	// Delete the messages themselves (triggers messages_fts_ad transactionally
	// and cascades any remaining source_message_id evidence/candidate rows).
	msgPlaceholders, msgArgs := sqlInClause(plan.deleteMessageIDs)
	if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE id IN (`+msgPlaceholders+`)`, msgArgs...); err != nil {
		return DeleteMessageResult{}, false, err
	}

	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET updated_at = ? WHERE id = ?`, updatedAt, sessionID); err != nil {
		return DeleteMessageResult{}, false, err
	}

	// Re-derive auto-generated session title, scrub prior session.updated
	// events holding the old derived title, and persist one canonical
	// session.updated event (including updatedAt so clients update the sidebar).
	titleChanged, nextTitle, sessStatus, err := refreshDerivedSessionTitleTx(ctx, tx, sessionID)
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	var sessionUpdatedEvent *Event
	if titleChanged {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM events
			WHERE session_id = ? AND type = 'session.updated' AND run_id IS NULL
		`, sessionID); err != nil {
			return DeleteMessageResult{}, false, err
		}
		payload, marshalErr := json.Marshal(map[string]string{
			"title":     nextTitle,
			"status":    sessStatus,
			"updatedAt": updatedAt,
		})
		if marshalErr != nil {
			return DeleteMessageResult{}, false, marshalErr
		}
		ev, evErr := appendSessionEventTx(ctx, tx, sessionID, ids.New("trace"), "session.updated", string(payload), updatedAt)
		if evErr != nil {
			return DeleteMessageResult{}, false, evErr
		}
		sessionUpdatedEvent = &ev
	}

	auditPayload, err := json.Marshal(map[string]any{
		"deletedMessages":   len(plan.deleteMessageIDs),
		"deletedCandidates": deletedCandidates,
		"withdrawnNotes":    len(withdrawnNotes),
		"deletedSummaries":  deletedSummaries,
	})
	if err != nil {
		return DeleteMessageResult{}, false, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "message.deleted", sessionID, string(auditPayload)); err != nil {
		return DeleteMessageResult{}, false, err
	}

	if err := tx.Commit(); err != nil {
		return DeleteMessageResult{}, false, err
	}
	return DeleteMessageResult{
		SessionID:             sessionID,
		MessageID:             messageID,
		DeletedMessageIDs:     plan.deleteMessageIDs,
		DeletedCandidateCount: deletedCandidates,
		WithdrawnNoteCount:    len(withdrawnNotes),
		DeletedSummaryCount:   deletedSummaries,
		TitleChanged:          titleChanged,
		SessionUpdatedEvent:   sessionUpdatedEvent,
	}, false, nil
}

func (r *Repository) planMessageDeletion(ctx context.Context, sessionID string, messageID string) (messageDeletePlan, []derivedCandidateForDelete, []Attachment, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return messageDeletePlan{}, nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return messageDeletePlan{}, nil, nil, err
	}
	plan, err := buildMessageDeletePlanTx(ctx, tx, sessionID, messageID)
	if err != nil {
		return messageDeletePlan{}, nil, nil, err
	}
	if len(plan.deleteRunIDs) > 0 {
		hasSandbox, err := runsHaveSandboxArtifactsTx(ctx, tx, plan.deleteRunIDs)
		if err != nil {
			return messageDeletePlan{}, nil, nil, err
		}
		if hasSandbox {
			return messageDeletePlan{}, nil, nil, ErrMessageHasSandboxArtifacts
		}
		children, activeChild, err := delegationChildrenForRunsTx(ctx, tx, plan.deleteRunIDs)
		if err != nil {
			return messageDeletePlan{}, nil, nil, err
		}
		if activeChild {
			return messageDeletePlan{}, nil, nil, ErrMessageAnchoredToActiveRun
		}
		if len(children) > 0 {
			return messageDeletePlan{}, nil, nil, ErrMessageDelegationPending
		}
	}

	candidates, err := loadDerivedCandidatesTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return messageDeletePlan{}, nil, nil, err
	}
	boundAttachments, err := loadMessageAttachmentsTx(ctx, tx, sessionID, plan.deleteMessageIDs)
	if err != nil {
		return messageDeletePlan{}, nil, nil, err
	}
	return plan, candidates, boundAttachments, tx.Commit()
}

func loadDerivedCandidatesTx(ctx context.Context, q contextQuerier, sessionID string, messageIDs []string) ([]derivedCandidateForDelete, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	placeholders, args := sqlInClause(messageIDs)
	queryArgs := append([]any{sessionID}, args...)
	rows, err := q.QueryContext(ctx, `
		SELECT c.id, c.source_session_id, COALESCE(c.source_message_id, ''), c.origin, c.kind,
		       c.inbox_path, c.content_hash, c.body, c.sensitivity, c.evidence_refs_json,
		       c.state, COALESCE(c.promoted_note_id, ''), COALESCE(c.decided_at, ''),
		       c.created_at, c.updated_at, COALESCE(va.expected_content_hash, '')
		FROM memory_candidates c
		LEFT JOIN vault_artifacts va
		  ON va.session_id = c.source_session_id AND va.vault_path = c.inbox_path
		WHERE c.source_session_id = ? AND c.source_message_id IN (`+placeholders+`)
		ORDER BY c.created_at, c.id
	`, queryArgs...)
	if err != nil {
		return nil, err
	}
	var items []derivedCandidateForDelete
	for rows.Next() {
		var item derivedCandidateForDelete
		var refsJSON string
		if scanErr := rows.Scan(
			&item.candidate.CandidateID,
			&item.candidate.SourceSessionID,
			&item.candidate.SourceMessageID,
			&item.candidate.Origin,
			&item.candidate.Kind,
			&item.candidate.InboxPath,
			&item.candidate.ContentHash,
			&item.candidate.Body,
			&item.candidate.Sensitivity,
			&refsJSON,
			&item.candidate.State,
			&item.candidate.PromotedNoteID,
			&item.candidate.DecidedAt,
			&item.candidate.CreatedAt,
			&item.candidate.UpdatedAt,
			&item.expectedHash,
		); scanErr != nil {
			return nil, closeRowsWith(rows, scanErr)
		}
		refs, decodeErr := decodeMemoryEvidenceRefs(refsJSON)
		if decodeErr != nil {
			return nil, closeRowsWith(rows, decodeErr)
		}
		item.candidate.EvidenceRefs = refs
		items = append(items, item)
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}
	return items, nil
}

func runsHaveSandboxArtifactsTx(ctx context.Context, q rowQuerier, runIDs []string) (bool, error) {
	if len(runIDs) == 0 {
		return false, nil
	}
	placeholders, args := sqlInClause(runIDs)
	var count int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sandbox_artifacts WHERE run_id IN (`+placeholders+`)
	`, args...).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func buildMessageDeletePlanTx(ctx context.Context, tx *sql.Tx, sessionID string, messageID string) (messageDeletePlan, error) {
	var msgRunID sql.NullString
	var role string
	err := tx.QueryRowContext(ctx, `
		SELECT run_id, role FROM messages WHERE id = ? AND session_id = ?
	`, messageID, sessionID).Scan(&msgRunID, &role)
	if errors.Is(err, sql.ErrNoRows) {
		return messageDeletePlan{}, ErrMessageNotFound
	}
	if err != nil {
		return messageDeletePlan{}, err
	}

	deleteMessages := map[string]struct{}{messageID: {}}
	deleteRuns := map[string]struct{}{}
	detachRuns := map[string]struct{}{}

	// Find every run whose user_message_id OR assistant_message_id is messageID.
	rows, err := tx.QueryContext(ctx, `
		SELECT id, user_message_id, COALESCE(assistant_message_id, ''), status, execution_active
		FROM agent_runs
		WHERE session_id = ? AND (user_message_id = ? OR assistant_message_id = ? OR id = ?)
	`, sessionID, messageID, messageID, msgRunID.String)
	if err != nil {
		return messageDeletePlan{}, err
	}
	type linkedRun struct {
		id, userMsgID, assistantMsgID, status string
		execActive                            bool
	}
	var linked []linkedRun
	for rows.Next() {
		var r linkedRun
		if err := rows.Scan(&r.id, &r.userMsgID, &r.assistantMsgID, &r.status, &r.execActive); err != nil {
			return messageDeletePlan{}, closeRowsWith(rows, err)
		}
		linked = append(linked, r)
	}
	if err := closeRows(rows); err != nil {
		return messageDeletePlan{}, err
	}

	queue := make([]string, 0)
	for _, r := range linked {
		if !isTerminalRunStatus(r.status) || r.execActive {
			return messageDeletePlan{}, ErrMessageAnchoredToActiveRun
		}
		if r.userMsgID == messageID {
			deleteRuns[r.id] = struct{}{}
			if r.assistantMsgID != "" {
				deleteMessages[r.assistantMsgID] = struct{}{}
			}
			queue = append(queue, r.id)
		} else if r.assistantMsgID == messageID {
			detachRuns[r.id] = struct{}{}
		}
	}

	// Follow continues_run_id links (e.g. a delegation continuation run anchored
	// after the deleted turn) so no dangling continuation survives.
	for len(queue) > 0 {
		parentID := queue[0]
		queue = queue[1:]
		contRows, err := tx.QueryContext(ctx, `
			SELECT id, user_message_id, COALESCE(assistant_message_id, ''), status, execution_active
			FROM agent_runs
			WHERE continues_run_id = ?
		`, parentID)
		if err != nil {
			return messageDeletePlan{}, err
		}
		var conts []linkedRun
		for contRows.Next() {
			var r linkedRun
			if err := contRows.Scan(&r.id, &r.userMsgID, &r.assistantMsgID, &r.status, &r.execActive); err != nil {
				return messageDeletePlan{}, closeRowsWith(contRows, err)
			}
			conts = append(conts, r)
		}
		if err := closeRows(contRows); err != nil {
			return messageDeletePlan{}, err
		}
		for _, r := range conts {
			if !isTerminalRunStatus(r.status) || r.execActive {
				return messageDeletePlan{}, ErrMessageAnchoredToActiveRun
			}
			if _, seen := deleteRuns[r.id]; seen {
				continue
			}
			deleteRuns[r.id] = struct{}{}
			delete(detachRuns, r.id)
			if r.userMsgID != "" {
				deleteMessages[r.userMsgID] = struct{}{}
			}
			if r.assistantMsgID != "" {
				deleteMessages[r.assistantMsgID] = struct{}{}
			}
			queue = append(queue, r.id)
		}
	}

	return messageDeletePlan{
		deleteMessageIDs: mapKeysSorted(deleteMessages),
		deleteRunIDs:     mapKeysSorted(deleteRuns),
		detachRunIDs:     mapKeysSorted(detachRuns),
	}, nil
}

func delegationChildrenForRunsTx(ctx context.Context, tx *sql.Tx, runIDs []string) ([]string, bool, error) {
	if len(runIDs) == 0 {
		return nil, false, nil
	}
	placeholders, args := sqlInClause(runIDs)
	rows, err := tx.QueryContext(ctx, `
		SELECT d.child_session_id, r.status, r.execution_active
		FROM delegations d
		JOIN agent_runs r ON r.id = d.child_run_id
		WHERE d.parent_run_id IN (`+placeholders+`)
		ORDER BY d.child_session_id
	`, args...)
	if err != nil {
		return nil, false, err
	}
	var children []string
	activeChild := false
	for rows.Next() {
		var childSessionID, status string
		var execActive bool
		if err := rows.Scan(&childSessionID, &status, &execActive); err != nil {
			return nil, false, closeRowsWith(rows, err)
		}
		if !isTerminalRunStatus(status) || execActive {
			activeChild = true
		}
		children = append(children, childSessionID)
	}
	if err := closeRows(rows); err != nil {
		return nil, false, err
	}
	return sortedUniqueStrings(children), activeChild, nil
}

func withdrawMemoryNotesLosingMessageEvidenceTx(ctx context.Context, tx *sql.Tx, sessionID string, messageIDs []string) ([]string, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	placeholders, msgArgs := sqlInClause(messageIDs)
	queryArgs := make([]any, 0, len(msgArgs)*2+1)
	queryArgs = append(queryArgs, msgArgs...)
	queryArgs = append(queryArgs, MemoryNoteStatusWithdrawn)
	queryArgs = append(queryArgs, msgArgs...)
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT ev.note_id
		FROM memory_evidence ev
		JOIN memory_notes note ON note.id = ev.note_id
		WHERE ev.source_message_id IN (`+placeholders+`)
		  AND note.status <> ?
		  AND NOT EXISTS (
			SELECT 1 FROM memory_evidence surviving
			WHERE surviving.note_id = ev.note_id
			  AND (surviving.source_message_id IS NULL OR surviving.source_message_id NOT IN (`+placeholders+`))
		  )
		ORDER BY ev.note_id
	`, queryArgs...)
	if err != nil {
		return nil, err
	}
	var noteIDs []string
	for rows.Next() {
		var noteID string
		if err := rows.Scan(&noteID); err != nil {
			return nil, closeRowsWith(rows, err)
		}
		noteIDs = append(noteIDs, noteID)
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}
	for _, noteID := range noteIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE memory_notes SET status = ?, updated_at = ? WHERE id = ?
		`, MemoryNoteStatusWithdrawn, now(), noteID); err != nil {
			return nil, err
		}
		if err := recordMemoryReconcileTx(ctx, tx, memoryNoteWithdrawnAction, noteID, "evidence_gone"); err != nil {
			return nil, err
		}
		if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:  sessionID,
			EventKind:  MemoryTraceEventSuppressed,
			SourceKind: MemoryTraceSourceVault,
			Reason:     MemoryTraceReasonWithdrawn,
			NoteID:     noteID,
			TargetTier: MemoryTraceTierBelief,
		}); err != nil {
			return nil, err
		}
	}
	return noteIDs, nil
}

func scrubMessageAuditPayloadsTx(ctx context.Context, tx *sql.Tx, runIDs []string, messageIDs []string) error {
	if len(runIDs) > 0 {
		placeholders, runArgs := sqlInClause(runIDs)
		args := append([]any{scrubbedAuditPayload}, runArgs...)
		if _, err := tx.ExecContext(ctx, `
			UPDATE audit_logs SET payload_json = ?
			WHERE action <> 'message.deleted' AND correlation_id IN (`+placeholders+`)
		`, args...); err != nil {
			return err
		}
	}
	if len(messageIDs) > 0 {
		placeholders, msgArgs := sqlInClause(messageIDs)
		args := append([]any{scrubbedAuditPayload}, msgArgs...)
		if _, err := tx.ExecContext(ctx, `
			UPDATE audit_logs SET payload_json = ?
			WHERE action <> 'message.deleted'
			  AND target IN (`+placeholders+`)
			  AND (correlation_id IS NULL OR correlation_id = '')
		`, args...); err != nil {
			return err
		}
	}
	return nil
}

func refreshDerivedSessionTitleTx(ctx context.Context, tx *sql.Tx, sessionID string) (bool, string, string, error) {
	var titleOrigin, status string
	var currentTitle sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT title_origin, title, status FROM sessions WHERE id = ?`, sessionID).Scan(&titleOrigin, &currentTitle, &status); err != nil {
		return false, "", "", err
	}
	if titleOrigin != "derived" {
		return false, currentTitle.String, status, nil
	}
	var firstContent string
	err := tx.QueryRowContext(ctx, `
		SELECT content
		FROM messages
		WHERE session_id = ? AND role = 'user' AND content_type = 'text'
		ORDER BY sequence ASC, id ASC
		LIMIT 1
	`, sessionID).Scan(&firstContent)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sessions SET title = NULL, title_origin = 'unset' WHERE id = ?
		`, sessionID); err != nil {
			return false, "", "", err
		}
		return currentTitle.Valid, "", status, nil
	}
	if err != nil {
		return false, "", "", err
	}
	nextTitle := DeriveSessionTitle(firstContent)
	if nextTitle == "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sessions SET title = NULL, title_origin = 'unset' WHERE id = ?
		`, sessionID); err != nil {
			return false, "", "", err
		}
		return currentTitle.Valid, "", status, nil
	}
	if currentTitle.Valid && currentTitle.String == nextTitle {
		return false, nextTitle, status, nil
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE sessions SET title = ?, title_origin = 'derived' WHERE id = ?
	`, nextTitle, sessionID); err != nil {
		return false, "", "", err
	}
	return true, nextTitle, status, nil
}

func sqlInClause(values []string) (string, []any) {
	placeholders := make([]string, len(values))
	args := make([]any, len(values))
	for i, value := range values {
		placeholders[i] = "?"
		args[i] = value
	}
	return strings.Join(placeholders, ","), args
}

func mapKeysSorted(items map[string]struct{}) []string {
	out := make([]string, 0, len(items))
	for key := range items {
		out = append(out, key)
	}
	return sortedUniqueStrings(out)
}
