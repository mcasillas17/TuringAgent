// Package channels implements Turing's service-scoped Channel Gateway
// (CHN-000, CHN-001, CHN-002).
//
// Core boundaries:
//   - Split public/internal facets: owners manage bindings and inspect the
//     delivery ledger on the public server; only the dedicated least-privilege
//     `channel-gateway` internal ServiceIdentity may ingest inbound events or
//     poll/report outbound deliveries.
//   - Exact owner-only direct-message bindings: group chats, unbound senders,
//     wrong workspaces, and revoked bindings run NO model and store NO message
//     content, leaving only content-free audit evidence.
//   - MEM-017 sensitivity: channel turns execute with DestinationChannel
//     sensitivity and minimal-context defaults (cross-session recall disabled
//     by default; local_only memory excluded).
//   - Approvals stay strictly in Turing's native app; no channel message can
//     approve a tool call.
package channels

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultLocalModel            = "qwen2.5:7b"
	defaultMaxPayloadBytes       = 3000
	maxInboundChannelTextBytes   = 16 * 1024
	maxChannelTokenBytes         = 4096
	maxSigningSecretBytes        = 512
	defaultInboundRateLimitCount = 20
	defaultInboundRateWindow     = time.Minute
	unconfiguredReason           = "channel bindings are not configured: set TURING_INTEGRATION_KEY in turing-backend/.env (run scripts/init.sh) so channel tokens can be stored sealed"
)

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

type Options struct {
	LocalModel        string
	MaxPayloadBytes   int
	InboundRateLimit  int
	InboundRateWindow time.Duration
	Now               func() time.Time
	OnBindingChanged  func()
}

type Server struct {
	turingv1.UnimplementedChannelServiceServer

	repo                    *repository.Repository
	sealer                  CredentialSealer
	bus                     *events.Bus
	dispatcher              RunDispatcher
	audit                   AuditRecorder
	localModel              string
	maxPayloadBytes         int
	explicitMaxPayloadBytes bool
	inboundRateLimit        int
	inboundRateWindow       time.Duration
	now                     func() time.Time

	changeMu           sync.RWMutex
	onBindingChanged   []func()
	onDeliveryEnqueued []func()

	rateMu           sync.Mutex
	rateBuckets      map[string][]time.Time
	rejectAuditMu    sync.Mutex
	rejectAuditTimes map[string][]time.Time

	watchMu      sync.Mutex
	watchRunning bool
	watchCancel  context.CancelFunc
	watchDone    chan struct{}
}

func New(
	repo *repository.Repository,
	sealer CredentialSealer,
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
	maxPayload := opts.MaxPayloadBytes
	explicitMaxPayload := maxPayload > 0
	if maxPayload <= 0 {
		maxPayload = defaultMaxPayloadBytes
	}
	rateLimit := opts.InboundRateLimit
	if rateLimit <= 0 {
		rateLimit = defaultInboundRateLimitCount
	}
	rateWindow := opts.InboundRateWindow
	if rateWindow <= 0 {
		rateWindow = defaultInboundRateWindow
	}
	var initialBindingListeners []func()
	if opts.OnBindingChanged != nil {
		initialBindingListeners = []func(){opts.OnBindingChanged}
	}
	return &Server{
		repo:                    repo,
		sealer:                  sealer,
		bus:                     bus,
		dispatcher:              dispatcher,
		audit:                   audit,
		localModel:              localModel,
		maxPayloadBytes:         maxPayload,
		explicitMaxPayloadBytes: explicitMaxPayload,
		inboundRateLimit:        rateLimit,
		inboundRateWindow:       rateWindow,
		now:                     nowFn,
		onBindingChanged:        initialBindingListeners,
		rateBuckets:             make(map[string][]time.Time),
		rejectAuditTimes:        make(map[string][]time.Time),
	}
}

func (s *Server) SetOnBindingChanged(fn func()) {
	s.changeMu.Lock()
	if fn == nil {
		s.onBindingChanged = nil
	} else {
		s.onBindingChanged = []func(){fn}
	}
	s.changeMu.Unlock()
}

func (s *Server) AddOnBindingChanged(fn func()) {
	if fn == nil {
		return
	}
	s.changeMu.Lock()
	s.onBindingChanged = append(s.onBindingChanged, fn)
	s.changeMu.Unlock()
}

func (s *Server) SetOnDeliveryEnqueued(fn func()) {
	s.changeMu.Lock()
	if fn == nil {
		s.onDeliveryEnqueued = nil
	} else {
		s.onDeliveryEnqueued = []func(){fn}
	}
	s.changeMu.Unlock()
}

func (s *Server) AddOnDeliveryEnqueued(fn func()) {
	if fn == nil {
		return
	}
	s.changeMu.Lock()
	s.onDeliveryEnqueued = append(s.onDeliveryEnqueued, fn)
	s.changeMu.Unlock()
}

func (s *Server) notifyBindingChanged() {
	s.changeMu.RLock()
	listeners := append([]func(){}, s.onBindingChanged...)
	s.changeMu.RUnlock()
	for _, fn := range listeners {
		if fn != nil {
			fn()
		}
	}
}

func (s *Server) notifyDeliveryEnqueued() {
	s.changeMu.RLock()
	listeners := append([]func(){}, s.onDeliveryEnqueued...)
	s.changeMu.RUnlock()
	for _, fn := range listeners {
		if fn != nil {
			fn()
		}
	}
}

// ListChannelBindings returns all saved bindings without exposing tokens.
func (s *Server) ListChannelBindings(ctx context.Context, _ *turingv1.ListChannelBindingsRequest) (*turingv1.ListChannelBindingsResponse, error) {
	bindings, err := s.repo.ListChannelBindings(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list channel bindings failed")
	}
	out := make([]*turingv1.ChannelBinding, 0, len(bindings))
	for _, b := range bindings {
		out = append(out, s.bindingToProto(b))
	}
	resp := &turingv1.ListChannelBindingsResponse{
		Bindings:                    out,
		CredentialStorageConfigured: s.sealer != nil,
	}
	if s.sealer == nil {
		resp.StorageUnconfiguredReason = unconfiguredReason
	}
	return resp, nil
}

func (s *Server) GetChannelBinding(ctx context.Context, req *turingv1.GetChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	if req == nil || strings.TrimSpace(req.GetBindingId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "binding_id is required")
	}
	binding, err := s.repo.GetChannelBinding(ctx, strings.TrimSpace(req.GetBindingId()))
	if err != nil {
		return nil, channelError(err, "get channel binding failed")
	}
	return s.bindingToProto(binding), nil
}

