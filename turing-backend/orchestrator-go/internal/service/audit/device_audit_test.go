package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestListAuditEntriesProjectsDeviceActionsWithoutLeakingSecrets(t *testing.T) {
	database := openAuditTestDB(t)
	srv := New(repository.New(database))
	ctx := context.Background()

	fp := strings.Repeat("a", 64)
	insertAuditRow(t, database, "dev_pair_1", "", "device", "dev_1", "device.paired", "dev_1",
		`{"deviceId":"dev_1","displayName":"MacBook Air","publicKeyFingerprint":"`+fp+`","scopes":["chat","read"],"pairingCode":"SECRET_CODE","signature":"SECRET_SIG"}`,
		"2026-12-31T01:00:00.000000000Z")
	insertAuditRow(t, database, "dev_tok_1", "", "device", "dev_1", "device.token.issued", "dev_1",
		`{"deviceId":"dev_1","tokenId":"dtok_1","scopes":["chat","read"],"reason":"pairing","accessToken":"SECRET_TOKEN","tokenHash":"SECRET_HASH"}`,
		"2026-12-31T01:00:01.000000000Z")
	insertAuditRow(t, database, "dev_rev_1", "", "client", "", "device.revoked", "dev_1",
		`{"deviceId":"dev_1","displayName":"MacBook Air","reason":"lost","accessToken":"SECRET_TOKEN"}`,
		"2026-12-31T01:00:02.000000000Z")
	insertAuditRow(t, database, "dev_auth_1", "req_dev", "device", "10.0.0.9:44321", "auth.failed", "/turing.v1.ChatService/SendMessage",
		`{"method":"/turing.v1.ChatService/SendMessage","requestId":"req_dev","deviceId":"dev_1","reason":"scope_denied","peer":"10.0.0.9:44321","bearer":"SECRET_BEARER"}`,
		"2026-12-31T01:00:03.000000000Z")

	resp, err := srv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(resp.Entries) != 4 {
		t.Fatalf("entries = %d, want 4", len(resp.Entries))
	}

	raw, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"SECRET_CODE", "SECRET_SIG", "SECRET_TOKEN", "SECRET_HASH", "SECRET_BEARER", "10.0.0.9:44321"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("audit response leaked %q: %s", secret, raw)
		}
	}

	if got := resp.Entries[0].GetPayload(); got.GetDeviceId() != "dev_1" || got.GetDisplayName() != "MacBook Air" || got.GetPublicKeyFingerprint() != fp || len(got.GetScopes()) != 2 {
		t.Fatalf("device.paired payload = %+v", got)
	}
	if got := resp.Entries[1].GetPayload(); got.GetDeviceId() != "dev_1" || got.GetTokenId() != "dtok_1" || got.GetReason() != "pairing" {
		t.Fatalf("device.token.issued payload = %+v", got)
	}
	if got := resp.Entries[2].GetPayload(); got.GetDeviceId() != "dev_1" || got.GetReason() != "lost" {
		t.Fatalf("device.revoked payload = %+v", got)
	}
	if got := resp.Entries[3]; got.ActorId != nil || got.GetPayload().GetDeviceId() != "dev_1" || got.GetPayload().GetReason() != "scope_denied" {
		t.Fatalf("auth.failed entry = %+v", got)
	}
}
