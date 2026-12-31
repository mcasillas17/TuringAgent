package repository

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
)

const (
	// AGT-000 deterministic SQLite & lease load budgets under -race on
	// file-backed WAL SQLite (SetMaxOpenConns(1) + default FULL fsync).
	// Strict p50 (<= 100 ms) catches systematic contention or scan regressions,
	// while p95 (<= 3 s, still well under SQLite's 5 s busy_timeout) tolerates
	// an occasional 1,000-page WAL autocheckpoint F_FULLFSYNC on loaded CI hosts.
	agt000ClaimP50Budget     = 100 * time.Millisecond
	agt000ClaimP95Budget     = 3 * time.Second
	agt000HeartbeatP50Budget = 100 * time.Millisecond
	agt000HeartbeatP95Budget = 3 * time.Second
	agt000CancelP95Budget    = 3 * time.Second
	agt000RecoveryP95Budget  = 3 * time.Second
)

func newWALTestRepo(t testing.TB) (*Repository, context.Context) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "turing-concurrency.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	return New(database), ctx
}

func multiSlotWorker(maxConcurrentRuns int, teamProtocolVersion int) *WorkerRoutingCapabilities {
	worker := localWorkerAt(teamProtocolVersion)
	worker.Tools = []string{"files/files.read", "memory/memory.search", "system/system.time"}
	worker.MaxConcurrentRuns = maxConcurrentRuns
	return worker
}

func claimWithReserve(
	t *testing.T,
	ctx context.Context,
	repo *Repository,
	workerID string,
	globalLimit int,
	reserve int,
	workerCaps *WorkerRoutingCapabilities,
) Job {
	t.Helper()
	claimed, err := repo.ClaimNextCompatibleJobWithReserve(
		ctx,
		"general_assistant",
		workerID,
		globalLimit,
		reserve,
		time.Hour,
		workerCaps,
		func(RoutingRequirements) bool { return true },
	)
	if err != nil {
		t.Fatalf("ClaimNextCompatibleJobWithReserve(%s, limit=%d, reserve=%d): %v", workerID, globalLimit, reserve, err)
	}
	return claimed
}

// F6 / AGT-000: when TURING_MAX_CONCURRENT_RUNS_GENERAL > 1, the attended
// reserve caps concurrent unattended work at globalLimit - reserve so
// automations can never saturate all slots and starve an owner chat turn or
// delegated specialist task. Attended work can still use every slot.
func TestAttendedReserveSlotEnforcedAtConcurrency2And4(t *testing.T) {
	t.Run("concurrency 2 reserve 1 holds 1 slot for attended", func(t *testing.T) {
		repo, ctx := newTitleTestRepo(t)
		worker := multiSlotWorker(2, 1)

		a1 := fireAutomation(t, ctx, repo, "Auto 1")
		a2 := fireAutomation(t, ctx, repo, "Auto 2")

		// First unattended job claims slot 1.
		got1 := claimWithReserve(t, ctx, repo, "worker-1", 2, 1, worker)
		if got1.RunID != a1.RunID {
			t.Fatalf("first claim = %q, want %q", got1.RunID, a1.RunID)
		}
		// Second unattended job is held back so slot 2 stays reserved for attended work.
		if blocked := claimWithReserve(t, ctx, repo, "worker-1", 2, 1, worker); blocked.RunID != "" {
			t.Fatalf("second unattended claim = %q, want empty while attended reserve holds slot 2", blocked.RunID)
		}

		// Owner turn arrives and immediately claims reserved slot 2.
		owner := enqueueLocalTurn(t, ctx, repo, "Interactive owner")
		got2 := claimWithReserve(t, ctx, repo, "worker-1", 2, 1, worker)
		if got2.RunID != owner.RunID {
			t.Fatalf("attended claim into reserved slot = %q, want %q", got2.RunID, owner.RunID)
		}

		// Both slots now occupied -> no further claims.
		if full := claimWithReserve(t, ctx, repo, "worker-1", 2, 1, worker); full.RunID != "" {
			t.Fatalf("claim at full capacity = %q, want empty", full.RunID)
		}

		// Completing the unattended run frees the non-reserved slot; a2 claims it
		// even while the owner turn still occupies the reserved slot.
		completeClaimed(t, repo, got1)
		got3 := claimWithReserve(t, ctx, repo, "worker-1", 2, 1, worker)
		if got3.RunID != a2.RunID {
			t.Fatalf("unattended claim after slot 1 freed = %q, want %q", got3.RunID, a2.RunID)
		}
		completeClaimed(t, repo, got2)
		completeClaimed(t, repo, got3)
	})

	t.Run("concurrency 4 reserve 2 caps unattended at 2 while attended uses all 4", func(t *testing.T) {
		repo, ctx := newTitleTestRepo(t)
		worker := multiSlotWorker(4, 1)

		var autos []AutomationFire
		for i := range 4 {
			autos = append(autos, fireAutomation(t, ctx, repo, fmt.Sprintf("Auto %d", i+1)))
		}
		var activeAutos []Job
		for i := range 2 {
			got := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker)
			if got.RunID != autos[i].RunID {
				t.Fatalf("auto claim %d = %q, want %q", i, got.RunID, autos[i].RunID)
			}
			activeAutos = append(activeAutos, got)
		}
		if blocked := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker); blocked.RunID != "" {
			t.Fatalf("3rd unattended claim = %q, want empty with reserve=2 on 4 slots", blocked.RunID)
		}

		// Two attended turns claim the 2 reserved slots immediately.
		o1 := enqueueLocalTurn(t, ctx, repo, "Owner 1")
		o2 := enqueueLocalTurn(t, ctx, repo, "Owner 2")
		g1 := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker)
		g2 := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker)
		if g1.RunID != o1.RunID || g2.RunID != o2.RunID {
			t.Fatalf("reserved attended claims = (%q, %q), want (%q, %q)", g1.RunID, g2.RunID, o1.RunID, o2.RunID)
		}
		completeClaimed(t, repo, g1)
		completeClaimed(t, repo, g2)
		for _, autoJob := range activeAutos {
			completeClaimed(t, repo, autoJob)
		}

		// Attended work can occupy all 4 slots simultaneously when queued ahead.
		var owners []EnqueueUserMessageResult
		for i := range 4 {
			owners = append(owners, enqueueLocalTurn(t, ctx, repo, fmt.Sprintf("Burst %d", i+1)))
		}
		var claimedOwners []Job
		for i := range 4 {
			got := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker)
			if got.RunID != owners[i].RunID {
				t.Fatalf("attended burst claim %d = %q, want %q", i, got.RunID, owners[i].RunID)
			}
			claimedOwners = append(claimedOwners, got)
		}
		if full := claimWithReserve(t, ctx, repo, "worker-1", 4, 2, worker); full.RunID != "" {
			t.Fatalf("5th claim at limit 4 = %q, want empty", full.RunID)
		}
		for _, c := range claimedOwners {
			completeClaimed(t, repo, c)
		}
	})

	t.Run("concurrency 1 keeps single-slot semantics and quiet switch still fences", func(t *testing.T) {
		repo, ctx := newTitleTestRepo(t)
		worker := multiSlotWorker(1, 1)

		a1 := fireAutomation(t, ctx, repo, "SingleSlot")
		// Even if a direct caller passes reserve=1 with globalLimit=1, single-slot
		// never starves all unattended work forever (reserve clamps to limit-1 = 0).
		got := claimWithReserve(t, ctx, repo, "worker-1", 1, 1, worker)
		if got.RunID != a1.RunID {
			t.Fatalf("single-slot claim = %q, want %q", got.RunID, a1.RunID)
		}
		completeClaimed(t, repo, got)

		// Turning quiet on fences unattended work even on a 4-slot worker with
		// zero unattended runs active, while attended turns still claim.
		worker4 := multiSlotWorker(4, 1)
		_ = fireAutomation(t, ctx, repo, "QuietBlocked")
		if _, _, err := repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
			t.Fatal(err)
		}
		if got := claimWithReserve(t, ctx, repo, "worker-1", 4, 1, worker4); got.RunID != "" {
			t.Fatalf("unattended claim while quiet = %q, want empty", got.RunID)
		}
		owner := enqueueLocalTurn(t, ctx, repo, "QuietOwner")
		if got := claimWithReserve(t, ctx, repo, "worker-1", 4, 1, worker4); got.RunID != owner.RunID {
			t.Fatalf("attended claim while quiet = %q, want %q", got.RunID, owner.RunID)
		}
	})
}

