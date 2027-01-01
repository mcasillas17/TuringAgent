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

// localOnlyTeamRosterSource is optionally implemented by team.Server to serve
// strictly local-only specialists and a local-only continuation for
// ExternalAgent-routed conversations that explicitly opt into delegation.
type localOnlyTeamRosterSource interface {
	LocalOnlyRoster(context.Context) ([]repository.TeamRosterEntry, error)
	LocalContinuation(context.Context) (repository.TeamContinuation, error)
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

type enabledTeamRosterSource interface {
	Enabled() bool
}

// teamRosterFor is the team an attended run is offered:
//   - A local-model run (not routed to an ExternalAgent) gets the active team
//     whenever a team-protocol worker can serve its route, plus deferred MCP
//     continuation preparation when MCPP-005 is enabled.
//   - An ExternalAgent-routed run gets nil by default. Only when the session or
//     turn explicitly opts into external_delegation_enabled does it receive the
//     strictly local-only roster paired with a strictly local continuation
//     (so specialist work and results stay on-machine and never leave without
//     explicit consent).
//   - A direct OpenAI-compatible run gets nil.
func (s *Server) teamRosterFor(ctx context.Context, input repository.EnqueueUserMessageInput) ([]repository.TeamRosterEntry, repository.TeamContinuation, bool, error) {
	none := repository.TeamContinuation{}
	if s.team == nil || s.runtime == nil {
		return nil, none, false, nil
	}
	if !s.deferredMCPResultsEnabled {
		if checker, ok := s.team.(enabledTeamRosterSource); ok && !checker.Enabled() {
			return nil, none, false, nil
		}
	}
	if _, harnessRouted, err := s.repo.GetSessionAgentHarness(ctx, input.SessionID); err != nil {
		return nil, none, false, mapSessionError(ctx, err)
	} else if harnessRouted {
		// Specialist delegation stays off on external agent harness runs.
		return nil, none, false, nil
	}
	extAgent, routed, err := s.repo.GetSessionAgent(ctx, input.SessionID)
	if err != nil {
		return nil, none, false, mapSessionError(ctx, err)
	}
	if routed {
		if checker, ok := s.team.(enabledTeamRosterSource); ok && !checker.Enabled() {
			return nil, none, false, nil
		}
		memoryPolicy, err := s.repo.ResolveSessionMemoryPolicy(ctx, input.SessionID, input.MemoryControl)
		if err != nil {
			return nil, none, false, err
		}
		if !memoryPolicy.ExternalDelegation {
			return nil, none, false, nil
		}
		localSource, ok := s.team.(localOnlyTeamRosterSource)
		if !ok {
			return nil, none, false, nil
		}
		route := repository.RoutingRequirements{
			AgentID:                        input.AgentID,
			ModelProvider:                  "openai_compatible",
			Model:                          extAgent.Model,
			RequestedTools:                 input.RequestedTools,
			RequiredContextTokens:          input.RequiredContextTokens,
			MinimumWorkerMaxConcurrentRuns: input.MinimumWorkerMaxConcurrentRuns,
			ExternalAgent:                  true,
			ExternalAgentCredentialRef:     extAgent.CredentialRef,
			RemoteEgressDecision:           true,
			MinimumTeamProtocolVersion:     1,
		}
		if s.runtime.ValidateRouting(ctx, route) != nil {
			return nil, none, false, nil
		}
		roster, err := localSource.LocalOnlyRoster(ctx)
		if err != nil {
			log.Printf("chat: reading local-only team failed; the run is not offered it: %v", err)
			return nil, none, false, nil
		}
		if len(roster) == 0 {
			return nil, none, false, nil
		}
		continuation, err := localSource.LocalContinuation(ctx)
		if err != nil {
			log.Printf("chat: working out local continuation failed; the run is not offered the team: %v", err)
			return nil, none, false, nil
		}
		if continuation.ModelProvider != "ollama" || continuation.Model == "" {
			return nil, none, false, nil
		}
		return roster, continuation, false, nil
	}
	if input.ModelProvider == "openai_compatible" {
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
