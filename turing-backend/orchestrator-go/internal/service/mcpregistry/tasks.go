package mcpregistry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	// inlineTaskDefaultBudget bounds an inline MCPP-004 task wait when the
	// caller's context carries no explicit deadline (matches the 30s default
	// tool deadline in the adoption plan — no implicit timeout increase).
	inlineTaskDefaultBudget = 30 * time.Second

	// maxTransientTaskPollErrors bounds consecutive transient tasks/get errors
	// (5xx/429/408/network) before abandoning the wait with ErrTaskOutcomeUnknown.
	maxTransientTaskPollErrors = 5
)

func inlineTaskAAD(serverID, runID string) []byte {
	return []byte("mcp-inline-task:" + serverID + ":" + runID)
}

// executeInlineTask implements MCPP-004 opt-in inline polling for a flat
// resultType="task" response from tools/call.
//
// Custody and safety invariants:
//   - The opaque taskId is sealed with secretbox.Sealer and persisted in
//     mcp_inline_tasks BEFORE the first tasks/get poll.
//   - The handle is purged on exit (and purged on startup recovery if orphaned).
//   - Before every tasks/get poll — and under the same credential read lock as
//     best-effort tasks/cancel — dispatch custody, remote egress decision,
//     server enablement, URL, and credential generation are re-checked; any
//     revocation, rotation, deletion, or session withdrawal stops all further
//     traffic immediately (including cancellation traffic).
//   - Server pollIntervalMs is respected (default 5s, min 2s, NEVER capped
//     downward); if the next poll would exceed the remaining deadline, polling
//     stops immediately (sending authorized tasks/cancel) with
//     ErrTaskOutcomeUnknown.
//   - Transient retryable tasks/get errors (429/5xx/408/retryable JSON-RPC/
//     transport) retry within the deadline honoring Retry-After and backoff;
//     giving up always wraps in ErrTaskOutcomeUnknown.
//   - taskId is added to the client's redaction list and never appears in logs,
//     status messages, errors, events, or tool results.
func (s *Server) executeInlineTask(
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
) (map[string]any, error) {
	if s.sealer == nil {
		return nil, mcpwire.ErrUnexpectedTaskResult
	}
	taskID := initial.TaskID
	peer.addSecret(taskID)

	sealedTaskID, err := s.sealer.Seal([]byte(taskID), inlineTaskAAD(server.ID, input.RunID))
	if err != nil {
		return nil, errors.New("seal MCP inline task handle failed")
	}
	taskRowID, err := s.repo.CreateMCPInlineTask(ctx, input.RunID, server.ID, input.ToolName, sealedTaskID)
	if err != nil {
		return nil, mcpwire.ErrTaskOutcomeUnknown
	}
	defer func() {
		purgeCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
		defer cancel()
		_ = s.repo.PurgeMCPInlineTask(purgeCtx, taskRowID)
	}()

	deadline, hasDeadline := ctx.Deadline()
	if !hasDeadline {
		deadline = s.currentTime().Add(inlineTaskDefaultBudget)
	}
	capDeadlineWithTTL := func(ttlMs *int64) {
		if ttlMs == nil {
			return
		}
		d := mcpwire.DurationFromMillis(*ttlMs)
		nowTime := s.currentTime()
		if d < deadline.Sub(nowTime) {
			deadline = nowTime.Add(d)
		}
	}
	capDeadlineWithTTL(initial.TTLMs)

	state := initial
	transientFailures := 0
	var retryDelayOverride time.Duration
	seenInputKeys := map[string]struct{}{}
	elicitRounds, err := s.repo.CountMCPElicitationsForCall(ctx, input.RunID, input.ToolCallID, "")
	if err != nil {
		return nil, mcpwire.ErrTaskOutcomeUnknown
	}
	host := endpointHostFor(initialURL)

	for state.Status == mcpwire.TaskStatusWorking || state.Status == mcpwire.TaskStatusInputRequired {
		if state.Status == mcpwire.TaskStatusInputRequired {
			if !s.elicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal) {
				s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, 0, "elicitation_not_allowed")
				s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
				if s.elicitationEnabled && expectedPolicy != "safe" {
					return nil, mcpwire.ErrElicitationMutatingToolRefused
				}
				return nil, mcpwire.ErrUnexpectedInputRequired
			}
			if len(state.InputRequests) == 0 {
				s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, 0, "invalid_elicitation_schema")
				s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
				return nil, mcpwire.ErrElicitationInvalidSchema
			}
			unseen := make(map[string]any, len(state.InputRequests))
			for key, val := range state.InputRequests {
				if _, seen := seenInputKeys[key]; !seen {
					unseen[key] = val
				}
			}
			if len(unseen) > 0 {
				urlAllowed := s.urlElicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal)
				parsed, parseErr := mcpwire.ParseInputRequiredRequestsWithOptions(unseen, peer.redactString, mcpwire.ElicitationParseOptions{
					AllowURLMode: urlAllowed,
				})
				if parseErr != nil {
					s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, elicitRounds+1, elicitationRefusalReason(parseErr))
					s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
					return nil, parseErr
				}
				elicitMeta, metaErr := s.validateAndEnrichElicitationRequests(ctx, parsed, peer)
				if metaErr != nil {
					if ctx.Err() == nil {
						s.auditElicitationRefusalWithMode(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, elicitRounds+1, elicitationRefusalReason(metaErr), parsed[0].EffectiveMode(), "")
					}
					s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
					return nil, metaErr
				}
				elicitRounds++
				if elicitRounds > mcpwire.MaxElicitationRounds {
					s.auditElicitationRefusalWithMode(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, elicitRounds, "rounds_exceeded", elicitMeta.mode, elicitMeta.targetHost)
					s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
					return nil, mcpwire.ErrElicitationRoundsExceeded
				}
				elicitID, decision, waitErr := s.awaitInlineElicitation(
					ctx,
					server,
					input,
					repository.MCPElicitationModeInlineTask,
					elicitRounds,
					initialCredGen,
					initialURL,
					parsed,
					elicitMeta,
					"",
					false,
					deadline,
				)
				if waitErr != nil {
					s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
					return nil, waitErr
				}
				for _, req := range parsed {
					seenInputKeys[req.Key] = struct{}{}
				}
				var wireResponses map[string]any
				if decision.action == mcpwire.ElicitationActionAccept {
					wireResponses = mcpwire.BuildAcceptInputResponses(parsed, decision.normalizedAnswers)
				} else {
					wireResponses = mcpwire.BuildDeclineInputResponses(parsed, decision.action)
				}
				lock.RLock()
				authErr := s.verifyTaskPollCustodyLocked(ctx, server, input, "safe", false, initialCredGen, initialURL)
				if authErr != nil {
					lock.RUnlock()
					s.markInlineDeliveryFailed(ctx, elicitID, "Authorization, policy, endpoint, or credentials changed before tasks/update was sent.")
					return nil, repository.ErrMCPElicitationCustodyRevoked
				}
				updCtx, cancelUpd := s.exchangeContext(ctx)
				updateErr := peer.updateTask(updCtx, taskID, wireResponses)
				cancelUpd()
				lock.RUnlock()
				if updateErr != nil {
					s.markInlineDeliveryFailed(ctx, elicitID, "Remote tasks/update failed.")
					return nil, fmt.Errorf("%w: %w", mcpwire.ErrTaskOutcomeUnknown, peer.redactErr(updateErr))
				}
			}
		}

		delay := mcpwire.NextTaskPollDelay(state.PollIntervalMs)
		if retryDelayOverride > delay {
			delay = retryDelayOverride
		}
		retryDelayOverride = 0

		nowTime := s.currentTime()
		if nowTime.Add(delay).After(deadline) {
			// Server asked to wait longer than our remaining deadline: never
			// poll faster than requested; cancel if still authorized and stop.
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
			return nil, fmt.Errorf("%w: server poll interval exceeds remaining wait budget", mcpwire.ErrTaskOutcomeUnknown)
		}

		if err := s.sleepWithContext(ctx, delay); err != nil {
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, fmt.Errorf("%w: inline task wait deadline exceeded", mcpwire.ErrTaskOutcomeUnknown)
			}
			return nil, err
		}

		if s.currentTime().After(deadline) {
			s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
			return nil, fmt.Errorf("%w: inline task wait deadline exceeded", mcpwire.ErrTaskOutcomeUnknown)
		}

		lock.RLock()
		authErr := s.verifyTaskPollCustodyLocked(ctx, server, input, expectedPolicy, unattended, initialCredGen, initialURL)
		if authErr != nil {
			lock.RUnlock()
			// If the run itself was cancelled in the DB while the session,
			// server, tool, and credentials remain authorized, still send
			// best-effort tasks/cancel under the lock; any server/credential/
			// session withdrawal returns false inside cancelTaskIfAuthorized.
			if errors.Is(authErr, mcpwire.ErrTaskOutcomeUnknown) {
				s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
			}
			return nil, authErr
		}
		nextState, pollErr := peer.getTask(ctx, taskID)
		lock.RUnlock()

		if pollErr != nil {
			if ctx.Err() != nil {
				s.cancelTaskIfAuthorized(ctx, lock, server, input, expectedPolicy, unattended, initialCredGen, initialURL, peer, taskID)
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return nil, fmt.Errorf("%w: inline task wait deadline exceeded", mcpwire.ErrTaskOutcomeUnknown)
				}
				return nil, ctx.Err()
			}
			// Expired/unknown handle (-32602) or auth loss (401/403): remote
			// outcome is unknown; never translate into successful cancellation.
			var rpcErr mcpwire.JSONRPCError
			if errors.As(pollErr, &rpcErr) && rpcErr.Code == -32602 {
				return nil, fmt.Errorf("%w: remote task handle expired or unknown", mcpwire.ErrTaskOutcomeUnknown)
			}
			var httpErr *mcpwire.PeerHTTPError
			if errors.As(pollErr, &httpErr) && (httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden) {
				return nil, fmt.Errorf("%w: authentication refused while polling remote task", mcpwire.ErrTaskOutcomeUnknown)
			}
			if isRetryableTaskPollError(pollErr) && transientFailures < maxTransientTaskPollErrors {
				transientFailures++
				if httpErr != nil && httpErr.RetryAfter > 0 {
					retryDelayOverride = httpErr.RetryAfter
				}
				continue
			}
			return nil, fmt.Errorf("%w: %w", mcpwire.ErrTaskOutcomeUnknown, peer.redactErr(pollErr))
		}
		transientFailures = 0
		state = nextState
		capDeadlineWithTTL(state.TTLMs)
	}

	// Re-check custody before committing a terminal result (e.g. session
	// deletion landing while the final tasks/get was in flight).
	lock.RLock()
	authErr := s.verifyTaskPollCustodyLocked(ctx, server, input, expectedPolicy, unattended, initialCredGen, initialURL)
	lock.RUnlock()
	if authErr != nil {
		return nil, authErr
	}

	switch state.Status {
	case mcpwire.TaskStatusCompleted:
		return peer.redactResult(state.Result)
	case mcpwire.TaskStatusFailed:
		if state.Error == nil {
			return nil, mcpwire.TaskFailedError{RPCError: mcpwire.JSONRPCError{Code: -32603, Message: "remote task failed"}}
		}
		return nil, peer.redactErr(mcpwire.TaskFailedError{RPCError: *state.Error})
	case mcpwire.TaskStatusCancelled:
		return nil, peer.redactErr(mcpwire.TaskCancelledError{StatusMessage: state.StatusMessage})
	case mcpwire.TaskStatusInputRequired:
		return nil, mcpwire.ErrUnexpectedInputRequired
	default:
		return nil, mcpwire.ErrTaskOutcomeUnknown
	}
}

