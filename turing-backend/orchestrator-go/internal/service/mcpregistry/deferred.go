package mcpregistry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultDeferredOperationTimeout = 30 * time.Minute
	maxDeferredOperationTimeout     = 24 * time.Hour
	deferredPollLeaseDuration       = 45 * time.Second
	deferredPollRequestTimeout      = 30 * time.Second
	deferredCancelRequestTimeout    = 5 * time.Second
	defaultDeferredMaxGlobal        = 8
	defaultDeferredMaxPerServer     = 2
	maxDeferredTransientPollErrors  = 5
	deferredBaseRetryBackoff        = 2 * time.Second
	deferredMaxRetryBackoff         = 60 * time.Second
	deferredPollerIdleWait          = 30 * time.Second
	deferredPollerMinWait           = 100 * time.Millisecond
	deferredPollerMaxActiveWait     = 5 * time.Second
	deferredOperationResultNote     = "Remote MCP operation started asynchronously. Finish your turn now; Turing will poll the operation in the background and automatically continue this conversation once all pending operations finish."
)

// EventPublisher publishes durable repository events onto the live event bus.
type EventPublisher interface {
	Publish(events.Event)
}

// RunDispatcher wakes workers to claim a newly queued continuation run.
type RunDispatcher interface {
	DispatchPending(context.Context) error
	RefreshPendingRoutingState(context.Context, string) error
}

// SetDeferredResultsEnabled opts in to MCPP-005 durable slot-releasing
// deferred remote MCP task custody and background polling.
func (s *Server) SetDeferredResultsEnabled(enabled bool) {
	s.deferredResultsEnabled = enabled
}

// SetDeferredTimeout sets the default operation deadline for deferred remote
// MCP tasks (bounded to [1ms, 24h]; defaults to 30m).
func (s *Server) SetDeferredTimeout(timeout time.Duration) {
	if timeout <= 0 {
		s.deferredTimeout = defaultDeferredOperationTimeout
		return
	}
	if timeout > maxDeferredOperationTimeout {
		timeout = maxDeferredOperationTimeout
	}
	s.deferredTimeout = timeout
}

// SetEventPublisher wires the live event bus used to publish mcp.operation.*
// and continuation queued events.
func (s *Server) SetEventPublisher(pub EventPublisher) {
	s.events = pub
}

// SetDispatcher wires the runtime dispatcher invoked whenever a deferred
// operation join queues a continuation run.
func (s *Server) SetDispatcher(dispatcher RunDispatcher) {
	s.dispatcher = dispatcher
}

func (s *Server) effectiveDeferredTimeout() time.Duration {
	if s.deferredTimeout <= 0 {
		return defaultDeferredOperationTimeout
	}
	if s.deferredTimeout > maxDeferredOperationTimeout {
		return maxDeferredOperationTimeout
	}
	return s.deferredTimeout
}

func (s *Server) deferredPollerConcurrency() (int, int) {
	maxGlobal := s.deferredMaxGlobal
	if maxGlobal <= 0 {
		maxGlobal = defaultDeferredMaxGlobal
	}
	maxPerServer := s.deferredMaxPerServer
	if maxPerServer <= 0 {
		maxPerServer = defaultDeferredMaxPerServer
	}
	return maxGlobal, maxPerServer
}

func (s *Server) nextPollerPassID() string {
	if s.deferredPollerID != "" {
		return s.deferredPollerID
	}
	return ids.New("mcppoll")
}

func deferredOperationAAD(operationID, serverID, runID string) []byte {
	return []byte("mcp-deferred-op:" + operationID + ":" + serverID + ":" + runID)
}

func deferredReceipt(op repository.MCPDeferredOperation) map[string]any {
	return map[string]any{
		"deferred":     true,
		"operation_id": op.ID,
		"server":       op.ServerName,
		"tool":         op.ToolName,
		"state":        op.Status,
		"note":         deferredOperationResultNote,
	}
}

func endpointHostFor(rawURL string) string {
	if parsed, err := backendegress.ParseKeyedEndpoint(rawURL); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return ""
}

