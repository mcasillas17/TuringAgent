# Worker concurrency and attended reserve slots (`AGT-000` / `F6`)

**Status:** SQLite + lease multi-slot hardening, attended reserve slot enforcement (`TURING_ATTENDED_RESERVE_SLOTS`), and deterministic load fixtures (concurrency 2, 4, and 8) are shipped. **`TURING_MAX_CONCURRENT_RUNS_GENERAL` keeps its default of `1`** until local-inference KV-cache memory and Ollama/engine parallelism are measured on the reference 24 GB machine (see `docs/NORTH_STAR.md` `AGT-000` and `docs/superpowers/specs/2026-11-01-turing-superagent-adoption-design.md` §9 F6).

## Purpose

Raising `TURING_MAX_CONCURRENT_RUNS_GENERAL` above `1` lets distinct conversations and multiple delegated specialist children execute in parallel while preserving Turing's home-hub guarantees:

1. **No external message broker.** SQLite in WAL mode remains the single durable queue and lease authority unless measured evidence proves it cannot meet its budgets.
2. **An interactive person is never starved by unattended background work.** When concurrency is above `1`, an explicit attended reserve keeps dedicated capacity available for owner chat turns, specialist delegations, and continuations.
3. **Per-conversation turn ordering never breaks.** Two turns of the same conversation never execute concurrently, even when sibling slots are idle.
4. **Parallel specialist delegations join cleanly, exactly once.** Multiple children spawned by one parent turn can execute and finish concurrently (before or after their parent finishes) and produce exactly one `delegation_results` message and one continuation run.

## Configuration

Both concurrency settings are classified as non-editable `wiring` in `turing-backend/cmd/turing/internal/registry/registry.go`:

| Variable | Owner | Default | Validation |
|---|---|---|---|
| `TURING_MAX_CONCURRENT_RUNS_GENERAL` | Orchestrator & runtime | `1` | Integer `1..128` |
| `TURING_ATTENDED_RESERVE_SLOTS` | Orchestrator only | `1` when concurrency ≥ 2, `0` when concurrency = 1 | Integer `0..TURING_MAX_CONCURRENT_RUNS_GENERAL - 1` |

Docker Compose (`turing-backend/infra/docker-compose.yml`) passes `TURING_ATTENDED_RESERVE_SLOTS` empty (`${TURING_ATTENDED_RESERVE_SLOTS:-}`) to `turing-orchestrator` only so the orchestrator owns the concurrency-dependent default and neither workers nor MCP servers receive it. `app.New` also rejects any invalid `AttendedReserveSlots` (`< 0` or `>= maxConcurrentRuns`) at startup.

## Slot accounting and attended reserve enforcement

`repository.ClaimNextCompatibleJobWithReserve` enforces global and per-worker slot accounting inside the claim transaction using a single covering partial-index query:

```sql
-- Migration 0043_active_execution_slot_index.sql
CREATE INDEX IF NOT EXISTS idx_runs_agent_execution_active
  ON agent_runs (agent_id, worker_id, id)
  WHERE execution_active = 1;
```

Because `execution_active = 1` holds at most `TURING_MAX_CONCURRENT_RUNS_GENERAL` rows (≤ 128) regardless of historical run volume, slot accounting never scans historical rows in `agent_runs`:

- **Total capacity:** When `globalLimit > 0`, any claim stops immediately if `active >= globalLimit`. When `attendedReserve == 0` (the default concurrency-1 path), slot accounting runs a plain `COUNT(*)` over `idx_runs_agent_execution_active` with no subquery.
- **Attended work (Probe 1):** Work with `jobs.unattended = 0` — owner chat turns, specialist delegation children, continuations, and (when `TURING_MCP_SERVER_ENABLED=true`) inbound MCP `turing.tasks.submit` turns — may use **all** `globalLimit` slots and is always probed first on `idx_jobs_attended_claim` (`TUR-027`).
- **Unattended work (Probe 2):** Scheduled automations (`jobs.unattended = 1`) are probed only when Probe 1 finds nothing claimable, the owner's quiet switch (`TUR-028a`) is not fenced, **and** both unattended ceilings hold when `attendedReserve > 0`:
  - **Global ceiling** (when `globalLimit > 1`): `activeUnattended < globalLimit - min(attendedReserve, globalLimit - 1)`.
  - **Per-worker ceiling** (when `capabilities.MaxConcurrentRuns > 1`): `workerActiveUnattended < workerMax - min(attendedReserve, workerMax - 1)`.
- **Single-slot compatibility:** At `TURING_MAX_CONCURRENT_RUNS_GENERAL = 1` (or `attendedReserve = 0`), unattended work keeps its full single-slot eligibility and `TUR-027` claim-order semantics.

