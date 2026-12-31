package team

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"slices"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// delegationEgressChallengeDomain keeps this flow's challenges apart from
	// a send's: one signed for a task is never accepted by SendMessage, nor
	// one signed for a send here.
	delegationEgressChallengeDomain = "turing.delegation-egress.challenge.v1"
	delegationEgressChallengeTTL    = 5 * time.Minute
	maxDelegationEgressChallenge    = 32 * 1024
)

// A local specialist's model stays on-machine, so only its remote tool calls
// may leave the machine: their arguments and their results.
var localDelegationEgressCategories = []turingv1.EgressDataCategory{
	turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
	turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
}

// delegationEgressChallenge is what a disclosure binds: the task, by its
// delegation and its own run, and everything the decision will freeze.
type delegationEgressChallenge struct {
	Version                       int                                    `json:"version"`
	Nonce                         string                                 `json:"nonce"`
	IssuedAtUnixNano              int64                                  `json:"issued_at_unix_nano"`
	ExpiresAtUnixNano             int64                                  `json:"expires_at_unix_nano"`
	DelegationID                  string                                 `json:"delegation_id"`
	ChildRunID                    string                                 `json:"child_run_id"`
	Provider                      string                                 `json:"provider"`
	Model                         string                                 `json:"model"`
	ExternalAgentID               string                                 `json:"external_agent_id,omitempty"`
	ExternalCredentialRefHash     string                                 `json:"external_credential_ref_hash,omitempty"`
	Endpoint                      string                                 `json:"endpoint,omitempty"`
	EndpointHost                  string                                 `json:"endpoint_host,omitempty"`
	MemoryProfileApplicable       bool                                   `json:"memory_profile_applicable,omitempty"`
	HasRemoteNoteOverride         bool                                   `json:"has_remote_note_override,omitempty"`
	RemoteNoteOverrideFingerprint string                                 `json:"remote_note_override_fingerprint,omitempty"`
	SelectedTools                 []string                               `json:"selected_tools"`
	DataCategories                []int32                                `json:"data_categories"`
	SkillSnapshotFingerprint      string                                 `json:"skill_snapshot_fingerprint"`
	MemorySnapshotFingerprint     string                                 `json:"memory_snapshot_fingerprint"`
	RemoteMCPServers              []repository.RemoteMCPServerEgress     `json:"remote_mcp_servers"`
	IntegrationEndpoints          []repository.IntegrationEndpointEgress `json:"integration_endpoints"`
	WebDestinations               []repository.WebEgressDestination      `json:"web_destinations,omitempty"`
	WebhookEndpoints              []repository.WebhookEndpointEgress     `json:"webhook_endpoints,omitempty"`
	A2APeers                      []repository.A2APeerEgress             `json:"a2a_peers,omitempty"`
}

type resolvedDelegationEgress struct {
	challenge  delegationEgressChallenge
	categories []turingv1.EgressDataCategory
	skills     []repository.SkillEgressInfo
}

// SetEgressSigningSecret is TURING_EGRESS_SIGNING_SECRET. Without it no task
// can be consented to, as no send can.
func (s *Server) SetEgressSigningSecret(secret string) { s.egressSecret = secret }

// SetWebEgressResolver wires the orchestrator-owned web destination resolver
// for child delegation egress consent.
func (s *Server) SetWebEgressResolver(resolver func(context.Context, []string) ([]repository.WebEgressDestination, error)) {
	s.webDestinationResolver = resolver
}

