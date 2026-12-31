package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// Revision actions mirror the CHECK constraint on memory_note_revisions.action.
const (
	MemoryRevisionActionPromoted   = "promoted"
	MemoryRevisionActionSuperseded = "superseded"
	MemoryRevisionActionReverted   = "reverted"
	MemoryRevisionActionReconciled = "reconciled"
)

const (
	maxMemoryRevisionReasonBytes = 512
	defaultMemoryRevisionLimit   = 50
	maxMemoryRevisionLimit       = 200
)

// MemoryNoteRevision is one immutable snapshot in a belief's revision history.
type MemoryNoteRevision struct {
	RevisionID       string
	NoteID           string
	RevisionNumber   int
	Action           string
	ActorType        string
	PreimageHash     string
	PostimageHash    string
	Content          string
	ParentRevisionID string
	SupersedesNoteID string
	Reason           string
	Evidence         []MemoryNoteEvidence
	CreatedAt        string
}

// SupersedeMemoryNoteInput carries an explicit belief revision/supersession.
type SupersedeMemoryNoteInput struct {
	NoteID                string
	ExpectedContentHash   string
	NewContent            string
	Reason                string
	CandidateID           string
	ExpectedCandidateHash string
	SupersedesNoteID      string
}

// RevertMemoryNoteRevisionInput restores a belief to an earlier immutable
// revision by appending a new 'reverted' revision.
type RevertMemoryNoteRevisionInput struct {
	NoteID              string
	TargetRevisionID    string
	ExpectedContentHash string
	Reason              string
}

type recordNoteRevisionInput struct {
	NoteID           string
	Action           string
	ActorType        string
	PreimageHash     string
	PostimageHash    string
	Content          string
	ParentRevisionID string
	SupersedesNoteID string
	Reason           string
	EvidenceRefs     []string
	SourceMessageID  string
}

func validateRevisionReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if !utf8.ValidString(trimmed) {
		return "", fmt.Errorf("%w: reason must be valid UTF-8", ErrMemoryRevisionInvalid)
	}
	if len(trimmed) > maxMemoryRevisionReasonBytes {
		return "", fmt.Errorf("%w: reason exceeds %d bytes", ErrMemoryRevisionInvalid, maxMemoryRevisionReasonBytes)
	}
	return trimmed, nil
}

// recordNoteRevisionTx appends a new immutable revision row and advances
// memory_notes.current_revision_id inside the caller's transaction.
func recordNoteRevisionTx(ctx context.Context, tx *sql.Tx, input recordNoteRevisionInput) (MemoryNoteRevision, error) {
	var maxRev int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(revision_number), 0)
		FROM memory_note_revisions
		WHERE note_id = ?
	`, input.NoteID).Scan(&maxRev); err != nil {
		return MemoryNoteRevision{}, err
	}
	parentID := input.ParentRevisionID
	if parentID == "" && maxRev > 0 {
		if err := tx.QueryRowContext(ctx, `
			SELECT id FROM memory_note_revisions WHERE note_id = ? AND revision_number = ?
		`, input.NoteID, maxRev).Scan(&parentID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return MemoryNoteRevision{}, err
		}
	}
	rev := MemoryNoteRevision{
		RevisionID:       ids.New("memrev"),
		NoteID:           input.NoteID,
		RevisionNumber:   maxRev + 1,
		Action:           input.Action,
		ActorType:        input.ActorType,
		PreimageHash:     input.PreimageHash,
		PostimageHash:    input.PostimageHash,
		Content:          input.Content,
		ParentRevisionID: parentID,
		SupersedesNoteID: input.SupersedesNoteID,
		Reason:           input.Reason,
		CreatedAt:        now(),
	}
	var parentNullable, supersedesNullable sql.NullString
	if rev.ParentRevisionID != "" {
		parentNullable = sql.NullString{String: rev.ParentRevisionID, Valid: true}
	}
	if rev.SupersedesNoteID != "" {
		supersedesNullable = sql.NullString{String: rev.SupersedesNoteID, Valid: true}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO memory_note_revisions (
			id, note_id, revision_number, action, actor_type, preimage_hash,
			postimage_hash, content, parent_revision_id, supersedes_note_id,
			reason, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		rev.RevisionID, rev.NoteID, rev.RevisionNumber, rev.Action, rev.ActorType,
		rev.PreimageHash, rev.PostimageHash, rev.Content, parentNullable, supersedesNullable,
		rev.Reason, rev.CreatedAt,
	); err != nil {
		return MemoryNoteRevision{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE memory_notes SET current_revision_id = ? WHERE id = ?
	`, rev.RevisionID, rev.NoteID); err != nil {
		return MemoryNoteRevision{}, err
	}
	if len(input.EvidenceRefs) > 0 {
		if err := linkRevisionEvidenceTx(ctx, tx, rev.RevisionID, rev.PostimageHash, input.EvidenceRefs, input.SourceMessageID); err != nil {
			return MemoryNoteRevision{}, err
		}
	}
	return rev, nil
}

