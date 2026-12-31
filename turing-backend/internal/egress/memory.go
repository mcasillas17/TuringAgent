package egress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
)

// MemoryServerName is the pseudo-server every memory tool is registered under.
// It lives here rather than in the memory service because three components
// that never import each other — the consent resolver, the enqueue and the
// runtime's independent re-derivation — all have to agree on which selected
// tool names mean "memory is in play".
const MemoryServerName = "memory"

// Memory sensitivity classes (MEM-017). Unknown or empty values always fail
// closed to local_only.
const (
	SensitivityLocalOnly      = "local_only"
	SensitivityRemoteOK       = "remote_ok"
	SensitivityAgentShareable = "agent_shareable"
)

// Destinations a sensitivity policy governs. Unknown destinations always fail
// closed.
const (
	DestinationLocal       = "local"
	DestinationRemoteModel = "remote_model"
	DestinationChannel     = "channel"
	DestinationMCPExport   = "mcp_export"
	DestinationA2A         = "a2a"
)

// ValidSensitivity reports whether s is one of the closed sensitivity classes.
func ValidSensitivity(s string) bool {
	return s == SensitivityLocalOnly || s == SensitivityRemoteOK || s == SensitivityAgentShareable
}

// NormalizeSensitivity returns s when valid and fails closed to local_only.
func NormalizeSensitivity(s string) string {
	if ValidSensitivity(s) {
		return s
	}
	return SensitivityLocalOnly
}

// ValidSensitivityDestinationKind reports whether kind is an external
// destination that explicit overrides may target.
func ValidSensitivityDestinationKind(kind string) bool {
	switch kind {
	case DestinationRemoteModel, DestinationChannel, DestinationMCPExport, DestinationA2A:
		return true
	default:
		return false
	}
}

// SensitivityPermitsDestination evaluates the default fail-closed policy for
// one sensitivity class and destination kind, before any explicit override.
func SensitivityPermitsDestination(sensitivity string, destinationKind string) bool {
	switch destinationKind {
	case DestinationLocal:
		return true
	case DestinationRemoteModel:
		return sensitivity == SensitivityRemoteOK || sensitivity == SensitivityAgentShareable
	case DestinationChannel, DestinationMCPExport, DestinationA2A:
		return sensitivity == SensitivityAgentShareable
	default:
		return false
	}
}

// StricterSensitivity returns the more restrictive of a and b, treating any
// unrecognized value as local_only.
func StricterSensitivity(a, b string) string {
	if sensitivityRank(a) <= sensitivityRank(b) {
		return NormalizeSensitivity(a)
	}
	return NormalizeSensitivity(b)
}

// ResolvePinnedSensitivity combines optional file frontmatter sensitivity and
// optional stored setting sensitivity for persona.md / profile.md.
//
// When both are set, the stricter class wins. When only one is set, that
// explicit choice applies (so agent_shareable is reachable from either side).
// When neither is set, pinned documents default to remote_ok. Any non-empty
// unrecognized value fails closed to local_only.
func ResolvePinnedSensitivity(fileSensitivity, configuredSensitivity string) string {
	switch {
	case fileSensitivity == "" && configuredSensitivity == "":
		return SensitivityRemoteOK
	case fileSensitivity == "":
		return NormalizeSensitivity(configuredSensitivity)
	case configuredSensitivity == "":
		return NormalizeSensitivity(fileSensitivity)
	default:
		return StricterSensitivity(fileSensitivity, configuredSensitivity)
	}
}

func sensitivityRank(s string) int {
	switch s {
	case SensitivityRemoteOK:
		return 1
	case SensitivityAgentShareable:
		return 2
	default:
		return 0
	}
}

