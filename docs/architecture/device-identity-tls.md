# Non-loopback Device Identity and TLS/mTLS Transport (SEC-001)

## Overview

When Turing is reached from another machine (over a LAN, VPN, or tailnet), the
shared loopback desktop bearer (`TURING_CLIENT_API_KEY`) must not become a
network-wide master key, and network reachability alone must never grant access.

SEC-001 introduces two independent layers on the public gRPC listener while
preserving the existing plain loopback desktop client unchanged:

1. **Per-device cryptographic identity (`turing.v1.DeviceService`)** — one-time
   pairing challenges, per-device Ed25519 public keys, short-lived scoped
   bearer tokens hashed at rest with SHA-256, challenge-signed token rotation,
   immediate revocation, and content-free device audit records.
2. **Opt-in TLS / mTLS transport** — fail-closed certificate/key and optional
   client-CA validation at startup and `check-config`, with plaintext loopback
   preserved when all TLS environment variables are unset.

## Cryptographic Identity and Lifecycle

### 1. Pairing challenge (`CreatePairingChallenge`)

An authenticated owner (loopback `TURING_CLIENT_API_KEY` or a paired device
holding `DEVICE_SCOPE_DEVICES_MANAGE`) creates a short-lived, single-use
pairing challenge (bounded TTL: `30s..900s`, default `300s`).

- The server generates a 256-bit one-time `pairing_code` (`tpc_...`) and a
  32-byte `challenge_nonce`.
- Only `SHA-256(pairing_code)` is stored in `device_pairing_challenges`; the
  plaintext code is returned once for out-of-band transfer.
- When `scopes` is omitted, pairing defaults to least-privilege interactive
  scopes: `READ`, `CHAT`, and `APPROVALS` (never `WORKSPACE` or
  `DEVICES_MANAGE`).
- A paired device holding `DEVICE_SCOPE_DEVICES_MANAGE` can never delegate
  scopes it does not itself hold; requesting (or defaulting to) any extra scope
  fails closed with `PermissionDenied` and records `auth.failed`
  (`reason: scope_escalation`).
- When the owner specifies `display_name` on the challenge, that name is
  authoritative and cannot be overridden by the pairing peer.

### 2. Pairing completion (`CompletePairing`)

The remote device generates an Ed25519 keypair locally and signs the
domain-separated canonical transcript:

```text
turing.device.pair.v1\n
<challenge_id>\n
<hex(challenge_nonce)>\n
<hex(public_key)>
```

`CompletePairing` verifies in a single SQLite transaction that:

- the challenge exists, has `kind = 'pairing'`, is unconsumed, unexpired, and
  below `MaxDeviceChallengeFailedAttempts` (`5`),
- `SHA-256(pairing_code)` matches `pairing_code_hash` in constant time,
- the Ed25519 signature verifies against the submitted 32-byte `public_key`, and
- the `public_key` has never been registered before (a revoked keypair cannot
  be re-paired).

On success, the transaction consumes the challenge, inserts the `devices` row,
issues a short-lived bearer token (`tdt_...`, default 15 minutes) stored solely
as `SHA-256(token)` in `device_tokens`, and writes `device.paired` and
`device.token.issued` audit rows. Any verification failure increments
`failed_attempts` (when applicable), records `auth.failed`, and fails closed
with `Unauthenticated`.

### 3. Scoped authorization (`orchestrator-go/internal/auth` + `service/devices`)

Both unary and streaming public gRPC interceptors accept:

1. `TURING_CLIENT_API_KEY` (constant-time compare) — preserves existing
   loopback desktop clients with zero breaking change. When public TLS is
   enabled, `TURING_CLIENT_API_KEY` is restricted to loopback peers (`127.0.0.1`
   / `::1`), so remote LAN or tailnet peers can never use the shared desktop
   key as a network-wide master key.
2. Paired device credentials (`tdt_...`) — looked up read-only by SHA-256
   digest (`devices.status = 'active'`, `device_tokens.revoked_at IS NULL`,
   `expires_at > now`), with `devices.last_seen_at` and
   `device_tokens.last_used_at` updated at most once per minute only after
   scope authorization passes. Infrastructure/database errors return
   `Unavailable` rather than misreporting valid tokens as `Unauthenticated`.

Every public gRPC method is mapped to an explicit `DeviceScope` in
`orchestrator-go/internal/service/devices/scopes.go` (default-deny for unmapped
and internal-only methods):

- `DEVICE_SCOPE_READ` — read-only health, sessions, messages, events, config,
  skills, memory, team, automations, integrations, MCP servers, attention,
  telemetry, audit, and device listings.
- `DEVICE_SCOPE_CHAT` — send messages, manage sessions, cancel runs, prepare
  remote egress consent, and assign session external agents.
- `DEVICE_SCOPE_APPROVALS` — approve/deny tool approvals, decide delegated
  egress consent, and dismiss Needs-you rows.
- `DEVICE_SCOPE_WORKSPACE` — mutate skills, memory vault, integrations, MCP
  servers, automations, quiet switch, external agents, and team profiles.
- `DEVICE_SCOPE_DEVICES_MANAGE` — create pairing challenges and revoke devices.

Out-of-scope calls fail closed with `PermissionDenied` and record an audited
`auth.failed` event (`actor_type = 'device'`, `reason = 'scope_denied'`).
Expired, revoked, or unknown tokens fail closed with `Unauthenticated` and
record `auth.failed`.

### 4. Token refresh and rotation (`RequestTokenRefreshChallenge` + `RefreshDeviceToken`)

