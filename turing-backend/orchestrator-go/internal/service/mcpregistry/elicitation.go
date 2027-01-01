package mcpregistry

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"golang.org/x/net/idna"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	defaultElicitationWaitTTL    = 5 * time.Minute
	inlineMCPExchangeTimeout     = 30 * time.Second
	inlineContinuationHeadroom   = 5 * time.Second
	inlineRaceDrainGrace         = time.Second
	deferredUpdateAttemptTimeout = 10 * time.Second
	deferredUpdateTotalTimeout   = 25 * time.Second
	maxDeferredUpdateAttempts    = 3
	deferredUpdateRetryDelay     = 500 * time.Millisecond
	elicitationURLResolveTimeout = 5 * time.Second
)

var errElicitationURLResolutionTransient = errors.New("destination host lookup failed transiently")

func registerElicitationURLSecrets(peer *mcpClient, targetURL string) {
	if peer == nil || targetURL == "" {
		return
	}
	peer.addSecret(targetURL)
	if parsed, err := url.Parse(targetURL); err == nil && parsed.RawQuery != "" {
		peer.addSecret(parsed.RawQuery)
		if values, qErr := url.ParseQuery(parsed.RawQuery); qErr == nil {
			for _, vals := range values {
				for _, v := range vals {
					if len(v) >= 6 {
						peer.addSecret(v)
					}
				}
			}
		}
	}
}

func callerMayReadElicitationTargetURL(ctx context.Context) bool {
	principal, ok := auth.PrincipalFromContext(ctx)
	if !ok || principal.Kind != auth.PrincipalDevice {
		return true
	}
	return slices.Contains(principal.Scopes, repository.DeviceScopeApprovals)
}

type elicitationDecision struct {
	action            string
	normalizedAnswers map[string]map[string]any
	err               error
}

type validatedElicitationMeta struct {
	mode                  string
	targetURL             string
	targetHost            string
	externalElicitationID string
}

func elicitationStateAAD(elicitationID, serverID, runID string) []byte {
	return []byte("mcp-elicitation-state:" + elicitationID + ":" + serverID + ":" + runID)
}

func elicitationURLAAD(elicitationID, serverID, runID string) []byte {
	return []byte("mcp-elicitation-url:" + elicitationID + ":" + serverID + ":" + runID)
}

// SetElicitationEnabled toggles opt-in MCPP-007 MCP 2026-07-28 user-answered
// form elicitation for safe (non-mutating) tools.
func (s *Server) SetElicitationEnabled(enabled bool) {
	s.elicitationEnabled = enabled
}

// SetURLElicitationEnabled toggles opt-in MCP 2026-07-28 URL-mode elicitation
// for safe (non-mutating) attended chat tools. Has no effect unless
// SetElicitationEnabled(true) is also set.
func (s *Server) SetURLElicitationEnabled(enabled bool) {
	s.urlElicitationEnabled = enabled
}

// SetElicitationURLLookupIP overrides the DNS resolver used to validate
// URL-mode elicitation target hosts against egress.ResolvePublicAddress (for
// deterministic unit/eval tests; production defaults to net.DefaultResolver).
func (s *Server) SetElicitationURLLookupIP(lookup backendegress.LookupIP) {
	s.elicitationURLLookupIP = lookup
}

func (s *Server) effectiveElicitationURLLookupIP() backendegress.LookupIP {
	if s.elicitationURLLookupIP != nil {
		return s.elicitationURLLookupIP
	}
	return net.DefaultResolver.LookupIPAddr
}

// SetElicitationWaitTTL overrides the default pending TTL for form and URL
// elicitations (used by tests; production defaults to 5m).
func (s *Server) SetElicitationWaitTTL(ttl time.Duration) {
	s.elicitationWaitTTL = ttl
}

func (s *Server) effectiveElicitationWaitTTL() time.Duration {
	if s.elicitationWaitTTL > 0 {
		return s.elicitationWaitTTL
	}
	return defaultElicitationWaitTTL
}

// elicitationAllowedFor reports whether a tool call may advertise and accept
// MCP 2026-07-28 form elicitation. Safety boundary (fail closed):
//   - TURING_MCP_ELICITATION_ENABLED=true
//   - TURING_MCP_CLIENT_ERA=dual
//   - secretbox.Sealer configured (opaque requestState is always sealed)
//   - Non-bundled registered MCP server
//   - Non-mutating ("safe") tool policy ONLY — approval_required mutating tools
//     are strictly excluded
//   - Attended native owner chat session ONLY — unattended automation runs,
//     hidden delegation specialist sessions, and channel/external-MCP runs
//     never advertise or accept elicitation
func (s *Server) elicitationAllowedFor(
	server repository.MCPServerRecord,
	policy string,
	unattended bool,
	sessionKind string,
	isChannelOrExternal bool,
) bool {
	return s.elicitationEnabled &&
		s.effectiveClientEra() == mcpwire.ClientEraDual &&
		s.sealer != nil &&
		server.Tier != repository.MCPServerTierBundled &&
		policy == "safe" &&
		!unattended &&
		sessionKind == "chat" &&
		!isChannelOrExternal
}

// urlElicitationAllowedFor reports whether a tool call may advertise and
// accept MCP 2026-07-28 URL-mode elicitation. Requires BOTH
// TURING_MCP_ELICITATION_ENABLED=true AND TURING_MCP_URL_ELICITATION_ENABLED=true
// in addition to every attended safe-chat safety fence.
func (s *Server) urlElicitationAllowedFor(
	server repository.MCPServerRecord,
	policy string,
	unattended bool,
	sessionKind string,
	isChannelOrExternal bool,
) bool {
	return s.urlElicitationEnabled &&
		s.elicitationAllowedFor(server, policy, unattended, sessionKind, isChannelOrExternal)
}

// validateElicitationTargetURL enforces full HTTPS-only + IDNA ASCII +
// egress.ResolvePublicAddress SSRF validation on a URL-mode elicitation URL.
// Never interpolates rawURL or query parameters into errors.
func (s *Server) validateElicitationTargetURL(ctx context.Context, rawURL string) (string, string, error) {
	if _, err := mcpwire.ValidateElicitationURLStructure(rawURL); err != nil {
		return "", "", err
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", mcpwire.ErrElicitationInvalidURL
	}
	rawHost := parsed.Hostname()
	port := parsed.Port()
	effectivePort := port
	if effectivePort == "" {
		effectivePort = "443"
	}

	var asciiHost string
	if addr, parseErr := netip.ParseAddr(rawHost); parseErr == nil {
		addr = addr.Unmap()
		if !backendegress.IsPublicIP(addr.AsSlice()) {
			return "", "", fmt.Errorf("%w: %w", mcpwire.ErrElicitationInvalidURL, backendegress.ErrNonPublicAddress)
		}
		asciiHost = addr.String()
	} else {
		mapped, idnaErr := idna.Lookup.ToASCII(rawHost)
		if idnaErr != nil || strings.TrimSpace(mapped) == "" {
			return "", "", fmt.Errorf("%w: hostname IDNA normalization failed", mcpwire.ErrElicitationInvalidURL)
		}
		asciiHost = strings.TrimSuffix(strings.ToLower(mapped), ".")
		if asciiHost == "" || asciiHost == "localhost" ||
			strings.HasSuffix(asciiHost, ".localhost") ||
			strings.HasSuffix(asciiHost, ".local") ||
			strings.HasSuffix(asciiHost, ".internal") {
			return "", "", fmt.Errorf("%w: %w", mcpwire.ErrElicitationInvalidURL, backendegress.ErrNonPublicAddress)
		}
		if addr, parseErr := netip.ParseAddr(asciiHost); parseErr == nil {
			addr = addr.Unmap()
			if !backendegress.IsPublicIP(addr.AsSlice()) {
				return "", "", fmt.Errorf("%w: %w", mcpwire.ErrElicitationInvalidURL, backendegress.ErrNonPublicAddress)
			}
			asciiHost = addr.String()
		} else {
			resolveCtx, cancel := context.WithTimeout(ctx, elicitationURLResolveTimeout)
			_, resolveErr := backendegress.ResolvePublicAddress(
				resolveCtx,
				net.JoinHostPort(asciiHost, effectivePort),
				s.effectiveElicitationURLLookupIP(),
			)
			cancel()
			if resolveErr != nil {
				if ctx.Err() != nil {
					return "", "", ctx.Err()
				}
				if errors.Is(resolveErr, backendegress.ErrNonPublicAddress) {
					return "", "", fmt.Errorf("%w: %w", mcpwire.ErrElicitationInvalidURL, backendegress.ErrNonPublicAddress)
				}
				return "", "", fmt.Errorf("%w: %w", mcpwire.ErrElicitationInvalidURL, errElicitationURLResolutionTransient)
			}
		}
	}

	targetHost := asciiHost
	hostForURL := asciiHost
	if port != "" && port != "443" {
		hostForURL = net.JoinHostPort(asciiHost, port)
		targetHost = hostForURL
	} else if strings.Contains(asciiHost, ":") {
		hostForURL = "[" + asciiHost + "]"
	}
	clean := *parsed
	clean.Scheme = "https"
	clean.Host = hostForURL
	clean.Fragment = ""
	canonicalURL := clean.String()
	if len(canonicalURL) > mcpwire.MaxElicitationURLBytes {
		return "", "", fmt.Errorf("%w: canonical URL exceeds %d bytes", mcpwire.ErrElicitationInvalidURL, mcpwire.MaxElicitationURLBytes)
	}
	return canonicalURL, targetHost, nil
}

