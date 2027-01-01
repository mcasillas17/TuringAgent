// Package team serves the specialist profiles under team/ and the user's
// decisions about them, renders the team tool a Turing run is offered, and
// queues the specialist's run when that run delegates a task.
package team

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// A delegated run is a general-assistant child, local on Ollama by default or
// on a configured remote ExternalAgent under per-task child egress consent.
const (
	childAgentID        = "general_assistant"
	childProvider       = backendegress.LocalProvider
	childRemoteProvider = "openai_compatible"
)

// Routes is the slice of the runtime the team needs: which workers are live,
// and telling them about a child it queued. The runtime server satisfies it;
// a nil Routes means no worker is live.
type Routes interface {
	ProviderCapabilities() map[turingv1.ModelProvider][]*turingv1.ModelCapability
	ValidateRouting(ctx context.Context, route repository.RoutingRequirements) error
	EgressToolNames(route repository.RoutingRequirements) []string
	RouteMaxToolCalls(route repository.RoutingRequirements) int
	RouteMaxToolIterations(route repository.RoutingRequirements) int
	DispatchPending(context.Context) error
	RefreshPendingRoutingState(context.Context, string) error
}

// Server is the team service behind both facets. It is not itself a
// TeamServiceServer, so only PublicServer or InternalServer can be registered.
type Server struct {
	repo         *repository.Repository
	routes       Routes
	defaultModel string
	settingsMu   sync.RWMutex
	// enabled is TURING_AGENT_TEAM_ENABLED (or live OPS-002 override). Off, no
	// run is offered the team; the profiles themselves stay manageable.
	enabled bool
	// approvals consumes the approval an approval-gated delegation needs.
	approvals ApprovalEnforcer
	// events publishes a delegation's events after it commits.
	events EventPublisher
	// audit records content-free delegation audit entries (e.g. brokered team.ask).
	audit AuditRecorder
	// artifactCopier copies bounded sandbox files read-only between parent and
	// child session namespaces in mcp-files.
	artifactCopier ArtifactCopier
	// maxDelegationsPerRun is TURING_MAX_DELEGATIONS_PER_RUN.
	maxDelegationsPerRun int
	// maxDelegationDepth bounds brokered team.ask chains (Turing = 0,
	// team.delegate = 1, team.ask = 2..maxDelegationDepth).
	maxDelegationDepth int
	// maxDelegationsPerTree bounds total delegations across one root turn's
	// entire tree (team.delegate + all team.ask hops). Zero falls back to
	// max(DefaultMaxDelegationsPerTree, maxDelegationsPerRun).
	maxDelegationsPerTree int
	// delegationResultMaxBytes is TURING_DELEGATION_RESULT_MAX_BYTES.
	delegationResultMaxBytes int
	// egressSecret signs the disclosures a task waiting for consent is
	// offered; now and nonce are their clock and randomness.
	egressSecret           string
	webDestinationResolver func(context.Context, []string) ([]repository.WebEgressDestination, error)
	now                    func() time.Time
	nonce                  func() (string, error)
	// revocationBatchDone, when set (test-only; always nil in production),
	// runs after each revocation batch has committed and been published, with
	// the number of tasks it withdrew. A test uses it to act between batches.
	revocationBatchDone func(cancelled int)
}

func New(repo *repository.Repository, routes Routes, defaultModel string, enabled bool) *Server {
	return &Server{
		repo: repo, routes: routes, defaultModel: defaultModel, enabled: enabled,
		maxDelegationDepth:       backendegress.DefaultMaxDelegationDepth,
		delegationResultMaxBytes: backendegress.DefaultDelegationResultMaxBytes,
		now:                      time.Now,
		nonce:                    backendegress.NewChallengeNonce,
	}
}

// Enabled reports whether specialist delegation is currently enabled.
func (s *Server) Enabled() bool {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.enabled
}

