package agent

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

// applyFrozenCapabilities wraps provider with the run's frozen PROV-002
// capability snapshot captured at enqueue so later capability refreshes or
// provider configuration edits cannot rewrite an already-queued run's token
// budget.
func applyFrozenCapabilities(provider llm.Provider, frozen *turingv1.ProviderCapabilityRecord) llm.Provider {
	if llm.ProviderIsNil(provider) || frozen == nil || frozen.GetVersion() <= 0 {
		return provider
	}
	window := provider.ContextWindowTokens()
	if frozenWindow := int(frozen.GetContextWindowTokens()); frozenWindow > 1 {
		window = frozenWindow
	}
	maxOutput := provider.MaxOutputTokens()
	if frozenOutput := int(frozen.GetMaxOutputTokens()); frozenOutput > 0 {
		maxOutput = frozenOutput
	}
	if maxOutput >= window {
		maxOutput = max(1, window/4)
	}
	if window == provider.ContextWindowTokens() && maxOutput == provider.MaxOutputTokens() {
		return provider
	}
	base := &frozenCapabilityProvider{
		inner:               provider,
		contextWindowTokens: window,
		maxOutputTokens:     maxOutput,
	}
	if egressProvider, ok := provider.(llm.EgressProvider); ok {
		return &frozenEgressCapabilityProvider{
			frozenCapabilityProvider: base,
			egressEndpoint:           egressProvider.EgressEndpoint(),
		}
	}
	return base
}

type frozenCapabilityProvider struct {
	inner               llm.Provider
	contextWindowTokens int
	maxOutputTokens     int
}

var _ llm.Provider = (*frozenCapabilityProvider)(nil)

func (p *frozenCapabilityProvider) ID() string               { return p.inner.ID() }
func (p *frozenCapabilityProvider) ContextWindowTokens() int { return p.contextWindowTokens }
func (p *frozenCapabilityProvider) MaxOutputTokens() int     { return p.maxOutputTokens }

func (p *frozenCapabilityProvider) EstimateRequestTokens(req llm.ChatRequest) (int, error) {
	return p.inner.EstimateRequestTokens(req)
}

func (p *frozenCapabilityProvider) StreamChat(ctx context.Context, req llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	return p.inner.StreamChat(ctx, req)
}

type frozenEgressCapabilityProvider struct {
	*frozenCapabilityProvider
	egressEndpoint string
}

var _ llm.EgressProvider = (*frozenEgressCapabilityProvider)(nil)

func (p *frozenEgressCapabilityProvider) EgressEndpoint() string { return p.egressEndpoint }

func jobReasoningEffort(job *turingv1.AgentJob) string {
	if job == nil {
		return ""
	}
	if frozen := job.GetFrozenCapabilities(); frozen != nil && frozen.GetVersion() > 0 && !frozen.GetReasoning().GetSupported() {
		return ""
	}
	switch job.GetReasoningEffort() {
	case turingv1.ReasoningEffort_REASONING_EFFORT_LOW:
		return "low"
	case turingv1.ReasoningEffort_REASONING_EFFORT_MEDIUM:
		return "medium"
	case turingv1.ReasoningEffort_REASONING_EFFORT_HIGH:
		return "high"
	default:
		return ""
	}
}
