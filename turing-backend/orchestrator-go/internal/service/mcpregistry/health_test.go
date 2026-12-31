package mcpregistry

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func findHealthComp(t *testing.T, snap health.Snapshot, id health.ComponentID) health.ComponentSnapshot {
	t.Helper()
	for _, comp := range snap.Components {
		if comp.ID == id {
			return comp
		}
	}
	t.Fatalf("component %q missing from %+v", id, snap.Components)
	return health.ComponentSnapshot{}
}

func newMCPHealthHarness(t *testing.T) (*Server, *repository.Repository, *health.Tracker) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "mcp_health.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	srv := New(repo, nil, nil)
	tracker := health.NewTracker()
	if err := srv.AttachHealth(tracker, true); err != nil {
		t.Fatal(err)
	}
	return srv, repo, tracker
}

func TestBundledMCPHealthDiscoveryNeverClearsActiveErrorAndPausedWhenAllToolsDisabled(t *testing.T) {
	ctx := context.Background()
	srv, repo, tracker := newMCPHealthHarness(t)

	// Seed present tools for bundled files and system servers.
	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "files", ToolName: "files.read", Policy: "safe", SchemaJSON: `{}`},
		{ServerName: "system", ToolName: "system.time", Policy: "safe", SchemaJSON: `{}`},
	}); err != nil {
		t.Fatal(err)
	}

	// Initial worker discovery transitions starting -> ready.
	srv.NotifyBundledDiscovery(ctx, 1)
	if got := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles); got.State != health.StateReady {
		t.Fatalf("mcp_files after discovery = %+v, want ready", got)
	}

	// Three consecutive transport failures enter error (restart_may_fix).
	srv.RecordBundledToolOutcome("files", false, true)
	srv.RecordBundledToolOutcome("files", false, true)
	if got := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles); got.State != health.StateReady {
		t.Fatalf("after 2 transport failures = %+v, want still ready", got)
	}
	srv.RecordBundledToolOutcome("files", false, true)
	if got := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles); got.State != health.StateError || got.Remedy != health.RemedyRestartMayFix {
		t.Fatalf("after 3 transport failures = %+v, want error restart_may_fix", got)
	}

	// Worker connect/disconnect events MUST NOT clear an active MCP error.
	srv.NotifyBundledDiscovery(ctx, 1)
	if got := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles); got.State != health.StateError {
		t.Fatalf("NotifyBundledDiscovery cleared active mcp_files error: %+v", got)
	}

	// Only a successful tool call on files clears its error.
	srv.RecordBundledToolOutcome("files", true, false)
	if got := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles); got.State != health.StateReady {
		t.Fatalf("after own success = %+v, want ready", got)
	}

	// Disabling every individual tool on bundled files server reports paused
	// (owner_disabled), NOT degraded / restart_may_fix.
	if err := repo.SetToolPolicyByName(ctx, "files", "files.read", "disabled"); err != nil {
		t.Fatal(err)
	}
	srv.NotifyBundledDiscovery(ctx, 1)
	gotFiles := findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles)
	if gotFiles.State != health.StatePaused || gotFiles.ReasonCode != health.ReasonOwnerDisabled || gotFiles.Remedy != health.RemedyNone {
		t.Fatalf("all bundled tools disabled = %+v, want paused owner_disabled none", gotFiles)
	}
	if !tracker.Snapshot().OK {
		t.Fatalf("owner-disabled bundled tools degraded overall OK: %+v", tracker.Snapshot())
	}

	// Re-enabling a tool with 0 connected workers degrades after a worker was seen.
	if err := repo.SetToolPolicyByName(ctx, "files", "files.read", "safe"); err != nil {
		t.Fatal(err)
	}
	srv.NotifyBundledDiscovery(ctx, 0)
	gotFiles = findHealthComp(t, tracker.Snapshot(), health.ComponentMCPFiles)
	if gotFiles.State != health.StateDegraded || gotFiles.ReasonCode != health.ReasonToolsUnavailable {
		t.Fatalf("0 connected workers after worker seen = %+v, want degraded tools_unavailable", gotFiles)
	}
}
