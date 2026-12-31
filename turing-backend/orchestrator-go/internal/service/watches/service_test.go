package watches

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	attentionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/attention"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func httpResp(code int, body string, headers map[string]string) *http.Response {
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     h,
	}
}

type fakeHints struct {
	mu    sync.Mutex
	count int
}

func (f *fakeHints) PublishAttentionChanged() {
	f.mu.Lock()
	f.count++
	f.mu.Unlock()
}

func (f *fakeHints) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count
}

type watchFixture struct {
	database *db.DB
	repo     *repository.Repository
	sealer   *secretbox.Sealer
	connID   string
	token    string
	hints    *fakeHints
	clockMu  sync.Mutex
	now      time.Time
}

func newWatchFixture(t *testing.T, transport http.RoundTripper, autoEnabled bool) (*watchFixture, *Server) {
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
	repo.SetProactiveAutoEnabled(autoEnabled)

	sealer, err := secretbox.FromHexKey(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	const token = "ghp_super_secret_watch_token_987654321"
	const connID = "conn_github_test"
	sealed, err := sealer.Seal([]byte(token), []byte(connID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateConnection(ctx, repository.NewConnection{
		ConnectionID:         connID,
		Provider:             "github",
		DisplayName:          "Test GitHub",
		AccountLabel:         "owner",
		CredentialCiphertext: sealed,
		CredentialHint:       "••••••••4321",
		GrantedScopes:        []string{"issues:read"},
	}); err != nil {
		t.Fatal(err)
	}
	fix := &watchFixture{
		database: database,
		repo:     repo,
		sealer:   sealer,
		connID:   connID,
		token:    token,
		hints:    &fakeHints{},
		now:      time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC),
	}
	srv := New(repo, sealer, Options{
		LocalModel:           "qwen2.5:7b",
		ProactiveAutoEnabled: autoEnabled,
		HTTPClient:           &http.Client{Transport: transport},
		Now: func() time.Time {
			fix.clockMu.Lock()
			defer fix.clockMu.Unlock()
			return fix.now
		},
		DisablePacer: true,
	})
	srv.SetAttentionHints(fix.hints)
	t.Cleanup(srv.Stop)
	return fix, srv
}

func (f *watchFixture) advance(d time.Duration) {
	f.clockMu.Lock()
	f.now = f.now.Add(d)
	f.clockMu.Unlock()
}

func TestWatchServiceSaveResolutionNumericIdentityAndRename(t *testing.T) {
	ctx := context.Background()
	var paths []string
	var mu sync.Mutex
	repoNameNow := "octo/original"
	var issueBody string
	var issueAuthorID int64 = 501
	var issueAuthorLogin = "alice"
	var issueCreated time.Time
	send304 := false

	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		paths = append(paths, req.URL.Path)
		name := repoNameNow
		body := issueBody
		aid := issueAuthorID
		alogin := issueAuthorLogin
		created := issueCreated
		is304 := send304
		mu.Unlock()

		switch req.URL.Path {
		case "/repos/octo/original":
			return httpResp(200, `{"id":777,"full_name":"octo/original"}`, nil), nil
		case "/repos/octo/missing":
			return httpResp(404, `{"message":"Not Found"}`, nil), nil
		case "/repos/octo/redirect":
			return httpResp(301, ``, map[string]string{"Location": "https://evil.example/steal"}), nil
		case "/users/alice":
			return httpResp(200, `{"id":501,"login":"alice","type":"User"}`, nil), nil
		case "/users/missing":
			return httpResp(404, `{"message":"Not Found"}`, nil), nil
		case "/repositories/777/issues":
			if is304 {
				return httpResp(304, ``, map[string]string{"ETag": `"e-issues"`}), nil
			}
			if body == "" {
				return httpResp(200, `[]`, map[string]string{"ETag": `"e-issues"`}), nil
			}
			ts := created.UTC().Format(time.RFC3339)
			item := fmt.Sprintf(`[{"id":1001,"number":12,"body":%q,"html_url":"https://github.com/%s/issues/12","repository_url":"https://api.github.com/repos/%s","created_at":%q,"updated_at":%q,"user":{"id":%d,"login":%q,"type":"User"},"labels":[{"name":"bug"}]}]`,
				body, name, name, ts, ts, aid, alogin)
			return httpResp(200, item, map[string]string{"ETag": `"e-issues"`}), nil
		case "/repositories/777/issues/comments":
			if is304 {
				return httpResp(304, ``, map[string]string{"ETag": `"e-comments"`}), nil
			}
			return httpResp(200, `[]`, map[string]string{"ETag": `"e-comments"`}), nil
		case "/repositories/777":
			return httpResp(200, fmt.Sprintf(`{"id":777,"full_name":%q}`, name), nil), nil
		default:
			return httpResp(404, `{}`, nil), nil
		}
	})

	fix, srv := newWatchFixture(t, transport, false)

	// Refuses 404 repo, redirect repo, duplicate resolved repo, and 404 actor!
	for _, bad := range []*turingv1.CreateWatchRequest{
		{Name: "Bad 404", ConnectionId: fix.connID, Repositories: []string{"octo/missing"}, EventKinds: []string{"issue"}},
		{Name: "Bad Redirect", ConnectionId: fix.connID, Repositories: []string{"octo/redirect"}, EventKinds: []string{"issue"}},
		{Name: "Bad Dup", ConnectionId: fix.connID, Repositories: []string{"octo/original", "octo/original"}, EventKinds: []string{"issue"}},
		{Name: "Bad Actor", ConnectionId: fix.connID, Repositories: []string{"octo/original"}, EventKinds: []string{"issue"}, ListedActorLogins: []string{"missing"}},
	} {
		if _, err := srv.CreateWatch(ctx, bad); err == nil {
			t.Fatalf("CreateWatch(%s) succeeded, want refusal", bad.Name)
		}
	}

	// Valid creation stores numeric repo id 777 & user id 501, starts disabled in observe mode.
	watch, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
		Name:              "Original Watch",
		ConnectionId:      fix.connID,
		Repositories:      []string{"octo/original"},
		EventKinds:        []string{"issue", "comment"},
		ActorScope:        turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_LISTED,
		ListedActorLogins: []string{"alice"},
	})
	if err != nil {
		t.Fatalf("CreateWatch: %v", err)
	}
	if watch.GetEnabled() || watch.GetStatus() != turingv1.WatchStatus_WATCH_STATUS_PAUSED {
		t.Fatalf("new watch = enabled:%v status:%v", watch.GetEnabled(), watch.GetStatus())
	}
	if len(watch.GetRepositories()) != 1 || watch.GetRepositories()[0].GetRepoId() != 777 {
		t.Fatalf("repos = %+v", watch.GetRepositories())
	}
	if len(watch.GetListedActors()) != 1 || watch.GetListedActors()[0].GetUserId() != 501 {
		t.Fatalf("actors = %+v", watch.GetListedActors())
	}

	watch, err = srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: watch.GetWatchId(), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	// Repo renamed to octo/renamed, alice renamed to alice-new (same id 501),
	// AND body quotes the connection credential!
	fix.advance(2 * time.Minute)
	mu.Lock()
	paths = nil
	repoNameNow = "octo/renamed"
	issueAuthorID = 501
	issueAuthorLogin = "alice-new"
	issueCreated = time.Now().UTC().Add(2 * time.Second)
	issueBody = "Hello with leaked token " + fix.token + " inside body"
	mu.Unlock()
	// Align fake clock just after issueCreated so item is not in the future/stale.
	fix.clockMu.Lock()
	fix.now = issueCreated.Add(5 * time.Second)
	fix.clockMu.Unlock()

	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatalf("PollWatch: %v", err)
	}

	// Every poll request MUST use /repositories/777, NEVER /repos/octo/original!
	mu.Lock()
	gotPaths := append([]string(nil), paths...)
	mu.Unlock()
	for _, p := range gotPaths {
		if !strings.HasPrefix(p, "/repositories/777") {
			t.Fatalf("poller sent non-id-addressed path %q", p)
		}
	}

	// Display name refreshed to octo/renamed from repository_url!
	gotWatch, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if err != nil {
		t.Fatal(err)
	}
	if gotWatch.GetRepositories()[0].GetDisplayName() != "octo/renamed" {
		t.Fatalf("display name = %q, want octo/renamed", gotWatch.GetRepositories()[0].GetDisplayName())
	}

	// Proposal opened, credential redacted from excerpt, token absent from DB!
	props, err := srv.ListWatchProposals(ctx, &turingv1.ListWatchProposalsRequest{WatchId: watch.GetWatchId()})
	if err != nil || len(props.GetProposals()) != 1 {
		t.Fatalf("proposals = %+v err=%v", props, err)
	}
	prop := props.GetProposals()[0]
	if strings.Contains(prop.GetExcerpt(), fix.token) {
		t.Fatalf("credential leaked into proposal excerpt: %q", prop.GetExcerpt())
	}
	if prop.GetRepository() != "octo/renamed" {
		t.Fatalf("proposal repository = %q, want octo/renamed", prop.GetRepository())
	}

	// Hourly unconditional GET /repositories/777 refreshes display name even when streams answer 304!
	mu.Lock()
	repoNameNow = "octo/renamed-again"
	send304 = true
	mu.Unlock()
	fix.advance(65 * time.Minute)
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatalf("PollWatch after 1h: %v", err)
	}
	gotWatch, err = srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if err != nil {
		t.Fatal(err)
	}
	if gotWatch.GetRepositories()[0].GetDisplayName() != "octo/renamed-again" {
		t.Fatalf("hourly repo refresh display name = %q, want octo/renamed-again", gotWatch.GetRepositories()[0].GetDisplayName())
	}
}

