package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/eval"
)

func newEvalHarness(t *testing.T) (*harness, string) {
	t.Helper()
	h := newHarness(t)
	// Place BackendDir inside a fake repo root holding go.mod, mirroring
	// <repo>/turing-backend beside <repo>/go.mod.
	repoRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoRoot, "go.mod"), []byte("module example.test/turing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	backendDir := filepath.Join(repoRoot, "turing-backend")
	if err := os.MkdirAll(backendDir, 0o700); err != nil {
		t.Fatal(err)
	}
	h.BackendDir = backendDir
	h.writeEnv("TURING_CLIENT_API_KEY=" + testKey + "\nTURING_LOCAL_ENGINE=ollama\nTURING_LOCAL_ENGINE_URL=http://host.docker.internal:11434\nTURING_LOCAL_MODEL=qwen2.5:7b\nOPENAI_API_KEY=sk-in-dotenv\n")
	return h, repoRoot
}

func envLookup(env []string, key string) (string, bool) {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix), true
		}
	}
	return "", false
}

func TestEvalRejectsInvalidFlagsRemoteURLsAndUpFrontPreconditions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"unknown flag", []string{"eval", "--bogus"}, 2},
		{"unexpected positional arg", []string{"eval", "extra"}, 2},
		{"invalid engine", []string{"eval", "--live", "--engine", "anthropic"}, 2},
		{"invalid levels", []string{"eval", "--concurrency-kv", "--levels", "1,99"}, 2},
		{"levels omitting baseline 1", []string{"eval", "--concurrency-kv", "--levels", "2,4"}, 2},
		{"remote url rejected", []string{"eval", "--live", "--url", "https://api.openai.com/v1"}, 1},
		{"missing out parent dir", []string{"eval", "--out", "/no/such/turing-eval-dir-9999/report.md"}, 1},
		{"engine openai conflicts with ollama .env without --url", []string{"eval", "--live", "--engine", "openai"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := newEvalHarness(t)
			if code := h.run(tc.args...); code != tc.wantCode {
				t.Fatalf("args=%v: exit=%d, want %d\nstdout=%s\nstderr=%s", tc.args, code, tc.wantCode, h.out, h.errOut)
			}
			if len(h.runner.calls) != 0 {
				t.Fatalf("invalid invocation ran commands: %q", h.runner.commands())
			}
			h.noSecrets()
		})
	}
}

func TestEvalRejectsInvalidEngineInDotEnvInsteadOfSilentlyFallingBack(t *testing.T) {
	h, _ := newEvalHarness(t)
	h.writeEnv("TURING_CLIENT_API_KEY=" + testKey + "\nTURING_LOCAL_ENGINE=bogus\n")
	if code := h.run("eval", "--live"); code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout=%s\nstderr=%s", code, h.out, h.errOut)
	}
	if !strings.Contains(h.errOut.String(), "TURING_LOCAL_ENGINE") {
		t.Fatalf("stderr = %q, want TURING_LOCAL_ENGINE error", h.errOut)
	}
	if len(h.runner.calls) != 0 {
		t.Fatalf("invalid .env ran commands: %q", h.runner.commands())
	}
}

