// Package teams implements Turing's opt-in Microsoft Teams Bot Framework
// direct-message adapter (CHN-TEAMS-001).
//
// Security boundaries:
//   - Zero public HTTP port on the orchestrator: inbound Teams activities arrive
//     ONLY in-process from relaybridge after blindrelay AEAD decryption from a
//     paired CHN-RELAY-001 webhook-ingress peer.
//   - Tenant installation alone grants NOTHING: non-message activities
//     (installationUpdate, conversationUpdate, etc.), team channels, group
//     chats, and unknown Entra users run NO model and store NO message content.
//   - Exact binding match: Entra tenant ID + AAD user object ID + 1:1 personal
//     conversation ID, with optional hub-side Bot Framework RS256 JWT
//     verification against the binding's sealed Entra Bot App/Client ID.
//   - Single-tenant Entra OAuth 2.0 client_credentials token acquisition over
//     SSRF-pinned HTTPS (`https://login.microsoftonline.com/{tenant_id}/oauth2/v2.0/token`,
//     never `/common`), Bot Framework `serviceUrl` pinning against the closed
//     verified Microsoft Bot Framework HTTPS allowlist, strict secret redaction,
//     bounded text/Adaptive Card limits, durable F14/F21 delivery outcomes, and
//     native-app approvals only.
package teams

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultEntraTokenBaseURL  = "https://login.microsoftonline.com"
	botFrameworkTokenScope    = "https://api.botframework.com/.default"
	maxTeamsWebhookBytes      = 256 * 1024
	maxTeamsTokenRespBytes    = 64 * 1024
	maxTeamsConnectorResp     = 64 * 1024
	defaultPollInterval       = 5 * time.Second
	defaultDeliveryLease      = 30 * time.Second
	defaultMaxSendTimeout     = 20 * time.Second
	teamsIngestTimeout        = 5 * time.Second
	teamsOutcomeTimeout       = 5 * time.Second
	credentialErrorBackoff    = 60 * time.Second
	unpinnedServiceURLBackoff = 60 * time.Second
	maxRetryAfterBackoff      = 5 * time.Minute
	tokenEarlyExpiryMargin    = 60 * time.Second
	maxDeliveriesPerDrain     = 16
	MaxTeamsTextRunes         = 4000
	MaxTeamsAdaptiveCardBytes = 28 * 1024
)

// teamsTypedGoneCodes are Bot Connector error codes proving the destination
// personal conversation or user can never receive this delivery (F21).
var teamsTypedGoneCodes = map[string]string{
	"botnotinconversationroster": "teams_bot_not_in_roster",
	"conversationnotfound":       "teams_conversation_not_found",
	"usernotfound":               "teams_user_not_found",
	"tenantnotauthorized":        "teams_tenant_not_authorized",
}

type CredentialSealer interface {
	Open(sealed, boundTo []byte) ([]byte, error)
}

// GatewayClient is the narrow internal channel-gateway RPC surface.
type GatewayClient interface {
	IngestChannelEvent(ctx context.Context, req *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error)
	PollOutboundDeliveries(ctx context.Context, req *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error)
	ReportDeliveryOutcome(ctx context.Context, req *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error)
}

type Options struct {
	TokenBaseURL                  string
	HTTPClient                    *http.Client
	LookupIP                      backendegress.LookupIP
	JWTVerifier                   blindrelay.TeamsJWTVerifier
	AllowInsecureEndpointsForTest bool // test-only for httptest serviceUrl/token URLs
	PollInterval                  time.Duration
	DeliveryLease                 time.Duration
	Now                           func() time.Time
}

type cachedEntraToken struct {
	bindingUpdatedAt string
	accessToken      string
	expiresAt        time.Time
}

type Adapter struct {
	repo              *repository.Repository
	sealer            CredentialSealer
	gateway           GatewayClient
	tokenBaseURL      string
	requireHTTPS      bool
	allowInsecureTest bool
	httpClient        *http.Client
	jwtVerifier       blindrelay.TeamsJWTVerifier
	pollInterval      time.Duration
	deliveryLease     time.Duration
	now               func() time.Time

	tokenMu    sync.Mutex
	tokenCache map[string]cachedEntraToken

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	wakeCh  chan struct{}
}

