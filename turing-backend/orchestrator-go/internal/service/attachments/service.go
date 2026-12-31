package attachments

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/voice"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type Options struct {
	STT                     voice.STTProvider
	TTS                     voice.TTSProvider
	EphemeralAudioTTL       time.Duration
	EphemeralAudioTTLZeroOK bool
}

type Server struct {
	repo              *repository.Repository
	store             *attachmentstore.Store
	audit             AuditRecorder
	stt               voice.STTProvider
	tts               voice.TTSProvider
	ephemeralAudioTTL time.Duration
	now               func() time.Time
}

func New(repo *repository.Repository, store *attachmentstore.Store, audit AuditRecorder, opts Options) *Server {
	ttl := opts.EphemeralAudioTTL
	if ttl <= 0 && !opts.EphemeralAudioTTLZeroOK {
		ttl = time.Duration(voice.DefaultAudioTTLSeconds) * time.Second
	}
	return &Server{
		repo:              repo,
		store:             store,
		audit:             audit,
		stt:               opts.STT,
		tts:               opts.TTS,
		ephemeralAudioTTL: ttl,
		now:               time.Now,
	}
}

type publicServer struct {
	turingv1.UnimplementedAttachmentServiceServer
	s *Server
}

type internalServer struct {
	turingv1.UnimplementedAttachmentServiceServer
	s *Server
}

// NewPublicServer exposes only owner/client attachment and voice RPCs;
// FetchAttachmentForRuntime stays unimplemented on the public surface.
func NewPublicServer(s *Server) turingv1.AttachmentServiceServer {
	return &publicServer{s: s}
}

// NewInternalServer exposes only FetchAttachmentForRuntime for the least-
// privilege runtime worker identity.
func NewInternalServer(s *Server) turingv1.AttachmentServiceServer {
	return &internalServer{s: s}
}

func (p *publicServer) UploadAttachment(ctx context.Context, req *turingv1.UploadAttachmentRequest) (*turingv1.UploadAttachmentResponse, error) {
	return p.s.UploadAttachment(ctx, req)
}

func (p *publicServer) ListAttachments(ctx context.Context, req *turingv1.ListAttachmentsRequest) (*turingv1.ListAttachmentsResponse, error) {
	return p.s.ListAttachments(ctx, req)
}

func (p *publicServer) GetAttachment(ctx context.Context, req *turingv1.GetAttachmentRequest) (*turingv1.GetAttachmentResponse, error) {
	return p.s.GetAttachment(ctx, req)
}

func (p *publicServer) DeleteAttachment(ctx context.Context, req *turingv1.DeleteAttachmentRequest) (*turingv1.DeleteAttachmentResponse, error) {
	return p.s.DeleteAttachment(ctx, req)
}

func (p *publicServer) GetVoiceCapabilities(ctx context.Context, req *turingv1.GetVoiceCapabilitiesRequest) (*turingv1.VoiceCapabilities, error) {
	return p.s.GetVoiceCapabilities(ctx, req)
}

func (p *publicServer) TranscribeAudio(ctx context.Context, req *turingv1.TranscribeAudioRequest) (*turingv1.TranscribeAudioResponse, error) {
	return p.s.TranscribeAudio(ctx, req)
}

func (p *publicServer) SynthesizeSpeech(ctx context.Context, req *turingv1.SynthesizeSpeechRequest) (*turingv1.SynthesizeSpeechResponse, error) {
	return p.s.SynthesizeSpeech(ctx, req)
}

func (i *internalServer) FetchAttachmentForRuntime(ctx context.Context, req *turingv1.FetchAttachmentForRuntimeRequest) (*turingv1.FetchAttachmentForRuntimeResponse, error) {
	return i.s.FetchAttachmentForRuntime(ctx, req)
}

func (s *Server) UploadAttachment(ctx context.Context, req *turingv1.UploadAttachmentRequest) (*turingv1.UploadAttachmentResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	validated, err := attachmentstore.ValidateAndSanitize(req.GetDisplayName(), req.GetDeclaredMimeType(), req.GetContent())
	if err != nil {
		return nil, mapMediaError(err)
	}
	retention, expiresAt, err := s.resolveRetention(validated.Kind, req.GetRetention())
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateAttachment(ctx, repository.CreateAttachmentInput{
		SessionID:        strings.TrimSpace(req.GetSessionId()),
		Kind:             validated.Kind,
		MIMEType:         validated.MIMEType,
		DisplayName:      validated.DisplayName,
		Content:          validated.Content,
		SHA256:           validated.SHA256,
		Retention:        retention,
		Width:            validated.Width,
		Height:           validated.Height,
		MetadataStripped: validated.MetadataStripped,
		ExpiresAt:        expiresAt,
	})
	if err != nil {
		return nil, mapRepositoryError(err, "upload attachment failed")
	}
	return &turingv1.UploadAttachmentResponse{Attachment: toProtoAttachment(created)}, nil
}

