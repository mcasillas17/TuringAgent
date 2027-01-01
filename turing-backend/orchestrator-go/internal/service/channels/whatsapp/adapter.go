// Package whatsapp implements Turing's opt-in WhatsApp Cloud API direct-message
// adapter (CHN-WA-001).
//
// Security boundaries:
//   - Zero public HTTP port on the orchestrator: inbound webhooks arrive ONLY
//     in-process from relaybridge after blindrelay AEAD decryption from a
//     paired CHN-RELAY-001 webhook-ingress peer.
//   - Hub-side defense-in-depth: every inbound webhook POST is verified with
//     X-Hub-Signature-256 against the active binding's sealed Meta App Secret
//     before parsing or forwarding to ChannelService.
//   - Exact owner phone number (wa_id) + Meta phone_number_id binding. Unknown
//     numbers, group/broadcast payloads, status updates, and media payloads
//     run NO model, store NO message content, and never fetch remote media.
//   - Outbound messages go over SSRF-pinned HTTPS to graph.facebook.com with
//     TLS >= 1.2, NoRedirectClient, strict token redaction, 24-hour customer
//     service window tracking, and F14/F21 durable delivery outcomes.
//   - Honest custody boundary: Meta Business Cloud API processes DM traffic;
//     Turing never claims consumer end-to-end encryption to Turing.
//   - Approvals stay strictly in Turing's native app.
package whatsapp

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
	defaultGraphAPIBaseURL  = "https://graph.facebook.com/v21.0"
	maxWhatsAppWebhookBytes = 256 * 1024
	maxGraphAPIRespBytes    = 64 * 1024
	defaultPollInterval     = 5 * time.Second
	defaultDeliveryLease    = 30 * time.Second
	defaultMaxSendTimeout   = 20 * time.Second
	whatsAppIngestTimeout   = 5 * time.Second
	whatsAppOutcomeTimeout  = 5 * time.Second
	credentialErrorBackoff  = 60 * time.Second
	windowExpiredBackoff    = 5 * time.Minute
	maxRetryAfterBackoff    = 5 * time.Minute
	maxDeliveriesPerDrain   = 16
	CustomerServiceWindow   = 24 * time.Hour
	MaxWhatsAppTextRunes    = 4096
)

// whatsappTypedGoneCodes is the closed set of Meta Cloud API error codes that
// prove the bound destination itself can never receive messages (F21 typed
// gone). Fixable configuration/registration/allow-list errors (131030, 133010)
// and unsupported-type errors (131051) are deliberately excluded so operator
// fixes recover queued replies instead of permanently wiping them.
var whatsappTypedGoneCodes = map[int]string{
	131021: "whatsapp_recipient_is_sender",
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
	APIBaseURL         string
	HTTPClient         *http.Client
	LookupIP           backendegress.LookupIP
	PollInterval       time.Duration
	DeliveryLease      time.Duration
	OnAttentionChanged func()
	Now                func() time.Time
}

