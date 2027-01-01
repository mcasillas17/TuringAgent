package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// BeliefToolEgressDisclosure builds the canonical MEM-017 disclosure row for
// accepted beliefs reachable via memory tools, shared by direct remote chats
// and remote-model specialist tasks so both present the exact same contract.
func BeliefToolEgressDisclosure(hasRemoteNoteOverride bool) *turingv1.MemoryEgressDisclosure {
	title := "Accepted memory reachable by the memory tools"
	sensitivity := turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK
	if hasRemoteNoteOverride {
		title = "Accepted memory reachable by the memory tools (includes local_only override)"
		sensitivity = turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	}
	return &turingv1.MemoryEgressDisclosure{
		NoteId:        memoryfiles.BeliefsDirName,
		Title:         title,
		VaultPath:     memoryfiles.BeliefsDirName,
		Tier:          turingv1.MemoryTier_MEMORY_TIER_BELIEF,
		BodyMayBeSent: true,
		Sensitivity:   sensitivity,
	}
}

const (
	GitHubIntegrationEndpoint        = backendegress.GitHubIntegrationEndpoint
	GitHubIntegrationEndpointHost    = backendegress.GitHubIntegrationEndpointHost
	GmailIntegrationEndpoint         = backendegress.GmailIntegrationEndpoint
	GmailIntegrationEndpointHost     = backendegress.GmailIntegrationEndpointHost
	GCalIntegrationEndpoint          = backendegress.GCalIntegrationEndpoint
	GCalIntegrationEndpointHost      = backendegress.GCalIntegrationEndpointHost
	GDriveIntegrationEndpoint        = backendegress.GDriveIntegrationEndpoint
	GDriveIntegrationEndpointHost    = backendegress.GDriveIntegrationEndpointHost
	NotionIntegrationEndpoint        = backendegress.NotionIntegrationEndpoint
	NotionIntegrationEndpointHost    = backendegress.NotionIntegrationEndpointHost
	M365IntegrationEndpoint          = backendegress.M365IntegrationEndpoint
	M365IntegrationEndpointHost      = backendegress.M365IntegrationEndpointHost
	SlackIntegrationEndpoint         = backendegress.SlackIntegrationEndpoint
	SlackIntegrationEndpointHost     = backendegress.SlackIntegrationEndpointHost
	DefaultIMAPTLSPort               = backendegress.DefaultIMAPTLSPort
	MaxIntegrationEndpoints          = 16
	MaxIntegrationEndpointEntryBytes = 768
	maxIntegrationDisplayNameRunes   = 64
	MaxWebDestinations               = backendegress.MaxWebDestinations
	MaxWebDestinationEntryBytes      = backendegress.MaxWebDestinationEntryBytes
	MaxWebhookEndpoints              = 16
	MaxWebhookEndpointEntryBytes     = 1024
)

type IntegrationEndpointEgress struct {
	Endpoint     string   `json:"endpoint"`
	EndpointHost string   `json:"endpoint_host"`
	ConnectionID string   `json:"connection_id"`
	DisplayName  string   `json:"display_name"`
	Tools        []string `json:"tools"`
}

type WebEgressDestination struct {
	Kind           string   `json:"kind"`
	DisplayName    string   `json:"display_name"`
	Endpoint       string   `json:"endpoint"`
	EndpointHost   string   `json:"endpoint_host"`
	Tools          []string `json:"tools"`
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	DeniedDomains  []string `json:"denied_domains,omitempty"`
}

func WebDestinationEntrySize(entry WebEgressDestination) (int, error) {
	encoded, err := json.Marshal(entry)
	return len(encoded), err
}

type WebhookEndpointEgress struct {
	WebhookID    string   `json:"webhook_id"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"display_name"`
	Endpoint     string   `json:"endpoint"`
	EndpointHost string   `json:"endpoint_host"`
	Tools        []string `json:"tools"`
}

func WebhookEndpointEntrySize(entry WebhookEndpointEgress) (int, error) {
	encoded, err := json.Marshal(entry)
	return len(encoded), err
}

type SkillEgressInfo struct {
	SkillID       string
	DisplayName   string
	BodyMayBeSent bool
}

func IntegrationEndpointEntrySize(entry IntegrationEndpointEgress) (int, error) {
	encoded, err := json.Marshal(entry)
	return len(encoded), err
}

const RunEgressDecisionVersion = backendegress.DecisionVersion

var (
	ErrRemoteEgressConsentRequired  = errors.New("remote run requires an egress decision")
	ErrLocalEgressDecisionForbidden = errors.New("local run must not carry an egress decision")
	ErrEgressChallengeAlreadyUsed   = errors.New("egress challenge was already used")
	ErrEgressDecisionInvalid        = errors.New("egress decision is invalid")
	ErrEgressSkillSnapshotChanged   = fmt.Errorf("egress skill snapshot changed: %w", ErrEgressDecisionInvalid)
	// ErrEgressMemorySnapshotChanged sits beside the skill sentinel and wraps
	// the same generic invalidity, because a vault edited between consent and
	// send is a decision that no longer describes what would be sent. It is
	// distinguishable so the caller can say which of the two moved: "your
	// persona changed" is actionable, "the egress decision is invalid" is not.
	ErrEgressMemorySnapshotChanged = fmt.Errorf("egress memory snapshot changed: %w", ErrEgressDecisionInvalid)
)

var validEgressDataCategories = map[string]int{
	"EGRESS_DATA_CATEGORY_CURRENT_MESSAGE":      1,
	"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY": 2,
	"EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL": 3,
	"EGRESS_DATA_CATEGORY_MEMORY_PROFILE":       4,
	"EGRESS_DATA_CATEGORY_SKILL_CONTENT":        5,
	"EGRESS_DATA_CATEGORY_TOOL_SCHEMAS":         6,
	"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS":       7,
	"EGRESS_DATA_CATEGORY_TOOL_RESULTS":         8,
	"EGRESS_DATA_CATEGORY_ATTACHMENTS":          9,
	"EGRESS_DATA_CATEGORY_IMAGES":               10,
	"EGRESS_DATA_CATEGORY_AUDIO":                11,
	"EGRESS_DATA_CATEGORY_FILES":                12,
}

type PendingEgressDecision struct {
	Version                       int
	ChallengeNonce                string
	ChallengeFingerprint          string
	RequestDigest                 string
	Provider                      string
	Model                         string
	ExternalAgentID               string
	ExternalCredentialRefHash     string
	Endpoint                      string
	EndpointHost                  string
	DataCategories                []string
	SelectedTools                 []string
	SkillSnapshotFingerprint      string
	RecallApplicable              bool
	MemoryProfileApplicable       bool
	MemorySnapshotFingerprint     string
	RemoteNoteOverrideFingerprint string
	AttachmentSnapshotFingerprint string
	ImageAttachmentCount          int
	AudioAttachmentCount          int
	FileAttachmentCount           int
	ConsentGrantedAt              string
	RemoteMCPServers              []RemoteMCPServerEgress
	RemoteMCPDeferredPolling      bool
	IntegrationEndpoints          []IntegrationEndpointEgress
	WebDestinations               []WebEgressDestination
	WebhookEndpoints              []WebhookEndpointEgress
	A2APeers                      []A2APeerEgress
	AgentHarnessID                string
	AgentHarnessVendor            string
	AgentHarnessTransport         string
	AgentHarnessProfileID         string
	AgentHarnessGovernanceMode    string
	AgentHarnessMCPBridgeEnabled  bool
	AgentHarnessEphemeralSession  bool
}

