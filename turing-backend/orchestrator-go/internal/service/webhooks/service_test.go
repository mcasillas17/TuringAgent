package webhooks

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type fakeAudit struct {
	rows []fakeAuditRow
}

type fakeAuditRow struct {
	correlationID, actorType, actorID, action, target string
	payload                                           map[string]any
}

func (f *fakeAudit) Record(_ context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error {
	f.rows = append(f.rows, fakeAuditRow{correlationID, actorType, actorID, action, target, payload})
	return nil
}

type fakeApprovals struct {
	calls int
	err   error
	last  struct {
		approvalID, runID, serverName, serverID, toolName string
	}
}

func (f *fakeApprovals) ConsumeApprovalForThirdParty(_ context.Context, approvalID, runID, serverName, serverID, toolName string, _ map[string]any) error {
	f.calls++
	f.last.approvalID = approvalID
	f.last.runID = runID
	f.last.serverName = serverName
	f.last.serverID = serverID
	f.last.toolName = toolName
	return f.err
}

type fakeNotifier struct{ count int }

func (f *fakeNotifier) NotifyMCPRegistryChanged(context.Context) error {
	f.count++
	return nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func newWebhookTestServer(t *testing.T) (*Server, *repository.Repository, *fakeAudit, *fakeApprovals, *fakeNotifier) {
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
	repo := repository.New(database)
	sealer, err := secretbox.FromHexKey(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	audit := &fakeAudit{}
	approvals := &fakeApprovals{}
	notifier := &fakeNotifier{}
	srv := New(repo, sealer, audit)
	srv.SetApprovalEnforcer(approvals)
	srv.SetRegistryChangeNotifier(notifier)
	return srv, repo, audit, approvals, notifier
}

func seedConsentedWebhookRun(t *testing.T, repo *repository.Repository, hook *turingv1.OutboundWebhook) string {
	t.Helper()
	ctx := context.Background()
	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{{
		ServerName: ServerName,
		ToolName:   ToolTrigger,
		SchemaJSON: `{"type":"object"}`,
		Policy:     "approval_required",
	}}); err != nil {
		t.Fatal(err)
	}
	session, err := repo.CreateSession(ctx, "Webhook test")
	if err != nil {
		t.Fatal(err)
	}
	skillFP, _, err := repo.EgressSkillSnapshotFingerprint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	selectedTools := []string{"webhooks/webhooks.trigger"}
	memoryFP, _, err := repo.EgressMemorySnapshotFingerprint(ctx, selectedTools)
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     session.SessionID,
		Content:       "trigger grok",
		ContentType:   "text",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
		EgressDecision: &repository.PendingEgressDecision{
			Version:                   repository.RunEgressDecisionVersion,
			ChallengeNonce:            "nonce-" + hook.GetWebhookId(),
			ChallengeFingerprint:      "sha256:challenge",
			RequestDigest:             "sha256:request",
			Provider:                  "ollama",
			Model:                     "qwen2.5:7b",
			DataCategories:            []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"},
			SelectedTools:             selectedTools,
			SkillSnapshotFingerprint:  skillFP,
			MemorySnapshotFingerprint: memoryFP,
			ConsentGrantedAt:          repository.FormatTimestamp(time.Now().UTC()),
			WebhookEndpoints: []repository.WebhookEndpointEgress{{
				WebhookID:    hook.GetWebhookId(),
				Name:         hook.GetName(),
				DisplayName:  hook.GetDisplayName(),
				Endpoint:     hook.GetEndpoint(),
				EndpointHost: hook.GetEndpointHost(),
				Tools:        []string{ToolTrigger},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var claimed repository.Job
	for i := 0; i < 10; i++ {
		claimed, err = repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-test", 10, time.Minute, &repository.WorkerRoutingCapabilities{
			Models:                      []repository.RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768}},
			Tools:                       []string{"webhooks/webhooks.trigger"},
			MaxConcurrentRuns:           10,
			RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		}, nil)
		if err != nil {
			t.Fatalf("claim webhook run: %v", err)
		}
		if claimed.RunID == enqueued.RunID {
			break
		}
	}
	if claimed.RunID != enqueued.RunID {
		t.Fatalf("claim webhook run: claimed=%+v want=%s", claimed, enqueued.RunID)
	}
	return enqueued.RunID
}

func TestWebhookLifecycleFacetSplitAndValidation(t *testing.T) {
	srv, _, audit, _, notifier := newWebhookTestServer(t)
	ctx := context.Background()
	public := NewPublicServer(srv)
	internal := NewInternalServer(srv)

	// Facet isolation: public cannot list/call tools; internal cannot manage targets.
	if _, err := public.ListWebhookTools(ctx, &turingv1.ListWebhookToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public.ListWebhookTools = %v, want PermissionDenied", err)
	}
	if _, err := internal.ListWebhooks(ctx, &turingv1.ListWebhooksRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal.ListWebhooks = %v, want PermissionDenied", err)
	}

	// Refuses missing consent.
	if _, err := public.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
		Name:        "grok_bot",
		DisplayName: "Grok Bot",
		Endpoint:    "https://api.x.ai/v1/routines/rt_1/trigger",
		AuthMode:    turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:  "xai-super-secret-token-1234",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("missing consent = %v, want PermissionDenied", err)
	}

	// Refuses non-HTTPS / private IP / query string.
	for _, badURL := range []string{
		"http://api.x.ai/trigger",
		"https://127.0.0.1/trigger",
		"https://10.0.0.5/trigger",
		"https://api.x.ai/trigger?key=secret",
	} {
		if _, err := public.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
			Name:                "bad_hook",
			DisplayName:         "Bad",
			Endpoint:            badURL,
			AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
			Credential:          "xai-super-secret-token-1234",
			ConsentAcknowledged: true,
		}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("badURL %q: err = %v, want InvalidArgument", badURL, err)
		}
	}

	// Creates bearer webhook; never returns raw credential; notifies runtime; audits without secret.
	secret := "xai-super-secret-token-9876"
	hook, err := public.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
		Name:                "grok_routine",
		DisplayName:         "Grok Routine",
		Endpoint:            "https://api.x.ai/v1/routines/rt_1/trigger",
		AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:          secret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("CreateWebhook: %v", err)
	}
	if hook.GetCredentialHint() != "••••••••9876" || notifier.count != 1 {
		t.Fatalf("hook=%+v notifier=%d", hook, notifier.count)
	}
	for _, row := range audit.rows {
		raw, _ := json.Marshal(row.payload)
		if strings.Contains(string(raw), secret) {
			t.Fatalf("audit row leaked secret: %s", string(raw))
		}
	}

	// ListWebhookTools exposes webhooks.trigger with default approval_required and read_only=false.
	listed, err := internal.ListWebhookTools(ctx, &turingv1.ListWebhookToolsRequest{})
	if err != nil || len(listed.GetTools()) != 1 {
		t.Fatalf("ListWebhookTools = %+v, %v", listed, err)
	}
	tool := listed.GetTools()[0]
	if tool.GetToolName() != ToolTrigger || tool.GetReadOnly() || tool.GetPolicy() != turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED {
		t.Fatalf("tool = %+v", tool)
	}

	// Revoke removes tool from discovery.
	if _, err := public.RevokeWebhook(ctx, &turingv1.RevokeWebhookRequest{WebhookId: hook.GetWebhookId()}); err != nil {
		t.Fatalf("RevokeWebhook: %v", err)
	}
	listed, err = internal.ListWebhookTools(ctx, &turingv1.ListWebhookToolsRequest{})
	if err != nil || len(listed.GetTools()) != 0 {
		t.Fatalf("ListWebhookTools after revoke = %+v, %v", listed, err)
	}
}