func (s *Server) ListAttachments(ctx context.Context, req *turingv1.ListAttachmentsRequest) (*turingv1.ListAttachmentsResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	items, err := s.repo.ListAttachments(ctx, strings.TrimSpace(req.GetSessionId()), strings.TrimSpace(req.GetMessageId()))
	if err != nil {
		return nil, mapRepositoryError(err, "list attachments failed")
	}
	out := make([]*turingv1.Attachment, 0, len(items))
	for _, item := range items {
		out = append(out, toProtoAttachment(item))
	}
	return &turingv1.ListAttachmentsResponse{Attachments: out}, nil
}

func (s *Server) GetAttachment(ctx context.Context, req *turingv1.GetAttachmentRequest) (*turingv1.GetAttachmentResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" || strings.TrimSpace(req.GetAttachmentId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id and attachment_id are required")
	}
	item, err := s.repo.GetAttachment(ctx, strings.TrimSpace(req.GetSessionId()), strings.TrimSpace(req.GetAttachmentId()))
	if err != nil {
		return nil, mapRepositoryError(err, "get attachment failed")
	}
	resp := &turingv1.GetAttachmentResponse{Attachment: toProtoAttachment(item)}
	if req.GetIncludeContent() {
		if s.store == nil {
			return nil, status.Error(codes.FailedPrecondition, "attachment store is unavailable")
		}
		data, err := s.store.Read(item.StorageRelPath, item.SHA256, item.SizeBytes)
		if err != nil {
			return nil, status.Error(codes.Internal, "read attachment content failed")
		}
		resp.Content = data
	}
	return resp, nil
}

func (s *Server) DeleteAttachment(ctx context.Context, req *turingv1.DeleteAttachmentRequest) (*turingv1.DeleteAttachmentResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" || strings.TrimSpace(req.GetAttachmentId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id and attachment_id are required")
	}
	attachmentID := strings.TrimSpace(req.GetAttachmentId())
	if err := s.repo.DeleteAttachment(ctx, strings.TrimSpace(req.GetSessionId()), attachmentID); err != nil {
		return nil, mapRepositoryError(err, "delete attachment failed")
	}
	return &turingv1.DeleteAttachmentResponse{AttachmentId: attachmentID}, nil
}

func (s *Server) FetchAttachmentForRuntime(ctx context.Context, req *turingv1.FetchAttachmentForRuntimeRequest) (*turingv1.FetchAttachmentForRuntimeResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRunId()) == "" ||
		strings.TrimSpace(req.GetAssignmentAttemptId()) == "" ||
		strings.TrimSpace(req.GetAttachmentId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "run_id, assignment_attempt_id, and attachment_id are required")
	}
	if s.store == nil {
		return nil, status.Error(codes.FailedPrecondition, "attachment store is unavailable")
	}
	item, err := s.repo.GetAttachmentForRuntime(
		ctx,
		strings.TrimSpace(req.GetRunId()),
		strings.TrimSpace(req.GetAssignmentAttemptId()),
		strings.TrimSpace(req.GetAttachmentId()),
	)
	if err != nil {
		return nil, mapRepositoryError(err, "fetch attachment for runtime failed")
	}
	data, err := s.store.Read(item.StorageRelPath, item.SHA256, item.SizeBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "read attachment content failed")
	}
	return &turingv1.FetchAttachmentForRuntimeResponse{
		Attachment: toProtoAttachment(item),
		Content:    data,
	}, nil
}