func (s *Server) validateAndEnrichElicitationRequests(
	ctx context.Context,
	requests []mcpwire.ElicitationFormRequest,
	peer *mcpClient,
) (validatedElicitationMeta, error) {
	if len(requests) == 0 {
		return validatedElicitationMeta{}, fmt.Errorf("%w: empty elicitation request list", mcpwire.ErrElicitationInvalidSchema)
	}
	mode := requests[0].EffectiveMode()
	for _, req := range requests[1:] {
		if req.EffectiveMode() != mode {
			return validatedElicitationMeta{}, fmt.Errorf("%w: mixed elicitation modes in one round", mcpwire.ErrElicitationInvalidSchema)
		}
	}
	if mode != mcpwire.ElicitationModeURL {
		return validatedElicitationMeta{mode: mcpwire.ElicitationModeForm}, nil
	}
	if !s.urlElicitationEnabled {
		return validatedElicitationMeta{}, mcpwire.ErrElicitationURLModeUnsupported
	}
	if len(requests) != 1 {
		return validatedElicitationMeta{}, fmt.Errorf("%w: URL-mode elicitation allows exactly one URL prompt per round", mcpwire.ErrElicitationInvalidSchema)
	}
	// Register raw URL + query secrets before DNS resolution so any subsequent
	// status message or peer error redacts them even if validation refuses the URL.
	registerElicitationURLSecrets(peer, requests[0].URL)
	canonicalURL, targetHost, err := s.validateElicitationTargetURL(ctx, requests[0].URL)
	if err != nil {
		return validatedElicitationMeta{}, err
	}
	registerElicitationURLSecrets(peer, canonicalURL)
	requests[0].Message = mcpwire.SanitizePeerText(
		mcpwire.ScrubElicitationURLFromText(requests[0].Message, canonicalURL),
		mcpwire.MaxElicitationMessageBytes,
	)
	requests[0].URL = canonicalURL
	requests[0].TargetHost = targetHost
	return validatedElicitationMeta{
		mode:                  mcpwire.ElicitationModeURL,
		targetURL:             canonicalURL,
		targetHost:            targetHost,
		externalElicitationID: requests[0].ExternalElicitationID,
	}, nil
}

func (s *Server) exchangeContext(parent context.Context) (context.Context, context.CancelFunc) {
	if deadline, ok := parent.Deadline(); ok && time.Until(deadline) <= inlineMCPExchangeTimeout {
		return parent, func() {}
	}
	return context.WithTimeout(parent, inlineMCPExchangeTimeout)
}

func (s *Server) registerElicitationWaiter(elicitationID string) chan elicitationDecision {
	ch := make(chan elicitationDecision, 1)
	s.elicitationWaitersMu.Lock()
	if s.elicitationWaiters == nil {
		s.elicitationWaiters = make(map[string]chan elicitationDecision)
	}
	s.elicitationWaiters[elicitationID] = ch
	s.elicitationWaitersMu.Unlock()
	return ch
}

func (s *Server) unregisterElicitationWaiter(elicitationID string) {
	s.elicitationWaitersMu.Lock()
	delete(s.elicitationWaiters, elicitationID)
	s.elicitationWaitersMu.Unlock()
}

func (s *Server) deliverElicitationDecision(elicitationID string, decision elicitationDecision) bool {
	s.elicitationWaitersMu.Lock()
	ch, ok := s.elicitationWaiters[elicitationID]
	if ok {
		delete(s.elicitationWaiters, elicitationID)
	}
	s.elicitationWaitersMu.Unlock()
	if !ok {
		return false
	}
	select {
	case ch <- decision:
		return true
	default:
		return false
	}
}

// ExpirePendingElicitations is a maintenance.Loop duty that expires overdue
// pending form elicitations, purges sealed_request_state, publishes
// mcp.elicitation.resolved / mcp.operation.updated events, and kicks the
// deferred poller when any deferred-task elicitation expired.
func (s *Server) ExpirePendingElicitations(ctx context.Context) error {
	evts, expiredDeferred, err := s.repo.ExpirePendingMCPElicitations(ctx, s.currentTime())
	if err != nil {
		return err
	}
	s.publishRepoEvents(evts)
	if expiredDeferred {
		s.kickDeferredPoller()
	}
	return nil
}

// PurgeOrphanedInlineElicitations runs once at startup to cancel inline MRTR
// or inline-task elicitations orphaned by an earlier orchestrator exit.
func (s *Server) PurgeOrphanedInlineElicitations(ctx context.Context) error {
	evts, err := s.repo.PurgeOrphanedInlineMCPElicitations(ctx, s.currentTime())
	if err != nil {
		return err
	}
	s.publishRepoEvents(evts)
	return nil
}

func (s *Server) recordElicitationAudit(ctx context.Context, actorType, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	normalized := make(map[string]any, len(payload))
	for k, v := range payload {
		if list, ok := v.([]string); ok {
			anyList := make([]any, len(list))
			for i, item := range list {
				anyList[i] = item
			}
			normalized[k] = anyList
			continue
		}
		normalized[k] = v
	}
	runID, _ := payload["run_id"].(string)
	auditCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
	defer cancel()
	if runID != "" {
		if _, err := s.audit.RecordForExistingRun(auditCtx, runID, actorType, "", action, target, normalized); err != nil {
			log.Printf("record MCP elicitation audit %s for %s: %v", action, target, err)
		}
		return
	}
	if err := s.audit.Record(auditCtx, "", actorType, "", action, target, normalized); err != nil {
		log.Printf("record MCP elicitation audit %s for %s: %v", action, target, err)
	}
}

func (s *Server) auditElicitationRequested(
	ctx context.Context,
	rec repository.MCPElicitationRecord,
	requests []mcpwire.ElicitationFormRequest,
) {
	if rec.EffectiveElicitationMode() == mcpwire.ElicitationModeURL {
		payload := map[string]any{
			"elicitation_id": rec.ID,
			"session_id":     rec.SessionID,
			"run_id":         rec.RunID,
			"server_id":      rec.MCPServerID,
			"server_name":    rec.ServerName,
			"tool_name":      rec.ToolName,
			"endpoint_host":  rec.PinnedEndpointHost,
			"url_host":       rec.TargetHost,
			"mode":           mcpwire.ElicitationModeURL,
			"round_number":   rec.RoundNumber,
			"outcome":        "requested",
		}
		if rec.OperationID != "" {
			payload["operation_id"] = rec.OperationID
		}
		s.recordElicitationAudit(ctx, "system", "mcp.elicitation.requested", rec.ID, payload)
		return
	}
	payload := map[string]any{
		"elicitation_id": rec.ID,
		"session_id":     rec.SessionID,
		"run_id":         rec.RunID,
		"server_id":      rec.MCPServerID,
		"server_name":    rec.ServerName,
		"tool_name":      rec.ToolName,
		"endpoint_host":  rec.PinnedEndpointHost,
		"mode":           rec.Mode,
		"round_number":   rec.RoundNumber,
		"request_count":  len(requests),
		"field_names":    mcpwire.ElicitationFieldNames(requests),
	}
	if rec.OperationID != "" {
		payload["operation_id"] = rec.OperationID
	}
	s.recordElicitationAudit(ctx, "system", "mcp.elicitation.requested", rec.ID, payload)
}

func (s *Server) auditElicitationRefusal(
	ctx context.Context,
	target string,
	sessionID string,
	runID string,
	operationID string,
	serverID string,
	serverName string,
	toolName string,
	endpointHost string,
	round int,
	reason string,
) {
	elicitMode := ""
	if reason == "url_mode_unsupported" || reason == "url_ssrf_refused" || reason == "invalid_elicitation_url" {
		elicitMode = mcpwire.ElicitationModeURL
	}
	s.auditElicitationRefusalWithMode(ctx, target, sessionID, runID, operationID, serverID, serverName, toolName, endpointHost, round, reason, elicitMode, "")
}

