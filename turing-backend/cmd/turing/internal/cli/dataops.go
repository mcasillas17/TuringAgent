package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
)

const (
	backupCheckName  = "backup"
	restoreCheckName = "restore"
	exportCheckName  = "export"
)

// configuredContainerDatabasePath returns the orchestrator's DATABASE_PATH
// inside /app/data (default /app/data/turing.db when .env is absent or
// DATABASE_PATH is empty). Unlike a silent fallback, it fails closed when .env
// cannot be read/parsed or when DATABASE_PATH points outside /app/data/ or
// contains traversal components, so backup/restore/export never silently
// operate on the wrong database file.
func (e Env) configuredContainerDatabasePath() (string, error) {
	const defaultPath = "/app/data/turing.db"
	file, err := e.readDotEnv()
	if err != nil {
		if errors.Is(err, errNoDotEnv) {
			return defaultPath, nil
		}
		return "", err
	}
	raw, ok := file.Get("DATABASE_PATH")
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultPath, nil
	}
	raw = strings.TrimSpace(raw)
	rel, ok := strings.CutPrefix(raw, "/app/data/")
	if !ok || rel == "" || strings.HasSuffix(rel, "/") || strings.Contains(rel, "//") {
		return "", fmt.Errorf("DATABASE_PATH in .env (%q) must be a clean file path under /app/data/", raw)
	}
	for _, component := range strings.Split(rel, "/") {
		if component == "" || component == "." || component == ".." {
			return "", fmt.Errorf("DATABASE_PATH in .env (%q) must be a clean file path under /app/data/", raw)
		}
	}
	return raw, nil
}

// runHardenedOrchestratorCheckWithStdin runs one offline orchestrator check
// inside a network-less, read-only, dropped-capability one-off container with
// explicit mounts, injected env vars, and optional stdin (no .env, no
// --env-file, no host credentials).
func (e Env) runHardenedOrchestratorCheckWithStdin(ctx context.Context, image, checkName string, mounts []string, envVars []string, stdin io.Reader) int {
	uid := e.Geteuid()
	gid := e.effectiveGID()
	dockerArgs := []string{"run"}
	if stdin != nil {
		dockerArgs = append(dockerArgs, "-i")
	}
	dockerArgs = append(dockerArgs,
		"--rm",
		"--network", "none",
		"--read-only",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--user", fmt.Sprintf("%d:%d", uid, gid),
	)
	for _, mount := range mounts {
		dockerArgs = append(dockerArgs, "-v", mount)
	}
	for _, kv := range envVars {
		dockerArgs = append(dockerArgs, "-e", kv)
	}
	dockerArgs = append(dockerArgs, image, servicecmd.Subcommand(checkName))

	code, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   dockerArgs,
		Env:    e.dockerClientEnv(),
		Stdin:  stdin,
		Stdout: e.Stdout,
		Stderr: e.Stderr,
	})
	if err != nil {
		return e.fail("could not run %s container: %v", servicecmd.Subcommand(checkName), err)
	}
	return code
}

// backupCommand implements `./turing backup [create [--key-stdin]|list|verify [BACKUP] [--key-stdin]]`.
func (e Env) backupCommand(ctx context.Context, args []string) int {
	sub := "create"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		rest = args[1:]
	}
	switch sub {
	case "create":
		set := e.flagSet("backup create")
		keyStdin := set.Bool("key-stdin", false, "")
		if code, ok := e.parseFlags(set, rest); !ok {
			return code
		}
		return e.backupCreate(ctx, *keyStdin)
	case "list":
		if code, ok := e.parseFlags(e.flagSet("backup list"), rest); !ok {
			return code
		}
		return e.backupList()
	case "verify":
		set := e.flagSet("backup verify")
		keyStdin := set.Bool("key-stdin", false, "")
		var target string
		var flagArgs []string
		for _, arg := range rest {
			if !strings.HasPrefix(arg, "-") && target == "" {
				target = arg
				continue
			}
			flagArgs = append(flagArgs, arg)
		}
		if err := set.Parse(flagArgs); err != nil {
			return e.flagError(set, err)
		}
		if set.NArg() > 0 {
			return e.usageError("turing backup verify takes at most one backup ID or directory; run ./turing help")
		}
		return e.backupVerify(ctx, target, *keyStdin)
	default:
		return e.usageError("unknown backup command; run ./turing help")
	}
}