This partitions `N` slots into `R` attended-only slots plus `N - R` shared slots: background automations can never saturate all slots of a multi-slot worker, while an automation can still use a non-reserved slot alongside an active (or approval-waiting) owner turn.

## SQLite WAL, serialization, and runtime lock-order hardening

- **Single serialized connection + pinned busy timeout:** `internal/db/connection.go` keeps `database.SetMaxOpenConns(1)` with WAL mode (`_journal_mode=WAL`), `PRAGMA temp_store = MEMORY`, and an explicit `PRAGMA busy_timeout = 5000` in `ConnectHook` (explicitly pinning `mattn/go-sqlite3`'s current 5000 ms default across reconnects so future driver upgrades cannot silently drop it). Because repository transactions use `BEGIN DEFERRED` with read-before-write upgrades (`ClaimNextCompatibleJobWithReserve`, `applyRunTransitionTx`, `maybeJoinTx`), single-connection pool serialization avoids SQLite read-to-write upgrade deadlocks while the 5000 ms busy timeout absorbs transient WAL checkpoint or external reader overlap.
- **Lock-order discipline under multi-slot backpressure:**
  - `dispatchToWorker` inserts the claimed assignment under `worker.mu`, releases `worker.mu`, and delegates command queueing to `worker.enqueue`, eliminating lock-order cycles with `sendCommand` and `worker.close()`.
  - `ConnectWorker`'s receive loop releases `connectedWorker.updateMu` before calling `DispatchPending` on terminal updates (`RunCompleted` / `RunFailed` / `RunCancelledAck`, including `reconcileLateAssignedUpdate`) and on `WorkerCapabilitiesUpdated` (also releasing `registryMu.RLock()`). Routing refreshes invoked under `updateMu` (`replaceWorkerCapabilities`, `reconcileHeartbeatState`) use `refreshPendingCapabilityStateAdvisoryWithoutDispatch` so even queue-expiry continuation follow-ups defer `DispatchPending` until `updateMu` is released.
  - `sendCommand` releases `connectedWorker.updateMu` before routing refresh and every synchronous `DispatchPending` re-dispatch path (`!supported`, `ErrAssignmentFenced`, `!sendStarted`).
- **Command buffer headroom:** Orchestrator per-worker command channels scale as `max(128, maxConcurrent*4)` so multi-slot workers have headroom for interleaved `RunAssigned`, `ToolPolicyDecision`, `ApprovalUpdated`, and `RunCancelled` commands.
- **Exactly-once parallel delegation joins:** Under `TURING_MAX_CONCURRENT_RUNS_GENERAL >= 2`, specialist children can execute and finish while their parent run is still active or simultaneously across worker slots. `maybeJoinTx` runs inside every terminal `applyRunTransitionTx` and commits the `delegation_results` message, `delegations.joined = 1`, `delegation.finished` events, and the single continuation run (`idx_runs_continues_run`) atomically on whichever transition (parent or final child) closes the last open run.

## Thresholds and measured evidence

### Explicit test budgets

Every threshold below is enforced in CI under Go's race detector (`-race`):

| Metric | Budget | Enforced in |
|---|---|---|
| Unhandled `SQLITE_BUSY` / lock errors | `0` | `repository/multi_slot_concurrency_test.go` |
| Same-session concurrent execution overlaps | `0` | `repository/multi_slot_concurrency_test.go`, `tests/multi_slot_concurrency_test.go` |
| Attended-reserve violations (`activeUnattended > N - R`) | `0` | `repository/multi_slot_concurrency_test.go`, `service/runtime/multi_slot_concurrency_test.go` |
| Parallel delegation join & continuation count per parent | `1` (exact) | `repository/multi_slot_concurrency_test.go`, `tests/multi_slot_concurrency_test.go` |
| Claim transaction latency (WAL, mixed load & 10,000-row history) | `p50 ≤ 100 ms`, `p95 ≤ 3 s` | `repository/multi_slot_concurrency_test.go` |
| Heartbeat / `RenewAssignments` latency (WAL, mixed load) | `p50 ≤ 100 ms`, `p95 ≤ 3 s` | `repository/multi_slot_concurrency_test.go` |
| Explicit cancellation (`CancelUserRun`) latency p95 (WAL, mixed load) | `≤ 3 s` | `repository/multi_slot_concurrency_test.go` |
| Stale-lease recovery (`RecoverAssignmentAtCutoffWithLimit`) latency p95 | `≤ 3 s` | `repository/multi_slot_concurrency_test.go` |

Note on p95 ceiling: under `SetMaxOpenConns(1)` with SQLite's default `PRAGMA synchronous = FULL`, steady-state p50 stays at `1–6 ms`, while a commit that crosses SQLite's 1,000-page `wal_autocheckpoint` threshold can incur a one-off checkpoint `fsync` tail on heavily loaded CI hosts. Keeping `p50 ≤ 100 ms` catches systematic contention or scan regressions immediately while `p95 ≤ 3 s` (below the 5 s `busy_timeout`) catches stalls without flaking on single checkpoint fsyncs.

### Measured baseline (darwin/arm64, Apple M4, file-backed WAL SQLite)

#### 1. Repository WAL & lease mixed load harness (`-race`)

Mixed workload: unattended automations (`3×N`), multi-turn attended sessions (`4×3`), parallel delegation parents (`2×3` children + `2` continuations), concurrent `RenewAssignments` heartbeats, explicit `CancelUserRun` cancellations, and stale-lease recovery.

| Concurrency (`N`) | Reserve (`R`) | Total runs | Peak parallel | `SQLITE_BUSY` errors | Claim p50 / p95 | Heartbeat p50 / p95 | Cancel p95 | Recovery p95 |
|---:|---:|---:|---:|---:|---|---|---|---|
| 2 | 1 | 31 | 2 | 0 | 1.23 ms / 2.89 ms | 0.25 ms / 1.94 ms | 0.93 ms | 0.87 ms |
| 4 | 1 | 37 | 4 | 0 | 1.30 ms / 3.38 ms | 0.87 ms / 2.92 ms | 3.66 ms | 1.46 ms |
| 8 | 1 | 49 | 8 | 0 | 2.35 ms / 6.86 ms | 1.59 ms / 8.46 ms | 6.82 ms | 0.81 ms |

Behind **10,000 historical completed `agent_runs` rows** on WAL (`TestSlotAccountingQueryPlanUsesActivePartialIndex`), claim latency measured **p50 = 0.65 ms, p95 = 2.50 ms** using `COVERING INDEX idx_runs_agent_execution_active`.

#### 2. Runtime & end-to-end gRPC multi-slot harness (`-race`)

| Concurrency (`N`) | Reserve (`R`) | Attended dispatch into reserved slot | Peak parallel e2e runs | End-to-end `CancelRun` to inactive | Concurrent approvals & resume |
|---:|---:|---|---:|---|---|
| 2 | 1 | 0.81 ms | 2 | 14.03 ms | Pass (2 concurrent) |
| 4 | 1 | 0.75 ms | 4 | 14.96 ms | Pass (2 concurrent) |
| 8 | 1 | 0.71 ms | 8 | 14.01 ms | Pass (2 concurrent) |

End-to-end parallel specialist delegation (`TestMultiSlotGRPCParallelDelegationJoinAndContinuation`, `N=4, R=1`, 3 specialist children held at a simultaneous barrier): peak parallel children = **3**, `delegation_results` messages = **1**, continuation calls = **1**, total wall time = **0.13 s**.

#### 3. WAL claim + complete benchmark (`BenchmarkMultiSlotClaimAndComplete`, `200x`)

| Concurrency | ns/op | Throughput (cycles/s) | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `concurrency_1` | 863,649 | ~1,158 | 60,178 | 1,004 |
| `concurrency_2` | 1,182,102 | ~846 | 60,590 | 1,008 |
| `concurrency_4` | 2,355,562 | ~425 | 60,928 | 1,013 |
| `concurrency_8` | 899,907 | ~1,111 | 61,349 | 1,016 |

**Conclusion:** SQLite in WAL mode with `SetMaxOpenConns(1)`, `PRAGMA busy_timeout = 5000`, and `idx_runs_agent_execution_active` meets every claim, heartbeat, cancellation, recovery, and join budget by more than an order of magnitude up to concurrency `8` with zero `SQLITE_BUSY` errors. No external queue broker is warranted.

## Reproducing the evidence

```bash
go test -tags sqlite_fts5 -race -v \
  -run 'TestAttendedReserveSlot|TestMultiSlot|TestSlotAccounting' \
  ./turing-backend/orchestrator-go/internal/repository -count=1

go test -tags sqlite_fts5 -race -v \
  -run 'TestDispatchToWorkerSurvives|TestTerminalUpdateDispatchSurvives|TestCapabilitiesUpdateDispatchSurvives|TestRuntimeMultiSlot' \
  ./turing-backend/orchestrator-go/internal/service/runtime -count=1

go test -tags sqlite_fts5 -race -v \
  -run 'TestMultiSlotGRPC|TestAppNewRejectsInvalidAttendedReserveSlots' \
  ./turing-backend/tests -count=1

go test -tags sqlite_fts5 -run='^$' \
  -bench=BenchmarkMultiSlotClaimAndComplete -benchmem -benchtime=200x \
  ./turing-backend/orchestrator-go/internal/repository
```
