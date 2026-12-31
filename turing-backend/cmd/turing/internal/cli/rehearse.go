package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
	"golang.org/x/sys/unix"
)

const (
	orchestratorService      = "turing-orchestrator"
	databaseCheckName        = "database"
	rehearseContainerPrefix  = "turing-rehearse-"
	defaultRehearseLockWait  = 10 * time.Second
	rehearseLockPollInterval = 25 * time.Millisecond
	rehearseCleanupTimeout   = 5 * time.Second
)

type keptRehearsalDir struct {
	name          string
	path          string
	containerName string
}

func (e Env) rehearseRoot() string {
	return filepath.Join(e.BackendDir, ".turing", "rehearse")
}

func (e Env) rehearseLockPath() string {
	return filepath.Join(e.rehearseRoot(), ".lock")
}

func (e Env) effectiveGID() int {
	if e.Getegid != nil {
		return e.Getegid()
	}
	return os.Getegid()
}

func (e Env) availableDiskBytes(dir string) (uint64, error) {
	if e.AvailableSpace != nil {
		return e.AvailableSpace(dir)
	}
	var stat unix.Statfs_t
	if err := unix.Statfs(dir, &stat); err != nil {
		return 0, err
	}
	if stat.Bsize <= 0 {
		return 0, fmt.Errorf("invalid filesystem block size %d", stat.Bsize)
	}
	return stat.Bavail * uint64(stat.Bsize), nil
}

// dockerClientEnv returns a strictly allowlisted environment for direct
// `docker` CLI calls so host credentials and Turing secrets are never handed
// to the docker subprocess.
func (e Env) dockerClientEnv() []string {
	allowed := map[string]bool{
		"PATH":               true,
		"HOME":               true,
		"USER":               true,
		"LOGNAME":            true,
		"TMPDIR":             true,
		"XDG_RUNTIME_DIR":    true,
		"DOCKER_HOST":        true,
		"DOCKER_CONFIG":      true,
		"DOCKER_CONTEXT":     true,
		"DOCKER_CERT_PATH":   true,
		"DOCKER_TLS_VERIFY":  true,
		"DOCKER_API_VERSION": true,
	}
	out := make([]string, 0, len(allowed))
	for _, entry := range e.Environ {
		key, _, ok := strings.Cut(entry, "=")
		if ok && allowed[key] {
			out = append(out, entry)
		}
	}
	return out
}

// sweepRehearseOrphans implements TUR-016c's startup sweep. On every ./turing
// invocation, if .turing/rehearse/ holds any leftover copy directory, it tries
// the exclusive lock without waiting; when busy, it leaves the running
// rehearsal alone. Holding the lock, it removes any directory whose container
// Docker confirms absent, and prints a content-free notice for every kept copy.
// It returns the set of kept directory paths already announced on stderr.
func (e Env) sweepRehearseOrphans(ctx context.Context) map[string]bool {
	root := e.rehearseRoot()
	leftovers, err := listRehearsalSubdirs(root)
	if err != nil || len(leftovers) == 0 {
		return nil
	}
	unlock, err := envfile.Lock(e.rehearseLockPath())
	if err != nil {
		// Busy lock means a live rehearsal or another sweep owns the directory.
		return nil
	}
	defer unlock()
	kept := e.sweepRehearseLocked(ctx, nil)
	if len(kept) == 0 {
		return nil
	}
	announced := make(map[string]bool, len(kept))
	for _, k := range kept {
		announced[k.path] = true
	}
	return announced
}

func (e Env) sweepRehearseLocked(ctx context.Context, alreadyAnnounced map[string]bool) []keptRehearsalDir {
	root := e.rehearseRoot()
	names, err := listRehearsalSubdirs(root)
	if err != nil || len(names) == 0 {
		return nil
	}
	var kept []keptRehearsalDir
	for _, name := range names {
		dirPath := filepath.Join(root, name)
		container := rehearseContainerPrefix + name
		if e.removeOrphanContainerConfirmedAbsent(ctx, container) {
			if rmErr := os.RemoveAll(dirPath); rmErr != nil {
				kept = append(kept, keptRehearsalDir{name: name, path: dirPath, containerName: container})
			}
			continue
		}
		kept = append(kept, keptRehearsalDir{name: name, path: dirPath, containerName: container})
	}
	for _, k := range kept {
		if !alreadyAnnounced[k.path] {
			e.printKeptRehearsalNotice(k)
		}
	}
	return kept
}

func (e Env) printKeptRehearsalNotice(k keptRehearsalDir) {
	_, _ = fmt.Fprintf(e.Stderr,
		"Notice: leftover rehearsal directory %s was kept because Docker could not confirm container %s is gone; "+
			"it holds a copy of personal data. Start Docker and run any ./turing command, "+
			"or run `docker rm -f %s` and delete %s by hand.\n",
		k.path, k.containerName, k.containerName, k.path)
}

