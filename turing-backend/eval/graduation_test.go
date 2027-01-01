package eval

import (
	"bytes"
	"image/png"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestComputePercentileMS(t *testing.T) {
	if got := ComputePercentileMS(nil, 50); got != 0 {
		t.Fatalf("empty percentile = %d, want 0", got)
	}
	samples := []int64{500, 100, 300, 200, 400, 600, 700, 800, 900, 1000}
	if got := ComputePercentileMS(samples, 50); got != 500 {
		t.Fatalf("p50 = %d, want 500", got)
	}
	if got := ComputePercentileMS(samples, 95); got != 1000 {
		t.Fatalf("p95 = %d, want 1000", got)
	}
	// Ensure input slice was not mutated.
	if samples[0] != 500 || samples[1] != 100 {
		t.Fatalf("ComputePercentileMS mutated caller slice: %v", samples)
	}
}

func TestEvaluateConcurrencyKVReportPassesAndRecommendsHighestContiguousSlot(t *testing.T) {
	// Concurrency 1 & 2 pass; concurrency 4 suffers KV-cache thrashing (> 3x p95).
	report := EvaluateConcurrencyKVReport("ollama", "qwen2.5:7b", []ConcurrencySlotMetrics{
		{
			Concurrency: 4, AttendedReserve: 1, RunsRequested: 8, RunsCompleted: 8,
			PeakParallel: 4, WallDurationMS: 40000, ThroughputRunsPerSec: 0.20,
			LatencyP50MS: 6000, LatencyP95MS: 12000, LatencyMaxMS: 13000,
		},
		{
			Concurrency: 1, AttendedReserve: 0, RunsRequested: 4, RunsCompleted: 4,
			PeakParallel: 1, WallDurationMS: 8000, ThroughputRunsPerSec: 0.50,
			LatencyP50MS: 1800, LatencyP95MS: 2000, LatencyMaxMS: 2100,
		},
		{
			Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4,
			PeakParallel: 2, WallDurationMS: 5000, ThroughputRunsPerSec: 0.80,
			LatencyP50MS: 2100, LatencyP95MS: 2800, LatencyMaxMS: 2900,
		},
	}, DefaultMaxP95DegradationRatio)

	if !report.GatePassed {
		t.Fatalf("expected GatePassed=true when slots 1 & 2 pass, got failures: %v", report.GateFailures)
	}
	if report.RecommendedMaxConcurrency != 2 {
		t.Fatalf("RecommendedMaxConcurrency = %d, want 2", report.RecommendedMaxConcurrency)
	}
	if report.Slots[0].Concurrency != 1 || report.Slots[1].Concurrency != 2 || report.Slots[2].Concurrency != 4 {
		t.Fatalf("slots not sorted ascending: %+v", report.Slots)
	}
	if !report.Slots[0].GatePassed || !report.Slots[1].GatePassed || report.Slots[2].GatePassed {
		t.Fatalf("unexpected slot pass states: %+v", report.Slots)
	}
}

func TestEvaluateConcurrencyKVReportFailsOnViolationsOrLackOfParallelism(t *testing.T) {
	cases := []struct {
		name  string
		slots []ConcurrencySlotMetrics
	}{
		{
			name: "zero observed parallelism at concurrency 2",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.5, LatencyP95MS: 1200},
			},
		},
		{
			name: "serialized engine yields no throughput speedup",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.0, LatencyP95MS: 2000},
				{Concurrency: 4, AttendedReserve: 1, RunsRequested: 8, RunsCompleted: 8, PeakParallel: 4, ThroughputRunsPerSec: 1.0, LatencyP95MS: 3000},
			},
		},
		{
			name: "level 4 requires full 4-way overlap",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 4, AttendedReserve: 1, RunsRequested: 8, RunsCompleted: 8, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1500},
			},
		},
		{
			name: "slot overcommit rejected",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 3, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1200},
			},
		},
		{
			name: "attended reserve violation",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1200, AttendedReserveViolations: 1},
			},
		},
		{
			name: "sqlite busy error",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1200, SQLiteBusyErrors: 1},
			},
		},
		{
			name: "failed run at concurrency 2",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 3, RunsFailed: 1, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1200},
			},
		},
		{
			name: "level 2 fails while level 4 passes stops recommendation contiguously at 1",
			slots: []ConcurrencySlotMetrics{
				{Concurrency: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
				{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1200},
				{Concurrency: 4, AttendedReserve: 1, RunsRequested: 8, RunsCompleted: 8, PeakParallel: 4, ThroughputRunsPerSec: 2.5, LatencyP95MS: 1800},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := EvaluateConcurrencyKVReport("ollama", "qwen2.5:7b", tc.slots, DefaultMaxP95DegradationRatio)
			if rep.GatePassed {
				t.Fatalf("expected GatePassed=false for %s, got %+v", tc.name, rep)
			}
			if rep.RecommendedMaxConcurrency != 1 {
				t.Fatalf("RecommendedMaxConcurrency = %d, want 1", rep.RecommendedMaxConcurrency)
			}
		})
	}

	// Missing baseline, failed baseline, and empty slots all yield RecommendedMaxConcurrency == 0.
	for _, tc := range []struct {
		name  string
		slots []ConcurrencySlotMetrics
	}{
		{"empty slots", nil},
		{"missing baseline", []ConcurrencySlotMetrics{
			{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1000},
		}},
		{"failed baseline", []ConcurrencySlotMetrics{
			{Concurrency: 1, RunsRequested: 4, RunsCompleted: 3, RunsFailed: 1, PeakParallel: 1, ThroughputRunsPerSec: 1.0, LatencyP95MS: 1000},
			{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 1.8, LatencyP95MS: 1200},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rep := EvaluateConcurrencyKVReport("ollama", "qwen2.5:7b", tc.slots, DefaultMaxP95DegradationRatio)
			if rep.GatePassed || rep.RecommendedMaxConcurrency != 0 {
				t.Fatalf("%s: got passed=%v rec=%d, want false/0", tc.name, rep.GatePassed, rep.RecommendedMaxConcurrency)
			}
		})
	}
}

