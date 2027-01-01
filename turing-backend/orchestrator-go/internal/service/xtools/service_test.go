package xtools

import (
	"context"
	"crypto/sha256"
	"errors"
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
	runner, err := xtoolrt.NewRunner(xtoolrt.RunnerConfig{
		WorkspaceRoot:  filepath.Join(t.TempDir(), "xtools"),
		MaxTimeoutMS:   5000,
		MaxOutputBytes: 4096,
	})
	if err != nil {
		t.Fatal(err)
	}
	return newHarnessWithRunner(t, enabled, runner)
}

func newHarnessWithRunner(t *testing.T, enabled bool, runner Runner) *xtoolsHarness {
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
	approvals.SetXToolPreviewConfig(
		func() bool { return enabled },
		runner.NetworkIsolated,
		func() string { return string(runner.SandboxMode()) },
		runner.MaxTimeoutMS(),
		runner.MaxOutputBytes(),
	)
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
	if _, err := internal.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal TestXToolCandidate = %v, want PermissionDenied", err)
	}
	if _, err := internal.ListXToolRevisions(ctx, &turingv1.ListXToolRevisionsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListXToolRevisions = %v, want PermissionDenied", err)
	}
	if _, err := internal.RollbackXToolCandidate(ctx, &turingv1.RollbackXToolCandidateRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal RollbackXToolCandidate = %v, want PermissionDenied", err)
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

func TestPreApprovalSandboxTestFixturesRedactionAndClearOnEdit(t *testing.T) {
	ctx := context.Background()
	disabled := newHarness(t, false)
	stagedDisabled, err := disabled.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "disabled_test",
		DisplayName:     "Disabled Test",
		Description:     "Cannot run tests when TURING_XTOOLS_ENABLED=false",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo nope\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disabled.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               stagedDisabled.GetCandidateId(),
		SourceSha256:              stagedDisabled.GetSourceSha256(),
		AllowUnisolatedSubprocess: true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("TestXToolCandidate when disabled = %v, want FailedPrecondition", err)
	}

	h := newHarness(t, true)
	// Script echoes input JSON and a secret-shaped token so we verify redaction.
	src1 := "cat \"$TURING_XTOOL_INPUT_FILE\"; printf '\\nTOKEN=ghp_supersecretfixture12345\\n'\n"
	created, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "fixture_demo",
		DisplayName:     "Fixture Demo",
		Description:     "Echoes JSON input for pre-approval sandbox testing",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","additionalProperties":false,"required":["msg"],"properties":{"msg":{"type":"string"}}}`,
		SourceCode:      src1,
		TimeoutMs:       3000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Missing source_sha256 fails closed.
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		AllowUnisolatedSubprocess: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("missing source_sha256 err = %v, want InvalidArgument", err)
	}

	// Subprocess mode refuses unisolated test execution without explicit acknowledgement.
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  created.GetCandidateId(),
		SourceSha256: created.GetSourceSha256(),
		TestCases:    []*turingv1.XToolTestCase{{Name: "ok", InputJson: `{"msg":"hi"}`}},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("subprocess test without allow_unisolated_subprocess err = %v, want FailedPrecondition", err)
	}

	// Schema-invalid fixture input is rejected fail-closed before execution.
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		SourceSha256:              created.GetSourceSha256(),
		AllowUnisolatedSubprocess: true,
		TestCases:                 []*turingv1.XToolTestCase{{Name: "bad", InputJson: `{"wrong":1}`}},
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid fixture schema err = %v, want InvalidArgument", err)
	}

	// More than MaxTestCasesPerRun is rejected fail-closed.
	tooMany := make([]*turingv1.XToolTestCase, xtoolrt.MaxTestCasesPerRun+1)
	for i := range tooMany {
		tooMany[i] = &turingv1.XToolTestCase{Name: fmt.Sprintf("c%d", i), InputJson: `{"msg":"hi"}`}
	}
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		SourceSha256:              created.GetSourceSha256(),
		AllowUnisolatedSubprocess: true,
		TestCases:                 tooMany,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("too many test cases err = %v, want InvalidArgument", err)
	}

	// Mismatched hash binding fails closed.
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		SourceSha256:              strings.Repeat("0", 64),
		AllowUnisolatedSubprocess: true,
		TestCases:                 []*turingv1.XToolTestCase{{Name: "ok", InputJson: `{"msg":"hello"}`}},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("mismatched hash err = %v, want FailedPrecondition", err)
	}

	// Pre-approval test run succeeds WITHOUT approval or enablement and redacts secrets.
	testResp, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		SourceSha256:              created.GetSourceSha256(),
		AllowUnisolatedSubprocess: true,
		TestCases: []*turingv1.XToolTestCase{
			{
				Name:                   "happy",
				InputJson:              `{"msg":"sandbox-works"}`,
				ExpectedExitCode:       0,
				ExpectedStdoutContains: "sandbox-works",
			},
			{
				Name:                   "missing-match",
				InputJson:              `{"msg":"other"}`,
				ExpectedExitCode:       0,
				ExpectedStdoutContains: "does-not-exist",
			},
		},
	})
	if err != nil {
		t.Fatalf("TestXToolCandidate: %v", err)
	}
	if len(testResp.GetResults()) != 2 || !testResp.GetResults()[0].GetPassed() || testResp.GetResults()[1].GetPassed() {
		t.Fatalf("unexpected per-case results: %+v", testResp.GetResults())
	}
	summary := testResp.GetSummary()
	if summary == nil || summary.GetPassed() || summary.GetPassedCount() != 1 || summary.GetFailedCount() != 1 ||
		summary.GetSourceSha256() != created.GetSourceSha256() || summary.GetSandboxMode() != "subprocess" || summary.GetNetworkIsolated() {
		t.Fatalf("unexpected mixed test summary: %+v", summary)
	}
	if strings.Contains(summary.GetOutputPreview(), "ghp_supersecretfixture12345") ||
		strings.Contains(testResp.GetResults()[0].GetStdoutPreview(), "ghp_supersecretfixture12345") {
		t.Fatalf("secret leaked in test output preview: %q", summary.GetOutputPreview())
	}
	if !strings.Contains(summary.GetOutputPreview(), "[redacted]") {
		t.Fatalf("expected [redacted] marker in preview: %q", summary.GetOutputPreview())
	}

	// Passing test run persists hash-bound pass badge on GetToolCandidate.
	passResp, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:               created.GetCandidateId(),
		SourceSha256:              created.GetSourceSha256(),
		AllowUnisolatedSubprocess: true,
		TestCases: []*turingv1.XToolTestCase{{
			Name:                   "happy",
			InputJson:              `{"msg":"ok"}`,
			ExpectedExitCode:       0,
			ExpectedStdoutContains: "ok",
		}},
	})
	if err != nil {
		t.Fatalf("passing TestXToolCandidate: %v", err)
	}
	if !passResp.GetSummary().GetPassed() || passResp.GetSummary().GetPassedCount() != 1 || passResp.GetSummary().GetFailedCount() != 0 {
		t.Fatalf("expected passing summary, got %+v", passResp.GetSummary())
	}
	reread, err := h.server.GetToolCandidate(ctx, &turingv1.GetToolCandidateRequest{CandidateId: created.GetCandidateId()})
	if err != nil {
		t.Fatal(err)
	}
	if reread.GetLastTestSummary() == nil || !reread.GetLastTestSummary().GetPassed() {
		t.Fatalf("persisted LastTestSummary missing on GetToolCandidate: %+v", reread)
	}

	// Audit entry xtool.candidate.tested is projected content-free.
	testedAction := "xtool.candidate.tested"
	auditResp, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &testedAction})
	if err != nil {
		t.Fatal(err)
	}
	if len(auditResp.GetEntries()) < 2 || auditResp.GetEntries()[0].GetPayload().GetToolName() != "xtools.fixture_demo" {
		t.Fatalf("xtool.candidate.tested audit rows missing or unprojected: %+v", auditResp.GetEntries())
	}

	// Editing the candidate MUST clear the prior test summary!
	edited, err := h.server.UpdateToolCandidate(ctx, &turingv1.UpdateToolCandidateRequest{
		CandidateId:     created.GetCandidateId(),
		DisplayName:     "Fixture Demo v2",
		Description:     "Edited source clears prior test pass",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","additionalProperties":false,"required":["msg"],"properties":{"msg":{"type":"string"}}}`,
		SourceCode:      "echo edited\n",
		TimeoutMs:       3000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatalf("UpdateToolCandidate: %v", err)
	}
	if edited.GetLastTestSummary() != nil {
		t.Fatalf("editing candidate must clear LastTestSummary, got %+v", edited.GetLastTestSummary())
	}
}