func (s *Server) auditElicitationRefusalWithMode(
	ctx context.Context,
	target string,
	sessionID string,
	runID string,
	operationID string,
	serverID string,
	serverName string,
	toolName string,
	endpointHost string,
	round int,
	reason string,
	elicitMode string,
	targetHost string,
) {
	payload := map[string]any{
		"run_id":        runID,
		"server_id":     serverID,
		"server_name":   serverName,
		"tool_name":     toolName,
		"endpoint_host": endpointHost,
		"reason":        reason,
	}
	if elicitMode == mcpwire.ElicitationModeURL {
		payload["mode"] = mcpwire.ElicitationModeURL
		payload["outcome"] = "refused"
		if targetHost != "" {
			payload["url_host"] = targetHost
		}
	}
	if sessionID != "" {
		payload["session_id"] = sessionID
	}
	if operationID != "" {
		payload["operation_id"] = operationID
	}
	if round > 0 {
		payload["round_number"] = round
	}
	s.recordElicitationAudit(ctx, "system", "mcp.elicitation.refused", target, payload)
}

func isTypedElicitationRefusal(err error) bool {
	return errors.Is(err, mcpwire.ErrElicitationURLModeUnsupported) ||
		errors.Is(err, mcpwire.ErrElicitationInvalidURL) ||
		errors.Is(err, mcpwire.ErrElicitationNonPublicHost) ||
		errors.Is(err, mcpwire.ErrElicitationSensitiveFieldRefused) ||
		errors.Is(err, mcpwire.ErrElicitationUnsupportedRequestMethod) ||
		errors.Is(err, mcpwire.ErrElicitationInvalidSchema) ||
		errors.Is(err, mcpwire.ErrElicitationMutatingToolRefused) ||
		errors.Is(err, mcpwire.ErrElicitationRoundsExceeded) ||
		errors.Is(err, repository.ErrMCPElicitationRoundsExceeded) ||
		errors.Is(err, repository.ErrMCPElicitationDuplicateKey) ||
		errors.Is(err, repository.ErrMCPElicitationCustodyRevoked) ||
		errors.Is(err, repository.ErrMCPElicitationExpired)
}

func elicitationRefusalReason(err error) string {
	switch {
	case errors.Is(err, mcpwire.ErrElicitationURLModeUnsupported):
		return "url_mode_unsupported"
	case errors.Is(err, mcpwire.ErrElicitationNonPublicHost),
		errors.Is(err, mcpwire.ErrElicitationInvalidURL) && errors.Is(err, backendegress.ErrNonPublicAddress):
		return "url_ssrf_refused"
	case errors.Is(err, mcpwire.ErrElicitationInvalidURL):
		return "invalid_elicitation_url"
	case errors.Is(err, mcpwire.ErrElicitationSensitiveFieldRefused):
		return "sensitive_field_refused"
	case errors.Is(err, mcpwire.ErrElicitationUnsupportedRequestMethod):
		return "unsupported_request_method"
	case errors.Is(err, mcpwire.ErrElicitationMutatingToolRefused):
		return "mutating_tool_refused"
	case errors.Is(err, mcpwire.ErrElicitationRoundsExceeded), errors.Is(err, repository.ErrMCPElicitationRoundsExceeded):
		return "rounds_exceeded"
	case errors.Is(err, repository.ErrMCPElicitationDuplicateKey):
		return "duplicate_input_key"
	case errors.Is(err, repository.ErrMCPElicitationCustodyRevoked):
		return "destination_or_credential_drift"
	case errors.Is(err, repository.ErrMCPElicitationExpired):
		return "elicitation_expired"
	default:
		return "invalid_elicitation_schema"
	}
}

func declinedActionVerb(action string) string {
	if action == mcpwire.ElicitationActionCancel {
		return "cancelled"
	}
	return "declined"
}

// executeInlineMRTR drives an MCP 2026-07-28 Multi Round-Trip Request
// (`resultType: "input_required"`) loop for a safe, attended registered tool
// call. The server's credential lock MUST already be released before calling
// this function so credential rotation or server deletion is never blocked
// while awaiting the user's form submission.
func (s *Server) executeInlineMRTR(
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
	resolvedAuth resolvedServerAuth,
	peer *mcpClient,
	initial mcpwire.InputRequiredPayload,
) (map[string]any, error) {
	host := endpointHostFor(initialURL)
	if !s.elicitationAllowedFor(server, expectedPolicy, unattended, sessionKind, isChannelOrExternal) {
		s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, 0, "elicitation_not_allowed")
		if expectedPolicy != "safe" {
			return nil, mcpwire.ErrElicitationMutatingToolRefused
		}
		return nil, mcpwire.ErrUnexpectedInputRequired
	}

	priorRounds, err := s.repo.CountMCPElicitationsForCall(ctx, input.RunID, input.ToolCallID, "")
	if err != nil {
		return nil, err
	}

	payload := initial
	for round := priorRounds + 1; ; round++ {
		if round > mcpwire.MaxElicitationRounds {
			s.auditElicitationRefusal(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, round, "rounds_exceeded")
			return nil, mcpwire.ErrElicitationRoundsExceeded
		}

		if payload.HasRequestState && payload.RequestState != "" {
			peer.addSecret(payload.RequestState)
		}

		elicitMeta, metaErr := s.validateAndEnrichElicitationRequests(ctx, payload.Requests, peer)
		if metaErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			s.auditElicitationRefusalWithMode(ctx, input.RunID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, round, elicitationRefusalReason(metaErr), payload.Requests[0].EffectiveMode(), "")
			return nil, metaErr
		}

		elicitID, decision, err := s.awaitInlineElicitation(
			ctx,
			server,
			input,
			repository.MCPElicitationModeInlineMRTR,
			round,
			initialCredGen,
			initialURL,
			payload.Requests,
			elicitMeta,
			payload.RequestState,
			payload.HasRequestState,
			time.Time{},
		)
		if err != nil {
			return nil, err
		}

		// Re-acquire credential read lock and re-verify destination binding,
		// credential generation, safe policy, remote egress, and run liveness
		// BEFORE transmitting user answers on the continuation request.
		lock.RLock()
		if err := s.verifyTaskPollCustodyLocked(ctx, server, input, "safe", false, initialCredGen, initialURL); err != nil {
			lock.RUnlock()
			s.markInlineDeliveryFailed(ctx, elicitID, "Authorization, policy, endpoint, or credentials changed before continuation was sent.")
			s.auditElicitationRefusalWithMode(ctx, elicitID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, round, "destination_or_credential_drift", elicitMeta.mode, elicitMeta.targetHost)
			return nil, repository.ErrMCPElicitationCustodyRevoked
		}

		var wireResponses map[string]any
		if decision.action == mcpwire.ElicitationActionAccept {
			wireResponses = mcpwire.BuildAcceptInputResponses(payload.Requests, decision.normalizedAnswers)
		} else {
			wireResponses = mcpwire.BuildDeclineInputResponses(payload.Requests, decision.action)
		}

		callCtx, cancelCall := s.exchangeContext(ctx)
		nextOutcome, callErr := peer.callToolContinuationOutcome(
			callCtx,
			input.ToolName,
			input.Args,
			wireResponses,
			payload.RequestState,
			payload.HasRequestState,
		)
		cancelCall()
		lock.RUnlock()

		if callErr != nil {
			s.markInlineDeliveryFailed(ctx, elicitID, "Continuation request to MCP server failed.")
			if isTypedElicitationRefusal(callErr) {
				s.auditElicitationRefusal(ctx, elicitID, "", input.RunID, "", server.ID, server.Name, input.ToolName, host, round+1, elicitationRefusalReason(callErr))
			}
			if resolvedAuth.oauthUsed {
				var httpErr *mcpwire.PeerHTTPError
				if errors.As(callErr, &httpErr) && httpErr.StatusCode == http.StatusUnauthorized {
					clearCtx, clearCancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
					_ = s.repo.ClearMCPServerOAuthAccessToken(clearCtx, server.ID, resolvedAuth.oauthUpdatedAt)
					clearCancel()
				}
			}
			_ = s.repo.SetMCPServerStatus(ctx, server.ID, "down", boundedStatusMessage(callErr.Error()))
			return nil, callErr
		}

		if nextOutcome.task != nil {
			if receipt, handled, deferErr := s.tryDeferTask(
				ctx, lock, server, input, expectedPolicy, unattended, sessionKind, isChannelOrExternal, initialCredGen, initialURL, peer, *nextOutcome.task,
			); handled {
				if deferErr != nil {
					return nil, deferErr
				}
				return receipt, nil
			}
			return s.executeInlineTask(
				ctx, lock, server, input, expectedPolicy, unattended, sessionKind, isChannelOrExternal, initialCredGen, initialURL, peer, *nextOutcome.task,
			)
		}
		if nextOutcome.inputRequired != nil {
			if decision.action != mcpwire.ElicitationActionAccept {
				// User explicitly declined/cancelled; do not re-prompt forever.
				return nil, fmt.Errorf("MCP elicitation was %s by the user", declinedActionVerb(decision.action))
			}
			payload = *nextOutcome.inputRequired
			continue
		}
		return nextOutcome.result, nil
	}
}

