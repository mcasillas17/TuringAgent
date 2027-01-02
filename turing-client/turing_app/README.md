# TuringAgent Flutter Client

This is the Flutter client for TuringAgent. It is a thin, protocol-driven UI for the local Go gRPC orchestrator: the backend owns sessions, messages, model routing, approvals, tool execution, persistence, and audit state.

The client preserves the existing polished `ResponsiveShell` experience. Backend-connected chat, sessions, and settings are integrated into that shell instead of replacing it with a plain debug root. Visual tokens and component rules live in [`DESIGN.md`](../../DESIGN.md).

## Screenshots

| Home workbench (dark) | Conversation, tool call & approval preview (dark) |
| --- | --- |
| ![TuringAgent home workbench in dark mode](../../docs/assets/turing-home-dark.png) | ![TuringAgent conversation with tool call and approval diff preview in dark mode](../../docs/assets/turing-chat-dark.png) |

| Conversation & approval preview (light) | Local telemetry (dark) |
| --- | --- |
| ![TuringAgent conversation and approval preview in light mode](../../docs/assets/turing-chat-light.png) | ![TuringAgent local telemetry dashboard in dark mode](../../docs/assets/turing-telemetry-dark.png) |

## Current Status

The [canonical roadmap](../../docs/NORTH_STAR.md) separates current behavior
from future work. The scoped status cells below are checked by the
[offline documentation guard](../../tools/docs/README.md); they do not certify
live providers, complete MCP conformance beyond the bounded lifecycle surface,
or production mobile support.

<!-- status-guard:begin -->
| Claim | Status | Scope |
| --- | --- | --- |
| flutter-search | shipped | Exact-phrase conversation search is wired from the shell through gRPC to backend search. |
| flutter-workspace | shipped | The named destinations described below load real backend state, not placeholder pages. |
| explicit-cancel | shipped | Stop records durable user intent for one exact run; retry/status RPCs distinguish acceptance from execution reconciliation. |
| mcp-registry | shipped | The MCPs page manages registrations, imports, enablement, tokens and tool policies. |
| mcp-lifecycle | shipped | Turing speaks dual-era MCP (`2026-07-28` and `2025-11-25`) over Streamable HTTP in both directions with opt-in inline (`MCPP-004`) and durable slot-releasing deferred (`MCPP-005`/`MCPP-006`) `io.modelcontextprotocol/tasks` execution + reopenable `RemoteOperationCard`s, server-side host tasks (`MCPP-008`), sealed custom headers, and OAuth 2.0/2.1 client auth. |
| remote-model-routing | shipped | Agents manages endpoint records with native Anthropic Messages, Google Gemini, OpenAI Responses, or OpenAI-compatible wire protocols and per-agent token budgets (`PROV-001`); the destination bar selects the route under per-run disclosure. |
| agent-delegation | shipped | Outbound A2A v1.0 client (`A2A-001`), opt-in loopback inbound A2A v1.0 server (`A2A-002`), remote-model specialists under per-task child egress consent, and orchestrator-brokered specialist requests (`AGT-004` `team.ask` with flow-taint and cycle/depth/tree budgets) are implemented; vendor product-conversation access remains separate. |
| github-tools | shipped | Connected GitHub credentials have issue/file read tools and approval-gated issue comments. |
| other-integration-tools | shipped | Google Workspace (Gmail, Calendar, Drive with product-separated OAuth scopes), Microsoft 365 (Outlook, Calendar, OneDrive under Entra ID), Slack workspace account (strictly isolated from the Slack DM Channel Gateway), Mail (IMAP over TLS), Calendar (CalDAV with ETags), and Notion (shared pages) are shipped under user-owned OAuth (`INT-002`), reversible local imports (`CON-003`), shared connector lifecycle (`CON-004`), `MEM-017` sensitivity, approval previews, and per-run egress consent; earlier-release rows without current tool consent stay inert for explicit local revoke/remove. |
| mobile-client | shipped | MOB-001: Android/iOS client packaging (`dev.turingagent.app`, release `INTERNET`, Android `network_security_config.xml` + `allowBackup="false"`, predictive back + edge-to-edge + Beyond Void/Earth-1610 splash, strict iOS ATS), non-loopback `https://` enforcement, custom CA PEM / SHA-256 certificate pinning, native mobile-first `SetupFlowScreen`, on-device RFC 8032 Ed25519 SEC-001 pairing, short-lived token rotation, revocation recovery, `WidgetsBindingObserver` resume resync, compact viewport tests (`360×780`, `390×844`, `740×360`), and split-per-ABI AOT debug-signed Android sideload APK CI builds/pre-releases (`.github/workflows/android-debug-apk.yml`). Android release distribution signing keys, iOS CI builds, manual physical-device sign-off, and private hub reachability (`MOB-002`) remain separate. |
| mobile-reachability | shipped | `SEC-001` per-device Ed25519 identity and opt-in TLS/mTLS, `MOB-001` mobile client packaging/pairing, `cmd/turing-relay` (`serve` + `edge-proxy`), the opt-in orchestrator blind-relay hub bridge (`TURING_BLIND_RELAY_ENABLED`), and the native pure-Dart Flutter blind-relay client transport (`BlindRelayClient`, `BlindRelayGrpcChannel`, opt-in `BlindRelayStorage`, Settings **Private relay (MOB-002)** card, and shell outage/revoked banners with verified Go↔Dart interop vectors) are shipped while Compose remains loopback-only (`127.0.0.1`) by default. |
<!-- status-guard:end -->

