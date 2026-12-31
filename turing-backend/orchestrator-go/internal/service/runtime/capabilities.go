package runtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	agentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/agents"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type LegacyCapabilityProfile struct {
	Models                      []*turingv1.ModelCapability
	AgentIds                    []turingv1.AgentId
	Tools                       []*turingv1.DiscoveredTool
	ExternalAgentCredentialRefs []string
	SupportsExternalAgents      bool
}

type registeredModelCapability struct {
	provider         string
	model            string
	maxContextTokens int
	// engine is the display label of the engine serving the model.
	engine         string
	supportsVision bool
	// capabilities holds the normalized versioned PROV-002 capability record
	// (populated from explicit/discovered metadata or conservative fallbacks).
	capabilities repository.ProviderCapabilityRecord
}

type registeredWorkerCapabilities struct {
	models                      []registeredModelCapability
	agentIDs                    map[string]struct{}
	tools                       map[string]struct{}
	externalAgentCredentialRefs map[string]struct{}
	maxConcurrentRuns           int
	remoteEgressDecisionVersion int
	teamProtocolVersion         int
	maxToolCallsPerRun          int
	maxToolIterations           int
	supportsAttachments         bool
}

func cloneRegisteredWorkerCapabilities(input *registeredWorkerCapabilities) *registeredWorkerCapabilities {
	if input == nil {
		return nil
	}
	cloned := &registeredWorkerCapabilities{
		models:                      append([]registeredModelCapability(nil), input.models...),
		agentIDs:                    make(map[string]struct{}, len(input.agentIDs)),
		tools:                       make(map[string]struct{}, len(input.tools)),
		externalAgentCredentialRefs: make(map[string]struct{}, len(input.externalAgentCredentialRefs)),
		maxConcurrentRuns:           input.maxConcurrentRuns,
		remoteEgressDecisionVersion: input.remoteEgressDecisionVersion,
		teamProtocolVersion:         input.teamProtocolVersion,
		maxToolCallsPerRun:          input.maxToolCallsPerRun,
		maxToolIterations:           input.maxToolIterations,
		supportsAttachments:         input.supportsAttachments,
	}
	for value := range input.agentIDs {
		cloned.agentIDs[value] = struct{}{}
	}
	for value := range input.tools {
		cloned.tools[value] = struct{}{}
	}
	for value := range input.externalAgentCredentialRefs {
		cloned.externalAgentCredentialRefs[value] = struct{}{}
	}
	return cloned
}

func decodeWorkerCapabilities(snapshot *turingv1.WorkerCapabilities) (*registeredWorkerCapabilities, []repository.DiscoveredTool, error) {
	if snapshot == nil {
		return nil, nil, fmt.Errorf("capabilities are required")
	}
	if snapshot.GetMaxConcurrentRuns() < 1 || snapshot.GetMaxConcurrentRuns() > maxWorkerConcurrentRuns {
		return nil, nil, fmt.Errorf("max_concurrent_runs must be between 1 and %d", maxWorkerConcurrentRuns)
	}
	if len(snapshot.GetAgentIds()) == 0 {
		return nil, nil, fmt.Errorf("at least one agent_id is required")
	}
	agentIDs := make(map[string]struct{}, len(snapshot.GetAgentIds()))
	for _, agentID := range snapshot.GetAgentIds() {
		name := agentIDName(agentID)
		if name == "" {
			return nil, nil, fmt.Errorf("agent_id %d is unsupported", agentID)
		}
		agentIDs[name] = struct{}{}
	}
	if len(snapshot.GetModels()) == 0 && len(snapshot.GetExternalAgentCredentialRefs()) == 0 {
		return nil, nil, fmt.Errorf("at least one model or external-agent credential ref is required")
	}
	models := make([]registeredModelCapability, 0, len(snapshot.GetModels()))
	seenModels := make(map[string]struct{}, len(snapshot.GetModels()))
	for _, advertised := range snapshot.GetModels() {
		if advertised == nil {
			return nil, nil, fmt.Errorf("model capability is required")
		}
		provider := modelProviderName(advertised.GetProvider())
		model := strings.TrimSpace(advertised.GetModel())
		if provider == "" {
			return nil, nil, fmt.Errorf("model provider %d is unsupported", advertised.GetProvider())
		}
		if model == "" {
			return nil, nil, fmt.Errorf("model name is required")
		}
		if advertised.GetMaxContextTokens() < 0 {
			return nil, nil, fmt.Errorf("max_context_tokens must be non-negative")
		}
		if engine := advertised.GetEngine(); engine != "" {
			if err := backendegress.ValidateEngineLabel(engine); err != nil {
				return nil, nil, fmt.Errorf("model capability %s/%s engine %w", provider, model, err)
			}
		}
		key := provider + "\x00" + model
		if _, duplicate := seenModels[key]; duplicate {
			return nil, nil, fmt.Errorf("model capability %s/%s is duplicated", provider, model)
		}
		seenModels[key] = struct{}{}
		maxCtx := int(advertised.GetMaxContextTokens())
		capRec := repository.ConservativeModelCapabilities(provider, maxCtx)
		if advertised.GetCapabilities() != nil {
			decodedCaps, capErr := agentsvc.CapabilitiesFromProto(advertised.GetCapabilities())
			if capErr != nil {
				return nil, nil, fmt.Errorf("model capability %s/%s capabilities: %w", provider, model, capErr)
			}
			if decodedCaps != nil {
				capRec = *decodedCaps
				if capRec.ContextWindowTokens <= 0 && maxCtx > 0 {
					capRec.ContextWindowTokens = maxCtx
				}
				if maxCtx <= 0 && capRec.ContextWindowTokens > 0 {
					maxCtx = capRec.ContextWindowTokens
				}
			}
		}
		models = append(models, registeredModelCapability{
			provider:         provider,
			model:            model,
			maxContextTokens: maxCtx,
			engine:           advertised.GetEngine(),
			supportsVision:   advertised.GetSupportsVision(),
			capabilities:     capRec,
		})
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].provider == models[j].provider {
			return models[i].model < models[j].model
		}
		return models[i].provider < models[j].provider
	})
	discovered, err := decodeDiscoveredTools(snapshot.GetTools())
	if err != nil {
		return nil, nil, err
	}
	tools := make(map[string]struct{}, len(discovered))
	for _, tool := range discovered {
		tools[tool.ServerName+"/"+tool.ToolName] = struct{}{}
	}
	credentialRefs := make(map[string]struct{}, len(snapshot.GetExternalAgentCredentialRefs()))
	for _, advertised := range snapshot.GetExternalAgentCredentialRefs() {
		credentialRef := strings.TrimSpace(advertised)
		if credentialRef == "" {
			return nil, nil, fmt.Errorf("external-agent credential ref is required")
		}
		if credentialRef != advertised {
			return nil, nil, fmt.Errorf("external-agent credential ref %q is not normalized", advertised)
		}
		if _, duplicate := credentialRefs[credentialRef]; duplicate {
			return nil, nil, fmt.Errorf("external-agent credential ref %q is duplicated", credentialRef)
		}
		credentialRefs[credentialRef] = struct{}{}
	}
	if snapshot.GetMaxToolCallsPerRun() < 0 {
		return nil, nil, fmt.Errorf("max_tool_calls_per_run must be non-negative")
	}
	if snapshot.GetMaxToolIterations() < 0 {
		return nil, nil, fmt.Errorf("max_tool_iterations must be non-negative")
	}
	return &registeredWorkerCapabilities{
		models:                      models,
		agentIDs:                    agentIDs,
		tools:                       tools,
		externalAgentCredentialRefs: credentialRefs,
		maxConcurrentRuns:           int(snapshot.GetMaxConcurrentRuns()),
		remoteEgressDecisionVersion: int(snapshot.GetRemoteEgressDecisionVersion()),
		teamProtocolVersion:         int(snapshot.GetTeamProtocolVersion()),
		maxToolCallsPerRun:          int(snapshot.GetMaxToolCallsPerRun()),
		maxToolIterations:           int(snapshot.GetMaxToolIterations()),
		supportsAttachments:         snapshot.GetSupportsAttachments(),
	}, discovered, nil
}