// Per-worker reserve enforcement: when a connected worker advertises fewer
// slots than globalLimit (or multiple multi-slot workers are connected),
// unattended work still cannot saturate all slots of any multi-slot worker.
func TestAttendedReserveSlotEnforcedPerWorker(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	worker2 := multiSlotWorker(2, 1)

	a1 := fireAutomation(t, ctx, repo, "W1")
	a2 := fireAutomation(t, ctx, repo, "W2")
	_ = fireAutomation(t, ctx, repo, "W3")

	// globalLimit=4, reserve=1, but worker-A only has 2 slots -> worker-A
	// admits at most 1 unattended run so its 2nd slot stays open for attended work.
	c1 := claimWithReserve(t, ctx, repo, "worker-A", 4, 1, worker2)
	if c1.RunID != a1.RunID {
		t.Fatalf("worker-A first unattended claim = %q, want %q", c1.RunID, a1.RunID)
	}
	if blocked := claimWithReserve(t, ctx, repo, "worker-A", 4, 1, worker2); blocked.RunID != "" {
		t.Fatalf("worker-A second unattended claim = %q, want empty so 2-slot worker keeps 1 attended slot", blocked.RunID)
	}

	// An attended turn claims worker-A's reserved slot immediately.
	owner := enqueueLocalTurn(t, ctx, repo, "WorkerA Owner")
	cOwner := claimWithReserve(t, ctx, repo, "worker-A", 4, 1, worker2)
	if cOwner.RunID != owner.RunID {
		t.Fatalf("worker-A attended claim = %q, want %q", cOwner.RunID, owner.RunID)
	}

	// Meanwhile worker-B (also 2 slots) can take 1 unattended run, and keeps
	// its own 2nd slot reserved for attended work.
	c2 := claimWithReserve(t, ctx, repo, "worker-B", 4, 1, worker2)
	if c2.RunID != a2.RunID {
		t.Fatalf("worker-B first unattended claim = %q, want %q", c2.RunID, a2.RunID)
	}
	if blocked := claimWithReserve(t, ctx, repo, "worker-B", 4, 1, worker2); blocked.RunID != "" {
		t.Fatalf("worker-B second unattended claim = %q, want empty", blocked.RunID)
	}
}

