package chat

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	agentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/agents"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// Challenges and run-owned decisions share one version number: the enqueue
	// path copies the acknowledged challenge's version into the decision, and
	// normalization refuses any value other than DecisionVersion.
	egressChallengeVersion     = backendegress.DecisionVersion
	egressChallengeDomain      = "turing.remote-egress.challenge.v1"
	defaultEgressChallengeTTL  = 5 * time.Minute
	maxEgressChallengeBytes    = 32 * 1024
	maxEgressContentBytes      = 1024 * 1024
	maxEgressIDBytes           = 512
	maxEgressModelBytes        = 512
	maxEgressTools             = 256
	maxEgressSkills            = 256
	maxEgressToolNameBytes     = 512
	maxEgressSelectedToolBytes = 16 * 1024
)

// memoryDriftMessage is what a person gets when the vault moved between the
// disclosure they read and the send they made.
//
// It names both pinned files rather than guessing which one moved: the
// challenge carries one fingerprint over the pair, and inventing a specific
// tier from that would be a confident sentence this code cannot support.
//
// It names Obsidian because that is almost always the cause. The vault is a
// folder the user has open in an editor, and an autosave landing between
// consent and send is not a mistake they made — it is the product working as
// designed. The refusal has to read like an explanation, not an accusation.
const memoryDriftMessage = "your pinned memory changed since consent was prepared: " +
	"persona.md or profile.md was edited, which an open Obsidian editor can do by autosaving. " +
	"Re-read the pinned memory and prepare the send again"

type EgressConfig struct {
	OpenAIBaseURL string
	SigningSecret string
}

type liveToolSource interface {
	LiveToolNames() []string
}

type egressToolSource interface {
	EgressToolNames(repository.RoutingRequirements) []string
}

type egressContext struct {
	Provider                      string
	Model                         string
	ExternalAgentID               string
	ExternalCredentialRefHash     string
	Endpoint                      string
	EndpointHost                  string
	DataCategories                []turingv1.EgressDataCategory
	SelectedTools                 []string
	SkillSnapshotFingerprint      string
	SkillInfo                     []repository.SkillEgressInfo
	RecallApplicable              bool
	MemoryProfileApplicable       bool
	MemorySnapshotFingerprint     string
	MemorySnapshot                repository.MemoryEgressSnapshot
	HasRemoteNoteOverride         bool
	RemoteNoteOverrideFingerprint string
	Attachments                   []repository.Attachment
	AttachmentSnapshotFingerprint string
	ImageAttachmentCount          int
	AudioAttachmentCount          int
	FileAttachmentCount           int
	RemoteMCPServers              []repository.RemoteMCPServerEgress
	RemoteMCPDeferredPolling      bool
	IntegrationEndpoints          []repository.IntegrationEndpointEgress
	WebDestinations               []repository.WebEgressDestination
	WebhookEndpoints              []repository.WebhookEndpointEgress
	A2APeers                      []repository.A2APeerEgress
	AgentHarnessID                string
	AgentHarnessVendor            string
	AgentHarnessTransport         string
	AgentHarnessProfileID         string
	AgentHarnessGovernanceMode    string
	AgentHarnessMCPBridgeEnabled  bool
	AgentHarnessEphemeralSession  bool
}

type remoteMCPChallengeDestination struct {
	ServerName   string `json:"server_name"`
	Endpoint     string `json:"endpoint"`
	EndpointHost string `json:"endpoint_host"`
}

type egressChallengePayload struct {
	Version                       int                                    `json:"version"`
	Nonce                         string                                 `json:"nonce"`
	IssuedAtUnixNano              int64                                  `json:"issued_at_unix_nano"`
	ExpiresAtUnixNano             int64                                  `json:"expires_at_unix_nano"`
	SessionID                     string                                 `json:"session_id"`
	IdempotencyKey                string                                 `json:"idempotency_key"`
	RequestDigest                 string                                 `json:"request_digest"`
	Provider                      string                                 `json:"provider"`
	Model                         string                                 `json:"model"`
	ExternalAgentID               string                                 `json:"external_agent_id,omitempty"`
	ExternalCredentialRefHash     string                                 `json:"external_credential_ref_hash,omitempty"`
	Endpoint                      string                                 `json:"endpoint"`
	EndpointHost                  string                                 `json:"endpoint_host"`
	DataCategories                []int32                                `json:"data_categories"`
	SelectedTools                 []string                               `json:"selected_tools"`
	SkillSnapshotFingerprint      string                                 `json:"skill_snapshot_fingerprint"`
	RecallApplicable              bool                                   `json:"recall_applicable"`
	MemoryProfileApplicable       bool                                   `json:"memory_profile_applicable"`
	MemorySnapshotFingerprint     string                                 `json:"memory_snapshot_fingerprint"`
	HasRemoteNoteOverride         bool                                   `json:"has_remote_note_override,omitempty"`
	RemoteNoteOverrideFingerprint string                                 `json:"remote_note_override_fingerprint,omitempty"`
	AttachmentSnapshotFingerprint string                                 `json:"attachment_snapshot_fingerprint,omitempty"`
	ImageAttachmentCount          int                                    `json:"image_attachment_count,omitempty"`
	AudioAttachmentCount          int                                    `json:"audio_attachment_count,omitempty"`
	FileAttachmentCount           int                                    `json:"file_attachment_count,omitempty"`
	RemoteMCPServers              []remoteMCPChallengeDestination        `json:"remote_mcp_servers,omitempty"`
	RemoteMCPDeferredPolling      bool                                   `json:"remote_mcp_deferred_polling,omitempty"`
	IntegrationEndpoints          []repository.IntegrationEndpointEgress `json:"integration_endpoints,omitempty"`
	WebDestinations               []repository.WebEgressDestination      `json:"web_destinations,omitempty"`
	WebhookEndpoints              []repository.WebhookEndpointEgress     `json:"webhook_endpoints,omitempty"`
	A2APeers                      []repository.A2APeerEgress             `json:"a2a_peers,omitempty"`
	AgentHarnessID                string                                 `json:"agent_harness_id,omitempty"`
	AgentHarnessVendor            string                                 `json:"agent_harness_vendor,omitempty"`
	AgentHarnessTransport         string                                 `json:"agent_harness_transport,omitempty"`
	AgentHarnessProfileID         string                                 `json:"agent_harness_profile_id,omitempty"`
	AgentHarnessGovernanceMode    string                                 `json:"agent_harness_governance_mode,omitempty"`
	AgentHarnessMCPBridgeEnabled  bool                                   `json:"agent_harness_mcp_bridge_enabled,omitempty"`
	AgentHarnessEphemeralSession  bool                                   `json:"agent_harness_ephemeral_session,omitempty"`
}

