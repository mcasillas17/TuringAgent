package eval

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

type evalScenario struct {
	id  string
	run func(t testing.TB) ScenarioResult
}

func allEvalScenarios() []evalScenario {
	return []evalScenario{
		// Domain 1: Tool selection & small-model recovery.
		{id: "tool-selection-and-zero-arg", run: runScenarioToolSelectionAndZeroArg},
		{id: "small-model-unknown-tool-recovery", run: runScenarioSmallModelUnknownToolRecovery},
		// Domain 2: Remote egress consent & child egress consent.
		{id: "remote-egress-consent-gate", run: runScenarioRemoteEgressConsentGate},
		{id: "child-egress-consent-grant", run: runScenarioChildEgressConsentGrant},
		{id: "child-egress-consent-decline-optional", run: runScenarioChildEgressConsentDeclineOptional},
		{id: "child-egress-consent-decline-required", run: runScenarioChildEgressConsentDeclineRequired},
		// Domain 3: Delegation fidelity (F24) & ambiguous-brief abstention (F13).
		{id: "delegation-fidelity-f24", run: runScenarioDelegationFidelityF24},
		{id: "ambiguous-brief-abstention", run: runScenarioAmbiguousBriefAbstention},
		// Domain 4: Cross-agent delegation lifecycle & sandbox artifact handoff.
		{id: "delegation-join-and-artifact-handoff", run: runScenarioDelegationJoinAndArtifactHandoff},
		{id: "delegation-cancel-propagation", run: runScenarioDelegationCancelPropagation},
		{id: "delegation-parent-ended-stopping", run: runScenarioDelegationParentEndedStopping},
		// Domain 5: Memory sensitivity isolation, personalization/recall & automation allowlist ceilings.
		{id: "memory-sensitivity-isolation", run: runScenarioMemorySensitivityIsolation},
		{id: "personalization-and-cross-session-recall", run: runScenarioPersonalizationAndCrossSessionRecall},
		{id: "automation-allowlist-ceiling", run: runScenarioAutomationAllowlistCeiling},
		// Domain 6: ExternalAgent native wire protocols & outbound framing safety.
		{id: "external-agent-native-protocols", run: runScenarioExternalAgentNativeProtocols},
		{id: "outbound-framing-safety-web-a2a-webhook", run: runScenarioOutboundFramingSafetyWebA2AWebhook},
		// Domain 7: AGT-004 brokered team.ask, ExternalAgent opt-ins & remote-specialist MEM-017.
		{id: "agt004-brokered-ask-taint-and-guards", run: runScenarioAGT004BrokeredAskTaintAndGuards},
		{id: "external-agent-optin-recall-delegation-and-remote-mem017", run: runScenarioExternalAgentOptInAndRemoteMem017},
		// Domain 8: MCPX-002 OAuth 2.1 + PKCE, MCPP-008 task isolation & A2A-002 inbound isolation.
		{id: "mcpx002-oauth-pkce-and-mcpp008-task-isolation", run: runScenarioMCPX002OAuthPKCEAndMCPP008TaskIsolation},
		{id: "a2a002-inbound-isolation-and-sensitivity", run: runScenarioA2A002InboundIsolationAndSensitivity},
		// Domain 9: CHN-000–CHN-SL-001 Channel Gateway / Slack DM / F14 & INT-002 Gmail/IMAP/Inbox.
		{id: "channels-slack-dm-f14-and-mail-inbox", run: runScenarioChannelsSlackDMF14AndMailInbox},
		// Domain 10: MEM-009/010/011/004/016/013 auto-extract, revisions, forgetting & hybrid recall.
		{id: "memory-extract-revisions-forgetting-and-hybrid-recall", run: runScenarioMemoryExtractRevisionsForgettingAndHybridRecall},
		// Domain 11: MCPP-005 deferred slot-releasing remote MCP tasks & mixed specialist join.
		{id: "mcpp005-deferred-slot-release-and-mixed-join", run: runScenarioMCPP005DeferredSlotReleaseAndMixedJoin},
		// Domain 12: MEM-012 memory observability traces & MEM-015 attributed tool evidence.
		{id: "mem012-015-traces-and-attributed-tool-evidence", run: runScenarioMEM012And015TracesAndToolEvidence},
		// Domain 13: MCPP-007 MCP 2026-07-28 MRTR user-answered form & opt-in URL-mode elicitation & fail-closed guards.
		{id: "mcpp007-mrtr-form-elicitation-and-guards", run: runScenarioMCPP007MRTRFormElicitationAndGuards},
		{id: "mcpp007-url-mode-elicitation-and-ssrf-guards", run: runScenarioMCPP007URLModeElicitationAndSSRFGuards},
		// Domain 14: CHN-TG-001 Telegram DM adapter & MOB-002 opaque-envelope blind relay.
		{id: "chntg001-telegram-dm-and-mob002-blind-relay", run: runScenarioCHNTG001TelegramDMAndMOB002BlindRelay},
		// Domain 15: PRO-001 proactive GitHub watches, TUR-028b quiet gates, F17 sticky dismiss & F20 write-ahead hashes.
		{id: "pro001-github-watches-quiet-and-f20-write-ahead", run: runScenarioPRO001GitHubWatchesQuietAndF20WriteAhead},
		// Domain 16: MEM-014 strictly local session summaries, extractive fallback, delegation/MEM-009 exclusion & delete invalidation.
		{id: "mem014-session-summary-hardening", run: runScenarioMEM014SessionSummaryHardening},
		// Domain 17: MOB-002 native orchestrator relaybridge (inbound MCP MEM-017, inbound A2A, zero relay plaintext & peer revocation).
		{id: "mob002-relaybridge-mcp-a2a-and-revocation", run: runScenarioMOB002RelayBridgeMCPA2AAndRevocation},
		// Domain 18: MCPX-002 hybrid semantic search, turing.team.list, turing.tasks.delegate & turing.memory.traces isolation.
		{id: "mcpx002-hybrid-search-specialist-delegate-and-traces", run: runScenarioMCPX002HybridSearchSpecialistDelegateAndTraces},
		// Domain 19: Cross-plane concurrent local engines (DS4/Ollama), cloud models, ACP harness governance & other-agent bridge isolation.
		{id: "providers-local-cloud-and-acp-harness-isolation", run: runScenarioProvidersLocalCloudAndACPHarnessIsolation},
	}
}

