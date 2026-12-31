// Package telegram implements Turing's opt-in outbound-only Telegram Bot API
// direct-message long-polling adapter (CHN-TG-001).
//
// No public HTTP listener or webhook port is ever opened. The adapter long-polls
// Telegram's `getUpdates` over HTTPS using the sealed bot token, forwards
// candidate DM messages strictly through the least-privilege `channel-gateway`
// boundary, and drains the durable delivery ledger via `sendMessage`.
//
// Security boundaries:
//   - Exact owner-only private DM binding (`chat.type == "private"`, exact
//     positive `chat.id` and `from.id`). Group chats, supergroups, broadcast
//     channels, bot echoes, and unbound senders run NO model and store NO
//     message content.
//   - Telegram embeds the bot token inside API URLs (`/bot<token>/...`). Every
//     error string and log line passes through RedactBotToken so credentials
//     never leak into logs, audit records, or delivery reason codes.
//   - Media attachments are never downloaded (`getFile` is never called).
//   - Approvals stay strictly in Turing's native app.
package telegram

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
	"regexp"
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
	defaultTelegramAPIBaseURL    = "https://api.telegram.org"
	maxTelegramUpdatesRespBytes  = 1 << 20 // 1 MiB: comfortably fits a single maximal update even under \uXXXX escaping
	maxTelegramSendRespBytes     = 64 * 1024
	defaultLongPollTimeoutSec    = 25
	defaultPollInterval          = 5 * time.Second
	defaultInitialBackoff        = 2 * time.Second
	defaultMaxOutageBackoff      = 60 * time.Second
	maxRetryAfterBackoff         = 5 * time.Minute
	credentialErrorBackoff       = 60 * time.Second
	pollingConflictBackoff       = 15 * time.Second
	inboundRateLimitBackoff      = 5 * time.Second
	defaultDeliveryLease         = 30 * time.Second
	defaultMaxSendTimeout        = 20 * time.Second
	defaultIdleOffsetResetWindow = 5 * 24 * time.Hour
	telegramIngestTimeout        = 5 * time.Second
	telegramOutcomeTimeout       = 5 * time.Second
	maxDeliveriesPerDrain        = 16
	maxUpdatesPerPoll            = 50
)

var errUpdatesResponseTooLarge = errors.New("telegram getUpdates response exceeded byte cap")

var botTokenPathPattern = regexp.MustCompile(`/bot[^/\s?#]+`)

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
	APIBaseURL            string
	HTTPClient            *http.Client
	LookupIP              backendegress.LookupIP
	LongPollTimeout       int // seconds passed to Telegram getUpdates; default 25
	PollInterval          time.Duration
	InitialBackoff        time.Duration
	MaxOutageBackoff      time.Duration
	DeliveryLease         time.Duration
	IdleOffsetResetWindow time.Duration
	MaxUpdatesRespBytes   int64
	Now                   func() time.Time
}

// OutageStatus reports bounded long-poll failure/backoff state per binding
// without ever exposing bot tokens or message content.
type OutageStatus struct {
	BindingID           string
	ConsecutiveFailures int
	LastErrorCode       string
	CurrentBackoff      time.Duration
}