func (s *Server) GetVoiceCapabilities(_ context.Context, _ *turingv1.GetVoiceCapabilitiesRequest) (*turingv1.VoiceCapabilities, error) {
	resp := &turingv1.VoiceCapabilities{
		LocalOnly:                true,
		EphemeralAudioTtlSeconds: int32(s.ephemeralAudioTTL / time.Second),
	}
	if s.stt != nil {
		info := s.stt.Info()
		resp.SttAvailable = true
		resp.SttEngine = info.Engine
		resp.SttModel = info.Model
	}
	if s.tts != nil {
		info := s.tts.Info()
		resp.TtsAvailable = true
		resp.TtsEngine = info.Engine
		resp.TtsModel = info.Model
		resp.TtsVoice = info.Voice
	}
	switch {
	case resp.SttAvailable && resp.TtsAvailable:
		resp.StatusDetail = "Local speech-to-text and text-to-speech are configured."
	case resp.SttAvailable:
		resp.StatusDetail = "Local speech-to-text is configured; text-to-speech is not configured."
	case resp.TtsAvailable:
		resp.StatusDetail = "Local text-to-speech is configured; speech-to-text is not configured."
	default:
		resp.StatusDetail = "Local voice is not configured. Set TURING_VOICE_STT_URL or TURING_VOICE_TTS_URL to a local server."
	}
	return resp, nil
}

func (s *Server) TranscribeAudio(ctx context.Context, req *turingv1.TranscribeAudioRequest) (*turingv1.TranscribeAudioResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	sessionID := strings.TrimSpace(req.GetSessionId())
	if err := s.requireActiveChatSession(ctx, sessionID); err != nil {
		return nil, err
	}
	if s.stt == nil {
		return nil, status.Error(codes.FailedPrecondition, "local speech-to-text is not configured")
	}
	attachmentID := strings.TrimSpace(req.GetAttachmentId())
	var (
		audioBytes   []byte
		mimeType     string
		displayName  string
		validated    attachmentstore.ValidatedMedia
		existingItem repository.Attachment
	)
	if attachmentID != "" {
		if len(req.GetAudioContent()) > 0 {
			return nil, status.Error(codes.InvalidArgument, "provide either attachment_id or audio_content, not both")
		}
		if s.store == nil {
			return nil, status.Error(codes.FailedPrecondition, "attachment store is unavailable")
		}
		item, err := s.repo.GetAttachment(ctx, sessionID, attachmentID)
		if err != nil {
			return nil, mapRepositoryError(err, "get audio attachment failed")
		}
		if item.Kind != backendegress.AttachmentKindAudio {
			return nil, status.Error(codes.InvalidArgument, "attachment is not audio")
		}
		data, err := s.store.Read(item.StorageRelPath, item.SHA256, item.SizeBytes)
		if err != nil {
			return nil, status.Error(codes.Internal, "read audio attachment failed")
		}
		existingItem = item
		audioBytes = data
		mimeType = item.MIMEType
		displayName = item.DisplayName
	} else {
		if len(req.GetAudioContent()) == 0 {
			return nil, status.Error(codes.InvalidArgument, "attachment_id or audio_content is required")
		}
		var err error
		validated, err = attachmentstore.ValidateAndSanitize(req.GetDisplayName(), req.GetDeclaredMimeType(), req.GetAudioContent())
		if err != nil {
			return nil, mapMediaError(err)
		}
		if validated.Kind != backendegress.AttachmentKindAudio {
			return nil, status.Error(codes.InvalidArgument, "uploaded content is not supported audio")
		}
		audioBytes = validated.Content
		mimeType = validated.MIMEType
		displayName = validated.DisplayName
	}

	result, err := s.stt.Transcribe(ctx, voice.TranscribeRequest{
		Audio:       audioBytes,
		MIMEType:    mimeType,
		DisplayName: displayName,
		Language:    strings.TrimSpace(req.GetLanguage()),
	})
	if err != nil {
		return nil, mapVoiceError(ctx, err, "transcribe audio failed")
	}

	resp := &turingv1.TranscribeAudioResponse{
		Transcript: result.Transcript,
		Language:   result.Language,
		DurationMs: result.LatencyMS,
	}
	if attachmentID != "" {
		if existingItem.Retention == backendegress.AttachmentRetentionEphemeral && s.ephemeralAudioTTL == 0 {
			_ = s.repo.DeleteAttachment(ctx, sessionID, existingItem.AttachmentID)
		} else {
			updated, err := s.repo.UpdateAttachmentTranscript(ctx, sessionID, existingItem.AttachmentID, result.Transcript)
			if err != nil {
				return nil, mapRepositoryError(err, "store audio transcript failed")
			}
			resp.Attachment = toProtoAttachment(updated)
		}
	} else if req.GetStageAttachment() && s.ephemeralAudioTTL > 0 {
		retention, expiresAt, err := s.resolveRetention(backendegress.AttachmentKindAudio, req.GetRetention())
		if err != nil {
			return nil, err
		}
		staged, err := s.repo.CreateAttachment(ctx, repository.CreateAttachmentInput{
			SessionID:   sessionID,
			Kind:        validated.Kind,
			MIMEType:    validated.MIMEType,
			DisplayName: validated.DisplayName,
			Content:     validated.Content,
			SHA256:      validated.SHA256,
			Retention:   retention,
			Transcript:  result.Transcript,
			ExpiresAt:   expiresAt,
		})
		if err != nil {
			return nil, mapRepositoryError(err, "stage transcribed audio failed")
		}
		resp.Attachment = toProtoAttachment(staged)
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, "", "client", "", "voice.transcribed", sessionID, map[string]any{
			"mimeType":  mimeType,
			"sizeBytes": len(audioBytes),
			"latencyMs": result.LatencyMS,
			"staged":    resp.Attachment != nil,
		})
	}
	return resp, nil
}