func linkRevisionEvidenceTx(
	ctx context.Context,
	tx *sql.Tx,
	revisionID string,
	excerptHash string,
	liveRefs []string,
	sourceMessageID string,
) error {
	var msgID sql.NullString
	if trimmed := strings.TrimSpace(sourceMessageID); trimmed != "" {
		msgID = sql.NullString{String: trimmed, Valid: true}
	}
	for _, ref := range sortedUniqueStrings(liveRefs) {
		rowMsg := sql.NullString{}
		if msgID.Valid {
			var exists int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE id = ? AND session_id = ?`, msgID.String, ref).Scan(&exists); err != nil {
				return err
			}
			if exists == 1 {
				rowMsg = msgID
			}
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO memory_note_revision_evidence (id, revision_id, session_id, source_message_id, excerpt_hash, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(revision_id, session_id) DO NOTHING
		`, ids.New("memrevev"), revisionID, ref, rowMsg, excerptHash, now()); err != nil {
			return err
		}
	}
	return nil
}

// ensureBaselineRevisionTx guarantees a belief has a reversible preimage
// revision before a supersession or external edit appends revision #2, even
// for notes created before migration 0043 or hand-authored in Obsidian.
func ensureBaselineRevisionTx(ctx context.Context, tx *sql.Tx, existing MemoryNote) (string, error) {
	var existingID string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM memory_note_revisions
		WHERE note_id = ?
		ORDER BY revision_number DESC
		LIMIT 1
	`, existing.NoteID).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	evidenceSessions, err := memoryNoteEvidenceSessions(ctx, tx, existing.NoteID)
	if err != nil {
		return "", err
	}
	baseline, err := recordNoteRevisionTx(ctx, tx, recordNoteRevisionInput{
		NoteID:        existing.NoteID,
		Action:        MemoryRevisionActionReconciled,
		ActorType:     "system",
		PreimageHash:  "",
		PostimageHash: existing.ContentHash,
		Content:       existing.Content,
		Reason:        "initial vault baseline",
		EvidenceRefs:  evidenceSessions,
	})
	if err != nil {
		return "", err
	}
	return baseline.RevisionID, nil
}

// recordReconciledRevisionTx records an external vault edit detected during
// reconcile so hand-edits in Obsidian remain explainable and reversible.
func recordReconciledRevisionTx(ctx context.Context, tx *sql.Tx, existing MemoryNote, desired MemoryNote) error {
	parentID, err := ensureBaselineRevisionTx(ctx, tx, existing)
	if err != nil {
		return err
	}
	_, err = recordNoteRevisionTx(ctx, tx, recordNoteRevisionInput{
		NoteID:           desired.NoteID,
		Action:           MemoryRevisionActionReconciled,
		ActorType:        "system",
		PreimageHash:     existing.ContentHash,
		PostimageHash:    desired.ContentHash,
		Content:          desired.Content,
		ParentRevisionID: parentID,
		Reason:           "reconciled vault file edit",
	})
	return err
}

// MemoryNoteRevisionCounts returns revision counts for a batch of note IDs in
// one query so ListMemoryState avoids N+1 reads.
func (r *Repository) MemoryNoteRevisionCounts(ctx context.Context, noteIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(noteIDs))
	unique := sortedUniqueStrings(noteIDs)
	if len(unique) == 0 {
		return counts, nil
	}
	placeholders, args := sqlInClause(unique)
	rows, err := r.db.QueryContext(ctx, `
		SELECT note_id, COUNT(*)
		FROM memory_note_revisions
		WHERE note_id IN (`+placeholders+`)
		GROUP BY note_id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var noteID string
		var count int
		if err := rows.Scan(&noteID, &count); err != nil {
			return nil, err
		}
		counts[noteID] = count
	}
	return counts, rows.Err()
}

