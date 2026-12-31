package events

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/eventtype"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestEventTypeTableMatchesSharedCanonicalRegistry(t *testing.T) {
	all := eventtype.All()
	if len(all) != len(eventTypes) {
		t.Fatalf("eventtype.All() has %d entries, events.eventTypes has %d", len(all), len(eventTypes))
	}
	for _, name := range all {
		enumVal, ok := eventTypes[name]
		if !ok || enumVal == turingv1.TuringEventType_TURING_EVENT_TYPE_UNSPECIFIED {
			t.Fatalf("canonical type %q missing or unspecified in events.eventTypes", name)
		}
		if got := CanonicalType(name); got != name {
			t.Fatalf("CanonicalType(%q) = %q, want %q", name, got, name)
		}
	}
}

// TestLegacySystemErrorAndUnknownEventsNeverExposeSecrets verifies TUR-023 at
// the public read boundary across Decode, ListEvents, and SubscribeSessionEvents
// (both replay and live bus) for every spelling of system, error, and unknown
// event types.
func TestLegacySystemErrorAndUnknownEventsNeverExposeSecrets(t *testing.T) {
	const (
		secretBearer = "Bearer sk-legacy-secret-998877"
		secretKey    = "AKIA-LEGACY-SECRET-KEY"
		secretPath   = "/Users/owner/.ssh/id_ed25519"
		secretNested = "nested-secret-value-42"
	)
	poisonPayloads := []string{
		`{"message":"` + secretBearer + `","error":"` + secretKey + `","path":"` + secretPath + `","nested":{"secret":"` + secretNested + `"},"status":"ok","note":"do not leak","ready":true}`,
		`not valid json carrying ` + secretBearer + ` and ` + secretKey,
	}
	hostileTypes := []string{
		"system", "SYSTEM", "TURING_EVENT_TYPE_SYSTEM", "  System ",
		"error", "ERROR", "TURING_EVENT_TYPE_ERROR", "Error",
		"legacy.custom.dump", "TURING_EVENT_TYPE_FUTURE_THING", "", "   ",
		AttentionChangedType,
	}

	h := newEventHarness(t)
	run := seedEventRun(t, h, "TUR-023 hostile types")
	client := turingv1.NewEventServiceClient(h.conn)
	ctx := context.Background()

	var seededIDs []string
	for _, evType := range hostileTypes {
		for _, payload := range poisonPayloads {
			// Direct Decode check.
			safe := Decode(evType, run.runID, payload)
			if len(safe.Payload) != 0 {
				t.Fatalf("Decode(%q) leaked fields: %#v", evType, safe.Payload)
			}
			if safe.RunState != nil {
				t.Fatalf("Decode(%q) projected RunState: %+v", evType, safe.RunState)
			}
			if evType == AttentionChangedType {
				continue
			}
			ev := appendLegacyEvent(t, h, run, evType, payload)
			seededIDs = append(seededIDs, ev.EventID)
		}
	}

	// ListEvents check (replay path).
	listResp, err := client.ListEvents(ctx, &turingv1.ListEventsRequest{SessionId: run.sessionID, Limit: 500})
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	listedByID := make(map[string]*turingv1.TuringEvent, len(listResp.GetEvents()))
	for _, ev := range listResp.GetEvents() {
		listedByID[ev.GetEventId()] = ev
		for _, secret := range []string{secretBearer, secretKey, secretPath, secretNested} {
			if strings.Contains(ev.String(), secret) {
				t.Fatalf("ListEvents leaked %q on event %s (%v)", secret, ev.GetEventId(), ev.GetType())
			}
		}
	}
	for _, id := range seededIDs {
		ev, ok := listedByID[id]
		if !ok {
			t.Fatalf("seeded event %s missing from ListEvents", id)
		}
		if len(ev.GetPayload().GetFields()) != 0 {
			t.Fatalf("ListEvents returned non-empty payload for %s (%v): %s", id, ev.GetType(), ev.GetPayload())
		}
	}

	// SubscribeSessionEvents check (durable replay + live bus).
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := client.SubscribeSessionEvents(streamCtx, &turingv1.SubscribeSessionEventsRequest{SessionId: run.sessionID})
	if err != nil {
		t.Fatalf("SubscribeSessionEvents: %v", err)
	}
	for i := 0; i < len(listResp.GetEvents()); i++ {
		ev, err := stream.Recv()
		if err != nil {
			t.Fatalf("SubscribeSessionEvents replay %d: %v", i, err)
		}
		for _, secret := range []string{secretBearer, secretKey, secretPath, secretNested} {
			if strings.Contains(ev.String(), secret) {
				t.Fatalf("SubscribeSessionEvents replay leaked %q on %s", secret, ev.GetEventId())
			}
		}
	}

	reader := newLiveStreamReader(stream)
	nextSeq := listResp.GetLatestSequence()
	for _, evType := range []string{"system", "error", "unknown.legacy"} {
		nextSeq++
		live := reader.awaitLiveBusEvent(t, h, Event{
			EventID:     "evt_live_" + evType,
			SessionID:   run.sessionID,
			RunID:       run.runID,
			TraceID:     "trace_live",
			Sequence:    nextSeq,
			Type:        evType,
			CreatedAt:   "2026-08-20T00:00:00Z",
			PayloadJSON: poisonPayloads[0],
		})
		if len(live.GetPayload().GetFields()) != 0 {
			t.Fatalf("live SubscribeSessionEvents leaked payload on %q: %s", evType, live.GetPayload())
		}
		for _, secret := range []string{secretBearer, secretKey, secretPath, secretNested} {
			if strings.Contains(live.String(), secret) {
				t.Fatalf("live SubscribeSessionEvents leaked %q on %q", secret, evType)
			}
		}
	}
}

