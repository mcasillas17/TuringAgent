package xtools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeCommandExecutor struct {
	mu           sync.Mutex
	specs        []CommandSpec
	killSpecs    []CommandSpec
	reapLabels   []string
	available    *bool
	stagedScript string
	stagedInput  string
	stagedGitCfg string
	runFn        func(ctx context.Context, spec CommandSpec, maxOutputBytes int) (CommandResult, error)
	killFn       func(ctx context.Context, spec CommandSpec) error
}

func (f *fakeCommandExecutor) Run(ctx context.Context, spec CommandSpec, maxOutputBytes int) (CommandResult, error) {
	f.mu.Lock()
	f.specs = append(f.specs, spec)
	f.mu.Unlock()

	// Inspect staged read-only bind directory while it still exists during execution.
	for i := 0; i < len(spec.Args)-1; i++ {
		if spec.Args[i] == "--mount" {
			for _, part := range strings.Split(spec.Args[i+1], ",") {
				if strings.HasPrefix(part, "src=") {
					stageDir := strings.TrimPrefix(part, "src=")
					if b, err := os.ReadFile(filepath.Join(stageDir, "script")); err == nil {
						f.mu.Lock()
						f.stagedScript = string(b)
						f.mu.Unlock()
					}
					if b, err := os.ReadFile(filepath.Join(stageDir, "input.json")); err == nil {
						f.mu.Lock()
						f.stagedInput = string(b)
						f.mu.Unlock()
					}
					if b, err := os.ReadFile(filepath.Join(stageDir, "home", ".gitconfig")); err == nil {
						f.mu.Lock()
						f.stagedGitCfg = string(b)
						f.mu.Unlock()
					}
				}
			}
		}
	}

	if f.runFn != nil {
		return f.runFn(ctx, spec, maxOutputBytes)
	}
	return CommandResult{Stdout: []byte("container-ok\n"), ExitCode: 0}, nil
}

func (f *fakeCommandExecutor) KillContainer(ctx context.Context, spec CommandSpec) error {
	f.mu.Lock()
	f.killSpecs = append(f.killSpecs, spec)
	killFn := f.killFn
	f.mu.Unlock()
	if killFn != nil {
		return killFn(ctx, spec)
	}
	return nil
}

func (f *fakeCommandExecutor) ReapOrphanContainers(_ context.Context, _ string, _ []string, label string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reapLabels = append(f.reapLabels, label)
	return nil
}

func (f *fakeCommandExecutor) BinaryAvailable(string) bool {
	if f.available != nil {
		return *f.available
	}
	return true
}

func findArgValue(args []string, prefix string) string {
	for _, a := range args {
		if strings.HasPrefix(a, prefix) {
			return strings.TrimPrefix(a, prefix)
		}
	}
	return ""
}