// Isolates the global unattended ceiling when multiple single-slot workers
// connect (where the per-worker MaxConcurrentRuns > 1 check does not apply).
func TestAttendedReserveGlobalCeilingAcrossSingleSlotWorkers(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)
	worker1 := multiSlotWorker(1, 1)

	a1 := fireAutomation(t, ctx, repo, "GlobalAuto1")
	_ = fireAutomation(t, ctx, repo, "GlobalAuto2")

	// worker-A claims the single unattended slot allowed under globalLimit=2, reserve=1.
	c1 := claimWithReserve(t, ctx, repo, "worker-A", 2, 1, worker1)
	if c1.RunID != a1.RunID {
		t.Fatalf("worker-A unattended claim = %q, want %q", c1.RunID, a1.RunID)
	}
	// worker-B has MaxConcurrentRuns == 1, so only the global ceiling blocks the 2nd automation.
	if blocked := claimWithReserve(t, ctx, repo, "worker-B", 2, 1, worker1); blocked.RunID != "" {
		t.Fatalf("worker-B unattended claim = %q, want empty: global reserve must hold 1 slot across single-slot workers", blocked.RunID)
	}
	// An owner turn claims worker-B immediately into the globally reserved slot.
	owner := enqueueLocalTurn(t, ctx, repo, "GlobalOwner")
	cOwner := claimWithReserve(t, ctx, repo, "worker-B", 2, 1, worker1)
	if cOwner.RunID != owner.RunID {
		t.Fatalf("worker-B attended claim = %q, want %q", cOwner.RunID, owner.RunID)
	}
}

// Per-conversation turn ordering still binds strictly at concurrency 8 while
// distinct sessions AND multiple specialist children from one parent turn run
// in parallel.
func TestMultiSlotPreservesPerSessionOrderWhileRunningParallelSessionsAndDelegations(t *testing.T) {
	f := newDelegationFixture(t)
	worker8 := multiSlotWorker(8, 1)

	// Parent spawns 3 parallel specialist children while parent itself is running!
	c1 := f.delegate(t, "call_p1")
	c2 := f.delegate(t, "call_p2")
	c3 := f.delegate(t, "call_p3")

	// Session A has 3 sequential turns; Session B has 2 sequential turns.
	sessA, err := f.repo.CreateSession(f.ctx, "Session A")
	if err != nil {
		t.Fatal(err)
	}
	aTurn1, err := f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID: sessA.SessionID, Content: "A1", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	aTurn2, err := f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID: sessA.SessionID, Content: "A2", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	aTurn3, err := f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID: sessA.SessionID, Content: "A3", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	sessB, err := f.repo.CreateSession(f.ctx, "Session B")
	if err != nil {
		t.Fatal(err)
	}
	bTurn1, err := f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID: sessB.SessionID, Content: "B1", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	bTurn2, err := f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID: sessB.SessionID, Content: "B2", AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Claim everything currently eligible at concurrency 8 (parent already holds slot 1).
	claimed := map[string]Job{}
	for {
		got := claimWithReserve(t, f.ctx, f.repo, "team-worker", 8, 1, worker8)
		if got.RunID == "" {
			break
		}
		claimed[got.RunID] = got
	}

	// All 3 specialist children + A1 + B1 MUST be running simultaneously (5 new + parent = 6 active).
	for _, want := range []string{c1.ChildRunID, c2.ChildRunID, c3.ChildRunID, aTurn1.RunID, bTurn1.RunID} {
		if _, ok := claimed[want]; !ok {
			t.Fatalf("expected run %s to be claimed in parallel, got %v", want, claimed)
		}
	}
	// A2, A3, and B2 MUST NOT be claimed while A1 and B1 are still active.
	for _, blocked := range []string{aTurn2.RunID, aTurn3.RunID, bTurn2.RunID} {
		if _, ok := claimed[blocked]; ok {
			t.Fatalf("turn %s was claimed concurrently with an earlier turn in the same session!", blocked)
		}
	}

	// Complete A1 -> A2 becomes claimable, A3 still blocked!
	completeClaimed(t, f.repo, claimed[aTurn1.RunID])
	nextA := claimWithReserve(t, f.ctx, f.repo, "team-worker", 8, 1, worker8)
	if nextA.RunID != aTurn2.RunID {
		t.Fatalf("after A1 completed, claim = %q, want A2 %q", nextA.RunID, aTurn2.RunID)
	}
	if extra := claimWithReserve(t, f.ctx, f.repo, "team-worker", 8, 1, worker8); extra.RunID != "" {
		t.Fatalf("A3 or B2 claimed prematurely: %q", extra.RunID)
	}
	completeClaimed(t, f.repo, nextA)
	nextA3 := claimWithReserve(t, f.ctx, f.repo, "team-worker", 8, 1, worker8)
	if nextA3.RunID != aTurn3.RunID {
		t.Fatalf("after A2 completed, claim = %q, want A3 %q", nextA3.RunID, aTurn3.RunID)
	}
	completeClaimed(t, f.repo, nextA3)

	// Complete B1 -> B2 becomes claimable.
	completeClaimed(t, f.repo, claimed[bTurn1.RunID])
	nextB := claimWithReserve(t, f.ctx, f.repo, "team-worker", 8, 1, worker8)
	if nextB.RunID != bTurn2.RunID {
		t.Fatalf("after B1 completed, claim = %q, want B2 %q", nextB.RunID, bTurn2.RunID)
	}
	completeClaimed(t, f.repo, nextB)

	// Complete all 3 children while parent is still running, then complete parent -> exactly one join!
	for _, id := range []string{c1.ChildRunID, c2.ChildRunID, c3.ChildRunID} {
		completeClaimed(t, f.repo, claimed[id])
	}
	if cont := f.continuationRunID(t); cont != "" {
		t.Fatalf("continuation %q created before parent completed", cont)
	}
	f.complete(t, f.parent.RunID, "Asked three specialists.")
	contID := f.continuationRunID(t)
	if contID == "" {
		t.Fatal("expected continuation run to be queued when parent completed after all 3 parallel children")
	}
	if msgs := f.joinMessages(t); len(msgs) != 1 {
		t.Fatalf("delegation_results messages = %d, want exactly 1", len(msgs))
	}
}

