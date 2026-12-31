# Worker capability routing

**Status:** Shipped. This file describes behavior present in this checkout; it
is not a record of what is merged to `main`. The bounded waiting policy for work
that is accepted and then loses its workers is TUR-010's, and lives in
[bounded queue waiting](queue-wait.md).

## Purpose

The orchestrator must know whether connected workers can execute a requested route
before it persists a message or job. The same information must guide dispatch after
the job is queued and explain when a previously available route disappears.

TUR-018 is limited to capability advertisement, registry lifecycle, validation,
dispatch filtering, and queue notices. It does not add delegation, agent handoff,
connectors, or durable worker membership.

## Protocol

`RuntimeWorkerReady` keeps its existing fields for worker-first rolling upgrades and
adds:

- a per-stream `registration_id`;
- one authoritative `WorkerCapabilities` snapshot.

The snapshot contains exact provider/model pairs, an operator-configured maximum
context-token ceiling for each model, supported local agent IDs, discovered tools,
maximum concurrent runs, and the exact external-agent credential names the runtime
can resolve. Credential names are routing metadata, never API keys. The coarse
`supports_external_agents` bit remains only for older orchestrators; current routing
authorization requires an exact credential-ref match. A modern worker reports both
the snapshot and the legacy ready fields so an older orchestrator can still accept it.
If a modern worker has no discovery callback, it reports `COMPLETE` with an
authoritative empty tool set so an older orchestrator cannot synthesize legacy tools.

`RuntimeWorkerCapabilitiesUpdated` replaces the complete snapshot for the current
registration. It never patches individual fields. Complete replacement makes tool or
model removal unambiguous and lets a capacity reduction take effect without merging
stale values. Updates with a different worker or registration identity fail.

Workers that predate the snapshot are accepted only when the orchestrator was created
with an explicit `LegacyCapabilityProfile`. The profile supplies exact configured
models, context ceilings, agent IDs, exact external-agent credential refs, and any
rollout-only fallback tool list; the ready message still supplies its tool snapshot and capacity.
The ready agent ID must be recognized and included in the profile. A completed empty
tool discovery is authoritative. A legacy ready message without tools uses only the
profile's explicit fallback list, and an empty list means no tool capability. There is
no "unknown means supported" path.

## Registry lifecycle

The registry is process-local because a capability is true only while its owning
runtime stream is live. Each entry is keyed by stable `worker_id` and owned by the
stream's `registration_id` plus its connection object.

- Ready inserts one entry. A second live registration for the same worker ID fails.
- A complete capability update persists its discovered-tool snapshot before replacing
  only the matching registration's live capability snapshot. Persistence failure
  leaves both views unchanged.
- Heartbeats refresh the connection timestamp but do not mutate capabilities.
- Dispatch and public configuration views ignore entries past the heartbeat lease.
- If registration persistence or initial queue reconciliation fails after the worker
  becomes visible, normal teardown fences the registration and requeues every claim
  made during that window before the handshake returns an error.
- Recovery ticks publish capability-loss notices for queued routes whose worker
  heartbeat lease expires; a later heartbeat publishes restoration before dispatch.
- Disconnect or lease recovery removes only the matching owner, so teardown from an
  old stream cannot erase a replacement.
- Reconnect with a fresh registration restores the entry from the new ready snapshot.

Registry transitions are serialized. Readers take immutable snapshots, so routing
validation, dispatch, configuration APIs, and race-enabled tests never observe a
partially replaced capability set.

## Routing requirements and validation

`SendMessageRequest` adds optional exact tool requirements, a minimum context-token
ceiling, and a minimum advertised worker concurrency. Provider, model, and agent
remain the existing request fields. Defaults require no tools, no stated context
ceiling, and a worker whose maximum concurrency is at least one.

The repository resolves the session's effective route before writing any message,
run, job, or event. It invokes the runtime validator inside the enqueue transaction.
The validator requires one live worker whose single snapshot satisfies the complete
route:

1. local agent ID;
2. exact provider/model pair, unless this is an explicit external-agent route;
3. model context ceiling;
4. every requested `server/tool`;
5. minimum advertised concurrency;
6. exact external-agent credential ref when applicable.

