package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"sort"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	agentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/agents"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	turingv1.UnimplementedChatServiceServer
	repo        *repository.Repository
	bus         *events.Bus
	runtime     runtimeDispatcher
	ollamaModel string
	openAIModel string
	// afterRunStateReadForCancel is the barrier the disconnect version-race
	// regression installs, at the exact point between reading the run's version
	// and guarding the cancellation with it. It is nil in production.
	//
	// It lives on the server rather than on the package so two harnesses in one
	// test binary cannot install it over each other, and so a forgotten restore
	// cannot leak into an unrelated test. Written by the test that owns this
	// server before it triggers the path, and read from whatever goroutine runs
	// it — an ordering the test establishes, not one this field enforces.
	afterRunStateReadForCancel  func(runID string)
	egress                      EgressConfig
	now                         func() time.Time
	nonce                       func() (string, error)
	integrationEndpointResolver func(context.Context, []string) ([]repository.IntegrationEndpointEgress, error)
	webDestinationResolver      func(context.Context, []string) ([]repository.WebEgressDestination, error)
	webhookEndpointResolver     func(context.Context, []string) ([]repository.WebhookEndpointEgress, error)
	team                        teamRosterSource
	deferredMCPResultsEnabled   bool
}

type runtimeDispatcher interface {
	DispatchPending(context.Context) error
	CancelRun(context.Context, string, string)
	ValidateRouting(context.Context, repository.RoutingRequirements) error
	RefreshPendingRoutingState(context.Context, string) error
	RoutableDefaultModel(string, string) string
}

type capabilityResolver interface {
	ResolveRouteCapabilities(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
}

type localEngineModelResolver interface {
	RoutableDefaultModelForEngine(provider string, localEngineID string, configured string) string
}

func requestLocalEngineID(raw string, modelProvider string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if err := backendegress.ValidateLocalEngineID(raw); err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}
	if modelProvider == "openai_compatible" {
		return "", status.Error(codes.InvalidArgument, "local_engine_id cannot be used with a remote model provider")
	}
	return raw, nil
}

func requestModalities(values []turingv1.ModelModality) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	if len(values) > 8 {
		return nil, status.Error(codes.InvalidArgument, "too many required_modalities entries")
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		name, err := agentsvc.ModalityFromProto(value)
		if err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, nil
}

func New(repo *repository.Repository, bus *events.Bus, runtimeServer runtimeDispatcher, ollamaModel string, openAIModel string) *Server {
	return NewWithEgressConfig(repo, bus, runtimeServer, ollamaModel, openAIModel, EgressConfig{})
}

func NewWithEgressConfig(repo *repository.Repository, bus *events.Bus, runtimeServer runtimeDispatcher, ollamaModel string, openAIModel string, egressConfig EgressConfig) *Server {
	return &Server{
		repo: repo, bus: bus, runtime: runtimeServer,
		ollamaModel: ollamaModel, openAIModel: openAIModel,
		egress: egressConfig, now: time.Now, nonce: backendegress.NewChallengeNonce,
		integrationEndpointResolver: repo.IntegrationEndpointsForTools,
		webhookEndpointResolver:     repo.WebhookEndpointsForTools,
	}
}

// SetWebEgressResolver wires the orchestrator-owned web destination resolver
// used when preparing and validating per-run remote egress consent.
func (s *Server) SetWebEgressResolver(resolver func(context.Context, []string) ([]repository.WebEgressDestination, error)) {
	s.webDestinationResolver = resolver
}

