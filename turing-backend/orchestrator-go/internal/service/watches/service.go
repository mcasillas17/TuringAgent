// Package watches serves PRO-001 observe-first proactive GitHub watches:
// owner-only watch CRUD with numeric GitHub repository/actor resolution,
// bounded streaming polling on the maintenance loop under TUR-028b quiet
// gates, two-step Start/Accept and F17 sticky Dismiss proposals, and bounded
// retention sweeps.
package watches

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	maxLookupResponseBytes = 256 * 1024
	lookupTimeout          = 15 * time.Second
)

// CredentialSealer opens sealed GitHub credentials for owner-authorized
// resolution and polling requests.
type CredentialSealer interface {
	Open(sealed, boundTo []byte) ([]byte, error)
	SealedWithThisKey(sealedPrefix []byte) bool
}

// AttentionHints signals Needs-you queue subscribers when watch status or
// proposals change.
type AttentionHints interface {
	PublishAttentionChanged()
}

// EventPublisher publishes queued run events produced by proposal acceptance
// or direct auto fires.
type EventPublisher interface {
	Publish(events.Event)
}

// PendingDispatcher wakes workers after an accepted proposal or auto fire
// enqueues a run.
type PendingDispatcher interface {
	DispatchPending(context.Context) error
}

// Options configures the WatchService and its GitHub poller.
type Options struct {
	LocalModel           string
	ProactiveAutoEnabled bool
	ValidateRouting      func(context.Context, repository.RoutingRequirements) error
	ResolveCapabilities  func(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
	RateLimitReserve     int
	HTTPClient           *http.Client
	LookupIP             backendegress.LookupIP
	Now                  func() time.Time
	// DisablePacer skips the token bucket in fast deterministic unit tests.
	DisablePacer bool
}

type Server struct {
	turingv1.UnimplementedWatchServiceServer

	repo       *repository.Repository
	sealer     CredentialSealer
	hints      AttentionHints
	events     EventPublisher
	dispatcher PendingDispatcher
	withdrawer func(context.Context, string) error
	opts       Options

	nowFn            func() time.Time
	pacer            *tokenBucket
	rateLimitReserve int

	mu                 sync.Mutex
	activePolls        map[string]context.CancelFunc
	connReserveResetAt map[string]time.Time
	repoNameCheckedAt  map[repoCheckKey]time.Time
	stopped            bool

	pollSlots chan struct{}
	pollWG    sync.WaitGroup
}

type repoCheckKey struct {
	watchID string
	repoID  int64
}

func New(repo *repository.Repository, sealer CredentialSealer, opts Options) *Server {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	reserve := opts.RateLimitReserve
	if reserve <= 0 {
		reserve = defaultRateLimitReserve
	}
	if opts.LookupIP == nil {
		opts.LookupIP = net.DefaultResolver.LookupIPAddr
	}
	s := &Server{
		repo:               repo,
		sealer:             sealer,
		opts:               opts,
		nowFn:              nowFn,
		rateLimitReserve:   reserve,
		activePolls:        make(map[string]context.CancelFunc),
		connReserveResetAt: make(map[string]time.Time),
		repoNameCheckedAt:  make(map[repoCheckKey]time.Time),
		pollSlots:          make(chan struct{}, maxConcurrentPollSlots),
	}
	if !opts.DisablePacer {
		s.pacer = newTokenBucket(pacerRatePerSecond, pacerBurst)
	}
	return s
}

func (s *Server) SetAttentionHints(hints AttentionHints)     { s.hints = hints }
func (s *Server) SetEventPublisher(pub EventPublisher)       { s.events = pub }
func (s *Server) SetDispatcher(dispatcher PendingDispatcher) { s.dispatcher = dispatcher }

// SetHTTPClient overrides the HTTP client used for GitHub lookups and watch
// polling (used by deterministic offline tests).
func (s *Server) SetHTTPClient(client *http.Client) {
	s.mu.Lock()
	s.opts.HTTPClient = client
	s.mu.Unlock()
}

// DisablePacer disables the process-local GitHub request pacer (used by fast
// deterministic offline tests).
func (s *Server) DisablePacer() {
	s.mu.Lock()
	s.pacer = nil
	s.mu.Unlock()
}

// SetClock overrides the clock used for poll windows and retention sweeps
// (used by deterministic offline tests).
func (s *Server) SetClock(now func() time.Time) {
	if now == nil {
		return
	}
	s.mu.Lock()
	s.nowFn = now
	s.mu.Unlock()
}

func (s *Server) currentNow() time.Time {
	s.mu.Lock()
	fn := s.nowFn
	s.mu.Unlock()
	return fn().UTC()
}

func (s *Server) getHTTPClient() *http.Client {
	s.mu.Lock()
	client := s.opts.HTTPClient
	s.mu.Unlock()
	return client
}

func (s *Server) getPacer() *tokenBucket {
	s.mu.Lock()
	p := s.pacer
	s.mu.Unlock()
	return p
}

// SetSessionWithdrawer wires durable session withdrawal for 30-day thread
// session expiry and watch deletion sweeps.
func (s *Server) SetSessionWithdrawer(fn func(context.Context, string) error) {
	s.withdrawer = fn
}

func (s *Server) hintAttention() {
	if s.hints != nil {
		s.hints.PublishAttentionChanged()
	}
}

func (s *Server) dispatchPending(ctx context.Context, reason string) {
	if s.dispatcher == nil {
		return
	}
	if err := s.dispatcher.DispatchPending(context.WithoutCancel(ctx)); err != nil {
		log.Printf("watches: dispatch after %s: %v", reason, err)
	}
}

func (s *Server) publishFireEvents(sessionUpdated, queued repository.Event, routing []repository.Event) {
	if s.events == nil {
		return
	}
	if sessionUpdated.EventID != "" {
		s.events.Publish(events.FromRepositoryEvent(sessionUpdated))
	}
	if queued.EventID != "" {
		s.events.Publish(events.FromRepositoryEvent(queued))
	}
	for _, ev := range routing {
		if ev.EventID != "" {
			s.events.Publish(events.FromRepositoryEvent(ev))
		}
	}
}

// CancelWatchPoll cancels an in-flight poll for watchID (called on disable,
// delete, scope edit, or suspension).
func (s *Server) CancelWatchPoll(watchID string) {
	s.mu.Lock()
	cancel, ok := s.activePolls[watchID]
	s.mu.Unlock()
	if ok {
		cancel()
	}
}

// CancelAllPolls cancels every in-flight poll (called immediately when
// TUR-028's quiet switch turns on or during shutdown).
func (s *Server) CancelAllPolls() {
	s.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.activePolls))
	for _, cancel := range s.activePolls {
		cancels = append(cancels, cancel)
	}
	s.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// Stop cancels all in-flight watch polls and waits for their goroutines to
