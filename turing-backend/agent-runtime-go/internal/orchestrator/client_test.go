package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// fakeSessions implements turingv1.SessionServiceClient by embedding the
// interface: only SearchMessages is exercised here, and any other call this
// package starts making will panic loudly rather than silently returning zeroes.
type fakeSessions struct {
	turingv1.SessionServiceClient

	gotCtx       context.Context // recorded so the test can assert on the outgoing auth metadata
	gotReq       *turingv1.SearchMessagesRequest
	resp         *turingv1.SearchMessagesResponse
	gotRecallReq *turingv1.RecallMessagesRequest
	recallResp   *turingv1.RecallMessagesResponse
	err          error
}

func (f *fakeSessions) SearchMessages(ctx context.Context, in *turingv1.SearchMessagesRequest, _ ...grpc.CallOption) (*turingv1.SearchMessagesResponse, error) {
	f.gotCtx = ctx
	f.gotReq = in
	return f.resp, f.err
}

func (f *fakeSessions) RecallMessages(ctx context.Context, in *turingv1.RecallMessagesRequest, _ ...grpc.CallOption) (*turingv1.RecallMessagesResponse, error) {
	f.gotCtx = ctx
	f.gotRecallReq = in
	return f.recallResp, f.err
}

func TestRecallMessagesMapsHitsAndForwardsAuthMetadata(t *testing.T) {
	createdAt := time.Date(2026, 4, 5, 6, 7, 8, 0, time.UTC)
	fake := &fakeSessions{recallResp: &turingv1.RecallMessagesResponse{Hits: []*turingv1.RecallHit{{
		Message: &turingv1.Message{
			MessageId:   "msg-r1",
			SessionId:   "session-old",
			Role:        turingv1.MessageRole_MESSAGE_ROLE_SYSTEM,
			ContentType: backendegress.DelegationResultsContentType,
			Content:     "Research: 東京 confirmed",
			CreatedAt:   timestamppb.New(createdAt),
		},
		Score:        12.5,
		MatchedTerms: 1,
		Snippet:      "Research: 東京 confirmed",
		MatchSources: []string{"cjk", "lexical"},
	}}}}
	client := &Client{sessions: fake, token: "runtime-token"}

	hits, err := client.RecallMessages(context.Background(), memory.RecallRequest{
		Terms:            []string{"東京"},
		MatchMode:        "terms",
		CurrentSessionID: "session-now",
		SemanticQuery:    "東京の研究室",
		Limit:            40,
	})
	if err != nil {
		t.Fatalf("RecallMessages: %v", err)
	}
	md, _ := metadata.FromOutgoingContext(fake.gotCtx)
	if auth := md.Get("authorization"); len(auth) != 1 || auth[0] != "Bearer runtime-token" {
		t.Fatalf("authorization metadata = %v, want Bearer runtime-token", auth)
	}
	if fake.gotRecallReq.GetCurrentSessionId() != "session-now" || fake.gotRecallReq.GetSemanticQuery() != "東京の研究室" || fake.gotRecallReq.GetLimit() != 40 {
		t.Fatalf("unexpected proto request: %+v", fake.gotRecallReq)
	}
	if len(hits) != 1 || hits[0].Excerpt.MessageID != "msg-r1" || hits[0].Excerpt.Role != "system" ||
		hits[0].Excerpt.ContentType != backendegress.DelegationResultsContentType || hits[0].MatchedTerms != 1 {
		t.Fatalf("unexpected mapped hits: %+v", hits)
	}
}

