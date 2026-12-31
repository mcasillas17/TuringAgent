// Package reminders implements the owner-only prospective memory and reminders
// service (PRS-001). Reminders are structured relational state (never prose
// hidden in beliefs), evaluate due times deterministically in IANA timezones,
// enforce F14 at-most-once outward delivery per state version, respect the
// owner's quiet switch, surface due and missed reminders in Needs-you, and
// never smuggle unattended tool permission.
package reminders

import (
	"context"
	"errors"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	maxRemindersProcessedPerTick = 50
	maxSnoozeDurationMinutes     = 365 * 24 * 60
)

// AttentionHints notifies subscribers when Needs-you reminder rows change.
type AttentionHints interface {
	PublishAttentionChanged()
}

// ChannelNotifier wakes an attached channel adapter after a due reminder
// enqueues an outbound delivery.
type ChannelNotifier interface {
	NotifyDeliveryEnqueued()
}

type Server struct {
	turingv1.UnimplementedReminderServiceServer
	repo            *repository.Repository
	hints           AttentionHints
	channelNotifier ChannelNotifier
	maxPayloadBytes int
	now             func() time.Time
}

func New(repo *repository.Repository) *Server {
	return &Server{
		repo: repo,
		now:  time.Now,
	}
}

func (s *Server) SetAttentionHints(hints AttentionHints) {
	s.hints = hints
}

func (s *Server) SetChannelNotifier(notifier ChannelNotifier) {
	s.channelNotifier = notifier
}

func (s *Server) SetClock(now func() time.Time) {
	if now == nil {
		s.now = time.Now
		return
	}
	s.now = now
}

func (s *Server) SetMaxPayloadBytes(limit int) {
	if limit > 0 {
		s.maxPayloadBytes = limit
	}
}

func (s *Server) hintAttention() {
	if s.hints != nil {
		s.hints.PublishAttentionChanged()
	}
}

func (s *Server) CreateReminder(ctx context.Context, req *turingv1.CreateReminderRequest) (*turingv1.Reminder, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	var dueAt *time.Time
	if ts := req.GetDueAt(); ts != nil {
		if !ts.IsValid() {
			return nil, status.Error(codes.InvalidArgument, "due_at is invalid")
		}
		t := ts.AsTime().UTC()
		dueAt = &t
	}
	created, err := s.repo.CreateReminder(ctx, repository.CreateReminderInput{
		Title:            req.GetTitle(),
		Body:             req.GetBody(),
		DueAt:            dueAt,
		Timezone:         req.GetTimezone(),
		LocalDueWall:     req.GetLocalDueWall(),
		SessionID:        req.GetSessionId(),
		AutomationID:     req.GetAutomationId(),
		ChannelBindingID: req.GetChannelBindingId(),
	})
	if err != nil {
		return nil, reminderError(err, "create reminder failed")
	}
	return toProto(created), nil
}

func (s *Server) GetReminder(ctx context.Context, req *turingv1.GetReminderRequest) (*turingv1.Reminder, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	rem, err := s.repo.GetReminder(ctx, req.GetReminderId())
	if err != nil {
		return nil, reminderError(err, "get reminder failed")
	}
	return toProto(rem), nil
}

func (s *Server) ListReminders(ctx context.Context, req *turingv1.ListRemindersRequest) (*turingv1.ListRemindersResponse, error) {
	var statuses []string
	var includeTerminal bool
	var limit int
	if req != nil {
		if req.GetLimit() < 0 || req.GetLimit() > 200 {
			return nil, status.Error(codes.InvalidArgument, "limit must be between 0 and 200")
		}
		limit = int(req.GetLimit())
		includeTerminal = req.GetIncludeTerminal()
		for _, st := range req.GetStatuses() {
			name, err := statusFromProto(st)
			if err != nil {
				return nil, err
			}
			statuses = append(statuses, name)
		}
	}
	items, err := s.repo.ListReminders(ctx, repository.ListRemindersInput{
		Statuses:        statuses,
		IncludeTerminal: includeTerminal,
		Limit:           limit,
	})
	if err != nil {
		return nil, reminderError(err, "list reminders failed")
	}
	out := make([]*turingv1.Reminder, 0, len(items))
	for _, item := range items {
		out = append(out, toProto(item))
	}
	return &turingv1.ListRemindersResponse{Reminders: out}, nil
}