type Adapter struct {
	repo                  *repository.Repository
	sealer                CredentialSealer
	gateway               GatewayClient
	apiBaseURL            string
	requireHTTPS          bool
	httpClient            *http.Client
	longPollTimeout       int
	pollInterval          time.Duration
	initialBackoff        time.Duration
	maxOutageBackoff      time.Duration
	deliveryLease         time.Duration
	idleOffsetResetWindow time.Duration
	maxUpdatesRespBytes   int64
	now                   func() time.Time

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	wakeCh  chan struct{}
	workers map[string]bindingWorker
	outages map[string]OutageStatus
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
		apiBase = defaultTelegramAPIBaseURL
	}
	longPollSec := opts.LongPollTimeout
	if longPollSec < 0 {
		longPollSec = 0
	}
	if opts.LongPollTimeout == 0 {
		longPollSec = defaultLongPollTimeoutSec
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
			ResponseHeaderTimeout: time.Duration(longPollSec+15) * time.Second,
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
			Timeout:   time.Duration(longPollSec+20) * time.Second,
		})
	} else {
		httpClient = backendegress.NoRedirectClient(httpClient)
	}

	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	initialBackoff := opts.InitialBackoff
	if initialBackoff <= 0 {
		initialBackoff = defaultInitialBackoff
	}
	maxBackoff := opts.MaxOutageBackoff
	if maxBackoff <= 0 {
		maxBackoff = defaultMaxOutageBackoff
	}
	if maxBackoff < initialBackoff {
		maxBackoff = initialBackoff
	}
	deliveryLease := opts.DeliveryLease
	if deliveryLease <= 0 {
		deliveryLease = defaultDeliveryLease
	}
	idleReset := opts.IdleOffsetResetWindow
	if idleReset <= 0 {
		idleReset = defaultIdleOffsetResetWindow
	}
	maxUpdatesResp := opts.MaxUpdatesRespBytes
	if maxUpdatesResp <= 0 {
		maxUpdatesResp = maxTelegramUpdatesRespBytes
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Adapter{
		repo:                  repo,
		sealer:                sealer,
		gateway:               gateway,
		apiBaseURL:            apiBase,
		requireHTTPS:          requireHTTPS,
		httpClient:            httpClient,
		longPollTimeout:       longPollSec,
		pollInterval:          pollInterval,
		initialBackoff:        initialBackoff,
		maxOutageBackoff:      maxBackoff,
		deliveryLease:         deliveryLease,
		idleOffsetResetWindow: idleReset,
		maxUpdatesRespBytes:   maxUpdatesResp,
		now:                   nowFn,
		wakeCh:                make(chan struct{}, 1),
		workers:               make(map[string]bindingWorker),
		outages:               make(map[string]OutageStatus),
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
// Telegram bindings and drain pending outbound deliveries.
func (a *Adapter) Refresh() {
	select {
	case a.wakeCh <- struct{}{}:
	default:
	}
}

// OutageStatus returns the current bounded backoff/outage snapshot for bindingID.
func (a *Adapter) OutageStatus(bindingID string) OutageStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	if st, ok := a.outages[bindingID]; ok {
		return st
	}
	return OutageStatus{BindingID: bindingID}
}

func (a *Adapter) recordPollSuccess(bindingID string) {
	a.mu.Lock()
	delete(a.outages, bindingID)
	a.mu.Unlock()
}

func (a *Adapter) recordPollFailure(bindingID, code string, explicitBackoff time.Duration) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.outages[bindingID]
	st.BindingID = bindingID
	st.ConsecutiveFailures++
	st.LastErrorCode = code
	if explicitBackoff > 0 {
		if explicitBackoff > maxRetryAfterBackoff {
			explicitBackoff = maxRetryAfterBackoff
		}
		st.CurrentBackoff = explicitBackoff
	} else {
		next := st.CurrentBackoff
		if next <= 0 {
			next = a.initialBackoff
		} else {
			next *= 2
			if next > a.maxOutageBackoff {
				next = a.maxOutageBackoff
			}
		}
		st.CurrentBackoff = next
	}
	a.outages[bindingID] = st
	return st.CurrentBackoff
}

func (a *Adapter) reconcileWorkers(parent context.Context) {
	if a.sealer == nil {
		a.stopAllWorkers()
		return
	}
	bindings, err := a.repo.ListActiveChannelBindingsByPlatform(parent, repository.ChannelPlatformTelegram)
	if err != nil {
		log.Printf("telegram: list active bindings: %v", err)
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
			delete(a.outages, id)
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
		delete(a.outages, id)
	}
	a.mu.Unlock()
	for _, w := range workers {
		w.cancel()
		<-w.done
	}
}

