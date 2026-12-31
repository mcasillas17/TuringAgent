package db

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// Locked numeric budgets from TUR-022 approved design doc (§The
// plaintext→encrypted migration, with numeric budgets).
const (
	DefaultMigrationBatchBudget   = 250 * time.Millisecond
	DefaultMigrationBatchMaxRows  = 1000
	DefaultMigrationBatchMaxBytes = 4 * 1024 * 1024
	MinAdaptiveBatchRows          = 16

	migrationProgressTable = "_migration_progress"
	migrationMetaTable     = "_migration_meta"
)

// MigrationDirection selects which file-level encryption transition runs.
type MigrationDirection string

const (
	MigrationDirectionEncrypt   MigrationDirection = "encrypt"
	MigrationDirectionRotateDEK MigrationDirection = "rotate_dek"
	MigrationDirectionRollback  MigrationDirection = "rollback"
)

var (
	// ErrPredecessorAlreadyPresent refuses starting a new encryption attempt
	// when a bare data/turing.db.pre-encryption exists without an in-flight
	// swap-intent marker (TUR-022 rollback safety invariant).
	ErrPredecessorAlreadyPresent = errors.New("anomalous bare .pre-encryption predecessor exists without an in-flight swap-intent marker")
	// ErrMigrationCancelled reports user-initiated cancellation before finalize.
	ErrMigrationCancelled = errors.New("encryption migration cancelled")
)

// FinalizeFaultStage names every crash/fault-injection boundary inside the
// marker-guarded finalize sequence (TUR-022 gate G4).
type FinalizeFaultStage string

const (
	FaultAfterMarkerWrite        FinalizeFaultStage = "after_marker_write"
	FaultAfterRollbackArchive    FinalizeFaultStage = "after_rollback_archive"
	FaultAfterRename1            FinalizeFaultStage = "after_rename_1"
	FaultAfterRename2            FinalizeFaultStage = "after_rename_2"
	FaultBeforeDirFsync          FinalizeFaultStage = "before_dir_fsync"
	FaultBeforeWrapperCommit     FinalizeFaultStage = "before_wrapper_commit"
	FaultBeforeMarkerRemove      FinalizeFaultStage = "before_marker_remove"
	FaultBeforeStagingSwapFinish FinalizeFaultStage = "before_staging_swap_finish"
)

// MigrationProgressSnapshot reports live content-free progress for status UI.
type MigrationProgressSnapshot struct {
	Direction        MigrationDirection
	CurrentTable     string
	TablesCompleted  int
	TablesTotal      int
	RowsCopied       int64
	BatchesCompleted int64
	AdaptiveHalvings int64
	MaxBatchDuration time.Duration
	ResumedFromStage bool
}

// EncryptionMigrationOptions configures a staged plaintext↔encrypted migration
// or DEK rotation.
type EncryptionMigrationOptions struct {
	Direction MigrationDirection
	DBPath    string
	// SourceKey is nil for Encrypt, required for RotateDEK and Rollback.
	SourceKey *dbkey.Key
	// TargetKey is required for Encrypt and RotateDEK, nil for Rollback.
	TargetKey *dbkey.Key
	// TargetWrapper, when non-nil, is staged at data/keys/turing.db.dek.next
	// and committed atomically inside the swap-intent finalize.
	TargetWrapper *dbkey.Envelope
	// IntegrationKeyHex, when non-empty, enforces TUR-022 key-domain separation.
	IntegrationKeyHex string

	// Numeric budgets (defaults applied when <= 0).
	BatchBudget   time.Duration
	BatchMaxRows  int
	BatchMaxBytes int

	// Optional callbacks / fault-injection hooks (nil in production).
	OnProgress        func(MigrationProgressSnapshot)
	BatchHook         func(batchIndex int64, tableName string, rowsInBatch int) error
	FinalizeFaultHook func(stage FinalizeFaultStage) error
}

// EncryptionMigrationResult summarizes a completed staged migration or rotation.
type EncryptionMigrationResult struct {
	AttemptID        string
	Direction        MigrationDirection
	TablesCopied     int
	RowsCopied       int64
	BatchesCompleted int64
	AdaptiveHalvings int64
	MaxBatchDuration time.Duration
	ResumedFromStage bool
	PredecessorPath  string
	ArchivedPrevPath string
	Duration         time.Duration
}

// SwapIntentMarker is the durable, fsynced finalize journal stored at
// data/turing.db.swap-intent so crash recovery completes forward deterministically.
type SwapIntentMarker struct {
	AttemptID             string             `json:"attempt_id"`
	Direction             MigrationDirection `json:"direction"`
	DBPath                string             `json:"db_path"`
	StagingPath           string             `json:"staging_path"`
	PredecessorPath       string             `json:"predecessor_path"`
	SupersededArchivePath string             `json:"superseded_archive_path,omitempty"`
	OldEncryptedAsidePath string             `json:"old_encrypted_aside_path,omitempty"`
	WrapperNextPath       string             `json:"wrapper_next_path,omitempty"`
	DestroyWrapper        bool               `json:"destroy_wrapper,omitempty"`
	CreatedAt             string             `json:"created_at"`
}

func SwapIntentPath(dbPath string) string {
	return dbPath + ".swap-intent"
}

func EncryptionStagingPath(dbPath string) string {
	return dbPath + ".enc-staging"
}

func RollbackStagingPath(dbPath string) string {
	return dbPath + ".dec-staging"
}

func PredecessorPath(dbPath string) string {
	return dbPath + ".pre-encryption"
}