func TestContainerRunnerEnforcesAllIsolationFlagsZeroHostEnvLeakAndCleanup(t *testing.T) {
	t.Setenv("TURING_CLIENT_API_KEY", "secret-client-key-must-never-leak")
	t.Setenv("GH_TOKEN", "ghp_secret_must_never_leak")
	t.Setenv("OPENAI_API_KEY", "sk-secret-must-never-leak")
	t.Setenv("AMBIENT_HOST_VAR", "host-value-must-not-leak")
	t.Setenv("DOCKER_HOST", "unix:///tmp/custom-rootless.sock")

	root := filepath.Join(t.TempDir(), "xtools-container")
	fake := &fakeCommandExecutor{}
	runner, err := NewSandboxRunner(RunnerConfig{
		WorkspaceRoot:   root,
		MaxTimeoutMS:    5000,
		MaxOutputBytes:  4096,
		SandboxMode:     SandboxModeContainer,
		CommandExecutor: fake,
		Container: ContainerConfig{
			RuntimeBinary: "podman",
			Image:         "ghcr.io/mcasillas17/turing-xtool-sandbox:latest",
			User:          "65534:65534",
			MemoryMB:      128,
			CPUs:          "0.5",
			PIDsLimit:     64,
			TmpfsMB:       16,
		},
	})
	if err != nil {
		t.Fatalf("NewSandboxRunner(container): %v", err)
	}
	if !runner.NetworkIsolated() {
		t.Fatal("container runner must report NetworkIsolated() == true")
	}
	if runner.SandboxMode() != SandboxModeContainer {
		t.Fatalf("SandboxMode() = %q, want container", runner.SandboxMode())
	}

	source := "print('hello from python sandbox')\n"
	res, err := runner.Execute(context.Background(), ExecRequest{
		CandidateID:          "xtc_1",
		ToolName:             "xtools.py_demo",
		Runtime:              RuntimePython3,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
		DeclaredEnv:          []string{"FORMAT_MODE=compact"},
		InputJSON:            []byte(`{"x":1}`),
		TimeoutMS:            3000,
		MaxOutputBytes:       2048,
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if res.Outcome != OutcomeSucceeded || res.ExitCode != 0 || res.Stdout != "container-ok\n" {
		t.Fatalf("unexpected ExecResult: %+v", res)
	}
	if len(fake.specs) != 1 {
		t.Fatalf("recorded %d command runs, want 1", len(fake.specs))
	}
	spec := fake.specs[0]
	if spec.Binary != "podman" {
		t.Fatalf("binary = %q, want podman", spec.Binary)
	}

	// Every mandatory container hardening flag must be present verbatim.
	requiredFlags := []string{
		"run",
		"--rm",
		"--init",
		"-i",
		"--pull=never",
		"--label=" + ContainerManagedLabel,
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges:true",
		"--user=65534:65534",
		"--pids-limit=64",
		"--memory=128m",
		"--memory-swap=128m",
		"--cpus=0.5",
		"--workdir=/work",
		"--entrypoint=/usr/bin/python3",
	}
	for _, flag := range requiredFlags {
		if !slices.Contains(spec.Args, flag) {
			t.Errorf("missing mandatory container hardening flag %q in args: %v", flag, spec.Args)
		}
	}
	if findArgValue(spec.Args, "--cidfile=") == "" {
		t.Errorf("missing --cidfile flag in args: %v", spec.Args)
	}

	// Verify tmpfs noexec/nosuid/nodev mounts, read-only bind, and entrypoint args.
	joined := strings.Join(spec.Args, " ")
	for _, wantSubstr := range []string{
		"--tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m",
		"--tmpfs /work:rw,noexec,nosuid,nodev,size=16m",
		"dst=/turing-tool,readonly",
		"ghcr.io/mcasillas17/turing-xtool-sandbox:latest -I -B -- /turing-tool/script",
	} {
		if !strings.Contains(joined, wantSubstr) {
			t.Errorf("container args missing %q:\n%s", wantSubstr, joined)
		}
	}

	// Every -e flag must be KEY=VALUE (never bare -e KEY) and zero host secrets
	// may appear in CLI env or container args (and DOCKER_HOST must stay out of container -e).
	for i := 0; i < len(spec.Args)-1; i++ {
		if spec.Args[i] == "-e" {
			val := spec.Args[i+1]
			if !strings.Contains(val, "=") {
				t.Errorf("bare -e %q would inherit host env; must be KEY=VALUE", val)
			}
			if strings.HasPrefix(val, "DOCKER_HOST=") {
				t.Errorf("DOCKER_HOST must never enter container -e args: %q", val)
			}
		}
	}
	for _, secret := range []string{
		"TURING_CLIENT_API_KEY", "secret-client-key-must-never-leak",
		"GH_TOKEN", "ghp_secret_must_never_leak",
		"OPENAI_API_KEY", "sk-secret-must-never-leak",
		"AMBIENT_HOST_VAR", "host-value-must-not-leak",
	} {
		if strings.Contains(joined, secret) {
			t.Errorf("host secret/env %q leaked into container args", secret)
		}
		for _, envEntry := range spec.Env {
			if strings.Contains(envEntry, secret) {
				t.Errorf("host secret/env %q leaked into container CLI env", secret)
			}
		}
	}
	if !slices.Contains(spec.Env, "DOCKER_HOST=unix:///tmp/custom-rootless.sock") {
		t.Errorf("expected DOCKER_HOST in host CLI env: %v", spec.Env)
	}
	if !strings.Contains(joined, "-e FORMAT_MODE=compact") {
		t.Errorf("validated declared env FORMAT_MODE=compact missing from args: %s", joined)
	}
	if fake.stagedScript != source || fake.stagedInput != `{"x":1}` {
		t.Fatalf("staged bundle mismatch: script=%q input=%q", fake.stagedScript, fake.stagedInput)
	}
	if !strings.Contains(fake.stagedGitCfg, "useConfigOnly = true") {
		t.Fatalf("staged isolated .gitconfig missing useConfigOnly: %q", fake.stagedGitCfg)
	}

	// Ephemeral exec-* workspaces must be completely removed after completion.
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "exec-") {
			t.Fatalf("staged workspace %q leaked after container run", entry.Name())
		}
	}

	// CleanStaleWorkspaces reaps orphan containers carrying ContainerManagedLabel.
	if err := runner.CleanStaleWorkspaces(); err != nil {
		t.Fatalf("CleanStaleWorkspaces: %v", err)
	}
	if !slices.Contains(fake.reapLabels, ContainerManagedLabel) {
		t.Fatalf("CleanStaleWorkspaces did not reap orphan containers with label %q: %v", ContainerManagedLabel, fake.reapLabels)
	}
}