// tryDeferTask persists a durable MCPP-005 deferred operation for a flat
// resultType="task" tools/call response when the run is eligible, returning
// (receipt, true, nil) so the worker releases its slot immediately. When the
// run is not eligible (flag off, remote model, specialist child, automation,
// or older worker without attempt/tool_call IDs), it returns (nil, false, nil)
// so CallTool falls back cleanly to MCPP-004 inline polling.
func (s *Server) tryDeferTask(
	ctx context.Context,
	lock *sync.RWMutex,
	server repository.MCPServerRecord,
	input CallInput,
	expectedPolicy string,
	unattended bool,
	sessionKind string,
	isChannelOrExternal bool,
	initialCredGen [32]byte,
	initialURL string,
	peer *mcpClient,
	initial mcpwire.TaskState,
) (map[string]any, bool, error) {
	if !s.deferredResultsEnabled || s.sealer == nil || unattended ||
		input.AssignmentAttemptID == "" || input.ToolCallID == "" {
		return nil, false, nil
	}

	// If the peer already returned a terminal or unsupported state on creation,
	// resolve immediately without creating a deferred operation row.
	var initialParsedElicitation []mcpwire.ElicitationFormRequest
	var initialElicitMeta validatedElicitationMeta
	var initialElicitRound int
	switch initial.Status {
	case mcpwire.TaskStatusCompleted:
		redacted, err := peer.redactResult(initial.Result)
		return redacted, true, err
	case mcpwire.TaskStatusFailed:
		if initial.Error == nil {
			return nil, true, mcpwire.TaskFailedError{RPCError: mcpwire.JSONRPCError{Code: -32603, Message: "remote task failed"}}
		}
		return nil, true, peer.redactErr(mcpwire.TaskFailedError{RPCError: *initial.Error})
	case mcpwire.TaskStatusCancelled:
		return nil, true, peer.redactErr(mcpwire.TaskCancelledError{StatusMessage: initial.StatusMessage})
	case mcpwire.TaskStatusInputRequired:
		host := endpointHostFor(initialURL)
		if !s.elicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal) {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, 0, "elicitation_not_allowed")
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			if s.elicitationEnabled && expectedPolicy != "safe" {
				return nil, true, mcpwire.ErrElicitationMutatingToolRefused
			}
			return nil, true, mcpwire.ErrUnexpectedInputRequired
		}
		if len(initial.InputRequests) == 0 {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, 0, "invalid_elicitation_schema")
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			return nil, true, mcpwire.ErrElicitationInvalidSchema
		}
		priorRounds, countErr := s.repo.CountMCPElicitationsForCall(ctx, input.RunID, input.ToolCallID, "")
		if countErr != nil {
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			return nil, true, mcpwire.ErrTaskOutcomeUnknown
		}
		if priorRounds >= mcpwire.MaxElicitationRounds {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, priorRounds+1, "rounds_exceeded")
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			return nil, true, mcpwire.ErrElicitationRoundsExceeded
		}
		urlAllowed := s.urlElicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal)
		parsed, parseErr := mcpwire.ParseInputRequiredRequestsWithOptions(initial.InputRequests, peer.redactString, mcpwire.ElicitationParseOptions{
			AllowURLMode: urlAllowed,
		})
		if parseErr != nil {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, priorRounds+1, elicitationRefusalReason(parseErr))
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			return nil, true, parseErr
		}
		elicitMeta, metaErr := s.validateAndEnrichElicitationRequests(ctx, parsed, peer)
		if metaErr != nil {
			if ctx.Err() == nil {
				s.auditElicitationRefusalWithMode(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, priorRounds+1, elicitationRefusalReason(metaErr), parsed[0].EffectiveMode(), "")
			}
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
			return nil, true, metaErr
		}
		initialParsedElicitation = parsed
		initialElicitMeta = elicitMeta
		initialElicitRound = priorRounds + 1
	case mcpwire.TaskStatusWorking:
	default:
		return nil, true, mcpwire.ErrTaskOutcomeUnknown
	}

	eligible, err := s.repo.CanDeferMCPTaskForRun(
		ctx,
		input.RunID,
		input.AssignmentAttemptID,
		server.Tier,
		server.Name,
		initialURL,
		input.ToolName,
	)
	if err != nil {
		s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
		return nil, true, mcpwire.ErrTaskOutcomeUnknown
	}
	if !eligible {
		return nil, false, nil
	}

	argsHash, err := approvalsvc.ArgumentsHash(input.Args)
	if err != nil {
		s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
		return nil, true, mcpwire.ErrTaskOutcomeUnknown
	}

	opID := ids.New("mcpop")
	sealedTaskID, err := s.sealer.Seal([]byte(initial.TaskID), deferredOperationAAD(opID, server.ID, input.RunID))
	if err != nil {
		s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
		return nil, true, mcpwire.ErrTaskOutcomeUnknown
	}

	nowTime := s.currentTime().UTC()
	deadline := nowTime.Add(s.effectiveDeferredTimeout())
	if initial.TTLMs != nil {
		ttlDeadline := nowTime.Add(mcpwire.DurationFromMillis(*initial.TTLMs))
		if ttlDeadline.Before(deadline) {
			deadline = ttlDeadline
		}
	}
	pollDelay := mcpwire.NextTaskPollDelay(initial.PollIntervalMs)
	nextPollAt := nowTime.Add(pollDelay)

	allowedMethods := []string{mcpwire.MethodTasksGet, mcpwire.MethodTasksCancel}
	if s.elicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal) {
		allowedMethods = append(allowedMethods, mcpwire.MethodTasksUpdate)
	}

	created, err := s.repo.CreateMCPDeferredOperation(ctx, repository.CreateMCPDeferredOperationInput{
		OperationID:          opID,
		ParentRunID:          input.RunID,
		ParentToolCallID:     input.ToolCallID,
		DispatchAttemptID:    input.AssignmentAttemptID,
		ApprovalID:           input.ApprovalID,
		ArgsHash:             argsHash,
		MCPServerID:          server.ID,
		ServerName:           server.Name,
		ServerTier:           server.Tier,
		ToolName:             input.ToolName,
		ExpectedPolicy:       expectedPolicy,
		PinnedEndpoint:       initialURL,
		PinnedEndpointHost:   endpointHostFor(initialURL),
		CredentialGeneration: initialCredGen,
		AllowedMethods:       allowedMethods,
		SealedTaskID:         sealedTaskID,
		StatusMessage:        peer.redactString(initial.StatusMessage),
		PollIntervalMS:       pollDelay.Milliseconds(),
		NextPollAt:           nextPollAt,
		DeadlineAt:           deadline,
		Now:                  nowTime,
	})
	if err != nil {
		if errors.Is(err, repository.ErrMCPDeferredOperationIneligible) ||
			errors.Is(err, repository.ErrMCPDeferredOperationCapReached) {
			return nil, false, nil
		}
		// tools/call already executed on the remote peer; never replay it.
		s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, initial.TaskID)
		return nil, true, fmt.Errorf("%w: persist deferred remote operation failed", mcpwire.ErrTaskOutcomeUnknown)
	}

	s.publishRepoEvents(created.Events)
	if !created.Replayed {
		s.auditDeferredOperation(ctx, created.Operation.ParentRunID, "runtime", "mcp.operation.started", created.Operation.ID, map[string]any{
			"serverName":   created.Operation.ServerName,
			"toolName":     created.Operation.ToolName,
			"endpointHost": created.Operation.PinnedEndpointHost,
			"status":       created.Operation.Status,
		})
	}
	if len(initialParsedElicitation) > 0 && !created.Replayed {
		elicitExpires := nowTime.Add(s.effectiveElicitationWaitTTL())
		if deadline.Before(elicitExpires) {
			elicitExpires = deadline
		}
		elicitID := ids.New("mcpelicit")
		var sealedTargetURL []byte
		if initialElicitMeta.mode == mcpwire.ElicitationModeURL {
			var sealErr error
			sealedTargetURL, sealErr = s.sealer.Seal([]byte(initialElicitMeta.targetURL), elicitationURLAAD(elicitID, server.ID, input.RunID))
			if sealErr != nil {
				log.Printf("seal initial deferred MCP elicitation target URL for %s failed: %v", created.Operation.ID, sealErr)
				s.kickDeferredPoller()
				return deferredReceipt(created.Operation), true, nil
			}
		}
		if elRes, elErr := s.repo.CreateMCPElicitation(ctx, repository.CreateMCPElicitationInput{
			ElicitationID:         elicitID,
			RunID:                 input.RunID,
			ToolCallID:            input.ToolCallID,
			DispatchAttemptID:     input.AssignmentAttemptID,
			OperationID:           created.Operation.ID,
			Mode:                  repository.MCPElicitationModeDeferredTask,
			ElicitationMode:       initialElicitMeta.mode,
			TargetHost:            initialElicitMeta.targetHost,
			ExternalElicitationID: initialElicitMeta.externalElicitationID,
			RoundNumber:           initialElicitRound,
			MCPServerID:           server.ID,
			ServerName:            server.Name,
			ToolName:              input.ToolName,
			PinnedEndpoint:        initialURL,
			PinnedEndpointHost:    endpointHostFor(initialURL),
			CredentialGeneration:  initialCredGen,
			Requests:              initialParsedElicitation,
			SealedTargetURL:       sealedTargetURL,
			ExpiresAt:             elicitExpires,
			Now:                   nowTime,
		}); elErr == nil {
			s.publishRepoEvents(elRes.Events)
			s.auditElicitationRequested(
				ctx,
				elRes.Elicitation,
				initialParsedElicitation,
			)
		}
	}
	s.kickDeferredPoller()
	return deferredReceipt(created.Operation), true, nil
}

