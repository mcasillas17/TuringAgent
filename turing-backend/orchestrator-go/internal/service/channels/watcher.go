package channels

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const watcherHandleTimeout = 5 * time.Second

// StartWatcher subscribes strictly to terminal run outcomes and native
// approval obligations (F14.1: started, progress, token deltas, retries, and
// queued states are never subscribed to and never produce channel sends).
func (s *Server) StartWatcher() {
	if s.bus == nil {
		return
	}
	s.watchMu.Lock()
	if s.watchRunning {
		s.watchMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.watchCancel = cancel
	s.watchDone = done
	s.watchRunning = true
	s.watchMu.Unlock()

	eventCh, unsub := s.bus.SubscribeTypes(
		"agent.run.completed",
		"agent.run.failed",
		"approval.requested",
	)
	go func() {
		defer close(done)
		defer unsub()
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-eventCh:
				if !ok {
					return
				}
				s.handleBusEvent(ctx, ev)
			}
		}
	}()
}

// StopWatcher cleanly terminates the outbound event watcher.
func (s *Server) StopWatcher() {
	s.watchMu.Lock()
	if !s.watchRunning {
		s.watchMu.Unlock()
		return
	}
	cancel := s.watchCancel
	done := s.watchDone
	s.watchRunning = false
	s.watchCancel = nil
	s.watchDone = nil
	s.watchMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (s *Server) handleBusEvent(parent context.Context, ev events.Event) {
	if strings.TrimSpace(ev.SessionID) == "" || strings.TrimSpace(ev.RunID) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(parent, watcherHandleTimeout)
	defer cancel()

	// Strictly gate outbound channel replies/obligations on runs that actually
	// originated from a channel inbound event on that exact binding. Native-app
	// turns, pre-binding runs, and rebound sessions never leak replies to Slack
	// (MEM-017, F14).
	inbound, originatedFromChannel, err := s.repo.GetChannelInboundEventByRunID(ctx, ev.RunID)
	if err != nil {
		if parent.Err() == nil {
			log.Printf("channels: lookup inbound origin for run %s: %v", ev.RunID, err)
		}
		return
	}
	if !originatedFromChannel || inbound.SessionID != ev.SessionID {
		// F14.2 / PRS-001: check whether this terminal run belongs to an
		// automation whose owner setting explicitly pushes results to a single
		// channel binding (default: failures_only, never a model's judgement,
		// zero fallback to other bindings, fenced by owner quiet switch).
		if ev.Type == "agent.run.completed" || ev.Type == "agent.run.failed" {
			s.handleAutomationResultPush(ctx, ev)
		}
		return
	}
	binding, err := s.repo.GetChannelBinding(ctx, inbound.BindingID)
	if err != nil {
		if !errors.Is(err, repository.ErrChannelBindingNotFound) && parent.Err() == nil {
			log.Printf("channels: lookup binding %s: %v", inbound.BindingID, err)
		}
		return
	}
	if binding.Status != repository.ChannelBindingStatusActive {
		return
	}

	switch ev.Type {
	case "agent.run.completed":
		if ev.RunID == "" {
			return
		}
		run, err := s.repo.GetRun(ctx, ev.RunID)
		if err != nil {
			log.Printf("channels: load completed run %s: %v", ev.RunID, err)
			return
		}
		reply := strings.TrimSpace(run.AssistantContent)
		if reply == "" {
			reply = "Completed in Turing. Open the Turing app to inspect the conversation."
		}
		if _, err := s.EnqueueDeliverable(
			ctx, binding, ev.RunID, "turn:"+ev.RunID, ev.RunID,
			repository.ChannelDeliveryReasonTurnReply, 1, reply,
		); err != nil && !errors.Is(err, repository.ErrChannelBindingRevoked) {
			log.Printf("channels: enqueue turn reply for run %s: %v", ev.RunID, err)
		}
	case "agent.run.failed":
		if ev.RunID == "" {
			return
		}
		if _, err := s.EnqueueDeliverable(
			ctx, binding, ev.RunID, "result:"+ev.RunID, ev.RunID,
			repository.ChannelDeliveryReasonUsableResult, 1,
			"Your Turing run could not be completed. Open the Turing app for details.",
		); err != nil && !errors.Is(err, repository.ErrChannelBindingRevoked) {
			log.Printf("channels: enqueue failure notice for run %s: %v", ev.RunID, err)
		}
	case "approval.requested":
		subject := ev.EventID
		if subject == "" {
			subject = ev.RunID
		}
		if subject == "" {
			return
		}
		// Approvals ALWAYS stay in Turing's native app: send only a short
		// host-written obligation pointer with zero tool arguments or secrets.
		if _, err := s.EnqueueDeliverable(
			ctx, binding, ev.RunID, "approval:"+subject, subject,
			repository.ChannelDeliveryReasonActionableObligation, 1,
			"Approval needed in Turing for a pending action. Open the Turing app to review and decide.",
		); err != nil && !errors.Is(err, repository.ErrChannelBindingRevoked) {
			log.Printf("channels: enqueue approval obligation for %s: %v", subject, err)
		}
	}
}

// handleAutomationResultPush enforces F14.2 + F14.5 + TUR-028a for automation
// run completions through a single atomic repository decision so each run is
// decided at most once and never re-sent after 7-day ledger pruning, never
// bursts after quiet lifts, and never floods old history.
func (s *Server) handleAutomationResultPush(ctx context.Context, ev events.Event) {
	s.decideAndPushAutomationResult(ctx, ev.RunID)
}

func (s *Server) decideAndPushAutomationResult(ctx context.Context, runID string) {
	res, err := s.repo.DecideAutomationResultPush(ctx, repository.DecideAutomationResultPushInput{
		RunID:                   runID,
		MaxPayloadBytes:         s.maxPayloadBytes,
		ExplicitMaxPayloadBytes: s.explicitMaxPayloadBytes,
		Now:                     s.now().UTC(),
	})
	if err != nil {
		log.Printf("channels: decide automation result push for run %s: %v", runID, err)
		return
	}
	if res.Enqueued {
		s.notifyDeliveryEnqueued()
	}
	if res.Dropped {
		s.recordAudit(ctx, runID, "system", res.Delivery.BindingID, "channel.delivery.dropped", res.Delivery.DeliveryID, map[string]any{
			"status": "dropped",
			"reason": "payload_oversize_refused",
		})
	}
}