// finish cleanly before permanent shutdown.
func (s *Server) Stop() {
	s.Pause()
}

// Pause stops in-flight watch polls and blocks new ones without permanently
// closing the service, allowing Resume() after database unlock/reattach.
func (s *Server) Pause() {
	s.mu.Lock()
	s.stopped = true
	cancels := make([]context.CancelFunc, 0, len(s.activePolls))
	for _, cancel := range s.activePolls {
		cancels = append(cancels, cancel)
	}
	s.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	s.pollWG.Wait()
}

// Resume re-enables watch polling after Pause() (for example after database
// unlock or encryption migration reattach).
func (s *Server) Resume() {
	s.mu.Lock()
	s.stopped = false
	s.mu.Unlock()
}

// --- Public gRPC RPCs (owner-only; never registered on internal server) ---

func (s *Server) CreateWatch(ctx context.Context, req *turingv1.CreateWatchRequest) (*turingv1.Watch, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	connectionID := strings.TrimSpace(req.GetConnectionId())
	if connectionID == "" {
		return nil, status.Error(codes.InvalidArgument, "connection_id is required")
	}
	credential, cleanup, err := s.openConnectionCredential(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	resolvedRepos, err := s.resolveRepositories(ctx, req.GetRepositories(), credential, nil)
	if err != nil {
		return nil, err
	}
	resolvedActors, err := s.resolveActors(ctx, req.GetListedActorLogins(), req.GetListedBotLogins(), credential, nil)
	if err != nil {
		return nil, err
	}
	watch, err := s.repo.CreateWatch(ctx, repository.CreateWatchInput{
		Name:                req.GetName(),
		ConnectionID:        connectionID,
		Repositories:        resolvedRepos,
		EventKinds:          req.GetEventKinds(),
		ActorScope:          actorScopeFromProto(req.GetActorScope()),
		ListedActors:        resolvedActors,
		PollIntervalSeconds: int(req.GetPollIntervalSeconds()),
		MaxAdmittedPerHour:  int(req.GetMaxAdmittedPerHour()),
	})
	if err != nil {
		return nil, mapWatchError(err, "create watch failed")
	}
	quiet := s.readQuietFlag(ctx)
	return s.watchToProto(watch, quiet), nil
}

func (s *Server) UpdateWatch(ctx context.Context, req *turingv1.UpdateWatchRequest) (*turingv1.Watch, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	existing, err := s.repo.GetWatch(ctx, req.GetWatchId())
	if err != nil {
		return nil, mapWatchError(err, "read watch failed")
	}
	credential, cleanup, err := s.openConnectionCredential(ctx, existing.ConnectionID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	existingRepos := make(map[string]repository.WatchRepository, len(existing.Repositories))
	for _, repo := range existing.Repositories {
		existingRepos[strings.ToLower(repo.DisplayName)] = repo
	}
	existingActors := make(map[string]repository.WatchActor, len(existing.ListedActors))
	for _, actor := range existing.ListedActors {
		existingActors[fmt.Sprintf("%t:%s", actor.IsBot, strings.ToLower(actor.Login))] = actor
	}

	resolvedRepos, err := s.resolveRepositories(ctx, req.GetRepositories(), credential, existingRepos)
	if err != nil {
		return nil, err
	}
	resolvedActors, err := s.resolveActors(ctx, req.GetListedActorLogins(), req.GetListedBotLogins(), credential, existingActors)
	if err != nil {
		return nil, err
	}

	watch, err := s.repo.UpdateWatch(ctx, existing.WatchID, repository.UpdateWatchInput{
		Name:                req.GetName(),
		Repositories:        resolvedRepos,
		EventKinds:          req.GetEventKinds(),
		ActorScope:          actorScopeFromProto(req.GetActorScope()),
		ListedActors:        resolvedActors,
		PollIntervalSeconds: int(req.GetPollIntervalSeconds()),
		MaxAdmittedPerHour:  int(req.GetMaxAdmittedPerHour()),
	})
	if err != nil {
		return nil, mapWatchError(err, "update watch failed")
	}
	s.CancelWatchPoll(watch.WatchID)
	s.hintAttention()
	return s.watchToProto(watch, s.readQuietFlag(ctx)), nil
}

func (s *Server) GetWatch(ctx context.Context, req *turingv1.GetWatchRequest) (*turingv1.Watch, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	watch, err := s.repo.GetWatch(ctx, req.GetWatchId())
	if err != nil {
		return nil, mapWatchError(err, "get watch failed")
	}
	return s.watchToProto(watch, s.readQuietFlag(ctx)), nil
}

func (s *Server) ListWatches(ctx context.Context, _ *turingv1.ListWatchesRequest) (*turingv1.ListWatchesResponse, error) {
	watches, err := s.repo.ListWatches(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list watches failed")
	}
	quiet := s.readQuietFlag(ctx)
	out := make([]*turingv1.Watch, 0, len(watches))
	for _, w := range watches {
		out = append(out, s.watchToProto(w, quiet))
	}
	return &turingv1.ListWatchesResponse{
		Watches:           out,
		AutoModeAvailable: s.opts.ProactiveAutoEnabled,
		QuietActive:       quiet,
	}, nil
}

func (s *Server) SetWatchEnabled(ctx context.Context, req *turingv1.SetWatchEnabledRequest) (*turingv1.Watch, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	watch, err := s.repo.SetWatchEnabled(ctx, req.GetWatchId(), req.GetEnabled())
	if err != nil {
		return nil, mapWatchError(err, "update watch failed")
	}
	s.CancelWatchPoll(watch.WatchID)
	s.hintAttention()
	return s.watchToProto(watch, s.readQuietFlag(ctx)), nil
}

func (s *Server) SetWatchMode(ctx context.Context, req *turingv1.SetWatchModeRequest) (*turingv1.Watch, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	mode := watchModeFromProto(req.GetMode())
	if mode == "" {
		return nil, status.Error(codes.InvalidArgument, "mode must be observe or auto")
	}
	watch, err := s.repo.SetWatchMode(ctx, req.GetWatchId(), mode, req.GetAutoAcknowledged())
	if err != nil {
		return nil, mapWatchError(err, "update watch mode failed")
	}
	return s.watchToProto(watch, s.readQuietFlag(ctx)), nil
}

func (s *Server) ResumeWatch(ctx context.Context, req *turingv1.ResumeWatchRequest) (*turingv1.Watch, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	watch, err := s.repo.ResumeWatch(ctx, req.GetWatchId())
	if err != nil {
		return nil, mapWatchError(err, "resume watch failed")
	}
	s.hintAttention()
	return s.watchToProto(watch, s.readQuietFlag(ctx)), nil
}

func (s *Server) DeleteWatch(ctx context.Context, req *turingv1.DeleteWatchRequest) (*turingv1.DeleteWatchResponse, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	if err := s.repo.BeginDeleteWatch(ctx, req.GetWatchId()); err != nil {
		return nil, mapWatchError(err, "delete watch failed")
	}
	s.CancelWatchPoll(req.GetWatchId())
	s.hintAttention()
	return &turingv1.DeleteWatchResponse{}, nil
}

func (s *Server) ListWatchProposals(ctx context.Context, req *turingv1.ListWatchProposalsRequest) (*turingv1.ListWatchProposalsResponse, error) {
	proposals, err := s.repo.ListWatchProposals(ctx, req.GetWatchId())
	if err != nil {
		return nil, status.Error(codes.Internal, "list watch proposals failed")
	}
	out := make([]*turingv1.WatchProposal, 0, len(proposals))
	for _, p := range proposals {
		out = append(out, proposalToProto(p))
	}
	return &turingv1.ListWatchProposalsResponse{Proposals: out}, nil
}

func (s *Server) GetWatchProposal(ctx context.Context, req *turingv1.GetWatchProposalRequest) (*turingv1.WatchProposal, error) {
	if req == nil || strings.TrimSpace(req.GetThreadId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "thread_id is required")
	}
	proposal, err := s.repo.GetWatchProposal(ctx, req.GetThreadId())
	if err != nil {
		return nil, mapWatchError(err, "get watch proposal failed")
	}
	return proposalToProto(proposal), nil
}

func (s *Server) AcceptWatchProposal(ctx context.Context, req *turingv1.AcceptWatchProposalRequest) (*turingv1.AcceptWatchProposalResponse, error) {
	if req == nil || strings.TrimSpace(req.GetThreadId()) == "" || strings.TrimSpace(req.GetExcerptRevision()) == "" {
		return nil, status.Error(codes.InvalidArgument, "thread_id and excerpt_revision are required")
	}
	accepted, err := s.repo.AcceptWatchProposal(ctx, repository.AcceptWatchProposalInput{
		ThreadID:        req.GetThreadId(),
		ExcerptRevision: req.GetExcerptRevision(),
		AutomationID:    req.GetAutomationId(),
		RunDefaults: repository.AutomationRunDefaults{
			AgentID:             "general_assistant",
			ModelProvider:       backendegress.LocalProvider,
			Model:               s.opts.LocalModel,
			ValidateRouting:     s.opts.ValidateRouting,
			ResolveCapabilities: s.opts.ResolveCapabilities,
		},
	})
	if err != nil {
		return nil, mapWatchError(err, "accept watch proposal failed")
	}
	s.publishFireEvents(accepted.SessionUpdatedEvent, accepted.QueuedEvent, accepted.RoutingEvents)
	s.dispatchPending(ctx, "accept watch proposal")
	s.hintAttention()
	return &turingv1.AcceptWatchProposalResponse{
		SessionId: accepted.SessionID,
		RunId:     accepted.RunID,
		JobId:     accepted.JobID,
	}, nil
}

func (s *Server) DismissWatchProposal(ctx context.Context, req *turingv1.DismissWatchProposalRequest) (*turingv1.DismissWatchProposalResponse, error) {
	if req == nil || strings.TrimSpace(req.GetThreadId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "thread_id is required")
	}
	if err := s.repo.DismissWatchProposal(ctx, req.GetThreadId()); err != nil {
		return nil, mapWatchError(err, "dismiss watch proposal failed")
	}
	s.hintAttention()
	return &turingv1.DismissWatchProposalResponse{}, nil
}

