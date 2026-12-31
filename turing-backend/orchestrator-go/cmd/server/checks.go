package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/export"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
)

func checkSignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// readOfflineDatabaseKey reads a 64-hex-char DEK from stdin for encrypted
// offline checks (TUR-022 offline key channel). Secrets are never accepted on
// argv or in environment variables.
func readOfflineDatabaseKey(encrypted bool, stdin io.Reader) (*dbkey.Key, error) {
	if !encrypted {
		return nil, nil
	}
	if stdin == nil {
		return nil, fmt.Errorf("%w: supply the 64-hex database key on stdin (for example via ./turing rehearse --key-stdin)", backupformat.ErrEncryptedBackup)
	}
	key, err := dbkey.ReadKeyFromReader(stdin)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", backupformat.ErrEncryptedBackup, err)
	}
	return key, nil
}

// checkDatabase implements TUR-016c's offline check-database subcommand plus
// TUR-022's offline stdin key channel for encrypted backups.
// It reads strictly DATABASE_PATH and SKILLS_ROOT and exits 2 (via ErrUsage)
// before opening any file when either is unset or empty, so it can never fall
// back to the live defaults (/app/data/turing.db or /skills).
//
// It never calls app.New: no gRPC server, scheduler, poller, worker, or model.
// Every line printed to progress is strictly content-free (check names,
// migration names, counts, and durations — never row content or key bytes).
func checkDatabase(environ []string, stdin io.Reader, progress io.Writer) ([]string, error) {
	started := time.Now()
	env := servicecmd.EnvMap(environ)
	databasePath := strings.TrimSpace(env["DATABASE_PATH"])
	skillsRoot := strings.TrimSpace(env["SKILLS_ROOT"])
	if databasePath == "" || skillsRoot == "" {
		return nil, fmt.Errorf("%w: check-database requires both DATABASE_PATH and SKILLS_ROOT to be set and non-empty", servicecmd.ErrUsage)
	}

	info, err := os.Lstat(databasePath)
	if err != nil {
		return nil, fmt.Errorf("inspect database path: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("DATABASE_PATH must name a regular file, not a symlink or directory")
	}

	encrypted := false
	if info.Size() > 0 {
		plain, pErr := db.FileHeaderIsPlaintextSQLite(databasePath)
		if pErr != nil {
			return nil, pErr
		}
		encrypted = !plain
	}

	key, err := readOfflineDatabaseKey(encrypted, stdin)
	if err != nil {
		return nil, err
	}
	if key != nil {
		defer key.Zero()
	}

	ctx, cancel := checkSignalContext()
	defer cancel()
	var database *db.DB
	if key != nil {
		database, err = db.OpenEncryptedExisting(databasePath, key)
	} else {
		database, err = db.Open(databasePath)
	}
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = database.Close() }()

	migStart := time.Now()
	newlyApplied, err := db.ApplyMigrationsWithReport(ctx, database, skillsRoot)
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	migDuration := time.Since(migStart)
	if len(newlyApplied) == 0 {
		_, _ = fmt.Fprintf(progress, "migrations: 0 newly applied (%dms)\n", migDuration.Milliseconds())
	} else {
		_, _ = fmt.Fprintf(progress, "migrations: %d newly applied [%s] (%dms)\n",
			len(newlyApplied), strings.Join(newlyApplied, ", "), migDuration.Milliseconds())
	}

	report, invErr := db.VerifyDatabaseInvariants(ctx, database)
	writeInvariantReport(progress, report)
	if invErr != nil {
		return nil, invErr
	}

	ftsDeep, ftsErr := db.VerifyFTS5DeepIntegrity(ctx, database)
	writeCheckLine(progress, ftsDeep)
	if ftsErr != nil {
		return nil, ftsErr
	}

	_, _ = fmt.Fprintf(progress, "summary: schema=%s applied=%d verified=%d encrypted=%t total_ms=%d\n",
		report.SchemaVersion, report.Checksums.AppliedCount, report.Checksums.VerifiedCount, encrypted, time.Since(started).Milliseconds())
	return nil, nil
}