func decodeLegacyWorkerCapabilities(profile *LegacyCapabilityProfile, ready *turingv1.RuntimeWorkerReady) (*registeredWorkerCapabilities, []repository.DiscoveredTool, error) {
	if profile == nil {
		return nil, nil, fmt.Errorf("legacy capability profile is not configured")
	}
	if ready == nil {
		return nil, nil, fmt.Errorf("worker_ready is required")
	}
	if agentIDName(ready.GetAgentId()) == "" {
		return nil, nil, fmt.Errorf("worker ready agent_id %d is unsupported", ready.GetAgentId())
	}
	agentSupported := false
	for _, agentID := range profile.AgentIds {
		if agentID == ready.GetAgentId() {
			agentSupported = true
			break
		}
	}
	if !agentSupported {
		return nil, nil, fmt.Errorf("worker ready agent_id %d is not in the legacy capability profile", ready.GetAgentId())
	}
	var discovered []repository.DiscoveredTool
	switch ready.GetToolDiscoveryStatus() {
	case turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_UNSPECIFIED:
		if len(ready.GetTools()) > 0 {
			var err error
			discovered, err = decodeDiscoveredTools(ready.GetTools())
			if err != nil {
				return nil, nil, err
			}
		} else if len(profile.Tools) > 0 {
			var err error
			discovered, err = decodeDiscoveredTools(profile.Tools)
			if err != nil {
				return nil, nil, err
			}
		}
	case turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE:
		var err error
		discovered, err = decodeDiscoveredTools(ready.GetTools())
		if err != nil {
			return nil, nil, err
		}
	case turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_FAILED:
		return nil, nil, fmt.Errorf("worker tool discovery failed")
	default:
		return nil, nil, fmt.Errorf("worker tool discovery status is invalid")
	}
	maxConcurrentRuns := int(ready.GetMaxConcurrentRuns())
	if maxConcurrentRuns <= 0 {
		maxConcurrentRuns = defaultMaxConcurrentRuns
	}
	if maxConcurrentRuns > maxWorkerConcurrentRuns {
		maxConcurrentRuns = maxWorkerConcurrentRuns
	}
	tools := make([]*turingv1.DiscoveredTool, 0, len(discovered))
	for _, tool := range discovered {
		tools = append(tools, &turingv1.DiscoveredTool{
			ServerName: tool.ServerName,
			ToolName:   tool.ToolName,
			Schema:     &structpb.Struct{},
		})
	}
	capabilities, _, err := decodeWorkerCapabilities(&turingv1.WorkerCapabilities{
		Models:                      profile.Models,
		AgentIds:                    profile.AgentIds,
		Tools:                       tools,
		MaxConcurrentRuns:           int32(maxConcurrentRuns),
		SupportsExternalAgents:      profile.SupportsExternalAgents || len(profile.ExternalAgentCredentialRefs) > 0,
		ExternalAgentCredentialRefs: profile.ExternalAgentCredentialRefs,
	})
	if err != nil {
		return nil, nil, err
	}
	return capabilities, discovered, nil
}

func agentIDName(agentID turingv1.AgentId) string {
	switch agentID {
	case turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT:
		return "general_assistant"
	default:
		return ""
	}
}

func modelProviderName(provider turingv1.ModelProvider) string {
	switch provider {
	case turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA:
		return backendegress.LocalProvider
	case turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE:
		return "openai_compatible"
	default:
		return ""
	}
}

type routingCandidate struct {
	capabilities *registeredWorkerCapabilities
}

type unavailableRoutingState struct {
	fingerprint   string
	lossPublished bool
}

const (
	pendingRoutingPageSize       = 128
	pendingRoutingRefreshTimeout = 5 * time.Second
)

// routeNeedsEgressAwareWorker answers the one question the version gate is
// about: does this job carry a frozen egress decision the worker will have to
// validate?
//
// A remote model and an external agent always do. So does a local model whose
// selected tools reach a remote MCP server or an integration — the run keeps
// the model on the machine and still sends the user's tool arguments off it,
// under the same decision. Gating on the model's destination alone let a
// pre-decision worker claim that job and fail it at execution time, which the
// user sees as a run that died rather than as a run still waiting.
//
// RemoteEgressDecision alone would be enough for every job the enqueue path
// builds; the other two are kept so a requirements value assembled without it
// still fails closed.
func routeNeedsEgressAwareWorker(route repository.RoutingRequirements) bool {
	return route.RemoteEgressDecision ||
		route.ModelProvider == "openai_compatible" ||
		route.ExternalAgent
}

func effectiveModelCapabilities(model registeredModelCapability) repository.ProviderCapabilityRecord {
	if model.capabilities.Version > 0 {
		return model.capabilities
	}
	return repository.ConservativeModelCapabilities(model.provider, model.maxContextTokens)
}

