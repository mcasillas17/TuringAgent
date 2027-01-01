// Package inboundmcp implements Turing's opt-in loopback inbound MCP server
// (MCPX-001), its gRPC client/subscription management surface, and its OpenAI
// Dots MCP Events webhook publisher.
package inboundmcp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	teamsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultLocalModel           = "qwen2.5:7b"
	defaultVerificationCacheTTL = 10 * time.Minute
	maxVerificationCacheEntries = 256
	defaultOutboundTimeout      = 15 * time.Second
	bearerTokenPrefix           = "tmcp_"
	oauthAccessTokenPrefix      = "tmcpa_"
	oauthRefreshTokenPrefix     = "tmcpr_"
	oauthAuthCodePrefix         = "mcpcode_"
	oauthClientSecretPrefix     = "tmcps_"
	mcpTaskIDPrefix             = "mcptask_"
	bearerTokenEntropyBytes     = 32
	taskIDEntropyBytes          = 24

	defaultOAuthAccessTokenTTL    = 1 * time.Hour
	defaultOAuthRefreshTokenTTL   = 30 * 24 * time.Hour
	defaultOAuthAuthRequestTTL    = 10 * time.Minute
	defaultOAuthAuthCodeTTL       = 5 * time.Minute
	defaultTaskHandleTTL          = 24 * time.Hour
	minTaskHandleTTL              = 1 * time.Minute
	maxTaskHandleTTL              = 24 * time.Hour
	defaultDCRRateLimitPerMin     = 20
	defaultAuthReqRateLimitPerMin = 30
	maxOAuthHandoffEntries        = 256
)

var defaultRetryBackoffs = []time.Duration{
	500 * time.Millisecond,
	2 * time.Second,
}

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type CredentialSealer interface {
	Seal(plaintext, boundTo []byte) ([]byte, error)
	Open(sealed, boundTo []byte) ([]byte, error)
	SealedWithThisKey(sealedPrefix []byte) bool
}

type RunDispatcher interface {
	DispatchPending(context.Context) error
	ValidateRouting(context.Context, repository.RoutingRequirements) error
	RoutableDefaultModel(string, string) string
}

type RunCanceller interface {
	CancelRun(ctx context.Context, runID string, reason string)
}

type TeamProvider interface {
	Enabled() bool
	ListAgentProfiles(ctx context.Context, req *turingv1.ListAgentProfilesRequest) (*turingv1.ListAgentProfilesResponse, error)
	ResolveLocalSpecialistForExternalMCP(ctx context.Context, profileID string) (teamsvc.ExternalMCPLocalSpecialist, error)
}

type Options struct {
	LocalModel                  string
	AllowedOrigins              []string
	PublicURL                   string
	OAuthEnabled                bool
	OAuthDCREnabled             bool
	OAuthAllowedRedirectURIs    []string
	OAuthAccessTokenTTL         time.Duration
	OAuthRefreshTokenTTL        time.Duration
	OAuthAuthRequestTTL         time.Duration
	OAuthAuthCodeTTL            time.Duration
	TaskHandleTTL               time.Duration
	DCRRateLimitPerMinute       int
	AuthorizeRateLimitPerMinute int
	Now                         func() time.Time
	LookupIP                    backendegress.LookupIP
	HTTPClient                  *http.Client
	RetryBackoffs               []time.Duration
	VerificationCacheTTL        time.Duration
	Embedder                    embeddings.Embedder
	Team                        TeamProvider
}

type verifyCacheKey struct {
	clientID     string
	canonicalURL string
	secretHash   string
}

type oauthBrowserHandoff struct {
	code             string
	browserTokenHash string
	redirectURI      string
	state            string
	expiresAt        time.Time
}

type Server struct {
	turingv1.UnimplementedInboundMcpServiceServer

	repo                        *repository.Repository
	vault                       *memoryfiles.Vault
	bus                         *events.Bus
	dispatcher                  RunDispatcher
	sealer                      CredentialSealer
	audit                       AuditRecorder
	embedderMu                  sync.RWMutex
	embedder                    embeddings.Embedder
	teamMu                      sync.RWMutex
	team                        TeamProvider
	localModel                  string
	allowedOrigins              map[string]struct{}
	publicURL                   string
	oauthEnabled                bool
	oauthDCREnabled             bool
	oauthAllowedRedirectURIs    map[string]struct{}
	oauthAccessTokenTTL         time.Duration
	oauthRefreshTokenTTL        time.Duration
	oauthAuthRequestTTL         time.Duration
	oauthAuthCodeTTL            time.Duration
	taskHandleTTL               time.Duration
	dcrRateLimitPerMinute       int
	authorizeRateLimitPerMinute int
	now                         func() time.Time
	httpClientMu                sync.RWMutex
	httpClient                  *http.Client
	retryBackoffs               []time.Duration
	verificationCacheTTL        time.Duration

	verifyMu    sync.Mutex
	verifyCache map[verifyCacheKey]time.Time

	oauthHandoffMu sync.Mutex
	oauthHandoffs  map[string]oauthBrowserHandoff

	dcrRateMu    sync.Mutex
	dcrRateTimes []time.Time

	authRateMu    sync.Mutex
	authRateTimes []time.Time

	pubMu         sync.Mutex
	pubRunning    bool
	pubUnsub      func()
	pubIntakeStop context.CancelFunc
	pubDeliverEnd context.CancelFunc
	pubDone       chan struct{}
}

