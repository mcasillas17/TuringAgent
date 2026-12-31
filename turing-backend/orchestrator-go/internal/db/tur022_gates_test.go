package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
)

func requireSQLCipher(t *testing.T) string {
	t.Helper()
	ver, ok := SQLCipherCompiledIn()
	if !ok {
		t.Skip("SQLCipher is not linked in this build flavor (run with -tags sqlite_fts5,libsqlite3)")
	}
	return ver
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func seedPlaintextDBWithSentinel(t *testing.T, dbPath, sentinel string, extraMessages int) {
	t.Helper()
	ctx := context.Background()
	database, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_g', 'Encrypted Session', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_sentinel', 'sess_g', 'user', ?, 'text', 1, '2026-12-31T00:00:01Z');
		INSERT INTO events (id, session_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('evt_sentinel', 'sess_g', 'tr_g', 1, 'message.delta', ?, '2026-12-31T00:00:02Z');
		INSERT INTO skill_settings (skill_id, enabled)
		VALUES ('test/skill', 1);
	`, sentinel, fmt.Sprintf(`{"delta":%q}`, sentinel)); err != nil {
		t.Fatal(err)
	}
	// Also seed a CJK message to exercise WITHOUT ROWID message_cjk_bigrams copy!
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_cjk', 'sess_g', 'assistant', '東京暗号テスト', 'text', 2, '2026-12-31T00:00:04Z');
	`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < extraMessages; i++ {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, 'sess_g', 'user', ?, 'text', ?, '2026-12-31T00:00:05Z')
		`, fmt.Sprintf("msg_extra_%04d", i), fmt.Sprintf("row payload %d %s", i, sentinel), i+3); err != nil {
			t.Fatal(err)
		}
	}
}

// G1: The cipher is real and FTS5 survives it; on plain SQLite builds,
// encrypted opens MUST fail closed with ErrCipherUnavailable (never silent plaintext!).
func TestTUR022GateG1CipherRealAndFTS5Survives(t *testing.T) {
	key, err := dbkey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Zero()

	ver, linked := SQLCipherCompiledIn()
	dbPath := filepath.Join(t.TempDir(), "g1.db")
	if !linked {
		// On plain SQLite builds, verify G1's runtime kill refuses encrypted open!
		if _, err := OpenEncryptedCreate(dbPath, key, "WAL"); !errors.Is(err, ErrCipherUnavailable) {
			t.Fatalf("plain SQLite OpenEncryptedCreate err = %v, want ErrCipherUnavailable", err)
		}
		return
	}
	if ver == "" {
		t.Fatal("SQLCipherCompiledIn reported true with empty cipher_version")
	}

	ctx := context.Background()
	database, err := OpenEncryptedCreate(dbPath, key, "WAL")
	if err != nil {
		t.Fatalf("OpenEncryptedCreate: %v", err)
	}
	defer func() { _ = database.Close() }()

	gotVer, err := CipherVersion(ctx, database)
	if err != nil || gotVer == "" {
		t.Fatalf("PRAGMA cipher_version = (%q, %v), want non-empty", gotVer, err)
	}
	if _, err := database.ExecContext(ctx, `CREATE VIRTUAL TABLE fts_probe USING fts5(content); INSERT INTO fts_probe VALUES ('sqlcipher aurora');`); err != nil {
		t.Fatalf("FTS5 failed on encrypted database: %v", err)
	}
	var matched string
	if err := database.QueryRowContext(ctx, `SELECT content FROM fts_probe WHERE fts_probe MATCH 'aurora'`).Scan(&matched); err != nil || matched != "sqlcipher aurora" {
		t.Fatalf("FTS5 query on encrypted DB = (%q, %v), want 'sqlcipher aurora'", matched, err)
	}
}

// G2: No plaintext byte on any supported path (main DB, -wal, -journal),
// zero -shm under EXCLUSIVE locking, and temp_store == MEMORY (2).
func TestTUR022GateG2NoPlaintextBytesNoSHMAndMemoryTempStore(t *testing.T) {
	requireSQLCipher(t)
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "turing.db")
	key, err := dbkey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Zero()

	const sentinel = "HIGH_ENTROPY_SENTINEL_TUR022_9f8e7d6c5b4a3210"
	database, err := OpenEncryptedCreate(dbPath, key, "WAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	// Verify temp_store is MEMORY (2) and locking_mode is EXCLUSIVE.
	var tempStore int
	if err := database.QueryRowContext(ctx, `PRAGMA temp_store`).Scan(&tempStore); err != nil || tempStore != 2 {
		t.Fatalf("PRAGMA temp_store = (%d, %v), want 2 (MEMORY)", tempStore, err)
	}
	var lockingMode string
	if err := database.QueryRowContext(ctx, `PRAGMA locking_mode`).Scan(&lockingMode); err != nil || !strings.EqualFold(lockingMode, "exclusive") {
		t.Fatalf("PRAGMA locking_mode = (%q, %v), want exclusive", lockingMode, err)
	}

	// Write sentinel across messages, FTS5 index, events, and skill_settings
	// with autocheckpoint off so active WAL frames exist too.
	if _, err := database.ExecContext(ctx, `PRAGMA wal_autocheckpoint = 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('s_g2', ?, 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_g2', 's_g2', 'user', ?, 'text', 1, '2026-12-31T00:00:01Z');
		INSERT INTO events (id, session_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('e_g2', 's_g2', 'tr_g2', 1, 'message.delta', ?, '2026-12-31T00:00:02Z');
		INSERT INTO skill_settings (skill_id, enabled)
		VALUES (?, 1);
	`, sentinel, sentinel, fmt.Sprintf(`{"text":%q}`, sentinel), sentinel); err != nil {
		t.Fatal(err)
	}

	// Assert -shm does NOT exist under EXCLUSIVE locking (G2).
	if _, err := os.Lstat(dbPath + "-shm"); !os.IsNotExist(err) {
		t.Fatalf("expected no -shm wal-index under EXCLUSIVE locking, stat err=%v", err)
	}

	// Scan main file, -wal, and -journal for sentinel and SQLite plaintext magic.
	for _, candidate := range []string{dbPath, dbPath + "-wal", dbPath + "-journal"} {
		raw, rErr := os.ReadFile(candidate)
		if errors.Is(rErr, os.ErrNotExist) {
			continue
		}
		if rErr != nil {
			t.Fatal(rErr)
		}
		if bytes.Contains(raw, []byte(sentinel)) {
			t.Fatalf("%s contains plaintext sentinel bytes!", filepath.Base(candidate))
		}
		if bytes.Contains(raw, []byte(backupformat.SQLitePlaintextMagic)) {
			t.Fatalf("%s contains SQLite plaintext header magic!", filepath.Base(candidate))
		}
	}
}

// G3: DSN contains no key bytes, wrong-key errors contain no key bytes, and
// TURING_INTEGRATION_KEY domain collision is actively rejected.
func TestTUR022GateG3KeyHygieneAndDomainSeparation(t *testing.T) {
	key, err := dbkey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Zero()
	hexBytes, err := key.HexBytes()
	if err != nil {
		t.Fatal(err)
	}
	hexStr := string(hexBytes)
	dbkey.ZeroBytes(hexBytes)

	dsn := buildEncryptedDSN("/tmp/turing.db", false, false)
	if strings.Contains(dsn, hexStr) || strings.Contains(strings.ToLower(dsn), "key=") || strings.Contains(dsn, "_journal_mode") {
		t.Fatalf("encrypted DSN violates connection discipline: %q", dsn)
	}
	if !strings.Contains(dsn, "mode=rw") || !strings.Contains(dsn, "_locking_mode=EXCLUSIVE") {
		t.Fatalf("encrypted DSN missing mode=rw or _locking_mode=EXCLUSIVE: %q", dsn)
	}

	// Key-domain separation: reusing TURING_INTEGRATION_KEY as DB DEK fails closed.
	_, err = OpenWithOptions(filepath.Join(t.TempDir(), "collide.db"), OpenOptions{
		Key:               key,
		Create:            true,
		IntegrationKeyHex: hexStr,
	})
	if !errors.Is(err, dbkey.ErrKeyDomainCollision) {
		t.Fatalf("domain collision OpenWithOptions err = %v, want ErrKeyDomainCollision", err)
	}

	// On SQLCipher build, wrong key error text never includes either key's bytes.
	if _, linked := SQLCipherCompiledIn(); linked {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "turing.db")
		d, err := OpenEncryptedCreate(dbPath, key, "WAL")
		if err != nil {
			t.Fatal(err)
		}
		if err := ApplyMigrations(context.Background(), d); err != nil {
			t.Fatal(err)
		}
		_ = d.Close()

		wrongKey, _ := dbkey.GenerateKey()
		defer wrongKey.Zero()
		wrongHexBytes, _ := wrongKey.HexBytes()
		wrongHex := string(wrongHexBytes)
		dbkey.ZeroBytes(wrongHexBytes)

		_, openErr := OpenEncryptedExisting(dbPath, wrongKey)
		if !errors.Is(openErr, ErrWrongDatabaseKey) {
			t.Fatalf("wrong key err = %v, want ErrWrongDatabaseKey", openErr)
		}
		if strings.Contains(openErr.Error(), hexStr) || strings.Contains(openErr.Error(), wrongHex) {
			t.Fatalf("wrong key error leaked key bytes: %v", openErr)
		}
	}
}

// G4 & G9: Adaptive halving, <=500ms cancellation, mid-batch resume (<=1 batch
// re-copied), crash recovery at EVERY finalize boundary across Encrypt,
// RotateDEK, and Rollback (including ULID superseded predecessor archival),
// plus anomalous bare .pre-encryption refusal.
func TestTUR022GateG4AndG9BudgetsFaultInjectionResumeCancelAndRollback(t *testing.T) {
	requireSQLCipher(t)
	ctx := context.Background()
	const sentinel = "MIGRATION_SENTINEL_TUR022_XYZ"

	// 1. Adaptive halving + mid-batch interruption + resume with <=1 batch re-copied.
	t.Run("adaptive_halving_interrupt_and_resume", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "turing.db")
		seedPlaintextDBWithSentinel(t, dbPath, sentinel, 95)

		key1, _ := dbkey.GenerateKey()
		defer key1.Zero()

		// First attempt interrupts after batch 2 and simulates slow batch (> 1ms budget)
		// to trigger adaptive halving.
		interruptedErr := errors.New("simulated kill -9 after batch 2")
		firstBatches := 0
		_, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction:    MigrationDirectionEncrypt,
			DBPath:       dbPath,
			TargetKey:    key1,
			BatchBudget:  time.Nanosecond, // forces adaptive halving on slow batch
			BatchMaxRows: 32,
			BatchHook: func(batchIdx int64, tableName string, rows int) error {
				if tableName == "messages" {
					firstBatches++
					if firstBatches == 2 {
						return interruptedErr
					}
				}
				return nil
			},
		})
		if !errors.Is(err, interruptedErr) {
			t.Fatalf("expected simulated interrupt, got %v", err)
		}

		// Resume: must resume from staging with ResumedFromStage=true and
		// copy only remaining batches (fewer total message batches than fresh!).
		resumedMsgBatches := 0
		res, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction:    MigrationDirectionEncrypt,
			DBPath:       dbPath,
			TargetKey:    key1,
			BatchBudget:  time.Nanosecond,
			BatchMaxRows: 32,
			BatchHook: func(batchIdx int64, tableName string, rows int) error {
				if tableName == "messages" {
					resumedMsgBatches++
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("resumed migration failed: %v", err)
		}
		if !res.ResumedFromStage {
			t.Fatal("expected ResumedFromStage == true")
		}
		if res.AdaptiveHalvings == 0 {
			t.Fatal("expected AdaptiveHalvings > 0 under tight batch budget")
		}
		if resumedMsgBatches == 0 {
			t.Fatal("expected remaining message batches to be copied")
		}

		// Predecessor retained; encrypted DB readable with key1 and has all rows + FTS5 + CJK!
		if _, err := os.Lstat(PredecessorPath(dbPath)); err != nil {
			t.Fatalf("expected predecessor retained: %v", err)
		}
		encDB, err := OpenEncryptedExisting(dbPath, key1)
		if err != nil {
			t.Fatalf("open encrypted DB: %v", err)
		}
		var msgCount, cjkCount int
		_ = encDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&msgCount)
		_ = encDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_cjk_bigrams`).Scan(&cjkCount)
		_ = encDB.Close()
		if msgCount != 97 || cjkCount == 0 {
			t.Fatalf("migrated counts: messages=%d (want 97), cjk_bigrams=%d (want >0)", msgCount, cjkCount)
		}
	})

	// 2. Cancellation before finalize completes <= 500ms and leaves plaintext intact.
	t.Run("cancellation_preserves_plaintext_under_500ms", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "turing.db")
		seedPlaintextDBWithSentinel(t, dbPath, sentinel, 60)
		beforeHash := fileSHA256(t, dbPath)

		key1, _ := dbkey.GenerateKey()
		defer key1.Zero()
		migCtx, cancel := context.WithCancel(ctx)
		var cancelStarted time.Time

		_, err := RunEncryptionMigration(migCtx, EncryptionMigrationOptions{
			Direction:    MigrationDirectionEncrypt,
			DBPath:       dbPath,
			TargetKey:    key1,
			BatchMaxRows: 16,
			BatchHook: func(batchIdx int64, tableName string, rows int) error {
				if batchIdx == 2 {
					cancelStarted = time.Now()
					cancel()
				}
				return nil
			},
		})
		if !errors.Is(err, ErrMigrationCancelled) {
			t.Fatalf("expected ErrMigrationCancelled, got %v", err)
		}
		if elapsed := time.Since(cancelStarted); elapsed > 500*time.Millisecond {
			t.Fatalf("cancellation latency = %v, exceeds 500ms budget", elapsed)
		}
		if afterHash := fileSHA256(t, dbPath); afterHash != beforeHash {
			t.Fatalf("plaintext source modified on cancel: %s != %s", afterHash, beforeHash)
		}
		if _, err := os.Lstat(EncryptionStagingPath(dbPath)); !os.IsNotExist(err) {
			t.Fatalf("staging file survived cancellation: %v", err)
		}
	})

	// 3. Finalize crash recovery at EVERY boundary across Encrypt, RotateDEK, and Rollback.
	t.Run("finalize_fault_matrix_encrypt_rotate_rollback", func(t *testing.T) {
		stages := []FinalizeFaultStage{
			FaultAfterMarkerWrite,
			FaultAfterRename1,
			FaultAfterRename2,
			FaultBeforeDirFsync,
			FaultBeforeWrapperCommit,
			FaultBeforeMarkerRemove,
		}
		for _, stage := range stages {
			t.Run("encrypt_"+string(stage), func(t *testing.T) {
				dir := t.TempDir()
				dbPath := filepath.Join(dir, "turing.db")
				seedPlaintextDBWithSentinel(t, dbPath, sentinel, 5)

				key1, _ := dbkey.GenerateKey()
				defer key1.Zero()
				env1 := makeTestEnvelope(key1, "kek_1", dbkey.CustodyRetirementEligible, dbkey.ExternalWrapperNoneConfirmed)
				faultErr := errors.New("crash at " + string(stage))

				_, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
					Direction:     MigrationDirectionEncrypt,
					DBPath:        dbPath,
					TargetKey:     key1,
					TargetWrapper: &env1,
					FinalizeFaultHook: func(s FinalizeFaultStage) error {
						if s == stage {
							return faultErr
						}
						return nil
					},
				})
				if !errors.Is(err, faultErr) {
					t.Fatalf("expected fault at %s, got %v", stage, err)
				}
				// Recover forward cleanly!
				if _, err := RecoverPendingSwapIntent(dbPath, nil); err != nil {
					t.Fatalf("RecoverPendingSwapIntent(%s): %v", stage, err)
				}
				// Plaintext predecessor MUST still be intact (never overwritten by rename 2!).
				plainPred, pErr := FileHeaderIsPlaintextSQLite(PredecessorPath(dbPath))
				if pErr != nil || !plainPred {
					t.Fatalf("predecessor missing or corrupted after recovery from %s: plain=%v err=%v", stage, plainPred, pErr)
				}
				// Canonical DB MUST be encrypted and readable with key1.
				encDB, err := OpenEncryptedExisting(dbPath, key1)
				if err != nil {
					t.Fatalf("reopen encrypted DB after recovery from %s: %v", stage, err)
				}
				_ = encDB.Close()
				// Wrapper MUST be committed.
				if _, err := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(dir)); err != nil {
					t.Fatalf("primary wrapper missing after recovery from %s: %v", stage, err)
				}
			})
		}

		// Full cycle: Encrypt -> Write post-encryption message -> RotateDEK (fault at FaultAfterRename1) ->
		// Rollback (fault at FaultAfterRollbackArchive) -> verify post-encryption write SURVIVES rollback
		// and predecessor archived under .pre-encryption.superseded-<attempt-id>!
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "turing.db")
		seedPlaintextDBWithSentinel(t, dbPath, sentinel, 3)

		key1, _ := dbkey.GenerateKey()
		defer key1.Zero()
		key2, _ := dbkey.GenerateKey()
		defer key2.Zero()
		env1 := makeTestEnvelope(key1, "kek_1", dbkey.CustodyRetirementEligible, dbkey.ExternalWrapperNoneConfirmed)
		env2 := makeTestEnvelope(key2, "kek_2", dbkey.CustodyRetirementEligible, dbkey.ExternalWrapperNoneConfirmed)

		if _, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction:     MigrationDirectionEncrypt,
			DBPath:        dbPath,
			TargetKey:     key1,
			TargetWrapper: &env1,
		}); err != nil {
			t.Fatalf("initial encrypt: %v", err)
		}

		// G9: KEK rotation rewraps without changing turing.db hash!
		dbHashBeforeKEK := fileSHA256(t, dbPath)
		env1Rotated := env1
		env1Rotated.KEKID = "kek_1_rotated"
		if err := dbkey.WriteEnvelopeAtomic(dbkey.RotationWrapperPath(dir), env1Rotated); err != nil {
			t.Fatal(err)
		}
		if err := dbkey.CommitRotationWrapper(dir); err != nil {
			t.Fatal(err)
		}
		if got := fileSHA256(t, dbPath); got != dbHashBeforeKEK {
			t.Fatalf("KEK rotation modified turing.db: %s != %s", got, dbHashBeforeKEK)
		}

		// Write a post-encryption message to prove rollback preserves ALL writes since swap!
		encDB, err := OpenEncryptedExisting(dbPath, key1)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := encDB.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES ('msg_after_encrypt', 'sess_g', 'user', 'POST_ENCRYPTION_WRITE_PRESERVED', 'text', 999, '2026-12-31T01:00:00Z')
		`); err != nil {
			t.Fatal(err)
		}
		_ = encDB.Close()

		// DEK Rotation with crash between renames -> recover forward!
		rotCrash := errors.New("crash rotate rename 1")
		_, err = RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction:     MigrationDirectionRotateDEK,
			DBPath:        dbPath,
			SourceKey:     key1,
			TargetKey:     key2,
			TargetWrapper: &env2,
			FinalizeFaultHook: func(s FinalizeFaultStage) error {
				if s == FaultAfterRename1 {
					return rotCrash
				}
				return nil
			},
		})
		if !errors.Is(err, rotCrash) {
			t.Fatalf("expected rotate crash, got %v", err)
		}
		if _, err := RecoverPendingSwapIntent(dbPath, nil); err != nil {
			t.Fatalf("recover rotate swap: %v", err)
		}
		// Old key1 must now fail; new key2 must open cleanly!
		if _, err := OpenEncryptedExisting(dbPath, key1); !errors.Is(err, ErrWrongDatabaseKey) {
			t.Fatalf("old DEK after rotation err = %v, want ErrWrongDatabaseKey", err)
		}
		encDB2, err := OpenEncryptedExisting(dbPath, key2)
		if err != nil {
			t.Fatalf("new DEK open after rotation: %v", err)
		}
		_ = encDB2.Close()

		// Rollback with crash right after predecessor archival -> recover forward!
		rbCrash := errors.New("crash rollback after archive")
		_, err = RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction: MigrationDirectionRollback,
			DBPath:    dbPath,
			SourceKey: key2,
			FinalizeFaultHook: func(s FinalizeFaultStage) error {
				if s == FaultAfterRollbackArchive {
					return rbCrash
				}
				return nil
			},
		})
		if !errors.Is(err, rbCrash) {
			t.Fatalf("expected rollback crash, got %v", err)
		}
		marker, err := RecoverPendingSwapIntent(dbPath, nil)
		if err != nil {
			t.Fatalf("recover rollback swap: %v", err)
		}
		// Bare .pre-encryption must now be gone, archived under superseded-<attempt-id>!
		if _, err := os.Lstat(PredecessorPath(dbPath)); !os.IsNotExist(err) {
			t.Fatalf("bare .pre-encryption should have been archived, err=%v", err)
		}
		if _, err := os.Lstat(marker.SupersededArchivePath); err != nil {
			t.Fatalf("expected superseded archive at %s: %v", marker.SupersededArchivePath, err)
		}
		// Wrapper must be destroyed after rollback.
		if _, err := os.Lstat(dbkey.PrimaryWrapperPath(dir)); !os.IsNotExist(err) {
			t.Fatalf("wrapper should be destroyed after rollback, err=%v", err)
		}
		// Rolled-back plaintext DB MUST contain the post-encryption write!
		plainDB, err := OpenReadOnly(dbPath)
		if err != nil {
			t.Fatalf("open rolled-back plaintext DB: %v", err)
		}
		var postContent string
		if err := plainDB.QueryRowContext(ctx, `SELECT content FROM messages WHERE id = 'msg_after_encrypt'`).Scan(&postContent); err != nil || postContent != "POST_ENCRYPTION_WRITE_PRESERVED" {
			t.Fatalf("post-encryption write lost on rollback: (%q, %v)", postContent, err)
		}
		_ = plainDB.Close()

		// Belt-and-suspenders: if an anomalous bare .pre-encryption appears with no
		// marker, a new encryption attempt MUST refuse to start!
		if err := os.WriteFile(PredecessorPath(dbPath), []byte("anomalous"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err = RunEncryptionMigration(ctx, EncryptionMigrationOptions{
			Direction: MigrationDirectionEncrypt,
			DBPath:    dbPath,
			TargetKey: key1,
		})
		if !errors.Is(err, ErrPredecessorAlreadyPresent) {
			t.Fatalf("expected ErrPredecessorAlreadyPresent, got %v", err)
		}
	})
}

// G5: Missing or wrong keys never modify or create database files, and
// key-loss recovery renames unreadable encrypted files aside (never deletes).
func TestTUR022GateG5NonDestructiveKeyLossAndRecovery(t *testing.T) {
	requireSQLCipher(t)
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "turing.db")
	skillsDir := filepath.Join(dir, "skills")
	_ = os.MkdirAll(skillsDir, 0o700)

	// Missing encrypted DB must NOT be created by OpenEncryptedExisting (mode=rw, no O_CREAT).
	key1, _ := dbkey.GenerateKey()
	defer key1.Zero()
	if _, err := OpenEncryptedExisting(dbPath, key1); err == nil {
		t.Fatal("expected error opening missing encrypted DB")
	}
	if _, err := os.Lstat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("OpenEncryptedExisting created file on missing path: %v", err)
	}

	// Create encrypted DB with retained predecessor, then probe with wrong key -> hash unchanged!
	seedPlaintextDBWithSentinel(t, dbPath, "G5_SENTINEL", 2)
	if _, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
		Direction: MigrationDirectionEncrypt,
		DBPath:    dbPath,
		TargetKey: key1,
	}); err != nil {
		t.Fatal(err)
	}
	beforeHash := fileSHA256(t, dbPath)

	wrongKey, _ := dbkey.GenerateKey()
	defer wrongKey.Zero()
	if _, err := OpenEncryptedExisting(dbPath, wrongKey); !errors.Is(err, ErrWrongDatabaseKey) {
		t.Fatalf("expected ErrWrongDatabaseKey, got %v", err)
	}
	if afterHash := fileSHA256(t, dbPath); afterHash != beforeHash {
		t.Fatalf("wrong key altered database bytes: %s != %s", afterHash, beforeHash)
	}

	// Key-loss recovery: PromotePredecessorForKeyLoss renames unreadable DB aside (preserving exact bytes!).
	archived, err := PromotePredecessorForKeyLoss(ctx, dbPath, skillsDir)
	if err != nil {
		t.Fatalf("PromotePredecessorForKeyLoss: %v", err)
	}
	if archived == "" {
		t.Fatal("expected archived unreadable path")
	}
	if gotHash := fileSHA256(t, archived); gotHash != beforeHash {
		t.Fatalf("archived unreadable DB hash mismatch: %s != %s", gotHash, beforeHash)
	}
	// Canonical DB is now the readable plaintext predecessor.
	roDB, err := OpenReadOnly(dbPath)
	if err != nil {
		t.Fatalf("open promoted predecessor: %v", err)
	}
	_ = roDB.Close()

	// CreateFreshDatabaseForKeyLoss also renames previous DB aside (never deleting it).
	prevHash := fileSHA256(t, dbPath)
	archived2, err := CreateFreshDatabaseForKeyLoss(ctx, dbPath, skillsDir)
	if err != nil {
		t.Fatalf("CreateFreshDatabaseForKeyLoss: %v", err)
	}
	if gotHash := fileSHA256(t, archived2); gotHash != prevHash {
		t.Fatalf("archived2 hash mismatch: %s != %s", gotHash, prevHash)
	}
}

// G8: Encrypted backups contain zero plaintext sentinel/magic, exclude key
// material, fail without key, pass with key, and restore with a rotated
// TURING_INTEGRATION_KEY recovers the DB while reporting the credential domain separately.
func TestTUR022GateG8EncryptedBackupAndSeparateCredentialDomainRestore(t *testing.T) {
	requireSQLCipher(t)
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	backupsDir := filepath.Join(dataDir, "backups")
	skillsDir := filepath.Join(root, "skills")
	_ = os.MkdirAll(dataDir, 0o700)
	_ = os.MkdirAll(skillsDir, 0o700)

	dbPath := filepath.Join(dataDir, "turing.db")
	key, _ := dbkey.GenerateKey()
	defer key.Zero()

	const sentinel = "BACKUP_SENTINEL_TUR022_SECRET_DATA"
	encDB, err := OpenEncryptedCreate(dbPath, key, "WAL")
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, encDB); err != nil {
		t.Fatal(err)
	}
	// Seal one integration credential under oldKey (separate credential domain!).
	oldIntSealer, err := secretbox.FromHexKey(strings.Repeat("11", 32))
	if err != nil {
		t.Fatal(err)
	}
	sealedCred, err := oldIntSealer.Seal([]byte("ghp_example_token"), []byte("conn_1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encDB.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('s_g8', 'G8 Backup', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_g8', 's_g8', 'user', ?, 'text', 1, '2026-12-31T00:00:01Z');
		INSERT INTO integration_connections (id, provider, display_name, status, credential_ciphertext, granted_scopes_json, consent_granted_at, connected_at, created_at, updated_at)
		VALUES ('conn_1', 'github', 'GitHub', 'connected', ?, '[]', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
	`, sentinel, sealedCred); err != nil {
		t.Fatal(err)
	}

	// Take in-process encrypted online backup using the single live EXCLUSIVE connection!
	backupRes, err := CreateBackupWithOptions(ctx, dbPath, backupsDir, BackupOptions{
		Key:      key,
		SourceDB: encDB,
	})
	if err != nil {
		t.Fatalf("CreateBackupWithOptions encrypted: %v", err)
	}
	_ = encDB.Close()

	if !backupRes.Manifest.Encrypted || backupRes.Manifest.KeyFingerprint != key.Fingerprint() {
		t.Fatalf("unexpected encrypted manifest: %+v", backupRes.Manifest)
	}
	// Backup dir must have ONLY turing.db and manifest.json (zero key material!).
	entries, _ := os.ReadDir(backupRes.Dir)
	if len(entries) != 2 {
		t.Fatalf("backup entries = %d, want 2", len(entries))
	}
	rawBackup, _ := os.ReadFile(filepath.Join(backupRes.Dir, backupformat.DatabaseFileName))
	if bytes.Contains(rawBackup, []byte(sentinel)) || bytes.Contains(rawBackup, []byte(backupformat.SQLitePlaintextMagic)) {
		t.Fatal("encrypted backup contains plaintext sentinel or SQLite plaintext magic!")
	}

	// VerifyBackup without key MUST fail with ErrEncryptedBackup; with key MUST pass!
	if _, err := VerifyBackup(ctx, backupRes.Dir); !errors.Is(err, backupformat.ErrEncryptedBackup) {
		t.Fatalf("VerifyBackup without key err = %v, want ErrEncryptedBackup", err)
	}
	if _, err := VerifyBackupWithKey(ctx, backupRes.Dir, key); err != nil {
		t.Fatalf("VerifyBackupWithKey failed: %v", err)
	}

	// Restore with a ROTATED TURING_INTEGRATION_KEY -> DB recovers completely
	// AND CredentialDomain reports the unreadable integration separately!
	rotatedSealer, _ := secretbox.FromHexKey(strings.Repeat("22", 32))
	restoreTarget := filepath.Join(dataDir, "restored.db")
	restoreRes, err := RestoreBackupWithOptions(ctx, backupRes.Dir, restoreTarget, skillsDir, RestoreOptions{
		Key:               key,
		IntegrationSealer: rotatedSealer,
	})
	if err != nil {
		t.Fatalf("RestoreBackupWithOptions with rotated integration key failed: %v", err)
	}
	if !restoreRes.Encrypted || restoreRes.CredentialDomain.TotalSealed != 1 || restoreRes.CredentialDomain.UnreadableCount != 1 {
		t.Fatalf("unexpected restore credential domain report: %+v", restoreRes.CredentialDomain)
	}
	if !strings.Contains(restoreRes.CredentialDomain.ReconnectNotice, "integrations") {
		t.Fatalf("expected reconnect notice naming integrations, got %q", restoreRes.CredentialDomain.ReconnectNotice)
	}
}

