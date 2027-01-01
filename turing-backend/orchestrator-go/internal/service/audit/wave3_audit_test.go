package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestWave3AndWatchAuditProjectionsAllowlistSafeFieldsAndDropSecrets(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	rows := []struct {
		id            string
		correlationID string
		actorType     string
		actorID       string
		action        string
		target        string
		payload       string
	}{
		// MCPP-007 MCP 2026-07-28 user-answered form elicitation (4 actions)
		{
			id:            "w3_elicit_req",
			correlationID: "run_1",
			actorType:     "system",
			action:        "mcp.elicitation.requested",
			target:        "elicit_1",
			payload:       `{"elicitation_id":"elicit_1","session_id":"sess_1","run_id":"run_1","operation_id":"mcpop_1","server_id":"mcpsrv_1","server_name":"forms-server","tool_name":"forms.search","endpoint_host":"mcp.forms.example","mode":"deferred_task","round_number":1,"request_count":1,"field_names":["step1.environment","step1.region"],"requestState":"SENTINEL_REQUEST_STATE","request_state":"SENTINEL_REQUEST_STATE","sealed_request_state":"SENTINEL_SEALED_STATE","task_id":"SENTINEL_TASK_HANDLE","answers":{"environment":"SENTINEL_USER_ANSWER"}}`,
		},
		{
			id:            "w3_elicit_sub",
			correlationID: "run_1",
			actorType:     "client",
			action:        "mcp.elicitation.submitted",
			target:        "elicit_1",
			payload:       `{"elicitation_id":"elicit_1","session_id":"sess_1","run_id":"run_1","operation_id":"mcpop_1","server_id":"mcpsrv_1","server_name":"forms-server","tool_name":"forms.search","endpoint_host":"mcp.forms.example","mode":"deferred_task","round_number":2,"action":"accept","egress_acknowledged":true,"answered_keys":["step1"],"answered_field_names":["step1.environment","step1.region"],"answer_bytes":42,"answers":{"environment":"SENTINEL_USER_ANSWER"},"content":{"region":"SENTINEL_FORM_VALUE"},"requestState":"SENTINEL_REQUEST_STATE","form_values":"SENTINEL_USER_ANSWER"}`,
		},
		{
			id:        "w3_elicit_dec",
			actorType: "client",
			action:    "mcp.elicitation.declined",
			target:    "elicit_2",
			payload:   `{"elicitation_id":"elicit_2","session_id":"sess_1","run_id":"run_2","server_id":"mcpsrv_1","server_name":"forms-server","tool_name":"forms.search","endpoint_host":"mcp.forms.example","mode":"inline_mrtr","round_number":1,"action":"decline","requestState":"SENTINEL_REQUEST_STATE","answers":"SENTINEL_USER_ANSWER"}`,
		},
		{
			id:        "w3_elicit_ref",
			actorType: "system",
			action:    "mcp.elicitation.refused",
			target:    "mcpop_2",
			payload:   `{"session_id":"sess_1","run_id":"run_3","operation_id":"mcpop_2","server_id":"mcpsrv_1","server_name":"forms-server","tool_name":"forms.search","endpoint_host":"mcp.forms.example","round_number":3,"reason":"sensitive_field_refused","requestState":"SENTINEL_REQUEST_STATE","raw_schema":"SENTINEL_PEER_PROSE"}`,
		},
		// PRO-001 Proactive GitHub watches (all 14 actions)
		{
			id:        "w3_watch_created",
			actorType: "client",
			action:    "watch.created",
			target:    "wat_1",
			payload:   `{"repoCount":2,"actorScope":"listed","token":"SENTINEL_GH_TOKEN","excerpt":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_updated",
			actorType: "client",
			action:    "watch.updated",
			target:    "wat_1",
			payload:   `{"repoCount":3,"actorScope":"anyone","token":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:        "w3_watch_enabled",
			actorType: "client",
			action:    "watch.enabled",
			target:    "wat_1",
			payload:   `{"connectionId":"conn_gh_1","destination":"https://api.github.com","enabled":true,"accessToken":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:        "w3_watch_disabled",
			actorType: "client",
			action:    "watch.disabled",
			target:    "wat_1",
			payload:   `{"connectionId":"conn_gh_1","destination":"https://api.github.com","enabled":false,"accessToken":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:        "w3_watch_mode",
			actorType: "client",
			action:    "watch.mode.changed",
			target:    "wat_1",
			payload:   `{"mode":"observe","acknowledged":false,"secret":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:        "w3_watch_auto",
			actorType: "client",
			action:    "watch.auto.enabled",
			target:    "wat_1",
			payload:   `{"mode":"auto","acknowledged":true,"secret":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:        "w3_watch_resumed",
			actorType: "client",
			action:    "watch.resumed",
			target:    "wat_1",
			payload:   `{"unexpected":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_deleted",
			actorType: "client",
			action:    "watch.deleted",
			target:    "wat_1",
			payload:   `{"unexpected":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_suspended",
			actorType: "system",
			actorID:   "wat_1",
			action:    "watch.suspended",
			target:    "wat_1",
			payload:   `{"cause":"auth_failed","responseBody":"SENTINEL_GH_TOKEN"}`,
		},
		{
			id:            "w3_watch_prop_accept",
			correlationID: "run_watch_1",
			actorType:     "client",
			action:        "watch.proposal.accepted",
			target:        "wthr_1",
			payload:       `{"watchId":"wat_1","threadId":"wthr_1","eventId":"wevt_1","automationId":"auto_1","runId":"run_watch_1","excerpt":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_prop_dismiss",
			actorType: "client",
			action:    "watch.proposal.dismissed",
			target:    "wthr_1",
			payload:   `{"watchId":"wat_1","threadId":"wthr_1","excerpt":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_rewatched",
			actorType: "client",
			action:    "watch.thread.rewatched",
			target:    "wthr_1",
			payload:   `{"watchId":"wat_1","threadId":"wthr_1","title":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_detached",
			actorType: "client",
			action:    "watch.thread.detached",
			target:    "sess_watch_1",
			payload:   `{"watchId":"wat_1","threadId":"wthr_1","sessionId":"sess_watch_1","title":"SENTINEL_ISSUE_EXCERPT"}`,
		},
		{
			id:        "w3_watch_full",
			actorType: "automation",
			actorID:   "auto_1",
			action:    "watch.thread.session_full",
			target:    "wthr_1",
			payload:   `{"watchId":"wat_1","threadId":"wthr_1","reason":"thread_session_full","excerpt":"SENTINEL_ISSUE_EXCERPT"}`,
		},
	}

	for i, row := range rows {
		insertAuditRow(t, database, row.id, row.correlationID, row.actorType, row.actorID, row.action, row.target, row.payload, canonicalTime(i))
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Page: &turingv1.PageRequest{Limit: 100},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(resp.Entries) != len(rows) {
		t.Fatalf("got %d entries, want %d", len(resp.Entries), len(rows))
	}

	wire, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatalf("protojson.Marshal: %v", err)
	}
	wireText := string(wire)
	for _, sentinel := range []string{
		"SENTINEL_REQUEST_STATE",
		"SENTINEL_SEALED_STATE",
		"SENTINEL_TASK_HANDLE",
		"SENTINEL_USER_ANSWER",
		"SENTINEL_FORM_VALUE",
		"SENTINEL_PEER_PROSE",
		"SENTINEL_GH_TOKEN",
		"SENTINEL_ISSUE_EXCERPT",
	} {
		if strings.Contains(wireText, sentinel) {
			t.Fatalf("audit response leaked forbidden sentinel %q:\n%s", sentinel, wireText)
		}
	}

	byID := make(map[string]*turingv1.AuditEntry, len(resp.Entries))
	for _, entry := range resp.Entries {
		byID[entry.AuditId] = entry
	}

	// MCPP-007 assertions
	elicitReq := byID["w3_elicit_req"]
	if elicitReq.Payload.GetServerName() != "forms-server" ||
		elicitReq.Payload.GetToolName() != "forms.search" ||
		elicitReq.Payload.GetEndpointHost() != "mcp.forms.example" ||
		elicitReq.Payload.GetMethod() != "deferred_task" ||
		elicitReq.Payload.GetPhase() != "round 1" ||
		elicitReq.Payload.GetRequestId() != "mcpop_1" ||
		len(elicitReq.Payload.GetScopes()) != 2 ||
		elicitReq.Payload.GetScopes()[0] != "step1.environment" ||
		elicitReq.Payload.GetScopes()[1] != "step1.region" {
		t.Fatalf("unexpected mcp.elicitation.requested payload: %+v", elicitReq.Payload)
	}

	elicitSub := byID["w3_elicit_sub"]
	if elicitSub.Payload.GetServerName() != "forms-server" ||
		elicitSub.Payload.GetToolName() != "forms.search" ||
		elicitSub.Payload.GetEndpointHost() != "mcp.forms.example" ||
		elicitSub.Payload.GetMethod() != "deferred_task" ||
		elicitSub.Payload.GetPhase() != "round 2" ||
		elicitSub.Payload.GetStatus() != "accept" ||
		elicitSub.Payload.GetRequestId() != "mcpop_1" ||
		len(elicitSub.Payload.GetScopes()) != 2 ||
		elicitSub.Payload.GetScopes()[0] != "step1.environment" ||
		elicitSub.Payload.GetScopes()[1] != "step1.region" {
		t.Fatalf("unexpected mcp.elicitation.submitted payload: %+v", elicitSub.Payload)
	}

	elicitDec := byID["w3_elicit_dec"]
	if elicitDec.Payload.GetServerName() != "forms-server" ||
		elicitDec.Payload.GetToolName() != "forms.search" ||
		elicitDec.Payload.GetEndpointHost() != "mcp.forms.example" ||
		elicitDec.Payload.GetMethod() != "inline_mrtr" ||
		elicitDec.Payload.GetPhase() != "round 1" ||
		elicitDec.Payload.GetStatus() != "decline" ||
		elicitDec.Payload.RequestId != nil ||
		len(elicitDec.Payload.GetScopes()) != 0 {
		t.Fatalf("unexpected mcp.elicitation.declined payload: %+v", elicitDec.Payload)
	}

	elicitRef := byID["w3_elicit_ref"]
	if elicitRef.Payload.GetServerName() != "forms-server" ||
		elicitRef.Payload.GetToolName() != "forms.search" ||
		elicitRef.Payload.GetEndpointHost() != "mcp.forms.example" ||
		elicitRef.Payload.GetPhase() != "round 3" ||
		elicitRef.Payload.GetReason() != "sensitive_field_refused" ||
		elicitRef.Payload.GetRequestId() != "mcpop_2" {
		t.Fatalf("unexpected mcp.elicitation.refused payload: %+v", elicitRef.Payload)
	}

	// PRO-001 watch assertions
	if p := byID["w3_watch_created"].Payload; p.GetPhase() != "listed" {
		t.Fatalf("watch.created payload = %+v, want phase=listed", p)
	}
	if p := byID["w3_watch_updated"].Payload; p.GetPhase() != "anyone" {
		t.Fatalf("watch.updated payload = %+v, want phase=anyone", p)
	}
	if p := byID["w3_watch_enabled"].Payload; p.GetRequestId() != "conn_gh_1" ||
		p.GetEndpointHost() != "https://api.github.com" ||
		p.GetStatus() != "enabled" {
		t.Fatalf("watch.enabled payload = %+v", p)
	}
	if p := byID["w3_watch_disabled"].Payload; p.GetRequestId() != "conn_gh_1" ||
		p.GetEndpointHost() != "https://api.github.com" ||
		p.GetStatus() != "disabled" {
		t.Fatalf("watch.disabled payload = %+v", p)
	}
	if p := byID["w3_watch_mode"].Payload; p.GetStatus() != "observe" || p.Phase != nil {
		t.Fatalf("watch.mode.changed payload = %+v, want status=observe and nil phase", p)
	}
	if p := byID["w3_watch_auto"].Payload; p.GetStatus() != "auto" || p.GetPhase() != "acknowledged" {
		t.Fatalf("watch.auto.enabled payload = %+v", p)
	}
	for _, metaOnlyID := range []string{"w3_watch_resumed", "w3_watch_deleted"} {
		p := byID[metaOnlyID].Payload
		if p.State != turingv1.AuditPayloadState_AUDIT_PAYLOAD_STATE_PRESENT {
			t.Fatalf("%s state = %v, want PRESENT", metaOnlyID, p.State)
		}
		if p.Status != nil || p.Reason != nil || p.Phase != nil || p.DisplayName != nil || p.RequestId != nil {
			t.Fatalf("%s expected metadata-only payload, got %+v", metaOnlyID, p)
		}
	}
	if p := byID["w3_watch_suspended"].Payload; p.GetReason() != "auth_failed" {
		t.Fatalf("watch.suspended payload = %+v, want reason=auth_failed", p)
	}
	if p := byID["w3_watch_prop_accept"].Payload; p.GetDisplayName() != "wat_1" ||
		p.GetAutomationId() != "auto_1" ||
		p.GetRequestId() != "wevt_1" {
		t.Fatalf("watch.proposal.accepted payload = %+v", p)
	}
	if p := byID["w3_watch_prop_dismiss"].Payload; p.GetDisplayName() != "wat_1" || p.RequestId != nil {
		t.Fatalf("watch.proposal.dismissed payload = %+v", p)
	}
	if p := byID["w3_watch_rewatched"].Payload; p.GetDisplayName() != "wat_1" {
		t.Fatalf("watch.thread.rewatched payload = %+v", p)
	}
	if p := byID["w3_watch_detached"].Payload; p.GetDisplayName() != "wat_1" || p.GetRequestId() != "wthr_1" {
		t.Fatalf("watch.thread.detached payload = %+v", p)
	}
	if p := byID["w3_watch_full"].Payload; p.GetDisplayName() != "wat_1" || p.GetReason() != "thread_session_full" {
		t.Fatalf("watch.thread.session_full payload = %+v", p)
	}
}

func TestMCPElicitationRoundAndFieldListBoundsFailClosed(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	// Over-limit field_names (>32) and non-positive / malformed round_number
	// must be omitted cleanly without failing the read or leaking other keys,
	// while an exact 32-field form, maximum 257-byte `<128>.<128>` qualified
	// names, and dot-colliding duplicates (`"a.b.c"`, `"a.b.c"`) must all
	// project cleanly (and 258-byte items must fail closed).
	var exactFields []string
	for i := 0; i < maxAuditElicitationFields; i++ {
		exactFields = append(exactFields, `"req.f`+string(rune('a'+(i%26)))+string(rune('0'+(i/26)))+`"`)
	}
	tooManyFields := append(append([]string{}, exactFields...), `"req.f_overflow"`)
	maxQualified := strings.Repeat("k", 128) + "." + strings.Repeat("f", 128) // 257 bytes
	overQualified := maxQualified + "x"                                       // 258 bytes

	overPayload := `{"server_name":"forms","tool_name":"forms.run","round_number":0,"field_names":[` + strings.Join(tooManyFields, ",") + `],"answers":"SENTINEL_NEVER_LEAK"}`
	exactPayload := `{"server_name":"forms","tool_name":"forms.run","round_number":2,"field_names":[` + strings.Join(exactFields, ",") + `],"requestState":"SENTINEL_NEVER_LEAK"}`
	maxAndCollisionPayload := `{"server_name":"forms","tool_name":"forms.run","round_number":1,"action":"accept","answered_field_names":["` + maxQualified + `","a.b.c","a.b.c"],"answers":"SENTINEL_NEVER_LEAK"}`
	overBytePayload := `{"server_name":"forms","tool_name":"forms.run","round_number":1,"field_names":["` + overQualified + `"],"answers":"SENTINEL_NEVER_LEAK"}`

	insertAuditRow(t, database, "w3_elicit_bounds", "", "system", "", "mcp.elicitation.requested", "elicit_b", overPayload, canonicalTime(0))
	insertAuditRow(t, database, "w3_elicit_exact", "", "system", "", "mcp.elicitation.requested", "elicit_e", exactPayload, canonicalTime(1))
	insertAuditRow(t, database, "w3_elicit_max_coll", "", "client", "", "mcp.elicitation.submitted", "elicit_m", maxAndCollisionPayload, canonicalTime(2))
	insertAuditRow(t, database, "w3_elicit_over_byte", "", "system", "", "mcp.elicitation.requested", "elicit_o", overBytePayload, canonicalTime(3))

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:  &turingv1.PageRequest{Limit: 10},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(resp.Entries) != 4 {
		t.Fatalf("got %d entries, want 4", len(resp.Entries))
	}
	raw, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatalf("protojson.Marshal: %v", err)
	}
	if strings.Contains(string(raw), "SENTINEL_NEVER_LEAK") {
		t.Fatalf("audit bounds response leaked sentinel: %s", raw)
	}
	p := resp.Entries[0].Payload
	if p.GetServerName() != "forms" || p.GetToolName() != "forms.run" {
		t.Fatalf("valid fields dropped unexpectedly: %+v", p)
	}
	if p.Phase != nil {
		t.Fatalf("round_number=0 should omit phase, got %q", *p.Phase)
	}
	if len(p.GetScopes()) != 0 {
		t.Fatalf("over-limit field_names should be omitted, got %v", p.GetScopes())
	}
	exact := resp.Entries[1].Payload
	if exact.GetPhase() != "round 2" || len(exact.GetScopes()) != maxAuditElicitationFields {
		t.Fatalf("exact-limit field_names should be preserved, got %+v", exact)
	}
	maxColl := resp.Entries[2].Payload
	if len(maxColl.GetScopes()) != 2 || maxColl.GetScopes()[0] != maxQualified || maxColl.GetScopes()[1] != "a.b.c" {
		t.Fatalf("257-byte qualified name and dot-collision dedup failed: got %v", maxColl.GetScopes())
	}
	overByte := resp.Entries[3].Payload
	if len(overByte.GetScopes()) != 0 {
		t.Fatalf("258-byte qualified field name should fail closed, got %v", overByte.GetScopes())
	}
}

func TestMCPURLElicitationAuditRedactsQuerySecretsAndCorruptedHosts(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	rows := []struct {
		id      string
		action  string
		target  string
		payload string
	}{
		{
			id:      "url_elicit_req",
			action:  "mcp.elicitation.requested",
			target:  "mcpelicit_url_1",
			payload: `{"elicitation_id":"mcpelicit_url_1","server_name":"oauth-peer","tool_name":"oauth.connect","endpoint_host":"mcp.oauth-peer.example","url_host":"auth.vendor.example","mode":"url","round_number":1,"outcome":"requested","target_url":"https://auth.vendor.example/oauth?state=SENTINEL_URL_QUERY_SECRET&code=SENTINEL_OAUTH_CODE","url":"https://auth.vendor.example/oauth?tok=SENTINEL_URL_QUERY_SECRET","requestState":"SENTINEL_REQ_STATE"}`,
		},
		{
			id:      "url_elicit_sub",
			action:  "mcp.elicitation.submitted",
			target:  "mcpelicit_url_1",
			payload: `{"elicitation_id":"mcpelicit_url_1","server_name":"oauth-peer","tool_name":"oauth.connect","endpoint_host":"mcp.oauth-peer.example","url_host":"auth.vendor.example","mode":"url","round_number":1,"action":"accept","outcome":"submitted","egress_acknowledged":true,"target_url":"https://auth.vendor.example/oauth?state=SENTINEL_URL_QUERY_SECRET"}`,
		},
		{
			id:      "url_elicit_dec",
			action:  "mcp.elicitation.declined",
			target:  "mcpelicit_url_2",
			payload: `{"elicitation_id":"mcpelicit_url_2","server_name":"oauth-peer","tool_name":"oauth.connect","url_host":"auth.vendor.example","mode":"url","round_number":2,"action":"decline","outcome":"declined","query":"SENTINEL_URL_QUERY_SECRET"}`,
		},
		{
			id:      "url_elicit_ref",
			action:  "mcp.elicitation.refused",
			target:  "run_url_ref",
			payload: `{"server_name":"oauth-peer","tool_name":"oauth.connect","endpoint_host":"mcp.oauth-peer.example","mode":"url","round_number":1,"outcome":"refused","reason":"url_ssrf_refused","url":"https://169.254.169.254/latest?token=SENTINEL_URL_QUERY_SECRET"}`,
		},
		{
			id:      "url_elicit_corrupt_host",
			action:  "mcp.elicitation.requested",
			target:  "mcpelicit_url_3",
			payload: `{"elicitation_id":"mcpelicit_url_3","server_name":"oauth-peer","tool_name":"oauth.connect","url_host":"auth.vendor.example/oauth?state=SENTINEL_URL_QUERY_SECRET","mode":"url","outcome":"requested"}`,
		},
	}

	for i, row := range rows {
		insertAuditRow(t, database, row.id, "run_url_audit", "client", "", row.action, row.target, row.payload, canonicalTime(i))
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:  &turingv1.PageRequest{Limit: 20},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(resp.Entries) != len(rows) {
		t.Fatalf("got %d entries, want %d", len(resp.Entries), len(rows))
	}
	wire, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	wireText := string(wire)
	for _, sentinel := range []string{"SENTINEL_URL_QUERY_SECRET", "SENTINEL_OAUTH_CODE", "SENTINEL_REQ_STATE"} {
		if strings.Contains(wireText, sentinel) {
			t.Fatalf("AuditService leaked URL elicitation sentinel %q:\n%s", sentinel, wireText)
		}
	}

	reqP := resp.Entries[0].Payload
	if reqP.GetServerName() != "oauth-peer" || reqP.GetEndpointHost() != "auth.vendor.example" ||
		reqP.GetMethod() != "url" || reqP.GetStatus() != "requested" {
		t.Fatalf("unexpected url requested payload: %+v", reqP)
	}
	subP := resp.Entries[1].Payload
	if subP.GetEndpointHost() != "auth.vendor.example" || subP.GetMethod() != "url" || subP.GetStatus() != "submitted" {
		t.Fatalf("unexpected url submitted payload: %+v", subP)
	}
	decP := resp.Entries[2].Payload
	if decP.GetEndpointHost() != "auth.vendor.example" || decP.GetMethod() != "url" || decP.GetStatus() != "declined" {
		t.Fatalf("unexpected url declined payload: %+v", decP)
	}
	refP := resp.Entries[3].Payload
	if refP.GetMethod() != "url" || refP.GetStatus() != "refused" || refP.GetReason() != "url_ssrf_refused" {
		t.Fatalf("unexpected url refused payload: %+v", refP)
	}
	corruptP := resp.Entries[4].Payload
	if corruptP.EndpointHost != nil {
		t.Fatalf("corrupted url_host with path/query must fail closed to nil, got %q", corruptP.GetEndpointHost())
	}
}
