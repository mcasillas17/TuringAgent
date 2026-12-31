package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
)

func seedManagedBackup(t *testing.T, backendDir, id string, encrypted, verified bool, dbBytes []byte) string {
	t.Helper()
	if dbBytes == nil {
		dbBytes = append([]byte(backupformat.SQLitePlaintextMagic), make([]byte, 4096)...)
	}
	dir := filepath.Join(backendDir, "data", "backups", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(backendDir, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(backendDir, "data", "backups"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, backupformat.DatabaseFileName)
	if err := os.WriteFile(dbPath, dbBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	size, digest, err := backupformat.FileDigest(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	m := backupformat.Manifest{
		FormatVersion:     backupformat.FormatVersion,
		BackupID:          id,
		CreatedAt:         "2026-12-31T10:00:00Z",
		Encrypted:         encrypted,
		DatabaseFile:      backupformat.DatabaseFileName,
		DatabaseSizeBytes: size,
		DatabaseSHA256:    digest,
		SchemaVersion:     "0042",
		MigrationCount:    50,
		Verified:          verified,
		VerifiedAt:        "2026-12-31T10:00:00Z",
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, backupformat.ManifestFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func scriptOrchestratorImage(h *harness, image, label string) {
	h.dockerUp()
	h.runner.on(composeCall("config", "--images", orchestratorService), fakeReply{stdout: image + "\n"})
	h.runner.on(dockerCall("image", "inspect", "--format", `{{ index .Config.Labels "org.turing.checks" }}`, image),
		fakeReply{stdout: label + "\n"})
}

// Spec section 25 (TUR-016c): verify container hardening, single mount,
// exact two injected env vars, non-1000 UID/GID, no --env-file, no host
// credentials, live sentinel files byte-identical, and scratch cleanup on
// both success and failure.
func TestRehearseContainerHardeningIsolationAndCleanup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		exitCode int
	}{
		{name: "success", exitCode: 0},
		{name: "check failure", exitCode: 1},
		{name: "SIGINT interrupt", exitCode: 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.Geteuid = func() int { return 2042 }
			h.Getegid = func() int { return 2099 }
			h.AvailableSpace = func(string) (uint64, error) { return 1 << 30, nil }

			// Live database and live skills root with sentinels must remain untouched.
			liveDB := filepath.Join(h.BackendDir, "data", "turing.db")
			liveSkills := filepath.Join(h.BackendDir, "skills")
			if err := os.MkdirAll(filepath.Dir(liveDB), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(liveSkills, 0o700); err != nil {
				t.Fatal(err)
			}
			liveSentinel := filepath.Join(liveSkills, "sentinel.txt")
			if err := os.WriteFile(liveDB, []byte("LIVE_DB_SENTINEL"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(liveSentinel, []byte("LIVE_SKILLS_SENTINEL"), 0o600); err != nil {
				t.Fatal(err)
			}
			liveDBInfoBefore, _ := os.Stat(liveDB)
			liveSkillInfoBefore, _ := os.Stat(liveSentinel)

			seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-aaaa", false, true, nil)
			scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database,backup,restore,export")

			var capturedRun host.Command
			var scratchDuringRun string
			h.runner.onFunc(func(cmd host.Command) bool {
				return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
			}, func(cmd host.Command) fakeReply {
				capturedRun = cmd
				// Verify scratch directory exists with 0700 + 0600 turing.db + empty skills/ while container runs!
				for i, a := range cmd.Args {
					if a == "-v" && i+1 < len(cmd.Args) {
						scratchDuringRun = strings.TrimSuffix(cmd.Args[i+1], ":/rehearse:rw")
					}
				}
				if info, err := os.Stat(scratchDuringRun); err != nil || info.Mode().Perm() != 0o700 {
					t.Errorf("scratch dir mode during run: info=%v err=%v", info, err)
				}
				if info, err := os.Stat(filepath.Join(scratchDuringRun, "turing.db")); err != nil || info.Mode().Perm() != 0o600 {
					t.Errorf("scratch turing.db mode during run: info=%v err=%v", info, err)
				}
				if entries, err := os.ReadDir(filepath.Join(scratchDuringRun, "skills")); err != nil || len(entries) != 0 {
					t.Errorf("scratch skills/ during run: entries=%v err=%v", entries, err)
				}
				return fakeReply{stdout: "database check passed\n", code: tc.exitCode}
			})
			// On SIGINT (130), defer calls docker rm -f to confirm container removal.
			h.runner.onFunc(func(cmd host.Command) bool {
				return cmd.Name == "docker" && len(cmd.Args) >= 3 && cmd.Args[0] == "rm" && cmd.Args[1] == "-f"
			}, func(host.Command) fakeReply {
				return fakeReply{stderr: "Error response from daemon: No such container\n", code: 1}
			})

			code := h.run("rehearse")
			if code != tc.exitCode {
				t.Fatalf("exit = %d, want %d; stdout=%q stderr=%q", code, tc.exitCode, h.out, h.errOut)
			}

			// Verify every hardening and isolation flag on docker run.
			args := capturedRun.Args
			for _, pair := range [][2]string{
				{"--network", "none"},
				{"--cap-drop", "ALL"},
				{"--security-opt", "no-new-privileges"},
				{"--user", "2042:2099"},
			} {
				idx := slices.Index(args, pair[0])
				if idx < 0 || idx+1 >= len(args) || args[idx+1] != pair[1] {
					t.Errorf("docker run args %q missing %s %s", args, pair[0], pair[1])
				}
			}
			if !slices.Contains(args, "--rm") || !slices.Contains(args, "--read-only") {
				t.Errorf("docker run args %q missing --rm or --read-only", args)
			}
			if slices.Contains(args, "--env-file") {
				t.Errorf("docker run args %q must never carry --env-file", args)
			}

			// Exactly ONE -v mount (/rehearse) and EXACTLY TWO -e env vars.
			var mounts, envs []string
			for i := 0; i < len(args); i++ {
				switch args[i] {
				case "-v":
					mounts = append(mounts, args[i+1])
					i++
				case "-e":
					envs = append(envs, args[i+1])
					i++
				}
			}
			if len(mounts) != 1 || !strings.HasSuffix(mounts[0], ":/rehearse:rw") {
				t.Fatalf("mounts = %q, want exactly one mount at /rehearse", mounts)
			}
			wantEnvs := []string{"DATABASE_PATH=/rehearse/turing.db", "SKILLS_ROOT=/rehearse/skills"}
			if !slices.Equal(envs, wantEnvs) {
				t.Fatalf("injected envs = %q, want %q", envs, wantEnvs)
			}
			// Host credentials must never appear in docker subprocess env.
			for _, kv := range capturedRun.Env {
				if strings.HasPrefix(kv, "OPENAI_API_KEY=") || strings.Contains(kv, "sk-exported") || strings.Contains(kv, testKey) {
					t.Errorf("docker subprocess env leaked host credential %q", kv)
				}
			}

			// Scratch directory must be completely gone after exit.
			if _, err := os.Stat(scratchDuringRun); !os.IsNotExist(err) {
				t.Fatalf("scratch dir %s still exists after %s: %v", scratchDuringRun, tc.name, err)
			}

			// Live sentinels must remain byte-identical with unchanged mtime.
			liveDBBytes, _ := os.ReadFile(liveDB)
			liveSkillBytes, _ := os.ReadFile(liveSentinel)
			liveDBInfoAfter, _ := os.Stat(liveDB)
			liveSkillInfoAfter, _ := os.Stat(liveSentinel)
			if string(liveDBBytes) != "LIVE_DB_SENTINEL" || !liveDBInfoAfter.ModTime().Equal(liveDBInfoBefore.ModTime()) {
				t.Fatal("live database was modified during rehearsal")
			}
			if string(liveSkillBytes) != "LIVE_SKILLS_SENTINEL" || !liveSkillInfoAfter.ModTime().Equal(liveSkillInfoBefore.ModTime()) {
				t.Fatal("live skills sentinel was modified during rehearsal")
			}
			h.noSecrets()
		})
	}
}

func TestRehearseRefusesOldImageEncryptedBackupAndLowDiskBeforeCopying(t *testing.T) {
	t.Run("image without database check label suggests build-only command, never start --build", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-aaaa", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config")

		if code := h.run("rehearse"); code != 1 || !strings.Contains(h.errOut.String(), "check-database") {
			t.Fatalf("code=%d stderr=%q, want 1 naming check-database", code, h.errOut)
		}
		if !strings.Contains(h.errOut.String(), "./scripts/compose.sh build turing-orchestrator") {
			t.Fatalf("stderr %q should suggest build-only compose.sh build command", h.errOut)
		}
		if strings.Contains(h.errOut.String(), "start --build") {
			t.Fatalf("stderr %q must not suggest ./turing start --build (which would migrate live DB before rehearsal)", h.errOut)
		}
		if _, err := os.Stat(filepath.Join(h.BackendDir, ".turing", "rehearse")); !os.IsNotExist(err) {
			t.Fatal("rehearsal directory created despite refused image label")
		}
	})

	t.Run("encrypted backup manifest refused before copy", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-enc", true, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")

		if code := h.run("rehearse"); code != 1 || !strings.Contains(strings.ToLower(h.errOut.String()), "encrypted") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing encrypted backup", code, h.errOut)
		}
		if _, err := os.Stat(filepath.Join(h.BackendDir, ".turing", "rehearse")); !os.IsNotExist(err) {
			t.Fatal("rehearsal directory created despite encrypted backup")
		}
	})

	t.Run("raw SQLCipher non-SQLite header refused before copy", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-cipher", false, true, []byte("SQLCIPHER_ENCRYPTED_HEADER_BYTES_1234567890"))
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")

		if code := h.run("rehearse"); code != 1 || !strings.Contains(strings.ToLower(h.errOut.String()), "encrypted") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing encrypted header", code, h.errOut)
		}
	})

	t.Run("free space below 2x backup size refused before copy", func(t *testing.T) {
		h := newHarness(t)
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-big", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")
		h.AvailableSpace = func(string) (uint64, error) { return 1024, nil }

		if code := h.run("rehearse"); code != 1 || !strings.Contains(h.errOut.String(), "free disk space") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing low disk space", code, h.errOut)
		}
		entries, _ := listRehearsalSubdirs(filepath.Join(h.BackendDir, ".turing", "rehearse"))
		if len(entries) != 0 {
			t.Fatalf("scratch dirs created despite low disk space: %v", entries)
		}
	})
}

