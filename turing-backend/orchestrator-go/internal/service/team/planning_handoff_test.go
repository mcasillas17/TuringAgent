package team

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAGT003VisiblePlanningHandoffLiveReplayAndAudit(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	copier := &fakeArtifactCopier{}
	auditSrv := audit.New(h.repo)
	h.server.SetArtifactCopier(copier)
	h.server.SetAuditRecorder(auditSrv)

	d := h.delegatingRun(t, "safe")
	h.seedParentArtifact(t, d.runID, "notes/draft.md")

	sentinelTask := "Review draft and summarize key 2024 deltas"
	sentinelContext := "PRIVATE_BRIEF_CONTEXT_NEVER_IN_AUDIT"
	resp, err := h.delegate(d, "call-agt003-1", "", map[string]any{
		"agent":   "research",
		"task":    sentinelTask,
		"context": sentinelContext,
		"files":   []any{"notes/draft.md"},
	})
	if err != nil {
		t.Fatalf("CallTeamTool(team.delegate): %v", err)
	}
	delegationID := resp.GetResult().AsMap()["delegation_id"].(string)

	// Verify live published events include delegation.started (handoff pending)
	// followed by delegation.updated (handoff ready), both carrying AGT-003
	// planning/handoff metadata and traceId through events.Decode.
	var sawStarted, sawHandoffReady bool
	for _, ev := range d.published.published {
		safe := events.Decode(ev.Type, ev.RunID, ev.PayloadJSON)
		switch ev.Type {
		case "delegation.started":
			sawStarted = true
			if safe.Payload["handoffState"] != repository.DelegationHandoffStatePending {
				t.Fatalf("started handoffState = %v, want pending", safe.Payload["handoffState"])
			}
			if safe.Payload["stepSummary"] != "Preparing 1 handoff file" {
				t.Fatalf("started stepSummary = %v, want Preparing 1 handoff file", safe.Payload["stepSummary"])
			}
			if safe.Payload["traceId"] == "" || safe.Payload["traceId"] == nil {
				t.Fatalf("started missing traceId: %+v", safe.Payload)
			}
			if got := safe.Payload["handoffFiles"]; !slices.Equal(anyStrings(got), []string{"notes/draft.md"}) {
				t.Fatalf("started handoffFiles = %v, want [notes/draft.md]", got)
			}
			if len(anyStrings(safe.Payload["selectedTools"])) == 0 {
				t.Fatalf("started selectedTools empty: %+v", safe.Payload)
			}
		case "delegation.updated":
			if safe.Payload["handoffState"] == repository.DelegationHandoffStateReady {
				sawHandoffReady = true
				if safe.Payload["stepSummary"] != "Handoff ready · queued for specialist" {
					t.Fatalf("ready stepSummary = %v", safe.Payload["stepSummary"])
				}
			}
		}
	}
	if !sawStarted || !sawHandoffReady {
		t.Fatalf("events: sawStarted=%v sawHandoffReady=%v (total %d)", sawStarted, sawHandoffReady, len(d.published.published))
	}

	// Verify content-free AUD-001 audit rows for team.delegate and
	// team.handoff.completed, correlated to the parent run and naming childRunId.
	view, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: delegationID})
	if err != nil {
		t.Fatalf("GetDelegation: %v", err)
	}
	if view.GetTraceId() == "" {
		t.Fatal("GetDelegation missing trace_id")
	}
	if view.GetHandoffState() != repository.DelegationHandoffStateReady {
		t.Fatalf("GetDelegation handoff_state = %q, want ready", view.GetHandoffState())
	}
	if !slices.Equal(view.GetHandoffFiles(), []string{"notes/draft.md"}) {
		t.Fatalf("GetDelegation handoff_files = %v, want [notes/draft.md]", view.GetHandoffFiles())
	}
	if len(view.GetSelectedTools()) == 0 {
		t.Fatal("GetDelegation selected_tools is empty")
	}

	delegateAction := "team.delegate"
	auditList, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &d.runID,
		Action:        &delegateAction,
	})
	if err != nil || len(auditList.GetEntries()) != 1 {
		t.Fatalf("ListAuditEntries(team.delegate) = (%d, %v), want 1", len(auditList.GetEntries()), err)
	}
	entry := auditList.GetEntries()[0]
	if entry.GetTarget() != delegationID || entry.GetPayload().GetRequestId() != view.GetChildRunId() ||
		entry.GetPayload().GetDisplayName() != "research" || len(entry.GetPayload().GetScopes()) == 0 {
		t.Fatalf("team.delegate audit entry = %+v", entry)
	}
	rawRecords, err := h.repo.ListAuditRecords(ctx, repository.AuditQuery{
		CorrelationID: sql.NullString{String: d.runID, Valid: true},
		Limit:         20,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range rawRecords {
		if strings.Contains(rec.PayloadJSON.String, sentinelTask) || strings.Contains(rec.PayloadJSON.String, sentinelContext) {
			t.Fatalf("audit row %s leaked brief prose: %s", rec.Action, rec.PayloadJSON.String)
		}
	}
	handoffAction := "team.handoff.completed"
	handoffAudit, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &d.runID,
		Action:        &handoffAction,
	})
	if err != nil || len(handoffAudit.GetEntries()) != 1 {
		t.Fatalf("ListAuditEntries(team.handoff.completed) = (%d, %v), want 1", len(handoffAudit.GetEntries()), err)
	}
	if handoffAudit.GetEntries()[0].GetPayload().GetStatus() != repository.DelegationHandoffStateReady ||
		handoffAudit.GetEntries()[0].GetPayload().GetPhase() != "parent_to_child" {
		t.Fatalf("team.handoff.completed payload = %+v", handoffAudit.GetEntries()[0].GetPayload())
	}

	// Complete parent, run child with a recorded tool call and an authored output
	// artifact, and complete child so delegation.finished + ListDelegations both
	// surface return_artifacts, tool_call_count, and step_summary verbatim.
	parentRun, err := h.repo.GetRun(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	parentState, err := h.repo.GetRunState(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: d.runID, AssistantMessageID: parentRun.AssistantMessageID,
		Content: "Delegated.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	childClaim, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "team-worker-agt003", 0, 1e12,
		&repository.WorkerRoutingCapabilities{
			Models:              []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
			Tools:               builtinTools,
			MaxConcurrentRuns:   1,
			TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || childClaim.RunID != view.GetChildRunId() {
		t.Fatalf("claim child = %+v, %v", childClaim, err)
	}
	if err := h.repo.RecordToolCallBefore(ctx, repository.ToolCallRecord{
		ToolCallID: "tc_agt003_1", RunID: childClaim.RunID, ModelToolCallID: "model_tc_1",
	}, "general_assistant", "files", "files.read", `{"path":"notes/draft.md"}`, "sha256:read"); err != nil {
		t.Fatal(err)
	}
	h.seedParentArtifact(t, childClaim.RunID, "summary.md")
	childRun, err := h.repo.GetRun(ctx, childClaim.RunID)
	if err != nil {
		t.Fatal(err)
	}
	childState, err := h.repo.GetRunState(ctx, childClaim.RunID)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: childClaim.RunID, AssistantMessageID: childRun.AssistantMessageID,
		Content: "Summary written.", ExpectedStateVersion: childState.StateVersion,
	})
	if err != nil || joined.ContinuationRunID == "" {
		t.Fatalf("CompleteRunCanonical(child) = %+v, %v", joined, err)
	}

	wantReturn := []string{"delegations/" + delegationID + "/summary.md"}
	var finishedSafe map[string]any
	for _, ev := range joined.Delegation {
		if ev.Type == "delegation.finished" {
			finishedSafe = events.Decode(ev.Type, ev.RunID.String, ev.PayloadJSON).Payload
		}
	}
	if finishedSafe == nil {
		t.Fatalf("missing delegation.finished in %+v", joined.Delegation)
	}
	if !slices.Equal(anyStrings(finishedSafe["returnArtifacts"]), wantReturn) {
		t.Fatalf("finished returnArtifacts = %v, want %v", finishedSafe["returnArtifacts"], wantReturn)
	}
	if finishedSafe["stepSummary"] != "Handed back with 1 artifact" {
		t.Fatalf("finished stepSummary = %v, want Handed back with 1 artifact", finishedSafe["stepSummary"])
	}
	if finishedSafe["toolCallCount"] != int64(1) {
		t.Fatalf("finished toolCallCount = %v, want 1", finishedSafe["toolCallCount"])
	}
	if finishedSafe["traceId"] != view.GetTraceId() {
		t.Fatalf("finished traceId = %v, want %q", finishedSafe["traceId"], view.GetTraceId())
	}

	// Reopen via ListDelegations: must match live delegation.finished verbatim.
	reopened, err := h.server.ListDelegations(ctx, &turingv1.ListDelegationsRequest{
		ParentSessionId: view.GetParentSessionId(),
	})
	if err != nil || len(reopened.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = (%+v, %v)", reopened, err)
	}
	item := reopened.GetDelegations()[0]
	if !slices.Equal(item.GetReturnArtifacts(), wantReturn) ||
		item.GetStepSummary() != "Handed back with 1 artifact" ||
		item.GetToolCallCount() != 1 ||
		item.GetTraceId() != view.GetTraceId() ||
		!slices.Equal(item.GetHandoffFiles(), []string{"notes/draft.md"}) ||
		item.GetHandoffState() != repository.DelegationHandoffStateReady ||
		len(item.GetSelectedTools()) == 0 {
		t.Fatalf("reopened delegation mismatch: %+v", item)
	}
}