// ListMemoryNoteRevisions returns the immutable revision timeline for noteID,
// newest revision first, together with the note's current_revision_id.
func (r *Repository) ListMemoryNoteRevisions(ctx context.Context, noteID string, limit int) ([]MemoryNoteRevision, string, error) {
	if strings.TrimSpace(noteID) == "" {
		return nil, "", ErrMemoryNoteNotFound
	}
	if limit <= 0 {
		limit = defaultMemoryRevisionLimit
	}
	if limit > maxMemoryRevisionLimit {
		return nil, "", fmt.Errorf("%w: limit exceeds %d", ErrMemoryRevisionInvalid, maxMemoryRevisionLimit)
	}
	note, err := memoryNoteByID(ctx, r.db, noteID)
	if err != nil {
		return nil, "", err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, note_id, revision_number, action, actor_type, preimage_hash,
		       postimage_hash, content, COALESCE(parent_revision_id, ''),
		       COALESCE(supersedes_note_id, ''), reason, created_at
		FROM memory_note_revisions
		WHERE note_id = ?
		ORDER BY revision_number DESC
		LIMIT ?
	`, noteID, limit)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = rows.Close() }()
	revisions := make([]MemoryNoteRevision, 0)
	revIDs := make([]string, 0)
	for rows.Next() {
		var rev MemoryNoteRevision
		if err := rows.Scan(
			&rev.RevisionID, &rev.NoteID, &rev.RevisionNumber, &rev.Action, &rev.ActorType,
			&rev.PreimageHash, &rev.PostimageHash, &rev.Content,
			&rev.ParentRevisionID, &rev.SupersedesNoteID, &rev.Reason, &rev.CreatedAt,
		); err != nil {
			return nil, "", err
		}
		revisions = append(revisions, rev)
		revIDs = append(revIDs, rev.RevisionID)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(revIDs) > 0 {
		evByRev, err := r.revisionEvidenceByIDs(ctx, revIDs)
		if err != nil {
			return nil, "", err
		}
		for i := range revisions {
			revisions[i].Evidence = evByRev[revisions[i].RevisionID]
		}
	}
	return revisions, note.CurrentRevisionID, nil
}

func (r *Repository) revisionEvidenceByIDs(ctx context.Context, revIDs []string) (map[string][]MemoryNoteEvidence, error) {
	placeholders, args := sqlInClause(revIDs)
	rows, err := r.db.QueryContext(ctx, `
		SELECT revision_id, session_id, COUNT(*)
		FROM memory_note_revision_evidence
		WHERE revision_id IN (`+placeholders+`)
		GROUP BY revision_id, session_id
		ORDER BY revision_id, session_id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[string][]MemoryNoteEvidence, len(revIDs))
	for rows.Next() {
		var revID string
		var ev MemoryNoteEvidence
		if err := rows.Scan(&revID, &ev.SessionID, &ev.Count); err != nil {
			return nil, err
		}
		out[revID] = append(out[revID], ev)
	}
	return out, rows.Err()
}