// checkBackup implements TUR-016b/TUR-022 WAL-aware online backup creation and
// read-only backup verification without starting the server.
func checkBackup(environ []string, stdin io.Reader, progress io.Writer) ([]string, error) {
	env := servicecmd.EnvMap(environ)
	action := strings.TrimSpace(env["BACKUP_ACTION"])
	if action == "" {
		action = "create"
	}

	ctx, cancel := checkSignalContext()
	defer cancel()
	switch action {
	case "create":
		databasePath := strings.TrimSpace(env["DATABASE_PATH"])
		backupRoot := strings.TrimSpace(env["BACKUP_ROOT"])
		if databasePath == "" || backupRoot == "" {
			return nil, fmt.Errorf("%w: check-backup create requires DATABASE_PATH and BACKUP_ROOT", servicecmd.ErrUsage)
		}
		plain, pErr := db.FileHeaderIsPlaintextSQLite(databasePath)
		if pErr != nil {
			return nil, fmt.Errorf("inspect source database: %w", pErr)
		}
		key, err := readOfflineDatabaseKey(!plain, stdin)
		if err != nil {
			return nil, err
		}
		if key != nil {
			defer key.Zero()
		}
		res, err := db.CreateBackupWithOptions(ctx, databasePath, backupRoot, db.BackupOptions{Key: key})
		if err != nil {
			return nil, err
		}
		_, _ = fmt.Fprintf(progress, "backup_id: %s\n", res.Manifest.BackupID)
		_, _ = fmt.Fprintf(progress, "encrypted: %t\n", res.Manifest.Encrypted)
		_, _ = fmt.Fprintf(progress, "schema_version: %s\n", res.Manifest.SchemaVersion)
		_, _ = fmt.Fprintf(progress, "database_size_bytes: %d\n", res.Manifest.DatabaseSizeBytes)
		_, _ = fmt.Fprintf(progress, "database_sha256: %s\n", res.Manifest.DatabaseSHA256)
		_, _ = fmt.Fprintf(progress, "migrations_applied: %d\n", res.Manifest.MigrationCount)
		writeInvariantReport(progress, res.Invariants)
		_, _ = fmt.Fprintf(progress, "duration_ms: %d\n", res.Duration.Milliseconds())
		return nil, nil
	case "verify":
		backupDir := strings.TrimSpace(env["BACKUP_DIR"])
		if backupDir == "" {
			return nil, fmt.Errorf("%w: check-backup verify requires BACKUP_DIR", servicecmd.ErrUsage)
		}
		manifest, err := backupformat.InspectBackupDir(backupDir)
		if err != nil {
			return nil, err
		}
		encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
		if err != nil {
			return nil, err
		}
		key, err := readOfflineDatabaseKey(encrypted, stdin)
		if err != nil {
			return nil, err
		}
		if key != nil {
			defer key.Zero()
		}
		res, err := db.VerifyBackupWithKey(ctx, backupDir, key)
		if len(res.Invariants.Checks) > 0 {
			writeInvariantReport(progress, res.Invariants)
		}
		if err != nil {
			return nil, err
		}
		_, _ = fmt.Fprintf(progress, "backup_id: %s\n", res.Manifest.BackupID)
		_, _ = fmt.Fprintf(progress, "encrypted: %t\n", res.Manifest.Encrypted)
		_, _ = fmt.Fprintf(progress, "schema_version: %s\n", res.Manifest.SchemaVersion)
		_, _ = fmt.Fprintf(progress, "database_size_bytes: %d\n", res.Manifest.DatabaseSizeBytes)
		_, _ = fmt.Fprintf(progress, "database_sha256: %s (verified)\n", res.Manifest.DatabaseSHA256)
		_, _ = fmt.Fprintf(progress, "duration_ms: %d\n", res.Duration.Milliseconds())
		return nil, nil
	default:
		return nil, fmt.Errorf("%w: unsupported BACKUP_ACTION %q (want create or verify)", servicecmd.ErrUsage, action)
	}
}

