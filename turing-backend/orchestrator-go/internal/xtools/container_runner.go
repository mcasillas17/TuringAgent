package xtools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SandboxMode selects how approved custom executable tools are isolated.
type SandboxMode string

const (
	SandboxModeSubprocess SandboxMode = "subprocess"
	SandboxModeContainer  SandboxMode = "container"

	ContainerManagedLabel = "turing.xtool=true"

	DefaultContainerRuntime   = "docker"
	DefaultContainerUser      = "65534:65534"
	MinContainerMemoryMB      = 32
	DefaultContainerMemoryMB  = 128
	MaxContainerMemoryMB      = 2048
	DefaultContainerCPUs      = "0.5"
	MinContainerCPUs          = 0.1
	MaxContainerCPUs          = 4.0
	MinContainerPIDsLimit     = 16
	DefaultContainerPIDsLimit = 64
	MaxContainerPIDsLimit     = 512
	MinContainerTmpfsMB       = 4
	DefaultContainerTmpfsMB   = 16
	MaxContainerTmpfsMB       = 256
)

var (
	validContainerImagePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/@-]{0,254}$`)
	validContainerUserPattern  = regexp.MustCompile(`^[1-9][0-9]{0,9}:[1-9][0-9]{0,9}$`)
	validContainerCPUsPattern  = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)
	allowedContainerBinaries   = map[string]struct{}{
		"docker":  {},
		"podman":  {},
		"nerdctl": {},
	}
)

// SandboxRunner is the pluggable out-of-process execution interface satisfied
// by both the default ephemeral subprocess runner and the hardened container
// sandbox runner.
type SandboxRunner interface {
	Execute(ctx context.Context, req ExecRequest) (ExecResult, error)
	MaxTimeoutMS() int
	MaxOutputBytes() int
	NetworkIsolated() bool
	SandboxMode() SandboxMode
	SupportsRuntime(rt Runtime) bool
	AvailableRuntimes() []Runtime
	CleanStaleWorkspaces() error
}

// ContainerConfig configures the hardened ephemeral container sandbox backend
// (`TURING_XTOOLS_SANDBOX_MODE=container`).
type ContainerConfig struct {
	RuntimeBinary string
	Image         string
	User          string
	MemoryMB      int
	CPUs          string
	PIDsLimit     int
	TmpfsMB       int
	// NetworkMode must be "" or "none". Any other override fails closed.
	NetworkMode string
}

// CommandSpec describes one container CLI invocation for deterministic testing.
type CommandSpec struct {
	Binary string
	Args   []string
	Env    []string
	Stdin  []byte
	Dir    string
}

// CommandResult captures the bounded outcome of one container CLI invocation.
type CommandResult struct {
	Stdout          []byte
	Stderr          []byte
	ExitCode        int
	TimedOut        bool
	Cancelled       bool
	OutputTruncated bool
	FloodKilled     bool
}

// CommandExecutor runs container CLI commands, hard-kills timed-out or
// cancelled containers, reaps orphan containers at startup, and checks binary
// availability. Injectable so unit tests verify every isolation flag and
// teardown path deterministically without requiring a live container daemon.
type CommandExecutor interface {
	Run(ctx context.Context, spec CommandSpec, maxOutputBytes int) (CommandResult, error)
	KillContainer(ctx context.Context, spec CommandSpec) error
	ReapOrphanContainers(ctx context.Context, binary string, env []string, label string) error
	BinaryAvailable(binary string) bool
}

// ValidateSandboxMode validates TURING_XTOOLS_SANDBOX_MODE fail-closed.
func ValidateSandboxMode(raw string) (SandboxMode, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return SandboxModeSubprocess, nil
	}
	switch SandboxMode(trimmed) {
	case SandboxModeSubprocess, SandboxModeContainer:
		return SandboxMode(trimmed), nil
	default:
		return "", fmt.Errorf("unsupported TURING_XTOOLS_SANDBOX_MODE %q (supported: subprocess, container)", raw)
	}
}

// ValidateContainerConfig validates container-sandbox settings fail-closed,
// refusing unknown runtimes, non-numeric or root UID/GID, network-enabled
// overrides, unsafe flag-like inputs, and out-of-range resource ceilings.
func ValidateContainerConfig(cfg ContainerConfig, requireImage bool) (ContainerConfig, error) {
	runtimeBin := strings.TrimSpace(cfg.RuntimeBinary)
	if runtimeBin == "" {
		runtimeBin = DefaultContainerRuntime
	}
	if strings.ContainsAny(runtimeBin, " \t\r\n\x00;|&$`'\"<>") || strings.HasPrefix(runtimeBin, "-") {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_RUNTIME %q contains unsafe characters", cfg.RuntimeBinary)
	}
	if filepath.IsAbs(runtimeBin) {
		if filepath.Clean(runtimeBin) != runtimeBin {
			return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_RUNTIME %q must be a clean absolute path", cfg.RuntimeBinary)
		}
		if _, ok := allowedContainerBinaries[filepath.Base(runtimeBin)]; !ok {
			return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_RUNTIME %q must point to docker, podman, or nerdctl", cfg.RuntimeBinary)
		}
	} else if _, ok := allowedContainerBinaries[runtimeBin]; !ok {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_RUNTIME %q is not allowed (supported: docker, podman, nerdctl, or clean absolute path)", cfg.RuntimeBinary)
	}

	netMode := strings.ToLower(strings.TrimSpace(cfg.NetworkMode))
	if netMode != "" && netMode != "none" {
		return ContainerConfig{}, fmt.Errorf("container sandbox network override %q is forbidden (only 'none' is permitted)", cfg.NetworkMode)
	}
	netMode = "none"

	image := strings.TrimSpace(cfg.Image)
	if image == "" {
		if requireImage {
			return ContainerConfig{}, errors.New("TURING_XTOOLS_CONTAINER_IMAGE is required when TURING_XTOOLS_SANDBOX_MODE=container")
		}
	} else {
		if strings.HasPrefix(image, "-") || strings.Contains(image, "..") || !validContainerImagePattern.MatchString(image) {
			return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_IMAGE %q is not a valid container image reference", cfg.Image)
		}
	}

	user := strings.TrimSpace(cfg.User)
	if user == "" {
		user = DefaultContainerUser
	}
	if !validContainerUserPattern.MatchString(user) {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_USER %q must be a non-root numeric uid:gid (both >= 1, e.g. 65534:65534)", cfg.User)
	}

	memoryMB := cfg.MemoryMB
	if memoryMB == 0 {
		memoryMB = DefaultContainerMemoryMB
	}
	if memoryMB < MinContainerMemoryMB || memoryMB > MaxContainerMemoryMB {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_MEMORY_MB must be between %d and %d", MinContainerMemoryMB, MaxContainerMemoryMB)
	}

	cpusStr := strings.TrimSpace(cfg.CPUs)
	if cpusStr == "" {
		cpusStr = DefaultContainerCPUs
	}
	if !validContainerCPUsPattern.MatchString(cpusStr) {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_CPUS %q must be a positive decimal number", cfg.CPUs)
	}
	cpusVal, err := strconv.ParseFloat(cpusStr, 64)
	if err != nil || cpusVal < MinContainerCPUs || cpusVal > MaxContainerCPUs {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_CPUS must be between %.1f and %.1f", MinContainerCPUs, MaxContainerCPUs)
	}

	pidsLimit := cfg.PIDsLimit
	if pidsLimit == 0 {
		pidsLimit = DefaultContainerPIDsLimit
	}
	if pidsLimit < MinContainerPIDsLimit || pidsLimit > MaxContainerPIDsLimit {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_PIDS_LIMIT must be between %d and %d", MinContainerPIDsLimit, MaxContainerPIDsLimit)
	}

	tmpfsMB := cfg.TmpfsMB
	if tmpfsMB == 0 {
		tmpfsMB = DefaultContainerTmpfsMB
	}
	if tmpfsMB < MinContainerTmpfsMB || tmpfsMB > MaxContainerTmpfsMB {
		return ContainerConfig{}, fmt.Errorf("TURING_XTOOLS_CONTAINER_TMPFS_MB must be between %d and %d", MinContainerTmpfsMB, MaxContainerTmpfsMB)
	}

	return ContainerConfig{
		RuntimeBinary: runtimeBin,
		Image:         image,
		User:          user,
		MemoryMB:      memoryMB,
		CPUs:          cpusStr,
		PIDsLimit:     pidsLimit,
		TmpfsMB:       tmpfsMB,
		NetworkMode:   netMode,
	}, nil
}

