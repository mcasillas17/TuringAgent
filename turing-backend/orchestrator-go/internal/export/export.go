// Package export implements TUR-015 streaming session and memory export in an
// open, self-describing JSON Lines (JSONL) format.
//
// Every exported field is explicitly allowlisted: only active chat sessions,
// their user/assistant conversation messages, and confined memory vault files
// are emitted. Credentials, API keys, OAuth tokens, sealed headers, device
// secrets, approval identifiers, tool arguments, audit logs, and hidden
// delegation/deleting sessions are never queried or written.
package export

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"golang.org/x/sys/unix"
)

const (
	// FormatVersion is the open JSONL export format version.
	FormatVersion = 1

	RecordTypeHeader     = "export_header"
	RecordTypeSession    = "session"
	RecordTypeMessage    = "message"
	RecordTypeMemoryFile = "memory_file"
	RecordTypeFooter     = "export_footer"

	streamBufSize      = 64 * 1024
	maxExportLineBytes = 16 * 1024 * 1024
	sessionBatchSize   = 256
)

var (
	// ErrSessionNotFound reports that a requested session_id does not name an
	// exportable active chat session.
	ErrSessionNotFound = errors.New("session not found")

	// ErrInvalidExport reports a malformed, truncated, or digest-mismatched
	// JSONL export stream.
	ErrInvalidExport = errors.New("invalid export stream")
)

// Includes records which data domains were requested for an export.
type Includes struct {
	Sessions bool `json:"sessions"`
	Memory   bool `json:"memory"`
	Inbox    bool `json:"inbox,omitempty"`
}

// HeaderRecord is the first JSONL line of every export.
type HeaderRecord struct {
	Type          string   `json:"type"`
	FormatVersion int      `json:"format_version"`
	ExportedAt    string   `json:"exported_at"`
	SchemaVersion string   `json:"schema_version,omitempty"`
	SessionFilter string   `json:"session_filter,omitempty"`
	Includes      Includes `json:"includes"`
}

// SessionRecord is one allowlisted active chat session.
type SessionRecord struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// MessageRecord is one allowlisted user/assistant conversation message.
type MessageRecord struct {
	Type        string `json:"type"`
	ID          string `json:"id"`
	SessionID   string `json:"session_id"`
	Role        string `json:"role"`
	Content     string `json:"content"`
	ContentType string `json:"content_type"`
	Sequence    int    `json:"sequence"`
	CreatedAt   string `json:"created_at"`
}