// checkRestore implements TUR-016b/TUR-022 verified atomic database restore.
func checkRestore(environ []string, stdin io.Reader, progress io.Writer) ([]string, error) {
	env := servicecmd.EnvMap(environ)
	backupDir := strings.TrimSpace(env["BACKUP_DIR"])
	databasePath := strings.TrimSpace(env["DATABASE_PATH"])
	skillsRoot := strings.TrimSpace(env["SKILLS_ROOT"])
	if backupDir == "" || databasePath == "" || skillsRoot == "" {
		return nil, fmt.Errorf("%w: check-restore requires BACKUP_DIR, DATABASE_PATH, and SKILLS_ROOT", servicecmd.ErrUsage)
	}
	manifest, err := backupformat.InspectBackupDir(backupDir)
	if err != nil {
		return nil, err
	}
	encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
	if err != nil {
		return nil, err
	}
	key, err := readOfflineDatabaseKey(encrypted, stdin)
	if err != nil {
		return nil, err
	}
	if key != nil {
		defer key.Zero()
	}
	var integrationSealer *secretbox.Sealer
	if rawIntKey := strings.TrimSpace(env["TURING_INTEGRATION_KEY"]); rawIntKey != "" {
		if s, sErr := secretbox.FromHexKey(rawIntKey); sErr == nil {
			integrationSealer = s
		}
	}
	intKeyFingerprint := strings.TrimSpace(env["INTEGRATION_KEY_FINGERPRINT"])

	ctx, cancel := checkSignalContext()
	defer cancel()
	res, err := db.RestoreBackupWithOptions(ctx, backupDir, databasePath, skillsRoot, db.RestoreOptions{
		Key:                          key,
		IntegrationSealer:            integrationSealer,
		IntegrationKeyFingerprintHex: intKeyFingerprint,
	})
	if err != nil {
		return nil, err
	}
	_, _ = fmt.Fprintf(progress, "backup_id: %s\n", res.BackupID)
	_, _ = fmt.Fprintf(progress, "encrypted: %t\n", res.Encrypted)
	if res.PreRestoreCopyDir != "" {
		_, _ = fmt.Fprintf(progress, "pre_restore_preserved: %s\n", res.PreRestoreCopyDir)
	}
	if len(res.NewlyApplied) > 0 {
		_, _ = fmt.Fprintf(progress, "migrations_applied: %s\n", strings.Join(res.NewlyApplied, ", "))
	}
	writeInvariantReport(progress, res.Invariants)
	writeCheckLine(progress, res.FTSDeepIntegrity)
	_, _ = fmt.Fprintf(progress, "duration_ms: %d\n", res.Duration.Milliseconds())
	var warnings []string
	if res.CredentialDomain.UnreadableCount > 0 && res.CredentialDomain.ReconnectNotice != "" {
		warnings = append(warnings, res.CredentialDomain.ReconnectNotice)
	}
	return warnings, nil
}