// NewSandboxRunner creates the configured XTOOL-001 execution backend
// (default portable subprocess runner, or opt-in hardened container runner).
func NewSandboxRunner(cfg RunnerConfig) (SandboxRunner, error) {
	mode, err := ValidateSandboxMode(string(cfg.SandboxMode))
	if err != nil {
		return nil, err
	}
	if mode == SandboxModeContainer {
		return NewContainerRunner(cfg)
	}
	return NewRunner(cfg)
}

// ContainerRunner executes approved custom tools inside ephemeral, unprivileged,
// read-only, network-isolated containers with strict cgroup/tmpfs/PID bounds
// and F7 empty-allowlist environments.
type ContainerRunner struct {
	workspaceRoot  string
	maxTimeoutMS   int
	maxOutputBytes int
	container      ContainerConfig
	executor       CommandExecutor
}

// NewContainerRunner validates container sandbox settings and returns a
// ContainerRunner ready for isolated execution.
func NewContainerRunner(cfg RunnerConfig) (*ContainerRunner, error) {
	root, maxTimeout, maxOutput, err := validateBaseRunnerConfig(cfg)
	if err != nil {
		return nil, err
	}
	validatedContainer, err := ValidateContainerConfig(cfg.Container, true)
	if err != nil {
		return nil, err
	}
	executor := cfg.CommandExecutor
	if executor == nil {
		executor = osCommandExecutor{}
	}
	return &ContainerRunner{
		workspaceRoot:  root,
		maxTimeoutMS:   maxTimeout,
		maxOutputBytes: maxOutput,
		container:      validatedContainer,
		executor:       executor,
	}, nil
}

