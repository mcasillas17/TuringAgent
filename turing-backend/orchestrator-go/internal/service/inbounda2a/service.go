// Package inbounda2a implements Turing's opt-in loopback inbound A2A v1.0
// server (A2A-002) and its public-only gRPC peer management surface.
package inbounda2a

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultLocalModel          = "qwen2.5:7b"
	defaultTaskHandleTTL       = 24 * time.Hour
	defaultBlockingWaitTimeout = 15 * time.Second
	bearerTokenPrefix          = "ta2a_"
	taskIDPrefix               = "a2atask_"
	bearerTokenEntropyBytes    = 32
	taskIDEntropyBytes         = 24
	maxRateBuckets             = 512
)

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type RunDispatcher interface {
	DispatchPending(context.Context) error
	ValidateRouting(context.Context, repository.RoutingRequirements) error
	RoutableDefaultModel(string, string) string
}

type RunCanceller interface {
	CancelRun(ctx context.Context, runID string, reason string)
}

type Options struct {
	LocalModel          string
	PublicURL           string
	AllowedOrigins      []string
	TaskHandleTTL       time.Duration
	BlockingWaitTimeout time.Duration
	Now                 func() time.Time
}

type Server struct {
	turingv1.UnimplementedInboundA2AServiceServer

	repo                *repository.Repository
	bus                 *events.Bus
	dispatcher          RunDispatcher
	audit               AuditRecorder
	localModel          string
	publicURL           string
	allowedOrigins      map[string]struct{}
	taskHandleTTL       time.Duration
	blockingWaitTimeout time.Duration
	now                 func() time.Time

	rateMu      sync.Mutex
	rateBuckets map[string][]time.Time
}

func New(
	repo *repository.Repository,
	bus *events.Bus,
	dispatcher RunDispatcher,
	audit AuditRecorder,
	opts Options,
) *Server {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	localModel := strings.TrimSpace(opts.LocalModel)
	if localModel == "" {
		localModel = defaultLocalModel
	}
	publicURL := strings.TrimRight(strings.TrimSpace(opts.PublicURL), "/")
	if publicURL == "" {
		publicURL = "http://127.0.0.1:3003"
	}
	allowedOrigins := make(map[string]struct{}, len(opts.AllowedOrigins))
	for _, raw := range opts.AllowedOrigins {
		norm := strings.ToLower(strings.TrimSpace(raw))
		if norm == "" || norm == "*" {
			continue
		}
		allowedOrigins[norm] = struct{}{}
	}
	taskTTL := opts.TaskHandleTTL
	if taskTTL <= 0 {
		taskTTL = defaultTaskHandleTTL
	}
	blockingWait := opts.BlockingWaitTimeout
	if blockingWait <= 0 {
		blockingWait = defaultBlockingWaitTimeout
	}
	return &Server{
		repo:                repo,
		bus:                 bus,
		dispatcher:          dispatcher,
		audit:               audit,
		localModel:          localModel,
		publicURL:           publicURL,
		allowedOrigins:      allowedOrigins,
		taskHandleTTL:       taskTTL,
		blockingWaitTimeout: blockingWait,
		now:                 nowFn,
		rateBuckets:         make(map[string][]time.Time),
	}
}

