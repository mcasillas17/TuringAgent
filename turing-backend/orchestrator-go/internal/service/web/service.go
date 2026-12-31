// Package web implements the orchestrator-owned web.search and web.fetch
// pseudo-server tools (WEB-001).
//
// All network I/O, search provider credentials, SSRF resolution guards, domain
// allow/deny policies, response bounds, egress consent verification, and
// untrusted content framing live here in the orchestrator — never in the
// runtime worker.
package web

import (
	"context"
	"crypto/tls"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	ServerName = backendegress.WebServerName
	ToolSearch = backendegress.WebToolSearch
	ToolFetch  = backendegress.WebToolFetch

	DefaultMaxResponseBytes = 1 << 20 // 1 MiB raw HTTP response ceiling
	DefaultTimeout          = 15 * time.Second
	maxFetchRedirects       = 5
	maxWebURLBytes          = 2048
)

const unconfiguredSearchReason = "web.search is not configured: set TURING_WEB_SEARCH_PROVIDER and TURING_WEB_SEARCH_API_KEY (or TURING_WEB_SEARCH_ENDPOINT)"

type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID, runID, serverName, serverID, toolName string, args map[string]any) error
}

type Options struct {
	Enabled          bool
	SearchProvider   SearchProvider
	AllowedDomains   []string
	DeniedDomains    []string
	MaxResponseBytes int
	Timeout          time.Duration
}

type Server struct {
	turingv1.UnimplementedWebServiceServer
	repo             *repository.Repository
	approvals        ApprovalEnforcer
	enabled          bool
	searchProvider   SearchProvider
	domainPolicy     backendegress.DomainPolicy
	maxResponseBytes int
	timeout          time.Duration

	// Test/transport seams; nil in production.
	httpClient  *http.Client
	lookupIP    backendegress.LookupIP
	dialContext func(ctx context.Context, network, address string) (net.Conn, error)
	tlsConfig   *tls.Config
}

func New(repo *repository.Repository, opts Options) *Server {
	maxBytes := opts.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxResponseBytes
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	allowed := append([]string(nil), opts.AllowedDomains...)
	denied := append([]string(nil), opts.DeniedDomains...)
	slices.Sort(allowed)
	allowed = slices.Compact(allowed)
	slices.Sort(denied)
	denied = slices.Compact(denied)
	return &Server{
		repo:           repo,
		enabled:        opts.Enabled,
		searchProvider: opts.SearchProvider,
		domainPolicy: backendegress.DomainPolicy{
			Allowed: allowed,
			Denied:  denied,
		},
		maxResponseBytes: maxBytes,
		timeout:          timeout,
		lookupIP:         net.DefaultResolver.LookupIPAddr,
	}
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer) { s.approvals = enforcer }
func (s *Server) SetHTTPClient(client *http.Client)             { s.httpClient = client }
func (s *Server) SetSearchProvider(provider SearchProvider)     { s.searchProvider = provider }

// WebDestinationsForTools resolves the canonical web egress destinations that
// must be disclosed and signed for the given frozen selected-tool set.
func (s *Server) WebDestinationsForTools(ctx context.Context, selectedTools []string) ([]repository.WebEgressDestination, error) {
	if !s.enabled {
		return []repository.WebEgressDestination{}, nil
	}
	if collision, err := s.repo.WebNameCollision(ctx); err != nil {
		return nil, err
	} else if collision != "" {
		return []repository.WebEgressDestination{}, nil
	}
	wantFetch := false
	wantSearch := false
	for _, selected := range selectedTools {
		serverName, toolName, ok := strings.Cut(selected, "/")
		if !ok || serverName != ServerName {
			continue
		}
		available, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, toolName)
		if err != nil {
			return nil, err
		}
		if !available {
			continue
		}
		switch toolName {
		case ToolFetch:
			wantFetch = true
		case ToolSearch:
			wantSearch = true
		}
	}
	destinations := make([]repository.WebEgressDestination, 0, 2)
	if wantFetch {
		destinations = append(destinations, s.fetchDestination())
	}
	if wantSearch && s.searchProvider != nil {
		destinations = append(destinations, s.searchDestination())
	}
	repository.SortWebDestinations(destinations)
	return destinations, nil
}

