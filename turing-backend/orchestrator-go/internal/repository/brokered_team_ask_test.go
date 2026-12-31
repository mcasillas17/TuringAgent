package repository

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func boolPtrTest(v bool) *bool { return &v }

func TestResolveEffectiveMemoryPolicyExternalOptIns(t *testing.T) {
	allOn := MemoryTierSettings{Enabled: true, Persona: true, Profile: true, Belief: true}
	tests := []struct {
		name              string
		global            MemoryTierSettings
		session           MemoryControl
		turn              *MemoryControl
		wantRecall        bool
		wantExtRecall     bool
		wantExtDelegation bool
		wantIsAllEnabled  bool
	}{
		{
			name:             "defaults keep external opt-ins off",
			global:           allOn,
			wantRecall:       true,
			wantIsAllEnabled: true,
		},
		{
			name:              "session external opt-ins enable both and mark non-default",
			global:            allOn,
			session:           MemoryControl{ExternalRecallEnabled: boolPtrTest(true), ExternalDelegationEnabled: boolPtrTest(true)},
			wantRecall:        true,
			wantExtRecall:     true,
			wantExtDelegation: true,
			wantIsAllEnabled:  false,
		},
		{
			name:              "turn Enabled=false disables external recall while keeping session external delegation",
			global:            allOn,
			session:           MemoryControl{ExternalRecallEnabled: boolPtrTest(true), ExternalDelegationEnabled: boolPtrTest(true)},
			turn:              &MemoryControl{Enabled: boolPtrTest(false)},
			wantRecall:        false,
			wantExtRecall:     false,
			wantExtDelegation: true,
			wantIsAllEnabled:  false,
		},
		{
			name:              "session RecallEnabled=false clears ExternalRecall",
			global:            allOn,
			session:           MemoryControl{RecallEnabled: boolPtrTest(false), ExternalRecallEnabled: boolPtrTest(true)},
			wantRecall:        false,
			wantExtRecall:     false,
			wantExtDelegation: false,
			wantIsAllEnabled:  false,
		},
		{
			name:              "turn overrides session external opt-ins in both directions",
			global:            allOn,
			session:           MemoryControl{ExternalDelegationEnabled: boolPtrTest(true)},
			turn:              &MemoryControl{ExternalRecallEnabled: boolPtrTest(true), ExternalDelegationEnabled: boolPtrTest(false)},
			wantRecall:        true,
			wantExtRecall:     true,
			wantExtDelegation: false,
			wantIsAllEnabled:  false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveEffectiveMemoryPolicy(tc.global, tc.session, tc.turn)
			if got.Recall != tc.wantRecall ||
				got.ExternalRecall != tc.wantExtRecall ||
				got.ExternalDelegation != tc.wantExtDelegation ||
				got.IsAllEnabled() != tc.wantIsAllEnabled {
				t.Fatalf("ResolveEffectiveMemoryPolicy = %+v (IsAllEnabled=%v), want recall=%v extRecall=%v extDel=%v default=%v",
					got, got.IsAllEnabled(), tc.wantRecall, tc.wantExtRecall, tc.wantExtDelegation, tc.wantIsAllEnabled)
			}
		})
	}
}

func TestTeamRosterForRouteExternalAgentGuards(t *testing.T) {
	localEntry := TeamRosterEntry{ProfileID: "dev", Revision: "r1", Name: "Dev", HasEgress: false}
	egressEntry := TeamRosterEntry{ProfileID: "web", Revision: "r1", Name: "Web", HasEgress: true}
	localCont := TeamContinuation{ModelProvider: "ollama", Model: "llama3.2"}
	remoteRoute := RoutingRequirements{ModelProvider: "openai_compatible", ExternalAgent: true}
	optInPolicy := EffectiveMemoryPolicy{Persona: true, Profile: true, Belief: true, Recall: true, ExternalDelegation: true}
	decisionWithTeam := &PendingEgressDecision{SelectedTools: []string{TeamDelegateTool}}
	decisionNoTeam := &PendingEgressDecision{SelectedTools: []string{"system/system.time"}}

	tests := []struct {
		name     string
		input    EnqueueUserMessageInput
		route    RoutingRequirements
		policy   EffectiveMemoryPolicy
		wantKeep bool
	}{
		{
			name:     "valid local-only external agent opt-in",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry}, TeamContinuation: localCont, EgressDecision: decisionWithTeam},
			route:    remoteRoute,
			policy:   optInPolicy,
			wantKeep: true,
		},
		{
			name:     "refuses external agent without opt-in",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry}, TeamContinuation: localCont, EgressDecision: decisionWithTeam},
			route:    remoteRoute,
			policy:   EffectiveMemoryPolicy{Recall: true},
			wantKeep: false,
		},
		{
			name:     "refuses external agent with egressing roster entry",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry, egressEntry}, TeamContinuation: localCont, EgressDecision: decisionWithTeam},
			route:    remoteRoute,
			policy:   optInPolicy,
			wantKeep: false,
		},
		{
			name:     "refuses external agent with non-local continuation",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry}, TeamContinuation: TeamContinuation{ModelProvider: "openai_compatible", Model: "claude"}, EgressDecision: decisionWithTeam},
			route:    remoteRoute,
			policy:   optInPolicy,
			wantKeep: false,
		},
		{
			name:     "refuses external agent when decision omits team.delegate",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry}, TeamContinuation: localCont, EgressDecision: decisionNoTeam},
			route:    remoteRoute,
			policy:   optInPolicy,
			wantKeep: false,
		},
		{
			name:     "refuses direct OpenAI route",
			input:    EnqueueUserMessageInput{TeamRoster: []TeamRosterEntry{localEntry}, TeamContinuation: localCont, EgressDecision: decisionWithTeam},
			route:    RoutingRequirements{ModelProvider: "openai_compatible", ExternalAgent: false},
			policy:   optInPolicy,
			wantKeep: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := teamRosterForRoute(tc.input, tc.route, tc.policy)
			if (len(got) > 0) != tc.wantKeep {
				t.Fatalf("teamRosterForRoute = %+v, want keep=%v", got, tc.wantKeep)
			}
		})
	}
}

