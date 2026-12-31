package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// CapabilitySchemaVersion is the current PROV-002 capability record version.
	CapabilitySchemaVersion = 1

	capabilityDiscoveryTimeout  = 2 * time.Second
	maxCapabilityDiscoveryBytes = 256 * 1024
)

// ProviderCapabilities is the runtime's versioned PROV-002 capability record
// for a configured or discovered model route.
type ProviderCapabilities struct {
	Version             int
	Source              turingv1.CapabilitySource
	ContextWindowTokens int
	MaxOutputTokens     int
	Modalities          []turingv1.ModelModality
	SupportsTools       bool
	SupportsNativeUsage bool
	ReasoningSupported  bool
	ReasoningEfforts    []turingv1.ReasoningEffort
	ReasoningBudget     bool
	DiscoveredAt        time.Time
}

// ToProto converts c into the wire ProviderCapabilityRecord.
func (c ProviderCapabilities) ToProto() *turingv1.ProviderCapabilityRecord {
	version := c.Version
	if version <= 0 {
		version = CapabilitySchemaVersion
	}
	modalities := append([]turingv1.ModelModality(nil), c.Modalities...)
	if len(modalities) == 0 {
		modalities = []turingv1.ModelModality{turingv1.ModelModality_MODEL_MODALITY_TEXT}
	}
	rec := &turingv1.ProviderCapabilityRecord{
		Version:             int32(version),
		Source:              c.Source,
		ContextWindowTokens: int32(c.ContextWindowTokens),
		MaxOutputTokens:     int32(c.MaxOutputTokens),
		SupportedModalities: modalities,
		SupportsTools:       c.SupportsTools,
		SupportsNativeUsage: c.SupportsNativeUsage,
		Reasoning: &turingv1.ReasoningCapability{
			Supported:            c.ReasoningSupported,
			SupportedEfforts:     append([]turingv1.ReasoningEffort(nil), c.ReasoningEfforts...),
			SupportsBudgetTokens: c.ReasoningBudget,
		},
	}
	if !c.DiscoveredAt.IsZero() {
		rec.DiscoveredAt = timestamppb.New(c.DiscoveredAt.UTC())
	}
	return rec
}

// ConservativeCapabilities returns safe, conservative PROV-002 defaults when
// discovery is skipped, unavailable, or incomplete.
func ConservativeCapabilities(engine string, contextWindowTokens, maxOutputTokens int) ProviderCapabilities {
	if contextWindowTokens <= 0 {
		contextWindowTokens = DefaultContextWindowTokens
	}
	if maxOutputTokens <= 0 || maxOutputTokens >= contextWindowTokens {
		maxOutputTokens = min(DefaultMaxOutputTokens, max(1, contextWindowTokens/4))
	}
	nativeUsage := engine == LocalEngineOllama || engine == "openai_compatible"
	return ProviderCapabilities{
		Version:             CapabilitySchemaVersion,
		Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK,
		ContextWindowTokens: contextWindowTokens,
		MaxOutputTokens:     maxOutputTokens,
		Modalities:          []turingv1.ModelModality{turingv1.ModelModality_MODEL_MODALITY_TEXT},
		SupportsTools:       true,
		SupportsNativeUsage: nativeUsage,
		ReasoningSupported:  false,
	}
}

// DiscoverLocalCapabilities safely probes the configured local inference engine
// (Ollama /api/show or OpenAI-compatible /models) with bounded I/O, no
// redirects, no user data, and conservative clamping against operator-configured
// token limits. Any transport, HTTP, or parse error falls back safely to
// ConservativeCapabilities without failing worker startup.
func DiscoverLocalCapabilities(
	ctx context.Context,
	engine string,
	baseURL string,
	apiKey string,
	model string,
	configuredContext int,
	configuredMaxOutput int,
	client *http.Client,
) ProviderCapabilities {
	fallback := ConservativeCapabilities(engine, configuredContext, configuredMaxOutput)
	if strings.TrimSpace(baseURL) == "" || strings.TrimSpace(model) == "" {
		return fallback
	}
	if client == nil {
		client = http.DefaultClient
	}
	safeClient := egress.NoRedirectClient(client)
	probeCtx, cancel := context.WithTimeout(ctx, capabilityDiscoveryTimeout)
	defer cancel()

	switch engine {
	case LocalEngineOllama:
		discovered, ok := discoverOllamaCapabilities(probeCtx, safeClient, baseURL, model, fallback)
		if ok {
			return discovered
		}
	case LocalEngineOpenAI:
		discovered, ok := discoverLocalOpenAICapabilities(probeCtx, safeClient, baseURL, apiKey, model, fallback)
		if ok {
			return discovered
		}
	}
	return fallback
}

type ollamaShowResponse struct {
	Capabilities []string       `json:"capabilities"`
	ModelInfo    map[string]any `json:"model_info"`
}

