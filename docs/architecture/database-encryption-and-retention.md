# Database Encryption, Retirement, and Bounded Retention (`TUR-022` & `TUR-017`)

Operator and security reference for at-rest SQLite encryption, cryptographic
database retirement, offline key delivery, and bounded retention.

## Database Lifecycle States (`TUR-022`)

When `DATABASE_ENCRYPTION=keystore` is set in `turing-backend/.env` (the only
configuration variable — key material, passphrases, and wrapped DEKs never live
in `.env`, environment variables, CLI arguments, or DSNs), the orchestrator
enforces five explicit lifecycle states through `DatabaseSecurityService`:

- **`LOCKED`** — The process booted without a live DEK. `turing.db` is never
  opened for writing or created (`mode=rw`, no `O_CREAT`). Only `HealthService`
  and `DatabaseSecurityService` respond; every data RPC fails closed with
  `FailedPrecondition`, and scheduled automations record content-free entries
  in `data/automation-locked-failures.jsonl` without opening SQLite, retrying
  into the lock, or buffering runs for replay on unlock.
- **`MIGRATING`** — A staged, adaptive-budget (`≤ 250 ms` per batch, `≤ 1000`
  rows / `≤ 4 MiB`, adaptive halving to floor `16`, `≤ 500 ms` cancel, resume
  `≤ 1` batch) encrypt, DEK rotation, or rollback copy is active with ingress
  and automations fenced. Finalization is bracketed by
  `data/turing.db.swap-intent` (ULID `attempt_id`) and completes forward on
  restart.
- **`OPEN`** — Keyed SQLCipher connection (`PRAGMA cipher_version` verified,
  `_locking_mode=EXCLUSIVE` in DSN so zero `-shm` file is created,
  `PRAGMA temp_store=MEMORY`).
- **`RETIRING` / `RETIRED`** — Persisted in `data/turing.db.retiring` before
  wrapper destruction so `restart: unless-stopped` boots into `RETIRING` /
  `RETIRED` and never requests or accepts a key.

## Non-Destructive Key-Loss Recovery Paths

The desktop app distinguishes three locked states without deleting or
recreating `turing.db`:

1. **Locked** (wrapper present, host keystore reachable): unlock via the host
   unlock agent (`DatabaseUnlockAgent`, which zeroes its transient DEK buffer
   immediately in `finally`).
2. **Keystore unavailable** (wrapper present, unwrap failing): unlock the host
   keychain or restore keystore access and retry.
3. **Key loss** (wrapper missing/corrupt or KEK destroyed): choose explicitly,
   in order:
   1. **Restore from a managed backup** (when you hold a plaintext backup or a
      separately retained DEK for an encrypted backup): stop Turing and run
      `./turing restore --yes <id>` (adding `--key-stdin` for encrypted backups;
      note that an encrypted backup bound to the same lost DEK cannot be opened
      without a separate copy of that key).
   2. **Promote retained plaintext predecessor** (`data/turing.db.pre-encryption`,
      when present), acknowledging that everything written since the encryption
      swap is absent; the unreadable encrypted database is renamed aside, never
      deleted.
   3. **Create a new database** (never default): renames the unreadable
      encrypted database aside (`turing.db.unreadable-*`), never deletes it.

## Offline `stdin` Key Channel (`TUR-016c` + `TUR-022`)

One-off hardened container checks (`check-database`, `check-backup`,
`check-restore`, `check-export`) and their host wrappers accept a 64-hex DEK
exclusively over standard input (`--key-stdin`, piped via `docker run -i`),
keeping CLI argv, Docker `Config.Env`, and the filesystem free of key material
while preserving `TUR-016c`'s exact two injected environment variables
(`DATABASE_PATH`, `SKILLS_ROOT`):

```bash
cd turing-backend
./turing rehearse --backup <id> --key-stdin < /path/to/unwrapped-key-pipe
./turing backup create --key-stdin < /path/to/unwrapped-key-pipe
./turing backup verify <id> --key-stdin < /path/to/unwrapped-key-pipe
./turing restore <id> --yes --key-stdin < /path/to/unwrapped-key-pipe
```

Restore keeps the credential key domain (`TURING_INTEGRATION_KEY`) strictly
separate: a missing or rotated `TURING_INTEGRATION_KEY` never blocks database
recovery and is reported separately as affected integrations needing
reconnection.

## In-Process `legacy_skill_export_recovery` Cleanup Ceremony

Because an encrypted database cannot be opened by an external unkeyed `sqlite3`
client, dropping `legacy_skill_export_recovery` runs in-process via
`DatabaseSecurityService.DropLegacySkillRecovery` (Settings → Database
Encryption & Retirement) only on explicit operator confirmation naming the
exact row count, after verifying:
1. A fresh, verified `TUR-016` managed backup receipt exists (≤ 24h old, SHA-256 verified).
2. Every row matches a regular, non-symlink, byte-identical
   `skills/imported/<id>/SKILL.md` file on disk.

Any missing or altered file fails the ceremony closed with zero rows dropped.

## Honest Cryptographic Retirement Boundaries

> Database encryption and cryptographic retirement govern the entire managed
> SQLite database and managed backups as one unit; one database key cannot
> erase an individual conversation (per-session deletion remains TUR-004
> logical withdrawal). Cryptographic retirement makes managed ciphertext
> unreachable by destroying managed wrappers and hardware-bound custody keys,
> not by forensic media erasure — it does not wipe process-memory remnants,
> pre-encryption disk remnants, SSD wear-leveling blocks, separately governed
> `skills/imported/*/SKILL.md` recovery exports, sandbox artifacts,
> session/memory exports, or user-created copies.

Cryptographic retirement is unavailable on `encryption_only` custody, whenever
external wrapper state is `unknown` or recoverable external copies exist, or
while any readable managed plaintext predecessor or plaintext backup remains in
the managed inventory.

## Bounded Retention (`TUR-017`)

- All six retention day limits (`events_days`, `audit_days`,
  `tool_results_days`, `rejected_candidates_days`, `channel_envelopes_days`,
  `trash_days`) live in `SettingsService` (`SERVER_SETTINGS_GROUP_RETENTION`)
  and **default to `0` (preserve indefinitely)**.
- Enabled sweeps run on `maintenance.Loop` in bounded per-category batches
  (`10..1000`, default `200`), strictly skipping active/recovering runs,
  pending approvals, unjoined delegations, active deferred MCP operations, and
  deleting sessions.
- Audit retention prunes only the closed operational trace allowlist
  (`repository.PrunableAuditActions`), preserving all security, auth, device,
  approval, consent, deletion, sensitivity, settings, retention, key-custody,
  and unknown future audit actions as immutable evidence.
- Event pruning deletes contiguous oldest prefixes per session, preserves the
  latest `session.updated` event, advances `event_sequence_high_water` and
  `events_pruned_through_sequence` atomically, and surfaces explicit
  `resync_required` / `FailedPrecondition` signals to any client replaying a
  pruned cursor.