func (s *Server) ListWatchThreads(ctx context.Context, req *turingv1.ListWatchThreadsRequest) (*turingv1.ListWatchThreadsResponse, error) {
	if req == nil || strings.TrimSpace(req.GetWatchId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "watch_id is required")
	}
	if _, err := s.repo.GetWatch(ctx, req.GetWatchId()); err != nil {
		return nil, mapWatchError(err, "list watch threads failed")
	}
	threads, err := s.repo.ListWatchThreads(ctx, req.GetWatchId())
	if err != nil {
		return nil, status.Error(codes.Internal, "list watch threads failed")
	}
	out := make([]*turingv1.WatchThread, 0, len(threads))
	for _, t := range threads {
		out = append(out, threadToProto(t))
	}
	return &turingv1.ListWatchThreadsResponse{Threads: out}, nil
}

func (s *Server) RewatchThread(ctx context.Context, req *turingv1.RewatchThreadRequest) (*turingv1.WatchThread, error) {
	if req == nil || strings.TrimSpace(req.GetThreadId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "thread_id is required")
	}
	thread, err := s.repo.RewatchThread(ctx, req.GetThreadId())
	if err != nil {
		return nil, mapWatchError(err, "rewatch thread failed")
	}
	return threadToProto(thread), nil
}

func (s *Server) DetachWatchThreadSession(ctx context.Context, req *turingv1.DetachWatchThreadSessionRequest) (*turingv1.DetachWatchThreadSessionResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	if err := s.repo.DetachWatchThreadSession(ctx, req.GetSessionId()); err != nil {
		return nil, mapWatchError(err, "detach thread session failed")
	}
	return &turingv1.DetachWatchThreadSessionResponse{}, nil
}

