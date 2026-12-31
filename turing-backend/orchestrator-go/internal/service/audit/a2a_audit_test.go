package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestA2APeerAuditProjectionAllowlistsFieldsAndDropsSecrets(t *testing.T) {
	database := openAuditTestDB(t)
	service := New(repository.New(database))
	rows := []struct {
		id      string
		action  string
		payload string
	}{
		{"a_a2a_reg", "a2a.peer.registered", `{"name":"weather","endpointHost":"weather.example","credential":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_en", "a2a.peer.enabled", `{"name":"weather","endpointHost":"weather.example","token":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_dis", "a2a.peer.disabled", `{"name":"weather","endpointHost":"weather.example","token":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_ref", "a2a.peer.card_refreshed", `{"name":"weather","endpointHost":"weather.example","cardSha256":"abc","credential":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_rot", "a2a.peer.credential_rotated", `{"name":"weather","credentialConfigured":true,"credential":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_clr", "a2a.peer.credential_cleared", `{"name":"weather","credentialConfigured":false,"credential":"SENTINEL_A2A_SECRET"}`},
		{"a_a2a_del", "a2a.peer.deleted", `{"name":"weather","credential":"SENTINEL_A2A_SECRET"}`},
	}
	for i, row := range rows {
		insertAuditRow(t, database, row.id, "", "client", "", row.action, "a2a_1", row.payload, canonicalTime(i))
	}

	resp, err := service.ListAuditEntries(context.Background(), &turingv1.ListAuditEntriesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetEntries()) != len(rows) {
		t.Fatalf("entries = %d, want %d", len(resp.GetEntries()), len(rows))
	}
	byAction := map[string]*turingv1.AuditPayload{}
	for _, entry := range resp.GetEntries() {
		if strings.Contains(entry.String(), "SENTINEL_A2A_SECRET") {
			t.Fatalf("audit entry %s leaked secret sentinel: %s", entry.GetAction(), entry.String())
		}
		byAction[entry.GetAction()] = entry.GetPayload()
	}
	if byAction["a2a.peer.registered"].GetServerName() != "weather" ||
		byAction["a2a.peer.registered"].GetEndpointHost() != "weather.example" {
		t.Fatalf("registered payload = %+v", byAction["a2a.peer.registered"])
	}
	if !byAction["a2a.peer.credential_rotated"].GetTokenConfigured() {
		t.Fatalf("rotated payload = %+v, want token_configured=true", byAction["a2a.peer.credential_rotated"])
	}
	if byAction["a2a.peer.credential_cleared"].GetTokenConfigured() {
		t.Fatalf("cleared payload = %+v, want token_configured=false", byAction["a2a.peer.credential_cleared"])
	}
	if byAction["a2a.peer.deleted"].GetServerName() != "weather" {
		t.Fatalf("deleted payload = %+v", byAction["a2a.peer.deleted"])
	}
}