func TestFlowTaintClassificationPersistsAcrossMCPServerDeletionAndIgnoresBenignBundledTools(t *testing.T) {
	ctx := context.Background()
	repo := newDelegationFixture(t).repo

	// Register a local_container third-party MCP server alongside the bundled
	// `system` server already seeded by migration 0016.
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at) VALUES
			('srv_local', 'local-notes', 'http', 'http://local-notes:9000/mcp', 'local_container', 1, '2026-12-01T00:00:00.000000000Z')
	`); err != nil {
		t.Fatal(err)
	}

	session, err := repo.CreateSession(ctx, "Taint classification")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "check", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Benign bundled tool system.time MUST NOT taint the run.
	if err := repo.RecordToolCallBefore(ctx, ToolCallRecord{
		ToolCallID: "tc_time", RunID: enq.RunID, Status: "allowed",
	}, "general_assistant", "system", "system.time", `{}`, "h1"); err != nil {
		t.Fatal(err)
	}
	taints, err := repo.EffectiveRunFlowTaints(ctx, enq.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(taints) != 0 {
		t.Fatalf("benign system.time tainted run with %v, want empty", taints)
	}

	// 2. system.info taints with local_system_context.
	if err := repo.RecordToolCallBefore(ctx, ToolCallRecord{
		ToolCallID: "tc_info", RunID: enq.RunID, Status: "allowed",
	}, "general_assistant", "system", "system.info", `{}`, "h2"); err != nil {
		t.Fatal(err)
	}
	taints, err = repo.EffectiveRunFlowTaints(ctx, enq.RunID)
	if err != nil || !slices.Contains(taints, backendegress.FlowTaintLocalSystemContext) {
		t.Fatalf("system.info taints = %v, %v; want local_system_context", taints, err)
	}

	// 3. local_container MCP tool call records durable taint that SURVIVES
	// deleting the mcp_servers row (ON DELETE SET NULL on tool_calls.mcp_server_id).
	enq2, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "check local mcp", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.RecordToolCallBefore(ctx, ToolCallRecord{
		ToolCallID: "tc_local_mcp", RunID: enq2.RunID, Status: "allowed",
	}, "general_assistant", "local-notes", "notes.read", `{}`, "h3"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `DELETE FROM mcp_servers WHERE id = 'srv_local'`); err != nil {
		t.Fatal(err)
	}
	taints2, err := repo.EffectiveRunFlowTaints(ctx, enq2.RunID)
	if err != nil || !slices.Contains(taints2, backendegress.FlowTaintLocalSystemContext) {
		t.Fatalf("taints after deleting local_container MCP server = %v, %v; want local_system_context preserved", taints2, err)
	}
}

func TestJoinBackstopSettlesSafelyWithoutAbortingChildOnNonLocalContinuation(t *testing.T) {
	f := newDelegationFixture(t)
	child := f.delegate(t, "call_backstop")
	f.complete(t, f.parent.RunID, "Delegated.")

	// Simulate a corrupted/remote parent provider with no local continuation
	// override so tryJoinParentTx hits the non-local continuation backstop.
	if _, err := f.repo.db.ExecContext(f.ctx, `UPDATE agent_runs SET model_provider = 'openai_compatible' WHERE id = ?`, f.parent.RunID); err != nil {
		t.Fatal(err)
	}
	f.startChild(t, child)
	res := f.complete(t, child.ChildRunID, "Child answer.")

	// Child's terminal transition MUST commit cleanly, no unconsented remote
	// continuation is queued, and the delegation is settled (joined = 1).
	if res.ContinuationRunID != "" {
		t.Fatalf("non-local continuation backstop queued continuation %q, want empty", res.ContinuationRunID)
	}
	childState, err := f.repo.GetRunState(f.ctx, child.ChildRunID)
	if err != nil || childState.Lifecycle != lifecycleCompleted {
		t.Fatalf("child state = %+v, %v; want completed", childState, err)
	}
	var joined int
	if err := f.repo.db.QueryRowContext(f.ctx, `SELECT joined FROM delegations WHERE id = ?`, child.ID).Scan(&joined); err != nil || joined != 1 {
		t.Fatalf("delegation joined = %d, %v; want 1", joined, err)
	}
	foundFinished := false
	for _, ev := range res.Delegation {
		if ev.Type == "delegation.finished" {
			var p map[string]any
			if json.Unmarshal([]byte(ev.PayloadJSON), &p) == nil && p["continuationRunId"] == "" {
				foundFinished = true
			}
		}
	}
	if !foundFinished {
		t.Fatalf("expected delegation.finished event with empty continuationRunId, got %+v", res.Delegation)
	}
	_ = time.Second
}
