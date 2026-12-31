package chat

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestPrepareRemoteEgressDisclosesDeferredMCPPollingWhenEnabled(t *testing.T) {
	h := newHarness(t)
	h.service.SetTeamRoster(&fakeTeam{
		continuation: repository.TeamContinuation{Tools: []string{"system/system.time"}, ResultMaxBytes: 4096},
	})
	h.service.SetDeferredMCPResultsEnabled(true)

	caps := remoteMCPWorkerCapabilities(t, h, int32(repository.RunEgressDecisionVersion))
	caps.TeamProtocolVersion = 1
	connectChatTestWorker(t, h, caps)

	session, err := h.repo.CreateSession(context.Background(), "Deferred disclosure")
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := h.service.PrepareRemoteEgress(context.Background(), localModelRemoteToolPrepare(session.SessionID, "deferred-disclosure-1"))
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disclosure := prepared.GetDisclosure()
	if disclosure == nil || !disclosure.GetRemoteMcpDeferredPolling() {
		t.Fatalf("disclosure = %+v, want RemoteMcpDeferredPolling=true", disclosure)
	}

	ctx, cancel := context.WithCancel(context.Background())
	stream := &cancellingChatStream{ctx: ctx, cancel: cancel}
	_ = h.service.SendMessage(&turingv1.SendMessageRequest{
		SessionId:      session.SessionID,
		Content:        "look it up",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "deferred-disclosure-1",
		RequestedTools: []string{"vendor/vendor.lookup"},
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disclosure.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disclosure.GetDataCategories(),
		},
	}, stream)

	runs, _, err := h.repo.ReplayEvents(context.Background(), session.SessionID, 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	var runID string
	for _, ev := range runs {
		if ev.Type == "agent.run.queued" && ev.RunID.Valid {
			runID = ev.RunID.String
			break
		}
	}
	if runID == "" {
		t.Fatal("expected agent.run.queued event with runID")
	}

	allowed, err := h.repo.RunAllowsDeferredRemoteMCP(context.Background(), runID, "vendor", "https://vendor.example/mcp", "vendor.lookup")
	if err != nil || !allowed {
		t.Fatalf("RunAllowsDeferredRemoteMCP = (%v, %v), want (true, nil)", allowed, err)
	}
}
