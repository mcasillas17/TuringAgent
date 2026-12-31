// Package skills exposes the filesystem skill library and the user's separate
// enablement and per-capability consent decisions.
package skills

import (
	"context"
	"errors"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	turingv1.UnimplementedSkillServiceServer
	repo *repository.Repository
}

func New(repo *repository.Repository) *Server {
	return &Server{repo: repo}
}

func (s *Server) ListSkills(ctx context.Context, _ *turingv1.ListSkillsRequest) (*turingv1.ListSkillsResponse, error) {
	skills, err := s.repo.ListSkills(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list skills failed")
	}
	return &turingv1.ListSkillsResponse{
		Skills:             toProtoList(skills),
		SkillsRootWritable: s.repo.SkillsRootWritable(),
	}, nil
}

func (s *Server) GetSkill(ctx context.Context, req *turingv1.GetSkillRequest) (*turingv1.Skill, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	skill, err := s.repo.GetSkill(ctx, req.GetSkillId())
	if err != nil {
		return nil, skillError(err, "get skill failed")
	}
	return toProto(skill), nil
}

func (s *Server) SetSkillEnabled(ctx context.Context, req *turingv1.SetSkillEnabledRequest) (*turingv1.Skill, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	skill, err := s.repo.SetSkillEnabled(ctx, req.GetSkillId(), req.GetEnabled())
	if err != nil {
		return nil, skillError(err, "set skill enabled failed")
	}
	return toProto(skill), nil
}

func (s *Server) SetSkillCapabilityGrant(ctx context.Context, req *turingv1.SetSkillCapabilityGrantRequest) (*turingv1.Skill, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	if strings.TrimSpace(req.GetCapability()) == "" {
		return nil, status.Error(codes.InvalidArgument, "capability is required")
	}
	skill, err := s.repo.SetSkillGrant(ctx, req.GetSkillId(), req.GetCapability(), req.GetGranted())
	if err != nil {
		return nil, skillError(err, "set skill capability grant failed")
	}
	return toProto(skill), nil
}

func (s *Server) StageSkillImport(ctx context.Context, req *turingv1.StageSkillImportRequest) (*turingv1.StagedSkillImport, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	files := make([]skillfiles.BundleFile, 0, len(req.GetFiles()))
	for _, f := range req.GetFiles() {
		if f == nil {
			continue
		}
		files = append(files, skillfiles.BundleFile{
			Path:       f.GetPath(),
			Content:    f.GetContent(),
			Executable: f.GetExecutable(),
		})
	}
	staged, err := s.repo.StageSkillImport(ctx, req.GetSkillId(), files, req.GetSourceUrl(), req.GetExpectedExistingBundleHash())
	if err != nil {
		return nil, skillError(err, "stage skill import failed")
	}
	return stagedToProto(staged), nil
}

func (s *Server) ListStagedSkillImports(_ context.Context, _ *turingv1.ListStagedSkillImportsRequest) (*turingv1.ListStagedSkillImportsResponse, error) {
	imports, rollbacks, err := s.repo.ListStagedSkillImports()
	if err != nil {
		return nil, skillError(err, "list staged skill imports failed")
	}
	outImports := make([]*turingv1.StagedSkillImport, 0, len(imports))
	for _, item := range imports {
		outImports = append(outImports, stagedToProto(item))
	}
	outRollbacks := make([]*turingv1.SkillRollbackRecord, 0, len(rollbacks))
	for _, rb := range rollbacks {
		outRollbacks = append(outRollbacks, rollbackToProto(rb))
	}
	return &turingv1.ListStagedSkillImportsResponse{
		Imports:   outImports,
		Rollbacks: outRollbacks,
	}, nil
}

func (s *Server) InstallStagedSkill(ctx context.Context, req *turingv1.InstallStagedSkillRequest) (*turingv1.InstallStagedSkillResponse, error) {
	if req == nil || strings.TrimSpace(req.GetImportId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "import_id is required")
	}
	if strings.TrimSpace(req.GetExpectedBundleHash()) == "" {
		return nil, status.Error(codes.InvalidArgument, "expected_bundle_hash is required")
	}
	skill, rollbackID, idempotent, err := s.repo.InstallStagedSkill(ctx, req.GetImportId(), req.GetExpectedBundleHash())
	if err != nil {
		return nil, skillError(err, "install staged skill failed")
	}
	return &turingv1.InstallStagedSkillResponse{
		Skill:              toProto(skill),
		RollbackId:         rollbackID,
		IdempotentNoChange: idempotent,
	}, nil
}

func (s *Server) DiscardStagedSkillImport(ctx context.Context, req *turingv1.DiscardStagedSkillImportRequest) (*turingv1.DiscardStagedSkillImportResponse, error) {
	if req == nil || strings.TrimSpace(req.GetImportId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "import_id is required")
	}
	if err := s.repo.DiscardStagedSkillImport(ctx, req.GetImportId()); err != nil {
		return nil, skillError(err, "discard staged skill import failed")
	}
	return &turingv1.DiscardStagedSkillImportResponse{}, nil
}