// MaxDelegationsPerRun returns the live per-run delegation cap.
func (s *Server) MaxDelegationsPerRun() int {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.maxDelegationsPerRun
}

// DelegationResultMaxBytes returns the live per-delegation join byte cap.
func (s *Server) DelegationResultMaxBytes() int {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.delegationResultMaxBytes
}

// ApplyDelegationSettings updates delegation enablement and caps live without
// restarting the orchestrator (OPS-002).
func (s *Server) ApplyDelegationSettings(enabled bool, maxDelegations int, resultMaxBytes int) {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.enabled = enabled
	if maxDelegations > 0 {
		s.maxDelegationsPerRun = maxDelegations
	}
	if resultMaxBytes > 0 {
		s.delegationResultMaxBytes = resultMaxBytes
	}
}

func (s *Server) effectiveMaxDelegationDepth() int {
	s.settingsMu.RLock()
	depth := s.maxDelegationDepth
	s.settingsMu.RUnlock()
	if depth > 0 {
		return depth
	}
	return backendegress.DefaultMaxDelegationDepth
}

func (s *Server) effectiveMaxDelegationsPerTree() int {
	s.settingsMu.RLock()
	perTree := s.maxDelegationsPerTree
	perRun := s.maxDelegationsPerRun
	s.settingsMu.RUnlock()
	if perTree > 0 {
		return perTree
	}
	return max(backendegress.DefaultMaxDelegationsPerTree, perRun)
}

func (s *Server) ListAgentProfiles(ctx context.Context, _ *turingv1.ListAgentProfilesRequest) (*turingv1.ListAgentProfilesResponse, error) {
	profiles, err := s.repo.ListAgentProfiles(ctx)
	if err != nil {
		return nil, statusError(err)
	}
	resolver, err := s.newResolver(ctx)
	if err != nil {
		return nil, statusError(err)
	}
	response := &turingv1.ListAgentProfilesResponse{
		Profiles:         make([]*turingv1.AgentProfile, 0, len(profiles)),
		TeamRootWritable: s.repo.TeamRootWritable(),
	}
	for _, profile := range profiles {
		response.Profiles = append(response.Profiles, resolver.resolve(profile))
	}
	return response, nil
}

func (s *Server) GetAgentProfileDocument(ctx context.Context, req *turingv1.GetAgentProfileDocumentRequest) (*turingv1.AgentProfileDocument, error) {
	id, err := requireField("profile_id", req.GetProfileId())
	if err != nil {
		return nil, err
	}
	doc, err := s.repo.GetAgentProfileDocument(ctx, id)
	if err != nil {
		return nil, statusError(err)
	}
	resolved, err := s.resolveOne(ctx, doc.Profile)
	if err != nil {
		return nil, err
	}
	return &turingv1.AgentProfileDocument{
		Profile:               resolved,
		RawContent:            doc.RawContent,
		ContentHash:           doc.ContentHash,
		Writable:              doc.Writable,
		DefaultStatus:         defaultStatusToProto(doc.DefaultStatus),
		ShippedDefaultContent: doc.ShippedDefaultContent,
	}, nil
}

func (s *Server) PreviewAgentProfileEdit(ctx context.Context, req *turingv1.PreviewAgentProfileEditRequest) (*turingv1.PreviewAgentProfileEditResponse, error) {
	id, err := requireField("profile_id", req.GetProfileId())
	if err != nil {
		return nil, err
	}
	res, err := s.repo.PreviewAgentProfileEdit(ctx, id, req.GetRawContent(), req.GetExpectedContentHash())
	if err != nil {
		return nil, statusError(err)
	}
	resolved, err := s.resolveOne(ctx, res.Preview)
	if err != nil {
		return nil, err
	}
	return &turingv1.PreviewAgentProfileEditResponse{
		Preview:            resolved,
		Diff:               res.Diff,
		AuthorityChanged:   res.AuthorityChanged,
		Stale:              res.Stale,
		CurrentContentHash: res.CurrentContentHash,
		Writable:           res.Writable,
	}, nil
}

