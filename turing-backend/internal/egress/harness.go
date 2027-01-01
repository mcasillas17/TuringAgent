package egress

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Closed agent harness vendor, transport, and governance vocabularies shared
// between the orchestrator and runtime so storage, egress decisions, routing,
// and worker enforcement always agree on exact canonical strings.
const (
	HarnessVendorClaude      = "claude"
	HarnessVendorCodex       = "codex"
	HarnessVendorCopilot     = "copilot"
	HarnessVendorAntigravity = "antigravity"
	HarnessVendorACPCustom   = "acp_custom"

	HarnessTransportACPStdio = "acp_stdio"
	HarnessTransportCLIExec  = "cli_exec"
	HarnessTransportHTTPACP  = "http_acp"

	HarnessGovernanceTuringMCPOnly           = "turing_mcp_only"
	HarnessGovernanceHarnessManagedDisclosed = "harness_managed_disclosed"

	// HarnessDefaultModelLabel is the deterministic model label disclosed and
	// persisted on harness runs when no explicit model_override is configured,
	// avoiding non-deterministic guesses across workers or host CLI defaults.
	HarnessDefaultModelLabel = "default"
)

var validHarnessProfileIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

func ValidHarnessVendor(vendor string) bool {
	switch vendor {
	case HarnessVendorClaude, HarnessVendorCodex, HarnessVendorCopilot, HarnessVendorAntigravity, HarnessVendorACPCustom:
		return true
	default:
		return false
	}
}

func ValidHarnessTransport(transport string) bool {
	switch transport {
	case HarnessTransportACPStdio, HarnessTransportCLIExec, HarnessTransportHTTPACP:
		return true
	default:
		return false
	}
}

func ValidHarnessVendorTransport(vendor, transport string) bool {
	if !ValidHarnessVendor(vendor) || !ValidHarnessTransport(transport) {
		return false
	}
	if (vendor == HarnessVendorACPCustom || vendor == HarnessVendorAntigravity) && transport == HarnessTransportCLIExec {
		return false
	}
	return true
}

func ValidHarnessGovernanceMode(mode string) bool {
	switch mode {
	case HarnessGovernanceTuringMCPOnly, HarnessGovernanceHarnessManagedDisclosed:
		return true
	default:
		return false
	}
}

func ValidateHarnessProfileID(profileID string) error {
	if !validHarnessProfileIDPattern.MatchString(profileID) {
		return fmt.Errorf("profile_id %q must match ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$", profileID)
	}
	return nil
}

func ValidateHarnessModelOverride(model string) error {
	if model == "" {
		return nil
	}
	if len(model) > 128 {
		return errors.New("model_override must be <= 128 bytes")
	}
	if strings.HasPrefix(model, "-") {
		return errors.New("model_override must not start with '-'")
	}
	if !utf8.ValidString(model) {
		return errors.New("model_override must be valid UTF-8")
	}
	for _, r := range model {
		if r == 0 || unicode.IsControl(r) || unicode.IsSpace(r) {
			return errors.New("model_override must not contain whitespace or control characters")
		}
	}
	return nil
}

// AgentHarnessEndpointHost returns the canonical destination label disclosed in
// RemoteEgressDisclosure, RunEgressDecision, transcript notices, and MEM-017
// sensitivity overrides for an external agent harness run. It names the vendor
// and host-configured profile_id only — never a shell command, host path, or
// credential.
func AgentHarnessEndpointHost(vendor, profileID string) string {
	return "harness:" + vendor + "/" + profileID
}

// AgentHarnessEndpointHostForTransport returns the canonical destination label
// for an agent harness run, appending the real remote endpoint host for
// http_acp harnesses so consent disclosures, run decisions, claim matching,
// and MEM-017 sensitivity overrides bind the actual remote recipient.
func AgentHarnessEndpointHostForTransport(vendor, profileID, transport, remoteEndpointHost string) string {
	base := AgentHarnessEndpointHost(vendor, profileID)
	if transport == HarnessTransportHTTPACP && strings.TrimSpace(remoteEndpointHost) != "" {
		return base + "@" + strings.TrimSpace(remoteEndpointHost)
	}
	return base
}

// ParseHarnessHTTPACPEndpointHost extracts the canonical host (or host:port)
// from an http_acp endpoint_url for worker advertisement without disclosing
// URL paths or credentials.
func ParseHarnessHTTPACPEndpointHost(rawURL string) (string, error) {
	parsed, err := ParseKeyedEndpoint(rawURL)
	if err != nil {
		return "", err
	}
	return parsed.Host, nil
}

// ValidateHarnessRemoteEndpointHost checks an advertised http_acp endpoint_host
// string (host or host:port, valid UTF-8, bounded, no whitespace/control/path/userinfo).
func ValidateHarnessRemoteEndpointHost(host string) error {
	if host == "" || len(host) > 255 || !utf8.ValidString(host) {
		return errors.New("endpoint_host must be 1..255 valid UTF-8 bytes")
	}
	if strings.ContainsAny(host, "/?#@\\") {
		return errors.New("endpoint_host must be a bare host or host:port")
	}
	for _, r := range host {
		if r == 0 || unicode.IsControl(r) || unicode.IsSpace(r) {
			return errors.New("endpoint_host must not contain whitespace or control characters")
		}
	}
	return nil
}