func TestContainerRunnerHardKillsWithMatchingCLIEnvRetriesAndSurfacesFailure(t *testing.T) {
	t.Run("timeout-matches-cli-env-and-retries-once", func(t *testing.T) {
		attempts := 0
		fake := &fakeCommandExecutor{
			runFn: func(ctx context.Context, _ CommandSpec, _ int) (CommandResult, error) {
				return CommandResult{TimedOut: true, ExitCode: -1}, nil
			},
			killFn: func(_ context.Context, _ CommandSpec) error {
				attempts++
				if attempts == 1 {
					return errors.New("transient daemon busy")
				}
				return nil
			},
		}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{RuntimeBinary: "podman", Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		src := "sleep 30\n"
		res, err := runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
			TimeoutMS:            1000,
		})
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if res.Outcome != OutcomeTimedOut || res.ExitCode != -1 {
			t.Fatalf("res = %+v, want timed_out", res)
		}
		if len(fake.killSpecs) != 2 {
			t.Fatalf("expected 2 kill attempts (initial + 1 retry), got %d", len(fake.killSpecs))
		}
		if !slices.Equal(fake.specs[0].Env, fake.killSpecs[0].Env) {
			t.Fatalf("KillContainer env %v != Run env %v", fake.killSpecs[0].Env, fake.specs[0].Env)
		}
		if len(fake.killSpecs[0].Args) != 3 || fake.killSpecs[0].Args[0] != "rm" || fake.killSpecs[0].Args[1] != "-f" {
			t.Fatalf("unexpected kill args: %v", fake.killSpecs[0].Args)
		}
	})

	t.Run("kill-failure-surfaces-error", func(t *testing.T) {
		fake := &fakeCommandExecutor{
			runFn: func(context.Context, CommandSpec, int) (CommandResult, error) {
				return CommandResult{TimedOut: true, ExitCode: -1}, nil
			},
			killFn: func(context.Context, CommandSpec) error {
				return errors.New("daemon unreachable")
			},
		}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		src := "sleep 30\n"
		if _, err := runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
			TimeoutMS:            1000,
		}); err == nil {
			t.Fatal("expected Execute to surface persistent KillContainer failure")
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		fake := &fakeCommandExecutor{
			runFn: func(runCtx context.Context, _ CommandSpec, _ int) (CommandResult, error) {
				cancel()
				<-runCtx.Done()
				return CommandResult{Cancelled: true, ExitCode: -1}, nil
			},
		}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		src := "sleep 30\n"
		res, err := runner.Execute(ctx, ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
			TimeoutMS:            5000,
		})
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if res.Outcome != OutcomeCancelled || res.ExitCode != -1 || len(fake.killSpecs) != 1 {
			t.Fatalf("res=%+v kills=%d, want cancelled+1 kill", res, len(fake.killSpecs))
		}
	})

	t.Run("output-flood", func(t *testing.T) {
		fake := &fakeCommandExecutor{
			runFn: func(_ context.Context, _ CommandSpec, _ int) (CommandResult, error) {
				return CommandResult{Stdout: []byte("flood"), OutputTruncated: true, FloodKilled: true, ExitCode: -1}, nil
			},
		}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		src := "yes\n"
		res, err := runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
		})
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if res.Outcome != OutcomeOutputLimitExceeded || !res.OutputTruncated || len(fake.killSpecs) != 1 {
			t.Fatalf("res=%+v kills=%d, want output_limit_exceeded+1 kill", res, len(fake.killSpecs))
		}
	})
}