func (s *Server) SendMessage(req *turingv1.SendMessageRequest, stream turingv1.ChatService_SendMessageServer) error {
	ctx, cancel := context.WithCancel(stream.Context())
	defer cancel()
	if req == nil {
		return status.Error(codes.InvalidArgument, "request is required")
	}
	if req.SessionId == "" {
		return status.Error(codes.InvalidArgument, "session_id is required")
	}
	attachmentIDs, err := requestAttachmentIDs(req.GetAttachmentIds())
	if err != nil {
		return err
	}
	if req.Content == "" && len(attachmentIDs) == 0 {
		return status.Error(codes.InvalidArgument, "content is required")
	}
	if err := requestContentType(req.ContentType); err != nil {
		return err
	}
	requestedTools, err := requestTools(req.GetRequestedTools())
	if err != nil {
		return err
	}
	if consent := req.GetRemoteEgressConsent(); consent != nil {
		if err := validateRemoteSendBounds(req, requestedTools); err != nil {
			return err
		}
		if len(consent.GetChallenge()) > maxEgressChallengeBytes*2 ||
			len(consent.GetAcknowledgedDataCategories()) > int(turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES) {
			return status.Error(codes.InvalidArgument, "remote egress consent is too large")
		}
	}
	if req.GetRequiredContextTokens() < 0 {
		return status.Error(codes.InvalidArgument, "required_context_tokens must be non-negative")
	}
	if req.GetRequiredMaxOutputTokens() < 0 {
		return status.Error(codes.InvalidArgument, "required_max_output_tokens must be non-negative")
	}
	requiredModalities, err := requestModalities(req.GetRequiredModalities())
	if err != nil {
		return err
	}
	reasoningEffort, err := agentsvc.ReasoningEffortFromProto(req.GetReasoningEffort())
	if err != nil {
		return err
	}
	if req.GetMinimumWorkerMaxConcurrentRuns() < 0 {
		return status.Error(codes.InvalidArgument, "minimum_worker_max_concurrent_runs must be non-negative")
	}
	agentID, err := requestAgentID(req.AgentId)
	if err != nil {
		return err
	}
	modelProvider, err := requestModelProvider(req.ModelProvider)
	if err != nil {
		return err
	}
	localEngineID, err := requestLocalEngineID(req.GetLocalEngineId(), modelProvider)
	if err != nil {
		return err
	}
	withdrawalState, err := s.repo.SessionWithdrawalState(ctx, req.SessionId)
	if err != nil {
		return mapSessionError(ctx, err)
	}
	if !withdrawalState.Active {
		return mapSessionError(ctx, repository.ErrSessionDeleting)
	}
	if withdrawalState.Kind != "chat" {
		return mapSessionError(ctx, repository.ErrDelegationSessionReadOnly)
	}
	if modelProvider == backendegress.LocalProvider && localEngineID == "" {
		sessionEngine, engineErr := s.repo.GetSessionLocalEngine(ctx, req.SessionId)
		if engineErr != nil {
			return mapSessionError(ctx, engineErr)
		}
		localEngineID = sessionEngine
	}
	model := req.Model
	executionModel := model
	if executionModel == "" {
		configured := s.ollamaModel
		if modelProvider == "openai_compatible" {
			configured = s.openAIModel
		}
		model = configured
		executionModel = configured
		if s.runtime != nil {
			if resolver, ok := s.runtime.(localEngineModelResolver); ok && localEngineID != "" {
				executionModel = resolver.RoutableDefaultModelForEngine(modelProvider, localEngineID, configured)
			} else {
				executionModel = s.runtime.RoutableDefaultModel(modelProvider, configured)
			}
		}
	}
	ch, unsubscribe := s.bus.Subscribe(req.SessionId)
	defer unsubscribe()
	input := repository.EnqueueUserMessageInput{
		SessionID:                      req.SessionId,
		Content:                        req.Content,
		ContentType:                    "text",
		AgentID:                        agentID,
		ModelProvider:                  modelProvider,
		LocalEngineID:                  localEngineID,
		RequestedLocalEngineID:         req.GetLocalEngineId(),
		Model:                          model,
		RequestedModel:                 req.GetModel(),
		ExecutionModel:                 executionModel,
		IdempotencyKey:                 req.IdempotencyKey,
		RequestedTools:                 requestedTools,
		RequiredContextTokens:          int(req.GetRequiredContextTokens()),
		RequiredMaxOutputTokens:        int(req.GetRequiredMaxOutputTokens()),
		RequiredModalities:             requiredModalities,
		ReasoningEffort:                reasoningEffort,
		MinimumWorkerMaxConcurrentRuns: int(req.GetMinimumWorkerMaxConcurrentRuns()),
		MemoryControl:                  memoryControlFromProto(req.GetMemoryControl()),
		AttachmentIDs:                  attachmentIDs,
	}
	if s.runtime != nil {
		input.ValidateRouting = s.runtime.ValidateRouting
		if resolver, ok := s.runtime.(capabilityResolver); ok {
			input.ResolveCapabilities = resolver.ResolveRouteCapabilities
		}
		if modelResolver, ok := s.runtime.(localEngineModelResolver); ok {
			input.ResolveLocalModel = func(engineID, configured string) string {
				return modelResolver.RoutableDefaultModelForEngine(backendegress.LocalProvider, engineID, configured)
			}
		}
		if harnessResolver, ok := s.runtime.(harnessRemoteEndpointHostResolver); ok {
			input.ResolveHarnessRemoteEndpointHost = harnessResolver.HarnessRemoteEndpointHost
		}
	}
	if input.TeamRoster, input.TeamContinuation, input.DeferredMCPAllowed, err = s.teamRosterFor(ctx, input); err != nil {
		return err
	}
	replayed, foundReplay, err := s.applyRemoteEgress(ctx, req, &input)
	if err != nil {
		return err
	}
	var enqueued repository.EnqueueUserMessageResult
	if foundReplay {
		enqueued = replayed
	} else {
		enqueued, err = s.repo.EnqueueUserMessage(ctx, input)
		if err != nil {
			return mapEnqueueError(ctx, err)
		}
	}
	if !enqueued.Replayed {
		s.bus.Publish(events.FromRepositoryEvent(enqueued.SessionUpdatedEvent))
	}
	queuedEvent := enqueued.QueuedEvent
	if !enqueued.Replayed {
		s.bus.Publish(events.FromRepositoryEvent(queuedEvent))
	}
	// Published alongside the queued event so a subscriber that is not this
	// stream — a second window on the same conversation — still learns that
	// the message left the machine. Replay would eventually deliver them, but
	// only after a poll, and "you were told late" is not much better than "you
	// were not told".
	if !enqueued.Replayed {
		for _, event := range enqueued.RoutingEvents {
			s.bus.Publish(events.FromRepositoryEvent(event))
		}
	}
	cancelRunOnClientDisconnect := req.IdempotencyKey == ""
	if err := stream.Send(&turingv1.ChatStreamEvent{
		SessionId: req.SessionId,
		RunId:     enqueued.RunID,
		TraceId:   enqueued.TraceID,
		Sequence:  queuedEvent.Sequence,
		Event: &turingv1.ChatStreamEvent_RunQueued{RunQueued: &turingv1.RunQueued{
			RunId:    enqueued.RunID,
			JobId:    enqueued.JobID,
			TraceId:  enqueued.TraceID,
			RunState: s.queuedRunState(ctx, req.SessionId, enqueued),
		}},
	}); err != nil {
		if req.IdempotencyKey != "" {
			if dispatchErr := s.dispatchEnqueued(ctx, enqueued, cancelRunOnClientDisconnect); dispatchErr != nil {
				return dispatchErr
			}
		}
		if cancelRunOnClientDisconnect {
			s.cancelRunIfClientCancelled(ctx, enqueued.RunID)
		}
		return err
	}
	if err := s.dispatchEnqueued(ctx, enqueued, cancelRunOnClientDisconnect); err != nil {
		return err
	}
	lastSent := queuedEvent.Sequence
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			if cancelRunOnClientDisconnect {
				s.cancelRun(enqueued.RunID)
			}
			return status.Error(codes.Canceled, "client cancelled stream")
		case event, ok := <-ch:
			if !ok {
				return nil
			}
			if event.Type == "session.deleted" {
				return nil
			}
			done, err := s.streamAvailableEvents(ctx, req.SessionId, enqueued.RunID, &lastSent, cancelRunOnClientDisconnect, stream)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		case <-ticker.C:
			done, err := s.streamAvailableEvents(ctx, req.SessionId, enqueued.RunID, &lastSent, cancelRunOnClientDisconnect, stream)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		}
	}
}

