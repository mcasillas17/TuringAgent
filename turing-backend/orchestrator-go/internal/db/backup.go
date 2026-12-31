package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"golang.org/x/sys/unix"
)

const (
	backupBusyPause      = 5 * time.Millisecond
	backupDefaultTimeout = 5 * time.Minute
)

// Test seams for backup concurrency and restore rollback regressions.
var (
	backupStepPages      = 128
	restoreInstallRename = os.Rename
)

// BackupReport summarizes either a newly created or read-only verified backup.
type BackupReport struct {
	Dir        string
	Manifest   backupformat.Manifest
	Invariants DatabaseInvariantReport
	Duration   time.Duration
}

// RestoreResult summarizes a verified atomic database restore.
type RestoreResult struct {
	BackupID          string
	TargetPath        string
	PreRestoreCopyDir string
	NewlyApplied      []string
	Invariants        DatabaseInvariantReport
	FTSDeepIntegrity  InvariantCheckResult
	Duration          time.Duration
}

// CreateBackup takes a WAL-aware online backup of sourceDBPath into a new
// timestamped directory under backupsRoot using SQLite's online backup API in
// bounded steps while holding a single WAL read snapshot so concurrent writers
// cannot starve the copy. It verifies the standalone backup file read-only
// against all schema/migration/integrity invariants, writes manifest.json, and
// publishes the directory atomically. No .env or host files are ever bundled.
func CreateBackup(ctx context.Context, sourceDBPath, backupsRoot string) (BackupReport, error) {
	started := time.Now()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, backupDefaultTimeout)
		defer cancel()
	}
	if strings.TrimSpace(sourceDBPath) == "" {
		return BackupReport{}, fmt.Errorf("source database path is required")
	}
	if strings.TrimSpace(backupsRoot) == "" {
		return BackupReport{}, fmt.Errorf("backups root directory is required")
	}
	if err := verifySourceRegularFile(sourceDBPath); err != nil {
		return BackupReport{}, err
	}
	if err := ensurePrivateDir(backupsRoot); err != nil {
		return BackupReport{}, fmt.Errorf("prepare backups directory: %w", err)
	}

	now := time.Now().UTC()
	suffix, err := randomHex(4)
	if err != nil {
		return BackupReport{}, err
	}
	backupID := fmt.Sprintf("%s%s-%s", backupformat.BackupDirPrefix, now.Format("20060102T150405Z"), suffix)
	stagingDir := filepath.Join(backupsRoot, ".staging-"+backupID)
	finalDir := filepath.Join(backupsRoot, backupID)

	if err := os.Mkdir(stagingDir, 0o700); err != nil {
		return BackupReport{}, fmt.Errorf("create backup staging dir: %w", err)
	}
	if err := os.Chmod(stagingDir, 0o700); err != nil {
		_ = os.RemoveAll(stagingDir)
		return BackupReport{}, fmt.Errorf("secure backup staging dir: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	srcDB, err := OpenExisting(sourceDBPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("open source database: %w", err)
	}
	defer func() { _ = srcDB.Close() }()

	dstPath := filepath.Join(stagingDir, backupformat.DatabaseFileName)
	dstDB, err := openBackupDestination(dstPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("open backup destination: %w", err)
	}
	backupErr := runOnlineSQLiteBackup(ctx, srcDB, dstDB)
	if backupErr == nil {
		// SQLite's online backup copies page 1 verbatim from a WAL-mode source,
		// carrying the WAL header flag into the destination. Switch the backup
		// back to DELETE journal mode before closing so the backup is a single
		// self-contained file readable on read-only (:ro) mounts with zero
		// -wal/-shm sidecars.
		if _, err := dstDB.ExecContext(ctx, `PRAGMA journal_mode = DELETE`); err != nil {
			backupErr = fmt.Errorf("finalize backup journal mode: %w", err)
		}
	}
	closeErr := dstDB.Close()
	if backupErr != nil {
		return BackupReport{}, fmt.Errorf("sqlite online backup: %w", backupErr)
	}
	if closeErr != nil {
		return BackupReport{}, fmt.Errorf("close backup destination: %w", closeErr)
	}

	// Ensure standalone backup has no lingering sidecar files.
	for _, sidecar := range []string{dstPath + "-wal", dstPath + "-shm", dstPath + "-journal"} {
		if err := os.Remove(sidecar); err != nil && !errors.Is(err, os.ErrNotExist) {
			return BackupReport{}, fmt.Errorf("remove backup sidecar: %w", err)
		}
	}
	if err := syncPath(dstPath); err != nil {
		return BackupReport{}, fmt.Errorf("sync backup database: %w", err)
	}

	sizeBytes, digest, err := backupformat.FileDigest(dstPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("hash backup database: %w", err)
	}

	// Verify the standalone backup read-only (no WAL sidecars created).
	roDB, err := OpenReadOnly(dstPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("re-open backup for verification: %w", err)
	}
	invariants, invErr := VerifyDatabaseInvariants(ctx, roDB)
	_ = roDB.Close()
	if invErr != nil {
		return BackupReport{}, fmt.Errorf("verify backup invariants: %w", invErr)
	}

	verifiedAt := time.Now().UTC().Format(time.RFC3339)
	manifest := backupformat.Manifest{
		FormatVersion:     backupformat.FormatVersion,
		BackupID:          backupID,
		CreatedAt:         now.Format(time.RFC3339),
		Encrypted:         false,
		DatabaseFile:      backupformat.DatabaseFileName,
		DatabaseSizeBytes: sizeBytes,
		DatabaseSHA256:    digest,
		SchemaVersion:     invariants.SchemaVersion,
		MigrationCount:    invariants.Checksums.AppliedCount,
		Verified:          true,
		VerifiedAt:        verifiedAt,
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return BackupReport{}, fmt.Errorf("marshal backup manifest: %w", err)
	}
	manifestBytes = append(manifestBytes, '\n')
	manifestPath := filepath.Join(stagingDir, backupformat.ManifestFileName)
	if err := writePrivateFileSynced(manifestPath, manifestBytes); err != nil {
		return BackupReport{}, fmt.Errorf("write backup manifest: %w", err)
	}
	if err := syncPath(stagingDir); err != nil {
		return BackupReport{}, fmt.Errorf("sync backup staging directory: %w", err)
	}
	if err := os.Rename(stagingDir, finalDir); err != nil {
		return BackupReport{}, fmt.Errorf("publish backup directory: %w", err)
	}
	committed = true
	if err := syncPath(backupsRoot); err != nil {
		return BackupReport{}, fmt.Errorf("sync backups root: %w", err)
	}

	return BackupReport{
		Dir:        finalDir,
		Manifest:   manifest,
		Invariants: invariants,
		Duration:   time.Since(started),
	}, nil
}

