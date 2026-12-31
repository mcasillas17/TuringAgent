package skills

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PublicServer exposes owner skill management, SKL-002 quarantine, OPS-003
// editing, CON-REG-001 curated skill discovery, and SKL-003/SKL-004 proposal
// review. It never exposes internal runtime tool discovery or dispatch.
type PublicServer struct {
	turingv1.UnimplementedSkillServiceServer
	service *Server
}

// InternalServer exposes only the runtime's model-callable skill tool facet
// (ListSkillTools / CallSkillTool). It can never install, edit, enable, grant,
// or decide any skill or proposal on the owner's behalf.
type InternalServer struct {
	turingv1.UnimplementedSkillServiceServer
	service *Server
}

func NewPublicServer(service *Server) *PublicServer     { return &PublicServer{service: service} }
func NewInternalServer(service *Server) *InternalServer { return &InternalServer{service: service} }

func (s *PublicServer) ListSkills(ctx context.Context, req *turingv1.ListSkillsRequest) (*turingv1.ListSkillsResponse, error) {
	return s.service.ListSkills(ctx, req)
}
func (s *PublicServer) GetSkill(ctx context.Context, req *turingv1.GetSkillRequest) (*turingv1.Skill, error) {
	return s.service.GetSkill(ctx, req)
}
func (s *PublicServer) SetSkillEnabled(ctx context.Context, req *turingv1.SetSkillEnabledRequest) (*turingv1.Skill, error) {
	return s.service.SetSkillEnabled(ctx, req)
}
func (s *PublicServer) SetSkillCapabilityGrant(ctx context.Context, req *turingv1.SetSkillCapabilityGrantRequest) (*turingv1.Skill, error) {
	return s.service.SetSkillCapabilityGrant(ctx, req)
}
func (s *PublicServer) StageSkillImport(ctx context.Context, req *turingv1.StageSkillImportRequest) (*turingv1.StagedSkillImport, error) {
	return s.service.StageSkillImport(ctx, req)
}
func (s *PublicServer) ListStagedSkillImports(ctx context.Context, req *turingv1.ListStagedSkillImportsRequest) (*turingv1.ListStagedSkillImportsResponse, error) {
	return s.service.ListStagedSkillImports(ctx, req)
}
func (s *PublicServer) InstallStagedSkill(ctx context.Context, req *turingv1.InstallStagedSkillRequest) (*turingv1.InstallStagedSkillResponse, error) {
	return s.service.InstallStagedSkill(ctx, req)
}
func (s *PublicServer) DiscardStagedSkillImport(ctx context.Context, req *turingv1.DiscardStagedSkillImportRequest) (*turingv1.DiscardStagedSkillImportResponse, error) {
	return s.service.DiscardStagedSkillImport(ctx, req)
}
func (s *PublicServer) RollbackSkillInstall(ctx context.Context, req *turingv1.RollbackSkillInstallRequest) (*turingv1.RollbackSkillInstallResponse, error) {
	return s.service.RollbackSkillInstall(ctx, req)
}
func (s *PublicServer) GetSkillDocument(ctx context.Context, req *turingv1.GetSkillDocumentRequest) (*turingv1.SkillDocument, error) {
	return s.service.GetSkillDocument(ctx, req)
}
func (s *PublicServer) PreviewSkillEdit(ctx context.Context, req *turingv1.PreviewSkillEditRequest) (*turingv1.PreviewSkillEditResponse, error) {
	return s.service.PreviewSkillEdit(ctx, req)
}
func (s *PublicServer) SaveSkillDocument(ctx context.Context, req *turingv1.SaveSkillDocumentRequest) (*turingv1.SaveSkillDocumentResponse, error) {
	return s.service.SaveSkillDocument(ctx, req)
}
func (s *PublicServer) ListCuratedSkillCatalog(ctx context.Context, req *turingv1.ListCuratedSkillCatalogRequest) (*turingv1.ListCuratedSkillCatalogResponse, error) {
	return s.service.ListCuratedSkillCatalog(ctx, req)
}
func (s *PublicServer) StageCuratedSkill(ctx context.Context, req *turingv1.StageCuratedSkillRequest) (*turingv1.StagedSkillImport, error) {
	return s.service.StageCuratedSkill(ctx, req)
}
func (s *PublicServer) ListSkillProposals(ctx context.Context, req *turingv1.ListSkillProposalsRequest) (*turingv1.ListSkillProposalsResponse, error) {
	return s.service.ListSkillProposals(ctx, req)
}
func (s *PublicServer) GetSkillProposal(ctx context.Context, req *turingv1.GetSkillProposalRequest) (*turingv1.SkillProposal, error) {
	return s.service.GetSkillProposal(ctx, req)
}
func (s *PublicServer) AcceptSkillProposal(ctx context.Context, req *turingv1.AcceptSkillProposalRequest) (*turingv1.AcceptSkillProposalResponse, error) {
	return s.service.AcceptSkillProposal(ctx, req)
}
func (s *PublicServer) RejectSkillProposal(ctx context.Context, req *turingv1.RejectSkillProposalRequest) (*turingv1.RejectSkillProposalResponse, error) {
	return s.service.RejectSkillProposal(ctx, req)
}
func (s *PublicServer) RollbackSkillProposal(ctx context.Context, req *turingv1.RollbackSkillProposalRequest) (*turingv1.RollbackSkillProposalResponse, error) {
	return s.service.RollbackSkillProposal(ctx, req)
}
func (*PublicServer) ListSkillTools(context.Context, *turingv1.ListSkillToolsRequest) (*turingv1.ListSkillToolsResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "skill tool discovery is internal")
}
func (*PublicServer) CallSkillTool(context.Context, *turingv1.CallSkillToolRequest) (*turingv1.CallSkillToolResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "skill tool dispatch is internal")
}