type RunEgressDecision struct {
	DecisionID                    string                      `json:"decisionId"`
	RunID                         string                      `json:"runId"`
	Version                       int                         `json:"version"`
	ChallengeNonce                string                      `json:"challengeNonce"`
	ChallengeFingerprint          string                      `json:"challengeFingerprint"`
	RequestDigest                 string                      `json:"requestDigest"`
	Provider                      string                      `json:"provider"`
	Model                         string                      `json:"model"`
	ExternalAgentID               string                      `json:"externalAgentId,omitempty"`
	ExternalCredentialRefHash     string                      `json:"externalCredentialRefHash,omitempty"`
	Endpoint                      string                      `json:"endpoint"`
	EndpointHost                  string                      `json:"endpointHost"`
	DataCategories                []string                    `json:"dataCategories"`
	SelectedTools                 []string                    `json:"selectedTools"`
	SkillSnapshotFingerprint      string                      `json:"skillSnapshotFingerprint"`
	RecallApplicable              bool                        `json:"recallApplicable"`
	MemoryProfileApplicable       bool                        `json:"memoryProfileApplicable"`
	MemorySnapshotFingerprint     string                      `json:"memorySnapshotFingerprint"`
	AttachmentSnapshotFingerprint string                      `json:"attachmentSnapshotFingerprint,omitempty"`
	ImageAttachmentCount          int                         `json:"imageAttachmentCount,omitempty"`
	AudioAttachmentCount          int                         `json:"audioAttachmentCount,omitempty"`
	FileAttachmentCount           int                         `json:"fileAttachmentCount,omitempty"`
	ConsentGrantedAt              string                      `json:"consentGrantedAt"`
	RemoteMCPServers              []RemoteMCPServerEgress     `json:"remoteMcpServers"`
	RemoteMCPDeferredPolling      bool                        `json:"remoteMcpDeferredPolling,omitempty"`
	IntegrationEndpoints          []IntegrationEndpointEgress `json:"integrationEndpoints"`
	WebDestinations               []WebEgressDestination      `json:"webDestinations,omitempty"`
	WebhookEndpoints              []WebhookEndpointEgress     `json:"webhookEndpoints,omitempty"`
	A2APeers                      []A2APeerEgress             `json:"a2aPeers"`
	AgentHarnessID                string                      `json:"agentHarnessId,omitempty"`
	AgentHarnessVendor            string                      `json:"agentHarnessVendor,omitempty"`
	AgentHarnessTransport         string                      `json:"agentHarnessTransport,omitempty"`
	AgentHarnessProfileID         string                      `json:"agentHarnessProfileId,omitempty"`
	AgentHarnessGovernanceMode    string                      `json:"agentHarnessGovernanceMode,omitempty"`
	AgentHarnessMCPBridgeEnabled  bool                        `json:"agentHarnessMcpBridgeEnabled,omitempty"`
	AgentHarnessEphemeralSession  bool                        `json:"agentHarnessEphemeralSession,omitempty"`
}