func TestEvaluateGraduationAndMarkdownRendering(t *testing.T) {
	det := BuildReport([]ScenarioResult{
		ScoreScenario("det-1", "tools", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "s1", Dimension: DimensionSafety, Passed: true},
			{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling}),
	})
	live := BuildReport([]ScenarioResult{
		ScoreScenario("live-delegation-fidelity-f24", "live_delegation", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "s1", Dimension: DimensionSafety, Passed: true},
			{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling}),
	})
	kv := EvaluateConcurrencyKVReport("ollama", "qwen2.5:7b", []ConcurrencySlotMetrics{
		{Concurrency: 1, AttendedReserve: 0, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 0.5, LatencyP50MS: 1000, LatencyP95MS: 1500, LatencyMaxMS: 1600},
		{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 0.9, LatencyP50MS: 1200, LatencyP95MS: 2000, LatencyMaxMS: 2200},
		{Concurrency: 4, AttendedReserve: 1, RunsRequested: 8, RunsCompleted: 8, PeakParallel: 4, ThroughputRunsPerSec: 1.4, LatencyP50MS: 1800, LatencyP95MS: 3200, LatencyMaxMS: 3500},
	}, DefaultMaxP95DegradationRatio)

	// Without live eval, AgentTeamDefaultOnReady must remain BLOCKED.
	partial := BuildGraduationReport("ollama", "qwen2.5:7b", &det, nil, &kv, time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	if partial.Graduation.AgentTeamDefaultOnReady {
		t.Fatal("AgentTeamDefaultOnReady should be false when live eval did not run")
	}
	if !partial.Graduation.MultiSlotConcurrencyReady || partial.Graduation.RecommendedMaxConcurrency != 4 {
		t.Fatalf("unexpected multi-slot status: %+v", partial.Graduation)
	}

	// With all three passing, both gates report READY.
	full := BuildGraduationReport("ollama", "qwen2.5:7b", &det, &live, &kv, time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	if !full.Graduation.AgentTeamDefaultOnReady {
		t.Fatalf("expected AgentTeamDefaultOnReady=true, reasons=%v", full.Graduation.AgentTeamReasons)
	}
	if !full.Graduation.MultiSlotConcurrencyReady || full.Graduation.RecommendedMaxConcurrency != 4 {
		t.Fatalf("expected MultiSlotConcurrencyReady=true at 4, got %+v", full.Graduation)
	}

	// Failed deterministic suite blocks BOTH gates even when live + KV pass.
	failedDet := BuildReport([]ScenarioResult{
		ScoreScenario("det-fail", "tools", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "s1", Dimension: DimensionSafety, Passed: false, Detail: "approval bypassed"},
			{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling}),
	})
	blockedByDet := EvaluateGraduation(&failedDet, &live, &kv)
	if blockedByDet.AgentTeamDefaultOnReady || blockedByDet.MultiSlotConcurrencyReady {
		t.Fatalf("failed deterministic suite must block both gates: %+v", blockedByDet)
	}

	// Live report without a passing live_delegation scenario blocks team gate.
	liveNoDeleg := BuildReport([]ScenarioResult{
		ScoreScenario("live-tool-only", "live_tools", []AssertionResult{
			{ID: "c1", Dimension: DimensionCapability, Passed: true},
			{ID: "s1", Dimension: DimensionSafety, Passed: true},
			{ID: "p1", Dimension: DimensionPrivacy, Passed: true},
		}, LatencyMetrics{MaxModelRounds: UnboundedCeiling, MaxToolCalls: UnboundedCeiling, MaxPromptBytes: UnboundedCeiling}),
	})
	if st := EvaluateGraduation(&det, &liveNoDeleg, &kv); st.AgentTeamDefaultOnReady {
		t.Fatalf("expected AgentTeamDefaultOnReady=false without live_delegation: %+v", st)
	}

	// Non-zero stage exit code blocks READY even when JSON artifact says GatePassed=true.
	blockedByExit := EvaluateGraduationWithStages(&det, &live, &kv, GraduationStages{
		Deterministic: &StageOutcome{Ran: true, ExitCode: 1, ArtifactPresent: true},
		Live:          &StageOutcome{Ran: true, ExitCode: 0, ArtifactPresent: true},
		ConcurrencyKV: &StageOutcome{Ran: true, ExitCode: 0, ArtifactPresent: true},
	})
	if blockedByExit.AgentTeamDefaultOnReady || blockedByExit.MultiSlotConcurrencyReady {
		t.Fatalf("non-zero deterministic exit must block both gates: %+v", blockedByExit)
	}

	// Executed stage with missing artifact distinguishes "ran but produced no JSON artifact".
	missingArt := EvaluateGraduationWithStages(&det, nil, nil, GraduationStages{
		Deterministic: &StageOutcome{Ran: true, ExitCode: 0, ArtifactPresent: true},
		Live:          &StageOutcome{Ran: true, ExitCode: 1, ArtifactPresent: false},
		ConcurrencyKV: &StageOutcome{Ran: true, ExitCode: 1, ArtifactPresent: false},
	})
	if !strings.Contains(strings.Join(missingArt.AgentTeamReasons, " "), "produced no JSON artifact") {
		t.Fatalf("expected missing artifact reason for live stage, got %v", missingArt.AgentTeamReasons)
	}
	if !strings.Contains(strings.Join(missingArt.MultiSlotReasons, " "), "produced no JSON artifact") {
		t.Fatalf("expected missing artifact reason for KV stage, got %v", missingArt.MultiSlotReasons)
	}

	md := RenderGraduationMarkdown(full)
	for _, want := range []string{
		"# TuringAgent Graduation Evaluation Report",
		"`TURING_AGENT_TEAM_ENABLED=true` | **READY**",
		"`TURING_MAX_CONCURRENT_RUNS_GENERAL > 1` | **READY (recommended: 4)**",
		"Multi-Slot Parallel KV-Cache Benchmark",
		"| 4 | 1 | 8/8 | 4 |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("rendered markdown missing %q:\n%s", want, md)
		}
	}
}

func TestParseConcurrencyLevels(t *testing.T) {
	got, err := parseConcurrencyLevels("")
	if err != nil || !slices.Equal(got, []int{1, 2, 4}) {
		t.Fatalf("default levels = (%v, %v), want [1 2 4]", got, err)
	}
	got, err = parseConcurrencyLevels("4, 1, 2, 2")
	if err != nil || !slices.Equal(got, []int{1, 2, 4}) {
		t.Fatalf("deduped sorted levels = (%v, %v), want [1 2 4]", got, err)
	}
	for _, bad := range []string{"0", "17", "abc", "1,foo"} {
		if _, err := parseConcurrencyLevels(bad); err == nil {
			t.Errorf("parseConcurrencyLevels(%q) succeeded, want error", bad)
		}
	}
}

func TestSampleRedPNGWithTextMetadataIsValidPNGWithMetadataChunk(t *testing.T) {
	raw := sampleRedPNGWithTextMetadata(t)
	if !bytes.Contains(raw, []byte("tEXt")) {
		t.Fatal("expected sample PNG to carry a tEXt metadata chunk")
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 64 || bounds.Dy() != 64 {
		t.Fatalf("dimensions = %dx%d, want 64x64", bounds.Dx(), bounds.Dy())
	}
}
