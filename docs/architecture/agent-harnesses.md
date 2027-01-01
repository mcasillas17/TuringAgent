# External Agent Harness Providers

Turing's local inference engines (Ollama, DS4, local OpenAI-compatible) keep every turn on this machine. External **Agent Harnesses** are an explicit opt-in capability allowing users to route individual chat conversations to third-party coding/agent harnesses — **Claude Code** (`claude`), **OpenAI Codex** (`codex`), **GitHub Copilot** (`copilot`), **Antigravity** (`antigravity`), or a custom **ACP** harness (`acp_custom`) — while preserving Turing's per-run remote egress consent, `MEM-017` memory sensitivity isolation, and audit guarantees.

External agent harnesses are strictly separate from Turing's outbound integrations (GitHub, mail, calendar, Dots MCP Events, webhooks, A2A peers, or channel gateways). See [Providers, external agent harnesses, and other-agent integrations](providers-and-harnesses.md) for the four-plane overview and [docs/NORTH_STAR.md](../NORTH_STAR.md) for the canonical roadmap.

## Feature Flag and Least-Privilege Configuration

- **`TURING_AGENT_HARNESS_ENABLED`** (orchestrator-only, default `false`): gates session routing (`SetSessionAgentHarness`), pre-enqueue routing validation (`ROUTING_REQUIREMENT_KIND_AGENT_HARNESS`), and worker job claiming. When `false`, existing harness entries remain inspectable/deletable (`feature_enabled = false`), but no session can be routed to or executed on a harness.
- **`TURING_HARNESS_PROFILES_JSON`** (runtime / host-worker only, empty by default): strict JSON array of operator-configured `Profile` objects (`profile_id`, `vendor`, `display_name`, `transport`, `command`/`fixed_args` or `endpoint_url`, `allowed_env_vars`, `default_model`, `supports_turing_mcp_only`, `work_dir`, `timeout_ms`). The orchestrator never parses or holds host command specs or credentials; SQLite stores only `profile_id` and governance metadata (migration `0067_agent_harnesses.sql`).
- At containerized runtime startup (`agent-runtime-go/cmd/runtime`), each configured profile is checked with `ValidateWithLookup` so host-only CLI paths unavailable inside the container are skipped rather than falsely advertised.

## Host Worker (`cmd/turing-harness-worker`) & CLI Detection

Because the default Compose stack runs `turing-agent-runtime-general` inside a hardened container without access to host CLIs or host OAuth sessions, users can discover local CLIs, validate `.env` harness and MCP bridge settings, and run the lightweight host worker directly on the host:

```bash
# 1. Inspect installed CLIs without executing them and print example profile JSON
cd turing-backend && ./turing harness detect [--json]

# 2. Inspect harness routing state, profile & MCP bridge validation (secret-free), and host CLIs
cd turing-backend && ./turing harness status

# 3. Run the host-side harness worker (opt-in auto-detect or --profiles-file / TURING_HARNESS_PROFILES_JSON)
TURING_RUNTIME_TOKEN="<runtime-token>" \
  ORCHESTRATOR_GRPC_ADDR="127.0.0.1:3001" \
  go run ./cmd/turing-harness-worker --auto-detect
```

- `./turing harness status` reads `turing-backend/.env` and inspects `PATH` without ever printing secrets, reporting:
  - **`Routing:`** `on`, `off`, or `INVALID` (`TURING_AGENT_HARNESS_ENABLED` must be `true`, `false`, or unset).
  - **`Profiles:`** configured profile count and each profile's `vendor`, `transport`, `default_model`, `turing_mcp_only`, and target readiness (`command=resolved` / `command=not found on PATH` for CLI/stdio profiles, or `endpoint=valid (<host>)` for `http_acp`).
  - **`MCP bridge:`** `not configured`, `configured (from <.env|shell env>; host=<host>, token=set, allowed_tools=<N>)`, or `malformed (...)` — checking `.env` first and falling back to shell environment variables, never printing `TURING_HARNESS_MCP_BRIDGE_TOKEN` or URL query parameters. Exits 1 when routing or profile JSON is invalid, or when bridge settings are malformed while harness routing is enabled.
  - **`Host CLIs:`** installed host CLIs detected on `PATH` (`claude`, `codex`, `copilot`, `antigravity`), cross-referenced against configured profiles (`configured (<ids>)` vs `available to add`).
- `./turing status` also includes a secret-free `Harnesses` line reporting routing state (`on`/`off`/`invalid`), configured profile count, validation warnings (including `0 profiles configured` while enabled), and detected host CLIs on `PATH` when enabled.

### Connectivity & Trust Boundary

