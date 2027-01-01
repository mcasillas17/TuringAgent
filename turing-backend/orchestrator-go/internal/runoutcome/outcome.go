// Package runoutcome closes the durable ingestion boundary for run failures.
//
// Provider, tool, and worker text is untrusted: anything a normalized value
// holds may be persisted on a run, a job, a tool call, or a public event, and
// then returned to clients. So a normalized value carries only a typed origin,
// an allowlisted internal code, a closed public reason, and internal retry
// policy. It never carries a diagnostic message, and it can only be built by
// the constructors below — its fields are private and it has no raw-string
// setter.
//
// Classification never inspects message text. The reporting call site supplies
// a typed origin, and the (origin, code) pair selects the public reason. That
// is what lets the same unknown_tool code mean "tool failure" from the
// tool-infrastructure path and "policy denied" from the policy path, and it is
// why an unrecognized pair fails closed instead of guessing.
package runoutcome

import (
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
)

// Origin is where a failure actually came from, as reported by the call site.
type Origin uint8

const (
	OriginUnspecified Origin = iota
	OriginUnknown
	OriginContextAssembly
	OriginExternalProvider
	OriginProviderConfiguration
	OriginProviderProtocol
	OriginProviderTransport
	OriginProviderOutputGuard
	OriginToolInfrastructure
	OriginToolExecution
	OriginToolGuard
	OriginToolPolicy
	OriginApprovalTransport
	OriginApprovalExpiry
	OriginAutomationPolicy
	OriginWorkerRuntime
	OriginDispatch
	OriginRecovery
	OriginOrchestratorInternal
	OriginClientLifecycle
)

// RetryClass is internal dispatch policy. It is never a user-facing promise
// that repeating the request is safe, and it never becomes public outcome text.
type RetryClass uint8

const (
	RetryClassUnspecified RetryClass = iota
	RetryClassUnknown
	RetryClassNever
	RetryClassSameRunTransient
)

// Reason is the closed public outcome vocabulary persisted in
// agent_runs.outcome_reason and projected into RunState.
type Reason string

const (
	ReasonNone                   Reason = "none"
	ReasonUnknown                Reason = "unknown"
	ReasonLegacyUnknown          Reason = "legacy_unknown"
	ReasonCompletedNoContent     Reason = "completed_no_content"
	ReasonUserCancelled          Reason = "user_cancelled"
	ReasonAbandoned              Reason = "abandoned"
	ReasonExpired                Reason = "expired"
	ReasonContextLimit           Reason = "context_limit"
	ReasonProviderFailure        Reason = "provider_failure"
	ReasonToolFailure            Reason = "tool_failure"
	ReasonPolicyDenied           Reason = "policy_denied"
	ReasonRetriesExhausted       Reason = "retries_exhausted"
	ReasonRecoveryInterrupted    Reason = "recovery_interrupted"
	ReasonSideEffectUncertain    Reason = "side_effect_uncertain"
	ReasonApprovalDeliveryFailed Reason = "approval_delivery_failed"
	ReasonInternalFailure        Reason = "internal_failure"
)

const (
	// CodeUnknown replaces any code that is not in the allowlist. Keeping the
	// reported code would reopen the text channel this package exists to close.
	CodeUnknown = "unknown"
	// CodeClientCancelled is the only cancellation code the current transport
	// path can justify.
	CodeClientCancelled = "client_cancelled"
	// CodeUserCancelled identifies an explicit user cancellation.
	CodeUserCancelled = string(ReasonUserCancelled)
	// CodeQueueWaitExpired is TUR-010's overall queue-age bound: the run spent
	// longer in the queue, in total, than the configured maximum, whatever the
	// reason nobody picked it up.
	CodeQueueWaitExpired = "queue_wait_expired"
	// CodeQueueNoCompatibleWorker is TUR-010's narrower bound: no live worker
	// satisfied the run's frozen route for longer than the configured
	// no-worker timeout.
	CodeQueueNoCompatibleWorker = "queue_no_compatible_worker"
	// CodeParentRunEnded is a delegated task stopped because the turn that
	// asked for it failed or was cancelled before it finished.
	CodeParentRunEnded = "parent_run_ended"
	// CodeEgressConsentDeclined is a delegated task that was never run because
	// the user declined the tools that leave the machine which it required.
	CodeEgressConsentDeclined = "egress_consent_declined"
	// CodeProfileGrantRevoked is a delegated task that was never run because
	// its specialist was disabled, re-granted at another revision, or changed
	// on disk before a worker took it.
	CodeProfileGrantRevoked = "profile_grant_revoked"
	// CodeOwnerQuiet is unattended work the owner's quiet switch stopped: a
	// queued run its drain cancelled, or one cancelled instead of being sent
	// back to the queue while quiet was on.
	CodeOwnerQuiet = "owner_quiet"
	// CodeArtifactHandoffFailed is a delegated task whose sandbox file handoff
	// could not be copied into its child workspace before dispatch.
	CodeArtifactHandoffFailed = "artifact_handoff_failed"
)