func modelCapabilitiesMatchRoute(capRec repository.ProviderCapabilityRecord, maxContextTokens int, route repository.RoutingRequirements) bool {
	ctxLimit := maxContextTokens
	if capRec.ContextWindowTokens > ctxLimit {
		ctxLimit = capRec.ContextWindowTokens
	}
	if route.RequiredContextTokens > 0 && ctxLimit < route.RequiredContextTokens {
		return false
	}
	if route.RequiredMaxOutputTokens > 0 && capRec.MaxOutputTokens < route.RequiredMaxOutputTokens {
		return false
	}
	if (len(route.RequestedTools) > 0 || len(route.SelectedTools) > 0) && !capRec.SupportsTools {
		return false
	}
	for _, modality := range route.RequiredModalities {
		if !capRec.SupportsModality(modality) {
			return false
		}
	}
	return capRec.SupportsReasoningEffort(route.ReasoningEffort)
}

func workerCapabilitiesSupportRoute(capabilities *registeredWorkerCapabilities, route repository.RoutingRequirements) bool {
	if capabilities == nil {
		return false
	}
	if routeNeedsEgressAwareWorker(route) &&
		capabilities.remoteEgressDecisionVersion < repository.RunEgressDecisionVersion {
		return false
	}
	if capabilities.teamProtocolVersion < route.MinimumTeamProtocolVersion {
		return false
	}
	if route.RequiresAttachments && !capabilities.supportsAttachments {
		return false
	}
	if _, ok := capabilities.agentIDs[route.AgentID]; !ok {
		return false
	}
	if route.ExternalAgent {
		if _, ok := capabilities.externalAgentCredentialRefs[route.ExternalAgentCredentialRef]; !ok ||
			(route.RequiresVision && !route.ExternalAgentSupportsVision) {
			return false
		}
		if route.ExternalAgentCapabilities == nil {
			if route.RequiredContextTokens > 0 {
				return false
			}
		} else {
			if !modelCapabilitiesMatchRoute(*route.ExternalAgentCapabilities, route.ExternalAgentCapabilities.ContextWindowTokens, route) {
				return false
			}
		}
	} else {
		modelSupported := false
		for _, model := range capabilities.models {
			if model.provider == route.ModelProvider &&
				model.model == route.Model &&
				(!route.RequiresVision || model.supportsVision) &&
				modelCapabilitiesMatchRoute(effectiveModelCapabilities(model), model.maxContextTokens, route) {
				modelSupported = true
				break
			}
		}
		if !modelSupported {
			return false
		}
	}
	for _, requestedTool := range route.RequestedTools {
		if _, ok := capabilities.tools[requestedTool]; !ok {
			return false
		}
	}
	for _, selectedTool := range route.SelectedTools {
		if _, ok := capabilities.tools[selectedTool]; !ok {
			return false
		}
	}
	minimumCapacity := route.MinimumWorkerMaxConcurrentRuns
	if minimumCapacity <= 0 {
		minimumCapacity = 1
	}
	return capabilities.maxConcurrentRuns >= minimumCapacity
}

func (s *Server) replaceWorkerCapabilities(
	ctx context.Context,
	workerID string,
	connectedWorker *worker,
	update *turingv1.RuntimeWorkerCapabilitiesUpdated,
) error {
	s.registryMu.RLock()
	defer s.registryMu.RUnlock()
	if update.GetWorkerId() == "" || update.GetRegistrationId() == "" || update.GetCapabilities() == nil {
		return status.Error(codes.InvalidArgument, "worker_id, registration_id, and capabilities are required")
	}
	if update.GetWorkerId() != workerID || update.GetRegistrationId() != connectedWorker.registrationID {
		return status.Error(codes.PermissionDenied, "capability update does not match the connected registration")
	}
	capabilities, discovered, err := decodeWorkerCapabilities(update.GetCapabilities())
	if err != nil {
		return status.Errorf(codes.InvalidArgument, "worker capabilities are invalid: %v", err)
	}
	capabilities, discovered, err = s.filterRegisteredWorkerTools(ctx, capabilities, discovered)
	if err != nil {
		return status.Error(codes.Internal, "filter worker tool capabilities")
	}

	s.mu.Lock()
	ownsRegistration := s.workers[workerID] == connectedWorker
	s.mu.Unlock()
	if !ownsRegistration {
		return status.Error(codes.PermissionDenied, "capability update registration is stale")
	}
	connectedWorker.mu.Lock()
	if connectedWorker.closed {
		connectedWorker.mu.Unlock()
		return status.Error(codes.Canceled, "worker is disconnected")
	}
	connectedWorker.mu.Unlock()

	if err := s.persistDiscoveredTools(ctx, workerID, connectedWorker, discovered); err != nil {
		return status.Error(codes.Internal, "persist worker tool capabilities")
	}
	connectedWorker.mu.Lock()
	if connectedWorker.closed {
		connectedWorker.mu.Unlock()
		return status.Error(codes.Canceled, "worker is disconnected")
	}
	connectedWorker.capabilities = capabilities
	connectedWorker.maxConcurrent = capabilities.maxConcurrentRuns
	connectedWorker.mu.Unlock()
	// Defer dispatch to the caller once updateMu and registryMu are released.
	_ = s.refreshPendingCapabilityStateAdvisoryWithoutDispatch(ctx, "worker capabilities changed", workerID, true, true)
	return nil
}

func (s *Server) ProviderCapabilities() map[turingv1.ModelProvider][]*turingv1.ModelCapability {
	type modelKey struct {
		provider turingv1.ModelProvider
		model    string
	}
	advertised := make(map[modelKey]int32)
	engines := make(map[modelKey][]string)
	vision := make(map[modelKey]bool)
	capRecords := make(map[modelKey][]repository.ProviderCapabilityRecord)
	for _, candidate := range s.liveRoutingCandidates(time.Now().UTC()) {
		for _, model := range candidate.capabilities.models {
			provider := modelProviderProto(model.provider)
			if provider == turingv1.ModelProvider_MODEL_PROVIDER_UNSPECIFIED {
				continue
			}
			if provider == turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE &&
				candidate.capabilities.remoteEgressDecisionVersion < repository.RunEgressDecisionVersion {
				continue
			}
			key := modelKey{provider: provider, model: model.model}
			current, present := advertised[key]
			if limit := int32(model.maxContextTokens); !present || limit > current {
				advertised[key] = limit
			}
			if model.engine != "" && !slices.Contains(engines[key], model.engine) {
				engines[key] = append(engines[key], model.engine)
			}
			if model.supportsVision {
				vision[key] = true
			}
			eff := effectiveModelCapabilities(model)
			capRecords[key] = append(capRecords[key], *eff.Clone())
		}
	}
	keys := make([]modelKey, 0, len(advertised))
	for key := range advertised {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].provider == keys[j].provider {
			return keys[i].model < keys[j].model
		}
		return keys[i].provider < keys[j].provider
	})
	out := make(map[turingv1.ModelProvider][]*turingv1.ModelCapability)
	for _, key := range keys {
		slices.Sort(engines[key])
		mergedCaps := repository.IntersectProviderCapabilities(capRecords[key])
		out[key.provider] = append(out[key.provider], &turingv1.ModelCapability{
			Provider:         key.provider,
			Model:            key.model,
			MaxContextTokens: advertised[key],
			Engine:           strings.Join(engines[key], ", "),
			SupportsVision:   vision[key],
			Capabilities:     agentsvc.CapabilitiesToProto(mergedCaps),
		})
	}
	return out
}