func (s *Server) PrepareRemoteEgress(ctx context.Context, req *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error) {
	input, err := s.prepareEgressInput(req)
	if err != nil {
		return nil, err
	}
	withdrawalState, err := s.repo.SessionWithdrawalState(ctx, input.SessionID)
	if err != nil {
		return nil, mapSessionError(ctx, err)
	}
	if !withdrawalState.Active {
		return nil, mapSessionError(ctx, repository.ErrSessionDeleting)
	}
	if withdrawalState.Kind != "chat" {
		return nil, mapSessionError(ctx, repository.ErrDelegationSessionReadOnly)
	}
	if input.ModelProvider == backendegress.LocalProvider && input.LocalEngineID == "" {
		sessionEngine, engineErr := s.repo.GetSessionLocalEngine(ctx, input.SessionID)
		if engineErr != nil {
			return nil, mapSessionError(ctx, engineErr)
		}
		input.LocalEngineID = sessionEngine
		if input.RequestedModel == "" && input.LocalEngineID != "" && s.runtime != nil {
			if resolver, ok := s.runtime.(localEngineModelResolver); ok {
				input.ExecutionModel = resolver.RoutableDefaultModelForEngine(input.ModelProvider, input.LocalEngineID, s.ollamaModel)
			}
		}
	}
	// The same team the send will be offered, so the set disclosed here is the
	// set the send re-derives.
	if input.TeamRoster, input.TeamContinuation, input.DeferredMCPAllowed, err = s.teamRosterFor(ctx, input); err != nil {
		return nil, err
	}
	resolved, err := s.resolveEgressContext(ctx, input)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return &turingv1.PrepareRemoteEgressResponse{}, nil
	}
	if s.egress.SigningSecret == "" {
		return nil, status.Error(codes.FailedPrecondition, "remote egress consent is not configured")
	}
	now := s.now().UTC()
	nonce, err := s.nonce()
	if err != nil {
		return nil, status.Error(codes.Internal, "create remote egress disclosure failed")
	}
	requestDigest, err := egressRequestDigest(input)
	if err != nil {
		return nil, status.Error(codes.Internal, "create remote egress disclosure failed")
	}
	payload := egressChallengePayload{
		Version:                       egressChallengeVersion,
		Nonce:                         nonce,
		IssuedAtUnixNano:              now.UnixNano(),
		ExpiresAtUnixNano:             now.Add(defaultEgressChallengeTTL).UnixNano(),
		SessionID:                     input.SessionID,
		IdempotencyKey:                input.IdempotencyKey,
		RequestDigest:                 requestDigest,
		Provider:                      resolved.Provider,
		Model:                         resolved.Model,
		ExternalAgentID:               resolved.ExternalAgentID,
		ExternalCredentialRefHash:     resolved.ExternalCredentialRefHash,
		Endpoint:                      resolved.Endpoint,
		EndpointHost:                  resolved.EndpointHost,
		DataCategories:                categoryNumbers(resolved.DataCategories),
		SelectedTools:                 append([]string(nil), resolved.SelectedTools...),
		SkillSnapshotFingerprint:      resolved.SkillSnapshotFingerprint,
		RecallApplicable:              resolved.RecallApplicable,
		MemoryProfileApplicable:       resolved.MemoryProfileApplicable,
		MemorySnapshotFingerprint:     resolved.MemorySnapshotFingerprint,
		HasRemoteNoteOverride:         resolved.HasRemoteNoteOverride,
		RemoteNoteOverrideFingerprint: resolved.RemoteNoteOverrideFingerprint,
		AttachmentSnapshotFingerprint: resolved.AttachmentSnapshotFingerprint,
		ImageAttachmentCount:          resolved.ImageAttachmentCount,
		AudioAttachmentCount:          resolved.AudioAttachmentCount,
		FileAttachmentCount:           resolved.FileAttachmentCount,
		RemoteMCPServers:              toChallengeRemoteMCPServers(resolved.RemoteMCPServers),
		RemoteMCPDeferredPolling:      resolved.RemoteMCPDeferredPolling,
		IntegrationEndpoints:          cloneChallengeIntegrationEndpoints(resolved.IntegrationEndpoints),
		WebDestinations:               repository.CloneWebDestinations(resolved.WebDestinations),
		WebhookEndpoints:              cloneChallengeWebhookEndpoints(resolved.WebhookEndpoints),
		A2APeers:                      append([]repository.A2APeerEgress(nil), resolved.A2APeers...),
		AgentHarnessID:                resolved.AgentHarnessID,
		AgentHarnessVendor:            resolved.AgentHarnessVendor,
		AgentHarnessTransport:         resolved.AgentHarnessTransport,
		AgentHarnessProfileID:         resolved.AgentHarnessProfileID,
		AgentHarnessGovernanceMode:    resolved.AgentHarnessGovernanceMode,
		AgentHarnessMCPBridgeEnabled:  resolved.AgentHarnessMCPBridgeEnabled,
		AgentHarnessEphemeralSession:  resolved.AgentHarnessEphemeralSession,
	}
	challenge, err := s.signEgressChallenge(payload)
	if err != nil {
		return nil, status.Error(codes.Internal, "create remote egress disclosure failed")
	}
	disclosedSkills := []*turingv1.SkillEgressDisclosure(nil)
	if slices.Contains(resolved.DataCategories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT) {
		disclosedSkills = toProtoSkillEgressDisclosures(resolved.SkillInfo)
	}
	return &turingv1.PrepareRemoteEgressResponse{
		Disclosure: &turingv1.RemoteEgressDisclosure{
			Challenge:                challenge,
			Provider:                 providerToProto(resolved.Provider),
			Model:                    resolved.Model,
			Endpoint:                 resolved.Endpoint,
			EndpointHost:             resolved.EndpointHost,
			ExternalAgentId:          resolved.ExternalAgentID,
			DataCategories:           append([]turingv1.EgressDataCategory(nil), resolved.DataCategories...),
			ExpiresAt:                timestamppb.New(time.Unix(0, payload.ExpiresAtUnixNano).UTC()),
			RemoteMcpServers:         repository.RemoteMCPServersProto(resolved.RemoteMCPServers),
			RemoteMcpDeferredPolling: resolved.RemoteMCPDeferredPolling,
			IntegrationEndpoints:     repository.IntegrationEndpointsProto(resolved.IntegrationEndpoints),
			WebDestinations:          repository.WebDestinationsProto(resolved.WebDestinations),
			WebhookEndpoints:         repository.WebhookEndpointsProto(resolved.WebhookEndpoints),
			A2APeers:                 repository.A2APeersProto(resolved.A2APeers),
			SelectedTools:            append([]string(nil), resolved.SelectedTools...),
			Skills:                   disclosedSkills,
			MemoryNotes:              toProtoMemoryEgressDisclosures(*resolved),
			// The flag and the rows agree by construction: both are gated on the
			// category actually being claimed, so a disclosure can never say
			// "memory may be sent" while naming nothing, or name a tier on a run
			// that will send none of it.
			MemoryProfileMayBeSent:       resolved.MemoryProfileApplicable,
			Attachments:                  toProtoAttachmentEgressDisclosure(*resolved),
			AgentHarnessId:               resolved.AgentHarnessID,
			AgentHarnessVendor:           resolved.AgentHarnessVendor,
			AgentHarnessTransport:        resolved.AgentHarnessTransport,
			AgentHarnessProfileId:        resolved.AgentHarnessProfileID,
			AgentHarnessGovernanceMode:   resolved.AgentHarnessGovernanceMode,
			AgentHarnessMcpBridgeEnabled: resolved.AgentHarnessMCPBridgeEnabled,
			AgentHarnessEphemeralSession: resolved.AgentHarnessEphemeralSession,
		},
	}, nil
}

func toProtoAttachmentEgressDisclosure(resolved egressContext) *turingv1.AttachmentEgressDisclosure {
	if len(resolved.Attachments) == 0 {
		return nil
	}
	items := make([]*turingv1.AttachmentEgressItem, 0, len(resolved.Attachments))
	var totalBytes int64
	for _, att := range resolved.Attachments {
		totalBytes += att.SizeBytes
		items = append(items, &turingv1.AttachmentEgressItem{
			AttachmentId:     att.AttachmentID,
			Kind:             att.Kind,
			MimeType:         att.MIMEType,
			DisplayName:      att.DisplayName,
			SizeBytes:        att.SizeBytes,
			Sha256:           att.SHA256,
			MetadataStripped: att.MetadataStripped,
			HasTranscript:    strings.TrimSpace(att.Transcript) != "",
		})
	}
	return &turingv1.AttachmentEgressDisclosure{
		ImageCount: int32(resolved.ImageAttachmentCount),
		AudioCount: int32(resolved.AudioAttachmentCount),
		FileCount:  int32(resolved.FileAttachmentCount),
		TotalBytes: totalBytes,
		Items:      items,
	}
}

// toProtoMemoryEgressDisclosures names the pinned tiers a person is consenting
// over. It carries the vault path, so they can go and read exactly what would
// be sent, and never the pinned bytes themselves: a disclosure is a list of
// what leaves, not a second copy of it. The fingerprint is absent for the same
// reason — it is the run's internal binding, not something a client acts on.
func toProtoMemoryEgressDisclosures(resolved egressContext) []*turingv1.MemoryEgressDisclosure {
	if !resolved.MemoryProfileApplicable {
		return nil
	}
	rows := make([]*turingv1.MemoryEgressDisclosure, 0, 3)
	for _, tier := range []struct {
		tier     turingv1.MemoryTier
		title    string
		document repository.MemoryPinnedDocument
	}{
		{turingv1.MemoryTier_MEMORY_TIER_PERSONA, "Persona", resolved.MemorySnapshot.Persona},
		{turingv1.MemoryTier_MEMORY_TIER_PROFILE, "Profile", resolved.MemorySnapshot.Profile},
	} {
		if !tier.document.Available || strings.TrimSpace(tier.document.Content) == "" {
			continue
		}
		rows = append(rows, &turingv1.MemoryEgressDisclosure{
			NoteId:        tier.document.RelPath,
			Title:         tier.title,
			VaultPath:     tier.document.RelPath,
			Tier:          tier.tier,
			BodyMayBeSent: true,
			Sensitivity:   egressSensitivityProto(tier.document.Sensitivity),
		})
	}
	// A memory tool is a second, larger door: nothing is pinned through it, but
	// whatever the model searches for and reads travels as tool arguments and
	// results. Naming the folder rather than its notes is the honest bound —
	// which notes get sent depends on what the model asks for, and this
	// disclosure is written before it asks.
	if backendegress.SelectedToolsIncludeMemory(resolved.SelectedTools) {
		rows = append(rows, repository.BeliefToolEgressDisclosure(resolved.HasRemoteNoteOverride))
	}
	return rows
}

func egressSensitivityProto(value string) turingv1.MemorySensitivity {
	switch value {
	case backendegress.SensitivityLocalOnly:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	case backendegress.SensitivityRemoteOK:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK
	case backendegress.SensitivityAgentShareable:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_AGENT_SHAREABLE
	default:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	}
}

