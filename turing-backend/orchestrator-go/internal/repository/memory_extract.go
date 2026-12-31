package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// AutoExtractCandidateTTL is the documented retention bound for unreviewed
// locally auto-extracted inbox proposals (memory-governance.md §Retention).
// Expired auto-extracted candidates are pruned by the maintenance loop using
// manifest-bound removal so user-edited files are never deleted.
const AutoExtractCandidateTTL = 30 * 24 * time.Hour

const maxExpiredAutoExtractPurgeBatch = 50

// UserExtractionEvidence is the strictly user-authored evidence eligible for
// local post-run memory candidate extraction (MEM-009). It never carries
// assistant replies, tool outputs, delegation results, channel-gateway turns,
// external MCP/A2A prompts, or recalled excerpts.
type UserExtractionEvidence struct {
	RunID           string
	SessionID       string
	UserMessageID   string
	UserContent     string
	MemoryPolicy    EffectiveMemoryPolicy
	HasMemoryPolicy bool
}

type extractionJobPayload struct {
	MemoryPolicy      *EffectiveMemoryPolicy `json:"memoryPolicy,omitempty"`
	MemoryDestination *RunMemoryDestination  `json:"memoryDestination,omitempty"`
	TriggerOrigin     string                 `json:"triggerOrigin,omitempty"`
}

func isNonExtractableMemoryDestination(dest *RunMemoryDestination) bool {
	if dest == nil {
		return false
	}
	switch strings.TrimSpace(dest.DestinationKind) {
	case backendegress.DestinationChannel, backendegress.DestinationMCPExport, backendegress.DestinationA2A:
		return true
	default:
		return false
	}
}

// LoadUserExtractionEvidence returns the user-authored trigger message for one
// completed attended interactive chat run, or (zero, false, nil) for every
// non-eligible run: non-completed runs, deleting sessions, delegation child
// sessions, continuation runs, unattended/automation runs, channel-gateway
// turns, external inbound MCP/A2A runs, or non-user / non-text rows.
func (r *Repository) LoadUserExtractionEvidence(ctx context.Context, runID string) (UserExtractionEvidence, bool, error) {
	if strings.TrimSpace(runID) == "" {
		return UserExtractionEvidence{}, false, nil
	}
	var (
		evidence    UserExtractionEvidence
		payloadJSON string
	)
	err := r.db.QueryRowContext(ctx, `
		SELECT run.id, run.session_id, run.user_message_id, msg.content, j.payload_json
		FROM agent_runs run
		JOIN sessions s ON s.id = run.session_id
		JOIN messages msg ON msg.id = run.user_message_id
		JOIN jobs j ON j.run_id = run.id
		WHERE run.id = ?
		  AND run.status = 'completed'
		  AND run.trigger_origin = 'chat'
		  AND s.kind = 'chat'
		  AND s.deletion_state = 'active'
		  AND run.continues_run_id IS NULL
		  AND j.unattended = 0
		  AND NOT EXISTS (SELECT 1 FROM automation_runs ar WHERE ar.run_id = run.id)
		  AND NOT EXISTS (SELECT 1 FROM channel_inbound_events cie WHERE cie.run_id = run.id)
		  AND COALESCE(json_extract(j.payload_json, '$.memoryDestination.destinationKind'), '') <> 'channel'
		  AND msg.session_id = run.session_id
		  AND msg.role = 'user'
		  AND msg.content_type = 'text'
	`, runID).Scan(
		&evidence.RunID,
		&evidence.SessionID,
		&evidence.UserMessageID,
		&evidence.UserContent,
		&payloadJSON,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return UserExtractionEvidence{}, false, nil
	}
	if err != nil {
		return UserExtractionEvidence{}, false, err
	}
	var parsed extractionJobPayload
	if err := json.Unmarshal([]byte(payloadJSON), &parsed); err != nil {
		// Fail closed if the persisted job payload cannot be inspected.
		return UserExtractionEvidence{}, false, nil
	}
	if parsed.TriggerOrigin != "" && parsed.TriggerOrigin != RunTriggerOriginChat {
		return UserExtractionEvidence{}, false, nil
	}
	if isNonExtractableMemoryDestination(parsed.MemoryDestination) {
		return UserExtractionEvidence{}, false, nil
	}
	if parsed.MemoryPolicy != nil {
		evidence.MemoryPolicy = *parsed.MemoryPolicy
		evidence.HasMemoryPolicy = true
	}
	return evidence, true, nil
}