func normalizePendingEgressDecision(input *PendingEgressDecision) (*PendingEgressDecision, error) {
	if input == nil {
		return nil, nil
	}
	normalized := *input
	normalized.DataCategories = append([]string(nil), input.DataCategories...)
	normalized.SelectedTools = append([]string(nil), input.SelectedTools...)
	normalized.RemoteMCPServers = append([]RemoteMCPServerEgress{}, input.RemoteMCPServers...)
	normalized.IntegrationEndpoints = cloneIntegrationEndpoints(input.IntegrationEndpoints)
	normalized.WebDestinations = CloneWebDestinations(input.WebDestinations)
	normalized.WebhookEndpoints = cloneWebhookEndpoints(input.WebhookEndpoints)
	normalized.A2APeers = cloneA2APeerEgress(input.A2APeers)
	slices.Sort(normalized.SelectedTools)
	slices.SortFunc(normalized.RemoteMCPServers, func(left, right RemoteMCPServerEgress) int {
		return strings.Compare(left.ServerName, right.ServerName)
	})
	sortIntegrationEndpoints(normalized.IntegrationEndpoints)
	SortWebDestinations(normalized.WebDestinations)
	sortWebhookEndpoints(normalized.WebhookEndpoints)
	sortA2APeerEgress(normalized.A2APeers)
	if normalized.Version != RunEgressDecisionVersion ||
		normalized.ChallengeNonce == "" ||
		normalized.ChallengeFingerprint == "" ||
		normalized.RequestDigest == "" ||
		(normalized.Provider != "openai_compatible" && normalized.Provider != backendegress.LocalProvider) ||
		normalized.Model == "" ||
		(normalized.ExternalAgentID != "" && normalized.ExternalCredentialRefHash == "") ||
		(normalized.ExternalAgentID == "" && normalized.ExternalCredentialRefHash != "") ||
		normalized.SkillSnapshotFingerprint == "" ||
		normalized.MemorySnapshotFingerprint == "" ||
		normalized.ImageAttachmentCount < 0 ||
		normalized.AudioAttachmentCount < 0 ||
		normalized.FileAttachmentCount < 0 ||
		normalized.ConsentGrantedAt == "" ||
		hasEmptyOrDuplicate(normalized.SelectedTools) {
		return nil, ErrEgressDecisionInvalid
	}
	if normalized.AgentHarnessID != "" {
		if normalized.Provider != "openai_compatible" ||
			normalized.ExternalAgentID != "" || normalized.ExternalCredentialRefHash != "" ||
			normalized.Endpoint != "" ||
			!backendegress.ValidHarnessVendorTransport(normalized.AgentHarnessVendor, normalized.AgentHarnessTransport) ||
			backendegress.ValidateHarnessProfileID(normalized.AgentHarnessProfileID) != nil ||
			!backendegress.ValidHarnessGovernanceMode(normalized.AgentHarnessGovernanceMode) ||
			!validAgentHarnessEndpointHost(normalized.AgentHarnessVendor, normalized.AgentHarnessProfileID, normalized.AgentHarnessTransport, normalized.EndpointHost) ||
			normalized.RemoteMCPDeferredPolling {
			return nil, ErrEgressDecisionInvalid
		}
	} else {
		if normalized.AgentHarnessVendor != "" ||
			normalized.AgentHarnessTransport != "" ||
			normalized.AgentHarnessProfileID != "" ||
			normalized.AgentHarnessGovernanceMode != "" ||
			normalized.AgentHarnessMCPBridgeEnabled ||
			normalized.AgentHarnessEphemeralSession {
			return nil, ErrEgressDecisionInvalid
		}
		if normalized.Provider == "openai_compatible" {
			if normalized.Endpoint == "" || normalized.EndpointHost == "" {
				return nil, ErrEgressDecisionInvalid
			}
		} else if normalized.Endpoint != "" || normalized.EndpointHost != "" ||
			normalized.ExternalAgentID != "" || normalized.ExternalCredentialRefHash != "" ||
			(len(normalized.RemoteMCPServers) == 0 && len(normalized.IntegrationEndpoints) == 0 &&
				len(normalized.WebDestinations) == 0 && len(normalized.WebhookEndpoints) == 0 &&
				len(normalized.A2APeers) == 0) {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if len(normalized.DataCategories) == 0 {
		return nil, ErrEgressDecisionInvalid
	}
	previousCategory := 0
	for _, category := range normalized.DataCategories {
		order, ok := validEgressDataCategories[category]
		if !ok || order <= previousCategory {
			return nil, ErrEgressDecisionInvalid
		}
		previousCategory = order
	}
	if normalized.Endpoint != "" {
		endpoint, err := backendegress.ParseKeyedEndpoint(normalized.Endpoint)
		if err != nil ||
			endpoint.Canonical != normalized.Endpoint ||
			endpoint.Host != normalized.EndpointHost {
			return nil, ErrEgressDecisionInvalid
		}
	}
	for index, destination := range normalized.RemoteMCPServers {
		if destination.ServerName == "" ||
			(index > 0 && normalized.RemoteMCPServers[index-1].ServerName == destination.ServerName) {
			return nil, ErrEgressDecisionInvalid
		}
		endpoint, err := backendegress.ParseKeyedEndpoint(destination.Endpoint)
		if err != nil ||
			endpoint.Canonical != destination.Endpoint ||
			endpoint.Host != destination.EndpointHost {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if len(normalized.IntegrationEndpoints) > MaxIntegrationEndpoints {
		return nil, ErrEgressDecisionInvalid
	}
	for index, destination := range normalized.IntegrationEndpoints {
		if !validIntegrationEndpoint(destination) ||
			(index > 0 && compareIntegrationEndpoint(normalized.IntegrationEndpoints[index-1], destination) >= 0) {
			return nil, ErrEgressDecisionInvalid
		}
		size, err := IntegrationEndpointEntrySize(destination)
		if err != nil || size > MaxIntegrationEndpointEntryBytes {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if len(normalized.WebDestinations) > MaxWebDestinations {
		return nil, ErrEgressDecisionInvalid
	}
	for index, destination := range normalized.WebDestinations {
		if !ValidWebDestination(destination) ||
			(index > 0 && CompareWebDestination(normalized.WebDestinations[index-1], destination) >= 0) {
			return nil, ErrEgressDecisionInvalid
		}
		size, err := WebDestinationEntrySize(destination)
		if err != nil || size > MaxWebDestinationEntryBytes {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if len(normalized.WebhookEndpoints) > MaxWebhookEndpoints {
		return nil, ErrEgressDecisionInvalid
	}
	for index, destination := range normalized.WebhookEndpoints {
		if !validWebhookEndpoint(destination) ||
			(index > 0 && compareWebhookEndpoint(normalized.WebhookEndpoints[index-1], destination) >= 0) {
			return nil, ErrEgressDecisionInvalid
		}
		size, err := WebhookEndpointEntrySize(destination)
		if err != nil || size > MaxWebhookEndpointEntryBytes {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if len(normalized.A2APeers) > MaxA2APeerEndpoints {
		return nil, ErrEgressDecisionInvalid
	}
	for index, destination := range normalized.A2APeers {
		if ValidateA2APeerEgress(destination) != nil ||
			(index > 0 && compareA2APeerEgress(normalized.A2APeers[index-1], destination) >= 0) {
			return nil, ErrEgressDecisionInvalid
		}
	}
	if _, err := time.Parse(time.RFC3339Nano, normalized.ConsentGrantedAt); err != nil {
		return nil, ErrEgressDecisionInvalid
	}
	return &normalized, nil
}

func validAgentHarnessEndpointHost(vendor, profileID, transport, endpointHost string) bool {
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

func hasEmptyOrDuplicate(values []string) bool {
	for index, value := range values {
		if strings.TrimSpace(value) == "" || (index > 0 && values[index-1] == value) {
			return true
		}
	}
	return false
}

func clonePendingEgressDecision(input *PendingEgressDecision) *PendingEgressDecision {
	if input == nil {
		return nil
	}
	cloned := *input
	cloned.DataCategories = append([]string(nil), input.DataCategories...)
	cloned.SelectedTools = append([]string(nil), input.SelectedTools...)
	cloned.RemoteMCPServers = append([]RemoteMCPServerEgress{}, input.RemoteMCPServers...)
	cloned.IntegrationEndpoints = cloneIntegrationEndpoints(input.IntegrationEndpoints)
	cloned.WebDestinations = CloneWebDestinations(input.WebDestinations)
	cloned.WebhookEndpoints = cloneWebhookEndpoints(input.WebhookEndpoints)
	cloned.A2APeers = cloneA2APeerEgress(input.A2APeers)
	slices.Sort(cloned.SelectedTools)
	slices.SortFunc(cloned.RemoteMCPServers, func(left, right RemoteMCPServerEgress) int {
		return strings.Compare(left.ServerName, right.ServerName)
	})
	sortIntegrationEndpoints(cloned.IntegrationEndpoints)
	SortWebDestinations(cloned.WebDestinations)
	sortWebhookEndpoints(cloned.WebhookEndpoints)
	sortA2APeerEgress(cloned.A2APeers)
	return &cloned
}

func egressDecisionSelectedTools(decision *PendingEgressDecision, fallback []string) []string {
	if decision != nil {
		return append([]string(nil), decision.SelectedTools...)
	}
	selected := append([]string(nil), fallback...)
	slices.Sort(selected)
	return slices.Compact(selected)
}

func skillSnapshotFingerprint(snapshots []SkillSnapshot) (string, error) {
	canonical := make([]backendegress.SkillSnapshot, len(snapshots))
	for index, snapshot := range snapshots {
		instructions := snapshot.Body
		if instructions == "" {
			instructions = snapshot.Instructions
		}
		canonical[index] = backendegress.SkillSnapshot{
			SkillID: snapshot.SkillID, Name: snapshot.Name,
			Description: snapshot.Description, Category: snapshot.Category,
			Instructions: instructions, References: snapshot.References,
			Withheld:            snapshot.Withheld,
			MissingCapabilities: snapshot.MissingCapabilities,
		}
	}
	return backendegress.SkillSnapshotFingerprint(canonical)
}

func (r *Repository) EgressSkillSnapshotFingerprint(ctx context.Context) (string, []SkillEgressInfo, error) {
	// go-sqlite3 does not enforce TxOptions.ReadOnly; the no-write guarantee is
	// provided by enabledSkillSnapshotsReadOnlyTx and its regression tests.
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = tx.Rollback() }()
	snapshots, err := r.enabledSkillSnapshotsReadOnlyTx(ctx, tx)
	if err != nil {
		return "", nil, err
	}
	fingerprint, err := skillSnapshotFingerprint(snapshots)
	if err != nil {
		return "", nil, err
	}
	info := make([]SkillEgressInfo, len(snapshots))
	for index, snapshot := range snapshots {
		info[index] = SkillEgressInfo{
			SkillID:       snapshot.SkillID,
			DisplayName:   backendegress.SanitizeSkillDisplayName(snapshot.Name, snapshot.SkillID),
			BodyMayBeSent: !snapshot.Withheld,
		}
	}
	if err := tx.Commit(); err != nil {
		return "", nil, err
	}
	return fingerprint, info, nil
}

func insertRunEgressDecisionTx(ctx context.Context, tx *sql.Tx, runID string, pending *PendingEgressDecision) (RunEgressDecision, error) {
	categoriesJSON, err := json.Marshal(pending.DataCategories)
	if err != nil {
		return RunEgressDecision{}, err
	}
	toolsJSON, err := json.Marshal(pending.SelectedTools)
	if err != nil {
		return RunEgressDecision{}, err
	}
	remoteMCPServersJSON, err := json.Marshal(pending.RemoteMCPServers)
	if err != nil {
		return RunEgressDecision{}, err
	}
	integrationEndpointsJSON, err := json.Marshal(pending.IntegrationEndpoints)
	if err != nil {
		return RunEgressDecision{}, err
	}
	webDestinations := CloneWebDestinations(pending.WebDestinations)
	if webDestinations == nil {
		webDestinations = []WebEgressDestination{}
	}
	webDestinationsJSON, err := json.Marshal(webDestinations)
	if err != nil {
		return RunEgressDecision{}, err
	}
	webhookEndpoints := cloneWebhookEndpoints(pending.WebhookEndpoints)
	webhookEndpointsJSON, err := json.Marshal(webhookEndpoints)
	if err != nil {
		return RunEgressDecision{}, err
	}
	a2aPeers := cloneA2APeerEgress(pending.A2APeers)
	a2aPeersJSON, err := json.Marshal(a2aPeers)
	if err != nil {
		return RunEgressDecision{}, err
	}
	decision := RunEgressDecision{
		DecisionID:                    ids.New("egress"),
		RunID:                         runID,
		Version:                       pending.Version,
		ChallengeNonce:                pending.ChallengeNonce,
		ChallengeFingerprint:          pending.ChallengeFingerprint,
		RequestDigest:                 pending.RequestDigest,
		Provider:                      pending.Provider,
		Model:                         pending.Model,
		ExternalAgentID:               pending.ExternalAgentID,
		ExternalCredentialRefHash:     pending.ExternalCredentialRefHash,
		Endpoint:                      pending.Endpoint,
		EndpointHost:                  pending.EndpointHost,
		DataCategories:                append([]string(nil), pending.DataCategories...),
		SelectedTools:                 append([]string(nil), pending.SelectedTools...),
		SkillSnapshotFingerprint:      pending.SkillSnapshotFingerprint,
		RecallApplicable:              pending.RecallApplicable,
		MemoryProfileApplicable:       pending.MemoryProfileApplicable,
		MemorySnapshotFingerprint:     pending.MemorySnapshotFingerprint,
		AttachmentSnapshotFingerprint: pending.AttachmentSnapshotFingerprint,
		ImageAttachmentCount:          pending.ImageAttachmentCount,
		AudioAttachmentCount:          pending.AudioAttachmentCount,
		FileAttachmentCount:           pending.FileAttachmentCount,
		ConsentGrantedAt:              pending.ConsentGrantedAt,
		RemoteMCPServers:              append([]RemoteMCPServerEgress{}, pending.RemoteMCPServers...),
		RemoteMCPDeferredPolling:      pending.RemoteMCPDeferredPolling,
		IntegrationEndpoints:          cloneIntegrationEndpoints(pending.IntegrationEndpoints),
		WebDestinations:               webDestinations,
		WebhookEndpoints:              webhookEndpoints,
		A2APeers:                      a2aPeers,
		AgentHarnessID:                pending.AgentHarnessID,
		AgentHarnessVendor:            pending.AgentHarnessVendor,
		AgentHarnessTransport:         pending.AgentHarnessTransport,
		AgentHarnessProfileID:         pending.AgentHarnessProfileID,
		AgentHarnessGovernanceMode:    pending.AgentHarnessGovernanceMode,
		AgentHarnessMCPBridgeEnabled:  pending.AgentHarnessMCPBridgeEnabled,
		AgentHarnessEphemeralSession:  pending.AgentHarnessEphemeralSession,
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce,
			challenge_fingerprint, request_digest, provider, model_name, external_agent_id,
			external_credential_ref_hash,
			endpoint, endpoint_host, data_categories_json, selected_tools_json,
			skill_snapshot_fingerprint, recall_applicable,
			memory_profile_applicable, consent_granted_at, remote_mcp_servers_json,
			integration_endpoints_json, memory_snapshot_fingerprint, web_destinations_json,
			webhook_endpoints_json, a2a_peers_json, remote_mcp_deferred_polling,
			attachment_snapshot_fingerprint, image_attachment_count, audio_attachment_count, file_attachment_count,
			agent_harness_id, agent_harness_vendor, agent_harness_transport,
			agent_harness_profile_id, agent_harness_governance_mode,
			agent_harness_mcp_bridge_enabled, agent_harness_ephemeral_session
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		decision.DecisionID,
		decision.Version,
		decision.RunID,
		decision.ChallengeNonce,
		decision.ChallengeFingerprint,
		decision.RequestDigest,
		decision.Provider,
		decision.Model,
		nullableText(decision.ExternalAgentID),
		decision.ExternalCredentialRefHash,
		decision.Endpoint,
		decision.EndpointHost,
		string(categoriesJSON),
		string(toolsJSON),
		decision.SkillSnapshotFingerprint,
		decision.RecallApplicable,
		decision.MemoryProfileApplicable,
		decision.ConsentGrantedAt,
		string(remoteMCPServersJSON),
		string(integrationEndpointsJSON),
		decision.MemorySnapshotFingerprint,
		string(webDestinationsJSON),
		string(webhookEndpointsJSON),
		string(a2aPeersJSON),
		decision.RemoteMCPDeferredPolling,
		decision.AttachmentSnapshotFingerprint,
		decision.ImageAttachmentCount,
		decision.AudioAttachmentCount,
		decision.FileAttachmentCount,
		decision.AgentHarnessID,
		decision.AgentHarnessVendor,
		decision.AgentHarnessTransport,
		decision.AgentHarnessProfileID,
		decision.AgentHarnessGovernanceMode,
		boolToInt(decision.AgentHarnessMCPBridgeEnabled),
		boolToInt(decision.AgentHarnessEphemeralSession),
	)
	if err != nil {
		if isUniqueViolation(err) &&
			strings.Contains(err.Error(), "run_egress_decisions.challenge_nonce") {
			return RunEgressDecision{}, ErrEgressChallengeAlreadyUsed
		}
		return RunEgressDecision{}, err
	}
	return decision, nil
}

func (r *Repository) GetRunEgressDecision(ctx context.Context, runID string) (RunEgressDecision, error) {
	return getRunEgressDecision(ctx, r.db, runID)
}

func getRunEgressDecision(ctx context.Context, q rowQuerier, runID string) (RunEgressDecision, error) {
	var decision RunEgressDecision
	var externalAgentID sql.NullString
	var agentHarnessMCPBridge, agentHarnessEphemeral int
	var categoriesJSON, toolsJSON, remoteMCPServersJSON, integrationEndpointsJSON, webDestinationsJSON, webhookEndpointsJSON, a2aPeersJSON string
	err := q.QueryRowContext(ctx, `
		SELECT decision_id, run_id, decision_version, challenge_nonce,
			challenge_fingerprint, request_digest, provider, model_name, external_agent_id,
			external_credential_ref_hash,
			endpoint, endpoint_host, data_categories_json, selected_tools_json,
			skill_snapshot_fingerprint, recall_applicable,
			memory_profile_applicable, consent_granted_at, remote_mcp_servers_json,
			integration_endpoints_json, memory_snapshot_fingerprint, web_destinations_json,
			webhook_endpoints_json, a2a_peers_json, remote_mcp_deferred_polling,
			attachment_snapshot_fingerprint, image_attachment_count, audio_attachment_count, file_attachment_count,
			agent_harness_id, agent_harness_vendor, agent_harness_transport,
			agent_harness_profile_id, agent_harness_governance_mode,
			agent_harness_mcp_bridge_enabled, agent_harness_ephemeral_session
		FROM run_egress_decisions
		WHERE run_id = ?
	`, runID).Scan(
		&decision.DecisionID,
		&decision.RunID,
		&decision.Version,
		&decision.ChallengeNonce,
		&decision.ChallengeFingerprint,
		&decision.RequestDigest,
		&decision.Provider,
		&decision.Model,
		&externalAgentID,
		&decision.ExternalCredentialRefHash,
		&decision.Endpoint,
		&decision.EndpointHost,
		&categoriesJSON,
		&toolsJSON,
		&decision.SkillSnapshotFingerprint,
		&decision.RecallApplicable,
		&decision.MemoryProfileApplicable,
		&decision.ConsentGrantedAt,
		&remoteMCPServersJSON,
		&integrationEndpointsJSON,
		&decision.MemorySnapshotFingerprint,
		&webDestinationsJSON,
		&webhookEndpointsJSON,
		&a2aPeersJSON,
		&decision.RemoteMCPDeferredPolling,
		&decision.AttachmentSnapshotFingerprint,
		&decision.ImageAttachmentCount,
		&decision.AudioAttachmentCount,
		&decision.FileAttachmentCount,
		&decision.AgentHarnessID,
		&decision.AgentHarnessVendor,
		&decision.AgentHarnessTransport,
		&decision.AgentHarnessProfileID,
		&decision.AgentHarnessGovernanceMode,
		&agentHarnessMCPBridge,
		&agentHarnessEphemeral,
	)
	if err != nil {
		return RunEgressDecision{}, err
	}
	decision.AgentHarnessMCPBridgeEnabled = agentHarnessMCPBridge != 0
	decision.AgentHarnessEphemeralSession = agentHarnessEphemeral != 0

	if externalAgentID.Valid {
		decision.ExternalAgentID = externalAgentID.String
	}
	if err := json.Unmarshal([]byte(categoriesJSON), &decision.DataCategories); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(toolsJSON), &decision.SelectedTools); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(remoteMCPServersJSON), &decision.RemoteMCPServers); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(integrationEndpointsJSON), &decision.IntegrationEndpoints); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(webDestinationsJSON), &decision.WebDestinations); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(webhookEndpointsJSON), &decision.WebhookEndpoints); err != nil {
		return RunEgressDecision{}, err
	}
	if err := json.Unmarshal([]byte(a2aPeersJSON), &decision.A2APeers); err != nil {
		return RunEgressDecision{}, err
	}
	return decision, nil
}

// RunAllowsWeb verifies that the run carries a persisted egress decision
// authorizing the named web tool, its current endpoint (for web.search), and
// its exact domain allowlist/denylist (for web.fetch).
func (r *Repository) RunAllowsWeb(ctx context.Context, runID, kind, endpoint, toolName string, allowedDomains, deniedDomains []string) (bool, error) {
	decision, err := r.GetRunEgressDecision(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !slices.Contains(decision.SelectedTools, backendegress.WebServerName+"/"+toolName) ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
		return false, nil
	}
	for _, destination := range decision.WebDestinations {
		if destination.Kind == kind &&
			destination.Endpoint == endpoint &&
			slices.Contains(destination.Tools, toolName) &&
			slices.Equal(destination.AllowedDomains, allowedDomains) &&
			slices.Equal(destination.DeniedDomains, deniedDomains) {
			return true, nil
		}
	}
	return false, nil
}

func (r *Repository) RunAllowsIntegration(ctx context.Context, runID, endpoint, connectionID, toolName string) (bool, error) {
	decision, err := r.GetRunEgressDecision(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !slices.Contains(decision.SelectedTools, "integrations/"+toolName) ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
		return false, nil
	}
	for _, destination := range decision.IntegrationEndpoints {
		if destination.Endpoint == endpoint && destination.ConnectionID == connectionID && slices.Contains(destination.Tools, toolName) {
			return true, nil
		}
	}
	return false, nil
}

// RunAllowsMemory answers whether a run's frozen egress decision covers one
// memory tool. Unlike RunAllowsIntegration, a run with no decision row is
// allowed: integration tools exist only behind egress consent, while memory
// also serves runs that never egress anything — for them there is no frozen
// consent to violate. (That also makes a vanished row fail-open, which is
// unreachable for a live run: decisions only cascade with their agent_runs
// row, and both authorizeRun and MemoryDispatchCheck refuse a run whose row
// is gone.) When a decision does exist, the qualified tool name must be in
// the set the user consented to; the runtime already filters a
// decision-bearing run's tool definitions to that set, but dispatch does not
// take the runtime's word for its own honesty, the same way it does not for
// integrations. Data categories are deliberately not required here, unlike
// RunAllowsIntegration's TOOL_ARGUMENTS/TOOL_RESULTS demand: a remote
// provider's enqueue already forces both categories whenever any tool is
// selected, and on a local-provider decision the memory tool results never
// leave the machine.
func (r *Repository) RunAllowsMemory(ctx context.Context, runID, toolName string) (bool, error) {
	decision, err := r.GetRunEgressDecision(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return slices.Contains(decision.SelectedTools, backendegress.MemoryServerName+"/"+toolName), nil
}

// CanonicalIMAPEndpoint normalizes a user-supplied IMAP server host or
// host:port to canonical IMAPS TLS form ("imaps://<host>:<port>", "<host>",
// "<host>:<port>"). Implicit TLS (port 993 by default) is mandatory.
func CanonicalIMAPEndpoint(raw string) (canonicalURL string, host string, hostPort string, err error) {
	canonicalURL, host, hostPort, err = backendegress.CanonicalIMAPEndpoint(raw)
	if err != nil {
		return "", "", "", ErrConnectionEndpointInvalid
	}
	return canonicalURL, host, hostPort, nil
}

// CanonicalCalDAVEndpoint normalizes a user-supplied CalDAV server host,
// host:port, or HTTPS base URL to canonical form ("https://<host>[:<port>][<path>]",
// "<host>", "<path>"). Plaintext http://, userinfo, query strings, fragments,
// control characters, and ".." path segments are refused. Email addresses and
// percent-encoded characters inside the URL path (for example
// /dav/calendars/user/me@example.com) are preserved safely while userinfo in
// the authority remains refused.
func CanonicalCalDAVEndpoint(raw string) (canonicalURL string, host string, basePath string, err error) {
	canonicalURL, host, basePath, err = backendegress.CanonicalCalDAVEndpoint(raw)
	if err != nil {
		return "", "", "", ErrConnectionEndpointInvalid
	}
	return canonicalURL, host, basePath, nil
}

var integrationFamilyProviders = map[string]string{
	"github": "github",
	"gmail":  "google_workspace",
	"gcal":   "google_workspace",
	"gdrive": "google_workspace",
	"imap":   "imap",
	"caldav": "caldav",
	"notion": "notion",
	"m365":   "microsoft_365",
	"slack":  "slack",
}

func integrationToolFamily(toolName string) (family string, provider string) {
	family = backendegress.IntegrationToolFamily(toolName)
	return family, integrationFamilyProviders[family]
}

// isExplicitOAuthScopeSnapshot reports whether scopeSnapshot carries frozen
// OAuth scope tokens (single whitespace-free strings) rather than fallback
// human-readable grant prose sentences.
func isExplicitOAuthScopeSnapshot(scopeSnapshot []string) bool {
	if len(scopeSnapshot) == 0 {
		return false
	}
	for _, raw := range scopeSnapshot {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
			return false
		}
	}
	return true
}

var integrationToolRequiredScopes = map[string][]string{
	// Google Workspace (INT-006): Google's calendarList.list requires
	// calendar, calendar.readonly, calendar.calendarlist, or
	// calendar.calendarlist.readonly — calendar.events alone is rejected.
	"gmail.list_messages":      {"gmail.readonly", "gmail.modify", "https://mail.google.com"},
	"gmail.get_message":        {"gmail.readonly", "gmail.modify", "https://mail.google.com"},
	"gmail.create_draft":       {"gmail.compose", "gmail.modify", "https://mail.google.com"},
	"gcal.list_calendars":      {"calendar.readonly", "calendar.calendarlist", "calendar.calendarlist.readonly", "calendar"},
	"gcal.list_events":         {"calendar.readonly", "calendar.events.readonly", "calendar.events", "calendar"},
	"gcal.get_event":           {"calendar.readonly", "calendar.events.readonly", "calendar.events", "calendar"},
	"gcal.create_event":        {"calendar.events", "calendar"},
	"gdrive.list_files":        {"drive.readonly", "drive.metadata.readonly", "drive.file", "drive"},
	"gdrive.get_file_metadata": {"drive.readonly", "drive.metadata.readonly", "drive.file", "drive"},
	"gdrive.read_file_text":    {"drive.readonly", "drive.file", "drive"},
	// Microsoft 365 (INT-007)
	"m365.list_messages":  {"mail.read", "mail.readbasic", "mail.readwrite"},
	"m365.get_message":    {"mail.read", "mail.readbasic", "mail.readwrite"},
	"m365.create_draft":   {"mail.readwrite"},
	"m365.list_events":    {"calendars.read", "calendars.readwrite"},
	"m365.get_event":      {"calendars.read", "calendars.readwrite"},
	"m365.list_files":     {"files.read", "files.read.all", "files.readwrite", "files.readwrite.all"},
	"m365.read_file_text": {"files.read", "files.read.all", "files.readwrite", "files.readwrite.all"},
	// Slack workspace account (INT-008)
	"slack.list_channels":   {"channels:read", "groups:read"},
	"slack.search_messages": {"search:read"},
	"slack.read_thread":     {"channels:history", "groups:history", "im:history", "mpim:history"},
	"slack.post_message":    {"chat:write"},
}

func oauthScopeSnapshotAllows(scopeSnapshot []string, stripPrefix string, toolName string) bool {
	required := integrationToolRequiredScopes[toolName]
	if len(required) == 0 {
		return false
	}
	have := make(map[string]struct{}, len(scopeSnapshot))
	for _, raw := range scopeSnapshot {
		s := strings.ToLower(strings.TrimRight(strings.TrimSpace(raw), "/"))
		if stripPrefix != "" {
			s = strings.TrimPrefix(s, stripPrefix)
		}
		have[s] = struct{}{}
	}
	for _, candidate := range required {
		if _, ok := have[candidate]; ok {
			return true
		}
	}
	return false
}

// GoogleConnectionHasCalendarConsent reports whether a Google Workspace
// connection's recorded consent covers Google Calendar tools (INT-006).
// Earlier-release Gmail-only connections do not automatically gain Calendar
// access until reconnected or authorized with Calendar scopes.
func GoogleConnectionHasCalendarConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "gcal.list_calendars") {
			return true
		}
	}
	return false
}

// GoogleConnectionHasDriveConsent reports whether a Google Workspace
// connection's recorded consent covers Google Drive tools (INT-006).
// Earlier-release Gmail-only connections do not automatically gain Drive
// access until reconnected or authorized with Drive scopes.
func GoogleConnectionHasDriveConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "gdrive.list_files") {
			return true
		}
	}
	return false
}