// TestStrictPerTypeAllowlistDropsArbitrarySecretsAndKeepsAllowlistedFields
// walks every governed durable event type with both valid allowlisted fields
// and injected sensitive/arbitrary fields, verifying strict allowlist behavior.
func TestStrictPerTypeAllowlistDropsArbitrarySecretsAndKeepsAllowlistedFields(t *testing.T) {
	const leaked = "sk-injected-secret-must-never-appear"
	cases := []struct {
		eventType string
		payload   map[string]any
		want      map[string]any
	}{
		{
			eventType: "message.started",
			payload:   map[string]any{"messageId": "msg_1", "role": "assistant", "secret": leaked, "args": map[string]any{"x": leaked}},
			want:      map[string]any{"messageId": "msg_1", "role": "assistant"},
		},
		{
			eventType: "message.delta",
			payload:   map[string]any{"messageId": "msg_1", "delta": "hello ", "token": leaked, "raw": map[string]any{"k": leaked}},
			want:      map[string]any{"messageId": "msg_1", "delta": "hello "},
		},
		{
			eventType: "message.completed",
			payload:   map[string]any{"messageId": "msg_1", "content": "final answer", "authorization": leaked},
			want:      map[string]any{"messageId": "msg_1", "content": "final answer"},
		},
		{
			eventType: "agent.run.queued",
			payload:   map[string]any{"runId": "run_1", "jobId": "job_1", "status": "queued", "agentId": "general_assistant", "apiKey": leaked},
			want:      map[string]any{"runId": "run_1", "jobId": "job_1", "status": "queued", "agentId": "general_assistant"},
		},
		{
			eventType: "agent.run.started",
			payload:   map[string]any{"runId": "run_1", "jobId": "job_1", "status": "running", "agentId": "general_assistant", "attempt": 2, "assignmentAttemptId": "att_1", "secret": leaked},
			want:      map[string]any{"runId": "run_1", "jobId": "job_1", "status": "running", "agentId": "general_assistant", "attempt": int64(2)},
		},
		{
			eventType: "agent.run.completed",
			payload:   map[string]any{"runId": "run_1", "assistantMessageId": "msg_1", "error": leaked},
			want:      map[string]any{"runId": "run_1", "assistantMessageId": "msg_1"},
		},
		{
			eventType: "agent.run.state_changed",
			payload:   map[string]any{"runId": "run_1", "approvalId": "appr_1", "workerId": "w1", "secret": leaked},
			want:      map[string]any{"runId": "run_1", "approvalId": "appr_1"},
		},
		{
			eventType: "agent.run.step",
			payload: map[string]any{
				"note":            "Sending to api.openai.com",
				"reason":          "context_budget",
				"provider":        "openai_compatible",
				"endpoint":        "api.openai.com",
				"model":           "gpt-4o-mini",
				"dataCategories":  []any{"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY"},
				"decisionVersion": 5,
				"recallOmitted":   true,
				"secret":          leaked,
				"stack":           leaked,
			},
			want: map[string]any{
				"note":            "Sending to api.openai.com",
				"reason":          "context_budget",
				"provider":        "openai_compatible",
				"endpoint":        "api.openai.com",
				"model":           "gpt-4o-mini",
				"dataCategories":  []any{"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY"},
				"decisionVersion": int64(5),
				"recallOmitted":   true,
			},
		},
		{
			eventType: "tool.call.started",
			payload:   map[string]any{"toolCallId": "tc_1", "toolName": "files.read", "serverName": "files", "modelToolCallId": "m_1", "args": map[string]any{"secret": leaked}},
			want:      map[string]any{"toolCallId": "tc_1", "toolName": "files.read", "serverName": "files", "modelToolCallId": "m_1"},
		},
		{
			eventType: "tool.call.completed",
			payload:   map[string]any{"toolCallId": "tc_1", "toolName": "files.read", "serverName": "files", "result": leaked, "resultSummary": leaked},
			want:      map[string]any{"toolCallId": "tc_1", "toolName": "files.read", "serverName": "files"},
		},
		{
			eventType: "approval.requested",
			payload:   map[string]any{"approvalId": "appr_1", "toolCallId": "tc_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1", "argsSummary": "summary", "approvalToken": leaked, "args": map[string]any{"raw": leaked}},
			want:      map[string]any{"approvalId": "appr_1", "toolCallId": "tc_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1", "argsSummary": "summary"},
		},
		{
			eventType: "approval.approved",
			payload:   map[string]any{"approvalId": "appr_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1", "approvalToken": leaked},
			want:      map[string]any{"approvalId": "appr_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1"},
		},
		{
			eventType: "approval.consumed",
			payload:   map[string]any{"approvalId": "appr_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1", "secret": leaked},
			want:      map[string]any{"approvalId": "appr_1", "toolName": "files.write", "runId": "run_1", "traceId": "tr_1"},
		},
		{
			eventType: "session.updated",
			payload:   map[string]any{"title": "My chat", "status": "active", "updatedAt": "2026-08-20T00:00:00Z", "secret": leaked},
			want:      map[string]any{"title": "My chat", "status": "active", "updatedAt": "2026-08-20T00:00:00Z"},
		},
		{
			eventType: "session.deleted",
			payload:   map[string]any{"lifecycleVersion": 2, "runs": 3, "messages": 6, "secret": leaked},
			want:      map[string]any{"lifecycleVersion": int64(2), "runs": int64(3), "messages": int64(6)},
		},
		{
			eventType: "delegation.started",
			payload: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "rootRunId": "run_p", "childRunId": "run_c", "activeRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "🔬", "state": "queued",
				"summary": "Asked Research", "stepSummary": "Preparing 1 handoff file", "traceId": "trace_1",
				"task": "Find facts", "selectedTools": []any{"files/files.read"}, "handoffFiles": []any{"notes/draft.md"},
				"handoffState": "pending", "depth": 1, "toolCallCount": 0,
				"egressTools": []any{"web/web.search"}, "egressConsent": "pending", "egressRequired": true, "model": "qwen2.5:7b", "secret": leaked,
			},
			want: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "rootRunId": "run_p", "childRunId": "run_c", "activeRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "🔬", "state": "queued",
				"summary": "Asked Research", "stepSummary": "Preparing 1 handoff file", "traceId": "trace_1",
				"task": "Find facts", "selectedTools": []any{"files/files.read"}, "handoffFiles": []any{"notes/draft.md"},
				"handoffState": "pending", "depth": int64(1), "toolCallCount": int64(0),
				"egressTools": []any{"web/web.search"}, "egressConsent": "pending", "egressRequired": true, "model": "qwen2.5:7b",
			},
		},
		{
			eventType: "delegation.updated",
			payload: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "childRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "", "state": "waiting_approval",
				"summary": "Waiting", "stepSummary": "Awaiting approval for tool action", "approvalId": "appr_9",
				"askedByDelegationId": "del_0", "askedByProfileId": "dev", "askedByDisplayName": "Dev", "askedByEmoji": "💻",
				"depth": 2, "secret": leaked,
			},
			want: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "childRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "", "state": "waiting_approval",
				"summary": "Waiting", "stepSummary": "Awaiting approval for tool action", "approvalId": "appr_9",
				"askedByDelegationId": "del_0", "askedByProfileId": "dev", "askedByDisplayName": "Dev", "askedByEmoji": "💻",
				"depth": int64(2),
			},
		},
		{
			eventType: "delegation.finished",
			payload: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "childRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "🔬", "state": "completed",
				"summary": "Done", "stepSummary": "Handed back with 1 artifact", "traceId": "trace_1",
				"returnArtifacts": []any{"delegations/del_1/report.md"}, "toolCallCount": 2,
				"continuationRunId": "run_cont", "rawOutput": leaked,
			},
			want: map[string]any{
				"delegationId": "del_1", "parentRunId": "run_p", "childRunId": "run_c", "childSessionId": "sess_c",
				"profileId": "research", "displayName": "Research", "emoji": "🔬", "state": "completed",
				"summary": "Done", "stepSummary": "Handed back with 1 artifact", "traceId": "trace_1",
				"returnArtifacts": []any{"delegations/del_1/report.md"}, "toolCallCount": int64(2),
				"continuationRunId": "run_cont",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.eventType, func(t *testing.T) {
			raw, err := json.Marshal(tc.payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}
			safe := Decode(tc.eventType, "run_1", string(raw))
			rendered, err := json.Marshal(safe.Payload)
			if err != nil {
				t.Fatalf("marshal safe payload: %v", err)
			}
			if strings.Contains(string(rendered), leaked) {
				t.Fatalf("%s leaked injected secret: %s", tc.eventType, rendered)
			}
			wantJSON, err := json.Marshal(tc.want)
			if err != nil {
				t.Fatalf("marshal want: %v", err)
			}
			if string(rendered) != string(wantJSON) {
				t.Fatalf("%s projected %s, want %s", tc.eventType, rendered, wantJSON)
			}
		})
	}
}

