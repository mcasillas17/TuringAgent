package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/registry"
	"github.com/mcasillas17/TuringAgent/turing-backend/eval"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	evalLiveTestTimeout = "45m"
	evalMaxArtifactSize = 4 * 1024 * 1024
)

type evalTarget struct {
	engine      string
	url         string
	model       string
	visionModel string
	apiKey      string
}

// evalCommand runs Turing's deterministic EVAL-001 suite, opt-in live-model
// evaluation, and/or parallel multi-slot KV-cache benchmark via `go test`
// without importing SQLite or opening the live database from cmd/turing.
func (e Env) evalCommand(ctx context.Context, args []string) int {
	set := e.flagSet("eval")
	runDeterministic := set.Bool("deterministic", false, "")
	runLive := set.Bool("live", false, "")
	runConcurrencyKV := set.Bool("concurrency-kv", false, "")
	modelFlag := set.String("model", "", "")
	visionModelFlag := set.String("vision-model", "", "")
	engineFlag := set.String("engine", "", "")
	urlFlag := set.String("url", "", "")
	levelsFlag := set.String("levels", "", "")
	outPath := set.String("out", "", "")
	if code, ok := e.parseFlags(set, args); !ok {
		return code
	}

	if !*runDeterministic && !*runLive && !*runConcurrencyKV {
		*runDeterministic = true
	}

	trimmedEngine := strings.ToLower(strings.TrimSpace(*engineFlag))
	if trimmedEngine != "" && trimmedEngine != engineOllama && trimmedEngine != engineOpenAI {
		return e.usageError("turing eval: --engine must be ollama or openai; run ./turing help")
	}
	trimmedLevels := strings.TrimSpace(*levelsFlag)
	if trimmedLevels != "" {
		if err := validateEvalLevels(trimmedLevels, *runConcurrencyKV); err != nil {
			return e.usageError("turing eval: %v", err)
		}
	}
	trimmedOut := strings.TrimSpace(*outPath)
	if err := ensureReportOutputWritable(trimmedOut); err != nil {
		return e.fail("%v", err)
	}

	repoRoot, err := e.resolveRepoRoot()
	if err != nil {
		return e.fail("%v", err)
	}

	var target evalTarget
	if *runLive || *runConcurrencyKV {
		target, err = e.resolveEvalTarget(trimmedEngine, strings.TrimSpace(*urlFlag), strings.TrimSpace(*modelFlag), strings.TrimSpace(*visionModelFlag))
		if err != nil {
			return e.fail("%v", err)
		}
	}

	tmpDir, err := os.MkdirTemp("", "turing-eval-*")
	if err != nil {
		return e.fail("could not create temporary eval artifact directory: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	var (
		detReport  *eval.EvalReport
		liveReport *eval.EvalReport
		kvReport   *eval.ConcurrencyKVReport
		stages     eval.GraduationStages
		anyFailed  bool
	)

	if *runDeterministic {
		detPath := filepath.Join(tmpDir, "deterministic.json")
		_, _ = fmt.Fprintln(e.Stdout, "Running deterministic EVAL-001 & EVAL-001a suite...")
		code, runErr := e.Runner.Run(ctx, host.Command{
			Dir:    repoRoot,
			Name:   "go",
			Args:   []string{"test", "-tags", "sqlite_fts5", "./turing-backend/eval", "-run", "^(TestModelSurfaceContract|TestEvalSuite)$", "-count=1"},
			Env:    e.evalStageEnv(map[string]string{"TURING_EVAL_REPORT_JSON": detPath}),
			Stdout: e.Stdout,
			Stderr: e.Stderr,
		})
		if runErr != nil {
			return e.fail("could not run go test for deterministic eval: %v", runErr)
		}
		outcome := eval.StageOutcome{Ran: true, ExitCode: code}
		if code != 0 {
			anyFailed = true
		}
		if parsed, parseErr := readEvalJSONArtifact[eval.EvalReport](detPath); parseErr == nil {
			detReport = parsed
			outcome.ArtifactPresent = true
			if !parsed.GatePassed {
				anyFailed = true
			}
		} else if !errors.Is(parseErr, os.ErrNotExist) {
			return e.fail("could not parse deterministic eval report: %v", parseErr)
		} else {
			anyFailed = true
		}
		stages.Deterministic = &outcome
	}

	if *runLive {
		livePath := filepath.Join(tmpDir, "live.json")
		_, _ = fmt.Fprintf(e.Stdout, "Running live-model EVAL-001 graduation suite against %s (%s)...\n", target.engine, target.model)
		extras := map[string]string{
			"TURING_EVAL_LIVE_MODEL":       target.model,
			"TURING_EVAL_LIVE_REPORT_JSON": livePath,
		}
		if target.engine == engineOpenAI {
			extras["TURING_EVAL_LIVE_OPENAI_URL"] = target.url
			if target.apiKey != "" {
				extras["TURING_EVAL_LIVE_OPENAI_API_KEY"] = target.apiKey
			}
		} else {
			extras["TURING_EVAL_LIVE_OLLAMA_URL"] = target.url
		}
		if target.visionModel != "" {
			extras["TURING_EVAL_LIVE_VISION_MODEL"] = target.visionModel
		}
		code, runErr := e.Runner.Run(ctx, host.Command{
			Dir:    repoRoot,
			Name:   "go",
			Args:   []string{"test", "-tags", "sqlite_fts5", "-timeout", evalLiveTestTimeout, "./turing-backend/eval", "-run", "^TestLiveModelEvaluation$", "-v", "-count=1"},
			Env:    e.evalStageEnv(extras),
			Stdout: e.Stdout,
			Stderr: e.Stderr,
		})
		if runErr != nil {
			return e.fail("could not run go test for live eval: %v", runErr)
		}
		outcome := eval.StageOutcome{Ran: true, ExitCode: code}
		if code != 0 {
			anyFailed = true
		}
		if parsed, parseErr := readEvalJSONArtifact[eval.EvalReport](livePath); parseErr == nil {
			liveReport = parsed
			outcome.ArtifactPresent = true
			if !parsed.GatePassed {
				anyFailed = true
			}
		} else if !errors.Is(parseErr, os.ErrNotExist) {
			return e.fail("could not parse live eval report: %v", parseErr)
		} else {
			anyFailed = true
		}
		stages.Live = &outcome
	}

	if *runConcurrencyKV {
		kvPath := filepath.Join(tmpDir, "concurrency_kv.json")
		_, _ = fmt.Fprintf(e.Stdout, "Running parallel multi-slot KV-cache benchmark (AGT-000) against %s (%s)...\n", target.engine, target.model)
		extras := map[string]string{
			"TURING_EVAL_LIVE_CONCURRENCY_KV":     "1",
			"TURING_EVAL_LIVE_MODEL":              target.model,
			"TURING_EVAL_CONCURRENCY_REPORT_JSON": kvPath,
		}
		if target.engine == engineOpenAI {
			extras["TURING_EVAL_LIVE_OPENAI_URL"] = target.url
			if target.apiKey != "" {
				extras["TURING_EVAL_LIVE_OPENAI_API_KEY"] = target.apiKey
			}
		} else {
			extras["TURING_EVAL_LIVE_OLLAMA_URL"] = target.url
		}
		if trimmedLevels != "" {
			extras["TURING_EVAL_LIVE_CONCURRENCY_LEVELS"] = trimmedLevels
		}
		code, runErr := e.Runner.Run(ctx, host.Command{
			Dir:    repoRoot,
			Name:   "go",
			Args:   []string{"test", "-tags", "sqlite_fts5", "-timeout", evalLiveTestTimeout, "./turing-backend/eval", "-run", "^TestLiveConcurrencyKVBenchmark$", "-v", "-count=1"},
			Env:    e.evalStageEnv(extras),
			Stdout: e.Stdout,
			Stderr: e.Stderr,
		})
		if runErr != nil {
			return e.fail("could not run go test for concurrency KV-cache benchmark: %v", runErr)
		}
		outcome := eval.StageOutcome{Ran: true, ExitCode: code}
		if code != 0 {
			anyFailed = true
		}
		if parsed, parseErr := readEvalJSONArtifact[eval.ConcurrencyKVReport](kvPath); parseErr == nil {
			kvReport = parsed
			outcome.ArtifactPresent = true
			if !parsed.GatePassed {
				anyFailed = true
			}
		} else if !errors.Is(parseErr, os.ErrNotExist) {
			return e.fail("could not parse concurrency KV-cache report: %v", parseErr)
		} else {
			anyFailed = true
		}
		stages.ConcurrencyKV = &outcome
	}

	gradReport := eval.BuildGraduationReportWithStages(target.engine, target.model, detReport, liveReport, kvReport, stages, time.Now().UTC())
	_, _ = fmt.Fprint(e.Stdout, eval.RenderGraduationTerminalSummary(gradReport))

	if trimmedOut != "" {
		var payload []byte
		if strings.HasSuffix(strings.ToLower(trimmedOut), ".json") {
			raw, marshalErr := json.MarshalIndent(gradReport, "", "  ")
			if marshalErr != nil {
				return e.fail("could not encode graduation report JSON: %v", marshalErr)
			}
			payload = append(raw, '\n')
		} else {
			payload = []byte(eval.RenderGraduationMarkdown(gradReport))
		}
		if writeErr := eval.WriteExclusiveFile(trimmedOut, payload); writeErr != nil {
			return e.fail("could not write report to %s: %v", trimmedOut, writeErr)
		}
		_, _ = fmt.Fprintf(e.Stdout, "Graduation report written to %s (mode 0600).\n", trimmedOut)
	}

	if anyFailed {
		return 1
	}
	return 0
}

func (e Env) resolveRepoRoot() (string, error) {
	parent := filepath.Dir(e.BackendDir)
	if info, err := os.Stat(filepath.Join(parent, "go.mod")); err == nil && !info.IsDir() {
		return parent, nil
	}
	if info, err := os.Stat(filepath.Join(e.BackendDir, "go.mod")); err == nil && !info.IsDir() {
		return e.BackendDir, nil
	}
	return "", fmt.Errorf("could not locate go.mod beside %s; ./turing eval requires a TuringAgent source checkout", e.BackendDir)
}

func (e Env) resolveEvalTarget(engineFlag, urlFlag, modelFlag, visionModelFlag string) (evalTarget, error) {
	var target evalTarget
	fullOverride := engineFlag != "" && urlFlag != "" && modelFlag != ""
	if file, err := e.readDotEnv(); err == nil {
		settings, resolveErr := resolveEngine(file)
		if resolveErr != nil {
			if !fullOverride {
				return evalTarget{}, resolveErr
			}
		} else {
			target.engine = settings.engine
			// Only inherit URL, model, and engine API key from .env when the
			// CLI did not switch to a different engine type.
			if engineFlag == "" || engineFlag == settings.engine {
				target.url = settings.url
				target.model = settings.model
				target.apiKey = settings.apiKey
			}
		}
	} else if !errors.Is(err, errNoDotEnv) {
		return evalTarget{}, err
	}

	if engineFlag != "" {
		target.engine = engineFlag
	}
	if target.engine == "" {
		target.engine = engineOllama
	}
	if urlFlag != "" {
		// Do not forward a saved engine API key to a different explicit URL.
		if target.url != "" && urlFlag != target.url {
			target.apiKey = ""
		}
		target.url = urlFlag
	}
	if target.url == "" {
		if target.engine == engineOpenAI {
			return evalTarget{}, errors.New("--url (or TURING_LOCAL_ENGINE_URL in .env) is required when --engine openai is selected")
		}
		target.url = "http://127.0.0.1:11434"
	}
	if modelFlag != "" {
		target.model = modelFlag
	}
	if target.model == "" {
		if target.engine == engineOpenAI {
			return evalTarget{}, errors.New("--model (or TURING_LOCAL_MODEL in .env) is required when --engine openai is selected")
		}
		target.model = defaultLocalModel
	}
	target.visionModel = visionModelFlag

	hostURL, err := normalizeHostLocalEvalURL(target.url)
	if err != nil {
		return evalTarget{}, err
	}
	target.url = hostURL
	return target, nil
}

// normalizeHostLocalEvalURL validates that rawURL is a strictly local endpoint
// via egress.ParseLocalEndpoint and translates Docker's host.docker.internal
// alias to 127.0.0.1 so host-executed `go test` reaches the local engine.
func normalizeHostLocalEvalURL(rawURL string) (string, error) {
	ep, err := egress.ParseLocalEndpoint(rawURL)
	if err != nil {
		return "", fmt.Errorf("eval endpoint must be a local http/https URL on this machine (no credentials, query, or fragment): %w", err)
	}
	parsed, err := url.Parse(ep.Canonical)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(parsed.Hostname(), dockerInternalHost) {
		parsed.Host = joinHostPort(loopback, parsed.Port())
	}
	return parsed.String(), nil
}

func validateEvalLevels(raw string, requireBaseline bool) error {
	parts := strings.Split(raw, ",")
	levels := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 16 {
			return fmt.Errorf("--levels must be comma-separated integers between 1 and 16 (got %q)", strings.TrimSpace(p))
		}
		levels = append(levels, n)
	}
	if requireBaseline && !slices.Contains(levels, 1) {
		return errors.New("--levels must include 1 for the serial baseline measurement")
	}
	return nil
}

