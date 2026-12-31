// Package webhooks owns Turing's governed outbound webhook trigger registry
// (for example Grok Bot routines and Standard Webhooks receivers).
//
// Every outbound webhook enforces Turing's full membrane:
//   - Strict HTTPS-only public destinations (SSRF DNS pinning + no redirects)
//   - Sealed credentials (AES-256-GCM bound to the webhook row id; never returned)
//   - Per-run remote egress disclosure and signed consent binding
//   - Per-tool approval policy (approval_required by default)
//   - Redacted audit logs and credential redaction on responses and errors
package webhooks

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	ServerName         = "webhooks"
	ToolTrigger        = "webhooks.trigger"
	maxCredentialBytes = 4096
	unconfiguredReason = "outbound webhooks are not configured: set TURING_INTEGRATION_KEY in turing-backend/.env (run scripts/init.sh) so webhook credentials can be stored sealed"
)

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type CredentialSealer interface {
	Seal(plaintext, boundTo []byte) ([]byte, error)
	Open(sealed, boundTo []byte) ([]byte, error)
	SealedWithThisKey(sealedPrefix []byte) bool
}

type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID, runID, serverName, serverID, toolName string, args map[string]any) error
}

type RegistryChangeNotifier interface {
	NotifyMCPRegistryChanged(context.Context) error
}

type Server struct {
	turingv1.UnimplementedWebhookServiceServer
	repo       *repository.Repository
	sealer     CredentialSealer
	audit      AuditRecorder
	approvals  ApprovalEnforcer
	notifier   RegistryChangeNotifier
	httpClient *http.Client
	lookupIP   backendegress.LookupIP
	now        func() time.Time
}

func New(repo *repository.Repository, sealer CredentialSealer, audit AuditRecorder) *Server {
	s := &Server{
		repo:     repo,
		sealer:   sealer,
		audit:    audit,
		lookupIP: net.DefaultResolver.LookupIPAddr,
		now:      time.Now,
	}
	s.httpClient = webhooksign.NewSafeHTTPClient(s.lookupIP, 30*time.Second)
	return s
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer)             { s.approvals = enforcer }
func (s *Server) SetRegistryChangeNotifier(notifier RegistryChangeNotifier) { s.notifier = notifier }
func (s *Server) SetHTTPClient(client *http.Client) {
	if client == nil {
		s.httpClient = webhooksign.NewSafeHTTPClient(s.lookupIP, 30*time.Second)
		return
	}
	s.httpClient = backendegress.NoRedirectClient(client)
}
func (s *Server) SetLookupIP(lookup backendegress.LookupIP) {
	if lookup == nil {
		lookup = net.DefaultResolver.LookupIPAddr
	}
	s.lookupIP = lookup
	s.httpClient = webhooksign.NewSafeHTTPClient(s.lookupIP, 30*time.Second)
}

func (s *Server) notifyRegistryChanged() {
	if s.notifier != nil {
		if err := s.notifier.NotifyMCPRegistryChanged(context.Background()); err != nil {
			log.Printf("notify runtime of webhook registry change: %v", err)
		}
	}
}

