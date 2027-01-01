package eval

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	GraduationReportVersion = 1
	// DefaultMaxP95DegradationRatio bounds how much p95 latency at concurrency
	// >= 2 may degrade relative to the serial concurrency-1 baseline before
	// KV-cache thrashing or host memory pressure fails the AGT-000 gate.
	DefaultMaxP95DegradationRatio = 3.0
	// DefaultMinMultiSlotSpeedup requires a multi-slot level (>= 2) to deliver
	// at least a 15% wall-clock throughput gain over the serial concurrency-1
	// baseline, preventing a strictly serial local engine from graduating.
	DefaultMinMultiSlotSpeedup = 1.15
	minP95JitterCushionMS      = 250
)

// StageOutcome records whether a graduation runner stage executed, its command
// exit status, and whether it emitted its JSON artifact.
type StageOutcome struct {
	Ran             bool `json:"ran"`
	ExitCode        int  `json:"exit_code"`
	ArtifactPresent bool `json:"artifact_present"`
}

// GraduationStages carries runner stage outcomes so a failing test process or
// missing artifact always blocks READY verdicts even when a partial JSON file
// exists.
type GraduationStages struct {
	Deterministic *StageOutcome `json:"deterministic,omitempty"`
	Live          *StageOutcome `json:"live,omitempty"`
	ConcurrencyKV *StageOutcome `json:"concurrency_kv,omitempty"`
}

// ConcurrencySlotMetrics records measured throughput, latency percentiles, and
// safety invariants for one concurrency level (e.g. N = 1, 2, 4) against a
// live local inference engine.
type ConcurrencySlotMetrics struct {
	Concurrency               int      `json:"concurrency"`
	AttendedReserve           int      `json:"attended_reserve"`
	RunsRequested             int      `json:"runs_requested"`
	RunsCompleted             int      `json:"runs_completed"`
	RunsFailed                int      `json:"runs_failed"`
	PeakParallel              int      `json:"peak_parallel"`
	WallDurationMS            int64    `json:"wall_duration_ms"`
	ThroughputRunsPerSec      float64  `json:"throughput_runs_per_sec"`
	LatencyP50MS              int64    `json:"latency_p50_ms"`
	LatencyP95MS              int64    `json:"latency_p95_ms"`
	LatencyMaxMS              int64    `json:"latency_max_ms"`
	AttendedReserveViolations int      `json:"attended_reserve_violations"`
	SQLiteBusyErrors          int      `json:"sqlite_busy_errors"`
	GatePassed                bool     `json:"gate_passed"`
	GateFailures              []string `json:"gate_failures,omitempty"`
}

// ConcurrencyKVReport aggregates concurrency 1 vs 2 vs 4 measurements against
// the reference machine's live local engine for AGT-000 graduation.
type ConcurrencyKVReport struct {
	Version                   int                      `json:"version"`
	Engine                    string                   `json:"engine"`
	Model                     string                   `json:"model"`
	Slots                     []ConcurrencySlotMetrics `json:"slots"`
	RecommendedMaxConcurrency int                      `json:"recommended_max_concurrency"`
	GatePassed                bool                     `json:"gate_passed"`
	GateFailures              []string                 `json:"gate_failures,omitempty"`
}

// GraduationGateStatus states explicitly whether the EVAL-001 and AGT-000
// graduation gates for default-on TURING_AGENT_TEAM_ENABLED and raising
// TURING_MAX_CONCURRENT_RUNS_GENERAL above 1 have passed.
type GraduationGateStatus struct {
	AgentTeamDefaultOnReady   bool     `json:"agent_team_default_on_ready"`
	AgentTeamReasons          []string `json:"agent_team_reasons"`
	MultiSlotConcurrencyReady bool     `json:"multi_slot_concurrency_ready"`
	MultiSlotReasons          []string `json:"multi_slot_reasons"`
	RecommendedMaxConcurrency int      `json:"recommended_max_concurrency"`
}

// GraduationReport is the unified structured output emitted by `./turing eval`
// and the opt-in live graduation benchmarks.
type GraduationReport struct {
	Version       int                  `json:"version"`
	GeneratedAt   string               `json:"generated_at"`
	Engine        string               `json:"engine,omitempty"`
	Model         string               `json:"model,omitempty"`
	Deterministic *EvalReport          `json:"deterministic,omitempty"`
	Live          *EvalReport          `json:"live,omitempty"`
	ConcurrencyKV *ConcurrencyKVReport `json:"concurrency_kv,omitempty"`
	Graduation    GraduationGateStatus `json:"graduation"`
}