// --- Save-time GitHub numeric ID resolution (no DB transaction held) ---

func (s *Server) openConnectionCredential(ctx context.Context, connectionID string) ([]byte, func(), error) {
	sealed, err := s.repo.GetSealedGitHubCredential(ctx, connectionID)
	if err != nil {
		if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
			return nil, nil, status.Error(codes.FailedPrecondition, "GitHub connection is unavailable")
		}
		return nil, nil, status.Error(codes.Internal, "read GitHub connection failed")
	}
	if s.sealer == nil || !s.sealer.SealedWithThisKey(sealed.Ciphertext) {
		return nil, nil, status.Error(codes.FailedPrecondition, "GitHub connection credential is unreadable")
	}
	credential, err := s.sealer.Open(sealed.Ciphertext, []byte(connectionID))
	if err != nil {
		return nil, nil, status.Error(codes.FailedPrecondition, "GitHub connection credential is unreadable")
	}
	cleanup := func() {
		for i := range credential {
			credential[i] = 0
		}
	}
	return credential, cleanup, nil
}

func (s *Server) resolveRepositories(
	ctx context.Context,
	inputs []string,
	credential []byte,
	existing map[string]repository.WatchRepository,
) ([]repository.WatchRepository, error) {
	if len(inputs) == 0 {
		return nil, status.Error(codes.InvalidArgument, "at least one repository is required")
	}
	if len(inputs) > repository.MaxWatchRepositories {
		return nil, status.Error(codes.InvalidArgument, "a watch may follow at most 10 repositories")
	}
	seenIDs := make(map[int64]struct{}, len(inputs))
	resolved := make([]repository.WatchRepository, 0, len(inputs))
	for i, raw := range inputs {
		name := strings.TrimSpace(raw)
		if !repository.ValidateGitHubFullName(name) {
			return nil, status.Error(codes.InvalidArgument, "repository must be in valid owner/repo form")
		}
		var repo repository.WatchRepository
		if existing != nil {
			if kept, ok := existing[strings.ToLower(name)]; ok {
				repo = kept
				repo.Position = i
			}
		}
		if repo.RepoID == 0 {
			lookedUp, err := s.lookupGitHubRepository(ctx, name, credential)
			if err != nil {
				return nil, err
			}
			repo = lookedUp
			repo.Position = i
		}
		if _, dup := seenIDs[repo.RepoID]; dup {
			return nil, status.Error(codes.InvalidArgument, "duplicate repository in watch scope")
		}
		seenIDs[repo.RepoID] = struct{}{}
		resolved = append(resolved, repo)
	}
	return resolved, nil
}

