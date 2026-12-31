package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestAGT003TeamDelegationAndHandoffAuditProjections(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	rows := []struct {
		id, correlationID, action, target, payload string
	}{
		{
			id:            "agt3_delegate",
			correlationID: "run_parent_1",
			action:        "team.delegate",
			target:        "dlg_1",
			payload:       `{"serverName":"team","toolName":"team.delegate","displayName":"research","status":"queued","phase":"handoff_pending","requestId":"run_child_1","scopes":["files/files.read","system/system.time"],"task":"SENTINEL_BRIEF_TEXT","context":"SENTINEL_SECRET_CONTEXT"}`,
		},
		{
			id:            "agt3_handoff_ok",
			correlationID: "run_parent_1",
			action:        "team.handoff.completed",
			target:        "dlg_1",
			payload:       `{"serverName":"team","toolName":"team.delegate","displayName":"research","phase":"parent_to_child","status":"ready","requestId":"run_child_1","files":"SENTINEL_FILE_BYTES"}`,
		},
		{
			id:            "agt3_handoff_fail",
			correlationID: "run_parent_1",
			action:        "team.handoff.failed",
			target:        "dlg_2",
			payload:       `{"serverName":"team","toolName":"team.delegate","displayName":"research","phase":"parent_to_child","status":"failed","requestId":"run_child_2","reason":"artifact_copy_failed","rawError":"SENTINEL_INTERNAL_PATH"}`,
		},
	}

	for i, row := range rows {
		createdAt := "2026-12-31T00:00:0" + string(rune('1'+i)) + ".000000000Z"
		if _, err := database.ExecContext(ctx, `
			INSERT INTO audit_logs (id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
			VALUES (?, ?, 'runtime', 'run_parent_1', ?, ?, ?, ?)`,
			row.id, row.correlationID, row.action, row.target, row.payload, createdAt); err != nil {
			t.Fatalf("insert %s: %v", row.id, err)
		}
	}

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Page: &turingv1.PageRequest{Limit: 20},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	wireBytes, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(wireBytes), "SENTINEL_") {
		t.Fatalf("audit projection leaked sentinel payload: %s", wireBytes)
	}
	byID := map[string]*turingv1.AuditEntry{}
	for _, entry := range resp.GetEntries() {
		byID[entry.GetAuditId()] = entry
	}
	del := byID["agt3_delegate"].GetPayload()
	if del.GetServerName() != "team" || del.GetToolName() != "team.delegate" ||
		del.GetDisplayName() != "research" || del.GetPhase() != "handoff_pending" ||
		del.GetRequestId() != "run_child_1" || len(del.GetScopes()) != 2 {
		t.Fatalf("team.delegate projected payload = %+v", del)
	}
	ok := byID["agt3_handoff_ok"].GetPayload()
	if ok.GetPhase() != "parent_to_child" || ok.GetStatus() != "ready" || ok.GetRequestId() != "run_child_1" {
		t.Fatalf("team.handoff.completed projected payload = %+v", ok)
	}
	failed := byID["agt3_handoff_fail"].GetPayload()
	if failed.GetStatus() != "failed" || failed.GetReason() != "artifact_copy_failed" || failed.GetRequestId() != "run_child_2" {
		t.Fatalf("team.handoff.failed projected payload = %+v", failed)
	}
}
