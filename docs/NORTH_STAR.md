# TuringAgent North Star and Roadmap

**Status:** Canonical product direction and implementation backlog.

**Inspected baseline:** `main` at `fcaf6062`, inspected 2026-10-02. On that
historical baseline seven of the first ten tasks below had shipped and
PROV-001, SKL-001 and SEC-001 remained (`PROV-001` and `SEC-001` shipped in
Wave 1, and `SKL-001` shipped in Wave 2 — all ten first tasks are now shipped).

**MCP protocol review:** Added 2026-10-15 against `main` at `09d3d5dc`.
`MCPP-001`–`MCPP-006` and `MCPP-008` subsequently shipped in Waves 1–2 below.

**Agent team:** Updated 2026-10-25 against `main` at `4148cd92`, after the
specialist team landed in PRs #150, #152–#158, #162, #163 and #167
([design](superpowers/specs/2026-10-03-turing-orchestrator-agent-team-design.md)).
Its roadmap amendments are applied to AGT-001 through AGT-004, WEB-001, AZ-001
and the priority spine below. Delegation remains experimental and off by default.

**Local inference and operator UX:** Reconciled 2026-11-03 against `main`
at `310dbb36`, after #175 (OPS-001 PR 3). Local engine selection and app
labels shipped in #169. OPS-001 is complete: #171 adds service `check-config`;
#173 adds the host `turing` command for status, lifecycle, connection and
validated configuration changes; #175 adds `turing setup`,
`turing engine detect | use | check` and the runtime's `check-engine`.
`OPS-002` and `OPS-003` subsequently shipped in Wave 2 (#240). See the [current architecture and flows](architecture/system-flows.md) and
[local inference engines](architecture/local-engines.md).

**Wave 1 capability sync:** Reconciled 2026-12-31 after PRs #209–#219 landed:
`AUD-001` Flutter audit viewer (#209), `SEC-001` per-device Ed25519 identity
and opt-in public TLS/mTLS (#210), `PROV-001` native Anthropic Messages /
Google Gemini / OpenAI Responses providers with per-agent token budgets (#211),
`WEB-001` web search/fetch (#212), dual-era MCP `2026-07-28` + `2025-11-25`,
opt-in inline Tasks (`MCPP-001`–`MCPP-004`), and sealed MCP headers/OAuth (#213),
`A2A-001` outbound A2A v1.0 client and remote-model specialists (#214, #215),
`MCPX-001` opt-in loopback inbound MCP server, OpenAI MCP Events, and governed
outbound webhooks (#216), and `MEM-008`/`MEM-017` memory scoping and
sensitivity classes (#219).

**Wave 2 capability sync:** Reconciled 2026-12-31 after PRs #223–#240 landed:
`INT-009b` bounded GitHub issue body slices (#223), `AGT-000` attended reserve
slot and multi-slot SQLite/lease concurrency evidence (#226), `SKL-001` Agent
Skills compatibility profile (#227), `EVAL-001`/`EVAL-001a` deterministic
16-scenario personal-agent benchmark and 9-role raw-wire ratchet (#228),
`TUR-011` model delta batching and `TUR-023` strict event payload projections
and legacy scrub (#229), `TUR-015` streaming JSONL export and `TUR-016b/c`
WAL-aware backup/restore, migration checksums, and offline Docker upgrade
rehearsal (#230), `MCPX-002` loopback OAuth 2.1 + PKCE + gated DCR and
per-host egress/response policies (`MOB-002` end-to-end blind relay shipped),
`MCPP-008` server-side `io.modelcontextprotocol/tasks`, and `A2A-002` opt-in
loopback inbound A2A v1.0 server (#231), `MEM-009` opt-in local candidate
extraction, inline candidate editing, `MEM-010` immutable belief
revisions/supersession/revert, and `MEM-011` fact- and message-level forgetting
(#232), `MEM-004` one-call structured recall, `MEM-016` CJK lexical bigrams,
and `MEM-013` opt-in local semantic embeddings (#233), `CHN-000`–`CHN-002`
service-scoped channel gateway & F14/F21 delivery ledger, `CHN-SL-001` opt-in
Slack Socket Mode DM adapter, `INT-002` user-owned Google OAuth helpers + Gmail
read/draft tools, and `INT-003` read-only IMAPS tools (#234), `MCPP-005`
slot-releasing deferred remote MCP operations and `MCPP-006` reopenable Flutter
`RemoteOperationCard`s (#235), `AGT-004` orchestrator-brokered `team.ask` with
private-to-egress flow-taint enforcement and external-agent opt-in
recall/delegation controls (#236), `TUR-014` provider cache tokens/timings,
queue pressure, and F19 actionable health (#237), `TUR-024` approval delivery
ledger, `TUR-012` push-first approval decisions, and `TUR-025` transactional
tool-authorization cancellation fencing (#238), and `OPS-002` live server settings, `SKL-002` quarantine skill import, and
`OPS-003` in-app skill and specialist profile editors (#240), `EVT-001` durable
transcript interleaving (#239), and `PRO-001` proactive GitHub intake +
`TUR-028b` watch quiet gates (#241).

**Providers & external agent harnesses sync:** Reconciled 2027-01-01 after PRs
#280–#284 landed: concurrent local inference engines (`DS4`, `Ollama`, and local
OpenAI-compatible via migration `0066_session_local_engine.sql`,
`GetConfig.local_engines`, `SessionService.{Get,Set,Clear}SessionLocalEngine`,
and `./turing engine use ds4`, #280), standalone outbound ACP/CLI external agent
harness runtime core (`claude`, `codex`, `copilot`, `antigravity`, `acp_custom`
with `F7` env scrubbing, `turing_mcp_only` governance, and process-group
cancellation, #281), Flutter **Providers** vs. **Agents** separation splitting
local/cloud model providers powering Turing from other-agent integrations
(OpenAI Dots, Claude Duet, Grok Bots, Gemini Spark, A2A peers, #282),
end-to-end opt-in `AgentHarnessService` backend (`harnesses.proto`, migration
`0067_agent_harnesses.sql`, three-way transactional mutual exclusion, signed
`RunEgressDecision` binding, `MEM-017` isolation, `cmd/turing-harness-worker`,
and `./turing harness detect`, #283), and Flutter Cloud Agent Providers UI
(`CloudAgentHarnessesSection` on `ProvidersPage`, `SessionAgentBar`, and
`RemoteEgressDialog`, #284). See
[Providers, external agent harnesses, and other-agent integrations](architecture/providers-and-harnesses.md).

**Supersedes:** `docs/VISION.md` and
`docs/architecture/2026-08-18-personal-agent-audit.md` as active roadmap
documents. Those paths remain historical pointers; the earlier records are
available in Git history.

## North star

TuringAgent is a home-hub personal agent: a trusted local kernel that remembers
what the user accepts, acts only through explicit policy and argument-bound
consent, and reaches models, tools, agents, devices, and channels without
surrendering data ownership.

Learning, downloaded capabilities, and generated code remain inert,
reviewable candidates until the user grants them power. Turing should become as
smart and customizable as Hermes Agent by adopting portable files, progressive
disclosure, evaluation, delegation, and learning loops - not by copying
unsandboxed host access or broad messaging-gateway defaults.

The product promise is:

> Turing gets more useful as it learns who you are, but never more powerful
> than the permissions you knowingly gave it.

## Owner decisions

These decisions are part of the roadmap, not implementation suggestions:

1. Turing is single-user and home-hub-first. Multi-tenant cloud hosting is not
   on this roadmap.
2. The orchestrator remains the sole owner of durable state, policy, approvals,
   egress decisions, audit, and lifecycle truth.
3. Mobile devices, channel gateways, MCP hosts, and remote agents are
   revocable clients of the home hub, never additional policy authorities.
4. Local models remain the default. Remote models are optional inference
   providers under per-run disclosure.
5. Model providers, MCP tools, A2A agents, ACP editor clients, account
   integrations, and messaging channels are separate trust planes.
6. Automatic learning proposes changes. It never silently changes active
   memory, persona, skills, tools, or policy.
7. Unsandboxed host shell access, self-installation, self-enablement, and
   self-escalation are barred.
8. The native desktop loopback path remains supported. Strong device identity
   and TLS are mandatory for non-loopback access.

## Why Hermes Agent is the benchmark

The benchmark is the current
[NousResearch/hermes-agent](https://github.com/NousResearch/hermes-agent)
project, not the Hermes model family. Its official repository and documentation
describe a model-agnostic agent with a terminal UI, many providers, scheduled
automations, messaging gateways, subagents, MCP, persistent memory,
agentskills.io-compatible skills, autonomous skill creation, and multiple
sandbox backends.

Hermes demonstrates what makes an agent feel capable:

- it can be reached where the user already works;
- it can use many models and tools;
- it remembers across sessions;
- it turns successful work into reusable skills;
- it delegates and parallelizes;
- it has a broad customization vocabulary.

Turing's advantage is the control plane Hermes does not make its defining
product claim:

- short-lived, argument-bound, single-use approvals;
- a run-owned, signed remote-egress decision;
- sandboxed bundled file tools;
- service-scoped internal identities;
- durable leased and fenced execution;
- user-owned memory files with explicit promotion;
- source withdrawal and provenance;
- untrusted framing for retrieved content and skills.

The strategy is therefore **trusted kernel plus untrusted adapters**. Feature
parity cloning would import too much authority. A cloud-first control plane
would weaken the local-first promise. The trusted-kernel approach lets Turing
adopt Hermes's useful loops while preserving Turing's stronger boundaries.

## Current status

### Guarded capability inventory

These explicit status cells are checked against repository wiring, contracts,
and regression-test witnesses by `go test ./tools/docs -count=1`. `shipped`
means the bounded capability in **Scope**, not every possible interpretation
of its name. `pending` means that capability is not delivered, even when a
related UI or substrate exists. Static wiring checks and an isolated codegen
probe are not live end-to-end product proof; see
[coverage, limitations and update procedure](../tools/docs/README.md).

<!-- status-guard:begin -->
| Claim | Status | Scope |
| --- | --- | --- |
| proto-breaking | shipped | TUR-019: CI runs Buf compatibility checks against the PR base, separately from generation. |
| proto-codegen | shipped | CI checks deterministic, committed Go and Dart protobuf output. |
| flutter-search | shipped | Exact-phrase shell search calls the backend RPC. Selecting a hit sets the conversation shown after search is dismissed; no date filter is provided. |
| flutter-workspace | shipped | Chats, Skills, Memory, Integrations, MCPs, Automations, Providers, Agents, Telemetry and Audit have backend-connected surfaces; this is not full support for every advertised provider or protocol. |
| explicit-cancel | shipped | CXL-001: authenticated, idempotent exact-run cancellation and Flutter Stop distinguish durable acceptance from execution reconciliation; completed effects are not rolled back. |
| mcp-registry | shipped | Registration, import, enablement, token rotation and tool-policy management. Protocol conformance is the separate `mcp-lifecycle` row. |
| mcp-lifecycle | shipped | CON-001, MCPP-001–008 (#213, #231, #235, #248): dual-era MCP `2026-07-28` (`server/discover`, `Mcp-Method`/`Mcp-Name`, exact `_meta` allowlists, `resultType: "complete"`, `"task"`, or `"input_required"`, typed `-32020`/`-32022`) and `2025-11-25` over Streamable HTTP on both bundled servers and both client paths (clients default to `TURING_MCP_CLIENT_ERA=legacy` and probe `server/discover` with safe fallback under `dual`), opt-in inline (`TURING_MCP_TASKS_ENABLED=true`) and durable slot-releasing deferred (`TURING_MCP_DEFERRED_RESULTS_ENABLED=true`, `RemoteOperationCard`s) `io.modelcontextprotocol/tasks` execution with sealed custody, opt-in user-answered MRTR/`tasks/update` form elicitation (`TURING_MCP_ELICITATION_ENABLED=true`, safe attended native chat tools only, sensitive form fields refused fail-closed, sealed `requestState`, explicit destination disclosure, redacted audit) plus separate opt-in HTTPS-only/SSRF-hardened URL-mode elicitation (`TURING_MCP_URL_ELICITATION_ENABLED=true`, never advertised unless both flags are enabled, IDNA ASCII + `ResolvePublicAddress`, sealed `target_url` purged on terminalization, never auto-opened), server-side host tasks (`MCPP-008`), cursor pagination, sealed custom headers, and OAuth 2.0/2.1 client auth. Bundled servers remain sessionless and only `mcp-files` cancels in-flight requests; no resources, prompts, sampling, or stdio. |
| remote-model-routing | shipped | PROV-001 (#211): the conversation's destination bar selects a route through ExternalAgentService; the runtime dispatches native Anthropic Messages, Google Gemini, OpenAI Responses, or OpenAI-compatible endpoints with per-agent context/output token budgets under per-run disclosure. |
| agent-harnesses | shipped | #281, #283, #284: opt-in `AgentHarnessService` (`TURING_AGENT_HARNESS_ENABLED=false` default, migration `0067_agent_harnesses.sql`), host-vetted `TURING_HARNESS_PROFILES_JSON` allowlists, standalone `cmd/turing-harness-worker`, `./turing harness detect`, `turing_mcp_only` vs. `harness_managed_disclosed` governance, signed per-run `RunEgressDecision` binding, `MEM-017` isolation, three-way mutual exclusion, fail-closed automation/delegation/bridge refusal, `CXL-001` process-group cancellation, and Flutter `CloudAgentHarnessesSection` / `SessionAgentBar` / `RemoteEgressDialog` UI. |
| agent-delegation | shipped | Outbound A2A v1.0 client (`A2A-001`), opt-in loopback inbound A2A v1.0 server (`A2A-002`), remote-model specialists under per-task child egress consent, and orchestrator-brokered specialist requests (`AGT-004` `team.ask` with private-to-egress flow-taint and cycle/depth/tree budgets) are shipped; vendor product-conversation access remains separate. |
| github-tools | shipped | Connected GitHub credentials support issue listing/reading, file reading and issue comments under egress and approval policy. |
| other-integration-tools | shipped | All seven built-in account providers are shipped under per-run egress consent, default `approval_required` policy with argument-bound write previews, user-owned OAuth (`INT-002`), reversible local imports (`CON-003`), shared connector lifecycle & source deletion (`CON-004`), and `MEM-017` private-event/restricted-file `local_only` sensitivity: Google Workspace (`gmail.list_messages`, `gmail.get_message`, `gmail.create_draft`, `gcal.list_calendars`, `gcal.list_events`, `gcal.get_event`, `gcal.create_event`, `gdrive.list_files`, `gdrive.get_file_metadata`, `gdrive.read_file_text` with product-separated, independently revocable OAuth scopes and per-product endpoints), Microsoft 365 (`m365.list_messages`, `m365.get_message`, `m365.create_draft`, `m365.list_events`, `m365.get_event`, `m365.list_files`, `m365.read_file_text` under explicit Entra tenant/account identity and platform retention disclosure), Slack workspace account (`slack.list_channels`, `slack.search_messages`, `slack.read_thread`, `slack.post_message`, strictly isolated from `CHN-SL-001` Slack DM Channel Gateway credentials), Mail (IMAP over TLS), Calendar (CalDAV with ETags), and Notion (shared pages). Earlier-release rows lacking current tool consent remain inert until reconnected while staying available for explicit local revoke/remove. |
| mobile-client | shipped | MOB-001: Android/iOS client packaging (`dev.turingagent.app`, release `INTERNET`, Android `network_security_config.xml` + `allowBackup="false"`, predictive back + edge-to-edge + Beyond Void/Earth-1610 splash, strict iOS ATS), non-loopback `https://` enforcement, custom CA PEM / SHA-256 certificate pinning, native mobile-first `SetupFlowScreen`, on-device RFC 8032 Ed25519 SEC-001 pairing, short-lived token rotation, revocation recovery, `WidgetsBindingObserver` resume resync, compact viewport tests (`360×780`, `390×844`, `740×360`), and split-per-ABI AOT debug-signed Android sideload APK CI builds/pre-releases (`.github/workflows/android-debug-apk.yml`). Android release distribution signing keys, iOS CI builds, manual physical-device sign-off, and private hub reachability (`MOB-002`) remain separate. |
| mobile-reachability | shipped | SEC-001 (#210) shipped per-device Ed25519 identity, scoped short-lived tokens, revocation, and opt-in public TLS/mTLS (confining the desktop key to loopback when TLS is active); MOB-001 (#247) shipped mobile packaging/pairing UX; and MOB-002 shipped end-to-end: standalone opaque-envelope blind relay (`cmd/turing-relay` `serve` + `edge-proxy`, #244/#252), opt-in outbound-only orchestrator hub bridge (`TURING_BLIND_RELAY_ENABLED`, `service/relaybridge`, zero public port), and native pure-Dart Flutter blind-relay client transport (`BlindRelayCrypto`, `BlindRelayClient`, `BlindRelayGrpcChannel`, opt-in `BlindRelayStorage`, Settings **Private relay (MOB-002)** card, and shell outage/revoked banners with verified Go↔Dart interop vectors). Compose stays strictly loopback-only (`127.0.0.1`) by default; Android debug APK pre-releases ship via `.github/workflows/android-debug-apk.yml`, while release distribution signing keys, iOS CI builds, and manual physical-device sign-off remain separate. |
<!-- status-guard:end -->

### Additional shipped capabilities

The guarded inventory above owns the selected status claims. The following
tables describe additional capability scope, not a second inventory of those
claims.

| Capability | Current state |
|---|---|
| MCP lifecycle | Turing speaks dual-era MCP (`2026-07-28` and `2025-11-25`) over Streamable HTTP in both directions (`MCPP-001`–`MCPP-008`, #213, #231, #235, #248): both bundled servers answer `server/discover`, `initialize`, `notifications/initialized`, `ping`, `tools/list` (one page; a cursor is refused), `tools/call` and `notifications/cancelled`; both client paths default to `legacy` and probe `server/discover` with fallback under `TURING_MCP_CLIENT_ERA=dual`, page through third-party cursors, and support opt-in inline (`TURING_MCP_TASKS_ENABLED=true`) and slot-releasing deferred (`TURING_MCP_DEFERRED_RESULTS_ENABLED=true`, reopenable `RemoteOperationCard`s) `io.modelcontextprotocol/tasks` execution, opt-in user-answered MRTR/`tasks/update` form elicitation (`TURING_MCP_ELICITATION_ENABLED=true`, safe attended native chat tools only) plus separate opt-in HTTPS-only/SSRF-hardened URL-mode elicitation (`TURING_MCP_URL_ELICITATION_ENABLED=true`, refused fail-closed without downgrade when off, sealed `target_url` purged on terminalization, never auto-opened), server-side host tasks (`MCPP-008`), sealed custom HTTP headers, and OAuth 2.0/2.1 client auth for remote servers. Bundled servers are sessionless and only `mcp-files` cancels in-flight work; resources, prompts, sampling, and stdio remain out of scope. |
| Local chat and tool loop | Ollama is the default; streaming with time/byte delta batching (`TUR-011`), bounded tool iterations, zero-argument recovery, and unknown-tool recovery are implemented. |
| Pluggable local inference | #169 and #280 ship concurrent same-machine engines (`TURING_LOCAL_ENGINE=ollama\|ds4\|openai` plus secondary `TURING_DS4_*` / `TURING_OLLAMA_*`, migration `0066_session_local_engine.sql`, `GetConfig.local_engines`, `SessionService.{Get,Set,Clear}SessionLocalEngine`). Every URL is `ParseLocalEndpoint`-verified; the local wire identity stays `ollama`; local inference needs zero remote-model consent while remote tools keep their own disclosure. OPS-001 provides `./turing engine detect`, `./turing engine use ds4\|ollama\|openai`, and `./turing engine check` ([guide](architecture/local-engines.md); [four-plane overview](architecture/providers-and-harnesses.md)). |
| External agent harness providers | #281 and #283 ship opt-in external agent harnesses (`TURING_AGENT_HARNESS_ENABLED=false` default, `AgentHarnessService`, migration `0067_agent_harnesses.sql`) supporting `claude`, `codex`, `copilot`, `antigravity`, and `acp_custom` via host-vetted `TURING_HARNESS_PROFILES_JSON` allowlists, standalone `cmd/turing-harness-worker`, `./turing harness detect`, `turing_mcp_only` (default) vs. `harness_managed_disclosed` governance, signed per-run `RunEgressDecision` binding, `MEM-017` `local_only` exclusion, three-way mutual exclusion across local engine / cloud model / cloud harness, fail-closed automation & delegation refusal, and `CXL-001` process-group cancellation ([guide](architecture/agent-harnesses.md); [four-plane overview](architecture/providers-and-harnesses.md)). |
| Host operation (`OPS-001`–`OPS-003`) | A user-run `./turing` command provides guided `setup`, status, start/stop/restart, logs, connection/key rotation, validated `.env` configuration, `engine detect \| use \| check`, `eval` (deterministic, live-model, and multi-slot KV-cache graduation runner), `export`, `backup`, `restore`, and offline Docker `rehearse` (`TUR-015`, `TUR-016b/c`). In-app `SettingsService` (`OPS-002`) manages live orchestrator settings with CAS revisions, and compare-and-set skill and profile editors (`OPS-003`) author files through the orchestrator. It never opens SQLite in `cmd/turing` or gives Docker access to the agent. |
| Durable orchestration | Sessions, runs, allowlisted/scrubbed events (`TUR-023`), jobs, leases, fencing, retries, recovery, transactional tool-authorization cancellation fencing (`TUR-025`), durable approval delivery ledger (`TUR-024`), push-first approval wakeups (`TUR-012`), and reopenable run outcomes are persisted in SQLite. |
| Bounded queue waiting | A queued run records whether any live worker can serve its route, and two configurable bounds end one that waits too long. Not a pause/resume state: both outcomes are terminal. |
| File actions | Sandboxed read/list/search plus preview-bound create/update are implemented; both reviewed file versions must be safe text within 64 KiB. |
| Approvals | Authenticated bounded details bind human decisions to canonical arguments and file preconditions; stale writes are refused under the documented filesystem assumptions. |
| Session management | Stable titles, pagination, search, rename, archive, restore, granular single-message deletion (`MEM-011`), and durable whole-session withdrawal are implemented. |
| Recall | One-call structured `RecallMessages` (`MEM-004`), cross-session FTS5 recall with CJK lexical bigrams (`MEM-016`), opt-in strictly local semantic retrieval (`MEM-013`), and attributed untrusted external tool-result evidence (`MEM-015`, #246) are implemented and attributed. |
| Evaluation (`MEM-003`, `EVAL-001`/`001a`) | `MEM-003` provides a deterministic synthetic recall baseline; `EVAL-001` and `EVAL-001a` (#228, expanded through #245, Waves 4–5, and cross-plane providers/harnesses) provide a deterministic 32-scenario whole-run personal-agent benchmark (separate Capability, Safety, Privacy, and Latency gates across Ollama, DS4, OpenAI, Anthropic, and Gemini scripted providers, ACP stdio agent harnesses, Wave 2/3 bridges, `PRO-001` watches, `MEM-014` session summaries, and `MOB-002` native `relaybridge`) and a 17-role raw-wire prompt/tool byte ratchet in CI; see `docs/architecture/evaluation.md`. |
| Context control | Provider context limits, output reserves, explicit omissions, and terminal notices are implemented. |
| Memory vault | `persona.md`, `profile.md`, `inbox/`, and `beliefs/` are user-owned Markdown with `memory.search`, `memory.read`, `memory.remember`, per-tier/session/turn scoping (`MEM-008`), sensitivity classes and destination overrides (`MEM-017`), opt-in local post-run candidate extraction (`MEM-009`), inline candidate editing, immutable belief revision/supersession/revert (`MEM-010`), single-fact deletion (`MEM-011`), content-free memory lifecycle observability traces (`MEM-012`, #246), and attributed tool-result evidence (`MEM-015`, #246). |
| Skills | File-backed `SKILL.md` loading with the Agent Skills compatibility profile (`SKL-001`), confined `.turing-quarantine/` import staging with scanner findings, diffs, install-disabled, and rollback (`SKL-002`), compare-and-set in-app authoring (`OPS-003`), progressive disclosure, enablement, and Turing capability grants exist. |
| Automations | Interval and daily unattended runs with per-automation tool allowlists, attended-first claims (`TUR-027`), attended reserve slots (`AGT-000`), proactive GitHub watches (`PRO-001`), and owner quiet switch (`TUR-028a/b`) exist. |
| Specialist team (experimental) | File-defined specialist profiles (Dev, Inbox, Research) with revision-bound grants. With `TURING_AGENT_TEAM_ENABLED=true` (default `false`), Turing delegates bounded tasks (local or remote-model under per-task child egress consent), local specialists may broker peer requests via `team.ask` (`AGT-004`) under fail-closed private-to-egress flow-taint and cycle/depth/tree budgets, each runs in a hidden child session with frozen tools and approvals, stops with its turn or conversation, and joins results into a continuation. The app shows each task as a card; automations cannot delegate. |
| Channel gateway & bridges | Opt-in loopback inbound MCP server (`MCPX-001`), OAuth 2.1 + PKCE + gated DCR (`MCPX-002`), OpenAI MCP Events, governed outbound webhooks, opt-in loopback inbound A2A v1.0 server (`A2A-002`), opt-in outbound-only blind-relay hub bridge (`TURING_BLIND_RELAY_ENABLED`, `service/relaybridge`) + `turing-relay` (`serve` & `edge-proxy`), service-scoped Channel Gateway (`CHN-000`–`CHN-002`), and opt-in outbound-only Slack Socket Mode (`CHN-SL-001`) and Telegram Bot API long-polling (`CHN-TG-001`, #244) DM adapters exist. |
| Audit, health, and telemetry | Redacted audit read APIs, the Flutter Audit viewer (`AUD-001`), provider-reported cache tokens/timings, live queue pressure, and F19 single-writer actionable health (`TUR-014`) exist. |

The configuration-driven registry scope originally named `CON-002` is treated
as shipped by the registry, import, enablement, token-rotation, and policy work
merged in PRs #73, #81, and #82. Dependencies on `CON-002` below are therefore
satisfied. `CON-001` is now shipped as well: the bounded MCP lifecycle
described below landed after that registry, so "MCP server" in this repository
means a peer Turing initializes and negotiates with, not only an HTTP endpoint
it posts `tools/list` to.

Other stable dependencies referenced by pending tasks are already satisfied:
`TUR-001` (idempotent sends), `TUR-004` (session withdrawal), `TUR-006`
(service-scoped identities), and `MEM-001` (memory governance and derived-state
contract) are shipped on the inspected baseline.

### Partial or misleading today

| Capability | Honest status |
|---|---|
| Personal learning | Opt-in local candidate extraction (`MEM-009`), inline candidate editing, immutable belief revision/supersession/revert (`MEM-010`), single-fact & single-message forgetting (`MEM-011`), memory observability traces (`MEM-012`, #246), attributed external tool-result evidence (`MEM-015`, #246), read-only Flutter Learning & provenance timeline (`UX-001`), opt-in strictly local token-aware source-linked session summaries (`MEM-014`), structured recall (`MEM-004`), CJK bigrams (`MEM-016`), and opt-in local embeddings (`MEM-013`) shipped; automated content-scanning sensitivity classifiers remain out of scope. |
| Skills ecosystem | Standard Agent Skills metadata, fail-closed bundle validation, inert script diagnostics, untrusted `allowed-tools` display (`SKL-001`), confined quarantine import with diff/rollback/install-disabled (`SKL-002`), compare-and-set in-app skill editing (`OPS-003`), read-only digest-pinned curated MCP & Agent Skill registry discovery (`CON-REG-001`), model-callable quarantine-only self-authored skill candidates (`SKL-003`), and compare-and-set hash-bound skill improvement proposals with capability-change re-granting, side-by-side diff, Needs-you surfacing, and one-click rollback (`SKL-004`) are shipped. |
| Multi-agent | Specialists are file-defined profiles under the one `AgentId` and run on the same general executor. Brokered specialist-to-specialist `team.ask` (`AGT-004`) with flow-taint enforcement and `AGT-000` SQLite/lease concurrency evidence + attended reserve slots shipped; delegation remains experimental and off by default (`TURING_AGENT_TEAM_ENABLED=false`) and default concurrency stays `1` until live-model evals and reference-machine parallel KV-cache measurements gate raising defaults. |

### Not implemented

- recorded live-model hardware evaluation runs gating default-on delegation and default worker concurrency > 1 (deterministic `EVAL-001`/`EVAL-001a`, `AGT-000` SQLite/lease benchmarks, opt-in live modality/delegation/KV-cache benchmarks, and the one-command `./turing eval` graduation runner are shipped);
- Android release distribution signing keys, iOS CI builds, and manual physical-device hardware sign-off (`MOB-001` packaging/pairing, Android debug APK CI builds/pre-releases via `.github/workflows/android-debug-apk.yml`, `SEC-001` device identity/TLS, and `MOB-002` Go relay/hub bridge + native Flutter/Dart blind-relay client transport are shipped while Compose stays loopback-only by default);
- WhatsApp or Teams channels (opt-in outbound-only Slack Socket Mode DM adapter, Telegram Bot API long-polling DM adapter in #244, and service-scoped Channel Gateway are shipped);
- opt-in user-answered MCP form elicitation (`MCPP-007`, #248), opt-in URL-mode MCP elicitation (`TURING_MCP_URL_ELICITATION_ENABLED=false` default), and the opt-in local loopback/stdio ACP editor adapter (`ACP-001`, `turing-backend/cmd/turing-acp`) are shipped; default-on enablement remains gated on live-model evaluation evidence;
- dedicated microVM/sidecar isolation inside Docker Compose without a host container runtime and multi-file reproducible build packaging for custom executable tools (`XTOOL-001`–`002` — opt-in candidate staging, hash-bound review/approval, `F7` empty-allowlist env scrubbing, portable ephemeral `0700` `subprocess` fallback + hardened `TURING_XTOOLS_SANDBOX_MODE=container` backend (`--network=none`, `--read-only`, `--cap-drop=ALL`, non-root `--user`, cgroup/tmpfs/PID bounds), pre-approval `TestXToolCandidate` sandbox test-fixture runner with hash-bound redacted summaries, immutable `xtool_revisions` with CAS one-click rollback, and `TUR-021` approval previews are shipped behind `TURING_XTOOLS_ENABLED=false`); curated registry discovery (`CON-REG-001`), quarantine-only self-authored skill candidates (`SKL-003`), and hash-bound skill improvement proposals (`SKL-004`) are shipped;
- native iOS, Android, and sandboxed macOS `MethodChannel` audio-capture plugins and physical-device voice sign-off (Flutter `VoiceCaptureController` & `AudioPlaybackController`, push-to-talk / tap-to-record composer UI with bounded 2 MiB / 60s caps, review-before-send local STT, in-chat TTS playback, desktop CLI capture fallback, and OS microphone permissions/entitlements are shipped; bounded retention `TUR-017`, database encryption `TUR-022`, and prospective memory and reminders `PRS-001` are shipped).

## Envisioned scenarios: what works now

These examples illustrate the [guarded capability inventory](#guarded-capability-inventory),
which owns the corresponding status claims. Update these explanations with that
inventory; the example wording itself is not machine-checked.

| Scenario | Status | Boundary |
|---|---|---|
| "Find the exact phrase 'release checklist'." | Works | FTS5 phrase search (with CJK bigrams and one-call structured recall); selecting a hit sets the conversation to view after dismissing search. |
| "Read this project file." | Works | File must be inside the sandbox. |
| "Update this sandbox file." | Works within preview limits | Requires a current argument/preview-bound approval; stale, redacted, binary or oversized changes fail closed. |
| "Remember that I prefer concise answers." | Works | Explicit `memory.remember` proposals and opt-in local post-run extraction (`MEM-009`, native chat turns only) create inert `local_only` inbox candidates; the owner can edit inline, promote, supersede/revert revisions (`MEM-010`), or forget one fact or message (`MEM-011`). |
| "Comment on this GitHub issue." | Works with setup | Requires a connected GitHub credential, per-run egress coverage, and tool approval. |
| "Run this report every morning." | Partial | The automation runs under its exact allowlist, attended-first claims, quiet switch, and optional owner-DM result routing (`PRS-001`), while push notification delivery to mobile (`MOB-001`) remains pending. |
| "Ask Claude/Gemini/ChatGPT instead." | Works with setup | Native Anthropic Messages, Google Gemini, OpenAI Responses, and OpenAI-compatible cloud model providers answer under per-run disclosure with Turing owning tools/approvals (`PROV-001`, wired in Flutter **Providers** and conversation route bar); opt-in external agent harnesses (`TURING_AGENT_HARNESS_ENABLED=true`, `AgentHarnessService`, `cmd/turing-harness-worker`, Flutter **Providers → Cloud Agent Providers**) also route conversations to host-vetted Claude, Codex, Copilot, Antigravity, or custom ACP harnesses under signed per-run disclosure and `turing_mcp_only` / `harness_managed_disclosed` governance. |
| "Delegate this coding task to Copilot." | Works with setup | Outbound A2A v1.0 peers (`A2A-001`), opt-in loopback inbound A2A v1.0 (`A2A-002`), remote-model specialists, brokered `team.ask` (`AGT-004`), and opt-in external agent harnesses (`AgentHarnessService`, `cmd/turing-harness-worker`, and Flutter **Providers → Cloud Agent Providers** / route bar, including Copilot ACP stdio/CLI profiles) work under explicit grants, `MEM-017` isolation, and per-run egress consent; separate other-agent bridges (OpenAI Dots, Claude Duet, Grok Bots, Gemini Spark) stay strictly isolated on their own trust plane. |
| "Use Turing from my phone." | Partial | `SEC-001` device identity/TLS, `MOB-001` mobile packaging, custom CA/fingerprint validation, Ed25519 pairing/refresh/revocation UX, resume resync, and Android debug APK pre-releases (`.github/workflows/android-debug-apk.yml`), plus the standalone blind relay (`cmd/turing-relay` `serve` + `edge-proxy`), the opt-in native orchestrator blind-relay hub bridge (`TURING_BLIND_RELAY_ENABLED`, serving paired-device unary gRPC, MCP, and A2A with zero public port), and the native Flutter/Dart blind-relay client transport are shipped (automated Go/Flutter tests), while Compose still publishes loopback `127.0.0.1` by default and Android release signing keys, iOS CI builds, and manual physical-device sign-off remain separate. |
| "Message Turing in Slack or Telegram." | Works with setup | Opt-in outbound-only Slack Socket Mode (`CHN-SL-001`) and Telegram Bot API long-polling (`CHN-TG-001`) DM adapters work over the service-scoped Channel Gateway (`CHN-000`–`CHN-002`) for an exact paired owner DM with durable F14/F21 delivery ledger, non-extractable minimal-context defaults, and native-app approvals; WhatsApp and Teams remain unimplemented. |
| "Learn this workflow and make a skill." | Works with review | Attended chat runs can draft new candidates (`skills.propose_candidate`, `SKL-003`) or hash-bound revisions (`skills.propose_improvement`, `SKL-004`) strictly into `SKL-002` quarantine; drafts surface in `Needs you` and `Skills` with diff, capability-change detection, install-disabled acceptance, and one-click rollback, never modifying active `skills/` before approval. |
| "Build a new tool for yourself." | Works with review | Opt-in `xtools.propose_candidate` and the Flutter Custom Tools / Needs-you UI stage inert, disabled, SHA-256 hash-bound candidates behind `TURING_XTOOLS_ENABLED=false` with pre-approval sandbox test-fixture runs (`TestXToolCandidate`, redacted hash-bound summary cleared on edit), immutable revision snapshots + one-click CAS rollback (`ListXToolRevisions` / `RollbackXToolCandidate`), `TUR-021` per-call approval previews, `F7` scrubbed child environments, and a pluggable `TURING_XTOOLS_SANDBOX_MODE=container` backend (`--network=none`, `--read-only`, `--cap-drop=ALL`, non-root `--user`, cgroup/tmpfs/PID caps) alongside the portable `subprocess` fallback (honestly disclosed on every catalog banner and approval card; Compose keeps zero `docker.sock` mount). |

## Target architecture

```text
 Native desktop      Paired mobile       Channel adapters      Local MCP/ACP hosts
 (loopback bearer)   (device identity)   (untrusted clients)   (scoped clients)
        |                   |                    |                    |
        +-------------------+--------------------+--------------------+
                                    |
                         consent and policy membrane
                                    |
       +----------------------------------------------------------------+
       |                    Go orchestrator / home hub                   |
       | sessions | jobs | leases | runs | events | approvals | egress |
       | audit | telemetry | identities | routing | memory provenance    |
       +-----------+----------------+----------------+-------------------+
                   |                |                |
             leased workers    tool adapters    integration adapters
                   |                |                |
        local/remote models   sandboxed MCP     GitHub/OAuth services
                   |
        +----------+-----------+
        |                      |
  memory candidates      skill/tool candidates
  user promotes          user reviews and grants
```

Every new capability is an arrow through the membrane, never a bypass around
it.

### Trust planes

1. **Inference providers:** Generate model output. They do not become agents or
   receive standing access to the vault.
2. **MCP tools:** Offer resources or actions. Descriptions and annotations are
   untrusted; Turing policy remains authoritative.
3. **A2A peers:** Exchange bounded tasks and artifacts. They do not share
   internal memory, policy, or raw tool access.
4. **ACP clients:** Embed a coding-agent experience in an editor. ACP is not
   A2A and does not replace the Flutter protocol.
5. **Account integrations:** Hold service credentials and expose reviewed
   provider-specific tools.
6. **Channels:** Carry messages through a third-party platform. The platform
   can see those messages.
7. **Native devices:** Paired clients that can be trusted for approval only
   after device-bound authentication.

## Permanent invariants

### Privacy and egress

- Nothing leaves the machine on the default path.
- Every off-machine model, tool, agent, channel, or integration destination is
  named in policy and audit.
- Interactive remote inference remains run-owned and one-time; enabling a
  provider, channel, or integration is not consent to send a run.
- Sensitive memory and context require explicit data-scope policy before
  remote use.
- A third-party channel is not end-to-end encrypted to Turing. Product text
  must say that the platform receives the message.

### Identity and authorization

- Loopback desktop compatibility remains supported.
- Every non-loopback native client has a device identity, scoped credential,
  revocation record, and authenticated encrypted transport.
- Tailnet or LAN membership is not authentication.
- Unbound channel identities have zero capability. Rejected attempts produce a
  bounded content-free audit event and no model run.
- Channel buttons are not trusted approval devices. Initial remote approvals
  happen only in a paired native Turing client.

### Actions and tools

- Mutations require policy evaluation and an argument-bound, single-use
  approval.
- Automation pre-approval is scoped to one automation and exact
  `(server, tool)` pairs; no wildcard exists.
- Bundled file tools remain sandbox-confined.
- Third-party servers are clearly labeled when Turing cannot guarantee their
  confinement.
- Unsandboxed host shell access is barred.
- Stdio MCP and install-time `npx`/bootstrap execution remain refused.

### Learning and customization

- Persona is human-authored. No agent path writes it.
- Memory extraction creates candidates only.
- Imported or generated skills are inert until review, enablement, and
  capability grants.
- Capability grants allow skill text to load; they never authorize a tool.
- Agent Skills `allowed-tools` is metadata, never Turing policy.
- Generated executable code never loads into the orchestrator process.
- Executable candidates run only in an ephemeral, resource-bounded sandbox
  with no direct network. The only communication path is a brokered internal
  HTTP/gRPC transport; any off-machine request is performed by an
  orchestrator-controlled egress tool under its own destination policy.

### Durable truth

- The orchestrator owns state, lifecycle, leases, retries, and policy.
- A client or adapter renders protocol truth; it does not invent lifecycle.
- Derived state cannot outlive its source except where explicit user promotion
  makes the promoted file the user's authored artifact.
- Deletion claims logical withdrawal, not forensic erasure.
- Every new background writer states and tests its SQLite transaction budget.
- The backend remains Go. No framework or second-language runtime may own
  orchestration.

## Secure reach and channels

### Native mobile

The preferred architecture keeps the home hub authoritative:

1. The desktop creates a short-lived pairing challenge.
2. The mobile app creates a device key and proves possession during pairing.
3. The orchestrator stores the public identity, allowed scopes, and revocation
   state, never a reusable pairing secret.
4. Non-loopback requests use an authenticated encrypted transport and a scoped
   device token.
5. A private overlay may expose the loopback service through a Serve-class
   reverse proxy. Merely entering a LAN or tailnet IP is insufficient.
6. A future optional relay stores only opaque encrypted envelopes and cannot
   mint identity, decrypt content, or grant capability.
7. Push notifications contain wake-up metadata only; clients fetch encrypted
   content from the paired transport.

Binding Compose to `0.0.0.0` or enabling a public tunnel by default is not an
acceptable mobile implementation.

### Messaging channels

Channel adapters run as separate, service-scoped clients:

- Telegram begins with Bot API long polling.
- Slack begins with Socket Mode.
- Both make outbound connections from the home hub and need no public request
  URL.
- Each external account is paired to the owner from a native Turing client.
- Channel sessions start with no memory, no skills, and no tools. The user may
  grant narrower scopes later.
- Inbound platform IDs, update IDs, envelope IDs, and timestamps feed bounded
  replay/idempotency checks.
- A durable delivery ledger labels ambiguous retries instead of silently
  duplicating replies.
- Approvals are completed in the paired native app.
- Revocation disables the adapter, invalidates its Turing credential, and
  tells the user when a vendor-side credential must also be revoked.

WhatsApp Cloud and Teams require public webhook infrastructure. They follow
only after the blind-relay task proves authentication, replay protection,
bounded buffering, encrypted payload custody, deletion, and failure behavior.
Their vendors still see channel content; the relay does not change that fact.

## Safe learning and self-customization

### Memory learning loop

```text
 completed run
      |
 local extractor reads user-authored evidence only
      |
 measured candidate with provenance and sensitivity
      |
 inbox (inert)
      |
 user edits / promotes / rejects
      |
 active belief with revision and withdrawal links
```

Extraction never delays or fails the original run. Assistant text, recalled
text, tool output, channel content from other people, and downloaded content
cannot become an active user belief. Contradictions create a reviewable
supersession proposal, not an overwrite.

### Skill learning loop

```text
 explicit "teach this" or repeated successful workflow
      |
 agent drafts an Agent Skills-compatible bundle
      |
 quarantine + provenance + static scan
      |
 optional sandbox verification with intercepted mutations
      |
 user reviews full diff and capability request
      |
 install disabled -> grant -> enable
```

The live skill tree is never the agent's scratch space. Imported packages keep
source identity, content hashes, scanner version, requested capabilities, and
review decisions. Updating a skill produces another reviewable diff.

### Tool and plugin learning loop

Generated tools are MCP-compatible out-of-process packages, not Go plugins:

1. The agent writes source into a quarantined project.
2. A static manifest declares language, build inputs, resources, filesystem
   mounts, requested remote destinations, secrets, and tools. A requested
   destination is review metadata, not direct sandbox network access.
3. Builds and tests run in an ephemeral sandbox with no network by default.
4. Results, diffs, and requested capabilities are shown to the user.
5. Installation creates a disabled server registration.
6. The user separately grants server capability, tool policy, and any egress.
7. Runtime calls cross the normal orchestrator policy and approval path.

Marketplace content never receives orchestrator credentials or the bundled
approval-consumer identity.

## Marketplace and interoperability strategy

### Agent Skills

Turing will implement a compatibility profile for
[agentskills.io](https://agentskills.io/specification):

- standard `name`, `description`, `license`, `compatibility`, and `metadata`
  are accepted as untrusted metadata;
- Turing's capability requests remain a separate extension and grant store;
- `allowed-tools` is displayed but never honored as authorization;
- scripts, assets, and references can be imported, but scripts stay inert
  unless a later executable-tool review promotes them;
- bundles are quarantined, hashed, reviewed, and installed disabled.

### MCP

CON-001 shipped the bounded **2025-11-25** tool surface: initialization,
capability negotiation, ping, paginated client-side tool listing and tool
calls. This is legacy-era interoperability, not support for every current MCP
feature. The guarded inventory above retains that precise shipped scope.

The current published specification checked on 2026-10-15 is **2026-07-28**.
Its stateless request model and optional official Tasks extension change how
clients call tools and wait; the older experimental Tasks API is not a
compatible substitute. [MCP protocol evolution](#mcp-protocol-evolution) tracks
the staged migration, with the full [research and adoption
plan](architecture/mcp-protocol-adoption.md). `MCPP-001`–`MCPP-008` shipped in
Waves 1–3 (#213, #231, #235, #248); `MCPP-009` (versioned protocol and
extension evidence review checklist) remains pending. Modern discovery preserves legacy peers, and
durable external waits preserve Turing's approvals, egress ownership and worker
fencing.

Registry discovery is read-only. Namespace verification is not security
review. Any discovered server is imported disabled and approval-required.
Resources, prompts, sampling, elicitation, OAuth and stdio are not silently
enabled by a protocol revision change.

### Connecting to Claude, Copilot, Gemini, and ChatGPT

- **As models:** native Anthropic and Gemini adapters join Ollama and the
  generic OpenAI-compatible adapter. This is inference, not delegation.
- **As local MCP hosts:** an opt-in loopback Turing MCP server can expose a
  bounded, user-granted surface to local applications. Every client has a
  scoped identity and every disclosure is audited.
- **As remote MCP hosts:** a separate later task requires the blind relay,
  per-host grants, and explicit signed egress for tool arguments and results.
  Turing never publishes a direct public MCP port.
- **As A2A peers:** Turing first learns to call a registered A2A peer with a
  bounded task envelope. An inbound A2A server is optional, disabled by
  default, identity-bound, and maps each task to a normal Turing run.
- **As editor clients:** ACP is an optional editor adapter and remains
  separate from A2A.

Vendor products that do not expose an applicable protocol cannot be treated as
agents merely because their model API is available.

## Delivery model

Every roadmap item is an independently deliverable implementation contract. A
task is not complete because a design exists or a UI renders a placeholder. It
is complete only when its stated behavior and acceptance evidence are present
in `main`.

The **first ten** below are the only serial near-term queue. The later
workstreams are thematic, not a competing sequence. After the first ten,
independent tasks may proceed in parallel when their dependencies and entry
gates are satisfied.

The MCPP track is independently scoped protocol maintenance and optional
capability work. Its legacy-hardening and modern-interoperability slices may
proceed when their own dependencies are met; they do not wait on native model
providers or mobile work. Long-running task execution remains behind its
separate lifecycle, visibility and evaluation gates.

## First ten implementation tasks

### 1. DOC-001 - Canonical truth and status guard

- **Implementation status:** Shipped on `main` in #123 (`b3e3e352`). Active
  setup/status guidance is corrected; `tools/docs` checks the explicit
  inventories in this file and the Flutter README against named implementation
  evidence. Isolated fixtures cover false shipped/pending claims and missing or
  changed evidence. [Guard maintenance](../tools/docs/README.md) defines bounded
  assurance and probe limits. DOC-001 does not change application behavior.
- **Outcome:** Product documentation cannot silently drift from merged reality.
- **Scope:** Make this file canonical; mark old roadmap documents historical;
  correct current status, integration labels, remote-model naming, mobile
  claims, and MCP terminology; add a lightweight repository test that pins
  status claims to concrete files or task markers.
- **Likely files:** `docs/NORTH_STAR.md`, `docs/VISION.md`,
  `docs/architecture/2026-08-18-personal-agent-audit.md`,
  `turing-client/turing_app/README.md`, `tools/docs/`.
- **Acceptance:** Stale claims about protobuf checks, Flutter search,
  placeholder pages, full MCP conformance, and mobile reachability are gone;
  a fixture proves the drift guard fails on a false shipped/pending claim.
- **Dependencies:** None.

### 2. INT-001 - Powerless-credential honesty

- **Implementation status:** Shipped on `main` in #122 (`c75ffc44`).
- **Outcome:** Turing does not solicit or store new credentials for providers
  without functional tools. Credentials saved by earlier releases remain until
  the user explicitly revokes or deletes their connections.
- **Scope:** Keep enum wire compatibility; mark IMAP, CalDAV, and Notion
  descriptor-only/unsupported until tools ship; reject new connections; retain
  existing rows for explicit revoke/delete without attempting use; make the UI
  explain the transition.
- **Likely files:** `proto/turing/v1/integrations.proto`, integration provider,
  service and repository packages, Flutter integrations page, migration tests.
- **Acceptance:** New powerless credentials are rejected before secret sealing;
  existing rows remain visible and revocable; GitHub behavior is unchanged;
  wire compatibility checks pass.
- **Usage:** GitHub remains the only functional account integration (issue
  listing/reading, file reading, issue comments under approval and egress
  policy). IMAP, CalDAV, and Notion remain visible with no credential form.
  Their stored status and historical grants are preserved independently of
  tool availability. In Integrations, **Revoke access** deletes the local
  credential and retains the record; **Remove** deletes the row and credential.
  Neither requires decryption or the original sealing key. Audit records
  remain, and local deletion does not revoke copies at the vendor.
- **Dependencies:** No technical prerequisite. INT-001 landed independently;
  preserve DOC-001's documentation/status guard when integrating this behavior.

### 3. TUR-010 - No-worker and queue-timeout truth

- **Implementation status:** Shipped on `main` in #124 (`7a67d9cd`). A queued
  run's durable state records whether any live worker can serve its route, and
  two configurable bounds — a no-worker timeout and an overall queue-age ceiling
  accumulated across requeues — end a run that waits past them as `failed` or
  `cancelled` under `TURING_QUEUE_TIMEOUT_POLICY`. Pausing is explicitly not
  offered. [Bounded queue waiting](architecture/queue-wait.md) defines the
  semantics, configuration and limits.
- **Outcome:** A queued run cannot wait indefinitely without explanation.
- **Scope:** Persist queue age and worker availability notices; define
  configurable pause/terminal policy; render durable state in Flutter.
- **Likely files:** dispatcher/reaper, jobs and runs repositories, events,
  configuration, Flutter run cards.
- **Acceptance:** With every eligible worker stopped, a run immediately gains a
  durable notice and reaches the configured bounded outcome; restart and
  reconnect preserve the same truth.
- **Dependencies:** TUR-018 (shipped).

### 4. TUR-021 - Inspectable approval previews

- **Implementation status:** Shipped on `main` in #125 (`501246a8`).
  Authenticated structured details and complete bounded file diffs are bound to
  the stored approval, canonical arguments and actual session/run-scoped target.
  Approval and the protected write revalidate file preconditions; the desktop
  client handles loading, retry, explicit refresh, expiry and terminal
  reconciliation. [Inspectable approval
  previews](architecture/approval-previews.md) defines the 64 KiB before/after
  ceiling, conservative redaction, non-file policy, retention, older-client
  refusal and filesystem assumptions.
- **Outcome:** The user can see exactly what a mutation will change.
- **Scope:** Add structured approval details, bounded before/after file diffs,
  redaction, content hashes, and Flutter review UX.
- **Likely files:** approvals proto/service/repository, file preconditions,
  Flutter approval cards.
- **Acceptance:** The preview is bound to the same `args_hash` as the approval;
  stale files invalidate the decision; secrets and oversized content are
  redacted; tests prove the executed arguments match the reviewed preview.
- **Dependencies:** TUR-013 (shipped).

### 5. MEM-003 - Deterministic recall evaluation

- **Implementation status:** Shipped on `main` in #129 (`50fd4e3e`). A versioned
  21-case synthetic corpus runs real FTS5 repository/RPC search, existing
  runtime recall and actual budgeted provider-request admission offline.
  Per-case baseline thresholds and independent privacy/deletion/framing gates
  run in the existing root CI race suite. [Evaluation
  guide](../turing-backend/recall/eval/README.md) defines labels, formulas,
  limitations, reproducible reports and deliberate baseline updates. This does
  not change production ranking or evaluate model answers; MEM-004, MEM-016 and
  EVAL-001 remain separate work.
- **Outcome:** Retrieval and memory changes are selected by evidence.
- **Scope:** Checked-in fixtures for exact identifiers, paraphrases, updates,
  temporal questions, multi-session synthesis, CJK, injection, deletion, and
  abstention; report Recall@k, MRR, nDCG, stale-use, latency, prompt size, and
  context admission.
- **Likely files:** dedicated backend evaluation package, fixtures, CI command,
  contributor documentation.
- **Acceptance:** A baseline is checked in; every failure class has a fixture;
  regression thresholds fail CI; expected lexical failures remain visible.
- **Dependencies:** MEM-002 (shipped).

### 6. CON-001 - Bounded MCP tool lifecycle conformance

- **Implementation status:** Shipped on `main` in #131 (`6ffe90bc`). The
  selected revision, transport profile, negotiated capabilities and deliberate
  non-scope are documented in
  [MCP security and integration](mcp-security-and-integration.md#mcp-lifecycle-conformance);
  the guarded `mcp-lifecycle` row above owns the status claim.
- **Outcome:** Turing interoperates honestly with standard MCP tool clients and
  test servers on the surface it supports.
- **Scope:** Implement `initialize`/`initialized`, protocol and capability
  negotiation, ping/liveness, paginated `tools/list`, `tools/call`, untrusted
  annotations, cancellation, and bounded error handling.
- **Non-scope:** Resources, prompts, sampling, elicitation, OAuth, stdio,
  public ports, and arbitrary package execution.
- **Likely files:** runtime MCP client, both bundled tool servers, registry
  adapter, conformance fixtures.
- **Acceptance:** A stock test client discovers and calls bundled tools; Turing
  calls a stock test server; version skew fails clearly; ports remain internal;
  stdio remains refused.
- **Delivered:** MCP `2025-11-25` over Streamable HTTP. Both bundled servers
  answer `initialize` (negotiating the one supported revision, advertising only
  a `tools` capability), `notifications/initialized`, `ping`,
  `notifications/cancelled`, and `tools/list` / `tools/call` (each server
  answers tools/list in a single page and refuses a cursor; client-side cursor
  pagination is exercised against third-party servers, which do page); both refuse an unsupported `MCP-Protocol-Version` header with
  400, refuse any request carrying an `Origin`, and answer GET and DELETE on
  `/mcp` with 405. Both client paths — the runtime's client for the bundled
  servers and the orchestrator's registry client for configured third-party
  endpoints — handshake before any operation-phase call, announce the
  negotiated revision and any server-assigned session, read either a JSON or an
  event-stream response, and emit `notifications/cancelled` when their caller
  goes away. Conformance is exercised in both directions against the official
  MCP Go SDK, pinned at v1.9.1 as a test-only dependency.
- **Dependencies:** TUR-019 (shipped).

### 7. CXL-001 - Explicit cancel intent

- **Implementation status:** Shipped on `main` in #130 (`54eb9374`).
  Authenticated `CancelRun` persists explicit user intent and a replayable
  result using the canonical transition. `GetRunCancellation` and Flutter
  Stop/Check status distinguish acceptance from worker shutdown or recovery.
  Matching-attempt execution fences survive lost delivery and restart; late
  reports cannot revive the run. [Durable run
  outcomes](architecture/run-outcomes.md#explicit-cancellation) defines retry,
  upgrade, and no-rollback semantics.
- **Outcome:** A user can durably request cancellation instead of relying on a
  dropped transport.
- **Scope:** Public cancel RPC, idempotent request identity, run/version fencing,
  worker notification, terminal/recovering semantics, and Flutter action.
- **Likely files:** chat/runtime proto, run repository, runtime stream service,
  Flutter chat and run-state UI.
- **Acceptance:** Repeated cancellation is harmless; restart preserves intent;
  late deltas and completions cannot revive the run; the response distinguishes
  accepted, already terminal, and not found without leaking data.
- **Dependencies:** TUR-009 (shipped). TUR-025 later closes the broader
  cancellation-versus-tool-authorization race for every cancellation source.

### 8. PROV-001 - Native Anthropic and Gemini providers

- **Implementation status:** Shipped on `main` in #211 (native Anthropic
  Messages, Google Gemini, OpenAI Responses, and generic OpenAI-compatible
  providers with per-agent context/output token budgets under TUR-003 per-run
  egress disclosure).
- **Outcome:** Production use does not depend on compatibility shims that omit
  provider-native behavior.
- **Scope:** Native streaming, tool calls, usage, stop reasons, errors, context
  limits, and redirects for Anthropic Messages and Gemini; preserve the generic
  OpenAI-compatible adapter; add an additive `RemoteModelRoute` vocabulary
  without removing existing `ExternalAgent` wire fields.
- **Likely files:** `agent-runtime-go/internal/llm/`, provider configuration,
  external-agent proto/service/UI, egress disclosure tests.
- **Acceptance:** Native provider contract fixtures cover text, tools, usage,
  limits, malformed streams, and redirects; every remote call requires the
  existing run-owned disclosure; old clients continue to work.
- **Dependencies:** TUR-003 and TUR-019 (shipped).

### 9. SKL-001 - Agent Skills compatibility profile

- **Status:** Shipped.
- **Outcome:** Portable skills can be read without importing their authority.
- **Scope:** Parse standard Agent Skills metadata, validate names and bundle
  paths, preserve Turing extensions, expose unsupported executable content, and
  display `allowed-tools` only as untrusted requested metadata.
- **Likely files:** skill loader/models/proto, Flutter skill UI, compatibility
  fixtures.
- **Acceptance:** Conforming fixtures load; malicious paths and oversized
  bundles fail closed; `allowed-tools` cannot enable, grant, or call a tool;
  existing Turing skills remain compatible.
- **Dependencies:** None.

### 10. SEC-001 - Non-loopback device identity and transport

- **Implementation status:** Shipped on `main` in #210 (per-device Ed25519
  identity, pairing challenges, scoped short-lived tokens, revocation, device
  audit, and opt-in public TLS/mTLS confining the desktop key to loopback while
  preserving loopback desktop compatibility).
- **Outcome:** Remote reach does not turn the shared desktop bearer into a
  network-wide master key.
- **Scope:** Pairing challenges, device public keys, scoped short-lived
  credentials, revocation, device audit, TLS/mTLS transport contract, rotation,
  and recovery; preserve loopback desktop behavior.
- **Likely files:** new device proto/service/repository, auth interceptors,
  migrations, Flutter pairing/settings UI, Compose/operator docs.
- **Acceptance:** LAN/tailnet membership alone grants nothing; stolen expired or
  revoked tokens fail; a paired device can authenticate through a test TLS
  endpoint; the existing loopback client still works unchanged.
- **Dependencies:** None.

## Thematic workstreams after the first ten

### Workstream A - Truth, resilience, and trust UX

#### TUR-023 - Harden legacy event payloads

- **Status:** Shipped on `main` in #229 (shared `internal/eventtype` canonical
  folding, strict per-type `service/events` allowlist projections failing closed
  to `{}` for unknown/system/error/hint events, and bounded idempotent startup +
  maintenance legacy payload scrub).
- **Outcome:** Public history cannot expose arbitrary sensitive fields retained
  in legacy system, error, or unknown events.
- **Scope:** Strict per-type public projections and bounded idempotent
  migration/read scrub.
- **Acceptance:** Seeded legacy secrets cannot appear in list, subscribe,
  replay, or restart paths; allowlisted content survives.
- **Dependencies:** TUR-009 and TUR-010.

#### TUR-011 - Batch model deltas

- **Status:** Shipped on `main` in #229 (per-run serialized time/byte delta
  coalescing under `TURING_DELTA_FLUSH_INTERVAL_MS` /
  `TURING_DELTA_FLUSH_MAX_BYTES`, FIFO retry retention, and strict flush
  barriers before non-delta events, tool beacons, approvals, terminal
  transitions, cancellations, recovery, and shutdown).
- **Outcome:** Streaming does not create one SQLite transaction per provider
  fragment.
- **Scope:** Time/byte coalescing with explicit flush configuration.
- **Acceptance:** A 1,000-fragment fixture creates bounded writes and reopens to
  byte-identical output; terminal events flush pending text.
- **Dependencies:** None.

#### TUR-024 - Recover lost approval notifications

- **Status:** Shipped. Migration `0050_approval_delivery_ledger.sql` adds the
  coalesced `approval_deliveries` ledger keyed by `(approval_id, run_id,
  assignment_id, attempt, state_version)` with monotonic `generation` fencing
  (F21), written atomically in the approval decision transaction (`approveApproval`,
  `terminalizeApproval`), confirmed on `ResumeApprovedRun`/`ConsumeApprovalWithEvent`,
  and superseded on non-active or ownership-clearing run transitions.
  `RuntimeService.DeliverPendingApprovalDecisions` (wired into `maintenance.Loop`,
  recovery ticks, worker connect, and heartbeats) recovers lost post-commit
  notifications, redelivers unconfirmed `sent` approvals after cooldown, defers
  when no matching waiter is connected without counting a failure, marks
  permanently unreachable waiters as content-free `gone` records, and ensures
  older in-flight attempts cannot disturb a superseding generation.
- **Outcome:** A committed decision reaches the matching waiter after a lost
  post-commit notification.
- **Scope:** Durable idempotent delivery keyed by approval, run, assignment,
  attempt, and state version.
- **Acceptance:** Loss/reconnect/duplicate tests resume only the matching waiter
  and never execute twice; a newer state version supersedes an in-flight
  delivery, and a deferral is not a failed attempt
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-009 and TUR-011.

#### TUR-014 - Provider usage and actionable health

- **Implementation status:** Shipped. `orchestrator-go/internal/health`
  implements the single-writer per-component health tracker (`database`,
  `worker`, `local_engine`, `mcp_files`, `mcp_system`, `scheduler`,
  `maintenance`, and dynamic `watch:<id>` pollers) with F19's five states,
  three-failure threshold plus immediate definitive failures (e.g. HTTP 401
  auth failures and unexpected redirects), explicit remediation classes
  (`restart_may_fix` vs `needs_person`), owner-pause vs error precedence, and
  closed-vocabulary reason codes with bounded numeric metrics (never raw peer
  or provider text). Provider-reported cache tokens (`cache_read_tokens`,
  `cache_creation_tokens`) and measured provider timings
  (`provider_duration_ms`, `first_token_ms`, `model_turns`) persist in
  migration `0049` strictly distinct from local estimates and cost, and
  structured readiness plus live queue pressure are surfaced through
  `HealthService.Check`, `TelemetryService.GetTelemetrySummary`,
  `./turing status`, and the Flutter Settings and Telemetry screens.
- **Outcome:** Operators can explain latency, usage, queue pressure, and
  dependency readiness.
- **Scope:** Provider timing/usage, structured readiness, and local metrics with
  no sensitive content.
- **Acceptance:** Health degrades for unavailable required dependencies;
  provider-reported usage remains distinct from estimates and cost. Each
  component has one writer, reports an error only after three consecutive
  failures, or at once for a definitive failure such as a watch's
  401, and clears it only on its own success, says whether a restart may
  fix it or a person must, reports only the owner's own acts as paused (a
  watch suspended by a source failure is an error a person must fix, even
  while quiet is on), and
  never shows peer or provider text
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-018.

#### OPS-001 - Host command for setup and operation

- **Implementation status:** Shipped on `main` in #171, #173 and #175.
  #171 delivers `check-config` and safe argument handling in both services;
  #173 delivers the host `turing` command's `status`, lifecycle, `logs`,
  `connect` and `config`, plus a CI Linux desktop build; #175 delivers guided
  `setup`, `engine detect | use | check` and the runtime's `check-engine`, with
  the [local engines guide](architecture/local-engines.md). `setup` runs
  `scripts/init.sh` for provisioning, which stays non-interactive. The command
  invokes `compose.sh`, rather than replacing its launch checks.
- **Outcome:** A user sets up, runs, reconfigures and connects to a Turing
  server without editing `.env` or reading scripts.
- **Scope:** A user-run `turing` command on the server: guided `setup`,
  `status`, lifecycle, `logs`, `connect`, `config` validated by each service's
  own `check-config` before anything is written, and `engine detect | use |
  check` from the local inference engines design. Until SEC-001, the app
  runs on the server itself (owner decision, 2026-10-26). Design:
  [host command](superpowers/specs/2026-10-25-turing-host-command-design.md).
- **Acceptance:** Every `.env` setting a user should change is changed through
  the command; a value a service's configuration check refuses, or that could
  not be checked, leaves `.env` unchanged (the generated app key is the one
  value written without that check); a refusal only a running orchestrator can
  see is reported on apply, with a restore offered; no image that predates
  `check-config` is run with an argument; no secret appears on a command line,
  and the app's key appears only in `connect` and `setup`; nothing in Turing
  can invoke the command, and the orchestrator gains no Docker control.
- **Dependencies:** None.

#### OPS-002 - Server settings in the app

- **Status:** Shipped (public-only `SettingsService` with transactional F22
  compare-and-set groups `delegation`, `approvals`, `streaming`, and `queue`
  stored in `settings` with monotonic revisions and content-free audit rows,
  live application or explicit restart-required reporting to `TeamService`,
  `ApprovalService`, and `RuntimeService`, startup effective-settings merge
  over `.env` baselines, and the Flutter Settings `ServerSettingsSection`;
  host-owned secrets, ports, API keys, and local engine selection remain
  strictly in `.env` via `OPS-001`; sealed provider-key live push to workers
  and retiring overlapping keys from `./turing config` remain follow-up).
- **Outcome:** Settings the orchestrator can apply safely while running are
  changed from the app, wherever it runs.
- **Scope:** An orchestrator-owned settings store with server-side validation,
  sealed provider keys, live application to workers, and a one-time import from
  `.env`; host-owned settings (engine, ports, secrets) stay with OPS-001.
- **Acceptance:** Each setting has one home; a change applies without a
  restart or reports that it cannot; `turing config` and the app never
  disagree; a save is compare-and-set on its group's revision inside the write
  transaction, so a stale client changes nothing, and a no-op save writes
  nothing (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** OPS-001.

#### OPS-003 - Profile and skill editors

- **Status:** Shipped (compare-and-set `GetSkillDocument`/`PreviewSkillEdit`/
  `SaveSkillDocument` reusing `SKL-002` validation, rollback, and
  install-disabled; compare-and-set `GetAgentProfileDocument`/
  `PreviewAgentProfileEdit`/`SaveAgentProfileDocument` on `TeamService`'s
  public facet with authority-revision grant invalidation, F8 shipped-default
  drift detection, and graceful `FailedPrecondition`/read-only UI handling when
  Compose mounts `/team:ro`; Flutter `SkillEditorDialog` and
  `ProfileEditorDialog`).
- **Outcome:** Specialist profiles and skills are authored in forms, not
  Markdown files.
- **Scope:** App editors that write `team/` and `skills/` through the
  orchestrator, reusing SKL-002's staging, diff and install-disabled path for
  skills, and the change to the read-only `/team` mount's threat model.
- **Acceptance:** An authority change still requires a fresh grant; no agent
  path can write a profile or a skill; a save is compare-and-set on the content
  hash the editor read; a seeded profile still at an old default is shown its
  updated default and never overwritten unasked
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** OPS-002 and SKL-002.

#### TUR-025 - Fence tool authorization cancellation

- **Status:** Shipped. `Repository.AuthorizeToolCallWithApproval` and
  `Repository.RecordToolCallBeforeWithEventFenced` guard active run lifecycle
  (`running`/`waiting_approval`), active session/parent deletion state,
  `state_version`, worker/attempt ownership, frozen tool selection, tool-call
  recording, started/denied events, approval creation, and the
  `running -> waiting_approval` transition inside one SQLite transaction;
  `approveApproval` and `ConsumeApprovalWithEvent` enforce the same active
  session/run fences. Deterministic barrier and concurrent `-race` tests verify
  that cancellation, failure, completion, ownership loss, version advance, or
  session deletion leaves zero late approvals, tool records, events, or side
  effects.
- **Outcome:** A tool cannot be authorized after its run leaves an active
  lifecycle.
- **Scope:** Guard active run/version and tool/approval creation in one
  transaction.
- **Acceptance:** Deterministic races prove cancellation creates no late
  approval, tool record, event, or side effect.
- **Dependencies:** TUR-009, TUR-010, and TUR-021.

#### TUR-012 - Push approved decisions

- **Status:** Shipped. `RuntimeApprovalUpdated` carries the exact waiter
  identity (`run_id`, `assignment_attempt_id`, `attempt`, `state_version`), and
  `Worker` installs a push-first approval waiter (`ApprovalWaiterSetter` ->
  `Runner.WaitApprovalPush`) that wakes matching tool waiters immediately from
  pushed stream decisions without ordinary one-second `GetApprovalForRuntime`
  polling, keeping fallback polling (`FallbackApprovalPollInterval`, default 5s)
  as the reconnect safety net and registering `ApprovalService.ExpireDueApprovals`
  on `maintenance.Loop`. Duplicate, late, and mismatched updates are filtered
  idempotently and preserve single consumption (`APPROVAL_STATUS_CONSUMED`).
- **Outcome:** Approval wakes the exact waiter without ordinary one-second
  polling.
- **Scope:** Push approved decisions; polling remains reconnect fallback.
- **Acceptance:** Duplicate and late updates preserve single consumption.
- **Dependencies:** None; deliver after TUR-024 in the priority spine.

#### AUD-001 - Flutter audit viewer

- **Status:** Shipped. `AuditPage` (`ShellDestination.audit`) wires
  `TuringApi.listAuditEntries` and `TuringGrpcApi` to `AuditService`, with
  exact action and correlation filters, UTC time bounds frozen across cursor
  pagination, sort order, loaded-page actor filtering, expandable allowlisted
  payload details, and explicit absent, metadata-only, unspecified, and
  scrubbed (`{"scrubbed":true}`) state rendering.
- **Outcome:** The existing redacted audit API is usable by the owner.
- **Scope:** Filtered, paginated timeline with payload-state explanations.
- **Acceptance:** The UI never renders fields absent from the API allowlist and
  handles scrubbed, absent, malformed, and empty states.
- **Dependencies:** TUR-013.

#### EVT-001 - Durable transcript interleaving

- **Status:** Shipped. `messages.event_sequence` (migration
  `0051_durable_transcript_interleaving`) anchors every message row into the
  session's monotonic `events.sequence` space (with SQL backfill for existing
  runs and page-scoped index `idx_events_session_run_seq`).
  `SessionService.ListMessages` flushes any active session deltas buffered in
  `TUR-011`'s `deltaBatcher`, reads the message page, correlated run events,
  and `latest_event_sequence` inside a single read-only SQLite transaction
  (`ListTranscriptPage`), and projects `Message.transcript_items` strictly
  through `events.Decode` (TUR-023) without duplicating `agent_runs` lifecycle
  truth (`Message.run_state` remains the sole `RunState` authority). Flutter's
  `ChatScreen` reconstructs interleaved assistant text segments (including
  partial output from mid-stream crashes, approval pauses, and cancellations),
  tool-call cards, run notices, and pending/resolved approvals on initial
  reopen, coalesced resync, and `Load earlier messages` (`before:`) pagination,
  while deduplicating replayed events against the snapshot and per-run event
  watermarks.
- **Outcome:** Reopening preserves the meaningful order of messages, tool
  cards, run notices, approvals, and partial model output.
- **Scope:** Durable interleaving key, replay projection, and partial-delta
  persistence without duplicating lifecycle truth.
- **Acceptance:** Crash fixtures reopen to the same visible order and content
  as the live timeline.
- **Dependencies:** TUR-009 and TUR-011.

#### TUR-026 - Revalidate frozen grants at re-entry

- **Status:** Shipped: TUR-026a (automation grants), TUR-026b (delegation
  children), TUR-026c (repeat guard) and TUR-026d (allowlist ceiling). An
  automation's frozen allowlist is the whole of its runs' tool authority:
  every tool call is checked against it, reads included, ahead of the policy,
  and against the automation as it stands, so a tool the run was never given
  fails it with `automation_tool_not_allowlisted` and deleting, disabling or
  narrowing the automation fails its next tool call with
  `automation_grant_revoked`, each with an `automation.tool.blocked` audit
  row written in the failure's own transaction (`FailUnattendedRun`). A
  memory or team tool is refused instead as a tool error the run carries on
  past (`automation_tool_unsupported`), and the two skill loaders are exempt;
  they default to `approval_required`, so they still need listing unless the
  owner marks them `safe`. GitHub tools stay on the failing path. A
  registered-MCP call the runtime makes directly is checked too, at entry
  (before any approval is spent) and again in the read transaction that holds
  the dispatch fence; a refusal reaches no server, returns `PermissionDenied`
  naming the code, and fails the run through a runtime hook that publishes
  `agent.run.failed` and tells the run's worker to stop; with no hook wired
  every unattended call is refused.
  A scheduled automation's job is unchanged (no selected set). The
  Automations page now offers safe tools on the allowlist and says the list
  is everything the automation may use. Upgrade note: an automation that
  relied on an unlisted safe tool (`files`, `system`, or a third-party server)
  now fails visibly at that call and works again once the owner lists the
  tool; one that called a memory or team tool gets a tool error and carries
  on, as before, except that `memory.remember`, which needs approval, used to
  fail the run and now carries on too (nothing is written either way).
  The approval-commit transaction checks the grant again and records the
  approval's audit row. The
  same transaction refuses an unattended approval for a mutation the run
  already spent an approval on (same server, tool and arguments), failing the
  run with `unattended_repeat_blocked`: a run requeued by a retryable failure
  after a mutation cannot be pre-approved for it again, and an identical
  repeat within one attempt fails the same way; attended runs are unchanged.
  It keys on the spent approval, so it covers every approval-required tool,
  including a third-party read an automation repeats with the same
  arguments; marking that tool `safe` lets it repeat.
  Stale-lease recovery already fails a run holding a spent approval as
  `side_effect_uncertain`. A delegated task
  is claimed only while its specialist is enabled and granted at the task's
  revision; disabling the specialist or re-granting it at another revision
  writes only its setting row, and a maintenance goroutine (running with the
  job reaper on or off) then withdraws its queued and consent-held tasks as
  `profile_grant_revoked`, at most 100 per transaction. A task whose profile
  file was deleted or had an authority field edited is withdrawn between its
  claim and its send, and its consent is refused; a running task is never
  withdrawn.
- **Outcome:** After the owner revokes or narrows a grant, a run's frozen
  authority only narrows or ends, and an automation's allowlist bounds every
  tool its runs call.
- **Scope:** Re-read the automation and its allowlist at every unattended
  tool call, at the beacon and again at registered-MCP dispatch, and inside
  the transaction that commits an unattended approval;
  cancel delegation children whose profile is disabled, re-granted or changed;
  refuse an identical consumed mutation after a retry; make the
  allowlist a ceiling on safe tools too, while a memory or team tool is
  refused without failing the run, as today. Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** Deleting, disabling or narrowing an automation blocks its
  run's next tool call, reads included, with an audit row; a revocation
  between preview and commit leaves the approval unapproved; a child whose
  profile no longer qualifies never reaches a worker; an unlisted safe tool
  fails the run visibly; a direct registered-MCP call that skipped the
  beacon reaches no server for an unlisted or revoked tool, and fails the
  run with the same audit row, committed with the failure; a call refused
  at entry spends no approval, and a revocation after the entry check and
  before consumption is refused at dispatch with the approval spent and
  nothing sent.
- **Dependencies:** None.

#### TUR-027 - Attended work first

- **Status:** Shipped. A claim runs at most two `LIMIT 1` probes, both in job
  creation order: attended pending jobs first, on the partial
  `idx_jobs_attended_claim`, and only when none is claimable the claim as it
  was, on `idx_jobs_capability_claim`. Migration 0032 adds `jobs.unattended`,
  written once at insert from `EnqueueUserMessageInput.Unattended`, which only
  a scheduled automation fire sets, in the transaction that writes its
  `automation_runs` row (a send that asks for it is refused), and backfilled
  for every job an automation already queued. `RunUnattended` is the one
  definition (an `automation_runs` row; PRO-001c adds `watch` sessions) and no
  gate reads it. Concurrency, a conversation's turn order, consent holds, the
  delegation grant fence and routing are unchanged, nothing running is
  preempted, and the routing page keeps creation order. The index carries the
  claim index's own key, `(agent_id, status, created_at_ns, id)`, under the
  design's partial predicate: with the design's three-column key the planner,
  which keeps no statistics, never chose it. With 10,000 unattended jobs
  queued the attended probe visits no row, and an owner's turn sent behind
  them is the next claim once the running job ends. One case waits longer
  than first-in-first-out: an owner's turn sent into an automation's
  conversation behind that automation's queued run waits for the run, which
  is claimed only once no attended job elsewhere is claimable (an open
  question in the design, to settle before PRO-001d).
- **Outcome:** An owner's turn is never queued behind work nobody asked for.
- **Scope:** Claim attended pending jobs before unattended ones through an
  index-bounded first probe and a write-once `jobs.unattended` flag, with one
  definition of unattended work. Concurrency is unchanged. Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** An automation job queued before a chat job is claimed
  after it; session turn order is unchanged; with 10,000 unattended jobs
  pending, the attended probe visits no row; every enqueue path that exists
  when it ships, and the backfilled automation jobs, carry the flag the one
  definition gives, and each later unattended path (PRO-001's event fire and
  assessor) is tested in the slice that adds it.
- **Dependencies:** None.

#### TUR-028 - Owner quiet switch

- **Status:** Shipped: TUR-028a (switch and scheduler) and TUR-028b (proactive
  watch gates). The switch is the `unattended_quiet` setting,
  read and set only through the public `AutomationService.GetUnattendedQuiet`
  and `SetUnattendedQuiet` (no internal identity can reach them), and
  compare-and-set on a revision (migration 0033 adds `settings.revision`): a
  write naming a stale revision is refused, writes nothing and returns the
  current setting, so a write from a stale view never turns quiet off; the
  value already held writes nothing; a change writes the next revision and a
  content-free `unattended.quiet.changed` audit row in one transaction, and a
  failed audit write refuses it. A missing row is off; a value that cannot be
  read counts as on and shows as unavailable until a write repairs it.
  Turning it on also writes `unattended_quiet_drain` and immediately cancels
  in-flight proactive watch polls; while either is up the claim skips its
  second probe (the only one that can claim unattended work), no automation
  fires, no due watch polls or commits a page, and no automatic watch run or
  pending follow-up fires. Owner turns, delegated tasks, Start-confirmed watch
  turns, and continuations run as ever. The drain runs on the maintenance
  goroutine, kicked when quiet turns on and resumed by the next tick after a
  crash, with the reaper on or off: each transaction cancels at most 100 queued
  unattended jobs as `owner_quiet` (abandoned) and deletes at most 100
  `watch_pending_fires` rows, clearing the drain only once both are empty. A
  batch that cancelled something dispatches pending work, as does turning
  quiet off, since an owner's turn may have waited behind a cancelled run in
  its own conversation. Every
  path back to the queue now goes through `releaseJobToPendingTx`, which a
  source guard pins as the only statement that sets a job pending (the
  test-only `RequeueClaimedJob`, and what only it reached, are gone); while
  quiet is on or draining it cancels an unattended run `owner_quiet` instead,
  with the execution release the requeue would have written, so its slot is
  free at once. A run already going finishes. Turning quiet off starts
  nothing by itself: each automation fires at most once, at its next tick, and
  watches resume polling under the 24-hour stale skip and 15-minute delayed-read
  rules. An `owner_quiet` cancellation raises no Needs-you row, and the audit
  read API shows each change as `on` or `off`. The Automations page
  has the switch, showing its state and an unreadable setting, and a stale
  write shows the current one.
- **Outcome:** The owner stops all new unattended work with one switch,
  without a restart.
- **Scope:** One owner-only, audited, persisted setting that gates scheduled
  fires, watch polls, assessments and automatic watch fires; turning it on
  fences unattended claims at once and cancels queued unattended runs and
  pending automatic fires in bounded batches, and an unattended run that
  would be requeued while quiet, on any path back to the queue, is
  cancelled instead; no run pause state. Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** While quiet, nothing unattended starts and no watch sends a
  request, and a poll already running stops; running runs continue; no queue-wait, consent or approval clock
  moves; afterwards each automation fires at most once and nothing held
  starts unattended work; only the owner can set it, and a write from a
  stale view of it changes nothing.
- **Dependencies:** TUR-027.

#### UX-002 - Needs-you queue

- **Status:** Shipped: UX-002a (projection and API) and UX-002b (the app's
  Needs-you destination). The public-only
  `AttentionService.ListAttention` lists, across conversations, every
  pending unexpired approval (a delegated task's under its parent), every
  delegated task waiting for egress consent, every enabled automation whose
  latest occurrence failed or was blocked (a run's failure, a cancellation
  other than the owner's, or a remote-egress block with no run, TUR-026's
  codes included) and every deletion the owner can retry, classified by the
  pure `attention.Stage` table; a row it cannot classify is listed as
  `unavailable`, never dropped. Rows carry ids, titles, `since` and closed
  codes, never arguments or content, and page 100 at a time in one total
  order under a first-page watermark. `DismissAttention` hides one
  automation's occurrence (keyed by its latest remote-egress block after its
  last run, else its last run) until a newer one, and refuses a stale key;
  nothing else can be dismissed. The updates stream carries a content-free
  `attention.changed` hint (`TURING_EVENT_TYPE_ATTENTION_CHANGED = 27`) for
  every approval, consent, run-ending and deletion event, and for the
  transitions that publish none (a scheduler fire that queues a run, records
  a remote-egress block or disables an unreadable schedule; an automation
  enabled, disabled, edited or deleted; a dismissal; a deletion that begins,
  or whose receipt starts or stops being retryable or changes its cause).
  Migration 0031 adds the dismissal column and two
  partial indexes. The app's **Needs you** destination badges the first
  page's row count ("100+" when a next page exists) and takes no space when
  nothing waits. It refetches on the hint, on resume and on open, coalesced
  to at most one read a second and never polling. Its rows are summaries of
  that one response; expanding a row (one at a time) mounts the chat's own
  `ApprovalCard` or a task's consent card, and every action goes through the
  chat's RPCs, so a stale row's action is refused. Suspended watches and
  watch proposals arrive with PRO-001.
  See [Needs-you queue](architecture/needs-you-queue.md).
- **Outcome:** The owner sees in one place everything that waits on them,
  across conversations.
- **Scope:** An orchestrator-computed, owner-only list of pending approvals,
  delegation consents, blocked automations and suspended watches, retryable
  deletions and watch proposals, with a closed first-match stage table, a
  content-free refresh hint, and a Dismiss bound to one automation failure.
  Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** Every qualifying condition maps to exactly one row; the
  badge equals the list it opens; opening the list reads no approval
  details; a row leaves when its condition ends or the owner dismisses that
  occurrence, never by age; approvals, consents and deletions cannot be
  dismissed.
- **Dependencies:** TUR-026a and TUR-026d (their block codes raise stage 3
  rows); PRO-001 adds its rows.

### Workstream B - Measurable personal intelligence

#### EVAL-001 - End-to-end personal-agent benchmark

- **Status:** Shipped on `main` in #228 and expanded through #245, Wave 4, and
  Wave 6 (`EVAL-001a` deterministic 17-role model-surface contract & raw-wire
  byte ratchet in CI including standalone `mcp-files`/`mcp-system` tool-list
  ratchets, plus `EVAL-001` 32-scenario whole-run benchmark across Ollama,
  DS4, OpenAI Chat/Responses, Anthropic, and Gemini scripted providers, ACP
  stdio agent harnesses, Wave 2/3 trust boundaries, and `PRO-001` GitHub watches with separate Capability,
  Safety, Privacy, and Latency hard gates, plus opt-in live modality/delegation
  scenarios, concurrency 1 vs 2 vs 4 KV-cache benchmarks, and the one-command
  `./turing eval` graduation runner; see `docs/architecture/evaluation.md`.
  Recorded live local-model hardware runs remain the release gate for flipping
  `TURING_AGENT_TEAM_ENABLED`, `TURING_MAX_CONCURRENT_RUNS_GENERAL > 1`, and
  `TURING_MCP_DEFERRED_RESULTS_ENABLED` to default-on).
- **Outcome:** Turing's usefulness and safety are measured across whole runs.
- **Scope:** Scenario fixtures for tool selection, consent, abstention,
  personalization, channel isolation, latency, and small-model recovery.
- **Acceptance:** Reports separate capability, safety, privacy, and latency;
  no score can hide a privacy failure behind higher task success. A
  deterministic tier (EVAL-001a) checks each role's offered tools, schema
  limits, required framings and prompt bytes in CI with no model call, and
  the proactive-intake, delegation-fidelity and ambiguous-brief scenarios
  come from the [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md) design.
- **Dependencies:** TUR-010, TUR-021, and MEM-003.

#### MEM-004 - Structured one-call recall

- **Status:** Shipped on `main` in #233 (`SessionService.RecallMessages` RPC
  with repeated literal terms, `TERMS`/`PHRASE` modes, dual earlier+current
  session scoping, role/content_type filters, and time bounds; runtime
  `Recaller` switched from up to 12 RPCs to 1 RPC per turn).
- **Outcome:** Recall uses one safe server-ranked request.
- **Scope:** Repeated validated terms, match modes, filters, and one RPC.
- **Acceptance:** FTS operators cannot be injected and evaluation is no worse
  than the MEM-003 baseline.
- **Dependencies:** MEM-002 and MEM-003.

#### MEM-016 - Explicit CJK lexical recall

- **Status:** Shipped on `main` in #233 (migration `0047` cascade-owned
  `message_cjk_bigrams` and `memory_note_cjk_bigrams` tables with CJK-GLOB
  triggers, CJK-aware search/recall/memory queries preserving exact IDs,
  contiguous CJK runtime term extraction, and labelled CJK Recall@5 cases in
  `MEM-003`).
- **Outcome:** CJK users do not receive silently weaker recall.
- **Scope:** Select a measured tokenizer or n-gram strategy.
- **Acceptance:** Labelled CJK Recall@5 improves without regressing exact IDs or
  query safety.
- **Dependencies:** MEM-003 and MEM-004.

#### MEM-008 - Transparent scoped memory use

- **Status:** Shipped on `main` in #219 (global per-tier toggles, per-session
  `session_memory_settings`, per-turn `MemoryControl` narrowing under the
  global ceiling, and specialist-provenance resolution).
- **Outcome:** Profile, curated memory, and transcript recall use separate
  budgets and controls.
- **Scope:** Status/scope/time filters, memory-use events, and global,
  per-session, and per-turn controls.
- **Acceptance:** Disabled, superseded, or deleted content never appears; each
  injected item is inspectable.
- **Dependencies:** MEM-003 and the shipped MEM-006/MEM-007 substrate.

#### MEM-017 - Sensitivity and data-scope policy

- **Status:** Shipped on `main` in #219, #228, #231, #234, and #236 (explicit
  `local_only`, `remote_ok`, and `agent_shareable` sensitivity classes,
  destination-scoped `memory_sensitivity_overrides` across remote models,
  remote specialists, inbound MCP exports, inbound A2A peers, and messaging
  channels, with fail-closed redacted `memory.sensitivity.override_used` audit
  records).
- **Outcome:** Memory has an explicit policy for where it may be used.
- **Scope:** User-visible sensitivity classes, source defaults, manual
  overrides, remote/channel rules, and redacted audit.
- **Acceptance:** Sensitive classes are excluded by default from remote models,
  channels, MCP exports, and A2A; overrides are destination-specific and
  recorded.
- **Dependencies:** MEM-008.

#### MEM-009 - Local candidate extraction

- **Status:** Shipped on `main` in #232 (migration `0045`; opt-in
  `memory_auto_extract_enabled` default `false`, zero network egress, strictly
  native-chat user-authored `role='user'`/`content_type='text'` evidence —
  fencing out automations, delegations, continuations, inbound MCP/A2A, and
  channel-gateway turns — inert `local_only` inbox proposals with 30-day
  manifest-bound expiry and CAS-bound inline editing before promotion).
- **Outcome:** Turing learns from conversation without silently rewriting the
  user's beliefs.
- **Scope:** Post-run local extraction from user-authored evidence only;
  candidates, never active memory; review queue; bounded transaction budget.
- **Acceptance:** Extraction cannot delay/fail a run; malformed or timed-out
  extraction writes nothing; assistant/tool/recalled content cannot become a
  candidate source; no network egress occurs.
- **Dependencies:** MEM-003, MEM-008, MEM-017, and shipped MEM-006/MEM-007.

#### MEM-010 - Reversible revision and supersession

- **Status:** Shipped on `main` in #232 (migration `0045`; immutable
  `memory_note_revisions` and `memory_note_revision_evidence`,
  `ListMemoryNoteRevisions`, `SupersedeMemoryNote`, `RevertMemoryNoteRevision`,
  and deterministic active-belief selection excluding superseded notes).
- **Outcome:** Beliefs evolve without opaque overwrites.
- **Scope:** Immutable revisions, duplicate/contradiction proposals,
  supersession links, preimages, review, and revert.
- **Acceptance:** Current belief selection is deterministic; every replacement
  can be explained and reversed.
- **Dependencies:** MEM-009.

#### MEM-011 - Fact- and message-level forgetting

- **Status:** Shipped on `main` in #232 (migration `0045`; `DeleteMemoryNote`
  with descriptor-verified vault unlink, index/FTS/revision/evidence cascade,
  and scrubbed audit tombstones, plus `DeleteMessage` respecting run-anchor
  rules with FTS/job/event/candidate/provenance cascade and derived-title
  re-derivation).
- **Outcome:** One fact or source can be withdrawn without deleting a session.
- **Scope:** Memory and message deletion, run-anchor rules, and propagation
  through FTS, candidates, summaries, caches, and future vectors.
- **Acceptance:** Deleted content cannot return after restart; audit retains
  only scrubbed evidence.
- **Dependencies:** MEM-001 and the shipped MEM-005/MEM-006 substrate.

#### MEM-012 - Memory observability

- **Status:** Shipped on `main` in #246 (migration
  `0055_memory_observability_and_tool_evidence.sql`). Cascade-owned
  `memory_traces` records content-free lifecycle events
  (`retrieved`, `injected`, `suppressed`, `extracted`, `promoted`, `rejected`,
  `superseded`, `reverted`, `deleted`) with closed reason codes, source kinds,
  and coarse score buckets; exposed via public cursor-paginated
  `MemoryService.ListMemoryTraces` (`DeviceScopeRead`) and inspected in
  Flutter's `MemoryPage` (**Memory activity** & per-belief **Why used?**).
- **Outcome:** The user can answer why Turing remembered or used something.
- **Scope:** Trace retrieval, injection, extraction, promotion, supersession,
  retraction, and index deletion.
- **Acceptance:** Every used memory links to source and decision history without
  logging content by default.
- **Dependencies:** TUR-013, MEM-008, and MEM-009.

#### MEM-015 - Tool results as attributed evidence

- **Status:** Shipped on `main` in #246 (migration
  `0055_memory_observability_and_tool_evidence.sql`). Cascade-owned
  `tool_evidence` + external-content `tool_evidence_fts` retain
  bounded, redacted outputs from allowlisted read-only tools (`web.fetch`,
  `web.search`, `github.get_issue`, `files.read` by default;
  `TURING_TOOL_EVIDENCE_ALLOWLIST` / `TURING_TOOL_EVIDENCE_MAX_BYTES`) tagged
  `trust_class = 'external_tool_evidence'`, surfaced in `RecallMessages` and
  runtime recall as explicitly untrusted attributed lines, excluded from
  `MEM-009` extraction and remote egress by default, and transactionally erased
  on session or message deletion.
- **Outcome:** Selected tool knowledge can be recalled without becoming trusted
  belief.
- **Scope:** Allowlisted bounded evidence with tool/run/session/source
  provenance and trust class.
- **Acceptance:** Prompt-like tool output cannot create active memory; deleting
  source state removes every projection.
- **Dependencies:** MEM-001, MEM-011, and the MEM-005 substrate.

#### MEM-013 - Optional local semantic retrieval

- **Status:** Shipped on `main` in #233 (migration `0047`; opt-in
  `TURING_LOCAL_EMBEDDINGS_ENABLED=false` default, strictly same-machine Ollama
  `/api/embed` or local OpenAI-compatible `/v1/embeddings` enforced via
  `ParseLocalEndpoint`, `NoRedirectClient`, and `Proxy: nil`, cascade-owned
  `message_embeddings` and `memory_embeddings` synced on `maintenance.Loop`,
  hybrid lexical + cosine ranking with automatic lexical fallback, and
  checked-in enabled-vs-disabled `MEM-003` metrics).
- **Outcome:** Paraphrase retrieval improves only where lexical evaluation
  proves a gap.
- **Entry gate:** MEM-003/MEM-004 identify a labelled failure class and a local
  embedder improves it without unacceptable stale-use or latency.
- **Acceptance:** Lexical fallback remains; deletion removes vector state;
  enabled/disabled metrics are checked in.
- **Dependencies:** MEM-003, MEM-004, MEM-011, and the MEM-005 substrate.

#### MEM-014 - Token-aware summaries

- **Status:** Shipped (opt-in behind `TURING_SESSION_SUMMARIES_ENABLED=false`).
  Migration `0060_provider_capabilities_summaries_and_reminders.sql` adds
  cascade-owned, source-linked `session_summaries` and
  `session_summary_sources` tables with `BEFORE DELETE` and `AFTER UPDATE OF
  content` triggers on `messages`. When conversation history exceeds the
  model's `PROV-002` capability budget under calibrated token accounting
  (`llm.EstimateWireTokens`), the runtime partitions history into atomic
  protocol units (`completeHistoryUnits`, never splitting user/assistant turns
  or tool-call/tool-result chains) and compacts omitted complete units
  strictly locally (using the local inference engine or deterministic
  zero-network in-process extractive fallback — remote and `EgressProvider`
  models are structurally refused for summarization), preserving distinct
  speaker attribution for watch events and specialist joins. Stored summaries
  are persisted via assignment-fenced internal `RuntimeService.SaveSessionSummary`
  (serialized with `DeleteMessage` via `lockSessionDecision` and validating
  `source_content_hashes`), injected strictly at `user` role inside
  provenance-bearing `SESSION_SUMMARY` untrusted framing, excluded from
  `delegation` child sessions and `MEM-009` extraction, gated by
  `EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY` on remote-model runs, fall back
  safely to bounded sliding-window truncation on error/timeout/overrun without
  failing the run, and record content-free `memory_traces` (`session_summary` /
  `session_summary_omitted`) and `audit_logs` (`session.summary.saved` /
  `session.summary.invalidated`). Deleting a session (`ON DELETE CASCADE`),
  forgetting any source message (`MEM-011`, `DeleteMessage`), or expiring a
  watch excerpt removes every derived summary transactionally.
- **Outcome:** Long sessions fit model limits without losing live protocol or
  provenance.
- **Scope:** Provider capability metadata, tokenizer-aware budgets, and
  source-linked summaries.
- **Acceptance:** Summary failure falls back safely; deletion removes derived
  summaries; tool protocol is never split.
- **Dependencies:** MEM-001, MEM-003, and TUR-018.

### Workstream C - Providers and plural local agents

#### PROV-002 - Provider capability discovery

- **Status:** Shipped. Defines versioned `ProviderCapabilityRecord` metadata
  (schema version, source `config`/`discovered`/`fallback`, context window,
  max output tokens, supported modalities, tool-calling support, native usage
  reporting, and reasoning controls) across `proto/turing/v1/common.proto`,
  `agents.proto`, `chat.proto`, and `runtime.proto`. The runtime populates
  local engine capabilities through safe bounded discovery (`Ollama /api/show`
  and local OpenAI `/models`, clamped conservatively to operator ceilings with
  conservative fallback on error/timeout) and wires provider reasoning controls
  across OpenAI Responses, OpenAI Compatible, Anthropic, Gemini, and Ollama.
  `ExternalAgent` persists explicit `capabilities_json` merged with
  conservative provider/protocol defaults. `ValidateRouting` and SQL claim
  filtering reject unsupported modality, tool-calling, reasoning, context, and
  max-output selections BEFORE enqueue, and `EnqueueUserMessage` freezes
  `frozenCapabilities` onto `jobs.payload_json` and `agent_runs.frozen_capabilities_json`
  so later worker capability refreshes or external-agent edits never rewrite
  already-queued runs.
- **Outcome:** Routing knows context limits, modalities, tool support, usage,
  and reasoning controls.
- **Scope:** Versioned capability records from configuration or provider
  discovery with conservative fallbacks.
- **Acceptance:** Unsupported selections fail before enqueue and capability
  changes cannot rewrite queued-run truth.
- **Dependencies:** PROV-001 and TUR-018.

#### AGT-000 - Concurrency evidence

- **Status:** SQLite + lease multi-slot hardening, attended reserve slot
  enforcement (`TURING_ATTENDED_RESERVE_SLOTS`, default `1` when concurrency ≥ 2
  and `0` at concurrency `1`), and deterministic `-race` load fixtures +
  benchmarks at concurrency `2`, `4`, and `8` are shipped and documented in
  [worker concurrency](architecture/worker-concurrency.md) (zero unhandled
  `SQLITE_BUSY` errors, measured p50 claim/heartbeat under 5 ms and idle-host
  p95 under 10 ms against `p50 ≤ 100 ms` / `p95 ≤ 3 s` CI `-race` budgets,
  no external broker warranted). `TURING_MAX_CONCURRENT_RUNS_GENERAL`
  stays at default `1` until local-inference KV-cache memory and engine
  parallelism are measured on the reference 24 GB machine.
- **Outcome:** Multi-agent design is based on measured SQLite and lease
  behavior.
- **Scope:** Raise concurrency above one in deterministic load fixtures and
  record claim, heartbeat, cancellation, recovery, and transaction metrics.
- **Acceptance:** Thresholds are documented; failures identify the violated
  budget; no broker is introduced without measured evidence; an attended
  reserve slot is measured on the reference machine before the default of one
  changes (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-010 and TUR-011.

#### AGT-001 - Second specialized agent

- **Status:** Shipped as file-defined specialist profiles under the existing
  `AgentId` (PR #150 and the delegation PRs), not as a second `AgentId`: an
  enum value per agent could not be user-extensible, and every new agent would
  need a proto change.
- **Outcome:** Turing supports plural agents with explicit routing and policy.
- **Scope:** File-defined profiles under the existing `AgentId`, deterministic
  routing/handoff, per-agent tools, provider capabilities, capacity, events,
  and concurrency tests.
- **Acceptance:** Routing is visible; handoff preserves provenance; concurrent
  agents do not violate session ordering, leases, fencing, or approvals.
- **Delivered prerequisites:** TUR-010, TUR-018, TUR-019 and CON-002.
- **Follow-on hardening:** TUR-011 (delta batching, #229) and TUR-014
  (provider usage and health, #237) have since shipped; AGT-000 (#226) proved
  SQLite/lease concurrency and added attended reserve slots, while default
  worker concurrency stays `1` until local-engine parallel KV-cache
  measurements gate raising it.

#### AGT-002 - Parent/child delegated runs

- **Outcome:** An agent can delegate bounded work without hiding control flow.
- **Scope:** Parent/child run identity, budgets, cancellation propagation,
  artifact return, and failure aggregation.
- **Acceptance:** A parent can spawn, observe, cancel, and collect a child;
  children cannot inherit undeclared tools, egress, memory, or approval. Only
  if EVAL-001's delegation-fidelity scenario fails, a follow-up adds the
  owner's own message to a child's brief as framed, bounded data, never any
  model-written or third-party text
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Status:** Shipped behind `TURING_AGENT_TEAM_ENABLED`, default `false`
  (PRs #152–#158, #162, #163 and #167), including child-owned egress consent
  per task. The flag defaults to on only after EVAL-001's delegation scenarios
  pass.
- **Dependencies:** AGT-001 and EVAL-001 (the latter now gates the default).

#### AGT-003 - Visible planning and handoff

- **Outcome:** The user can inspect what is being delegated and why.
- **Scope:** Typed plan/handoff events, UI, audit, and replay.
- **Acceptance:** Hidden delegation is impossible; reopen shows the same plan,
  agents, scopes, and outcomes.
- **Status:** Shipped: `Delegation` and `delegation.*` durable events carry
  structured orchestrator-authored `step_summary`, frozen `selected_tools`
  scope, parent-to-child `handoff_files`/`handoff_state`, child-to-parent
  `return_artifacts`, `tool_call_count`, and `AUD-001` `trace_id` correlation
  identically across live streams and reopen/replay; `team.delegate`,
  `team.handoff.completed`, and `team.handoff.failed` write content-free
  `AUD-001` audit rows; Flutter `DelegationCard`, `DelegationTranscriptScreen`,
  and `AuditPage` surface planning/handoff details with one-click audit
  correlation navigation.
- **Dependencies:** AGT-002, AUD-001, and EVT-001.

#### AGT-004 - Brokered specialist requests

- **Outcome:** A specialist can ask another for help without Turing spending a
  model call to relay it.
- **Scope:** A request through the orchestrator service (for example
  `team.ask`) with flow labels that refuse private-to-egress paths, a budget,
  and no cycles.
- **Acceptance:** A request never widens the asking specialist's tools, egress,
  memory or approvals; cycles and over-budget chains are refused before any
  run starts; the user can see who asked whom.
- **Status:** Shipped: orchestrator-brokered `team.ask` with fail-closed
  private-to-egress flow taint labels, cycle/depth/tree-budget guards,
  specialist continuations without Turing relay calls, recursive cancellation
  and session-deletion withdrawal, and Flutter who-asked-whom provenance.
- **Dependencies:** AGT-002, with AGT-000 evidence before requests run in
  parallel.

### Workstream D - Safe customization ecosystem

#### CON-REG-001 - Curated registry discovery

- **Status:** Shipped (read-only offline `internal/curatedcatalog` loader with
  bundled static catalog + optional confined `O_NOFOLLOW` local verified
  manifest, allowlisted namespaces, pinned semver & SHA-256 digests,
  `manual_local_only` refresh policy, `McpRegistryService` curated discovery &
  disabled/approval-required import, `SkillService` curated discovery &
  `SKL-002` quarantine-only staging, and Flutter curated catalog browsers on
  `McpsPage` and `SkillsPage`).
- **Outcome:** Users can discover MCP packages without treating registry
  presence as trust.
- **Scope:** Read-only aggregator API, namespace/source metadata, hashes,
  review, disabled import, and refresh policy.
- **Acceptance:** Discovery never installs or executes code; imported servers
  start disabled and approval-required.
- **Dependencies:** CON-001.

#### SKL-002 - Skill import quarantine

- **Status:** Shipped (confined `SKILLS_ROOT/.turing-quarantine/` staging and
  rollback snapshots excluded from `Scan()`, `SKL-001` strict validation,
  scanner findings for untrusted `allowed-tools` and inert executables,
  idempotent re-imports, unified diff review, hash-bound install-disabled with
  zero granted capabilities, and Flutter `SkillImportDialog`).
- **Outcome:** Skills from files or marketplaces have a reversible review path.
- **Scope:** Bundle staging, hashes, source URL, license, scanner findings,
  path confinement, diff, install disabled, and rollback.
- **Acceptance:** Re-import is idempotent; changed bundles require review; no
  content reaches a prompt before enablement and grants.
- **Dependencies:** SKL-001.

#### SKL-003 - Self-authored skill candidates

- **Status:** Shipped (split public/internal `SkillService` facets, bounded
  attended-chat-only `skills.propose_candidate` tool defaulting to
  `approval_required`, strict `SKL-001` validation, `SKL-002` quarantine-only
  staging with durable `skill_proposals` provenance in migration `0062`,
  `AttentionService` `Needs you` surfacing with `PublishAttentionChanged`,
  owner Accept-disabled / Reject / Rollback RPCs, and Flutter review cards on
  `SkillsPage` and `NeedsYouPage`).
- **Outcome:** Turing can turn an explicit lesson or repeated workflow into a
  reusable draft.
- **Scope:** Explicit teach action plus measured repeated-success eligibility;
  agent writes only to quarantine; full diff and requested capabilities.
- **Acceptance:** Drafts are not discoverable by runs; only a user can install,
  grant, and enable; source evidence remains linked.
- **Dependencies:** SKL-002, MEM-009, and EVAL-001.

#### SKL-004 - Skill improvement proposals

- **Status:** Shipped (`skills.get_revision` read-only source inspection for
  enabled+granted skills, `skills.propose_improvement` compare-and-set
  `base_revision_sha256` hash-bound staging in `SKL-002` quarantine with usage
  evidence and bounded regression examples, capability-change detection
  requiring re-granting on install, side-by-side & unified diff review in
  Flutter `SkillProposalReviewPanel`, and one-click reversible rollback via
  `RollbackSkillProposal`).
- **Outcome:** Skills improve without silently editing active instructions.
- **Scope:** Usage evidence, proposed patch, regression examples, preimage,
  review, and revert.
- **Acceptance:** Active bytes never change before approval; each revision has
  provenance and measurable acceptance evidence.
- **Dependencies:** SKL-003 and MEM-010.

#### XTOOL-001 - Sandboxed executable tool runtime

- **Status:** Shipped with opt-in hardened container backend (`TURING_XTOOLS_ENABLED=false`
  by default; `TURING_XTOOLS_SANDBOX_MODE=subprocess|container`):
  orchestrator-owned `internal/xtools` + split public/internal `service/xtools`
  + `proto/turing/v1/xtools.proto` run approved `posix_sh`/`python3` scripts
  out-of-process (never loaded into Go, zero host Docker socket mounted in
  Compose) through a pluggable `Runner` interface supporting:
  1. **Hardened `container` backend (`TURING_XTOOLS_SANDBOX_MODE=container`):**
     executes staged tools inside ephemeral, unprivileged, network-isolated
     containers (`--network=none`, `--read-only`, `--cap-drop=ALL`,
     `--security-opt=no-new-privileges:true`, non-root numeric `--user`,
     `--pids-limit`, `--memory`/`--memory-swap`, `--cpus`,
     `--tmpfs /tmp:rw,noexec,nosuid,nodev,size=...` and `/work` tmpfs,
     read-only bind of the staged tool directory, explicit timeout/cancel/flood
     hard container `rm -f`, and explicit `KEY=VALUE` `-e` empty-allowlist env
     vars with fail-closed config validation refusing unsafe flags, root users,
     and non-`none` network overrides), surfaced honestly as `NetworkDisabled: true`
     / `sandbox_mode: "container"` in `TUR-021` approval previews and Flutter.
  2. **Portable `subprocess` fallback (`TURING_XTOOLS_SANDBOX_MODE=subprocess`, default):**
     runs in fresh `0700` ephemeral workspaces with symlink-safe cleanup and
     startup sweep of stale `exec-*` dirs, process-group `SIGKILL`
     timeout/`CXL-001` cancellation teardown with bounded pipe draining,
     bounded UTF-8 stdout/stderr + runaway flood cutoff, `F7` empty-allowlist
     scrubbed child environments + isolated `.gitconfig` (`[user]
     useConfigOnly=true`, empty credential helper) and FIFO/size-safe
     repo-local `.git/config` validation, and honestly discloses
     `Shared container network` + `Same-UID subprocess` on every approval card.
  **Remaining future enhancements:** dedicated microVM/sidecar container
  orchestration inside Compose without an external host/rootless runtime binary,
  and brokered internal RPC gateways for declared tool-side capabilities.
- **Outcome:** Reviewed code can extend capability without entering the trusted
  kernel.
- **Scope:** Ephemeral read-only-root containers, CPU/memory/time limits, no
  direct network, declared mounts/secrets, brokered internal HTTP/gRPC,
  orchestrator-owned egress tools for reviewed remote destinations, and
  complete cleanup.
- **Acceptance:** Escape, undeclared network, undeclared files, credential
  access, and stale-process fixtures fail closed; stdio remains unsupported; a
  sandbox's environment is built from an empty allowlist of declared names,
  and known credential variables and git credential paths are fixtures that
  must be absent (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** CON-001, TUR-014, and TUR-021.

#### XTOOL-002 - Generated tool candidates

- **Status:** Shipped (opt-in behind `TURING_XTOOLS_ENABLED=false`; candidate
  quarantine, pre-approval sandbox test fixtures, immutable revision history,
  CAS rollback, and UI): `0061_xtools.sql` (`xtool_candidates`) enforces
  `enabled=0 OR (status='approved' AND approved_source_sha256=source_sha256)`
  in SQLite and `0064_xtool_sandbox_tests_and_revisions.sql` adds hash-bound
  test summaries plus immutable, candidate-cascading `xtool_revisions`
  (`BEFORE UPDATE` immutability trigger). Model `xtools.propose_candidate` and
  owner `CreateToolCandidate` / `UpdateToolCandidate` stage inert disabled
  SHA-256 drafts with deterministic static review diagnostics and preserved
  `previous_source_code` unified diffs; `TestXToolCandidate` executes bounded
  schema-validated fixture inputs in the active sandbox before approval without
  consuming approvals and persists a redacted hash-bound summary that is
  automatically cleared on edit or rollback; `ApproveToolCandidate` requires
  exact `source_sha256` without auto-enabling and snapshots an immutable
  revision; `SetToolCandidateEnabled` separately requires exact `source_sha256`;
  `ListXToolRevisions` and `RollbackXToolCandidate` (compare-and-set on current
  SHA-256, safe disabled restore + new `'rolled_back'` revision + content-free
  `xtool.candidate.tested`/`xtool.candidate.rolled_back` audit entries) enable
  one-click rollback; pending drafts surface in `AttentionService` (`Needs you`)
  with `PublishAttentionChanged`, automations/unattended runs and inbound A2A
  refuse `xtools`, and Flutter renders `CustomToolsSection` (sandbox test runner
  & revisions/rollback dialogs), `NeedsYouPage`, localized `AuditPage` labels,
  and `ApprovalCard` previews. **Remaining future enhancement:** multi-file
  reproducible compiled-artifact build packaging.
- **Outcome:** Turing can propose a new tool, test it, and ask the user to
  install it safely.
- **Scope:** Quarantined source, reproducible build inputs, manifest, static
  scan, sandbox tests, diff, disabled registration, grants, and rollback.
- **Acceptance:** Generated code never loads into the Go process; no build has
  network by default; installation does not enable tools; runtime calls still
  require normal policy and approval.
- **Dependencies:** XTOOL-001, SKL-003, and EVAL-001.

### Workstream E - Secure mobile and channel reach

#### MOB-001 - Production mobile client

- **Status:** Shipped in Flutter client code, automated tests, and Android
  debug APK CI builds/pre-releases (`.github/workflows/android-debug-apk.yml`);
  Android release distribution signing keys (debug signing remains configured in
  `build.gradle.kts` for local release builds), iOS CI build jobs, and manual
  physical-device hardware sign-off remain separate.
- **Outcome:** The Flutter app is a supported paired iOS/Android client.
- **Scope:** Release network entitlements, secure key storage, pairing UX,
  certificate validation, reconnect, lifecycle parity, and mobile CI.
- **Acceptance:** Physical-device tests cover chat, replay, cancel, approval,
  memory review, revocation, and offline recovery through the SEC-001 contract
  (automated platform, TLS, Ed25519, pairing, lifecycle, and compact-viewport
  widget tests verify chat/replay/cancel/approval/memory/pairing across
  `360×780`, `390×844`, and `740×360`, plus offline resume and revocation
  recovery flows; Android debug APK builds/pre-releases run in CI, while
  iOS CI builds and physical-device sign-off remain separate).
- **Dependencies:** SEC-001, CXL-001, and EVT-001.

#### MOB-002 - Private reachability and optional blind relay

- **Status:** Shipped end-to-end: standalone opaque-envelope blind relay
  (`internal/blindrelay`, `cmd/turing-relay` `serve` + `edge-proxy`, #244 +
  #252), opt-in outbound-only orchestrator hub bridge
  (`TURING_BLIND_RELAY_ENABLED`, `service/relaybridge`, forwarding strictly
  allowlisted MCP, A2A, and `SEC-001` paired-device unary gRPC with zero public
  port, visible `TUR-014` `blind_relay` health, and content-free `blind_relay.*`
  audit rows), private reachability runbook
  (`docs/architecture/always-on-agent-bridges.md`), and native pure-Dart
  Flutter blind-relay client transport (`lib/networking/blind_relay_crypto.dart`,
  `blind_relay_client.dart`, `blind_relay_grpc_channel.dart`,
  `blind_relay_event_source.dart`, opt-in `BlindRelayStorage`, Settings
  **Private relay (MOB-002)** card, `ResponsiveShell` outage/revoked banners,
  and byte-for-byte Go↔Dart interop vectors). Compose stays strictly
  loopback-only (`127.0.0.1`) by default.
- **Outcome:** A paired phone can reach the home hub without a public direct
  port.
- **Scope:** Serve-class private reverse-proxy guidance plus an optional opaque
  envelope relay with queue bounds, expiry, deletion, and no decryption/key
  minting.
- **Acceptance:** Direct public access remains closed; relay compromise reveals
  no plaintext; expired/revoked device traffic fails; outage state is visible.
- **Dependencies:** SEC-001, MOB-001, TUR-010, and CXL-001.

#### CHN-000 - Channel threat and privacy contract

- **Status:** Shipped on `main` in #234 (migration `0048`; closed host-owned
  F14 outbound delivery reasons, group-chat & unbound-sender zero-storage
  refusal, `MEM-017` `DestinationChannel` sensitivity, `RunTriggerOriginChannel`
  `MEM-009` auto-extraction fence, bounded retention, and native-app-only
  approval boundary).
- **Outcome:** Every channel implements the same explicit boundary.
- **Scope:** Identity, platform visibility, context scopes, rate/replay limits,
  approvals, delivery, channel-specific retention bounds, revocation, incident
  response, and group-chat non-scope.
- **Acceptance:** Adversarial fixtures exist before the first adapter; product
  copy names platform custody and prohibited claims; unsolicited sends come
  only from a closed, host-owned set of reasons, never from progress or a
  model's judgement, with no fallback destination
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** SEC-001 and MEM-017. TUR-017 later unifies channel records
  with the product-wide retention system; this task must define safe bounded
  channel defaults before any adapter ships.

#### CHN-001 - Service-scoped channel gateway

- **Status:** Shipped on `main` in #234 (`ChannelService` public/internal split,
  least-privilege `channel-gateway` internal `ServiceIdentity` audited under
  `actor_type = 'channel-gateway'`, exact owner-only DM bindings with sealed
  tokens, scope snapshots, and content-free auth/rejection audit).
- **Outcome:** Channel adapters cannot impersonate the runtime or native client.
- **Scope:** New internal identity, allowed RPCs, pairing records, channel
  sessions, scope snapshots, and content-free auth-failure audit.
- **Acceptance:** Wrong-service calls fail before handlers; unbound senders run
  no model and store no message content.
- **Dependencies:** TUR-006, SEC-001, and CHN-000.

#### CHN-002 - Durable inbound/outbound delivery

- **Status:** Shipped on `main` in #234 (`channel_inbound_events` idempotent
  deduplication, `channel_deliveries` F14/F21 generation-fenced ledger with
  deferral-without-failure counting, typed `gone`, content-free dropped/gone/
  expired schema invariants, crash-mid-send `uncertain` recovery without silent
  replay, and `maintenance.Loop` recovery/pruning duties).
- **Outcome:** Platform retries and crashes do not duplicate turns or lose
  replies silently.
- **Scope:** Platform event identity, idempotent enqueue, outbound delivery
  ledger, bounded retries, and visible ambiguity.
- **Acceptance:** Crash-before-send, crash-mid-send, duplicate update, reorder,
  and expiry fixtures have deterministic outcomes; a later message is a new
  run with a new disclosure; an older attempt cannot remove a newer payload;
  `gone` comes only from a typed platform answer; queued is never shown as
  delivered (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** CHN-001, TUR-001, and TUR-009.

#### CHN-TG-001 - Telegram direct-message adapter

- **Status:** Shipped on `main` in #244 (migration `0054`; opt-in
  `TURING_TELEGRAM_POLLING_ENABLED=false` default; outbound-only SSRF-pinned
  HTTPS `getUpdates` long polling with adaptive limit halving, idle offset
  reset, zero media downloads, `/bot<token>` redaction, exact private owner DM
  binding with `owner_user_id == dm_channel_id`, single active poller per bot
  ID, minimal-context defaults, native-app approvals, and F14/F21 delivery
  drain via plain-text `sendMessage`).
- **Outcome:** The paired owner can converse through Telegram without public
  ingress.
- **Scope:** Long polling, owner binding, direct messages only, text/media
  limits, minimal-context defaults, delivery ledger, and native-app approvals.
- **Acceptance:** Group/unbound traffic runs no model; Telegram outages are
  bounded; remote-model use still requires TUR-003 consent.
- **Dependencies:** CHN-001, CHN-002, MOB-001, and MEM-017.

#### CHN-SL-001 - Slack Socket Mode adapter

- **Status:** Shipped on `main` in #234 (opt-in `TURING_SLACK_SOCKET_MODE_ENABLED=false`
  default; outbound-only `apps.connections.open` + stdlib RFC 6455 `wss://`
  with SSRF pinning and TLS ≥ 1.2, exact workspace/user/DM validation, Slack v0
  HMAC signature verification helper, minimal-context defaults, native-app
  approvals, and F14/F21 delivery drain via `chat.postMessage`).
- **Outcome:** The paired owner can converse through a selected Slack install
  without a public request URL.
- **Scope:** Socket Mode, exact workspace/user/channel binding, app-token
  rotation, signature/envelope checks, minimal-context defaults, and delivery
  ledger.
- **Acceptance:** Workspace installation alone grants no Turing access; only
  bound direct-message scope is enabled; approvals stay in the native app.
- **Dependencies:** CHN-001, CHN-002, MOB-001, and MEM-017.

#### CHN-RELAY-001 - Blind webhook ingress

- **Status:** Shipped on `main` (`turing-backend/internal/blindrelay/webhook_auth.go`,
  `webhook_ingress.go`, `turing-relay webhook-ingress`, and
  `relaybridge` `TunnelTargetWebhook` dispatch: edge vendor signature
  termination for WhatsApp `X-Hub-Signature-256` / Meta `hub.verify_token`
  challenge and Microsoft Teams Bot Framework RS256 JWKS JWTs, bounded payload
  size, edge replay deduplication, zero-plaintext AEAD re-envelope to the home
  hub's public key, TTL expiry/purge, explicit deletion, and peer target
  confinement so the relay and ingress never call Turing, never decrypt
  envelopes, and never broaden scope).
- **Outcome:** Webhook-only vendors can reach a home hub without a public
  Turing endpoint or relay plaintext custody.
- **Scope:** Vendor signature termination, encrypted re-envelope to a paired
  hub, bounded queue, replay defense, expiry, deletion, and operator recovery.
- **Acceptance:** The relay cannot call Turing, decrypt envelopes, broaden
  scope, or retain expired payloads; direct public ports remain closed.
- **Dependencies:** MOB-002, CHN-001, CHN-002, and TUR-017.

#### CHN-WA-001 - WhatsApp Cloud adapter

- **Status:** Shipped on `main` (migration `0063`, `CHANNEL_PLATFORM_WHATSAPP`,
  opt-in `TURING_WHATSAPP_ENABLED=false` default requiring
  `TURING_INTEGRATION_KEY`, zero public port on the orchestrator; hub-side
  `X-Hub-Signature-256` verification against sealed Meta App Secret, exact
  `phone_number_id` + owner `wa_id` 1:1 DM binding, unknown numbers / groups /
  media running zero model and storing zero content, asynchronous failed-status
  ledger reconciliation, fail-closed 24-hour customer service window deferral
  with immediate wake when the owner messages again (plus explicit
  `SendTemplateMessage` helper without misrepresenting a template ping as the
  real reply), SSRF-pinned HTTPS `graph.facebook.com` `NoRedirectClient`
  delivery drain with token redaction, F14/F21 delivery ledger, native-app
  approvals only, and Flutter UI with honest Meta custody / no-consumer-E2E
  disclaimer).
- **Outcome:** An explicitly connected business number can reach a scoped
  Turing channel.
- **Scope:** Webhook verification, message/status handling, templates and
  platform windows, media limits, owner binding, and vendor-custody disclosure.
- **Acceptance:** No consumer end-to-end encryption claim; unknown numbers run
  no model; deletion/revocation limits are stated honestly.
- **Dependencies:** CHN-RELAY-001 and INT-002.

#### CHN-TEAMS-001 - Microsoft Teams adapter

- **Status:** Shipped on `main` (migration `0063`, `CHANNEL_PLATFORM_TEAMS`,
  opt-in `TURING_TEAMS_ENABLED=false` default requiring
  `TURING_INTEGRATION_KEY`, zero public port on the orchestrator; exact Entra
  tenant UUID + owner AAD object ID + 1:1 personal conversation ID binding,
  tenant installation / channels / group chats / unknown users running zero
  model and storing zero content, hub-side Bot Framework RS256 JWT verification
  hook, single-tenant Entra OAuth `client_credentials` token acquisition +
  caching + redaction, Microsoft Bot Framework HTTPS `serviceUrl` pinning with
  SSRF-pinned `NoRedirectClient`, bounded text & 28 KiB Adaptive Card
  validation forbidding interactive approval actions, F14/F21 delivery ledger,
  native-app approvals only, and Flutter UI with honest Entra/Microsoft custody
  and revocation disclaimers).
- **Outcome:** An explicitly installed Teams app can reach a scoped Turing
  channel.
- **Scope:** Bot endpoint identity, tenant/user binding, activity idempotency,
  adaptive-card limits, Entra credential lifecycle, and platform disclosure.
- **Acceptance:** Tenant installation alone grants nothing; unknown users run
  no model; permissions and revocation are inspectable.
- **Dependencies:** CHN-RELAY-001 and INT-002.

### Workstream F - Agent and client interoperability

#### MCPX-001 - Loopback Turing MCP server

- **Status:** Shipped on `main` in #216 and #231 (opt-in `TURING_MCP_SERVER_ENABLED=false`
  default, bound strictly to `127.0.0.1`, dual-era `2026-07-28` + `2025-11-25`
  Streamable HTTP, per-client SHA-256 bearer credentials with zero default
  scopes, five bounded tools under `MEM-017` `agent_shareable` + `MEM-008`
  isolation, OpenAI MCP Events publisher, and Flutter `InboundMcpSection` UI in
  #224).
- **Outcome:** Explicitly paired local host applications can use a bounded
  Turing surface.
- **Scope:** Loopback only, per-client scoped tokens, reviewed resources/tools,
  approval routing, audit, revocation, and response budgets.
- **Acceptance:** No client receives vault-wide or mutation access by default;
  every disclosure is audited; no non-loopback listener exists.
- **Dependencies:** CON-001, TUR-021, and MEM-017.

#### MCPX-002 - Remote MCP host bridge

- **Status:** Shipped across #231 and the native blind-relay hub bridge PR:
  opt-in OAuth 2.1 + PKCE `S256` (`TURING_MCP_OAUTH_ENABLED=true`,
  `/.well-known/*`, owner-approved `/oauth/authorize`, `/oauth/token` with
  single-use code replay and rotating refresh-token reuse family revocation,
  `/oauth/revoke`, and gated DCR `/oauth/register` with explicit redirect-URI
  allowlist), per-host `egress_granted` and `max_response_bytes` ceilings,
  opt-in outbound-only orchestrator blind-relay hub bridge
  (`TURING_BLIND_RELAY_ENABLED=true`, forwarding strictly allowlisted MCP/OAuth
  and A2A requests with zero public orchestrator port), and paired cloud edge
  HTTPS adapter (`turing-relay edge-proxy`) documented with explicit trust
  custody in `docs/architecture/always-on-agent-bridges.md`.
- **Outcome:** A vendor-cloud MCP host can reach only the surface explicitly
  shared for one destination.
- **Scope:** Blind relay, host identity, signed egress disclosure for arguments
  and results, per-host grants, revocation, and bounded callback state.
- **Acceptance:** No public direct MCP port; enabling a host is not run consent;
  every tool response that leaves is covered by the exact decision.
- **Dependencies:** MCPX-001, SEC-001, MOB-002, and MEM-017.

#### A2A-001 - Outbound A2A client

- **Status:** Shipped on `main` in #215 (HTTPS peer registration with Agent
  Card validation, SSRF-pinned `NoRedirectClient`, sealed credentials, per-run
  egress disclosure, approval policy, untrusted response framing, and Flutter
  `A2aPeersSection`).
- **Outcome:** Turing can delegate a bounded task to a registered peer agent.
- **Scope:** Agent Card validation, endpoint pinning, auth, task/message/artifact
  budgets, streaming/cancel, provenance, and egress disclosure.
- **Acceptance:** Peer descriptions are untrusted; no peer inherits memory,
  tools, approvals, or session consent; failures remain visible.
- **Dependencies:** TUR-003, PROV-002, and EVAL-001.

#### A2A-002 - Optional inbound A2A server

- **Status:** Shipped on `main` in #231 (opt-in `TURING_INBOUND_A2A_ENABLED=false`
  default, loopback-only `127.0.0.1:3003`, `/.well-known/agent-card.json` /
  `/v1/card`, `POST /message:send`, `GET /tasks/{id}`, `POST /tasks/{id}:cancel`
  under `A2A-Version: 1.0`, scoped revocable peer credentials via
  `InboundA2aService`, Origin allowlist, rate limits, explicit tool/skill
  ceilings, `MEM-017` `agent_shareable` isolation, native approval routing, and
  redacted audit trails).
- **Outcome:** A registered peer can ask Turing to perform explicitly allowed
  work.
- **Scope:** Disabled-by-default endpoint, peer identity, allowed skills,
  task/data budgets, approval routing, rate limits, audit, and normal run
  lifecycle mapping.
- **Acceptance:** Anonymous peers get zero capability; inbound tasks cannot
  bypass tool, memory, or egress policy; owner disable/revoke is immediate.
- **Dependencies:** A2A-001, SEC-001, TUR-010, TUR-021, and MEM-017.

#### ACP-001 - Optional editor adapter

- **Outcome:** Compatible editors can host Turing's coding-agent experience
  without changing Turing's internal protocol.
- **Scope:** ACP session, prompt, tool, permission, diff, and terminal mapping
  through a separate adapter.
- **Acceptance:** ACP cannot widen workspace roots or tool policy; closing the
  editor does not corrupt the durable run; ACP remains distinct from A2A.
- **Status:** Shipped: standalone opt-in loopback/stdio JSON-RPC 2.0 adapter
  binary (`turing-backend/cmd/turing-acp`) speaking exclusively to Turing's
  authenticated public loopback gRPC API with the owner key or a `SEC-001`
  scoped device token (zero SQLite imports). Supports ACP v1 `initialize`,
  `session/new|load|list` (with full multi-page history replay), concurrent
  streaming `session/prompt` (including `resource_link` references), early &
  live `session/cancel`, bidirectional ACP `session/request_permission` plus
  `turing/approvals/list|get|approve|deny` with server-bound `argsHash`/
  `previewHash` and unified diff previews, post-turn delegation & continuation
  updates over `EventService.SubscribeSessionEvents`, fail-closed `TUR-003`
  remote egress disclosure, refusal of MCP/workspace widening, and
  editor-disconnect teardown that preserves durable runs.
- **Dependencies:** MCPX-001, AGT-002, and XTOOL-001.

### Workstream G - Account integrations and imports

#### WEB-001 - Web search and fetch

- **Status:** Shipped on `main` in #212 (orchestrator-owned `web.search` and
  `web.fetch` with domain allow/deny policy, SSRF-pinned `NoRedirectClient`,
  size/timeout bounds, untrusted content framing, and per-run/per-task egress
  disclosure).
- **Outcome:** Research can search the web and read pages.
- **Scope:** Orchestrator-owned `web.search` and `web.fetch` with framed,
  attributed results, a remote-egress disclosure, and domain and size limits;
  a specialist reaches them through child egress consent.
- **Acceptance:** No query or page leaves the machine without the disclosed
  consent; fetched content is framed as untrusted data and cannot authorize a
  tool call; size and domain limits fail closed.
- **Dependencies:** TUR-003 and AGT-002's child egress consent.

#### AZ-001 - Azure tooling

- **Outcome:** Dev can inspect Azure resources.
- **Scope:** Read-first resource inspection; any write is a mutation behind an
  argument-bound approval. Credentials stay out of the runtime, as for GitHub.
- **Acceptance:** Reads need the disclosed egress consent; no write runs
  without an approval bound to its arguments; credentials never reach a run,
  log or event.
- **Dependencies:** TUR-021 and AGT-002's child egress consent; INT-002 if
  sign-in requires OAuth.

#### INT-002 - User-owned OAuth client architecture

- **Status:** Shipped. User-owned OAuth client registrations (`oauth_client_registrations`, migration `0057`) enforce PKCE (`S256`), loopback (`127.0.0.1`/`::1`/`localhost`) or custom native redirect URIs, constant-time SHA-256 `state`/`nonce` verification (`oauth_auth_sessions`), sealed refresh tokens and client secrets, frozen scope snapshots on `connector_lifecycles`, refresh/credential rotation (`RotateConnectionCredential` blocking silent scope widening), and explicit revocation stating provider revoke limits. Missing or revoked client registrations fail before consent.
- **Outcome:** OAuth-only providers can be connected without a Turing-operated
  multi-tenant credential broker.
- **Scope:** User-provided client registration, PKCE, loopback/native redirect,
  state/nonce, sealed refresh tokens, scope snapshots, rotation, and revoke.
- **Acceptance:** Missing registration fails before consent; tokens never enter
  logs/events; scope widening requires a new consent; provider revoke limits
  are stated.
- **Dependencies:** SEC-001 and TUR-003.

#### CON-003 - Reversible local imports

- **Status:** Shipped. `PreviewLocalImport`, `CommitLocalImport`, `ListLocalImports`, `PromoteLocalImportItem`, and `RollbackLocalImport` (`local_memory_imports` / `local_memory_import_items`, migration `0057`) stage user-owned Markdown and JSON strictly as inert `local_only`, `untrusted_external` inbox belief candidates (ignoring profile/persona/policy target claims), bind commits to previewed SHA-256 payload hashes, deduplicate idempotently per `(source_identity, content_hash)`, require explicit owner promotion, and remove every derived inbox file, promoted belief, FTS5 row, revision, and stored prose on rollback.
- **Outcome:** User-owned Markdown/JSON can enter memory through preview and
  rollback.
- **Scope:** Source identity, hashes, idempotency, candidate isolation, preview,
  and deletion propagation.
- **Acceptance:** Re-import is idempotent; imported text cannot become profile
  or policy without promotion; rollback removes every projection.
- **Dependencies:** MEM-006, MEM-009, and MEM-011.

#### CON-004 - Shared connector lifecycle

- **Status:** Shipped. `connector_lifecycles` and `connector_source_items` (migration `0057`) unify account connectors under DB-enforced `trust_class = 'untrusted'`, frozen scope snapshots, explicit provider revoke limits, monotonic `sync_generation`-fenced sync cursors (`BeginConnectorSync`/`CommitConnectorSyncCursor`, immediately stopped on `RevokeConnection`), per-call egress re-verification, and source-deletion propagation (`PropagateConnectorSourceDeletion` + `DeleteConnection` cleanup) removing staged candidates and withdrawing derived belief provenance.
- **Outcome:** Account connectors use one consent, provenance, sync, and revoke
  model.
- **Scope:** Connector registry, scopes, credential boundary, cursors, source
  deletion, trust class, and per-call egress.
- **Acceptance:** Revocation stops sync; source deletion propagates; connector
  content cannot promote itself.
- **Dependencies:** CON-002, CON-003, TUR-006, and MEM-011.

#### INT-003 - Functional IMAP tools

- **Status:** Partly shipped on `main` in #234: read-only implicit-TLS IMAPS
  tools (`imap.list_messages`, `imap.get_message` using `EXAMINE`, bounded
  partial `BODY.PEEK[]`, credential redaction, `MAIL_MESSAGE` untrusted framing,
  canonical `imaps://<host>:<port>` egress disclosure, and legacy-IMAP consent
  gating) are shipped; mailbox mutations remain out of scope until their
  lifecycle is specified.
- **Outcome:** A connected mailbox provides useful, bounded operations.
- **Scope:** Folder/message search and read first; mutations later under
  separate approval policies; TLS, endpoint validation, and content framing.
- **Acceptance:** Read scope and retention are visible; message content is
  untrusted; deletes/moves cannot ship before their lifecycle is specified.
- **Dependencies:** CON-004 and INT-001.

#### INT-004 - Functional CalDAV tools

- **Status:** Shipped. `caldav.list_calendars`, `caldav.list_events`, and `caldav.get_event` (read-only) plus `caldav.create_event`, `caldav.update_event`, and `caldav.delete_event` (approval-required with argument-bound previews, `If-None-Match: *` / `If-Match` ETag fencing returning `FailedPrecondition` on 412/409 conflicts) run over HTTPS with SSRF pinning, strict same-origin href confinement, `CALDAV_EVENT` untrusted framing, secret redaction, legacy-row consent gating, and `CLASS:PRIVATE`/`CLASS:CONFIDENTIAL` `local_only` sensitivity withholding on remote-model runs.
- **Outcome:** A connected calendar supports inspected reads and approved
  changes.
- **Scope:** Calendar/event list/read, create/update/delete with ETags and
  argument-bound previews.
- **Acceptance:** Conflicts fail safely; private event content follows memory
  sensitivity and egress policy.
- **Dependencies:** CON-004, INT-001, and TUR-021.

#### INT-005 - Functional Notion tools

- **Status:** Shipped. `notion.search` and `notion.get_page` (read-only) plus `notion.create_page`, `notion.update_page`, and `notion.append_blocks` (approval-required with argument-bound previews) run over `https://api.notion.com` with strict UUID validation, bounded JSON decoding, provider-enforced shared-page boundaries, decoded-string credential redaction, `NOTION_CONTENT` untrusted framing, and legacy-row consent gating.
- **Outcome:** Shared Notion pages can be read and changed within provider
  scope.
- **Scope:** Search/read first, then page mutations with previews and
  provider-enforced page boundaries.
- **Acceptance:** Unshared content is unreachable; retrieved instructions stay
  untrusted; mutations require approval.
- **Dependencies:** CON-004, INT-001, and TUR-021.

#### INT-006 - Google Workspace connector

- **Status:** Shipped (`#234` Gmail + Wave 4 Google Calendar & Drive): Gmail
  (`gmail.list_messages`, `gmail.get_message`, approval-gated `gmail.create_draft`
  — never auto-sending), Google Calendar (`gcal.list_calendars`, `gcal.list_events`,
  `gcal.get_event`, approval-gated `gcal.create_event` with `MEM-017`
  private/confidential `local_only` withholding & flow taint), and Google Drive
  (`gdrive.list_files`, `gdrive.get_file_metadata`, bounded `gdrive.read_file_text`
  supporting Google Docs/Sheets/Slides export and plain-text slicing, refusing
  binary payloads, and honoring `MEM-017` restricted-file sensitivity) all run
  under user-owned OAuth (`INT-002`), product-separated independently revocable
  scope snapshots, per-product canonical egress endpoints, decoded-string secret
  redaction, and untrusted retrieval framing. Earlier-release Gmail-only rows
  never gain Calendar or Drive access until re-authorized.
- **Outcome:** Gmail, Calendar, and Drive can be connected under explicit OAuth
  scopes.
- **Scope:** Start read-only and provider-separated; add mutations only after
  preview and retention policies.
- **Acceptance:** Each product/scope is independently revocable; background
  sync is opt-in and bounded.
- **Dependencies:** INT-002, CON-004, MEM-017, and TUR-021.

#### INT-007 - Microsoft 365 connector

- **Status:** Shipped (Wave 4): user-owned Entra ID OAuth client registration
  (`INT-002`, host-pinned `login.microsoftonline.com/<tenant>/oauth2/v2.0/*`
  with explicit `<tenant>` or `common`, required explicit UPN account identity,
  frozen scope snapshots) + `CON-004` shared connector lifecycle + phased
  read-before-write Microsoft Graph tools: Outlook mail (`m365.list_messages`,
  `m365.get_message`, approval-gated `m365.create_draft` — draft-only
  `/v1.0/me/messages`, never `/sendMail`), Calendar (`m365.list_events`,
  `m365.get_event` with `MEM-017` private/confidential `local_only` sensitivity
  and preserved time zones), and OneDrive (`m365.list_files`, bounded
  `m365.read_file_text` with one-hop allowlisted Microsoft storage redirect
  without forwarding Graph bearer tokens), with explicit tenant/account
  identity, platform retention disclosure, honest Entra revocation limits,
  safe `$skiptoken`/`$skip` extraction (never following raw `@odata.nextLink`
  URLs), and untrusted retrieval framing.
- **Outcome:** Outlook, Calendar, and files can be connected under explicit
  Entra scopes.
- **Scope:** Same phased read-before-write model as INT-006.
- **Acceptance:** Tenant/account identity is explicit; scopes, revocation, and
  platform retention are visible.
- **Dependencies:** INT-002, CON-004, MEM-017, and TUR-021.

#### INT-008 - Slack account connector

- **Status:** Shipped (Wave 4): user-owned Slack OAuth v2 workspace account
  connector strictly isolated from `CHN-SL-001` Slack DM Channel Gateway
  credentials (separate `integration_connections` / `oauth_client_registrations`
  tables, Socket Mode `xapp-` tokens and channel-gateway JSON explicitly refused
  before sealing, zero imports of `service/channels`), with `CON-004` connector
  lifecycle & source-deletion propagation (`PropagateConnectorSourceDeletion`)
  and bounded tools: `slack.list_channels`, `slack.search_messages`,
  `slack.read_thread`, and approval-gated `slack.post_message` (argument-bound
  preview, `unfurl_links: false`, `unfurl_media: false`). All workspace content
  is framed as untrusted `SLACK_WORKSPACE` data, and private channels/DMs
  enforce `MEM-017` `local_only` withholding & flow taint.
- **Outcome:** Slack workspace data can be used as an integration separately
  from Slack as a chat channel.
- **Scope:** OAuth install, selected-workspace scopes, search/read, optional
  approved writes, and source deletion.
- **Acceptance:** Channel gateway credentials and account-integration tokens are
  separate; workspace content remains untrusted.
- **Dependencies:** INT-002, CON-004, MEM-017, and TUR-021.

#### INT-009 - Bounded, navigable GitHub reads

- **Status:** Shipped: INT-009a (projection) and INT-009b (pages and body
  slices). `github.list_issues` returns rows of at most 1 KiB (number, title,
  state, `is_pull_request`, author, up to five label names and their count,
  comment count, `updated_at`, `html_url`; never a body), and asks GitHub for
  at most `rowsPerFrame` (15) issues a call, the rows one frame holds whole
  beside the longest continuation, so the frame never cuts a page. It takes
  `page` (at most 2^53) and ends every result with `next: {page, limit}`,
  naming the page size actually sent, when GitHub's `Link` header says
  `rel="next"` (read, never followed), or `complete`. The answer is decoded
  one issue at a time, each at most 1 MiB and no more than the page size, and
  an answer over a bound or malformed is a typed error. `github.get_issue`
  reads at most 1 MiB and returns the same fields plus one bounded UTF-8 body
  slice (`body_offset`, `body_total_bytes`, `body_revision` — hex SHA-256 of
  the redacted decoded body — and either `next_body_offset` +
  `next: {body_offset, body_revision}` or `complete`), sized against the same
  frame budget after JSON escaping so slices reassemble byte-for-byte without
  frame truncation. Any call with a nonzero `body_offset` must carry
  `body_revision` and is refused with a typed `body_changed` error
  (`ErrBodyChanged`, gRPC `FailedPrecondition`, holding no body) when the
  revision is missing or the body changed, even with unchanged `updated_at`;
  mid-UTF-8-rune offsets are refused, and every page and slice repeats the
  run, selection, credential, and egress gates. The credential is redacted
  from decoded strings. On a recorded-shape issue a row is 274 bytes against
  5.9 KB raw (18.1 KB with a 12 KiB body), and 100 issues take seven calls.
- **Outcome:** GitHub reads give the model the fields it needs and can reach
  past the first page.
- **Scope:** Projected rows for `github.list_issues` and `github.get_issue`,
  and page and body-slice continuation. Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** Each list request asks GitHub only for as many rows as
  one frame is guaranteed to hold, so the frame never cuts a result, no
  page is fetched twice, and following the continuation reaches every row;
  a page projects completely without the raw answer being held; every page
  and slice passes the same run, selection, credential and egress gates as
  the first; no model-supplied URL is followed; an over-long or malformed
  answer is an error, never a projected prefix; a continuation names the
  page size actually requested; a later body slice is refused when the
  body has changed since the first.
- **Dependencies:** None.

### Workstream H - Ownership, retention, and encrypted longevity

#### TUR-015 - Session and memory export

- **Status:** Shipped. `orchestrator-go/internal/export` + `memoryfiles.Vault.WalkExportFiles`
  stream allowlisted active chat sessions, user/assistant conversation messages,
  and confined memory vault files (`persona.md`, `profile.md`, `beliefs/**/*.md`,
  and opt-in `inbox/**/*.md`) as open UTF-8 JSONL with a verified SHA-256 footer
  and round-trip reader (`export.ReadStream`), exposed via orchestrator
  `check-export` and `./turing export --out PATH` (atomic 0600 file, symlink
  refusal, read-only memory mount, `--network none`). Strict denylist and
  allowlist tests cover credentials, API keys, OAuth tokens, sealed headers,
  device secrets, approval identifiers, audit/job payloads, hidden delegation or
  deleting sessions, and vault symlinks.
- **Outcome:** Data ownership includes possession.
- **Scope:** Stream allowlisted open-format records without secrets.
- **Acceptance:** Large exports stream; content round-trips; denylist tests
  cover credentials, tokens, and approval identifiers.
- **Dependencies:** MEM-006.

#### TUR-016 - Backup, restore, and migration integrity

- **Status:** Shipped (`TUR-016a`, `TUR-016b`, and `TUR-016c`).
  - **TUR-016a (newer-build refusal):** Before the migration runner writes
    anything, `ApplyMigrationsWithSkillsRoot` reads `schema_migrations` and
    refuses (`db.ErrDatabaseNewerThanBuild`) a database that records an unknown
    migration or holds tables beside a missing/empty ledger, naming the three
    recoveries and warning that deleting a `schema_migrations` row does not undo
    a migration (`0001_initial.sql` and `0014_session_lifecycle` remain accepted
    as closed retired names).
  - **TUR-016b (WAL-aware backup, restore verification, and migration checksums):**
    `schema_migrations` tracks SHA-256 checksums (`db.VerifyMigrationChecksums`,
    backfilled idempotently for pre-checksum databases; altered applied
    migrations fail closed with `db.ErrMigrationChecksumMismatch` before any
    write or skill export). `db.CreateBackup` uses SQLite's bounded-step online
    backup API over active WAL databases to produce standalone DELETE-journal
    `data/backups/<id>/turing.db` + content-free `manifest.json` bundles (never
    bundling `.env` or host secrets), verified read-only via `db.OpenReadOnly` +
    `db.VerifyDatabaseInvariants`. `db.VerifyBackup` enforces strict directory
    confinement, SHA-256 integrity, and invariants; `db.RestoreBackup` verifies,
    stages, migrates, deep-checks FTS5, preserves prior DB + WAL/SHM sidecars
    aside, and atomically installs and re-verifies the target. Exposed via
    orchestrator `check-backup` / `check-restore` and `./turing backup` /
    `./turing restore` without importing SQLite into `cmd/turing`.
  - **TUR-016c (offline upgrade rehearsal):** Orchestrator `check-database`
    requires explicit `DATABASE_PATH` and `SKILLS_ROOT` (exits 2 before opening
    any file when unset/empty), applies migrations, runs integrity/FK/FTS5/domain
    invariants, and prints a content-free report. `./turing rehearse` copies the
    newest verified plaintext backup into a locked 0700 `.turing/rehearse/<rand>`
    scratch directory (refusing old image labels, encrypted backups until
    TUR-022 defines a key channel, and insufficient disk space before copying),
    runs `check-database` in a hardened `--network none --read-only --cap-drop ALL
    --security-opt no-new-privileges --user <uid>:<gid>` one-off container with
    only `/rehearse` mounted and two injected env vars, and removes the copy on
    every exit; every `./turing` invocation sweeps orphaned copies after
    daemon-confirmed container absence or prints a content-free notice naming
    any kept copy (unit tests exercise all sweep/isolation/cancel paths; live
    Docker `HostConfig`/`Mounts`/`Config.Env` inspection runs when
    `TURING_TEST_REAL_DOCKER=1` is set).
- **Outcome:** Local state can be recovered without silent schema drift.
- **Scope:** WAL-aware backup, restore verification, migration checksums, and
  operator recovery.
- **Acceptance:** Restored state passes invariants; altered applied migrations
  are detected; secrets are not bundled accidentally; a database written by a
  newer build is refused before any row, schema or skills write; an upgrade can be rehearsed on a
  restored backup copy with no network, bound to that copy alone and
  unable to reach the live database or skills, and a copy a killed
  rehearsal leaves is removed by the next `./turing` command or, while
  Docker cannot confirm its container gone, named by every one
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-015; TUR-016a (newer-build refusal) has none;
  TUR-016c (rehearsal) refuses encrypted backups until TUR-022 defines a key
  channel for its check.

#### TUR-017 - Bounded retention

- **Status:** Shipped.
  - Migration `0059_bounded_retention_and_replay_watermarks.sql` adds per-session
    `event_sequence_high_water` and `events_pruned_through_sequence` columns on
    `sessions` plus bounded retention sweep indexes.
  - `SettingsService` (`SERVER_SETTINGS_GROUP_RETENTION = 5`, OPS-002 compare-and-set)
    exposes default-safe policies (`0` days = preserve indefinitely across all
    six categories: events, operational audit, tool results, rejected memory
    candidates, channel envelopes, and trash/receipts) plus content-free
    `RetentionSweepSummary` observability counters.
  - `service/retention.Service.SweepDuty` runs on `maintenance.Loop` (never
    blocking the job reaper) in bounded per-category batches (`10..1000`,
    default `200`), strictly excluding active/queued/waiting_approval/recovering
    runs, pending approvals, unjoined delegations, active deferred MCP
    operations, and deleting sessions; audit pruning uses a closed allowlist of
    high-volume operational actions so all security, consent, approval, device,
    deletion, settings, retention, and key-custody evidence remains immutable.
  - Contiguous oldest-prefix event pruning advances `events_pruned_through_sequence`
    and `event_sequence_high_water` atomically (preserving latest
    `session.updated` and preventing sequence reuse); `EventService.ListEvents`
    returns `resync_required=true` + `pruned_through_sequence`, and
    `SubscribeSessionEvents` fails with `FailedPrecondition` (`resync required`)
    instead of silently omitting pruned history.
- **Outcome:** Events, audit, tool results, rejected candidates, channel
  envelopes, and trash cannot grow forever.
- **Scope:** Default-safe policies, bounded sweeps, active-run exclusions,
  replay gaps, and immutable evidence.
- **Acceptance:** Defaults preserve data; enabled pruning is batched and
  observable; replay requests resync instead of silently omitting history.
- **Dependencies:** TUR-013 and MEM-012.

#### TUR-022 - Encrypted database and retirement

- **Status:** Shipped (per approved design
  `docs/architecture/tur-022-encrypted-database-retirement-design.md`; OS
  secure-storage host keystore custody ships wired in the desktop app as
  `encryption_only`, while native hardware-bound non-exportable Secure Enclave
  / TPM `retirement_eligible` custody and the launchd auto-unlock broker remain
  explicitly deferred as documented).
  - Pinned SQLCipher `4.22.0` (SQLite `3.55.0` baseline, FTS5 + memory temp
    store, SHA-256 verified in `tools/sqlcipher/build.sh`) built in
    `orchestrator-go/Dockerfile` (`-tags=sqlite_fts5,libsqlite3`) and proved on
    every PR by CI's `go-sqlcipher` job. Per-connection keying runs inside
    `sqlite3_open_v2` via a thread-bound `sqlite3_auto_extension` (`sqlite3_key`
    with immediate volatile wipe) ahead of `mattn/go-sqlite3`'s pre-hook
    PRAGMAs, keeping `_locking_mode=EXCLUSIVE` in the key-free DSN (zero `-shm`
    wal-index), `PRAGMA cipher_version` + `SELECT count(*) FROM sqlite_master`
    probes, `PRAGMA temp_store=MEMORY`, and `mode=rw` (never `O_CREAT`) on
    existing encrypted opens.
  - Distinct key domains (`turing-backend/internal/dbkey` stdlib-only vs
    `TURING_INTEGRATION_KEY` `secretbox`, actively refusing domain collision);
    configuration adds only `DATABASE_ENCRYPTION` (`off` | `keystore`), never
    key material.
  - Public-only `DatabaseSecurityService` (`proto/turing/v1/database_security.proto`)
    and lifecycle gate interceptors enforce `LOCKED` / `MIGRATING` / `OPEN` /
    `RETIRING` / `RETIRED` states, loopback-only `UnlockDatabase`, durable
    automation lock failure recording (`data/automation-locked-failures.jsonl`,
    zero buffering/replay), deterministic restart sentinels, staged
    adaptive-budget (`≤ 250 ms` batch, `≤ 1000` rows / `≤ 4 MiB`, adaptive
    halving to floor 16, `≤ 500 ms` cancel, resume `≤ 1` batch) encrypt /
    DEK-rotate / rollback with order-checked `turing.db.swap-intent` recovery
    and ULID-archived superseded predecessors, KEK wrapper rotation without
    modifying `turing.db`, encrypted online backups + separate
    `TURING_INTEGRATION_KEY` credential-domain restore reporting, checked
    managed-artifact inventory (`skills/imported/*/SKILL.md` disclosed, never
    retired), amended in-process verified `legacy_skill_export_recovery` drop
    ceremony, fail-closed 6-step whole-database retirement ceremony, and Flutter
    `DatabaseUnlockAgent` (zeroized transient DEK buffers) + 3-state
    non-destructive recovery & honest-disclosure UI.
  - Offline `stdin` key channel (`--key-stdin` on `./turing rehearse`, `backup`,
    `restore`, `export` piping one 64-hex DEK frame over `docker run -i` stdin
    with zero argv/env/file secrets and zero SQLite imports in `cmd/turing`,
    preserving `TUR-016c`'s exact two-env-var isolation).
- **Outcome:** Managed SQLite state and backups are protected at rest and an
  entire managed database can be retired cryptographically where custody
  qualifies.
- **Scope:** Implement the approved design only after backup/restore exists;
  preserve the documented key domains, migration budgets, platform custody,
  rollback, and limitations.
- **Acceptance:** The approved design's encryption, migration, restore,
  inventory, key-loss, and retirement tests pass without claiming per-session
  forensic erasure. It defines how a one-off offline check receives the
  database key, so TUR-016c can rehearse an upgrade on an encrypted backup
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-004 and TUR-016. The design gate is shipped in PR #85.

### Workstream I - Evidence-gated modalities and prospective memory

#### MOD-001 - Typed attachments and media safety

- **Status:** Shipped. Migration `0058_attachments_and_modalities.sql` adds the
  session-cascade-owned `attachments` table and attachment bindings on
  `run_egress_decisions`. `proto/turing/v1/attachments.proto` introduces the
  split public/internal `AttachmentService` (`UploadAttachment`,
  `ListAttachments`, `GetAttachment`, `DeleteAttachment`, plus runtime-only
  `FetchAttachmentForRuntime` fenced by `assignment_attempt_id`), backed by the
  `os.Root`-confined local blob store (`internal/attachmentstore`) with strict
  magic-byte/MIME verification (`png`/`jpeg`/`webp`/`gif`,
  `wav`/`ogg`/`mp3`/`m4a`, safe UTF-8 text and active-content-checked PDF),
  lossless PNG/JPEG/WebP/GIF metadata stripping (preserving JPEG orientation),
  pixel-bomb/size ceilings, startup orphan blob sweeping, and path-free display
  names. `PrepareRemoteEgress` explicitly discloses
  `EGRESS_DATA_CATEGORY_ATTACHMENTS`, `IMAGES`, `AUDIO`, `FILES`, transcript
  presence, and exact counts (`AttachmentEgressDisclosure`) bound by
  `attachment_snapshot_fingerprint`. `DeleteAttachment`, `DeleteMessage`,
  `withdrawSessionTree` (`AttachmentArtifactCleaner`), and `maintenance.Loop`
  (`PurgeExpiredAttachments`) remove staged bytes, rows, and derived
  transcripts and scrub attachment names/transcripts from job payloads with
  zero surviving artifacts. Attachment blobs live under `data/attachments/`
  beside `turing.db` (outside SQLite-only `TUR-016` backups). Flutter
  `ChatScreen` renders staged chips, inline `Image.memory` thumbnails loaded
  from sanitized server bytes, and localized attachment counts in
  `RemoteEgressDialog`.
- **Outcome:** Images, audio, and files have a bounded, attributable lifecycle.
- **Scope:** Content types, size limits, local staging, malware/type checks,
  deletion, egress categories, and client rendering.
- **Acceptance:** Media never enters a provider implicitly; deleted attachments
  cannot survive through cache or derived state.
- **Dependencies:** MEM-017, TUR-015, and TUR-017.

#### MOD-002 - Vision

- **Status:** Shipped (provider capability routing, local/remote multimodal
  paths, EXIF stripping, separate image egress disclosure, and runtime
  enforcement; benchmark suite remains tracked by `EVAL-001`).
  `ModelCapability.supports_vision` (`TURING_LOCAL_VISION_ENABLED` /
  `OPENAI_VISION_ENABLED`), `ExternalAgent.supports_vision`, and
  `WorkerCapabilities.supports_attachments` gate image turns before enqueue
  (`ROUTING_REQUIREMENT_KIND_VISION`), while `agent-runtime-go` hydrates
  SHA-256-verified image bytes via `FetchAttachmentForRuntime`, enforces
  `EGRESS_DATA_CATEGORY_IMAGES` before remote provider I/O, estimates vision
  tokens without base64 blow-up, and serializes native multimodal payloads for
  Ollama (`images`), LocalOpenAI/OpenAICompatible (`image_url`), OpenAI
  Responses (`input_image`), Anthropic (`image` base64 source), and Gemini
  (`inlineData`).
- **Outcome:** Turing can inspect user-selected images locally or through an
  explicitly disclosed provider.
- **Scope:** Provider capability routing, local-model path, redaction preview,
  and evidence attribution.
- **Acceptance:** Image egress is separately disclosed; unsupported providers
  fail before enqueue; evaluation records accuracy and latency.
- **Dependencies:** MOD-001, PROV-002, and EVAL-001.

#### MOD-003 - Local-first voice

- **Status:** Shipped (local-first STT/TTS provider abstraction, explicit
  ephemeral retention & maintenance expiry, real gRPC + playback cancellation,
  and Flutter `VoiceCaptureController` & `AudioPlaybackController` with
  push-to-talk / tap-to-record live microphone composer controls, bounded 2 MiB
  / 60s recording caps, review-before-send local transcription, in-chat TTS
  playback controls, and OS microphone permissions/entitlements across Android,
  iOS, and macOS; native Android/iOS/sandboxed-macOS `MethodChannel` capture
  plugins and physical-device hardware sign-off remain separate under `MOB-001`). `internal/voice`
  speaks local OpenAI-compatible STT (`/audio/transcriptions`) and TTS
  (`/audio/speech`) configured via `TURING_VOICE_STT_URL` /
  `TURING_VOICE_TTS_URL` (strictly local endpoints via `ParseLocalEndpoint` and
  proxy-bypassed `DirectLocalHTTPClient`, with `EGRESS_DATA_CATEGORY_AUDIO`
  disclosure when audio or transcripts enter a remote chat), honors immediate
  context cancellation, defaults recordings to ephemeral retention
  (`TURING_VOICE_AUDIO_TTL_SECONDS`, default 300s; `0` disables audio staging
  and deletes ephemeral clips immediately after transcription) swept by
  `maintenance.Loop`, and wires `GetVoiceCapabilities`, `TranscribeAudio`, and
  `SynthesizeSpeech` into Flutter `ChatScreen` with real
  `ResponseFuture.cancel()` + local player cancellation on `Stop voice` and
  honest permission-denied / unconfigured fallback messaging.
- **Outcome:** The native app can transcribe and speak without requiring remote
  processing by default.
- **Scope:** Local STT/TTS providers, push-to-talk, interruption, audio
  retention, device routing, and optional remote disclosure.
- **Acceptance:** The default path stays local; recordings follow explicit
  retention; interruption and cancellation are reliable.
- **Dependencies:** MOD-001, MOB-001, CXL-001, and EVAL-001.

#### PRS-001 - Prospective memory and reminders

- **Status:** Shipped (desktop/channel delivery; mobile push remains tracked by
  MOB-001). Migration `0060_provider_capabilities_summaries_and_reminders.sql`
  adds the structured `reminders` domain table (never prose hidden in beliefs)
  plus `automations.result_push_policy` (default `failures_only`) and
  `automations.result_channel_binding_id`. `proto/turing/v1/reminders.proto`
  and the public-only `ReminderService` expose CRUD, snooze, complete, and
  cancel with deterministic IANA timezone & DST resolution
  (`LoadReminderLocation` rejecting `Local`; `ResolveReminderWallTime`
  handling spring-forward gaps and fall-back folds plus `preserve_wall_time`
  zone switches), monotonic `state_version`, F14 at-most-once outward channel
  delivery per `state_version` (single explicit channel target, zero fallback,
  oversize pointer-or-refusal, unsent delivery withdrawal on edit/snooze/
  complete/cancel), `unattendedWorkFencedTx` quiet gating, explicit missed-
  delivery visibility in `AttentionService` (`ATTENTION_STAGE_PERSON_REMINDER`
  with `PublishAttentionChanged`), zero unattended tool permission smuggling,
  owner-setting-gated automation result pushes in `service/channels/watcher.go`,
  and the Flutter `RemindersSection` + `NeedsYouPage` reminder actions.
- **Outcome:** Reminders and intended actions are structured state, not prose
  hidden in beliefs.
- **Scope:** Task/reminder domain, due times, timezone, completion, snooze,
  automation link, delivery targets, and approval boundaries.
- **Acceptance:** Missed delivery remains visible; timezone changes are
  deterministic; reminders cannot smuggle unattended tool permission; a
  reminder is sent once per state version, and an automation's result is
  pushed only as its owner setting allows
  (design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md)).
- **Dependencies:** TUR-010, the shipped automation substrate, MOB-001, and
  CHN-002 for channel delivery.

#### PRO-001 - Observe-first proactive intake

- **Status:** Shipped (deterministic intake, F10, F17, F20, TUR-028b, two-step
  Start/Dismiss, and flag-gated read-only `auto`; optional local LLM assessor
  `PRO-001c` remains deferred). Migration `0049_proactive_github_watches.sql`
  adds `integration_writes` (F20 write-ahead body hashes and approved issue
  links for `github.create_comment`, reconciled `pending -> uncertain` at
  startup with content-free `integration_uncertain` notices and swept after 30
  days), `watches`, `watch_repositories`, `watch_stream_states`,
  `watch_threads`, `watch_events`, `watch_event_expiries`,
  `watch_pending_fires`, and event-automation extensions (`schedule_kind =
  'event'`, `automations.watch_id`, `automations.predicate_json`,
  `automation_runs.watch_event_id`). The public-only `WatchService`
  (`proto/turing/v1/watches.proto`) resolves repositories and listed actors to
  immutable numeric GitHub IDs at save time, polls via `maintenance.Loop` (4
  FIFO poll slots, 300 req/min pacer, 1,000-request connection reserve,
  `boundedjson.DecodeArray`, credential redaction on decoded strings, F10
  cursor/ETag/backlog-clamp/failure classifier, and TUR-028b quiet fences),
  surfaces suspended watches (Stage 3) and open proposals (Stage 5) in
  `AttentionService` with `attention.changed` hints, enforces F17 sticky
  thread dismissal (`dismiss_generation` + bounded sweep) and search/recall
  exclusion for `watch_event` and attached thread sessions, gates `auto` mode
  on `TURING_PROACTIVE_AUTO_ENABLED` + audited acknowledgement +
  `tools.UnattendedReadTools` + `watch_grant_revoked` revalidation +
  `watch_pending_fires` terminal-transition coalescing, and exposes Watches
  management, lazy proposal review/Confirm/Dismiss, and `integration_uncertain`
  issue-link notices in the Flutter app.
- **Outcome:** Turing notices events on watched GitHub repositories and
  proposes work, and starts work unattended only where the owner explicitly
  allows it.
- **Scope:** Owner-authored watches, disabled by default, over repository
  issue and comment streams; a deterministic gate; event automations with
  deterministic predicates; a previewed, two-step Start in a limited thread
  session; an optional local, observe-only assessor; and automatic starts
  behind a server flag and an audited acknowledgement. Design: [superagent adoption](superpowers/specs/2026-11-01-turing-superagent-adoption-design.md).
- **Acceptance:** Nothing polls by default; refused events store no content;
  stranger text never reaches search, recall or another conversation and is
  withdrawn within 30 days, except that a conversation the owner explicitly
  keeps as a normal chat keeps its whole run history, as its dialog says; no
  thread-session turn carries the owner's pinned persona or profile or any
  owner skill, even one named in event text; text an author edits out, or
  a thread the owner dismisses, while an assessment waits never reaches a
  model, and an assessment of a rule the owner edits meanwhile records
  nothing; an assessment runs with an enforced empty tool set and no team,
  so a tool or delegation call from it, made directly to the orchestrator
  too, is refused before any server, vault or profile file is read and
  spends no approval, and its job, like an automatic run's, is claimed
  after the owner's turns; a
  detectably edited item (any item changed before Turing first reads it
  counts), a label match, an event on a dismissed thread, an
  event first read more than 15 minutes after it was created (after a quiet
  period, a suspension or a backlog) and any rule with an assessor
  instruction never start unattended work; listed actors and a rule's
  actor terms are matched by GitHub's numeric account id, resolved when
  the owner adds them, so an account that claims a listed account's former
  login is never listed; a previewed Start runs only bundled,
  sandbox-confined tools and the runtime's own skill loaders, never a
  remote or third-party local MCP server's;
  no polled item is lost when the
  list shifts between page requests; an automatic run gets only allowlisted unattended read
  tools and is stopped at its next tool call once revoked, including when
  its event leaves the watch's scope or its rule gains an assessor
  instruction or a label term; an edit Turing cannot detect (made in the
  second the item was created, before Turing first reads it) is disclosed when the owner enables automatic starts
  and starts at most such a read-only run; a watch is suspended and reported
  as needing a person, never as paused, at once on a 401, a redirect on a
  stream request (unexpected: every request names the repository by the
  numeric id resolved when it was added, so a rename never interrupts a
  watch and a reused old name never substitutes another repository; no
  redirect is ever followed, and one on a label lookup only skips that
  comment) or a revoked or changed
  connection, or on the third
  non-rate-limit 403, 404 or 410 without an intervening answered poll of
  that stream (one with no failure and at least one 200 or 304; a request
  the poll deadline cut, or a stream it never reached, counts as neither), while
  any 429, with or without rate-limit headers, is rate limiting: it backs
  off until the given reset or retry-after, or for at least a minute when
  neither is given, with no failure counted, and 5xx, network and
  malformed-response failures, including a missed request deadline, keep
  retrying with no suspension and no needs-person row, and any three failed
  polls in a row show an error; disabling, deleting or suspending a watch,
  editing its scope, revoking or changing its connection, or turning quiet
  on, stops a poll in flight before its next request, and the stopped poll
  commits no event, state or page row, its only possible writes being the
  rotation index, only when it changes, and the suspension when that is the
  cause, while a poll that outlives an enable, a disable or a scope edit
  (a repository removed and re-added included) commits nothing at all; no poll runs longer than ten minutes, so a
  slow watch delays another's poll by a bounded time, and each poll starts
  at the repository after the last one a poll began, even a stopped one
  (at the first after a scope edit, which seeds an added repository at the
  edit's time so nothing earlier is gated, and refuses the save when the
  added repository's id cannot be read through the watch's connection or
  repeats one already in the scope), reading
  its issue stream before its comment stream, so a watch's slow
  repositories never starve its others and a stream the deadline leaves
  unreached shows as behind; deleting a
  watch stops it at once and keeps its thread sessions out of search, recall
  and new turns until each is withdrawn.
- **Dependencies:** TUR-026, TUR-027, TUR-028 and UX-002; INT-009a, whose
  streamed decoder the poller reuses; EVAL-001 before automatic starts.

#### UX-001 - Learning journey and explanation

- **Status:** Shipped (`LearningJourneyScreen` and pure read-only
  `LearningJourneyLoader`, accessible from `MemoryPage`, `SkillsPage`, and
  `AuditPage`, synthesizing authoritative `MEM-010` belief revisions, `MEM-012`
  content-free recall/suppression traces, `SKL-002` quarantined skill reviews
  and capability grants, and `AUD-001` redacted/scrubbed audit entries with
  linked entity lineage and zero mutation calls).
- **Outcome:** The user can inspect how Turing's profile, beliefs, skills, and
  capabilities changed over time.
- **Scope:** Read-only timeline/graph over revisions, provenance, promotions,
  grants, and withdrawals; edit/retract actions use existing services.
- **Acceptance:** The visualization derives from authoritative state; it cannot
  create or rewrite memory, skills, or grants on its own.
- **Dependencies:** MEM-010, MEM-012, SKL-004, and AUD-001.

### Workstream J - MCP protocol evolution

<a id="mcp-protocol-evolution"></a>

**Status:** `MCPP-001`–`MCPP-004` shipped in #213, `MCPP-005`–`MCPP-006` shipped
in #235, `MCPP-007` (opt-in user-answered form elicitation) shipped in #248,
and `MCPP-008` shipped in #231. `MCPP-009` remains pending. The [research and
adoption plan](architecture/mcp-protocol-adoption.md) records current-versus-legacy
protocol facts, the four implementation surfaces, immutable sources, and
failure/authorization contracts.

#### MCPP-001 - Honest legacy interoperability and diagnostics

- **Status:** Shipped on `main` in #213 (typed bounded HTTP/JSON-RPC errors,
  era-aware retry classification, `execution.taskSupport == "required"`
  filtering when modern Tasks are unnegotiated, and no-replay
  `ErrPrematureStreamClosure` handling with pre-truncation secret redaction).
- **Outcome:** Unsupported modern peers and task-only tools fail clearly,
  without unsafe retries or misleading availability.
- **Scope:** Typed bounded HTTP/JSON-RPC errors, era-aware retry classification,
  filtering of legacy `execution.taskSupport: required` tools on both client
  paths, and explicit premature-stream-closure outcomes.
- **Likely files:** `turing-backend/mcpwire/`, runtime MCP client and tool
  registry, orchestrator registry client and discovery.
- **Acceptance:** Modern-only stock-peer, required-task and disconnect
  fixtures prove clear failure; no peer-controlled error text or credentials
  enter persisted status; an uncertain approved mutation is never replayed.
- **Dependencies:** CON-001 (shipped).

#### MCPP-002 - Modern registry client with legacy fallback

- **Status:** Shipped on `main` in #213 (`TURING_MCP_CLIENT_ERA=dual` safe
  `server/discover` probing with legacy `2025-11-25` fallback, `Mcp-Method` /
  `Mcp-Name` headers, `resultType: "complete"`, typed `-32020`/`-32022`, plus
  sealed custom headers and OAuth 2.0/2.1 client auth).
- **Outcome:** Third-party modern-only, dual-era and legacy servers interoperate
  without changing Turing's policy authority.
- **Scope:** Safe `server/discover` probing, per-request version/capabilities,
  required HTTP metadata and validated parameter headers, typed results,
  structured output/schema bounds and cache hints; modern stream-close
  cancellation versus legacy notifications/session cleanup.
- **Likely files:** Shared wire helpers, registry client/transport/discovery,
  tool descriptor contracts and conformance fixtures.
- **Acceptance:** An explicit stock-peer matrix covers all three peer modes;
  header/body mismatch and unsupported capabilities are actionable; unknown
  result types fail closed; negotiation never retries a mutation; queued-run
  tool snapshots and credential/endpoint boundaries survive cache refresh.
- **Dependencies:** MCPP-001 and CON-002 (shipped). No PROV-001 dependency.

#### MCPP-003 - Dual-era bundled MCP transport

- **Status:** Shipped on `main` in #213 (dual-era `2026-07-28` + `2025-11-25`
  on runtime client, `mcp-files`, and `mcp-system` while preserving Origin 403
  refusal, approval/provenance bindings, and `mcp-system`'s stdlib-only binary
  invariant).
- **Outcome:** The runtime and bundled servers support the modern core while
  retaining the current legacy callers.
- **Scope:** Runtime client reuse of the era-aware wire layer; modern
  `server/discover`, exact metadata allowlists, headers and result envelopes
  in both bundled servers. Tasks are not required for short bundled tools.
- **Likely files:** Runtime MCP client; `mcp-files` and `mcp-system` server
  lifecycle/dispatch code; shared wire and stock-client tests.
- **Acceptance:** Modern and legacy stock clients work; approval/provenance
  identities and Origin rejection remain intact; error-envelope changes
  preserve uncertain-effect handling; the system binary stays stdlib-only.
- **Dependencies:** MCPP-002. Not a prerequisite for MCPP-004.

#### MCPP-004 - Bounded consumption of the modern Tasks extension

- **Status:** Shipped on `main` in #213 (migration `0037`; opt-in
  `TURING_MCP_TASKS_ENABLED=true`, sealed `mcp_inline_tasks` custody, paced
  inline `tasks/get` polling with 2s floor / 5s default, lock-held authorized
  `tasks/cancel`, and startup purge as `side_effect_uncertain`).
- **Outcome:** A registered modern tool can return a durable remote task handle
  instead of forcing one long HTTP response.
- **Scope:** Explicit opt-in to `io.modelcontextprotocol/tasks`, sealed handle
  persistence, bounded inline `tasks/get`, cooperative `tasks/cancel`, task
  expiry and exact result/error mapping. No `tasks/result` or `tasks/list`.
- **Likely files:** Registry dispatch, repository/schema, cancellation/recovery
  paths and schema-pinned task-peer fixtures.
- **Acceptance:** One logical dispatch issues one initial `tools/call`;
  task status/result validation, TTL, pacing and cancel-completes races are
  covered; handles never leak; no traffic follows withdrawal. Inline mode
  keeps its existing worker slot and does not poll orphaned handles after a
  run has ended without operation-specific authorization.
- **Dependencies:** MCPP-002 and CXL-001 (shipped).

#### MCPP-005 - Durable external waits without occupied worker slots

- **Status:** Shipped on `main` in #235 (migration `0046`; opt-in
  `TURING_MCP_DEFERRED_RESULTS_ENABLED=true` default `false`, sealed `task_id`
  custody purged on terminalization, `remote_mcp_deferred_polling` per-run
  egress disclosure, lease-fenced background poller + `maintenance.Loop` kick,
  full custody re-verification before every send and commit, generalized
  exactly-once local-model continuation join across delegations and remote MCP
  operations, cooperative `tasks/cancel`, and content-free `mcp.operation.*`
  audit rows).
- **Outcome:** Long remote tasks survive restarts and release scarce execution
  slots while Turing retains authoritative lifecycle truth.
- **Entry gate:** Review a durable operation-custody design before implementation:
  post-dispatch consent lifetime, exact endpoint/credential binding, allowed
  poll/cancel methods, deadlines, revocation/deletion fences, cancellation
  receipts and result retention. Existing active-run dispatch checks cannot
  simply be bypassed after the dispatch turn completes.
- **Scope:** Deferred tool receipts, orchestrator-owned polling, version-gated
  worker acknowledgement and one generalized join across remote tasks and
  specialist results. Initially attended local-model turns only; no automatic
  reuse of a parent's consent for a remote-provider continuation.
- **Likely files:** Repository/schema and lifecycle, orchestrator poller,
  runtime job/worker contract, generalized result join and events.
- **Acceptance:** With concurrency one, another turn finishes while a task
  waits. Mixed tasks and specialists join once across crashes. Cancellation,
  revocation and deletion stop unauthorized traffic and late writes. Lost
  creation responses remain uncertain; no mutation is automatically repeated.
- **Dependencies:** MCPP-004, TUR-010, CXL-001, and the merged team join/lifecycle
  foundation through #162. MCPP-006 and EVAL-001 are default-enable gates;
  AGT-000 still gates increased concurrency.

#### MCPP-006 - Reopenable remote-operation UI

- **Status:** Shipped on `main` in #235 (public `ListRemoteOperations`,
  `GetRemoteOperation`, and `CancelRemoteOperation` RPCs,
  `mcp.operation.started|updated|finished` stream events, and reopenable
  Flutter `RemoteOperationCard` with live/reopen parity and explicit
  cooperative cancellation receipts).
- **Outcome:** Waiting, cancellation acknowledgement and unknown remote outcomes
  remain visible and distinct after reconnect/reopen.
- **Scope:** Public operation read/cancel contracts, bounded status messages,
  cards, durable event reconciliation and continuation attribution; reuse
  team-client components where their contracts fit.
- **Likely files:** Operation proto/service, Flutter API/mappers/chat/cards,
  widget and replay fixtures.
- **Acceptance:** Every task state and cancellation race has live/reopen parity;
  no opaque remote handle is shown; a completed dispatch turn can still expose
  a separately cancellable pending operation without rewriting that run.
- **Dependencies:** MCPP-005 operation APIs and the team-client delivery slice
  ([design slice 3](superpowers/specs/2026-10-03-turing-orchestrator-agent-team-design.md#14-delivery-slices),
  shipped in [#163](https://github.com/mcasillas17/TuringAgent/pull/163)).

#### MCPP-007 - Explicit user input for MCP operations (shipped, opt-in)

- **Status:** Form mode shipped on `main` in #248 (migration `0056`; behind
  `TURING_MCP_ELICITATION_ENABLED=false` default, requiring
  `TURING_MCP_CLIENT_ERA=dual` and `TURING_INTEGRATION_KEY`). Separate opt-in
  URL-mode elicitation shipped (migration `0065`; behind
  `TURING_MCP_URL_ELICITATION_ENABLED=false` default, requiring
  `TURING_MCP_ELICITATION_ENABLED=true`).
- **Outcome:** Supported form and opt-in URL-mode elicitations can pause a
  safe attended native chat operation for explicit user action without turning
  model output into consent or auto-opening untrusted URLs.
- **Scope:** Bounded MRTR and task `inputRequests`/`tasks/update`, user-only
  answers/confirmations, destination-bound input disclosure, HTTPS-only + IDNA
  + `ResolvePublicAddress` SSRF validation and sealed `target_url` custody for
  URL mode, deduplication and redacted audit. Supports non-mutating (`safe`)
  attended native chat tools only (excluding mutating tools, automations,
  delegations, and channel/external-MCP runs).
- **Likely files:** Wire codec, operation/input services, consent contracts
  and Flutter forms/URL cards.
- **Acceptance:** Negotiated MRTR uses a new request ID, unchanged canonical
  tool arguments and the issued opaque state; lost-response replay remains
  forbidden. Undeclared input types, model answers, stale keys, SSRF/non-HTTPS
  URLs, and excessive rounds fail closed. URL-mode flows are refused when the
  URL flag is off (never downgraded to forms) and never auto-open URLs.
- **Dependencies:** MCPP-002, MCPP-004, MCPP-006 and TUR-021's approval boundary.
  EVAL-001 and explicit input-disclosure evidence gate default enablement.

#### MCPP-008 - Optional Tasks for Turing MCP hosts

- **Status:** Shipped on `main` in #231 (migration `0044`; modern
  `turing.tasks.submit` returns `resultType: "task"` backed by opaque
  client-isolated `inbound_mcp_tasks` handles, answering `tasks/get` and
  `tasks/cancel` under `runoutcome.AbandonedCancellation()`).
- **Outcome:** A future scoped MCP host can observe a Turing operation through
  task handles without becoming its policy authority.
- **Scope:** Separate host-facing task mapping, ownership, bounded retention
  and authentication on every task method; not tasks in bundled tool servers.
- **Acceptance:** Cross-client task access, guessing and stale credentials fail;
  cancellation never grants rollback or bypasses the Turing lifecycle.
- **Dependencies:** MCPX-001 and a reviewed server-task mapping. Optional.

#### MCPP-009 - Versioned protocol and extension evidence

- **Outcome:** Future protocol updates are based on pinned facts and behavior,
  not SDK version numbers or moving draft pages.
- **Scope:** Release-time core/extension/schema review, immutable fixture
  provenance and an independent compatibility matrix.
- **Acceptance:** Each adopted requirement names its revision and evidence;
  stable extensions are distinguished from experimental/draft material;
  missing SDK Tasks support is not mistaken for task conformance.
- **Dependencies:** None. This is a review checklist, not a recurring
  automation or an automatic protocol/policy upgrade.

## Priority spine after the first ten

This is a dependency-aware recommendation, not a second immutable queue:

1. Resilience & trust UX: TUR-023, TUR-011, TUR-024, TUR-014, TUR-025,
   TUR-012, AUD-001, and EVT-001 have all shipped (alongside PRO-001 /
   TUR-028b proactive GitHub intake).
2. Whole-run evidence: deterministic `EVAL-001` and `EVAL-001a` have shipped;
   opt-in live local-model runs gate default-on delegation and deferred MCP.
3. Measurable learning: MEM-004, MEM-016, MEM-008, MEM-017, MEM-009, MEM-010,
   MEM-011, MEM-012 (#246), MEM-013, MEM-014, and MEM-015 (#246) have shipped.
4. Concurrency evidence and provider metadata: AGT-000 SQLite/lease benchmarks
   and attended reserve slots have shipped; PROV-002 and reference-machine
   parallel KV-cache measurement follow.
5. Ship native mobile: MOB-001 (#247), Android debug APK CI builds/pre-releases,
   and MOB-002 end-to-end blind relay (standalone relay #244, native hub bridge
   #252, and Flutter/Dart blind-relay client transport) have shipped; Android
   release signing, iOS CI builds, and physical-device sign-off remain.
6. Complete safe skill import/authoring: SKL-001, SKL-002, SKL-003, and
   SKL-004 have shipped.
7. Add outbound-only channels: CHN-000 through CHN-002, Slack (`CHN-SL-001`),
   and Telegram (`CHN-TG-001`, #244) have shipped; WhatsApp and Teams remain
   unimplemented.
8. Add local interoperability: MCPX-001, loopback OAuth 2.1/PKCE (`MCPX-002`),
   and curated registry discovery (`CON-REG-001`) have shipped; mobile
   blind-relay client transport follows.
9. Bounded delegation: AGT-001/002, outbound A2A v1.0 (`A2A-001`), optional
   loopback inbound A2A (`A2A-002`), remote-model specialists, and brokered
   `team.ask` (`AGT-004`) have shipped. Default-on delegation waits on live
   EVAL-001 runs, and raising default `TURING_MAX_CONCURRENT_RUNS_GENERAL`
   above 1 waits on local-engine KV-cache measurement.
10. Add executable extensibility: XTOOL-001 and XTOOL-002 (opt-in candidate
    quarantine, hash-bound approval, `F7` empty-allowlist env scrubbing,
    pluggable `subprocess` + hardened `TURING_XTOOLS_SANDBOX_MODE=container`
    isolation, pre-approval `TestXToolCandidate` sandbox test-fixture runner,
    immutable `xtool_revisions` + CAS one-click rollback, and `TUR-021` approval
    previews behind `TURING_XTOOLS_ENABLED=false`) have shipped; dedicated
    Compose-internal microVM sidecar isolation and multi-file compiled-artifact
    packaging remain future enhancements.
11. Shipped account connectors (Google Workspace Gmail/Calendar/Drive,
    Microsoft 365, Slack account, CalDAV, Notion), retention/encryption
    (`TUR-017`, `TUR-022`), and modalities (`MOD-001`–`MOD-003`) are complete;
    remaining webhook channels and later gates follow only when verified.

Alongside that product sequence, the bounded MCP maintenance track has shipped
`MCPP-001`–`MCPP-008` (#213, #231, #235, #248); `MCPP-009` remains. Do not
bypass release gates to advertise new protocol capabilities by default.

An operator track also runs alongside: OPS-001, OPS-002, and OPS-003 have shipped.

## Success measures

Turing is approaching the north star when all of these are continuously true:

- a 7B-class local model completes the checked-in core scenario suite;
- no default path sends content off the machine;
- every remote destination and data category is visible before use;
- every mutation has a matching approval or exact automation allowlist;
- queue, cancellation, retry, recovery, and terminal state survive restart;
- retrieval and learning quality are measured, including abstention and stale
  belief use;
- automatic learning creates only reviewable candidates;
- every active belief has provenance, revision, correction, and withdrawal;
- portable skills can be imported without importing tool authority;
- generated tools cannot escape their sandbox or enter the trusted process;
- mobile and channel identities are individually revocable;
- channel platforms are never described as end-to-end encrypted to Turing;
- Turing can distinguish model inference, MCP tool use, A2A delegation, ACP
  editor integration, and account connections in protocol and UI;
- exports and backups are restorable, retention is bounded, and encryption
  claims match actual key custody;
- new capabilities preserve the home hub as the only durable policy authority.

## Primary sources used for this roadmap

External product and protocol claims were checked against primary sources:

- [Hermes Agent repository](https://github.com/NousResearch/hermes-agent)
- [Hermes Agent documentation](https://hermes-agent.nousresearch.com/docs/)
- [Hermes memory](https://hermes-agent.nousresearch.com/docs/user-guide/features/memory)
- [Hermes skills](https://hermes-agent.nousresearch.com/docs/user-guide/features/skills)
- [Hermes security](https://hermes-agent.nousresearch.com/docs/user-guide/security)
- [Hermes messaging](https://hermes-agent.nousresearch.com/docs/user-guide/messaging)
- [Hermes architecture](https://hermes-agent.nousresearch.com/docs/developer-guide/architecture)
- [Agent Skills specification](https://agentskills.io/specification)
- [MCP implemented legacy specification](https://modelcontextprotocol.io/specification/2025-11-25)
- [MCP current specification](https://modelcontextprotocol.io/specification/2026-07-28)
- [MCP Tasks extension, pinned specification](https://github.com/modelcontextprotocol/ext-tasks/blob/899c1bbc869567670093face3591b39c28ce3219/specification/2026-07-28/tasks.md)
- [MCP adoption research and immutable sources](architecture/mcp-protocol-adoption.md#primary-sources)
- [MCP Registry](https://modelcontextprotocol.io/registry/about)
- [A2A 1.0 specification](https://a2a-protocol.org/latest/specification/)
- [Agent Client Protocol](https://agentclientprotocol.com/overview/introduction)
- [OpenAI MCP and connectors](https://developers.openai.com/api/docs/guides/tools-connectors-mcp)
- [Anthropic OpenAI SDK compatibility](https://platform.claude.com/docs/en/cli-sdks-libraries/libraries/openai-sdk)
- [Gemini OpenAI compatibility](https://ai.google.dev/gemini-api/docs/openai)
- [GitHub Copilot MCP support](https://docs.github.com/en/copilot/how-tos/provide-context/use-mcp-in-your-ide/extend-copilot-chat-with-mcp)
- [Slack request verification](https://docs.slack.dev/authentication/verifying-requests-from-slack)
- [Slack Socket Mode](https://docs.slack.dev/apis/events-api/using-socket-mode)
- [Telegram Bot API](https://core.telegram.org/bots/api)
- [WhatsApp Cloud webhooks](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/overview)
- [Microsoft Teams conversational agents](https://learn.microsoft.com/en-us/microsoftteams/platform/bots/build-conversational-capability)
- [Tailscale Serve](https://tailscale.com/docs/reference/tailscale-cli/serve)
- [WebAuthn Level 3](https://www.w3.org/TR/webauthn-3/)

## Maintaining this document

- Update the inspected baseline whenever status changes.
- Reconcile the guarded inventory and its witnesses in
  `tools/docs/status_claims_test.go`; run `go test ./tools/docs -count=1`.
- A task becomes **shipped** only with a merged commit and acceptance evidence.
- Do not duplicate task status in archived plans.
- Preserve existing stable task IDs and meanings.
- New tasks require an outcome, scope, dependencies, and falsifiable
  acceptance criteria.
- When a task spans independent subsystems, split it before implementation.
- Implementation guidance must name the affected system boundaries, tests, and
  observable completion criteria.