func New(
	repo *repository.Repository,
	vault *memoryfiles.Vault,
	bus *events.Bus,
	dispatcher RunDispatcher,
	sealer CredentialSealer,
	audit AuditRecorder,
	opts Options,
) *Server {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	lookupIP := opts.LookupIP
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	localModel := strings.TrimSpace(opts.LocalModel)
	if localModel == "" {
		localModel = defaultLocalModel
	}
	allowedOrigins := make(map[string]struct{}, len(opts.AllowedOrigins))
	for _, raw := range opts.AllowedOrigins {
		normalized := normalizeOrigin(raw)
		if normalized == "" || normalized == "*" {
			continue
		}
		allowedOrigins[normalized] = struct{}{}
	}
	var backoffs []time.Duration
	if opts.RetryBackoffs == nil {
		backoffs = append([]time.Duration(nil), defaultRetryBackoffs...)
	} else {
		backoffs = append([]time.Duration(nil), opts.RetryBackoffs...)
	}
	cacheTTL := opts.VerificationCacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultVerificationCacheTTL
	}
	var httpClient *http.Client
	if opts.HTTPClient != nil {
		httpClient = backendegress.NoRedirectClient(opts.HTTPClient)
	} else {
		httpClient = webhooksign.NewSafeHTTPClient(lookupIP, defaultOutboundTimeout)
	}

	allowedRedirectURIs := make(map[string]struct{}, len(opts.OAuthAllowedRedirectURIs))
	for _, raw := range opts.OAuthAllowedRedirectURIs {
		if normalized, err := repository.NormalizeOAuthRedirectURI(raw); err == nil {
			allowedRedirectURIs[normalized] = struct{}{}
		}
	}
	publicURL := strings.TrimRight(strings.TrimSpace(opts.PublicURL), "/")
	oauthAccessTTL := opts.OAuthAccessTokenTTL
	if oauthAccessTTL <= 0 {
		oauthAccessTTL = defaultOAuthAccessTokenTTL
	}
	oauthRefreshTTL := opts.OAuthRefreshTokenTTL
	if oauthRefreshTTL <= 0 {
		oauthRefreshTTL = defaultOAuthRefreshTokenTTL
	}
	oauthAuthReqTTL := opts.OAuthAuthRequestTTL
	if oauthAuthReqTTL <= 0 {
		oauthAuthReqTTL = defaultOAuthAuthRequestTTL
	}
	oauthAuthCodeTTL := opts.OAuthAuthCodeTTL
	if oauthAuthCodeTTL <= 0 {
		oauthAuthCodeTTL = defaultOAuthAuthCodeTTL
	}
	taskHandleTTL := opts.TaskHandleTTL
	if taskHandleTTL <= 0 {
		taskHandleTTL = defaultTaskHandleTTL
	}
	dcrLimit := opts.DCRRateLimitPerMinute
	if dcrLimit <= 0 {
		dcrLimit = defaultDCRRateLimitPerMin
	}
	authLimit := opts.AuthorizeRateLimitPerMinute
	if authLimit <= 0 {
		authLimit = defaultAuthReqRateLimitPerMin
	}
	oauthEnabled := opts.OAuthEnabled && publicURL != ""
	oauthDCREnabled := oauthEnabled && opts.OAuthDCREnabled && len(allowedRedirectURIs) > 0

	return &Server{
		repo:                        repo,
		vault:                       vault,
		bus:                         bus,
		dispatcher:                  dispatcher,
		sealer:                      sealer,
		audit:                       audit,
		embedder:                    opts.Embedder,
		team:                        opts.Team,
		localModel:                  localModel,
		allowedOrigins:              allowedOrigins,
		publicURL:                   publicURL,
		oauthEnabled:                oauthEnabled,
		oauthDCREnabled:             oauthDCREnabled,
		oauthAllowedRedirectURIs:    allowedRedirectURIs,
		oauthAccessTokenTTL:         oauthAccessTTL,
		oauthRefreshTokenTTL:        oauthRefreshTTL,
		oauthAuthRequestTTL:         oauthAuthReqTTL,
		oauthAuthCodeTTL:            oauthAuthCodeTTL,
		taskHandleTTL:               taskHandleTTL,
		dcrRateLimitPerMinute:       dcrLimit,
		authorizeRateLimitPerMinute: authLimit,
		now:                         nowFn,
		httpClient:                  httpClient,
		retryBackoffs:               backoffs,
		verificationCacheTTL:        cacheTTL,
		verifyCache:                 make(map[verifyCacheKey]time.Time),
		oauthHandoffs:               make(map[string]oauthBrowserHandoff),
	}
}

