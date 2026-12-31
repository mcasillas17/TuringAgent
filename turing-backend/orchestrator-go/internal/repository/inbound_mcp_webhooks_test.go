package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

func newBridgeTestRepo(t *testing.T) (*Repository, context.Context) {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	return New(database), ctx
}

func TestInboundMCPClientAndSubscriptionLifecycle(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)

	rawToken := "tmcp_secret_token_value_1234567890"
	tokenHash := HashInboundMCPToken(rawToken)
	client, err := repo.CreateInboundMCPClient(ctx, NewInboundMCPClient{
		Name:              "OpenAI Dots",
		TokenHash:         tokenHash,
		TokenHint:         "••••••••7890",
		Scopes:            []string{InboundMCPScopeMemoryRead, InboundMCPScopeEventsSubscribe},
		AllowedSessionIDs: []string{"sess_1"},
	})
	if err != nil {
		t.Fatalf("CreateInboundMCPClient: %v", err)
	}
	if !client.HasScope(InboundMCPScopeMemoryRead) || !client.HasScope(InboundMCPScopeEventsSubscribe) || client.HasScope(InboundMCPScopeTasksSubmit) {
		t.Fatalf("unexpected scopes: %v", client.Scopes)
	}
	if !client.AllowsSession("sess_1") || client.AllowsSession("sess_2") {
		t.Fatalf("unexpected allowed sessions: %v", client.AllowedSessionIDs)
	}

	authed, err := repo.AuthenticateInboundMCPClient(ctx, tokenHash)
	if err != nil || authed.ClientID != client.ClientID {
		t.Fatalf("AuthenticateInboundMCPClient = %+v, %v", authed, err)
	}

	// Upsert subscription and enforce per-client cap.
	nowTime := time.Now().UTC()
	sub, err := repo.UpsertInboundMCPEventSubscription(ctx, UpsertInboundMCPEventSubscription{
		SubscriptionID:   "sub_alpha",
		ClientID:         client.ClientID,
		EventName:        MCPEventRunCompleted,
		ArgumentsJSON:    `{"session_id":"sess_1"}`,
		CallbackURL:      "https://receiver.example.com/mcp-events",
		SecretCiphertext: []byte("sealed-secret-1"),
		ExpiresAt:        FormatTimestamp(nowTime.Add(time.Hour)),
		VerifiedAt:       FormatTimestamp(nowTime),
	})
	if err != nil {
		t.Fatalf("UpsertInboundMCPEventSubscription: %v", err)
	}
	if sub.Status != InboundMCPSubscriptionStatusActive {
		t.Fatalf("status = %q, want active", sub.Status)
	}

	active, err := repo.ListActiveEventSubscriptionsForEvent(ctx, MCPEventRunCompleted, nowTime)
	if err != nil || len(active) != 1 || active[0].Subscription.SubscriptionID != "sub_alpha" {
		t.Fatalf("ListActiveEventSubscriptionsForEvent = %+v, %v", active, err)
	}

	// Refresh with key rotation preserves previous ciphertext.
	rotated, err := repo.UpsertInboundMCPEventSubscription(ctx, UpsertInboundMCPEventSubscription{
		SubscriptionID:          "sub_alpha",
		ClientID:                client.ClientID,
		EventName:               MCPEventRunCompleted,
		ArgumentsJSON:           `{"session_id":"sess_1"}`,
		CallbackURL:             "https://receiver.example.com/mcp-events",
		SecretCiphertext:        []byte("sealed-secret-2"),
		PreviousSecretExpiresAt: FormatTimestamp(nowTime.Add(5 * time.Minute)),
		ExpiresAt:               FormatTimestamp(nowTime.Add(2 * time.Hour)),
		VerifiedAt:              FormatTimestamp(nowTime),
	})
	if err != nil {
		t.Fatalf("refresh subscription: %v", err)
	}
	if string(rotated.PreviousSecretCiphertext) != "sealed-secret-1" || string(rotated.SecretCiphertext) != "sealed-secret-2" {
		t.Fatalf("rotation mismatch: prev=%q cur=%q", rotated.PreviousSecretCiphertext, rotated.SecretCiphertext)
	}

	// Revoking client immediately invalidates bearer auth and revokes subscriptions.
	if _, err := repo.RevokeInboundMCPClient(ctx, client.ClientID); err != nil {
		t.Fatalf("RevokeInboundMCPClient: %v", err)
	}
	if _, err := repo.AuthenticateInboundMCPClient(ctx, tokenHash); !errors.Is(err, ErrInboundMCPClientNotFound) {
		t.Fatalf("revoked client authenticated: %v", err)
	}
	deliverable, err := repo.InboundMCPEventSubscriptionDeliverable(ctx, "sub_alpha", nowTime)
	if err != nil || deliverable {
		t.Fatalf("deliverable after client revocation = %v, %v; want false", deliverable, err)
	}
}

