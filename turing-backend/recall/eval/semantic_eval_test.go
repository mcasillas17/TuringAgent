package eval

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	runtimekit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	storekit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
)

// deterministicSemanticEmbedder models a strictly local offline embedder for
// CI without requiring a live Ollama/OpenAI daemon. It maps semantically
// related concepts (for example bicycle/cellar and bike/underground) to nearby
// unit vectors and assigns orthogonal vectors to unrelated topics so abstention
// and exact-ID cases remain clean.
type deterministicSemanticEmbedder struct {
	model string
	err   error
	delay time.Duration
}

func (e *deterministicSemanticEmbedder) Model() string { return e.model }

func (e *deterministicSemanticEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if e.delay > 0 {
		select {
		case <-time.After(e.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = fixtureConceptVector(text)
	}
	return out, nil
}

func fixtureConceptVector(text string) []float32 {
	lower := strings.ToLower(text)
	// 40-dim deterministic offline fixture embedding:
	// - dims 0..6: domain concept axes (paraphrase bridge for bicycle/bike & cellar/underground)
	// - dim 7: shared low background component so unrelated pairs have realistic
	//   non-zero cosine (~0.08..0.30), actively testing minSemanticCosine (0.55)
	// - dims 8..39: SHA-256 hashed signed projections for out-of-domain texts so
	//   distinct unrelated queries/messages stay nearly orthogonal.
	vec := make([]float32, 40)
	vec[7] = 0.25
	matched := false
	if strings.Contains(lower, "bicycle") || strings.Contains(lower, "bike") {
		vec[0] = 0.85
		matched = true
	}
	if strings.Contains(lower, "cellar") || strings.Contains(lower, "underground") || strings.Contains(lower, "basement") {
		vec[1] = 0.85
		matched = true
	}
	if strings.Contains(lower, "quartz") || strings.Contains(lower, "qx771") {
		vec[2] = 1.0
		matched = true
	}
	if strings.Contains(lower, "atlas") || strings.Contains(lower, "launch") {
		vec[3] = 1.0
		matched = true
	}
	if strings.Contains(lower, "nebula") || strings.Contains(lower, "port") {
		vec[4] = 1.0
		matched = true
	}
	if strings.Contains(lower, "violet") || strings.Contains(lower, "lantern") {
		vec[5] = 1.0
		matched = true
	}
	if strings.Contains(text, "東京") || strings.Contains(text, "研究室") {
		vec[6] = 1.0
		matched = true
	}
	if !matched {
		sum := sha256.Sum256([]byte(lower))
		for i := 0; i < 32; i++ {
			if sum[i]&1 == 0 {
				vec[8+i] = 0.20
			} else {
				vec[8+i] = -0.20
			}
		}
	}
	return vec
}

type semanticModeMetrics struct {
	MacroRecallAt5      float64 `json:"macro_recall_at_5"`
	MacroMRRAt5         float64 `json:"macro_mrr_at_5"`
	MacroNDCGAt5        float64 `json:"macro_ndcg_at_5"`
	ParaphraseRecallAt5 float64 `json:"paraphrase_recall_at_5"`
	ExactIDRecallAt5    float64 `json:"exact_id_recall_at_5"`
	CJKMacroRecallAt5   float64 `json:"cjk_macro_recall_at_5"`
	NoSupportAbstained  bool    `json:"no_support_abstained"`
	TotalStaleSources   int     `json:"total_stale_sources"`
}

type semanticComparisonReport struct {
	Version    int                 `json:"version"`
	CorpusHash string              `json:"corpus_sha256"`
	Disabled   semanticModeMetrics `json:"disabled"`
	Enabled    semanticModeMetrics `json:"enabled"`
}

func runSemanticSuite(t *testing.T, c corpus, embedder storekit.RecallEmbedder) semanticModeMetrics {
	t.Helper()
	var (
		allRecall  []*quality
		cjkRecall  []*quality
		paraphrase float64
		exactID    float64
		abstained  bool
		totalStale int
	)
	for _, test := range c.Cases {
		h := newCaseHarness(t, c, test)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		if embedder != nil {
			if _, err := h.store.SyncPendingEmbeddings(ctx, embedder, 256); err != nil {
				cancel()
				t.Fatalf("%s SyncPendingEmbeddings: %v", test.ID, err)
			}
			// Withdrawing and deleted sessions must never have stored vectors.
			for _, hidden := range []string{"ses_deleting", "ses_deleted"} {
				cnt, err := h.store.EmbeddingCountForSession(ctx, hidden)
				if err != nil || cnt != 0 {
					cancel()
					t.Fatalf("%s: hidden session %s has %d embeddings (err=%v), want 0", test.ID, hidden, cnt, err)
				}
			}
			h.store.SetEmbedder(embedder)
		}
		o := observation{RPC: []string{}, Legacy: []string{}, Snippets: map[string]string{}, Bodies: map[string]string{}}
		var err error
		o.Execution, err = runtimekit.ExecuteRecall(ctx, h.conn, caseJob(test), test.Window)
		cancel()
		if err != nil {
			t.Fatalf("%s ExecuteRecall: %v", test.ID, err)
		}
		// Evaluate runtime selection & hard privacy/framing/bound gates.
		res, hard := evaluate(c, test, o)
		for _, gate := range hard {
			// Skip RPC-only checks since we only executed runtime recall here.
			if gate == "projection-agreement" || gate == "scope" {
				continue
			}
			t.Fatalf("%s semantic hard gate failed: %s (all: %v)", test.ID, gate, hard)
		}
		q5 := res.Recall.At["5"]
		allRecall = append(allRecall, q5)
		if strings.HasPrefix(test.ID, "cjk-") {
			cjkRecall = append(cjkRecall, q5)
		}
		if test.ID == "paraphrase-miss" && q5 != nil {
			paraphrase = q5.Recall
		}
		if test.ID == "exact-id" && q5 != nil {
			exactID = q5.Recall
		}
		if test.ID == "no-support" && res.Recall.Evidence.Abstained != nil {
			abstained = *res.Recall.Evidence.Abstained
		}
		totalStale += res.Recall.Evidence.StaleCount
	}
	macro := meanQuality(allRecall)
	cjkMacro := meanQuality(cjkRecall)
	return semanticModeMetrics{
		MacroRecallAt5:      round6(macro.Recall),
		MacroMRRAt5:         round6(macro.MRR),
		MacroNDCGAt5:        round6(macro.NDCG),
		ParaphraseRecallAt5: round6(paraphrase),
		ExactIDRecallAt5:    round6(exactID),
		CJKMacroRecallAt5:   round6(cjkMacro.Recall),
		NoSupportAbstained:  abstained,
		TotalStaleSources:   totalStale,
	}
}

func round6(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

// TestSemanticRetrievalEnabledVsDisabledMetrics verifies MEM-013's entry gate
// and acceptance criteria deterministically without any live model or network:
//   - enabled improves labelled paraphrase Recall@5 (0.0 -> 1.0)
//   - exact-ID, CJK Recall@5, abstention, and stale-source count do not regress
//   - lexical fallback works when the local embedder fails or times out
//   - session deletion removes every derived vector row transactionally
//   - enabled-vs-disabled metrics match the checked-in artifact
func TestSemanticRetrievalEnabledVsDisabledMetrics(t *testing.T) {
	c, err := loadCorpus(fixtureBytes(t))
	if err != nil {
		t.Fatal(err)
	}

	disabled := runSemanticSuite(t, c, nil)
	enabled := runSemanticSuite(t, c, &deterministicSemanticEmbedder{model: "fixture-local-embed-v1"})

	if disabled.ParaphraseRecallAt5 != 0 || enabled.ParaphraseRecallAt5 != 1 {
		t.Fatalf("paraphrase Recall@5 disabled=%v enabled=%v, want 0 -> 1", disabled.ParaphraseRecallAt5, enabled.ParaphraseRecallAt5)
	}
	if enabled.MacroRecallAt5 <= disabled.MacroRecallAt5 {
		t.Fatalf("macro Recall@5 did not improve: disabled=%v enabled=%v", disabled.MacroRecallAt5, enabled.MacroRecallAt5)
	}
	if enabled.ExactIDRecallAt5 < disabled.ExactIDRecallAt5 || enabled.CJKMacroRecallAt5 < disabled.CJKMacroRecallAt5 {
		t.Fatalf("lexical regression: disabled=%+v enabled=%+v", disabled, enabled)
	}
	if !enabled.NoSupportAbstained {
		t.Fatalf("no-support failed to abstain with semantic enabled")
	}
	if enabled.TotalStaleSources > disabled.TotalStaleSources {
		t.Fatalf("stale sources increased: disabled=%d enabled=%d", disabled.TotalStaleSources, enabled.TotalStaleSources)
	}

	got := semanticComparisonReport{
		Version:    1,
		CorpusHash: c.Hash,
		Disabled:   disabled,
		Enabled:    enabled,
	}
	if path := os.Getenv("TURING_SEMANTIC_METRICS_CANDIDATE"); path != "" {
		writeNewJSON(t, path, got)
		return
	}
	raw, err := readBounded("testdata/semantic_metrics.v1.json")
	if err != nil {
		t.Fatalf("read checked-in semantic metrics: %v", err)
	}
	var want semanticComparisonReport
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("semantic enabled-vs-disabled metrics drifted:\n got %+v\nwant %+v", got, want)
	}

	// Prove lexical fallback on embedder failure and timeout.
	for name, badEmbedder := range map[string]*deterministicSemanticEmbedder{
		"offline": {model: "fixture-local-embed-v1", err: errors.New("connection refused")},
		"timeout": {model: "fixture-local-embed-v1", delay: 5 * time.Second},
	} {
		t.Run("fallback-"+name, func(t *testing.T) {
			for _, caseID := range []string{"exact-id", "cjk-partial", "cjk-zh-partial"} {
				var test fixtureCase
				for _, candidate := range c.Cases {
					if candidate.ID == caseID {
						test = candidate
						break
					}
				}
				h := newCaseHarness(t, c, test)
				h.store.SetEmbedder(badEmbedder)
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				execObs, err := runtimekit.ExecuteRecall(ctx, h.conn, caseJob(test), test.Window)
				cancel()
				if err != nil {
					t.Fatalf("%s ExecuteRecall with %s embedder: %v", caseID, name, err)
				}
				final := execObs.Passes[len(execObs.Passes)-1]
				if len(final.Selected) == 0 {
					t.Fatalf("%s lost lexical recall when embedder=%s", caseID, name)
				}
			}
		})
	}

	// Prove session deletion removes every derived vector row transactionally.
	t.Run("deletion-cascades-vectors", func(t *testing.T) {
		test := c.Cases[0]
		h := newCaseHarness(t, c, test)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		embedder := &deterministicSemanticEmbedder{model: "fixture-local-embed-v1"}
		if _, err := h.store.SyncPendingEmbeddings(ctx, embedder, 256); err != nil {
			t.Fatal(err)
		}
		before, err := h.store.EmbeddingCountForSession(ctx, "ses_facts")
		if err != nil || before == 0 {
			t.Fatalf("expected vectors for ses_facts before delete, got %d (err=%v)", before, err)
		}
		state, err := h.store.Delete(ctx, "ses_facts")
		if err != nil || state != "SESSION_DELETION_STATE_COMPLETED" {
			t.Fatalf("delete ses_facts: state=%s err=%v", state, err)
		}
		after, err := h.store.EmbeddingCountForSession(ctx, "ses_facts")
		if err != nil || after != 0 {
			t.Fatalf("message_embeddings survived session deletion: %d (err=%v)", after, err)
		}
	})
}
