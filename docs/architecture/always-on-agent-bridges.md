# Always-On Agent Bridges and Private Reachability Runbook

This operator guide documents the shipped TuringAgent architecture for
connecting always-on external agent platforms (**OpenAI Dots**, **Claude Duet**,
**Grok Bot (xAI)**, and **Gemini Spark / Google Cloud Gemini Platform**),
outbound-only direct-message channels (**Slack Socket Mode** and **Telegram Long
Polling**), and remote mobile/proxy reachability (**Tailscale Serve**,
**Cloudflare Tunnel**, and the optional **`turing-relay`** opaque-envelope blind
relay) without ever exposing raw Turing orchestrator ports to the public
internet.

For the canonical roadmap and capability status inventory, see
[docs/NORTH_STAR.md](../NORTH_STAR.md). For device pairing and TLS/mTLS
internals, see [device-identity-tls.md](device-identity-tls.md).

---

## 1. Security Invariants and Loopback Architecture

Every TuringAgent listener stays **loopback-only** (`127.0.0.1`) by default.
Never publish ports `3000`, `3002`, or `3003` directly to `0.0.0.0` on the
public internet.

| Surface | Default Listener | Opt-In Flag | Auth & Authorization |
|---|---|---|---|
| Public gRPC API | `127.0.0.1:3000` (`ORCHESTRATOR_PUBLIC_PORT`) | Always on (loopback) | Loopback `TURING_CLIENT_API_KEY` (restricted to loopback when TLS is enabled) + `SEC-001` paired Ed25519 devices (`tdt_...`, 15m TTL, explicit `DeviceScope`) |
| Inbound MCP (`MCPX-001` / `MCPX-002` / `MCPP-008` / MCP Events) | `127.0.0.1:3002` (`TURING_MCP_SERVER_PORT`) | `TURING_MCP_SERVER_ENABLED=true` | SHA-256 hashed per-client bearer tokens OR opt-in OAuth 2.1 + PKCE (`S256`, owner-approved via `ApproveInboundMcpOAuthRequest`); zero scopes and `egress_granted=false` by default; `Origin` refused unless allowlisted |
| Inbound A2A v1.0 (`A2A-002`) | `127.0.0.1:3003` (`TURING_INBOUND_A2A_PORT`) | `TURING_INBOUND_A2A_ENABLED=true` | Registered peer credentials (`InboundA2aService`); zero anonymous capability; explicit `allowed_tools`, `allowed_skills`, and rate ceilings; `A2A-Version: 1.0` required |
| Outbound A2A v1.0 (`A2A-001`) | Outbound HTTPS only | Registered via `A2aService` | Sealed peer credentials, Agent Card validation, SSRF-pinned `NoRedirectClient`, per-run egress consent, `approval_required` default policy |
| Outbound Governed Webhooks | Outbound HTTPS only | Registered via `WebhookService` | Sealed Bearer or Standard Webhooks `whsec_` HMAC-SHA256, SSRF-pinned `NoRedirectClient`, per-run `WebhookEgressDestination` consent, `approval_required` default policy |
| Direct-Message Channels (`CHN-SL-001`, `CHN-TG-001`) | Outbound-only (`wss://` / HTTPS long-poll) | `TURING_SLACK_SOCKET_MODE_ENABLED=true`, `TURING_TELEGRAM_POLLING_ENABLED=true` | Exact owner-only DM binding, sealed tokens (`TURING_INTEGRATION_KEY`), durable F14/F21 delivery ledger, native-app approvals only |

### Shared non-negotiable rules

1. **Zero plaintext custody on intermediate relays:** If you deploy
   `turing-relay`, it sees only opaque AES-256-GCM ciphertext, routing IDs,
   size, and TTL — never plaintext prompts, tool output, memory, or keys.
2. **Native-app approval authority:** Neither inbound MCP clients, inbound A2A
   peers, nor Slack/Telegram direct messages can approve mutating tool calls.
   All approvals stay in Turing's native app (desktop or `SEC-001` paired
   mobile device holding `DEVICE_SCOPE_APPROVALS`).
