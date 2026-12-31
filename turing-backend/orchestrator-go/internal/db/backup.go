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
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"golang.org/x/sys/unix"
)

// BackupOptions configures plaintext or SQLCipher-encrypted online backups
// (TUR-022 gate G8).
type BackupOptions struct {
	// Key, when non-nil, opens both source (unless SourceDB is provided) and
	// destination through the keyed SQLCipher driver so the backup file is
	// encrypted under the same DEK and never contains plaintext pages or key
	// material.
	Key *dbkey.Key
	// SourceDB, when non-nil, reuses an already-open in-process connection
	// (required under EXCLUSIVE locking while the orchestrator is running) and
	// is never closed by CreateBackupWithOptions.
	SourceDB *DB
}

// RestoreOptions configures plaintext or SQLCipher-encrypted restore plus
// separate TURING_INTEGRATION_KEY credential-domain verification (TUR-022 G8).
type RestoreOptions struct {
	Key               *dbkey.Key
	IntegrationSealer *secretbox.Sealer
	// IntegrationKeyFingerprintHex is an optional non-secret 8-char hex
	// fingerprint (SHA256(TURING_INTEGRATION_KEY)[:4]) allowing offline
	// restore checks to verify credential-domain readability without receiving
	// the secret integration key itself.
	IntegrationKeyFingerprintHex string
}

// CredentialDomainReport summarizes sealed third-party credential readability
// under TURING_INTEGRATION_KEY after a database restore, strictly separated
// from database-key recovery so a missing or rotated credential key never
// blocks restoring the database (TUR-022 G8).
type CredentialDomainReport struct {
	TotalSealed     int
	ReadableCount   int
	UnreadableCount int
	KeyConfigured   bool
	AffectedDomains []string
	ReconnectNotice string
}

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
	CredentialDomain  CredentialDomainReport
	Encrypted         bool
	Duration          time.Duration
}

// CreateBackup takes a WAL-aware online backup of sourceDBPath into a new
// timestamped directory under backupsRoot using SQLite's online backup API in
// bounded steps while holding a single WAL read snapshot so concurrent writers
// cannot starve the copy. It verifies the standalone backup file read-only
// against all schema/migration/integrity invariants, writes manifest.json, and
// publishes the directory atomically. No .env or host files are ever bundled.
func CreateBackup(ctx context.Context, sourceDBPath, backupsRoot string) (BackupReport, error) {
	return CreateBackupWithOptions(ctx, sourceDBPath, backupsRoot, BackupOptions{})
}