// queuedRunState is the committed snapshot the queued event carries.
//
// This send exists because the initiating client is the one subscriber that
// never receives the bus copy of its own queued event: the stream starts with
// that sequence already marked sent. Without the state here, the client that
// sent the message would be the only one that never learns the run's first
// version, and its reconciliation would start from whatever moved the run next.
//
// A replayed idempotent enqueue carries no payload — the durable event was
// written by the original call — so the snapshot is read back from the event
// itself rather than from the run as it stands now. That is the difference
// between answering a retry with "this is the queued event you are replaying"
// and answering it with a state that contradicts the message it is attached to.
func (s *Server) queuedRunState(ctx context.Context, sessionID string, enqueued repository.EnqueueUserMessageResult) *turingv1.RunState {
	payloadJSON := enqueued.QueuedEvent.PayloadJSON
	if payloadJSON == "" && enqueued.QueuedEvent.Sequence > 0 {
		replayed, _, err := s.repo.ReplayEvents(ctx, sessionID, enqueued.QueuedEvent.Sequence-1, 1)
		if err == nil && len(replayed) == 1 &&
			replayed[0].Sequence == enqueued.QueuedEvent.Sequence &&
			replayed[0].Type == enqueued.QueuedEvent.Type &&
			replayed[0].RunID.Valid && replayed[0].RunID.String == enqueued.RunID {
			payloadJSON = replayed[0].PayloadJSON
		}
	}
	return events.Decode(enqueued.QueuedEvent.Type, enqueued.RunID, payloadJSON).RunState
}