func (s *Server) CreateWebhook(ctx context.Context, req *turingv1.CreateWebhookRequest) (*turingv1.OutboundWebhook, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if !req.GetConsentAcknowledged() {
		return nil, status.Error(codes.PermissionDenied, "registering an outbound webhook requires explicit egress consent")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	authMode, grants, err := authModeFromProto(req.GetAuthMode())
	if err != nil {
		return nil, err
	}
	credential := strings.TrimSpace(req.GetCredential())
	if credential == "" {
		return nil, status.Error(codes.InvalidArgument, "credential is required")
	}
	if len(credential) > maxCredentialBytes {
		return nil, status.Error(codes.InvalidArgument, "credential is too long")
	}
	if strings.IndexFunc(credential, isForbiddenInCredential) >= 0 {
		return nil, status.Error(codes.InvalidArgument, "credential contains forbidden characters")
	}
	if authMode == repository.WebhookAuthModeStandardWebhooksHMAC {
		key, parseErr := webhooksign.ParseSecret(credential)
		webhooksign.ZeroBytes(key)
		if parseErr != nil {
			return nil, status.Error(codes.InvalidArgument, parseErr.Error())
		}
	}
	parsedURL, err := webhooksign.ParseWebhookURL(strings.TrimSpace(req.GetEndpoint()), false)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	webhookID := ids.New("wh")
	sealed, err := s.sealer.Seal([]byte(credential), []byte(webhookID))
	if err != nil {
		return nil, status.Error(codes.Internal, "could not store the webhook credential")
	}
	hook, err := s.repo.CreateOutboundWebhook(ctx, repository.NewOutboundWebhook{
		WebhookID:            webhookID,
		Name:                 req.GetName(),
		DisplayName:          req.GetDisplayName(),
		Endpoint:             parsedURL.Canonical,
		AuthMode:             authMode,
		CredentialCiphertext: sealed,
		CredentialHint:       redact(credential),
		GrantedScopes:        grants,
	})
	if err != nil {
		return nil, webhookError(err, "create outbound webhook failed")
	}
	s.record(ctx, "", "client", "", "webhook.created", hook.WebhookID, map[string]any{
		"name":         hook.Name,
		"displayName":  hook.DisplayName,
		"endpointHost": hook.EndpointHost,
		"authMode":     hook.AuthMode,
	})
	s.notifyRegistryChanged()
	return s.toProto(hook), nil
}

func (s *Server) ListWebhooks(ctx context.Context, _ *turingv1.ListWebhooksRequest) (*turingv1.ListWebhooksResponse, error) {
	hooks, err := s.repo.ListOutboundWebhooks(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list outbound webhooks failed")
	}
	resp := &turingv1.ListWebhooksResponse{
		Webhooks:                    make([]*turingv1.OutboundWebhook, 0, len(hooks)),
		CredentialStorageConfigured: s.sealer != nil,
	}
	if s.sealer == nil {
		resp.StorageUnconfiguredReason = unconfiguredReason
	}
	for _, hook := range hooks {
		resp.Webhooks = append(resp.Webhooks, s.toProto(hook))
	}
	return resp, nil
}

func (s *Server) GetWebhook(ctx context.Context, req *turingv1.GetWebhookRequest) (*turingv1.OutboundWebhook, error) {
	if req == nil || strings.TrimSpace(req.GetWebhookId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "webhook_id is required")
	}
	hook, err := s.repo.GetOutboundWebhook(ctx, req.GetWebhookId())
	if err != nil {
		return nil, webhookError(err, "get outbound webhook failed")
	}
	return s.toProto(hook), nil
}

func (s *Server) RevokeWebhook(ctx context.Context, req *turingv1.RevokeWebhookRequest) (*turingv1.OutboundWebhook, error) {
	if req == nil || strings.TrimSpace(req.GetWebhookId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "webhook_id is required")
	}
	hook, err := s.repo.RevokeOutboundWebhook(ctx, req.GetWebhookId())
	if err != nil {
		return nil, webhookError(err, "revoke outbound webhook failed")
	}
	s.record(ctx, "", "client", "", "webhook.revoked", hook.WebhookID, map[string]any{
		"name":         hook.Name,
		"displayName":  hook.DisplayName,
		"endpointHost": hook.EndpointHost,
	})
	s.notifyRegistryChanged()
	return s.toProto(hook), nil
}

func (s *Server) DeleteWebhook(ctx context.Context, req *turingv1.DeleteWebhookRequest) (*turingv1.DeleteWebhookResponse, error) {
	if req == nil || strings.TrimSpace(req.GetWebhookId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "webhook_id is required")
	}
	hook, err := s.repo.GetOutboundWebhook(ctx, req.GetWebhookId())
	if err != nil {
		return nil, webhookError(err, "delete outbound webhook failed")
	}
	if err := s.repo.DeleteOutboundWebhook(ctx, req.GetWebhookId()); err != nil {
		return nil, webhookError(err, "delete outbound webhook failed")
	}
	s.record(ctx, "", "client", "", "webhook.deleted", hook.WebhookID, map[string]any{
		"name":         hook.Name,
		"displayName":  hook.DisplayName,
		"endpointHost": hook.EndpointHost,
	})
	s.notifyRegistryChanged()
	return &turingv1.DeleteWebhookResponse{}, nil
}