func (s *Server) SaveAgentProfileDocument(ctx context.Context, req *turingv1.SaveAgentProfileDocumentRequest) (*turingv1.SaveAgentProfileDocumentResponse, error) {
	id, err := requireField("profile_id", req.GetProfileId())
	if err != nil {
		return nil, err
	}
	res, err := s.repo.SaveAgentProfileDocument(ctx, id, req.GetRawContent(), req.GetExpectedContentHash(), req.GetCreateNew())
	if err != nil {
		return nil, statusError(err)
	}
	if res.Changed && res.AuthorityChanged {
		// Withdraw any queued/consent-held delegated tasks bound to the old
		// revision right away rather than waiting for the maintenance tick.
		_ = s.CancelRevokedDelegations(ctx)
	}
	docProto := &turingv1.AgentProfileDocument{
		RawContent:            res.Document.RawContent,
		ContentHash:           res.Document.ContentHash,
		Writable:              res.Document.Writable,
		DefaultStatus:         defaultStatusToProto(res.Document.DefaultStatus),
		ShippedDefaultContent: res.Document.ShippedDefaultContent,
	}
	if res.Document.Profile.ID != "" {
		resolved, resolveErr := s.resolveOne(ctx, res.Document.Profile)
		if resolveErr != nil {
			return nil, resolveErr
		}
		docProto.Profile = resolved
	}
	return &turingv1.SaveAgentProfileDocumentResponse{
		Document:         docProto,
		Stale:            res.Stale,
		Changed:          res.Changed,
		AuthorityChanged: res.AuthorityChanged,
	}, nil
}

func (s *Server) SetAgentProfileEnabled(ctx context.Context, req *turingv1.SetAgentProfileEnabledRequest) (*turingv1.AgentProfile, error) {
	id, err := requireField("profile_id", req.GetProfileId())
	if err != nil {
		return nil, err
	}
	profile, err := s.repo.SetAgentProfileEnabled(ctx, id, req.GetEnabled())
	if err != nil {
		return nil, statusError(err)
	}
	return s.resolveOne(ctx, profile)
}

func (s *Server) GrantAgentProfile(ctx context.Context, req *turingv1.GrantAgentProfileRequest) (*turingv1.AgentProfile, error) {
	id, err := requireField("profile_id", req.GetProfileId())
	if err != nil {
		return nil, err
	}
	revision, err := requireField("revision", req.GetRevision())
	if err != nil {
		return nil, err
	}
	profile, err := s.repo.GrantAgentProfile(ctx, id, revision)
	if err != nil {
		return nil, statusError(err)
	}
	return s.resolveOne(ctx, profile)
}

func (s *Server) resolveOne(ctx context.Context, profile repository.AgentProfile) (*turingv1.AgentProfile, error) {
	resolver, err := s.newResolver(ctx)
	if err != nil {
		return nil, statusError(err)
	}
	return resolver.resolve(profile), nil
}

func requireField(name, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", status.Errorf(codes.InvalidArgument, "%s is required", name)
	}
	return value, nil
}

func statusError(err error) error {
	switch {
	case errors.Is(err, repository.ErrAgentProfileNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, teamfiles.ErrProfileInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, teamfiles.ErrTeamRootReadOnly):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, teamfiles.ErrTeamConfinement):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, repository.ErrAgentProfileInvalid), errors.Is(err, repository.ErrAgentProfileRevisionStale):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "team profiles are unavailable")
	}
}

