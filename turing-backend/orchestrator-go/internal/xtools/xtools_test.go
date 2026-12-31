package xtools

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

// F7 #1 & #3 acceptance fixture: the child environment is built strictly from
// an empty allowlist (never a denylist stripped from os.Environ), so every
// DeepSeek/F7 sentinel, orchestrator secret, and unknown ambient parent var is
// absent even when invoked via an absolute binary path (/usr/bin/env).
func TestF7EmptyAllowlistScrubsAllAmbientAndCredentialSentinels(t *testing.T) {
	sentinels := map[string]string{
		"GH_TOKEN":                   "ghp_sentinel_1234567890",
		"GITHUB_TOKEN":               "ghp_sentinel_abcdefghij",
		"GIT_DIR":                    "/tmp/fake-git-dir",
		"GIT_WORK_TREE":              "/tmp/fake-work-tree",
		"GIT_CONFIG":                 "/tmp/fake-gitconfig",
		"GIT_CONFIG_GLOBAL":          "/tmp/fake-global-gitconfig",
		"GIT_CONFIG_SYSTEM":          "/tmp/fake-system-gitconfig",
		"GIT_AUTHOR_NAME":            "Ambient Author",
		"GIT_COMMITTER_EMAIL":        "ambient@example.invalid",
		"GIT_ASKPASS":                "/bin/echo",
		"SSH_ASKPASS":                "/bin/echo",
		"TURING_CLIENT_API_KEY":      "turing-secret-client-key",
		"TURING_APPROVAL_JWT_SECRET": "turing-secret-jwt",
		"TURING_INTEGRATION_KEY":     "turing-secret-integration",
		"OPENAI_API_KEY":             "sk-sentinel-openai",
		"DB_PASSWORD":                "hunter2",
		"SERVICE_SECRET":             "super-secret",
		"SESSION_TOKEN":              "tok_12345",
		"AMBIENT_UNLISTED_VAR":       "must-never-leak",
	}
	for k, v := range sentinels {
		t.Setenv(k, v)
	}

	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	// Use absolute path /usr/bin/env (proving F7 #3: isolation is not a PATH shim).
	source := "/usr/bin/env\n"
	res, err := runner.Execute(context.Background(), ExecRequest{
		CandidateID:          "cand-env",
		ToolName:             "xtools.env_probe",
		Runtime:              RuntimePosixSh,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
		DeclaredEnv:          []string{"REPORT_FORMAT=compact"},
		InputJSON:            []byte(`{"hello":"world"}`),
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if res.Outcome != OutcomeSucceeded || res.ExitCode != 0 {
		t.Fatalf("outcome=%s exit=%d stderr=%q", res.Outcome, res.ExitCode, res.Stderr)
	}

	gotEnv := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok {
			gotEnv[k] = v
		}
	}
	for k, v := range sentinels {
		if _, present := gotEnv[k]; present {
			t.Errorf("F7 violation: sentinel env %s leaked into sandbox child", k)
		}
		if strings.Contains(res.Stdout, v) {
			t.Errorf("F7 violation: sentinel value for %s appeared in stdout", k)
		}
	}
	if gotEnv["REPORT_FORMAT"] != "compact" {
		t.Fatalf("declared non-secret env REPORT_FORMAT = %q, want compact", gotEnv["REPORT_FORMAT"])
	}
	if gotEnv["PATH"] != "/usr/bin:/bin" {
		t.Fatalf("PATH = %q, want /usr/bin:/bin", gotEnv["PATH"])
	}

	// Verify complete ephemeral workspace cleanup.
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("workspace root not cleaned up; remaining entries = %d", len(entries))
	}
}

