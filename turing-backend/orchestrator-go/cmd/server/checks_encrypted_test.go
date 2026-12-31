package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
)

func runSubcommandWithStdin(t *testing.T, subcommand string, environ []string, stdin string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := servicecmd.MainWithIO([]string{subcommand}, environ, checks, failServe(t), strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// TUR-022 + TUR-016c offline stdin key channel end-to-end across check-database,
// check-backup (create & verify), check-restore, and check-export.
func TestOfflineChecksAcceptEncryptedDatabaseKeyViaStdinAndNeverLeakKey(t *testing.T) {
	if _, linked := db.SQLCipherCompiledIn(); !linked {
		t.Skip("SQLCipher is not linked in this build flavor (run with -tags sqlite_fts5,libsqlite3)")
	}
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	backupsDir := filepath.Join(dataDir, "backups")
	skillsDir := filepath.Join(root, "skills")
	exportPath := filepath.Join(root, "export.jsonl")
	for _, d := range []string{dataDir, backupsDir, skillsDir} {
		_ = os.MkdirAll(d, 0o700)
	}

	key, err := dbkey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Zero()
	hexBytes, _ := key.HexBytes()
	hexKey := string(hexBytes)
	dbkey.ZeroBytes(hexBytes)

	dbPath := filepath.Join(dataDir, "turing.db")
	encDB, err := db.OpenEncryptedCreate(dbPath, key, "WAL")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrationsWithSkillsRoot(ctx, encDB, skillsDir); err != nil {
		t.Fatal(err)
	}
	if _, err := encDB.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('s_enc', 'Encrypted Offline', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_enc', 's_enc', 'user', 'PRIVATE_ENCRYPTED_ROW', 'text', 1, '2026-12-31T00:00:01Z');
	`); err != nil {
		t.Fatal(err)
	}
	_ = encDB.Close()

	// 1. check-database without stdin key MUST fail closed!
	code, stdout, stderr := runSubcommand(t, "check-database", []string{
		"DATABASE_PATH=" + dbPath,
		"SKILLS_ROOT=" + skillsDir,
	})
	if code != 1 || strings.Contains(stdout+stderr, hexKey) {
		t.Fatalf("check-database without key: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 2. check-database with stdin key MUST pass, report encrypted=true, and leak zero key or row content!
	code, stdout, stderr = runSubcommandWithStdin(t, "check-database", []string{
		"DATABASE_PATH=" + dbPath,
		"SKILLS_ROOT=" + skillsDir,
	}, hexKey+"\n")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "encrypted=true") {
		t.Fatalf("check-database with stdin key: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if strings.Contains(stdout+stderr, hexKey) || strings.Contains(stdout+stderr, "PRIVATE_ENCRYPTED_ROW") {
		t.Fatalf("check-database leaked key or row content: %q %q", stdout, stderr)
	}

	// 3. check-backup create with stdin key -> encrypted backup!
	code, stdout, stderr = runSubcommandWithStdin(t, "check-backup", []string{
		"BACKUP_ACTION=create",
		"DATABASE_PATH=" + dbPath,
		"BACKUP_ROOT=" + backupsDir,
	}, hexKey+"\n")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "encrypted: true") {
		t.Fatalf("check-backup create encrypted: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	var backupID string
	for _, line := range strings.Split(stdout, "\n") {
		if after, ok := strings.CutPrefix(line, "backup_id: "); ok {
			backupID = strings.TrimSpace(after)
		}
	}
	backupDir := filepath.Join(backupsDir, backupID)

	// 4. check-backup verify with stdin key passes; without key fails.
	if code, _, _ := runSubcommand(t, "check-backup", []string{"BACKUP_ACTION=verify", "BACKUP_DIR=" + backupDir}); code != 1 {
		t.Fatalf("verify encrypted backup without key code=%d, want 1", code)
	}
	code, stdout, stderr = runSubcommandWithStdin(t, "check-backup", []string{
		"BACKUP_ACTION=verify",
		"BACKUP_DIR=" + backupDir,
	}, hexKey+"\n")
	if code != 0 || stderr != "" || strings.Contains(stdout+stderr, hexKey) {
		t.Fatalf("verify encrypted backup with key: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 5. check-restore with stdin key passes!
	restoredPath := filepath.Join(dataDir, "restored.db")
	code, stdout, stderr = runSubcommandWithStdin(t, "check-restore", []string{
		"BACKUP_DIR=" + backupDir,
		"DATABASE_PATH=" + restoredPath,
		"SKILLS_ROOT=" + skillsDir,
	}, hexKey+"\n")
	if code != 0 || !strings.Contains(stdout, "encrypted: true") || strings.Contains(stdout+stderr, hexKey) {
		t.Fatalf("check-restore encrypted: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 6. check-export with stdin key passes!
	code, stdout, stderr = runSubcommandWithStdin(t, "check-export", []string{
		"EXPORT_OUTPUT_PATH=" + exportPath,
		"EXPORT_INCLUDE_SESSIONS=true",
		"EXPORT_INCLUDE_MEMORY=false",
		"DATABASE_PATH=" + restoredPath,
	}, hexKey+"\n")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "sessions: 1") || strings.Contains(stdout+stderr, hexKey) {
		t.Fatalf("check-export encrypted: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}
