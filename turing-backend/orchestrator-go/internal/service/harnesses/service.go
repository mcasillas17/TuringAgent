// Package harnesses serves the public AgentHarnessService — user-managed
// external coding/agent harnesses backed by host-configured worker profiles —
// and per-session harness routing.
package harnesses

import (
	"context"
	"errors"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/harnessproto"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ProfileAvailabilitySource reports host-configured harness profiles currently
// advertised by live connected workers.
type ProfileAvailabilitySource interface {
	AdvertisedHarnessProfiles() []repository.AdvertisedHarnessProfile
	HarnessProfileAvailable(profileID, vendor, transport, governanceMode string) bool
}

type Server struct {
	turingv1.UnimplementedAgentHarnessServiceServer
	repo     *repository.Repository
	profiles ProfileAvailabilitySource
	enabled  bool
}

func New(repo *repository.Repository, profiles ProfileAvailabilitySource, enabled bool) *Server {
	return &Server{
		repo:     repo,
		profiles: profiles,
		enabled:  enabled,
	}
}

func (s *Server) CreateAgentHarness(ctx context.Context, req *turingv1.CreateAgentHarnessRequest) (*turingv1.AgentHarness, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	vendor, err := VendorToString(req.GetVendor())
	if err != nil {
		return nil, err
	}
	transport, err := TransportToString(req.GetTransport())
	if err != nil {
		return nil, err
	}
	governance, err := GovernanceModeToString(req.GetGovernanceMode())
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateAgentHarness(ctx, repository.AgentHarnessInput{
		DisplayName:            req.GetDisplayName(),
		Vendor:                 vendor,
		Transport:              transport,
		ProfileID:              req.GetProfileId(),
		ModelOverride:          req.GetModelOverride(),
		GovernanceMode:         governance,
		TuringMCPBridgeEnabled: req.GetTuringMcpBridgeEnabled(),
		EphemeralSessionMode:   req.GetEphemeralSessionMode(),
		Enabled:                req.GetEnabled(),
	})
	if err != nil {
		return nil, harnessError(err, "create agent harness failed")
	}
	return s.toProto(created), nil
}

func (s *Server) UpdateAgentHarness(ctx context.Context, req *turingv1.UpdateAgentHarnessRequest) (*turingv1.AgentHarness, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if req.GetHarnessId() == "" {
		return nil, status.Error(codes.InvalidArgument, "harness_id is required")
	}
	vendor, err := VendorToString(req.GetVendor())
	if err != nil {
		return nil, err
	}
	transport, err := TransportToString(req.GetTransport())
	if err != nil {
		return nil, err
	}
	governance, err := GovernanceModeToString(req.GetGovernanceMode())
	if err != nil {
		return nil, err
	}
	updated, err := s.repo.UpdateAgentHarness(ctx, req.GetHarnessId(), repository.AgentHarnessInput{
		DisplayName:            req.GetDisplayName(),
		Vendor:                 vendor,
		Transport:              transport,
		ProfileID:              req.GetProfileId(),
		ModelOverride:          req.GetModelOverride(),
		GovernanceMode:         governance,
		TuringMCPBridgeEnabled: req.GetTuringMcpBridgeEnabled(),
		EphemeralSessionMode:   req.GetEphemeralSessionMode(),
		Enabled:                req.GetEnabled(),
	})
	if err != nil {
		return nil, harnessError(err, "update agent harness failed")
	}
	return s.toProto(updated), nil
}

func (s *Server) DeleteAgentHarness(ctx context.Context, req *turingv1.DeleteAgentHarnessRequest) (*turingv1.DeleteAgentHarnessResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if req.GetHarnessId() == "" {
		return nil, status.Error(codes.InvalidArgument, "harness_id is required")
	}
	if err := s.repo.DeleteAgentHarness(ctx, req.GetHarnessId()); err != nil {
		return nil, harnessError(err, "delete agent harness failed")
	}
	return &turingv1.DeleteAgentHarnessResponse{}, nil
}

func (s *Server) ListAgentHarnesses(ctx context.Context, _ *turingv1.ListAgentHarnessesRequest) (*turingv1.ListAgentHarnessesResponse, error) {
	items, err := s.repo.ListAgentHarnesses(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list agent harnesses failed")
	}
	var snapshot []repository.AdvertisedHarnessProfile
	if s.enabled && s.profiles != nil {
		snapshot = s.profiles.AdvertisedHarnessProfiles()
	}
	out := make([]*turingv1.AgentHarness, len(items))
	for i, item := range items {
		out[i] = s.toProtoWithSnapshot(item, snapshot)
	}
	return &turingv1.ListAgentHarnessesResponse{
		Harnesses:      out,
		FeatureEnabled: s.enabled,
	}, nil
}

func (s *Server) ListAvailableHarnessProfiles(_ context.Context, _ *turingv1.ListAvailableHarnessProfilesRequest) (*turingv1.ListAvailableHarnessProfilesResponse, error) {
	resp := &turingv1.ListAvailableHarnessProfilesResponse{
		FeatureEnabled: s.enabled,
	}
	if s.profiles == nil {
		return resp, nil
	}
	advertised := s.profiles.AdvertisedHarnessProfiles()
	resp.Profiles = make([]*turingv1.AdvertisedHarnessProfile, len(advertised))
	for i, prof := range advertised {
		resp.Profiles[i] = &turingv1.AdvertisedHarnessProfile{
			ProfileId:             prof.ProfileID,
			Vendor:                harnessproto.VendorFromString(prof.Vendor),
			Transport:             harnessproto.TransportFromString(prof.Transport),
			DisplayName:           prof.DisplayName,
			DefaultModel:          prof.DefaultModel,
			SupportsTuringMcpOnly: prof.SupportsTuringMCPOnly,
			EndpointHost:          prof.EndpointHost,
		}
	}
	return resp, nil
}

func (s *Server) GetSessionAgentHarness(ctx context.Context, req *turingv1.GetSessionAgentHarnessRequest) (*turingv1.SessionAgentHarnessResponse, error) {
	if req == nil || req.GetSessionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	h, routed, err := s.repo.GetSessionAgentHarness(ctx, req.GetSessionId())
	if err != nil {
		return nil, harnessError(err, "read conversation harness failed")
	}
	if !routed {
		return &turingv1.SessionAgentHarnessResponse{}, nil
	}
	return &turingv1.SessionAgentHarnessResponse{Harness: s.toProto(h)}, nil
}

func (s *Server) SetSessionAgentHarness(ctx context.Context, req *turingv1.SetSessionAgentHarnessRequest) (*turingv1.SessionAgentHarnessResponse, error) {
	if req == nil || req.GetSessionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	if req.GetHarnessId() == "" {
		return nil, status.Error(codes.InvalidArgument, "harness_id is required")
	}
	if !s.enabled {
		return nil, status.Error(codes.FailedPrecondition, "agent harnesses are disabled; set TURING_AGENT_HARNESS_ENABLED=true to enable")
	}
	h, err := s.repo.SetSessionAgentHarness(ctx, req.GetSessionId(), req.GetHarnessId())
	if err != nil {
		return nil, harnessError(err, "route conversation to agent harness failed")
	}
	return &turingv1.SessionAgentHarnessResponse{Harness: s.toProto(h)}, nil
}

func (s *Server) ClearSessionAgentHarness(ctx context.Context, req *turingv1.ClearSessionAgentHarnessRequest) (*turingv1.SessionAgentHarnessResponse, error) {
	if req == nil || req.GetSessionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}
	if err := s.repo.ClearSessionAgentHarness(ctx, req.GetSessionId()); err != nil {
		return nil, harnessError(err, "clear conversation harness failed")
	}
	return &turingv1.SessionAgentHarnessResponse{}, nil
}