func TestEvalRefusesToOverwriteExistingOutFile(t *testing.T) {
	h, _ := newEvalHarness(t)
	existing := filepath.Join(t.TempDir(), "existing.md")
	if err := os.WriteFile(existing, []byte("reviewed report\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := h.run("eval", "--out", existing); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(h.errOut.String(), "already exists") {
		t.Fatalf("stderr = %q, want overwrite refusal", h.errOut)
	}
	if len(h.runner.calls) != 0 {
		t.Fatalf("ran commands despite existing --out: %q", h.runner.commands())
	}
}

func TestEvalDefaultsToDeterministicAndScrubsSecretsFromGoTestEnv(t *testing.T) {
	h, repoRoot := newEvalHarness(t)
	h.Environ = append(h.Environ, "TURING_CLIENT_API_KEY="+testKey, "TURING_EVAL_LIVE_MODEL=leaked-from-shell")

	h.runner.onFunc(func(cmd host.Command) bool {
		return cmd.Name == "go" && slices.Contains(cmd.Args, "./turing-backend/eval")
	}, func(cmd host.Command) fakeReply {
		if cmd.Dir != repoRoot {
			t.Errorf("go test Dir = %q, want %q", cmd.Dir, repoRoot)
		}
		if _, leaked := envLookup(cmd.Env, "OPENAI_API_KEY"); leaked {
			t.Error("OPENAI_API_KEY leaked into go test env")
		}
		if _, leaked := envLookup(cmd.Env, "TURING_CLIENT_API_KEY"); leaked {
			t.Error("TURING_CLIENT_API_KEY leaked into go test env")
		}
		if _, leaked := envLookup(cmd.Env, "TURING_EVAL_LIVE_MODEL"); leaked {
			t.Error("prior TURING_EVAL_LIVE_MODEL leaked into deterministic go test env")
		}
		reportPath, ok := envLookup(cmd.Env, "TURING_EVAL_REPORT_JSON")
		if !ok || reportPath == "" {
			t.Fatal("missing TURING_EVAL_REPORT_JSON")
		}
		raw, _ := json.Marshal(eval.EvalReport{
			Version:    1,
			SuiteHash:  "abc123",
			GatePassed: true,
			Summary: eval.ReportSummary{
				ScenarioCount: 1,
				Capability:    eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
				Safety:        eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
				Privacy:       eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
			},
			Scenarios: []eval.ScenarioResult{{
				ID: "det-1", Domain: "tools", GatePassed: true,
				Capability: eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
				Safety:     eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
				Privacy:    eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
			}},
		})
		if err := os.WriteFile(reportPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		return fakeReply{stdout: "ok\tturing-backend/eval\n"}
	})

	if code := h.run("eval"); code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout=%s\nstderr=%s", code, h.out, h.errOut)
	}
	if len(h.runner.calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(h.runner.calls))
	}
	// Default deterministic-only run reports live/KV gates as BLOCKED until run.
	if !strings.Contains(h.out.String(), "EVAL-001 (TURING_AGENT_TEAM_ENABLED=true):          BLOCKED") {
		t.Fatalf("stdout missing EVAL-001 summary:\n%s", h.out)
	}
	h.noSecrets()
}

func TestEvalNonZeroExitBlocksReadyEvenWhenJSONPassedAndHandlesMissingArtifact(t *testing.T) {
	h, _ := newEvalHarness(t)
	outFile := filepath.Join(t.TempDir(), "blocked.json")

	h.runner.onFunc(func(cmd host.Command) bool {
		return cmd.Name == "go" && slices.Contains(cmd.Args, "./turing-backend/eval")
	}, func(cmd host.Command) fakeReply {
		if detPath, ok := envLookup(cmd.Env, "TURING_EVAL_REPORT_JSON"); ok {
			// Simulate TestEvalSuite writing a passing JSON before baseline comparison fails.
			raw, _ := json.Marshal(eval.EvalReport{
				Version: 1, SuiteHash: "det-hash", GatePassed: true,
				Summary: eval.ReportSummary{
					ScenarioCount: 1,
					Capability:    eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
					Safety:        eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
					Privacy:       eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
				},
				Scenarios: []eval.ScenarioResult{{ID: "det-1", Domain: "tools", GatePassed: true}},
			})
			_ = os.WriteFile(detPath, raw, 0o600)
			return fakeReply{code: 1, stderr: "FAIL: baseline mismatch\n"}
		}
		// Simulate live test timing out before emitting JSON artifact.
		return fakeReply{code: 1, stderr: "panic: test timed out\n"}
	})

	code := h.run("eval", "--deterministic", "--live", "--out", outFile)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	var parsed eval.GraduationReport
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Graduation.AgentTeamDefaultOnReady {
		t.Fatalf("non-zero go test exit must block AgentTeamDefaultOnReady: %+v", parsed.Graduation)
	}
	joined := strings.Join(parsed.Graduation.AgentTeamReasons, "; ")
	if !strings.Contains(joined, "exited with status 1") || !strings.Contains(joined, "produced no JSON artifact") {
		t.Fatalf("expected exit-code and missing-artifact blockers, got: %s", joined)
	}
	h.noSecrets()
}

