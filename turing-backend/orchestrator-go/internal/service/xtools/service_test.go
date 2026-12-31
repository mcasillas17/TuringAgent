package xtools

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	xtoolrt "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type countingHints struct{ count int }

func (h *countingHints) PublishAttentionChanged() { h.count++ }

type countingNotifier struct{ count int }

func (n *countingNotifier) NotifyMCPRegistryChanged(context.Context) error {
	n.count++
	return nil
}

type xtoolsHarness struct {
	repo      *repository.Repository
	audit     *auditsvc.Server
	approvals *approvalsvc.Server
	server    *Server
	hints     *countingHints
	notifier  *countingNotifier
}

func newHarness(t *testing.T, enabled bool) *xtoolsHarness {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	bus := eventsvc.NewBus(16)
	audit := auditsvc.New(repo)
	approvals := approvalsvc.New(repo, bus, "test-jwt-secret", time.Minute)
	runner, err := xtoolrt.NewRunner(xtoolrt.RunnerConfig{
		WorkspaceRoot:  filepath.Join(t.TempDir(), "xtools"),
		MaxTimeoutMS:   5000,
		MaxOutputBytes: 4096,
	})
	if err != nil {
		t.Fatal(err)
	}
	approvals.SetXToolPreviewConfig(func() bool { return enabled }, runner.NetworkIsolated, runner.MaxTimeoutMS(), runner.MaxOutputBytes())
	srv := New(repo, runner, enabled, audit)
	srv.SetApprovalEnforcer(approvals)
	hints := &countingHints{}
	notifier := &countingNotifier{}
	srv.SetAttentionHints(hints)
	srv.SetRegistryChangeNotifier(notifier)
	return &xtoolsHarness{
		repo:      repo,
		audit:     audit,
		approvals: approvals,
		server:    srv,
		hints:     hints,
		notifier:  notifier,
	}
}

func seedActiveRun(t *testing.T, repo *repository.Repository, tools []repository.DiscoveredTool) repository.Job {
	t.Helper()
	ctx := context.Background()
	if err := repo.UpsertTools(ctx, tools); err != nil {
		t.Fatal(err)
	}
	session, err := repo.CreateSession(ctx, "XTools test session")
	if err != nil {
		t.Fatal(err)
	}
	selected := make([]string, 0, len(tools))
	for _, tool := range tools {
		selected = append(selected, tool.ServerName+"/"+tool.ToolName)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:            session.SessionID,
		AgentID:              "general_assistant",
		Content:              "run tool",
		ContentType:          "text",
		ModelProvider:        "ollama",
		Model:                "qwen2.5:7b",
		SelectedTools:        selected,
		EnforceSelectedTools: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-1", 10, time.Minute, &repository.WorkerRoutingCapabilities{
		Models:              []repository.RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768}},
		Tools:               selected,
		MaxConcurrentRuns:   10,
		TeamProtocolVersion: 1,
	}, nil)
	if err != nil || claimed.RunID != enqueued.RunID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit: %v (claimed=%+v want=%s)", err, claimed, enqueued.RunID)
	}
	return claimed
}

func createAndReviewApproval(t *testing.T, h *xtoolsHarness, runID, toolName string, args map[string]any) (string, *turingv1.ApprovalDetails) {
	t.Helper()
	ctx := context.Background()
	canonical, err := safejson.MarshalCanonical(args)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(canonical)
	argsHash := "sha256:" + fmt.Sprintf("%x", sum[:])
	if err := h.repo.RecordToolCallBefore(ctx, repository.ToolCallRecord{
		ToolCallID: "tc-1",
		RunID:      runID,
		Status:     "approval_required",
	}, "general_assistant", ServerName, toolName, string(canonical), argsHash); err != nil {
		t.Fatalf("RecordToolCallBefore: %v", err)
	}
	approvalID, err := h.approvals.CreateApprovalForTool(ctx, runID, "tc-1", "general_assistant", toolName, args)
	if err != nil {
		t.Fatalf("CreateApprovalForTool: %v", err)
	}
	details, err := h.approvals.GetApprovalDetails(ctx, &turingv1.GetApprovalDetailsRequest{ApprovalId: approvalID})
	if err != nil {
		t.Fatalf("GetApprovalDetails: %v", err)
	}
	return approvalID, details
}