func authModeFromProto(mode turingv1.WebhookAuthMode) (string, []string, error) {
	switch mode {
	case turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER:
		return repository.WebhookAuthModeBearer, []string{
			"Send HTTPS POST requests with JSON payloads authenticated via Authorization: Bearer.",
			"Each run requires remote egress consent and each trigger call requires approval unless policy is explicitly changed.",
		}, nil
	case turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC:
		return repository.WebhookAuthModeStandardWebhooksHMAC, []string{
			"Send HTTPS POST requests with JSON payloads signed via Standard Webhooks HMAC-SHA256.",
			"Each run requires remote egress consent and each trigger call requires approval unless policy is explicitly changed.",
		}, nil
	default:
		return "", nil, status.Error(codes.InvalidArgument, "auth_mode must be BEARER or STANDARD_WEBHOOKS_HMAC")
	}
}

func authModeToProto(mode string) turingv1.WebhookAuthMode {
	switch mode {
	case repository.WebhookAuthModeBearer:
		return turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_BEARER
	case repository.WebhookAuthModeStandardWebhooksHMAC:
		return turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC
	default:
		return turingv1.WebhookAuthMode_WEBHOOK_AUTH_MODE_UNSPECIFIED
	}
}

func statusToProto(value string) turingv1.WebhookStatus {
	switch value {
	case repository.WebhookStatusActive:
		return turingv1.WebhookStatus_WEBHOOK_STATUS_ACTIVE
	case repository.WebhookStatusRevoked:
		return turingv1.WebhookStatus_WEBHOOK_STATUS_REVOKED
	default:
		return turingv1.WebhookStatus_WEBHOOK_STATUS_UNSPECIFIED
	}
}

func (s *Server) toProto(hook repository.OutboundWebhook) *turingv1.OutboundWebhook {
	return &turingv1.OutboundWebhook{
		WebhookId:        hook.WebhookID,
		Name:             hook.Name,
		DisplayName:      hook.DisplayName,
		Endpoint:         hook.Endpoint,
		EndpointHost:     hook.EndpointHost,
		AuthMode:         authModeToProto(hook.AuthMode),
		CredentialHint:   hook.CredentialHint,
		Status:           statusToProto(hook.Status),
		GrantedScopes:    append([]string(nil), hook.GrantedScopes...),
		ConsentGrantedAt: parseTimestamp(hook.ConsentGrantedAt),
		RevokedAt:        parseTimestamp(hook.RevokedAt),
		CreatedAt:        parseTimestamp(hook.CreatedAt),
		UpdatedAt:        parseTimestamp(hook.UpdatedAt),
		CredentialUnreadable: len(hook.CredentialHeader) > 0 &&
			(s.sealer == nil || !s.sealer.SealedWithThisKey(hook.CredentialHeader)),
	}
}

func webhookError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrWebhookNotFound):
		return status.Error(codes.NotFound, "outbound webhook not found")
	case errors.Is(err, repository.ErrWebhookNameTaken):
		return status.Error(codes.AlreadyExists, "an outbound webhook with that name already exists")
	case errors.Is(err, repository.ErrWebhookNameInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWebhookDisplayInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWebhookEndpointInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWebhookAuthModeInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWebhookSecretRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWebhookConsentRequired):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, repository.ErrWebhookAlreadyRevoked):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrWebhookNotUsable):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrWebhookCapReached):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrWebhookEndpointTooLarge):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func redact(credential string) string {
	const revealed = 4
	const minLengthToReveal = 12
	if utf8.RuneCountInString(credential) < minLengthToReveal {
		return "••••••••"
	}
	runes := []rune(credential)
	return "••••••••" + string(runes[len(runes)-revealed:])
}

func isForbiddenInCredential(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

func parseTimestamp(value string) *timestamppb.Timestamp {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}

func (s *Server) record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.audit.Record(auditCtx, correlationID, actorType, actorID, action, target, payload); err != nil {
		log.Printf("record %s for %s: %v", action, target, err)
	}
}
