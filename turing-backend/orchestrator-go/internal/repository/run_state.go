package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runcorrelation"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

// The durable public lifecycle vocabulary. They are named constants because
// they appear in guarded SQL predicates, in the allowed-transition tables
// below, and in event projections; a typo in any one of those places would
// silently widen or narrow a guard.
const (
	lifecycleQueued          = "queued"
	lifecycleRunning         = "running"
	lifecycleWaitingApproval = "waiting_approval"
	lifecycleRecovering      = "recovering"
	lifecycleCompleted       = "completed"
	lifecycleFailed          = "failed"
	lifecycleCancelled       = "cancelled"
)

// runStateChangedEventType is the projection a transition uses when it has no
// lifecycle event of its own. Entering recovery is the case that matters: it
// used to be invisible, so a reopened session showed a run as running while
// nobody owned it.
const runStateChangedEventType = "agent.run.state_changed"

// approvalIdentityPayloadKey names the approval whose authorization triggered a
// lifecycle event. It is already the key every approval event publishes, and it
// is an ID a client is given anyway — the approval it was asked to decide — so
// carrying it on the resume's own projection tells a watcher which of a run's
// outstanding authorizations was acted on without widening what a public
// payload may contain.
//
// The worker and the assignment attempt that also identify a resume stay out of
// it. They are row and dispatch guards, and no client has any business knowing
// which process is executing a run.
const approvalIdentityPayloadKey = "approvalId"

// approvalIdentityPayloadPath is the same key as a JSON path, bound as a query
// argument rather than concatenated into SQL.
const approvalIdentityPayloadPath = "$." + approvalIdentityPayloadKey

// runStateVersionPayloadPath locates the committed version inside the canonical
// snapshot every lifecycle event carries, which is what identifies the single
// event a given transition wrote.
const runStateVersionPayloadPath = "$.runState.stateVersion"

// ownershipWorkerIdentityPayloadKey and ownershipAssignmentAttemptIdentityPayloadKey
// name the worker and assignment attempt that triggered a clearsOwnership
// transition, committed into that transition's own event. assignmentAttemptId
// follows the same terms the live claim already uses on agent.run.started;
// workerId is new on this repository-authored event, but both are already
// part of the shared execution-only key vocabulary below. They exist because
// clearing ownership erases the only place the row itself could have
// recorded who did it: worker_id and execution_attempt_id both go to NULL in
// the same write, so a replay reaching this version later has nothing left
// on the row to compare against. The event is where the trigger survives.
//
// Both are already execution-only keys the public payload boundary
// (service/events.executionOnlyKeys) strips on every event type, so persisting
// them here adds no new public surface — it reuses the filter the claim event
// already depends on.
const ownershipWorkerIdentityPayloadKey = "workerId"
const ownershipAssignmentAttemptIdentityPayloadKey = "assignmentAttemptId"

// ownershipWorkerIdentityPayloadPath and ownershipAssignmentAttemptIdentityPayloadPath
// are the same two keys as JSON paths, bound as query arguments rather than
// concatenated into SQL.
const ownershipWorkerIdentityPayloadPath = "$." + ownershipWorkerIdentityPayloadKey
const ownershipAssignmentAttemptIdentityPayloadPath = "$." + ownershipAssignmentAttemptIdentityPayloadKey

// unresolvedStateVersion marks a transaction-local transition whose caller
// carries no expected version. It is never a stored or public value — zero is
// protobuf absence — and it is only reachable through the ...InTx constructors
// below, which resolve the real expectation from the row they are about to
// guard, inside the same transaction as the guarded update. No exported input
// reaches it, so a public caller that omits a version is refused rather than
// silently promoted to an unguarded write.
const unresolvedStateVersion int64 = 0

var (
	// ErrRunStateVersionExhausted reports that a run has no representable next
	// version. The message is value-free on purpose: it is returned to callers
	// and logged, and a version number is a row value.
	ErrRunStateVersionExhausted = errors.New("run state version exhausted")
	// ErrRunStateVersionInvalid rejects a version outside the stored range.
	// Zero is the protobuf absence value and can never be a real expectation.
	ErrRunStateVersionInvalid = errors.New("invalid run state version")
	// ErrRunTransitionConflict reports that a command lost to another writer:
	// the row is not where the command expected it, or an otherwise-matching
	// repeat carries a different identity. It never says which, because the
	// difference is row content.
	ErrRunTransitionConflict = errors.New("run transition conflict")
	// ErrRunTransitionUnsupported rejects a transition this state machine does
	// not define — an unknown target lifecycle, or an outcome reason the
	// normative matrix does not allow for it.
	ErrRunTransitionUnsupported = errors.New("unsupported run transition")
)

// RunState is the canonical durable answer to "what happened to this run".
//
// ContentSHA256 is internal identity for duplicate terminal reports. It is
// never projected into a public payload or protobuf message; the exported
// field exists so writers in this package can compare it, not so readers can
// publish it.
type RunState struct {
	RunID                 string
	UserMessageID         string
	AssistantMessageID    string
	Lifecycle             string
	OutcomeReason         string
	StateVersion          int64
	StateUpdatedAt        string
	FinishedAt            sql.NullString
	HasDisplayableContent bool
	ContentSHA256         string
	// QueueWaitReason is TUR-010's public queue truth: whether this run is
	// being held back by a route no live worker satisfies. A terminal run
	// carries one only when the queue bound that ended it asserted it, so a run
	// that started and was later abandoned reports none rather than being
	// described as one that never started.
	QueueWaitReason string
}

// RunTransitionResult is what a guarded transition committed. Duplicate marks
// the write-free replay path: the state is real and current, but this call did
// not produce it and appended no events.
type RunTransitionResult struct {
	State     RunState
	Events    []Event
	Duplicate bool
	// Delegation is every event the delegation machinery appended for this
	// transition, in any session: a task's delegation.updated on its parent's
	// stream, the tasks a failed or cancelled run stopped, and a join. They are
	// also the last of Events; a caller that publishes only some of Events
	// publishes these.
	Delegation []Event
	// StoppedTasks are the delegated runs a failed or cancelled run stopped. A
	// worker may still be executing one, so the caller tells it.
	StoppedTasks []string
	// ContinuationRunID is the continuation a terminal transition queued when
	// it finished the last of a run's delegated tasks. The caller should
	// dispatch it.
	ContinuationRunID string
}

