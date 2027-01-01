package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

// emptyAssistantContentSHA256 is the content identity of the empty assistant
// placeholder every enqueue creates. A run starts life with no output, and the
// digest has to say so exactly rather than be left absent, because a later
// duplicate terminal report is judged against it.
//
// It is a constant, and an unexported one: this value is the fixed point
// duplicate detection compares against, so nothing — in this package or any
// other — may rebind it at runtime. The literal is the lowercase SHA-256 of
// zero bytes; a test in this package pins it to runoutcome.ContentSHA256("")
// so the two can never drift apart.
const emptyAssistantContentSHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

const maxEgressSkillNamesInNotice = 8

// Run trigger origins. The first four mirror the CHECK constraint on
// agent_runs.trigger_origin (migration 0045). RunTriggerOriginChannel marks
// turns ingested through a messaging channel gateway (CHN-000..CHN-002); it
// persists as a non-chat trigger_origin in agent_runs (so SQLite-level MEM-009
// fences exclude it fail-closed) and records "triggerOrigin": "channel" in
// jobs.payload_json.
const (
	RunTriggerOriginChat        = "chat"
	RunTriggerOriginExternalMCP = "external_mcp"
	RunTriggerOriginAutomation  = "automation"
	RunTriggerOriginDelegation  = "delegation"
	RunTriggerOriginChannel     = "channel"
)

type EnqueueUserMessageInput struct {
	SessionID   string
	Content     string
	ContentType string
	// JobUserText, when non-empty, overrides Content in the queued job's
	// payload.userText while Content is stored in messages.content (used for
	// framed watch_event messages).
	JobUserText            string
	AgentID                string
	ModelProvider          string
	LocalEngineID          string
	RequestedLocalEngineID string
	Model                  string
	RequestedModel         string
	ExecutionModel         string
	IdempotencyKey         string
	// IdempotencyContent overrides Content when hashing the idempotency
	// fingerprint (for example when Content wraps raw text in a random-nonce
	// retrieval frame so identical retries must match the unframed payload).
	IdempotencyContent             string
	RequestedTools                 []string
	SelectedTools                  []string
	RequiredContextTokens          int
	RequiredMaxOutputTokens        int
	RequiredModalities             []string
	ReasoningEffort                string
	MinimumWorkerMaxConcurrentRuns int
	EgressDecision                 *PendingEgressDecision
	// TeamRoster is the team this run is offered, built by the service for an
	// attended local Turing run. Empty for every other run.
	TeamRoster []TeamRosterEntry
	// TeamContinuation is what the run's continuation may use if it delegates
	// or launches deferred remote MCP operations. Frozen when TeamRoster is
	// kept or DeferredMCPAllowed is true.
	TeamContinuation TeamContinuation
	// DeferredMCPAllowed signals that this attended local-model chat run may
	// create durable deferred remote MCP tasks (MCPP-005), freezing
	// TeamContinuation and requiring a protocol-v1 worker (falling back to
	// plain routing if no v1 worker is connected).
	DeferredMCPAllowed bool
	// Unattended marks work nobody asked for when it runs (RunUnattended).
	// Only a caller that writes the run's automation_runs row in the same
	// transaction sets it. It is written once, into jobs.unattended, which
	// the claim reads to take attended work first.
	Unattended bool
	// TriggerOrigin names who submitted this run ('chat', 'external_mcp',
	// 'automation', 'delegation', 'channel'). Empty defaults to 'chat' (or
	// 'automation' when Unattended is true).
	TriggerOrigin string
	// MemoryControl carries optional per-turn memory channel overrides.
	MemoryControl *MemoryControl
	// EnforceSelectedTools makes SelectedTools binding on this run (an empty
	// set means no tools may run). Requires a team-protocol v1 worker.
	EnforceSelectedTools bool
	// watchInternalTools may only be set by AcceptWatchProposal and
	// fireEventAutomationTx so external callers (ChatService, inbound MCP/A2A)
	// can never smuggle tools into an attached watch-thread session.
	watchInternalTools bool
	// EnforceAllowedSkills restricts frozen skill snapshots to AllowedSkillFolders
	// (an empty slice means zero skills are attached to this run).
	EnforceAllowedSkills bool
	AllowedSkillFolders  []string
	// AgentProfile freezes a specialist profile onto the run (for example via
	// inbound MCP turing.tasks.delegate). When set, the run requires a
	// team-protocol v1 worker, enforces SelectedTools, skips automatic recall,
	// withholds pinned persona and profile, filters skills by SkillPatterns,
	// and re-verifies the profile's enabled grant and team collision state
	// inside the enqueue transaction.
	AgentProfile  *AgentProfileSnapshot
	SkillPatterns []string
	// MemoryDestination overrides the run's MEM-017 sensitivity destination
	// (for example mcp_export:<client_id> or a2a:<peer_id> when a local run's
	// response leaves Turing over an inbound bridge).
	MemoryDestination *RunMemoryDestination
	// AttachmentIDs names staged attachments in SessionID to bind to this
	// user message and freeze onto the queued job (MOD-001/MOD-002/MOD-003).
	AttachmentIDs                    []string
	ValidateRouting                  func(context.Context, RoutingRequirements) error
	ResolveCapabilities              func(RoutingRequirements) *ProviderCapabilityRecord
	ResolveLocalModel                func(localEngineID string, configuredModel string) string
	ResolveHarnessRemoteEndpointHost func(profileID string, vendor string, transport string) string
}

type RoutingRequirements struct {
	AgentID                        string
	ModelProvider                  string
	LocalEngineID                  string
	Model                          string
	RequestedTools                 []string
	SelectedTools                  []string
	RequiredContextTokens          int
	RequiredMaxOutputTokens        int
	RequiredModalities             []string
	ReasoningEffort                string
	MinimumWorkerMaxConcurrentRuns int
	ExternalAgent                  bool
	ExternalAgentCredentialRef     string
	ExternalAgentSupportsVision    bool
	ExternalAgentCapabilities      *ProviderCapabilityRecord
	AgentHarness                   bool
	AgentHarnessID                 string
	AgentHarnessVendor             string
	AgentHarnessTransport          string
	AgentHarnessProfileID          string
	AgentHarnessGovernanceMode     string
	AgentHarnessMCPBridgeEnabled   bool
	AgentHarnessRemoteEndpointHost string
	// RemoteEgressDecision is true when the job carries a frozen egress
	// decision of any shape — a remote model, an external agent, an external
	// agent harness, or a local model whose tools reach a remote MCP server or
	// an integration. The worker that executes it has to be able to validate
	// one, and the destination of the *model* says nothing about whether it
	// does: an Ollama run calling a remote tool sends the user's tool arguments
	// off the machine exactly as a remote model sends their message.
	RemoteEgressDecision bool
	// MinimumTeamProtocolVersion is the lowest agent-team protocol a worker
	// must speak to run the job. Zero is every worker.
	MinimumTeamProtocolVersion int
	// RequiresAttachments is true when the job binds one or more typed
	// attachments and therefore requires a worker advertising supports_attachments.
	RequiresAttachments bool
	// RequiresVision is true when the job includes one or more image
	// attachments and therefore requires a route/model declaring supports_vision.
	RequiresVision bool
}

type RoutingModelCapability struct {
	Provider         string
	EngineID         string
	Model            string
	MaxContextTokens int
	SupportsVision   bool
	Capabilities     *ProviderCapabilityRecord
}

type WorkerRoutingCapabilities struct {
	Models                      []RoutingModelCapability
	Tools                       []string
	MaxConcurrentRuns           int
	ExternalAgentCredentialRefs []string
	RemoteEgressDecisionVersion int
	TeamProtocolVersion         int
	SupportsAttachments         bool
	DefaultLocalEngineID        string
	SupportsAgentHarnesses      bool
	AdvertisedHarnessProfiles   []AdvertisedHarnessProfile
	AgentHarnessEnabled         bool
}

type PendingRoutingWork struct {
	RunID        string
	Requirements RoutingRequirements
	// Clock is the run's durable queue state as of this read. The sweep decides
	// notices and bounded outcomes from it rather than from anything it holds
	// in memory, so a reconnect, a capability change, a requeue, or a restart
	// cannot hand a waiting run a fresh deadline.
	Clock QueueWaitClock
}

type PendingRoutingCursor struct {
	CreatedAtNanos int64
	JobID          string
}

type EnqueueUserMessageResult struct {
	SessionID           string
	UserMessageID       string
	AssistantMessageID  string
	RunID               string
	JobID               string
	TraceID             string
	Status              string
	SessionUpdatedEvent Event
	QueuedEvent         Event
	// Replayed is true when an existing idempotent enqueue was returned. Its
	// events already reached the durable log and must not be published again.
	Replayed bool
	// RoutingEvents carries the notices written in the same transaction as the
	// run — today, the one saying this message is leaving the machine. They are
	// returned rather than published here because the repository does not own
	// the event bus, and a caller that forgot to publish them would leave a
	// subscriber with no record of the egress.
	RoutingEvents []Event
}

type Job struct {
	JobID                          string
	RunID                          string
	SessionID                      string
	UserMessageID                  string
	AssistantMessageID             string
	AgentID                        string
	TraceID                        string
	ModelProvider                  string
	LocalEngineID                  string
	Model                          string
	UserText                       string
	RequestedTools                 []string
	RequiredContextTokens          int
	RequiredMaxOutputTokens        int
	RequiredModalities             []string
	ReasoningEffort                string
	FrozenCapabilities             *ProviderCapabilityRecord
	MinimumWorkerMaxConcurrentRuns int
	MinimumTeamProtocolVersion     int
	Attempt                        int
	AssignmentAttemptID            string
	// ExpectedStateVersion is the run's version at the moment this claim
	// committed queued -> running. The worker echoes it on later reports, so a
	// report computed against a state the run has already left is refused
	// rather than applied.
	ExpectedStateVersion int64
	Skills               []SkillSnapshot
	// ExternalAgent is nil for the local assistant, which is the default and
	// the common case.
	ExternalAgent  *ExternalAgentTarget
	AgentHarness   *AgentHarnessTarget
	EgressDecision *RunEgressDecision
	SelectedTools  []string
	// PinnedPersona and PinnedProfile are the vault's two pinned documents as
	// they read when the message was accepted, frozen here for the same reason
	// the skills are: an edit while the job waits must not rewrite the run.
	PinnedPersona *PinnedPersonaSnapshot
	PinnedProfile *PinnedProfileSnapshot
	// MemorySnapshotFingerprint binds this job to the pinned material above. The
	// runtime re-derives it from the snapshot it was handed and refuses a
	// mismatch before it speaks to a provider.
	MemorySnapshotFingerprint string
	// AgentProfile, EnforceSelectedTools and SkipAutomaticRecall are the
	// specialist-job contract (team protocol 1). All three are absent on every
	// ordinary turn, which decodes to nil and false.
	AgentProfile         *AgentProfileSnapshot
	EnforceSelectedTools bool
	SkipAutomaticRecall  bool
	// MemoryPolicy is the resolved per-run memory channel policy frozen at
	// enqueue (global + session + turn). Nil on legacy jobs.
	MemoryPolicy *EffectiveMemoryPolicy
	// AllowExternalAgentRecall is true only when an ExternalAgent-routed run
	// explicitly opted into cross-session recall and its RunEgressDecision
	// discloses and acknowledges CROSS_SESSION_RECALL.
	AllowExternalAgentRecall bool
	// Attachments carries frozen metadata for typed attachments bound to the
	// run's user message. Bytes are fetched via FetchAttachmentForRuntime.
	Attachments []AttachmentSnapshot
	// DelegationProfileID and DelegationProfileRevision name the specialist
	// a delegated task was created for, from its delegation row, so the
	// dispatcher can check that profile file is still active at that
	// revision before any worker is sent the task. Both are empty on every
	// run that is not a delegated task.
	DelegationProfileID       string
	DelegationProfileRevision string
	// ContinuesRunID is the parent run ID when this job is a delegation join's
	// continuation run, or empty otherwise.
	ContinuesRunID string
	StartedEvent   Event
	// DelegationEvents are what starting a delegated task reported on its
	// parent's stream.
	DelegationEvents []Event
}

// AgentProfileSnapshot is the specialist a delegated job runs as, frozen when
// the delegation was created so a later profile edit cannot rewrite it.
type AgentProfileSnapshot struct {
	ProfileID         string `json:"profileId"`
	Revision          string `json:"revision"`
	DisplayName       string `json:"displayName"`
	Emoji             string `json:"emoji"`
	Instructions      string `json:"instructions"`
	MaxToolCalls      int    `json:"maxToolCalls"`
	MaxToolIterations int    `json:"maxToolIterations,omitempty"`
}

// PinnedPersonaSnapshot and PinnedProfileSnapshot are the frozen halves of one
// run's pinned memory. Withheld says the tier was off or unreadable, which is a
// different fact from an empty body and must never be inferred from one.
type PinnedPersonaSnapshot struct {
	PersonaID           string `json:"personaId"`
	DisplayName         string `json:"displayName"`
	Body                string `json:"body"`
	ContentHash         string `json:"contentHash"`
	Withheld            bool   `json:"withheld"`
	Sensitivity         string `json:"sensitivity,omitempty"`
	SensitivityOverride bool   `json:"sensitivityOverride,omitempty"`
}

type PinnedProfileSnapshot struct {
	ProfileID           string `json:"profileId"`
	Body                string `json:"body"`
	ContentHash         string `json:"contentHash"`
	Withheld            bool   `json:"withheld"`
	Sensitivity         string `json:"sensitivity,omitempty"`
	SensitivityOverride bool   `json:"sensitivityOverride,omitempty"`
}

type queuedJobPayload struct {
	UserText                       string                    `json:"userText"`
	LocalEngineID                  string                    `json:"localEngineId,omitempty"`
	RequestedTools                 []string                  `json:"requestedTools"`
	RequiredContextTokens          int                       `json:"requiredContextTokens"`
	RequiredMaxOutputTokens        int                       `json:"requiredMaxOutputTokens,omitempty"`
	RequiredModalities             []string                  `json:"requiredModalities,omitempty"`
	ReasoningEffort                string                    `json:"reasoningEffort,omitempty"`
	FrozenCapabilities             *ProviderCapabilityRecord `json:"frozenCapabilities,omitempty"`
	MinimumWorkerMaxConcurrentRuns int                       `json:"minimumWorkerMaxConcurrentRuns"`
	// Absent on every job that needs no team-protocol worker, which reads as 0.
	MinimumTeamProtocolVersion int                    `json:"minimumTeamProtocolVersion,omitempty"`
	Skills                     []SkillSnapshot        `json:"skills"`
	ExternalAgent              *ExternalAgentTarget   `json:"externalAgent"`
	AgentHarness               *AgentHarnessTarget    `json:"agentHarness,omitempty"`
	EgressDecision             *RunEgressDecision     `json:"egressDecision"`
	SelectedTools              []string               `json:"selectedTools"`
	PinnedPersona              *PinnedPersonaSnapshot `json:"pinnedPersona"`
	PinnedProfile              *PinnedProfileSnapshot `json:"pinnedProfile"`
	MemorySnapshotFingerprint  string                 `json:"memorySnapshotFingerprint"`
	AgentProfile               *AgentProfileSnapshot  `json:"agentProfile"`
	EnforceSelectedTools       bool                   `json:"enforceSelectedTools"`
	SkipAutomaticRecall        bool                   `json:"skipAutomaticRecall"`
	MemoryPolicy               *EffectiveMemoryPolicy `json:"memoryPolicy,omitempty"`
	AllowExternalAgentRecall   bool                   `json:"allowExternalAgentRecall,omitempty"`
	Attachments                []AttachmentSnapshot   `json:"attachments,omitempty"`
	RequiresAttachments        bool                   `json:"requiresAttachments,omitempty"`
	RequiresVision             bool                   `json:"requiresVision,omitempty"`
}

type Assignment struct {
	JobID     string
	RunID     string
	WorkerID  string
	AttemptID string
}

