package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
)

func TestBackupCreateListAndVerifyCommands(t *testing.T) {
	t.Run("backup create runs hardened container with data mount only", func(t *testing.T) {
		h := newHarness(t)
		if err := os.MkdirAll(filepath.Join(h.BackendDir, "data"), 0o700); err != nil {
			t.Fatal(err)
		}
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")

		var captured host.Command
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(cmd host.Command) fakeReply {
			captured = cmd
			return fakeReply{stdout: "backup_id: backup-test\nbackup operation completed\n"}
		})

		if code := h.run("backup"); code != 0 {
			t.Fatalf("backup exit=%d stderr=%q", code, h.errOut)
		}
		if !slices.Contains(captured.Args, "check-backup") || !slices.Contains(captured.Args, "BACKUP_ACTION=create") {
			t.Fatalf("unexpected docker run args: %q", captured.Args)
		}
		if !slices.Contains(captured.Args, "none") || !slices.Contains(captured.Args, "--read-only") {
			t.Fatalf("backup container missing isolation flags: %q", captured.Args)
		}
		// Never mounts .env or memory or skills!
		for _, a := range captured.Args {
			if strings.Contains(a, ".env") || strings.Contains(a, ":/memory") || strings.Contains(a, ":/skills") {
				t.Errorf("backup container mounted forbidden path: %q", a)
			}
		}
		h.noSecrets()
	})

	t.Run("backup list works offline and warns about invalid backup directories", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-list1", false, true, nil)
		badDir := seedManagedBackup(t, h.BackendDir, "backup-20261231T110000Z-polluted", false, true, nil)
		if err := os.WriteFile(filepath.Join(badDir, ".DS_Store"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}

		if code := h.run("backup", "list"); code != 0 {
			t.Fatalf("backup list exit=%d stderr=%q", code, h.errOut)
		}
		if len(h.runner.calls) != 0 {
			t.Fatalf("backup list should not invoke docker: %q", h.runner.commands())
		}
		if !strings.Contains(h.out.String(), "backup-20261231T100000Z-list1") || !strings.Contains(h.out.String(), "verified") {
			t.Fatalf("unexpected list output: %q", h.out)
		}
		if !strings.Contains(h.errOut.String(), "backup-20261231T110000Z-polluted") {
			t.Fatalf("expected stderr warning for invalid backup directory: %q", h.errOut)
		}
	})

	t.Run("backup verify mounts backup read-only", func(t *testing.T) {
		h := newHarness(t)
		dir := seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-ver1", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")

		var captured host.Command
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(cmd host.Command) fakeReply {
			captured = cmd
			return fakeReply{stdout: "backup operation completed\n"}
		})

		if code := h.run("backup", "verify", "backup-20261231T100000Z-ver1"); code != 0 {
			t.Fatalf("backup verify exit=%d stderr=%q", code, h.errOut)
		}
		if !slices.Contains(captured.Args, dir+":/backup:ro") || !slices.Contains(captured.Args, "BACKUP_ACTION=verify") {
			t.Fatalf("backup verify did not mount read-only: %q", captured.Args)
		}
	})
}

