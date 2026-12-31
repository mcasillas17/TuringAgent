// Package agents serves the user's list of external agents — assistants that
// do not run on this machine — and the routing of a conversation to one.
package agents

import (
	"context"
	"errors"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	turingv1.UnimplementedExternalAgentServiceServer
	repo *repository.Repository
	// credentials is the set of credential NAMES the backend can resolve. It
	// never holds a key. Enough to tell a client an agent will not work yet,
	// which is the difference between a page that admits a gap and one that
	// lets the user discover it by sending a message that fails.
	credentials map[string]struct{}
}

func New(repo *repository.Repository, credentialNames []string) *Server {
	credentials := make(map[string]struct{}, len(credentialNames))
	for _, name := range credentialNames {
		credentials[name] = struct{}{}
	}
	return &Server{repo: repo, credentials: credentials}
}

func (s *Server) CreateExternalAgent(ctx context.Context, req *turingv1.CreateExternalAgentRequest) (*turingv1.ExternalAgent, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	provider, err := providerToString(req.GetProvider())
	if err != nil {
		return nil, err
	}
	wireProtocol, err := wireProtocolToString(req.GetWireProtocol())
	if err != nil {
		return nil, err
	}
	capabilities, err := CapabilitiesFromProto(req.GetCapabilities())
	if err != nil {
		return nil, err
	}
	agent, err := s.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:         req.GetDisplayName(),
		Provider:            provider,
		BaseURL:             req.GetBaseUrl(),
		Model:               req.GetModel(),
		CredentialRef:       req.GetCredentialRef(),
		WireProtocol:        wireProtocol,
		ContextWindowTokens: int(req.GetContextWindowTokens()),
		MaxOutputTokens:     int(req.GetMaxOutputTokens()),
		SupportsVision:      req.GetSupportsVision(),
		Capabilities:        capabilities,
	})
	if err != nil {
		return nil, agentError(err, "create agent failed")
	}
	return s.toProto(agent), nil
}

func (s *Server) UpdateExternalAgent(ctx context.Context, req *turingv1.UpdateExternalAgentRequest) (*turingv1.ExternalAgent, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	provider, err := providerToString(req.GetProvider())
	if err != nil {
		return nil, err
	}
	wireProtocol, err := wireProtocolToString(req.GetWireProtocol())
	if err != nil {
		return nil, err
	}
	capabilities, err := CapabilitiesFromProto(req.GetCapabilities())
	if err != nil {
		return nil, err
	}
	agent, err := s.repo.UpdateExternalAgent(ctx, req.GetAgentId(), repository.ExternalAgentInput{
		DisplayName:         req.GetDisplayName(),
		Provider:            provider,
		BaseURL:             req.GetBaseUrl(),
		Model:               req.GetModel(),
		CredentialRef:       req.GetCredentialRef(),
		WireProtocol:        wireProtocol,
		ContextWindowTokens: int(req.GetContextWindowTokens()),
		MaxOutputTokens:     int(req.GetMaxOutputTokens()),
		SupportsVision:      req.GetSupportsVision(),
		Capabilities:        capabilities,
	})
	if err != nil {
		return nil, agentError(err, "update agent failed")
	}
	return s.toProto(agent), nil
}

func (s *Server) DeleteExternalAgent(ctx context.Context, req *turingv1.DeleteExternalAgentRequest) (*turingv1.DeleteExternalAgentResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := s.repo.DeleteExternalAgent(ctx, req.GetAgentId()); err != nil {
		return nil, agentError(err, "delete agent failed")
	}
	return &turingv1.DeleteExternalAgentResponse{}, nil
}

func (s *Server) ListExternalAgents(ctx context.Context, _ *turingv1.ListExternalAgentsRequest) (*turingv1.ListExternalAgentsResponse, error) {
	agents, err := s.repo.ListExternalAgents(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list agents failed")
	}
	return &turingv1.ListExternalAgentsResponse{Agents: s.toProtoList(agents)}, nil
}

func (s *Server) GetSessionAgent(ctx context.Context, req *turingv1.GetSessionAgentRequest) (*turingv1.SessionAgentResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	agent, routed, err := s.repo.GetSessionAgent(ctx, req.GetSessionId())
	if err != nil {
		return nil, agentError(err, "read conversation destination failed")
	}
	return s.sessionAgentResponse(agent, routed), nil
}