func TestXToolsDisabledByDefaultWithholdsDiscoveryAndExecution(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, false)
	listed, err := h.server.ListXTools(ctx, &turingv1.ListXToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.GetTools()) != 0 {
		t.Fatalf("ListXTools when disabled = %+v, want empty", listed.GetTools())
	}
	args, _ := structpb.NewStruct(map[string]any{})
	_, err = h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId: "run-1", ToolName: ToolProposeCandidate, Args: args,
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("CallXTool when disabled = %v, want FailedPrecondition", err)
	}
}

func TestCandidateProposeReviewApproveEnableAndExecuteWithTUR021Preview(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)
	t.Setenv("TURING_CLIENT_API_KEY", "super-secret-client-key-must-never-leak")
	t.Setenv("GH_TOKEN", "ghp_must_never_leak_sentinel")

	// 1. Model proposes a tool candidate via xtools.propose_candidate -> staged inert & disabled!
	proposeJob := seedActiveRun(t, h.repo, []repository.DiscoveredTool{{
		ServerName: ServerName,
		ToolName:   ToolProposeCandidate,
		SchemaJSON: `{"type":"object"}`,
		Policy:     "safe",
	}})
	proposeRunID := proposeJob.RunID
	sourceV1 := "printf '%s:' \"$FORMAT_MODE\"; cat \"$TURING_XTOOL_INPUT_FILE\"\n"
	proposeArgs, err := structpb.NewStruct(map[string]any{
		"name":              "echo_json",
		"display_name":      "Echo JSON",
		"description":       "Echoes validated JSON input from sandbox",
		"runtime":           "posix_sh",
		"input_schema_json": `{"type":"object","additionalProperties":false,"required":["msg"],"properties":{"msg":{"type":"string"}}}`,
		"source_code":       sourceV1,
		"declared_env":      []any{"FORMAT_MODE=compact"},
		"timeout_ms":        3000,
		"max_output_bytes":  2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	proposeResp, err := h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId:    proposeRunID,
		ToolName: ToolProposeCandidate,
		Args:     proposeArgs,
	})
	if err != nil {
		t.Fatalf("propose_candidate failed: %v", err)
	}
	proposedMap := proposeResp.GetResult().AsMap()
	candidateID := proposedMap["candidate_id"].(string)
	sourceHashV1 := proposedMap["source_sha256"].(string)
	if proposedMap["staged"] != true || proposedMap["status"] != "pending_review" || proposedMap["enabled"] != false {
		t.Fatalf("proposed candidate must be staged pending_review & disabled: %+v", proposedMap)
	}
	// Re-proposing duplicate name returns a recoverable structured result (never kills the run).
	dupResp, err := h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId:    proposeRunID,
		ToolName: ToolProposeCandidate,
		Args:     proposeArgs,
	})
	if err != nil {
		t.Fatalf("duplicate propose_candidate returned fatal RPC error: %v", err)
	}
	if dupMap := dupResp.GetResult().AsMap(); dupMap["staged"] != false || dupMap["error_code"] != "candidate_name_taken" {
		t.Fatalf("duplicate propose_candidate result = %+v, want staged=false + candidate_name_taken", dupMap)
	}
	if h.hints.count == 0 {
		t.Fatal("expected PublishAttentionChanged hint when model proposed candidate")
	}

	// Candidate is NOT listed as executable before owner review + enablement.
	listed, err := h.server.ListXTools(ctx, &turingv1.ListXToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range listed.GetTools() {
		if d.GetToolName() == "xtools.echo_json" {
			t.Fatal("pending candidate must never appear in ListXTools")
		}
	}

	// 2. Owner approves exact SHA-256 (still disabled!) then explicitly enables.
	approved, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  candidateID,
		SourceSha256: sourceHashV1,
	})
	if err != nil || approved.GetStatus() != turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_APPROVED || approved.GetEnabled() {
		t.Fatalf("ApproveToolCandidate = %+v, err=%v", approved, err)
	}
	enabled, err := h.server.SetToolCandidateEnabled(ctx, &turingv1.SetToolCandidateEnabledRequest{
		CandidateId:  candidateID,
		Enabled:      true,
		SourceSha256: sourceHashV1,
	})
	if err != nil || !enabled.GetEnabled() {
		t.Fatalf("SetToolCandidateEnabled = %+v, err=%v", enabled, err)
	}

	// Now xtools.echo_json is listed with Policy=APPROVAL_REQUIRED.
	listed, err = h.server.ListXTools(ctx, &turingv1.ListXToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	foundEnabled := false
	for _, d := range listed.GetTools() {
		if d.GetToolName() == "xtools.echo_json" {
			foundEnabled = true
			if d.GetPolicy() != turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED {
				t.Fatalf("xtools.echo_json policy = %v, want APPROVAL_REQUIRED", d.GetPolicy())
			}
		}
	}
	if !foundEnabled {
		t.Fatalf("enabled xtools.echo_json missing from ListXTools: %+v", listed.GetTools())
	}

	// 3. Seed an active run for xtools.echo_json with a TAMPERED "safe" DB
	// policy row and verify CallXTool STILL refuses execution without approval!
	execJob := seedActiveRun(t, h.repo, []repository.DiscoveredTool{{
		ServerName: ServerName,
		ToolName:   "xtools.echo_json",
		SchemaJSON: `{"type":"object"}`,
		Policy:     "safe",
	}})
	execRunID := execJob.RunID
	callArgsMap := map[string]any{"msg": "hello sandbox"}
	callArgsStruct, _ := structpb.NewStruct(callArgsMap)

	if _, err := h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId:    execRunID,
		ToolName: "xtools.echo_json",
		Args:     callArgsStruct,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("CallXTool without approval = %v, want FailedPrecondition even when DB policy is safe", err)
	}

	// 4. Create TUR-021 approval, inspect XToolExecutionPreview (honest NetworkDisabled=false!),
	// approve with preview_hash + args_hash, and execute!
	approvalID, details := createAndReviewApproval(t, h, execRunID, "xtools.echo_json", callArgsMap)
	if details.GetPreviewState() != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY || !details.GetCanApprove() {
		t.Fatalf("preview state=%v canApprove=%v, want READY+true", details.GetPreviewState(), details.GetCanApprove())
	}
	xtPreview := details.GetXtoolPreview()
	if xtPreview == nil || xtPreview.GetSourceSha256() != sourceHashV1 || xtPreview.GetTimeoutMs() != 3000 || xtPreview.GetMaxOutputBytes() != 2048 || xtPreview.GetNetworkDisabled() || !xtPreview.GetEphemeralWorkspace() {
		t.Fatalf("unexpected XToolExecutionPreview: %+v", xtPreview)
	}
	if _, err := h.approvals.ApproveApproval(ctx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  approvalID,
		PreviewHash: details.GetPreviewHash(),
		ArgsHash:    details.GetArgsHash(),
	}); err != nil {
		t.Fatalf("ApproveApproval: %v", err)
	}
	if _, err := h.repo.ResumeApprovedRun(ctx, repository.ResumeApprovedRunInput{
		RunID:                execRunID,
		ApprovalID:           approvalID,
		WorkerID:             "worker-1",
		AssignmentAttemptID:  execJob.AssignmentAttemptID,
		ExpectedStateVersion: execJob.ExpectedStateVersion + 1,
	}); err != nil {
		t.Fatalf("ResumeApprovedRun: %v", err)
	}

	execResp, err := h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId:      execRunID,
		ApprovalId: approvalID,
		ToolName:   "xtools.echo_json",
		Args:       callArgsStruct,
	})
	if err != nil {
		t.Fatalf("CallXTool after approval failed: %v", err)
	}
	outMap := execResp.GetResult().AsMap()
	if outMap["outcome"] != "succeeded" || outMap["source_sha256"] != sourceHashV1 {
		t.Fatalf("unexpected execution output: %+v", outMap)
	}
	content := outMap["content"].(string)
	if !strings.Contains(content, "compact:") || !strings.Contains(content, "hello sandbox") || !strings.Contains(content, "XTOOL_OUTPUT") {
		t.Fatalf("framed output missing declared env / payload / label: %q", content)
	}
	if strings.Contains(content, "super-secret-client-key") || strings.Contains(content, "ghp_must_never_leak") {
		t.Fatalf("secret leaked in tool output: %q", content)
	}

	// 5. Updating source invalidates approval, disables tool, computes diff,
	// and renders any existing preview STALE.
	edited, err := h.server.UpdateToolCandidate(ctx, &turingv1.UpdateToolCandidateRequest{
		CandidateId:     candidateID,
		DisplayName:     "Echo JSON v2",
		Description:     "Echoes validated JSON input v2",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","additionalProperties":false,"required":["msg"],"properties":{"msg":{"type":"string"}}}`,
		SourceCode:      "echo v2\n",
		TimeoutMs:       3000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatalf("UpdateToolCandidate: %v", err)
	}
	if edited.GetStatus() != turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_PENDING_REVIEW || edited.GetEnabled() {
		t.Fatalf("edited candidate should be pending_review & disabled: %+v", edited)
	}
	if !strings.Contains(edited.GetSourceDiff(), "-printf") || !strings.Contains(edited.GetSourceDiff(), "+echo v2") {
		t.Fatalf("expected unified source diff, got %q", edited.GetSourceDiff())
	}
}