func (s *Server) lookupGitHubRepository(ctx context.Context, fullName string, credential []byte) (repository.WatchRepository, error) {
	owner, repo, _ := strings.Cut(fullName, "/")
	reqURL := repository.GitHubIntegrationEndpoint + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
	reqCtx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
	if err != nil {
		return repository.WatchRepository{}, status.Error(codes.InvalidArgument, "repository lookup request invalid")
	}
	setGitHubHeaders(req, credential, "")
	resp, err := s.lookupHTTPClient().Do(req)
	if err != nil {
		return repository.WatchRepository{}, status.Error(codes.FailedPrecondition, "could not resolve repository with GitHub")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return repository.WatchRepository{}, status.Errorf(codes.FailedPrecondition, "GitHub repository lookup returned HTTP %d", resp.StatusCode)
	}
	payload, err := boundedjson.DecodeValue[struct {
		ID       int64  `json:"id"`
		FullName string `json:"full_name"`
	}](resp.Body, maxLookupResponseBytes)
	if err != nil || payload.ID <= 0 || !repository.ValidateGitHubFullName(payload.FullName) {
		return repository.WatchRepository{}, status.Error(codes.FailedPrecondition, "GitHub repository lookup returned an invalid response")
	}
	if len(credential) > 0 && strings.Contains(payload.FullName, string(credential)) {
		return repository.WatchRepository{}, status.Error(codes.FailedPrecondition, "GitHub repository lookup returned an invalid repository name")
	}
	return repository.WatchRepository{RepoID: payload.ID, DisplayName: payload.FullName}, nil
}

