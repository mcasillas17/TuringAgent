package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// LookPathFunc abstracts exec.LookPath for deterministic testing and host
// binary discovery.
type LookPathFunc func(file string) (string, error)

// Profile defines one host-operator-configured external agent harness.
type Profile struct {
	ProfileID             string        `json:"profile_id"`
	Vendor                Vendor        `json:"vendor"`
	DisplayName           string        `json:"display_name"`
	Transport             Transport     `json:"transport"`
	Command               string        `json:"command,omitempty"`
	FixedArgs             []string      `json:"fixed_args,omitempty"`
	EndpointURL           string        `json:"endpoint_url,omitempty"`
	EndpointAuthEnvVar    string        `json:"endpoint_auth_env_var,omitempty"`
	AllowedEnvVars        []string      `json:"allowed_env_vars,omitempty"`
	DefaultModel          string        `json:"default_model,omitempty"`
	SupportsTuringMCPOnly bool          `json:"supports_turing_mcp_only"`
	WorkDir               string        `json:"work_dir,omitempty"`
	Timeout               time.Duration `json:"-"`
	TimeoutMS             int64         `json:"timeout_ms,omitempty"`
}

// Clone returns a deep copy of p so registry callers cannot mutate internal
// slices.
func (p Profile) Clone() Profile {
	cp := p
	if p.FixedArgs != nil {
		cp.FixedArgs = append([]string(nil), p.FixedArgs...)
	}
	if p.AllowedEnvVars != nil {
		cp.AllowedEnvVars = append([]string(nil), p.AllowedEnvVars...)
	}
	return cp
}

// EffectiveTimeout returns Timeout (falling back to TimeoutMS if Timeout is 0).
func (p Profile) EffectiveTimeout() time.Duration {
	if p.Timeout > 0 {
		return p.Timeout
	}
	if p.TimeoutMS > 0 {
		return time.Duration(p.TimeoutMS) * time.Millisecond
	}
	return 0
}

var (
	// forbiddenShellBinaries are never allowed as a harness Command so profiles
	// cannot wrap arbitrary shell pipelines (e.g., sh -c, bash -c, env sh -c).
	forbiddenShellBinaries = map[string]struct{}{
		"sh":         {},
		"bash":       {},
		"zsh":        {},
		"dash":       {},
		"ash":        {},
		"ksh":        {},
		"csh":        {},
		"tcsh":       {},
		"fish":       {},
		"cmd":        {},
		"cmd.exe":    {},
		"powershell": {},
		"pwsh":       {},
		"env":        {},
	}

	shellMetachars = ";&|`$()<>*?'\"\n\r\t "
)

