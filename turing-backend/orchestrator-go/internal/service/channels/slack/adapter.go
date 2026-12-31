// Package slack implements Turing's opt-in outbound-only Slack Socket Mode
// direct-message adapter (CHN-SL-001).
//
// No public HTTP listener or request URL is ever opened. The adapter calls
// Slack's `apps.connections.open` using the sealed app-level token (`xapp-...`),
// opens an outbound `wss://` WebSocket, acknowledges envelopes, forwards
// candidate DM events strictly through the `channel-gateway` boundary, and
// drains the durable delivery ledger via `chat.postMessage` using the sealed
// bot token (`xoxb-...`).
package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
)

const (
	defaultSlackAPIBaseURL = "https://slack.com/api"
	maxSlackAPIRespBytes   = 64 * 1024
	defaultPollInterval    = 5 * time.Second
	defaultReconnectDelay  = 2 * time.Second
	defaultDeliveryLease   = 30 * time.Second
	slackIngestAckTimeout  = 2500 * time.Millisecond
	slackOutcomeTimeout    = 5 * time.Second
	credentialErrorBackoff = 60 * time.Second
	maxDeliveriesPerDrain  = 16
)

// slackTypedGoneErrors is the closed set of Slack Web API error codes proving
// the target DM destination can never receive this delivery (CHN-002 / F21).
// Fixable credential/install errors (invalid_auth, token_revoked, etc.) are
// deliberately excluded so rotating tokens recovers queued replies instead of
// destroying them.
var slackTypedGoneErrors = map[string]struct{}{
	"channel_not_found": {},
	"is_archived":       {},
	"user_not_found":    {},
	"cant_dm_user":      {},
}

// slackCredentialErrors are fixable via token rotation or reinstall and defer
// rather than permanently destroying queued replies.
var slackCredentialErrors = map[string]struct{}{
	"invalid_auth":     {},
	"token_revoked":    {},
	"account_inactive": {},
	"not_in_channel":   {},
}

// slackUncertainErrors are Slack Web API errors where the message may already
// have been accepted/posted; per F21 these stay visibly uncertain and are
// never silently replayed.
var slackUncertainErrors = map[string]struct{}{
	"fatal_error":         {},
	"internal_error":      {},
	"service_unavailable": {},
}

var errSocketReconnect = errors.New("slack requested socket reconnect")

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
	APIBaseURL     string
	HTTPClient     *http.Client
	WSDial         WSDialFunc
	LookupIP       backendegress.LookupIP
	PollInterval   time.Duration
	ReconnectDelay time.Duration
	DeliveryLease  time.Duration
	Now            func() time.Time
}

type Adapter struct {
	repo           *repository.Repository
	sealer         CredentialSealer
	gateway        GatewayClient
	apiBaseURL     string
	httpClient     *http.Client
	wsDial         WSDialFunc
	pollInterval   time.Duration
	reconnectDelay time.Duration
	deliveryLease  time.Duration
	now            func() time.Time

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	wakeCh  chan struct{}
	workers map[string]bindingWorker
}

type bindingWorker struct {
	updatedAt string
	cancel    context.CancelFunc
	done      chan struct{}
}

