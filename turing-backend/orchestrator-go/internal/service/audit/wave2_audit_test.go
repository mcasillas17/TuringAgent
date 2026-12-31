package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestWave2AuditProjectionsAllowlistSafeFieldsAndDropSecrets(t *testing.T) {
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
		// Inbound MCP OAuth 2.1, egress policy, and MCPP-008 tasks
		{
			id:        "w2_imcp_egress",
			actorType: "client",
			action:    "inbound_mcp.client.egress_policy_updated",
			target:    "mcpcli_2",
			payload:   `{"name":"Remote Host","egressGranted":true,"maxResponseBytes":32768,"bearerToken":"SENTINEL_OAUTH_SECRET"}`,
		},
		{
			id:        "w2_oauth_dcr_rej",
			actorType: "mcp",
			actorID:   "198.51.100.10:50001",
			action:    "inbound_mcp.oauth.dcr_rejected",
			target:    "/oauth/register",
			payload:   `{"reason":"redirect_uri_not_allowlisted","redirectHost":"evil.example","clientSecret":"SENTINEL_OAUTH_SECRET"}`,
		},
		{
			id:        "w2_oauth_reg",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.client_registered",
			target:    "mcpcli_2",
			payload:   `{"name":"Claude Remote","authMode":"oauth_pkce","hostProfile":"anthropic","clientSecret":"SENTINEL_OAUTH_SECRET"}`,
		},
		{
			id:        "w2_oauth_rate",
			actorType: "mcp",
			actorID:   "198.51.100.11:50002",
			action:    "inbound_mcp.oauth.authorize_rate_limited",
			target:    "/oauth/authorize",
			payload:   `{"reason":"rate_limited","browserToken":"SENTINEL_OAUTH_CODE"}`,
		},
		{
			id:        "w2_oauth_auth_req",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.authorize_requested",
			target:    "oauthr_1",
			payload:   `{"clientId":"mcpcli_2","requestedScopes":["memory:read","tasks:submit"],"redirectHost":"claude.ai","codeChallenge":"SENTINEL_PKCE_VERIFIER"}`,
		},
		{
			id:        "w2_oauth_auth_ok",
			actorType: "client",
			action:    "inbound_mcp.oauth.authorize_approved",
			target:    "oauthr_1",
			payload:   `{"clientId":"mcpcli_2","approvedScopes":["memory:read"],"egressGranted":true,"redirectHost":"claude.ai","code":"SENTINEL_OAUTH_CODE"}`,
		},
		{
			id:        "w2_oauth_auth_deny",
			actorType: "client",
			action:    "inbound_mcp.oauth.authorize_denied",
			target:    "oauthr_2",
			payload:   `{"clientId":"mcpcli_2","redirectHost":"claude.ai","state":"SENTINEL_OAUTH_CODE"}`,
		},
		{
			id:        "w2_oauth_tok_issued",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.token_issued",
			target:    "mcpcli_2",
			payload:   `{"clientId":"mcpcli_2","grant":"authorization_code","familyId":"fam_1","scopes":["memory:read"],"accessToken":"SENTINEL_OAUTH_SECRET","refreshToken":"SENTINEL_REFRESH_TOKEN"}`,
		},
		{
			id:        "w2_oauth_tok_ref",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.token_refreshed",
			target:    "mcpcli_2",
			payload:   `{"clientId":"mcpcli_2","grant":"refresh_token","familyId":"fam_1","scopes":["memory:read"],"refreshToken":"SENTINEL_REFRESH_TOKEN"}`,
		},
		{
			id:        "w2_oauth_tok_rej",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.token_rejected",
			target:    "/oauth/token",
			payload:   `{"clientId":"mcpcli_2","grant":"authorization_code","reason":"invalid_code_verifier","codeVerifier":"SENTINEL_PKCE_VERIFIER"}`,
		},
		{
			id:        "w2_oauth_reuse",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.refresh_reuse_detected",
			target:    "mcpcli_2",
			payload:   `{"clientId":"mcpcli_2","grant":"refresh_token","reason":"refresh_reuse_family_revoked","refreshToken":"SENTINEL_REFRESH_TOKEN"}`,
		},
		{
			id:        "w2_oauth_rev",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.oauth.token_revoked",
			target:    "mcpcli_2",
			payload:   `{"clientId":"mcpcli_2","familyId":"fam_1","token":"SENTINEL_OAUTH_SECRET"}`,
		},
		{
			id:        "w2_imcp_task_read",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.task.read",
			target:    "mcptask_1",
			payload:   `{"clientId":"mcpcli_2","status":"completed","result":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_imcp_task_deny",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.task.denied",
			target:    "mcptask_2",
			payload:   `{"clientId":"mcpcli_2","method":"tasks/get","reason":"task_not_found","prompt":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_imcp_task_cxl",
			actorType: "mcp",
			actorID:   "mcpcli_2",
			action:    "inbound_mcp.task.cancelled",
			target:    "run_cxl_1",
			payload:   `{"status":"cancelled","prompt":"SENTINEL_PROMPT_TEXT"}`,
		},
		// Inbound A2A v1.0
		{
			id:        "w2_ia2a_create",
			actorType: "client",
			action:    "inbound_a2a.peer.created",
			target:    "a2ain_1",
			payload:   `{"name":"Peer Runner","scopes":["card:read","tasks:submit"],"bearerToken":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_policy",
			actorType: "client",
			action:    "inbound_a2a.peer.policy_updated",
			target:    "a2ain_1",
			payload:   `{"name":"Peer Runner","scopes":["tasks:read"],"tokenHash":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_rot",
			actorType: "client",
			action:    "inbound_a2a.peer.token_rotated",
			target:    "a2ain_1",
			payload:   `{"name":"Peer Runner","bearerToken":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_rev",
			actorType: "client",
			action:    "inbound_a2a.peer.revoked",
			target:    "a2ain_1",
			payload:   `{"name":"Peer Runner","secret":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_del",
			actorType: "client",
			action:    "inbound_a2a.peer.deleted",
			target:    "a2ain_1",
			payload:   `{"name":"Peer Runner","secret":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_origin",
			actorType: "system",
			actorID:   "198.51.100.12:50003",
			action:    "inbound_a2a.origin.rejected",
			target:    "/message:send",
			payload:   `{"method":"POST","reason":"origin_not_allowed","origin":"https://bad.example","authorization":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_auth",
			actorType: "system",
			actorID:   "198.51.100.13:50004",
			action:    "inbound_a2a.auth.failed",
			target:    "/message:send",
			payload:   `{"method":"POST","reason":"invalid_or_revoked_token","authorization":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_rate",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.rate_limited",
			target:    "/message:send",
			payload:   `{"peerId":"a2ain_1","limit":10,"prompt":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_ia2a_deny",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.denied",
			target:    "/message:send",
			payload:   `{"peerId":"a2ain_1","requiredScope":"tasks:submit","reason":"missing_scope","prompt":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_ia2a_card",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.card.read",
			target:    "a2ain_1",
			payload:   `{"peerId":"a2ain_1","skillCount":2,"secret":"SENTINEL_A2A_TOKEN"}`,
		},
		{
			id:        "w2_ia2a_submit",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.task.submitted",
			target:    "a2atask_1",
			payload:   `{"peerId":"a2ain_1","runId":"run_1","replayed":false,"prompt":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_ia2a_read",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.task.read",
			target:    "a2atask_1",
			payload:   `{"peerId":"a2ain_1","status":"running","output":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_ia2a_cxl",
			actorType: "system",
			actorID:   "a2ain_1",
			action:    "inbound_a2a.task.cancelled",
			target:    "run_a2a_cxl",
			payload:   `{"status":"cancelled","output":"SENTINEL_PROMPT_TEXT"}`,
		},
		// Channels & channel-gateway actor
		{
			id:        "w2_ch_bind",
			actorType: "client",
			action:    "channel.binding.created",
			target:    "chb_1",
			payload:   `{"platform":"slack","displayName":"Owner DM","appToken":"SENTINEL_SLACK_TOKEN","botToken":"SENTINEL_SLACK_TOKEN"}`,
		},
		{
			id:        "w2_ch_rot",
			actorType: "client",
			action:    "channel.binding.tokens_rotated",
			target:    "chb_1",
			payload:   `{"platform":"slack","displayName":"Owner DM","appToken":"SENTINEL_SLACK_TOKEN"}`,
		},
		{
			id:        "w2_ch_rev",
			actorType: "client",
			action:    "channel.binding.revoked",
			target:    "chb_1",
			payload:   `{"platform":"slack","displayName":"Owner DM","botToken":"SENTINEL_SLACK_TOKEN"}`,
		},
		{
			id:        "w2_ch_del",
			actorType: "client",
			action:    "channel.binding.deleted",
			target:    "chb_1",
			payload:   `{"platform":"slack","displayName":"Owner DM","botToken":"SENTINEL_SLACK_TOKEN"}`,
		},
		{
			id:        "w2_ch_in_ok",
			actorType: "channel-gateway",
			actorID:   "chb_1",
			action:    "channel.inbound.accepted",
			target:    "chb_1",
			payload:   `{"platform":"slack","status":"enqueued","messageText":"SENTINEL_DM_PROSE"}`,
		},
		{
			id:        "w2_ch_in_rej",
			actorType: "channel-gateway",
			action:    "channel.inbound.rejected",
			target:    "slack",
			payload:   `{"platform":"slack","reason":"group_channel_forbidden","messageText":"SENTINEL_DM_PROSE"}`,
		},
		{
			id:        "w2_ch_sent",
			actorType: "channel-gateway",
			actorID:   "chb_1",
			action:    "channel.delivery.sent",
			target:    "chd_0",
			payload:   `{"status":"sent","payloadText":"SENTINEL_DM_PROSE"}`,
		},
		{
			id:        "w2_ch_drop",
			actorType: "system",
			actorID:   "chb_1",
			action:    "channel.delivery.dropped",
			target:    "chd_2",
			payload:   `{"status":"dropped","reason":"payload_oversize_refused","payloadText":"SENTINEL_DM_PROSE"}`,
		},
		{
			id:        "w2_ch_gone",
			actorType: "channel-gateway",
			actorID:   "chb_1",
			action:    "channel.delivery.gone",
			target:    "chd_3",
			payload:   `{"status":"gone","reason":"channel_not_found","payloadText":"SENTINEL_DM_PROSE"}`,
		},
		{
			id:        "w2_ch_deliv",
			actorType: "channel-gateway",
			actorID:   "chb_1",
			action:    "channel.delivery.uncertain",
			target:    "chd_1",
			payload:   `{"status":"uncertain","reason":"post_write_network_error","payloadText":"SENTINEL_DM_PROSE"}`,
		},
		// Memory MEM-009 / MEM-010 / MEM-011
		{
			id:        "w2_mem_ext",
			actorType: "runtime",
			action:    "memory.candidate.extracted",
			target:    "memcand_1",
			payload:   `{"kind":"belief","origin":"auto_extract","body":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_exp",
			actorType: "system",
			action:    "memory.candidate.expired",
			target:    "memcand_2",
			payload:   `{"kind":"profile_edit","origin":"auto_extract","body":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_auto",
			actorType: "client",
			action:    "memory.auto_extract.changed",
			target:    "memory",
			payload:   `{"enabled":true,"noteBody":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_sup_rev",
			actorType: "client",
			action:    "memory.note.superseded",
			target:    "note_2",
			payload:   `{"revisionNumber":2,"supersedesNoteId":"note_1","content":"SENTINEL_MEMORY_BODY","reason":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_sup_cand",
			actorType: "client",
			action:    "memory.note.superseded",
			target:    "note_3",
			payload:   `{"revisionNumber":4,"candidateId":"memcand_9","content":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_sup_old",
			actorType: "client",
			action:    "memory.note.superseded",
			target:    "note_1",
			payload:   `{"supersededByNoteId":"note_2","revisionId":"memrev_2","content":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_rev",
			actorType: "client",
			action:    "memory.note.reverted",
			target:    "note_2",
			payload:   `{"revisionNumber":3,"targetRevisionId":"memrev_1","content":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_mem_del",
			actorType: "client",
			action:    "memory.note.deleted",
			target:    "note_2",
			payload:   `{"deleted":true,"content":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_msg_del",
			actorType: "client",
			action:    "message.deleted",
			target:    "sess_1",
			payload:   `{"deletedMessages":2,"deletedCandidates":1,"withdrawnNotes":1,"content":"SENTINEL_PROMPT_TEXT"}`,
		},
		// Deferred MCP operations (MCPP-005 / MCPP-006)
		{
			id:        "w2_mcpop_start",
			actorType: "runtime",
			action:    "mcp.operation.started",
			target:    "mcpop_1",
			payload:   `{"serverName":"vendor","toolName":"vendor.long_job","endpointHost":"mcp.vendor.example","status":"working","taskId":"SENTINEL_REMOTE_TASK_ID","result":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_mcpop_upd",
			actorType: "system",
			action:    "mcp.operation.updated",
			target:    "mcpop_1",
			payload:   `{"serverName":"vendor","toolName":"vendor.long_job","endpointHost":"mcp.vendor.example","status":"working","taskId":"SENTINEL_REMOTE_TASK_ID"}`,
		},
		{
			id:        "w2_mcpop_cxl",
			actorType: "client",
			action:    "mcp.operation.cancel_requested",
			target:    "mcpop_1",
			payload:   `{"serverName":"vendor","toolName":"vendor.long_job","endpointHost":"mcp.vendor.example","status":"cancel_requested","sealedTaskId":"SENTINEL_REMOTE_TASK_ID"}`,
		},
		{
			id:        "w2_mcpop_fin",
			actorType: "system",
			action:    "mcp.operation.finished",
			target:    "mcpop_1",
			payload:   `{"serverName":"vendor","toolName":"vendor.long_job","endpointHost":"mcp.vendor.example","status":"unknown_outcome","errorCode":"deadline_exceeded","taskId":"SENTINEL_REMOTE_TASK_ID"}`,
		},
		// Brokered team.ask (AGT-004) & OPS-002 / OPS-003 / SKL-002
		{
			id:        "w2_team_ask",
			actorType: "runtime",
			actorID:   "del_parent_1",
			action:    "team.ask",
			target:    "del_child_2",
			payload:   `{"serverName":"team","toolName":"team.ask","displayName":"research","status":"queued","task":"SENTINEL_PROMPT_TEXT","context":"SENTINEL_MEMORY_BODY"}`,
		},
		{
			id:        "w2_team_prof",
			actorType: "client",
			action:    "team.profile.saved",
			target:    "dev",
			payload:   `{"profileId":"dev","created":false,"instructions":"SENTINEL_PROMPT_TEXT"}`,
		},
		{
			id:        "w2_skill_stage",
			actorType: "client",
			action:    "skill.import.staged",
			target:    "coding/lint",
			payload:   `{"importId":"skimp_1","skillId":"coding/lint","isNew":true,"body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_skill_install",
			actorType: "client",
			action:    "skill.import.installed",
			target:    "coding/lint",
			payload:   `{"importId":"skimp_1","skillId":"coding/lint","rollbackId":"skrb_1","body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_skill_discard",
			actorType: "client",
			action:    "skill.import.discarded",
			target:    "coding/lint",
			payload:   `{"importId":"skimp_2","skillId":"coding/lint","body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_skill_rb_rm",
			actorType: "client",
			action:    "skill.import.rolled_back",
			target:    "coding/lint",
			payload:   `{"rollbackId":"skrb_1","skillId":"coding/lint","removed":true,"body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_skill_rb_rest",
			actorType: "client",
			action:    "skill.import.rolled_back",
			target:    "coding/lint",
			payload:   `{"rollbackId":"skrb_2","skillId":"coding/lint","removed":false,"body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_skill_save",
			actorType: "client",
			action:    "skill.document.saved",
			target:    "coding/lint",
			payload:   `{"skillId":"coding/lint","rollbackId":"skrb_1","created":true,"body":"SENTINEL_SKILL_SECRET"}`,
		},
		{
			id:        "w2_srv_cfg",
			actorType: "client",
			action:    "server.settings.updated",
			target:    "delegation",
			payload:   `{"group":"delegation","revision":2,"changedFields":["agent_team_enabled","max_delegations_per_run"],"secret":"SENTINEL_OAUTH_SECRET"}`,
		},
	}

	for i, row := range rows {
		insertAuditRow(t, database, row.id, "", row.actorType, row.actorID, row.action, row.target, row.payload, canonicalTime(i))
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:  &turingv1.PageRequest{Limit: 100},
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
		"SENTINEL_OAUTH_SECRET",
		"SENTINEL_OAUTH_CODE",
		"SENTINEL_REFRESH_TOKEN",
		"SENTINEL_PKCE_VERIFIER",
		"SENTINEL_A2A_TOKEN",
		"SENTINEL_SLACK_TOKEN",
		"SENTINEL_DM_PROSE",
		"SENTINEL_MEMORY_BODY",
		"SENTINEL_PROMPT_TEXT",
		"SENTINEL_REMOTE_TASK_ID",
		"SENTINEL_SKILL_SECRET",
		"198.51.100.10:50001",
		"198.51.100.11:50002",
		"198.51.100.12:50003",
		"198.51.100.13:50004",
	} {
		if strings.Contains(string(raw), sentinel) {
			t.Fatalf("audit response leaked %q: %s", sentinel, raw)
		}
	}

	byID := map[string]*turingv1.AuditEntry{}
	for _, entry := range resp.GetEntries() {
		byID[entry.GetAuditId()] = entry
	}

	// Spot-check every Wave 2 family's projected fields and disclosure rules.
	if got := byID["w2_imcp_egress"].GetPayload(); got.GetDisplayName() != "Remote Host" || got.GetStatus() != "egress_granted" {
		t.Fatalf("inbound_mcp.client.egress_policy_updated = %+v", got)
	}
	if got := byID["w2_oauth_dcr_rej"]; got.ActorId != nil ||
		got.GetPayload().GetReason() != "redirect_uri_not_allowlisted" || got.GetPayload().GetEndpointHost() != "evil.example" {
		t.Fatalf("inbound_mcp.oauth.dcr_rejected = %+v", got)
	}
	if got := byID["w2_oauth_reg"].GetPayload(); got.GetDisplayName() != "Claude Remote" ||
		got.GetMethod() != "oauth_pkce" || got.GetProvider() != "anthropic" {
		t.Fatalf("inbound_mcp.oauth.client_registered = %+v", got)
	}
	if got := byID["w2_oauth_rate"]; got.ActorId != nil || got.GetPayload().GetReason() != "rate_limited" {
		t.Fatalf("inbound_mcp.oauth.authorize_rate_limited = %+v", got)
	}
	if got := byID["w2_oauth_auth_req"].GetPayload(); len(got.GetScopes()) != 2 || got.GetEndpointHost() != "claude.ai" {
		t.Fatalf("inbound_mcp.oauth.authorize_requested = %+v", got)
	}
	if got := byID["w2_oauth_auth_ok"].GetPayload(); len(got.GetScopes()) != 1 || got.GetStatus() != "egress_granted" || got.GetEndpointHost() != "claude.ai" {
		t.Fatalf("inbound_mcp.oauth.authorize_approved = %+v", got)
	}
	if got := byID["w2_oauth_auth_deny"].GetPayload(); got.GetEndpointHost() != "claude.ai" {
		t.Fatalf("inbound_mcp.oauth.authorize_denied = %+v", got)
	}
	if got := byID["w2_oauth_tok_issued"].GetPayload(); got.GetMethod() != "authorization_code" || got.GetTokenId() != "fam_1" || len(got.GetScopes()) != 1 {
		t.Fatalf("inbound_mcp.oauth.token_issued = %+v", got)
	}
	if got := byID["w2_oauth_tok_ref"].GetPayload(); got.GetMethod() != "refresh_token" || got.GetTokenId() != "fam_1" {
		t.Fatalf("inbound_mcp.oauth.token_refreshed = %+v", got)
	}
	if got := byID["w2_oauth_tok_rej"].GetPayload(); got.GetMethod() != "authorization_code" || got.GetReason() != "invalid_code_verifier" {
		t.Fatalf("inbound_mcp.oauth.token_rejected = %+v", got)
	}
	if got := byID["w2_oauth_reuse"].GetPayload(); got.GetMethod() != "refresh_token" || got.GetReason() != "refresh_reuse_family_revoked" {
		t.Fatalf("inbound_mcp.oauth.refresh_reuse_detected = %+v", got)
	}
	if got := byID["w2_oauth_rev"].GetPayload(); got.GetTokenId() != "fam_1" {
		t.Fatalf("inbound_mcp.oauth.token_revoked = %+v", got)
	}
	if got := byID["w2_imcp_task_read"].GetPayload(); got.GetStatus() != "completed" {
		t.Fatalf("inbound_mcp.task.read = %+v", got)
	}
	if got := byID["w2_imcp_task_deny"].GetPayload(); got.GetMethod() != "tasks/get" || got.GetReason() != "task_not_found" {
		t.Fatalf("inbound_mcp.task.denied = %+v", got)
	}
	if got := byID["w2_imcp_task_cxl"].GetPayload(); got.GetStatus() != "cancelled" {
		t.Fatalf("inbound_mcp.task.cancelled = %+v", got)
	}
	if got := byID["w2_ia2a_create"].GetPayload(); got.GetDisplayName() != "Peer Runner" || len(got.GetScopes()) != 2 {
		t.Fatalf("inbound_a2a.peer.created = %+v", got)
	}
	if got := byID["w2_ia2a_policy"].GetPayload(); got.GetDisplayName() != "Peer Runner" || len(got.GetScopes()) != 1 || got.GetScopes()[0] != "tasks:read" {
		t.Fatalf("inbound_a2a.peer.policy_updated = %+v", got)
	}
	for _, id := range []string{"w2_ia2a_rot", "w2_ia2a_rev", "w2_ia2a_del"} {
		if got := byID[id].GetPayload(); got.GetDisplayName() != "Peer Runner" {
			t.Fatalf("%s = %+v", id, got)
		}
	}
	if got := byID["w2_ia2a_origin"]; got.ActorId != nil || got.GetPayload().GetMethod() != "POST" || got.GetPayload().GetReason() != "origin_not_allowed" {
		t.Fatalf("inbound_a2a.origin.rejected = %+v", got)
	}
	if got := byID["w2_ia2a_auth"]; got.ActorId != nil || got.GetPayload().GetReason() != "invalid_or_revoked_token" {
		t.Fatalf("inbound_a2a.auth.failed = %+v", got)
	}
	if got := byID["w2_ia2a_rate"].GetPayload(); got.GetStatus() != "rate_limited" {
		t.Fatalf("inbound_a2a.rate_limited = %+v", got)
	}
	if got := byID["w2_ia2a_deny"].GetPayload(); got.GetReason() != "missing_scope" || len(got.GetScopes()) != 1 || got.GetScopes()[0] != "tasks:submit" {
		t.Fatalf("inbound_a2a.denied = %+v", got)
	}
	if got := byID["w2_ia2a_card"].GetPayload(); got.GetStatus() != "ok" {
		t.Fatalf("inbound_a2a.card.read = %+v", got)
	}
	if got := byID["w2_ia2a_submit"].GetPayload(); got.GetStatus() != "submitted" {
		t.Fatalf("inbound_a2a.task.submitted = %+v", got)
	}
	if got := byID["w2_ia2a_read"].GetPayload(); got.GetStatus() != "running" {
		t.Fatalf("inbound_a2a.task.read = %+v", got)
	}
	if got := byID["w2_ia2a_cxl"].GetPayload(); got.GetStatus() != "cancelled" {
		t.Fatalf("inbound_a2a.task.cancelled = %+v", got)
	}
	for _, id := range []string{"w2_ch_bind", "w2_ch_rot", "w2_ch_rev", "w2_ch_del"} {
		if got := byID[id].GetPayload(); got.GetProvider() != "slack" || got.GetDisplayName() != "Owner DM" {
			t.Fatalf("%s = %+v", id, got)
		}
	}
	if got := byID["w2_ch_in_ok"]; got.GetActorType() != "channel-gateway" || got.GetPayload().GetProvider() != "slack" || got.GetPayload().GetStatus() != "enqueued" {
		t.Fatalf("channel.inbound.accepted = %+v", got)
	}
	if got := byID["w2_ch_in_rej"].GetPayload(); got.GetProvider() != "slack" || got.GetReason() != "group_channel_forbidden" {
		t.Fatalf("channel.inbound.rejected = %+v", got)
	}
	if got := byID["w2_ch_sent"].GetPayload(); got.GetStatus() != "sent" {
		t.Fatalf("channel.delivery.sent = %+v", got)
	}
	if got := byID["w2_ch_drop"].GetPayload(); got.GetStatus() != "dropped" || got.GetReason() != "payload_oversize_refused" {
		t.Fatalf("channel.delivery.dropped = %+v", got)
	}
	if got := byID["w2_ch_gone"].GetPayload(); got.GetStatus() != "gone" || got.GetReason() != "channel_not_found" {
		t.Fatalf("channel.delivery.gone = %+v", got)
	}
	if got := byID["w2_ch_deliv"].GetPayload(); got.GetStatus() != "uncertain" || got.GetReason() != "post_write_network_error" {
		t.Fatalf("channel.delivery.uncertain = %+v", got)
	}
	if got := byID["w2_mem_ext"].GetPayload(); got.GetPhase() != "belief" || got.GetStatus() != "auto_extract" {
		t.Fatalf("memory.candidate.extracted = %+v", got)
	}
	if got := byID["w2_mem_exp"].GetPayload(); got.GetPhase() != "profile_edit" || got.GetStatus() != "auto_extract" {
		t.Fatalf("memory.candidate.expired = %+v", got)
	}
	if got := byID["w2_mem_auto"].GetPayload(); got.GetStatus() != "enabled" {
		t.Fatalf("memory.auto_extract.changed = %+v", got)
	}
	if got := byID["w2_mem_sup_rev"].GetPayload(); got.GetPhase() != "v2" || got.GetStatus() != "superseded" || got.GetRequestId() != "note_1" {
		t.Fatalf("memory.note.superseded (revised) = %+v", got)
	}
	if got := byID["w2_mem_sup_cand"].GetPayload(); got.GetPhase() != "v4" || got.GetStatus() != "superseded" || got.GetRequestId() != "memcand_9" {
		t.Fatalf("memory.note.superseded (candidateId fallback) = %+v", got)
	}
	if got := byID["w2_mem_sup_old"].GetPayload(); got.GetPhase() != "replaced" || got.GetStatus() != "superseded" || got.GetRequestId() != "memrev_2" {
		t.Fatalf("memory.note.superseded (replaced) = %+v", got)
	}
	if got := byID["w2_mem_rev"].GetPayload(); got.GetPhase() != "v3" || got.GetStatus() != "reverted" || got.GetRequestId() != "memrev_1" {
		t.Fatalf("memory.note.reverted = %+v", got)
	}
	if got := byID["w2_mem_del"].GetPayload(); got.GetStatus() != "deleted" {
		t.Fatalf("memory.note.deleted = %+v", got)
	}
	if got := byID["w2_msg_del"].GetPayload(); got.GetDeletedMessages() != 2 {
		t.Fatalf("message.deleted = %+v", got)
	}
	if got := byID["w2_mcpop_start"].GetPayload(); got.GetServerName() != "vendor" || got.GetToolName() != "vendor.long_job" ||
		got.GetEndpointHost() != "mcp.vendor.example" || got.GetStatus() != "working" {
		t.Fatalf("mcp.operation.started = %+v", got)
	}
	if got := byID["w2_mcpop_upd"].GetPayload(); got.GetServerName() != "vendor" || got.GetToolName() != "vendor.long_job" ||
		got.GetEndpointHost() != "mcp.vendor.example" || got.GetStatus() != "working" {
		t.Fatalf("mcp.operation.updated = %+v", got)
	}
	if got := byID["w2_mcpop_cxl"].GetPayload(); got.GetStatus() != "cancel_requested" {
		t.Fatalf("mcp.operation.cancel_requested = %+v", got)
	}
	if got := byID["w2_mcpop_fin"].GetPayload(); got.GetStatus() != "unknown_outcome" || got.GetErrorCode() != "deadline_exceeded" {
		t.Fatalf("mcp.operation.finished = %+v", got)
	}
	if got := byID["w2_team_ask"].GetPayload(); got.GetServerName() != "team" || got.GetToolName() != "team.ask" ||
		got.GetDisplayName() != "research" || got.GetStatus() != "queued" {
		t.Fatalf("team.ask = %+v", got)
	}
	if got := byID["w2_team_prof"].GetPayload(); got.GetDisplayName() != "dev" || got.GetStatus() != "updated" {
		t.Fatalf("team.profile.saved = %+v", got)
	}
	if got := byID["w2_skill_stage"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skimp_1" || got.GetStatus() != "new" {
		t.Fatalf("skill.import.staged = %+v", got)
	}
	if got := byID["w2_skill_install"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skimp_1" {
		t.Fatalf("skill.import.installed = %+v", got)
	}
	if got := byID["w2_skill_discard"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skimp_2" {
		t.Fatalf("skill.import.discarded = %+v", got)
	}
	if got := byID["w2_skill_rb_rm"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skrb_1" || got.GetStatus() != "removed" {
		t.Fatalf("skill.import.rolled_back (removed) = %+v", got)
	}
	if got := byID["w2_skill_rb_rest"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skrb_2" || got.GetStatus() != "restored" {
		t.Fatalf("skill.import.rolled_back (restored) = %+v", got)
	}
	if got := byID["w2_skill_save"].GetPayload(); got.GetDisplayName() != "coding/lint" || got.GetRequestId() != "skrb_1" || got.GetStatus() != "created" {
		t.Fatalf("skill.document.saved = %+v", got)
	}
	if got := byID["w2_srv_cfg"].GetPayload(); got.GetPhase() != "delegation" || len(got.GetScopes()) != 2 {
		t.Fatalf("server.settings.updated = %+v", got)
	}
}