func (e Env) backupCreate(ctx context.Context, keyStdin bool) int {
	dbPath, err := e.configuredContainerDatabasePath()
	if err != nil {
		return e.fail("%v", err)
	}
	if !e.dockerRunning(ctx) {
		return e.fail("Docker is not running; %s, then run ./turing backup", e.startDockerHint())
	}
	image, code, ok := e.resolveOrchestratorImageWithCheck(ctx, "", backupCheckName)
	if !ok {
		return code
	}
	dataDir := filepath.Join(e.BackendDir, "data")
	if err := ensureHostPrivateDir(dataDir); err != nil {
		return e.fail("data directory is not ready for backup: %v", err)
	}
	backupsDir := filepath.Join(dataDir, "backups")
	if err := ensureHostPrivateDir(backupsDir); err != nil {
		return e.fail("backups directory is not ready: %v", err)
	}

	var stdinReader io.Reader
	var keyFrame []byte
	defer func() { dbkey.ZeroBytes(keyFrame) }()
	if keyStdin {
		// Encrypted databases run under EXCLUSIVE locking while the
		// orchestrator is running; require stopping Turing for offline CLI
		// backup (online backups while running use DatabaseSecurityService.CreateManagedBackup).
		if err := e.ensureOrchestratorStoppedForExclusiveOp(ctx, "backup"); err != nil {
			return e.fail("%v", err)
		}
		keyFrame, err = e.readKeyFrameFromStdin()
		if err != nil {
			return e.fail("%v", err)
		}
		stdinReader = bytes.NewReader(keyFrame)
	}

	return e.runHardenedOrchestratorCheckWithStdin(
		ctx,
		image,
		backupCheckName,
		[]string{dataDir + ":/app/data:rw"},
		[]string{
			"BACKUP_ACTION=create",
			"DATABASE_PATH=" + dbPath,
			"BACKUP_ROOT=/app/data/backups",
		},
		stdinReader,
	)
}

func (e Env) backupList() int {
	backupsDir := filepath.Join(e.BackendDir, "data", "backups")
	summaries, invalid, err := backupformat.ScanBackups(backupsDir)
	if err != nil {
		return e.fail("could not list backups: %v", err)
	}
	for _, bad := range invalid {
		_, _ = fmt.Fprintf(e.Stderr, "warning: invalid backup directory %s: %v\n", bad.Name, bad.Err)
	}
	if len(summaries) == 0 {
		_, _ = fmt.Fprintln(e.Stdout, "No managed backups found. Run ./turing backup to create one.")
		return 0
	}
	for _, s := range summaries {
		enc := "plaintext"
		if s.Manifest.Encrypted {
			enc = "encrypted"
		}
		status := "unverified"
		if s.Manifest.Verified {
			status = "verified"
		}
		_, _ = fmt.Fprintf(e.Stdout, "%s  created=%s  schema=%s  size=%d  %s  %s\n",
			s.Manifest.BackupID, s.Manifest.CreatedAt, s.Manifest.SchemaVersion,
			s.Manifest.DatabaseSizeBytes, enc, status)
	}
	return 0
}