A paired active device refreshes or rotates its short-lived token (even after
its previous token has expired) by requesting a 60-second single-use refresh
nonce (capped at 3 concurrent pending refresh challenges per device to prevent
unauthenticated storage growth) and signing:

```text
turing.device.refresh.v1\n
<device_id>\n
<challenge_id>\n
<hex(challenge_nonce)>\n
<hex(public_key)>
```

Setting `revoke_previous_tokens = true` revokes every prior active token for
that device atomically with minting the new token and immediately terminates
any open server streams still using revoked tokens.

### 5. Immediate revocation (`RevokeDevice`)

Revoking a device atomically marks `devices.status = 'revoked'`, revokes every
active row in `device_tokens` for that device, invalidates any unconsumed
refresh challenges for that device, appends a `device.revoked` audit row, and
immediately cancels every open server stream authenticated by that device (returning
`Unauthenticated`). Open device streams also terminate automatically when their
short-lived token expires. Subsequent RPCs and refresh attempts fail immediately
with `Unauthenticated`.

### 6. Content-free audit and maintenance

Device lifecycle and failure rows (`device.paired`, `device.token.issued`,
`device.revoked`, `auth.failed`) store only identifiers, display names, key
fingerprints, scope names, and closed reason codes — never raw bearer tokens,
token hashes, pairing codes, private keys, or signatures. Approval decisions
(`approval.approved`, `approval.denied`) and device revocations performed by a
paired device are attributed to `actor_type = 'device'` with the device ID. The
maintenance loop periodically sweeps expired streams and purges aged
expired/consumed challenges and aged expired/revoked tokens in bounded batches
while retaining durable `devices` records.

## Opt-in TLS and mTLS Transport

The public gRPC server (`orchestrator-go/cmd/server/main.go`) preserves plain
loopback gRPC when all three TLS settings are empty:

| Environment variable | Required for TLS | Required for mTLS | Description |
|---|---|---|---|
| `TURING_PUBLIC_TLS_CERT_FILE` | Yes | Yes | Clean absolute path to PEM server certificate chain |
| `TURING_PUBLIC_TLS_KEY_FILE` | Yes | Yes | Clean absolute path to PEM server private key |
| `TURING_PUBLIC_TLS_CLIENT_CA_FILE` | No | Yes | Clean absolute path to PEM client CA bundle (enables `RequireAndVerifyClientCert`) |

- Minimum protocol version is **TLS 1.3**.
- Partial configuration (for example setting only `CERT_FILE`, only `KEY_FILE`,
  or setting `CLIENT_CA_FILE` without both server cert and key), relative or
  non-canonical paths, mismatched keypairs, expired leaf certificates, or
  unreadable/invalid PEM files fail closed during both `check-config` and
  orchestrator startup. When all three TLS variables are unset, `check-config`
  touches no files on disk; when set, it reads only the configured TLS PEM
  files to verify them.
- Even when mTLS is enabled, presenting a CA-signed client certificate grants
  no access by itself: every RPC still requires a valid paired device bearer
  token (or loopback client key on loopback) with the required scope.

### Docker Compose operator notes

The base `turing-backend/infra/docker-compose.yml` publishes the orchestrator
only on `127.0.0.1` and passes the three `TURING_PUBLIC_TLS_*` variables
through empty. Because `scripts/compose.sh` invokes `docker compose` with an
explicit `-f infra/docker-compose.yml` (which does not auto-load
`docker-compose.override.yml`), pass an explicit TLS override file when
enabling TLS in Compose so the certificate directory is mounted read-only:

```yaml
# turing-backend/infra/docker-compose.tls.yml (local operator file)
services:
  turing-orchestrator:
    environment:
      TURING_PUBLIC_TLS_CERT_FILE: /tls/server.crt
      TURING_PUBLIC_TLS_KEY_FILE: /tls/server.key
      # Optional: require verified client certificates (mTLS)
      # TURING_PUBLIC_TLS_CLIENT_CA_FILE: /tls/client-ca.pem
    volumes:
      - ../tls:/tls:ro
    ports:
      - "<private-or-tailnet-ip>:${ORCHESTRATOR_PUBLIC_PORT:-3000}:${ORCHESTRATOR_PUBLIC_PORT:-3000}"
```

Launch with both Compose files:

```bash
cd turing-backend
HOST_UID="$(id -u)" HOST_GID="$(id -g)" \
  docker compose --env-file .env \
    -f infra/docker-compose.yml \
    -f infra/docker-compose.tls.yml \
    up -d
```

### Current client scope

`SEC-001` shipped the server-side device identity, scoped authorization,
immediate stream/token revocation, TLS/mTLS transport contract, and the
owner-side **Paired devices** management section in Settings (create pairing
challenges, inspect paired devices, and revoke devices). `MOB-001` added the
Flutter client half: on-device RFC 8032 Ed25519 key generation and secure
storage (`PairedDeviceStorage`), the **Pair this device** onboarding/Settings
flow (JSON pairing bundle or manual fields), custom trusted CA PEM / SHA-256
certificate fingerprint pinning (`TlsTrustStorage`), non-loopback `https://`
enforcement, proactive and resume-triggered short-lived token rotation, and
explicit revocation/offline recovery banners. Mutual-TLS client certificate presentation, Android release distribution signing
keys, iOS CI builds, and physical-device hardware sign-off remain separate
follow-up work (debug-signed split-per-ABI AOT Android sideload APK pre-releases
ship via `.github/workflows/android-debug-apk.yml` and `MOB-002` blind relay is
shipped);
non-loopback clients must never use
`TURING_CLIENT_API_KEY`, which the TLS listener refuses from non-loopback
peers.
