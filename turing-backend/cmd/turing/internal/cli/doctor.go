package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/registry"
)

// doctorBindDirs lists every host bind-source directory scripts/compose.sh
// requires to be an owned, real 0700 directory before Compose launches.
var doctorBindDirs = []string{"data", "sandbox", "skills", "memory", "team", "mcp"}

type doctorReport struct {
	out      io.Writer
	failures int
	warnings []string
}

func (r *doctorReport) ok(label, detail string) {
	_, _ = fmt.Fprintf(r.out, "[OK]   %-10s %s\n", label, detail)
}

func (r *doctorReport) fail(label, detail string, fixes ...string) {
	r.failures++
	_, _ = fmt.Fprintf(r.out, "[FAIL] %-10s %s\n", label, detail)
	for _, fix := range uniqueNonEmpty(fixes) {
		_, _ = fmt.Fprintf(r.out, "       %-10s Fix: %s\n", "", fix)
	}
}

func (e Env) backendCmd(cmd string) string {
	return fmt.Sprintf("cd %s && %s", shellSingleQuote(e.BackendDir), cmd)
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (r *doctorReport) warn(format string, args ...any) {
	r.warnings = append(r.warnings, fmt.Sprintf(format, args...))
}

func (r *doctorReport) finish() int {
	if len(r.warnings) > 0 {
		_, _ = fmt.Fprintln(r.out, "\nWarnings:")
		for _, w := range r.warnings {
			_, _ = fmt.Fprintf(r.out, "  - %s\n", w)
		}
	}
	if r.failures == 0 {
		_, _ = fmt.Fprintln(r.out, "\nReady: all local prerequisites passed. Run ./turing start to bring Turing up.")
		return 0
	}
	noun := "checks"
	if r.failures == 1 {
		noun = "check"
	}
	_, _ = fmt.Fprintf(r.out, "\nAction needed: %d %s failed. Run the Fix commands above, then rerun ./turing doctor.\n", r.failures, noun)
	return 1
}

// doctor runs the first-run local-readiness preflight without starting
// containers or opening SQLite. It exits 0 when ready and 1 when action is
// needed.
func (e Env) doctor(ctx context.Context, args []string) int {
	if code, ok := e.parseFlags(e.flagSet("doctor"), args); !ok {
		return code
	}
	report := &doctorReport{out: e.Stdout}

	e.doctorCheckDocker(ctx, report)
	e.doctorCheckCompose(ctx, report)
	file := e.doctorCheckDotEnv(report)
	e.doctorCheckBindDirs(report, file)
	e.doctorCheckEngineAndModel(ctx, report, file)

	return report.finish()
}

func (e Env) doctorCheckDocker(ctx context.Context, r *doctorReport) {
	if version, ok := e.dockerVersion(ctx); ok {
		r.ok("Docker", strings.TrimSpace("Docker "+version+" daemon reachable"))
		return
	}
	fix := "sudo systemctl start docker"
	if e.GOOS == "darwin" {
		if e.colimaInstalled(ctx) {
			fix = "colima start"
		} else {
			fix = "open -a Docker   # or: colima start"
		}
	}
	r.fail("Docker", "Docker/Colima daemon is not reachable", fix)
}

func (e Env) colimaInstalled(ctx context.Context) bool {
	code, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "colima",
		Args:   []string{"version"},
		Env:    e.Environ,
		Stdout: io.Discard,
		Stderr: io.Discard,
	})
	return err == nil && code == 0
}

func (e Env) doctorCheckCompose(ctx context.Context, r *doctorReport) {
	var out strings.Builder
	code, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   []string{"compose", "version", "--short"},
		Env:    e.Environ,
		Stdout: &out,
		Stderr: io.Discard,
	})
	version := strings.TrimSpace(out.String())
	if err == nil && code == 0 && isComposeV2OrNewer(version) {
		r.ok("Compose", "Docker Compose "+version+" available")
		return
	}
	fix := "sudo apt-get install -y docker-compose-plugin"
	if e.GOOS == "darwin" {
		fix = "brew install docker-compose"
	}
	if err == nil && code == 0 && version != "" {
		r.fail("Compose", fmt.Sprintf("Docker Compose %s found, but Compose v2+ is required", version), fix)
		return
	}
	r.fail("Compose", "Docker Compose v2 plugin is not available (`docker compose version` failed)", fix)
}

func isComposeV2OrNewer(raw string) bool {
	v := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if v == "" {
		return false
	}
	majorText, _, _ := strings.Cut(v, ".")
	major, err := strconv.Atoi(majorText)
	return err == nil && major >= 2
}