// Verifies the slot-accounting query uses the covering partial index
// idx_runs_agent_execution_active and stays well within budget even behind
// 10,000 historical rows in agent_runs.
func TestSlotAccountingQueryPlanUsesActivePartialIndex(t *testing.T) {
	repo, ctx := newWALTestRepo(t)
	const history = 10_000
	seedUnattendedBacklog(t, ctx, repo, history)
	if _, err := repo.db.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', execution_active = 0 WHERE id LIKE 'run_backlog_%'`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `UPDATE jobs SET status = 'completed' WHERE id LIKE 'job_backlog_%'`); err != nil {
		t.Fatal(err)
	}

	countPlan := explainQueryPlan(t, ctx, repo, activeSlotsCountQuery, "general_assistant")
	if !strings.Contains(countPlan, "USING COVERING INDEX idx_runs_agent_execution_active") {
		t.Fatalf("activeSlotsCountQuery plan:\n%s\nwant USING COVERING INDEX idx_runs_agent_execution_active", countPlan)
	}

	plan := explainQueryPlan(t, ctx, repo, activeSlotsReserveQuery, "general_assistant", "worker-1")
	if !strings.Contains(plan, "USING COVERING INDEX idx_runs_agent_execution_active") {
		t.Fatalf("activeSlotsReserveQuery plan:\n%s\nwant USING COVERING INDEX idx_runs_agent_execution_active", plan)
	}
	if got := strings.Count(plan, "USING INDEX idx_jobs_run"); got != 1 {
		t.Fatalf("activeSlotsReserveQuery plan:\n%s\nwant exactly 1 correlated lookup USING INDEX idx_jobs_run, got %d", plan, got)
	}

	// Measure 50 claims with reserve=1 behind the 10,000 historical completed runs.
	worker := multiSlotWorker(4, 1)
	samples := make([]time.Duration, 0, 50)
	for i := range 50 {
		turn := enqueueLocalTurn(t, ctx, repo, fmt.Sprintf("Fast %02d", i))
		start := time.Now()
		got := claimWithReserve(t, ctx, repo, "worker-1", 4, 1, worker)
		samples = append(samples, time.Since(start))
		if got.RunID != turn.RunID {
			t.Fatalf("claim %d = %q, want %q", i, got.RunID, turn.RunID)
		}
		completeClaimed(t, repo, got)
	}
	p50, p95 := percentile(samples, 50), percentile(samples, 95)
	t.Logf("multi-slot claim behind %d historical agent_runs rows (WAL): p50=%s p95=%s", history, p50, p95)
	if p95 > agt000ClaimP95Budget {
		t.Fatalf("claim p95 = %s exceeds budget %s", p95, agt000ClaimP95Budget)
	}
}