func TestContainerRunnerClassifiesRuntimeStartFailuresViaCIDFileAndAvailability(t *testing.T) {
	for _, code := range []int{125, 126, 127} {
		t.Run("runtime-exit-no-cidfile", func(t *testing.T) {
			fake := &fakeCommandExecutor{
				runFn: func(_ context.Context, _ CommandSpec, _ int) (CommandResult, error) {
					return CommandResult{Stderr: []byte("cannot connect to daemon"), ExitCode: code}, nil
				},
			}
			runner, err := NewContainerRunner(RunnerConfig{
				WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
				CommandExecutor: fake,
				Container:       ContainerConfig{Image: "alpine:3.20"},
			})
			if err != nil {
				t.Fatal(err)
			}
			src := "echo hi\n"
			if _, err := runner.Execute(context.Background(), ExecRequest{
				Runtime:              RuntimePosixSh,
				SourceCode:           src,
				ExpectedSourceSHA256: SourceSHA256(src),
			}); err == nil {
				t.Fatalf("exit %d with missing cidfile must fail as container runtime error", code)
			}
		})
	}

	t.Run("tool-exit-125-with-cidfile", func(t *testing.T) {
		fake := &fakeCommandExecutor{
			runFn: func(_ context.Context, spec CommandSpec, _ int) (CommandResult, error) {
				cidPath := findArgValue(spec.Args, "--cidfile=")
				if err := os.WriteFile(cidPath, []byte("abcdef123456\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				return CommandResult{ExitCode: 125}, nil
			},
		}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		src := "exit 125\n"
		res, err := runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
		})
		if err != nil || res.Outcome != OutcomeNonZeroExit || res.ExitCode != 125 {
			t.Fatalf("res=%+v err=%v, want OutcomeNonZeroExit(125)", res, err)
		}
	})

	t.Run("unavailable-binary", func(t *testing.T) {
		unavailable := false
		fake := &fakeCommandExecutor{available: &unavailable}
		runner, err := NewContainerRunner(RunnerConfig{
			WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools"),
			CommandExecutor: fake,
			Container:       ContainerConfig{Image: "alpine:3.20"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if runner.SupportsRuntime(RuntimePosixSh) || len(runner.AvailableRuntimes()) != 0 {
			t.Fatalf("unavailable binary reported supported runtimes: %v", runner.AvailableRuntimes())
		}
		src := "echo hi\n"
		if _, err := runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePosixSh,
			SourceCode:           src,
			ExpectedSourceSHA256: SourceSHA256(src),
		}); err == nil {
			t.Fatal("expected Execute to fail when container binary is unavailable")
		}
	})
}

func TestOSCommandExecutorRealProcessLifecycleKillAndReap(t *testing.T) {
	execImpl := osCommandExecutor{}
	dir := t.TempDir()
	env := []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "LANG=C"}

	t.Run("success-and-stdin", func(t *testing.T) {
		res, err := execImpl.Run(context.Background(), CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "cat"},
			Env:    env,
			Stdin:  []byte("hello-os-exec"),
			Dir:    dir,
		}, 1024)
		if err != nil || res.ExitCode != 0 || string(res.Stdout) != "hello-os-exec" {
			t.Fatalf("res=%+v err=%v", res, err)
		}
	})

	t.Run("nonzero-exit", func(t *testing.T) {
		res, err := execImpl.Run(context.Background(), CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "echo bad >&2; exit 7"},
			Env:    env,
			Dir:    dir,
		}, 1024)
		if err != nil || res.ExitCode != 7 || !strings.Contains(string(res.Stderr), "bad") {
			t.Fatalf("res=%+v err=%v", res, err)
		}
	})

	t.Run("deadline-timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()
		res, err := execImpl.Run(ctx, CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "sleep 10"},
			Env:    env,
			Dir:    dir,
		}, 1024)
		if err != nil || !res.TimedOut {
			t.Fatalf("res=%+v err=%v, want TimedOut", res, err)
		}
	})

	t.Run("cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(100 * time.Millisecond)
			cancel()
		}()
		res, err := execImpl.Run(ctx, CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "sleep 10"},
			Env:    env,
			Dir:    dir,
		}, 1024)
		if err != nil || !res.Cancelled {
			t.Fatalf("res=%+v err=%v, want Cancelled", res, err)
		}
	})

	t.Run("output-flood-cutoff", func(t *testing.T) {
		res, err := execImpl.Run(context.Background(), CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "yes floodline"},
			Env:    env,
			Dir:    dir,
		}, 1024)
		if err != nil || !res.FloodKilled || !res.OutputTruncated {
			t.Fatalf("res=%+v err=%v, want FloodKilled+OutputTruncated", res, err)
		}
	})

	t.Run("background-child-pipe-drain", func(t *testing.T) {
		started := time.Now()
		res, err := execImpl.Run(context.Background(), CommandSpec{
			Binary: "/bin/sh",
			Args:   []string{"-c", "(sleep 30) & echo leader-done"},
			Env:    env,
			Dir:    dir,
		}, 1024)
		if err != nil || res.ExitCode != 0 || !strings.Contains(string(res.Stdout), "leader-done") {
			t.Fatalf("res=%+v err=%v", res, err)
		}
		if time.Since(started) > 3*time.Second {
			t.Fatalf("background child hung pipe drain for %v", time.Since(started))
		}
	})

	t.Run("kill-and-reap-with-stub-cli", func(t *testing.T) {
		logFile := filepath.Join(dir, "cli.log")
		stubBin := filepath.Join(dir, "fake-docker")
		script := "#!/bin/sh\n" +
			"printf 'ARGS:%s|HOME:%s\\n' \"$*\" \"$HOME\" >> \"" + logFile + "\"\n" +
			"if [ \"$1\" = \"ps\" ]; then printf 'cid1\\ncid2\\n'; fi\n"
		if err := os.WriteFile(stubBin, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		if !execImpl.BinaryAvailable(stubBin) {
			t.Fatal("BinaryAvailable returned false for existing executable stub")
		}
		cliEnv := []string{"PATH=/usr/bin:/bin", "HOME=/tmp/stable-cli-home"}
		if err := execImpl.KillContainer(context.Background(), CommandSpec{
			Binary: stubBin,
			Args:   []string{"rm", "-f", "turing-xtool-deadbeef"},
			Env:    cliEnv,
			Dir:    dir,
		}); err != nil {
			t.Fatalf("KillContainer: %v", err)
		}
		if err := execImpl.ReapOrphanContainers(context.Background(), stubBin, cliEnv, ContainerManagedLabel); err != nil {
			t.Fatalf("ReapOrphanContainers: %v", err)
		}
		rawLog, err := os.ReadFile(logFile)
		if err != nil {
			t.Fatal(err)
		}
		got := string(rawLog)
		for _, want := range []string{
			"ARGS:rm -f turing-xtool-deadbeef|HOME:/tmp/stable-cli-home",
			"ARGS:ps -aq --filter label=" + ContainerManagedLabel + "|HOME:/tmp/stable-cli-home",
			"ARGS:rm -f cid1 cid2|HOME:/tmp/stable-cli-home",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("stub cli log missing %q:\n%s", want, got)
			}
		}
	})
}

