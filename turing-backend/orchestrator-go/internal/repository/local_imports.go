package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

const (
	LocalImportFormatMarkdown = "markdown"
	LocalImportFormatJSON     = "json"

	LocalImportStatusCommitted  = "committed"
	LocalImportStatusRolledBack = "rolled_back"

	LocalImportItemStatusPending    = "pending"
	LocalImportItemStatusPromoted   = "promoted"
	LocalImportItemStatusRejected   = "rejected"
	LocalImportItemStatusRolledBack = "rolled_back"
)

var (
	ErrLocalImportNotFound       = errors.New("local memory import not found")
	ErrLocalImportItemNotFound   = errors.New("local memory import item not found")
	ErrLocalImportAlreadyRolled  = errors.New("local memory import is already rolled back")
	ErrLocalImportInvalid        = errors.New("local memory import is invalid")
	ErrLocalImportItemNotPending = errors.New("local memory import item is no longer pending")
)

type LocalMemoryImport struct {
	ImportID         string
	SourceIdentity   string
	Format           string
	PayloadSHA256    string
	Status           string
	IdempotentReplay bool
	CreatedAt        string
	UpdatedAt        string
	RolledBackAt     string
	Items            []LocalMemoryImportItem
}

type LocalMemoryImportItem struct {
	ItemID         string
	ImportID       string
	SourceIdentity string
	ItemKey        string
	Title          string
	ContentHash    string
	InboxPath      string
	InboxFileHash  string
	NoteID         string
	PromotedNoteID string
	Status         string
	CreatedAt      string
	UpdatedAt      string
}

type CommitLocalImportItemInput struct {
	ItemKey     string
	Title       string
	Body        string
	ContentHash string
}

type CommitLocalImportInput struct {
	SourceIdentity string
	Format         string
	PayloadSHA256  string
	Items          []CommitLocalImportItemInput
}

type RollbackLocalImportResult struct {
	Record            LocalMemoryImport
	InboxFilesRemoved int
	BeliefsRemoved    int
}

// FindActiveLocalImportByHash returns the committed import matching
// (sourceIdentity, payloadSHA256) when it still has at least one live
// (pending or promoted) item. If every item was later forgotten/deleted, the
// user is allowed to re-import the same document cleanly.
func (r *Repository) FindActiveLocalImportByHash(ctx context.Context, sourceIdentity, payloadSHA256 string) (LocalMemoryImport, bool, error) {
	var importID string
	err := r.db.QueryRowContext(ctx, `
		SELECT i.id FROM local_memory_imports i
		WHERE i.source_identity = ? AND i.payload_sha256 = ? AND i.status = ?
		  AND EXISTS (
		    SELECT 1 FROM local_memory_import_items it
		    WHERE it.import_id = i.id AND it.status IN (?, ?)
		  )
	`, sourceIdentity, payloadSHA256, LocalImportStatusCommitted, LocalImportItemStatusPending, LocalImportItemStatusPromoted).Scan(&importID)
	if errors.Is(err, sql.ErrNoRows) {
		return LocalMemoryImport{}, false, nil
	}
	if err != nil {
		return LocalMemoryImport{}, false, err
	}
	rec, err := r.GetLocalImport(ctx, importID)
	if err != nil {
		return LocalMemoryImport{}, false, err
	}
	return rec, true, nil
}

