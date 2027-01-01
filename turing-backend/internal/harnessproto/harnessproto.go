// Package harnessproto holds the single shared proto-enum <-> canonical-string
// conversions for external agent harness vendors, transports, and governance
// modes used by both the orchestrator and the runtime.
package harnessproto

import (
	"fmt"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func VendorToString(vendor turingv1.AgentHarnessVendor) (string, error) {
	switch vendor {
	case turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE:
		return backendegress.HarnessVendorClaude, nil
	case turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CODEX:
		return backendegress.HarnessVendorCodex, nil
	case turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT:
		return backendegress.HarnessVendorCopilot, nil
	case turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_ANTIGRAVITY:
		return backendegress.HarnessVendorAntigravity, nil
	case turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_ACP_CUSTOM:
		return backendegress.HarnessVendorACPCustom, nil
	default:
		return "", fmt.Errorf("agent harness vendor is unsupported")
	}
}

func VendorFromString(vendor string) turingv1.AgentHarnessVendor {
	switch vendor {
	case backendegress.HarnessVendorClaude:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE
	case backendegress.HarnessVendorCodex:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CODEX
	case backendegress.HarnessVendorCopilot:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT
	case backendegress.HarnessVendorAntigravity:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_ANTIGRAVITY
	case backendegress.HarnessVendorACPCustom:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_ACP_CUSTOM
	default:
		return turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_UNSPECIFIED
	}
}

func TransportToString(transport turingv1.AgentHarnessTransport) (string, error) {
	switch transport {
	case turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO:
		return backendegress.HarnessTransportACPStdio, nil
	case turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC:
		return backendegress.HarnessTransportCLIExec, nil
	case turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_HTTP_ACP:
		return backendegress.HarnessTransportHTTPACP, nil
	default:
		return "", fmt.Errorf("agent harness transport is unsupported")
	}
}

func TransportFromString(transport string) turingv1.AgentHarnessTransport {
	switch transport {
	case backendegress.HarnessTransportACPStdio:
		return turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO
	case backendegress.HarnessTransportCLIExec:
		return turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC
	case backendegress.HarnessTransportHTTPACP:
		return turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_HTTP_ACP
	default:
		return turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_UNSPECIFIED
	}
}

// GovernanceModeToString defaults UNSPECIFIED to turing_mcp_only while
// rejecting unknown positive enum values.
func GovernanceModeToString(mode turingv1.AgentHarnessGovernanceMode) (string, error) {
	switch mode {
	case turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED,
		turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY:
		return backendegress.HarnessGovernanceTuringMCPOnly, nil
	case turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED:
		return backendegress.HarnessGovernanceHarnessManagedDisclosed, nil
	default:
		return "", fmt.Errorf("agent harness governance_mode is unsupported")
	}
}

// StrictGovernanceModeToString requires an explicit non-UNSPECIFIED mode (used
// on frozen job targets and runtime egress verification).
func StrictGovernanceModeToString(mode turingv1.AgentHarnessGovernanceMode) (string, error) {
	switch mode {
	case turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY:
		return backendegress.HarnessGovernanceTuringMCPOnly, nil
	case turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED:
		return backendegress.HarnessGovernanceHarnessManagedDisclosed, nil
	default:
		return "", fmt.Errorf("agent harness governance_mode is unsupported")
	}
}

func GovernanceModeFromString(mode string) turingv1.AgentHarnessGovernanceMode {
	switch mode {
	case backendegress.HarnessGovernanceTuringMCPOnly:
		return turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY
	case backendegress.HarnessGovernanceHarnessManagedDisclosed:
		return turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED
	default:
		return turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED
	}
}
