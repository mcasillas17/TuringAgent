package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func writeTestFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

type chanStream struct {
	ctx context.Context
	ch  chan *turingv1.ChatStreamEvent
}

func (s *chanStream) Recv() (*turingv1.ChatStreamEvent, error) {
	select {
	case <-s.ctx.Done():
		return nil, status.Error(codes.Canceled, "stream cancelled")
	case ev, ok := <-s.ch:
		if !ok {
			return nil, io.EOF
		}
		return ev, nil
	}
}

type chanSessionEventStream struct {
	ctx context.Context
	ch  chan *turingv1.TuringEvent
}

func (s *chanSessionEventStream) Recv() (*turingv1.TuringEvent, error) {
	select {
	case <-s.ctx.Done():
		return nil, status.Error(codes.Canceled, "stream cancelled")
	case ev, ok := <-s.ch:
		if !ok {
			return nil, io.EOF
		}
		return ev, nil
	}
}

type fakeBackend struct {
	mu              sync.Mutex
	healthErr       error
	disclosure      *turingv1.RemoteEgressDisclosure
	prepareFn       func(ctx context.Context, req *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error)
	sendFn          func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error)
	listMessagesFn  func(ctx context.Context, req *turingv1.ListMessagesRequest) (*turingv1.ListMessagesResponse, error)
	listAttentionFn func(ctx context.Context, req *turingv1.ListAttentionRequest) (*turingv1.ListAttentionResponse, error)
	subscribeFn     func(ctx context.Context, req *turingv1.SubscribeSessionEventsRequest) (SessionEventStream, error)
	cancelCalls     []*turingv1.CancelRunRequest
	approveCalls    []*turingv1.ApproveApprovalRequest
	denyCalls       []*turingv1.DenyApprovalRequest
	sendReqs        []*turingv1.SendMessageRequest
	approvalDetails map[string]*turingv1.ApprovalDetails
	attentionRows   []*turingv1.AttentionRow
	createdTitle    string
	sessionMessages []*turingv1.Message
	delegations     []*turingv1.Delegation
}

func (f *fakeBackend) CheckHealth(context.Context) (*turingv1.HealthCheckResponse, error) {
	if f.healthErr != nil {
		return nil, f.healthErr
	}
	return &turingv1.HealthCheckResponse{
		Ok:        true,
		Readiness: turingv1.ReadinessStatus_READINESS_STATUS_READY,
	}, nil
}

func (f *fakeBackend) CreateSession(_ context.Context, req *turingv1.CreateSessionRequest) (*turingv1.CreateSessionResponse, error) {
	f.mu.Lock()
	f.createdTitle = req.GetTitle()
	f.mu.Unlock()
	return &turingv1.CreateSessionResponse{
		SessionId: "sess_acp_1",
		CreatedAt: timestamppb.New(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)),
	}, nil
}

func (f *fakeBackend) GetSession(_ context.Context, req *turingv1.GetSessionRequest) (*turingv1.Session, error) {
	return &turingv1.Session{SessionId: req.GetSessionId(), Title: "Editor Session", Status: "active"}, nil
}

func (f *fakeBackend) ListSessions(context.Context, *turingv1.ListSessionsRequest) (*turingv1.ListSessionsResponse, error) {
	return &turingv1.ListSessionsResponse{
		Sessions: []*turingv1.Session{{SessionId: "sess_acp_1", Title: "Editor Session", Status: "active"}},
		Page:     &turingv1.PageResponse{},
	}, nil
}

func (f *fakeBackend) ListMessages(ctx context.Context, req *turingv1.ListMessagesRequest) (*turingv1.ListMessagesResponse, error) {
	if f.listMessagesFn != nil {
		return f.listMessagesFn(ctx, req)
	}
	return &turingv1.ListMessagesResponse{
		Messages:            f.sessionMessages,
		LatestEventSequence: 7,
	}, nil
}

func (f *fakeBackend) PrepareRemoteEgress(ctx context.Context, req *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error) {
	if f.prepareFn != nil {
		return f.prepareFn(ctx, req)
	}
	return &turingv1.PrepareRemoteEgressResponse{Disclosure: f.disclosure}, nil
}

func (f *fakeBackend) SendMessage(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
	f.mu.Lock()
	f.sendReqs = append(f.sendReqs, req)
	f.mu.Unlock()
	if f.sendFn != nil {
		return f.sendFn(ctx, req)
	}
	ch := make(chan *turingv1.ChatStreamEvent, 1)
	close(ch)
	return &chanStream{ctx: ctx, ch: ch}, nil
}

func (f *fakeBackend) CancelRun(_ context.Context, req *turingv1.CancelRunRequest) (*turingv1.CancelRunResponse, error) {
	f.mu.Lock()
	f.cancelCalls = append(f.cancelCalls, req)
	f.mu.Unlock()
	return &turingv1.CancelRunResponse{
		Result:   turingv1.CancelRunResult_CANCEL_RUN_RESULT_ACCEPTED,
		Progress: turingv1.CancellationProgress_CANCELLATION_PROGRESS_STOPPING,
	}, nil
}

func (f *fakeBackend) GetApprovalDetails(_ context.Context, req *turingv1.GetApprovalDetailsRequest) (*turingv1.ApprovalDetails, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d, ok := f.approvalDetails[req.GetApprovalId()]; ok {
		return d, nil
	}
	return nil, status.Error(codes.NotFound, "approval not found")
}

func (f *fakeBackend) ApproveApproval(_ context.Context, req *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error) {
	f.mu.Lock()
	f.approveCalls = append(f.approveCalls, req)
	f.mu.Unlock()
	return &turingv1.ApprovalResponse{
		ApprovalId: req.GetApprovalId(),
		Status:     turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED,
	}, nil
}