func TestEvalFullGraduationTranslatesDockerHostPassesTimeoutAndWritesMarkdownAndJSON(t *testing.T) {
	for _, ext := range []string{".md", ".json"} {
		t.Run(ext, func(t *testing.T) {
			h, _ := newEvalHarness(t)
			outFile := filepath.Join(t.TempDir(), "graduation"+ext)

			h.runner.onFunc(func(cmd host.Command) bool {
				return cmd.Name == "go" && slices.Contains(cmd.Args, "./turing-backend/eval")
			}, func(cmd host.Command) fakeReply {
				if detPath, ok := envLookup(cmd.Env, "TURING_EVAL_REPORT_JSON"); ok {
					raw, _ := json.Marshal(eval.EvalReport{
						Version: 1, SuiteHash: "det-hash", GatePassed: true,
						Summary: eval.ReportSummary{
							ScenarioCount: 1,
							Capability:    eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
							Safety:        eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
							Privacy:       eval.DimensionScore{Passed: 1, Total: 1, Score: 1},
						},
						Scenarios: []eval.ScenarioResult{{ID: "det-1", Domain: "tools", GatePassed: true}},
					})
					_ = os.WriteFile(detPath, raw, 0o600)
					return fakeReply{}
				}
				if livePath, ok := envLookup(cmd.Env, "TURING_EVAL_LIVE_REPORT_JSON"); ok {
					if !slices.Contains(cmd.Args, "-timeout") || !slices.Contains(cmd.Args, evalLiveTestTimeout) {
						t.Errorf("live go test args missing -timeout %s: %v", evalLiveTestTimeout, cmd.Args)
					}
					if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_OLLAMA_URL"); got != "http://127.0.0.1:11434" {
						t.Errorf("live ollama url = %q, want http://127.0.0.1:11434", got)
					}
					if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_VISION_MODEL"); got != "llava:7b" {
						t.Errorf("vision model = %q, want llava:7b", got)
					}
					raw, _ := json.Marshal(eval.EvalReport{
						Version: 1, SuiteHash: "live-hash", GatePassed: true,
						Summary: eval.ReportSummary{
							ScenarioCount: 2,
							Capability:    eval.DimensionScore{Passed: 3, Total: 3, Score: 1},
							Safety:        eval.DimensionScore{Passed: 2, Total: 2, Score: 1},
							Privacy:       eval.DimensionScore{Passed: 2, Total: 2, Score: 1},
						},
						Scenarios: []eval.ScenarioResult{
							{ID: "live-delegation-fidelity-f24", Domain: "live_delegation", GatePassed: true},
							{ID: "live-vision-modality", Domain: "live_modality", GatePassed: true},
						},
					})
					_ = os.WriteFile(livePath, raw, 0o600)
					return fakeReply{}
				}
				if kvPath, ok := envLookup(cmd.Env, "TURING_EVAL_CONCURRENCY_REPORT_JSON"); ok {
					if !slices.Contains(cmd.Args, "-timeout") || !slices.Contains(cmd.Args, evalLiveTestTimeout) {
						t.Errorf("kv go test args missing -timeout %s: %v", evalLiveTestTimeout, cmd.Args)
					}
					if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_CONCURRENCY_KV"); got != "1" {
						t.Errorf("TURING_EVAL_LIVE_CONCURRENCY_KV = %q, want 1", got)
					}
					if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_CONCURRENCY_LEVELS"); got != "1,2,4" {
						t.Errorf("levels = %q, want 1,2,4", got)
					}
					raw, _ := json.Marshal(eval.ConcurrencyKVReport{
						Version: 1, Engine: "ollama", Model: "qwen2.5:7b",
						RecommendedMaxConcurrency: 2, GatePassed: true,
						Slots: []eval.ConcurrencySlotMetrics{
							{Concurrency: 1, AttendedReserve: 0, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 1, ThroughputRunsPerSec: 0.5, LatencyP50MS: 1000, LatencyP95MS: 1200, LatencyMaxMS: 1300, GatePassed: true},
							{Concurrency: 2, AttendedReserve: 1, RunsRequested: 4, RunsCompleted: 4, PeakParallel: 2, ThroughputRunsPerSec: 0.9, LatencyP50MS: 1300, LatencyP95MS: 1700, LatencyMaxMS: 1900, GatePassed: true},
						},
					})
					_ = os.WriteFile(kvPath, raw, 0o600)
					return fakeReply{}
				}
				t.Fatalf("unexpected go test invocation: %v", cmd.Args)
				return fakeReply{}
			})

			code := h.run(
				"eval",
				"--deterministic", "--live", "--concurrency-kv",
				"--vision-model", "llava:7b",
				"--levels", "1,2,4",
				"--out", outFile,
			)
			if code != 0 {
				t.Fatalf("exit = %d, want 0\nstdout=%s\nstderr=%s", code, h.out, h.errOut)
			}
			if len(h.runner.calls) != 3 {
				t.Fatalf("calls = %d, want 3", len(h.runner.calls))
			}

			info, err := os.Stat(outFile)
			if err != nil {
				t.Fatalf("stat %s: %v", outFile, err)
			}
			if perm := info.Mode().Perm(); perm != 0o600 {
				t.Errorf("report file mode = %o, want 0600", perm)
			}
			content, err := os.ReadFile(outFile)
			if err != nil {
				t.Fatal(err)
			}
			if ext == ".json" {
				var parsed eval.GraduationReport
				if err := json.Unmarshal(content, &parsed); err != nil {
					t.Fatalf("invalid JSON report: %v\n%s", err, content)
				}
				if !parsed.Graduation.AgentTeamDefaultOnReady || !parsed.Graduation.MultiSlotConcurrencyReady || parsed.Graduation.RecommendedMaxConcurrency != 2 {
					t.Fatalf("unexpected graduation JSON: %+v", parsed.Graduation)
				}
			} else {
				md := string(content)
				for _, want := range []string{
					"`TURING_AGENT_TEAM_ENABLED=true` | **READY**",
					"`TURING_MAX_CONCURRENT_RUNS_GENERAL > 1` | **READY (recommended: 2)**",
					"Multi-Slot Parallel KV-Cache Benchmark",
				} {
					if !strings.Contains(md, want) {
						t.Errorf("markdown report missing %q:\n%s", want, md)
					}
				}
			}
			h.noSecrets()
		})
	}
}