func NewAdapter(repo *repository.Repository, sealer CredentialSealer, gateway GatewayClient, opts Options) *Adapter {
	lookupIP := opts.LookupIP
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	tokenBase := strings.TrimRight(strings.TrimSpace(opts.TokenBaseURL), "/")
	if tokenBase == "" {
		tokenBase = defaultEntraTokenBaseURL
	}
	requireHTTPS := false
	httpClient := opts.HTTPClient
	if httpClient == nil {
		requireHTTPS = true
		dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		transport := &http.Transport{
			Proxy:                 nil,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          8,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				resolved, err := backendegress.ResolvePublicAddress(ctx, addr, lookupIP)
				if err != nil {
					return nil, err
				}
				return dialer.DialContext(ctx, network, resolved)
			},
		}
		httpClient = backendegress.NoRedirectClient(&http.Client{
			Transport: transport,
			Timeout:   20 * time.Second,
		})
	} else {
		httpClient = backendegress.NoRedirectClient(httpClient)
	}
	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	deliveryLease := opts.DeliveryLease
	if deliveryLease <= 0 {
		deliveryLease = defaultDeliveryLease
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	jwtVerifier := opts.JWTVerifier
	if jwtVerifier == nil && !opts.AllowInsecureEndpointsForTest {
		jwks, err := blindrelay.NewBotFrameworkJWKSSource(blindrelay.BotFrameworkJWKSOptions{
			LookupIP: lookupIP,
			Now:      nowFn,
		})
		if err == nil {
			if verifier, vErr := blindrelay.NewRS256TeamsJWTVerifier(blindrelay.RS256TeamsJWTVerifierOptions{
				Keys: jwks,
				Now:  nowFn,
			}); vErr == nil {
				jwtVerifier = verifier
			}
		}
	}
	return &Adapter{
		repo:              repo,
		sealer:            sealer,
		gateway:           gateway,
		tokenBaseURL:      tokenBase,
		requireHTTPS:      requireHTTPS,
		allowInsecureTest: opts.AllowInsecureEndpointsForTest,
		httpClient:        httpClient,
		jwtVerifier:       jwtVerifier,
		pollInterval:      pollInterval,
		deliveryLease:     deliveryLease,
		now:               nowFn,
		tokenCache:        make(map[string]cachedEntraToken),
		wakeCh:            make(chan struct{}, 1),
	}
}

func (a *Adapter) Start(parent context.Context) {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	a.cancel = cancel
	a.done = done
	a.running = true
	a.mu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(a.pollInterval)
		defer ticker.Stop()
		if err := a.DeliverPendingOnce(ctx); err != nil && ctx.Err() == nil {
			log.Printf("teams: initial delivery drain: %v", err)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-a.wakeCh:
				if err := a.DeliverPendingOnce(ctx); err != nil && ctx.Err() == nil {
					log.Printf("teams: delivery drain: %v", err)
				}
			case <-ticker.C:
				if err := a.DeliverPendingOnce(ctx); err != nil && ctx.Err() == nil {
					log.Printf("teams: delivery drain: %v", err)
				}
			}
		}
	}()
}

func (a *Adapter) Stop() {
	a.mu.Lock()
	if !a.running {
		a.mu.Unlock()
		return
	}
	cancel := a.cancel
	done := a.done
	a.running = false
	a.cancel = nil
	a.done = nil
	a.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (a *Adapter) Refresh() {
	select {
	case a.wakeCh <- struct{}{}:
	default:
	}
}

// WebhookHandler returns the in-process HTTP handler invoked strictly by
// relaybridge after blindrelay AEAD decryption (never bound to a public port).
func (a *Adapter) WebhookHandler() http.Handler {
	return http.HandlerFunc(a.HandleWebhookHTTP)
}

type teamsActivity struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Timestamp  string `json:"timestamp"`
	ChannelID  string `json:"channelId"`
	ServiceURL string `json:"serviceUrl"`
	Text       string `json:"text"`
	From       struct {
		ID          string `json:"id"`
		AADObjectID string `json:"aadObjectId"`
	} `json:"from"`
	Conversation struct {
		ID               string `json:"id"`
		ConversationType string `json:"conversationType"`
		IsGroup          bool   `json:"isGroup"`
		TenantID         string `json:"tenantId"`
	} `json:"conversation"`
	ChannelData struct {
		Tenant struct {
			ID string `json:"id"`
		} `json:"tenant"`
	} `json:"channelData"`
}

