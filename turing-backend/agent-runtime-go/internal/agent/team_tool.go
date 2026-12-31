package agent

import (
	"context"
	"errors"
	"log"
	"slices"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	teamServerName   = "team"
	teamDelegateName = "team.delegate"
	teamDelegateTool = teamServerName + "/" + teamDelegateName
	teamAskName      = "team.ask"
	teamAskTool      = teamServerName + "/" + teamAskName
)

func isTeamToolName(name string) bool {
	return name == teamDelegateName || name == teamAskName
}

func isTeamQualifiedTool(name string) bool {
	return name == teamDelegateTool || name == teamAskTool
}

// withoutTeamTool sets team/team.delegate and team/team.ask aside from a
// frozen set. Team tools are per run and never in the static registry, so
// resolving the set with them would refuse every run that may delegate or ask;
// the job's own set is not changed, so consent, dispatch enforcement and the
// beacon still see all of it.
func withoutTeamTool(selected []string) []string {
	return slices.DeleteFunc(slices.Clone(selected), isTeamQualifiedTool)
}

// teamDefinitions returns the per-run team tool(s) this run was given when it
// was enqueued (team.delegate for chat turns, or team.ask for eligible local
// specialist runs). A frozen set naming neither skips ListTeamTools entirely.
// Asked for per run and never cached, because the schema belongs to one run.
func (a *GeneralAssistant) teamDefinitions(ctx context.Context, job *turingv1.AgentJob, registry *ToolRegistry) []llm.ToolDefinition {
	if a.tools == nil || a.tools.Team == nil {
		return nil
	}
	enforced := job.GetEgressDecision() != nil || job.GetEnforceSelectedTools()
	wantDelegate := (!enforced && job.GetAgentProfile() == nil) || slices.Contains(job.GetSelectedTools(), teamDelegateTool)
	wantAsk := (!enforced && job.GetAgentProfile() != nil) || slices.Contains(job.GetSelectedTools(), teamAskTool)
	if wantDelegate {
		// Two tools with one name would leave the model, and the dispatcher, to
		// guess which one it meant.
		if _, exists := registry.Lookup(teamDelegateName); exists {
			log.Printf("run %s: a registered tool is named %s, so the team is not offered", job.GetRunId(), teamDelegateName)
			wantDelegate = false
		}
	}
	if wantAsk {
		if _, exists := registry.Lookup(teamAskName); exists {
			log.Printf("run %s: a registered tool is named %s, so the team tool is not offered", job.GetRunId(), teamAskName)
			wantAsk = false
		}
	}
	if !wantDelegate && !wantAsk {
		return nil
	}
	// Bounded like any other tool discovery, so a hung orchestrator costs the
	// run its team rather than the worker's slot.
	listCtx, cancel := boundedContext(ctx, a.toolTimeout())
	response, err := a.tools.Team.ListTeamTools(listCtx, job.GetRunId())
	cancel()
	if err != nil {
		log.Printf("run %s: team tools unavailable: %v", job.GetRunId(), err)
		return nil
	}
	var out []llm.ToolDefinition
	for _, descriptor := range response.GetTools() {
		name := descriptor.GetToolName()
		if !isTeamToolName(name) || !descriptor.GetEnabled() ||
			descriptor.GetPolicy() == turingv1.ToolPolicy_TOOL_POLICY_DISABLED {
			continue
		}
		if (name == teamDelegateName && !wantDelegate) || (name == teamAskName && !wantAsk) {
			continue
		}
		if enforced && !slices.Contains(job.GetSelectedTools(), teamServerName+"/"+name) {
			continue
		}
		listing := map[string]any{"name": name, "description": descriptor.GetDescription()}
		if descriptor.GetSchema() != nil {
			listing["inputSchema"] = descriptor.GetSchema().AsMap()
		}
		// The registry's own checks, so the team's schema reaches the model
		// in the same shape as every other tool's.
		team, err := BuildToolRegistry(ctx, map[string]ToolLister{teamServerName: teamListing{listing}})
		if err != nil {
			log.Printf("run %s: team tool %s is malformed: %v", job.GetRunId(), name, err)
			continue
		}
		if definitions := team.Definitions(); len(definitions) == 1 {
			out = append(out, definitions[0])
		}
	}
	return out
}

// teamListing presents one run's team tool to BuildToolRegistry. It never
// runs a call: team calls are dispatched through mcp.TeamCallClient.
type teamListing []map[string]any

func (l teamListing) ListTools(context.Context) ([]map[string]any, error) { return l, nil }

func (teamListing) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("team tools require orchestrator caller-side enforcement")
}

// advertisedTeamTools are the names a worker with team support advertises so
// the orchestrator accepts team.delegate and team.ask beacons from it and the
// names can enter frozen tool sets. Their schemas are generic: each run's
// schema comes from ListTeamTools.
func advertisedTeamTools() ([]*turingv1.DiscoveredTool, error) {
	out := make([]*turingv1.DiscoveredTool, 0, 2)
	for _, toolName := range []string{teamDelegateName, teamAskName} {
		schema, err := structpb.NewStruct(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"agent":   map[string]any{"type": "string"},
				"task":    map[string]any{"type": "string"},
				"context": map[string]any{"type": "string"},
			},
			"required": []any{"agent", "task"},
		})
		if err != nil {
			return nil, err
		}
		out = append(out, &turingv1.DiscoveredTool{ServerName: teamServerName, ToolName: toolName, Schema: schema})
	}
	return out, nil
}