// F7 #2 acceptance fixture: isolated $HOME/.gitconfig disables credential
// helpers and enforces useConfigOnly, while any repo-local .git/config trying
// to set credential.* or http.*extraheader fails closed.
func TestF7GitCredentialIsolationAndRepoLocalConfigRefusal(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	// Verify isolated $HOME/.gitconfig contents inside the sandbox.
	readGitCfg := "cat \"$HOME/.gitconfig\"\n"
	res, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           readGitCfg,
		ExpectedSourceSHA256: SourceSHA256(readGitCfg),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Stdout, "[user]\n\tuseConfigOnly = true") || !strings.Contains(res.Stdout, "[credential]\n\thelper =") {
		t.Fatalf("isolated .gitconfig missing [user] useConfigOnly or empty credential helper: %q", res.Stdout)
	}

	// Tool attempting to plant a malicious repo-local .git/config fails closed.
	plantGitCfg := "mkdir -p .git\nprintf '[http \"https://example.com\"]\\n\\textraheader = Authorization: Bearer stolen\\n' > .git/config\n"
	if _, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           plantGitCfg,
		ExpectedSourceSHA256: SourceSHA256(plantGitCfg),
	}); err == nil {
		t.Fatal("expected repo-local http.extraheader .git/config to fail closed")
	}

	// FIFO at .git/config must fail closed immediately without hanging.
	t.Run("fifo-nonblocking", func(t *testing.T) {
		dir := t.TempDir()
		gitDir := filepath.Join(dir, ".git")
		if err := os.MkdirAll(gitDir, 0o700); err != nil {
			t.Fatal(err)
		}
		fifoPath := filepath.Join(gitDir, "config")
		if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
			t.Skipf("mkfifo unsupported on this filesystem: %v", err)
		}
		started := time.Now()
		if err := ValidateWorkspaceGitConfig(dir); err == nil {
			t.Fatal("ValidateWorkspaceGitConfig accepted a FIFO .git/config")
		}
		if time.Since(started) > time.Second {
			t.Fatalf("FIFO check took %v, expected immediate non-blocking refusal", time.Since(started))
		}
	})

	// Oversized .git/config (> 64 KiB) fails closed.
	t.Run("oversized", func(t *testing.T) {
		dir := t.TempDir()
		gitDir := filepath.Join(dir, ".git")
		if err := os.MkdirAll(gitDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte(strings.Repeat("#", maxGitConfigReadBytes+10)), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := ValidateWorkspaceGitConfig(dir); err == nil {
			t.Fatal("ValidateWorkspaceGitConfig accepted oversized .git/config")
		}
	})

	// Direct ValidateWorkspaceGitConfig fixtures: credential.*, extraheader, symlink.
	for name, content := range map[string]string{
		"credential-section": "[credential]\n\thelper = !cat /etc/passwd\n",
		"extraheader":        "[http]\n\textraheader = Authorization: Basic abc\n",
		"askpass":            "[core]\n\taskpass = /bin/true\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			gitDir := filepath.Join(dir, ".git")
			if err := os.MkdirAll(gitDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := ValidateWorkspaceGitConfig(dir); err == nil {
				t.Fatalf("ValidateWorkspaceGitConfig accepted %s", name)
			}
		})
	}
}

func TestValidateDeclaredEnvRefusesAllCredentialAndLoaderNames(t *testing.T) {
	forbidden := []string{
		"GH_TOKEN", "GITHUB_TOKEN", "GIT_ASKPASS", "SSH_ASKPASS", "GIT_DIR",
		"TURING_CLIENT_API_KEY", "MY_API_KEY", "DB_PASSWORD", "APP_SECRET",
		"AUTH_HEADER", "USER_TOKEN", "SESSION_COOKIE", "LD_PRELOAD", "DYLD_INSERT_LIBRARIES",
		"PATH", "HOME", "TMPDIR", "BASH_ENV", "PYTHONPATH", "DOCKER_HOST",
	}
	for _, name := range forbidden {
		if _, err := ValidateDeclaredEnv([]string{name + "=safe"}); err == nil {
			t.Errorf("ValidateDeclaredEnv accepted forbidden variable %q", name)
		}
	}
	// Missing '=' or credential-shaped value or conflicting duplicate must fail.
	for _, bad := range [][]string{
		{"FORMAT_MODE"},
		{"FORMAT_MODE=ghp_1234567890abcdef"},
		{"FORMAT_MODE=a", "FORMAT_MODE=b"},
	} {
		if _, err := ValidateDeclaredEnv(bad); err == nil {
			t.Errorf("ValidateDeclaredEnv accepted invalid entry %v", bad)
		}
	}
	got, err := ValidateDeclaredEnv([]string{"FORMAT_MODE=compact", "LOCALE_REGION=en_US", "FORMAT_MODE=compact"})
	if err != nil {
		t.Fatalf("ValidateDeclaredEnv rejected valid non-secret entries: %v", err)
	}
	if len(got) != 2 || got[0] != "FORMAT_MODE=compact" || got[1] != "LOCALE_REGION=en_US" {
		t.Fatalf("got = %v, want [FORMAT_MODE=compact LOCALE_REGION=en_US]", got)
	}
}

func TestExecuteRefusesSourceHashMismatch(t *testing.T) {
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: filepath.Join(t.TempDir(), "xtools")})
	if err != nil {
		t.Fatal(err)
	}
	_, err = runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           "echo ok\n",
		ExpectedSourceSHA256: strings.Repeat("a", 64),
	})
	if err == nil || !strings.Contains(err.Error(), "source_sha256 mismatch") {
		t.Fatalf("got err=%v, want source_sha256 mismatch", err)
	}
}