// CreateBackupWithOptions takes a plaintext or SQLCipher-encrypted WAL-aware
// online backup. When opts.Key is set, the backup destination is opened
// through the keyed SQLCipher driver so copied pages pass through the cipher
// codec and zero key material or wrappers are ever placed in the backup dir.
func CreateBackupWithOptions(ctx context.Context, sourceDBPath, backupsRoot string, opts BackupOptions) (BackupReport, error) {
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
	if opts.Key != nil && !opts.Key.Valid() {
		return BackupReport{}, dbkey.ErrInvalidKey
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

	srcDB := opts.SourceDB
	if srcDB == nil {
		if opts.Key != nil {
			srcDB, err = OpenEncryptedExisting(sourceDBPath, opts.Key)
		} else {
			srcDB, err = OpenExisting(sourceDBPath)
		}
		if err != nil {
			return BackupReport{}, fmt.Errorf("open source database: %w", err)
		}
		defer func() { _ = srcDB.Close() }()
	}

	dstPath := filepath.Join(stagingDir, backupformat.DatabaseFileName)
	var dstDB *DB
	if opts.Key != nil {
		dstDB, err = OpenEncryptedCreate(dstPath, opts.Key, "DELETE")
	} else {
		dstDB, err = openBackupDestination(dstPath)
	}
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

	// Defense-in-depth gate G8 check: an encrypted backup MUST NOT start with
	// SQLite's plaintext header magic.
	if opts.Key != nil {
		plain, pErr := FileHeaderIsPlaintextSQLite(dstPath)
		if pErr != nil {
			return BackupReport{}, fmt.Errorf("inspect encrypted backup header: %w", pErr)
		}
		if plain {
			return BackupReport{}, errors.New("refusing encrypted backup: destination contains plaintext SQLite header")
		}
	}

	sizeBytes, digest, err := backupformat.FileDigest(dstPath)
	if err != nil {
		return BackupReport{}, fmt.Errorf("hash backup database: %w", err)
	}

	// Verify the standalone backup read-only (no WAL sidecars created).
	roDB, err := OpenReadOnlyWithKey(dstPath, opts.Key)
	if err != nil {
		return BackupReport{}, fmt.Errorf("re-open backup for verification: %w", err)
	}
	invariants, invErr := VerifyDatabaseInvariants(ctx, roDB)
	_ = roDB.Close()
	if invErr != nil {
		return BackupReport{}, fmt.Errorf("verify backup invariants: %w", invErr)
	}

	verifiedAt := time.Now().UTC().Format(time.RFC3339)
	keyFP := ""
	if opts.Key != nil {
		keyFP = opts.Key.Fingerprint()
	}
	manifest := backupformat.Manifest{
		FormatVersion:     backupformat.FormatVersion,
		BackupID:          backupID,
		CreatedAt:         now.Format(time.RFC3339),
		Encrypted:         opts.Key != nil,
		KeyFingerprint:    keyFP,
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

// VerifyBackup performs a strict read-only verification of a plaintext
// backupDir (refusing encrypted backups unless VerifyBackupWithKey is called).
func VerifyBackup(ctx context.Context, backupDir string) (BackupReport, error) {
	return VerifyBackupWithKey(ctx, backupDir, nil)
}

// VerifyBackupWithKey performs a strict read-only verification of backupDir:
// structural confinement (no unexpected files or symlinks), encryption check,
// SHA-256 and byte-length verification against manifest.json, and all database
// integrity, foreign-key, FTS5, and migration-checksum invariants.
func VerifyBackupWithKey(ctx context.Context, backupDir string, key *dbkey.Key) (BackupReport, error) {
	started := time.Now()
	manifest, err := backupformat.InspectBackupDir(backupDir)
	if err != nil {
		return BackupReport{}, err
	}
	encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
	if err != nil {
		return BackupReport{}, err
	}
	if encrypted && key == nil {
		return BackupReport{}, backupformat.ErrEncryptedBackup
	}
	if !encrypted && key != nil {
		return BackupReport{}, fmt.Errorf("%w: database key supplied for plaintext backup", backupformat.ErrBackupInvalid)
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

	roDB, err := OpenReadOnlyWithKey(dbPath, key)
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

// RestoreBackup verifies a plaintext backupDir and atomically restores it.
func RestoreBackup(ctx context.Context, backupDir, targetDBPath, skillsRoot string) (RestoreResult, error) {
	return RestoreBackupWithOptions(ctx, backupDir, targetDBPath, skillsRoot, RestoreOptions{})
}

// RestoreBackupWithOptions verifies backupDir (plaintext or encrypted with
// opts.Key), stages a copy beside targetDBPath, runs migrations and full
// invariants (including deep FTS5 verification) on the staged copy, checks
// sealed third-party credential readability separately under
// TURING_INTEGRATION_KEY (never blocking database recovery), moves any
// pre-existing database and its WAL/SHM sidecars into a private pre-restore
// directory, atomically replaces targetDBPath, and re-verifies read-only.
func RestoreBackupWithOptions(ctx context.Context, backupDir, targetDBPath, skillsRoot string, opts RestoreOptions) (RestoreResult, error) {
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

	verification, err := VerifyBackupWithKey(ctx, backupDir, opts.Key)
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

	var stagedDB *DB
	if opts.Key != nil {
		stagedDB, err = OpenEncryptedExisting(stagedPath, opts.Key)
	} else {
		stagedDB, err = Open(stagedPath)
	}
	if err != nil {
		return RestoreResult{}, fmt.Errorf("open staged database: %w", err)
	}
	newlyApplied, migrateErr := ApplyMigrationsWithReport(ctx, stagedDB, skillsRoot)
	var ftsDeep InvariantCheckResult
	var credReport CredentialDomainReport
	if migrateErr == nil {
		_, migrateErr = VerifyDatabaseInvariants(ctx, stagedDB)
	}
	if migrateErr == nil {
		ftsDeep, migrateErr = VerifyFTS5DeepIntegrity(ctx, stagedDB)
	}
	if migrateErr == nil {
		// Check sealed credential readability separately (G8): never fails
		// restore even if TURING_INTEGRATION_KEY is missing or rotated.
		credReport = inspectSealedCredentialsDomain(ctx, stagedDB, opts.IntegrationSealer, opts.IntegrationKeyFingerprintHex)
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
	roDB, err := OpenReadOnlyWithKey(targetDBPath, opts.Key)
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
		CredentialDomain:  credReport,
		Encrypted:         opts.Key != nil,
		Duration:          time.Since(started),
	}, nil
}

// inspectSealedCredentialsDomain inspects sealed credential headers via
// secretbox.Sealer.SealedWithThisKey or a non-secret 4-byte fingerprint
// (without decrypting any secret) to report missing/rotated
// TURING_INTEGRATION_KEY separately from database restore (G8).
func inspectSealedCredentialsDomain(ctx context.Context, database *DB, sealer *secretbox.Sealer, keyFingerprintHex string) CredentialDomainReport {
	var fpBytes []byte
	if sealer == nil && len(strings.TrimSpace(keyFingerprintHex)) == secretbox.FingerprintSize*2 {
		if decoded, err := hex.DecodeString(strings.TrimSpace(keyFingerprintHex)); err == nil && len(decoded) == secretbox.FingerprintSize {
			fpBytes = decoded
		}
	}
	hasKey := sealer != nil || len(fpBytes) == secretbox.FingerprintSize
	matchesHeader := func(header []byte) bool {
		if sealer != nil {
			return sealer.SealedWithThisKey(header)
		}
		if len(fpBytes) != secretbox.FingerprintSize || len(header) < secretbox.HeaderSize || header[0] != 1 {
			return false
		}
		for i := 0; i < secretbox.FingerprintSize; i++ {
			if header[1+i] != fpBytes[i] {
				return false
			}
		}
		return true
	}
	report := CredentialDomainReport{
		KeyConfigured: hasKey,
	}
	sources := []struct {
		domain string
		table  string
		column string
	}{
		{"integrations", "integration_connections", "credential_ciphertext"},
		{"mcp_servers", "mcp_servers", "sealed_token"},
		{"mcp_headers", "mcp_server_headers", "sealed_value"},
		{"mcp_oauth", "mcp_server_oauth", "sealed_client_secret"},
		{"mcp_oauth", "mcp_server_oauth", "sealed_refresh_token"},
		{"mcp_oauth", "mcp_server_oauth", "sealed_access_token"},
		{"a2a_peers", "a2a_peers", "credential_ciphertext"},
		{"webhooks", "outbound_webhooks", "credential_ciphertext"},
		{"inbound_mcp_subscriptions", "inbound_mcp_event_subscriptions", "secret_ciphertext"},
		{"channels", "channel_bindings", "app_token_ciphertext"},
		{"channels", "channel_bindings", "bot_token_ciphertext"},
		{"channels", "channel_bindings", "signing_secret_ciphertext"},
	}
	affectedSet := make(map[string]struct{})
	for _, src := range sources {
		exists, err := tableExists(ctx, database, src.table)
		if err != nil || !exists {
			continue
		}
		rows, err := database.QueryContext(ctx, fmt.Sprintf(
			`SELECT substr(%s, 1, %d) FROM %s WHERE %s IS NOT NULL AND length(%s) > 0`,
			src.column, secretbox.HeaderSize, src.table, src.column, src.column,
		))
		if err != nil {
			continue
		}
		for rows.Next() {
			var header []byte
			if scanErr := rows.Scan(&header); scanErr != nil {
				continue
			}
			report.TotalSealed++
			if matchesHeader(header) {
				report.ReadableCount++
			} else {
				report.UnreadableCount++
				affectedSet[src.domain] = struct{}{}
			}
		}
		_ = rows.Close()
	}
	if report.UnreadableCount > 0 {
		for domain := range affectedSet {
			report.AffectedDomains = append(report.AffectedDomains, domain)
		}
		for i := 0; i < len(report.AffectedDomains); i++ {
			for j := i + 1; j < len(report.AffectedDomains); j++ {
				if report.AffectedDomains[j] < report.AffectedDomains[i] {
					report.AffectedDomains[i], report.AffectedDomains[j] = report.AffectedDomains[j], report.AffectedDomains[i]
				}
			}
		}
		if !hasKey {
			report.ReconnectNotice = fmt.Sprintf(
				"database recovered, but TURING_INTEGRATION_KEY is unset so %d sealed credential(s) across [%s] cannot be unsealed; restore the previous key or reconnect those accounts",
				report.UnreadableCount, strings.Join(report.AffectedDomains, ", "),
			)
		} else {
			report.ReconnectNotice = fmt.Sprintf(
				"database recovered, but %d sealed credential(s) across [%s] were sealed under a different TURING_INTEGRATION_KEY and need reconnection",
				report.UnreadableCount, strings.Join(report.AffectedDomains, ", "),
			)
		}
	}
	return report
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