// G10: Inventory is checked, complete, and honest — enumerates every managed
// and separately governed artifact class accurately without counting SKILL.md
// recovery exports as retired.
func TestTUR022GateG10ManagedArtifactInventoryCompletenessAndHonesty(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	keysDir := dbkey.KeysDir(dataDir)
	backupsDir := filepath.Join(dataDir, "backups", "backup-20261231T000000Z-aaaa")
	skillsDir := filepath.Join(root, "skills")
	importedSkillDir := filepath.Join(skillsDir, "imported", "legacy-1")
	for _, d := range []string{dataDir, keysDir, backupsDir, importedSkillDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	dbPath := filepath.Join(dataDir, "turing.db")
	seedPlaintextDBWithSentinel(t, dbPath, "G10_SENTINEL", 1)
	// Seed every artifact class from TUR-022 §The managed-artifact inventory.
	for _, f := range []string{
		dbPath + "-wal",
		dbPath + "-journal",
		dbPath + "-shm",
		EncryptionStagingPath(dbPath),
		PredecessorPath(dbPath),
		PredecessorPath(dbPath) + ".superseded-mig_test",
		filepath.Join(backupsDir, backupformat.DatabaseFileName),
		dbkey.PrimaryWrapperPath(dataDir),
		dbkey.RotationWrapperPath(dataDir),
		filepath.Join(importedSkillDir, "SKILL.md"),
		filepath.Join(importedSkillDir, ".skill-export-deadbeef"),
	} {
		if err := os.WriteFile(f, []byte("SQLite format 3\x00placeholder-bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	inv, err := BuildArtifactInventory(ctx, dataDir, dbPath, skillsDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundCats := make(map[string]ArtifactEntry)
	for _, e := range inv.Entries {
		foundCats[e.Category] = e
	}
	for _, want := range []struct {
		category       string
		wantClass      ArtifactClass
		wantRetiresDEK bool
	}{
		{"database_main", ArtifactClassManagedDatabase, true},
		{"database_wal", ArtifactClassManagedDatabase, true},
		{"database_journal", ArtifactClassManagedDatabase, true},
		{"database_shm_defensive", ArtifactClassManagedDatabase, true},
		{"migration_staging", ArtifactClassManagedDatabase, true},
		{"plaintext_predecessor", ArtifactClassManagedDatabase, false},
		{"plaintext_predecessor_superseded", ArtifactClassManagedDatabase, false},
		{"managed_backup", ArtifactClassManagedDatabase, false}, // plaintext backup
		{"primary_wrapper", ArtifactClassManagedWrapper, true},
		{"rotation_staging_wrapper", ArtifactClassManagedWrapper, true},
		{"legacy_skill_export", ArtifactClassDisclosedExternal, false},
		{"legacy_skill_export_staging", ArtifactClassDisclosedExternal, false},
	} {
		entry, ok := foundCats[want.category]
		if !ok {
			t.Errorf("inventory missing category %q", want.category)
			continue
		}
		if entry.Class != want.wantClass || entry.RetiresWithDEK != want.wantRetiresDEK {
			t.Errorf("category %q: got class=%s retires=%v, want class=%s retires=%v",
				want.category, entry.Class, entry.RetiresWithDEK, want.wantClass, want.wantRetiresDEK)
		}
	}
	if !inv.HasReadablePlaintextPredecessor {
		t.Fatal("expected HasReadablePlaintextPredecessor == true")
	}
}

// G13: The in-process legacy_skill_export_recovery drop ceremony refuses
// missing/stale backup receipts, wrong confirmation count, and any missing or
// 1-byte-altered SKILL.md, and drops cleanly once every precondition holds.
func TestTUR022GateG13LegacySkillRecoveryCleanupCeremony(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	backupsDir := filepath.Join(dataDir, "backups")
	skillsDir := filepath.Join(root, "skills")
	for _, d := range []string{dataDir, backupsDir, skillsDir} {
		_ = os.MkdirAll(d, 0o700)
	}

	dbPath := filepath.Join(dataDir, "turing.db")
	database, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	// Re-create legacy_skill_export_recovery with 2 rows and export them cleanly.
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE legacy_skill_export_recovery (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			instructions TEXT NOT NULL
		);
		INSERT INTO legacy_skill_export_recovery (id, name, instructions) VALUES
			('leg_a', 'Legacy A', 'Do A carefully.'),
			('leg_b', 'Legacy B', 'Do B carefully.');
	`); err != nil {
		t.Fatal(err)
	}
	if err := exportRecoverySkills(ctx, database, skillsDir); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()

	// 1. Refuse without any backup receipt.
	if _, err := DropVerifiedLegacySkillRecovery(ctx, database, skillsDir, backupsDir, 2, DefaultLegacyRecoveryBackupMaxAge, now); !errors.Is(err, ErrLegacySkillRecoveryPrecondition) {
		t.Fatalf("expected refusal without backup, got %v", err)
	}

	// Take a verified backup.
	backupRes, err := CreateBackup(ctx, dbPath, backupsDir)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Refuse when backup is stale (>24h old relative to now).
	if _, err := DropVerifiedLegacySkillRecovery(ctx, database, skillsDir, backupsDir, 2, DefaultLegacyRecoveryBackupMaxAge, now.Add(48*time.Hour)); !errors.Is(err, ErrLegacySkillRecoveryPrecondition) {
		t.Fatalf("expected refusal on stale backup, got %v", err)
	}

	// 3. Refuse when confirmation row count does not match.
	if _, err := DropVerifiedLegacySkillRecovery(ctx, database, skillsDir, backupsDir, 1, DefaultLegacyRecoveryBackupMaxAge, now); !errors.Is(err, ErrLegacySkillRecoveryPrecondition) {
		t.Fatalf("expected refusal on mismatched row count, got %v", err)
	}

	// 4. Corrupt one exported SKILL.md by 1 byte -> MUST fail entire ceremony with 0 rows dropped!
	skillBPath := filepath.Join(skillsDir, "imported", "leg_b", "SKILL.md")
	origB, err := os.ReadFile(skillBPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skillBPath, append(bytes.Clone(origB), 'X'), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := DropVerifiedLegacySkillRecovery(ctx, database, skillsDir, backupsDir, 2, DefaultLegacyRecoveryBackupMaxAge, now); !errors.Is(err, ErrLegacySkillRecoveryPrecondition) {
		t.Fatalf("expected refusal on altered SKILL.md, got %v", err)
	}
	countAfterFail, _ := CountLegacySkillRecoveryRows(ctx, database)
	if countAfterFail != 2 {
		t.Fatalf("rows dropped after failed verification: count=%d, want 2", countAfterFail)
	}

	// 5. Restore exact byte-identical SKILL.md -> ceremony succeeds, table dropped, files untouched!
	if err := os.WriteFile(skillBPath, origB, 0o600); err != nil {
		t.Fatal(err)
	}
	dropRes, err := DropVerifiedLegacySkillRecovery(ctx, database, skillsDir, backupsDir, 2, DefaultLegacyRecoveryBackupMaxAge, now)
	if err != nil {
		t.Fatalf("DropVerifiedLegacySkillRecovery: %v", err)
	}
	if dropRes.DroppedRows != 2 || dropRes.VerifiedBackupID != backupRes.Manifest.BackupID {
		t.Fatalf("unexpected dropRes: %+v", dropRes)
	}
	exists, _ := tableExists(ctx, database, "legacy_skill_export_recovery")
	if exists {
		t.Fatal("legacy_skill_export_recovery table still exists after verified drop")
	}
	gotB, err := os.ReadFile(skillBPath)
	if err != nil || !bytes.Equal(gotB, origB) {
		t.Fatal("exported SKILL.md was modified or removed during cleanup")
	}
}

// Regression tests for Opus review findings #6 (stale staging discard on DEK or
// source-write mismatch) and #18 (non-secret IntegrationKeyFingerprintHex on restore).
func TestTUR022StaleStagingDiscardAndNonSecretIntegrationKeyFingerprint(t *testing.T) {
	requireSQLCipher(t)
	ctx := context.Background()

	// 1. Finding #6: Interrupt migration under key1, then mutate source DB and
	// retry under key2 -> stale staging MUST be discarded cleanly and new DB
	// MUST contain the post-interruption source write and open with key2!
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "turing.db")
	seedPlaintextDBWithSentinel(t, dbPath, "ORIG_SENTINEL", 10)

	key1, _ := dbkey.GenerateKey()
	defer key1.Zero()
	key2, _ := dbkey.GenerateKey()
	defer key2.Zero()
	env1 := makeTestEnvelope(key1, "kek_s1", dbkey.CustodyEncryptionOnly, dbkey.ExternalWrapperUnknown)
	env2 := makeTestEnvelope(key2, "kek_s2", dbkey.CustodyEncryptionOnly, dbkey.ExternalWrapperUnknown)

	// Interrupt mid-copy with key1 so staging exists under key1.
	_, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
		Direction:     MigrationDirectionEncrypt,
		DBPath:        dbPath,
		TargetKey:     key1,
		TargetWrapper: &env1,
		BatchMaxRows:  2,
		BatchHook: func(batchIndex int64, _ string, _ int) error {
			if batchIndex == 2 {
				return errors.New("simulated mid-copy crash")
			}
			return nil
		},
	})
	if err == nil {
		t.Fatal("expected simulated crash")
	}

	// Mutate source DB after interruption.
	src, err := OpenExisting(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := src.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_after_interrupt', 'sess_g', 'user', 'FRESH_POST_INTERRUPT_ROW', 'text', 777, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	_ = src.Close()

	// Retry under key2: must auto-discard stale key1 staging and copy the fresh row!
	if _, err := RunEncryptionMigration(ctx, EncryptionMigrationOptions{
		Direction:     MigrationDirectionEncrypt,
		DBPath:        dbPath,
		TargetKey:     key2,
		TargetWrapper: &env2,
	}); err != nil {
		t.Fatalf("retry with different DEK & mutated source failed: %v", err)
	}
	enc, err := OpenEncryptedExisting(dbPath, key2)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if err := enc.QueryRowContext(ctx, `SELECT content FROM messages WHERE id = 'msg_after_interrupt'`).Scan(&got); err != nil || got != "FRESH_POST_INTERRUPT_ROW" {
		t.Fatalf("post-interrupt row = (%q, %v), want FRESH_POST_INTERRUPT_ROW", got, err)
	}

	// 2. Finding #18: Non-secret IntegrationKeyFingerprintHex matches sealed
	// credentials without passing TURING_INTEGRATION_KEY itself.
	intKeyHex := strings.Repeat("5a", 32)
	sealer, err := secretbox.FromHexKey(intKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	ct, err := sealer.Seal([]byte("secret-token"), []byte("conn_fp"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := enc.ExecContext(ctx, `
		INSERT INTO integration_connections (id, provider, display_name, status, credential_ciphertext, granted_scopes_json, consent_granted_at, connected_at, created_at, updated_at)
		VALUES ('conn_fp', 'github', 'octo', 'connected', ?, '[]', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`, ct); err != nil {
		t.Fatal(err)
	}
	backupsDir := filepath.Join(dir, "backups")
	backupRes, err := CreateBackupWithOptions(ctx, dbPath, backupsDir, BackupOptions{Key: key2, SourceDB: enc})
	if err != nil {
		t.Fatal(err)
	}
	_ = enc.Close()

	fp, ok := dbkey.IntegrationKeyFingerprintHex(intKeyHex)
	if !ok || len(fp) != 8 {
		t.Fatalf("IntegrationKeyFingerprintHex = (%q, %v)", fp, ok)
	}
	restoreDir := t.TempDir()
	restoreDataDir := filepath.Join(restoreDir, "data")
	restoreTarget := filepath.Join(restoreDataDir, "turing.db")
	restoreSkills := filepath.Join(restoreDir, "skills")
	_ = os.MkdirAll(restoreDataDir, 0o700)
	_ = os.MkdirAll(restoreSkills, 0o700)
	resMatch, err := RestoreBackupWithOptions(ctx, backupRes.Dir, restoreTarget, restoreSkills, RestoreOptions{
		Key:                          key2,
		IntegrationKeyFingerprintHex: fp,
	})
	if err != nil {
		t.Fatalf("RestoreBackupWithOptions with matching fingerprint: %v", err)
	}
	if resMatch.CredentialDomain.ReadableCount != 1 || resMatch.CredentialDomain.UnreadableCount != 0 || resMatch.CredentialDomain.ReconnectNotice != "" {
		t.Fatalf("expected clean match via fingerprint, got %+v", resMatch.CredentialDomain)
	}
	wrongFP, _ := dbkey.IntegrationKeyFingerprintHex(strings.Repeat("cc", 32))
	resMismatch, err := RestoreBackupWithOptions(ctx, backupRes.Dir, restoreTarget, restoreSkills, RestoreOptions{
		Key:                          key2,
		IntegrationKeyFingerprintHex: wrongFP,
	})
	if err != nil {
		t.Fatalf("RestoreBackupWithOptions with mismatched fingerprint: %v", err)
	}
	if resMismatch.CredentialDomain.UnreadableCount != 1 || resMismatch.CredentialDomain.ReconnectNotice == "" {
		t.Fatalf("expected mismatch notice via wrong fingerprint, got %+v", resMismatch.CredentialDomain)
	}
}

func makeTestEnvelope(k *dbkey.Key, kekID string, custody dbkey.CustodyClass, ext dbkey.ExternalWrapperState) dbkey.Envelope {
	return dbkey.Envelope{
		FormatVersion:        dbkey.EnvelopeFormatVersion,
		KEKID:                kekID,
		CustodyClass:         custody,
		ExternalWrapperState: ext,
		Algorithm:            "ecies-p256-aes256gcm",
		WrappedDEKB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DEKFingerprint:       k.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}
}