func discoverOllamaCapabilities(
	ctx context.Context,
	client *http.Client,
	baseURL string,
	model string,
	fallback ProviderCapabilities,
) (ProviderCapabilities, bool) {
	reqBody, err := json.Marshal(map[string]string{"name": model})
	if err != nil {
		return fallback, false
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/api/show"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return fallback, false
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(httpReq)
	if err != nil {
		return fallback, false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fallback, false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCapabilityDiscoveryBytes+1))
	if err != nil || len(raw) == 0 || len(raw) > maxCapabilityDiscoveryBytes {
		return fallback, false
	}
	var parsed ollamaShowResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return fallback, false
	}
	out := fallback
	out.Source = turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED
	out.DiscoveredAt = time.Now().UTC()

	// Clamp context conservatively: never exceed the operator's configured
	// ceiling, and honor a smaller engine-reported context length so routing
	// does not over-promise capacity.
	if reportedCtx := extractOllamaContextLength(parsed.ModelInfo); reportedCtx > 0 && reportedCtx < out.ContextWindowTokens {
		out.ContextWindowTokens = reportedCtx
		if out.MaxOutputTokens >= out.ContextWindowTokens {
			out.MaxOutputTokens = max(1, out.ContextWindowTokens/4)
		}
	}

	if len(parsed.Capabilities) > 0 {
		modalities := []turingv1.ModelModality{turingv1.ModelModality_MODEL_MODALITY_TEXT}
		supportsTools := false
		supportsReasoning := false
		for _, capName := range parsed.Capabilities {
			switch strings.ToLower(strings.TrimSpace(capName)) {
			case "tools":
				supportsTools = true
			case "vision":
				if !slices.Contains(modalities, turingv1.ModelModality_MODEL_MODALITY_VISION) {
					modalities = append(modalities, turingv1.ModelModality_MODEL_MODALITY_VISION)
				}
			case "thinking", "reasoning":
				supportsReasoning = true
			}
		}
		sort.Slice(modalities, func(i, j int) bool { return modalities[i] < modalities[j] })
		out.Modalities = modalities
		out.SupportsTools = supportsTools
		out.ReasoningSupported = supportsReasoning
	}
	return out, true
}

func extractOllamaContextLength(modelInfo map[string]any) int {
	if len(modelInfo) == 0 {
		return 0
	}
	best := 0
	for key, val := range modelInfo {
		if !strings.HasSuffix(strings.ToLower(key), ".context_length") && strings.ToLower(key) != "context_length" {
			continue
		}
		if num, ok := val.(float64); ok && num > 1 && num <= MaxContextWindowTokens {
			n := int(num)
			if best == 0 || n < best {
				best = n
			}
		}
	}
	return best
}

type openAIModelsDiscoveryResponse struct {
	Data []struct {
		ID            string `json:"id"`
		ContextLength int    `json:"context_length"`
		MaxModelLen   int    `json:"max_model_len"`
	} `json:"data"`
}

func discoverLocalOpenAICapabilities(
	ctx context.Context,
	client *http.Client,
	baseURL string,
	apiKey string,
	model string,
	fallback ProviderCapabilities,
) (ProviderCapabilities, bool) {
	endpoint := strings.TrimRight(baseURL, "/") + "/models"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fallback, false
	}
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fallback, false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fallback, false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCapabilityDiscoveryBytes+1))
	if err != nil || len(raw) == 0 || len(raw) > maxCapabilityDiscoveryBytes {
		return fallback, false
	}
	var parsed openAIModelsDiscoveryResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return fallback, false
	}
	for _, entry := range parsed.Data {
		if entry.ID != model {
			continue
		}
		out := fallback
		out.Source = turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED
		out.DiscoveredAt = time.Now().UTC()
		reported := entry.ContextLength
		if reported <= 0 {
			reported = entry.MaxModelLen
		}
		if reported > 1 && reported < out.ContextWindowTokens {
			out.ContextWindowTokens = reported
			if out.MaxOutputTokens >= out.ContextWindowTokens {
				out.MaxOutputTokens = max(1, out.ContextWindowTokens/4)
			}
		}
		return out, true
	}
	return fallback, false
}

func normalizedReasoningEffort(effort string) string {
	switch strings.TrimSpace(strings.ToLower(effort)) {
	case "low", "medium", "high":
		return strings.TrimSpace(strings.ToLower(effort))
	default:
		return ""
	}
}

func reasoningBudgetTokens(effort string, maxOutputTokens int) int {
	switch normalizedReasoningEffort(effort) {
	case "low":
		return 1024
	case "medium":
		if maxOutputTokens > 2048 {
			return min(4096, maxOutputTokens/2)
		}
		return 1024
	case "high":
		if maxOutputTokens > 2048 {
			return min(8192, (maxOutputTokens*3)/4)
		}
		return 1024
	default:
		return 0
	}
}