Failure returns `FailedPrecondition` with a typed `RoutingUnavailableDetail` naming
the failed capability and requested value. A failed validation commits nothing.
Legacy workers are validated against their explicit profile rather than bypassing the
check. A legacy external-support boolean without an explicit credential-ref set
authorizes nothing. Credential-specific errors name only the requested ref and do not
enumerate other configured credential names. External-agent support carries no model
context guarantee, so any positive context requirement on an external route fails
closed.

The accepted requirements are frozen into the job payload. Dispatch claims only jobs
that match the selected worker's current snapshot. A route that was valid when
accepted therefore cannot be handed to an incompatible worker after capabilities
change. Coarse provider/model/context/tool/capacity predicates run in SQLite before
the final typed matcher, and each indexed probe of the claim reads at most one
compatible row, so an incompatible backlog is not decoded and rescanned for every
worker. The claim takes attended work first (TUR-027): its first probe reads attended
pending jobs alone (`jobs.unattended = 0`, on the partial `idx_jobs_attended_claim`),
and only when that finds nothing claimable does the second, the claim as it was,
consider every pending job, attended or not, on `idx_jobs_capability_claim`. While
the owner's quiet switch is on or its drain is pending (TUR-028a), the claim skips that
second probe, the only one that can claim unattended work, after one read of the
switch's two keys. Both
keep creation order and every predicate, a conversation's turn order included, so an
owner's turn behind an unattended run in its own conversation waits for that run, and
the run waits until no attended job elsewhere is claimable. Dispatch
reserves worker capacity without holding the worker lock while waiting for SQLite.
Dispatches are not serialized, so one that finds a worker's capacity held by claims in
flight skips it and marks it; a claim that comes back empty after such a skip restarts
the worker scan, because it may have read the queue before the skipping dispatch's job
committed. Without that hand-off the job waited for the next dispatch, which for an
idle worker is the reaper tick. A claim that ends in an error does not restart, and
leaves such a job to the next dispatch.
Immediately before assignment delivery, the sender revalidates the frozen route
against the current registration, heartbeat lease, and committed live snapshot; a
stale or incompatible claim is requeued instead of being sent. Capability fencing
occurs before execution and therefore does not consume the run's execution retry
budget. Pending-send recovery uses the same non-consuming rule, while recovery after
delivery remains an execution retry. If the serialized sender fails before
`stream.Send` starts, the orchestrator rolls back `sending` as confirmed-unsent without
charging an attempt; only a send that actually started becomes delivery-uncertain. A
post-claim fence restarts the worker scan so a compatible worker that appeared or became
idle during the claim can receive the run. Concurrent abort/recovery fences are benign,
and advisory notice failure at the delivery fence is logged without blocking redispatch.

## Team protocol version

`WorkerCapabilities.team_protocol_version` is the highest agent-team protocol
a worker honors. Zero is a worker that predates the team. Today's runtime
advertises 1 (`agent.TeamProtocolVersion`), opt-in through the worker's
`TeamProtocolVersion` option the same way `RemoteEgressDecisionVersion` is.
Version 1 is the specialist-job contract:

- `AgentJob.agent_profile` (field 24) is the specialist the job runs as. Its
  `instructions` are the system-role instruction **in place of** the persona.
  Neither the persona nor the user's pinned profile is ever sent with it, even
  when pinned: a child's job is to carry both withheld (spec §6.3), and the
  runtime drops them regardless. Unlike pinned memory the instructions are
  never omitted when the context is tight: they are mandatory for the context
  budget, which sizes the optional skill index around them (cutting it, with
  the usual disclosure), compacts tool results and trims history first, and a
  specialist whose instructions still do not fit fails with
  `context_budget_exceeded`. Its `max_tool_calls`, when set, lowers the run's
  tool-call limit below `TURING_MAX_TOOL_CALLS_PER_RUN` and never raises it.