func (s *Server) resolveActors(
	ctx context.Context,
	actorLogins []string,
	botLogins []string,
	credential []byte,
	existing map[string]repository.WatchActor,
) ([]repository.WatchActor, error) {
	if len(actorLogins)+len(botLogins) > repository.MaxWatchListedActors {
		return nil, status.Error(codes.InvalidArgument, "too many listed actors")
	}
	seenIDs := map[int64]struct{}{}
	var out []repository.WatchActor
	resolveBatch := func(logins []string, isBot bool) error {
		for _, raw := range logins {
			login := strings.TrimSpace(raw)
			if login == "" {
				continue
			}
			if !isValidGitHubLogin(login) {
				return status.Error(codes.InvalidArgument, "GitHub actor login is invalid")
			}
			var actor repository.WatchActor
			if existing != nil {
				if kept, ok := existing[fmt.Sprintf("%t:%s", isBot, strings.ToLower(login))]; ok {
					actor = kept
				}
			}
			if actor.UserID == 0 {
				lookedUp, err := s.lookupGitHubUser(ctx, login, isBot, credential)
				if err != nil {
					return err
				}
				actor = lookedUp
			}
			if _, dup := seenIDs[actor.UserID]; dup {
				continue
			}
			seenIDs[actor.UserID] = struct{}{}
			out = append(out, actor)
		}
		return nil
	}
	if err := resolveBatch(actorLogins, false); err != nil {
		return nil, err
	}
	if err := resolveBatch(botLogins, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Server) lookupGitHubUser(ctx context.Context, login string, isBot bool, credential []byte) (repository.WatchActor, error) {
	reqURL := repository.GitHubIntegrationEndpoint + "/users/" + url.PathEscape(login)
	reqCtx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
	if err != nil {
		return repository.WatchActor{}, status.Error(codes.InvalidArgument, "actor lookup request invalid")
	}
	setGitHubHeaders(req, credential, "")
	resp, err := s.lookupHTTPClient().Do(req)
	if err != nil {
		return repository.WatchActor{}, status.Error(codes.FailedPrecondition, "could not resolve GitHub actor")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return repository.WatchActor{}, status.Errorf(codes.FailedPrecondition, "GitHub actor lookup returned HTTP %d", resp.StatusCode)
	}
	payload, err := boundedjson.DecodeValue[struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Type  string `json:"type"`
	}](resp.Body, maxLookupResponseBytes)
	if err != nil || payload.ID <= 0 || strings.TrimSpace(payload.Login) == "" {
		return repository.WatchActor{}, status.Error(codes.FailedPrecondition, "GitHub actor lookup returned an invalid response")
	}
	if len(credential) > 0 && strings.Contains(payload.Login, string(credential)) {
		return repository.WatchActor{}, status.Error(codes.FailedPrecondition, "GitHub actor lookup returned an invalid login")
	}
	return repository.WatchActor{
		UserID: payload.ID,
		Login:  payload.Login,
		IsBot:  isBot || strings.EqualFold(payload.Type, "Bot"),
	}, nil
}

func isValidGitHubLogin(login string) bool {
	if login == "" || len(login) > 64 {
		return false
	}
	trimmed := strings.TrimSuffix(login, "[bot]")
	if trimmed == "" || len(trimmed) > 39 {
		return false
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		valid := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-'
		if !valid {
			return false
		}
	}
	return true
}

func (s *Server) lookupHTTPClient() *http.Client {
	if client := s.getHTTPClient(); client != nil {
		return backendegress.NoRedirectClient(client)
	}
	return backendegress.NoRedirectClient(&http.Client{
		Transport: s.newSafeTransport(),
		Timeout:   lookupTimeout,
	})
}

func (s *Server) newSafeTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	lookupIP := s.opts.LookupIP
	return &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: requestHeaderTimeout,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			resolved, err := backendegress.ResolvePublicAddress(ctx, address, lookupIP)
			if err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, resolved)
		},
	}
}

func setGitHubHeaders(req *http.Request, credential []byte, etag string) {
	req.Header.Set("Authorization", "Bearer "+string(credential))
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
}

func (s *Server) readQuietFlag(ctx context.Context) bool {
	setting, err := s.repo.GetUnattendedQuiet(ctx)
	if err != nil {
		return true
	}
	return setting.Quiet || setting.Unavailable
}

// --- Protobuf conversions & error mapping ---