// QueueWaitReason is the closed vocabulary persisted in
// agent_runs.queue_wait_reason and projected into RunState.queue_wait_reason.
//
// It is deliberately narrow. QueueWaitNone covers every run whose route at
// least one live worker satisfies — the run is waiting its turn, or waiting for
// a busy worker to free a slot, and neither is worth interrupting a user about.
// QueueWaitNoCompatibleWorker is the one ongoing condition a user can act on,
// and the only one that starts the no-worker deadline. QueueWaitQueueTimeout is
// terminal-only and never describes a run that is still waiting.
type QueueWaitReason string

const (
	QueueWaitNone               QueueWaitReason = "none"
	QueueWaitNoCompatibleWorker QueueWaitReason = "no_compatible_worker"
	// QueueWaitQueueTimeout is written only by the terminal transition of a run
	// whose overall queue-age bound ran out. It is what tells a reader that an
	// EXPIRED run expired in the queue rather than on an approval, which the
	// outcome vocabulary alone cannot say.
	QueueWaitQueueTimeout QueueWaitReason = "queue_timeout"
)

// QueueTimeoutPolicy is what the operator chose to happen when a queued run
// runs out of the time it is allowed to wait.
//
// Both values are terminal. There is deliberately no pause value: a durable
// paused queue would need a public lifecycle of its own and an explicit resume
// RPC, and the one existing state that looks like a pause — waiting_approval —
// belongs to an approval a human was actually asked for and must not be
// repurposed as a generic hold.
type QueueTimeoutPolicy string

const (
	QueueTimeoutPolicyFail   QueueTimeoutPolicy = "fail"
	QueueTimeoutPolicyCancel QueueTimeoutPolicy = "cancel"
)

// KnownQueueTimeoutPolicy reports whether a configured string names a policy
// this build implements.
func KnownQueueTimeoutPolicy(value string) bool {
	switch QueueTimeoutPolicy(value) {
	case QueueTimeoutPolicyFail, QueueTimeoutPolicyCancel:
		return true
	default:
		return false
	}
}

// ErrUnsupportedNotice rejects a run-step notice that is not fully allowlisted.
// It names the class of problem and never the rejected values.
var ErrUnsupportedNotice = errors.New("unsupported run step notice")

// ErrUnsupportedQueueOutcome rejects a queue-bound terminal outcome built from
// a code outside TUR-010's two. It names the class of problem, never the code.
var ErrUnsupportedQueueOutcome = errors.New("unsupported queue wait outcome")

// MaxNoticeAttempts bounds notice counters so a caller cannot smuggle an
// arbitrary number into a public payload.
const MaxNoticeAttempts = 1000

// Failure is a normalized run or subsidiary failure.
//
// A Failure whose Reason is ReasonNone describes a nonterminal dispatch
// condition: it explains a requeue and must not terminalize a run. A Failure
// whose Reason is ReasonAbandoned describes the ambiguous transport-loss path
// and belongs on a cancellation transition, not a failed one.
//
// The accessors normalize on read so the Go zero value cannot be mistaken for a
// benign outcome. A zero Failure reaches a reader whenever a map lookup misses,
// a struct field is never assigned, or a caller keeps the value a rejecting
// constructor returned; reporting an unspecified origin and an empty reason
// there would read as "nothing failed" and, worse, as the nonterminal dispatch
// condition that leaves a run unterminalized.
type Failure struct {
	origin Origin
	code   string
	reason Reason
	retry  RetryClass
}

