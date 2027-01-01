package xtools

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PublicServer exposes only owner candidate management RPCs on the public gRPC
// listener. Internal runtime tool discovery and dispatch are refused.
type PublicServer struct {
	turingv1.UnimplementedXToolServiceServer
	service *Server
}

// InternalServer exposes only runtime tool discovery and caller-enforced
// dispatch on the internal gRPC listener. Owner management RPCs are refused.
type InternalServer struct {
	turingv1.UnimplementedXToolServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) CreateToolCandidate(ctx context.Context, req *turingv1.CreateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return s.service.CreateToolCandidate(ctx, req)
}

func (s *PublicServer) UpdateToolCandidate(ctx context.Context, req *turingv1.UpdateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return s.service.UpdateToolCandidate(ctx, req)
}

func (s *PublicServer) ListToolCandidates(ctx context.Context, req *turingv1.ListToolCandidatesRequest) (*turingv1.ListToolCandidatesResponse, error) {
	return s.service.ListToolCandidates(ctx, req)
}

func (s *PublicServer) GetToolCandidate(ctx context.Context, req *turingv1.GetToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return s.service.GetToolCandidate(ctx, req)
}

func (s *PublicServer) ApproveToolCandidate(ctx context.Context, req *turingv1.ApproveToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return s.service.ApproveToolCandidate(ctx, req)
}

func (s *PublicServer) RejectToolCandidate(ctx context.Context, req *turingv1.RejectToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return s.service.RejectToolCandidate(ctx, req)
}

func (s *PublicServer) SetToolCandidateEnabled(ctx context.Context, req *turingv1.SetToolCandidateEnabledRequest) (*turingv1.ToolCandidate, error) {
	return s.service.SetToolCandidateEnabled(ctx, req)
}

func (s *PublicServer) DeleteToolCandidate(ctx context.Context, req *turingv1.DeleteToolCandidateRequest) (*turingv1.DeleteToolCandidateResponse, error) {
	return s.service.DeleteToolCandidate(ctx, req)
}

func (s *PublicServer) TestXToolCandidate(ctx context.Context, req *turingv1.TestXToolCandidateRequest) (*turingv1.TestXToolCandidateResponse, error) {
	return s.service.TestXToolCandidate(ctx, req)
}

func (s *PublicServer) ListXToolRevisions(ctx context.Context, req *turingv1.ListXToolRevisionsRequest) (*turingv1.ListXToolRevisionsResponse, error) {
	return s.service.ListXToolRevisions(ctx, req)
}

func (s *PublicServer) RollbackXToolCandidate(ctx context.Context, req *turingv1.RollbackXToolCandidateRequest) (*turingv1.RollbackXToolCandidateResponse, error) {
	return s.service.RollbackXToolCandidate(ctx, req)
}

func (*PublicServer) ListXTools(context.Context, *turingv1.ListXToolsRequest) (*turingv1.ListXToolsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool runtime method is internal")
}

func (*PublicServer) CallXTool(context.Context, *turingv1.CallXToolRequest) (*turingv1.CallXToolResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool runtime method is internal")
}

func (*InternalServer) CreateToolCandidate(context.Context, *turingv1.CreateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) UpdateToolCandidate(context.Context, *turingv1.UpdateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) ListToolCandidates(context.Context, *turingv1.ListToolCandidatesRequest) (*turingv1.ListToolCandidatesResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) GetToolCandidate(context.Context, *turingv1.GetToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) ApproveToolCandidate(context.Context, *turingv1.ApproveToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) RejectToolCandidate(context.Context, *turingv1.RejectToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) SetToolCandidateEnabled(context.Context, *turingv1.SetToolCandidateEnabledRequest) (*turingv1.ToolCandidate, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) DeleteToolCandidate(context.Context, *turingv1.DeleteToolCandidateRequest) (*turingv1.DeleteToolCandidateResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) TestXToolCandidate(context.Context, *turingv1.TestXToolCandidateRequest) (*turingv1.TestXToolCandidateResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) ListXToolRevisions(context.Context, *turingv1.ListXToolRevisionsRequest) (*turingv1.ListXToolRevisionsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (*InternalServer) RollbackXToolCandidate(context.Context, *turingv1.RollbackXToolCandidateRequest) (*turingv1.RollbackXToolCandidateResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "xtool candidate management is public")
}

func (s *InternalServer) ListXTools(ctx context.Context, req *turingv1.ListXToolsRequest) (*turingv1.ListXToolsResponse, error) {
	return s.service.ListXTools(ctx, req)
}

func (s *InternalServer) CallXTool(ctx context.Context, req *turingv1.CallXToolRequest) (*turingv1.CallXToolResponse, error) {
	return s.service.CallXTool(ctx, req)
}