// PrepareDelegationEgress is the disclosure for a task waiting for consent:
// where its model and/or tool calls may go and what may leave the machine,
// read from the task as it stands now. It writes nothing.
func (s *Server) PrepareDelegationEgress(ctx context.Context, req *turingv1.PrepareDelegationEgressRequest) (*turingv1.PrepareDelegationEgressResponse, error) {
	id, err := requireField("delegation_id", req.GetDelegationId())
	if err != nil {
		return nil, err
	}
	resolved, err := s.resolveDelegationEgress(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.egressSecret == "" {
		return nil, status.Error(codes.FailedPrecondition, "remote egress consent is not configured")
	}
	issued := s.now().UTC()
	challenge := resolved.challenge
	if challenge.Nonce, err = s.nonce(); err != nil {
		return nil, status.Error(codes.Internal, "create the disclosure failed")
	}
	challenge.IssuedAtUnixNano = issued.UnixNano()
	challenge.ExpiresAtUnixNano = issued.Add(delegationEgressChallengeTTL).UnixNano()
	payload, err := json.Marshal(challenge)
	if err != nil {
		return nil, status.Error(codes.Internal, "create the disclosure failed")
	}
	if len(payload) > maxDelegationEgressChallenge {
		return nil, status.Error(codes.FailedPrecondition,
			"this task's egress disclosure exceeds the challenge size limit; disable unused remote tools, MCP servers, integrations, or A2A peers and try again")
	}
	providerProto := turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA
	if challenge.Provider == childRemoteProvider {
		providerProto = turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE
	}
	var disclosedSkills []*turingv1.SkillEgressDisclosure
	if slices.Contains(resolved.categories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT) {
		disclosedSkills = make([]*turingv1.SkillEgressDisclosure, len(resolved.skills))
		for index, skill := range resolved.skills {
			disclosedSkills[index] = &turingv1.SkillEgressDisclosure{
				SkillId:       skill.SkillID,
				DisplayName:   skill.DisplayName,
				BodyMayBeSent: skill.BodyMayBeSent,
			}
		}
	}
	var memoryNotes []*turingv1.MemoryEgressDisclosure
	if challenge.MemoryProfileApplicable {
		memoryNotes = []*turingv1.MemoryEgressDisclosure{
			repository.BeliefToolEgressDisclosure(challenge.HasRemoteNoteOverride),
		}
	}
	return &turingv1.PrepareDelegationEgressResponse{Disclosure: &turingv1.RemoteEgressDisclosure{
		Challenge:              backendegress.SignChallenge(s.egressSecret, delegationEgressChallengeDomain, payload),
		Provider:               providerProto,
		Model:                  challenge.Model,
		Endpoint:               challenge.Endpoint,
		EndpointHost:           challenge.EndpointHost,
		ExternalAgentId:        challenge.ExternalAgentID,
		DataCategories:         slices.Clone(resolved.categories),
		ExpiresAt:              timestamppb.New(time.Unix(0, challenge.ExpiresAtUnixNano).UTC()),
		RemoteMcpServers:       repository.RemoteMCPServersProto(challenge.RemoteMCPServers),
		SelectedTools:          slices.Clone(challenge.SelectedTools),
		IntegrationEndpoints:   repository.IntegrationEndpointsProto(challenge.IntegrationEndpoints),
		Skills:                 disclosedSkills,
		MemoryNotes:            memoryNotes,
		MemoryProfileMayBeSent: challenge.MemoryProfileApplicable,
		WebDestinations:        repository.WebDestinationsProto(challenge.WebDestinations),
		WebhookEndpoints:       repository.WebhookEndpointsProto(challenge.WebhookEndpoints),
		A2APeers:               repository.A2APeersProto(challenge.A2APeers),
	}}, nil
}

// DecideDelegationEgress records the user's decision for one task. A consent
// is accepted only as the disclosure it answers, still describing the task;
// none declines.
func (s *Server) DecideDelegationEgress(ctx context.Context, req *turingv1.DecideDelegationEgressRequest) (*turingv1.Delegation, error) {
	id, err := requireField("delegation_id", req.GetDelegationId())
	if err != nil {
		return nil, err
	}
	var result repository.DelegationEgressResult
	if consent := req.GetConsent(); consent == nil {
		result, err = s.repo.DeclineDelegationEgress(ctx, id)
	} else {
		pending, consentErr := s.consentedDecision(ctx, id, consent)
		if consentErr != nil {
			return nil, consentErr
		}
		result, err = s.repo.GrantDelegationEgress(ctx, id, pending)
	}
	if err != nil {
		return nil, delegationEgressError(err)
	}
	if s.events != nil {
		for _, event := range result.Events {
			s.events.Publish(events.FromRepositoryEvent(event))
		}
	}
	// A worker may take the task now, or a declined one's continuation.
	if s.routes != nil {
		if err := s.routes.DispatchPending(context.WithoutCancel(ctx)); err != nil {
			log.Printf("team: dispatch after consent for %s: %v", id, err)
		}
		if err := s.routes.RefreshPendingRoutingState(context.WithoutCancel(ctx), "delegation consent decided"); err != nil {
			log.Printf("team: refresh routing state after consent for %s: %v", id, err)
		}
	}
	return s.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: id})
}