func defaultStatusToProto(s teamfiles.DefaultStatus) turingv1.AgentProfileDefaultStatus {
	switch s {
	case teamfiles.DefaultStatusCustom:
		return turingv1.AgentProfileDefaultStatus_AGENT_PROFILE_DEFAULT_STATUS_CUSTOM
	case teamfiles.DefaultStatusCurrent:
		return turingv1.AgentProfileDefaultStatus_AGENT_PROFILE_DEFAULT_STATUS_CURRENT
	case teamfiles.DefaultStatusUnchangedOldDefault:
		return turingv1.AgentProfileDefaultStatus_AGENT_PROFILE_DEFAULT_STATUS_UNCHANGED_OLD_DEFAULT
	case teamfiles.DefaultStatusEdited:
		return turingv1.AgentProfileDefaultStatus_AGENT_PROFILE_DEFAULT_STATUS_EDITED
	default:
		return turingv1.AgentProfileDefaultStatus_AGENT_PROFILE_DEFAULT_STATUS_UNSPECIFIED
	}
}

// resolver holds the facts one call shares across every profile it resolves.
type resolver struct {
	routes Routes
	// defaultModel is the model a profile that names none runs on now, or
	// empty when no team-protocol worker serves a local model.
	defaultModel string
	// collision is why delegation is off for every profile, or "".
	collision  string
	catalog    []repository.ToolCatalogEntry
	models     map[string]bool
	routeTools map[string]map[string]bool
	// decisionTools is routeTools for a run that carries an egress decision,
	// which only workers that can validate one may claim.
	decisionTools map[string]map[string]bool
	// externalAgentsByID and externalAgentsByName resolve a profile's
	// optional external_agent reference; externalAgentRoutable records whether
	// a team-protocol, egress-aware worker holds its credential ref.
	externalAgentsByID    map[string]repository.ExternalAgent
	externalAgentsByName  map[string]repository.ExternalAgent
	externalAgentRoutable map[string]bool
	remoteRouteTools      map[string]map[string]bool
}

func (s *Server) newResolver(ctx context.Context) (*resolver, error) {
	catalog, err := s.repo.ListToolCatalog(ctx)
	if err != nil {
		return nil, err
	}
	collision, err := s.repo.TeamNameCollision(ctx)
	if err != nil {
		return nil, err
	}
	externalAgents, err := s.repo.ListExternalAgents(ctx)
	if err != nil {
		return nil, err
	}
	r := &resolver{
		routes:                s.routes,
		collision:             collision,
		catalog:               catalog,
		models:                map[string]bool{},
		routeTools:            map[string]map[string]bool{},
		decisionTools:         map[string]map[string]bool{},
		externalAgentsByID:    make(map[string]repository.ExternalAgent, len(externalAgents)),
		externalAgentsByName:  make(map[string]repository.ExternalAgent, len(externalAgents)),
		externalAgentRoutable: make(map[string]bool, len(externalAgents)),
		remoteRouteTools:      map[string]map[string]bool{},
	}
	for _, agent := range externalAgents {
		r.externalAgentsByID[agent.AgentID] = agent
		r.externalAgentsByName[strings.ToLower(agent.DisplayName)] = agent
		if s.routes != nil {
			if _, parseErr := backendegress.ParseKeyedEndpoint(agent.BaseURL); parseErr == nil &&
				s.routes.ValidateRouting(ctx, remoteChildRoute(agent)) == nil {
				r.externalAgentRoutable[agent.AgentID] = true
			}
		}
	}
	if s.routes != nil {
		// A child runs only on a team-protocol worker, so a model only older
		// workers serve is no model for one, and the default falls to a
		// model one of them does serve.
		var served []string
		for _, capability := range s.routes.ProviderCapabilities()[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA] {
			if model := capability.GetModel(); s.routes.ValidateRouting(ctx, childRoute(model)) == nil {
				r.models[model] = true
				served = append(served, model)
			}
		}
		switch {
		case r.models[s.defaultModel]:
			r.defaultModel = s.defaultModel
		case len(served) > 0:
			r.defaultModel = served[0]
		}
	}
	return r, nil
}