// doctorCheckDotEnv verifies .env exists, is a regular 0600 file, parses
// cleanly, contains every generated key, and records a clean literal
// MEMORY_DISPLAY_ROOT. Returns the parsed file when readable (even if a mode
// or key check failed) so downstream engine checks can still inspect it.
func (e Env) doctorCheckDotEnv(r *doctorReport) *envfile.File {
	envPath := filepath.Join(e.BackendDir, ".env")
	info, err := os.Lstat(envPath)
	if errors.Is(err, fs.ErrNotExist) {
		r.fail("Env file", ".env is missing", e.backendCmd("./turing setup"))
		return nil
	}
	if err != nil {
		r.fail("Env file", fmt.Sprintf("cannot inspect .env (%s)", oneLine(err.Error())), e.backendCmd("./turing setup"))
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		r.fail("Env file", ".env must be a regular file, not a symlink or directory", e.backendCmd("rm .env && ./turing setup"))
		return nil
	}

	file, parseErr := e.readDotEnv()
	if parseErr != nil {
		r.fail("Env file", oneLine(parseErr.Error()),
			e.backendCmd("mv .env .env.broken && ./turing setup"),
		)
		return nil
	}

	var problems []string
	var fixes []string
	if perm := info.Mode().Perm(); perm != 0o600 {
		problems = append(problems, fmt.Sprintf(".env has mode %04o (expected 0600)", perm))
		fixes = append(fixes, e.backendCmd("chmod 600 .env"))
	}

	var missing []string
	for _, key := range registry.All() {
		if value, _ := file.Get(key.Name); key.Generated && value == "" {
			missing = append(missing, key.Name)
		}
	}
	if len(missing) > 0 {
		problems = append(problems, fmt.Sprintf(".env is missing generated key(s): %s", strings.Join(missing, ", ")))
		fixes = append(fixes, e.backendCmd("./scripts/init.sh"))
	}

	memDisplay, _ := file.Get("MEMORY_DISPLAY_ROOT")
	switch {
	case memDisplay == "":
		problems = append(problems, "MEMORY_DISPLAY_ROOT is not set in .env")
		fixes = append(fixes, e.backendCmd("./scripts/init.sh"))
	case !isCleanAbsolutePath(memDisplay):
		problems = append(problems, "MEMORY_DISPLAY_ROOT in .env is not a clean absolute path")
		fixes = append(fixes, e.backendCmd("./scripts/init.sh"))
	case file.Interpolates("MEMORY_DISPLAY_ROOT"):
		problems = append(problems, "MEMORY_DISPLAY_ROOT in .env is unquoted and would be interpolated by Compose")
		fixes = append(fixes, e.backendCmd("./scripts/init.sh"))
	}

	if len(problems) > 0 {
		r.fail("Env file", strings.Join(problems, "; "), fixes...)
		return file
	}
	r.ok("Env file", ".env present (mode 0600) with all generated keys and MEMORY_DISPLAY_ROOT")
	return file
}