var ErrAssignmentFenced = errors.New("assignment attempt is fenced")
var ErrIdempotencyConflict = errors.New("idempotency key was already used for a different request")

type sendMessageIdempotencyRecord struct {
	SessionID           string
	RequestFingerprint  string
	UserMessageID       string
	AssistantMessageID  string
	RunID               string
	JobID               string
	TraceID             string
	QueuedEventSequence int64
	CreatedAt           string
}

func (record sendMessageIdempotencyRecord) result() EnqueueUserMessageResult {
	return EnqueueUserMessageResult{
		SessionID:          record.SessionID,
		UserMessageID:      record.UserMessageID,
		AssistantMessageID: record.AssistantMessageID,
		RunID:              record.RunID,
		JobID:              record.JobID,
		TraceID:            record.TraceID,
		Status:             "queued",
		QueuedEvent: Event{
			SessionID: record.SessionID,
			RunID:     sql.NullString{String: record.RunID, Valid: true},
			TraceID:   record.TraceID,
			Sequence:  record.QueuedEventSequence,
			Type:      "agent.run.queued",
			CreatedAt: record.CreatedAt,
		},
		Replayed: true,
	}
}

// pinnedPersonaSnapshot and pinnedProfileSnapshot project the hashed preimage
// onto the job. They are derived from the same struct the fingerprint covers,
// so a job can never carry bytes its own fingerprint did not see.
func pinnedPersonaSnapshot(preimage backendegress.MemorySnapshot) PinnedPersonaSnapshot {
	return PinnedPersonaSnapshot{
		PersonaID:           preimage.PersonaID,
		DisplayName:         preimage.PersonaDisplayName,
		Body:                preimage.PersonaBody,
		ContentHash:         preimage.PersonaContentHash,
		Withheld:            preimage.PersonaWithheld,
		Sensitivity:         preimage.PersonaSensitivity,
		SensitivityOverride: preimage.PersonaSensitivityOverride,
	}
}

func pinnedProfileSnapshot(preimage backendegress.MemorySnapshot) PinnedProfileSnapshot {
	return PinnedProfileSnapshot{
		ProfileID:           preimage.ProfileID,
		Body:                preimage.ProfileBody,
		ContentHash:         preimage.ProfileContentHash,
		Withheld:            preimage.ProfileWithheld,
		Sensitivity:         preimage.ProfileSensitivity,
		SensitivityOverride: preimage.ProfileSensitivityOverride,
	}
}