func TestValidateContainerConfigFailsClosedOnUnsafeOverrides(t *testing.T) {
	badCases := map[string]ContainerConfig{
		"missing-image-when-required": {},
		"flag-like-image":             {Image: "--privileged"},
		"image-with-spaces":           {Image: "alpine:3.20 --net=host"},
		"unknown-runtime":             {Image: "alpine:3.20", RuntimeBinary: "/bin/sh"},
		"runtime-with-flags":          {Image: "alpine:3.20", RuntimeBinary: "docker --privileged"},
		"root-user-name":              {Image: "alpine:3.20", User: "root"},
		"root-uid-zero":               {Image: "alpine:3.20", User: "0:65534"},
		"root-gid-zero":               {Image: "alpine:3.20", User: "65534:0"},
		"network-bridge-override":     {Image: "alpine:3.20", NetworkMode: "bridge"},
		"network-host-override":       {Image: "alpine:3.20", NetworkMode: "host"},
		"memory-too-low":              {Image: "alpine:3.20", MemoryMB: 16},
		"memory-too-high":             {Image: "alpine:3.20", MemoryMB: 4096},
		"cpus-zero":                   {Image: "alpine:3.20", CPUs: "0"},
		"cpus-too-high":               {Image: "alpine:3.20", CPUs: "8.0"},
		"cpus-flag":                   {Image: "alpine:3.20", CPUs: "-1"},
		"pids-too-low":                {Image: "alpine:3.20", PIDsLimit: 4},
		"pids-too-high":               {Image: "alpine:3.20", PIDsLimit: 1024},
		"tmpfs-too-low":               {Image: "alpine:3.20", TmpfsMB: 1},
		"tmpfs-too-high":              {Image: "alpine:3.20", TmpfsMB: 1024},
	}
	for name, cfg := range badCases {
		t.Run(name, func(t *testing.T) {
			if _, err := ValidateContainerConfig(cfg, true); err == nil {
				t.Fatalf("ValidateContainerConfig accepted unsafe config %s: %+v", name, cfg)
			}
		})
	}
}

