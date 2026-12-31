package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
)

const (
	maxSTTResponseBytes    = 256 * 1024
	maxTTSResponseBytes    = attachmentstore.MaxAudioBytes
	maxTTSTextBytes        = 4096
	defaultVoiceTimeout    = 30 * time.Second
	defaultSTTModel        = "whisper-1"
	defaultTTSModel        = "tts-1"
	defaultTTSVoice        = "alloy"
	defaultAudioFormat     = "wav"
	maxTranscriptRunes     = 32 * 1024
	DefaultAudioTTLSeconds = 300
)

var (
	ErrVoiceUnavailable    = errors.New("voice provider is not configured")
	ErrInvalidVoiceRequest = errors.New("invalid voice request")
	ErrVoiceProviderFailed = errors.New("voice provider request failed")
)

type ProviderInfo struct {
	Engine   string
	Model    string
	Voice    string
	Endpoint string
}

type TranscribeRequest struct {
	Audio       []byte
	MIMEType    string
	DisplayName string
	Language    string
}

type TranscribeResult struct {
	Transcript string
	Language   string
	LatencyMS  int64
}

type SynthesizeRequest struct {
	Text   string
	Voice  string
	Format string
}

type SynthesizeResult struct {
	Audio     []byte
	MIMEType  string
	LatencyMS int64
}

type STTProvider interface {
	Info() ProviderInfo
	Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
}

type TTSProvider interface {
	Info() ProviderInfo
	Synthesize(ctx context.Context, req SynthesizeRequest) (SynthesizeResult, error)
}

type LocalSTTConfig struct {
	BaseURL string
	Model   string
	Timeout time.Duration
}

type LocalTTSConfig struct {
	BaseURL string
	Model   string
	Voice   string
	Timeout time.Duration
}

type OpenAICompatibleSTT struct {
	info   ProviderInfo
	client *http.Client
}

func buildLocalVoiceClient(baseURL, kind string, timeout time.Duration, client *http.Client) (string, *http.Client, error) {
	trimmed := strings.TrimSpace(baseURL)
	if trimmed == "" {
		return "", nil, ErrVoiceUnavailable
	}
	ep, err := backendegress.ParseLocalEndpoint(trimmed)
	if err != nil {
		return "", nil, fmt.Errorf("local voice %s endpoint: %w", kind, err)
	}
	if timeout <= 0 {
		timeout = defaultVoiceTimeout
	}
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	direct := backendegress.DirectLocalHTTPClient(client)
	return strings.TrimRight(ep.Canonical, "/"), backendegress.NoRedirectClient(direct), nil
}

// NewLocalSTT builds a strictly same-machine OpenAI-compatible Whisper/STT
// client with proxy bypass and redirect refusal.
func NewLocalSTT(cfg LocalSTTConfig, client *http.Client) (*OpenAICompatibleSTT, error) {
	endpoint, httpClient, err := buildLocalVoiceClient(cfg.BaseURL, "STT", cfg.Timeout, client)
	if err != nil {
		return nil, err
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = defaultSTTModel
	}
	return &OpenAICompatibleSTT{
		info: ProviderInfo{
			Engine:   "openai_compatible_local",
			Model:    model,
			Endpoint: endpoint,
		},
		client: httpClient,
	}, nil
}

func (p *OpenAICompatibleSTT) Info() ProviderInfo { return p.info }

func (p *OpenAICompatibleSTT) Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error) {
	if len(req.Audio) == 0 {
		return TranscribeResult{}, fmt.Errorf("%w: audio content is required", ErrInvalidVoiceRequest)
	}
	if len(req.Audio) > attachmentstore.MaxAudioBytes {
		return TranscribeResult{}, fmt.Errorf("%w: audio exceeds %d-byte limit", ErrInvalidVoiceRequest, attachmentstore.MaxAudioBytes)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := attachmentstore.SanitizeDisplayName(req.DisplayName, req.MIMEType)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return TranscribeResult{}, err
	}
	if _, err := part.Write(req.Audio); err != nil {
		return TranscribeResult{}, err
	}
	if err := writer.WriteField("model", p.info.Model); err != nil {
		return TranscribeResult{}, err
	}
	if err := writer.WriteField("response_format", "json"); err != nil {
		return TranscribeResult{}, err
	}
	if lang := strings.TrimSpace(req.Language); lang != "" {
		if err := writer.WriteField("language", lang); err != nil {
			return TranscribeResult{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return TranscribeResult{}, err
	}

	endpoint := p.info.Endpoint + "/audio/transcriptions"
	if strings.HasSuffix(p.info.Endpoint, "/audio/transcriptions") {
		endpoint = p.info.Endpoint
	}
	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return TranscribeResult{}, err
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := p.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return TranscribeResult{}, ctx.Err()
		}
		return TranscribeResult{}, fmt.Errorf("%w: %v", ErrVoiceProviderFailed, backendegress.RedactRedirectError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return TranscribeResult{}, fmt.Errorf("%w: STT server returned HTTP %d", ErrVoiceProviderFailed, resp.StatusCode)
	}
	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, maxSTTResponseBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return TranscribeResult{}, ctx.Err()
		}
		return TranscribeResult{}, fmt.Errorf("%w: read STT response: %v", ErrVoiceProviderFailed, err)
	}
	if len(rawResp) > maxSTTResponseBytes {
		return TranscribeResult{}, fmt.Errorf("%w: STT response exceeds %d bytes", ErrVoiceProviderFailed, maxSTTResponseBytes)
	}
	var parsed struct {
		Text     string `json:"text"`
		Language string `json:"language"`
	}
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return TranscribeResult{}, fmt.Errorf("%w: decode STT response", ErrVoiceProviderFailed)
	}
	text := strings.TrimSpace(parsed.Text)
	if !utf8.ValidString(text) {
		return TranscribeResult{}, fmt.Errorf("%w: STT transcript is not valid UTF-8", ErrVoiceProviderFailed)
	}
	if runes := []rune(text); len(runes) > maxTranscriptRunes {
		text = string(runes[:maxTranscriptRunes])
	}
	return TranscribeResult{
		Transcript: text,
		Language:   strings.TrimSpace(parsed.Language),
		LatencyMS:  time.Since(start).Milliseconds(),
	}, nil
}