func enqueueRequestFingerprint(input EnqueueUserMessageInput) (string, error) {
	type egressFingerprint struct {
		Version                       int                         `json:"version"`
		Provider                      string                      `json:"provider"`
		Model                         string                      `json:"model"`
		RequestDigest                 string                      `json:"request_digest"`
		ExternalAgentID               string                      `json:"external_agent_id"`
		ExternalCredentialRefHash     string                      `json:"external_credential_ref_hash"`
		Endpoint                      string                      `json:"endpoint"`
		EndpointHost                  string                      `json:"endpoint_host"`
		DataCategories                []string                    `json:"data_categories"`
		SelectedTools                 []string                    `json:"selected_tools"`
		SkillSnapshotFingerprint      string                      `json:"skill_snapshot_fingerprint"`
		RecallApplicable              bool                        `json:"recall_applicable"`
		MemoryProfileApplicable       bool                        `json:"memory_profile_applicable"`
		MemorySnapshotFingerprint     string                      `json:"memory_snapshot_fingerprint"`
		AttachmentSnapshotFingerprint string                      `json:"attachment_snapshot_fingerprint,omitempty"`
		ImageAttachmentCount          int                         `json:"image_attachment_count,omitempty"`
		AudioAttachmentCount          int                         `json:"audio_attachment_count,omitempty"`
		FileAttachmentCount           int                         `json:"file_attachment_count,omitempty"`
		RemoteMCPServers              []RemoteMCPServerEgress     `json:"remote_mcp_servers"`
		RemoteMCPDeferredPolling      bool                        `json:"remote_mcp_deferred_polling,omitempty"`
		IntegrationEndpoints          []IntegrationEndpointEgress `json:"integration_endpoints"`
		WebDestinations               []WebEgressDestination      `json:"web_destinations,omitempty"`
		WebhookEndpoints              []WebhookEndpointEgress     `json:"webhook_endpoints,omitempty"`
		A2APeers                      []A2APeerEgress             `json:"a2a_peers"`
		AgentHarnessID                string                      `json:"agent_harness_id,omitempty"`
		AgentHarnessVendor            string                      `json:"agent_harness_vendor,omitempty"`
		AgentHarnessTransport         string                      `json:"agent_harness_transport,omitempty"`
		AgentHarnessProfileID         string                      `json:"agent_harness_profile_id,omitempty"`
		AgentHarnessGovernanceMode    string                      `json:"agent_harness_governance_mode,omitempty"`
		AgentHarnessMCPBridgeEnabled  bool                        `json:"agent_harness_mcp_bridge_enabled,omitempty"`
		AgentHarnessEphemeralSession  bool                        `json:"agent_harness_ephemeral_session,omitempty"`
	}
	var egressDecision *egressFingerprint
	if input.EgressDecision != nil {
		egressDecision = &egressFingerprint{
			Version:                       input.EgressDecision.Version,
			Provider:                      input.EgressDecision.Provider,
			Model:                         input.EgressDecision.Model,
			RequestDigest:                 input.EgressDecision.RequestDigest,
			ExternalAgentID:               input.EgressDecision.ExternalAgentID,
			ExternalCredentialRefHash:     input.EgressDecision.ExternalCredentialRefHash,
			Endpoint:                      input.EgressDecision.Endpoint,
			EndpointHost:                  input.EgressDecision.EndpointHost,
			DataCategories:                append([]string(nil), input.EgressDecision.DataCategories...),
			SelectedTools:                 append([]string(nil), input.EgressDecision.SelectedTools...),
			SkillSnapshotFingerprint:      input.EgressDecision.SkillSnapshotFingerprint,
			RecallApplicable:              input.EgressDecision.RecallApplicable,
			MemoryProfileApplicable:       input.EgressDecision.MemoryProfileApplicable,
			MemorySnapshotFingerprint:     input.EgressDecision.MemorySnapshotFingerprint,
			AttachmentSnapshotFingerprint: input.EgressDecision.AttachmentSnapshotFingerprint,
			ImageAttachmentCount:          input.EgressDecision.ImageAttachmentCount,
			AudioAttachmentCount:          input.EgressDecision.AudioAttachmentCount,
			FileAttachmentCount:           input.EgressDecision.FileAttachmentCount,
			RemoteMCPServers:              append([]RemoteMCPServerEgress(nil), input.EgressDecision.RemoteMCPServers...),
			RemoteMCPDeferredPolling:      input.EgressDecision.RemoteMCPDeferredPolling,
			IntegrationEndpoints:          cloneIntegrationEndpoints(input.EgressDecision.IntegrationEndpoints),
			WebDestinations:               CloneWebDestinations(input.EgressDecision.WebDestinations),
			WebhookEndpoints:              cloneWebhookEndpoints(input.EgressDecision.WebhookEndpoints),
			A2APeers:                      cloneA2APeerEgress(input.EgressDecision.A2APeers),
			AgentHarnessID:                input.EgressDecision.AgentHarnessID,
			AgentHarnessVendor:            input.EgressDecision.AgentHarnessVendor,
			AgentHarnessTransport:         input.EgressDecision.AgentHarnessTransport,
			AgentHarnessProfileID:         input.EgressDecision.AgentHarnessProfileID,
			AgentHarnessGovernanceMode:    input.EgressDecision.AgentHarnessGovernanceMode,
			AgentHarnessMCPBridgeEnabled:  input.EgressDecision.AgentHarnessMCPBridgeEnabled,
			AgentHarnessEphemeralSession:  input.EgressDecision.AgentHarnessEphemeralSession,
		}
	}
	version := 7
	requestedModel := input.RequestedModel
	if egressDecision == nil {
		version = 2
		requestedModel = ""
	}
	var memCtrl *MemoryControl
	if input.MemoryControl != nil && !input.MemoryControl.IsEmpty() {
		copyCtrl := *input.MemoryControl
		memCtrl = &copyCtrl
	}
	var memDest *RunMemoryDestination
	if input.MemoryDestination != nil && input.MemoryDestination.DestinationKind != "" && input.MemoryDestination.DestinationKind != backendegress.DestinationLocal {
		copyDest := *input.MemoryDestination
		memDest = &copyDest
	}
	fingerprintContent := input.Content
	if input.IdempotencyContent != "" {
		fingerprintContent = input.IdempotencyContent
	}
	canonical, err := json.Marshal(struct {
		Version                        int                   `json:"version"`
		SessionID                      string                `json:"session_id"`
		Content                        string                `json:"content"`
		ContentType                    string                `json:"content_type"`
		AgentID                        string                `json:"agent_id"`
		ModelProvider                  string                `json:"model_provider"`
		LocalEngineID                  string                `json:"local_engine_id,omitempty"`
		Model                          string                `json:"model"`
		RequestedModel                 string                `json:"requested_model,omitempty"`
		RequestedTools                 []string              `json:"requested_tools"`
		RequiredContextTokens          int                   `json:"required_context_tokens"`
		RequiredMaxOutputTokens        int                   `json:"required_max_output_tokens,omitempty"`
		RequiredModalities             []string              `json:"required_modalities,omitempty"`
		ReasoningEffort                string                `json:"reasoning_effort,omitempty"`
		MinimumWorkerMaxConcurrentRuns int                   `json:"minimum_worker_max_concurrent_runs"`
		EgressDecision                 *egressFingerprint    `json:"egress_decision,omitempty"`
		MemoryControl                  *MemoryControl        `json:"memory_control,omitempty"`
		EnforceSelectedTools           bool                  `json:"enforce_selected_tools,omitempty"`
		EnforceAllowedSkills           bool                  `json:"enforce_allowed_skills,omitempty"`
		AllowedSkillFolders            []string              `json:"allowed_skill_folders,omitempty"`
		MemoryDestination              *RunMemoryDestination `json:"memory_destination,omitempty"`
		AttachmentIDs                  []string              `json:"attachment_ids,omitempty"`
	}{
		Version:                        version,
		SessionID:                      input.SessionID,
		Content:                        fingerprintContent,
		ContentType:                    input.ContentType,
		AgentID:                        input.AgentID,
		ModelProvider:                  input.ModelProvider,
		LocalEngineID:                  input.RequestedLocalEngineID,
		Model:                          input.Model,
		RequestedModel:                 requestedModel,
		RequestedTools:                 input.RequestedTools,
		RequiredContextTokens:          input.RequiredContextTokens,
		RequiredMaxOutputTokens:        input.RequiredMaxOutputTokens,
		RequiredModalities:             input.RequiredModalities,
		ReasoningEffort:                input.ReasoningEffort,
		MinimumWorkerMaxConcurrentRuns: input.MinimumWorkerMaxConcurrentRuns,
		EgressDecision:                 egressDecision,
		MemoryControl:                  memCtrl,
		EnforceSelectedTools:           input.EnforceSelectedTools,
		EnforceAllowedSkills:           input.EnforceAllowedSkills,
		AllowedSkillFolders:            input.AllowedSkillFolders,
		MemoryDestination:              memDest,
		AttachmentIDs:                  sortedAttachmentIDs(input.AttachmentIDs),
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

func findSendMessageIdempotencyTx(ctx context.Context, tx *sql.Tx, idempotencyKey string) (sendMessageIdempotencyRecord, bool, error) {
	var record sendMessageIdempotencyRecord
	err := tx.QueryRowContext(ctx, `
		SELECT
			session_id,
			request_fingerprint,
			user_message_id,
			assistant_message_id,
			run_id,
			job_id,
			trace_id,
			queued_event_sequence,
			created_at
		FROM send_message_idempotency
		WHERE idempotency_key = ?
	`, idempotencyKey).Scan(
		&record.SessionID,
		&record.RequestFingerprint,
		&record.UserMessageID,
		&record.AssistantMessageID,
		&record.RunID,
		&record.JobID,
		&record.TraceID,
		&record.QueuedEventSequence,
		&record.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return sendMessageIdempotencyRecord{}, false, nil
	}
	if err != nil {
		return sendMessageIdempotencyRecord{}, false, err
	}
	return record, true, nil
}

// RetriesExhaustedCode marks a run that was terminally failed only after its
// retry budget was spent. It lets an operator distinguish "gave up after
// retries" from a run that failed on its first attempt.
const RetriesExhaustedCode = "retries_exhausted"

// RetryDecision reports how a retryable run failure was resolved: either the
// job was requeued for another attempt, or (once attempts were exhausted) the
// run was terminally failed and the terminal lifecycle events were emitted.
type RetryDecision struct {
	Requeued bool
	Events   []Event
	// StoppedTasks are the delegated runs the failure stopped; see
	// RunTransitionResult.StoppedTasks.
	StoppedTasks []string
}

// RetryableRunFailureInput is one report that a run failed in a way another
// attempt could survive.
//
// Worker and assignment attempt are the difference between the two shapes this
// repository accepts. Supplying both is a claim that the caller knows exactly
// who was holding the run when it was released — an authenticated attempt
// handing its own run back — and that claim is checked against the row before
// anything is written. Supplying neither is an honest statement that nobody can
// vouch for the run, which is what recovering exists to publish. Half an
// identity is neither, and is refused rather than quietly demoted to the weaker
// path.
type RetryableRunFailureInput struct {
	RunID string
	// ExpectedStateVersion is the version the release was computed against. It
	// is required for a confirmed release and unused otherwise: a caller with no
	// owner to name has nothing to prove the run has not moved on, so the
	// uncertain path resolves the expectation from the row inside its own
	// transaction instead.
	ExpectedStateVersion int64
	WorkerID             string
	AssignmentAttemptID  string
	Failure              runoutcome.Failure
	MaxAttempts          int
}

// confirmedRelease reports whether this input names the owner it is releasing.
func (input RetryableRunFailureInput) confirmedRelease() bool {
	return input.WorkerID != "" && input.AssignmentAttemptID != ""
}

// validate refuses an input that is neither a confirmed release nor an explicit
// uncertainty.
func (input RetryableRunFailureInput) validate() error {
	if (input.WorkerID == "") != (input.AssignmentAttemptID == "") {
		return ErrRetryIdentityIncomplete
	}
	if input.confirmedRelease() && input.ExpectedStateVersion < 1 {
		return ErrRunStateVersionInvalid
	}
	return nil
}

// identity projects the input onto the trigger identity a guarded transition
// fences on.
func (input RetryableRunFailureInput) identity() runTransitionIdentity {
	return runTransitionIdentity{
		workerID:            input.WorkerID,
		assignmentAttemptID: input.AssignmentAttemptID,
	}
}

// ErrRetryIdentityIncomplete rejects a retryable failure that names half an
// owner. A worker without its attempt, or an attempt without its worker, proves
// nothing about who was holding the run, and silently treating it as an
// uncertain recovery would hide a caller that meant to prove something.
var ErrRetryIdentityIncomplete = errors.New("incomplete retry assignment identity")

// RequeueOrFailRetryableRun handles a retryable run failure (for example a
// worker rejecting an assignment because it was busy). While the job still has
// attempts left it is requeued for another worker to claim; once the attempt
// budget is spent — or the run is no longer in a requeueable state — the run is
// terminally failed with a distinguishable code so the message does not bounce
// forever. input.MaxAttempts caps the total number of attempts.
//
// A confirmed release requeues the run in one transaction, one version, and one
// queued projection. An uncertain report commits the two real transitions the
// run actually went through. A confirmed release that fails any of its guards
// is fenced without a write; it never falls back to the uncertain path, because
// a caller that claimed to know the owner and was wrong has not discovered
// uncertainty — it has been overtaken.
func (r *Repository) RequeueOrFailRetryableRun(ctx context.Context, input RetryableRunFailureInput) (RetryDecision, error) {
	if err := input.validate(); err != nil {
		return RetryDecision{}, err
	}
	maxAttempts := input.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = defaultAssignmentMaxAttempts
	}
	runID := input.RunID
	// The caller normalizes before it gets here, so the only thing this reads
	// is the outcome that normalization produced. worker_busy and
	// worker_unavailable carry outcome none, which is what keeps a requeue from
	// terminalizing a run that is going to run.
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RetryDecision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var runStatus, sessionID, traceID, rowWorkerID, rowAttemptID string
	var stateVersion int64
	if err := tx.QueryRowContext(ctx, `
		SELECT status, session_id, trace_id, COALESCE(worker_id, ''), COALESCE(execution_attempt_id, ''), state_version
		FROM agent_runs
		WHERE id = ?
	`, runID).Scan(&runStatus, &sessionID, &traceID, &rowWorkerID, &rowAttemptID, &stateVersion); err != nil {
		return RetryDecision{}, err
	}
	if input.confirmedRelease() {
		// Every one of these is a claim about a run somebody else may be
		// holding, or about a state the run has already left. Applying one
		// would requeue work that is still executing, so the report is refused
		// before it can touch the row, the job, or the log.
		if runStatus != lifecycleRunning ||
			stateVersion != input.ExpectedStateVersion ||
			rowWorkerID != input.WorkerID ||
			rowAttemptID != input.AssignmentAttemptID {
			return RetryDecision{}, ErrAssignmentFenced
		}
	}
	attempt, jobID, jobErr := inProgressRetryJobTx(ctx, tx, runID, input)
	if jobErr != nil && !errors.Is(jobErr, sql.ErrNoRows) {
		return RetryDecision{}, jobErr
	}
	if input.confirmedRelease() && jobErr != nil {
		// The owner checked out against the run row but owns no in-progress
		// job, so the assignment it is releasing is not the one the queue
		// holds. That is the same fence as a stale attempt.
		return RetryDecision{}, ErrAssignmentFenced
	}
	// A run already fenced into recovering is still requeueable: recovering is
	// what a lost worker looks like, and it is the state a retry starts from. A
	// confirmed release has already proven a narrower thing than that.
	requeueable := input.confirmedRelease() ||
		((runStatus == lifecycleRunning || runStatus == lifecycleRecovering) && jobErr == nil)

	if requeueable && attempt < maxAttempts {
		requeued, requeueEvents, err := requeueRetryableRunTx(ctx, tx, jobID, input)
		if quiet, ok := asQuietCancellation(err); ok {
			// Cancelled instead, while quiet: not requeued, so no retry
			// notice, and the caller publishes the cancellation and keeps
			// dispatching.
			if err := tx.Commit(); err != nil {
				return RetryDecision{}, err
			}
			return RetryDecision{Events: quiet.result.Events, StoppedTasks: quiet.result.StoppedTasks}, nil
		}
		if err != nil {
			return RetryDecision{}, err
		}
		// attempt is the one that just failed, so the attempt the user is about to
		// wait through is attempt+1 — matching the counter the requeue has just
		// incremented.
		notice, err := newRetryNotice(runoutcome.NoticeDispatchRetry, attempt+1, maxAttempts)
		if err != nil {
			return RetryDecision{}, err
		}
		// The notice lands after every projection the requeue committed, so it
		// is anchored to the version the requeue just committed — the version a
		// client reading the notice will find on the run.
		noticeEvent, err := appendStepNoticeTx(ctx, tx, sessionID, runID, traceID, notice, requeued.StateVersion, now())
		if err != nil {
			return RetryDecision{}, err
		}
		if err := tx.Commit(); err != nil {
			return RetryDecision{}, err
		}
		return RetryDecision{Requeued: true, Events: append(requeueEvents, noticeEvent)}, nil
	}

	failure := input.Failure
	var events []Event
	if requeueable && attempt >= maxAttempts {
		// Giving up is its own outcome, reported under its own normalized code,
		// rather than the transient condition that triggered the last attempt.
		failure = runoutcome.NormalizeFailure(runoutcome.OriginDispatch, RetriesExhaustedCode, runoutcome.RetryClassNever)
		// The client renders a terminal failure card for agent.run.failed, but
		// that card explains the failure, not that retries were attempted and
		// exhausted; this notice carries the attempt count. Ordered before the
		// terminal events so the explanation precedes the failure it explains.
		notice, err := newRetryNotice(runoutcome.NoticeRecoveryExhausted, attempt, maxAttempts)
		if err != nil {
			return RetryDecision{}, err
		}
		// This notice precedes the terminal transition, so it is anchored to the
		// version the run still holds here. Naming the version the failure is
		// about to commit would claim a state that does not exist yet at this
		// point in the log, and the read is inside this transaction so no other
		// writer can move the row between the two.
		currentVersion, err := currentRunStateVersionTx(ctx, tx, runID)
		if err != nil {
			return RetryDecision{}, err
		}
		noticeEvent, err := appendStepNoticeTx(ctx, tx, sessionID, runID, traceID, notice, currentVersion, now())
		if err != nil {
			return RetryDecision{}, err
		}
		events = append(events, noticeEvent)
	}
	if failure.Reason() == runoutcome.ReasonNone {
		// A nonterminal dispatch condition on a run that cannot be requeued has
		// no honest terminal reason of its own; the run failed for want of a
		// worker, which is a dispatch failure, not a worker's verdict.
		failure = runoutcome.NormalizeFailure(runoutcome.OriginRecovery, "worker_unavailable", runoutcome.RetryClassNever)
	}
	terminal, err := failRunTx(ctx, tx, FailRunInput{RunID: runID, Failure: failure, resolveVersionInTx: true})
	if err != nil {
		return RetryDecision{}, err
	}
	events = append(events, terminal.Events...)
	if err := tx.Commit(); err != nil {
		return RetryDecision{}, err
	}
	return RetryDecision{Events: events, StoppedTasks: terminal.StoppedTasks}, nil
}

// inProgressRetryJobTx reads the in-progress job a retryable failure is about.
//
// A confirmed release must name the exact assignment the queue holds — the
// worker that leased it and the attempt it was dispatched under — because the
// whole authority of the direct edge is that this transaction can see who was
// holding the run. An uncertain report has no such names and takes whatever
// in-progress job the run has, which is the only thing it can honestly ask for.
func inProgressRetryJobTx(ctx context.Context, tx *sql.Tx, runID string, input RetryableRunFailureInput) (int, string, error) {
	var attempt int
	var jobID string
	err := tx.QueryRowContext(ctx, `
		SELECT id, attempt
		FROM jobs
		WHERE run_id = ?
			AND status = 'in_progress'
			AND (? = '' OR COALESCE(assignment_attempt_id, '') = ?)
			AND (? = '' OR COALESCE(lease_owner, '') = ?)
	`, runID,
		input.AssignmentAttemptID, input.AssignmentAttemptID,
		input.WorkerID, input.WorkerID,
	).Scan(&jobID, &attempt)
	return attempt, jobID, err
}

// requeueRetryableRunTx commits the requeue half of a retryable failure on the
// path the caller's proof entitles it to.
//
// The two are not variants of one write. A confirmed release moves the run
// straight back to the queue under the version and owner it named; an uncertain
// report commits the interval where nobody owned the run and then the requeue
// out of it. Choosing between them here, from the same input the guards above
// checked, is what keeps a claimed release from silently degrading into the
// weaker path when its proof does not hold.
func requeueRetryableRunTx(ctx context.Context, tx *sql.Tx, jobID string, input RetryableRunFailureInput) (RunState, []Event, error) {
	if !input.confirmedRelease() {
		return requeueRunThroughRecoveryTx(ctx, tx, input.RunID, "", runTransitionIdentity{}, true)
	}
	// The job half is the same release the uncertain path performs, so it runs
	// through the same helper. Naming the exact job and attempt keeps this
	// path's fence: a row that no longer matches means a newer attempt owns the
	// run, which the helper reports as ErrAssignmentFenced. The worker guard the
	// direct edge also requires was already applied when this transaction read
	// the job under lease_owner. Only the run transition below is specific to a
	// confirmed release.
	if err := releaseJobToPendingTx(ctx, tx, input.RunID, jobID, input.AssignmentAttemptID, true); err != nil {
		return RunState{}, nil, err
	}
	released, err := applyRunTransitionTx(ctx, tx,
		releaseRunningTransition(input.RunID, input.ExpectedStateVersion, input.identity()), nil)
	if err != nil {
		if errors.Is(err, ErrRunTransitionConflict) {
			return RunState{}, nil, ErrAssignmentFenced
		}
		return RunState{}, nil, err
	}
	return released.State, released.Events, nil
}

// newRetryNotice builds a bounded, allowlisted retry projection or fails
// closed. A notice that cannot be expressed in the closed vocabulary is not
// downgraded to prose; it is refused.
func newRetryNotice(category runoutcome.NoticeCategory, attempt int, maxAttempts int) (runoutcome.StepNotice, error) {
	if attempt < 1 || maxAttempts < 1 || attempt > maxAttempts || maxAttempts > runoutcome.MaxNoticeAttempts {
		return runoutcome.StepNotice{}, runoutcome.ErrUnsupportedNotice
	}
	return runoutcome.NewStepNotice(category, int32(attempt), int32(maxAttempts))
}

// requeueRunThroughRecoveryTx returns an active run and its in-progress job to
// the queue.
//
// The run passes through recovering on the way, and that is the point: the
// interval where nobody owned the run is a real phase of its life, and
// rewriting running straight back to queued erased it. Both transitions commit
// here, in this one transaction, each with its own version and its own
// projection — so a client reconciling on version never sees a number that
// never existed, and never sees the run claim forward progress it was not
// making.
//
// jobID and identity.assignmentAttemptID are optional guards. Retry after a
// worker rejection knows neither and requeues whatever in-progress job the run
// has; assignment reconciliation knows both and must not requeue a job a newer
// attempt already owns.
func requeueRunThroughRecoveryTx(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	jobID string,
	identity runTransitionIdentity,
	incrementAttempt bool,
) (RunState, []Event, error) {
	if err := releaseJobToPendingTx(ctx, tx, runID, jobID, identity.assignmentAttemptID, incrementAttempt); err != nil {
		return RunState{}, nil, err
	}
	return requeueRunLifecycleTx(ctx, tx, runID, identity, "uncertain")
}

// releaseJobToPendingTx hands a run's in-progress job back to the queue. It
// is the only statement that sets a job back to pending
// (TestOnlyReleaseJobToPendingTxSetsAJobBackToPending), so every requeue
// passes the owner's quiet switch here.
//
// While quiet is on or its drain is pending (TUR-028a), an unattended job is
// not released: its run is cancelled owner_quiet in the caller's transaction,
// with the execution release the requeue would have written, and the helper
// returns a *quietCancellation carrying what the cancellation committed. Its
// caller skips its requeue lifecycle step, commits, and reports a run that was
// not requeued. Attended work is released as ever.
//
// jobID and attemptID are optional guards. Retry after an anonymous worker
// rejection knows neither and requeues whatever in-progress job the run has;
// assignment reconciliation knows both and must not requeue a job a newer
// attempt already owns.
func releaseJobToPendingTx(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	jobID string,
	attemptID string,
	incrementAttempt bool,
) error {
	// A caller that supplied a job or attempt guard is reconciling a specific
	// assignment, so a row that no longer matches means a newer attempt owns
	// the run — that is a fence, not a missing job.
	noMatch := errors.New("in-progress job not found for retry requeue")
	if jobID != "" || attemptID != "" {
		noMatch = ErrAssignmentFenced
	}
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return err
	}
	guardArgs := []any{runID, jobID, jobID, attemptID, attemptID}
	if fenced {
		var unattended bool
		err := tx.QueryRowContext(ctx, `SELECT unattended FROM jobs WHERE `+inProgressJobGuard, guardArgs...).Scan(&unattended)
		if errors.Is(err, sql.ErrNoRows) {
			return noMatch
		}
		if err != nil {
			return err
		}
		if unattended {
			cancelled, err := cancelRunTx(ctx, tx, CancelRunInput{
				RunID: runID, Cancellation: runoutcome.OwnerQuietCancellation(),
				resolveVersionInTx: true, releaseExecution: true,
			})
			if err != nil {
				return err
			}
			return &quietCancellation{result: cancelled}
		}
	}
	attemptIncrement := 0
	if incrementAttempt {
		attemptIncrement = 1
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'pending',
			lease_owner = NULL,
			lease_expires_at = NULL,
			lease_expires_at_ns = NULL,
			picked_up_at = NULL,
			assignment_attempt_id = NULL,
			attempt = attempt + ?
		WHERE `+inProgressJobGuard, append([]any{attemptIncrement}, guardArgs...)...)
	if err != nil {
		return err
	}
	return expectOneRowErr(result, noMatch)
}

// inProgressJobGuard selects the job releaseJobToPendingTx acts on: the
// run's in-progress job, narrowed by its optional job and attempt guards. The
// quiet check and the release share it, so the job whose flag decides between
// them is the one the release would move. Its arguments are the run, then the
// job and the attempt, each twice.
const inProgressJobGuard = `run_id = ?
			AND status = 'in_progress'
			AND (? = '' OR id = ?)
			AND (? = '' OR COALESCE(assignment_attempt_id, '') = ?)`

// quietCancellation is what releaseJobToPendingTx returns in place of a
// release while the owner's quiet switch is on or draining: the run was
// cancelled owner_quiet, its execution released, inside the caller's
// transaction, which the caller commits.
type quietCancellation struct {
	result RunTransitionResult
}

func (*quietCancellation) Error() string {
	return "unattended run cancelled by the owner's quiet switch instead of being requeued"
}

// asQuietCancellation reports whether err is releaseJobToPendingTx's quiet
// cancellation, and returns it.
func asQuietCancellation(err error) (*quietCancellation, bool) {
	var quiet *quietCancellation
	return quiet, errors.As(err, &quiet)
}

// requeueRunLifecycleTx commits the lifecycle half of an uncertain requeue:
// fence first if the run still claims to be owned, then requeue. It returns the
// state the requeue committed, so a projection appended after it in this
// transaction can name the version the run actually holds rather than reading
// it again.
func requeueRunLifecycleTx(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	identity runTransitionIdentity,
	fenceExecutionState string,
) (RunState, []Event, error) {
	var events []Event
	fenced, err := applyRunTransitionTx(ctx, tx,
		fenceOwnershipTransitionInTx(runID, identity, fenceExecutionState), nil)
	if err != nil {
		return RunState{}, nil, err
	}
	events = append(events, fenced.Events...)
	requeued, err := applyRunTransitionTx(ctx, tx,
		requeueRecoveringTransitionInTx(runID, identity), nil)
	if err != nil {
		return RunState{}, nil, err
	}
	return requeued.State, append(events, requeued.Events...), nil
}

// requeueUnsentRunLifecycleTx commits the lifecycle half of a requeue whose
// assignment command provably never reached a worker.
//
// It is a separate helper from the uncertain one above because the two are
// answering different questions, not sharing a mechanism. Its callers have
// already proven — by the execution state, the job, and the attempt they
// guarded on — that no executor exists, so the run goes straight back to the
// queue in one transition. Publishing recovering here would announce a phase
// the run was never in, and the second version would make a client reconcile
// through a state that never happened.
func requeueUnsentRunLifecycleTx(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	identity runTransitionIdentity,
) (RunState, []Event, error) {
	released, err := applyRunTransitionTx(ctx, tx, releaseRunningTransitionInTx(runID, identity), nil)
	if err != nil {
		return RunState{}, nil, err
	}
	return released.State, released.Events, nil
}

func (r *Repository) EnqueueUserMessage(ctx context.Context, input EnqueueUserMessageInput) (EnqueueUserMessageResult, error) {
	if input.Unattended {
		return EnqueueUserMessageResult{}, errUnattendedSend
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	input = normalizeEnqueueUserMessageInput(input)
	if err := requireChatSessionTx(ctx, tx, input.SessionID); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	fingerprint := ""
	if input.IdempotencyKey != "" {
		fingerprint, err = enqueueRequestFingerprint(input)
		if err != nil {
			return EnqueueUserMessageResult{}, err
		}
		record, found, err := findSendMessageIdempotencyTx(ctx, tx, input.IdempotencyKey)
		if err != nil {
			return EnqueueUserMessageResult{}, err
		}
		if found {
			if record.RequestFingerprint != fingerprint {
				return EnqueueUserMessageResult{}, ErrIdempotencyConflict
			}
			if err := tx.Commit(); err != nil {
				return EnqueueUserMessageResult{}, err
			}
			return record.result(), nil
		}
	}
	result, err := r.enqueueUserMessageTx(ctx, tx, input)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if input.IdempotencyKey != "" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO send_message_idempotency (
				idempotency_key, session_id, request_fingerprint, user_message_id,
				assistant_message_id, run_id, job_id, trace_id, queued_event_sequence,
				created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			input.IdempotencyKey,
			input.SessionID,
			fingerprint,
			result.UserMessageID,
			result.AssistantMessageID,
			result.RunID,
			result.JobID,
			result.TraceID,
			result.QueuedEvent.Sequence,
			result.QueuedEvent.CreatedAt,
		); err != nil {
			return EnqueueUserMessageResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	return result, nil
}

type resolvedEnqueueRoute struct {
	requirements       RoutingRequirements
	routedAgent        ExternalAgent
	externalTarget     *ExternalAgentTarget
	routedHarness      AgentHarness
	agentHarnessTarget *AgentHarnessTarget
	externalAgentName  sql.NullString
	externalAgentHost  sql.NullString
}

// EnqueueRoutingRequirements is the route a message asks for before any
// external-agent routing of its conversation is applied: the route the
// enqueue validates, so a caller that checks it first asks the same question.
func EnqueueRoutingRequirements(input EnqueueUserMessageInput) RoutingRequirements {
	model := input.Model
	if input.ExecutionModel != "" {
		model = input.ExecutionModel
	}
	return RoutingRequirements{
		AgentID:                        input.AgentID,
		ModelProvider:                  input.ModelProvider,
		LocalEngineID:                  input.LocalEngineID,
		Model:                          model,
		RequestedTools:                 append([]string(nil), input.RequestedTools...),
		SelectedTools:                  append([]string(nil), input.SelectedTools...),
		RequiredContextTokens:          input.RequiredContextTokens,
		RequiredMaxOutputTokens:        input.RequiredMaxOutputTokens,
		RequiredModalities:             append([]string(nil), input.RequiredModalities...),
		ReasoningEffort:                input.ReasoningEffort,
		MinimumWorkerMaxConcurrentRuns: input.MinimumWorkerMaxConcurrentRuns,
		// Read from the raw input rather than the normalized decision, which
		// is built later: routing has to be validated against the destination
		// this message actually has, and a caller that supplied a decision is
		// asking for a worker that can validate one whatever shape it takes.
		RemoteEgressDecision: input.EgressDecision != nil,
	}
}

func resolveEnqueueRouteTx(ctx context.Context, tx *sql.Tx, input EnqueueUserMessageInput) (resolvedEnqueueRoute, error) {
	resolved := resolvedEnqueueRoute{requirements: EnqueueRoutingRequirements(input)}
	routedHarness, harnessRouted, err := sessionAgentHarnessTx(ctx, tx, input.SessionID)
	if err != nil {
		return resolvedEnqueueRoute{}, err
	}
	if harnessRouted {
		if !routedHarness.Enabled {
			return resolvedEnqueueRoute{}, ErrAgentHarnessDisabled
		}
		harnessModel := strings.TrimSpace(routedHarness.ModelOverride)
		if harnessModel == "" {
			harnessModel = backendegress.HarnessDefaultModelLabel
		}
		remoteHost := ""
		if routedHarness.Transport == backendegress.HarnessTransportHTTPACP && input.ResolveHarnessRemoteEndpointHost != nil {
			remoteHost = strings.TrimSpace(input.ResolveHarnessRemoteEndpointHost(
				routedHarness.ProfileID, routedHarness.Vendor, routedHarness.Transport,
			))
		}
		endpointHost := backendegress.AgentHarnessEndpointHostForTransport(
			routedHarness.Vendor, routedHarness.ProfileID, routedHarness.Transport, remoteHost,
		)
		target := &AgentHarnessTarget{
			HarnessID:              routedHarness.HarnessID,
			DisplayName:            routedHarness.DisplayName,
			Vendor:                 routedHarness.Vendor,
			Transport:              routedHarness.Transport,
			ProfileID:              routedHarness.ProfileID,
			ModelOverride:          routedHarness.ModelOverride,
			GovernanceMode:         routedHarness.GovernanceMode,
			TuringMCPBridgeEnabled: routedHarness.TuringMCPBridgeEnabled,
			EphemeralSessionMode:   routedHarness.EphemeralSessionMode,
			RemoteEndpointHost:     remoteHost,
		}
		resolved.requirements.ModelProvider = "openai_compatible"
		resolved.requirements.LocalEngineID = ""
		resolved.requirements.Model = harnessModel
		resolved.requirements.RemoteEgressDecision = true
		target.ApplyToRouting(&resolved.requirements)
		resolved.routedHarness = routedHarness
		resolved.agentHarnessTarget = target
		resolved.externalAgentName = sql.NullString{String: routedHarness.DisplayName, Valid: true}
		resolved.externalAgentHost = sql.NullString{String: endpointHost, Valid: true}
		return resolved, nil
	}
	routedAgent, routed, err := sessionExternalAgentTx(ctx, tx, input.SessionID)
	if err != nil {
		return resolvedEnqueueRoute{}, err
	}
	if !routed {
		if resolved.requirements.ModelProvider == backendegress.LocalProvider && resolved.requirements.LocalEngineID == "" {
			sessionEngine, err := sessionLocalEngineTx(ctx, tx, input.SessionID)
			if err != nil {
				return resolvedEnqueueRoute{}, err
			}
			if sessionEngine != "" {
				resolved.requirements.LocalEngineID = sessionEngine
				if input.RequestedModel == "" && input.ResolveLocalModel != nil {
					if engineModel := strings.TrimSpace(input.ResolveLocalModel(sessionEngine, resolved.requirements.Model)); engineModel != "" {
						resolved.requirements.Model = engineModel
					}
				}
			}
		}
		return resolved, nil
	}
	effCaps := EffectiveExternalAgentCapabilities(routedAgent)
	resolved.requirements.ModelProvider = "openai_compatible"
	resolved.requirements.LocalEngineID = ""
	resolved.requirements.Model = routedAgent.Model
	resolved.requirements.ExternalAgent = true
	resolved.requirements.ExternalAgentCredentialRef = routedAgent.CredentialRef
	resolved.requirements.ExternalAgentSupportsVision = routedAgent.SupportsVision
	resolved.requirements.ExternalAgentCapabilities = effCaps.Clone()
	resolved.routedAgent = routedAgent
	canonicalEndpoint, err := backendegress.ParseKeyedEndpoint(routedAgent.BaseURL)
	if err != nil {
		return resolvedEnqueueRoute{}, ErrExternalAgentBaseURLInsecure
	}
	resolved.externalTarget = &ExternalAgentTarget{
		AgentID:             routedAgent.AgentID,
		DisplayName:         routedAgent.DisplayName,
		BaseURL:             canonicalEndpoint.Canonical,
		CredentialRef:       routedAgent.CredentialRef,
		Provider:            routedAgent.Provider,
		WireProtocol:        routedAgent.WireProtocol,
		ContextWindowTokens: routedAgent.ContextWindowTokens,
		MaxOutputTokens:     routedAgent.MaxOutputTokens,
		SupportsVision:      routedAgent.SupportsVision,
		Capabilities:        effCaps.Clone(),
	}
	resolved.externalAgentName = sql.NullString{String: routedAgent.DisplayName, Valid: true}
	resolved.externalAgentHost = sql.NullString{String: canonicalEndpoint.Host, Valid: true}
	return resolved, nil
}

// enqueueUserMessageTx is the whole of "a message arrives and a run is
// queued", minus the transaction around it. It is separate so the scheduler
// can claim a due automation and queue its run in ONE transaction: a crash
// between advancing the schedule and creating the run would otherwise either
// lose a run or fire the same one twice.
func (r *Repository) enqueueUserMessageTx(ctx context.Context, tx *sql.Tx, input EnqueueUserMessageInput) (EnqueueUserMessageResult, error) {
	input = normalizeEnqueueUserMessageInput(input)
	if err := requireChatSessionTx(ctx, tx, input.SessionID); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	// PRO-001: a session currently attached to a GitHub watch thread keeps
	// sticky confinement limits until the owner explicitly detaches it ("Treat
	// as normal conversation"): local route only, no recall, withheld persona
	// & profile, empty skills, no team roster, and enforced selected tools.
	attachedWatchThread, err := isWatchThreadSessionTx(ctx, tx, input.SessionID)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if attachedWatchThread {
		if input.EgressDecision != nil {
			return EnqueueUserMessageResult{}, ErrWatchThreadLocalOnly
		}
		disableAll := watchThreadMemoryControl()
		input.MemoryControl = &disableAll
		input.EnforceAllowedSkills = true
		input.AllowedSkillFolders = nil
		input.TeamRoster = nil
		input.TeamContinuation = TeamContinuation{}
		if !input.watchInternalTools {
			input.EnforceSelectedTools = true
			input.SelectedTools = nil
			input.RequestedTools = nil
		}
	}
	// Resolve the effective destination before writing anything. A conversation
	// routed to an external agent overrides request provider/model fields, and
	// routing validation must evaluate that same frozen destination.
	resolvedRoute, err := resolveEnqueueRouteTx(ctx, tx, input)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if attachedWatchThread && (resolvedRoute.requirements.ModelProvider != backendegress.LocalProvider || resolvedRoute.requirements.ExternalAgent || resolvedRoute.requirements.AgentHarness) {
		return EnqueueUserMessageResult{}, ErrWatchThreadLocalOnly
	}
	// Resolve staged attachments before routing validation so image attachments
	// on a non-vision model or external agent are refused BEFORE enqueue.
	stagedAttachments, err := resolveStagedAttachmentsTx(ctx, tx, input.SessionID, input.AttachmentIDs, time.Now().UTC())
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if resolvedRoute.requirements.AgentHarness && len(stagedAttachments) > 0 {
		return EnqueueUserMessageResult{}, ErrAgentHarnessAttachmentsUnsupported
	}
	var attachmentSnapshots []AttachmentSnapshot
	if len(stagedAttachments) > 0 {
		attachmentSnapshots = make([]AttachmentSnapshot, len(stagedAttachments))
		for i, att := range stagedAttachments {
			attachmentSnapshots[i] = att.Snapshot()
		}
		resolvedRoute.requirements.RequiresAttachments = true
		if AttachmentSnapshotsHaveImages(attachmentSnapshots) {
			resolvedRoute.requirements.RequiresVision = true
		}
	}
	// A conversation that has delegated replays its specialists' results in
	// every later turn, and an older worker would replay them as system text,
	// so every later turn needs a team-protocol worker, roster or not.
	delegated, err := sessionHasDelegationsTx(ctx, tx, input.SessionID)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if delegated {
		resolvedRoute.requirements.MinimumTeamProtocolVersion = 1
	}
	globalMemorySettings, err := memorySettingsTx(ctx, tx)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	sessionMemorySettings, err := sessionMemorySettingsTx(ctx, tx, input.SessionID)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	memoryPolicy := ResolveEffectiveMemoryPolicy(globalMemorySettings, sessionMemorySettings.Control, input.MemoryControl)
	if input.AgentProfile != nil {
		// Specialists never receive persona, profile, or automatic recall, and
		// always require a team-protocol v1 worker enforcing SelectedTools.
		memoryPolicy.Persona = false
		memoryPolicy.Profile = false
		memoryPolicy.Recall = false
		input.EnforceSelectedTools = true
		var granted bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM agent_profile_settings
				WHERE profile_id = ? AND enabled = 1 AND granted_revision = ?)`,
			input.AgentProfile.ProfileID, input.AgentProfile.Revision).Scan(&granted); err != nil {
			return EnqueueUserMessageResult{}, err
		}
		if !granted {
			return EnqueueUserMessageResult{}, ErrDelegationProfileChanged
		}
		if collision, err := teamNameCollision(ctx, tx); err != nil {
			return EnqueueUserMessageResult{}, err
		} else if collision != "" {
			return EnqueueUserMessageResult{}, fmt.Errorf("%w: %s", ErrTeamNameCollision, collision)
		}
	}
	if !memoryPolicy.Recall || input.EnforceSelectedTools || input.AgentProfile != nil {
		// Only a protocol-v1 worker honors skip_automatic_recall,
		// enforce_selected_tools, and agent_profile.
		resolvedRoute.requirements.MinimumTeamProtocolVersion = 1
	}
	// A roster or deferred MCP support binds the job to a team-protocol worker:
	// an older one would run the parent without framing join replays safely, so
	// enqueue checks the route the claim will enforce.
	teamRoster := teamRosterForRoute(input, resolvedRoute.requirements, memoryPolicy)
	deferredMCPAllowed := input.DeferredMCPAllowed &&
		!input.Unattended &&
		resolvedRoute.requirements.ModelProvider == backendegress.LocalProvider &&
		!resolvedRoute.requirements.ExternalAgent
	if len(teamRoster) > 0 || deferredMCPAllowed {
		resolvedRoute.requirements.MinimumTeamProtocolVersion = 1
	}
	if input.ValidateRouting != nil {
		err := input.ValidateRouting(ctx, resolvedRoute.requirements)
		if err != nil && (len(teamRoster) > 0 || deferredMCPAllowed) && !delegated && memoryPolicy.Recall && !input.EnforceSelectedTools && input.AgentProfile == nil {
			// Both the team and deferred MCP continuations are optional. If the
			// last protocol-v1 worker left after the pre-check, the turn runs
			// as it would have without them rather than being refused.
			plain := resolvedRoute.requirements
			plain.MinimumTeamProtocolVersion = 0
			if err = input.ValidateRouting(ctx, plain); err == nil {
				teamRoster, deferredMCPAllowed, resolvedRoute.requirements = nil, false, plain
			}
		}
		if err != nil {
			return EnqueueUserMessageResult{}, err
		}
	}
	modelProvider, model := resolvedRoute.requirements.ModelProvider, resolvedRoute.requirements.Model
	egressDecision, err := normalizePendingEgressDecision(input.EgressDecision)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if modelProvider == "openai_compatible" && egressDecision == nil {
		return EnqueueUserMessageResult{}, ErrRemoteEgressConsentRequired
	}
	if modelProvider != "openai_compatible" && egressDecision != nil &&
		len(egressDecision.RemoteMCPServers) == 0 && len(egressDecision.IntegrationEndpoints) == 0 &&
		len(egressDecision.WebDestinations) == 0 && len(egressDecision.WebhookEndpoints) == 0 &&
		len(egressDecision.A2APeers) == 0 {
		return EnqueueUserMessageResult{}, ErrLocalEgressDecisionForbidden
	}
	if egressDecision != nil &&
		(egressDecision.Provider != modelProvider || egressDecision.Model != model) {
		return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
	}
	if egressDecision != nil {
		if resolvedRoute.requirements.AgentHarness {
			wantHost := backendegress.AgentHarnessEndpointHostForTransport(
				resolvedRoute.routedHarness.Vendor,
				resolvedRoute.routedHarness.ProfileID,
				resolvedRoute.routedHarness.Transport,
				resolvedRoute.requirements.AgentHarnessRemoteEndpointHost,
			)
			if egressDecision.AgentHarnessID != resolvedRoute.routedHarness.HarnessID ||
				egressDecision.AgentHarnessVendor != resolvedRoute.routedHarness.Vendor ||
				egressDecision.AgentHarnessTransport != resolvedRoute.routedHarness.Transport ||
				egressDecision.AgentHarnessProfileID != resolvedRoute.routedHarness.ProfileID ||
				egressDecision.AgentHarnessGovernanceMode != resolvedRoute.routedHarness.GovernanceMode ||
				egressDecision.AgentHarnessMCPBridgeEnabled != resolvedRoute.routedHarness.TuringMCPBridgeEnabled ||
				egressDecision.AgentHarnessEphemeralSession != resolvedRoute.routedHarness.EphemeralSessionMode ||
				egressDecision.ExternalAgentID != "" ||
				egressDecision.ExternalCredentialRefHash != "" ||
				egressDecision.Endpoint != "" ||
				egressDecision.EndpointHost != wantHost {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if resolvedRoute.routedHarness.TuringMCPBridgeEnabled ||
				resolvedRoute.routedHarness.GovernanceMode == backendegress.HarnessGovernanceHarnessManagedDisclosed {
				if !slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_SCHEMAS") ||
					!slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
					!slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
					return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
				}
			}
			if egressDecision.RecallApplicable != memoryPolicy.ExternalRecall {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
		} else if resolvedRoute.requirements.ExternalAgent {
			if egressDecision.AgentHarnessID != "" ||
				egressDecision.ExternalAgentID != resolvedRoute.routedAgent.AgentID ||
				egressDecision.ExternalCredentialRefHash != backendegress.HashCredentialReference(resolvedRoute.routedAgent.CredentialRef) ||
				egressDecision.Endpoint != resolvedRoute.externalTarget.BaseURL {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if egressDecision.RecallApplicable != memoryPolicy.ExternalRecall {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
		} else {
			if egressDecision.AgentHarnessID != "" ||
				egressDecision.ExternalAgentID != "" ||
				egressDecision.ExternalCredentialRefHash != "" {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if egressDecision.RecallApplicable && (modelProvider != "openai_compatible" || !memoryPolicy.Recall) {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
		}
		if modelProvider == "openai_compatible" {
			actualAttFP, fpErr := AttachmentSnapshotsFingerprint(attachmentSnapshots)
			if fpErr != nil {
				return EnqueueUserMessageResult{}, fpErr
			}
			imgCount, audCount, fileCount := AttachmentSnapshotsCounts(attachmentSnapshots)
			if egressDecision.AttachmentSnapshotFingerprint != actualAttFP ||
				egressDecision.ImageAttachmentCount != imgCount ||
				egressDecision.AudioAttachmentCount != audCount ||
				egressDecision.FileAttachmentCount != fileCount {
				return EnqueueUserMessageResult{}, ErrEgressAttachmentSnapshotChanged
			}
			if len(attachmentSnapshots) > 0 && !slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_ATTACHMENTS") {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if imgCount > 0 && !slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_IMAGES") {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if audCount > 0 && !slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_AUDIO") {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
			if fileCount > 0 && !slices.Contains(egressDecision.DataCategories, "EGRESS_DATA_CATEGORY_FILES") {
				return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
			}
		} else if egressDecision.AttachmentSnapshotFingerprint != "" ||
			egressDecision.ImageAttachmentCount != 0 ||
			egressDecision.AudioAttachmentCount != 0 ||
			egressDecision.FileAttachmentCount != 0 {
			return EnqueueUserMessageResult{}, ErrEgressDecisionInvalid
		}
	}

	created := time.Now().UTC()
	userMessageID := ids.New("msg")
	assistantMessageID := ids.New("msg")
	runID := ids.New("run")
	jobID := ids.New("job")
	traceID := ids.New("trace")
	next, created, err := nextMessageSlotTx(ctx, tx, input.SessionID, created)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	createdAt := FormatTimestamp(created)
	assistantCreatedAt := FormatTimestamp(created.Add(time.Nanosecond))
	// Never derive the session title from an attachment's transcript or
	// filename: deleting or expiring an attachment must leave zero trace of
	// its derived text or filename in session metadata.
	titleSource := input.Content
	if strings.TrimSpace(titleSource) == "" && len(attachmentSnapshots) > 0 {
		titleSource = "Attachment"
	}
	derivedTitle := DeriveSessionTitle(titleSource)
	if _, err := tx.ExecContext(ctx, `INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at) VALUES (?, ?, 'user', ?, ?, ?, ?)`, userMessageID, input.SessionID, input.Content, input.ContentType, next, createdAt); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if len(stagedAttachments) > 0 {
		if err := bindStagedAttachmentsTx(ctx, tx, input.SessionID, userMessageID, stagedAttachments); err != nil {
			return EnqueueUserMessageResult{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at) VALUES (?, ?, ?, 'assistant', '', ?, ?, ?)`, assistantMessageID, input.SessionID, runID, input.ContentType, next+1, assistantCreatedAt); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	// Recorded on the run itself, not left to be derived later from
	// session_external_agent. That table says where the conversation points
	// NOW; re-pointing or deleting an agent afterwards would silently rewrite
	// the history of where earlier messages were actually sent, and "what left
	// this machine" is exactly the record that must not be rewritable.
	//
	// The host rather than the base URL: a URL can carry a path, a query, and
	// from a careless paste a credential. Only the recipient is worth keeping.
	//
	// queued_since_ns opens the run's first queued interval here, from the same
	// instant the row is created by. Starting it anywhere later would give a
	// run that is never dispatched a queue age that begins whenever something
	// happened to notice it.
	createdAtNanos, err := persisttime.ParseCanonical(createdAt)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	triggerOrigin := strings.TrimSpace(input.TriggerOrigin)
	if triggerOrigin == "" {
		if input.Unattended {
			triggerOrigin = RunTriggerOriginAutomation
		} else {
			triggerOrigin = RunTriggerOriginChat
		}
	}
	storedTriggerOrigin := triggerOrigin
	if storedTriggerOrigin == RunTriggerOriginChannel {
		// Preserve migration 0045's CHECK constraint on agent_runs.trigger_origin
		// while fencing channel turns out of 'chat' at the SQL layer; the exact
		// 'channel' origin is persisted in jobs.payload_json below.
		storedTriggerOrigin = RunTriggerOriginExternalMCP
	}
	var frozenCapabilities *ProviderCapabilityRecord
	if resolvedRoute.requirements.ExternalAgent && resolvedRoute.requirements.ExternalAgentCapabilities != nil {
		frozenCapabilities = resolvedRoute.requirements.ExternalAgentCapabilities.Clone()
	} else if input.ResolveCapabilities != nil {
		frozenCapabilities = input.ResolveCapabilities(resolvedRoute.requirements).Clone()
	}
	frozenCapabilitiesJSON, err := marshalProviderCapabilitiesJSON(frozenCapabilities)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, model_provider, model_name, external_agent_name, external_agent_host, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256, queued_since_ns, trigger_origin, frozen_capabilities_json) VALUES (?, ?, ?, ?, ?, ?, 'queued', ?, ?, ?, ?, ?, 1, ?, 'none', ?, ?, ?, ?)`, runID, input.SessionID, userMessageID, assistantMessageID, input.AgentID, traceID, modelProvider, model, resolvedRoute.externalAgentName, resolvedRoute.externalAgentHost, createdAt, createdAt, emptyAssistantContentSHA256, createdAtNanos.UnixNano(), storedTriggerOrigin, frozenCapabilitiesJSON); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	// Enqueue is the only writer that creates the circular run/message link, so
	// it is the only place that can prove both directions agree. The rows are
	// read back and validated here — after both exist and before the job and
	// the queued event depend on them — rather than trusted because this
	// function wrote them: a half-written link would otherwise become the
	// history every later reader joins on.
	queuedRow, err := readRunRow(ctx, tx, runID)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if err := validateRunCorrelationLink(queuedRow.link()); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	var storedEgressDecision *RunEgressDecision
	if egressDecision != nil {
		decision, insertErr := insertRunEgressDecisionTx(ctx, tx, runID, egressDecision)
		if insertErr != nil {
			return EnqueueUserMessageResult{}, insertErr
		}
		storedEgressDecision = &decision
	}
	// Name the conversation after the first thing said in it, and mark the
	// session as touched so the client's most-recent-first list actually
	// reflects activity rather than creation order.
	//
	// The untitled check lives in the statement rather than in a read followed
	// by a write. SetMaxOpenConns(1) serialises writers today, so a read-modify
	// -write would also be correct — but it would be correct only because of a
	// pool setting made elsewhere for another reason. This form does not care.
	if _, err := tx.ExecContext(ctx, `
		UPDATE sessions
		SET title = CASE
				WHEN title_origin = 'unset' AND ? <> ''
					THEN ?
				ELSE title
			END,
			title_origin = CASE
				WHEN title_origin = 'unset' AND ? <> ''
					THEN 'derived'
				ELSE title_origin
			END,
			updated_at = ?
		WHERE id = ?
	`, derivedTitle, derivedTitle, derivedTitle, createdAt, input.SessionID); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	var sessionTitle, sessionStatus string
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(title, ''), status FROM sessions WHERE id = ?`,
		input.SessionID,
	).Scan(&sessionTitle, &sessionStatus); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	sessionUpdatedPayload, err := json.Marshal(map[string]string{
		"title":     sessionTitle,
		"status":    sessionStatus,
		"updatedAt": createdAt,
	})
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	sessionUpdatedEvent, err := appendSessionEventTx(ctx, tx, input.SessionID, traceID, "session.updated", string(sessionUpdatedPayload), createdAt)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	// Frozen into the payload rather than read when the job is claimed: a skill
	// edited, disabled, or re-granted while the job waits must not change the
	// metadata and content this run was offered. It is the same reason userText
	// is stored here.
	var skillSnapshots []SkillSnapshot
	if input.AgentProfile != nil {
		if len(input.SkillPatterns) > 0 {
			allSkills, skillErr := r.enabledSkillSnapshotsReadOnlyTx(ctx, tx)
			if skillErr != nil {
				return EnqueueUserMessageResult{}, skillErr
			}
			for _, snap := range allSkills {
				if !snap.Withheld && teamfiles.MatchAny(input.SkillPatterns, snap.SkillID) {
					skillSnapshots = append(skillSnapshots, snap)
				}
			}
		}
		if skillSnapshots == nil {
			skillSnapshots = []SkillSnapshot{}
		}
	} else {
		var skillErr error
		skillSnapshots, skillErr = r.enabledSkillSnapshotsTx(ctx, tx)
		if skillErr != nil {
			return EnqueueUserMessageResult{}, skillErr
		}
	}
	if input.EnforceAllowedSkills {
		allowedSet := make(map[string]struct{}, len(input.AllowedSkillFolders))
		for _, folder := range input.AllowedSkillFolders {
			if trimmed := strings.TrimSpace(folder); trimmed != "" {
				allowedSet[trimmed] = struct{}{}
			}
		}
		filteredSkills := make([]SkillSnapshot, 0, len(allowedSet))
		for _, snap := range skillSnapshots {
			if _, ok := allowedSet[snap.SkillID]; ok {
				filteredSkills = append(filteredSkills, snap)
			}
		}
		skillSnapshots = filteredSkills
	}
	if egressDecision != nil {
		actualSkillFingerprint, fingerprintErr := skillSnapshotFingerprint(skillSnapshots)
		if fingerprintErr != nil {
			return EnqueueUserMessageResult{}, fingerprintErr
		}
		if actualSkillFingerprint != egressDecision.SkillSnapshotFingerprint {
			return EnqueueUserMessageResult{}, ErrEgressSkillSnapshotChanged
		}
	}
	// The pinned documents are read here, inside the transaction that accepts
	// the message, and the same read serves two purposes: it is the snapshot
	// frozen onto the job, and it is what the frozen decision is re-checked
	// against. Reading them twice would leave a window where the run carries
	// one persona and consented to another.
	//
	// Exactly two files are opened. Anything wider — a scan, an index refresh —
	// would hold this write transaction open for as long as the user's vault is
	// large, on the path a person is waiting on.
	selectedTools := egressDecisionSelectedTools(egressDecision, input.SelectedTools)
	if input.EnforceSelectedTools && selectedTools == nil {
		selectedTools = []string{}
	}
	remoteModel := modelProvider == "openai_compatible" || resolvedRoute.requirements.ExternalAgent || resolvedRoute.requirements.AgentHarness
	remoteDestination := ""
	if egressDecision != nil && egressDecision.EndpointHost != "" {
		remoteDestination = egressDecision.EndpointHost
	} else if resolvedRoute.externalAgentHost.Valid {
		remoteDestination = resolvedRoute.externalAgentHost.String
	}
	memDestKind := ""
	memDest := ""
	if input.MemoryDestination != nil && input.MemoryDestination.DestinationKind != "" && input.MemoryDestination.DestinationKind != backendegress.DestinationLocal {
		memDestKind = input.MemoryDestination.DestinationKind
		memDest = strings.TrimSpace(input.MemoryDestination.Destination)
		if memDestKind == backendegress.DestinationRemoteModel {
			memDest = strings.ToLower(memDest)
		}
	} else if remoteModel {
		memDestKind = backendegress.DestinationRemoteModel
		memDest = strings.ToLower(strings.TrimSpace(remoteDestination))
	}
	var memorySnapshot MemoryEgressSnapshot
	if input.AgentProfile == nil {
		memorySnapshot, err = r.egressMemorySnapshotForRunTx(ctx, tx, MemoryEgressOptions{
			Policy:          memoryPolicy,
			Remote:          remoteModel,
			DestinationKind: memDestKind,
			Destination:     memDest,
		})
		if err != nil {
			return EnqueueUserMessageResult{}, err
		}
		if err := recordPinnedMemoryTracesTx(
			ctx,
			tx,
			input.SessionID,
			runID,
			memDestKind,
			globalMemorySettings,
			sessionMemorySettings.Control,
			input.MemoryControl,
			memoryPolicy,
			memorySnapshot,
			createdAt,
		); err != nil {
			return EnqueueUserMessageResult{}, err
		}
	}
	memoryPreimage := memorySnapshot.Preimage(selectedTools)
	memoryFingerprint, err := backendegress.MemorySnapshotFingerprint(memoryPreimage)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if egressDecision != nil && memoryFingerprint != egressDecision.MemorySnapshotFingerprint {
		return EnqueueUserMessageResult{}, ErrEgressMemorySnapshotChanged
	}
	var remoteNoteOverrides *RemoteNoteOverrideSnapshot
	if remoteModel && egressDecision != nil {
		if egressDecision.RemoteNoteOverrideFingerprint != "" && backendegress.SelectedToolsIncludeMemory(selectedTools) {
			overrideIDs, ovErr := allowedRemoteNoteOverrideIDsTx(ctx, tx, remoteDestination)
			if ovErr != nil {
				return EnqueueUserMessageResult{}, ovErr
			}
			if backendegress.RemoteNoteOverrideFingerprint(overrideIDs) != egressDecision.RemoteNoteOverrideFingerprint {
				return EnqueueUserMessageResult{}, ErrEgressMemorySnapshotChanged
			}
			remoteNoteOverrides = &RemoteNoteOverrideSnapshot{
				Bound:   true,
				NoteIDs: overrideIDs,
			}
		} else if !backendegress.SelectedToolsIncludeMemory(selectedTools) {
			remoteNoteOverrides = &RemoteNoteOverrideSnapshot{
				Bound:   true,
				NoteIDs: []string{},
			}
		}
	}
	if memDestKind != "" && memDestKind != backendegress.DestinationLocal {
		for _, pinned := range []struct {
			kind string
			doc  MemoryPinnedDocument
		}{
			{MemorySensitivityTargetPersona, memorySnapshot.Persona},
			{MemorySensitivityTargetProfile, memorySnapshot.Profile},
		} {
			if !pinned.doc.Available || !pinned.doc.SensitivityOverride {
				continue
			}
			overridePayload, marshalErr := json.Marshal(map[string]any{
				"targetKind":      pinned.kind,
				"targetId":        pinned.doc.RelPath,
				"destinationKind": memDestKind,
				"destination":     memDest,
			})
			if marshalErr != nil {
				return EnqueueUserMessageResult{}, marshalErr
			}
			if _, auditErr := recordAuditForExistingRun(
				ctx, tx, runID, "system", "", "memory.sensitivity.override_used", pinned.doc.RelPath, string(overridePayload),
			); auditErr != nil {
				return EnqueueUserMessageResult{}, auditErr
			}
		}
	}
	jobUserText := input.Content
	if input.JobUserText != "" {
		jobUserText = input.JobUserText
	}
	payload := map[string]any{
		"userText":                       jobUserText,
		"sessionId":                      input.SessionID,
		"userMessageId":                  userMessageID,
		"assistantMessageId":             assistantMessageID,
		"traceId":                        traceID,
		"modelProvider":                  modelProvider,
		"model":                          model,
		"requestedTools":                 input.RequestedTools,
		"requiredContextTokens":          input.RequiredContextTokens,
		"minimumWorkerMaxConcurrentRuns": input.MinimumWorkerMaxConcurrentRuns,
		"skills":                         skillSnapshots,
		// Frozen for the same reason the skills are: re-pointing or deleting
		// the agent while this job waits must not redirect a message the user
		// already sent, and must not send it to a company they did not pick.
		"externalAgent":             resolvedRoute.externalTarget,
		"egressDecision":            storedEgressDecision,
		"selectedTools":             selectedTools,
		"pinnedPersona":             pinnedPersonaSnapshot(memoryPreimage),
		"pinnedProfile":             pinnedProfileSnapshot(memoryPreimage),
		"memorySnapshotFingerprint": memoryFingerprint,
	}
	if resolvedRoute.agentHarnessTarget != nil {
		payload["agentHarness"] = resolvedRoute.agentHarnessTarget
	}
	if resolvedRoute.requirements.LocalEngineID != "" {
		payload["localEngineId"] = resolvedRoute.requirements.LocalEngineID
	}
	if input.RequiredMaxOutputTokens > 0 {
		payload["requiredMaxOutputTokens"] = input.RequiredMaxOutputTokens
	}
	if len(input.RequiredModalities) > 0 {
		payload["requiredModalities"] = input.RequiredModalities
	}
	if input.ReasoningEffort != "" {
		payload["reasoningEffort"] = input.ReasoningEffort
	}
	if frozenCapabilities != nil {
		payload["frozenCapabilities"] = frozenCapabilities
	}
	if input.AgentProfile != nil {
		profileCopy := *input.AgentProfile
		payload["agentProfile"] = &profileCopy
		payload["enforceSelectedTools"] = true
		payload["skipAutomaticRecall"] = true
	} else if input.EnforceSelectedTools {
		payload["enforceSelectedTools"] = true
	}
	if triggerOrigin == RunTriggerOriginChannel {
		payload["triggerOrigin"] = triggerOrigin
	}
	if input.MemoryDestination != nil && input.MemoryDestination.DestinationKind != "" && input.MemoryDestination.DestinationKind != backendegress.DestinationLocal {
		payload["memoryDestination"] = RunMemoryDestination{
			DestinationKind: memDestKind,
			Destination:     memDest,
		}
	}
	if !memoryPolicy.IsAllEnabled() {
		payload["memoryPolicy"] = memoryPolicy
	}
	if !memoryPolicy.Recall || (resolvedRoute.requirements.AgentHarness && !memoryPolicy.ExternalRecall) {
		payload["skipAutomaticRecall"] = true
	}
	if (resolvedRoute.requirements.ExternalAgent || resolvedRoute.requirements.AgentHarness) && memoryPolicy.ExternalRecall {
		payload["allowExternalAgentRecall"] = true
	}
	if len(attachmentSnapshots) > 0 {
		payload["attachments"] = attachmentSnapshots
		payload["requiresAttachments"] = true
		if resolvedRoute.requirements.RequiresVision {
			payload["requiresVision"] = true
		}
	}
	if remoteNoteOverrides != nil {
		payload["remoteNoteOverrides"] = remoteNoteOverrides
	}
	// Absent rather than empty on every other run, so a job that is not
	// offered the team is byte-for-byte the job it always was.
	if minimum := resolvedRoute.requirements.MinimumTeamProtocolVersion; minimum > 0 {
		payload["minimumTeamProtocolVersion"] = minimum
	}
	if len(teamRoster) > 0 {
		payload["teamRoster"] = teamRoster
		payload["teamContinuation"] = frozenTeamContinuation(input.TeamContinuation, egressDecision != nil, selectedTools, resolvedRoute.requirements.LocalEngineID)
	} else if deferredMCPAllowed {
		payload["teamContinuation"] = frozenTeamContinuation(input.TeamContinuation, egressDecision != nil, selectedTools, resolvedRoute.requirements.LocalEngineID)
	}
	jobPayload, err := json.Marshal(payload)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at, created_at_ns, unattended) VALUES (?, ?, ?, 'pending', ?, ?, ?, ?)`, jobID, runID, input.AgentID, string(jobPayload), createdAt, created.UnixNano(), input.Unattended); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	queuedPayload, err := marshalRunStatePayload(map[string]any{
		"runId":   runID,
		"jobId":   jobID,
		"status":  "queued",
		"agentId": input.AgentID,
	}, queuedRow.state())
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	queuedEvent, err := appendRunEventTx(ctx, tx, input.SessionID, runID, traceID, "agent.run.queued", queuedPayload, createdAt)
	if err != nil {
		return EnqueueUserMessageResult{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE messages SET event_sequence = ? WHERE id IN (?, ?)`,
		queuedEvent.Sequence, userMessageID, assistantMessageID,
	); err != nil {
		return EnqueueUserMessageResult{}, err
	}
	// Written into the transcript, in the same transaction that accepts the
	// message, because a conversation that leaves this machine has to say so
	// where it happens rather than only in a settings screen the user is not
	// looking at. Ordered after the queued event so it lands inside the run
	// the sender is already streaming.
	//
	// Worded prospectively, and that is not a stylistic choice. Nothing has
	// left the machine at this point — the job is only queued — and several
	// designed paths mean it never will: a missing API key or an unwired
	// runtime fails the run with external_agent_unavailable, a debug tool
	// command is answered locally before a provider is ever chosen, and a
	// cancelled or unclaimed run never reaches a vendor at all. "Sent … left
	// your machine" would be a false statement in the transcript on every one
	// of those, which this project ranks as the worst kind of defect. The notice
	// below stays conditional on the run actually reaching the provider.
	var routingEvents []Event
	if storedEgressDecision != nil {
		skillNotice := ""
		if len(skillSnapshots) > 0 && slices.Contains(storedEgressDecision.DataCategories, "EGRESS_DATA_CATEGORY_SKILL_CONTENT") {
			visibleCount := min(len(skillSnapshots), maxEgressSkillNamesInNotice)
			names := make([]string, visibleCount)
			for index := range visibleCount {
				names[index] = backendegress.SanitizeSkillDisplayName(skillSnapshots[index].Name, skillSnapshots[index].SkillID)
			}
			skillNotice = ". Skills that may be sent: " + strings.Join(names, ", ")
			if remaining := len(skillSnapshots) - visibleCount; remaining > 0 {
				skillNotice += fmt.Sprintf(" (+%d more)", remaining)
			}
		}
		notice, err := recordEgressConsentTx(ctx, tx, input.SessionID, runID, traceID, *storedEgressDecision,
			"Sending to ", skillNotice, "Data leaves your machine if this run reaches a remote destination", createdAt)
		if err != nil {
			return EnqueueUserMessageResult{}, err
		}
		routingEvents = append(routingEvents, notice)
	}
	return EnqueueUserMessageResult{SessionID: input.SessionID, UserMessageID: userMessageID, AssistantMessageID: assistantMessageID, RunID: runID, JobID: jobID, TraceID: traceID, Status: "queued", SessionUpdatedEvent: sessionUpdatedEvent, QueuedEvent: queuedEvent, RoutingEvents: routingEvents}, nil
}

// recordEgressConsentTx tells a run's conversation where its data may go and
// which categories may leave — lead, the destinations, the categories, then
// detail and outcome — and writes the redacted egress.consent.recorded audit
// row. A send's decision and a delegated task's are recorded alike.
func recordEgressConsentTx(ctx context.Context, tx *sql.Tx, sessionID, runID, traceID string, decision RunEgressDecision,
	lead, detail, outcome, at string) (Event, error) {
	destinations := make([]string, 0, 1+len(decision.RemoteMCPServers)+len(decision.IntegrationEndpoints)+len(decision.WebDestinations)+len(decision.WebhookEndpoints)+len(decision.A2APeers))
	if decision.EndpointHost != "" {
		destinations = append(destinations, decision.EndpointHost)
	}
	for _, remoteMCP := range decision.RemoteMCPServers {
		if !slices.Contains(destinations, remoteMCP.EndpointHost) {
			destinations = append(destinations, remoteMCP.EndpointHost)
		}
	}
	for _, integration := range decision.IntegrationEndpoints {
		if !slices.Contains(destinations, integration.EndpointHost) {
			destinations = append(destinations, integration.EndpointHost)
		}
	}
	for _, web := range decision.WebDestinations {
		if !slices.Contains(destinations, web.EndpointHost) {
			destinations = append(destinations, web.EndpointHost)
		}
	}
	for _, webhook := range decision.WebhookEndpoints {
		if !slices.Contains(destinations, webhook.EndpointHost) {
			destinations = append(destinations, webhook.EndpointHost)
		}
	}
	for _, peer := range decision.A2APeers {
		if !slices.Contains(destinations, peer.EndpointHost) {
			destinations = append(destinations, peer.EndpointHost)
		}
	}
	destination := strings.Join(destinations, ", ")
	categories := make([]string, len(decision.DataCategories))
	for index, category := range decision.DataCategories {
		categories[index] = egressCategoryLabel(category)
	}
	notice, err := appendRunNoticeTx(ctx, tx, sessionID, runID, traceID,
		lead+destination+" — disclosed data categories: "+strings.Join(categories, ", ")+detail+". "+outcome,
		map[string]any{
			"provider":        decision.Provider,
			"endpoint":        destination,
			"model":           decision.Model,
			"dataCategories":  decision.DataCategories,
			"decisionVersion": decision.Version,
		}, at)
	if err != nil {
		return Event{}, err
	}
	if err := recordAuditTx(ctx, tx, runID, "client", "", "egress.consent.recorded", runID,
		auditPayload(map[string]any{
			"provider":         decision.Provider,
			"endpointHost":     destination,
			"dataCategories":   decision.DataCategories,
			"decisionVersion":  decision.Version,
			"consentGrantedAt": decision.ConsentGrantedAt,
		})); err != nil {
		return Event{}, err
	}
	return notice, nil
}

func egressCategoryLabel(category string) string {
	switch category {
	case "EGRESS_DATA_CATEGORY_CURRENT_MESSAGE":
		return "Current message"
	case "EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY":
		return "Conversation history"
	case "EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL":
		return "Cross-session recall"
	case "EGRESS_DATA_CATEGORY_MEMORY_PROFILE":
		return "Memory and profile"
	case "EGRESS_DATA_CATEGORY_SKILL_CONTENT":
		return "Enabled skill content"
	case "EGRESS_DATA_CATEGORY_TOOL_SCHEMAS":
		return "Tool schemas"
	case "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS":
		return "Tool arguments"
	case "EGRESS_DATA_CATEGORY_TOOL_RESULTS":
		return "Tool results"
	case "EGRESS_DATA_CATEGORY_ATTACHMENTS":
		return "Attachments"
	case "EGRESS_DATA_CATEGORY_IMAGES":
		return "Images"
	case "EGRESS_DATA_CATEGORY_AUDIO":
		return "Audio"
	case "EGRESS_DATA_CATEGORY_FILES":
		return "Files"
	default:
		return "Unknown data category"
	}
}

func normalizeEnqueueUserMessageInput(input EnqueueUserMessageInput) EnqueueUserMessageInput {
	if input.ContentType == "" {
		input.ContentType = "text"
	}
	input.LocalEngineID = strings.TrimSpace(input.LocalEngineID)
	input.RequestedLocalEngineID = strings.TrimSpace(input.RequestedLocalEngineID)
	input.RequestedTools = append([]string{}, input.RequestedTools...)
	sort.Strings(input.RequestedTools)
	input.RequestedTools = slices.Compact(input.RequestedTools)
	input.SelectedTools = append([]string{}, input.SelectedTools...)
	sort.Strings(input.SelectedTools)
	input.SelectedTools = slices.Compact(input.SelectedTools)
	input.AttachmentIDs = normalizeAttachmentIDs(input.AttachmentIDs)
	if len(input.RequiredModalities) > 0 {
		mods := make([]string, 0, len(input.RequiredModalities))
		for _, m := range input.RequiredModalities {
			cleaned := strings.TrimSpace(strings.ToLower(m))
			if cleaned != "" {
				mods = append(mods, cleaned)
			}
		}
		sort.Strings(mods)
		input.RequiredModalities = slices.Compact(mods)
	}
	input.ReasoningEffort = strings.TrimSpace(strings.ToLower(input.ReasoningEffort))
	input.EgressDecision = clonePendingEgressDecision(input.EgressDecision)
	return input
}

// claimProbeQuery is one probe of the claim. Both probes keep claim order,
// job creation then id, with LIMIT 1. The attended probe adds
// j.unattended = 0, which lets the planner walk the partial
// idx_jobs_attended_claim, so it visits attended pending jobs alone and a
// backlog of unattended ones costs it nothing; the other is the claim as it
// was before TUR-027, on idx_jobs_capability_claim. Priority is never a
// leading sort key, which would sort every pending job on each claim.
func claimProbeQuery(attendedOnly bool, routingFilter string) string {
	attended := ""
	if attendedOnly {
		attended = " AND j.unattended = 0"
	}
	return `
		SELECT
			j.id,
			j.run_id,
			r.session_id,
			r.user_message_id,
			COALESCE(r.assistant_message_id, ''),
			j.agent_id,
			r.trace_id,
			r.model_provider,
			r.model_name,
			j.payload_json,
			j.attempt,
			COALESCE(task.profile_id, ''),
			COALESCE(task.profile_revision, ''),
			COALESCE(r.continues_run_id, '')
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		LEFT JOIN delegations task ON task.child_run_id = r.id
		WHERE j.agent_id = ? AND j.status = 'pending'` + attended + ` AND r.status = 'queued'
			-- Turn order is anchored on the user message that initiated each
			-- run, because that is the one message every run is guaranteed to
			-- have. Anchoring on the assistant message instead would drop a run
			-- whose assistant link is missing or unusable out of this subquery
			-- entirely, so a run that is still active on paper would stop
			-- counting as a blocker and later work in the same conversation
			-- would be dispatched around it.
			AND NOT EXISTS (
				SELECT 1
				FROM agent_runs earlier
				JOIN messages earlier_user ON earlier_user.id = earlier.user_message_id
				JOIN messages candidate_user ON candidate_user.id = r.user_message_id
				WHERE earlier.session_id = r.session_id
					AND earlier_user.sequence < candidate_user.sequence
					AND (
						earlier.execution_active = 1
						OR
						earlier.status NOT IN ('completed', 'failed', 'cancelled')
						OR EXISTS (
							SELECT 1
							FROM jobs earlier_job
							WHERE earlier_job.run_id = earlier.id
								AND earlier_job.status NOT IN ('completed', 'failed', 'cancelled')
						)
					)
			)
			-- A delegated task waiting for the user's consent to tools that
			-- leave the machine is not run until they decide, one whose
			-- sandbox file handoff is still copying is held until ready, and
			-- one whose specialist no longer holds the grant it was created
			-- under is not run at all: a revocation batch withdraws it.
			AND (task.id IS NULL OR (task.egress_consent <> 'pending' AND task.handoff_state IN ('', 'ready') AND ` + delegationGrantHeldSQL("task") + `))` + routingFilter + `
		ORDER BY j.created_at_ns, j.id
		LIMIT 1
	`
}

// claimProbeTx runs one probe, which reads at most one row, and returns it if
// the worker's typed matcher accepts it. A refused row, like no row, leaves
// the probe with nothing claimable, and it returns a zero Job.
func claimProbeTx(ctx context.Context, tx *sql.Tx, query string, args []any, compatible func(RoutingRequirements) bool) (Job, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return Job{}, err
	}
	defer func() { _ = rows.Close() }()

	var job Job
	for rows.Next() {
		var candidate Job
		var payloadJSON string
		if err := rows.Scan(
			&candidate.JobID,
			&candidate.RunID,
			&candidate.SessionID,
			&candidate.UserMessageID,
			&candidate.AssistantMessageID,
			&candidate.AgentID,
			&candidate.TraceID,
			&candidate.ModelProvider,
			&candidate.Model,
			&payloadJSON,
			&candidate.Attempt,
			&candidate.DelegationProfileID,
			&candidate.DelegationProfileRevision,
			&candidate.ContinuesRunID,
		); err != nil {
			return Job{}, err
		}
		var payload queuedJobPayload
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return Job{}, err
		}
		candidate.UserText = payload.UserText
		candidate.LocalEngineID = payload.LocalEngineID
		candidate.RequestedTools = payload.RequestedTools
		candidate.RequiredContextTokens = payload.RequiredContextTokens
		candidate.RequiredMaxOutputTokens = payload.RequiredMaxOutputTokens
		candidate.RequiredModalities = payload.RequiredModalities
		candidate.ReasoningEffort = payload.ReasoningEffort
		candidate.FrozenCapabilities = payload.FrozenCapabilities.Clone()
		candidate.MinimumWorkerMaxConcurrentRuns = payload.MinimumWorkerMaxConcurrentRuns
		candidate.MinimumTeamProtocolVersion = payload.MinimumTeamProtocolVersion
		// Absent for jobs enqueued before skills existed, which decodes to nil —
		// the same as a conversation with none attached.
		candidate.Skills = payload.Skills
		// Absent for every job enqueued before routing existed, and for every
		// conversation that was never routed away. nil means the local assistant,
		// which is the only default that keeps the transcript on this machine.
		candidate.ExternalAgent = payload.ExternalAgent
		candidate.AgentHarness = payload.AgentHarness
		candidate.EgressDecision = payload.EgressDecision
		candidate.SelectedTools = payload.SelectedTools
		// Absent for every job enqueued before the vault existed. nil is the
		// honest answer there — that run was never offered a persona — and the
		// runtime treats it as nothing pinned rather than as an empty one.
		candidate.PinnedPersona = payload.PinnedPersona
		candidate.PinnedProfile = payload.PinnedProfile
		candidate.MemorySnapshotFingerprint = payload.MemorySnapshotFingerprint
		candidate.AgentProfile = payload.AgentProfile
		if candidate.DelegationProfileID == "" && candidate.ContinuesRunID == "" && candidate.AgentProfile != nil && candidate.AgentProfile.ProfileID != "" {
			candidate.DelegationProfileID = candidate.AgentProfile.ProfileID
			candidate.DelegationProfileRevision = candidate.AgentProfile.Revision
		}
		candidate.EnforceSelectedTools = payload.EnforceSelectedTools
		candidate.SkipAutomaticRecall = payload.SkipAutomaticRecall
		candidate.MemoryPolicy = payload.MemoryPolicy
		candidate.AllowExternalAgentRecall = payload.AllowExternalAgentRecall
		candidate.Attachments = payload.Attachments
		externalAgentCredentialRef := ""
		externalAgentSupportsVision := false
		var externalAgentCaps *ProviderCapabilityRecord
		if candidate.ExternalAgent != nil {
			externalAgentCredentialRef = candidate.ExternalAgent.CredentialRef
			externalAgentSupportsVision = candidate.ExternalAgent.SupportsVision
			externalAgentCaps = candidate.ExternalAgent.Capabilities.Clone()
		}
		requiresAttachments := payload.RequiresAttachments || len(payload.Attachments) > 0
		requiresVision := payload.RequiresVision || AttachmentSnapshotsHaveImages(payload.Attachments)
		candidateReqs := RoutingRequirements{
			AgentID:                        candidate.AgentID,
			ModelProvider:                  candidate.ModelProvider,
			LocalEngineID:                  candidate.LocalEngineID,
			Model:                          candidate.Model,
			RequestedTools:                 candidate.RequestedTools,
			SelectedTools:                  candidate.SelectedTools,
			RequiredContextTokens:          candidate.RequiredContextTokens,
			RequiredMaxOutputTokens:        candidate.RequiredMaxOutputTokens,
			RequiredModalities:             candidate.RequiredModalities,
			ReasoningEffort:                candidate.ReasoningEffort,
			MinimumWorkerMaxConcurrentRuns: candidate.MinimumWorkerMaxConcurrentRuns,
			ExternalAgent:                  candidate.ExternalAgent != nil,
			ExternalAgentCredentialRef:     externalAgentCredentialRef,
			ExternalAgentSupportsVision:    externalAgentSupportsVision,
			ExternalAgentCapabilities:      externalAgentCaps,
			RemoteEgressDecision:           candidate.EgressDecision != nil,
			MinimumTeamProtocolVersion:     candidate.MinimumTeamProtocolVersion,
			RequiresAttachments:            requiresAttachments,
			RequiresVision:                 requiresVision,
		}
		candidate.AgentHarness.ApplyToRouting(&candidateReqs)
		if compatible != nil && !compatible(candidateReqs) {
			continue
		}
		job = candidate
		break
	}
	if err := rows.Err(); err != nil {
		return Job{}, err
	}
	if err := rows.Close(); err != nil {
		return Job{}, err
	}
	return job, nil
}

const (
	// activeSlotsCountQuery counts executing runs for one agent via the
	// covering partial index idx_runs_agent_execution_active when no attended
	// reserve is active (the default concurrency-1 path).
	activeSlotsCountQuery = `
		SELECT COUNT(*)
		FROM agent_runs
		WHERE agent_id = ?
			AND execution_active = 1
	`
	// activeSlotsReserveQuery counts total, global unattended, and per-worker
	// unattended executing runs in one pass over idx_runs_agent_execution_active,
	// evaluating each active run's jobs.unattended flag at most once.
	activeSlotsReserveQuery = `
		WITH active AS MATERIALIZED (
			SELECT
				r.worker_id,
				EXISTS (
					SELECT 1 FROM jobs j
					WHERE j.run_id = r.id AND j.unattended = 1
				) AS unattended
			FROM agent_runs r
			WHERE r.agent_id = ?
				AND r.execution_active = 1
		)
		SELECT
			COUNT(*),
			COALESCE(SUM(unattended), 0),
			COALESCE(SUM(CASE WHEN worker_id = ? THEN unattended ELSE 0 END), 0)
		FROM active
	`
)

func (r *Repository) ClaimNextCompatibleJobWithLimit(
	ctx context.Context,
	agentID string,
	leaseOwner string,
	globalLimit int,
	leaseDuration time.Duration,
	capabilities *WorkerRoutingCapabilities,
	compatible func(RoutingRequirements) bool,
) (Job, error) {
	return r.ClaimNextCompatibleJobWithReserve(
		ctx, agentID, leaseOwner, globalLimit, 0, leaseDuration, capabilities, compatible,
	)
}

// ClaimNextCompatibleJobWithReserve claims the next compatible job for agentID
// under globalLimit total active executions while holding attendedReserve slots
// exclusively for attended work (jobs.unattended = 0: owner turns, delegations,
// continuations, and inbound MCP task submissions) whenever concurrency > 1.
//
// Attended work may use all globalLimit slots and always runs Probe 1 first on
// idx_jobs_attended_claim. Unattended work (jobs.unattended = 1) is capped at
// globalLimit - min(attendedReserve, globalLimit-1) globally and, for a
// multi-slot worker, at workerMax - min(attendedReserve, workerMax-1) on that
// worker so background automations can never saturate all slots of a multi-slot
// worker. At concurrency 1 (or attendedReserve <= 0), behavior matches
// ClaimNextCompatibleJobWithLimit exactly.
func (r *Repository) ClaimNextCompatibleJobWithReserve(
	ctx context.Context,
	agentID string,
	leaseOwner string,
	globalLimit int,
	attendedReserve int,
	leaseDuration time.Duration,
	capabilities *WorkerRoutingCapabilities,
	compatible func(RoutingRequirements) bool,
) (Job, error) {
	pickedUpAt := now()
	if leaseDuration <= 0 {
		leaseDuration = 5 * time.Minute
	}
	leaseExpires := time.Now().UTC().Add(leaseDuration)
	leaseExpiresAt := FormatTimestamp(leaseExpires)
	leaseExpiresAtNanos := leaseExpires.UnixNano()
	assignmentAttemptID := ids.New("attempt")
	curDB := r.CurrentDB()
	if curDB == nil {
		return Job{}, nil
	}
	tx, err := curDB.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, err
	}
	defer func() { _ = tx.Rollback() }()
	unattendedAllowed := true
	if attendedReserve > 0 {
		var active, activeUnattended, workerActiveUnattended int
		if err := tx.QueryRowContext(ctx, activeSlotsReserveQuery, agentID, leaseOwner).Scan(
			&active, &activeUnattended, &workerActiveUnattended,
		); err != nil {
			return Job{}, err
		}
		if globalLimit > 0 && active >= globalLimit {
			return Job{}, nil
		}
		if globalLimit > 1 {
			globalReserve := min(attendedReserve, globalLimit-1)
			if activeUnattended >= globalLimit-globalReserve {
				unattendedAllowed = false
			}
		}
		if capabilities != nil && capabilities.MaxConcurrentRuns > 1 {
			workerReserve := min(attendedReserve, capabilities.MaxConcurrentRuns-1)
			if workerActiveUnattended >= capabilities.MaxConcurrentRuns-workerReserve {
				unattendedAllowed = false
			}
		}
	} else if globalLimit > 0 {
		var active int
		if err := tx.QueryRowContext(ctx, activeSlotsCountQuery, agentID).Scan(&active); err != nil {
			return Job{}, err
		}
		if active >= globalLimit {
			return Job{}, nil
		}
	}
	routingFilter, routingArgs := claimRoutingFilterSQL(capabilities)
	queryArgs := append([]any{agentID}, routingArgs...)
	// Attended work first (TUR-027): the attended probe, then the claim as it
	// was only when that finds nothing claimable. The second probe is the only
	// one that can claim an unattended job, so both the attended reserve slot
	// (F6/AGT-000) and the owner's quiet switch (TUR-028a) gate it.
	var job Job
	for _, attendedOnly := range []bool{true, false} {
		if !attendedOnly {
			if !unattendedAllowed {
				break
			}
			fenced, err := unattendedWorkFencedTx(ctx, tx)
			if err != nil {
				return Job{}, err
			}
			if fenced {
				break
			}
		}
		job, err = claimProbeTx(ctx, tx, claimProbeQuery(attendedOnly, routingFilter), queryArgs, compatible)
		if err != nil {
			return Job{}, err
		}
		if job.JobID != "" {
			break
		}
	}
	if job.JobID == "" {
		return Job{}, nil
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'in_progress', lease_owner = ?, lease_expires_at = ?, lease_expires_at_ns = ?, picked_up_at = ?, assignment_attempt_id = ?
		WHERE id = ? AND status = 'pending'
	`, leaseOwner, leaseExpiresAt, leaseExpiresAtNanos, pickedUpAt, assignmentAttemptID, job.JobID)
	if err != nil {
		return Job{}, err
	}
	if err := expectOneRow(result, "pending job not found for claim"); err != nil {
		return Job{}, err
	}
	// agent.run.started IS the lifecycle event for queued -> running, so the
	// claim commits the version and the projection together instead of writing
	// the status here and announcing it separately.
	started, err := applyRunTransitionTx(ctx, tx, runTransition{
		runID:            job.RunID,
		expectedVersion:  unresolvedStateVersion,
		transactionLocal: true,
		allowedFrom:      []string{lifecycleQueued},
		to:               lifecycleRunning,
		reason:           runoutcome.ReasonNone,
		extraSet: `started_at = COALESCE(started_at, ?),
			worker_id = ?,
			execution_active = 1,
			execution_exit_acknowledged_at = NULL,
			execution_attempt_id = ?,
			execution_state = 'pending_send',
			execution_lease_expires_at = ?,
			execution_lease_expires_at_ns = ?`,
		extraArgs: []any{pickedUpAt, leaseOwner, assignmentAttemptID, leaseExpiresAt, leaseExpiresAtNanos},
		eventType: "agent.run.started",
		eventPayload: map[string]any{
			"runId":               job.RunID,
			"jobId":               job.JobID,
			"status":              "running",
			"agentId":             agentID,
			"attempt":             job.Attempt,
			"assignmentAttemptId": assignmentAttemptID,
		},
	}, nil)
	if err != nil {
		if errors.Is(err, ErrRunTransitionConflict) {
			return Job{}, errors.New("run is not queued")
		}
		return Job{}, err
	}
	// A duplicate here would mean the run was already running while its job was
	// still pending. The claim query and the job update rule that out today, so
	// this is a guard rather than a handled case — but indexing an empty slice
	// would turn a future inconsistency into a panic instead of a conflict.
	if started.Duplicate || len(started.Events) != 1+len(started.Delegation) {
		return Job{}, errors.New("run is not queued")
	}
	job.AssignmentAttemptID = assignmentAttemptID
	job.ExpectedStateVersion = started.State.StateVersion
	job.StartedEvent = started.Events[0]
	job.DelegationEvents = started.Delegation
	if err := tx.Commit(); err != nil {
		return Job{}, err
	}
	return job, nil
}

func claimRoutingFilterSQL(capabilities *WorkerRoutingCapabilities) (string, []any) {
	if capabilities == nil {
		return "", nil
	}
	const externalAgentType = `json_type(j.payload_json, '$.externalAgent')`
	const agentHarnessType = `json_type(j.payload_json, '$.agentHarness')`
	const egressDecisionType = `json_type(j.payload_json, '$.egressDecision')`
	var destinations []string
	var args []any
	egressAware := capabilities.RemoteEgressDecisionVersion >= RunEgressDecisionVersion
	if egressAware && capabilities.AgentHarnessEnabled && capabilities.SupportsAgentHarnesses && len(capabilities.AdvertisedHarnessProfiles) > 0 {
		for _, prof := range capabilities.AdvertisedHarnessProfiles {
			supportsMCPOnly := 0
			if prof.SupportsTuringMCPOnly {
				supportsMCPOnly = 1
			}
			supportsMCPBridge := 0
			if prof.SupportsMCPBridge {
				supportsMCPBridge = 1
			}
			destinations = append(destinations, `(
				`+agentHarnessType+` = 'object'
				AND COALESCE(`+externalAgentType+`, 'null') <> 'object'
				AND json_extract(j.payload_json, '$.agentHarness.profileId') = ?
				AND json_extract(j.payload_json, '$.agentHarness.vendor') = ?
				AND json_extract(j.payload_json, '$.agentHarness.transport') = ?
				AND COALESCE(json_extract(j.payload_json, '$.agentHarness.remoteEndpointHost'), '') = ?
				AND (? = 1 OR COALESCE(json_extract(j.payload_json, '$.agentHarness.governanceMode'), 'turing_mcp_only') <> 'turing_mcp_only')
				AND (? = 1 OR COALESCE(json_extract(j.payload_json, '$.agentHarness.turingMcpBridgeEnabled'), 0) = 0)
			)`)
			args = append(args, prof.ProfileID, prof.Vendor, prof.Transport, prof.EndpointHost, supportsMCPOnly, supportsMCPBridge)
		}
	}
	if egressAware && len(capabilities.ExternalAgentCredentialRefs) > 0 {
		placeholders := make([]string, len(capabilities.ExternalAgentCredentialRefs))
		for index, credentialRef := range capabilities.ExternalAgentCredentialRefs {
			placeholders[index] = "?"
			args = append(args, credentialRef)
		}
		destinations = append(destinations, `(
			`+externalAgentType+` = 'object'
			AND COALESCE(`+agentHarnessType+`, 'null') <> 'object'
			AND json_extract(j.payload_json, '$.externalAgent.credentialRef') IN (`+strings.Join(placeholders, ", ")+`)
			AND (
				COALESCE(CAST(json_extract(j.payload_json, '$.requiredContextTokens') AS INTEGER), 0) <= 0
				OR COALESCE(CAST(json_extract(j.payload_json, '$.externalAgent.capabilities.contextWindowTokens') AS INTEGER),
				            CAST(json_extract(j.payload_json, '$.externalAgent.contextWindowTokens') AS INTEGER), 0)
					>= COALESCE(CAST(json_extract(j.payload_json, '$.requiredContextTokens') AS INTEGER), 0)
			)
			AND (
				COALESCE(CAST(json_extract(j.payload_json, '$.requiresVision') AS INTEGER), 0) = 0
				OR COALESCE(CAST(json_extract(j.payload_json, '$.externalAgent.supportsVision') AS INTEGER), 0) = 1
			)
		)`)
	}
	for _, model := range capabilities.Models {
		if model.Provider == "openai_compatible" && !egressAware {
			continue
		}
		capRec := ConservativeModelCapabilities(model.Provider, model.MaxContextTokens)
		if model.Capabilities != nil {
			capRec = *model.Capabilities
		}
		maxCtx := model.MaxContextTokens
		if capRec.ContextWindowTokens > maxCtx {
			maxCtx = capRec.ContextWindowTokens
		}
		visionClause := `
			AND COALESCE(CAST(json_extract(j.payload_json, '$.requiresVision') AS INTEGER), 0) = 0`
		if model.SupportsVision {
			visionClause = ""
		}
		engineClause := `
			AND COALESCE(json_extract(j.payload_json, '$.localEngineId'), '') = ''`
		if model.EngineID != "" {
			if capabilities.DefaultLocalEngineID == "" || model.EngineID == capabilities.DefaultLocalEngineID {
				engineClause = `
			AND (
				COALESCE(json_extract(j.payload_json, '$.localEngineId'), '') = ''
				OR json_extract(j.payload_json, '$.localEngineId') = ?
			)`
			} else {
				engineClause = `
			AND json_extract(j.payload_json, '$.localEngineId') = ?`
			}
		}
		cond := `(
			COALESCE(` + externalAgentType + `, 'null') <> 'object'
			AND COALESCE(` + agentHarnessType + `, 'null') <> 'object'
			AND r.model_provider = ?
			AND r.model_name = ?` + engineClause + `
			AND COALESCE(CAST(json_extract(j.payload_json, '$.requiredContextTokens') AS INTEGER), 0) <= ?
			AND (
				COALESCE(CAST(json_extract(j.payload_json, '$.requiredMaxOutputTokens') AS INTEGER), 0) <= 0
				OR COALESCE(CAST(json_extract(j.payload_json, '$.requiredMaxOutputTokens') AS INTEGER), 0) <= ?
			)` + visionClause
		args = append(args, model.Provider, model.Model)
		if model.EngineID != "" {
			args = append(args, model.EngineID)
		}
		args = append(args, maxCtx, capRec.MaxOutputTokens)
		if !capRec.SupportsTools {
			cond += `
			AND NOT EXISTS (
				SELECT 1 FROM json_each(COALESCE(json_extract(j.payload_json, '$.requestedTools'), json('[]')))
			)
			AND NOT EXISTS (
				SELECT 1 FROM json_each(COALESCE(json_extract(j.payload_json, '$.selectedTools'), json('[]')))
			)`
		}
		if len(capRec.SupportedModalities) == 0 {
			cond += `
			AND NOT EXISTS (
				SELECT 1 FROM json_each(COALESCE(json_extract(j.payload_json, '$.requiredModalities'), json('[]')))
			)`
		} else {
			modPlaceholders := make([]string, len(capRec.SupportedModalities))
			for i, mod := range capRec.SupportedModalities {
				modPlaceholders[i] = "?"
				args = append(args, mod)
			}
			cond += `
			AND NOT EXISTS (
				SELECT 1 FROM json_each(COALESCE(json_extract(j.payload_json, '$.requiredModalities'), json('[]'))) req_mod
				WHERE req_mod.value NOT IN (` + strings.Join(modPlaceholders, ", ") + `)
			)`
		}
		if !capRec.Reasoning.Supported {
			cond += `
			AND COALESCE(json_extract(j.payload_json, '$.reasoningEffort'), '') IN ('', 'none')`
		} else if len(capRec.Reasoning.SupportedEfforts) > 0 {
			effPlaceholders := make([]string, len(capRec.Reasoning.SupportedEfforts))
			for i, eff := range capRec.Reasoning.SupportedEfforts {
				effPlaceholders[i] = "?"
				args = append(args, eff)
			}
			cond += `
			AND (
				COALESCE(json_extract(j.payload_json, '$.reasoningEffort'), '') IN ('', 'none')
				OR json_extract(j.payload_json, '$.reasoningEffort') IN (` + strings.Join(effPlaceholders, ", ") + `)
			)`
		}
		cond += `
		)`
		destinations = append(destinations, cond)
	}
	if len(destinations) == 0 {
		destinations = append(destinations, "0")
	}
	filter := `
		AND (` + strings.Join(destinations, " OR ") + `)
		AND MAX(
			COALESCE(CAST(json_extract(j.payload_json, '$.minimumWorkerMaxConcurrentRuns') AS INTEGER), 0),
			1
		) <= ?
		AND COALESCE(CAST(json_extract(j.payload_json, '$.minimumTeamProtocolVersion') AS INTEGER), 0) <= ?`
	if !capabilities.SupportsAttachments {
		filter += `
		AND COALESCE(CAST(json_extract(j.payload_json, '$.requiresAttachments') AS INTEGER), 0) = 0`
	}
	// The team version is gated here rather than by the tool set: a child or
	// continuation can hold no tools at all, and an empty set matches every
	// model-compatible worker.
	args = append(args, capabilities.MaxConcurrentRuns, capabilities.TeamProtocolVersion)
	if !egressAware {
		// Every job carrying a decision, not only the ones whose *model* is
		// remote. A local model calling a remote MCP server or an integration
		// carries the same frozen decision, and a worker that cannot validate
		// one would claim the job and then fail it at execution time — a
		// terminal failure the user sees, where waiting for a worker that can
		// run it is invisible and correct.
		filter += `
		AND COALESCE(` + egressDecisionType + `, 'null') <> 'object'`
	}
	if len(capabilities.Tools) == 0 {
		filter += `
		AND NOT EXISTS (
			SELECT 1
			FROM json_each(COALESCE(json_extract(j.payload_json, '$.requestedTools'), json('[]')))
		)
		AND NOT EXISTS (
			SELECT 1
			FROM json_each(COALESCE(json_extract(j.payload_json, '$.selectedTools'), json('[]')))
		)`
		return filter, args
	}
	placeholders := make([]string, len(capabilities.Tools))
	for index, tool := range capabilities.Tools {
		placeholders[index] = "?"
		args = append(args, tool)
	}
	filter += `
		AND NOT EXISTS (
			SELECT 1
			FROM json_each(COALESCE(json_extract(j.payload_json, '$.requestedTools'), json('[]'))) requested_tool
			WHERE requested_tool.value NOT IN (` + strings.Join(placeholders, ", ") + `)
		)
		AND NOT EXISTS (
			SELECT 1
			FROM json_each(COALESCE(json_extract(j.payload_json, '$.selectedTools'), json('[]'))) selected_tool
			WHERE selected_tool.value NOT IN (` + strings.Join(placeholders, ", ") + `)
		)`
	for _, tool := range capabilities.Tools {
		args = append(args, tool)
	}
	return filter, args
}

func (r *Repository) ListPendingRoutingWorkPage(
	ctx context.Context,
	after PendingRoutingCursor,
	limit int,
) ([]PendingRoutingWork, PendingRoutingCursor, error) {
	if limit < 1 {
		return nil, after, fmt.Errorf("pending routing page limit must be positive")
	}
	query := `
		SELECT j.id, j.created_at_ns, j.run_id, j.agent_id, r.model_provider, r.model_name, j.payload_json,
			r.queue_wait_reason, r.queue_waited_ns, r.queued_since_ns, r.queue_unroutable_since_ns
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		WHERE j.status = 'pending' AND r.status = 'queued'`
	args := make([]any, 0, 3)
	if after.JobID != "" {
		query += `
			AND (j.created_at_ns > ? OR (j.created_at_ns = ? AND j.id > ?))`
		args = append(args, after.CreatedAtNanos, after.CreatedAtNanos, after.JobID)
	}
	query += `
		ORDER BY j.created_at_ns, j.id
		LIMIT ?`
	args = append(args, limit)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, after, err
	}
	defer func() { _ = rows.Close() }()

	var work []PendingRoutingWork
	next := after
	for rows.Next() {
		var item PendingRoutingWork
		var payloadJSON string
		if err := rows.Scan(
			&next.JobID,
			&next.CreatedAtNanos,
			&item.RunID,
			&item.Requirements.AgentID,
			&item.Requirements.ModelProvider,
			&item.Requirements.Model,
			&payloadJSON,
			&item.Clock.Reason,
			&item.Clock.WaitedNanos,
			&item.Clock.QueuedSinceNanos,
			&item.Clock.UnroutableSinceNanos,
		); err != nil {
			return nil, after, err
		}
		var payload queuedJobPayload
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return nil, after, err
		}
		item.Requirements.LocalEngineID = payload.LocalEngineID
		item.Requirements.RequestedTools = append([]string(nil), payload.RequestedTools...)
		item.Requirements.SelectedTools = append([]string(nil), payload.SelectedTools...)
		item.Requirements.RequiredContextTokens = payload.RequiredContextTokens
		item.Requirements.RequiredMaxOutputTokens = payload.RequiredMaxOutputTokens
		item.Requirements.RequiredModalities = append([]string(nil), payload.RequiredModalities...)
		item.Requirements.ReasoningEffort = payload.ReasoningEffort
		item.Requirements.MinimumWorkerMaxConcurrentRuns = payload.MinimumWorkerMaxConcurrentRuns
		item.Requirements.ExternalAgent = payload.ExternalAgent != nil
		if payload.ExternalAgent != nil {
			item.Requirements.ExternalAgentCredentialRef = payload.ExternalAgent.CredentialRef
			item.Requirements.ExternalAgentSupportsVision = payload.ExternalAgent.SupportsVision
			item.Requirements.ExternalAgentCapabilities = payload.ExternalAgent.Capabilities.Clone()
		}
		payload.AgentHarness.ApplyToRouting(&item.Requirements)
		item.Requirements.RemoteEgressDecision = payload.EgressDecision != nil
		item.Requirements.MinimumTeamProtocolVersion = payload.MinimumTeamProtocolVersion
		item.Requirements.RequiresAttachments = payload.RequiresAttachments || len(payload.Attachments) > 0
		item.Requirements.RequiresVision = payload.RequiresVision || AttachmentSnapshotsHaveImages(payload.Attachments)
		work = append(work, item)
	}
	if err := rows.Err(); err != nil {
		return nil, after, err
	}
	return work, next, nil
}

func (r *Repository) AbortPendingAssignment(ctx context.Context, assignment Assignment) error {
	return r.requeueAssignment(ctx, assignment, "pending_send")
}

// AbortUnsentAssignment is valid only after the delivery caller has proved no
// stream.Send goroutine was started. The stored "sending" state fences the
// assignment identity; by itself it does not prove the command was unsent.
func (r *Repository) AbortUnsentAssignment(ctx context.Context, assignment Assignment) error {
	return r.requeueAssignment(ctx, assignment, "sending")
}

// requeueAssignment releases an assignment its delivery caller proved never
// reached a worker, in the delivery state that proof names, straight back to
// the queue with its attempt unchanged.
func (r *Repository) requeueAssignment(
	ctx context.Context,
	assignment Assignment,
	requiredExecutionState string,
) error {
	if assignment.JobID == "" {
		return ErrAssignmentFenced
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var attemptID, executionState string
	var workerID sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(execution_attempt_id, ''), execution_state, worker_id
		FROM agent_runs
		WHERE id = ?
	`, assignment.RunID).Scan(&attemptID, &executionState, &workerID)
	if err != nil {
		return err
	}
	if assignment.AttemptID != "" && attemptID != assignment.AttemptID {
		return ErrAssignmentFenced
	}
	if assignment.WorkerID != "" && (!workerID.Valid || workerID.String != assignment.WorkerID) {
		return ErrAssignmentFenced
	}
	if executionState != requiredExecutionState {
		return ErrAssignmentFenced
	}
	// Both the job and the run move here, and this signature returns only an
	// error, so its two callers publish nothing live: a client that is
	// watching sees the requeue when it replays, not when it happens. Widening
	// these signatures is the streaming task's work, and doing it here would
	// change public shapes that task has to change anyway. What this boundary
	// owes today is that the events exist, in order, on commit. The same holds
	// for a quiet cancellation in place of the requeue: it commits here and is
	// seen on replay, and the caller keeps dispatching as after a requeue.
	if err := releaseJobToPendingTx(ctx, tx, assignment.RunID, assignment.JobID, "", false); err != nil {
		if _, quiet := asQuietCancellation(err); quiet {
			return tx.Commit()
		}
		return err
	}
	// An assignment aborted before send provably never reached a worker. The
	// pending-send path proves that from the stored state. AbortUnsentAssignment
	// supplies the other proof at its sole call site: sendTracked reported that
	// no stream.Send goroutine was started; its "sending" guard here only fences
	// the same assignment. There is no executor to be uncertain about, so the
	// run goes straight back to the queue rather than announcing a recovery it
	// is not having.
	if _, _, err := requeueUnsentRunLifecycleTx(ctx, tx, assignment.RunID, assignmentIdentity(assignment)); err != nil {
		if errors.Is(err, ErrRunTransitionConflict) {
			return ErrAssignmentFenced
		}
		return err
	}
	return tx.Commit()
}

func (r *Repository) BeginAssignmentSend(ctx context.Context, assignment Assignment) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE agent_runs
		SET execution_state = 'sending'
		WHERE id = ?
			AND worker_id = ?
			AND execution_attempt_id = ?
			AND execution_active = 1
			AND execution_state = 'pending_send'
			AND status = 'running'
			AND EXISTS (
				SELECT 1
				FROM jobs j
				WHERE j.id = ?
					AND j.run_id = agent_runs.id
					AND j.status = 'in_progress'
					AND j.lease_owner = ?
					AND j.assignment_attempt_id = ?
			)
	`, assignment.RunID, assignment.WorkerID, assignment.AttemptID, assignment.JobID, assignment.WorkerID, assignment.AttemptID)
	if err != nil {
		return err
	}
	return expectOneRowErr(result, ErrAssignmentFenced)
}

func (r *Repository) MarkAssignmentDelivered(ctx context.Context, assignment Assignment) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE agent_runs
		SET execution_state = 'delivered'
		WHERE id = ?
			AND worker_id = ?
			AND execution_attempt_id = ?
			AND execution_active = 1
			AND execution_state = 'sending'
	`, assignment.RunID, assignment.WorkerID, assignment.AttemptID)
	if err != nil {
		return err
	}
	return expectOneRowErr(result, ErrAssignmentFenced)
}

func (r *Repository) MarkAssignmentDeliveryUncertain(ctx context.Context, assignment Assignment) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE agent_runs
		SET execution_state = 'uncertain'
		WHERE id = ?
			AND worker_id = ?
			AND execution_attempt_id = ?
			AND execution_active = 1
			AND execution_state IN ('sending', 'delivered')
	`, assignment.RunID, assignment.WorkerID, assignment.AttemptID)
	if err != nil {
		return err
	}
	return expectOneRowErr(result, ErrAssignmentFenced)
}
