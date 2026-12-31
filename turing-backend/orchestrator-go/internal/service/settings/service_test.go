package settings

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	runtimesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type recordingAppliers struct {
	mu          sync.Mutex
	delegations []repository.DelegationServerSettings
	ttls        []time.Duration
	deltas      []runtimesvc.DeltaBatchConfig
	queues      []struct {
		policy      runtimesvc.QueueWaitPolicy
		maxAttempts int
	}
}

func (r *recordingAppliers) ApplyDelegationSettings(enabled bool, maxDelegations int, resultMaxBytes int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.delegations = append(r.delegations, repository.DelegationServerSettings{
		AgentTeamEnabled:         enabled,
		MaxDelegationsPerRun:     maxDelegations,
		DelegationResultMaxBytes: resultMaxBytes,
	})
}

func (r *recordingAppliers) SetApprovalTTL(ttl time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ttls = append(r.ttls, ttl)
}

func (r *recordingAppliers) ApplyDeltaBatchConfig(_ context.Context, cfg runtimesvc.DeltaBatchConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deltas = append(r.deltas, cfg)
}

func (r *recordingAppliers) ApplyQueueSettings(policy runtimesvc.QueueWaitPolicy, maxAttempts int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queues = append(r.queues, struct {
		policy      runtimesvc.QueueWaitPolicy
		maxAttempts int
	}{policy: policy, maxAttempts: maxAttempts})
}

func newTestSettingsServer(t *testing.T, jobReaperEnabled bool) (*Server, *repository.Repository, *db.DB, *recordingAppliers) {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	appliers := &recordingAppliers{}
	defaults := repository.ServerSettingsDefaults{
		Delegation: repository.DelegationServerSettings{
			AgentTeamEnabled:         false,
			MaxDelegationsPerRun:     3,
			DelegationResultMaxBytes: 8192,
		},
		Approvals: repository.ApprovalsServerSettings{
			ApprovalTimeoutMS: 65000,
		},
		Streaming: repository.StreamingServerSettings{
			DeltaFlushIntervalMS: 50,
			DeltaFlushMaxBytes:   4096,
		},
		Queue: repository.QueueServerSettings{
			QueueMaxWaitMS:         12 * 60 * 60 * 1000,
			QueueNoWorkerTimeoutMS: 15 * 60 * 1000,
			QueueTimeoutPolicy:     string(runoutcome.QueueTimeoutPolicyFail),
			JobMaxAttempts:         3,
		},
		JobReaperEnabled: jobReaperEnabled,
	}
	return New(repo, defaults, appliers, appliers, appliers), repo, database, appliers
}