// StartDeferredPoller starts the background cancellable poller loop for
// deferred remote MCP operations. Safe to call once at startup.
func (s *Server) StartDeferredPoller(parentCtx context.Context) {
	s.pollerMu.Lock()
	if s.pollerCancel != nil {
		s.pollerMu.Unlock()
		return
	}
	if s.pollerKick == nil {
		s.pollerKick = make(chan struct{}, 1)
	}
	ctx, cancel := context.WithCancel(parentCtx)
	done := make(chan struct{})
	s.pollerCancel = cancel
	s.pollerDone = done
	kick := s.pollerKick
	s.pollerMu.Unlock()

	go func() {
		defer close(done)
		s.runDeferredPollerLoop(ctx, kick)
	}()
}

// StopDeferredPoller stops the background poller goroutine and waits for any
// in-flight poll pass to finish cleanly before shutdown.
func (s *Server) StopDeferredPoller() {
	s.pollerMu.Lock()
	cancel := s.pollerCancel
	done := s.pollerDone
	s.pollerCancel = nil
	s.pollerDone = nil
	s.pollerMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (s *Server) kickDeferredPoller() {
	s.pollerMu.Lock()
	kick := s.pollerKick
	s.pollerMu.Unlock()
	if kick == nil {
		return
	}
	select {
	case kick <- struct{}{}:
	default:
	}
}

func (s *Server) runDeferredPollerLoop(ctx context.Context, kick <-chan struct{}) {
	for {
		if ctx.Err() != nil {
			return
		}
		if err := s.PollDeferredOperationsOnce(ctx); err != nil && ctx.Err() == nil {
			log.Printf("poll deferred MCP operations: %v", err)
		}
		wait := deferredPollerIdleWait
		nextAt, hasActive, err := s.repo.NextMCPDeferredPollTime(ctx)
		if err == nil && hasActive {
			until := time.Until(nextAt)
			if until < deferredPollerMinWait {
				until = deferredPollerMinWait
			}
			if until > deferredPollerMaxActiveWait {
				until = deferredPollerMaxActiveWait
			}
			wait = until
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-kick:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// KickOrPollDeferredOperations is the non-blocking maintenance.Loop safety
// duty: when the dedicated background poller is running it simply kicks it so
// a slow remote MCP peer never stalls other sequential maintenance duties; when
// no dedicated poller is running it runs one bounded pass directly.
func (s *Server) KickOrPollDeferredOperations(ctx context.Context) error {
	s.pollerMu.Lock()
	running := s.pollerCancel != nil
	s.pollerMu.Unlock()
	if running {
		s.kickDeferredPoller()
		return nil
	}
	return s.PollDeferredOperationsOnce(ctx)
}

// PollDeferredOperationsOnce runs one bounded, lease-fenced polling pass over
// all due deferred remote MCP operations. Even if s.sealer is nil (for example
// after an operator removed TURING_INTEGRATION_KEY while operations remained
// queued), due operations are still claimed and finalized cleanly as
// unknown_outcome (purging sealed_task_id) rather than hanging indefinitely.
func (s *Server) PollDeferredOperationsOnce(ctx context.Context) error {
	maxGlobal, maxPerServer := s.deferredPollerConcurrency()
	pollerID := s.nextPollerPassID()
	claimed, err := s.repo.ClaimDueMCPDeferredOperations(
		ctx,
		pollerID,
		s.currentTime(),
		deferredPollLeaseDuration,
		maxGlobal,
		maxPerServer,
	)
	if err != nil {
		return err
	}
	if len(claimed) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	for _, op := range claimed {
		wg.Add(1)
		go func(op repository.MCPDeferredOperation) {
			defer wg.Done()
			s.pollOneDeferredOperation(ctx, pollerID, op)
		}(op)
	}
	wg.Wait()
	return nil
}

func (s *Server) pollOneDeferredOperation(ctx context.Context, pollerID string, op repository.MCPDeferredOperation) {
	leaseReleased := false
	defer func() {
		if !leaseReleased {
			relCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
			defer cancel()
			_ = s.repo.ReleaseMCPDeferredOperationLease(relCtx, op.ID, pollerID)
		}
	}()

	nowTime := s.currentTime().UTC()
	deadline := time.Unix(0, op.DeadlineAtNS).UTC()

	// Cooperative cancellation takes priority over ordinary polling.
	if op.Status == repository.MCPDeferredStatusCancelRequested {
		if op.CancelState == repository.MCPDeferredCancelRequested {
			leaseReleased = true
			_, _ = s.dispatchDeferredCancel(ctx, pollerID, op)
			return
		}
		// Cancel was already acknowledged by the peer; confirm terminal status
		// within the operation deadline.
		if !nowTime.Before(deadline) || op.NextPollAtNS > op.DeadlineAtNS {
			leaseReleased = true
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          repository.MCPDeferredCancelUncertain,
				CancelReceiptSummary: "Cancellation was acknowledged by the remote server, but confirmation timed out before the operation deadline; remote outcome is unknown.",
				ErrorCode:            "cancel_unconfirmed",
				Now:                  nowTime,
			})
			return
		}
		leaseReleased = true
		s.pollDeferredStatus(ctx, pollerID, op, true)
		return
	}

	// Deadline expired or server's pollIntervalMs exceeds remaining deadline:
	// never poll faster than requested; attempt authorized cancel and mark
	// unknown_outcome.
	if !nowTime.Before(deadline) || op.NextPollAtNS > op.DeadlineAtNS {
		leaseReleased = true
		s.handleDeferredDeadlineExceeded(ctx, pollerID, op, nowTime)
		return
	}

	leaseReleased = true
	s.pollDeferredStatus(ctx, pollerID, op, false)
}

func (s *Server) handleDeferredDeadlineExceeded(
	ctx context.Context,
	pollerID string,
	op repository.MCPDeferredOperation,
	nowTime time.Time,
) {
	lock := s.credentialLock(op.MCPServerID)
	lock.RLock()
	// Single explicit exception for allowExpiredCancel=true: send one bounded
	// best-effort tasks/cancel at deadline expiry while still enforcing every
	// other custody invariant (session active/generation, server/tool/egress,
	// pinned endpoint, credential generation).
	check, err := s.repo.VerifyMCPDeferredOperationCustody(ctx, op.ID, mcpwire.MethodTasksCancel, nowTime, true)
	if err != nil {
		lock.RUnlock()
		return
	}
	if check.SessionDeleting {
		lock.RUnlock()
		return
	}
	if check.Operation.IsTerminal() {
		lock.RUnlock()
		return
	}
	if !check.Authorized {
		lock.RUnlock()
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusUnknownOutcome,
			ErrorCode:   check.RevokeCode,
			Now:         nowTime,
		})
		return
	}
	taskID, unsealErr := s.unsealDeferredTaskID(check.Operation)
	if unsealErr == nil {
		if peer, _, peerErr := s.buildDeferredPeerLocked(ctx, check.Server, taskID, false, false); peerErr == nil {
			cancelCtx, cancel := context.WithTimeout(ctx, deferredCancelRequestTimeout)
			_, _, _ = peer.cancelTaskModern(cancelCtx, taskID)
			cancel()
		}
	}
	lock.RUnlock()

	s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
		OperationID: op.ID,
		PollerID:    pollerID,
		Status:      repository.MCPDeferredStatusUnknownOutcome,
		ErrorCode:   "deadline_exceeded",
		Now:         nowTime,
	})
}

