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
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	AttachmentStateStaged       = "staged"
	AttachmentStateBound        = "bound"
	AttachmentStateDeleteFailed = "delete_failed"

	DefaultStagedAttachmentTTL = 24 * time.Hour
	DefaultPurgeExpiredLimit   = 100

	SessionDeletionAttachmentsCleanupFailed = "attachment_artifact_cleanup_failed"
	attachmentCleanupFailedAction           = "attachment.cleanup.failed"
)

var (
	ErrAttachmentStoreUnavailable      = errors.New("attachment store is unavailable")
	ErrAttachmentNotFound              = errors.New("attachment not found")
	ErrAttachmentInvalid               = errors.New("attachment is invalid or already bound")
	ErrAttachmentExpired               = errors.New("attachment has expired")
	ErrAttachmentSessionLimitExceeded  = errors.New("session attachment limit exceeded")
	ErrAttachmentMessageLimitExceeded  = errors.New("message attachment limit exceeded")
	ErrAttachmentAnchoredToActiveRun   = errors.New("attachment is bound to an active run")
	ErrEgressAttachmentSnapshotChanged = fmt.Errorf("egress attachment snapshot changed: %w", ErrEgressDecisionInvalid)
)

// Attachment is the durable metadata record for one confined local attachment.
// Raw bytes always live in attachmentstore.Store, never in SQLite.
type Attachment struct {
	AttachmentID     string
	SessionID        string
	MessageID        string
	Kind             string
	MIMEType         string
	DisplayName      string
	SizeBytes        int64
	SHA256           string
	StorageRelPath   string
	Retention        string
	Width            int
	Height           int
	Transcript       string
	MetadataStripped bool
	State            string
	CreatedAt        string
	ExpiresAt        string
}

// AttachmentSnapshot is the immutable metadata frozen onto a queued job
// payload. Bytes and raw transcripts are never stored in jobs.payload_json so
// attachment deletion/expiry leaves zero surviving media or derived text; the
// runtime fetches verified content and transcript via FetchAttachmentForRuntime
// and checks both SHA256 and TranscriptSHA256.
type AttachmentSnapshot struct {
	AttachmentID     string `json:"attachmentId"`
	Kind             string `json:"kind"`
	MIMEType         string `json:"mimeType"`
	DisplayName      string `json:"displayName"`
	SizeBytes        int64  `json:"sizeBytes"`
	SHA256           string `json:"sha256"`
	Width            int    `json:"width,omitempty"`
	Height           int    `json:"height,omitempty"`
	Transcript       string `json:"transcript,omitempty"`
	TranscriptSHA256 string `json:"transcriptSha256,omitempty"`
	MetadataStripped bool   `json:"metadataStripped,omitempty"`
}

func (a Attachment) Snapshot() AttachmentSnapshot {
	return AttachmentSnapshot{
		AttachmentID:     a.AttachmentID,
		Kind:             a.Kind,
		MIMEType:         a.MIMEType,
		DisplayName:      a.DisplayName,
		SizeBytes:        a.SizeBytes,
		SHA256:           a.SHA256,
		Width:            a.Width,
		Height:           a.Height,
		TranscriptSHA256: backendegress.HashAttachmentTranscript(a.Transcript),
		MetadataStripped: a.MetadataStripped,
	}
}

func (a Attachment) Binding() backendegress.AttachmentBinding {
	return backendegress.AttachmentBinding{
		AttachmentID:     a.AttachmentID,
		Kind:             a.Kind,
		MIMEType:         a.MIMEType,
		SHA256:           a.SHA256,
		SizeBytes:        a.SizeBytes,
		TranscriptSHA256: backendegress.HashAttachmentTranscript(a.Transcript),
	}
}

func (s AttachmentSnapshot) Binding() backendegress.AttachmentBinding {
	transcriptSHA := s.TranscriptSHA256
	if transcriptSHA == "" && s.Transcript != "" {
		transcriptSHA = backendegress.HashAttachmentTranscript(s.Transcript)
	}
	return backendegress.AttachmentBinding{
		AttachmentID:     s.AttachmentID,
		Kind:             s.Kind,
		MIMEType:         s.MIMEType,
		SHA256:           s.SHA256,
		SizeBytes:        s.SizeBytes,
		TranscriptSHA256: transcriptSHA,
	}
}