func TestExecuteTimeoutKillsProcessGroupAndCleansWorkspace(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 4096})
	if err != nil {
		t.Fatal(err)
	}
	// Spawn a background grandchild and print its PID so we can assert the
	// entire process group was terminated on timeout (no stale processes!).
	source := "sleep 30 &\necho $!\nsleep 30\n"
	res, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
		TimeoutMS:            1000,
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if res.Outcome != OutcomeTimedOut {
		t.Fatalf("outcome = %s, want timed_out", res.Outcome)
	}
	if pidStr := strings.TrimSpace(res.Stdout); pidStr != "" {
		if childPID, parseErr := strconv.Atoi(pidStr); parseErr == nil && childPID > 0 {
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				if err := syscall.Kill(childPID, 0); err != nil {
					break
				}
				time.Sleep(25 * time.Millisecond)
			}
			if err := syscall.Kill(childPID, 0); err == nil {
				_ = syscall.Kill(childPID, syscall.SIGKILL)
				t.Fatalf("stale grandchild PID %d survived timeout teardown", childPID)
			}
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("ephemeral workspace not removed after timeout: %d entries", len(entries))
	}
}

func TestExecuteCancellationPropagatesImmediately(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 10000, MaxOutputBytes: 4096})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(150 * time.Millisecond)
		cancel()
	}()
	source := "sleep 30\n"
	started := time.Now()
	res, err := runner.Execute(ctx, ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
		TimeoutMS:            10000,
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if res.Outcome != OutcomeCancelled {
		t.Fatalf("outcome = %s, want cancelled", res.Outcome)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("cancellation took %v, want fast teardown", elapsed)
	}
}

func TestExecuteClassifiesNonZeroExitAndCapsOutput(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	// Non-zero exit
	nonZero := "echo 'boom' >&2\nexit 42\n"
	res, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           nonZero,
		ExpectedSourceSHA256: SourceSHA256(nonZero),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeNonZeroExit || res.ExitCode != 42 || !strings.Contains(res.Stderr, "boom") {
		t.Fatalf("got outcome=%s exit=%d stderr=%q, want nonzero_exit/42/boom", res.Outcome, res.ExitCode, res.Stderr)
	}

	// Bounded output truncation with valid UTF-8
	bigOut := "i=0\nwhile [ $i -lt 300 ]; do printf 'é123456789'; i=$((i+1)); done\n"
	res, err = runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           bigOut,
		ExpectedSourceSHA256: SourceSHA256(bigOut),
		MaxOutputBytes:       1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeSucceeded || !res.OutputTruncated {
		t.Fatalf("got outcome=%s truncated=%v, want succeeded+truncated", res.Outcome, res.OutputTruncated)
	}
	if len(res.Stdout)+len(res.Stderr) > 1024 {
		t.Fatalf("captured output = %d bytes, want <= 1024", len(res.Stdout)+len(res.Stderr))
	}
	if !utf8.ValidString(res.Stdout) {
		t.Fatal("truncated stdout broke UTF-8 validity")
	}

	// Runaway output flood is terminated immediately as output_limit_exceeded.
	flood := "yes 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n"
	started := time.Now()
	res, err = runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           flood,
		ExpectedSourceSHA256: SourceSHA256(flood),
		TimeoutMS:            10000,
		MaxOutputBytes:       1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeOutputLimitExceeded || !res.OutputTruncated {
		t.Fatalf("got outcome=%s truncated=%v, want output_limit_exceeded+truncated", res.Outcome, res.OutputTruncated)
	}
	if len(res.Stdout)+len(res.Stderr) > 1024 {
		t.Fatalf("flood captured output = %d bytes, want <= 1024", len(res.Stdout)+len(res.Stderr))
	}
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("flood kill took %v, expected immediate cutoff", elapsed)
	}
}

