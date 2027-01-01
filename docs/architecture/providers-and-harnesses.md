# Providers, External Agent Harnesses, and Other-Agent Integrations

TuringAgent separates **what powers Turing itself** from **other standalone
agents that Turing integrates with**. Every conversation routes to exactly one
execution plane at a time, and every boundary that crosses off this machine
passes through Turing's explicit consent, policy, `MEM-017` sensitivity, and
audit membrane.

For the canonical roadmap and guarded capability inventory, see
[docs/NORTH_STAR.md](../NORTH_STAR.md).

## Four Trust Planes at a Glance

```mermaid
flowchart LR
  User["User Conversation (one active route at a time)"]
  Membrane["Go Orchestrator<br/>Consent · MEM-017 · Policy · Audit"]

  subgraph P1A["Plane 1A — Local Model Engines (Consent-Free)"]
    Ollama["Ollama"]
    DS4["DS4"]
    LocalOAI["Local OpenAI-compatible"]
  end

  subgraph P1B["Plane 1B — Cloud Model Providers (Per-Run Consent)"]
    CloudLLM["Anthropic · OpenAI · Google Gemini · xAI · Other"]
  end

  subgraph P2["Plane 2 — Cloud Agent Harnesses (Opt-In + Per-Run Consent)"]
    Harness["Claude · Codex · Copilot · Antigravity · Custom ACP<br/>(turing-harness-worker / ACP stdio / CLI exec / HTTP ACP)"]
  end

  subgraph P3["Plane 3 — Integrations with Other Agents (Separate Trust Plane)"]
    OtherAgents["OpenAI Dots · Claude Duet · Grok Bots · Gemini Spark<br/>Inbound MCP / MCP Events · A2A v1.0 Peers · Webhooks"]
  end

  User --> Membrane
  Membrane -->|"0066 session_local_engine"| P1A
  Membrane -->|"session_external_agent + RunEgressDecision"| P1B
  Membrane -->|"0067 session_agent_harnesses + RunEgressDecision"| P2
  OtherAgents <-->|"Scoped bearer / OAuth 2.1 / A2A / Blind Relay"| Membrane
```

| Plane | What it is | Examples | Who owns tool loop & approvals? | Consent & memory boundary | App surface |
| --- | --- | --- | --- | --- | --- |
| **Plane 1A: Local Model Engines** | Same-machine inference engines serving Turing | **DS4**, **Ollama**, local OpenAI-compatible (`llama.cpp`, LM Studio, Lemonade, vLLM) | Turing orchestrator + runtime | **Zero remote-model consent** (`ParseLocalEndpoint` enforced; LAN/remote refused). Full local memory access. | **Providers → Local Model Providers** & conversation route bar |
| **Plane 1B: Cloud Model Providers** | External LLM APIs serving Turing | **Anthropic** (Messages), **OpenAI** (Responses/Chat), **Google Gemini**, **xAI**, Other OpenAI-compatible | Turing orchestrator + runtime | Mandatory per-run `PrepareRemoteEgress` + signed `RunEgressDecision`. `MEM-017` blocks `local_only` memory by default. | **Providers → Cloud Model Providers** & conversation route bar |
| **Plane 2: Cloud Agent Harnesses** | Opt-in third-party coding/agent runtimes delegated a conversation | **Claude Code**, **Codex**, **GitHub Copilot**, **Antigravity**, **Custom ACP** | Governed by mode: `turing_mcp_only` (safe default) vs. `harness_managed_disclosed` | Opt-in (`TURING_AGENT_HARNESS_ENABLED=false` default). Mandatory per-run `PrepareRemoteEgress` + signed harness binding. `MEM-017` enforced; cross-session recall & delegation OFF; automations refused. | **Providers → Cloud Agent Providers**, conversation route bar, `./turing harness detect`, `cmd/turing-harness-worker` |
| **Plane 3: Integrations with Other Agents** | Separate standalone agents talking *to* or *with* Turing | **OpenAI Dots**, **Claude Duet**, **Grok Bots**, **Gemini Spark**, **A2A v1.0 Peers**, governed **Webhooks** | Separate external agent; Turing enforces strict inbound/outbound scopes and native-app approvals | Scoped per-client tokens / OAuth 2.1 + PKCE / A2A peer credentials; `MEM-017` `agent_shareable` isolation. **Never** widens or bypasses Planes 1A/1B/2 routing or consent. | **Agents** & **MCPs** |

---

## Plane 1A — Local Model Engines (`DS4`, `Ollama`, Local OpenAI-Compatible)

Turing supports running **multiple local engines concurrently** on the same
machine (migration `0066_session_local_engine.sql`, shipped in `#280`):

- **Configuration:** Set the primary engine via `TURING_LOCAL_ENGINE=ollama|ds4|openai`
  and `TURING_LOCAL_*`, and optionally configure concurrent secondary engines
  via `TURING_DS4_URL` / `TURING_DS4_MODEL` / `TURING_DS4_*` or
  `TURING_OLLAMA_URL` / `TURING_OLLAMA_MODEL` / `TURING_OLLAMA_*`.
- **Same-machine confinement:** Every local engine URL is validated with
  `ParseLocalEndpoint` (`localhost`, `127.0.0.1`, `[::1]`, or
  `host.docker.internal`). LAN and internet addresses are refused.
- **Discovery and per-conversation switching:** `SessionService.GetConfig`
  exposes `local_engines` (`LocalEngineDescriptor` list) and
  `default_local_engine_id`. Conversations can pin an engine via
  `SessionService.SetSessionLocalEngine` (`GetSessionLocalEngine` /
  `ClearSessionLocalEngine`) or override one turn with
  `SendMessageRequest.local_engine_id` — all with **zero remote-model egress
  consent**.