// ResolveRouteCapabilities returns the conservative versioned capability
// snapshot to freeze onto a queued run for route (PROV-002). Later capability
// refreshes on connected workers or external agents never rewrite an
// already-frozen snapshot.
func (s *Server) ResolveRouteCapabilities(route repository.RoutingRequirements) *repository.ProviderCapabilityRecord {
	if route.ExternalAgent {
		return route.ExternalAgentCapabilities.Clone()
	}
	candidates := s.matchingRoutingCandidates(route)
	records := make([]repository.ProviderCapabilityRecord, 0, len(candidates))
	for _, candidate := range candidates {
		for _, model := range candidate.capabilities.models {
			eff := effectiveModelCapabilities(model)
			if model.provider == route.ModelProvider && model.model == route.Model &&
				modelCapabilitiesMatchRoute(eff, model.maxContextTokens, route) {
				records = append(records, *eff.Clone())
				break
			}
		}
	}
	return repository.IntersectProviderCapabilities(records)
}

func (s *Server) RoutableDefaultModel(provider string, configured string) string {
	advertised := s.ProviderCapabilities()[modelProviderProto(provider)]
	for _, model := range advertised {
		if model.GetModel() == configured {
			return configured
		}
	}
	if len(advertised) > 0 {
		return advertised[0].GetModel()
	}
	return ""
}

func (s *Server) LiveToolNames() []string {
	unique := map[string]struct{}{}
	for _, candidate := range s.liveRoutingCandidates(time.Now().UTC()) {
		for tool := range candidate.capabilities.tools {
			unique[tool] = struct{}{}
		}
	}
	tools := make([]string, 0, len(unique))
	for tool := range unique {
		tools = append(tools, tool)
	}
	sort.Strings(tools)
	return tools
}