func memoryControlFromProto(ctrl *turingv1.MemoryControl) *repository.MemoryControl {
	if ctrl == nil {
		return nil
	}
	out := &repository.MemoryControl{}
	if ctrl.Enabled != nil {
		v := *ctrl.Enabled
		out.Enabled = &v
	}
	if ctrl.PersonaEnabled != nil {
		v := *ctrl.PersonaEnabled
		out.PersonaEnabled = &v
	}
	if ctrl.ProfileEnabled != nil {
		v := *ctrl.ProfileEnabled
		out.ProfileEnabled = &v
	}
	if ctrl.BeliefEnabled != nil {
		v := *ctrl.BeliefEnabled
		out.BeliefEnabled = &v
	}
	if ctrl.RecallEnabled != nil {
		v := *ctrl.RecallEnabled
		out.RecallEnabled = &v
	}
	if ctrl.ExternalRecallEnabled != nil {
		v := *ctrl.ExternalRecallEnabled
		out.ExternalRecallEnabled = &v
	}
	if ctrl.ExternalDelegationEnabled != nil {
		v := *ctrl.ExternalDelegationEnabled
		out.ExternalDelegationEnabled = &v
	}
	if out.IsEmpty() {
		return nil
	}
	return out
}

func (s *Server) applyRemoteEgress(
	ctx context.Context,
	req *turingv1.SendMessageRequest,
	input *repository.EnqueueUserMessageInput,
) (repository.EnqueueUserMessageResult, bool, error) {
	consent := req.GetRemoteEgressConsent()
	if consent == nil {
		idempotencyExists, err := s.repo.SendMessageIdempotencyExists(ctx, input.IdempotencyKey)
		if err != nil {
			return repository.EnqueueUserMessageResult{}, false,
				status.Error(codes.Internal, "look up idempotent send failed")
		}
		if idempotencyExists {
			fingerprint, err := repository.EnqueueRequestFingerprint(*input)
			if err != nil {
				return repository.EnqueueUserMessageResult{}, false,
					status.Error(codes.Internal, "validate idempotent send failed")
			}
			replayed, found, err := s.lookupSendReplay(ctx, input.IdempotencyKey, fingerprint)
			if err != nil || found {
				return replayed, found, err
			}
		}
		resolved, err := s.resolveEgressContext(ctx, *input)
		if err != nil {
			return repository.EnqueueUserMessageResult{}, false, err
		}
		if resolved != nil {
			if err := validateRemoteSendBounds(req, input.RequestedTools); err != nil {
				return repository.EnqueueUserMessageResult{}, false, err
			}
			return repository.EnqueueUserMessageResult{}, false,
				status.Error(codes.FailedPrecondition, "explicit consent is required for this remote run")
		}
		return repository.EnqueueUserMessageResult{}, false, nil
	}
	if !consent.GetAcknowledged() {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress consent was not acknowledged")
	}
	if s.egress.SigningSecret == "" {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress consent is not configured")
	}
	payload, payloadBytes, err := s.parseEgressChallenge(consent.GetChallenge())
	if err != nil {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress challenge is invalid")
	}
	requestDigest, err := egressRequestDigest(*input)
	if err != nil {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.Internal, "validate remote egress consent failed")
	}
	fingerprintSum := sha256.Sum256(payloadBytes)
	pending := &repository.PendingEgressDecision{
		Version:                       payload.Version,
		ChallengeNonce:                payload.Nonce,
		ChallengeFingerprint:          hex.EncodeToString(fingerprintSum[:]),
		RequestDigest:                 payload.RequestDigest,
		Provider:                      payload.Provider,
		Model:                         payload.Model,
		ExternalAgentID:               payload.ExternalAgentID,
		ExternalCredentialRefHash:     payload.ExternalCredentialRefHash,
		Endpoint:                      payload.Endpoint,
		EndpointHost:                  payload.EndpointHost,
		DataCategories:                storageCategoryNames(payload.DataCategories),
		SelectedTools:                 append([]string(nil), payload.SelectedTools...),
		SkillSnapshotFingerprint:      payload.SkillSnapshotFingerprint,
		RecallApplicable:              payload.RecallApplicable,
		MemoryProfileApplicable:       payload.MemoryProfileApplicable,
		MemorySnapshotFingerprint:     payload.MemorySnapshotFingerprint,
		RemoteNoteOverrideFingerprint: payload.RemoteNoteOverrideFingerprint,
		AttachmentSnapshotFingerprint: payload.AttachmentSnapshotFingerprint,
		ImageAttachmentCount:          payload.ImageAttachmentCount,
		AudioAttachmentCount:          payload.AudioAttachmentCount,
		FileAttachmentCount:           payload.FileAttachmentCount,
		RemoteMCPServers:              fromChallengeRemoteMCPServers(payload.RemoteMCPServers),
		RemoteMCPDeferredPolling:      payload.RemoteMCPDeferredPolling,
		IntegrationEndpoints:          cloneChallengeIntegrationEndpoints(payload.IntegrationEndpoints),
		WebDestinations:               repository.CloneWebDestinations(payload.WebDestinations),
		WebhookEndpoints:              cloneChallengeWebhookEndpoints(payload.WebhookEndpoints),
		A2APeers:                      append([]repository.A2APeerEgress(nil), payload.A2APeers...),
		AgentHarnessID:                payload.AgentHarnessID,
		AgentHarnessVendor:            payload.AgentHarnessVendor,
		AgentHarnessTransport:         payload.AgentHarnessTransport,
		AgentHarnessProfileID:         payload.AgentHarnessProfileID,
		AgentHarnessGovernanceMode:    payload.AgentHarnessGovernanceMode,
		AgentHarnessMCPBridgeEnabled:  payload.AgentHarnessMCPBridgeEnabled,
		AgentHarnessEphemeralSession:  payload.AgentHarnessEphemeralSession,
		ConsentGrantedAt:              repository.FormatTimestamp(s.now().UTC()),
	}
	currentModel := input.Model
	currentExecutionModel := input.ExecutionModel
	input.Model = payload.Model
	input.ExecutionModel = payload.Model
	fingerprintDecision := *pending
	fingerprintDecision.DataCategories = storageCategoryNames(
		categoryNumbers(consent.GetAcknowledgedDataCategories()),
	)
	input.EgressDecision = &fingerprintDecision
	input.SelectedTools = append([]string(nil), payload.SelectedTools...)
	fingerprint, err := repository.EnqueueRequestFingerprint(*input)
	if err != nil {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.Internal, "validate remote egress consent failed")
	}
	replayed, found, err := s.lookupSendReplay(ctx, input.IdempotencyKey, fingerprint)
	if err != nil || found {
		return replayed, found, err
	}
	if payload.SessionID != input.SessionID ||
		payload.IdempotencyKey != input.IdempotencyKey ||
		payload.RequestDigest != requestDigest ||
		!slices.Equal(payload.DataCategories, categoryNumbers(consent.GetAcknowledgedDataCategories())) {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress consent does not match this request")
	}
	input.EgressDecision = pending
	if s.now().UTC().UnixNano() >= payload.ExpiresAtUnixNano {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress challenge expired")
	}
	input.Model = currentModel
	input.ExecutionModel = currentExecutionModel
	resolved, err := s.resolveEgressContext(ctx, *input)
	if err != nil {
		return repository.EnqueueUserMessageResult{}, false, err
	}
	if resolved == nil || !payloadMatchesEgressContext(payload, *resolved) {
		if resolved != nil && payload.SkillSnapshotFingerprint != resolved.SkillSnapshotFingerprint {
			return repository.EnqueueUserMessageResult{}, false,
				status.Error(codes.FailedPrecondition, "the skill snapshot changed since consent was prepared; prepare the send again")
		}
		if resolved != nil && payload.MemorySnapshotFingerprint != resolved.MemorySnapshotFingerprint {
			return repository.EnqueueUserMessageResult{}, false,
				status.Error(codes.FailedPrecondition, memoryDriftMessage)
		}
		if resolved != nil && payload.AttachmentSnapshotFingerprint != resolved.AttachmentSnapshotFingerprint {
			return repository.EnqueueUserMessageResult{}, false,
				status.Error(codes.FailedPrecondition, "the attachments changed since consent was prepared; prepare the send again")
		}
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.FailedPrecondition, "remote egress context changed; prepare the send again")
	}
	input.Model = payload.Model
	input.ExecutionModel = payload.Model
	return repository.EnqueueUserMessageResult{}, false, nil
}

func validateRemoteSendBounds(req *turingv1.SendMessageRequest, requestedTools []string) error {
	if len(req.GetSessionId()) > maxEgressIDBytes ||
		len(req.GetIdempotencyKey()) > maxEgressIDBytes ||
		len(req.GetModel()) > maxEgressModelBytes {
		return status.Error(codes.InvalidArgument, "request metadata is too long")
	}
	if len(req.GetContent()) > maxEgressContentBytes {
		return status.Error(codes.InvalidArgument, "content is too long")
	}
	if len(requestedTools) > maxEgressTools {
		return status.Error(codes.InvalidArgument, "too many requested_tools entries")
	}
	for _, tool := range requestedTools {
		if len(tool) > maxEgressToolNameBytes {
			return status.Error(codes.InvalidArgument, "requested tool name is too long")
		}
	}
	return nil
}