- **CLI:** `./turing engine detect`, `./turing engine use ds4|ollama|openai`,
  and `./turing engine check`. See [Local inference engines](local-engines.md).

---

## Plane 1B — Cloud Model Providers (`PROV-001`)

Cloud Model Providers (`ExternalAgentService`) let a user route a conversation
to a remote LLM API while **Turing retains full ownership** of the tool loop,
approval previews, sandboxed file tools, skills, memory vault, and per-agent
context/output token budgets:

- Native wire adapters for **Anthropic Messages**, **OpenAI Responses**,
  **Google Gemini**, and **OpenAI Chat Completions** (xAI and generic
  OpenAI-compatible APIs).
- Every turn requires a fresh `ChatService.PrepareRemoteEgress` disclosure and
  acknowledged signed `RunEgressDecision` binding the exact endpoint, model,
  selected tools, skills fingerprint, and memory fingerprint.
- `MEM-017` excludes `local_only` memory (`profile.md` and `local_only`
  beliefs) unless explicitly overridden for that destination. Cross-session
  recall and local-only specialist delegation remain off by default on remote
  conversations unless explicitly opted in.
- See [Remote egress policy](remote-egress-policy.md).

---

## Plane 2 — Pluggable Cloud Agent Harness Providers

External Agent Harnesses (`AgentHarnessService`, migration
`0067_agent_harnesses.sql`, shipped in `#281` and `#283`) are an **opt-in**
execution plane for users who want to route an interactive conversation to a
third-party agent harness (**Claude Code**, **Codex**, **GitHub Copilot**,
**Antigravity**, or a custom **ACP** harness):

- **Off by default:** `TURING_AGENT_HARNESS_ENABLED=false` (orchestrator-only).
  When disabled, no session can route to or execute on a harness.
- **Host-vetted allowlists only:** Harness commands, arguments, and endpoints
  live exclusively in operator-configured `TURING_HARNESS_PROFILES_JSON` on the
  runtime or standalone host worker (`cmd/turing-harness-worker`). SQLite
  stores only the `profile_id` and governance preferences — never arbitrary
  commands or credentials. Discover installed host CLIs without executing them
  via `./turing harness detect`.
- **Two governance modes:**
  - `turing_mcp_only` (safe default): disables or restricts the harness's
    native host tools, denies reverse ACP `session/request_permission` requests
    for non-Turing host tools fail-closed, and rejects reverse `fs/*` /
    `terminal/*` calls.
  - `harness_managed_disclosed` (explicit opt-in): allows the harness's own
    tools under elevated per-run egress disclosure (`TOOL_SCHEMAS`,
    `TOOL_ARGUMENTS`, `TOOL_RESULTS`).
- **Signed consent & vendor session-retention caveats:** Every harness turn
  requires `PrepareRemoteEgress` and a signed `RunEgressDecision` binding
  harness ID, vendor, transport, profile, governance mode,
  `turing_mcp_bridge_enabled`, `ephemeral_session_mode` (default `true` to
  request vendor no-persistence/ephemeral mode; deleting a Turing conversation
  does not erase vendor-side copies if a vendor persists transcripts), and
  canonical destination host (`harness:<vendor>/<profile_id>`, plus
  `@<remote_host>` for `http_acp`).
- **Hard security invariants:** `F7` empty-allowlist env scrubbing on every
  child process; `MEM-017` `local_only` exclusion; default-off cross-session
  recall; zero specialist delegation; attachments refused before enqueue;
  unattended automations refused fail-closed (`automation.remote_egress_blocked`);
  `CXL-001` process-group termination on cancellation (`SIGTERM` -> `SIGKILL
  -pgid`); and cascading `session_agent_harnesses` cleanup on `DeleteSession`.
- See [External agent harness providers](agent-harnesses.md) for full
  configuration, host-worker setup, and trust-boundary details.

---

## Three-Way Transactional Mutual Exclusion

A chat conversation always has **at most one** active destination across
`session_local_engine`, `session_external_agent`, and
`session_agent_harnesses`:

- Calling `SessionService.SetSessionLocalEngine` atomically clears any
  `session_external_agent` and `session_agent_harnesses` row for that session.
- Calling `ExternalAgentService.SetSessionAgent` atomically clears any
  `session_local_engine` and `session_agent_harnesses` row for that session.
- Calling `AgentHarnessService.SetSessionAgentHarness` atomically clears any
  `session_local_engine` and `session_external_agent` row for that session.
- Clearing the active override returns the conversation to the runtime's
  default local engine (`default_local_engine_id`).

---

## Plane 3 — Integrations with Other Agents (Strict Isolation)

Turing's bridges to **other standalone agents** — **OpenAI Dots** (Inbound MCP
+ MCP Events), **Claude Duet**, **Grok Bots**, **Gemini Spark**, **Outbound &
Inbound A2A v1.0 peers**, and governed **Webhooks** — belong to a completely
separate trust plane from the providers powering Turing itself:

- Registering, enabling, or granting `egress_granted=true` on an Inbound MCP
  client or Inbound A2A peer **never** modifies `GetConfig.local_engines`,
  `ListExternalAgents`, `ListAgentHarnesses`, or `ListAvailableHarnessProfiles`.
- Active Plane 3 bridges **never** add remote-egress consent prompts to local
  DS4/Ollama conversations and **never** satisfy or bypass per-run
  `PrepareRemoteEgress` consent on Cloud Model Provider or Cloud Agent Harness
  conversations.
- Switching a conversation between local engines, cloud models, and agent
  harnesses **never** widens scopes or session allowlists on Plane 3 bridges.
- See [Always-on agent bridges and private reachability](always-on-agent-bridges.md).