func (a *Adapter) runBindingLoop(ctx context.Context, bindingID string) {
	var offset int64
	lastUpdateAt := a.now().UTC()
	for ctx.Err() == nil {
		// Telegram documents that after roughly a week without updates, the
		// next update_id may be chosen randomly (including lower than the last
		// seen ID). Resetting offset to 0 after extended inactivity prevents
		// skipping new messages; ChannelService deduplicates via tg:<id>.
		if offset > 0 && a.now().UTC().Sub(lastUpdateAt) >= a.idleOffsetResetWindow {
			offset = 0
			lastUpdateAt = a.now().UTC()
		}
		nextOffset, err := a.PollBindingOnce(ctx, bindingID, offset)
		if nextOffset != offset {
			offset = nextOffset
			lastUpdateAt = a.now().UTC()
		}
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, repository.ErrChannelBindingNotFound) || errors.Is(err, repository.ErrChannelBindingRevoked) {
			return
		}
		if err == nil {
			a.recordPollSuccess(bindingID)
			continue
		}
		var backoffErr *pollBackoffError
		var wait time.Duration
		if errors.As(err, &backoffErr) {
			wait = a.recordPollFailure(bindingID, backoffErr.reason, backoffErr.retryAfter)
			log.Printf("telegram: poll for %s backed off (%s, wait=%s)", bindingID, backoffErr.reason, wait)
		} else {
			wait = a.recordPollFailure(bindingID, "poll_failed", 0)
			log.Printf("telegram: poll for %s failed (wait=%s): %v", bindingID, wait, err)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

type pollBackoffError struct {
	reason     string
	retryAfter time.Duration
	detail     string
}

func (e *pollBackoffError) Error() string {
	if e.detail != "" {
		return e.reason + ": " + e.detail
	}
	return e.reason
}

// Update mirrors the minimal subset of Telegram Bot API Update fields needed
// for private text direct messages. Media fields are checked only to confirm
// their presence so media files are NEVER downloaded.
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

type Message struct {
	MessageID int64           `json:"message_id"`
	From      *User           `json:"from"`
	Chat      *Chat           `json:"chat"`
	Date      int64           `json:"date"`
	Text      string          `json:"text"`
	Caption   string          `json:"caption"`
	Photo     json.RawMessage `json:"photo"`
	Document  json.RawMessage `json:"document"`
	Video     json.RawMessage `json:"video"`
	Audio     json.RawMessage `json:"audio"`
	Voice     json.RawMessage `json:"voice"`
	Animation json.RawMessage `json:"animation"`
	VideoNote json.RawMessage `json:"video_note"`
	Sticker   json.RawMessage `json:"sticker"`
	Location  json.RawMessage `json:"location"`
	Contact   json.RawMessage `json:"contact"`
	Poll      json.RawMessage `json:"poll"`
}

type User struct {
	ID    int64 `json:"id"`
	IsBot bool  `json:"is_bot"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type telegramErrorParameters struct {
	RetryAfter int `json:"retry_after"`
}

type getUpdatesResponse struct {
	OK          bool                     `json:"ok"`
	Result      []Update                 `json:"result"`
	ErrorCode   int                      `json:"error_code"`
	Description string                   `json:"description"`
	Parameters  *telegramErrorParameters `json:"parameters"`
}

// PollBindingOnce unseals the binding's bot token, executes one outbound
// `getUpdates` long-poll call, forwards human updates through the
// channel-gateway boundary, and returns the safely advanced next offset.
//
// CRITICAL DURABILITY RULE (CHN-002): the returned offset NEVER advances past
// an update whose IngestChannelEvent failed or timed out, so Telegram safely
// redelivers it and ChannelService deduplicates already-accepted updates by
// `tg:<update_id>`.
func (a *Adapter) PollBindingOnce(ctx context.Context, bindingID string, offset int64) (int64, error) {
	if a.sealer == nil {
		return offset, errors.New("credential sealer is not configured")
	}
	sealed, err := a.repo.GetSealedChannelBindingTokens(ctx, bindingID)
	if err != nil {
		return offset, err
	}
	botToken, err := a.sealer.Open(sealed.BotTokenCiphertext, []byte(bindingID+":bot"))
	if err != nil {
		return offset, errors.New("could not open sealed telegram bot token")
	}
	defer zeroBytes(botToken)

	// Adaptive limit halving: if an unbound sender floods large updates so a
	// 50-update batch exceeds maxUpdatesRespBytes, shrink limit down to 1 so
	// the owner's channel can never be wedged.
	var updates []Update
	limit := maxUpdatesPerPoll
	for {
		updates, err = a.GetUpdatesWithLimit(ctx, string(botToken), offset, a.longPollTimeout, limit)
		if errors.Is(err, errUpdatesResponseTooLarge) && limit > 1 {
			limit /= 2
			if limit < 1 {
				limit = 1
			}
			continue
		}
		break
	}
	if err != nil {
		return offset, err
	}

	nextOffset := offset
	for _, upd := range updates {
		if upd.UpdateID < nextOffset {
			continue
		}
		advance, handleErr := a.HandleUpdate(ctx, upd)
		if handleErr != nil || !advance {
			// Stop advancing offset here so unacknowledged or rate-limited
			// updates redeliver without loss.
			return nextOffset, handleErr
		}
		nextOffset = upd.UpdateID + 1
	}
	return nextOffset, nil
}

// GetUpdates calls Telegram's outbound `getUpdates` Bot API method using the
// default batch limit. Any error returned is guaranteed to have botToken
// redacted from both path and message.
func (a *Adapter) GetUpdates(ctx context.Context, botToken string, offset int64, timeoutSec int) ([]Update, error) {
	return a.GetUpdatesWithLimit(ctx, botToken, offset, timeoutSec, maxUpdatesPerPoll)
}

// GetUpdatesWithLimit calls Telegram's outbound `getUpdates` Bot API method
// with an explicit update batch limit (1..maxUpdatesPerPoll).
func (a *Adapter) GetUpdatesWithLimit(ctx context.Context, botToken string, offset int64, timeoutSec int, limit int) ([]Update, error) {
	if limit <= 0 || limit > maxUpdatesPerPoll {
		limit = maxUpdatesPerPoll
	}
	endpoint, err := a.methodURL(botToken, "getUpdates")
	if err != nil {
		return nil, err
	}
	reqBody := map[string]any{
		"limit":           limit,
		"timeout":         timeoutSec,
		"allowed_updates": []string{"message"},
	}
	if offset > 0 {
		reqBody["offset"] = offset
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.New("encode telegram getUpdates payload failed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, errors.New("build telegram getUpdates request failed")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		clean := RedactBotToken(backendegress.RedactRedirectError(err).Error(), botToken)
		return nil, fmt.Errorf("telegram getUpdates failed: %s", clean)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests {
		decoded, _ := boundedjson.DecodeValue[getUpdatesResponse](resp.Body, maxTelegramSendRespBytes)
		retryAfter := parseTelegramRetryAfter(decoded.Parameters, resp.Header.Get("Retry-After"))
		return nil, &pollBackoffError{reason: "http_429", retryAfter: retryAfter}
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, &pollBackoffError{reason: "invalid_bot_token", retryAfter: credentialErrorBackoff}
	}
	if resp.StatusCode == http.StatusConflict {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, &pollBackoffError{reason: "polling_conflict", retryAfter: pollingConflictBackoff}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("telegram getUpdates returned HTTP %d", resp.StatusCode)
	}

	decoded, err := boundedjson.DecodeValue[getUpdatesResponse](resp.Body, a.maxUpdatesRespBytes)
	if err != nil {
		if errors.Is(err, boundedjson.ErrTooLarge) {
			return nil, errUpdatesResponseTooLarge
		}
		return nil, errors.New("telegram getUpdates returned invalid JSON")
	}
	if !decoded.OK {
		if decoded.ErrorCode == http.StatusTooManyRequests {
			return nil, &pollBackoffError{
				reason:     "http_429",
				retryAfter: parseTelegramRetryAfter(decoded.Parameters, resp.Header.Get("Retry-After")),
			}
		}
		if decoded.ErrorCode == http.StatusUnauthorized || decoded.ErrorCode == http.StatusNotFound {
			return nil, &pollBackoffError{reason: "invalid_bot_token", retryAfter: credentialErrorBackoff}
		}
		if decoded.ErrorCode == http.StatusConflict {
			return nil, &pollBackoffError{reason: "polling_conflict", retryAfter: pollingConflictBackoff}
		}
		return nil, fmt.Errorf("telegram getUpdates rejected (code %d): %s", decoded.ErrorCode, RedactBotToken(decoded.Description, botToken))
	}
	return decoded.Result, nil
}

// HandleUpdate validates one Telegram Update and forwards human message events
// through the internal ChannelService gateway boundary. Returns advance=true
// only when the update reached a terminal outcome (ignored, ENQUEUED,
// DUPLICATE, or REJECTED).
func (a *Adapter) HandleUpdate(ctx context.Context, upd Update) (bool, error) {
	if upd.UpdateID <= 0 || upd.Message == nil {
		return true, nil
	}
	msg := upd.Message
	if msg.From == nil || msg.Chat == nil || msg.From.IsBot {
		return true, nil
	}

	// Never download Telegram media files (getFile is never invoked). Media-only
	// messages without plain text are rejected cleanly with empty text so no
	// model runs and no media or caption is stored.
	text := strings.TrimSpace(msg.Text)
	if text == "" && hasAttachmentPayload(msg) {
		// Pass empty text to the gateway if it's a non-private chat so group
		// rejections are still audited content-free; otherwise skip media-only
		// messages cleanly without storing anything.
		if strings.ToLower(strings.TrimSpace(msg.Chat.Type)) == "private" {
			return true, nil
		}
	}

	ingestCtx, cancel := context.WithTimeout(ctx, telegramIngestTimeout)
	resp, err := a.gateway.IngestChannelEvent(ingestCtx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		WorkspaceId:     repository.ChannelWorkspaceTelegram,
		SenderUserId:    strconv.FormatInt(msg.From.ID, 10),
		ChannelId:       strconv.FormatInt(msg.Chat.ID, 10),
		ChannelType:     msg.Chat.Type,
		PlatformEventId: fmt.Sprintf("tg:%d", upd.UpdateID),
		MessageText:     text,
	})
	cancel()
	if err != nil || resp == nil || resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_UNSPECIFIED {
		log.Printf("telegram: ingest update %d failed (offset held for redelivery): %v", upd.UpdateID, err)
		return false, err
	}
	// Hold the offset when the owner's own backlog exceeds the per-minute
	// inbound rate limit so queued messages are delivered once the window
	// advances rather than silently dropped.
	if resp.GetStatus() == turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED &&
		resp.GetRejectionReason() == "rate_limited" {
		return false, &pollBackoffError{reason: "inbound_rate_limited", retryAfter: inboundRateLimitBackoff}
	}
	return true, nil
}

func hasAttachmentPayload(msg *Message) bool {
	return len(msg.Photo) > 0 ||
		len(msg.Document) > 0 ||
		len(msg.Video) > 0 ||
		len(msg.Audio) > 0 ||
		len(msg.Voice) > 0 ||
		len(msg.Animation) > 0 ||
		len(msg.VideoNote) > 0 ||
		len(msg.Sticker) > 0 ||
		len(msg.Location) > 0 ||
		len(msg.Contact) > 0 ||
		len(msg.Poll) > 0
}

// DeliverPendingOnce claims and delivers eligible Telegram outbound deliveries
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
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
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
	reportCtx, cancel := context.WithTimeout(context.Background(), telegramOutcomeTimeout)
	defer cancel()
	if _, err := a.gateway.ReportDeliveryOutcome(reportCtx, req); err != nil {
		log.Printf("telegram: report outcome for delivery %s failed: %v", req.GetDeliveryId(), err)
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

	// Re-check binding status and unseal the bot token immediately before send
	// so revocation stops outbound delivery immediately (CHN-TG-001).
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

	chatID, parseErr := strconv.ParseInt(strings.TrimSpace(claimed.GetDmChannelId()), 10, 64)
	if parseErr != nil || chatID <= 0 {
		a.reportOutcomeDetached(&turingv1.ReportDeliveryOutcomeRequest{
			DeliveryId: delivery.GetDeliveryId(),
			Generation: delivery.GetGeneration(),
			ClaimToken: claimed.GetClaimToken(),
			Outcome:    turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "invalid_chat_id",
		})
		return
	}

	// Confirm the claim token, generation, lease, and binding are still current
	// right before transmitting so a superseded or expired row is never posted.
	current, err := a.repo.IsChannelDeliveryClaimCurrent(ctx, delivery.GetDeliveryId(), delivery.GetGeneration(), claimed.GetClaimToken(), a.now().UTC())
	if err != nil || !current {
		return
	}

	outcome := a.SendMessage(ctx, string(botToken), chatID, delivery.GetPayloadText())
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

type sendMessageResponse struct {
	OK          bool                     `json:"ok"`
	ErrorCode   int                      `json:"error_code"`
	Description string                   `json:"description"`
	Parameters  *telegramErrorParameters `json:"parameters"`
	Result      struct {
		MessageID int64 `json:"message_id"`
	} `json:"result"`
}

// sendTimeout bounds outbound sendMessage calls strictly below deliveryLease
// so a slow response cannot outlive the lease and collide with expiry recovery.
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

// SendMessage posts plain text (no parse_mode, link previews disabled) via
// Telegram's `sendMessage` Bot API and classifies the result into F21 typed
// delivery outcomes without ever leaking botToken.
func (a *Adapter) SendMessage(ctx context.Context, botToken string, chatID int64, text string) SendMessageOutcome {
	sendCtx, sendCancel := context.WithTimeout(ctx, a.sendTimeout())
	defer sendCancel()

	endpoint, err := a.methodURL(botToken, "sendMessage")
	if err != nil {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
			ReasonCode: "invalid_endpoint",
		}
	}
	body, err := json.Marshal(map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": true,
		"link_preview_options":     map[string]any{"is_disabled": true},
	})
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
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		if wroteRequest.Load() {
			// Request bytes already reached the socket, so Telegram may have
			// delivered the message: mark visibly uncertain, NEVER replay!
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
		decoded, _ := boundedjson.DecodeValue[sendMessageResponse](resp.Body, maxTelegramSendRespBytes)
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "http_429",
			RetryAfter: parseTelegramRetryAfter(decoded.Parameters, resp.Header.Get("Retry-After")),
		}
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "invalid_bot_token",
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

	decoded, err := boundedjson.DecodeValue[sendMessageResponse](resp.Body, maxTelegramSendRespBytes)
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
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && decoded.OK {
		return SendMessageOutcome{
			Kind:      turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_SENT,
			MessageID: strconv.FormatInt(decoded.Result.MessageID, 10),
		}
	}

	return classifyTelegramSendError(resp.StatusCode, decoded, resp.Header.Get("Retry-After"))
}

func classifyTelegramSendError(statusCode int, decoded sendMessageResponse, retryAfterHeader string) SendMessageOutcome {
	code := decoded.ErrorCode
	if code == 0 {
		code = statusCode
	}
	if code == http.StatusTooManyRequests {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "http_429",
			RetryAfter: parseTelegramRetryAfter(decoded.Parameters, retryAfterHeader),
		}
	}
	if code == http.StatusUnauthorized || code == http.StatusNotFound {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
			ReasonCode: "invalid_bot_token",
			RetryAfter: credentialErrorBackoff,
		}
	}
	if goneReason, isGone := classifyTypedGone(code, decoded.Description); isGone {
		return SendMessageOutcome{
			Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE,
			ReasonCode: goneReason,
		}
	}
	return SendMessageOutcome{
		Kind:       turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
		ReasonCode: fmt.Sprintf("telegram_%d", code),
	}
}

// classifyTypedGone maps Telegram's closed destination-unreachable descriptions
// to short content-free reason codes (F21). Fixable credential errors never
// map to gone.
func classifyTypedGone(code int, description string) (string, bool) {
	if code != http.StatusForbidden && code != http.StatusBadRequest {
		return "", false
	}
	desc := strings.ToLower(strings.TrimSpace(description))
	switch {
	case strings.Contains(desc, "bot was blocked by the user"):
		return "bot_blocked_by_user", true
	case strings.Contains(desc, "user is deactivated"):
		return "user_deactivated", true
	case strings.Contains(desc, "bot can't initiate conversation with a user"):
		return "cant_initiate_dm", true
	case strings.Contains(desc, "chat not found"):
		return "chat_not_found", true
	case strings.Contains(desc, "peer_id_invalid"):
		return "peer_id_invalid", true
	case strings.Contains(desc, "chat_write_forbidden"):
		return "chat_write_forbidden", true
	default:
		return "", false
	}
}

func (a *Adapter) methodURL(botToken, method string) (string, error) {
	parsed, err := url.Parse(a.apiBaseURL)
	if err != nil || parsed.Host == "" {
		return "", errors.New("telegram api base URL is invalid")
	}
	if a.requireHTTPS && !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("telegram api base URL must use https")
	}
	return a.apiBaseURL + "/bot" + botToken + "/" + method, nil
}

func parseTelegramRetryAfter(params *telegramErrorParameters, header string) time.Duration {
	if params != nil && params.RetryAfter > 0 {
		d := time.Duration(params.RetryAfter) * time.Second
		if d > maxRetryAfterBackoff {
			return maxRetryAfterBackoff
		}
		return d
	}
	if seconds, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && seconds > 0 {
		d := time.Duration(seconds) * time.Second
		if d > maxRetryAfterBackoff {
			return maxRetryAfterBackoff
		}
		return d
	}
	return 5 * time.Second
}

// RedactBotToken scrubs botToken (raw, path-escaped, query-escaped, and any
// `/bot<token>` URL path segment) from s so Telegram Bot API tokens never
// appear in logs or returned errors.
func RedactBotToken(s, botToken string) string {
	out := botTokenPathPattern.ReplaceAllString(s, "/bot[REDACTED]")
	if botToken != "" {
		out = strings.ReplaceAll(out, botToken, "[REDACTED]")
		out = strings.ReplaceAll(out, url.PathEscape(botToken), "[REDACTED]")
		out = strings.ReplaceAll(out, url.QueryEscape(botToken), "[REDACTED]")
	}
	return out
}

func zeroBytes(buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
}
