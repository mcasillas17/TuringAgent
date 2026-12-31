package inboundmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const (
	publisherWorkerCount         = 4
	publisherJobQueueSize        = 128
	maxPendingPerSubscription    = 16
	publisherShutdownGracePeriod = 5 * time.Second
)

type deliveryJob struct {
	subscription repository.InboundMCPEventSubscription
	eventID      string
	eventName    string
	body         []byte
	attempt      int
}

// deliveryScheduler bounds in-flight deliveries to at most one concurrent HTTP
// attempt per subscription ID so one hanging callback cannot occupy all shared
// workers and starve healthy subscribers, and schedules retry backoffs via
// non-blocking timers instead of holding worker goroutines during sleeps.
type deliveryScheduler struct {
	mu          sync.Mutex
	closed      bool
	active      map[string]bool
	pending     map[string][]deliveryJob
	totalQueued int
	ready       chan deliveryJob
	timers      map[*time.Timer]struct{}
	retryWG     sync.WaitGroup
}

func newDeliveryScheduler() *deliveryScheduler {
	return &deliveryScheduler{
		active:  make(map[string]bool),
		pending: make(map[string][]deliveryJob),
		ready:   make(chan deliveryJob, publisherJobQueueSize),
		timers:  make(map[*time.Timer]struct{}),
	}
}

func (d *deliveryScheduler) enqueue(job deliveryJob) (accepted bool, closed bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return false, true
	}
	if d.totalQueued >= publisherJobQueueSize {
		return false, false
	}
	subID := job.subscription.SubscriptionID
	if !d.active[subID] {
		select {
		case d.ready <- job:
			d.active[subID] = true
			d.totalQueued++
			return true, false
		default:
			return false, false
		}
	}
	if len(d.pending[subID]) >= maxPendingPerSubscription {
		return false, false
	}
	d.pending[subID] = append(d.pending[subID], job)
	d.totalQueued++
	return true, false
}

func (d *deliveryScheduler) finish(subID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.totalQueued > 0 {
		d.totalQueued--
	}
	if !d.closed {
		if queue := d.pending[subID]; len(queue) > 0 {
			next := queue[0]
			if len(queue) == 1 {
				delete(d.pending, subID)
			} else {
				d.pending[subID] = queue[1:]
			}
			select {
			case d.ready <- next:
				return
			default:
				if d.totalQueued > 0 {
					d.totalQueued--
				}
			}
		}
	}
	delete(d.active, subID)
}

func (d *deliveryScheduler) scheduleRetry(intakeCtx context.Context, delay time.Duration, job deliveryJob, onQueueFull func(deliveryJob)) {
	d.mu.Lock()
	if d.closed || intakeCtx.Err() != nil {
		d.mu.Unlock()
		return
	}
	d.retryWG.Add(1)
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		defer d.retryWG.Done()
		d.mu.Lock()
		_, stillTracked := d.timers[timer]
		delete(d.timers, timer)
		stopped := d.closed || intakeCtx.Err() != nil
		d.mu.Unlock()
		if !stillTracked || stopped {
			return
		}
		if accepted, closed := d.enqueue(job); !accepted && !closed && onQueueFull != nil {
			onQueueFull(job)
		}
	})
	d.timers[timer] = struct{}{}
	d.mu.Unlock()
}

func (d *deliveryScheduler) stopIntake() {
	d.mu.Lock()
	d.closed = true
	for timer := range d.timers {
		if timer.Stop() {
			delete(d.timers, timer)
			d.retryWG.Done()
		}
	}
	for subID, queue := range d.pending {
		d.totalQueued -= len(queue)
		delete(d.pending, subID)
	}
	if d.totalQueued < 0 {
		d.totalQueued = 0
	}
	d.mu.Unlock()
	d.retryWG.Wait()
	close(d.ready)
}