func AttachmentSnapshotsFingerprint(snapshots []AttachmentSnapshot) (string, error) {
	bindings := make([]backendegress.AttachmentBinding, len(snapshots))
	for i, s := range snapshots {
		bindings[i] = s.Binding()
	}
	return backendegress.AttachmentSnapshotFingerprint(bindings)
}

func AttachmentSnapshotsCounts(snapshots []AttachmentSnapshot) (images, audio, files int) {
	bindings := make([]backendegress.AttachmentBinding, len(snapshots))
	for i, s := range snapshots {
		bindings[i] = s.Binding()
	}
	return backendegress.CountAttachmentKinds(bindings)
}

func AttachmentSnapshotsHaveImages(snapshots []AttachmentSnapshot) bool {
	for _, s := range snapshots {
		if s.Kind == backendegress.AttachmentKindImage {
			return true
		}
	}
	return false
}

// SetAttachmentStore attaches the confined local blob store for MOD-001.
func (r *Repository) SetAttachmentStore(store *attachmentstore.Store) {
	r.attachmentStore = store
}

// AttachmentStore returns the attached confined blob store, or nil.
func (r *Repository) AttachmentStore() *attachmentstore.Store {
	return r.attachmentStore
}

type CreateAttachmentInput struct {
	SessionID        string
	Kind             string
	MIMEType         string
	DisplayName      string
	Content          []byte
	SHA256           string
	Retention        string
	Width            int
	Height           int
	Transcript       string
	MetadataStripped bool
	ExpiresAt        *time.Time
}

const attachmentColumns = `
	id, session_id, COALESCE(message_id, ''), kind, mime_type, display_name,
	size_bytes, sha256, storage_rel_path, retention, width, height,
	transcript, metadata_stripped, state, created_at, COALESCE(expires_at, '')
`

func scanAttachment(row scanRow) (Attachment, error) {
	var a Attachment
	var stripped int
	err := row.Scan(
		&a.AttachmentID, &a.SessionID, &a.MessageID, &a.Kind, &a.MIMEType, &a.DisplayName,
		&a.SizeBytes, &a.SHA256, &a.StorageRelPath, &a.Retention, &a.Width, &a.Height,
		&a.Transcript, &stripped, &a.State, &a.CreatedAt, &a.ExpiresAt,
	)
	a.MetadataStripped = stripped != 0
	return a, err
}

