package xtools

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
)

const maxGitConfigReadBytes = 64 * 1024

var (
	validEnvNamePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

	// forbiddenEnvExact names fixed confinement variables, loader injection
	// vectors, and F7 credential sentinels that may never be declared on a
	// tool candidate's allowlist.
	forbiddenEnvExact = map[string]struct{}{
		"PATH":          {},
		"HOME":          {},
		"TMPDIR":        {},
		"LC_ALL":        {},
		"LANG":          {},
		"IFS":           {},
		"ENV":           {},
		"BASH_ENV":      {},
		"CDPATH":        {},
		"SHELLOPTS":     {},
		"PS4":           {},
		"PYTHONPATH":    {},
		"PYTHONSTARTUP": {},
		"PYTHONHOME":    {},
		"NODE_OPTIONS":  {},
		"PERL5OPT":      {},
		"RUBYOPT":       {},
		"GH_TOKEN":      {},
		"GITHUB_TOKEN":  {},
		"GIT_ASKPASS":   {},
		"SSH_ASKPASS":   {},
		"DOCKER_HOST":   {},
		"DOCKER_CONFIG": {},
	}

	forbiddenEnvPrefixes = []string{
		"TURING_",
		"GIT_",
		"SSH_",
		"LD_",
		"DYLD_",
		"MCP_",
		"OPENAI_",
		"OLLAMA_",
		"AWS_",
		"GOOGLE_",
		"ANTHROPIC_",
		"GITHUB_",
		"DOCKER_",
	}

	// F7 sentinel substrings: any variable carrying a credential-class token
	// in its name is refused on the non-secret declared_env allowlist.
	forbiddenEnvSubstrings = []string{
		"KEY",
		"PASSWORD",
		"PASSWD",
		"SECRET",
		"TOKEN",
		"CREDENTIAL",
		"AUTH",
		"COOKIE",
	}

	// F7 git credential-exfiltration patterns forbidden in any repository-local
	// .git/config inside a sandbox workspace (matching both single-line
	// `http.extraheader` and multi-line `[http "..."]\n\textraheader = ...`).
	forbiddenGitConfigPattern = regexp.MustCompile(`(?im)^\s*(\[\s*credential\b|credential\s*\.|http\b[^\r\n]*extraheader|extraheader\s*=|askpass\s*=)`)
)

// WorkspacePaths holds the isolated 0700 ephemeral paths for a single XTOOL-001
// execution.
type WorkspacePaths struct {
	RootDir       string
	HomeDir       string
	TmpDir        string
	WorkDir       string
	ScriptFile    string
	InputFile     string
	GitConfigFile string
}

// ValidateDeclaredEnv validates, deduplicates, and sorts owner-reviewed
// non-secret `NAME=VALUE` environment variable declarations under F7's
// empty-allowlist policy. Every entry must name a non-credential variable and
// carry a non-secret static value; os.Environ() is never consulted.
func ValidateDeclaredEnv(entries []string) ([]string, error) {
	if len(entries) > MaxDeclaredEnvVars {
		return nil, fmt.Errorf("declared_env may list at most %d entries", MaxDeclaredEnvVars)
	}
	seen := make(map[string]string, len(entries))
	for _, raw := range entries {
		trimmed := strings.TrimSpace(raw)
		name, value, hasEq := strings.Cut(trimmed, "=")
		if !hasEq {
			return nil, fmt.Errorf("declared_env entry %q must use NAME=VALUE format", raw)
		}
		name = strings.TrimSpace(name)
		if !validEnvNamePattern.MatchString(name) {
			return nil, fmt.Errorf("declared_env name %q must match ^[A-Z][A-Z0-9_]{0,63}$", name)
		}
		if reason := forbiddenEnvReason(name); reason != "" {
			return nil, fmt.Errorf("declared_env name %q is forbidden (%s)", name, reason)
		}
		if err := validateEnvValue(name, value); err != nil {
			return nil, err
		}
		if existing, dup := seen[name]; dup && existing != value {
			return nil, fmt.Errorf("declared_env defines %q with conflicting values", name)
		}
		seen[name] = value
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, name+"="+seen[name])
	}
	return out, nil
}

