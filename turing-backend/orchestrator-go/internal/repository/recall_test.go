package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
)

func openRecallTestRepo(t *testing.T) *Repository {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return New(database)
}

type fixtureEmbedder struct {
	model   string
	vectors map[string][]float32
	err     error
	calls   int
}

func (f *fixtureEmbedder) Model() string { return f.model }

func (f *fixtureEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		if vec, ok := f.vectors[text]; ok {
			out[i] = vec
			continue
		}
		// Default orthogonal unit vector for unmapped texts so unrelated items
		// have zero cosine similarity with domain vectors.
		out[i] = []float32{0, 0, 0, 1}
	}
	return out, nil
}

func seedRecallMessage(t *testing.T, repo *Repository, id, sessionID, role, contentType, content string, seq int, at time.Time) {
	t.Helper()
	if _, err := repo.db.ExecContext(context.Background(), `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, sessionID, role, content, contentType, seq, FormatTimestamp(at)); err != nil {
		t.Fatalf("seed message %s: %v", id, err)
	}
}

func TestRecallMessagesStructuredRankingFiltersTimeBoundsAndOperatorSafety(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)

	s1, err := repo.CreateSession(ctx, "Earlier")
	if err != nil {
		t.Fatal(err)
	}
	s2, err := repo.CreateSession(ctx, "Current")
	if err != nil {
		t.Fatal(err)
	}
	sDel, err := repo.CreateSession(ctx, "Withdrawing")
	if err != nil {
		t.Fatal(err)
	}

	t1 := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

	seedRecallMessage(t, repo, "m_old", s1.SessionID, "user", "text", "nebula cluster port 4100", 1, t1)
	seedRecallMessage(t, repo, "m_new", s1.SessionID, "assistant", "text", "nebula cluster port 5200", 2, t2)
	seedRecallMessage(t, repo, "m_deleg", s1.SessionID, "system", backendegress.DelegationResultsContentType, "Research: nebula findings confirmed", 3, t3)
	seedRecallMessage(t, repo, "m_notice", s1.SessionID, "system", backendegress.DelegationNoticeContentType, "nebula stopped notice", 4, t3)
	seedRecallMessage(t, repo, "m_tool", s1.SessionID, "tool", "text", "nebula tool output", 5, t3)
	seedRecallMessage(t, repo, "m_op", s1.SessionID, "user", "text", "literal label violet OR lantern OP901", 6, t2)
	seedRecallMessage(t, repo, "m_curr", s2.SessionID, "user", "text", "nebula cluster current note", 1, t3)
	seedRecallMessage(t, repo, "m_del", sDel.SessionID, "user", "text", "nebula secret deleted", 1, t3)

	if _, err := repo.BeginSessionDeletion(ctx, sDel.SessionID); err != nil {
		t.Fatal(err)
	}

	// Dual-scope TERMS recall: earlier hits precede current hits; default filter
	// includes user/assistant text + attributed delegation_results, excludes
	// delegation_notice, tool, and withdrawing sessions.
	hits, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:            []string{"nebula", "cluster"},
		MatchMode:        RecallMatchModeTerms,
		CurrentSessionID: s2.SessionID,
		Limit:            10,
	})
	if err != nil {
		t.Fatalf("RecallMessages(dual): %v", err)
	}
	wantIDs := []string{"m_new", "m_old", "m_deleg", "m_curr"}
	if len(hits) != len(wantIDs) {
		t.Fatalf("dual hits = %+v, want %v", hits, wantIDs)
	}
	for i, want := range wantIDs {
		if hits[i].Message.MessageID != want {
			t.Fatalf("hit[%d] = %s, want %s", i, hits[i].Message.MessageID, want)
		}
		if hits[i].Snippet == "" || len(hits[i].Snippet) > searchSnippetMaxBytes || utf8.RuneCountInString(hits[i].Snippet) > searchSnippetMaxRunes {
			t.Fatalf("hit[%d] invalid snippet: %q", i, hits[i].Snippet)
		}
	}
	if hits[0].MatchedTerms != 2 || hits[2].MatchedTerms != 1 {
		t.Fatalf("matched_terms = [%d, %d], want [2, 1]", hits[0].MatchedTerms, hits[2].MatchedTerms)
	}

	// Explicit role/content_type filter for delegation_results only.
	delegOnly, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:        []string{"nebula"},
		Roles:        []string{"system"},
		ContentTypes: []string{backendegress.DelegationResultsContentType},
	})
	if err != nil || len(delegOnly) != 1 || delegOnly[0].Message.MessageID != "m_deleg" {
		t.Fatalf("delegation_results filter = %+v, err=%v", delegOnly, err)
	}

	// Time bounds: inclusive CreatedAfter, exclusive CreatedBefore.
	bounded, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"nebula"},
		CreatedAfter:  &t2,
		CreatedBefore: &t3,
	})
	if err != nil || len(bounded) != 1 || bounded[0].Message.MessageID != "m_new" {
		t.Fatalf("time-bounded recall = %+v, err=%v; want only m_new", bounded, err)
	}

	// PHRASE mode + FTS5 operator injection resistance.
	phraseHits, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:     []string{"violet OR lantern"},
		MatchMode: RecallMatchModePhrase,
	})
	if err != nil || len(phraseHits) != 1 || phraseHits[0].Message.MessageID != "m_op" {
		t.Fatalf("phrase operator safety = %+v, err=%v; want only m_op", phraseHits, err)
	}

	// Malicious FTS5 operator inputs never error or inject syntax.
	for _, hostile := range []string{
		`nebula OR NOT cluster`,
		`content:nebula*`,
		`NEAR(nebula cluster, 5)`,
		`"unterminated quote`,
		`(((nebula)))`,
		`^nebula + cluster`,
	} {
		if _, err := repo.RecallMessages(ctx, RecallMessagesInput{
			Terms:     []string{hostile},
			MatchMode: RecallMatchModeTerms,
		}); err != nil {
			t.Fatalf("hostile query %q failed: %v", hostile, err)
		}
	}

	// Validation errors fail closed.
	if _, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:            []string{"nebula"},
		CurrentSessionID: s2.SessionID,
		IncludeSessionID: s1.SessionID,
	}); !errors.Is(err, ErrInvalidRecallRequest) {
		t.Fatalf("conflicting scope err = %v, want ErrInvalidRecallRequest", err)
	}
	if _, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"nebula"},
		CreatedAfter:  &t3,
		CreatedBefore: &t1,
	}); !errors.Is(err, ErrInvalidRecallRequest) {
		t.Fatalf("inverted time range err = %v, want ErrInvalidRecallRequest", err)
	}
}

