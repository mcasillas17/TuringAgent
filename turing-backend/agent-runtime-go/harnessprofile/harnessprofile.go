// Package harnessprofile exposes dependency-light host agent harness profile
// types, JSON parsing, and PATH binary detection so thin host tools such as
// cmd/turing do not link the full runtime worker or gRPC stack.
package harnessprofile

import (
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
)

// Profile defines one host-operator-configured external agent harness.
type Profile = harness.Profile

// DetectedHarness describes one vendor CLI binary discovered on the host
// without executing it.
type DetectedHarness = harness.DetectedHarness

// ParseProfilesJSON parses and validates a JSON array of harness Profiles.
func ParseProfilesJSON(raw string) ([]Profile, error) {
	return harness.ParseProfilesJSON(raw)
}

// DetectInstalledHarnesses probes PATH for known external harness binaries
// without executing them.
func DetectInstalledHarnesses(lookPath func(string) (string, error)) []DetectedHarness {
	return harness.DetectInstalledHarnesses(lookPath)
}