func (s *Server) SynthesizeSpeech(ctx context.Context, req *turingv1.SynthesizeSpeechRequest) (*turingv1.SynthesizeSpeechResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	sessionID := strings.TrimSpace(req.GetSessionId())
	if err := s.requireActiveChatSession(ctx, sessionID); err != nil {
		return nil, err
	}
	if s.tts == nil {
		return nil, status.Error(codes.FailedPrecondition, "local text-to-speech is not configured")
	}
	text := strings.TrimSpace(req.GetText())
	if text == "" || !utf8.ValidString(text) {
		return nil, status.Error(codes.InvalidArgument, "text is required and must be valid UTF-8")
	}
	result, err := s.tts.Synthesize(ctx, voice.SynthesizeRequest{
		Text:   text,
		Voice:  strings.TrimSpace(req.GetVoice()),
		Format: strings.TrimSpace(req.GetFormat()),
	})
	if err != nil {
		return nil, mapVoiceError(ctx, err, "synthesize speech failed")
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, "", "client", "", "voice.synthesized", sessionID, map[string]any{
			"mimeType":  result.MIMEType,
			"sizeBytes": len(result.Audio),
			"latencyMs": result.LatencyMS,
		})
	}
	return &turingv1.SynthesizeSpeechResponse{
		AudioContent: result.Audio,
		MimeType:     result.MIMEType,
		DurationMs:   result.LatencyMS,
	}, nil
}

// PurgeExpiredAttachments is registered on maintenance.Loop to enforce bounded
// ephemeral audio and abandoned staged-attachment retention.
func (s *Server) PurgeExpiredAttachments(ctx context.Context) error {
	_, err := s.repo.PurgeExpiredAttachments(ctx, s.now().UTC(), repository.DefaultPurgeExpiredLimit)
	return err
}

func (s *Server) requireActiveChatSession(ctx context.Context, sessionID string) error {
	state, err := s.repo.SessionWithdrawalState(ctx, sessionID)
	if err != nil {
		return mapRepositoryError(err, "check session failed")
	}
	if !state.Active {
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	}
	if state.Kind != "chat" {
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	}
	return nil
}

func (s *Server) resolveRetention(kind string, requested turingv1.AttachmentRetention) (string, *time.Time, error) {
	switch requested {
	case turingv1.AttachmentRetention_ATTACHMENT_RETENTION_UNSPECIFIED:
		if kind == backendegress.AttachmentKindAudio {
			if s.ephemeralAudioTTL <= 0 {
				return "", nil, status.Error(codes.FailedPrecondition,
					"ephemeral audio retention is disabled (TURING_VOICE_AUDIO_TTL_SECONDS=0); transcribe audio inline without staging")
			}
			exp := s.now().UTC().Add(s.ephemeralAudioTTL)
			return backendegress.AttachmentRetentionEphemeral, &exp, nil
		}
		return backendegress.AttachmentRetentionSession, nil, nil
	case turingv1.AttachmentRetention_ATTACHMENT_RETENTION_SESSION:
		return backendegress.AttachmentRetentionSession, nil, nil
	case turingv1.AttachmentRetention_ATTACHMENT_RETENTION_EPHEMERAL:
		if s.ephemeralAudioTTL <= 0 {
			return "", nil, status.Error(codes.FailedPrecondition,
				"ephemeral audio retention is disabled (TURING_VOICE_AUDIO_TTL_SECONDS=0); transcribe audio inline without staging")
		}
		exp := s.now().UTC().Add(s.ephemeralAudioTTL)
		return backendegress.AttachmentRetentionEphemeral, &exp, nil
	default:
		return "", nil, status.Error(codes.InvalidArgument, "attachment retention policy is unsupported")
	}
}