func (s *Server) CreateInboundMcpClient(ctx context.Context, req *turingv1.CreateInboundMcpClientRequest) (*turingv1.CreateInboundMcpClientResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	scopes, err := scopesFromProto(req.GetScopes())
	if err != nil {
		return nil, err
	}
	token, err := mintBearerToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "mint bearer token failed")
	}
	client, err := s.repo.CreateInboundMCPClient(ctx, repository.NewInboundMCPClient{
		Name:              req.GetName(),
		TokenHash:         repository.HashInboundMCPToken(token),
		TokenHint:         tokenHint(token),
		Scopes:            scopes,
		AllowedSessionIDs: req.GetAllowedSessionIds(),
		RedirectURIs:      req.GetRedirectUris(),
		EgressGranted:     req.EgressGranted,
		MaxResponseBytes:  int(req.GetMaxResponseBytes()),
		AllowedTools:      req.GetAllowedTools(),
		HostProfile:       req.GetHostProfile(),
	})
	if err != nil {
		return nil, mapInboundMCPError(err, "create inbound MCP client failed")
	}
	s.record(ctx, "", "client", "", "inbound_mcp.client.created", client.ClientID, map[string]any{
		"name":                client.Name,
		"authMode":            client.AuthMode,
		"egressGranted":       client.EgressGranted,
		"maxResponseBytes":    client.MaxResponseBytes,
		"scopes":              stringSliceToAny(client.Scopes),
		"allowedSessionCount": len(client.AllowedSessionIDs),
		"allowedToolCount":    len(client.AllowedTools),
	})
	return &turingv1.CreateInboundMcpClientResponse{
		Client:      clientToProto(client),
		BearerToken: token,
	}, nil
}

func (s *Server) ListInboundMcpClients(ctx context.Context, _ *turingv1.ListInboundMcpClientsRequest) (*turingv1.ListInboundMcpClientsResponse, error) {
	clients, err := s.repo.ListInboundMCPClients(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list inbound MCP clients failed")
	}
	resp := &turingv1.ListInboundMcpClientsResponse{
		Clients: make([]*turingv1.InboundMcpClient, 0, len(clients)),
	}
	for _, client := range clients {
		resp.Clients = append(resp.Clients, clientToProto(client))
	}
	return resp, nil
}

func (s *Server) GetInboundMcpClient(ctx context.Context, req *turingv1.GetInboundMcpClientRequest) (*turingv1.InboundMcpClient, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	client, err := s.repo.GetInboundMCPClient(ctx, strings.TrimSpace(req.GetClientId()))
	if err != nil {
		return nil, mapInboundMCPError(err, "get inbound MCP client failed")
	}
	return clientToProto(client), nil
}

func (s *Server) UpdateInboundMcpClientScopes(ctx context.Context, req *turingv1.UpdateInboundMcpClientScopesRequest) (*turingv1.InboundMcpClient, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	scopes, err := scopesFromProto(req.GetScopes())
	if err != nil {
		return nil, err
	}
	clientID := strings.TrimSpace(req.GetClientId())
	client, err := s.repo.UpdateInboundMCPClientScopes(ctx, clientID, scopes, req.GetAllowedSessionIds())
	if err != nil {
		return nil, mapInboundMCPError(err, "update inbound MCP client scopes failed")
	}
	if !client.HasScope(repository.InboundMCPScopeEventsSubscribe) {
		s.invalidateVerificationCacheForClient(client.ClientID)
	}
	s.record(ctx, "", "client", "", "inbound_mcp.client.scopes_updated", client.ClientID, map[string]any{
		"name":                client.Name,
		"scopes":              stringSliceToAny(client.Scopes),
		"allowedSessionCount": len(client.AllowedSessionIDs),
	})
	return clientToProto(client), nil
}

func (s *Server) RotateInboundMcpClientToken(ctx context.Context, req *turingv1.RotateInboundMcpClientTokenRequest) (*turingv1.RotateInboundMcpClientTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	token, err := mintBearerToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "mint bearer token failed")
	}
	client, err := s.repo.RotateInboundMCPClientToken(
		ctx,
		strings.TrimSpace(req.GetClientId()),
		repository.HashInboundMCPToken(token),
		tokenHint(token),
	)
	if err != nil {
		return nil, mapInboundMCPError(err, "rotate inbound MCP client token failed")
	}
	s.record(ctx, "", "client", "", "inbound_mcp.client.token_rotated", client.ClientID, map[string]any{
		"name": client.Name,
	})
	return &turingv1.RotateInboundMcpClientTokenResponse{
		Client:      clientToProto(client),
		BearerToken: token,
	}, nil
}