func (e Env) backupVerify(ctx context.Context, explicit string, keyStdin bool) int {
	if !e.dockerRunning(ctx) {
		return e.fail("Docker is not running; %s, then run ./turing backup verify", e.startDockerHint())
	}
	backupDir, manifest, err := e.resolveBackupForVerifyOrRestore(explicit)
	if err != nil {
		return e.fail("%v", err)
	}
	encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
	if err != nil {
		return e.fail("%v", err)
	}
	var stdinReader io.Reader
	var keyFrame []byte
	defer func() { dbkey.ZeroBytes(keyFrame) }()
	if encrypted {
		if !keyStdin {
			return e.fail("%v (pass --key-stdin to supply the 64-hex database key over stdin)", backupformat.ErrEncryptedBackup)
		}
		keyFrame, err = e.readKeyFrameFromStdin()
		if err != nil {
			return e.fail("%v", err)
		}
		stdinReader = bytes.NewReader(keyFrame)
	} else if keyStdin {
		return e.fail("--key-stdin cannot be used with a plaintext backup")
	}
	image, code, ok := e.resolveOrchestratorImageWithCheck(ctx, "", backupCheckName)
	if !ok {
		return code
	}
	// Mount the backup strictly READ-ONLY so verification can never mutate it.
	return e.runHardenedOrchestratorCheckWithStdin(
		ctx,
		image,
		backupCheckName,
		[]string{backupDir + ":/backup:ro"},
		[]string{
			"BACKUP_ACTION=verify",
			"BACKUP_DIR=/backup",
		},
		stdinReader,
	)
}

// restoreCommand implements `./turing restore <BACKUP> [--yes] [--key-stdin]`.
func (e Env) restoreCommand(ctx context.Context, args []string) int {
	set := e.flagSet("restore")
	yes := set.Bool("yes", false, "")
	keyStdin := set.Bool("key-stdin", false, "")
	// Support flags before or after the positional backup argument.
	var backupArg string
	var flagArgs []string
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") && backupArg == "" {
			backupArg = arg
			continue
		}
		flagArgs = append(flagArgs, arg)
	}
	if err := set.Parse(flagArgs); err != nil {
		return e.flagError(set, err)
	}
	if set.NArg() > 0 || backupArg == "" {
		return e.usageError("turing restore requires exactly one backup ID or directory; run ./turing help")
	}
	if *keyStdin && !*yes {
		return e.usageError("turing restore --key-stdin requires --yes because stdin carries the database key")
	}

	dbPath, err := e.configuredContainerDatabasePath()
	if err != nil {
		return e.fail("%v", err)
	}
	backupDir, manifest, err := e.resolveBackupForVerifyOrRestore(backupArg)
	if err != nil {
		return e.fail("%v", err)
	}
	encrypted, err := backupformat.IsEncrypted(backupDir, manifest)
	if err != nil {
		return e.fail("%v", err)
	}
	var stdinReader io.Reader
	var keyFrame []byte
	defer func() { dbkey.ZeroBytes(keyFrame) }()
	if encrypted {
		if !*keyStdin {
			return e.fail("%v (pass --yes --key-stdin to supply the 64-hex database key over stdin)", backupformat.ErrEncryptedBackup)
		}
		keyFrame, err = e.readKeyFrameFromStdin()
		if err != nil {
			return e.fail("%v", err)
		}
		stdinReader = bytes.NewReader(keyFrame)
	} else if *keyStdin {
		return e.fail("--key-stdin cannot be used with a plaintext backup")
	}
	if !e.dockerRunning(ctx) {
		return e.fail("Docker is not running; %s, then run ./turing restore", e.startDockerHint())
	}

	// Refuse restoring unless the orchestrator is cleanly stopped (absent,
	// exited, created, or dead). In particular, a crash-looping "restarting"
	// container (e.g. after a TUR-016a refusal) could start mid-restore.
	if err := e.ensureOrchestratorStopped(ctx, manifest.BackupID); err != nil {
		return e.fail("%v", err)
	}

	image, code, ok := e.resolveOrchestratorImageWithCheck(ctx, "", restoreCheckName)
	if !ok {
		return code
	}

	question := fmt.Sprintf("Restore database from backup %s? The current database will be saved aside first.", manifest.BackupID)
	if !e.confirm(question, false, *yes) {
		_, _ = fmt.Fprintln(e.Stdout, "Not restored.")
		return 1
	}

	// Recheck after confirmation in case the orchestrator was started while
	// waiting at the prompt.
	if !*yes {
		if err := e.ensureOrchestratorStopped(ctx, manifest.BackupID); err != nil {
			return e.fail("%v", err)
		}
	}

	dataDir := filepath.Join(e.BackendDir, "data")
	skillsDir := filepath.Join(e.BackendDir, "skills")
	if err := ensureHostPrivateDir(dataDir); err != nil {
		return e.fail("data directory is not ready for restore: %v", err)
	}
	if err := ensureHostPrivateDir(skillsDir); err != nil {
		return e.fail("skills directory is not ready for restore: %v", err)
	}

	restoreEnv := []string{
		"BACKUP_DIR=/backup",
		"DATABASE_PATH=" + dbPath,
		"SKILLS_ROOT=/skills",
	}
	// Pass ONLY the non-secret 4-byte hex fingerprint of TURING_INTEGRATION_KEY
	// (never the key itself) so check-restore accurately reports whether sealed
	// integration credentials match the current .env key without false warnings.
	if dotEnv, envErr := e.readDotEnv(); envErr == nil {
		if intKey, ok := dotEnv.Get("TURING_INTEGRATION_KEY"); ok {
			if fp, valid := dbkey.IntegrationKeyFingerprintHex(intKey); valid {
				restoreEnv = append(restoreEnv, "INTEGRATION_KEY_FINGERPRINT="+fp)
			}
		}
	}

	return e.runHardenedOrchestratorCheckWithStdin(
		ctx,
		image,
		restoreCheckName,
		[]string{
			backupDir + ":/backup:ro",
			dataDir + ":/app/data:rw",
			skillsDir + ":/skills:rw",
		},
		restoreEnv,
		stdinReader,
	)
}