func validateEnvValue(name, val string) error {
	if len(val) > MaxEnvValueBytes {
		return fmt.Errorf("environment variable %q value exceeds %d bytes", name, MaxEnvValueBytes)
	}
	if !utf8.ValidString(val) || strings.IndexFunc(val, func(r rune) bool {
		return r == 0 || (unicode.IsControl(r) && r != '\t')
	}) >= 0 {
		return fmt.Errorf("environment variable %q value contains forbidden characters", name)
	}
	if approvalpreview.UnsafeText(val) {
		return fmt.Errorf("environment variable %q value looks like a credential and is forbidden on the non-secret allowlist", name)
	}
	return nil
}

func forbiddenEnvReason(name string) string {
	if _, ok := forbiddenEnvExact[name]; ok {
		return "reserved or credential sentinel"
	}
	for _, prefix := range forbiddenEnvPrefixes {
		if strings.HasPrefix(name, prefix) {
			return "forbidden prefix " + prefix
		}
	}
	for _, sub := range forbiddenEnvSubstrings {
		if strings.Contains(name, sub) {
			return "forbidden credential substring " + sub
		}
	}
	return ""
}

// BuildScrubbedEnv constructs a sandbox child's environment strictly from an
// empty slice (F7). It NEVER reads or inherits os.Environ(), so ambient host or
// orchestrator secrets cannot leak through child environment inheritance.
func BuildScrubbedEnv(paths WorkspacePaths, declaredEnv []string) ([]string, error) {
	validatedEntries, err := ValidateDeclaredEnv(declaredEnv)
	if err != nil {
		return nil, err
	}

	// Start from an empty slice — never os.Environ().
	env := make([]string, 0, 7+len(validatedEntries))
	env = append(env,
		"PATH=/usr/bin:/bin",
		"HOME="+paths.HomeDir,
		"TMPDIR="+paths.TmpDir,
		"LC_ALL=C",
		"LANG=C",
		"TURING_XTOOL_WORKSPACE="+paths.WorkDir,
		"TURING_XTOOL_INPUT_FILE="+paths.InputFile,
	)
	env = append(env, validatedEntries...)
	return env, nil
}

// WriteIsolatedGitConfig writes a read-only (0400) .gitconfig inside the
// ephemeral HOME directory that clears default credential helpers and sets
// [user] useConfigOnly = true (F7 #2).
func WriteIsolatedGitConfig(homeDir string) (string, error) {
	const isolatedGitConfig = "[credential]\n\thelper =\n[user]\n\tuseConfigOnly = true\n"
	target := filepath.Join(homeDir, ".gitconfig")
	if err := os.WriteFile(target, []byte(isolatedGitConfig), 0o400); err != nil {
		return "", fmt.Errorf("write isolated gitconfig: %w", err)
	}
	return target, nil
}

// ValidateWorkspaceGitConfig scans for any repository-local .git/config inside
// root and fails closed on non-regular files (symlinks, FIFOs, devices),
// oversized configs (>64 KiB), or forbidden credential/extraheader entries
// (F7 #2). Uses O_NONBLOCK so a planted FIFO can never block the orchestrator.
func ValidateWorkspaceGitConfig(root string) error {
	if strings.TrimSpace(root) == "" {
		return errors.New("workspace root is required")
	}
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() != "config" || filepath.Base(filepath.Dir(p)) != ".git" {
			return nil
		}
		info, statErr := os.Lstat(p)
		if statErr != nil {
			return statErr
		}
		if !info.Mode().IsRegular() {
			return errors.New("non-regular .git/config (symlink, FIFO, or device) is forbidden in sandbox workspace")
		}
		f, openErr := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if openErr != nil {
			return openErr
		}
		defer func() { _ = f.Close() }()
		fdInfo, fstatErr := f.Stat()
		if fstatErr != nil {
			return fstatErr
		}
		if !fdInfo.Mode().IsRegular() {
			return errors.New("non-regular .git/config is forbidden in sandbox workspace")
		}
		data, readErr := io.ReadAll(io.LimitReader(f, maxGitConfigReadBytes+1))
		if readErr != nil {
			return readErr
		}
		if len(data) > maxGitConfigReadBytes {
			return errors.New(".git/config exceeds 64 KiB safety ceiling in sandbox workspace")
		}
		if forbiddenGitConfigPattern.Match(data) {
			return errors.New("repository-local git credential or http extraheader config is forbidden in sandbox workspace")
		}
		return nil
	})
}
