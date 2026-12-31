// Package devices implements per-device cryptographic identity, pairing
// challenges, short-lived scoped credential issuance/rotation, and immediate
// device revocation (SEC-001).
package devices

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// DefaultDeviceTokenTTL is the default lifetime of a short-lived scoped
	// device bearer token.
	DefaultDeviceTokenTTL = 15 * time.Minute
	// DefaultPairingChallengeTTL is the default lifetime of a one-time pairing
	// challenge.
	DefaultPairingChallengeTTL = 5 * time.Minute
	minPairingChallengeTTL     = 30 * time.Second
	maxPairingChallengeTTL     = 15 * time.Minute
	// DefaultRefreshChallengeTTL bounds the single-use Ed25519 refresh nonce.
	DefaultRefreshChallengeTTL = 60 * time.Second

	deviceTokenPrefix   = "tdt_"
	pairingCodePrefix   = "tpc_"
	secretRandomBytes   = 32
	challengeNonceBytes = 32

	maxDisplayNameBytes  = 128
	maxRevokeReasonBytes = 256
	maxIdentifierBytes   = 128
	maxBearerTokenBytes  = 256
	maxPairingCodeBytes  = 256
)

var (
	scopeByProto = map[turingv1.DeviceScope]string{
		turingv1.DeviceScope_DEVICE_SCOPE_READ:           repository.DeviceScopeRead,
		turingv1.DeviceScope_DEVICE_SCOPE_CHAT:           repository.DeviceScopeChat,
		turingv1.DeviceScope_DEVICE_SCOPE_APPROVALS:      repository.DeviceScopeApprovals,
		turingv1.DeviceScope_DEVICE_SCOPE_WORKSPACE:      repository.DeviceScopeWorkspace,
		turingv1.DeviceScope_DEVICE_SCOPE_DEVICES_MANAGE: repository.DeviceScopeDevicesManage,
	}
	protoByScope = map[string]turingv1.DeviceScope{}
)

func init() {
	for protoScope, name := range scopeByProto {
		protoByScope[name] = protoScope
	}
}

// DefaultPairingScopes are granted when a pairing challenge does not specify
// explicit scopes: normal interactive use without workspace-mutation or
// device-management authority.
var DefaultPairingScopes = []string{
	repository.DeviceScopeRead,
	repository.DeviceScopeChat,
	repository.DeviceScopeApprovals,
}

type trackedStream struct {
	deviceID   string
	tokenID    string
	expiresAt  time.Time
	cancel     context.CancelFunc
	terminated atomic.Bool
	timer      *time.Timer
}

type Server struct {
	turingv1.UnimplementedDeviceServiceServer

	repo            *repository.Repository
	failureRecorder auth.FailureRecorder
	tokenTTL        time.Duration
	nowFn           func() time.Time

	streamsMu     sync.Mutex
	activeStreams map[string]map[*trackedStream]struct{}
}

func New(repo *repository.Repository, failureRecorder auth.FailureRecorder) *Server {
	return &Server{
		repo:            repo,
		failureRecorder: failureRecorder,
		tokenTTL:        DefaultDeviceTokenTTL,
		nowFn:           func() time.Time { return time.Now().UTC() },
		activeStreams:   make(map[string]map[*trackedStream]struct{}),
	}
}

// SetTokenTTL overrides the issued short-lived token lifetime. Non-positive
// values restore DefaultDeviceTokenTTL.
func (s *Server) SetTokenTTL(ttl time.Duration) {
	if ttl <= 0 {
		s.tokenTTL = DefaultDeviceTokenTTL
		return
	}
	s.tokenTTL = ttl
}

// SetClock overrides the wall clock (intended for deterministic unit tests).
func (s *Server) SetClock(now func() time.Time) {
	if now == nil {
		s.nowFn = func() time.Time { return time.Now().UTC() }
		return
	}
	s.nowFn = now
}

func (s *Server) now() time.Time {
	return s.nowFn().UTC()
}