func (s *Server) pollDeferredStatus(
	ctx context.Context,
	pollerID string,
	op repository.MCPDeferredOperation,
	confirmingCancel bool,
) {
	nowTime := s.currentTime().UTC()
	lock := s.credentialLock(op.MCPServerID)
	lock.RLock()

	check, err := s.repo.VerifyMCPDeferredOperationCustody(ctx, op.ID, mcpwire.MethodTasksGet, nowTime, false)
	if err != nil {
		lock.RUnlock()
		_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		return
	}
	if check.SessionDeleting {
		lock.RUnlock()
		return
	}
	if check.Operation.IsTerminal() {
		lock.RUnlock()
		return
	}
	if !check.Authorized {
		lock.RUnlock()
		cancelState := ""
		cancelReceipt := ""
		if confirmingCancel || check.Operation.Status == repository.MCPDeferredStatusCancelRequested {
			cancelState = repository.MCPDeferredCancelRevoked
			cancelReceipt = "Server authorization or credentials changed; polling stopped and the remote outcome is unknown."
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          cancelState,
			CancelReceiptSummary: cancelReceipt,
			ErrorCode:            check.RevokeCode,
			Now:                  nowTime,
		})
		return
	}

	taskID, err := s.unsealDeferredTaskID(check.Operation)
	if err != nil {
		lock.RUnlock()
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusUnknownOutcome,
			ErrorCode:   "handle_unseal_failed",
			Now:         nowTime,
		})
		return
	}
	formElicit := s.elicitationEnabled && check.Operation.ExpectedPolicy == "safe" && check.Operation.AllowsMethod(mcpwire.MethodTasksUpdate)
	peer, resolvedAuth, err := s.buildDeferredPeerLocked(
		ctx,
		check.Server,
		taskID,
		formElicit,
		formElicit && s.urlElicitationEnabled,
	)
	if err != nil {
		lock.RUnlock()
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusUnknownOutcome,
			ErrorCode:   "auth_refused",
			Now:         nowTime,
		})
		return
	}

	pollCtx, cancelPoll := context.WithTimeout(ctx, deferredPollRequestTimeout)
	nextState, pollErr := peer.getTaskModern(pollCtx, taskID)
	cancelPoll()
	lock.RUnlock()

	nowTime = s.currentTime().UTC()
	deadline := time.Unix(0, check.Operation.DeadlineAtNS).UTC()

	if pollErr != nil {
		if ctx.Err() != nil {
			relCtx, relCancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
			_ = s.repo.ReleaseMCPDeferredOperationLease(relCtx, op.ID, pollerID)
			relCancel()
			return
		}
		var rpcErr mcpwire.JSONRPCError
		if errors.As(pollErr, &rpcErr) && rpcErr.Code == -32602 {
			cancelState, cancelReceipt := "", ""
			if confirmingCancel {
				cancelState = repository.MCPDeferredCancelUncertain
				cancelReceipt = "Remote task handle expired or was unknown while confirming cancellation; remote outcome is unknown."
			}
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          cancelState,
				CancelReceiptSummary: cancelReceipt,
				ErrorCode:            "task_expired_or_unknown",
				Now:                  nowTime,
			})
			return
		}
		var httpErr *mcpwire.PeerHTTPError
		if errors.As(pollErr, &httpErr) && (httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden) {
			if resolvedAuth.oauthUsed && httpErr.StatusCode == http.StatusUnauthorized {
				clearCtx, clearCancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
				_ = s.repo.ClearMCPServerOAuthAccessToken(clearCtx, check.Server.ID, resolvedAuth.oauthUpdatedAt)
				clearCancel()
			}
			cancelState, cancelReceipt := "", ""
			if confirmingCancel {
				cancelState = repository.MCPDeferredCancelUncertain
				cancelReceipt = "Authentication was refused while confirming cancellation; remote outcome is unknown."
			}
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          cancelState,
				CancelReceiptSummary: cancelReceipt,
				ErrorCode:            "auth_refused",
				Now:                  nowTime,
			})
			return
		}
		nextTransient := check.Operation.TransientErrorCount + 1
		if isRetryableTaskPollError(pollErr) && nextTransient <= maxDeferredTransientPollErrors {
			backoff := deferredRetryDelay(check.Operation.PollIntervalMS, nextTransient, httpErr)
			nextPoll := nowTime.Add(backoff)
			if !nextPoll.After(deadline) {
				res, resErr := s.repo.RescheduleMCPDeferredOperationPoll(ctx, repository.RescheduleMCPDeferredPollInput{
					OperationID:         op.ID,
					PollerID:            pollerID,
					Status:              check.Operation.Status,
					StatusMessage:       check.Operation.StatusMessage,
					PollIntervalMS:      check.Operation.PollIntervalMS,
					TransientErrorCount: nextTransient,
					NextPollAt:          nextPoll,
					DeadlineAt:          deadline,
					Now:                 nowTime,
				})
				if resErr == nil {
					s.publishRepoEvents(res.Events)
				}
				return
			}
		}
		cancelState, cancelReceipt := "", ""
		if confirmingCancel {
			cancelState = repository.MCPDeferredCancelUncertain
			cancelReceipt = "Remote cancellation confirmation failed; remote outcome is unknown."
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          cancelState,
			CancelReceiptSummary: cancelReceipt,
			ErrorCode:            "poll_failed",
			Now:                  nowTime,
		})
		return
	}

	// Re-check custody (including explicit deadline expiry) BEFORE committing
	// any result or reschedule so a revocation, expiry, or session deletion
	// landing while tasks/get was in flight can never commit results or
	// recreate content.
	lock.RLock()
	postCheck, err := s.repo.VerifyMCPDeferredOperationCustody(ctx, op.ID, mcpwire.MethodTasksGet, nowTime, false)
	lock.RUnlock()
	if err != nil {
		return
	}
	if postCheck.SessionDeleting || postCheck.Operation.IsTerminal() {
		return
	}
	if !postCheck.Authorized {
		cancelState, cancelReceipt := "", ""
		if confirmingCancel || postCheck.Operation.Status == repository.MCPDeferredStatusCancelRequested {
			if postCheck.RevokeCode == "deadline_exceeded" {
				cancelState = repository.MCPDeferredCancelUncertain
				cancelReceipt = "Operation deadline passed before cancellation could be confirmed; remote outcome is unknown."
			} else {
				cancelState = repository.MCPDeferredCancelRevoked
				cancelReceipt = "Server authorization or credentials changed while polling; remote outcome is unknown."
			}
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          cancelState,
			CancelReceiptSummary: cancelReceipt,
			ErrorCode:            postCheck.RevokeCode,
			Now:                  nowTime,
		})
		return
	}

	if nextState.TTLMs != nil {
		ttlDeadline := nowTime.Add(mcpwire.DurationFromMillis(*nextState.TTLMs))
		if ttlDeadline.Before(deadline) {
			deadline = ttlDeadline
		}
	}

	switch nextState.Status {
	case mcpwire.TaskStatusWorking:
		delay := mcpwire.NextTaskPollDelay(nextState.PollIntervalMs)
		nextPoll := nowTime.Add(delay)
		if nextPoll.After(deadline) {
			if confirmingCancel || postCheck.Operation.Status == repository.MCPDeferredStatusCancelRequested {
				s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
					OperationID:          op.ID,
					PollerID:             pollerID,
					Status:               repository.MCPDeferredStatusUnknownOutcome,
					CancelState:          repository.MCPDeferredCancelUncertain,
					CancelReceiptSummary: "Server poll interval exceeded the remaining deadline while confirming cancellation; remote outcome is unknown.",
					ErrorCode:            "cancel_unconfirmed",
					Now:                  nowTime,
				})
				return
			}
			s.handleDeferredDeadlineExceeded(ctx, pollerID, postCheck.Operation, nowTime)
			return
		}
		res, resErr := s.repo.RescheduleMCPDeferredOperationPoll(ctx, repository.RescheduleMCPDeferredPollInput{
			OperationID:         op.ID,
			PollerID:            pollerID,
			Status:              repository.MCPDeferredStatusWorking,
			StatusMessage:       nextState.StatusMessage,
			PollIntervalMS:      delay.Milliseconds(),
			TransientErrorCount: 0,
			NextPollAt:          nextPoll,
			DeadlineAt:          deadline,
			Now:                 nowTime,
		})
		if resErr == nil {
			s.publishRepoEvents(res.Events)
		}
	case mcpwire.TaskStatusCompleted:
		if confirmingCancel || postCheck.Operation.Status == repository.MCPDeferredStatusCancelRequested {
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          repository.MCPDeferredCancelUncertain,
				CancelReceiptSummary: "Cancellation was acknowledged, but the remote server reported the operation completed; the remote effect may have occurred.",
				ErrorCode:            "cancel_raced_completion",
				Now:                  nowTime,
			})
			return
		}
		redacted, redactErr := peer.redactResult(nextState.Result)
		if redactErr != nil {
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID: op.ID,
				PollerID:    pollerID,
				Status:      repository.MCPDeferredStatusUnknownOutcome,
				ErrorCode:   "redaction_failed",
				Now:         nowTime,
			})
			return
		}
		isError, _ := redacted["isError"].(bool)
		encoded, marshalErr := json.Marshal(redacted)
		if marshalErr != nil {
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID: op.ID,
				PollerID:    pollerID,
				Status:      repository.MCPDeferredStatusUnknownOutcome,
				ErrorCode:   "result_encode_failed",
				Now:         nowTime,
			})
			return
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:   op.ID,
			PollerID:      pollerID,
			Status:        repository.MCPDeferredStatusCompleted,
			StatusMessage: nextState.StatusMessage,
			ResultJSON:    string(encoded),
			ResultIsError: isError,
			Now:           nowTime,
		})
	case mcpwire.TaskStatusFailed:
		errCode := "remote_task_failed"
		statusMsg := nextState.StatusMessage
		if nextState.Error != nil {
			errCode = fmt.Sprintf("jsonrpc_%d", nextState.Error.Code)
			if statusMsg == "" {
				statusMsg = nextState.Error.Message
			}
		}
		cancelState, cancelReceipt := "", ""
		if confirmingCancel || postCheck.Operation.Status == repository.MCPDeferredStatusCancelRequested {
			cancelState = repository.MCPDeferredCancelUncertain
			cancelReceipt = "Cancellation was requested, and the remote server reported the task failed."
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusFailed,
			CancelState:          cancelState,
			CancelReceiptSummary: cancelReceipt,
			StatusMessage:        statusMsg,
			ErrorCode:            errCode,
			Now:                  nowTime,
		})
	case mcpwire.TaskStatusCancelled:
		cancelState := repository.MCPDeferredCancelNone
		cancelReceipt := ""
		if confirmingCancel || postCheck.Operation.Status == repository.MCPDeferredStatusCancelRequested ||
			postCheck.Operation.CancelState != repository.MCPDeferredCancelNone {
			cancelState = repository.MCPDeferredCancelConfirmed
			cancelReceipt = "Remote server confirmed the operation was cancelled."
		}
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusCancelled,
			CancelState:          cancelState,
			CancelReceiptSummary: cancelReceipt,
			StatusMessage:        nextState.StatusMessage,
			Now:                  nowTime,
		})
	case mcpwire.TaskStatusInputRequired:
		s.handleDeferredTaskInputRequired(ctx, pollerID, postCheck.Operation, nextState, confirmingCancel, deadline, nowTime, peer)
	default:
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusUnknownOutcome,
			ErrorCode:   "unsupported_remote_status",
			Now:         nowTime,
		})
	}
}