// allowedOutcomeReasons is the normative lifecycle/reason matrix. A nonterminal
// lifecycle carries no outcome, a completed run carries either nothing to say
// or the fact that it produced no displayable content, and each terminal
// failure reason has to be one this product can actually justify.
var allowedOutcomeReasons = map[string][]runoutcome.Reason{
	lifecycleQueued:          {runoutcome.ReasonNone},
	lifecycleRunning:         {runoutcome.ReasonNone},
	lifecycleWaitingApproval: {runoutcome.ReasonNone},
	lifecycleRecovering:      {runoutcome.ReasonNone},
	lifecycleCompleted:       {runoutcome.ReasonNone, runoutcome.ReasonCompletedNoContent},
	lifecycleFailed: {
		runoutcome.ReasonExpired,
		runoutcome.ReasonContextLimit,
		runoutcome.ReasonProviderFailure,
		runoutcome.ReasonToolFailure,
		runoutcome.ReasonPolicyDenied,
		runoutcome.ReasonRetriesExhausted,
		runoutcome.ReasonRecoveryInterrupted,
		runoutcome.ReasonSideEffectUncertain,
		runoutcome.ReasonApprovalDeliveryFailed,
		runoutcome.ReasonInternalFailure,
	},
	lifecycleCancelled: {runoutcome.ReasonUserCancelled, runoutcome.ReasonAbandoned},
}

func isTerminalLifecycle(lifecycle string) bool {
	switch lifecycle {
	case lifecycleCompleted, lifecycleFailed, lifecycleCancelled:
		return true
	default:
		return false
	}
}

// runTransitionIdentity is the trigger identity a command must still match to
// be the owner of the transition it is asking for. An empty field is not
// checked, because not every trigger has an owner to prove: lease recovery
// requeues a run precisely because no worker can vouch for it.
type runTransitionIdentity struct {
	workerID            string
	assignmentAttemptID string
	// approvalID names the approval a decision belongs to. It is checked
	// against the approvals this run actually owns, because a decision on
	// somebody else's approval must not move this run.
	approvalID string
}

// runTerminalContent is the content identity a terminal transition commits.
// write is the difference between a success report, which persists the exact
// bytes it was given, and a failure or cancellation, which must leave whatever
// the run already produced exactly as it is.
type runTerminalContent struct {
	assistantMessageID string
	content            string
	write              bool
	sha256             string
	hasDisplayable     bool
}

// runTransition is one guarded public lifecycle transition expressed as data,
// so every writer in this package is validated by the same code rather than by
// its own hand-written UPDATE predicate.
type runTransition struct {
	runID           string
	expectedVersion int64
	// transactionLocal marks a writer that is already inside the transaction it
	// is guarding and therefore resolves its own expectation from the row.
	// Without it, an absent expected version is an error rather than a silent
	// "whatever the row says": zero is protobuf absence, and a public caller
	// that forgot to carry a version must not be handed an unguarded write.
	//
	// It is set only by the ...InTx constructors in this file, never derived
	// from a version a caller supplied. Deriving it would mean the one input a
	// public caller fully controls could switch off the guard.
	transactionLocal bool
	allowedFrom      []string
	to               string
	reason           runoutcome.Reason
	identity         runTransitionIdentity
	terminal         *runTerminalContent
	// clearsOwnership marks a transition that releases the run's worker and
	// attempt. Its duplicate check cannot compare the identity the command
	// carried against the row, because the row no longer has one; it first
	// requires the absence the transition itself produced, and then — because
	// an absent row is only proof that SOME clear happened, not that this
	// command's trigger was the one that did it — requires the durable event
	// that committed this version to name the same worker and attempt this
	// command asserts. A command that asserts neither (lease recovery has no
	// owner to prove) is not held to that second test, on the same terms
	// matchesTransitionIdentity already uses before the row is cleared.
	clearsOwnership bool
	// requiresAuthorizedApproval demands that the named approval still
	// authorizes something. It is opt-in because most transitions that name an
	// approval are the ones deciding it — a request is recorded while the
	// approval is pending by definition, and demanding an answer there would
	// refuse the very transition that asks the question.
	requiresAuthorizedApproval bool
	// durableApprovalIdentity makes the named approval part of what the
	// duplicate rule compares, by reading it back off the event this transition
	// commits.
	//
	// It exists because the row records no such thing. Two approvals on one run
	// produce two Readys that agree on the run, the worker, the attempt, the
	// expected version and the resulting lifecycle, so from the row alone the
	// second is indistinguishable from the first one repeating — and answering
	// it as a replay hands a worker an acceptance for an authorization that
	// resumed nothing. The event is where the difference is durable, which also
	// means a process that never saw the first Ready reaches the same verdict.
	durableApprovalIdentity bool
	// rejection is the sentinel this writer owes a caller when the row is not in
	// a lifecycle it accepts — already terminal, or simply not there yet.
	// Terminal writers keep their existing sentinels because callers outside
	// this package already map them onto gRPC status codes.
	rejection error
	// extraSet carries the execution, lease, and diagnostic columns a specific
	// writer owns. It is appended to the one guarded UPDATE so a transition can
	// never half-commit its execution state.
	//
	// An argument may be transitionTime, which the core replaces with the
	// canonical timestamp it computed. A writer cannot compute that itself —
	// the monotonic value is only known once the prior row is read under the
	// guard — and passing its own clock reading would put a second, slightly
	// different instant on the same transition.
	extraSet  string
	extraArgs []any
	// queueWaitReason is the TUR-010 queue truth this transition asserts. Two
	// writers set it: the queue observer, and the queue bound that terminalizes
	// an over-waiting run through failRunTx or cancelRunTx.
	//
	// Empty means the transition has no opinion, and a transition with no
	// opinion that crosses the queue boundary in either direction resets the
	// reason to none — see nextQueueWaitReason. So a terminal run carries a
	// queue reason only because the bound that ended it said so, never because
	// the row happened to be holding one when it was picked up.
	queueWaitReason string
	// eventType is the single canonical projection. Empty means the transition
	// has no lifecycle event of its own and projects agent.run.state_changed.
	eventType    string
	eventPayload map[string]any
}