func (s *Server) CreateChannelBinding(ctx context.Context, req *turingv1.CreateChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	platform, err := platformFromProto(req.GetPlatform())
	if err != nil {
		return nil, err
	}
	if !req.GetConsentAcknowledged() {
		return nil, status.Error(codes.PermissionDenied,
			"binding a channel requires explicit consent acknowledging third-party platform custody (the messaging platform sees DM traffic; Turing does not claim end-to-end encryption over third-party platforms)")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	displayName := strings.TrimSpace(req.GetDisplayName())
	if displayName == "" || len([]rune(displayName)) > 120 {
		return nil, status.Error(codes.InvalidArgument, "display_name must be 1..120 characters")
	}
	workspaceID := strings.TrimSpace(req.GetWorkspaceId())
	ownerUserID := strings.TrimSpace(req.GetOwnerUserId())
	dmChannelID := strings.TrimSpace(req.GetDmChannelId())
	appToken := strings.TrimSpace(req.GetAppToken())
	botToken := strings.TrimSpace(req.GetBotToken())
	signingSecret := strings.TrimSpace(req.GetSigningSecret())

	switch platform {
	case repository.ChannelPlatformSlack:
		if err := validateSlackBindingIDs(workspaceID, ownerUserID, dmChannelID); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := validateSlackToken(appToken, "xapp-", "app_token"); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := validateSlackToken(botToken, "xoxb-", "bot_token"); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if signingSecret != "" {
			if len(signingSecret) > maxSigningSecretBytes || strings.IndexFunc(signingSecret, isForbiddenTokenRune) >= 0 {
				return nil, status.Error(codes.InvalidArgument, "signing_secret is invalid")
			}
		}
	case repository.ChannelPlatformTelegram:
		if workspaceID == "" {
			workspaceID = repository.ChannelWorkspaceTelegram
		}
		if err := validateTelegramBindingIDs(workspaceID, ownerUserID, dmChannelID); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if appToken != "" {
			return nil, status.Error(codes.InvalidArgument, "app_token is not used for Telegram bindings")
		}
		if signingSecret != "" {
			return nil, status.Error(codes.InvalidArgument, "signing_secret is not used for Telegram long-polling bindings")
		}
		if err := validateTelegramBotToken(botToken); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := s.ensureTelegramBotIDAvailable(ctx, telegramBotIDFromToken(botToken), ""); err != nil {
			return nil, err
		}
	case repository.ChannelPlatformWhatsApp:
		if err := validateWhatsAppBindingIDs(workspaceID, ownerUserID, dmChannelID); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if appToken != "" {
			return nil, status.Error(codes.InvalidArgument, "app_token is not used for WhatsApp Cloud bindings")
		}
		if err := validateWhatsAppAccessToken(botToken); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := validateWhatsAppAppSecret(signingSecret); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	case repository.ChannelPlatformTeams:
		workspaceID = strings.ToLower(workspaceID)
		ownerUserID = strings.ToLower(ownerUserID)
		appToken = strings.ToLower(appToken)
		if err := validateTeamsBindingIDs(workspaceID, ownerUserID, dmChannelID); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := validateTeamsAppID(appToken); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := validateTeamsClientSecret(botToken); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if signingSecret != "" {
			return nil, status.Error(codes.InvalidArgument, "signing_secret is not used for Microsoft Teams bindings")
		}
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported channel platform")
	}

	sessionID := strings.TrimSpace(req.GetSessionId())
	bindingID := ids.New("chb")
	var appCipher []byte
	var appHint string
	if appToken != "" {
		appCipher, err = s.sealer.Seal([]byte(appToken), []byte(bindingID+":app"))
		if err != nil {
			return nil, status.Error(codes.Internal, "could not seal app token")
		}
		appHint = redactToken(appToken)
	}
	botCipher, err := s.sealer.Seal([]byte(botToken), []byte(bindingID+":bot"))
	if err != nil {
		return nil, status.Error(codes.Internal, "could not seal bot token")
	}
	var signCipher []byte
	var signHint string
	if signingSecret != "" {
		signCipher, err = s.sealer.Seal([]byte(signingSecret), []byte(bindingID+":signing"))
		if err != nil {
			return nil, status.Error(codes.Internal, "could not seal signing secret")
		}
		signHint = redactToken(signingSecret)
	}

	scopeSnapshot := repository.MarshalChannelScopeSnapshot(platform, workspaceID, ownerUserID, dmChannelID)
	if platform == repository.ChannelPlatformTelegram {
		scopeSnapshot = marshalTelegramScopeSnapshot(scopeSnapshot, telegramBotIDFromToken(botToken))
	}

	binding, err := s.repo.CreateChannelBinding(ctx, repository.NewChannelBinding{
		BindingID:               bindingID,
		Platform:                platform,
		DisplayName:             displayName,
		WorkspaceID:             workspaceID,
		OwnerUserID:             ownerUserID,
		DMChannelID:             dmChannelID,
		SessionID:               sessionID,
		AppTokenCiphertext:      appCipher,
		AppTokenHint:            appHint,
		BotTokenCiphertext:      botCipher,
		BotTokenHint:            redactToken(botToken),
		SigningSecretCiphertext: signCipher,
		SigningSecretHint:       signHint,
		AllowPointerFallback:    !req.GetDisablePointerFallback(),
		ScopeSnapshotJSON:       scopeSnapshot,
	})
	if err != nil {
		return nil, channelError(err, "create channel binding failed")
	}

	actorType, actorID := auth.ActorFromContext(ctx)
	s.recordAudit(ctx, "", actorType, actorID, "channel.binding.created", binding.BindingID, map[string]any{
		"platform":    binding.Platform,
		"displayName": binding.DisplayName,
	})
	s.notifyBindingChanged()
	return s.bindingToProto(binding), nil
}

func (s *Server) RotateChannelBindingTokens(ctx context.Context, req *turingv1.RotateChannelBindingTokensRequest) (*turingv1.ChannelBinding, error) {
	if req == nil || strings.TrimSpace(req.GetBindingId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "binding_id is required")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	bindingID := strings.TrimSpace(req.GetBindingId())
	existing, err := s.repo.GetChannelBinding(ctx, bindingID)
	if err != nil {
		return nil, channelError(err, "rotate channel binding tokens failed")
	}
	appToken := strings.TrimSpace(req.GetAppToken())
	botToken := strings.TrimSpace(req.GetBotToken())
	signingSecret := strings.TrimSpace(req.GetSigningSecret())
	if appToken == "" && botToken == "" && signingSecret == "" {
		return nil, status.Error(codes.InvalidArgument, "at least one token to rotate is required")
	}
	var appCipher, botCipher, signCipher []byte
	var appHint, botHint, signHint, scopeSnapshot string
	updateSigning := false
	switch existing.Platform {
	case repository.ChannelPlatformSlack:
		if appToken != "" {
			if err := validateSlackToken(appToken, "xapp-", "app_token"); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			appCipher, err = s.sealer.Seal([]byte(appToken), []byte(bindingID+":app"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal app token")
			}
			appHint = redactToken(appToken)
		}
		if botToken != "" {
			if err := validateSlackToken(botToken, "xoxb-", "bot_token"); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			botCipher, err = s.sealer.Seal([]byte(botToken), []byte(bindingID+":bot"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal bot token")
			}
			botHint = redactToken(botToken)
		}
		if signingSecret != "" {
			if len(signingSecret) > maxSigningSecretBytes || strings.IndexFunc(signingSecret, isForbiddenTokenRune) >= 0 {
				return nil, status.Error(codes.InvalidArgument, "signing_secret is invalid")
			}
			signCipher, err = s.sealer.Seal([]byte(signingSecret), []byte(bindingID+":signing"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal signing secret")
			}
			signHint = redactToken(signingSecret)
			updateSigning = true
		}
	case repository.ChannelPlatformTelegram:
		if appToken != "" || signingSecret != "" {
			return nil, status.Error(codes.InvalidArgument, "only bot_token may be rotated for Telegram bindings")
		}
		if err := validateTelegramBotToken(botToken); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := s.ensureTelegramBotIDAvailable(ctx, telegramBotIDFromToken(botToken), bindingID); err != nil {
			return nil, err
		}
		botCipher, err = s.sealer.Seal([]byte(botToken), []byte(bindingID+":bot"))
		if err != nil {
			return nil, status.Error(codes.Internal, "could not seal bot token")
		}
		botHint = redactToken(botToken)
		scopeSnapshot = marshalTelegramScopeSnapshot(existing.ScopeSnapshotJSON, telegramBotIDFromToken(botToken))
	case repository.ChannelPlatformWhatsApp:
		if appToken != "" {
			return nil, status.Error(codes.InvalidArgument, "app_token is not used for WhatsApp Cloud bindings")
		}
		if botToken != "" {
			if err := validateWhatsAppAccessToken(botToken); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			botCipher, err = s.sealer.Seal([]byte(botToken), []byte(bindingID+":bot"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal WhatsApp access token")
			}
			botHint = redactToken(botToken)
		}
		if signingSecret != "" {
			if err := validateWhatsAppAppSecret(signingSecret); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			signCipher, err = s.sealer.Seal([]byte(signingSecret), []byte(bindingID+":signing"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal WhatsApp app secret")
			}
			signHint = redactToken(signingSecret)
			updateSigning = true
		}
	case repository.ChannelPlatformTeams:
		if signingSecret != "" {
			return nil, status.Error(codes.InvalidArgument, "signing_secret is not used for Microsoft Teams bindings")
		}
		if appToken != "" {
			appToken = strings.ToLower(appToken)
			if err := validateTeamsAppID(appToken); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			appCipher, err = s.sealer.Seal([]byte(appToken), []byte(bindingID+":app"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal Teams app id")
			}
			appHint = redactToken(appToken)
		}
		if botToken != "" {
			if err := validateTeamsClientSecret(botToken); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			botCipher, err = s.sealer.Seal([]byte(botToken), []byte(bindingID+":bot"))
			if err != nil {
				return nil, status.Error(codes.Internal, "could not seal Teams client secret")
			}
			botHint = redactToken(botToken)
		}
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported channel platform")
	}
	updated, err := s.repo.RotateChannelBindingTokens(
		ctx, bindingID, appCipher, appHint, botCipher, botHint, signCipher, signHint, updateSigning, scopeSnapshot,
	)
	if err != nil {
		return nil, channelError(err, "rotate channel binding tokens failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.recordAudit(ctx, "", actorType, actorID, "channel.binding.tokens_rotated", updated.BindingID, map[string]any{
		"platform":    updated.Platform,
		"displayName": updated.DisplayName,
	})
	s.notifyBindingChanged()
	return s.bindingToProto(updated), nil
}

func (s *Server) RevokeChannelBinding(ctx context.Context, req *turingv1.RevokeChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	if req == nil || strings.TrimSpace(req.GetBindingId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "binding_id is required")
	}
	revoked, err := s.repo.RevokeChannelBinding(ctx, strings.TrimSpace(req.GetBindingId()))
	if err != nil {
		return nil, channelError(err, "revoke channel binding failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.recordAudit(ctx, "", actorType, actorID, "channel.binding.revoked", revoked.BindingID, map[string]any{
		"platform":    revoked.Platform,
		"displayName": revoked.DisplayName,
	})
	s.notifyBindingChanged()
	if s.bus != nil {
		s.bus.PublishAttentionChanged()
	}
	return s.bindingToProto(revoked), nil
}

func (s *Server) DeleteChannelBinding(ctx context.Context, req *turingv1.DeleteChannelBindingRequest) (*turingv1.DeleteChannelBindingResponse, error) {
	if req == nil || strings.TrimSpace(req.GetBindingId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "binding_id is required")
	}
	bindingID := strings.TrimSpace(req.GetBindingId())
	existing, err := s.repo.GetChannelBinding(ctx, bindingID)
	if err != nil {
		return nil, channelError(err, "delete channel binding failed")
	}
	if err := s.repo.DeleteChannelBinding(ctx, bindingID); err != nil {
		return nil, channelError(err, "delete channel binding failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.recordAudit(ctx, "", actorType, actorID, "channel.binding.deleted", existing.BindingID, map[string]any{
		"platform":    existing.Platform,
		"displayName": existing.DisplayName,
	})
	s.notifyBindingChanged()
	if s.bus != nil {
		s.bus.PublishAttentionChanged()
	}
	return &turingv1.DeleteChannelBindingResponse{}, nil
}

func (s *Server) ListChannelDeliveries(ctx context.Context, req *turingv1.ListChannelDeliveriesRequest) (*turingv1.ListChannelDeliveriesResponse, error) {
	var bindingID string
	var limit int
	if req != nil {
		bindingID = strings.TrimSpace(req.GetBindingId())
		limit = int(req.GetLimit())
	}
	deliveries, err := s.repo.ListChannelDeliveries(ctx, bindingID, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, "list channel deliveries failed")
	}
	out := make([]*turingv1.ChannelDelivery, 0, len(deliveries))
	for _, d := range deliveries {
		out = append(out, deliveryToProto(d))
	}
	return &turingv1.ListChannelDeliveriesResponse{Deliveries: out}, nil
}

// IngestChannelEvent is the internal channel-gateway ingress boundary
// (CHN-000, CHN-001, CHN-002). Unbound senders and group chats run NO model
// and store NO message content.
func (s *Server) IngestChannelEvent(ctx context.Context, req *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	platform, err := platformFromProto(req.GetPlatform())
	if err != nil {
		return nil, err
	}
	eventID := strings.TrimSpace(req.GetPlatformEventId())
	if eventID == "" || len(eventID) > 256 || strings.IndexFunc(eventID, isForbiddenTokenRune) >= 0 {
		s.rejectInboundAudit(ctx, platform, "invalid_event_id")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			RejectionReason: "invalid_event_id",
		}, nil
	}
	workspaceID := strings.TrimSpace(req.GetWorkspaceId())
	senderUserID := strings.TrimSpace(req.GetSenderUserId())
	channelID := strings.TrimSpace(req.GetChannelId())
	if platform == repository.ChannelPlatformTeams {
		workspaceID = strings.ToLower(workspaceID)
		senderUserID = strings.ToLower(senderUserID)
	}
	channelType := strings.ToLower(strings.TrimSpace(req.GetChannelType()))

	// CHN-000: group chats, supergroups, and broadcast channels are strictly
	// out of scope. Drop before any storage or model execution.
	if !isDirectMessageEvent(platform, workspaceID, senderUserID, channelID, channelType) {
		s.rejectInboundAudit(ctx, platform, "group_chat_not_allowed")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			RejectionReason: "group_chat_not_allowed",
		}, nil
	}

	// CHN-001: exact owner-only DM binding match required. Unbound traffic
	// runs NO model and stores NO content.
	binding, err := s.repo.GetActiveChannelBindingByTarget(ctx, platform, workspaceID, senderUserID, channelID)
	if err != nil {
		if errors.Is(err, repository.ErrChannelBindingNotFound) {
			s.rejectInboundAudit(ctx, platform, "unbound_sender_or_channel")
			return &turingv1.IngestChannelEventResponse{
				Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
				RejectionReason: "unbound_sender_or_channel",
			}, nil
		}
		return nil, status.Error(codes.Internal, "lookup channel binding failed")
	}

	text := strings.TrimSpace(req.GetMessageText())
	if text == "" {
		s.rejectInboundAudit(ctx, platform, "empty_message")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "empty_message",
		}, nil
	}
	if len(text) > maxInboundChannelTextBytes {
		s.rejectInboundAudit(ctx, platform, "message_too_large")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "message_too_large",
		}, nil
	}

	// CHN-002: idempotent platform event deduplication BEFORE rate limit or enqueue.
	if existing, found, err := s.repo.GetChannelInboundEvent(ctx, binding.BindingID, eventID); err != nil {
		return nil, status.Error(codes.Internal, "check inbound channel event failed")
	} else if found {
		return &turingv1.IngestChannelEventResponse{
			Status:    turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE,
			BindingId: binding.BindingID,
			SessionId: existing.SessionID,
			RunId:     existing.RunID,
		}, nil
	}

	if !s.allowInboundRate(binding.BindingID) {
		s.rejectInboundAudit(ctx, platform, "rate_limited")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "rate_limited",
		}, nil
	}

	state, err := s.repo.SessionWithdrawalState(ctx, binding.SessionID)
	if err != nil || !state.Active || state.Kind != "chat" {
		s.rejectInboundAudit(ctx, platform, "session_unavailable")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "session_unavailable",
		}, nil
	}
	// Remote-model and external-harness use require explicit TUR-003 per-run
	// consent in the native app; a channel message never silently routes off-machine.
	if _, routed, err := s.repo.GetSessionAgent(ctx, binding.SessionID); err != nil {
		return nil, status.Error(codes.Internal, "verify session routing failed")
	} else if routed {
		s.rejectInboundAudit(ctx, platform, "remote_model_requires_native_consent")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "remote_model_requires_native_consent",
		}, nil
	}
	if _, harnessRouted, err := s.repo.GetSessionAgentHarness(ctx, binding.SessionID); err != nil {
		return nil, status.Error(codes.Internal, "verify session routing failed")
	} else if harnessRouted {
		s.rejectInboundAudit(ctx, platform, "remote_model_requires_native_consent")
		return &turingv1.IngestChannelEventResponse{
			Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
			BindingId:       binding.BindingID,
			RejectionReason: "remote_model_requires_native_consent",
		}, nil
	}

	executionModel := s.localModel
	var resolveCapabilities func(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
	var resolveLocalModel func(string, string) string
	if s.dispatcher != nil {
		if routedModel := strings.TrimSpace(s.dispatcher.RoutableDefaultModel(backendegress.LocalProvider, s.localModel)); routedModel != "" {
			executionModel = routedModel
		}
		if capResolver, ok := s.dispatcher.(interface {
			ResolveRouteCapabilities(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
		}); ok {
			resolveCapabilities = capResolver.ResolveRouteCapabilities
		}
		if engineModelResolver, ok := s.dispatcher.(interface {
			RoutableDefaultModelForEngine(string, string, string) string
		}); ok {
			resolveLocalModel = func(engineID, configured string) string {
				return engineModelResolver.RoutableDefaultModelForEngine(backendegress.LocalProvider, engineID, configured)
			}
		}
	}

	// Minimal-context default (CHN-SL-001) + MEM-017 DestinationChannel
	// sensitivity (local_only excluded; cross-session recall off by default) +
	// explicit non-chat TriggerOrigin so MEM-009 local auto-extraction never
	// harvests channel turns into user beliefs. Local turns queue durably even
	// while a worker is restarting (TUR-010).
	recallOff := false
	enqueued, err := s.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:           binding.SessionID,
		Content:             text,
		ContentType:         "text",
		AgentID:             "general_assistant",
		ModelProvider:       backendegress.LocalProvider,
		Model:               s.localModel,
		ExecutionModel:      executionModel,
		ResolveCapabilities: resolveCapabilities,
		ResolveLocalModel:   resolveLocalModel,
		IdempotencyKey:      "ch:" + binding.BindingID + ":" + eventID,
		TriggerOrigin:       repository.RunTriggerOriginChannel,
		MemoryDestination: &repository.RunMemoryDestination{
			DestinationKind: backendegress.DestinationChannel,
			Destination:     binding.DestinationKey(),
		},
		MemoryControl: &repository.MemoryControl{RecallEnabled: &recallOff},
	})
	if err != nil {
		if errors.Is(err, repository.ErrIdempotencyConflict) {
			s.rejectInboundAudit(ctx, platform, "idempotency_conflict")
			return &turingv1.IngestChannelEventResponse{
				Status:          turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED,
				BindingId:       binding.BindingID,
				RejectionReason: "idempotency_conflict",
			}, nil
		}
		return nil, status.Error(codes.Unavailable, "could not enqueue channel turn")
	}

	nowTime := s.now().UTC()
	recorded, inserted, err := s.repo.RecordChannelInboundEvent(ctx, repository.ChannelInboundEvent{
		BindingID:       binding.BindingID,
		SessionID:       binding.SessionID,
		PlatformEventID: eventID,
		RunID:           enqueued.RunID,
		MessageID:       enqueued.UserMessageID,
		CreatedAt:       repository.FormatTimestamp(nowTime),
		ExpiresAt:       repository.FormatTimestamp(nowTime.Add(repository.DefaultChannelRetention)),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "record inbound channel event failed")
	}
	if enqueued.Replayed || !inserted {
		return &turingv1.IngestChannelEventResponse{
			Status:    turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE,
			BindingId: binding.BindingID,
			SessionId: recorded.SessionID,
			RunId:     recorded.RunID,
		}, nil
	}

	if s.bus != nil {
		if enqueued.SessionUpdatedEvent.Type != "" {
			s.bus.Publish(events.FromRepositoryEvent(enqueued.SessionUpdatedEvent))
		}
		if enqueued.QueuedEvent.Type != "" {
			s.bus.Publish(events.FromRepositoryEvent(enqueued.QueuedEvent))
		}
	}
	if s.dispatcher != nil {
		// Dispatch asynchronously so IngestChannelEvent returns well within
		// Slack's 3-second Socket Mode envelope acknowledgment window.
		go func(eventID string) {
			dispatchCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := s.dispatcher.DispatchPending(dispatchCtx); err != nil {
				log.Printf("channels: dispatch pending after inbound event %s: %v", eventID, err)
			}
		}(eventID)
	}
	// Content-free audit record: never stores message prose.
	s.recordAudit(ctx, enqueued.RunID, "channel-gateway", binding.BindingID, "channel.inbound.accepted", binding.BindingID, map[string]any{
		"platform": binding.Platform,
		"status":   "enqueued",
	})
	return &turingv1.IngestChannelEventResponse{
		Status:    turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED,
		BindingId: binding.BindingID,
		SessionId: binding.SessionID,
		RunId:     enqueued.RunID,
	}, nil
}

