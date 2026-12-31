package repository

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
)

// ProviderCapabilitySchemaVersion is the current schema version stamped onto
// every PROV-002 capability record and frozen run snapshot.
const ProviderCapabilitySchemaVersion = 1

const (
	CapabilitySourceConfig     = "config"
	CapabilitySourceDiscovered = "discovered"
	CapabilitySourceFallback   = "fallback"

	ModalityText   = "text"
	ModalityVision = "vision"
	ModalityAudio  = "audio"

	ReasoningEffortNone   = "none"
	ReasoningEffortLow    = "low"
	ReasoningEffortMedium = "medium"
	ReasoningEffortHigh   = "high"

	defaultConservativeContextTokens   = 32768
	defaultConservativeMaxOutputTokens = 2048
)

var (
	ErrProviderCapabilityInvalid = errors.New("provider capability record is invalid")
)

// ReasoningCapability describes which reasoning controls a provider model
// supports (PROV-002).
type ReasoningCapability struct {
	Supported            bool     `json:"supported"`
	SupportedEfforts     []string `json:"supportedEfforts,omitempty"`
	SupportsBudgetTokens bool     `json:"supportsBudgetTokens,omitempty"`
}

// ProviderCapabilityRecord is a versioned capability snapshot for a model
// route (PROV-002). Stored on external_agents.capabilities_json, advertised by
// workers on ModelCapability, and frozen onto queued jobs and agent_runs so
// later capability refreshes never rewrite already-queued runs.
type ProviderCapabilityRecord struct {
	Version             int                 `json:"version"`
	Source              string              `json:"source"`
	ContextWindowTokens int                 `json:"contextWindowTokens"`
	MaxOutputTokens     int                 `json:"maxOutputTokens"`
	SupportedModalities []string            `json:"supportedModalities"`
	SupportsTools       bool                `json:"supportsTools"`
	SupportsNativeUsage bool                `json:"supportsNativeUsage"`
	Reasoning           ReasoningCapability `json:"reasoning"`
	DiscoveredAt        string              `json:"discoveredAt,omitempty"`
}

// Clone returns a deep copy of r so callers cannot mutate shared snapshots.
func (r *ProviderCapabilityRecord) Clone() *ProviderCapabilityRecord {
	if r == nil {
		return nil
	}
	cp := *r
	cp.SupportedModalities = append([]string(nil), r.SupportedModalities...)
	cp.Reasoning.SupportedEfforts = append([]string(nil), r.Reasoning.SupportedEfforts...)
	return &cp
}

// SupportsModality reports whether r supports the normalized modality name.
func (r ProviderCapabilityRecord) SupportsModality(modality string) bool {
	return slices.Contains(r.SupportedModalities, modality)
}

// SupportsReasoningEffort reports whether r supports the requested non-empty
// reasoning effort ("low", "medium", "high"). "none" and "" require nothing.
func (r ProviderCapabilityRecord) SupportsReasoningEffort(effort string) bool {
	effort = strings.TrimSpace(strings.ToLower(effort))
	if effort == "" || effort == ReasoningEffortNone {
		return true
	}
	if !r.Reasoning.Supported {
		return false
	}
	if len(r.Reasoning.SupportedEfforts) == 0 {
		return true
	}
	return slices.Contains(r.Reasoning.SupportedEfforts, effort)
}

// ValidModality reports whether modality is one of the closed PROV-002 values.
func ValidModality(modality string) bool {
	switch modality {
	case ModalityText, ModalityVision, ModalityAudio:
		return true
	default:
		return false
	}
}

// ValidReasoningEffort reports whether effort is one of the closed PROV-002
// reasoning effort names (excluding empty string).
func ValidReasoningEffort(effort string) bool {
	switch effort {
	case ReasoningEffortNone, ReasoningEffortLow, ReasoningEffortMedium, ReasoningEffortHigh:
		return true
	default:
		return false
	}
}