// nextQueueWaitReason decides the queue_wait_reason a transition commits.
//
// Three rules, in this order: a writer that asserts one owns it; entering the
// queue from anywhere else starts over at none, because a route that could not
// be served on the previous attempt says nothing about this one; anything else
// keeps what the row already holds, which is what carries the reason through
// the terminal transition and onto the snapshot a reopened conversation reads.
func nextQueueWaitReason(row runRow, transition runTransition) string {
	if transition.queueWaitReason != "" {
		return transition.queueWaitReason
	}
	// Crossing the queue boundary in either direction clears it. Entering,
	// because a route that could not be served on a previous attempt says
	// nothing about this one. Leaving, because the reason describes waiting and
	// this run has stopped waiting — a claimed run that keeps
	// "no compatible worker" would carry it through execution and onto whatever
	// ended it, and a run abandoned by its client after running for a minute
	// would then be reported as one that never started.
	//
	// So the value on a terminal run is only ever one the transition itself
	// asserted, which is exactly the queue bound that ended it.
	if row.lifecycle == lifecycleQueued || transition.to == lifecycleQueued {
		return string(runoutcome.QueueWaitNone)
	}
	return row.queueWaitReason
}

// queueClockUpdate maintains TUR-010's durable queue clock in the one place
// every public lifecycle transition already passes through, so no writer can
// forget it and no writer can compute a second, slightly different instant for
// the same transition.
//
// The accumulator is the point. Measuring only from the current queued interval
// would let a run that flaps between recovering and queued — a worker that
// keeps disconnecting, a reconnect storm, a restart loop — restart its own
// deadline forever, which is exactly the silent reset this feature exists to
// rule out. Banking each interval on the way out means the overall queue-age
// bound converges no matter how many times the run is requeued.
//
// A queued -> queued transition is not the end of a queued interval: it is the
// queue observer recording what it saw about a run that never left the queue,
// so the clock is deliberately untouched there.
func queueClockUpdate(from string, to string, at string) (string, []any, error) {
	if from == to || (from != lifecycleQueued && to != lifecycleQueued) {
		return "", nil, nil
	}
	instant, err := persisttime.ParseCanonical(at)
	if err != nil {
		return "", nil, err
	}
	atNanos := instant.UnixNano()
	if to == lifecycleQueued {
		return `queued_since_ns = ?, queue_unroutable_since_ns = NULL`, []any{atNanos}, nil
	}
	// COALESCE covers a row that was queued without a start — a pre-0020 row
	// the backfill could not reach, or one hand-edited since — by banking zero
	// for the interval rather than treating the whole epoch as queue age. MAX
	// does the same for a clock that went backwards between two writes.
	return `queue_waited_ns = queue_waited_ns + MAX(0, ? - COALESCE(queued_since_ns, ?)),
			queued_since_ns = NULL,
			queue_unroutable_since_ns = NULL`,
		[]any{atNanos, atNanos}, nil
}

// transitionTime is the placeholder a writer puts in extraArgs where the
// canonical transition timestamp belongs.
type transitionTimePlaceholder struct{}

var transitionTime = transitionTimePlaceholder{}

func resolveTransitionArgs(args []any, at string) []any {
	resolved := make([]any, len(args))
	for index, arg := range args {
		if _, placeholder := arg.(transitionTimePlaceholder); placeholder {
			resolved[index] = at
			continue
		}
		resolved[index] = arg
	}
	return resolved
}

// runRow is the pre-transition snapshot every guarded transition reads. It
// carries the linked assistant message because correlation, content identity,
// and displayability are all decided from it.
type runRow struct {
	runID              string
	sessionID          string
	traceID            string
	userMessageID      string
	assistantMessageID string
	lifecycle          string
	outcomeReason      string
	stateVersion       int64
	stateUpdatedAt     string
	finishedAt         sql.NullString
	contentSHA256      string
	queueWaitReason    string
	workerID           string
	attemptID          string
	messageID          string
	messageSessionID   string
	messageRunID       string
	messageRole        string
	messageContent     string
}

type runStateQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// runRowQuery reads a run with the assistant message it owns.
//
// The join cannot fan out: schema 0017 carries a partial unique index on
// messages(run_id) where run_id is not null and role is 'assistant', which is
// exactly this join's predicate, so a run matches at most one assistant row.
// Without that index the guarded transitions below would be reading one row of
// several and deciding content identity from whichever the planner returned.
const runRowQuery = `
	SELECT r.id, r.session_id, r.trace_id, r.user_message_id, COALESCE(r.assistant_message_id, ''),
		r.status, r.outcome_reason, r.state_version, r.state_updated_at, r.finished_at,
		r.assistant_content_sha256, r.queue_wait_reason,
		COALESCE(r.worker_id, ''), COALESCE(r.execution_attempt_id, ''),
		COALESCE(m.id, ''), COALESCE(m.session_id, ''), COALESCE(m.run_id, ''),
		COALESCE(m.role, ''), COALESCE(m.content, '')
	FROM agent_runs r
	LEFT JOIN messages m ON m.run_id = r.id AND m.role = 'assistant'
	WHERE r.id = ?
`

func readRunRow(ctx context.Context, q runStateQuerier, runID string) (runRow, error) {
	var row runRow
	err := q.QueryRowContext(ctx, runRowQuery, runID).Scan(
		&row.runID, &row.sessionID, &row.traceID, &row.userMessageID, &row.assistantMessageID,
		&row.lifecycle, &row.outcomeReason, &row.stateVersion, &row.stateUpdatedAt, &row.finishedAt,
		&row.contentSHA256, &row.queueWaitReason, &row.workerID, &row.attemptID,
		&row.messageID, &row.messageSessionID, &row.messageRunID, &row.messageRole, &row.messageContent,
	)
	return row, err
}

// runCorrelationLink projects a run row onto the one link shape the shared
// validator understands. The join is by the message's own run ID, so both
// directions of the circular link are read rather than assumed.
func runCorrelationLink(ctx context.Context, q runStateQuerier, runID string) (runcorrelation.Link, error) {
	row, err := readRunRow(ctx, q, runID)
	if err != nil {
		return runcorrelation.Link{}, err
	}
	return row.link(), nil
}

func (row runRow) link() runcorrelation.Link {
	return runcorrelation.Link{
		RunID:                 row.runID,
		RunSessionID:          row.sessionID,
		RunAssistantMessageID: row.assistantMessageID,
		MessageID:             row.messageID,
		MessageSessionID:      row.messageSessionID,
		MessageRunID:          row.messageRunID,
		MessageRole:           row.messageRole,
	}
}

