package egress

import (
	"encoding/json"
	"strings"
	"testing"
)

func populatedMemorySnapshot() MemorySnapshot {
	return MemorySnapshot{
		PersonaID:                  "persona.md",
		PersonaDisplayName:         "persona.md",
		PersonaBody:                "Speak plainly.",
		PersonaContentHash:         "persona-hash",
		PersonaWithheld:            false,
		PersonaSensitivity:         SensitivityRemoteOK,
		PersonaSensitivityOverride: false,
		ProfileID:                  "profile.md",
		ProfileBody:                "The user keeps chickens.",
		ProfileContentHash:         "profile-hash",
		ProfileWithheld:            false,
		ProfileSensitivity:         SensitivityRemoteOK,
		ProfileSensitivityOverride: false,
		MemoryToolsSelected:        true,
	}
}

func TestMemorySnapshotFingerprintIsDeterministicAndContentBound(t *testing.T) {
	first, err := MemorySnapshotFingerprint(populatedMemorySnapshot())
	if err != nil {
		t.Fatal(err)
	}
	second, err := MemorySnapshotFingerprint(populatedMemorySnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if first == "" || first != second {
		t.Fatalf("fingerprints = %q / %q", first, second)
	}
}

// Every field of the preimage has to move the fingerprint. A field that the
// hash ignored would be a claim the enqueue and the runtime could disagree
// about without either noticing.
func TestMemorySnapshotFingerprintCoversEveryField(t *testing.T) {
	base := populatedMemorySnapshot()
	baseline, err := MemorySnapshotFingerprint(base)
	if err != nil {
		t.Fatal(err)
	}
	mutations := map[string]func(*MemorySnapshot){
		"PersonaID":                  func(s *MemorySnapshot) { s.PersonaID = "other.md" },
		"PersonaDisplayName":         func(s *MemorySnapshot) { s.PersonaDisplayName = "Other" },
		"PersonaBody":                func(s *MemorySnapshot) { s.PersonaBody = "Speak grandly." },
		"PersonaContentHash":         func(s *MemorySnapshot) { s.PersonaContentHash = "changed" },
		"PersonaWithheld":            func(s *MemorySnapshot) { s.PersonaWithheld = true },
		"PersonaSensitivity":         func(s *MemorySnapshot) { s.PersonaSensitivity = SensitivityAgentShareable },
		"PersonaSensitivityOverride": func(s *MemorySnapshot) { s.PersonaSensitivityOverride = true },
		"ProfileID":                  func(s *MemorySnapshot) { s.ProfileID = "other.md" },
		"ProfileBody":                func(s *MemorySnapshot) { s.ProfileBody = "The user keeps bees." },
		"ProfileContentHash":         func(s *MemorySnapshot) { s.ProfileContentHash = "changed" },
		"ProfileWithheld":            func(s *MemorySnapshot) { s.ProfileWithheld = true },
		"ProfileSensitivity":         func(s *MemorySnapshot) { s.ProfileSensitivity = SensitivityAgentShareable },
		"ProfileSensitivityOverride": func(s *MemorySnapshot) { s.ProfileSensitivityOverride = true },
		"MemoryToolsSelected":        func(s *MemorySnapshot) { s.MemoryToolsSelected = false },
	}
	fields := memorySnapshotJSONFieldNames(t)
	if len(fields) != len(mutations) {
		t.Fatalf("preimage has %d fields but %d are exercised: %v", len(fields), len(mutations), fields)
	}
	for name, mutate := range mutations {
		mutated := base
		mutate(&mutated)
		changed, err := MemorySnapshotFingerprint(mutated)
		if err != nil {
			t.Fatal(err)
		}
		if changed == baseline {
			t.Fatalf("changing %s did not change the fingerprint", name)
		}
	}
}

// A truncation notice is part of what a model was shown, so two documents that
// differ only by the notice must not share a fingerprint.
func TestMemorySnapshotFingerprintSeesTheTruncationNotice(t *testing.T) {
	withoutNotice := populatedMemorySnapshot()
	withNotice := populatedMemorySnapshot()
	withNotice.PersonaBody += "\n\n[Only the first 14 bytes of persona.md are pinned. Open the vault to read the rest.]\n"

	plain, err := MemorySnapshotFingerprint(withoutNotice)
	if err != nil {
		t.Fatal(err)
	}
	noticed, err := MemorySnapshotFingerprint(withNotice)
	if err != nil {
		t.Fatal(err)
	}
	if plain == noticed {
		t.Fatal("the truncation notice did not reach the fingerprint")
	}
}

// omitempty would let an empty persona and an absent one hash the same, which
// is the exact confusion the withheld flag exists to prevent.
func TestMemorySnapshotPreimageOmitsNothing(t *testing.T) {
	encoded, err := json.Marshal(MemorySnapshot{})
	if err != nil {
		t.Fatal(err)
	}
	fields := memorySnapshotJSONFieldNames(t)
	for _, field := range fields {
		if !strings.Contains(string(encoded), `"`+field+`"`) {
			t.Fatalf("zero-valued %s is missing from the preimage: %s", field, encoded)
		}
	}
}

func memorySnapshotJSONFieldNames(t *testing.T) []string {
	t.Helper()
	encoded, err := json.Marshal(MemorySnapshot{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(decoded))
	for name := range decoded {
		names = append(names, name)
	}
	return names
}

// The trim rule the applicability decision uses lives here so the orchestrator
// and the runtime cannot drift into two different ideas of "empty".
func TestMemorySnapshotHasPinnedContent(t *testing.T) {
	if (MemorySnapshot{}).HasPinnedContent() {
		t.Fatal("an empty snapshot claims pinned content")
	}
	whitespace := MemorySnapshot{PersonaBody: "  \n\t ", ProfileBody: "\u00a0\n"}
	if whitespace.HasPinnedContent() {
		t.Fatal("whitespace-only pins claim pinned content")
	}
	if !(MemorySnapshot{ProfileBody: " x "}).HasPinnedContent() {
		t.Fatal("a profile with content does not claim pinned content")
	}
	if !(MemorySnapshot{PersonaBody: "x"}).HasPinnedContent() {
		t.Fatal("a persona with content does not claim pinned content")
	}
}

// A withheld tier must read as empty even if its body somehow disagrees. No
// producer today builds that contradiction on purpose, but a preimage that
// let a stray body outvote its own Withheld flag would put a memory category
// on a disclosure for a tier that injects nothing — the exact gap Canonical
// closes.
func TestMemorySnapshotHasPinnedContentTreatsAWithheldBodyAsAbsent(t *testing.T) {
	personaContradiction := MemorySnapshot{PersonaWithheld: true, PersonaBody: "leftover persona"}
	if personaContradiction.HasPinnedContent() {
		t.Fatal("a withheld persona with a stray body claims pinned content")
	}
	profileContradiction := MemorySnapshot{ProfileWithheld: true, ProfileBody: "leftover profile"}
	if profileContradiction.HasPinnedContent() {
		t.Fatal("a withheld profile with a stray body claims pinned content")
	}
	bothContradictory := MemorySnapshot{
		PersonaWithheld: true, PersonaBody: "leftover persona",
		ProfileWithheld: true, ProfileBody: "leftover profile",
	}
	if bothContradictory.HasPinnedContent() {
		t.Fatal("two withheld tiers with stray bodies claim pinned content")
	}
	// A withheld tier's contradiction must not hide a legitimately pinned
	// sibling tier: the trim is per tier, not an all-or-nothing switch.
	mixed := MemorySnapshot{PersonaWithheld: true, PersonaBody: "leftover persona", ProfileBody: "The user keeps chickens."}
	if !mixed.HasPinnedContent() {
		t.Fatal("a legitimately pinned profile was hidden by an unrelated withheld persona contradiction")
	}
}

// Canonical is the mechanism the two tests above rely on. It has to clear both
// the body and the hash together — a hash of bytes nobody was shown would be a
// second way to smuggle the same contradiction past a reader that only checked
// Body.
func TestMemorySnapshotCanonicalClearsAWithheldTiersBodyAndHash(t *testing.T) {
	contradiction := MemorySnapshot{
		PersonaWithheld: true, PersonaBody: "leftover", PersonaContentHash: "stale-hash",
		ProfileWithheld: false, ProfileBody: "kept", ProfileContentHash: "kept-hash",
	}
	canonical := contradiction.Canonical()
	if canonical.PersonaBody != "" || canonical.PersonaContentHash != "" {
		t.Fatalf("canonical withheld persona = %+v, want an empty body and hash", canonical)
	}
	if canonical.ProfileBody != "kept" || canonical.ProfileContentHash != "kept-hash" {
		t.Fatalf("canonical dropped a non-withheld tier: %+v", canonical)
	}
	if !canonical.PersonaWithheld {
		t.Fatal("canonicalising cleared the withheld flag itself, not just the body")
	}
}

// The fingerprint is the actual consent binding, so it is the one that most
// needs to be blind to a withheld tier's leftover body: two snapshots that
// agree a tier is withheld must bind to the same fingerprint no matter what
// garbage that tier's body happens to hold.
func TestMemorySnapshotFingerprintIgnoresAWithheldTiersBody(t *testing.T) {
	withheldEmpty := MemorySnapshot{PersonaWithheld: true}
	withheldWithLeftoverBody := MemorySnapshot{PersonaWithheld: true, PersonaBody: "leftover", PersonaContentHash: "stale"}

	clean, err := MemorySnapshotFingerprint(withheldEmpty)
	if err != nil {
		t.Fatal(err)
	}
	contradictory, err := MemorySnapshotFingerprint(withheldWithLeftoverBody)
	if err != nil {
		t.Fatal(err)
	}
	if clean != contradictory {
		t.Fatalf("fingerprints diverged on a withheld tier's leftover body: %q vs %q", clean, contradictory)
	}

	// The flip side has to hold too: a withheld tier must still fingerprint
	// differently from an actually-pinned one carrying the same words, or the
	// binding would let content pass consent granted over "withheld".
	pinned := MemorySnapshot{PersonaWithheld: false, PersonaBody: "leftover", PersonaContentHash: "stale"}
	pinnedFingerprint, err := MemorySnapshotFingerprint(pinned)
	if err != nil {
		t.Fatal(err)
	}
	if pinnedFingerprint == contradictory {
		t.Fatal("a withheld tier and a pinned tier with the same body produced the same fingerprint")
	}
}

func TestIsMemoryToolName(t *testing.T) {
	for _, name := range []string{"memory/memory.search", "memory/memory.read", "memory/memory.remember"} {
		if !IsMemoryToolName(name) {
			t.Fatalf("%q is not recognised as a memory tool", name)
		}
	}
	for _, name := range []string{"", "memory", "memoryx/tool", "files/read", "skills/skill_view"} {
		if IsMemoryToolName(name) {
			t.Fatalf("%q was wrongly recognised as a memory tool", name)
		}
	}
}

func TestSensitivityPolicyFailsClosedAcrossDestinations(t *testing.T) {
	cases := []struct {
		sensitivity string
		destination string
		want        bool
	}{
		{"", DestinationLocal, true},
		{"", DestinationRemoteModel, false},
		{"unknown", DestinationRemoteModel, false},
		{SensitivityLocalOnly, DestinationLocal, true},
		{SensitivityLocalOnly, DestinationRemoteModel, false},
		{SensitivityLocalOnly, DestinationChannel, false},
		{SensitivityLocalOnly, DestinationMCPExport, false},
		{SensitivityLocalOnly, DestinationA2A, false},
		{SensitivityRemoteOK, DestinationLocal, true},
		{SensitivityRemoteOK, DestinationRemoteModel, true},
		{SensitivityRemoteOK, DestinationChannel, false},
		{SensitivityRemoteOK, DestinationMCPExport, false},
		{SensitivityRemoteOK, DestinationA2A, false},
		{SensitivityAgentShareable, DestinationLocal, true},
		{SensitivityAgentShareable, DestinationRemoteModel, true},
		{SensitivityAgentShareable, DestinationChannel, true},
		{SensitivityAgentShareable, DestinationMCPExport, true},
		{SensitivityAgentShareable, DestinationA2A, true},
		{SensitivityAgentShareable, "unknown_destination", false},
	}
	for _, tc := range cases {
		if got := SensitivityPermitsDestination(tc.sensitivity, tc.destination); got != tc.want {
			t.Fatalf("SensitivityPermitsDestination(%q, %q) = %v, want %v", tc.sensitivity, tc.destination, got, tc.want)
		}
	}
	if got := StricterSensitivity(SensitivityRemoteOK, SensitivityLocalOnly); got != SensitivityLocalOnly {
		t.Fatalf("StricterSensitivity(remote_ok, local_only) = %q, want local_only", got)
	}
	if got := StricterSensitivity(SensitivityAgentShareable, SensitivityRemoteOK); got != SensitivityRemoteOK {
		t.Fatalf("StricterSensitivity(agent_shareable, remote_ok) = %q, want remote_ok", got)
	}
	if got := StricterSensitivity("bogus", SensitivityAgentShareable); got != SensitivityLocalOnly {
		t.Fatalf("StricterSensitivity(bogus, agent_shareable) = %q, want local_only", got)
	}
}