// The row id is the thing recall dedupes on, and it was in fact dropped here
// once. Pin the whole mapping, field by field: the compile-time
// `var _ memory.Searcher = (*Client)(nil)` assertion only checks the signature,
// so nothing else notices when a field stops being carried across.
func TestSearchMessagesMapsEveryFieldIncludingTheRowID(t *testing.T) {
	createdAt := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	fake := &fakeSessions{resp: &turingv1.SearchMessagesResponse{Messages: []*turingv1.Message{{
		MessageId:   "msg-1",
		SessionId:   "session-1",
		Role:        turingv1.MessageRole_MESSAGE_ROLE_USER,
		ContentType: "text",
		Content:     "I fly out on the 14th",
		CreatedAt:   timestamppb.New(createdAt),
	}}}}
	client := &Client{sessions: fake, token: "secret-token"}

	got, err := client.SearchMessages(context.Background(), "flight", "", "", 10)
	if err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	want := []memory.Excerpt{{
		MessageID:   "msg-1",
		SessionID:   "session-1",
		Role:        "user",
		ContentType: "text",
		Content:     "I fly out on the 14th",
		CreatedAt:   createdAt,
	}}
	if len(got) != len(want) {
		t.Fatalf("got %d excerpts, want %d", len(got), len(want))
	}
	if got[0].MessageID != want[0].MessageID {
		t.Errorf("MessageID = %q, want %q (recall dedupes on the row id)", got[0].MessageID, want[0].MessageID)
	}
	if got[0].SessionID != want[0].SessionID {
		t.Errorf("SessionID = %q, want %q", got[0].SessionID, want[0].SessionID)
	}
	if got[0].Role != want[0].Role {
		t.Errorf("Role = %q, want %q", got[0].Role, want[0].Role)
	}
	if got[0].ContentType != want[0].ContentType {
		t.Errorf("ContentType = %q, want %q", got[0].ContentType, want[0].ContentType)
	}
	if got[0].Content != want[0].Content {
		t.Errorf("Content = %q, want %q", got[0].Content, want[0].Content)
	}
	if !got[0].CreatedAt.Equal(want[0].CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got[0].CreatedAt, want[0].CreatedAt)
	}
}