// validateRunCorrelationLink is the one call site name this package uses for
// the shared rule, so a future writer cannot quietly introduce a second,
// slightly different notion of "these belong together".
func validateRunCorrelationLink(link runcorrelation.Link) error {
	return runcorrelation.Validate(link)
}

// state projects a row onto the canonical durable state. Displayability is
// computed from the linked message rather than stored, because the message is
// the only authority on what a client will actually render.
func (row runRow) state() RunState {
	return RunState{
		RunID:                 row.runID,
		UserMessageID:         row.userMessageID,
		AssistantMessageID:    row.assistantMessageID,
		Lifecycle:             row.lifecycle,
		OutcomeReason:         row.outcomeReason,
		StateVersion:          row.stateVersion,
		StateUpdatedAt:        row.stateUpdatedAt,
		FinishedAt:            row.finishedAt,
		HasDisplayableContent: runoutcome.HasDisplayableContent(row.messageContent),
		ContentSHA256:         row.contentSHA256,
		QueueWaitReason:       row.queueWaitReason,
	}
}

// GetRunState reads the canonical state of one run.
func (r *Repository) GetRunState(ctx context.Context, runID string) (RunState, error) {
	row, err := readRunRow(ctx, r.db, runID)
	if err != nil {
		return RunState{}, err
	}
	return row.state(), nil
}