// isCleanAbsolutePath mirrors scripts/compose.sh's validation of
// MEMORY_DISPLAY_ROOT without printing the user's host path.
func isCleanAbsolutePath(candidate string) bool {
	if !strings.HasPrefix(candidate, "/") {
		return false
	}
	if candidate != "/" && strings.HasSuffix(candidate, "/") {
		return false
	}
	if strings.Contains(candidate, "//") {
		return false
	}
	for _, part := range strings.Split(strings.TrimPrefix(candidate, "/"), "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func (e Env) doctorCheckBindDirs(r *doctorReport, file *envfile.File) {
	uid := e.Geteuid()
	var issues []string
	// Order fixes so removals run BEFORE ./scripts/init.sh, followed by
	// ownership (sudo chown) and mode (chmod) repairs.
	var removeFixes, initFixes, ownerFixes, modeFixes []string

	for _, name := range doctorBindDirs {
		dirPath := filepath.Join(e.BackendDir, name)
		info, err := os.Lstat(dirPath)
		if errors.Is(err, fs.ErrNotExist) {
			issues = append(issues, name+"/ is missing")
			initFixes = append(initFixes, e.backendCmd("./scripts/init.sh"))
			continue
		}
		if err != nil {
			issues = append(issues, fmt.Sprintf("%s/ cannot be inspected (%s)", name, oneLine(err.Error())))
			initFixes = append(initFixes, e.backendCmd("./scripts/init.sh"))
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			issues = append(issues, name+"/ is a symlink (must be a real directory)")
			removeFixes = append(removeFixes, e.backendCmd("rm "+name))
			initFixes = append(initFixes, e.backendCmd("./scripts/init.sh"))
			continue
		}
		if !info.IsDir() {
			issues = append(issues, name+" is not a directory")
			removeFixes = append(removeFixes, e.backendCmd("rm "+name))
			initFixes = append(initFixes, e.backendCmd("./scripts/init.sh"))
			continue
		}
		if ownerUID, ok := fileOwnerUID(info); ok && ownerUID != uid {
			issues = append(issues, fmt.Sprintf("%s/ is not owned by the current user", name))
			ownerFixes = append(ownerFixes, e.backendCmd(fmt.Sprintf(`sudo chown -R "$(id -un):$(id -gn)" %s`, name)))
		}
		if perm := info.Mode().Perm(); perm != 0o700 {
			issues = append(issues, fmt.Sprintf("%s/ has mode %04o (expected 0700)", name, perm))
			modeFixes = append(modeFixes, e.backendCmd("chmod 700 "+name))
		}
	}

	// Check mcp/mcp.json if present (must be owned regular 0600 file).
	mcpConfig := filepath.Join(e.BackendDir, "mcp", "mcp.json")
	if info, err := os.Lstat(mcpConfig); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			issues = append(issues, "mcp/mcp.json must be a regular file, not a symlink")
			removeFixes = append(removeFixes, e.backendCmd("rm mcp/mcp.json"))
			initFixes = append(initFixes, e.backendCmd("./scripts/init.sh"))
		} else {
			if ownerUID, ok := fileOwnerUID(info); ok && ownerUID != uid {
				issues = append(issues, "mcp/mcp.json is not owned by the current user")
				ownerFixes = append(ownerFixes, e.backendCmd(`sudo chown "$(id -un):$(id -gn)" mcp/mcp.json`))
			}
			if perm := info.Mode().Perm(); perm != 0o600 {
				issues = append(issues, fmt.Sprintf("mcp/mcp.json has mode %04o (expected 0600)", perm))
				modeFixes = append(modeFixes, e.backendCmd("chmod 600 mcp/mcp.json"))
			}
		}
	}

	// Check existing database files under data/ via filesystem metadata only
	// (never opening SQLite).
	dbIssues, dbRemove, dbOwner, dbMode := e.checkDataFilesHygiene(uid, file)
	issues = append(issues, dbIssues...)
	removeFixes = append(removeFixes, dbRemove...)
	ownerFixes = append(ownerFixes, dbOwner...)
	modeFixes = append(modeFixes, dbMode...)

	if len(issues) > 0 {
		var orderedFixes []string
		orderedFixes = append(orderedFixes, removeFixes...)
		orderedFixes = append(orderedFixes, initFixes...)
		orderedFixes = append(orderedFixes, ownerFixes...)
		orderedFixes = append(orderedFixes, modeFixes...)
		r.fail("Bind dirs", strings.Join(issues, "; "), orderedFixes...)
		return
	}
	r.ok("Bind dirs", "data/, sandbox/, skills/, memory/, team/, mcp/ are owned real directories (mode 0700)")
}

func (e Env) checkDataFilesHygiene(uid int, file *envfile.File) (issues, removeFixes, ownerFixes, modeFixes []string) {
	dataDir := filepath.Join(e.BackendDir, "data")
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, nil, nil, nil
	}
	configuredName := configuredDatabaseBaseName(file)
	for _, entry := range entries {
		name := entry.Name()
		if !isDatabaseFileName(name, configuredName) {
			continue
		}
		full := filepath.Join(dataDir, name)
		info, err := os.Lstat(full)
		if err != nil {
			continue
		}
		rel := "data/" + name
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			issues = append(issues, rel+" must be a regular file, not a symlink")
			removeFixes = append(removeFixes, e.backendCmd("rm "+rel))
			continue
		}
		if ownerUID, ok := fileOwnerUID(info); ok && ownerUID != uid {
			issues = append(issues, rel+" is not owned by the current user")
			ownerFixes = append(ownerFixes, e.backendCmd(`sudo chown "$(id -un):$(id -gn)" `+rel))
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			issues = append(issues, fmt.Sprintf("%s has mode %04o (expected 0600)", rel, perm))
			modeFixes = append(modeFixes, e.backendCmd("chmod 600 "+rel))
		}
	}
	return issues, removeFixes, ownerFixes, modeFixes
}

func configuredDatabaseBaseName(file *envfile.File) string {
	if file == nil {
		return "turing.db"
	}
	configured, _ := file.Get("DATABASE_PATH")
	if configured == "" {
		return "turing.db"
	}
	const prefix = "/app/data/"
	if !strings.HasPrefix(configured, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(configured, prefix)
	if rest == "" || strings.Contains(rest, "/") {
		return ""
	}
	return rest
}

func isDatabaseFileName(name, configuredName string) bool {
	if configuredName != "" {
		for _, suffix := range []string{"", "-journal", "-shm", "-wal"} {
			if name == configuredName+suffix {
				return true
			}
		}
	}
	for _, ext := range []string{".db", ".sqlite", ".sqlite3"} {
		for _, suffix := range []string{"", "-journal", "-shm", "-wal"} {
			if strings.HasSuffix(name, ext+suffix) {
				return true
			}
		}
	}
	return false
}

func fileOwnerUID(info fs.FileInfo) (int, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return 0, false
	}
	return int(stat.Uid), true
}