func (s *Server) markInlineDeliveryFailed(ctx context.Context, elicitID, note string) {
	if elicitID == "" {
		return
	}
	failCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
	defer cancel()
	if failed, err := s.repo.MarkMCPElicitationDeliveryFailed(failCtx, elicitID, note, false, s.currentTime()); err == nil {
		s.publishRepoEvents(failed.Events)
	}
}

// awaitInlineElicitation persists one pending inline_mrtr or inline_task
// elicitation, publishes mcp.elicitation.requested, and blocks until the owner
// submits/declines via the public RPC, custody is revoked, the wait TTL
// expires, or ctx ends.
func (s *Server) awaitInlineElicitation(
	ctx context.Context,
	server repository.MCPServerRecord,
	input CallInput,
	mode string,
	round int,
	initialCredGen [32]byte,
	initialURL string,
	requests []mcpwire.ElicitationFormRequest,
	elicitMeta validatedElicitationMeta,
	requestState string,
	hasRequestState bool,
	hardDeadline time.Time,
) (string, elicitationDecision, error) {
	elicitID := ids.New("mcpelicit")
	var sealedState []byte
	if hasRequestState && requestState != "" {
		var err error
		sealedState, err = s.sealer.Seal([]byte(requestState), elicitationStateAAD(elicitID, server.ID, input.RunID))
		if err != nil {
			return "", elicitationDecision{}, errors.New("seal MCP elicitation requestState failed")
		}
	}
	var sealedTargetURL []byte
	if elicitMeta.mode == mcpwire.ElicitationModeURL {
		var err error
		sealedTargetURL, err = s.sealer.Seal([]byte(elicitMeta.targetURL), elicitationURLAAD(elicitID, server.ID, input.RunID))
		if err != nil {
			return "", elicitationDecision{}, errors.New("seal MCP elicitation target URL failed")
		}
	}

	nowTime := s.currentTime().UTC()
	expiresAt := nowTime.Add(s.effectiveElicitationWaitTTL())
	if !hardDeadline.IsZero() && hardDeadline.Before(expiresAt) {
		expiresAt = hardDeadline.UTC()
	}
	if ctxDeadline, ok := ctx.Deadline(); ok {
		effectiveCtxDeadline := ctxDeadline.UTC()
		if effectiveCtxDeadline.Sub(nowTime) > 2*inlineContinuationHeadroom {
			effectiveCtxDeadline = effectiveCtxDeadline.Add(-inlineContinuationHeadroom)
		}
		if effectiveCtxDeadline.Before(expiresAt) {
			expiresAt = effectiveCtxDeadline
		}
	}
	if !expiresAt.After(nowTime) {
		return "", elicitationDecision{}, repository.ErrMCPElicitationExpired
	}

	waiter := s.registerElicitationWaiter(elicitID)
	defer s.unregisterElicitationWaiter(elicitID)

	created, err := s.repo.CreateMCPElicitation(ctx, repository.CreateMCPElicitationInput{
		ElicitationID:         elicitID,
		RunID:                 input.RunID,
		ToolCallID:            input.ToolCallID,
		DispatchAttemptID:     input.AssignmentAttemptID,
		Mode:                  mode,
		ElicitationMode:       elicitMeta.mode,
		TargetHost:            elicitMeta.targetHost,
		ExternalElicitationID: elicitMeta.externalElicitationID,
		RoundNumber:           round,
		MCPServerID:           server.ID,
		ServerName:            server.Name,
		ToolName:              input.ToolName,
		PinnedEndpoint:        initialURL,
		PinnedEndpointHost:    endpointHostFor(initialURL),
		CredentialGeneration:  initialCredGen,
		Requests:              requests,
		SealedRequestState:    sealedState,
		SealedTargetURL:       sealedTargetURL,
		HasRequestState:       hasRequestState,
		ExpiresAt:             expiresAt,
		Now:                   nowTime,
	})
	if err != nil {
		return "", elicitationDecision{}, err
	}

	s.publishRepoEvents(created.Events)
	s.auditElicitationRequested(ctx, created.Elicitation, requests)

	waitDuration := expiresAt.Sub(nowTime)
	timer := time.NewTimer(waitDuration)
	defer timer.Stop()

	consumeDecision := func(d elicitationDecision) (string, elicitationDecision, error) {
		if d.err != nil {
			return elicitID, elicitationDecision{}, d.err
		}
		return elicitID, d, nil
	}

	select {
	case decision := <-waiter:
		return consumeDecision(decision)
	case <-timer.C:
		resolveCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
		defer cancel()
		res, rErr := s.repo.ResolveMCPElicitation(resolveCtx, repository.ResolveMCPElicitationInput{
			ElicitationID:  elicitID,
			Status:         repository.MCPElicitationStatusExpired,
			ResolutionNote: "Elicitation expired before a response was submitted.",
			Now:            s.currentTime(),
		})
		if rErr == nil {
			s.publishRepoEvents(res.Events)
			return elicitID, elicitationDecision{}, repository.ErrMCPElicitationExpired
		}
		if errors.Is(rErr, repository.ErrMCPElicitationNotPending) {
			// A concurrent submit/decline won the SQLite CAS race right at the
			// timer boundary; drain it cleanly instead of silently dropping it.
			grace := time.NewTimer(inlineRaceDrainGrace)
			defer grace.Stop()
			select {
			case decision := <-waiter:
				if ctx.Err() == nil {
					return consumeDecision(decision)
				}
				if decision.err == nil {
					s.markInlineDeliveryFailed(ctx, elicitID, "Inline tool call ended before form answers could be sent.")
				}
				return elicitID, elicitationDecision{}, ctx.Err()
			case <-grace.C:
				s.markInlineDeliveryFailed(ctx, elicitID, "Inline elicitation expired before decision arrived.")
			}
		}
		return elicitID, elicitationDecision{}, repository.ErrMCPElicitationExpired
	case <-ctx.Done():
		resolveCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
		defer cancel()
		nextStatus := repository.MCPElicitationStatusCancelled
		note := "Elicitation was cancelled because the tool call ended."
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			nextStatus = repository.MCPElicitationStatusExpired
			note = "Elicitation timed out before a response was submitted."
		}
		res, rErr := s.repo.ResolveMCPElicitation(resolveCtx, repository.ResolveMCPElicitationInput{
			ElicitationID:  elicitID,
			Status:         nextStatus,
			ResolutionNote: note,
			Now:            s.currentTime(),
		})
		if rErr == nil {
			s.publishRepoEvents(res.Events)
		} else if errors.Is(rErr, repository.ErrMCPElicitationNotPending) {
			// A submission raced with ctx cancellation: mark delivery failed so
			// the user/DB never see a false 'submitted' receipt.
			s.markInlineDeliveryFailed(ctx, elicitID, "Inline tool call ended before form answers could be sent.")
		}
		return elicitID, elicitationDecision{}, ctx.Err()
	}
}