func (s *Server) matchingRoutingCandidates(route repository.RoutingRequirements) []routingCandidate {
	candidates := s.liveRoutingCandidates(time.Now().UTC())
	return filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
		if _, ok := capabilities.agentIDs[route.AgentID]; !ok {
			return false
		}
		if routeNeedsEgressAwareWorker(route) &&
			capabilities.remoteEgressDecisionVersion < repository.RunEgressDecisionVersion {
			return false
		}
		if capabilities.teamProtocolVersion < route.MinimumTeamProtocolVersion {
			return false
		}
		if route.RequiresAttachments && !capabilities.supportsAttachments {
			return false
		}
		if route.ExternalAgent {
			if _, ok := capabilities.externalAgentCredentialRefs[route.ExternalAgentCredentialRef]; !ok {
				return false
			}
			if route.RequiresVision && !route.ExternalAgentSupportsVision {
				return false
			}
			if route.ExternalAgentCapabilities != nil &&
				!modelCapabilitiesMatchRoute(*route.ExternalAgentCapabilities, route.ExternalAgentCapabilities.ContextWindowTokens, route) {
				return false
			}
		} else {
			matched := false
			for _, model := range capabilities.models {
				if model.provider == route.ModelProvider && model.model == route.Model &&
					(!route.RequiresVision || model.supportsVision) &&
					modelCapabilitiesMatchRoute(effectiveModelCapabilities(model), model.maxContextTokens, route) {
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
		for _, requested := range route.RequestedTools {
			if _, ok := capabilities.tools[requested]; !ok {
				return false
			}
		}
		minimumCapacity := route.MinimumWorkerMaxConcurrentRuns
		if minimumCapacity <= 0 {
			minimumCapacity = 1
		}
		return capabilities.maxConcurrentRuns >= minimumCapacity
	})
}

func (s *Server) EgressToolNames(route repository.RoutingRequirements) []string {
	if caps := s.ResolveRouteCapabilities(route); caps != nil && !caps.SupportsTools {
		return nil
	}
	candidates := s.matchingRoutingCandidates(route)
	if len(candidates) == 0 {
		return nil
	}
	common := make(map[string]struct{}, len(candidates[0].capabilities.tools))
	for tool := range candidates[0].capabilities.tools {
		common[tool] = struct{}{}
	}
	for _, candidate := range candidates[1:] {
		for tool := range common {
			if _, ok := candidate.capabilities.tools[tool]; !ok {
				delete(common, tool)
			}
		}
	}
	tools := make([]string, 0, len(common))
	for tool := range common {
		tools = append(tools, tool)
	}
	sort.Strings(tools)
	return tools
}

// RouteMaxToolCalls returns the tightest per-run tool-call ceiling advertised
// by live workers matching route, or 0 when no matching worker advertises one.
func (s *Server) RouteMaxToolCalls(route repository.RoutingRequirements) int {
	limit := 0
	for _, candidate := range s.matchingRoutingCandidates(route) {
		workerCap := candidate.capabilities.maxToolCallsPerRun
		if workerCap > 0 && (limit == 0 || workerCap < limit) {
			limit = workerCap
		}
	}
	return limit
}

// RouteMaxToolIterations returns the tightest per-run tool-iteration ceiling
// advertised by live workers matching route, or 0 when no matching worker
// advertises one.
func (s *Server) RouteMaxToolIterations(route repository.RoutingRequirements) int {
	limit := 0
	for _, candidate := range s.matchingRoutingCandidates(route) {
		workerCap := candidate.capabilities.maxToolIterations
		if workerCap > 0 && (limit == 0 || workerCap < limit) {
			limit = workerCap
		}
	}
	return limit
}

func (s *Server) AgentAvailable(agentID turingv1.AgentId) bool {
	name := agentIDName(agentID)
	if name == "" {
		return false
	}
	for _, candidate := range s.liveRoutingCandidates(time.Now().UTC()) {
		if _, ok := candidate.capabilities.agentIDs[name]; ok {
			return true
		}
	}
	return false
}

func modelProviderProto(provider string) turingv1.ModelProvider {
	switch provider {
	case backendegress.LocalProvider:
		return turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA
	case "openai_compatible":
		return turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE
	default:
		return turingv1.ModelProvider_MODEL_PROVIDER_UNSPECIFIED
	}
}

func (s *Server) refreshPendingCapabilityStateAdvisoryWithoutDispatch(
	ctx context.Context,
	cause string,
	workerID string,
	publishLosses bool,
	publishRestorations bool,
) bool {
	ctx, cancel := context.WithTimeout(ctx, pendingRoutingRefreshTimeout)
	defer cancel()
	followUp, err := s.refreshPendingCapabilityStateLocked(ctx, cause, workerID, publishLosses, publishRestorations)
	s.stopDelegatedTasks(followUp.stopped)
	if err != nil {
		log.Printf("refresh pending routing state after %s: %v", cause, err)
	}
	return followUp.continued
}

func (s *Server) refreshPendingCapabilityState(
	ctx context.Context,
	cause string,
	workerID string,
	publishLosses bool,
	publishRestorations bool,
) error {
	ctx, cancel := context.WithTimeout(ctx, pendingRoutingRefreshTimeout)
	defer cancel()
	followUp, err := s.refreshPendingCapabilityStateLocked(ctx, cause, workerID, publishLosses, publishRestorations)
	// Telling a worker and dispatching can both refresh this state in turn, so
	// they wait until the lock is released.
	s.stopDelegatedTasks(followUp.stopped)
	if followUp.continued {
		// An expired task was the last its parent delegated, so the sweep
		// queued that parent's continuation. Nothing else dispatches for a run
		// no worker ever held.
		if dispatchErr := s.DispatchPending(ctx); dispatchErr != nil {
			err = errors.Join(err, fmt.Errorf("dispatch continuation after queue expiry: %w", dispatchErr))
		}
	}
	return err
}

// queueExpiryFollowUp is what the sweep's expiries leave for after it: a
// continuation one of them queued, and the delegated tasks an expired turn
// stopped, whose workers have to be told.
type queueExpiryFollowUp struct {
	continued bool
	stopped   []string
}

func (f *queueExpiryFollowUp) add(other queueExpiryFollowUp) {
	f.continued = f.continued || other.continued
	f.stopped = append(f.stopped, other.stopped...)
}

// refreshPendingCapabilityStateLocked is the pass itself, under
// availabilityMu. It reports what its expiries left to do.
func (s *Server) refreshPendingCapabilityStateLocked(
	ctx context.Context,
	cause string,
	workerID string,
	publishLosses bool,
	publishRestorations bool,
) (followUp queueExpiryFollowUp, err error) {
	s.availabilityMu.Lock()
	defer s.availabilityMu.Unlock()

	nextUnavailable := make(map[string]unavailableRoutingState)
	previousPending := make(map[string]struct{}, len(s.unavailablePending))
	cursor := repository.PendingRoutingCursor{}
	for {
		work, nextCursor, err := s.repo.ListPendingRoutingWorkPage(ctx, cursor, pendingRoutingPageSize)
		if err != nil {
			return followUp, err
		}
		for _, item := range work {
			if _, tracked := s.unavailablePending[item.RunID]; tracked {
				previousPending[item.RunID] = struct{}{}
			}
			routingErr := s.ValidateRouting(ctx, item.Requirements)
			var detail *turingv1.RoutingUnavailableDetail
			observed := runoutcome.QueueWaitNone
			if routingErr != nil {
				if err := ctx.Err(); err != nil {
					return followUp, err
				}
				detail = routingDetail(routingErr)
				if detail == nil {
					return followUp, routingErr
				}
				observed = runoutcome.QueueWaitNoCompatibleWorker
			}
			// The durable observation is recorded in BOTH directions and
			// regardless of the notice flags above. Those flags govern advisory
			// step notices — whether this particular pass is the right one to
			// interrupt a user — while this is the authoritative state a
			// reopened conversation reads and the clock a bounded outcome is
			// measured from. Leaving it behind on a pass that happens not to
			// publish would let a restored queue keep telling a user, days
			// later, that nothing can run it.
			expired, expiry, err := s.applyQueueWaitPolicy(ctx, item, observed)
			if err != nil {
				return followUp, err
			}
			followUp.add(expiry)
			if expired {
				// The run is terminal: it is neither pending work with a
				// deadline nor a candidate for a loss or restoration notice.
				delete(nextUnavailable, item.RunID)
				delete(s.unavailablePending, item.RunID)
				delete(previousPending, item.RunID)
				continue
			}
			if routingErr == nil {
				continue
			}
			fingerprint := routingRequirementsFingerprint(item.Requirements)
			previous := s.unavailablePending[item.RunID]
			state := unavailableRoutingState{
				fingerprint:   fingerprint,
				lossPublished: previous.fingerprint == fingerprint && previous.lossPublished,
			}
			nextUnavailable[item.RunID] = state
			if !publishLosses || state.lossPublished {
				continue
			}
			label := routingRequirementLabel(detail.GetKind())
			requested := strings.Join(strings.Fields(detail.GetRequested()), " ")
			event, appended, err := s.repo.AppendPendingRunNotice(
				ctx,
				item.RunID,
				fmt.Sprintf("Waiting for a compatible worker: %s %q is unavailable", label, requested),
				map[string]any{
					"reason":                         "routing_capability_unavailable",
					"cause":                          cause,
					"workerId":                       workerID,
					"agentId":                        item.Requirements.AgentID,
					"provider":                       item.Requirements.ModelProvider,
					"model":                          item.Requirements.Model,
					"requiredTools":                  append([]string(nil), item.Requirements.RequestedTools...),
					"requiredContextTokens":          item.Requirements.RequiredContextTokens,
					"minimumWorkerMaxConcurrentRuns": item.Requirements.MinimumWorkerMaxConcurrentRuns,
					"minimumTeamProtocolVersion":     item.Requirements.MinimumTeamProtocolVersion,
					"externalAgent":                  item.Requirements.ExternalAgent,
					"unavailableCapability":          detail.GetKind().String(),
					"requested":                      detail.GetRequested(),
					"available":                      append([]string(nil), detail.GetAvailable()...),
				},
			)
			if err != nil {
				return followUp, err
			}
			if !appended {
				delete(nextUnavailable, item.RunID)
				delete(s.unavailablePending, item.RunID)
				continue
			}
			s.publishEvent(event)
			state.lossPublished = true
			nextUnavailable[item.RunID] = state
			s.unavailablePending[item.RunID] = state
		}
		if len(work) < pendingRoutingPageSize {
			break
		}
		cursor = nextCursor
	}
	if publishRestorations {
		restoredRunIDs := make([]string, 0)
		for runID := range s.unavailablePending {
			if _, stillUnavailable := nextUnavailable[runID]; stillUnavailable {
				continue
			}
			if _, stillPending := previousPending[runID]; stillPending {
				restoredRunIDs = append(restoredRunIDs, runID)
			}
		}
		sort.Strings(restoredRunIDs)
		for _, runID := range restoredRunIDs {
			event, appended, err := s.repo.AppendPendingRunNotice(
				ctx,
				runID,
				"Compatible worker available; retrying dispatch",
				map[string]any{
					"reason":   "routing_capability_restored",
					"cause":    cause,
					"workerId": workerID,
				},
			)
			if err != nil {
				return followUp, err
			}
			if appended {
				s.publishEvent(event)
			}
			delete(s.unavailablePending, runID)
		}
	} else {
		for runID, state := range s.unavailablePending {
			if !state.lossPublished {
				continue
			}
			if _, stillPending := previousPending[runID]; !stillPending {
				continue
			}
			if _, stillUnavailable := nextUnavailable[runID]; !stillUnavailable {
				nextUnavailable[runID] = state
			}
		}
	}
	s.unavailablePending = nextUnavailable
	return followUp, nil
}

// queueWaitNow reads the clock the queue-wait sweep measures against.
func (s *Server) queueWaitNow() time.Time {
	if s.queueNow != nil {
		return s.queueNow().UTC()
	}
	return time.Now().UTC()
}

// applyQueueWaitPolicy records what the scan saw about one queued run, applies
// the configured bound to it, and reports whether it terminalized.
//
// One run's failure is never allowed to end the sweep. The pages are ordered by
// a stable keyset, so a single row this pass cannot write — a legacy run whose
// assistant-message correlation the guarded writer refuses, for instance — would
// otherwise sit at a fixed position and stop every later run in the queue from
// ever reaching its own deadline, and stop TUR-018's loss and restoration
// notices with it. A per-run failure is logged and skipped; only a failure that
// makes the scan itself unusable stops the pass, which is why the context error
// is checked separately and returned.
func (s *Server) applyQueueWaitPolicy(
	ctx context.Context,
	item repository.PendingRoutingWork,
	observed runoutcome.QueueWaitReason,
) (expired bool, followUp queueExpiryFollowUp, err error) {
	if err := s.recordQueueWaitObservation(ctx, item, observed); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return false, queueExpiryFollowUp{}, ctxErr
		}
		log.Printf("record queue wait observation: %v", err)
		return false, queueExpiryFollowUp{}, nil
	}
	expired, followUp, err = s.expireOverdueQueuedRun(ctx, item, observed)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return false, queueExpiryFollowUp{}, ctxErr
		}
		log.Printf("apply queue wait bound: %v", err)
		return false, queueExpiryFollowUp{}, nil
	}
	return expired, followUp, nil
}