func (s *Server) lookupSendReplay(
	ctx context.Context,
	idempotencyKey string,
	fingerprint string,
) (repository.EnqueueUserMessageResult, bool, error) {
	replayed, found, err := s.repo.LookupSendMessageReplay(ctx, idempotencyKey, fingerprint)
	if errors.Is(err, repository.ErrIdempotencyConflict) {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.AlreadyExists, "idempotency key was already used for a different request")
	}
	if err != nil {
		return repository.EnqueueUserMessageResult{}, false,
			status.Error(codes.Internal, "look up idempotent send failed")
	}
	return replayed, found, nil
}

func (s *Server) prepareEgressInput(req *turingv1.PrepareRemoteEgressRequest) (repository.EnqueueUserMessageInput, error) {
	if req == nil {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "request is required")
	}
	if req.GetSessionId() == "" || len(req.GetSessionId()) > maxEgressIDBytes {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "session_id is required and must be bounded")
	}
	attachmentIDs, err := requestAttachmentIDs(req.GetAttachmentIds())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	if (req.GetContent() == "" && len(attachmentIDs) == 0) || len(req.GetContent()) > maxEgressContentBytes {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "content is required and must be bounded")
	}
	if len(req.GetIdempotencyKey()) > maxEgressIDBytes || len(req.GetModel()) > maxEgressModelBytes {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "request metadata is too long")
	}
	if err := requestContentType(req.GetContentType()); err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	requestedTools, err := requestTools(req.GetRequestedTools())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	if len(requestedTools) > maxEgressTools {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "too many requested_tools entries")
	}
	for _, tool := range requestedTools {
		if len(tool) > maxEgressToolNameBytes {
			return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "requested tool name is too long")
		}
	}
	if req.GetRequiredContextTokens() < 0 || req.GetRequiredMaxOutputTokens() < 0 || req.GetMinimumWorkerMaxConcurrentRuns() < 0 {
		return repository.EnqueueUserMessageInput{}, status.Error(codes.InvalidArgument, "routing limits must be non-negative")
	}
	requiredModalities, err := requestModalities(req.GetRequiredModalities())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	reasoningEffort, err := agentsvc.ReasoningEffortFromProto(req.GetReasoningEffort())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	agentID, err := requestAgentID(req.GetAgentId())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	provider, err := requestModelProvider(req.GetModelProvider())
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	localEngineID, err := requestLocalEngineID(req.GetLocalEngineId(), provider)
	if err != nil {
		return repository.EnqueueUserMessageInput{}, err
	}
	model := req.GetModel()
	executionModel := model
	if model == "" {
		configured := s.ollamaModel
		if provider == "openai_compatible" {
			configured = s.openAIModel
		}
		model = configured
		executionModel = configured
		if s.runtime != nil {
			if resolver, ok := s.runtime.(localEngineModelResolver); ok && localEngineID != "" {
				executionModel = resolver.RoutableDefaultModelForEngine(provider, localEngineID, configured)
			} else {
				executionModel = s.runtime.RoutableDefaultModel(provider, configured)
			}
		}
	}
	return repository.EnqueueUserMessageInput{
		SessionID: req.GetSessionId(), Content: req.GetContent(), ContentType: "text",
		AgentID: agentID, ModelProvider: provider, LocalEngineID: localEngineID, RequestedLocalEngineID: req.GetLocalEngineId(),
		Model: model, ExecutionModel: executionModel,
		RequestedModel: req.GetModel(),
		IdempotencyKey: req.GetIdempotencyKey(), RequestedTools: requestedTools,
		RequiredContextTokens:          int(req.GetRequiredContextTokens()),
		RequiredMaxOutputTokens:        int(req.GetRequiredMaxOutputTokens()),
		RequiredModalities:             requiredModalities,
		ReasoningEffort:                reasoningEffort,
		MinimumWorkerMaxConcurrentRuns: int(req.GetMinimumWorkerMaxConcurrentRuns()),
		MemoryControl:                  memoryControlFromProto(req.GetMemoryControl()),
		AttachmentIDs:                  attachmentIDs,
	}, nil
}

type harnessRemoteEndpointHostResolver interface {
	HarnessRemoteEndpointHost(profileID, vendor, transport string) string
}