func (s *Server) UpdateReminder(ctx context.Context, req *turingv1.UpdateReminderRequest) (*turingv1.Reminder, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	var dueAt *time.Time
	if ts := req.GetDueAt(); ts != nil {
		if !ts.IsValid() {
			return nil, status.Error(codes.InvalidArgument, "due_at is invalid")
		}
		t := ts.AsTime().UTC()
		dueAt = &t
	}
	updated, err := s.repo.UpdateReminder(ctx, req.GetReminderId(), repository.UpdateReminderInput{
		Title:                 req.GetTitle(),
		Body:                  req.GetBody(),
		DueAt:                 dueAt,
		Timezone:              req.GetTimezone(),
		LocalDueWall:          req.GetLocalDueWall(),
		PreserveWallTime:      req.GetPreserveWallTime(),
		SessionID:             req.GetSessionId(),
		AutomationID:          req.GetAutomationId(),
		ChannelBindingID:      req.GetChannelBindingId(),
		ClearSessionID:        req.GetClearSessionId(),
		ClearAutomationID:     req.GetClearAutomationId(),
		ClearChannelBindingID: req.GetClearChannelBindingId(),
	})
	if err != nil {
		return nil, reminderError(err, "update reminder failed")
	}
	s.hintAttention()
	return toProto(updated), nil
}

func (s *Server) SnoozeReminder(ctx context.Context, req *turingv1.SnoozeReminderRequest) (*turingv1.Reminder, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	nowUTC := s.now().UTC()
	var target time.Time
	switch {
	case req.GetSnoozeUntil() != nil:
		if !req.GetSnoozeUntil().IsValid() {
			return nil, status.Error(codes.InvalidArgument, "snooze_until is invalid")
		}
		target = req.GetSnoozeUntil().AsTime().UTC()
	case req.GetDurationMinutes() > 0:
		if req.GetDurationMinutes() > maxSnoozeDurationMinutes {
			return nil, status.Error(codes.InvalidArgument, "duration_minutes is too large")
		}
		target = nowUTC.Add(time.Duration(req.GetDurationMinutes()) * time.Minute)
	default:
		return nil, status.Error(codes.InvalidArgument, "snooze_until or positive duration_minutes is required")
	}
	updated, err := s.repo.SnoozeReminder(ctx, req.GetReminderId(), target, nowUTC)
	if err != nil {
		return nil, reminderError(err, "snooze reminder failed")
	}
	s.hintAttention()
	return toProto(updated), nil
}

func (s *Server) CompleteReminder(ctx context.Context, req *turingv1.CompleteReminderRequest) (*turingv1.Reminder, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	updated, err := s.repo.CompleteReminder(ctx, req.GetReminderId())
	if err != nil {
		return nil, reminderError(err, "complete reminder failed")
	}
	s.hintAttention()
	return toProto(updated), nil
}

func (s *Server) CancelReminder(ctx context.Context, req *turingv1.CancelReminderRequest) (*turingv1.Reminder, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	updated, err := s.repo.CancelReminder(ctx, req.GetReminderId())
	if err != nil {
		return nil, reminderError(err, "cancel reminder failed")
	}
	s.hintAttention()
	return toProto(updated), nil
}

func (s *Server) DeleteReminder(ctx context.Context, req *turingv1.DeleteReminderRequest) (*turingv1.DeleteReminderResponse, error) {
	if req == nil || strings.TrimSpace(req.GetReminderId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "reminder_id is required")
	}
	if err := s.repo.DeleteReminder(ctx, req.GetReminderId()); err != nil {
		return nil, reminderError(err, "delete reminder failed")
	}
	s.hintAttention()
	return &turingv1.DeleteReminderResponse{}, nil
}

// ProcessDueRemindersDuty runs on the orchestrator's maintenance.Loop,
// processing at most maxRemindersProcessedPerTick due reminders per tick so a
// large backlog stays bounded and never starves other maintenance duties.
func (s *Server) ProcessDueRemindersDuty(ctx context.Context) error {
	nowUTC := s.now().UTC()
	attentionChanged := false
	channelEnqueued := false
	for range maxRemindersProcessedPerTick {
		if err := ctx.Err(); err != nil {
			return err
		}
		outcome, err := s.repo.ProcessNextDueReminder(ctx, nowUTC, s.maxPayloadBytes)
		if err != nil {
			return err
		}
		if !outcome.Found {
			break
		}
		attentionChanged = attentionChanged || outcome.AttentionChanged
		channelEnqueued = channelEnqueued || outcome.ChannelEnqueued
	}
	if channelEnqueued && s.channelNotifier != nil {
		s.channelNotifier.NotifyDeliveryEnqueued()
	}
	if attentionChanged {
		s.hintAttention()
	}
	return nil
}