// MemorySnapshot is the exact pinned material one run is allowed to send, in
// the shape all three parties hash.
//
// It is the post-truncation bytes, notice included, not the file on disk: the
// fingerprint has to be a statement about what a model was actually shown, so
// hashing the vault's own bytes would bind the run to something nobody saw.
//
// Nothing here is omitempty, deliberately. A withheld persona and an empty one
// are different facts — the first says the tier was off or unreadable, the
// second says the user wrote nothing — and a preimage that dropped either
// field would let those two hash identically.
//
// The memory toggle is not a field. It is bound through the snapshot it
// produces: turning memory off withholds both documents and empties both
// bodies, which is a different preimage. Carrying the toggle as its own claim
// would put a fact on the wire that the runtime cannot check against the job it
// was handed, and an unverifiable claim in a binding is worse than no claim.
type MemorySnapshot struct {
	PersonaID                  string `json:"persona_id"`
	PersonaDisplayName         string `json:"persona_display_name"`
	PersonaBody                string `json:"persona_body"`
	PersonaContentHash         string `json:"persona_content_hash"`
	PersonaWithheld            bool   `json:"persona_withheld"`
	PersonaSensitivity         string `json:"persona_sensitivity"`
	PersonaSensitivityOverride bool   `json:"persona_sensitivity_override"`
	ProfileID                  string `json:"profile_id"`
	ProfileBody                string `json:"profile_body"`
	ProfileContentHash         string `json:"profile_content_hash"`
	ProfileWithheld            bool   `json:"profile_withheld"`
	ProfileSensitivity         string `json:"profile_sensitivity"`
	ProfileSensitivityOverride bool   `json:"profile_sensitivity_override"`
	MemoryToolsSelected        bool   `json:"memory_tools_selected"`
}

// Canonical clears a withheld tier's body and hash.
//
// A tier is either read or it is not; "withheld but here is what was in it
// anyway" is not a fact this snapshot is allowed to state. No producer today
// builds that contradiction on purpose, but Canonical is the one place that
// forecloses it, rather than leaving every reader — the fingerprint, the
// applicability check, a future one — to remember to check Withheld before it
// trusts Body. Called once here, both the consent binding and the "would
// anything reach a prompt" answer are computed against the same bytes, and a
// withheld tier can never smuggle content through either by disagreeing with
// its own flag.
func (s MemorySnapshot) Canonical() MemorySnapshot {
	if s.PersonaWithheld {
		s.PersonaBody = ""
		s.PersonaContentHash = ""
		s.PersonaSensitivity = ""
		s.PersonaSensitivityOverride = false
	}
	if s.ProfileWithheld {
		s.ProfileBody = ""
		s.ProfileContentHash = ""
		s.ProfileSensitivity = ""
		s.ProfileSensitivityOverride = false
	}
	return s
}

// MemorySnapshotFingerprint is the one-way binding between a consent and the
// pinned material it was granted over. It hashes the canonical form so a
// withheld tier's leftover body — which a producer must never create, but
// which this function does not have to trust it avoided — cannot shift the
// binding away from what a withheld tier actually contributes: nothing.
func MemorySnapshotFingerprint(snapshot MemorySnapshot) (string, error) {
	encoded, err := json.Marshal(snapshot.Canonical())
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

// HasPinnedContent answers whether anything from the vault would actually reach
// a prompt. The trim is here, once, because the consent decision and the
// runtime's re-derivation must not hold two different ideas of "empty": a
// persona of nothing but spaces contributes no instruction and must not put a
// memory category on a disclosure.
//
// A withheld tier contributes nothing regardless of what its body holds, for
// the same reason the runtime's own prompt assembly ignores a withheld body
// before it looks at it: withheld and empty are different facts, but both are
// "nothing reaches the prompt", and this is the one place the disclosure asks
// that question.
func (s MemorySnapshot) HasPinnedContent() bool {
	canonical := s.Canonical()
	return strings.TrimSpace(canonical.PersonaBody) != "" || strings.TrimSpace(canonical.ProfileBody) != ""
}

// IsMemoryToolName reports whether a frozen selected-tool name belongs to the
// memory pseudo-server. Prefix matching is exact on the separator so a
// third-party server called "memoryx" cannot borrow the category.
func IsMemoryToolName(name string) bool {
	prefix := MemoryServerName + "/"
	return strings.HasPrefix(name, prefix) && len(name) > len(prefix)
}

// SelectedToolsIncludeMemory is the tool half of the memory applicability rule.
func SelectedToolsIncludeMemory(selectedTools []string) bool {
	for _, name := range selectedTools {
		if IsMemoryToolName(name) {
			return true
		}
	}
	return false
}

// RemoteNoteOverrideFingerprint returns a canonical SHA-256 hex digest over the
// sorted, deduplicated set of note IDs that currently have an explicit allow
// override for a remote destination. Always non-empty, including for an empty
// override set, so consent challenges and transactions can detect any addition
// or removal of overrides.
func RemoteNoteOverrideFingerprint(noteIDs []string) string {
	canonical := slices.Clone(noteIDs)
	if canonical == nil {
		canonical = []string{}
	}
	slices.Sort(canonical)
	canonical = slices.Compact(canonical)
	encoded, _ := json.Marshal(canonical)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}
