package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/metadata"
)

func TestAppWiresLocalEmbeddingsAndMaintenanceSyncDuty(t *testing.T) {
	ticks := make(chan time.Time, 4)
	origTicks := maintenanceTicks
	maintenanceTicks = func(time.Duration) (<-chan time.Time, func()) {
		return ticks, func() {}
	}
	t.Cleanup(func() { maintenanceTicks = origTicks })

	syncedSignal := make(chan struct{}, 8)
	embedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		vecs := make([][]float32, len(req.Input))
		for i, text := range req.Input {
			lower := strings.ToLower(text)
			if strings.Contains(lower, "bicycle") || strings.Contains(lower, "bike") ||
				strings.Contains(lower, "cellar") || strings.Contains(lower, "underground") {
				vecs[i] = []float32{0.95, 0.30, 0}
			} else {
				vecs[i] = []float32{0, 0, 1}
			}
		}
		select {
		case syncedSignal <- struct{}{}:
		default:
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vecs})
	}))
	defer embedServer.Close()

	application, err := New(config.Config{
		ClientAPIKey:             "client",
		RuntimeToken:             "internal",
		ApprovalConsumerToken:    "internal-approval-consumer",
		ApprovalJWTSecret:        "approval-secret",
		DatabasePath:             t.TempDir() + "/turing.db",
		LocalModel:               "qwen2.5:7b",
		OpenAIModel:              "gpt-4o-mini",
		LocalEmbeddingsEnabled:   true,
		LocalEmbeddingsEngine:    "ollama",
		LocalEmbeddingsURL:       embedServer.URL,
		LocalEmbeddingsModel:     "nomic-embed-text",
		LocalEmbeddingsTimeoutMS: 2000,
	})
	if err != nil {
		t.Fatalf("app.New with local embeddings: %v", err)
	}
	t.Cleanup(application.Stop)

	ctx := context.Background()
	sess, err := application.Repository.CreateSession(ctx, "Semantic")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Repository.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "My bicycle is stored in the cellar.",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	}); err != nil {
		t.Fatal(err)
	}

	// Trigger one maintenance tick to exercise the registered sync duty.
	ticks <- time.Now()
	select {
	case <-syncedSignal:
	case <-time.After(3 * time.Second):
		t.Fatal("maintenance sync duty did not call local embedding server")
	}

	// Wait briefly for the SQLite commit after HTTP response, then prove
	// SessionService.RecallMessages uses the wired local embedder.
	conn := newBufconnClient(t, application.InternalServer)
	runtimeCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer internal"))
	sessionClient := turingv1.NewSessionServiceClient(conn)

	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := sessionClient.RecallMessages(runtimeCtx, &turingv1.RecallMessagesRequest{
			Terms:         []string{"park", "bike", "underground"},
			SemanticQuery: "Where did I park my bike underground?",
			Limit:         5,
		})
		if err != nil {
			t.Fatalf("RecallMessages: %v", err)
		}
		if len(resp.GetHits()) == 1 && strings.Contains(resp.Hits[0].GetMessage().GetContent(), "bicycle") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("hybrid RecallMessages via app.New wiring did not return semantic hit: %+v", resp.GetHits())
		}
		time.Sleep(25 * time.Millisecond)
	}
}