func TestOutboundWebhookRepositoryAndEgressResolution(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)

	hook, err := repo.CreateOutboundWebhook(ctx, NewOutboundWebhook{
		WebhookID:            "wh_1",
		Name:                 "grok_daily",
		DisplayName:          "Grok Daily Routine",
		Endpoint:             "https://api.x.ai/v1/routines/rt_1/trigger",
		AuthMode:             WebhookAuthModeBearer,
		CredentialCiphertext: []byte{1, 2, 3, 4, 5, 6, 7, 8},
		CredentialHint:       "••••••••abcd",
		GrantedScopes:        []string{"Send JSON payloads via HTTPS POST"},
	})
	if err != nil {
		t.Fatalf("CreateOutboundWebhook: %v", err)
	}
	if hook.EndpointHost != "api.x.ai" || len(hook.CredentialHeader) != 5 {
		t.Fatalf("hook = %+v", hook)
	}

	// Register pseudo-server tool webhooks/webhooks.trigger.
	if err := repo.UpsertTools(ctx, []DiscoveredTool{{
		ServerName: "webhooks",
		ToolName:   "webhooks.trigger",
		SchemaJSON: `{"type":"object"}`,
		Policy:     "approval_required",
	}}); err != nil {
		t.Fatalf("UpsertTools(webhooks): %v", err)
	}

	endpoints, err := repo.WebhookEndpointsForTools(ctx, []string{"webhooks/webhooks.trigger"})
	if err != nil || len(endpoints) != 1 || endpoints[0].WebhookID != "wh_1" || endpoints[0].EndpointHost != "api.x.ai" {
		t.Fatalf("WebhookEndpointsForTools = %+v, %v", endpoints, err)
	}

	// Revoke destroys ciphertext and removes from egress resolution.
	revoked, err := repo.RevokeOutboundWebhook(ctx, "wh_1")
	if err != nil || revoked.Status != WebhookStatusRevoked || revoked.CredentialHint != "" {
		t.Fatalf("RevokeOutboundWebhook = %+v, %v", revoked, err)
	}
	if _, err := repo.GetSealedWebhookByName(ctx, "grok_daily"); !errors.Is(err, ErrWebhookNotUsable) {
		t.Fatalf("GetSealedWebhookByName after revoke = %v, want ErrWebhookNotUsable", err)
	}
	endpoints, err = repo.WebhookEndpointsForTools(ctx, []string{"webhooks/webhooks.trigger"})
	if err != nil || len(endpoints) != 0 {
		t.Fatalf("WebhookEndpointsForTools after revoke = %+v, %v; want empty", endpoints, err)
	}
}

func TestExternalInboxNoteIsUntrustedAndNeverIndexedAsActiveBelief(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)
	vaultDir := t.TempDir()
	vault, err := memoryfiles.Open(vaultDir)
	if err != nil {
		t.Fatal(err)
	}
	repo.SetMemoryVault(vault)

	note, err := vault.CreateExternalInboxNote(ctx, memoryfiles.CreateExternalInboxNoteRequest{
		ClientID:   "mcpcli_dots",
		ClientName: "OpenAI Dots",
		Kind:       memoryfiles.KindBelief,
		Title:      "Prefers Go",
		Body:       "User prefers Go for backend services.",
	})
	if err != nil {
		t.Fatalf("CreateExternalInboxNote: %v", err)
	}
	if !strings.HasPrefix(note.RelPath, memoryfiles.InboxDirName+"/") {
		t.Fatalf("RelPath = %q, want inbox/", note.RelPath)
	}
	if !strings.Contains(note.Content, `source: "external_mcp"`) || !strings.Contains(note.Content, `untrusted_external: true`) {
		t.Fatalf("missing external provenance frontmatter:\n%s", note.Content)
	}

	report, err := repo.ReconcileMemoryVault(ctx)
	if err != nil {
		t.Fatalf("ReconcileMemoryVault: %v", err)
	}
	if len(report.Index.UnmanagedInboxDrafts) != 1 {
		t.Fatalf("UnmanagedInboxDrafts = %v, want 1", report.Index.UnmanagedInboxDrafts)
	}
	results, err := repo.SearchMemoryNotes(ctx, "Go", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatalf("external inbox draft leaked into active memory search: %+v", results)
	}
}