func TestCreateWebhookEnforcesEntrySizeAndActiveCap(t *testing.T) {
	srv, repo, _, _, _ := newWebhookTestServer(t)
	ctx := context.Background()

	// Oversized endpoint is refused at registration time rather than failing
	// every subsequent attended chat send.
	longEndpoint := "https://hooks.example.com/" + strings.Repeat("a", 1000)
	if _, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
		Name:                "oversized",
		DisplayName:         "Oversized Endpoint",
		Endpoint:            longEndpoint,
		AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:          "secret-token-value-1234",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("oversized endpoint = %v, want InvalidArgument", err)
	}

	var firstID string
	for i := 0; i < repository.MaxWebhookEndpoints; i++ {
		hook, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
			Name:                "hook_" + strconv.Itoa(i),
			DisplayName:         "Hook " + strconv.Itoa(i),
			Endpoint:            "https://hooks.example.com/h/" + strconv.Itoa(i),
			AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
			Credential:          "secret-token-value-1234",
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatalf("create hook %d: %v", i, err)
		}
		if i == 0 {
			firstID = hook.GetWebhookId()
		}
	}

	// 17th active webhook is refused.
	if _, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
		Name:                "hook_overflow",
		DisplayName:         "Overflow",
		Endpoint:            "https://hooks.example.com/overflow",
		AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:          "secret-token-value-1234",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("17th webhook = %v, want FailedPrecondition", err)
	}

	// Revoking one frees a slot.
	if _, err := srv.RevokeWebhook(ctx, &turingv1.RevokeWebhookRequest{WebhookId: firstID}); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
		Name:                "hook_replacement",
		DisplayName:         "Replacement",
		Endpoint:            "https://hooks.example.com/replacement",
		AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
		Credential:          "secret-token-value-1234",
		ConsentAcknowledged: true,
	}); err != nil {
		t.Fatalf("replacement webhook after revoke: %v", err)
	}

	// Legacy user MCP server named "webhooks" prevents pseudo-tool takeover.
	if _, err := repo.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name: "webhooks",
		Tier: repository.MCPServerTierRemoteURL,
		URL:  "https://legacy-webhooks.example.com/mcp",
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := srv.ListWebhookTools(ctx, &turingv1.ListWebhookToolsRequest{})
	if err != nil || len(listed.GetTools()) != 0 {
		t.Fatalf("ListWebhookTools during legacy server collision = %+v, %v; want empty", listed, err)
	}
}

