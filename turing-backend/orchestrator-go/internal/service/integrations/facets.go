package integrations

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PublicServer struct {
	turingv1.UnimplementedIntegrationServiceServer
	service *Server
}

type InternalServer struct {
	turingv1.UnimplementedIntegrationServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) ListProviders(ctx context.Context, req *turingv1.ListProvidersRequest) (*turingv1.ListProvidersResponse, error) {
	return s.service.ListProviders(ctx, req)
}
func (s *PublicServer) ConnectAccount(ctx context.Context, req *turingv1.ConnectAccountRequest) (*turingv1.Connection, error) {
	return s.service.ConnectAccount(ctx, req)
}
func (s *PublicServer) ListConnections(ctx context.Context, req *turingv1.ListConnectionsRequest) (*turingv1.ListConnectionsResponse, error) {
	return s.service.ListConnections(ctx, req)
}
func (s *PublicServer) GetConnection(ctx context.Context, req *turingv1.GetConnectionRequest) (*turingv1.Connection, error) {
	return s.service.GetConnection(ctx, req)
}
func (s *PublicServer) RevokeConnection(ctx context.Context, req *turingv1.RevokeConnectionRequest) (*turingv1.Connection, error) {
	return s.service.RevokeConnection(ctx, req)
}
func (s *PublicServer) DeleteConnection(ctx context.Context, req *turingv1.DeleteConnectionRequest) (*turingv1.DeleteConnectionResponse, error) {
	return s.service.DeleteConnection(ctx, req)
}
func (s *PublicServer) RegisterOAuthClient(ctx context.Context, req *turingv1.RegisterOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	return s.service.RegisterOAuthClient(ctx, req)
}
func (s *PublicServer) ListOAuthClients(ctx context.Context, req *turingv1.ListOAuthClientsRequest) (*turingv1.ListOAuthClientsResponse, error) {
	return s.service.ListOAuthClients(ctx, req)
}
func (s *PublicServer) RevokeOAuthClient(ctx context.Context, req *turingv1.RevokeOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	return s.service.RevokeOAuthClient(ctx, req)
}
func (s *PublicServer) DeleteOAuthClient(ctx context.Context, req *turingv1.DeleteOAuthClientRequest) (*turingv1.DeleteOAuthClientResponse, error) {
	return s.service.DeleteOAuthClient(ctx, req)
}
func (s *PublicServer) BeginOAuthAuthorization(ctx context.Context, req *turingv1.BeginOAuthAuthorizationRequest) (*turingv1.BeginOAuthAuthorizationResponse, error) {
	return s.service.BeginOAuthAuthorization(ctx, req)
}
func (s *PublicServer) CompleteOAuthAuthorization(ctx context.Context, req *turingv1.CompleteOAuthAuthorizationRequest) (*turingv1.CompleteOAuthAuthorizationResponse, error) {
	return s.service.CompleteOAuthAuthorization(ctx, req)
}
func (s *PublicServer) RotateConnectionCredential(ctx context.Context, req *turingv1.RotateConnectionCredentialRequest) (*turingv1.RotateConnectionCredentialResponse, error) {
	return s.service.RotateConnectionCredential(ctx, req)
}
func (s *PublicServer) GetConnectorLifecycle(ctx context.Context, req *turingv1.GetConnectorLifecycleRequest) (*turingv1.ConnectorLifecycle, error) {
	return s.service.GetConnectorLifecycle(ctx, req)
}
func (s *PublicServer) PropagateConnectorSourceDeletion(ctx context.Context, req *turingv1.PropagateConnectorSourceDeletionRequest) (*turingv1.PropagateConnectorSourceDeletionResponse, error) {
	return s.service.PropagateConnectorSourceDeletion(ctx, req)
}
func (s *PublicServer) PreviewLocalImport(ctx context.Context, req *turingv1.PreviewLocalImportRequest) (*turingv1.PreviewLocalImportResponse, error) {
	return s.service.PreviewLocalImport(ctx, req)
}
func (s *PublicServer) CommitLocalImport(ctx context.Context, req *turingv1.CommitLocalImportRequest) (*turingv1.LocalImportRecord, error) {
	return s.service.CommitLocalImport(ctx, req)
}
func (s *PublicServer) ListLocalImports(ctx context.Context, req *turingv1.ListLocalImportsRequest) (*turingv1.ListLocalImportsResponse, error) {
	return s.service.ListLocalImports(ctx, req)
}
func (s *PublicServer) PromoteLocalImportItem(ctx context.Context, req *turingv1.PromoteLocalImportItemRequest) (*turingv1.PromoteLocalImportItemResponse, error) {
	return s.service.PromoteLocalImportItem(ctx, req)
}
func (s *PublicServer) RollbackLocalImport(ctx context.Context, req *turingv1.RollbackLocalImportRequest) (*turingv1.RollbackLocalImportResponse, error) {
	return s.service.RollbackLocalImport(ctx, req)
}
func (*PublicServer) ListIntegrationTools(context.Context, *turingv1.ListIntegrationToolsRequest) (*turingv1.ListIntegrationToolsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "integration tool discovery is internal")
}
func (*PublicServer) CallIntegrationTool(context.Context, *turingv1.CallIntegrationToolRequest) (*turingv1.CallIntegrationToolResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "integration tool dispatch is internal")
}