// recordQueueWaitObservation persists what the scan just saw about one queued
// run and publishes the transition if the truth actually changed.
//
// The reason this page already carries is the first gate: when it agrees with
// what the scan just observed there is nothing to write, and skipping here means
// an unchanged queue costs no transaction at all — which matters because this
// sweep runs on every enqueue and every worker event as well as on the reaper
// tick, on SQLite's single connection. That value can be stale by the time this
// runs, so it is only ever used to skip work; the authoritative check is the
// in-transaction one the repository makes before it writes.
func (s *Server) recordQueueWaitObservation(
	ctx context.Context,
	item repository.PendingRoutingWork,
	observed runoutcome.QueueWaitReason,
) error {
	if item.Clock.Reason == string(observed) {
		return nil
	}
	runID := item.RunID
	result, changed, err := s.repo.ObserveQueuedRunRouting(ctx, runID, observed, s.queueWaitNow().UnixNano())
	if err != nil {
		// Losing the race to a claim, a cancellation, or a session deletion is
		// the ordinary way a scan finds out the run moved on, not a failure of
		// this pass.
		if errors.Is(err, repository.ErrQueueWaitNotApplicable) ||
			errors.Is(err, repository.ErrRunTransitionConflict) {
			return nil
		}
		return err
	}
	if !changed {
		return nil
	}
	for _, event := range result.Events {
		s.publishEvent(event)
	}
	return nil
}

// expireOverdueQueuedRun applies the configured bound to one queued run and
// reports whether it terminalized, and what that left to do after the sweep.
//
// The no-worker bound is checked first because it is the more specific answer:
// when both have run out, "nothing could run this" tells a user something they
// can act on and "it waited too long" does not. Whether a bound has been reached
// is decided entirely from the durable clock read with this page, so a
// reconnect, a capability change, a requeue, or a restart cannot shorten or
// restart it — and the no-worker bound is only ever applied while THIS scan
// still sees the route as unservable, so a route restored a moment ago cannot be
// expired on the strength of the interval it just left.
func (s *Server) expireOverdueQueuedRun(
	ctx context.Context,
	item repository.PendingRoutingWork,
	observed runoutcome.QueueWaitReason,
) (bool, queueExpiryFollowUp, error) {
	policy := s.queueWaitPolicy()
	nowNanos := s.queueWaitNow().UnixNano()
	code := ""
	switch {
	case policy.NoWorkerTimeout > 0 &&
		observed == runoutcome.QueueWaitNoCompatibleWorker &&
		item.Clock.UnroutableForNanos(nowNanos) >= policy.NoWorkerTimeout.Nanoseconds():
		code = runoutcome.CodeQueueNoCompatibleWorker
	case policy.MaxWait > 0 && item.Clock.TotalWaitedNanos(nowNanos) >= policy.MaxWait.Nanoseconds():
		code = runoutcome.CodeQueueWaitExpired
	default:
		return false, queueExpiryFollowUp{}, nil
	}
	timeoutPolicy := policy.Policy
	if timeoutPolicy == "" {
		timeoutPolicy = runoutcome.QueueTimeoutPolicyFail
	}
	result, err := s.repo.ExpireQueuedRun(ctx, repository.ExpireQueuedRunInput{
		RunID:  item.RunID,
		Policy: timeoutPolicy,
		Code:   code,
	})
	if err != nil {
		// Every one of these means the run stopped being expirable between the
		// page read and this write: a worker claimed it, the user cancelled it,
		// the session was deleted, or it terminalized some other way. The
		// deadline simply no longer applies.
		if errors.Is(err, repository.ErrQueueWaitNotApplicable) ||
			errors.Is(err, repository.ErrRunNotFailable) ||
			errors.Is(err, repository.ErrRunNotCancellable) ||
			errors.Is(err, repository.ErrRunTransitionConflict) ||
			errors.Is(err, sql.ErrNoRows) {
			return false, queueExpiryFollowUp{}, nil
		}
		return false, queueExpiryFollowUp{}, err
	}
	for _, event := range result.Events {
		s.publishEvent(event)
	}
	return true, queueExpiryFollowUp{continued: result.ContinuationRunID != "", stopped: result.StoppedTasks}, nil
}

func routingDetail(err error) *turingv1.RoutingUnavailableDetail {
	for _, detail := range status.Convert(err).Details() {
		if unavailable, ok := detail.(*turingv1.RoutingUnavailableDetail); ok {
			return unavailable
		}
	}
	return nil
}

