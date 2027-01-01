package team

import (
	"context"
	"errors"
	"slices"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

var (
	ErrExternalMCPTeamDisabled       = errors.New("specialist delegation is disabled")
	ErrExternalMCPSpecialistNotFound = errors.New("specialist profile not found")
	ErrExternalMCPSpecialistInactive = errors.New("specialist profile is not active")
	ErrExternalMCPSpecialistRemote   = errors.New("remote-model specialist profiles are not permitted via inbound MCP")
	ErrExternalMCPSpecialistEgress   = errors.New("egressing specialist profiles are not permitted via inbound MCP")
)

// ExternalMCPLocalSpecialist is the resolved, bounded local specialist
// specification handed to inbound MCP's turing.tasks.delegate tool.
type ExternalMCPLocalSpecialist struct {
	Profile       repository.AgentProfileSnapshot
	Model         string
	MemoryAccess  string
	ResolvedTools []string
	SkillPatterns []string
	Requires      []string
}

// ResolveLocalSpecialistForExternalMCP resolves profileID through the team
// service's authoritative file + database + worker resolver and admits only an
// active, enabled, granted, strictly local, non-egressing specialist profile.
func (s *Server) ResolveLocalSpecialistForExternalMCP(ctx context.Context, profileID string) (ExternalMCPLocalSpecialist, error) {
	if !s.Enabled() {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPTeamDisabled
	}
	profile, resolved, found, err := s.resolveProfile(ctx, profileID)
	if err != nil {
		return ExternalMCPLocalSpecialist{}, err
	}
	if !found {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPSpecialistNotFound
	}
	// Check parse/enablement/grant before checking remote/egress attributes so
	// disabled, broken, or ungranted profiles never leak configuration details.
	if profile.ParseError != "" || !profile.Enabled || profile.GrantedRevision != profile.Revision {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPSpecialistInactive
	}
	if profile.ExternalAgent != "" {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPSpecialistRemote
	}
	if len(resolved.GetConsentTools()) > 0 {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPSpecialistEgress
	}
	if resolved.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE || resolved.GetResolvedModel() == "" {
		return ExternalMCPLocalSpecialist{}, ErrExternalMCPSpecialistInactive
	}
	return ExternalMCPLocalSpecialist{
		Profile: repository.AgentProfileSnapshot{
			ProfileID:         profile.ID,
			Revision:          resolved.GetRevision(),
			DisplayName:       profile.Name,
			Emoji:             profile.Emoji,
			Instructions:      profile.Instructions,
			MaxToolCalls:      profile.MaxToolCalls,
			MaxToolIterations: profile.MaxToolIterations,
		},
		Model:         resolved.GetResolvedModel(),
		MemoryAccess:  profile.Memory,
		ResolvedTools: slices.Clone(resolved.GetResolvedTools()),
		SkillPatterns: slices.Clone(profile.Skills),
		Requires:      slices.Clone(profile.Requires),
	}, nil
}
