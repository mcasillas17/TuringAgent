package team

import (
	"context"
	"slices"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

// Roster is the team a Turing run enqueued now may delegate to: the active
// profiles, ordered by ID, each with the tools its child would receive. It is
// nil while the team is off.
func (s *Server) Roster(ctx context.Context) ([]repository.TeamRosterEntry, error) {
	if !s.Enabled() {
		return nil, nil
	}
	profiles, err := s.repo.ListAgentProfiles(ctx)
	if err != nil {
		return nil, err
	}
	resolver, err := s.newResolver(ctx)
	if err != nil {
		return nil, err
	}
	var roster []repository.TeamRosterEntry
	for _, profile := range profiles {
		resolved := resolver.resolve(profile)
		if resolved.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
			continue
		}
		roster = append(roster, repository.TeamRosterEntry{
			ProfileID: resolved.GetProfileId(), Revision: resolved.GetRevision(),
			Name: resolved.GetName(), Emoji: resolved.GetEmoji(), Description: resolved.GetDescription(),
			Tools:     resolved.GetResolvedTools(),
			HasEgress: resolved.GetExternalAgent() != "" || len(resolved.GetConsentTools()) > 0,
		})
	}
	slices.SortFunc(roster, func(a, b repository.TeamRosterEntry) int { return strings.Compare(a.ProfileID, b.ProfileID) })
	return roster, nil
}

// LocalOnlyRoster returns active specialists that neither target a remote
// ExternalAgent nor declare any egressing tool. Used when an ExternalAgent
// conversation explicitly opts into local-only specialist delegation.
func (s *Server) LocalOnlyRoster(ctx context.Context) ([]repository.TeamRosterEntry, error) {
	roster, err := s.Roster(ctx)
	if err != nil {
		return nil, err
	}
	var local []repository.TeamRosterEntry
	for _, entry := range roster {
		if !entry.HasEgress {
			local = append(local, entry)
		}
	}
	return local, nil
}

// LocalContinuation resolves a strictly local continuation route for an
// ExternalAgent-routed conversation that opted into local-only delegation, so
// specialist results are synthesized on-machine and never sent off-machine
// without explicit user acknowledgment. Returns an empty Model when no
// team-protocol worker serves a local model.
func (s *Server) LocalContinuation(ctx context.Context) (repository.TeamContinuation, error) {
	resolver, err := s.newResolver(ctx)
	if err != nil {
		return repository.TeamContinuation{}, err
	}
	if resolver.defaultModel == "" {
		return repository.TeamContinuation{}, nil
	}
	cont, err := s.Continuation(ctx, childRoute(resolver.defaultModel))
	if err != nil {
		return repository.TeamContinuation{}, err
	}
	cont.ModelProvider = childProvider
	cont.Model = resolver.defaultModel
	return cont, nil
}

// peerRosterExcluding returns active specialists other than excluded profile
// IDs (self and ancestors in the brokered request chain). When localOnly is
// true (inside an ExternalAgent-routed conversation tree), egressing peers are
// excluded as well so every transitive specialist stays on-machine.
func (s *Server) peerRosterExcluding(ctx context.Context, excluded []string, localOnly bool) ([]repository.TeamRosterEntry, error) {
	roster, err := s.Roster(ctx)
	if err != nil {
		return nil, err
	}
	var peers []repository.TeamRosterEntry
	for _, entry := range roster {
		if slices.Contains(excluded, entry.ProfileID) {
			continue
		}
		if localOnly && entry.HasEgress {
			continue
		}
		peers = append(peers, entry)
	}
	return peers, nil
}

// Continuation is what the continuation of a Turing run on route may use if
// the run delegates: the tools every team-protocol worker on that route
// serves, less the team itself, tools that leave the machine, and tools a
// policy or a disabled server turned off. Turing's own memory tools stay;
// which of them it may call is the user's choice, not a profile's. It is
// frozen onto the run beside its roster, so the join reads only the database.
func (s *Server) Continuation(ctx context.Context, route repository.RoutingRequirements) (repository.TeamContinuation, error) {
	continuation := repository.TeamContinuation{
		Tools:          []string{},
		ResultMaxBytes: s.DelegationResultMaxBytes(),
		LocalEngineID:  route.LocalEngineID,
	}
	if s.routes == nil {
		return continuation, nil
	}
	onRoute := map[string]bool{}
	for _, name := range s.routes.EgressToolNames(route) {
		onRoute[name] = true
	}
	if len(onRoute) == 0 {
		return continuation, nil
	}
	catalog, err := s.repo.ListToolCatalog(ctx)
	if err != nil {
		return repository.TeamContinuation{}, err
	}
	for _, entry := range catalog {
		qualified := entry.ServerName + "/" + entry.ToolName
		if onRoute[qualified] && exclusionReason(entry, teamfiles.MemoryPropose, true) == "" {
			continuation.Tools = append(continuation.Tools, qualified)
		}
	}
	slices.Sort(continuation.Tools)
	return continuation, nil
}