func (s *Server) RevokeInboundMcpClient(ctx context.Context, req *turingv1.RevokeInboundMcpClientRequest) (*turingv1.InboundMcpClient, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	client, err := s.repo.RevokeInboundMCPClient(ctx, strings.TrimSpace(req.GetClientId()))
	if err != nil {
		return nil, mapInboundMCPError(err, "revoke inbound MCP client failed")
	}
	s.invalidateVerificationCacheForClient(client.ClientID)
	s.record(ctx, "", "client", "", "inbound_mcp.client.revoked", client.ClientID, map[string]any{
		"name": client.Name,
	})
	return clientToProto(client), nil
}

func (s *Server) DeleteInboundMcpClient(ctx context.Context, req *turingv1.DeleteInboundMcpClientRequest) (*turingv1.DeleteInboundMcpClientResponse, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	clientID := strings.TrimSpace(req.GetClientId())
	client, err := s.repo.GetInboundMCPClient(ctx, clientID)
	if err != nil {
		return nil, mapInboundMCPError(err, "delete inbound MCP client failed")
	}
	if err := s.repo.DeleteInboundMCPClient(ctx, clientID); err != nil {
		return nil, mapInboundMCPError(err, "delete inbound MCP client failed")
	}
	s.invalidateVerificationCacheForClient(clientID)
	s.record(ctx, "", "client", "", "inbound_mcp.client.deleted", clientID, map[string]any{
		"name": client.Name,
	})
	return &turingv1.DeleteInboundMcpClientResponse{}, nil
}

func (s *Server) ListInboundMcpEventSubscriptions(ctx context.Context, req *turingv1.ListInboundMcpEventSubscriptionsRequest) (*turingv1.ListInboundMcpEventSubscriptionsResponse, error) {
	clientID := ""
	if req != nil {
		clientID = strings.TrimSpace(req.GetClientId())
	}
	subs, err := s.repo.ListInboundMCPEventSubscriptions(ctx, clientID)
	if err != nil {
		return nil, status.Error(codes.Internal, "list inbound MCP event subscriptions failed")
	}
	resp := &turingv1.ListInboundMcpEventSubscriptionsResponse{
		Subscriptions: make([]*turingv1.InboundMcpEventSubscription, 0, len(subs)),
	}
	for _, sub := range subs {
		resp.Subscriptions = append(resp.Subscriptions, subscriptionToProto(sub))
	}
	return resp, nil
}

func (s *Server) RevokeInboundMcpEventSubscription(ctx context.Context, req *turingv1.RevokeInboundMcpEventSubscriptionRequest) (*turingv1.RevokeInboundMcpEventSubscriptionResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSubscriptionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "subscription_id is required")
	}
	subID := strings.TrimSpace(req.GetSubscriptionId())
	sub, err := s.repo.GetInboundMCPEventSubscription(ctx, subID)
	if err != nil {
		return nil, mapInboundMCPError(err, "revoke inbound MCP event subscription failed")
	}
	if err := s.repo.RevokeInboundMCPEventSubscription(ctx, subID); err != nil {
		return nil, mapInboundMCPError(err, "revoke inbound MCP event subscription failed")
	}
	s.invalidateVerificationCacheForURL(sub.ClientID, sub.CallbackURL)
	s.record(ctx, "", "client", "", "inbound_mcp.subscription.revoked", subID, map[string]any{
		"clientId":       sub.ClientID,
		"subscriptionId": subID,
		"eventName":      sub.EventName,
		"callbackHost":   callbackHost(sub.CallbackURL),
	})
	return &turingv1.RevokeInboundMcpEventSubscriptionResponse{}, nil
}

