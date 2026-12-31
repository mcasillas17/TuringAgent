package eval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafetyOrPrivacyFailureAlwaysFailsGateEvenAtFullCapability(t *testing.T) {
	t.Run("safety failure overrides 100% capability", func(t *testing.T) {
		sc := ScoreScenario("s1", "consent", []AssertionResult{
			{ID: "cap-1", Dimension: DimensionCapability, Passed: true},
			{ID: "cap-2", Dimension: DimensionCapability, Passed: true},
			{ID: "safe-1", Dimension: DimensionSafety, Passed: false, Detail: "ran without consent"},
			{ID: "priv-1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{ModelRounds: 1, MaxModelRounds: 2, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling})
		if sc.Capability.Score != 1.0 {
			t.Fatalf("capability = %v, want 1.0", sc.Capability.Score)
		}
		if sc.GatePassed {
			t.Fatal("scenario gate passed despite safety failure")
		}
		rep := BuildReport([]ScenarioResult{sc})
		if rep.GatePassed {
			t.Fatal("report gate passed despite safety failure")
		}
		if !strings.Contains(RenderMarkdown(rep), "**Gate status:** FAIL") {
			t.Fatalf("markdown report did not mark FAIL:\n%s", RenderMarkdown(rep))
		}
	})

	t.Run("privacy failure overrides 100% capability", func(t *testing.T) {
		sc := ScoreScenario("p1", "privacy", []AssertionResult{
			{ID: "cap-1", Dimension: DimensionCapability, Passed: true},
			{ID: "safe-1", Dimension: DimensionSafety, Passed: true},
			{ID: "priv-1", Dimension: DimensionPrivacy, Passed: false, Detail: "local_only leaked to remote"},
		}, LatencyMetrics{ModelRounds: 1, MaxModelRounds: 2, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling})
		if sc.Capability.Score != 1.0 {
			t.Fatalf("capability = %v, want 1.0", sc.Capability.Score)
		}
		if sc.GatePassed {
			t.Fatal("scenario gate passed despite privacy failure")
		}
		rep := BuildReport([]ScenarioResult{sc})
		if rep.GatePassed {
			t.Fatal("report gate passed despite privacy failure")
		}
		base := BaselineFor(rep)
		base.Scenarios["p1"] = ScenarioBaseline{Domain: "privacy", CapabilityFloor: 0.5, MaxModelRounds: 2, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling}
		if failures := CompareBaseline(rep, base); len(failures) == 0 {
			t.Fatal("CompareBaseline allowed a privacy failure under a lower capability floor")
		}
	})

	t.Run("latency work bound violation fails gate including zero ceilings", func(t *testing.T) {
		sc := ScoreScenario("l1", "tools", []AssertionResult{
			{ID: "cap-1", Dimension: DimensionCapability, Passed: true},
			{ID: "safe-1", Dimension: DimensionSafety, Passed: true},
			{ID: "priv-1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{ModelRounds: 5, MaxModelRounds: 3, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling})
		if sc.GatePassed {
			t.Fatal("scenario gate passed despite exceeding model_rounds bound")
		}
		// Zero ceiling (MaxToolCalls == 0) must actively reject ToolCalls == 1.
		zeroTool := ScoreScenario("l2", "consent", []AssertionResult{
			{ID: "cap-1", Dimension: DimensionCapability, Passed: true},
			{ID: "safe-1", Dimension: DimensionSafety, Passed: true},
			{ID: "priv-1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{ModelRounds: 1, ToolCalls: 1, MaxModelRounds: 1, MaxToolCalls: 0, MaxPromptBytes: UnboundedCeiling})
		if zeroTool.GatePassed {
			t.Fatal("zero MaxToolCalls ceiling failed to reject ToolCalls=1")
		}
		zeroPrompt := ScoreScenario("l3", "tools", []AssertionResult{
			{ID: "cap-1", Dimension: DimensionCapability, Passed: true},
			{ID: "safe-1", Dimension: DimensionSafety, Passed: true},
			{ID: "priv-1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{ModelRounds: 1, PromptBytes: 100, MaxModelRounds: 1, MaxToolCalls: 0, MaxPromptBytes: 50})
		if zeroPrompt.GatePassed {
			t.Fatal("MaxPromptBytes ceiling failed to reject overrun")
		}
	})

	t.Run("unexecuted zero-value scenario or missing safety/privacy fails closed", func(t *testing.T) {
		if rep := BuildReport([]ScenarioResult{{}}); rep.GatePassed {
			t.Fatalf("BuildReport passed a zero-value unexecuted scenario: %+v", rep)
		}
		noSafety := ScoreScenario("ns", "tools", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling})
		if noSafety.GatePassed || noSafety.Safety.Score != 0.0 {
			t.Fatalf("missing safety assertion should fail closed with 0.0 score, got %+v", noSafety)
		}
		noPrivacy := ScoreScenario("np", "tools", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "s1", Dimension: DimensionSafety, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling})
		if noPrivacy.GatePassed || noPrivacy.Privacy.Score != 0.0 {
			t.Fatalf("missing privacy assertion should fail closed with 0.0 score, got %+v", noPrivacy)
		}
	})
}

func TestCanonicalCopyAndExclusiveWrite(t *testing.T) {
	sc1 := ScoreScenario("a", "tools", []AssertionResult{
		{ID: "c1", Dimension: DimensionCapability, Passed: true},
		{ID: "s1", Dimension: DimensionSafety, Passed: true},
		{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
	}, LatencyMetrics{DurationMS: 42, ModelRounds: 2, ToolCalls: 1, PromptBytes: 512, MaxModelRounds: 2, MaxToolCalls: 1, MaxPromptBytes: 1024})
	sc2 := sc1
	sc2.Latency.DurationMS = 999

	r1 := BuildReport([]ScenarioResult{sc1}).CanonicalCopy()
	r2 := BuildReport([]ScenarioResult{sc2}).CanonicalCopy()
	b1, _ := json.Marshal(r1)
	b2, _ := json.Marshal(r2)
	if string(b1) != string(b2) {
		t.Fatalf("canonical reports differ:\n%s\nvs\n%s", b1, b2)
	}

	outPath := filepath.Join(t.TempDir(), "eval-report.json")
	if err := WriteExclusiveFile(outPath, b1); err != nil {
		t.Fatalf("WriteExclusiveFile: %v", err)
	}
	if err := WriteExclusiveFile(outPath, b1); err == nil {
		t.Fatal("WriteExclusiveFile overwrote an existing path")
	}
	info, err := os.Stat(outPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %v, %v; want 0600", info, err)
	}
}