func countSettingsAuditRows(t *testing.T, database *db.DB) int {
	t.Helper()
	var n int
	if err := database.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM audit_logs WHERE action = 'server.settings.updated'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCompareAndSetRejectsStaleSecondSaveAndNoOpWritesNoAudit(t *testing.T) {
	ctx := context.Background()
	srv, _, database, appliers := newTestSettingsServer(t, true)

	snap, err := srv.GetServerSettings(ctx, &turingv1.GetServerSettingsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if snap.GetApprovals().GetRevision() != 0 || snap.GetApprovals().GetApprovalTimeoutMs() != 65000 {
		t.Fatalf("initial approvals = %+v", snap.GetApprovals())
	}
	if len(snap.GetHostOwnedCategories()) == 0 {
		t.Fatal("expected host_owned_categories notice")
	}

	// No-op at current revision writes nothing, bumps no revision, writes no audit row.
	noopResp, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 65000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if noopResp.GetStale() || noopResp.GetChanged() || noopResp.GetSnapshot().GetApprovals().GetRevision() != 0 {
		t.Fatalf("no-op response = %+v", noopResp)
	}
	if got := countSettingsAuditRows(t, database); got != 0 {
		t.Fatalf("no-op audit count = %d, want 0", got)
	}
	if len(appliers.ttls) != 0 {
		t.Fatalf("no-op should not call live applier, got %v", appliers.ttls)
	}

	// First save from base revision 0 (lowering <= 65000ms baseline) succeeds,
	// bumps to 1, applies live, records audit.
	first, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 45000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.GetStale() || !first.GetChanged() || !first.GetAppliedLive() || first.GetSnapshot().GetApprovals().GetRevision() != 1 {
		t.Fatalf("first save = %+v", first)
	}
	if len(appliers.ttls) != 1 || appliers.ttls[0] != 45*time.Second {
		t.Fatalf("applied TTLs = %v, want [45s]", appliers.ttls)
	}
	if got := countSettingsAuditRows(t, database); got != 1 {
		t.Fatalf("audit count = %d, want 1", got)
	}

	// Second save from the same stale base revision 0 (even with the same value!) is refused.
	second, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 45000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !second.GetStale() || second.GetChanged() || second.GetAppliedLive() {
		t.Fatalf("stale save = %+v, want stale=true changed=false", second)
	}
	if second.GetSnapshot().GetApprovals().GetApprovalTimeoutMs() != 45000 || second.GetSnapshot().GetApprovals().GetRevision() != 1 {
		t.Fatalf("stale snapshot = %+v", second.GetSnapshot().GetApprovals())
	}
	if got := countSettingsAuditRows(t, database); got != 1 {
		t.Fatalf("stale save wrote audit row: count = %d", got)
	}

	// Issue 4: Raising approval_timeout_ms above startup baseline (65000ms)
	// persists & updates orchestrator, and honestly reports AppliedLive=false.
	raised, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 1,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 120000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if raised.GetStale() || !raised.GetChanged() || raised.GetAppliedLive() {
		t.Fatalf("raised approval timeout = %+v, want changed=true applied_live=false", raised)
	}
	if !strings.Contains(raised.GetApplyMessage(), "TURING_APPROVAL_WAIT_TIMEOUT_MS") {
		t.Fatalf("expected worker restart notice, got %q", raised.GetApplyMessage())
	}

	// Monotonic lastAppliedRev prevents an out-of-order older snapshot from
	// overwriting a newer live applied setting.
	prevCount := len(appliers.ttls)
	srv.applyGroup(ctx, repository.ServerSettingsGroupApprovals, repository.ServerSettingsSnapshot{
		Approvals: repository.ApprovalsServerSettings{ApprovalTimeoutMS: 30000, Revision: 1},
	})
	if len(appliers.ttls) != prevCount {
		t.Fatalf("out-of-order applyGroup overwrote newer revision: %v", appliers.ttls)
	}
}

func TestOverlappingSlowValidationAndMovedDependencyGroupAreRefused(t *testing.T) {
	ctx := context.Background()
	srv, _, _, _ := newTestSettingsServer(t, true)

	// Move queue group to revision 1 before attempting a delegation save that depends on queue rev 0.
	qResp, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Queue{
			Queue: &turingv1.QueueServerSettings{
				QueueMaxWaitMs:         24 * 60 * 60 * 1000,
				QueueNoWorkerTimeoutMs: 15 * 60 * 1000,
				QueueTimeoutPolicy:     "cancel",
				JobMaxAttempts:         4,
			},
		},
	})
	if err != nil || qResp.GetStale() || qResp.GetSnapshot().GetQueue().GetRevision() != 1 {
		t.Fatalf("queue update = %+v, %v", qResp, err)
	}

	// Dependency revision mismatch must refuse as stale.
	depStale, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:               turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION,
		ExpectedRevision:    0,
		DependencyRevisions: map[string]int64{"queue": 0},
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Delegation{
			Delegation: &turingv1.DelegationServerSettings{
				AgentTeamEnabled:         true,
				MaxDelegationsPerRun:     3,
				DelegationResultMaxBytes: 8192,
			},
		},
	})
	if err != nil || !depStale.GetStale() || depStale.GetChanged() {
		t.Fatalf("moved dependency group = %+v, %v; want stale", depStale, err)
	}

	// Slow validation overlapping another commit on the same group: the slower writer loses CAS.
	entered := make(chan struct{})
	release := make(chan struct{})
	var hooked atomic.Bool
	srv.beforeCommit = func() {
		if hooked.CompareAndSwap(false, true) {
			close(entered)
			<-release
		}
	}
	var slowResp *turingv1.UpdateServerSettingsGroupResponse
	var slowErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		slowResp, slowErr = srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
			Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_STREAMING,
			ExpectedRevision: 0,
			Settings: &turingv1.UpdateServerSettingsGroupRequest_Streaming{
				Streaming: &turingv1.StreamingServerSettings{
					DeltaFlushIntervalMs: 120,
					DeltaFlushMaxBytes:   8192,
				},
			},
		})
	}()
	<-entered
	// Fast writer commits revision 1 while slow writer is paused after validation.
	fastResp, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_STREAMING,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Streaming{
			Streaming: &turingv1.StreamingServerSettings{
				DeltaFlushIntervalMs: 25,
				DeltaFlushMaxBytes:   2048,
			},
		},
	})
	if err != nil || fastResp.GetStale() || !fastResp.GetChanged() {
		t.Fatalf("fast writer = %+v, %v", fastResp, err)
	}
	close(release)
	<-done
	if slowErr != nil || !slowResp.GetStale() || slowResp.GetChanged() {
		t.Fatalf("slow writer = %+v, %v; want stale", slowResp, slowErr)
	}
	if slowResp.GetSnapshot().GetStreaming().GetDeltaFlushIntervalMs() != 25 {
		t.Fatalf("slow writer conflict snapshot = %+v, want fast writer value 25", slowResp.GetSnapshot().GetStreaming())
	}
}