func (s *Server) PollOutboundDeliveries(ctx context.Context, req *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	var platform string
	if req.GetPlatform() != turingv1.ChannelPlatform_CHANNEL_PLATFORM_UNSPECIFIED {
		var err error
		platform, err = platformFromProto(req.GetPlatform())
		if err != nil {
			return nil, err
		}
	}
	lease := time.Duration(req.GetLeaseMs()) * time.Millisecond
	claimed, err := s.repo.ClaimOutboundChannelDeliveries(ctx, platform, int(req.GetLimit()), lease, s.now().UTC())
	if err != nil {
		return nil, status.Error(codes.Internal, "poll outbound channel deliveries failed")
	}
	out := make([]*turingv1.ClaimedChannelDelivery, 0, len(claimed))
	for _, item := range claimed {
		out = append(out, &turingv1.ClaimedChannelDelivery{
			Delivery:       deliveryToProto(item.Delivery),
			WorkspaceId:    item.WorkspaceID,
			OwnerUserId:    item.OwnerUserID,
			DmChannelId:    item.DMChannelID,
			ClaimToken:     item.ClaimToken,
			ClaimExpiresAt: parseTS(item.ClaimExpiresAt),
		})
	}
	return &turingv1.PollOutboundDeliveriesResponse{Deliveries: out}, nil
}