// childRoute is the route a local delegated run on model takes: only workers
// that honor the specialist-job contract can claim it.
func childRoute(model string) repository.RoutingRequirements {
	return repository.RoutingRequirements{
		AgentID: childAgentID, ModelProvider: childProvider, Model: model,
		MinimumTeamProtocolVersion: 1,
	}
}

// remoteChildRoute is the route a remote-model delegated run takes: it always
// carries an egress decision, needs the exact external credential ref, and
// honors the specialist-job contract.
func remoteChildRoute(agent repository.ExternalAgent) repository.RoutingRequirements {
	return repository.RoutingRequirements{
		AgentID:                    childAgentID,
		ModelProvider:              childRemoteProvider,
		Model:                      agent.Model,
		ExternalAgent:              true,
		ExternalAgentCredentialRef: agent.CredentialRef,
		RemoteEgressDecision:       true,
		MinimumTeamProtocolVersion: 1,
	}
}

func (r *resolver) lookupExternalAgent(ref string) (repository.ExternalAgent, bool) {
	if agent, ok := r.externalAgentsByID[ref]; ok {
		return agent, true
	}
	agent, ok := r.externalAgentsByName[strings.ToLower(ref)]
	return agent, ok
}

func (r *resolver) toolsOnRemote(agent repository.ExternalAgent) map[string]bool {
	if r.routes == nil {
		return nil
	}
	if tools, ok := r.remoteRouteTools[agent.AgentID]; ok {
		return tools
	}
	tools := map[string]bool{}
	for _, name := range r.routes.EgressToolNames(remoteChildRoute(agent)) {
		tools[name] = true
	}
	r.remoteRouteTools[agent.AgentID] = tools
	return tools
}

// model returns the model a delegated run would use now, or a reason why
// there is none.
func (r *resolver) model(declared string) (string, string) {
	if declared != "" {
		if r.models[declared] {
			return declared, ""
		}
		return "", fmt.Sprintf("model `%s` is not served by any team-protocol worker", declared)
	}
	if r.defaultModel != "" {
		return r.defaultModel, ""
	}
	return "", "no team-protocol worker serves a local model"
}

// toolsOn returns the qualified tools every live worker on the model's route
// can run. The route is a child's, so only workers that honor the
// specialist-job contract count: an older one could never claim the child.
func (r *resolver) toolsOn(model string) map[string]bool {
	return r.toolsOnRoute(model, false, r.routeTools)
}

// decisionToolsOn is toolsOn for a child that carries an egress decision.
func (r *resolver) decisionToolsOn(model string) map[string]bool {
	return r.toolsOnRoute(model, true, r.decisionTools)
}

func (r *resolver) toolsOnRoute(model string, decision bool, cache map[string]map[string]bool) map[string]bool {
	if model == "" || r.routes == nil {
		return nil
	}
	if tools, ok := cache[model]; ok {
		return tools
	}
	route := childRoute(model)
	route.RemoteEgressDecision = decision
	tools := map[string]bool{}
	for _, name := range r.routes.EgressToolNames(route) {
		tools[name] = true
	}
	cache[model] = tools
	return tools
}