// removeOrphanContainerConfirmedAbsent enforces TUR-016c's cleanup eligibility
// rule (spec section 25, round 25): a directory may be deleted ONLY when the
// Docker daemon confirms the container does not exist — either because
// `docker rm -f` answers "no such container" or because a follow-up
// `docker container inspect` answers "no such container", regardless of `rm`'s
// exit status.
func (e Env) removeOrphanContainerConfirmedAbsent(ctx context.Context, container string) bool {
	var rmOut, rmErr bytes.Buffer
	rmCode, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   []string{"rm", "-f", container},
		Env:    e.dockerClientEnv(),
		Stdout: &rmOut,
		Stderr: &rmErr,
	})
	if err != nil {
		return false
	}
	if rmCode != 0 && isNoSuchContainer(rmOut.String(), rmErr.String()) {
		return true
	}

	var inspOut, inspErr bytes.Buffer
	inspCode, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   []string{"container", "inspect", container},
		Env:    e.dockerClientEnv(),
		Stdout: &inspOut,
		Stderr: &inspErr,
	})
	if err != nil {
		return false
	}
	return inspCode != 0 && isNoSuchContainer(inspOut.String(), inspErr.String())
}

func isNoSuchContainer(stdout, stderr string) bool {
	combined := strings.ToLower(stdout + "\n" + stderr)
	return strings.Contains(combined, "no such container")
}

