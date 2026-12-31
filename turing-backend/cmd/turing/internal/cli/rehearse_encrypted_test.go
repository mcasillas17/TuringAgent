package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
)

func seedEncryptedBackupFixture(t *testing.T, backendDir string) string {
	t.Helper()
	backupID := "backup-20261231T000000Z-enc1"
	dir := filepath.Join(backendDir, "data", "backups", backupID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Non-plaintext SQLite ciphertext bytes.
	cipherBytes := []byte("CIPHERTEXT_PAGES_NO_SQLITE_MAGIC_0123456789abcdef")
	dbFile := filepath.Join(dir, backupformat.DatabaseFileName)
	if err := os.WriteFile(dbFile, cipherBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(cipherBytes)
	manifest := backupformat.Manifest{
		FormatVersion:     backupformat.FormatVersion,
		BackupID:          backupID,
		CreatedAt:         "2026-12-31T00:00:00Z",
		Encrypted:         true,
		KeyFingerprint:    "01234567",
		DatabaseFile:      backupformat.DatabaseFileName,
		DatabaseSizeBytes: int64(len(cipherBytes)),
		DatabaseSHA256:    hex.EncodeToString(sum[:]),
		SchemaVersion:     "0054",
		MigrationCount:    54,
		Verified:          true,
		VerifiedAt:        "2026-12-31T00:00:01Z",
	}
	raw, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, backupformat.ManifestFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return backupID
}

func newEncryptedRehearseHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.AvailableSpace = func(string) (uint64, error) { return 1 << 30, nil }
	scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")
	return h
}

// TUR-022 + TUR-016c: `./turing rehearse` refuses encrypted backups without
// --key-stdin (before copying!), and with --key-stdin pipes the DEK strictly
// over stdin (-i) with ZERO key bytes in argv or env vars while keeping the
// exact two injected env vars (DATABASE_PATH and SKILLS_ROOT).
func TestRehearseEncryptedBackupUsesStdinKeyChannelWithZeroArgvOrEnvSecrets(t *testing.T) {
	keyHex := strings.Repeat("cd", 32)
	h := newEncryptedRehearseHarness(t)
	backupID := seedEncryptedBackupFixture(t, h.BackendDir)

	// 1. Without --key-stdin: refused before copying!
	code := h.run("rehearse", "--backup", backupID)
	if code != 1 || !strings.Contains(h.errOut.String(), "--key-stdin") {
		t.Fatalf("rehearse without --key-stdin: code=%d stderr=%q", code, h.errOut.String())
	}
	leftovers, _ := listRehearsalSubdirs(h.rehearseRoot())
	if len(leftovers) != 0 {
		t.Fatalf("refused encrypted rehearse created scratch dirs: %v", leftovers)
	}

	// 2. With --key-stdin: streams key strictly via Stdin with -i and exact 2 env vars!
	var capturedCmd host.Command
	var capturedStdin string
	h2 := newEncryptedRehearseHarness(t)
	seedEncryptedBackupFixture(t, h2.BackendDir)
	h2.Stdin = strings.NewReader(keyHex + "\n")
	h2.runner.onFunc(func(c host.Command) bool {
		return c.Name == "docker" && len(c.Args) > 0 && c.Args[0] == "run"
	}, func(c host.Command) fakeReply {
		capturedCmd = c
		if c.Stdin != nil {
			b, _ := io.ReadAll(c.Stdin)
			capturedStdin = string(b)
		}
		return fakeReply{
			code:   0,
			stdout: "database check passed\n",
		}
	})

	code = h2.run("rehearse", "--backup", backupID, "--key-stdin")
	if code != 0 {
		t.Fatalf("rehearse --key-stdin: code=%d stdout=%q stderr=%q", code, h2.out.String(), h2.errOut.String())
	}
	if !slices.Contains(capturedCmd.Args, "-i") {
		t.Fatalf("docker run args missing -i for stdin key channel: %v", capturedCmd.Args)
	}
	if strings.TrimSpace(capturedStdin) != keyHex {
		t.Fatalf("docker run stdin did not receive exact key frame")
	}
	// Assert ZERO key bytes in argv, env, stdout, or stderr!
	for _, arg := range capturedCmd.Args {
		if strings.Contains(arg, keyHex) {
			t.Fatalf("database key leaked into docker argv: %v", capturedCmd.Args)
		}
	}
	for _, envEntry := range capturedCmd.Env {
		if strings.Contains(envEntry, keyHex) {
			t.Fatalf("database key leaked into docker client env")
		}
	}
	if strings.Contains(h2.out.String()+h2.errOut.String(), keyHex) {
		t.Fatalf("database key leaked into CLI output")
	}
	// Assert exact two injected -e flags (DATABASE_PATH and SKILLS_ROOT).
	var envFlags []string
	for i := 0; i < len(capturedCmd.Args)-1; i++ {
		if capturedCmd.Args[i] == "-e" {
			envFlags = append(envFlags, capturedCmd.Args[i+1])
		}
	}
	wantEnv := []string{"DATABASE_PATH=/rehearse/turing.db", "SKILLS_ROOT=/rehearse/skills"}
	if !slices.Equal(envFlags, wantEnv) {
		t.Fatalf("injected -e flags = %v, want exact %v", envFlags, wantEnv)
	}
	// Scratch copy must be deleted after exit.
	leftovers, _ = listRehearsalSubdirs(h2.rehearseRoot())
	if len(leftovers) != 0 {
		t.Fatalf("scratch copy left behind after encrypted rehearsal: %v", leftovers)
	}
}