// CreateAttachment stages a validated attachment in the confined local store
// and inserts its metadata row atomically under the session decision lock so a
// concurrent session withdrawal can never orphan bytes on disk.
func (r *Repository) CreateAttachment(ctx context.Context, input CreateAttachmentInput) (Attachment, error) {
	if r.attachmentStore == nil {
		return Attachment{}, ErrAttachmentStoreUnavailable
	}
	if strings.TrimSpace(input.SessionID) == "" {
		return Attachment{}, ErrSessionNotFound
	}
	retention := input.Retention
	if retention == "" {
		if input.Kind == backendegress.AttachmentKindAudio {
			retention = backendegress.AttachmentRetentionEphemeral
		} else {
			retention = backendegress.AttachmentRetentionSession
		}
	}
	if retention != backendegress.AttachmentRetentionSession && retention != backendegress.AttachmentRetentionEphemeral {
		return Attachment{}, ErrAttachmentInvalid
	}

	unlockSession, err := lockSessionDecision(ctx, input.SessionID)
	if err != nil {
		return Attachment{}, err
	}
	defer unlockSession()

	// Pre-check session state and ceilings before writing any bytes to disk.
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireChatSessionTx(ctx, tx, input.SessionID); err != nil {
		return Attachment{}, err
	}
	var count int
	var totalBytes int64
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(size_bytes), 0)
		FROM attachments
		WHERE session_id = ? AND state IN ('staged', 'bound')
	`, input.SessionID).Scan(&count, &totalBytes); err != nil {
		return Attachment{}, err
	}
	if count+1 > attachmentstore.MaxAttachmentsPerSession ||
		totalBytes+int64(len(input.Content)) > attachmentstore.MaxAttachmentBytesPerSession {
		return Attachment{}, ErrAttachmentSessionLimitExceeded
	}

	attachmentID := ids.New("att")
	relPath, err := r.attachmentStore.Write(attachmentID, input.Content)
	if err != nil {
		return Attachment{}, err
	}
	cleanupOnErr := func() {
		_ = r.attachmentStore.Remove(relPath)
	}

	createdAtTime := time.Now().UTC()
	createdAt := FormatTimestamp(createdAtTime)
	var expiresAtSQL sql.NullString
	expiresAtStr := ""
	if input.ExpiresAt != nil {
		expiresAtStr = FormatTimestamp(input.ExpiresAt.UTC())
		expiresAtSQL = sql.NullString{String: expiresAtStr, Valid: true}
	} else {
		// Unbound staged attachments expire after 24h; binding to a message
		// clears expires_at for session-retained attachments.
		expiresAtStr = FormatTimestamp(createdAtTime.Add(DefaultStagedAttachmentTTL))
		expiresAtSQL = sql.NullString{String: expiresAtStr, Valid: true}
	}

	stripped := 0
	if input.MetadataStripped {
		stripped = 1
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO attachments (
			id, session_id, message_id, kind, mime_type, display_name,
			size_bytes, sha256, storage_rel_path, retention, width, height,
			transcript, metadata_stripped, state, created_at, expires_at
		) VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		attachmentID, input.SessionID, input.Kind, input.MIMEType, input.DisplayName,
		int64(len(input.Content)), input.SHA256, relPath, retention, input.Width, input.Height,
		input.Transcript, stripped, AttachmentStateStaged, createdAt, expiresAtSQL,
	); err != nil {
		cleanupOnErr()
		return Attachment{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "attachment.uploaded", attachmentID, auditPayload(map[string]any{
		"kind":             input.Kind,
		"mimeType":         input.MIMEType,
		"sizeBytes":        len(input.Content),
		"retention":        retention,
		"metadataStripped": input.MetadataStripped,
	})); err != nil {
		cleanupOnErr()
		return Attachment{}, err
	}
	if err := tx.Commit(); err != nil {
		cleanupOnErr()
		return Attachment{}, err
	}
	return Attachment{
		AttachmentID:     attachmentID,
		SessionID:        input.SessionID,
		Kind:             input.Kind,
		MIMEType:         input.MIMEType,
		DisplayName:      input.DisplayName,
		SizeBytes:        int64(len(input.Content)),
		SHA256:           input.SHA256,
		StorageRelPath:   relPath,
		Retention:        retention,
		Width:            input.Width,
		Height:           input.Height,
		Transcript:       input.Transcript,
		MetadataStripped: input.MetadataStripped,
		State:            AttachmentStateStaged,
		CreatedAt:        createdAt,
		ExpiresAt:        expiresAtStr,
	}, nil
}

// ListAttachments lists active attachments in sessionID, optionally filtered by messageID.
func (r *Repository) ListAttachments(ctx context.Context, sessionID, messageID string) ([]Attachment, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var deletionState string
	if err := tx.QueryRowContext(ctx, `SELECT deletion_state FROM sessions WHERE id = ?`, sessionID).Scan(&deletionState); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	if deletionState != "active" {
		return nil, ErrSessionDeleting
	}
	query := `SELECT ` + attachmentColumns + ` FROM attachments WHERE session_id = ? AND state IN ('staged', 'bound')`
	args := []any{sessionID}
	if strings.TrimSpace(messageID) != "" {
		query += ` AND message_id = ?`
		args = append(args, strings.TrimSpace(messageID))
	}
	query += ` ORDER BY created_at, id`
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Attachment
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// GetAttachment returns one active attachment in sessionID.
func (r *Repository) GetAttachment(ctx context.Context, sessionID, attachmentID string) (Attachment, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var deletionState string
	if err := tx.QueryRowContext(ctx, `SELECT deletion_state FROM sessions WHERE id = ?`, sessionID).Scan(&deletionState); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Attachment{}, ErrSessionNotFound
		}
		return Attachment{}, err
	}
	if deletionState != "active" {
		return Attachment{}, ErrSessionDeleting
	}
	a, err := scanAttachment(tx.QueryRowContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE id = ? AND session_id = ? AND state IN ('staged', 'bound')
	`, attachmentID, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	return a, tx.Commit()
}