// consentedDecision opens the consent's challenge and turns it into the
// decision the task's run will carry, refusing one that does not answer its
// own disclosure or no longer describes the task.
func (s *Server) consentedDecision(ctx context.Context, id string, consent *turingv1.RemoteEgressConsent) (*repository.PendingEgressDecision, error) {
	refused := func(message string) error { return status.Error(codes.FailedPrecondition, message) }
	if !consent.GetAcknowledged() {
		return nil, refused("consent was not acknowledged")
	}
	if s.egressSecret == "" {
		return nil, refused("remote egress consent is not configured")
	}
	payload, err := backendegress.OpenChallenge(s.egressSecret, delegationEgressChallengeDomain, consent.GetChallenge(), maxDelegationEgressChallenge)
	if err != nil {
		return nil, refused("the consent challenge is invalid")
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	var challenge delegationEgressChallenge
	if err := decoder.Decode(&challenge); err != nil || decoder.More() {
		return nil, refused("the consent challenge is invalid")
	}
	acknowledged := make([]int32, 0, len(consent.GetAcknowledgedDataCategories()))
	for _, category := range consent.GetAcknowledgedDataCategories() {
		acknowledged = append(acknowledged, int32(category))
	}
	if challenge.DelegationID != id || !slices.Equal(challenge.DataCategories, acknowledged) {
		return nil, refused("the consent does not answer this task's disclosure")
	}
	if s.now().UTC().UnixNano() >= challenge.ExpiresAtUnixNano {
		return nil, refused("the consent challenge expired; review the task's tools again")
	}
	resolved, err := s.resolveDelegationEgress(ctx, id)
	if err != nil {
		return nil, err
	}
	current := resolved.challenge
	current.Version, current.Nonce = challenge.Version, challenge.Nonce
	current.IssuedAtUnixNano, current.ExpiresAtUnixNano = challenge.IssuedAtUnixNano, challenge.ExpiresAtUnixNano
	if again, err := json.Marshal(current); err != nil || !bytes.Equal(again, payload) {
		return nil, refused("the task's tools or destination changed since they were disclosed; review them again")
	}
	fingerprint := sha256.Sum256(payload)
	digest, err := json.Marshal(map[string]string{"delegation_id": id, "child_run_id": challenge.ChildRunID})
	if err != nil {
		return nil, status.Error(codes.Internal, "record consent failed")
	}
	requestDigest := sha256.Sum256(digest)
	categories := make([]string, len(resolved.categories))
	for index, category := range resolved.categories {
		categories[index] = category.String()
	}
	return &repository.PendingEgressDecision{
		Version:                       challenge.Version,
		ChallengeNonce:                challenge.Nonce,
		ChallengeFingerprint:          hex.EncodeToString(fingerprint[:]),
		RequestDigest:                 hex.EncodeToString(requestDigest[:]),
		Provider:                      challenge.Provider,
		Model:                         challenge.Model,
		ExternalAgentID:               challenge.ExternalAgentID,
		ExternalCredentialRefHash:     challenge.ExternalCredentialRefHash,
		Endpoint:                      challenge.Endpoint,
		EndpointHost:                  challenge.EndpointHost,
		DataCategories:                categories,
		SelectedTools:                 challenge.SelectedTools,
		SkillSnapshotFingerprint:      challenge.SkillSnapshotFingerprint,
		MemoryProfileApplicable:       challenge.MemoryProfileApplicable,
		MemorySnapshotFingerprint:     challenge.MemorySnapshotFingerprint,
		RemoteNoteOverrideFingerprint: challenge.RemoteNoteOverrideFingerprint,
		ConsentGrantedAt:              repository.FormatTimestamp(s.now().UTC()),
		RemoteMCPServers:              challenge.RemoteMCPServers,
		IntegrationEndpoints:          challenge.IntegrationEndpoints,
		WebDestinations:               repository.CloneWebDestinations(challenge.WebDestinations),
		WebhookEndpoints:              challenge.WebhookEndpoints,
		A2APeers:                      challenge.A2APeers,
	}, nil
}

// resolveDelegationEgress is the task as a decision would freeze it now:
// its whole set, where its remote model and/or tools that leave the machine
// would go, and the bindings, with no nonce or time. A task whose route a
// worker that can carry the decision would not run, or whose destinations no
// longer leave the machine, is not offered for consent.
func (s *Server) resolveDelegationEgress(ctx context.Context, id string) (resolvedDelegationEgress, error) {
	egress, err := s.repo.DelegationEgressContext(ctx, id)
	if err != nil {
		return resolvedDelegationEgress{}, delegationEgressError(err)
	}
	// The profile file is authority too: consent is never signed or recorded
	// for a task its specialist no longer holds as it was granted.
	if active, err := s.DelegatedProfileActive(ctx, egress.ProfileID, egress.ProfileRevision); err != nil {
		return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve the task's specialist failed")
	} else if !active {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition,
			"this task's specialist was disabled or changed since it was asked, so the task will not run")
	}
	remotes, err := s.repo.RemoteMCPServersForTools(ctx, egress.EgressTools)
	if err != nil {
		return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve remote MCP egress failed")
	}
	integrations, err := s.repo.IntegrationEndpointsForTools(ctx, egress.EgressTools)
	if err != nil {
		return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve integration egress failed")
	}
	var webDestinations []repository.WebEgressDestination
	if s.webDestinationResolver != nil {
		webDestinations, err = s.webDestinationResolver(ctx, egress.EgressTools)
		if err != nil {
			return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve web egress failed")
		}
	}
	webhooks, err := s.repo.WebhookEndpointsForTools(ctx, egress.EgressTools)
	if err != nil {
		return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve webhook egress failed")
	}
	a2aPeers, err := s.repo.A2APeersForTools(ctx, egress.EgressTools)
	if err != nil {
		return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve A2A peer egress failed")
	}
	if len(integrations) > repository.MaxIntegrationEndpoints {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "too many integration connections; revoke connections or run the task without them")
	}
	for _, destination := range integrations {
		if size, err := repository.IntegrationEndpointEntrySize(destination); err != nil || size > repository.MaxIntegrationEndpointEntryBytes {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "integration egress entry is too large; shorten the connection name or run the task without it")
		}
	}
	if len(a2aPeers) > repository.MaxA2APeerEndpoints {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "too many A2A peers selected; disable peers or run the task without them")
	}
	for _, destination := range a2aPeers {
		if size, err := repository.A2APeerEndpointEntrySize(destination); err != nil || size > repository.MaxA2APeerEndpointEntryBytes {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "A2A peer egress entry is too large; shorten the peer name or run the task without it")
		}
	}
	if len(webDestinations) > repository.MaxWebDestinations {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "too many web egress destinations")
	}
	for _, destination := range webDestinations {
		if size, err := repository.WebDestinationEntrySize(destination); err != nil || size > repository.MaxWebDestinationEntryBytes {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "web egress entry is too large; reduce domain rules or run the task without web tools")
		}
	}
	if len(webhooks) > repository.MaxWebhookEndpoints {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "too many outbound webhooks; revoke webhooks or run the task without them")
	}
	for _, destination := range webhooks {
		if size, err := repository.WebhookEndpointEntrySize(destination); err != nil || size > repository.MaxWebhookEndpointEntryBytes {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "webhook egress entry is too large; shorten the webhook name or run the task without it")
		}
	}
	if s.routes == nil {
		return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "no worker can run this task")
	}

	provider := childProvider
	var externalAgentID, credentialRefHash, endpointCanonical, endpointHost string
	var memoryApplicable, hasRemoteNoteOverride bool
	var remoteNoteOverrideFingerprint string
	var categoryEnums []turingv1.EgressDataCategory
	if egress.ExternalAgent != nil {
		// Re-check that the ExternalAgent still exists unchanged so consent is
		// never granted for a deleted or mutated remote destination.
		currentAgent, err := s.repo.GetExternalAgent(ctx, egress.ExternalAgent.AgentID)
		if err != nil {
			if errors.Is(err, repository.ErrExternalAgentNotFound) {
				return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition,
					"this task's external agent was removed; decline or retry the task")
			}
			return resolvedDelegationEgress{}, status.Error(codes.Internal, "read external agent failed")
		}
		if currentAgent.BaseURL != egress.ExternalAgent.BaseURL ||
			currentAgent.Model != egress.Model ||
			currentAgent.CredentialRef != egress.ExternalAgent.CredentialRef {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition,
				"this task's external agent changed since it was asked; decline or retry the task")
		}
		endpoint, parseErr := backendegress.ParseKeyedEndpoint(currentAgent.BaseURL)
		if parseErr != nil {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition, "configured external agent endpoint is insecure")
		}
		if err := s.routes.ValidateRouting(ctx, repository.RoutingRequirements{
			AgentID: childAgentID, ModelProvider: childRemoteProvider, Model: egress.Model,
			RequestedTools: egress.SelectedTools, SelectedTools: egress.SelectedTools,
			ExternalAgent: true, ExternalAgentCredentialRef: currentAgent.CredentialRef,
			RemoteEgressDecision: true, MinimumTeamProtocolVersion: 1,
		}); err != nil {
			return resolvedDelegationEgress{}, err
		}
		provider = childRemoteProvider
		externalAgentID = currentAgent.AgentID
		credentialRefHash = backendegress.HashCredentialReference(currentAgent.CredentialRef)
		endpointCanonical = endpoint.Canonical
		endpointHost = endpoint.Host
		memoryApplicable = backendegress.SelectedToolsIncludeMemory(egress.SelectedTools)
		if memoryApplicable {
			overrideIDs, overrideFP, err := s.repo.RemoteNoteOverrideBinding(ctx, endpointHost)
			if err != nil {
				return resolvedDelegationEgress{}, status.Error(codes.Internal, "resolve remote memory sensitivity overrides failed")
			}
			hasRemoteNoteOverride = len(overrideIDs) > 0
			remoteNoteOverrideFingerprint = overrideFP
		}
		categoryEnums = []turingv1.EgressDataCategory{
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		}
		if len(egress.Skills) > 0 {
			categoryEnums = append(categoryEnums, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT)
		}
		if memoryApplicable {
			categoryEnums = append(categoryEnums, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE)
		}
		if len(egress.SelectedTools) > 0 {
			categoryEnums = append(categoryEnums,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
			)
		}
		if len(remotes) > 0 || len(integrations) > 0 || len(webDestinations) > 0 || len(webhooks) > 0 || len(a2aPeers) > 0 {
			categoryEnums = append(categoryEnums,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
			)
		}
		slices.Sort(categoryEnums)
		categoryEnums = slices.Compact(categoryEnums)
	} else {
		if len(remotes) == 0 && len(integrations) == 0 && len(webDestinations) == 0 && len(webhooks) == 0 && len(a2aPeers) == 0 {
			return resolvedDelegationEgress{}, status.Error(codes.FailedPrecondition,
				"the tools this task asked for no longer leave the machine; run it without them")
		}
		if err := s.routes.ValidateRouting(ctx, repository.RoutingRequirements{
			AgentID: childAgentID, ModelProvider: childProvider, Model: egress.Model,
			RequestedTools: egress.SelectedTools, SelectedTools: egress.SelectedTools,
			RemoteEgressDecision: true, MinimumTeamProtocolVersion: 1,
		}); err != nil {
			return resolvedDelegationEgress{}, err
		}
		categoryEnums = slices.Clone(localDelegationEgressCategories)
	}

	categories := make([]int32, len(categoryEnums))
	for index, category := range categoryEnums {
		categories[index] = int32(category)
	}
	return resolvedDelegationEgress{
		challenge: delegationEgressChallenge{
			Version:                       backendegress.DecisionVersion,
			DelegationID:                  egress.DelegationID,
			ChildRunID:                    egress.ChildRunID,
			Provider:                      provider,
			Model:                         egress.Model,
			ExternalAgentID:               externalAgentID,
			ExternalCredentialRefHash:     credentialRefHash,
			Endpoint:                      endpointCanonical,
			EndpointHost:                  endpointHost,
			MemoryProfileApplicable:       memoryApplicable,
			HasRemoteNoteOverride:         hasRemoteNoteOverride,
			RemoteNoteOverrideFingerprint: remoteNoteOverrideFingerprint,
			SelectedTools:                 egress.SelectedTools,
			DataCategories:                categories,
			SkillSnapshotFingerprint:      egress.SkillSnapshotFingerprint,
			MemorySnapshotFingerprint:     egress.MemorySnapshotFingerprint,
			RemoteMCPServers:              remotes,
			IntegrationEndpoints:          integrations,
			WebDestinations:               repository.CloneWebDestinations(webDestinations),
			WebhookEndpoints:              webhooks,
			A2APeers:                      a2aPeers,
		},
		categories: categoryEnums,
		skills:     egress.Skills,
	}, nil
}

func delegationEgressError(err error) error {
	switch {
	case errors.Is(err, repository.ErrDelegationNotFound):
		return status.Error(codes.NotFound, "delegation not found")
	case errors.Is(err, repository.ErrDelegationEgressNotPending), errors.Is(err, repository.ErrEgressChallengeAlreadyUsed):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrEgressMemorySnapshotChanged):
		return status.Error(codes.FailedPrecondition, "memory sensitivity overrides or snapshot changed since they were disclosed; review them again")
	case errors.Is(err, repository.ErrEgressDecisionInvalid):
		return status.Error(codes.FailedPrecondition, "the task's tools changed since they were disclosed; review them again")
	}
	return status.Error(codes.Internal, "record consent failed")
}