// handleDeferredTaskInputRequired handles a tasks/get status="input_required"
// response for a deferred MCPP-005 remote MCP operation. It enforces safe-only
// policy, deduplicates inputRequests keys against mcp_elicitation_seen_keys,
// enforces MaxElicitationRounds, refuses URL-mode and sensitive fields
// fail-closed, and persists a durable pending elicitation for the user.
func (s *Server) handleDeferredTaskInputRequired(
	ctx context.Context,
	pollerID string,
	op repository.MCPDeferredOperation,
	nextState mcpwire.TaskState,
	confirmingCancel bool,
	deadline time.Time,
	nowTime time.Time,
	peer *mcpClient,
) {
	if confirmingCancel || op.Status == repository.MCPDeferredStatusCancelRequested {
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:          op.ID,
			PollerID:             pollerID,
			Status:               repository.MCPDeferredStatusFailed,
			CancelState:          repository.MCPDeferredCancelUncertain,
			CancelReceiptSummary: "Cancellation was requested, and the remote server requested interactive input.",
			StatusMessage:        nextState.StatusMessage,
			ErrorCode:            "unsupported_input_required",
			Now:                  nowTime,
		})
		return
	}

	if !s.elicitationEnabled || op.ExpectedPolicy != "safe" || !op.AllowsMethod(mcpwire.MethodTasksUpdate) {
		reason := "unsupported_input_required"
		if s.elicitationEnabled && op.ExpectedPolicy != "safe" {
			reason = "mutating_tool_refused"
		}
		s.auditElicitationRefusal(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, 0, reason)
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:   op.ID,
			PollerID:      pollerID,
			Status:        repository.MCPDeferredStatusFailed,
			StatusMessage: nextState.StatusMessage,
			ErrorCode:     reason,
			Now:           nowTime,
		})
		return
	}

	if len(nextState.InputRequests) == 0 {
		s.auditElicitationRefusal(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, 0, "invalid_elicitation_schema")
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:   op.ID,
			PollerID:      pollerID,
			Status:        repository.MCPDeferredStatusFailed,
			StatusMessage: nextState.StatusMessage,
			ErrorCode:     "invalid_elicitation_schema",
			Now:           nowTime,
		})
		return
	}

	// If a pending elicitation already exists for this operation, expire it
	// when overdue; otherwise release the lease and keep waiting for the user.
	if existing, hasPending, err := s.repo.PendingMCPElicitationForOperation(ctx, op.ID); err == nil && hasPending {
		if nowTime.UnixNano() >= existing.ExpiresAtNS {
			if res, rErr := s.repo.ResolveMCPElicitation(ctx, repository.ResolveMCPElicitationInput{
				ElicitationID:  existing.ID,
				Status:         repository.MCPElicitationStatusExpired,
				ResolutionNote: "Elicitation expired before a response was submitted.",
				Now:            nowTime,
			}); rErr == nil {
				s.publishRepoEvents(res.Events)
			}
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID: op.ID,
				PollerID:    pollerID,
				Status:      repository.MCPDeferredStatusFailed,
				ErrorCode:   "elicitation_expired",
				Now:         nowTime,
			})
			return
		}
		_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		return
	}

	seenKeys, err := s.repo.SeenKeysWithStatusForMCPDeferredOperation(ctx, op.ID)
	if err != nil {
		_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		return
	}
	unseen := make(map[string]any, len(nextState.InputRequests))
	anyExpiredKey := false
	for key, val := range nextState.InputRequests {
		if ownerStatus, alreadySeen := seenKeys[key]; alreadySeen {
			if ownerStatus == repository.MCPElicitationStatusExpired {
				anyExpiredKey = true
			}
			continue
		}
		unseen[key] = val
	}
	if len(unseen) == 0 {
		// If the maintenance sweep (or an expired submit check) already marked
		// the owning elicitation expired, finalize the operation promptly
		// instead of rescheduling until the operation deadline.
		if anyExpiredKey {
			s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
				OperationID: op.ID,
				PollerID:    pollerID,
				Status:      repository.MCPDeferredStatusFailed,
				ErrorCode:   "elicitation_expired",
				Now:         nowTime,
			})
			return
		}
		// Eventually-consistent peer still reporting already-answered keys
		// right after tasks/update ACK: deduplicate and poll again at paced
		// interval without re-prompting the user.
		delay := mcpwire.NextTaskPollDelay(nextState.PollIntervalMs)
		nextPoll := nowTime.Add(delay)
		if nextPoll.After(deadline) {
			s.handleDeferredDeadlineExceeded(ctx, pollerID, op, nowTime)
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
		return
	}

	parsed, parseErr := mcpwire.ParseInputRequiredRequestsWithOptions(unseen, peer.redactString, mcpwire.ElicitationParseOptions{
		AllowURLMode: s.elicitationEnabled && s.urlElicitationEnabled,
	})
	if parseErr != nil {
		reason := elicitationRefusalReason(parseErr)
		s.auditElicitationRefusal(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, 0, reason)
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:   op.ID,
			PollerID:      pollerID,
			Status:        repository.MCPDeferredStatusFailed,
			StatusMessage: peer.redactString(nextState.StatusMessage),
			ErrorCode:     reason,
			Now:           nowTime,
		})
		return
	}
	elicitMeta, metaErr := s.validateAndEnrichElicitationRequests(ctx, parsed, peer)
	if metaErr != nil {
		if ctx.Err() != nil {
			relCtx, relCancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
			_ = s.repo.ReleaseMCPDeferredOperationLease(relCtx, op.ID, pollerID)
			relCancel()
			return
		}
		if errors.Is(metaErr, errElicitationURLResolutionTransient) && op.TransientErrorCount < maxDeferredTransientPollErrors {
			nextErrors := op.TransientErrorCount + 1
			delay := deferredRetryDelay(op.PollIntervalMS, nextErrors, nil)
			nextPoll := nowTime.Add(delay)
			if nextPoll.After(deadline) {
				s.handleDeferredDeadlineExceeded(ctx, pollerID, op, nowTime)
				return
			}
			res, resErr := s.repo.RescheduleMCPDeferredOperationPoll(ctx, repository.RescheduleMCPDeferredPollInput{
				OperationID:         op.ID,
				PollerID:            pollerID,
				Status:              repository.MCPDeferredStatusWorking,
				StatusMessage:       peer.redactString(nextState.StatusMessage),
				PollIntervalMS:      delay.Milliseconds(),
				TransientErrorCount: nextErrors,
				NextPollAt:          nextPoll,
				DeadlineAt:          deadline,
				Now:                 nowTime,
			})
			if resErr == nil {
				s.publishRepoEvents(res.Events)
			}
			return
		}
		reason := elicitationRefusalReason(metaErr)
		s.auditElicitationRefusalWithMode(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, 0, reason, parsed[0].EffectiveMode(), "")
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID:   op.ID,
			PollerID:      pollerID,
			Status:        repository.MCPDeferredStatusFailed,
			StatusMessage: peer.redactString(nextState.StatusMessage),
			ErrorCode:     reason,
			Now:           nowTime,
		})
		return
	}

	priorRounds, err := s.repo.CountMCPElicitationsForCall(ctx, op.ParentRunID, op.ParentToolCallID, op.ID)
	if err != nil {
		_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
		return
	}
	if priorRounds >= mcpwire.MaxElicitationRounds {
		s.auditElicitationRefusalWithMode(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, priorRounds+1, "rounds_exceeded", elicitMeta.mode, elicitMeta.targetHost)
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusFailed,
			ErrorCode:   "elicitation_rounds_exceeded",
			Now:         nowTime,
		})
		return
	}

	decodedCred, err := hex.DecodeString(op.CredentialGeneration)
	if err != nil || len(decodedCred) != 32 {
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    pollerID,
			Status:      repository.MCPDeferredStatusUnknownOutcome,
			ErrorCode:   "authorization_revoked",
			Now:         nowTime,
		})
		return
	}
	var credGen [32]byte
	copy(credGen[:], decodedCred)

	expiresAt := nowTime.Add(s.effectiveElicitationWaitTTL())
	if deadline.Before(expiresAt) {
		expiresAt = deadline
	}

	elicitID := ids.New("mcpelicit")
	var sealedTargetURL []byte
	if elicitMeta.mode == mcpwire.ElicitationModeURL {
		var sealErr error
		sealedTargetURL, sealErr = s.sealer.Seal([]byte(elicitMeta.targetURL), elicitationURLAAD(elicitID, op.MCPServerID, op.ParentRunID))
		if sealErr != nil {
			_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
			log.Printf("seal deferred MCP elicitation target URL for %s failed: %v", op.ID, sealErr)
			return
		}
	}
	created, err := s.repo.CreateMCPElicitation(ctx, repository.CreateMCPElicitationInput{
		ElicitationID:         elicitID,
		RunID:                 op.ParentRunID,
		ToolCallID:            op.ParentToolCallID,
		DispatchAttemptID:     op.DispatchAttemptID,
		OperationID:           op.ID,
		Mode:                  repository.MCPElicitationModeDeferredTask,
		ElicitationMode:       elicitMeta.mode,
		TargetHost:            elicitMeta.targetHost,
		ExternalElicitationID: elicitMeta.externalElicitationID,
		RoundNumber:           priorRounds + 1,
		MCPServerID:           op.MCPServerID,
		ServerName:            op.ServerName,
		ToolName:              op.ToolName,
		PinnedEndpoint:        op.PinnedEndpoint,
		PinnedEndpointHost:    op.PinnedEndpointHost,
		CredentialGeneration:  credGen,
		Requests:              parsed,
		SealedTargetURL:       sealedTargetURL,
		ExpiresAt:             expiresAt,
		Now:                   nowTime,
	})
	_ = s.repo.ReleaseMCPDeferredOperationLease(ctx, op.ID, pollerID)
	if err != nil {
		if !isTypedElicitationRefusal(err) {
			// Transient repository/SQLite error: lease is released so the next
			// poll retries instead of failing with a false schema error.
			log.Printf("create deferred MCP elicitation for %s failed: %v", op.ID, err)
			return
		}
		reason := elicitationRefusalReason(err)
		s.auditElicitationRefusal(ctx, op.ID, op.SessionID, op.ParentRunID, op.ID, op.MCPServerID, op.ServerName, op.ToolName, op.PinnedEndpointHost, priorRounds+1, reason)
		s.finalizeAndPublish(ctx, repository.FinalizeMCPDeferredOperationInput{
			OperationID: op.ID,
			PollerID:    "",
			Status:      repository.MCPDeferredStatusFailed,
			ErrorCode:   reason,
			Now:         nowTime,
		})
		return
	}

	s.publishRepoEvents(created.Events)
	s.auditElicitationRequested(ctx, created.Elicitation, parsed)
}