func TestImmutableRevisionsAndCompareAndSetRollback(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, true)

	// Stage & approve v1 -> Revision 1.
	v1, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "rev_demo",
		DisplayName:     "Rev Demo v1",
		Description:     "First version",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo v1\n",
		DeclaredEnv:     []string{"MODE=v1"},
		TimeoutMs:       2000,
		MaxOutputBytes:  2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	v1Approved, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  v1.GetCandidateId(),
		SourceSha256: v1.GetSourceSha256(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if v1Approved.GetRevisionCount() != 1 {
		t.Fatalf("v1Approved.RevisionCount = %d, want 1", v1Approved.GetRevisionCount())
	}

	// Edit to v2, approve, and enable -> Revision 2.
	v2, err := h.server.UpdateToolCandidate(ctx, &turingv1.UpdateToolCandidateRequest{
		CandidateId:     v1.GetCandidateId(),
		DisplayName:     "Rev Demo v2",
		Description:     "Second version",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo v2\n",
		DeclaredEnv:     []string{"MODE=v2"},
		TimeoutMs:       4000,
		MaxOutputBytes:  4096,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  v2.GetCandidateId(),
		SourceSha256: v2.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.server.SetToolCandidateEnabled(ctx, &turingv1.SetToolCandidateEnabledRequest{
		CandidateId:  v2.GetCandidateId(),
		Enabled:      true,
		SourceSha256: v2.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}

	revs, err := h.server.ListXToolRevisions(ctx, &turingv1.ListXToolRevisionsRequest{CandidateId: v1.GetCandidateId()})
	if err != nil {
		t.Fatal(err)
	}
	if len(revs.GetRevisions()) != 2 {
		t.Fatalf("len(revisions) = %d, want 2", len(revs.GetRevisions()))
	}
	// Newest first: revision 2, then revision 1.
	rev2 := revs.GetRevisions()[0]
	rev1 := revs.GetRevisions()[1]
	if rev2.GetRevisionNumber() != 2 || rev1.GetRevisionNumber() != 1 || rev1.GetSourceSha256() != v1.GetSourceSha256() {
		t.Fatalf("unexpected revision order/hashes: rev2=%+v rev1=%+v", rev2, rev1)
	}

	// CAS check: stale expected_current_source_sha256 fails closed.
	if _, err := h.server.RollbackXToolCandidate(ctx, &turingv1.RollbackXToolCandidateRequest{
		CandidateId:                 v1.GetCandidateId(),
		TargetRevisionId:            rev1.GetRevisionId(),
		ExpectedCurrentSourceSha256: v1.GetSourceSha256(), // stale; current is v2!
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale CAS rollback err = %v, want FailedPrecondition", err)
	}

	// Valid CAS rollback restores v1 safely (approved, disabled, cleared tests) and appends revision 3.
	notifierBefore := h.notifier.count
	rolled, err := h.server.RollbackXToolCandidate(ctx, &turingv1.RollbackXToolCandidateRequest{
		CandidateId:                 v1.GetCandidateId(),
		TargetRevisionId:            rev1.GetRevisionId(),
		ExpectedCurrentSourceSha256: v2.GetSourceSha256(),
	})
	if err != nil {
		t.Fatalf("RollbackXToolCandidate: %v", err)
	}
	gotCand := rolled.GetCandidate()
	gotRev := rolled.GetAppliedRevision()
	if gotCand.GetSourceCode() != "echo v1\n" || gotCand.GetSourceSha256() != v1.GetSourceSha256() ||
		gotCand.GetStatus() != turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_APPROVED ||
		gotCand.GetEnabled() || gotCand.GetRevisionCount() != 3 || gotCand.GetLastTestSummary() != nil {
		t.Fatalf("unexpected rolled-back candidate: %+v", gotCand)
	}
	if gotRev.GetRevisionNumber() != 3 || gotRev.GetAction() != "rolled_back" || gotRev.GetRolledBackFromRevisionId() != rev1.GetRevisionId() {
		t.Fatalf("unexpected applied revision: %+v", gotRev)
	}
	if h.notifier.count <= notifierBefore {
		t.Fatal("rollback must notify runtime of registry change so broken v2 is removed immediately")
	}

	// Audit entry xtool.candidate.rolled_back is recorded and projected.
	rollbackAction := "xtool.candidate.rolled_back"
	auditResp, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &rollbackAction})
	if err != nil {
		t.Fatal(err)
	}
	if len(auditResp.GetEntries()) != 1 || auditResp.GetEntries()[0].GetPayload().GetStatus() != "rolled_back" {
		t.Fatalf("xtool.candidate.rolled_back audit missing: %+v", auditResp.GetEntries())
	}
}

type fakeContainerCommandExec struct {
	stdout []byte
}

func (f fakeContainerCommandExec) Run(_ context.Context, _ xtoolrt.CommandSpec, _ int) (xtoolrt.CommandResult, error) {
	return xtoolrt.CommandResult{Stdout: f.stdout, ExitCode: 0}, nil
}

func (fakeContainerCommandExec) KillContainer(context.Context, xtoolrt.CommandSpec) error {
	return nil
}

func (fakeContainerCommandExec) ReapOrphanContainers(context.Context, string, []string, string) error {
	return nil
}

func (fakeContainerCommandExec) BinaryAvailable(string) bool { return true }

type stubSandboxRunner struct {
	mode            xtoolrt.SandboxMode
	networkIsolated bool
	supports        func(xtoolrt.Runtime) bool
	execFn          func(ctx context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error)
}

func (s *stubSandboxRunner) Execute(ctx context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
	return s.execFn(ctx, req)
}
func (*stubSandboxRunner) MaxTimeoutMS() int       { return 5000 }
func (*stubSandboxRunner) MaxOutputBytes() int     { return 4096 }
func (s *stubSandboxRunner) NetworkIsolated() bool { return s.networkIsolated }
func (s *stubSandboxRunner) SandboxMode() xtoolrt.SandboxMode {
	if s.mode == "" {
		return xtoolrt.SandboxModeContainer
	}
	return s.mode
}
func (s *stubSandboxRunner) SupportsRuntime(rt xtoolrt.Runtime) bool {
	if s.supports != nil {
		return s.supports(rt)
	}
	return true
}
func (*stubSandboxRunner) AvailableRuntimes() []xtoolrt.Runtime {
	return []xtoolrt.Runtime{xtoolrt.RuntimePosixSh, xtoolrt.RuntimePython3}
}
func (*stubSandboxRunner) CleanStaleWorkspaces() error { return nil }

func TestPluggableContainerRunnerSurfacesNetworkIsolationInCatalogTestsAndPreview(t *testing.T) {
	ctx := context.Background()
	containerRunner, err := xtoolrt.NewSandboxRunner(xtoolrt.RunnerConfig{
		WorkspaceRoot:   filepath.Join(t.TempDir(), "xtools-container"),
		MaxTimeoutMS:    5000,
		MaxOutputBytes:  4096,
		SandboxMode:     xtoolrt.SandboxModeContainer,
		CommandExecutor: fakeContainerCommandExec{stdout: []byte("isolated-ok\n")},
		Container: xtoolrt.ContainerConfig{
			RuntimeBinary: "docker",
			Image:         "alpine:3.20",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := newHarnessWithRunner(t, true, containerRunner)

	catalog, err := h.server.ListToolCandidates(ctx, &turingv1.ListToolCandidatesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if catalog.GetSandboxMode() != "container" || !catalog.GetNetworkIsolated() {
		t.Fatalf("catalog sandbox disclosure = mode=%q netIso=%v, want container+true", catalog.GetSandboxMode(), catalog.GetNetworkIsolated())
	}

	created, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "isolated_tool",
		DisplayName:     "Isolated Tool",
		Description:     "Runs in container sandbox",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo isolated-ok\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Container mode does NOT need allow_unisolated_subprocess.
	testResp, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  created.GetCandidateId(),
		SourceSha256: created.GetSourceSha256(),
		TestCases:    []*turingv1.XToolTestCase{{Name: "smoke", ExpectedStdoutContains: "isolated-ok"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !testResp.GetSummary().GetPassed() || testResp.GetSummary().GetSandboxMode() != "container" || !testResp.GetSummary().GetNetworkIsolated() {
		t.Fatalf("container test summary = %+v, want passed+container+network_isolated", testResp.GetSummary())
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
		ToolName:   "xtools.isolated_tool",
		SchemaJSON: `{"type":"object"}`,
		Policy:     "approval_required",
	}})
	approvalID, details := createAndReviewApproval(t, h, job.RunID, "xtools.isolated_tool", map[string]any{})
	preview := details.GetXtoolPreview()
	if preview == nil || !preview.GetNetworkDisabled() || preview.GetSandboxMode() != "container" {
		t.Fatalf("container approval preview = %+v, want NetworkDisabled=true SandboxMode=container", preview)
	}

	// Approving under container mode, then switching active backend to subprocess,
	// MUST fail closed at ConsumeApprovalForXTool so a stronger-isolation approval
	// cannot be consumed by a weaker backend.
	if _, err := h.approvals.ApproveApproval(ctx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  approvalID,
		PreviewHash: details.GetPreviewHash(),
		ArgsHash:    details.GetArgsHash(),
	}); err != nil {
		t.Fatal(err)
	}
	h.approvals.SetXToolPreviewConfig(
		func() bool { return true },
		func() bool { return false },
		func() string { return string(xtoolrt.SandboxModeSubprocess) },
		5000,
		4096,
	)
	if err := h.approvals.ConsumeApprovalForXTool(ctx, approvalID, job.RunID, "xtools.isolated_tool", created.GetSourceSha256(), map[string]any{}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("ConsumeApprovalForXTool after downgrade to subprocess = %v, want FailedPrecondition", err)
	}
}

func TestSandboxTestFailurePathsAuditAbortsAndPreservePriorPass(t *testing.T) {
	ctx := context.Background()
	stub := &stubSandboxRunner{
		mode:            xtoolrt.SandboxModeContainer,
		networkIsolated: true,
		execFn: func(_ context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
			return xtoolrt.ExecResult{Outcome: xtoolrt.OutcomeSucceeded, ExitCode: 0, Stdout: "ok", SourceSHA256: req.ExpectedSourceSHA256}, nil
		},
	}
	h := newHarnessWithRunner(t, true, stub)
	cand, err := h.server.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "edge_cases",
		DisplayName:     "Edge Cases",
		Description:     "Tests runner error, timeout, flood, cancel, conflict, and rollback edges",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo ok\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	// 1. Establish a valid passing summary first.
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}

	// 2. Sandbox infrastructure error must return FailedPrecondition, audit status=error,
	// and preserve the earlier passing summary untouched!
	stub.execFn = func(context.Context, xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
		return xtoolrt.ExecResult{}, errors.New("container daemon crashed")
	}
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("runner infra error = %v, want FailedPrecondition", err)
	}
	afterErr, err := h.server.GetToolCandidate(ctx, &turingv1.GetToolCandidateRequest{CandidateId: cand.GetCandidateId()})
	if err != nil || afterErr.GetLastTestSummary() == nil || !afterErr.GetLastTestSummary().GetPassed() {
		t.Fatalf("runner infra error overwrote valid prior summary: %+v (err=%v)", afterErr.GetLastTestSummary(), err)
	}

	// 3. Timed-out & output-flooded fixtures fail cleanly with explicit reasons.
	stub.execFn = func(_ context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
		return xtoolrt.ExecResult{Outcome: xtoolrt.OutcomeTimedOut, ExitCode: -1, SourceSHA256: req.ExpectedSourceSHA256}, nil
	}
	timedResp, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	})
	if err != nil || timedResp.GetSummary().GetPassed() || timedResp.GetResults()[0].GetFailureReason() != "timed out" {
		t.Fatalf("timed-out test resp = %+v err=%v", timedResp, err)
	}

	stub.execFn = func(_ context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
		return xtoolrt.ExecResult{Outcome: xtoolrt.OutcomeOutputLimitExceeded, ExitCode: -1, OutputTruncated: true, SourceSHA256: req.ExpectedSourceSHA256}, nil
	}
	floodResp, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	})
	if err != nil || floodResp.GetSummary().GetPassed() || floodResp.GetResults()[0].GetFailureReason() != "output limit exceeded" {
		t.Fatalf("flooded test resp = %+v err=%v", floodResp, err)
	}

	// 4. Mid-run cancellation returns Canceled AND still durably writes a cancelled audit row.
	callCtx, cancel := context.WithCancel(ctx)
	stub.execFn = func(_ context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
		cancel()
		return xtoolrt.ExecResult{Outcome: xtoolrt.OutcomeCancelled, ExitCode: -1, SourceSHA256: req.ExpectedSourceSHA256}, nil
	}
	if _, err := h.server.TestXToolCandidate(callCtx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	}); status.Code(err) != codes.Canceled {
		t.Fatalf("cancelled test err = %v, want Canceled", err)
	}

	// 5. Concurrent settings-only edit mid-run fails persistence with FailedPrecondition
	// AND audits conflict without attaching stale results.
	stub.execFn = func(_ context.Context, req xtoolrt.ExecRequest) (xtoolrt.ExecResult, error) {
		time.Sleep(2 * time.Millisecond)
		if _, editErr := h.server.UpdateToolCandidate(ctx, &turingv1.UpdateToolCandidateRequest{
			CandidateId:     cand.GetCandidateId(),
			DisplayName:     "Edge Cases",
			Description:     "Settings edited mid-test",
			Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
			InputSchemaJson: `{"type":"object","properties":{}}`,
			SourceCode:      "echo ok\n",
			DeclaredEnv:     []string{"CHANGED_FLAG=1"},
			TimeoutMs:       3000,
			MaxOutputBytes:  2048,
		}); editErr != nil {
			t.Errorf("concurrent UpdateToolCandidate: %v", editErr)
		}
		return xtoolrt.ExecResult{Outcome: xtoolrt.OutcomeSucceeded, ExitCode: 0, Stdout: "stale-ok", SourceSHA256: req.ExpectedSourceSHA256}, nil
	}
	if _, err := h.server.TestXToolCandidate(ctx, &turingv1.TestXToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("mid-test concurrent settings edit err = %v, want FailedPrecondition", err)
	}

	// Verify audit rows captured error, cancelled, and conflict runs.
	testedAction := "xtool.candidate.tested"
	auditResp, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &testedAction})
	if err != nil {
		t.Fatal(err)
	}
	seenStatuses := map[string]bool{}
	for _, entry := range auditResp.GetEntries() {
		seenStatuses[entry.GetPayload().GetStatus()] = true
	}
	for _, wantStatus := range []string{"passed", "error", "failed", "cancelled", "conflict"} {
		if !seenStatuses[wantStatus] {
			t.Errorf("missing expected xtool.candidate.tested audit status %q (seen: %v)", wantStatus, seenStatuses)
		}
	}

	// 6. Rollback of a rejected candidate restores the prior approved revision,
	// while rollback when target runtime becomes unsupported fails closed.
	if _, err := h.server.ApproveToolCandidate(ctx, &turingv1.ApproveToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
	}); err != nil {
		t.Fatal(err)
	}
	revs, err := h.server.ListXToolRevisions(ctx, &turingv1.ListXToolRevisionsRequest{CandidateId: cand.GetCandidateId()})
	if err != nil || len(revs.GetRevisions()) != 1 {
		t.Fatalf("ListXToolRevisions = %+v err=%v", revs, err)
	}
	rev1ID := revs.GetRevisions()[0].GetRevisionId()
	// Reject candidate -> rolling back to rev1 must succeed and restore approved+disabled.
	if _, err := h.server.RejectToolCandidate(ctx, &turingv1.RejectToolCandidateRequest{
		CandidateId:  cand.GetCandidateId(),
		SourceSha256: cand.GetSourceSha256(),
		Reason:       "bad draft",
	}); err != nil {
		t.Fatal(err)
	}
	// If runtime becomes unsupported, rollback fails closed.
	stub.supports = func(xtoolrt.Runtime) bool { return false }
	if _, err := h.server.RollbackXToolCandidate(ctx, &turingv1.RollbackXToolCandidateRequest{
		CandidateId:                 cand.GetCandidateId(),
		TargetRevisionId:            rev1ID,
		ExpectedCurrentSourceSha256: cand.GetSourceSha256(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("rollback with unsupported runtime = %v, want FailedPrecondition", err)
	}
	stub.supports = func(xtoolrt.Runtime) bool { return true }
	rolled, err := h.server.RollbackXToolCandidate(ctx, &turingv1.RollbackXToolCandidateRequest{
		CandidateId:                 cand.GetCandidateId(),
		TargetRevisionId:            rev1ID,
		ExpectedCurrentSourceSha256: cand.GetSourceSha256(),
	})
	if err != nil || rolled.GetCandidate().GetStatus() != turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_APPROVED || rolled.GetCandidate().GetEnabled() {
		t.Fatalf("rollback of rejected candidate = %+v err=%v", rolled, err)
	}
}