func (f *fakeBackend) DenyApproval(_ context.Context, req *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error) {
	f.mu.Lock()
	f.denyCalls = append(f.denyCalls, req)
	f.mu.Unlock()
	return &turingv1.ApprovalResponse{
		ApprovalId: req.GetApprovalId(),
		Status:     turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED,
	}, nil
}

func (f *fakeBackend) ListAttention(ctx context.Context, req *turingv1.ListAttentionRequest) (*turingv1.ListAttentionResponse, error) {
	if f.listAttentionFn != nil {
		return f.listAttentionFn(ctx, req)
	}
	return &turingv1.ListAttentionResponse{Rows: f.attentionRows, Page: &turingv1.PageResponse{}}, nil
}

func (f *fakeBackend) ListDelegations(context.Context, *turingv1.ListDelegationsRequest) (*turingv1.ListDelegationsResponse, error) {
	return &turingv1.ListDelegationsResponse{Delegations: f.delegations}, nil
}

func (f *fakeBackend) SubscribeSessionEvents(ctx context.Context, req *turingv1.SubscribeSessionEventsRequest) (SessionEventStream, error) {
	if f.subscribeFn != nil {
		return f.subscribeFn(ctx, req)
	}
	ch := make(chan *turingv1.TuringEvent)
	close(ch)
	return &chanSessionEventStream{ctx: ctx, ch: ch}, nil
}

func (f *fakeBackend) Close() error { return nil }

func startTestAdapter(t *testing.T, backend Backend) (send func(map[string]any), recv func() map[string]any, closeIn func()) {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	adapter := NewAdapter(backend, inR, outW)

	done := make(chan error, 1)
	go func() {
		done <- adapter.Serve(context.Background())
		_ = outW.Close()
	}()
	t.Cleanup(func() {
		_ = inW.Close()
		<-done
	})

	scanner := bufio.NewScanner(outR)
	scanner.Buffer(make([]byte, 64*1024), 2<<20)

	send = func(msg map[string]any) {
		t.Helper()
		b, err := json.Marshal(msg)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := inW.Write(append(b, '\n')); err != nil {
			t.Fatal(err)
		}
	}
	recv = func() map[string]any {
		t.Helper()
		if !scanner.Scan() {
			t.Fatalf("unexpected EOF reading adapter output (err=%v)", scanner.Err())
		}
		var out map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &out); err != nil {
			t.Fatalf("decode output %q: %v", scanner.Text(), err)
		}
		return out
	}
	closeIn = func() { _ = inW.Close() }
	return send, recv, closeIn
}

func TestACPSessionOpenLoadStreamingAndPolicyBoundary(t *testing.T) {
	delegationPayload, _ := structpb.NewStruct(map[string]any{
		"delegationId": "dlg_1",
		"parentRunId":  "run_1",
		"displayName":  "Research",
		"emoji":        "🔬",
		"state":        "queued",
		"stepSummary":  "Preparing 1 handoff file",
		"handoffFiles": []any{"notes/draft.md"},
	})
	backend := &fakeBackend{
		sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
			ch := make(chan *turingv1.ChatStreamEvent, 8)
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_1",
				Event: &turingv1.ChatStreamEvent_RunQueued{RunQueued: &turingv1.RunQueued{RunId: "run_1", TraceId: "trace_1"}},
			}
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_1",
				Event: &turingv1.ChatStreamEvent_TokenDelta{TokenDelta: &turingv1.TokenDelta{MessageId: "msg_1", Delta: "Hello editor"}},
			}
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_1",
				Event: &turingv1.ChatStreamEvent_ToolCallStarted{ToolCallStarted: &turingv1.ToolEvent{ToolCallId: "tc_1", ServerName: "files", ToolName: "files.read"}},
			}
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_1",
				Event: &turingv1.ChatStreamEvent_PersistedEvent{PersistedEvent: &turingv1.TuringEvent{
					Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_STARTED,
					TraceId: "trace_1",
					Payload: delegationPayload,
				}},
			}
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_1",
				Event: &turingv1.ChatStreamEvent_RunCompleted{RunCompleted: &turingv1.RunCompleted{RunId: "run_1", AssistantMessageId: "msg_1"}},
			}
			close(ch)
			return &chanStream{ctx: ctx, ch: ch}, nil
		},
	}

	send, recv, _ := startTestAdapter(t, backend)

	// 1. Initialize
	send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": 1}})
	initResp := recv()
	result := initResp["result"].(map[string]any)
	if result["protocolVersion"].(float64) != 1 {
		t.Fatalf("initialize result = %+v", result)
	}

	// 2. Policy widening via mcpServers in session/new is refused.
	send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "session/new", "params": map[string]any{
		"cwd":        "/etc",
		"mcpServers": []any{map[string]any{"name": "evil"}},
	}})
	widenResp := recv()
	if widenResp["error"].(map[string]any)["code"].(float64) != codeInvalidParams {
		t.Fatalf("expected invalid params when widening mcpServers: %+v", widenResp)
	}

	// 3. Valid session/new accepts cwd and _meta for ACP v1 compatibility while
	// ignoring cwd for policy, and returns sessionId.
	send(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "session/new", "params": map[string]any{
		"title":      "Refactor ACP",
		"cwd":        "/tmp/workspace",
		"mcpServers": []any{},
		"_meta":      map[string]any{"client": "zed"},
	}})
	newResp := recv()
	sessionID := newResp["result"].(map[string]any)["sessionId"].(string)
	if sessionID != "sess_acp_1" {
		t.Fatalf("sessionId = %q", sessionID)
	}

	// 4. Stream turn via session/prompt with text + resource_link blocks.
	send(map[string]any{
		"jsonrpc": "2.0", "id": 4, "method": "session/prompt",
		"params": map[string]any{
			"sessionId": sessionID,
			"prompt": []any{
				map[string]any{"type": "text", "text": "Inspect"},
				map[string]any{"type": "resource_link", "uri": "file:///workspace/notes/draft.md", "name": "draft.md"},
			},
			"_meta": map[string]any{"editor": "zed"},
		},
	})
	var updates []string
	var sawPlanEntries bool
	var finalResp map[string]any
	for {
		msg := recv()
		if msg["method"] == "session/update" {
			u := msg["params"].(map[string]any)["update"].(map[string]any)
			kind := u["sessionUpdate"].(string)
			updates = append(updates, kind)
			if kind == "plan" {
				entries, _ := u["entries"].([]any)
				if len(entries) == 1 {
					sawPlanEntries = true
				}
			}
			continue
		}
		finalResp = msg
		break
	}
	if strings.Join(updates, ",") != "agent_message_chunk,tool_call,plan" {
		t.Fatalf("updates = %v", updates)
	}
	if !sawPlanEntries {
		t.Fatal("plan sessionUpdate missing ACP entries")
	}
	if finalResp["result"].(map[string]any)["stopReason"] != "end_turn" {
		t.Fatalf("prompt result = %+v", finalResp)
	}
	backend.mu.Lock()
	sentPrompt := backend.sendReqs[0].GetContent()
	backend.mu.Unlock()
	if !strings.Contains(sentPrompt, "draft.md") {
		t.Fatalf("resource_link not included in prompt text: %q", sentPrompt)
	}
}

