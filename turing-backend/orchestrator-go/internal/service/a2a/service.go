// Package a2a owns the outbound Agent2Agent (A2A v1.0) peer registry and
// orchestrator-governed tool dispatch (A2A-001).
//
// Invariants:
//   - Credentials are write-only, sealed at rest with secretbox.Sealer bound to
//     the immutable peer id, never echoed, and redacted from results/errors.
//   - All outbound HTTP traffic uses strict HTTPS, SSRF-safe public-address
//     pinning, no redirects, A2A-Version: 1.0, and bounded response sizes.
//   - Agent Cards and task responses are treated strictly as untrusted data;
//     responses are wrapped with egress.FrameRetrievedContent before returning
//     to any model.
//   - No peer inherits Turing's memory, tools, approvals, or session consent.
package a2a

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const unconfiguredReason = "credential encryption key is not configured (set TURING_INTEGRATION_KEY in turing-backend/.env)"

type AuditRecorder interface {
	Record(ctx context.Context, requestID string, actorType string, actorID string, action string, target string, payload map[string]any) error
}

type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID string, runID string, serverName string, serverID string, toolName string, args map[string]any) error
}

type RegistryChangeNotifier interface {
	NotifyMCPRegistryChanged(context.Context) error
}

type Server struct {
	repo            *repository.Repository
	sealer          *secretbox.Sealer
	audit           AuditRecorder
	approvals       ApprovalEnforcer
	registryChanged RegistryChangeNotifier
	httpClient      *http.Client
	pollInterval    time.Duration

	clientMu     sync.Mutex
	remoteClient *http.Client

	peerLocksMu sync.Mutex
	peerLocks   map[string]*sync.RWMutex
}

func New(repo *repository.Repository, sealer *secretbox.Sealer, audit AuditRecorder) *Server {
	return &Server{
		repo:         repo,
		sealer:       sealer,
		audit:        audit,
		pollInterval: defaultPollInterval,
		peerLocks:    make(map[string]*sync.RWMutex),
	}
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer) { s.approvals = enforcer }
func (s *Server) SetRegistryChangeNotifier(notifier RegistryChangeNotifier) {
	s.registryChanged = notifier
}
func (s *Server) SetHTTPClient(client *http.Client) { s.httpClient = client }
func (s *Server) SetPollInterval(d time.Duration)   { s.pollInterval = d }

func (s *Server) lockForPeer(peerID string) *sync.RWMutex {
	s.peerLocksMu.Lock()
	defer s.peerLocksMu.Unlock()
	if s.peerLocks == nil {
		s.peerLocks = make(map[string]*sync.RWMutex)
	}
	lock, ok := s.peerLocks[peerID]
	if !ok {
		lock = &sync.RWMutex{}
		s.peerLocks[peerID] = lock
	}
	return lock
}

func (s *Server) dropPeerLock(peerID string) {
	s.peerLocksMu.Lock()
	delete(s.peerLocks, peerID)
	s.peerLocksMu.Unlock()
}

func (s *Server) RegisterA2APeer(ctx context.Context, req *turingv1.RegisterA2APeerRequest) (*turingv1.A2APeer, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if !req.GetConsentAcknowledged() {
		return nil, status.Error(codes.FailedPrecondition, "explicit consent is required before contacting and registering an A2A peer")
	}
	name, err := repository.ValidateA2APeerName(req.GetName())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	baseEndpoint, err := parseA2AEndpoint(req.GetBaseUrl())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	authScheme, authHeader, err := parseAuthConfig(req.GetAuthScheme(), req.GetAuthHeader(), req.GetCredential())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	var secret []byte
	var ciphertext []byte
	var hint string
	peerID := ids.New("a2a")
	if authScheme != "none" {
		if s.sealer == nil {
			return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
		}
		secret = []byte(req.GetCredential())
		defer zeroBytes(secret)
		ciphertext, err = s.sealer.Seal(secret, []byte(peerID))
		if err != nil {
			return nil, status.Error(codes.Internal, "seal A2A peer credential failed")
		}
		hint = credentialHint(req.GetCredential())
	}

	// Verify the name is free before contacting any remote peer so duplicate
	// registrations never trigger outbound traffic.
	if _, existingErr := s.repo.GetA2APeerByName(ctx, name); existingErr == nil {
		return nil, status.Error(codes.AlreadyExists, repository.ErrA2APeerNameTaken.Error())
	} else if !errors.Is(existingErr, repository.ErrA2APeerNotFound) {
		return nil, status.Error(codes.Internal, "check A2A peer name failed")
	}

	card, err := s.fetchAgentCard(ctx, baseEndpoint, peerAuth{
		scheme: authScheme,
		header: authHeader,
		secret: secret,
	})
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "fetch A2A Agent Card failed: "+err.Error())
	}
	if err := repository.ValidateA2APeerEgress(repository.A2APeerEgress{
		PeerID:       peerID,
		PeerName:     name,
		DisplayName:  repository.A2AEgressDisplayName(card.DisplayName, peerID),
		Endpoint:     card.InterfaceURL,
		EndpointHost: card.EndpointHost,
		ToolName:     repository.A2AToolName(name),
	}); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	checkedAt := repository.FormatTimestamp(time.Now().UTC())
	// Registered peers start disabled so fetching an Agent Card never exposes
	// a new outbound tool until the user explicitly enables the peer.
	created, err := s.repo.CreateA2APeer(ctx, repository.A2APeerRecord{
		PeerID:               peerID,
		Name:                 name,
		DisplayName:          card.DisplayName,
		BaseURL:              baseEndpoint.Canonical,
		InterfaceURL:         card.InterfaceURL,
		EndpointHost:         card.EndpointHost,
		Description:          card.Description,
		Version:              card.Version,
		ProtocolVersion:      card.ProtocolVersion,
		CardSHA256:           card.CardSHA256,
		Skills:               card.Skills,
		AuthScheme:           authScheme,
		AuthHeader:           authHeader,
		CredentialCiphertext: ciphertext,
		CredentialHint:       hint,
		Enabled:              false,
		Liveness:             "up",
		StatusMessage:        "",
		LastCheckedAt:        checkedAt,
	})
	if err != nil {
		return nil, mapRepoError(err, "register A2A peer failed")
	}
	s.notifyChanged(ctx)
	s.recordAudit(ctx, "a2a.peer.registered", created.PeerID, map[string]any{
		"name":         created.Name,
		"endpointHost": created.EndpointHost,
		"authScheme":   created.AuthScheme,
		"cardSha256":   created.CardSHA256,
	})
	return s.toProto(ctx, created), nil
}