func isRetryableTaskPollError(err error) bool {
	if err == nil {
		return false
	}
	var blocked *backendegress.RedirectBlockedError
	if errors.As(err, &blocked) {
		return false
	}
	var httpErr *mcpwire.PeerHTTPError
	if errors.As(err, &httpErr) {
		return httpErr.Retryable()
	}
	var rpcErr mcpwire.JSONRPCError
	if errors.As(err, &rpcErr) {
		return mcpwire.IsRetryableJSONRPCError(rpcErr.Code)
	}
	if errors.Is(err, mcpwire.ErrUnsupportedResultType) || errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
		return false
	}
	// Transient transport / premature stream closure on a read-only tasks/get
	// status poll is safe to retry within the deadline.
	return true
}

func (s *Server) verifyTaskPollCustodyLocked(
	ctx context.Context,
	server repository.MCPServerRecord,
	input CallInput,
	expectedPolicy string,
	unattended bool,
	initialCredGen [32]byte,
	initialURL string,
) error {
	credGen, currentURL, enabled, err := s.repo.MCPServerCredentialGeneration(ctx, server.ID)
	if err != nil || !enabled || currentURL != initialURL || credGen != initialCredGen {
		return fmt.Errorf("%w: MCP server endpoint or credentials changed during task wait", mcpwire.ErrTaskOutcomeUnknown)
	}
	if server.Tier == repository.MCPServerTierRemoteURL {
		allowed, err := s.repo.RunAllowsRemoteMCP(ctx, input.RunID, server.Name, currentURL, input.ToolName)
		if err != nil || !allowed {
			return fmt.Errorf("%w: remote MCP egress authorization was revoked", mcpwire.ErrTaskOutcomeUnknown)
		}
	}
	dispatch, err := s.repo.MCPDispatchActive(ctx, repository.MCPDispatchCall{
		ServerID:       server.ID,
		ServerName:     server.Name,
		RunID:          input.RunID,
		ToolName:       input.ToolName,
		ExpectedPolicy: expectedPolicy,
		Unattended:     unattended,
	})
	if err != nil {
		return fmt.Errorf("%w: validate MCP task custody", mcpwire.ErrTaskOutcomeUnknown)
	}
	if dispatch.Unattended.Refusal != "" {
		return s.refuseUnattendedCall(ctx, input, server.Name, dispatch.Unattended)
	}
	if !dispatch.Active {
		return fmt.Errorf("%w: MCP task dispatch custody was revoked", mcpwire.ErrTaskOutcomeUnknown)
	}
	return nil
}

