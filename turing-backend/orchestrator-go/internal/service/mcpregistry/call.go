package mcpregistry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(
		ctx context.Context,
		approvalID string,
		runID string,
		serverName string,
		serverID string,
		toolName string,
		args map[string]any,
	) error
}

type CallInput struct {
	ServerID            string
	RunID               string
	ApprovalID          string
	ToolName            string
	Args                map[string]any
	AssignmentAttemptID string
	ToolCallID          string
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer) {
	s.approvals = enforcer
}

// UnattendedRefuser makes a refused call of an unattended run visible: it
// fails the run and writes its automation.tool.blocked row in one
// transaction, and publishes the failure. The runtime implements it, because
// it owns the event bus.
type UnattendedRefuser interface {
	RefuseUnattendedCall(ctx context.Context, runID string, block repository.UnattendedToolBlock) error
}

// SetUnattendedRefuser wires the refusal hook. With none wired, every call
// of an unattended run is refused.
func (s *Server) SetUnattendedRefuser(refuser UnattendedRefuser) {
	s.unattendedRefuser = refuser
}

func (s *Server) CallTool(ctx context.Context, input CallInput) (map[string]any, error) {
	if input.ServerID == "" || input.RunID == "" || input.ToolName == "" {
		return nil, errors.New("MCP server, run, and tool are required")
	}
	server, err := s.repo.GetMCPServer(ctx, input.ServerID)
	if err != nil {
		return nil, err
	}
	if repository.IsTeamServerName(server.Name) {
		// Its row survives the upgrade, but its tools are withdrawn: the name
		// belongs to the orchestrator's team pseudo-server now.
		return nil, errors.New("MCP server named `team` is withdrawn; register it under another name")
	}
	// An unattended run's grant is checked first, for every tier and before
	// anything is spent: an automation's frozen allowlist bounds every tool its
	// run calls, and the automation as it stands now may only narrow it. A run
	// that skipped the beacon is held to it here all the same.
	unattended, err := s.repo.CheckUnattendedCall(ctx, input.RunID, server.Name, input.ToolName)
	if err != nil {
		return nil, errors.New("read automation grant")
	}
	if unattended.Unattended {
		if s.unattendedRefuser == nil {
			return nil, status.Error(codes.PermissionDenied, "unattended MCP calls are refused: no refusal hook is configured")
		}
		if unattended.Refusal != "" {
			return nil, s.refuseUnattendedCall(ctx, input, server.Name, unattended)
		}
	}
	// A job that enforces its frozen set may use nothing outside it, so the
	// call ends before an approval is spent or the server is reached.
	selection, err := s.repo.RunToolSelection(ctx, input.RunID)
	if err != nil {
		return nil, errors.New("read run tool selection")
	}
	if !selection.Allows(server.Name + "/" + input.ToolName) {
		return nil, errors.New("MCP tool is not selected for this run")
	}
	// Replay check for MCPP-005 deferred operations BEFORE spending any
	// approval or touching the network: a retried call for the exact same
	// (run_id, tool_call_id) returns the persisted deferred receipt without
	// replaying tools/call.
	if input.ToolCallID != "" && input.AssignmentAttemptID != "" {
		if existing, found, lookupErr := s.repo.MCPDeferredOperationForToolCall(ctx, input.RunID, input.ToolCallID); lookupErr != nil {
			return nil, errors.New("read existing deferred MCP operation")
		} else if found {
			currentAttempt, attemptErr := s.repo.DelegationAssignmentCurrent(ctx, input.RunID, input.AssignmentAttemptID)
			if attemptErr != nil || !currentAttempt {
				return nil, repository.ErrAssignmentFenced
			}
			argsHash, hashErr := approvalsvc.ArgumentsHash(input.Args)
			if hashErr != nil {
				return nil, errors.New("hash tool arguments failed")
			}
			if existing.ArgsHash != argsHash {
				return nil, repository.ErrMCPDeferredOperationArgumentsChanged
			}
			return deferredReceipt(existing), nil
		}
	}
	if server.Tier == repository.MCPServerTierBundled {
		return nil, errors.New("bundled MCP calls stay on their cooperating server path")
	}
	if !server.Enabled {
		return nil, errors.New("MCP server is disabled")
	}
	if server.Tier == repository.MCPServerTierRemoteURL {
		allowed, err := s.repo.RunAllowsRemoteMCP(
			ctx,
			input.RunID,
			server.Name,
			server.URL,
			input.ToolName,
		)
		if err != nil {
			return nil, errors.New("validate remote MCP egress decision")
		}
		if !allowed {
			return nil, errors.New("remote MCP call is not covered by the run egress decision")
		}
	}
	policy, enabled, found, err := s.repo.GetToolPolicy(ctx, server.Name, input.ToolName)
	if err != nil {
		return nil, err
	}
	if !found || !enabled || policy == "disabled" {
		return nil, errors.New("MCP tool is disabled or unregistered")
	}
	switch policy {
	case "safe":
	case "approval_required":
		if s.approvals == nil {
			return nil, errors.New("caller-side approval enforcement is not configured")
		}
		if err := s.approvals.ConsumeApprovalForThirdParty(
			ctx,
			input.ApprovalID,
			input.RunID,
			server.Name,
			// server.ID (not merely re-derived from input.ServerID,
			// though they are the same value here — GetMCPServer looked
			// this row up by exactly that id): this is the immutable
			// binding compared against the approval's own
			// ApprovalRecord.MCPServerID, so a server deleted and
			// re-registered under server.Name cannot let an approval
			// meant for the original row be consumed against this new
			// one — see ConsumeApprovalForThirdParty's own doc comment.
			server.ID,
			input.ToolName,
			input.Args,
		); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported MCP tool policy %q", policy)
	}
	if server.Tier == repository.MCPServerTierRemoteURL {
		allowed, err := s.repo.RunAllowsRemoteMCP(
			ctx, input.RunID, server.Name, server.URL, input.ToolName,
		)
		if err != nil {
			return nil, errors.New("revalidate remote MCP egress decision")
		}
		if !allowed {
			return nil, errors.New("remote MCP call was revoked before dispatch")
		}
	}
	// The grant is read again here, for an unattended run, in the same read
	// transaction as the liveness check: a revocation committed after the
	// entry check, while the approval was handled, is refused with the
	// approval spent and nothing sent.
	dispatch, err := s.repo.MCPDispatchActive(ctx, repository.MCPDispatchCall{
		ServerID: server.ID, ServerName: server.Name, RunID: input.RunID,
		ToolName: input.ToolName, ExpectedPolicy: policy, Unattended: unattended.Unattended,
	})
	if err != nil {
		return nil, errors.New("validate MCP dispatch state")
	}
	if dispatch.Unattended.Refusal != "" {
		return nil, s.refuseUnattendedCall(ctx, input, server.Name, dispatch.Unattended)
	}
	if !dispatch.Active {
		return nil, errors.New("MCP call was revoked before dispatch")
	}
	// This final active-state check is the dispatch linearization point. A
	// cancellation, policy change or revocation of an automation's grant
	// committed later observes an already in-flight call; it does not
	// retroactively restore a consumed approval.
	//
	// The credential-fence critical section starts here, deliberately
	// after every step above that either does not touch the server's
	// token at all or can legitimately block for an unbounded time
	// (caller-side approval enforcement): RotateMcpServerToken excludes
	// every reader of this same server's credential lock for its own repo
	// read/seal/atomic-replace/status-reset (see rotateServerTokenLocked),
	// so from this point through the network call and either outcome of
	// recording this call's own liveness status below, no concurrent
	// rotation of *this* server can be silently finishing underneath it
	// — a rotation of any other server is entirely unaffected, since the
	// lock is keyed by server id (see credentialLock).
	if s.callCredentialLockBarrier != nil {
		s.callCredentialLockBarrier()
	}
	lock := s.credentialLock(server.ID)
	lock.RLock()
	lockHeld := true
	defer func() {
		if lockHeld {
			lock.RUnlock()
		}
	}()
	current, err := s.repo.GetMCPServer(ctx, server.ID)
	if err != nil {
		if errors.Is(err, repository.ErrMCPServerNotFound) {
			s.forgetCredentialLockIfCurrent(server.ID, lock)
		}
		return nil, err
	}
	resolvedAuth, err := s.resolveServerAuth(ctx, current, false)
	if err != nil {
		return nil, err
	}
	tasksAllowed := s.tasksAllowedFor(current)
	elicitationAllowed := s.elicitationAllowedFor(current, policy, unattended.Unattended, dispatch.SessionKind, dispatch.IsChannelOrExternal)
	urlElicitationAllowed := s.urlElicitationAllowedFor(current, policy, unattended.Unattended, dispatch.SessionKind, dispatch.IsChannelOrExternal)
	var initialCredGen [32]byte
	if tasksAllowed || elicitationAllowed {
		var credErr error
		initialCredGen, _, _, credErr = s.repo.MCPServerCredentialGeneration(ctx, current.ID)
		if credErr != nil {
			return nil, errors.New("read MCP server credential generation")
		}
	}
	var paramBindings map[string][]mcpwire.ParamHeaderBinding
	if toolRow, terr := s.repo.GetToolByName(ctx, current.Name, input.ToolName); terr == nil && toolRow.SchemaJSON != "" {
		var schema map[string]any
		if json.Unmarshal([]byte(toolRow.SchemaJSON), &schema) == nil {
			if extracted := mcpwire.ExtractParamHeaderAnnotations(schema); len(extracted) > 0 {
				paramBindings = map[string][]mcpwire.ParamHeaderBinding{input.ToolName: extracted}
			}
		}
	}
	peer := newMCPClientWithOptions(current.URL, resolvedAuth.bearerToken, s.clientFor(current), mcpClientOptions{
		era:                    s.effectiveClientEra(),
		tasksEnabled:           tasksAllowed,
		formElicitationEnabled: elicitationAllowed,
		urlElicitationEnabled:  urlElicitationAllowed,
		customHeaders:          resolvedAuth.customHeaders,
		secrets:                resolvedAuth.secrets,
		toolParamBindings:      paramBindings,
	})
	// Detached: the peer controls how slowly it answers, and this must not
	// extend either the dispatch or the credential read lock it runs under.
	defer func() { go peer.releaseSession() }()
	callCtx, cancelCall := s.exchangeContext(ctx)
	outcome, err := peer.callToolOutcome(callCtx, input.ToolName, input.Args)
	cancelCall()
	if err != nil {
		var refusalReason string
		mutatingRefused := false
		switch {
		case errors.Is(err, mcpwire.ErrUnexpectedInputRequired) && s.elicitationEnabled && policy != "safe":
			refusalReason = "mutating_tool_refused"
			mutatingRefused = true
		case errors.Is(err, mcpwire.ErrUnexpectedInputRequired) && s.elicitationEnabled && unattended.Unattended:
			refusalReason = "unattended_run_refused"
		case errors.Is(err, mcpwire.ErrUnexpectedInputRequired) && s.elicitationEnabled && dispatch.SessionKind != "chat":
			refusalReason = "delegation_session_refused"
		case errors.Is(err, mcpwire.ErrUnexpectedInputRequired) && s.elicitationEnabled && dispatch.IsChannelOrExternal:
			refusalReason = "channel_or_external_run_refused"
		case isTypedElicitationRefusal(err):
			refusalReason = elicitationRefusalReason(err)
		}
		if refusalReason != "" {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", current.ID, current.Name, input.ToolName, endpointHostFor(current.URL), 0, refusalReason)
		}
		if mutatingRefused {
			return nil, mcpwire.ErrElicitationMutatingToolRefused
		}
		if resolvedAuth.oauthUsed {
			var httpErr *mcpwire.PeerHTTPError
			if errors.As(err, &httpErr) && httpErr.StatusCode == 401 {
				// Evict the stale cached OAuth access token conditionally on
				// updated_at so the next call refreshes, without replaying
				// this potentially executed tools/call.
				clearCtx, clearCancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
				_ = s.repo.ClearMCPServerOAuthAccessToken(clearCtx, current.ID, resolvedAuth.oauthUpdatedAt)
				clearCancel()
			}
		}
		_ = s.repo.SetMCPServerStatus(ctx, server.ID, "down", boundedStatusMessage(err.Error()))
		return nil, err
	}
	if outcome.inputRequired != nil {
		// Release the credential read lock before waiting on user input
		// so credential rotation or server deletion is never blocked and
		// immediately fences any subsequent continuation dispatch.
		lockHeld = false
		lock.RUnlock()
		result, mrtrErr := s.executeInlineMRTR(
			ctx,
			lock,
			current,
			input,
			policy,
			unattended.Unattended,
			dispatch.SessionKind,
			dispatch.IsChannelOrExternal,
			initialCredGen,
			current.URL,
			resolvedAuth,
			peer,
			*outcome.inputRequired,
		)
		if mrtrErr != nil {
			return nil, mrtrErr
		}
		if err := s.repo.SetMCPServerStatus(ctx, server.ID, "up", ""); err != nil {
			log.Printf("record successful MCP MRTR call liveness for %s: %v", server.Name, err)
		}
		return result, nil
	}
	if outcome.task != nil {
		// Release the credential read lock before deferred persistence or
		// multi-second inline task polling so a concurrent rotation/deletion
		// is never blocked and immediately fences any subsequent tasks/get.
		lockHeld = false
		lock.RUnlock()
		if receipt, handled, deferErr := s.tryDeferTask(
			ctx,
			lock,
			current,
			input,
			policy,
			unattended.Unattended,
			dispatch.SessionKind,
			dispatch.IsChannelOrExternal,
			initialCredGen,
			current.URL,
			peer,
			*outcome.task,
		); handled {
			if deferErr != nil {
				return nil, deferErr
			}
			if err := s.repo.SetMCPServerStatus(ctx, server.ID, "up", ""); err != nil {
				log.Printf("record successful MCP deferred task liveness for %s: %v", server.Name, err)
			}
			return receipt, nil
		}
		result, taskErr := s.executeInlineTask(
			ctx,
			lock,
			current,
			input,
			policy,
			unattended.Unattended,
			dispatch.SessionKind,
			dispatch.IsChannelOrExternal,
			initialCredGen,
			current.URL,
			peer,
			*outcome.task,
		)
		if taskErr != nil {
			return nil, taskErr
		}
		if err := s.repo.SetMCPServerStatus(ctx, server.ID, "up", ""); err != nil {
			log.Printf("record successful MCP task liveness for %s: %v", server.Name, err)
		}
		return result, nil
	}
	if err := s.repo.SetMCPServerStatus(ctx, server.ID, "up", ""); err != nil {
		log.Printf("record successful MCP call liveness for %s: %v", server.Name, err)
	}
	return outcome.result, nil
}

// refuseUnattendedCall answers a call the grant check refused. A refusal that
// fails the run goes to the runtime's hook, which fails it, writes its
// automation.tool.blocked row and publishes the failure; the call is refused
// with PermissionDenied naming the code even when that fails, which is logged.
// The hook runs on a context of its own, so a caller that gives up on the call
// cannot take the failure down with it. A direct call carries no tool call id,
// so the row has no target.
func (s *Server) refuseUnattendedCall(ctx context.Context, input CallInput, serverName string, call repository.UnattendedCall) error {
	if call.Fatal() {
		hookCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.unattendedRefuser.RefuseUnattendedCall(hookCtx, input.RunID, repository.UnattendedToolBlock{
			AutomationID: call.Grant.AutomationID, AutomationName: call.Grant.AutomationName,
			ServerName: serverName, ToolName: input.ToolName, Code: call.Refusal,
		}); err != nil {
			log.Printf("fail run %s after its MCP call was refused (%s): %v", input.RunID, call.Refusal, err)
		}
	}
	return status.Error(codes.PermissionDenied, call.Refusal)
}
