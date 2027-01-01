package xtools

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

type ExecOutcome string

const (
	OutcomeSucceeded           ExecOutcome = "succeeded"
	OutcomeNonZeroExit         ExecOutcome = "nonzero_exit"
	OutcomeTimedOut            ExecOutcome = "timed_out"
	OutcomeCancelled           ExecOutcome = "cancelled"
	OutcomeOutputLimitExceeded ExecOutcome = "output_limit_exceeded"
)

// RunnerConfig controls global ceilings for the confined out-of-process runner.
type RunnerConfig struct {
	WorkspaceRoot   string
	MaxTimeoutMS    int
	MaxOutputBytes  int
	SandboxMode     SandboxMode
	Container       ContainerConfig
	CommandExecutor CommandExecutor
}

// ExecRequest is one verified, approved execution request.
type ExecRequest struct {
	CandidateID          string
	ToolName             string
	Runtime              Runtime
	SourceCode           string
	ExpectedSourceSHA256 string
	// DeclaredEnv holds validated non-secret NAME=VALUE entries.
	DeclaredEnv    []string
	InputJSON      []byte
	TimeoutMS      int
	MaxOutputBytes int
}

// ExecResult captures the bounded outcome of one confined execution.
type ExecResult struct {
	Outcome         ExecOutcome
	ExitCode        int
	Stdout          string
	Stderr          string
	OutputTruncated bool
	DurationMS      int64
	SourceSHA256    string
}

// Runner executes approved custom tools out-of-process in ephemeral 0700
// workspaces with F7 empty-allowlist environments and process-group teardown.
type Runner struct {
	workspaceRoot  string
	maxTimeoutMS   int
	maxOutputBytes int
}

// NewRunner creates a Runner with validated global ceilings.
func NewRunner(cfg RunnerConfig) (*Runner, error) {
	cleanRoot, maxTimeout, maxOutput, err := validateBaseRunnerConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &Runner{
		workspaceRoot:  cleanRoot,
		maxTimeoutMS:   maxTimeout,
		maxOutputBytes: maxOutput,
	}, nil
}

func validateBaseRunnerConfig(cfg RunnerConfig) (string, int, int, error) {
	root := strings.TrimSpace(cfg.WorkspaceRoot)
	if root == "" {
		root = filepath.Join(os.TempDir(), "turing-xtools-workspaces")
	}
	cleanRoot := filepath.Clean(root)
	if !filepath.IsAbs(cleanRoot) || cleanRoot == "/" {
		return "", 0, 0, errors.New("xtools workspace root must be a non-root absolute path")
	}
	maxTimeout := cfg.MaxTimeoutMS
	if maxTimeout == 0 {
		maxTimeout = DefaultTimeoutMS
	}
	if maxTimeout < MinTimeoutMS || maxTimeout > MaxTimeoutMS {
		return "", 0, 0, fmt.Errorf("xtools max timeout must be between %d and %d ms", MinTimeoutMS, MaxTimeoutMS)
	}
	maxOutput := cfg.MaxOutputBytes
	if maxOutput == 0 {
		maxOutput = DefaultOutputBytes
	}
	if maxOutput < MinOutputBytes || maxOutput > MaxOutputBytes {
		return "", 0, 0, fmt.Errorf("xtools max output bytes must be between %d and %d", MinOutputBytes, MaxOutputBytes)
	}
	return cleanRoot, maxTimeout, maxOutput, nil
}

func (r *Runner) MaxTimeoutMS() int   { return r.maxTimeoutMS }
func (r *Runner) MaxOutputBytes() int { return r.maxOutputBytes }

// NetworkIsolated reports whether this runner enforces an OS-level network
// namespace or isolated network-less container boundary. The in-container
// subprocess runner does not create a network namespace and therefore reports
// false honestly so approval previews never claim an unenforced guarantee.
func (*Runner) NetworkIsolated() bool { return false }

// SandboxMode returns the active isolation backend for this runner.
func (*Runner) SandboxMode() SandboxMode { return SandboxModeSubprocess }

// SupportsRuntime reports whether the fixed absolute interpreter binary for rt
// is installed on this host/container.
func (*Runner) SupportsRuntime(rt Runtime) bool {
	_, _, err := resolveRuntimeBinary(rt)
	return err == nil
}

// AvailableRuntimes returns the subset of supported runtimes whose fixed
// interpreter binaries are actually present on this host/container.
func (r *Runner) AvailableRuntimes() []Runtime {
	out := make([]Runtime, 0, 2)
	for _, rt := range []Runtime{RuntimePosixSh, RuntimePython3} {
		if r.SupportsRuntime(rt) {
			out = append(out, rt)
		}
	}
	return out
}