func routingRequirementLabel(kind turingv1.RoutingRequirementKind) string {
	switch kind {
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_PROVIDER:
		return "provider"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODEL:
		return "model"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL:
		return "tool"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_AGENT:
		return "agent"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CONTEXT:
		return "context limit"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CAPACITY:
		return "capacity"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL:
		return "external-agent credential"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_VISION:
		return "vision"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_ATTACHMENTS:
		return "attachments"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODALITY:
		return "modality"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL_CALLING:
		return "tool calling"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_REASONING:
		return "reasoning"
	case turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MAX_OUTPUT:
		return "max output tokens"
	default:
		return "routing capability"
	}
}

func routingRequirementsFingerprint(route repository.RoutingRequirements) string {
	return strings.Join([]string{
		route.AgentID,
		route.ModelProvider,
		route.Model,
		strings.Join(route.RequestedTools, "\x1f"),
		strings.Join(route.SelectedTools, "\x1f"),
		strconv.Itoa(route.RequiredContextTokens),
		strconv.Itoa(route.RequiredMaxOutputTokens),
		strings.Join(route.RequiredModalities, "\x1f"),
		route.ReasoningEffort,
		strconv.Itoa(route.MinimumWorkerMaxConcurrentRuns),
		strconv.FormatBool(route.ExternalAgent),
		route.ExternalAgentCredentialRef,
		strconv.FormatBool(route.ExternalAgentSupportsVision),
		strconv.Itoa(route.MinimumTeamProtocolVersion),
		strconv.FormatBool(route.RequiresAttachments),
		strconv.FormatBool(route.RequiresVision),
	}, "\x00")
}

func (s *Server) liveRoutingCandidates(now time.Time) []routingCandidate {
	workers := s.snapshotWorkers()
	candidates := make([]routingCandidate, 0, len(workers))
	for _, entry := range workers {
		entry.worker.mu.Lock()
		live := !entry.worker.closed &&
			!entry.worker.lastHeartbeat.IsZero() &&
			now.Before(entry.worker.lastHeartbeat.Add(s.dispatch.LeaseDuration))
		capabilities := entry.worker.capabilities
		entry.worker.mu.Unlock()
		if live && capabilities != nil {
			candidates = append(candidates, routingCandidate{capabilities: capabilities})
		}
	}
	return candidates
}

func (s *Server) ValidateRouting(ctx context.Context, route repository.RoutingRequirements) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	candidates := s.liveRoutingCandidates(time.Now().UTC())
	candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
		_, ok := capabilities.agentIDs[route.AgentID]
		return ok
	})
	if len(candidates) == 0 {
		return routingUnavailable(
			turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_AGENT,
			route.AgentID,
			s.availableAgentIDs(),
		)
	}
	if routeNeedsEgressAwareWorker(route) {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			return capabilities.remoteEgressDecisionVersion >= repository.RunEgressDecisionVersion
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_PROVIDER,
				fmt.Sprintf("remote egress decision v%d", repository.RunEgressDecisionVersion),
				nil,
			)
		}
	}
	if route.MinimumTeamProtocolVersion > 0 {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			return capabilities.teamProtocolVersion >= route.MinimumTeamProtocolVersion
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_PROVIDER,
				fmt.Sprintf("team protocol v%d", route.MinimumTeamProtocolVersion),
				nil,
			)
		}
	}
	if route.RequiresAttachments {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			return capabilities.supportsAttachments
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_ATTACHMENTS,
				"attachments",
				nil,
			)
		}
	}
	if route.ExternalAgent {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			_, ok := capabilities.externalAgentCredentialRefs[route.ExternalAgentCredentialRef]
			return ok
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL,
				route.ExternalAgentCredentialRef,
				nil,
			)
		}
		if route.RequiresVision && !route.ExternalAgentSupportsVision {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_VISION,
				route.Model,
				nil,
			)
		}
		if route.ExternalAgentCapabilities == nil {
			if route.RequiredContextTokens > 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CONTEXT,
					strconv.Itoa(route.RequiredContextTokens),
					nil,
				)
			}
		} else {
			if err := validateCapabilityRecordForRoute(*route.ExternalAgentCapabilities, route); err != nil {
				return err
			}
		}
	} else {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			for _, model := range capabilities.models {
				if model.provider == route.ModelProvider {
					return true
				}
			}
			return false
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_PROVIDER,
				route.ModelProvider,
				s.availableProviders(),
			)
		}
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			for _, model := range capabilities.models {
				if model.provider == route.ModelProvider && model.model == route.Model {
					return true
				}
			}
			return false
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODEL,
				route.ModelProvider+"/"+route.Model,
				s.availableModels(route.ModelProvider),
			)
		}
		if route.RequiresVision {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						model.supportsVision {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_VISION,
					route.ModelProvider+"/"+route.Model,
					s.availableVisionModels(route.ModelProvider),
				)
			}
		}
		if route.RequiredContextTokens > 0 {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					eff := effectiveModelCapabilities(model)
					ctxLimit := model.maxContextTokens
					if eff.ContextWindowTokens > ctxLimit {
						ctxLimit = eff.ContextWindowTokens
					}
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						ctxLimit >= route.RequiredContextTokens {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CONTEXT,
					strconv.Itoa(route.RequiredContextTokens),
					s.availableContextLimits(route.ModelProvider, route.Model),
				)
			}
		}
		if route.RequiredMaxOutputTokens > 0 {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						effectiveModelCapabilities(model).MaxOutputTokens >= route.RequiredMaxOutputTokens {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MAX_OUTPUT,
					strconv.Itoa(route.RequiredMaxOutputTokens),
					s.availableMaxOutputLimits(route.ModelProvider, route.Model),
				)
			}
		}
		if len(route.RequestedTools) > 0 || len(route.SelectedTools) > 0 {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						effectiveModelCapabilities(model).SupportsTools {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL_CALLING,
					"tools",
					nil,
				)
			}
		}
		for _, modality := range route.RequiredModalities {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						effectiveModelCapabilities(model).SupportsModality(modality) {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODALITY,
					modality,
					s.availableModalities(route.ModelProvider, route.Model),
				)
			}
		}
		if effort := strings.TrimSpace(strings.ToLower(route.ReasoningEffort)); effort != "" && effort != repository.ReasoningEffortNone {
			candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
				for _, model := range capabilities.models {
					if model.provider == route.ModelProvider &&
						model.model == route.Model &&
						effectiveModelCapabilities(model).SupportsReasoningEffort(effort) {
						return true
					}
				}
				return false
			})
			if len(candidates) == 0 {
				return routingUnavailable(
					turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_REASONING,
					effort,
					s.availableReasoningEfforts(route.ModelProvider, route.Model),
				)
			}
		}
	}
	for _, requestedTool := range route.RequestedTools {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			_, ok := capabilities.tools[requestedTool]
			return ok
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL,
				requestedTool,
				s.availableTools(),
			)
		}
	}
	for _, selectedTool := range route.SelectedTools {
		candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
			_, ok := capabilities.tools[selectedTool]
			return ok
		})
		if len(candidates) == 0 {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL,
				selectedTool,
				s.availableTools(),
			)
		}
	}
	minimumCapacity := route.MinimumWorkerMaxConcurrentRuns
	if minimumCapacity <= 0 {
		minimumCapacity = 1
	}
	candidates = filterRoutingCandidates(candidates, func(capabilities *registeredWorkerCapabilities) bool {
		return capabilities.maxConcurrentRuns >= minimumCapacity
	})
	if len(candidates) == 0 {
		return routingUnavailable(
			turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CAPACITY,
			strconv.Itoa(minimumCapacity),
			s.availableCapacities(),
		)
	}
	return nil
}

