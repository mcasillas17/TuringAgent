package agent

import (
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func remoteMemoryJob() *turingv1.AgentJob {
	job := &turingv1.AgentJob{
		JobId:         "job_sens",
		RunId:         "run_sens",
		SessionId:     "sess_sens",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:         "gpt-4.1",
		SelectedTools: []string{"files/files.read"},
		PinnedPersona: &turingv1.PinnedPersonaSnapshot{
			PersonaId:   "persona.md",
			DisplayName: "persona.md",
			Body:        "Speak plainly.",
			ContentHash: "hash-p",
			Sensitivity: turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY,
		},
		PinnedProfile: &turingv1.PinnedProfileSnapshot{
			ProfileId: "profile.md",
			Withheld:  true,
		},
		EgressDecision: &turingv1.RunEgressDecision{
			DecisionId:           "dec_1",
			Version:              int32(backendegress.DecisionVersion),
			Provider:             turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:                "gpt-4.1",
			Endpoint:             "https://api.openai.com/v1",
			EndpointHost:         "api.openai.com",
			ChallengeFingerprint: "cfp",
			RequestDigest:        "rd",
			ConsentGrantedAt:     timestamppb.Now(),
			SelectedTools:        []string{"files/files.read"},
			DataCategories: []turingv1.EgressDataCategory{
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
			},
			RecallApplicable:        true,
			MemoryProfileApplicable: true,
		},
	}
	skillFP, err := runtimeSkillSnapshotFingerprint(job.GetSkills())
	if err != nil {
		panic(err)
	}
	job.EgressDecision.SkillSnapshotFingerprint = skillFP
	bindRuntimeMemory(job)
	return job
}

func TestRuntimeRefusesRemoteLocalOnlyPinWithoutOverrideAndAcceptsWithOverride(t *testing.T) {
	job := remoteMemoryJob()
	if err := validateEgressDecisionShape(job); err == nil || !strings.Contains(err.Error(), "non-remote sensitivity") {
		t.Fatalf("validateEgressDecisionShape(local_only without override) = %v, want non-remote sensitivity refusal", err)
	}

	// UNSPECIFIED and unknown enum values must also fail closed on remote runs.
	job.PinnedPersona.Sensitivity = turingv1.MemorySensitivity_MEMORY_SENSITIVITY_UNSPECIFIED
	bindRuntimeMemory(job)
	if err := validateEgressDecisionShape(job); err == nil || !strings.Contains(err.Error(), "non-remote sensitivity") {
		t.Fatalf("validateEgressDecisionShape(UNSPECIFIED without override) = %v, want refusal", err)
	}

	job.PinnedPersona.Sensitivity = turingv1.MemorySensitivity(99)
	bindRuntimeMemory(job)
	if err := validateEgressDecisionShape(job); err == nil || !strings.Contains(err.Error(), "non-remote sensitivity") {
		t.Fatalf("validateEgressDecisionShape(unknown enum without override) = %v, want refusal", err)
	}

	job.PinnedPersona.Sensitivity = turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	job.PinnedPersona.SensitivityOverride = true
	bindRuntimeMemory(job)
	if err := validateEgressDecisionShape(job); err != nil {
		t.Fatalf("validateEgressDecisionShape(local_only with override) = %v, want nil", err)
	}
}

func TestRuntimeEgressValidationRespectsSkipAutomaticRecall(t *testing.T) {
	job := remoteMemoryJob()
	job.PinnedPersona.Sensitivity = turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK
	job.SkipAutomaticRecall = true
	job.EgressDecision.RecallApplicable = false
	job.EgressDecision.DataCategories = []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	}
	bindRuntimeMemory(job)
	if err := validateEgressDecisionShape(job); err != nil {
		t.Fatalf("validateEgressDecisionShape(skip recall) = %v, want nil", err)
	}
}

func TestFilterDefinitionsByMemoryPolicyNarrowsMemoryTools(t *testing.T) {
	defs := []llm.ToolDefinition{
		{Name: "files.read"},
		{Name: "memory.search"},
		{Name: "memory.read"},
		{Name: "memory.remember"},
	}

	beliefOff := filterDefinitionsByMemoryPolicy(defs, &turingv1.RunMemoryPolicy{
		PersonaEnabled: true, ProfileEnabled: true, BeliefEnabled: false, RecallEnabled: true,
	})
	if len(beliefOff) != 2 || beliefOff[0].Name != "files.read" || beliefOff[1].Name != "memory.remember" {
		t.Fatalf("beliefOff defs = %+v, want files.read and memory.remember", beliefOff)
	}

	bothOff := filterDefinitionsByMemoryPolicy(defs, &turingv1.RunMemoryPolicy{
		PersonaEnabled: true, ProfileEnabled: false, BeliefEnabled: false, RecallEnabled: true,
	})
	if len(bothOff) != 1 || bothOff[0].Name != "files.read" {
		t.Fatalf("bothOff defs = %+v, want only files.read", bothOff)
	}
}