// AuthenticateBearer validates a bearer token against paired device
// credentials and checks that the device holds a scope permitting fullMethod.
func (s *Server) AuthenticateBearer(ctx context.Context, token string, fullMethod string) auth.DeviceAuthResult {
	if len(token) == 0 || len(token) > maxBearerTokenBytes || !strings.HasPrefix(token, deviceTokenPrefix) {
		return auth.DeviceAuthResult{
			Status: auth.DeviceAuthUnauthenticated,
			Reason: "token_unknown",
		}
	}
	now := s.now()
	tokenHash := repository.HashDeviceSecret(token)
	authed, err := s.repo.AuthenticateDeviceToken(ctx, tokenHash, now)
	if err != nil {
		reason, isAuthFailure := deviceAuthFailureReason(err)
		if !isAuthFailure {
			return auth.DeviceAuthResult{
				Status: auth.DeviceAuthUnavailable,
				Err:    err,
			}
		}
		return auth.DeviceAuthResult{
			Status: auth.DeviceAuthUnauthenticated,
			Principal: auth.Principal{
				Kind:     auth.PrincipalDevice,
				DeviceID: authed.DeviceID,
				TokenID:  authed.TokenID,
			},
			Reason: reason,
		}
	}

	principal := auth.Principal{
		Kind:      auth.PrincipalDevice,
		DeviceID:  authed.DeviceID,
		TokenID:   authed.TokenID,
		Scopes:    authed.Scopes,
		ExpiresAt: authed.ExpiresAt,
	}
	allowed, mapped := MethodAllowedScopes(fullMethod)
	if !mapped || !HasAnyScope(authed.Scopes, allowed) {
		return auth.DeviceAuthResult{
			Status:    auth.DeviceAuthPermissionDenied,
			Principal: principal,
			Reason:    "scope_denied",
		}
	}
	// Best-effort throttled recency update only after both identity and scope
	// checks pass; a write failure must not lock out a valid request.
	if err := s.repo.TouchDeviceTokenLastSeen(ctx, authed.DeviceID, authed.TokenID, now); err != nil {
		log.Printf("touch device last_seen_at for %s: %v", authed.DeviceID, err)
	}
	return auth.DeviceAuthResult{
		Status:    auth.DeviceAuthOK,
		Principal: principal,
	}
}

// TrackStream registers an open device-authenticated server stream so that
// token expiry, device revocation, or token rotation cancels it immediately.
func (s *Server) TrackStream(parentCtx context.Context, principal auth.Principal) (context.Context, func(), func() bool) {
	streamCtx, cancel := context.WithCancel(parentCtx)
	entry := &trackedStream{
		deviceID:  principal.DeviceID,
		tokenID:   principal.TokenID,
		expiresAt: principal.ExpiresAt,
		cancel:    cancel,
	}

	remaining := principal.ExpiresAt.Sub(s.now())
	if remaining <= 0 {
		entry.terminated.Store(true)
		cancel()
		return streamCtx, func() {}, entry.terminated.Load
	}

	s.streamsMu.Lock()
	byDevice := s.activeStreams[principal.DeviceID]
	if byDevice == nil {
		byDevice = make(map[*trackedStream]struct{})
		s.activeStreams[principal.DeviceID] = byDevice
	}
	byDevice[entry] = struct{}{}
	entry.timer = time.AfterFunc(remaining, func() {
		entry.terminated.Store(true)
		cancel()
	})
	s.streamsMu.Unlock()

	// Re-check durability after registration so a RevokeDevice that committed
	// between AuthenticateBearer and TrackStream cannot leave a live stream.
	if !s.repo.IsDeviceTokenActive(parentCtx, principal.DeviceID, principal.TokenID) {
		entry.terminated.Store(true)
		cancel()
	}

	release := func() {
		s.streamsMu.Lock()
		if entry.timer != nil {
			entry.timer.Stop()
		}
		if set := s.activeStreams[principal.DeviceID]; set != nil {
			delete(set, entry)
			if len(set) == 0 {
				delete(s.activeStreams, principal.DeviceID)
			}
		}
		s.streamsMu.Unlock()
		cancel()
	}
	return streamCtx, release, entry.terminated.Load
}