func (s *Server) dispatchEnqueued(ctx context.Context, enqueued repository.EnqueueUserMessageResult, cancelRunOnFailure bool) error {
	if enqueued.Replayed {
		replayCtx, replayCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		run, err := s.repo.GetRun(replayCtx, enqueued.RunID)
		replayCancel()
		if err != nil {
			if ctx.Err() != nil {
				return status.Error(codes.Canceled, "client cancelled stream")
			}
			return status.Error(codes.Internal, "get replayed run failed")
		}
		if run.Status != "queued" {
			return nil
		}
	}
	return s.dispatchPending(ctx, enqueued.RunID, cancelRunOnFailure)
}

func (s *Server) dispatchPending(ctx context.Context, runID string, cancelRunOnFailure bool) error {
	if s.runtime == nil {
		return nil
	}
	if err := s.runtime.DispatchPending(context.WithoutCancel(ctx)); err != nil {
		if cancelRunOnFailure {
			s.cancelRun(runID)
		}
		if ctx.Err() != nil {
			return status.Error(codes.Canceled, "client cancelled stream")
		}
		return status.Error(codes.Internal, "dispatch pending job failed")
	}
	if err := s.runtime.RefreshPendingRoutingState(context.WithoutCancel(ctx), "message enqueued"); err != nil {
		log.Printf("refresh pending routing state for run %s: %v", runID, err)
	}
	return nil
}

func (s *Server) streamAvailableEvents(ctx context.Context, sessionID string, runID string, lastSent *int64, cancelRunOnClientDisconnect bool, stream turingv1.ChatService_SendMessageServer) (bool, error) {
	const replayLimit = 500
	for {
		replayed, _, err := s.repo.ReplayEvents(ctx, sessionID, *lastSent, replayLimit)
		if err != nil {
			if ctx.Err() != nil {
				if cancelRunOnClientDisconnect {
					s.cancelRun(runID)
				}
				return false, status.Error(codes.Canceled, "client cancelled stream")
			}
			if errors.Is(err, repository.ErrSessionNotFound) {
				return true, nil
			}
			return false, status.Error(codes.Internal, "replay events failed")
		}
		if len(replayed) == 0 {
			return false, nil
		}
		for _, event := range replayed {
			if event.Sequence > *lastSent {
				*lastSent = event.Sequence
			}
			if !event.RunID.Valid || event.RunID.String != runID {
				continue
			}
			if err := stream.Send(mapChatEvent(events.FromRepositoryEvent(event))); err != nil {
				if cancelRunOnClientDisconnect {
					s.cancelRunIfClientCancelled(ctx, runID)
				}
				return false, err
			}
			if isTerminalEvent(event.Type) {
				return true, nil
			}
		}
		if len(replayed) < replayLimit {
			return false, nil
		}
	}
}

func requestAgentID(agentID turingv1.AgentId) (string, error) {
	switch agentID {
	case turingv1.AgentId_AGENT_ID_UNSPECIFIED, turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT:
		return "general_assistant", nil
	default:
		return "", status.Errorf(codes.InvalidArgument, "agent_id %d is unsupported", agentID)
	}
}