type Adapter struct {
	repo               *repository.Repository
	sealer             CredentialSealer
	gateway            GatewayClient
	apiBaseURL         string
	requireHTTPS       bool
	httpClient         *http.Client
	pollInterval       time.Duration
	deliveryLease      time.Duration
	onAttentionChanged func()
	now                func() time.Time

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
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = defaultGraphAPIBaseURL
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
	return &Adapter{
		repo:               repo,
		sealer:             sealer,
		gateway:            gateway,
		apiBaseURL:         apiBase,
		requireHTTPS:       requireHTTPS,
		httpClient:         httpClient,
		pollInterval:       pollInterval,
		deliveryLease:      deliveryLease,
		onAttentionChanged: opts.OnAttentionChanged,
		now:                nowFn,
		wakeCh:             make(chan struct{}, 1),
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
			log.Printf("whatsapp: initial delivery drain: %v", err)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-a.wakeCh:
				if err := a.DeliverPendingOnce(ctx); err != nil && ctx.Err() == nil {
					log.Printf("whatsapp: delivery drain: %v", err)
				}
			case <-ticker.C:
				if err := a.DeliverPendingOnce(ctx); err != nil && ctx.Err() == nil {
					log.Printf("whatsapp: delivery drain: %v", err)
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

type webhookPayload struct {
	Object string         `json:"object"`
	Entry  []webhookEntry `json:"entry"`
}

type webhookEntry struct {
	ID      string          `json:"id"`
	Changes []webhookChange `json:"changes"`
}

type webhookChange struct {
	Field string             `json:"field"`
	Value webhookChangeValue `json:"value"`
}

type webhookChangeValue struct {
	MessagingProduct string           `json:"messaging_product"`
	Metadata         webhookMetadata  `json:"metadata"`
	Messages         []webhookMessage `json:"messages"`
	Statuses         []webhookStatus  `json:"statuses"`
}

type webhookMetadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

type webhookMessage struct {
	From      string `json:"from"`
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	GroupID   string `json:"group_id"`
	Text      *struct {
		Body string `json:"body"`
	} `json:"text"`
}

type webhookStatus struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	RecipientID string `json:"recipient_id"`
	Errors      []struct {
		Code  int    `json:"code"`
		Title string `json:"title"`
	} `json:"errors"`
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
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWhatsAppWebhookBytes+1))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"read_failed"}`)
		return
	}
	if len(body) == 0 || len(body) > maxWhatsAppWebhookBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = io.WriteString(w, `{"error":"payload_too_large"}`)
		return
	}
	sigHeader := strings.TrimSpace(r.Header.Get("X-Hub-Signature-256"))
	if sigHeader == "" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"signature_missing"}`)
		return
	}

	// Defense-in-depth at the home hub: verify X-Hub-Signature-256 against
	// active WhatsApp bindings' sealed Meta App Secrets before parsing or
	// accepting any message.
	verifiedBindingsByPhone, err := a.verifySignatureAgainstActiveBindings(r.Context(), sigHeader, body)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":"binding_lookup_failed"}`)
		return
	}
	if len(verifiedBindingsByPhone) == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid_signature"}`)
		return
	}

	payload, err := boundedjson.DecodeValue[webhookPayload](bytes.NewReader(body), maxWhatsAppWebhookBytes)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_json"}`)
		return
	}
	if payload.Object != "whatsapp_business_account" {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ignored"}`)
		return
	}

	acceptedBindings := make(map[string]struct{})
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" || change.Value.MessagingProduct != "whatsapp" {
				continue
			}
			phoneNumberID := strings.TrimSpace(change.Value.Metadata.PhoneNumberID)
			matchedBindings, ok := verifiedBindingsByPhone[phoneNumberID]
			if !ok {
				// Never allow a signature from Binding A to inject messages for Binding B.
				continue
			}
			// Reconcile asynchronous Meta delivery failures (statuses[].status == "failed")
			// against previously sent ledger rows without running any model.
			for _, st := range change.Value.Statuses {
				if strings.EqualFold(strings.TrimSpace(st.Status), "failed") && strings.TrimSpace(st.ID) != "" {
					reasonCode := "whatsapp_status_failed"
					if len(st.Errors) > 0 && st.Errors[0].Code > 0 {
						reasonCode = fmt.Sprintf("whatsapp_status_failed_%d", st.Errors[0].Code)
					}
					for _, bindingID := range matchedBindings {
						_, updated, attentionChanged, markErr := a.repo.MarkSentChannelDeliveryFailed(
							r.Context(), bindingID, strings.TrimSpace(st.ID), reasonCode, a.now().UTC(),
						)
						if markErr != nil {
							log.Printf("whatsapp: reconcile failed status %s: %v", st.ID, markErr)
							continue
						}
						if updated && attentionChanged && a.onAttentionChanged != nil {
							a.onAttentionChanged()
						}
					}
				}
			}
			for _, msg := range change.Value.Messages {
				if acceptedBindingID := a.ingestOneMessage(r.Context(), phoneNumberID, msg); acceptedBindingID != "" {
					acceptedBindings[acceptedBindingID] = struct{}{}
				}
			}
		}
	}

	if len(acceptedBindings) > 0 {
		// Inbound owner message reopens the 24-hour customer service window;
		// move any window-deferred deliveries to now so queued replies drain
		// immediately instead of stalling behind backoff.
		nowUTC := a.now().UTC()
		for bindingID := range acceptedBindings {
			if _, wakeErr := a.repo.WakeDeferredChannelDeliveries(r.Context(), bindingID, nowUTC); wakeErr != nil {
				log.Printf("whatsapp: wake deferred deliveries for %s: %v", bindingID, wakeErr)
			}
		}
		a.Refresh()
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, `{"status":"ok"}`)
}

func (a *Adapter) verifySignatureAgainstActiveBindings(ctx context.Context, sigHeader string, body []byte) (map[string][]string, error) {
	bindings, err := a.repo.ListActiveChannelBindingsByPlatform(ctx, repository.ChannelPlatformWhatsApp)
	if err != nil {
		return nil, err
	}
	verified := make(map[string][]string)
	for _, b := range bindings {
		sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, b.BindingID)
		if err != nil {
			continue
		}
		secretBytes, err := a.sealer.Open(sealed.SigningSecretCiphertext, []byte(b.BindingID+":signing"))
		if err != nil {
			continue
		}
		sigErr := blindrelay.VerifyWhatsAppSignature(string(secretBytes), sigHeader, body)
		zeroBytes(secretBytes)
		if sigErr == nil {
			verified[b.WorkspaceID] = append(verified[b.WorkspaceID], b.BindingID)
		}
	}
	return verified, nil
}