// RunEncryptionMigration executes a bounded, resumable, cancellable staged
// database migration (encrypt, rotate_dek, or rollback) with adaptive batch
// sizing, full pre-swap integrity + FTS5 verification, and order-checked
// marker-guarded finalization.
func RunEncryptionMigration(ctx context.Context, opts EncryptionMigrationOptions) (EncryptionMigrationResult, error) {
	started := time.Now()
	if strings.TrimSpace(opts.DBPath) == "" {
		return EncryptionMigrationResult{}, errors.New("database path is required")
	}
	if opts.BatchBudget <= 0 {
		opts.BatchBudget = DefaultMigrationBatchBudget
	}
	if opts.BatchMaxRows <= 0 {
		opts.BatchMaxRows = DefaultMigrationBatchMaxRows
	}
	if opts.BatchMaxBytes <= 0 {
		opts.BatchMaxBytes = DefaultMigrationBatchMaxBytes
	}

	switch opts.Direction {
	case MigrationDirectionEncrypt:
		if opts.SourceKey != nil {
			return EncryptionMigrationResult{}, errors.New("encrypt migration requires plaintext source (nil SourceKey)")
		}
		if opts.TargetKey == nil || !opts.TargetKey.Valid() {
			return EncryptionMigrationResult{}, dbkey.ErrInvalidKey
		}
	case MigrationDirectionRotateDEK:
		if opts.SourceKey == nil || !opts.SourceKey.Valid() || opts.TargetKey == nil || !opts.TargetKey.Valid() {
			return EncryptionMigrationResult{}, dbkey.ErrInvalidKey
		}
	case MigrationDirectionRollback:
		if opts.SourceKey == nil || !opts.SourceKey.Valid() {
			return EncryptionMigrationResult{}, dbkey.ErrInvalidKey
		}
		if opts.TargetKey != nil {
			return EncryptionMigrationResult{}, errors.New("rollback migration requires plaintext target (nil TargetKey)")
		}
	default:
		return EncryptionMigrationResult{}, fmt.Errorf("unsupported migration direction %q", opts.Direction)
	}

	if opts.IntegrationKeyHex != "" && opts.TargetKey != nil && opts.TargetKey.EqualsCredentialKeyHex(opts.IntegrationKeyHex) {
		return EncryptionMigrationResult{}, dbkey.ErrKeyDomainCollision
	}

	// If a swap-intent marker is already present from an interrupted finalize,
	// complete it forward first (order-checked, never restarting from zero).
	markerPath := SwapIntentPath(opts.DBPath)
	if _, err := os.Lstat(markerPath); err == nil {
		res, recErr := RecoverPendingSwapIntent(opts.DBPath, opts.FinalizeFaultHook)
		if recErr != nil {
			return EncryptionMigrationResult{}, recErr
		}
		return EncryptionMigrationResult{
			AttemptID:        res.AttemptID,
			Direction:        res.Direction,
			PredecessorPath:  res.PredecessorPath,
			ArchivedPrevPath: res.SupersededArchivePath,
			Duration:         time.Since(started),
		}, nil
	}

	// Belt-and-suspenders fail-closed rule (§Rollback): refuse starting a new
	// encryption attempt if a bare data/turing.db.pre-encryption exists with no
	// in-flight marker.
	predecessorPath := PredecessorPath(opts.DBPath)
	if opts.Direction == MigrationDirectionEncrypt {
		if _, err := os.Lstat(predecessorPath); err == nil {
			return EncryptionMigrationResult{}, fmt.Errorf("%w: %s", ErrPredecessorAlreadyPresent, filepath.Base(predecessorPath))
		} else if !errors.Is(err, os.ErrNotExist) {
			return EncryptionMigrationResult{}, fmt.Errorf("inspect predecessor path: %w", err)
		}
	}

	stagingPath := EncryptionStagingPath(opts.DBPath)
	if opts.Direction == MigrationDirectionRollback {
		stagingPath = RollbackStagingPath(opts.DBPath)
	}
	resumedFromStage := false
	if _, err := os.Lstat(stagingPath); err == nil {
		resumedFromStage = true
	}

	// Open source database strictly read-only so cancellation or crash before
	// finalize never alters the authoritative database.
	srcDB, err := OpenReadOnlyWithKey(opts.DBPath, opts.SourceKey)
	if err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("open source database: %w", err)
	}
	defer func() { _ = srcDB.Close() }()

	schema, err := inspectSourceSchema(ctx, srcDB)
	if err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("inspect source schema: %w", err)
	}
	sourceFP, err := computeSourceSnapshotFingerprint(ctx, opts.DBPath, srcDB, schema)
	if err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("fingerprint source snapshot: %w", err)
	}
	targetKeyFP := "plaintext"
	if opts.TargetKey != nil {
		targetKeyFP = opts.TargetKey.Fingerprint()
	}

	// Open (or create/resume) staging database. Validate that an existing
	// staging file matches (direction, targetKeyFP, sourceFP); if it was left
	// behind under a different DEK or after source DB writes, discard it and
	// start cleanly so stale data can never be swapped in (TUR-022 finding #6).
	dstDB, err := OpenWithOptions(stagingPath, OpenOptions{
		Key:               opts.TargetKey,
		Create:            true,
		JournalMode:       "WAL",
		IntegrationKeyHex: opts.IntegrationKeyHex,
	})
	if err != nil && resumedFromStage {
		removeSQLiteFileAndSidecars(stagingPath)
		resumedFromStage = false
		dstDB, err = OpenWithOptions(stagingPath, OpenOptions{
			Key:               opts.TargetKey,
			Create:            true,
			JournalMode:       "WAL",
			IntegrationKeyHex: opts.IntegrationKeyHex,
		})
	}
	if err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("open staging database: %w", err)
	}
	if resumedFromStage {
		matches, metaErr := stagingMetaMatches(ctx, dstDB, opts.Direction, targetKeyFP, sourceFP)
		if metaErr != nil || !matches {
			_ = dstDB.Close()
			removeSQLiteFileAndSidecars(stagingPath)
			resumedFromStage = false
			dstDB, err = OpenWithOptions(stagingPath, OpenOptions{
				Key:               opts.TargetKey,
				Create:            true,
				JournalMode:       "WAL",
				IntegrationKeyHex: opts.IntegrationKeyHex,
			})
			if err != nil {
				return EncryptionMigrationResult{}, fmt.Errorf("recreate staging database: %w", err)
			}
		}
	}

	// Write durable migration sentinel so a restart mid-copy boots back into
	// MIGRATING instead of reopening the source DB writable (TUR-022 G7).
	dataDir := filepath.Dir(opts.DBPath)
	migSentinelPath := dbkey.MigrationSentinelPath(dataDir)
	_ = writeMigrationSentinel(migSentinelPath, opts.Direction)

	dstClosed := false
	closeDst := func() error {
		if dstClosed {
			return nil
		}
		dstClosed = true
		return dstDB.Close()
	}
	defer func() { _ = closeDst() }()

	// Ensure foreign keys are off on staging during raw table copy (restored
	// and checked after all tables are populated).
	if _, err := dstDB.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("disable staging foreign keys: %w", err)
	}

	if err := initializeStagingSchema(ctx, dstDB, schema, opts.Direction, targetKeyFP, sourceFP); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("initialize staging schema: %w", err)
	}

	progress := MigrationProgressSnapshot{
		Direction:        opts.Direction,
		TablesTotal:      len(schema.tables),
		ResumedFromStage: resumedFromStage,
	}
	currentBatchRows := opts.BatchMaxRows
	cleanupStaging := func() {
		_ = closeDst()
		removeSQLiteFileAndSidecars(stagingPath)
		_ = os.Remove(migSentinelPath)
		_ = syncPath(dataDir)
	}

	for tableIdx, tbl := range schema.tables {
		if err := ctx.Err(); err != nil {
			cleanupStaging()
			return EncryptionMigrationResult{}, fmt.Errorf("%w: %v", ErrMigrationCancelled, err)
		}
		progress.CurrentTable = tbl.name
		progress.TablesCompleted = tableIdx

		cursor, err := readTableProgress(ctx, dstDB, tbl.name)
		if err != nil {
			return EncryptionMigrationResult{}, fmt.Errorf("read progress for %s: %w", tbl.name, err)
		}
		if cursor.completed {
			progress.RowsCopied += cursor.rowsCopied
			continue
		}

		for {
			if err := ctx.Err(); err != nil {
				cleanupStaging()
				return EncryptionMigrationResult{}, fmt.Errorf("%w: %v", ErrMigrationCancelled, err)
			}

			batchStart := time.Now()
			rowsInBatch, nextCursor, done, err := copyTableBatch(ctx, srcDB, dstDB, tbl, cursor, currentBatchRows, opts.BatchMaxBytes)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					cleanupStaging()
					return EncryptionMigrationResult{}, fmt.Errorf("%w: %v", ErrMigrationCancelled, err)
				}
				return EncryptionMigrationResult{}, fmt.Errorf("copy table %s: %w", tbl.name, err)
			}
			if opts.BatchHook != nil && rowsInBatch > 0 {
				if hookErr := opts.BatchHook(progress.BatchesCompleted+1, tbl.name, rowsInBatch); hookErr != nil {
					if errors.Is(hookErr, context.Canceled) || errors.Is(hookErr, ErrMigrationCancelled) {
						cleanupStaging()
						return EncryptionMigrationResult{}, fmt.Errorf("%w: %v", ErrMigrationCancelled, hookErr)
					}
					// Non-cancellation fault (e.g. simulated kill -9): leave
					// staging and its durable _migration_progress intact so
					// the next call resumes with <= 1 batch re-copied!
					return EncryptionMigrationResult{}, hookErr
				}
			}

			batchDur := time.Since(batchStart)
			if batchDur > progress.MaxBatchDuration {
				progress.MaxBatchDuration = batchDur
			}
			if rowsInBatch > 0 {
				progress.BatchesCompleted++
				progress.RowsCopied += int64(rowsInBatch)
				// Adaptive budget controller: halve batch size on budget
				// overrun down to floor MinAdaptiveBatchRows (16).
				if batchDur > opts.BatchBudget && currentBatchRows > MinAdaptiveBatchRows {
					currentBatchRows = max(currentBatchRows/2, MinAdaptiveBatchRows)
					progress.AdaptiveHalvings++
				}
			}
			cursor = nextCursor
			if opts.OnProgress != nil {
				opts.OnProgress(progress)
			}

			// Yield between batches so status/cancellation work is never starved.
			runtime.Gosched()
			if done {
				break
			}
		}
		progress.TablesCompleted = tableIdx + 1
	}

	if err := ctx.Err(); err != nil {
		cleanupStaging()
		return EncryptionMigrationResult{}, fmt.Errorf("%w: %v", ErrMigrationCancelled, err)
	}

	// Finalize schema on staging: drop _migration_progress/_migration_meta,
	// create FTS5 virtual tables + rebuild their indexes, create indexes,
	// triggers, and views. On verification failure, delete invalid staging.
	if err := finalizeStagingSchemaAndVerify(ctx, srcDB, dstDB, schema); err != nil {
		cleanupStaging()
		return EncryptionMigrationResult{}, fmt.Errorf("verify staging database: %w", err)
	}

	// Stage wrapper at data/keys/turing.db.dek.next if provided.
	wrapperNextPath := ""
	if opts.TargetWrapper != nil {
		wrapperNextPath = dbkey.RotationWrapperPath(dataDir)
		if err := dbkey.WriteEnvelopeAtomic(wrapperNextPath, *opts.TargetWrapper); err != nil {
			return EncryptionMigrationResult{}, fmt.Errorf("stage target key wrapper: %w", err)
		}
	}

	// Checkpoint and close both databases before marker-guarded swap.
	if _, err := dstDB.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("checkpoint staging database: %w", err)
	}
	if _, err := dstDB.ExecContext(ctx, `PRAGMA journal_mode = DELETE`); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("finalize staging journal mode: %w", err)
	}
	if err := closeDst(); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("close staging database: %w", err)
	}
	for _, sidecar := range []string{stagingPath + "-wal", stagingPath + "-shm", stagingPath + "-journal"} {
		_ = os.Remove(sidecar)
	}
	if err := syncPath(stagingPath); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("sync staging database: %w", err)
	}
	if err := srcDB.Close(); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("close source database: %w", err)
	}

	// Checkpoint source DB cleanly before swap so no uncommitted WAL frames
	// are stranded on rename.
	if err := checkpointAndCloseForSwap(ctx, opts.DBPath, opts.SourceKey); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("checkpoint source database: %w", err)
	}

	attemptID := ids.New("mig")
	marker := SwapIntentMarker{
		AttemptID:       attemptID,
		Direction:       opts.Direction,
		DBPath:          opts.DBPath,
		StagingPath:     stagingPath,
		PredecessorPath: predecessorPath,
		WrapperNextPath: wrapperNextPath,
		DestroyWrapper:  opts.Direction == MigrationDirectionRollback,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339Nano),
	}
	switch opts.Direction {
	case MigrationDirectionRollback:
		marker.SupersededArchivePath = fmt.Sprintf("%s.superseded-%s", predecessorPath, attemptID)
		marker.OldEncryptedAsidePath = fmt.Sprintf("%s.pre-rollback-%s", opts.DBPath, attemptID)
	case MigrationDirectionRotateDEK:
		marker.OldEncryptedAsidePath = fmt.Sprintf("%s.old-dek-%s", opts.DBPath, attemptID)
	}

	if err := writeSwapIntentMarker(markerPath, marker); err != nil {
		return EncryptionMigrationResult{}, fmt.Errorf("write swap-intent marker: %w", err)
	}
	if opts.FinalizeFaultHook != nil {
		if err := opts.FinalizeFaultHook(FaultAfterMarkerWrite); err != nil {
			return EncryptionMigrationResult{}, err
		}
	}

	if err := executeSwapIntentForward(marker, markerPath, opts.FinalizeFaultHook); err != nil {
		return EncryptionMigrationResult{}, err
	}

	return EncryptionMigrationResult{
		AttemptID:        attemptID,
		Direction:        opts.Direction,
		TablesCopied:     len(schema.tables),
		RowsCopied:       progress.RowsCopied,
		BatchesCompleted: progress.BatchesCompleted,
		AdaptiveHalvings: progress.AdaptiveHalvings,
		MaxBatchDuration: progress.MaxBatchDuration,
		ResumedFromStage: resumedFromStage,
		PredecessorPath:  predecessorPath,
		ArchivedPrevPath: marker.SupersededArchivePath,
		Duration:         time.Since(started),
	}, nil
}