func (f Failure) Origin() Origin {
	if f.origin == OriginUnspecified {
		return OriginUnknown
	}
	return f.origin
}

func (f Failure) Code() string {
	if f.code == "" {
		return CodeUnknown
	}
	return f.code
}

func (f Failure) Reason() Reason {
	if f.reason == "" {
		return ReasonInternalFailure
	}
	return f.reason
}

func (f Failure) RetryClass() RetryClass { return normalizeRetryClass(f.retry) }

// Cancellation is a normalized run cancellation.
//
// Its accessors normalize on read for the same reason Failure's do, but its
// closed default is the abandonment this transport path can actually justify:
// the zero value describes a run whose client went away, so it reports the
// client-lifecycle origin and the abandoned reason rather than an unspecified
// origin or any claim of user intent.
type Cancellation struct {
	origin Origin
	code   string
	reason Reason
}

func (c Cancellation) Origin() Origin {
	if c.origin == OriginUnspecified {
		return OriginClientLifecycle
	}
	return c.origin
}

func (c Cancellation) Code() string {
	if c.code == "" {
		return CodeClientCancelled
	}
	return c.code
}

func (c Cancellation) Reason() Reason {
	if c.reason == "" {
		return ReasonAbandoned
	}
	return c.reason
}

// AbandonedCancellation describes transport loss, never explicit user intent.
func AbandonedCancellation() Cancellation {
	return Cancellation{origin: OriginClientLifecycle, code: CodeClientCancelled, reason: ReasonAbandoned}
}

// UserCancellation is reserved for the explicit, authenticated cancel RPC.
func UserCancellation() Cancellation {
	return Cancellation{origin: OriginClientLifecycle, code: CodeUserCancelled, reason: ReasonUserCancelled}
}

// ParentEndedCancellation stops a delegated task whose parent turn failed or
// was cancelled. The orchestrator gives up on the task's behalf, so its reason
// is abandoned, not user_cancelled, even when the user cancelled the turn:
// they did not cancel this task.
func ParentEndedCancellation() Cancellation {
	return Cancellation{origin: OriginOrchestratorInternal, code: CodeParentRunEnded, reason: ReasonAbandoned}
}

// ProfileGrantRevokedCancellation withdraws a delegated task, never run, whose
// specialist no longer holds the grant the task was created under. The
// orchestrator withdraws it, so the reason is abandoned: the user changed the
// profile, they did not cancel this task.
func ProfileGrantRevokedCancellation() Cancellation {
	return Cancellation{origin: OriginOrchestratorInternal, code: CodeProfileGrantRevoked, reason: ReasonAbandoned}
}

// OwnerQuietCancellation stops unattended work while the owner's quiet switch
// is on: a queued run the drain cancels, or one that would otherwise go back
// to the queue. The orchestrator stops it on the owner's behalf, so the reason
// is abandoned: the owner turned quiet on, they did not cancel this run.
func OwnerQuietCancellation() Cancellation {
	return Cancellation{origin: OriginOrchestratorInternal, code: CodeOwnerQuiet, reason: ReasonAbandoned}
}

// EgressConsentDeclinedCancellation ends a delegated task, never run, whose
// specialist requires tools that leave the machine the user declined to let it
// use. The user chose, so the origin is the client; the reason is still
// abandoned, because user_cancelled belongs to the explicit cancel RPC alone.
func EgressConsentDeclinedCancellation() Cancellation {
	return Cancellation{origin: OriginClientLifecycle, code: CodeEgressConsentDeclined, reason: ReasonAbandoned}
}

// QueueTimeoutCancellation is the cancellation half of TUR-010's configurable
// queue policy: the operator chose to end an over-waiting run as cancelled
// rather than failed.
//
// The reason is abandoned, not user_cancelled. Nobody asked for this — the
// orchestrator gave up on the run's behalf — and the rule above still stands:
// user intent may only be claimed once an explicit typed cancel RPC exists. The
// code says which bound ran out, and an unrecognized one is refused rather than
// smuggled into a durable column, on the same terms NormalizeFailure applies to
// a code it does not know.
func QueueTimeoutCancellation(code string) (Cancellation, error) {
	switch code {
	case CodeQueueWaitExpired, CodeQueueNoCompatibleWorker:
		return Cancellation{origin: OriginDispatch, code: code, reason: ReasonAbandoned}, nil
	default:
		return Cancellation{}, ErrUnsupportedQueueOutcome
	}
}

