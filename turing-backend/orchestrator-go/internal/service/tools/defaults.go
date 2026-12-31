package tools

import (
	"sort"
	"strings"
)

type policyKey struct {
	serverName string
	toolName   string
}

type PolicyDefault struct {
	ServerName string
	ToolName   string
	Policy     Policy
}

var seedPolicies = map[policyKey]Policy{
	{serverName: "system", toolName: "system.health"}: PolicySafe,
	{serverName: "system", toolName: "system.time"}:   PolicySafe,
	{serverName: "system", toolName: "system.echo"}:   PolicySafe,
	{serverName: "system", toolName: "system.info"}:   PolicySafe,
	{serverName: "files", toolName: "files.list"}:     PolicySafe,
	{serverName: "files", toolName: "files.search"}:   PolicySafe,
	{serverName: "files", toolName: "files.read"}:     PolicySafe,
	{serverName: "files", toolName: "files.create"}:   PolicyApprovalRequired,
	{serverName: "files", toolName: "files.update"}:   PolicyApprovalRequired,
}

// pseudoSeedPolicies is the same idea for the orchestrator's own pseudo-servers,
// kept in a separate table because those tools are not served by a bundled MCP
// server and must not appear in LegacyPolicyDefaults — that list is the rollout
// fallback for a worker that reports no capabilities, and a worker cannot serve
// a tool the orchestrator dispatches for it.
//
// Reading the user's own memory is safe: it leaves the vault, and every
// conversation, exactly as it found it. memory.remember is deliberately absent,
// so it falls to the unknown default and stops to ask — writing a proposal into
// the user's vault is a change to what Turing believes about them.
//
// Delegating is safe for the same reason: it causes no side effect by itself.
// The specialist's tools are already narrowed to its grant, its own writes
// stop for their own approvals, and every delegation is visible.
var pseudoSeedPolicies = map[policyKey]Policy{
	{serverName: "memory", toolName: "memory.search"}:       PolicySafe,
	{serverName: "memory", toolName: "memory.read"}:         PolicySafe,
	{serverName: "team", toolName: "team.delegate"}:         PolicySafe,
	{serverName: "team", toolName: "team.ask"}:              PolicySafe,
	{serverName: "skills", toolName: "skills.get_revision"}: PolicySafe,
}

// DefaultPolicyFor assigns an orchestrator-owned policy to a tool when it is
// first discovered. Unknown tools require approval and are never assumed safe.
func DefaultPolicyFor(serverName string, toolName string) Policy {
	if permanentlyDisabled(serverName, toolName) {
		return PolicyDisabled
	}

	if policy, ok := seedPolicies[policyKey{serverName: serverName, toolName: toolName}]; ok {
		return policy
	}
	if policy, ok := pseudoSeedPolicies[policyKey{serverName: serverName, toolName: toolName}]; ok {
		return policy
	}
	return PolicyApprovalRequired
}

func BundledServerForTool(toolName string) (string, bool) {
	switch {
	case strings.HasPrefix(toolName, "system."):
		return "system", true
	case strings.HasPrefix(toolName, "files."):
		return "files", true
	case toolName == "skills_list" || toolName == "skill_view" || strings.HasPrefix(strings.ToLower(toolName), "skills."):
		return "skills", true
	case strings.HasPrefix(toolName, "github."):
		return "integrations", true
	case strings.HasPrefix(toolName, "gmail."):
		return "integrations", true
	case strings.HasPrefix(toolName, "gcal."):
		return "integrations", true
	case strings.HasPrefix(toolName, "gdrive."):
		return "integrations", true
	case strings.HasPrefix(toolName, "imap."):
		return "integrations", true
	case strings.HasPrefix(toolName, "caldav."):
		return "integrations", true
	case strings.HasPrefix(toolName, "notion."):
		return "integrations", true
	case strings.HasPrefix(toolName, "m365."):
		return "integrations", true
	case strings.HasPrefix(toolName, "slack."):
		return "integrations", true
	case strings.HasPrefix(toolName, "webhooks."):
		return "webhooks", true
	case strings.HasPrefix(toolName, "memory."):
		return "memory", true
	// Case-insensitive, like the orchestrator's team-name collision check: a
	// third-party Team.Delegate would sit beside team.delegate as surely as a
	// lowercase one.
	case strings.HasPrefix(strings.ToLower(toolName), "team."):
		return "team", true
	case strings.HasPrefix(strings.ToLower(toolName), "web."):
		return "web", true
	case strings.HasPrefix(strings.ToLower(toolName), "a2a."):
		return "a2a", true
	case strings.HasPrefix(strings.ToLower(toolName), "xtools."):
		return "xtools", true
	}

	for key := range seedPolicies {
		if key.toolName == toolName {
			return key.serverName, true
		}
	}
	return "", false
}