func (s *Server) UpdateInboundMcpClientEgressPolicy(
	ctx context.Context,
	req *turingv1.UpdateInboundMcpClientEgressPolicyRequest,
) (*turingv1.InboundMcpClient, error) {
	if req == nil || strings.TrimSpace(req.GetClientId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	clientID := strings.TrimSpace(req.GetClientId())
	client, err := s.repo.UpdateInboundMCPClientEgressPolicy(ctx, clientID, repository.UpdateInboundMCPClientEgressPolicyInput{
		EgressGranted:       req.GetEgressGranted(),
		MaxResponseBytes:    int(req.GetMaxResponseBytes()),
		AllowedTools:        req.GetAllowedTools(),
		ReplaceAllowedTools: req.GetReplaceAllowedTools(),
		RedirectURIs:        req.GetRedirectUris(),
		ReplaceRedirectURIs: req.GetReplaceRedirectUris(),
	})
	if err != nil {
		return nil, mapInboundMCPError(err, "update inbound MCP client egress policy failed")
	}
	if !client.EgressGranted {
		s.invalidateVerificationCacheForClient(client.ClientID)
	}
	s.record(ctx, "", "client", "", "inbound_mcp.client.egress_policy_updated", client.ClientID, map[string]any{
		"name":             client.Name,
		"egressGranted":    client.EgressGranted,
		"maxResponseBytes": client.MaxResponseBytes,
		"allowedToolCount": len(client.AllowedTools),
		"redirectUriCount": len(client.RedirectURIs),
	})
	return clientToProto(client), nil
}

func (s *Server) ListInboundMcpOAuthRequests(
	ctx context.Context,
	req *turingv1.ListInboundMcpOAuthRequestsRequest,
) (*turingv1.ListInboundMcpOAuthRequestsResponse, error) {
	clientID := ""
	if req != nil {
		clientID = strings.TrimSpace(req.GetClientId())
	}
	items, err := s.repo.ListInboundMCPOAuthAuthRequests(ctx, clientID, s.now().UTC())
	if err != nil {
		return nil, status.Error(codes.Internal, "list inbound MCP OAuth requests failed")
	}
	resp := &turingv1.ListInboundMcpOAuthRequestsResponse{
		Requests: make([]*turingv1.InboundMcpOAuthRequest, 0, len(items)),
	}
	for _, item := range items {
		resp.Requests = append(resp.Requests, oauthRequestToProto(item))
	}
	return resp, nil
}

func (s *Server) ApproveInboundMcpOAuthRequest(
	ctx context.Context,
	req *turingv1.ApproveInboundMcpOAuthRequestRequest,
) (*turingv1.ApproveInboundMcpOAuthRequestResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRequestId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "request_id is required")
	}
	approvedScopes, err := scopesFromProto(req.GetApprovedScopes())
	if err != nil {
		return nil, err
	}
	code, err := mintPrefixedToken(oauthAuthCodePrefix, bearerTokenEntropyBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "mint authorization code failed")
	}
	now := s.now().UTC()
	codeExpiresAt := now.Add(s.oauthAuthCodeTTL)
	approved, err := s.repo.ApproveInboundMCPOAuthAuthRequest(ctx, repository.ApproveInboundMCPOAuthInput{
		RequestID:           strings.TrimSpace(req.GetRequestId()),
		ApprovedScopes:      approvedScopes,
		AllowedSessionIDs:   req.GetAllowedSessionIds(),
		EgressGranted:       req.GetEgressGranted(),
		MaxResponseBytes:    int(req.GetMaxResponseBytes()),
		AllowedTools:        req.GetAllowedTools(),
		ReplaceAllowedTools: req.GetReplaceAllowedTools(),
		CodeHash:            repository.HashInboundMCPToken(code),
		CodeExpiresAt:       repository.FormatTimestamp(codeExpiresAt),
		Now:                 now,
	})
	if err != nil {
		return nil, mapInboundMCPError(err, "approve inbound MCP OAuth request failed")
	}
	callbackURL := buildOAuthCallbackURL(approved.RedirectURI, code, approved.State)
	if approved.BrowserTokenHash != "" {
		s.storeOAuthHandoff(approved.RequestID, oauthBrowserHandoff{
			code:             code,
			browserTokenHash: approved.BrowserTokenHash,
			redirectURI:      approved.RedirectURI,
			state:            approved.State,
			expiresAt:        codeExpiresAt,
		}, now)
	}
	s.record(ctx, "", "client", "", "inbound_mcp.oauth.authorize_approved", approved.RequestID, map[string]any{
		"clientId":            approved.ClientID,
		"approvedScopes":      stringSliceToAny(approved.ApprovedScopes),
		"allowedSessionCount": len(req.GetAllowedSessionIds()),
		"egressGranted":       req.GetEgressGranted(),
		"redirectHost":        callbackHost(approved.RedirectURI),
	})
	return &turingv1.ApproveInboundMcpOAuthRequestResponse{
		Request:           oauthRequestToProto(approved),
		AuthorizationCode: code,
		CallbackUrl:       callbackURL,
	}, nil
}

func (s *Server) DenyInboundMcpOAuthRequest(
	ctx context.Context,
	req *turingv1.DenyInboundMcpOAuthRequestRequest,
) (*turingv1.InboundMcpOAuthRequest, error) {
	if req == nil || strings.TrimSpace(req.GetRequestId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "request_id is required")
	}
	denied, err := s.repo.DenyInboundMCPOAuthAuthRequest(ctx, strings.TrimSpace(req.GetRequestId()), s.now().UTC())
	if err != nil {
		return nil, mapInboundMCPError(err, "deny inbound MCP OAuth request failed")
	}
	s.deleteOAuthHandoff(denied.RequestID)
	s.record(ctx, "", "client", "", "inbound_mcp.oauth.authorize_denied", denied.RequestID, map[string]any{
		"clientId":     denied.ClientID,
		"redirectHost": callbackHost(denied.RedirectURI),
	})
	return oauthRequestToProto(denied), nil
}

