package memory

import (
	"context"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetSessionMemorySettings(ctx context.Context, req *turingv1.GetSessionMemorySettingsRequest) (*turingv1.SessionMemorySettings, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	settings, err := s.repo.GetSessionMemorySettings(ctx, req.GetSessionId())
	if err != nil {
		return nil, memoryError(err, "read session memory settings failed")
	}
	return sessionMemorySettingsProto(settings), nil
}

func (s *Server) SetSessionMemorySettings(ctx context.Context, req *turingv1.SetSessionMemorySettingsRequest) (*turingv1.SessionMemorySettings, error) {
	if req == nil || strings.TrimSpace(req.GetSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	control := memoryControlFromProto(req.GetControl())
	saved, err := s.repo.SetSessionMemorySettings(ctx, req.GetSessionId(), control)
	if err != nil {
		return nil, memoryError(err, "write session memory settings failed")
	}
	return sessionMemorySettingsProto(saved), nil
}

func (s *Server) SetMemoryNoteSensitivity(ctx context.Context, req *turingv1.SetMemoryNoteSensitivityRequest) (*turingv1.MemoryNote, error) {
	if req == nil || strings.TrimSpace(req.GetNoteId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "note_id is required")
	}
	sensitivity, err := sensitivityName(req.GetSensitivity())
	if err != nil {
		return nil, err
	}
	updated, err := s.repo.SetMemoryNoteSensitivity(ctx, req.GetNoteId(), sensitivity)
	if err != nil {
		return nil, memoryError(err, "update memory note sensitivity failed")
	}
	title := ""
	if parsed, parseErr := memoryfiles.ParseNote(updated.Path, updated.Content); parseErr == nil {
		title = parsed.Title
	}
	return &turingv1.MemoryNote{
		NoteId:            updated.NoteID,
		Path:              updated.Path,
		Title:             title,
		Content:           updated.Content,
		ContentHash:       updated.ContentHash,
		Status:            noteStatusProto(updated.Status),
		Tier:              turingv1.MemoryTier_MEMORY_TIER_BELIEF,
		Sensitivity:       sensitivityProto(updated.Sensitivity),
		CreatedAt:         timestampProto(updated.CreatedAt),
		UpdatedAt:         timestampProto(updated.UpdatedAt),
		UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		Provenance:        s.noteProvenanceProto(ctx, updated.NoteID, updated.Status == repository.MemoryNoteStatusWithdrawn),
	}, nil
}

func (s *Server) SetMemoryTierSensitivity(ctx context.Context, req *turingv1.SetMemoryTierSensitivityRequest) (*turingv1.MemorySettings, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	var tierName string
	switch req.GetTier() {
	case turingv1.MemoryTier_MEMORY_TIER_PERSONA:
		tierName = repository.MemoryTierPersona
	case turingv1.MemoryTier_MEMORY_TIER_PROFILE:
		tierName = repository.MemoryTierProfile
	default:
		return nil, status.Error(codes.InvalidArgument, "tier sensitivity applies to persona or profile")
	}
	sensitivity, err := sensitivityName(req.GetSensitivity())
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.SetMemoryTierSensitivity(ctx, tierName, sensitivity); err != nil {
		return nil, memoryError(err, "update memory tier sensitivity failed")
	}
	return s.settings(ctx)
}

func (s *Server) ListMemorySensitivityOverrides(ctx context.Context, req *turingv1.ListMemorySensitivityOverridesRequest) (*turingv1.ListMemorySensitivityOverridesResponse, error) {
	filter := repository.MemorySensitivityOverrideFilter{}
	if req != nil {
		if req.GetTargetKind() != turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED {
			kind, err := sensitivityTargetKindName(req.GetTargetKind())
			if err != nil {
				return nil, err
			}
			filter.TargetKind = kind
		}
		filter.TargetID = strings.TrimSpace(req.GetTargetId())
		if req.GetDestinationKind() != turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED {
			destKind, err := sensitivityDestinationKindName(req.GetDestinationKind())
			if err != nil {
				return nil, err
			}
			filter.DestinationKind = destKind
		}
		filter.Destination = strings.TrimSpace(req.GetDestination())
	}
	rows, err := s.repo.ListMemorySensitivityOverrides(ctx, filter)
	if err != nil {
		return nil, memoryError(err, "list memory sensitivity overrides failed")
	}
	out := make([]*turingv1.MemorySensitivityOverride, 0, len(rows))
	for _, row := range rows {
		out = append(out, sensitivityOverrideProto(row))
	}
	return &turingv1.ListMemorySensitivityOverridesResponse{Overrides: out}, nil
}

func (s *Server) SetMemorySensitivityOverride(ctx context.Context, req *turingv1.SetMemorySensitivityOverrideRequest) (*turingv1.MemorySensitivityOverride, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	targetKind, err := sensitivityTargetKindName(req.GetTargetKind())
	if err != nil {
		return nil, err
	}
	destKind, err := sensitivityDestinationKindName(req.GetDestinationKind())
	if err != nil {
		return nil, err
	}
	saved, err := s.repo.SetMemorySensitivityOverride(ctx,
		targetKind, req.GetTargetId(), destKind, req.GetDestination(), req.GetAllowed(),
	)
	if err != nil {
		return nil, memoryError(err, "save memory sensitivity override failed")
	}
	return sensitivityOverrideProto(saved), nil
}

func (s *Server) DeleteMemorySensitivityOverride(ctx context.Context, req *turingv1.DeleteMemorySensitivityOverrideRequest) (*turingv1.DeleteMemorySensitivityOverrideResponse, error) {
	if req == nil || strings.TrimSpace(req.GetOverrideId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "override_id is required")
	}
	deleted, err := s.repo.DeleteMemorySensitivityOverride(ctx, req.GetOverrideId())
	if err != nil {
		return nil, memoryError(err, "delete memory sensitivity override failed")
	}
	return &turingv1.DeleteMemorySensitivityOverrideResponse{Deleted: deleted}, nil
}

