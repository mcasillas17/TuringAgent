package runtime

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultApprovalRedeliveryInterval = 2 * time.Second
	approvalDeliveryBatchLimit        = 100
)

// approvalDeliveryRef binds one queued RuntimeApprovalUpdated command to its
// exact durable ledger row and generation (TUR-024 / F21).
type approvalDeliveryRef struct {
	approvalID     string
	runID          string
	assignmentID   string
	attempt        int
	stateVersion   int64
	generation     int64
	approvalStatus string
}

func (s *Server) approvalRedeliveryInterval() time.Duration {
	if s.dispatch.ApprovalRedeliveryInterval > 0 {
		return s.dispatch.ApprovalRedeliveryInterval
	}
	return defaultApprovalRedeliveryInterval
}

func (s *Server) approvalDeliveryNow() time.Time {
	if s.queueNow != nil {
		return s.queueNow().UTC()
	}
	return time.Now().UTC()
}

// tryBeginApprovalDelivery enforces single-in-flight coalescing per approval
// while letting a strictly newer generation or state_version supersede an
// older in-flight attempt (F21).
func (s *Server) tryBeginApprovalDelivery(ref approvalDeliveryRef) bool {
	s.deliveryMu.Lock()
	defer s.deliveryMu.Unlock()
	if s.inFlightDeliveries == nil {
		s.inFlightDeliveries = map[string]approvalDeliveryRef{}
	}
	if existing, ok := s.inFlightDeliveries[ref.approvalID]; ok {
		if existing.generation > ref.generation || existing.stateVersion > ref.stateVersion {
			return false
		}
		if existing.generation == ref.generation && existing.stateVersion == ref.stateVersion {
			return false
		}
	}
	s.inFlightDeliveries[ref.approvalID] = ref
	return true
}

func (s *Server) isApprovalDeliverySupersededInFlight(ref approvalDeliveryRef) bool {
	s.deliveryMu.Lock()
	defer s.deliveryMu.Unlock()
	current, ok := s.inFlightDeliveries[ref.approvalID]
	if !ok {
		return false
	}
	return current.generation > ref.generation || current.stateVersion > ref.stateVersion
}

func (s *Server) finishApprovalDelivery(ref approvalDeliveryRef) {
	s.deliveryMu.Lock()
	defer s.deliveryMu.Unlock()
	current, ok := s.inFlightDeliveries[ref.approvalID]
	if ok && current.generation == ref.generation && current.stateVersion == ref.stateVersion {
		delete(s.inFlightDeliveries, ref.approvalID)
	}
}

func (s *Server) clearWorkerInFlightDeliveries(w *worker) {
	if w == nil {
		return
	}
	for {
		select {
		case cmd := <-w.commands:
			if cmd.approvalDelivery != nil {
				s.finishApprovalDelivery(*cmd.approvalDelivery)
			}
		default:
			return
		}
	}
}

func (s *Server) matchingWorkerForApprovalDelivery(key repository.ApprovalDeliveryKey) *worker {
	now := time.Now().UTC()
	for _, entry := range s.snapshotWorkers() {
		w := entry.worker
		w.mu.Lock()
		held, ok := w.assignments[key.RunID]
		live := !w.closed &&
			ok &&
			(w.lastHeartbeat.IsZero() || now.Before(w.lastHeartbeat.Add(s.dispatch.LeaseDuration)))
		w.mu.Unlock()
		if !live {
			continue
		}
		if key.AssignmentID != "" && held.attemptID != "" && held.attemptID != key.AssignmentID {
			continue
		}
		if key.AssignmentID != "" && held.attemptID == "" {
			continue
		}
		if key.Attempt > 0 && held.job != nil && held.job.GetAttempt() > 0 && int(held.job.GetAttempt()) != key.Attempt {
			continue
		}
		return w
	}
	return nil
}

func approvalExpiredAt(expiresAt string, at time.Time) bool {
	if expiresAt == "" {
		return false
	}
	deadline, err := time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil {
		return true
	}
	return !deadline.After(at)
}