func filterRoutingCandidates(candidates []routingCandidate, matches func(*registeredWorkerCapabilities) bool) []routingCandidate {
	filtered := candidates[:0]
	for _, candidate := range candidates {
		if matches(candidate.capabilities) {
			filtered = append(filtered, candidate)
		}
	}
	return filtered
}

func routingUnavailable(kind turingv1.RoutingRequirementKind, requested string, available []string) error {
	base := status.New(codes.FailedPrecondition, "no connected worker supports the requested route")
	detailed, err := base.WithDetails(&turingv1.RoutingUnavailableDetail{
		Kind:      kind,
		Requested: requested,
		Available: available,
	})
	if err != nil {
		return status.Errorf(codes.Internal, "encode routing unavailable detail: %v", err)
	}
	return detailed.Err()
}

func (s *Server) availableAgentIDs() []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.agentIDs))
		for agentID := range capabilities.agentIDs {
			values = append(values, agentID)
		}
		return values
	})
}

func (s *Server) availableProviders() []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.models))
		for _, model := range capabilities.models {
			values = append(values, model.provider)
		}
		return values
	})
}

func (s *Server) availableModels(provider string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.models))
		for _, model := range capabilities.models {
			if model.provider == provider {
				values = append(values, model.model)
			}
		}
		return values
	})
}

func (s *Server) availableVisionModels(provider string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.models))
		for _, model := range capabilities.models {
			if model.provider == provider && model.supportsVision {
				values = append(values, model.model)
			}
		}
		return values
	})
}

func (s *Server) availableContextLimits(provider string, modelName string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.models))
		for _, model := range capabilities.models {
			if model.provider == provider && model.model == modelName {
				values = append(values, strconv.Itoa(model.maxContextTokens))
			}
		}
		return values
	})
}

func (s *Server) availableTools() []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.tools))
		for tool := range capabilities.tools {
			values = append(values, tool)
		}
		return values
	})
}

func (s *Server) availableCapacities() []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		return []string{strconv.Itoa(capabilities.maxConcurrentRuns)}
	})
}

func collectAvailable(s *Server, values func(*registeredWorkerCapabilities) []string) []string {
	unique := map[string]struct{}{}
	for _, candidate := range s.liveRoutingCandidates(time.Now().UTC()) {
		for _, value := range values(candidate.capabilities) {
			unique[value] = struct{}{}
		}
	}
	available := make([]string, 0, len(unique))
	for value := range unique {
		available = append(available, value)
	}
	sort.Strings(available)
	return available
}

func validateCapabilityRecordForRoute(capRec repository.ProviderCapabilityRecord, route repository.RoutingRequirements) error {
	if route.RequiredContextTokens > 0 && capRec.ContextWindowTokens < route.RequiredContextTokens {
		var avail []string
		if capRec.ContextWindowTokens > 0 {
			avail = []string{strconv.Itoa(capRec.ContextWindowTokens)}
		}
		return routingUnavailable(
			turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_CONTEXT,
			strconv.Itoa(route.RequiredContextTokens),
			avail,
		)
	}
	if route.RequiredMaxOutputTokens > 0 && capRec.MaxOutputTokens < route.RequiredMaxOutputTokens {
		var avail []string
		if capRec.MaxOutputTokens > 0 {
			avail = []string{strconv.Itoa(capRec.MaxOutputTokens)}
		}
		return routingUnavailable(
			turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MAX_OUTPUT,
			strconv.Itoa(route.RequiredMaxOutputTokens),
			avail,
		)
	}
	if (len(route.RequestedTools) > 0 || len(route.SelectedTools) > 0) && !capRec.SupportsTools {
		return routingUnavailable(
			turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL_CALLING,
			"tools",
			nil,
		)
	}
	for _, modality := range route.RequiredModalities {
		if !capRec.SupportsModality(modality) {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODALITY,
				modality,
				append([]string(nil), capRec.SupportedModalities...),
			)
		}
	}
	if effort := strings.TrimSpace(strings.ToLower(route.ReasoningEffort)); effort != "" && effort != repository.ReasoningEffortNone {
		if !capRec.SupportsReasoningEffort(effort) {
			return routingUnavailable(
				turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_REASONING,
				effort,
				append([]string(nil), capRec.Reasoning.SupportedEfforts...),
			)
		}
	}
	return nil
}

func (s *Server) availableMaxOutputLimits(provider string, modelName string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		values := make([]string, 0, len(capabilities.models))
		for _, model := range capabilities.models {
			if model.provider == provider && model.model == modelName && model.capabilities.MaxOutputTokens > 0 {
				values = append(values, strconv.Itoa(model.capabilities.MaxOutputTokens))
			}
		}
		return values
	})
}

func (s *Server) availableModalities(provider string, modelName string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		var values []string
		for _, model := range capabilities.models {
			if model.provider == provider && model.model == modelName {
				values = append(values, model.capabilities.SupportedModalities...)
			}
		}
		return values
	})
}

func (s *Server) availableReasoningEfforts(provider string, modelName string) []string {
	return collectAvailable(s, func(capabilities *registeredWorkerCapabilities) []string {
		var values []string
		for _, model := range capabilities.models {
			if model.provider == provider && model.model == modelName && model.capabilities.Reasoning.Supported {
				if len(model.capabilities.Reasoning.SupportedEfforts) == 0 {
					values = append(values, repository.ReasoningEffortLow, repository.ReasoningEffortMedium, repository.ReasoningEffortHigh)
				} else {
					values = append(values, model.capabilities.Reasoning.SupportedEfforts...)
				}
			}
		}
		return values
	})
}
