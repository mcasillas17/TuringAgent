# TuringAgent

TuringAgent is a local-first AI orchestration platform for running a private assistant stack on your own machine. It pairs a Flutter client with a Go gRPC backend that owns chat sessions, model routing, streaming events, tool execution, approvals, and audit state.

The project is designed for local development first: secrets stay in your local `.env`, data is stored under `turing-backend/data/`, file tools are constrained to `turing-backend/sandbox/`, and the memory vault — the persona, profile, beliefs and proposals Turing keeps as plain Markdown you can open in Obsidian — lives under `turing-backend/memory/`, which is ignored by git except for its `.gitkeep`. The specialists Turing can hand work to (experimental, off by default) are files too, one `turing-backend/team/<id>/AGENT.md` each, also ignored by git except for its `.gitkeep`.

## Client preview

The Flutter desktop client ships with **Beyond Void** (dark, primary) and **Earth-1610 Daylight Print** (light) appearances defined in [`DESIGN.md`](DESIGN.md) *(illustrative sample data shown below)*.

| Home workbench (dark) | Conversation, tool call & approval preview (dark) |
| --- | --- |
| ![TuringAgent home workbench in dark mode](docs/assets/turing-home-dark.png) | ![TuringAgent conversation with tool call and approval diff preview in dark mode](docs/assets/turing-chat-dark.png) |

| Conversation & approval preview (light) | Local telemetry (dark) |
| --- | --- |
| ![TuringAgent conversation and approval preview in light mode](docs/assets/turing-chat-light.png) | ![TuringAgent local telemetry dashboard in dark mode](docs/assets/turing-telemetry-dark.png) |

## What it does

- Runs a Go gRPC orchestrator for sessions, messages, runs, events, and approvals.
- Runs a Go agent runtime that connects to local or OpenAI-compatible models.
- Requires a fresh destination and data-category confirmation for every remote
  run; the decision is recorded with the run and cannot authorize background work.