// currentRunStateVersionTx reads the version a run's durable state holds right
// now, inside the transaction that is about to project it.
//
// It exists for the projections that are appended BEFORE the transition they
// explain — the give-up notices — which have no committed result to name yet.
// Reading here rather than before the transaction is the whole point: an
// outside read could be overtaken by another writer, and the notice would name
// a version the log had already moved past.
func currentRunStateVersionTx(ctx context.Context, tx *sql.Tx, runID string) (int64, error) {
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT state_version FROM agent_runs WHERE id = ?`, runID).Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}

// runStateSnapshot is the public projection carried by every lifecycle event.
// The content digest and every execution detail are deliberately absent: the
// digest is internal duplicate identity, and a worker ID is not a client's
// business.
//
// assistantMessageId is present only when the run actually owns one. A run
// migrated from legacy history, or one whose message did not survive, has no
// assistant identity to give, and publishing an empty string would hand a
// client something that reads as an ID and names nothing. The run-outcomes
// migration already omits the key in exactly that case; this is the same rule
// on the live writer, so a client cannot tell the two origins apart.
func runStateSnapshot(state RunState) map[string]any {
	snapshot := map[string]any{
		"runId":                 state.RunID,
		"userMessageId":         state.UserMessageID,
		"lifecycle":             state.Lifecycle,
		"outcomeReason":         state.OutcomeReason,
		"stateVersion":          state.StateVersion,
		"stateUpdatedAt":        state.StateUpdatedAt,
		"hasDisplayableContent": state.HasDisplayableContent,
	}
	if state.AssistantMessageID != "" {
		snapshot["assistantMessageId"] = state.AssistantMessageID
	}
	if state.FinishedAt.Valid && state.FinishedAt.String != "" {
		snapshot["finishedAt"] = state.FinishedAt.String
	}
	// Written only when there is something to say. Absence and "none" mean the
	// same thing — nothing is holding this run back that a user could act on —
	// which is also the honest reading of a payload written before TUR-010
	// existed, so the reader can treat the two identically instead of having to
	// tell a pre-migration row from a normally-queued one.
	if state.QueueWaitReason != "" && state.QueueWaitReason != string(runoutcome.QueueWaitNone) {
		snapshot["queueWaitReason"] = state.QueueWaitReason
	}
	return snapshot
}

// marshalRunStatePayload merges a writer's own payload with the canonical
// snapshot. The snapshot is assigned last so no writer key can shadow it.
func marshalRunStatePayload(payload map[string]any, state RunState) (string, error) {
	merged := make(map[string]any, len(payload)+1)
	for key, value := range payload {
		merged[key] = value
	}
	merged["runState"] = runStateSnapshot(state)
	encoded, err := json.Marshal(merged)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// applyRunTransitionTx is the single guarded lifecycle transition.
//
// Everything a transition has to get right lives here exactly once: the
// allowed lifecycle/reason matrix, the run/message correlation, the trigger
// identity that fences a stale owner, the expected version, the write-free
// duplicate rule, the monotonic timestamp, the guarded UPDATE, and the one
// canonical event. Writers supply only what is genuinely theirs — their
// execution columns, their subsidiary rows, and their event payload.
//
// subsidiary runs after the row is committed and before the canonical event, so
// the projection a client reads is appended after everything it describes.
func applyRunTransitionTx(
	ctx context.Context,
	tx *sql.Tx,
	transition runTransition,
	subsidiary func(context.Context, RunState, string) ([]Event, error),
) (RunTransitionResult, error) {
	allowedReasons, known := allowedOutcomeReasons[transition.to]
	if !known || !slices.Contains(allowedReasons, transition.reason) {
		return RunTransitionResult{}, ErrRunTransitionUnsupported
	}
	if !transition.transactionLocal && transition.expectedVersion < 1 {
		return RunTransitionResult{}, ErrRunStateVersionInvalid
	}

	row, err := readRunRow(ctx, tx, transition.runID)
	if err != nil {
		return RunTransitionResult{}, err
	}
	// A run whose assistant link is not complete and mutually consistent cannot
	// be transitioned: its state would be published against a message that does
	// not claim it. Absence is refused on the same terms as a mismatch, because
	// half a link proves ownership no better than a contradictory one. The
	// neutral fallback that lets a legacy row survive without a usable link is
	// a rule about immutable history, read-only by construction; a writer that
	// borrowed it would commit new state on top of the same missing proof.
	if err := validateRunCorrelationLink(row.link()); err != nil {
		return RunTransitionResult{}, err
	}

	expected := transition.expectedVersion
	if transition.transactionLocal {
		// The transaction-local path: the version this command would have
		// carried is derived from the row it is about to guard, inside this
		// transaction, so there is no read-then-write window to lose.
		expected = row.stateVersion
		if !slices.Contains(transition.allowedFrom, row.lifecycle) {
			expected = row.stateVersion - 1
		}
	}

	// Ownership of a named approval is established BEFORE anything else can
	// answer this command, including the write-free duplicate below. A
	// duplicate is recognized from the row alone, so a command naming an
	// approval this run never owned would otherwise be told "yes, that is
	// already done" and handed this run's state — the strongest possible answer
	// to a decision about something else entirely.
	//
	// Whether the approval still authorizes anything is checked in the same
	// place and for the same reason: a transition that requires an
	// authorization must not be able to reach the replay path on a question
	// nobody answered, or on an answer of no.
	if transition.identity.approvalID != "" {
		approvalStatus, err := runApprovalStatusTx(ctx, tx, transition.runID, transition.identity.approvalID)
		if err != nil {
			return RunTransitionResult{}, err
		}
		if approvalStatus == "" {
			return RunTransitionResult{}, ErrRunTransitionConflict
		}
		if transition.requiresAuthorizedApproval && !approvalAuthorizesResume(approvalStatus) {
			return RunTransitionResult{}, ErrRunTransitionConflict
		}
	}

	// The assistant message a terminal report names is checked here, before the
	// duplicate and before the lifecycle, for the same reason approval
	// ownership is. A report about a different run is not a late report and not
	// a replay: answering it with "already done" or "this run cannot fail"
	// would tell a caller its own run is finished when that run is still going.
	// Failure and cancellation write no content, so this is the only place
	// their identity is ever checked.
	if content := transition.terminal; content != nil &&
		content.assistantMessageID != "" && content.assistantMessageID != row.assistantMessageID {
		return RunTransitionResult{}, ErrRunTransitionConflict
	}

	if isRunTransitionDuplicate(row, transition, expected) {
		// The row says this transition already happened. For a transition whose
		// trigger the row does not record, that is only half an answer: what is
		// left is whether THIS trigger is the one that committed the version the
		// row is sitting at, which only the event it wrote can say.
		committed, err := transitionCommittedThisTriggerTx(ctx, tx, transition, row.stateVersion)
		if err != nil {
			return RunTransitionResult{}, err
		}
		if !committed {
			// Somebody else's transition put the row here. This one lost, which
			// is a conflict rather than a replay — and it is refused before the
			// lifecycle check below could give it any other answer.
			return RunTransitionResult{}, ErrRunTransitionConflict
		}
		return RunTransitionResult{State: row.state(), Duplicate: true}, nil
	}
	if !slices.Contains(transition.allowedFrom, row.lifecycle) {
		// A refused command answers with its own writer's sentinel wherever it
		// has one, terminal source or not. Callers already branch on those
		// sentinels and the gRPC boundary maps them onto FailedPrecondition; a
		// generic conflict in their place turns a precondition a caller can act
		// on into an unknown internal error. Version and identity conflicts
		// below keep the conflict sentinel, because those are lost races rather
		// than refused preconditions.
		if transition.rejection != nil {
			return RunTransitionResult{}, transition.rejection
		}
		return RunTransitionResult{}, ErrRunTransitionConflict
	}
	if expected < 1 {
		return RunTransitionResult{}, ErrRunStateVersionInvalid
	}
	if row.stateVersion != expected {
		return RunTransitionResult{}, ErrRunTransitionConflict
	}
	if !matchesTransitionIdentity(row, transition.identity) {
		return RunTransitionResult{}, ErrRunTransitionConflict
	}
	if row.stateVersion == math.MaxInt64 {
		return RunTransitionResult{}, ErrRunStateVersionExhausted
	}
	transitionAt, err := persisttime.NextStateTime(time.Now(), row.stateUpdatedAt)
	if err != nil {
		return RunTransitionResult{}, err
	}
	nextVersion := row.stateVersion + 1

	content := transition.terminal
	if content != nil && content.write && content.assistantMessageID != "" {
		result, err := tx.ExecContext(ctx,
			`UPDATE messages SET content = ? WHERE id = ? AND run_id = ? AND role = 'assistant'`,
			content.content, content.assistantMessageID, transition.runID)
		if err != nil {
			return RunTransitionResult{}, err
		}
		if err := expectOneRow(result, "assistant message not found"); err != nil {
			return RunTransitionResult{}, err
		}
	}

	update := `UPDATE agent_runs SET status = ?, outcome_reason = ?, state_version = ?, state_updated_at = ?`
	args := []any{transition.to, string(transition.reason), nextVersion, transitionAt}
	if isTerminalLifecycle(transition.to) {
		update += `, finished_at = ?`
		args = append(args, transitionAt)
	}
	if content != nil {
		update += `, assistant_content_sha256 = ?`
		args = append(args, content.sha256)
	}
	if transition.extraSet != "" {
		update += `, ` + transition.extraSet
		args = append(args, resolveTransitionArgs(transition.extraArgs, transitionAt)...)
	}
	queueSet, queueArgs, err := queueClockUpdate(row.lifecycle, transition.to, transitionAt)
	if err != nil {
		return RunTransitionResult{}, err
	}
	if queueSet != "" {
		update += `, ` + queueSet
		args = append(args, queueArgs...)
	}
	queueWaitReason := nextQueueWaitReason(row, transition)
	if queueWaitReason != row.queueWaitReason {
		update += `, queue_wait_reason = ?`
		args = append(args, queueWaitReason)
	}
	update += ` WHERE id = ? AND status = ? AND state_version = ?`
	args = append(args, transition.runID, row.lifecycle, row.stateVersion)
	result, err := tx.ExecContext(ctx, update, args...)
	if err != nil {
		return RunTransitionResult{}, err
	}
	if err := expectOneRowErr(result, ErrRunTransitionConflict); err != nil {
		return RunTransitionResult{}, err
	}

	committed := row.state()
	committed.Lifecycle = transition.to
	committed.OutcomeReason = string(transition.reason)
	committed.StateVersion = nextVersion
	committed.StateUpdatedAt = transitionAt
	if isTerminalLifecycle(transition.to) {
		committed.FinishedAt = sql.NullString{String: transitionAt, Valid: true}
	}
	committed.QueueWaitReason = queueWaitReason
	if content != nil {
		committed.ContentSHA256 = content.sha256
		committed.HasDisplayableContent = content.hasDisplayable
	}

	var events []Event
	if subsidiary != nil {
		events, err = subsidiary(ctx, committed, transitionAt)
		if err != nil {
			return RunTransitionResult{}, err
		}
	}
	payloadJSON, err := marshalRunStatePayload(transition.eventPayload, committed)
	if err != nil {
		return RunTransitionResult{}, err
	}
	event, err := appendRunEventTx(ctx, tx, row.sessionID, transition.runID, row.traceID,
		transitionEventType(transition), payloadJSON, transitionAt)
	if err != nil {
		return RunTransitionResult{}, err
	}
	if !isActiveRunLifecycle(transition.to) || transition.clearsOwnership {
		if err := supersedeRunApprovalDeliveriesTx(ctx, tx, transition.runID, committed.StateVersion, transitionAt); err != nil {
			return RunTransitionResult{}, err
		}
	}
	transitioned := RunTransitionResult{State: committed, Events: append(events, event)}
	// Every writer comes through here, so a delegated task reports each change
	// of state, a run that fails or is cancelled stops the tasks it started,
	// and a run that finishes the last task its parent delegated, or a parent
	// whose tasks are already done, is joined — all in the transaction that
	// changed it.
	updated, err := delegationUpdatedTx(ctx, tx, transition.runID, row.lifecycle, transition.to, transitionAt)
	if err != nil {
		return RunTransitionResult{}, err
	}
	transitioned.Delegation = updated
	if transition.to == lifecycleFailed || transition.to == lifecycleCancelled {
		stopped, stopping, err := stopDelegatedTasksTx(ctx, tx, transition.runID)
		if err != nil {
			return RunTransitionResult{}, err
		}
		transitioned.StoppedTasks = stopped
		transitioned.Delegation = append(transitioned.Delegation, stopping...)
		abandoned, err := abandonMCPDeferredOperationsTx(ctx, tx, transition.runID, transitionAt)
		if err != nil {
			return RunTransitionResult{}, err
		}
		transitioned.Delegation = append(transitioned.Delegation, abandoned...)
		cancelledElicitations, err := cancelPendingMCPElicitationsForRunTx(ctx, tx, transition.runID, "Run ended before form input was completed.", transitionAt)
		if err != nil {
			return RunTransitionResult{}, err
		}
		transitioned.Delegation = append(transitioned.Delegation, cancelledElicitations...)
	}
	if isTerminalLifecycle(transition.to) {
		continuation, joined, err := maybeJoinTx(ctx, tx, transition.runID)
		if err != nil {
			return RunTransitionResult{}, err
		}
		transitioned.ContinuationRunID = continuation
		transitioned.Delegation = append(transitioned.Delegation, joined...)

		// PRO-001d: consume any coalesced watch_pending_fires row stamped with
		// this terminating watch-fired run's session and automation.
		firedRunID, firedEvents, err := maybeFirePendingWatchTx(ctx, tx, transition.runID, row.sessionID)
		if err != nil {
			return RunTransitionResult{}, err
		}
		if firedRunID != "" && transitioned.ContinuationRunID == "" {
			transitioned.ContinuationRunID = firedRunID
		}
		if len(firedEvents) > 0 {
			transitioned.Delegation = append(transitioned.Delegation, firedEvents...)
		}
	}
	transitioned.Events = append(transitioned.Events, transitioned.Delegation...)
	return transitioned, nil
}

// transitionEventType is the single canonical projection a transition appends.
// A writer with no lifecycle event of its own projects the shared state change.
func transitionEventType(transition runTransition) string {
	if transition.eventType != "" {
		return transition.eventType
	}
	return runStateChangedEventType
}

// isRunTransitionDuplicate recognizes the one repeat that is free: the row is
// already exactly where this command wanted to put it, one version on from the
// version it expected, and every identity the command carries still matches.
//
// A terminal repeat additionally has to match the content identity, so a second
// completion carrying different bytes is a conflict rather than a replay.
func isRunTransitionDuplicate(row runRow, transition runTransition, expected int64) bool {
	if expected < 1 || expected == math.MaxInt64 {
		return false
	}
	if row.stateVersion != expected+1 {
		return false
	}
	if row.lifecycle != transition.to || row.outcomeReason != string(transition.reason) {
		return false
	}
	if transition.clearsOwnership {
		if row.workerID != "" || row.attemptID != "" {
			return false
		}
	} else if !matchesTransitionIdentity(row, transition.identity) {
		return false
	}
	if content := transition.terminal; content != nil {
		// The named assistant message is already proven to be this run's own
		// by the identity gate above, so what is left to compare is the
		// content the row committed.
		if content.sha256 != row.contentSHA256 {
			return false
		}
		if content.hasDisplayable != runoutcome.HasDisplayableContent(row.messageContent) {
			return false
		}
	}
	return true
}

// transitionCommittedThisTriggerTx answers whether the version a row already
// sits at was committed by this exact trigger.
//
// It reads the transition's own event, because that is the only durable record
// of a trigger the run row does not keep. Matching on the resulting version and
// the event type identifies exactly one event — every transition moves the
// version by one and writes one projection — so a single matching row is proof
// and anything else is not. Absence fails closed: an unexplained version is not
// evidence that this command produced it.
//
// A transition that carries no durable trigger keeps the row-only rule it
// always had. An event written before this rule existed carries no trigger
// either, so a replay across an upgrade is refused rather than replayed — the
// honest answer, since nothing durable says which approval or which assignment
// attempt put that run where it is.
func transitionCommittedThisTriggerTx(ctx context.Context, tx *sql.Tx, transition runTransition, version int64) (bool, error) {
	if transition.durableApprovalIdentity {
		return approvalCommittedThisTriggerTx(ctx, tx, transition, version)
	}
	if transition.clearsOwnership {
		return ownershipClearCommittedThisTriggerTx(ctx, tx, transition, version)
	}
	return true, nil
}

func approvalCommittedThisTriggerTx(ctx context.Context, tx *sql.Tx, transition runTransition, version int64) (bool, error) {
	if transition.identity.approvalID == "" {
		return false, nil
	}
	var matches int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events
		WHERE run_id = ? AND type = ?
			AND json_extract(payload_json, ?) = ?
			AND json_extract(payload_json, ?) = ?
	`,
		transition.runID, transitionEventType(transition),
		runStateVersionPayloadPath, version,
		approvalIdentityPayloadPath, transition.identity.approvalID,
	).Scan(&matches); err != nil {
		return false, err
	}
	return matches == 1, nil
}