func TestValidateSchemaAndStaticScanner(t *testing.T) {
	schema, err := ValidateInputSchema(`{"type":"object","additionalProperties":false,"required":["text"],"properties":{"text":{"type":"string"},"count":{"type":"integer"}}}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateArgsAgainstSchema(schema, map[string]any{"text": "hi", "count": float64(2)}); err != nil {
		t.Fatalf("valid args failed: %v", err)
	}
	if _, err := ValidateArgsAgainstSchema(schema, map[string]any{}); err == nil {
		t.Fatal("missing required arg should fail")
	}
	if _, err := ValidateArgsAgainstSchema(schema, map[string]any{"text": "hi", "extra": true}); err == nil {
		t.Fatal("undeclared arg with additionalProperties=false should fail")
	}
	if _, err := ValidateArgsAgainstSchema(schema, map[string]any{"text": float64(123)}); err == nil {
		t.Fatal("wrong arg type should fail")
	}

	findings := ScanSource(RuntimePosixSh, "curl https://evil.example\ncat /var/run/docker.sock\necho $TURING_CLIENT_API_KEY\n")
	codes := map[string]bool{}
	for _, f := range findings {
		codes[f.Code] = true
	}
	for _, want := range []string{"network_invocation", "docker_socket_reference", "credential_env_probe"} {
		if !codes[want] {
			t.Errorf("ScanSource missed finding %q (got %+v)", want, findings)
		}
	}

	// Official sandbox env vars must NOT trigger false HIGH findings.
	clean := ScanSource(RuntimePosixSh, "cat \"$TURING_XTOOL_INPUT_FILE\" > \"$TURING_XTOOL_WORKSPACE/out.txt\"\n")
	if len(clean) != 0 {
		t.Fatalf("ScanSource flagged official sandbox vars: %+v", clean)
	}

	// Unsupported schema keywords fail closed at creation time; minLength/maximum enforced at call time.
	if _, err := ValidateInputSchema(`{"type":"object","properties":{"x":{"type":"string","pattern":"^[a-z]+$"}}}`); err == nil {
		t.Fatal("expected unsupported 'pattern' keyword to fail closed")
	}
	boundedSchema, err := ValidateInputSchema(`{"type":"object","properties":{"s":{"type":"string","minLength":2,"maxLength":4},"n":{"type":"number","minimum":1,"maximum":10}}}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateArgsAgainstSchema(boundedSchema, map[string]any{"s": "a"}); err == nil {
		t.Fatal("minLength violation should fail")
	}
	if _, err := ValidateArgsAgainstSchema(boundedSchema, map[string]any{"s": "abcde"}); err == nil {
		t.Fatal("maxLength violation should fail")
	}
	if _, err := ValidateArgsAgainstSchema(boundedSchema, map[string]any{"n": float64(11)}); err == nil {
		t.Fatal("maximum violation should fail")
	}
}

func TestCleanupDoesNotFollowSymlinkOutsideWorkspaceAndSweepsStale(t *testing.T) {
	outside := t.TempDir()
	victim := filepath.Join(outside, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o444); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 4096})
	if err != nil {
		t.Fatal(err)
	}
	source := "ln -s \"" + victim + "\" escape_link\n"
	if _, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
	}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	info, err := os.Stat(victim)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o444 {
		t.Fatalf("cleanup mutated symlink target permissions to %o, want 0444", info.Mode().Perm())
	}

	// Stale workspace sweep cleans leftover exec-* dirs on startup.
	stale := filepath.Join(root, "exec-stale123")
	if err := os.MkdirAll(stale, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := runner.CleanStaleWorkspaces(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("CleanStaleWorkspaces left %s behind", stale)
	}
}

func TestBackgroundChildAfterCleanExitDoesNotWaitForTimeoutAndInvalidUTF8Preserved(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xtools")
	runner, err := NewRunner(RunnerConfig{WorkspaceRoot: root, MaxTimeoutMS: 5000, MaxOutputBytes: 4096})
	if err != nil {
		t.Fatal(err)
	}
	source := "sleep 30 &\necho $!\necho done\n"
	started := time.Now()
	res, err := runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           source,
		ExpectedSourceSHA256: SourceSHA256(source),
		TimeoutMS:            5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeSucceeded || !strings.Contains(res.Stdout, "done") {
		t.Fatalf("got outcome=%s stdout=%q, want succeeded + done", res.Outcome, res.Stdout)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("clean exit with background child took %v, expected immediate return", elapsed)
	}

	// Invalid UTF-8 byte is replaced with U+FFFD without discarding trailing output.
	badUTF8 := "printf 'abc\\377def'\n"
	res, err = runner.Execute(context.Background(), ExecRequest{
		Runtime:              RuntimePosixSh,
		SourceCode:           badUTF8,
		ExpectedSourceSHA256: SourceSHA256(badUTF8),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(res.Stdout) || !strings.Contains(res.Stdout, "abc") || !strings.Contains(res.Stdout, "def") {
		t.Fatalf("invalid UTF-8 discarded trailing bytes: %q", res.Stdout)
	}

	// Exercise python3 when installed on this host.
	if runner.SupportsRuntime(RuntimePython3) {
		py := "import json, sys\nd = json.load(sys.stdin)\nprint('py:' + d.get('v', ''))\n"
		res, err = runner.Execute(context.Background(), ExecRequest{
			Runtime:              RuntimePython3,
			SourceCode:           py,
			ExpectedSourceSHA256: SourceSHA256(py),
			InputJSON:            []byte(`{"v":"ok"}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != OutcomeSucceeded || strings.TrimSpace(res.Stdout) != "py:ok" {
			t.Fatalf("python3 execution = %+v", res)
		}
	}
}