func requestTools(requested []string) ([]string, error) {
	unique := make(map[string]struct{}, len(requested))
	for _, value := range requested {
		value = strings.TrimSpace(value)
		parts := strings.Split(value, "/")
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return nil, status.Error(codes.InvalidArgument, "requested_tools entries must use server/tool")
		}
		unique[strings.TrimSpace(parts[0])+"/"+strings.TrimSpace(parts[1])] = struct{}{}
	}
	tools := make([]string, 0, len(unique))
	for tool := range unique {
		tools = append(tools, tool)
	}
	sort.Strings(tools)
	return tools, nil
}

func requestAttachmentIDs(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > attachmentstore.MaxAttachmentsPerMessage {
		return nil, status.Error(codes.InvalidArgument, "too many attachment_ids entries")
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, entry := range raw {
		id := strings.TrimSpace(entry)
		if id == "" || len(id) > maxEgressIDBytes {
			return nil, status.Error(codes.InvalidArgument, "attachment_id is invalid")
		}
		if _, dup := seen[id]; dup {
			return nil, status.Error(codes.InvalidArgument, "duplicate attachment_id")
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func requestModelProvider(provider turingv1.ModelProvider) (string, error) {
	switch provider {
	case turingv1.ModelProvider_MODEL_PROVIDER_UNSPECIFIED, turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA:
		return backendegress.LocalProvider, nil
	case turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE:
		return "openai_compatible", nil
	default:
		return "", status.Error(codes.InvalidArgument, "model_provider is unsupported")
	}
}

func requestContentType(contentType string) error {
	if contentType == "" || contentType == "text" {
		return nil
	}
	return status.Error(codes.InvalidArgument, "content_type is unsupported")
}

// runStateChangedEventType is the durable projection a transition appends when
// it has no lifecycle event of its own. It is deliberately absent from
// isTerminalEvent below: entering recovery is news, not an ending, and treating
// it as terminal would close a stream on a run that is still going.
const runStateChangedEventType = "agent.run.state_changed"

// isTerminalEvent asks the shared canonical name rather than the stored string,
// for the same reason the payload allowlist does: a row that a client is told
// is a completion has to end that client's stream, whichever spelling of the
// type the row happens to hold.
func isTerminalEvent(eventType string) bool {
	switch events.CanonicalType(eventType) {
	case "agent.run.completed", "agent.run.failed", "agent.run.cancelled":
		return true
	default:
		return false
	}
}

func mapSessionError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return status.Error(codes.Canceled, "client cancelled stream")
	}
	if errors.Is(err, repository.ErrSessionDeleting) {
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	}
	if errors.Is(err, repository.ErrDelegationSessionReadOnly) {
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	}
	if errors.Is(err, sql.ErrNoRows) ||
		errors.Is(err, repository.ErrSessionNotFound) {
		return status.Error(codes.NotFound, "session not found")
	}
	return status.Error(codes.Internal, "get session failed")
}

func mapEnqueueError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return status.Error(codes.Canceled, "client cancelled stream")
	}
	if errors.Is(err, repository.ErrIdempotencyConflict) {
		return status.Error(codes.AlreadyExists, "idempotency key was already used for a different request")
	}
	if errors.Is(err, repository.ErrEgressChallengeAlreadyUsed) {
		return status.Error(codes.AlreadyExists, "remote egress challenge was already used")
	}
	if errors.Is(err, repository.ErrEgressSkillSnapshotChanged) {
		return status.Error(codes.FailedPrecondition, "the skill snapshot changed since consent was prepared; prepare the send again")
	}
	// Checked before the generic invalidity below, because this sentinel wraps
	// it: the wider arm would swallow every vault edit into "invalid decision"
	// and leave the user with nothing to act on.
	if errors.Is(err, repository.ErrEgressMemorySnapshotChanged) {
		return status.Error(codes.FailedPrecondition, memoryDriftMessage)
	}
	if errors.Is(err, repository.ErrEgressAttachmentSnapshotChanged) {
		return status.Error(codes.FailedPrecondition, "the attachments changed since consent was prepared; prepare the send again")
	}
	if errors.Is(err, repository.ErrAttachmentNotFound) {
		return status.Error(codes.NotFound, "attachment not found")
	}
	if errors.Is(err, repository.ErrAttachmentInvalid) ||
		errors.Is(err, repository.ErrAttachmentExpired) ||
		errors.Is(err, repository.ErrAttachmentMessageLimitExceeded) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	if errors.Is(err, repository.ErrAgentHarnessDisabled) ||
		errors.Is(err, repository.ErrAgentHarnessAttachmentsUnsupported) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	if errors.Is(err, repository.ErrRemoteEgressConsentRequired) ||
		errors.Is(err, repository.ErrLocalEgressDecisionForbidden) ||
		errors.Is(err, repository.ErrEgressDecisionInvalid) ||
		errors.Is(err, repository.ErrExternalAgentBaseURLInsecure) ||
		errors.Is(err, repository.ErrExternalAgentBaseURLInvalid) {
		return status.Error(codes.FailedPrecondition, "remote egress decision is invalid for this request")
	}
	if errors.Is(err, repository.ErrSessionDeleting) {
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	}
	if errors.Is(err, repository.ErrDelegationSessionReadOnly) {
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	}
	if errors.Is(err, repository.ErrWatchThreadLocalOnly) {
		return status.Error(codes.FailedPrecondition, repository.ErrWatchThreadLocalOnly.Error())
	}
	if status.Code(err) == codes.FailedPrecondition {
		return err
	}
	return status.Error(codes.Internal, "enqueue user message failed")
}