func (a *Adapter) HandleWebhookHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = io.WriteString(w, `{"error":"method_not_allowed"}`)
		return
	}
	if a.sealer == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":"credentials_unconfigured"}`)
		return
	}
	// Fail closed: never process Teams activities without a configured Bot
	// Framework JWT verifier at the home hub.
	if a.jwtVerifier == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":"jwt_verifier_unconfigured"}`)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxTeamsWebhookBytes+1))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"read_failed"}`)
		return
	}
	if len(body) == 0 || len(body) > maxTeamsWebhookBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = io.WriteString(w, `{"error":"payload_too_large"}`)
		return
	}

	act, err := boundedjson.DecodeValue[teamsActivity](bytes.NewReader(body), maxTeamsWebhookBytes)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_json"}`)
		return
	}

	// CHN-TEAMS-001: tenant installation (installationUpdate), roster updates,
	// typing indicators, and invokes grant NOTHING and run NO model.
	if !strings.EqualFold(strings.TrimSpace(act.Type), "message") {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ignored"}`)
		return
	}
	if !strings.EqualFold(strings.TrimSpace(act.ChannelID), "msteams") {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ignored"}`)
		return
	}

	serviceURL, err := a.validateServiceURL(act.ServiceURL)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":"invalid_service_url"}`)
		return
	}

	tenantID, ok := extractConsistentTenantID(act)
	if !ok {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"rejected"}`)
		return
	}
	senderAAD := strings.ToLower(strings.TrimSpace(act.From.AADObjectID))
	convID := strings.TrimSpace(act.Conversation.ID)
	convType := strings.ToLower(strings.TrimSpace(act.Conversation.ConversationType))
	actID := strings.TrimSpace(act.ID)
	if actID == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"missing_activity_id"}`)
		return
	}

	// Group chats and team channels are strictly refused before any storage or
	// model invocation.
	if act.Conversation.IsGroup || convType != "personal" {
		ingestCtx, cancel := context.WithTimeout(r.Context(), teamsIngestTimeout)
		defer cancel()
		_, _ = a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
			Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
			WorkspaceId:     tenantID,
			SenderUserId:    senderAAD,
			ChannelId:       convID,
			ChannelType:     "group",
			PlatformEventId: actID,
			MessageText:     "[group]",
		})
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"rejected"}`)
		return
	}

	// Hub-side defense-in-depth JWT check (mandatory; nil verifier already
	// failed closed above): require a valid Bot Framework Bearer JWT matching
	// either the exact binding's sealed Entra App ID (when bound) or an active
	// Teams binding's Entra App ID before reaching ChannelService.
	binding, lookupErr := a.repo.GetActiveChannelBindingByTarget(
		r.Context(), repository.ChannelPlatformTeams, tenantID, senderAAD, convID,
	)
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if authHeader == "" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid_jwt"}`)
		return
	}
	if lookupErr == nil {
		if !a.verifyJWTForBinding(r.Context(), binding.BindingID, authHeader, serviceURL) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"invalid_jwt"}`)
			return
		}
	} else if !a.verifyJWTForAnyActiveBinding(r.Context(), authHeader, serviceURL) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid_jwt"}`)
		return
	}

	text := strings.TrimSpace(act.Text)
	if text == "" {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ignored"}`)
		return
	}

	var eventTS *timestamppb.Timestamp
	if parsedTS, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(act.Timestamp)); parseErr == nil {
		eventTS = timestamppb.New(parsedTS.UTC())
	}

	ingestCtx, cancel := context.WithTimeout(r.Context(), teamsIngestTimeout)
	defer cancel()
	resp, err := a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		WorkspaceId:     tenantID,
		SenderUserId:    senderAAD,
		ChannelId:       convID,
		ChannelType:     "personal",
		PlatformEventId: actID,
		MessageText:     text,
		EventTimestamp:  eventTS,
	})
	if err != nil {
		log.Printf("teams: ingest activity %s failed: %v", actID, err)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":"ingest_failed"}`)
		return
	}

	if lookupErr == nil && (resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED ||
		resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE) {
		a.pinBindingServiceURL(r.Context(), binding, serviceURL)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, `{"status":"ok"}`)
}

