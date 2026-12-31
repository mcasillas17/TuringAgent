# Remote egress policy

**Status:** implemented.

Turing's default model route is local, served by Ollama or a configured
same-machine OpenAI-compatible engine. Local inference alone does not require
remote-egress consent; the API protocol does not determine locality.
A run using a remote model, a registered remote MCP server, a connected-account
integration, an orchestrator-owned web tool (`web.search` / `web.fetch`), or a
registered outbound webhook target (`webhooks/webhooks.trigger`) requires a
disclosure from the orchestrator and the user's confirmation of that exact
prepared send. A local-model turn may still need that decision for its remote
tools. A specialist's task obtains its own decision, as described in
[A specialist's task](#a-specialists-task).

## One run, one decision

`ChatService.PrepareRemoteEgress` is read-only. It resolves the effective
provider, model, external-agent identity, canonical model endpoint, every
remote MCP server and endpoint, integration endpoint and connection, outbound
webhook destination (`WebhookEgressDestination`), selected tool names, eligible
skill snapshot, recall/memory flags, and conservative maximum data categories
for the request. It returns a short-lived challenge signed by the
orchestrator-only `TURING_EGRESS_SIGNING_SECRET`.

The challenge binds the session, idempotency key, request payload digest,
effective route, all endpoints, a non-secret credential-reference digest, tools,
skills, context flags, categories, nonce, and expiry. `SendMessage` requires
explicit acknowledgment and revalidates the context. The enqueue transaction
writes the run-owned decision, job, events, idempotency record, and redacted
audit row together.

An exact idempotent replay returns the original run and decision before expiry
or nonce checks. A changed request or route needs a new preparation. A nonce
cannot create a second run. Assignment retry of the same frozen job keeps the
original decision.

The frozen tool set is also a worker-claim requirement. If a runtime reconnects
with a smaller registry, queued remote runs that named a missing tool wait for
a compatible worker rather than silently running with a different set. Routing
notices make the wait and later restoration visible.

Every decision carries a version number, and the orchestrator's challenge
version and the runtime's expected decision version are one shared constant.
Bumping it is an operational event, not just a code change: deploy and restart
both services together, and expect anything prepared under the old number to
need one re-preparation. Challenges signed before the upgrade are refused at
acknowledgment. A queued remote job keeps its stored decision version, and the
two restart orders fail closed differently: an upgraded orchestrator routes
the job only to a worker advertising the new version — like the frozen tool
set above, the run waits visibly rather than executing under a consent shape
the runtime no longer recognizes — while a runtime that upgrades ahead of a
claimed old-version job fails that run with a non-retryable
`egress_decision_invalid` instead of executing it.

## Categories

The typed category set covers current message, conversation history,
cross-session recall, memory/profile, skill content, tool schemas, tool
arguments, tool results, and attachments.

The recorded set is the maximum that may leave for the prepared run; actual
runtime use may be smaller, never larger. Attachments are currently unsupported
and therefore absent. Routed external agents omit cross-session recall. Direct
OpenAI-compatible runs may include recall.

Memory/profile is live. It appears when **both** conjuncts hold: the model
provider is remote, **and** either the frozen pinned snapshot has content that
survives whitespace trimming after truncation, or a memory tool is in the frozen
selected-tool set. The second conjunct closes an honesty gap: with nothing
pinned, a belief the model searches for still leaves as tool arguments and
results, and the disclosure would otherwise stay silent about it. Both conjuncts
are re-derivable from the frozen job, because `selected_tools` is an exact frozen
set and the pinned snapshot rides on the job.

The disclosure names what is reachable, by tier and vault path: `persona.md` and
`profile.md` when they are pinned, and the `beliefs/` folder when a memory tool
is selected — the folder rather than its notes, because which note is read
depends on what the model asks for after the disclosure is written. `inbox/` is
never named because no tool argument can reach it. The pinned bytes themselves
are never in the disclosure; it is a list of what may leave, not a second copy
of it.

A `memory_snapshot_fingerprint` binds the pinned tiers to the run, beside the
skill-snapshot fingerprint and computed the same way: over the post-truncation
pinned bytes of both tiers, notices included, in one read that also serves the
applicability decision and the disclosure. It rides the signed challenge, the
enqueue fingerprint, and the frozen decision. The enqueue transaction recomputes
it against the frozen decision, so an editor autosave between consent and send
is refused legibly — prepare the send again — rather than shipping bytes the
user never saw disclosed.

Before a provider is contacted, the runtime re-derives both halves from the
frozen job and compares in both directions: the fingerprint it computes must
equal the decision's *and* the job's own copy, and the applicability flag is an
equality mirror, not a must-be-false gate. Claiming memory on a run that would
send none, or denying it on one that would, ends the run.

Memory rides to **routed external agents**, unlike cross-session recall, which
stays off by default for routed external agents. A user may explicitly opt an
external-agent conversation (per-session or per-turn via
`external_recall_enabled`) into cross-session recall, in which case
`PrepareRemoteEgress` discloses `EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL` and
binds `RecallApplicable` + `allow_external_agent_recall` into the run-owned
decision; the runtime independently refuses any mismatch fail-closed. Similarly,
a routed external-agent conversation may explicitly opt into strictly local-only
specialist delegation (`external_delegation_enabled`, default off), disclosing
`team/team.delegate` in `selected_tools` and freezing a local-model continuation
so specialist work and joined results stay on-machine unless explicitly sent in
a later consented turn.

Pinned tiers are consented over **whole**, per run, governed by their explicit
sensitivity class (`local_only`, `remote_ok`, `agent_shareable`; failing closed
to `local_only` for beliefs and defaulting to `remote_ok` for authored
`persona.md`/`profile.md`) and any explicit, audited destination override
(MEM-017, `DecisionVersion = 5`). Automated content inspection for sensitive
text remains unimplemented. A `local_only` pinned document without an explicit
remote override is withheld from remote runs, and the runtime independently
refuses any non-withheld pinned document whose sensitivity does not permit
remote egress without an override flag. A whitespace-only `persona.md`
therefore attaches no category on either side, and a missing, unreadable,
over-limit or symlinked pinned document pins nothing, claims nothing, and
surfaces as a visible unavailable row instead of failing silently.

Skill content appears only when the model provider is remote and the frozen,
parseable enabled-skill snapshot is non-empty. The disclosure names every
skill in that snapshot and distinguishes skills whose full content may be sent
from those limited to name and description. This is a ceiling: the runtime
always injects the skill index, while a permitted body and its references are
sent only when the user invokes the skill or the model calls `skill_view`.
The existing skill-snapshot fingerprint binds each displayed skill id, name,
and content ceiling; the names are the legible face of that signed binding,
not a second signature surface.

A local-model run that may call a remote MCP server discloses only the
categories that can cross that boundary: tool arguments and tool results. A
mixed run takes the conservative union. Enabling a remote server is not consent
to contact it, and there is no per-server acknowledgement flag. Because the
local model is offered every enabled tool, an enabled remote tool makes every
such run a run that may call it; each send therefore asks for its own decision.
Disabling all tools from that remote server restores the no-consent local path.
The confirmation names each exact remote MCP endpoint and the frozen tools
available at that destination, not merely the endpoint host.

## Endpoint and fallback rules

Credentialed non-loopback endpoints require HTTPS. Plain HTTP is accepted only
for exact `localhost` or loopback IP literals (`127.0.0.0/8` and `::1`);
`host.docker.internal`, private addresses, and arbitrary DNS names are not
loopback exceptions. Userinfo, query strings, fragments, relative URLs, and
non-HTTP schemes are rejected.

Credentialed provider clients reject all redirects before a redirected request
is sent. Provider selection is exact: local failure cannot consult or fall back
to a remote provider, model, endpoint, or external agent.

Remote MCP URLs require HTTPS, reject redirects, and resolve through a dialer
that refuses loopback, private, link-local, multicast and unspecified
addresses. Local third-party URLs require an explicit port and a single Docker
service name; redirects, reserved names, host aliases and IP literals are
refused. At dispatch the name must resolve entirely inside the fixed
`172.31.254.0/24` subnet of the internal-only `net-mcp-registry` network.

Connected-account integrations are the third egress path beside remote model
providers and remote MCP servers. Their signed entries bind the canonical
endpoint, connection id, display name, and frozen tools. The consent is
endpoint-granular, not repository-granular: consent to `api.github.com` for a
GitHub connection covers any repository that credential can reach. Because
enabled integration tools may be called by a local run, connecting an account
makes every local send ask until those tools are disabled.

Orchestrator-owned web tools (`web.search` and `web.fetch`, enabled behind
`TURING_WEB_ENABLED`) are the fourth egress path. Their signed entries
(`web_destinations`) bind the exact search provider HTTPS endpoint for
`web.search` and the active domain allowlist/denylist (`TURING_WEB_ALLOWED_DOMAINS`,
`TURING_WEB_DENIED_DOMAINS`) for `web.fetch`. Every `web.search` call uses a
no-redirect HTTPS client with credentials kept strictly in the orchestrator and
redacted from responses and errors; every `web.fetch` call enforces HTTPS-only,
re-validates every redirect hop against the domain policy and
`ResolvePublicAddress` (refusing loopback, private, link-local, CGNAT
`100.64.0.0/10`, multicast, and special-use addresses), rejects binaries and
oversized responses, strips scripts/styles/comments, and wraps every result in
a per-call cryptographic nonce frame (`WEB_SEARCH` / `WEB_FETCH`). Specialists
declaring `web.*` reach them only through per-task child egress consent, and
automations refuse `web` tools unconditionally.

The local provider (`ollama` on the wire, whichever engine serves it: Ollama
or an OpenAI-compatible server) is restricted to `localhost`,
`host.docker.internal`, or a loopback IP literal, by `TURING_LOCAL_ENGINE_URL`
(or the deprecated `OLLAMA_BASE_URL`). Pointing it at another host, including
a machine on the same network, is refused instead of bypassing consent. The
OpenAI-compatible local engine never presents a remote endpoint, so a run
consented to as remote can never resolve to it. Locality is the engine's
address: a server on this machine that itself forwards requests elsewhere (a
proxy in front of a hosted API, say) is the operator's choice, and Turing
cannot see past it.

Runs already queued for a remote provider before TUR-003 have no run-owned
egress decision. Migration 0014 terminalizes them with
`egress_decision_required` rather than leaving them stranded behind the
egress-aware worker gate; resend them from the client to review and record a
fresh disclosure. The later run-outcome migration preserves populated
`run_egress_decisions` exactly and projects this legacy terminal code (and the
legacy `egress_decision_invalid` code) as bounded `policy_denied`, with no raw
diagnostic text in public history.

A decision recorded under an *older* decision version is a different case, and
it is deliberately not rescued. Migration 0019 keeps such a row exactly as it
was written, with an empty `memory_snapshot_fingerprint`, because a consent
given before memory existed disclosed no memory and must never be
retroactively credited with any. A job still queued under it is refused at
dispatch by the runtime's shape check — a typed, terminal
`egress_decision_invalid` that is never retried — and the way forward is the
person sending the message again under a disclosure they actually read.
Executing it would run against a disclosure nobody saw; rewriting its version
would forge that consent with this server's own signature. Failing closed is
the specified behaviour, pinned by
`agent-runtime-go/internal/agent/egress_version_skew_test.go` against the
literal pre-bump number.

## A specialist's task

A task Turing delegates gets its own consent, never Turing's. A specialist's
model is always local, so only its tool calls can leave the machine: those to a
connected account's integration, to a remote MCP server, or to an
orchestrator-owned web tool (`web.*`). A profile that declares such a tool
lists it on the Agents page as one it asks about for each task
(`AgentProfile.consent_tools`) when a team-protocol worker that can carry an
egress decision serves it on the specialist's route; otherwise it is withheld
with the route reason, and with no model it waits on the model like any other
tool.

A task whose specialist has such tools is created as before, with its local
tools only and no decision, but its `delegations` row records them
(`egress_tools`, migration 0030), `egress_consent = 'pending'`, and
`egress_required` when one of the profile's `requires` patterns is met by them
alone. While consent is pending the claim query skips the task's job, so no
worker can take it, and its card shows `waiting_consent`.

`TeamService.PrepareDelegationEgress(delegation_id)` is read-only. It resolves
the task's whole set (its local tools plus the ones it waits on), where those
tools would send calls (each integration endpoint and connection, each remote
MCP server), the skill fingerprint over the task's pinned skills and the memory
fingerprint of an empty snapshot (a task gets no persona, profile or recall),
checks the task's whole route with a decision through `ValidateRouting`, and
signs a five-minute challenge with the same `TURING_EGRESS_SIGNING_SECRET` under
its own domain, so a send's challenge is never accepted here nor this one by
`SendMessage`. Its data categories are tool arguments and tool results only.

`TeamService.DecideDelegationEgress(delegation_id, consent)` with a consent
needs the acknowledgment and exactly the disclosed categories, a challenge this
flow signed for this task that has not expired, and the task resolving now to
byte-identical bindings, so connecting a second account or disconnecting one
since asks the user to review it again. In one transaction the repository then
re-checks that the task is still queued and pending and that the model, tools
and fingerprints match, writes the decision onto the task's own run (a
challenge's nonce is spent once anywhere), widens the queued job's frozen set to
the whole set with the decision beside it, marks consent granted, adds a
routing notice to the task's conversation and an `egress.consent.recorded`
audit row held to the rule below, and reports the change on the turn's stream.
Only a worker that validates the decision can then take the task, and it checks
it exactly as it checks a send's. The decision names the whole set, not only the
tools that leave, because a worker requires a decision to name the run's frozen
set exactly; only the egressing tools have destinations in it.

Without a consent the call declines. A task whose specialist does not require
the tools runs with its local tools, and the results Turing reads say the user
declined them. A task that requires them is cancelled
before it runs, with code `egress_consent_declined` (reason `abandoned`, from the
client), and is joined like any other task that ended.

Consent is per task (spec §17, question 6): never inherited from Turing's send,
never shared with another task, and never carried by the continuation, whose
tools exclude every tool that leaves the machine. Remote-model specialist tasks
(`external_agent` profiles) carrying memory tools enforce the same `MEM-017`
belief sensitivity classes and explicit per-destination overrides as direct
remote chats: `PrepareDelegationEgress` discloses the belief sensitivity class
and binds a canonical fingerprint over the destination's allowed note overrides,
`GrantDelegationEgress` re-verifies and freezes that override set onto the child
run, and `CallMemoryTool` refuses any post-consent override while immediately
honoring revocations. Local specialists declaring `team.ask` may broker bounded
peer requests (`AGT-004`) without widening privileges, subject to cycle, depth,
tree-budget, and fail-closed private-to-egress flow-taint enforcement (a
specialist that read `local_only` memory, local sandbox files, or inherited
taint from an ancestor cannot broker a request to an egress-capable specialist).
A task waiting for consent is
still a queued run, so `TURING_QUEUE_MAX_WAIT_MS` bounds the wait (the orchestrator
refuses to start with it, or the recovery loop it runs on, switched off while
delegation is on or any task still waits for consent), and it ends,
undecidable, when its turn fails or is cancelled or its conversation is being
deleted.

## Background work and audit

Automations cannot inherit interactive consent. A remote effective route
advances the schedule but creates no run; it records the typed durable failure
`remote_egress_requires_interactive_consent` and a redacted audit row.
Automations receive no run-owned decision for a remote MCP destination either;
the proxy refuses the remote call rather than inheriting interactive consent.
Memory is refused on an unattended run at dispatch regardless of tool policy, so
an automation cannot read or propose memory even where a decision exists.

`egress.consent.recorded` exposes only provider, endpoint host, typed
categories, decision version, and consent timestamp. It never stores or returns
the challenge, nonce, raw fingerprint — including the memory snapshot
fingerprint — credentials, request content, recalled text, pinned persona or
profile bytes, belief note text, skill bodies, tool payloads, or attachments.
The transcript's routing notice is held to the same rule. Session deletion
cascades the decision and applies the existing audit scrub contract.