// errAbandonmentContended reports that a run's version kept moving underneath
// the abandonment until its budget ran out.
//
// It says that and nothing else: it is logged, and a log line is a durable
// operator-facing record, so a run ID, a session, or a database driver's
// sentence must not be able to ride out on it.
var errAbandonmentContended = errors.New("abandonment lost its version race on every attempt")

// maxCancelVersionAttempts bounds how many times an abandonment re-reads a run
// whose version moved underneath it.
//
// The window is one read and one guarded update wide, and the writers that can
// land inside it are the lifecycle transitions a single run makes — an ownership
// fence, a resume, an approval decision. Three attempts covers a run that is
// being moved while its client disappears; a fourth would mean something is
// rewriting this run continuously, and spinning against that would hold a
// goroutine and a database connection forever rather than let the recovery
// loop deal with it.
const maxCancelVersionAttempts = 3

// cancelRun terminalizes a run whose client went away.
//
// Losing an unkeyed stream does not establish explicit user intent. Only the
// separate CancelRun RPC can claim that; this path reports abandonment and
// never persists the transport's own wording.
//
// The read and the guarded update are two steps, so another writer can commit
// between them and the update then loses on version. That loss used to be
// discarded: no event, no retry, and a run nobody was watching kept executing.
// It is retried instead, against a freshly read version, a bounded number of
// times. Only a version conflict is retried — a refusal means the run is
// already terminal and there is nothing left to cancel, and a missing run means
// it was deleted.
func (s *Server) cancelRun(runID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if flusher, ok := s.runtime.(terminalDeltaFlusher); ok {
		release := flusher.BeginRunTerminalFlush(ctx, "", runID)
		defer release()
	}
	if err := s.abandonRun(ctx, runID); err != nil {
		// Losing the whole budget is not a no-op: a run that was supposed to
		// stop is still marked as going, and nobody is watching it. Discarding
		// that made an exhausted abandonment look exactly like a clean one — no
		// log line, no test could observe it, and the only evidence was a run
		// that never ended. Reported here rather than returned, because the
		// caller is a deferred cleanup with nowhere to put an error.
		log.Printf("abandon run %s: %v", runID, err)
	}
	// Told to stop either way. The durable half failing does not make the run
	// stop executing, and leaving the runtime uninformed would turn a lost race
	// into a worker slot held by a run nobody wants.
	if s.runtime != nil {
		s.runtime.CancelRun(ctx, runID, "client_cancelled")
	}
}