// MemoryFileRecord is one allowlisted memory vault Markdown file.
type MemoryFileRecord struct {
	Type        string `json:"type"`
	Area        string `json:"area"`
	RelPath     string `json:"rel_path"`
	NoteID      string `json:"note_id,omitempty"`
	Title       string `json:"title,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Sensitivity string `json:"sensitivity,omitempty"`
	Content     string `json:"content"`
	ContentHash string `json:"content_hash"`
	SizeBytes   int64  `json:"size_bytes"`
	ModifiedAt  string `json:"modified_at"`
}

// FooterRecord is the final JSONL line carrying counts and a SHA-256 digest of
// all preceding lines so readers detect truncation or tampering.
type FooterRecord struct {
	Type          string `json:"type"`
	FormatVersion int    `json:"format_version"`
	Sessions      int64  `json:"sessions"`
	Messages      int64  `json:"messages"`
	MemoryFiles   int64  `json:"memory_files"`
	SHA256        string `json:"sha256"`
}

// StreamOptions configures what Stream emits.
type StreamOptions struct {
	Database        *db.DB
	MemoryRoot      string
	SessionID       string
	IncludeSessions bool
	IncludeMemory   bool
	IncludeInbox    bool
}

// Summary is the content-free completion summary of an export.
type Summary struct {
	Sessions           int64
	Messages           int64
	MemoryFiles        int64
	SkippedMemoryFiles []memoryfiles.SkippedExportFile
	Bytes              int64
	SHA256             string
	Duration           time.Duration
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// Stream writes allowlisted session, message, and memory vault records as UTF-8
// JSONL directly to w without buffering the history in memory.
func Stream(ctx context.Context, w io.Writer, opts StreamOptions) (Summary, error) {
	started := time.Now()
	if w == nil {
		return Summary{}, errors.New("export writer is required")
	}
	if !opts.IncludeSessions && !opts.IncludeMemory {
		return Summary{}, errors.New("at least one of sessions or memory must be selected for export")
	}
	if opts.IncludeSessions && opts.Database == nil {
		return Summary{}, errors.New("database is required when exporting sessions")
	}
	if opts.IncludeMemory && strings.TrimSpace(opts.MemoryRoot) == "" {
		return Summary{}, errors.New("memory root is required when exporting memory")
	}
	if opts.SessionID != "" && !opts.IncludeSessions {
		return Summary{}, errors.New("session filter requires session export to be enabled")
	}

	var (
		schemaVersion string
		tx            *sql.Tx
	)
	if opts.IncludeSessions {
		var err error
		// Hold one read transaction for the entire session/message export so
		// sessions and messages come from a single consistent point-in-time
		// snapshot without ever emitting messages for an unseen session.
		tx, err = opts.Database.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return Summary{}, fmt.Errorf("begin export snapshot: %w", err)
		}
		defer func() { _ = tx.Rollback() }()

		schemaVersion, err = appliedSchemaVersionTx(ctx, tx)
		if err != nil {
			return Summary{}, err
		}
		if opts.SessionID != "" {
			if err := verifyExportableSessionTx(ctx, tx, opts.SessionID); err != nil {
				return Summary{}, err
			}
		}
	}

	var vault *memoryfiles.Vault
	if opts.IncludeMemory {
		var err error
		vault, err = memoryfiles.Open(opts.MemoryRoot)
		if err != nil {
			return Summary{}, fmt.Errorf("open memory vault: %w", err)
		}
	}

	counter := &countingWriter{w: w}
	buffered := bufio.NewWriterSize(counter, streamBufSize)
	hasher := sha256.New()
	bodyOut := io.MultiWriter(buffered, hasher)

	writeBodyRecord := func(record any) error {
		enc := json.NewEncoder(bodyOut)
		enc.SetEscapeHTML(false)
		return enc.Encode(record)
	}

	header := HeaderRecord{
		Type:          RecordTypeHeader,
		FormatVersion: FormatVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		SchemaVersion: schemaVersion,
		SessionFilter: opts.SessionID,
		Includes: Includes{
			Sessions: opts.IncludeSessions,
			Memory:   opts.IncludeMemory,
			Inbox:    opts.IncludeMemory && opts.IncludeInbox,
		},
	}
	if err := writeBodyRecord(header); err != nil {
		return Summary{}, fmt.Errorf("write export header: %w", err)
	}
	if err := buffered.Flush(); err != nil {
		return Summary{}, fmt.Errorf("flush export header: %w", err)
	}

	var summary Summary
	if opts.IncludeSessions {
		sessions, messages, err := streamSessionsAndMessagesTx(ctx, tx, opts.SessionID, writeBodyRecord)
		if err != nil {
			return Summary{}, err
		}
		summary.Sessions = sessions
		summary.Messages = messages
		_ = tx.Rollback()
	}

	if opts.IncludeMemory {
		err := vault.WalkExportFiles(ctx, opts.IncludeInbox, func(file memoryfiles.ExportFile) error {
			record := MemoryFileRecord{
				Type:        RecordTypeMemoryFile,
				Area:        file.Area,
				RelPath:     file.RelPath,
				NoteID:      file.NoteID,
				Title:       file.Title,
				Kind:        string(file.Kind),
				Sensitivity: string(file.Sensitivity),
				Content:     file.Content,
				ContentHash: file.ContentHash,
				SizeBytes:   file.SizeBytes,
				ModifiedAt:  time.Unix(file.ModTimeUnix, 0).UTC().Format(time.RFC3339),
			}
			if err := writeBodyRecord(record); err != nil {
				return fmt.Errorf("write memory record %s: %w", file.RelPath, err)
			}
			summary.MemoryFiles++
			return nil
		}, func(skipped memoryfiles.SkippedExportFile) {
			summary.SkippedMemoryFiles = append(summary.SkippedMemoryFiles, skipped)
		})
		if err != nil {
			return Summary{}, fmt.Errorf("stream memory vault: %w", err)
		}
	}

	digest := hex.EncodeToString(hasher.Sum(nil))
	footer := FooterRecord{
		Type:          RecordTypeFooter,
		FormatVersion: FormatVersion,
		Sessions:      summary.Sessions,
		Messages:      summary.Messages,
		MemoryFiles:   summary.MemoryFiles,
		SHA256:        digest,
	}
	footerEnc := json.NewEncoder(buffered)
	footerEnc.SetEscapeHTML(false)
	if err := footerEnc.Encode(footer); err != nil {
		return Summary{}, fmt.Errorf("write export footer: %w", err)
	}
	if err := buffered.Flush(); err != nil {
		return Summary{}, fmt.Errorf("flush export output: %w", err)
	}

	summary.Bytes = counter.n
	summary.SHA256 = digest
	summary.Duration = time.Since(started)
	return summary, nil
}

// StreamToFile atomically streams an export to outputPath at mode 0600,
// refusing symlinks so exports can never overwrite an unintended file.
func StreamToFile(ctx context.Context, outputPath string, opts StreamOptions) (Summary, error) {
	if strings.TrimSpace(outputPath) == "" {
		return Summary{}, errors.New("export output path is required")
	}
	if info, err := os.Lstat(outputPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return Summary{}, fmt.Errorf("export output path %q must be a regular file, not a symlink or directory", outputPath)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Summary{}, fmt.Errorf("inspect export output path: %w", err)
	}

	dir := filepath.Dir(outputPath)
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return Summary{}, err
	}
	tmpPath := filepath.Join(dir, ".turing-export-"+hex.EncodeToString(suffix)+".tmp")
	fd, err := unix.Open(tmpPath, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return Summary{}, fmt.Errorf("create staged export file: %w", err)
	}
	file := os.NewFile(uintptr(fd), tmpPath)
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	summary, err := Stream(ctx, file, opts)
	if err != nil {
		_ = file.Close()
		return Summary{}, err
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return Summary{}, fmt.Errorf("secure export file: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return Summary{}, fmt.Errorf("sync export file: %w", err)
	}
	if err := file.Close(); err != nil {
		return Summary{}, fmt.Errorf("close export file: %w", err)
	}
	if err := os.Rename(tmpPath, outputPath); err != nil {
		return Summary{}, fmt.Errorf("publish export file: %w", err)
	}
	committed = true
	if dirHandle, openErr := os.Open(dir); openErr == nil {
		_ = dirHandle.Sync()
		_ = dirHandle.Close()
	}
	return summary, nil
}

// Handlers receives records as ReadStream parses a JSONL export line by line.
type Handlers struct {
	OnHeader     func(HeaderRecord) error
	OnSession    func(SessionRecord) error
	OnMessage    func(MessageRecord) error
	OnMemoryFile func(MemoryFileRecord) error
	OnFooter     func(FooterRecord) error
}

// ReadStream parses and verifies a JSONL export stream without loading the
// entire stream into memory. It validates the header, footer counts, and
// SHA-256 digest of all records preceding the footer.
func ReadStream(r io.Reader, h Handlers) (Summary, error) {
	br := bufio.NewReaderSize(r, streamBufSize)
	hasher := sha256.New()

	var (
		sawHeader bool
		sawFooter bool
		summary   Summary
		lineNum   int64
	)

	for {
		line, err := readBoundedLine(br, maxExportLineBytes)
		if errors.Is(err, io.EOF) && len(line) == 0 {
			break
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return Summary{}, fmt.Errorf("%w: line %d: %v", ErrInvalidExport, lineNum+1, err)
		}
		lineNum++
		summary.Bytes += int64(len(line))
		if sawFooter {
			return Summary{}, fmt.Errorf("%w: unexpected trailing data after %s", ErrInvalidExport, RecordTypeFooter)
		}

		var envelope struct {
			Type string `json:"type"`
		}
		if unmarshalErr := json.Unmarshal(bytes.TrimSpace(line), &envelope); unmarshalErr != nil {
			return Summary{}, fmt.Errorf("%w: parse line %d: %v", ErrInvalidExport, lineNum, unmarshalErr)
		}

		if lineNum == 1 && envelope.Type != RecordTypeHeader {
			return Summary{}, fmt.Errorf("%w: first record must be %s, got %q", ErrInvalidExport, RecordTypeHeader, envelope.Type)
		}

		if envelope.Type == RecordTypeFooter {
			var footer FooterRecord
			if err := json.Unmarshal(line, &footer); err != nil {
				return Summary{}, fmt.Errorf("%w: parse footer: %v", ErrInvalidExport, err)
			}
			if footer.FormatVersion != FormatVersion {
				return Summary{}, fmt.Errorf("%w: unsupported footer format_version %d", ErrInvalidExport, footer.FormatVersion)
			}
			expected := hex.EncodeToString(hasher.Sum(nil))
			if footer.SHA256 != expected {
				return Summary{}, fmt.Errorf("%w: digest mismatch (footer %s, computed %s)", ErrInvalidExport, footer.SHA256, expected)
			}
			if footer.Sessions != summary.Sessions || footer.Messages != summary.Messages || footer.MemoryFiles != summary.MemoryFiles {
				return Summary{}, fmt.Errorf("%w: count mismatch (footer sessions=%d messages=%d memory=%d; actual sessions=%d messages=%d memory=%d)",
					ErrInvalidExport, footer.Sessions, footer.Messages, footer.MemoryFiles,
					summary.Sessions, summary.Messages, summary.MemoryFiles)
			}
			summary.SHA256 = expected
			sawFooter = true
			if h.OnFooter != nil {
				if err := h.OnFooter(footer); err != nil {
					return Summary{}, err
				}
			}
			if errors.Is(err, io.EOF) {
				break
			}
			continue
		}

		_, _ = hasher.Write(line)

		switch envelope.Type {
		case RecordTypeHeader:
			if sawHeader {
				return Summary{}, fmt.Errorf("%w: duplicate %s", ErrInvalidExport, RecordTypeHeader)
			}
			var header HeaderRecord
			if err := json.Unmarshal(line, &header); err != nil {
				return Summary{}, fmt.Errorf("%w: parse header: %v", ErrInvalidExport, err)
			}
			if header.FormatVersion != FormatVersion {
				return Summary{}, fmt.Errorf("%w: unsupported format_version %d", ErrInvalidExport, header.FormatVersion)
			}
			sawHeader = true
			if h.OnHeader != nil {
				if err := h.OnHeader(header); err != nil {
					return Summary{}, err
				}
			}
		case RecordTypeSession:
			var rec SessionRecord
			if err := json.Unmarshal(line, &rec); err != nil {
				return Summary{}, fmt.Errorf("%w: parse session line %d: %v", ErrInvalidExport, lineNum, err)
			}
			summary.Sessions++
			if h.OnSession != nil {
				if err := h.OnSession(rec); err != nil {
					return Summary{}, err
				}
			}
		case RecordTypeMessage:
			var rec MessageRecord
			if err := json.Unmarshal(line, &rec); err != nil {
				return Summary{}, fmt.Errorf("%w: parse message line %d: %v", ErrInvalidExport, lineNum, err)
			}
			summary.Messages++
			if h.OnMessage != nil {
				if err := h.OnMessage(rec); err != nil {
					return Summary{}, err
				}
			}
		case RecordTypeMemoryFile:
			var rec MemoryFileRecord
			if err := json.Unmarshal(line, &rec); err != nil {
				return Summary{}, fmt.Errorf("%w: parse memory_file line %d: %v", ErrInvalidExport, lineNum, err)
			}
			summary.MemoryFiles++
			if h.OnMemoryFile != nil {
				if err := h.OnMemoryFile(rec); err != nil {
					return Summary{}, err
				}
			}
		default:
			return Summary{}, fmt.Errorf("%w: unknown record type %q on line %d", ErrInvalidExport, envelope.Type, lineNum)
		}

		if errors.Is(err, io.EOF) {
			break
		}
	}

	if !sawHeader || !sawFooter {
		return Summary{}, fmt.Errorf("%w: incomplete export stream (header=%v footer=%v)", ErrInvalidExport, sawHeader, sawFooter)
	}
	return summary, nil
}

func readBoundedLine(br *bufio.Reader, maxBytes int) ([]byte, error) {
	var line []byte
	for {
		chunk, err := br.ReadSlice('\n')
		line = append(line, chunk...)
		if len(line) > maxBytes {
			return nil, fmt.Errorf("record exceeds %d-byte limit", maxBytes)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return line, err
	}
}

const (
	// sessionBatchQuery walks sessions' primary-key B-tree with zero temporary sort.
	sessionBatchQuery = `
		SELECT id, COALESCE(title, ''), status, created_at, updated_at
		FROM sessions
		WHERE kind = 'chat' AND deletion_state = 'active' AND id > ?
		ORDER BY id ASC
		LIMIT ?
	`
	// sessionMessagesQuery walks messages' UNIQUE(session_id, sequence) index
	// directly with zero temporary B-tree sort, keeping SQLite temp_store=MEMORY
	// usage O(1) even for arbitrarily large conversation histories.
	sessionMessagesQuery = `
		SELECT id, session_id, role, content, content_type, sequence, created_at
		FROM messages
		WHERE session_id = ?
		  AND role IN ('user', 'assistant')
		  AND content_type IN ('text', 'markdown')
		ORDER BY sequence ASC
	`
)

func appliedSchemaVersionTx(ctx context.Context, tx *sql.Tx) (string, error) {
	var exists int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`,
	).Scan(&exists); err != nil {
		return "", fmt.Errorf("inspect schema_migrations: %w", err)
	}
	if exists == 0 {
		return "", nil
	}
	var latest sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT version FROM schema_migrations WHERE version IS NOT NULL ORDER BY version DESC LIMIT 1`,
	).Scan(&latest)
	if errors.Is(err, sql.ErrNoRows) || !latest.Valid {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read applied schema version: %w", err)
	}
	version := latest.String
	if sep := strings.IndexByte(version, '_'); sep >= 0 {
		version = version[:sep]
	}
	return version, nil
}

func verifyExportableSessionTx(ctx context.Context, tx *sql.Tx, sessionID string) error {
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM sessions
		WHERE id = ? AND kind = 'chat' AND deletion_state = 'active'
	`, sessionID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %s", ErrSessionNotFound, sessionID)
	}
	if err != nil {
		return fmt.Errorf("lookup session %s: %w", sessionID, err)
	}
	return nil
}