// ListAttachmentsForMessages returns active attachments grouped by message ID.
func (r *Repository) ListAttachmentsForMessages(ctx context.Context, sessionID string, messageIDs []string) (map[string][]Attachment, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	placeholders, args := sqlInClause(messageIDs)
	queryArgs := append([]any{sessionID}, args...)
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE session_id = ? AND message_id IN (`+placeholders+`) AND state = 'bound'
		ORDER BY created_at, id
	`, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	grouped := make(map[string][]Attachment)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		grouped[a.MessageID] = append(grouped[a.MessageID], a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return grouped, nil
}

// ResolveStagedAttachments validates and returns the exact staged attachments
// for a message preflight (PrepareRemoteEgress / SendMessage).
func (r *Repository) ResolveStagedAttachments(ctx context.Context, sessionID string, attachmentIDs []string) ([]Attachment, error) {
	if len(attachmentIDs) == 0 {
		return nil, nil
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return nil, err
	}
	resolved, err := resolveStagedAttachmentsTx(ctx, tx, sessionID, attachmentIDs, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return resolved, tx.Commit()
}

func resolveStagedAttachmentsTx(ctx context.Context, tx *sql.Tx, sessionID string, attachmentIDs []string, nowTime time.Time) ([]Attachment, error) {
	if len(attachmentIDs) == 0 {
		return nil, nil
	}
	if len(attachmentIDs) > attachmentstore.MaxAttachmentsPerMessage {
		return nil, ErrAttachmentMessageLimitExceeded
	}
	seen := make(map[string]struct{}, len(attachmentIDs))
	resolved := make([]Attachment, 0, len(attachmentIDs))
	var totalBytes int64
	for _, rawID := range attachmentIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			return nil, ErrAttachmentInvalid
		}
		if _, dup := seen[id]; dup {
			return nil, ErrAttachmentInvalid
		}
		seen[id] = struct{}{}
		a, err := scanAttachment(tx.QueryRowContext(ctx, `
			SELECT `+attachmentColumns+`
			FROM attachments
			WHERE id = ? AND session_id = ?
		`, id, sessionID))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAttachmentNotFound
		}
		if err != nil {
			return nil, err
		}
		if a.State != AttachmentStateStaged || a.MessageID != "" {
			return nil, ErrAttachmentInvalid
		}
		if a.ExpiresAt != "" {
			exp, parseErr := time.Parse(time.RFC3339Nano, a.ExpiresAt)
			if parseErr == nil && !nowTime.Before(exp) {
				return nil, ErrAttachmentExpired
			}
		}
		totalBytes += a.SizeBytes
		if totalBytes > attachmentstore.MaxAttachmentBytesPerMessage {
			return nil, ErrAttachmentMessageLimitExceeded
		}
		resolved = append(resolved, a)
	}
	return resolved, nil
}

func bindStagedAttachmentsTx(ctx context.Context, tx *sql.Tx, sessionID, messageID string, attachments []Attachment) error {
	for _, a := range attachments {
		var res sql.Result
		var err error
		if a.Retention == backendegress.AttachmentRetentionSession {
			// Session-retained attachments live until message/session deletion;
			// clear the 24h unbound staging deadline once bound.
			res, err = tx.ExecContext(ctx, `
				UPDATE attachments
				SET message_id = ?, state = ?, expires_at = NULL
				WHERE id = ? AND session_id = ? AND state = ? AND message_id IS NULL
			`, messageID, AttachmentStateBound, a.AttachmentID, sessionID, AttachmentStateStaged)
		} else {
			// Ephemeral attachments keep their explicit retention deadline.
			res, err = tx.ExecContext(ctx, `
				UPDATE attachments
				SET message_id = ?, state = ?
				WHERE id = ? AND session_id = ? AND state = ? AND message_id IS NULL
			`, messageID, AttachmentStateBound, a.AttachmentID, sessionID, AttachmentStateStaged)
		}
		if err != nil {
			return err
		}
		if err := expectOneRowErr(res, ErrAttachmentInvalid); err != nil {
			return err
		}
	}
	return nil
}

// UpdateAttachmentTranscript records a derived STT transcript on a staged
// audio attachment owned by sessionID. Bound attachments are immutable so a
// transcript can never drift after enqueue or remote egress consent.
func (r *Repository) UpdateAttachmentTranscript(ctx context.Context, sessionID, attachmentID, transcript string) (Attachment, error) {
	unlockSession, err := lockSessionDecision(ctx, sessionID)
	if err != nil {
		return Attachment{}, err
	}
	defer unlockSession()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return Attachment{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE attachments
		SET transcript = ?
		WHERE id = ? AND session_id = ? AND kind = 'audio' AND state = 'staged' AND message_id IS NULL
	`, transcript, attachmentID, sessionID)
	if err != nil {
		return Attachment{}, err
	}
	if err := expectOneRowErr(res, ErrAttachmentNotFound); err != nil {
		return Attachment{}, err
	}
	updated, err := scanAttachment(tx.QueryRowContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE id = ? AND session_id = ?
	`, attachmentID, sessionID))
	if err != nil {
		return Attachment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Attachment{}, err
	}
	return updated, nil
}

// DeleteAttachment immediately removes one attachment's confined bytes,
// derived transcript, and database row. Refuses deletion while its bound
// message is anchored to an active run.
func (r *Repository) DeleteAttachment(ctx context.Context, sessionID, attachmentID string) error {
	if r.attachmentStore == nil {
		return ErrAttachmentStoreUnavailable
	}
	unlockSession, err := lockSessionDecision(ctx, sessionID)
	if err != nil {
		return err
	}
	defer unlockSession()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return err
	}
	a, err := scanAttachment(tx.QueryRowContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE id = ? AND session_id = ?
	`, attachmentID, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAttachmentNotFound
	}
	if err != nil {
		return err
	}
	if a.MessageID != "" {
		active, err := messageAnchoredToActiveRunTx(ctx, tx, sessionID, a.MessageID)
		if err != nil {
			return err
		}
		if active {
			return ErrAttachmentAnchoredToActiveRun
		}
	}
	// Remove on-disk bytes first (fail closed: never drop the row while bytes
	// might survive on disk).
	if err := r.attachmentStore.Remove(a.StorageRelPath); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM attachments WHERE id = ? AND session_id = ?`, attachmentID, sessionID); err != nil {
		return err
	}
	if err := scrubAttachmentFromJobPayloadsTx(ctx, tx, sessionID, attachmentID); err != nil {
		return err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "attachment.deleted", attachmentID, auditPayload(map[string]any{
		"kind": a.Kind,
	})); err != nil {
		return err
	}
	return tx.Commit()
}

func messageAnchoredToActiveRunTx(ctx context.Context, tx *sql.Tx, sessionID, messageID string) (bool, error) {
	var count int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM agent_runs
		WHERE session_id = ?
			AND (user_message_id = ? OR assistant_message_id = ?)
			AND (execution_active = 1 OR status NOT IN ('completed', 'failed', 'cancelled'))
	`, sessionID, messageID, messageID).Scan(&count)
	return count > 0, err
}