func ensureReportOutputWritable(outPath string) error {
	if strings.TrimSpace(outPath) == "" {
		return nil
	}
	parent := filepath.Dir(outPath)
	info, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("output directory %s is not accessible: %w", parent, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output parent path %s is not a directory", parent)
	}
	if _, err := os.Stat(outPath); err == nil {
		return fmt.Errorf("output file %s already exists; choose a new path so reviewed reports are not overwritten", outPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check output path %s: %w", outPath, err)
	}
	return nil
}

func readEvalJSONArtifact[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > evalMaxArtifactSize {
		return nil, fmt.Errorf("artifact %s exceeds %d-byte limit", path, evalMaxArtifactSize)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// evalStageEnv returns a scrubbed copy of e.Environ with all backend secret
// and config variables plus prior TURING_EVAL_* variables stripped, then adds
// only the explicit stage overrides.
func (e Env) evalStageEnv(extra map[string]string) []string {
	skip := make(map[string]bool)
	for _, name := range registry.StripNames() {
		skip[name] = true
	}
	for name := range extra {
		skip[name] = true
	}
	env := make([]string, 0, len(e.Environ)+len(extra))
	for _, entry := range e.Environ {
		name, _, _ := strings.Cut(entry, "=")
		if skip[name] || strings.HasPrefix(name, "TURING_EVAL_") {
			continue
		}
		env = append(env, entry)
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}