func (s *Server) terminateDeviceStreams(deviceID string) {
	s.streamsMu.Lock()
	set := s.activeStreams[deviceID]
	delete(s.activeStreams, deviceID)
	entries := make([]*trackedStream, 0, len(set))
	for entry := range set {
		entries = append(entries, entry)
	}
	s.streamsMu.Unlock()
	for _, entry := range entries {
		entry.terminated.Store(true)
		entry.cancel()
	}
}

func (s *Server) terminateOtherTokenStreams(deviceID, keepTokenID string) {
	s.streamsMu.Lock()
	var entries []*trackedStream
	if set := s.activeStreams[deviceID]; set != nil {
		for entry := range set {
			if entry.tokenID != keepTokenID {
				entries = append(entries, entry)
			}
		}
	}
	s.streamsMu.Unlock()
	for _, entry := range entries {
		entry.terminated.Store(true)
		entry.cancel()
	}
}

// SweepExpiredStreams cancels any tracked device streams whose token has
// expired according to the service clock.
func (s *Server) SweepExpiredStreams() {
	now := s.now()
	s.streamsMu.Lock()
	var expired []*trackedStream
	for _, set := range s.activeStreams {
		for entry := range set {
			if !entry.expiresAt.After(now) {
				expired = append(expired, entry)
			}
		}
	}
	s.streamsMu.Unlock()
	for _, entry := range expired {
		entry.terminated.Store(true)
		entry.cancel()
	}
}

func deviceAuthFailureReason(err error) (string, bool) {
	switch {
	case errors.Is(err, repository.ErrDeviceTokenUnknown):
		return "token_unknown", true
	case errors.Is(err, repository.ErrDeviceRevoked):
		return "device_revoked", true
	case errors.Is(err, repository.ErrDeviceTokenRevoked):
		return "token_revoked", true
	case errors.Is(err, repository.ErrDeviceTokenExpired):
		return "token_expired", true
	case errors.Is(err, repository.ErrInvalidDeviceScope):
		return "invalid_scope", true
	default:
		return "", false
	}
}

// CreatePairingChallenge creates a short-lived one-time pairing challenge.
func (s *Server) CreatePairingChallenge(ctx context.Context, req *turingv1.CreatePairingChallengeRequest) (*turingv1.CreatePairingChallengeResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	displayName := strings.TrimSpace(req.GetDisplayName())
	if displayName != "" && !validDisplayText(displayName, maxDisplayNameBytes) {
		return nil, status.Error(codes.InvalidArgument, "display_name is invalid")
	}

	scopes, err := scopesFromProto(req.GetScopes())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if len(scopes) == 0 {
		scopes = append([]string(nil), DefaultPairingScopes...)
	}

	// Prevent privilege escalation: a paired device with DEVICES_MANAGE may
	// never delegate scopes it does not itself hold. Loopback desktop clients
	// retain full owner authority.
	if principal, ok := auth.PrincipalFromContext(ctx); ok && principal.Kind == auth.PrincipalDevice {
		if !HasAllScopes(principal.Scopes, scopes) {
			auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_CreatePairingChallenge_FullMethodName, "device", principal.DeviceID, "scope_escalation")
			return nil, status.Error(codes.PermissionDenied, "device cannot grant scopes it does not hold")
		}
	}

	ttl := DefaultPairingChallengeTTL
	if req.GetTtlSeconds() != 0 {
		requested := time.Duration(req.GetTtlSeconds()) * time.Second
		if requested < minPairingChallengeTTL || requested > maxPairingChallengeTTL {
			return nil, status.Error(codes.InvalidArgument, "ttl_seconds must be between 30 and 900")
		}
		ttl = requested
	}

	rawPairingCode, err := generatePrefixedSecret(pairingCodePrefix)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate pairing code failed")
	}
	nonce, err := generateRandomBytes(challengeNonceBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate challenge nonce failed")
	}

	now := s.now()
	expiresAt := now.Add(ttl)
	challenge, err := s.repo.CreatePairingChallenge(ctx, repository.CreatePairingChallengeInput{
		DisplayName:     displayName,
		Scopes:          scopes,
		PairingCodeHash: repository.HashDeviceSecret(rawPairingCode),
		ChallengeNonce:  nonce,
		Now:             now,
		ExpiresAt:       expiresAt,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "create pairing challenge failed")
	}

	return &turingv1.CreatePairingChallengeResponse{
		ChallengeId:    challenge.ID,
		PairingCode:    rawPairingCode,
		ChallengeNonce: append([]byte(nil), challenge.ChallengeNonce...),
		DisplayName:    challenge.DisplayName,
		Scopes:         scopesToProto(challenge.Scopes),
		ExpiresAt:      timestamppb.New(expiresAt),
	}, nil
}