// VerifyBackup performs a strict read-only verification of backupDir:
// structural confinement (no unexpected files or symlinks), encryption check,
// SHA-256 and byte-length verification against manifest.json, and all database
// integrity, foreign-key, FTS5, and migration-checksum invariants.
func VerifyBackup(ctx context.Context, backupDir string) (BackupReport, error) {
	started := time.Now()
	manifest, err := backupformat.InspectBackupDir(backupDir)
	if err != nil {
		return BackupReport{}, err
	}
	if err := backupformat.CheckEncrypted(backupDir, manifest); err != nil {
		return BackupReport{}, err
	}

	dbPath := filepath.Join(backupDir, backupformat.DatabaseFileName)
	sizeBytes, digest, err := backupformat.FileDigest(dbPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("%w: hash %s: %v", backupformat.ErrBackupInvalid, backupformat.DatabaseFileName, err)
	}
	if sizeBytes != manifest.DatabaseSizeBytes {
		return BackupReport{}, fmt.Errorf("%w: database size mismatch (file %d bytes, manifest %d bytes)",
			backupformat.ErrBackupInvalid, sizeBytes, manifest.DatabaseSizeBytes)
	}
	if digest != manifest.DatabaseSHA256 {
		return BackupReport{}, fmt.Errorf("%w: database SHA-256 mismatch (file %s, manifest %s)",
			backupformat.ErrBackupInvalid, digest, manifest.DatabaseSHA256)
	}

	roDB, err := OpenReadOnly(dbPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("open backup read-only: %w", err)
	}
	defer func() { _ = roDB.Close() }()

	invariants, err := VerifyDatabaseInvariants(ctx, roDB)
	if err != nil {
		return BackupReport{
			Dir:        backupDir,
			Manifest:   manifest,
			Invariants: invariants,
			Duration:   time.Since(started),
		}, err
	}

	return BackupReport{
		Dir:        backupDir,
		Manifest:   manifest,
		Invariants: invariants,
		Duration:   time.Since(started),
	}, nil
}