// dispatchDeferredCancel verifies durable operation authorization under the
// server's credential lock and, only if still authorized, sends a bounded
// tasks/cancel request. It returns the updated operation and explicit receipt.
func (s *Server) dispatchDeferredCancel(
	ctx context.Context,
	pollerID string,
	op repository.MCPDeferredOperation,
) (repository.MCPDeferredOperation, string) {
	nowTime := s.currentTime().UTC()
	lock := s.credentialLock(op.MCPServerID)
	lock.RLock()

	check, err := s.repo.VerifyMCPDeferredOperationCustody(ctx, op.ID, mcpwire.MethodTasksCancel, nowTime, false)
	if err != nil {
		lock.RUnlock()
		if pollerID != "" {
			_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		}
		return op, "Could not verify operation authorization; cancellation pending."
	}
	if check.SessionDeleting {
		lock.RUnlock()
		return check.Operation, "Conversation is being deleted; remote cancellation was not sent."
	}
	if check.Operation.IsTerminal() {
		lock.RUnlock()
		return check.Operation, alreadyTerminalCancelReceipt(check.Operation)
	}
	if !check.Authorized {
		lock.RUnlock()
		cancelState := repository.MCPDeferredCancelRevoked
		receipt := "Authorization or server credentials changed; remote tasks/cancel was not sent and the remote outcome is unknown."
		if check.RevokeCode == "deadline_exceeded" {
			cancelState = repository.MCPDeferredCancelUncertain
			receipt = "Operation deadline expired before cancellation was sent; remote outcome is unknown."
		}
		res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          cancelState,
			CancelReceiptSummary: receipt,
			ErrorCode:            check.RevokeCode,
			Now:                  nowTime,
		})
		return res.Operation, effectiveCancelReceipt(res.Operation, receipt)
	}

	taskID, err := s.unsealDeferredTaskID(check.Operation)
	if err != nil {
		lock.RUnlock()
		receipt := "Stored task handle could not be unsealed; remote cancellation could not be sent and outcome is unknown."
		res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          repository.MCPDeferredCancelUncertain,
			CancelReceiptSummary: receipt,
			ErrorCode:            "handle_unseal_failed",
			Now:                  nowTime,
		})
		return res.Operation, receipt
	}
	peer, _, err := s.buildDeferredPeerLocked(ctx, check.Server, taskID, false, false)
	if err != nil {
		lock.RUnlock()
		receipt := "Server credentials could not be resolved; remote cancellation was not sent and outcome is unknown."
		res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          repository.MCPDeferredCancelRevoked,
			CancelReceiptSummary: receipt,
			ErrorCode:            "auth_refused",
			Now:                  nowTime,
		})
		return res.Operation, receipt
	}

	cancelCtx, cancel := context.WithTimeout(ctx, deferredCancelRequestTimeout)
	state, hasState, cancelErr := peer.cancelTaskModern(cancelCtx, taskID)
	cancel()
	lock.RUnlock()

	nowTime = s.currentTime().UTC()
	deadline := time.Unix(0, check.Operation.DeadlineAtNS).UTC()

	if cancelErr != nil {
		var rpcErr mcpwire.JSONRPCError
		var httpErr *mcpwire.PeerHTTPError
		if (errors.As(cancelErr, &rpcErr) && rpcErr.Code == -32602) ||
			(errors.As(cancelErr, &httpErr) && (httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden)) ||
			!isRetryableTaskPollError(cancelErr) {
			receipt := "Remote server did not confirm cancellation (task unknown, unauthorized, or rejected); remote outcome is unknown."
			res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          repository.MCPDeferredCancelUncertain,
				CancelReceiptSummary: receipt,
				ErrorCode:            "cancel_unconfirmed",
				Now:                  nowTime,
			})
			return res.Operation, receipt
		}
		// Transient failure sending tasks/cancel: retry within deadline, or
		// finalize unknown_outcome once retries or deadline are exhausted.
		nextTransient := check.Operation.TransientErrorCount + 1
		backoff := deferredRetryDelay(check.Operation.PollIntervalMS, nextTransient, httpErr)
		if nextTransient <= maxDeferredTransientPollErrors && !nowTime.Add(backoff).After(deadline) {
			res, resErr := s.repo.RescheduleMCPDeferredOperationPoll(ctx, repository.RescheduleMCPDeferredPollInput{
				OperationID:         op.ID,
				PollerID:            pollerID,
				Status:              repository.MCPDeferredStatusCancelRequested,
				StatusMessage:       check.Operation.StatusMessage,
				PollIntervalMS:      check.Operation.PollIntervalMS,
				TransientErrorCount: nextTransient,
				NextPollAt:          nowTime.Add(backoff),
				DeadlineAt:          deadline,
				Now:                 nowTime,
			})
			if resErr == nil {
				s.publishRepoEvents(res.Events)
				s.kickDeferredPoller()
				return res.Operation, "Cancellation requested; delivery to the remote server is pending retry."
			}
		}
		receipt := "Remote server could not be reached to confirm cancellation; remote outcome is unknown."
		res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusUnknownOutcome,
			CancelState:          repository.MCPDeferredCancelUncertain,
			CancelReceiptSummary: receipt,
			ErrorCode:            "cancel_unconfirmed",
			Now:                  nowTime,
		})
		return res.Operation, receipt
	}

	if hasState {
		switch state.Status {
		case mcpwire.TaskStatusCancelled:
			receipt := "Remote server confirmed the operation was cancelled."
			res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusCancelled,
				CancelState:          repository.MCPDeferredCancelConfirmed,
				CancelReceiptSummary: receipt,
				StatusMessage:        state.StatusMessage,
				Now:                  nowTime,
			})
			return res.Operation, effectiveCancelReceipt(res.Operation, receipt)
		case mcpwire.TaskStatusCompleted:
			receipt := "Cancellation was requested, but the remote server reported the operation had already completed; the remote effect may have occurred."
			res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusUnknownOutcome,
				CancelState:          repository.MCPDeferredCancelUncertain,
				CancelReceiptSummary: receipt,
				ErrorCode:            "cancel_raced_completion",
				Now:                  nowTime,
			})
			return res.Operation, effectiveCancelReceipt(res.Operation, receipt)
		case mcpwire.TaskStatusFailed:
			errCode := "remote_task_failed"
			if state.Error != nil {
				errCode = fmt.Sprintf("jsonrpc_%d", state.Error.Code)
			}
			receipt := "Cancellation was requested, and the remote server reported the task failed."
			res := s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID:          op.ID,
				PollerID:             pollerID,
				Status:               repository.MCPDeferredStatusFailed,
				CancelState:          repository.MCPDeferredCancelUncertain,
				CancelReceiptSummary: receipt,
				StatusMessage:        state.StatusMessage,
				ErrorCode:            errCode,
				Now:                  nowTime,
			})
			return res.Operation, effectiveCancelReceipt(res.Operation, receipt)
		}
	}

	// Cooperative acknowledgement without terminal proof: keep cancel_requested
	// and confirm via bounded tasks/get polling.
	delay := mcpwire.NextTaskPollDelay(state.PollIntervalMs)
	if state.TTLMs != nil {
		ttlDeadline := nowTime.Add(mcpwire.DurationFromMillis(*state.TTLMs))
		if ttlDeadline.Before(deadline) {
			deadline = ttlDeadline
		}
	}
	receipt := "Remote server acknowledged cancellation; awaiting terminal confirmation (remote work may still complete)."
	res, err := s.repo.RecordMCPDeferredCancelAcknowledged(
		ctx,
		op.ID,
		pollerID,
		receipt,
		nowTime.Add(delay),
		deadline,
		delay.Milliseconds(),
		nowTime,
	)
	if err != nil {
		if pollerID != "" {
			_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		}
		return check.Operation, receipt
	}
	s.publishRepoEvents(res.Events)
	s.kickDeferredPoller()
	return res.Operation, effectiveCancelReceipt(res.Operation, receipt)
}

