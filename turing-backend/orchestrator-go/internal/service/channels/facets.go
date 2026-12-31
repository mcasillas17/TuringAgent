package channels

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PublicServer exposes owner management RPCs on the public gRPC listener and
// refuses every internal channel-gateway RPC.
type PublicServer struct {
	turingv1.UnimplementedChannelServiceServer
	service *Server
}

// InternalServer exposes only the three narrow channel-gateway RPCs on the
// internal gRPC listener and refuses all owner management RPCs.
type InternalServer struct {
	turingv1.UnimplementedChannelServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) ListChannelBindings(ctx context.Context, req *turingv1.ListChannelBindingsRequest) (*turingv1.ListChannelBindingsResponse, error) {
	return s.service.ListChannelBindings(ctx, req)
}
func (s *PublicServer) GetChannelBinding(ctx context.Context, req *turingv1.GetChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return s.service.GetChannelBinding(ctx, req)
}
func (s *PublicServer) CreateChannelBinding(ctx context.Context, req *turingv1.CreateChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return s.service.CreateChannelBinding(ctx, req)
}
func (s *PublicServer) RotateChannelBindingTokens(ctx context.Context, req *turingv1.RotateChannelBindingTokensRequest) (*turingv1.ChannelBinding, error) {
	return s.service.RotateChannelBindingTokens(ctx, req)
}
func (s *PublicServer) RevokeChannelBinding(ctx context.Context, req *turingv1.RevokeChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return s.service.RevokeChannelBinding(ctx, req)
}
func (s *PublicServer) DeleteChannelBinding(ctx context.Context, req *turingv1.DeleteChannelBindingRequest) (*turingv1.DeleteChannelBindingResponse, error) {
	return s.service.DeleteChannelBinding(ctx, req)
}
func (s *PublicServer) ListChannelDeliveries(ctx context.Context, req *turingv1.ListChannelDeliveriesRequest) (*turingv1.ListChannelDeliveriesResponse, error) {
	return s.service.ListChannelDeliveries(ctx, req)
}
func (*PublicServer) IngestChannelEvent(context.Context, *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "channel event ingestion is internal")
}
func (*PublicServer) PollOutboundDeliveries(context.Context, *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "channel delivery polling is internal")
}
func (*PublicServer) ReportDeliveryOutcome(context.Context, *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "channel delivery outcome reporting is internal")
}

func channelManagementDenied() error {
	return status.Error(codes.PermissionDenied, "channel binding management is public")
}

func (*InternalServer) ListChannelBindings(context.Context, *turingv1.ListChannelBindingsRequest) (*turingv1.ListChannelBindingsResponse, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) GetChannelBinding(context.Context, *turingv1.GetChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) CreateChannelBinding(context.Context, *turingv1.CreateChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) RotateChannelBindingTokens(context.Context, *turingv1.RotateChannelBindingTokensRequest) (*turingv1.ChannelBinding, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) RevokeChannelBinding(context.Context, *turingv1.RevokeChannelBindingRequest) (*turingv1.ChannelBinding, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) DeleteChannelBinding(context.Context, *turingv1.DeleteChannelBindingRequest) (*turingv1.DeleteChannelBindingResponse, error) {
	return nil, channelManagementDenied()
}
func (*InternalServer) ListChannelDeliveries(context.Context, *turingv1.ListChannelDeliveriesRequest) (*turingv1.ListChannelDeliveriesResponse, error) {
	return nil, channelManagementDenied()
}
func (s *InternalServer) IngestChannelEvent(ctx context.Context, req *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error) {
	return s.service.IngestChannelEvent(ctx, req)
}
func (s *InternalServer) PollOutboundDeliveries(ctx context.Context, req *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error) {
	return s.service.PollOutboundDeliveries(ctx, req)
}
func (s *InternalServer) ReportDeliveryOutcome(ctx context.Context, req *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error) {
	return s.service.ReportDeliveryOutcome(ctx, req)
}