// deliverApprovalRecord delivers one durable approval ledger row to its exact
// matching live waiter, deferring (without counting a failure) when no
// matching waiter is connected and closing obsolete/unreachable rows with
// generation-fenced updates (TUR-024 / F21).
func (s *Server) deliverApprovalRecord(ctx context.Context, rec repository.ApprovalDeliveryRecord) error {
	now := s.approvalDeliveryNow()
	switch rec.ApprovalStatus {
	case "approved":
		if rec.CurrentApprovalStatus == "consumed" {
			_, err := s.repo.MarkApprovalDeliveryDelivered(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if rec.CurrentApprovalStatus != "approved" {
			_, err := s.repo.MarkApprovalDeliverySuperseded(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if !isActiveRunStatus(rec.CurrentRunStatus) {
			_, err := s.repo.MarkApprovalDeliverySuperseded(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if rec.Key.AssignmentID != "" && rec.CurrentRunAttemptID != "" && rec.CurrentRunAttemptID != rec.Key.AssignmentID {
			_, err := s.repo.MarkApprovalDeliverySuperseded(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if rec.CurrentRunStateVersion > rec.Key.StateVersion && rec.CurrentRunStatus != runningRunStatus {
			_, err := s.repo.MarkApprovalDeliverySuperseded(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if approvalExpiredAt(rec.ApprovalExpiresAt, now) {
			// Expiry sweep will supersede this row with an 'expired' decision.
			return nil
		}
		if rec.ApprovalToken == "" {
			return nil
		}
	case "denied", "expired":
		if rec.CurrentRunStateVersion > rec.Key.StateVersion {
			_, err := s.repo.MarkApprovalDeliverySuperseded(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
			return err
		}
		if !rec.CurrentRunExecutionActive {
			_, err := s.repo.MarkApprovalDeliveryGone(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion, "waiter_gone")
			return err
		}
	default:
		return nil
	}

	owner := s.matchingWorkerForApprovalDelivery(rec.Key)
	if owner == nil {
		if rec.ApprovalStatus == "denied" || rec.ApprovalStatus == "expired" {
			s.releaseUnownedTerminalRun(ctx, rec.Key.RunID)
			run, err := s.repo.GetRun(ctx, rec.Key.RunID)
			if err == nil && !run.ExecutionActive {
				_, markErr := s.repo.MarkApprovalDeliveryGone(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion, "waiter_gone")
				return markErr
			}
		}
		_, err := s.repo.DeferApprovalDelivery(ctx, rec.Key.ApprovalID, rec.Generation, rec.Key.StateVersion)
		return err
	}

	ref := approvalDeliveryRef{
		approvalID:     rec.Key.ApprovalID,
		runID:          rec.Key.RunID,
		assignmentID:   rec.Key.AssignmentID,
		attempt:        rec.Key.Attempt,
		stateVersion:   rec.Key.StateVersion,
		generation:     rec.Generation,
		approvalStatus: rec.ApprovalStatus,
	}
	if !s.tryBeginApprovalDelivery(ref) {
		return nil
	}

	token := ""
	if rec.ApprovalStatus == "approved" {
		token = rec.ApprovalToken
	}
	cmd := workerCommand{
		command: &turingv1.RuntimeCommand{
			Command: &turingv1.RuntimeCommand_ApprovalUpdated{
				ApprovalUpdated: &turingv1.RuntimeApprovalUpdated{
					ApprovalId:          rec.Key.ApprovalID,
					ApprovalToken:       token,
					Status:              rec.ApprovalStatus,
					StateVersion:        rec.Key.StateVersion,
					RunId:               rec.Key.RunID,
					AssignmentAttemptId: rec.Key.AssignmentID,
					Attempt:             int32(rec.Key.Attempt),
				},
			},
		},
		approvalDelivery: &ref,
	}
	sendCtx, cancel := withDefaultTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := owner.enqueue(sendCtx, cmd); err != nil {
		s.finishApprovalDelivery(ref)
		if status.Code(err) == codes.Canceled {
			_, _ = s.repo.DeferApprovalDelivery(context.Background(), ref.approvalID, ref.generation, ref.stateVersion)
			return err
		}
		_, _ = s.repo.RecordApprovalDeliveryFailure(context.Background(), ref.approvalID, ref.generation, ref.stateVersion, "enqueue_failed")
		return err
	}
	return nil
}

// sendTrackedApprovalDelivery executes stream.Send for a ledger-tracked
// RuntimeApprovalUpdated command and records the generation-fenced outcome.
func (s *Server) sendTrackedApprovalDelivery(
	ctx context.Context,
	stream turingv1.RuntimeService_ConnectWorkerServer,
	connectedWorker *worker,
	queued workerCommand,
) error {
	ref := *queued.approvalDelivery
	defer s.finishApprovalDelivery(ref)

	if s.isApprovalDeliverySupersededInFlight(ref) {
		return nil
	}
	err := connectedWorker.commandSender(stream).send(ctx, queued.command)
	markCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err != nil {
		if _, markErr := s.repo.RecordApprovalDeliveryFailure(markCtx, ref.approvalID, ref.generation, ref.stateVersion, "stream_send_failed"); markErr != nil {
			log.Printf("record approval delivery failure for %s: %v", ref.approvalID, markErr)
		}
		return err
	}
	if ref.approvalStatus == "approved" {
		if _, markErr := s.repo.MarkApprovalDeliverySent(markCtx, ref.approvalID, ref.generation, ref.stateVersion); markErr != nil {
			log.Printf("mark approval delivery sent for %s: %v", ref.approvalID, markErr)
		}
		return nil
	}
	if _, markErr := s.repo.MarkApprovalDeliveryDelivered(markCtx, ref.approvalID, ref.generation, ref.stateVersion); markErr != nil {
		log.Printf("mark approval delivery delivered for %s: %v", ref.approvalID, markErr)
	}
	return nil
}

// DeliverPendingApprovalDecisions sweeps the durable approval_deliveries
// ledger and pushes any pending or unconfirmed-past-cooldown decision to its
// exact matching live waiter (TUR-024).
func (s *Server) DeliverPendingApprovalDecisions(ctx context.Context) error {
	deliveryCtx, cancel := withDefaultTimeout(ctx, 5*time.Second)
	defer cancel()
	cutoff := s.approvalDeliveryNow().Add(-s.approvalRedeliveryInterval())
	records, err := s.repo.ListDeliverableApprovalDeliveries(deliveryCtx, cutoff, approvalDeliveryBatchLimit)
	if err != nil {
		return err
	}
	var errs []error
	for _, rec := range records {
		if err := s.deliverApprovalRecord(deliveryCtx, rec); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Server) deliverPendingApprovalDecisionsForWorker(ctx context.Context, w *worker) {
	if w == nil {
		return
	}
	entries := w.assignmentEntries()
	if len(entries) == 0 {
		return
	}
	runIDs := make([]string, 0, len(entries))
	for _, held := range entries {
		if held.runID != "" {
			runIDs = append(runIDs, held.runID)
		}
	}
	if len(runIDs) == 0 {
		return
	}
	deliveryCtx, cancel := withDefaultTimeout(ctx, 5*time.Second)
	defer cancel()
	cutoff := s.approvalDeliveryNow().Add(-s.approvalRedeliveryInterval())
	records, err := s.repo.ListDeliverableApprovalDeliveriesForRuns(deliveryCtx, runIDs, cutoff, approvalDeliveryBatchLimit)
	if err != nil {
		log.Printf("list deliverable approval decisions for worker: %v", err)
		return
	}
	for _, rec := range records {
		if err := s.deliverApprovalRecord(deliveryCtx, rec); err != nil {
			log.Printf("deliver approval decision %s for worker: %v", rec.Key.ApprovalID, err)
		}
	}
}

func (s *Server) NotifyApprovalUpdated(ctx context.Context, runID string, approvalID string, approvalStatus string, approvalToken string) error {
	if approvalID != "" {
		rec, err := s.repo.GetApprovalDelivery(ctx, approvalID)
		if err == nil {
			return s.deliverApprovalRecord(ctx, rec)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	// Fallback when a caller invokes NotifyApprovalUpdated without a ledger
	// row (e.g. direct unit tests that bypass ApproveApprovalWithEvent).
	owner := s.workerForRun(runID)
	if owner == nil {
		if approvalStatus == "denied" || approvalStatus == "expired" {
			s.releaseUnownedTerminalRun(ctx, runID)
		}
		return nil
	}
	attemptID := ""
	attempt := int32(0)
	if held, ok := owner.assignmentForRun(runID); ok {
		attemptID = held.attemptID
		if held.job != nil {
			attempt = held.job.GetAttempt()
		}
	}
	sendCtx, cancel := withDefaultTimeout(ctx, 5*time.Second)
	defer cancel()
	return owner.send(sendCtx, &turingv1.RuntimeCommand{Command: &turingv1.RuntimeCommand_ApprovalUpdated{ApprovalUpdated: &turingv1.RuntimeApprovalUpdated{
		ApprovalId:          approvalID,
		ApprovalToken:       approvalToken,
		Status:              approvalStatus,
		StateVersion:        s.committedVersion(ctx, runID, 0),
		RunId:               runID,
		AssignmentAttemptId: attemptID,
		Attempt:             attempt,
	}}})
}
