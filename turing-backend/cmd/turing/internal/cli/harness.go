package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessprofile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

var validHarnessBridgeToolName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,127}$`)

func (e Env) harness(_ context.Context, args []string) int {
	if len(args) == 0 {
		return e.usageError("usage: ./turing harness <detect|status> (run ./turing help)")
	}
	switch args[0] {
	case "detect":
		return e.harnessDetect(args[1:])
	case "status":
		return e.harnessStatus(args[1:])
	default:
		return e.usageError("unknown harness subcommand; run ./turing harness detect [--json] or ./turing harness status")
	}
}

// parseHarnessEnabled matches orchestrator-go's strict boolValue contract:
// only exact "", "false", or "true" are valid.
func parseHarnessEnabled(raw string) (enabled bool, malformed bool) {
	switch raw {
	case "", "false":
		return false, false
	case "true":
		return true, false
	default:
		return false, true
	}
}

func (e Env) harnessDetect(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		default:
			return e.usageError("usage: ./turing harness detect [--json]")
		}
	}

	detected := harnessprofile.DetectInstalledHarnesses(e.LookPath)
	profiles := make([]harnessprofile.Profile, 0, len(detected))
	for _, item := range detected {
		profiles = append(profiles, item.DefaultProfile())
	}

	if asJSON {
		enc := json.NewEncoder(e.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(profiles); err != nil {
			return e.fail("encode detected harness profiles: %v", err)
		}
		return 0
	}

	if len(detected) == 0 {
		_, _ = io.WriteString(e.Stdout, "No external agent harness CLIs found on PATH (checked: claude, codex, copilot, antigravity).\n")
		_, _ = io.WriteString(e.Stdout, "Install a supported CLI or configure TURING_HARNESS_PROFILES_JSON manually, then enable TURING_AGENT_HARNESS_ENABLED=true.\n")
		return 0
	}

	_, _ = fmt.Fprintf(e.Stdout, "Detected %d external agent harness CLI(s) on this machine:\n\n", len(detected))
	for _, item := range detected {
		_, _ = fmt.Fprintf(e.Stdout, "  - %-14s vendor=%-11s transport=%-9s profile_id=%-17s path=%s\n",
			item.DisplayName,
			item.Vendor,
			item.DefaultTransport,
			item.SuggestedProfileID,
			item.ResolvedPath,
		)
	}
	raw, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return e.fail("encode example harness profiles: %v", err)
	}
	_, _ = io.WriteString(e.Stdout, "\nExample TURING_HARNESS_PROFILES_JSON (or run `go run ./cmd/turing-harness-worker --auto-detect`):\n")
	_, _ = io.WriteString(e.Stdout, string(raw)+"\n")
	_, _ = io.WriteString(e.Stdout, "\nEnable harness routing in turing-backend/.env with:\n  TURING_AGENT_HARNESS_ENABLED=true\n")
	return 0
}

func (e Env) harnessStatus(args []string) int {
	if code, ok := e.parseFlags(e.flagSet("harness status"), args); !ok {
		return code
	}
	file, err := e.readDotEnv()
	if err != nil {
		return e.fail("%v", err)
	}

	failed := false
	rawEnabled := envValue(file, "TURING_AGENT_HARNESS_ENABLED")
	enabled, enabledMalformed := parseHarnessEnabled(rawEnabled)
	switch {
	case enabledMalformed:
		failed = true
		_, _ = fmt.Fprintln(e.Stdout, "Routing:     INVALID (TURING_AGENT_HARNESS_ENABLED must be true or false)")
	case enabled:
		_, _ = fmt.Fprintln(e.Stdout, "Routing:     on (TURING_AGENT_HARNESS_ENABLED=true)")
	case rawEnabled == "":
		_, _ = fmt.Fprintln(e.Stdout, "Routing:     off (TURING_AGENT_HARNESS_ENABLED unset; default false)")
	default:
		_, _ = fmt.Fprintln(e.Stdout, "Routing:     off (TURING_AGENT_HARNESS_ENABLED=false)")
	}

	profiles, parseErr := harnessprofile.ParseProfilesJSON(envValue(file, "TURING_HARNESS_PROFILES_JSON"))
	configuredByVendor := make(map[string][]string)
	if parseErr != nil {
		failed = true
		_, _ = fmt.Fprintf(e.Stdout, "Profiles:    INVALID (%s)\n", oneLine(parseErr.Error()))
	} else {
		_, _ = fmt.Fprintf(e.Stdout, "Profiles:    %d configured\n", len(profiles))
		if len(profiles) == 0 && enabled {
			_, _ = fmt.Fprintln(e.Stdout, "             warning: TURING_AGENT_HARNESS_ENABLED=true, but no profiles are configured in TURING_HARNESS_PROFILES_JSON")
		}
		for _, p := range profiles {
			vendor := string(p.Vendor)
			configuredByVendor[vendor] = append(configuredByVendor[vendor], p.ProfileID)
			model := p.DefaultModel
			if strings.TrimSpace(model) == "" {
				model = "(default)"
			}
			targetStatus := describeHarnessProfileTarget(p, e.LookPath)
			_, _ = fmt.Fprintf(e.Stdout, "  - %-18s vendor=%-11s transport=%-9s default_model=%-18s turing_mcp_only=%-5t %s\n",
				p.ProfileID,
				p.Vendor,
				p.Transport,
				model,
				p.SupportsTuringMCPOnly,
				targetStatus,
			)
		}
	}

	bridgeLine, bridgeMalformed := e.describeHarnessMCPBridge(file)
	_, _ = fmt.Fprintf(e.Stdout, "MCP bridge:  %s\n", bridgeLine)
	if bridgeMalformed && enabled {
		failed = true
	}

	detected := harnessprofile.DetectInstalledHarnesses(e.LookPath)
	if len(detected) == 0 {
		_, _ = fmt.Fprintln(e.Stdout, "Host CLIs:   none found on PATH (checked: claude, codex, copilot, antigravity)")
	} else {
		_, _ = fmt.Fprintf(e.Stdout, "Host CLIs:   %d detected on PATH\n", len(detected))
		for _, item := range detected {
			if ids := configuredByVendor[string(item.Vendor)]; len(ids) > 0 {
				_, _ = fmt.Fprintf(e.Stdout, "  - %-14s (%s) configured (%s)\n",
					item.DisplayName, item.BinaryName, strings.Join(ids, ", "))
			} else {
				_, _ = fmt.Fprintf(e.Stdout, "  - %-14s (%s) available to add (suggested profile_id=%s; run ./turing harness detect)\n",
					item.DisplayName, item.BinaryName, item.SuggestedProfileID)
			}
		}
	}

	if failed {
		return 1
	}
	return 0
}

func describeHarnessProfileTarget(p harnessprofile.Profile, lookPath func(string) (string, error)) string {
	if string(p.Transport) == "http_acp" {
		ep, _ := egress.ParseKeyedEndpoint(p.EndpointURL)
		return fmt.Sprintf("endpoint=valid (%s)", ep.Host)
	}
	if _, err := p.ResolveCommand(lookPath); err == nil {
		return "command=resolved"
	}
	return "command=not found on PATH"
}

func (e Env) readHarnessMCPBridgeSettings(file *envfile.File) (bridgeURL, bridgeToken, bridgeToolsRaw, source string) {
	dotURL := strings.TrimSpace(envValue(file, "TURING_HARNESS_MCP_BRIDGE_URL"))
	dotToken := strings.TrimSpace(envValue(file, "TURING_HARNESS_MCP_BRIDGE_TOKEN"))
	dotTools := strings.TrimSpace(envValue(file, "TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS"))
	if dotURL != "" || dotToken != "" || dotTools != "" {
		return dotURL, dotToken, dotTools, ".env"
	}
	if e.Getenv == nil {
		return "", "", "", ""
	}
	envURL := strings.TrimSpace(e.Getenv("TURING_HARNESS_MCP_BRIDGE_URL"))
	envToken := strings.TrimSpace(e.Getenv("TURING_HARNESS_MCP_BRIDGE_TOKEN"))
	envTools := strings.TrimSpace(e.Getenv("TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS"))
	if envURL != "" || envToken != "" || envTools != "" {
		return envURL, envToken, envTools, "shell env"
	}
	return "", "", "", ""
}

func (e Env) describeHarnessMCPBridge(file *envfile.File) (summary string, malformed bool) {
	bridgeURL, bridgeToken, bridgeToolsRaw, source := e.readHarnessMCPBridgeSettings(file)
	if source == "" {
		return "not configured", false
	}

	var parts []string
	if bridgeURL == "" {
		malformed = true
		parts = append(parts, "url=missing")
	} else if ep, err := egress.ParseLocalEndpoint(bridgeURL); err != nil {
		malformed = true
		parts = append(parts, "url=invalid")
	} else {
		parts = append(parts, "host="+ep.Host)
	}

	if bridgeToken == "" {
		malformed = true
		parts = append(parts, "token=missing")
	} else if !isCleanSingleLineBridgeToken(bridgeToken) {
		malformed = true
		parts = append(parts, "token=invalid")
	} else {
		parts = append(parts, "token=set")
	}

	var tools []string
	invalidTool := false
	for _, part := range strings.Split(bridgeToolsRaw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if !validHarnessBridgeToolName.MatchString(trimmed) {
			invalidTool = true
			continue
		}
		tools = append(tools, trimmed)
	}
	switch {
	case invalidTool:
		malformed = true
		parts = append(parts, "allowed_tools=invalid")
	case len(tools) == 0:
		malformed = true
		parts = append(parts, "allowed_tools=0 (missing)")
	default:
		parts = append(parts, fmt.Sprintf("allowed_tools=%d", len(tools)))
	}

	details := "from " + source + "; " + strings.Join(parts, ", ")
	if malformed {
		return "malformed (" + details + ")", true
	}
	return "configured (" + details + ")", false
}

func isCleanSingleLineBridgeToken(value string) bool {
	if value == "" || len(value) > 4096 || !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if r == 0 || unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}