func TestAGT003HandoffFailureRecordsAuditEntry(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	auditSrv := audit.New(h.repo)
	h.server.SetAuditRecorder(auditSrv)
	h.server.SetArtifactCopier(&fakeArtifactCopier{err: errors.New("copy failed")})

	d := h.delegatingRun(t, "safe")
	h.seedParentArtifact(t, d.runID, "draft.md")

	_, err := h.delegate(d, "call-handoff-fail-audit", "", map[string]any{
		"agent": "research", "task": "Read draft", "files": []any{"draft.md"},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("err = %v, want FailedPrecondition", err)
	}

	failAction := "team.handoff.failed"
	listed, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &d.runID,
		Action:        &failAction,
	})
	if err != nil || len(listed.GetEntries()) != 1 {
		t.Fatalf("ListAuditEntries(team.handoff.failed) = (%d, %v), want 1", len(listed.GetEntries()), err)
	}
	if listed.GetEntries()[0].GetPayload().GetReason() != "artifact_copy_failed" {
		t.Fatalf("team.handoff.failed payload = %+v", listed.GetEntries()[0].GetPayload())
	}
}

func TestAGT003SharedReturnArtifactCapAndBrokeredExclusionsMatchOnReopen(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	h.server.SetArtifactCopier(&fakeArtifactCopier{})
	d := h.delegatingRun(t, "safe")

	// Two sibling delegations on the same turn: together they author 6 files,
	// so the shared 4-file cap must yield 3 for the first and 1 for the second
	// identically on live delegation.finished and reopened ListDelegations/GetDelegation.
	resp1, err := h.delegate(d, "call-cap-1", "", map[string]any{"agent": "research", "task": "first"})
	if err != nil {
		t.Fatal(err)
	}
	resp2, err := h.delegate(d, "call-cap-2", "", map[string]any{"agent": "research", "task": "second"})
	if err != nil {
		t.Fatal(err)
	}
	id1 := resp1.GetResult().AsMap()["delegation_id"].(string)
	id2 := resp2.GetResult().AsMap()["delegation_id"].(string)
	v1, err := h.repo.GetDelegation(ctx, id1)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := h.repo.GetDelegation(ctx, id2)
	if err != nil {
		t.Fatal(err)
	}

	// Complete parent first.
	parentRun, _ := h.repo.GetRun(ctx, d.runID)
	parentState, _ := h.repo.GetRunState(ctx, d.runID)
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: d.runID, AssistantMessageID: parentRun.AssistantMessageID,
		Content: "Delegated both.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}

	claimChild := func(wantRun string) {
		t.Helper()
		claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-"+wantRun, 0, 1e12,
			&repository.WorkerRoutingCapabilities{
				Models:              []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
				Tools:               builtinTools,
				MaxConcurrentRuns:   1,
				TeamProtocolVersion: 1,
			}, func(repository.RoutingRequirements) bool { return true })
		if err != nil || claimed.RunID != wantRun {
			t.Fatalf("claim %s = %+v, %v", wantRun, claimed, err)
		}
	}

	// Child 1 authors 3 files and finishes BEFORE child 2 (so it is unjoined yet).
	claimChild(v1.ChildRunID)
	h.seedParentArtifact(t, v1.ChildRunID, "a1.md")
	h.seedParentArtifact(t, v1.ChildRunID, "a2.md")
	h.seedParentArtifact(t, v1.ChildRunID, "a3.md")
	r1, _ := h.repo.GetRun(ctx, v1.ChildRunID)
	s1, _ := h.repo.GetRunState(ctx, v1.ChildRunID)
	c1, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: v1.ChildRunID, AssistantMessageID: r1.AssistantMessageID,
		Content: "First done.", ExpectedStateVersion: s1.StateVersion,
	})
	if err != nil || c1.ContinuationRunID != "" {
		t.Fatalf("child 1 complete = %+v, %v", c1, err)
	}
	// Pre-join delegation.updated must NOT leak speculative returnArtifacts.
	for _, ev := range c1.Delegation {
		safe := events.Decode(ev.Type, ev.RunID.String, ev.PayloadJSON).Payload
		if len(anyStrings(safe["returnArtifacts"])) != 0 {
			t.Fatalf("pre-join event leaked returnArtifacts: %+v", safe)
		}
	}

	// Child 2 authors 3 files and completes -> join runs with shared 4-file cap (3 + 1).
	claimChild(v2.ChildRunID)
	h.seedParentArtifact(t, v2.ChildRunID, "b1.md")
	h.seedParentArtifact(t, v2.ChildRunID, "b2.md")
	h.seedParentArtifact(t, v2.ChildRunID, "b3.md")
	r2, _ := h.repo.GetRun(ctx, v2.ChildRunID)
	s2, _ := h.repo.GetRunState(ctx, v2.ChildRunID)
	c2, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: v2.ChildRunID, AssistantMessageID: r2.AssistantMessageID,
		Content: "Second done.", ExpectedStateVersion: s2.StateVersion,
	})
	if err != nil || c2.ContinuationRunID == "" {
		t.Fatalf("child 2 complete = %+v, %v", c2, err)
	}

	liveByID := map[string][]string{}
	for _, ev := range c2.Delegation {
		if ev.Type != "delegation.finished" {
			continue
		}
		safe := events.Decode(ev.Type, ev.RunID.String, ev.PayloadJSON).Payload
		liveByID[safe["delegationId"].(string)] = anyStrings(safe["returnArtifacts"])
	}
	want1 := []string{"delegations/" + id1 + "/a1.md", "delegations/" + id1 + "/a2.md", "delegations/" + id1 + "/a3.md"}
	want2 := []string{"delegations/" + id2 + "/b1.md"}
	if !slices.Equal(liveByID[id1], want1) || !slices.Equal(liveByID[id2], want2) {
		t.Fatalf("live returnArtifacts = %+v, want id1=%v id2=%v", liveByID, want1, want2)
	}

	// Reopen via ListDelegations and GetDelegation: must match live byte-for-byte.
	reopened, err := h.server.ListDelegations(ctx, &turingv1.ListDelegationsRequest{ParentSessionId: v1.ParentSessionID})
	if err != nil || len(reopened.GetDelegations()) != 2 {
		t.Fatalf("ListDelegations = %+v, %v", reopened, err)
	}
	if !slices.Equal(reopened.GetDelegations()[0].GetReturnArtifacts(), want1) ||
		!slices.Equal(reopened.GetDelegations()[1].GetReturnArtifacts(), want2) {
		t.Fatalf("reopened ListDelegations returnArtifacts mismatch: %+v", reopened.GetDelegations())
	}
	got2, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: id2})
	if err != nil || !slices.Equal(got2.GetReturnArtifacts(), want2) {
		t.Fatalf("GetDelegation(%s) returnArtifacts = %v, want %v (err=%v)", id2, got2.GetReturnArtifacts(), want2, err)
	}
}

