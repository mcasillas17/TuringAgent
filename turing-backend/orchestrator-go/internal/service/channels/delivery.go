package channels

import (
	"context"
	"fmt"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// EnqueueDeliverable enforces F14 host-owned outbound notification rules:
//   - Only the closed, host-owned set of reasons is accepted.
//   - One binding destination per subject with zero fallback to other bindings.
//   - Oversize payloads are NEVER silently cut or split: when the binding
//     allows pointer fallback, an orchestrator-written pointer to the native
//     Turing app is queued instead; otherwise the deliverable is refused and
//     recorded locally as a content-free drop.
func (s *Server) EnqueueDeliverable(
	ctx context.Context,
	binding repository.ChannelBinding,
	runID string,
	deliveryKey string,
	subjectID string,
	reason string,
	stateVersion int64,
	text string,
) (repository.ChannelDelivery, error) {
	if !repository.ValidChannelDeliveryReason(reason) {
		return repository.ChannelDelivery{}, repository.ErrChannelDeliveryReasonInvalid
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return repository.ChannelDelivery{}, repository.ErrChannelBindingInvalid
	}
	nowTime := s.now().UTC()
	if s.exceedsPlatformPayloadLimit(binding.Platform, trimmed) {
		if !binding.AllowPointerFallback {
			dropped, err := s.repo.RecordDroppedChannelDelivery(ctx, repository.RecordDroppedChannelDeliveryInput{
				BindingID:          binding.BindingID,
				SessionID:          binding.SessionID,
				RunID:              runID,
				DeliveryKey:        deliveryKey,
				SubjectID:          subjectID,
				Reason:             reason,
				StateVersion:       stateVersion,
				TerminalReasonCode: "payload_oversize_refused",
				Now:                nowTime,
			})
			if err != nil {
				return repository.ChannelDelivery{}, err
			}
			if dropped.Status == repository.ChannelDeliveryStatusDropped && dropped.StateVersion == stateVersion {
				s.recordAudit(ctx, runID, "system", binding.BindingID, "channel.delivery.dropped", dropped.DeliveryID, map[string]any{
					"status": "dropped",
					"reason": "payload_oversize_refused",
				})
			}
			return dropped, nil
		}
		pointer := fmt.Sprintf("Result ready in Turing (%s). The full output exceeds this channel's size limit; open the Turing app to view it.", binding.DisplayName)
		res, err := s.repo.EnqueueChannelDelivery(ctx, repository.EnqueueChannelDeliveryInput{
			BindingID:     binding.BindingID,
			SessionID:     binding.SessionID,
			RunID:         runID,
			DeliveryKey:   deliveryKey,
			SubjectID:     subjectID,
			Reason:        reason,
			StateVersion:  stateVersion,
			PayloadText:   pointer,
			IsPointerOnly: true,
			Now:           nowTime,
		})
		if err != nil {
			return repository.ChannelDelivery{}, err
		}
		if res.Inserted || res.Replaced {
			s.notifyDeliveryEnqueued()
		}
		return res.Delivery, nil
	}

	res, err := s.repo.EnqueueChannelDelivery(ctx, repository.EnqueueChannelDeliveryInput{
		BindingID:     binding.BindingID,
		SessionID:     binding.SessionID,
		RunID:         runID,
		DeliveryKey:   deliveryKey,
		SubjectID:     subjectID,
		Reason:        reason,
		StateVersion:  stateVersion,
		PayloadText:   trimmed,
		IsPointerOnly: false,
		Now:           nowTime,
	})
	if err != nil {
		return repository.ChannelDelivery{}, err
	}
	if res.Inserted || res.Replaced {
		s.notifyDeliveryEnqueued()
	}
	return res.Delivery, nil
}

func (s *Server) exceedsPlatformPayloadLimit(platform, text string) bool {
	return repository.ExceedsChannelPlatformPayloadLimit(platform, text, s.maxPayloadBytes, s.explicitMaxPayloadBytes)
}
