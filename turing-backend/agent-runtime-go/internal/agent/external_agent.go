package agent

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

// ExternalAgentProviderFunc resolves the provider for a run the user routed to
// an assistant that does not run on this machine.
//
// A function rather than another entry in the provider map, because the map is
// keyed by ModelProvider and every external agent shares one of those: what
// differs is the base URL, wire protocol, per-agent token budgets, and which
// credential to use, which are properties of the job, not of the process.
type ExternalAgentProviderFunc func(target *turingv1.ExternalAgentTarget) (llm.Provider, error)

// ErrExternalAgentRoutingUnavailable is returned when a routed job arrives at
// a runtime that was never given a way to reach external agents. Reported
// rather than silently running locally: a message the user addressed to Claude
// must not be quietly answered by the local model as though it had been.
var ErrExternalAgentRoutingUnavailable = errors.New("this runtime is not configured to reach external agents")

// NewExternalAgentProviderFunc builds the resolver the runtime uses in
// production.
//
// keys maps a credential name to an API key and comes from the process
// environment. The name travels on the job; the key never does, so a database
// copied off this machine, a job payload, and every gRPC message on the wire
// are all free of third-party secrets.
func NewExternalAgentProviderFunc(
	keys map[string]string,
	contextWindowTokens int,
	maxOutputTokens int,
	client *http.Client,
) ExternalAgentProviderFunc {
	return func(target *turingv1.ExternalAgentTarget) (llm.Provider, error) {
		if target == nil {
			return nil, ErrExternalAgentRoutingUnavailable
		}
		apiKey := keys[target.GetCredentialRef()]
		if apiKey == "" {
			// Names the credential, never a value, and says exactly where to
			// put the key. A run that fails with "unauthorized" from a vendor
			// sends the user to the wrong place.
			return nil, fmt.Errorf(
				"no API key named %q is configured: add it to TURING_AGENT_API_KEYS in turing-backend/.env and restart the backend",
				target.GetCredentialRef())
		}
		if target.GetBaseUrl() == "" {
			return nil, errors.New("this agent has no endpoint configured")
		}
		if target.GetContextWindowTokens() < 0 || target.GetMaxOutputTokens() < 0 {
			return nil, errors.New("external agent token budget must not be negative")
		}
		window := contextWindowTokens
		if target.GetContextWindowTokens() > 0 {
			window = int(target.GetContextWindowTokens())
		}
		maxOutput := maxOutputTokens
		if target.GetMaxOutputTokens() > 0 {
			maxOutput = int(target.GetMaxOutputTokens())
		} else if target.GetContextWindowTokens() > 0 && maxOutput >= window {
			// When an agent overrides only its context window to something at or
			// below the runtime's default output reserve, clamp the inherited
			// fallback rather than failing every run.
			maxOutput = max(1, window/4)
		}

		protocol, err := resolveExternalAgentWireProtocol(target)
		if err != nil {
			return nil, err
		}

		var provider llm.Provider
		switch protocol {
		case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES:
			provider, err = llm.NewAnthropicWithLimits(target.GetBaseUrl(), apiKey, client, window, maxOutput)
		case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI:
			provider, err = llm.NewGeminiWithLimits(target.GetBaseUrl(), apiKey, client, window, maxOutput)
		case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES:
			provider, err = llm.NewOpenAIResponsesWithLimits(target.GetBaseUrl(), apiKey, client, window, maxOutput)
		case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS:
			provider, err = llm.NewOpenAICompatibleWithLimits(target.GetBaseUrl(), apiKey, client, window, maxOutput)
		default:
			return nil, fmt.Errorf("unsupported external agent wire protocol %v", protocol)
		}
		if err != nil {
			return nil, fmt.Errorf("configure external agent provider: %w", err)
		}
		return provider, nil
	}
}

func resolveExternalAgentWireProtocol(target *turingv1.ExternalAgentTarget) (turingv1.ExternalAgentWireProtocol, error) {
	switch target.GetWireProtocol() {
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS,
		turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES,
		turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES,
		turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI:
		return target.GetWireProtocol(), nil
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED,
		turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO:
		switch target.GetProvider() {
		case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC:
			if isNativeVendorEndpoint(target.GetProvider(), target.GetBaseUrl()) {
				return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES, nil
			}
			return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS, nil
		case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_GOOGLE:
			if isNativeVendorEndpoint(target.GetProvider(), target.GetBaseUrl()) {
				return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI, nil
			}
			return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS, nil
		default:
			// OpenAI, xAI, Other, and legacy queued targets that predate
			// provider/wire_protocol fields stay on OpenAI chat completions.
			return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS, nil
		}
	default:
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED,
			fmt.Errorf("unsupported external agent wire protocol %v", target.GetWireProtocol())
	}
}

// isNativeVendorEndpoint reports whether baseURL is the vendor's official
// native API host and does not target an OpenAI-compatible shim path. Custom
// gateways and corporate proxies stay on OpenAI chat completions under AUTO so
// existing installations do not silently switch wire formats; users running a
// native Anthropic or Gemini proxy can select the explicit wire protocol.
func isNativeVendorEndpoint(provider turingv1.ExternalAgentProvider, baseURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return false
	}
	lowerPath := strings.ToLower(strings.TrimRight(parsed.Path, "/"))
	if strings.HasSuffix(lowerPath, "/chat/completions") {
		return false
	}
	for _, segment := range strings.Split(lowerPath, "/") {
		if segment == "openai" || segment == "openapi" {
			return false
		}
	}
	host := strings.ToLower(parsed.Hostname())
	switch provider {
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC:
		return host == "api.anthropic.com"
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_GOOGLE:
		return host == "generativelanguage.googleapis.com"
	default:
		return false
	}
}