func (s *Server) unsealDeferredTaskID(op repository.MCPDeferredOperation) (string, error) {
	if s.sealer == nil || len(op.SealedTaskID) == 0 {
		return "", errors.New("sealed task handle unavailable")
	}
	raw, err := s.sealer.Open(op.SealedTaskID, deferredOperationAAD(op.ID, op.MCPServerID, op.ParentRunID))
	if err != nil {
		return "", errors.New("unseal deferred task handle failed")
	}
	return string(raw), nil
}

func (s *Server) buildDeferredPeerLocked(
	ctx context.Context,
	server repository.MCPServerRecord,
	taskID string,
	formElicitationEnabled bool,
	urlElicitationEnabled bool,
) (*mcpClient, resolvedServerAuth, error) {
	resolvedAuth, err := s.resolveServerAuth(ctx, server, false)
	if err != nil {
		return nil, resolvedServerAuth{}, err
	}
	peer := newMCPClientWithOptions(server.URL, resolvedAuth.bearerToken, s.clientFor(server), mcpClientOptions{
		era:                    mcpwire.ClientEraDual,
		tasksEnabled:           true,
		formElicitationEnabled: formElicitationEnabled,
		urlElicitationEnabled:  formElicitationEnabled && urlElicitationEnabled,
		customHeaders:          resolvedAuth.customHeaders,
		secrets:                resolvedAuth.secrets,
	})
	peer.addSecret(taskID)
	return peer, resolvedAuth, nil
}