func (s *Server) fetchDestination() repository.WebEgressDestination {
	hostLabel := backendegress.WebFetchPublicHostLabel
	displayName := "Web fetch"
	if len(s.domainPolicy.Allowed) > 0 {
		hostLabel = backendegress.WebFetchAllowlistedHostLabel
		displayName = "Web fetch (allowlisted domains)"
	}
	return repository.WebEgressDestination{
		Kind:           backendegress.WebDestinationKindFetch,
		DisplayName:    displayName,
		Endpoint:       "",
		EndpointHost:   hostLabel,
		Tools:          []string{ToolFetch},
		AllowedDomains: append([]string(nil), s.domainPolicy.Allowed...),
		DeniedDomains:  append([]string(nil), s.domainPolicy.Denied...),
	}
}

func (s *Server) searchDestination() repository.WebEgressDestination {
	endpoint := s.searchProvider.Endpoint()
	displayName := "Web search"
	if name := strings.TrimSpace(s.searchProvider.Name()); name != "" {
		displayName = "Web search (" + name + ")"
	}
	return repository.WebEgressDestination{
		Kind:         backendegress.WebDestinationKindSearch,
		DisplayName:  displayName,
		Endpoint:     endpoint.Canonical,
		EndpointHost: endpoint.Host,
		Tools:        []string{ToolSearch},
	}
}

func (s *Server) CallWebTool(ctx context.Context, req *turingv1.CallWebToolRequest) (*turingv1.CallWebToolResponse, error) {
	if req == nil || req.GetRunId() == "" || req.GetToolName() == "" || req.GetArgs() == nil {
		return nil, status.Error(codes.InvalidArgument, "run_id, tool_name, and args are required")
	}
	tool, known := lookupWebTool(req.GetToolName())
	if !known {
		return nil, status.Error(codes.NotFound, "web tool not found")
	}
	if !s.enabled {
		return nil, status.Error(codes.FailedPrecondition, "web tools are turned off")
	}
	if collision, err := s.repo.WebNameCollision(ctx); err != nil {
		return nil, status.Error(codes.Internal, "check web namespace collision failed")
	} else if collision != "" {
		return nil, status.Error(codes.FailedPrecondition, collision)
	}
	unattended, err := s.repo.CheckUnattendedCall(ctx, req.GetRunId(), ServerName, tool.name)
	if err != nil {
		return nil, status.Error(codes.Internal, "check unattended web call failed")
	}
	if unattended.Unattended {
		return nil, status.Error(codes.PermissionDenied, "web tools are not available to automations")
	}
	if tool.name == ToolSearch && s.searchProvider == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredSearchReason)
	}
	if err := s.validateWebDecision(ctx, req.GetRunId(), tool.name, "not covered by the run egress decision"); err != nil {
		return nil, err
	}
	selection, err := s.repo.RunToolSelection(ctx, req.GetRunId())
	if err != nil {
		return nil, status.Error(codes.Internal, "read run tool selection failed")
	}
	if !selection.Allows(ServerName + "/" + tool.name) {
		return nil, status.Error(codes.PermissionDenied, "web tool is not selected for this run")
	}
	args := req.GetArgs().AsMap()
	policy, found, err := s.repo.PseudoServerToolPolicy(ctx, ServerName, tool.name)
	if err != nil {
		return nil, status.Error(codes.Internal, "read web tool policy failed")
	}
	if !found || policy == "disabled" {
		return nil, status.Error(codes.FailedPrecondition, "web tool is disabled or unregistered")
	}
	// Validate arguments and domain policy BEFORE consuming a single-use
	// approval so a rejected argument never wastes the user's approval.
	var fetchTarget *url.URL
	var searchQuery SearchQuery
	switch tool.name {
	case ToolFetch:
		fetchTarget, err = parseFetchArgs(args, s.domainPolicy)
	case ToolSearch:
		searchQuery, err = parseSearchArgs(args)
	}
	if err != nil {
		return nil, mapWebExecutionError(err)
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
			ServerName,
			// "web" is an orchestrator pseudo-server with no mcp_servers row,
			// so tool_calls records mcp_server_id as NULL and "" is the only
			// server ID that can match it.
			"",
			tool.name,
			args,
		); err != nil {
			return nil, err
		}
	default:
		return nil, status.Error(codes.FailedPrecondition, "web tool policy is unsupported")
	}

	var dispatchGateErr error
	beforeDispatch := func(dispatchCtx context.Context) error {
		dispatchGateErr = s.validateImmediatelyBeforeDispatch(dispatchCtx, req.GetRunId(), tool.name, policy)
		return dispatchGateErr
	}

	var content string
	switch tool.name {
	case ToolFetch:
		content, err = s.executeFetch(ctx, fetchTarget, beforeDispatch)
	case ToolSearch:
		content, err = s.executeSearch(ctx, searchQuery, beforeDispatch)
	}
	if dispatchGateErr != nil {
		return nil, dispatchGateErr
	}
	if err != nil {
		return nil, mapWebExecutionError(err)
	}
	if _, _, evErr := s.repo.RecordToolEvidenceIfAllowed(ctx, req.GetRunId(), req.GetApprovalId(), ServerName, tool.name, args, content); evErr != nil {
		log.Printf("record tool evidence for %s/%s run %s: %v", ServerName, tool.name, req.GetRunId(), evErr)
	}
	result, err := structpb.NewStruct(map[string]any{"content": content})
	if err != nil {
		return nil, status.Error(codes.Internal, "encode web result failed")
	}
	return &turingv1.CallWebToolResponse{Result: result}, nil
}