func reminderError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrReminderNotFound):
		return status.Error(codes.NotFound, "reminder not found")
	case errors.Is(err, repository.ErrReminderTitleEmpty),
		errors.Is(err, repository.ErrReminderTitleTooLong),
		errors.Is(err, repository.ErrReminderBodyTooLong),
		errors.Is(err, repository.ErrReminderTimezoneInvalid),
		errors.Is(err, repository.ErrReminderDueInvalid),
		errors.Is(err, repository.ErrReminderStatusInvalid),
		errors.Is(err, repository.ErrReminderSnoozeInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrReminderTerminalImmutable),
		errors.Is(err, repository.ErrReminderLinkSessionInvalid),
		errors.Is(err, repository.ErrReminderLinkChannelInvalid),
		errors.Is(err, repository.ErrReminderLinkAutomationAbsent):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func statusFromProto(st turingv1.ReminderStatus) (string, error) {
	switch st {
	case turingv1.ReminderStatus_REMINDER_STATUS_PENDING:
		return repository.ReminderStatusPending, nil
	case turingv1.ReminderStatus_REMINDER_STATUS_DUE:
		return repository.ReminderStatusDue, nil
	case turingv1.ReminderStatus_REMINDER_STATUS_DELIVERED:
		return repository.ReminderStatusDelivered, nil
	case turingv1.ReminderStatus_REMINDER_STATUS_SNOOZED:
		return repository.ReminderStatusSnoozed, nil
	case turingv1.ReminderStatus_REMINDER_STATUS_COMPLETED:
		return repository.ReminderStatusCompleted, nil
	case turingv1.ReminderStatus_REMINDER_STATUS_CANCELLED:
		return repository.ReminderStatusCancelled, nil
	default:
		return "", status.Error(codes.InvalidArgument, "reminder status is invalid")
	}
}

func statusToProto(st string) turingv1.ReminderStatus {
	switch st {
	case repository.ReminderStatusPending:
		return turingv1.ReminderStatus_REMINDER_STATUS_PENDING
	case repository.ReminderStatusDue:
		return turingv1.ReminderStatus_REMINDER_STATUS_DUE
	case repository.ReminderStatusDelivered:
		return turingv1.ReminderStatus_REMINDER_STATUS_DELIVERED
	case repository.ReminderStatusSnoozed:
		return turingv1.ReminderStatus_REMINDER_STATUS_SNOOZED
	case repository.ReminderStatusCompleted:
		return turingv1.ReminderStatus_REMINDER_STATUS_COMPLETED
	case repository.ReminderStatusCancelled:
		return turingv1.ReminderStatus_REMINDER_STATUS_CANCELLED
	default:
		return turingv1.ReminderStatus_REMINDER_STATUS_UNSPECIFIED
	}
}

func deliveryStatusToProto(st string) turingv1.ReminderDeliveryStatus {
	switch st {
	case repository.ReminderDeliveryNone:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_NONE
	case repository.ReminderDeliveryInAppOnly:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_IN_APP_ONLY
	case repository.ReminderDeliveryQueued:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_QUEUED
	case repository.ReminderDeliverySent:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_SENT
	case repository.ReminderDeliveryMissed:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_MISSED
	case repository.ReminderDeliveryRefused:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_REFUSED
	case repository.ReminderDeliverySkippedQuiet:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_SKIPPED_QUIET
	default:
		return turingv1.ReminderDeliveryStatus_REMINDER_DELIVERY_STATUS_UNSPECIFIED
	}
}

func toProto(rem repository.Reminder) *turingv1.Reminder {
	return &turingv1.Reminder{
		ReminderId:           rem.ReminderID,
		Title:                rem.Title,
		Body:                 rem.Body,
		DueAt:                parseTS(rem.DueAt),
		Timezone:             rem.Timezone,
		LocalDueWall:         rem.LocalDueWall,
		Status:               statusToProto(rem.Status),
		StateVersion:         rem.StateVersion,
		LastDeliveredVersion: rem.LastDeliveredVersion,
		LastDeliveredAt:      parseTS(rem.LastDeliveredAt),
		DeliveryStatus:       deliveryStatusToProto(rem.DeliveryStatus),
		DeliveryReasonCode:   rem.DeliveryReasonCode,
		SnoozedUntil:         parseTS(rem.SnoozedUntil),
		CompletedAt:          parseTS(rem.CompletedAt),
		CancelledAt:          parseTS(rem.CancelledAt),
		SessionId:            rem.SessionID,
		AutomationId:         rem.AutomationID,
		ChannelBindingId:     rem.ChannelBindingID,
		CreatedAt:            parseTS(rem.CreatedAt),
		UpdatedAt:            parseTS(rem.UpdatedAt),
	}
}

func parseTS(raw string) *timestamppb.Timestamp {
	if raw == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}
