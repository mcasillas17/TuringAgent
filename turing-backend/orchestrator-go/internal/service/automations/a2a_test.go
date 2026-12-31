package automations

import (
	"context"
	"path/filepath"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAutomationsRefuseA2AToolsAtSaveTime(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	srv := New(repository.New(database))
	_, err = srv.CreateAutomation(context.Background(), &turingv1.CreateAutomationRequest{
		Name:   "Poll peer",
		Prompt: "Ask the peer for updates",
		Schedule: &turingv1.AutomationSchedule{
			Kind:            turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL,
			IntervalMinutes: 30,
		},
		AllowedTools: []*turingv1.AutomationTool{{ServerName: "a2a", ToolName: "a2a.weather"}},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("CreateAutomation(a2a) err = %v, want FailedPrecondition", err)
	}
}