3. **Fail-closed memory isolation (`MEM-017` + `MEM-008`):** Private
   `local_only` beliefs, `persona.md`, `profile.md`, and inbox proposals never
   leave Turing over any external bridge without explicit per-destination
   consent (see [Section 8](#8-memory-isolation-and-revocation-mem-017)).
4. **Immediate revocation:** Revoking a device (`RevokeDevice`), MCP client
   (`RevokeInboundMcpClient`), MCP Events subscription
   (`RevokeInboundMcpEventSubscription`), A2A peer (`RevokeInboundA2aPeer`),
   webhook (`RevokeWebhook`), or channel binding (`RevokeChannelBinding`) takes
   effect immediately and cancels open streams or in-flight callbacks.

---

## 2. Private Reachability Patterns (No Direct Public Orchestrator Port)

Choose one of three private reachability topologies depending on whether the
caller is on your private tailnet, a vendor cloud requiring an HTTPS callback
endpoint, or a remote paired device traversing untrusted networks.

### Option A: Tailscale Serve (Recommended for private devices and LAN/tailnet agents)

Keep Turing bound to `127.0.0.1` and expose selected services strictly inside
your tailnet.

**Native host deployment** (where `127.0.0.1:3000/3002/3003` are on the host
loopback):

```bash
# Public gRPC with SEC-001 TLS/mTLS passthrough (orchestrator terminates TLS itself;
# desktop key stays loopback-only and remote peers use paired Ed25519 device tokens)
tailscale serve --bg --tcp=443 tcp://127.0.0.1:3000

# Optional: Inbound MCP on tailnet HTTPS (for private agents on your tailnet)
tailscale serve --bg --https=8443 http://127.0.0.1:3002

# Optional: Inbound A2A v1.0 on tailnet HTTPS
tailscale serve --bg --https=8444 http://127.0.0.1:3003
```

**Docker Compose deployment:** `127.0.0.1:3002` (MCP) and `127.0.0.1:3003`
(A2A) bind strictly to loopback *inside* the `turing-orchestrator` container
and are intentionally not published to the host. To expose them over Tailscale,
attach a Tailscale sidecar sharing the orchestrator's network namespace:

```yaml
services:
  turing-tailscale:
    image: tailscale/tailscale:stable
    network_mode: "service:turing-orchestrator"
    # Serve config inside the sidecar targets 127.0.0.1:3000 / :3002 / :3003
    # directly within turing-orchestrator's shared loopback namespace.
```

Because Tailscale Serve requires tailnet membership, no public port is opened
on your router or host firewall.

### Option B: Cloudflare Tunnel (Required when vendor clouds must call HTTPS)

Cloud-hosted agent platforms (**OpenAI Dots**, **Claude Duet**, **Grok Bot**,
**Gemini Spark**) need a canonical HTTPS hostname to call `/mcp`, `/oauth/*`,
or `/message:send`. Use an outbound-only `cloudflared` tunnel so the host
firewall accepts **zero** inbound connections:

- **Under Docker Compose (required for `:3002` and `:3003`):** Run
  `cloudflared` as a sidecar sharing `turing-orchestrator`'s network namespace
  so it can reach container-local `127.0.0.1:3002` and `127.0.0.1:3003` without
  publishing either port to the host:

  ```yaml
  services:
    turing-cloudflared:
      image: cloudflare/cloudflared:latest
      network_mode: "service:turing-orchestrator"
      command: tunnel --no-autoupdate run
      environment:
        TUNNEL_TOKEN: ${CLOUDFLARED_TUNNEL_TOKEN}
  ```

- **Under native host runs:** `cloudflared` can run directly on the host
  targeting `http://127.0.0.1:3002` and `http://127.0.0.1:3003`.

1. Create a named tunnel (`cloudflared tunnel create turing-bridge`) and map
   separate hostnames to loopback targets only:
   - `https://mcp.yourdomain.example` → `http://127.0.0.1:3002`
   - `https://a2a.yourdomain.example` → `http://127.0.0.1:3003`
   - Never map `127.0.0.1:3001` (internal gRPC) to any tunnel!
2. Set `TURING_MCP_SERVER_PUBLIC_URL=https://mcp.yourdomain.example` (required
   for OAuth 2.1 metadata) and
   `TURING_INBOUND_A2A_PUBLIC_URL=https://a2a.yourdomain.example` in
   `turing-backend/.env`.
3. Optionally layer Cloudflare Zero Trust Access service tokens or mTLS in front
   of `/mcp` and `/message:send`, while keeping Turing's own OAuth 2.1 / scoped
   peer authentication enabled (defense in depth).

### Option C: Opaque-Envelope Blind Relay (`turing-relay` + Native Orchestrator Hub Bridge, `MOB-002` + `MCPX-002`)

> **Shipped scope note:** `turing-backend/internal/blindrelay`,
> `turing-backend/cmd/turing-relay` (`keygen`, `serve`, `status`,
> `register-peer`, `revoke-peer`, and **`edge-proxy`**), the opt-in
> **orchestrator blind-relay hub bridge** (`TURING_BLIND_RELAY_ENABLED=true`,
> `orchestrator-go/internal/service/relaybridge`), and the **native pure-Dart
> Flutter blind-relay client transport** (`Settings → Private relay (MOB-002)`,
> `lib/networking/blind_relay_*.dart`) are shipped end-to-end. The home hub
> opens **zero public ports** and polls the blind relay outbound over HTTPS
> (`NoRedirectClient`, TLS ≥ 1.2), forwarding strictly allowlisted inner
> `inboundmcp`, `inbounda2a`, and `SEC-001` paired-device unary gRPC requests
> through Turing's full auth, `MEM-017`, egress, and native-approval membrane
> (never accepting `TURING_CLIENT_API_KEY` over the relay). Mobile Flutter
> clients can connect either directly over HTTPS/TLS+pinning (Option A) or
> end-to-end encrypted through `turing-relay` (Option C).

When a paired remote client or cloud edge proxy must reach the home hub across
untrusted networks without opening any inbound port on the home router or host
firewall, deploy `turing-relay` together with the orchestrator's opt-in hub
bridge:

#### Trust Custody Boundaries (Be Explicit)

| Component | What It Sees | Custody Model |
|---|---|---|
| **Blind relay (`turing-relay serve`)** | **Ciphertext only** (AES-256-GCM), `envelope_id`, `sender_id`, `recipient_id`, timestamps, byte size, and pinned Ed25519 public keys | **Zero plaintext custody.** Never holds X25519 private keys, cannot decrypt, forge, reroute, extend TTLs, or mint credentials. |
| **Native paired peer (`blindrelay.Client`)** | Plaintext strictly inside the endpoint; E2E encrypted to the home hub's X25519 key | **End-to-end encrypted** from peer to home hub; neither the relay nor any transit network sees plaintext. |
| **Edge HTTPS adapter (`turing-relay edge-proxy`)** | Decrypts strictly on the operator's cloud edge node to translate standard vendor HTTPS (**OpenAI Dots**, **Claude Duet**, **Grok Bot**, **Gemini Spark**) ↔ E2E blind-relay envelopes | **Same trust plane as any TLS reverse proxy or Cloudflare Tunnel**, while keeping the blind relay itself completely blind and keeping the home orchestrator behind **zero public ports**. Every inner request still carries and must pass Turing's own OAuth 2.1 / scoped bearer / A2A peer auth, `Origin` allowlist, `MEM-017` sensitivity, and native-app approval flow. |

- **End-to-end crypto:** Ephemeral `X25519` ECDH + `HKDF-SHA256` + `AES-256-GCM`
  AEAD with canonical AAD binding (`version`, `envelope_id`, `sender_id`,
  `recipient_id`, timestamps, ephemeral pubkey, salt, nonce) and sender
  `Ed25519` signature over metadata + `SHA-256(ciphertext)`.
- **Zero relay custody & zero key minting:** The relay receives only public
  `Ed25519` keys. It holds no `X25519` private keys, cannot decrypt or forge
  envelopes, cannot reroute or extend TTLs, and cannot mint identities.
- **Strict bounds & durable revocation:** Bounded per-recipient queue depth
  (default `64`), per-sender hub quota (default `32`), per-envelope ciphertext
  cap (default `64 KiB`, hard cap `256 KiB`), global byte cap (default
  `16 MiB`), strict max TTL (default `5m`) with automatic ciphertext-wiping
  expiry sweeps, explicit `DELETE /v1/envelopes/{id}` after local decrypt +
  fail-closed replay-guard recording, and durable revocation state persisted
  atomically (`0600`) via `--revocation-state`.
- **Visible health & content-free audit:** When `TURING_BLIND_RELAY_ENABLED=true`,
  `HealthService.Check` exposes an optional `blind_relay` component (`Required: false`)
  with last-poll timestamp, envelope counts, active peer count, and degraded/outage
  remediation — so a relay outage visibly degrades readiness without affecting
  local chat. State changes and rejections write content-free audit entries
  (`blind_relay.connected`, `blind_relay.outage`, `blind_relay.envelope.rejected`,
  `blind_relay.peer.revoked`).

```bash
# 1. Generate out-of-band Ed25519 + X25519 identities on each endpoint (mode 0600 required for private keys)
go run ./turing-backend/cmd/turing-relay keygen --id hub-home --out ~/.turing/hub-relay.json
go run ./turing-backend/cmd/turing-relay keygen --id edge-1   --out ~/.turing/edge-relay.json

# Export the home hub's public-only bundle (edge-proxy refuses files carrying private keys!)
go run ./turing-backend/cmd/turing-relay export-pub --in ~/.turing/hub-relay.json --out ~/.turing/hub-pub.json
go run ./turing-backend/cmd/turing-relay export-pub --in ~/.turing/edge-relay.json --out ~/.turing/edge-pub.json
# Place edge-pub.json's entry in the hub's peers.json:
#   {"peers":[{"id":"edge-1","ed25519_public":"...","x25519_public":"...","allowed_targets":["mcp","a2a"]}]}

# 2. Run the blind relay with TLS and durable revocation state (public Ed25519 keys ONLY).
#    You may pass static --peer flags and/or let the hub bridge auto-register
#    active non-revoked peers from peers.json on connect/reconnect.
go run ./turing-backend/cmd/turing-relay serve \
  --listen 0.0.0.0:3004 \
  --tls-cert /etc/turing-relay/fullchain.pem \
  --tls-key  /etc/turing-relay/privkey.pem \
  --revocation-state /var/lib/turing-relay/revocations.json \
  --hub-id hub-home \
  --hub-ed25519-pub "<hub_ed25519_public_b64>" \
  --peer "edge-1=<edge_ed25519_public_b64>" \
  --max-queue-depth 64 \
  --max-payload-bytes 65536 \
  --max-ttl 5m

# 3. Register/inspect/revoke peers dynamically using hub-signed CLI subcommands
go run ./turing-backend/cmd/turing-relay status \
  --relay https://relay.yourdomain.example \
  --hub-key-file ~/.turing/hub-relay.json

# 4. Enable the outbound-only hub bridge in the home orchestrator (turing-backend/.env).
#    Under Docker Compose, mount hub-relay.json (mode 0600, owned by HOST_UID)
#    and peers.json read-only via a Compose override.
# TURING_BLIND_RELAY_ENABLED=true
# TURING_BLIND_RELAY_URL=https://relay.yourdomain.example
# TURING_BLIND_RELAY_HUB_KEY_FILE=/run/turing-relay/hub-relay.json
# TURING_BLIND_RELAY_PEERS_FILE=/run/turing-relay/peers.json
# TURING_BLIND_RELAY_POLL_INTERVAL_MS=2000
# TURING_BLIND_RELAY_REQUEST_TIMEOUT_MS=30000
# TURING_BLIND_RELAY_ENVELOPE_TTL_MS=60000
# TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES=65536

# 5. Optional: run the paired cloud edge HTTPS adapter for Dots / Duet / Grok / Gemini
go run ./turing-backend/cmd/turing-relay edge-proxy \
  --listen 0.0.0.0:443 \
  --tls-cert /etc/turing-edge/fullchain.pem \
  --tls-key  /etc/turing-edge/privkey.pem \
  --relay https://relay.yourdomain.example \
  --peer-key-file /etc/turing-edge/edge-relay.json \
  --hub-pub-file  /etc/turing-edge/hub-pub.json \
  --target both \
  --request-timeout 30s \
  --max-payload-bytes 65536
```

Refusing plaintext HTTP on non-loopback addresses is enforced by default on
both `serve` and `edge-proxy` (pass `--allow-insecure-http` only when running
behind a local TLS terminator such as Caddy or Cloudflare Tunnel). Always
configure `--revocation-state` on `serve` in production so revoked peer IDs and
keys remain rejected across relay restarts.

---

## 3. Connecting OpenAI Dots (Inbound MCP `2026-07-28` + OAuth 2.1 + MCP Events)

OpenAI Dots integrates with TuringAgent using the shipped **dual-era Inbound MCP
server** (`service/inboundmcp`), **OAuth 2.1 + PKCE**, **`MCPP-008` server-side
Tasks**, and **OpenAI Dots MCP Events** (`events/list`, `events/subscribe`,
`events/unsubscribe`).

### Step 1: Enable Inbound MCP + OAuth 2.1 in `turing-backend/.env`

```dotenv
TURING_MCP_SERVER_ENABLED=true
TURING_MCP_SERVER_PORT=3002
TURING_MCP_SERVER_PUBLIC_URL=https://mcp.yourdomain.example
TURING_MCP_SERVER_ALLOWED_ORIGINS=https://chatgpt.com
TURING_MCP_OAUTH_ENABLED=true
# Optional: enable DCR only if Dots registers dynamically, with an EXACT redirect allowlist:
TURING_MCP_OAUTH_DCR_ENABLED=false
TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS=
```

Restart the orchestrator (`./turing restart`) and expose `127.0.0.1:3002` at
`https://mcp.yourdomain.example` via Cloudflare Tunnel (Option B).

### Step 2: Provision Client Identity and Explicit Scopes

Either:
- **Pre-registered client (recommended):** Call `InboundMcpService.CreateInboundMcpClient`
  from the Turing app / authenticated gRPC owner session with only the scopes
  Dots needs:
  - `memory:read` (`turing.memory.search` with hybrid lexical + CJK + local semantic search, `turing.memory.read` — `agent_shareable` beliefs and explicit per-client overrides only)
  - `memory:propose` (`turing.memory.propose` — inert inbox proposals only)
  - `tasks:submit` & `tasks:read` (`turing.tasks.submit`, `turing.tasks.status`, and modern `io.modelcontextprotocol/tasks` `tasks/get` / `tasks/cancel`)
  - `events:subscribe` (`events/list`, `events/subscribe`, `events/unsubscribe`)
  - `team:read` (`turing.team.list` — bounded metadata of active local specialist profiles only; never exposes raw instructions, disabled/ungranted profiles, or remote/egressing specialists)
  - `team:delegate` (`turing.tasks.delegate` — queues a bounded local specialist run in an explicitly allowed session under `MEM-017` `mcp_export`, `RunTriggerOriginExternalMCP`, native approval routing, and optional `MCPP-008` task handles; refuses remote-model and egressing profiles)
  - `memory:traces:read` (`turing.memory.traces` — bounded, content-free `MEM-012` run-scoped observability traces strictly for this client's own runs in permitted sessions; excludes suppressed belief rows so private beliefs cannot be probed)
  - Set `allowed_session_ids` to the specific chat sessions Dots may target,
    `egress_granted = true`, and a bounded `max_response_bytes`.
- **OAuth 2.1 + PKCE flow:** Point Dots at `https://mcp.yourdomain.example/mcp`.
  Dots discovers:
  - `GET /.well-known/oauth-protected-resource`
  - `GET /.well-known/oauth-authorization-server`
  - `GET /oauth/authorize` (PKCE `S256` mandatory)
  - `POST /oauth/token` & `POST /oauth/revoke`
  Approve the pending authorization in Turing via
  `ApproveInboundMcpOAuthRequest` (or deny via `DenyInboundMcpOAuthRequest`).
  DCR clients start with zero scopes and `egress_granted = false` until owner
  approval.

### Step 3: Wire MCP `2026-07-28`, Tasks, and Signed MCP Events

- **Protocol negotiation:** Dots probes `server/discover` with
  `Mcp-Protocol-Version: 2026-07-28` and `Mcp-Method` / `Mcp-Name` headers
  (legacy `2025-11-25` `initialize` is also supported).
- **Async work (`MCPP-008`):** Calling `turing.tasks.submit` or `turing.tasks.delegate`
  with modern task metadata returns `resultType: "task"` and an opaque, client-isolated task
  handle pollable via `tasks/get` and cancellable via `tasks/cancel`.
- **Push notifications (MCP Events):** Dots calls `events/list` and
  `events/subscribe` (up to 16 active subscriptions per client) for:
  - `run.completed` (session-allowlisted)
  - `delegation.finished` (session-allowlisted)
  - `automation.completed` (session-allowlisted)
  - `attention.changed` (content-free Needs-you hint)
- **Callback verification & Standard Webhooks signatures:** Turing completes a
  signed verification handshake (`-32015` on failure), seals the `whsec_` secret
  at rest with `TURING_INTEGRATION_KEY` (5-minute dual-signature key rotation
  grace), pins public HTTPS destinations via SSRF dialer + `NoRedirectClient`,
  and signs every delivery (`<= 256 KiB`) with Standard Webhooks HMAC-SHA256
  headers:
  - `webhook-id`
  - `webhook-timestamp`
  - `webhook-signature: v1,<base64_hmac_sha256>`
  - `X-MCP-Subscription-Id`
  HTTP `410 Gone` auto-revokes the subscription; revoking the client halts all
  retries immediately.

---

## 4. Connecting Claude Duet (Inbound MCP Streamable HTTP + OAuth 2.1 / DCR)

Claude Duet connects to TuringAgent as an external MCP Streamable HTTP host over
`POST /mcp` using either OAuth 2.1 + PKCE (with optional allowlisted DCR) or a
static scoped bearer token.

### Step 1: Configure `.env` for Claude Duet

```dotenv
TURING_MCP_SERVER_ENABLED=true
TURING_MCP_SERVER_PORT=3002
TURING_MCP_SERVER_PUBLIC_URL=https://mcp.yourdomain.example
TURING_MCP_SERVER_ALLOWED_ORIGINS=https://claude.ai
TURING_MCP_OAUTH_ENABLED=true
# Enable DCR only with Claude's exact callback redirect URI(s):
TURING_MCP_OAUTH_DCR_ENABLED=true
TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS=https://claude.ai/api/mcp/auth_callback
```

### Step 2: Register and Approve

1. Add `https://mcp.yourdomain.example/mcp` as a custom remote MCP connector in
   Claude Duet.
2. When Claude initiates OAuth 2.1 (`POST /oauth/register` →
   `GET /oauth/authorize` with `code_challenge_method=S256`), Turing creates a
   pending owner-approval request with zero granted scopes.
3. Inspect the request and approve only the exact scopes and session IDs you
   intend via `ApproveInboundMcpOAuthRequest` (for example `memory:read` +
   `memory:propose`, without `tasks:submit` if you want read/propose-only
   memory access).
4. **Alternative static-token setup (private tailnet / proxy):** Create a client
   via `CreateInboundMcpClient`, store the returned bearer token once in your
   connector's `Authorization: Bearer <token>` header, and leave
   `TURING_MCP_OAUTH_DCR_ENABLED=false`.

Refresh tokens rotate on every use with reuse-family revocation; re-authentication
runs after reading every HTTP request body so revocation takes effect mid-flight.

---

## 5. Connecting Grok Bot / xAI (Inbound MCP + Governed Outbound Webhooks)

Grok Bot workflows typically combine **inbound pulls** (Grok reading approved
Turing context or submitting bounded tasks) with **outbound triggers** (Turing
notifying or triggering a Grok automation endpoint when you approve).

### Inbound (Grok → Turing)

Create a dedicated scoped MCP client (`CreateInboundMcpClient`) for Grok Bot
with `memory:read` and/or `tasks:submit` + `tasks:read`, pinned to a dedicated
session ID, fronted by Option B (Cloudflare Tunnel) with
`TURING_MCP_SERVER_ALLOWED_ORIGINS` set only if browser-originated requests are
used (empty otherwise, which rejects browser cross-origin calls).

### Outbound (Turing → Grok Bot via `webhooks.trigger`)

Register your Grok Bot HTTPS trigger URL using `WebhookService.CreateWebhook`
(`proto/turing/v1/webhooks.proto`):

- **Transport hardening:** Public HTTPS only, SSRF-pinned dialer
  (`internal/egress/public_address.go`), zero redirects (`NoRedirectClient`),
  max 64 KiB JSON payload.
- **Sealed credentials:** Choose either `Authorization: Bearer <token>` or
  Standard Webhooks HMAC-SHA256 (`whsec_...` producing `webhook-id`,
  `webhook-timestamp`, `webhook-signature: v1,<b64>`, plus `Idempotency-Key` and
  `X-Turing-Event-Type`). Credentials are sealed with `TURING_INTEGRATION_KEY`
  and redacted from all responses and errors.
- **Governance:**
  - Exposed to Turing as pseudo-server `"webhooks"`, tool `webhooks.trigger`.
  - Default tool policy is **`approval_required`** (every trigger requires
    explicit owner approval in the native Turing app).
  - Every run targeting a webhook carries a signed per-run
    `WebhookEgressDestination` disclosure (`run_egress_decisions.webhook_endpoints_json`).
  - Unattended automations refuse `webhooks` tools at save time so background
    schedules cannot silently fire external webhooks.
  - Response bodies are framed as untrusted data before returning to the model.

---

## 6. Connecting Gemini Spark & Google Cloud Gemini Platform (MCP + Bidirectional A2A v1.0)

Gemini Spark and Google Cloud Gemini Platform support both **Inbound MCP** and
native **Agent2Agent (A2A) v1.0** interoperability. TuringAgent ships both sides
of A2A v1.0 (`A2A-001` outbound and `A2A-002` inbound).

### Pattern A: Turing Delegates to Gemini (`A2A-001` Outbound)

Register a Gemini A2A peer via `A2aService.RegisterA2aPeer`:

1. Turing fetches and validates the peer's Agent Card over HTTPS (SSRF-pinned,
   `NoRedirectClient`), pins the endpoint host, and seals the peer credential
   with `TURING_INTEGRATION_KEY`.
2. Each enabled peer appears as tool `a2a.<peer_name>` (default policy
   `approval_required`), with peer-authored card text explicitly labeled as
   untrusted metadata.
3. No memory, tools, approvals, or session consent are inherited by the Gemini
   peer; every delegation requires per-run (or child-delegation) egress
   consent, and returned artifacts are framed as untrusted data.

### Pattern B: Gemini Calls Turing (`A2A-002` Inbound v1.0)

1. Enable the loopback-only inbound A2A server in `turing-backend/.env`:
   ```dotenv
   TURING_INBOUND_A2A_ENABLED=true
   TURING_INBOUND_A2A_PORT=3003
   TURING_INBOUND_A2A_PUBLIC_URL=https://a2a.yourdomain.example
   TURING_INBOUND_A2A_ALLOWED_ORIGINS=
   ```
2. Expose `127.0.0.1:3003` privately via Tailscale Serve (Option A) or
   Cloudflare Tunnel (Option B).
3. Register the Gemini peer via `InboundA2aService.CreateInboundA2aPeer` with:
   - Exact scopes: `card:read`, `tasks:submit`, `tasks:read`, `tasks:cancel`
   - Explicit `allowed_tools` (remote and recursive servers are refused) and
     `allowed_skills` ceilings
   - Per-peer `max_requests_per_minute` rate limit
4. Gemini interacts with Turing using `Authorization: Bearer <peer_token>` and
   `A2A-Version: 1.0`:
   - `GET /.well-known/agent-card.json` (or `GET /v1/card`)
   - `POST /message:send` (framed as untrusted `A2A_PEER_MESSAGE`, runs under
     `DestinationA2A` memory isolation and native-app approval routing)
   - `GET /tasks/{id}`
   - `POST /tasks/{id}:cancel`

### Pattern C: Inbound MCP for Gemini Spark

Gemini Spark can also connect to `POST /mcp` (`127.0.0.1:3002`) with OAuth 2.1
+ PKCE or a scoped static token exactly as documented in Sections 3 and 4.

---

## 7. Outbound-Only Direct-Message Channels (Slack Socket Mode & Telegram Long Polling)

For conversational access from Slack or Telegram with **zero public webhook
port**, use the service-scoped Channel Gateway (`CHN-000`–`CHN-002`):

1. Configure `TURING_INTEGRATION_KEY` (generated by `./scripts/init.sh`) and
   enable the desired adapter(s) in `turing-backend/.env`:
   ```dotenv
   TURING_SLACK_SOCKET_MODE_ENABLED=true   # outbound wss:// via apps.connections.open
   TURING_TELEGRAM_POLLING_ENABLED=true    # outbound HTTPS long-poll via api.telegram.org getUpdates
   ```
2. Create an exact owner-only DM binding via `ChannelService.CreateChannelBinding`
   (with explicit `consent_acknowledged = true` acknowledging third-party
   platform custody — Turing never claims end-to-end encryption over Slack or
   Telegram bots):
   - **Slack (`CHANNEL_PLATFORM_SLACK`):** exact `workspace_id` (`T...`),
     `owner_user_id` (`U...`), `dm_channel_id` (`D...`), sealed `app_token`
     (`xapp-...`) and `bot_token` (`xoxb-...`).
   - **Telegram (`CHANNEL_PLATFORM_TELEGRAM`):** `workspace_id = "telegram"`
     (default), positive numeric `owner_user_id` (`from.id`), positive numeric
     `dm_channel_id` (`chat.id`), sealed `bot_token` (`<bot_id>:<secret>`).
     Group/supergroup/channel negative IDs are refused at bind time and at
     ingest time.
3. **Guarantees enforced identically on both platforms:**
   - Unbound senders, group chats, supergroups, broadcast channels, and bot
     echoes run **no model** and store **no message content** (content-free,
     rate-limited audit rows only).
   - Telegram media attachments are never downloaded (`getFile` is never called)
     and bot tokens in `/bot<token>/...` URLs are scrubbed from every error and
     log.
   - Channel sessions default to minimal context (`recall_enabled = false`,
     `DestinationChannel` sensitivity, non-extractable by `MEM-009` post-run
     extraction) and refuse silent remote-model routing (requiring `TUR-003`
     consent in the native app).
   - Outbound replies flow through the durable F14/F21 `channel_deliveries`
     ledger: closed host-owned reasons only (never progress spam), pointer-or-refusal
     on oversize output (never silent truncation/splitting), generation fencing,
     typed `gone` on destination-blocked responses, `deferred` on fixable auth
     errors / HTTP 429, and visible `uncertain` on mid-send crash/drop without
     silent duplicate replay.

---

## 8. Memory Isolation and Revocation (`MEM-017`)

Every external bridge pins an explicit `RunMemoryDestination` onto its runs and
memory lookups so private local vault notes can never leak across boundaries:

| Bridge / Origin | `DestinationKind` | Default Readable Beliefs | `persona.md` / `profile.md` | Cross-Session Recall | `MEM-009` Auto-Extract |
|---|---|---|---|---|---|
| Native local chat | `local` | `local_only`, `remote_ok`, `agent_shareable` | Included (subject to `MEM-008` toggles) | User-controlled | Opt-in (`memory_auto_extract_enabled`) |
| Inbound MCP (`Dots`, `Duet`, `Grok`, `Spark`) | `mcp_export` (`mcp_export/<client_id>`) | `agent_shareable` + explicit `(note, mcp_export, client_id)` overrides | Excluded from MCP tools; filtered by sensitivity on submitted runs | Forced off (`skipAutomaticRecall=true`) | Excluded (`trigger_origin = 'external_mcp'`) |
| Inbound A2A (`Gemini`) | `a2a` (`a2a/<peer_id>`) | `agent_shareable` + explicit `(note, a2a, peer_id)` overrides | Filtered by sensitivity | Forced off (`skipAutomaticRecall=true`) | Excluded (`trigger_origin = 'external_mcp'`) |
| DM Channels (`Slack`, `Telegram`) | `channel` (`slack:<team>:<dm>` / `telegram:telegram:<chat_id>`) | `agent_shareable` + explicit `(note, channel, <dest>)` overrides (`local_only` excluded) | Filtered by sensitivity (`local_only` withheld) | Off by default (`recall_enabled = 0`) | Excluded (`channel_inbound_events` + `memoryDestination = channel`) |

Every explicit sensitivity override read (`memory_sensitivity_overrides`) writes
a fail-closed, content-free `memory.sensitivity.override_used` audit row.

### Incident & Revocation Checklist

1. **Revoke the specific bridge credential immediately:**
   - Paired device: `DeviceService.RevokeDevice` (cancels active streams immediately)
   - Blind relay peer: **both** run `turing-relay revoke-peer --relay <url> --hub-key-file <hub.json> --peer-id <id>` (immediately purges all queued ciphertexts on the relay and persists revocation to `--revocation-state`) **and** set `"revoked": true` (or remove the peer) in the hub's `TURING_BLIND_RELAY_PEERS_FILE` (hot-reloaded by the hub on the next poll without restart so even a compromised relay cannot deliver envelopes from that peer), plus remove any static `--peer` startup flag for that device
   - Inbound MCP client: `InboundMcpService.RevokeInboundMcpClient` (halts tool calls, OAuth tokens, and MCP Events deliveries immediately)
   - Inbound A2A peer: `InboundA2aService.RevokeInboundA2aPeer`
   - Outbound webhook / A2A peer: `WebhookService.RevokeWebhook` / `A2aService.SetA2aPeerEnabled(false)`
   - Slack / Telegram binding: `ChannelService.RevokeChannelBinding` (destroys sealed tokens and drops unsent deliveries content-free)
2. **Audit what left the machine:** Query `AuditService.ListAuditEntries` (or
   the Flutter Audit page) for `memory.sensitivity.override_used`,
   `egress.consent.recorded`, `blind_relay.*`, `inbound_mcp.*`,
   `inbound_a2a.*`, `webhook.*`, and `channel.*`.
3. **Rotate upstream secrets:** Rotate the vendor's bot token, OAuth secret, or
   webhook signing key at the vendor console, then rotate inside Turing using
   the matching `Rotate*` RPC.