// NormalizeProviderCapabilities validates and canonicalizes an explicit
// capability record. A nil input returns (nil, nil).
func NormalizeProviderCapabilities(in *ProviderCapabilityRecord) (*ProviderCapabilityRecord, error) {
	if in == nil {
		return nil, nil
	}
	out := in.Clone()
	if out.Version == 0 {
		out.Version = ProviderCapabilitySchemaVersion
	}
	if out.Version < 1 || out.Version > ProviderCapabilitySchemaVersion {
		return nil, ErrProviderCapabilityInvalid
	}
	out.Source = strings.TrimSpace(strings.ToLower(out.Source))
	if out.Source == "" {
		out.Source = CapabilitySourceConfig
	}
	switch out.Source {
	case CapabilitySourceConfig, CapabilitySourceDiscovered, CapabilitySourceFallback:
	default:
		return nil, ErrProviderCapabilityInvalid
	}
	if out.ContextWindowTokens < 0 || out.ContextWindowTokens == 1 || out.ContextWindowTokens > maxExternalAgentContextWindowTokens {
		return nil, ErrProviderCapabilityInvalid
	}
	if out.MaxOutputTokens < 0 || out.MaxOutputTokens > maxExternalAgentMaxOutputTokens {
		return nil, ErrProviderCapabilityInvalid
	}
	if out.ContextWindowTokens > 0 && out.MaxOutputTokens > 0 && out.MaxOutputTokens >= out.ContextWindowTokens {
		return nil, ErrProviderCapabilityInvalid
	}
	if len(out.SupportedModalities) == 0 {
		out.SupportedModalities = []string{ModalityText}
	} else {
		seen := make(map[string]struct{}, len(out.SupportedModalities))
		cleaned := make([]string, 0, len(out.SupportedModalities))
		for _, raw := range out.SupportedModalities {
			mod := strings.TrimSpace(strings.ToLower(raw))
			if !ValidModality(mod) {
				return nil, ErrProviderCapabilityInvalid
			}
			if _, dup := seen[mod]; dup {
				continue
			}
			seen[mod] = struct{}{}
			cleaned = append(cleaned, mod)
		}
		sort.Strings(cleaned)
		out.SupportedModalities = cleaned
	}
	if len(out.Reasoning.SupportedEfforts) > 0 {
		if !out.Reasoning.Supported {
			return nil, ErrProviderCapabilityInvalid
		}
		seen := make(map[string]struct{}, len(out.Reasoning.SupportedEfforts))
		cleaned := make([]string, 0, len(out.Reasoning.SupportedEfforts))
		for _, raw := range out.Reasoning.SupportedEfforts {
			effort := strings.TrimSpace(strings.ToLower(raw))
			if effort != ReasoningEffortLow && effort != ReasoningEffortMedium && effort != ReasoningEffortHigh {
				return nil, ErrProviderCapabilityInvalid
			}
			if _, dup := seen[effort]; dup {
				continue
			}
			seen[effort] = struct{}{}
			cleaned = append(cleaned, effort)
		}
		sort.Strings(cleaned)
		out.Reasoning.SupportedEfforts = cleaned
	}
	out.DiscoveredAt = strings.TrimSpace(out.DiscoveredAt)
	return out, nil
}

// ConservativeModelCapabilities returns a conservative PROV-002 fallback
// record for a worker-served model when explicit/discovered metadata is absent.
func ConservativeModelCapabilities(provider string, maxContextTokens int) ProviderCapabilityRecord {
	ctx := maxContextTokens
	if ctx <= 0 {
		ctx = defaultConservativeContextTokens
	}
	maxOut := defaultConservativeMaxOutputTokens
	if maxOut >= ctx {
		maxOut = max(1, ctx/4)
	}
	return ProviderCapabilityRecord{
		Version:             ProviderCapabilitySchemaVersion,
		Source:              CapabilitySourceFallback,
		ContextWindowTokens: ctx,
		MaxOutputTokens:     maxOut,
		SupportedModalities: []string{ModalityText},
		SupportsTools:       true,
		SupportsNativeUsage: provider == "ollama" || provider == "openai_compatible",
		Reasoning:           ReasoningCapability{Supported: false},
	}
}

// ConservativeExternalAgentCapabilities returns conservative PROV-002 defaults
// for an external agent given its vendor, wire protocol, and configured token
// limits. Unknown/generic endpoints stay conservative (text-only, no inferred
// reasoning or vision).
func ConservativeExternalAgentCapabilities(
	provider string,
	wireProtocol string,
	contextWindow int,
	maxOutput int,
) ProviderCapabilityRecord {
	_ = provider
	_ = wireProtocol
	// Conservative fallback (PROV-002): never over-promise vision/audio or
	// reasoning controls for an unconfigured external model; operators declare
	// reasoning/modality capabilities explicitly on the ExternalAgent record.
	return ProviderCapabilityRecord{
		Version:             ProviderCapabilitySchemaVersion,
		Source:              CapabilitySourceFallback,
		ContextWindowTokens: contextWindow,
		MaxOutputTokens:     maxOutput,
		SupportedModalities: []string{ModalityText},
		SupportsTools:       true,
		SupportsNativeUsage: true,
		Reasoning:           ReasoningCapability{Supported: false},
	}
}

