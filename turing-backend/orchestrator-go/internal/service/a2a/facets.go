package a2a

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PublicServer is the user-facing A2A peer management facet. It never lists or
// dispatches runtime tool calls.
type PublicServer struct {
	turingv1.UnimplementedA2AServiceServer
	service *Server
}

// InternalServer is the runtime-only A2A tool discovery and dispatch facet.
// Holding the runtime token never allows registering, enabling, rotating, or
// deleting peers.
type InternalServer struct {
	turingv1.UnimplementedA2AServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) RegisterA2APeer(ctx context.Context, req *turingv1.RegisterA2APeerRequest) (*turingv1.A2APeer, error) {
	return s.service.RegisterA2APeer(ctx, req)
}
func (s *PublicServer) ListA2APeers(ctx context.Context, req *turingv1.ListA2APeersRequest) (*turingv1.ListA2APeersResponse, error) {
	return s.service.ListA2APeers(ctx, req)
}
func (s *PublicServer) GetA2APeer(ctx context.Context, req *turingv1.GetA2APeerRequest) (*turingv1.A2APeer, error) {
	return s.service.GetA2APeer(ctx, req)
}
func (s *PublicServer) SetA2APeerEnabled(ctx context.Context, req *turingv1.SetA2APeerEnabledRequest) (*turingv1.A2APeer, error) {
	return s.service.SetA2APeerEnabled(ctx, req)
}
func (s *PublicServer) RefreshA2APeerCard(ctx context.Context, req *turingv1.RefreshA2APeerCardRequest) (*turingv1.A2APeer, error) {
	return s.service.RefreshA2APeerCard(ctx, req)
}
func (s *PublicServer) RotateA2APeerCredential(ctx context.Context, req *turingv1.RotateA2APeerCredentialRequest) (*turingv1.A2APeer, error) {
	return s.service.RotateA2APeerCredential(ctx, req)
}
func (s *PublicServer) DeleteA2APeer(ctx context.Context, req *turingv1.DeleteA2APeerRequest) (*turingv1.DeleteA2APeerResponse, error) {
	return s.service.DeleteA2APeer(ctx, req)
}
func (*PublicServer) ListA2ATools(context.Context, *turingv1.ListA2AToolsRequest) (*turingv1.ListA2AToolsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "A2A tool discovery is internal")
}
func (*PublicServer) CallA2ATool(context.Context, *turingv1.CallA2AToolRequest) (*turingv1.CallA2AToolResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "A2A tool dispatch is internal")
}

func a2aManagementDenied() error {
	return status.Error(codes.PermissionDenied, "A2A peer management is public")
}

func (*InternalServer) RegisterA2APeer(context.Context, *turingv1.RegisterA2APeerRequest) (*turingv1.A2APeer, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) ListA2APeers(context.Context, *turingv1.ListA2APeersRequest) (*turingv1.ListA2APeersResponse, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) GetA2APeer(context.Context, *turingv1.GetA2APeerRequest) (*turingv1.A2APeer, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) SetA2APeerEnabled(context.Context, *turingv1.SetA2APeerEnabledRequest) (*turingv1.A2APeer, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) RefreshA2APeerCard(context.Context, *turingv1.RefreshA2APeerCardRequest) (*turingv1.A2APeer, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) RotateA2APeerCredential(context.Context, *turingv1.RotateA2APeerCredentialRequest) (*turingv1.A2APeer, error) {
	return nil, a2aManagementDenied()
}
func (*InternalServer) DeleteA2APeer(context.Context, *turingv1.DeleteA2APeerRequest) (*turingv1.DeleteA2APeerResponse, error) {
	return nil, a2aManagementDenied()
}
func (s *InternalServer) ListA2ATools(ctx context.Context, req *turingv1.ListA2AToolsRequest) (*turingv1.ListA2AToolsResponse, error) {
	return s.service.ListA2ATools(ctx, req)
}
func (s *InternalServer) CallA2ATool(ctx context.Context, req *turingv1.CallA2AToolRequest) (*turingv1.CallA2AToolResponse, error) {
	return s.service.CallA2ATool(ctx, req)
}