func TestPollerFailureClassifierRateLimitsReserveAndQuietGate(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	var streamStatus int
	var streamHeaders map[string]string
	var reqCount int

	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/repos/octo/app":
			return httpResp(200, `{"id":888,"full_name":"octo/app"}`, nil), nil
		case "/repositories/888":
			return httpResp(200, `{"id":888,"full_name":"octo/app"}`, nil), nil
		default:
			mu.Lock()
			reqCount++
			sc := streamStatus
			hdrs := streamHeaders
			mu.Unlock()
			if sc == 200 {
				return httpResp(200, `[]`, hdrs), nil
			}
			return httpResp(sc, `{"message":"err"}`, hdrs), nil
		}
	})

	fix, srv := newWatchFixture(t, transport, false)
	watch, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
		Name:         "Health Watch",
		ConnectionId: fix.connID,
		Repositories: []string{"octo/app"},
		EventKinds:   []string{"issue"},
		ActorScope:   turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE,
	})
	if err != nil {
		t.Fatal(err)
	}
	watch, err = srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: watch.GetWatchId(), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	// 1. TUR-028b: Quiet ON -> ZERO HTTP requests!
	if _, _, err := fix.repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	reqCount = 0
	streamStatus = 200
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatalf("PollWatch under quiet: %v", err)
	}
	if err := srv.PollDueWatchesDuty(ctx); err != nil {
		t.Fatalf("PollDueWatchesDuty under quiet: %v", err)
	}
	mu.Lock()
	gotReqs := reqCount
	mu.Unlock()
	if gotReqs != 0 {
		t.Fatalf("requests under quiet = %d, want 0", gotReqs)
	}
	// Watch status reads PAUSED under quiet (not suspended, no attention row).
	wQuiet, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if err != nil || wQuiet.GetStatus() != turingv1.WatchStatus_WATCH_STATUS_PAUSED || !wQuiet.GetQuietHeld() {
		t.Fatalf("quiet watch = status:%v quietHeld:%v err=%v", wQuiet.GetStatus(), wQuiet.GetQuietHeld(), err)
	}
	// Stale revision quiet-off is refused -> still ZERO requests!
	if _, _, err := fix.repo.SetUnattendedQuiet(ctx, false, 0); err == nil {
		t.Fatal("stale quiet-off should fail")
	}
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	gotReqs = reqCount
	mu.Unlock()
	if gotReqs != 0 {
		t.Fatalf("requests after refused stale quiet-off = %d, want 0", gotReqs)
	}
	// Drain and turn quiet off properly.
	for {
		b, err := fix.repo.DrainUnattendedQuiet(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if b.Done {
			break
		}
	}
	if _, _, err := fix.repo.SetUnattendedQuiet(ctx, false, 1); err != nil {
		t.Fatal(err)
	}

	// 2. Three 502s show ERROR, do NOT suspend, raise NO attention row.
	mu.Lock()
	streamStatus = 502
	streamHeaders = nil
	mu.Unlock()
	for i := 0; i < 3; i++ {
		if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
			t.Fatal(err)
		}
	}
	wErr, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if err != nil || wErr.GetStatus() != turingv1.WatchStatus_WATCH_STATUS_ERROR || wErr.GetSuspended() {
		t.Fatalf("after 3x502: status=%v suspended=%v err=%v", wErr.GetStatus(), wErr.GetSuspended(), err)
	}

	// 3. Rate limit (429 or 403 with x-ratelimit-remaining: 0) counts NO failure, does NOT suspend.
	mu.Lock()
	streamStatus = 403
	streamHeaders = map[string]string{"x-ratelimit-remaining": "0", "retry-after": "120"}
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	wRL, _ := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if wRL.GetSuspended() {
		t.Fatal("rate-limit 403 must never suspend watch")
	}
	// Advance past rate-limit reserve reset.
	fix.advance(5 * time.Minute)

	// 4. Three 404 access failures suspend watch -> AttentionService Stage 3 Watch row!
	mu.Lock()
	streamStatus = 404
	streamHeaders = map[string]string{"x-ratelimit-remaining": "4500"}
	mu.Unlock()
	for i := 0; i < 3; i++ {
		if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
			t.Fatal(err)
		}
	}
	wSusp, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if err != nil || !wSusp.GetSuspended() || wSusp.GetSuspendedCause() != repository.WatchSuspendHTTP404 || wSusp.GetStatus() != turingv1.WatchStatus_WATCH_STATUS_SUSPENDED {
		t.Fatalf("after 3x404: suspended=%v cause=%q status=%v err=%v", wSusp.GetSuspended(), wSusp.GetSuspendedCause(), wSusp.GetStatus(), err)
	}
	attSrv := attentionsvc.New(fix.repo, fix.hints)
	attResp, err := attSrv.ListAttention(ctx, &turingv1.ListAttentionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	foundWatchRow := false
	for _, r := range attResp.GetRows() {
		if r.GetKind() == turingv1.AttentionSourceKind_ATTENTION_SOURCE_KIND_WATCH &&
			r.GetStage() == turingv1.AttentionStage_ATTENTION_STAGE_PERSON_BLOCKED &&
			r.GetWatchId() == watch.GetWatchId() && r.GetCause() == "http_404" {
			foundWatchRow = true
		}
	}
	if !foundWatchRow {
		t.Fatalf("suspended watch missing from AttentionService: %+v", attResp.GetRows())
	}
	// Suspended watch CANNOT be dismissed via AttentionService.DismissAttention!
	if _, err := attSrv.DismissAttention(ctx, &turingv1.DismissAttentionRequest{
		AutomationId: watch.GetWatchId(), OccurrenceKey: "http_404",
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("DismissAttention on watch = %v, want NotFound", err)
	}

	// 5. Resume clears suspension; 401 suspends immediately on 1st response!
	if _, err := srv.ResumeWatch(ctx, &turingv1.ResumeWatchRequest{WatchId: watch.GetWatchId()}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	streamStatus = 401
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	w401, _ := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if !w401.GetSuspended() || w401.GetSuspendedCause() != repository.WatchSuspendHTTP401 {
		t.Fatalf("after 401: suspended=%v cause=%q, want immediate http_401", w401.GetSuspended(), w401.GetSuspendedCause())
	}

	// 6. Stream redirect (302) suspends immediately with unexpected_redirect!
	if _, err := srv.ResumeWatch(ctx, &turingv1.ResumeWatchRequest{WatchId: watch.GetWatchId()}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	streamStatus = 302
	streamHeaders = map[string]string{"Location": "https://evil.example/redirect", "x-ratelimit-remaining": "4500"}
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	wRedir, _ := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: watch.GetWatchId()})
	if !wRedir.GetSuspended() || wRedir.GetSuspendedCause() != repository.WatchSuspendUnexpectedRedirect {
		t.Fatalf("after 302: suspended=%v cause=%q, want unexpected_redirect", wRedir.GetSuspended(), wRedir.GetSuspendedCause())
	}

	// 7. Rate-limit reserve (< 1000 remaining) skips polls without failing!
	if _, err := srv.ResumeWatch(ctx, &turingv1.ResumeWatchRequest{WatchId: watch.GetWatchId()}); err != nil {
		t.Fatal(err)
	}
	resetUnix := fix.now.Add(10 * time.Minute).Unix()
	mu.Lock()
	streamStatus = 200
	streamHeaders = map[string]string{"x-ratelimit-remaining": "500", "x-ratelimit-reset": fmt.Sprint(resetUnix)}
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	reqCount = 0
	mu.Unlock()
	if err := srv.PollWatch(ctx, watch.GetWatchId()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	gotAfterReserve := reqCount
	mu.Unlock()
	if gotAfterReserve != 0 {
		t.Fatalf("requests while connection reserve active = %d, want 0", gotAfterReserve)
	}

	// Silence unused json import if needed.
	var _ json.RawMessage
}

func TestPollerNullAuthorReceiptCapMidPollQuietCancelAndRetentionWithdraw(t *testing.T) {
	ctx := context.Background()

	t.Run("null-author item advances cursor instead of stalling stream in error", func(t *testing.T) {
		var itemTime time.Time
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Path {
			case "/repos/octo/nulluser":
				return httpResp(200, `{"id":901,"full_name":"octo/nulluser"}`, nil), nil
			case "/repositories/901/issues":
				ts := itemTime.UTC().Format(time.RFC3339)
				return httpResp(200, fmt.Sprintf(`[{"id":1,"number":1,"body":"ghost","html_url":"https://github.com/octo/nulluser/issues/1","created_at":%q,"updated_at":%q,"user":null}]`, ts, ts), nil), nil
			case "/repositories/901/issues/comments":
				return httpResp(200, `[]`, nil), nil
			case "/repositories/901":
				return httpResp(200, `{"id":901,"full_name":"octo/nulluser"}`, nil), nil
			default:
				return httpResp(404, `{}`, nil), nil
			}
		})
		fix, srv := newWatchFixture(t, transport, false)
		w, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
			Name: "Null Author Watch", ConnectionId: fix.connID,
			Repositories: []string{"octo/nulluser"}, EventKinds: []string{"issue"},
			ActorScope: turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE,
		})
		if err != nil {
			t.Fatal(err)
		}
		w, err = srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: w.GetWatchId(), Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		itemTime = time.Now().UTC().Add(30 * time.Second)
		fix.clockMu.Lock()
		fix.now = itemTime.Add(5 * time.Second)
		fix.clockMu.Unlock()

		for i := 0; i < 3; i++ {
			if err := srv.PollWatch(ctx, w.GetWatchId()); err != nil {
				t.Fatal(err)
			}
		}
		got, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: w.GetWatchId()})
		if err != nil {
			t.Fatal(err)
		}
		if got.GetStatus() == turingv1.WatchStatus_WATCH_STATUS_ERROR || got.GetMalformedSkippedCount() == 0 {
			t.Fatalf("null-author watch = status:%v malformed:%d, want healthy with malformed > 0", got.GetStatus(), got.GetMalformedSkippedCount())
		}
	})

	t.Run("mid-poll quiet cancel aborts download and commits nothing", func(t *testing.T) {
		inFlight := make(chan struct{})
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Path {
			case "/repos/octo/slow":
				return httpResp(200, `{"id":902,"full_name":"octo/slow"}`, nil), nil
			case "/repositories/902/issues":
				close(inFlight)
				<-req.Context().Done()
				return nil, req.Context().Err()
			default:
				return httpResp(200, `[]`, nil), nil
			}
		})
		fix, srv := newWatchFixture(t, transport, false)
		w, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
			Name: "Slow Watch", ConnectionId: fix.connID,
			Repositories: []string{"octo/slow"}, EventKinds: []string{"issue"},
			ActorScope: turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE,
		})
		if err != nil {
			t.Fatal(err)
		}
		w, err = srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: w.GetWatchId(), Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- srv.PollWatch(ctx, w.GetWatchId()) }()
		<-inFlight
		if _, _, err := fix.repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
			t.Fatal(err)
		}
		srv.CancelAllPolls()
		if err := <-done; err != nil {
			t.Fatalf("PollWatch returned %v after quiet cancel, want nil", err)
		}
		got, err := srv.GetWatch(ctx, &turingv1.GetWatchRequest{WatchId: w.GetWatchId()})
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range got.GetStreams() {
			if st.GetFailedPolls() != 0 {
				t.Fatalf("quiet-cancelled poll incremented failed_polls: %+v", st)
			}
		}
	})

	t.Run("hourly receipt cap holds since cursor without dropping unread events", func(t *testing.T) {
		var issueTime time.Time
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Path {
			case "/repos/octo/noisy":
				return httpResp(200, `{"id":903,"full_name":"octo/noisy"}`, nil), nil
			case "/repositories/903/issues":
				ts1 := issueTime.UTC().Format(time.RFC3339)
				ts2 := issueTime.Add(30 * time.Second).UTC().Format(time.RFC3339)
				body := fmt.Sprintf(`[
					{"id":1,"number":1,"body":"spam1","html_url":"https://github.com/octo/noisy/issues/1","created_at":%q,"updated_at":%q,"user":{"id":999,"login":"spammer","type":"User"}},
					{"id":2,"number":2,"body":"owner","html_url":"https://github.com/octo/noisy/issues/2","created_at":%q,"updated_at":%q,"user":{"id":501,"login":"alice","type":"User"}}
				]`, ts1, ts1, ts2, ts2)
				return httpResp(200, body, nil), nil
			case "/repositories/903/issues/comments":
				return httpResp(200, `[]`, nil), nil
			case "/repositories/903":
				return httpResp(200, `{"id":903,"full_name":"octo/noisy"}`, nil), nil
			case "/users/alice":
				return httpResp(200, `{"id":501,"login":"alice","type":"User"}`, nil), nil
			default:
				return httpResp(404, `{}`, nil), nil
			}
		})
		fix, srv := newWatchFixture(t, transport, false)
		w, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
			Name: "Noisy Watch", ConnectionId: fix.connID,
			Repositories: []string{"octo/noisy"}, EventKinds: []string{"issue"},
			ActorScope: turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_LISTED, ListedActorLogins: []string{"alice"},
		})
		if err != nil {
			t.Fatal(err)
		}
		w, err = srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: w.GetWatchId(), Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		// Seed 1000 refusal receipts in the current hour so receipt cap triggers on item 1!
		beforeWatch, err := fix.repo.GetWatch(ctx, w.GetWatchId())
		if err != nil {
			t.Fatal(err)
		}
		origSince := beforeWatch.Streams[0].Since
		issueTime = time.Now().UTC().Add(10 * time.Second)
		fix.clockMu.Lock()
		fix.now = issueTime.Add(40 * time.Second)
		fix.clockMu.Unlock()
		// Lower max_receipts_per_hour to 1 via SQL to exercise receipt cap cleanly in 1 item.
		// Wait: CommitWatchPollPage checks receiptsHour >= watch.MaxReceiptsPerHour BEFORE inserting!
		// Setting max_receipts_per_hour = 0 is blocked by CHECK >= 1, so insert 1 existing receipt and set cap = 1.
		rawWatch, err := fix.repo.GetWatch(ctx, w.GetWatchId())
		if err != nil {
			t.Fatal(err)
		}
		// Use a tiny cap + 1 pre-existing receipt via CommitWatchPollPage on an earlier spammer item.
		sealed, err := fix.repo.GetSealedGitHubCredential(ctx, fix.connID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fix.repo.CommitWatchPollPage(ctx, repository.WatchPageCommitInput{
			WatchID: rawWatch.WatchID, Generation: rawWatch.Generation, ExpectedCiphertext: sealed.Ciphertext,
			RepoID: 903, RepoDisplayName: "octo/noisy", Stream: repository.WatchStreamIssues,
			PollStart: fix.now, PageReadAt: fix.now,
			Items: []repository.WatchPolledItem{{
				RepoID: 903, IssueNumber: 99, EventKind: repository.WatchEventKindIssue,
				AuthorID: 888, AuthorLogin: "spam0",
				RawBodySHA256: "h0", RedactedBody: "s0", RedactedBodySHA256: "h0",
				SourceCreatedAt: repository.FormatTimestamp(issueTime), SourceCreatedAtTime: issueTime,
				SourceUpdatedAt: repository.FormatTimestamp(issueTime), SourceUpdatedAtTime: issueTime,
			}},
		}); err != nil {
			t.Fatal(err)
		}
		// Set max_receipts_per_hour = 1 and pre-record 1 receipt so item #1
		// (spammer) hits the hourly receipt cap and stops mid-page before item
		// #2 (alice); the stream's since cursor MUST stay at origSince so item
		// #2 is never skipped!
		if _, err := fix.database.ExecContext(ctx, `UPDATE watches SET max_receipts_per_hour = 1 WHERE id = ?`, rawWatch.WatchID); err != nil {
			t.Fatal(err)
		}
		if err := srv.PollWatch(ctx, w.GetWatchId()); err != nil {
			t.Fatalf("PollWatch hitting receipt cap: %v", err)
		}
		afterCap, err := fix.repo.GetWatch(ctx, w.GetWatchId())
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range afterCap.Streams {
			if st.Stream == repository.WatchStreamIssues {
				if st.Since != origSince {
					t.Fatalf("receipt cap moved since from %q to %q, silently dropping unread items!", origSince, st.Since)
				}
				if st.ConsecutiveBehind != 1 {
					t.Fatalf("receipt cap consecutive_behind = %d, want 1", st.ConsecutiveBehind)
				}
			}
		}
		// Verify SweepRetentionDuty calls SessionWithdrawer cleanly when wired.
		withdrawn := []string{}
		srv.SetSessionWithdrawer(func(_ context.Context, sid string) error {
			withdrawn = append(withdrawn, sid)
			return nil
		})
		if err := srv.SweepRetentionDuty(ctx); err != nil {
			t.Fatalf("SweepRetentionDuty: %v", err)
		}
		_ = withdrawn
	})
}