// ActiveLocalImportContentHashes returns the set of content_hash values
// currently active (pending or promoted) for sourceIdentity so preview and
// commit deduplicate idempotently.
func (r *Repository) ActiveLocalImportContentHashes(ctx context.Context, sourceIdentity string) (map[string]struct{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT content_hash
		FROM local_memory_import_items
		WHERE source_identity = ? AND status IN (?, ?)
	`, sourceIdentity, LocalImportItemStatusPending, LocalImportItemStatusPromoted)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]struct{}{}
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		out[h] = struct{}{}
	}
	return out, rows.Err()
}

// CommitLocalImport writes every new parsed item as an inert local_only
// candidate strictly under memory/inbox/ (never directly into beliefs/,
// profile.md, persona.md, or policy) and records the batch atomically.
// Re-importing the exact same (source_identity, payload_sha256) returns the
// existing committed batch with IdempotentReplay=true and writes zero files.
func (r *Repository) CommitLocalImport(ctx context.Context, input CommitLocalImportInput) (LocalMemoryImport, error) {
	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return LocalMemoryImport{}, err
	}
	existing, found, err := r.FindActiveLocalImportByHash(ctx, input.SourceIdentity, input.PayloadSHA256)
	if err != nil {
		return LocalMemoryImport{}, err
	}
	if found {
		existing.IdempotentReplay = true
		return existing, nil
	}

	activeHashes, err := r.ActiveLocalImportContentHashes(ctx, input.SourceIdentity)
	if err != nil {
		return LocalMemoryImport{}, err
	}

	importID := ids.New("imp")
	ts := now()
	var staged []LocalMemoryImportItem
	seenInBatch := map[string]struct{}{}

	cleanupStaged := func() {
		// Detached timeout so client context cancellation cannot strand newly
		// written inbox files without database records.
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		for _, item := range staged {
			if rmErr := vault.RemoveInboxNote(cleanCtx, memoryfiles.RemoveInboxNoteRequest{
				RelPath:             item.InboxPath,
				ExpectedContentHash: item.InboxFileHash,
			}); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				log.Printf("cleanup failed local import candidate %s: %v", item.InboxPath, rmErr)
			}
		}
	}

	for _, raw := range input.Items {
		if _, exists := activeHashes[raw.ContentHash]; exists {
			continue
		}
		if _, dup := seenInBatch[raw.ContentHash]; dup {
			continue
		}
		seenInBatch[raw.ContentHash] = struct{}{}

		noteID, err := memoryfiles.NewNoteID()
		if err != nil {
			cleanupStaged()
			return LocalMemoryImport{}, err
		}
		inboxNote, err := vault.CreateImportInboxNote(ctx, memoryfiles.CreateImportInboxNoteRequest{
			NoteID:         noteID,
			Source:         "local_import",
			SourceID:       importID,
			SourceIdentity: input.SourceIdentity,
			Title:          raw.Title,
			Body:           raw.Body,
		})
		if err != nil {
			cleanupStaged()
			return LocalMemoryImport{}, err
		}
		staged = append(staged, LocalMemoryImportItem{
			ItemID:         ids.New("impitem"),
			ImportID:       importID,
			SourceIdentity: input.SourceIdentity,
			ItemKey:        raw.ItemKey,
			Title:          inboxNote.Title,
			ContentHash:    raw.ContentHash,
			InboxPath:      inboxNote.RelPath,
			InboxFileHash:  inboxNote.ContentHash,
			NoteID:         inboxNote.NoteID,
			Status:         LocalImportItemStatusPending,
			CreatedAt:      ts,
			UpdatedAt:      ts,
		})
	}

	// If every item in this payload is already covered by an active earlier
	// import under the same source_identity, do not create an empty batch row
	// that would block re-import if the earlier batch is rolled back.
	if len(staged) == 0 {
		return LocalMemoryImport{
			SourceIdentity:   input.SourceIdentity,
			Format:           input.Format,
			PayloadSHA256:    input.PayloadSHA256,
			Status:           LocalImportStatusCommitted,
			IdempotentReplay: true,
			CreatedAt:        ts,
			UpdatedAt:        ts,
			Items:            []LocalMemoryImportItem{},
		}, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Retire any prior committed batch for this (source_identity, payload_sha256)
	// whose items have all been forgotten/rejected so the user can cleanly re-import.
	if _, err := tx.ExecContext(ctx, `
		UPDATE local_memory_imports
		SET status = ?, rolled_back_at = ?, updated_at = ?
		WHERE source_identity = ? AND payload_sha256 = ? AND status = ?
		  AND NOT EXISTS (
		    SELECT 1 FROM local_memory_import_items it
		    WHERE it.import_id = local_memory_imports.id AND it.status IN (?, ?)
		  )
	`, LocalImportStatusRolledBack, ts, ts, input.SourceIdentity, input.PayloadSHA256, LocalImportStatusCommitted, LocalImportItemStatusPending, LocalImportItemStatusPromoted); err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO local_memory_imports (
			id, source_identity, format, payload_sha256, status,
			created_at, updated_at, rolled_back_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, NULL)
	`, importID, input.SourceIdentity, input.Format, input.PayloadSHA256, LocalImportStatusCommitted, ts, ts); err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}

	for _, item := range staged {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO local_memory_import_items (
				id, import_id, source_identity, item_key, title,
				content_hash, inbox_path, inbox_file_hash, note_id,
				promoted_note_id, status, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, ?)
		`,
			item.ItemID, item.ImportID, item.SourceIdentity, item.ItemKey,
			item.Title, item.ContentHash,
			item.InboxPath, item.InboxFileHash, item.NoteID,
			item.Status, item.CreatedAt, item.UpdatedAt,
		); err != nil {
			cleanupStaged()
			return LocalMemoryImport{}, err
		}
	}

	auditPayload, err := json.Marshal(map[string]any{
		"format":        input.Format,
		"payloadSha256": input.PayloadSHA256,
		"itemCount":     len(staged),
	})
	if err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "local_import.committed", importID, string(auditPayload)); err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}
	if err := tx.Commit(); err != nil {
		cleanupStaged()
		return LocalMemoryImport{}, err
	}

	return LocalMemoryImport{
		ImportID:       importID,
		SourceIdentity: input.SourceIdentity,
		Format:         input.Format,
		PayloadSHA256:  input.PayloadSHA256,
		Status:         LocalImportStatusCommitted,
		CreatedAt:      ts,
		UpdatedAt:      ts,
		Items:          staged,
	}, nil
}

func (r *Repository) GetLocalImport(ctx context.Context, importID string) (LocalMemoryImport, error) {
	var rec LocalMemoryImport
	var rolledBackAt sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, source_identity, format, payload_sha256, status,
		       created_at, updated_at, rolled_back_at
		FROM local_memory_imports
		WHERE id = ?
	`, strings.TrimSpace(importID)).Scan(
		&rec.ImportID, &rec.SourceIdentity, &rec.Format, &rec.PayloadSHA256,
		&rec.Status, &rec.CreatedAt, &rec.UpdatedAt, &rolledBackAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return LocalMemoryImport{}, ErrLocalImportNotFound
	}
	if err != nil {
		return LocalMemoryImport{}, err
	}
	rec.RolledBackAt = rolledBackAt.String
	items, err := r.listLocalImportItems(ctx, rec.ImportID)
	if err != nil {
		return LocalMemoryImport{}, err
	}
	rec.Items = items
	return rec, nil
}

