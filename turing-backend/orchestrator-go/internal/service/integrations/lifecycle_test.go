package integrations

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestSharedConnectorLifecycleRevokeStopsSyncAndSourceDeletionPropagates(t *testing.T) {
	server, database, ctx := newIntegrationServer(t)
	vault := newImportVault(t)
	server.repo.SetMemoryVault(vault)

	// 1. Connect an account and confirm unified CON-004 lifecycle metadata.
	conn, err := server.ConnectAccount(ctx, githubRequestFixture())
	if err != nil {
		t.Fatalf("ConnectAccount: %v", err)
	}
	lc, err := server.GetConnectorLifecycle(ctx, &turingv1.GetConnectorLifecycleRequest{
		ConnectionId: conn.GetConnectionId(),
	})
	if err != nil {
		t.Fatalf("GetConnectorLifecycle: %v", err)
	}
	if lc.GetTrustClass() != repository.ConnectorTrustClassUntrusted ||
		lc.GetSyncState() != turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_IDLE ||
		lc.GetSyncGeneration() != 1 || lc.GetProviderRevokeLimit() == "" {
		t.Fatalf("unexpected initial connector lifecycle: %+v", lc)
	}

	// 2. Generation-fenced sync tracks untrusted external items (with optional
	//    staged inbox candidate and derived belief provenance), never self-promoting.
	cursor, gen, err := server.repo.BeginConnectorSync(ctx, conn.GetConnectionId())
	if err != nil || cursor != "" || gen != 1 {
		t.Fatalf("BeginConnectorSync = (%q, %d, %v)", cursor, gen, err)
	}
	stagedNote, err := vault.CreateImportInboxNote(ctx, memoryfiles.CreateImportInboxNoteRequest{
		Source:         "connector",
		SourceID:       conn.GetConnectionId(),
		SourceIdentity: conn.GetDisplayName(),
		Title:          "External issue #42",
		Body:           "Untrusted connector excerpt.",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Seed a user-promoted belief referencing another external item to verify
	// source-deletion propagation withdraws it cleanly.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES ('note_from_connector', 'beliefs/note_from_connector.md', 'Promoted claim', 'hash123', 'managed', 'local_only', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	nextGen, err := server.repo.CommitConnectorSyncCursor(ctx, conn.GetConnectionId(), gen, "cursor-page-2", []repository.ConnectorSourceItem{
		{
			ExternalItemID:   "issue:42",
			ContentHash:      "sha256:aaa",
			InboxPath:        stagedNote.RelPath,
			InboxContentHash: stagedNote.ContentHash,
		},
		{
			ExternalItemID: "issue:99",
			ContentHash:    "sha256:bbb",
			NoteID:         "note_from_connector",
		},
	})
	if err != nil || nextGen != 2 {
		t.Fatalf("CommitConnectorSyncCursor = (%d, %v)", nextGen, err)
	}

	// Verify DB rejects any attempt to set trust_class != 'untrusted'.
	if _, err := database.ExecContext(ctx, `
		UPDATE connector_lifecycles SET trust_class = 'trusted' WHERE connection_id = ?
	`, conn.GetConnectionId()); err == nil {
		t.Fatal("DB allowed trust_class != 'untrusted'")
	}

	// 3. PropagateConnectorSourceDeletion removes staged inbox candidate, withdraws derived belief,
	//    AND advances sync_generation so an in-flight sync cannot resurrect deleted items!
	_, preDeleteGen, err := server.repo.BeginConnectorSync(ctx, conn.GetConnectionId())
	if err != nil {
		t.Fatalf("BeginConnectorSync before source delete: %v", err)
	}
	delRes, err := server.PropagateConnectorSourceDeletion(ctx, &turingv1.PropagateConnectorSourceDeletionRequest{
		ConnectionId:    conn.GetConnectionId(),
		ExternalItemIds: []string{"issue:42", "issue:99"},
	})
	if err != nil {
		t.Fatalf("PropagateConnectorSourceDeletion: %v", err)
	}
	if delRes.GetItemsMarkedDeleted() != 2 || delRes.GetCandidatesRemoved() != 1 || delRes.GetNotesWithdrawn() != 1 {
		t.Fatalf("unexpected source deletion result: %+v", delRes)
	}
	if _, err := server.repo.CommitConnectorSyncCursor(ctx, conn.GetConnectionId(), preDeleteGen, "stale-cursor", []repository.ConnectorSourceItem{
		{ExternalItemID: "issue:42", ContentHash: "sha256:resurrected"},
	}); !errors.Is(err, repository.ErrConnectorSyncStale) {
		t.Fatalf("stale sync after source deletion = %v, want ErrConnectorSyncStale", err)
	}
	if _, statErr := os.Stat(filepath.Join(vault.Root(), stagedNote.RelPath)); !os.IsNotExist(statErr) {
		t.Fatalf("staged inbox file survived source deletion: %v", statErr)
	}
	var noteStatus string
	if err := database.QueryRowContext(ctx, `SELECT status FROM memory_notes WHERE id = 'note_from_connector'`).Scan(&noteStatus); err != nil || noteStatus != repository.MemoryNoteStatusWithdrawn {
		t.Fatalf("derived belief status = %q (err=%v), want withdrawn", noteStatus, err)
	}

	// 4. Revocation stops in-flight AND future sync IMMEDIATELY (fenced by sync_generation + sync_state).
	_, inFlightGen, err := server.repo.BeginConnectorSync(ctx, conn.GetConnectionId())
	if err != nil {
		t.Fatalf("BeginConnectorSync before revoke: %v", err)
	}
	revokedConn, err := server.RevokeConnection(ctx, &turingv1.RevokeConnectionRequest{
		ConnectionId: conn.GetConnectionId(),
	})
	if err != nil {
		t.Fatalf("RevokeConnection: %v", err)
	}
	if revokedConn.GetLifecycle().GetSyncState() != turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_REVOKED {
		t.Fatalf("revoked lifecycle state = %v, want REVOKED", revokedConn.GetLifecycle().GetSyncState())
	}
	if _, err := server.repo.CommitConnectorSyncCursor(ctx, conn.GetConnectionId(), inFlightGen, "cursor-page-3", []repository.ConnectorSourceItem{
		{ExternalItemID: "issue:100", ContentHash: "sha256:ccc"},
	}); !errors.Is(err, repository.ErrConnectorRevoked) {
		t.Fatalf("in-flight CommitConnectorSyncCursor after revoke = %v, want ErrConnectorRevoked", err)
	}
	if _, _, err := server.repo.BeginConnectorSync(ctx, conn.GetConnectionId()); !errors.Is(err, repository.ErrConnectorRevoked) {
		t.Fatalf("BeginConnectorSync after revoke = %v, want ErrConnectorRevoked", err)
	}
}