func (s *Server) toProto(h repository.AgentHarness) *turingv1.AgentHarness {
	available := false
	if s.enabled && s.profiles != nil {
		available = s.profiles.HarnessProfileAvailable(h.ProfileID, h.Vendor, h.Transport, h.GovernanceMode)
	}
	return harnessRecordToProto(h, available)
}

func (s *Server) toProtoWithSnapshot(h repository.AgentHarness, snapshot []repository.AdvertisedHarnessProfile) *turingv1.AgentHarness {
	available := false
	if s.enabled {
		for _, prof := range snapshot {
			if prof.ProfileID == h.ProfileID && prof.Vendor == h.Vendor && prof.Transport == h.Transport {
				if h.GovernanceMode != backendegress.HarnessGovernanceTuringMCPOnly || prof.SupportsTuringMCPOnly {
					available = true
					break
				}
			}
		}
	}
	return harnessRecordToProto(h, available)
}

func harnessRecordToProto(h repository.AgentHarness, available bool) *turingv1.AgentHarness {
	createdAt, _ := time.Parse(time.RFC3339Nano, h.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339Nano, h.UpdatedAt)
	return &turingv1.AgentHarness{
		HarnessId:              h.HarnessID,
		DisplayName:            h.DisplayName,
		Vendor:                 harnessproto.VendorFromString(h.Vendor),
		Transport:              harnessproto.TransportFromString(h.Transport),
		ProfileId:              h.ProfileID,
		ModelOverride:          h.ModelOverride,
		GovernanceMode:         harnessproto.GovernanceModeFromString(h.GovernanceMode),
		TuringMcpBridgeEnabled: h.TuringMCPBridgeEnabled,
		EphemeralSessionMode:   h.EphemeralSessionMode,
		Enabled:                h.Enabled,
		ProfileAvailable:       available,
		CreatedAt:              timestamppb.New(createdAt.UTC()),
		UpdatedAt:              timestamppb.New(updatedAt.UTC()),
	}
}