func (a *Adapter) verifyJWTForBinding(ctx context.Context, bindingID, authHeader, serviceURL string) bool {
	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, bindingID)
	if err != nil {
		return false
	}
	appIDBytes, err := a.sealer.Open(sealed.AppTokenCiphertext, []byte(bindingID+":app"))
	if err != nil {
		return false
	}
	appID := string(appIDBytes)
	zeroBytes(appIDBytes)
	_, err = a.jwtVerifier.Verify(ctx, authHeader, appID, serviceURL)
	return err == nil
}

func (a *Adapter) verifyJWTForAnyActiveBinding(ctx context.Context, authHeader, serviceURL string) bool {
	bindings, err := a.repo.ListActiveChannelBindingsByPlatform(ctx, repository.ChannelPlatformTeams)
	if err != nil {
		return false
	}
	for _, b := range bindings {
		if a.verifyJWTForBinding(ctx, b.BindingID, authHeader, serviceURL) {
			return true
		}
	}
	return false
}

func extractConsistentTenantID(act teamsActivity) (string, bool) {
	cd := strings.ToLower(strings.TrimSpace(act.ChannelData.Tenant.ID))
	conv := strings.ToLower(strings.TrimSpace(act.Conversation.TenantID))
	if cd != "" && conv != "" && cd != conv {
		return "", false
	}
	if cd != "" {
		return cd, true
	}
	if conv != "" {
		return conv, true
	}
	return "", false
}

func (a *Adapter) validateServiceURL(raw string) (string, error) {
	if a.allowInsecureTest {
		trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
		parsed, err := url.Parse(trimmed)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", blindrelay.ErrTeamsServiceURLBad
		}
		return trimmed, nil
	}
	return blindrelay.ValidateTeamsServiceURL(raw)
}

func (a *Adapter) pinBindingServiceURL(ctx context.Context, binding repository.ChannelBinding, serviceURL string) {
	snap := map[string]any{}
	_ = json.Unmarshal([]byte(binding.ScopeSnapshotJSON), &snap)
	if existing, _ := snap["teams_service_url"].(string); existing != serviceURL {
		snap["teams_service_url"] = serviceURL
		encoded, err := json.Marshal(snap)
		if err != nil {
			return
		}
		if err := a.repo.UpdateChannelBindingScopeSnapshot(ctx, binding.BindingID, string(encoded)); err != nil {
			log.Printf("teams: pin serviceUrl for binding %s failed: %v", binding.BindingID, err)
			return
		}
	}
	if _, err := a.repo.WakeDeferredChannelDeliveries(ctx, binding.BindingID, a.now().UTC()); err != nil {
		log.Printf("teams: wake deferred deliveries for %s: %v", binding.BindingID, err)
	}
	a.Refresh()
}

func pinnedServiceURLFromScope(scopeJSON string) string {
	var snap struct {
		ServiceURL string `json:"teams_service_url"`
	}
	if json.Unmarshal([]byte(scopeJSON), &snap) != nil {
		return ""
	}
	return strings.TrimSpace(snap.ServiceURL)
}

// ValidateAdaptiveCardPayload validates a Teams Adaptive Card JSON payload
// against Microsoft's 28 KiB ceiling and refuses interactive Action.Submit /
// Action.Execute approval actions (native-app approvals only, CHN-TEAMS-001).
func ValidateAdaptiveCardPayload(cardJSON []byte) error {
	if len(cardJSON) == 0 || len(cardJSON) > MaxTeamsAdaptiveCardBytes {
		return fmt.Errorf("adaptive card payload must be 1..%d bytes", MaxTeamsAdaptiveCardBytes)
	}
	var root map[string]any
	if err := json.Unmarshal(cardJSON, &root); err != nil {
		return errors.New("adaptive card must be valid JSON")
	}
	if t, _ := root["type"].(string); t != "AdaptiveCard" {
		return errors.New(`adaptive card root must have "type": "AdaptiveCard"`)
	}
	if hasInteractiveCardAction(root) {
		return errors.New("adaptive card interactive actions (Action.Submit/Action.Execute) are forbidden; approvals stay in Turing's native app")
	}
	return nil
}

func hasInteractiveCardAction(v any) bool {
	switch node := v.(type) {
	case map[string]any:
		if t, ok := node["type"].(string); ok {
			if strings.EqualFold(t, "Action.Submit") || strings.EqualFold(t, "Action.Execute") {
				return true
			}
		}
		for _, child := range node {
			if hasInteractiveCardAction(child) {
				return true
			}
		}
	case []any:
		for _, child := range node {
			if hasInteractiveCardAction(child) {
				return true
			}
		}
	}
	return false
}