// StartPublisher begins consuming orchestrator events from the event bus and
// delivering matching OpenAI MCP Events webhooks asynchronously.
func (s *Server) StartPublisher(ctx context.Context) {
	if s.bus == nil {
		return
	}
	s.pubMu.Lock()
	if s.pubRunning {
		s.pubMu.Unlock()
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	intakeCtx, intakeCancel := context.WithCancel(ctx)
	deliverCtx, deliverCancel := context.WithCancel(ctx)
	busCh, unsubscribe := s.bus.SubscribeTypes(
		"agent.run.completed",
		"delegation.finished",
		events.AttentionChangedType,
	)
	done := make(chan struct{})

	s.pubRunning = true
	s.pubUnsub = unsubscribe
	s.pubIntakeStop = intakeCancel
	s.pubDeliverEnd = deliverCancel
	s.pubDone = done
	s.pubMu.Unlock()

	sched := newDeliveryScheduler()
	var workersWG sync.WaitGroup
	for range publisherWorkerCount {
		workersWG.Add(1)
		go func() {
			defer workersWG.Done()
			for job := range sched.ready {
				s.deliverEventJob(intakeCtx, deliverCtx, sched, job)
				sched.finish(job.subscription.SubscriptionID)
			}
		}()
	}

	go func() {
		defer close(done)
		defer func() {
			unsubscribe()
			sched.stopIntake()
			workersWG.Wait()
		}()
		for {
			select {
			case <-intakeCtx.Done():
				return
			case ev, ok := <-busCh:
				if !ok {
					return
				}
				s.enqueueMatchingDeliveries(intakeCtx, ev, sched)
			}
		}
	}()
}

// StopPublisher stops intake, aborts pending retry timers, and waits for
// in-flight HTTP deliveries to complete up to a bounded shutdown grace period.
func (s *Server) StopPublisher() {
	s.pubMu.Lock()
	if !s.pubRunning {
		s.pubMu.Unlock()
		return
	}
	unsubscribe := s.pubUnsub
	intakeStop := s.pubIntakeStop
	deliverEnd := s.pubDeliverEnd
	done := s.pubDone
	s.pubRunning = false
	s.pubUnsub = nil
	s.pubIntakeStop = nil
	s.pubDeliverEnd = nil
	s.pubDone = nil
	s.pubMu.Unlock()

	if unsubscribe != nil {
		unsubscribe()
	}
	if intakeStop != nil {
		intakeStop()
	}

	timer := time.NewTimer(publisherShutdownGracePeriod)
	defer timer.Stop()
	select {
	case <-done:
		if deliverEnd != nil {
			deliverEnd()
		}
	case <-timer.C:
		if deliverEnd != nil {
			deliverEnd()
		}
		<-done
	}
}

func (s *Server) enqueueMatchingDeliveries(ctx context.Context, ev events.Event, sched *deliveryScheduler) {
	switch ev.Type {
	case "agent.run.completed":
		s.enqueueRunCompletedDeliveries(ctx, ev, sched)
	case "delegation.finished":
		s.enqueueDelegationFinishedDeliveries(ctx, ev, sched)
	case events.AttentionChangedType:
		s.enqueueAttentionChangedDeliveries(ctx, sched)
	}
}

func (s *Server) enqueueRunCompletedDeliveries(ctx context.Context, ev events.Event, sched *deliveryScheduler) {
	runStatus := "completed"
	outcomeReason := ""
	hasOutput := false
	if ev.RunID != "" {
		if run, err := s.repo.GetRun(ctx, ev.RunID); err == nil {
			runStatus = run.Status
			outcomeReason = run.OutcomeReason
			hasOutput = run.HasDisplayableContent()
		}
	}

	now := s.now().UTC()
	if subs, err := s.repo.ListActiveEventSubscriptionsForEvent(ctx, repository.MCPEventRunCompleted, now); err == nil {
		payload := map[string]any{
			"run_id":         ev.RunID,
			"session_id":     ev.SessionID,
			"status":         runStatus,
			"outcome_reason": outcomeReason,
			"has_output":     hasOutput,
		}
		for _, active := range subs {
			if !active.Client.AllowsSession(ev.SessionID) {
				continue
			}
			if !matchesFilterArg(active.Subscription.ArgumentsJSON, "session_id", ev.SessionID) {
				continue
			}
			s.trySubmitJob(ctx, sched, active.Subscription, repository.MCPEventRunCompleted, payload, now)
		}
	} else {
		log.Printf("list run.completed MCP event subscriptions: %v", err)
	}

	if ev.RunID == "" {
		return
	}
	grant, isAutomation, err := s.repo.GetAutomationRunGrant(ctx, ev.RunID)
	if err != nil {
		log.Printf("check automation grant for run %s: %v", ev.RunID, err)
		return
	}
	if !isAutomation {
		return
	}
	if subs, err := s.repo.ListActiveEventSubscriptionsForEvent(ctx, repository.MCPEventAutomationCompleted, now); err == nil {
		payload := map[string]any{
			"run_id":          ev.RunID,
			"session_id":      ev.SessionID,
			"automation_id":   grant.AutomationID,
			"automation_name": grant.AutomationName,
			"status":          runStatus,
			"outcome_reason":  outcomeReason,
		}
		for _, active := range subs {
			if !active.Client.AllowsSession(ev.SessionID) {
				continue
			}
			if !matchesFilterArg(active.Subscription.ArgumentsJSON, "automation_id", grant.AutomationID) {
				continue
			}
			s.trySubmitJob(ctx, sched, active.Subscription, repository.MCPEventAutomationCompleted, payload, now)
		}
	} else {
		log.Printf("list automation.completed MCP event subscriptions: %v", err)
	}
}

func (s *Server) enqueueDelegationFinishedDeliveries(ctx context.Context, ev events.Event, sched *deliveryScheduler) {
	now := s.now().UTC()
	subs, err := s.repo.ListActiveEventSubscriptionsForEvent(ctx, repository.MCPEventDelegationFinished, now)
	if err != nil {
		log.Printf("list delegation.finished MCP event subscriptions: %v", err)
		return
	}
	if len(subs) == 0 {
		return
	}
	var raw map[string]any
	if ev.PayloadJSON != "" {
		_ = json.Unmarshal([]byte(ev.PayloadJSON), &raw)
	}
	parentRunID := stringField(raw, "parentRunId", 128)
	if parentRunID == "" {
		parentRunID = ev.RunID
	}
	payload := map[string]any{
		"delegation_id":       stringField(raw, "delegationId", 128),
		"parent_run_id":       parentRunID,
		"child_run_id":        stringField(raw, "childRunId", 128),
		"session_id":          ev.SessionID,
		"profile_id":          stringField(raw, "profileId", 128),
		"display_name":        stringField(raw, "displayName", 256),
		"state":               stringField(raw, "state", 64),
		"summary":             stringField(raw, "summary", 512),
		"continuation_run_id": stringField(raw, "continuationRunId", 128),
	}
	for _, active := range subs {
		if !active.Client.AllowsSession(ev.SessionID) {
			continue
		}
		if !matchesFilterArg(active.Subscription.ArgumentsJSON, "session_id", ev.SessionID) {
			continue
		}
		s.trySubmitJob(ctx, sched, active.Subscription, repository.MCPEventDelegationFinished, payload, now)
	}
}

func (s *Server) enqueueAttentionChangedDeliveries(ctx context.Context, sched *deliveryScheduler) {
	now := s.now().UTC()
	subs, err := s.repo.ListActiveEventSubscriptionsForEvent(ctx, repository.MCPEventAttentionChanged, now)
	if err != nil {
		log.Printf("list attention.changed MCP event subscriptions: %v", err)
		return
	}
	if len(subs) == 0 {
		return
	}
	payload := map[string]any{"reason": "attention_queue_changed"}
	for _, active := range subs {
		s.trySubmitJob(ctx, sched, active.Subscription, repository.MCPEventAttentionChanged, payload, now)
	}
}

func (s *Server) trySubmitJob(
	ctx context.Context,
	sched *deliveryScheduler,
	sub repository.InboundMCPEventSubscription,
	eventName string,
	payload map[string]any,
	now time.Time,
) {
	eventID := ids.New("evt")
	envelope := map[string]any{
		"eventId":   eventID,
		"name":      eventName,
		"timestamp": now.UTC().Format(time.RFC3339),
		"data":      payload,
		"cursor":    nil,
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("marshal MCP event %s for %s: %v", eventName, sub.SubscriptionID, err)
		return
	}
	if len(body) > webhooksign.MaxEventPayloadBytes {
		s.record(ctx, "", "mcp", sub.ClientID, "inbound_mcp.event.delivery_failed", sub.SubscriptionID, map[string]any{
			"clientId":       sub.ClientID,
			"subscriptionId": sub.SubscriptionID,
			"eventName":      eventName,
			"eventId":        eventID,
			"callbackHost":   callbackHost(sub.CallbackURL),
			"status":         "failed",
			"reason":         "payload_too_large",
		})
		return
	}
	job := deliveryJob{
		subscription: sub,
		eventID:      eventID,
		eventName:    eventName,
		body:         body,
	}
	if accepted, closed := sched.enqueue(job); !accepted && !closed {
		s.recordQueueFull(ctx, job)
	}
}

func (s *Server) recordQueueFull(ctx context.Context, job deliveryJob) {
	log.Printf("MCP event delivery queue full; dropping %s for %s", job.eventName, job.subscription.SubscriptionID)
	s.record(ctx, "", "mcp", job.subscription.ClientID, "inbound_mcp.event.delivery_failed", job.subscription.SubscriptionID, map[string]any{
		"clientId":       job.subscription.ClientID,
		"subscriptionId": job.subscription.SubscriptionID,
		"eventName":      job.eventName,
		"eventId":        job.eventID,
		"callbackHost":   callbackHost(job.subscription.CallbackURL),
		"status":         "failed",
		"reason":         "queue_full",
	})
}

func (s *Server) deliverEventJob(intakeCtx, deliverCtx context.Context, sched *deliveryScheduler, job deliveryJob) {
	if intakeCtx.Err() != nil {
		return
	}
	now := s.now().UTC()
	deliverable, err := s.repo.InboundMCPEventSubscriptionDeliverable(deliverCtx, job.subscription.SubscriptionID, now)
	if err != nil || !deliverable {
		return
	}

	sub, err := s.repo.GetInboundMCPEventSubscription(deliverCtx, job.subscription.SubscriptionID)
	if err != nil {
		return
	}

	attemptsDone := job.attempt + 1
	httpStatus, stopRetry, autoRevoke, reason := s.deliverAttempt(deliverCtx, sub, job.eventID, job.body, now)
	if httpStatus >= http.StatusOK && httpStatus < http.StatusMultipleChoices {
		s.record(deliverCtx, "", "mcp", sub.ClientID, "inbound_mcp.event.delivered", sub.SubscriptionID, map[string]any{
			"clientId":       sub.ClientID,
			"subscriptionId": sub.SubscriptionID,
			"eventName":      job.eventName,
			"eventId":        job.eventID,
			"callbackHost":   callbackHost(sub.CallbackURL),
			"httpStatus":     httpStatus,
			"attempt":        attemptsDone,
			"status":         "delivered",
		})
		return
	}

	if autoRevoke {
		if revokeErr := s.repo.RevokeInboundMCPEventSubscription(context.WithoutCancel(deliverCtx), sub.SubscriptionID); revokeErr != nil {
			log.Printf("auto-revoke gone MCP event subscription %s: %v", sub.SubscriptionID, revokeErr)
		}
		s.invalidateVerificationCacheForURL(sub.ClientID, sub.CallbackURL)
	}

	if !stopRetry && job.attempt < len(s.retryBackoffs) {
		nextJob := job
		nextJob.attempt++
		delay := s.retryBackoffs[job.attempt]
		sched.scheduleRetry(intakeCtx, delay, nextJob, func(dropped deliveryJob) {
			s.recordQueueFull(deliverCtx, dropped)
		})
		return
	}

	s.record(deliverCtx, "", "mcp", sub.ClientID, "inbound_mcp.event.delivery_failed", sub.SubscriptionID, map[string]any{
		"clientId":       sub.ClientID,
		"subscriptionId": sub.SubscriptionID,
		"eventName":      job.eventName,
		"eventId":        job.eventID,
		"callbackHost":   callbackHost(sub.CallbackURL),
		"httpStatus":     httpStatus,
		"attempts":       attemptsDone,
		"autoRevoked":    autoRevoke,
		"status":         "failed",
		"reason":         reason,
	})
}

func (s *Server) deliverAttempt(
	ctx context.Context,
	sub repository.InboundMCPEventSubscription,
	eventID string,
	body []byte,
	now time.Time,
) (httpStatus int, stopRetry bool, autoRevoke bool, reason string) {
	if s.sealer == nil {
		return 0, true, false, "secret_storage_unconfigured"
	}

	rawCurrent, err := s.sealer.Open(sub.SecretCiphertext, []byte(sub.SubscriptionID))
	if err != nil {
		return 0, true, false, "secret_unreadable"
	}
	defer webhooksign.ZeroBytes(rawCurrent)

	currentKey, err := webhooksign.ParseSecret(string(rawCurrent))
	if err != nil {
		return 0, true, false, "secret_invalid"
	}
	defer webhooksign.ZeroBytes(currentKey)

	keys := [][]byte{currentKey}
	secretsToRedact := []string{string(rawCurrent)}

	if len(sub.PreviousSecretCiphertext) > 0 && sub.PreviousSecretExpiresAt != "" {
		if prevExp, parseErr := time.Parse(time.RFC3339Nano, sub.PreviousSecretExpiresAt); parseErr == nil && now.Before(prevExp) {
			if rawPrev, openErr := s.sealer.Open(sub.PreviousSecretCiphertext, []byte(sub.SubscriptionID)); openErr == nil {
				defer webhooksign.ZeroBytes(rawPrev)
				if prevKey, keyErr := webhooksign.ParseSecret(string(rawPrev)); keyErr == nil {
					defer webhooksign.ZeroBytes(prevKey)
					keys = append(keys, prevKey)
					secretsToRedact = append(secretsToRedact, string(rawPrev))
				}
			}
		}
	}

	ts := now.UTC().Unix()
	signature := webhooksign.SignMultiple(keys, eventID, ts, body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.CallbackURL, bytes.NewReader(body))
	if err != nil {
		return 0, true, false, "invalid_callback_url"
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("webhook-id", eventID)
	req.Header.Set("webhook-timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("webhook-signature", signature)
	req.Header.Set("X-MCP-Subscription-Id", sub.SubscriptionID)

	resp, err := s.outboundHTTPClient().Do(req)
	if err != nil {
		redacted := err
		for _, sec := range secretsToRedact {
			redacted = webhooksign.RedactError(redacted, sec)
		}
		var retryable interface{ Retryable() bool }
		if errors.As(redacted, &retryable) && !retryable.Retryable() {
			return 0, true, false, sanitizeAuditString(redacted.Error(), 256)
		}
		return 0, false, false, sanitizeAuditString(redacted.Error(), 256)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	switch {
	case resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices:
		return resp.StatusCode, true, false, ""
	case resp.StatusCode == http.StatusGone:
		return resp.StatusCode, true, true, "gone"
	case resp.StatusCode == http.StatusRequestEntityTooLarge:
		return resp.StatusCode, true, false, "payload_too_large"
	default:
		return resp.StatusCode, false, false, fmt.Sprintf("http_%d", resp.StatusCode)
	}
}

func matchesFilterArg(argumentsJSON, key, actual string) bool {
	if argumentsJSON == "" || argumentsJSON == "{}" {
		return true
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(argumentsJSON), &parsed); err != nil {
		return false
	}
	expected, ok := parsed[key].(string)
	if !ok || expected == "" {
		return true
	}
	return expected == actual
}

func stringField(raw map[string]any, key string, maxBytes int) string {
	if raw == nil {
		return ""
	}
	val, _ := raw[key].(string)
	out, _ := truncateUTF8Bytes(val, maxBytes)
	return out
}
