package embeddings

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewLocalClientRejectsNonLocalEndpoints(t *testing.T) {
	for _, rawURL := range []string{
		"https://api.openai.com/v1",
		"http://10.0.0.5:11434",
		"http://192.168.1.20:11434",
		"https://embeddings.example.com",
		"http://user:pass@localhost:11434",
		"http://localhost:11434?key=1",
	} {
		if _, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: rawURL,
			Model:   "nomic-embed-text",
		}, nil); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("NewLocalClient(%q) err = %v, want ErrInvalidConfig", rawURL, err)
		}
	}
	if _, err := NewLocalClient(LocalConfig{
		Engine:  "anthropic",
		BaseURL: "http://127.0.0.1:11434",
		Model:   "x",
	}, nil); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("unknown engine err = %v, want ErrInvalidConfig", err)
	}
}

func TestLocalClientOllamaAndOpenAIProtocols(t *testing.T) {
	t.Run("ollama /api/embed", func(t *testing.T) {
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			var req struct {
				Model string   `json:"model"`
				Input []string `json:"input"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Model != "nomic-embed-text" || len(req.Input) != 2 {
				http.Error(w, "bad input", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"embeddings": [][]float32{{1, 0, 0}, {0, 1, 0}},
			})
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "nomic-embed-text",
			Timeout: time.Second,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		vecs, err := client.Embed(context.Background(), []string{"bicycle", "cellar"})
		if err != nil {
			t.Fatalf("Embed: %v", err)
		}
		if gotPath != "/api/embed" || len(vecs) != 2 || len(vecs[0]) != 3 {
			t.Fatalf("gotPath=%q vecs=%v", gotPath, vecs)
		}
	})

	t.Run("openai /v1/embeddings respects index order", func(t *testing.T) {
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"index": 1, "embedding": []float32{0, 1}},
					{"index": 0, "embedding": []float32{1, 0}},
				},
			})
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOpenAI,
			BaseURL: srv.URL + "/v1",
			Model:   "local-embed",
			Timeout: time.Second,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		vecs, err := client.Embed(context.Background(), []string{"first", "second"})
		if err != nil {
			t.Fatalf("Embed: %v", err)
		}
		if gotPath != "/v1/embeddings" || vecs[0][0] != 1 || vecs[1][1] != 1 {
			t.Fatalf("gotPath=%q vecs=%v", gotPath, vecs)
		}
	})

	t.Run("refuses redirects to remote hosts", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://evil.example.com/v1/embeddings", http.StatusFound)
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "nomic-embed-text",
			Timeout: time.Second,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Embed(context.Background(), []string{"test"}); err == nil || !strings.Contains(err.Error(), "redirect") {
			t.Fatalf("redirect err = %v, want redirect refusal", err)
		}
	})

	t.Run("bounds slow embedder with timeout", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "nomic-embed-text",
			Timeout: 50 * time.Millisecond,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Embed(context.Background(), []string{"slow"}); !errors.Is(err, ErrEmbeddingFailed) {
			t.Fatalf("timeout err = %v, want ErrEmbeddingFailed", err)
		}
	})

	t.Run("ignores HTTP_PROXY for local endpoints", func(t *testing.T) {
		proxyHits := 0
		proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			proxyHits++
			http.Error(w, "proxy must not be used", http.StatusForbidden)
		}))
		defer proxySrv.Close()
		t.Setenv("HTTP_PROXY", proxySrv.URL)
		t.Setenv("http_proxy", proxySrv.URL)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{{1, 0}}})
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "nomic-embed-text",
			Timeout: time.Second,
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if tr, ok := client.http.Transport.(*http.Transport); !ok || tr.Proxy != nil {
			t.Fatalf("expected direct *http.Transport with Proxy == nil, got %#v", client.http.Transport)
		}
		if _, err := client.Embed(context.Background(), []string{"direct"}); err != nil {
			t.Fatalf("direct local embed failed: %v", err)
		}
		if proxyHits != 0 {
			t.Fatalf("HTTP_PROXY received %d requests, want 0", proxyHits)
		}
	})

	t.Run("nomic-embed query and document prefixes", func(t *testing.T) {
		var seen [][]string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			seen = append(seen, req.Input)
			vecs := make([][]float32, len(req.Input))
			for i := range vecs {
				vecs[i] = []float32{1, 0}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vecs})
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "nomic-embed-text",
			Timeout: time.Second,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := EmbedQueryText(context.Background(), client, "bike underground"); err != nil {
			t.Fatal(err)
		}
		if _, err := EmbedDocumentTexts(context.Background(), client, []string{"bicycle cellar"}); err != nil {
			t.Fatal(err)
		}
		if len(seen) != 2 || seen[0][0] != "search_query: bike underground" || seen[1][0] != "search_document: bicycle cellar" {
			t.Fatalf("nomic prefixes = %v", seen)
		}
	})

	t.Run("enforces status, dimension, truncation, and batch bounds", func(t *testing.T) {
		var lastInput string
		mode := "status"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if len(req.Input) > 0 {
				lastInput = req.Input[0]
			}
			switch mode {
			case "status":
				http.Error(w, "oops", http.StatusBadGateway)
			case "dims":
				_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{{1, 0}, {1, 0, 0}}})
			case "oversized":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(strings.Repeat("x", maxEmbedResponseBytes+16)))
			case "ok":
				_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{{1, 0}}})
			}
		}))
		defer srv.Close()

		client, err := NewLocalClient(LocalConfig{
			Engine:  EngineOllama,
			BaseURL: srv.URL,
			Model:   "bge-m3",
			Timeout: time.Second,
		}, srv.Client())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Embed(context.Background(), []string{"x"}); !errors.Is(err, ErrEmbeddingFailed) {
			t.Fatalf("non-200 err = %v, want ErrEmbeddingFailed", err)
		}
		mode = "dims"
		if _, err := client.Embed(context.Background(), []string{"a", "b"}); !errors.Is(err, ErrInvalidVector) {
			t.Fatalf("mismatched dims err = %v, want ErrInvalidVector", err)
		}
		mode = "oversized"
		if _, err := client.Embed(context.Background(), []string{"a"}); !errors.Is(err, ErrEmbeddingFailed) {
			t.Fatalf("oversized body err = %v, want ErrEmbeddingFailed", err)
		}
		tooMany := make([]string, maxBatchInputs+1)
		if _, err := client.Embed(context.Background(), tooMany); !errors.Is(err, ErrEmbeddingFailed) {
			t.Fatalf("oversized batch err = %v, want ErrEmbeddingFailed", err)
		}
		mode = "ok"
		longUTF8 := strings.Repeat("東", 7000) // 21,000 bytes > 16 KiB
		if _, err := client.Embed(context.Background(), []string{longUTF8}); err != nil {
			t.Fatalf("long input embed: %v", err)
		}
		if len(lastInput) > maxInputTextBytes || len(lastInput) == 0 || !strings.HasPrefix(lastInput, "東") {
			t.Fatalf("input truncation produced len=%d", len(lastInput))
		}
	})
}

func TestVectorEncodeDecodeAndCosine(t *testing.T) {
	a := []float32{3, 4}
	b := []float32{6, 8}
	c := []float32{-4, 3}
	blobA, normA, err := EncodeVector(a)
	if err != nil || math.Abs(normA-5) > 1e-6 {
		t.Fatalf("EncodeVector(a) norm=%v err=%v", normA, err)
	}
	decodedA, err := DecodeVector(blobA, 2)
	if err != nil || decodedA[0] != 3 || decodedA[1] != 4 {
		t.Fatalf("DecodeVector = %v, %v", decodedA, err)
	}
	if sim := CosineSimilarity(decodedA, normA, b, VectorNorm(b)); math.Abs(sim-1) > 1e-6 {
		t.Fatalf("parallel cosine = %v, want 1", sim)
	}
	if sim := CosineSimilarity(decodedA, normA, c, VectorNorm(c)); math.Abs(sim) > 1e-6 {
		t.Fatalf("orthogonal cosine = %v, want 0", sim)
	}
	if _, _, err := EncodeVector([]float32{float32(math.NaN())}); !errors.Is(err, ErrInvalidVector) {
		t.Fatalf("NaN vector err = %v, want ErrInvalidVector", err)
	}
	if _, err := DecodeVector([]byte{1, 2, 3}, 1); !errors.Is(err, ErrInvalidVector) {
		t.Fatalf("truncated blob err = %v, want ErrInvalidVector", err)
	}
}
