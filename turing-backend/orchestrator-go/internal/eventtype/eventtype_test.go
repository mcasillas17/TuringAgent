package eventtype

import "testing"

func TestCanonicalAndScrubTargetClassification(t *testing.T) {
	for _, raw := range []string{
		"system", "SYSTEM", "TURING_EVENT_TYPE_SYSTEM", "  System ",
		"error", "ERROR", "TURING_EVENT_TYPE_ERROR", " Error ",
		"", "   ", "unknown.event", "TURING_EVENT_TYPE_CUSTOM_LEGACY", "debug_dump",
		AttentionChanged, "ATTENTION_CHANGED", "TURING_EVENT_TYPE_ATTENTION_CHANGED",
	} {
		if !IsLegacyScrubTarget(raw) {
			t.Errorf("IsLegacyScrubTarget(%q) = false, want true", raw)
		}
	}

	for _, name := range PreservedDurableTypes() {
		if IsLegacyScrubTarget(name) {
			t.Errorf("preserved durable type %q classified as scrub target", name)
		}
		if got := Canonical(name); got != name {
			t.Errorf("Canonical(%q) = %q, want %q", name, got, name)
		}
	}

	if got := Canonical("TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED"); got != "agent.run.state_changed" {
		t.Fatalf("Canonical(state_changed alias) = %q, want agent.run.state_changed", got)
	}
	if IsLegacyScrubTarget("TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED") {
		t.Fatal("aliased known durable event type must not be classified as a legacy scrub target")
	}
}