// DeliverPendingOnce claims and sends pending Microsoft Teams outbound
// deliveries one at a time.
func (a *Adapter) DeliverPendingOnce(ctx context.Context) error {
	if a.sealer == nil {
		return nil
	}
	for range maxDeliveriesPerDrain {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		polled, err := a.gateway.PollOutboundDeliveries(ctx, &turingv1.PollOutboundDeliveriesRequest{
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
			Limit:    1,
			LeaseMs:  a.deliveryLease.Milliseconds(),
		})
		if err != nil {
			return err
		}
		items := polled.GetDeliveries()
		if len(items) == 0 {
			return nil
		}
		a.deliverOneClaimed(ctx, items[0])
	}
	return nil
}

func (a *Adapter) reportOutcomeDetached(req *turingv1.ReportDeliveryOutcomeRequest) {
	reportCtx, cancel := context.WithTimeout(context.Background(), teamsOutcomeTimeout)
	defer cancel()
	if _, err := a.gateway.ReportDeliveryOutcome(reportCtx, req); err != nil {
		log.Printf("teams: report outcome for delivery %s failed: %v", req.GetDeliveryId(), err)
	}
}

func (a *Adapter) deliverOneClaimed(ctx context.Context, claimed *turingv1.ClaimedChannelDelivery) {
	delivery := claimed.GetDelivery()
	if delivery == nil {
		return
	}
	if ctx.Err() != nil {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId:   delivery.GetDeliveryId(),
			Generation:   delivery.GetGeneration(),
			ClaimToken:   claimed.GetClaimToken(),
			Outcome:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode:   "adapter_stopping",
			RetryAfterMs: 1000,
		})
		return
	}

	binding, err := a.repo.GetChannelBinding(ctx, delivery.GetBindingId())
	if err != nil || binding.Status != repository.ChannelBindingStatusActive {
		a.evictToken(delivery.GetBindingId())
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "binding_revoked",
		})
		return
	}

	rawServiceURL := pinnedServiceURLFromScope(binding.ScopeSnapshotJSON)
	if rawServiceURL == "" {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId:   delivery.GetDeliveryId(),
			Generation:   delivery.GetGeneration(),
			ClaimToken:   claimed.GetClaimToken(),
			Outcome:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode:   "teams_service_url_unpinned",
			RetryAfterMs: unpinnedServiceURLBackoff.Milliseconds(),
		})
		return
	}
	serviceURL, err := a.validateServiceURL(rawServiceURL)
	if err != nil {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId:   delivery.GetDeliveryId(),
			Generation:   delivery.GetGeneration(),
			ClaimToken:   claimed.GetClaimToken(),
			Outcome:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode:   "invalid_service_url",
			RetryAfterMs: unpinnedServiceURLBackoff.Milliseconds(),
		})
		return
	}

	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, delivery.GetBindingId())
	if err != nil {
		a.evictToken(delivery.GetBindingId())
		if errors.Is(err, repository.ErrChannelBindingNotFound) || errors.Is(err, repository.ErrChannelBindingRevoked) {
			a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
				DeliveryId: delivery.GetDeliveryId(),
				Generation: delivery.GetGeneration(),
				ClaimToken: claimed.GetClaimToken(),
				Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
				ReasonCode: "binding_revoked",
			})
			return
		}
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "token_read_failed",
		})
		return
	}

	appIDBytes, err := a.sealer.Open(sealed.AppTokenCiphertext, []byte(delivery.GetBindingId()+":app"))
	if err != nil {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "token_unreadable",
		})
		return
	}
	defer zeroBytes(appIDBytes)

	clientSecretBytes, err := a.sealer.Open(sealed.BotTokenCiphertext, []byte(delivery.GetBindingId()+":bot"))
	if err != nil {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "token_unreadable",
		})
		return
	}
	defer zeroBytes(clientSecretBytes)

	bearerToken, tokenErr := a.getOrFetchEntraToken(ctx, binding.BindingID, binding.UpdatedAt, binding.WorkspaceID, string(appIDBytes), string(clientSecretBytes))
	if tokenErr != nil {
		outcomeKind := turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE
		reason := "entra_token_fetch_failed"
		var retryAfter time.Duration
		if errors.Is(tokenErr, errEntraInvalidCredentials) {
			outcomeKind = turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED
			reason = "invalid_credentials"
			retryAfter = credentialErrorBackoff
		}
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId:   delivery.GetDeliveryId(),
			Generation:   delivery.GetGeneration(),
			ClaimToken:   claimed.GetClaimToken(),
			Outcome:      outcomeKind,
			ReasonCode:   reason,
			RetryAfterMs: retryAfter.Milliseconds(),
		})
		return
	}

	current, err := a.repo.IsChannelDeliveryClaimCurrent(ctx, delivery.GetDeliveryId(), delivery.GetGeneration(), claimed.GetClaimToken(), a.now().UTC())
	if err != nil || !current {
		return
	}

	outcome := a.SendMessage(ctx, serviceURL, bearerToken, claimed.GetDmChannelId(), delivery.GetPayloadText())
	if outcome.ReasonCode == "invalid_credentials" {
		a.evictToken(binding.BindingID)
	}
	a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
		DeliveryId:        delivery.GetDeliveryId(),
		Generation:        delivery.GetGeneration(),
		ClaimToken:        claimed.GetClaimToken(),
		Outcome:           outcome.Kind,
		PlatformMessageId: outcome.MessageID,
		ReasonCode:        outcome.ReasonCode,
		RetryAfterMs:      outcome.RetryAfter.Milliseconds(),
	})
}