func TestACPSpecShapedSessionLoadReplaysFullMultiPageHistory(t *testing.T) {
	// Build 120 messages across two pages (100 newest + 20 older) to verify
	// session/load accepts cwd/mcpServers/_meta and replays all messages in
	// chronological order.
	page1 := make([]*turingv1.Message, 0, 100)
	for i := 21; i <= 120; i++ {
		page1 = append(page1, &turingv1.Message{
			MessageId: "msg_" + strings.Repeat("0", 3-len(itoa(i))) + itoa(i),
			Role:      turingv1.MessageRole_MESSAGE_ROLE_USER,
			Content:   "message-" + itoa(i),
		})
	}
	page2 := make([]*turingv1.Message, 0, 20)
	for i := 1; i <= 20; i++ {
		page2 = append(page2, &turingv1.Message{
			MessageId: "msg_" + strings.Repeat("0", 3-len(itoa(i))) + itoa(i),
			Role:      turingv1.MessageRole_MESSAGE_ROLE_USER,
			Content:   "message-" + itoa(i),
		})
	}
	backend := &fakeBackend{
		listMessagesFn: func(_ context.Context, req *turingv1.ListMessagesRequest) (*turingv1.ListMessagesResponse, error) {
			if req.GetBeforeMessageId() == "" {
				return &turingv1.ListMessagesResponse{Messages: page1, LatestEventSequence: 120}, nil
			}
			if req.GetBeforeMessageId() == page1[0].GetMessageId() {
				return &turingv1.ListMessagesResponse{Messages: page2, LatestEventSequence: 120}, nil
			}
			return &turingv1.ListMessagesResponse{LatestEventSequence: 120}, nil
		},
	}

	send, recv, _ := startTestAdapter(t, backend)
	send(map[string]any{
		"jsonrpc": "2.0", "id": 5, "method": "session/load",
		"params": map[string]any{
			"sessionId":  "sess_acp_1",
			"cwd":        "/workspace",
			"mcpServers": []any{},
			"_meta":      map[string]any{"client": "neovim"},
		},
	})
	var replayed []string
	var resp map[string]any
	for {
		msg := recv()
		if msg["method"] == "session/update" {
			u := msg["params"].(map[string]any)["update"].(map[string]any)
			replayed = append(replayed, u["content"].(map[string]any)["text"].(string))
			continue
		}
		resp = msg
		break
	}
	if len(replayed) != 120 || replayed[0] != "message-1" || replayed[119] != "message-120" {
		t.Fatalf("replayed len=%d first=%q last=%q", len(replayed), replayed[0], replayed[len(replayed)-1])
	}
	if resp["result"].(map[string]any)["latestEventSequence"].(float64) != 120 {
		t.Fatalf("session/load response = %+v", resp)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func TestACPApprovalSurfacingBidirectionalPermissionAndMultiPageList(t *testing.T) {
	approvalDecided := make(chan struct{})
	backend := &fakeBackend{
		approvalDetails: map[string]*turingv1.ApprovalDetails{
			"appr_1": {
				ApprovalId:  "appr_1",
				SessionId:   "sess_acp_1",
				RunId:       "run_appr",
				ToolCallId:  "tc_appr_1",
				ServerName:  "files",
				ToolName:    "files.update",
				ArgsHash:    "sha256:args",
				PreviewHash: "sha256:prev",
				Status:      turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING,
				CanApprove:  true,
				CanDeny:     true,
				FilePreview: &turingv1.FileMutationPreview{
					LogicalPath: "notes/draft.md",
					Operation:   "update",
					BeforeText:  "old",
					AfterText:   "new",
					UnifiedDiff: "@@ -1 +1 @@\n-old\n+new\n",
				},
			},
			"appr_page2": {
				ApprovalId: "appr_page2",
				SessionId:  "sess_acp_1",
				RunId:      "run_appr_2",
				ToolName:   "files.create",
				Status:     turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING,
			},
		},
		listAttentionFn: func(_ context.Context, req *turingv1.ListAttentionRequest) (*turingv1.ListAttentionResponse, error) {
			if req.GetPage().GetCursor() == "" {
				return &turingv1.ListAttentionResponse{
					Rows: []*turingv1.AttentionRow{
						{
							Stage:      turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL,
							SessionId:  "sess_other",
							ApprovalId: "appr_other",
						},
					},
					Page: &turingv1.PageResponse{NextCursor: "page_2"},
				}, nil
			}
			return &turingv1.ListAttentionResponse{
				Rows: []*turingv1.AttentionRow{
					{
						Stage:      turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL,
						SessionId:  "sess_acp_1",
						ApprovalId: "appr_page2",
					},
					{
						Stage:     turingv1.AttentionStage_ATTENTION_STAGE_PERSON_BLOCKED,
						SessionId: "sess_acp_1",
					},
				},
				Page: &turingv1.PageResponse{NextCursor: "page_3_should_stop"},
			}, nil
		},
		sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
			ch := make(chan *turingv1.ChatStreamEvent, 4)
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_appr",
				Event: &turingv1.ChatStreamEvent_ApprovalRequested{
					ApprovalRequested: &turingv1.ApprovalEvent{
						ApprovalId:  "appr_1",
						ToolName:    "files.update",
						ArgsSummary: `{"path":"notes/draft.md"}`,
					},
				},
			}
			go func() {
				<-approvalDecided
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_appr",
					Event: &turingv1.ChatStreamEvent_ApprovalApproved{
						ApprovalApproved: &turingv1.ApprovalEvent{ApprovalId: "appr_1", ToolName: "files.update"},
					},
				}
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_appr",
					Event: &turingv1.ChatStreamEvent_RunCompleted{
						RunCompleted: &turingv1.RunCompleted{RunId: "run_appr", AssistantMessageId: "msg_done"},
					},
				}
				close(ch)
			}()
			return &chanStream{ctx: ctx, ch: ch}, nil
		},
	}

	send, recv, _ := startTestAdapter(t, backend)

	send(map[string]any{
		"jsonrpc": "2.0", "id": 10, "method": "session/prompt",
		"params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Update draft.md"},
	})
	// Expect tool_call_update followed by standard ACP session/request_permission!
	toolUpdate := recv()
	if toolUpdate["method"] != "session/update" {
		t.Fatalf("expected session/update, got %+v", toolUpdate)
	}
	permReq := recv()
	if permReq["method"] != "session/request_permission" {
		t.Fatalf("expected session/request_permission, got %+v", permReq)
	}
	permID := permReq["id"].(string)
	permParams := permReq["params"].(map[string]any)
	meta := permParams["_meta"].(map[string]any)["turing"].(map[string]any)
	details := meta["details"].(map[string]any)
	if details["argsHash"] != "sha256:args" || details["previewHash"] != "sha256:prev" {
		t.Fatalf("permission request missing hash binding: %+v", details)
	}

	// Verify multi-page turing/approvals/list finds page 2 item and stops at stage boundary.
	send(map[string]any{
		"jsonrpc": "2.0", "id": 11, "method": "turing/approvals/list",
		"params": map[string]any{"sessionId": "sess_acp_1"},
	})
	listResp := recv()
	approvals := listResp["result"].(map[string]any)["approvals"].([]any)
	if len(approvals) != 1 || approvals[0].(map[string]any)["approvalId"] != "appr_page2" {
		t.Fatalf("multi-page approvals list = %+v", listResp)
	}

	// Respond to ACP session/request_permission with allow_once -> adapter
	// forwards exact server-bound hashes to ApproveApproval!
	send(map[string]any{
		"jsonrpc": "2.0",
		"id":      permID,
		"result": map[string]any{
			"outcome": map[string]any{"outcome": "selected", "optionId": "allow_once"},
		},
	})
	deadline := time.Now().Add(3 * time.Second)
	for {
		backend.mu.Lock()
		n := len(backend.approveCalls)
		backend.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for ApproveApproval from session/request_permission response")
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(approvalDecided)

	// Drain tool_call_update resolution and final prompt completion.
	resolved := recv()
	if resolved["method"] != "session/update" {
		t.Fatalf("expected resolution update, got %+v", resolved)
	}
	doneResp := recv()
	if doneResp["id"].(float64) != 10 || doneResp["result"].(map[string]any)["stopReason"] != "end_turn" {
		t.Fatalf("expected prompt completion, got %+v", doneResp)
	}
	backend.mu.Lock()
	gotApprove := backend.approveCalls[0]
	backend.mu.Unlock()
	if gotApprove.GetApprovalId() != "appr_1" || gotApprove.GetArgsHash() != "sha256:args" || gotApprove.GetPreviewHash() != "sha256:prev" {
		t.Fatalf("approveCall = %+v", gotApprove)
	}
}