func listRehearsalSubdirs(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

// acquireRehearseLock waits up to RehearseLockTimeout (default 10s) for an
// active sweep to finish, refusing as busy when the deadline expires.
func (e Env) acquireRehearseLock(ctx context.Context) (func(), error) {
	root := e.rehearseRoot()
	if err := ensureHostPrivateDir(root); err != nil {
		return nil, fmt.Errorf("prepare rehearsal directory %s: %w", root, err)
	}
	timeout := e.RehearseLockTimeout
	if timeout <= 0 {
		timeout = defaultRehearseLockWait
	}
	deadline := time.Now().Add(timeout)
	for {
		unlock, err := envfile.Lock(e.rehearseLockPath())
		if err == nil {
			return unlock, nil
		}
		if !errors.Is(err, envfile.ErrLocked) {
			return nil, fmt.Errorf("lock rehearsal directory: %w", err)
		}
		if time.Now().After(deadline) {
			return nil, errors.New("another rehearsal or cleanup sweep is currently running; wait for it to finish and try again")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(rehearseLockPollInterval):
		}
	}
}

// rehearseCommand implements `./turing rehearse [--backup PATH] [--image IMAGE] [--key-stdin]`
// per TUR-016c and TUR-022's offline stdin key channel.
func (e Env) rehearseCommand(ctx context.Context, args []string, alreadyAnnounced map[string]bool) int {
	set := e.flagSet("rehearse")
	backupArg := set.String("backup", "", "")
	imageArg := set.String("image", "", "")
	keyStdin := set.Bool("key-stdin", false, "")
	if code, ok := e.parseFlags(set, args); !ok {
		return code
	}

	// 1. Refuse before copying when Docker is unreachable or the candidate
	// image's org.turing.checks label lacks "database".
	if !e.dockerRunning(ctx) {
		return e.fail("Docker is not running; %s, then run ./turing rehearse", e.startDockerHint())
	}
	image, code, ok := e.resolveOrchestratorImageWithCheck(ctx, strings.TrimSpace(*imageArg), databaseCheckName)
	if !ok {
		return code
	}

	// 2. Locate and pre-validate the backup BEFORE taking the scratch copy:
	// refuse missing/unverified backups, and refuse encrypted backups unless
	// --key-stdin supplies a valid database key over stdin (never argv/env).
	backupDir, manifest, err := e.resolveRehearsalBackup(strings.TrimSpace(*backupArg))
	if err != nil {
		return e.fail("%v", err)
	}
	if !manifest.Verified {
		return e.fail("backup %s is not verified; run ./turing backup verify %s first", manifest.BackupID, manifest.BackupID)
	}
	encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
	if err != nil {
		return e.fail("%v", err)
	}
	var keyFrame []byte
	defer func() { dbkey.ZeroBytes(keyFrame) }()
	if encrypted {
		if !*keyStdin {
			return e.fail("%v (pass --key-stdin to supply the 64-hex database key over stdin)", backupformat.ErrEncryptedBackup)
		}
		keyFrame, err = e.readKeyFrameFromStdin()
		if err != nil {
			return e.fail("%v", err)
		}
	} else if *keyStdin {
		return e.fail("--key-stdin cannot be used with a plaintext backup")
	}
	srcDBPath := filepath.Join(backupDir, backupformat.DatabaseFileName)
	srcInfo, err := os.Lstat(srcDBPath)
	if err != nil || srcInfo.Mode()&os.ModeSymlink != 0 || !srcInfo.Mode().IsRegular() {
		return e.fail("backup database %s is not a readable regular file", srcDBPath)
	}

	// 3. Acquire the rehearsal lock (waiting up to 10s for any active sweep),
	// sweep leftovers while holding it, and refuse if any orphan directory
	// could not be confirmed removed.
	unlock, err := e.acquireRehearseLock(ctx)
	if err != nil {
		return e.fail("%v", err)
	}
	defer unlock()

	if kept := e.sweepRehearseLocked(ctx, alreadyAnnounced); len(kept) > 0 {
		return e.fail("cannot start a rehearsal while an orphaned rehearsal directory remains (%s); remove it first", kept[0].path)
	}

	// 4. Refuse before copying when free disk space is under twice the backup's size.
	requiredBytes := uint64(srcInfo.Size()) * 2
	freeBytes, err := e.availableDiskBytes(e.rehearseRoot())
	if err != nil {
		return e.fail("could not check available disk space for rehearsal: %v", err)
	}
	if freeBytes < requiredBytes {
		return e.fail("not enough free disk space for rehearsal: need at least %d bytes (2x backup size), have %d bytes", requiredBytes, freeBytes)
	}

	// 5. Install interrupt handling BEFORE creating the scratch directory or
	// copying personal data so Ctrl-C during the copy cancels cleanly and
	// deletes the scratch directory.
	runCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	randBytes := make([]byte, 8)
	if _, err := rand.Read(randBytes); err != nil {
		return e.fail("generate rehearsal identifier: %v", err)
	}
	token := hex.EncodeToString(randBytes)
	scratchDir := filepath.Join(e.rehearseRoot(), token)
	containerName := rehearseContainerPrefix + token

	if err := os.Mkdir(scratchDir, 0o700); err != nil {
		return e.fail("create rehearsal scratch directory: %v", err)
	}
	if err := os.Chmod(scratchDir, 0o700); err != nil {
		_ = os.RemoveAll(scratchDir)
		return e.fail("secure rehearsal scratch directory: %v", err)
	}
	skillsScratch := filepath.Join(scratchDir, "skills")
	if err := os.Mkdir(skillsScratch, 0o700); err != nil {
		_ = os.RemoveAll(scratchDir)
		return e.fail("create rehearsal skills directory: %v", err)
	}
	if err := os.Chmod(skillsScratch, 0o700); err != nil {
		_ = os.RemoveAll(scratchDir)
		return e.fail("secure rehearsal skills directory: %v", err)
	}

	// Always remove the scratch copy on success, failure, and interrupt. If
	// the container was launched and did not exit cleanly with code 0, confirm
	// with the Docker daemon that the container is absent before deleting the
	// directory (otherwise keep it and print the content-free notice).
	containerStarted := false
	containerCleanExit := false
	defer func() {
		if containerStarted && !containerCleanExit {
			cleanCtx, cancel := context.WithTimeout(context.Background(), rehearseCleanupTimeout)
			defer cancel()
			if !e.removeOrphanContainerConfirmedAbsent(cleanCtx, containerName) {
				e.printKeptRehearsalNotice(keptRehearsalDir{name: token, path: scratchDir, containerName: containerName})
				return
			}
		}
		_ = os.RemoveAll(scratchDir)
	}()

	dstDBPath := filepath.Join(scratchDir, backupformat.DatabaseFileName)
	if err := copyHostFilePrivate(runCtx, srcDBPath, dstDBPath); err != nil {
		if runCtx.Err() != nil {
			return 130
		}
		return e.fail("copy backup for rehearsal: %v", err)
	}

	// 6. Run the hardened, network-less one-off check-database container bound
	// strictly to the scratch directory with exactly two injected env vars.
	// When encrypted, the DEK travels exclusively over stdin (-i), never in
	// argv, env vars, or temporary files (TUR-022).
	uid := e.Geteuid()
	gid := e.effectiveGID()
	dockerArgs := []string{"run"}
	var stdinReader io.Reader
	if len(keyFrame) > 0 {
		dockerArgs = append(dockerArgs, "-i")
		stdinReader = bytes.NewReader(keyFrame)
	}
	dockerArgs = append(dockerArgs,
		"--rm",
		"--name", containerName,
		"--network", "none",
		"--read-only",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--user", fmt.Sprintf("%d:%d", uid, gid),
		"-v", scratchDir+":/rehearse:rw",
		"-e", "DATABASE_PATH=/rehearse/turing.db",
		"-e", "SKILLS_ROOT=/rehearse/skills",
		image,
		servicecmd.Subcommand(databaseCheckName),
	)

	_, _ = fmt.Fprintf(e.Stdout, "Rehearsing upgrade against backup %s in isolated container %s...\n", manifest.BackupID, containerName)
	containerStarted = true
	code, runErr := e.Runner.Run(runCtx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   dockerArgs,
		Env:    e.dockerClientEnv(),
		Stdin:  stdinReader,
		Stdout: e.Stdout,
		Stderr: e.Stderr,
	})
	if runErr == nil && runCtx.Err() == nil && code == 0 {
		containerCleanExit = true
		return 0
	}
	if runCtx.Err() != nil || code == 130 || code == 143 {
		if code == 0 {
			return 130
		}
		return code
	}
	if runErr != nil {
		return e.fail("could not run rehearsal container: %v", runErr)
	}
	return code
}