func TestGovernedRunStepDropsArbitraryReason(t *testing.T) {
	safe := Decode("agent.run.step", "run_1", `{"note":"Allowed note","reason":"secret provider reason sk-123"}`)
	if got := safe.Payload["note"]; got != "Allowed note" {
		t.Fatalf("note = %v, want Allowed note", got)
	}
	if _, exists := safe.Payload["reason"]; exists {
		t.Fatalf("non-governed reason leaked: %#v", safe.Payload)
	}
}

// TestRealRepositoryWritersSurviveStrictAllowlistProjection drives real
// repository event writers and verifies that their public fields survive
// events.Decode (while execution-only keys like workerId are stripped).
func TestRealRepositoryWritersSurviveStrictAllowlistProjection(t *testing.T) {
	h := newEventHarness(t)
	ctx := context.Background()
	session, err := h.repo.CreateSession(ctx, "Real writers")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Real session.updated + agent.run.queued written by EnqueueUserMessage.
	updatedSafe := Decode(enqueued.SessionUpdatedEvent.Type, "", enqueued.SessionUpdatedEvent.PayloadJSON)
	if updatedSafe.Payload["title"] == nil || updatedSafe.Payload["status"] != "active" || updatedSafe.Payload["updatedAt"] == nil {
		t.Fatalf("session.updated allowlist lost fields: %#v", updatedSafe.Payload)
	}
	queuedSafe := Decode(enqueued.QueuedEvent.Type, enqueued.RunID, enqueued.QueuedEvent.PayloadJSON)
	if queuedSafe.RunState == nil || queuedSafe.Payload["jobId"] != enqueued.JobID || queuedSafe.Payload["status"] != "queued" {
		t.Fatalf("agent.run.queued allowlist lost fields: %#v state=%+v", queuedSafe.Payload, queuedSafe.RunState)
	}

	// Real routing capability unavailable notice (including "available", stripping "workerId").
	notice, appended, err := h.repo.AppendPendingRunNotice(ctx, enqueued.RunID,
		`Waiting for a compatible worker: model "missing" is unavailable`,
		map[string]any{
			"reason":                         "routing_capability_unavailable",
			"cause":                          "worker disconnected",
			"workerId":                       "worker-secret-id",
			"agentId":                        "general_assistant",
			"provider":                       "ollama",
			"model":                          "missing",
			"requiredTools":                  []string{"system/system.time"},
			"requiredContextTokens":          8192,
			"minimumWorkerMaxConcurrentRuns": 1,
			"minimumTeamProtocolVersion":     1,
			"externalAgent":                  false,
			"unavailableCapability":          "ROUTING_REQUIREMENT_KIND_MODEL",
			"requested":                      "missing",
			"available":                      []string{"llama3.2"},
		})
	if err != nil || !appended {
		t.Fatalf("AppendPendingRunNotice = %v, %v", appended, err)
	}
	noticeSafe := Decode(notice.Type, enqueued.RunID, notice.PayloadJSON)
	if _, leaked := noticeSafe.Payload["workerId"]; leaked {
		t.Fatalf("routing notice leaked workerId: %#v", noticeSafe.Payload)
	}
	for _, wantKey := range []string{
		"note", "reason", "cause", "agentId", "provider", "model",
		"requiredTools", "requiredContextTokens", "minimumWorkerMaxConcurrentRuns",
		"minimumTeamProtocolVersion", "externalAgent", "unavailableCapability",
		"requested", "available",
	} {
		if _, ok := noticeSafe.Payload[wantKey]; !ok {
			t.Fatalf("routing notice allowlist dropped real writer key %q: %#v", wantKey, noticeSafe.Payload)
		}
	}
}