func skillManagementDenied() error {
	return status.Error(codes.PermissionDenied, "skill management is public")
}

func (*InternalServer) ListSkills(context.Context, *turingv1.ListSkillsRequest) (*turingv1.ListSkillsResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) GetSkill(context.Context, *turingv1.GetSkillRequest) (*turingv1.Skill, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) SetSkillEnabled(context.Context, *turingv1.SetSkillEnabledRequest) (*turingv1.Skill, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) SetSkillCapabilityGrant(context.Context, *turingv1.SetSkillCapabilityGrantRequest) (*turingv1.Skill, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) StageSkillImport(context.Context, *turingv1.StageSkillImportRequest) (*turingv1.StagedSkillImport, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) ListStagedSkillImports(context.Context, *turingv1.ListStagedSkillImportsRequest) (*turingv1.ListStagedSkillImportsResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) InstallStagedSkill(context.Context, *turingv1.InstallStagedSkillRequest) (*turingv1.InstallStagedSkillResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) DiscardStagedSkillImport(context.Context, *turingv1.DiscardStagedSkillImportRequest) (*turingv1.DiscardStagedSkillImportResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) RollbackSkillInstall(context.Context, *turingv1.RollbackSkillInstallRequest) (*turingv1.RollbackSkillInstallResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) GetSkillDocument(context.Context, *turingv1.GetSkillDocumentRequest) (*turingv1.SkillDocument, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) PreviewSkillEdit(context.Context, *turingv1.PreviewSkillEditRequest) (*turingv1.PreviewSkillEditResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) SaveSkillDocument(context.Context, *turingv1.SaveSkillDocumentRequest) (*turingv1.SaveSkillDocumentResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) ListCuratedSkillCatalog(context.Context, *turingv1.ListCuratedSkillCatalogRequest) (*turingv1.ListCuratedSkillCatalogResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) StageCuratedSkill(context.Context, *turingv1.StageCuratedSkillRequest) (*turingv1.StagedSkillImport, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) ListSkillProposals(context.Context, *turingv1.ListSkillProposalsRequest) (*turingv1.ListSkillProposalsResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) GetSkillProposal(context.Context, *turingv1.GetSkillProposalRequest) (*turingv1.SkillProposal, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) AcceptSkillProposal(context.Context, *turingv1.AcceptSkillProposalRequest) (*turingv1.AcceptSkillProposalResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) RejectSkillProposal(context.Context, *turingv1.RejectSkillProposalRequest) (*turingv1.RejectSkillProposalResponse, error) {
	return nil, skillManagementDenied()
}
func (*InternalServer) RollbackSkillProposal(context.Context, *turingv1.RollbackSkillProposalRequest) (*turingv1.RollbackSkillProposalResponse, error) {
	return nil, skillManagementDenied()
}
func (s *InternalServer) ListSkillTools(ctx context.Context, req *turingv1.ListSkillToolsRequest) (*turingv1.ListSkillToolsResponse, error) {
	return s.service.ListSkillTools(ctx, req)
}
func (s *InternalServer) CallSkillTool(ctx context.Context, req *turingv1.CallSkillToolRequest) (*turingv1.CallSkillToolResponse, error) {
	return s.service.CallSkillTool(ctx, req)
}