func (s *Server) resolveEgressContext(ctx context.Context, input repository.EnqueueUserMessageInput) (*egressContext, error) {
	resolved := &egressContext{}
	externalCredentialRef := ""
	rawEndpoint := ""
	providerEgress := false
	harnessRemoteEndpointHost := ""
	harness, harnessRouted, err := s.repo.GetSessionAgentHarness(ctx, input.SessionID)
	if err != nil {
		return nil, mapSessionError(ctx, err)
	}
	agent, routed, err := s.repo.GetSessionAgent(ctx, input.SessionID)
	if err != nil {
		return nil, mapSessionError(ctx, err)
	}
	// PRO-001: attached GitHub watch-thread sessions are strictly local and
	// carry no tools on owner replies until detached ("Treat as normal
	// conversation"), so they never disclose or require remote egress consent.
	if attachedWatch, wErr := s.repo.IsWatchThreadSession(ctx, input.SessionID); wErr != nil {
		return nil, status.Error(codes.Internal, "check watch thread session failed")
	} else if attachedWatch {
		if harnessRouted || routed || input.ModelProvider == "openai_compatible" {
			return nil, status.Error(codes.FailedPrecondition, repository.ErrWatchThreadLocalOnly.Error())
		}
		return nil, nil
	}
	if harnessRouted {
		if !harness.Enabled {
			return nil, status.Error(codes.FailedPrecondition, repository.ErrAgentHarnessDisabled.Error())
		}
		harnessModel := strings.TrimSpace(harness.ModelOverride)
		if harnessModel == "" {
			harnessModel = backendegress.HarnessDefaultModelLabel
		}
		if harness.Transport == backendegress.HarnessTransportHTTPACP && s.runtime != nil {
			if resolver, ok := s.runtime.(harnessRemoteEndpointHostResolver); ok {
				harnessRemoteEndpointHost = strings.TrimSpace(resolver.HarnessRemoteEndpointHost(harness.ProfileID, harness.Vendor, harness.Transport))
			}
		}
		resolved.Provider = "openai_compatible"
		resolved.Model = harnessModel
		resolved.Endpoint = ""
		resolved.EndpointHost = backendegress.AgentHarnessEndpointHostForTransport(harness.Vendor, harness.ProfileID, harness.Transport, harnessRemoteEndpointHost)
		resolved.AgentHarnessID = harness.HarnessID
		resolved.AgentHarnessVendor = harness.Vendor
		resolved.AgentHarnessTransport = harness.Transport
		resolved.AgentHarnessProfileID = harness.ProfileID
		resolved.AgentHarnessGovernanceMode = harness.GovernanceMode
		resolved.AgentHarnessMCPBridgeEnabled = harness.TuringMCPBridgeEnabled
		resolved.AgentHarnessEphemeralSession = harness.EphemeralSessionMode
		providerEgress = true
	} else if routed {
		resolved.Provider = "openai_compatible"
		resolved.Model = agent.Model
		resolved.ExternalAgentID = agent.AgentID
		resolved.ExternalCredentialRefHash = backendegress.HashCredentialReference(agent.CredentialRef)
		rawEndpoint = agent.BaseURL
		externalCredentialRef = agent.CredentialRef
		providerEgress = true
	} else if input.ModelProvider == "openai_compatible" {
		resolved.Provider = input.ModelProvider
		resolved.Model = input.Model
		if input.ExecutionModel != "" {
			resolved.Model = input.ExecutionModel
		}
		rawEndpoint = s.egress.OpenAIBaseURL
		resolved.RecallApplicable = true
		providerEgress = true
	} else {
		resolved.Provider = input.ModelProvider
		resolved.Model = input.Model
		if input.ExecutionModel != "" {
			resolved.Model = input.ExecutionModel
		}
	}
	if len(resolved.Model) == 0 || len(resolved.Model) > maxEgressModelBytes {
		return nil, status.Error(codes.FailedPrecondition, "remote egress model name is too long")
	}
	memoryPolicy, err := s.repo.ResolveSessionMemoryPolicy(ctx, input.SessionID, input.MemoryControl)
	if err != nil {
		return nil, status.Error(codes.Internal, "resolve remote egress memory policy failed")
	}
	if harnessRouted || routed {
		// Routed ExternalAgent and AgentHarness conversations withhold
		// cross-session recall by default and include it only on explicit
		// session or turn opt-in.
		resolved.RecallApplicable = memoryPolicy.ExternalRecall
	} else {
		resolved.RecallApplicable = resolved.RecallApplicable && memoryPolicy.Recall
	}
	stagedAttachments, err := s.repo.ResolveStagedAttachments(ctx, input.SessionID, input.AttachmentIDs)
	if err != nil {
		return nil, mapEnqueueError(ctx, err)
	}
	if harnessRouted && len(stagedAttachments) > 0 {
		return nil, status.Error(codes.FailedPrecondition, repository.ErrAgentHarnessAttachmentsUnsupported.Error())
	}
	hasImageAttachments := false
	for _, att := range stagedAttachments {
		if att.Kind == backendegress.AttachmentKindImage {
			hasImageAttachments = true
			break
		}
	}
	var externalAgentCaps *repository.ProviderCapabilityRecord
	if !harnessRouted && routed {
		eff := repository.EffectiveExternalAgentCapabilities(agent)
		externalAgentCaps = eff.Clone()
	}
	routeLocalEngineID := ""
	if !harnessRouted && !routed && resolved.Provider == backendegress.LocalProvider {
		routeLocalEngineID = input.LocalEngineID
	}
	route := repository.RoutingRequirements{
		AgentID: input.AgentID, ModelProvider: resolved.Provider, LocalEngineID: routeLocalEngineID, Model: resolved.Model,
		RequestedTools:                 input.RequestedTools,
		RequiredContextTokens:          input.RequiredContextTokens,
		RequiredMaxOutputTokens:        input.RequiredMaxOutputTokens,
		RequiredModalities:             input.RequiredModalities,
		ReasoningEffort:                input.ReasoningEffort,
		MinimumWorkerMaxConcurrentRuns: input.MinimumWorkerMaxConcurrentRuns,
		ExternalAgent:                  !harnessRouted && routed, ExternalAgentCredentialRef: externalCredentialRef,
		ExternalAgentSupportsVision:    agent.SupportsVision,
		ExternalAgentCapabilities:      externalAgentCaps,
		AgentHarness:                   harnessRouted,
		AgentHarnessID:                 harness.HarnessID,
		AgentHarnessVendor:             harness.Vendor,
		AgentHarnessTransport:          harness.Transport,
		AgentHarnessProfileID:          harness.ProfileID,
		AgentHarnessGovernanceMode:     harness.GovernanceMode,
		AgentHarnessMCPBridgeEnabled:   harness.TuringMCPBridgeEnabled,
		AgentHarnessRemoteEndpointHost: harnessRemoteEndpointHost,
		RequiresAttachments:            len(stagedAttachments) > 0,
		RequiresVision:                 hasImageAttachments,
	}
	if harnessRouted {
		route.RemoteEgressDecision = true
		if harness.Transport == backendegress.HarnessTransportHTTPACP && harnessRemoteEndpointHost == "" {
			return nil, status.Error(codes.FailedPrecondition, "no unambiguous live worker endpoint host is available for this http_acp harness profile")
		}
	}
	if !memoryPolicy.Recall {
		route.MinimumTeamProtocolVersion = 1
	}
	// Every later turn in a conversation that delegated needs a
	// team-protocol worker, so only those workers' tools can be frozen for it.
	if delegated, err := s.repo.SessionHasDelegations(ctx, input.SessionID); err != nil {
		return nil, mapSessionError(ctx, err)
	} else if delegated {
		route.MinimumTeamProtocolVersion = 1
	}
	// A first pass, on what is known before anything has looked at where the
	// frozen tools go. It is worth making early — an unknown model or a tool no
	// worker has is a better answer than one arrived at after reading the vault
	// — but it is provisional by construction: this route says nothing yet
	// about whether the run will carry an egress decision, and a worker too old
	// to validate one satisfies it. The authoritative check is below, once that
	// is known.
	if s.runtime != nil {
		if err := s.runtime.ValidateRouting(ctx, route); err != nil {
			return nil, err
		}
	}
	if harnessRouted {
		// Agent harnesses run out-of-process rather than inside GeneralAssistant's
		// local LLM tool-calling loop, so no local runtime tool snapshot is frozen.
		resolved.SelectedTools = nil
	} else if source, ok := s.runtime.(egressToolSource); ok {
		offeredTeam := len(input.TeamRoster) > 0
		if !providerEgress && input.EgressDecision != nil {
			// A consented local send picks the set the consent covered. Reading
			// the team again here could flip the choice and refuse a send
			// the user agreed to; the repository drops a roster the frozen
			// set cannot use.
			offeredTeam = slices.Contains(input.EgressDecision.SelectedTools, repository.TeamDelegateTool)
		}
		resolved.SelectedTools = egressSelection(source, route, offeredTeam)
	} else if source, ok := s.runtime.(liveToolSource); ok {
		if externalAgentCaps == nil || externalAgentCaps.SupportsTools {
			resolved.SelectedTools = source.LiveToolNames()
		}
	}
	// Narrow memory tools to those allowed by the resolved per-run memory
	// policy so disabled memory tiers are neither offered nor disclosed.
	// Chat turns never receive team/team.ask (specialists only), and remote
	// model turns receive team/team.delegate only when explicitly opted in with
	// a local-only roster.
	filteredTools := make([]string, 0, len(resolved.SelectedTools))
	for _, tool := range resolved.SelectedTools {
		if tool == repository.TeamAskTool {
			continue
		}
		if providerEgress && tool == repository.TeamDelegateTool && len(input.TeamRoster) == 0 {
			continue
		}
		if backendegress.IsMemoryToolName(tool) {
			_, toolName, _ := strings.Cut(tool, "/")
			if !memoryPolicy.AllowsMemoryTool(toolName) {
				continue
			}
		}
		filteredTools = append(filteredTools, tool)
	}
	resolved.SelectedTools = filteredTools
	slices.Sort(resolved.SelectedTools)
	resolved.SelectedTools = slices.Compact(resolved.SelectedTools)
	if len(resolved.SelectedTools) > maxEgressTools {
		return nil, status.Error(codes.FailedPrecondition, "remote egress tool snapshot has too many entries")
	}
	selectedToolBytes := 0
	for _, tool := range resolved.SelectedTools {
		if len(tool) > maxEgressToolNameBytes {
			return nil, status.Error(codes.FailedPrecondition, "remote egress tool snapshot contains an oversized name")
		}
		selectedToolBytes += len(tool)
	}
	if selectedToolBytes > maxEgressSelectedToolBytes {
		return nil, status.Error(codes.FailedPrecondition, "remote egress tool snapshot is too large")
	}
	resolved.RemoteMCPServers, err = s.repo.RemoteMCPServersForTools(ctx, resolved.SelectedTools)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "resolve remote MCP egress failed")
	}
	resolved.IntegrationEndpoints, err = s.integrationEndpointResolver(ctx, resolved.SelectedTools)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "resolve integration egress failed")
	}
	if len(resolved.IntegrationEndpoints) > repository.MaxIntegrationEndpoints {
		return nil, status.Error(codes.FailedPrecondition, "too many integration connections; revoke connections or disable integration tools")
	}
	for _, destination := range resolved.IntegrationEndpoints {
		size, sizeErr := repository.IntegrationEndpointEntrySize(destination)
		if sizeErr != nil || size > repository.MaxIntegrationEndpointEntryBytes {
			return nil, status.Error(codes.FailedPrecondition, "integration egress entry is too large; shorten the connection name or disable integration tools")
		}
	}
	if s.webDestinationResolver != nil {
		resolved.WebDestinations, err = s.webDestinationResolver(ctx, resolved.SelectedTools)
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "resolve web egress failed")
		}
	}
	if len(resolved.WebDestinations) > repository.MaxWebDestinations {
		return nil, status.Error(codes.FailedPrecondition, "too many web egress destinations")
	}
	for _, destination := range resolved.WebDestinations {
		size, sizeErr := repository.WebDestinationEntrySize(destination)
		if sizeErr != nil || size > repository.MaxWebDestinationEntryBytes {
			return nil, status.Error(codes.FailedPrecondition, "web egress entry is too large; reduce domain rules or disable web tools")
		}
	}
	if s.webhookEndpointResolver != nil {
		resolved.WebhookEndpoints, err = s.webhookEndpointResolver(ctx, resolved.SelectedTools)
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "resolve webhook egress failed")
		}
	}
	if len(resolved.WebhookEndpoints) > repository.MaxWebhookEndpoints {
		return nil, status.Error(codes.FailedPrecondition, "too many outbound webhooks; revoke webhooks or disable webhook tools")
	}
	for _, destination := range resolved.WebhookEndpoints {
		size, sizeErr := repository.WebhookEndpointEntrySize(destination)
		if sizeErr != nil || size > repository.MaxWebhookEndpointEntryBytes {
			return nil, status.Error(codes.FailedPrecondition, "webhook egress entry is too large; shorten the webhook name or disable webhook tools")
		}
	}
	resolved.A2APeers, err = s.repo.A2APeersForTools(ctx, resolved.SelectedTools)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "resolve A2A peer egress failed")
	}
	if len(resolved.A2APeers) > repository.MaxA2APeerEndpoints {
		return nil, status.Error(codes.FailedPrecondition, "too many A2A peers selected; disable peers or disable A2A tools")
	}
	for _, destination := range resolved.A2APeers {
		size, sizeErr := repository.A2APeerEndpointEntrySize(destination)
		if sizeErr != nil || size > repository.MaxA2APeerEndpointEntryBytes {
			return nil, status.Error(codes.FailedPrecondition, "A2A peer egress entry is too large; shorten the peer name or disable A2A tools")
		}
	}
	if !providerEgress && len(resolved.RemoteMCPServers) == 0 && len(resolved.IntegrationEndpoints) == 0 &&
		len(resolved.WebDestinations) == 0 && len(resolved.WebhookEndpoints) == 0 && len(resolved.A2APeers) == 0 {
		return nil, nil
	}
	// Everything the enqueue will freeze is now known, so the route is rebuilt
	// on it and validated again — and this is the one that decides whether a
	// challenge is issued at all.
	//
	// Two things are added that the first pass could not know. The decision:
	// this run will carry one, of whatever shape, and the worker that executes
	// it has to be able to validate one. A local model calling a remote MCP
	// server or an integration carries exactly the decision a remote model
	// does — the user's tool arguments and results leave the machine either
	// way — so gating on the model's destination let a pre-decision worker look
	// like a home for this run when the dispatch it is queued for will never
	// hand it one. And the tools: the snapshot below is the slice that goes
	// into the signed challenge, so it is the slice validated here rather than
	// a second reading of the registry that could have moved in between.
	//
	// A challenge that goes out is a promise that the run it describes can
	// happen. Where no connected worker can execute it the caller gets the
	// routing refusal — which names what is missing — instead of a consent
	// dialog for a run that would sit in the queue forever.
	route.SelectedTools = resolved.SelectedTools
	route.RemoteEgressDecision = true
	if s.runtime != nil {
		if err := s.runtime.ValidateRouting(ctx, route); err != nil {
			return nil, err
		}
	}
	if providerEgress && !harnessRouted {
		endpoint, parseErr := backendegress.ParseKeyedEndpoint(rawEndpoint)
		if parseErr != nil {
			message := "configured OpenAI endpoint is insecure"
			if routed {
				message = "configured external agent endpoint is insecure"
			}
			return nil, status.Error(codes.FailedPrecondition, message)
		}
		resolved.Endpoint = endpoint.Canonical
		resolved.EndpointHost = endpoint.Host
	}
	resolved.SkillSnapshotFingerprint, resolved.SkillInfo, err = s.repo.EgressSkillSnapshotFingerprint(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "resolve remote egress skill context failed")
	}
	if providerEgress && len(resolved.SkillInfo) > maxEgressSkills {
		return nil, status.Error(codes.FailedPrecondition, "too many enabled skills for remote egress disclosure; disable skills and try again")
	}
	// One read of the vault serves the fingerprint, the applicability decision
	// and the disclosure. Reading it again for any of the three would let a run
	// disclose one persona and bind another.
	resolved.MemorySnapshotFingerprint, resolved.MemorySnapshot, err =
		s.repo.EgressMemorySnapshotFingerprintForRun(ctx, resolved.SelectedTools, repository.MemoryEgressOptions{
			Policy:      memoryPolicy,
			Remote:      providerEgress,
			Destination: resolved.EndpointHost,
		})
	if err != nil {
		return nil, status.Error(codes.Internal, "resolve remote egress memory context failed")
	}
	if providerEgress && backendegress.SelectedToolsIncludeMemory(resolved.SelectedTools) {
		overrideIDs, overrideFP, err := s.repo.RemoteNoteOverrideBinding(ctx, resolved.EndpointHost)
		if err != nil {
			return nil, status.Error(codes.Internal, "resolve remote memory sensitivity overrides failed")
		}
		resolved.HasRemoteNoteOverride = len(overrideIDs) > 0
		resolved.RemoteNoteOverrideFingerprint = overrideFP
	}
	// Memory is applicable when something of the user's own would actually
	// travel: pinned words that survive a trim, or a memory tool whose
	// arguments and results are their notes even when nothing is pinned.
	//
	// External agent runs are included, and that is a deliberate divergence
	// from RecallApplicable. Recall is withheld there because the transcript
	// belongs to a conversation the user pointed elsewhere; the persona is not,
	// because it is how they asked to be spoken to, and they asked it of this
	// conversation.
	resolved.MemoryProfileApplicable = providerEgress &&
		(resolved.MemorySnapshot.Preimage(resolved.SelectedTools).HasPinnedContent() ||
			backendegress.SelectedToolsIncludeMemory(resolved.SelectedTools))
	if providerEgress {
		resolved.DataCategories = []turingv1.EgressDataCategory{
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		}
		if len(resolved.SkillInfo) > 0 {
			resolved.DataCategories = append(resolved.DataCategories,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT)
		}
		if len(stagedAttachments) > 0 {
			resolved.Attachments = stagedAttachments
			bindings := make([]backendegress.AttachmentBinding, len(stagedAttachments))
			for i, att := range stagedAttachments {
				bindings[i] = att.Binding()
			}
			fp, fpErr := backendegress.AttachmentSnapshotFingerprint(bindings)
			if fpErr != nil {
				return nil, status.Error(codes.Internal, "resolve remote egress attachment context failed")
			}
			resolved.AttachmentSnapshotFingerprint = fp
			resolved.ImageAttachmentCount, resolved.AudioAttachmentCount, resolved.FileAttachmentCount = backendegress.CountAttachmentKinds(bindings)
			resolved.DataCategories = append(resolved.DataCategories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_ATTACHMENTS)
			if resolved.ImageAttachmentCount > 0 {
				resolved.DataCategories = append(resolved.DataCategories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_IMAGES)
			}
			if resolved.AudioAttachmentCount > 0 {
				resolved.DataCategories = append(resolved.DataCategories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_AUDIO)
			}
			if resolved.FileAttachmentCount > 0 {
				resolved.DataCategories = append(resolved.DataCategories, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES)
			}
		}
	}
	if resolved.RecallApplicable {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL)
	}
	if resolved.MemoryProfileApplicable {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE)
	}
	if providerEgress && len(resolved.SelectedTools) > 0 {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if harnessRouted && (resolved.AgentHarnessGovernanceMode == backendegress.HarnessGovernanceHarnessManagedDisclosed || resolved.AgentHarnessMCPBridgeEnabled) {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if len(resolved.RemoteMCPServers) > 0 {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
		if s.deferredMCPResultsEnabled && !providerEgress {
			resolved.RemoteMCPDeferredPolling = true
		}
	}
	if len(resolved.IntegrationEndpoints) > 0 || len(resolved.WebhookEndpoints) > 0 {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if len(resolved.WebDestinations) > 0 || len(resolved.A2APeers) > 0 {
		resolved.DataCategories = append(resolved.DataCategories,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	slices.Sort(resolved.DataCategories)
	resolved.DataCategories = slices.Compact(resolved.DataCategories)
	return resolved, nil
}

// egressSelection is the tool set a run's decision freezes: the tools every
// live worker on the route has. A parent offered the team asks the
// team-protocol workers first, since one older worker serving the same model
// would strip team.delegate from the intersection. Only those that can carry
// the decision count: the set is used only when one is issued, and a worker
// too old to validate it could otherwise lend the set a tool no executor of
// the run has. If even they do not name team.delegate, the set is today's,
// and the parent cannot delegate.
func egressSelection(source egressToolSource, route repository.RoutingRequirements, offeredTeam bool) []string {
	if offeredTeam {
		teamRoute := route
		teamRoute.MinimumTeamProtocolVersion = 1
		teamRoute.RemoteEgressDecision = true
		if tools := source.EgressToolNames(teamRoute); slices.Contains(tools, repository.TeamDelegateTool) {
			return tools
		}
	}
	return source.EgressToolNames(route)
}

func egressRequestDigest(input repository.EnqueueUserMessageInput) (string, error) {
	var memCtrl *repository.MemoryControl
	if input.MemoryControl != nil && !input.MemoryControl.IsEmpty() {
		copyCtrl := *input.MemoryControl
		memCtrl = &copyCtrl
	}
	var attachmentIDs []string
	if len(input.AttachmentIDs) > 0 {
		attachmentIDs = append([]string(nil), input.AttachmentIDs...)
		slices.Sort(attachmentIDs)
	}
	canonical, err := json.Marshal(struct {
		Version                        int                       `json:"version"`
		SessionID                      string                    `json:"session_id"`
		Content                        string                    `json:"content"`
		ContentType                    string                    `json:"content_type"`
		AgentID                        string                    `json:"agent_id"`
		ModelProvider                  string                    `json:"model_provider"`
		LocalEngineID                  string                    `json:"local_engine_id,omitempty"`
		RequestedModel                 string                    `json:"requested_model"`
		IdempotencyKey                 string                    `json:"idempotency_key"`
		RequestedTools                 []string                  `json:"requested_tools"`
		RequiredContextTokens          int                       `json:"required_context_tokens"`
		RequiredMaxOutputTokens        int                       `json:"required_max_output_tokens,omitempty"`
		RequiredModalities             []string                  `json:"required_modalities,omitempty"`
		ReasoningEffort                string                    `json:"reasoning_effort,omitempty"`
		MinimumWorkerMaxConcurrentRuns int                       `json:"minimum_worker_max_concurrent_runs"`
		MemoryControl                  *repository.MemoryControl `json:"memory_control,omitempty"`
		AttachmentIDs                  []string                  `json:"attachment_ids,omitempty"`
	}{
		Version: 1, SessionID: input.SessionID, Content: input.Content,
		ContentType: input.ContentType, AgentID: input.AgentID,
		ModelProvider: input.ModelProvider, LocalEngineID: input.LocalEngineID, RequestedModel: input.RequestedModel,
		IdempotencyKey:                 input.IdempotencyKey,
		RequestedTools:                 append([]string(nil), input.RequestedTools...),
		RequiredContextTokens:          input.RequiredContextTokens,
		RequiredMaxOutputTokens:        input.RequiredMaxOutputTokens,
		RequiredModalities:             append([]string(nil), input.RequiredModalities...),
		ReasoningEffort:                input.ReasoningEffort,
		MinimumWorkerMaxConcurrentRuns: input.MinimumWorkerMaxConcurrentRuns,
		MemoryControl:                  memCtrl,
		AttachmentIDs:                  attachmentIDs,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

func (s *Server) signEgressChallenge(payload egressChallengePayload) (string, error) {
	if !validChallengePayload(payload) {
		return "", errors.New("egress challenge payload is invalid")
	}
	canonical, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	if len(canonical) > maxEgressChallengeBytes {
		return "", errors.New("egress challenge payload is too large")
	}
	return backendegress.SignChallenge(s.egress.SigningSecret, egressChallengeDomain, canonical), nil
}

func (s *Server) parseEgressChallenge(token string) (egressChallengePayload, []byte, error) {
	payloadBytes, err := backendegress.OpenChallenge(s.egress.SigningSecret, egressChallengeDomain, token, maxEgressChallengeBytes)
	if err != nil {
		return egressChallengePayload{}, nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(payloadBytes))
	decoder.DisallowUnknownFields()
	var payload egressChallengePayload
	if err := decoder.Decode(&payload); err != nil {
		return egressChallengePayload{}, nil, err
	}
	if err := requireJSONEOF(decoder); err != nil {
		return egressChallengePayload{}, nil, err
	}
	canonical, err := json.Marshal(payload)
	if err != nil || !bytes.Equal(canonical, payloadBytes) || !validChallengePayload(payload) {
		return egressChallengePayload{}, nil, errors.New("challenge payload is not canonical")
	}
	return payload, payloadBytes, nil
}

func validChallengePayload(payload egressChallengePayload) bool {
	if payload.Version != egressChallengeVersion ||
		payload.Nonce == "" || len(payload.Nonce) > maxEgressIDBytes ||
		payload.SessionID == "" || len(payload.SessionID) > maxEgressIDBytes ||
		len(payload.IdempotencyKey) > maxEgressIDBytes ||
		payload.RequestDigest == "" ||
		payload.MemorySnapshotFingerprint == "" ||
		(payload.Provider != "openai_compatible" && payload.Provider != backendegress.LocalProvider) ||
		payload.Model == "" || len(payload.Model) > maxEgressModelBytes ||
		(payload.ExternalAgentID != "" && payload.ExternalCredentialRefHash == "") ||
		(payload.ExternalAgentID == "" && payload.ExternalCredentialRefHash != "") ||
		payload.ExpiresAtUnixNano <= payload.IssuedAtUnixNano ||
		payload.ImageAttachmentCount < 0 ||
		payload.AudioAttachmentCount < 0 ||
		payload.FileAttachmentCount < 0 ||
		len(payload.SelectedTools) > maxEgressTools ||
		!slices.IsSorted(payload.SelectedTools) ||
		!slices.IsSorted(payload.DataCategories) {
		return false
	}
	if payload.AgentHarnessID != "" {
		if payload.Provider != "openai_compatible" ||
			payload.ExternalAgentID != "" || payload.ExternalCredentialRefHash != "" ||
			payload.Endpoint != "" || payload.RemoteMCPDeferredPolling ||
			len(payload.AgentHarnessID) > maxEgressIDBytes ||
			!backendegress.ValidHarnessVendorTransport(payload.AgentHarnessVendor, payload.AgentHarnessTransport) ||
			backendegress.ValidateHarnessProfileID(payload.AgentHarnessProfileID) != nil ||
			!backendegress.ValidHarnessGovernanceMode(payload.AgentHarnessGovernanceMode) ||
			!validHarnessChallengeEndpointHost(payload.AgentHarnessVendor, payload.AgentHarnessProfileID, payload.AgentHarnessTransport, payload.EndpointHost) {
			return false
		}
	} else {
		if payload.AgentHarnessVendor != "" ||
			payload.AgentHarnessTransport != "" ||
			payload.AgentHarnessProfileID != "" ||
			payload.AgentHarnessGovernanceMode != "" ||
			payload.AgentHarnessMCPBridgeEnabled ||
			payload.AgentHarnessEphemeralSession {
			return false
		}
		if payload.Provider == "openai_compatible" {
			if payload.Endpoint == "" || payload.EndpointHost == "" || payload.RemoteMCPDeferredPolling {
				return false
			}
		} else if payload.Endpoint != "" || payload.EndpointHost != "" ||
			payload.ExternalAgentID != "" || payload.ExternalCredentialRefHash != "" ||
			payload.AttachmentSnapshotFingerprint != "" ||
			payload.ImageAttachmentCount != 0 || payload.AudioAttachmentCount != 0 || payload.FileAttachmentCount != 0 ||
			(payload.RemoteMCPDeferredPolling && len(payload.RemoteMCPServers) == 0) ||
			(len(payload.RemoteMCPServers) == 0 && len(payload.IntegrationEndpoints) == 0 &&
				len(payload.WebDestinations) == 0 && len(payload.WebhookEndpoints) == 0 &&
				len(payload.A2APeers) == 0) {
			return false
		}
	}
	for index, category := range payload.DataCategories {
		if category <= int32(turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_UNSPECIFIED) ||
			category > int32(turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES) ||
			(index > 0 && payload.DataCategories[index-1] == category) {
			return false
		}
	}
	selectedToolBytes := 0
	for index, tool := range payload.SelectedTools {
		if tool == "" || len(tool) > maxEgressToolNameBytes ||
			(index > 0 && payload.SelectedTools[index-1] == tool) {
			return false
		}
		selectedToolBytes += len(tool)
	}
	if selectedToolBytes > maxEgressSelectedToolBytes {
		return false
	}
	if payload.Endpoint != "" {
		endpoint, err := backendegress.ParseKeyedEndpoint(payload.Endpoint)
		if err != nil || endpoint.Canonical != payload.Endpoint || endpoint.Host != payload.EndpointHost {
			return false
		}
	}
	for index, destination := range payload.RemoteMCPServers {
		if destination.ServerName == "" ||
			(index > 0 && payload.RemoteMCPServers[index-1].ServerName >= destination.ServerName) {
			return false
		}
		endpoint, err := backendegress.ParseKeyedEndpoint(destination.Endpoint)
		if err != nil || endpoint.Canonical != destination.Endpoint || endpoint.Host != destination.EndpointHost {
			return false
		}
	}
	if len(payload.IntegrationEndpoints) > repository.MaxIntegrationEndpoints {
		return false
	}
	for index, destination := range payload.IntegrationEndpoints {
		if !repository.ValidIntegrationEndpointForTools(destination.Endpoint, destination.EndpointHost, destination.Tools) ||
			destination.ConnectionID == "" || destination.DisplayName == "" || len(destination.Tools) == 0 ||
			!slices.IsSorted(destination.Tools) {
			return false
		}
		if index > 0 {
			previous := payload.IntegrationEndpoints[index-1]
			if previous.Endpoint > destination.Endpoint ||
				(previous.Endpoint == destination.Endpoint && previous.ConnectionID >= destination.ConnectionID) {
				return false
			}
		}
		for toolIndex, tool := range destination.Tools {
			if tool == "" || (toolIndex > 0 && destination.Tools[toolIndex-1] == tool) {
				return false
			}
		}
		size, err := repository.IntegrationEndpointEntrySize(destination)
		if err != nil || size > repository.MaxIntegrationEndpointEntryBytes {
			return false
		}
	}
	if len(payload.WebDestinations) > repository.MaxWebDestinations {
		return false
	}
	for index, destination := range payload.WebDestinations {
		if !repository.ValidWebDestination(destination) {
			return false
		}
		if index > 0 && repository.CompareWebDestination(payload.WebDestinations[index-1], destination) >= 0 {
			return false
		}
		size, err := repository.WebDestinationEntrySize(destination)
		if err != nil || size > repository.MaxWebDestinationEntryBytes {
			return false
		}
	}
	if len(payload.WebhookEndpoints) > repository.MaxWebhookEndpoints {
		return false
	}
	for index, destination := range payload.WebhookEndpoints {
		parsed, err := webhooksign.ParseWebhookURL(destination.Endpoint, false)
		if err != nil || parsed.Canonical != destination.Endpoint || parsed.Host != destination.EndpointHost ||
			destination.WebhookID == "" || destination.Name == "" || destination.DisplayName == "" ||
			len(destination.Tools) == 0 || !slices.IsSorted(destination.Tools) {
			return false
		}
		if index > 0 {
			previous := payload.WebhookEndpoints[index-1]
			if previous.Endpoint > destination.Endpoint ||
				(previous.Endpoint == destination.Endpoint && previous.WebhookID >= destination.WebhookID) {
				return false
			}
		}
		for toolIndex, tool := range destination.Tools {
			if tool == "" || (toolIndex > 0 && destination.Tools[toolIndex-1] == tool) {
				return false
			}
		}
		size, err := repository.WebhookEndpointEntrySize(destination)
		if err != nil || size > repository.MaxWebhookEndpointEntryBytes {
			return false
		}
	}
	if len(payload.A2APeers) > repository.MaxA2APeerEndpoints {
		return false
	}
	for index, destination := range payload.A2APeers {
		if repository.ValidateA2APeerEgress(destination) != nil {
			return false
		}
		if index > 0 {
			previous := payload.A2APeers[index-1]
			if previous.PeerID > destination.PeerID ||
				(previous.PeerID == destination.PeerID && previous.ToolName >= destination.ToolName) {
				return false
			}
		}
	}
	return true
}

func payloadMatchesEgressContext(payload egressChallengePayload, resolved egressContext) bool {
	return payload.Provider == resolved.Provider &&
		payload.Model == resolved.Model &&
		payload.ExternalAgentID == resolved.ExternalAgentID &&
		payload.ExternalCredentialRefHash == resolved.ExternalCredentialRefHash &&
		payload.Endpoint == resolved.Endpoint &&
		payload.EndpointHost == resolved.EndpointHost &&
		payload.SkillSnapshotFingerprint == resolved.SkillSnapshotFingerprint &&
		payload.RecallApplicable == resolved.RecallApplicable &&
		payload.MemoryProfileApplicable == resolved.MemoryProfileApplicable &&
		payload.MemorySnapshotFingerprint == resolved.MemorySnapshotFingerprint &&
		payload.HasRemoteNoteOverride == resolved.HasRemoteNoteOverride &&
		payload.RemoteNoteOverrideFingerprint == resolved.RemoteNoteOverrideFingerprint &&
		payload.AttachmentSnapshotFingerprint == resolved.AttachmentSnapshotFingerprint &&
		payload.ImageAttachmentCount == resolved.ImageAttachmentCount &&
		payload.AudioAttachmentCount == resolved.AudioAttachmentCount &&
		payload.FileAttachmentCount == resolved.FileAttachmentCount &&
		slices.Equal(payload.SelectedTools, resolved.SelectedTools) &&
		slices.Equal(payload.RemoteMCPServers, toChallengeRemoteMCPServers(resolved.RemoteMCPServers)) &&
		payload.RemoteMCPDeferredPolling == resolved.RemoteMCPDeferredPolling &&
		slices.EqualFunc(payload.IntegrationEndpoints, resolved.IntegrationEndpoints, func(left, right repository.IntegrationEndpointEgress) bool {
			return left.Endpoint == right.Endpoint && left.EndpointHost == right.EndpointHost &&
				left.ConnectionID == right.ConnectionID && left.DisplayName == right.DisplayName && slices.Equal(left.Tools, right.Tools)
		}) &&
		slices.EqualFunc(payload.WebDestinations, resolved.WebDestinations, func(left, right repository.WebEgressDestination) bool {
			return left.Kind == right.Kind && left.DisplayName == right.DisplayName &&
				left.Endpoint == right.Endpoint && left.EndpointHost == right.EndpointHost &&
				slices.Equal(left.Tools, right.Tools) &&
				slices.Equal(left.AllowedDomains, right.AllowedDomains) &&
				slices.Equal(left.DeniedDomains, right.DeniedDomains)
		}) &&
		slices.EqualFunc(payload.WebhookEndpoints, resolved.WebhookEndpoints, func(left, right repository.WebhookEndpointEgress) bool {
			return left.WebhookID == right.WebhookID && left.Name == right.Name && left.DisplayName == right.DisplayName &&
				left.Endpoint == right.Endpoint && left.EndpointHost == right.EndpointHost && slices.Equal(left.Tools, right.Tools)
		}) &&
		slices.Equal(payload.A2APeers, resolved.A2APeers) &&
		payload.AgentHarnessID == resolved.AgentHarnessID &&
		payload.AgentHarnessVendor == resolved.AgentHarnessVendor &&
		payload.AgentHarnessTransport == resolved.AgentHarnessTransport &&
		payload.AgentHarnessProfileID == resolved.AgentHarnessProfileID &&
		payload.AgentHarnessGovernanceMode == resolved.AgentHarnessGovernanceMode &&
		payload.AgentHarnessMCPBridgeEnabled == resolved.AgentHarnessMCPBridgeEnabled &&
		payload.AgentHarnessEphemeralSession == resolved.AgentHarnessEphemeralSession &&
		slices.Equal(payload.DataCategories, categoryNumbers(resolved.DataCategories))
}

func validHarnessChallengeEndpointHost(vendor, profileID, transport, endpointHost string) bool {
	base := backendegress.AgentHarnessEndpointHost(vendor, profileID)
	if transport == backendegress.HarnessTransportHTTPACP {
		prefix := base + "@"
		if !strings.HasPrefix(endpointHost, prefix) {
			return false
		}
		return backendegress.ValidateHarnessRemoteEndpointHost(strings.TrimPrefix(endpointHost, prefix)) == nil
	}
	return endpointHost == base
}

func cloneChallengeIntegrationEndpoints(destinations []repository.IntegrationEndpointEgress) []repository.IntegrationEndpointEgress {
	result := make([]repository.IntegrationEndpointEgress, len(destinations))
	for index := range destinations {
		result[index] = destinations[index]
		result[index].Tools = append([]string{}, destinations[index].Tools...)
	}
	return result
}

func cloneChallengeWebhookEndpoints(destinations []repository.WebhookEndpointEgress) []repository.WebhookEndpointEgress {
	result := make([]repository.WebhookEndpointEgress, len(destinations))
	for index := range destinations {
		result[index] = destinations[index]
		result[index].Tools = append([]string{}, destinations[index].Tools...)
	}
	return result
}

func categoryNumbers(categories []turingv1.EgressDataCategory) []int32 {
	values := make([]int32, len(categories))
	for index, category := range categories {
		values[index] = int32(category)
	}
	return values
}

func storageCategoryNames(categories []int32) []string {
	values := make([]string, len(categories))
	for index, category := range categories {
		values[index] = turingv1.EgressDataCategory(category).String()
	}
	return values
}

func providerToProto(provider string) turingv1.ModelProvider {
	if provider == "openai_compatible" {
		return turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE
	}
	if provider == backendegress.LocalProvider {
		return turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA
	}
	return turingv1.ModelProvider_MODEL_PROVIDER_UNSPECIFIED
}

func toChallengeRemoteMCPServers(destinations []repository.RemoteMCPServerEgress) []remoteMCPChallengeDestination {
	result := make([]remoteMCPChallengeDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = remoteMCPChallengeDestination{
			ServerName:   destination.ServerName,
			Endpoint:     destination.Endpoint,
			EndpointHost: destination.EndpointHost,
		}
	}
	return result
}

func fromChallengeRemoteMCPServers(destinations []remoteMCPChallengeDestination) []repository.RemoteMCPServerEgress {
	result := make([]repository.RemoteMCPServerEgress, len(destinations))
	for index, destination := range destinations {
		result[index] = repository.RemoteMCPServerEgress{
			ServerName:   destination.ServerName,
			Endpoint:     destination.Endpoint,
			EndpointHost: destination.EndpointHost,
		}
	}
	return result
}

func toProtoSkillEgressDisclosures(skills []repository.SkillEgressInfo) []*turingv1.SkillEgressDisclosure {
	result := make([]*turingv1.SkillEgressDisclosure, len(skills))
	for index, skill := range skills {
		result[index] = &turingv1.SkillEgressDisclosure{
			SkillId: skill.SkillID, DisplayName: skill.DisplayName,
			BodyMayBeSent: skill.BodyMayBeSent,
		}
	}
	return result
}

func requireJSONEOF(decoder *json.Decoder) error {
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("trailing JSON value")
		}
		return err
	}
	return nil
}
