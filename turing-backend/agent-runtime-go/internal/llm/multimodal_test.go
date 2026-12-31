package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAllProvidersEncodeMultimodalImagesAndEstimateVisionTokensSafely(t *testing.T) {
	imgBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 1, 2, 3, 4}
	wantB64 := base64.StdEncoding.EncodeToString(imgBytes)
	wantDataURL := "data:image/png;base64," + wantB64
	req := ChatRequest{
		Model: "vision-model",
		Messages: []ChatMessage{{
			Role:    "user",
			Content: "What is in this diagram?",
			Images:  []ImagePart{{MIMEType: "image/png", Data: imgBytes}},
		}},
		MaxTokens: 256,
	}

	t.Run("Ollama", func(t *testing.T) {
		p, err := NewOllamaWithLimits("http://127.0.0.1:11434", http.DefaultClient, 8192, 512)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := p.marshalRequest(req)
		if err != nil {
			t.Fatalf("Ollama marshalRequest: %v", err)
		}
		var body struct {
			Messages []struct {
				Content string   `json:"content"`
				Images  []string `json:"images"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Messages) != 1 || len(body.Messages[0].Images) != 1 || body.Messages[0].Images[0] != wantB64 {
			t.Fatalf("unexpected Ollama images payload: %s", string(raw))
		}
		// Large 500 KiB image must still fit a 32K context estimate instead of counting base64 bytes as 200k tokens.
		bigReq := req
		bigReq.Messages = []ChatMessage{{
			Role:    "user",
			Content: "Describe",
			Images:  []ImagePart{{MIMEType: "image/png", Data: make([]byte, 512*1024)}},
		}}
		est, err := p.EstimateRequestTokens(bigReq)
		if err != nil {
			t.Fatal(err)
		}
		if est > 4096 {
			t.Fatalf("Ollama EstimateRequestTokens with 512 KiB image = %d, want bounded vision estimate <= 4096", est)
		}
	})

	t.Run("OpenAICompatible_and_LocalOpenAI", func(t *testing.T) {
		var captured string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			enc, _ := json.Marshal(payload)
			captured = string(enc)
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
		}))
		defer srv.Close()

		local, err := NewLocal(LocalOptions{
			Engine: LocalEngineOpenAI, BaseURL: srv.URL, Client: srv.Client(),
			ContextWindowTokens: 8192, MaxOutputTokens: 512,
		})
		if err != nil {
			t.Fatal(err)
		}
		ch, err := local.StreamChat(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		for range ch {
		}
		if !strings.Contains(captured, `"type":"image_url"`) || !strings.Contains(captured, wantDataURL) {
			t.Fatalf("LocalOpenAI/OpenAICompatible payload missing image_url part: %s", captured)
		}
	})

	t.Run("OpenAIResponses", func(t *testing.T) {
		p, err := NewOpenAIResponsesWithLimits("https://api.openai.com/v1", "k", http.DefaultClient, 8192, 512)
		if err != nil {
			t.Fatal(err)
		}
		raw, _, err := p.marshalRequest(req)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"type":"input_image"`) || !strings.Contains(string(raw), wantDataURL) {
			t.Fatalf("OpenAIResponses payload missing input_image: %s", string(raw))
		}
	})

	t.Run("Anthropic", func(t *testing.T) {
		p, err := NewAnthropicWithLimits("https://api.anthropic.com/v1", "k", http.DefaultClient, 8192, 512)
		if err != nil {
			t.Fatal(err)
		}
		raw, _, err := p.marshalRequest(req)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"type":"image"`) || !strings.Contains(string(raw), `"media_type":"image/png"`) || !strings.Contains(string(raw), wantB64) {
			t.Fatalf("Anthropic payload missing image block: %s", string(raw))
		}
	})

	t.Run("Gemini", func(t *testing.T) {
		p, err := NewGeminiWithLimits("https://generativelanguage.googleapis.com", "k", http.DefaultClient, 8192, 512)
		if err != nil {
			t.Fatal(err)
		}
		raw, _, err := p.marshalRequest(req)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"inlineData"`) || !strings.Contains(string(raw), `"mimeType":"image/png"`) || !strings.Contains(string(raw), wantB64) {
			t.Fatalf("Gemini payload missing inlineData part: %s", string(raw))
		}
	})
}