// RestoreBackup verifies backupDir, stages a copy beside targetDBPath, runs
// migrations and full invariants (including deep FTS5 verification) on the
// staged copy, moves any pre-existing database and its WAL/SHM sidecars into a
// private pre-restore directory, atomically replaces targetDBPath, and
// re-verifies the installed file read-only. On any install error after moving
// the previous database aside, it automatically rolls the preserved files back
// into place and names the preserved directory in the error if rollback fails.
func RestoreBackup(ctx context.Context, backupDir, targetDBPath, skillsRoot string) (RestoreResult, error) {
	started := time.Now()
	if strings.TrimSpace(backupDir) == "" {
		return RestoreResult{}, fmt.Errorf("backup directory is required")
	}
	if strings.TrimSpace(targetDBPath) == "" {
		return RestoreResult{}, fmt.Errorf("target database path is required")
	}
	if strings.TrimSpace(skillsRoot) == "" {
		return RestoreResult{}, fmt.Errorf("skills root path is required")
	}

	verification, err := VerifyBackup(ctx, backupDir)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("backup verification failed: %w", err)
	}

	targetDir := filepath.Dir(targetDBPath)
	if err := ensurePrivateDir(targetDir); err != nil {
		return RestoreResult{}, fmt.Errorf("prepare target directory: %w", err)
	}
	if info, err := os.Lstat(targetDBPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return RestoreResult{}, fmt.Errorf("target database path must be a regular file, not a symlink")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return RestoreResult{}, fmt.Errorf("inspect target database path: %w", err)
	}

	suffix, err := randomHex(6)
	if err != nil {
		return RestoreResult{}, err
	}
	stagedPath := filepath.Join(targetDir, ".turing-restore-"+suffix)
	cleanupStaged := func() {
		for _, path := range []string{stagedPath, stagedPath + "-wal", stagedPath + "-shm", stagedPath + "-journal"} {
			_ = os.Remove(path)
		}
	}
	installed := false
	defer func() {
		if !installed {
			cleanupStaged()
		}
	}()

	srcFile := filepath.Join(backupDir, backupformat.DatabaseFileName)
	if err := copyPrivateFileSynced(ctx, srcFile, stagedPath); err != nil {
		return RestoreResult{}, fmt.Errorf("stage restored database: %w", err)
	}

	stagedDB, err := Open(stagedPath)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("open staged database: %w", err)
	}
	newlyApplied, migrateErr := ApplyMigrationsWithReport(ctx, stagedDB, skillsRoot)
	var ftsDeep InvariantCheckResult
	if migrateErr == nil {
		_, migrateErr = VerifyDatabaseInvariants(ctx, stagedDB)
	}
	if migrateErr == nil {
		ftsDeep, migrateErr = VerifyFTS5DeepIntegrity(ctx, stagedDB)
	}
	if migrateErr == nil {
		if _, err := stagedDB.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			migrateErr = fmt.Errorf("checkpoint staged database: %w", err)
		} else if _, err := stagedDB.ExecContext(ctx, `PRAGMA journal_mode = DELETE`); err != nil {
			migrateErr = fmt.Errorf("finalize staged journal mode: %w", err)
		}
	}
	closeErr := stagedDB.Close()
	if migrateErr != nil {
		return RestoreResult{}, fmt.Errorf("verify staged restore: %w", migrateErr)
	}
	if closeErr != nil {
		return RestoreResult{}, fmt.Errorf("close staged database: %w", closeErr)
	}
	for _, sidecar := range []string{stagedPath + "-wal", stagedPath + "-shm", stagedPath + "-journal"} {
		_ = os.Remove(sidecar)
	}
	if err := syncPath(stagedPath); err != nil {
		return RestoreResult{}, fmt.Errorf("sync staged database: %w", err)
	}

	// Preserve any existing database (and its WAL/SHM sidecars) in a private
	// directory before installing the restored file so stale WAL frames can
	// never be replayed onto the restored database.
	preserved, err := preserveExistingDatabase(targetDBPath)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("preserve existing database: %w", err)
	}
	rollbackOnError := func(step string, stepErr error) error {
		if preserved.dir == "" {
			return fmt.Errorf("%s: %w", step, stepErr)
		}
		if rbErr := rollbackPreservedDatabase(preserved, targetDBPath); rbErr != nil {
			return fmt.Errorf("%s: %w (rollback failed: %v; previous database is preserved in %s)", step, stepErr, rbErr, preserved.dir)
		}
		return fmt.Errorf("%s: %w (previous database was restored to %s)", step, stepErr, targetDBPath)
	}

	if err := restoreInstallRename(stagedPath, targetDBPath); err != nil {
		return RestoreResult{}, rollbackOnError("install restored database", err)
	}
	installed = true
	if err := os.Chmod(targetDBPath, 0o600); err != nil {
		return RestoreResult{}, rollbackOnError("secure restored database", err)
	}
	if err := syncPath(targetDir); err != nil {
		return RestoreResult{}, fmt.Errorf("sync target directory (previous database preserved in %s): %w", preserved.dir, err)
	}

	// Final read-only proof on the installed database path.
	roDB, err := OpenReadOnly(targetDBPath)
	if err != nil {
		return RestoreResult{}, rollbackOnError("re-open installed database", err)
	}
	finalInvariants, finalErr := VerifyDatabaseInvariants(ctx, roDB)
	_ = roDB.Close()
	if finalErr != nil {
		return RestoreResult{}, rollbackOnError("verify installed database", finalErr)
	}

	return RestoreResult{
		BackupID:          verification.Manifest.BackupID,
		TargetPath:        targetDBPath,
		PreRestoreCopyDir: preserved.dir,
		NewlyApplied:      newlyApplied,
		Invariants:        finalInvariants,
		FTSDeepIntegrity:  ftsDeep,
		Duration:          time.Since(started),
	}, nil
}