func TestXToolApprovalPreviewBecomesStaleWhenCandidateEdited(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)
	created, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "stale_check",
		DisplayName:     "Stale Check",
		Description:     "Checks preview staleness",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","additionalProperties":false,"properties":{"v":{"type":"string"}}}`,
		SourceCode:      "echo v1\n",
		TimeoutMs:       2000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  created.GetCandidateId(),
		SourceSha256: created.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.SetToolCandidateEnabled(ctx, &turingv1.SetToolCandidateEnabledRequest{
		CandidateId:  created.GetCandidateId(),
		Enabled:      true,
		SourceSha256: created.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	staleJob := seedActiveRun(t, h.repo, []repository.DiscoveredTool{{
		ServerName: ServerName,
		ToolName:   "xtools.stale_check",
		SchemaJSON: `{"type":"object"}`,
		Policy:     "approval_required",
	}})
	runID := staleJob.RunID
	approvalID, details := createAndReviewApproval(t, h, runID, "xtools.stale_check", map[string]any{"v": "1"})
	if details.GetPreviewState() != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY {
		t.Fatalf("initial preview state = %v, want READY", details.GetPreviewState())
	}

	// Mutate candidate before owner clicks Approve -> preview MUST go STALE and Approve MUST fail closed!
	if _, err := h.server.UpdateToolCandidate(ctx, &turingv1.UpdateToolCandidateRequest{
		CandidateId:     created.GetCandidateId(),
		DisplayName:     "Stale Check",
		Description:     "Checks preview staleness",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","additionalProperties":false,"properties":{"v":{"type":"string"}}}`,
		SourceCode:      "echo tampered\n",
		TimeoutMs:       2000,
		MaxOutputBytes:  2048,
	}); err != nil {
		t.Fatal(err)
	}
	reread, err := h.approvals.GetApprovalDetails(ctx, &turingv1.GetApprovalDetailsRequest{ApprovalId: approvalID})
	if err != nil {
		t.Fatal(err)
	}
	if reread.GetPreviewState() != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_STALE || reread.GetCanApprove() {
		t.Fatalf("reread state=%v canApprove=%v, want STALE+false", reread.GetPreviewState(), reread.GetCanApprove())
	}
	if _, err := h.approvals.ApproveApproval(ctx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  approvalID,
		PreviewHash: details.GetPreviewHash(),
		ArgsHash:    details.GetArgsHash(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("ApproveApproval on stale xtool preview = %v, want FailedPrecondition", err)
	}
}

func TestPublicAndInternalFacetsIsolateMethods(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)
	pub := NewPublicServer(h.server)
	internal := NewInternalServer(h.server)

	if _, err := pub.ListXTools(ctx, &turingv1.ListXToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ListXTools = %v, want PermissionDenied", err)
	}
	if _, err := pub.CallXTool(ctx, &turingv1.CallXToolRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public CallXTool = %v, want PermissionDenied", err)
	}
	if _, err := internal.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal CreateToolCandidate = %v, want PermissionDenied", err)
	}
	if _, err := internal.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ApproveToolCandidate = %v, want PermissionDenied", err)
	}
}