func (s *Server) ListA2APeers(ctx context.Context, _ *turingv1.ListA2APeersRequest) (*turingv1.ListA2APeersResponse, error) {
	peers, err := s.repo.ListA2APeers(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list A2A peers failed")
	}
	converted := make([]*turingv1.A2APeer, 0, len(peers))
	for _, peer := range peers {
		converted = append(converted, s.toProto(ctx, peer))
	}
	reason := ""
	if s.sealer == nil {
		reason = unconfiguredReason
	}
	return &turingv1.ListA2APeersResponse{
		Peers:                       converted,
		CredentialStorageConfigured: s.sealer != nil,
		StorageUnconfiguredReason:   reason,
	}, nil
}

func (s *Server) GetA2APeer(ctx context.Context, req *turingv1.GetA2APeerRequest) (*turingv1.A2APeer, error) {
	if req == nil || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	peer, err := s.repo.GetA2APeer(ctx, req.GetPeerId())
	if err != nil {
		return nil, mapRepoError(err, "read A2A peer failed")
	}
	return s.toProto(ctx, peer), nil
}

func (s *Server) SetA2APeerEnabled(ctx context.Context, req *turingv1.SetA2APeerEnabledRequest) (*turingv1.A2APeer, error) {
	if req == nil || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	// Disabling never contacts the remote peer.
	peer, err := s.repo.SetA2APeerEnabled(ctx, req.GetPeerId(), req.GetEnabled())
	if err != nil {
		return nil, mapRepoError(err, "update A2A peer failed")
	}
	s.notifyChanged(ctx)
	action := "a2a.peer.disabled"
	if req.GetEnabled() {
		action = "a2a.peer.enabled"
	}
	s.recordAudit(ctx, action, peer.PeerID, map[string]any{
		"name":         peer.Name,
		"endpointHost": peer.EndpointHost,
		"enabled":      peer.Enabled,
	})
	return s.toProto(ctx, peer), nil
}