func (r *Repository) ListLocalImports(ctx context.Context) ([]LocalMemoryImport, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, source_identity, format, payload_sha256, status,
		       created_at, updated_at, rolled_back_at
		FROM local_memory_imports
		ORDER BY created_at DESC, id DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []LocalMemoryImport
	for rows.Next() {
		var rec LocalMemoryImport
		var rolledBackAt sql.NullString
		if err := rows.Scan(
			&rec.ImportID, &rec.SourceIdentity, &rec.Format, &rec.PayloadSHA256,
			&rec.Status, &rec.CreatedAt, &rec.UpdatedAt, &rolledBackAt,
		); err != nil {
			return nil, err
		}
		rec.RolledBackAt = rolledBackAt.String
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		items, err := r.listLocalImportItems(ctx, out[i].ImportID)
		if err != nil {
			return nil, err
		}
		out[i].Items = items
	}
	return out, nil
}

func (r *Repository) listLocalImportItems(ctx context.Context, importID string) ([]LocalMemoryImportItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, import_id, source_identity, item_key, title,
		       content_hash, inbox_path, inbox_file_hash, note_id,
		       COALESCE(promoted_note_id, ''), status, created_at, updated_at
		FROM local_memory_import_items
		WHERE import_id = ?
		ORDER BY created_at, id
	`, importID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var items []LocalMemoryImportItem
	for rows.Next() {
		var item LocalMemoryImportItem
		if err := rows.Scan(
			&item.ItemID, &item.ImportID, &item.SourceIdentity, &item.ItemKey,
			&item.Title, &item.ContentHash,
			&item.InboxPath, &item.InboxFileHash, &item.NoteID,
			&item.PromotedNoteID, &item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// PromoteLocalImportItem explicitly promotes one pending imported belief
// candidate from memory/inbox/ to memory/beliefs/ under mandatory CAS (CON-003).
// If the inbox file on disk was edited after import (or deleted), promotion
// fails closed with ErrMemoryCandidateChanged / ErrMemoryCandidateNotFound.
func (r *Repository) PromoteLocalImportItem(
	ctx context.Context,
	importID string,
	itemID string,
	expectedContentHash string,
) (LocalMemoryImportItem, MemoryNote, error) {
	if strings.TrimSpace(expectedContentHash) == "" {
		return LocalMemoryImportItem{}, MemoryNote{}, ErrMemoryCandidateChanged
	}
	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	var item LocalMemoryImportItem
	err = r.db.QueryRowContext(ctx, `
		SELECT id, import_id, source_identity, item_key, title,
		       content_hash, inbox_path, inbox_file_hash, note_id,
		       COALESCE(promoted_note_id, ''), status, created_at, updated_at
		FROM local_memory_import_items
		WHERE id = ? AND import_id = ?
	`, strings.TrimSpace(itemID), strings.TrimSpace(importID)).Scan(
		&item.ItemID, &item.ImportID, &item.SourceIdentity, &item.ItemKey,
		&item.Title, &item.ContentHash,
		&item.InboxPath, &item.InboxFileHash, &item.NoteID,
		&item.PromotedNoteID, &item.Status, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return LocalMemoryImportItem{}, MemoryNote{}, ErrLocalImportItemNotFound
	}
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	if item.Status != LocalImportItemStatusPending {
		return LocalMemoryImportItem{}, MemoryNote{}, ErrLocalImportItemNotPending
	}
	currentInbox, err := vault.ReadInboxNote(ctx, item.InboxPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return LocalMemoryImportItem{}, MemoryNote{}, ErrMemoryCandidateNotFound
		}
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	// Fail closed if the file on disk was edited after staging, unless the
	// caller explicitly passed the exact current file hash they reviewed.
	if expectedContentHash == item.ContentHash {
		if item.InboxFileHash == "" || currentInbox.ContentHash != item.InboxFileHash {
			return LocalMemoryImportItem{}, MemoryNote{}, ErrMemoryCandidateChanged
		}
	} else if expectedContentHash != currentInbox.ContentHash {
		return LocalMemoryImportItem{}, MemoryNote{}, ErrMemoryCandidateChanged
	}

	belief, err := vault.PromoteToBeliefs(ctx, memoryfiles.PromoteToBeliefsRequest{
		SourceRelPath:       item.InboxPath,
		Mode:                memoryfiles.PromoteManagedCandidate,
		Kind:                memoryfiles.KindBelief,
		ExpectedContentHash: currentInbox.ContentHash,
	})
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	defer func() { _ = tx.Rollback() }()

	note := MemoryNote{
		NoteID:      belief.NoteID,
		Path:        belief.RelPath,
		Content:     belief.Content,
		ContentHash: belief.ContentHash,
		Status:      MemoryNoteStatusManaged,
		Sensitivity: egress.NormalizeSensitivity(string(belief.Sensitivity.EffectiveForBelief())),
	}
	if err := upsertMemoryNoteTx(ctx, tx, note); err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	rev, err := recordNoteRevisionTx(ctx, tx, recordNoteRevisionInput{
		NoteID:        note.NoteID,
		Action:        MemoryRevisionActionPromoted,
		ActorType:     "client",
		PreimageHash:  "",
		PostimageHash: note.ContentHash,
		Content:       note.Content,
		Reason:        "promoted from local import candidate",
	})
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	note.CurrentRevisionID = rev.RevisionID

	ts := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE local_memory_import_items
		SET status = ?, promoted_note_id = ?, updated_at = ?
		WHERE id = ? AND status = ?
	`, LocalImportItemStatusPromoted, note.NoteID, ts, item.ItemID, LocalImportItemStatusPending); err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	auditPayload, err := json.Marshal(map[string]any{
		"importId": importID,
		"itemId":   item.ItemID,
		"noteId":   note.NoteID,
	})
	if err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "local_import.item_promoted", item.ItemID, string(auditPayload)); err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	if err := tx.Commit(); err != nil {
		return LocalMemoryImportItem{}, MemoryNote{}, err
	}
	item.Status = LocalImportItemStatusPromoted
	item.PromotedNoteID = note.NoteID
	item.UpdatedAt = ts
	return item, note, nil
}