func (r *ContainerRunner) MaxTimeoutMS() int      { return r.maxTimeoutMS }
func (r *ContainerRunner) MaxOutputBytes() int    { return r.maxOutputBytes }
func (*ContainerRunner) NetworkIsolated() bool    { return true }
func (*ContainerRunner) SandboxMode() SandboxMode { return SandboxModeContainer }

func (r *ContainerRunner) AvailableRuntimes() []Runtime {
	if !r.executor.BinaryAvailable(r.container.RuntimeBinary) {
		return nil
	}
	return []Runtime{RuntimePosixSh, RuntimePython3}
}

func (r *ContainerRunner) SupportsRuntime(rt Runtime) bool {
	if rt != RuntimePosixSh && rt != RuntimePython3 {
		return false
	}
	return r.executor.BinaryAvailable(r.container.RuntimeBinary)
}

func (r *ContainerRunner) CleanStaleWorkspaces() error {
	dirErr := cleanStaleWorkspacesIn(r.workspaceRoot)
	if r.executor.BinaryAvailable(r.container.RuntimeBinary) {
		reapCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if reapErr := r.executor.ReapOrphanContainers(reapCtx, r.container.RuntimeBinary, r.cliEnv(), ContainerManagedLabel); reapErr != nil {
			log.Printf("xtools container orphan reaper (%s): %v", r.container.RuntimeBinary, reapErr)
		}
	}
	return dirErr
}

// cliEnv builds one deterministic runner-scoped host CLI environment shared by
// run, rm -f, and orphan-reap invocations so rootless runtimes resolve the same
// storage root and daemon socket. It NEVER enters container `-e` arguments and
// never passes orchestrator secrets to the CLI process.
func (r *ContainerRunner) cliEnv() []string {
	cliHome := filepath.Join(r.workspaceRoot, "cli-home")
	_ = os.MkdirAll(cliHome, 0o700)
	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + cliHome,
		"LC_ALL=C",
		"LANG=C",
	}
	// Forward strictly daemon-routing socket env vars when explicitly present
	// on the host so rootless Docker/Podman/nerdctl can reach their daemon.
	for _, key := range []string{"DOCKER_HOST", "XDG_RUNTIME_DIR", "CONTAINER_HOST"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			env = append(env, key+"="+v)
		}
	}
	return env
}