func (s *Server) watchToProto(w repository.Watch, quiet bool) *turingv1.Watch {
	effectiveMode := watchModeToProto(w.Mode)
	if !s.opts.ProactiveAutoEnabled {
		effectiveMode = turingv1.WatchMode_WATCH_MODE_OBSERVE
	}
	repos := make([]*turingv1.WatchRepository, 0, len(w.Repositories))
	for _, r := range w.Repositories {
		repos = append(repos, &turingv1.WatchRepository{
			RepoId:      r.RepoID,
			DisplayName: r.DisplayName,
			AddedAt:     parseProtoTime(r.AddedAt),
		})
	}
	actors := make([]*turingv1.WatchActor, 0, len(w.ListedActors))
	for _, a := range w.ListedActors {
		actors = append(actors, &turingv1.WatchActor{
			UserId: a.UserID,
			Login:  a.Login,
			IsBot:  a.IsBot,
		})
	}
	streams := make([]*turingv1.WatchStreamStatus, 0, len(w.Streams))
	anyError := false
	anyBacklog := false
	for _, st := range w.Streams {
		if st.FailedPolls >= repository.WatchFailureThreshold {
			anyError = true
		}
		if st.InBacklog {
			anyBacklog = true
		}
		streams = append(streams, &turingv1.WatchStreamStatus{
			RepoId:            st.RepoID,
			Stream:            st.Stream,
			Since:             parseProtoTime(st.Since),
			FailedPolls:       int32(st.FailedPolls),
			AccessFailures:    int32(st.AccessFailures),
			ConsecutiveBehind: int32(st.ConsecutiveBehind),
			InBacklog:         st.InBacklog,
			LastStatusCode:    int32(st.LastStatusCode),
			LastSkippedFrom:   st.LastSkippedFrom,
			LastSkippedTo:     st.LastSkippedTo,
			BehindPollsTotal:  st.BehindPollsTotal,
		})
	}
	var watchStatus turingv1.WatchStatus
	switch {
	case w.Suspended:
		watchStatus = turingv1.WatchStatus_WATCH_STATUS_SUSPENDED
	case !w.Enabled || quiet:
		watchStatus = turingv1.WatchStatus_WATCH_STATUS_PAUSED
	case anyError:
		watchStatus = turingv1.WatchStatus_WATCH_STATUS_ERROR
	case anyBacklog:
		watchStatus = turingv1.WatchStatus_WATCH_STATUS_BACKLOG
	default:
		watchStatus = turingv1.WatchStatus_WATCH_STATUS_HEALTHY
	}
	return &turingv1.Watch{
		WatchId:               w.WatchID,
		Name:                  w.Name,
		ConnectionId:          w.ConnectionID,
		Enabled:               w.Enabled,
		Mode:                  watchModeToProto(w.Mode),
		EffectiveMode:         effectiveMode,
		ActorScope:            actorScopeToProto(w.ActorScope),
		EventKinds:            append([]string(nil), w.EventKinds...),
		Repositories:          repos,
		ListedActors:          actors,
		PollIntervalSeconds:   int32(w.PollIntervalSeconds),
		MaxAdmittedPerHour:    int32(w.MaxAdmittedPerHour),
		ExcerptBytes:          w.ExcerptBytes,
		Status:                watchStatus,
		Suspended:             w.Suspended,
		SuspendedCause:        w.SuspendedCause,
		SuspendedAt:           parseProtoTime(w.SuspendedAt),
		QuietHeld:             w.Enabled && !w.Suspended && quiet,
		StaleSkippedCount:     w.StaleSkippedCount,
		MalformedSkippedCount: w.MalformedSkippedCount,
		Streams:               streams,
		EnabledAt:             parseProtoTime(w.EnabledAt),
		CreatedAt:             parseProtoTime(w.CreatedAt),
		UpdatedAt:             parseProtoTime(w.UpdatedAt),
	}
}