// exportCommand implements `./turing export --out PATH [--session ID] [--no-sessions] [--no-memory] [--include-inbox] [--key-stdin]`.
func (e Env) exportCommand(ctx context.Context, args []string) int {
	set := e.flagSet("export")
	outPath := set.String("out", "", "")
	sessionID := set.String("session", "", "")
	noSessions := set.Bool("no-sessions", false, "")
	noMemory := set.Bool("no-memory", false, "")
	includeInbox := set.Bool("include-inbox", false, "")
	keyStdin := set.Bool("key-stdin", false, "")
	if code, ok := e.parseFlags(set, args); !ok {
		return code
	}

	trimmedOut := strings.TrimSpace(*outPath)
	if trimmedOut == "" {
		return e.usageError("turing export requires --out PATH; run ./turing help")
	}
	includeSessions := !*noSessions
	includeMemory := !*noMemory
	if !includeSessions && !includeMemory {
		return e.usageError("turing export cannot disable both sessions and memory; run ./turing help")
	}
	if strings.TrimSpace(*sessionID) != "" && !includeSessions {
		return e.usageError("turing export --session cannot be combined with --no-sessions; run ./turing help")
	}

	absOut, err := filepath.Abs(trimmedOut)
	if err != nil {
		return e.fail("resolve export output path: %v", err)
	}
	if info, statErr := os.Lstat(absOut); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
			return e.fail("export output path %s must be a regular file, not a symlink or directory", absOut)
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return e.fail("inspect export output path: %v", statErr)
	}
	outParent := filepath.Dir(absOut)
	parentInfo, err := os.Lstat(outParent)
	if err != nil || parentInfo.Mode()&os.ModeSymlink != 0 || !parentInfo.IsDir() {
		return e.fail("export output parent directory %s must be an existing real directory", outParent)
	}

	if !e.dockerRunning(ctx) {
		return e.fail("Docker is not running; %s, then run ./turing export", e.startDockerHint())
	}
	image, code, ok := e.resolveOrchestratorImageWithCheck(ctx, "", exportCheckName)
	if !ok {
		return code
	}

	mounts := []string{outParent + ":/export-out:rw"}
	envVars := []string{
		"EXPORT_OUTPUT_PATH=/export-out/" + filepath.Base(absOut),
		"EXPORT_INCLUDE_SESSIONS=" + strconv.FormatBool(includeSessions),
		"EXPORT_INCLUDE_MEMORY=" + strconv.FormatBool(includeMemory),
		"EXPORT_INCLUDE_INBOX=" + strconv.FormatBool(*includeInbox),
	}
	if s := strings.TrimSpace(*sessionID); s != "" {
		envVars = append(envVars, "EXPORT_SESSION_ID="+s)
	}
	if includeSessions {
		dbPath, err := e.configuredContainerDatabasePath()
		if err != nil {
			return e.fail("%v", err)
		}
		dataDir := filepath.Join(e.BackendDir, "data")
		if err := ensureHostPrivateDir(dataDir); err != nil {
			return e.fail("data directory is not ready for export: %v", err)
		}
		mounts = append(mounts, dataDir+":/app/data:rw")
		envVars = append(envVars, "DATABASE_PATH="+dbPath)
	}
	if includeMemory {
		memoryDir := filepath.Join(e.BackendDir, "memory")
		if err := ensureHostPrivateDir(memoryDir); err != nil {
			return e.fail("memory directory is not ready for export: %v", err)
		}
		// Memory vault is mounted strictly READ-ONLY for export.
		mounts = append(mounts, memoryDir+":/memory:ro")
		envVars = append(envVars, "MEMORY_ROOT=/memory")
	}

	var stdinReader io.Reader
	var keyFrame []byte
	defer func() { dbkey.ZeroBytes(keyFrame) }()
	if *keyStdin {
		if includeSessions {
			if err := e.ensureOrchestratorStoppedForExclusiveOp(ctx, "export"); err != nil {
				return e.fail("%v", err)
			}
		}
		keyFrame, err = e.readKeyFrameFromStdin()
		if err != nil {
			return e.fail("%v", err)
		}
		stdinReader = bytes.NewReader(keyFrame)
	}

	return e.runHardenedOrchestratorCheckWithStdin(ctx, image, exportCheckName, mounts, envVars, stdinReader)
}