func TestSearchMessagesPreservesContentTypeIncludingDelegationResults(t *testing.T) {
	createdAt := time.Date(2026, 8, 4, 10, 0, 0, 0, time.UTC)
	fake := &fakeSessions{resp: &turingv1.SearchMessagesResponse{Messages: []*turingv1.Message{
		{
			MessageId:   "msg-join",
			SessionId:   "session-1",
			Role:        turingv1.MessageRole_MESSAGE_ROLE_SYSTEM,
			ContentType: backendegress.DelegationResultsContentType,
			Content:     "Research — completed\nFound quorum constraints.",
			CreatedAt:   timestamppb.New(createdAt),
		},
		{
			MessageId:   "msg-notice",
			SessionId:   "session-1",
			Role:        turingv1.MessageRole_MESSAGE_ROLE_SYSTEM,
			ContentType: backendegress.DelegationNoticeContentType,
			Content:     "Research was stopped.",
			CreatedAt:   timestamppb.New(createdAt),
		},
		{
			MessageId:   "msg-assistant",
			SessionId:   "session-1",
			Role:        turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT,
			ContentType: "",
			Content:     "Summary ready.",
			CreatedAt:   timestamppb.New(createdAt),
		},
	}}}
	client := &Client{sessions: fake}

	got, err := client.SearchMessages(context.Background(), "quorum", "", "", 10)
	if err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	want := []memory.Excerpt{
		{
			MessageID:   "msg-join",
			SessionID:   "session-1",
			Role:        "system",
			ContentType: backendegress.DelegationResultsContentType,
			Content:     "Research — completed\nFound quorum constraints.",
			CreatedAt:   createdAt,
		},
		{
			MessageID:   "msg-notice",
			SessionID:   "session-1",
			Role:        "system",
			ContentType: backendegress.DelegationNoticeContentType,
			Content:     "Research was stopped.",
			CreatedAt:   createdAt,
		},
		{
			MessageID:   "msg-assistant",
			SessionID:   "session-1",
			Role:        "assistant",
			ContentType: "",
			Content:     "Summary ready.",
			CreatedAt:   createdAt,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchMessages = %#v, want %#v", got, want)
	}
}

func TestSearchMessagesForwardsScopeExclusionAndAuth(t *testing.T) {
	fake := &fakeSessions{resp: &turingv1.SearchMessagesResponse{}}
	client := &Client{sessions: fake, token: "secret-token"}

	if _, err := client.SearchMessages(context.Background(), "flight", "session-a", "session-b", 7); err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	if fake.gotReq.GetQuery() != "flight" {
		t.Errorf("Query = %q, want %q", fake.gotReq.GetQuery(), "flight")
	}
	if fake.gotReq.GetSessionId() != "session-a" {
		t.Errorf("SessionId = %q, want session-a", fake.gotReq.GetSessionId())
	}
	if fake.gotReq.GetExcludeSessionId() != "session-b" {
		t.Errorf("ExcludeSessionId = %q, want session-b", fake.gotReq.GetExcludeSessionId())
	}
	if fake.gotReq.GetLimit() != 7 {
		t.Errorf("Limit = %d, want 7", fake.gotReq.GetLimit())
	}
	// The runtime asks for the legacy projection by saying nothing. The scored
	// hit format is opt-in, so the zero value has to stay the format recall
	// already knows how to read.
	if fake.gotReq.GetResponseFormat() !=
		turingv1.SearchMessagesResponseFormat_SEARCH_MESSAGES_RESPONSE_FORMAT_UNSPECIFIED {
		t.Errorf("ResponseFormat = %v, want unspecified", fake.gotReq.GetResponseFormat())
	}
	md, ok := metadata.FromOutgoingContext(fake.gotCtx)
	if !ok || len(md.Get("authorization")) != 1 || md.Get("authorization")[0] != "Bearer secret-token" {
		t.Errorf("authorization metadata = %v, want [Bearer secret-token]", md.Get("authorization"))
	}
}

// Tool and unspecified rows carry no role the model can be shown, and a nil
// timestamp must not panic on the way through.
func TestSearchMessagesDropsRolesItCannotRender(t *testing.T) {
	fake := &fakeSessions{resp: &turingv1.SearchMessagesResponse{Messages: []*turingv1.Message{
		{MessageId: "a", Role: turingv1.MessageRole_MESSAGE_ROLE_TOOL, Content: "tool output"},
		{MessageId: "b", Role: turingv1.MessageRole_MESSAGE_ROLE_UNSPECIFIED, Content: "mystery"},
		{MessageId: "c", Role: turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT, Content: "kept"},
	}}}
	client := &Client{sessions: fake}

	got, err := client.SearchMessages(context.Background(), "term", "", "", 10)
	if err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	if len(got) != 1 || got[0].MessageID != "c" || got[0].Role != "assistant" {
		t.Fatalf("got %+v, want only the assistant message", got)
	}
	// A missing timestamp must not panic. AsTime() on a nil Timestamp is the Unix
	// epoch, which is harmless here: rank() sorts it last and Render dates it
	// 1970-01-01. Recorded so a change in that degradation is a visible one.
	if !got[0].CreatedAt.Equal(time.Unix(0, 0).UTC()) {
		t.Errorf("CreatedAt = %v, want the Unix epoch for a message with no timestamp", got[0].CreatedAt)
	}
}

// Recall treats an error as "stop searching", so the error has to arrive rather
// than being flattened into an empty result set that looks like "nothing found".
func TestSearchMessagesReturnsTheRPCError(t *testing.T) {
	wantErr := errors.New("boom")
	client := &Client{sessions: &fakeSessions{err: wantErr}}

	got, err := client.SearchMessages(context.Background(), "term", "", "", 10)
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if got != nil {
		t.Errorf("got %+v, want nil excerpts on error", got)
	}
}

func TestFetchMessagesRequestsCausalHistoryBeforeCurrentUserMessage(t *testing.T) {
	sessions := &messageListClient{messages: []*turingv1.Message{
		{MessageId: "msg_system", Role: turingv1.MessageRole_MESSAGE_ROLE_SYSTEM, Content: "instructions"},
		{MessageId: "msg_older_user", Role: turingv1.MessageRole_MESSAGE_ROLE_USER, Content: "repeat me"},
		{MessageId: "msg_older_empty_assistant", Role: turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT, Content: ""},
	}}
	client := &Client{sessions: sessions}

	got, err := client.FetchMessages(
		context.Background(),
		"session_1",
		"msg_current_user",
	)
	if err != nil {
		t.Fatalf("FetchMessages returned error: %v", err)
	}
	// A role-system row that is not a join's results never reaches a model
	// (team protocol 1), so the stored "instructions" are omitted.
	want := []llm.ChatMessage{
		{MessageID: "msg_older_user", RawContentSHA256: "c38ef2d82dbabe4c9c496d72ddeb1e45bb305a33d85e93a7c6272bb75ae7faa9", Role: "user", Content: "repeat me"},
		{MessageID: "msg_older_empty_assistant", RawContentSHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", Role: "assistant", Content: ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FetchMessages = %#v, want %#v", got, want)
	}
	if got := sessions.lastRequest.GetBeforeMessageId(); got != "msg_current_user" {
		t.Fatalf("ListMessages before_message_id = %q, want current user ID", got)
	}
	if got := sessions.lastRequest.GetLimit(); got != 50 {
		t.Fatalf("ListMessages limit = %d, want 50", got)
	}
}

func TestFetchMessagesFiltersLegacyResponseAtAssignedAnchor(t *testing.T) {
	sessions := &messageListClient{messages: []*turingv1.Message{
		{MessageId: "msg_older_user", Role: turingv1.MessageRole_MESSAGE_ROLE_USER, Content: "older", Sequence: 1},
		{MessageId: "msg_older_assistant", Role: turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT, Content: "answer", Sequence: 2},
		{MessageId: "msg_assigned_user", Role: turingv1.MessageRole_MESSAGE_ROLE_USER, Content: "current", Sequence: 3},
		{MessageId: "msg_assigned_assistant", Role: turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT, Content: "", Sequence: 4},
		{MessageId: "msg_later_user", Role: turingv1.MessageRole_MESSAGE_ROLE_USER, Content: "later", Sequence: 5},
	}}
	client := &Client{sessions: sessions}

	got, err := client.FetchMessages(context.Background(), "session_1", "msg_assigned_user")
	if err != nil {
		t.Fatalf("FetchMessages returned error: %v", err)
	}
	want := []llm.ChatMessage{
		{MessageID: "msg_older_user", Sequence: 1, RawContentSHA256: "da925a30e31f7fdaa7044e3e5ba4ae17670de82d677b0e7adf5700428a137a36", Role: "user", Content: "older"},
		{MessageID: "msg_older_assistant", Sequence: 2, RawContentSHA256: "0db52f4076c082518412afd3dd3576e2cb0c63703fd7fed5e23ade60efef31d9", Role: "assistant", Content: "answer"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FetchMessages legacy response = %#v, want only pre-anchor history %#v", got, want)
	}
}

func TestFetchMessagesRetainsFiftyCausallyBoundEntries(t *testing.T) {
	messages := make([]*turingv1.Message, 0, 50)
	for i := 0; i < 50; i++ {
		messages = append(messages, &turingv1.Message{
			MessageId: fmt.Sprintf("msg_%02d", i),
			Role:      turingv1.MessageRole_MESSAGE_ROLE_USER,
			Content:   fmt.Sprintf("message %02d", i),
		})
	}
	sessions := &messageListClient{messages: messages}
	client := &Client{sessions: sessions}

	got, err := client.FetchMessages(context.Background(), "session_1", "msg_current")
	if err != nil {
		t.Fatalf("FetchMessages returned error: %v", err)
	}
	if len(got) != 50 {
		t.Fatalf("FetchMessages count = %d, want 50", len(got))
	}
	for i, message := range got {
		want := fmt.Sprintf("message %02d", i)
		if message.MessageID != fmt.Sprintf("msg_%02d", i) || message.Role != "user" || message.Content != want {
			t.Fatalf("FetchMessages[%d] = %#v, want user %q", i, message, want)
		}
	}
	if got := sessions.lastRequest.GetBeforeMessageId(); got != "msg_current" {
		t.Fatalf("ListMessages before_message_id = %q, want current user ID", got)
	}
	if got := sessions.lastRequest.GetLimit(); got != 50 {
		t.Fatalf("ListMessages limit = %d, want 50", got)
	}
}

func TestFetchMessagesKeepsMostRecentFiftyFromCausalResponse(t *testing.T) {
	messages := make([]*turingv1.Message, 0, 51)
	for i := 0; i < 51; i++ {
		messages = append(messages, &turingv1.Message{
			MessageId: fmt.Sprintf("msg_%02d", i),
			Role:      turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT,
			Content:   fmt.Sprintf("message %02d", i),
		})
	}
	sessions := &messageListClient{messages: messages}
	client := &Client{sessions: sessions}

	got, err := client.FetchMessages(context.Background(), "session_1", "msg_current")
	if err != nil {
		t.Fatalf("FetchMessages returned error: %v", err)
	}
	if len(got) != 50 {
		t.Fatalf("FetchMessages count = %d, want 50", len(got))
	}
	for i, message := range got {
		want := fmt.Sprintf("message %02d", i+1)
		if message.MessageID != fmt.Sprintf("msg_%02d", i+1) || message.Role != "assistant" || message.Content != want {
			t.Fatalf("FetchMessages[%d] = %#v, want assistant %q", i, message, want)
		}
	}
	if got := sessions.lastRequest.GetBeforeMessageId(); got != "msg_current" {
		t.Fatalf("ListMessages before_message_id = %q, want current user ID", got)
	}
	if got := sessions.lastRequest.GetLimit(); got != 50 {
		t.Fatalf("ListMessages limit = %d, want 50", got)
	}
}

func TestWaitForApprovalTokenMarksDeniedAndExpiredRunsTerminal(t *testing.T) {
	tests := []struct {
		name    string
		status  turingv1.ApprovalStatus
		message string
	}{
		{name: "denied", status: turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED, message: "approval denied"},
		{name: "expired", status: turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED, message: "approval expired"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := &Client{approvals: &approvalStateClient{status: test.status}}

			_, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, time.Second)

			if err == nil || err.Error() != test.message {
				t.Fatalf("WaitForApprovalToken error = %v, want %q", err, test.message)
			}
			var terminal interface{ RunTerminal() bool }
			if !errors.As(err, &terminal) || !terminal.RunTerminal() {
				t.Fatalf("WaitForApprovalToken error = %T %v, want terminal-run error", err, err)
			}
		})
	}
}