// streamSessionsAndMessagesTx streams sessions in bounded keyset batches
// ordered by primary key and streams each session's messages through the
// (session_id, sequence) index, all inside one read transaction.
func streamSessionsAndMessagesTx(ctx context.Context, tx *sql.Tx, sessionID string, emit func(any) error) (int64, int64, error) {
	if sessionID != "" {
		var rec SessionRecord
		rec.Type = RecordTypeSession
		err := tx.QueryRowContext(ctx, `
			SELECT id, COALESCE(title, ''), status, created_at, updated_at
			FROM sessions
			WHERE id = ? AND kind = 'chat' AND deletion_state = 'active'
		`, sessionID).Scan(&rec.ID, &rec.Title, &rec.Status, &rec.CreatedAt, &rec.UpdatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, fmt.Errorf("%w: %s", ErrSessionNotFound, sessionID)
		}
		if err != nil {
			return 0, 0, fmt.Errorf("query session %s: %w", sessionID, err)
		}
		if err := emit(rec); err != nil {
			return 0, 0, fmt.Errorf("write session %s: %w", rec.ID, err)
		}
		msgs, err := streamMessagesForSessionTx(ctx, tx, rec.ID, emit)
		return 1, msgs, err
	}

	var (
		totalSessions int64
		totalMessages int64
		afterID       string
	)
	for {
		if err := ctx.Err(); err != nil {
			return totalSessions, totalMessages, err
		}
		batch, err := readSessionBatchTx(ctx, tx, afterID, sessionBatchSize)
		if err != nil {
			return totalSessions, totalMessages, err
		}
		if len(batch) == 0 {
			break
		}
		for _, rec := range batch {
			if err := ctx.Err(); err != nil {
				return totalSessions, totalMessages, err
			}
			if err := emit(rec); err != nil {
				return totalSessions, totalMessages, fmt.Errorf("write session %s: %w", rec.ID, err)
			}
			totalSessions++

			msgs, err := streamMessagesForSessionTx(ctx, tx, rec.ID, emit)
			if err != nil {
				return totalSessions, totalMessages, err
			}
			totalMessages += msgs
		}
		afterID = batch[len(batch)-1].ID
		if len(batch) < sessionBatchSize {
			break
		}
	}
	return totalSessions, totalMessages, nil
}