// QueueTimeoutFailure is the failure half of the same policy.
func QueueTimeoutFailure(code string) (Failure, error) {
	switch code {
	case CodeQueueWaitExpired, CodeQueueNoCompatibleWorker:
		return NormalizeFailure(OriginDispatch, code, RetryClassNever), nil
	default:
		return Failure{}, ErrUnsupportedQueueOutcome
	}
}

// ArtifactHandoffFailedFailure marks a delegated task whose requested sandbox
// artifact copies could not be materialized in the child workspace.
func ArtifactHandoffFailedFailure() Failure {
	return NormalizeFailure(OriginToolInfrastructure, CodeArtifactHandoffFailed, RetryClassNever)
}

// NoticeCategory is the allowlisted vocabulary for rewritten failure-like
// agent.run.step notices. Nonfailure notices keep their existing governed path.
type NoticeCategory string

const (
	NoticeDispatchRetry     NoticeCategory = "dispatch_retry"
	NoticeRecoveryRetry     NoticeCategory = "recovery_retry"
	NoticeRecoveryExhausted NoticeCategory = "recovery_exhausted"
)

// ApprovalFailureCategory maps an approval event type to the single category
// that event is allowed to carry, and reports whether the type is a failure
// event at all.
//
// The category is read off the event type the server chose, never off a failure
// code that arrived from somewhere else. An approval that ends in denial ended
// because policy said no; an approval that ends in expiry ended because it was
// no longer usable. Both facts are fully determined by which event is being
// written, so deriving the category from anything else can only introduce
// disagreement — and did: two hand-built expiry payloads once labelled
// themselves with the run's own failure reason and with side_effect_uncertain,
// neither of which describes an approval.
//
// It lives here, beside the vocabulary itself, because both the live writers
// and the migration that rewrites historical rows must answer this question
// identically. If they answered it separately they could drift, and a client
// would be able to tell a migrated approval.expired from a freshly written one.
//
// The non-failure approval events (requested, approved, consumed) get no
// category: there is no failure to categorize, and inventing one would make a
// granted approval indistinguishable from a refused one to a reader that
// filters on the key's presence.
func ApprovalFailureCategory(eventType string) (Reason, bool) {
	switch eventType {
	case "approval.denied":
		return ReasonPolicyDenied, true
	case "approval.expired":
		return ReasonExpired, true
	default:
		return "", false
	}
}

// ToolCallFailureCategory is the same rule for a tool call's terminal event,
// and exists for the same reason: the live writer and the 0011 rewrite must
// answer it identically or a client could tell a migrated tool.call.failed from
// a freshly written one.
//
// A tool call that ends denied was refused by policy; one that ends failed
// broke while running. Which event is being written settles that, so no code
// the beacon carried — and no message it carried — participates. tool.call.
// started and tool.call.completed describe no failure and get no category.
func ToolCallFailureCategory(eventType string) (Reason, bool) {
	switch eventType {
	case "tool.call.failed":
		return ReasonToolFailure, true
	case "tool.call.denied":
		return ReasonPolicyDenied, true
	default:
		return "", false
	}
}

// StepNotice is a failure-like run-step projection: a category plus bounded
// counters. It accepts no display string, so the sentence a reader shows has to
// be derived from the category rather than persisted by the backend. Flutter
// derives localized notice copy from the category and bounded counters.
type StepNotice struct {
	category    NoticeCategory
	attempt     int32
	maxAttempts int32
}

func (n StepNotice) Category() NoticeCategory { return n.category }
func (n StepNotice) Attempt() int32           { return n.attempt }
func (n StepNotice) MaxAttempts() int32       { return n.maxAttempts }

// Valid reports whether this notice came from NewStepNotice. Unlike a failure or
// a cancellation, a notice has no honest closed default: its category, attempt,
// and budget are all load-bearing, and defaulting an uninitialized value to
// "dispatch retry, attempt 1 of 1" would persist a retry that never happened.
// So the zero value stays zero and answers false here, and every projection or
// writer must reject an invalid notice instead of emitting one.
func (n StepNotice) Valid() bool {
	_, err := NewStepNotice(n.category, n.attempt, n.maxAttempts)
	return err == nil
}