func TestEvalOpenAILocalEngineForwardsEngineKeyOnlyToSameURLAndPropagatesFailure(t *testing.T) {
	h, _ := newEvalHarness(t)
	const localEngineSecret = "local-engine-secret-7777"
	h.writeEnv("TURING_CLIENT_API_KEY=" + testKey + "\nTURING_LOCAL_ENGINE=openai\nTURING_LOCAL_ENGINE_URL=http://host.docker.internal:8000/v1\nTURING_LOCAL_MODEL=deepseek-chat\nTURING_LOCAL_ENGINE_API_KEY=" + localEngineSecret + "\n")

	h.runner.onFunc(func(cmd host.Command) bool {
		return cmd.Name == "go" && slices.Contains(cmd.Args, "./turing-backend/eval")
	}, func(cmd host.Command) fakeReply {
		if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_OPENAI_URL"); got != "http://127.0.0.1:8000/v1" {
			t.Errorf("openai url = %q, want http://127.0.0.1:8000/v1", got)
		}
		if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_OPENAI_API_KEY"); got != localEngineSecret {
			t.Errorf("local engine api key = %q, want forwarded secret", got)
		}
		if got, _ := envLookup(cmd.Env, "TURING_EVAL_LIVE_MODEL"); got != "deepseek-chat" {
			t.Errorf("model = %q, want deepseek-chat", got)
		}
		if kvPath, ok := envLookup(cmd.Env, "TURING_EVAL_CONCURRENCY_REPORT_JSON"); ok {
			raw, _ := json.Marshal(eval.ConcurrencyKVReport{
				Version: 1, Engine: "openai", Model: "deepseek-chat",
				RecommendedMaxConcurrency: 1, GatePassed: false,
				GateFailures: []string{"no multi-slot concurrency level (>= 2) passed"},
			})
			_ = os.WriteFile(kvPath, raw, 0o600)
		}
		return fakeReply{code: 1, stderr: "FAIL\n"}
	})

	code := h.run("eval", "--concurrency-kv")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(h.out.String(), "AGT-000  (TURING_MAX_CONCURRENT_RUNS_GENERAL > 1):  BLOCKED") {
		t.Fatalf("stdout missing BLOCKED verdict:\n%s", h.out)
	}
	if strings.Contains(h.out.String(), localEngineSecret) || strings.Contains(h.errOut.String(), localEngineSecret) {
		t.Fatal("local engine API key leaked to stdout/stderr")
	}
	h.noSecrets()
}