func readSessionBatchTx(ctx context.Context, tx *sql.Tx, afterID string, limit int) ([]SessionRecord, error) {
	rows, err := tx.QueryContext(ctx, sessionBatchQuery, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("query sessions for export: %w", err)
	}
	defer func() { _ = rows.Close() }()

	batch := make([]SessionRecord, 0, min(limit, 64))
	for rows.Next() {
		rec := SessionRecord{Type: RecordTypeSession}
		if err := rows.Scan(&rec.ID, &rec.Title, &rec.Status, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		batch = append(batch, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}
	return batch, nil
}

func streamMessagesForSessionTx(ctx context.Context, tx *sql.Tx, sessionID string, emit func(any) error) (int64, error) {
	rows, err := tx.QueryContext(ctx, sessionMessagesQuery, sessionID)
	if err != nil {
		return 0, fmt.Errorf("query messages for session %s: %w", sessionID, err)
	}
	defer func() { _ = rows.Close() }()

	var count int64
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return count, err
		}
		rec := MessageRecord{Type: RecordTypeMessage}
		if err := rows.Scan(&rec.ID, &rec.SessionID, &rec.Role, &rec.Content, &rec.ContentType, &rec.Sequence, &rec.CreatedAt); err != nil {
			return count, fmt.Errorf("scan message: %w", err)
		}
		if err := emit(rec); err != nil {
			return count, fmt.Errorf("write message %s: %w", rec.ID, err)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return count, fmt.Errorf("iterate messages for session %s: %w", sessionID, err)
	}
	return count, nil
}