func (a *Adapter) ingestOneMessage(parent context.Context, phoneNumberID string, msg webhookMessage) string {
	msgID := strings.TrimSpace(msg.ID)
	sender := strings.TrimSpace(msg.From)
	if msgID == "" || sender == "" {
		return ""
	}

	// Non-text media/interactive/reaction/location messages never trigger
	// remote media downloads or model turns (CHN-WA-001).
	if strings.TrimSpace(msg.GroupID) != "" {
		ingestCtx, cancel := context.WithTimeout(parent, whatsAppIngestTimeout)
		defer cancel()
		_, _ = a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
			Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
			WorkspaceId:     phoneNumberID,
			SenderUserId:    sender,
			ChannelId:       strings.TrimSpace(msg.GroupID),
			ChannelType:     "group",
			PlatformEventId: msgID,
			MessageText:     "[group]",
		})
		return ""
	}
	if strings.ToLower(strings.TrimSpace(msg.Type)) != "text" || msg.Text == nil {
		return ""
	}
	text := strings.TrimSpace(msg.Text.Body)
	if text == "" {
		return ""
	}

	var eventTS *timestamppb.Timestamp
	if tsSec, err := strconv.ParseInt(strings.TrimSpace(msg.Timestamp), 10, 64); err == nil && tsSec > 0 {
		eventTS = timestamppb.New(time.Unix(tsSec, 0).UTC())
	}

	ingestCtx, cancel := context.WithTimeout(parent, whatsAppIngestTimeout)
	defer cancel()
	resp, err := a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		WorkspaceId:     phoneNumberID,
		SenderUserId:    sender,
		ChannelId:       sender,
		ChannelType:     "dm",
		PlatformEventId: msgID,
		MessageText:     text,
		EventTimestamp:  eventTS,
	})
	if err != nil {
		log.Printf("whatsapp: ingest event %s failed: %v", msgID, err)
		return ""
	}
	if resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED ||
		resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE {
		return resp.GetBindingId()
	}
	return ""
}

// DeliverPendingOnce claims and sends pending WhatsApp outbound deliveries one
// at a time so no delivery expires its lease behind a slow send.
func (a *Adapter) DeliverPendingOnce(ctx context.Context) error {
	if a.sealer == nil {
		return nil
	}
	for range maxDeliveriesPerDrain {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		polled, err := a.gateway.PollOutboundDeliveries(ctx, &turingv1.PollOutboundDeliveriesRequest{
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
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
	reportCtx, cancel := context.WithTimeout(context.Background(), whatsAppOutcomeTimeout)
	defer cancel()
	if _, err := a.gateway.ReportDeliveryOutcome(reportCtx, req); err != nil {
		log.Printf("whatsapp: report outcome for delivery %s failed: %v", req.GetDeliveryId(), err)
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
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "binding_revoked",
		})
		return
	}

	// CHN-WA-001: fail closed on Meta's 24-hour customer service messaging
	// window. If no recent inbound owner message exists (new binding, aged past
	// 24 hours, pruned past 7 days, or lookup error), defer honestly until the
	// owner messages again to reopen the window rather than sending an
	// out-of-window message or misrepresenting a template ping as the reply.
	lastInbound, found, windowErr := a.repo.LatestChannelInboundEventTime(ctx, binding.BindingID)
	if windowErr != nil || !found || a.now().UTC().Sub(lastInbound) > CustomerServiceWindow {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId:   delivery.GetDeliveryId(),
			Generation:   delivery.GetGeneration(),
			ClaimToken:   claimed.GetClaimToken(),
			Outcome:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode:   "whatsapp_window_expired",
			RetryAfterMs: windowExpiredBackoff.Milliseconds(),
		})
		return
	}

	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, delivery.GetBindingId())
	if err != nil {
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
	accessToken, err := a.sealer.Open(sealed.BotTokenCiphertext, []byte(delivery.GetBindingId()+":bot"))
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
	defer zeroBytes(accessToken)

	current, err := a.repo.IsChannelDeliveryClaimCurrent(ctx, delivery.GetDeliveryId(), delivery.GetGeneration(), claimed.GetClaimToken(), a.now().UTC())
	if err != nil || !current {
		return
	}

	outcome := a.SendMessage(ctx, string(accessToken), claimed.GetWorkspaceId(), claimed.GetDmChannelId(), delivery.GetPayloadText())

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

type SendMessageOutcome struct {
	Kind       turingv1.ChannelDeliveryOutcomeKind
	MessageID  string
	ReasonCode string
	RetryAfter time.Duration
}

type graphSendResponse struct {
	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
	Error *struct {
		Message      string `json:"message"`
		Type         string `json:"type"`
		Code         int    `json:"code"`
		ErrorSubcode int    `json:"error_subcode"`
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

func (a *Adapter) messagesURL(phoneNumberID string) (string, error) {
	if strings.TrimSpace(phoneNumberID) == "" || strings.ContainsAny(phoneNumberID, "/?#") {
		return "", errors.New("invalid phone_number_id")
	}
	endpoint := a.apiBaseURL + "/" + url.PathEscape(phoneNumberID) + "/messages"
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" {
		return "", errors.New("invalid WhatsApp Graph API endpoint")
	}
	if a.requireHTTPS && !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("whatsapp Graph API endpoint must use HTTPS")
	}
	return endpoint, nil
}

// SendMessage posts a plain-text WhatsApp Cloud API message (link previews
// disabled) and classifies the response into F21 typed delivery outcomes.
func (a *Adapter) SendMessage(ctx context.Context, accessToken, phoneNumberID, recipientWAID, text string) SendMessageOutcome {
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                recipientWAID,
		"type":              "text",
		"text": map[string]any{
			"preview_url": false,
			"body":        text,
		},
	}
	return a.postGraphPayload(ctx, accessToken, phoneNumberID, payload)
}