func integrationManagementDenied() error {
	return status.Error(codes.PermissionDenied, "integration management is public")
}
func (*InternalServer) ListProviders(context.Context, *turingv1.ListProvidersRequest) (*turingv1.ListProvidersResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) ConnectAccount(context.Context, *turingv1.ConnectAccountRequest) (*turingv1.Connection, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) ListConnections(context.Context, *turingv1.ListConnectionsRequest) (*turingv1.ListConnectionsResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) GetConnection(context.Context, *turingv1.GetConnectionRequest) (*turingv1.Connection, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) RevokeConnection(context.Context, *turingv1.RevokeConnectionRequest) (*turingv1.Connection, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) DeleteConnection(context.Context, *turingv1.DeleteConnectionRequest) (*turingv1.DeleteConnectionResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) RegisterOAuthClient(context.Context, *turingv1.RegisterOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) ListOAuthClients(context.Context, *turingv1.ListOAuthClientsRequest) (*turingv1.ListOAuthClientsResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) RevokeOAuthClient(context.Context, *turingv1.RevokeOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) DeleteOAuthClient(context.Context, *turingv1.DeleteOAuthClientRequest) (*turingv1.DeleteOAuthClientResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) BeginOAuthAuthorization(context.Context, *turingv1.BeginOAuthAuthorizationRequest) (*turingv1.BeginOAuthAuthorizationResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) CompleteOAuthAuthorization(context.Context, *turingv1.CompleteOAuthAuthorizationRequest) (*turingv1.CompleteOAuthAuthorizationResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) RotateConnectionCredential(context.Context, *turingv1.RotateConnectionCredentialRequest) (*turingv1.RotateConnectionCredentialResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) GetConnectorLifecycle(context.Context, *turingv1.GetConnectorLifecycleRequest) (*turingv1.ConnectorLifecycle, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) PropagateConnectorSourceDeletion(context.Context, *turingv1.PropagateConnectorSourceDeletionRequest) (*turingv1.PropagateConnectorSourceDeletionResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) PreviewLocalImport(context.Context, *turingv1.PreviewLocalImportRequest) (*turingv1.PreviewLocalImportResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) CommitLocalImport(context.Context, *turingv1.CommitLocalImportRequest) (*turingv1.LocalImportRecord, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) ListLocalImports(context.Context, *turingv1.ListLocalImportsRequest) (*turingv1.ListLocalImportsResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) PromoteLocalImportItem(context.Context, *turingv1.PromoteLocalImportItemRequest) (*turingv1.PromoteLocalImportItemResponse, error) {
	return nil, integrationManagementDenied()
}
func (*InternalServer) RollbackLocalImport(context.Context, *turingv1.RollbackLocalImportRequest) (*turingv1.RollbackLocalImportResponse, error) {
	return nil, integrationManagementDenied()
}
func (s *InternalServer) ListIntegrationTools(ctx context.Context, req *turingv1.ListIntegrationToolsRequest) (*turingv1.ListIntegrationToolsResponse, error) {
	return s.service.ListIntegrationTools(ctx, req)
}
func (s *InternalServer) CallIntegrationTool(ctx context.Context, req *turingv1.CallIntegrationToolRequest) (*turingv1.CallIntegrationToolResponse, error) {
	return s.service.CallIntegrationTool(ctx, req)
}