func (s *Server) finalizeAndPublish(
	ctx context.Context,
	input repository.FinalizeMCPDeferredOperationInput,
) repository.MCPDeferredOperationTransitionResult {
	res, err := s.repo.FinalizeMCPDeferredOperation(ctx, input)
	if err != nil {
		log.Printf("finalize deferred MCP operation %s: %v", input.OperationID, err)
		return repository.MCPDeferredOperationTransitionResult{}
	}
	s.publishRepoEvents(res.Events)
	if res.Operation.ID != "" && res.Operation.IsTerminal() && len(res.Events) > 0 {
		auditPayload := map[string]any{
			"serverName":   res.Operation.ServerName,
			"toolName":     res.Operation.ToolName,
			"endpointHost": res.Operation.PinnedEndpointHost,
			"status":       res.Operation.Status,
		}
		if res.Operation.ErrorCode != "" {
			auditPayload["errorCode"] = res.Operation.ErrorCode
		}
		s.auditDeferredOperation(ctx, res.Operation.ParentRunID, "system", "mcp.operation.finished", res.Operation.ID, auditPayload)
	}
	if res.ContinuationRunID != "" && s.dispatcher != nil {
		dispatchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.dispatcher.DispatchPending(dispatchCtx); err != nil {
			log.Printf("dispatch deferred MCP continuation %s: %v", res.ContinuationRunID, err)
		}
		if err := s.dispatcher.RefreshPendingRoutingState(dispatchCtx, "deferred MCP continuation enqueued"); err != nil {
			log.Printf("refresh routing state for continuation %s: %v", res.ContinuationRunID, err)
		}
	}
	return res
}

func (s *Server) publishRepoEvents(repoEvents []repository.Event) {
	if s.events == nil || len(repoEvents) == 0 {
		return
	}
	for _, ev := range repoEvents {
		s.events.Publish(events.FromRepositoryEvent(ev))
	}
}

func (s *Server) auditDeferredOperation(ctx context.Context, runID, actorType, action, operationID string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	auditCtx, cancel := detachedBoundedContext(ctx, auditRecordTimeout)
	defer cancel()
	if _, err := s.audit.RecordForExistingRun(auditCtx, runID, actorType, "", action, operationID, payload); err != nil {
		log.Printf("record %s for %s failed", action, operationID)
	}
}

func deferredRetryDelay(pollIntervalMS int64, transientCount int, httpErr *mcpwire.PeerHTTPError) time.Duration {
	var hint *int64
	if pollIntervalMS > 0 {
		hint = &pollIntervalMS
	}
	delay := mcpwire.NextTaskPollDelay(hint)
	backoff := deferredBaseRetryBackoff
	for i := 1; i < transientCount && backoff < deferredMaxRetryBackoff; i++ {
		backoff *= 2
	}
	if backoff > deferredMaxRetryBackoff {
		backoff = deferredMaxRetryBackoff
	}
	if backoff > delay {
		delay = backoff
	}
	if httpErr != nil && httpErr.RetryAfter > delay {
		delay = httpErr.RetryAfter
	}
	return delay
}

func alreadyTerminalCancelReceipt(op repository.MCPDeferredOperation) string {
	switch op.Status {
	case repository.MCPDeferredStatusCompleted:
		if op.ResultIsError {
			return "Operation already completed with a tool error; cancellation cannot undo remote work."
		}
		return "Operation already completed; cancellation cannot undo remote work."
	case repository.MCPDeferredStatusCancelled:
		return "Operation was already cancelled."
	case repository.MCPDeferredStatusFailed:
		return "Operation already failed."
	case repository.MCPDeferredStatusUnknownOutcome:
		if op.CancelReceiptSummary != "" {
			return op.CancelReceiptSummary
		}
		return "Operation already ended with an unknown remote outcome."
	default:
		return "Operation is already terminal."
	}
}