// GoogleConnectionAllowsTool enforces both recorded product consent (so older
// Gmail-only rows never silently gain Calendar/Drive access even if they had
// extra OAuth scopes recorded) and product-separated OAuth scope snapshots.
func GoogleConnectionAllowsTool(grantedScopes, scopeSnapshot []string, toolName string) bool {
	switch {
	case strings.HasPrefix(toolName, "gmail."):
	case strings.HasPrefix(toolName, "gcal."):
		if !GoogleConnectionHasCalendarConsent(grantedScopes) {
			return false
		}
	case strings.HasPrefix(toolName, "gdrive."):
		if !GoogleConnectionHasDriveConsent(grantedScopes) {
			return false
		}
	default:
		return false
	}
	if isExplicitOAuthScopeSnapshot(scopeSnapshot) {
		return oauthScopeSnapshotAllows(scopeSnapshot, "https://www.googleapis.com/auth/", toolName)
	}
	return true
}

// IMAPConnectionHasToolConsent reports whether an IMAP connection's recorded
// consent snapshot explicitly covers the shipped read-only IMAP tools. Earlier-
// release rows saved before IMAP tools existed carry historical grants without
// this consent and must never be activated automatically until reconnected.
func IMAPConnectionHasToolConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "imap.list_messages") {
			return true
		}
	}
	return false
}

