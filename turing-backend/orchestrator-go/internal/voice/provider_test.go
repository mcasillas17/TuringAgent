package voice

import (
	"context"
	"encoding/binary"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func minimalWAV() []byte {
	b := make([]byte, 48)
	copy(b[0:4], "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], 40)
	copy(b[8:12], "WAVE")
	copy(b[12:16], "fmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 16000)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], 4)
	return b
}

func TestLocalSTTAndTTSRoundTripAndCancellation(t *testing.T) {
	started := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/audio/transcriptions":
			if r.URL.Query().Get("hang") == "1" {
				started <- struct{}{}
				<-r.Context().Done()
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"text":"hello from local whisper","language":"en"}`))
		case "/v1/audio/speech":
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(minimalWAV())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	stt, err := NewLocalSTT(LocalSTTConfig{BaseURL: server.URL + "/v1", Model: "whisper-local"}, server.Client())
	if err != nil {
		t.Fatalf("NewLocalSTT: %v", err)
	}
	res, err := stt.Transcribe(context.Background(), TranscribeRequest{
		Audio:       minimalWAV(),
		MIMEType:    "audio/wav",
		DisplayName: "voice.wav",
		Language:    "en",
	})
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if res.Transcript != "hello from local whisper" || res.Language != "en" {
		t.Fatalf("unexpected STT result: %+v", res)
	}

	tts, err := NewLocalTTS(LocalTTSConfig{BaseURL: server.URL + "/v1", Model: "kokoro", Voice: "nova"}, server.Client())
	if err != nil {
		t.Fatalf("NewLocalTTS: %v", err)
	}
	spoken, err := tts.Synthesize(context.Background(), SynthesizeRequest{
		Text:   "Testing local synthesis.",
		Format: "wav",
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	if spoken.MIMEType != "audio/wav" || len(spoken.Audio) != len(minimalWAV()) {
		t.Fatalf("unexpected TTS result: mime=%q len=%d", spoken.MIMEType, len(spoken.Audio))
	}

	// Verify immediate context cancellation aborts an in-flight STT request.
	hangDone := make(chan struct{})
	hangServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
		case <-hangDone:
		}
	}))
	defer func() {
		close(hangDone)
		hangServer.Close()
	}()
	hangSTT, err := NewLocalSTT(LocalSTTConfig{BaseURL: hangServer.URL + "/v1"}, hangServer.Client())
	if err != nil {
		t.Fatal(err)
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_, err = hangSTT.Transcribe(cancelCtx, TranscribeRequest{Audio: minimalWAV(), MIMEType: "audio/wav"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Transcribe err = %v, want context.Canceled", err)
	}
}

func TestRemoteVoiceEndpointsRefusedAndLocalClientBypassesHTTPProxy(t *testing.T) {
	if _, err := NewLocalSTT(LocalSTTConfig{BaseURL: "https://api.example.com/v1"}, nil); err == nil {
		t.Fatal("expected remote STT URL to be refused")
	}
	if _, err := NewLocalTTS(LocalTTSConfig{BaseURL: "https://api.example.com/v1"}, nil); err == nil {
		t.Fatal("expected remote TTS URL to be refused")
	}

	// Setting HTTP_PROXY to an unreachable remote host must NEVER divert
	// local STT/TTS requests when using the default nil http.Client.
	t.Setenv("HTTP_PROXY", "http://198.51.100.1:9999")
	t.Setenv("http_proxy", "http://198.51.100.1:9999")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/audio/transcriptions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"text":"proxy bypassed","language":"en"}`))
		case "/v1/audio/speech":
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(minimalWAV())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	stt, err := NewLocalSTT(LocalSTTConfig{BaseURL: server.URL + "/v1"}, nil)
	if err != nil {
		t.Fatalf("NewLocalSTT: %v", err)
	}
	gotSTT, err := stt.Transcribe(context.Background(), TranscribeRequest{
		Audio:    minimalWAV(),
		MIMEType: "audio/wav",
	})
	if err != nil || gotSTT.Transcript != "proxy bypassed" {
		t.Fatalf("STT with HTTP_PROXY set = (%+v, %v), want direct local success", gotSTT, err)
	}

	tts, err := NewLocalTTS(LocalTTSConfig{BaseURL: server.URL + "/v1"}, nil)
	if err != nil {
		t.Fatalf("NewLocalTTS: %v", err)
	}
	gotTTS, err := tts.Synthesize(context.Background(), SynthesizeRequest{
		Text:   "direct local",
		Format: "wav",
	})
	if err != nil || len(gotTTS.Audio) == 0 {
		t.Fatalf("TTS with HTTP_PROXY set = (%+v, %v), want direct local success", gotTTS, err)
	}
}