func (s *Server) CreateInboundA2APeer(ctx context.Context, req *turingv1.CreateInboundA2APeerRequest) (*turingv1.CreateInboundA2APeerResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	scopes, err := scopesFromProto(req.GetScopes())
	if err != nil {
		return nil, err
	}
	token, err := mintToken(bearerTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "mint bearer token failed")
	}
	peer, err := s.repo.CreateInboundA2APeer(ctx, repository.NewInboundA2APeer{
		Name:                 req.GetName(),
		TokenHash:            repository.HashInboundMCPToken(token),
		TokenHint:            tokenHint(token),
		Scopes:               scopes,
		AllowedSessionIDs:    req.GetAllowedSessionIds(),
		AllowedTools:         req.GetAllowedTools(),
		AllowedSkills:        req.GetAllowedSkills(),
		MaxRequestsPerMinute: int(req.GetMaxRequestsPerMinute()),
		MaxResponseBytes:     int(req.GetMaxResponseBytes()),
	})
	if err != nil {
		return nil, mapError(err, "create inbound A2A peer failed")
	}
	s.record(ctx, "", "client", "", "inbound_a2a.peer.created", peer.PeerID, map[string]any{
		"name":                peer.Name,
		"scopes":              stringSliceToAny(peer.Scopes),
		"allowedSessionCount": len(peer.AllowedSessionIDs),
		"allowedToolCount":    len(peer.AllowedTools),
		"allowedSkillCount":   len(peer.AllowedSkills),
		"maxRequestsPerMin":   peer.MaxRequestsPerMinute,
		"maxResponseBytes":    peer.MaxResponseBytes,
	})
	return &turingv1.CreateInboundA2APeerResponse{
		Peer:        peerToProto(peer),
		BearerToken: token,
	}, nil
}

func (s *Server) ListInboundA2APeers(ctx context.Context, _ *turingv1.ListInboundA2APeersRequest) (*turingv1.ListInboundA2APeersResponse, error) {
	peers, err := s.repo.ListInboundA2APeers(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list inbound A2A peers failed")
	}
	resp := &turingv1.ListInboundA2APeersResponse{
		Peers: make([]*turingv1.InboundA2APeer, 0, len(peers)),
	}
	for _, p := range peers {
		resp.Peers = append(resp.Peers, peerToProto(p))
	}
	return resp, nil
}