func TestRestoreRefusesWhileOrchestratorRunningAndRunsWhenStopped(t *testing.T) {
	t.Run("refuses while orchestrator is running", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-r1", false, true, nil)
		h.dockerUp()
		h.runner.on(composeCall(psArgs...), fakeReply{stdout: psOutput(allRunning()...)})

		if code := h.run("restore", "backup-20261231T100000Z-r1", "--yes"); code != 1 || !strings.Contains(h.errOut.String(), "./turing stop") {
			t.Fatalf("code=%d stderr=%q, want 1 telling operator to stop Turing", code, h.errOut)
		}
	})

	t.Run("refuses while orchestrator is restarting (crash-looping after TUR-016a refusal)", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-r1b", false, true, nil)
		h.dockerUp()
		h.runner.on(composeCall(psArgs...), fakeReply{stdout: psOutput(serviceState(orchestratorService, "restarting", ""))})

		if code := h.run("restore", "backup-20261231T100000Z-r1b", "--yes"); code != 1 || !strings.Contains(h.errOut.String(), "restarting") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing restarting orchestrator", code, h.errOut)
		}
	})

	t.Run("rechecks orchestrator state after interactive confirmation prompt", func(t *testing.T) {
		h := newHarness(t)
		h.IsTerminal = true
		h.Stdin = strings.NewReader("y\n")
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-r1c", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")
		// First ps before prompt says exited; second ps after prompt says running!
		h.runner.on(composeCall(psArgs...),
			fakeReply{stdout: psOutput(serviceState(orchestratorService, "exited", ""))},
			fakeReply{stdout: psOutput(serviceState(orchestratorService, "running", ""))},
		)

		if code := h.run("restore", "backup-20261231T100000Z-r1c"); code != 1 || !strings.Contains(h.errOut.String(), "running") {
			t.Fatalf("code=%d stderr=%q, want 1 after post-prompt recheck", code, h.errOut)
		}
	})

	t.Run("fails closed on out-of-mount DATABASE_PATH and honors nested /app/data/sub/turing.db", func(t *testing.T) {
		h := newHarness(t)
		h.writeEnv("TURING_CLIENT_API_KEY=" + testKey + "\nDATABASE_PATH=/etc/turing.db\n")
		if code := h.run("backup"); code != 1 || !strings.Contains(h.errOut.String(), "DATABASE_PATH") {
			t.Fatalf("out-of-mount DATABASE_PATH: code=%d stderr=%q, want 1", code, h.errOut)
		}

		h2 := newHarness(t)
		h2.writeEnv("TURING_CLIENT_API_KEY=" + testKey + "\nDATABASE_PATH=/app/data/sub/custom.db\n")
		if err := os.MkdirAll(filepath.Join(h2.BackendDir, "data"), 0o700); err != nil {
			t.Fatal(err)
		}
		scriptOrchestratorImage(h2, "infra-turing-orchestrator", "config,database,backup,restore,export")
		var captured host.Command
		h2.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(cmd host.Command) fakeReply {
			captured = cmd
			return fakeReply{stdout: "ok\n"}
		})
		if code := h2.run("backup"); code != 0 {
			t.Fatalf("nested DATABASE_PATH backup failed: code=%d stderr=%q", code, h2.errOut)
		}
		if !slices.Contains(captured.Args, "DATABASE_PATH=/app/data/sub/custom.db") {
			t.Fatalf("nested DATABASE_PATH not passed through: %q", captured.Args)
		}
	})

	t.Run("runs check-restore when orchestrator is stopped and confirmed", func(t *testing.T) {
		h := newHarness(t)
		dir := seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-r2", false, true, nil)
		if err := os.MkdirAll(filepath.Join(h.BackendDir, "skills"), 0o700); err != nil {
			t.Fatal(err)
		}
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")
		h.runner.on(composeCall(psArgs...), fakeReply{stdout: psOutput(serviceState(orchestratorService, "exited", ""))})

		var captured host.Command
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(cmd host.Command) fakeReply {
			captured = cmd
			return fakeReply{stdout: "database restored and verified\n"}
		})

		if code := h.run("restore", "backup-20261231T100000Z-r2", "--yes"); code != 0 {
			t.Fatalf("restore exit=%d stderr=%q", code, h.errOut)
		}
		if !slices.Contains(captured.Args, "check-restore") || !slices.Contains(captured.Args, dir+":/backup:ro") {
			t.Fatalf("unexpected restore docker args: %q", captured.Args)
		}
	})
}

func TestExportCommandValidationAndReadOnlyMemoryMount(t *testing.T) {
	t.Run("requires --out flag", func(t *testing.T) {
		h := newHarness(t)
		if code := h.run("export"); code != 2 {
			t.Fatalf("code = %d, want 2", code)
		}
	})

	t.Run("refuses symlink output path before calling Docker", func(t *testing.T) {
		h := newHarness(t)
		outDir := t.TempDir()
		realFile := filepath.Join(outDir, "real.jsonl")
		_ = os.WriteFile(realFile, nil, 0o600)
		linkFile := filepath.Join(outDir, "link.jsonl")
		_ = os.Symlink(realFile, linkFile)

		if code := h.run("export", "--out", linkFile); code != 1 || !strings.Contains(h.errOut.String(), "symlink") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing symlink", code, h.errOut)
		}
		if len(h.runner.calls) != 0 {
			t.Fatalf("docker invoked despite symlink refusal: %q", h.runner.commands())
		}
	})

	t.Run("runs hardened check-export with read-only memory mount", func(t *testing.T) {
		h := newHarness(t)
		if err := os.MkdirAll(filepath.Join(h.BackendDir, "data"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(h.BackendDir, "memory"), 0o700); err != nil {
			t.Fatal(err)
		}
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")

		var captured host.Command
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(cmd host.Command) fakeReply {
			captured = cmd
			return fakeReply{stdout: "export completed\n"}
		})

		outPath := filepath.Join(t.TempDir(), "my-export.jsonl")
		if code := h.run("export", "--out", outPath, "--session", "sess_123"); code != 0 {
			t.Fatalf("export exit=%d stderr=%q", code, h.errOut)
		}
		if !slices.Contains(captured.Args, "check-export") ||
			!slices.Contains(captured.Args, filepath.Join(h.BackendDir, "memory")+":/memory:ro") ||
			!slices.Contains(captured.Args, "EXPORT_SESSION_ID=sess_123") ||
			!slices.Contains(captured.Args, "EXPORT_OUTPUT_PATH=/export-out/my-export.jsonl") {
			t.Fatalf("unexpected export docker args: %q", captured.Args)
		}
		h.noSecrets()
	})
}