// Spec section 25 (rounds 13, 14, 25): orphan sweep cleanup eligibility and
// kept-copy notice behavior across every crash/Docker state.
func TestOrphanRehearsalSweepBehavior(t *testing.T) {
	createOrphan := func(t *testing.T, backendDir, token string) string {
		t.Helper()
		dir := filepath.Join(backendDir, ".turing", "rehearse", token)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "turing.db"), []byte("ORPHAN_COPY"), 0o600); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	t.Run("absent container (rm fails with No such container) removes directory", func(t *testing.T) {
		h := newHarness(t)
		orphan := createOrphan(t, h.BackendDir, "deadbeef01020304")
		h.runner.on(dockerCall("rm", "-f", "turing-rehearse-deadbeef01020304"),
			fakeReply{stderr: "Error response from daemon: No such container: turing-rehearse-deadbeef01020304\n", code: 1})

		if code := h.run("help"); code != 0 {
			t.Fatalf("exit = %d", code)
		}
		if _, err := os.Stat(orphan); !os.IsNotExist(err) {
			t.Fatalf("orphan dir %s was not removed when daemon reported No such container", orphan)
		}
	})

	t.Run("running orphan removed by rm -f then confirmed absent by inspect", func(t *testing.T) {
		h := newHarness(t)
		orphan := createOrphan(t, h.BackendDir, "aabbccdd11223344")
		h.runner.on(dockerCall("rm", "-f", "turing-rehearse-aabbccdd11223344"), fakeReply{stdout: "turing-rehearse-aabbccdd11223344\n", code: 0})
		h.runner.on(dockerCall("container", "inspect", "turing-rehearse-aabbccdd11223344"),
			fakeReply{stderr: "Error: No such container: turing-rehearse-aabbccdd11223344\n", code: 1})

		if code := h.run("help"); code != 0 {
			t.Fatalf("exit = %d", code)
		}
		if _, err := os.Stat(orphan); !os.IsNotExist(err) {
			t.Fatalf("orphan dir %s was not removed after rm + inspect absence", orphan)
		}
	})

	t.Run("Docker unreachable keeps directory, prints content-free notice on status, and blocks rehearse", func(t *testing.T) {
		h := newHarness(t)
		orphan := createOrphan(t, h.BackendDir, "1122334455667788")
		h.runner.on(dockerCall("rm", "-f", "turing-rehearse-1122334455667788"),
			fakeReply{stderr: "Cannot connect to the Docker daemon\n", code: 1})
		h.runner.on(dockerCall("container", "inspect", "turing-rehearse-1122334455667788"),
			fakeReply{stderr: "Cannot connect to the Docker daemon\n", code: 1})
		h.runner.on(func(cmd host.Command) bool {
			return cmd.Name == "systemctl" && slices.Equal(cmd.Args, []string{"is-enabled", "docker"})
		}, fakeReply{stdout: "enabled\n"})
		h.dockerDown()

		_ = h.run("status")
		if _, err := os.Stat(orphan); err != nil {
			t.Fatalf("orphan dir %s should have been kept while Docker was unreachable: %v", orphan, err)
		}
		notice := h.errOut.String()
		if !strings.Contains(notice, orphan) || !strings.Contains(notice, "personal data") || !strings.Contains(notice, "docker rm -f turing-rehearse-1122334455667788") {
			t.Fatalf("kept-copy notice missing required details: %q", notice)
		}
		if strings.Contains(notice, "ORPHAN_COPY") {
			t.Fatalf("notice leaked file content: %q", notice)
		}
		// Rehearse must also fail cleanly while Docker is unreachable, keep the orphan,
		// AND print the kept-copy notice even when rehearse returns early (Issue 6).
		h.errOut.Reset()
		if code := h.run("rehearse"); code != 1 {
			t.Fatalf("rehearse exit = %d, want 1 while Docker unreachable", code)
		}
		if _, err := os.Stat(orphan); err != nil {
			t.Fatalf("orphan dir %s should still be kept: %v", orphan, err)
		}
		if !strings.Contains(h.errOut.String(), orphan) || !strings.Contains(h.errOut.String(), "personal data") {
			t.Fatalf("rehearse early refusal omitted kept-copy notice: %q", h.errOut)
		}
	})

	t.Run("Docker answers but container still exists after rm keeps directory, prints notice, and blocks rehearse", func(t *testing.T) {
		h := newHarness(t)
		orphan := createOrphan(t, h.BackendDir, "9988776655443322")
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-ok", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")
		h.runner.on(dockerCall("rm", "-f", "turing-rehearse-9988776655443322"), fakeReply{code: 0})
		// Fake docker reports container still present on inspect!
		h.runner.on(dockerCall("container", "inspect", "turing-rehearse-9988776655443322"), fakeReply{stdout: `[{"Id":"still-here"}]`, code: 0})

		code := h.run("rehearse")
		if code != 1 {
			t.Fatalf("rehearse exit = %d, want 1 while stuck orphan remains", code)
		}
		if _, err := os.Stat(orphan); err != nil {
			t.Fatalf("stuck orphan dir %s should have been kept: %v", orphan, err)
		}
		if !strings.Contains(h.errOut.String(), orphan) || !strings.Contains(h.errOut.String(), "personal data") {
			t.Fatalf("stderr missing kept-copy notice: %q", h.errOut)
		}
	})

	t.Run("concurrent status leaves running rehearsal holding lock untouched", func(t *testing.T) {
		h := newHarness(t)
		liveDir := createOrphan(t, h.BackendDir, "fedcba9876543210")
		unlock, err := envfile.Lock(filepath.Join(h.BackendDir, ".turing", "rehearse", ".lock"))
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()

		// Notice: NO docker rm call is scripted — if status tried to touch the
		// live rehearsal's container, fakeRunner would fail the test!
		if code := h.run("help"); code != 0 {
			t.Fatalf("exit = %d", code)
		}
		if _, err := os.Stat(liveDir); err != nil {
			t.Fatalf("concurrent command touched live rehearsal dir: %v", err)
		}
	})

	t.Run("rehearse waits for active sweep lock then succeeds", func(t *testing.T) {
		h := newHarness(t)
		h.RehearseLockTimeout = 2 * time.Second
		h.AvailableSpace = func(string) (uint64, error) { return 1 << 30, nil }
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-wait", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(host.Command) fakeReply { return fakeReply{stdout: "database check passed\n"} })

		rehearseDir := filepath.Join(h.BackendDir, ".turing", "rehearse")
		if err := os.MkdirAll(rehearseDir, 0o700); err != nil {
			t.Fatal(err)
		}
		unlock, err := envfile.Lock(filepath.Join(rehearseDir, ".lock"))
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(80 * time.Millisecond)
			unlock()
		}()

		code := h.run("rehearse")
		wg.Wait()
		if code != 0 {
			t.Fatalf("rehearse failed while waiting for sweep lock: code=%d stderr=%q", code, h.errOut)
		}
	})

	t.Run("rehearse refuses as busy when lock wait expires", func(t *testing.T) {
		h := newHarness(t)
		h.RehearseLockTimeout = 40 * time.Millisecond
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-busy", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")

		rehearseDir := filepath.Join(h.BackendDir, ".turing", "rehearse")
		if err := os.MkdirAll(rehearseDir, 0o700); err != nil {
			t.Fatal(err)
		}
		unlock, err := envfile.Lock(filepath.Join(rehearseDir, ".lock"))
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()

		if code := h.run("rehearse"); code != 1 || !strings.Contains(h.errOut.String(), "currently running") {
			t.Fatalf("code=%d stderr=%q, want 1 refusing as busy", code, h.errOut)
		}
	})
}