// CountPendingAutoExtractedCandidates counts pending auto-extracted candidates
// already queued for sessionID so extraction obeys a bounded inbox budget.
func (r *Repository) CountPendingAutoExtractedCandidates(ctx context.Context, sessionID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM memory_candidates
		WHERE source_session_id = ?
		  AND state = ?
		  AND origin = ?
	`, sessionID, MemoryCandidateStatePending, MemoryCandidateOriginAutoExtract).Scan(&count)
	return count, err
}

// MemoryClaimSet is a preloaded normalized-claim set for one extraction run so
// deduplication reads SQLite once without holding the connection open across
// YAML note parsing.
type MemoryClaimSet struct {
	claims map[string]struct{}
}

func (s *MemoryClaimSet) Contains(body string) bool {
	key := normalizeClaimForDedup(body)
	if key == "" {
		return true
	}
	_, ok := s.claims[key]
	return ok
}

func (s *MemoryClaimSet) Add(body string) {
	if key := normalizeClaimForDedup(body); key != "" {
		s.claims[key] = struct{}{}
	}
}

// LoadSessionMemoryClaimSet loads all pending candidates for sessionID and all
// active current beliefs once, closing SQLite cursors before parsing YAML.
func (r *Repository) LoadSessionMemoryClaimSet(ctx context.Context, sessionID string) (*MemoryClaimSet, error) {
	type rawNote struct{ path, content string }
	var (
		candidateBodies []string
		rawNotes        []rawNote
	)
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	candRows, err := tx.QueryContext(ctx, `
		SELECT body FROM memory_candidates
		WHERE source_session_id = ? AND state = ?
	`, sessionID, MemoryCandidateStatePending)
	if err != nil {
		return nil, err
	}
	for candRows.Next() {
		var body string
		if err := candRows.Scan(&body); err != nil {
			return nil, closeRowsWith(candRows, err)
		}
		candidateBodies = append(candidateBodies, body)
	}
	if err := closeRows(candRows); err != nil {
		return nil, err
	}

	noteRows, err := tx.QueryContext(ctx, `
		SELECT path, content FROM memory_notes
		WHERE status IN (?, ?)
		  AND superseded_at IS NULL
		  AND superseded_by_note_id IS NULL
	`, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged)
	if err != nil {
		return nil, err
	}
	for noteRows.Next() {
		var n rawNote
		if err := noteRows.Scan(&n.path, &n.content); err != nil {
			return nil, closeRowsWith(noteRows, err)
		}
		rawNotes = append(rawNotes, n)
	}
	if err := closeRows(noteRows); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	set := &MemoryClaimSet{claims: make(map[string]struct{}, len(candidateBodies)+len(rawNotes))}
	for _, body := range candidateBodies {
		set.Add(body)
	}
	for _, n := range rawNotes {
		bodyText := n.content
		if parsed, parseErr := memoryfiles.ParseNote(n.path, n.content); parseErr == nil {
			bodyText = parsed.Body
		}
		set.Add(bodyText)
	}
	return set, nil
}

// PurgeExpiredAutoExtractedCandidates retires pending auto-extracted inbox
// proposals older than cutoff (bounded batch per maintenance tick). Each file
// removal is bound strictly to vault_artifacts.expected_content_hash so a
// proposal the user edited in Obsidian is never deleted automatically.
func (r *Repository) PurgeExpiredAutoExtractedCandidates(ctx context.Context, cutoff time.Time) (int, error) {
	if r.memoryVault == nil {
		return 0, nil
	}
	cutoffStr := FormatTimestamp(cutoff.UTC())
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.source_session_id, c.kind, c.inbox_path,
		       COALESCE(va.expected_content_hash, '')
		FROM memory_candidates c
		LEFT JOIN vault_artifacts va
		  ON va.session_id = c.source_session_id AND va.vault_path = c.inbox_path
		WHERE c.state = ?
		  AND c.origin = ?
		  AND c.created_at < ?
		ORDER BY c.created_at, c.id
		LIMIT ?
	`, MemoryCandidateStatePending, MemoryCandidateOriginAutoExtract, cutoffStr, maxExpiredAutoExtractPurgeBatch)
	if err != nil {
		return 0, err
	}
	type expiredItem struct {
		candidateID, sessionID, kind, inboxPath, expectedHash string
	}
	var items []expiredItem
	for rows.Next() {
		var item expiredItem
		if err := rows.Scan(&item.candidateID, &item.sessionID, &item.kind, &item.inboxPath, &item.expectedHash); err != nil {
			return 0, closeRowsWith(rows, err)
		}
		items = append(items, item)
	}
	if err := closeRows(rows); err != nil {
		return 0, err
	}

	purged := 0
	for _, item := range items {
		if ctx.Err() != nil {
			return purged, ctx.Err()
		}
		if item.expectedHash == "" {
			continue
		}
		unlockCand, lockErr := r.lockMemoryCandidateDecision(ctx, item.candidateID)
		if lockErr != nil {
			return purged, lockErr
		}
		unlockSess, sessLockErr := lockSessionDecision(ctx, item.sessionID)
		if sessLockErr != nil {
			unlockCand()
			return purged, sessLockErr
		}
		func() {
			defer unlockCand()
			defer unlockSess()
			// Manifest-bound removal: skips any file the user edited or replaced.
			if err := r.memoryVault.RemoveInboxNote(ctx, retiredCandidateRemoval(item.inboxPath, item.expectedHash)); err != nil {
				if !errors.Is(err, memoryfiles.ErrStaleContent) {
					log.Printf("purge expired auto-extracted candidate %s: %v", item.candidateID, err)
				}
				return
			}
			_ = sweepDecidedResidue(ctx, r.memoryVault, item.expectedHash)
			tx, txErr := r.db.BeginTx(ctx, nil)
			if txErr != nil {
				return
			}
			defer func() { _ = tx.Rollback() }()
			res, delErr := tx.ExecContext(ctx, `
				DELETE FROM memory_candidates WHERE id = ? AND state = ? AND origin = ?
			`, item.candidateID, MemoryCandidateStatePending, MemoryCandidateOriginAutoExtract)
			if delErr != nil {
				return
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return
			}
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM vault_artifacts WHERE session_id = ? AND vault_path = ?
			`, item.sessionID, item.inboxPath); err != nil {
				return
			}
			payload, _ := json.Marshal(map[string]string{"kind": item.kind, "origin": MemoryCandidateOriginAutoExtract})
			if err := recordAuditTx(ctx, tx, "", "system", "", "memory.candidate.expired", item.candidateID, string(payload)); err != nil {
				return
			}
			if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
				SessionID:   item.sessionID,
				EventKind:   MemoryTraceEventDeleted,
				SourceKind:  MemoryTraceSourceVault,
				Reason:      MemoryTraceReasonExpiredAutoExtract,
				CandidateID: item.candidateID,
				TargetTier:  candidateTargetTier(item.kind),
			}); err != nil {
				return
			}
			if tx.Commit() == nil {
				purged++
			}
		}()
	}
	return purged, nil
}

func normalizeClaimForDedup(text string) string {
	collapsed := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(text))), " ")
	return strings.TrimRight(collapsed, ".!;:")
}