// Simultaneous child terminalizations from multiple goroutines on a real
// file-backed WAL SQLite database must produce exactly one delegation_results
// message, exactly one continuation run, and zero SQLITE_BUSY errors.
func TestMultiSlotParallelDelegationJoinIsExactlyOnceOnWAL(t *testing.T) {
	for _, children := range []int{2, 4, 8} {
		t.Run(fmt.Sprintf("children_%d", children), func(t *testing.T) {
			repo, ctx := newWALTestRepo(t)
			if err := repo.UpsertTools(ctx, []DiscoveredTool{{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"}}); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.db.ExecContext(ctx, `
				INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
				VALUES ('research', 1, 'rev-1', '2026-10-05T00:00:00Z', '2026-10-05T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			session, err := repo.CreateSession(ctx, "Parallel Join")
			if err != nil {
				t.Fatal(err)
			}
			parent, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
				SessionID: session.SessionID, Content: "parallel research", AgentID: "general_assistant",
				ModelProvider: "ollama", Model: "llama3.2", TeamRoster: testRoster, TeamContinuation: testContinuation,
			})
			if err != nil {
				t.Fatal(err)
			}
			worker := multiSlotWorker(children+1, 1)
			parentJob := claimWithReserve(t, ctx, repo, "worker-wal", children+1, 1, worker)
			if parentJob.RunID != parent.RunID {
				t.Fatalf("parent claim = %q, want %q", parentJob.RunID, parent.RunID)
			}

			for i := range children {
				callID := fmt.Sprintf("call_%02d", i)
				if _, err := repo.CreateDelegation(ctx, CreateDelegationInput{
					ParentRunID: parent.RunID, AssignmentAttemptID: parentJob.AssignmentAttemptID,
					ToolCallID: callID, ArgsHash: "sha256:" + callID, Policy: "safe", MaxPerRun: children,
					Profile: AgentProfileSnapshot{
						ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬",
						Instructions: "You are Research.", MaxToolCalls: 12,
					},
					ModelProvider: "ollama", Model: "llama3.2",
					SelectedTools: []string{"files/files.read", "system/system.time"},
					Brief:         testBrief, Task: fmt.Sprintf("Task %d", i),
				}); err != nil {
					t.Fatal(err)
				}
			}

			// Claim all children concurrently BEFORE parent finishes!
			childJobs := make([]Job, 0, children)
			for range children {
				got := claimWithReserve(t, ctx, repo, "worker-wal", children+1, 1, worker)
				if got.RunID == "" {
					t.Fatalf("expected all %d children to claim concurrently; got %d", children, len(childJobs))
				}
				childJobs = append(childJobs, got)
			}

			// Release parent completion + all N child completions simultaneously!
			startBarrier := make(chan struct{})
			var wg sync.WaitGroup
			var joinWinners atomic.Int32
			errCh := make(chan error, children+1)

			wg.Add(1)
			go func() {
				defer wg.Done()
				<-startBarrier
				res, err := completeRunAtCurrentVersion(t, repo, parentJob.RunID, parentJob.AssistantMessageID, "Delegated all tasks.", nil)
				if err != nil {
					errCh <- fmt.Errorf("complete parent: %w", err)
					return
				}
				if res.ContinuationRunID != "" {
					joinWinners.Add(1)
				}
			}()

			for idx, cj := range childJobs {
				wg.Add(1)
				go func(i int, job Job) {
					defer wg.Done()
					<-startBarrier
					res, err := completeRunAtCurrentVersion(t, repo, job.RunID, job.AssistantMessageID, fmt.Sprintf("Result from child %d", i), nil)
					if err != nil {
						errCh <- fmt.Errorf("complete child %d: %w", i, err)
						return
					}
					if res.ContinuationRunID != "" {
						joinWinners.Add(1)
					}
				}(idx, cj)
			}

			close(startBarrier)
			wg.Wait()
			close(errCh)
			for err := range errCh {
				t.Fatal(err)
			}

			if winners := joinWinners.Load(); winners != 1 {
				t.Fatalf("join winners = %d, want exactly 1", winners)
			}
			var continuations int
			if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE continues_run_id = ?`, parent.RunID).Scan(&continuations); err != nil {
				t.Fatal(err)
			}
			if continuations != 1 {
				t.Fatalf("continuation runs = %d, want exactly 1", continuations)
			}
			var joinMessages int
			if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE session_id = ? AND content_type = 'delegation_results'`, session.SessionID).Scan(&joinMessages); err != nil {
				t.Fatal(err)
			}
			if joinMessages != 1 {
				t.Fatalf("delegation_results messages = %d, want exactly 1", joinMessages)
			}
			var unjoined int
			if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM delegations WHERE parent_run_id = ? AND joined = 0`, parent.RunID).Scan(&unjoined); err != nil {
				t.Fatal(err)
			}
			if unjoined != 0 {
				t.Fatalf("unjoined delegations = %d, want 0", unjoined)
			}
		})
	}
}

// AGT-000 deterministic SQLite WAL & lease concurrency load harness across
// concurrency 2, 4, and 8. Exercises mixed attended chats (including multi-turn
// sessions), parallel specialist delegations, unattended automations under
// attended-reserve enforcement, concurrent heartbeats (RenewAssignments),
// explicit cancellations (CancelUserRun), and stale-lease recoveries.
func TestMultiSlotSQLiteAndLeaseLoadHarness(t *testing.T) {
	for _, concurrency := range []int{2, 4, 8} {
		reserve := 1
		t.Run(fmt.Sprintf("concurrency_%d_reserve_%d", concurrency, reserve), func(t *testing.T) {
			runMultiSlotLoadScenario(t, concurrency, reserve)
		})
	}
}

type loadMetrics struct {
	mu                     sync.Mutex
	claimLatencies         []time.Duration
	heartbeatLatencies     []time.Duration
	cancelLatencies        []time.Duration
	recoveryLatencies      []time.Duration
	sqliteBusyErrors       int
	unexpectedErrors       []string
	sameSessionOverlaps    int
	reserveViolations      int
	maxConcurrentObserved  int
	unattendedCap          int
	activeAssignmentsByRun map[string]Assignment
}

func newLoadMetrics(unattendedCap int) *loadMetrics {
	return &loadMetrics{
		unattendedCap:          unattendedCap,
		activeAssignmentsByRun: make(map[string]Assignment),
	}
}

func (m *loadMetrics) recordErr(op string, err error) {
	if err == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "busy") || strings.Contains(lower, "locked") {
		m.sqliteBusyErrors++
	}
	m.unexpectedErrors = append(m.unexpectedErrors, fmt.Sprintf("%s: %v", op, err))
}

func (m *loadMetrics) observeClaimedState(ctx context.Context, repo *Repository, job Job, latency time.Duration, workerID string) {
	// Read the durable invariant directly from the serialized SQLite connection
	// rather than relying on post-commit goroutine counter release timing, which
	// can lag behind a newly claimed slot under -race preemption.
	var activeTotal, distinctSessions, activeUnattended int
	if err := repo.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(DISTINCT r.session_id),
			COALESCE(SUM(EXISTS (
				SELECT 1 FROM jobs j WHERE j.run_id = r.id AND j.unattended = 1
			)), 0)
		FROM agent_runs r
		WHERE r.agent_id = 'general_assistant'
			AND r.execution_active = 1
	`).Scan(&activeTotal, &distinctSessions, &activeUnattended); err != nil {
		m.recordErr("observeClaimedState", err)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.claimLatencies = append(m.claimLatencies, latency)
	if activeTotal > m.maxConcurrentObserved {
		m.maxConcurrentObserved = activeTotal
	}
	if distinctSessions < activeTotal {
		m.sameSessionOverlaps++
	}
	if activeUnattended > m.unattendedCap {
		m.reserveViolations++
	}
	m.activeAssignmentsByRun[job.RunID] = Assignment{
		JobID: job.JobID, RunID: job.RunID, WorkerID: workerID, AttemptID: job.AssignmentAttemptID,
	}
}

func (m *loadMetrics) onRelease(job Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.activeAssignmentsByRun, job.RunID)
}

func (m *loadMetrics) snapshotAssignments() []Assignment {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Assignment, 0, len(m.activeAssignmentsByRun))
	for _, a := range m.activeAssignmentsByRun {
		out = append(out, a)
	}
	return out
}

func runMultiSlotLoadScenario(t *testing.T, concurrency int, reserve int) {
	repo, ctx := newWALTestRepo(t)
	workerCaps := multiSlotWorker(concurrency, 1)
	unattendedCap := concurrency - reserve
	metrics := newLoadMetrics(unattendedCap)

	// Enable team specialist profile for parallel delegations.
	if err := repo.UpsertTools(ctx, []DiscoveredTool{{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
		VALUES ('research', 1, 'rev-1', '2026-10-05T00:00:00Z', '2026-10-05T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	// 1) Queue unattended automation runs (enough to try saturating all slots).
	autoCount := concurrency * 3
	for i := range autoCount {
		_ = fireAutomation(t, ctx, repo, fmt.Sprintf("LoadAuto-%d-%d", concurrency, i))
	}

	// 2) Queue multi-turn attended sessions (3 turns each across 4 sessions).
	const multiTurnSessions = 4
	const turnsPerSession = 3
	for s := range multiTurnSessions {
		sess, err := repo.CreateSession(ctx, fmt.Sprintf("MultiTurn-%d", s))
		if err != nil {
			t.Fatal(err)
		}
		for turn := range turnsPerSession {
			if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
				SessionID: sess.SessionID, Content: fmt.Sprintf("turn %d", turn),
				AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
			}); err != nil {
				t.Fatal(err)
			}
		}
	}

	// 3) Queue parent runs that will each delegate parallel children (2 parents × 3 children = 6 children + 2 continuations).
	const delegationParents = 2
	const childrenPerParent = 3
	parentRunSet := make(map[string]bool, delegationParents)
	parentSessions := make(map[string]string, delegationParents)
	for p := range delegationParents {
		sess, err := repo.CreateSession(ctx, fmt.Sprintf("TeamParent-%d", p))
		if err != nil {
			t.Fatal(err)
		}
		enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
			SessionID: sess.SessionID, Content: fmt.Sprintf("delegate batch %d", p),
			AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
			TeamRoster: testRoster, TeamContinuation: testContinuation,
		})
		if err != nil {
			t.Fatal(err)
		}
		parentRunSet[enq.RunID] = true
		parentSessions[enq.RunID] = sess.SessionID
	}

	// 4) Queue explicit-cancel target sessions (2 runs that get explicitly cancelled while executing).
	cancelTargets := make(map[string]string, 2)
	for i := range 2 {
		turn := enqueueLocalTurn(t, ctx, repo, fmt.Sprintf("CancelTarget-%d", i))
		cancelTargets[turn.RunID] = turn.SessionID
	}
	cancelReady := make(chan struct{ runID, sessionID string }, 2)

	// 5) Queue 1 stale-lease recovery target that simulates a lost worker and is recovered at cutoff.
	staleTurn := enqueueLocalTurn(t, ctx, repo, "StaleRecoveryTarget")
	staleJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "dead-worker", concurrency, reserve, time.Millisecond, workerCaps, func(RoutingRequirements) bool { return true })
	if err != nil || staleJob.RunID == "" {
		t.Fatalf("claim stale target: %+v %v", staleJob, err)
	}
	// Mark delivered so stale-lease recovery exercises the real delivered -> requeue path.
	staleAssign := Assignment{JobID: staleJob.JobID, RunID: staleJob.RunID, WorkerID: "dead-worker", AttemptID: staleJob.AssignmentAttemptID}
	if err := repo.BeginAssignmentSend(ctx, staleAssign); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkAssignmentDelivered(ctx, staleAssign); err != nil {
		t.Fatal(err)
	}
	staleRunID := staleJob.RunID
	// Note: staleTurn may or may not be the first claimed (depends on creation order),
	// whichever attended run got claimed is the one we recover at cutoff!
	_ = staleTurn

	// Recover the stale assignment concurrently once the worker pool starts.
	totalExpectedTerminal := autoCount + multiTurnSessions*turnsPerSession + delegationParents*(1+childrenPerParent+1) + len(cancelTargets) + 1
	var terminalCount atomic.Int32
	stopLoad := make(chan struct{})
	var auxWG sync.WaitGroup

	// Concurrent heartbeat loop renewing active leases on WAL (10 ms cadence is
	// 3,000x faster than production's 30 s default without starving the pool).
	auxWG.Add(1)
	go func() {
		defer auxWG.Done()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopLoad:
				return
			case <-ticker.C:
				snap := metrics.snapshotAssignments()
				if len(snap) == 0 {
					continue
				}
				start := time.Now()
				_, err := repo.RenewAssignments(ctx, snap, time.Now().UTC().Add(time.Hour))
				elapsed := time.Since(start)
				if err != nil {
					metrics.recordErr("RenewAssignments", err)
					continue
				}
				metrics.mu.Lock()
				metrics.heartbeatLatencies = append(metrics.heartbeatLatencies, elapsed)
				metrics.mu.Unlock()
			}
		}
	}()

	// Concurrent explicit-cancellation goroutine.
	auxWG.Add(1)
	go func() {
		defer auxWG.Done()
		for {
			select {
			case <-stopLoad:
				return
			case target := <-cancelReady:
				start := time.Now()
				_, err := repo.CancelUserRun(ctx, target.sessionID, target.runID, "cancel-"+target.runID)
				elapsed := time.Since(start)
				if err != nil {
					metrics.recordErr("CancelUserRun", err)
					continue
				}
				metrics.mu.Lock()
				metrics.cancelLatencies = append(metrics.cancelLatencies, elapsed)
				metrics.mu.Unlock()
			}
		}
	}()

	// Concurrent stale-lease recovery goroutine.
	auxWG.Add(1)
	go func() {
		defer auxWG.Done()
		cutoff := time.Now().UTC().Add(time.Hour)
		start := time.Now()
		res, err := repo.RecoverAssignmentAtCutoffWithLimit(ctx, staleAssign, cutoff, 3)
		elapsed := time.Since(start)
		if err != nil {
			metrics.recordErr("RecoverAssignmentAtCutoffWithLimit", err)
			return
		}
		if !res.Requeued {
			metrics.recordErr("RecoverAssignmentAtCutoffWithLimit", fmt.Errorf("expected stale run %s to be requeued, got %+v", staleRunID, res))
			return
		}
		metrics.mu.Lock()
		metrics.recoveryLatencies = append(metrics.recoveryLatencies, elapsed)
		metrics.mu.Unlock()
	}()

	// Spawn `concurrency` concurrent worker-slot goroutines against the single WAL repo.
	var workersWG sync.WaitGroup
	for slot := range concurrency {
		workersWG.Add(1)
		go func(slotIdx int) {
			defer workersWG.Done()
			workerID := "worker-load"
			for int(terminalCount.Load()) < totalExpectedTerminal {
				start := time.Now()
				job, err := repo.ClaimNextCompatibleJobWithReserve(
					ctx, "general_assistant", workerID, concurrency, reserve, time.Hour, workerCaps,
					func(RoutingRequirements) bool { return true },
				)
				claimElapsed := time.Since(start)
				if err != nil {
					metrics.recordErr("ClaimNextCompatibleJobWithReserve", err)
					return
				}
				if job.JobID == "" {
					time.Sleep(time.Millisecond)
					continue
				}
				metrics.observeClaimedState(ctx, repo, job, claimElapsed, workerID)

				assign := Assignment{JobID: job.JobID, RunID: job.RunID, WorkerID: workerID, AttemptID: job.AssignmentAttemptID}
				if err := repo.BeginAssignmentSend(ctx, assign); err != nil && !errors.Is(err, ErrAssignmentFenced) {
					metrics.recordErr("BeginAssignmentSend", err)
				} else if err == nil {
					if err := repo.MarkAssignmentDelivered(ctx, assign); err != nil && !errors.Is(err, ErrAssignmentFenced) {
						metrics.recordErr("MarkAssignmentDelivered", err)
					}
				}

				// If this is a delegation parent, create its parallel children while running!
				if parentRunSet[job.RunID] {
					for c := range childrenPerParent {
						callID := fmt.Sprintf("call_%s_%d", job.RunID, c)
						if _, err := repo.CreateDelegation(ctx, CreateDelegationInput{
							ParentRunID: job.RunID, AssignmentAttemptID: job.AssignmentAttemptID,
							ToolCallID: callID, ArgsHash: "sha256:" + callID, Policy: "safe", MaxPerRun: childrenPerParent,
							Profile: AgentProfileSnapshot{
								ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬",
								Instructions: "You are Research.", MaxToolCalls: 12,
							},
							ModelProvider: "ollama", Model: "llama3.2",
							SelectedTools: []string{"files/files.read", "system/system.time"},
							Brief:         testBrief, Task: fmt.Sprintf("Parallel task %d", c),
						}); err != nil {
							metrics.recordErr("CreateDelegation", err)
						}
					}
				}

				// If this is an explicit-cancel target, notify the canceller and simulate work briefly.
				if sessID, isCancelTarget := cancelTargets[job.RunID]; isCancelTarget {
					cancelReady <- struct{ runID, sessionID string }{runID: job.RunID, sessionID: sessID}
					time.Sleep(5 * time.Millisecond)
				} else {
					// Brief simulated execution so multiple slots overlap concurrently.
					time.Sleep(2 * time.Millisecond)
				}

				// Finish execution: either ack cancellation or complete canonically.
				runState, err := repo.GetRunState(ctx, job.RunID)
				if err != nil {
					metrics.recordErr("GetRunState", err)
					metrics.onRelease(job)
					continue
				}
				if runState.Lifecycle == lifecycleCancelled {
					if err := repo.AcknowledgeExecutionExit(ctx, job.RunID); err != nil && !errors.Is(err, ErrRunNotActive) {
						metrics.recordErr("AcknowledgeExecutionExit", err)
					}
				} else {
					_, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
						RunID:                job.RunID,
						AssistantMessageID:   job.AssistantMessageID,
						Content:              fmt.Sprintf("Slot %d finished %s.", slotIdx, job.RunID),
						ExpectedStateVersion: runState.StateVersion,
					})
					if errors.Is(err, ErrRunTransitionConflict) || errors.Is(err, ErrRunNotCompletable) {
						// Cancellation raced completion: acknowledge execution exit cleanly.
						if ackErr := repo.AcknowledgeExecutionExit(ctx, job.RunID); ackErr != nil && !errors.Is(ackErr, ErrRunNotActive) {
							metrics.recordErr("AcknowledgeExecutionExit(race)", ackErr)
						}
					} else if err != nil {
						metrics.recordErr("CompleteRunCanonical", err)
					}
				}
				metrics.onRelease(job)
				terminalCount.Add(1)
			}
		}(slot)
	}

	done := make(chan struct{})
	go func() {
		workersWG.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		close(stopLoad)
		t.Fatalf("load harness timed out with %d/%d terminal runs", terminalCount.Load(), totalExpectedTerminal)
	}
	close(stopLoad)
	auxWG.Wait()

	metrics.mu.Lock()
	defer metrics.mu.Unlock()

	if metrics.sqliteBusyErrors != 0 {
		t.Fatalf("SQLITE_BUSY / lock errors = %d, want 0", metrics.sqliteBusyErrors)
	}
	if len(metrics.unexpectedErrors) > 0 {
		t.Fatalf("unexpected errors (%d): %v", len(metrics.unexpectedErrors), metrics.unexpectedErrors[:min(5, len(metrics.unexpectedErrors))])
	}
	if metrics.sameSessionOverlaps != 0 {
		t.Fatalf("same-session concurrent execution overlaps = %d, want 0", metrics.sameSessionOverlaps)
	}
	if metrics.reserveViolations != 0 {
		t.Fatalf("attended-reserve violations = %d, want 0 (unattended cap %d)", metrics.reserveViolations, unattendedCap)
	}
	if metrics.maxConcurrentObserved < 2 {
		t.Fatalf("maxConcurrentObserved = %d, want >= 2 at concurrency %d", metrics.maxConcurrentObserved, concurrency)
	}

	// Verify every delegation parent joined exactly once and its continuation completed!
	for parentID, sessID := range parentSessions {
		var contCount int
		var contStatus string
		if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(status), '') FROM agent_runs WHERE continues_run_id = ?`, parentID).Scan(&contCount, &contStatus); err != nil {
			t.Fatal(err)
		}
		if contCount != 1 || contStatus != lifecycleCompleted {
			t.Fatalf("parent %s continuation = count %d status %q, want 1 completed", parentID, contCount, contStatus)
		}
		var joinMsgs int
		if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE session_id = ? AND content_type = 'delegation_results'`, sessID).Scan(&joinMsgs); err != nil {
			t.Fatal(err)
		}
		if joinMsgs != 1 {
			t.Fatalf("parent %s delegation_results messages = %d, want 1", parentID, joinMsgs)
		}
	}

	// Verify zero active executions or pending jobs left behind.
	var remainingActive, remainingPending int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE execution_active = 1`).Scan(&remainingActive); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE status IN ('pending', 'in_progress')`).Scan(&remainingPending); err != nil {
		t.Fatal(err)
	}
	if remainingActive != 0 || remainingPending != 0 {
		t.Fatalf("leftover state: active=%d pending=%d, want 0/0", remainingActive, remainingPending)
	}

	// Check and report latency budgets.
	claimP50, claimP95 := percentile(metrics.claimLatencies, 50), percentile(metrics.claimLatencies, 95)
	var hbP50, hbP95 time.Duration
	if len(metrics.heartbeatLatencies) > 0 {
		hbP50, hbP95 = percentile(metrics.heartbeatLatencies, 50), percentile(metrics.heartbeatLatencies, 95)
	}
	var cancelP95, recP95 time.Duration
	if len(metrics.cancelLatencies) > 0 {
		cancelP95 = percentile(metrics.cancelLatencies, 95)
	}
	if len(metrics.recoveryLatencies) > 0 {
		recP95 = percentile(metrics.recoveryLatencies, 95)
	}
	t.Logf(
		"AGT-000 WAL load [concurrency=%d reserve=%d]: runs=%d maxParallel=%d busyErrs=0 claim(n=%d p50=%s p95=%s) heartbeat(n=%d p50=%s p95=%s) cancel(n=%d p95=%s) recovery(n=%d p95=%s)",
		concurrency, reserve, terminalCount.Load(), metrics.maxConcurrentObserved,
		len(metrics.claimLatencies), claimP50, claimP95,
		len(metrics.heartbeatLatencies), hbP50, hbP95,
		len(metrics.cancelLatencies), cancelP95,
		len(metrics.recoveryLatencies), recP95,
	)
	if claimP50 > agt000ClaimP50Budget {
		t.Fatalf("claim p50 = %s exceeds budget %s", claimP50, agt000ClaimP50Budget)
	}
	if claimP95 > agt000ClaimP95Budget {
		t.Fatalf("claim p95 = %s exceeds budget %s", claimP95, agt000ClaimP95Budget)
	}
	if hbP50 > agt000HeartbeatP50Budget {
		t.Fatalf("heartbeat p50 = %s exceeds budget %s", hbP50, agt000HeartbeatP50Budget)
	}
	if hbP95 > agt000HeartbeatP95Budget {
		t.Fatalf("heartbeat p95 = %s exceeds budget %s", hbP95, agt000HeartbeatP95Budget)
	}
	if cancelP95 > agt000CancelP95Budget {
		t.Fatalf("cancel p95 = %s exceeds budget %s", cancelP95, agt000CancelP95Budget)
	}
	if recP95 > agt000RecoveryP95Budget {
		t.Fatalf("recovery p95 = %s exceeds budget %s", recP95, agt000RecoveryP95Budget)
	}
}