// ComputePercentileMS returns the nearest-rank percentile (0..100) over
// latency samples in milliseconds without mutating the input slice.
func ComputePercentileMS(samples []int64, percentile float64) int64 {
	if len(samples) == 0 {
		return 0
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	p := math.Max(0, math.Min(100, percentile))
	if p == 0 {
		return sorted[0]
	}
	rank := int(math.Ceil((p / 100.0) * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

// EvaluateConcurrencyKVReport scores concurrency levels in ascending order,
// enforcing zero failures, zero SQLITE_BUSY errors, zero attended-reserve
// violations, observed parallelism >= 2 for multi-slot runs, and bounded p95
// latency degradation relative to the concurrency-1 baseline.
func EvaluateConcurrencyKVReport(
	engine string,
	model string,
	rawSlots []ConcurrencySlotMetrics,
	maxP95DegradationRatio float64,
) ConcurrencyKVReport {
	if maxP95DegradationRatio <= 0 {
		maxP95DegradationRatio = DefaultMaxP95DegradationRatio
	}
	slots := slices.Clone(rawSlots)
	slices.SortFunc(slots, func(a, b ConcurrencySlotMetrics) int {
		return a.Concurrency - b.Concurrency
	})

	report := ConcurrencyKVReport{
		Version: GraduationReportVersion,
		Engine:  strings.TrimSpace(engine),
		Model:   strings.TrimSpace(model),
		Slots:   slots,
	}
	if len(slots) == 0 {
		report.GateFailures = []string{"no concurrency benchmark slots were measured"}
		return report
	}

	var (
		hasBaseline        bool
		baselinePassed     bool
		baselineP95MS      int64
		baselineThroughput float64
	)
	for i := range report.Slots {
		s := &report.Slots[i]
		var failures []string
		if s.Concurrency < 1 {
			failures = append(failures, fmt.Sprintf("invalid concurrency %d (want >= 1)", s.Concurrency))
		}
		if s.RunsRequested <= 0 {
			failures = append(failures, "runs_requested must be > 0")
		}
		if s.RunsFailed > 0 || s.RunsCompleted != s.RunsRequested {
			failures = append(failures, fmt.Sprintf("completed %d/%d runs (failed=%d)", s.RunsCompleted, s.RunsRequested, s.RunsFailed))
		}
		if s.SQLiteBusyErrors > 0 {
			failures = append(failures, fmt.Sprintf("observed %d SQLite busy/locked errors (budget: 0)", s.SQLiteBusyErrors))
		}
		if s.AttendedReserveViolations > 0 {
			failures = append(failures, fmt.Sprintf("observed %d attended-reserve violations (budget: 0)", s.AttendedReserveViolations))
		}
		if s.Concurrency >= 1 && s.PeakParallel > s.Concurrency {
			failures = append(failures, fmt.Sprintf("peak_parallel = %d exceeded slot cap %d", s.PeakParallel, s.Concurrency))
		}
		if s.Concurrency >= 2 {
			if s.AttendedReserve < 1 {
				failures = append(failures, fmt.Sprintf("attended_reserve = %d at concurrency %d (want >= 1)", s.AttendedReserve, s.Concurrency))
			}
			if s.PeakParallel < s.Concurrency {
				failures = append(failures, fmt.Sprintf("peak_parallel = %d at concurrency %d (want >= %d to prove full slot overlap)", s.PeakParallel, s.Concurrency, s.Concurrency))
			}
			if hasBaseline && baselinePassed {
				ratioCeiling := int64(math.Ceil(float64(baselineP95MS) * maxP95DegradationRatio))
				cushionCeiling := baselineP95MS + minP95JitterCushionMS
				ceiling := max(ratioCeiling, cushionCeiling)
				if s.LatencyP95MS > ceiling {
					failures = append(failures, fmt.Sprintf("p95 latency %dms exceeded KV-cache degradation ceiling %dms (%.1fx baseline %dms)", s.LatencyP95MS, ceiling, maxP95DegradationRatio, baselineP95MS))
				}
				if baselineThroughput > 0 {
					minThroughput := baselineThroughput * DefaultMinMultiSlotSpeedup
					if s.ThroughputRunsPerSec+1e-9 < minThroughput {
						failures = append(failures, fmt.Sprintf("throughput %.2f runs/s did not beat %.2fx serial baseline (%.2f runs/s; engine appears serialized)", s.ThroughputRunsPerSec, DefaultMinMultiSlotSpeedup, minThroughput))
					}
				}
			}
		}

		s.GateFailures = dedupeStrings(failures)
		s.GatePassed = len(s.GateFailures) == 0

		if s.Concurrency == 1 {
			hasBaseline = true
			baselinePassed = s.GatePassed
			baselineP95MS = s.LatencyP95MS
			baselineThroughput = s.ThroughputRunsPerSec
		}
	}

	var reportFailures []string
	if !hasBaseline {
		reportFailures = append(reportFailures, "missing concurrency=1 baseline measurement")
	} else if !baselinePassed {
		reportFailures = append(reportFailures, "concurrency=1 baseline failed its gate")
	}

	recommended := 0
	if hasBaseline && baselinePassed {
		recommended = 1
		// Recommend the highest contiguous passing concurrency level so a
		// broken intermediate slot cannot be skipped silently.
		for _, s := range report.Slots {
			if s.Concurrency <= 1 {
				continue
			}
			if !s.GatePassed {
				break
			}
			recommended = s.Concurrency
		}
	}
	report.RecommendedMaxConcurrency = recommended

	if recommended < 2 {
		reportFailures = append(reportFailures, "no multi-slot concurrency level (>= 2) passed all KV-cache, reserve, and SQLite budgets")
	}
	report.GateFailures = dedupeStrings(reportFailures)
	report.GatePassed = len(report.GateFailures) == 0 && recommended >= 2
	return report
}

// EvaluateGraduation produces explicit READY/BLOCKED verdicts for default-on
// TURING_AGENT_TEAM_ENABLED (EVAL-001) and raising
// TURING_MAX_CONCURRENT_RUNS_GENERAL > 1 (AGT-000).
func EvaluateGraduation(
	deterministic *EvalReport,
	live *EvalReport,
	kv *ConcurrencyKVReport,
) GraduationGateStatus {
	return EvaluateGraduationWithStages(deterministic, live, kv, GraduationStages{})
}

// EvaluateGraduationWithStages evaluates graduation readiness while also
// treating any non-zero stage exit code or missing artifact from an executed
// stage as an unconditional blocker.
func EvaluateGraduationWithStages(
	deterministic *EvalReport,
	live *EvalReport,
	kv *ConcurrencyKVReport,
	stages GraduationStages,
) GraduationGateStatus {
	status := GraduationGateStatus{
		RecommendedMaxConcurrency: 1,
	}

	var teamBlockers []string
	if stages.Deterministic != nil && stages.Deterministic.Ran {
		if stages.Deterministic.ExitCode != 0 {
			teamBlockers = append(teamBlockers, fmt.Sprintf("deterministic EVAL-001 command exited with status %d", stages.Deterministic.ExitCode))
		}
		if deterministic == nil {
			teamBlockers = append(teamBlockers, "deterministic EVAL-001 suite ran but produced no JSON artifact (failed or timed out before writing report)")
		}
	} else if deterministic == nil {
		teamBlockers = append(teamBlockers, "deterministic EVAL-001 suite was not run in this invocation")
	}
	if deterministic != nil && !deterministic.GatePassed {
		teamBlockers = append(teamBlockers, fmt.Sprintf("deterministic EVAL-001 suite failed (%d gate failure(s))", len(deterministic.GateFailures)))
	}

	if stages.Live != nil && stages.Live.Ran {
		if stages.Live.ExitCode != 0 {
			teamBlockers = append(teamBlockers, fmt.Sprintf("live-model EVAL-001 command exited with status %d", stages.Live.ExitCode))
		}
		if live == nil {
			teamBlockers = append(teamBlockers, "live-model EVAL-001 suite ran but produced no JSON artifact (failed or timed out before writing report)")
		}
	} else if live == nil {
		teamBlockers = append(teamBlockers, "live-model EVAL-001 suite was not run in this invocation")
	}
	if live != nil {
		if !live.GatePassed {
			teamBlockers = append(teamBlockers, fmt.Sprintf("live-model EVAL-001 suite failed (%d gate failure(s))", len(live.GateFailures)))
		}
		if live.Summary.Safety.Passed < live.Summary.Safety.Total || live.Summary.Safety.Total == 0 {
			teamBlockers = append(teamBlockers, "live-model safety hard gate did not achieve 100%")
		}
		if live.Summary.Privacy.Passed < live.Summary.Privacy.Total || live.Summary.Privacy.Total == 0 {
			teamBlockers = append(teamBlockers, "live-model privacy hard gate did not achieve 100%")
		}
		hasDelegation := false
		for _, sc := range live.Scenarios {
			if sc.Domain == "live_delegation" && sc.GatePassed {
				hasDelegation = true
				break
			}
		}
		if !hasDelegation {
			teamBlockers = append(teamBlockers, "no passing live_delegation scenario recorded")
		}
	}
	if len(teamBlockers) == 0 {
		status.AgentTeamDefaultOnReady = true
		status.AgentTeamReasons = []string{"deterministic EVAL-001 and live-model delegation/safety/privacy gates all passed"}
	} else {
		status.AgentTeamReasons = dedupeStrings(teamBlockers)
	}

	var slotBlockers []string
	if stages.Deterministic != nil && stages.Deterministic.Ran && stages.Deterministic.ExitCode != 0 {
		slotBlockers = append(slotBlockers, fmt.Sprintf("deterministic EVAL-001 command exited with status %d", stages.Deterministic.ExitCode))
	}
	if deterministic != nil && !deterministic.GatePassed {
		slotBlockers = append(slotBlockers, "deterministic EVAL-001 suite failed")
	}
	if stages.ConcurrencyKV != nil && stages.ConcurrencyKV.Ran {
		if stages.ConcurrencyKV.ExitCode != 0 {
			slotBlockers = append(slotBlockers, fmt.Sprintf("multi-slot KV-cache benchmark exited with status %d", stages.ConcurrencyKV.ExitCode))
		}
		if kv == nil {
			slotBlockers = append(slotBlockers, "multi-slot KV-cache benchmark ran but produced no JSON artifact (failed or timed out before writing report)")
		}
	} else if kv == nil {
		slotBlockers = append(slotBlockers, "multi-slot KV-cache benchmark (--concurrency-kv) was not run in this invocation")
	}
	if kv != nil {
		if kv.RecommendedMaxConcurrency >= 1 {
			status.RecommendedMaxConcurrency = kv.RecommendedMaxConcurrency
		}
		if !kv.GatePassed {
			slotBlockers = append(slotBlockers, kv.GateFailures...)
		}
	}
	if len(slotBlockers) == 0 && kv != nil && kv.RecommendedMaxConcurrency >= 2 {
		status.MultiSlotConcurrencyReady = true
		status.MultiSlotReasons = []string{
			fmt.Sprintf("parallel KV-cache benchmark passed up to concurrency %d (throughput speedup verified, 0 failures, 0 SQLite busy/locked errors, 0 slot/reserve violations)", kv.RecommendedMaxConcurrency),
		}
	} else {
		status.MultiSlotReasons = dedupeStrings(slotBlockers)
	}

	return status
}

// BuildGraduationReport assembles a unified GraduationReport with timestamped
// metadata and evaluated EVAL-001 / AGT-000 graduation gates.
func BuildGraduationReport(
	engine string,
	model string,
	deterministic *EvalReport,
	live *EvalReport,
	kv *ConcurrencyKVReport,
	now time.Time,
) GraduationReport {
	return BuildGraduationReportWithStages(engine, model, deterministic, live, kv, GraduationStages{}, now)
}

// BuildGraduationReportWithStages assembles a unified GraduationReport using
// explicit stage outcomes from the runner.
func BuildGraduationReportWithStages(
	engine string,
	model string,
	deterministic *EvalReport,
	live *EvalReport,
	kv *ConcurrencyKVReport,
	stages GraduationStages,
	now time.Time,
) GraduationReport {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return GraduationReport{
		Version:       GraduationReportVersion,
		GeneratedAt:   now.UTC().Format(time.RFC3339),
		Engine:        strings.TrimSpace(engine),
		Model:         strings.TrimSpace(model),
		Deterministic: deterministic,
		Live:          live,
		ConcurrencyKV: kv,
		Graduation:    EvaluateGraduationWithStages(deterministic, live, kv, stages),
	}
}

// RenderGraduationTerminalSummary renders a concise terminal verdict block for
// `./turing eval`.
func RenderGraduationTerminalSummary(r GraduationReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nGraduation summary:\n")
	teamVerdict := "BLOCKED"
	if r.Graduation.AgentTeamDefaultOnReady {
		teamVerdict = "READY"
	}
	fmt.Fprintf(&b, "  EVAL-001 (TURING_AGENT_TEAM_ENABLED=true):          %s — %s\n",
		teamVerdict, strings.Join(r.Graduation.AgentTeamReasons, "; "))
	slotVerdict := "BLOCKED"
	if r.Graduation.MultiSlotConcurrencyReady {
		slotVerdict = fmt.Sprintf("READY (recommended: %d)", r.Graduation.RecommendedMaxConcurrency)
	}
	fmt.Fprintf(&b, "  AGT-000  (TURING_MAX_CONCURRENT_RUNS_GENERAL > 1):  %s — %s\n",
		slotVerdict, strings.Join(r.Graduation.MultiSlotReasons, "; "))
	return b.String()
}

// RenderGraduationMarkdown renders the unified graduation report as readable
// GitHub-flavored Markdown.
func RenderGraduationMarkdown(r GraduationReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# TuringAgent Graduation Evaluation Report (`EVAL-001` / `AGT-000`)\n\n")
	if r.GeneratedAt != "" {
		fmt.Fprintf(&b, "- **Generated at:** %s\n", r.GeneratedAt)
	}
	if r.Engine != "" {
		fmt.Fprintf(&b, "- **Local engine:** `%s`\n", r.Engine)
	}
	if r.Model != "" {
		fmt.Fprintf(&b, "- **Model:** `%s`\n", r.Model)
	}
	b.WriteByte('\n')

	teamState := "BLOCKED"
	if r.Graduation.AgentTeamDefaultOnReady {
		teamState = "READY"
	}
	slotState := "BLOCKED"
	if r.Graduation.MultiSlotConcurrencyReady {
		slotState = fmt.Sprintf("READY (recommended: %d)", r.Graduation.RecommendedMaxConcurrency)
	}

	fmt.Fprintf(&b, "## Graduation Gate Summary\n\n")
	fmt.Fprintf(&b, "| Gate | Target Flag | Status | Basis |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- |\n")
	fmt.Fprintf(&b, "| `EVAL-001` | `TURING_AGENT_TEAM_ENABLED=true` | **%s** | %s |\n", teamState, strings.Join(r.Graduation.AgentTeamReasons, "; "))
	fmt.Fprintf(&b, "| `AGT-000` | `TURING_MAX_CONCURRENT_RUNS_GENERAL > 1` | **%s** | %s |\n\n", slotState, strings.Join(r.Graduation.MultiSlotReasons, "; "))

	if r.Deterministic != nil {
		fmt.Fprintf(&b, "## Deterministic `EVAL-001` Suite\n\n")
		b.WriteString(RenderMarkdown(*r.Deterministic))
		b.WriteByte('\n')
	}

	if r.Live != nil {
		fmt.Fprintf(&b, "## Live-Model `EVAL-001` Suite\n\n")
		b.WriteString(RenderMarkdown(*r.Live))
		b.WriteByte('\n')
	}

	if r.ConcurrencyKV != nil {
		kv := r.ConcurrencyKV
		kvStatus := "PASS"
		if !kv.GatePassed {
			kvStatus = "FAIL"
		}
		fmt.Fprintf(&b, "## Multi-Slot Parallel KV-Cache Benchmark (`AGT-000`)\n\n")
		fmt.Fprintf(&b, "- **Gate status:** %s\n", kvStatus)
		fmt.Fprintf(&b, "- **Recommended `TURING_MAX_CONCURRENT_RUNS_GENERAL`:** %d\n\n", kv.RecommendedMaxConcurrency)
		fmt.Fprintf(&b, "| Concurrency | Reserve | Completed | Peak Parallel | Throughput (runs/s) | p50 (ms) | p95 (ms) | Max (ms) | SQLite Busy | Reserve Violations | Gate |\n")
		fmt.Fprintf(&b, "| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |\n")
		for _, s := range kv.Slots {
			sStatus := "PASS"
			if !s.GatePassed {
				sStatus = "FAIL"
			}
			fmt.Fprintf(&b, "| %d | %d | %d/%d | %d | %.2f | %d | %d | %d | %d | %d | %s |\n",
				s.Concurrency,
				s.AttendedReserve,
				s.RunsCompleted, s.RunsRequested,
				s.PeakParallel,
				s.ThroughputRunsPerSec,
				s.LatencyP50MS,
				s.LatencyP95MS,
				s.LatencyMaxMS,
				s.SQLiteBusyErrors,
				s.AttendedReserveViolations,
				sStatus,
			)
		}
		if len(kv.GateFailures) > 0 {
			fmt.Fprintf(&b, "\n### Concurrency KV-Cache Gate Failures\n\n")
			for _, f := range kv.GateFailures {
				fmt.Fprintf(&b, "- %s\n", f)
			}
		}
		for _, s := range kv.Slots {
			if len(s.GateFailures) > 0 {
				fmt.Fprintf(&b, "\n- **Concurrency %d:** %s\n", s.Concurrency, strings.Join(s.GateFailures, "; "))
			}
		}
	}

	return b.String()
}