func (s *Server) RefreshA2APeerCard(ctx context.Context, req *turingv1.RefreshA2APeerCardRequest) (*turingv1.A2APeer, error) {
	if req == nil || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	lock := s.lockForPeer(req.GetPeerId())
	lock.RLock()
	peer, err := s.repo.GetA2APeer(ctx, req.GetPeerId())
	if err != nil {
		lock.RUnlock()
		return nil, mapRepoError(err, "read A2A peer failed")
	}
	baseEndpoint, parseErr := parseA2AEndpoint(peer.BaseURL)
	if parseErr != nil {
		lock.RUnlock()
		return nil, status.Error(codes.FailedPrecondition, parseErr.Error())
	}
	secret, unsealErr := s.openPeerSecret(peer)
	lock.RUnlock()
	if unsealErr != nil {
		return nil, unsealErr
	}
	defer zeroBytes(secret)

	card, fetchErr := s.fetchAgentCard(ctx, baseEndpoint, peerAuth{
		scheme: peer.AuthScheme,
		header: peer.AuthHeader,
		secret: secret,
	})
	if fetchErr != nil {
		_, _ = s.repo.UpdateA2APeerLiveness(ctx, peer.PeerID, "down", fetchErr.Error())
		return nil, status.Error(codes.Unavailable, "refresh A2A Agent Card failed: "+fetchErr.Error())
	}
	if err := repository.ValidateA2APeerEgress(repository.A2APeerEgress{
		PeerID:       peer.PeerID,
		PeerName:     peer.Name,
		DisplayName:  repository.A2AEgressDisplayName(card.DisplayName, peer.PeerID),
		Endpoint:     card.InterfaceURL,
		EndpointHost: card.EndpointHost,
		ToolName:     repository.A2AToolName(peer.Name),
	}); err != nil {
		_, _ = s.repo.UpdateA2APeerLiveness(ctx, peer.PeerID, "down", err.Error())
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	updated, err := s.repo.UpdateA2APeerCard(ctx, peer.PeerID, repository.A2APeerCardUpdate{
		DisplayName:     card.DisplayName,
		InterfaceURL:    card.InterfaceURL,
		EndpointHost:    card.EndpointHost,
		Description:     card.Description,
		Version:         card.Version,
		ProtocolVersion: card.ProtocolVersion,
		CardSHA256:      card.CardSHA256,
		Skills:          card.Skills,
		Liveness:        "up",
		StatusMessage:   "",
		CheckedAt:       repository.FormatTimestamp(time.Now().UTC()),
	})
	if err != nil {
		return nil, mapRepoError(err, "update A2A peer card failed")
	}
	s.notifyChanged(ctx)
	s.recordAudit(ctx, "a2a.peer.card_refreshed", updated.PeerID, map[string]any{
		"name":         updated.Name,
		"endpointHost": updated.EndpointHost,
		"cardSha256":   updated.CardSHA256,
	})
	return s.toProto(ctx, updated), nil
}

func (s *Server) RotateA2APeerCredential(ctx context.Context, req *turingv1.RotateA2APeerCredentialRequest) (*turingv1.A2APeer, error) {
	if req == nil || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	authScheme, authHeader, err := parseAuthConfig(req.GetAuthScheme(), req.GetAuthHeader(), req.GetCredential())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	lock := s.lockForPeer(req.GetPeerId())
	lock.Lock()
	defer lock.Unlock()

	peer, err := s.repo.GetA2APeer(ctx, req.GetPeerId())
	if err != nil {
		return nil, mapRepoError(err, "read A2A peer failed")
	}
	var ciphertext []byte
	var hint string
	if authScheme != "none" {
		if s.sealer == nil {
			return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
		}
		secret := []byte(req.GetCredential())
		defer zeroBytes(secret)
		ciphertext, err = s.sealer.Seal(secret, []byte(peer.PeerID))
		if err != nil {
			return nil, status.Error(codes.Internal, "seal A2A peer credential failed")
		}
		hint = credentialHint(req.GetCredential())
	}
	updated, err := s.repo.UpdateA2APeerCredential(ctx, peer.PeerID, authScheme, authHeader, ciphertext, hint)
	if err != nil {
		return nil, mapRepoError(err, "rotate A2A peer credential failed")
	}
	s.notifyChanged(ctx)
	action := "a2a.peer.credential_rotated"
	if authScheme == "none" {
		action = "a2a.peer.credential_cleared"
	}
	s.recordAudit(ctx, action, updated.PeerID, map[string]any{
		"name":                 updated.Name,
		"authScheme":           updated.AuthScheme,
		"credentialConfigured": authScheme != "none",
	})
	return s.toProto(ctx, updated), nil
}

func (s *Server) DeleteA2APeer(ctx context.Context, req *turingv1.DeleteA2APeerRequest) (*turingv1.DeleteA2APeerResponse, error) {
	if req == nil || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	lock := s.lockForPeer(req.GetPeerId())
	lock.Lock()
	name, err := s.repo.DeleteA2APeer(ctx, req.GetPeerId())
	lock.Unlock()
	if err != nil {
		return nil, mapRepoError(err, "delete A2A peer failed")
	}
	s.dropPeerLock(req.GetPeerId())
	s.notifyChanged(ctx)
	s.recordAudit(ctx, "a2a.peer.deleted", req.GetPeerId(), map[string]any{
		"name": name,
	})
	return &turingv1.DeleteA2APeerResponse{}, nil
}

func (s *Server) openPeerSecret(peer repository.A2APeerRecord) ([]byte, error) {
	if peer.AuthScheme == "none" {
		return nil, nil
	}
	if len(peer.CredentialCiphertext) == 0 {
		return nil, status.Error(codes.FailedPrecondition, "A2A peer credential is missing; rotate its credential")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	if !s.sealer.SealedWithThisKey(peer.CredentialCiphertext) {
		return nil, status.Error(codes.FailedPrecondition, "A2A peer credential is unreadable; rotate its credential")
	}
	secret, err := s.sealer.Open(peer.CredentialCiphertext, []byte(peer.PeerID))
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "A2A peer credential is unreadable; rotate its credential")
	}
	return secret, nil
}