func runOnlineSQLiteBackup(ctx context.Context, srcDB, dstDB *DB) error {
	srcConn, err := srcDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire source connection: %w", err)
	}
	defer func() { _ = srcConn.Close() }()

	// Pin a single WAL read snapshot across all backup steps so concurrent
	// writes on other connections append new WAL frames without restarting
	// sqlite3_backup_step from page 1. In WAL mode this never blocks writers.
	if _, err := srcConn.ExecContext(ctx, `BEGIN`); err != nil {
		return fmt.Errorf("begin source snapshot: %w", err)
	}
	defer func() { _, _ = srcConn.ExecContext(context.Background(), `ROLLBACK`) }()
	var dummy int
	if err := srcConn.QueryRowContext(ctx, `SELECT 1 FROM sqlite_master LIMIT 1`).Scan(&dummy); err != nil && !errors.Is(err, io.EOF) && !strings.Contains(err.Error(), "no rows") {
		return fmt.Errorf("pin source snapshot: %w", err)
	}

	dstConn, err := dstDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire destination connection: %w", err)
	}
	defer func() { _ = dstConn.Close() }()

	pagesPerStep := backupStepPages
	if pagesPerStep <= 0 {
		pagesPerStep = 128
	}

	return dstConn.Raw(func(dstRaw any) error {
		dstSQLite, ok := dstRaw.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("unexpected destination SQLite driver connection type")
		}
		return srcConn.Raw(func(srcRaw any) error {
			srcSQLite, ok := srcRaw.(*sqlite3.SQLiteConn)
			if !ok {
				return fmt.Errorf("unexpected source SQLite driver connection type")
			}
			backup, err := dstSQLite.Backup("main", srcSQLite, "main")
			if err != nil {
				return err
			}
			var stepErr error
			prevRemaining := -1
			for {
				if err := ctx.Err(); err != nil {
					_ = backup.Finish()
					return err
				}
				done, err := backup.Step(pagesPerStep)
				if err != nil {
					stepErr = err
					break
				}
				if done {
					break
				}
				remaining := backup.Remaining()
				if remaining == prevRemaining {
					select {
					case <-ctx.Done():
						_ = backup.Finish()
						return ctx.Err()
					case <-time.After(backupBusyPause):
					}
				} else {
					runtime.Gosched()
				}
				prevRemaining = remaining
			}
			finishErr := backup.Finish()
			if stepErr != nil {
				return stepErr
			}
			return finishErr
		})
	})
}