func (s *Server) RollbackSkillInstall(ctx context.Context, req *turingv1.RollbackSkillInstallRequest) (*turingv1.RollbackSkillInstallResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRollbackId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "rollback_id is required")
	}
	skill, removed, err := s.repo.RollbackSkillInstall(ctx, req.GetRollbackId(), req.GetExpectedCurrentBundleHash())
	if err != nil {
		return nil, skillError(err, "rollback skill install failed")
	}
	resp := &turingv1.RollbackSkillInstallResponse{Removed: removed}
	if !removed {
		resp.Skill = toProto(skill)
	}
	return resp, nil
}

func (s *Server) GetSkillDocument(ctx context.Context, req *turingv1.GetSkillDocumentRequest) (*turingv1.SkillDocument, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	skill, raw, hash, writable, err := s.repo.GetSkillDocument(ctx, req.GetSkillId())
	if err != nil {
		return nil, skillError(err, "get skill document failed")
	}
	return &turingv1.SkillDocument{
		Skill:       toProto(skill),
		RawContent:  raw,
		ContentHash: hash,
		Writable:    writable,
	}, nil
}

func (s *Server) PreviewSkillEdit(_ context.Context, req *turingv1.PreviewSkillEditRequest) (*turingv1.PreviewSkillEditResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	res, err := s.repo.PreviewSkillEdit(req.GetSkillId(), req.GetRawContent(), req.GetExpectedContentHash())
	if err != nil {
		return nil, skillError(err, "preview skill edit failed")
	}
	return &turingv1.PreviewSkillEditResponse{
		Preview:            fileSkillToProto(res.Preview),
		Findings:           findingsToProto(res.Findings),
		Diff:               diffToProto(res.Diff),
		Stale:              res.Stale,
		CurrentContentHash: res.CurrentContentHash,
		Writable:           res.Writable,
	}, nil
}

func (s *Server) SaveSkillDocument(ctx context.Context, req *turingv1.SaveSkillDocumentRequest) (*turingv1.SaveSkillDocumentResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSkillId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "skill id is required")
	}
	skill, raw, hash, writable, stale, changed, rollbackID, err := s.repo.SaveSkillDocument(
		ctx,
		req.GetSkillId(),
		req.GetRawContent(),
		req.GetExpectedContentHash(),
		req.GetCreateNew(),
	)
	if err != nil {
		return nil, skillError(err, "save skill document failed")
	}
	doc := &turingv1.SkillDocument{
		RawContent:  raw,
		ContentHash: hash,
		Writable:    writable,
	}
	if skill.SkillID != "" {
		doc.Skill = toProto(skill)
	}
	return &turingv1.SaveSkillDocumentResponse{
		Document:   doc,
		Stale:      stale,
		Changed:    changed,
		RollbackId: rollbackID,
	}, nil
}

func skillError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrSkillNotFound):
		return status.Error(codes.NotFound, "skill not found")
	case errors.Is(err, skillfiles.ErrSkillStagedNotFound):
		return status.Error(codes.NotFound, "staged skill import not found")
	case errors.Is(err, skillfiles.ErrSkillRollbackNotFound):
		return status.Error(codes.NotFound, "skill rollback snapshot not found")
	case errors.Is(err, repository.ErrSkillCapabilityNotDeclared):
		return status.Error(codes.InvalidArgument, "skill does not declare that capability")
	case errors.Is(err, skillfiles.ErrSkillInvalidBundle):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, skillfiles.ErrSkillsRootReadOnly):
		return status.Error(codes.FailedPrecondition, "skills directory is not writable")
	case errors.Is(err, skillfiles.ErrSkillStaleContent):
		return status.Error(codes.Aborted, "skill changed since it was read; review again before installing")
	case errors.Is(err, skillfiles.ErrSkillQuarantineFull):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, skillfiles.ErrSkillConfinement):
		return status.Error(codes.PermissionDenied, "path violates skills directory confinement")
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func toProtoList(skills []repository.Skill) []*turingv1.Skill {
	converted := make([]*turingv1.Skill, 0, len(skills))
	for _, skill := range skills {
		converted = append(converted, toProto(skill))
	}
	return converted
}

func toProto(skill repository.Skill) *turingv1.Skill {
	var metadata map[string]string
	if len(skill.Metadata) > 0 {
		metadata = make(map[string]string, len(skill.Metadata))
		for key, value := range skill.Metadata {
			metadata[key] = value
		}
	}
	var unsupported []*turingv1.SkillUnsupportedContent
	if len(skill.UnsupportedContent) > 0 {
		unsupported = make([]*turingv1.SkillUnsupportedContent, len(skill.UnsupportedContent))
		for index, item := range skill.UnsupportedContent {
			unsupported[index] = &turingv1.SkillUnsupportedContent{
				Path:   item.Path,
				Reason: item.Reason,
			}
		}
	}
	return &turingv1.Skill{
		SkillId:             skill.SkillID,
		Name:                skill.Name,
		Description:         skill.Description,
		Body:                skill.Body,
		Category:            skill.Category,
		Version:             skill.Version,
		Author:              skill.Author,
		License:             skill.License,
		Requires:            append([]string(nil), skill.Requires...),
		GrantedCapabilities: append([]string(nil), skill.GrantedCapabilities...),
		MissingCapabilities: append([]string(nil), skill.MissingCapabilities...),
		Enabled:             skill.Enabled,
		ParseError:          skill.ParseError,
		FolderPath:          skill.FolderPath,
		Compatibility:       skill.Compatibility,
		Metadata:            metadata,
		AllowedTools:        append([]string(nil), skill.AllowedTools...),
		UnsupportedContent:  unsupported,
		ContentHash:         skill.ContentHash,
	}
}

