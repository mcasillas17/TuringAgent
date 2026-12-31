package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/export"
)

func runSubcommand(t *testing.T, subcommand string, environ []string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := servicecmd.Main([]string{subcommand}, environ, checks, failServe(t), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// Spec section 25 (TUR-016c): check-database with DATABASE_PATH or SKILLS_ROOT
// unset or empty must exit 2 before opening or creating any file.
func TestCheckDatabaseExits2WhenRequiredEnvIsMissingOrEmpty(t *testing.T) {
	tempDir := t.TempDir()
	absentDB := filepath.Join(tempDir, "never-created.db")
	skillsDir := filepath.Join(tempDir, "skills")

	for _, tc := range []struct {
		name    string
		environ []string
	}{
		{name: "both unset", environ: nil},
		{name: "DATABASE_PATH unset", environ: []string{"SKILLS_ROOT=" + skillsDir}},
		{name: "SKILLS_ROOT unset", environ: []string{"DATABASE_PATH=" + absentDB}},
		{name: "DATABASE_PATH empty", environ: []string{"DATABASE_PATH=", "SKILLS_ROOT=" + skillsDir}},
		{name: "SKILLS_ROOT empty", environ: []string{"DATABASE_PATH=" + absentDB, "SKILLS_ROOT="}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runSubcommand(t, "check-database", tc.environ)
			if code != 2 || stdout != "" {
				t.Fatalf("code = %d, stdout = %q, stderr = %q; want exit 2 and empty stdout", code, stdout, stderr)
			}
			if _, err := os.Stat(absentDB); !os.IsNotExist(err) {
				t.Fatalf("check-database touched %s on exit 2: %v", absentDB, err)
			}
		})
	}
}

func TestCheckDatabasePassesCleanAndFailsForeignKeyViolationWithContentFreeReport(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "turing.db")
	skillsDir := filepath.Join(dir, "skills")
	if err := os.MkdirAll(skillsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	const secretRowText = "PRIVATE_CANARY_ROW_TEXT_NEVER_IN_REPORT"
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('s1', 'Private Chat', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m1', 's1', 'user', ?, 'text', 1, '2026-12-31T00:00:00Z');
	`, secretRowText); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	environ := []string{"DATABASE_PATH=" + dbPath, "SKILLS_ROOT=" + skillsDir}
	code, stdout, stderr := runSubcommand(t, "check-database", environ)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "database check passed") {
		t.Fatalf("clean check-database failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if strings.Contains(stdout+stderr, secretRowText) || strings.Contains(stdout+stderr, "Private Chat") {
		t.Fatalf("check-database report leaked row content: stdout=%q stderr=%q", stdout, stderr)
	}

	// Seed a foreign-key violation and confirm check-database fails without leaking row text.
	database, err = db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_bad', 'missing_sess', 'user', ?, 'text', 1, '2026-12-31T00:00:01Z')
	`, secretRowText); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	code, stdout, stderr = runSubcommand(t, "check-database", environ)
	if code != 1 || !strings.Contains(stderr, "foreign_keys") {
		t.Fatalf("fk-broken check-database: code=%d stdout=%q stderr=%q; want exit 1 naming foreign_keys", code, stdout, stderr)
	}
	if strings.Contains(stdout+stderr, secretRowText) {
		t.Fatalf("failed check-database report leaked row content: stdout=%q stderr=%q", stdout, stderr)
	}
}

func TestCheckBackupRestoreAndExportSubcommandsEndToEnd(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	backupsDir := filepath.Join(dataDir, "backups")
	skillsDir := filepath.Join(root, "skills")
	memoryDir := filepath.Join(root, "memory")
	for _, d := range []string{dataDir, skillsDir, filepath.Join(memoryDir, "beliefs")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(memoryDir, "persona.md"), []byte("# Persona\nBe concise.\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(dataDir, "turing.db")
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_e2e', 'Backup E2E', 'active', '2026-12-31T01:00:00Z', '2026-12-31T01:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_e2e', 'sess_e2e', 'user', 'Persist me safely', 'text', 1, '2026-12-31T01:00:01Z');
	`); err != nil {
		t.Fatal(err)
	}
	_ = database.Close()

	// 1. check-backup create
	code, stdout, stderr := runSubcommand(t, "check-backup", []string{
		"BACKUP_ACTION=create",
		"DATABASE_PATH=" + dbPath,
		"BACKUP_ROOT=" + backupsDir,
	})
	if code != 0 || stderr != "" {
		t.Fatalf("check-backup create: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	var backupID string
	for _, line := range strings.Split(stdout, "\n") {
		if after, ok := strings.CutPrefix(line, "backup_id: "); ok {
			backupID = strings.TrimSpace(after)
		}
	}
	if backupID == "" {
		t.Fatalf("check-backup create did not report backup_id: %q", stdout)
	}
	backupDir := filepath.Join(backupsDir, backupID)

	// 2. check-backup verify
	code, stdout, stderr = runSubcommand(t, "check-backup", []string{
		"BACKUP_ACTION=verify",
		"BACKUP_DIR=" + backupDir,
	})
	if code != 0 || stderr != "" || !strings.Contains(stdout, "(verified)") {
		t.Fatalf("check-backup verify: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 3. check-restore onto a fresh private target directory
	restoredDir := filepath.Join(root, "restored-data")
	if err := os.MkdirAll(restoredDir, 0o700); err != nil {
		t.Fatal(err)
	}
	restoredPath := filepath.Join(restoredDir, "restored.db")
	code, stdout, stderr = runSubcommand(t, "check-restore", []string{
		"BACKUP_DIR=" + backupDir,
		"DATABASE_PATH=" + restoredPath,
		"SKILLS_ROOT=" + skillsDir,
	})
	if code != 0 || stderr != "" || !strings.Contains(stdout, "database restored and verified") {
		t.Fatalf("check-restore: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// 4. check-export from the restored DB + memory vault
	exportPath := filepath.Join(root, "out.jsonl")
	code, stdout, stderr = runSubcommand(t, "check-export", []string{
		"DATABASE_PATH=" + restoredPath,
		"MEMORY_ROOT=" + memoryDir,
		"EXPORT_OUTPUT_PATH=" + exportPath,
	})
	if code != 0 || stderr != "" || !strings.Contains(stdout, "export completed") {
		t.Fatalf("check-export: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if strings.Contains(stdout, "Persist me safely") || strings.Contains(stdout, "Be concise") {
		t.Fatalf("check-export stdout leaked user content: %q", stdout)
	}
	file, err := os.Open(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	parsed, err := export.ReadStream(file, export.Handlers{})
	if err != nil {
		t.Fatalf("ReadStream exported file: %v", err)
	}
	if parsed.Sessions != 1 || parsed.Messages != 1 || parsed.MemoryFiles != 1 {
		t.Fatalf("exported summary = %+v, want 1 session, 1 message, 1 memory file", parsed)
	}
}

func TestCheckExportDoesNotCreateAnEmptyDatabaseWhenMissing(t *testing.T) {
	dir := t.TempDir()
	missingDB := filepath.Join(dir, "never-created.db")
	exportPath := filepath.Join(dir, "out.jsonl")

	code, _, stderr := runSubcommand(t, "check-export", []string{
		"DATABASE_PATH=" + missingDB,
		"EXPORT_INCLUDE_SESSIONS=true",
		"EXPORT_INCLUDE_MEMORY=false",
		"EXPORT_OUTPUT_PATH=" + exportPath,
	})
	if code != 1 || stderr == "" {
		t.Fatalf("code=%d stderr=%q, want exit 1 on missing database", code, stderr)
	}
	if _, err := os.Stat(missingDB); !os.IsNotExist(err) {
		t.Fatalf("check-export created an empty database at %s: %v", missingDB, err)
	}
}