// SupersedeMemoryNote creates a new immutable revision of noteID with updated
// belief prose (optionally consuming a pending belief candidate and/or marking
// another active belief superseded by noteID).
//
// Lock order strictly follows memoryVaultMutex -> memoryCandidateLocks ->
// sessionDecisionLocks -> vault.locks.
func (r *Repository) SupersedeMemoryNote(ctx context.Context, input SupersedeMemoryNoteInput) (MemoryNote, MemoryNoteRevision, error) {
	if strings.TrimSpace(input.NoteID) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, ErrMemoryNoteNotFound
	}
	if strings.TrimSpace(input.ExpectedContentHash) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: expected_content_hash is required", ErrMemoryRevisionInvalid)
	}
	reason, err := validateRevisionReason(input.Reason)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	supersedesNoteID := strings.TrimSpace(input.SupersedesNoteID)
	if supersedesNoteID != "" && supersedesNoteID == input.NoteID {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: a belief cannot supersede itself", ErrMemoryRevisionInvalid)
	}

	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	var (
		hasCandidate     bool
		candidate        MemoryCandidate
		decidedCandidate decidedCandidateFile
		releaseCandidate func()
	)
	if strings.TrimSpace(input.CandidateID) != "" {
		hasCandidate = true
		candidate, releaseCandidate, err = r.beginCandidateDecision(ctx, input.CandidateID, MemoryCandidateStatePromoted)
		if err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		defer releaseCandidate()

		decidedCandidate, err = decideAboutCandidateFile(ctx, vault, candidate, input.ExpectedCandidateHash, MemoryCandidateKindBelief)
		if err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
	}

	newBody := input.NewContent
	if strings.TrimSpace(newBody) == "" {
		if !hasCandidate {
			return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: new_content is required", ErrMemoryRevisionInvalid)
		}
		inboxNote, readErr := vault.ReadInboxNote(ctx, candidate.InboxPath)
		if readErr != nil {
			return MemoryNote{}, MemoryNoteRevision{}, readErr
		}
		newBody = strings.Trim(inboxNote.Body, "\r\n")
	}
	if strings.TrimSpace(newBody) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: replacement content must not be empty", ErrMemoryRevisionInvalid)
	}
	if !utf8.ValidString(newBody) || len(newBody) > memoryfiles.MaxNoteBytes {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: replacement content is invalid or too large", ErrMemoryRevisionInvalid)
	}

	note, err := memoryNoteByID(ctx, r.db, input.NoteID)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if !memoryNoteStatusIsReadable(note.Status) {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: %s", ErrMemoryNoteWithdrawn, note.Status)
	}
	if note.IsSuperseded() {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: revert explicitly to reactivate", ErrMemoryNoteSuperseded)
	}
	if supersedesNoteID != "" {
		other, otherErr := memoryNoteByID(ctx, r.db, supersedesNoteID)
		if otherErr != nil {
			return MemoryNote{}, MemoryNoteRevision{}, otherErr
		}
		if !memoryNoteStatusIsReadable(other.Status) {
			return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: superseded target is withdrawn", ErrMemoryNoteWithdrawn)
		}
	}

	// Read current file bytes so a failed DB commit can roll the file back.
	currentDoc, err := vault.ReadBeliefByID(ctx, note.NoteID, func(requested string) (string, bool) {
		return resolveMemoryBeliefPath(note.NoteID, note.Path, requested)
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if currentDoc.ContentHash != input.ExpectedContentHash {
		return MemoryNote{}, MemoryNoteRevision{}, &memoryfiles.StaleContentError{RelPath: note.Path}
	}

	rewritten, err := vault.RewriteBeliefBody(ctx, memoryfiles.RewriteBeliefBodyRequest{
		RelPath:             note.Path,
		Body:                newBody,
		ExpectedContentHash: input.ExpectedContentHash,
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if !rewritten.Changed && !hasCandidate && supersedesNoteID == "" {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: new content matches the current belief", ErrMemoryRevisionInvalid)
	}

	committed := false
	defer func() {
		if committed || !rewritten.Changed {
			return
		}
		restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, restoreErr := vault.RestoreBeliefContent(restoreCtx, memoryfiles.RestoreBeliefContentRequest{
			RelPath:             note.Path,
			ExpectedNoteID:      note.NoteID,
			Content:             currentDoc.Content,
			ExpectedContentHash: rewritten.ContentHash,
		}); restoreErr != nil {
			log.Printf("restore belief %s after failed supersede commit: %v", note.NoteID, restoreErr)
		}
	}()

	// Commit the database transaction BEFORE removing the inbox candidate file
	// so a failed commit rolls back the belief file while leaving the candidate
	// row and its inbox file completely intact (never losing both).
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Seed baseline revision #1 with the true preimage before recording revision #2.
	baselineNote := note
	baselineNote.Content = currentDoc.Content
	baselineNote.ContentHash = currentDoc.ContentHash
	parentRevID, err := ensureBaselineRevisionTx(ctx, tx, baselineNote)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	var liveRefs []string
	var sourceMessageID string
	if hasCandidate {
		liveRefs, err = liveSessionRefsTx(ctx, tx, candidate.EvidenceRefs)
		if err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		sourceMessageID = candidate.SourceMessageID
		if err := linkMemoryEvidenceWithMessageTx(ctx, tx, note.NoteID, rewritten.ContentHash, liveRefs, sourceMessageID); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
	}

	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE memory_notes
		SET content = ?, content_hash = ?, updated_at = ?
		WHERE id = ?
	`, rewritten.Content, rewritten.ContentHash, updatedAt, note.NoteID); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	rev, err := recordNoteRevisionTx(ctx, tx, recordNoteRevisionInput{
		NoteID:           note.NoteID,
		Action:           MemoryRevisionActionSuperseded,
		ActorType:        "client",
		PreimageHash:     currentDoc.ContentHash,
		PostimageHash:    rewritten.ContentHash,
		Content:          rewritten.Content,
		ParentRevisionID: parentRevID,
		SupersedesNoteID: supersedesNoteID,
		Reason:           reason,
		EvidenceRefs:     liveRefs,
		SourceMessageID:  sourceMessageID,
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	if supersedesNoteID != "" {
		otherNote, otherErr := memoryNoteByID(ctx, tx, supersedesNoteID)
		if otherErr != nil {
			return MemoryNote{}, MemoryNoteRevision{}, otherErr
		}
		if _, err := ensureBaselineRevisionTx(ctx, tx, otherNote); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE memory_notes
			SET superseded_by_note_id = ?, superseded_at = ?, updated_at = ?
			WHERE id = ?
		`, note.NoteID, updatedAt, updatedAt, supersedesNoteID); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM memory_embeddings WHERE note_id = ?`, supersedesNoteID); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		otherPayload, err := json.Marshal(map[string]any{
			"supersededByNoteId": note.NoteID,
			"revisionId":         rev.RevisionID,
		})
		if err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		if err := recordAuditAtTx(ctx, tx, "", "client", "", "memory.note.superseded", supersedesNoteID, string(otherPayload), updatedAt); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
		if otherSessionID, sessErr := latestEvidenceSessionForNoteTx(ctx, tx, supersedesNoteID); sessErr != nil {
			return MemoryNote{}, MemoryNoteRevision{}, sessErr
		} else if otherSessionID != "" {
			if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
				SessionID:   otherSessionID,
				EventKind:   MemoryTraceEventSuperseded,
				SourceKind:  MemoryTraceSourceVault,
				Reason:      MemoryTraceReasonSupersededByNewer,
				NoteID:      supersedesNoteID,
				RevisionID:  rev.RevisionID,
				TargetTier:  MemoryTraceTierBelief,
				Sensitivity: otherNote.Sensitivity,
				CreatedAt:   updatedAt,
			}); err != nil {
				return MemoryNote{}, MemoryNoteRevision{}, err
			}
		}
	}

	if hasCandidate {
		// Delete the candidate row and record its lifecycle audit row now while
		// keeping vault_artifacts intact until post-commit inbox file removal
		// proves the bytes are gone.
		res, delErr := tx.ExecContext(ctx, `
			DELETE FROM memory_candidates
			WHERE id = ? AND state = ?
			  AND EXISTS (SELECT 1 FROM sessions WHERE id = ? AND deletion_state = 'active')
		`, candidate.CandidateID, candidate.State, candidate.SourceSessionID)
		if delErr != nil {
			return MemoryNote{}, MemoryNoteRevision{}, delErr
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return MemoryNote{}, MemoryNoteRevision{}, ErrMemoryCandidateInvalidTransition
		}
		if err := recordMemoryCandidateDecisionTx(ctx, tx, candidate, MemoryCandidateStatePromoted); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
	}

	auditPayloadMap := map[string]any{
		"revisionId":     rev.RevisionID,
		"revisionNumber": rev.RevisionNumber,
		"preimageHash":   rev.PreimageHash,
		"postimageHash":  rev.PostimageHash,
	}
	if supersedesNoteID != "" {
		auditPayloadMap["supersedesNoteId"] = supersedesNoteID
	}
	if hasCandidate {
		auditPayloadMap["candidateId"] = candidate.CandidateID
	}
	auditPayload, err := json.Marshal(auditPayloadMap)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if err := recordAuditAtTx(ctx, tx, "", "client", "", "memory.note.superseded", note.NoteID, string(auditPayload), updatedAt); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	traceSessionID := ""
	if hasCandidate {
		traceSessionID = candidate.SourceSessionID
	} else if evSess, sessErr := latestEvidenceSessionForNoteTx(ctx, tx, note.NoteID); sessErr != nil {
		return MemoryNote{}, MemoryNoteRevision{}, sessErr
	} else {
		traceSessionID = evSess
	}
	if traceSessionID != "" {
		candID := ""
		if hasCandidate {
			candID = candidate.CandidateID
		}
		if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:   traceSessionID,
			EventKind:   MemoryTraceEventSuperseded,
			SourceKind:  MemoryTraceSourceVault,
			Reason:      MemoryTraceReasonUserSuperseded,
			NoteID:      note.NoteID,
			CandidateID: candID,
			RevisionID:  rev.RevisionID,
			MessageID:   sourceMessageID,
			TargetTier:  MemoryTraceTierBelief,
			Sensitivity: note.Sensitivity,
			CreatedAt:   updatedAt,
		}); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
	}

	updatedNote, err := memoryNoteByID(ctx, tx, note.NoteID)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	committed = true
	if r.memoryScanCache != nil {
		r.memoryScanCache.Drop(note.Path)
	}

	if hasCandidate {
		r.finalizeSupersededCandidateFile(ctx, vault, candidate, decidedCandidate.ContentHash)
	}
	return updatedNote, rev, nil
}

// finalizeSupersededCandidateFile removes a consumed candidate's inbox file
// after the supersession transaction has durably committed, releasing its
// vault_artifacts row on success or marking it delete_failed so session
// deletion / cleanup retries it safely.
func (r *Repository) finalizeSupersededCandidateFile(
	ctx context.Context,
	vault *memoryfiles.Vault,
	candidate MemoryCandidate,
	actedHash string,
) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	removed := true
	if err := vault.RemoveInboxNote(cleanupCtx, retiredCandidateRemoval(candidate.InboxPath, actedHash)); err != nil {
		log.Printf("remove superseded memory candidate %s: %v", candidate.CandidateID, err)
		removed = false
	} else if err := sweepDecidedResidue(cleanupCtx, vault, actedHash); err != nil {
		log.Printf("clear reserved copies of superseded memory candidate %s: %v", candidate.CandidateID, err)
		removed = false
	}
	tx, err := r.db.BeginTx(cleanupCtx, nil)
	if err != nil {
		log.Printf("finalize vault artifact for superseded candidate %s: %v", candidate.CandidateID, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	if removed {
		if _, err := tx.ExecContext(cleanupCtx, `
			DELETE FROM vault_artifacts WHERE session_id = ? AND vault_path = ?
		`, candidate.SourceSessionID, candidate.InboxPath); err != nil {
			log.Printf("release vault artifact for superseded candidate %s: %v", candidate.CandidateID, err)
			return
		}
	} else if err := markUnremovedVaultArtifactTx(
		cleanupCtx, tx, candidate.SourceSessionID, candidate.InboxPath, actedHash, vaultArtifactRemoveFailedCode,
	); err != nil {
		log.Printf("mark unremoved vault artifact for superseded candidate %s: %v", candidate.CandidateID, err)
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("commit vault artifact update for superseded candidate %s: %v", candidate.CandidateID, err)
	}
}

// RevertMemoryNoteRevision restores a belief's prose body to target_revision_id
// by splicing only the body into the current file (preserving current
// sensitivity, refs, and withdrawn metadata) under CAS and appending a new
// immutable 'reverted' revision (never mutating history).
func (r *Repository) RevertMemoryNoteRevision(ctx context.Context, input RevertMemoryNoteRevisionInput) (MemoryNote, MemoryNoteRevision, error) {
	if strings.TrimSpace(input.NoteID) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, ErrMemoryNoteNotFound
	}
	if strings.TrimSpace(input.TargetRevisionID) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, ErrMemoryRevisionNotFound
	}
	if strings.TrimSpace(input.ExpectedContentHash) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: expected_content_hash is required", ErrMemoryRevisionInvalid)
	}
	reason, err := validateRevisionReason(input.Reason)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	note, err := memoryNoteByID(ctx, r.db, input.NoteID)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if !memoryNoteStatusIsReadable(note.Status) {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: %s", ErrMemoryNoteWithdrawn, note.Status)
	}

	var targetRev MemoryNoteRevision
	err = r.db.QueryRowContext(ctx, `
		SELECT id, note_id, revision_number, action, actor_type, preimage_hash,
		       postimage_hash, content, COALESCE(parent_revision_id, ''),
		       COALESCE(supersedes_note_id, ''), reason, created_at
		FROM memory_note_revisions
		WHERE id = ? AND note_id = ?
	`, input.TargetRevisionID, note.NoteID).Scan(
		&targetRev.RevisionID, &targetRev.NoteID, &targetRev.RevisionNumber, &targetRev.Action,
		&targetRev.ActorType, &targetRev.PreimageHash, &targetRev.PostimageHash, &targetRev.Content,
		&targetRev.ParentRevisionID, &targetRev.SupersedesNoteID, &targetRev.Reason, &targetRev.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return MemoryNote{}, MemoryNoteRevision{}, ErrMemoryRevisionNotFound
	}
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	currentDoc, err := vault.ReadBeliefByID(ctx, note.NoteID, func(requested string) (string, bool) {
		return resolveMemoryBeliefPath(note.NoteID, note.Path, requested)
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if currentDoc.ContentHash != input.ExpectedContentHash {
		return MemoryNote{}, MemoryNoteRevision{}, &memoryfiles.StaleContentError{RelPath: note.Path}
	}

	// Extract ONLY the body prose from the target revision so reverting text
	// never silently widens sensitivity or resurrects withdrawn session refs.
	targetBody := targetRev.Content
	if parsedTarget, parseErr := memoryfiles.ParseNote(note.Path, targetRev.Content); parseErr == nil {
		targetBody = parsedTarget.Body
	}
	targetBody = strings.Trim(targetBody, "\r\n")
	if strings.TrimSpace(targetBody) == "" {
		return MemoryNote{}, MemoryNoteRevision{}, fmt.Errorf("%w: target revision has no body prose to restore", ErrMemoryRevisionInvalid)
	}

	restored, err := vault.RewriteBeliefBody(ctx, memoryfiles.RewriteBeliefBodyRequest{
		RelPath:             note.Path,
		Body:                targetBody,
		ExpectedContentHash: input.ExpectedContentHash,
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	committed := false
	defer func() {
		if committed || !restored.Changed {
			return
		}
		restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, restoreErr := vault.RestoreBeliefContent(restoreCtx, memoryfiles.RestoreBeliefContentRequest{
			RelPath:             note.Path,
			ExpectedNoteID:      note.NoteID,
			Content:             currentDoc.Content,
			ExpectedContentHash: restored.ContentHash,
		}); restoreErr != nil {
			log.Printf("restore belief %s after failed revert commit: %v", note.NoteID, restoreErr)
		}
	}()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Preserve existing sensitivity untouched while clearing supersession markers.
	if _, err := tx.ExecContext(ctx, `
		UPDATE memory_notes
		SET content = ?, content_hash = ?, superseded_by_note_id = NULL, superseded_at = NULL, updated_at = ?
		WHERE id = ?
	`, restored.Content, restored.ContentHash, now(), note.NoteID); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	revReason := reason
	if revReason == "" {
		revReason = fmt.Sprintf("reverted to revision %d", targetRev.RevisionNumber)
	}
	rev, err := recordNoteRevisionTx(ctx, tx, recordNoteRevisionInput{
		NoteID:           note.NoteID,
		Action:           MemoryRevisionActionReverted,
		ActorType:        "client",
		PreimageHash:     currentDoc.ContentHash,
		PostimageHash:    restored.ContentHash,
		Content:          restored.Content,
		ParentRevisionID: note.CurrentRevisionID,
		Reason:           revReason,
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}

	revertedAt := now()
	auditPayload, err := json.Marshal(map[string]any{
		"revisionId":       rev.RevisionID,
		"revisionNumber":   rev.RevisionNumber,
		"targetRevisionId": targetRev.RevisionID,
		"preimageHash":     rev.PreimageHash,
		"postimageHash":    rev.PostimageHash,
	})
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if err := recordAuditAtTx(ctx, tx, "", "client", "", "memory.note.reverted", note.NoteID, string(auditPayload), revertedAt); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if traceSessionID, sessErr := latestEvidenceSessionForNoteTx(ctx, tx, note.NoteID); sessErr != nil {
		return MemoryNote{}, MemoryNoteRevision{}, sessErr
	} else if traceSessionID != "" {
		if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:   traceSessionID,
			EventKind:   MemoryTraceEventReverted,
			SourceKind:  MemoryTraceSourceVault,
			Reason:      MemoryTraceReasonUserReverted,
			NoteID:      note.NoteID,
			RevisionID:  rev.RevisionID,
			TargetTier:  MemoryTraceTierBelief,
			Sensitivity: note.Sensitivity,
			CreatedAt:   revertedAt,
		}); err != nil {
			return MemoryNote{}, MemoryNoteRevision{}, err
		}
	}

	updatedNote, err := memoryNoteByID(ctx, tx, note.NoteID)
	if err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryNote{}, MemoryNoteRevision{}, err
	}
	committed = true
	if r.memoryScanCache != nil {
		r.memoryScanCache.Drop(note.Path)
	}
	return updatedNote, rev, nil
}

// DeleteMemoryNote performs single-fact forgetting (MEM-011): locates the
// belief file (including resolving an external Obsidian rename under the vault
// lock so a renamed file cannot resurrect on the next reconcile), removes it
// via descriptor-verified CAS, purges its index/FTS5/evidence/revisions/note
// overrides in one transaction, scrubs prior audit rows targeting the note,
// and records a content-free deletion tombstone.
func (r *Repository) DeleteMemoryNote(ctx context.Context, noteID string, expectedContentHash string) (bool, error) {
	if strings.TrimSpace(noteID) == "" {
		return false, ErrMemoryNoteNotFound
	}
	if strings.TrimSpace(expectedContentHash) == "" {
		return false, fmt.Errorf("%w: expected_content_hash is required", ErrMemoryRevisionInvalid)
	}

	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return false, err
	}
	note, err := memoryNoteByID(ctx, r.db, noteID)
	if err != nil {
		return false, err
	}

	targetPath, foundOnDisk, err := r.resolveBeliefPathForDeletion(ctx, vault, note)
	if err != nil {
		return false, err
	}
	if foundOnDisk {
		if err := vault.RemoveBeliefNote(ctx, memoryfiles.RemoveBeliefNoteRequest{
			RelPath:             targetPath,
			ExpectedContentHash: expectedContentHash,
		}); err != nil {
			return false, err
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	traceSessionID, err := latestEvidenceSessionForNoteTx(ctx, tx, noteID)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM memory_sensitivity_overrides WHERE target_kind = ? AND target_id = ?
	`, MemorySensitivityTargetNote, noteID); err != nil {
		return false, err
	}
	// CON-003: Deleting a promoted imported belief retires its import item so
	// no promoted state lingers and the owner can cleanly re-import later.
	if _, err := tx.ExecContext(ctx, `
		UPDATE local_memory_import_items
		SET status = ?, promoted_note_id = NULL, updated_at = ?
		WHERE (promoted_note_id = ? OR note_id = ?) AND status <> ?
	`, LocalImportItemStatusRejected, now(), noteID, noteID, LocalImportItemStatusRolledBack); err != nil {
		return false, err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM memory_notes WHERE id = ?`, noteID)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, ErrMemoryNoteNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE audit_logs SET payload_json = ?
		WHERE target = ? AND action <> 'memory.note.deleted'
	`, scrubbedAuditPayload, noteID); err != nil {
		return false, err
	}
	deletedAt := now()
	payload, err := json.Marshal(map[string]any{"deleted": true})
	if err != nil {
		return false, err
	}
	if err := recordAuditAtTx(ctx, tx, "", "client", "", "memory.note.deleted", noteID, string(payload), deletedAt); err != nil {
		return false, err
	}
	if traceSessionID != "" {
		if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:  traceSessionID,
			EventKind:  MemoryTraceEventDeleted,
			SourceKind: MemoryTraceSourceVault,
			Reason:     MemoryTraceReasonUserDeleted,
			NoteID:     noteID,
			TargetTier: MemoryTraceTierBelief,
			CreatedAt:  deletedAt,
		}); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	if r.memoryScanCache != nil {
		r.memoryScanCache.Drop(note.Path)
		if targetPath != "" && targetPath != note.Path {
			r.memoryScanCache.Drop(targetPath)
		}
	}
	return true, nil
}