func TestCancelledExecutionIsDurablyAuditedAndProjected(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)
	created, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "slow_tool",
		DisplayName:     "Slow Tool",
		Description:     "Sleeps so cancellation can interrupt it",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "sleep 30\n",
		TimeoutMs:       5000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  created.GetCandidateId(),
		SourceSha256: created.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.SetToolCandidateEnabled(ctx, &turingv1.SetToolCandidateEnabledRequest{
		CandidateId:  created.GetCandidateId(),
		Enabled:      true,
		SourceSha256: created.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	job := seedActiveRun(t, h.repo, []repository.DiscoveredTool{{
		ServerName: ServerName,
		ToolName:   "xtools.slow_tool",
		SchemaJSON: `{"type":"object"}`,
		Policy:     "approval_required",
	}})
	approvalID, details := createAndReviewApproval(t, h, job.RunID, "xtools.slow_tool", map[string]any{})
	if _, err := h.approvals.ApproveApproval(ctx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  approvalID,
		PreviewHash: details.GetPreviewHash(),
		ArgsHash:    details.GetArgsHash(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.ResumeApprovedRun(ctx, repository.ResumeApprovedRunInput{
		RunID:                job.RunID,
		ApprovalID:           approvalID,
		WorkerID:             "worker-1",
		AssignmentAttemptID:  job.AssignmentAttemptID,
		ExpectedStateVersion: job.ExpectedStateVersion + 1,
	}); err != nil {
		t.Fatal(err)
	}

	callCtx, cancel := context.WithCancel(ctx)
	go func() {
		time.Sleep(150 * time.Millisecond)
		cancel()
	}()
	emptyArgs, _ := structpb.NewStruct(map[string]any{})
	resp, err := h.server.CallXTool(callCtx, &turingv1.CallXToolRequest{
		RunId:      job.RunID,
		ApprovalId: approvalID,
		ToolName:   "xtools.slow_tool",
		Args:       emptyArgs,
	})
	if err != nil {
		t.Fatalf("CallXTool on cancel returned error: %v", err)
	}
	if resp.GetResult().AsMap()["outcome"] != "cancelled" {
		t.Fatalf("outcome = %v, want cancelled", resp.GetResult().AsMap()["outcome"])
	}

	// Audit row MUST be persisted even though callCtx was already cancelled!
	actionFilter := "xtool.executed"
	entries, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &actionFilter})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range entries.GetEntries() {
		if entry.GetPayload().GetToolName() == "xtools.slow_tool" && entry.GetPayload().GetStatus() == "cancelled" {
			found = true
		}
	}
	if !found {
		t.Fatalf("cancelled xtool.executed audit row missing or unprojected: %+v", entries.GetEntries())
	}
}

func TestXToolNameCollisionWithholdsListingAndCall(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)
	if _, err := h.repo.ImportMCPServer(ctx, repository.ImportedMCPServer{
		Name: "xtools",
		URL:  "https://legacy.example/mcp",
		Tier: repository.MCPServerTierRemoteURL,
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := h.server.ListXTools(ctx, &turingv1.ListXToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.GetTools()) != 0 {
		t.Fatalf("ListXTools with colliding MCP server = %+v, want empty", listed.GetTools())
	}
	args, _ := structpb.NewStruct(map[string]any{})
	if _, err := h.server.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId: "run-1", ToolName: ToolProposeCandidate, Args: args,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("CallXTool with collision = %v, want FailedPrecondition", err)
	}
}