// CleanStaleWorkspaces sweeps any leftover ephemeral `exec-*` directories
// remaining under workspaceRoot after a prior process crash without ever
// following symlinks outside the workspace.
func (r *Runner) CleanStaleWorkspaces() error {
	return cleanStaleWorkspacesIn(r.workspaceRoot)
}

func cleanStaleWorkspacesIn(workspaceRoot string) error {
	entries, err := os.ReadDir(workspaceRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "exec-") {
			continue
		}
		target := filepath.Join(workspaceRoot, entry.Name())
		info, lstatErr := os.Lstat(target)
		if lstatErr != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			_ = os.Remove(target)
			continue
		}
		if info.IsDir() {
			removeWorkspaceTreeSafely(target)
		}
	}
	return nil
}

// Execute runs one approved tool in an ephemeral 0700 workspace with an
// empty-allowlist scrubbed environment, process-group isolation, bounded I/O,
// and unconditional cleanup.
func (r *Runner) Execute(ctx context.Context, req ExecRequest) (ExecResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return ExecResult{Outcome: OutcomeCancelled, ExitCode: -1}, nil
	}
	if _, err := ValidateRuntime(string(req.Runtime)); err != nil {
		return ExecResult{}, err
	}
	if err := ValidateSource(req.SourceCode); err != nil {
		return ExecResult{}, err
	}
	actualHash := SourceSHA256(req.SourceCode)
	if !EqualSHA256(actualHash, req.ExpectedSourceSHA256) {
		return ExecResult{}, errors.New("source_sha256 mismatch: refusing to execute unverified code")
	}
	if len(req.InputJSON) > MaxInputArgsBytes {
		return ExecResult{}, fmt.Errorf("input JSON exceeds %d bytes", MaxInputArgsBytes)
	}
	inputBytes := req.InputJSON
	if len(inputBytes) == 0 {
		inputBytes = []byte("{}")
	}
	timeoutMS, err := ClampTimeoutMS(req.TimeoutMS, r.maxTimeoutMS)
	if err != nil {
		return ExecResult{}, err
	}
	maxOutput, err := ClampMaxOutputBytes(req.MaxOutputBytes, r.maxOutputBytes)
	if err != nil {
		return ExecResult{}, err
	}
	interpreter, interpreterArgs, err := resolveRuntimeBinary(req.Runtime)
	if err != nil {
		return ExecResult{}, err
	}

	paths, cleanup, err := r.prepareWorkspace(req.SourceCode, inputBytes)
	if err != nil {
		return ExecResult{}, err
	}
	defer cleanup()

	// Re-verify the written script bytes match the approved SHA-256 right
	// before spawning the child process.
	writtenScript, err := os.ReadFile(paths.ScriptFile)
	if err != nil {
		return ExecResult{}, fmt.Errorf("verify staged script: %w", err)
	}
	if !EqualSHA256(SourceSHA256(string(writtenScript)), req.ExpectedSourceSHA256) {
		return ExecResult{}, errors.New("staged script hash mismatch")
	}

	env, err := BuildScrubbedEnv(paths, req.DeclaredEnv)
	if err != nil {
		return ExecResult{}, err
	}

	execCtx, cancelExec := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	defer cancelExec()

	args := append(interpreterArgs, paths.ScriptFile)
	started := time.Now()
	procRes, runErr := runProcessWithPipes(execCtx, CommandSpec{
		Binary: interpreter,
		Args:   args,
		Env:    env,
		Stdin:  inputBytes,
		Dir:    paths.WorkDir,
	}, maxOutput)
	durationMS := time.Since(started).Milliseconds()
	if runErr != nil {
		return ExecResult{}, fmt.Errorf("sandboxed tool execution failed: %w", runErr)
	}

	// Validate that no forbidden repo-local git credential config was created
	// inside the ephemeral workspace before cleanup wipes it.
	if gitErr := ValidateWorkspaceGitConfig(paths.WorkDir); gitErr != nil {
		return ExecResult{}, gitErr
	}

	stdoutStr, stdoutCut := sanitizeUTF8Bounded(procRes.Stdout, maxOutput)
	stderrStr, stderrCut := sanitizeUTF8Bounded(procRes.Stderr, maxOutput-len(stdoutStr))
	res := ExecResult{
		Stdout:          stdoutStr,
		Stderr:          stderrStr,
		OutputTruncated: procRes.OutputTruncated || stdoutCut || stderrCut,
		DurationMS:      durationMS,
		SourceSHA256:    actualHash,
	}

	switch {
	case ctx.Err() != nil || procRes.Cancelled:
		res.Outcome = OutcomeCancelled
		res.ExitCode = -1
	case procRes.FloodKilled:
		res.Outcome = OutcomeOutputLimitExceeded
		res.ExitCode = -1
	case procRes.TimedOut || execCtx.Err() == context.DeadlineExceeded:
		res.Outcome = OutcomeTimedOut
		res.ExitCode = -1
	case procRes.ExitCode != 0:
		res.Outcome = OutcomeNonZeroExit
		res.ExitCode = procRes.ExitCode
	default:
		res.Outcome = OutcomeSucceeded
		res.ExitCode = 0
	}
	return res, nil
}