// resolveBeliefPathForDeletion checks whether note.Path still exists on disk;
// if absent, it runs a fresh scan under memoryVaultMutex to catch an external
// Obsidian rename before deleting the row (refusing on incomplete scans or
// duplicate IDs so a renamed belief can never silently resurrect).
func (r *Repository) resolveBeliefPathForDeletion(
	ctx context.Context,
	vault *memoryfiles.Vault,
	note MemoryNote,
) (string, bool, error) {
	if _, err := vault.ReadBeliefByID(ctx, note.NoteID, func(requested string) (string, bool) {
		return resolveMemoryBeliefPath(note.NoteID, note.Path, requested)
	}); err == nil {
		return note.Path, true, nil
	}
	scan, err := vault.ScanWithCache(ctx, r.memoryScanCache)
	if err != nil {
		return "", false, err
	}
	if !scan.Completeness.Area(memoryfiles.AreaBeliefs).Complete {
		return "", false, ErrMemoryVaultUnavailable
	}
	var matches []string
	for _, row := range scan.Notes {
		if row.Area == memoryfiles.AreaBeliefs && row.NoteID == note.NoteID {
			matches = append(matches, row.RelPath)
		}
	}
	switch len(matches) {
	case 0:
		return note.Path, false, nil
	case 1:
		return matches[0], true, nil
	default:
		return "", false, fmt.Errorf("%w: multiple vault files claim note id %s", ErrMemoryVaultPathMismatch, note.NoteID)
	}
}