func (s *Server) validateImmediatelyBeforeDispatch(ctx context.Context, runID, toolName, policy string) error {
	if !s.enabled {
		return status.Error(codes.FailedPrecondition, "web tools are turned off")
	}
	if collision, err := s.repo.WebNameCollision(ctx); err != nil {
		return status.Error(codes.Internal, "check web namespace collision failed")
	} else if collision != "" {
		return status.Error(codes.FailedPrecondition, collision)
	}
	if toolName == ToolSearch && s.searchProvider == nil {
		return status.Error(codes.FailedPrecondition, unconfiguredSearchReason)
	}
	if err := s.validateWebDecision(ctx, runID, toolName, "egress consent changed before dispatch"); err != nil {
		return err
	}
	active, err := s.repo.WebDispatchActive(ctx, runID, toolName, policy)
	if err != nil {
		return status.Error(codes.Internal, "validate web dispatch state failed")
	}
	if !active {
		return status.Error(codes.FailedPrecondition, "web call was revoked before dispatch")
	}
	return nil
}

func (s *Server) validateWebDecision(ctx context.Context, runID, toolName, message string) error {
	var kind, endpoint string
	var allowed, denied []string
	switch toolName {
	case ToolFetch:
		kind = backendegress.WebDestinationKindFetch
		allowed = s.domainPolicy.Allowed
		denied = s.domainPolicy.Denied
	case ToolSearch:
		if s.searchProvider == nil {
			return status.Error(codes.FailedPrecondition, unconfiguredSearchReason)
		}
		kind = backendegress.WebDestinationKindSearch
		endpoint = s.searchProvider.Endpoint().Canonical
	default:
		return status.Error(codes.NotFound, "web tool not found")
	}
	allow, err := s.repo.RunAllowsWeb(ctx, runID, kind, endpoint, toolName, allowed, denied)
	if err != nil {
		return status.Error(codes.Internal, "validate web egress decision failed")
	}
	if !allow {
		return status.Error(codes.PermissionDenied, "web call is "+message)
	}
	return nil
}

var (
	errInvalidArgument = errors.New("invalid web tool argument")
	errPolicyDenied    = errors.New("web request denied by policy")
)

func mapWebExecutionError(err error) error {
	switch {
	case errors.Is(err, errInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, errPolicyDenied),
		errors.Is(err, backendegress.ErrDomainDenied),
		errors.Is(err, backendegress.ErrDomainNotAllowed):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		return status.Error(codes.Unavailable, err.Error())
	}
}

func (s *Server) hardenedTransport() *http.Transport {
	dial := s.dialContext
	if dial == nil {
		baseDialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		dial = baseDialer.DialContext
	}
	lookupIP := s.lookupIP
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	return &http.Transport{
		// Never consult HTTP_PROXY/HTTPS_PROXY: an environment proxy could
		// bypass the DialContext SSRF check and reach internal addresses.
		// DisableKeepAlives avoids leaking per-call idle connections and forces
		// fresh public-address DNS resolution on every call.
		Proxy:                 nil,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: s.timeout,
		TLSClientConfig:       s.tlsConfig,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			resolved, err := backendegress.ResolvePublicAddress(ctx, address, lookupIP)
			if err != nil {
				return nil, err
			}
			return dial(ctx, network, resolved)
		},
	}
}