// --- Public gRPC handlers (MCPP-006) ---

func (s *Server) ListRemoteOperations(ctx context.Context, req *turingv1.ListRemoteOperationsRequest) (*turingv1.ListRemoteOperationsResponse, error) {
	if req == nil || req.GetSessionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	ops, err := s.repo.ListMCPDeferredOperations(ctx, req.GetSessionId())
	if errors.Is(err, repository.ErrSessionNotFound) {
		return nil, status.Error(codes.NotFound, "session not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "list remote MCP operations failed")
	}
	out := make([]*turingv1.McpRemoteOperation, 0, len(ops))
	for _, op := range ops {
		out = append(out, remoteOperationProto(op))
	}
	return &turingv1.ListRemoteOperationsResponse{Operations: out}, nil
}

func (s *Server) GetRemoteOperation(ctx context.Context, req *turingv1.GetRemoteOperationRequest) (*turingv1.McpRemoteOperation, error) {
	if req == nil || req.GetOperationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "operation_id is required")
	}
	op, err := s.repo.GetMCPDeferredOperation(ctx, req.GetOperationId())
	if errors.Is(err, repository.ErrMCPDeferredOperationNotFound) {
		return nil, status.Error(codes.NotFound, "remote MCP operation not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "get remote MCP operation failed")
	}
	return remoteOperationProto(op), nil
}

func (s *Server) CancelRemoteOperation(ctx context.Context, req *turingv1.CancelRemoteOperationRequest) (*turingv1.CancelRemoteOperationResponse, error) {
	if req == nil || req.GetOperationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "operation_id is required")
	}
	cancelOwner := ids.New("mcpcxl")
	requested, alreadyTerminal, acquiredLease, err := s.repo.RequestCancelMCPDeferredOperation(
		ctx, req.GetOperationId(), cancelOwner, deferredPollLeaseDuration, s.currentTime(),
	)
	if errors.Is(err, repository.ErrMCPDeferredOperationNotFound) {
		return nil, status.Error(codes.NotFound, "remote MCP operation not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "cancel remote MCP operation failed")
	}
	if alreadyTerminal {
		return &turingv1.CancelRemoteOperationResponse{
			Operation:      remoteOperationProto(requested.Operation),
			ReceiptSummary: alreadyTerminalCancelReceipt(requested.Operation),
		}, nil
	}
	s.publishRepoEvents(requested.Events)
	if len(requested.Events) > 0 {
		s.auditDeferredOperation(ctx, requested.Operation.ParentRunID, "client", "mcp.operation.cancel_requested", requested.Operation.ID, map[string]any{
			"serverName":   requested.Operation.ServerName,
			"toolName":     requested.Operation.ToolName,
			"endpointHost": requested.Operation.PinnedEndpointHost,
			"status":       requested.Operation.Status,
		})
	}
	if !acquiredLease {
		// Another poll pass currently holds the operation lease; avoid sending
		// a duplicate concurrent tasks/cancel. The poller will dispatch cancel
		// immediately once the in-flight request completes.
		s.kickDeferredPoller()
		receipt := requested.Operation.CancelReceiptSummary
		if receipt == "" {
			receipt = "Cancellation requested; awaiting active poll to finish before notifying remote server."
		}
		return &turingv1.CancelRemoteOperationResponse{
			Operation:      remoteOperationProto(requested.Operation),
			ReceiptSummary: receipt,
		}, nil
	}
	latest, receipt := s.dispatchDeferredCancel(ctx, cancelOwner, requested.Operation)
	if !latest.IsTerminal() {
		s.kickDeferredPoller()
	}
	return &turingv1.CancelRemoteOperationResponse{
		Operation:      remoteOperationProto(latest),
		ReceiptSummary: effectiveCancelReceipt(latest, receipt),
	}, nil
}

func effectiveCancelReceipt(op repository.MCPDeferredOperation, fallback string) string {
	if op.CancelReceiptSummary != "" {
		return op.CancelReceiptSummary
	}
	if fallback != "" {
		return fallback
	}
	if op.IsTerminal() {
		return alreadyTerminalCancelReceipt(op)
	}
	return op.Summary
}

func remoteOperationProto(op repository.MCPDeferredOperation) *turingv1.McpRemoteOperation {
	return &turingv1.McpRemoteOperation{
		OperationId:          op.ID,
		SessionId:            op.SessionID,
		ParentRunId:          op.ParentRunID,
		ServerId:             op.MCPServerID,
		ServerName:           op.ServerName,
		ToolName:             op.ToolName,
		EndpointHost:         op.PinnedEndpointHost,
		State:                remoteOperationStateProto(op.EffectiveStatus()),
		CancelState:          remoteOperationCancelStateProto(op.CancelState),
		CancelReceiptSummary: op.CancelReceiptSummary,
		Summary:              op.EffectiveSummary(),
		StatusMessage:        op.StatusMessage,
		ResultIsError:        op.ResultIsError,
		ErrorCode:            op.ErrorCode,
		Joined:               op.Joined,
		ContinuationRunId:    op.ContinuationRunID,
		CreatedAt:            op.CreatedAt,
		UpdatedAt:            op.UpdatedAt,
		DeadlineAt:           op.DeadlineAt,
		FinishedAt:           op.FinishedAt,
		PendingElicitationId: op.PendingElicitationID,
	}
}

func remoteOperationStateProto(state string) turingv1.McpRemoteOperationState {
	switch state {
	case repository.MCPDeferredStatusPending:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_PENDING
	case repository.MCPDeferredStatusWorking:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING
	case repository.MCPDeferredStatusWaitingInput:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WAITING_INPUT
	case repository.MCPDeferredStatusCancelRequested:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED
	case repository.MCPDeferredStatusCompleted:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED
	case repository.MCPDeferredStatusFailed:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_FAILED
	case repository.MCPDeferredStatusCancelled:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCELLED
	case repository.MCPDeferredStatusUnknownOutcome:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME
	default:
		return turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNSPECIFIED
	}
}

func remoteOperationCancelStateProto(state string) turingv1.McpRemoteOperationCancelState {
	switch state {
	case repository.MCPDeferredCancelNone:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_NONE
	case repository.MCPDeferredCancelRequested:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED
	case repository.MCPDeferredCancelAcknowledged:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED
	case repository.MCPDeferredCancelConfirmed:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED
	case repository.MCPDeferredCancelUncertain:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN
	case repository.MCPDeferredCancelRevoked:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED
	default:
		return turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED
	}
}