// CompletePairing verifies the one-time pairing code and Ed25519 signature,
// registers the device, and returns its initial short-lived bearer token once.
func (s *Server) CompletePairing(ctx context.Context, req *turingv1.CompletePairingRequest) (*turingv1.CompletePairingResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	challengeID := strings.TrimSpace(req.GetChallengeId())
	pairingCode := strings.TrimSpace(req.GetPairingCode())
	displayName := strings.TrimSpace(req.GetDisplayName())

	if !validIdentifier(challengeID) {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_CompletePairing_FullMethodName, "client", "", "invalid_challenge")
		return nil, status.Error(codes.InvalidArgument, "challenge_id is required")
	}
	if pairingCode == "" || len(pairingCode) > maxPairingCodeBytes {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_CompletePairing_FullMethodName, "client", "", "invalid_pairing_code")
		return nil, status.Error(codes.Unauthenticated, "pairing verification failed")
	}
	if displayName != "" && !validDisplayText(displayName, maxDisplayNameBytes) {
		return nil, status.Error(codes.InvalidArgument, "display_name is invalid")
	}
	if len(req.GetPublicKey()) != ed25519.PublicKeySize {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_CompletePairing_FullMethodName, "client", "", "invalid_public_key")
		return nil, status.Error(codes.InvalidArgument, "public_key must be a 32-byte Ed25519 public key")
	}
	if len(req.GetSignature()) != ed25519.SignatureSize {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_CompletePairing_FullMethodName, "client", "", "invalid_signature")
		return nil, status.Error(codes.Unauthenticated, "pairing verification failed")
	}

	rawToken, err := generatePrefixedSecret(deviceTokenPrefix)
	if err != nil {
		return nil, status.Error(codes.Internal, "issue device token failed")
	}
	now := s.now()
	tokenExpiresAt := now.Add(s.tokenTTL)

	result, err := s.repo.CompleteDevicePairing(ctx, repository.CompleteDevicePairingInput{
		ChallengeID:     challengeID,
		PairingCodeHash: repository.HashDeviceSecret(pairingCode),
		DisplayName:     displayName,
		PublicKey:       req.GetPublicKey(),
		Signature:       req.GetSignature(),
		TokenHash:       repository.HashDeviceSecret(rawToken),
		Now:             now,
		TokenExpiresAt:  tokenExpiresAt,
	})
	if err != nil {
		return nil, s.mapPairingError(ctx, err)
	}

	deviceProto, err := deviceRecordToProto(result.Device)
	if err != nil {
		return nil, status.Error(codes.Internal, "encode device record failed")
	}
	return &turingv1.CompletePairingResponse{
		Device:         deviceProto,
		AccessToken:    rawToken,
		TokenExpiresAt: timestamppb.New(tokenExpiresAt),
		TokenId:        result.Token.ID,
	}, nil
}