func TestCJKLexicalRecallAcrossSearchMessagesRecallMessagesAndMemoryNotes(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)

	s1, err := repo.CreateSession(ctx, "CJK")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	seedRecallMessage(t, repo, "m_ja_long", s1.SessionID, "user", "text", "東京都の研究室は青色です", 1, at)
	seedRecallMessage(t, repo, "m_ja_short", s1.SessionID, "user", "text", "東京", 2, at.Add(time.Hour))
	seedRecallMessage(t, repo, "m_zh", s1.SessionID, "user", "text", "北京市海淀区数据库集群配置在北楼", 3, at.Add(2*time.Hour))
	seedRecallMessage(t, repo, "m_ko", s1.SessionID, "user", "text", "서울특별시 서버 배포 일정은 금요일입니다", 4, at.Add(3*time.Hour))
	seedRecallMessage(t, repo, "m_mixed", s1.SessionID, "user", "text", "北京市部署工单 CN402 已完成", 5, at.Add(4*time.Hour))
	seedRecallMessage(t, repo, "m_mixed_decoy", s1.SessionID, "user", "text", "北京市部署工单 CN4020 已完成", 6, at.Add(5*time.Hour))

	// SearchMessages & SearchMessageHits agree identically across Japanese, Chinese, Korean, and mixed exact-ID.
	for _, tc := range []struct {
		query   string
		wantIDs []string
	}{
		{"研究室", []string{"m_ja_long"}},
		{"東京", []string{"m_ja_short", "m_ja_long"}},
		{"数据库", []string{"m_zh"}},
		{"集群", []string{"m_zh"}},
		{"배포", []string{"m_ko"}},
		{"특별시", []string{"m_ko"}},
		{"部署工单 CN402", []string{"m_mixed"}}, // exact ID CN402 must not match CN4020
		{"CN402", []string{"m_mixed"}},      // pure ASCII exact ID still preserved
	} {
		msgs, err := repo.SearchMessages(ctx, "", "", tc.query, 10)
		if err != nil {
			t.Fatalf("SearchMessages(%q): %v", tc.query, err)
		}
		hits, err := repo.SearchMessageHits(ctx, "", "", tc.query, 10)
		if err != nil {
			t.Fatalf("SearchMessageHits(%q): %v", tc.query, err)
		}
		if len(msgs) != len(tc.wantIDs) || len(hits) != len(tc.wantIDs) {
			t.Fatalf("query %q: legacy=%d hits=%d, want %v", tc.query, len(msgs), len(hits), tc.wantIDs)
		}
		for i, want := range tc.wantIDs {
			if msgs[i].MessageID != want || hits[i].Message.MessageID != want {
				t.Fatalf("query %q [%d]: legacy=%s hit=%s want=%s", tc.query, i, msgs[i].MessageID, hits[i].Message.MessageID, want)
			}
			if hits[i].Snippet == "" || strings.ContainsAny(hits[i].Snippet, "\r\n") {
				t.Fatalf("query %q [%d] invalid snippet: %q", tc.query, i, hits[i].Snippet)
			}
		}
	}

	// Natural-language Chinese question with partial overlap recalls m_zh via RecallMessages TERMS mode.
	zhHits, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:     []string{"数据库集群配置在哪里"},
		MatchMode: RecallMatchModeTerms,
	})
	if err != nil || len(zhHits) == 0 || zhHits[0].Message.MessageID != "m_zh" {
		t.Fatalf("Chinese natural-language recall = %+v, err=%v; want m_zh first", zhHits, err)
	}

	// Accepted CJK memory beliefs also recall via SearchMemoryNotesScoped while respecting sensitivity.
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES
			('note_zh_local', 'beliefs/zh-local.md', '北京市数据库集群使用端口5432', 'h1', 'managed', 'local_only', '2026-02-01T00:00:00Z', '2026-02-01T00:00:00Z'),
			('note_zh_remote', 'beliefs/zh-remote.md', '北京市数据库集群文档在北楼', 'h2', 'managed', 'remote_ok', '2026-02-01T00:00:00Z', '2026-02-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	localNotes, err := repo.SearchMemoryNotes(ctx, "数据库", 10)
	if err != nil || len(localNotes) != 2 {
		t.Fatalf("local CJK belief search = %+v, err=%v; want 2", localNotes, err)
	}
	remoteNotes, err := repo.SearchMemoryNotesScoped(ctx, "数据库", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel,
		Destination:     "https://api.example.test",
	})
	if err != nil || len(remoteNotes) != 1 || remoteNotes[0].Note.NoteID != "note_zh_remote" {
		t.Fatalf("remote-scoped CJK belief search = %+v, err=%v; want only note_zh_remote", remoteNotes, err)
	}
}