// Execute stages the verified script/input read-only on disk, executes it
// inside a network-less read-only unprivileged container with strict cgroup
// limits and empty-allowlist env vars, hard-kills the container on timeout or
// cancellation, and removes the ephemeral staged directory unconditionally.
func (r *ContainerRunner) Execute(ctx context.Context, req ExecRequest) (ExecResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return ExecResult{Outcome: OutcomeCancelled, ExitCode: -1}, nil
	}
	rt, err := ValidateRuntime(string(req.Runtime))
	if err != nil {
		return ExecResult{}, err
	}
	if !r.executor.BinaryAvailable(r.container.RuntimeBinary) {
		return ExecResult{}, fmt.Errorf("container runtime %q is not available on this host", r.container.RuntimeBinary)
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
	validatedEnv, err := ValidateDeclaredEnv(req.DeclaredEnv)
	if err != nil {
		return ExecResult{}, err
	}

	rootDir, stageDir, cleanup, err := r.prepareStagedBundle(req.SourceCode, inputBytes)
	if err != nil {
		return ExecResult{}, err
	}
	defer cleanup()

	// Re-verify the staged script bytes match the approved SHA-256 right before
	// launching the container.
	writtenScript, err := os.ReadFile(filepath.Join(stageDir, "script"))
	if err != nil {
		return ExecResult{}, fmt.Errorf("verify staged container script: %w", err)
	}
	if !EqualSHA256(SourceSHA256(string(writtenScript)), req.ExpectedSourceSHA256) {
		return ExecResult{}, errors.New("staged script hash mismatch")
	}

	containerName, err := randomContainerName()
	if err != nil {
		return ExecResult{}, err
	}

	cidFile := filepath.Join(rootDir, "container.cid")
	args := r.buildContainerArgs(containerName, cidFile, stageDir, rt, validatedEnv)
	cliEnv := r.cliEnv()

	execCtx, cancelExec := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	defer cancelExec()

	started := time.Now()
	cmdRes, runErr := r.executor.Run(execCtx, CommandSpec{
		Binary: r.container.RuntimeBinary,
		Args:   args,
		Env:    cliEnv,
		Stdin:  inputBytes,
		Dir:    rootDir,
	}, maxOutput)
	durationMS := time.Since(started).Milliseconds()

	if cmdRes.TimedOut || cmdRes.Cancelled || cmdRes.FloodKilled || ctx.Err() != nil || execCtx.Err() != nil {
		killSpec := CommandSpec{
			Binary: r.container.RuntimeBinary,
			Args:   []string{"rm", "-f", containerName},
			Env:    cliEnv,
			Dir:    rootDir,
		}
		var killErr error
		for attempt := 0; attempt < 2; attempt++ {
			killCtx, cancelKill := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			killErr = r.executor.KillContainer(killCtx, killSpec)
			cancelKill()
			if killErr == nil {
				break
			}
		}
		if killErr != nil {
			log.Printf("xtools container hard kill failed for %s: %v", containerName, killErr)
			return ExecResult{}, fmt.Errorf("container sandbox teardown failed for %s: %w", containerName, killErr)
		}
	}

	if runErr != nil && !cmdRes.TimedOut && !cmdRes.Cancelled && !cmdRes.FloodKilled {
		return ExecResult{}, fmt.Errorf("container sandbox execution failed: %w", runErr)
	}

	// Container CLIs exit 125 when the daemon is unreachable, image is missing,
	// or flags fail before container creation, and 126/127 when the entrypoint
	// cannot be invoked. Check the cidfile to distinguish runtime setup failure
	// from an actual tool exit code.
	if !cmdRes.TimedOut && !cmdRes.Cancelled && !cmdRes.FloodKilled &&
		(cmdRes.ExitCode == 125 || cmdRes.ExitCode == 126 || cmdRes.ExitCode == 127) {
		cidBytes, readErr := os.ReadFile(cidFile)
		if readErr != nil || strings.TrimSpace(string(cidBytes)) == "" {
			return ExecResult{}, fmt.Errorf("container runtime failed before starting sandbox (exit %d)", cmdRes.ExitCode)
		}
	}

	stdoutStr, stdoutCut := sanitizeUTF8Bounded(cmdRes.Stdout, maxOutput)
	stderrStr, stderrCut := sanitizeUTF8Bounded(cmdRes.Stderr, maxOutput-len(stdoutStr))
	res := ExecResult{
		Stdout:          stdoutStr,
		Stderr:          stderrStr,
		OutputTruncated: cmdRes.OutputTruncated || stdoutCut || stderrCut,
		DurationMS:      durationMS,
		SourceSHA256:    actualHash,
	}

	switch {
	case ctx.Err() != nil || cmdRes.Cancelled:
		res.Outcome = OutcomeCancelled
		res.ExitCode = -1
	case cmdRes.FloodKilled:
		res.Outcome = OutcomeOutputLimitExceeded
		res.ExitCode = -1
	case cmdRes.TimedOut || execCtx.Err() == context.DeadlineExceeded:
		res.Outcome = OutcomeTimedOut
		res.ExitCode = -1
	case cmdRes.ExitCode != 0:
		res.Outcome = OutcomeNonZeroExit
		res.ExitCode = cmdRes.ExitCode
	default:
		res.Outcome = OutcomeSucceeded
		res.ExitCode = 0
	}
	return res, nil
}