type OpenAICompatibleTTS struct {
	info   ProviderInfo
	client *http.Client
}

// NewLocalTTS builds a strictly same-machine OpenAI-compatible TTS client with
// proxy bypass and redirect refusal.
func NewLocalTTS(cfg LocalTTSConfig, client *http.Client) (*OpenAICompatibleTTS, error) {
	endpoint, httpClient, err := buildLocalVoiceClient(cfg.BaseURL, "TTS", cfg.Timeout, client)
	if err != nil {
		return nil, err
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = defaultTTSModel
	}
	voiceName := strings.TrimSpace(cfg.Voice)
	if voiceName == "" {
		voiceName = defaultTTSVoice
	}
	return &OpenAICompatibleTTS{
		info: ProviderInfo{
			Engine:   "openai_compatible_local",
			Model:    model,
			Voice:    voiceName,
			Endpoint: endpoint,
		},
		client: httpClient,
	}, nil
}

func (p *OpenAICompatibleTTS) Info() ProviderInfo { return p.info }

func (p *OpenAICompatibleTTS) Synthesize(ctx context.Context, req SynthesizeRequest) (SynthesizeResult, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" || !utf8.ValidString(text) || len(text) > maxTTSTextBytes {
		return SynthesizeResult{}, fmt.Errorf("%w: text must be non-empty UTF-8 up to %d bytes", ErrInvalidVoiceRequest, maxTTSTextBytes)
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = defaultAudioFormat
	}
	expectedMIME, ok := ttsFormatMIME(format)
	if !ok {
		return SynthesizeResult{}, fmt.Errorf("%w: unsupported audio format %q", ErrInvalidVoiceRequest, format)
	}
	voiceName := strings.TrimSpace(req.Voice)
	if voiceName == "" {
		voiceName = p.info.Voice
	}
	payload, err := json.Marshal(map[string]string{
		"model":           p.info.Model,
		"input":           text,
		"voice":           voiceName,
		"response_format": format,
	})
	if err != nil {
		return SynthesizeResult{}, err
	}
	endpoint := p.info.Endpoint + "/audio/speech"
	if strings.HasSuffix(p.info.Endpoint, "/audio/speech") {
		endpoint = p.info.Endpoint
	}
	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return SynthesizeResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return SynthesizeResult{}, ctx.Err()
		}
		return SynthesizeResult{}, fmt.Errorf("%w: %v", ErrVoiceProviderFailed, backendegress.RedactRedirectError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SynthesizeResult{}, fmt.Errorf("%w: TTS server returned HTTP %d", ErrVoiceProviderFailed, resp.StatusCode)
	}
	audioBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxTTSResponseBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return SynthesizeResult{}, ctx.Err()
		}
		return SynthesizeResult{}, fmt.Errorf("%w: read TTS audio: %v", ErrVoiceProviderFailed, err)
	}
	if len(audioBytes) == 0 || len(audioBytes) > maxTTSResponseBytes {
		return SynthesizeResult{}, fmt.Errorf("%w: TTS audio payload is empty or exceeds %d bytes", ErrVoiceProviderFailed, maxTTSResponseBytes)
	}
	validated, err := attachmentstore.ValidateAndSanitize("speech."+format, expectedMIME, audioBytes)
	if err != nil || validated.Kind != backendegress.AttachmentKindAudio {
		return SynthesizeResult{}, fmt.Errorf("%w: TTS server returned invalid audio bytes", ErrVoiceProviderFailed)
	}
	return SynthesizeResult{
		Audio:     validated.Content,
		MIMEType:  validated.MIMEType,
		LatencyMS: time.Since(start).Milliseconds(),
	}, nil
}

func ttsFormatMIME(format string) (string, bool) {
	switch format {
	case "wav":
		return "audio/wav", true
	case "mp3":
		return "audio/mpeg", true
	case "ogg":
		return "audio/ogg", true
	default:
		return "", false
	}
}