func TestWaitForApprovalTokenDoesNotAssumeConsumedApprovalIsTerminal(t *testing.T) {
	client := &Client{approvals: &approvalStateClient{
		status: turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED,
	}}

	_, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, time.Second)

	if err == nil || err.Error() != "approval already consumed" {
		t.Fatalf("WaitForApprovalToken error = %v, want consumed error", err)
	}
	var terminal interface{ RunTerminal() bool }
	if errors.As(err, &terminal) && terminal.RunTerminal() {
		t.Fatalf("consumed approval error = %T %v, must not be terminal-run error", err, err)
	}
}

func TestWaitForApprovalTokenReturnsLazyExpiryBeforeWaitTimeout(t *testing.T) {
	clientState := &approvalStateClient{statuses: []turingv1.ApprovalStatus{
		turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING,
		turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED,
	}}
	client := &Client{approvals: clientState}

	_, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, time.Hour)

	if err == nil || err.Error() != "approval expired" {
		t.Fatalf("WaitForApprovalToken error = %v, want approval expired", err)
	}
	var terminal interface{ RunTerminal() bool }
	if !errors.As(err, &terminal) || !terminal.RunTerminal() {
		t.Fatalf("WaitForApprovalToken error = %T %v, want terminal-run error", err, err)
	}
	if got := clientState.callCount(); got != 2 {
		t.Fatalf("GetApprovalForRuntime calls = %d, want pending then expired", got)
	}
}