- Exposes an HTTP JSON-RPC tool subset for safe system tools and
  approval-gated sandboxed file tools, with endpoint and policy management.
  See the [current protocol scope](docs/NORTH_STAR.md#guarded-capability-inventory).
- Provides a Flutter client with settings, conversation search, automatically
  named and paginated session lists, rename/archive/restore actions, chat,
  streamed responses, localized durable run-outcome cards, and approval cards.
- Shows server-derived, bounded file previews before approval, binds the
  decision to the reviewed arguments and file state, and refuses stale writes.
  See [approval review, limits, and compatibility](docs/architecture/approval-previews.md).
- Provides an explicit **Stop** action for a run, backed by durable,
  retry-safe cancellation. Acceptance and worker shutdown are separate;
  completed side effects are not undone.
- Exposes the owner's cross-conversation Needs-you queue
  (`AttentionService.ListAttention`): pending approvals, delegated tasks
  waiting for consent, blocked automations and retryable deletions, paged in
  one order with a content-free refresh hint, and a Dismiss bound to one
  automation failure, surfaced in the app's **Needs you** destination. See
  [Needs-you queue](docs/architecture/needs-you-queue.md).
- Lets the owner stop all unattended work with one switch on the
  Automations page (`AutomationService.SetUnattendedQuiet`, compare-and-set
  on a revision and audited): while it is on no automation fires, queued
  automation runs are cancelled and none goes back to the queue; a run
  already going finishes. Turning it off starts nothing queued before it,
  and each automation that came due runs once, at the scheduler's next tick.
- Exposes a redacted, paginated audit read API (`AuditService.ListAuditEntries`), including the approval comment or denial reason a person typed, with a filtered, paginated Flutter **Audit** viewer (`AuditPage`) showing allowlisted payload details and scrubbed tombstones.
- Withdraws a deleted session through a durable lifecycle: reads/search/replay
  fail closed once withdrawal starts, active work is cancelled and reconciled,
  existing subscribers receive one terminal deletion event, and newly
  session-owned sandbox artifacts are removed by policy.
- Ships a Docker Compose local stack and an end-to-end gRPC smoke test.

Current capability status and future work are separated in the
[canonical roadmap](docs/NORTH_STAR.md#current-status). The Flutter shell has
backend-connected Chats, Skills, Memory, Integrations, MCPs, Automations,
Providers, Agents, Telemetry and Audit surfaces. **Providers** manages what
powers Turing itself — concurrent local engines (DS4, Ollama, local
OpenAI-compatible) with zero remote egress, cloud LLM APIs (Anthropic, OpenAI,
Google Gemini, xAI, Other), and opt-in external agent harnesses
(`TURING_AGENT_HARNESS_ENABLED=true`, Claude/Codex/Copilot/Antigravity/ACP via
`AgentHarnessService`, `./turing harness detect`, `./turing harness status`, and
`cmd/turing-harness-worker`) — while **Agents** manages Turing's specialist
team (enablement and revision-bound grants; delegation is off by default and
experimental) and integrations with other standalone agents (A2A peers, OpenAI
Dots, Claude Duet, Grok Bots, Gemini Spark). See
[Providers, external agent harnesses, and other-agent integrations](docs/architecture/providers-and-harnesses.md);
[integration and routing limits](docs/NORTH_STAR.md#guarded-capability-inventory)
distinguish credential storage, functional tools, inference and delegation.

## Stopping a run

Use **Stop** beside the assistant response to cancel that exact run, including
one waiting for a worker or approval. A lost response is shown as unconfirmed;
**Retry cancellation** reuses the same operation identity. **Check status**
reads the backend's current cancellation and execution observation.

Closing a conversation or losing its event stream is not a Stop action.
Cancellation does not need a model call, remote-provider consent, or approval.
An older backend without the cancel API is shown as unsupported; the client
never substitutes dropping the stream. See [cancel results, recovery and
upgrade behavior](docs/architecture/run-outcomes.md#explicit-cancellation).

## Account integrations

GitHub, Google (Gmail), and Mail (IMAP) have functional tools:

- **GitHub:** list issues, read an issue (bounded navigable slices), read a
  repository file, and create an issue comment.
- **Google (Gmail):** list messages, read a message, and create a draft (never
  auto-sending; draft creation requires explicit approval). Paste a Gmail OAuth
  access token or a user-owned Google Cloud OAuth JSON credential
  (`{"client_id","client_secret","refresh_token"}`).
- **Mail (IMAP):** read-only mailbox listing and message reading over implicit
  TLS (`EXAMINE` and `BODY.PEEK[]`).
- **Calendar (CalDAV):** calendar discovery, event listing/reading, and
  approval-gated event creation, update, and deletion over HTTPS with ETag
  concurrency checks and `local_only` private-event sensitivity protection.
- **Notion:** search, page reading, and approval-gated page creation,
  updates, and block appends strictly bounded to pages shared with your Notion
  integration.

In **Integrations → Connect an account**, select a supported provider, paste
your credential (or register your own OAuth 2.0/2.1 client with PKCE under
**User-owned OAuth clients**), and acknowledge its grants. Credentials are
sealed at rest with `TURING_INTEGRATION_KEY`; tool calls retain the existing
approval, shared connector lifecycle (`CON-004`), and per-run egress
requirements. You can also preview, import, promote, and roll back local
Markdown or JSON files into inert memory inbox candidates under **Local
Markdown & JSON imports** (`CON-003`).

**Google Workspace** (`gmail.*`, `gcal.*`, `gdrive.*` — product-separated,
independently revocable OAuth scopes for Gmail read/triage/draft, Calendar
read/create with `MEM-017` private-event `local_only` sensitivity, and bounded
Drive text reads), **Microsoft 365** (`m365.*` — Entra tenant-bound Outlook
mail/draft, Calendar with private-event `local_only` sensitivity, and bounded
OneDrive text reads with explicit platform retention disclosure), and **Slack
workspace account** (`slack.list_channels`, `slack.search_messages`,
`slack.read_thread`, and approval-gated `slack.post_message`) are also shipped
under the same user-owned OAuth (`INT-002`), shared connector lifecycle
(`CON-004`), and per-run egress controls. Slack account credentials stay
strictly separate from the outbound-only `CHN-SL-001` Slack DM Channel Gateway
(Socket Mode `xapp-` tokens are refused; see
[Always-On Agent Bridges](docs/architecture/always-on-agent-bridges.md)).

Accounts saved by earlier releases (including earlier-release Gmail-only,
IMAP, CalDAV, Notion, Microsoft 365, and Slack rows whose recorded consent
predates newly shipped tools) remain visible with their original stored status
and recorded consent. Turing does not automatically revoke, delete, decrypt, or
use those legacy credentials for newly added tools; reconnect the account with
the current grants to enable its tools, or choose **Revoke access** /
**Remove** for explicit local cleanup.
Cleanup remains available without the sealing key or when the provider catalog
fails to load. Audit records remain. Local cleanup does not revoke a token or
app password at its vendor or destroy copies elsewhere; revoke it at the
vendor separately when needed.

## Turing's team

Turing is the orchestrator agent. The specialists it can hand work to are
profiles, one Markdown file each at `turing-backend/team/<id>/AGENT.md`: front
matter names the model, tool patterns (the tool name without its server:
`files.read`, not `files/files.read`), skills, memory access
(`none`, `read` or `propose`), the tools it `requires` (where `|` expresses an
any-of alternative, such as `gmail.*|imap.*`, valid only in `requires` and
rejected in `tools` and `skills`), and an optional `max_tool_calls`; the body is
its instructions. The file starts with `---` front matter in which `name` and
`description` are required, `emoji` and `version` are display-only, and an
unknown key is an error. The folder name is the profile's ID: a lowercase
letter, then lowercase letters, digits or hyphens, 2–32 characters in all, and
`turing` is reserved. The templates are the reference format to copy. A fresh
install gets three, from `turing-backend/scripts/team-templates/`:

- 💻 **Dev** — `files.*`, `system.*` and `github.*`. GitHub calls leave the
  machine, so once GitHub is connected its card says it asks you before each
  task, and each task it is given waits for you to allow those tools or run
  without them.
- 📨 **Inbox** — `gmail.*`, `imap.*`, `m365.*`, `gcal.*`, `caldav.*`, and
  `slack.*`, requiring any one of them (`gmail.*|imap.*|m365.*|gcal.*|caldav.*|slack.*`).
  Until you connect at least one mail, calendar, or Slack workspace account, its
  card explains why it is unavailable; once any one of those providers is
  connected, enabled, and granted, Inbox becomes Active with that provider's
  tools under per-task egress consent (drafts and external writes require
  approval and never auto-send).
- 🔬 **Research** — memory search and read, `files.*`, skills, the time, and
  optional `web.*`, and asks for up to 12 tool calls per task (the worker's own
  per-run limit still applies). When `TURING_WEB_ENABLED=true`, web calls leave
  the machine, so its card lists `web.*` under per-task consent and each task
  waits for you to allow those tools or run without them.

`init.sh` copies them only on the first install, into a `team/` that has no
profiles yet, and leaves a `data/team-seeded` receipt beside the database. It
never rewrites an edited profile or brings back one you deleted — not even
after you delete them all — because your grants for them are still in the
database. To bring one back, copy its folder from `scripts/team-templates/`
into `team/`; it returns with the on/off setting and grant it had. If that grant
matches the template, no new review is asked for, so a profile that was on can
be Active again at once; otherwise it needs a new grant first. Dev and Research
require nothing, so on and granted they are Active whenever a worker that
speaks the team protocol serves their model and nothing else claims the name
`team` (below); Inbox requires any one of `caldav.*`, `gcal.*`, `gmail.*`,
`imap.*`, `m365.*`, or `slack.*`, so on and granted it shows Unavailable until
at least one resolves. Turning it off keeps the grant, so turning it on again
does not ask.

To forget one profile's setting and grant, stop the stack, back up
`data/turing.db`, and run
`DELETE FROM agent_profile_settings WHERE profile_id = '<id>';` in a SQLite
client. `data/` is the whole database — every conversation, approval, audit
entry and connection — so deleting it is a full reset (`scripts/reset.sh`), not
a way to forget grants. A reset leaves `team/` as it is: `init.sh` seeds again
only into an empty `team/`, and only when the receipt is gone. Deleting only the
receipt reseeds an empty `team/` with the database kept, so each default returns
with the setting and grant it had.

**Agents → Turing's team** lists every profile with its state: Active, Off,
Needs your grant, Unavailable (with the reasons) or Cannot be read (with the
parse error). Turning one on first shows what the grant covers — the model,
memory access, the tool patterns it asks for and those it requires, the tools
it would receive now and those it would not, its skills and its tool-call
limit — and the grant is
bound to that revision of what the file asks for. Change its model, tools,
skills, memory access, `requires` or `max_tool_calls` and the profile needs your
grant again; editing its name, emoji, description or instructions does not. A
grant sent for a revision that has since changed is refused and nothing is
recorded. A pattern that is only `*` is rejected, and a folder
without an `AGENT.md` is not a profile.

**Delegation is off by default, and experimental.** With
`TURING_AGENT_TEAM_ENABLED=true` (in `.env`, default `false`), each Turing turn
on a local model that a team-protocol worker can serve records the Active team,
only such a worker takes that turn, and Turing is offered `team.delegate`
(routed external-agent conversations stay off by default and may explicitly opt
into local-only specialist delegation and/or cross-session recall under
Conversation memory, bound into per-run remote egress consent with a local
continuation). A local specialist whose profile declares `team.ask` may also
broker bounded peer requests (`AGT-004`) to other active specialists without
Turing spending a relay model call, subject to cycle, depth, tree-budget, and
fail-closed private-to-egress flow-taint enforcement. A call to `team.delegate`
or `team.ask` queues the specialist's task in a hidden conversation that the
specialist then works on. Both tools are safe by default;
`McpRegistryService.UpdateToolPolicyByName` (server `team`) can make either
require approval or disable it.
When the turn and every task it delegated have finished, the results are added
to the conversation and Turing answers from them in a follow-up reply. Each
result is cut to `TURING_DELEGATION_RESULT_MAX_BYTES` (default 8192), and the
cut is marked. A turn that fails or that you cancel stops the tasks it started,
and a note in the conversation says whose work was stopped. In the app, each
task is a card under the turn that asked for it, with who is doing what,
orchestrator-authored step summary, granted tool scope, parent-to-child and
returned sandbox handoff artifacts, **Cancel** while it runs, **View work** to
read the specialist's conversation and `AUD-001` correlation IDs, and **Audit**
to jump straight to the filtered audit trail. A task's approval is decided on its card. The
results show as a collapsed "Results from the team" row, Turing's answer from
them is marked with who helped, and a note that work was stopped is a status
line. Reopening a conversation rebuilds the cards with the same plan, scopes,
handoff artifacts, and outcomes. A task whose specialist
would use a tool that leaves the machine, such as GitHub, waits on its card
until you decide for that task alone: **Allow…** shows where its tool calls may
go and what may leave, as a send's consent does, and **Run without** runs it
with its local tools — or, when the specialist requires those tools, **Decline**
stops it. Turing's own consent never carries over to a task.
Profiles can be turned on and granted either way.

The name `team` belongs to Turing's delegation tool, `team.delegate`. Registering
or importing an MCP server named `team` (in any letter case) is refused, and so
is a third-party tool whose name starts with `team.`. An install that registered
one earlier keeps it, but while it exists no profile can be Active: every
profile that can be read lists the reason first (one that would otherwise be
Active is Unavailable), a profile that cannot be read still shows only its
parse error, and the MCP settings show the same reason on that server: "Delegation is off: an MCP server named `team` exists. Remove it and
register it under another name." or "Delegation is off: `<server>` provides a
tool named `<tool>`." A server named `team` also stops being offered or called.
Remove it, or that tool, and the next worker registration restores the name. See the [orchestrator and team design](docs/superpowers/specs/2026-10-03-turing-orchestrator-agent-team-design.md).

## Requirements

- Docker and Docker Compose
- Go 1.26+ — all three modules (root, `turing-backend/mcp-files` and
  `turing-backend/mcp-system`) declare `go 1.26.0`, so 1.26 is the floor for
  building every module with one toolchain
- Flutter 3.47 or newer, which bundles Dart 3.13: the app-declared Dart SDK constraint is `^3.13.0`
  with `flutter: ">=3.47.0"` in `turing-client/turing_app/pubspec.yaml`, the floor of
  [`material_ui`](https://pub.dev/packages/material_ui). The app's widgets come
  from that package because Flutter 3.50 deprecated `package:flutter/material.dart`.
  CI tracks the `stable` channel rather than pinning a Flutter version.
- A local inference engine on the host: Ollama for the default path, DS4
  (`TURING_LOCAL_ENGINE=ds4`), or any OpenAI-compatible server on the same
  machine (llama.cpp's `llama-server`, LM Studio, Lemonade, vLLM) with
  `TURING_LOCAL_ENGINE=openai`. Multiple local engines (such as DS4 and Ollama)
  can run concurrently via `TURING_DS4_*` / `TURING_OLLAMA_*` and be selected
  per conversation without remote-egress consent.
- A non-root host account for backend initialization and Compose launches

By default, containers reach Ollama at `http://host.docker.internal:11434`.
Under the shipped Compose topology, `localhost` and loopback IPs in an engine
URL name the runtime container, not the host. Use `host.docker.internal` for
an engine running on the host; `./turing status` rejects loopback engine URLs
rather than claiming the containers can reach them.
On Linux, `host.docker.internal` is the Docker bridge's gateway, so the
engine must listen there, not only on `127.0.0.1`; avoid `0.0.0.0` on a
shared network. In the app, **Providers** lists **Local Model Providers**
(DS4, Ollama, local OpenAI-compatible), **Cloud Model Providers** (Anthropic,
OpenAI, Google Gemini, xAI, Other), and opt-in **Cloud Agent Providers
(Harnesses)**; **Settings** picks the default provider across available local
engines (`Local · runs on this machine` / `Local · <engine>`) and the
OpenAI-compatible cloud fallback; and each conversation's route bar switches
per conversation between local engines (`Turing (<engine>) — this conversation
stays on your machine`), Cloud Model Providers, and enabled Cloud Agent
Harnesses. `./turing engine detect` shows which engine suits your machine and
which are answering; [Local inference engines](docs/architecture/local-engines.md)
has the recommendation table, the Linux networking, and what
`./turing engine check [--engine ollama|ds4|openai|all]` proves.

## Install and run

Clone the repository and run the guided setup:

```bash
git clone https://github.com/mcasillas17/TuringAgent.git
cd TuringAgent/turing-backend
./turing setup
```

`./turing setup` provisions with `./scripts/init.sh`, builds the images, asks
which local engine and model to use (it shows what answers on your machine and
what Turing recommends for it), optionally a remote model and the agent team,
checks and saves your choices, starts Turing, proves the engine works, and shows
how the app connects. Run it again to change those choices; it never
regenerates a secret. See [the `turing` command](#the-turing-command).

Provisioning is `scripts/init.sh`, which you can also run by itself (it is
non-interactive and writes no engine choice). `init.sh` rejects root execution, creates `turing-backend/.env`, generates local
bearer tokens, records the current non-root UID/GID for bind-mounted storage,
creates `data/`, `skills/`, `mcp/`, `team/` (seeding Dev, Inbox and Research
on the first install only), a real (non-symlink) `sandbox/`, and the
memory vault `memory/` with its `inbox/` and `beliefs/` folders and an active
starter `persona.md`, pinned into every run exactly as written (written only
when that file is absent — an existing `persona.md` or `profile.md` is
secured to `0600` and never rewritten), and
prints the Flutter client API key. It fails rather than changing ownership or
permissions when existing sandbox content is inaccessible. Do not commit `.env`.

After setup, operate the backend with the `turing` command in `turing-backend/`:

```bash
./turing doctor       # first-run local-readiness preflight (Docker/Colima, Compose v2, .env, bind dirs, engine & model)
./turing start        # build the images the first time, start Turing, and wait until it is healthy
./turing status       # one-screen health report; exits 1 when a check fails
./turing connect      # the backend URL and the key the app asks for
./turing config       # change settings from a menu, without editing .env
./turing engine check # prove the local engine works for Turing, from inside the runtime
```

`./turing start` builds and runs the orchestrator, agent runtime, and MCP servers through
Docker Compose. Compose publishes the public gRPC API on `127.0.0.1` only;
its host port defaults to `3000` and can be changed with
`ORCHESTRATOR_PUBLIC_PORT`. The orchestrator listens on all interfaces inside
its container; the host restriction comes from Compose's port publication,
not an in-process loopback check.

`./scripts/dev.sh` is kept as the foreground development loop: it runs
`init.sh`, then builds the stack and runs it in your terminal with its log
output. Use `./turing` to run Turing in the background.

The supported local setup runs on that same host. A LAN/Tailscale client URL
alone does not expose the loopback service. `SEC-001` (per-device Ed25519
identity and opt-in public TLS/mTLS) and `MOB-001` (Android/iOS `dev.turingagent.app`
packaging with release `INTERNET`, TLS-by-default ATS/network security config,
custom CA/SHA-256 pinning, on-device Ed25519 pairing/rotation/revocation UX,
and resume resync) are shipped, along with the standalone opaque-envelope blind
relay (`cmd/turing-relay` `serve` + `edge-proxy`), the opt-in outbound-only
orchestrator blind-relay hub bridge (`TURING_BLIND_RELAY_ENABLED`), and the
native pure-Dart Flutter blind-relay client transport (Settings → **Private
relay (MOB-002)**, with zero relay plaintext custody and visible outage/revoked
banners), while Compose stays loopback-only by default, debug-signed split-per-ABI AOT
Android sideload APK pre-releases ship via
`.github/workflows/android-debug-apk.yml`, and Android release signing keys, iOS CI builds, and manual physical-device sign-off remain
separate. See the
[Flutter deployment limits](turing-client/turing_app/README.md#run-locally);
do not widen the host publication or add a public tunnel as a shortcut.

Use `./turing` or the repository scripts rather than invoking this Compose file directly.
`scripts/compose.sh` validates and injects the current non-root host UID/GID;
this prevents stale `.env` values or exported `HOST_UID`/`HOST_GID` variables
from selecting the identity used for the data, skills, memory, team, and sandbox
bind mounts, and it refuses to launch when one of those host directories is a
symlink, is missing, or is not mode 0700. All backend services otherwise run
with read-only roots, no Linux capabilities, and `no-new-privileges`; only
`/app/data`, `/skills`, `/memory`, and `/sandbox` are writable, and `/memory` is
mounted into the orchestrator alone. `/team` is mounted into the orchestrator
alone as well, read-only: profiles are edited on the host, never by Turing.

`/memory` is a path inside that container, so the Memory page does not show it.
`scripts/init.sh` writes the host directory the vault is bound from into `.env`
as `MEMORY_DISPLAY_ROOT` — as a single-quoted literal, so a checkout path
containing `$`, `#`, a space or an apostrophe reaches the stack as the path that
is actually on disk — Compose passes it to the orchestrator, and that is the
folder the app names as the one to open in Obsidian. It is display only: every
read, write and confinement check still goes through `MEMORY_ROOT`.

`scripts/compose.sh` refuses to start or resolve services when that value is
missing, empty or not a clean absolute path, and says to run `init.sh`. The
compose file itself only passes it through: a required interpolation there would
be evaluated on `down`, `stop` and `rm` too, and teardown has to work on the
broken install it is being run to fix — including the `down --remove-orphans`
that `scripts/reset.sh` runs before it deletes local data.

Then, from the repository root, run the Flutter app on the machine that runs
Turing (in another terminal if you started the stack with `./scripts/dev.sh`):

```bash
cd turing-client/turing_app
flutter pub get
flutter run -d macos
```

On first launch, enter:

- **Backend URL:** `http://localhost:3000`
- **API key:** the `Flutter client API key` printed by `./scripts/init.sh` (which
  `./turing setup` runs); `./turing connect` shows it again at any time

The sandboxed macOS builds include the outbound-network entitlement required to
reach the local backend.

### Linux desktop client

On a Linux server, run the Linux desktop app on the server itself: until device
pairing (SEC-001) ships, Turing accepts the app only from the machine it runs
on, so a Mac or phone cannot reach a headless server. Use `-d linux` instead of
`-d macos`:

```bash
cd turing-client/turing_app
flutter pub get
flutter run -d linux
```

- **To build:** Flutter's Linux toolchain, plus the development packages
  `clang cmake ninja-build pkg-config libgtk-3-dev libsecret-1-dev`. On Debian
  or Ubuntu:
  `sudo apt-get install -y clang cmake ninja-build pkg-config libgtk-3-dev libsecret-1-dev`.
  `libsecret-1-dev` is what `flutter_secure_storage` links against, and CI
  builds the Linux app with these explicitly installed packages and the
  runner's existing compiler/runtime libraries.
- **To run:** a Secret Service keyring, for example `gnome-keyring`, running
  and unlocked in the desktop session, because `flutter_secure_storage` keeps
  the API key there. Without one, the app cannot save its key.

`flutter run -d linux` needs a graphical session on the server. The CI job
builds the app but does not launch it.

### The `turing` command

`./turing` builds a small Go program each time it runs (it needs Go 1.26+, and
Go's build cache keeps later runs quick). It refuses to run as root, because
the files it manages belong to the account that ran `init.sh`. Symlink it onto
your `PATH` to run it from anywhere. `./turing help` prints the full usage.

| Command | What it does |
|---|---|
| `./turing setup [--yes] [--engine ollama\|ds4\|openai] [--url URL] [--model M] [--label L] [--remote-url URL] [--remote-model M] [--remote-key-stdin] [--team on\|off]` | Sets Turing up, or goes through its main choices again, as described below. |
| `./turing start [--build]` | Starts Turing and waits until it is healthy. `--build` rebuilds the images first; run it after pulling a new version. Before you pull, `./turing stop` and copy `data/turing.db*`: that copy is your pre-upgrade backup, because a version's migrations cannot be undone and an older build refuses the database they changed. |
| `./turing stop` | Stops Turing. It stays stopped after a reboot. |
| `./turing restart [--build] [--yes]` | Stops, then starts. This ends a reply in progress, so it asks first. |
| `./turing logs [service] [-f]` | Shows a service's recent log; `-f` follows it. The service is `orchestrator`, `runtime`, `files` or `system`; the default is all four. |
| `./turing status` | One-screen health report, including primary (`Engine`) and configured secondary (`Engine (<engine>)`) local engines plus a secret-free `Harnesses` line. It never prints a secret, and exits 1 when a check fails. |
| `./turing doctor` | First-run local-readiness preflight checking Docker/Colima, Compose v2, `.env` permissions/keys, bind-source directory hygiene, and local inference engine & model pull status, printing copy-pasteable fix commands and exiting 1 when action is needed (never opens SQLite). |
| `./turing connect [--rotate-key] [--yes]` | Shows the backend URL and the key for the app. `--rotate-key` makes a new key and, when you agree, applies it by restarting the orchestrator. `scripts/rotate-client-key.sh` now calls this. |
| `./turing config` | Changes settings from a menu, at a terminal. |
| `./turing config show`, `get KEY` | Lists the settings you can change, or prints one. A secret shows only as set or not set, and is never printed. |
| `./turing config set KEY [VALUE]`, `unset KEY` | Changes one setting, as described below. `--no-apply` saves without restarting, and `--yes` answers the questions. `KEY` may be `TURING_AGENT_API_KEYS.<name>` for one agent's key. |
| `./turing engine detect [--url URL]` | Shows this machine's memory and GPU, the local model engines that answer on it, and the one Turing recommends. It changes nothing. `--url` also asks that address; `localhost` and `127.0.0.1` become `host.docker.internal`, which is how the containers name this machine. |
| `./turing engine use <ollama\|ds4\|openai> [--url URL] [--model M] [--context N] [--label L] [--api-key-stdin] [--yes] [--no-apply]` | Points Turing at a local engine, saved and applied as `config set` does, then runs `engine check`. `openai` needs `--url` and `--model`, while `ollama` and `ds4` use defaults when omitted. The engine's API key is never taken on the command line: `--api-key-stdin` reads it from standard input, or asks with typing hidden at a terminal. |
| `./turing engine check [--engine ollama\|ds4\|openai\|all]` | Proves a configured local engine works for Turing from inside the runtime (`TURING_CHECK_ENGINE_ID`): it answers, lists the model, streams a reply and calls a tool. `--engine` targets one configured engine or `all` configured engines (default is the primary local engine). |
| `./turing harness detect [--json]` | Discovers installed external agent harness CLIs (`claude`, `codex`, `copilot`, `antigravity`) on this machine without executing them and prints example `TURING_HARNESS_PROFILES_JSON` configuration. |
| `./turing harness status` | Shows external agent harness routing state (`Routing:`), validates configured profiles (`Profiles:`) and loopback MCP bridge settings (`MCP bridge:`) without printing secrets, and cross-references installed host CLIs (`Host CLIs:`) on `PATH`. |
| `./turing export --out PATH [--session ID] [--no-sessions] [--no-memory] [--include-inbox]` | Streams allowlisted active chat sessions, user/assistant messages, and confined memory vault files to a private (0600) open JSONL file without credentials, tokens, or approval identifiers. |
| `./turing backup [create\|list\|verify [BACKUP]]` | Creates a WAL-aware verified backup under `data/backups/`, lists managed backups offline, or verifies a backup directory read-only. |
| `./turing restore <BACKUP> [--yes]` | Verifies a managed backup and atomically restores `data/turing.db` while Turing is stopped, saving any existing database aside first. |
| `./turing rehearse [--backup PATH] [--image IMAGE]` | Rehearses migrations and database invariants on a restored backup copy inside an isolated, network-less one-off orchestrator container (`check-database`) with no access to live data or skills. |
| `./turing eval [--deterministic] [--live] [--concurrency-kv] [--model M] [--vision-model M] [--engine ollama\|openai] [--url URL] [--levels 1,2,4] [--out PATH]` | Runs Turing's `EVAL-001` / `AGT-000` deterministic, live-model, vision-modality, and parallel multi-slot KV-cache graduation suites via `go test` without opening the live database, writing an optional mode `0600` JSON or Markdown graduation report. |

`turing config` is how settings are changed without editing `.env`:

- **A secret is never taken on the command line**, where it would reach shell
  history and the process list. It is asked for with typing hidden, or read
  from standard input with `--stdin`.
- **Each change is checked first.** The orchestrator and the agent runtime
  each run their own `check-config` on the new value, the way startup would
  load it, and `.env` is written only after both accept it. A refusal names the
  setting and nothing is saved.
- **Applying a change recreates the containers it affects** and waits for them
  to be healthy. If they do not come up, it offers to restore the previous
  settings and apply them again.
- **A key stays with its server.** A change that points the local engine or
  the remote model at another server, without giving a key for it, removes the
  saved key, so it is never sent there, and says which command sets a new one.
  Ollama takes no key, so switching the local engine to Ollama removes a saved
  engine key without that notice. The same address written another way, such
  as `localhost` for `host.docker.internal`, is the same server.

The command never opens the database. It talks to the orchestrator only as a
client, for its health check.

`./turing setup` and `./turing engine` follow the same rules:

- **`setup` provisions, asks, saves, starts and proves.** It runs
  `./scripts/init.sh` (a rerun fills in only what is missing, so no secret is
  regenerated), builds the images, shows what answers on this machine and what
  Turing recommends, asks for the local engine and its model, a remote model
  and the agent team (experimental), saves them after a check by both services
  and a confirmation, starts Turing, runs `engine check`, and shows the backend
  URL and key. On a rerun the current choices are the defaults.
- **Nothing blocks without a person.** `--yes` asks nothing: the flags win, a
  rerun keeps every current choice, and a first run takes the recommended
  engine only when it is the one engine answering and its model is clear;
  otherwise it keeps Ollama with `qwen2.5:7b` and prints the command that
  switches. Without a terminal and without `--yes`, `setup` exits 2. The remote
  model's key is read with typing hidden, or with `--remote-key-stdin`.
- **`engine check` is the only check that uses the network, and only to reach
  the configured local engine(s).** The runtime's `check-engine` runs four
  steps in a one-off runtime container (reachable, model present, streaming,
  tool calling), sends a fixed prompt and no user data, and never contacts the
  orchestrator. Pass `--engine ollama|ds4|openai|all` (setting
  `TURING_CHECK_ENGINE_ID`) to target a specific configured local engine or
  every configured local engine. `check-config` makes no request at all. Its
  steps and what each failure means are in
  [Local inference engines](docs/architecture/local-engines.md).
- **Exit codes:** 0 on success, 1 on a failure or a refusal, 2 for a usage
  error.

This version does not reach the server from another machine: until SEC-001, the
app runs on the machine that runs Turing, and `./turing connect` run over SSH
says so.

## Verify the stack

Run the backend smoke test:

```bash
cd turing-backend
./scripts/smoke-grpc.sh
```

To verify that a real Ollama model chooses `system.time` from a natural-language
prompt and uses its result, run the on-demand live check:

```bash
cd turing-backend
TURING_VERIFY_MODEL=qwen2.5:7b TURING_VERIFY_ATTEMPTS=3 ./scripts/verify-tool-loop.sh
```

The live check prints `PASS`, `FAIL`, or `INCONCLUSIVE`. Exit code `0` means
`system.time` completed and the later final answer reflected the returned UTC
timestamp in post-tool output using ISO, clock, or Unix epoch form. Exit code
`1` means that exercised
lifecycle was broken; this includes a timeout after `system.time` starts. Exit
code `2` means the proof could not exercise that lifecycle, including
unavailable Ollama or model, setup failure, a pre-tool timeout, a different tool
choice, no tool choice, or an answer that could not be correlated to the
returned time.
Set `TURING_VERIFY_OLLAMA_URL` when Ollama is exposed at a non-default host URL.
The wrapper maps localhost to `host.docker.internal` for Compose; set
`TURING_VERIFY_OLLAMA_CONTAINER_URL` only when containers need a different URL.
Recoverable model-generated tool arguments are retried within the same run and
remain inconclusive unless a later `system.time` call succeeds. Explicit model
provider failures and output/tool-call guardrails are also inconclusive rather
than loop failures. This non-deterministic check is intentionally not run in CI.

![Live macOS system.time tool card and final answer](docs/assets/live-tool-loop-verification.png)

`CLAUDE.md` documents the contributor verification matrix. The commands below
also include Go vet and the explicit `.github/workflows` suite used locally
and in CI (see `.github/workflows/ci.yml`).

Run developer checks from the repository root:

```bash
(cd turing-backend/mcp-files && go mod download)
(cd turing-backend/mcp-system && go mod download)
go test -tags sqlite_fts5 -race ./... -count=1
go test -tags sqlite_fts5 ./.github/workflows -count=1
go vet -tags sqlite_fts5 ./...
go build -tags sqlite_fts5 ./...
(cd turing-backend/mcp-files && go test -race ./... -count=1 && go vet ./... && go build ./cmd/server)
(cd turing-backend/mcp-files && go test -tags sqlite_fts5 -race ./cmd/server -run TestReal -count=1)
(cd turing-backend/mcp-system && go test -race ./... -count=1 && go vet ./... && go build ./...)
(cd turing-client/turing_app && flutter analyze && flutter test)
```

TUR-019 already enforces protobuf compatibility in CI with
`tools/proto/breaking.sh`; `tools/proto/check.sh` separately checks deterministic
Go and Dart generation. See the [pinned toolchain guide](tools/proto/README.md).
The [documentation guard](tools/docs/README.md) covers explicit status claims
and tool versions; it does not replace the behavioral suites.

For deterministic recall evaluation without running the stack or a model:

```bash
go test -tags sqlite_fts5 ./turing-backend/recall/eval -count=1
```

The [recall evaluation guide](turing-backend/recall/eval/README.md) documents
the synthetic corpus, stage-specific metrics, baseline updates and separate
latency benchmarks. The existing root CI race suite includes its regression
gates. Search hits, runtime-selected excerpts and evidence in the final budgeted
request are measured separately; this does not evaluate generated answers.

## Configuration

Backend configuration lives in `turing-backend/.env`, copied from `turing-backend/.env.example`.
`./turing config` changes a setting without editing that file by hand, and
checks it with the services before saving it (see [the `turing` command](#the-turing-command)).

To check a change you made by hand before starting the stack, run each service's own check
from `turing-backend/`:

```bash
./scripts/compose.sh run --rm --no-deps turing-orchestrator check-config
./scripts/compose.sh run --rm --no-deps turing-agent-runtime-general check-config
```

Each check loads the configuration the way startup does, then stops: it opens
no database or file and contacts nothing. It exits non-zero and names the
setting it refuses. Deprecated names are reported as warnings. It needs images
built from this version or later, because an older image ignores the argument
and starts the service, so rebuild first (`./scripts/compose.sh build`). An
image that can check carries the `org.turing.checks` label.

Common values:

| Variable | Purpose |
|---|---|
| `TURING_CLIENT_API_KEY` | Bearer token for Flutter and other public gRPC clients |
| `TURING_RUNTIME_TOKEN` | Bearer token for the agent runtime's internal gRPC calls (claim jobs, read session history, poll/consume approvals) |
| `TURING_APPROVAL_CONSUMER_TOKEN` | Bearer token for mcp-files' internal gRPC calls; authorized for `ApprovalService.ConsumeApproval`, `FinalizeSandboxArtifact`, and `CheckSessionCapability`, never the runtime's methods |
| `TURING_APPROVAL_JWT_SECRET` | HS256 secret for argument/preview-bound approval tokens and domain-separated private preview capabilities |
| `MCP_FILES_BASE_URL` | Internal bundled file-server endpoint; also used for private preview reads without the normal file-tool bearer |
| `TURING_EGRESS_SIGNING_SECRET` | Orchestrator-only key for short-lived, one-time remote-egress disclosure challenges |
| `TURING_CURSOR_HMAC_SECRET` | Orchestrator-only 32-byte hex key authenticating opaque session cursors; rotation invalidates outstanding cursors |
| Approval-consumer scope | `ApprovalService.ConsumeApproval`, `FinalizeSandboxArtifact`, and `CheckSessionCapability`; never runtime-only methods |
| `TURING_APPROVAL_TIMEOUT_MS` / `TURING_APPROVAL_WAIT_TIMEOUT_MS` | Approval lifetime and the longer runtime observation bound (defaults: 65s / 71s) |
| `TURING_TOOL_TIMEOUT_MS` / `TURING_TOOL_TOTAL_TIMEOUT_MS` | Per-request MCP timeout and whole-tool lifecycle timeout (defaults: 30s / 180s) |
| `TURING_QUEUE_NO_WORKER_TIMEOUT_MS` / `TURING_QUEUE_MAX_WAIT_MS` | How long an already-accepted message may sit in the queue: while nothing connected can run it (default 15m), and in total across requeues (default 12h). Either may be `0` to switch that bound off — except the total while `TURING_AGENT_TEAM_ENABLED` is true or a delegated task still waits for your consent, since it is what ends one left unanswered. These bound waiting only — they are not the model, approval, lease or retry timeouts, and a message that never started has consumed none of those. Deadlines are noticed on `TURING_JOB_REAPER_INTERVAL_MS`, and setting that to `0` turns both bounds off whatever these say (also refused while delegation is on or a task waits for your consent). See [bounded queue waiting](docs/architecture/queue-wait.md) |
| `TURING_QUEUE_TIMEOUT_POLICY` | What happens when a queue bound is reached: `fail` (default) or `cancel`. Both are final; there is no paused state to resume from |
| `HOST_UID` / `HOST_GID` | Current canonical non-root host IDs, managed by `init.sh` and overridden safely by `scripts/compose.sh` at launch |
| `ORCHESTRATOR_GRPC_ADDR` | Internal orchestrator gRPC address, usually `turing-orchestrator:3001` |
| `TURING_LOCAL_ENGINE` | The primary local route's engine: `ollama` (default), `ds4`, or `openai`, for any OpenAI-compatible server on this machine. Inference alone needs no remote-egress consent; enabled remote MCP, connected-account, or web tools still make each send ask. Any other engine value stops startup |
| `TURING_WEB_ENABLED` / `TURING_WEB_SEARCH_PROVIDER` / `TURING_WEB_SEARCH_ENDPOINT` / `TURING_WEB_SEARCH_API_KEY` | Orchestrator-owned `web.fetch` and `web.search` tools (default off; reserved pseudo-server name `web`). `web.fetch` enforces HTTPS-only, public-IP SSRF checks on every hop, domain allow/deny rules (`TURING_WEB_ALLOWED_DOMAINS`, `TURING_WEB_DENIED_DOMAINS`), size/timeout caps (`TURING_WEB_MAX_RESPONSE_BYTES`, `TURING_WEB_TIMEOUT_MS`), HTML sanitization, and per-call untrusted framing (`WEB_FETCH`). `web.search` supports `brave`, `tavily`, or `generic` HTTPS providers with credentials kept strictly in the orchestrator and redacted from outputs. Both default to `approval_required` (changeable via `UpdateToolPolicyByName`) and require per-run or per-delegation remote-egress consent |
| `TURING_LOCAL_ENGINE_URL` / `TURING_LOCAL_MODEL` | The primary engine's address and local model. The URL must use localhost, `host.docker.internal`, or a loopback IP literal; anything else is refused rather than treated as local. Defaults to `http://host.docker.internal:11434` / `qwen2.5:7b` for `ollama` and `http://host.docker.internal:8000/v1` / `deepseek-chat` for `ds4`; required for `openai`. Replaces `OLLAMA_BASE_URL` / `OLLAMA_MODEL`, which still work while the new key is empty and are logged as deprecated |
| `TURING_LOCAL_ENGINE_API_KEY` / `TURING_LOCAL_ENGINE_LABEL` | A bearer value for a server that wants one (`ds4` or `openai` only; refused for `ollama`), and the engine's display name, such as `ds4` (default `Ollama`, `ds4`, or `OpenAI-compatible`; 1–64 printable bytes). The label is shown in the app and never routed on |
| `TURING_DS4_*` / `TURING_OLLAMA_*` | Optional concurrent secondary local engines alongside the primary engine (`TURING_DS4_URL`, `TURING_DS4_MODEL`, `TURING_DS4_API_KEY`, context/output/vision overrides; or `TURING_OLLAMA_URL`, `TURING_OLLAMA_MODEL`, context/output/vision overrides). Selectable per conversation with zero remote-egress consent and checked via `./turing status` and `./turing engine check --engine <id\|all>` |
| `TURING_AGENT_HARNESS_ENABLED` / `TURING_HARNESS_PROFILES_JSON` / `TURING_HARNESS_MCP_BRIDGE_{URL,TOKEN,ALLOWED_TOOLS}` | Opt-in external agent harnesses (default `false`; orchestrator-only flag, runtime/host-worker-only profile allowlist). Optional local Turing MCP bridge on both `agent-runtime-go` and `cmd/turing-harness-worker` requires all three `TURING_HARNESS_MCP_BRIDGE_*` variables whenever any one is set (use `http://host.docker.internal:<port>/...` for the Compose runtime or `http://127.0.0.1:<port>/...` for the host worker, plus a non-empty bearer token and explicit comma-separated tool allowlist) and fails closed if partial or invalid. Inspect with `./turing harness status` and see [External agent harness providers](docs/architecture/agent-harnesses.md) |
| `OLLAMA_KEEP_ALIVE` | How long Ollama holds the model in memory after a reply (default `2m`). Accepts a duration (`30s`, `2m`) or whole seconds (`-1` = forever); integer spellings are canonicalized before JSON encoding. Sent per request, so it does not depend on Ollama's own env var. Keep it above `TURING_APPROVAL_WAIT_TIMEOUT_MS` or the model unloads mid-run |
| `TURING_LOCAL_CONTEXT_WINDOW_TOKENS` | Local context cap and advertised routing ceiling (default `32768`; replaces `OLLAMA_CONTEXT_WINDOW_TOKENS`). Must be `1`–`16777216`; invalid values fail startup. On Ollama every request sends an explicit `options.num_ctx` rounded up to a stable power-of-two bucket covering admitted prompt bytes plus output reserve, never above this cap. Small requests avoid the maximum allocation, nearby turns reuse the same runner, and the runtime never relies on the host default. For an OpenAI-compatible engine keep it at or below the context the server was started with |
| `TURING_LOCAL_MAX_OUTPUT_TOKENS` | Answer reservation inside the local window (default `2048`; replaces `OLLAMA_MAX_OUTPUT_TOKENS`). Must be positive and smaller than the window; sent as Ollama's `options.num_predict` or an OpenAI-compatible engine's `max_tokens`. A `length` stop emits a durable run notice |
| `OPENAI_BASE_URL` / `OPENAI_API_KEY` / `OPENAI_MODEL` | Optional OpenAI-compatible model configuration. A keyed non-loopback URL must use HTTPS; plaintext is limited to exact localhost/loopback IP development endpoints, and redirects are refused |
| `OPENAI_CONTEXT_WINDOW_TOKENS` | Local window and advertised routing ceiling for OpenAI-compatible models and routed external agents (default `32768`, same validation). Match it to the configured model; it is enforced locally and is not sent as Ollama's `num_ctx` |
| `OPENAI_MAX_OUTPUT_TOKENS` | Answer reservation for OpenAI-compatible requests (default `2048`); sent as `max_completion_tokens` for o1/o3/o4 and GPT-5 model families, and `max_tokens` otherwise. A `length` stop emits the same durable notice |

### Context budgeting

Before every model dispatch, the runtime measures the exact provider-specific JSON request. Without provider tokenizers, it conservatively treats each serialized UTF-8 byte as an upper bound of one prompt token, then requires that upper bound plus the configured output reservation fit the context window. This is intentionally not exact tokenizer usage or billable provider usage; Turing does not currently discover model capabilities.

The runtime always keeps mandatory skill context (legacy attached bodies and explicitly invoked file-skill bodies), the current user turn, and every assistant tool-call/result message and correlation ID. A bounded enabled-skill metadata index is included when it fits; if any enabled metadata cannot fit, the runtime emits a durable omission notice instead of hiding the loss. If a result body is too large, its whole content is replaced by an explicit JSON omission marker; the protocol message itself is never dropped or split. The runtime then admits a stable prefix of whole optional tool definitions (definitions referenced by live protocol are mandatory), the whole recall block, and a contiguous suffix of newest complete history turns.

Recall search runs once per agent run; each term uses separate bounded earlier-session and current-session searches so a busy current session cannot crowd earlier matches out of the result page. Earlier-session matches receive excerpt slots first, then omitted current-session history can use the remaining capacity. Cached hits are re-ranked against each dispatch's budget-admitted request rather than re-querying unchanged terms across tool iterations. The cache retains one recall-budget-bounded payload per unique message plus lightweight per-term references, so overlapping search pages do not retain duplicate full messages. Fetched history and the live user turn carry message IDs into budgeting, so current-session deduplication suppresses exact admitted rows; occurrence counts are only a defensive fallback for ID-less callers. Admitting one of two identical turns therefore does not erase an older omitted row even when the newer row is absent from the search page. If adding recall changes the admitted history suffix, the runtime allows up to three ranking/budget passes under one two-second deadline; one broad fallback then prefers a possible duplicate over silently losing a current-session turn from both history and recall.

Each changed omission set is persisted as an `agent.run.step` notice and rendered inline during the live run. Historical nonterminal run notices are currently suppressed by the client replay watermark because messages do not carry an event/message interleaving key; the run's authoritative terminal or recovery state still reopens from message history. If even the current turn, skills, required schemas, tool protocol, and minimal result markers cannot fit, the run fails with `context_budget_exceeded`; for a newly requested tool chain, that feasibility check occurs before any tool side effect.

When a provider stops because it reaches the configured output reservation, the partial answer remains successful but a durable `agent.run.step` notice names the matching output setting. The notice is emitted before a final completion or before executing a complete tool call from that length-limited turn. If an OpenAI-compatible stream reaches `length` with an unfinished tool fragment, the fragment is discarded and never executed.

Focused verification:

```bash
go test -tags sqlite_fts5 ./turing-backend/agent-runtime-go/internal/config ./turing-backend/agent-runtime-go/internal/llm ./turing-backend/agent-runtime-go/internal/agent ./turing-backend/orchestrator-go/internal/service/runtime ./turing-backend/tests -count=1
```

### Legacy skill recovery cleanup

An upgrade through migration 0011 exports old database-backed skills into
`turing-backend/skills/imported/` and retains a recovery copy in SQLite.
TuringAgent re-exports that copy on startup but never deletes nonempty recovery
rows automatically, because SQLite and the filesystem cannot commit atomically.

To remove the recovery copy, stop the orchestrator, back up the configured
database (the Compose default is `turing-backend/data/turing.db`), and verify
every row returned by
`SELECT id FROM legacy_skill_export_recovery ORDER BY id;`. An ID matching
`^[A-Za-z0-9][A-Za-z0-9._-]*$` (except `.` and `..`) maps directly to
`skills/imported/<id>/SKILL.md`. Every other ID maps to
`skills/imported/skill-<hash>/SKILL.md`, where `<hash>` is the first 16 lowercase
hex characters of SHA-256 over the ID's exact UTF-8 bytes. While the
orchestrator remains stopped, use a SQLite client to run
`DROP TABLE legacy_skill_export_recovery;`, then restart.

### Optional local editor adapter (`ACP-001`)

Compatible editors (VS Code, Zed, Neovim) can connect over stdio JSON-RPC 2.0
using the opt-in standalone adapter `turing-backend/cmd/turing-acp`:

```bash
go build -o ./turing-acp ./turing-backend/cmd/turing-acp
./turing-acp --env-file turing-backend/.env
```

`turing-acp` speaks strictly to Turing's loopback gRPC API (`127.0.0.1`,
`::1`, or `localhost`), authenticates with `TURING_ACP_TOKEN` (including a
`SEC-001` scoped device token), `TURING_CLIENT_API_KEY`, `--token-file`, or
`--env-file`, and never imports SQLite or widens workspace roots, MCP servers,
approvals, or `TUR-003` remote egress disclosure. On remote-egress challenges
(`-32010`), `turing-acp` projects `externalAgentId` for Cloud Model Providers
and all 7 harness identity, governance, bridge, and ephemeral-session fields
(`agentHarnessId`, `agentHarnessVendor`, `agentHarnessTransport`,
`agentHarnessProfileId`, `agentHarnessGovernanceMode`,
`agentHarnessEphemeralSession`, `agentHarnessMcpBridgeEnabled`) for Cloud Agent
Harnesses alongside the core challenge, destination, `dataCategories`, and
`selectedTools` fields (per-item memory, skill, MCP, integration, web, webhook,
A2A, and attachment details are surfaced only via `dataCategories`). Closing
the editor tears down only the local stream subscription without cancelling
durable runs.

## Troubleshooting

- **Backend is not reachable:** run `./turing doctor` (for local prerequisites: Docker/Colima, Compose v2, `.env`, bind-source directories, engine/model) or `./turing status`, which names the check that fails; `./turing logs` shows a service's recent log. Otherwise check that Docker Compose is running and port `3000` is free.
- **The orchestrator refuses its database** (`./turing logs orchestrator` shows `database refused`): a newer Turing build, or a development branch with a migration this build lacks, migrated it, or it holds tables beside a missing or empty `schema_migrations` ledger. The refusal changes no table or row, and there is no override. Restore the backup taken before the upgrade (for a development branch, the one taken before applying its migrations), recreate a disposable development database (stop the stack and move `turing-backend/data/turing.db*` aside), or run the matching newer build. Deleting a `schema_migrations` row does not undo a migration.
- **Authentication fails:** confirm the Flutter API key matches `TURING_CLIENT_API_KEY` in `turing-backend/.env`; `./turing connect` shows it. If you changed the key but did not restart, `./turing restart` makes the orchestrator use it.
- **No model response:** run `./turing engine check`, which names the step that fails (the engine does not answer, the model is not there, it does not stream, or it does not call tools) and what to change. `./turing engine detect` shows which engines answer on this machine.
- **Remote send is refused:** confirm the per-run disclosure in the client. If
  configuration fails at startup, use HTTPS for keyed non-loopback
  `OPENAI_BASE_URL` values; `host.docker.internal` is not a plaintext keyed
  exception. Existing external-agent endpoints saved with plaintext
  `host.docker.internal` must be changed to HTTPS or an exact localhost/loopback
  IP endpoint before they can be used again.
- **Upgrade reports missing `TURING_EGRESS_SIGNING_SECRET`:** rerun
  `turing-backend/scripts/init.sh`. It preserves populated values and adds the
  new orchestrator-only signing key to the existing `.env`.
- **Run fails with `context_budget_exceeded`:** the current user turn, attached skills, required schemas, or minimal live tool protocol cannot fit alongside the output reservation. Increase the matching provider window only when the selected model supports it, or lower its output reservation; Turing will not split protocol to force a request through.
- **Smoke test times out:** inspect the `turing-orchestrator` and `turing-agent-runtime-general` container logs.
- **Initialization refuses root:** run it from the non-root host account that owns the checkout and sandbox; do not use `sudo`.
- **Initialization reports legacy sandbox content:** restore ownership and owner read/write access (plus directory traversal) outside the script, or move the content aside, then rerun `scripts/init.sh`. The script deliberately does not recurse with `chmod` or `chown`.
- **File tools fail:** confirm `turing-backend/sandbox/` is a real directory,
  rerun `scripts/init.sh`, and inspect the approval preview. Both before and
  after must be safe text within 64 KiB; redacted, binary and oversized
  changes cannot be approved. Retry unavailable previews; refresh and review
  stale pending previews before deciding again. A file changed after approval
  needs a new request, not reuse of the old token. Rootless Docker,
  `userns-remap`, and SELinux may require daemon-specific ownership/mapping
  or labeling; see the MCP security guide.

## Session withdrawal and physical erasure

`DeleteSession` returns a typed receipt. Only `completed` means all
session-owned database state and delete-on-session-delete sandbox artifacts
were withdrawn; `in_progress` and `failed_external` are retryable, non-success
states that keep the conversation hidden. The only retained artifact policy is
`retain_legacy_unowned` for sandbox-root files created before provenance was
available; its count is recorded without claiming those bytes were withdrawn.
A conversation's delegated specialist sessions are withdrawn first, each under
its own receipt. The conversation's receipt is the only one listed; once its own
runs have quiesced it stays retryable with `child_deletion_pending` until those
children finish.

This is **logical withdrawal**, not a forensic storage-erasure promise.
SQLite WAL, freed pages, filesystem snapshots, SSD wear leveling and separately
copied backups can retain historical bytes. Checkpointing, `VACUUM`, or
`secure_delete` do not change that product boundary. Whole-database encryption
with destruction of every database-key wrapper and encrypted backup is a
credible future database-retirement strategy, but one database key cannot
selectively erase a single session; TUR-004 does not add an encryption library
or migration.

## Documentation

- [Current architecture and execution flows](docs/architecture/system-flows.md)
  — source-backed topology, operator configuration, tool approval, specialist
  consent, and withdrawal, plus an offline animated Archflow diagram.
- [Canonical product direction and roadmap](docs/NORTH_STAR.md)
- [Documentation status guard](tools/docs/README.md)
- [Tech stack and architecture](docs/architecture/tech-stack.md)
- [Durable run outcomes](docs/architecture/run-outcomes.md)
- [Stable session title lifecycle](docs/architecture/session-titles.md)
- [Session lifecycle and pagination](docs/architecture/session-lifecycle.md)
- [Audit read API](docs/architecture/audit-read-api.md)
- [Providers, external agent harnesses, and other-agent integrations](docs/architecture/providers-and-harnesses.md)
- [Local inference engines](docs/architecture/local-engines.md)
- [External agent harness providers](docs/architecture/agent-harnesses.md)
- [Remote-provider egress policy](docs/architecture/remote-egress-policy.md)
- [MCP security and approval flow](docs/mcp-security-and-integration.md)
- [Flutter client guide](turing-client/turing_app/README.md)
- [Historical Go/gRPC migration design](docs/superpowers/specs/2026-05-15-turing-go-grpc-migration-design.md)
