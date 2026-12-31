package chat

import (
	"context"
	"log"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// teamRosterSource is the slice of the team service that knows who is on the
// team now. A nil source is a team that is off.
type teamRosterSource interface {
	Roster(context.Context) ([]repository.TeamRosterEntry, error)
	// Continuation is what the continuation of a run on route may use.
	Continuation(context.Context, repository.RoutingRequirements) (repository.TeamContinuation, error)
}

// SetTeamRoster gives attended Turing runs the team to delegate to (and
// computes frozen continuations for MCPP-005 deferred remote MCP operations).
func (s *Server) SetTeamRoster(source teamRosterSource) {
	s.team = source
}

// SetDeferredMCPResultsEnabled enables MCPP-005 deferred remote MCP disclosure
// and frozen local-model continuation preparation on attended chat turns.
func (s *Server) SetDeferredMCPResultsEnabled(enabled bool) {
	s.deferredMCPResultsEnabled = enabled
}

// teamRosterFor is the team an attended run is offered: only a run on a local
// model, in a conversation not routed to an external agent, that a
// team-protocol worker can serve whole — model, requested tools, context and
// capacity, the route the enqueue will validate with the team's minimum.
// Chat runs only Turing, the general assistant, so every run that passes is
// Turing's. Every other run gets nil and is enqueued exactly as before. The
// team is optional, so failing to read it leaves the run without it rather
// than refusing the message. The run's continuation is frozen with it, and a
// team whose continuation cannot be worked out is not offered either: its
// results would have nowhere to go. When MCPP-005 deferred MCP results are
// enabled, a local attended turn also freezes its continuation even if no
// specialist profile is active.
type enabledTeamRosterSource interface {
	Enabled() bool
}

func (s *Server) teamRosterFor(ctx context.Context, input repository.EnqueueUserMessageInput) ([]repository.TeamRosterEntry, repository.TeamContinuation, bool, error) {
	none := repository.TeamContinuation{}
	if s.team == nil || s.runtime == nil || input.ModelProvider == "openai_compatible" {
		return nil, none, false, nil
	}
	if !s.deferredMCPResultsEnabled {
		if checker, ok := s.team.(enabledTeamRosterSource); ok && !checker.Enabled() {
			return nil, none, false, nil
		}
	}
	if _, routed, err := s.repo.GetSessionAgent(ctx, input.SessionID); err != nil {
		return nil, none, false, mapSessionError(ctx, err)
	} else if routed {
		return nil, none, false, nil
	}
	route := repository.EnqueueRoutingRequirements(input)
	route.MinimumTeamProtocolVersion = 1
	if s.runtime.ValidateRouting(ctx, route) != nil {
		return nil, none, false, nil
	}
	roster, err := s.team.Roster(ctx)
	if err != nil {
		log.Printf("chat: reading the team failed; the run is not offered it: %v", err)
		roster = nil
	}
	if len(roster) == 0 && !s.deferredMCPResultsEnabled {
		return nil, none, false, nil
	}
	continuation, err := s.team.Continuation(ctx, route)
	if err != nil {
		log.Printf("chat: working out the run's continuation failed; team/deferred continuation omitted: %v", err)
		return nil, none, false, nil
	}
	return roster, continuation, s.deferredMCPResultsEnabled, nil
}