// RequestTokenRefreshChallenge issues a short-lived nonce for an active device
// to sign with its registered Ed25519 private key.
func (s *Server) RequestTokenRefreshChallenge(ctx context.Context, req *turingv1.RequestTokenRefreshChallengeRequest) (*turingv1.RequestTokenRefreshChallengeResponse, error) {
	if req == nil || !validIdentifier(strings.TrimSpace(req.GetDeviceId())) {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RequestTokenRefreshChallenge_FullMethodName, "client", "", "invalid_device_id")
		return nil, status.Error(codes.InvalidArgument, "device_id is required")
	}
	deviceID := strings.TrimSpace(req.GetDeviceId())
	nonce, err := generateRandomBytes(challengeNonceBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh challenge failed")
	}
	now := s.now()
	expiresAt := now.Add(DefaultRefreshChallengeTTL)

	challenge, err := s.repo.CreateTokenRefreshChallenge(ctx, repository.CreateRefreshChallengeInput{
		DeviceID:       deviceID,
		ChallengeNonce: nonce,
		Now:            now,
		ExpiresAt:      expiresAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDeviceRevoked):
			auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RequestTokenRefreshChallenge_FullMethodName, "device", deviceID, "device_revoked")
			return nil, status.Error(codes.Unauthenticated, "device authentication failed")
		case errors.Is(err, repository.ErrDeviceNotFound):
			auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RequestTokenRefreshChallenge_FullMethodName, "client", "", "device_unknown")
			return nil, status.Error(codes.Unauthenticated, "device authentication failed")
		case errors.Is(err, repository.ErrDeviceRefreshChallengeLimit):
			auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RequestTokenRefreshChallenge_FullMethodName, "device", deviceID, "refresh_challenge_limit")
			return nil, status.Error(codes.ResourceExhausted, "too many pending refresh challenges")
		default:
			return nil, status.Error(codes.Internal, "create refresh challenge failed")
		}
	}

	return &turingv1.RequestTokenRefreshChallengeResponse{
		ChallengeId:    challenge.ID,
		ChallengeNonce: append([]byte(nil), challenge.ChallengeNonce...),
		ExpiresAt:      timestamppb.New(expiresAt),
	}, nil
}

// RefreshDeviceToken verifies an active device's Ed25519 signature over its
// refresh challenge and issues a rotated short-lived bearer token.
func (s *Server) RefreshDeviceToken(ctx context.Context, req *turingv1.RefreshDeviceTokenRequest) (*turingv1.RefreshDeviceTokenResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	deviceID := strings.TrimSpace(req.GetDeviceId())
	challengeID := strings.TrimSpace(req.GetChallengeId())
	if !validIdentifier(deviceID) || !validIdentifier(challengeID) {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RefreshDeviceToken_FullMethodName, "client", "", "invalid_refresh_request")
		return nil, status.Error(codes.InvalidArgument, "device_id and challenge_id are required")
	}
	if len(req.GetSignature()) != ed25519.SignatureSize {
		auth.RecordFailure(ctx, s.failureRecorder, turingv1.DeviceService_RefreshDeviceToken_FullMethodName, "device", deviceID, "invalid_signature")
		return nil, status.Error(codes.Unauthenticated, "device authentication failed")
	}

	rawToken, err := generatePrefixedSecret(deviceTokenPrefix)
	if err != nil {
		return nil, status.Error(codes.Internal, "issue device token failed")
	}
	now := s.now()
	tokenExpiresAt := now.Add(s.tokenTTL)

	tokenRecord, err := s.repo.RefreshDeviceToken(ctx, repository.RefreshDeviceTokenInput{
		DeviceID:             deviceID,
		ChallengeID:          challengeID,
		Signature:            req.GetSignature(),
		TokenHash:            repository.HashDeviceSecret(rawToken),
		RevokePreviousTokens: req.GetRevokePreviousTokens(),
		Now:                  now,
		TokenExpiresAt:       tokenExpiresAt,
	})
	if err != nil {
		return nil, s.mapRefreshError(ctx, deviceID, err)
	}
	if req.GetRevokePreviousTokens() {
		s.terminateOtherTokenStreams(deviceID, tokenRecord.ID)
	}

	return &turingv1.RefreshDeviceTokenResponse{
		AccessToken:    rawToken,
		TokenExpiresAt: timestamppb.New(tokenExpiresAt),
		TokenId:        tokenRecord.ID,
		Scopes:         scopesToProto(tokenRecord.Scopes),
	}, nil
}