func (r *resolver) resolve(profile repository.AgentProfile) *turingv1.AgentProfile {
	out := &turingv1.AgentProfile{
		ProfileId:         profile.ID,
		Name:              profile.Name,
		Emoji:             profile.Emoji,
		Description:       profile.Description,
		Version:           profile.Version,
		Model:             profile.Model,
		ExternalAgent:     profile.ExternalAgent,
		Tools:             slices.Clone(profile.Tools),
		Skills:            slices.Clone(profile.Skills),
		Memory:            memoryAccess(profile.Memory),
		Requires:          slices.Clone(profile.Requires),
		MaxToolCalls:      int32(profile.MaxToolCalls), // the loader rejects anything wider
		MaxToolIterations: int32(profile.MaxToolIterations),
		Revision:          profile.Revision,
		ContentHash:       profile.ContentHash,
		DefaultStatus:     defaultStatusToProto(profile.DefaultStatus),
		Enabled:           profile.Enabled,
		GrantedRevision:   profile.GrantedRevision,
		ParseError:        profile.ParseError,
	}
	if profile.ParseError != "" {
		out.Revision = ""
		out.State = turingv1.AgentProfileState_AGENT_PROFILE_STATE_PARSE_ERROR
		return out
	}

	var reasons []string
	if r.collision != "" {
		reasons = append(reasons, r.collision)
	}
	var model, modelReason string
	var routeTools, decisionTools map[string]bool
	var resolvedExtAgent repository.ExternalAgent
	hasResolvedExtAgent := false
	if profile.ExternalAgent != "" {
		extAgent, found := r.lookupExternalAgent(profile.ExternalAgent)
		switch {
		case !found:
			modelReason = fmt.Sprintf("external agent `%s` is not configured", profile.ExternalAgent)
		default:
			out.ResolvedExternalAgentId = extAgent.AgentID
			out.ResolvedExternalAgentName = extAgent.DisplayName
			out.ResolvedExternalAgentEndpointHost = repository.ExternalAgentEndpointHost(extAgent.BaseURL)
			if _, parseErr := backendegress.ParseKeyedEndpoint(extAgent.BaseURL); parseErr != nil {
				modelReason = fmt.Sprintf("external agent `%s` endpoint is insecure", extAgent.DisplayName)
			} else if !r.externalAgentRoutable[extAgent.AgentID] {
				modelReason = fmt.Sprintf("no team-protocol worker serves external agent `%s` (credential `%s`)", extAgent.DisplayName, extAgent.CredentialRef)
			} else {
				resolvedExtAgent = extAgent
				hasResolvedExtAgent = true
				model = extAgent.Model
				routeTools = r.toolsOnRemote(extAgent)
				decisionTools = routeTools
			}
		}
	} else {
		model, modelReason = r.model(profile.Model)
		routeTools = r.toolsOn(model)
		decisionTools = r.decisionToolsOn(model)
	}
	out.ResolvedModel = model
	if modelReason != "" {
		reasons = append(reasons, modelReason)
	}

	// excluded maps each declared-but-withheld qualified tool to its reason.
	// With no model there is no route to compare against: a tool that passes
	// every other check waits on the model, whose reason already explains it,
	// rather than being blamed on the route.
	excluded := map[string]string{}
	noRoute := modelReason != ""
	var resolved, waiting, consent []string
	for _, entry := range r.catalog {
		if !teamfiles.MatchAny(profile.Tools, entry.ToolName) {
			continue
		}
		qualified := entry.ServerName + "/" + entry.ToolName
		reason := exclusionReasonFor(entry, profile.Memory, noRoute || routeTools[qualified], profile.ExternalAgent != "", false)
		// A tool that leaves the machine is the user's to allow for each
		// task, and worth asking about only if a worker that can carry
		// their decision would then run it.
		if reason == consentReason {
			switch {
			case noRoute:
				waiting = append(waiting, qualified)
				continue
			case decisionTools[qualified]:
				consent = append(consent, qualified)
				continue
			}
			reason = routeReason
		}
		if reason != "" {
			excluded[qualified] = reason
			out.ExcludedTools = append(out.ExcludedTools, &turingv1.AgentProfileToolExclusion{Tool: qualified, Reason: reason})
			continue
		}
		if noRoute {
			waiting = append(waiting, qualified)
			continue
		}
		resolved = append(resolved, qualified)
	}
	slices.Sort(resolved)
	slices.Sort(consent)
	out.ConsentTools = consent
	slices.SortFunc(out.ExcludedTools, func(a, b *turingv1.AgentProfileToolExclusion) int {
		return strings.Compare(a.GetTool(), b.GetTool())
	})
	out.ResolvedTools = resolved
	if !noRoute && r.routes != nil {
		route := childRoute(model)
		if hasResolvedExtAgent {
			route = remoteChildRoute(resolvedExtAgent)
		}
		route.RequestedTools = resolved
		if workerCalls := r.routes.RouteMaxToolCalls(route); workerCalls > 0 {
			out.WorkerMaxToolCalls = int32(workerCalls)
			out.EffectiveMaxToolCalls = effectiveLimit(profile.MaxToolCalls, workerCalls)
		}
		if workerIterations := r.routes.RouteMaxToolIterations(route); workerIterations > 0 {
			out.WorkerMaxToolIterations = int32(workerIterations)
			out.EffectiveMaxToolIterations = effectiveLimit(profile.MaxToolIterations, workerIterations)
		}
	}

	for _, pattern := range profile.Requires {
		if reason := r.requirementReason(pattern, profile.Tools, slices.Concat(resolved, waiting, consent), excluded); reason != "" {
			reasons = append(reasons, reason)
		}
	}
	out.UnavailableReasons = reasons

	switch {
	case !profile.Enabled:
		out.State = turingv1.AgentProfileState_AGENT_PROFILE_STATE_DISABLED
	case profile.GrantedRevision != profile.Revision:
		out.State = turingv1.AgentProfileState_AGENT_PROFILE_STATE_NEEDS_GRANT
	case len(reasons) > 0:
		out.State = turingv1.AgentProfileState_AGENT_PROFILE_STATE_UNAVAILABLE
	default:
		out.State = turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE
	}
	return out
}