// readOnlyTools names the tools whose failure the runtime may treat as
// recoverable, because nothing was changed by attempting them. It is a separate
// question from the policy: a user who raises memory.search to
// approval_required has changed when Turing may look, not what looking does.
var readOnlyTools = map[policyKey]bool{
	{serverName: "integrations", toolName: "github.list_issues"}:       true,
	{serverName: "integrations", toolName: "github.get_issue"}:         true,
	{serverName: "integrations", toolName: "github.get_file"}:          true,
	{serverName: "integrations", toolName: "gmail.list_messages"}:      true,
	{serverName: "integrations", toolName: "gmail.get_message"}:        true,
	{serverName: "integrations", toolName: "gcal.list_calendars"}:      true,
	{serverName: "integrations", toolName: "gcal.list_events"}:         true,
	{serverName: "integrations", toolName: "gcal.get_event"}:           true,
	{serverName: "integrations", toolName: "gdrive.list_files"}:        true,
	{serverName: "integrations", toolName: "gdrive.get_file_metadata"}: true,
	{serverName: "integrations", toolName: "gdrive.read_file_text"}:    true,
	{serverName: "integrations", toolName: "imap.list_messages"}:       true,
	{serverName: "integrations", toolName: "imap.get_message"}:         true,
	{serverName: "integrations", toolName: "caldav.list_calendars"}:    true,
	{serverName: "integrations", toolName: "caldav.list_events"}:       true,
	{serverName: "integrations", toolName: "caldav.get_event"}:         true,
	{serverName: "integrations", toolName: "notion.search"}:            true,
	{serverName: "integrations", toolName: "notion.get_page"}:          true,
	{serverName: "integrations", toolName: "m365.list_messages"}:       true,
	{serverName: "integrations", toolName: "m365.get_message"}:         true,
	{serverName: "integrations", toolName: "m365.list_events"}:         true,
	{serverName: "integrations", toolName: "m365.get_event"}:           true,
	{serverName: "integrations", toolName: "m365.list_files"}:          true,
	{serverName: "integrations", toolName: "m365.read_file_text"}:      true,
	{serverName: "integrations", toolName: "slack.list_channels"}:      true,
	{serverName: "integrations", toolName: "slack.search_messages"}:    true,
	{serverName: "integrations", toolName: "slack.read_thread"}:        true,
	{serverName: "memory", toolName: "memory.search"}:                  true,
	{serverName: "memory", toolName: "memory.read"}:                    true,
	{serverName: "web", toolName: "web.search"}:                        true,
	{serverName: "web", toolName: "web.fetch"}:                         true,
	{serverName: "skills", toolName: "skills.get_revision"}:            true,
}

func ToolReadOnly(serverName, toolName string) bool {
	return readOnlyTools[policyKey{serverName: serverName, toolName: toolName}]
}

func BundledToolRequiresApproval(serverName string, toolName string) bool {
	return seedPolicies[policyKey{serverName: serverName, toolName: toolName}] == PolicyApprovalRequired
}

func permanentlyDisabled(serverName string, toolName string) bool {
	return serverName == "files" && (toolName == "files.delete" || toolName == "files.move")
}

// UnattendedReadTools is the fixed, fail-closed ceiling on tools a PRO-001
// automatic watch run may ever be offered (spec §7). Exact (server, tool)
// pairs only: no wildcard, no prefix match, and no third-party server.
var unattendedReadTools = []PolicyDefault{
	{ServerName: "files", ToolName: "files.list", Policy: PolicySafe},
	{ServerName: "files", ToolName: "files.read", Policy: PolicySafe},
	{ServerName: "files", ToolName: "files.search", Policy: PolicySafe},
	{ServerName: "system", ToolName: "system.echo", Policy: PolicySafe},
	{ServerName: "system", ToolName: "system.health", Policy: PolicySafe},
	{ServerName: "system", ToolName: "system.info", Policy: PolicySafe},
	{ServerName: "system", ToolName: "system.time", Policy: PolicySafe},
}

var unattendedReadToolSet = func() map[policyKey]bool {
	set := make(map[policyKey]bool, len(unattendedReadTools))
	for _, entry := range unattendedReadTools {
		set[policyKey{serverName: entry.ServerName, toolName: entry.ToolName}] = true
	}
	return set
}()

// UnattendedReadTools returns a copy of the exact (server, tool) pairs
// permitted on an automatic proactive watch run.
func UnattendedReadTools() []PolicyDefault {
	out := make([]PolicyDefault, len(unattendedReadTools))
	copy(out, unattendedReadTools)
	return out
}

// IsUnattendedReadTool reports whether (serverName, toolName) is in the fixed
// unattended read-only ceiling.
func IsUnattendedReadTool(serverName, toolName string) bool {
	return unattendedReadToolSet[policyKey{serverName: serverName, toolName: toolName}]
}

func LegacyPolicyDefaults() []PolicyDefault {
	defaults := make([]PolicyDefault, 0, len(seedPolicies))
	for key, policy := range seedPolicies {
		defaults = append(defaults, PolicyDefault{ServerName: key.serverName, ToolName: key.toolName, Policy: policy})
	}
	sort.Slice(defaults, func(i int, j int) bool {
		if defaults[i].ServerName == defaults[j].ServerName {
			return defaults[i].ToolName < defaults[j].ToolName
		}
		return defaults[i].ServerName < defaults[j].ServerName
	})
	return defaults
}
