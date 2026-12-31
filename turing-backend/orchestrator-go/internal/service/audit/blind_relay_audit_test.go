package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
)

func TestBlindRelayAuditActionsAllowlistAndRedactSecrets(t *testing.T) {
	service, _ := newAuditServer(t)
	ctx := context.Background()

	sentinel := "SECRET_PLAINTEXT_SENTINEL_NEVER_LEAK"
	rows := []struct {
		action  string
		target  string
		payload map[string]any
	}{
		{
			action: "blind_relay.connected",
			target: "hub-home",
			payload: map[string]any{
				"endpointHost": "relay.example.com",
				"status":       "connected",
				"plaintext":    sentinel,
			},
		},
		{
			action: "blind_relay.outage",
			target: "hub-home",
			payload: map[string]any{
				"endpointHost": "relay.example.com",
				"status":       "outage",
				"reason":       "transport_error",
				"rawError":     sentinel,
			},
		},
		{
			action: "blind_relay.envelope.rejected",
			target: "edge-1",
			payload: map[string]any{
				"method":     "mcp",
				"status":     "rejected",
				"reason":     "route_not_allowed",
				"ciphertext": sentinel,
				"headers":    sentinel,
			},
		},
		{
			action: "blind_relay.peer.revoked",
			target: "edge-1",
			payload: map[string]any{
				"status": "revoked",
				"reason": "actor_revoked",
				"token":  sentinel,
			},
		},
	}

	for _, r := range rows {
		if err := service.Record(ctx, "", "system", "", r.action, r.target, r.payload); err != nil {
			t.Fatalf("Record(%s): %v", r.action, err)
		}
	}

	resp := listEntries(t, service, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
	})
	if len(resp.Entries) != len(rows) {
		t.Fatalf("entries = %d, want %d", len(resp.Entries), len(rows))
	}

	byAction := map[string]*turingv1.AuditEntry{}
	for _, e := range resp.Entries {
		byAction[e.GetAction()] = e
		if strings.Contains(e.String(), sentinel) {
			t.Fatalf("audit entry %s leaked unallowlisted sentinel: %s", e.GetAction(), e.String())
		}
	}

	conn := byAction["blind_relay.connected"].GetPayload()
	if conn.GetEndpointHost() != "relay.example.com" || conn.GetStatus() != "connected" {
		t.Fatalf("blind_relay.connected payload = %+v", conn)
	}
	outage := byAction["blind_relay.outage"].GetPayload()
	if outage.GetEndpointHost() != "relay.example.com" || outage.GetStatus() != "outage" || outage.GetReason() != "transport_error" {
		t.Fatalf("blind_relay.outage payload = %+v", outage)
	}
	rej := byAction["blind_relay.envelope.rejected"].GetPayload()
	if rej.GetMethod() != "mcp" || rej.GetStatus() != "rejected" || rej.GetReason() != "route_not_allowed" {
		t.Fatalf("blind_relay.envelope.rejected payload = %+v", rej)
	}
	rev := byAction["blind_relay.peer.revoked"].GetPayload()
	if rev.GetStatus() != "revoked" || rev.GetReason() != "actor_revoked" {
		t.Fatalf("blind_relay.peer.revoked payload = %+v", rev)
	}
}