// exclusionReason says why a declared tool is withheld for a continuation, or
// "" when allowed.
func exclusionReason(entry repository.ToolCatalogEntry, memory string, onRoute bool) string {
	return exclusionReasonFor(entry, memory, onRoute, false, true)
}

// exclusionReasonFor says why a declared tool is withheld, or "" when a
// delegated run would receive it. The first applicable reason wins.
//
// team/team.ask is permitted for local specialists (not remote specialists and
// never continuations) so they can broker peer requests through the
// orchestrator under flow-taint, cycle, depth, and budget guards (AGT-004).
// team.delegate and any third-party team.* tool remain strictly excluded.
func exclusionReasonFor(entry repository.ToolCatalogEntry, memory string, onRoute bool, isRemote bool, isContinuation bool) string {
	switch {
	case entry.ServerName == serverName && entry.ToolName == askToolName:
		if isContinuation {
			return "nested delegation is not allowed: specialists cannot delegate"
		}
		if isRemote {
			return "remote specialists cannot broker peer requests"
		}
		if entry.Policy == "disabled" {
			return "disabled by policy"
		}
		if !entry.Enabled {
			return "its server is disabled"
		}
		if !onRoute {
			return routeReason
		}
		return ""
	case strings.HasPrefix(entry.ToolName, "team."):
		return "nested delegation is not allowed: specialists cannot delegate"
	case entry.ServerName == "skills" && strings.HasPrefix(strings.ToLower(entry.ToolName), "skills."):
		return "skill proposal tools are available only on attended chat turns"
	case entry.Policy == "disabled":
		return "disabled by policy"
	case !entry.Enabled:
		return "its server is disabled"
	case entry.ServerName == "memory" && !memoryAllows(memory, entry.ToolName):
		return fmt.Sprintf("beyond the profile's memory level (%s)", memory)
	case entry.ServerName == "integrations" ||
		(entry.ServerName == "web" && entry.ServerTier == "") ||
		(entry.ServerName == "webhooks" && entry.ServerTier == "") ||
		(entry.ServerName == repository.A2AServerName && entry.ServerTier == "") ||
		entry.ServerTier == string(repository.MCPServerTierRemoteURL):
		return consentReason
	case !onRoute:
		return routeReason
	}
	return ""
}

const (
	// consentReason marks a tool that leaves the machine. A child may use one
	// only once the user consents for that task; no continuation ever does.
	consentReason = "declared, needs per-delegation consent"
	routeReason   = "not served by every live worker on the route"
)

