package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAppWebhookAndInboundMCPIdentityBoundaries(t *testing.T) {
	application, err := New(config.Config{
		ClientAPIKey:            "client-key",
		RuntimeToken:            "runtime-token",
		ApprovalConsumerToken:   "approval-consumer-token",
		ApprovalJWTSecret:       "approval-secret",
		EgressSigningSecret:     "egress-secret",
		IntegrationKey:          strings.Repeat("ab", 32),
		DatabasePath:            t.TempDir() + "/turing.db",
		MemoryRoot:              t.TempDir(),
		LocalModel:              "qwen2.5:7b",
		OpenAIModel:             "gpt-4o-mini",
		MCPServerEnabled:        true,
		MCPServerPort:           3002,
		MCPServerAllowedOrigins: []string{"https://relay.example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)

	publicConn := newBufconnClient(t, application.PublicServer)
	internalConn := newBufconnClient(t, application.InternalServer)

	clientCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer client-key"))
	runtimeCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer runtime-token"))
	consumerCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer approval-consumer-token"))

	// WebhookService facet isolation.
	publicWebhooks := turingv1.NewWebhookServiceClient(publicConn)
	internalWebhooks := turingv1.NewWebhookServiceClient(internalConn)

	if _, err := publicWebhooks.ListWebhookTools(clientCtx, &turingv1.ListWebhookToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ListWebhookTools = %v, want PermissionDenied", err)
	}
	if _, err := internalWebhooks.ListWebhooks(runtimeCtx, &turingv1.ListWebhooksRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("runtime ListWebhooks = %v, want PermissionDenied", err)
	}
	if _, err := internalWebhooks.ListWebhookTools(consumerCtx, &turingv1.ListWebhookToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("approval-consumer ListWebhookTools = %v, want PermissionDenied", err)
	}

	createdHook, err := publicWebhooks.CreateWebhook(clientCtx, &turingv1.CreateWebhookRequest{
		Name:                "grok_daily",
		DisplayName:         "Grok Daily",
		Endpoint:            "https://api.x.ai/v1/routines/rt_1/trigger",
		AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:          "xai-token-secret-1234",
		ConsentAcknowledged: true,
	})
	if err != nil || createdHook.GetName() != "grok_daily" {
		t.Fatalf("CreateWebhook = %+v, %v", createdHook, err)
	}
	toolsResp, err := internalWebhooks.ListWebhookTools(runtimeCtx, &turingv1.ListWebhookToolsRequest{})
	if err != nil || len(toolsResp.GetTools()) != 1 || toolsResp.GetTools()[0].GetToolName() != "webhooks.trigger" {
		t.Fatalf("runtime ListWebhookTools = %+v, %v", toolsResp, err)
	}

	// InboundMcpService is public-only.
	publicInbound := turingv1.NewInboundMcpServiceClient(publicConn)
	internalInbound := turingv1.NewInboundMcpServiceClient(internalConn)
	if _, err := internalInbound.ListInboundMcpClients(runtimeCtx, &turingv1.ListInboundMcpClientsRequest{}); status.Code(err) != codes.Unimplemented && status.Code(err) != codes.PermissionDenied {
		t.Fatalf("runtime ListInboundMcpClients = %v, want Unimplemented or PermissionDenied", err)
	}

	createdClient, err := publicInbound.CreateInboundMcpClient(clientCtx, &turingv1.CreateInboundMcpClientRequest{
		Name:   "OpenAI Dots",
		Scopes: []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ},
	})
	if err != nil || createdClient.GetBearerToken() == "" {
		t.Fatalf("CreateInboundMcpClient = %+v, %v", createdClient, err)
	}

	// End-to-end Streamable HTTP 2026-07-28 server/discover through App's wired handler.
	httpSrv := httptest.NewServer(application.InboundMCPService.Handler())
	defer httpSrv.Close()

	body := []byte(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`)
	req, _ := http.NewRequest(http.MethodPost, httpSrv.URL+"/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+createdClient.GetBearerToken())
	req.Header.Set("Origin", "https://relay.example.com")
	req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "server/discover")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /mcp: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var rpcResp struct {
		Result map[string]any `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		t.Fatal(err)
	}
	if rpcResp.Result["resultType"] != "complete" {
		t.Fatalf("resultType = %v, want complete", rpcResp.Result["resultType"])
	}
}

type appRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn appRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestAppStopAllowsInFlightMCPEventDeliveryToFinish(t *testing.T) {
	keyHex := strings.Repeat("cd", 32)
	dbPath := t.TempDir() + "/turing.db"
	application, err := New(config.Config{
		ClientAPIKey:          "client-key",
		RuntimeToken:          "runtime-token",
		ApprovalConsumerToken: "approval-consumer-token",
		ApprovalJWTSecret:     "approval-secret",
		EgressSigningSecret:   "egress-secret",
		IntegrationKey:        keyHex,
		DatabasePath:          dbPath,
		MemoryRoot:            t.TempDir(),
		LocalModel:            "qwen2.5:7b",
		OpenAIModel:           "gpt-4o-mini",
		MCPServerEnabled:      true,
		MCPServerPort:         3002,
	})
	if err != nil {
		t.Fatal(err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var deliveredMu sync.Mutex
	delivered := false
	application.InboundMCPService.SetHTTPClient(&http.Client{
		Transport: appRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			close(started)
			select {
			case <-release:
			case <-req.Context().Done():
				return nil, req.Context().Err()
			}
			deliveredMu.Lock()
			delivered = true
			deliveredMu.Unlock()
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
			}, nil
		}),
	})

	ctx := context.Background()
	sealer, err := secretbox.FromHexKey(keyHex)
	if err != nil {
		t.Fatal(err)
	}
	client, err := application.Repository.CreateInboundMCPClient(ctx, repository.NewInboundMCPClient{
		Name:      "Slow Receiver",
		TokenHash: repository.HashInboundMCPToken("tmcp_slow_token"),
		TokenHint: "••••••••oken",
		Scopes:    []string{repository.InboundMCPScopeEventsSubscribe},
	})
	if err != nil {
		t.Fatal(err)
	}
	secret := webhooksign.SecretPrefix + base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x33}, 32))
	sealed, err := sealer.Seal([]byte(secret), []byte("sub_grace_1"))
	if err != nil {
		t.Fatal(err)
	}
	nowTS := repository.FormatTimestamp(time.Now().UTC())
	if _, err := application.Repository.UpsertInboundMCPEventSubscription(ctx, repository.UpsertInboundMCPEventSubscription{
		SubscriptionID:   "sub_grace_1",
		ClientID:         client.ClientID,
		EventName:        repository.MCPEventAttentionChanged,
		ArgumentsJSON:    `{}`,
		CallbackURL:      "https://slow.example.com/hook",
		SecretCiphertext: sealed,
		ExpiresAt:        repository.FormatTimestamp(time.Now().UTC().Add(time.Hour)),
		VerifiedAt:       nowTS,
	}); err != nil {
		t.Fatal(err)
	}

	application.EventBus.PublishAttentionChanged()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for in-flight delivery to start")
	}

	stopDone := make(chan struct{})
	go func() {
		defer close(stopDone)
		application.Stop()
	}()
	time.Sleep(50 * time.Millisecond)
	close(release)

	select {
	case <-stopDone:
	case <-time.After(5 * time.Second):
		t.Fatal("App.Stop did not return after releasing in-flight delivery")
	}

	deliveredMu.Lock()
	wasDelivered := delivered
	deliveredMu.Unlock()
	if !wasDelivered {
		t.Fatal("App.Stop cancelled in-flight MCP event delivery prematurely")
	}

	// Reopen DB to verify inbound_mcp.event.delivered audit row persisted before shutdown.
	reopened, err := New(config.Config{
		ClientAPIKey:          "client-key",
		RuntimeToken:          "runtime-token",
		ApprovalConsumerToken: "approval-consumer-token",
		ApprovalJWTSecret:     "approval-secret",
		EgressSigningSecret:   "egress-secret",
		IntegrationKey:        keyHex,
		DatabasePath:          dbPath,
		MemoryRoot:            t.TempDir(),
		LocalModel:            "qwen2.5:7b",
		OpenAIModel:           "gpt-4o-mini",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Stop()

	var auditCount int
	if err := reopened.database.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'inbound_mcp.event.delivered' AND target = 'sub_grace_1'`).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("inbound_mcp.event.delivered count = %d, want 1", auditCount)
	}
	_ = eventsvc.AttentionChangedType
}