// BenchmarkMultiSlotClaimAndComplete measures claim + completion throughput on
// file-backed WAL SQLite across concurrency 1, 2, 4, and 8.
func BenchmarkMultiSlotClaimAndComplete(b *testing.B) {
	for _, concurrency := range []int{1, 2, 4, 8} {
		reserve := 0
		if concurrency >= 2 {
			reserve = 1
		}
		b.Run(fmt.Sprintf("concurrency_%d", concurrency), func(b *testing.B) {
			repo, ctx := newWALTestRepo(b)
			worker := multiSlotWorker(concurrency, 1)
			sessionCount := concurrency * 2
			sessions := make([]string, sessionCount)
			for i := range sessionCount {
				sess, err := repo.CreateSession(ctx, fmt.Sprintf("Bench-%d", i))
				if err != nil {
					b.Fatal(err)
				}
				sessions[i] = sess.SessionID
			}
			for i := range b.N {
				if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
					SessionID: sessions[i%sessionCount], Content: "bench",
					AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
				}); err != nil {
					b.Fatal(err)
				}
			}
			var completed atomic.Int64
			target := int64(b.N)
			b.ResetTimer()
			var wg sync.WaitGroup
			for range concurrency {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for completed.Load() < target {
						job, err := repo.ClaimNextCompatibleJobWithReserve(
							ctx, "general_assistant", "bench-worker", concurrency, reserve, time.Hour, worker,
							func(RoutingRequirements) bool { return true },
						)
						if err != nil {
							b.Errorf("claim: %v", err)
							return
						}
						if job.JobID == "" {
							runtime.Gosched()
							continue
						}
						if _, err := repo.CompleteRunCanonical(ctx, CompleteRunInput{
							RunID:                job.RunID,
							AssistantMessageID:   job.AssistantMessageID,
							Content:              "ok",
							ExpectedStateVersion: job.ExpectedStateVersion,
						}); err != nil {
							b.Errorf("complete %s: %v", job.RunID, err)
							return
						}
						completed.Add(1)
					}
				}()
			}
			wg.Wait()
		})
	}
}