func proposalToProto(p repository.WatchProposal) *turingv1.WatchProposal {
	matches := make([]*turingv1.WatchProposalMatch, 0, len(p.Matches))
	for _, m := range p.Matches {
		tools := make([]*turingv1.AutomationTool, 0, len(m.AllowedTools))
		for _, t := range m.AllowedTools {
			tools = append(tools, &turingv1.AutomationTool{ServerName: t.ServerName, ToolName: t.ToolName})
		}
		matches = append(matches, &turingv1.WatchProposalMatch{
			AutomationId:      m.AutomationID,
			AutomationName:    m.AutomationName,
			AllowedTools:      tools,
			Startable:         m.Startable,
			UnstartableReason: m.UnstartableReason,
		})
	}
	return &turingv1.WatchProposal{
		ThreadId:        p.ThreadID,
		WatchId:         p.WatchID,
		WatchName:       p.WatchName,
		RepoId:          p.RepoID,
		Repository:      p.Repository,
		IssueNumber:     int32(p.IssueNumber),
		EventId:         p.EventID,
		EventKind:       p.EventKind,
		AuthorLogin:     p.AuthorLogin,
		AuthorIsBot:     p.AuthorIsBot,
		Labels:          append([]string(nil), p.Labels...),
		Excerpt:         p.Excerpt,
		ExcerptRevision: p.ExcerptRevision,
		ObserveOnly:     p.ObserveOnly,
		Status:          p.Status,
		Reason:          p.Reason,
		SessionId:       p.SessionID,
		Matches:         matches,
		OpenedAt:        parseProtoTime(p.OpenedAt),
		DismissedAt:     parseProtoTime(p.DismissedAt),
	}
}

func threadToProto(t repository.WatchThread) *turingv1.WatchThread {
	return &turingv1.WatchThread{
		ThreadId:          t.ThreadID,
		WatchId:           t.WatchID,
		RepoId:            t.RepoID,
		Repository:        t.RepoDisplayName,
		IssueNumber:       int32(t.IssueNumber),
		SessionId:         t.SessionID,
		ProposalStatus:    t.ProposalStatus,
		DismissedAt:       parseProtoTime(t.DismissedAt),
		DismissGeneration: t.DismissGeneration,
		UpdatedAt:         parseProtoTime(t.UpdatedAt),
	}
}

func actorScopeFromProto(scope turingv1.WatchActorScope) string {
	switch scope {
	case turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE:
		return repository.WatchActorScopeAnyone
	default:
		return repository.WatchActorScopeListed
	}
}

func actorScopeToProto(scope string) turingv1.WatchActorScope {
	switch scope {
	case repository.WatchActorScopeAnyone:
		return turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_ANYONE
	default:
		return turingv1.WatchActorScope_WATCH_ACTOR_SCOPE_LISTED
	}
}

func watchModeFromProto(mode turingv1.WatchMode) string {
	switch mode {
	case turingv1.WatchMode_WATCH_MODE_OBSERVE:
		return repository.WatchModeObserve
	case turingv1.WatchMode_WATCH_MODE_AUTO:
		return repository.WatchModeAuto
	default:
		return ""
	}
}

func watchModeToProto(mode string) turingv1.WatchMode {
	switch mode {
	case repository.WatchModeAuto:
		return turingv1.WatchMode_WATCH_MODE_AUTO
	default:
		return turingv1.WatchMode_WATCH_MODE_OBSERVE
	}
}

func parseProtoTime(value string) *timestamppb.Timestamp {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed)
}

func mapWatchError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrWatchNotFound), errors.Is(err, repository.ErrWatchThreadNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrWatchNameTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrWatchNameEmpty),
		errors.Is(err, repository.ErrWatchNameTooLong),
		errors.Is(err, repository.ErrWatchConnectionRequired),
		errors.Is(err, repository.ErrWatchRepositoriesRequired),
		errors.Is(err, repository.ErrWatchTooManyRepositories),
		errors.Is(err, repository.ErrWatchDuplicateRepository),
		errors.Is(err, repository.ErrWatchRepositoryInvalid),
		errors.Is(err, repository.ErrWatchEventKindsInvalid),
		errors.Is(err, repository.ErrWatchActorScopeInvalid),
		errors.Is(err, repository.ErrWatchTooManyActors),
		errors.Is(err, repository.ErrWatchPollIntervalInvalid),
		errors.Is(err, repository.ErrWatchRateCapInvalid),
		errors.Is(err, repository.ErrWatchModeInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrWatchAutoDisabled),
		errors.Is(err, repository.ErrWatchAutoRequiresAck),
		errors.Is(err, repository.ErrWatchAutoRequiresListed),
		errors.Is(err, repository.ErrWatchNotSuspended),
		errors.Is(err, repository.ErrWatchDeleting),
		errors.Is(err, repository.ErrWatchProposalNotOpen),
		errors.Is(err, repository.ErrWatchProposalStaleRevision),
		errors.Is(err, repository.ErrWatchProposalAutomationBad),
		errors.Is(err, repository.ErrWatchProposalUnconfinedTool),
		errors.Is(err, repository.ErrWatchThreadLocalOnly):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		if _, ok := status.FromError(err); ok {
			return err
		}
		return status.Error(codes.Internal, fallback)
	}
}
