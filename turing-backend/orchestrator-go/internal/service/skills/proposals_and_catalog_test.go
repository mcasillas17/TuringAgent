package skills

import (
	"context"
	"strings"
	"sync"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/curatedcatalog"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type recordingAttentionHints struct {
	mu    sync.Mutex
	count int
}

func (r *recordingAttentionHints) PublishAttentionChanged() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.count++
}

func (r *recordingAttentionHints) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.count
}

type stubApprovalEnforcer struct {
	mu       sync.Mutex
	calls    int
	valid    map[string]bool
	consumed map[string]bool
	err      error
}

func (s *stubApprovalEnforcer) ConsumeApprovalForThirdParty(_ context.Context, approvalID, _ /*runID*/, serverName, serverID, _ /*toolName*/ string, _ map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if serverName != ServerName || serverID != "" {
		return status.Error(codes.PermissionDenied, "wrong pseudo-server identity")
	}
	if s.err != nil {
		return s.err
	}
	if !s.valid[approvalID] || s.consumed[approvalID] {
		return status.Error(codes.PermissionDenied, "missing, invalid, or already consumed approval")
	}
	if s.consumed == nil {
		s.consumed = map[string]bool{}
	}
	s.consumed[approvalID] = true
	return nil
}

func TestCuratedSkillCatalogDiscoveryAndQuarantineOnlyStaging(t *testing.T) {
	ctx := context.Background()
	server, repo, _ := newSkillService(t)
	server.SetCatalogLoader(curatedcatalog.NewLoader(""))
	pub := NewPublicServer(server)
	internal := NewInternalServer(server)

	// Internal facet must refuse catalog discovery and staging.
	if _, err := internal.ListCuratedSkillCatalog(ctx, &turingv1.ListCuratedSkillCatalogRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListCuratedSkillCatalog = %v, want PermissionDenied", err)
	}
	if _, err := internal.StageCuratedSkill(ctx, &turingv1.StageCuratedSkillRequest{EntryId: "x", ExpectedBundleSha256: "y"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal StageCuratedSkill = %v, want PermissionDenied", err)
	}

	catResp, err := pub.ListCuratedSkillCatalog(ctx, &turingv1.ListCuratedSkillCatalogRequest{Category: "engineering"})
	if err != nil {
		t.Fatalf("ListCuratedSkillCatalog: %v", err)
	}
	if len(catResp.GetEntries()) < 2 || catResp.GetRefreshPolicy() != curatedcatalog.RefreshPolicyManualLocalOnly {
		t.Fatalf("catalog response = %+v", catResp)
	}
	entry := catResp.GetEntries()[0]
	if entry.GetAlreadyInstalled() {
		t.Fatalf("fresh workspace reported entry already installed: %+v", entry)
	}

	// Digest mismatch fails closed.
	if _, err := pub.StageCuratedSkill(ctx, &turingv1.StageCuratedSkillRequest{
		EntryId:              entry.GetEntryId(),
		ExpectedBundleSha256: strings.Repeat("0", 64),
	}); status.Code(err) != codes.Aborted {
		t.Fatalf("mismatched sha = %v, want Aborted", err)
	}

	// Staging routes strictly into SKL-002 quarantine; active skills/ stays empty.
	staged, err := pub.StageCuratedSkill(ctx, &turingv1.StageCuratedSkillRequest{
		EntryId:              entry.GetEntryId(),
		ExpectedBundleSha256: entry.GetBundleSha256(),
	})
	if err != nil {
		t.Fatalf("StageCuratedSkill: %v", err)
	}
	if staged.GetOrigin() != "curated_registry" || staged.GetBundleHash() != entry.GetBundleSha256() {
		t.Fatalf("staged = %+v", staged)
	}
	listedSkills, err := repo.ListSkills(ctx)
	if err != nil || len(listedSkills) != 0 {
		t.Fatalf("curated stage mutated active skills/: %+v, %v", listedSkills, err)
	}
}

func TestSkillProposalToolsEnforceFacetsApprovalCASAndAttentionHints(t *testing.T) {
	ctx := context.Background()
	server, repo, root := newSkillService(t)
	hints := &recordingAttentionHints{}
	approvals := &stubApprovalEnforcer{
		valid: map[string]bool{"appr_valid_1": true, "appr_valid_2": true, "appr_valid_3": true},
	}
	server.SetAttentionHints(hints)
	server.SetApprovalEnforcer(approvals)

	pub := NewPublicServer(server)
	internal := NewInternalServer(server)

	// Public facet refuses internal tool discovery/dispatch; internal facet refuses owner RPCs.
	if _, err := pub.ListSkillTools(ctx, &turingv1.ListSkillToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ListSkillTools = %v, want PermissionDenied", err)
	}
	if _, err := pub.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public CallSkillTool = %v, want PermissionDenied", err)
	}
	if _, err := internal.AcceptSkillProposal(ctx, &turingv1.AcceptSkillProposalRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal AcceptSkillProposal = %v, want PermissionDenied", err)
	}

	// Register pseudo-server tool rows so policy & liveness checks find them.
	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: ServerName, ToolName: ToolGetRevision, SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: ServerName, ToolName: ToolProposeCandidate, SchemaJSON: `{}`, Policy: "approval_required"},
		{ServerName: ServerName, ToolName: ToolProposeImprovement, SchemaJSON: `{}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}

	listed, err := internal.ListSkillTools(ctx, &turingv1.ListSkillToolsRequest{})
	if err != nil || len(listed.GetTools()) != 3 {
		t.Fatalf("ListSkillTools = %+v, %v", listed, err)
	}

	// Create an active running chat job for the run.
	sess, err := repo.CreateSession(ctx, "Teach skill")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		AgentID:   "general_assistant",
		Content:   "Draft a code review skill.",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker_1", 0, 0, nil, nil)
	if err != nil || claimed.RunID == "" {
		t.Fatalf("ClaimNextCompatibleJobWithLimit = %+v, %v", claimed, err)
	}

	candidateArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":  "engineering/review-helper",
		"skill_md":  "---\nname: Review Helper\ndescription: Helps review diffs\nrequires:\n  - files.read\n---\nCheck edge cases.\n",
		"rationale": "Owner asked to capture their diff review workflow.",
	})

	// Missing approval is refused fail-closed.
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enqueued.RunID,
		ApprovalId:          "appr_wrong",
		ToolName:            ToolProposeCandidate,
		Args:                candidateArgs,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_cand",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("unapproved propose_candidate = %v, want PermissionDenied", err)
	}

	// Valid approval stages into quarantine and publishes an attention hint.
	candResp, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enqueued.RunID,
		ApprovalId:          "appr_valid_1",
		ToolName:            ToolProposeCandidate,
		Args:                candidateArgs,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_cand",
	})
	if err != nil {
		t.Fatalf("CallSkillTool(propose_candidate): %v", err)
	}
	// Reusing the same single-use approval ID for another call must fail closed.
	otherCandArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":  "engineering/reuse-attempt",
		"skill_md":  "---\nname: Reuse\ndescription: Should fail\nrequires: []\n---\nBody.\n",
		"rationale": "Replay approval test.",
	})
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enqueued.RunID,
		ApprovalId:          "appr_valid_1",
		ToolName:            ToolProposeCandidate,
		Args:                otherCandArgs,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_cand_reuse",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("reused single-use approval = %v, want PermissionDenied", err)
	}
	proposalID := candResp.GetResult().GetFields()["proposal_id"].GetStringValue()
	bundleHash := candResp.GetResult().GetFields()["bundle_hash"].GetStringValue()
	if proposalID == "" || bundleHash == "" || hints.total() != 1 {
		t.Fatalf("candResp=%+v hints=%d", candResp.GetResult().AsMap(), hints.total())
	}

	// Owner accepts candidate -> installed disabled with zero grants + hint published.
	accResp, err := pub.AcceptSkillProposal(ctx, &turingv1.AcceptSkillProposalRequest{
		ProposalId:         proposalID,
		ExpectedBundleHash: bundleHash,
	})
	if err != nil {
		t.Fatalf("AcceptSkillProposal: %v", err)
	}
	if accResp.GetSkill().GetEnabled() || !accResp.GetRequiresCapabilityRegrant() || accResp.GetRollbackId() == "" {
		t.Fatalf("AcceptSkillProposal = %+v", accResp)
	}

	// Disabled / absent-from-snapshot skill cannot be read by skills.get_revision.
	revArgs, _ := structpb.NewStruct(map[string]any{"skill_id": "engineering/review-helper"})
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enqueued.RunID,
		ToolName:            ToolGetRevision,
		Args:                revArgs,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_rev_disabled",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("get_revision on disabled skill = %v, want PermissionDenied", err)
	}

	// Grant + enable the skill and enqueue a fresh run whose frozen snapshot includes it.
	if _, err := pub.SetSkillCapabilityGrant(ctx, &turingv1.SetSkillCapabilityGrantRequest{
		SkillId: "engineering/review-helper", Capability: "files.read", Granted: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := pub.SetSkillEnabled(ctx, &turingv1.SetSkillEnabledRequest{
		SkillId: "engineering/review-helper", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	sess2, err := repo.CreateSession(ctx, "Improve skill")
	if err != nil {
		t.Fatal(err)
	}
	enq2, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess2.SessionID,
		AgentID:   "general_assistant",
		Content:   "Improve the review helper skill.",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed2, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker_2", 0, 0, nil, nil)
	if err != nil || claimed2.RunID != enq2.RunID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit(2) = %+v, %v", claimed2, err)
	}

	// Stale or empty assignment_attempt_id must fail closed.
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		ToolName:            ToolGetRevision,
		Args:                revArgs,
		AssignmentAttemptId: "stale_attempt",
		ToolCallId:          "tc_rev_stale",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale attempt = %v, want FailedPrecondition", err)
	}

	revResp, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		ToolName:            ToolGetRevision,
		Args:                revArgs,
		AssignmentAttemptId: claimed2.AssignmentAttemptID,
		ToolCallId:          "tc_rev_enabled",
	})
	if err != nil {
		t.Fatalf("CallSkillTool(get_revision): %v", err)
	}
	baseSHA := revResp.GetResult().GetFields()["base_revision_sha256"].GetStringValue()
	if len(baseSHA) != 64 {
		t.Fatalf("base_revision_sha256 = %q", baseSHA)
	}

	// Propose improvement bound to baseSHA.
	impArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":             "engineering/review-helper",
		"base_revision_sha256": baseSHA,
		"proposed_skill_md":    "---\nname: Review Helper\ndescription: Helps review diffs deeply\nrequires:\n  - files.read\n  - files.search\n---\nCheck edge cases and search callers.\n",
		"rationale":            "Also search callers when checking breaking changes.",
		"usage_evidence":       "Missed a caller regression in 2 recent PR reviews.",
		"regression_examples": []any{
			map[string]any{
				"input":             "Review renamed function",
				"expected_behavior": "Search callers before approving",
				"observed_issue":    "Only read changed file",
			},
		},
	})
	impResp, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		ApprovalId:          "appr_valid_2",
		ToolName:            ToolProposeImprovement,
		Args:                impArgs,
		AssignmentAttemptId: claimed2.AssignmentAttemptID,
		ToolCallId:          "tc_imp",
	})
	if err != nil {
		t.Fatalf("CallSkillTool(propose_improvement): %v", err)
	}
	impID := impResp.GetResult().GetFields()["proposal_id"].GetStringValue()
	impHash := impResp.GetResult().GetFields()["bundle_hash"].GetStringValue()

	// Inspect proposal via public RPC -> shows side-by-side base & proposed SKILL.md and capability delta.
	gotImp, err := pub.GetSkillProposal(ctx, &turingv1.GetSkillProposalRequest{ProposalId: impID})
	if err != nil {
		t.Fatalf("GetSkillProposal: %v", err)
	}
	if !gotImp.GetCapabilityChanged() || len(gotImp.GetAddedRequires()) != 1 || gotImp.GetAddedRequires()[0] != "files.search" ||
		len(gotImp.GetRegressionExamples()) != 1 || !strings.Contains(gotImp.GetBaseSkillMd(), "Check edge cases.") ||
		!strings.Contains(gotImp.GetProposedSkillMd(), "search callers") {
		t.Fatalf("GetSkillProposal = %+v", gotImp)
	}

	// Accept improvement -> swaps v2 disabled, clears grants, and rollback restores v1.
	accImp, err := pub.AcceptSkillProposal(ctx, &turingv1.AcceptSkillProposalRequest{
		ProposalId:         impID,
		ExpectedBundleHash: impHash,
	})
	if err != nil {
		t.Fatalf("AcceptSkillProposal(improvement): %v", err)
	}
	if accImp.GetSkill().GetEnabled() || len(accImp.GetSkill().GetGrantedCapabilities()) != 0 || !accImp.GetRequiresCapabilityRegrant() {
		t.Fatalf("accepted improvement state = %+v", accImp)
	}

	rbImp, err := pub.RollbackSkillProposal(ctx, &turingv1.RollbackSkillProposalRequest{ProposalId: impID})
	if err != nil {
		t.Fatalf("RollbackSkillProposal: %v", err)
	}
	if rbImp.GetRemoved() || !strings.Contains(rbImp.GetSkill().GetBody(), "Check edge cases.") || rbImp.GetSkill().GetEnabled() {
		t.Fatalf("rolled back improvement = %+v", rbImp)
	}

	// RejectSkillProposal discards pending proposal and publishes attention hint.
	rejArgs, _ := structpb.NewStruct(map[string]any{
		"skill_id":  "engineering/discard-me",
		"skill_md":  "---\nname: Discard Me\ndescription: Temp draft\nrequires: []\n---\nBody.\n",
		"rationale": "Test rejection flow.",
	})
	rejCand, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               enq2.RunID,
		ApprovalId:          "appr_valid_3",
		ToolName:            ToolProposeCandidate,
		Args:                rejArgs,
		AssignmentAttemptId: claimed2.AssignmentAttemptID,
		ToolCallId:          "tc_rej",
	})
	if err != nil {
		t.Fatalf("CallSkillTool(reject test): %v", err)
	}
	rejID := rejCand.GetResult().GetFields()["proposal_id"].GetStringValue()
	hintsBeforeReject := hints.total()
	rejected, err := pub.RejectSkillProposal(ctx, &turingv1.RejectSkillProposalRequest{ProposalId: rejID})
	if err != nil || rejected.GetProposal().GetStatus() != turingv1.SkillProposalStatus_SKILL_PROPOSAL_STATUS_DISCARDED {
		t.Fatalf("RejectSkillProposal = %+v, %v", rejected, err)
	}
	if hints.total() <= hintsBeforeReject {
		t.Fatalf("RejectSkillProposal did not publish attention hint")
	}

	// Channel / external MCP / inbound A2A trigger_origin runs are refused fail-closed.
	sessExt, err := repo.CreateSession(ctx, "Channel chat")
	if err != nil {
		t.Fatal(err)
	}
	extEnq, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sessExt.SessionID,
		AgentID:       "general_assistant",
		Content:       "Inbound channel message",
		TriggerOrigin: repository.RunTriggerOriginChannel,
	})
	if err != nil {
		t.Fatal(err)
	}
	extClaimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker_3", 0, 0, nil, nil)
	if err != nil || extClaimed.RunID != extEnq.RunID {
		t.Fatalf("claim channel job: %+v, %v", extClaimed, err)
	}
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               extEnq.RunID,
		ToolName:            ToolGetRevision,
		Args:                revArgs,
		AssignmentAttemptId: extClaimed.AssignmentAttemptID,
		ToolCallId:          "tc_ext_rev",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel run get_revision = %v, want PermissionDenied", err)
	}
	if _, err := internal.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
		RunId:               extEnq.RunID,
		ApprovalId:          "appr_valid_3",
		ToolName:            ToolProposeCandidate,
		Args:                rejArgs,
		AssignmentAttemptId: extClaimed.AssignmentAttemptID,
		ToolCallId:          "tc_ext_cand",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("channel run propose_candidate = %v, want PermissionDenied", err)
	}

	// Inbound tool allowlists reject skills.* proposal tools while allowing skills_list / skill_view.
	if _, err := repository.NormalizeInboundAllowedTools([]string{"skills/skills.propose_candidate"}); err == nil {
		t.Fatal("NormalizeInboundAllowedTools accepted skills/skills.propose_candidate")
	}
	if _, err := repository.NormalizeInboundAllowedTools([]string{"skills/skills.get_revision"}); err == nil {
		t.Fatal("NormalizeInboundAllowedTools accepted skills/skills.get_revision")
	}
	if got, err := repository.NormalizeInboundAllowedTools([]string{"skills/skill_view", "skills/skills_list"}); err != nil || len(got) != 2 {
		t.Fatalf("NormalizeInboundAllowedTools valid skills loaders = %v, %v", got, err)
	}
	_ = root
}
