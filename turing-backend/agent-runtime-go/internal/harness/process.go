package harness

import (
	"bufio"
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
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	DefaultGracePeriod        = 500 * time.Millisecond
	MaxGracePeriod            = 5 * time.Second
	DefaultPostExitDrain      = 250 * time.Millisecond
	DefaultMaxLineBytes       = 2 << 20  // 2 MiB per JSONL/JSON-RPC line
	DefaultMaxTotalOutputSize = 32 << 20 // 32 MiB cumulative stdout+stderr
	DefaultMaxStderrBytes     = 64 * 1024
)

var (
	// ErrLineTooLong indicates a child process emitted a single stdout line
	// exceeding MaxLineBytes.
	ErrLineTooLong = errors.New("harness output line exceeds maximum size")
	// ErrOutputLimitExceeded indicates a child process exceeded the cumulative
	// stdout+stderr byte ceiling.
	ErrOutputLimitExceeded = errors.New("harness output exceeds total byte limit")
)

// ProcessConfig configures a process-group-isolated child harness process.
type ProcessConfig struct {
	Command             string
	Args                []string
	Dir                 string
	Env                 []string
	GracePeriod         time.Duration
	PostExitDrain       time.Duration
	MaxLineBytes        int
	MaxTotalOutputBytes int64
	MaxStderrBytes      int
	// OnCancel runs once before SIGTERM when ctx cancels (for example, to send
	// an ACP session/cancel notification). It must be non-blocking or short.
	OnCancel func()
}

// ProcessExit summarizes how a ManagedProcess exited.
type ProcessExit struct {
	ExitCode            int
	TimedOut            bool
	Cancelled           bool
	OutputLimitExceeded bool
	Stderr              string
	Err                 error
}

// ManagedProcess wraps one harness subprocess isolated in its own Unix process
// group (Setpgid: true) with bounded stdout/stderr pipes and guaranteed
// SIGTERM -> grace -> SIGKILL teardown.
type ManagedProcess struct {
	cmd           *exec.Cmd
	pid           int
	gracePeriod   time.Duration
	postExitDrain time.Duration
	maxLine       int
	maxTotal      int64
	onCancel      func()

	stdinW  *os.File
	stdoutR *os.File
	stderrR *os.File
	reader  *bufio.Reader

	writeMu         sync.Mutex
	stdinCloseOnce  sync.Once
	stdinClosedFlag atomic.Bool

	totalBytes  atomic.Int64
	limitHit    atomic.Bool
	cancelCause atomic.Int32 // 1 = cancelled, 2 = timed out

	stderrMu  sync.Mutex
	stderrBuf bytes.Buffer
	stderrMax int
	stderrWG  sync.WaitGroup

	deadlineMu   sync.Mutex
	inRead       bool
	leaderExited bool
	waitOnce     sync.Once
	waitDone     chan struct{}
	waitErr      error

	stdoutCloseOnce sync.Once
	termOnce        sync.Once
	parentCtx       context.Context
	ctx             context.Context
	cancel          context.CancelFunc
}

// StartProcess spawns a child process in its own Unix process group with
// explicit OS pipes and bounded stdout/stderr accounting.
func StartProcess(ctx context.Context, cfg ProcessConfig) (*ManagedProcess, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	grace := cfg.GracePeriod
	if grace <= 0 {
		grace = DefaultGracePeriod
	}
	if grace > MaxGracePeriod {
		grace = MaxGracePeriod
	}
	postExitDrain := cfg.PostExitDrain
	if postExitDrain <= 0 {
		postExitDrain = DefaultPostExitDrain
	}
	maxLine := cfg.MaxLineBytes
	if maxLine <= 0 {
		maxLine = DefaultMaxLineBytes
	}
	maxTotal := cfg.MaxTotalOutputBytes
	if maxTotal <= 0 {
		maxTotal = DefaultMaxTotalOutputSize
	}
	maxStderr := cfg.MaxStderrBytes
	if maxStderr <= 0 {
		maxStderr = DefaultMaxStderrBytes
	}

	inR, inW, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		_ = inR.Close()
		_ = inW.Close()
		return nil, fmt.Errorf("create stdout pipe: %w", err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		_ = inR.Close()
		_ = inW.Close()
		_ = outR.Close()
		_ = outW.Close()
		return nil, fmt.Errorf("create stderr pipe: %w", err)
	}

	procCtx, procCancel := context.WithCancel(ctx)
	cmd := exec.Command(cfg.Command, cfg.Args...)
	cmd.Dir = cfg.Dir
	cmd.Env = cfg.Env
	cmd.Stdin = inR
	cmd.Stdout = outW
	cmd.Stderr = errW
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		procCancel()
		_ = inR.Close()
		_ = inW.Close()
		_ = outR.Close()
		_ = outW.Close()
		_ = errR.Close()
		_ = errW.Close()
		return nil, fmt.Errorf("start harness process: %w", err)
	}
	// Close child-owned pipe ends in the parent immediately.
	_ = inR.Close()
	_ = outW.Close()
	_ = errW.Close()

	mp := &ManagedProcess{
		cmd:           cmd,
		pid:           cmd.Process.Pid,
		gracePeriod:   grace,
		postExitDrain: postExitDrain,
		maxLine:       maxLine,
		maxTotal:      maxTotal,
		onCancel:      cfg.OnCancel,
		stdinW:        inW,
		stdoutR:       outR,
		stderrR:       errR,
		reader:        bufio.NewReaderSize(outR, 64*1024),
		stderrMax:     maxStderr,
		waitDone:      make(chan struct{}),
		parentCtx:     ctx,
		ctx:           procCtx,
		cancel:        procCancel,
	}

	mp.stderrWG.Add(1)
	go mp.drainStderr()

	// Dedicated reaper goroutine ensures waitDone closes immediately when the
	// leader exits and sweeps any remaining process-group descendants. If a
	// ReadLine is currently blocked on stdout (for example, held open by an
	// escaped setsid grandchild), arm an idle read deadline so buffered bytes
	// still drain completely for slow consumers while an idle pipe times out
	// cleanly as EOF.
	go func() {
		mp.waitErr = mp.cmd.Wait()
		if mp.pid > 0 {
			_ = syscall.Kill(-mp.pid, syscall.SIGKILL)
		}
		close(mp.waitDone)
		mp.deadlineMu.Lock()
		mp.leaderExited = true
		if mp.inRead {
			_ = mp.stdoutR.SetReadDeadline(time.Now().Add(mp.postExitDrain))
		}
		mp.deadlineMu.Unlock()
	}()

	go mp.watchCancel(ctx)

	return mp, nil
}