Implemented in the client:

- Existing TuringAgent app shell with grouped desktop sidebar, platform-aware
  shortcut badges (`⌘K`/`Ctrl+K`), compact drawer, and persisted dark/light
  appearance (`Beyond Void` / `Earth-1610 Daylight Print`).
- Mobile client packaging & pairing (`MOB-001`): Android and iOS packaging with
  `dev.turingagent.app` bundle IDs, release Android `INTERNET` permission,
  TLS-by-default Android `network_security_config.xml` (`allowBackup="false"`)
  and iOS `NSAppTransportSecurity`, non-loopback `https://` enforcement in the
  gRPC client (`TuringTlsConfig.buildChannelCredentials` & Settings validation),
  custom server CA PEM / SHA-256 certificate pinning (never disabling TLS
  verification), mobile **Pair this device** flow on top of `SEC-001`
  `DeviceService` (JSON pairing bundle paste or manual entry, on-device RFC
  8032 Ed25519 keypair in secure storage, automatic short-lived token refresh,
  and explicit revocation/re-pair recovery), and `WidgetsBindingObserver`
  background-resume resync for active chats, sessions, and Needs-you attention.
  Android release builds still use debug signing keys in `build.gradle.kts`
  until distribution keys are configured; `.github/workflows/android-debug-apk.yml`
  builds AOT split-per-ABI release APKs (`arm64-v8a`, `armeabi-v7a`, `x86_64`)
  with per-build `--build-name`/`--build-number` versioning
  (`<base>-debug.<run>+<run>`) and publishes a new per-build debug-signed
  pre-release (`android-debug-v<version>-b<run>-<sha>`) on each matching `main`
  build while `ci.yml` builds Linux desktop alongside Flutter unit/widget tests.
- Backend URL, API key, live `HealthService` connection test, TLS trust
  settings, paired device identity, and model provider settings stored through
  secure client storage.
- gRPC client for config, health/version checks, sessions, message search,
  event replay, streaming session events, and approval actions.
- Chats destination wired to backend sessions, streamed message deltas,
  multiline auto-growing composer (`Enter` to send, `Shift+Enter` for newline),
  clickable empty-chat starter prompts, one-click reply copy, and
  scroll-anchored **Load earlier messages** history pagination.
- Active conversations are cursor-paginated and expose rename, archive, and
  permanent delete actions; an archived-conversations dialog paginates,
  renames, restores, or permanently deletes archived rows.
- Exact-phrase conversation search across all sessions, grouped by conversation
  with result selection setting the underlying chat. Dismiss search to see it;
  selecting a result does not itself close the search route. There is no date filter.