// runProcessWithPipes executes one child command in its own OS process group
// with explicit stdout/stderr pipes, shared output + flood budget, immediate
// process-group SIGKILL on leader exit/timeout/cancel, and bounded 250 ms pipe
// draining so background children or setsid grandchildren cannot hang callers.
func runProcessWithPipes(ctx context.Context, spec CommandSpec, maxOutputBytes int) (CommandResult, error) {
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	floodThreshold := max(maxOutputBytes*8, 512*1024)
	budget := newSharedOutputBudget(maxOutputBytes, floodThreshold, cancelRun)
	stdoutCap := &cappedWriter{budget: budget}
	stderrCap := &cappedWriter{budget: budget}

	outR, outW, err := os.Pipe()
	if err != nil {
		return CommandResult{}, fmt.Errorf("create stdout pipe: %w", err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		_ = outR.Close()
		_ = outW.Close()
		return CommandResult{}, fmt.Errorf("create stderr pipe: %w", err)
	}

	cmd := exec.Command(spec.Binary, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = spec.Env
	cmd.Stdin = bytes.NewReader(spec.Stdin)
	cmd.Stdout = outW
	cmd.Stderr = errW
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		_ = outR.Close()
		_ = outW.Close()
		_ = errR.Close()
		_ = errW.Close()
		return CommandResult{}, err
	}
	_ = outW.Close()
	_ = errW.Close()
	pid := cmd.Process.Pid

	var copyWG sync.WaitGroup
	copyWG.Add(2)
	go func() {
		defer copyWG.Done()
		_, _ = io.Copy(stdoutCap, outR)
	}()
	go func() {
		defer copyWG.Done()
		_, _ = io.Copy(stderrCap, errR)
	}()

	waitDone := make(chan struct{})
	var killOnce sync.Once
	killProcessGroup := func() {
		killOnce.Do(func() {
			if pid > 0 {
				_ = syscall.Kill(-pid, syscall.SIGKILL)
			}
		})
	}
	go func() {
		select {
		case <-runCtx.Done():
			killProcessGroup()
		case <-waitDone:
		}
	}()

	waitErr := cmd.Wait()
	close(waitDone)
	if pid > 0 {
		_ = syscall.Kill(-pid, syscall.SIGKILL)
	}
	copyDone := make(chan struct{})
	go func() {
		copyWG.Wait()
		close(copyDone)
	}()
	select {
	case <-copyDone:
	case <-time.After(250 * time.Millisecond):
		_ = outR.Close()
		_ = errR.Close()
		<-copyDone
	}
	_ = outR.Close()
	_ = errR.Close()

	res := CommandResult{
		Stdout:          stdoutCap.Bytes(),
		Stderr:          stderrCap.Bytes(),
		OutputTruncated: budget.Truncated(),
		FloodKilled:     budget.FloodKilled(),
	}
	switch {
	case budget.FloodKilled():
		res.ExitCode = -1
		return res, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.TimedOut = true
		res.ExitCode = -1
		return res, nil
	case ctx.Err() != nil:
		res.Cancelled = true
		res.ExitCode = -1
		return res, nil
	case waitErr != nil:
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, nil
		}
		return res, waitErr
	default:
		res.ExitCode = 0
		return res, nil
	}
}

func (r *Runner) prepareWorkspace(source string, inputJSON []byte) (WorkspacePaths, func(), error) {
	if err := os.MkdirAll(r.workspaceRoot, 0o700); err != nil {
		return WorkspacePaths{}, nil, fmt.Errorf("create xtools workspace root: %w", err)
	}
	if err := os.Chmod(r.workspaceRoot, 0o700); err != nil {
		return WorkspacePaths{}, nil, fmt.Errorf("secure xtools workspace root: %w", err)
	}
	var suffix [12]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return WorkspacePaths{}, nil, fmt.Errorf("generate ephemeral workspace id: %w", err)
	}
	rootDir := filepath.Join(r.workspaceRoot, "exec-"+hex.EncodeToString(suffix[:]))
	if err := os.Mkdir(rootDir, 0o700); err != nil {
		return WorkspacePaths{}, nil, fmt.Errorf("create ephemeral workspace: %w", err)
	}
	cleanup := func() {
		removeWorkspaceTreeSafely(rootDir)
	}

	homeDir := filepath.Join(rootDir, "home")
	tmpDir := filepath.Join(rootDir, "tmp")
	workDir := filepath.Join(rootDir, "work")
	for _, dir := range []string{homeDir, tmpDir, workDir} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			cleanup()
			return WorkspacePaths{}, nil, fmt.Errorf("create workspace subdir: %w", err)
		}
	}
	gitConfigFile, err := WriteIsolatedGitConfig(homeDir)
	if err != nil {
		cleanup()
		return WorkspacePaths{}, nil, err
	}
	scriptFile := filepath.Join(rootDir, "script")
	if err := os.WriteFile(scriptFile, []byte(source), 0o400); err != nil {
		cleanup()
		return WorkspacePaths{}, nil, fmt.Errorf("stage script: %w", err)
	}
	inputFile := filepath.Join(rootDir, "input.json")
	if err := os.WriteFile(inputFile, inputJSON, 0o400); err != nil {
		cleanup()
		return WorkspacePaths{}, nil, fmt.Errorf("stage input: %w", err)
	}
	return WorkspacePaths{
		RootDir:       rootDir,
		HomeDir:       homeDir,
		TmpDir:        tmpDir,
		WorkDir:       workDir,
		ScriptFile:    scriptFile,
		InputFile:     inputFile,
		GitConfigFile: gitConfigFile,
	}, cleanup, nil
}