// Done returns a channel closed as soon as the child leader process exits and
// its process group has been swept.
func (p *ManagedProcess) Done() <-chan struct{} {
	return p.waitDone
}

// Pid returns the leader process ID (which equals the child's process group ID).
func (p *ManagedProcess) Pid() int {
	return p.pid
}

func (p *ManagedProcess) drainStderr() {
	defer p.stderrWG.Done()
	buf := make([]byte, 8192)
	for {
		n, err := p.stderrR.Read(buf)
		if n > 0 {
			if p.totalBytes.Add(int64(n)) > p.maxTotal {
				p.limitHit.Store(true)
				p.Terminate()
				return
			}
			p.stderrMu.Lock()
			if remain := p.stderrMax - p.stderrBuf.Len(); remain > 0 {
				take := min(n, remain)
				_, _ = p.stderrBuf.Write(buf[:take])
			}
			p.stderrMu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

func (p *ManagedProcess) watchCancel(parentCtx context.Context) {
	select {
	case <-p.waitDone:
		return
	case <-p.ctx.Done():
		if errors.Is(parentCtx.Err(), context.DeadlineExceeded) {
			p.cancelCause.CompareAndSwap(0, 2)
		} else if parentCtx.Err() != nil {
			p.cancelCause.CompareAndSwap(0, 1)
		}
		if p.onCancel != nil {
			done := make(chan struct{})
			go func() {
				defer close(done)
				p.onCancel()
			}()
			coopWindow := min(p.gracePeriod, 200*time.Millisecond)
			select {
			case <-done:
			case <-time.After(coopWindow):
			}
			// Give the harness a brief cooperative window to read and act on
			// the cancel notification (such as ACP session/cancel) before
			// escalating to SIGTERM.
			select {
			case <-p.waitDone:
				return
			case <-time.After(coopWindow):
			}
		}
		p.Terminate()
	}
}

// Terminate sends SIGTERM to the entire process group (-pgid), closes stdin
// without blocking on any in-flight stdin write, waits up to GracePeriod for
// leader exit, and escalates to SIGKILL on -pgid.
func (p *ManagedProcess) Terminate() {
	p.termOnce.Do(func() {
		// Signal the process group FIRST and close stdin lock-free so a child
		// that never reads stdin cannot deadlock termination via writeMu.
		alreadyExited := false
		select {
		case <-p.waitDone:
			alreadyExited = true
		default:
		}
		if !alreadyExited && p.pid > 0 {
			_ = syscall.Kill(-p.pid, syscall.SIGTERM)
		}
		p.CloseStdin()
		if alreadyExited {
			p.closeStdout()
			return
		}
		select {
		case <-p.waitDone:
			return
		case <-time.After(p.gracePeriod):
		}
		if p.pid > 0 {
			_ = syscall.Kill(-p.pid, syscall.SIGKILL)
		}
		// Ensure blocked ReadLine cannot hang if a setsid escapee inherited stdout.
		p.closeStdout()
	})
}

func (p *ManagedProcess) closeStdout() {
	p.stdoutCloseOnce.Do(func() {
		_ = p.stdoutR.Close()
	})
}

// WriteStdin writes bytes safely to the child's stdin pipe. Concurrent
// CloseStdin immediately unblocks any blocked pipe write without deadlocking.
func (p *ManagedProcess) WriteStdin(data []byte) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if p.stdinClosedFlag.Load() {
		return errors.New("harness stdin is closed")
	}
	_, err := p.stdinW.Write(data)
	return err
}

// CloseStdin closes the child's stdin pipe idempotently without acquiring
// writeMu so cancellation can immediately interrupt a blocked WriteStdin.
func (p *ManagedProcess) CloseStdin() {
	p.stdinCloseOnce.Do(func() {
		p.stdinClosedFlag.Store(true)
		_ = p.stdinW.Close()
	})
}

// ReadLine reads one newline-delimited stdout line while enforcing MaxLineBytes
// and cumulative MaxTotalOutputBytes. Once the leader exits, each read arms an
// idle PostExitDrain deadline so slow consumers never lose buffered output
// while an escaped setsid descendant holding stdout idle resolves cleanly as
// io.EOF.
func (p *ManagedProcess) ReadLine() ([]byte, error) {
	var line []byte
	for {
		p.deadlineMu.Lock()
		p.inRead = true
		if p.leaderExited {
			_ = p.stdoutR.SetReadDeadline(time.Now().Add(p.postExitDrain))
		} else {
			_ = p.stdoutR.SetReadDeadline(time.Time{})
		}
		p.deadlineMu.Unlock()
		chunk, err := p.reader.ReadSlice('\n')
		p.deadlineMu.Lock()
		p.inRead = false
		p.deadlineMu.Unlock()
		if len(chunk) > 0 {
			if p.totalBytes.Add(int64(len(chunk))) > p.maxTotal {
				p.limitHit.Store(true)
				p.Terminate()
				return nil, ErrOutputLimitExceeded
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			if len(line)+len(chunk) > p.maxLine {
				p.limitHit.Store(true)
				p.Terminate()
				return nil, ErrLineTooLong
			}
			line = append(line, chunk...)
			continue
		}
		if len(line)+len(chunk) > p.maxLine {
			p.limitHit.Store(true)
			p.Terminate()
			return nil, ErrLineTooLong
		}
		line = append(line, chunk...)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				// Idle post-exit deadline hit after leader exited (e.g. setsid
				// descendant kept stdout open): treat cleanly as EOF.
				return line, io.EOF
			}
			return line, err
		}
		return line, nil
	}
}

// Stderr returns the bounded stderr captured so far.
func (p *ManagedProcess) Stderr() string {
	p.stderrMu.Lock()
	defer p.stderrMu.Unlock()
	return p.stderrBuf.String()
}

// Wait waits for the child process to exit, ensures the entire process group
// has been swept, closes pipes cleanly, and returns a structured ProcessExit.
func (p *ManagedProcess) Wait() ProcessExit {
	p.waitOnce.Do(func() {
		p.CloseStdin()
		<-p.waitDone
		p.cancel()
		stderrDone := make(chan struct{})
		go func() {
			p.stderrWG.Wait()
			close(stderrDone)
		}()
		select {
		case <-stderrDone:
		case <-time.After(250 * time.Millisecond):
			_ = p.stderrR.Close()
			<-stderrDone
		}
		p.closeStdout()
		_ = p.stderrR.Close()
	})

	exit := ProcessExit{
		ExitCode:            0,
		OutputLimitExceeded: p.limitHit.Load(),
		Stderr:              p.Stderr(),
		Err:                 p.waitErr,
	}
	cause := p.cancelCause.Load()
	if cause == 0 && p.parentCtx != nil {
		if errors.Is(p.parentCtx.Err(), context.DeadlineExceeded) {
			cause = 2
		} else if p.parentCtx.Err() != nil {
			cause = 1
		}
	}
	switch cause {
	case 1:
		exit.Cancelled = true
		exit.ExitCode = -1
	case 2:
		exit.TimedOut = true
		exit.ExitCode = -1
	}
	if p.waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(p.waitErr, &exitErr) {
			exit.ExitCode = exitErr.ExitCode()
		} else if exit.ExitCode == 0 {
			exit.ExitCode = -1
		}
	}
	return exit
}

// NewEphemeralDir creates a fresh 0700 temporary directory and returns a
// deterministic, symlink-safe cleanup function.
func NewEphemeralDir(prefix string) (string, func(), error) {
	var suffix [12]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", nil, fmt.Errorf("generate ephemeral directory id: %w", err)
	}
	dir := filepath.Join(os.TempDir(), prefix+"-"+hex.EncodeToString(suffix[:]))
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", nil, fmt.Errorf("create ephemeral directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, fmt.Errorf("secure ephemeral directory: %w", err)
	}
	cleanup := func() {
		removeDirSafely(dir)
	}
	return dir, cleanup, nil
}

// WriteSecretFile writes data to a 0600 file inside an existing 0700 ephemeral
// directory without leaking contents through CLI argv.
func WriteSecretFile(dir, filename string, data []byte) (string, error) {
	if filepath.Base(filename) != filename || filename == "." || filename == ".." {
		return "", fmt.Errorf("invalid secret filename %q", filename)
	}
	target := filepath.Join(dir, filename)
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create secret file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(target)
		return "", fmt.Errorf("write secret file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(target)
		return "", fmt.Errorf("close secret file: %w", err)
	}
	return target, nil
}

func removeDirSafely(rootDir string) {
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