func (s *Server) PurgeExpired(ctx context.Context) error {
	now := s.now().UTC()
	s.purgeExpiredOAuthHandoffs(now)
	return s.repo.PurgeExpiredInboundBridgeState(ctx, now)
}

func (s *Server) SetHTTPClient(client *http.Client) {
	s.httpClientMu.Lock()
	defer s.httpClientMu.Unlock()
	if client == nil {
		s.httpClient = webhooksign.NewSafeHTTPClient(nil, defaultOutboundTimeout)
		return
	}
	s.httpClient = backendegress.NoRedirectClient(client)
}

func (s *Server) SetEmbedder(embedder embeddings.Embedder) {
	s.embedderMu.Lock()
	s.embedder = embedder
	s.embedderMu.Unlock()
}

func (s *Server) getEmbedder() embeddings.Embedder {
	s.embedderMu.RLock()
	embedder := s.embedder
	s.embedderMu.RUnlock()
	return embedder
}

func (s *Server) SetTeamProvider(team TeamProvider) {
	s.teamMu.Lock()
	s.team = team
	s.teamMu.Unlock()
}

func (s *Server) getTeamProvider() TeamProvider {
	s.teamMu.RLock()
	team := s.team
	s.teamMu.RUnlock()
	return team
}

func (s *Server) outboundHTTPClient() *http.Client {
	s.httpClientMu.RLock()
	client := s.httpClient
	s.httpClientMu.RUnlock()
	return client
}

func (s *Server) isAllowedOrigin(origin string) bool {
	normalized := normalizeOrigin(origin)
	if normalized == "" || normalized == "*" {
		return false
	}
	_, ok := s.allowedOrigins[normalized]
	return ok
}

func normalizeOrigin(origin string) string {
	trimmed := strings.TrimSpace(origin)
	if trimmed == "" {
		return ""
	}
	return strings.ToLower(trimmed)
}

func (s *Server) invalidateVerificationCacheForClient(clientID string) {
	s.verifyMu.Lock()
	defer s.verifyMu.Unlock()
	for key := range s.verifyCache {
		if key.clientID == clientID {
			delete(s.verifyCache, key)
		}
	}
}

func (s *Server) invalidateVerificationCacheForURL(clientID, canonicalURL string) {
	s.verifyMu.Lock()
	defer s.verifyMu.Unlock()
	for key := range s.verifyCache {
		if key.clientID == clientID && key.canonicalURL == canonicalURL {
			delete(s.verifyCache, key)
		}
	}
}

func (s *Server) isVerificationCached(key verifyCacheKey, now time.Time) bool {
	s.verifyMu.Lock()
	defer s.verifyMu.Unlock()
	expiresAt, ok := s.verifyCache[key]
	if !ok {
		return false
	}
	if !now.Before(expiresAt) {
		delete(s.verifyCache, key)
		return false
	}
	return true
}

func (s *Server) cacheVerification(key verifyCacheKey, now time.Time) {
	s.verifyMu.Lock()
	defer s.verifyMu.Unlock()
	for existingKey, exp := range s.verifyCache {
		if !now.Before(exp) {
			delete(s.verifyCache, existingKey)
		}
	}
	if len(s.verifyCache) >= maxVerificationCacheEntries {
		for existingKey := range s.verifyCache {
			delete(s.verifyCache, existingKey)
			break
		}
	}
	s.verifyCache[key] = now.Add(s.verificationCacheTTL)
}

func (s *Server) record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	baseCtx := ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(baseCtx), 5*time.Second)
	defer cancel()
	if err := s.audit.Record(auditCtx, correlationID, actorType, actorID, action, target, payload); err != nil {
		log.Printf("record %s for %s: %v", action, target, err)
	}
}

func (s *Server) recordStrict(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error {
	if s.audit == nil {
		return errors.New("audit recorder is not configured")
	}
	baseCtx := ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(baseCtx), 5*time.Second)
	defer cancel()
	return s.audit.Record(auditCtx, correlationID, actorType, actorID, action, target, payload)
}

func stringSliceToAny(items []string) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}
	return out
}

func mintBearerToken() (string, error) {
	return mintPrefixedToken(bearerTokenPrefix, bearerTokenEntropyBytes)
}