func TestCrossGroupInvariantsAndCorruptRowRepair(t *testing.T) {
	ctx := context.Background()

	// Without reaper enabled, enabling delegation must be rejected.
	noReaper, _, _, _ := newTestSettingsServer(t, false)
	_, err := noReaper.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Delegation{
			Delegation: &turingv1.DelegationServerSettings{
				AgentTeamEnabled:         true,
				MaxDelegationsPerRun:     3,
				DelegationResultMaxBytes: 8192,
			},
		},
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("enable delegation without reaper = %v, want InvalidArgument", err)
	}

	// With reaper enabled, enabling delegation then setting queue_max_wait_ms=0 is refused.
	srv, _, database, appliers := newTestSettingsServer(t, true)
	resp, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Delegation{
			Delegation: &turingv1.DelegationServerSettings{
				AgentTeamEnabled:         true,
				MaxDelegationsPerRun:     2,
				DelegationResultMaxBytes: 4096,
			},
		},
	})
	if err != nil || resp.GetStale() || !resp.GetChanged() {
		t.Fatalf("enable delegation = %+v, %v", resp, err)
	}
	_, err = srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Queue{
			Queue: &turingv1.QueueServerSettings{
				QueueMaxWaitMs:         0,
				QueueNoWorkerTimeoutMs: 0,
				QueueTimeoutPolicy:     "fail",
				JobMaxAttempts:         3,
			},
		},
	})
	if status.Code(err) != codes.InvalidArgument || !strings.Contains(err.Error(), "queue_max_wait_ms") {
		t.Fatalf("queue_max_wait_ms=0 while team on = %v, want InvalidArgument", err)
	}

	// Corrupt stored JSON reports Unavailable=true at stored revision and can be repaired.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, revision, updated_at)
		VALUES ('ops_settings.approvals', '{corrupt', 7, '2026-11-01T00:00:00Z')
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, revision = excluded.revision
	`); err != nil {
		t.Fatal(err)
	}
	snap, err := srv.GetServerSettings(ctx, &turingv1.GetServerSettingsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !snap.GetApprovals().GetUnavailable() || snap.GetApprovals().GetRevision() != 7 || snap.GetApprovals().GetApprovalTimeoutMs() != 65000 {
		t.Fatalf("corrupt approvals snapshot = %+v", snap.GetApprovals())
	}
	repaired, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 7,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 65000},
		},
	})
	if err != nil || repaired.GetStale() || !repaired.GetChanged() || repaired.GetSnapshot().GetApprovals().GetUnavailable() || repaired.GetSnapshot().GetApprovals().GetRevision() != 8 {
		t.Fatalf("repair response = %+v, %v", repaired, err)
	}
	if len(appliers.ttls) != 1 || appliers.ttls[0] != 65*time.Second {
		t.Fatalf("repaired TTL applier = %v", appliers.ttls)
	}
}

func TestValidationRejectsOversizedDelegationFrameAndInvalidQueueValues(t *testing.T) {
	ctx := context.Background()
	srv, _, _, _ := newTestSettingsServer(t, true)

	// 10 * (8192 + 1024) + 1024 > 64 KiB frame budget -> InvalidArgument.
	_, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Delegation{
			Delegation: &turingv1.DelegationServerSettings{
				AgentTeamEnabled:         false,
				MaxDelegationsPerRun:     10,
				DelegationResultMaxBytes: 8192,
			},
		},
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("oversized delegation frame = %v, want InvalidArgument", err)
	}

	// 30-day max queue wait (exceeds math.MaxInt32 ms) must be accepted cleanly in int64.
	thirtyDaysMS := int64(30 * 24 * 60 * 60 * 1000)
	okResp, err := srv.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Queue{
			Queue: &turingv1.QueueServerSettings{
				QueueMaxWaitMs:         thirtyDaysMS,
				QueueNoWorkerTimeoutMs: 60000,
				QueueTimeoutPolicy:     "fail",
				JobMaxAttempts:         2,
			},
		},
	})
	if err != nil || okResp.GetSnapshot().GetQueue().GetQueueMaxWaitMs() != thirtyDaysMS {
		t.Fatalf("30-day int64 queue wait = %+v, %v", okResp, err)
	}
}