// abandonRun is the durable half: it terminalizes the run and publishes what
// that transition produced, or reports why it could not.
//
// Split out from cancelRun so the outcome is a value rather than a side effect.
// A caller — and a test — can then tell "terminalized", "already terminal or
// gone", and "contended until the budget ran out" apart, which the single
// swallowing loop could not express.
func (s *Server) abandonRun(ctx context.Context, runID string) error {
	for attempt := 0; attempt < maxCancelVersionAttempts; attempt++ {
		state, err := s.repo.GetRunState(ctx, runID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				// Deletion: there is no race to win and no run left to
				// terminalize. Reported as success rather than as a contended
				// loss, because nothing was lost.
				return nil
			}
			// Anything else — a closed database, a broken connection, a
			// driver failure — is not an absence. The run is still exactly
			// as active as it was, and telling the caller otherwise would
			// let a genuine infrastructure failure pass for a completed
			// abandonment.
			return err
		}
		if s.afterRunStateReadForCancel != nil {
			s.afterRunStateReadForCancel(runID)
		}
		result, err := s.repo.CancelRunCanonical(ctx, repository.CancelRunInput{
			RunID:                runID,
			ExpectedStateVersion: state.StateVersion,
			Cancellation:         runoutcome.AbandonedCancellation(),
		})
		if errors.Is(err, repository.ErrRunTransitionConflict) && ctx.Err() == nil {
			continue
		}
		if err != nil {
			if errors.Is(err, repository.ErrRunTransitionConflict) ||
				errors.Is(err, repository.ErrRunNotCancellable) ||
				errors.Is(err, sql.ErrNoRows) {
				// A version race that ran out of budget, a refusal because
				// the run is already terminal, or a run that was deleted out
				// from under the transaction: none of these leave anything
				// left to cancel, so they are reported as success rather
				// than as a contended loss.
				return nil
			}
			// Anything else is a genuine repository or infrastructure
			// failure. The run is not terminal and it was not deleted —
			// this call simply did not happen, and the caller must be told
			// so a merely-advisory runtime cancellation is not mistaken for
			// a durable one.
			return err
		}
		// Only the committed transition publishes. A duplicate carries no
		// events, so a replayed abandonment cannot announce a second
		// cancellation for a run that already has one.
		for _, event := range result.Events {
			s.bus.Publish(busEventFromRepository(event))
		}
		return nil
	}
	return errAbandonmentContended
}

func (s *Server) cancelRunIfClientCancelled(ctx context.Context, runID string) {
	if ctx.Err() == nil {
		return
	}
	s.cancelRun(runID)
}

func busEventFromRepository(event repository.Event) events.Event {
	runID := ""
	if event.RunID.Valid {
		runID = event.RunID.String
	}
	return events.Event{
		EventID:     event.EventID,
		SessionID:   event.SessionID,
		RunID:       runID,
		TraceID:     event.TraceID,
		Sequence:    event.Sequence,
		Type:        event.Type,
		CreatedAt:   event.CreatedAt,
		PayloadJSON: event.PayloadJSON,
	}
}

// legacyFailureCode and legacyCancellationReason are the fixed generic values
// the deprecated ChatStream fields now carry.
//
// They are constants rather than anything read off the row. The code field used
// to hold whatever the writer put there and the message field held a provider's
// own sentence, which is how a failing model got to write the text a user read.
// A new client reads RunState, whose vocabulary is closed and localizable;
// these exist so an older build still receives a well-formed event.
const (
	legacyFailureCode         = "run_failed"
	legacyCancellationReason  = "cancelled"
	legacyRunFailureMessage   = ""
	legacyRunFailureRetryable = false
)