// cancelTaskIfAuthorized holds the server's credential read lock across BOTH
// the authorization check and the bounded best-effort tasks/cancel call, so a
// concurrent credential rotation or server deletion can never race between
// verification and network dispatch.
func (s *Server) cancelTaskIfAuthorized(
	ctx context.Context,
	lock *sync.RWMutex,
	server repository.MCPServerRecord,
	input CallInput,
	expectedPolicy string,
	unattended bool,
	initialCredGen [32]byte,
	initialURL string,
	peer *mcpClient,
	taskID string,
) {
	checkCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
	defer cancel()
	lock.RLock()
	defer lock.RUnlock()
	credGen, currentURL, enabled, err := s.repo.MCPServerCredentialGeneration(checkCtx, server.ID)
	if err != nil || !enabled || currentURL != initialURL || credGen != initialCredGen {
		return
	}
	if server.Tier == repository.MCPServerTierRemoteURL {
		allowed, err := s.repo.RunAllowsRemoteMCP(checkCtx, input.RunID, server.Name, currentURL, input.ToolName)
		if err != nil || !allowed {
			return
		}
	}
	sessionState, err := s.repo.SessionWithdrawalStateForRun(checkCtx, input.RunID)
	if err != nil || sessionState != "active" {
		return
	}
	policy, toolEnabled, found, err := s.repo.GetToolPolicy(checkCtx, server.Name, input.ToolName)
	if err != nil || !found || !toolEnabled || policy != expectedPolicy {
		return
	}
	if unattended {
		check, err := s.repo.CheckUnattendedCall(checkCtx, input.RunID, server.Name, input.ToolName)
		if err != nil || check.Refusal != "" {
			return
		}
	}
	peer.cancelTask(taskID)
}

func (s *Server) sleepWithContext(ctx context.Context, d time.Duration) error {
	if s.taskSleepFunc != nil {
		return s.taskSleepFunc(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