func TestApprovalWaitConfigurationObservesLazyExpiryBeforeDeadline(t *testing.T) {
	cfg, err := config.LoadFromEnv(func(name string) string {
		return map[string]string{
			"TURING_RUNTIME_TOKEN":         "internal",
			"TURING_TOOL_TIMEOUT_MS":       "1000",
			"TURING_APPROVAL_TIMEOUT_MS":   "1000",
			"TURING_TOOL_TOTAL_TIMEOUT_MS": "12000",
		}[name]
	})
	if err != nil {
		t.Fatal(err)
	}
	clientState := &approvalStateClient{
		minimumWait: 6 * time.Second,
		statuses: []turingv1.ApprovalStatus{
			turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING,
			turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED,
		},
	}
	client := &Client{approvals: clientState}

	_, err = client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, cfg.ApprovalTimeout)

	if err == nil || err.Error() != "approval expired" {
		t.Fatalf("WaitForApprovalToken error = %v, want terminal approval expiry", err)
	}
	var terminal interface{ RunTerminal() bool }
	if !errors.As(err, &terminal) || !terminal.RunTerminal() {
		t.Fatalf("WaitForApprovalToken error = %T %v, want terminal-run error", err, err)
	}
	if got := clientState.callCount(); got != 2 {
		t.Fatalf("GetApprovalForRuntime calls = %d, want pending then expired", got)
	}
}