// EffectiveExternalAgentCapabilities returns the versioned capability record
// for agent, preferring explicit operator configuration and falling back to
// conservative defaults for unset fields.
func EffectiveExternalAgentCapabilities(agent ExternalAgent) ProviderCapabilityRecord {
	base := ConservativeExternalAgentCapabilities(
		agent.Provider,
		agent.WireProtocol,
		agent.ContextWindowTokens,
		agent.MaxOutputTokens,
	)
	if agent.Capabilities == nil {
		return base
	}
	merged := *agent.Capabilities.Clone()
	if merged.Version <= 0 {
		merged.Version = ProviderCapabilitySchemaVersion
	}
	if merged.Source == "" {
		merged.Source = CapabilitySourceConfig
	}
	if merged.ContextWindowTokens <= 0 {
		merged.ContextWindowTokens = agent.ContextWindowTokens
	}
	if merged.MaxOutputTokens <= 0 {
		merged.MaxOutputTokens = agent.MaxOutputTokens
	}
	if len(merged.SupportedModalities) == 0 {
		merged.SupportedModalities = []string{ModalityText}
	}
	return merged
}

func marshalProviderCapabilitiesJSON(rec *ProviderCapabilityRecord) (string, error) {
	if rec == nil {
		return "", nil
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalProviderCapabilitiesJSON(raw string) *ProviderCapabilityRecord {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	var rec ProviderCapabilityRecord
	if err := json.Unmarshal([]byte(trimmed), &rec); err != nil {
		return nil
	}
	normalized, err := NormalizeProviderCapabilities(&rec)
	if err != nil {
		return nil
	}
	return normalized
}

// IntersectProviderCapabilities computes the conservative intersection of
// multiple matching worker capability records so a frozen snapshot never
// over-promises a feature only one worker supports.
func IntersectProviderCapabilities(records []ProviderCapabilityRecord) *ProviderCapabilityRecord {
	if len(records) == 0 {
		return nil
	}
	result := *records[0].Clone()
	for _, next := range records[1:] {
		if next.Version > 0 && (result.Version == 0 || next.Version < result.Version) {
			result.Version = next.Version
		}
		if next.ContextWindowTokens > 0 && (result.ContextWindowTokens == 0 || next.ContextWindowTokens < result.ContextWindowTokens) {
			result.ContextWindowTokens = next.ContextWindowTokens
		}
		if next.MaxOutputTokens > 0 && (result.MaxOutputTokens == 0 || next.MaxOutputTokens < result.MaxOutputTokens) {
			result.MaxOutputTokens = next.MaxOutputTokens
		}
		result.SupportsTools = result.SupportsTools && next.SupportsTools
		result.SupportsNativeUsage = result.SupportsNativeUsage && next.SupportsNativeUsage
		result.SupportedModalities = intersectStrings(result.SupportedModalities, next.SupportedModalities)
		result.Reasoning.Supported = result.Reasoning.Supported && next.Reasoning.Supported
		result.Reasoning.SupportsBudgetTokens = result.Reasoning.SupportsBudgetTokens && next.Reasoning.SupportsBudgetTokens
		if !result.Reasoning.Supported {
			result.Reasoning.SupportedEfforts = nil
		} else if len(result.Reasoning.SupportedEfforts) == 0 {
			result.Reasoning.SupportedEfforts = append([]string(nil), next.Reasoning.SupportedEfforts...)
		} else if len(next.Reasoning.SupportedEfforts) > 0 {
			result.Reasoning.SupportedEfforts = intersectStrings(result.Reasoning.SupportedEfforts, next.Reasoning.SupportedEfforts)
		}
	}
	return &result
}

func intersectStrings(left, right []string) []string {
	if len(left) == 0 || len(right) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(right))
	for _, item := range right {
		set[item] = struct{}{}
	}
	out := make([]string, 0, len(left))
	for _, item := range left {
		if _, ok := set[item]; ok {
			out = append(out, item)
		}
	}
	sort.Strings(out)
	return out
}
