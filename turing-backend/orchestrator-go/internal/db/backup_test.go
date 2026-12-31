package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
)

func TestCreateVerifyAndRestoreWALBackupPreservesUncheckpointedWALData(t *testing.T) {
	ctx := context.Background()
	workDir := t.TempDir()
	dataDir := filepath.Join(workDir, "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Place a .env beside data/ to prove backup never bundles host secrets.
	if err := os.WriteFile(filepath.Join(workDir, ".env"), []byte("TURING_CLIENT_API_KEY=SUPER_SECRET_KEY\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	liveDBPath := filepath.Join(dataDir, "turing.db")
	liveDB, err := Open(liveDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = liveDB.Close() }()

	if err := ApplyMigrations(ctx, liveDB); err != nil {
		t.Fatal(err)
	}
	// Disable auto-checkpoint so new commits live strictly in turing.db-wal!
	if _, err := liveDB.ExecContext(ctx, `PRAGMA wal_autocheckpoint = 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := liveDB.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_wal', 'WAL Session', 'active', '2026-12-31T10:00:00Z', '2026-12-31T10:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_wal', 'sess_wal', 'user', 'Committed strictly in WAL frames', 'text', 1, '2026-12-31T10:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	walInfo, err := os.Stat(liveDBPath + "-wal")
	if err != nil || walInfo.Size() == 0 {
		t.Fatalf("expected non-empty WAL file before backup; stat err=%v", err)
	}

	backupsRoot := filepath.Join(dataDir, "backups")
	// Take backup while liveDB is STILL OPEN with active uncheckpointed WAL!
	result, err := CreateBackup(ctx, liveDBPath, backupsRoot)
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if !result.Manifest.Verified || result.Manifest.Encrypted || result.Manifest.DatabaseSizeBytes <= 0 {
		t.Fatalf("unexpected manifest: %+v", result.Manifest)
	}

	// Backup directory must contain ONLY turing.db and manifest.json (no .env, no -wal/-shm).
	entries, err := os.ReadDir(result.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("backup dir entries = %d, want exactly 2 (turing.db + manifest.json)", len(entries))
	}
	manifestBytes, err := os.ReadFile(filepath.Join(result.Dir, backupformat.ManifestFileName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(manifestBytes), "SUPER_SECRET_KEY") || strings.Contains(string(manifestBytes), "Committed strictly in WAL frames") {
		t.Fatalf("manifest leaked secrets or row content: %s", manifestBytes)
	}

	// VerifyBackup must work even on a read-only directory/files (simulating Docker :ro mount).
	if err := os.Chmod(filepath.Join(result.Dir, backupformat.DatabaseFileName), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(result.Dir, backupformat.ManifestFileName), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(result.Dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(result.Dir, 0o700)
		_ = os.Chmod(filepath.Join(result.Dir, backupformat.DatabaseFileName), 0o600)
		_ = os.Chmod(filepath.Join(result.Dir, backupformat.ManifestFileName), 0o600)
	})

	verification, err := VerifyBackup(ctx, result.Dir)
	if err != nil || !verification.Invariants.Passed {
		t.Fatalf("VerifyBackup on read-only dir failed: %v", err)
	}

	// Now mutate the live DB further (including another WAL commit), close it,
	// and restore from the backup — verifying stale WAL frames are NOT replayed
	// and the exact WAL snapshot from backup time is recovered!
	if _, err := liveDB.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_after_backup', 'sess_wal', 'assistant', 'Written after backup', 'text', 2, '2026-12-31T10:05:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	if err := liveDB.Close(); err != nil {
		t.Fatal(err)
	}

	restoreRes, err := RestoreBackup(ctx, result.Dir, liveDBPath, t.TempDir())
	if err != nil {
		t.Fatalf("RestoreBackup: %v", err)
	}
	if restoreRes.PreRestoreCopyDir == "" {
		t.Fatal("expected PreRestoreCopyDir to preserve prior DB")
	}
	if _, err := os.Stat(restoreRes.PreRestoreCopyDir); err != nil {
		t.Fatalf("PreRestoreCopyDir missing: %v", err)
	}

	reopened, err := Open(liveDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()

	var msgCount int
	var content string
	if err := reopened.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(content), '') FROM messages WHERE session_id = 'sess_wal'`).Scan(&msgCount, &content); err != nil {
		t.Fatal(err)
	}
	if msgCount != 1 || content != "Committed strictly in WAL frames" {
		t.Fatalf("restored messages: count=%d content=%q; want 1 and WAL-era message only", msgCount, content)
	}
}

func TestVerifyAndRestoreRefuseTamperedDigestExtraFilesAndEncryptedBackups(t *testing.T) {
	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	livePath := filepath.Join(dataDir, "turing.db")
	database, err := Open(livePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	backupsRoot := filepath.Join(dataDir, "backups")
	res, err := CreateBackup(ctx, livePath, backupsRoot)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("tampered SHA-256 fails verification and never touches restore target", func(t *testing.T) {
		tampered := res.Manifest
		tampered.DatabaseSHA256 = strings.Repeat("f", 64)
		raw, _ := json.Marshal(tampered)
		manifestPath := filepath.Join(res.Dir, backupformat.ManifestFileName)
		orig, _ := os.ReadFile(manifestPath)
		if err := os.WriteFile(manifestPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.WriteFile(manifestPath, orig, 0o600) })

		if _, err := VerifyBackup(ctx, res.Dir); !errors.Is(err, backupformat.ErrBackupInvalid) {
			t.Fatalf("VerifyBackup err = %v, want ErrBackupInvalid", err)
		}
		target := filepath.Join(t.TempDir(), "untouched.db")
		if _, err := RestoreBackup(ctx, res.Dir, target, t.TempDir()); err == nil {
			t.Fatal("RestoreBackup succeeded on tampered backup")
		}
		if _, statErr := os.Stat(target); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("target created despite failed verification: %v", statErr)
		}
	})

	t.Run("encrypted manifest refused cleanly", func(t *testing.T) {
		enc := res.Manifest
		enc.Encrypted = true
		raw, _ := json.Marshal(enc)
		manifestPath := filepath.Join(res.Dir, backupformat.ManifestFileName)
		orig, _ := os.ReadFile(manifestPath)
		if err := os.WriteFile(manifestPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.WriteFile(manifestPath, orig, 0o600) })

		if _, err := VerifyBackup(ctx, res.Dir); !errors.Is(err, backupformat.ErrEncryptedBackup) {
			t.Fatalf("VerifyBackup err = %v, want ErrEncryptedBackup", err)
		}
	})

	t.Run("unexpected .env file in backup dir refused", func(t *testing.T) {
		envPath := filepath.Join(res.Dir, ".env")
		if err := os.WriteFile(envPath, []byte("SECRET=1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(envPath) })

		if _, err := VerifyBackup(ctx, res.Dir); !errors.Is(err, backupformat.ErrBackupInvalid) {
			t.Fatalf("VerifyBackup err = %v, want ErrBackupInvalid", err)
		}
	})
}

// TestCreateBackupCompletesUnderContinuousConcurrentWALWrites proves that
// holding a WAL read snapshot prevents sqlite3_backup_step from restarting
// from page 1 when concurrent writers commit between bounded backup steps.
func TestCreateBackupCompletesUnderContinuousConcurrentWALWrites(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	livePath := filepath.Join(dataDir, "turing.db")
	writerDB, err := Open(livePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = writerDB.Close() }()
	if err := ApplyMigrations(ctx, writerDB); err != nil {
		t.Fatal(err)
	}
	if _, err := writerDB.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_conc', 'Concurrent', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	// Seed enough data so backup requires many steps when backupStepPages = 2.
	payload := strings.Repeat("page-filler-bytes-", 200)
	for i := 1; i <= 80; i++ {
		if _, err := writerDB.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, 'sess_conc', 'user', ?, 'text', ?, '2026-12-31T00:00:01Z')
		`, fmt.Sprintf("seed_%03d", i), payload, i); err != nil {
			t.Fatal(err)
		}
	}

	origStep := backupStepPages
	backupStepPages = 2
	t.Cleanup(func() { backupStepPages = origStep })

	stopWriting := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for seq := 1000; ; seq++ {
			select {
			case <-stopWriting:
				return
			default:
			}
			_, _ = writerDB.ExecContext(ctx, `
				INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
				VALUES (?, 'sess_conc', 'assistant', 'concurrent write', 'text', ?, '2026-12-31T00:00:02Z')
			`, fmt.Sprintf("live_%d", seq), seq)
		}
	}()

	res, err := CreateBackup(ctx, livePath, filepath.Join(dataDir, "backups"))
	close(stopWriting)
	wg.Wait()
	if err != nil {
		t.Fatalf("CreateBackup starved or failed under concurrent WAL writes: %v", err)
	}
	if !res.Manifest.Verified || !res.Invariants.Passed {
		t.Fatalf("backup failed verification: %+v", res)
	}
}

// TestRestoreBackupRollsBackOriginalDatabaseWhenInstallRenameFails verifies
// Issue 3: a failed rename never leaves targetDBPath missing.
func TestRestoreBackupRollsBackOriginalDatabaseWhenInstallRenameFails(t *testing.T) {
	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	livePath := filepath.Join(dataDir, "turing.db")
	database, err := Open(livePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_orig', 'Original', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	backupRes, err := CreateBackup(ctx, livePath, filepath.Join(dataDir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	// Mutate live DB after backup so we prove rollback keeps the live DB intact.
	database, err = Open(livePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_after', 'Kept On Rollback', 'active', '2026-12-31T01:00:00Z', '2026-12-31T01:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	origRename := restoreInstallRename
	restoreInstallRename = func(string, string) error { return errors.New("simulated EXDEV install failure") }
	t.Cleanup(func() { restoreInstallRename = origRename })

	_, err = RestoreBackup(ctx, backupRes.Dir, livePath, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "simulated EXDEV") {
		t.Fatalf("expected install error, got %v", err)
	}
	// Original database must have been rolled back into livePath with sess_after intact!
	reopened, err := Open(livePath)
	if err != nil {
		t.Fatalf("original DB missing after failed restore install: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	var count int
	if err := reopened.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions WHERE id = 'sess_after'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("rollback lost live session: count=%d err=%v", count, err)
	}
}

// TestBackupRecordsAppliedSchemaVersionAndRestoreUpgradesOlderBackup verifies
// Issue 10 (manifest records the DB's applied version, not the build's latest)
// and restoring an older backup cleanly applies pending migrations.
func TestBackupRecordsAppliedSchemaVersionAndRestoreUpgradesOlderBackup(t *testing.T) {
	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	oldDBPath := filepath.Join(dataDir, "turing.db")
	// Apply only migrations up through 0005_timestamp_ordering.sql (leaving newer ones pending).
	oldDB, err := Open(oldDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ensureSchemaMigrationsTable(ctx, oldDB); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{
		"0001_initial.sql",
		"0002_go_runtime.sql",
		"0003_messages_fts.sql",
		"0003_tool_call_model_identity.sql",
		"0004_execution_exit_gate.sql",
		"0005_timestamp_ordering.sql",
		"0019_memory_vault.sql",
	} {
		// Wait: apply only 0001..0019 via databaseBeforeMigration? Even simpler:
		// apply 0001..0005 and check AppliedSchemaVersion directly, then apply
		// through 0020 so all required core tables (including memory_notes) exist
		// while later migrations (0021..0042) are still pending!
		_ = file
	}
	_ = oldDB.Close()
	_ = os.Remove(oldDBPath)

	// Build an older-schema database stopped right before 0025_jobs_run_index.sql
	// (so all required core tables exist, schema is 0024, and 0025..0042 are pending).
	oldDB = openOlderMigratedDB(t, ctx, oldDBPath, "0025_jobs_run_index.sql")
	if _, err := oldDB.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_old', 'From 0024', 'active', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	_ = oldDB.Close()

	backupRes, err := CreateBackup(ctx, oldDBPath, filepath.Join(dataDir, "backups"))
	if err != nil {
		t.Fatalf("CreateBackup on 0024 DB: %v", err)
	}
	if backupRes.Manifest.SchemaVersion != "0024" {
		t.Fatalf("manifest.SchemaVersion = %q, want \"0024\" (DB's applied version, not build's latest)", backupRes.Manifest.SchemaVersion)
	}

	// Restoring that 0024 backup must apply the pending migrations (0025..0042) and pass invariants!
	targetDir := filepath.Join(t.TempDir(), "restored")
	if err := os.MkdirAll(targetDir, 0o700); err != nil {
		t.Fatal(err)
	}
	restoreRes, err := RestoreBackup(ctx, backupRes.Dir, filepath.Join(targetDir, "turing.db"), t.TempDir())
	if err != nil {
		t.Fatalf("RestoreBackup of 0024 backup: %v", err)
	}
	if len(restoreRes.NewlyApplied) == 0 || restoreRes.Invariants.SchemaVersion == "0024" {
		t.Fatalf("expected pending migrations to be applied on restore; newlyApplied=%v version=%s",
			restoreRes.NewlyApplied, restoreRes.Invariants.SchemaVersion)
	}
}

func openOlderMigratedDB(t *testing.T, ctx context.Context, path, stopBeforeFile string) *DB {
	t.Helper()
	database, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := ensureSchemaMigrationsTable(ctx, database); err != nil {
		t.Fatal(err)
	}
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == stopBeforeFile {
			break
		}
		version := strings.TrimSuffix(name, ".sql")
		raw, err := migrationFS.ReadFile("schema/" + name)
		if err != nil {
			t.Fatal(err)
		}
		checksum := MigrationChecksum(raw)
		if hook, hooked := migrationHooks[version]; hooked {
			if err := applyHookedMigration(ctx, database, version, string(raw), hook); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			continue
		}
		tx, err := database.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, string(raw)); err != nil {
			_ = tx.Rollback()
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at, checksum) VALUES (?, datetime('now'), ?)`, version, checksum); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	return database
}