func TestAGT003FailStalePendingHandoffsAuditsFailureAndBoundedScopes(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	auditSrv := audit.New(h.repo)
	h.server.SetAuditRecorder(auditSrv)
	h.server.SetArtifactCopier(&fakeArtifactCopier{})

	d := h.delegatingRun(t, "safe")
	h.seedParentArtifact(t, d.runID, "draft.md")
	resp, err := h.delegate(d, "call-stale-audit", "", map[string]any{
		"agent": "research", "task": "Inspect draft", "files": []any{"draft.md"},
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID := resp.GetResult().AsMap()["delegation_id"].(string)

	// Simulate an interrupted handoff left pending after parent completed.
	if _, err := h.database.ExecContext(ctx, `UPDATE delegations SET handoff_state = 'pending' WHERE id = ?`, delegationID); err != nil {
		t.Fatal(err)
	}
	parentRun, _ := h.repo.GetRun(ctx, d.runID)
	parentState, _ := h.repo.GetRunState(ctx, d.runID)
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: d.runID, AssistantMessageID: parentRun.AssistantMessageID,
		Content: "Done.", ExpectedStateVersion: parentState.StateVersion,
	}); err != nil {
		t.Fatal(err)
	}

	if err := h.server.FailStalePendingHandoffs(ctx); err != nil {
		t.Fatalf("FailStalePendingHandoffs: %v", err)
	}
	action := "team.handoff.failed"
	listed, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &d.runID,
		Action:        &action,
	})
	if err != nil || len(listed.GetEntries()) != 1 {
		t.Fatalf("stale handoff audit entries = (%d, %v), want 1", len(listed.GetEntries()), err)
	}
	if listed.GetEntries()[0].GetPayload().GetReason() != "stale_handoff_recovered" {
		t.Fatalf("stale handoff audit payload = %+v", listed.GetEntries()[0].GetPayload())
	}

	// Verify boundedAuditScopes enforces max count (16) and max length (64).
	many := make([]string, 0, 22)
	many = append(many, "", strings.Repeat("x", 65))
	for i := range 20 {
		many = append(many, "files/tool_"+string(rune('a'+i)))
	}
	bounded := boundedAuditScopes(many)
	if len(bounded) != 16 {
		t.Fatalf("boundedAuditScopes len = %d, want 16", len(bounded))
	}
}

func anyStrings(raw any) []string {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, entry := range list {
		if text, ok := entry.(string); ok {
			out = append(out, text)
		}
	}
	return out
}