// ListDevices returns paired devices ordered newest first.
func (s *Server) ListDevices(ctx context.Context, req *turingv1.ListDevicesRequest) (*turingv1.ListDevicesResponse, error) {
	includeRevoked := req != nil && req.GetIncludeRevoked()
	records, err := s.repo.ListDevices(ctx, includeRevoked)
	if err != nil {
		return nil, status.Error(codes.Internal, "list devices failed")
	}
	out := make([]*turingv1.DeviceRecord, 0, len(records))
	for _, record := range records {
		mapped, err := deviceRecordToProto(record)
		if err != nil {
			return nil, status.Error(codes.Internal, "encode device record failed")
		}
		out = append(out, mapped)
	}
	return &turingv1.ListDevicesResponse{Devices: out}, nil
}

// RevokeDevice immediately revokes a paired device and all of its active tokens.
func (s *Server) RevokeDevice(ctx context.Context, req *turingv1.RevokeDeviceRequest) (*turingv1.RevokeDeviceResponse, error) {
	if req == nil || !validIdentifier(strings.TrimSpace(req.GetDeviceId())) {
		return nil, status.Error(codes.InvalidArgument, "device_id is required")
	}
	reason := strings.TrimSpace(req.GetReason())
	if reason != "" && !validDisplayText(reason, maxRevokeReasonBytes) {
		return nil, status.Error(codes.InvalidArgument, "reason is invalid")
	}

	actorType, actorID := auth.ActorFromContext(ctx)
	deviceID := strings.TrimSpace(req.GetDeviceId())
	record, err := s.repo.RevokeDevice(ctx, deviceID, reason, actorType, actorID, s.now())
	if errors.Is(err, repository.ErrDeviceNotFound) {
		return nil, status.Error(codes.NotFound, "device not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "revoke device failed")
	}
	s.terminateDeviceStreams(deviceID)
	mapped, err := deviceRecordToProto(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "encode device record failed")
	}
	return &turingv1.RevokeDeviceResponse{Device: mapped}, nil
}

// PurgeExpired is a maintenance duty that cancels any expired live streams and
// removes aged expired/consumed challenges and aged expired/revoked tokens in
// bounded batches.
func (s *Server) PurgeExpired(ctx context.Context) error {
	s.SweepExpiredStreams()
	_, err := s.repo.PurgeExpiredDeviceAuthState(ctx, s.now())
	return err
}

func (s *Server) mapPairingError(ctx context.Context, err error) error {
	method := turingv1.DeviceService_CompletePairing_FullMethodName
	switch {
	case errors.Is(err, repository.ErrDeviceChallengeNotFound):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "challenge_not_found")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDeviceChallengeExpired):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "challenge_expired")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDeviceChallengeConsumed):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "challenge_consumed")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDeviceChallengeExhausted):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "challenge_exhausted")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDevicePairingCodeInvalid):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "invalid_pairing_code")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDeviceSignatureInvalid):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "invalid_signature")
		return status.Error(codes.Unauthenticated, "pairing verification failed")
	case errors.Is(err, repository.ErrDevicePublicKeyExists):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "duplicate_public_key")
		return status.Error(codes.AlreadyExists, "device public key is already registered")
	case errors.Is(err, repository.ErrDeviceDisplayNameRequired):
		return status.Error(codes.InvalidArgument, "display_name is required")
	default:
		return status.Error(codes.Internal, "complete pairing failed")
	}
}