// --- Public gRPC handlers (MCPP-007) ---
// These are exposed ONLY on PublicServer (never InternalServer / runtime), so
// a model can never submit or decline an elicitation prompt.

func (s *Server) ListPendingElicitations(ctx context.Context, req *turingv1.ListPendingElicitationsRequest) (*turingv1.ListPendingElicitationsResponse, error) {
	sessionID := ""
	if req != nil {
		sessionID = req.GetSessionId()
	}
	records, err := s.repo.ListPendingMCPElicitations(ctx, sessionID, s.currentTime())
	if errors.Is(err, repository.ErrSessionNotFound) {
		return nil, status.Error(codes.NotFound, "session not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "list pending MCP elicitations failed")
	}
	out := make([]*turingv1.McpElicitationRequest, 0, len(records))
	includeTargetURL := callerMayReadElicitationTargetURL(ctx)
	for _, rec := range records {
		out = append(out, s.elicitationProto(rec, includeTargetURL))
	}
	return &turingv1.ListPendingElicitationsResponse{Elicitations: out}, nil
}

func (s *Server) GetElicitation(ctx context.Context, req *turingv1.GetElicitationRequest) (*turingv1.McpElicitationRequest, error) {
	if req == nil || req.GetElicitationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "elicitation_id is required")
	}
	rec, err := s.repo.GetMCPElicitation(ctx, req.GetElicitationId())
	if errors.Is(err, repository.ErrMCPElicitationNotFound) {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "get MCP elicitation failed")
	}
	return s.elicitationProto(rec, callerMayReadElicitationTargetURL(ctx)), nil
}

func (s *Server) SubmitElicitationResponse(ctx context.Context, req *turingv1.SubmitElicitationResponseRequest) (*turingv1.SubmitElicitationResponseResponse, error) {
	if req == nil || req.GetElicitationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "elicitation_id is required")
	}
	if !req.GetEgressAcknowledged() {
		return nil, status.Error(codes.FailedPrecondition, "destination egress disclosure must be acknowledged before submitting form answers")
	}

	rawAnswers := make(map[string]map[string]any, len(req.GetAnswers()))
	for _, item := range req.GetAnswers() {
		key := item.GetRequestKey()
		if key == "" {
			return nil, status.Error(codes.InvalidArgument, "answer request_key is required")
		}
		if _, dup := rawAnswers[key]; dup {
			return nil, status.Error(codes.InvalidArgument, "duplicate answer request_key")
		}
		content := map[string]any{}
		if item.GetContent() != nil {
			content = item.GetContent().AsMap()
		}
		rawAnswers[key] = content
	}

	// Look up server ID so we can hold the server's credential read lock
	// across custody verification and (for deferred tasks) tasks/update.
	recPreview, err := s.repo.GetMCPElicitation(ctx, req.GetElicitationId())
	if errors.Is(err, repository.ErrMCPElicitationNotFound) {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "read MCP elicitation failed")
	}

	lock := s.credentialLock(recPreview.MCPServerID)
	lock.RLock()
	lockHeld := true
	defer func() {
		if lockHeld {
			lock.RUnlock()
		}
	}()

	nowTime := s.currentTime().UTC()
	check, err := s.repo.VerifyMCPElicitationCustody(ctx, req.GetElicitationId(), nowTime)
	if errors.Is(err, repository.ErrMCPElicitationNotFound) {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "verify MCP elicitation custody failed")
	}
	if check.SessionDeleting {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if !check.Authorized {
		lockHeld = false
		lock.RUnlock()
		return nil, s.rejectUnauthorizedElicitation(ctx, check, nowTime)
	}

	isURLMode := check.Elicitation.EffectiveElicitationMode() == mcpwire.ElicitationModeURL
	var (
		normalizedAnswers map[string]map[string]any
		answerBytes       int
		resolutionNote    string
	)
	if isURLMode {
		if !s.elicitationEnabled || !s.urlElicitationEnabled {
			return nil, status.Error(codes.FailedPrecondition, "MCP URL-mode elicitation is disabled")
		}
		if !req.GetUrlCompleted() {
			return nil, status.Error(codes.FailedPrecondition, "URL-mode elicitation completion must be explicitly confirmed before continuing")
		}
		for _, content := range rawAnswers {
			if len(content) > 0 {
				return nil, status.Error(codes.InvalidArgument, "URL-mode elicitation does not accept form answers")
			}
		}
		resolutionNote = "Confirmed completed externally by owner after destination host acknowledgment."
	} else {
		if req.GetUrlCompleted() {
			return nil, status.Error(codes.InvalidArgument, "url_completed is only valid for URL-mode elicitations")
		}
		normalizedAnswers, answerBytes, err = mcpwire.ValidateElicitationResponses(check.Elicitation.Requests, rawAnswers)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		resolutionNote = "Submitted by owner after destination disclosure acknowledgment."
	}

	// Persist send intent atomically BEFORE transmitting answers so concurrent
	// submissions can never dispatch duplicate continuations or tasks/update.
	resolved, err := s.repo.ResolveMCPElicitation(ctx, repository.ResolveMCPElicitationInput{
		ElicitationID:    check.Elicitation.ID,
		Status:           repository.MCPElicitationStatusSubmitted,
		ResolutionAction: mcpwire.ElicitationActionAccept,
		ResolutionNote:   resolutionNote,
		Now:              nowTime,
	})
	if errors.Is(err, repository.ErrMCPElicitationNotPending) {
		return nil, status.Error(codes.FailedPrecondition, "MCP elicitation request is no longer pending")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "record MCP elicitation submission failed")
	}

	// Record redacted audit event — NEVER store raw user form values or raw URLs/query params!
	if isURLMode {
		auditPayload := map[string]any{
			"elicitation_id":      check.Elicitation.ID,
			"session_id":          check.Elicitation.SessionID,
			"run_id":              check.Elicitation.RunID,
			"server_id":           check.Elicitation.MCPServerID,
			"server_name":         check.Elicitation.ServerName,
			"tool_name":           check.Elicitation.ToolName,
			"endpoint_host":       check.Elicitation.PinnedEndpointHost,
			"url_host":            check.Elicitation.TargetHost,
			"mode":                mcpwire.ElicitationModeURL,
			"round_number":        check.Elicitation.RoundNumber,
			"action":              mcpwire.ElicitationActionAccept,
			"outcome":             "submitted",
			"egress_acknowledged": true,
		}
		if check.Elicitation.OperationID != "" {
			auditPayload["operation_id"] = check.Elicitation.OperationID
		}
		s.recordElicitationAudit(ctx, "client", "mcp.elicitation.submitted", check.Elicitation.ID, auditPayload)
	} else {
		answeredFieldNames := collectAnsweredFieldNames(normalizedAnswers)
		s.recordElicitationAudit(ctx, "client", "mcp.elicitation.submitted", check.Elicitation.ID, map[string]any{
			"elicitation_id":       check.Elicitation.ID,
			"session_id":           check.Elicitation.SessionID,
			"run_id":               check.Elicitation.RunID,
			"operation_id":         check.Elicitation.OperationID,
			"server_id":            check.Elicitation.MCPServerID,
			"server_name":          check.Elicitation.ServerName,
			"tool_name":            check.Elicitation.ToolName,
			"endpoint_host":        check.Elicitation.PinnedEndpointHost,
			"mode":                 check.Elicitation.Mode,
			"round_number":         check.Elicitation.RoundNumber,
			"action":               mcpwire.ElicitationActionAccept,
			"egress_acknowledged":  true,
			"answered_keys":        check.Elicitation.InputKeys,
			"answered_field_names": answeredFieldNames,
			"answer_bytes":         answerBytes,
		})
	}
	s.publishRepoEvents(resolved.Events)

	if check.Elicitation.Mode == repository.MCPElicitationModeDeferredTask {
		wireResponses := mcpwire.BuildAcceptInputResponses(check.Elicitation.Requests, normalizedAnswers)
		terminalized, deliveryErr := s.sendDeferredTaskUpdateLocked(ctx, check, wireResponses)
		lockHeld = false
		lock.RUnlock()
		if deliveryErr != nil {
			log.Printf("deliver MCP elicitation %s to deferred op %s failed: %v", check.Elicitation.ID, check.Operation.ID, deliveryErr)
			failCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
			failed, _ := s.repo.MarkMCPElicitationDeliveryFailed(failCtx, check.Elicitation.ID, "Remote tasks/update failed.", !terminalized, s.currentTime())
			cancel()
			s.publishRepoEvents(failed.Events)
			s.kickDeferredPoller()
			return nil, status.Error(codes.Unavailable, "could not deliver elicitation confirmation to the remote MCP server")
		}
		s.kickDeferredPoller()
		return &turingv1.SubmitElicitationResponseResponse{
			Elicitation: s.elicitationProto(resolved.Elicitation, false),
		}, nil
	}

	lockHeld = false
	lock.RUnlock()
	if !s.deliverElicitationDecision(check.Elicitation.ID, elicitationDecision{
		action:            mcpwire.ElicitationActionAccept,
		normalizedAnswers: normalizedAnswers,
	}) {
		failCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
		failed, _ := s.repo.MarkMCPElicitationDeliveryFailed(failCtx, check.Elicitation.ID, "Inline tool call ended before elicitation confirmation was delivered.", false, s.currentTime())
		cancel()
		s.publishRepoEvents(failed.Events)
		return nil, status.Error(codes.FailedPrecondition, "inline MCP tool call is no longer waiting for this elicitation")
	}
	return &turingv1.SubmitElicitationResponseResponse{
		Elicitation: s.elicitationProto(resolved.Elicitation, false),
	}, nil
}