- By default, `turing-backend/infra/docker-compose.yml` publishes only `:3000` (public gRPC) and keeps `:3001` (internal runtime gRPC) on the internal Docker network. To connect a host `turing-harness-worker` against a containerized orchestrator, either run the orchestrator natively on loopback or add an operator-managed loopback-only Compose override publishing `127.0.0.1:3001:3001`.
- `turing-harness-worker` authenticates with `TURING_RUNTIME_TOKEN`. All child harness processes run under F7 empty-allowlist environment scrubbing (`BuildScrubbedEnv`, blocking `TURING_*`, `MCP_*`, `DATABASE_*`, `LD_*`, `DYLD_*`). Note that under `harness_managed_disclosed`, the external CLI runs as the same OS user with its own host tools; run `turing-harness-worker` under a dedicated OS account if stronger OS-user isolation from the parent process is desired.
- Optional loopback Turing MCP bridge attachment is parsed identically on **both** `agent-runtime-go` (`turing-agent-runtime-general`, passed through Compose from `.env`) and `cmd/turing-harness-worker` via the shared `ParseMCPBridgeEnv` parser. Whenever any one of the three variables is set, all three are required:
  - `TURING_HARNESS_MCP_BRIDGE_URL` (clean local/loopback URL accepted by `ParseLocalEndpoint`; use `http://host.docker.internal:<port>/...` for the containerized Compose runtime where `127.0.0.1` names the container itself, and `http://127.0.0.1:<port>/...` for the host-run `turing-harness-worker`)
  - `TURING_HARNESS_MCP_BRIDGE_TOKEN` (non-empty clean single-line bearer token, ≤4096 bytes)
  - `TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS` (comma-separated explicit tool allowlist; blank entries are ignored and duplicates deduplicated, while an empty allowlist or any malformed tool name fails closed at startup and in the runtime's `check-config`).
  Workers with a validated bridge advertise `supports_mcp_bridge = true` on `AdvertisedHarnessProfile` (`harnesses.proto` field `8`). Note that `ParseMCPBridgeEnv`, `./turing harness status` (`configured`), and Flutter's `MCP bridge ready` chip report validated configuration rather than live bridge reachability.

## Governance Modes, Egress Consent, and Memory Isolation

- **Mutual exclusion (transactional):** A chat session always has at most one active destination: Local Engine (`session_local_engine`), Cloud Model Provider (`session_external_agent`), or External Agent Harness (`session_agent_harnesses`). Switching to any one atomically clears the others.
- **Per-run egress consent (mandatory) & `turing-acp` harness disclosure parity:** Every harness turn requires `ChatService.PrepareRemoteEgress` and a signed `RunEgressDecision` binding `agent_harness_id`, `agent_harness_vendor`, `agent_harness_transport`, `agent_harness_profile_id`, `agent_harness_governance_mode`, `agent_harness_mcp_bridge_enabled`, `agent_harness_ephemeral_session`, and canonical destination host (`harness:<vendor>/<profile_id>`, or `harness:<vendor>/<profile_id>@<remote_host>` for `http_acp`). Mutating any of those fields between `PrepareRemoteEgress` and `SendMessage` fails closed with `FailedPrecondition`. The optional local editor adapter (`cmd/turing-acp`) projects all 7 harness identity, governance, bridge, and ephemeral-session disclosure fields (`agentHarnessId`, `agentHarnessVendor`, `agentHarnessTransport`, `agentHarnessProfileId`, `agentHarnessGovernanceMode`, `agentHarnessEphemeralSession`, `agentHarnessMcpBridgeEnabled`, plus `externalAgentId` for cloud model providers) alongside the core challenge, destination, `dataCategories`, and `selectedTools` fields on `RemoteEgressDisclosure` (`-32010`); per-item memory note, skill, MCP server, integration, web, webhook, A2A, and attachment details are not projected individually by `turing-acp` and appear only through `dataCategories`.
- **Governance modes:**
  - `turing_mcp_only` (safe default): disables or restricts the harness's native host tools and denies non-Turing reverse ACP permissions fail-closed. Workers must advertise `supports_turing_mcp_only = true` to claim these runs.
  - `harness_managed_disclosed`: explicit opt-in permitting the harness's own built-in tools and ACP permission approvals under elevated egress disclosure (`TOOL_SCHEMAS`, `TOOL_ARGUMENTS`, `TOOL_RESULTS`).
- **Turing MCP bridge enforcement (applies in either governance mode):** Whenever `turing_mcp_bridge_enabled = true`, `TOOL_SCHEMAS`, `TOOL_ARGUMENTS`, and `TOOL_RESULTS` are explicitly disclosed and bound in the signed egress decision, and a single connected worker must satisfy all required capabilities (`supports_mcp_bridge = true`, plus `supports_turing_mcp_only = true` when in `turing_mcp_only`; the orchestrator never synthesizes capabilities across distinct workers) for `profile_available`, `ValidateRouting`, pre-delivery rechecks, and job claiming. Harnesses with `turing_mcp_bridge_enabled = true` and no bridge-capable worker report `profile_available = false` and are refused at `PrepareRemoteEgress` (configure a bridge or turn `turing_mcp_bridge_enabled` off). Flutter's **Providers → Cloud Agent Providers (Harnesses)** surfaces `MCP bridge ready` / `No MCP bridge` availability chips and inline mismatch warnings, and the runtime (`executeAgentHarness`) independently fails closed before recall with `harness_governance_violation` if a job requiring the bridge ever arrives without one configured.
- **`MEM-017` & recall defaults:** `local_only` pinned memory (`persona.md` / `profile.md`) is withheld unless explicitly overridden for the harness's destination host and independently re-verified on the runtime before spawning any subprocess or dialing any `http_acp` endpoint. Cross-session recall defaults OFF (`allow_external_agent_recall = false`), specialist delegation stays OFF, attachments are refused before enqueue, watch-thread sessions refuse harness routing, and unattended automations refuse harness-routed sessions fail-closed (`automation.remote_egress_blocked`).
- **Ephemeral sessions:** `ephemeral_session_mode` controls whether the vendor CLI runs in ephemeral/no-persistence mode (persisted in SQLite with `DEFAULT 1`, bound in the signed egress decision).
- **Audit trail:** Harness lifecycle and conversation-routing changes emit content-free `agent_harness.created`, `agent_harness.updated`, `agent_harness.deleted`, `session.agent_harness.set`, and `session.agent_harness.cleared` audit rows projected by `AuditService` under the **Agent harness** family in Flutter's Audit viewer (with per-session rows scrubbed on session deletion; see [Audit Read API](audit-read-api.md)).
- **Cancellation (`CXL-001`):** Run cancellation and early execution exits immediately cancel the harness child context, terminating the entire process group (`SIGTERM` -> grace -> `SIGKILL -pgid`).
