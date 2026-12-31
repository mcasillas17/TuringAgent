package retention_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	retentionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/retention"
	settingssvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/settings"
)

func TestRetentionSettingsApplyLiveAndPopulateObservabilitySummary(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	repo := repository.New(database)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	defaults := settingssvc.DefaultsFromConfig(config.Config{
		ApprovalTTLMS:       65000,
		QueueMaxWaitMS:      3600000,
		QueueTimeoutPolicy:  "fail",
		JobMaxAttempts:      3,
		JobReaperIntervalMS: 60000,
	})
	retSvc := retentionsvc.New(repo, defaults.Retention)
	retSvc.SetClock(func() time.Time { return nowTime })

	settingsSvc := settingssvc.New(repo, defaults, nil, nil, nil)
	settingsSvc.SetRetention(retSvc, retSvc)

	sess, err := repo.CreateSession(ctx, "Live retention")
	if err != nil {
		t.Fatal(err)
	}
	oldTS := repository.FormatTimestamp(nowTime.Add(-45 * 24 * time.Hour))
	if _, err := database.ExecContext(ctx, `
		INSERT INTO events (id, session_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('e_old', ?, 'tr', 1, 'message.delta', '{}', ?)
	`, sess.SessionID, oldTS); err != nil {
		t.Fatal(err)
	}

	// Default sweep must be a no-op.
	if err := retSvc.SweepDuty(ctx); err != nil {
		t.Fatal(err)
	}
	if sum := retSvc.RetentionSummary(); sum.TotalSweeps != 0 || sum.EventsPruned != 0 {
		t.Fatalf("expected default no-op summary, got %+v", sum)
	}

	// Enable events retention live via SettingsService (OPS-002 CAS).
	resp, err := settingsSvc.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_RETENTION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Retention{
			Retention: &turingv1.RetentionServerSettings{
				EventsDays: 30,
				BatchLimit: 100,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetStale() || !resp.GetChanged() || !resp.GetAppliedLive() {
		t.Fatalf("unexpected retention update response: %+v", resp)
	}

	// Stale revision must be rejected without mutating live policy.
	staleResp, err := settingsSvc.UpdateServerSettingsGroup(ctx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_RETENTION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Retention{
			Retention: &turingv1.RetentionServerSettings{
				EventsDays: 7,
				BatchLimit: 100,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !staleResp.GetStale() || staleResp.GetChanged() {
		t.Fatalf("expected stale rejection, got %+v", staleResp)
	}

	// Maintenance duty now runs with the live 30-day policy and updates summary.
	if err := retSvc.SweepDuty(ctx); err != nil {
		t.Fatal(err)
	}
	snap, err := settingsSvc.GetServerSettings(ctx, &turingv1.GetServerSettingsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if snap.GetRetentionSummary().GetTotalSweeps() != 1 || snap.GetRetentionSummary().GetEventsPruned() != 1 {
		t.Fatalf("unexpected retention summary on GetServerSettings: %+v", snap.GetRetentionSummary())
	}
}