func (s *Server) DeclineElicitation(ctx context.Context, req *turingv1.DeclineElicitationRequest) (*turingv1.DeclineElicitationResponse, error) {
	if req == nil || req.GetElicitationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "elicitation_id is required")
	}
	action := req.GetAction()
	switch action {
	case "", mcpwire.ElicitationActionDecline:
		action = mcpwire.ElicitationActionDecline
	case mcpwire.ElicitationActionCancel:
	default:
		return nil, status.Error(codes.InvalidArgument, "action must be \"decline\" or \"cancel\"")
	}

	recPreview, err := s.repo.GetMCPElicitation(ctx, req.GetElicitationId())
	if errors.Is(err, repository.ErrMCPElicitationNotFound) {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "read MCP elicitation failed")
	}

	lock := s.credentialLock(recPreview.MCPServerID)
	lock.RLock()
	lockHeld := true
	defer func() {
		if lockHeld {
			lock.RUnlock()
		}
	}()

	nowTime := s.currentTime().UTC()
	check, err := s.repo.VerifyMCPElicitationCustody(ctx, req.GetElicitationId(), nowTime)
	if errors.Is(err, repository.ErrMCPElicitationNotFound) {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "verify MCP elicitation custody failed")
	}
	if check.SessionDeleting {
		return nil, status.Error(codes.NotFound, "MCP elicitation request not found")
	}
	if check.Elicitation.Status != repository.MCPElicitationStatusPending {
		return nil, status.Error(codes.FailedPrecondition, "MCP elicitation request is no longer pending")
	}

	isURLMode := check.Elicitation.EffectiveElicitationMode() == mcpwire.ElicitationModeURL
	declineNote := "Declined by owner; no form data was sent."
	if isURLMode {
		declineNote = "Declined by owner; external URL step was not confirmed."
	}
	resolved, err := s.repo.ResolveMCPElicitation(ctx, repository.ResolveMCPElicitationInput{
		ElicitationID:    check.Elicitation.ID,
		Status:           repository.MCPElicitationStatusDeclined,
		ResolutionAction: action,
		ResolutionNote:   declineNote,
		Now:              nowTime,
	})
	if errors.Is(err, repository.ErrMCPElicitationNotPending) {
		return nil, status.Error(codes.FailedPrecondition, "MCP elicitation request is no longer pending")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "record MCP elicitation decline failed")
	}

	if isURLMode {
		auditPayload := map[string]any{
			"elicitation_id": check.Elicitation.ID,
			"session_id":     check.Elicitation.SessionID,
			"run_id":         check.Elicitation.RunID,
			"server_id":      check.Elicitation.MCPServerID,
			"server_name":    check.Elicitation.ServerName,
			"tool_name":      check.Elicitation.ToolName,
			"endpoint_host":  check.Elicitation.PinnedEndpointHost,
			"url_host":       check.Elicitation.TargetHost,
			"mode":           mcpwire.ElicitationModeURL,
			"round_number":   check.Elicitation.RoundNumber,
			"action":         action,
			"outcome":        declinedActionVerb(action),
		}
		if check.Elicitation.OperationID != "" {
			auditPayload["operation_id"] = check.Elicitation.OperationID
		}
		s.recordElicitationAudit(ctx, "client", "mcp.elicitation.declined", check.Elicitation.ID, auditPayload)
	} else {
		s.recordElicitationAudit(ctx, "client", "mcp.elicitation.declined", check.Elicitation.ID, map[string]any{
			"elicitation_id": check.Elicitation.ID,
			"session_id":     check.Elicitation.SessionID,
			"run_id":         check.Elicitation.RunID,
			"operation_id":   check.Elicitation.OperationID,
			"server_id":      check.Elicitation.MCPServerID,
			"server_name":    check.Elicitation.ServerName,
			"tool_name":      check.Elicitation.ToolName,
			"endpoint_host":  check.Elicitation.PinnedEndpointHost,
			"mode":           check.Elicitation.Mode,
			"round_number":   check.Elicitation.RoundNumber,
			"action":         action,
		})
	}
	s.publishRepoEvents(resolved.Events)

	if check.Elicitation.Mode == repository.MCPElicitationModeDeferredTask {
		// Only send action=decline to the peer if destination/credential
		// custody is still valid; if revoked/drifted, stop locally without
		// sending any traffic to the drifted endpoint.
		var deliveryErr error
		var terminalized bool
		if check.Authorized {
			terminalized, deliveryErr = s.sendDeferredTaskUpdateLocked(ctx, check, mcpwire.BuildDeclineInputResponses(check.Elicitation.Requests, action))
		}
		lockHeld = false
		lock.RUnlock()
		if deliveryErr != nil {
			log.Printf("deliver MCP elicitation decline %s to deferred op %s failed: %v", check.Elicitation.ID, check.Operation.ID, deliveryErr)
			failCtx, cancel := detachedBoundedContext(ctx, postCommitStatusTimeout)
			failed, _ := s.repo.MarkMCPElicitationDeliveryFailed(failCtx, check.Elicitation.ID, "Remote tasks/update for decline failed.", !terminalized, s.currentTime())
			cancel()
			s.publishRepoEvents(failed.Events)
			s.kickDeferredPoller()
			return nil, status.Error(codes.Unavailable, "could not deliver decline to the remote MCP server")
		}
		s.kickDeferredPoller()
		return &turingv1.DeclineElicitationResponse{
			Elicitation: s.elicitationProto(resolved.Elicitation, false),
		}, nil
	}

	lockHeld = false
	lock.RUnlock()
	_ = s.deliverElicitationDecision(check.Elicitation.ID, elicitationDecision{action: action})
	return &turingv1.DeclineElicitationResponse{
		Elicitation: s.elicitationProto(resolved.Elicitation, false),
	}, nil
}

func (s *Server) sendDeferredTaskUpdateLocked(
	ctx context.Context,
	check repository.MCPElicitationCustodyCheck,
	inputResponses map[string]any,
) (bool, error) {
	// Run on a detached bounded context so an RPC client disconnect mid-flight
	// never aborts delivery of already-committed send intent.
	detachedCtx, cancelAll := detachedBoundedContext(ctx, deferredUpdateTotalTimeout)
	defer cancelAll()

	taskID, err := s.unsealDeferredTaskID(check.Operation)
	if err != nil {
		return false, err
	}
	peer, resolvedAuth, err := s.buildDeferredPeerLocked(detachedCtx, check.Server, taskID, true, s.urlElicitationEnabled)
	if err != nil {
		return false, err
	}
	if check.Elicitation.EffectiveElicitationMode() == mcpwire.ElicitationModeURL &&
		len(check.Elicitation.SealedTargetURL) > 0 && s.sealer != nil {
		if rawURL, openErr := s.sealer.Open(
			check.Elicitation.SealedTargetURL,
			elicitationURLAAD(check.Elicitation.ID, check.Elicitation.MCPServerID, check.Elicitation.RunID),
		); openErr == nil {
			registerElicitationURLSecrets(peer, string(rawURL))
		}
	}

	var updateErr error
	for attempt := 1; attempt <= maxDeferredUpdateAttempts; attempt++ {
		attemptCtx, cancelAttempt := context.WithTimeout(detachedCtx, deferredUpdateAttemptTimeout)
		updateErr = peer.updateTaskModern(attemptCtx, taskID, inputResponses)
		cancelAttempt()
		if updateErr == nil {
			return false, nil
		}
		var httpErr *mcpwire.PeerHTTPError
		if resolvedAuth.oauthUsed && errors.As(updateErr, &httpErr) && httpErr.StatusCode == http.StatusUnauthorized {
			clearCtx, clearCancel := detachedBoundedContext(detachedCtx, postCommitStatusTimeout)
			_ = s.repo.ClearMCPServerOAuthAccessToken(clearCtx, check.Server.ID, resolvedAuth.oauthUpdatedAt)
			clearCancel()
		}
		var rpcErr mcpwire.JSONRPCError
		if (errors.As(updateErr, &rpcErr) && rpcErr.Code == -32602) ||
			(errors.As(updateErr, &httpErr) && (httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden)) {
			errCode := "task_expired_or_unknown"
			if httpErr != nil {
				errCode = "auth_refused"
			}
			s.finalizeAndPublish(detachedCtx, repository.FinalizeMCPDeferredOperationInput{
				OperationID: check.Operation.ID,
				Status:      repository.MCPDeferredStatusUnknownOutcome,
				ErrorCode:   errCode,
				Now:         s.currentTime(),
			})
			return true, updateErr
		}
		if attempt < maxDeferredUpdateAttempts && isRetryableTaskPollError(updateErr) {
			delay := deferredUpdateRetryDelay * time.Duration(attempt)
			if httpErr != nil && httpErr.RetryAfter > 0 && httpErr.RetryAfter <= 2*time.Second {
				delay = httpErr.RetryAfter
			}
			if sleepErr := s.sleepWithContext(detachedCtx, delay); sleepErr != nil {
				break
			}
			continue
		}
		break
	}
	return false, updateErr
}

