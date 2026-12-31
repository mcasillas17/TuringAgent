package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestWave4SkillsEcosystemCuratedCatalogProposalsAndAttentionE2E(t *testing.T) {
	skillsRoot := t.TempDir()
	mcpRoot := t.TempDir()
	application, err := New(config.Config{
		ClientAPIKey:          "client",
		RuntimeToken:          "internal",
		ApprovalConsumerToken: "internal-approval-consumer",
		ApprovalJWTSecret:     "approval-secret",
		DatabasePath:          filepath.Join(t.TempDir(), "turing.db"),
		SkillsRoot:            skillsRoot,
		MCPConfigRoot:         mcpRoot,
	})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	t.Cleanup(application.Stop)

	pubConn := newBufconnClient(t, application.PublicServer)
	intConn := newBufconnClient(t, application.InternalServer)
	pubCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer client"))
	rtCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer internal"))

	skillPub := turingv1.NewSkillServiceClient(pubConn)
	skillInt := turingv1.NewSkillServiceClient(intConn)
	mcpPub := turingv1.NewMcpRegistryServiceClient(pubConn)
	mcpInt := turingv1.NewMcpRegistryServiceClient(intConn)
	attPub := turingv1.NewAttentionServiceClient(pubConn)
	autoPub := turingv1.NewAutomationServiceClient(pubConn)

	// 1. CON-REG-001: Curated MCP catalog discovery & disabled import.
	mcpCat, err := mcpPub.ListCuratedMcpCatalog(pubCtx, &turingv1.ListCuratedMcpCatalogRequest{})
	if err != nil || len(mcpCat.GetEntries()) == 0 {
		t.Fatalf("ListCuratedMcpCatalog = %+v, %v", mcpCat, err)
	}
	if _, err := mcpInt.ListCuratedMcpCatalog(rtCtx, &turingv1.ListCuratedMcpCatalogRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListCuratedMcpCatalog = %v, want PermissionDenied", err)
	}
	firstMCP := mcpCat.GetEntries()[0]
	importedMCP, err := mcpPub.ImportCuratedMcpServer(pubCtx, &turingv1.ImportCuratedMcpServerRequest{
		EntryId:        firstMCP.GetEntryId(),
		ExpectedSha256: firstMCP.GetSha256(),
	})
	if err != nil {
		t.Fatalf("ImportCuratedMcpServer: %v", err)
	}
	if importedMCP.GetEnabled() {
		t.Fatalf("imported curated MCP server must start disabled: %+v", importedMCP)
	}

	// 2. CON-REG-001: Curated skill catalog discovery & SKL-002 quarantine staging.
	skillCat, err := skillPub.ListCuratedSkillCatalog(pubCtx, &turingv1.ListCuratedSkillCatalogRequest{})
	if err != nil || len(skillCat.GetEntries()) == 0 {
		t.Fatalf("ListCuratedSkillCatalog = %+v, %v", skillCat, err)
	}
	firstSkill := skillCat.GetEntries()[0]
	stagedCurated, err := skillPub.StageCuratedSkill(pubCtx, &turingv1.StageCuratedSkillRequest{
		EntryId:              firstSkill.GetEntryId(),
		ExpectedBundleSha256: firstSkill.GetBundleSha256(),
	})
	if err != nil {
		t.Fatalf("StageCuratedSkill: %v", err)
	}
	if stagedCurated.GetOrigin() != "curated_registry" {
		t.Fatalf("staged origin = %q", stagedCurated.GetOrigin())
	}
	// Active skills/ remains empty until owner explicitly installs from quarantine.
	activeBefore, err := skillPub.ListSkills(pubCtx, &turingv1.ListSkillsRequest{})
	if err != nil || len(activeBefore.GetSkills()) != 0 {
		t.Fatalf("curated skill leaked to active skills/: %+v, %v", activeBefore, err)
	}

	// 3. Automations refuse SKL-003/SKL-004 skill proposal tools.
	if _, err := autoPub.CreateAutomation(pubCtx, &turingv1.CreateAutomationRequest{
		Name:   "No self-authoring",
		Prompt: "Draft skills",
		Schedule: &turingv1.AutomationSchedule{
			Kind:            turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL,
			IntervalMinutes: 10,
		},
		AllowedTools: []*turingv1.AutomationTool{
			{ServerName: "skills", ToolName: "skills.propose_candidate"},
		},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("automation with skills.propose_candidate = %v, want FailedPrecondition", err)
	}

	// 4. Facet boundary + SKL-003/SKL-004 + AttentionService Needs-you queue.
	if _, err := skillPub.ListSkillTools(pubCtx, &turingv1.ListSkillToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ListSkillTools = %v, want PermissionDenied", err)
	}
	if _, err := skillInt.AcceptSkillProposal(rtCtx, &turingv1.AcceptSkillProposalRequest{ProposalId: "x", ExpectedBundleHash: "y"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal AcceptSkillProposal = %v, want PermissionDenied", err)
	}

	// Register skill proposal tools as safe for this E2E dispatch check so we
	// exercise the full internal gRPC -> quarantine -> Needs-you -> accept -> rollback loop.
	if err := application.Repository.UpsertTools(context.Background(), []repository.DiscoveredTool{
		{ServerName: "skills", ToolName: "skills.get_revision", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "skills", ToolName: "skills.propose_candidate", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "skills", ToolName: "skills.propose_improvement", SchemaJSON: `{}`, Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mcpPub.UpdateToolPolicyByName(pubCtx, &turingv1.UpdateToolPolicyByNameRequest{
		ServerName: "skills", ToolName: "skills.propose_candidate", Policy: turingv1.ToolPolicy_TOOL_POLICY_SAFE,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mcpPub.UpdateToolPolicyByName(pubCtx, &turingv1.UpdateToolPolicyByNameRequest{
		ServerName: "skills", ToolName: "skills.propose_improvement", Policy: turingv1.ToolPolicy_TOOL_POLICY_SAFE,
	}); err != nil {
		t.Fatal(err)
	}

	sess, err := application.Repository.CreateSession(context.Background(), "Workflow teaching")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := application.Repository.EnqueueUserMessage(context.Background(), repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		AgentID:   "general_assistant",
		Content:   "Turn this checklist into a skill.",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := application.Repository.ClaimNextCompatibleJobWithLimit(context.Background(), "general_assistant", "w1", 0, 0, nil, nil)
	if err != nil || claimed.RunID == "" {
		t.Fatalf("claim job: %+v, %v", claimed, err)
	}

	candArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":  "engineering/release-check",
		"skill_md":  "---\nname: Release Check\ndescription: Pre-release checks\nrequires:\n  - files.read\n---\nVerify tests and changelog.\n",
		"rationale": "Owner asked to save this release checklist.",
	})
	candResp, err := skillInt.CallSkillTool(rtCtx, &turingv1.CallSkillToolRequest{
		RunId:               enq.RunID,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_e2e_1",
		ToolName:            "skills.propose_candidate",
		Args:                candArgs,
	})
	if err != nil {
		t.Fatalf("CallSkillTool(propose_candidate): %v", err)
	}
	candID := candResp.GetResult().GetFields()["proposal_id"].GetStringValue()
	candHash := candResp.GetResult().GetFields()["bundle_hash"].GetStringValue()

	// Verify Needs-you queue shows the pending candidate.
	attResp, err := attPub.ListAttention(pubCtx, &turingv1.ListAttentionRequest{})
	if err != nil {
		t.Fatalf("ListAttention: %v", err)
	}
	foundAtt := false
	for _, row := range attResp.GetRows() {
		if row.GetKind() == turingv1.AttentionSourceKind_ATTENTION_SOURCE_KIND_SKILL_PROPOSAL &&
			row.GetStage() == turingv1.AttentionStage_ATTENTION_STAGE_PERSON_PROPOSAL &&
			row.GetSkillProposalId() == candID {
			foundAtt = true
		}
	}
	if !foundAtt {
		t.Fatalf("pending skill candidate missing from AttentionService: %+v", attResp.GetRows())
	}

	// Accept candidate -> installed disabled with zero grants.
	accCand, err := skillPub.AcceptSkillProposal(pubCtx, &turingv1.AcceptSkillProposalRequest{
		ProposalId:         candID,
		ExpectedBundleHash: candHash,
	})
	if err != nil {
		t.Fatalf("AcceptSkillProposal: %v", err)
	}
	if accCand.GetSkill().GetEnabled() || !accCand.GetRequiresCapabilityRegrant() {
		t.Fatalf("accepted candidate = %+v", accCand)
	}

	// Grant & enable, enqueue a fresh turn whose frozen snapshot includes the
	// skill, read revision, propose improvement, accept, and roll back.
	if _, err := skillPub.SetSkillCapabilityGrant(pubCtx, &turingv1.SetSkillCapabilityGrantRequest{
		SkillId: "engineering/release-check", Capability: "files.read", Granted: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := skillPub.SetSkillEnabled(pubCtx, &turingv1.SetSkillEnabledRequest{
		SkillId: "engineering/release-check", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	sess2, err := application.Repository.CreateSession(context.Background(), "Improve release check")
	if err != nil {
		t.Fatal(err)
	}
	enq2, err := application.Repository.EnqueueUserMessage(context.Background(), repository.EnqueueUserMessageInput{
		SessionID: sess2.SessionID,
		AgentID:   "general_assistant",
		Content:   "Improve the release check skill.",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed2, err := application.Repository.ClaimNextCompatibleJobWithLimit(context.Background(), "general_assistant", "w2", 0, 0, nil, nil)
	if err != nil || claimed2.RunID != enq2.RunID {
		t.Fatalf("claim job 2: %+v, %v", claimed2, err)
	}
	revArgs, _ := structpb.NewStruct(map[string]any{"skill_id": "engineering/release-check"})
	revResp, err := skillInt.CallSkillTool(rtCtx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		AssignmentAttemptId: claimed2.AssignmentAttemptID,
		ToolCallId:          "tc_e2e_2",
		ToolName:            "skills.get_revision",
		Args:                revArgs,
	})
	if err != nil {
		t.Fatalf("CallSkillTool(get_revision): %v", err)
	}
	baseSHA := revResp.GetResult().GetFields()["base_revision_sha256"].GetStringValue()

	impArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":             "engineering/release-check",
		"base_revision_sha256": baseSHA,
		"proposed_skill_md":    "---\nname: Release Check\ndescription: Pre-release checks v2\nrequires:\n  - files.read\n  - system.info\n---\nVerify tests, changelog, and version.\n",
		"rationale":            "Also check version metadata.",
		"usage_evidence":       "Missed version bump on last release.",
	})
	impResp, err := skillInt.CallSkillTool(rtCtx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		AssignmentAttemptId: claimed2.AssignmentAttemptID,
		ToolCallId:          "tc_e2e_3",
		ToolName:            "skills.propose_improvement",
		Args:                impArgs,
	})
	if err != nil {
		t.Fatalf("CallSkillTool(propose_improvement): %v", err)
	}
	impID := impResp.GetResult().GetFields()["proposal_id"].GetStringValue()
	impHash := impResp.GetResult().GetFields()["bundle_hash"].GetStringValue()

	accImp, err := skillPub.AcceptSkillProposal(pubCtx, &turingv1.AcceptSkillProposalRequest{
		ProposalId:         impID,
		ExpectedBundleHash: impHash,
	})
	if err != nil {
		t.Fatalf("AcceptSkillProposal(improvement): %v", err)
	}
	if accImp.GetSkill().GetEnabled() || !accImp.GetRequiresCapabilityRegrant() || len(accImp.GetSkill().GetGrantedCapabilities()) != 0 {
		t.Fatalf("accepted improvement must be disabled with zero grants: %+v", accImp)
	}

	rbImp, err := skillPub.RollbackSkillProposal(pubCtx, &turingv1.RollbackSkillProposalRequest{ProposalId: impID})
	if err != nil {
		t.Fatalf("RollbackSkillProposal: %v", err)
	}
	if rbImp.GetRemoved() || !strings.Contains(rbImp.GetSkill().GetBody(), "Verify tests and changelog.") {
		t.Fatalf("rolled back skill = %+v", rbImp)
	}
}