// ownershipClearCommittedThisTriggerTx answers whether the worker and
// assignment attempt this command asserts are the ones that actually cleared
// the run's ownership at the version the row now sits at.
//
// isRunTransitionDuplicate's row-only check above only proves that ownership
// IS clear, which every clearing trigger produces identically — the row after
// attempt A's release and the row after attempt B's release are the same row.
// That is not proof that THIS command's trigger is the one that cleared it, so
// a second, different assignment attempt replaying the same duplicate-shaped
// request must not be told "yes, that was you". This reads the trigger back
// from the event the clearing transition committed, on the same terms
// approvalCommittedThisTriggerTx reads which approval resumed a run — the row
// itself no longer has an answer, and the event is where the transition wrote
// one.
//
// A command that asserts neither a worker nor an attempt (lease recovery has
// no owner to prove) is not held to this test: there is nothing in it to
// contradict, on the same terms matchesTransitionIdentity uses before the row
// is cleared. A command that asserts one or both must find that same identity
// on the committing event, in full — including when the event predates this
// rule and carries no trigger at all, which fails closed rather than treating
// an unexplained clear as this command's own.
func ownershipClearCommittedThisTriggerTx(ctx context.Context, tx *sql.Tx, transition runTransition, version int64) (bool, error) {
	if transition.identity.workerID == "" && transition.identity.assignmentAttemptID == "" {
		return true, nil
	}
	var matches int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events
		WHERE run_id = ? AND type = ?
			AND json_extract(payload_json, ?) = ?
			AND (? = '' OR json_extract(payload_json, ?) = ?)
			AND (? = '' OR json_extract(payload_json, ?) = ?)
	`,
		transition.runID, transitionEventType(transition),
		runStateVersionPayloadPath, version,
		transition.identity.workerID, ownershipWorkerIdentityPayloadPath, transition.identity.workerID,
		transition.identity.assignmentAttemptID, ownershipAssignmentAttemptIdentityPayloadPath, transition.identity.assignmentAttemptID,
	).Scan(&matches); err != nil {
		return false, err
	}
	return matches == 1, nil
}

// ownershipTriggerIdentityPayload is the durable trigger a clearsOwnership
// transition commits into its own event, so a later replay can be told apart
// from a different assignment attempt's replay by
// ownershipClearCommittedThisTriggerTx — see that function for why the row
// itself cannot answer this once ownership is cleared.
//
// An identity field the transition was not given is simply absent from the
// payload rather than written empty, matching how matchesTransitionIdentity
// already treats an absent field as no claim to check.
func ownershipTriggerIdentityPayload(identity runTransitionIdentity) map[string]any {
	payload := map[string]any{}
	if identity.workerID != "" {
		payload[ownershipWorkerIdentityPayloadKey] = identity.workerID
	}
	if identity.assignmentAttemptID != "" {
		payload[ownershipAssignmentAttemptIdentityPayloadKey] = identity.assignmentAttemptID
	}
	return payload
}

// runApprovalStatusTx reports the durable status of an approval this run owns.
//
// An empty status means the run does not own it, which is the answer that
// matters most: a decision carried by a command is only that command's
// authority to move the run if the run is the one the decision was made about.
// Empty is unambiguous because the column is NOT NULL under a CHECK constraint
// that admits only the four decided words and pending.
func runApprovalStatusTx(ctx context.Context, tx *sql.Tx, runID string, approvalID string) (string, error) {
	var status string
	err := tx.QueryRowContext(ctx,
		`SELECT status FROM approvals WHERE id = ? AND run_id = ?`, approvalID, runID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

// approvalAuthorizesResume reports whether an approval's durable status still
// stands as permission to make the call it was asked about.
//
// approved is a decision nobody has spent yet. consumed is the same decision
// after mcp-files redeemed its token, which is what a replayed resume meets
// once the authorized call has already run — the authorization is used up, not
// withdrawn, so it must answer the replay rather than fence it. Pending is a
// question nobody answered; denied and expired are an answer of no.
func approvalAuthorizesResume(status string) bool {
	return status == "approved" || status == "consumed"
}

// matchesTransitionIdentity checks the trigger identity against what the row
// currently records. An identity field the command did not supply is not
// checked: a lease recovery requeue has no owner to prove, and demanding one
// would strand exactly the runs recovery exists to rescue.
func matchesTransitionIdentity(row runRow, identity runTransitionIdentity) bool {
	if identity.workerID != "" && identity.workerID != row.workerID {
		return false
	}
	if identity.assignmentAttemptID != "" && identity.assignmentAttemptID != row.attemptID {
		return false
	}
	return true
}

// runInTransition runs one guarded transition in its own short transaction.
// The subsidiary callback receives the transaction so a writer can commit its
// own rows inside the same boundary as the state change.
func (r *Repository) runInTransition(
	ctx context.Context,
	transition runTransition,
	subsidiary func(context.Context, *sql.Tx, RunState, string) ([]Event, error),
) (RunTransitionResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RunTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := applyRunTransitionTx(ctx, tx, transition, func(ctx context.Context, state RunState, at string) ([]Event, error) {
		if subsidiary == nil {
			return nil, nil
		}
		return subsidiary(ctx, tx, state, at)
	})
	if err != nil {
		return RunTransitionResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return RunTransitionResult{}, err
	}
	return result, nil
}

// FenceRunOwnershipInput fences a run whose worker ownership became uncertain.
type FenceRunOwnershipInput struct {
	RunID                string
	ExpectedStateVersion int64
	WorkerID             string
	AssignmentAttemptID  string
}

// FenceRunOwnership moves a running or waiting-approval run to recovering.
//
// This is the transition the old code did not have. Losing a worker used to
// leave the row saying running, so a reopened session and a live stream both
// reported forward progress nobody was making.
func (r *Repository) FenceRunOwnership(ctx context.Context, input FenceRunOwnershipInput) (RunTransitionResult, error) {
	return r.runInTransition(ctx, fenceOwnershipTransition(input.RunID, input.ExpectedStateVersion, runTransitionIdentity{
		workerID:            input.WorkerID,
		assignmentAttemptID: input.AssignmentAttemptID,
	}, "uncertain"), nil)
}

func fenceOwnershipTransition(runID string, expectedVersion int64, identity runTransitionIdentity, executionState string) runTransition {
	return runTransition{
		runID:           runID,
		expectedVersion: expectedVersion,
		allowedFrom:     []string{lifecycleRunning, lifecycleWaitingApproval},
		to:              lifecycleRecovering,
		reason:          runoutcome.ReasonNone,
		identity:        identity,
		extraSet:        `execution_state = ?`,
		extraArgs:       []any{executionState},
	}
}

// fenceOwnershipTransitionInTx is the same fence for a writer that is already
// inside the transaction it is guarding. It takes no version at all: the
// expectation is resolved from the row under the guard, and there is no
// argument a caller could pass to reach this path from outside the package.
func fenceOwnershipTransitionInTx(runID string, identity runTransitionIdentity, executionState string) runTransition {
	transition := fenceOwnershipTransition(runID, unresolvedStateVersion, identity, executionState)
	transition.transactionLocal = true
	return transition
}

// ResumeRecoveringRunInput proves that the same still-owned attempt is alive
// and returns the run to running.
//
// There is deliberately no approval here. Recovering-to-running is the generic
// proof that a worker is back, and the approval handshake has its own
// transition — ResumeApprovedRun — which guards the approval twice over and
// commits it into the event so a replay can be told apart. Naming an approval
// on this one would have looked like the same guarantee while providing none of
// it: nothing durable would record which authorization moved the run.
type ResumeRecoveringRunInput struct {
	RunID                string
	ExpectedStateVersion int64
	WorkerID             string
	AssignmentAttemptID  string
}

// ResumeRecoveringRun returns a recovering run to running.
//
// Only the attempt that still owns the run may do this, which is why worker and
// assignment attempt are part of the transition identity rather than advisory
// arguments.
func (r *Repository) ResumeRecoveringRun(ctx context.Context, input ResumeRecoveringRunInput) (RunTransitionResult, error) {
	return r.runInTransition(ctx, runTransition{
		runID:           input.RunID,
		expectedVersion: input.ExpectedStateVersion,
		allowedFrom:     []string{lifecycleRecovering},
		to:              lifecycleRunning,
		reason:          runoutcome.ReasonNone,
		identity: runTransitionIdentity{
			workerID:            input.WorkerID,
			assignmentAttemptID: input.AssignmentAttemptID,
		},
		extraSet:  `execution_state = 'delivered'`,
		extraArgs: nil,
	}, nil)
}

// RequeueRecoveringRunInput returns a recovering run to the queue.
type RequeueRecoveringRunInput struct {
	RunID                string
	ExpectedStateVersion int64
	AssignmentAttemptID  string
}

// RequeueRecoveringRun sends a recovering run back to the queue for another
// worker. A run whose worker is merely gone passes through recovering first, so
// the interval where nobody owned it is durable rather than erased; only a
// release this transaction can prove takes the direct edge below.
func (r *Repository) RequeueRecoveringRun(ctx context.Context, input RequeueRecoveringRunInput) (RunTransitionResult, error) {
	return r.runInTransition(ctx, requeueRecoveringTransition(input.RunID, input.ExpectedStateVersion, runTransitionIdentity{
		assignmentAttemptID: input.AssignmentAttemptID,
	}), nil)
}

// requeueTransition is the shared body of every transition that puts a run back
// on the queue. The target, the outcome, and the execution columns it clears
// are identical no matter which state the run is coming from; only the source
// lifecycle differs, and that difference is exactly what separates a proven
// release from a recovery.
func requeueTransition(runID string, expectedVersion int64, allowedFrom []string, identity runTransitionIdentity) runTransition {
	return runTransition{
		runID:           runID,
		expectedVersion: expectedVersion,
		allowedFrom:     allowedFrom,
		to:              lifecycleQueued,
		reason:          runoutcome.ReasonNone,
		identity:        identity,
		clearsOwnership: true,
		extraSet: `started_at = NULL,
			worker_id = NULL,
			execution_active = 0,
			execution_exit_acknowledged_at = NULL,
			execution_attempt_id = NULL,
			execution_state = 'none',
			execution_lease_expires_at = NULL,
			execution_lease_expires_at_ns = NULL`,
		// The clear this UPDATE performs is exactly why the trigger has to be
		// committed here, into the event: ownershipClearCommittedThisTriggerTx
		// reads it back to tell this command's own release apart from a
		// different assignment attempt's.
		eventPayload: ownershipTriggerIdentityPayload(identity),
	}
}

func requeueRecoveringTransition(runID string, expectedVersion int64, identity runTransitionIdentity) runTransition {
	return requeueTransition(runID, expectedVersion, []string{lifecycleRecovering}, identity)
}

// requeueRecoveringTransitionInTx is the requeue for a writer already inside
// the transaction it is guarding, on the same terms as the fence above.
func requeueRecoveringTransitionInTx(runID string, identity runTransitionIdentity) runTransition {
	transition := requeueRecoveringTransition(runID, unresolvedStateVersion, identity)
	transition.transactionLocal = true
	return transition
}

// releaseRunningTransition is the direct running-to-queued edge, and it is
// narrow on purpose.
//
// Recovering exists to publish the interval where nobody could say whether a
// run was still executing. A release this transaction can prove has no such
// interval: the assignment either never reached a worker, or the authenticated
// attempt that owned it handed it back. Publishing recovering for those would
// describe an executor that does not exist, and committing two versions would
// make a client reconcile through a state the run was never in.
//
// The proof is the caller's to supply, and the guards it must pass are the
// caller's whole authority: the exact version the release was computed against,
// and the worker and attempt the row still records. Anything short of that is
// uncertainty and belongs on the recovering path.
func releaseRunningTransition(runID string, expectedVersion int64, identity runTransitionIdentity) runTransition {
	return requeueTransition(runID, expectedVersion, []string{lifecycleRunning}, identity)
}

// releaseRunningTransitionInTx is the same direct edge for a writer already
// inside the transaction it is guarding.
//
// Recovering joins the accepted sources here and only here: this constructor
// serves the pre-delivery writers, whose proof is that the assignment command
// never left the orchestrator. That fact does not stop being true because an
// earlier reconciliation already fenced the run, and forcing such a run through
// recovering a second time would publish a phase it is already in.
func releaseRunningTransitionInTx(runID string, identity runTransitionIdentity) runTransition {
	transition := requeueTransition(runID, unresolvedStateVersion,
		[]string{lifecycleRunning, lifecycleRecovering}, identity)
	transition.transactionLocal = true
	return transition
}