func TestHybridSemanticRecallFallbackSensitivityAndCascadeDeletion(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)

	s1, err := repo.CreateSession(ctx, "Paraphrase")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC)
	seedRecallMessage(t, repo, "m_bike", s1.SessionID, "user", "text", "My bicycle is stored in the cellar.", 1, at)
	seedRecallMessage(t, repo, "m_exact", s1.SessionID, "user", "text", "quartz ticket QX771 routes to copper.", 2, at.Add(time.Hour))

	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES
			('note_bike_local', 'beliefs/bike-local.md', 'Owner keeps their bicycle in the cellar.', 'hb1', 'managed', 'local_only', '2026-02-05T00:00:00Z', '2026-02-05T00:00:00Z'),
			('note_bike_remote', 'beliefs/bike-remote.md', 'Owner cycles on weekends.', 'hb2', 'managed', 'remote_ok', '2026-02-05T00:00:00Z', '2026-02-05T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	embedder := &fixtureEmbedder{
		model: "fixture-local-embed",
		vectors: map[string][]float32{
			"My bicycle is stored in the cellar.":      {0.95, 0.30, 0, 0},
			"Where did I park my bike underground?":    {0.96, 0.28, 0, 0},
			"quartz ticket QX771 routes to copper.":    {0, 0, 1, 0},
			"Owner keeps their bicycle in the cellar.": {0.95, 0.30, 0, 0},
			"Owner cycles on weekends.":                {0.80, 0.60, 0, 0},
			"bike underground":                         {0.96, 0.28, 0, 0},
		},
	}

	// Sync embeddings for messages and accepted beliefs.
	synced, err := repo.SyncPendingEmbeddings(ctx, embedder, 16)
	if err != nil || synced != 4 {
		t.Fatalf("SyncPendingEmbeddings = %d, %v; want 4", synced, err)
	}

	// Disabled (embedder=nil): lexical misses paraphrase.
	lexicalOnly, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"park", "bike", "underground"},
		SemanticQuery: "Where did I park my bike underground?",
	})
	if err != nil || len(lexicalOnly) != 0 {
		t.Fatalf("disabled semantic recall = %+v, err=%v; want 0 hits", lexicalOnly, err)
	}

	// Enabled: hybrid recall recovers m_bike via cosine similarity.
	hybrid, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"park", "bike", "underground"},
		SemanticQuery: "Where did I park my bike underground?",
		Embedder:      embedder,
	})
	if err != nil || len(hybrid) != 1 || hybrid[0].Message.MessageID != "m_bike" {
		t.Fatalf("hybrid semantic recall = %+v, err=%v; want m_bike", hybrid, err)
	}
	if len(hybrid[0].MatchSources) != 1 || hybrid[0].MatchSources[0] != "semantic" {
		t.Fatalf("hybrid match sources = %v, want [semantic]", hybrid[0].MatchSources)
	}

	// Failing embedder degrades transparently to lexical recall.
	failing := &fixtureEmbedder{model: "fixture-local-embed", err: errors.New("connection refused")}
	fallback, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"QX771"},
		SemanticQuery: "QX771",
		Embedder:      failing,
	})
	if err != nil || len(fallback) != 1 || fallback[0].Message.MessageID != "m_exact" {
		t.Fatalf("fallback recall = %+v, err=%v; want m_exact", fallback, err)
	}

	// Hybrid belief search respects destination sensitivity rules.
	localBeliefs, err := repo.SearchMemoryNotesHybrid(ctx, "bike underground", 5, MemorySearchScope{
		DestinationKind: backendegress.DestinationLocal,
	}, embedder)
	if err != nil || len(localBeliefs) != 2 || localBeliefs[0].Note.NoteID != "note_bike_local" {
		t.Fatalf("local hybrid belief search = %+v, err=%v", localBeliefs, err)
	}
	remoteBeliefs, err := repo.SearchMemoryNotesHybrid(ctx, "bike underground", 5, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel,
		Destination:     "https://api.example.test",
	}, embedder)
	if err != nil || len(remoteBeliefs) != 1 || remoteBeliefs[0].Note.NoteID != "note_bike_remote" {
		t.Fatalf("remote hybrid belief search = %+v, err=%v; local_only must not leak", remoteBeliefs, err)
	}

	// Deleting session removes every derived message_embeddings row transactionally.
	if _, err := repo.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, s1.SessionID); err != nil {
		t.Fatal(err)
	}
	var remainingVectors int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE session_id = ?`, s1.SessionID).Scan(&remainingVectors); err != nil || remainingVectors != 0 {
		t.Fatalf("message_embeddings after session delete = %d, err=%v; want 0", remainingVectors, err)
	}
}

type hookEmbedder struct {
	model  string
	onCall func(texts []string) ([][]float32, error)
}

func (h *hookEmbedder) Model() string { return h.model }
func (h *hookEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	return h.onCall(texts)
}

func TestCJKMixedKanaIterationUnspacedIDAndChineseCoverageRanking(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)
	s1, err := repo.CreateSession(ctx, "CJK Regressions")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	// Issue 4: Mixed Kanji+kana words & U+3005 々.
	seedRecallMessage(t, repo, "m_sasaki", s1.SessionID, "user", "text", "佐々木さんの買い物と引っ越しの締め切りは金曜です", 1, base)
	// Issue 8: Unspaced CJK+ID vs decoy ID.
	seedRecallMessage(t, repo, "m_unspaced", s1.SessionID, "user", "text", "请处理部署工单CN402已完成", 2, base.Add(time.Hour))
	seedRecallMessage(t, repo, "m_unspaced_decoy", s1.SessionID, "user", "text", "请处理部署工单CN4020已完成", 3, base.Add(2*time.Hour))
	// Issue 5: Older 7/9-bigram Chinese answer vs 8 newer 2/9-bigram boilerplate rows.
	seedRecallMessage(t, repo, "m_zh_answer", s1.SessionID, "user", "text", "北京市海淀区数据库集群配置在北楼", 4, base.Add(3*time.Hour))
	for i := 0; i < 8; i++ {
		seedRecallMessage(t, repo, "m_zh_noise_"+string(rune('a'+i)), s1.SessionID, "user", "text", "你现在在哪里吃饭呢", 5+i, base.Add(time.Duration(4+i)*time.Hour))
	}

	for _, word := range []string{"佐々木", "買い物", "引っ越し", "締め切り"} {
		hits, err := repo.SearchMessageHits(ctx, "", "", word, 5)
		if err != nil || len(hits) != 1 || hits[0].Message.MessageID != "m_sasaki" {
			t.Fatalf("SearchMessageHits(%q) = %+v, err=%v; want m_sasaki", word, hits, err)
		}
		if !strings.Contains(hits[0].Snippet, word) {
			t.Fatalf("snippet %q does not contain matched CJK term %q", hits[0].Snippet, word)
		}
		recalled, err := repo.RecallMessages(ctx, RecallMessagesInput{Terms: []string{word}})
		if err != nil || len(recalled) != 1 || recalled[0].Message.MessageID != "m_sasaki" {
			t.Fatalf("RecallMessages(%q) = %+v, err=%v; want m_sasaki", word, recalled, err)
		}
	}

	// Unspaced CJK+ID matches CN402 and rejects CN4020.
	unspaced, err := repo.SearchMessageHits(ctx, "", "", "工单CN402", 5)
	if err != nil || len(unspaced) != 1 || unspaced[0].Message.MessageID != "m_unspaced" {
		t.Fatalf("SearchMessageHits(工单CN402) = %+v, err=%v; want only m_unspaced", unspaced, err)
	}
	if !strings.Contains(unspaced[0].Snippet, "工单CN402") {
		t.Fatalf("unspaced snippet %q missing 工单CN402", unspaced[0].Snippet)
	}

	// Chinese unspaced question ranks high-overlap answer #1 ahead of 8 newer distractors.
	zh, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:     []string{"数据库集群配置在哪里"},
		MatchMode: RecallMatchModeTerms,
		Limit:     5,
	})
	if err != nil || len(zh) != 1 || zh[0].Message.MessageID != "m_zh_answer" {
		t.Fatalf("Chinese coverage ranking = %+v, err=%v; want only m_zh_answer (distractors filtered/outranked)", zh, err)
	}
}

func TestRecallTimeBoundsAndMultiPhraseWorkPastPerTermLimit(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)
	s1, err := repo.CreateSession(ctx, "Many")
	if err != nil {
		t.Fatal(err)
	}
	oldAt := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	newBase := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	// Target sits behind 200 newer rows matching the same term.
	seedRecallMessage(t, repo, "m_target", s1.SessionID, "user", "text", "cobalt alpha phrase and omega second phrase", 1, oldAt)
	for i := 0; i < 200; i++ {
		seedRecallMessage(t, repo, "m_fill_"+FormatTimestamp(newBase.Add(time.Duration(i)*time.Second)), s1.SessionID, "user", "text", "cobalt alpha phrase filler", i+2, newBase.Add(time.Duration(i)*time.Second))
	}

	after := oldAt.Add(-time.Hour)
	before := oldAt.Add(time.Hour)
	timeHits, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"cobalt"},
		CreatedAfter:  &after,
		CreatedBefore: &before,
		Limit:         5,
	})
	if err != nil || len(timeHits) != 1 || timeHits[0].Message.MessageID != "m_target" {
		t.Fatalf("time-bounded recall past 200 newer rows = %+v, err=%v; want m_target", timeHits, err)
	}

	phraseHits, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:     []string{"cobalt alpha", "omega second"},
		MatchMode: RecallMatchModePhrase,
		Limit:     5,
	})
	if err != nil || len(phraseHits) != 1 || phraseHits[0].Message.MessageID != "m_target" {
		t.Fatalf("multi-phrase recall past 200 single-term rows = %+v, err=%v; want m_target", phraseHits, err)
	}
}

func TestSyncEmbeddingsIsolationConcurrencyModelChangeAndSemanticFilters(t *testing.T) {
	ctx := context.Background()
	repo := openRecallTestRepo(t)
	s1, err := repo.CreateSession(ctx, "Chat 1")
	if err != nil {
		t.Fatal(err)
	}
	s2, err := repo.CreateSession(ctx, "Chat 2")
	if err != nil {
		t.Fatal(err)
	}
	// Hidden delegation session must never be embedded.
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, created_at, updated_at)
		VALUES ('sess_deleg', 'Hidden', 'active', 'delegation', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	t1 := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)
	seedRecallMessage(t, repo, "m_good", s1.SessionID, "user", "text", "bicycle in cellar", 1, t1)
	seedRecallMessage(t, repo, "m_blank", s1.SessionID, "assistant", "text", "\n\n\t ", 2, t1.Add(time.Minute))
	seedRecallMessage(t, repo, "m_other", s2.SessionID, "assistant", "text", "bicycle in garage", 1, t2)
	seedRecallMessage(t, repo, "m_hidden", "sess_deleg", "user", "text", "secret delegation text", 1, t1)

	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES
			('note_ok', 'beliefs/ok.md', 'User rides a bicycle.', 'h_ok', 'managed', 'local_only', '2026-01-10T00:00:00Z', '2026-01-10T00:00:00Z'),
			('note_withdrawn', 'beliefs/w.md', 'Old claim.', 'h_w', 'withdrawn', 'local_only', '2026-01-10T00:00:00Z', '2026-01-10T00:00:00Z'),
			('note_inbox', 'inbox/draft.md', 'Unpromoted draft.', 'h_i', 'managed', 'local_only', '2026-01-10T00:00:00Z', '2026-01-10T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	// 1. Sub-batch failure on one bad message does not block good messages or beliefs.
	failOnGarage := &hookEmbedder{
		model: "embed-v1",
		onCall: func(texts []string) ([][]float32, error) {
			for _, text := range texts {
				if strings.Contains(text, "garage") {
					return nil, errors.New("rejected text")
				}
			}
			vecs := make([][]float32, len(texts))
			for i := range vecs {
				vecs[i] = []float32{1, 0, 0}
			}
			return vecs, nil
		},
	}
	synced, syncErr := repo.SyncPendingEmbeddings(ctx, failOnGarage, 16)
	if syncErr == nil {
		t.Fatal("expected partial error when one message fails")
	}
	if synced != 2 { // m_good + note_ok (m_blank, m_hidden, note_withdrawn, note_inbox excluded; m_other failed)
		t.Fatalf("synced = %d, want 2 (m_good + note_ok)", synced)
	}
	var blankCount, hiddenCount, withdrawnCount int
	_ = repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE message_id = 'm_blank'`).Scan(&blankCount)
	_ = repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE message_id = 'm_hidden'`).Scan(&hiddenCount)
	_ = repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_embeddings WHERE note_id IN ('note_withdrawn', 'note_inbox')`).Scan(&withdrawnCount)
	if blankCount != 0 || hiddenCount != 0 || withdrawnCount != 0 {
		t.Fatalf("unexpected vectors: blank=%d hidden=%d withdrawn/inbox=%d", blankCount, hiddenCount, withdrawnCount)
	}

	// 2. Concurrent edit while Embed runs does not persist a stale vector.
	concurrentEdit := &hookEmbedder{
		model: "embed-v2-race",
		onCall: func(texts []string) ([][]float32, error) {
			_, _ = repo.db.ExecContext(ctx, `UPDATE messages SET content = 'edited mid-flight' WHERE id = 'm_good'`)
			vecs := make([][]float32, len(texts))
			for i := range vecs {
				vecs[i] = []float32{0, 1, 0}
			}
			return vecs, nil
		},
	}
	if _, err := repo.SyncPendingEmbeddings(ctx, concurrentEdit, 16); err != nil {
		t.Fatalf("SyncPendingEmbeddings(model v2-race): %v", err)
	}
	var mGoodV2 int
	_ = repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE message_id = 'm_good' AND model = 'embed-v2-race'`).Scan(&mGoodV2)
	if mGoodV2 != 0 {
		t.Fatalf("stale vector persisted after mid-flight content edit")
	}

	// 3. Re-sync with model v2 indexes m_good (new content), m_other, and re-embeds note_ok under embed-v2.
	v2 := &fixtureEmbedder{
		model: "embed-v2",
		vectors: map[string][]float32{
			"edited mid-flight":     {1, 0, 0, 0},
			"bicycle in garage":     {1, 0, 0, 0},
			"bike query":            {1, 0, 0, 0},
			"User rides a bicycle.": {1, 0, 0, 0},
		},
	}
	if _, err := repo.SyncPendingEmbeddings(ctx, v2, 16); err != nil {
		t.Fatalf("SyncPendingEmbeddings(v2 clean): %v", err)
	}

	// 4. Legacy whitespace-only vector in DB cannot fail RecallMessages.
	if err := repo.UpsertMessageEmbedding(ctx, "m_blank", s1.SessionID, "embed-v2",
		"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", []float32{1, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	// Seed exact hash for "\n\n\t " so semantic scan admits it and tests graceful snippet skip.
	if _, err := repo.db.ExecContext(ctx, `UPDATE message_embeddings SET content_hash = ? WHERE message_id = 'm_blank'`,
		"7287250e4c83015014b5158c38075c319529682e397a0d0b8221e2b3301b95d2"); err != nil {
		t.Fatal(err)
	}

	// 5. Semantic filters: session scope, roles, time bounds, and PHRASE mode skipping semantic.
	scopedSem, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:            []string{"bike"},
		SemanticQuery:    "bike query",
		IncludeSessionID: s2.SessionID,
		Roles:            []string{"assistant"},
		CreatedAfter:     &t2,
		Embedder:         v2,
	})
	if err != nil || len(scopedSem) != 1 || scopedSem[0].Message.MessageID != "m_other" {
		t.Fatalf("filtered semantic recall = %+v, err=%v; want only m_other", scopedSem, err)
	}

	// PHRASE mode never calls semantic embedder.
	callsBefore := v2.calls
	phraseOnly, err := repo.RecallMessages(ctx, RecallMessagesInput{
		Terms:         []string{"bike"},
		MatchMode:     RecallMatchModePhrase,
		SemanticQuery: "bike query",
		Embedder:      v2,
	})
	if err != nil || len(phraseOnly) != 0 || v2.calls != callsBefore {
		t.Fatalf("PHRASE mode invoked semantic: hits=%+v calls=%d->%d err=%v", phraseOnly, callsBefore, v2.calls, err)
	}
}
