package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestWave6VoiceAttachmentsRemindersXToolsRetentionDatabaseAndOAuthAuditProjections(t *testing.T) {
	ctx := context.Background()
	database := openAuditTestDB(t)
	srv := New(repository.New(database))

	const sentinel = "SENTINEL_WAVE6_SECRET_OR_CONTENT_9911"

	rows := []struct {
		id        string
		actorType string
		action    string
		target    string
		payload   string
	}{
		// Local voice (STT/TTS) — never leak transcript, prompts, or audio bytes.
		{
			id:        "w6_voice_stt_staged",
			actorType: "client",
			action:    "voice.transcribed",
			target:    "sess_voice_1",
			payload:   `{"mimeType":"audio/wav","sizeBytes":4096,"latencyMs":312,"staged":true,"transcript":"` + sentinel + `","audio":"` + sentinel + `","prompt":"` + sentinel + `"}`,
		},
		{
			id:        "w6_voice_stt_inline",
			actorType: "client",
			action:    "voice.transcribed",
			target:    "sess_voice_2",
			payload:   `{"mimeType":"audio/ogg","sizeBytes":2048,"latencyMs":145,"staged":false,"transcript":"` + sentinel + `"}`,
		},
		{
			id:        "w6_voice_tts",
			actorType: "client",
			action:    "voice.synthesized",
			target:    "sess_voice_1",
			payload:   `{"mimeType":"audio/mpeg","sizeBytes":8192,"latencyMs":220,"text":"` + sentinel + `","audio":"` + sentinel + `","prompt":"` + sentinel + `"}`,
		},
		// Attachments — never leak filenames, transcripts, storage paths, or bytes.
		{
			id:        "w6_att_up",
			actorType: "client",
			action:    "attachment.uploaded",
			target:    "att_1",
			payload:   `{"kind":"image","mimeType":"image/png","sizeBytes":1024,"retention":"session","metadataStripped":true,"displayName":"` + sentinel + `","content":"` + sentinel + `"}`,
		},
		{
			id:        "w6_att_del",
			actorType: "client",
			action:    "attachment.deleted",
			target:    "att_1",
			payload:   `{"kind":"audio","transcript":"` + sentinel + `"}`,
		},
		{
			id:        "w6_att_exp",
			actorType: "system",
			action:    "attachment.expired",
			target:    "att_2",
			payload:   `{"kind":"audio","retention":"ephemeral","storageRelPath":"` + sentinel + `"}`,
		},
		{
			id:        "w6_att_fail",
			actorType: "system",
			action:    "attachment.cleanup.failed",
			target:    "att_3",
			payload:   `{"state":"delete_failed","errorCode":"attachment_artifact_cleanup_failed","path":"` + sentinel + `"}`,
		},
		// Reminders — never leak title or body prose.
		{
			id:        "w6_rem_create",
			actorType: "client",
			action:    "reminder.created",
			target:    "rem_1",
			payload:   `{"timezone":"America/Los_Angeles","hasChannelTarget":true,"hasAutomationLink":false,"stateVersion":1,"title":"` + sentinel + `","body":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_create_inapp",
			actorType: "client",
			action:    "reminder.created",
			target:    "rem_inapp",
			payload:   `{"timezone":"UTC","hasChannelTarget":false,"hasAutomationLink":false,"stateVersion":1,"title":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_update",
			actorType: "client",
			action:    "reminder.updated",
			target:    "rem_1",
			payload:   `{"timezone":"UTC","stateVersion":2,"title":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_snooze",
			actorType: "client",
			action:    "reminder.snoozed",
			target:    "rem_1",
			payload:   `{"stateVersion":3,"body":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_complete",
			actorType: "client",
			action:    "reminder.completed",
			target:    "rem_1",
			payload:   `{"stateVersion":4,"title":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_cancel",
			actorType: "client",
			action:    "reminder.cancelled",
			target:    "rem_2",
			payload:   `{"stateVersion":2,"title":"` + sentinel + `"}`,
		},
		{
			id:        "w6_rem_delete",
			actorType: "client",
			action:    "reminder.deleted",
			target:    "rem_2",
			payload:   `{"title":"` + sentinel + `"}`,
		},
		// Integration OAuth clients, credential rotation & connector source deletion.
		{
			id:        "w6_oauth_reg",
			actorType: "client",
			action:    "integration.oauth_client.registered",
			target:    "oauthcli_1",
			payload:   `{"provider":"google_workspace","displayName":"Personal Google","clientSecret":"` + sentinel + `"}`,
		},
		{
			id:        "w6_oauth_rev",
			actorType: "client",
			action:    "integration.oauth_client.revoked",
			target:    "oauthcli_1",
			payload:   `{"provider":"google_workspace","displayName":"Personal Google","clientSecret":"` + sentinel + `"}`,
		},
		{
			id:        "w6_oauth_del",
			actorType: "client",
			action:    "integration.oauth_client.deleted",
			target:    "oauthcli_1",
			payload:   `{"provider":"google_workspace","displayName":"Personal Google","clientSecret":"` + sentinel + `"}`,
		},
		{
			id:        "w6_oauth_start",
			actorType: "client",
			action:    "integration.oauth.auth_started",
			target:    "oauthsess_1",
			payload:   `{"registrationId":"oauthcli_1","provider":"microsoft_365","requiresReconsent":true,"state":"` + sentinel + `","codeVerifier":"` + sentinel + `"}`,
		},
		{
			id:        "w6_oauth_start_initial",
			actorType: "client",
			action:    "integration.oauth.auth_started",
			target:    "oauthsess_2",
			payload:   `{"registrationId":"oauthcli_2","provider":"google_workspace","requiresReconsent":false,"state":"` + sentinel + `"}`,
		},
		{
			id:        "w6_oauth_auth",
			actorType: "client",
			action:    "integration.oauth.authorized",
			target:    "conn_1",
			payload:   `{"provider":"microsoft_365","displayName":"Work Outlook","accessToken":"` + sentinel + `","refreshToken":"` + sentinel + `"}`,
		},
		{
			id:        "w6_cred_rot",
			actorType: "client",
			action:    "integration.credential.rotated",
			target:    "conn_1",
			payload:   `{"provider":"microsoft_365","displayName":"Work Outlook","refreshToken":"` + sentinel + `"}`,
		},
		{
			id:        "w6_conn_src_del",
			actorType: "client",
			action:    "connector.source_deleted",
			target:    "conn_1",
			payload:   `{"itemsMarkedDeleted":3,"candidatesRemoved":1,"notesWithdrawn":1,"secret":"` + sentinel + `"}`,
		},
		// Local memory imports — never leak source identity or imported prose.
		{
			id:        "w6_imp_commit",
			actorType: "client",
			action:    "local_import.committed",
			target:    "imp_1",
			payload:   `{"format":"markdown","payloadSha256":"abc123","itemCount":5,"sourceIdentity":"` + sentinel + `","body":"` + sentinel + `"}`,
		},
		{
			id:        "w6_imp_promote",
			actorType: "client",
			action:    "local_import.item_promoted",
			target:    "impitem_1",
			payload:   `{"importId":"imp_1","itemId":"impitem_1","noteId":"note_1","title":"` + sentinel + `"}`,
		},
		{
			id:        "w6_imp_rb",
			actorType: "client",
			action:    "local_import.rolled_back",
			target:    "imp_1",
			payload:   `{"inboxFilesRemoved":2,"beliefsRemoved":1,"body":"` + sentinel + `"}`,
		},
		// XTools, Retention, and Database Security — verify sentinel redaction too.
		{
			id:        "w6_xtool_prop",
			actorType: "runtime",
			action:    "xtool.candidate.proposed",
			target:    "xt_1",
			payload:   `{"toolName":"xtools.csv_sum","runtime":"python3","status":"pending_review","sourceCode":"` + sentinel + `","declaredEnv":["SECRET=` + sentinel + `"]}`,
		},
		{
			id:        "w6_xtool_exec",
			actorType: "runtime",
			action:    "xtool.executed",
			target:    "xt_1",
			payload:   `{"toolName":"xtools.csv_sum","runtime":"python3","outcome":"succeeded","durationMs":88,"stdout":"` + sentinel + `","stderr":"` + sentinel + `","args":"` + sentinel + `"}`,
		},
		{
			id:        "w6_ret_sweep",
			actorType: "system",
			action:    "retention.sweep.completed",
			target:    "retention",
			payload:   `{"status":"completed","reason":"events=4 audit=1 tool_results=0 rejected_candidates=0 channel_envelopes=0 trash=0","durationMs":19,"content":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_mig",
			actorType: "client",
			action:    "database.encryption.migrated",
			target:    "encrypt",
			payload:   `{"phase":"encrypt","status":"completed","reason":"tables=12 rows=40","dek":"` + sentinel + `","kek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_rb",
			actorType: "client",
			action:    "database.encryption.rolled_back",
			target:    "rollback",
			payload:   `{"phase":"rollback","status":"completed","reason":"tables=12 rows=40","dek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_rot",
			actorType: "client",
			action:    "database.key.rotated",
			target:    "dek",
			payload:   `{"phase":"dek","status":"completed","reason":"tables=12 rows=40","kek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_leg",
			actorType: "client",
			action:    "database.legacy_skill_recovery.dropped",
			target:    "cleanup",
			payload:   `{"phase":"cleanup","status":"completed","reason":"rows=2 backup=bkp_1","passphrase":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_kl",
			actorType: "client",
			action:    "database.key_loss.recovered",
			target:    "ARCHIVE_AND_RESET",
			payload:   `{"phase":"ARCHIVE_AND_RESET","status":"completed","reason":"archived unreadable database aside","dek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_ret",
			actorType: "client",
			action:    "database.retired",
			target:    "retire",
			payload:   `{"phase":"retire","status":"retired","reason":"managed_artifacts=3","dek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_bkp",
			actorType: "client",
			action:    "database.backup.created",
			target:    "bkp_20270101",
			payload:   `{"phase":"bkp_20270101","status":"completed","reason":"encrypted=true","dek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_pred",
			actorType: "client",
			action:    "database.predecessor.destroyed",
			target:    "predecessor",
			payload:   `{"phase":"predecessor","status":"completed","reason":"removed=2","dek":"` + sentinel + `"}`,
		},
		{
			id:        "w6_db_auto_blk",
			actorType: "system",
			action:    "automation.blocked.database_locked",
			target:    "auto_1",
			payload:   `{"status":"blocked","reason":"automation_blocked_database_locked","prompt":"` + sentinel + `"}`,
		},
	}

	for i, r := range rows {
		insertAuditRow(t, database, r.id, "corr_"+r.id, r.actorType, "", r.action, r.target, r.payload, canonicalTime(i))
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	wireBytes, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatalf("protojson.Marshal: %v", err)
	}
	if strings.Contains(string(wireBytes), sentinel) {
		t.Fatalf("audit response leaked sentinel: %s", string(wireBytes))
	}

	byID := make(map[string]*turingv1.AuditEntry, len(resp.GetEntries()))
	for _, entry := range resp.GetEntries() {
		byID[entry.GetAuditId()] = entry
	}

	if got := byID["w6_voice_stt_staged"].GetPayload(); got.GetMethod() != "audio/wav" || got.GetDurationMs() != 312 || got.GetStatus() != "staged" {
		t.Fatalf("voice.transcribed (staged) = %+v", got)
	}
	if got := byID["w6_voice_stt_inline"].GetPayload(); got.GetMethod() != "audio/ogg" || got.GetDurationMs() != 145 || got.GetStatus() != "inline" {
		t.Fatalf("voice.transcribed (inline) = %+v", got)
	}
	if got := byID["w6_voice_tts"].GetPayload(); got.GetMethod() != "audio/mpeg" || got.GetDurationMs() != 220 {
		t.Fatalf("voice.synthesized = %+v", got)
	}
	if got := byID["w6_att_up"].GetPayload(); got.GetPhase() != "image" || got.GetMethod() != "image/png" || got.GetStatus() != "session" {
		t.Fatalf("attachment.uploaded = %+v", got)
	}
	if got := byID["w6_att_del"].GetPayload(); got.GetPhase() != "audio" {
		t.Fatalf("attachment.deleted = %+v", got)
	}
	if got := byID["w6_att_exp"].GetPayload(); got.GetPhase() != "audio" || got.GetStatus() != "ephemeral" {
		t.Fatalf("attachment.expired = %+v", got)
	}
	if got := byID["w6_att_fail"].GetPayload(); got.GetStatus() != "delete_failed" || got.GetErrorCode() != "attachment_artifact_cleanup_failed" {
		t.Fatalf("attachment.cleanup.failed = %+v", got)
	}
	if got := byID["w6_rem_create"].GetPayload(); got.GetPhase() != "America/Los_Angeles" || got.GetStatus() != "channel_targeted" {
		t.Fatalf("reminder.created = %+v", got)
	}
	if got := byID["w6_rem_create_inapp"].GetPayload(); got.GetPhase() != "UTC" || got.GetStatus() != "in_app_only" {
		t.Fatalf("reminder.created (in_app_only) = %+v", got)
	}
	if got := byID["w6_rem_update"].GetPayload(); got.GetPhase() != "UTC" {
		t.Fatalf("reminder.updated = %+v", got)
	}
	if got := byID["w6_rem_snooze"].GetPayload(); got.GetStatus() != "snoozed" {
		t.Fatalf("reminder.snoozed = %+v", got)
	}
	if got := byID["w6_rem_complete"].GetPayload(); got.GetStatus() != "completed" {
		t.Fatalf("reminder.completed = %+v", got)
	}
	if got := byID["w6_rem_cancel"].GetPayload(); got.GetStatus() != "cancelled" {
		t.Fatalf("reminder.cancelled = %+v", got)
	}
	if got := byID["w6_rem_delete"].GetPayload(); got.GetState() != turingv1.AuditPayloadState_AUDIT_PAYLOAD_STATE_PRESENT || got.Status != nil || got.Phase != nil {
		t.Fatalf("reminder.deleted should be metadata-only: %+v", got)
	}
	for _, id := range []string{"w6_oauth_reg", "w6_oauth_rev", "w6_oauth_del"} {
		if got := byID[id].GetPayload(); got.GetProvider() != "google_workspace" || got.GetDisplayName() != "Personal Google" {
			t.Fatalf("%s = %+v", id, got)
		}
	}
	if got := byID["w6_oauth_start"].GetPayload(); got.GetProvider() != "microsoft_365" || got.GetRequestId() != "oauthcli_1" || got.GetStatus() != "reconsent_required" {
		t.Fatalf("integration.oauth.auth_started = %+v", got)
	}
	if got := byID["w6_oauth_start_initial"].GetPayload(); got.GetProvider() != "google_workspace" || got.GetRequestId() != "oauthcli_2" || got.GetStatus() != "initial_consent" {
		t.Fatalf("integration.oauth.auth_started (initial) = %+v", got)
	}
	if got := byID["w6_oauth_auth"].GetPayload(); got.GetProvider() != "microsoft_365" || got.GetDisplayName() != "Work Outlook" {
		t.Fatalf("integration.oauth.authorized = %+v", got)
	}
	if got := byID["w6_cred_rot"].GetPayload(); got.GetProvider() != "microsoft_365" || got.GetDisplayName() != "Work Outlook" {
		t.Fatalf("integration.credential.rotated = %+v", got)
	}
	if got := byID["w6_conn_src_del"].GetPayload(); got.GetState() != turingv1.AuditPayloadState_AUDIT_PAYLOAD_STATE_PRESENT || got.Status != nil {
		t.Fatalf("connector.source_deleted should be metadata-only: %+v", got)
	}
	if got := byID["w6_imp_commit"].GetPayload(); got.GetMethod() != "markdown" {
		t.Fatalf("local_import.committed = %+v", got)
	}
	if got := byID["w6_imp_promote"].GetPayload(); got.GetRequestId() != "imp_1" {
		t.Fatalf("local_import.item_promoted = %+v", got)
	}
	if got := byID["w6_imp_rb"].GetPayload(); got.GetStatus() != "rolled_back" {
		t.Fatalf("local_import.rolled_back = %+v", got)
	}
	if got := byID["w6_xtool_prop"].GetPayload(); got.GetToolName() != "xtools.csv_sum" || got.GetProvider() != "python3" || got.GetStatus() != "pending_review" {
		t.Fatalf("xtool.candidate.proposed = %+v", got)
	}
	if got := byID["w6_xtool_exec"].GetPayload(); got.GetToolName() != "xtools.csv_sum" || got.GetProvider() != "python3" || got.GetStatus() != "succeeded" || got.GetDurationMs() != 88 {
		t.Fatalf("xtool.executed = %+v", got)
	}
	if got := byID["w6_ret_sweep"].GetPayload(); got.GetStatus() != "completed" || got.GetDurationMs() != 19 || !strings.Contains(got.GetReason(), "events=4") {
		t.Fatalf("retention.sweep.completed = %+v", got)
	}
	dbChecks := map[string]struct{ phase, status, reason string }{
		"w6_db_mig":  {"encrypt", "completed", "tables=12 rows=40"},
		"w6_db_rb":   {"rollback", "completed", "tables=12 rows=40"},
		"w6_db_rot":  {"dek", "completed", "tables=12 rows=40"},
		"w6_db_leg":  {"cleanup", "completed", "rows=2 backup=bkp_1"},
		"w6_db_kl":   {"ARCHIVE_AND_RESET", "completed", "archived unreadable database aside"},
		"w6_db_ret":  {"retire", "retired", "managed_artifacts=3"},
		"w6_db_bkp":  {"bkp_20270101", "completed", "encrypted=true"},
		"w6_db_pred": {"predecessor", "completed", "removed=2"},
	}
	for id, want := range dbChecks {
		if got := byID[id].GetPayload(); got.GetPhase() != want.phase || got.GetStatus() != want.status || got.GetReason() != want.reason {
			t.Fatalf("%s = %+v, want %+v", id, got, want)
		}
	}
	if got := byID["w6_db_auto_blk"].GetPayload(); got.GetStatus() != "blocked" || got.GetReason() != "automation_blocked_database_locked" {
		t.Fatalf("automation.blocked.database_locked = %+v", got)
	}
}