func (s *Server) rejectUnauthorizedElicitation(
	ctx context.Context,
	check repository.MCPElicitationCustodyCheck,
	nowTime time.Time,
) error {
	if check.RevokeCode == "not_pending" {
		return status.Error(codes.FailedPrecondition, "MCP elicitation request is no longer pending")
	}
	if check.Expired {
		if res, err := s.repo.ResolveMCPElicitation(ctx, repository.ResolveMCPElicitationInput{
			ElicitationID:  check.Elicitation.ID,
			Status:         repository.MCPElicitationStatusExpired,
			ResolutionNote: "Elicitation expired before submission.",
			Now:            nowTime,
		}); err == nil {
			s.publishRepoEvents(res.Events)
		}
		s.deliverElicitationDecision(check.Elicitation.ID, elicitationDecision{err: repository.ErrMCPElicitationExpired})
		if check.Elicitation.Mode == repository.MCPElicitationModeDeferredTask {
			s.kickDeferredPoller()
		}
		return status.Error(codes.FailedPrecondition, "MCP elicitation request has expired")
	}
	s.auditElicitationRefusalWithMode(
		ctx,
		check.Elicitation.ID,
		check.Elicitation.SessionID,
		check.Elicitation.RunID,
		check.Elicitation.OperationID,
		check.Elicitation.MCPServerID,
		check.Elicitation.ServerName,
		check.Elicitation.ToolName,
		check.Elicitation.PinnedEndpointHost,
		check.Elicitation.RoundNumber,
		check.RevokeCode,
		check.Elicitation.EffectiveElicitationMode(),
		check.Elicitation.TargetHost,
	)
	if res, err := s.repo.ResolveMCPElicitation(ctx, repository.ResolveMCPElicitationInput{
		ElicitationID:  check.Elicitation.ID,
		Status:         repository.MCPElicitationStatusCancelled,
		ResolutionNote: "Authorization, policy, endpoint, or credentials changed; elicitation response was not sent.",
		Now:            nowTime,
	}); err == nil {
		s.publishRepoEvents(res.Events)
	}
	s.deliverElicitationDecision(check.Elicitation.ID, elicitationDecision{err: repository.ErrMCPElicitationCustodyRevoked})
	return status.Errorf(codes.FailedPrecondition, "MCP elicitation authorization or destination changed (%s); response was not sent", check.RevokeCode)
}

func collectAnsweredFieldNames(normalized map[string]map[string]any) []string {
	var names []string
	for reqKey, fields := range normalized {
		for fieldName := range fields {
			names = append(names, reqKey+"."+fieldName)
		}
	}
	sort.Strings(names)
	return names
}

func (s *Server) elicitationProto(rec repository.MCPElicitationRecord, includeTargetURL bool) *turingv1.McpElicitationRequest {
	prompts := make([]*turingv1.McpElicitationFormPrompt, 0, len(rec.Requests))
	for _, req := range rec.Requests {
		fields := make([]*turingv1.McpElicitationField, 0, len(req.Fields))
		for _, f := range req.Fields {
			pf := &turingv1.McpElicitationField{
				Name:        f.Name,
				Type:        elicitationFieldTypeProto(f),
				Title:       f.Title,
				Description: f.Description,
				Required:    f.Required,
				Format:      f.Format,
				MinLength:   f.MinLength,
				MaxLength:   f.MaxLength,
				Minimum:     f.Minimum,
				Maximum:     f.Maximum,
				MinItems:    f.MinItems,
				MaxItems:    f.MaxItems,
			}
			for _, opt := range f.EnumOptions {
				pf.EnumOptions = append(pf.EnumOptions, &turingv1.McpElicitationEnumOption{
					Value: opt.Value,
					Title: opt.Title,
				})
			}
			if f.Default != nil {
				if val, err := structpbValueForDefault(f.Default); err == nil {
					pf.DefaultValue = val
				}
			}
			fields = append(fields, pf)
		}
		prompts = append(prompts, &turingv1.McpElicitationFormPrompt{
			RequestKey: req.Key,
			Message:    req.Message,
			Fields:     fields,
		})
	}
	var targetURL string
	if includeTargetURL &&
		rec.EffectiveElicitationMode() == mcpwire.ElicitationModeURL &&
		rec.Status == repository.MCPElicitationStatusPending &&
		len(rec.SealedTargetURL) > 0 && s.sealer != nil {
		if raw, err := s.sealer.Open(rec.SealedTargetURL, elicitationURLAAD(rec.ID, rec.MCPServerID, rec.RunID)); err == nil {
			targetURL = string(raw)
		}
	}
	return &turingv1.McpElicitationRequest{
		ElicitationId:         rec.ID,
		SessionId:             rec.SessionID,
		RunId:                 rec.RunID,
		OperationId:           rec.OperationID,
		ServerId:              rec.MCPServerID,
		ServerName:            rec.ServerName,
		ToolName:              rec.ToolName,
		Endpoint:              rec.PinnedEndpoint,
		EndpointHost:          rec.PinnedEndpointHost,
		Mode:                  rec.Mode,
		RoundNumber:           int32(rec.RoundNumber),
		MaxRounds:             mcpwire.MaxElicitationRounds,
		Status:                elicitationStatusProto(rec.Status),
		ResolutionAction:      rec.ResolutionAction,
		ResolutionNote:        rec.ResolutionNote,
		DisclosureSummary:     rec.DisclosureSummary,
		Prompts:               prompts,
		CreatedAt:             rec.CreatedAt,
		UpdatedAt:             rec.UpdatedAt,
		ExpiresAt:             rec.ExpiresAt,
		ResolvedAt:            rec.ResolvedAt,
		ElicitationMode:       rec.EffectiveElicitationMode(),
		TargetUrl:             targetURL,
		TargetHost:            rec.TargetHost,
		ExternalElicitationId: rec.ExternalElicitationID,
	}
}

func structpbValueForDefault(raw any) (*structpb.Value, error) {
	// Normalize typed Go slices (e.g. []string) through JSON round-trip so
	// structpb.NewValue accepts them cleanly.
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(b, &generic); err != nil {
		return nil, err
	}
	return structpb.NewValue(generic)
}

func elicitationStatusProto(st string) turingv1.McpElicitationStatus {
	switch st {
	case repository.MCPElicitationStatusPending:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_PENDING
	case repository.MCPElicitationStatusSubmitted:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_SUBMITTED
	case repository.MCPElicitationStatusDeclined:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_DECLINED
	case repository.MCPElicitationStatusCancelled:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_CANCELLED
	case repository.MCPElicitationStatusExpired:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_EXPIRED
	case repository.MCPElicitationStatusFailed:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_FAILED
	default:
		return turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_UNSPECIFIED
	}
}

func elicitationFieldTypeProto(f mcpwire.ElicitationField) turingv1.McpElicitationFieldType {
	switch {
	case f.MultiSelect:
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_MULTI_ENUM
	case f.Type == "string" && len(f.EnumOptions) > 0:
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_ENUM
	case f.Type == "string":
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_STRING
	case f.Type == "number":
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_NUMBER
	case f.Type == "integer":
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_INTEGER
	case f.Type == "boolean":
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_BOOLEAN
	default:
		return turingv1.McpElicitationFieldType_MCP_ELICITATION_FIELD_TYPE_UNSPECIFIED
	}
}