- Inline tool-call status cards for live `tool.call.*` events.
- Localized lifecycle/outcome cards reconstructed from the same versioned
  `RunState` used by live events and persisted message history.
- Localized, keyboard-accessible **Stop**, **Retry cancellation**, and
  **Check status** actions tied to the run, not its stream subscription.
- Inline safe notices for live run limits, retries, and recovery.
- Localized approval cards with authenticated server-derived details,
  complete bounded file diffs, explicit retry/refresh, and bound decisions.
  Approval terminal events and reconciled terminal runs clear their cards.
- Model provider preference for **Local** (or `Local · <engine>` when the
  backend supplies its label) or **OpenAI-compatible**, the remote route.
  The local route still uses `ollama` on the wire, whether Ollama or a
  same-machine OpenAI-compatible engine serves it. Remote model or tool use
  separately confirms the exact destinations and disclosed categories.
- Experimental specialist-task cards with Cancel, View work, relayed
  approvals, per-task egress consent, result grouping and reopen reconstruction.
  Delegation remains off by default.
- Typed session-withdrawal receipts and terminal `session.deleted` events. The
  shell removes a conversation only after a completed receipt or its terminal
  event; an in-progress or failed-external receipt remains visible for retry.

Runtime prerequisites and limits:

- End-to-end chat responses require the Go orchestrator, Go agent runtime, model provider, and event stream.
- Approval cards require the backend/runtime to emit approval events.
- Stop requires the cancel/status RPCs. Unsupported backends are identified
  explicitly; navigation and stream disposal never substitute for cancellation.
- Approval also requires the detail RPC and matching review hashes. Older
  clients cannot approve without binding; a new client never falls back to
  unbound approval when the backend lacks previews. Denial remains available.
- A functional management page does not imply every saved credential is usable.
  GitHub, Google Workspace (Gmail, Calendar, Drive), Microsoft 365 (Outlook,
  Calendar, OneDrive), Slack workspace account (strictly separate from the
  Slack DM Channel Gateway), Mail (IMAP), Calendar (CalDAV), and Notion all
  have shipped tool consumers; earlier-release saved accounts whose recorded
  consent predates newly shipped tools stay inert for those tools and remain
  manageable for explicit local cleanup without automatic use.

## Run Locally