// GetAttachmentForRuntime verifies that (runID, assignmentAttemptID) owns an
// active in-progress job whose frozen attachment snapshot includes attachmentID
// with a matching SHA-256, and returns the live attachment record.
func (r *Repository) GetAttachmentForRuntime(ctx context.Context, runID, assignmentAttemptID, attachmentID string) (Attachment, error) {
	if strings.TrimSpace(runID) == "" || strings.TrimSpace(assignmentAttemptID) == "" || strings.TrimSpace(attachmentID) == "" {
		return Attachment{}, ErrAttachmentNotFound
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var sessionID, payloadJSON string
	err = tx.QueryRowContext(ctx, `
		SELECT r.session_id, j.payload_json
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		WHERE j.run_id = ?
			AND j.status = 'in_progress'
			AND COALESCE(j.assignment_attempt_id, '') = ?
			AND r.execution_active = 1
	`, runID, assignmentAttemptID).Scan(&sessionID, &payloadJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAssignmentFenced
	}
	if err != nil {
		return Attachment{}, err
	}
	var payload queuedJobPayload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return Attachment{}, err
	}
	var frozen *AttachmentSnapshot
	for i := range payload.Attachments {
		if payload.Attachments[i].AttachmentID == attachmentID {
			frozen = &payload.Attachments[i]
			break
		}
	}
	if frozen == nil {
		return Attachment{}, ErrAttachmentNotFound
	}
	a, err := scanAttachment(tx.QueryRowContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE id = ? AND session_id = ? AND state IN ('staged', 'bound')
	`, attachmentID, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	if a.SHA256 != frozen.SHA256 || a.MIMEType != frozen.MIMEType || a.Kind != frozen.Kind {
		return Attachment{}, attachmentstore.ErrAttachmentCorrupted
	}
	wantTranscriptSHA := frozen.TranscriptSHA256
	if wantTranscriptSHA == "" && frozen.Transcript != "" {
		wantTranscriptSHA = backendegress.HashAttachmentTranscript(frozen.Transcript)
	}
	if backendegress.HashAttachmentTranscript(a.Transcript) != wantTranscriptSHA {
		return Attachment{}, attachmentstore.ErrAttachmentCorrupted
	}
	return a, tx.Commit()
}

// PurgeSessionAttachments deletes every confined blob and row owned by
// sessionID during session withdrawal. Idempotent across retries.
func (r *Repository) PurgeSessionAttachments(ctx context.Context, sessionID string) (int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE session_id = ?
		ORDER BY id
	`, sessionID)
	if err != nil {
		return 0, err
	}
	var items []Attachment
	for rows.Next() {
		a, scanErr := scanAttachment(rows)
		if scanErr != nil {
			_ = rows.Close()
			return 0, scanErr
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}
	if r.attachmentStore == nil {
		return 0, ErrAttachmentStoreUnavailable
	}
	purged := 0
	var firstErr error
	for _, a := range items {
		if err := r.attachmentStore.Remove(a.StorageRelPath); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if _, err := r.db.ExecContext(ctx, `DELETE FROM attachments WHERE id = ? AND session_id = ?`, a.AttachmentID, sessionID); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		purged++
	}
	return purged, firstErr
}

// MarkSessionDeletionAttachmentsFailure marks surviving attachment rows for a
// failed session withdrawal and records one content-free audit row per file.
func (r *Repository) MarkSessionDeletionAttachmentsFailure(ctx context.Context, sessionID string, errorCode string) error {
	if errorCode == "" {
		return errors.New("session deletion external failure code is required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	marked, err := markSessionDeletionFailedTx(ctx, tx, sessionID, errorCode)
	if err != nil {
		return err
	}
	if !marked {
		return tx.Commit()
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id
		FROM attachments
		WHERE session_id = ? AND state <> ?
		ORDER BY id
	`, sessionID, AttachmentStateDeleteFailed)
	if err != nil {
		return err
	}
	var idsToMark []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return errors.Join(err, rows.Close())
		}
		idsToMark = append(idsToMark, id)
	}
	if err := rows.Err(); err != nil {
		return errors.Join(err, rows.Close())
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE attachments
		SET state = ?
		WHERE session_id = ? AND state <> ?
	`, AttachmentStateDeleteFailed, sessionID, AttachmentStateDeleteFailed); err != nil {
		return err
	}
	payloadBytes, err := json.Marshal(map[string]string{
		"state":     AttachmentStateDeleteFailed,
		"errorCode": errorCode,
	})
	if err != nil {
		return err
	}
	for _, id := range idsToMark {
		if err := recordAuditTx(ctx, tx, "", "system", "", attachmentCleanupFailedAction, id, string(payloadBytes)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PurgeExpiredAttachments removes expired ephemeral audio and abandoned staged
// attachments (both confined files and DB rows including derived transcripts).
func (r *Repository) PurgeExpiredAttachments(ctx context.Context, nowTime time.Time, limit int) (int, error) {
	if r.attachmentStore == nil {
		return 0, nil
	}
	if limit <= 0 {
		limit = DefaultPurgeExpiredLimit
	}
	cutoff := FormatTimestamp(nowTime.UTC())
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments a
		WHERE a.expires_at IS NOT NULL
			AND a.expires_at <= ?
			AND a.state IN ('staged', 'bound')
			AND (
				a.message_id IS NULL
				OR NOT EXISTS (
					SELECT 1
					FROM agent_runs r
					WHERE r.session_id = a.session_id
						AND (r.user_message_id = a.message_id OR r.assistant_message_id = a.message_id)
						AND (r.execution_active = 1 OR r.status NOT IN ('completed', 'failed', 'cancelled'))
				)
			)
		ORDER BY a.expires_at, a.id
		LIMIT ?
	`, cutoff, limit)
	if err != nil {
		return 0, err
	}
	var candidates []Attachment
	for rows.Next() {
		a, scanErr := scanAttachment(rows)
		if scanErr != nil {
			_ = rows.Close()
			return 0, scanErr
		}
		candidates = append(candidates, a)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	purged := 0
	for _, a := range candidates {
		unlockSession, lockErr := lockSessionDecision(ctx, a.SessionID)
		if lockErr != nil {
			return purged, lockErr
		}
		err := func() error {
			defer unlockSession()
			tx, txErr := r.db.BeginTx(ctx, nil)
			if txErr != nil {
				return txErr
			}
			defer func() { _ = tx.Rollback() }()
			current, scanErr := scanAttachment(tx.QueryRowContext(ctx, `
				SELECT `+attachmentColumns+` FROM attachments WHERE id = ?
			`, a.AttachmentID))
			if errors.Is(scanErr, sql.ErrNoRows) {
				return nil
			}
			if scanErr != nil {
				return scanErr
			}
			if current.ExpiresAt == "" || current.ExpiresAt > cutoff {
				return nil
			}
			if current.MessageID != "" {
				active, activeErr := messageAnchoredToActiveRunTx(ctx, tx, current.SessionID, current.MessageID)
				if activeErr != nil || active {
					return activeErr
				}
			}
			if rmErr := r.attachmentStore.Remove(current.StorageRelPath); rmErr != nil {
				return rmErr
			}
			if _, delErr := tx.ExecContext(ctx, `DELETE FROM attachments WHERE id = ?`, current.AttachmentID); delErr != nil {
				return delErr
			}
			if scrubErr := scrubAttachmentFromJobPayloadsTx(ctx, tx, current.SessionID, current.AttachmentID); scrubErr != nil {
				return scrubErr
			}
			if auditErr := recordAuditTx(ctx, tx, "", "system", "", "attachment.expired", current.AttachmentID, auditPayload(map[string]any{
				"kind":      current.Kind,
				"retention": current.Retention,
			})); auditErr != nil {
				return auditErr
			}
			if commitErr := tx.Commit(); commitErr != nil {
				return commitErr
			}
			purged++
			return nil
		}()
		if err != nil {
			return purged, err
		}
	}
	return purged, nil
}

// scrubAttachmentFromJobPayloadsTx scrubs displayName and any legacy transcript
// text for attachmentID out of persisted job payloads in sessionID so deleted
// or expired attachments leave zero surviving filenames or derived text.
func scrubAttachmentFromJobPayloadsTx(ctx context.Context, tx *sql.Tx, sessionID, attachmentID string) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT j.id, j.payload_json
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		WHERE r.session_id = ?
			AND json_type(j.payload_json, '$.attachments') = 'array'
	`, sessionID)
	if err != nil {
		return err
	}
	type jobRow struct {
		id      string
		payload string
	}
	var matches []jobRow
	for rows.Next() {
		var row jobRow
		if scanErr := rows.Scan(&row.id, &row.payload); scanErr != nil {
			_ = rows.Close()
			return scanErr
		}
		if strings.Contains(row.payload, attachmentID) {
			matches = append(matches, row)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, row := range matches {
		var obj map[string]any
		if err := json.Unmarshal([]byte(row.payload), &obj); err != nil {
			continue
		}
		rawAtts, ok := obj["attachments"].([]any)
		if !ok {
			continue
		}
		changed := false
		for i, item := range rawAtts {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if id, _ := m["attachmentId"].(string); id == attachmentID {
				m["displayName"] = "[deleted]"
				delete(m, "transcript")
				rawAtts[i] = m
				changed = true
			}
		}
		if !changed {
			continue
		}
		obj["attachments"] = rawAtts
		updated, err := json.Marshal(obj)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET payload_json = ? WHERE id = ?`, string(updated), row.id); err != nil {
			return err
		}
	}
	return nil
}

// SweepOrphanAttachmentBlobs removes unreferenced .bin and stray .tmp files
// from the confined attachment store at startup (recovering from mid-upload
// crashes or database restores).
func (r *Repository) SweepOrphanAttachmentBlobs(ctx context.Context) (int, error) {
	if r.attachmentStore == nil {
		return 0, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT storage_rel_path FROM attachments`)
	if err != nil {
		return 0, err
	}
	referenced := make(map[string]struct{})
	for rows.Next() {
		var rel string
		if scanErr := rows.Scan(&rel); scanErr != nil {
			_ = rows.Close()
			return 0, scanErr
		}
		referenced[rel] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	return r.attachmentStore.SweepOrphans(referenced)
}

func loadMessageAttachmentsTx(ctx context.Context, tx *sql.Tx, sessionID string, messageIDs []string) ([]Attachment, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	placeholders, args := sqlInClause(messageIDs)
	queryArgs := append([]any{sessionID}, args...)
	rows, err := tx.QueryContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachments
		WHERE session_id = ? AND message_id IN (`+placeholders+`)
		ORDER BY id
	`, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Attachment
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func normalizeAttachmentIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func sortedAttachmentIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	cloned := append([]string(nil), ids...)
	slices.Sort(cloned)
	return cloned
}