func (r *ContainerRunner) buildContainerArgs(containerName, cidFile, stageDir string, rt Runtime, validatedDeclaredEnv []string) []string {
	memFlag := fmt.Sprintf("%dm", r.container.MemoryMB)
	tmpfsSpec := fmt.Sprintf("/tmp:rw,noexec,nosuid,nodev,size=%dm", r.container.TmpfsMB)
	workTmpfsSpec := fmt.Sprintf("/work:rw,noexec,nosuid,nodev,size=%dm", r.container.TmpfsMB)
	mountSpec := fmt.Sprintf("type=bind,src=%s,dst=/turing-tool,readonly", stageDir)

	entrypoint := "/bin/sh"
	cmdArgs := []string{"--", "/turing-tool/script"}
	if rt == RuntimePython3 {
		entrypoint = "/usr/bin/python3"
		cmdArgs = []string{"-I", "-B", "--", "/turing-tool/script"}
	}

	args := []string{
		"run",
		"--rm",
		"--init",
		"-i",
		"--pull=never",
		"--label=" + ContainerManagedLabel,
		"--cidfile=" + cidFile,
		"--name", containerName,
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges:true",
		"--user=" + r.container.User,
		fmt.Sprintf("--pids-limit=%d", r.container.PIDsLimit),
		"--memory=" + memFlag,
		"--memory-swap=" + memFlag,
		"--cpus=" + r.container.CPUs,
		"--tmpfs", tmpfsSpec,
		"--tmpfs", workTmpfsSpec,
		"--mount", mountSpec,
		"--workdir=/work",
		"--entrypoint=" + entrypoint,
	}

	// F7 empty-allowlist environment inside container: every variable uses
	// explicit KEY=VALUE (never bare `-e KEY`) so zero ambient host env leaks.
	containerEnv := []string{
		"PATH=/usr/bin:/bin",
		"HOME=/turing-tool/home",
		"TMPDIR=/tmp",
		"LC_ALL=C",
		"LANG=C",
		"TURING_XTOOL_WORKSPACE=/work",
		"TURING_XTOOL_INPUT_FILE=/turing-tool/input.json",
	}
	containerEnv = append(containerEnv, validatedDeclaredEnv...)
	for _, entry := range containerEnv {
		args = append(args, "-e", entry)
	}

	args = append(args, r.container.Image)
	args = append(args, cmdArgs...)
	return args
}