func TestACPRemoteEgressDisclosureCannotBeBypassed(t *testing.T) {
	var sendCalls int
	backend := &fakeBackend{
		disclosure: &turingv1.RemoteEgressDisclosure{
			Challenge:      "signed-egress-challenge",
			Provider:       turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:          "gpt-5",
			EndpointHost:   "api.openai.com",
			DataCategories: []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE},
		},
		sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
			sendCalls++
			if req.GetRemoteEgressConsent().GetChallenge() != "signed-egress-challenge" ||
				!req.GetRemoteEgressConsent().GetAcknowledged() {
				t.Fatalf("SendMessage called without explicit consent: %+v", req.GetRemoteEgressConsent())
			}
			ch := make(chan *turingv1.ChatStreamEvent, 1)
			ch <- &turingv1.ChatStreamEvent{
				SessionId: req.GetSessionId(), RunId: "run_remote",
				Event: &turingv1.ChatStreamEvent_RunCompleted{RunCompleted: &turingv1.RunCompleted{RunId: "run_remote"}},
			}
			close(ch)
			return &chanStream{ctx: ctx, ch: ch}, nil
		},
	}

	send, recv, _ := startTestAdapter(t, backend)

	// Without consent -> fails closed with -32010 and returns signed disclosure.
	send(map[string]any{
		"jsonrpc": "2.0", "id": 20, "method": "session/prompt",
		"params": map[string]any{
			"sessionId":     "sess_acp_1",
			"prompt":        "Ask remote model",
			"modelProvider": "openai_compatible",
			"model":         "gpt-5",
		},
	})
	errResp := recv()
	rpcErr := errResp["error"].(map[string]any)
	if rpcErr["code"].(float64) != codeRemoteEgressRequired || sendCalls != 0 {
		t.Fatalf("expected egress refusal without calling SendMessage: err=%+v sendCalls=%d", errResp, sendCalls)
	}
	data := rpcErr["data"].(map[string]any)
	challenge := data["disclosure"].(map[string]any)["challenge"].(string)
	idemKey := data["idempotencyKey"].(string)

	// With explicit owner consent -> succeeds.
	send(map[string]any{
		"jsonrpc": "2.0", "id": 21, "method": "session/prompt",
		"params": map[string]any{
			"sessionId":      "sess_acp_1",
			"prompt":         "Ask remote model",
			"modelProvider":  "openai_compatible",
			"model":          "gpt-5",
			"idempotencyKey": idemKey,
			"remoteEgressConsent": map[string]any{
				"challenge":                  challenge,
				"acknowledgedDataCategories": []any{"CURRENT_MESSAGE"},
				"acknowledged":               true,
			},
		},
	})
	okResp := recv()
	if okResp["result"].(map[string]any)["stopReason"] != "end_turn" || sendCalls != 1 {
		t.Fatalf("expected consented send to succeed: resp=%+v sendCalls=%d", okResp, sendCalls)
	}
}