func memoryAllows(level, tool string) bool {
	switch tool {
	case "memory.search", "memory.read":
		return level == teamfiles.MemoryRead || level == teamfiles.MemoryPropose
	case "memory.remember":
		return level == teamfiles.MemoryPropose
	}
	return false
}

// requirementReason says why pattern is unmet, or "" when a tool in satisfied
// meets it. satisfied holds the resolved tools and those waiting only on the
// model, which the model's own reason already covers.
func (r *resolver) requirementReason(pattern string, declared, satisfied []string, excluded map[string]string) string {
	for _, qualified := range satisfied {
		if teamfiles.MatchRequirement(pattern, toolPart(qualified)) {
			return ""
		}
	}
	alts := teamfiles.RequirementAlternatives(pattern)
	if len(alts) == 1 {
		var withheld []string
		undeclared := false
		for _, entry := range r.catalog {
			if !teamfiles.MatchPattern(alts[0], entry.ToolName) {
				continue
			}
			if reason, ok := excluded[entry.ServerName+"/"+entry.ToolName]; ok {
				if !slices.Contains(withheld, reason) {
					withheld = append(withheld, reason)
				}
				continue
			}
			if !teamfiles.MatchAny(declared, entry.ToolName) {
				undeclared = true
			}
		}
		switch {
		case len(withheld) > 0:
			return fmt.Sprintf("needs `%s` — %s", alts[0], strings.Join(withheld, "; "))
		case undeclared:
			return fmt.Sprintf("needs `%s` — not in the profile's tools", alts[0])
		default:
			return fmt.Sprintf("needs `%s` — not connected or registered", alts[0])
		}
	}

	var altDetails []string
	unconnected := 0
	for _, alt := range alts {
		var withheld []string
		undeclared := false
		for _, entry := range r.catalog {
			if !teamfiles.MatchPattern(alt, entry.ToolName) {
				continue
			}
			if reason, ok := excluded[entry.ServerName+"/"+entry.ToolName]; ok {
				if !slices.Contains(withheld, reason) {
					withheld = append(withheld, reason)
				}
				continue
			}
			if !teamfiles.MatchAny(declared, entry.ToolName) {
				undeclared = true
			}
		}
		switch {
		case len(withheld) > 0:
			altDetails = append(altDetails, fmt.Sprintf("`%s` %s", alt, strings.Join(withheld, ", ")))
		case undeclared:
			altDetails = append(altDetails, fmt.Sprintf("`%s` not in the profile's tools", alt))
		default:
			unconnected++
		}
	}
	label := formatRequirementLabel(alts)
	switch {
	case len(altDetails) == 0:
		return fmt.Sprintf("needs %s — not connected or registered", label)
	case unconnected > 0:
		return fmt.Sprintf("needs %s — %s; others not connected or registered", label, strings.Join(altDetails, "; "))
	default:
		return fmt.Sprintf("needs %s — %s", label, strings.Join(altDetails, "; "))
	}
}

func formatRequirementLabel(alts []string) string {
	quoted := make([]string, len(alts))
	for i, alt := range alts {
		quoted[i] = fmt.Sprintf("`%s`", alt)
	}
	return "any of " + strings.Join(quoted, ", ")
}

func toolPart(qualified string) string {
	_, tool, _ := strings.Cut(qualified, "/")
	return tool
}

func effectiveLimit(declared, workerCap int) int32 {
	if declared > 0 && declared < workerCap {
		return int32(declared)
	}
	return int32(workerCap)
}

func memoryAccess(level string) turingv1.AgentProfileMemoryAccess {
	switch level {
	case teamfiles.MemoryNone:
		return turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_NONE
	case teamfiles.MemoryRead:
		return turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_READ
	case teamfiles.MemoryPropose:
		return turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_PROPOSE
	}
	return turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_UNSPECIFIED
}