// checkExport implements TUR-015/TUR-022 streaming session and memory export.
func checkExport(environ []string, stdin io.Reader, progress io.Writer) ([]string, error) {
	env := servicecmd.EnvMap(environ)
	outputPath := strings.TrimSpace(env["EXPORT_OUTPUT_PATH"])
	if outputPath == "" {
		return nil, fmt.Errorf("%w: check-export requires EXPORT_OUTPUT_PATH", servicecmd.ErrUsage)
	}
	includeSessions, err := parseBoolEnv(env["EXPORT_INCLUDE_SESSIONS"], true)
	if err != nil {
		return nil, fmt.Errorf("%w: EXPORT_INCLUDE_SESSIONS: %v", servicecmd.ErrUsage, err)
	}
	includeMemory, err := parseBoolEnv(env["EXPORT_INCLUDE_MEMORY"], true)
	if err != nil {
		return nil, fmt.Errorf("%w: EXPORT_INCLUDE_MEMORY: %v", servicecmd.ErrUsage, err)
	}
	includeInbox, err := parseBoolEnv(env["EXPORT_INCLUDE_INBOX"], false)
	if err != nil {
		return nil, fmt.Errorf("%w: EXPORT_INCLUDE_INBOX: %v", servicecmd.ErrUsage, err)
	}
	if !includeSessions && !includeMemory {
		return nil, fmt.Errorf("%w: check-export requires at least one of EXPORT_INCLUDE_SESSIONS or EXPORT_INCLUDE_MEMORY", servicecmd.ErrUsage)
	}

	var database *db.DB
	if includeSessions {
		databasePath := strings.TrimSpace(env["DATABASE_PATH"])
		if databasePath == "" {
			return nil, fmt.Errorf("%w: check-export with sessions requires DATABASE_PATH", servicecmd.ErrUsage)
		}
		plain, pErr := db.FileHeaderIsPlaintextSQLite(databasePath)
		if pErr != nil {
			return nil, fmt.Errorf("inspect database for export: %w", pErr)
		}
		key, keyErr := readOfflineDatabaseKey(!plain, stdin)
		if keyErr != nil {
			return nil, keyErr
		}
		if key != nil {
			defer key.Zero()
			database, err = db.OpenEncryptedExisting(databasePath, key)
		} else {
			database, err = db.OpenExisting(databasePath)
		}
		if err != nil {
			return nil, fmt.Errorf("open database for export: %w", err)
		}
		defer func() { _ = database.Close() }()
	}

	memoryRoot := strings.TrimSpace(env["MEMORY_ROOT"])
	if includeMemory && memoryRoot == "" {
		return nil, fmt.Errorf("%w: check-export with memory requires MEMORY_ROOT", servicecmd.ErrUsage)
	}

	ctx, cancel := checkSignalContext()
	defer cancel()
	summary, err := export.StreamToFile(ctx, outputPath, export.StreamOptions{
		Database:        database,
		MemoryRoot:      memoryRoot,
		SessionID:       strings.TrimSpace(env["EXPORT_SESSION_ID"]),
		IncludeSessions: includeSessions,
		IncludeMemory:   includeMemory,
		IncludeInbox:    includeInbox,
	})
	if err != nil {
		return nil, err
	}
	var warnings []string
	for _, skipped := range summary.SkippedMemoryFiles {
		warnings = append(warnings, fmt.Sprintf("skipped memory file %s: %s", skipped.RelPath, skipped.Reason))
	}
	_, _ = fmt.Fprintf(progress, "sessions: %d\n", summary.Sessions)
	_, _ = fmt.Fprintf(progress, "messages: %d\n", summary.Messages)
	_, _ = fmt.Fprintf(progress, "memory_files: %d\n", summary.MemoryFiles)
	if len(summary.SkippedMemoryFiles) > 0 {
		_, _ = fmt.Fprintf(progress, "skipped_memory_files: %d\n", len(summary.SkippedMemoryFiles))
	}
	_, _ = fmt.Fprintf(progress, "bytes: %d\n", summary.Bytes)
	_, _ = fmt.Fprintf(progress, "sha256: %s\n", summary.SHA256)
	_, _ = fmt.Fprintf(progress, "duration_ms: %d\n", summary.Duration.Milliseconds())
	return warnings, nil
}

func writeInvariantReport(w io.Writer, report db.DatabaseInvariantReport) {
	for _, check := range report.Checks {
		writeCheckLine(w, check)
	}
}

func writeCheckLine(w io.Writer, check db.InvariantCheckResult) {
	status := "ok"
	if !check.Passed {
		status = "FAILED"
	}
	_, _ = fmt.Fprintf(w, "check %s: %s (%s, %dms)\n", check.Name, status, check.Detail, check.DurationMS)
}

func parseBoolEnv(raw string, defaultValue bool) (bool, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return defaultValue, nil
	}
	switch raw {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	default:
		return false, errors.New("must be true or false")
	}
}