// resolveRuntimeBinary resolves a fixed absolute interpreter path without ever
// consulting the host's ambient PATH (F7 #3).
func resolveRuntimeBinary(rt Runtime) (string, []string, error) {
	switch rt {
	case RuntimePosixSh:
		const shPath = "/bin/sh"
		if info, err := os.Stat(shPath); err == nil && !info.IsDir() {
			return shPath, []string{"--"}, nil
		}
		return "", nil, errors.New("posix_sh runtime (/bin/sh) is unavailable")
	case RuntimePython3:
		for _, candidate := range []string{"/usr/bin/python3", "/usr/local/bin/python3"} {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				// -I isolates Python from user site-packages and env variables;
				// -B disables writing __pycache__ bytecode files.
				return candidate, []string{"-I", "-B", "--"}, nil
			}
		}
		return "", nil, errors.New("python3 runtime is unavailable on this host")
	default:
		return "", nil, fmt.Errorf("unsupported runtime %q", rt)
	}
}

type sharedOutputBudget struct {
	mu             sync.Mutex
	remaining      int
	totalWritten   int
	floodThreshold int
	truncated      bool
	floodKilled    bool
	onFlood        func()
}

func newSharedOutputBudget(maxBytes, floodThreshold int, onFlood func()) *sharedOutputBudget {
	return &sharedOutputBudget{
		remaining:      maxBytes,
		floodThreshold: floodThreshold,
		onFlood:        onFlood,
	}
}

func (b *sharedOutputBudget) claim(n int) (allowed int, triggerFlood bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.totalWritten += n
	if n <= b.remaining {
		b.remaining -= n
		return n, false
	}
	allowed = b.remaining
	b.remaining = 0
	b.truncated = true
	if b.totalWritten > b.floodThreshold && !b.floodKilled {
		b.floodKilled = true
		triggerFlood = true
	}
	return allowed, triggerFlood
}

func (b *sharedOutputBudget) Truncated() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.truncated
}

func (b *sharedOutputBudget) FloodKilled() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.floodKilled
}

type cappedWriter struct {
	budget *sharedOutputBudget
	mu     sync.Mutex
	buf    bytes.Buffer
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	allowed, triggerFlood := w.budget.claim(len(p))
	if allowed > 0 {
		w.mu.Lock()
		_, _ = w.buf.Write(p[:allowed])
		w.mu.Unlock()
	}
	if triggerFlood && w.budget.onFlood != nil {
		w.budget.onFlood()
	}
	return len(p), nil
}

func (w *cappedWriter) Bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]byte(nil), w.buf.Bytes()...)
}

// removeWorkspaceTreeSafely restores 0700 on real directories only (never on
// files or symlinks, since os.Chmod follows symlinks and unlinking a read-only
// file only requires write permission on its parent directory).
func removeWorkspaceTreeSafely(rootDir string) {
	_ = filepath.WalkDir(rootDir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0o700)
		}
		return nil
	})
	_ = os.RemoveAll(rootDir)
}

// sanitizeUTF8Bounded replaces invalid UTF-8 sequences with U+FFFD rather than
// discarding the remainder of the buffer, then caps the result at maxBytes on
// a valid UTF-8 rune boundary.
func sanitizeUTF8Bounded(raw []byte, maxBytes int) (string, bool) {
	if maxBytes <= 0 || len(raw) == 0 {
		return "", len(raw) > 0 && maxBytes <= 0
	}
	valid := strings.ToValidUTF8(string(raw), "\uFFFD")
	if len(valid) <= maxBytes {
		return valid, false
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(valid[cut]) {
		cut--
	}
	return valid[:cut], true
}