func TestRedactOutputPreviewScrubsSecretsPEMBlocksAndBoundsUTF8(t *testing.T) {
	raw := strings.Join([]string{
		"safe line",
		"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.sig",
		"TOKEN=ghp_1234567890abcdef",
		"-----BEGIN RSA PRIVATE KEY-----",
		"MIIEowIBAAKCAQEAsecretKeyBodyLine1",
		"MIIEowIBAAKCAQEAsecretKeyBodyLine2",
		"-----END RSA PRIVATE KEY-----",
		"ok end",
	}, "\n")
	got := RedactOutputPreview(raw, 1024)
	for _, secret := range []string{
		"eyJhbGci", "ghp_1234567890abcdef",
		"secretKeyBodyLine1", "secretKeyBodyLine2",
	} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q leaked into redacted test preview: %q", secret, got)
		}
	}
	if !strings.Contains(got, "safe line") || !strings.Contains(got, "[redacted]") || !strings.Contains(got, "ok end") {
		t.Fatalf("unexpected redacted preview: %q", got)
	}

	truncatedPEM := "prefix\n-----BEGIN PRIVATE KEY-----\nBASE64SECRETBODYLINE\nMOREKEYBYTES"
	gotTrunc := RedactOutputPreview(truncatedPEM, 1024)
	if strings.Contains(gotTrunc, "BASE64SECRETBODYLINE") || strings.Contains(gotTrunc, "MOREKEYBYTES") {
		t.Fatalf("truncated PEM body leaked into redacted preview: %q", gotTrunc)
	}
	if !strings.Contains(gotTrunc, "prefix") || !strings.Contains(gotTrunc, "[redacted]") {
		t.Fatalf("unexpected truncated PEM preview: %q", gotTrunc)
	}

	long := strings.Repeat("é", 200)
	bounded := RedactOutputPreview(long, 64)
	if len(bounded) > 64 {
		t.Fatalf("bounded length = %d > 64", len(bounded))
	}
}
