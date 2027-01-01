package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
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

func TestSessionLocalEngineAuditActionsAndImmutability(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	sess, err := repo.CreateSession(ctx, "Local Engine Audit")
	if err != nil {
		t.Fatal(err)
	}
	agent := mustCreateAgent(t, ctx, repo, anthropicAgent())
	h, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:          "Claude Audit Harness",
		Vendor:               backendegress.HarnessVendorClaude,
		Transport:            backendegress.HarnessTransportCLIExec,
		ProfileID:            "claude-audit",
		GovernanceMode:       backendegress.HarnessGovernanceTuringMCPOnly,
		EphemeralSessionMode: true,
		Enabled:              true,
	})
	if err != nil {
		t.Fatal(err)
	}

	readLocalEngineAudits := func() []struct {
		action  string
		payload string
	} {
		t.Helper()
		rows, err := repo.db.QueryContext(ctx, `
			SELECT action, payload_json FROM audit_logs
			WHERE target = ? AND action IN ('session.local_engine.set', 'session.local_engine.cleared')
			ORDER BY rowid ASC`, sess.SessionID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []struct {
			action  string
			payload string
		}
		for rows.Next() {
			var item struct {
				action  string
				payload string
			}
			if err := rows.Scan(&item.action, &item.payload); err != nil {
				t.Fatal(err)
			}
			out = append(out, item)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Clearing when no override exists writes no spurious audit row.
	if err := repo.ClearSessionLocalEngine(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, ""); err != nil {
		t.Fatal(err)
	}
	if got := readLocalEngineAudits(); len(got) != 0 {
		t.Fatalf("unexpected audits on no-op clear: %+v", got)
	}

	// Set -> ds4, then ClearSessionLocalEngine (twice; second is no-op).
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	if err := repo.ClearSessionLocalEngine(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	if err := repo.ClearSessionLocalEngine(ctx, sess.SessionID); err != nil {
		t.Fatal(err)
	}

	// Set -> ollama, then SetSessionLocalEngine("") clears it.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ollama"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, ""); err != nil {
		t.Fatal(err)
	}

	// Set -> ds4, then SetSessionAgent clears it.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSessionAgent(ctx, sess.SessionID, agent.AgentID); err != nil {
		t.Fatal(err)
	}

	// Set -> ds4, then SetSessionAgentHarness clears it.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, h.HarnessID); err != nil {
		t.Fatal(err)
	}

	want := []struct {
		action  string
		payload string
	}{
		{"session.local_engine.set", `{"provider":"ds4"}`},
		{"session.local_engine.cleared", `{}`},
		{"session.local_engine.set", `{"provider":"ollama"}`},
		{"session.local_engine.cleared", `{}`},
		{"session.local_engine.set", `{"provider":"ds4"}`},
		{"session.local_engine.cleared", `{}`},
		{"session.local_engine.set", `{"provider":"ds4"}`},
		{"session.local_engine.cleared", `{}`},
	}
	got := readLocalEngineAudits()
	if len(got) != len(want) {
		t.Fatalf("local engine audit rows = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("audit[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}

	// Session routing changes are security/audit-significant and must remain non-prunable.
	for _, action := range []string{"session.local_engine.set", "session.local_engine.cleared"} {
		if !IsImmutableAuditAction(action) {
			t.Fatalf("expected %q to be immutable (non-prunable)", action)
		}
	}
}

func TestDelegationAndDeferredMCPContinuationsPreservePinnedLocalEngineID(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	if err := repo.UpsertTools(ctx, []DiscoveredTool{{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
		VALUES ('research', 1, 'rev-1', '2026-10-05T00:00:00Z', '2026-10-05T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	ollamaOnlyWorker := &WorkerRoutingCapabilities{
		DefaultLocalEngineID: "ollama",
		TeamProtocolVersion:  1,
		MaxConcurrentRuns:    4,
		Tools:                []string{"files/files.read", "memory/memory.search", "system/system.time"},
		Models: []RoutingModelCapability{
			{Provider: "ollama", EngineID: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768},
			{Provider: "ollama", EngineID: "ollama", Model: "deepseek-chat", MaxContextTokens: 65536},
		},
	}
	ds4AndOllamaWorker := &WorkerRoutingCapabilities{
		DefaultLocalEngineID: "ollama",
		TeamProtocolVersion:  1,
		MaxConcurrentRuns:    4,
		Tools:                []string{"files/files.read", "memory/memory.search", "system/system.time"},
		Models: []RoutingModelCapability{
			{Provider: "ollama", EngineID: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768},
			{Provider: "ollama", EngineID: "ds4", Model: "deepseek-chat", MaxContextTokens: 65536},
		},
	}

	t.Run("delegation continuation preserves ds4 local_engine_id", func(t *testing.T) {
		sess, err := repo.CreateSession(ctx, "DS4 Delegation")
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
			t.Fatal(err)
		}
		parent, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
			SessionID:     sess.SessionID,
			Content:       "delegate on ds4",
			AgentID:       "general_assistant",
			ModelProvider: "ollama",
			LocalEngineID: "ds4",
			Model:         "deepseek-chat",
			TeamRoster:    testRoster,
			TeamContinuation: TeamContinuation{
				Tools:          []string{"files/files.read", "system/system.time"},
				ResultMaxBytes: 4096,
				LocalEngineID:  "ds4",
			},
		})
		if err != nil {
			t.Fatalf("EnqueueUserMessage: %v", err)
		}
		frozenCont, err := repo.RunTeamContinuation(ctx, parent.RunID)
		if err != nil {
			t.Fatalf("RunTeamContinuation: %v", err)
		}
		if frozenCont.LocalEngineID != "ds4" {
			t.Fatalf("frozen teamContinuation.LocalEngineID = %q, want ds4", frozenCont.LocalEngineID)
		}

		parentClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-multi", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil || parentClaimed.RunID != parent.RunID {
			t.Fatalf("claim parent = (%+v, %v), want %s", parentClaimed, err, parent.RunID)
		}
		f := delegationFixture{repo: repo, ctx: ctx, parent: parent, attempt: parentClaimed.AssignmentAttemptID}
		delInput := f.input("call_ds4_del")
		delInput.Model = "qwen2.5:7b"
		created, err := repo.CreateDelegation(ctx, delInput)
		if err != nil {
			t.Fatalf("CreateDelegation: %v", err)
		}
		f.complete(t, parent.RunID, "Delegated to Research.")

		childClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-multi", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil || childClaimed.RunID != created.Delegation.ChildRunID {
			t.Fatalf("claim child = (%+v, %v), want %s", childClaimed, err, created.Delegation.ChildRunID)
		}
		childDone := f.complete(t, created.Delegation.ChildRunID, "Research complete.")
		if childDone.ContinuationRunID == "" {
			t.Fatal("expected delegation join to queue continuation run")
		}

		// An ollama-only worker MUST NOT claim the ds4 continuation (even if it advertises deepseek-chat).
		wrongClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ollama-only", 0, time.Hour,
			ollamaOnlyWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim ollama-only: %v", err)
		}
		if wrongClaim.JobID != "" {
			t.Fatalf("ollama-only worker unexpectedly claimed ds4 continuation %+v", wrongClaim)
		}

		// The ds4 worker MUST claim the continuation with LocalEngineID="ds4".
		contClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ds4", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim ds4 continuation: %v", err)
		}
		if contClaim.RunID != childDone.ContinuationRunID || contClaim.LocalEngineID != "ds4" || contClaim.Model != "deepseek-chat" {
			t.Fatalf("continuation claim = run %q engine %q model %q, want %q/ds4/deepseek-chat",
				contClaim.RunID, contClaim.LocalEngineID, contClaim.Model, childDone.ContinuationRunID)
		}
	})

	t.Run("deferred MCP continuation preserves ds4 local_engine_id", func(t *testing.T) {
		nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		server, credGen := registerDeferredTestServer(t, ctx, repo, "ds4peer", "http://127.0.0.1:9998/mcp")
		sess, err := repo.CreateSession(ctx, "DS4 Deferred MCP")
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
			t.Fatal(err)
		}
		// Leave TeamContinuation.LocalEngineID empty on input to prove
		// frozenTeamContinuation also populates it from the session's resolved ds4 route.
		parent, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
			SessionID:          sess.SessionID,
			Content:            "start deferred MCP on ds4",
			AgentID:            "general_assistant",
			ModelProvider:      "ollama",
			Model:              "deepseek-chat",
			DeferredMCPAllowed: true,
			TeamContinuation: TeamContinuation{
				Tools:          []string{"system/system.time"},
				ResultMaxBytes: 4096,
			},
		})
		if err != nil {
			t.Fatalf("EnqueueUserMessage(deferred): %v", err)
		}
		frozenCont, err := repo.RunTeamContinuation(ctx, parent.RunID)
		if err != nil {
			t.Fatalf("RunTeamContinuation(deferred): %v", err)
		}
		if frozenCont.LocalEngineID != "ds4" {
			t.Fatalf("frozen deferred teamContinuation.LocalEngineID = %q, want ds4", frozenCont.LocalEngineID)
		}

		parentClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-multi", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil || parentClaimed.RunID != parent.RunID {
			t.Fatalf("claim deferred parent = (%+v, %v), want %s", parentClaimed, err, parent.RunID)
		}
		f := delegationFixture{repo: repo, ctx: ctx, parent: parent, attempt: parentClaimed.AssignmentAttemptID}
		op := createDeferredOpForFixture(t, f, server, credGen, "call_ds4_mcp", nowTime)
		f.complete(t, parent.RunID, "Started remote operation.")

		finalized, err := repo.FinalizeMCPDeferredOperation(ctx, FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			Status:      MCPDeferredStatusCompleted,
			ResultJSON:  `{"content":[{"type":"text","text":"done"}]}`,
			Now:         nowTime.Add(5 * time.Second),
		})
		if err != nil {
			t.Fatalf("FinalizeMCPDeferredOperation: %v", err)
		}
		if finalized.ContinuationRunID == "" {
			t.Fatal("expected deferred MCP join to queue continuation run")
		}

		wrongClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ollama-only", 0, time.Hour,
			ollamaOnlyWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim deferred ollama-only: %v", err)
		}
		if wrongClaim.JobID != "" {
			t.Fatalf("ollama-only worker unexpectedly claimed ds4 deferred continuation %+v", wrongClaim)
		}

		contClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ds4", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim deferred ds4 continuation: %v", err)
		}
		if contClaim.RunID != finalized.ContinuationRunID || contClaim.LocalEngineID != "ds4" || contClaim.Model != "deepseek-chat" {
			t.Fatalf("deferred continuation claim = run %q engine %q model %q, want %q/ds4/deepseek-chat",
				contClaim.RunID, contClaim.LocalEngineID, contClaim.Model, finalized.ContinuationRunID)
		}
	})

	t.Run("external-agent parent uses explicit TeamContinuation.LocalEngineID directly", func(t *testing.T) {
		extAgent := mustCreateAgent(t, ctx, repo, anthropicAgent())
		sess, err := repo.CreateSession(ctx, "ExternalAgent DS4 Continuation")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.SetSessionAgent(ctx, sess.SessionID, extAgent.AgentID); err != nil {
			t.Fatal(err)
		}
		extDelegation := true
		if _, err := repo.SetSessionMemorySettings(ctx, sess.SessionID, MemoryControl{
			ExternalDelegationEnabled: &extDelegation,
		}); err != nil {
			t.Fatal(err)
		}
		skillFP, _, err := repo.EgressSkillSnapshotFingerprint(ctx)
		if err != nil {
			t.Fatal(err)
		}
		memFP, _, err := repo.EgressMemorySnapshotFingerprintForRun(ctx, nil, MemoryEgressOptions{
			Policy:      EffectiveMemoryPolicy{Persona: true, Profile: true, Belief: true, Recall: false, ExternalDelegation: true},
			Remote:      true,
			Destination: "api.anthropic.com",
		})
		if err != nil {
			t.Fatal(err)
		}
		parent, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
			SessionID:     sess.SessionID,
			Content:       "delegate local-only from external agent",
			AgentID:       "general_assistant",
			ModelProvider: "openai_compatible",
			Model:         extAgent.Model,
			SelectedTools: []string{TeamDelegateTool, "system/system.time"},
			TeamRoster:    testRoster,
			TeamContinuation: TeamContinuation{
				Tools:          []string{"system/system.time"},
				ResultMaxBytes: 4096,
				ModelProvider:  "ollama",
				Model:          "deepseek-chat",
				LocalEngineID:  "ds4",
			},
			EgressDecision: &PendingEgressDecision{
				Version:                   RunEgressDecisionVersion,
				ChallengeNonce:            "nonce-ext-ds4-cont",
				ChallengeFingerprint:      "fp-ext-ds4-cont",
				RequestDigest:             "digest-ext-ds4-cont",
				Provider:                  "openai_compatible",
				Model:                     extAgent.Model,
				ExternalAgentID:           extAgent.AgentID,
				ExternalCredentialRefHash: backendegress.HashCredentialReference(extAgent.CredentialRef),
				Endpoint:                  extAgent.BaseURL,
				EndpointHost:              "api.anthropic.com",
				DataCategories: []string{
					"EGRESS_DATA_CATEGORY_CURRENT_MESSAGE",
					"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY",
					"EGRESS_DATA_CATEGORY_TOOL_SCHEMAS",
					"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS",
					"EGRESS_DATA_CATEGORY_TOOL_RESULTS",
				},
				SelectedTools:             []string{TeamDelegateTool, "system/system.time"},
				SkillSnapshotFingerprint:  skillFP,
				MemorySnapshotFingerprint: memFP,
				ConsentGrantedAt:          now(),
			},
		})
		if err != nil {
			t.Fatalf("EnqueueUserMessage(external): %v", err)
		}
		extWorker := &WorkerRoutingCapabilities{
			DefaultLocalEngineID:        "ollama",
			TeamProtocolVersion:         1,
			RemoteEgressDecisionVersion: RunEgressDecisionVersion,
			MaxConcurrentRuns:           4,
			ExternalAgentCredentialRefs: []string{extAgent.CredentialRef},
			Tools:                       []string{TeamDelegateTool, "files/files.read", "system/system.time"},
			Models: []RoutingModelCapability{
				{Provider: "ollama", EngineID: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768},
			},
		}
		parentClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ext", 0, time.Hour,
			extWorker, func(RoutingRequirements) bool { return true })
		if err != nil || parentClaimed.RunID != parent.RunID {
			t.Fatalf("claim ext parent = (%+v, %v), want %s", parentClaimed, err, parent.RunID)
		}
		if parentClaimed.LocalEngineID != "" {
			t.Fatalf("external-agent parent unexpectedly carried localEngineId=%q", parentClaimed.LocalEngineID)
		}
		f := delegationFixture{repo: repo, ctx: ctx, parent: parent, attempt: parentClaimed.AssignmentAttemptID}
		delInput := f.input("call_ext_ds4_del")
		delInput.Model = "qwen2.5:7b"
		created, err := repo.CreateDelegation(ctx, delInput)
		if err != nil {
			t.Fatalf("CreateDelegation(ext): %v", err)
		}
		f.complete(t, parent.RunID, "Delegated locally.")

		childClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-multi", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil || childClaimed.RunID != created.Delegation.ChildRunID {
			t.Fatalf("claim ext child = (%+v, %v), want %s", childClaimed, err, created.Delegation.ChildRunID)
		}
		childDone := f.complete(t, created.Delegation.ChildRunID, "Local research done.")
		if childDone.ContinuationRunID == "" {
			t.Fatal("expected external-agent local delegation join to queue continuation")
		}

		// Even though the parent had modelProvider=openai_compatible and empty
		// parent localEngineId, tryJoinParentTx MUST honor TeamContinuation.LocalEngineID="ds4".
		wrongClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ollama-only", 0, time.Hour,
			ollamaOnlyWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim ext cont ollama-only: %v", err)
		}
		if wrongClaim.JobID != "" {
			t.Fatalf("ollama-only worker unexpectedly claimed TeamContinuation.LocalEngineID=ds4 job %+v", wrongClaim)
		}
		contClaim, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-ds4", 0, time.Hour,
			ds4AndOllamaWorker, func(RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim ext cont ds4: %v", err)
		}
		if contClaim.RunID != childDone.ContinuationRunID || contClaim.LocalEngineID != "ds4" || contClaim.Model != "deepseek-chat" {
			t.Fatalf("ext continuation claim = run %q engine %q model %q, want %q/ds4/deepseek-chat",
				contClaim.RunID, contClaim.LocalEngineID, contClaim.Model, childDone.ContinuationRunID)
		}
	})
}

var _ context.Context