func (r *ContainerRunner) prepareStagedBundle(source string, inputJSON []byte) (rootDir, stageDir string, cleanup func(), err error) {
	if err := os.MkdirAll(r.workspaceRoot, 0o700); err != nil {
		return "", "", nil, fmt.Errorf("create xtools workspace root: %w", err)
	}
	if err := os.Chmod(r.workspaceRoot, 0o700); err != nil {
		return "", "", nil, fmt.Errorf("secure xtools workspace root: %w", err)
	}
	var suffix [12]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", "", nil, fmt.Errorf("generate ephemeral workspace id: %w", err)
	}
	rootDir = filepath.Join(r.workspaceRoot, "exec-"+hex.EncodeToString(suffix[:]))
	if err := os.Mkdir(rootDir, 0o700); err != nil {
		return "", "", nil, fmt.Errorf("create ephemeral container workspace: %w", err)
	}
	cleanup = func() {
		removeWorkspaceTreeSafely(rootDir)
	}

	stageDir = filepath.Join(rootDir, "stage")
	stageHomeDir := filepath.Join(stageDir, "home")
	for _, dir := range []string{stageDir, stageHomeDir} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			cleanup()
			return "", "", nil, fmt.Errorf("create container stage dir: %w", err)
		}
	}
	gitCfg, err := WriteIsolatedGitConfig(stageHomeDir)
	if err != nil {
		cleanup()
		return "", "", nil, err
	}
	if err := os.Chmod(gitCfg, 0o444); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("chmod isolated gitconfig: %w", err)
	}
	scriptFile := filepath.Join(stageDir, "script")
	if err := os.WriteFile(scriptFile, []byte(source), 0o444); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("stage container script: %w", err)
	}
	inputFile := filepath.Join(stageDir, "input.json")
	if err := os.WriteFile(inputFile, inputJSON, 0o444); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("stage container input: %w", err)
	}
	// Make the staged directory read/traverse-only so the non-root container UID
	// (65534) can read /turing-tool/{script,input.json,home/.gitconfig} inside
	// the read-only bind mount while rootDir remains 0700 on the host.
	if err := os.Chmod(stageHomeDir, 0o555); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("chmod stage home: %w", err)
	}
	if err := os.Chmod(stageDir, 0o555); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("chmod stage dir: %w", err)
	}
	return rootDir, stageDir, cleanup, nil
}

func randomContainerName() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate container name: %w", err)
	}
	return "turing-xtool-" + hex.EncodeToString(b[:]), nil
}

type osCommandExecutor struct{}

func (osCommandExecutor) Run(ctx context.Context, spec CommandSpec, maxOutputBytes int) (CommandResult, error) {
	return runProcessWithPipes(ctx, spec, maxOutputBytes)
}

func (osCommandExecutor) KillContainer(ctx context.Context, spec CommandSpec) error {
	if strings.TrimSpace(spec.Binary) == "" || len(spec.Args) == 0 {
		return nil
	}
	cmd := exec.CommandContext(ctx, spec.Binary, spec.Args...)
	cmd.Env = spec.Env
	cmd.Dir = spec.Dir
	return cmd.Run()
}

func (osCommandExecutor) ReapOrphanContainers(ctx context.Context, binary string, env []string, label string) error {
	if strings.TrimSpace(binary) == "" || strings.TrimSpace(label) == "" {
		return nil
	}
	listCmd := exec.CommandContext(ctx, binary, "ps", "-aq", "--filter", "label="+label)
	listCmd.Env = env
	out, err := listCmd.Output()
	if err != nil {
		return err
	}
	ids := strings.Fields(string(out))
	if len(ids) == 0 {
		return nil
	}
	rmArgs := append([]string{"rm", "-f"}, ids...)
	rmCmd := exec.CommandContext(ctx, binary, rmArgs...)
	rmCmd.Env = env
	return rmCmd.Run()
}

func (osCommandExecutor) BinaryAvailable(binary string) bool {
	if strings.TrimSpace(binary) == "" {
		return false
	}
	_, err := exec.LookPath(binary)
	return err == nil
}
