//go:build sqlite_fts5

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/structpb"
)

// TestRealDelegationArtifactHandoffAndWithdrawal exercises the full live path
// across the real orchestrator and real mcp-files HTTP server:
//  1. Parent creates notes/draft.md via approved files.create.
//  2. Parent delegates to Research with files: ["notes/draft.md"] and
//     include_user_message: true.
//  3. Child reads notes/draft.md via files.read (succeeds), attempts
//     files.update on notes/draft.md (refused — 0400 read-only), and creates
//     review.md via approved files.create.
//  4. Parent and child complete; the join queues a continuation whose dispatch
//     promotes review.md read-only to delegations/<delegation_id>/review.md.
//  5. Parent continuation reads delegations/<delegation_id>/review.md (succeeds).
//  6. Public DeleteSession(parent) withdraws both sessions, removing every file
//     from disk and every sandbox_artifacts manifest row from SQLite.
func TestRealDelegationArtifactHandoffAndWithdrawal(t *testing.T) {
	ctx := context.Background()
	sandboxRoot := t.TempDir()
	teamRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(teamRoot, "research"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(teamRoot, "research", "AGENT.md"), []byte(`---
name: Research
emoji: "🔬"
description: Reviews sandbox files and writes notes.
version: 1
model: ""
tools:
  - files.*
skills: []
memory: none
requires: []
max_tool_calls: 10
---
You are Research.
`), 0o600); err != nil {
		t.Fatal(err)
	}

	var filesServer *httptest.Server
	// Stand up a placeholder listener URL first by starting mcp-files after
	// binding the orchestrator's internal listener.
	internalListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = internalListener.Close() })
	publicListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = publicListener.Close() })

	filesServer = httptest.NewServer(newHandler(serverConfig{
		filesToken:            "worker-files",
		cleanupToken:          "cleanup-secret",
		approvalJwtSecret:     "jwt-secret",
		approvalConsumerToken: "consumer-secret",
		orchestratorGRPCAddr:  internalListener.Addr().String(),
		sandboxRoot:           sandboxRoot,
	}))
	t.Cleanup(filesServer.Close)

	application, err := testkit.NewApp(testkit.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "consumer-secret",
		ApprovalJWTSecret:        "jwt-secret",
		EgressSigningSecret:      "egress-secret",
		DatabasePath:             filepath.Join(t.TempDir(), "turing.db"),
		LocalModel:               "qwen2.5:7b",
		FilesMCPEnabled:          true,
		MCPFilesBaseURL:          filesServer.URL + "/mcp",
		MCPFilesCleanupToken:     "cleanup-secret",
		TeamRoot:                 teamRoot,
		AgentTeamEnabled:         true,
		MaxDelegationsPerRun:     3,
		QueueMaxWaitMS:           60000,
		JobReaperIntervalMS:      60000,
		MaxConcurrentRunsGeneral: 4,
		MaxToolCallsPerRun:       10,
		ApprovalTTLMS:            65000,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)
	application.SetPreviewEndpoint(filesServer.URL)
	go func() { _ = application.InternalServer.Serve(internalListener) }()
	go func() { _ = application.PublicServer.Serve(publicListener) }()

	dial := func(addr string) *grpc.ClientConn {
		conn, dialErr := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if dialErr != nil {
			t.Fatal(dialErr)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	publicConn := dial(publicListener.Addr().String())
	internalConn := dial(internalListener.Addr().String())

	clientCtx := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer client-key")
	runtimeCtx := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer runtime-token")

	sessionClient := turingv1.NewSessionServiceClient(publicConn)
	chatClient := turingv1.NewChatServiceClient(publicConn)
	publicTeamClient := turingv1.NewTeamServiceClient(publicConn)
	publicApprovalClient := turingv1.NewApprovalServiceClient(publicConn)
	internalApprovalClient := turingv1.NewApprovalServiceClient(internalConn)
	internalTeamClient := turingv1.NewTeamServiceClient(internalConn)
	runtimeClient := turingv1.NewRuntimeServiceClient(internalConn)

	// Connect a team-protocol v1 worker with files.* and team.delegate tools.
	stream, err := runtimeClient.ConnectWorker(runtimeCtx)
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            "worker-e2e",
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   4,
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				RegistrationId:      "reg-e2e",
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "qwen2.5:7b",
						MaxContextTokens: 32768,
					}},
					AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns:           4,
					RemoteEgressDecisionVersion: 1,
					TeamProtocolVersion:         1,
					MaxToolCallsPerRun:          10,
					MaxToolIterations:           5,
					Tools: []*turingv1.DiscoveredTool{
						{ServerName: "team", ToolName: "team.delegate", Schema: &structpb.Struct{}},
						{ServerName: "files", ToolName: "files.read", Schema: &structpb.Struct{}},
						{ServerName: "files", ToolName: "files.list", Schema: &structpb.Struct{}},
						{ServerName: "files", ToolName: "files.search", Schema: &structpb.Struct{}},
						{ServerName: "files", ToolName: "files.create", Schema: &structpb.Struct{}},
						{ServerName: "files", ToolName: "files.update", Schema: &structpb.Struct{}},
					},
				},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	accepted, err := stream.Recv()
	if err != nil || accepted.GetWorkerAccepted() == nil {
		t.Fatalf("worker accept = %+v, %v", accepted, err)
	}

	// Grant and enable Research.
	profiles, err := publicTeamClient.ListAgentProfiles(clientCtx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || len(profiles.GetProfiles()) != 1 {
		t.Fatalf("ListAgentProfiles = %+v, %v", profiles, err)
	}
	research := profiles.GetProfiles()[0]
	if research.GetEffectiveMaxToolCalls() != 10 || research.GetWorkerMaxToolCalls() != 10 || research.GetEffectiveMaxToolIterations() != 5 {
		t.Fatalf("honest effective limits = calls %d/%d iter %d, want 10/10/5",
			research.GetEffectiveMaxToolCalls(), research.GetWorkerMaxToolCalls(), research.GetEffectiveMaxToolIterations())
	}
	if _, err := publicTeamClient.GrantAgentProfile(clientCtx, &turingv1.GrantAgentProfileRequest{
		ProfileId: "research", Revision: research.GetRevision(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := publicTeamClient.SetAgentProfileEnabled(clientCtx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "research", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}

	// Create parent chat and send owner message.
	createdSession, err := sessionClient.CreateSession(clientCtx, &turingv1.CreateSessionRequest{Title: "Handoff E2E"})
	if err != nil {
		t.Fatal(err)
	}
	parentSessionID := createdSession.GetSessionId()
	ownerWords := "Keep my exact phrasing and check the 2024 totals in draft.md."
	if _, err := chatClient.SendMessage(clientCtx, &turingv1.SendMessageRequest{
		SessionId:     parentSessionID,
		Content:       ownerWords,
		ContentType:   "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "qwen2.5:7b",
	}); err != nil {
		t.Fatal(err)
	}

	nextAssigned := func() *turingv1.AgentJob {
		for {
			cmd, recvErr := stream.Recv()
			if recvErr != nil {
				t.Fatalf("stream.Recv: %v", recvErr)
			}
			if assigned := cmd.GetRunAssigned(); assigned != nil {
				return assigned
			}
		}
	}
	callMCP := func(tool string, args map[string]any, approvalToken, provenanceToken string) map[string]any {
		meta := map[string]any{"provenanceToken": provenanceToken}
		if approvalToken != "" {
			meta["approvalToken"] = approvalToken
		}
		raw, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": tool, "arguments": args, "_meta": meta},
		})
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, filesServer.URL+"/mcp", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer worker-files")
		resp, err := filesServer.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Fatalf("decode MCP response %q: %v", body, err)
		}
		return decoded
	}
	nextApprovalResumed := func(approvalID string) {
		for {
			cmd, recvErr := stream.Recv()
			if recvErr != nil {
				t.Fatalf("stream.Recv(approval resume): %v", recvErr)
			}
			if ack := cmd.GetApprovalResumeAccepted(); ack != nil && ack.GetApprovalId() == approvalID {
				return
			}
		}
	}
	approvedCreate := func(job *turingv1.AgentJob, logicalPath, content string) {
		args := map[string]any{"path": logicalPath, "content": content}
		fixture, err := application.CreateFileApprovalForRun(ctx, job.GetSessionId(), job.GetRunId(), "files.create", args)
		if err != nil {
			t.Fatalf("CreateFileApprovalForRun(%s): %v", logicalPath, err)
		}
		details, err := publicApprovalClient.GetApprovalDetails(clientCtx, &turingv1.GetApprovalDetailsRequest{ApprovalId: fixture.ApprovalID})
		if err != nil || !details.GetCanApprove() {
			t.Fatalf("GetApprovalDetails(%s) = %+v, %v", logicalPath, details, err)
		}
		if _, err := publicApprovalClient.ApproveApproval(clientCtx, &turingv1.ApproveApprovalRequest{
			ApprovalId: fixture.ApprovalID, PreviewHash: details.GetPreviewHash(), ArgsHash: details.GetArgsHash(),
		}); err != nil {
			t.Fatalf("ApproveApproval(%s): %v", logicalPath, err)
		}
		waitingVersion, err := application.RunStateVersion(ctx, job.GetRunId())
		if err != nil {
			t.Fatal(err)
		}
		if err := stream.Send(&turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_ApprovalResumeReady{
				ApprovalResumeReady: &turingv1.RuntimeApprovalResumeReady{
					RunId:                job.GetRunId(),
					ApprovalId:           fixture.ApprovalID,
					ExpectedStateVersion: waitingVersion,
					AssignmentAttemptId:  job.GetAssignmentAttemptId(),
				},
			},
		}); err != nil {
			t.Fatal(err)
		}
		nextApprovalResumed(fixture.ApprovalID)
		decision, err := internalApprovalClient.GetApprovalForRuntime(runtimeCtx, &turingv1.GetApprovalForRuntimeRequest{ApprovalId: fixture.ApprovalID})
		if err != nil {
			t.Fatal(err)
		}
		res := callMCP("files.create", args, decision.GetApprovalToken(), fixture.ProvenanceToken)
		if res["error"] != nil {
			t.Fatalf("files.create(%s) failed: %+v", logicalPath, res)
		}
	}

	// 1. Parent receives job and creates notes/draft.md in its workspace.
	parentJob := nextAssigned()
	if parentJob.GetSessionId() != parentSessionID {
		t.Fatalf("parent job session = %q, want %q", parentJob.GetSessionId(), parentSessionID)
	}
	approvedCreate(parentJob, "notes/draft.md", "2024 total: 42 widgets\n")

	// 2. Parent delegates to Research with files: ["notes/draft.md"] and include_user_message: true.
	delegateArgs, err := structpb.NewStruct(map[string]any{
		"agent":                "research",
		"task":                 "Verify notes/draft.md and write review.md",
		"files":                []any{"notes/draft.md"},
		"include_user_message": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	delegated, err := internalTeamClient.CallTeamTool(runtimeCtx, &turingv1.CallTeamToolRequest{
		RunId:               parentJob.GetRunId(),
		AssignmentAttemptId: parentJob.GetAssignmentAttemptId(),
		ToolCallId:          "call-delegate-1",
		ToolName:            "team.delegate",
		Args:                delegateArgs,
	})
	if err != nil {
		t.Fatalf("CallTeamTool: %v", err)
	}
	delegationID := delegated.GetResult().AsMap()["delegation_id"].(string)

	// 3. Child job is dispatched with OWNER_REQUEST + read-only copy of notes/draft.md.
	childJob := nextAssigned()
	if !strings.Contains(childJob.GetUserText(), ownerWords) || !strings.Contains(childJob.GetUserText(), "OWNER_REQUEST") {
		t.Fatalf("child brief missing F24 OWNER_REQUEST frame: %q", childJob.GetUserText())
	}
	childReadArgs := map[string]any{"path": "notes/draft.md"}
	childReadProv, err := application.IssueFileProvenance(ctx, childJob.GetSessionId(), childJob.GetRunId(), "files.read", childReadArgs)
	if err != nil {
		t.Fatal(err)
	}
	readRes := callMCP("files.read", childReadArgs, "", childReadProv)
	if readRes["error"] != nil {
		t.Fatalf("child files.read(notes/draft.md) failed: %+v", readRes)
	}
	structured := readRes["result"].(map[string]any)["structuredContent"].(map[string]any)
	if structured["content"] != "2024 total: 42 widgets\n" {
		t.Fatalf("child read content = %q, want parent draft", structured["content"])
	}

	// Child's handed-off copy is 0400 read-only on disk AND mcp-files refuses direct files.update on it!
	childCopyOnDisk := filepath.Join(sandboxRoot, "sessions", childJob.GetSessionId(), "runs", childJob.GetRunId(), "files", "notes", "draft.md")
	childStat, err := os.Stat(childCopyOnDisk)
	if err != nil {
		t.Fatalf("stat child copy: %v", err)
	}
	if childStat.Mode().Perm() != 0o400 {
		t.Fatalf("child handed-off file mode = %04o, want 0400", childStat.Mode().Perm())
	}
	updateArgs := map[string]any{"path": "notes/draft.md", "content": "mutated!\n"}
	updateProv, err := application.IssueFileProvenance(ctx, childJob.GetSessionId(), childJob.GetRunId(), "files.update", updateArgs)
	if err != nil {
		t.Fatal(err)
	}
	updateRes := callMCP("files.update", updateArgs, "not-even-needed", updateProv)
	if updateRes["error"] == nil {
		t.Fatalf("expected files.update on 0400 handed-off copy to fail, got %+v", updateRes)
	}

	// Child creates its own new file review.md.
	approvedCreate(childJob, "review.md", "Verified 42 widgets for 2024.\n")

	// 4. Complete parent and child -> join queues continuation -> PrepareContinuationArtifacts promotes review.md!
	parentVersion, err := application.RunStateVersion(ctx, parentJob.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                parentJob.GetRunId(),
				AssistantMessageId:   parentJob.GetAssistantMessageId(),
				Content:              "Asked Research to check notes/draft.md.",
				ExpectedStateVersion: parentVersion,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	childVersion, err := application.RunStateVersion(ctx, childJob.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                childJob.GetRunId(),
				AssistantMessageId:   childJob.GetAssistantMessageId(),
				Content:              "Checked draft and wrote review.md.",
				ExpectedStateVersion: childVersion,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 5. Continuation job arrives with promoted read-only review.md at delegations/<delegation_id>/review.md.
	contJob := nextAssigned()
	returnPath := "delegations/" + delegationID + "/review.md"
	if contJob.GetSessionId() != parentSessionID || !strings.Contains(contJob.GetUserText(), returnPath) {
		t.Fatalf("continuation job = session %q text %q, want parent %q mentioning %q",
			contJob.GetSessionId(), contJob.GetUserText(), parentSessionID, returnPath)
	}
	contReadArgs := map[string]any{"path": returnPath}
	contReadProv, err := application.IssueFileProvenance(ctx, contJob.GetSessionId(), contJob.GetRunId(), "files.read", contReadArgs)
	if err != nil {
		t.Fatal(err)
	}
	contReadRes := callMCP("files.read", contReadArgs, "", contReadProv)
	if contReadRes["error"] != nil {
		t.Fatalf("continuation files.read(%s) failed: %+v", returnPath, contReadRes)
	}
	contStructured := contReadRes["result"].(map[string]any)["structuredContent"].(map[string]any)
	if contStructured["content"] != "Verified 42 widgets for 2024.\n" {
		t.Fatalf("continuation read content = %q, want child review", contStructured["content"])
	}
	// Promoted child output is also 0400 read-only in the parent continuation workspace.
	returnOnDisk := filepath.Join(sandboxRoot, "sessions", parentSessionID, "runs", contJob.GetRunId(), "files", "delegations", delegationID, "review.md")
	returnStat, err := os.Stat(returnOnDisk)
	if err != nil {
		t.Fatalf("stat promoted return copy: %v", err)
	}
	if returnStat.Mode().Perm() != 0o400 {
		t.Fatalf("promoted return copy mode = %04o, want 0400", returnStat.Mode().Perm())
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                contJob.GetRunId(),
				AssistantMessageId:   contJob.GetAssistantMessageId(),
				Content:              "Research verified the 2024 total.",
				ExpectedStateVersion: contJob.GetExpectedStateVersion(),
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 6. Delete parent session -> withdraws BOTH parent and child namespaces + all manifest rows!
	delResp, err := sessionClient.DeleteSession(clientCtx, &turingv1.DeleteSessionRequest{SessionId: parentSessionID})
	if err != nil {
		t.Fatalf("DeleteSession(parent): %v", err)
	}
	if delResp.GetDeletion().GetState() != turingv1.SessionDeletionState_SESSION_DELETION_STATE_COMPLETED {
		t.Fatalf("deletion receipt = %+v, want COMPLETED", delResp.GetDeletion())
	}
	for _, dir := range []string{
		filepath.Join(sandboxRoot, "sessions", parentSessionID),
		filepath.Join(sandboxRoot, "sessions", childJob.GetSessionId()),
	} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("sandbox namespace %s still exists after deletion: err=%v", dir, err)
		}
	}
	for _, sid := range []string{parentSessionID, childJob.GetSessionId()} {
		count, err := application.SandboxArtifactCount(ctx, sid)
		if err != nil || count != 0 {
			t.Fatalf("manifest rows remaining for %s = %d, %v; want 0", sid, count, err)
		}
	}
}