// Validate performs strict validation of p without spawning any process.
func (p Profile) Validate() error {
	if !validIdentifierPattern.MatchString(p.ProfileID) {
		return fmt.Errorf("profile_id %q must match ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$", p.ProfileID)
	}
	if !p.Vendor.Valid() {
		return fmt.Errorf("profile %q: unsupported vendor %q", p.ProfileID, p.Vendor)
	}
	if strings.TrimSpace(p.DisplayName) == "" {
		return fmt.Errorf("profile %q: display_name is required", p.ProfileID)
	}
	if !utf8.ValidString(p.DisplayName) || len(p.DisplayName) > 128 {
		return fmt.Errorf("profile %q: display_name must be valid UTF-8 and <= 128 bytes", p.ProfileID)
	}
	if !p.Transport.Valid() {
		return fmt.Errorf("profile %q: unsupported transport %q", p.ProfileID, p.Transport)
	}
	if (p.Vendor == VendorACPCustom || p.Vendor == VendorAntigravity) && p.Transport == TransportCLIExec {
		return fmt.Errorf("profile %q: vendor %q requires acp_stdio or http_acp transport", p.ProfileID, p.Vendor)
	}

	switch p.Transport {
	case TransportACPStdio, TransportCLIExec:
		if strings.TrimSpace(p.EndpointURL) != "" {
			return fmt.Errorf("profile %q: endpoint_url must be empty for %q transport", p.ProfileID, p.Transport)
		}
		if err := validateCommandSpec(p.Command); err != nil {
			return fmt.Errorf("profile %q: command: %w", p.ProfileID, err)
		}
		if err := validateFixedArgs(p.FixedArgs); err != nil {
			return fmt.Errorf("profile %q: fixed_args: %w", p.ProfileID, err)
		}
	case TransportHTTPACP:
		if strings.TrimSpace(p.Command) != "" {
			return fmt.Errorf("profile %q: command must be empty for http_acp transport", p.ProfileID)
		}
		if len(p.FixedArgs) > 0 {
			return fmt.Errorf("profile %q: fixed_args must be empty for http_acp transport", p.ProfileID)
		}
		if _, err := egress.ParseKeyedEndpoint(p.EndpointURL); err != nil {
			return fmt.Errorf("profile %q: endpoint_url: %w", p.ProfileID, err)
		}
		if p.EndpointAuthEnvVar != "" {
			if err := ValidateAllowedEnvVarName(p.EndpointAuthEnvVar); err != nil {
				return fmt.Errorf("profile %q: endpoint_auth_env_var: %w", p.ProfileID, err)
			}
		}
	}

	if len(p.AllowedEnvVars) > MaxAllowedEnvVars {
		return fmt.Errorf("profile %q: allowed_env_vars exceeds limit of %d", p.ProfileID, MaxAllowedEnvVars)
	}
	seenEnv := make(map[string]struct{}, len(p.AllowedEnvVars))
	for _, name := range p.AllowedEnvVars {
		if err := ValidateAllowedEnvVarName(name); err != nil {
			return fmt.Errorf("profile %q: %w", p.ProfileID, err)
		}
		if _, dup := seenEnv[name]; dup {
			return fmt.Errorf("profile %q: duplicate allowed_env_var %q", p.ProfileID, name)
		}
		seenEnv[name] = struct{}{}
	}

	if p.DefaultModel != "" {
		if err := validateModelName(p.DefaultModel); err != nil {
			return fmt.Errorf("profile %q: default_model: %w", p.ProfileID, err)
		}
	}

	if p.WorkDir != "" {
		if err := ValidateWorkDir(p.WorkDir); err != nil {
			return fmt.Errorf("profile %q: work_dir: %w", p.ProfileID, err)
		}
	}

	if p.Timeout < 0 || p.TimeoutMS < 0 {
		return fmt.Errorf("profile %q: timeout must not be negative", p.ProfileID)
	}
	if p.Timeout > 0 && p.TimeoutMS > 0 && p.Timeout != time.Duration(p.TimeoutMS)*time.Millisecond {
		return fmt.Errorf("profile %q: conflicting timeout and timeout_ms values", p.ProfileID)
	}
	effectiveTimeout := p.EffectiveTimeout()
	if effectiveTimeout > MaxHarnessTimeout {
		return fmt.Errorf("profile %q: timeout %s exceeds maximum %s", p.ProfileID, effectiveTimeout, MaxHarnessTimeout)
	}
	return nil
}

// ResolveCommand validates and resolves p.Command to an absolute, non-directory
// executable path using lookPath (defaulting to exec.LookPath).
func (p Profile) ResolveCommand(lookPath LookPathFunc) (string, error) {
	if err := validateCommandSpec(p.Command); err != nil {
		return "", err
	}
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	resolved := p.Command
	if !filepath.IsAbs(resolved) {
		found, err := lookPath(resolved)
		if err != nil {
			return "", fmt.Errorf("resolve harness command %q: %w", resolved, err)
		}
		resolved = found
	}
	resolved = filepath.Clean(resolved)
	if !filepath.IsAbs(resolved) {
		return "", fmt.Errorf("resolved harness command %q is not an absolute path", resolved)
	}
	base := strings.ToLower(filepath.Base(resolved))
	if _, forbidden := forbiddenShellBinaries[base]; forbidden {
		return "", fmt.Errorf("shell wrapper binary %q is forbidden", base)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("stat harness command %q: %w", resolved, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("harness command %q is a directory", resolved)
	}
	return resolved, nil
}

// ValidateWithLookup validates p and verifies its command resolves on the host
// (for stdio/exec transports).
func (p Profile) ValidateWithLookup(lookPath LookPathFunc) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.Transport == TransportACPStdio || p.Transport == TransportCLIExec {
		if _, err := p.ResolveCommand(lookPath); err != nil {
			return fmt.Errorf("profile %q: %w", p.ProfileID, err)
		}
	}
	return nil
}