func (s *Server) ReportDeliveryOutcome(ctx context.Context, req *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error) {
	if req == nil || strings.TrimSpace(req.GetDeliveryId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "delivery_id is required")
	}
	outcome, err := outcomeFromProto(req.GetOutcome())
	if err != nil {
		return nil, err
	}
	res, err := s.repo.ReportChannelDeliveryOutcome(ctx, repository.ReportChannelDeliveryOutcomeInput{
		DeliveryID:        strings.TrimSpace(req.GetDeliveryId()),
		Generation:        req.GetGeneration(),
		ClaimToken:        strings.TrimSpace(req.GetClaimToken()),
		Outcome:           outcome,
		PlatformMessageID: strings.TrimSpace(req.GetPlatformMessageId()),
		ReasonCode:        strings.TrimSpace(req.GetReasonCode()),
		RetryAfter:        time.Duration(req.GetRetryAfterMs()) * time.Millisecond,
		Now:               s.now().UTC(),
	})
	if err != nil {
		return nil, channelError(err, "report channel delivery outcome failed")
	}
	if !res.StaleGeneration {
		switch res.Delivery.Status {
		case repository.ChannelDeliveryStatusSent:
			s.recordAudit(ctx, res.Delivery.RunID, "channel-gateway", res.Delivery.BindingID, "channel.delivery.sent", res.Delivery.DeliveryID, map[string]any{
				"status": "sent",
			})
		case repository.ChannelDeliveryStatusGone:
			s.recordAudit(ctx, res.Delivery.RunID, "channel-gateway", res.Delivery.BindingID, "channel.delivery.gone", res.Delivery.DeliveryID, map[string]any{
				"status": "gone",
				"reason": res.Delivery.TerminalReasonCode,
			})
		case repository.ChannelDeliveryStatusUncertain:
			s.recordAudit(ctx, res.Delivery.RunID, "channel-gateway", res.Delivery.BindingID, "channel.delivery.uncertain", res.Delivery.DeliveryID, map[string]any{
				"status": "uncertain",
				"reason": res.Delivery.TerminalReasonCode,
			})
		case repository.ChannelDeliveryStatusDropped:
			s.recordAudit(ctx, res.Delivery.RunID, "channel-gateway", res.Delivery.BindingID, "channel.delivery.dropped", res.Delivery.DeliveryID, map[string]any{
				"status": "dropped",
				"reason": res.Delivery.TerminalReasonCode,
			})
		}
		if res.Delivery.Reason == repository.ChannelDeliveryReasonDueReminder &&
			res.Delivery.Status != repository.ChannelDeliveryStatusSent &&
			res.Delivery.Status != repository.ChannelDeliveryStatusDeferred &&
			res.Delivery.Status != repository.ChannelDeliveryStatusQueued &&
			s.bus != nil {
			s.bus.PublishAttentionChanged()
		}
	}
	if res.AttentionChanged && s.bus != nil {
		s.bus.PublishAttentionChanged()
	}
	return &turingv1.ReportDeliveryOutcomeResponse{
		Delivery:        deliveryToProto(res.Delivery),
		StaleGeneration: res.StaleGeneration,
	}, nil
}