var errEntraInvalidCredentials = errors.New("entra client credentials rejected")

func (a *Adapter) evictToken(bindingID string) {
	a.tokenMu.Lock()
	delete(a.tokenCache, bindingID)
	a.tokenMu.Unlock()
}

func (a *Adapter) getOrFetchEntraToken(ctx context.Context, bindingID, updatedAt, tenantID, clientID, clientSecret string) (string, error) {
	now := a.now().UTC()
	a.tokenMu.Lock()
	if cached, ok := a.tokenCache[bindingID]; ok && cached.bindingUpdatedAt == updatedAt && now.Before(cached.expiresAt) {
		tok := cached.accessToken
		a.tokenMu.Unlock()
		return tok, nil
	}
	a.tokenMu.Unlock()

	tokenURL := a.tokenBaseURL + "/" + url.PathEscape(tenantID) + "/oauth2/v2.0/token"
	parsed, err := url.Parse(tokenURL)
	if err != nil || parsed.Host == "" {
		return "", errors.New("invalid Entra token URL")
	}
	if a.requireHTTPS && !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("entra token URL must use HTTPS")
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"scope":         {botFrameworkTokenScope},
	}
	reqCtx, cancel := context.WithTimeout(ctx, a.sendTimeout())
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", errors.New("build Entra token request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		log.Printf("teams: Entra token POST failed: %s", RedactSecrets(err.Error(), clientSecret))
		return "", errors.New("entra token transport error")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", errEntraInvalidCredentials
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("entra token HTTP %d", resp.StatusCode)
	}
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	tokenResp, err = boundedjson.DecodeValue[struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}](resp.Body, maxTeamsTokenRespBytes)
	if err != nil || strings.TrimSpace(tokenResp.AccessToken) == "" {
		return "", errors.New("malformed Entra token response")
	}
	ttl := time.Duration(tokenResp.ExpiresIn) * time.Second
	if ttl <= tokenEarlyExpiryMargin {
		ttl = 5 * time.Minute
	} else {
		ttl -= tokenEarlyExpiryMargin
	}
	exp := a.now().UTC().Add(ttl)

	a.tokenMu.Lock()
	a.tokenCache[bindingID] = cachedEntraToken{
		bindingUpdatedAt: updatedAt,
		accessToken:      tokenResp.AccessToken,
		expiresAt:        exp,
	}
	a.tokenMu.Unlock()
	return tokenResp.AccessToken, nil
}

type SendMessageOutcome struct {
	Kind       turingv1.ChannelDeliveryOutcomeKind
	MessageID  string
	ReasonCode string
	RetryAfter time.Duration
}

