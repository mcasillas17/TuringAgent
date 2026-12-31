package app

import (
	"context"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	telegramadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/telegram"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestChannelGatewayIdentityIsolationAndAuditAttribution(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "channel-wiring.db")
	keyHex := hex.EncodeToString(make([]byte, 32))

	application, err := New(config.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "approval-consumer-token",
		ChannelGatewayToken:      "channel-gateway-token",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		IntegrationKey:           keyHex,
		DatabasePath:             dbPath,
		SkillsRoot:               filepath.Join(tempDir, "skills"),
		TeamRoot:                 filepath.Join(tempDir, "team"),
		LocalModel:               "qwen2.5:7b",
		LocalContextWindowTokens: 32768,
		JobTimeoutMS:             30000,
		JobMaxAttempts:           3,
		ApprovalTTLMS:            30000,
		MaxConcurrentRunsGeneral: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)

	pubLis := bufconn.Listen(1024 * 1024)
	intLis := bufconn.Listen(1024 * 1024)
	go func() { _ = application.PublicServer.Serve(pubLis) }()
	go func() { _ = application.InternalServer.Serve(intLis) }()
	t.Cleanup(func() { _ = pubLis.Close(); _ = intLis.Close() })

	dial := func(lis *bufconn.Listener) *grpc.ClientConn {
		conn, err := grpc.NewClient("passthrough:///bufnet",
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	pubConn := dial(pubLis)
	intConn := dial(intLis)

	pubChan := turingv1.NewChannelServiceClient(pubConn)
	intChan := turingv1.NewChannelServiceClient(intConn)
	intSess := turingv1.NewSessionServiceClient(intConn)
	intAppr := turingv1.NewApprovalServiceClient(intConn)
	intRuntime := turingv1.NewRuntimeServiceClient(intConn)
	intIntegrations := turingv1.NewIntegrationServiceClient(intConn)

	withToken := func(token, reqID string) context.Context {
		pairs := []string{"authorization", "Bearer " + token}
		if reqID != "" {
			pairs = append(pairs, "x-request-id", reqID)
		}
		return metadata.NewOutgoingContext(ctx, metadata.Pairs(pairs...))
	}

	clientCtx := withToken("client-key", "")
	gwCtx := withToken("channel-gateway-token", "req-gw-overreach")
	rtCtx := withToken("runtime-token", "req-rt-overreach")
	acCtx := withToken("approval-consumer-token", "req-ac-overreach")

	// 1. Public client can manage bindings, cannot call internal ChannelService RPCs.
	created, err := pubChan.CreateChannelBinding(clientCtx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Owner DM",
		WorkspaceId:         "T01ABC",
		OwnerUserId:         "U01ABC",
		DmChannelId:         "D01ABC",
		AppToken:            "xapp-1-token-aaaa-1234",
		BotToken:            "xoxb-token-bbbb-5678",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("public CreateChannelBinding: %v", err)
	}
	if _, err := pubChan.IngestChannelEvent(clientCtx, &turingv1.IngestChannelEventRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public IngestChannelEvent = %v, want PermissionDenied", err)
	}

	// 2. channel-gateway identity CAN call its 3 narrow internal RPCs.
	ingested, err := intChan.IngestChannelEvent(withToken("channel-gateway-token", ""), &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T01ABC",
		SenderUserId:    "U01ABC",
		ChannelId:       "D01ABC",
		ChannelType:     "im",
		PlatformEventId: "Ev_gw_1",
		MessageText:     "Hello via gateway",
	})
	if err != nil || ingested.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("channel-gateway IngestChannelEvent = %+v, err = %v", ingested, err)
	}
	if _, err := intChan.PollOutboundDeliveries(withToken("channel-gateway-token", ""), &turingv1.PollOutboundDeliveriesRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
	}); err != nil {
		t.Fatalf("channel-gateway PollOutboundDeliveries: %v", err)
	}

	// 3. channel-gateway CANNOT impersonate runtime, approval-consumer, or desktop client.
	if _, err := intSess.ListMessages(gwCtx, &turingv1.ListMessagesRequest{SessionId: created.GetSessionId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel-gateway ListMessages = %v, want PermissionDenied", err)
	}
	if _, err := intAppr.ConsumeApproval(gwCtx, &turingv1.ConsumeApprovalRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel-gateway ConsumeApproval = %v, want PermissionDenied", err)
	}
	if _, err := intIntegrations.ListIntegrationTools(gwCtx, &turingv1.ListIntegrationToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel-gateway ListIntegrationTools = %v, want PermissionDenied", err)
	}
	if _, err := intChan.CreateChannelBinding(gwCtx, &turingv1.CreateChannelBindingRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel-gateway CreateChannelBinding = %v, want PermissionDenied", err)
	}
	stream, err := intRuntime.ConnectWorker(gwCtx)
	if err == nil {
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel-gateway ConnectWorker = %v, want PermissionDenied", err)
	}

	// 4. runtime and approval-consumer CANNOT call ChannelService internal RPCs.
	for name, callCtx := range map[string]context.Context{"runtime": rtCtx, "approval-consumer": acCtx} {
		if _, err := intChan.IngestChannelEvent(callCtx, &turingv1.IngestChannelEventRequest{}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("%s IngestChannelEvent = %v, want PermissionDenied", name, err)
		}
		if _, err := intChan.PollOutboundDeliveries(callCtx, &turingv1.PollOutboundDeliveriesRequest{}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("%s PollOutboundDeliveries = %v, want PermissionDenied", name, err)
		}
	}

	// 5. Verify content-free auth.failed audit row attributed to 'channel-gateway' persisted cleanly!
	deadline := time.Now().Add(2 * time.Second)
	var found bool
	for time.Now().Before(deadline) {
		var count int
		if err := application.database.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM audit_logs
			WHERE action = 'auth.failed' AND actor_type = 'channel-gateway' AND correlation_id = 'req-gw-overreach'
		`).Scan(&count); err == nil && count >= 1 {
			found = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !found {
		t.Fatal("expected persisted auth.failed audit row attributed to actor_type='channel-gateway'")
	}
}

func TestChannelTurnExcludesLocalOnlyMemoryUnderMEM017(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "channel-mem017.db")
	vaultRoot := filepath.Join(tempDir, "memory")
	if err := os.MkdirAll(filepath.Join(vaultRoot, "inbox"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(vaultRoot, "beliefs"), 0o700); err != nil {
		t.Fatal(err)
	}
	const localSecretProfile = "PRIVATE_LOCAL_ONLY_MEDICAL_NUMBER"
	if err := os.WriteFile(filepath.Join(vaultRoot, "profile.md"), []byte("---\nsensitivity: local_only\n---\n"+localSecretProfile+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	keyHex := hex.EncodeToString(make([]byte, 32))

	application, err := New(config.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "approval-consumer-token",
		ChannelGatewayToken:      "channel-gateway-token",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		IntegrationKey:           keyHex,
		DatabasePath:             dbPath,
		SkillsRoot:               filepath.Join(tempDir, "skills"),
		TeamRoot:                 filepath.Join(tempDir, "team"),
		MemoryRoot:               vaultRoot,
		LocalModel:               "qwen2.5:7b",
		LocalContextWindowTokens: 32768,
		JobTimeoutMS:             30000,
		JobMaxAttempts:           3,
		ApprovalTTLMS:            30000,
		MaxConcurrentRunsGeneral: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)

	// Seed one local_only belief and one agent_shareable belief in the vault.
	vault, err := memoryfiles.Open(vaultRoot)
	if err != nil {
		t.Fatal(err)
	}
	seedNote := func(id, title, body, sens string) {
		raw := "---\nid: " + id + "\nkind: belief\ntitle: " + title + "\nsensitivity: " + sens + "\n---\n" + body + "\n"
		if err := os.WriteFile(filepath.Join(vaultRoot, "beliefs", id+".md"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	seedNote("bel_local", "Private secret", "chanmemtoken PRIVATE_LOCAL_BELIEF", backendegress.SensitivityLocalOnly)
	seedNote("bel_share", "Shareable preference", "chanmemtoken PUBLIC_SHAREABLE_BELIEF", backendegress.SensitivityAgentShareable)
	_ = vault
	if _, err := application.Repository.ReconcileMemoryVault(ctx); err != nil {
		t.Fatal(err)
	}

	binding, err := application.ChannelService.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Owner DM",
		WorkspaceId:         "T09MEM",
		OwnerUserId:         "U09MEM",
		DmChannelId:         "D09MEM",
		AppToken:            "xapp-1-token-mem-1111",
		BotToken:            "xoxb-token-mem-2222",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ingested, err := application.ChannelService.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T09MEM",
		SenderUserId:    "U09MEM",
		ChannelId:       "D09MEM",
		ChannelType:     "im",
		PlatformEventId: "Ev_mem_1",
		MessageText:     "Check my notes",
	})
	if err != nil || ingested.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("ingest = %+v, err = %v", ingested, err)
	}

	// 1. Verify frozen job payload withheld local_only profile.md!
	var payloadJSON string
	if err := application.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, ingested.GetRunId()).Scan(&payloadJSON); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payloadJSON, localSecretProfile) {
		t.Fatalf("local_only profile.md leaked into channel job payload: %s", payloadJSON)
	}

	// 2. Verify memory.search scoped via RunMemoryDestination returns ONLY agent_shareable note, NEVER local_only!
	dest, err := application.Repository.RunMemoryDestination(ctx, ingested.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if dest.DestinationKind != backendegress.DestinationChannel || dest.Destination != "slack:T09MEM:D09MEM" {
		t.Fatalf("RunMemoryDestination = %+v", dest)
	}
	hits, err := application.Repository.SearchMemoryNotesScoped(ctx, "chanmemtoken", 10, repository.MemorySearchScope(dest))
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.NoteID != "bel_share" {
		t.Fatalf("channel memory search hits = %+v, want only bel_share (excluding local_only bel_local)", hits)
	}
	_ = binding
}

func TestTelegramChannelWiringStartsAdapterAndEnforcesNonExtractableMemoryBoundary(t *testing.T) {
	ctx := context.Background()
	fakeTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
	}))
	t.Cleanup(fakeTG.Close)
	prevOpts := telegramAdapterOptions
	telegramAdapterOptions = func() telegramadapter.Options {
		return telegramadapter.Options{
			APIBaseURL:      fakeTG.URL,
			HTTPClient:      fakeTG.Client(),
			LongPollTimeout: 1,
			PollInterval:    50 * time.Millisecond,
		}
	}
	t.Cleanup(func() { telegramAdapterOptions = prevOpts })

	tempDir := t.TempDir()
	memRoot := filepath.Join(tempDir, "memory")
	if err := os.MkdirAll(filepath.Join(memRoot, "beliefs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(memRoot, "inbox"), 0o700); err != nil {
		t.Fatal(err)
	}
	keyHex := hex.EncodeToString(make([]byte, 32))

	application, err := New(config.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "approval-consumer-token",
		ChannelGatewayToken:      "channel-gateway-token",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		IntegrationKey:           keyHex,
		DatabasePath:             filepath.Join(tempDir, "tg-wiring.db"),
		SkillsRoot:               filepath.Join(tempDir, "skills"),
		TeamRoot:                 filepath.Join(tempDir, "team"),
		MemoryRoot:               memRoot,
		LocalModel:               "qwen2.5:7b",
		LocalContextWindowTokens: 32768,
		JobTimeoutMS:             30000,
		JobMaxAttempts:           3,
		ApprovalTTLMS:            30000,
		MaxConcurrentRunsGeneral: 1,
		TelegramPollingEnabled:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)
	if application.TelegramAdapter == nil {
		t.Fatal("expected TelegramAdapter to be initialized when TelegramPollingEnabled=true")
	}

	// Turn MEM-009 post-run memory extraction ON to prove channel runs stay non-extractable.
	if _, err := application.MemoryService.SetMemoryAutoExtractEnabled(ctx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryAutoExtractEnabled: %v", err)
	}

	binding, err := application.ChannelService.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Owner Telegram",
		OwnerUserId:         "888123",
		DmChannelId:         "888123",
		BotToken:            "888123000:AABBCCDDEEFFGGHHIIJJKKLLMMNNOOPPQQR",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("CreateChannelBinding: %v", err)
	}
	ingested, err := application.ChannelService.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		WorkspaceId:     repository.ChannelWorkspaceTelegram,
		SenderUserId:    "888123",
		ChannelId:       "888123",
		ChannelType:     "private",
		PlatformEventId: "tg:77001",
		MessageText:     "Remember that I prefer concise replies in dark mode.",
	})
	if err != nil || ingested.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("IngestChannelEvent = (%+v, %v)", ingested, err)
	}
	if _, err := application.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed' WHERE id = ?`, ingested.GetRunId()); err != nil {
		t.Fatal(err)
	}
	// Even after pruning channel_inbound_events, the frozen job memoryDestination='channel' still blocks extraction!
	if _, err := application.database.ExecContext(ctx, `DELETE FROM channel_inbound_events WHERE binding_id = ?`, binding.GetBindingId()); err != nil {
		t.Fatal(err)
	}
	extracted, err := application.MemoryService.ExtractRunSync(ctx, ingested.GetRunId())
	if err != nil || extracted != 0 {
		t.Fatalf("ExtractRunSync on Telegram channel run = (%d, %v), want (0, nil)", extracted, err)
	}
}