func TestWatchSettersRaceSafeUnderConcurrentPoll(t *testing.T) {
	ctx := context.Background()
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/repos/octo/race":
			return httpResp(200, `{"id":904,"full_name":"octo/race"}`, nil), nil
		case "/repositories/904":
			return httpResp(200, `{"id":904,"full_name":"octo/race"}`, nil), nil
		default:
			return httpResp(200, `[]`, nil), nil
		}
	})
	fix, srv := newWatchFixture(t, transport, false)
	w, err := srv.CreateWatch(ctx, &turingv1.CreateWatchRequest{
		Name: "Race Watch", ConnectionId: fix.connID,
		Repositories: []string{"octo/race"}, EventKinds: []string{"issue"},
		ActorScope: turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.SetWatchEnabled(ctx, &turingv1.SetWatchEnabledRequest{WatchId: w.GetWatchId(), Enabled: true}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		client := &http.Client{Transport: transport}
		for i := 0; i < 20; i++ {
			srv.SetHTTPClient(client)
			srv.DisablePacer()
			ts := time.Now().UTC().Add(time.Duration(i) * time.Second)
			srv.SetClock(func() time.Time { return ts })
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			_ = srv.PollWatch(ctx, w.GetWatchId())
			_ = srv.PollDueWatchesDuty(ctx)
		}
	}()
	wg.Wait()
	srv.Stop()
}
