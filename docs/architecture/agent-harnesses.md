# External Agent Harness Providers

Turing's local inference engines (Ollama, DS4, local OpenAI-compatible) keep every turn on this machine. External **Agent Harnesses** are an explicit opt-in capability allowing users to route individual chat conversations to third-party coding/agent harnesses — **Claude Code** (`claude`), **OpenAI Codex** (`codex`), **GitHub Copilot** (`copilot`), **Antigravity** (`antigravity`), or a custom **ACP** harness (`acp_custom`) — while preserving Turing's per-run remote egress consent, `MEM-017` memory sensitivity isolation, and audit guarantees.

External agent harnesses are strictly separate from Turing's outbound integrations (GitHub, mail, calendar, Dots MCP Events, webhooks, A2A peers, or channel gateways). See [Providers, external agent harnesses, and other-agent integrations](providers-and-harnesses.md) for the four-plane overview and [docs/NORTH_STAR.md](../NORTH_STAR.md) for the canonical roadmap.

## Feature Flag and Least-Privilege Configuration

- **`TURING_AGENT_HARNESS_ENABLED`** (orchestrator-only, default `false`): gates session routing (`SetSessionAgentHarness`), pre-enqueue routing validation (`ROUTING_REQUIREMENT_KIND_AGENT_HARNESS`), and worker job claiming. When `false`, existing harness entries remain inspectable/deletable (`feature_enabled = false`), but no session can be routed to or executed on a harness.
- **`TURING_HARNESS_PROFILES_JSON`** (runtime / host-worker only, empty by default): strict JSON array of operator-configured `Profile` objects (`profile_id`, `vendor`, `display_name`, `transport`, `command`/`fixed_args` or `endpoint_url`, `allowed_env_vars`, `default_model`, `supports_turing_mcp_only`, `work_dir`, `timeout_ms`). The orchestrator never parses or holds host command specs or credentials; SQLite stores only `profile_id` and governance metadata (migration `0067_agent_harnesses.sql`).
- At containerized runtime startup (`agent-runtime-go/cmd/runtime`), each configured profile is checked with `ValidateWithLookup` so host-only CLI paths unavailable inside the container are skipped rather than falsely advertised.

## Host Worker (`cmd/turing-harness-worker`) & CLI Detection

Because the default Compose stack runs `turing-agent-runtime-general` inside a hardened container without access to host CLIs or host OAuth sessions, users can discover local CLIs and run the lightweight host worker directly on the host:

```bash
# 1. Inspect installed CLIs without executing them and print example profile JSON
cd turing-backend && ./turing harness detect [--json]

# 2. Run the host-side harness worker (opt-in auto-detect or --profiles-file / TURING_HARNESS_PROFILES_JSON)
TURING_RUNTIME_TOKEN="<runtime-token>" \
  ORCHESTRATOR_GRPC_ADDR="127.0.0.1:3001" \
  go run ./cmd/turing-harness-worker --auto-detect
```

### Connectivity & Trust Boundary

- By default, `turing-backend/infra/docker-compose.yml` publishes only `:3000` (public gRPC) and keeps `:3001` (internal runtime gRPC) on the internal Docker network. To connect a host `turing-harness-worker` against a containerized orchestrator, either run the orchestrator natively on loopback or add an operator-managed loopback-only Compose override publishing `127.0.0.1:3001:3001`.
- `turing-harness-worker` authenticates with `TURING_RUNTIME_TOKEN`. All child harness processes run under F7 empty-allowlist environment scrubbing (`BuildScrubbedEnv`, blocking `TURING_*`, `MCP_*`, `DATABASE_*`, `LD_*`, `DYLD_*`). Note that under `harness_managed_disclosed`, the external CLI runs as the same OS user with its own host tools; run `turing-harness-worker` under a dedicated OS account if stronger OS-user isolation from the parent process is desired.
- Optional loopback Turing MCP bridge attachment on both `turing-agent-runtime-general` and `turing-harness-worker` requires all three environment variables when any one is set: `TURING_HARNESS_MCP_BRIDGE_URL` (clean loopback URL), `TURING_HARNESS_MCP_BRIDGE_TOKEN`, and `TURING_HARNESS_MCP_BRIDGE_ALLOWED_TOOLS` (comma-separated explicit tool allowlist — partial or invalid configs fail closed at startup/`check-config`). Workers with a validated bridge advertise `supports_mcp_bridge = true` on their harness profiles.

## Governance Modes, Egress Consent, and Memory Isolation

- **Mutual exclusion (transactional):** A chat session always has at most one active destination: Local Engine (`session_local_engine`), Cloud Model Provider (`session_external_agent`), or External Agent Harness (`session_agent_harnesses`). Switching to any one atomically clears the others.
- **Per-run egress consent (mandatory):** Every harness turn requires `ChatService.PrepareRemoteEgress` and a signed `RunEgressDecision` binding `agent_harness_id`, `agent_harness_vendor`, `agent_harness_transport`, `agent_harness_profile_id`, `agent_harness_governance_mode`, `agent_harness_mcp_bridge_enabled`, `agent_harness_ephemeral_session`, and canonical destination host (`harness:<vendor>/<profile_id>`, or `harness:<vendor>/<profile_id>@<remote_host>` for `http_acp`). Mutating any of those fields between `PrepareRemoteEgress` and `SendMessage` fails closed with `FailedPrecondition`.
- **Governance modes:**
  - `turing_mcp_only` (safe default): disables or restricts the harness's native host tools and denies non-Turing reverse ACP permissions fail-closed. Workers must advertise `supports_turing_mcp_only = true` to claim these runs. Whenever `turing_mcp_bridge_enabled = true`, `TOOL_SCHEMAS`, `TOOL_ARGUMENTS`, and `TOOL_RESULTS` are explicitly disclosed and bound in the signed egress decision, workers must advertise `supports_mcp_bridge = true` for `profile_available`, `ValidateRouting`, pre-delivery rechecks, and job claiming (harnesses with `turing_mcp_bridge_enabled = true` and no bridge-capable worker report `profile_available = false` and are refused at `PrepareRemoteEgress` — configure a bridge or turn `turing_mcp_bridge_enabled` off), and the runtime independently fails closed with `harness_governance_violation` if a job requiring the bridge ever arrives without one configured.
  - `harness_managed_disclosed`: explicit opt-in permitting the harness's own built-in tools and ACP permission approvals under elevated egress disclosure (`TOOL_SCHEMAS`, `TOOL_ARGUMENTS`, `TOOL_RESULTS`).
- **`MEM-017` & recall defaults:** `local_only` pinned memory (`persona.md` / `profile.md`) is withheld unless explicitly overridden for the harness's destination host and independently re-verified on the runtime before spawning any subprocess or dialing any `http_acp` endpoint. Cross-session recall defaults OFF (`allow_external_agent_recall = false`), specialist delegation stays OFF, attachments are refused before enqueue, watch-thread sessions refuse harness routing, and unattended automations refuse harness-routed sessions fail-closed (`automation.remote_egress_blocked`).
- **Ephemeral sessions:** `ephemeral_session_mode` controls whether the vendor CLI runs in ephemeral/no-persistence mode (persisted in SQLite with `DEFAULT 1`, bound in the signed egress decision).
- **Cancellation (`CXL-001`):** Run cancellation and early execution exits immediately cancel the harness child context, terminating the entire process group (`SIGTERM` -> grace -> `SIGKILL -pgid`).