- `AgentJob.enforce_selected_tools` (field 25) makes `selected_tools` binding
  without an egress decision. The model is offered exactly those tools; an
  empty set is no tools, never the full registry. The whole set is mandatory
  for the context budget the same way, so it is offered whole or the run fails
  with `context_budget_exceeded`, never quietly narrowed; a set naming a tool
  the worker cannot offer fails with `egress_decision_invalid` before any
  request, as a frozen egress set does. A call to anything else,
  built-in reads included, is refused before a beacon is posted, and the
  `/tool` debug shortcut is not available to a specialist or enforcing job.
- `AgentJob.skip_automatic_recall` (field 26) skips cross-conversation recall.
  A job with an `agent_profile` never recalls either way, so a specialist
  cannot be shown the user's other conversations by a producer that forgot
  the flag.
- History replay maps role-system rows, which only the orchestrator writes: a
  `delegation_results` message becomes a user-role message framed afresh as
  `DELEGATION_RESULTS` data (`egress.DelegationResultsFraming`), under its own
  64 KiB frame ceiling rather than the 16 KiB retrieval default, and cut
  visibly on a UTF-8 boundary past it. Any other role-system message is
  omitted, so an unrecognized one fails closed rather than reaching a model as
  system text.

The orchestrator does not rely on the worker for enforcement. It persists the
fields in the job payload (`agentProfile`, `enforceSelectedTools`,
`skipAutomaticRecall`, beside `selectedTools`; all absent on an ordinary turn)
and reads the selection back from that payload by run, never from a beacon or a
request (`repository.RunToolSelection`, served by the `idx_jobs_run` index
from migration 0025). For a job that enforces its set, the
BEFORE-beacon handler denies any tool outside it with reason
`tool_not_selected`, ahead of the worker-capability check and the policy, so a
safe built-in read is covered too. The memory, integration and registered-MCP
call paths refuse an out-of-set tool before any approval is spent or anything
is dispatched, and no approval is created for one.

A job that needs a team-protocol worker carries `minimumTeamProtocolVersion` in
its payload; the key is absent, and reads as 0, on every other job. The minimum
is enforced at the claim, not only at enqueue:

- `claimRoutingFilterSQL` keeps a row only while its minimum is at most the
  claiming worker's version, so an older worker skips it and still claims
  unrelated work. The tool set cannot stand in for this, because an empty
  selected set matches every model-compatible worker.
- The post-claim re-check and the delivery fence compare the claimed job's
  minimum with the worker's current snapshot. `AgentJob` does not carry the
  minimum, so the orchestrator keeps it on the assignment.
- `ValidateRouting` fails with `RoutingUnavailableDetail{kind: PROVIDER,
  requested: "team protocol v1"}` while no live worker meets it, and
  `EgressToolNames` intersects only the workers that do.
- `ListPendingRoutingWorkPage` copies the minimum, so TUR-010 reports such a
  job as unroutable rather than routable.

**The parent's roster.** With `TURING_AGENT_TEAM_ENABLED=true`, an attended
Turing turn on a local model is enqueued with the active specialists frozen into
its payload as `teamRoster` (the spec's `team_roster`, spelled like every other
payload key). It is built only while a team-protocol worker can serve the
turn's whole route (model, requested tools, context and capacity), and it
carries `minimumTeamProtocolVersion: 1` beside it, because an older worker would
run the parent without the team. When such a turn's tools are frozen by an
egress decision, the resolver first intersects the tools of the team-protocol
workers that can carry the decision, so one older worker cannot strip
`team/team.delegate` from the set; a consented send repeats the choice its
consent covered rather than reading the team again. A frozen set that still
lacks it means the turn carries no roster and no key, and so does a turn whose
last team-protocol worker left between the roster check and the enqueue: the
team is optional, so the turn is enqueued as it would have been without it.
The persisted roster, not the frozen tool set, decides whether a run may
delegate: a consented send keeps `team/team.delegate` in the set it was
consented with even when the team could not be read at send time, and such a
run is offered no team tool. The internal `TeamService.ListTeamTools` renders a run's
frozen roster, never the live profiles, as the `team.delegate` schema.