Use Flutter 3.47 or newer: the pubspec's environment (Dart `^3.13.0`, Flutter
`>=3.47.0`, the floor of `material_ui`) is the minimum, as the
[repository's requirements](../../README.md#requirements) explain.

From the repository root:

```bash
cd turing-client/turing_app
flutter pub get
flutter run -d macos
```

On a Linux server, run `flutter run -d linux` on the server itself, from a
graphical session. While Compose publishes only on loopback by default, the
Linux build is the client for a headless Linux host (`SEC-001` adds paired
device identity and opt-in TLS/mTLS, `MOB-001` adds mobile packaging/pairing,
and `MOB-002` adds the optional end-to-end encrypted blind relay). To build it you need the Linux desktop toolchain and
`clang cmake ninja-build pkg-config libgtk-3-dev libsecret-1-dev`
(`flutter_secure_storage_linux` links against `libsecret`). To run it you need a
Secret Service keyring, for example `gnome-keyring`, running and unlocked in
that session, because `flutter_secure_storage` stores the API key there. CI
runs `flutter build linux --debug` with these packages; it proves the app
builds, not that it launches. The repository README's
[Linux desktop client](../../README.md#linux-desktop-client) section has the
details.

Use `flutter devices` to inspect available development targets, not as a list
of supported deployments. The current client uses native `ClientChannel`
gRPC; this guide does not provide a working Chrome/gRPC-Web deployment.

The supported local setup is the desktop client on the backend host. Compose
publishes the public gRPC API on **127.0.0.1** (default port `3000`). Merely
setting a phone's backend URL to the host's LAN or Tailscale address does not
make that loopback listener reachable. Do not expose it on `0.0.0.0` or put
the shared desktop bearer behind a public tunnel as a mobile workaround.

Android and iOS client packaging (`dev.turingagent.app`), non-loopback
`https://` enforcement, custom CA/fingerprint TLS validation, on-device Ed25519
pairing/token rotation/revocation recovery, and lifecycle resume resync are
shipped (`MOB-001`, verified in automated platform, TLS, Ed25519, and
compact-viewport widget tests; `.github/workflows/android-debug-apk.yml` builds
and publishes split-per-ABI AOT release APKs
`turing-agent-android-{arm64-v8a,armeabi-v7a,x86_64}.apk` + `.sha256` signed
with an ephemeral CI debug key as a new per-build GitHub pre-release
(`android-debug-v<version>-b<run>-<sha>`), while Android release distribution
signing keys, iOS CI builds, and manual physical-device hardware sign-off remain
separate).

### Android sideload APKs (release build, debug-signed)

Download `turing-agent-android-arm64-v8a.apk` (recommended for Pixel and modern
64-bit ARM phones; `armeabi-v7a` and `x86_64` splits are also published — check
`adb shell getprop ro.product.cpu.abilist`) and its `.sha256` checksum from the
newest `android-debug-v*` GitHub pre-release:

```bash
sha256sum -c turing-agent-android-arm64-v8a.apk.sha256
# First install:
adb install turing-agent-android-arm64-v8a.apk
# Updating over an earlier CI sideload build (ephemeral CI debug keys differ
# across runs, so uninstalling first is required and removes local app data & pairing):
adb uninstall dev.turingagent.app && adb install turing-agent-android-arm64-v8a.apk
```

Private hub reachability (`MOB-002`) is shipped end-to-end:
the standalone opaque-envelope blind relay (`cmd/turing-relay` `serve` +
`edge-proxy`), the opt-in orchestrator blind-relay hub bridge
(`TURING_BLIND_RELAY_ENABLED`), and the native pure-Dart Flutter blind-relay
client transport (Settings → **Private relay (MOB-002)** with hub public-bundle
import, on-device Ed25519 + X25519 key generation, public-only `peers.json`
export, E2E `X25519 + HKDF-SHA256 + AES-256-GCM + Ed25519` unary gRPC
tunneling, local replay protection, and shell outage/revoked banners) work
while Compose remains strictly loopback-only (`127.0.0.1`) by default. A
read-only **Learning & provenance** surface (`UX-001`) is also accessible from
Memory, Skills, and Audit to inspect belief revisions (`MEM-010`), content-free
recall/suppression traces (`MEM-012`), quarantined skill reviews (`SKL-002`),
and redacted/scrubbed audit records (`AUD-001`). See `MOB-001`, `MOB-002`, and
`UX-001` in the canonical roadmap.

Run client verification:

```bash
cd turing-client/turing_app
flutter analyze
flutter test
```

## Backend Settings & First-Run Setup Flow

On first launch, or when saved credentials are missing, the app opens
`SetupFlowScreen`:

- On **Android / iOS**, setup leads with **Pair this device** (one-time
  pairing bundle paste or manual entry over TLS), with guided **Private Relay**
  (3-step end-to-end encrypted relay setup) and **Direct URL & API key** routes.
- On **desktop**, setup defaults to **Direct URL & API key** (`http://localhost:3000`
  and the client API key printed by `./turing connect`) alongside pairing and
  Private Relay options.
- **Adaptive & foldable layout (`840dp` & hinge posture):** compact viewports
  (`< 840dp`) present a single-column welcome canvas with full-screen sub-routes,
  while wide viewports (`>= 840dp`) present a two-column workbench. On foldable
  devices reporting separating display features via
  `MediaQuery.displayFeaturesOf(context)`, `SetupFlowScreen`, `SetupRelayScreen`,
  and `SetupConfirmationView` align strictly beside vertical book-mode hinges or
  above/below horizontal tabletop folds without straddling the seam (collapsing
  the top viewing pane in place when the soft keyboard opens in tabletop mode).
  Unsubmitted direct-connection and pairing drafts plus active path selection
  are lifted in memory across compact/wide and posture transitions and cleared
  on setup completion or widget disposal.

After pairing or saving credentials, `TuringApp` reloads stored settings and
opens `ResponsiveShell`. `SettingsScreen` remains available from the sidebar,
rather than as a workspace destination, so connection, pairing, Private Relay,
appearance, and provider settings can be updated later.

When the backend reports its local engine and model, Settings names them,
for example "Local runs on this machine: ds4 serving deepseek-chat". The
provider picker shows **Local · ds4**; without an engine label it shows
**Local**. This selects the local route, not a new inference server.
Configure the engine on the backend with `TURING_LOCAL_*`, as described in
the [backend environment reference](../../README.md#configuration).
The app does not yet install engines or change those host settings.

The current client sends authenticated gRPC metadata using:

```text
authorization: Bearer <api-key>
```

## Shell Integration

`ResponsiveShell` remains the primary app surface:

- **Chats** lists active sessions in `ResponsiveShell`, loads additional cursor
  pages, opens backend-connected `ChatScreen` instances, and exposes search and
  archived-conversation management.
- **Needs you** lists, across conversations, what waits on the owner through
  `AttentionService.ListAttention`: pending approvals, task egress consents,
  blocked automations and deletions to retry. Its badge is the first page's
  row count ("100+" when a next page exists), and it is not in the rail while
  nothing waits. It refetches on the `attention.changed` hint, on resume and
  on open, at most once a second, and never polls. Expanding a row, one at a
  time, mounts the chat's own approval or task card; actions use the chat's
  RPCs, and Dismiss (blocked automations only) sends the row's occurrence key
  unchanged. See [Needs-you queue](../../docs/architecture/needs-you-queue.md).
- **Skills** lists file-backed skills and manages enablement and capability grants.
- **Memory** displays the file-backed vault, pinned documents, per-tier/session
  scoping (`MEM-008`), sensitivity classes and destination overrides
  (`MEM-017`), proposal review with inline editing, opt-in local post-run
  candidate extraction into the inert review inbox (`MEM-009`, default off;
  never activates beliefs silently), immutable belief revision/supersession/
  revert (`MEM-010`), and single-fact deletion (`MEM-011`).
- **Integrations** manages saved accounts (GitHub, Google Gmail, and Mail
  IMAP), provider tool policies, and governed outbound HTTPS webhooks
  (`WebhookService`, Bearer or Standard Webhooks `whsec_` HMAC-SHA256);
  unsupported account providers stay visible with an explanation and no
  credential form. Existing accounts retain explicit revoke/remove actions.
- **MCPs** manages the outbound tool-server registry (including sealed custom
  HTTP headers, OAuth 2.0/2.1 client auth, and per-tool policies) and paired
  inbound Turing MCP clients & OpenAI MCP Events subscriptions
  (`InboundMcpService`). Registry management is separate from protocol
  conformance: Turing speaks dual-era MCP (`2026-07-28` + `2025-11-25`) over
  Streamable HTTP with opt-in inline (`MCPP-004`) and durable slot-releasing
  deferred (`MCPP-005`/`MCPP-006`, reopenable `RemoteOperationCard`s) Tasks,
  opt-in user-answered MRTR/`tasks/update` form elicitation (`MCPP-007`,
  `TURING_MCP_ELICITATION_ENABLED=true`, safe attended chat tools only), and
  server-side host tasks (`MCPP-008`); resources, prompts, sampling, URL-mode
  elicitation, and stdio are not implemented.
- **Automations** manages interval/daily runs and their explicit tool allowlists,
  and holds the owner's quiet switch (`Get`/`SetUnattendedQuiet`): one switch
  that stops all unattended work, written against the revision it read, so a
  stale write is refused and the switch shows the current setting instead; a
  setting the backend cannot read shows as unavailable, counting as on, with
  a choice that repairs it. It does not provide mobile/channel delivery.
- **Agents** manages remote model endpoint records (supporting native Anthropic
  Messages, Google Gemini, OpenAI Responses, and OpenAI-compatible wire
  protocols plus per-agent token budgets). The conversation's
  `SessionAgentBar` selects, reads and clears its route through
  `ExternalAgentService`; model execution stays in the runtime, and remote
  inference never delegates into a user's existing Claude/Copilot/Gemini/ChatGPT
  product conversation. Its **Turing's team** section lists the specialist
  profiles under `team/` through `TeamService`, with each one's state, and turns
  them on and off; turning one on asks for a grant bound to its current revision
  unless that revision is already granted (turning it off keeps the grant).
  Delegation is off by default and experimental; when enabled,
  [task cards](#specialist-tasks) show the work in the parent conversation,
  independently of external model routing. Outbound A2A v1.0 peers are managed
  in the same page's **A2A peers** section.
- **Telemetry** shows backend local usage aggregates.
- **Audit** reads the backend's redacted `AuditService` trail with exact action
  and correlation-ID filters, time-window bounds, sort order, cursor pagination,
  expandable allowlisted payload details, and explicit indicators for scrubbed
  tombstones (`{"scrubbed":true}`).

The destination list is defined in `ShellDestination`; `ResponsiveShell`
wires each page to `TuringApi`, and `TuringGrpcApi` forwards calls to generated
clients. The older Devices/Stats placeholder descriptions do not describe these
pages. Responsive sidebar/drawer behavior is a layout capability, not proof of
mobile networking.

## Integration accounts

GitHub, Google Workspace (Gmail, Calendar, Drive), Microsoft 365 (Outlook,
Calendar, OneDrive), Slack workspace account, Mail (IMAP over TLS), Calendar
(CalDAV over HTTPS), and Notion are connectable account providers with
functional tools. Open **Integrations → Connect an account** (or register your
own OAuth 2.0/2.1 PKCE client with product-separated scopes or an Entra tenant
under **User-owned OAuth clients**), review the grants and retention/revocation
disclosures, and explicitly acknowledge consent. Their tools default to **Asks
first**, including reads; enabled tools also require the existing per-run
egress consent. Tool policies and frozen OAuth scope snapshots appear on usable
account cards for their own provider's tools. Slack workspace account tokens
stay strictly separate from the `CHN-SL-001` Slack DM Channel Gateway.

Earlier-release accounts stay visible. **Stored: connected** describes the
saved row, and **Recorded consent** preserves the grants accepted when it was
created; neither means that newly shipped tools are enabled or that the
credential is usable. Legacy credentials whose recorded consent predates a
provider's tools stay inert without automatic use, decryption, revocation, or
deletion until reconnected. An unreadable credential is explained separately.

- **Revoke access** deletes the local credential and retains the row, its
  recorded consent, and revocation date.
- **Remove** deletes the saved connection record and any remaining local
  credential. Revoking first is optional. Audit records remain.

Both cleanup actions require explicit confirmation and work without the
sealing key. A failed catalog or tool-policy request leaves saved accounts
manageable, with a retry notice; a failed connection-list request shows an
error instead of claiming that no accounts exist. Local cleanup does not
revoke vendor-side tokens, app passwords, or other copies. Delete the
credential at its vendor separately when needed.

## Chat And Sessions

The Chats destination uses the generated gRPC services for commands, queries, and streamed events:

- `SessionService.GetConfig` for backend capabilities and model providers.
- `SessionService.ListSessions`, `SessionService.GetSession`, and
  `SessionService.CreateSession` for paginated chat sessions and search-result
  headings.
- `SessionService.RenameSession`, `SessionService.ArchiveSession`, and
  `SessionService.RestoreSession` for explicit lifecycle actions. Returned
  session snapshots remain authoritative.
- `SessionService.ListMessages` to load persisted messages.
- `SessionService.SearchMessages` to search one exact phrase across all
  sessions. Search results appear immediately; unresolved session titles use a
  session-ID fallback and update when metadata arrives.
- `ChatService.PrepareRemoteEgress` to obtain a side-effect-free, exact-request
  disclosure before a remote send.
- `ChatService.SendMessage` to enqueue a user message and selected model
  provider, carrying one-time consent when the effective route is remote.
- `ChatService.CancelRun` to record a retry-safe explicit stop for one run;
  `GetRunCancellation` to read current state and execution reconciliation.
- `EventService.ListEvents` and `EventService.SubscribeSessionEvents` for replay and live updates.
- `ApprovalService.GetApprovalDetails` for bounded authenticated inspection;
  `ApproveApproval` echoes the reviewed `preview_hash` and `args_hash`, while
  `DenyApproval` does not require a preview.

When a session opens, `ChatScreen` loads persisted messages and subscribes to the session event stream. Incoming `message.delta` events update the active assistant message locally rather than making the client own model execution. Live tool calls render in order between message bubbles. Safe `agent.run.step` categories render localized notices; backend-provided failure prose is never displayed.

The assistant message's embedded `RunState` is authoritative after reopen.
`ChatScreen` reconciles each run by monotonic state version, drops stale or
conflicting events, and renders recovery or terminal cards adjacent to the
correlated assistant content. Completed content has no redundant card; empty
success, failed, cancelled, missing-content, unknown, and neutral legacy states
remain explicit. Initial buffering retains at most 64 run states and overflow
causes one coalesced newest-page resync.

Stop remains available while a run is queued, working, waiting for approval,
or recovering, independently of model availability. The action is disabled
while its request is pending. An uncertain response leaves **Retry
cancellation** with the same `cancel:<runId>` identity; a definitive rejection
offers **Check status**. A completion that wins the race remains completed.

Cancellation state belongs to the run, so moving between tool-separated
message bubbles does not lose a pending request. Reopening or reconnecting
reads authoritative state. Version gaps may span a valid path through the
lifecycle graph, without permitting a terminal run to change again.
Worker shutdown may still be unconfirmed after cancellation is accepted.
**Check status** refreshes that separate observation without resending Stop.
Reconciled execution means containment was released by acknowledgement or
recovery, not that a committed tool effect was undone.

The shell preserves session timestamp nanoseconds and reconciles list pages,
lifecycle RPC responses, and `session.updated` events by authoritative snapshot.
An archived row cannot be restored by omission from an active page or by an
older status-less event.

### Specialist tasks

With `TURING_AGENT_TEAM_ENABLED=true` on the backend and active, granted
profiles, an attended local-model turn can delegate. Each task appears under
the turn that requested it, with the specialist, task and server-derived
state. **Cancel** targets that child's run; **View work** opens its read-only
transcript. Child sessions stay out of the normal chat list and search.
Cancelling the parent turn stops its unfinished tasks; deleting the
conversation also withdraws its children.

A task's tool approval appears on its card, labeled with the specialist.
When the card is off-page, the approval appears in the approval dock instead;
a failed detail read offers **Load approval** in the same place. Approval
still uses the existing server-derived preview and bound decision.

A task that would receive tools that leave the machine waits for separate
consent before a worker can run it:

- **Allow…** opens the disclosure naming that specialist, the destinations
  and the data categories. Confirmation authorizes that task only.
- **Run without** keeps only local tools when the specialist can proceed
  without the remote ones.
- **Decline (stops the task)** is offered when the specialist requires them.

The parent's consent never carries over to a task. Remote-tool consent is
also separate from approving an individual mutation. Consent waiting is
bounded by the backend queue deadline, not an indefinite UI pause.

Reopening reads the durable delegation list and reconciles subsequent events
to rebuild cards. Joined results appear in a collapsed **Results from the
team** row; the continuation answer has a chip naming the specialists that
helped. A stopped-work notice is a status line. This delegation-specific
reconstruction does not implement general historical tool-card interleaving.

### Historical tool activity and approval review

Historical tool cards and nonterminal run notices are suppressed during event
replay because persisted messages do not carry event sequence values that could
place those artifacts back into the transcript correctly. Live events committed
after the screen's startup watermark still render normally, and the durable run
outcome itself always comes from message history.

Approval cards appear from `approval.requested` and are removed on
`approval.approved`, `approval.denied`, `approval.expired`, or
`approval.consumed`. A reconciled terminal run or session deletion also
withdraws its previews; late reads cannot recreate them.

For file mutations, inspect the actual sandbox-relative target and scroll
the complete bounded diff. **Before and after content** and **Reviewed
content identity** expose the server's text and hashes. Creation explicitly
shows an absent file; update replaces the full content. The preview is not
a client-generated interpretation of the old argument summary.

Loading and failed reads disable Approve without hiding Deny. **Retry
preview** or **Refresh preview** explicitly prepares current details for a
pending request but never approves it. Review the returned content and use
a separate Approve action. Expiry never extends on refresh; duplicate
decisions are disabled while an RPC is in flight.

Both file versions must be safe UTF-8 text within **64 KiB each**. Redacted,
binary and oversized states cannot authorize a file change. Non-file tools
show safe bounded structured arguments and an unsupported-effects notice;
hidden/non-reviewable arguments are non-approvable there too. If a file
changes after approval, request the action again for a new decision.
See [approval previews](../../docs/architecture/approval-previews.md) for
states, bounds, retention, redaction limits and filesystem assumptions.

`session.deleted` is terminal. `ChatScreen` closes its source, ignores stale
events, and tells `ResponsiveShell` to remove the session. A reconnect or
event replay for a deleted session is `NotFound`, not an empty history.

## Important Files

- `lib/app.dart`: loads saved client config and chooses Settings or `ResponsiveShell`.
- `lib/ui/shell/responsive_shell.dart`: TuringAgent sidebar, drawer and destination integration.
- `lib/ui/shell/shell_destination.dart`: current workspace destinations.
- `lib/features/workspace/`: backend-connected workspace pages, including
  `workspace_pages.dart` for the MCPs registry surface.
- `lib/features/settings/settings_screen.dart`: backend URL/API key form.
- `lib/features/search/search_screen.dart`: debounced, accessible exact-phrase
  conversation search and grouped result navigation.
- `lib/features/chat/chat_screen.dart`: active backend-connected chat screen for message loading, sending, streaming deltas, inline run/tool activity, and approvals.
- `lib/features/chat/delegation_card.dart`: specialist-task state, cancellation,
  egress-consent actions and continuation attribution.
- `lib/features/chat/delegation_transcript_screen.dart`: read-only child
  transcript reached through View work.
- `lib/features/chat/run_state_reconciler.dart`: pure run-ID/version acceptance
  rules shared by history and live state.
- `lib/features/chat/run_state_card.dart`: localized durable lifecycle/outcome
  presentation, including legacy and missing-content fallbacks.
- `lib/features/chat/tool_call_card.dart`: inline live tool-call lifecycle UI.
- `lib/features/chat/run_notice_card.dart`: localized accessible metadata for
  allowlisted run notices.
- `lib/features/approvals/approval_card.dart`: bounded inspection, expiry,
  retry/refresh, accessible review content, and approve/deny controls.
- `lib/features/chat/model_provider_selector.dart`: provider selection control.
- `lib/models/`: typed client models for sessions, messages, approvals, config,
  versioned run state, and streamed Turing events.
- `lib/networking/api_client.dart`: typed API interface shared by widgets and gRPC implementation.
- `lib/networking/grpc_client.dart`: gRPC protocol client.
- `lib/networking/grpc_event_source.dart`: gRPC event stream client.
- `lib/networking/event_source.dart`: event stream abstraction used by widgets and tests.
- `lib/networking/auth_storage.dart`: secure storage abstraction.
- `test/ui/responsive_shell_backend_test.dart`: shell regression test proving the polished shell still wraps backend chat.

## Developer Notes

- Keep the Flutter client thin. Do not move orchestration, memory, routing, tool policy, approval decisions, or persistence into Flutter.
- Preserve `ResponsiveShell` as the main authenticated app surface. Add new client views as destinations or shell-integrated screens rather than replacing the root.
- Prefer the `TuringApi` and `TuringEventSource` interfaces in widgets so tests can use fakes without network access.
- Keep status descriptions scoped to the real page, RPC and consumer behavior.
  A provider descriptor or an `implemented` flag is not end-to-end evidence.
- Run `go test ./tools/docs -count=1` from the repository root after updating
  guarded statuses. Update evidence and behavioral coverage with a genuine
  capability change rather than relabeling missing evidence as pending.