func mapChatEvent(event events.Event) *turingv1.ChatStreamEvent {
	safe := events.Decode(event.Type, event.RunID, event.PayloadJSON)
	payload := safe.Payload
	out := baseChatEvent(event)
	// The union a client receives is chosen from the same canonical name the
	// payload allowlist used. Choosing it from the stored string instead would
	// let a row spelled AGENT_RUN_FAILED arrive as a generic persisted event
	// while its own type field called it a failure.
	switch events.CanonicalType(event.Type) {
	case "message.delta":
		out.Event = &turingv1.ChatStreamEvent_TokenDelta{TokenDelta: &turingv1.TokenDelta{
			MessageId: payloadString(payload, "messageId", "message_id"),
			Delta:     payloadString(payload, "delta"),
		}}
	case "message.completed":
		out.Event = &turingv1.ChatStreamEvent_MessageCompleted{MessageCompleted: &turingv1.MessageCompleted{
			MessageId: payloadString(payload, "messageId", "message_id"),
			Content:   payloadString(payload, "content"),
		}}
	case "agent.run.started":
		out.Event = &turingv1.ChatStreamEvent_RunStarted{RunStarted: &turingv1.RunStarted{
			RunId:    event.RunID,
			JobId:    payloadString(payload, "jobId", "job_id"),
			Attempt:  payloadInt32(payload, "attempt"),
			RunState: safe.RunState,
		}}
	case "agent.run.completed":
		out.Event = &turingv1.ChatStreamEvent_RunCompleted{RunCompleted: &turingv1.RunCompleted{
			RunId:              event.RunID,
			AssistantMessageId: payloadString(payload, "assistantMessageId", "assistant_message_id"),
			RunState:           safe.RunState,
		}}
	case "agent.run.failed":
		out.Event = &turingv1.ChatStreamEvent_RunFailed{RunFailed: &turingv1.RunFailed{
			RunId:     event.RunID,
			Code:      legacyFailureCode,
			Message:   legacyRunFailureMessage,
			Retryable: legacyRunFailureRetryable,
			RunState:  safe.RunState,
		}}
	case "agent.run.cancelled":
		out.Event = &turingv1.ChatStreamEvent_RunCancelled{RunCancelled: &turingv1.RunCancelled{
			RunId:    event.RunID,
			Reason:   legacyCancellationReason,
			RunState: safe.RunState,
		}}
	case runStateChangedEventType:
		// The transitions with no lifecycle event of their own — entering
		// recovery, returning to running — reach a client here rather than as
		// a generic persisted event, so a live watcher learns them as state.
		out.Event = &turingv1.ChatStreamEvent_RunStateChanged{RunStateChanged: &turingv1.RunStateChanged{
			RunState: safe.RunState,
		}}
	default:
		out.Event = &turingv1.ChatStreamEvent_PersistedEvent{PersistedEvent: persistedEvent(event, safe)}
	}
	return out
}

func baseChatEvent(event events.Event) *turingv1.ChatStreamEvent {
	return &turingv1.ChatStreamEvent{
		SessionId: event.SessionID,
		RunId:     event.RunID,
		TraceId:   event.TraceID,
		Sequence:  event.Sequence,
	}
}

func payloadString(payload map[string]any, names ...string) string {
	for _, name := range names {
		if value, ok := payload[name].(string); ok {
			return value
		}
	}
	return ""
}

func payloadInt32(payload map[string]any, names ...string) int32 {
	for _, name := range names {
		switch value := payload[name].(type) {
		case int64:
			if value >= -2147483648 && value <= 2147483647 {
				return int32(value)
			}
		case json.Number:
			parsed, err := value.Int64()
			if err == nil && parsed >= -2147483648 && parsed <= 2147483647 {
				return int32(parsed)
			}
		}
	}
	return 0
}

// persistedEvent is the arm every event without a dedicated union takes —
// approvals, tool calls, notices. It carries the same canonical snapshot the
// dedicated unions carry, because an approval that moved a run's lifecycle is
// as much a state change as a completion is.
//
// A payload that will not convert yields an empty one rather than an error: the
// only thing left to say would be built from the bytes that failed, and this is
// the boundary that exists to keep those in the database.
func persistedEvent(event events.Event, safe events.SafeEvent) *turingv1.TuringEvent {
	protoPayload, err := safejson.ToStruct(safe.Payload)
	if err != nil {
		// An empty struct rather than absence, so this arm and EventService
		// render the same row identically. Parity between the live stream and
		// the replay is the reason both go through one decoder at all.
		protoPayload = &structpb.Struct{Fields: map[string]*structpb.Value{}}
	}
	return &turingv1.TuringEvent{
		EventId:   event.EventID,
		SessionId: event.SessionID,
		RunId:     event.RunID,
		TraceId:   event.TraceID,
		Sequence:  event.Sequence,
		Type:      events.MapEventType(event.Type),
		CreatedAt: parseTimestamp(event.CreatedAt),
		Payload:   protoPayload,
		RunState:  safe.RunState,
	}
}

func parseTimestamp(value string) *timestamppb.Timestamp {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return timestamppb.New(t)
}