type connectorResponse struct {
	ID    string `json:"id"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a *Adapter) sendTimeout() time.Duration {
	t := (a.deliveryLease * 2) / 3
	if t > defaultMaxSendTimeout {
		t = defaultMaxSendTimeout
	}
	if t < time.Second {
		t = time.Second
	}
	return t
}

// SendMessage posts a plain-text message activity to the pinned Microsoft Bot
// Framework serviceUrl for the bound 1:1 personal conversation.
func (a *Adapter) SendMessage(ctx context.Context, serviceURL, bearerToken, conversationID, text string) SendMessageOutcome {
	return a.postActivity(ctx, serviceURL, bearerToken, conversationID, map[string]any{
		"type":       "message",
		"textFormat": "plain",
		"text":       text,
	})
}

// SendAdaptiveCard validates cardJSON against Microsoft's 28 KiB ceiling and
// forbids interactive Action.Submit/Action.Execute approval actions before
// posting a read-only Adaptive Card attachment to the pinned personal DM.
func (a *Adapter) SendAdaptiveCard(ctx context.Context, serviceURL, bearerToken, conversationID string, cardJSON []byte) SendMessageOutcome {
	if err := ValidateAdaptiveCardPayload(cardJSON); err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "invalid_adaptive_card",
		}
	}
	var card any
	if err := json.Unmarshal(cardJSON, &card); err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "invalid_adaptive_card",
		}
	}
	return a.postActivity(ctx, serviceURL, bearerToken, conversationID, map[string]any{
		"type": "message",
		"attachments": []map[string]any{
			{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"content":     card,
			},
		},
	})
}

func (a *Adapter) postActivity(ctx context.Context, serviceURL, bearerToken, conversationID string, activity map[string]any) SendMessageOutcome {
	sendCtx, cancel := context.WithTimeout(ctx, a.sendTimeout())
	defer cancel()

	normService, err := a.validateServiceURL(serviceURL)
	if err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "invalid_service_url",
			RetryAfter: unpinnedServiceURLBackoff,
		}
	}
	endpoint := normService + "/v3/conversations/" + url.PathEscape(conversationID) + "/activities"
	body, err := json.Marshal(activity)
	if err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "encode_failed",
		}
	}

	var wroteRequest atomic.Bool
	traceCtx := httptrace.WithClientTrace(sendCtx, &httptrace.ClientTrace{
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				wroteRequest.Store(true)
			}
		},
	})
	req, err := http.NewRequestWithContext(traceCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "build_request_failed",
		}
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		log.Printf("teams: Bot Connector POST failed: %s", RedactSecrets(err.Error(), bearerToken))
		if wroteRequest.Load() {
			return SendMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
				ReasonCode: "transport_error_after_write",
			}
		}
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "transport_error_before_write",
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "http_429",
			RetryAfter: parseRetryAfterHeader(resp.Header.Get("Retry-After"), 15*time.Second),
		}
	}
	if resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "invalid_credentials",
			RetryAfter: credentialErrorBackoff,
		}
	}
	if resp.StatusCode >= 500 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		if wroteRequest.Load() {
			return SendMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
				ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
			}
		}
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
		}
	}

	decoded, err := boundedjson.DecodeValue[connectorResponse](resp.Body, maxTeamsConnectorResp)
	if err != nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return SendMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
				ReasonCode: "malformed_response_after_200",
			}
		}
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
		}
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return SendMessageOutcome{
			Kind:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_SENT,
			MessageID: strings.TrimSpace(decoded.ID),
		}
	}
	if decoded.Error != nil {
		if reason, gone := teamsTypedGoneCodes[strings.ToLower(strings.TrimSpace(decoded.Error.Code))]; gone {
			return SendMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE,
				ReasonCode: reason,
			}
		}
	}
	if resp.StatusCode == http.StatusForbidden {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "http_403_forbidden",
			RetryAfter: credentialErrorBackoff,
		}
	}
	return SendMessageOutcome{
		Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
		ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
	}
}

func parseRetryAfterHeader(header string, fallback time.Duration) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && secs > 0 {
		d := time.Duration(secs) * time.Second
		if d > maxRetryAfterBackoff {
			return maxRetryAfterBackoff
		}
		return d
	}
	return fallback
}

// RedactSecrets scrubs Entra client secrets and bearer tokens from diagnostic text.
func RedactSecrets(s string, secrets ...string) string {
	out := s
	for _, secret := range secrets {
		if secret != "" {
			out = strings.ReplaceAll(out, secret, "[REDACTED]")
		}
	}
	return out
}

func zeroBytes(buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
}