// RecoverPendingSwapIntent inspects data/turing.db.swap-intent and completes
// any interrupted finalize strictly forward using order-checked presence rules.
// Returns (zero, nil) when no marker exists.
func RecoverPendingSwapIntent(dbPath string, faultHook func(FinalizeFaultStage) error) (SwapIntentMarker, error) {
	markerPath := SwapIntentPath(dbPath)
	raw, err := os.ReadFile(markerPath)
	if errors.Is(err, os.ErrNotExist) {
		return SwapIntentMarker{}, nil
	}
	if err != nil {
		return SwapIntentMarker{}, fmt.Errorf("read swap-intent marker: %w", err)
	}
	var marker SwapIntentMarker
	if err := json.Unmarshal(raw, &marker); err != nil {
		return SwapIntentMarker{}, fmt.Errorf("parse swap-intent marker: %w", err)
	}
	if marker.DBPath == "" || marker.StagingPath == "" || marker.AttemptID == "" {
		return SwapIntentMarker{}, errors.New("swap-intent marker is incomplete")
	}
	if err := executeSwapIntentForward(marker, markerPath, faultHook); err != nil {
		return marker, err
	}
	return marker, nil
}

// executeSwapIntentForward executes the marker-guarded finalize steps with
// deterministic order checks so recovery after a crash at ANY boundary
// (marker write, archive, rename 1, rename 2, dir fsync, wrapper commit,
// marker removal) is idempotent and never destroys the predecessor or creates
// an empty database (TUR-022 gate G4).
func executeSwapIntentForward(marker SwapIntentMarker, markerPath string, faultHook func(FinalizeFaultStage) error) error {
	dataDir := filepath.Dir(marker.DBPath)
	exists := func(p string) bool {
		if p == "" {
			return false
		}
		_, err := os.Lstat(p)
		return err == nil
	}

	switch marker.Direction {
	case MigrationDirectionEncrypt:
		// Order-checked rename 1: ONLY rename canonical DB -> .pre-encryption
		// when .pre-encryption is absent and canonical DB still exists.
		// Never run rename 2 blindly while canonical holds plaintext!
		if !exists(marker.PredecessorPath) && exists(marker.DBPath) {
			if err := renameSQLiteFileAndSidecars(marker.DBPath, marker.PredecessorPath); err != nil {
				return fmt.Errorf("rename plaintext predecessor aside: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename1); err != nil {
				return err
			}
		}
		// Order-checked rename 2: move verified encrypted staging into place.
		if exists(marker.StagingPath) {
			if err := renameSQLiteFileAndSidecars(marker.StagingPath, marker.DBPath); err != nil {
				return fmt.Errorf("install encrypted database: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename2); err != nil {
				return err
			}
		}

	case MigrationDirectionRollback:
		// Step 1 under rollback's marker: archive any bare .pre-encryption to
		// its deterministic ULID-named superseded archive so future re-encrypts
		// never misread an older predecessor.
		if marker.SupersededArchivePath != "" && exists(marker.PredecessorPath) && !exists(marker.SupersededArchivePath) {
			if err := renameSQLiteFileAndSidecars(marker.PredecessorPath, marker.SupersededArchivePath); err != nil {
				return fmt.Errorf("archive superseded plaintext predecessor: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRollbackArchive); err != nil {
				return err
			}
		}
		// Move encrypted source aside before installing plaintext staging.
		if marker.OldEncryptedAsidePath != "" && !exists(marker.OldEncryptedAsidePath) && exists(marker.DBPath) && exists(marker.StagingPath) {
			if err := renameSQLiteFileAndSidecars(marker.DBPath, marker.OldEncryptedAsidePath); err != nil {
				return fmt.Errorf("move encrypted database aside for rollback: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename1); err != nil {
				return err
			}
		}
		if exists(marker.StagingPath) {
			if err := renameSQLiteFileAndSidecars(marker.StagingPath, marker.DBPath); err != nil {
				return fmt.Errorf("install rolled-back plaintext database: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename2); err != nil {
				return err
			}
		}
		if marker.OldEncryptedAsidePath != "" {
			removeSQLiteFileAndSidecars(marker.OldEncryptedAsidePath)
		}

	case MigrationDirectionRotateDEK:
		if marker.OldEncryptedAsidePath != "" && !exists(marker.OldEncryptedAsidePath) && exists(marker.DBPath) && exists(marker.StagingPath) {
			if err := renameSQLiteFileAndSidecars(marker.DBPath, marker.OldEncryptedAsidePath); err != nil {
				return fmt.Errorf("move old-DEK database aside: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename1); err != nil {
				return err
			}
		}
		if exists(marker.StagingPath) {
			if err := renameSQLiteFileAndSidecars(marker.StagingPath, marker.DBPath); err != nil {
				return fmt.Errorf("install rotated-DEK database: %w", err)
			}
		}
		if faultHook != nil {
			if err := faultHook(FaultAfterRename2); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown swap-intent direction %q", marker.Direction)
	}

	if faultHook != nil {
		if err := faultHook(FaultBeforeDirFsync); err != nil {
			return err
		}
	}
	if err := syncPath(dataDir); err != nil {
		return fmt.Errorf("sync data directory: %w", err)
	}

	if faultHook != nil {
		if err := faultHook(FaultBeforeWrapperCommit); err != nil {
			return err
		}
	}
	if marker.DestroyWrapper {
		if _, err := dbkey.DestroyManagedWrappers(dataDir); err != nil {
			return fmt.Errorf("destroy key wrappers after rollback: %w", err)
		}
	} else if marker.WrapperNextPath != "" && exists(marker.WrapperNextPath) {
		if err := dbkey.CommitRotationWrapper(dataDir); err != nil {
			return fmt.Errorf("commit key wrapper: %w", err)
		}
	}

	if marker.Direction == MigrationDirectionRotateDEK && marker.OldEncryptedAsidePath != "" {
		removeSQLiteFileAndSidecars(marker.OldEncryptedAsidePath)
	}

	if faultHook != nil {
		if err := faultHook(FaultBeforeMarkerRemove); err != nil {
			return err
		}
	}
	if err := os.Remove(markerPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove swap-intent marker: %w", err)
	}
	_ = os.Remove(dbkey.MigrationSentinelPath(dataDir))
	return syncPath(dataDir)
}

// PromotePredecessorForKeyLoss implements the explicit last-resort key-loss
// recovery action: renames the unreadable encrypted database aside (NEVER
// deleting it) and promotes data/turing.db.pre-encryption back into place.
func PromotePredecessorForKeyLoss(ctx context.Context, dbPath, skillsRoot string) (archivedUnreadable string, err error) {
	predecessor := PredecessorPath(dbPath)
	if _, statErr := os.Lstat(predecessor); statErr != nil {
		return "", fmt.Errorf("retained plaintext predecessor %s is not present: %w", filepath.Base(predecessor), statErr)
	}
	plain, plainErr := FileHeaderIsPlaintextSQLite(predecessor)
	if plainErr != nil || !plain {
		return "", errors.New("predecessor file is not a readable plaintext SQLite database")
	}

	// Verify predecessor integrity read-only before touching the canonical path.
	roDB, err := OpenReadOnly(predecessor)
	if err != nil {
		return "", fmt.Errorf("open predecessor read-only: %w", err)
	}
	_, invErr := VerifyDatabaseInvariants(ctx, roDB)
	_ = roDB.Close()
	if invErr != nil {
		return "", fmt.Errorf("predecessor failed integrity verification: %w", invErr)
	}

	archivedUnreadable, err = archiveUnreadableDatabaseAside(dbPath)
	if err != nil {
		return "", err
	}
	if err := renameSQLiteFileAndSidecars(predecessor, dbPath); err != nil {
		return archivedUnreadable, fmt.Errorf("promote plaintext predecessor: %w", err)
	}
	if err := syncPath(filepath.Dir(dbPath)); err != nil {
		return archivedUnreadable, err
	}

	// Ensure schema is current on promoted predecessor.
	promotedDB, err := Open(dbPath)
	if err != nil {
		return archivedUnreadable, err
	}
	defer func() { _ = promotedDB.Close() }()
	if err := ApplyMigrationsWithSkillsRoot(ctx, promotedDB, skillsRoot); err != nil {
		return archivedUnreadable, err
	}
	return archivedUnreadable, nil
}

// CreateFreshDatabaseForKeyLoss implements the explicit, non-default key-loss
// action: renames the unreadable encrypted database aside (NEVER deleting it)
// and initializes a fresh database at dbPath.
func CreateFreshDatabaseForKeyLoss(ctx context.Context, dbPath, skillsRoot string) (archivedUnreadable string, err error) {
	archivedUnreadable, err = archiveUnreadableDatabaseAside(dbPath)
	if err != nil {
		return "", err
	}
	// If a legacy .pre-encryption predecessor remains on disk, archive it to a
	// superseded name so re-enabling encryption on the fresh DB is not blocked
	// by ErrPredecessorAlreadyPresent.
	predPath := PredecessorPath(dbPath)
	if _, statErr := os.Lstat(predPath); statErr == nil {
		suffix, randErr := randomHex(4)
		if randErr != nil {
			return archivedUnreadable, randErr
		}
		superseded := fmt.Sprintf("%s.superseded-keyloss-%s-%s", predPath, time.Now().UTC().Format("20060102T150405Z"), suffix)
		if mvErr := renameSQLiteFileAndSidecars(predPath, superseded); mvErr != nil {
			return archivedUnreadable, fmt.Errorf("archive predecessor before fresh database: %w", mvErr)
		}
	}
	freshDB, err := Open(dbPath)
	if err != nil {
		return archivedUnreadable, fmt.Errorf("create fresh database: %w", err)
	}
	defer func() { _ = freshDB.Close() }()
	if err := ApplyMigrationsWithSkillsRoot(ctx, freshDB, skillsRoot); err != nil {
		return archivedUnreadable, fmt.Errorf("migrate fresh database: %w", err)
	}
	return archivedUnreadable, syncPath(filepath.Dir(dbPath))
}

func archiveUnreadableDatabaseAside(dbPath string) (string, error) {
	if _, err := os.Lstat(dbPath); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	suffix, err := randomHex(4)
	if err != nil {
		return "", err
	}
	archived := fmt.Sprintf("%s.unreadable-%s-%s", dbPath, time.Now().UTC().Format("20060102T150405Z"), suffix)
	if err := renameSQLiteFileAndSidecars(dbPath, archived); err != nil {
		return "", fmt.Errorf("archive unreadable database aside: %w", err)
	}
	if err := syncPath(filepath.Dir(dbPath)); err != nil {
		return archived, err
	}
	return archived, nil
}

// --- Schema inspection, staged batch copy, and verification helpers ---

type tableSpec struct {
	name         string
	ddl          string
	columns      []string
	pkColumns    []string
	withoutRowID bool
}

type sourceSchema struct {
	tables        []tableSpec
	virtualTables []string // DDL for FTS5 virtual tables
	virtualNames  []string
	indexes       []string
	triggers      []string
	views         []string
}

func inspectSourceSchema(ctx context.Context, srcDB *DB) (sourceSchema, error) {
	var schema sourceSchema
	rows, err := srcDB.QueryContext(ctx, `
		SELECT type, name, sql
		FROM sqlite_master
		WHERE sql IS NOT NULL
		  AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
		  AND name NOT IN (?, ?)
		ORDER BY type, name
	`, migrationProgressTable, migrationMetaTable)
	if err != nil {
		return sourceSchema{}, err
	}
	type rawObj struct {
		objType, name, ddl string
	}
	var objs []rawObj
	for rows.Next() {
		var o rawObj
		if err := rows.Scan(&o.objType, &o.name, &o.ddl); err != nil {
			_ = rows.Close()
			return sourceSchema{}, err
		}
		objs = append(objs, o)
	}
	if err := rows.Close(); err != nil {
		return sourceSchema{}, err
	}
	if err := rows.Err(); err != nil {
		return sourceSchema{}, err
	}

	virtualNamesSet := make(map[string]struct{})
	for _, o := range objs {
		if o.objType == "table" && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(o.ddl)), "CREATE VIRTUAL TABLE") {
			virtualNamesSet[o.name] = struct{}{}
			schema.virtualNames = append(schema.virtualNames, o.name)
			schema.virtualTables = append(schema.virtualTables, o.ddl)
		}
	}

	isShadowTable := func(name string) bool {
		for vt := range virtualNamesSet {
			if strings.HasPrefix(name, vt+"_") {
				return true
			}
		}
		return false
	}

	for _, o := range objs {
		switch o.objType {
		case "table":
			if _, isVT := virtualNamesSet[o.name]; isVT || isShadowTable(o.name) {
				continue
			}
			cols, pkCols, withoutRowID, err := inspectTableColumns(ctx, srcDB, o.name, o.ddl)
			if err != nil {
				return sourceSchema{}, err
			}
			schema.tables = append(schema.tables, tableSpec{
				name:         o.name,
				ddl:          o.ddl,
				columns:      cols,
				pkColumns:    pkCols,
				withoutRowID: withoutRowID,
			})
		case "index":
			schema.indexes = append(schema.indexes, o.ddl)
		case "trigger":
			schema.triggers = append(schema.triggers, o.ddl)
		case "view":
			schema.views = append(schema.views, o.ddl)
		}
	}
	sort.Slice(schema.tables, func(i, j int) bool { return schema.tables[i].name < schema.tables[j].name })
	return schema, nil
}

func inspectTableColumns(ctx context.Context, srcDB *DB, tableName, ddl string) ([]string, []string, bool, error) {
	rows, err := srcDB.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info(%s)`, quoteSQLiteIdent(tableName)))
	if err != nil {
		return nil, nil, false, err
	}
	defer func() { _ = rows.Close() }()
	type pkCol struct {
		order int
		name  string
	}
	var cols []string
	var pks []pkCol
	for rows.Next() {
		var (
			cid      int
			name     string
			colType  string
			notNull  int
			defValue sql.NullString
			pkOrder  int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defValue, &pkOrder); err != nil {
			return nil, nil, false, err
		}
		cols = append(cols, name)
		if pkOrder > 0 {
			pks = append(pks, pkCol{order: pkOrder, name: name})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, false, err
	}
	sort.Slice(pks, func(i, j int) bool { return pks[i].order < pks[j].order })
	pkNames := make([]string, len(pks))
	for i, pk := range pks {
		pkNames[i] = pk.name
	}
	withoutRowID := strings.Contains(strings.ToUpper(ddl), "WITHOUT ROWID")
	return cols, pkNames, withoutRowID, nil
}

func initializeStagingSchema(ctx context.Context, dstDB *DB, schema sourceSchema, dir MigrationDirection, targetKeyFP, sourceFP string) error {
	tx, err := dstDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS "`+migrationMetaTable+`" (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			direction TEXT NOT NULL,
			target_key_fp TEXT NOT NULL,
			source_fp TEXT NOT NULL
		)
	`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO "`+migrationMetaTable+`" (id, direction, target_key_fp, source_fp)
		VALUES (1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			direction = excluded.direction,
			target_key_fp = excluded.target_key_fp,
			source_fp = excluded.source_fp
	`, string(dir), targetKeyFP, sourceFP); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS "`+migrationProgressTable+`" (
			table_name TEXT PRIMARY KEY,
			last_rowid INTEGER NOT NULL DEFAULT 0,
			rows_copied INTEGER NOT NULL DEFAULT 0,
			completed INTEGER NOT NULL DEFAULT 0
		)
	`); err != nil {
		return err
	}
	for _, tbl := range schema.tables {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, tbl.name).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			if _, err := tx.ExecContext(ctx, tbl.ddl); err != nil {
				return fmt.Errorf("create staging table %s: %w", tbl.name, err)
			}
		}
	}
	return tx.Commit()
}

func stagingMetaMatches(ctx context.Context, dstDB *DB, dir MigrationDirection, targetKeyFP, sourceFP string) (bool, error) {
	exists, err := tableExists(ctx, dstDB, migrationMetaTable)
	if err != nil || !exists {
		return false, err
	}
	var gotDir, gotKeyFP, gotSourceFP string
	err = dstDB.QueryRowContext(ctx, `
		SELECT direction, target_key_fp, source_fp FROM "`+migrationMetaTable+`" WHERE id = 1
	`).Scan(&gotDir, &gotKeyFP, &gotSourceFP)
	if err != nil {
		return false, err
	}
	return gotDir == string(dir) && gotKeyFP == targetKeyFP && gotSourceFP == sourceFP, nil
}

// computeSourceSnapshotFingerprint hashes file size/mtime (main + WAL) and
// SQLite change_counter / per-table counts so any source write between an
// interrupted migration and a retry invalidates stale staging deterministically.
func computeSourceSnapshotFingerprint(ctx context.Context, dbPath string, srcDB *DB, schema sourceSchema) (string, error) {
	var b strings.Builder
	for _, p := range []string{dbPath, dbPath + "-wal"} {
		if info, err := os.Lstat(p); err == nil {
			_, _ = fmt.Fprintf(&b, "%s:%d:%d;", filepath.Base(p), info.Size(), info.ModTime().UnixNano())
		}
	}
	var schemaVer int64
	if err := srcDB.QueryRowContext(ctx, `PRAGMA schema_version`).Scan(&schemaVer); err == nil {
		_, _ = fmt.Fprintf(&b, "sv:%d;", schemaVer)
	}
	for _, tbl := range schema.tables {
		var c int64
		if err := srcDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+quoteSQLiteIdent(tbl.name)).Scan(&c); err == nil {
			_, _ = fmt.Fprintf(&b, "%s=%d;", tbl.name, c)
		}
	}
	return MigrationChecksum([]byte(b.String())), nil
}

func writeMigrationSentinel(path string, dir MigrationDirection) error {
	payload, err := json.Marshal(map[string]string{
		"direction":  string(dir),
		"started_at": time.Now().UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	dirPath := filepath.Dir(path)
	tmp, err := os.CreateTemp(dirPath, ".migrating-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	ok = true
	return syncPath(dirPath)
}

type tableProgressCursor struct {
	lastRowID  int64
	rowsCopied int64
	completed  bool
}

func readTableProgress(ctx context.Context, dstDB *DB, tableName string) (tableProgressCursor, error) {
	var c tableProgressCursor
	var completed int
	err := dstDB.QueryRowContext(ctx, `
		SELECT last_rowid, rows_copied, completed
		FROM "`+migrationProgressTable+`"
		WHERE table_name = ?
	`, tableName).Scan(&c.lastRowID, &c.rowsCopied, &completed)
	if errors.Is(err, sql.ErrNoRows) {
		return tableProgressCursor{}, nil
	}
	if err != nil {
		return tableProgressCursor{}, err
	}
	c.completed = completed != 0
	return c, nil
}

func copyTableBatch(
	ctx context.Context,
	srcDB *DB,
	dstDB *DB,
	tbl tableSpec,
	cursor tableProgressCursor,
	maxRows int,
	maxBytes int,
) (int, tableProgressCursor, bool, error) {
	if maxRows < 1 {
		maxRows = MinAdaptiveBatchRows
	}
	colList := joinQuotedIdents(tbl.columns)
	var selectSQL string
	var selectArgs []any
	if tbl.withoutRowID {
		orderBy := joinQuotedIdents(tbl.pkColumns)
		if orderBy == "" {
			orderBy = colList
		}
		selectSQL = fmt.Sprintf(`SELECT %s FROM %s ORDER BY %s LIMIT ? OFFSET ?`,
			colList, quoteSQLiteIdent(tbl.name), orderBy)
		selectArgs = []any{maxRows, cursor.rowsCopied}
	} else {
		selectSQL = fmt.Sprintf(`SELECT _rowid_, %s FROM %s WHERE _rowid_ > ? ORDER BY _rowid_ ASC LIMIT ?`,
			colList, quoteSQLiteIdent(tbl.name))
		selectArgs = []any{cursor.lastRowID, maxRows}
	}

	rows, err := srcDB.QueryContext(ctx, selectSQL, selectArgs...)
	if err != nil {
		return 0, cursor, false, err
	}

	type fetchedRow struct {
		rowID  int64
		values []any
		bytes  int
	}
	var batch []fetchedRow
	totalBytes := 0
	fetchedTotal := 0
	hitByteCeiling := false

	for rows.Next() {
		fetchedTotal++
		if tbl.withoutRowID {
			vals := make([]any, len(tbl.columns))
			ptrs := make([]any, len(tbl.columns))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close()
				return 0, cursor, false, err
			}
			rowBytes := estimateRowBytes(vals)
			if len(batch) > 0 && totalBytes+rowBytes > maxBytes {
				hitByteCeiling = true
				break
			}
			batch = append(batch, fetchedRow{values: cloneScanValues(vals), bytes: rowBytes})
			totalBytes += rowBytes
		} else {
			var rid int64
			vals := make([]any, len(tbl.columns))
			ptrs := make([]any, len(tbl.columns)+1)
			ptrs[0] = &rid
			for i := range vals {
				ptrs[i+1] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close()
				return 0, cursor, false, err
			}
			rowBytes := estimateRowBytes(vals)
			if len(batch) > 0 && totalBytes+rowBytes > maxBytes {
				hitByteCeiling = true
				break
			}
			batch = append(batch, fetchedRow{rowID: rid, values: cloneScanValues(vals), bytes: rowBytes})
			totalBytes += rowBytes
		}
	}
	closeErr := rows.Close()
	if err := rows.Err(); err != nil {
		return 0, cursor, false, err
	}
	if closeErr != nil {
		return 0, cursor, false, closeErr
	}

	done := !hitByteCeiling && fetchedTotal < maxRows

	tx, err := dstDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, cursor, false, err
	}
	defer func() { _ = tx.Rollback() }()

	next := cursor
	if len(batch) > 0 {
		var insertSQL string
		if tbl.withoutRowID {
			placeholders := strings.Repeat("?,", len(tbl.columns))
			placeholders = placeholders[:len(placeholders)-1]
			insertSQL = fmt.Sprintf(`INSERT OR REPLACE INTO %s (%s) VALUES (%s)`,
				quoteSQLiteIdent(tbl.name), colList, placeholders)
		} else {
			placeholders := strings.Repeat("?,", len(tbl.columns)+1)
			placeholders = placeholders[:len(placeholders)-1]
			insertSQL = fmt.Sprintf(`INSERT OR REPLACE INTO %s (_rowid_, %s) VALUES (%s)`,
				quoteSQLiteIdent(tbl.name), colList, placeholders)
		}
		stmt, err := tx.PrepareContext(ctx, insertSQL)
		if err != nil {
			return 0, cursor, false, err
		}
		for _, r := range batch {
			if tbl.withoutRowID {
				if _, err := stmt.ExecContext(ctx, r.values...); err != nil {
					_ = stmt.Close()
					return 0, cursor, false, err
				}
			} else {
				args := make([]any, len(r.values)+1)
				args[0] = r.rowID
				copy(args[1:], r.values)
				if _, err := stmt.ExecContext(ctx, args...); err != nil {
					_ = stmt.Close()
					return 0, cursor, false, err
				}
				next.lastRowID = r.rowID
			}
		}
		if err := stmt.Close(); err != nil {
			return 0, cursor, false, err
		}
		next.rowsCopied += int64(len(batch))
	}

	completedFlag := 0
	if done {
		completedFlag = 1
		next.completed = true
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO "`+migrationProgressTable+`" (table_name, last_rowid, rows_copied, completed)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(table_name) DO UPDATE SET
			last_rowid = excluded.last_rowid,
			rows_copied = excluded.rows_copied,
			completed = excluded.completed
	`, tbl.name, next.lastRowID, next.rowsCopied, completedFlag); err != nil {
		return 0, cursor, false, err
	}
	if err := tx.Commit(); err != nil {
		return 0, cursor, false, err
	}
	return len(batch), next, done, nil
}

func finalizeStagingSchemaAndVerify(ctx context.Context, srcDB, dstDB *DB, schema sourceSchema) error {
	tx, err := dstDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS "`+migrationProgressTable+`"`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS "`+migrationMetaTable+`"`); err != nil {
		return err
	}
	for i, ddl := range schema.virtualTables {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, schema.virtualNames[i]).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			if _, err := tx.ExecContext(ctx, ddl); err != nil {
				return fmt.Errorf("create virtual table %s: %w", schema.virtualNames[i], err)
			}
		}
	}
	for _, vt := range schema.virtualNames {
		q := quoteSQLiteIdent(vt)
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s(%s) VALUES ('rebuild')`, q, q)); err != nil {
			return fmt.Errorf("rebuild FTS5 virtual table %s: %w", vt, err)
		}
	}
	for _, ddl := range schema.indexes {
		if _, err := tx.ExecContext(ctx, makeCreateIfNotExists(ddl)); err != nil {
			return fmt.Errorf("create staging index: %w", err)
		}
	}
	for _, ddl := range schema.views {
		if _, err := tx.ExecContext(ctx, makeCreateIfNotExists(ddl)); err != nil {
			return fmt.Errorf("create staging view: %w", err)
		}
	}
	for _, ddl := range schema.triggers {
		if _, err := tx.ExecContext(ctx, makeCreateIfNotExists(ddl)); err != nil {
			return fmt.Errorf("create staging trigger: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	if _, err := dstDB.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		return err
	}

	// 1. Verify exact per-table row count equality.
	for _, tbl := range schema.tables {
		var srcCount, dstCount int64
		q := quoteSQLiteIdent(tbl.name)
		if err := srcDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+q).Scan(&srcCount); err != nil {
			return fmt.Errorf("count source table %s: %w", tbl.name, err)
		}
		if err := dstDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+q).Scan(&dstCount); err != nil {
			return fmt.Errorf("count staging table %s: %w", tbl.name, err)
		}
		if srcCount != dstCount {
			return fmt.Errorf("row count mismatch for %s (source=%d staging=%d)", tbl.name, srcCount, dstCount)
		}
	}

	// 2. Verify full invariants (integrity_check, foreign_key_check,
	// migration checksums, FTS consistency, domain invariants).
	if _, err := VerifyDatabaseInvariants(ctx, dstDB); err != nil {
		return fmt.Errorf("staging invariants failed: %w", err)
	}

	// 3. Verify deep FTS5 integrity.
	if _, err := VerifyFTS5DeepIntegrity(ctx, dstDB); err != nil {
		return fmt.Errorf("staging FTS5 deep integrity failed: %w", err)
	}

	// 4. FTS5 query probe on staging (gate G1/G4).
	if exists, err := tableExists(ctx, dstDB, "messages_fts"); err == nil && exists {
		var dummy int
		if err := dstDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages_fts WHERE messages_fts MATCH 'probe_nonexistent_token_xyz'`).Scan(&dummy); err != nil {
			return fmt.Errorf("staging FTS5 query probe failed: %w", err)
		}
	}
	return nil
}

func checkpointAndCloseForSwap(ctx context.Context, dbPath string, key *dbkey.Key) error {
	handle, err := OpenWithOptions(dbPath, OpenOptions{
		Key:         key,
		Create:      false,
		JournalMode: "WAL",
	})
	if err != nil {
		return err
	}
	_, cpErr := handle.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	_, jmErr := handle.ExecContext(ctx, `PRAGMA journal_mode = DELETE`)
	closeErr := handle.Close()
	if cpErr != nil {
		return cpErr
	}
	if jmErr != nil {
		return jmErr
	}
	return closeErr
}

func writeSwapIntentMarker(path string, marker SwapIntentMarker) error {
	data, err := json.MarshalIndent(marker, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".swap-intent-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return syncPath(dir)
}

func renameSQLiteFileAndSidecars(srcBase, dstBase string) error {
	if err := os.Rename(srcBase, dstBase); err != nil {
		return err
	}
	_ = os.Chmod(dstBase, 0o600)
	for _, ext := range []string{"-wal", "-journal", "-shm"} {
		srcSide := srcBase + ext
		if _, err := os.Lstat(srcSide); err == nil {
			if err := os.Rename(srcSide, dstBase+ext); err != nil {
				return err
			}
			_ = os.Chmod(dstBase+ext, 0o600)
		}
	}
	return nil
}

func removeSQLiteFileAndSidecars(base string) {
	for _, ext := range []string{"", "-wal", "-journal", "-shm"} {
		_ = os.Remove(base + ext)
	}
}

func quoteSQLiteIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func joinQuotedIdents(idents []string) string {
	out := make([]string, len(idents))
	for i, id := range idents {
		out[i] = quoteSQLiteIdent(id)
	}
	return strings.Join(out, ", ")
}

func estimateRowBytes(vals []any) int {
	total := 32
	for _, v := range vals {
		switch x := v.(type) {
		case []byte:
			total += len(x)
		case string:
			total += len(x)
		default:
			total += 16
		}
	}
	return total
}

func cloneScanValues(vals []any) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		if b, ok := v.([]byte); ok {
			out[i] = bytes.Clone(b)
		} else {
			out[i] = v
		}
	}
	return out
}

func makeCreateIfNotExists(ddl string) string {
	upper := strings.ToUpper(strings.TrimSpace(ddl))
	for _, prefix := range []struct{ raw, replacement string }{
		{"CREATE UNIQUE INDEX ", "CREATE UNIQUE INDEX IF NOT EXISTS "},
		{"CREATE INDEX ", "CREATE INDEX IF NOT EXISTS "},
		{"CREATE TRIGGER ", "CREATE TRIGGER IF NOT EXISTS "},
		{"CREATE VIEW ", "CREATE VIEW IF NOT EXISTS "},
	} {
		if strings.HasPrefix(upper, prefix.raw) && !strings.Contains(upper[:min(len(upper), len(prefix.raw)+16)], "IF NOT EXISTS") {
			trimmed := strings.TrimSpace(ddl)
			return prefix.replacement + trimmed[len(prefix.raw):]
		}
	}
	return ddl
}

// DrainReaderCloseHelper keeps io imported cleanly if needed.
var _ = io.EOF