type preservedDatabase struct {
	dir   string
	moves []fileMove
}

type fileMove struct {
	original string
	moved    string
}

func preserveExistingDatabase(targetDBPath string) (preservedDatabase, error) {
	candidates := []string{
		targetDBPath,
		targetDBPath + "-wal",
		targetDBPath + "-shm",
		targetDBPath + "-journal",
	}
	var existing []string
	for _, candidate := range candidates {
		if _, err := os.Lstat(candidate); err == nil {
			existing = append(existing, candidate)
		} else if !errors.Is(err, os.ErrNotExist) {
			return preservedDatabase{}, err
		}
	}
	if len(existing) == 0 {
		return preservedDatabase{}, nil
	}
	suffix, err := randomHex(4)
	if err != nil {
		return preservedDatabase{}, err
	}
	preserveDir := filepath.Join(
		filepath.Dir(targetDBPath),
		fmt.Sprintf("pre-restore-%s-%s", time.Now().UTC().Format("20060102T150405Z"), suffix),
	)
	if err := os.Mkdir(preserveDir, 0o700); err != nil {
		return preservedDatabase{}, err
	}
	if err := os.Chmod(preserveDir, 0o700); err != nil {
		_ = os.Remove(preserveDir)
		return preservedDatabase{}, err
	}
	out := preservedDatabase{dir: preserveDir}
	for _, src := range existing {
		dst := filepath.Join(preserveDir, filepath.Base(src))
		if err := os.Rename(src, dst); err != nil {
			// Roll back any already-moved files so the database and its WAL stay together.
			_ = rollbackPreservedDatabase(out, "")
			return preservedDatabase{}, fmt.Errorf("move %s aside: %w", filepath.Base(src), err)
		}
		_ = os.Chmod(dst, 0o600)
		out.moves = append(out.moves, fileMove{original: src, moved: dst})
	}
	_ = syncPath(preserveDir)
	return out, nil
}

func rollbackPreservedDatabase(preserved preservedDatabase, failedInstallPath string) error {
	if failedInstallPath != "" {
		_ = os.Remove(failedInstallPath)
	}
	var firstErr error
	for i := len(preserved.moves) - 1; i >= 0; i-- {
		m := preserved.moves[i]
		if err := os.Rename(m.moved, m.original); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr == nil && preserved.dir != "" {
		_ = os.Remove(preserved.dir)
	}
	return firstErr
}

func verifySourceRegularFile(path string) error {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return fmt.Errorf("open source database %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = unix.Close(fd) }()
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect source database: %w", err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return fmt.Errorf("source database must be a regular file")
	}
	return nil
}

func ensurePrivateDir(dir string) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return mkErr
		}
		return os.Chmod(dir, 0o700)
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s must be a real directory, not a symlink", dir)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%s must have mode 0700 (got %04o)", dir, info.Mode().Perm())
	}
	return nil
}

func writePrivateFileSynced(path string, data []byte) error {
	fd, err := unix.Open(path, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), path)
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func copyPrivateFileSynced(ctx context.Context, srcPath, dstPath string) error {
	srcFD, err := unix.Open(srcPath, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	src := os.NewFile(uintptr(srcFD), srcPath)
	defer func() { _ = src.Close() }()

	dstFD, err := unix.Open(dstPath, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	dst := os.NewFile(uintptr(dstFD), dstPath)
	buf := make([]byte, 64*1024)
	for {
		if err := ctx.Err(); err != nil {
			_ = dst.Close()
			return err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				_ = dst.Close()
				return writeErr
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			_ = dst.Close()
			return readErr
		}
	}
	if err := dst.Chmod(0o600); err != nil {
		_ = dst.Close()
		return err
	}
	if err := dst.Sync(); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}

func syncPath(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	syncErr := file.Sync()
	closeErr := file.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

func randomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
