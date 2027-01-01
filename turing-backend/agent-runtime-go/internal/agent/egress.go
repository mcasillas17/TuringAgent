package agent

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/harnessproto"
)

func validateEgressDecisionShape(job *turingv1.AgentJob) error {
	isHarness := job.GetAgentHarness() != nil
	if isHarness && job.GetExternalAgent() != nil {
		return errors.New("run carries both external_agent and agent_harness targets")
	}
	providerRemote := job.GetModelProvider() == turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE ||
		job.GetExternalAgent() != nil || isHarness
	decision := job.GetEgressDecision()
	if decision == nil {
		if providerRemote {
			return errors.New("remote run has no egress decision")
		}
		return nil
	}
	hasRemoteMCP := len(decision.GetRemoteMcpServers()) > 0
	hasIntegrations := len(decision.GetIntegrationEndpoints()) > 0
	hasWeb := len(decision.GetWebDestinations()) > 0
	hasWebhooks := len(decision.GetWebhookEndpoints()) > 0
	hasA2APeers := len(decision.GetA2APeers()) > 0
	if !providerRemote && !hasRemoteMCP && !hasIntegrations && !hasWeb && !hasWebhooks && !hasA2APeers {
		return errors.New("local run carries an inapplicable egress decision")
	}
	if providerRemote && job.GetModelProvider() != turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE {
		return errors.New("remote or harness run is not routed through the remote provider")
	}
	if decision.GetVersion() != backendegress.DecisionVersion ||
		decision.GetDecisionId() == "" ||
		decision.GetChallengeFingerprint() == "" ||
		decision.GetRequestDigest() == "" ||
		decision.GetProvider() != job.GetModelProvider() ||
		decision.GetModel() != job.GetModel() ||
		decision.GetConsentGrantedAt() == nil ||
		decision.GetSkillSnapshotFingerprint() == "" ||
		decision.GetMemorySnapshotFingerprint() == "" ||
		!slices.Equal(decision.GetSelectedTools(), job.GetSelectedTools()) {
		return errors.New("remote run decision does not match its frozen job")
	}
	if isHarness {
		target := job.GetAgentHarness()
		vendor, err := harnessproto.VendorToString(target.GetVendor())
		if err != nil {
			return errors.New("agent harness vendor is unsupported")
		}
		transport, err := harnessproto.TransportToString(target.GetTransport())
		if err != nil || !backendegress.ValidHarnessVendorTransport(vendor, transport) {
			return errors.New("agent harness transport is unsupported")
		}
		governance, err := harnessproto.StrictGovernanceModeToString(target.GetGovernanceMode())
		if err != nil {
			return errors.New("agent harness governance_mode is unsupported")
		}
		if err := backendegress.ValidateHarnessProfileID(target.GetProfileId()); err != nil {
			return errors.New("agent harness profile_id is invalid")
		}
		baseHost := backendegress.AgentHarnessEndpointHost(vendor, target.GetProfileId())
		endpointHostOK := false
		if transport == backendegress.HarnessTransportHTTPACP {
			prefix := baseHost + "@"
			if strings.HasPrefix(decision.GetEndpointHost(), prefix) {
				endpointHostOK = backendegress.ValidateHarnessRemoteEndpointHost(strings.TrimPrefix(decision.GetEndpointHost(), prefix)) == nil
			}
		} else {
			endpointHostOK = decision.GetEndpointHost() == baseHost
		}
		if target.GetHarnessId() == "" ||
			decision.GetAgentHarnessId() != target.GetHarnessId() ||
			decision.GetAgentHarnessVendor() != vendor ||
			decision.GetAgentHarnessTransport() != transport ||
			decision.GetAgentHarnessProfileId() != target.GetProfileId() ||
			decision.GetAgentHarnessGovernanceMode() != governance ||
			decision.GetAgentHarnessMcpBridgeEnabled() != target.GetTuringMcpBridgeEnabled() ||
			decision.GetAgentHarnessEphemeralSession() != target.GetEphemeralSessionMode() ||
			decision.GetExternalAgentId() != "" ||
			decision.GetExternalCredentialRefHash() != "" ||
			decision.GetEndpoint() != "" ||
			!endpointHostOK {
			return errors.New("agent harness run decision does not match its frozen target")
		}
		if len(job.GetAttachments()) > 0 {
			return errors.New("agent harness runs do not support attachments")
		}
	} else {
		if decision.GetAgentHarnessId() != "" ||
			decision.GetAgentHarnessVendor() != "" ||
			decision.GetAgentHarnessTransport() != "" ||
			decision.GetAgentHarnessProfileId() != "" ||
			decision.GetAgentHarnessGovernanceMode() != "" ||
			decision.GetAgentHarnessMcpBridgeEnabled() ||
			decision.GetAgentHarnessEphemeralSession() {
			return errors.New("non-harness decision carries agent harness bindings")
		}
		if providerRemote {
			if decision.GetEndpoint() == "" || decision.GetEndpointHost() == "" {
				return errors.New("remote provider decision has no endpoint")
			}
		} else if decision.GetEndpoint() != "" || decision.GetEndpointHost() != "" ||
			decision.GetExternalAgentId() != "" || decision.GetExternalCredentialRefHash() != "" {
			return errors.New("local-provider decision contains a remote model destination")
		}
	}
	skillFingerprint, err := runtimeSkillSnapshotFingerprint(job.GetSkills())
	if err != nil || skillFingerprint != decision.GetSkillSnapshotFingerprint() {
		return errors.New("remote run skill snapshot differs from the egress decision")
	}
	// The memory binding is re-derived from the frozen job, never taken from the
	// decision that is being checked, and it is checked in both directions: the
	// job's own copy and the decision's have to be the same string as the one
	// this process computes from the pinned snapshot it was handed.
	memoryFingerprint, err := runtimeMemorySnapshotFingerprint(job)
	if err != nil ||
		memoryFingerprint != decision.GetMemorySnapshotFingerprint() ||
		memoryFingerprint != job.GetMemorySnapshotFingerprint() {
		return errors.New("remote run memory snapshot differs from the egress decision")
	}
	if providerRemote {
		if err := validateRemoteMemorySensitivity(job); err != nil {
			return err
		}
	}
	recallAllowedForRoute := (job.GetExternalAgent() == nil && !isHarness) || job.GetAllowExternalAgentRecall()
	recallApplicable := providerRemote && recallAllowedForRoute && !job.GetSkipAutomaticRecall() && job.GetAgentProfile() == nil
	// An equality mirror, not a "must be false" gate. The orchestrator decided
	// this flag from the vault and the frozen tools; this process decides it
	// again from the same inputs, and any disagreement — claiming memory on a
	// run that would send none, or denying it on one that would — ends the run
	// before a provider is contacted.
	if decision.GetRecallApplicable() != recallApplicable ||
		decision.GetMemoryProfileApplicable() != runtimeMemoryProfileApplicable(job) {
		return errors.New("remote run context flags differ from the egress decision")
	}
	if providerRemote && !isHarness {
		endpoint, err := backendegress.ParseKeyedEndpoint(decision.GetEndpoint())
		if err != nil || endpoint.Canonical != decision.GetEndpoint() || endpoint.Host != decision.GetEndpointHost() {
			return errors.New("remote run decision endpoint is invalid")
		}
	}
	for index, destination := range decision.GetRemoteMcpServers() {
		if destination.GetServerName() == "" ||
			(index > 0 && decision.GetRemoteMcpServers()[index-1].GetServerName() >= destination.GetServerName()) {
			return errors.New("remote MCP destinations are invalid or unsorted")
		}
		endpoint, err := backendegress.ParseKeyedEndpoint(destination.GetEndpoint())
		if err != nil || endpoint.Canonical != destination.GetEndpoint() || endpoint.Host != destination.GetEndpointHost() {
			return errors.New("remote MCP destination endpoint is invalid")
		}
		hasSelectedTool := false
		for _, tool := range job.GetSelectedTools() {
			if len(tool) > len(destination.GetServerName()) &&
				tool[:len(destination.GetServerName())+1] == destination.GetServerName()+"/" {
				hasSelectedTool = true
				break
			}
		}
		if !hasSelectedTool {
			return errors.New("remote MCP destination has no selected tool")
		}
	}
	for index, destination := range decision.GetIntegrationEndpoints() {
		if !backendegress.ValidIntegrationEndpointForTools(destination.GetEndpoint(), destination.GetEndpointHost(), destination.GetTools()) ||
			destination.GetConnectionId() == "" || destination.GetDisplayName() == "" || len(destination.GetTools()) == 0 ||
			!slices.IsSorted(destination.GetTools()) {
			return errors.New("integration destinations are invalid")
		}
		if index > 0 {
			previous := decision.GetIntegrationEndpoints()[index-1]
			if previous.GetEndpoint() > destination.GetEndpoint() ||
				(previous.GetEndpoint() == destination.GetEndpoint() && previous.GetConnectionId() >= destination.GetConnectionId()) {
				return errors.New("integration destinations are unsorted")
			}
		}
		for _, tool := range destination.GetTools() {
			if !slices.Contains(job.GetSelectedTools(), "integrations/"+tool) {
				return errors.New("integration destination has an unselected tool")
			}
		}
	}
	if len(decision.GetWebDestinations()) > backendegress.MaxWebDestinations {
		return errors.New("too many web destinations")
	}
	for index, destination := range decision.GetWebDestinations() {
		if err := backendegress.ValidateWebDestinationShape(
			destination.GetKind(),
			destination.GetDisplayName(),
			destination.GetEndpoint(),
			destination.GetEndpointHost(),
			destination.GetTools(),
			destination.GetAllowedDomains(),
			destination.GetDeniedDomains(),
		); err != nil {
			return errors.New("web destinations are invalid")
		}
		if index > 0 {
			previous := decision.GetWebDestinations()[index-1]
			if previous.GetKind() > destination.GetKind() ||
				(previous.GetKind() == destination.GetKind() && previous.GetEndpoint() >= destination.GetEndpoint()) {
				return errors.New("web destinations are unsorted")
			}
		}
		for _, tool := range destination.GetTools() {
			if !slices.Contains(job.GetSelectedTools(), backendegress.WebServerName+"/"+tool) {
				return errors.New("web destination has an unselected tool")
			}
		}
	}
	for index, destination := range decision.GetWebhookEndpoints() {
		if destination.GetWebhookId() == "" || destination.GetName() == "" || destination.GetDisplayName() == "" ||
			len(destination.GetTools()) == 0 || !slices.IsSorted(destination.GetTools()) {
			return errors.New("webhook destinations are invalid")
		}
		endpoint, err := backendegress.ParseKeyedEndpoint(destination.GetEndpoint())
		if err != nil || endpoint.Class != backendegress.EndpointHTTPS ||
			endpoint.Canonical != destination.GetEndpoint() || endpoint.Host != destination.GetEndpointHost() {
			return errors.New("webhook destination endpoint is invalid")
		}
		if index > 0 {
			previous := decision.GetWebhookEndpoints()[index-1]
			if previous.GetEndpoint() > destination.GetEndpoint() ||
				(previous.GetEndpoint() == destination.GetEndpoint() && previous.GetWebhookId() >= destination.GetWebhookId()) {
				return errors.New("webhook destinations are unsorted")
			}
		}
		for _, tool := range destination.GetTools() {
			if !slices.Contains(job.GetSelectedTools(), "webhooks/"+tool) {
				return errors.New("webhook destination has an unselected tool")
			}
		}
	}
	for index, destination := range decision.GetA2APeers() {
		if destination.GetPeerId() == "" || destination.GetPeerName() == "" || destination.GetDisplayName() == "" ||
			destination.GetToolName() == "" {
			return errors.New("A2A peer destinations are invalid")
		}
		endpoint, err := backendegress.ParseKeyedEndpoint(destination.GetEndpoint())
		if err != nil || endpoint.Class != backendegress.EndpointHTTPS ||
			endpoint.Canonical != destination.GetEndpoint() || endpoint.Host != destination.GetEndpointHost() {
			return errors.New("A2A peer destination endpoint is invalid")
		}
		if index > 0 {
			previous := decision.GetA2APeers()[index-1]
			if previous.GetPeerId() > destination.GetPeerId() ||
				(previous.GetPeerId() == destination.GetPeerId() && previous.GetToolName() >= destination.GetToolName()) {
				return errors.New("A2A peer destinations are unsorted")
			}
		}
		if !slices.Contains(job.GetSelectedTools(), "a2a/"+destination.GetToolName()) {
			return errors.New("A2A peer destination has an unselected tool")
		}
	}

	present := make(map[turingv1.EgressDataCategory]struct{}, len(decision.GetDataCategories()))
	for _, category := range decision.GetDataCategories() {
		if category <= turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_UNSPECIFIED ||
			category > turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES {
			return errors.New("remote run decision has an unknown data category")
		}
		if _, duplicate := present[category]; duplicate {
			return errors.New("remote run decision has duplicate data categories")
		}
		present[category] = struct{}{}
	}
	attachmentBindings := make([]backendegress.AttachmentBinding, len(job.GetAttachments()))
	for idx, att := range job.GetAttachments() {
		transcriptSHA := att.GetTranscriptSha256()
		if transcriptSHA == "" && att.GetTranscript() != "" {
			transcriptSHA = backendegress.HashAttachmentTranscript(att.GetTranscript())
		}
		attachmentBindings[idx] = backendegress.AttachmentBinding{
			AttachmentID:     att.GetAttachmentId(),
			Kind:             att.GetKind(),
			MIMEType:         att.GetMimeType(),
			SHA256:           att.GetSha256(),
			SizeBytes:        att.GetSizeBytes(),
			TranscriptSHA256: transcriptSHA,
		}
	}
	attachmentFingerprint, err := backendegress.AttachmentSnapshotFingerprint(attachmentBindings)
	if err != nil {
		return errors.New("remote run attachment fingerprint could not be computed")
	}
	imageCount, audioCount, fileCount := backendegress.CountAttachmentKinds(attachmentBindings)
	if providerRemote {
		if decision.GetAttachmentSnapshotFingerprint() != attachmentFingerprint ||
			int(decision.GetImageAttachmentCount()) != imageCount ||
			int(decision.GetAudioAttachmentCount()) != audioCount ||
			int(decision.GetFileAttachmentCount()) != fileCount {
			return errors.New("remote run attachments differ from the egress decision")
		}
		if imageCount > 0 && job.GetExternalAgent() != nil && !job.GetExternalAgent().GetSupportsVision() {
			return errors.New("external agent does not declare vision support for image attachments")
		}
	} else if decision.GetAttachmentSnapshotFingerprint() != "" ||
		decision.GetImageAttachmentCount() != 0 ||
		decision.GetAudioAttachmentCount() != 0 ||
		decision.GetFileAttachmentCount() != 0 {
		return errors.New("local-provider decision contains remote attachment bindings")
	}

	required := make([]turingv1.EgressDataCategory, 0)
	if providerRemote {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY)
		if len(job.GetSkills()) > 0 {
			required = append(required,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_SKILL_CONTENT)
		}
		if len(attachmentBindings) > 0 {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_ATTACHMENTS)
		}
		if imageCount > 0 {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_IMAGES)
		}
		if audioCount > 0 {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_AUDIO)
		}
		if fileCount > 0 {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES)
		}
		if recallApplicable {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL)
		}
		if runtimeMemoryProfileApplicable(job) {
			required = append(required, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE)
		}
	}
	if providerRemote && len(job.GetSelectedTools()) > 0 {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if isHarness && (decision.GetAgentHarnessGovernanceMode() == backendegress.HarnessGovernanceHarnessManagedDisclosed || decision.GetAgentHarnessMcpBridgeEnabled()) {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if hasRemoteMCP {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if hasIntegrations || hasWebhooks {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	if hasWeb || hasA2APeers {
		required = append(required,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS)
	}
	slices.Sort(required)
	required = slices.Compact(required)
	for _, category := range required {
		if _, ok := present[category]; !ok {
			return fmt.Errorf("remote run decision is missing %s", category.String())
		}
	}
	if len(present) != len(required) {
		return errors.New("remote run decision contains inapplicable data categories")
	}
	return nil
}

func runtimeSkillSnapshotFingerprint(skills []*turingv1.SkillSnapshot) (string, error) {
	snapshots := make([]backendegress.SkillSnapshot, len(skills))
	for index, skill := range skills {
		snapshots[index] = backendegress.SkillSnapshot{
			SkillID: skill.GetSkillId(), Name: skill.GetName(),
			Description: skill.GetDescription(), Category: skill.GetCategory(),
			Instructions: skill.GetInstructions(), References: skill.GetReferences(),
			Withheld:            skill.GetWithheld(),
			MissingCapabilities: skill.GetMissingCapabilities(),
		}
	}
	return backendegress.SkillSnapshotFingerprint(snapshots)
}

func validateEgressProvider(job *turingv1.AgentJob, provider llm.Provider) error {
	if job.GetModelProvider() != turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE {
		if remote, ok := provider.(llm.EgressProvider); ok && remote.EgressEndpoint() != "" {
			return errors.New("local run resolved to a provider with a remote endpoint")
		}
		return nil
	}
	decision := job.GetEgressDecision()
	if !llm.IsRemoteProviderID(provider.ID()) {
		return errors.New("remote run resolved to a non-remote provider")
	}
	remote, ok := provider.(llm.EgressProvider)
	if !ok {
		return errors.New("remote provider does not expose its endpoint identity")
	}
	if remote.EgressEndpoint() != decision.GetEndpoint() {
		return errors.New("remote provider endpoint differs from the egress decision")
	}
	if target := job.GetExternalAgent(); target != nil {
		if target.GetAgentId() == "" || target.GetAgentId() != decision.GetExternalAgentId() {
			return errors.New("external agent identity differs from the egress decision")
		}
		if target.GetBaseUrl() != decision.GetEndpoint() {
			return errors.New("external agent endpoint differs from the egress decision")
		}
		if backendegress.HashCredentialReference(target.GetCredentialRef()) !=
			decision.GetExternalCredentialRefHash() {
			return errors.New("external agent credential reference differs from the egress decision")
		}
		return nil
	}
	return nil
}
