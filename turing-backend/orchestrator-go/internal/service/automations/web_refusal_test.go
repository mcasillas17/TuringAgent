package automations

import (
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAutomationsRefuseWebToolsAtSaveTime(t *testing.T) {
	server, _, ctx := newTestServer(t)

	for _, tool := range []string{"web.fetch", "web.search"} {
		_, err := server.CreateAutomation(ctx, &turingv1.CreateAutomationRequest{
			Name:     "Web " + tool,
			Prompt:   "Check the web",
			Schedule: &turingv1.AutomationSchedule{Kind: turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL, IntervalMinutes: 60},
			AllowedTools: []*turingv1.AutomationTool{
				{ServerName: "web", ToolName: tool},
			},
		})
		if status.Code(err) != codes.FailedPrecondition || status.Convert(err).Message() != "web tools are not available to automations" {
			t.Fatalf("CreateAutomation(%s) err = %v, want FailedPrecondition for web tools", tool, err)
		}
	}

	created, err := server.CreateAutomation(ctx, &turingv1.CreateAutomationRequest{
		Name:     "Safe Local Automation",
		Prompt:   "Check local time",
		Schedule: &turingv1.AutomationSchedule{Kind: turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL, IntervalMinutes: 60},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.UpdateAutomation(ctx, &turingv1.UpdateAutomationRequest{
		AutomationId: created.GetAutomationId(),
		Name:         created.GetName(),
		Prompt:       created.GetPrompt(),
		Schedule:     created.GetSchedule(),
		AllowedTools: []*turingv1.AutomationTool{{ServerName: "web", ToolName: "web.fetch"}},
	}); status.Code(err) != codes.FailedPrecondition || status.Convert(err).Message() != "web tools are not available to automations" {
		t.Fatalf("UpdateAutomation(web.fetch) err = %v, want FailedPrecondition for web tools", err)
	}
}