**The child job.** The internal `TeamService.CallTeamTool` is the one writer
of the specialist-job contract. For a running Turing run whose current
assignment attempt makes the call, and whose roster names the specialist at its
current revision, it creates in one transaction a hidden `delegation` session,
its first message (the brief: role `user`, content type `delegation_brief`,
Turing's task and context framed as `DELEGATION_BRIEF`), a queued job anchored on
that brief, a `delegations` row and `DELEGATION_STARTED` on the parent's
stream (carrying the task, so a card made from it needs no read), and then asks
the runtime to dispatch it.
The job's `userText` is the stored brief; it carries `agentProfile`,
`enforceSelectedTools` and `skipAutomaticRecall`, the profile's resolved tools as
both `selectedTools` and `requestedTools`, the profile's enabled and granted
skills, the pinned persona and profile withheld, no egress decision, and
`minimumTeamProtocolVersion: 1`, so only a team-protocol worker claims it. The
call checks the child's whole route with `ValidateRouting` first, so a child no
worker could claim is never queued. A retried tool call returns the delegation
it created. A specialist whose tools include some that leave the machine gets
its local tools in that job and waits, unclaimable, for the user to allow or
decline the rest for that task; allowing adds them and a decision bound to the
child run (see [remote-egress-policy.md](remote-egress-policy.md#a-specialists-task)).

**How the runtime offers it.** A worker built with the team client
(`GeneralAssistantTools.Team`) advertises `team/team.delegate` and
`team/team.ask` from constants, so the orchestrator accepts their beacons and
the names can enter frozen sets; the team is never in the cached tool registry,
because each run's schema belongs to one run. A frozen set is resolved with
`team/team.delegate` and `team/team.ask` set aside, so naming them never makes
the set unavailable, and the job's `selected_tools` is not changed. Then, per
run and never cached, the runtime asks `ListTeamTools(run_id)` when a chat run
may use `team.delegate` or a local specialist run may use `team.ask`, and
appends the enabled, non-disabled tool to the tools it offers. Continuations,
remote specialists, leaf specialists at max depth, and runs whose registry
already holds a tool of the same name are offered nothing; so is a run whose
listing fails or outlasts the tool timeout, because the team is optional. Both
`team.delegate` and `team.ask` go through the tool runner like any other — a
`team/*` beacon, the policy and, when it requires one, the user's approval —
and are dispatched to `CallTeamTool` with the job's assignment attempt and the
model's tool-call ID, only when that run's own tools included them; anywhere
else they are unknown tools, refused before a beacon.

**The join and the continuation.** Once the parent run has completed and
every task it delegated (or brokered via `team.ask`) has finished, the
transaction that finishes the last of them, child or parent, joins them: it
writes a role-system `delegation_results` message into the parent's session
(the chat conversation for Turing, or the asking specialist's hidden delegation
session for `team.ask`), unframed, with each task in the order it was asked
for, who did it, how it ended, and its result cut visibly on a UTF-8 boundary
to `TURING_DELEGATION_RESULT_MAX_BYTES`; it marks the delegations joined and
appends one `delegation.finished` each on the root chat stream; and each result
is also cut to what the parent's actual number of tasks leaves room for in the
64 KiB frame, so a delegation limit raised by a restart can never make the
frame cut the whole; and it queues the continuation, a run with
`continues_run_id` naming the parent (unique, so there is never a second),
anchored on the join. For a brokered `team.ask` join, the continuation runs in
the asking specialist's own session as that specialist (recording
`delegations.result_run_id` without Turing spending a relay model call); for an
external-agent chat turn that explicitly opted into local-only delegation, the
continuation uses the frozen local `ollama` model override so specialist
results stay on-machine. Continuations always carry `enforceSelectedTools`,
`skipAutomaticRecall`, `minimumTeamProtocolVersion: 1`, no egress decision, and
no team roster, so they never re-delegate or send specialist results off-machine.
Its tools were frozen onto the parent's job as `teamContinuation` beside the
roster: the tools of the parent's route on team-protocol workers, less the team,
egressing tools and disabled ones, and only those the parent's frozen set held.
Every later turn in a conversation that has delegated carries
`minimumTeamProtocolVersion: 1`, roster or not, because its history holds the
results and an older worker would replay them as system text; such a turn is
refused rather than handed to one, and a consented one freezes only the
team-protocol workers' tools. Nothing is joined while the parent's conversation
is being deleted or after any ancestor run in the chain has failed or been
cancelled.

**A turn that fails or is cancelled stops its tasks.** In the transaction that
fails or cancels a run, every task it delegated that has not finished is
cancelled as the orchestrator giving up on it: reason `abandoned`, code
`parent_run_ended`, never `user_cancelled`, even when the user cancelled the
turn. While the conversation is active, one role-system `delegation_notice`
message there names whose work was stopped; it is for the user alone, and
history replay omits it like every role-system message other than a join.
Nothing is joined, so there is no continuation and no `delegation.finished`.
The worker running a stopped task is told at once on the paths that report a
run's end — a cancel, a worker's failure report, its retries running out, an
approval decision or an approval that could not be delivered, a queue expiry —
and the stop is held exactly like a user's cancellation: a heartbeat does not
release the task's execution, nor does an exit report naming no version once the
task has been retried, a `Ready` that races the stop loses without the
worker being disconnected and is answered with the stop, and the recovery loop
tells the worker again while it still holds the task. A completed task is left
as it was.

**A specialist turned off or changed withdraws its queued tasks.** A task runs
only under the grant it was created with. The claim skips a task unless its
specialist's `agent_profile_settings` row is enabled and granted at the
task's `delegations.profile_revision`; disabling a profile, or granting it at
another revision, writes only that row, so from its commit no worker takes
the profile's queued or consent-held tasks however many there are, and work
queued behind them is still claimed. A re-enable restores a task only while
the grant is still at its revision: a re-grant at another revision never
does. The maintenance goroutine then withdraws them, in transactions of at
most 100 tasks that each re-read the setting through the same predicate, so
an interrupted pass resumes on the next tick with no marker. The profile file
is authority too: between a task's claim and its send, the runtime resolves
its specialist through the resolver `CallTeamTool` uses, outside every lock
and transaction, and a profile that is not Active at the task's revision (its
file deleted, an authority field edited, a requirement no longer met, or a
team folder it cannot read) withdraws the task before any worker is sent it,
releasing the claim's execution with it. Consent is refused, never signed or
recorded, for a task in the same state. Each is cancelled `profile_grant_revoked`
(reason `abandoned`, orchestrator-internal origin, never `user_cancelled`),
reports and joins like any other end, and its card says it "was not run because
its profile was disabled or changed". A task a worker already holds is never
withdrawn: it finishes under the authority it started with.

**The maintenance goroutine.** Background duties that must not depend on the
job reaper run on one goroutine (`orchestrator-go/internal/maintenance`, wired
in `app.New`), at `TURING_JOB_REAPER_INTERVAL_MS` or one minute, whichever is
shorter, and at one minute with the reaper off; never longer. Each tick runs
every registered duty once, in order, logging a failure and moving on. The
revocation batches above are its first duty.

**What the user sees.** Every change in what a task's card would show is a
`delegation.updated` (`TURING_EVENT_TYPE_DELEGATION_UPDATED = 25`) on the
parent's stream, appended in the transaction that made it: queued, working
(recovering is shown as working, so losing and regaining a worker reports
nothing), waiting for an approval (naming it in `approvalId`, and naming the
newer one when a task already waiting asks for another; once that approval is
approved the task still shows waiting, naming the next pending approval or none,
until its worker resumes), and how it ended, each with a one-line summary written by the orchestrator. None is
appended once the parent's conversation is being deleted. The public
`TeamService.ListDelegations(parent_session_id)` and `GetDelegation` read the
same view back, in the order the tasks were asked for: the specialist as the
task froze it, the task as the model wrote it (`delegations.task`, migration
0029), the state, the approval it waits on, how it ended, whether it was joined
and the continuation that answered. The internal facet refuses both.

**The app's cards.** The chat screen reads `ListDelegations` once when a
conversation opens, before it subscribes (bounded like the history read), and
gives each asking turn one block of cards after that turn's last answer row,
moved down when a later row of the same answer streams in below it. That snapshot is newer than every event the
subscription replays, so replayed `delegation.*` events are then skipped; a
server that refuses the read leaves the replayed events to build the cards.
Each live event replaces a card's state, summary and approval, and every live
event reporting a task ended asks for the newest messages again — even for a
card the snapshot already showed ended, since the turn may have stopped between
the two startup reads — which brings in a stop notice or the join. **Cancel**
is the public `ChatService.CancelRun` on the task's own session and run, so its
join says "cancelled by you"; a refused or unavailable cancellation is reported.
**View work** reads that session
with `ListMessages`, leaving out the brief. A waiting task's approval travels on
the task's own stream, so the screen follows the card instead: it reads the
approval named in `approvalId` (only while still pending) and shows the
existing approval card on the task's card, labelled with the specialist, or in
the approval dock when the turn's answer is older than the loaded page. A read
that fails leaves a "Load approval" action in the same place, because the task
may send no further update while it waits. The join
renders as a collapsed "Results from the team" row and a notice as a status
line, each in the page's order even when the answer from the results streamed
in before the resync that brought them returned, and the continuation's answer carries a chip naming who helped.
A task waiting for consent names the tools it wants on its card. **Allow…**
reads its disclosure with `PrepareDelegationEgress` and shows the send's consent
dialog, naming the specialist, and records an allowed one with
`DecideDelegationEgress`; **Run without** (or **Decline (stops the task)** when
the specialist requires the tools) records none. One decision per card is open
at a time, a deleted conversation offers neither, and the card takes the
orchestrator's answer at once, unless an update already moved the task on. A refusal the orchestrator explains, such as tools that
changed since they were shown, is reported in its words.

## Run ownership and version fencing

Each delivered `AgentJob` includes the run's `expected_state_version` and durable
`assignment_attempt_id`. The worker echoes the expected version on completion or
failure and echoes the attempt ID on approval resume. The orchestrator validates
run, worker, attempt, correlated assistant message, and expected version before
one canonical transition can commit. Matching duplicate reports are write-free;
a stale or conflicting predecessor is fenced.

Requeue behavior depends on delivery evidence read inside the repository
transaction. A `pending_send` assignment, or a proven release by the
authenticated current attempt, may commit the direct `running -> queued` edge.
A delivered, uncertain, fenced, expired, or otherwise unresolved assignment
must commit `running/waiting_approval -> recovering` before it can return to the
queue. Neither path spans stream delivery, model work, or tool work.

An approval decision does not itself resume execution. The worker first sends
`RuntimeApprovalResumeReady` only after it has accepted the decision and restored
the matching attempt to a paused boundary. The orchestrator validates the run,
approval, worker, attempt, and pre-transition version, commits
`waiting_approval -> running`, and returns
`RuntimeApprovalResumeAccepted` with the new version. The worker continues only
after receiving Accepted. Failed Accepted delivery fences the committed running
state to recovering; a same-identity Ready retry replays the exact Accepted
without another transition.

Scheduled runs use the same validator before creating a session, message, run, or job.
An unavailable occurrence advances its schedule and records `routing_unavailable`
as a durable automation audit occurrence instead of creating work that cannot
currently execute. Successful external automation runs publish their already-durable
routing notices live after the queued event, matching interactive enqueue behavior.

## Capability loss and queue notices

After every insert, replacement, or removal, the runtime compares queued routes
against the registry before and after the transition.

- Supported to unsupported appends an `agent.run.step` notice that names the
  unavailable capability and records `routing_capability_unavailable`.
- Unsupported to supported appends a restoration notice and immediately retries
  dispatch.

Only pending jobs with queued runs are considered. The same scan also records
TUR-010's durable queue truth on each run it inspects and applies the configured
waiting bounds; the advisory notices below and that durable state are written
independently, because a notice decides whether to interrupt a user and the
durable state is what a reopened conversation reads. Notice insertion repeats those
conditions atomically at the SQLite write boundary, so work claimed after a scan does
not receive a stale loss or restoration notice. An already delivered run keeps its
frozen assignment; reducing capacity or removing a model does not cancel work already
executing. Stream disconnect reconciliation continues to own notices and retries for
assigned runs.

The before/after comparison tracks whether each loss was actually published, so a
restart seed cannot suppress the first actionable notice. Enqueue callers recheck
pending routes after commit to close the capability-loss race between validation and
persistence. Deduplication advances after each committed notice, even if a later notice
in the same refresh fails. Queue refreshes use an indexed keyset scan in bounded pages
and a five-second deadline, so retries neither duplicate transitions nor monopolize the
registry lock indefinitely. Idempotent snapshots do not duplicate notices.
Notice refresh is advisory after durable queue, registration, capability, lease, or
recovery state commits: a failure is logged but does not tear down a healthy worker or
prevent dispatch. Chat and automation enqueue paths dispatch first, so a bounded notice
scan cannot delay newly durable work. Capability-transition refreshes remain ordered
before dispatch so pending loss/restoration notices cannot race the assignment out of
the queue; their scan is paged and bounded to five seconds. Later lifecycle and recovery
passes retry notice state. A reconnecting runtime does not advertise capacity until
executors cancelled with the previous stream have actually drained, preventing a
requeued assignment from colliding with stale local run state. On orchestrator restart
the empty registry is restored by worker reconnects; queued routes receive restoration
notices and become dispatchable again.

## Configuration APIs

`SessionService.GetConfig` and `ListAgents` combine configured defaults with live
registry snapshots:

- providers remain listed but are enabled only when a live worker advertises them;
- provider entries expose the currently advertised exact models and context ceilings;
- each provider default is the configured model when live, otherwise the first
  deterministic live model (or empty when the provider is unavailable);
- chat requests and scheduled automations that omit a model resolve through that same
  live default before validation and enqueue;
- known agents remain listed with an explicit availability flag;
- tools come from the union of live worker tool snapshots; persisted discovery rows
  are filtered against that union so disconnect or lease expiry cannot expose stale
  tools.

The context ceilings are routing guarantees configured on the runtime. They are not
inferred from provider marketing metadata or guessed from a model name.

## Test contract

Tests must fail without the implementation for:

- unsupported provider, model, tool, agent, context ceiling, and minimum concurrency
  before any enqueue persistence;
- exact external credential refs across enqueue validation, SQL claim filtering, and
  final delivery fencing, without exposing the worker's other refs;
- exact typed error details;
- legacy-profile and ready-agent validation without an allow-all or implicit tool
  fallback outside the profile;
- multi-worker dispatch selecting only a compatible worker;
- capacity reduction and model/tool loss while work is queued;
- pending-only queue-notice insertion when a scan races with assignment;
- disconnect loss notices and reconnect restoration notices;
- duplicate live registration rejection and owner-safe replacement;
- authoritative capability replacement and mismatched-registration rejection;
- tool-persistence failure preserving the previous live snapshot and assignment-send
  revalidation against the committed replacement;
- worker reconnect advertising a fresh registration and complete snapshot;
- reconnect waiting for prior-stream executors to drain before advertising capacity;
- modern no-discovery workers reporting an authoritative empty tool set;
- capability-fence requeues preserving execution attempts;
- pending-send teardown/recovery preserving attempts and heartbeat recovery serializing
  with the final delivery fence;
- assignment and terminal reports carrying the expected state version and
  durable attempt identity;
- approval Ready/Accepted replay, conflict fencing, and Accepted-delivery
  failure entering recovering before continuation;
- post-claim fencing restarting dispatch when another compatible worker is available;
- an empty claim restarting dispatch when a concurrent dispatch skipped its worker
  meanwhile, so a job committed during the claim is assigned at once;
- registration, capability, heartbeat revival, and recovery dispatch continuing when
  advisory queue-notice persistence fails;
- populated pre-capability migration backfill and stable nanosecond keyset ordering;
- automation routing-notice publication and durable routing-unavailable audit
  occurrences;
- concurrent validation, snapshot replacement, dispatch, and disconnect under the Go
  race detector;
- live provider/model/agent configuration responses;
- additive Go and Dart protobuf generation.