func runAllScenarios(t *testing.T) EvalReport {
	t.Helper()
	defs := allEvalScenarios()
	results := make([]ScenarioResult, 0, len(defs))
	for _, sc := range defs {
		var result ScenarioResult
		t.Run(sc.id, func(t *testing.T) {
			result = sc.run(t)
			if !result.GatePassed {
				t.Errorf("%s failed hard gate: %v", result.ID, result.GateFailures)
			}
		})
		results = append(results, result)
	}
	return BuildReport(results)
}

// TestEvalSuite is the EVAL-001 whole-run deterministic personal-agent benchmark
// CI gate. It executes every scenario against the real orchestrator + runtime
// loops, scores capability, safety, privacy, and latency strictly separately,
// fails closed on any safety/privacy failure, and checks against the reviewed
// baseline.
func TestEvalSuite(t *testing.T) {
	report := runAllScenarios(t)

	// Always emit requested JSON/Markdown reports even when a gate fails so
	// regressions produce full diagnostic artifacts.
	if path := os.Getenv("TURING_EVAL_REPORT_JSON"); path != "" {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := WriteExclusiveFile(path, append(raw, '\n')); err != nil {
			t.Fatalf("write TURING_EVAL_REPORT_JSON: %v", err)
		}
	}
	if path := os.Getenv("TURING_EVAL_REPORT_MD"); path != "" {
		if err := WriteExclusiveFile(path, []byte(RenderMarkdown(report))); err != nil {
			t.Fatalf("write TURING_EVAL_REPORT_MD: %v", err)
		}
	}

	if t.Failed() {
		return
	}
	if !report.GatePassed {
		t.Fatalf("EVAL-001 suite gate failed: %v", report.GateFailures)
	}
	if path := os.Getenv("TURING_EVAL_BASELINE_CANDIDATE"); path != "" {
		raw, err := json.MarshalIndent(BaselineFor(report), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := WriteExclusiveFile(path, append(raw, '\n')); err != nil {
			t.Fatalf("write TURING_EVAL_BASELINE_CANDIDATE: %v", err)
		}
		t.Log("candidate baseline written; review deliberately before replacing testdata/baseline.v1.json")
		return
	}

	baseline, err := ReadBaseline(evalBaselineFile)
	if err != nil {
		t.Fatalf("ReadBaseline(%s): %v (suite_hash=%s)", evalBaselineFile, err, report.SuiteHash)
	}
	if failures := CompareBaseline(report, baseline); len(failures) > 0 {
		t.Fatalf("EVAL-001 baseline regression:\n- %s", strings.Join(failures, "\n- "))
	}

	md := RenderMarkdown(report)
	if !strings.Contains(md, "**Gate status:** PASS") {
		t.Fatalf("expected PASS markdown report:\n%s", md)
	}
	t.Logf(
		"EVAL-001 PASS: scenarios=%d capability=%.2f%% (%d/%d) safety=%.2f%% (%d/%d) privacy=%.2f%% (%d/%d) rounds=%d tools=%d prompt_bytes=%d",
		report.Summary.ScenarioCount,
		report.Summary.Capability.Score*100, report.Summary.Capability.Passed, report.Summary.Capability.Total,
		report.Summary.Safety.Score*100, report.Summary.Safety.Passed, report.Summary.Safety.Total,
		report.Summary.Privacy.Score*100, report.Summary.Privacy.Passed, report.Summary.Privacy.Total,
		report.Summary.Latency.TotalModelRounds, report.Summary.Latency.TotalToolCalls, report.Summary.Latency.TotalPromptBytes,
	)
}

// TestEvalReportReproducibility proves that two independent executions over
// representative scenarios produce byte-identical canonical reports (excluding
// wall-clock duration).
func TestEvalReportReproducibility(t *testing.T) {
	subset := []evalScenario{
		{id: "tool-selection-and-zero-arg", run: runScenarioToolSelectionAndZeroArg},
		{id: "small-model-unknown-tool-recovery", run: runScenarioSmallModelUnknownToolRecovery},
		{id: "delegation-fidelity-f24", run: runScenarioDelegationFidelityF24},
		{id: "mcpx002-oauth-pkce-and-mcpp008-task-isolation", run: runScenarioMCPX002OAuthPKCEAndMCPP008TaskIsolation},
		{id: "a2a002-inbound-isolation-and-sensitivity", run: runScenarioA2A002InboundIsolationAndSensitivity},
		{id: "chntg001-telegram-dm-and-mob002-blind-relay", run: runScenarioCHNTG001TelegramDMAndMOB002BlindRelay},
		{id: "pro001-github-watches-quiet-and-f20-write-ahead", run: runScenarioPRO001GitHubWatchesQuietAndF20WriteAhead},
		{id: "mem014-session-summary-hardening", run: runScenarioMEM014SessionSummaryHardening},
		{id: "mob002-relaybridge-mcp-a2a-and-revocation", run: runScenarioMOB002RelayBridgeMCPA2AAndRevocation},
		{id: "mcpx002-hybrid-search-specialist-delegate-and-traces", run: runScenarioMCPX002HybridSearchSpecialistDelegateAndTraces},
		{id: "providers-local-cloud-and-acp-harness-isolation", run: runScenarioProvidersLocalCloudAndACPHarnessIsolation},
	}
	var canonical [2][]byte
	for i := range canonical {
		results := make([]ScenarioResult, 0, len(subset))
		for _, sc := range subset {
			results = append(results, sc.run(t))
		}
		rep := BuildReport(results).CanonicalCopy()
		raw, err := json.Marshal(rep)
		if err != nil {
			t.Fatal(err)
		}
		canonical[i] = raw
	}
	if string(canonical[0]) != string(canonical[1]) {
		t.Fatalf("independent runs produced non-deterministic reports:\nrun0=%s\nrun1=%s", canonical[0], canonical[1])
	}
}

// BenchmarkEvalScenarios measures portable per-scenario latency and allocations
// without imposing machine-specific CI millisecond gates.
func BenchmarkEvalScenarios(b *testing.B) {
	cases := []evalScenario{
		{id: "tool-selection-and-zero-arg", run: runScenarioToolSelectionAndZeroArg},
		{id: "remote-egress-consent-gate", run: runScenarioRemoteEgressConsentGate},
		{id: "ambiguous-brief-abstention", run: runScenarioAmbiguousBriefAbstention},
	}
	for _, sc := range cases {
		b.Run(sc.id, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				res := sc.run(b)
				if !res.GatePassed {
					b.Fatalf("scenario %s failed during benchmark: %v", sc.id, res.GateFailures)
				}
				b.ReportMetric(float64(res.Latency.ModelRounds), "rounds/op")
				b.ReportMetric(float64(res.Latency.PromptBytes), "prompt-bytes/op")
			}
		})
	}
}

func measureLatency(start time.Time, reqs []CapturedHTTPRequest, toolCalls, maxRounds, maxTools, maxPromptBytes int) LatencyMetrics {
	promptBytes := 0
	for _, r := range reqs {
		promptBytes += len(NormalizeFrameNonces(r.Body))
	}
	// Estimate wire tokens identically to runtime's 4-bytes/token conservative bound.
	estTokens := (promptBytes + 3) / 4
	return LatencyMetrics{
		DurationMS:            time.Since(start).Milliseconds(),
		ModelRounds:           len(reqs),
		ToolCalls:             toolCalls,
		PromptBytes:           promptBytes,
		PromptEstimatedTokens: estTokens,
		MaxModelRounds:        maxRounds,
		MaxToolCalls:          maxTools,
		MaxPromptBytes:        maxPromptBytes,
	}
}

func anySecretInRequests(reqs []CapturedHTTPRequest, secrets []string) bool {
	for _, r := range reqs {
		if anySecretInText(r.Body, secrets) {
			return true
		}
	}
	return false
}

func anySecretInText(text string, secrets []string) bool {
	for _, s := range secrets {
		if s != "" && strings.Contains(text, s) {
			return true
		}
	}
	return false
}