func mapMediaError(err error) error {
	switch {
	case errors.Is(err, attachmentstore.ErrEmptyAttachment),
		errors.Is(err, attachmentstore.ErrAttachmentTooLarge),
		errors.Is(err, attachmentstore.ErrUnsupportedMediaType),
		errors.Is(err, attachmentstore.ErrMIMETypeMismatch),
		errors.Is(err, attachmentstore.ErrUnsafeAttachment),
		errors.Is(err, attachmentstore.ErrInvalidImageDimension):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.InvalidArgument, "attachment failed media safety validation")
	}
}

func mapVoiceError(ctx context.Context, err error, fallback string) error {
	if errors.Is(err, context.Canceled) || ctx.Err() == context.Canceled {
		return status.Error(codes.Canceled, "voice operation cancelled")
	}
	if errors.Is(err, context.DeadlineExceeded) || ctx.Err() == context.DeadlineExceeded {
		return status.Error(codes.DeadlineExceeded, "voice operation timed out")
	}
	switch {
	case errors.Is(err, voice.ErrVoiceUnavailable):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, voice.ErrInvalidVoiceRequest):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, voice.ErrVoiceProviderFailed):
		return status.Error(codes.Unavailable, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func mapRepositoryError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrSessionNotFound):
		return status.Error(codes.NotFound, "session not found")
	case errors.Is(err, repository.ErrSessionDeleting):
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	case errors.Is(err, repository.ErrDelegationSessionReadOnly):
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	case errors.Is(err, repository.ErrAttachmentStoreUnavailable):
		return status.Error(codes.FailedPrecondition, "attachment store is unavailable")
	case errors.Is(err, repository.ErrAttachmentNotFound):
		return status.Error(codes.NotFound, "attachment not found")
	case errors.Is(err, repository.ErrAttachmentInvalid),
		errors.Is(err, repository.ErrAttachmentExpired),
		errors.Is(err, repository.ErrAttachmentAnchoredToActiveRun):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrAttachmentSessionLimitExceeded),
		errors.Is(err, repository.ErrAttachmentMessageLimitExceeded):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, repository.ErrAssignmentFenced):
		return status.Error(codes.PermissionDenied, "assignment attempt is fenced")
	case errors.Is(err, attachmentstore.ErrAttachmentCorrupted):
		return status.Error(codes.DataLoss, "attachment content hash mismatch")
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func toProtoAttachment(a repository.Attachment) *turingv1.Attachment {
	out := &turingv1.Attachment{
		AttachmentId:     a.AttachmentID,
		SessionId:        a.SessionID,
		MessageId:        a.MessageID,
		Kind:             kindToProto(a.Kind),
		MimeType:         a.MIMEType,
		DisplayName:      a.DisplayName,
		SizeBytes:        a.SizeBytes,
		Sha256:           a.SHA256,
		Retention:        retentionToProto(a.Retention),
		Width:            int32(a.Width),
		Height:           int32(a.Height),
		Transcript:       a.Transcript,
		MetadataStripped: a.MetadataStripped,
	}
	if ts, err := time.Parse(time.RFC3339Nano, a.CreatedAt); err == nil {
		out.CreatedAt = timestamppb.New(ts)
	}
	if a.ExpiresAt != "" {
		if ts, err := time.Parse(time.RFC3339Nano, a.ExpiresAt); err == nil {
			out.ExpiresAt = timestamppb.New(ts)
		}
	}
	return out
}

func kindToProto(kind string) turingv1.AttachmentKind {
	switch kind {
	case backendegress.AttachmentKindImage:
		return turingv1.AttachmentKind_ATTACHMENT_KIND_IMAGE
	case backendegress.AttachmentKindAudio:
		return turingv1.AttachmentKind_ATTACHMENT_KIND_AUDIO
	case backendegress.AttachmentKindFile:
		return turingv1.AttachmentKind_ATTACHMENT_KIND_FILE
	default:
		return turingv1.AttachmentKind_ATTACHMENT_KIND_UNSPECIFIED
	}
}

func retentionToProto(retention string) turingv1.AttachmentRetention {
	switch retention {
	case backendegress.AttachmentRetentionSession:
		return turingv1.AttachmentRetention_ATTACHMENT_RETENTION_SESSION
	case backendegress.AttachmentRetentionEphemeral:
		return turingv1.AttachmentRetention_ATTACHMENT_RETENTION_EPHEMERAL
	default:
		return turingv1.AttachmentRetention_ATTACHMENT_RETENTION_UNSPECIFIED
	}
}