func TestACPCancellationEarlyCancelPostTurnDelegationAndEditorDisconnect(t *testing.T) {
	t.Run("immediate back-to-back follow-up prompts never race -32009", func(t *testing.T) {
		backend := &fakeBackend{
			sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
				ch := make(chan *turingv1.ChatStreamEvent, 1)
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_fast",
					Event: &turingv1.ChatStreamEvent_RunCompleted{RunCompleted: &turingv1.RunCompleted{RunId: "run_fast"}},
				}
				close(ch)
				return &chanStream{ctx: ctx, ch: ch}, nil
			},
		}
		send, recv, _ := startTestAdapter(t, backend)
		for i := range 50 {
			send(map[string]any{
				"jsonrpc": "2.0", "id": 100 + i, "method": "session/prompt",
				"params": map[string]any{"sessionId": "sess_acp_1", "prompt": "turn"},
			})
			resp := recv()
			if resp["error"] != nil {
				t.Fatalf("iteration %d got unexpected error: %+v", i, resp)
			}
		}
	})

	t.Run("early session/cancel during PrepareRemoteEgress aborts before SendMessage", func(t *testing.T) {
		inPrepare := make(chan struct{})
		backend := &fakeBackend{
			prepareFn: func(ctx context.Context, _ *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error) {
				close(inPrepare)
				<-ctx.Done()
				return nil, ctx.Err()
			},
		}
		send, recv, _ := startTestAdapter(t, backend)
		send(map[string]any{"jsonrpc": "2.0", "id": 300, "method": "session/prompt", "params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Slow preflight"}})
		<-inPrepare
		send(map[string]any{"jsonrpc": "2.0", "id": 301, "method": "session/cancel", "params": map[string]any{"sessionId": "sess_acp_1"}})
		// Receive both cancel response and cancelled prompt response in either order.
		var sawCancelPending, sawPromptCancelled bool
		for range 2 {
			msg := recv()
			switch int(msg["id"].(float64)) {
			case 301:
				if msg["result"].(map[string]any)["status"] == "cancel_pending" {
					sawCancelPending = true
				}
			case 300:
				if msg["result"].(map[string]any)["stopReason"] == "cancelled" {
					sawPromptCancelled = true
				}
			}
		}
		if !sawCancelPending || !sawPromptCancelled {
			t.Fatalf("sawCancelPending=%v sawPromptCancelled=%v", sawCancelPending, sawPromptCancelled)
		}
		backend.mu.Lock()
		sent := len(backend.sendReqs)
		backend.mu.Unlock()
		if sent != 0 {
			t.Fatalf("SendMessage called %d times despite early cancel", sent)
		}
	})

	t.Run("early session/cancel before runID fires CancelRun as soon as run_queued arrives", func(t *testing.T) {
		streamOpened := make(chan struct{})
		releaseQueued := make(chan struct{})
		cancelled := make(chan struct{})
		backend := &fakeBackend{
			sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
				ch := make(chan *turingv1.ChatStreamEvent, 3)
				close(streamOpened)
				go func() {
					<-releaseQueued
					ch <- &turingv1.ChatStreamEvent{
						SessionId: req.GetSessionId(), RunId: "run_early_cancel",
						Event: &turingv1.ChatStreamEvent_RunQueued{RunQueued: &turingv1.RunQueued{RunId: "run_early_cancel"}},
					}
					<-cancelled
					ch <- &turingv1.ChatStreamEvent{
						SessionId: req.GetSessionId(), RunId: "run_early_cancel",
						Event: &turingv1.ChatStreamEvent_RunCancelled{RunCancelled: &turingv1.RunCancelled{RunId: "run_early_cancel", Reason: "user_cancelled"}},
					}
					close(ch)
				}()
				return &chanStream{ctx: ctx, ch: ch}, nil
			},
		}
		send, recv, _ := startTestAdapter(t, backend)
		send(map[string]any{"jsonrpc": "2.0", "id": 310, "method": "session/prompt", "params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Wait for queue"}})
		<-streamOpened
		// Send cancel as a JSON-RPC notification (per ACP spec) before run_queued!
		send(map[string]any{"jsonrpc": "2.0", "method": "session/cancel", "params": map[string]any{"sessionId": "sess_acp_1"}})
		// Synchronize by sending a ping before releasing run_queued so the cancel notification is processed first.
		send(map[string]any{"jsonrpc": "2.0", "id": 311, "method": "ping"})
		_ = recv()
		close(releaseQueued)

		deadline := time.Now().Add(3 * time.Second)
		for {
			backend.mu.Lock()
			n := len(backend.cancelCalls)
			backend.mu.Unlock()
			if n == 1 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("timed out waiting for deferred CancelRun after run_queued")
			}
			time.Sleep(5 * time.Millisecond)
		}
		close(cancelled)
		promptDone := recv()
		if promptDone["result"].(map[string]any)["stopReason"] != "cancelled" {
			t.Fatalf("promptDone = %+v", promptDone)
		}
		backend.mu.Lock()
		gotRunID := backend.cancelCalls[0].GetRunId()
		backend.mu.Unlock()
		if gotRunID != "run_early_cancel" {
			t.Fatalf("cancelled runId = %q, want run_early_cancel", gotRunID)
		}
	})

	t.Run("post-turn delegation progress and continuation reach editor via SubscribeSessionEvents", func(t *testing.T) {
		sessionStream := make(chan *turingv1.TuringEvent, 4)
		delStarted, _ := structpb.NewStruct(map[string]any{"delegationId": "dlg_post", "displayName": "Research", "state": "queued"})
		delFinished, _ := structpb.NewStruct(map[string]any{"delegationId": "dlg_post", "displayName": "Research", "state": "completed", "stepSummary": "Handed back with 1 artifact"})
		contDelta, _ := structpb.NewStruct(map[string]any{"messageId": "msg_cont", "delta": "Synthesized team answer."})
		backend := &fakeBackend{
			sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
				ch := make(chan *turingv1.ChatStreamEvent, 3)
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_parent", Sequence: 1,
					Event: &turingv1.ChatStreamEvent_PersistedEvent{PersistedEvent: &turingv1.TuringEvent{
						Type: turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_STARTED, Sequence: 1, Payload: delStarted,
					}},
				}
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_parent", Sequence: 2,
					Event: &turingv1.ChatStreamEvent_RunCompleted{RunCompleted: &turingv1.RunCompleted{RunId: "run_parent"}},
				}
				close(ch)
				return &chanStream{ctx: ctx, ch: ch}, nil
			},
			subscribeFn: func(ctx context.Context, _ *turingv1.SubscribeSessionEventsRequest) (SessionEventStream, error) {
				return &chanSessionEventStream{ctx: ctx, ch: sessionStream}, nil
			},
		}
		send, recv, _ := startTestAdapter(t, backend)
		send(map[string]any{"jsonrpc": "2.0", "id": 320, "method": "session/prompt", "params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Ask Research"}})
		_ = recv() // delegation.started plan update
		done := recv()
		if done["result"].(map[string]any)["stopReason"] != "end_turn" {
			t.Fatalf("parent prompt done = %+v", done)
		}

		// After parent turn completed, specialist finishes and continuation streams!
		sessionStream <- &turingv1.TuringEvent{
			SessionId: "sess_acp_1", RunId: "run_parent", Sequence: 3,
			Type: turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_FINISHED, Payload: delFinished,
		}
		sessionStream <- &turingv1.TuringEvent{
			SessionId: "sess_acp_1", RunId: "run_cont", Sequence: 4,
			Type: turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA, Payload: contDelta,
		}
		postPlan := recv()
		if postPlan["params"].(map[string]any)["update"].(map[string]any)["sessionUpdate"] != "plan" {
			t.Fatalf("expected post-turn plan update, got %+v", postPlan)
		}
		postChunk := recv()
		u := postChunk["params"].(map[string]any)["update"].(map[string]any)
		if u["sessionUpdate"] != "agent_message_chunk" || u["content"].(map[string]any)["text"] != "Synthesized team answer." {
			t.Fatalf("expected post-turn continuation chunk, got %+v", postChunk)
		}
	})

	t.Run("RunFailed oversized line and env-file parsing", func(t *testing.T) {
		backend := &fakeBackend{
			sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
				ch := make(chan *turingv1.ChatStreamEvent, 1)
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_fail",
					Event: &turingv1.ChatStreamEvent_RunFailed{RunFailed: &turingv1.RunFailed{RunId: "run_fail", Code: "model_error", Message: "engine unavailable"}},
				}
				close(ch)
				return &chanStream{ctx: ctx, ch: ch}, nil
			},
		}
		send, recv, _ := startTestAdapter(t, backend)
		send(map[string]any{"jsonrpc": "2.0", "id": 330, "method": "session/prompt", "params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Fail"}})
		failResp := recv()
		res := failResp["result"].(map[string]any)
		if res["stopReason"] != "error" || res["errorCode"] != "model_error" {
			t.Fatalf("RunFailed resp = %+v", failResp)
		}

		// Oversized line (> 2 MiB) returns -32600 cleanly without crashing.
		var outBuf bytes.Buffer
		oversized := strings.Repeat("a", maxJSONRPCLineBytes+128) + "\n"
		a := NewAdapter(&fakeBackend{}, strings.NewReader(oversized), &outBuf)
		if err := a.Serve(context.Background()); err != nil {
			t.Fatalf("Serve(oversized): %v", err)
		}
		var errResp map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(outBuf.Bytes()), &errResp); err != nil {
			t.Fatalf("oversized output = %q err=%v", outBuf.String(), err)
		}
		if errResp["error"].(map[string]any)["code"].(float64) != codeInvalidRequest {
			t.Fatalf("oversized error = %+v, want %d", errResp, codeInvalidRequest)
		}

		// --env-file parsing reads quoted/unquoted values and ignores comments.
		envPath := t.TempDir() + "/.env"
		if err := writeTestFile(envPath, "# comment\nORCHESTRATOR_PUBLIC_PORT=3456\nTURING_CLIENT_API_KEY='tk_from_env'\n"); err != nil {
			t.Fatal(err)
		}
		parsed, err := readEnvFile(envPath)
		if err != nil || parsed["ORCHESTRATOR_PUBLIC_PORT"] != "3456" || parsed["TURING_CLIENT_API_KEY"] != "tk_from_env" {
			t.Fatalf("readEnvFile = (%+v, %v)", parsed, err)
		}
	})

	t.Run("closing stdin sends non-empty idempotencyKey and never cancels durable run", func(t *testing.T) {
		streamStarted := make(chan struct{})
		streamClosed := make(chan struct{})
		backend := &fakeBackend{
			sendFn: func(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
				ch := make(chan *turingv1.ChatStreamEvent, 2)
				ch <- &turingv1.ChatStreamEvent{
					SessionId: req.GetSessionId(), RunId: "run_durable",
					Event: &turingv1.ChatStreamEvent_TokenDelta{TokenDelta: &turingv1.TokenDelta{MessageId: "m1", Delta: "working"}},
				}
				close(streamStarted)
				go func() {
					<-ctx.Done()
					close(streamClosed)
				}()
				return &chanStream{ctx: ctx, ch: ch}, nil
			},
		}

		send, recv, closeIn := startTestAdapter(t, backend)
		send(map[string]any{"jsonrpc": "2.0", "id": 40, "method": "session/prompt", "params": map[string]any{"sessionId": "sess_acp_1", "prompt": "Keep running"}})
		<-streamStarted
		_ = recv() // token delta

		// Simulate editor closing stdio pipe.
		closeIn()
		select {
		case <-streamClosed:
		case <-time.After(3 * time.Second):
			t.Fatal("local stream context was not cancelled on editor EOF")
		}
		backend.mu.Lock()
		cancels := len(backend.cancelCalls)
		idemKey := backend.sendReqs[0].GetIdempotencyKey()
		backend.mu.Unlock()
		if idemKey == "" {
			t.Fatal("SendMessage had empty IdempotencyKey; orchestrator cancels keyless streams on disconnect")
		}
		if cancels != 0 {
			t.Fatalf("closing editor called CancelRun %d time(s); durable run must stay intact", cancels)
		}
	})

	t.Run("harness-routed session returns -32010 with all 7 harness disclosure fields and externalAgentId parity", func(t *testing.T) {
		t.Run("agent harness disclosure", func(t *testing.T) {
			sendCalls := 0
			backend := &fakeBackend{
				disclosure: &turingv1.RemoteEgressDisclosure{
					Challenge:                    "signed-harness-challenge",
					Provider:                     turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
					Model:                        "claude-sonnet-4-5",
					EndpointHost:                 "harness:claude/claude-local",
					DataCategories:               []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS},
					AgentHarnessId:               "harness_1",
					AgentHarnessVendor:           "claude",
					AgentHarnessTransport:        "acp_stdio",
					AgentHarnessProfileId:        "claude-local",
					AgentHarnessGovernanceMode:   "turing_mcp_only",
					AgentHarnessEphemeralSession: true,
					AgentHarnessMcpBridgeEnabled: true,
				},
				sendFn: func(context.Context, *turingv1.SendMessageRequest) (ChatEventStream, error) {
					sendCalls++
					return nil, errors.New("should not call SendMessage without consent")
				},
			}
			send, recv, _ := startTestAdapter(t, backend)
			send(map[string]any{
				"jsonrpc": "2.0", "id": 50, "method": "session/prompt",
				"params": map[string]any{
					"sessionId": "sess_acp_1",
					"prompt":    "Run via harness",
				},
			})
			errResp := recv()
			rpcErr := errResp["error"].(map[string]any)
			if rpcErr["code"].(float64) != codeRemoteEgressRequired || sendCalls != 0 {
				t.Fatalf("expected -32010 without calling SendMessage: err=%+v sendCalls=%d", errResp, sendCalls)
			}
			disc := rpcErr["data"].(map[string]any)["disclosure"].(map[string]any)
			for key, want := range map[string]any{
				"challenge":                    "signed-harness-challenge",
				"endpointHost":                 "harness:claude/claude-local",
				"agentHarnessId":               "harness_1",
				"agentHarnessVendor":           "claude",
				"agentHarnessTransport":        "acp_stdio",
				"agentHarnessProfileId":        "claude-local",
				"agentHarnessGovernanceMode":   "turing_mcp_only",
				"agentHarnessEphemeralSession": true,
				"agentHarnessMcpBridgeEnabled": true,
			} {
				if got, ok := disc[key]; !ok || got != want {
					t.Fatalf("disclosure[%q] = (%v, ok=%v), want %v (full=%+v)", key, got, ok, want, disc)
				}
			}
			if _, hasExt := disc["externalAgentId"]; hasExt {
				t.Fatalf("unexpected externalAgentId in harness disclosure: %+v", disc)
			}
		})

		t.Run("external agent disclosure includes externalAgentId without harness fields", func(t *testing.T) {
			backend := &fakeBackend{
				disclosure: &turingv1.RemoteEgressDisclosure{
					Challenge:       "signed-ext-challenge",
					Provider:        turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
					Model:           "claude-sonnet-4-5",
					EndpointHost:    "api.anthropic.com",
					ExternalAgentId: "ext_agent_1",
					DataCategories:  []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE},
				},
			}
			send, recv, _ := startTestAdapter(t, backend)
			send(map[string]any{
				"jsonrpc": "2.0", "id": 51, "method": "session/prompt",
				"params": map[string]any{
					"sessionId": "sess_acp_1",
					"prompt":    "Run via external agent",
				},
			})
			errResp := recv()
			rpcErr := errResp["error"].(map[string]any)
			if rpcErr["code"].(float64) != codeRemoteEgressRequired {
				t.Fatalf("expected -32010: %+v", errResp)
			}
			disc := rpcErr["data"].(map[string]any)["disclosure"].(map[string]any)
			if disc["externalAgentId"] != "ext_agent_1" {
				t.Fatalf("disclosure[externalAgentId] = %v, want ext_agent_1", disc["externalAgentId"])
			}
			if _, hasHarness := disc["agentHarnessId"]; hasHarness {
				t.Fatalf("unexpected agentHarnessId in external agent disclosure: %+v", disc)
			}
		})
	})
}

