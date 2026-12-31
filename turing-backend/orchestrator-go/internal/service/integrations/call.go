package integrations

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func (s *Server) CallIntegrationTool(ctx context.Context, req *turingv1.CallIntegrationToolRequest) (*turingv1.CallIntegrationToolResponse, error) {
	if req == nil || req.GetRunId() == "" || req.GetToolName() == "" || req.GetArgs() == nil {
		return nil, status.Error(codes.InvalidArgument, "run_id, tool_name, and args are required")
	}
	tool, ok := lookupIntegrationTool(req.GetToolName())
	if !ok {
		return nil, status.Error(codes.NotFound, "integration tool not found")
	}
	args := req.GetArgs().AsMap()
	connectionID, err := requiredString(args, "connection_id")
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	expectedEndpoint, err := s.expectedEndpointForTool(ctx, tool.provider, req.GetToolName(), connectionID)
	if err != nil {
		return nil, err
	}
	if err := s.validateIntegrationDecisionForEndpoint(ctx, req.GetRunId(), expectedEndpoint, connectionID, req.GetToolName(), "not covered by the run egress decision"); err != nil {
		return nil, err
	}
	// A job that enforces its frozen set may use nothing outside it, even a
	// tool its egress decision covers.
	selection, err := s.repo.RunToolSelection(ctx, req.GetRunId())
	if err != nil {
		return nil, status.Error(codes.Internal, "read run tool selection failed")
	}
	if !selection.Allows("integrations/" + req.GetToolName()) {
		return nil, status.Error(codes.PermissionDenied, "integration tool is not selected for this run")
	}
	policy, found, err := s.repo.PseudoServerToolPolicy(ctx, "integrations", req.GetToolName())
	if err != nil {
		return nil, status.Error(codes.Internal, "read integration tool policy failed")
	}
	if !found || policy == "disabled" {
		return nil, status.Error(codes.FailedPrecondition, "integration tool is disabled or unregistered")
	}
	switch policy {
	case "safe":
	case "approval_required":
		if s.approvals == nil {
			return nil, status.Error(codes.FailedPrecondition, "caller-side approval enforcement is not configured")
		}
		if err := s.approvals.ConsumeApprovalForThirdParty(
			ctx,
			req.GetApprovalId(),
			req.GetRunId(),
			"integrations",
			// "integrations" is a pseudo-server: it never has an
			// mcp_servers row (see schema/0017_integrations_consumer.sql),
			// so tool_calls records its own mcp_server_id as NULL for
			// this server_name (repository.lookupMCPServerIDByNameTx),
			// and this empty string is the one caller-supplied serverID
			// that can ever legitimately match it.
			"",
			req.GetToolName(),
			args,
		); err != nil {
			return nil, err
		}
	default:
		return nil, status.Error(codes.FailedPrecondition, "integration tool policy is unsupported")
	}
	if err := s.validateIntegrationDecisionForEndpoint(ctx, req.GetRunId(), expectedEndpoint, connectionID, req.GetToolName(), "egress consent changed before dispatch"); err != nil {
		return nil, err
	}
	active, err := s.repo.IntegrationDispatchActive(ctx, req.GetRunId(), req.GetToolName(), policy)
	if err != nil {
		return nil, status.Error(codes.Internal, "validate integration dispatch state failed")
	}
	if !active {
		return nil, status.Error(codes.FailedPrecondition, "integration call was revoked before dispatch")
	}
	sealed, err := s.repo.GetSealedIntegrationCredential(ctx, connectionID, tool.provider)
	if err != nil {
		if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
			return nil, status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		return nil, status.Error(codes.Internal, "read integration connection failed")
	}
	if s.sealer == nil {
		// No TURING_INTEGRATION_KEY: reconnecting cannot help, so do not tell
		// the user to. Defence-in-depth — a keyless install advertises no
		// integration tools, so this branch is unreachable in normal flow.
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	if !s.sealer.SealedWithThisKey(sealed.Ciphertext) {
		return nil, status.Error(codes.FailedPrecondition, "integration credential is unreadable; reconnect the account")
	}
	credential, err := s.sealer.Open(sealed.Ciphertext, []byte(connectionID))
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "integration credential is unreadable; reconnect the account")
	}
	defer func() {
		for index := range credential {
			credential[index] = 0
		}
	}()
	var dispatchGateErr error
	expectedCiphertext := sealed.Ciphertext
	guard := func(dispatchCtx context.Context) error {
		dispatchGateErr = s.validateImmediatelyBeforeProviderDispatch(
			dispatchCtx, req.GetRunId(), tool.provider, expectedEndpoint, connectionID, req.GetToolName(), policy, expectedCiphertext,
		)
		return dispatchGateErr
	}
	var content string
	switch tool.provider {
	case "github":
		content, err = s.callGitHubGuarded(ctx, req.GetRunId(), req.GetToolName(), args, credential, guard)
	case "google_workspace":
		switch {
		case strings.HasPrefix(req.GetToolName(), "gmail."):
			content, err = s.callGmailGuarded(ctx, req.GetToolName(), args, credential, guard)
		case strings.HasPrefix(req.GetToolName(), "gcal."):
			dest, destErr := s.repo.RunMemoryDestination(ctx, req.GetRunId())
			if destErr != nil {
				return nil, status.Error(codes.Internal, "resolve run memory destination failed")
			}
			content, err = s.callGCalGuarded(ctx, req.GetRunId(), req.GetToolName(), args, credential, dest.DestinationKind != "local", guard)
		case strings.HasPrefix(req.GetToolName(), "gdrive."):
			dest, destErr := s.repo.RunMemoryDestination(ctx, req.GetRunId())
			if destErr != nil {
				return nil, status.Error(codes.Internal, "resolve run memory destination failed")
			}
			content, err = s.callGDriveGuarded(ctx, req.GetRunId(), req.GetToolName(), args, credential, dest.DestinationKind != "local", guard)
		default:
			return nil, status.Error(codes.FailedPrecondition, "integration tool is unsupported")
		}
	case "imap":
		content, err = s.callIMAPGuarded(ctx, req.GetToolName(), args, sealed.AccountLabel, sealed.Endpoint, credential, guard)
	case "caldav":
		dest, destErr := s.repo.RunMemoryDestination(ctx, req.GetRunId())
		if destErr != nil {
			return nil, status.Error(codes.Internal, "resolve run memory destination failed")
		}
		withholdPrivate := dest.DestinationKind != "local"
		content, err = s.callCalDAVGuarded(ctx, req.GetRunId(), req.GetToolName(), args, sealed.AccountLabel, sealed.Endpoint, credential, withholdPrivate, guard)
	case "notion":
		content, err = s.callNotionGuarded(ctx, req.GetToolName(), args, credential, guard)
	case "microsoft_365":
		dest, destErr := s.repo.RunMemoryDestination(ctx, req.GetRunId())
		if destErr != nil {
			return nil, status.Error(codes.Internal, "resolve run memory destination failed")
		}
		content, err = s.callM365Guarded(ctx, req.GetRunId(), connectionID, req.GetToolName(), args, credential, &expectedCiphertext, dest.DestinationKind != "local", guard)
	case "slack":
		dest, destErr := s.repo.RunMemoryDestination(ctx, req.GetRunId())
		if destErr != nil {
			return nil, status.Error(codes.Internal, "resolve run memory destination failed")
		}
		content, err = s.callSlackGuarded(ctx, req.GetRunId(), connectionID, req.GetToolName(), args, credential, &expectedCiphertext, dest.DestinationKind != "local", guard)
	default:
		return nil, status.Error(codes.FailedPrecondition, "integration provider is unsupported")
	}
	if dispatchGateErr != nil {
		return nil, dispatchGateErr
	}
	if err != nil {
		if errors.Is(err, ErrBodyChanged) || errors.Is(err, ErrETagConflict) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	if _, _, evErr := s.repo.RecordToolEvidenceIfAllowed(ctx, req.GetRunId(), req.GetApprovalId(), "integrations", req.GetToolName(), args, content); evErr != nil {
		log.Printf("record tool evidence for integrations/%s run %s: %v", req.GetToolName(), req.GetRunId(), evErr)
	}
	result, err := structpb.NewStruct(map[string]any{"content": content})
	if err != nil {
		return nil, status.Error(codes.Internal, "encode integration result failed")
	}
	return &turingv1.CallIntegrationToolResponse{Result: result}, nil
}