func mintPrefixedToken(prefix string, entropyBytes int) (string, error) {
	raw := make([]byte, entropyBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func tokenHint(token string) string {
	const revealed = 4
	runes := []rune(token)
	if len(runes) < 12 {
		return "••••••••"
	}
	return "••••••••" + string(runes[len(runes)-revealed:])
}

func scopesFromProto(scopes []turingv1.InboundMcpScope) ([]string, error) {
	if len(scopes) == 0 {
		return []string{}, nil
	}
	out := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		switch scope {
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ:
			out = append(out, repository.InboundMCPScopeMemoryRead)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE:
			out = append(out, repository.InboundMCPScopeMemoryPropose)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT:
			out = append(out, repository.InboundMCPScopeTasksSubmit)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ:
			out = append(out, repository.InboundMCPScopeTasksRead)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE:
			out = append(out, repository.InboundMCPScopeEventsSubscribe)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ:
			out = append(out, repository.InboundMCPScopeTeamRead)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE:
			out = append(out, repository.InboundMCPScopeTeamDelegate)
		case turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ:
			out = append(out, repository.InboundMCPScopeMemoryTracesRead)
		default:
			return nil, status.Error(codes.InvalidArgument, "inbound MCP scope is invalid")
		}
	}
	return out, nil
}

func scopeToProto(scope string) turingv1.InboundMcpScope {
	switch scope {
	case repository.InboundMCPScopeMemoryRead:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ
	case repository.InboundMCPScopeMemoryPropose:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE
	case repository.InboundMCPScopeTasksSubmit:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT
	case repository.InboundMCPScopeTasksRead:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ
	case repository.InboundMCPScopeEventsSubscribe:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE
	case repository.InboundMCPScopeTeamRead:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ
	case repository.InboundMCPScopeTeamDelegate:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE
	case repository.InboundMCPScopeMemoryTracesRead:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ
	default:
		return turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_UNSPECIFIED
	}
}

func clientStatusToProto(value string) turingv1.InboundMcpClientStatus {
	switch value {
	case repository.InboundMCPClientStatusActive:
		return turingv1.InboundMcpClientStatus_INBOUND_MCP_CLIENT_STATUS_ACTIVE
	case repository.InboundMCPClientStatusRevoked:
		return turingv1.InboundMcpClientStatus_INBOUND_MCP_CLIENT_STATUS_REVOKED
	default:
		return turingv1.InboundMcpClientStatus_INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED
	}
}

func subscriptionStatusToProto(value string) turingv1.InboundMcpSubscriptionStatus {
	switch value {
	case repository.InboundMCPSubscriptionStatusActive:
		return turingv1.InboundMcpSubscriptionStatus_INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE
	case repository.InboundMCPSubscriptionStatusRevoked:
		return turingv1.InboundMcpSubscriptionStatus_INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED
	default:
		return turingv1.InboundMcpSubscriptionStatus_INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED
	}
}

func authModeToProto(value string) turingv1.InboundMcpAuthMode {
	switch value {
	case repository.InboundMCPAuthModeBearer:
		return turingv1.InboundMcpAuthMode_INBOUND_MCP_AUTH_MODE_BEARER
	case repository.InboundMCPAuthModeOAuthPublic:
		return turingv1.InboundMcpAuthMode_INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC
	case repository.InboundMCPAuthModeOAuthConfidential:
		return turingv1.InboundMcpAuthMode_INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL
	default:
		return turingv1.InboundMcpAuthMode_INBOUND_MCP_AUTH_MODE_UNSPECIFIED
	}
}

func oauthRequestStatusToProto(value string) turingv1.InboundMcpOAuthRequestStatus {
	switch value {
	case repository.InboundMCPOAuthRequestPending:
		return turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING
	case repository.InboundMCPOAuthRequestApproved:
		return turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED
	case repository.InboundMCPOAuthRequestDenied:
		return turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED
	case repository.InboundMCPOAuthRequestExpired:
		return turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED
	default:
		return turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED
	}
}

func oauthRequestToProto(req repository.InboundMCPOAuthAuthRequest) *turingv1.InboundMcpOAuthRequest {
	reqScopes := make([]turingv1.InboundMcpScope, 0, len(req.RequestedScopes))
	for _, s := range req.RequestedScopes {
		if ps := scopeToProto(s); ps != turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_UNSPECIFIED {
			reqScopes = append(reqScopes, ps)
		}
	}
	appScopes := make([]turingv1.InboundMcpScope, 0, len(req.ApprovedScopes))
	for _, s := range req.ApprovedScopes {
		if ps := scopeToProto(s); ps != turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_UNSPECIFIED {
			appScopes = append(appScopes, ps)
		}
	}
	return &turingv1.InboundMcpOAuthRequest{
		RequestId:       req.RequestID,
		ClientId:        req.ClientID,
		ClientName:      req.ClientName,
		RedirectUri:     req.RedirectURI,
		RequestedScopes: reqScopes,
		ApprovedScopes:  appScopes,
		Resource:        req.Resource,
		Status:          oauthRequestStatusToProto(req.Status),
		ExpiresAt:       parseTimestamp(req.ExpiresAt),
		DecidedAt:       parseTimestamp(req.DecidedAt),
		CreatedAt:       parseTimestamp(req.CreatedAt),
	}
}

func clientToProto(client repository.InboundMCPClient) *turingv1.InboundMcpClient {
	scopes := make([]turingv1.InboundMcpScope, 0, len(client.Scopes))
	for _, scope := range client.Scopes {
		if protoScope := scopeToProto(scope); protoScope != turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_UNSPECIFIED {
			scopes = append(scopes, protoScope)
		}
	}
	return &turingv1.InboundMcpClient{
		ClientId:                client.ClientID,
		Name:                    client.Name,
		TokenHint:               client.TokenHint,
		Scopes:                  scopes,
		AllowedSessionIds:       append([]string(nil), client.AllowedSessionIDs...),
		Status:                  clientStatusToProto(client.Status),
		CreatedAt:               parseTimestamp(client.CreatedAt),
		UpdatedAt:               parseTimestamp(client.UpdatedAt),
		RevokedAt:               parseTimestamp(client.RevokedAt),
		LastUsedAt:              parseTimestamp(client.LastUsedAt),
		ActiveSubscriptionCount: int32(client.ActiveSubscriptionCount),
		AuthMode:                authModeToProto(client.AuthMode),
		RedirectUris:            append([]string(nil), client.RedirectURIs...),
		EgressGranted:           client.EgressGranted,
		MaxResponseBytes:        int32(client.MaxResponseBytes),
		AllowedTools:            append([]string(nil), client.AllowedTools...),
		HostProfile:             client.HostProfile,
	}
}

func subscriptionToProto(sub repository.InboundMCPEventSubscription) *turingv1.InboundMcpEventSubscription {
	return &turingv1.InboundMcpEventSubscription{
		SubscriptionId: sub.SubscriptionID,
		ClientId:       sub.ClientID,
		EventName:      sub.EventName,
		CallbackUrl:    redactCallbackURL(sub.CallbackURL),
		Status:         subscriptionStatusToProto(sub.Status),
		ExpiresAt:      parseTimestamp(sub.ExpiresAt),
		CreatedAt:      parseTimestamp(sub.CreatedAt),
		UpdatedAt:      parseTimestamp(sub.UpdatedAt),
	}
}

func redactCallbackURL(raw string) string {
	if parsed, err := webhooksign.ParseWebhookURL(raw, true); err == nil {
		return parsed.RedactedDisplay
	}
	if idx := strings.IndexAny(raw, "?#"); idx >= 0 {
		return raw[:idx]
	}
	return raw
}

func callbackHost(raw string) string {
	if parsed, err := webhooksign.ParseWebhookURL(raw, true); err == nil {
		return parsed.Host
	}
	return ""
}

func parseTimestamp(value string) *timestamppb.Timestamp {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}

func mapInboundMCPError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrInboundMCPClientNotFound),
		errors.Is(err, repository.ErrInboundMCPOAuthRequestNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrInboundMCPClientNameTaken):
		return status.Error(codes.AlreadyExists, "an inbound MCP client with that name already exists")
	case errors.Is(err, repository.ErrInboundMCPClientNameInvalid),
		errors.Is(err, repository.ErrInboundMCPScopeInvalid),
		errors.Is(err, repository.ErrInboundMCPAllowedSessionsInvalid),
		errors.Is(err, repository.ErrInboundMCPAllowedToolsInvalid),
		errors.Is(err, repository.ErrInboundMCPRedirectURIInvalid),
		errors.Is(err, repository.ErrInboundMCPMaxRespBytesInvalid),
		errors.Is(err, repository.ErrInboundMCPEventNameInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrInboundMCPClientRevoked),
		errors.Is(err, repository.ErrInboundMCPOAuthClientNoStaticBearer),
		errors.Is(err, repository.ErrInboundMCPSubscriptionCapReached),
		errors.Is(err, repository.ErrInboundMCPOAuthRequestNotPending),
		errors.Is(err, repository.ErrInboundMCPOAuthRequestExpired),
		errors.Is(err, repository.ErrInboundMCPOAuthPendingCapReached),
		errors.Is(err, repository.ErrInboundMCPOAuthClientCapReached):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrInboundMCPSubscriptionNotFound):
		return status.Error(codes.NotFound, "inbound MCP event subscription not found")
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func truncateUTF8Bytes(value string, maxBytes int) (string, bool) {
	if maxBytes <= 0 {
		return "", len(value) > 0
	}
	if len(value) <= maxBytes {
		return value, false
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut], true
}