func (s *Server) GetInboundA2APeer(ctx context.Context, req *turingv1.GetInboundA2APeerRequest) (*turingv1.InboundA2APeer, error) {
	if req == nil || strings.TrimSpace(req.GetPeerId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	peer, err := s.repo.GetInboundA2APeer(ctx, strings.TrimSpace(req.GetPeerId()))
	if err != nil {
		return nil, mapError(err, "get inbound A2A peer failed")
	}
	return peerToProto(peer), nil
}

func (s *Server) UpdateInboundA2APeerPolicy(ctx context.Context, req *turingv1.UpdateInboundA2APeerPolicyRequest) (*turingv1.InboundA2APeer, error) {
	if req == nil || strings.TrimSpace(req.GetPeerId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	scopes, err := scopesFromProto(req.GetScopes())
	if err != nil {
		return nil, err
	}
	peer, err := s.repo.UpdateInboundA2APeerPolicy(ctx, strings.TrimSpace(req.GetPeerId()), repository.UpdateInboundA2APeerPolicyInput{
		Scopes:               scopes,
		AllowedSessionIDs:    req.GetAllowedSessionIds(),
		AllowedTools:         req.GetAllowedTools(),
		AllowedSkills:        req.GetAllowedSkills(),
		MaxRequestsPerMinute: int(req.GetMaxRequestsPerMinute()),
		MaxResponseBytes:     int(req.GetMaxResponseBytes()),
	})
	if err != nil {
		return nil, mapError(err, "update inbound A2A peer policy failed")
	}
	s.record(ctx, "", "client", "", "inbound_a2a.peer.policy_updated", peer.PeerID, map[string]any{
		"name":                peer.Name,
		"scopes":              stringSliceToAny(peer.Scopes),
		"allowedSessionCount": len(peer.AllowedSessionIDs),
		"allowedToolCount":    len(peer.AllowedTools),
		"allowedSkillCount":   len(peer.AllowedSkills),
		"maxRequestsPerMin":   peer.MaxRequestsPerMinute,
		"maxResponseBytes":    peer.MaxResponseBytes,
	})
	return peerToProto(peer), nil
}

func (s *Server) RotateInboundA2APeerToken(ctx context.Context, req *turingv1.RotateInboundA2APeerTokenRequest) (*turingv1.RotateInboundA2APeerTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.GetPeerId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	token, err := mintToken(bearerTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "mint bearer token failed")
	}
	peer, err := s.repo.RotateInboundA2APeerToken(ctx, strings.TrimSpace(req.GetPeerId()), repository.HashInboundMCPToken(token), tokenHint(token))
	if err != nil {
		return nil, mapError(err, "rotate inbound A2A peer token failed")
	}
	s.record(ctx, "", "client", "", "inbound_a2a.peer.token_rotated", peer.PeerID, map[string]any{
		"name": peer.Name,
	})
	return &turingv1.RotateInboundA2APeerTokenResponse{
		Peer:        peerToProto(peer),
		BearerToken: token,
	}, nil
}

func (s *Server) RevokeInboundA2APeer(ctx context.Context, req *turingv1.RevokeInboundA2APeerRequest) (*turingv1.InboundA2APeer, error) {
	if req == nil || strings.TrimSpace(req.GetPeerId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	peer, err := s.repo.RevokeInboundA2APeer(ctx, strings.TrimSpace(req.GetPeerId()))
	if err != nil {
		return nil, mapError(err, "revoke inbound A2A peer failed")
	}
	s.clearPeerRateLimit(peer.PeerID)
	s.record(ctx, "", "client", "", "inbound_a2a.peer.revoked", peer.PeerID, map[string]any{
		"name": peer.Name,
	})
	return peerToProto(peer), nil
}

func (s *Server) DeleteInboundA2APeer(ctx context.Context, req *turingv1.DeleteInboundA2APeerRequest) (*turingv1.DeleteInboundA2APeerResponse, error) {
	if req == nil || strings.TrimSpace(req.GetPeerId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "peer_id is required")
	}
	peerID := strings.TrimSpace(req.GetPeerId())
	peer, err := s.repo.GetInboundA2APeer(ctx, peerID)
	if err != nil {
		return nil, mapError(err, "delete inbound A2A peer failed")
	}
	if err := s.repo.DeleteInboundA2APeer(ctx, peerID); err != nil {
		return nil, mapError(err, "delete inbound A2A peer failed")
	}
	s.clearPeerRateLimit(peerID)
	s.record(ctx, "", "client", "", "inbound_a2a.peer.deleted", peerID, map[string]any{
		"name": peer.Name,
	})
	return &turingv1.DeleteInboundA2APeerResponse{}, nil
}

func (s *Server) isAllowedOrigin(origin string) bool {
	norm := strings.ToLower(strings.TrimSpace(origin))
	if norm == "" || norm == "*" {
		return false
	}
	_, ok := s.allowedOrigins[norm]
	return ok
}

func (s *Server) allowPeerRequest(peerID string, limitPerMinute int, now time.Time) bool {
	if limitPerMinute <= 0 {
		limitPerMinute = repository.DefaultInboundA2ARateLimitRPM
	}
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	cutoff := now.Add(-time.Minute)
	if len(s.rateBuckets) >= maxRateBuckets {
		for k, times := range s.rateBuckets {
			if len(times) == 0 || !times[len(times)-1].After(cutoff) {
				delete(s.rateBuckets, k)
			}
		}
	}
	bucket := s.rateBuckets[peerID]
	kept := bucket[:0]
	for _, ts := range bucket {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= limitPerMinute {
		s.rateBuckets[peerID] = kept
		return false
	}
	s.rateBuckets[peerID] = append(kept, now)
	return true
}

func (s *Server) clearPeerRateLimit(peerID string) {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	delete(s.rateBuckets, peerID)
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

func mintToken(prefix string, entropyBytes int) (string, error) {
	raw := make([]byte, entropyBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func tokenHint(token string) string {
	runes := []rune(token)
	if len(runes) < 12 {
		return "••••••••"
	}
	return "••••••••" + string(runes[len(runes)-4:])
}

func stringSliceToAny(items []string) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}
	return out
}

func scopesFromProto(scopes []turingv1.InboundA2AScope) ([]string, error) {
	if len(scopes) == 0 {
		return []string{}, nil
	}
	out := make([]string, 0, len(scopes))
	for _, sc := range scopes {
		switch sc {
		case turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ:
			out = append(out, repository.InboundA2AScopeCardRead)
		case turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT:
			out = append(out, repository.InboundA2AScopeTasksSubmit)
		case turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ:
			out = append(out, repository.InboundA2AScopeTasksRead)
		case turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL:
			out = append(out, repository.InboundA2AScopeTasksCancel)
		default:
			return nil, status.Error(codes.InvalidArgument, "inbound A2A scope is invalid")
		}
	}
	return out, nil
}

func scopeToProto(scope string) turingv1.InboundA2AScope {
	switch scope {
	case repository.InboundA2AScopeCardRead:
		return turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ
	case repository.InboundA2AScopeTasksSubmit:
		return turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT
	case repository.InboundA2AScopeTasksRead:
		return turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ
	case repository.InboundA2AScopeTasksCancel:
		return turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL
	default:
		return turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_UNSPECIFIED
	}
}

func statusToProto(value string) turingv1.InboundA2APeerStatus {
	switch value {
	case repository.InboundA2APeerStatusActive:
		return turingv1.InboundA2APeerStatus_INBOUND_A2A_PEER_STATUS_ACTIVE
	case repository.InboundA2APeerStatusRevoked:
		return turingv1.InboundA2APeerStatus_INBOUND_A2A_PEER_STATUS_REVOKED
	default:
		return turingv1.InboundA2APeerStatus_INBOUND_A2A_PEER_STATUS_UNSPECIFIED
	}
}

func peerToProto(peer repository.InboundA2APeer) *turingv1.InboundA2APeer {
	scopes := make([]turingv1.InboundA2AScope, 0, len(peer.Scopes))
	for _, sc := range peer.Scopes {
		if ps := scopeToProto(sc); ps != turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_UNSPECIFIED {
			scopes = append(scopes, ps)
		}
	}
	return &turingv1.InboundA2APeer{
		PeerId:               peer.PeerID,
		Name:                 peer.Name,
		TokenHint:            peer.TokenHint,
		Scopes:               scopes,
		AllowedSessionIds:    append([]string(nil), peer.AllowedSessionIDs...),
		AllowedTools:         append([]string(nil), peer.AllowedTools...),
		AllowedSkills:        append([]string(nil), peer.AllowedSkills...),
		MaxRequestsPerMinute: int32(peer.MaxRequestsPerMinute),
		MaxResponseBytes:     int32(peer.MaxResponseBytes),
		Status:               statusToProto(peer.Status),
		CreatedAt:            parseTimestamp(peer.CreatedAt),
		UpdatedAt:            parseTimestamp(peer.UpdatedAt),
		RevokedAt:            parseTimestamp(peer.RevokedAt),
		LastUsedAt:           parseTimestamp(peer.LastUsedAt),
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

func mapError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrInboundA2APeerNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrInboundA2APeerNameTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrInboundA2APeerNameInvalid),
		errors.Is(err, repository.ErrInboundA2AScopeInvalid),
		errors.Is(err, repository.ErrInboundMCPAllowedSessionsInvalid),
		errors.Is(err, repository.ErrInboundMCPAllowedToolsInvalid),
		errors.Is(err, repository.ErrInboundA2AAllowedSkillsInvalid),
		errors.Is(err, repository.ErrInboundA2ARateLimitInvalid),
		errors.Is(err, repository.ErrInboundA2AMaxRespBytesInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrInboundA2APeerRevoked):
		return status.Error(codes.FailedPrecondition, err.Error())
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