// purgeSupersededRevisionsForSessionTx deletes non-current revisions whose
// recorded evidence came from sessionID so withdrawn conversation text cannot
// remain readable or restorable via revision history (memory-governance §Retention).
func purgeSupersededRevisionsForSessionTx(ctx context.Context, tx *sql.Tx, sessionID string) error {
	_, err := tx.ExecContext(ctx, `
		DELETE FROM memory_note_revisions
		WHERE id IN (
			SELECT rev.id
			FROM memory_note_revisions rev
			JOIN memory_notes note ON note.id = rev.note_id
			JOIN memory_note_revision_evidence ev ON ev.revision_id = rev.id
			WHERE ev.session_id = ?
			  AND (note.current_revision_id IS NULL OR rev.id <> note.current_revision_id)
		)
	`, sessionID)
	return err
}

// purgeSupersededRevisionsForMessagesTx deletes non-current revisions whose
// recorded evidence came from any deleted message in messageIDs.
func purgeSupersededRevisionsForMessagesTx(ctx context.Context, tx *sql.Tx, messageIDs []string) error {
	if len(messageIDs) == 0 {
		return nil
	}
	placeholders, args := sqlInClause(messageIDs)
	_, err := tx.ExecContext(ctx, `
		DELETE FROM memory_note_revisions
		WHERE id IN (
			SELECT rev.id
			FROM memory_note_revisions rev
			JOIN memory_notes note ON note.id = rev.note_id
			JOIN memory_note_revision_evidence ev ON ev.revision_id = rev.id
			WHERE ev.source_message_id IN (`+placeholders+`)
			  AND (note.current_revision_id IS NULL OR rev.id <> note.current_revision_id)
		)
	`, args...)
	return err
}
