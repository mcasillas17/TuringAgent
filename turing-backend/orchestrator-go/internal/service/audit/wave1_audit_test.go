package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestWave1AuditProjectionsAllowlistSafeFieldsAndDropSecrets(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	rows := []struct {
		id        string
		actorType string
		actorID   string
		action    string
		target    string
		payload   string
	}{
		{
			id:        "w1_imcp_create",
			actorType: "client",
			action:    "inbound_mcp.client.created",
			target:    "mcpcli_1",
			payload:   `{"name":"OpenAI Dots","scopes":["memory:read","events:subscribe"],"allowedSessionCount":2,"bearerToken":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_scopes",
			actorType: "client",
			action:    "inbound_mcp.client.scopes_updated",
			target:    "mcpcli_1",
			payload:   `{"name":"OpenAI Dots","scopes":["memory:propose"],"tokenHash":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_auth",
			actorType: "mcp",
			actorID:   "10.20.30.40:55555",
			action:    "inbound_mcp.auth.failed",
			target:    "/mcp",
			payload:   `{"method":"POST","reason":"invalid_token","authorization":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_origin",
			actorType: "mcp",
			actorID:   "10.20.30.41:55556",
			action:    "inbound_mcp.origin.rejected",
			target:    "/mcp",
			payload:   `{"method":"POST","reason":"origin_not_allowed","origin":"https://evil.example","token":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_tool",
			actorType: "mcp",
			actorID:   "mcpcli_1",
			action:    "inbound_mcp.tool.called",
			target:    "turing.memory.search",
			payload:   `{"toolName":"turing.memory.search","status":"ok","reason":"","arguments":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_delegate_tool",
			actorType: "mcp",
			actorID:   "mcpcli_1",
			action:    "inbound_mcp.tool.called",
			target:    "turing.tasks.delegate",
			payload:   `{"toolName":"turing.tasks.delegate","profileId":"research","status":"ok","task":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_sub",
			actorType: "mcp",
			actorID:   "mcpcli_1",
			action:    "inbound_mcp.subscription.created",
			target:    "sub_1",
			payload:   `{"eventName":"run.completed","callbackHost":"hooks.dots.example","status":"created","secret":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_imcp_deliver_fail",
			actorType: "mcp",
			actorID:   "mcpcli_1",
			action:    "inbound_mcp.event.delivery_failed",
			target:    "sub_1",
			payload:   `{"eventName":"delegation.finished","callbackHost":"hooks.dots.example","status":"failed","reason":"gone","signature":"SENTINEL_INBOUND_SECRET"}`,
		},
		{
			id:        "w1_wh_create",
			actorType: "client",
			action:    "webhook.created",
			target:    "wh_1",
			payload:   `{"name":"grok_daily","displayName":"Grok Routine","endpointHost":"hooks.grok.example","authMode":"bearer","credential":"SENTINEL_WEBHOOK_SECRET"}`,
		},
		{
			id:        "w1_wh_trigger",
			actorType: "runtime",
			action:    "webhook.triggered",
			target:    "wh_1",
			payload:   `{"name":"grok_daily","endpointHost":"hooks.grok.example","status":"succeeded","payload":"SENTINEL_WEBHOOK_SECRET"}`,
		},
		{
			id:        "w1_mem_sens",
			actorType: "client",
			action:    "memory.sensitivity.changed",
			target:    "note_1",
			payload:   `{"targetKind":"note","sensitivity":"remote_ok","content":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w1_mem_ov_set",
			actorType: "client",
			action:    "memory.sensitivity.override_set",
			target:    "memsov_1",
			payload:   `{"targetKind":"persona","targetId":"persona.md","destinationKind":"remote_model","destination":"api.anthropic.com","allowed":true,"noteBody":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w1_mem_ov_block",
			actorType: "client",
			action:    "memory.sensitivity.override_set",
			target:    "memsov_2",
			payload:   `{"targetKind":"profile","targetId":"profile.md","destinationKind":"a2a","destination":"peer.example","allowed":false}`,
		},
		{
			id:        "w1_mem_ov_rev",
			actorType: "client",
			action:    "memory.sensitivity.override_revoked",
			target:    "memsov_1",
			payload:   `{"targetKind":"persona","targetId":"persona.md","destinationKind":"remote_model","destination":"api.anthropic.com","secret":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w1_mem_ov_used",
			actorType: "system",
			action:    "memory.sensitivity.override_used",
			target:    "persona.md",
			payload:   `{"targetKind":"persona","targetId":"persona.md","destinationKind":"remote_model","destination":"api.anthropic.com","content":"SENTINEL_MEMORY_BODY"}`,
		},
	}

	for i, row := range rows {
		insertAuditRow(t, database, row.id, "", row.actorType, row.actorID, row.action, row.target, row.payload, canonicalTime(i))
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(resp.GetEntries()) != len(rows) {
		t.Fatalf("entries = %d, want %d", len(resp.GetEntries()), len(rows))
	}

	raw, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	for _, sentinel := range []string{
		"SENTINEL_INBOUND_SECRET",
		"SENTINEL_WEBHOOK_SECRET",
		"SENTINEL_MEMORY_BODY",
		"10.20.30.40:55555",
		"10.20.30.41:55556",
	} {
		if strings.Contains(string(raw), sentinel) {
			t.Fatalf("audit response leaked %q: %s", sentinel, raw)
		}
	}

	byID := map[string]*turingv1.AuditEntry{}
	for _, entry := range resp.GetEntries() {
		byID[entry.GetAuditId()] = entry
	}

	if got := byID["w1_imcp_create"].GetPayload(); got.GetDisplayName() != "OpenAI Dots" ||
		len(got.GetScopes()) != 2 || got.GetScopes()[0] != "memory:read" || got.GetScopes()[1] != "events:subscribe" {
		t.Fatalf("inbound_mcp.client.created payload = %+v", got)
	}
	if got := byID["w1_imcp_scopes"].GetPayload(); got.GetDisplayName() != "OpenAI Dots" ||
		len(got.GetScopes()) != 1 || got.GetScopes()[0] != "memory:propose" {
		t.Fatalf("inbound_mcp.client.scopes_updated payload = %+v", got)
	}
	if got := byID["w1_imcp_auth"]; got.ActorId != nil ||
		got.GetPayload().GetMethod() != "POST" || got.GetPayload().GetReason() != "invalid_token" {
		t.Fatalf("inbound_mcp.auth.failed entry = %+v", got)
	}
	if got := byID["w1_imcp_origin"]; got.ActorId != nil ||
		got.GetPayload().GetReason() != "origin_not_allowed" {
		t.Fatalf("inbound_mcp.origin.rejected entry = %+v", got)
	}
	if got := byID["w1_imcp_tool"].GetPayload(); got.GetToolName() != "turing.memory.search" || got.GetStatus() != "ok" {
		t.Fatalf("inbound_mcp.tool.called payload = %+v", got)
	}
	if got := byID["w1_imcp_delegate_tool"].GetPayload(); got.GetToolName() != "turing.tasks.delegate" ||
		got.GetDisplayName() != "research" || got.GetStatus() != "ok" {
		t.Fatalf("inbound_mcp.tool.called (delegate) payload = %+v", got)
	}
	if got := byID["w1_imcp_sub"].GetPayload(); got.GetMethod() != "run.completed" ||
		got.GetEndpointHost() != "hooks.dots.example" || got.GetStatus() != "created" {
		t.Fatalf("inbound_mcp.subscription.created payload = %+v", got)
	}
	if got := byID["w1_imcp_deliver_fail"].GetPayload(); got.GetMethod() != "delegation.finished" ||
		got.GetEndpointHost() != "hooks.dots.example" || got.GetStatus() != "failed" || got.GetReason() != "gone" {
		t.Fatalf("inbound_mcp.event.delivery_failed payload = %+v", got)
	}
	if got := byID["w1_wh_create"].GetPayload(); got.GetServerName() != "grok_daily" ||
		got.GetDisplayName() != "Grok Routine" || got.GetEndpointHost() != "hooks.grok.example" {
		t.Fatalf("webhook.created payload = %+v", got)
	}
	if got := byID["w1_wh_trigger"].GetPayload(); got.GetServerName() != "grok_daily" ||
		got.GetEndpointHost() != "hooks.grok.example" || got.GetStatus() != "succeeded" {
		t.Fatalf("webhook.triggered payload = %+v", got)
	}
	if got := byID["w1_mem_sens"].GetPayload(); got.GetPhase() != "note" || got.GetStatus() != "remote_ok" {
		t.Fatalf("memory.sensitivity.changed payload = %+v", got)
	}
	if got := byID["w1_mem_ov_set"].GetPayload(); got.GetPhase() != "persona" ||
		got.GetProvider() != "remote_model" || got.GetEndpointHost() != "api.anthropic.com" || got.GetStatus() != "allowed" {
		t.Fatalf("memory.sensitivity.override_set (allowed) payload = %+v", got)
	}
	if got := byID["w1_mem_ov_block"].GetPayload(); got.GetPhase() != "profile" ||
		got.GetProvider() != "a2a" || got.GetEndpointHost() != "peer.example" || got.GetStatus() != "blocked" {
		t.Fatalf("memory.sensitivity.override_set (blocked) payload = %+v", got)
	}
	if got := byID["w1_mem_ov_rev"].GetPayload(); got.GetPhase() != "persona" ||
		got.GetProvider() != "remote_model" || got.GetEndpointHost() != "api.anthropic.com" {
		t.Fatalf("memory.sensitivity.override_revoked payload = %+v", got)
	}
	if got := byID["w1_mem_ov_used"].GetPayload(); got.GetPhase() != "persona" ||
		got.GetProvider() != "remote_model" || got.GetEndpointHost() != "api.anthropic.com" {
		t.Fatalf("memory.sensitivity.override_used payload = %+v", got)
	}
}
