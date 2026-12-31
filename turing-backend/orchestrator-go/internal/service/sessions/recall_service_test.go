package sessions

import (
	"context"
	"errors"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type stubEmbedder struct {
	model   string
	vectors map[string][]float32
	err     error
}

func (s *stubEmbedder) Model() string { return s.model }

func (s *stubEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		if vec, ok := s.vectors[text]; ok {
			out[i] = vec
			continue
		}
		out[i] = []float32{0, 0, 1}
	}
	return out, nil
}

func TestSessionServiceRecallMessagesValidationAndExecution(t *testing.T) {
	h := newSessionHarness(t)
	ctx := context.Background()
	client := turingv1.NewSessionServiceClient(h.conn)

	s1, err := client.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Earlier"})
	if err != nil {
		t.Fatal(err)
	}
	s2, err := client.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Current"})
	if err != nil {
		t.Fatal(err)
	}

	t1 := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 2, 2, 10, 0, 0, 0, time.UTC)
	for _, row := range []struct {
		id, sessionID, role, contentType, content string
		seq                                       int
		at                                        time.Time
	}{
		{"m1", s1.SessionId, "user", "text", "My bicycle is stored in the cellar.", 1, t1},
		{"m2", s1.SessionId, "system", backendegress.DelegationResultsContentType, "Research: 東京都の研究室は青色です", 2, t2},
		{"m3", s2.SessionId, "user", "text", "研究室の確認メモ", 1, t2},
	} {
		if _, err := h.database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, row.id, row.sessionID, row.role, row.content, row.contentType, row.seq, repository.FormatTimestamp(row.at)); err != nil {
			t.Fatal(err)
		}
	}

	// Reject invalid match_mode, empty query, bad session ID, conflicting scopes, and limit > 100.
	for name, req := range map[string]*turingv1.RecallMessagesRequest{
		"empty":          {},
		"bad match_mode": {Terms: []string{"test"}, MatchMode: turingv1.RecallMatchMode(99)},
		"bad limit":      {Terms: []string{"test"}, Limit: 101},
		"bad session id": {Terms: []string{"test"}, IncludeSessionId: "bad\nsession"},
		"scope conflict": {Terms: []string{"test"}, CurrentSessionId: s2.SessionId, IncludeSessionId: s1.SessionId},
		"bad time range": {Terms: []string{"test"}, CreatedAfter: timestamppb.New(t2), CreatedBefore: timestamppb.New(t1)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := client.RecallMessages(ctx, req); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("%s: err = %v, want InvalidArgument", name, err)
			}
		})
	}

	// Dual-scope CJK recall finds attributed delegation_results in s1 ahead of s2 in one RPC.
	resp, err := client.RecallMessages(ctx, &turingv1.RecallMessagesRequest{
		Terms:            []string{"研究室"},
		MatchMode:        turingv1.RecallMatchMode_RECALL_MATCH_MODE_TERMS,
		CurrentSessionId: s2.SessionId,
		Limit:            10,
	})
	if err != nil {
		t.Fatalf("RecallMessages(CJK dual): %v", err)
	}
	if len(resp.GetHits()) != 2 || resp.Hits[0].GetMessage().GetMessageId() != "m2" || resp.Hits[1].GetMessage().GetMessageId() != "m3" {
		t.Fatalf("CJK dual hits = %+v, want [m2, m3]", resp.GetHits())
	}
	if resp.Hits[0].GetMessage().GetContentType() != backendegress.DelegationResultsContentType {
		t.Fatalf("hit[0] content_type = %q, want %q", resp.Hits[0].GetMessage().GetContentType(), backendegress.DelegationResultsContentType)
	}

	// Optional semantic embedder recovers paraphrase; failing embedder falls back cleanly.
	embedder := &stubEmbedder{
		model: "local-stub",
		vectors: map[string][]float32{
			"My bicycle is stored in the cellar.":   {1, 0, 0},
			"Where did I park my bike underground?": {0.98, 0.2, 0},
		},
	}
	if _, err := h.repo.SyncPendingEmbeddings(ctx, embedder, 10); err != nil {
		t.Fatal(err)
	}
	h.service.SetEmbedder(embedder)
	semResp, err := client.RecallMessages(ctx, &turingv1.RecallMessagesRequest{
		Terms:         []string{"park", "bike", "underground"},
		SemanticQuery: "Where did I park my bike underground?",
		Limit:         10,
	})
	if err != nil || len(semResp.GetHits()) != 1 || semResp.Hits[0].GetMessage().GetMessageId() != "m1" {
		t.Fatalf("semantic RecallMessages = %+v, err=%v; want m1", semResp.GetHits(), err)
	}

	h.service.SetEmbedder(&stubEmbedder{model: "local-stub", err: errors.New("offline")})
	fallbackResp, err := client.RecallMessages(ctx, &turingv1.RecallMessagesRequest{
		Terms:         []string{"研究室"},
		SemanticQuery: "研究室",
		Limit:         10,
	})
	if err != nil || len(fallbackResp.GetHits()) != 2 {
		t.Fatalf("fallback RecallMessages = %+v, err=%v; want 2 lexical CJK hits", fallbackResp.GetHits(), err)
	}
}
