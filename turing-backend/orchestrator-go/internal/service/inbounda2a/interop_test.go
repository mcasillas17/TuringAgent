package inbounda2a

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	a2asvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/a2a"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	"google.golang.org/protobuf/types/known/structpb"
)

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (rt rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = rt.target.Scheme
	clone.URL.Host = rt.target.Host
	clone.Host = rt.target.Host
	return rt.base.RoundTrip(clone)
}

func TestInboundA2ARunEnforcesMEM017InRuntimeMemoryToolCalls(t *testing.T) {
	f := newA2AFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "A2A Memory Isolation")
	if err != nil {
		t.Fatal(err)
	}
	promote := func(title, body, sens string) repository.MemoryNote {
		cand, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
			SessionID: sess.SessionID,
			Kind:      "belief",
			Title:     title,
			Body:      body,
		})
		if err != nil {
			t.Fatal(err)
		}
		note, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
			CandidateID:           cand.CandidateID,
			ExpectedCandidateHash: cand.ContentHash,
		})
		if err != nil {
			t.Fatal(err)
		}
		if sens != "" && sens != backendegress.SensitivityLocalOnly {
			note, err = f.repo.SetMemoryNoteSensitivity(ctx, note.NoteID, sens)
			if err != nil {
				t.Fatal(err)
			}
		}
		return note
	}
	localNote := promote("Local Only", "a2amemoryprobe LOCAL_SECRET_DATA", backendegress.SensitivityLocalOnly)
	_ = promote("Remote Only", "a2amemoryprobe REMOTE_ONLY_DATA", backendegress.SensitivityRemoteOK)
	shareNote := promote("Shareable", "a2amemoryprobe SHAREABLE_DATA", backendegress.SensitivityAgentShareable)

	peerResp, err := f.server.CreateInboundA2APeer(ctx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Memory Peer",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
		},
		AllowedSessionIds: []string{sess.SessionID},
		AllowedTools:      []string{"memory/memory.search", "memory/memory.read"},
	})
	if err != nil {
		t.Fatal(err)
	}

	submitRec := f.do(http.MethodPost, "/message:send", peerResp.GetBearerToken(), map[string]string{"A2A-Version": "1.0"}, `{
		"message":{"messageId":"m-mem","role":"ROLE_USER","parts":[{"text":"search memory"}]}
	}`)
	if submitRec.Code != http.StatusOK {
		t.Fatalf("submit = %d %s", submitRec.Code, submitRec.Body.String())
	}
	var submitResp struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	_ = json.Unmarshal(submitRec.Body.Bytes(), &submitResp)
	taskRow, err := f.repo.GetInboundA2ATaskForPeer(ctx, peerResp.GetPeer().GetPeerId(), submitResp.Task.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}

	// Claim the queued job so the run is in running state for MemoryDispatchCheck.
	if _, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-mem", 0, time.Hour, nil, nil); err != nil {
		t.Fatalf("ClaimNextCompatibleJobWithLimit: %v", err)
	}
	// Invoke real memorysvc.CallMemoryTool against the inbound A2A run!
	auditSvc := auditsvc.New(f.repo, "test-approval-secret")
	memSvc := memorysvc.New(f.repo, f.vault, auditSvc)
	if _, err := f.database.ExecContext(ctx, `
		INSERT OR REPLACE INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at)
		VALUES
			('tool_mem_search', 'memory', 'memory.search', 'safe', '{}', 1, '2026-12-31T00:00:00Z'),
			('tool_mem_read', 'memory', 'memory.read', 'safe', '{}', 1, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	searchArgs, _ := structpb.NewStruct(map[string]any{"query": "a2amemoryprobe"})
	searchOut, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId:    taskRow.RunID,
		ToolName: "memory.search",
		Args:     searchArgs,
	})
	if err != nil {
		t.Fatalf("CallMemoryTool(memory.search): %v", err)
	}
	content := searchOut.GetResult().AsMap()["content"].(string)
	if !strings.Contains(content, shareNote.NoteID) || strings.Contains(content, "LOCAL_SECRET_DATA") || strings.Contains(content, "REMOTE_ONLY_DATA") {
		t.Fatalf("in-run memory.search leaked non-agent_shareable memory: %s", content)
	}

	// Grant explicit a2a override for localNote to this peer -> now admitted & audited!
	if _, err := f.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, localNote.NoteID,
		backendegress.DestinationA2A, peerResp.GetPeer().GetPeerId(), true,
	); err != nil {
		t.Fatal(err)
	}
	readArgs, _ := structpb.NewStruct(map[string]any{"belief_id": localNote.NoteID})
	readOut, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId:    taskRow.RunID,
		ToolName: "memory.read",
		Args:     readArgs,
	})
	if err != nil {
		t.Fatalf("CallMemoryTool(memory.read with override): %v", err)
	}
	if !strings.Contains(readOut.GetResult().AsMap()["content"].(string), "LOCAL_SECRET_DATA") {
		t.Fatalf("overridden read missing expected content: %v", readOut)
	}
}

func TestOutboundA2AClientInteroperatesWithInboundA2AServer(t *testing.T) {
	f := newA2AFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "Interop Session")
	if err != nil {
		t.Fatal(err)
	}
	peerResp, err := f.server.CreateInboundA2APeer(ctx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Turing Outbound Client",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds: []string{sess.SessionID},
		AllowedSkills:     []string{"ops/allowed-skill"},
	})
	if err != nil {
		t.Fatal(err)
	}

	const canonicalPeerURL = "https://turing-a2a.example.ts.net"
	ts := httptest.NewTLSServer(f.handler)
	defer ts.Close()
	targetURL, _ := url.Parse(ts.URL)

	sealer, err := secretbox.FromHexKey(strings.Repeat("cd", 32))
	if err != nil {
		t.Fatal(err)
	}
	outbound := a2asvc.New(f.repo, sealer, f.audit)
	outbound.SetPollInterval(15 * time.Millisecond)
	outbound.SetHTTPClient(&http.Client{
		Transport: rewriteTransport{target: targetURL, base: ts.Client().Transport},
	})

	// 1. Outbound A2A client fetches & validates inbound A2A Agent Card!
	registered, err := outbound.RegisterA2APeer(ctx, &turingv1.RegisterA2APeerRequest{
		Name:                "local-turing",
		BaseUrl:             canonicalPeerURL,
		AuthScheme:          turingv1.A2AAuthScheme_A2A_AUTH_SCHEME_BEARER,
		Credential:          peerResp.GetBearerToken(),
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("RegisterA2APeer against inbounda2a: %v", err)
	}
	if registered.GetDisplayName() != "Turing" || len(registered.GetSkills()) != 1 || registered.GetSkills()[0].GetId() != "ops/allowed-skill" {
		t.Fatalf("unexpected validated Agent Card from inbounda2a: %+v", registered)
	}
	if _, err := outbound.SetA2APeerEnabled(ctx, &turingv1.SetA2APeerEnabledRequest{
		PeerId:  registered.GetPeerId(),
		Enabled: true,
	}); err != nil {
		t.Fatalf("SetA2APeerEnabled: %v", err)
	}

	// Mark the inbound task completed shortly after it appears so outbound polling succeeds.
	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			var runID string
			err := f.database.QueryRowContext(ctx, `SELECT run_id FROM inbound_a2a_tasks ORDER BY created_at DESC LIMIT 1`).Scan(&runID)
			if err == nil && runID != "" {
				_, _ = f.database.ExecContext(ctx, `UPDATE messages SET content = 'Interop reply from Turing' WHERE run_id = ? AND role = 'assistant'`, runID)
				_, _ = f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', outcome_reason = 'none' WHERE id = ?`, runID)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// Complete a full CallA2ATool roundtrip by creating a consented caller run.
	callerSess, err := f.repo.CreateSession(ctx, "Caller Session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `UPDATE tools SET policy = 'safe' WHERE server_name = 'a2a' AND tool_name = ?`, registered.GetToolName()); err != nil {
		t.Fatal(err)
	}
	qualified := "a2a/" + registered.GetToolName()
	skillFP, _, _ := f.repo.EgressSkillSnapshotFingerprint(ctx)
	memFP, _, _ := f.repo.EgressMemorySnapshotFingerprint(ctx, []string{qualified})
	enq, err := f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     callerSess.SessionID,
		Content:       "delegate over A2A",
		AgentID:       "general_assistant",
		ModelProvider: backendegress.LocalProvider,
		Model:         "qwen2.5:7b",
		SelectedTools: []string{qualified},
		EgressDecision: &repository.PendingEgressDecision{
			Version:                   repository.RunEgressDecisionVersion,
			ChallengeNonce:            "nonce_interop",
			ChallengeFingerprint:      "fp_interop",
			RequestDigest:             "dig_interop",
			Provider:                  backendegress.LocalProvider,
			Model:                     "qwen2.5:7b",
			DataCategories:            []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"},
			SelectedTools:             []string{qualified},
			SkillSnapshotFingerprint:  skillFP,
			MemorySnapshotFingerprint: memFP,
			ConsentGrantedAt:          repository.FormatTimestamp(time.Now().UTC()),
			A2APeers: []repository.A2APeerEgress{{
				PeerID:       registered.GetPeerId(),
				PeerName:     registered.GetName(),
				DisplayName:  registered.GetDisplayName(),
				Endpoint:     registered.GetInterfaceUrl(),
				EndpointHost: registered.GetEndpointHost(),
				ToolName:     registered.GetToolName(),
			}},
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage caller: %v", err)
	}
	claimed, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 0, time.Hour, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	callArgs, _ := structpb.NewStruct(map[string]any{"message": "ping over A2A v1.0"})
	callResp, err := outbound.CallA2ATool(ctx, &turingv1.CallA2AToolRequest{
		RunId:               enq.RunID,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		ToolCallId:          "tc_interop_1",
		ToolName:            registered.GetToolName(),
		Args:                callArgs,
	})
	<-doneCh
	if err != nil {
		t.Fatalf("CallA2ATool roundtrip against inbounda2a: %v", err)
	}
	if !strings.Contains(callResp.GetResult().AsMap()["content"].(string), "Interop reply from Turing") {
		t.Fatalf("unexpected interop response: %v", callResp.GetResult().AsMap())
	}
}
