package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
)

// TeamDelegateTool and TeamAskTool are the qualified names of the two team
// pseudo-tools. Turing runs use team.delegate; local specialist runs whose
// profile declares team.ask may broker peer requests via team.ask.
const (
	TeamDelegateTool = "team/team.delegate"
	TeamAskTool      = "team/team.ask"
)

// TeamRosterEntry is one specialist a run may delegate or ask, frozen onto
// the run's job when it is enqueued: a profile edited, disabled or revoked
// while the run waits never changes the team that run was offered.
type TeamRosterEntry struct {
	ProfileID   string   `json:"profileId"`
	Revision    string   `json:"revision"`
	Name        string   `json:"name"`
	Emoji       string   `json:"emoji"`
	Description string   `json:"description"`
	Tools       []string `json:"tools"`
	// HasEgress is true when the specialist uses a remote ExternalAgent or
	// declares any egressing tool (integrations, remote MCP, web, webhooks,
	// A2A). Tainted specialists and ExternalAgent conversations cannot target
	// entries with HasEgress.
	HasEgress bool `json:"hasEgress,omitempty"`
}

// teamRosterForRoute is the roster a run on this route may carry. The service
// builds one only for a run that can delegate; this is the writer refusing to
// freeze one onto a run that cannot.
//
// A local-model run may carry any active roster (subject to an egress
// decision naming team.delegate if present). An ExternalAgent-routed run may
// carry a strictly local-only roster ONLY when explicitly opted in via
// memoryPolicy.ExternalDelegation AND covered by an egress decision that names
// team/team.delegate. Direct OpenAI runs never carry a roster.
func teamRosterForRoute(input EnqueueUserMessageInput, route RoutingRequirements, memoryPolicy EffectiveMemoryPolicy) []TeamRosterEntry {
	if len(input.TeamRoster) == 0 || route.AgentHarness {
		return nil
	}
	if route.ModelProvider == "openai_compatible" {
		if !route.ExternalAgent || !memoryPolicy.ExternalDelegation {
			return nil
		}
		if input.EgressDecision == nil || !slices.Contains(input.EgressDecision.SelectedTools, TeamDelegateTool) {
			return nil
		}
		// ExternalAgent opt-in delegation is strictly local-only: every entry
		// must have HasEgress == false, and the frozen continuation must target
		// a local model so specialist results never leave the machine.
		if input.TeamContinuation.ModelProvider != "ollama" || input.TeamContinuation.Model == "" {
			return nil
		}
		for _, entry := range input.TeamRoster {
			if entry.HasEgress {
				return nil
			}
		}
		return input.TeamRoster
	}
	if input.EgressDecision != nil && !slices.Contains(input.EgressDecision.SelectedTools, TeamDelegateTool) {
		return nil
	}
	return input.TeamRoster
}

// TeamContinuation is what a run's continuation may use, frozen onto the run
// beside its roster so the join, inside whichever transaction finishes the
// last task, reads nothing but the database.
type TeamContinuation struct {
	// Tools are the continuation's selected tools: the tools of the run's
	// route on team-protocol workers, less the team, egressing tools and
	// disabled ones.
	Tools []string `json:"tools"`
	// ResultMaxBytes is how much of each specialist's result the join keeps.
	ResultMaxBytes int `json:"resultMaxBytes"`
	// Optional local model override for ExternalAgent-routed chat turns so the
	// join synthesizes local specialist results on-machine without off-machine
	// egress.
	ModelProvider string `json:"modelProvider,omitempty"`
	Model         string `json:"model,omitempty"`
	// Optional local engine pin (e.g., "ds4" when "ollama" is default) so
	// delegation and deferred MCP continuations route back to the session's
	// pinned local engine instead of falling back to the default engine.
	LocalEngineID string `json:"localEngineId,omitempty"`
}

// frozenTeamContinuation is the continuation frozen onto a run that keeps its
// roster. A continuation never gains a tool its parent lacked, so a parent
// whose tools a decision froze keeps only the continuation tools that set
// holds.
func frozenTeamContinuation(continuation TeamContinuation, frozen bool, selectedTools []string, localEngineID string) TeamContinuation {
	tools := make([]string, 0, len(continuation.Tools))
	for _, tool := range continuation.Tools {
		if !frozen || slices.Contains(selectedTools, tool) {
			tools = append(tools, tool)
		}
	}
	continuation.Tools = tools
	if continuation.ModelProvider == "" {
		continuation.LocalEngineID = localEngineID
	}
	return continuation
}

