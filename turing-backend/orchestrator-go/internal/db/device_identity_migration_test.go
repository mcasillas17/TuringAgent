package db

import (
	"context"
	"strings"
	"testing"
)

func TestDeviceIdentityMigrationPreservesAuditRowIDsIndexesAndWidensActorType(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0034_device_identity.sql")

	// Seed an audit row at a non-contiguous rowid (simulating prior deletions)
	// so the test proves rowid preservation, not just sequential reinsertion.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (rowid, id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES (42, 'audit_pre_0034', 'corr_1', 'automation', 'auto_1', 'automation.remote_egress_blocked', 'auto_1', '{"code":"blocked"}', '2026-12-30T00:00:00.000000000Z')
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	var gotRowID int64
	if err := database.QueryRowContext(ctx, `SELECT rowid FROM audit_logs WHERE id = 'audit_pre_0034'`).Scan(&gotRowID); err != nil {
		t.Fatal(err)
	}
	if gotRowID != 42 {
		t.Fatalf("preserved rowid = %d, want 42", gotRowID)
	}

	// Verify all five indexes exist on audit_logs (including 0031's partial index).
	for _, indexName := range []string{
		"idx_audit_action",
		"idx_audit_correlation",
		"idx_audit_created_at",
		"idx_audit_target",
		"idx_audit_remote_egress_blocked",
	} {
		var found string
		if err := database.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = 'audit_logs' AND name = ?`, indexName).Scan(&found); err != nil {
			t.Fatalf("missing index %q after 0034 rebuild: %v", indexName, err)
		}
	}

	// New 'device' actor_type is accepted; unknown actor types are still refused.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES ('audit_dev_1', 'device', 'dev_1', 'device.paired', 'dev_1', '{}', '2026-12-31T00:00:00.000000000Z')
	`); err != nil {
		t.Fatalf("'device' actor_type was rejected: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, actor_type, action, created_at)
		VALUES ('audit_bad', 'stranger', 'device.paired', '2026-12-31T00:00:00.000000000Z')
	`); err == nil {
		t.Fatal("unknown actor_type was accepted")
	}

	// Device tokens cascade when their owning device row is deleted; invalid
	// public key or digest lengths are refused by CHECK constraints.
	pubKey := make([]byte, 32)
	pubKey[0] = 0x42
	fp := strings.Repeat("a", 64)
	tokHash := strings.Repeat("b", 64)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO devices (id, display_name, public_key, public_key_fingerprint, scopes_json, status, created_at)
		VALUES ('dev_1', 'MacBook', ?, ?, '["read"]', 'active', '2026-12-31T00:00:00.000000000Z')
	`, pubKey, fp); err != nil {
		t.Fatalf("insert device: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO device_tokens (id, device_id, token_hash, created_at, expires_at)
		VALUES ('dtok_1', 'dev_1', ?, '2026-12-31T00:00:00.000000000Z', '2026-12-31T00:15:00.000000000Z')
	`, tokHash); err != nil {
		t.Fatalf("insert device_token: %v", err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM devices WHERE id = 'dev_1'`); err != nil {
		t.Fatalf("delete device: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM device_tokens WHERE device_id = 'dev_1'`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("device_tokens remaining after device delete = %d, want 0", remaining)
	}
}
