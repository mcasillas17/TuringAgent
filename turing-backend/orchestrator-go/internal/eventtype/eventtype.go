package eventtype

import "strings"

// AttentionChanged is the Needs-you queue's live hint. It is minted by the bus
// for global updates and never persisted.
const AttentionChanged = "attention.changed"

// canonicalNames is the single closed list of every canonical event type name
// this build recognizes. Both the public read boundary (service/events) and
// the bounded legacy event scrub (repository) resolve stored type strings
// through this table so neither can drift from the other.
var canonicalNames = []string{
	"message.started",
	"message.delta",
	"message.completed",
	"agent.run.queued",
	"agent.run.started",
	"agent.run.step",
	"agent.run.completed",
	"agent.run.failed",
	"agent.run.cancelled",
	"agent.run.state_changed",
	"tool.call.started",
	"tool.call.completed",
	"tool.call.failed",
	"tool.call.denied",
	"approval.requested",
	"approval.approved",
	"approval.denied",
	"approval.expired",
	"approval.consumed",
	"error",
	"system",
	"session.updated",
	"session.deleted",
	"delegation.started",
	"delegation.updated",
	"delegation.finished",
	"mcp.operation.started",
	"mcp.operation.updated",
	"mcp.operation.finished",
	"mcp.elicitation.requested",
	"mcp.elicitation.resolved",
	AttentionChanged,
}

var canonicalByFolded = buildCanonicalIndex()

func buildCanonicalIndex() map[string]string {
	index := make(map[string]string, len(canonicalNames))
	for _, canonical := range canonicalNames {
		index[fold(canonical)] = canonical
	}
	return index
}

// fold erases spelling differences that are formatting rather than meaning:
// surrounding blanks, case, the generated enum prefix, and underscores where
// durable names use dots.
func fold(value string) string {
	folded := strings.ToLower(strings.TrimSpace(value))
	folded = strings.TrimPrefix(folded, "turing_event_type_")
	return strings.ReplaceAll(folded, "_", ".")
}

// Canonical resolves a stored event type onto the durable canonical name this
// build reasons about, or "" when the name is unrecognized.
func Canonical(value string) string {
	return canonicalByFolded[fold(value)]
}

// IsLegacyScrubTarget reports whether a stored event row's payload carries no
// allowlisted public or internal data and must be scrubbed at rest to "{}".
//
// system, error, and unrecognized event types have no dedicated writer in this
// product and historically held free-form diagnostic blobs or sensitive data.
// attention.changed is never persisted and carries no payload either.
func IsLegacyScrubTarget(value string) bool {
	switch Canonical(value) {
	case "", "system", "error", AttentionChanged:
		return true
	default:
		return false
	}
}

// All returns a copy of every canonical event type name in deterministic order.
func All() []string {
	out := make([]string, len(canonicalNames))
	copy(out, canonicalNames)
	return out
}

// PreservedDurableTypes returns the canonical durable names whose stored rows
// are not at-rest scrub targets. Used by SQL prefiltering so normal rows are
// skipped inside SQLite without being read into Go.
func PreservedDurableTypes() []string {
	out := make([]string, 0, len(canonicalNames))
	for _, name := range canonicalNames {
		if !IsLegacyScrubTarget(name) {
			out = append(out, name)
		}
	}
	return out
}