func NewAdapter(repo *repository.Repository, sealer CredentialSealer, gateway GatewayClient, opts Options) *Adapter {
	lookupIP := opts.LookupIP
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = defaultSlackAPIBaseURL
	}
	httpClient := opts.HTTPClient
	if httpClient == nil {
		dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		transport := &http.Transport{
			Proxy:                 nil,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          8,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				resolved, err := backendegress.ResolvePublicAddress(ctx, addr, lookupIP)
				if err != nil {
					return nil, err
				}
				return dialer.DialContext(ctx, network, resolved)
			},
		}
		httpClient = backendegress.NoRedirectClient(&http.Client{Transport: transport, Timeout: 20 * time.Second})
	} else {
		httpClient = backendegress.NoRedirectClient(httpClient)
	}
	wsDial := opts.WSDial
	if wsDial == nil {
		wsDial = NewSafeWSDialer(lookupIP)
	}
	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	reconnectDelay := opts.ReconnectDelay
	if reconnectDelay <= 0 {
		reconnectDelay = defaultReconnectDelay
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
		repo:           repo,
		sealer:         sealer,
		gateway:        gateway,
		apiBaseURL:     apiBase,
		httpClient:     httpClient,
		wsDial:         wsDial,
		pollInterval:   pollInterval,
		reconnectDelay: reconnectDelay,
		deliveryLease:  deliveryLease,
		now:            nowFn,
		wakeCh:         make(chan struct{}, 1),
		workers:        make(map[string]bindingWorker),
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
		defer a.stopAllWorkers()
		a.reconcileWorkers(ctx)
		ticker := time.NewTicker(a.pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-a.wakeCh:
				a.reconcileWorkers(ctx)
				if a.hasActiveWorkers() {
					_ = a.DeliverPendingOnce(ctx)
				}
			case <-ticker.C:
				a.reconcileWorkers(ctx)
				if a.hasActiveWorkers() {
					_ = a.DeliverPendingOnce(ctx)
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

// Refresh signals the supervisor to immediately reconcile active/revoked/rotated
// bindings and drain pending outbound deliveries.
func (a *Adapter) Refresh() {
	select {
	case a.wakeCh <- struct{}{}:
	default:
	}
}

func (a *Adapter) reconcileWorkers(parent context.Context) {
	if a.sealer == nil {
		a.stopAllWorkers()
		return
	}
	bindings, err := a.repo.ListActiveChannelBindingsByPlatform(parent, repository.ChannelPlatformSlack)
	if err != nil {
		log.Printf("slack: list active bindings: %v", err)
		return
	}
	desired := make(map[string]repository.ChannelBinding, len(bindings))
	for _, b := range bindings {
		desired[b.BindingID] = b
	}

	a.mu.Lock()
	var toStop []bindingWorker
	for id, w := range a.workers {
		next, stillActive := desired[id]
		if !stillActive || next.UpdatedAt != w.updatedAt {
			toStop = append(toStop, w)
			delete(a.workers, id)
		}
	}
	var toStart []repository.ChannelBinding
	for id, b := range desired {
		if _, exists := a.workers[id]; !exists {
			toStart = append(toStart, b)
		}
	}
	a.mu.Unlock()

	for _, w := range toStop {
		w.cancel()
		<-w.done
	}
	for _, b := range toStart {
		if parent.Err() != nil {
			return
		}
		wCtx, wCancel := context.WithCancel(parent)
		wDone := make(chan struct{})
		a.mu.Lock()
		if !a.running {
			a.mu.Unlock()
			wCancel()
			return
		}
		a.workers[b.BindingID] = bindingWorker{updatedAt: b.UpdatedAt, cancel: wCancel, done: wDone}
		a.mu.Unlock()
		go func(binding repository.ChannelBinding) {
			defer close(wDone)
			a.runBindingLoop(wCtx, binding.BindingID)
		}(b)
	}
}

func (a *Adapter) hasActiveWorkers() bool {
	a.mu.Lock()
	n := len(a.workers)
	a.mu.Unlock()
	return n > 0
}

func (a *Adapter) stopAllWorkers() {
	a.mu.Lock()
	workers := make([]bindingWorker, 0, len(a.workers))
	for id, w := range a.workers {
		workers = append(workers, w)
		delete(a.workers, id)
	}
	a.mu.Unlock()
	for _, w := range workers {
		w.cancel()
		<-w.done
	}
}

func (a *Adapter) runBindingLoop(ctx context.Context, bindingID string) {
	for ctx.Err() == nil {
		err := a.RunBindingSocketOnce(ctx, bindingID)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, repository.ErrChannelBindingNotFound) || errors.Is(err, repository.ErrChannelBindingRevoked) {
			return
		}
		if err != nil && !errors.Is(err, errSocketReconnect) && !errors.Is(err, io.EOF) {
			log.Printf("slack: socket loop for %s ended: %v", bindingID, err)
		}
		timer := time.NewTimer(a.reconnectDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// RunBindingSocketOnce opens one outbound Slack Socket Mode connection for
// bindingID and processes envelopes until disconnect, revocation, or ctx cancel.
func (a *Adapter) RunBindingSocketOnce(ctx context.Context, bindingID string) error {
	if a.sealer == nil {
		return errors.New("credential sealer is not configured")
	}
	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, bindingID)
	if err != nil {
		return err
	}
	appToken, err := a.sealer.Open(sealed.AppTokenCiphertext, []byte(bindingID+":app"))
	if err != nil {
		return errors.New("could not open sealed slack app token")
	}
	wsURL, err := a.OpenConnection(ctx, string(appToken))
	zeroBytes(appToken)
	if err != nil {
		return err
	}
	wsConn, err := a.wsDial(ctx, wsURL)
	if err != nil {
		return err
	}
	defer func() { _ = wsConn.Close() }()

	for {
		msg, err := wsConn.ReadMessage(ctx)
		if err != nil {
			return err
		}
		if err := a.HandleSocketEnvelopeForWorkspace(ctx, sealed.WorkspaceID, msg, func(ackCtx context.Context, envelopeID string) error {
			ack, _ := json.Marshal(map[string]string{"envelope_id": envelopeID})
			return wsConn.WriteText(ackCtx, ack)
		}); err != nil {
			return err
		}
	}
}

type socketOpenResponse struct {
	OK    bool   `json:"ok"`
	URL   string `json:"url"`
	Error string `json:"error"`
}

// OpenConnection calls Slack's outbound `apps.connections.open` API to obtain
// a short-lived Socket Mode WebSocket URL.
func (a *Adapter) OpenConnection(ctx context.Context, appToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.apiBaseURL+"/apps.connections.open", nil)
	if err != nil {
		return "", errors.New("build apps.connections.open request failed")
	}
	req.Header.Set("Authorization", "Bearer "+appToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("apps.connections.open failed: %s", redactSecretText(backendegress.RedactRedirectError(err).Error(), appToken))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("apps.connections.open returned HTTP %d", resp.StatusCode)
	}
	decoded, err := boundedjson.DecodeValue[socketOpenResponse](resp.Body, maxSlackAPIRespBytes)
	if err != nil {
		return "", errors.New("apps.connections.open returned invalid JSON")
	}
	if !decoded.OK || strings.TrimSpace(decoded.URL) == "" {
		return "", fmt.Errorf("apps.connections.open rejected: %s", redactSecretText(decoded.Error, appToken))
	}
	return strings.TrimSpace(decoded.URL), nil
}

type socketEnvelope struct {
	EnvelopeID string          `json:"envelope_id"`
	Type       string          `json:"type"`
	Reason     string          `json:"reason"`
	Payload    json.RawMessage `json:"payload"`
}

type eventsAPIPayload struct {
	TeamID  string `json:"team_id"`
	EventID string `json:"event_id"`
	Event   struct {
		Type        string `json:"type"`
		ChannelType string `json:"channel_type"`
		Channel     string `json:"channel"`
		User        string `json:"user"`
		Text        string `json:"text"`
		TS          string `json:"ts"`
		BotID       string `json:"bot_id"`
		Subtype     string `json:"subtype"`
	} `json:"event"`
}

// HandleSocketEnvelope forwards one Slack Socket Mode envelope without a
// per-socket workspace pin (retained for direct unit tests).
func (a *Adapter) HandleSocketEnvelope(
	ctx context.Context,
	raw []byte,
	ack func(context.Context, string) error,
) error {
	return a.HandleSocketEnvelopeForWorkspace(ctx, "", raw, ack)
}

// HandleSocketEnvelopeForWorkspace verifies the envelope against the owning
// binding's workspace ID and forwards human message events through the
// ChannelService internal gateway boundary.
//
// CRITICAL DURABILITY RULE (CHN-002): for `events_api` human message events,
// the Socket Mode ACK is sent ONLY after IngestChannelEvent returns a
// definitive ENQUEUED, DUPLICATE, or REJECTED status. If ingest errors or
// times out, no ACK is sent so Slack safely redelivers (and ingest deduplicates
// by event_id).
func (a *Adapter) HandleSocketEnvelopeForWorkspace(
	ctx context.Context,
	expectedWorkspaceID string,
	raw []byte,
	ack func(context.Context, string) error,
) error {
	env, err := boundedjson.DecodeValue[socketEnvelope](bytes.NewReader(raw), maxWSEnvelopeBytes)
	if err != nil {
		return nil // ignore malformed frame without crashing loop
	}
	sendAck := func() error {
		if env.EnvelopeID == "" || ack == nil {
			return nil
		}
		return ack(ctx, env.EnvelopeID)
	}
	switch env.Type {
	case "hello":
		return sendAck()
	case "disconnect":
		_ = sendAck()
		return errSocketReconnect
	case "events_api":
		payload, err := boundedjson.DecodeValue[eventsAPIPayload](bytes.NewReader(env.Payload), maxWSEnvelopeBytes)
		if err != nil {
			return sendAck()
		}
		ev := payload.Event
		// Ignore non-message events, bot echoes, and edits/deletes.
		if ev.Type != "message" || ev.BotID != "" || ev.Subtype != "" {
			return sendAck()
		}
		// Verify envelope team_id matches the binding that owns this socket.
		if expectedWorkspaceID != "" && payload.TeamID != expectedWorkspaceID {
			return sendAck()
		}
		eventID := strings.TrimSpace(payload.EventID)
		if eventID == "" && payload.TeamID != "" && ev.Channel != "" && ev.TS != "" {
			eventID = payload.TeamID + ":" + ev.Channel + ":" + ev.TS
		}
		ingestCtx, cancel := context.WithTimeout(ctx, slackIngestAckTimeout)
		resp, err := a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
			Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
			WorkspaceId:     payload.TeamID,
			SenderUserId:    ev.User,
			ChannelId:       ev.Channel,
			ChannelType:     ev.ChannelType,
			PlatformEventId: eventID,
			MessageText:     ev.Text,
		})
		cancel()
		if err != nil || resp == nil || resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_UNSPECIFIED {
			// Do NOT ack: Slack will redeliver once the transient failure clears.
			log.Printf("slack: ingest event %s failed (unacked for redelivery): %v", eventID, err)
			return nil
		}
		return sendAck()
	default:
		return sendAck()
	}
}

// DeliverPendingOnce claims and delivers eligible Slack outbound deliveries
// one at a time (up to maxDeliveriesPerDrain per pass) so no delivery sits
// behind a slow send and expires its lease.
func (a *Adapter) DeliverPendingOnce(ctx context.Context) error {
	if a.sealer == nil {
		return nil
	}
	for range maxDeliveriesPerDrain {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		polled, err := a.gateway.PollOutboundDeliveries(ctx, &turingv1.PollOutboundDeliveriesRequest{
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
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
	reportCtx, cancel := context.WithTimeout(context.Background(), slackOutcomeTimeout)
	defer cancel()
	if _, err := a.gateway.ReportDeliveryOutcome(reportCtx, req); err != nil {
		log.Printf("slack: report outcome for delivery %s failed: %v", req.GetDeliveryId(), err)
	}
}

func (a *Adapter) deliverOneClaimed(ctx context.Context, claimed *turingv1.ClaimedChannelDelivery) {
	delivery := claimed.GetDelivery()
	if delivery == nil {
		return
	}
	// If shutdown began before we attempted the send, release the claim cleanly
	// as DEFERRED so it is not left in_flight to expire as uncertain.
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
	// Re-check binding status and unseal the bot token immediately before send
	// so revocation stops outbound delivery immediately (CHN-SL-001).
	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, delivery.GetBindingId())
	if err != nil {
		if errors.Is(err, repository.ErrChannelBindingNotFound) || errors.Is(err, repository.ErrChannelBindingRevoked) {
			// Report as DEFERRED with binding_revoked: repository checks
			// binding status atomically and records a content-free `dropped`
			// row (never `gone`, which is reserved strictly for typed platform
			// answers per F21).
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
	botToken, err := a.sealer.Open(sealed.BotTokenCiphertext, []byte(delivery.GetBindingId()+":bot"))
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
	defer zeroBytes(botToken)

	// Confirm the claim token, generation, lease, and binding are still current
	// right before transmitting so a superseded or expired row is never posted.
	current, err := a.repo.IsChannelDeliveryClaimCurrent(ctx, delivery.GetDeliveryId(), delivery.GetGeneration(), claimed.GetClaimToken(), a.now().UTC())
	if err != nil || !current {
		return
	}

	outcome := a.PostMessage(ctx, string(botToken), claimed.GetDmChannelId(), delivery.GetPayloadText())
	// Always report with a detached context so adapter Stop() right after a
	// completed or failed send never drops a known outcome into `uncertain`.
	a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
		DeliveryId:        delivery.GetDeliveryId(),
		Generation:        delivery.GetGeneration(),
		ClaimToken:        claimed.GetClaimToken(),
		Outcome:           outcome.Kind,
		PlatformMessageId: outcome.MessageTS,
		ReasonCode:        outcome.ReasonCode,
		RetryAfterMs:      outcome.RetryAfter.Milliseconds(),
	})
}

type PostMessageOutcome struct {
	Kind       turingv1.ChannelDeliveryOutcomeKind
	MessageTS  string
	ReasonCode string
	RetryAfter time.Duration
}

type postMessageResponse struct {
	OK    bool   `json:"ok"`
	TS    string `json:"ts"`
	Error string `json:"error"`
}

// escapeSlackText escapes &, <, and > as required by Slack mrkdwn so model
// text cannot inject disguised `<url|label>` links or mangle code snippets.
func escapeSlackText(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

// PostMessage calls Slack's `chat.postMessage` (with link/media unfurling
// disabled and text escaped) and classifies the result into CHN-002 / F21
// typed delivery outcomes.
func (a *Adapter) PostMessage(ctx context.Context, botToken, channelID, text string) PostMessageOutcome {
	body, err := json.Marshal(map[string]any{
		"channel":      channelID,
		"text":         escapeSlackText(text),
		"unfurl_links": false,
		"unfurl_media": false,
	})
	if err != nil {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "encode_failed",
		}
	}
	var wroteRequest atomic.Bool
	traceCtx := httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				wroteRequest.Store(true)
			}
		},
	})
	req, err := http.NewRequestWithContext(traceCtx, http.MethodPost, a.apiBaseURL+"/chat.postMessage", bytes.NewReader(body))
	if err != nil {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "build_request_failed",
		}
	}
	req.Header.Set("Authorization", "Bearer "+botToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		if wroteRequest.Load() {
			// Request bytes already reached the socket, so Slack may have
			// posted the message: mark visibly uncertain, NEVER replay!
			return PostMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
				ReasonCode: "transport_error_after_write",
			}
		}
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "transport_error_before_write",
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "http_429",
			RetryAfter: retryAfter,
		}
	}
	if resp.StatusCode >= 500 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		// A 5xx returned after request bytes were written is ambiguous (Slack
		// may have committed the post before timing out downstream): per F21,
		// record uncertain rather than risking duplicate posts.
		if wroteRequest.Load() {
			return PostMessageOutcome{
				Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
				ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
			}
		}
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: fmt.Sprintf("http_%d", resp.StatusCode),
		}
	}

	decoded, err := boundedjson.DecodeValue[postMessageResponse](resp.Body, maxSlackAPIRespBytes)
	if err != nil {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
			ReasonCode: "malformed_response_after_200",
		}
	}
	if decoded.OK {
		return PostMessageOutcome{
			Kind:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_SENT,
			MessageTS: decoded.TS,
		}
	}
	code := strings.TrimSpace(decoded.Error)
	if _, isGone := slackTypedGoneErrors[code]; isGone {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE,
			ReasonCode: code,
		}
	}
	if _, isCredErr := slackCredentialErrors[code]; isCredErr {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: code,
			RetryAfter: credentialErrorBackoff,
		}
	}
	if _, isUncertain := slackUncertainErrors[code]; isUncertain {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
			ReasonCode: code,
		}
	}
	if code == "ratelimited" {
		return PostMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "ratelimited",
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		}
	}
	return PostMessageOutcome{
		Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
		ReasonCode: sanitizeSlackErrorCode(code),
	}
}

func parseRetryAfter(header string) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return 5 * time.Second
}

func sanitizeSlackErrorCode(code string) string {
	if code == "" || len(code) > 64 {
		return "slack_error"
	}
	for i := range len(code) {
		c := code[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isDigit && c != '_' && c != '-' {
			return "slack_error"
		}
	}
	return code
}

func redactSecretText(text, secret string) string {
	if secret == "" {
		return text
	}
	return strings.ReplaceAll(text, secret, "[redacted]")
}

func zeroBytes(buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
}