func (e Env) doctorCheckEngineAndModel(ctx context.Context, r *doctorReport, file *envfile.File) {
	probeFile := file
	usingDefaults := false
	if probeFile == nil {
		probeFile, _ = envfile.Parse(nil)
		usingDefaults = true
	}
	result := e.engineProbe(ctx, probeFile)
	if result.Warning != "" {
		r.warn("%s", result.Warning)
	}
	if !result.ok() {
		engineFix := e.engineProblemFix(result)
		if usingDefaults {
			r.fail("Engine", fmt.Sprintf("default %s engine unreachable (%s)", result.Engine, result.Problem), engineFix)
		} else {
			r.fail("Engine", result.Problem, engineFix)
		}
		if result.Model == "" {
			r.fail("Model", "cannot verify local model because engine configuration is invalid", e.backendCmd("./turing engine detect"))
			return
		}
		modelFix := e.backendCmd("./turing engine detect")
		if result.Engine == engineOllama && result.URL != "" && result.Warning == "" &&
			!strings.Contains(result.Problem, "inside the runtime's container") &&
			!strings.Contains(result.Problem, "the runtime refuses") {
			modelFix = fmt.Sprintf("ollama pull %s", result.Model)
		}
		r.fail("Model", fmt.Sprintf("cannot verify %s because the local engine did not answer", result.Model), modelFix)
		return
	}

	count := fmt.Sprintf("%d models", len(result.Models))
	if len(result.Models) == 1 {
		count = "1 model"
	}
	r.ok("Engine", fmt.Sprintf("%s reachable at %s (%s listed)", result.Engine, result.URL, count))

	switch {
	case result.Listed:
		r.ok("Model", fmt.Sprintf("%s is pulled and ready", result.Model))
	case result.Alias:
		r.ok("Model", fmt.Sprintf("%s is supported as a direct alias", result.Model))
	default:
		var fixes []string
		if result.Engine == engineOllama {
			fixes = append(fixes, fmt.Sprintf("ollama pull %s", result.Model))
			if len(result.Models) > 0 && result.Models[0] != "" {
				fixes = append(fixes, e.backendCmd(fmt.Sprintf("./turing engine use ollama --model %s", result.Models[0])))
			}
		} else {
			if len(result.Models) > 0 && result.Models[0] != "" {
				fixes = append(fixes, e.backendCmd(fmt.Sprintf("./turing engine use openai --url %s --model %s", result.URL, result.Models[0])))
			} else {
				fixes = append(fixes, e.backendCmd("./turing engine detect"))
			}
		}
		r.fail("Model", fmt.Sprintf("configured model %s is not pulled on %s", result.Model, result.Engine), fixes...)
	}
}

func (e Env) engineProblemFix(result engineResult) string {
	switch {
	case result.Warning != "":
		// Linux engine bound to loopback only: do not suggest `ollama serve`,
		// point directly to the bind fix described in Warnings.
		return "follow the bridge-bind instruction under Warnings, then rerun " + e.backendCmd("./turing doctor")
	case result.Engine != engineOllama && result.Engine != engineOpenAI:
		return e.backendCmd("./turing engine use ollama")
	case strings.Contains(result.Problem, "inside the runtime's container") || strings.Contains(result.Problem, "the runtime refuses"):
		// Extract the exact `./turing config set ...` suggestion when present.
		if idx := strings.Index(result.Problem, "./turing config set "); idx >= 0 {
			cmd := result.Problem[idx:]
			if comma := strings.Index(cmd, ", then"); comma > 0 {
				cmd = cmd[:comma]
			}
			return e.backendCmd(strings.TrimSpace(cmd))
		}
		return e.backendCmd("./turing engine use ollama")
	case result.Engine == engineOpenAI && result.URL == "":
		return e.backendCmd("./turing engine detect")
	case result.Engine == engineOpenAI:
		return e.backendCmd("./turing engine detect")
	default:
		return "ollama serve   # or open the Ollama app"
	}
}

func uniqueNonEmpty(cmds []string) []string {
	seen := make(map[string]struct{}, len(cmds))
	unique := make([]string, 0, len(cmds))
	for _, c := range cmds {
		if c == "" {
			continue
		}
		if _, dup := seen[c]; dup {
			continue
		}
		seen[c] = struct{}{}
		unique = append(unique, c)
	}
	return unique
}