// RollbackLocalImport removes EVERY derived projection created by importID:
// every pending inbox file, every promoted belief file in beliefs/ (including
// files hand-moved in Obsidian and indexed under the minted note_id), every
// memory_notes / FTS5 / revision / sensitivity override row, and scrubs the
// stored item prose while retaining a content-free audit tombstone (CON-003).
func (r *Repository) RollbackLocalImport(ctx context.Context, importID string) (RollbackLocalImportResult, error) {
	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return RollbackLocalImportResult{}, err
	}
	rec, err := r.GetLocalImport(ctx, importID)
	if err != nil {
		return RollbackLocalImportResult{}, err
	}
	if rec.Status == LocalImportStatusRolledBack {
		return RollbackLocalImportResult{}, ErrLocalImportAlreadyRolled
	}

	var result RollbackLocalImportResult
	beliefIDsToDelete := map[string]struct{}{}
	removedInboxPaths := map[string]struct{}{}
	removedBeliefPaths := map[string]struct{}{}

	// Require a complete vault scan first so unreadable folders, renamed inbox
	// files, or hand-moved beliefs can never be silently missed by rollback.
	scan, scanErr := vault.ScanWithCache(ctx, r.memoryScanCache)
	if scanErr != nil {
		return RollbackLocalImportResult{}, fmt.Errorf("scan vault before local import rollback: %w", scanErr)
	}
	if !scan.Completeness.Inbox.Complete || !scan.Completeness.Beliefs.Complete {
		return RollbackLocalImportResult{}, ErrMemoryVaultUnavailable
	}

	itemNoteIDs := make(map[string]struct{}, len(rec.Items)*2)
	for _, item := range rec.Items {
		if item.NoteID != "" {
			itemNoteIDs[item.NoteID] = struct{}{}
		}
		if item.PromotedNoteID != "" {
			itemNoteIDs[item.PromotedNoteID] = struct{}{}
		}
	}

	// 1. Remove every known inbox path and any hand-renamed inbox file matching
	//    an imported item's minted note_id. Only confirmed non-existence is skipped.
	for _, item := range rec.Items {
		if item.InboxPath != "" {
			inboxDoc, readErr := vault.ReadInboxNote(ctx, item.InboxPath)
			if readErr != nil {
				if !errors.Is(readErr, os.ErrNotExist) {
					return RollbackLocalImportResult{}, fmt.Errorf("read imported inbox candidate %s: %w", item.InboxPath, readErr)
				}
			} else {
				if rmErr := vault.RemoveInboxNote(ctx, memoryfiles.RemoveInboxNoteRequest{
					RelPath:             item.InboxPath,
					ExpectedContentHash: inboxDoc.ContentHash,
				}); rmErr != nil {
					return RollbackLocalImportResult{}, fmt.Errorf("remove imported inbox candidate %s: %w", item.InboxPath, rmErr)
				}
				if err := sweepDecidedResidue(ctx, vault, inboxDoc.ContentHash); err != nil {
					return RollbackLocalImportResult{}, fmt.Errorf("sweep imported inbox residue %s: %w", item.InboxPath, err)
				}
				removedInboxPaths[item.InboxPath] = struct{}{}
				result.InboxFilesRemoved++
			}
		}

		for _, candidateNoteID := range []string{item.PromotedNoteID, item.NoteID} {
			if candidateNoteID == "" {
				continue
			}
			if _, already := beliefIDsToDelete[candidateNoteID]; already {
				continue
			}
			note, noteErr := memoryNoteByID(ctx, r.db, candidateNoteID)
			if noteErr != nil {
				if errors.Is(noteErr, ErrMemoryNoteNotFound) {
					continue
				}
				return RollbackLocalImportResult{}, noteErr
			}
			targetPath, foundOnDisk, resolveErr := r.resolveBeliefPathForDeletion(ctx, vault, note)
			if resolveErr != nil {
				return RollbackLocalImportResult{}, resolveErr
			}
			if foundOnDisk {
				diskDoc, readErr := vault.ReadBeliefByID(ctx, note.NoteID, func(string) (string, bool) {
					return targetPath, true
				})
				if readErr != nil {
					return RollbackLocalImportResult{}, readErr
				}
				if rmErr := vault.RemoveBeliefNote(ctx, memoryfiles.RemoveBeliefNoteRequest{
					RelPath:             targetPath,
					ExpectedContentHash: diskDoc.ContentHash,
				}); rmErr != nil {
					return RollbackLocalImportResult{}, rmErr
				}
				removedBeliefPaths[targetPath] = struct{}{}
			}
			beliefIDsToDelete[note.NoteID] = struct{}{}
		}
	}

	// 2. Sweep the complete vault scan for any hand-renamed inbox files or
	//    unreconciled hand-moved belief files carrying an imported note_id.
	for _, row := range scan.Notes {
		if _, owned := itemNoteIDs[row.NoteID]; !owned {
			continue
		}
		switch row.Area {
		case memoryfiles.AreaInbox:
			if _, done := removedInboxPaths[row.RelPath]; done {
				continue
			}
			if rmErr := vault.RemoveInboxNote(ctx, memoryfiles.RemoveInboxNoteRequest{
				RelPath:             row.RelPath,
				ExpectedContentHash: row.ContentHash,
			}); rmErr != nil {
				return RollbackLocalImportResult{}, fmt.Errorf("remove renamed imported inbox candidate %s: %w", row.RelPath, rmErr)
			}
			if err := sweepDecidedResidue(ctx, vault, row.ContentHash); err != nil {
				return RollbackLocalImportResult{}, fmt.Errorf("sweep renamed imported inbox residue %s: %w", row.RelPath, err)
			}
			removedInboxPaths[row.RelPath] = struct{}{}
			result.InboxFilesRemoved++
		case memoryfiles.AreaBeliefs:
			if _, done := removedBeliefPaths[row.RelPath]; done {
				continue
			}
			if rmErr := vault.RemoveBeliefNote(ctx, memoryfiles.RemoveBeliefNoteRequest{
				RelPath:             row.RelPath,
				ExpectedContentHash: row.ContentHash,
			}); rmErr != nil {
				return RollbackLocalImportResult{}, rmErr
			}
			removedBeliefPaths[row.RelPath] = struct{}{}
			beliefIDsToDelete[row.NoteID] = struct{}{}
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RollbackLocalImportResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	for noteID := range beliefIDsToDelete {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM memory_sensitivity_overrides WHERE target_kind = ? AND target_id = ?
		`, MemorySensitivityTargetNote, noteID); err != nil {
			return RollbackLocalImportResult{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM memory_notes WHERE id = ?`, noteID); err != nil {
			return RollbackLocalImportResult{}, err
		}
		result.BeliefsRemoved++
		if _, err := tx.ExecContext(ctx, `
			UPDATE audit_logs SET payload_json = ?
			WHERE target = ? AND action <> 'memory.note.deleted'
		`, scrubbedAuditPayload, noteID); err != nil {
			return RollbackLocalImportResult{}, err
		}
	}

	ts := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE local_memory_import_items
		SET status = ?, title = '', inbox_path = '', inbox_file_hash = '',
		    promoted_note_id = NULL, updated_at = ?
		WHERE import_id = ?
	`, LocalImportItemStatusRolledBack, ts, rec.ImportID); err != nil {
		return RollbackLocalImportResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE local_memory_imports
		SET status = ?, rolled_back_at = ?, updated_at = ?
		WHERE id = ?
	`, LocalImportStatusRolledBack, ts, ts, rec.ImportID); err != nil {
		return RollbackLocalImportResult{}, err
	}
	auditPayload, err := json.Marshal(map[string]any{
		"inboxFilesRemoved": result.InboxFilesRemoved,
		"beliefsRemoved":    result.BeliefsRemoved,
	})
	if err != nil {
		return RollbackLocalImportResult{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "local_import.rolled_back", rec.ImportID, string(auditPayload)); err != nil {
		return RollbackLocalImportResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return RollbackLocalImportResult{}, err
	}

	updated, err := r.GetLocalImport(ctx, rec.ImportID)
	if err != nil {
		return RollbackLocalImportResult{}, err
	}
	result.Record = updated
	return result, nil
}