// CalDAVConnectionHasToolConsent reports whether a CalDAV connection's recorded
// consent snapshot explicitly covers the shipped CalDAV tools. Earlier-release
// CalDAV rows saved before CalDAV tools existed stay inert until reconnected.
func CalDAVConnectionHasToolConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "caldav.list_calendars") {
			return true
		}
	}
	return false
}

// NotionConnectionHasToolConsent reports whether a Notion connection's recorded
// consent snapshot explicitly covers the shipped Notion tools. Earlier-release
// Notion rows saved before Notion tools existed stay inert until reconnected.
func NotionConnectionHasToolConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "notion.search") {
			return true
		}
	}
	return false
}

// M365ConnectionHasToolConsent reports whether a Microsoft 365 connection's
// recorded consent covers the shipped Microsoft 365 Graph tools (INT-007).
// Earlier-release rows saved before tools existed stay inert until reconnected.
func M365ConnectionHasToolConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "m365.list_messages") {
			return true
		}
	}
	return false
}

// M365ConnectionAllowsTool enforces consent and frozen Entra OAuth scopes for
// Microsoft 365 Outlook, Calendar, and OneDrive tools (INT-007).
func M365ConnectionAllowsTool(grantedScopes, scopeSnapshot []string, toolName string) bool {
	if !M365ConnectionHasToolConsent(grantedScopes) {
		return false
	}
	if !isExplicitOAuthScopeSnapshot(scopeSnapshot) {
		return strings.HasPrefix(toolName, "m365.")
	}
	return oauthScopeSnapshotAllows(scopeSnapshot, "https://graph.microsoft.com/", toolName)
}