// TestRehearseContextCancellationCleansUpCopyAndConfirmsContainerAbsence proves
// Issue 5: cancelling the context during copy or container execution removes
// the scratch copy cleanly instead of leaving personal data behind.
func TestRehearseContextCancellationCleansUpCopyAndConfirmsContainerAbsence(t *testing.T) {
	t.Run("cancelled during copy cleans up scratch directory", func(t *testing.T) {
		h := newHarness(t)
		h.AvailableSpace = func(string) (uint64, error) { return 1 << 30, nil }
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-cancelcopy", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")

		ctx, cancel := context.WithCancel(context.Background())
		// Cancel right as availableDiskBytes finishes (immediately before Mkdir + copy).
		h.AvailableSpace = func(string) (uint64, error) {
			cancel()
			return 1 << 30, nil
		}

		code := h.rehearseCommand(ctx, nil, nil)
		if code != 130 {
			t.Fatalf("exit = %d, want 130 on cancelled copy; stderr=%q", code, h.errOut)
		}
		leftovers, _ := listRehearsalSubdirs(filepath.Join(h.BackendDir, ".turing", "rehearse"))
		if len(leftovers) != 0 {
			t.Fatalf("scratch dirs left behind after cancelled copy: %v", leftovers)
		}
	})

	t.Run("cancelled during docker run confirms container absence before removing copy", func(t *testing.T) {
		h := newHarness(t)
		h.AvailableSpace = func(string) (uint64, error) { return 1 << 30, nil }
		seedManagedBackup(t, h.BackendDir, "backup-20261231T100000Z-cancelrun", false, true, nil)
		scriptOrchestratorImage(h, "infra-turing-orchestrator", "config,database")

		ctx, cancel := context.WithCancel(context.Background())
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) > 0 && cmd.Args[0] == "run"
		}, func(host.Command) fakeReply {
			cancel()
			return fakeReply{code: 137}
		})
		rmCalled := false
		h.runner.onFunc(func(cmd host.Command) bool {
			return cmd.Name == "docker" && len(cmd.Args) >= 3 && cmd.Args[0] == "rm" && cmd.Args[1] == "-f"
		}, func(host.Command) fakeReply {
			rmCalled = true
			return fakeReply{stderr: "Error response from daemon: No such container\n", code: 1}
		})

		code := h.rehearseCommand(ctx, nil, nil)
		if code != 137 {
			t.Fatalf("exit = %d, want 137", code)
		}
		if !rmCalled {
			t.Fatal("expected docker rm -f confirmation after cancelled docker run")
		}
		leftovers, _ := listRehearsalSubdirs(filepath.Join(h.BackendDir, ".turing", "rehearse"))
		if len(leftovers) != 0 {
			t.Fatalf("scratch dirs left behind after cancelled run: %v", leftovers)
		}
	})
}