func (s *Server) credentialUnreadable(peer repository.A2APeerRecord) bool {
	if peer.AuthScheme == "none" {
		return false
	}
	if len(peer.CredentialCiphertext) == 0 || s.sealer == nil {
		return true
	}
	return !s.sealer.SealedWithThisKey(peer.CredentialCiphertext)
}

func (s *Server) toProto(ctx context.Context, peer repository.A2APeerRecord) *turingv1.A2APeer {
	toolName := repository.A2AToolName(peer.Name)
	policy := string(toolpolicy.PolicyApprovalRequired)
	if stored, found, err := s.repo.PseudoServerToolPolicy(ctx, repository.A2AServerName, toolName); err == nil && found {
		policy = stored
	}
	skills := make([]*turingv1.A2APeerSkill, len(peer.Skills))
	for index, skill := range peer.Skills {
		skills[index] = &turingv1.A2APeerSkill{
			Id:          skill.ID,
			Name:        skill.Name,
			Description: skill.Description,
			Tags:        append([]string(nil), skill.Tags...),
		}
	}
	return &turingv1.A2APeer{
		PeerId:               peer.PeerID,
		Name:                 peer.Name,
		DisplayName:          peer.DisplayName,
		BaseUrl:              peer.BaseURL,
		InterfaceUrl:         peer.InterfaceURL,
		EndpointHost:         peer.EndpointHost,
		Description:          peer.Description,
		Version:              peer.Version,
		ProtocolVersion:      peer.ProtocolVersion,
		CardSha256:           peer.CardSHA256,
		Skills:               skills,
		AuthScheme:           authSchemeToProto(peer.AuthScheme),
		AuthHeader:           peer.AuthHeader,
		CredentialHint:       peer.CredentialHint,
		CredentialUnreadable: s.credentialUnreadable(peer),
		Enabled:              peer.Enabled,
		Liveness:             livenessToProto(peer.Liveness),
		StatusMessage:        peer.StatusMessage,
		ToolName:             toolName,
		ToolPolicy:           toolpolicy.ProtoFor(policy),
		LastCheckedAt:        parseTimestamp(peer.LastCheckedAt),
		CreatedAt:            parseTimestamp(peer.CreatedAt),
		UpdatedAt:            parseTimestamp(peer.UpdatedAt),
	}
}

func parseAuthConfig(scheme turingv1.A2AAuthScheme, rawHeader string, credential string) (string, string, error) {
	switch scheme {
	case turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_UNSPECIFIED, turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_NONE:
		if credential != "" {
			return "", "", errors.New("credential must be empty when auth_scheme is none")
		}
		return "none", "", nil
	case turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_BEARER:
		if err := validateCredential(credential); err != nil {
			return "", "", err
		}
		return "bearer", "", nil
	case turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_API_KEY:
		header, err := validateAuthHeader(rawHeader)
		if err != nil {
			return "", "", err
		}
		if err := validateCredential(credential); err != nil {
			return "", "", err
		}
		return "api_key", header, nil
	default:
		return "", "", errors.New("unsupported A2A auth scheme")
	}
}

func authSchemeToProto(scheme string) turingv1.A2AAuthScheme {
	switch scheme {
	case "none":
		return turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_NONE
	case "bearer":
		return turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_BEARER
	case "api_key":
		return turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_API_KEY
	default:
		return turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_UNSPECIFIED
	}
}

func livenessToProto(liveness string) turingv1.A2APeerLiveness {
	switch liveness {
	case "up":
		return turingv1.A2APeerLiveness_A2A_PEER_LIVENESS_UP
	case "down":
		return turingv1.A2APeerLiveness_A2A_PEER_LIVENESS_DOWN
	case "unknown":
		return turingv1.A2APeerLiveness_A2A_PEER_LIVENESS_UNKNOWN
	default:
		return turingv1.A2APeerLiveness_A2A_PEER_LIVENESS_UNSPECIFIED
	}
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

func mapRepoError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrA2APeerNotFound):
		return status.Error(codes.NotFound, "A2A peer not found")
	case errors.Is(err, repository.ErrA2APeerNameTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrA2APeerNameInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrA2APeerLimitExceeded):
		return status.Error(codes.ResourceExhausted, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func (s *Server) notifyChanged(ctx context.Context) {
	if s.registryChanged != nil {
		_ = s.registryChanged.NotifyMCPRegistryChanged(context.WithoutCancel(ctx))
	}
}

func (s *Server) recordAudit(ctx context.Context, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, "", "client", "", action, target, payload)
}