func (s *Server) SetSessionAgent(ctx context.Context, req *turingv1.SetSessionAgentRequest) (*turingv1.SessionAgentResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	agent, err := s.repo.SetSessionAgent(ctx, req.GetSessionId(), req.GetAgentId())
	if err != nil {
		return nil, agentError(err, "route conversation failed")
	}
	return s.sessionAgentResponse(agent, true), nil
}

func (s *Server) ClearSessionAgent(ctx context.Context, req *turingv1.ClearSessionAgentRequest) (*turingv1.SessionAgentResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := s.repo.ClearSessionAgent(ctx, req.GetSessionId()); err != nil {
		return nil, agentError(err, "return conversation to the local assistant failed")
	}
	// An empty agent is not an omission: it is the local assistant, which is
	// what the caller just asked for.
	return &turingv1.SessionAgentResponse{}, nil
}

func (s *Server) sessionAgentResponse(agent repository.ExternalAgent, routed bool) *turingv1.SessionAgentResponse {
	if !routed {
		return &turingv1.SessionAgentResponse{}
	}
	return &turingv1.SessionAgentResponse{Agent: s.toProto(agent)}
}

// agentError maps the repository's named failures to codes a client can act
// on. Everything else collapses to Internal with a fixed message, so a storage
// error never leaks its text to the caller.
func agentError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrExternalAgentNotFound):
		return status.Error(codes.NotFound, "agent not found")
	case errors.Is(err, repository.ErrSessionNotFound):
		return status.Error(codes.NotFound, "conversation not found")
	case errors.Is(err, repository.ErrSessionDeleting):
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	case errors.Is(err, repository.ErrDelegationSessionReadOnly):
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	case errors.Is(err, repository.ErrExternalAgentNameTaken):
		return status.Error(codes.AlreadyExists, "an agent with that name already exists")
	case errors.Is(err, repository.ErrExternalAgentNameEmpty):
		return status.Error(codes.InvalidArgument, "agent name is required")
	case errors.Is(err, repository.ErrExternalAgentNameTooLong):
		return status.Error(codes.InvalidArgument, "agent name is too long")
	case errors.Is(err, repository.ErrExternalAgentModelEmpty):
		return status.Error(codes.InvalidArgument, "agent model is required")
	case errors.Is(err, repository.ErrExternalAgentModelTooLong):
		return status.Error(codes.InvalidArgument, "agent model is too long")
	case errors.Is(err, repository.ErrExternalAgentBaseURLEmpty):
		return status.Error(codes.InvalidArgument, "agent base URL is required")
	case errors.Is(err, repository.ErrExternalAgentBaseURLInvalid):
		return status.Error(codes.InvalidArgument, "agent base URL must be an absolute http or https URL with no query or fragment")
	case errors.Is(err, repository.ErrExternalAgentBaseURLTooLong):
		return status.Error(codes.InvalidArgument, "agent base URL is too long")
	case errors.Is(err, repository.ErrExternalAgentBaseURLInsecure):
		return status.Error(codes.InvalidArgument, "an agent that is not on this machine must be reached over https")
	case errors.Is(err, repository.ErrExternalAgentBaseURLCredentials):
		return status.Error(codes.InvalidArgument,
			"the endpoint must not contain a username or password; put the API key in TURING_AGENT_API_KEYS and name it above")
	case errors.Is(err, repository.ErrExternalAgentCredentialRefEmpty):
		return status.Error(codes.InvalidArgument, "agent credential name is required")
	case errors.Is(err, repository.ErrExternalAgentCredentialRefFormat):
		return status.Error(codes.InvalidArgument, "agent credential name may only contain letters, digits, dot, dash and underscore")
	case errors.Is(err, repository.ErrExternalAgentCredentialRefLong):
		return status.Error(codes.InvalidArgument, "agent credential name is too long")
	case errors.Is(err, repository.ErrExternalAgentProviderInvalid):
		return status.Error(codes.InvalidArgument, "agent provider is unsupported")
	case errors.Is(err, repository.ErrExternalAgentWireProtocolInvalid):
		return status.Error(codes.InvalidArgument, repository.ErrExternalAgentWireProtocolInvalid.Error())
	case errors.Is(err, repository.ErrExternalAgentContextWindowInvalid):
		return status.Error(codes.InvalidArgument, repository.ErrExternalAgentContextWindowInvalid.Error())
	case errors.Is(err, repository.ErrExternalAgentMaxOutputInvalid):
		return status.Error(codes.InvalidArgument, repository.ErrExternalAgentMaxOutputInvalid.Error())
	case errors.Is(err, repository.ErrExternalAgentTokenBudgetInvalid):
		return status.Error(codes.InvalidArgument, repository.ErrExternalAgentTokenBudgetInvalid.Error())
	case errors.Is(err, repository.ErrProviderCapabilityInvalid):
		return status.Error(codes.InvalidArgument, repository.ErrProviderCapabilityInvalid.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

// providerToString rejects an unknown enum value rather than defaulting it.
// Defaulting would record a vendor the user did not pick against an endpoint
// their conversation is about to be sent to.
func providerToString(provider turingv1.ExternalAgentProvider) (string, error) {
	switch provider {
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC:
		return "anthropic", nil
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI:
		return "openai", nil
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_GOOGLE:
		return "google", nil
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_XAI:
		return "xai", nil
	case turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OTHER:
		return "other", nil
	default:
		return "", status.Error(codes.InvalidArgument, "agent provider is unsupported")
	}
}

// ProviderFromString converts a stored provider name to its proto enum.
func ProviderFromString(provider string) turingv1.ExternalAgentProvider {
	switch provider {
	case "anthropic":
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC
	case "openai":
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI
	case "google":
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_GOOGLE
	case "xai":
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_XAI
	case "other":
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OTHER
	default:
		// A row written by a later build. Reported as unspecified rather than
		// guessed at, because the label names who receives the conversation.
		return turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_UNSPECIFIED
	}
}

// wireProtocolToString defaults UNSPECIFIED to "auto" so older clients that do
// not send a wire protocol keep working, while rejecting unknown positive enum
// values from newer clients.
func wireProtocolToString(protocol turingv1.ExternalAgentWireProtocol) (string, error) {
	switch protocol {
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED,
		turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO:
		return "auto", nil
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS:
		return "openai_chat_completions", nil
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES:
		return "openai_responses", nil
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES:
		return "anthropic_messages", nil
	case turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI:
		return "google_gemini", nil
	default:
		return "", status.Error(codes.InvalidArgument, "agent wire protocol is unsupported")
	}
}

// WireProtocolFromString converts a stored external_agents.wire_protocol value
// to its proto enum, treating an empty string as AUTO.
func WireProtocolFromString(protocol string) turingv1.ExternalAgentWireProtocol {
	if protocol == "" {
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO
	}
	return TargetWireProtocolFromString(protocol)
}

// TargetWireProtocolFromString converts a frozen job target's wire protocol to
// its proto enum, preserving empty strings (legacy queued jobs) as UNSPECIFIED.
func TargetWireProtocolFromString(protocol string) turingv1.ExternalAgentWireProtocol {
	switch protocol {
	case "auto":
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO
	case "openai_chat_completions":
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS
	case "openai_responses":
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES
	case "anthropic_messages":
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES
	case "google_gemini":
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI
	default:
		return turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED
	}
}

func (s *Server) toProtoList(agents []repository.ExternalAgent) []*turingv1.ExternalAgent {
	converted := make([]*turingv1.ExternalAgent, 0, len(agents))
	for _, agent := range agents {
		converted = append(converted, s.toProto(agent))
	}
	return converted
}

func (s *Server) toProto(agent repository.ExternalAgent) *turingv1.ExternalAgent {
	_, available := s.credentials[agent.CredentialRef]
	effective := repository.EffectiveExternalAgentCapabilities(agent)
	return &turingv1.ExternalAgent{
		AgentId:     agent.AgentID,
		DisplayName: agent.DisplayName,
		Provider:    ProviderFromString(agent.Provider),
		BaseUrl:     agent.BaseURL,
		Model:       agent.Model,
		// The name of the key, never the key. There is no code path that could
		// put a secret on this message, because the server does not hold one.
		CredentialRef:       agent.CredentialRef,
		CredentialAvailable: available,
		CreatedAt:           parseTimestamp(agent.CreatedAt),
		UpdatedAt:           parseTimestamp(agent.UpdatedAt),
		WireProtocol:        WireProtocolFromString(agent.WireProtocol),
		ContextWindowTokens: int32(agent.ContextWindowTokens),
		MaxOutputTokens:     int32(agent.MaxOutputTokens),
		SupportsVision:      agent.SupportsVision,
		Capabilities:        CapabilitiesToProto(&effective),
	}
}

// CapabilitiesFromProto converts a wire ProviderCapabilityRecord to its
// repository form, rejecting unknown enum values fail-closed.
func CapabilitiesFromProto(rec *turingv1.ProviderCapabilityRecord) (*repository.ProviderCapabilityRecord, error) {
	if rec == nil {
		return nil, nil
	}
	source := ""
	switch rec.GetSource() {
	case turingv1.CapabilitySource_CAPABILITY_SOURCE_UNSPECIFIED:
		source = repository.CapabilitySourceConfig
	case turingv1.CapabilitySource_CAPABILITY_SOURCE_CONFIG:
		source = repository.CapabilitySourceConfig
	case turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED:
		source = repository.CapabilitySourceDiscovered
	case turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK:
		source = repository.CapabilitySourceFallback
	default:
		return nil, status.Error(codes.InvalidArgument, "capability source is unsupported")
	}
	modalities := make([]string, 0, len(rec.GetSupportedModalities()))
	for _, mod := range rec.GetSupportedModalities() {
		name, err := ModalityFromProto(mod)
		if err != nil {
			return nil, err
		}
		modalities = append(modalities, name)
	}
	var reasoning repository.ReasoningCapability
	if rc := rec.GetReasoning(); rc != nil {
		efforts := make([]string, 0, len(rc.GetSupportedEfforts()))
		for _, effort := range rc.GetSupportedEfforts() {
			name, err := ReasoningEffortFromProto(effort)
			if err != nil {
				return nil, err
			}
			if name == "" || name == repository.ReasoningEffortNone {
				return nil, status.Error(codes.InvalidArgument, "supported reasoning effort must be low, medium, or high")
			}
			efforts = append(efforts, name)
		}
		reasoning = repository.ReasoningCapability{
			Supported:            rc.GetSupported(),
			SupportedEfforts:     efforts,
			SupportsBudgetTokens: rc.GetSupportsBudgetTokens(),
		}
	}
	discoveredAt := ""
	if ts := rec.GetDiscoveredAt(); ts != nil && ts.IsValid() {
		discoveredAt = ts.AsTime().UTC().Format(time.RFC3339Nano)
	}
	normalized, err := repository.NormalizeProviderCapabilities(&repository.ProviderCapabilityRecord{
		Version:             int(rec.GetVersion()),
		Source:              source,
		ContextWindowTokens: int(rec.GetContextWindowTokens()),
		MaxOutputTokens:     int(rec.GetMaxOutputTokens()),
		SupportedModalities: modalities,
		SupportsTools:       rec.GetSupportsTools(),
		SupportsNativeUsage: rec.GetSupportsNativeUsage(),
		Reasoning:           reasoning,
		DiscoveredAt:        discoveredAt,
	})
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return normalized, nil
}

// CapabilitiesToProto converts a repository ProviderCapabilityRecord to its
// wire representation.
func CapabilitiesToProto(rec *repository.ProviderCapabilityRecord) *turingv1.ProviderCapabilityRecord {
	if rec == nil {
		return nil
	}
	source := turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK
	switch rec.Source {
	case repository.CapabilitySourceConfig:
		source = turingv1.CapabilitySource_CAPABILITY_SOURCE_CONFIG
	case repository.CapabilitySourceDiscovered:
		source = turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED
	case repository.CapabilitySourceFallback:
		source = turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK
	}
	modalities := make([]turingv1.ModelModality, 0, len(rec.SupportedModalities))
	for _, mod := range rec.SupportedModalities {
		if protoMod := ModalityToProto(mod); protoMod != turingv1.ModelModality_MODEL_MODALITY_UNSPECIFIED {
			modalities = append(modalities, protoMod)
		}
	}
	efforts := make([]turingv1.ReasoningEffort, 0, len(rec.Reasoning.SupportedEfforts))
	for _, effort := range rec.Reasoning.SupportedEfforts {
		if protoEffort := ReasoningEffortToProto(effort); protoEffort != turingv1.ReasoningEffort_REASONING_EFFORT_UNSPECIFIED {
			efforts = append(efforts, protoEffort)
		}
	}
	version := rec.Version
	if version <= 0 {
		version = repository.ProviderCapabilitySchemaVersion
	}
	return &turingv1.ProviderCapabilityRecord{
		Version:             int32(version),
		Source:              source,
		ContextWindowTokens: int32(rec.ContextWindowTokens),
		MaxOutputTokens:     int32(rec.MaxOutputTokens),
		SupportedModalities: modalities,
		SupportsTools:       rec.SupportsTools,
		SupportsNativeUsage: rec.SupportsNativeUsage,
		Reasoning: &turingv1.ReasoningCapability{
			Supported:            rec.Reasoning.Supported,
			SupportedEfforts:     efforts,
			SupportsBudgetTokens: rec.Reasoning.SupportsBudgetTokens,
		},
		DiscoveredAt: parseTimestamp(rec.DiscoveredAt),
	}
}

func ModalityFromProto(mod turingv1.ModelModality) (string, error) {
	switch mod {
	case turingv1.ModelModality_MODEL_MODALITY_TEXT:
		return repository.ModalityText, nil
	case turingv1.ModelModality_MODEL_MODALITY_VISION:
		return repository.ModalityVision, nil
	case turingv1.ModelModality_MODEL_MODALITY_AUDIO:
		return repository.ModalityAudio, nil
	default:
		return "", status.Error(codes.InvalidArgument, "modality is unsupported")
	}
}

func ModalityToProto(mod string) turingv1.ModelModality {
	switch mod {
	case repository.ModalityText:
		return turingv1.ModelModality_MODEL_MODALITY_TEXT
	case repository.ModalityVision:
		return turingv1.ModelModality_MODEL_MODALITY_VISION
	case repository.ModalityAudio:
		return turingv1.ModelModality_MODEL_MODALITY_AUDIO
	default:
		return turingv1.ModelModality_MODEL_MODALITY_UNSPECIFIED
	}
}

func ReasoningEffortFromProto(effort turingv1.ReasoningEffort) (string, error) {
	switch effort {
	case turingv1.ReasoningEffort_REASONING_EFFORT_UNSPECIFIED:
		return "", nil
	case turingv1.ReasoningEffort_REASONING_EFFORT_NONE:
		return repository.ReasoningEffortNone, nil
	case turingv1.ReasoningEffort_REASONING_EFFORT_LOW:
		return repository.ReasoningEffortLow, nil
	case turingv1.ReasoningEffort_REASONING_EFFORT_MEDIUM:
		return repository.ReasoningEffortMedium, nil
	case turingv1.ReasoningEffort_REASONING_EFFORT_HIGH:
		return repository.ReasoningEffortHigh, nil
	default:
		return "", status.Error(codes.InvalidArgument, "reasoning effort is unsupported")
	}
}

func ReasoningEffortToProto(effort string) turingv1.ReasoningEffort {
	switch effort {
	case repository.ReasoningEffortNone:
		return turingv1.ReasoningEffort_REASONING_EFFORT_NONE
	case repository.ReasoningEffortLow:
		return turingv1.ReasoningEffort_REASONING_EFFORT_LOW
	case repository.ReasoningEffortMedium:
		return turingv1.ReasoningEffort_REASONING_EFFORT_MEDIUM
	case repository.ReasoningEffortHigh:
		return turingv1.ReasoningEffort_REASONING_EFFORT_HIGH
	default:
		return turingv1.ReasoningEffort_REASONING_EFFORT_UNSPECIFIED
	}
}

func parseTimestamp(value string) *timestamppb.Timestamp {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}