func fileSkillToProto(skill skillfiles.Skill) *turingv1.Skill {
	var metadata map[string]string
	if len(skill.Metadata) > 0 {
		metadata = make(map[string]string, len(skill.Metadata))
		for k, v := range skill.Metadata {
			metadata[k] = v
		}
	}
	var unsupported []*turingv1.SkillUnsupportedContent
	if len(skill.UnsupportedContent) > 0 {
		unsupported = make([]*turingv1.SkillUnsupportedContent, len(skill.UnsupportedContent))
		for i, item := range skill.UnsupportedContent {
			unsupported[i] = &turingv1.SkillUnsupportedContent{
				Path:   item.Path,
				Reason: item.Reason,
			}
		}
	}
	return &turingv1.Skill{
		SkillId:             skill.ID,
		Name:                skill.Name,
		Description:         skill.Description,
		Body:                skill.Body,
		Category:            skill.Category,
		Version:             skill.Version,
		Author:              skill.Author,
		License:             skill.License,
		Requires:            append([]string(nil), skill.Requires...),
		MissingCapabilities: append([]string(nil), skill.Requires...),
		ParseError:          skill.ParseError,
		FolderPath:          skill.FolderPath,
		Compatibility:       skill.Compatibility,
		Metadata:            metadata,
		AllowedTools:        append([]string(nil), skill.AllowedTools...),
		UnsupportedContent:  unsupported,
		ContentHash:         skill.ContentHash,
	}
}

func findingsToProto(findings []skillfiles.ImportFinding) []*turingv1.SkillImportFinding {
	if len(findings) == 0 {
		return nil
	}
	out := make([]*turingv1.SkillImportFinding, len(findings))
	for i, f := range findings {
		sev := turingv1.SkillImportFindingSeverity_SKILL_IMPORT_FINDING_SEVERITY_INFO
		if f.Severity == skillfiles.FindingSeverityWarning {
			sev = turingv1.SkillImportFindingSeverity_SKILL_IMPORT_FINDING_SEVERITY_WARNING
		}
		out[i] = &turingv1.SkillImportFinding{
			Severity: sev,
			Code:     f.Code,
			Path:     f.Path,
			Message:  f.Message,
		}
	}
	return out
}

func diffToProto(diff skillfiles.ImportDiff) *turingv1.SkillImportDiff {
	var fileDiffs []*turingv1.SkillFileDiff
	if len(diff.FileDiffs) > 0 {
		fileDiffs = make([]*turingv1.SkillFileDiff, len(diff.FileDiffs))
		for i, fd := range diff.FileDiffs {
			fileDiffs[i] = &turingv1.SkillFileDiff{
				Path: fd.Path,
				Diff: fd.Diff,
			}
		}
	}
	return &turingv1.SkillImportDiff{
		IsNewSkill:         diff.IsNewSkill,
		ExistingBundleHash: diff.ExistingBundleHash,
		StagedBundleHash:   diff.StagedBundleHash,
		SkillMdDiff:        diff.SkillMDDiff,
		AddedFiles:         append([]string(nil), diff.AddedFiles...),
		ModifiedFiles:      append([]string(nil), diff.ModifiedFiles...),
		RemovedFiles:       append([]string(nil), diff.RemovedFiles...),
		AddedRequires:      append([]string(nil), diff.AddedRequires...),
		RemovedRequires:    append([]string(nil), diff.RemovedRequires...),
		FileDiffs:          fileDiffs,
	}
}

func stagedToProto(staged skillfiles.StagedImport) *turingv1.StagedSkillImport {
	return &turingv1.StagedSkillImport{
		ImportId:           staged.ImportID,
		SkillId:            staged.SkillID,
		BundleHash:         staged.BundleHash,
		SourceUrl:          staged.SourceURL,
		License:            staged.License,
		Origin:             staged.Origin,
		StagedAt:           staged.StagedAt,
		IdempotentNoChange: staged.IdempotentNoChange,
		Preview:            fileSkillToProto(staged.Preview),
		Findings:           findingsToProto(staged.Findings),
		Diff:               diffToProto(staged.Diff),
	}
}

func rollbackToProto(rb skillfiles.RollbackRecord) *turingv1.SkillRollbackRecord {
	return &turingv1.SkillRollbackRecord{
		RollbackId:          rb.RollbackID,
		SkillId:             rb.SkillID,
		PreviousBundleHash:  rb.PreviousBundleHash,
		InstalledBundleHash: rb.InstalledBundleHash,
		HadPrevious:         rb.HadPrevious,
		CreatedAt:           rb.CreatedAt,
	}
}
