package harness

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// EnvLookup resolves a single named environment variable without enumerating
// the entire parent process environment.
type EnvLookup func(name string) (string, bool)

// OSEnvLookup looks up a single environment variable from the current process.
func OSEnvLookup(name string) (string, bool) {
	return os.LookupEnv(name)
}

const (
	MaxAllowedEnvVars = 32
	MaxEnvValueBytes  = 16 * 1024
)

var (
	validEnvVarNamePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

	// safeBaseEnvVars are the only ambient host environment variables copied
	// into a scrubbed child environment (F7). Everything else is excluded unless
	// explicitly allowlisted on the Profile.
	safeBaseEnvVars = []string{
		"PATH",
		"HOME",
		"TMPDIR",
		"LANG",
		"LC_ALL",
		"SSL_CERT_FILE",
		"SSL_CERT_DIR",
	}

	defaultBaseEnvFallbacks = map[string]string{
		"PATH":   "/usr/local/bin:/usr/bin:/bin",
		"LANG":   "C.UTF-8",
		"LC_ALL": "C.UTF-8",
	}

	// forbiddenEnvPrefixes may NEVER be forwarded to or allowlisted for any
	// external harness child process. This prevents orchestrator/runtime token
	// exfiltration, dynamic linker injection, and Docker/SSH/Git hijacking.
	forbiddenEnvPrefixes = []string{
		"TURING_",
		"MCP_",
		"DATABASE_",
		"DB_",
		"LD_",
		"DYLD_",
		"DOCKER_",
		"SSH_",
		"GIT_",
	}

	// forbiddenEnvExact names shell, interpreter, and libc injection vectors
	// plus reserved base variables that must not appear in AllowedEnvVars.
	forbiddenEnvExact = map[string]struct{}{
		"PATH":           {},
		"HOME":           {},
		"TMPDIR":         {},
		"LANG":           {},
		"LC_ALL":         {},
		"SSL_CERT_FILE":  {},
		"SSL_CERT_DIR":   {},
		"IFS":            {},
		"ENV":            {},
		"BASH_ENV":       {},
		"CDPATH":         {},
		"SHELLOPTS":      {},
		"PS4":            {},
		"PROMPT_COMMAND": {},
		"ZDOTDIR":        {},
		"PYTHONPATH":     {},
		"PYTHONSTARTUP":  {},
		"PYTHONHOME":     {},
		"NODE_OPTIONS":   {},
		"PERL5OPT":       {},
		"RUBYOPT":        {},
		"GCONV_PATH":     {},
		"HOSTALIASES":    {},
		"LOCALDOMAIN":    {},
		"RES_OPTIONS":    {},
		"NETRC":          {},
	}

	credentialEnvSubstrings = []string{
		"KEY",
		"TOKEN",
		"SECRET",
		"PASSWORD",
		"PASSWD",
		"CREDENTIAL",
		"AUTH",
		"COOKIE",
	}
)

// IsForbiddenEnvVar reports whether name is barred from profile.AllowedEnvVars.
func IsForbiddenEnvVar(name string) bool {
	if _, exact := forbiddenEnvExact[name]; exact {
		return true
	}
	for _, prefix := range forbiddenEnvPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// IsCredentialEnvVar reports whether an allowlisted vendor env var name likely
// holds a secret so its value is automatically registered with SecretRedactor.
func IsCredentialEnvVar(name string) bool {
	upper := strings.ToUpper(name)
	for _, sub := range credentialEnvSubstrings {
		if strings.Contains(upper, sub) {
			return true
		}
	}
	return false
}

// ValidateAllowedEnvVarName validates one entry in Profile.AllowedEnvVars.
func ValidateAllowedEnvVarName(name string) error {
	if !validEnvVarNamePattern.MatchString(name) {
		return fmt.Errorf("allowed env var %q must match ^[A-Z][A-Z0-9_]{0,63}$", name)
	}
	if IsForbiddenEnvVar(name) {
		return fmt.Errorf("allowed env var %q is forbidden by F7 environment scrubbing policy", name)
	}
	return nil
}

// BuildScrubbedEnv constructs a minimal child process environment starting
// strictly from an empty map (F7). It NEVER calls os.Environ() and NEVER
// forwards TURING_*, MCP_*, DATABASE_*, or dynamic-loader variables.
//
// It returns the sorted KEY=VALUE slice and any resolved credential values so
// the caller can register them with SecretRedactor immediately.
func BuildScrubbedEnv(profile Profile, lookup EnvLookup, overrides map[string]string) ([]string, []string, error) {
	if lookup == nil {
		lookup = OSEnvLookup
	}
	envMap := make(map[string]string, len(safeBaseEnvVars)+len(profile.AllowedEnvVars)+len(overrides))
	var secrets []string

	for _, name := range safeBaseEnvVars {
		if val, ok := lookup(name); ok && isValidEnvValue(val) {
			envMap[name] = val
		} else if fallback, hasFallback := defaultBaseEnvFallbacks[name]; hasFallback {
			envMap[name] = fallback
		}
	}

	for _, name := range profile.AllowedEnvVars {
		if err := ValidateAllowedEnvVarName(name); err != nil {
			return nil, nil, err
		}
		val, ok := lookup(name)
		if !ok || val == "" {
			continue
		}
		if !isValidEnvValue(val) {
			return nil, nil, fmt.Errorf("environment variable %q contains invalid characters or exceeds size limit", name)
		}
		envMap[name] = val
		if IsCredentialEnvVar(name) {
			secrets = append(secrets, val)
		}
	}

	for name, val := range overrides {
		if !validEnvVarNamePattern.MatchString(name) {
			return nil, nil, fmt.Errorf("override env var %q is invalid", name)
		}
		for _, prefix := range forbiddenEnvPrefixes {
			if strings.HasPrefix(name, prefix) {
				return nil, nil, fmt.Errorf("override env var %q is forbidden", name)
			}
		}
		if !isValidEnvValue(val) {
			return nil, nil, fmt.Errorf("override env var %q value is invalid", name)
		}
		envMap[name] = val
		if IsCredentialEnvVar(name) && val != "" {
			secrets = append(secrets, val)
		}
	}

	keys := make([]string, 0, len(envMap))
	for k := range envMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+envMap[k])
	}
	return out, secrets, nil
}

func isValidEnvValue(val string) bool {
	if len(val) > MaxEnvValueBytes || !utf8.ValidString(val) {
		return false
	}
	return !strings.ContainsRune(val, 0)
}