func (s *Server) mapRefreshError(ctx context.Context, deviceID string, err error) error {
	method := turingv1.DeviceService_RefreshDeviceToken_FullMethodName
	switch {
	case errors.Is(err, repository.ErrDeviceNotFound):
		auth.RecordFailure(ctx, s.failureRecorder, method, "client", "", "device_unknown")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceRevoked):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "device_revoked")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceChallengeNotFound):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "challenge_not_found")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceChallengeExpired):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "challenge_expired")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceChallengeConsumed):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "challenge_consumed")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceChallengeExhausted):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "challenge_exhausted")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	case errors.Is(err, repository.ErrDeviceSignatureInvalid):
		auth.RecordFailure(ctx, s.failureRecorder, method, "device", deviceID, "invalid_signature")
		return status.Error(codes.Unauthenticated, "device authentication failed")
	default:
		return status.Error(codes.Internal, "refresh device token failed")
	}
}

func generateRandomBytes(n int) ([]byte, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func generatePrefixedSecret(prefix string) (string, error) {
	buf, err := generateRandomBytes(secretRandomBytes)
	if err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

func validIdentifier(value string) bool {
	if value == "" || len(value) > maxIdentifierBytes {
		return false
	}
	for _, r := range value {
		if r <= ' ' || r > '~' {
			return false
		}
	}
	return true
}

func validDisplayText(value string, maxBytes int) bool {
	if len(value) > maxBytes || !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if r == 0 || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func scopesFromProto(in []turingv1.DeviceScope) ([]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		name, ok := scopeByProto[s]
		if !ok {
			return nil, errors.New("scopes contains an unknown or unspecified scope")
		}
		out = append(out, name)
	}
	return repository.CanonicalizeDeviceScopes(out)
}

func scopesToProto(in []string) []turingv1.DeviceScope {
	out := make([]turingv1.DeviceScope, 0, len(in))
	for _, s := range in {
		if protoScope, ok := protoByScope[s]; ok {
			out = append(out, protoScope)
		}
	}
	return out
}

func deviceRecordToProto(record repository.DeviceRecord) (*turingv1.DeviceRecord, error) {
	createdAt, err := persisttime.ParseCanonical(record.CreatedAt)
	if err != nil {
		return nil, err
	}
	out := &turingv1.DeviceRecord{
		DeviceId:             record.ID,
		DisplayName:          record.DisplayName,
		PublicKeyFingerprint: record.PublicKeyFingerprint,
		PublicKey:            append([]byte(nil), record.PublicKey...),
		Scopes:               scopesToProto(record.Scopes),
		Status:               deviceStatusToProto(record.Status),
		CreatedAt:            timestamppb.New(createdAt.UTC()),
	}
	if record.LastSeenAt.Valid {
		lastSeen, err := persisttime.ParseCanonical(record.LastSeenAt.String)
		if err != nil {
			return nil, err
		}
		out.LastSeenAt = timestamppb.New(lastSeen.UTC())
	}
	if record.RevokedAt.Valid {
		revokedAt, err := persisttime.ParseCanonical(record.RevokedAt.String)
		if err != nil {
			return nil, err
		}
		out.RevokedAt = timestamppb.New(revokedAt.UTC())
	}
	if record.RevokedReason.Valid {
		out.RevokedReason = record.RevokedReason.String
	}
	return out, nil
}

func deviceStatusToProto(value string) turingv1.DeviceStatus {
	switch value {
	case repository.DeviceStatusActive:
		return turingv1.DeviceStatus_DEVICE_STATUS_ACTIVE
	case repository.DeviceStatusRevoked:
		return turingv1.DeviceStatus_DEVICE_STATUS_REVOKED
	default:
		return turingv1.DeviceStatus_DEVICE_STATUS_UNSPECIFIED
	}
}
