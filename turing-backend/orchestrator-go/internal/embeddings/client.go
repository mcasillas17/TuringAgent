// Package embeddings provides strictly local, zero-egress semantic embedding
// generation and cosine similarity helpers for MEM-013.
package embeddings

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	EngineOllama = "ollama"
	EngineOpenAI = "openai"

	DefaultOllamaURL   = "http://host.docker.internal:11434"
	DefaultOllamaModel = "nomic-embed-text"
	DefaultTimeout     = 1500 * time.Millisecond

	MaxDimensions         = 8192
	maxEmbedResponseBytes = 8 << 20
	maxBatchInputs        = 64
	maxInputTextBytes     = 16 << 10
)

var (
	ErrInvalidConfig   = errors.New("invalid local embeddings configuration")
	ErrInvalidVector   = errors.New("invalid embedding vector")
	ErrEmbeddingFailed = errors.New("local embedding request failed")
)

// Embedder turns bounded text slices into dense float32 vectors using a local
// model. Implementations must never send user text off-machine.
type Embedder interface {
	Model() string
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// PurposeEmbedder is an optional extension implemented by clients that apply
// model-specific query/document task prefixes (for example nomic-embed-text's
// "search_query: " and "search_document: " prefixes).
type PurposeEmbedder interface {
	Embedder
	EmbedQuery(ctx context.Context, query string) ([]float32, error)
	EmbedDocuments(ctx context.Context, documents []string) ([][]float32, error)
}

// EmbedQueryText embeds one retrieval query using PurposeEmbedder when supported.
func EmbedQueryText(ctx context.Context, embedder Embedder, query string) ([]float32, error) {
	if embedder == nil {
		return nil, ErrInvalidConfig
	}
	if pe, ok := embedder.(PurposeEmbedder); ok {
		return pe.EmbedQuery(ctx, query)
	}
	vecs, err := embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	if len(vecs) != 1 {
		return nil, fmt.Errorf("%w: got %d query vectors, want 1", ErrInvalidVector, len(vecs))
	}
	return vecs[0], nil
}

// EmbedDocumentTexts embeds stored documents using PurposeEmbedder when supported.
func EmbedDocumentTexts(ctx context.Context, embedder Embedder, docs []string) ([][]float32, error) {
	if embedder == nil {
		return nil, ErrInvalidConfig
	}
	if pe, ok := embedder.(PurposeEmbedder); ok {
		return pe.EmbedDocuments(ctx, docs)
	}
	return embedder.Embed(ctx, docs)
}

// LocalConfig configures the strictly same-machine embedding client.
type LocalConfig struct {
	Engine  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

// LocalClient calls a same-machine Ollama (/api/embed) or OpenAI-compatible
// (/v1/embeddings) endpoint. Redirects and non-local endpoints are refused.
type LocalClient struct {
	engine  string
	url     string
	model   string
	timeout time.Duration
	http    *http.Client
}

// NewLocalClient validates that cfg names a local-only endpoint and builds a
// redirect-refusing HTTP client.
func NewLocalClient(cfg LocalConfig, httpClient *http.Client) (*LocalClient, error) {
	engine := strings.ToLower(strings.TrimSpace(cfg.Engine))
	if engine == "" {
		engine = EngineOllama
	}
	if engine != EngineOllama && engine != EngineOpenAI {
		return nil, fmt.Errorf("%w: engine must be %q or %q", ErrInvalidConfig, EngineOllama, EngineOpenAI)
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" && engine == EngineOllama {
		baseURL = DefaultOllamaURL
	}
	endpoint, err := egress.ParseLocalEndpoint(baseURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" && engine == EngineOllama {
		model = DefaultOllamaModel
	}
	if model == "" || len(model) > 256 {
		return nil, fmt.Errorf("%w: model must be 1..256 bytes", ErrInvalidConfig)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	requestURL := endpoint.Canonical + "/api/embed"
	if engine == EngineOpenAI {
		if strings.HasSuffix(endpoint.Canonical, "/v1") {
			requestURL = endpoint.Canonical + "/embeddings"
		} else {
			requestURL = endpoint.Canonical + "/v1/embeddings"
		}
	}
	baseClient := directLocalHTTPClient(httpClient)
	return &LocalClient{
		engine:  engine,
		url:     requestURL,
		model:   model,
		timeout: timeout,
		http:    egress.NoRedirectClient(baseClient),
	}, nil
}

// directLocalHTTPClient clones the client and clears Transport.Proxy so
// HTTP_PROXY/HTTPS_PROXY (which Go honors for host.docker.internal) can never
// carry local messages or beliefs off-machine.
func directLocalHTTPClient(base *http.Client) *http.Client {
	var cloned http.Client
	if base != nil {
		cloned = *base
	}
	if cloned.Transport == nil {
		if def, ok := http.DefaultTransport.(*http.Transport); ok {
			t := def.Clone()
			t.Proxy = nil
			cloned.Transport = t
		}
	} else if t, ok := cloned.Transport.(*http.Transport); ok {
		ct := t.Clone()
		ct.Proxy = nil
		cloned.Transport = ct
	}
	return &cloned
}

func (c *LocalClient) Model() string { return c.model }

// EmbedQuery embeds a search query, prepending model-required query prefixes
// (such as nomic-embed's "search_query: ") without mutating other models.
func (c *LocalClient) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
	vecs, err := c.Embed(ctx, []string{c.applyTaskPrefix(query, true)})
	if err != nil {
		return nil, err
	}
	if len(vecs) != 1 {
		return nil, fmt.Errorf("%w: got %d query vectors, want 1", ErrInvalidVector, len(vecs))
	}
	return vecs[0], nil
}

// EmbedDocuments embeds stored messages or beliefs, prepending model-required
// document prefixes (such as nomic-embed's "search_document: ").
func (c *LocalClient) EmbedDocuments(ctx context.Context, documents []string) ([][]float32, error) {
	if len(documents) == 0 {
		return nil, nil
	}
	prefixed := make([]string, len(documents))
	for i, doc := range documents {
		prefixed[i] = c.applyTaskPrefix(doc, false)
	}
	return c.Embed(ctx, prefixed)
}

func (c *LocalClient) applyTaskPrefix(text string, isQuery bool) string {
	lowerModel := strings.ToLower(c.model)
	if !strings.HasPrefix(lowerModel, "nomic-embed") {
		return text
	}
	prefix := "search_document: "
	if isQuery {
		prefix = "search_query: "
	}
	if strings.HasPrefix(text, prefix) {
		return text
	}
	return prefix + text
}

func (c *LocalClient) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	if len(texts) > maxBatchInputs {
		return nil, fmt.Errorf("%w: batch size %d exceeds %d", ErrEmbeddingFailed, len(texts), maxBatchInputs)
	}
	prepared := make([]string, len(texts))
	for i, text := range texts {
		if len(text) > maxInputTextBytes {
			text = truncateUTF8(text, maxInputTextBytes)
		}
		prepared[i] = text
	}

	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	payload, err := json.Marshal(map[string]any{
		"model": c.model,
		"input": prepared,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: marshal request: %v", ErrEmbeddingFailed, err)
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("%w: build request: %v", ErrEmbeddingFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEmbeddingFailed, egress.RedactRedirectError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrEmbeddingFailed, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxEmbedResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read response: %v", ErrEmbeddingFailed, err)
	}
	if len(body) > maxEmbedResponseBytes {
		return nil, fmt.Errorf("%w: response exceeded %d bytes", ErrEmbeddingFailed, maxEmbedResponseBytes)
	}

	var vectors [][]float32
	switch c.engine {
	case EngineOllama:
		vectors, err = parseOllamaEmbedResponse(body, len(prepared))
	case EngineOpenAI:
		vectors, err = parseOpenAIEmbedResponse(body, len(prepared))
	default:
		return nil, fmt.Errorf("%w: unsupported engine", ErrEmbeddingFailed)
	}
	if err != nil {
		return nil, err
	}
	if err := validateVectorBatch(vectors, len(prepared)); err != nil {
		return nil, err
	}
	return vectors, nil
}

func parseOllamaEmbedResponse(body []byte, expected int) ([][]float32, error) {
	var parsed struct {
		Embeddings [][]float32 `json:"embeddings"`
		Embedding  []float32   `json:"embedding"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("%w: decode ollama response: %v", ErrEmbeddingFailed, err)
	}
	if len(parsed.Embeddings) > 0 {
		return parsed.Embeddings, nil
	}
	if expected == 1 && len(parsed.Embedding) > 0 {
		return [][]float32{parsed.Embedding}, nil
	}
	return nil, fmt.Errorf("%w: empty ollama embeddings", ErrEmbeddingFailed)
}

func parseOpenAIEmbedResponse(body []byte, expected int) ([][]float32, error) {
	var parsed struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("%w: decode openai response: %v", ErrEmbeddingFailed, err)
	}
	if len(parsed.Data) != expected {
		return nil, fmt.Errorf("%w: openai returned %d embeddings, want %d", ErrEmbeddingFailed, len(parsed.Data), expected)
	}
	out := make([][]float32, expected)
	seen := make([]bool, expected)
	for _, item := range parsed.Data {
		if item.Index < 0 || item.Index >= expected || seen[item.Index] {
			return nil, fmt.Errorf("%w: invalid openai embedding index %d", ErrEmbeddingFailed, item.Index)
		}
		seen[item.Index] = true
		out[item.Index] = item.Embedding
	}
	return out, nil
}

func validateVectorBatch(vectors [][]float32, expected int) error {
	if len(vectors) != expected {
		return fmt.Errorf("%w: got %d vectors, want %d", ErrInvalidVector, len(vectors), expected)
	}
	dims := 0
	for _, vec := range vectors {
		if len(vec) == 0 || len(vec) > MaxDimensions {
			return fmt.Errorf("%w: dimensions %d outside 1..%d", ErrInvalidVector, len(vec), MaxDimensions)
		}
		if dims == 0 {
			dims = len(vec)
		} else if len(vec) != dims {
			return fmt.Errorf("%w: inconsistent dimensions %d != %d", ErrInvalidVector, len(vec), dims)
		}
		for _, v := range vec {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return fmt.Errorf("%w: non-finite element", ErrInvalidVector)
			}
		}
	}
	return nil
}

// EncodeVector validates a dense float32 vector, encodes it as little-endian
// IEEE-754 bytes, and returns its L2 norm.
func EncodeVector(vec []float32) ([]byte, float64, error) {
	if len(vec) == 0 || len(vec) > MaxDimensions {
		return nil, 0, fmt.Errorf("%w: dimensions %d outside 1..%d", ErrInvalidVector, len(vec), MaxDimensions)
	}
	buf := make([]byte, len(vec)*4)
	var sumSq float64
	for i, v := range vec {
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, 0, fmt.Errorf("%w: non-finite element", ErrInvalidVector)
		}
		sumSq += f * f
		binary.LittleEndian.PutUint32(buf[i*4:(i+1)*4], math.Float32bits(v))
	}
	norm := math.Sqrt(sumSq)
	if math.IsNaN(norm) || math.IsInf(norm, 0) {
		return nil, 0, fmt.Errorf("%w: non-finite norm", ErrInvalidVector)
	}
	return buf, norm, nil
}

// DecodeVector decodes little-endian IEEE-754 float32 bytes of the declared dimension.
func DecodeVector(blob []byte, dimensions int) ([]float32, error) {
	if dimensions <= 0 || dimensions > MaxDimensions || len(blob) != dimensions*4 {
		return nil, fmt.Errorf("%w: blob size %d does not match %d dimensions", ErrInvalidVector, len(blob), dimensions)
	}
	out := make([]float32, dimensions)
	for i := range dimensions {
		v := math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4 : (i+1)*4]))
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return nil, fmt.Errorf("%w: non-finite stored element", ErrInvalidVector)
		}
		out[i] = v
	}
	return out, nil
}

// CosineSimilarity computes cosine similarity between two equal-dimension
// vectors with precomputed L2 norms, returning 0 on zero norm or mismatch.
func CosineSimilarity(a []float32, normA float64, b []float32, normB float64) float64 {
	if len(a) == 0 || len(a) != len(b) || normA <= 0 || normB <= 0 {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	sim := dot / (normA * normB)
	if math.IsNaN(sim) || math.IsInf(sim, 0) {
		return 0
	}
	if sim > 1 {
		return 1
	}
	if sim < -1 {
		return -1
	}
	return sim
}

// VectorNorm computes the L2 norm of a finite vector.
func VectorNorm(vec []float32) float64 {
	var sumSq float64
	for _, v := range vec {
		f := float64(v)
		sumSq += f * f
	}
	return math.Sqrt(sumSq)
}

// ContentHash returns the lowercase SHA-256 hex digest of content.
func ContentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && (s[end]&0xC0) == 0x80 {
		end--
	}
	return s[:end]
}