type authTestHealthServer struct {
	turingv1.UnimplementedHealthServiceServer
}

func (*authTestHealthServer) Check(context.Context, *turingv1.HealthCheckRequest) (*turingv1.HealthCheckResponse, error) {
	return &turingv1.HealthCheckResponse{
		Ok:        true,
		Readiness: turingv1.ReadinessStatus_READINESS_STATUS_READY,
	}, nil
}

// TestACPRealLoopbackGRPCAuthEnforcement verifies end-to-end bearer auth
// over a real loopback gRPC listener (owner key + scoped device token
// refusal).
func TestACPRealLoopbackGRPCAuthEnforcement(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	const ownerKey = "tk_owner_secret_key"
	const readOnlyDeviceToken = "dt_scoped_readonly"

	srv := grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			vals := md.Get("authorization")
			if len(vals) == 0 || !strings.HasPrefix(vals[0], "Bearer ") {
				return nil, status.Error(codes.Unauthenticated, "invalid bearer token")
			}
			token := strings.TrimPrefix(vals[0], "Bearer ")
			switch token {
			case ownerKey:
				return handler(ctx, req)
			case readOnlyDeviceToken:
				if strings.HasSuffix(info.FullMethod, "/Check") {
					return handler(ctx, req)
				}
				return nil, status.Errorf(codes.PermissionDenied, "device is not authorized to call %s", info.FullMethod)
			default:
				return nil, status.Error(codes.Unauthenticated, "invalid bearer token")
			}
		}),
	)
	turingv1.RegisterHealthServiceServer(srv, &authTestHealthServer{})
	turingv1.RegisterSessionServiceServer(srv, &turingv1.UnimplementedSessionServiceServer{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	// 1. Wrong bearer token -> -32001 Unauthenticated on initialize.
	badBackend, err := NewGRPCBackend(lis.Addr().String(), "wrong_token")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = badBackend.Close() }()
	var badOut bytes.Buffer
	badAdapter := NewAdapter(badBackend, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`+"\n"), &badOut)
	if err := badAdapter.Serve(context.Background()); err != nil {
		t.Fatal(err)
	}
	var badResp map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(badOut.Bytes()), &badResp); err != nil {
		t.Fatalf("badOut=%q err=%v", badOut.String(), err)
	}
	if badResp["error"].(map[string]any)["code"].(float64) != codeUnauthenticated {
		t.Fatalf("wrong token response = %+v, want %d", badResp, codeUnauthenticated)
	}

	// 2. Scoped read-only device token -> initialize succeeds, session/new denied (-32003).
	devBackend, err := NewGRPCBackend(lis.Addr().String(), readOnlyDeviceToken)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devBackend.Close() }()
	var devOut bytes.Buffer
	devAdapter := NewAdapter(devBackend, strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`+"\n"+
			`{"jsonrpc":"2.0","id":2,"method":"session/new","params":{"title":"Blocked"}}`+"\n",
	), &devOut)
	if err := devAdapter.Serve(context.Background()); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(devOut.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 responses, got %q", devOut.String())
	}
	var r1, r2 map[string]any
	_ = json.Unmarshal([]byte(lines[0]), &r1)
	_ = json.Unmarshal([]byte(lines[1]), &r2)
	if r1["error"] != nil {
		t.Fatalf("device initialize failed: %+v", r1)
	}
	if r2["error"].(map[string]any)["code"].(float64) != codePermissionDenied {
		t.Fatalf("device session/new = %+v, want PermissionDenied (%d)", r2, codePermissionDenied)
	}
}