// SendTemplateMessage posts a pre-approved Meta WhatsApp template message for
// out-of-window re-engagement (CHN-WA-001).
func (a *Adapter) SendTemplateMessage(ctx context.Context, accessToken, phoneNumberID, recipientWAID, templateName, languageCode string) SendMessageOutcome {
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                recipientWAID,
		"type":              "template",
		"template": map[string]any{
			"name":     templateName,
			"language": map[string]any{"code": languageCode},
		},
	}
	return a.postGraphPayload(ctx, accessToken, phoneNumberID, payload)
}

func (a *Adapter) postGraphPayload(ctx context.Context, accessToken, phoneNumberID string, payload map[string]any) SendMessageOutcome {
	sendCtx, cancel := context.WithTimeout(ctx, a.sendTimeout())
	defer cancel()

	endpoint, err := a.messagesURL(phoneNumberID)
	if err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "invalid_endpoint",
		}
	}
	body, err := json.Marshal(payload)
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
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		log.Printf("whatsapp: Graph API POST failed: %s", RedactAccessToken(err.Error(), accessToken))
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
			ReasonCode: "invalid_access_token",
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

	decoded, err := boundedjson.DecodeValue[graphSendResponse](resp.Body, maxGraphAPIRespBytes)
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
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && len(decoded.Messages) > 0 && strings.TrimSpace(decoded.Messages[0].ID) != "" {
		return SendMessageOutcome{
			Kind:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_SENT,
			MessageID: strings.TrimSpace(decoded.Messages[0].ID),
		}
	}
	if decoded.Error != nil {
		return classifyGraphError(decoded.Error.Code, resp.Header.Get("Retry-After"))
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
			ReasonCode: "missing_message_id_after_200",
		}
	}
	return SendMessageOutcome{
		Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
		ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
	}
}

func classifyGraphError(code int, retryAfterHeader string) SendMessageOutcome {
	switch code {
	case 190:
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "invalid_access_token",
			RetryAfter: credentialErrorBackoff,
		}
	case 131030:
		// Recipient missing from sender's Meta test/allow-list: fixable by the
		// operator, so defer rather than wiping the reply.
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "whatsapp_recipient_not_allowed",
			RetryAfter: credentialErrorBackoff,
		}
	case 133010:
		// Business phone number is not registered in Meta Cloud API: fixable
		// operator configuration, so defer rather than wiping the reply.
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "whatsapp_account_not_registered",
			RetryAfter: credentialErrorBackoff,
		}
	case 131047:
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "whatsapp_window_expired",
			RetryAfter: windowExpiredBackoff,
		}
	case 130429, 131048, 131056, 80007:
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: fmt.Sprintf("whatsapp_rate_limit_%d", code),
			RetryAfter: parseRetryAfterHeader(retryAfterHeader, 30*time.Second),
		}
	case 131051:
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "whatsapp_unsupported_message_type",
		}
	}
	if reason, gone := whatsappTypedGoneCodes[code]; gone {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE,
			ReasonCode: reason,
		}
	}
	return SendMessageOutcome{
		Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
		ReasonCode: fmt.Sprintf("whatsapp_err_%d", code),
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

// RedactAccessToken scrubs any occurrence of a WhatsApp Cloud API access token
// or Meta App Secret before writing to logs or diagnostics.
func RedactAccessToken(s string, secrets ...string) string {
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