func harnessError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrAgentHarnessNotFound):
		return status.Error(codes.NotFound, repository.ErrAgentHarnessNotFound.Error())
	case errors.Is(err, repository.ErrSessionNotFound):
		return status.Error(codes.NotFound, "conversation not found")
	case errors.Is(err, repository.ErrSessionDeleting):
		return status.Error(codes.FailedPrecondition, "session deletion is in progress")
	case errors.Is(err, repository.ErrDelegationSessionReadOnly):
		return status.Error(codes.FailedPrecondition, repository.ErrDelegationSessionReadOnly.Error())
	case errors.Is(err, repository.ErrAgentHarnessDisabled):
		return status.Error(codes.FailedPrecondition, repository.ErrAgentHarnessDisabled.Error())
	case errors.Is(err, repository.ErrAgentHarnessNameTaken):
		return status.Error(codes.AlreadyExists, repository.ErrAgentHarnessNameTaken.Error())
	case errors.Is(err, repository.ErrAgentHarnessNameEmpty),
		errors.Is(err, repository.ErrAgentHarnessNameTooLong),
		errors.Is(err, repository.ErrAgentHarnessNameInvalid),
		errors.Is(err, repository.ErrAgentHarnessVendorInvalid),
		errors.Is(err, repository.ErrAgentHarnessTransportInvalid),
		errors.Is(err, repository.ErrAgentHarnessVendorTransportInvalid),
		errors.Is(err, repository.ErrAgentHarnessProfileIDInvalid),
		errors.Is(err, repository.ErrAgentHarnessModelOverrideInvalid),
		errors.Is(err, repository.ErrAgentHarnessGovernanceModeInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func VendorToString(vendor turingv1.AgentHarnessVendor) (string, error) {
	v, err := harnessproto.VendorToString(vendor)
	if err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}
	return v, nil
}

func TransportToString(transport turingv1.AgentHarnessTransport) (string, error) {
	tr, err := harnessproto.TransportToString(transport)
	if err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}
	return tr, nil
}

func GovernanceModeToString(mode turingv1.AgentHarnessGovernanceMode) (string, error) {
	g, err := harnessproto.GovernanceModeToString(mode)
	if err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}
	return g, nil
}
