package chat

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestWatchThreadSessionEnforcesLocalNoToolsThroughChatService(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	// Enable a skill and connect a live GitHub integration so an ordinary chat
	// turn would carry skills and require remote egress disclosure.
	writeChatSkill(t, h, "writing/tone", "Tone Guide", "Brief prose", nil, "Be brief.")
	if _, err := h.repo.SetSkillEnabled(ctx, "writing/tone", true); err != nil {
		t.Fatal(err)
	}
	cipher := []byte("sealed-gh-cred-chat-test")
	conn, err := h.repo.CreateConnection(ctx, repository.NewConnection{
		ConnectionID:         "conn_gh_chat_test",
		Provider:             "github",
		DisplayName:          "GitHub",
		AccountLabel:         "owner",
		CredentialCiphertext: cipher,
		CredentialHint:       "••••••••1234",
		GrantedScopes:        []string{"issues:read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	watch, err := h.repo.CreateWatch(ctx, repository.CreateWatchInput{
		Name:         "Chat Confinement Watch",
		ConnectionID: conn.ConnectionID,
		Repositories: []repository.WatchRepository{{RepoID: 4001, DisplayName: "octo/confined"}},
		EventKinds:   []string{repository.WatchEventKindIssue},
		ActorScope:   repository.WatchActorScopeListed,
		ListedActors: []repository.WatchActor{{UserID: 7, Login: "alice"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	watch, err = h.repo.SetWatchEnabled(ctx, watch.WatchID, true)
	if err != nil {
		t.Fatal(err)
	}
	enabledAt, _ := time.Parse(time.RFC3339Nano, watch.EnabledAt)
	created := enabledAt.Add(time.Second)
	if _, err := h.repo.CommitWatchPollPage(ctx, repository.WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 4001, RepoDisplayName: "octo/confined", Stream: repository.WatchStreamIssues,
		PollStart: created.Add(time.Second), PageReadAt: created.Add(time.Second),
		Items: []repository.WatchPolledItem{{
			RepoID: 4001, IssueNumber: 3, EventKind: repository.WatchEventKindIssue,
			AuthorID: 7, AuthorLogin: "alice",
			RawBodySHA256: repository.HashGitHubCommentBody("hello"), RedactedBody: "hello",
			RedactedBodySHA256: repository.HashWatchExcerpt("hello"),
			SourceCreatedAt:    repository.FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: repository.FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	props, err := h.repo.ListWatchProposals(ctx, watch.WatchID)
	if err != nil || len(props) != 1 {
		t.Fatalf("proposals = %+v err=%v", props, err)
	}
	accepted, err := h.repo.AcceptWatchProposal(ctx, repository.AcceptWatchProposalInput{
		ThreadID: props[0].ThreadID, ExcerptRevision: props[0].ExcerptRevision,
		RunDefaults: repository.AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "llama3.2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	threadSessionID := accepted.SessionID

	caps := defaultChatWorkerCapabilities(false)
	caps.TeamProtocolVersion = 1
	caps.Tools = append(caps.Tools, &turingv1.DiscoveredTool{
		ServerName: "github", ToolName: "github.list_issues", Schema: &structpb.Struct{},
	})
	worker := connectChatTestWorker(t, h, caps)
	defer func() { _ = worker.CloseSend() }()

	// 1. Remote model PrepareRemoteEgress on attached watch thread MUST be refused FailedPrecondition!
	_, err = h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: threadSessionID, Content: "try remote", ContentType: "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:         "gpt-4o-mini", IdempotencyKey: "watch_remote_refuse",
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("PrepareRemoteEgress remote on watch thread = %v, want FailedPrecondition", err)
	}

	// 2. Local PrepareRemoteEgress on attached watch thread returns NO disclosure (no live remote tools!).
	prepLocal, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: threadSessionID, Content: "owner local reply", ContentType: "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "llama3.2", IdempotencyKey: "watch_local_reply",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress local on watch thread: %v", err)
	}
	if prepLocal.GetDisclosure() != nil {
		t.Fatalf("expected nil disclosure on attached watch thread local reply, got %+v", prepLocal.GetDisclosure())
	}

	// 3. Direct local SendMessage succeeds and persists enforceSelectedTools=true with EMPTY tools & skills!
	stream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: threadSessionID, Content: "owner local reply", ContentType: "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "llama3.2", IdempotencyKey: "watch_local_reply_send",
	})
	if err != nil {
		t.Fatalf("SendMessage on watch thread: %v", err)
	}
	firstEv, err := stream.Recv()
	if err != nil {
		t.Fatalf("SendMessage Recv: %v", err)
	}
	replyRunID := firstEv.GetRunId()
	if replyRunID == "" {
		t.Fatalf("missing runId on SendMessage event: %+v", firstEv)
	}
	var payloadJSON string
	if err := h.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, replyRunID).Scan(&payloadJSON); err != nil {
		t.Fatalf("read reply job payload: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["enforceSelectedTools"] != true {
		t.Fatalf("owner reply enforceSelectedTools = %v, want true", payload["enforceSelectedTools"])
	}
	if sel, _ := payload["selectedTools"].([]any); len(sel) != 0 {
		t.Fatalf("owner reply in attached watch thread leaked tools: %v", sel)
	}
	if sk, _ := payload["skills"].([]any); len(sk) != 0 {
		t.Fatalf("owner reply in attached watch thread leaked skills: %v", sk)
	}
	if payload["skipAutomaticRecall"] != true {
		t.Fatalf("owner reply skipAutomaticRecall = %v, want true", payload["skipAutomaticRecall"])
	}
}