func TestWaitForApprovalTokenDefaultTimeoutIncludesExpiryMargin(t *testing.T) {
	clientState := &approvalStateClient{
		minimumWait: 70 * time.Second,
		statuses: []turingv1.ApprovalStatus{
			turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING,
			turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED,
		},
	}
	client := &Client{approvals: clientState}

	_, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, 0)

	if err == nil || err.Error() != "approval expired" {
		t.Fatalf("WaitForApprovalToken error = %v, want terminal approval expiry", err)
	}
	var terminal interface{ RunTerminal() bool }
	if !errors.As(err, &terminal) || !terminal.RunTerminal() {
		t.Fatalf("WaitForApprovalToken error = %T %v, want terminal-run error", err, err)
	}
}

func TestWaitForApprovalTokenContextDeadlineIsNotTerminalDenial(t *testing.T) {
	client := &Client{approvals: &approvalStateClient{status: turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING}}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	_, err := client.WaitForApprovalToken(ctx, "approval_1", time.Hour, time.Hour)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitForApprovalToken error = %v, want deadline exceeded", err)
	}
	var terminal interface{ RunTerminal() bool }
	if errors.As(err, &terminal) && terminal.RunTerminal() {
		t.Fatalf("WaitForApprovalToken error = %T %v, must not be terminal denial", err, err)
	}
}

func TestWaitForApprovalTokenRetriesIntermittentTransientGRPCErrors(t *testing.T) {
	for _, code := range []codes.Code{
		codes.Unavailable,
		codes.DeadlineExceeded,
		codes.ResourceExhausted,
		codes.Aborted,
	} {
		t.Run(code.String(), func(t *testing.T) {
			clientState := &approvalStateClient{
				status:        turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED,
				approvalToken: "approval-token",
				rpcErrors:     []error{status.Error(code, "transient")},
			}
			client := &Client{approvals: clientState}

			token, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, time.Second)

			if err != nil {
				t.Fatalf("WaitForApprovalToken returned error: %v", err)
			}
			if token != "approval-token" {
				t.Fatalf("WaitForApprovalToken token = %q, want approval-token", token)
			}
			if got := clientState.callCount(); got != 2 {
				t.Fatalf("GetApprovalForRuntime calls = %d, want transient failure then success", got)
			}
		})
	}
}

