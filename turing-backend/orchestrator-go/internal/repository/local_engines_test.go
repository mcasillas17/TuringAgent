package repository

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSessionLocalEngineCRUDAndMutualExclusionWithExternalAgent(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	sess, err := repo.CreateSession(ctx, "Multi-local test")
	if err != nil {
		t.Fatal(err)
	}
	agent := mustCreateAgent(t, ctx, repo, anthropicAgent())

	// Initially empty (inherits default local engine).
	got, err := repo.GetSessionLocalEngine(ctx, sess.SessionID)
	if err != nil || got != "" {
		t.Fatalf("initial GetSessionLocalEngine = %q, %v; want empty", got, err)
	}

	// Rejects non-canonical engine IDs.
	for _, bad := range []string{"DS4", "ds 4", "../ds4", "-ds4"} {
		if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, bad); !errors.Is(err, ErrLocalEngineIDInvalid) {
			t.Fatalf("SetSessionLocalEngine(%q) = %v, want ErrLocalEngineIDInvalid", bad, err)
		}
	}

	// Route to external agent first, then switch to ds4: external agent must be
	// cleared atomically with a session.unrouted audit row.
	if _, err := repo.SetSessionAgent(ctx, sess.SessionID, agent.AgentID); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatalf("SetSessionLocalEngine(ds4): %v", err)
	}
	if got, err := repo.GetSessionLocalEngine(ctx, sess.SessionID); err != nil || got != "ds4" {
		t.Fatalf("GetSessionLocalEngine = %q, %v; want ds4", got, err)
	}
	if _, routed, err := repo.GetSessionAgent(ctx, sess.SessionID); err != nil || routed {
		t.Fatalf("GetSessionAgent after SetSessionLocalEngine: routed=%v err=%v, want false", routed, err)
	}
	var unroutedCount int
	if err := repo.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM audit_logs WHERE action = 'session.unrouted' AND target = ?`, sess.SessionID,
	).Scan(&unroutedCount); err != nil || unroutedCount != 1 {
		t.Fatalf("session.unrouted count = %d, err=%v; want 1", unroutedCount, err)
	}

	// Routing back to an external agent must clear session_local_engine.
	if _, err := repo.SetSessionAgent(ctx, sess.SessionID, agent.AgentID); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.GetSessionLocalEngine(ctx, sess.SessionID); err != nil || got != "" {
		t.Fatalf("GetSessionLocalEngine after SetSessionAgent = %q, %v; want empty", got, err)
	}

	// SetSessionLocalEngine("") clears both external agent and local override.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, ""); err != nil {
		t.Fatalf("SetSessionLocalEngine(empty): %v", err)
	}
	if _, routed, err := repo.GetSessionAgent(ctx, sess.SessionID); err != nil || routed {
		t.Fatalf("GetSessionAgent after SetSessionLocalEngine(empty): routed=%v err=%v, want false", routed, err)
	}

	// ClearSessionLocalEngine resets an explicit override.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ollama"); err != nil {
		t.Fatal(err)
	}
	if err := repo.ClearSessionLocalEngine(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.GetSessionLocalEngine(ctx, sess.SessionID); err != nil || got != "" {
		t.Fatalf("GetSessionLocalEngine after Clear = %q, %v; want empty", got, err)
	}
}

func TestClaimRoutingFilterMatchesExactLocalEngineID(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	sess, err := repo.CreateSession(ctx, "DS4 routing")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "hello ds4",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "shared-model",
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage: %v", err)
	}

	// An ollama-only worker advertising the exact same model name MUST NOT claim
	// a job bound to local_engine_id = "ds4".
	ollamaCaps := &WorkerRoutingCapabilities{
		Models: []RoutingModelCapability{{
			Provider:         "ollama",
			EngineID:         "ollama",
			Model:            "shared-model",
			MaxContextTokens: 32768,
		}},
		MaxConcurrentRuns: 1,
	}
	claimed, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-ollama", 1, 0, time.Minute, ollamaCaps, nil)
	if err != nil {
		t.Fatalf("claim ollama-only: %v", err)
	}
	if claimed.JobID != "" {
		t.Fatalf("ollama-only worker unexpectedly claimed ds4 job %s", claimed.JobID)
	}

	// A legacy worker advertising empty EngineID MUST NOT claim a job bound to "ds4".
	legacyCaps := &WorkerRoutingCapabilities{
		Models: []RoutingModelCapability{{
			Provider:         "ollama",
			EngineID:         "",
			Model:            "shared-model",
			MaxContextTokens: 32768,
		}},
		MaxConcurrentRuns: 1,
	}
	claimed, err = repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-legacy", 1, 0, time.Minute, legacyCaps, nil)
	if err != nil {
		t.Fatalf("claim legacy: %v", err)
	}
	if claimed.JobID != "" {
		t.Fatalf("legacy worker unexpectedly claimed ds4 job %s", claimed.JobID)
	}

	// A worker advertising engine_id = "ds4" claims it with LocalEngineID populated.
	ds4Caps := &WorkerRoutingCapabilities{
		Models: []RoutingModelCapability{{
			Provider:         "ollama",
			EngineID:         "ds4",
			Model:            "shared-model",
			MaxContextTokens: 32768,
		}},
		MaxConcurrentRuns: 1,
	}
	claimed, err = repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-ds4", 1, 0, time.Minute, ds4Caps, nil)
	if err != nil {
		t.Fatalf("claim ds4: %v", err)
	}
	if claimed.JobID != enqueued.JobID || claimed.LocalEngineID != "ds4" {
		t.Fatalf("claimed = job %q localEngineID %q, want job %q localEngineID ds4", claimed.JobID, claimed.LocalEngineID, enqueued.JobID)
	}
}

func TestEnqueueRequestFingerprintDistinguishesRequestedLocalEngineID(t *testing.T) {
	base := EnqueueUserMessageInput{
		SessionID:     "sess-1",
		Content:       "hello",
		ContentType:   "text",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "shared-model",
	}
	fpDefault, err := EnqueueRequestFingerprint(base)
	if err != nil {
		t.Fatal(err)
	}
	// Mutable session-resolved LocalEngineID alone must not alter the
	// idempotency fingerprint of an identical retry with empty request engine.
	sessionResolved := base
	sessionResolved.LocalEngineID = "ds4"
	fpSessionResolved, err := EnqueueRequestFingerprint(sessionResolved)
	if err != nil {
		t.Fatal(err)
	}
	if fpDefault != fpSessionResolved {
		t.Fatalf("mutable session LocalEngineID changed fingerprint: %q != %q", fpDefault, fpSessionResolved)
	}

	ds4Req := base
	ds4Req.RequestedLocalEngineID = "ds4"
	fpDS4, err := EnqueueRequestFingerprint(ds4Req)
	if err != nil {
		t.Fatal(err)
	}
	ollamaReq := base
	ollamaReq.RequestedLocalEngineID = "ollama"
	fpOllama, err := EnqueueRequestFingerprint(ollamaReq)
	if err != nil {
		t.Fatal(err)
	}
	if fpDefault == fpDS4 || fpDS4 == fpOllama || fpDefault == fpOllama {
		t.Fatalf("expected distinct fingerprints for default/%q ds4/%q ollama/%q", fpDefault, fpDS4, fpOllama)
	}
}

func TestSidecarEngineDoesNotClaimEmptyEngineJobAndResolveLocalModelPairsSessionPin(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	sessDefault, err := repo.CreateSession(ctx, "Unpinned session")
	if err != nil {
		t.Fatal(err)
	}
	// Job with empty localEngineId targeting deepseek-chat must NOT be claimed
	// by a worker whose defaultLocalEngineID is "ollama" and ds4 is a sidecar.
	if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sessDefault.SessionID,
		Content:       "unpinned deepseek",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "deepseek-chat",
	}); err != nil {
		t.Fatal(err)
	}
	multiCaps := &WorkerRoutingCapabilities{
		DefaultLocalEngineID: "ollama",
		MaxConcurrentRuns:    2,
		Models: []RoutingModelCapability{
			{Provider: "ollama", EngineID: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768},
			{Provider: "ollama", EngineID: "ds4", Model: "deepseek-chat", MaxContextTokens: 65536},
		},
	}
	claimed, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-multi", 2, 0, time.Minute, multiCaps, nil)
	if err != nil {
		t.Fatalf("claim sidecar mismatch: %v", err)
	}
	if claimed.JobID != "" {
		t.Fatalf("sidecar ds4 unexpectedly claimed unpinned job %s", claimed.JobID)
	}

	// Non-chat enqueue into a ds4-pinned session with ResolveLocalModel resolves
	// BOTH localEngineId="ds4" and model="deepseek-chat" together.
	sessDS4, err := repo.CreateSession(ctx, "DS4 pinned non-chat")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSessionLocalEngine(ctx, sessDS4.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sessDS4.SessionID,
		Content:       "channel message",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
		ResolveLocalModel: func(engineID, fallback string) string {
			if engineID == "ds4" {
				return "deepseek-chat"
			}
			return fallback
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage with ResolveLocalModel: %v", err)
	}
	claimed, err = repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-multi", 2, 0, time.Minute, multiCaps, nil)
	if err != nil {
		t.Fatalf("claim resolved ds4 job: %v", err)
	}
	if claimed.JobID != enq.JobID || claimed.LocalEngineID != "ds4" || claimed.Model != "deepseek-chat" {
		t.Fatalf("claimed = job %q engine %q model %q, want %q/ds4/deepseek-chat", claimed.JobID, claimed.LocalEngineID, claimed.Model, enq.JobID)
	}

	// Verify continuationInheritanceTx reads localEngineId from a ds4 parent job.
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	inherited, err := continuationInheritanceTx(ctx, tx, enq.RunID, []string{})
	if err != nil {
		t.Fatalf("continuationInheritanceTx: %v", err)
	}
	if inherited.localEngineID != "ds4" {
		t.Fatalf("inherited.localEngineID = %q, want ds4", inherited.localEngineID)
	}
}

var _ context.Context