// NewStepNotice builds a notice or fails closed. attempt is the attempt this
// notice is about and maxAttempts is the configured budget, so a valid notice
// always satisfies 1 <= attempt <= maxAttempts <= MaxNoticeAttempts.
func NewStepNotice(category NoticeCategory, attempt int32, maxAttempts int32) (StepNotice, error) {
	switch category {
	case NoticeDispatchRetry, NoticeRecoveryRetry, NoticeRecoveryExhausted:
	default:
		return StepNotice{}, ErrUnsupportedNotice
	}
	if attempt < 1 || maxAttempts < 1 || maxAttempts > MaxNoticeAttempts || attempt > maxAttempts {
		return StepNotice{}, ErrUnsupportedNotice
	}
	return StepNotice{category: category, attempt: attempt, maxAttempts: maxAttempts}, nil
}

type failureKey struct {
	origin Origin
	code   string
}

// failureReasons is the approved mapping. Every entry is a code this codebase
// actually writes today, paired with the origin its reporting call site knows.
var failureReasons = map[failureKey]Reason{
	// Run-terminal codes.
	{OriginContextAssembly, "message_fetch_failed"}:              ReasonInternalFailure,
	{OriginContextAssembly, "attachment_fetch_failed"}:           ReasonInternalFailure,
	{OriginExternalProvider, "external_agent_unavailable"}:       ReasonProviderFailure,
	{OriginProviderConfiguration, "model_provider_unavailable"}:  ReasonProviderFailure,
	{OriginProviderConfiguration, "harness_unavailable"}:         ReasonProviderFailure,
	{OriginProviderProtocol, "harness_auth_failed"}:              ReasonProviderFailure,
	{OriginProviderProtocol, "harness_protocol_error"}:           ReasonProviderFailure,
	{OriginProviderProtocol, "harness_invalid_request"}:          ReasonProviderFailure,
	{OriginProviderTransport, "harness_timeout"}:                 ReasonProviderFailure,
	{OriginProviderTransport, "harness_spawn_failed"}:            ReasonProviderFailure,
	{OriginProviderTransport, "harness_premature_eof"}:           ReasonProviderFailure,
	{OriginProviderTransport, "harness_process_failed"}:          ReasonProviderFailure,
	{OriginProviderOutputGuard, "harness_output_limit_exceeded"}: ReasonProviderFailure,
	{OriginToolPolicy, "harness_governance_violation"}:           ReasonPolicyDenied,
	{OriginClientLifecycle, "harness_cancelled"}:                 ReasonAbandoned,
	{OriginToolInfrastructure, "tool_discovery_failed"}:          ReasonToolFailure,
	{OriginToolInfrastructure, CodeArtifactHandoffFailed}:        ReasonToolFailure,
	{OriginContextAssembly, "context_budget_exceeded"}:           ReasonContextLimit,
	{OriginProviderTransport, "model_timeout"}:                   ReasonProviderFailure,
	{OriginProviderTransport, "model_stream_failed"}:             ReasonProviderFailure,
	{OriginProviderOutputGuard, "model_output_limit_exceeded"}:   ReasonProviderFailure,
	{OriginProviderProtocol, "model_unavailable"}:                ReasonProviderFailure,
	{OriginProviderProtocol, "model_auth_failed"}:                ReasonProviderFailure,
	{OriginProviderProtocol, "model_request_failed"}:             ReasonProviderFailure,
	{OriginExternalProvider, "model_error"}:                      ReasonProviderFailure,
	{OriginProviderProtocol, "model_quota_exceeded"}:             ReasonProviderFailure,
	{OriginProviderProtocol, "model_bad_chunk"}:                  ReasonProviderFailure,
	{OriginProviderTransport, "model_stream_error"}:              ReasonProviderFailure,
	{OriginToolExecution, "tool_call_failed"}:                    ReasonToolFailure,
	{OriginToolGuard, "tool_call_limit_exceeded"}:                ReasonToolFailure,
	{OriginToolGuard, "tool_result_limit_exceeded"}:              ReasonToolFailure,
	{OriginWorkerRuntime, "runtime_error"}:                       ReasonInternalFailure,
	{OriginDispatch, "retries_exhausted"}:                        ReasonRetriesExhausted,
	{OriginRecovery, "job_timeout"}:                              ReasonRecoveryInterrupted,
	{OriginRecovery, "side_effect_uncertain"}:                    ReasonSideEffectUncertain,
	{OriginApprovalTransport, "approval_delivery_failed"}:        ReasonApprovalDeliveryFailed,
	{OriginApprovalExpiry, "approval_expired"}:                   ReasonExpired,
	{OriginAutomationPolicy, "automation_approval_failed"}:       ReasonPolicyDenied,
	{OriginAutomationPolicy, "automation_tool_not_allowlisted"}:  ReasonPolicyDenied,
	// TUR-026a: the owner deleted or disabled the automation, or narrowed its
	// allowlist, while its run was still underway.
	{OriginAutomationPolicy, "automation_grant_revoked"}: ReasonPolicyDenied,
	// PRO-001d: the watch was disabled, deleted, left auto mode, or narrowed
	// its scope/predicate while an automatic watch run was underway.
	{OriginAutomationPolicy, "watch_grant_revoked"}: ReasonPolicyDenied,
	// TUR-026c: the run already spent an approval on this exact call, most
	// often in an attempt that ended in a retryable failure and was requeued.
	{OriginAutomationPolicy, "unattended_repeat_blocked"}: ReasonPolicyDenied,
	{OriginToolPolicy, "egress_decision_required"}:        ReasonPolicyDenied,
	{OriginToolPolicy, "egress_decision_invalid"}:         ReasonPolicyDenied,
	{OriginClientLifecycle, "client_cancelled"}:           ReasonAbandoned,
	// TUR-010 queue bounds. Both are an expiry: the run was accepted, waited,
	// and ran out of the time the operator allowed it to wait. Which bound it
	// ran out of is recorded by the queue_wait_reason that same terminal
	// transition asserts, rather than by forking the public outcome vocabulary.
	{OriginDispatch, CodeQueueWaitExpired}:        ReasonExpired,
	{OriginDispatch, CodeQueueNoCompatibleWorker}: ReasonExpired,

	// Nonterminal dispatch conditions: the run keeps outcome none while its
	// lifecycle moves through recovering or queued. Terminalizing an exhausted
	// budget is the recovery path's decision, reported under its own code.
	{OriginDispatch, "worker_busy"}:        ReasonNone,
	{OriginDispatch, "worker_unavailable"}: ReasonNone,

	// Subsidiary codes. They do not decide the run outcome, but their durable
	// public payloads are normalized before write.
	{OriginToolPolicy, "tool_policy_decision_failed"}:     ReasonPolicyDenied,
	{OriginToolPolicy, "tool_policy_decision_invalid"}:    ReasonPolicyDenied,
	{OriginApprovalTransport, "approval_wait_failed"}:     ReasonApprovalDeliveryFailed,
	{OriginToolExecution, "mcp_call_failed"}:              ReasonToolFailure,
	{OriginToolInfrastructure, "mcp_transport_failed"}:    ReasonToolFailure,
	{OriginToolInfrastructure, "unknown_tool"}:            ReasonToolFailure,
	{OriginToolPolicy, "unknown_tool"}:                    ReasonPolicyDenied,
	{OriginToolInfrastructure, "tool_runner_unavailable"}: ReasonToolFailure,
	{OriginRecovery, "worker_unavailable"}:                ReasonRecoveryInterrupted,
	{OriginClientLifecycle, "cancelled"}:                  ReasonAbandoned,
}