func TestWaitForApprovalTokenReturnsPermanentGRPCErrorImmediately(t *testing.T) {
	permanent := status.Error(codes.PermissionDenied, "permanent")
	clientState := &approvalStateClient{
		status:        turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED,
		approvalToken: "must-not-be-returned",
		rpcErrors:     []error{permanent},
	}
	client := &Client{approvals: clientState}

	_, err := client.WaitForApprovalToken(context.Background(), "approval_1", time.Millisecond, time.Second)

	if !errors.Is(err, permanent) {
		t.Fatalf("WaitForApprovalToken error = %v, want permanent error", err)
	}
	if got := clientState.callCount(); got != 1 {
		t.Fatalf("GetApprovalForRuntime calls = %d, want one", got)
	}
}

type messageListClient struct {
	turingv1.SessionServiceClient
	messages    []*turingv1.Message
	lastRequest *turingv1.ListMessagesRequest
}

func (c *messageListClient) ListMessages(
	_ context.Context,
	request *turingv1.ListMessagesRequest,
	_ ...grpc.CallOption,
) (*turingv1.ListMessagesResponse, error) {
	c.lastRequest = request
	return &turingv1.ListMessagesResponse{Messages: c.messages}, nil
}

type approvalStateClient struct {
	turingv1.ApprovalServiceClient
	mu            sync.Mutex
	status        turingv1.ApprovalStatus
	statuses      []turingv1.ApprovalStatus
	calls         int
	minimumWait   time.Duration
	approvalToken string
	rpcErrors     []error
}

func (c *approvalStateClient) GetApprovalForRuntime(
	ctx context.Context,
	_ *turingv1.GetApprovalForRuntimeRequest,
	_ ...grpc.CallOption,
) (*turingv1.RuntimeApprovalState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.minimumWait > 0 {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) < c.minimumWait {
			return nil, errors.New("approval wait deadline does not include expiry margin")
		}
	}
	c.calls++
	if len(c.rpcErrors) > 0 {
		err := c.rpcErrors[0]
		c.rpcErrors = c.rpcErrors[1:]
		return nil, err
	}
	status := c.status
	if len(c.statuses) > 0 {
		status = c.statuses[0]
		c.statuses = c.statuses[1:]
	}
	return &turingv1.RuntimeApprovalState{Status: status, ApprovalToken: c.approvalToken}, nil
}

func (c *approvalStateClient) callCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

func (*approvalStateClient) ApproveApproval(
	context.Context,
	*turingv1.ApproveApprovalRequest,
	...grpc.CallOption,
) (*turingv1.ApprovalResponse, error) {
	panic("unexpected call")
}

func (*approvalStateClient) DenyApproval(
	context.Context,
	*turingv1.DenyApprovalRequest,
	...grpc.CallOption,
) (*turingv1.ApprovalResponse, error) {
	panic("unexpected call")
}

func (*approvalStateClient) ConsumeApproval(
	context.Context,
	*turingv1.ConsumeApprovalRequest,
	...grpc.CallOption,
) (*turingv1.ApprovalResponse, error) {
	panic("unexpected call")
}

// The runtime never finalizes sandbox artifacts or checks session capabilities;
// mcp-files does both, over its own internal channel. A call arriving here
// would mean the runtime had grown a responsibility it must not have.
func (*approvalStateClient) FinalizeSandboxArtifact(
	context.Context,
	*turingv1.FinalizeSandboxArtifactRequest,
	...grpc.CallOption,
) (*turingv1.FinalizeSandboxArtifactResponse, error) {
	panic("unexpected call")
}

func (*approvalStateClient) CheckSessionCapability(
	context.Context,
	*turingv1.CheckSessionCapabilityRequest,
	...grpc.CallOption,
) (*turingv1.SessionCapabilityState, error) {
	panic("unexpected call")
}