func (s *Server) expectedEndpointForTool(ctx context.Context, provider, toolName, connectionID string) (string, error) {
	switch provider {
	case "github":
		return repository.GitHubIntegrationEndpoint, nil
	case "google_workspace":
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "google_workspace" || meta.Status != repository.ConnectionStatusConnected {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		lc, lcErr := s.repo.GetConnectorLifecycle(ctx, connectionID)
		if lcErr != nil {
			return "", status.Error(codes.Internal, "read connector lifecycle failed")
		}
		if !repository.GoogleConnectionAllowsTool(meta.GrantedScopes, lc.ScopeSnapshot, toolName) {
			return "", status.Error(codes.PermissionDenied, "Google Workspace connection OAuth scopes do not allow "+toolName)
		}
		switch {
		case strings.HasPrefix(toolName, "gmail."):
			return repository.GmailIntegrationEndpoint, nil
		case strings.HasPrefix(toolName, "gcal."):
			return repository.GCalIntegrationEndpoint, nil
		case strings.HasPrefix(toolName, "gdrive."):
			return repository.GDriveIntegrationEndpoint, nil
		default:
			return "", status.Error(codes.FailedPrecondition, "integration tool is unsupported")
		}
	case "notion":
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "notion" || meta.Status != repository.ConnectionStatusConnected || !repository.NotionConnectionHasToolConsent(meta.GrantedScopes) {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		return repository.NotionIntegrationEndpoint, nil
	case "imap":
		// Read metadata only (never touches full credential_ciphertext before
		// egress consent and approval gates run).
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "imap" || meta.Status != repository.ConnectionStatusConnected || !repository.IMAPConnectionHasToolConsent(meta.GrantedScopes) {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		canonical, _, _, epErr := repository.CanonicalIMAPEndpoint(meta.Endpoint)
		if epErr != nil {
			return "", status.Error(codes.FailedPrecondition, "IMAP connection endpoint is invalid")
		}
		return canonical, nil
	case "caldav":
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "caldav" || meta.Status != repository.ConnectionStatusConnected || !repository.CalDAVConnectionHasToolConsent(meta.GrantedScopes) {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		canonical, _, _, epErr := repository.CanonicalCalDAVEndpoint(meta.Endpoint)
		if epErr != nil {
			return "", status.Error(codes.FailedPrecondition, "CalDAV connection endpoint is invalid")
		}
		return canonical, nil
	case "microsoft_365":
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "microsoft_365" || meta.Status != repository.ConnectionStatusConnected || !repository.M365ConnectionHasToolConsent(meta.GrantedScopes) {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		lc, lcErr := s.repo.GetConnectorLifecycle(ctx, connectionID)
		if lcErr != nil {
			return "", status.Error(codes.Internal, "read connector lifecycle failed")
		}
		if !repository.M365ConnectionAllowsTool(meta.GrantedScopes, lc.ScopeSnapshot, toolName) {
			return "", status.Error(codes.PermissionDenied, "Microsoft 365 connection OAuth scopes do not allow "+toolName)
		}
		return repository.M365IntegrationEndpoint, nil
	case "slack":
		meta, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) {
				return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
			}
			return "", status.Error(codes.Internal, "read integration connection failed")
		}
		if meta.Provider != "slack" || meta.Status != repository.ConnectionStatusConnected || !repository.SlackConnectionHasToolConsent(meta.GrantedScopes) {
			return "", status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		lc, lcErr := s.repo.GetConnectorLifecycle(ctx, connectionID)
		if lcErr != nil {
			return "", status.Error(codes.Internal, "read connector lifecycle failed")
		}
		if !repository.SlackConnectionAllowsTool(meta.GrantedScopes, lc.ScopeSnapshot, toolName) {
			return "", status.Error(codes.PermissionDenied, "Slack account connection OAuth scopes do not allow "+toolName)
		}
		return repository.SlackIntegrationEndpoint, nil
	default:
		return "", status.Error(codes.FailedPrecondition, "integration provider is unsupported")
	}
}

func (s *Server) validateImmediatelyBeforeProviderDispatch(
	ctx context.Context,
	runID, provider, expectedEndpoint, connectionID, toolName, policy string,
	expectedCiphertext []byte,
) error {
	if err := s.validateIntegrationDecisionForEndpoint(ctx, runID, expectedEndpoint, connectionID, toolName, "egress consent changed before dispatch"); err != nil {
		return err
	}
	active, err := s.repo.IntegrationDispatchActive(ctx, runID, toolName, policy)
	if err != nil {
		return status.Error(codes.Internal, "validate integration dispatch state failed")
	}
	if !active {
		return status.Error(codes.FailedPrecondition, "integration call was revoked before dispatch")
	}
	allowed, err := s.repo.ConnectorAllowsDispatch(ctx, connectionID)
	if err != nil {
		return status.Error(codes.Internal, "validate connector lifecycle failed")
	}
	if !allowed {
		return status.Error(codes.FailedPrecondition, "integration connection was revoked before dispatch")
	}
	current, err := s.repo.GetSealedIntegrationCredential(ctx, connectionID, provider)
	if err != nil {
		if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
			return status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		return status.Error(codes.Internal, "read integration connection failed")
	}
	switch provider {
	case "imap":
		canonical, _, _, epErr := repository.CanonicalIMAPEndpoint(current.Endpoint)
		if epErr != nil || canonical != expectedEndpoint {
			return status.Error(codes.FailedPrecondition, "integration connection changed before dispatch")
		}
	case "caldav":
		canonical, _, _, epErr := repository.CanonicalCalDAVEndpoint(current.Endpoint)
		if epErr != nil || canonical != expectedEndpoint {
			return status.Error(codes.FailedPrecondition, "integration connection changed before dispatch")
		}
	case "google_workspace", "microsoft_365", "slack":
		meta, metaErr := s.repo.GetConnection(ctx, connectionID)
		if metaErr != nil {
			return status.Error(codes.FailedPrecondition, "integration connection is unavailable")
		}
		lc, lcErr := s.repo.GetConnectorLifecycle(ctx, connectionID)
		if lcErr != nil {
			return status.Error(codes.Internal, "read connector lifecycle failed")
		}
		if !connectionAllowsIntegrationTool(meta, lc.ScopeSnapshot, toolName) {
			return status.Error(codes.PermissionDenied, "integration connection scopes changed before dispatch")
		}
	}
	if !bytes.Equal(current.Ciphertext, expectedCiphertext) {
		return status.Error(codes.FailedPrecondition, "integration connection changed before dispatch")
	}
	return nil
}

func (s *Server) validateIntegrationDecisionForEndpoint(ctx context.Context, runID, endpoint, connectionID, toolName, message string) error {
	allowed, err := s.repo.RunAllowsIntegration(ctx, runID, endpoint, connectionID, toolName)
	if err != nil {
		return status.Error(codes.Internal, "validate integration egress decision failed")
	}
	if !allowed {
		return status.Error(codes.PermissionDenied, "integration call is "+message)
	}
	return nil
}