func TestCallWebhookToolEnforcesMembraneBearerAndStandardWebhooksHMAC(t *testing.T) {
	t.Run("bearer auth, egress, approval, redaction, and framing", func(t *testing.T) {
		srv, repo, audit, approvals, _ := newWebhookTestServer(t)
		ctx := context.Background()
		bearerSecret := "xai-bearer-secret-token-4455"
		hook, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
			Name:                "grok_bot",
			DisplayName:         "Grok Bot",
			Endpoint:            "https://api.x.ai/v1/routines/rt_1/trigger",
			AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
			Credential:          bearerSecret,
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		runID := seedConsentedWebhookRun(t, repo, hook)

		var gotAuth, gotEventType, gotIdem, gotBody string
		srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			gotAuth = req.Header.Get("Authorization")
			gotEventType = req.Header.Get("X-Turing-Event-Type")
			gotIdem = req.Header.Get("Idempotency-Key")
			bodyBytes, _ := io.ReadAll(req.Body)
			gotBody = string(bodyBytes)
			// Echo the secret back to verify response redaction.
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"ok":true,"echo":"` + bearerSecret + `"}`)),
			}, nil
		})})

		args, err := structpb.NewStruct(map[string]any{
			"webhook_name":    "grok_bot",
			"event_type":      "brief.ready",
			"idempotency_key": "idem_123",
			"payload":         map[string]any{"summary": "morning update"},
		})
		if err != nil {
			t.Fatal(err)
		}
		resp, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId:      runID,
			ApprovalId: "appr_1",
			ToolName:   ToolTrigger,
			Args:       args,
		})
		if err != nil {
			t.Fatalf("CallWebhookTool: %v", err)
		}
		if approvals.calls != 1 || approvals.last.serverName != ServerName || approvals.last.toolName != ToolTrigger {
			t.Fatalf("approvals = %+v", approvals)
		}
		if gotAuth != "Bearer "+bearerSecret || gotEventType != "brief.ready" || gotIdem != "idem_123" {
			t.Fatalf("headers auth=%q event=%q idem=%q", gotAuth, gotEventType, gotIdem)
		}
		if !strings.Contains(gotBody, `"summary":"morning update"`) {
			t.Fatalf("body = %q", gotBody)
		}
		content := resp.GetResult().AsMap()["content"].(string)
		if strings.Contains(content, bearerSecret) {
			t.Fatalf("response leaked bearer secret: %q", content)
		}
		if !strings.Contains(content, "WEBHOOK_RESPONSE") {
			t.Fatalf("response was not framed: %q", content)
		}

		// Audit row recorded with succeeded status and no secret/payload.
		last := audit.rows[len(audit.rows)-1]
		if last.action != "webhook.triggered" || last.payload["status"] != "succeeded" {
			t.Fatalf("unexpected audit row: %+v", last)
		}
		rawAudit, _ := json.Marshal(last.payload)
		if strings.Contains(string(rawAudit), bearerSecret) || strings.Contains(string(rawAudit), "morning update") {
			t.Fatalf("audit leaked secret or payload: %s", rawAudit)
		}
	})

	t.Run("standard webhooks HMAC-SHA256 signing", func(t *testing.T) {
		srv, repo, _, _, _ := newWebhookTestServer(t)
		ctx := context.Background()
		rawKey := bytes.Repeat([]byte{0x5a}, 32)
		whsec := webhooksign.SecretPrefix + base64.StdEncoding.EncodeToString(rawKey)
		hook, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
			Name:                "grok_auto",
			DisplayName:         "Grok Automation",
			Endpoint:            "https://hooks.x.ai/automations/auto_1",
			AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC,
			Credential:          whsec,
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		runID := seedConsentedWebhookRun(t, repo, hook)

		var gotID, gotTS, gotSig string
		var gotBody []byte
		srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Header.Get("Authorization") != "" {
				t.Errorf("unexpected Authorization header on HMAC webhook")
			}
			gotID = req.Header.Get("webhook-id")
			gotTS = req.Header.Get("webhook-timestamp")
			gotSig = req.Header.Get("webhook-signature")
			gotBody, _ = io.ReadAll(req.Body)
			return &http.Response{
				StatusCode: http.StatusAccepted,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"queued":true}`)),
			}, nil
		})})

		args, _ := structpb.NewStruct(map[string]any{
			"webhook_name":    "grok_auto",
			"idempotency_key": "msg_custom_42",
			"payload":         map[string]any{"task": "sync"},
		})
		if _, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId:      runID,
			ApprovalId: "appr_hmac",
			ToolName:   ToolTrigger,
			Args:       args,
		}); err != nil {
			t.Fatalf("CallWebhookTool(HMAC): %v", err)
		}
		if gotID != "msg_custom_42" {
			t.Fatalf("webhook-id = %q, want msg_custom_42", gotID)
		}
		tsInt, err := strconv.ParseInt(gotTS, 10, 64)
		if err != nil {
			t.Fatalf("webhook-timestamp = %q: %v", gotTS, err)
		}
		if !webhooksign.Verify(rawKey, gotID, tsInt, gotBody, gotSig) {
			t.Fatalf("invalid Standard Webhooks signature %q", gotSig)
		}
	})

	t.Run("refuses unconsented run, denied approval, SSRF DNS, and redirects", func(t *testing.T) {
		srv, repo, _, approvals, _ := newWebhookTestServer(t)
		ctx := context.Background()
		hook, err := srv.CreateWebhook(ctx, &turingv1.CreateWebhookRequest{
			Name:                "grok_secure",
			DisplayName:         "Grok Secure",
			Endpoint:            "https://hooks.example.com/trigger",
			AuthMode:            turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER,
			Credential:          "secret-token-value-1111",
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}

		// Run without egress decision is refused with PermissionDenied.
		session, err := repo.CreateSession(ctx, "No consent")
		if err != nil {
			t.Fatal(err)
		}
		unconsented, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
			SessionID: session.SessionID, Content: "hi", ContentType: "text",
			AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
		})
		if err != nil {
			t.Fatal(err)
		}
		args, _ := structpb.NewStruct(map[string]any{
			"webhook_name": "grok_secure",
			"payload":      map[string]any{"x": 1},
		})
		if _, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId: unconsented.RunID, ApprovalId: "a1", ToolName: ToolTrigger, Args: args,
		}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("unconsented call = %v, want PermissionDenied", err)
		}

		// Consented run with denied approval never reaches network.
		runID := seedConsentedWebhookRun(t, repo, hook)
		approvals.err = status.Error(codes.PermissionDenied, "approval required")
		if _, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId: runID, ApprovalId: "", ToolName: ToolTrigger, Args: args,
		}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("denied approval = %v, want PermissionDenied", err)
		}

		// Consented run with private DNS resolution is blocked before dialing.
		approvals.err = nil
		srv.SetLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("192.168.1.50")}}, nil
		})
		if _, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId: runID, ApprovalId: "appr_ok", ToolName: ToolTrigger, Args: args,
		}); status.Code(err) != codes.Unavailable || !strings.Contains(err.Error(), "public addresses") {
			t.Fatalf("private DNS call = %v, want Unavailable public-address refusal", err)
		}

		// Redirects are blocked even with custom transport.
		redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://evil.example.com/steal", http.StatusFound)
		}))
		defer redirectServer.Close()
		srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			clone := req.Clone(req.Context())
			clone.URL.Scheme = "http"
			clone.URL.Host = strings.TrimPrefix(redirectServer.URL, "http://")
			return redirectServer.Client().Transport.RoundTrip(clone)
		})})
		if _, err := srv.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
			RunId: runID, ApprovalId: "appr_ok", ToolName: ToolTrigger, Args: args,
		}); status.Code(err) != codes.Unavailable || !strings.Contains(err.Error(), "redirect") {
			t.Fatalf("redirect call = %v, want Unavailable redirect refusal", err)
		}
	})
}
