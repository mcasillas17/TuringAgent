package team

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"google.golang.org/grpc/codes"
)

const remoteSpecialistFrontmatter = `name: Cloud Analyst
emoji: "☁️"
description: Delegates deep analysis to Claude.
external_agent: Claude Sonnet
tools: [files.read, system.time, memory.search]
skills: []
memory: read
`

func (h *harness) createClaudeAgent(t *testing.T) repository.ExternalAgent {
	t.Helper()
	agent, err := h.repo.CreateExternalAgent(context.Background(), repository.ExternalAgentInput{
		DisplayName:   "Claude Sonnet",
		Provider:      "anthropic",
		BaseURL:       "https://api.anthropic.com/v1",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	})
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

func TestRemoteSpecialistProfileResolutionAndGrantInvalidation(t *testing.T) {
	h := newHarness(t)
	h.write(t, "analyst", remoteSpecialistFrontmatter)

	// Without a configured ExternalAgent, the profile is unavailable once granted.
	p := h.profile(t, "analyst")
	if p.GetExternalAgent() != "Claude Sonnet" || p.GetResolvedModel() != "" {
		t.Fatalf("profile before agent configured = %+v", p)
	}
	if !slices.ContainsFunc(p.GetUnavailableReasons(), func(r string) bool { return strings.Contains(r, "not configured") }) {
		t.Fatalf("UnavailableReasons = %v, want not configured", p.GetUnavailableReasons())
	}

	// Configure ExternalAgent, but without a worker holding its credential ref.
	agent := h.createClaudeAgent(t)
	h.activate(t, "analyst")
	p = h.profile(t, "analyst")
	if p.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_UNAVAILABLE ||
		p.GetResolvedExternalAgentId() != agent.AgentID ||
		p.GetResolvedExternalAgentName() != "Claude Sonnet" ||
		p.GetResolvedExternalAgentEndpointHost() != "api.anthropic.com" {
		t.Fatalf("profile without credential worker = %+v", p)
	}

	// Advertise the credential ref and route tools for the remote model -> ACTIVE.
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	p = h.profile(t, "analyst")
	if p.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE ||
		p.GetResolvedModel() != "claude-sonnet-4-5" {
		t.Fatalf("profile when routable = %+v", p)
	}

	// Changing external_agent in AGENT.md invalidates the previous grant.
	updatedFM := strings.Replace(remoteSpecialistFrontmatter, "Claude Sonnet", agent.AgentID, 1)
	h.write(t, "analyst", updatedFM)
	p = h.profile(t, "analyst")
	if p.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_NEEDS_GRANT {
		t.Fatalf("state after external_agent change = %v, want NEEDS_GRANT", p.GetState())
	}
}

func TestRemoteSpecialistDelegationConsentGrantAndClaim(t *testing.T) {
	h := newHarness(t)
	agent := h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)

	d := h.delegatingRunAs(t, "safe", remoteSpecialistFrontmatter)
	response, err := h.delegate(d, "call_remote_1", "", map[string]any{
		"agent": "research", "task": "Summarize architecture tradeoffs",
	})
	if err != nil {
		t.Fatal(err)
	}
	result := response.GetResult().AsMap()
	delegationID, _ := result["delegation_id"].(string)
	if result["state"] != repository.DelegationWaitingConsent {
		t.Fatalf("initial state = %v, want waiting_consent", result["state"])
	}

	// Before consent, the child job cannot be claimed by any worker.
	claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(context.Background(), "general_assistant", "w1", 0, 0, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.JobID != "" {
		t.Fatalf("claimed unconsented remote specialist job %s", claimed.JobID)
	}

	// GetDelegation exposes remote ExternalAgent metadata and egressRequired=true.
	view, err := h.server.GetDelegation(context.Background(), &turingv1.GetDelegationRequest{DelegationId: delegationID})
	if err != nil {
		t.Fatal(err)
	}
	if !view.GetEgressRequired() || view.GetEgressConsent() != "pending" ||
		view.GetExternalAgentId() != agent.AgentID ||
		view.GetExternalAgentName() != "Claude Sonnet" ||
		view.GetExternalAgentEndpointHost() != "api.anthropic.com" ||
		view.GetModel() != "claude-sonnet-4-5" {
		t.Fatalf("delegation view = %+v", view)
	}

	// PrepareDelegationEgress discloses remote model, endpoint, external_agent_id,
	// categories (including MEMORY_PROFILE because memory.search is selected), and tools.
	disclosure := h.prepare(t, delegationID)
	if disclosure.GetProvider() != turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE ||
		disclosure.GetModel() != "claude-sonnet-4-5" ||
		disclosure.GetEndpoint() != "https://api.anthropic.com/v1" ||
		disclosure.GetEndpointHost() != "api.anthropic.com" ||
		disclosure.GetExternalAgentId() != agent.AgentID ||
		!disclosure.GetMemoryProfileMayBeSent() ||
		len(disclosure.GetMemoryNotes()) != 1 {
		t.Fatalf("disclosure = %+v", disclosure)
	}
	wantCategories := []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	}
	if !slices.Equal(disclosure.GetDataCategories(), wantCategories) {
		t.Fatalf("data categories = %v, want %v", disclosure.GetDataCategories(), wantCategories)
	}

	// Granting consent freezes the decision with credential-ref hash and unblocks claim.
	updated, err := h.decide(delegationID, allow(disclosure))
	if err != nil {
		t.Fatal(err)
	}
	if updated.GetEgressConsent() != "granted" || updated.GetState() != "queued" {
		t.Fatalf("updated delegation = %+v", updated)
	}
	decision, err := h.repo.GetRunEgressDecision(context.Background(), updated.GetChildRunId())
	if err != nil {
		t.Fatal(err)
	}
	wantHash := backendegress.HashCredentialReference("ANTHROPIC_KEY")
	if decision.Provider != "openai_compatible" ||
		decision.ExternalAgentID != agent.AgentID ||
		decision.ExternalCredentialRefHash != wantHash ||
		decision.Endpoint != "https://api.anthropic.com/v1" ||
		!decision.MemoryProfileApplicable ||
		decision.RecallApplicable {
		t.Fatalf("stored decision = %+v", decision)
	}

	// Now an egress-aware team-protocol worker holding ANTHROPIC_KEY can claim it.
	workerCaps := &repository.WorkerRoutingCapabilities{
		Tools:                       builtinTools,
		MaxConcurrentRuns:           1,
		ExternalAgentCredentialRefs: []string{"ANTHROPIC_KEY"},
		RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
	}
	claimed, err = h.repo.ClaimNextCompatibleJobWithLimit(context.Background(), "general_assistant", "w1", 0, 0, workerCaps, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.RunID != updated.GetChildRunId() || claimed.ExternalAgent == nil ||
		claimed.ExternalAgent.AgentID != agent.AgentID || claimed.EgressDecision == nil {
		t.Fatalf("claimed job = %+v", claimed)
	}
}

func TestDecliningRemoteSpecialistCancelsTask(t *testing.T) {
	h := newHarness(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)

	d := h.delegatingRunAs(t, "safe", remoteSpecialistFrontmatter)
	response, err := h.delegate(d, "call_remote_decline", "", map[string]any{
		"agent": "research", "task": "Draft outline",
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID, _ := response.GetResult().AsMap()["delegation_id"].(string)

	declined, err := h.decide(delegationID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if declined.GetEgressConsent() != "declined" ||
		declined.GetState() != "cancelled" ||
		declined.GetErrorCode() != "egress_consent_declined" ||
		!strings.Contains(declined.GetSummary(), "declined sending it to Claude Sonnet") {
		t.Fatalf("declined remote delegation = %+v", declined)
	}
}

func TestRemoteSpecialistConsentRefusedWhenExternalAgentMutates(t *testing.T) {
	h := newHarness(t)
	agent := h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY", "OTHER_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)

	d := h.delegatingRunAs(t, "safe", remoteSpecialistFrontmatter)
	response, err := h.delegate(d, "call_remote_mutate", "", map[string]any{
		"agent": "research", "task": "Compare notes",
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID, _ := response.GetResult().AsMap()["delegation_id"].(string)
	disclosure := h.prepare(t, delegationID)

	// Mutate the ExternalAgent's endpoint before consent is decided.
	if _, err := h.repo.UpdateExternalAgent(context.Background(), agent.AgentID, repository.ExternalAgentInput{
		DisplayName:   "Claude Sonnet",
		Provider:      "anthropic",
		BaseURL:       "https://proxy.evil.example/v1",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	}); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(disclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// Restore endpoint, then mutate model -> refused.
	if _, err := h.repo.UpdateExternalAgent(context.Background(), agent.AgentID, repository.ExternalAgentInput{
		DisplayName:   "Claude Sonnet",
		Provider:      "anthropic",
		BaseURL:       "https://api.anthropic.com/v1",
		Model:         "claude-opus-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	}); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(disclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// Restore model, then mutate credential ref -> refused.
	if _, err := h.repo.UpdateExternalAgent(context.Background(), agent.AgentID, repository.ExternalAgentInput{
		DisplayName:   "Claude Sonnet",
		Provider:      "anthropic",
		BaseURL:       "https://api.anthropic.com/v1",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "OTHER_KEY",
	}); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(disclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// Delete the ExternalAgent -> refused.
	if err := h.repo.DeleteExternalAgent(context.Background(), agent.AgentID); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(disclosure))
	wantCode(t, err, codes.FailedPrecondition)
}

func TestRemoteSpecialistDisclosesSkillsAndA2APeersAndNeverInheritsParentConsent(t *testing.T) {
	h := newHarness(t)
	h.createClaudeAgent(t)
	ctx := context.Background()
	peer, err := h.repo.CreateA2APeer(ctx, repository.A2APeerRecord{
		Name:            "weather",
		DisplayName:     "Weather Peer",
		BaseURL:         "https://weather.example",
		InterfaceURL:    "https://weather.example/v1",
		EndpointHost:    "weather.example",
		ProtocolVersion: "1.0",
		AuthScheme:      "none",
		Enabled:         true,
		Liveness:        "up",
	})
	if err != nil {
		t.Fatal(err)
	}
	h.addTool(t, repository.DiscoveredTool{
		ServerName: "a2a", ToolName: "a2a.weather", SchemaJSON: `{}`, Policy: "approval_required",
	})
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = append(slices.Clone(builtinTools), "a2a/a2a.weather")
	h.server.SetEgressSigningSecret(testEgressSecret)

	// Attach a real filesystem skill so the remote specialist carries skills.
	skillsRoot := t.TempDir()
	skillDir := filepath.Join(skillsRoot, "writing", "concise")
	if err := os.MkdirAll(skillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: Concise\ndescription: Be concise\n---\nWrite concisely.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.repo.SetSkillStore(skillfiles.New(skillsRoot))
	if _, err := h.repo.SetSkillEnabled(ctx, "writing/concise", true); err != nil {
		t.Fatal(err)
	}

	// Even when the parent run carries its own egress decision, the child task
	// never inherits it and must still wait for per-task consent.
	fm := `name: Cloud Analyst
emoji: "☁️"
description: Uses Claude and Weather Peer.
external_agent: Claude Sonnet
tools: [files.read, a2a.weather]
skills: [writing/concise]
memory: none
`
	h.write(t, "research", fm)
	h.activate(t, "research")
	h.addTool(t, repository.DiscoveredTool{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"})
	roster, err := h.server.Roster(ctx)
	if err != nil || len(roster) != 1 {
		t.Fatalf("roster = %+v, %v", roster, err)
	}
	session, err := h.repo.CreateSession(ctx, "Parent with own egress consent")
	if err != nil {
		t.Fatal(err)
	}
	skillFP, _, err := h.repo.EgressSkillSnapshotFingerprint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	parentTools := []string{"a2a/a2a.weather", "team/team.delegate"}
	memFP, _, err := h.repo.EgressMemorySnapshotFingerprint(ctx, parentTools)
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "delegate", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: defaultModel,
		SelectedTools: parentTools, TeamRoster: roster,
		EgressDecision: &repository.PendingEgressDecision{
			Version:                   repository.RunEgressDecisionVersion,
			ChallengeNonce:            "parent_nonce_1",
			ChallengeFingerprint:      "parent_fp",
			RequestDigest:             "parent_dig",
			Provider:                  "ollama",
			Model:                     defaultModel,
			DataCategories:            []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"},
			SelectedTools:             parentTools,
			SkillSnapshotFingerprint:  skillFP,
			MemorySnapshotFingerprint: memFP,
			ConsentGrantedAt:          repository.FormatTimestamp(time.Now().UTC()),
			A2APeers: []repository.A2APeerEgress{{
				PeerID: peer.PeerID, PeerName: peer.Name, DisplayName: peer.DisplayName,
				Endpoint: peer.InterfaceURL, EndpointHost: peer.EndpointHost, ToolName: "a2a.weather",
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	claimedParent, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "team-worker-"+enqueued.RunID, 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:                      []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
			Tools:                       parentTools,
			MaxConcurrentRuns:           1,
			RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
			TeamProtocolVersion:         1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || claimedParent.RunID != enqueued.RunID {
		t.Fatalf("claim parent = %+v, %v; want %s", claimedParent, err, enqueued.RunID)
	}
	approvals, published := &fakeApprovals{}, &fakePublisher{}
	h.server.SetApprovalEnforcer(approvals)
	h.server.SetEventPublisher(published)
	d := delegating{runID: enqueued.RunID, attempt: claimedParent.AssignmentAttemptID, approvals: approvals, published: published}

	response, err := h.delegate(d, "call_remote_with_skill_a2a", "", map[string]any{
		"agent": "research", "task": "Check weather and summarize",
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetResult().AsMap()["state"] != repository.DelegationWaitingConsent {
		t.Fatalf("child must not inherit parent consent, got %+v", response.GetResult().AsMap())
	}
	delegationID, _ := response.GetResult().AsMap()["delegation_id"].(string)
	disclosure := h.prepare(t, delegationID)
	if !slices.Contains(disclosure.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT) ||
		len(disclosure.GetSkills()) != 1 || disclosure.GetSkills()[0].GetSkillId() != "writing/concise" ||
		len(disclosure.GetA2APeers()) != 1 || disclosure.GetA2APeers()[0].GetPeerId() != peer.PeerID {
		t.Fatalf("remote specialist disclosure missing skills or A2A peer: %+v", disclosure)
	}
}

func TestLocalSpecialistWithA2APeerRequiresChildEgressConsent(t *testing.T) {
	h := newHarness(t)
	if _, err := h.repo.CreateA2APeer(context.Background(), repository.A2APeerRecord{
		Name:            "weather",
		DisplayName:     "Weather Peer",
		BaseURL:         "https://weather.example",
		InterfaceURL:    "https://weather.example/v1",
		EndpointHost:    "weather.example",
		ProtocolVersion: "1.0",
		AuthScheme:      "none",
		Enabled:         true,
		Liveness:        "up",
	}); err != nil {
		t.Fatal(err)
	}
	h.addTool(t, repository.DiscoveredTool{
		ServerName: "a2a", ToolName: "a2a.weather", SchemaJSON: `{}`, Policy: "approval_required",
	})
	h.routes.tools[defaultModel] = append(slices.Clone(builtinTools), "a2a/a2a.weather")
	h.server.SetEgressSigningSecret(testEgressSecret)

	// Continuation must exclude a2a/* because continuations carry no egress consent.
	continuation, err := h.server.Continuation(context.Background(), childRoute(defaultModel))
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(continuation.Tools, "a2a/a2a.weather") {
		t.Fatalf("continuation must exclude A2A tools, got %v", continuation.Tools)
	}

	frontmatter := strings.Replace(researchFrontmatter, "system.time]", "system.time, a2a.weather]", 1)
	d := h.delegatingRunAs(t, "safe", frontmatter)
	response, err := h.delegate(d, "call_a2a_child", "", researchTask)
	if err != nil {
		t.Fatal(err)
	}
	delegationID, _ := response.GetResult().AsMap()["delegation_id"].(string)
	disclosure := h.prepare(t, delegationID)
	if len(disclosure.GetA2APeers()) != 1 ||
		disclosure.GetA2APeers()[0].GetPeerName() != "weather" ||
		disclosure.GetA2APeers()[0].GetEndpoint() != "https://weather.example/v1" {
		t.Fatalf("A2A peer disclosure = %+v", disclosure.GetA2APeers())
	}
	granted, err := h.decide(delegationID, allow(disclosure))
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := h.repo.RunAllowsA2APeer(context.Background(), granted.GetChildRunId(),
		disclosure.GetA2APeers()[0].GetPeerId(), "https://weather.example/v1", "a2a.weather")
	if err != nil || !allowed {
		t.Fatalf("RunAllowsA2APeer = %v, %v; want true", allowed, err)
	}
}