func (e Env) ensureOrchestratorStoppedForExclusiveOp(ctx context.Context, opName string) error {
	states, err := host.Ps(ctx, e.compose())
	if err != nil {
		return fmt.Errorf("could not verify whether Turing is stopped before encrypted %s: %v; run ./turing stop first", opName, err)
	}
	for _, s := range states {
		if s.Service != orchestratorService {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(s.State)) {
		case "exited", "created", "dead":
			continue
		default:
			return fmt.Errorf("cannot run offline encrypted %s while Turing orchestrator is %s (encrypted databases use EXCLUSIVE locking); run ./turing stop first or trigger an in-process backup from the app", opName, s.State)
		}
	}
	return nil
}

func (e Env) resolveBackupForVerifyOrRestore(explicit string) (string, backupformat.Manifest, error) {
	backupsRoot := filepath.Join(e.BackendDir, "data", "backups")
	if strings.TrimSpace(explicit) == "" {
		summaries, err := backupformat.ListBackups(backupsRoot)
		if err != nil {
			return "", backupformat.Manifest{}, err
		}
		if len(summaries) == 0 {
			return "", backupformat.Manifest{}, fmt.Errorf("no managed backup found in %s; run ./turing backup first", backupsRoot)
		}
		return summaries[0].Dir, summaries[0].Manifest, nil
	}
	return e.resolveRehearsalBackup(explicit)
}

func (e Env) ensureOrchestratorStopped(ctx context.Context, backupID string) error {
	states, err := host.Ps(ctx, e.compose())
	if err != nil {
		return fmt.Errorf("could not verify whether Turing is stopped: %v; run ./turing stop first, then try again", err)
	}
	for _, s := range states {
		if s.Service != orchestratorService {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(s.State)) {
		case "exited", "created", "dead":
			continue
		default:
			return fmt.Errorf("cannot restore while Turing orchestrator is %s; run ./turing stop first, then run ./turing restore %s", s.State, backupID)
		}
	}
	return nil
}