func validateCommandSpec(command string) error {
	if command == "" {
		return errors.New("command is required")
	}
	if command != strings.TrimSpace(command) {
		return errors.New("command must not have leading or trailing whitespace")
	}
	if !utf8.ValidString(command) || len(command) > 1024 {
		return errors.New("command must be valid UTF-8 and <= 1024 bytes")
	}
	if strings.ContainsAny(command, shellMetachars) {
		return errors.New("command contains forbidden shell metacharacters or whitespace")
	}
	for _, r := range command {
		if r == 0 || unicode.IsControl(r) {
			return errors.New("command contains control characters")
		}
	}
	if !filepath.IsAbs(command) {
		if strings.ContainsAny(command, `/\`) || command == "." || command == ".." {
			return errors.New("command must be an absolute path or bare executable name")
		}
	} else if filepath.Clean(command) != command {
		return errors.New("absolute command path must be clean")
	}
	base := strings.ToLower(filepath.Base(command))
	if _, forbidden := forbiddenShellBinaries[base]; forbidden {
		return fmt.Errorf("shell wrapper binary %q is forbidden", base)
	}
	return nil
}

func validateFixedArgs(args []string) error {
	if len(args) > 64 {
		return errors.New("fixed_args exceeds 64 entries")
	}
	for i, arg := range args {
		if !utf8.ValidString(arg) || len(arg) > 2048 {
			return fmt.Errorf("fixed_args[%d] must be valid UTF-8 and <= 2048 bytes", i)
		}
		for _, r := range arg {
			if r == 0 || r == '\n' || r == '\r' {
				return fmt.Errorf("fixed_args[%d] contains forbidden control characters", i)
			}
		}
		lower := strings.ToLower(filepath.Base(arg))
		if _, isShell := forbiddenShellBinaries[lower]; isShell && i+1 < len(args) && isShellCommandFlag(args[i+1]) {
			return fmt.Errorf("fixed_args[%d] contains forbidden shell wrapper invocation", i)
		}
	}
	return nil
}

// isShellCommandFlag matches -c, combined short flags such as -lc / -ec, and
// Windows cmd /c invocations.
func isShellCommandFlag(arg string) bool {
	if strings.EqualFold(arg, "/c") || arg == "-c" || arg == "--command" {
		return true
	}
	if len(arg) >= 2 && arg[0] == '-' && arg[1] != '-' {
		return strings.ContainsRune(arg[1:], 'c')
	}
	return false
}

// ValidateWorkDir checks that dir is a clean, non-root, existing, non-symlink
// directory (also rejecting symlinked intermediate directories while allowing
// macOS's standard OS-level /var, /tmp, and /etc root symlinks).
func ValidateWorkDir(dir string) error {
	if dir == "" {
		return errors.New("work_dir is empty")
	}
	if !utf8.ValidString(dir) || strings.ContainsRune(dir, 0) {
		return errors.New("work_dir contains invalid characters")
	}
	clean := filepath.Clean(dir)
	if !filepath.IsAbs(clean) || clean == "/" {
		return errors.New("work_dir must be a non-root absolute path")
	}
	if clean != dir {
		return fmt.Errorf("work_dir %q must be clean (no trailing slashes or '..' segments)", dir)
	}
	info, err := os.Lstat(clean)
	if err != nil {
		return fmt.Errorf("stat work_dir: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("work_dir must not be a symlink")
	}
	if !info.IsDir() {
		return errors.New("work_dir must be a directory")
	}
	// Walk every ancestor component to reject intermediate symlinks.
	parts := strings.Split(strings.TrimPrefix(clean, string(filepath.Separator)), string(filepath.Separator))
	cur := string(filepath.Separator)
	for idx, part := range parts {
		if part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		compInfo, lerr := os.Lstat(cur)
		if lerr != nil {
			return fmt.Errorf("stat work_dir component: %w", lerr)
		}
		if compInfo.Mode()&os.ModeSymlink != 0 {
			if idx == 0 && isDarwinSystemRootSymlink(cur) {
				continue
			}
			return fmt.Errorf("work_dir path component %q must not be a symlink", cur)
		}
	}
	return nil
}

func isDarwinSystemRootSymlink(path string) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	switch path {
	case "/var", "/tmp", "/etc":
		return true
	default:
		return false
	}
}

// ParseProfilesJSON parses a strict JSON array of host-configured harness
// Profiles, normalizing Timeout from timeout_ms and rejecting duplicates or
// invalid definitions.
func ParseProfilesJSON(raw string) ([]Profile, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
	dec.DisallowUnknownFields()
	var profiles []Profile
	if err := dec.Decode(&profiles); err != nil {
		return nil, fmt.Errorf("parse harness profiles JSON: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, errors.New("parse harness profiles JSON: unexpected trailing data")
	}
	seen := make(map[string]struct{}, len(profiles))
	out := make([]Profile, 0, len(profiles))
	for i := range profiles {
		p := profiles[i]
		if p.TimeoutMS > 0 {
			p.Timeout = time.Duration(p.TimeoutMS) * time.Millisecond
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		key := strings.ToLower(p.ProfileID)
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("duplicate harness profile_id %q", p.ProfileID)
		}
		seen[key] = struct{}{}
		out = append(out, p)
	}
	return out, nil
}

// DetectedHarness describes one vendor CLI binary discovered on the host
// without executing it.
type DetectedHarness struct {
	Vendor                Vendor
	BinaryName            string
	ResolvedPath          string
	DisplayName           string
	SuggestedProfileID    string
	DefaultTransport      Transport
	DefaultFixedArgs      []string
	DefaultEnvVars        []string
	SupportsTuringMCPOnly bool
}

type detectCandidate struct {
	vendor                Vendor
	binaries              []string
	displayName           string
	profileID             string
	transport             Transport
	fixedArgs             []string
	defaultEnvs           []string
	supportsTuringMCPOnly bool
}

var detectCandidates = []detectCandidate{
	{
		vendor:                VendorClaude,
		binaries:              []string{"claude"},
		displayName:           "Claude Code",
		profileID:             "claude-local",
		transport:             TransportCLIExec,
		defaultEnvs:           []string{"ANTHROPIC_API_KEY", "CLAUDE_CONFIG_DIR", "XDG_CONFIG_HOME"},
		supportsTuringMCPOnly: true,
	},
	{
		vendor:                VendorCodex,
		binaries:              []string{"codex"},
		displayName:           "OpenAI Codex",
		profileID:             "codex-local",
		transport:             TransportCLIExec,
		defaultEnvs:           []string{"CODEX_API_KEY", "OPENAI_API_KEY", "CODEX_HOME", "XDG_CONFIG_HOME"},
		supportsTuringMCPOnly: true,
	},
	{
		vendor:                VendorCopilot,
		binaries:              []string{"copilot"},
		displayName:           "GitHub Copilot",
		profileID:             "copilot-local",
		transport:             TransportACPStdio,
		fixedArgs:             []string{"--acp", "--disable-builtin-mcps", "--no-custom-instructions"},
		defaultEnvs:           []string{"GITHUB_TOKEN", "GH_TOKEN", "COPILOT_GITHUB_TOKEN", "XDG_CONFIG_HOME"},
		supportsTuringMCPOnly: true,
	},
	{
		vendor:                VendorAntigravity,
		binaries:              []string{"antigravity"},
		displayName:           "Antigravity",
		profileID:             "antigravity-local",
		transport:             TransportACPStdio,
		fixedArgs:             []string{"--acp"},
		defaultEnvs:           []string{"ANTIGRAVITY_API_KEY", "GEMINI_API_KEY", "XDG_CONFIG_HOME"},
		supportsTuringMCPOnly: true,
	},
}

// DetectInstalledHarnesses probes PATH (via lookPath, defaulting to
// exec.LookPath) for known external harness binaries without ever executing
// them.
func DetectInstalledHarnesses(lookPath func(string) (string, error)) []DetectedHarness {
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	detected := make([]DetectedHarness, 0, len(detectCandidates))
	for _, cand := range detectCandidates {
		for _, bin := range cand.binaries {
			resolved, err := lookPath(bin)
			if err != nil || strings.TrimSpace(resolved) == "" {
				continue
			}
			clean := filepath.Clean(resolved)
			if !filepath.IsAbs(clean) {
				continue
			}
			detected = append(detected, DetectedHarness{
				Vendor:                cand.vendor,
				BinaryName:            bin,
				ResolvedPath:          clean,
				DisplayName:           cand.displayName,
				SuggestedProfileID:    cand.profileID,
				DefaultTransport:      cand.transport,
				DefaultFixedArgs:      append([]string(nil), cand.fixedArgs...),
				DefaultEnvVars:        append([]string(nil), cand.defaultEnvs...),
				SupportsTuringMCPOnly: cand.supportsTuringMCPOnly,
			})
			break
		}
	}
	return detected
}

// DefaultProfile converts a DetectedHarness into a ready-to-use, validated
// Profile preserving honest governance support capabilities.
func (d DetectedHarness) DefaultProfile() Profile {
	return Profile{
		ProfileID:             d.SuggestedProfileID,
		Vendor:                d.Vendor,
		DisplayName:           d.DisplayName,
		Transport:             d.DefaultTransport,
		Command:               d.ResolvedPath,
		FixedArgs:             append([]string(nil), d.DefaultFixedArgs...),
		AllowedEnvVars:        append([]string(nil), d.DefaultEnvVars...),
		SupportsTuringMCPOnly: d.SupportsTuringMCPOnly,
		Timeout:               DefaultHarnessTimeout,
	}
}