// readKeyFrameFromStdin reads and validates one 64-hex database key from
// e.Stdin and returns a newline-terminated byte frame for piping into a
// one-off container's stdin. Callers MUST zero the returned slice via
// dbkey.ZeroBytes.
func (e Env) readKeyFrameFromStdin() ([]byte, error) {
	key, err := dbkey.ReadKeyFromReader(e.Stdin)
	if err != nil {
		return nil, fmt.Errorf("read database key from stdin: %w", err)
	}
	defer key.Zero()
	hexBytes, err := key.HexBytes()
	if err != nil {
		return nil, err
	}
	frame := make([]byte, len(hexBytes)+1)
	copy(frame, hexBytes)
	frame[len(hexBytes)] = '\n'
	dbkey.ZeroBytes(hexBytes)
	return frame, nil
}

func (e Env) resolveRehearsalBackup(explicit string) (string, backupformat.Manifest, error) {
	backupsRoot := filepath.Join(e.BackendDir, "data", "backups")
	if explicit == "" {
		dir, manifest, err := backupformat.FindNewestVerifiedBackup(backupsRoot)
		if errors.Is(err, backupformat.ErrNoVerifiedBackup) {
			return "", backupformat.Manifest{}, fmt.Errorf("no verified backup found in %s; run ./turing backup first", backupsRoot)
		}
		return dir, manifest, err
	}
	dir := explicit
	if !filepath.IsAbs(dir) {
		candidate := filepath.Join(backupsRoot, dir)
		if _, err := os.Lstat(candidate); err == nil {
			dir = candidate
		} else {
			abs, absErr := filepath.Abs(dir)
			if absErr != nil {
				return "", backupformat.Manifest{}, absErr
			}
			dir = abs
		}
	}
	manifest, err := backupformat.InspectBackupDir(dir)
	if err != nil {
		return "", backupformat.Manifest{}, err
	}
	return dir, manifest, nil
}

func (e Env) resolveOrchestratorImageWithCheck(ctx context.Context, explicitImage, requiredCheck string) (string, int, bool) {
	compose := e.compose()
	var (
		image  string
		checks []string
		err    error
	)
	if explicitImage != "" {
		image = explicitImage
		checks, err = host.InspectImageChecks(ctx, compose, explicitImage)
	} else {
		image, checks, err = host.ServiceImageAndChecks(ctx, compose, orchestratorService)
	}
	switch {
	case errors.Is(err, host.ErrImageMissing):
		return "", e.fail("the orchestrator image is not built or predates %s; build it without starting Turing using ./scripts/compose.sh build %s", servicecmd.Subcommand(requiredCheck), orchestratorService), false
	case err != nil:
		return "", e.fail("the orchestrator image's checks could not be read: %v", err), false
	case !slices.Contains(checks, requiredCheck):
		return "", e.fail("the orchestrator image predates %s; build it without starting Turing using ./scripts/compose.sh build %s", servicecmd.Subcommand(requiredCheck), orchestratorService), false
	}
	return image, 0, true
}

func ensureHostPrivateDir(dir string) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return mkErr
		}
		return os.Chmod(dir, 0o700)
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s must be a real directory, not a symlink", dir)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%s must have mode 0700 (got %04o)", dir, info.Mode().Perm())
	}
	return nil
}

func copyHostFilePrivate(ctx context.Context, srcPath, dstPath string) error {
	srcFD, err := unix.Open(srcPath, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	src := os.NewFile(uintptr(srcFD), srcPath)
	defer func() { _ = src.Close() }()

	dstFD, err := unix.Open(dstPath, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	dst := os.NewFile(uintptr(dstFD), dstPath)
	buf := make([]byte, 64*1024)
	for {
		if err := ctx.Err(); err != nil {
			_ = dst.Close()
			return err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				_ = dst.Close()
				return writeErr
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			_ = dst.Close()
			return readErr
		}
	}
	if err := dst.Chmod(0o600); err != nil {
		_ = dst.Close()
		return err
	}
	if err := dst.Sync(); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}