// NormalizeFailure maps a typed report onto the approved outcome vocabulary.
// An unrecognized origin fails closed to an internal failure; an unrecognized
// code keeps its typed origin family but drops to that family's generic
// outcome, and its retry request is ignored because nothing about the pair is
// known well enough to justify retrying.
func NormalizeFailure(origin Origin, code string, retry RetryClass) Failure {
	typedOrigin, recognized := recognizedOrigin(origin)
	if !recognized {
		return Failure{origin: OriginUnknown, code: CodeUnknown, reason: ReasonInternalFailure, retry: RetryClassNever}
	}
	reason, allowlisted := failureReasons[failureKey{origin: typedOrigin, code: code}]
	if !allowlisted {
		return Failure{
			origin: typedOrigin,
			code:   CodeUnknown,
			reason: unknownCodeReason(typedOrigin),
			retry:  RetryClassNever,
		}
	}
	return Failure{origin: typedOrigin, code: code, reason: reason, retry: normalizeRetryClass(retry)}
}

// NormalizeRuntimeFailure adapts a worker report. It switches on generated enum
// values and sends every unrecognized numeric to the domain unknown through the
// default arm, so a newer worker's enum value can never panic here, be rendered
// as a number, or widen retrying. It never calls a generated name accessor.
func NormalizeRuntimeFailure(origin turingv1.FailureOrigin, code string, retry turingv1.AutomaticRetryClass) Failure {
	return NormalizeFailure(originFromProto(origin), code, retryClassFromProto(retry))
}