// SessionHasDelegations reports whether a conversation has delegated a task.
// Every later turn in one needs a team-protocol worker.
func (r *Repository) SessionHasDelegations(ctx context.Context, sessionID string) (bool, error) {
	return sessionHasDelegationsTx(ctx, r.db, sessionID)
}

func sessionHasDelegationsTx(ctx context.Context, q rowQuerier, sessionID string) (bool, error) {
	var delegated bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM delegations WHERE parent_session_id = ?)
			OR EXISTS(SELECT 1 FROM mcp_deferred_operations WHERE session_id = ?)`,
		sessionID, sessionID).Scan(&delegated)
	return delegated, err
}

// RunTeamContinuation reads the continuation frozen onto the run's job: the
// zero value for a run that was not offered the team.
func (r *Repository) RunTeamContinuation(ctx context.Context, runID string) (TeamContinuation, error) {
	return runTeamContinuation(ctx, r.db, runID)
}

func runTeamContinuation(ctx context.Context, q rowQuerier, runID string) (TeamContinuation, error) {
	var raw sql.NullString
	if err := q.QueryRowContext(ctx,
		`SELECT json_extract(payload_json, '$.teamContinuation') FROM jobs WHERE run_id = ?`, runID,
	).Scan(&raw); err != nil {
		return TeamContinuation{}, err
	}
	var continuation TeamContinuation
	if !raw.Valid {
		return continuation, nil
	}
	err := json.Unmarshal([]byte(raw.String), &continuation)
	return continuation, err
}

// RunTeamToolContext returns the session kind ('chat' or 'delegation'), the
// frozen roster, and the enforced tool selection for runID in one query.
// Returns sql.ErrNoRows when the run has no job.
func (r *Repository) RunTeamToolContext(ctx context.Context, runID string) (string, []TeamRosterEntry, ToolSelection, error) {
	var kind string
	var rosterRaw sql.NullString
	var enforced bool
	var selectedJSON string
	if err := r.db.QueryRowContext(ctx, `
		SELECT s.kind,
			json_extract(j.payload_json, '$.teamRoster'),
			COALESCE(json_extract(j.payload_json, '$.enforceSelectedTools'), 0) = 1,
			COALESCE(json_extract(j.payload_json, '$.selectedTools'), '[]')
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		JOIN sessions s ON s.id = r.session_id
		WHERE j.run_id = ?`, runID,
	).Scan(&kind, &rosterRaw, &enforced, &selectedJSON); err != nil {
		return "", nil, ToolSelection{}, err
	}
	var roster []TeamRosterEntry
	if rosterRaw.Valid && rosterRaw.String != "" && rosterRaw.String != "null" {
		if err := json.Unmarshal([]byte(rosterRaw.String), &roster); err != nil {
			return "", nil, ToolSelection{}, err
		}
	}
	var selection ToolSelection
	if enforced {
		var tools []string
		if err := json.Unmarshal([]byte(selectedJSON), &tools); err != nil {
			return "", nil, ToolSelection{}, err
		}
		selection = ToolSelection{Enforced: true, Tools: tools}
	}
	return kind, roster, selection, nil
}

// RunTeamRoster reads the roster frozen onto the run's job, never the live
// profiles. It is empty for a run that was not offered the team, and
// sql.ErrNoRows when the run has no job.
func (r *Repository) RunTeamRoster(ctx context.Context, runID string) ([]TeamRosterEntry, error) {
	var raw sql.NullString
	if err := r.db.QueryRowContext(ctx,
		`SELECT json_extract(payload_json, '$.teamRoster') FROM jobs WHERE run_id = ?`, runID,
	).Scan(&raw); err != nil {
		return nil, err
	}
	if !raw.Valid {
		return nil, nil
	}
	var roster []TeamRosterEntry
	if err := json.Unmarshal([]byte(raw.String), &roster); err != nil {
		return nil, err
	}
	return roster, nil
}