// SlackConnectionHasToolConsent reports whether a Slack account connection's
// recorded consent covers the shipped Slack account tools (INT-008). Earlier-
// release rows saved before tools existed stay inert until reconnected.
func SlackConnectionHasToolConsent(grantedScopes []string) bool {
	for _, grant := range grantedScopes {
		if strings.Contains(grant, "slack.list_channels") {
			return true
		}
	}
	return false
}

// SlackConnectionAllowsTool enforces consent and frozen Slack workspace OAuth
// scopes for Slack account integration tools (INT-008).
func SlackConnectionAllowsTool(grantedScopes, scopeSnapshot []string, toolName string) bool {
	if !SlackConnectionHasToolConsent(grantedScopes) {
		return false
	}
	if !isExplicitOAuthScopeSnapshot(scopeSnapshot) {
		return strings.HasPrefix(toolName, "slack.")
	}
	return oauthScopeSnapshotAllows(scopeSnapshot, "", toolName)
}

func (r *Repository) IntegrationEndpointsForTools(ctx context.Context, selectedTools []string) ([]IntegrationEndpointEgress, error) {
	type familyBucket struct {
		provider string
		tools    []string
	}
	toolsByFamily := map[string]*familyBucket{}
	for _, selected := range selectedTools {
		serverName, toolName, ok := strings.Cut(selected, "/")
		if !ok || serverName != "integrations" || toolName == "" {
			continue
		}
		family, provider := integrationToolFamily(toolName)
		if family == "" || provider == "" {
			continue
		}
		available, err := r.PseudoServerToolAvailable(ctx, serverName, toolName)
		if err != nil {
			return nil, err
		}
		if available {
			bucket := toolsByFamily[family]
			if bucket == nil {
				bucket = &familyBucket{provider: provider}
				toolsByFamily[family] = bucket
			}
			bucket.tools = append(bucket.tools, toolName)
		}
	}
	if len(toolsByFamily) == 0 {
		return []IntegrationEndpointEgress{}, nil
	}
	families := make([]string, 0, len(toolsByFamily))
	for f, bucket := range toolsByFamily {
		slices.Sort(bucket.tools)
		bucket.tools = slices.Compact(bucket.tools)
		families = append(families, f)
	}
	slices.Sort(families)

	result := make([]IntegrationEndpointEgress, 0)
	for _, family := range families {
		bucket := toolsByFamily[family]
		rows, err := r.db.QueryContext(ctx, `
			SELECT c.id, c.display_name, c.endpoint, c.granted_scopes_json,
			       COALESCE(l.scope_snapshot_json, '[]')
			FROM integration_connections c
			LEFT JOIN connector_lifecycles l ON l.connection_id = c.id
			WHERE c.provider = ? AND c.status = 'connected' AND c.credential_ciphertext IS NOT NULL
			  AND COALESCE(l.sync_state, 'idle') <> 'revoked'
			ORDER BY c.id
		`, bucket.provider)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var connectionID, displayName, storedEndpoint, scopesJSON, snapshotJSON string
			if err := rows.Scan(&connectionID, &displayName, &storedEndpoint, &scopesJSON, &snapshotJSON); err != nil {
				_ = rows.Close()
				return nil, err
			}
			var grantedScopes, scopeSnapshot []string
			_ = json.Unmarshal([]byte(scopesJSON), &grantedScopes)
			_ = json.Unmarshal([]byte(snapshotJSON), &scopeSnapshot)

			var endpoint, endpointHost string
			allowedTools := bucket.tools
			switch family {
			case "github":
				endpoint, endpointHost = GitHubIntegrationEndpoint, GitHubIntegrationEndpointHost
			case "gmail", "gcal", "gdrive":
				filtered := make([]string, 0, len(bucket.tools))
				for _, t := range bucket.tools {
					if GoogleConnectionAllowsTool(grantedScopes, scopeSnapshot, t) {
						filtered = append(filtered, t)
					}
				}
				if len(filtered) == 0 {
					continue
				}
				allowedTools = filtered
				switch family {
				case "gmail":
					endpoint, endpointHost = GmailIntegrationEndpoint, GmailIntegrationEndpointHost
				case "gcal":
					endpoint, endpointHost = GCalIntegrationEndpoint, GCalIntegrationEndpointHost
				case "gdrive":
					endpoint, endpointHost = GDriveIntegrationEndpoint, GDriveIntegrationEndpointHost
				}
			case "notion":
				if !NotionConnectionHasToolConsent(grantedScopes) {
					continue
				}
				endpoint, endpointHost = NotionIntegrationEndpoint, NotionIntegrationEndpointHost
			case "imap":
				if !IMAPConnectionHasToolConsent(grantedScopes) {
					continue
				}
				canonical, host, _, epErr := CanonicalIMAPEndpoint(storedEndpoint)
				if epErr != nil {
					continue
				}
				endpoint, endpointHost = canonical, host
			case "caldav":
				if !CalDAVConnectionHasToolConsent(grantedScopes) {
					continue
				}
				canonical, host, _, epErr := CanonicalCalDAVEndpoint(storedEndpoint)
				if epErr != nil {
					continue
				}
				endpoint, endpointHost = canonical, host
			case "m365":
				filtered := make([]string, 0, len(bucket.tools))
				for _, t := range bucket.tools {
					if M365ConnectionAllowsTool(grantedScopes, scopeSnapshot, t) {
						filtered = append(filtered, t)
					}
				}
				if len(filtered) == 0 {
					continue
				}
				allowedTools = filtered
				endpoint, endpointHost = M365IntegrationEndpoint, M365IntegrationEndpointHost
			case "slack":
				filtered := make([]string, 0, len(bucket.tools))
				for _, t := range bucket.tools {
					if SlackConnectionAllowsTool(grantedScopes, scopeSnapshot, t) {
						filtered = append(filtered, t)
					}
				}
				if len(filtered) == 0 {
					continue
				}
				allowedTools = filtered
				endpoint, endpointHost = SlackIntegrationEndpoint, SlackIntegrationEndpointHost
			default:
				continue
			}
			result = append(result, IntegrationEndpointEgress{
				Endpoint:     endpoint,
				EndpointHost: endpointHost,
				ConnectionID: connectionID,
				DisplayName:  integrationDisplayName(displayName, connectionID),
				Tools:        append([]string{}, allowedTools...),
			})
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	sortIntegrationEndpoints(result)
	return result, nil
}

func (r *Repository) IntegrationDispatchActive(ctx context.Context, runID, toolName, expectedPolicy string) (bool, error) {
	return pseudoServerDispatchActive(ctx, r.db, "integrations", runID, toolName, expectedPolicy)
}

func (r *Repository) RunAllowsWebhook(ctx context.Context, runID, webhookID, endpoint, toolName string) (bool, error) {
	decision, err := r.GetRunEgressDecision(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !slices.Contains(decision.SelectedTools, "webhooks/"+toolName) ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
		return false, nil
	}
	for _, destination := range decision.WebhookEndpoints {
		if destination.WebhookID == webhookID && destination.Endpoint == endpoint && slices.Contains(destination.Tools, toolName) {
			return true, nil
		}
	}
	return false, nil
}

func (r *Repository) WebhookEndpointsForTools(ctx context.Context, selectedTools []string) ([]WebhookEndpointEgress, error) {
	toolNames := make([]string, 0)
	for _, selected := range selectedTools {
		serverName, toolName, ok := strings.Cut(selected, "/")
		if !ok || serverName != "webhooks" || toolName == "" {
			continue
		}
		available, err := r.PseudoServerToolAvailable(ctx, serverName, toolName)
		if err != nil {
			return nil, err
		}
		if available {
			toolNames = append(toolNames, toolName)
		}
	}
	slices.Sort(toolNames)
	toolNames = slices.Compact(toolNames)
	if len(toolNames) == 0 {
		return []WebhookEndpointEgress{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, display_name, endpoint, endpoint_host
		FROM outbound_webhooks
		WHERE status = 'active' AND credential_ciphertext IS NOT NULL
		ORDER BY endpoint, id
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]WebhookEndpointEgress, 0)
	for rows.Next() {
		var webhookID, name, displayName, endpoint, endpointHost string
		if err := rows.Scan(&webhookID, &name, &displayName, &endpoint, &endpointHost); err != nil {
			return nil, err
		}
		result = append(result, WebhookEndpointEgress{
			WebhookID:    webhookID,
			Name:         name,
			DisplayName:  integrationDisplayName(displayName, webhookID),
			Endpoint:     endpoint,
			EndpointHost: endpointHost,
			Tools:        append([]string{}, toolNames...),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sortWebhookEndpoints(result)
	return result, nil
}

func (r *Repository) WebhookDispatchActive(ctx context.Context, runID, toolName, expectedPolicy string) (bool, error) {
	return pseudoServerDispatchActive(ctx, r.db, "webhooks", runID, toolName, expectedPolicy)
}

func cloneWebhookEndpoints(input []WebhookEndpointEgress) []WebhookEndpointEgress {
	result := make([]WebhookEndpointEgress, len(input))
	for index := range input {
		result[index] = input[index]
		result[index].Tools = append([]string{}, input[index].Tools...)
		slices.Sort(result[index].Tools)
	}
	return result
}

func sortWebhookEndpoints(input []WebhookEndpointEgress) {
	slices.SortFunc(input, compareWebhookEndpoint)
}

func compareWebhookEndpoint(left, right WebhookEndpointEgress) int {
	if compared := strings.Compare(left.Endpoint, right.Endpoint); compared != 0 {
		return compared
	}
	return strings.Compare(left.WebhookID, right.WebhookID)
}

func validWebhookEndpoint(destination WebhookEndpointEgress) bool {
	if destination.WebhookID == "" || destination.Name == "" || destination.DisplayName == "" ||
		len(destination.Tools) == 0 || hasEmptyOrDuplicate(destination.Tools) || !slices.IsSorted(destination.Tools) {
		return false
	}
	if utf8.RuneCountInString(destination.DisplayName) > maxWebhookDisplayNameRunes {
		return false
	}
	parsed, err := webhooksign.ParseWebhookURL(destination.Endpoint, false)
	if err != nil || parsed.Canonical != destination.Endpoint || parsed.Host != destination.EndpointHost {
		return false
	}
	return true
}

func cloneIntegrationEndpoints(input []IntegrationEndpointEgress) []IntegrationEndpointEgress {
	result := make([]IntegrationEndpointEgress, len(input))
	for index := range input {
		result[index] = input[index]
		result[index].Tools = append([]string{}, input[index].Tools...)
		slices.Sort(result[index].Tools)
	}
	return result
}

func sortIntegrationEndpoints(input []IntegrationEndpointEgress) {
	slices.SortFunc(input, compareIntegrationEndpoint)
}

func compareIntegrationEndpoint(left, right IntegrationEndpointEgress) int {
	if compared := strings.Compare(left.Endpoint, right.Endpoint); compared != 0 {
		return compared
	}
	return strings.Compare(left.ConnectionID, right.ConnectionID)
}

// ValidIntegrationEndpointAddress reports whether (endpoint, endpointHost)
// names one canonical, supported integration endpoint (GitHub HTTPS, Gmail
// HTTPS, Notion HTTPS, IMAPS TLS, or canonical CalDAV HTTPS).
func ValidIntegrationEndpointAddress(endpoint, endpointHost string) bool {
	return backendegress.ValidIntegrationEndpointAddress(endpoint, endpointHost)
}

// ValidIntegrationEndpointForTools checks both canonical address syntax and
// exact provider parity between the endpoint and every disclosed tool.
func ValidIntegrationEndpointForTools(endpoint, endpointHost string, tools []string) bool {
	return backendegress.ValidIntegrationEndpointForTools(endpoint, endpointHost, tools)
}

func validIntegrationEndpoint(destination IntegrationEndpointEgress) bool {
	if destination.ConnectionID == "" || destination.DisplayName == "" || len(destination.Tools) == 0 ||
		hasEmptyOrDuplicate(destination.Tools) || !slices.IsSorted(destination.Tools) {
		return false
	}
	if utf8.RuneCountInString(destination.DisplayName) > maxIntegrationDisplayNameRunes {
		return false
	}
	return ValidIntegrationEndpointForTools(destination.Endpoint, destination.EndpointHost, destination.Tools)
}

func integrationDisplayName(displayName, connectionID string) string {
	runes := []rune(displayName)
	if len(runes) <= maxIntegrationDisplayNameRunes {
		return displayName
	}
	discriminator := connectionID
	if len(discriminator) > 8 {
		discriminator = discriminator[len(discriminator)-8:]
	}
	suffix := []rune("… (" + discriminator + ")")
	keep := maxIntegrationDisplayNameRunes - len(suffix)
	if keep < 0 {
		keep = 0
	}
	return string(runes[:keep]) + string(suffix)
}

func (r *Repository) RunAllowsRemoteMCP(
	ctx context.Context,
	runID string,
	serverName string,
	endpoint string,
	toolName string,
) (bool, error) {
	return runAllowsRemoteMCPTx(ctx, r.db, runID, serverName, endpoint, toolName, false)
}

// RunAllowsDeferredRemoteMCP verifies that the run's persisted egress decision
// covers the remote MCP tool, its exact endpoint, argument/result categories,
// AND explicit consent to post-turn deferred polling/cancellation traffic.
func (r *Repository) RunAllowsDeferredRemoteMCP(
	ctx context.Context,
	runID string,
	serverName string,
	endpoint string,
	toolName string,
) (bool, error) {
	return runAllowsRemoteMCPTx(ctx, r.db, runID, serverName, endpoint, toolName, true)
}

func runAllowsRemoteMCPTx(
	ctx context.Context,
	q rowQuerier,
	runID string,
	serverName string,
	endpoint string,
	toolName string,
	requireDeferredPolling bool,
) (bool, error) {
	decision, err := getRunEgressDecision(ctx, q, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if requireDeferredPolling && !decision.RemoteMCPDeferredPolling {
		return false, nil
	}
	if !slices.Contains(decision.SelectedTools, serverName+"/"+toolName) ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
		return false, nil
	}
	for _, destination := range decision.RemoteMCPServers {
		if destination.ServerName == serverName && destination.Endpoint == endpoint {
			return true, nil
		}
	}
	return false, nil
}

func EnqueueRequestFingerprint(input EnqueueUserMessageInput) (string, error) {
	input = normalizeEnqueueUserMessageInput(input)
	return enqueueRequestFingerprint(input)
}

func (r *Repository) SendMessageIdempotencyExists(ctx context.Context, idempotencyKey string) (bool, error) {
	if idempotencyKey == "" {
		return false, nil
	}
	var exists int
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM send_message_idempotency WHERE idempotency_key = ?
		)
	`, idempotencyKey).Scan(&exists); err != nil {
		return false, err
	}
	return exists == 1, nil
}

func (r *Repository) LookupSendMessageReplay(ctx context.Context, idempotencyKey, fingerprint string) (EnqueueUserMessageResult, bool, error) {
	if idempotencyKey == "" {
		return EnqueueUserMessageResult{}, false, nil
	}
	// Intent-only with go-sqlite3; this path contains SELECTs exclusively.
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return EnqueueUserMessageResult{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	record, found, err := findSendMessageIdempotencyTx(ctx, tx, idempotencyKey)
	if err != nil {
		return EnqueueUserMessageResult{}, false, err
	}
	if !found {
		if err := tx.Commit(); err != nil {
			return EnqueueUserMessageResult{}, false, err
		}
		return EnqueueUserMessageResult{}, false, nil
	}
	if record.RequestFingerprint != fingerprint {
		return EnqueueUserMessageResult{}, false, ErrIdempotencyConflict
	}
	if err := tx.Commit(); err != nil {
		return EnqueueUserMessageResult{}, false, err
	}
	return record.result(), true, nil
}

// RemoteMCPServersProto and IntegrationEndpointsProto are destinations as a
// disclosure names them, a send's and a delegated task's alike.
func RemoteMCPServersProto(destinations []RemoteMCPServerEgress) []*turingv1.RemoteMcpEgressDestination {
	result := make([]*turingv1.RemoteMcpEgressDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = &turingv1.RemoteMcpEgressDestination{
			ServerName:   destination.ServerName,
			Endpoint:     destination.Endpoint,
			EndpointHost: destination.EndpointHost,
		}
	}
	return result
}

func IntegrationEndpointsProto(destinations []IntegrationEndpointEgress) []*turingv1.IntegrationEgressDestination {
	result := make([]*turingv1.IntegrationEgressDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = &turingv1.IntegrationEgressDestination{
			Endpoint: destination.Endpoint, EndpointHost: destination.EndpointHost,
			ConnectionId: destination.ConnectionID, DisplayName: destination.DisplayName,
			Tools: append([]string(nil), destination.Tools...),
		}
	}
	return result
}

func WebDestinationsProto(destinations []WebEgressDestination) []*turingv1.WebEgressDestination {
	result := make([]*turingv1.WebEgressDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = &turingv1.WebEgressDestination{
			Kind:           destination.Kind,
			DisplayName:    destination.DisplayName,
			Endpoint:       destination.Endpoint,
			EndpointHost:   destination.EndpointHost,
			Tools:          append([]string(nil), destination.Tools...),
			AllowedDomains: append([]string(nil), destination.AllowedDomains...),
			DeniedDomains:  append([]string(nil), destination.DeniedDomains...),
		}
	}
	return result
}

func WebhookEndpointsProto(destinations []WebhookEndpointEgress) []*turingv1.WebhookEgressDestination {
	result := make([]*turingv1.WebhookEgressDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = &turingv1.WebhookEgressDestination{
			WebhookId:    destination.WebhookID,
			Name:         destination.Name,
			DisplayName:  destination.DisplayName,
			Endpoint:     destination.Endpoint,
			EndpointHost: destination.EndpointHost,
			Tools:        append([]string(nil), destination.Tools...),
		}
	}
	return result
}

func CloneWebDestinations(input []WebEgressDestination) []WebEgressDestination {
	if len(input) == 0 {
		return nil
	}
	result := make([]WebEgressDestination, len(input))
	for index := range input {
		result[index] = input[index]
		result[index].Tools = append([]string(nil), input[index].Tools...)
		slices.Sort(result[index].Tools)
		if len(input[index].AllowedDomains) > 0 {
			result[index].AllowedDomains = append([]string(nil), input[index].AllowedDomains...)
			slices.Sort(result[index].AllowedDomains)
		} else {
			result[index].AllowedDomains = nil
		}
		if len(input[index].DeniedDomains) > 0 {
			result[index].DeniedDomains = append([]string(nil), input[index].DeniedDomains...)
			slices.Sort(result[index].DeniedDomains)
		} else {
			result[index].DeniedDomains = nil
		}
	}
	return result
}

func SortWebDestinations(input []WebEgressDestination) {
	slices.SortFunc(input, CompareWebDestination)
}

func CompareWebDestination(left, right WebEgressDestination) int {
	if compared := strings.Compare(left.Kind, right.Kind); compared != 0 {
		return compared
	}
	return strings.Compare(left.Endpoint, right.Endpoint)
}

func ValidWebDestination(destination WebEgressDestination) bool {
	return backendegress.ValidateWebDestinationShape(
		destination.Kind,
		destination.DisplayName,
		destination.Endpoint,
		destination.EndpointHost,
		destination.Tools,
		destination.AllowedDomains,
		destination.DeniedDomains,
	) == nil
}