func originFromProto(origin turingv1.FailureOrigin) Origin {
	switch origin {
	case turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY:
		return OriginContextAssembly
	case turingv1.FailureOrigin_FAILURE_ORIGIN_EXTERNAL_PROVIDER:
		return OriginExternalProvider
	case turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION:
		return OriginProviderConfiguration
	case turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL:
		return OriginProviderProtocol
	case turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT:
		return OriginProviderTransport
	case turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD:
		return OriginProviderOutputGuard
	case turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_INFRASTRUCTURE:
		return OriginToolInfrastructure
	case turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_EXECUTION:
		return OriginToolExecution
	case turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_GUARD:
		return OriginToolGuard
	case turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY:
		return OriginToolPolicy
	case turingv1.FailureOrigin_FAILURE_ORIGIN_APPROVAL_TRANSPORT:
		return OriginApprovalTransport
	case turingv1.FailureOrigin_FAILURE_ORIGIN_APPROVAL_EXPIRY:
		return OriginApprovalExpiry
	case turingv1.FailureOrigin_FAILURE_ORIGIN_AUTOMATION_POLICY:
		return OriginAutomationPolicy
	case turingv1.FailureOrigin_FAILURE_ORIGIN_WORKER_RUNTIME:
		return OriginWorkerRuntime
	case turingv1.FailureOrigin_FAILURE_ORIGIN_DISPATCH:
		return OriginDispatch
	case turingv1.FailureOrigin_FAILURE_ORIGIN_RECOVERY:
		return OriginRecovery
	case turingv1.FailureOrigin_FAILURE_ORIGIN_ORCHESTRATOR_INTERNAL:
		return OriginOrchestratorInternal
	case turingv1.FailureOrigin_FAILURE_ORIGIN_CLIENT_LIFECYCLE:
		return OriginClientLifecycle
	default:
		return OriginUnknown
	}
}

func retryClassFromProto(retry turingv1.AutomaticRetryClass) RetryClass {
	switch retry {
	case turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_SAME_RUN_TRANSIENT:
		return RetryClassSameRunTransient
	default:
		return RetryClassNever
	}
}

// recognizedOrigin reports whether an origin is a real reporting site. The
// unspecified value means the field was absent, the unknown value means a
// newer reporter chose something this build cannot interpret, and an
// out-of-range value means the same thing from Go callers.
func recognizedOrigin(origin Origin) (Origin, bool) {
	if origin <= OriginUnknown || origin > OriginClientLifecycle {
		return OriginUnknown, false
	}
	return origin, true
}

func unknownCodeReason(origin Origin) Reason {
	switch origin {
	case OriginExternalProvider, OriginProviderConfiguration, OriginProviderProtocol,
		OriginProviderTransport, OriginProviderOutputGuard:
		return ReasonProviderFailure
	case OriginToolInfrastructure, OriginToolExecution, OriginToolGuard, OriginToolPolicy:
		return ReasonToolFailure
	default:
		return ReasonInternalFailure
	}
}

func normalizeRetryClass(retry RetryClass) RetryClass {
	if retry == RetryClassSameRunTransient {
		return RetryClassSameRunTransient
	}
	return RetryClassNever
}