// NotifyDeliveryEnqueued wakes any attached outbound channel adapter (such as
// the Slack Socket Mode runner) after a host-owned service enqueues a durable
// delivery (e.g. a PRS-001 due reminder).
func (s *Server) NotifyDeliveryEnqueued() {
	s.notifyDeliveryEnqueued()
}

// RecoverExpiredDeliveries runs on the maintenance loop and startup to mark
// crashed-mid-send in-flight deliveries as uncertain without replaying them.
func (s *Server) RecoverExpiredDeliveries(ctx context.Context) error {
	recovered, err := s.repo.RecoverExpiredInFlightChannelDeliveries(ctx, s.now().UTC())
	if err == nil && recovered > 0 && s.bus != nil {
		s.bus.PublishAttentionChanged()
	}
	return err
}

// PruneExpiredRecords runs on the maintenance loop to enforce CHN-000 bounded
// retention for inbound event dedup keys and expired/terminal deliveries.
func (s *Server) PruneExpiredRecords(ctx context.Context) error {
	pruned, err := s.repo.PruneExpiredChannelRecords(ctx, s.now().UTC())
	if err == nil && pruned > 0 && s.bus != nil {
		s.bus.PublishAttentionChanged()
	}
	return err
}

func (s *Server) allowInboundRate(bindingID string) bool {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	nowTime := s.now().UTC()
	cutoff := nowTime.Add(-s.inboundRateWindow)
	entries := s.rateBuckets[bindingID]
	kept := entries[:0]
	for _, ts := range entries {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= s.inboundRateLimit {
		s.rateBuckets[bindingID] = kept
		return false
	}
	s.rateBuckets[bindingID] = append(kept, nowTime)
	return true
}

// ReconcileCompletedChannelRuns durably catches up any terminal
// channel-originated run whose outbound delivery row was missed due to a
// process restart, startup recovery before watcher start, or event-bus
// overflow (CHN-002).
func (s *Server) ReconcileCompletedChannelRuns(ctx context.Context) error {
	runs, err := s.repo.ListUnreconciledTerminalChannelRuns(ctx, 50)
	if err != nil {
		return err
	}
	for _, item := range runs {
		switch item.RunStatus {
		case "completed":
			reply := strings.TrimSpace(item.AssistantContent)
			if reply == "" {
				reply = "Completed in Turing. Open the Turing app to inspect the conversation."
			}
			if _, err := s.EnqueueDeliverable(
				ctx, item.Binding, item.RunID, "turn:"+item.RunID, item.RunID,
				repository.ChannelDeliveryReasonTurnReply, 1, reply,
			); err != nil && !errors.Is(err, repository.ErrChannelBindingRevoked) {
				log.Printf("channels: reconcile completed run %s: %v", item.RunID, err)
			}
		case "failed":
			if _, err := s.EnqueueDeliverable(
				ctx, item.Binding, item.RunID, "result:"+item.RunID, item.RunID,
				repository.ChannelDeliveryReasonUsableResult, 1,
				"Your Turing run could not be completed. Open the Turing app for details.",
			); err != nil && !errors.Is(err, repository.ErrChannelBindingRevoked) {
				log.Printf("channels: reconcile failed run %s: %v", item.RunID, err)
			}
		}
	}

	// F14.2: also catch up terminal automation runs whose durable push
	// decision is still pending (never re-sending pruned history or quiet-
	// suppressed runs).
	autoRunIDs, err := s.repo.ListUnreconciledTerminalAutomationRuns(ctx, 50)
	if err != nil {
		return err
	}
	for _, runID := range autoRunIDs {
		s.decideAndPushAutomationResult(ctx, runID)
	}
	return nil
}

const (
	rejectAuditRateLimit  = 5
	rejectAuditRateWindow = time.Minute
)

func (s *Server) allowRejectAudit(platform, reason string) bool {
	key := platform + ":" + reason
	s.rejectAuditMu.Lock()
	defer s.rejectAuditMu.Unlock()
	nowTime := s.now().UTC()
	cutoff := nowTime.Add(-rejectAuditRateWindow)
	entries := s.rejectAuditTimes[key]
	kept := entries[:0]
	for _, ts := range entries {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= rejectAuditRateLimit {
		s.rejectAuditTimes[key] = kept
		return false
	}
	s.rejectAuditTimes[key] = append(kept, nowTime)
	return true
}

func (s *Server) rejectInboundAudit(ctx context.Context, platform, reason string) {
	if !s.allowRejectAudit(platform, reason) {
		return
	}
	s.recordAudit(ctx, "", "channel-gateway", "", "channel.inbound.rejected", platform, map[string]any{
		"platform": platform,
		"reason":   reason,
	})
}

func (s *Server) recordAudit(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	if err := s.audit.Record(ctx, correlationID, actorType, actorID, action, target, payload); err != nil {
		log.Printf("channels: record audit %s for %s: %v", action, target, err)
	}
}

func (s *Server) bindingToProto(b repository.ChannelBinding) *turingv1.ChannelBinding {
	unreadable := false
	if b.Status == repository.ChannelBindingStatusActive {
		if s.sealer == nil ||
			(len(b.AppTokenHeader) > 0 && !s.sealer.SealedWithThisKey(b.AppTokenHeader)) ||
			(len(b.BotTokenHeader) > 0 && !s.sealer.SealedWithThisKey(b.BotTokenHeader)) ||
			(len(b.SigningSecretHeader) > 0 && !s.sealer.SealedWithThisKey(b.SigningSecretHeader)) {
			unreadable = true
		}
	}
	return &turingv1.ChannelBinding{
		BindingId:             b.BindingID,
		Platform:              platformToProto(b.Platform),
		DisplayName:           b.DisplayName,
		WorkspaceId:           b.WorkspaceID,
		OwnerUserId:           b.OwnerUserID,
		DmChannelId:           b.DMChannelID,
		SessionId:             b.SessionID,
		AppTokenHint:          b.AppTokenHint,
		BotTokenHint:          b.BotTokenHint,
		SigningSecretHint:     b.SigningSecretHint,
		Status:                bindingStatusToProto(b.Status),
		AllowPointerFallback:  b.AllowPointerFallback,
		CredentialsUnreadable: unreadable,
		ConsentGrantedAt:      parseTS(b.ConsentGrantedAt),
		RevokedAt:             parseTS(b.RevokedAt),
		CreatedAt:             parseTS(b.CreatedAt),
		UpdatedAt:             parseTS(b.UpdatedAt),
	}
}

func deliveryToProto(d repository.ChannelDelivery) *turingv1.ChannelDelivery {
	return &turingv1.ChannelDelivery{
		DeliveryId:         d.DeliveryID,
		BindingId:          d.BindingID,
		SessionId:          d.SessionID,
		RunId:              d.RunID,
		DeliveryKey:        d.DeliveryKey,
		SubjectId:          d.SubjectID,
		Reason:             reasonToProto(d.Reason),
		StateVersion:       d.StateVersion,
		Generation:         d.Generation,
		Sequence:           d.Sequence,
		Status:             deliveryStatusToProto(d.Status),
		PayloadText:        d.PayloadText,
		IsPointerOnly:      d.IsPointerOnly,
		AttemptCount:       int32(d.AttemptCount),
		MaxAttempts:        int32(d.MaxAttempts),
		PlatformMessageId:  d.PlatformMessageID,
		TerminalReasonCode: d.TerminalReasonCode,
		NextAttemptAt:      parseTS(d.NextAttemptAt),
		LastAttemptAt:      parseTS(d.LastAttemptAt),
		CreatedAt:          parseTS(d.CreatedAt),
		UpdatedAt:          parseTS(d.UpdatedAt),
		ExpiresAt:          parseTS(d.ExpiresAt),
	}
}

func validateSlackBindingIDs(workspaceID, ownerUserID, dmChannelID string) error {
	if !isSlackID(workspaceID, 'T', 'E') {
		return errors.New("workspace_id must be a Slack workspace ID (T... or E...)")
	}
	if !isSlackID(ownerUserID, 'U', 'W') {
		return errors.New("owner_user_id must be an exact Slack user ID (U... or W...)")
	}
	if !isSlackID(dmChannelID, 'D') {
		return errors.New("only direct-message channels (D...) are supported; group chats are out of scope")
	}
	return nil
}

func isSlackID(value string, prefixes ...byte) bool {
	if len(value) < 2 || len(value) > 64 {
		return false
	}
	okPrefix := false
	for _, p := range prefixes {
		if value[0] == p {
			okPrefix = true
			break
		}
	}
	if !okPrefix {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		isUpper := c >= 'A' && c <= 'Z'
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isUpper && !isLower && !isDigit {
			return false
		}
	}
	return true
}

func validateSlackToken(token, prefix, field string) error {
	if token == "" {
		return errors.New(field + " is required")
	}
	if len(token) > maxChannelTokenBytes {
		return errors.New(field + " is too long")
	}
	if !strings.HasPrefix(token, prefix) || len(token) <= len(prefix) {
		return errors.New(field + " must begin with " + prefix)
	}
	if strings.IndexFunc(token, isForbiddenTokenRune) >= 0 {
		return errors.New(field + " contains forbidden characters")
	}
	return nil
}

func isForbiddenTokenRune(r rune) bool {
	return unicode.IsControl(r) || unicode.IsSpace(r) || r == '\u2028' || r == '\u2029'
}

func redactToken(secret string) string {
	const revealed = 4
	const minLen = 12
	if utf8.RuneCountInString(secret) < minLen {
		return "••••••••"
	}
	runes := []rune(secret)
	return "••••••••" + string(runes[len(runes)-revealed:])
}

func isDirectMessageEvent(platform, workspaceID, senderUserID, channelID, channelType string) bool {
	switch platform {
	case repository.ChannelPlatformSlack:
		return channelType == "im" && strings.HasPrefix(channelID, "D")
	case repository.ChannelPlatformTelegram:
		return channelType == "private" &&
			workspaceID == repository.ChannelWorkspaceTelegram &&
			isPositiveTelegramID(senderUserID) &&
			isPositiveTelegramID(channelID)
	case repository.ChannelPlatformWhatsApp:
		return channelType == "dm" &&
			isWhatsAppPhoneNumberID(workspaceID) &&
			isWhatsAppWAID(senderUserID) &&
			senderUserID == channelID
	case repository.ChannelPlatformTeams:
		return channelType == "personal" &&
			isCanonicalUUID(workspaceID) &&
			isCanonicalUUID(senderUserID) &&
			isTeamsPersonalConversationID(channelID)
	default:
		return false
	}
}

func validateWhatsAppBindingIDs(workspaceID, ownerUserID, dmChannelID string) error {
	if !isWhatsAppPhoneNumberID(workspaceID) {
		return errors.New("workspace_id must be a Meta WhatsApp Cloud phone_number_id (5..32 ASCII digits)")
	}
	if !isWhatsAppWAID(ownerUserID) {
		return errors.New("owner_user_id must be an exact WhatsApp wa_id / E.164 phone number (7..15 digits without '+')")
	}
	if !isWhatsAppWAID(dmChannelID) {
		return errors.New("only WhatsApp 1:1 direct messages are supported; group chats and broadcasts are out of scope")
	}
	if ownerUserID != dmChannelID {
		return errors.New("for WhatsApp direct messages, owner_user_id and dm_channel_id must match")
	}
	return nil
}

func isWhatsAppPhoneNumberID(value string) bool {
	if len(value) < 5 || len(value) > 32 {
		return false
	}
	for i := range len(value) {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func isWhatsAppWAID(value string) bool {
	if len(value) < 7 || len(value) > 15 || value[0] < '1' || value[0] > '9' {
		return false
	}
	for i := 1; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func validateWhatsAppAccessToken(token string) error {
	if token == "" {
		return errors.New("bot_token (WhatsApp Cloud API access token) is required")
	}
	if len(token) < 20 || len(token) > maxChannelTokenBytes {
		return errors.New("bot_token (WhatsApp Cloud API access token) must be 20..4096 bytes")
	}
	if strings.IndexFunc(token, isForbiddenTokenRune) >= 0 {
		return errors.New("bot_token contains forbidden characters")
	}
	return nil
}

func validateWhatsAppAppSecret(secret string) error {
	if secret == "" {
		return errors.New("signing_secret (Meta App Secret) is required for WhatsApp Cloud bindings")
	}
	if len(secret) < 16 || len(secret) > maxSigningSecretBytes {
		return errors.New("signing_secret (Meta App Secret) must be 16..512 bytes")
	}
	if strings.IndexFunc(secret, isForbiddenTokenRune) >= 0 {
		return errors.New("signing_secret contains forbidden characters")
	}
	return nil
}

func validateTeamsBindingIDs(workspaceID, ownerUserID, dmChannelID string) error {
	if !isCanonicalUUID(workspaceID) {
		return errors.New("workspace_id must be an Entra ID tenant UUID (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx)")
	}
	if !isCanonicalUUID(ownerUserID) {
		return errors.New("owner_user_id must be an exact Entra/AAD user object ID UUID")
	}
	if !isTeamsPersonalConversationID(dmChannelID) {
		return errors.New("only Microsoft Teams 1:1 personal conversation IDs are supported; team channels and group chats are out of scope")
	}
	return nil
}

func isCanonicalUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i := range len(value) {
		c := value[i]
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

func isTeamsPersonalConversationID(value string) bool {
	if len(value) < 3 || len(value) > 128 {
		return false
	}
	if strings.IndexFunc(value, isForbiddenTokenRune) >= 0 {
		return false
	}
	lower := strings.ToLower(value)
	// Reject Teams channel/group thread conversation IDs explicitly.
	if strings.Contains(lower, "@thread.tacv2") ||
		strings.Contains(lower, "@thread.v2") ||
		strings.Contains(lower, ";messageid=") {
		return false
	}
	return true
}

func validateTeamsAppID(appID string) error {
	if appID == "" {
		return errors.New("app_token (Microsoft Teams Bot Entra App/Client ID) is required")
	}
	if !isCanonicalUUID(appID) {
		return errors.New("app_token must be a Microsoft Entra Bot App/Client ID UUID")
	}
	return nil
}

func validateTeamsClientSecret(secret string) error {
	if secret == "" {
		return errors.New("bot_token (Entra client secret) is required for Microsoft Teams bindings")
	}
	if len(secret) < 8 || len(secret) > maxChannelTokenBytes {
		return errors.New("bot_token (Entra client secret) must be 8..4096 bytes")
	}
	if strings.IndexFunc(secret, isForbiddenTokenRune) >= 0 {
		return errors.New("bot_token contains forbidden characters")
	}
	return nil
}

func validateTelegramBindingIDs(workspaceID, ownerUserID, dmChannelID string) error {
	if workspaceID != repository.ChannelWorkspaceTelegram {
		return errors.New(`workspace_id must be "telegram" (or omitted) for Telegram bindings`)
	}
	if !isPositiveTelegramID(ownerUserID) {
		return errors.New("owner_user_id must be a positive numeric Telegram user ID")
	}
	if !isPositiveTelegramID(dmChannelID) {
		return errors.New("only Telegram private direct-message chats (positive numeric chat_id) are supported; group chats and channels are out of scope")
	}
	if ownerUserID != dmChannelID {
		return errors.New("for Telegram private direct messages, owner_user_id and dm_channel_id must match")
	}
	return nil
}

func telegramBotIDFromToken(token string) string {
	botID, _, _ := strings.Cut(token, ":")
	return botID
}

func marshalTelegramScopeSnapshot(baseJSON, botID string) string {
	m := map[string]any{}
	_ = json.Unmarshal([]byte(baseJSON), &m)
	m["telegram_bot_id"] = botID
	encoded, err := json.Marshal(m)
	if err != nil {
		return baseJSON
	}
	return string(encoded)
}

func (s *Server) ensureTelegramBotIDAvailable(ctx context.Context, botID, excludeBindingID string) error {
	if botID == "" {
		return nil
	}
	active, err := s.repo.ListActiveChannelBindingsByPlatform(ctx, repository.ChannelPlatformTelegram)
	if err != nil {
		return status.Error(codes.Internal, "check active telegram bindings failed")
	}
	for _, b := range active {
		if b.BindingID == excludeBindingID {
			continue
		}
		var snap struct {
			TelegramBotID string `json:"telegram_bot_id"`
		}
		if json.Unmarshal([]byte(b.ScopeSnapshotJSON), &snap) == nil && snap.TelegramBotID == botID {
			return status.Error(codes.AlreadyExists, "another active Telegram binding already uses this bot token; Telegram allows only one long-polling consumer per bot")
		}
	}
	return nil
}

func isPositiveTelegramID(value string) bool {
	if len(value) == 0 || len(value) > 19 || value[0] < '1' || value[0] > '9' {
		return false
	}
	for i := 1; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	n, err := strconv.ParseInt(value, 10, 64)
	return err == nil && n > 0
}

func validateTelegramBotToken(token string) error {
	if token == "" {
		return errors.New("bot_token is required")
	}
	if len(token) > maxChannelTokenBytes {
		return errors.New("bot_token is too long")
	}
	if strings.IndexFunc(token, isForbiddenTokenRune) >= 0 {
		return errors.New("bot_token contains forbidden characters")
	}
	botID, secret, ok := strings.Cut(token, ":")
	if !ok || !isPositiveTelegramID(botID) || len(secret) < 20 || len(secret) > 256 {
		return errors.New("bot_token must match Telegram Bot API format (<bot_id>:<secret>)")
	}
	for i := range len(secret) {
		c := secret[i]
		isValid := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-'
		if !isValid {
			return errors.New("bot_token secret contains invalid characters")
		}
	}
	return nil
}

func platformFromProto(p turingv1.ChannelPlatform) (string, error) {
	switch p {
	case turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK:
		return repository.ChannelPlatformSlack, nil
	case turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM:
		return repository.ChannelPlatformTelegram, nil
	case turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP:
		return repository.ChannelPlatformWhatsApp, nil
	case turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS:
		return repository.ChannelPlatformTeams, nil
	default:
		return "", status.Error(codes.InvalidArgument, "unsupported channel platform")
	}
}

func platformToProto(p string) turingv1.ChannelPlatform {
	switch p {
	case repository.ChannelPlatformSlack:
		return turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK
	case repository.ChannelPlatformTelegram:
		return turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM
	case repository.ChannelPlatformWhatsApp:
		return turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP
	case repository.ChannelPlatformTeams:
		return turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS
	default:
		return turingv1.ChannelPlatform_CHANNEL_PLATFORM_UNSPECIFIED
	}
}

func bindingStatusToProto(s string) turingv1.ChannelBindingStatus {
	switch s {
	case repository.ChannelBindingStatusActive:
		return turingv1.ChannelBindingStatus_CHANNEL_BINDING_STATUS_ACTIVE
	case repository.ChannelBindingStatusRevoked:
		return turingv1.ChannelBindingStatus_CHANNEL_BINDING_STATUS_REVOKED
	default:
		return turingv1.ChannelBindingStatus_CHANNEL_BINDING_STATUS_UNSPECIFIED
	}
}

func reasonToProto(r string) turingv1.ChannelDeliveryReason {
	switch r {
	case repository.ChannelDeliveryReasonTurnReply:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_TURN_REPLY
	case repository.ChannelDeliveryReasonUsableResult:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_USABLE_RESULT
	case repository.ChannelDeliveryReasonActionableObligation:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION
	case repository.ChannelDeliveryReasonDueReminder:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_DUE_REMINDER
	case repository.ChannelDeliveryReasonRequestedStatus:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_REQUESTED_STATUS
	default:
		return turingv1.ChannelDeliveryReason_CHANNEL_DELIVERY_REASON_UNSPECIFIED
	}
}

func deliveryStatusToProto(s string) turingv1.ChannelDeliveryStatus {
	switch s {
	case repository.ChannelDeliveryStatusQueued:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_QUEUED
	case repository.ChannelDeliveryStatusInFlight:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_IN_FLIGHT
	case repository.ChannelDeliveryStatusSent:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_SENT
	case repository.ChannelDeliveryStatusDeferred:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_DEFERRED
	case repository.ChannelDeliveryStatusDropped:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_DROPPED
	case repository.ChannelDeliveryStatusGone:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_GONE
	case repository.ChannelDeliveryStatusUncertain:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_UNCERTAIN
	case repository.ChannelDeliveryStatusExpired:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_EXPIRED
	default:
		return turingv1.ChannelDeliveryStatus_CHANNEL_DELIVERY_STATUS_UNSPECIFIED
	}
}

func outcomeFromProto(o turingv1.ChannelDeliveryOutcomeKind) (string, error) {
	switch o {
	case turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_SENT:
		return repository.ChannelDeliveryOutcomeSent, nil
	case turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED:
		return repository.ChannelDeliveryOutcomeDeferred, nil
	case turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE:
		return repository.ChannelDeliveryOutcomeRetryableFailure, nil
	case turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE:
		return repository.ChannelDeliveryOutcomePlatformGone, nil
	case turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN:
		return repository.ChannelDeliveryOutcomeUncertain, nil
	default:
		return "", status.Error(codes.InvalidArgument, "invalid delivery outcome")
	}
}

func channelError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrChannelBindingNotFound), errors.Is(err, repository.ErrChannelDeliveryNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrChannelBindingAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrChannelBindingAlreadyRevoked),
		errors.Is(err, repository.ErrChannelBindingRevoked),
		errors.Is(err, repository.ErrChannelDeliveryClaimMismatch),
		errors.Is(err, repository.ErrSessionDeleting),
		errors.Is(err, repository.ErrDelegationSessionReadOnly):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrSessionNotFound):
		return status.Error(codes.NotFound, "session not found")
	case errors.Is(err, repository.ErrChannelBindingInvalid),
		errors.Is(err, repository.ErrChannelDeliveryReasonInvalid),
		errors.Is(err, repository.ErrChannelDeliveryOutcomeInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func parseTS(raw string) *timestamppb.Timestamp {
	if raw == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}
