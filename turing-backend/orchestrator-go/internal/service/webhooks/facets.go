package webhooks

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PublicServer struct {
	turingv1.UnimplementedWebhookServiceServer
	service *Server
}

type InternalServer struct {
	turingv1.UnimplementedWebhookServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) CreateWebhook(ctx context.Context, req *turingv1.CreateWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return s.service.CreateWebhook(ctx, req)
}
func (s *PublicServer) ListWebhooks(ctx context.Context, req *turingv1.ListWebhooksRequest) (*turingv1.ListWebhooksResponse, error) {
	return s.service.ListWebhooks(ctx, req)
}
func (s *PublicServer) GetWebhook(ctx context.Context, req *turingv1.GetWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return s.service.GetWebhook(ctx, req)
}
func (s *PublicServer) RevokeWebhook(ctx context.Context, req *turingv1.RevokeWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return s.service.RevokeWebhook(ctx, req)
}
func (s *PublicServer) DeleteWebhook(ctx context.Context, req *turingv1.DeleteWebhookRequest) (*turingv1.DeleteWebhookResponse, error) {
	return s.service.DeleteWebhook(ctx, req)
}
func (*PublicServer) ListWebhookTools(context.Context, *turingv1.ListWebhookToolsRequest) (*turingv1.ListWebhookToolsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "webhook tool discovery is internal")
}
func (*PublicServer) CallWebhookTool(context.Context, *turingv1.CallWebhookToolRequest) (*turingv1.CallWebhookToolResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "webhook tool dispatch is internal")
}

func webhookManagementDenied() error {
	return status.Error(codes.PermissionDenied, "webhook management is public")
}

func (*InternalServer) CreateWebhook(context.Context, *turingv1.CreateWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return nil, webhookManagementDenied()
}
func (*InternalServer) ListWebhooks(context.Context, *turingv1.ListWebhooksRequest) (*turingv1.ListWebhooksResponse, error) {
	return nil, webhookManagementDenied()
}
func (*InternalServer) GetWebhook(context.Context, *turingv1.GetWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return nil, webhookManagementDenied()
}
func (*InternalServer) RevokeWebhook(context.Context, *turingv1.RevokeWebhookRequest) (*turingv1.OutboundWebhook, error) {
	return nil, webhookManagementDenied()
}
func (*InternalServer) DeleteWebhook(context.Context, *turingv1.DeleteWebhookRequest) (*turingv1.DeleteWebhookResponse, error) {
	return nil, webhookManagementDenied()
}
func (s *InternalServer) ListWebhookTools(ctx context.Context, req *turingv1.ListWebhookToolsRequest) (*turingv1.ListWebhookToolsResponse, error) {
	return s.service.ListWebhookTools(ctx, req)
}
func (s *InternalServer) CallWebhookTool(ctx context.Context, req *turingv1.CallWebhookToolRequest) (*turingv1.CallWebhookToolResponse, error) {
	return s.service.CallWebhookTool(ctx, req)
}