func sensitivityProto(value string) turingv1.MemorySensitivity {
	switch value {
	case backendegress.SensitivityLocalOnly:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	case backendegress.SensitivityRemoteOK:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK
	case backendegress.SensitivityAgentShareable:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_AGENT_SHAREABLE
	default:
		return turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY
	}
}

func sensitivityName(value turingv1.MemorySensitivity) (string, error) {
	switch value {
	case turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY:
		return backendegress.SensitivityLocalOnly, nil
	case turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK:
		return backendegress.SensitivityRemoteOK, nil
	case turingv1.MemorySensitivity_MEMORY_SENSITIVITY_AGENT_SHAREABLE:
		return backendegress.SensitivityAgentShareable, nil
	default:
		return "", status.Error(codes.InvalidArgument, "sensitivity must be local_only, remote_ok, or agent_shareable")
	}
}

func sensitivityTargetKindName(kind turingv1.MemorySensitivityTargetKind) (string, error) {
	switch kind {
	case turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE:
		return repository.MemorySensitivityTargetNote, nil
	case turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PERSONA:
		return repository.MemorySensitivityTargetPersona, nil
	case turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PROFILE:
		return repository.MemorySensitivityTargetProfile, nil
	default:
		return "", status.Error(codes.InvalidArgument, "target_kind must be note, persona, or profile")
	}
}

func sensitivityTargetKindProto(kind string) turingv1.MemorySensitivityTargetKind {
	switch kind {
	case repository.MemorySensitivityTargetNote:
		return turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE
	case repository.MemorySensitivityTargetPersona:
		return turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PERSONA
	case repository.MemorySensitivityTargetProfile:
		return turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PROFILE
	default:
		return turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED
	}
}

func sensitivityDestinationKindName(kind turingv1.MemorySensitivityDestinationKind) (string, error) {
	switch kind {
	case turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL:
		return backendegress.DestinationRemoteModel, nil
	case turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL:
		return backendegress.DestinationChannel, nil
	case turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT:
		return backendegress.DestinationMCPExport, nil
	case turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_A2A:
		return backendegress.DestinationA2A, nil
	default:
		return "", status.Error(codes.InvalidArgument, "destination_kind must be remote_model, channel, mcp_export, or a2a")
	}
}

func sensitivityDestinationKindProto(kind string) turingv1.MemorySensitivityDestinationKind {
	switch kind {
	case backendegress.DestinationRemoteModel:
		return turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL
	case backendegress.DestinationChannel:
		return turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL
	case backendegress.DestinationMCPExport:
		return turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT
	case backendegress.DestinationA2A:
		return turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_A2A
	default:
		return turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED
	}
}

func sensitivityOverrideProto(row repository.MemorySensitivityOverride) *turingv1.MemorySensitivityOverride {
	return &turingv1.MemorySensitivityOverride{
		OverrideId:      row.OverrideID,
		TargetKind:      sensitivityTargetKindProto(row.TargetKind),
		TargetId:        row.TargetID,
		DestinationKind: sensitivityDestinationKindProto(row.DestinationKind),
		Destination:     row.Destination,
		Allowed:         row.Allowed,
		CreatedAt:       timestampProto(row.CreatedAt),
		UpdatedAt:       timestampProto(row.UpdatedAt),
	}
}

func memoryControlFromProto(ctrl *turingv1.MemoryControl) repository.MemoryControl {
	if ctrl == nil {
		return repository.MemoryControl{}
	}
	return repository.MemoryControl{
		Enabled:                   cloneBoolPtr(ctrl.Enabled),
		PersonaEnabled:            cloneBoolPtr(ctrl.PersonaEnabled),
		ProfileEnabled:            cloneBoolPtr(ctrl.ProfileEnabled),
		BeliefEnabled:             cloneBoolPtr(ctrl.BeliefEnabled),
		RecallEnabled:             cloneBoolPtr(ctrl.RecallEnabled),
		ExternalRecallEnabled:     cloneBoolPtr(ctrl.ExternalRecallEnabled),
		ExternalDelegationEnabled: cloneBoolPtr(ctrl.ExternalDelegationEnabled),
	}
}

func memoryControlToProto(ctrl repository.MemoryControl) *turingv1.MemoryControl {
	if ctrl.IsEmpty() {
		return nil
	}
	return &turingv1.MemoryControl{
		Enabled:                   cloneBoolPtr(ctrl.Enabled),
		PersonaEnabled:            cloneBoolPtr(ctrl.PersonaEnabled),
		ProfileEnabled:            cloneBoolPtr(ctrl.ProfileEnabled),
		BeliefEnabled:             cloneBoolPtr(ctrl.BeliefEnabled),
		RecallEnabled:             cloneBoolPtr(ctrl.RecallEnabled),
		ExternalRecallEnabled:     cloneBoolPtr(ctrl.ExternalRecallEnabled),
		ExternalDelegationEnabled: cloneBoolPtr(ctrl.ExternalDelegationEnabled),
	}
}

func sessionMemorySettingsProto(settings repository.SessionMemorySettings) *turingv1.SessionMemorySettings {
	return &turingv1.SessionMemorySettings{
		SessionId: settings.SessionID,
		Control:   memoryControlToProto(settings.Control),
		UpdatedAt: timestampProto(settings.UpdatedAt),
	}
}

func cloneBoolPtr(value *bool) *bool {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
