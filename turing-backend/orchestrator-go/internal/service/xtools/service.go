// Package xtools owns Turing's sandboxed executable custom tool service
// (XTOOL-001) and revision-bound candidate review lifecycle (XTOOL-002).
package xtools

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	xtoolrt "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	ServerName           = repository.XToolServerName
	ToolProposeCandidate = ServerName + "." + xtoolrt.ReservedProposeToolName
)

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID, runID, serverName, serverID, toolName string, args map[string]any) error
	ConsumeApprovalForXTool(ctx context.Context, approvalID, runID, toolName, expectedSourceSHA256 string, args map[string]any) error
}

type RegistryChangeNotifier interface {
	NotifyMCPRegistryChanged(context.Context) error
}

type AttentionHintPublisher interface {
	PublishAttentionChanged()
}

// Runner is the pluggable out-of-process sandbox execution backend used by
// XToolService (satisfied by internal/xtools.Runner for portable subprocess
// execution and internal/xtools.ContainerRunner for network-isolated containers).
type Runner = xtoolrt.SandboxRunner

type Server struct {
	turingv1.UnimplementedXToolServiceServer
	repo      *repository.Repository
	runner    Runner
	enabled   bool
	audit     AuditRecorder
	approvals ApprovalEnforcer
	notifier  RegistryChangeNotifier
	hints     AttentionHintPublisher
}

func New(repo *repository.Repository, runner Runner, enabled bool, audit AuditRecorder) *Server {
	return &Server{
		repo:    repo,
		runner:  runner,
		enabled: enabled,
		audit:   audit,
	}
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer)             { s.approvals = enforcer }
func (s *Server) SetRegistryChangeNotifier(notifier RegistryChangeNotifier) { s.notifier = notifier }
func (s *Server) SetAttentionHints(hints AttentionHintPublisher)            { s.hints = hints }
func (s *Server) RuntimeEnabled() bool                                      { return s.enabled }

func (s *Server) notifyRegistryChanged() {
	if s.notifier != nil {
		if err := s.notifier.NotifyMCPRegistryChanged(context.Background()); err != nil {
			log.Printf("notify runtime of xtools registry change: %v", err)
		}
	}
}

func (s *Server) publishAttentionChanged() {
	if s.hints != nil {
		s.hints.PublishAttentionChanged()
	}
}

func (s *Server) record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.audit.Record(auditCtx, correlationID, actorType, actorID, action, target, payload); err != nil {
		log.Printf("record %s audit: %v", action, err)
	}
}

func (s *Server) maxTimeoutMS() int {
	if s.runner != nil {
		return s.runner.MaxTimeoutMS()
	}
	return xtoolrt.DefaultTimeoutMS
}

func (s *Server) maxOutputBytes() int {
	if s.runner != nil {
		return s.runner.MaxOutputBytes()
	}
	return xtoolrt.DefaultOutputBytes
}

func (s *Server) sandboxMode() string {
	if s.runner != nil {
		return string(s.runner.SandboxMode())
	}
	return string(xtoolrt.SandboxModeSubprocess)
}

func (s *Server) networkIsolated() bool {
	return s.runner != nil && s.runner.NetworkIsolated()
}

func (s *Server) CreateToolCandidate(ctx context.Context, req *turingv1.CreateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	validated, err := s.validateCandidateSpec(
		req.GetName(),
		req.GetDisplayName(),
		req.GetDescription(),
		runtimeStringFromProto(req.GetRuntime()),
		req.GetInputSchemaJson(),
		req.GetSourceCode(),
		req.GetDeclaredEnv(),
		int(req.GetTimeoutMs()),
		int(req.GetMaxOutputBytes()),
	)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	candidate, err := s.repo.CreateXToolCandidate(ctx, repository.NewXToolCandidate{
		Name:            validated.name,
		DisplayName:     validated.displayName,
		Description:     validated.description,
		Runtime:         string(validated.runtime),
		InputSchemaJSON: validated.inputSchemaJSON,
		SourceCode:      validated.sourceCode,
		SourceSHA256:    validated.sourceSHA256,
		DeclaredEnv:     validated.declaredEnv,
		TimeoutMS:       validated.timeoutMS,
		MaxOutputBytes:  validated.maxOutputBytes,
		ScanFindings:    validated.scanFindings,
		Origin:          repository.XToolOriginUser,
	})
	if err != nil {
		return nil, mapCandidateError(err, "create tool candidate failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.record(ctx, "", actorType, actorID, "xtool.candidate.created", candidate.CandidateID, map[string]any{
		"toolName":     candidate.ToolName(),
		"runtime":      candidate.Runtime,
		"sourceSha256": candidate.SourceSHA256,
		"status":       candidate.Status,
		"origin":       candidate.Origin,
		"findingCount": len(candidate.ScanFindings),
	})
	s.publishAttentionChanged()
	return candidateToProto(candidate), nil
}

func (s *Server) UpdateToolCandidate(ctx context.Context, req *turingv1.UpdateToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	existing, err := s.repo.GetXToolCandidate(ctx, strings.TrimSpace(req.GetCandidateId()))
	if err != nil {
		return nil, mapCandidateError(err, "read tool candidate failed")
	}
	validated, err := s.validateCandidateSpec(
		existing.Name,
		req.GetDisplayName(),
		req.GetDescription(),
		runtimeStringFromProto(req.GetRuntime()),
		req.GetInputSchemaJson(),
		req.GetSourceCode(),
		req.GetDeclaredEnv(),
		int(req.GetTimeoutMs()),
		int(req.GetMaxOutputBytes()),
	)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	updated, err := s.repo.UpdateXToolCandidate(ctx, repository.UpdateXToolCandidateInput{
		CandidateID:     existing.CandidateID,
		DisplayName:     validated.displayName,
		Description:     validated.description,
		Runtime:         string(validated.runtime),
		InputSchemaJSON: validated.inputSchemaJSON,
		SourceCode:      validated.sourceCode,
		SourceSHA256:    validated.sourceSHA256,
		DeclaredEnv:     validated.declaredEnv,
		TimeoutMS:       validated.timeoutMS,
		MaxOutputBytes:  validated.maxOutputBytes,
		ScanFindings:    validated.scanFindings,
	})
	if err != nil {
		return nil, mapCandidateError(err, "update tool candidate failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.record(ctx, "", actorType, actorID, "xtool.candidate.updated", updated.CandidateID, map[string]any{
		"toolName":     updated.ToolName(),
		"runtime":      updated.Runtime,
		"sourceSha256": updated.SourceSHA256,
		"status":       updated.Status,
		"findingCount": len(updated.ScanFindings),
	})
	s.notifyRegistryChanged()
	s.publishAttentionChanged()
	return candidateToProto(updated), nil
}

func (s *Server) ListToolCandidates(ctx context.Context, _ *turingv1.ListToolCandidatesRequest) (*turingv1.ListToolCandidatesResponse, error) {
	items, err := s.repo.ListXToolCandidates(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list tool candidates failed")
	}
	out := make([]*turingv1.ToolCandidate, 0, len(items))
	for _, item := range items {
		out = append(out, candidateToProto(item))
	}
	return &turingv1.ListToolCandidatesResponse{
		Candidates:      out,
		RuntimeEnabled:  s.enabled,
		MaxTimeoutMs:    int32(s.maxTimeoutMS()),
		MaxOutputBytes:  int32(s.maxOutputBytes()),
		SandboxMode:     s.sandboxMode(),
		NetworkIsolated: s.networkIsolated(),
	}, nil
}

func (s *Server) GetToolCandidate(ctx context.Context, req *turingv1.GetToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	item, err := s.repo.GetXToolCandidate(ctx, strings.TrimSpace(req.GetCandidateId()))
	if err != nil {
		return nil, mapCandidateError(err, "read tool candidate failed")
	}
	return candidateToProto(item), nil
}

func (s *Server) ApproveToolCandidate(ctx context.Context, req *turingv1.ApproveToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	expectedHash := strings.ToLower(strings.TrimSpace(req.GetSourceSha256()))
	if expectedHash == "" {
		return nil, status.Error(codes.InvalidArgument, "source_sha256 is required to approve a tool candidate")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	approved, err := s.repo.ApproveXToolCandidate(ctx, strings.TrimSpace(req.GetCandidateId()), expectedHash, actorType, actorID)
	if err != nil {
		return nil, mapCandidateError(err, "approve tool candidate failed")
	}
	s.record(ctx, "", actorType, actorID, "xtool.candidate.approved", approved.CandidateID, map[string]any{
		"toolName":     approved.ToolName(),
		"runtime":      approved.Runtime,
		"sourceSha256": approved.ApprovedSourceSHA256,
		"status":       approved.Status,
	})
	s.publishAttentionChanged()
	return candidateToProto(approved), nil
}

func (s *Server) RejectToolCandidate(ctx context.Context, req *turingv1.RejectToolCandidateRequest) (*turingv1.ToolCandidate, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	reason := strings.TrimSpace(req.GetReason())
	if len(reason) > xtoolrt.MaxRejectionBytes || !utf8.ValidString(reason) {
		return nil, status.Error(codes.InvalidArgument, "rejection reason is invalid or too long")
	}
	rejected, err := s.repo.RejectXToolCandidate(ctx, strings.TrimSpace(req.GetCandidateId()), strings.ToLower(strings.TrimSpace(req.GetSourceSha256())), reason)
	if err != nil {
		return nil, mapCandidateError(err, "reject tool candidate failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.record(ctx, "", actorType, actorID, "xtool.candidate.rejected", rejected.CandidateID, map[string]any{
		"toolName":     rejected.ToolName(),
		"runtime":      rejected.Runtime,
		"sourceSha256": rejected.SourceSHA256,
		"status":       rejected.Status,
	})
	s.notifyRegistryChanged()
	s.publishAttentionChanged()
	return candidateToProto(rejected), nil
}

func (s *Server) SetToolCandidateEnabled(ctx context.Context, req *turingv1.SetToolCandidateEnabledRequest) (*turingv1.ToolCandidate, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	expectedHash := strings.ToLower(strings.TrimSpace(req.GetSourceSha256()))
	if req.GetEnabled() && expectedHash == "" {
		return nil, status.Error(codes.InvalidArgument, "source_sha256 is required when enabling a tool candidate")
	}
	updated, err := s.repo.SetXToolCandidateEnabled(ctx, strings.TrimSpace(req.GetCandidateId()), req.GetEnabled(), expectedHash)
	if err != nil {
		return nil, mapCandidateError(err, "update tool candidate enabled state failed")
	}
	action := "xtool.candidate.disabled"
	statusLabel := "disabled"
	if updated.Enabled {
		action = "xtool.candidate.enabled"
		statusLabel = "enabled"
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.record(ctx, "", actorType, actorID, action, updated.CandidateID, map[string]any{
		"toolName":     updated.ToolName(),
		"runtime":      updated.Runtime,
		"sourceSha256": updated.SourceSHA256,
		"status":       statusLabel,
	})
	s.notifyRegistryChanged()
	return candidateToProto(updated), nil
}

func (s *Server) DeleteToolCandidate(ctx context.Context, req *turingv1.DeleteToolCandidateRequest) (*turingv1.DeleteToolCandidateResponse, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	deleted, err := s.repo.DeleteXToolCandidate(ctx, strings.TrimSpace(req.GetCandidateId()))
	if err != nil {
		return nil, mapCandidateError(err, "delete tool candidate failed")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.record(ctx, "", actorType, actorID, "xtool.candidate.deleted", deleted.CandidateID, map[string]any{
		"toolName":     deleted.ToolName(),
		"runtime":      deleted.Runtime,
		"sourceSha256": deleted.SourceSHA256,
		"status":       "deleted",
	})
	s.notifyRegistryChanged()
	s.publishAttentionChanged()
	return &turingv1.DeleteToolCandidateResponse{}, nil
}

type validatedCandidate struct {
	name            string
	displayName     string
	description     string
	runtime         xtoolrt.Runtime
	inputSchemaJSON string
	sourceCode      string
	sourceSHA256    string
	declaredEnv     []string
	timeoutMS       int
	maxOutputBytes  int
	scanFindings    []xtoolrt.ScanFinding
}

func (s *Server) validateCandidateSpec(
	rawName, rawDisplay, rawDesc, rawRuntime, rawSchema, rawSource string,
	rawEnv []string,
	reqTimeoutMS, reqMaxOutputBytes int,
) (validatedCandidate, error) {
	name, err := xtoolrt.ValidateName(rawName)
	if err != nil {
		return validatedCandidate{}, err
	}
	displayName := strings.TrimSpace(rawDisplay)
	if displayName == "" {
		displayName = name
	}
	if len(displayName) > xtoolrt.MaxDisplayNameBytes || !utf8.ValidString(displayName) {
		return validatedCandidate{}, errors.New("display_name is invalid or too long")
	}
	description := strings.TrimSpace(rawDesc)
	if description == "" || len(description) > xtoolrt.MaxDescriptionBytes || !utf8.ValidString(description) {
		return validatedCandidate{}, errors.New("description is required and must be valid UTF-8 within bounds")
	}
	rt, err := xtoolrt.ValidateRuntime(rawRuntime)
	if err != nil {
		return validatedCandidate{}, err
	}
	if s.runner != nil && !s.runner.SupportsRuntime(rt) {
		return validatedCandidate{}, errors.New("runtime " + string(rt) + " is not installed on this host")
	}
	schemaJSON, err := xtoolrt.ValidateInputSchema(rawSchema)
	if err != nil {
		return validatedCandidate{}, err
	}
	if err := xtoolrt.ValidateSource(rawSource); err != nil {
		return validatedCandidate{}, err
	}
	declaredEnv, err := xtoolrt.ValidateDeclaredEnv(rawEnv)
	if err != nil {
		return validatedCandidate{}, err
	}
	timeoutMS, err := xtoolrt.ClampTimeoutMS(reqTimeoutMS, s.maxTimeoutMS())
	if err != nil {
		return validatedCandidate{}, err
	}
	maxOutputBytes, err := xtoolrt.ClampMaxOutputBytes(reqMaxOutputBytes, s.maxOutputBytes())
	if err != nil {
		return validatedCandidate{}, err
	}
	return validatedCandidate{
		name:            name,
		displayName:     displayName,
		description:     description,
		runtime:         rt,
		inputSchemaJSON: schemaJSON,
		sourceCode:      rawSource,
		sourceSHA256:    xtoolrt.SourceSHA256(rawSource),
		declaredEnv:     declaredEnv,
		timeoutMS:       timeoutMS,
		maxOutputBytes:  maxOutputBytes,
		scanFindings:    xtoolrt.ScanSource(rt, rawSource),
	}, nil
}

func mapCandidateError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrXToolCandidateNotFound):
		return status.Error(codes.NotFound, "tool candidate not found")
	case errors.Is(err, repository.ErrXToolRevisionNotFound):
		return status.Error(codes.NotFound, "tool candidate revision not found")
	case errors.Is(err, repository.ErrXToolCandidateNameTaken):
		return status.Error(codes.AlreadyExists, "a tool candidate with that name already exists")
	case errors.Is(err, repository.ErrXToolCandidateLimit):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, repository.ErrXToolHashMismatch):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrXToolNotApproved):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrXToolRollbackNoOp):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func runtimeStringFromProto(rt turingv1.XToolRuntime) string {
	switch rt {
	case turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH:
		return string(xtoolrt.RuntimePosixSh)
	case turingv1.XToolRuntime_XTOOL_RUNTIME_PYTHON3:
		return string(xtoolrt.RuntimePython3)
	default:
		return ""
	}
}

func runtimeToProto(rt string) turingv1.XToolRuntime {
	switch xtoolrt.Runtime(rt) {
	case xtoolrt.RuntimePosixSh:
		return turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH
	case xtoolrt.RuntimePython3:
		return turingv1.XToolRuntime_XTOOL_RUNTIME_PYTHON3
	default:
		return turingv1.XToolRuntime_XTOOL_RUNTIME_UNSPECIFIED
	}
}

func statusToProto(st string) turingv1.XToolCandidateStatus {
	switch st {
	case repository.XToolStatusPendingReview:
		return turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_PENDING_REVIEW
	case repository.XToolStatusApproved:
		return turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_APPROVED
	case repository.XToolStatusRejected:
		return turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_REJECTED
	default:
		return turingv1.XToolCandidateStatus_XTOOL_CANDIDATE_STATUS_UNSPECIFIED
	}
}

func originToProto(origin string) turingv1.XToolCandidateOrigin {
	switch origin {
	case repository.XToolOriginUser:
		return turingv1.XToolCandidateOrigin_XTOOL_CANDIDATE_ORIGIN_USER
	case repository.XToolOriginModel:
		return turingv1.XToolCandidateOrigin_XTOOL_CANDIDATE_ORIGIN_MODEL
	default:
		return turingv1.XToolCandidateOrigin_XTOOL_CANDIDATE_ORIGIN_UNSPECIFIED
	}
}

func scanSeverityToProto(sev xtoolrt.ScanSeverity) turingv1.XToolScanSeverity {
	switch sev {
	case xtoolrt.ScanSeverityInfo:
		return turingv1.XToolScanSeverity_XTOOL_SCAN_SEVERITY_INFO
	case xtoolrt.ScanSeverityWarning:
		return turingv1.XToolScanSeverity_XTOOL_SCAN_SEVERITY_WARNING
	case xtoolrt.ScanSeverityHigh:
		return turingv1.XToolScanSeverity_XTOOL_SCAN_SEVERITY_HIGH
	default:
		return turingv1.XToolScanSeverity_XTOOL_SCAN_SEVERITY_UNSPECIFIED
	}
}

func parseProtoTimestamp(raw string) *timestamppb.Timestamp {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil
	}
	return timestamppb.New(parsed.UTC())
}

func candidateToProto(c repository.XToolCandidate) *turingv1.ToolCandidate {
	findings := make([]*turingv1.XToolScanFinding, 0, len(c.ScanFindings))
	for _, f := range c.ScanFindings {
		findings = append(findings, &turingv1.XToolScanFinding{
			Severity: scanSeverityToProto(f.Severity),
			Code:     f.Code,
			Line:     int32(f.Line),
			Message:  f.Message,
		})
	}
	diff := ""
	if c.PreviousSourceCode != "" || c.SourceCode != "" {
		diff = approvalpreview.Diff(c.PreviousSourceCode, c.SourceCode)
	}
	out := &turingv1.ToolCandidate{
		CandidateId:          c.CandidateID,
		Name:                 c.Name,
		DisplayName:          c.DisplayName,
		Description:          c.Description,
		Runtime:              runtimeToProto(c.Runtime),
		InputSchemaJson:      c.InputSchemaJSON,
		SourceCode:           c.SourceCode,
		SourceSha256:         c.SourceSHA256,
		DeclaredEnv:          append([]string{}, c.DeclaredEnv...),
		TimeoutMs:            int32(c.TimeoutMS),
		MaxOutputBytes:       int32(c.MaxOutputBytes),
		ScanFindings:         findings,
		Status:               statusToProto(c.Status),
		Enabled:              c.Enabled,
		ApprovedSourceSha256: c.ApprovedSourceSHA256,
		RejectionReason:      c.RejectionReason,
		Origin:               originToProto(c.Origin),
		PreviousSourceCode:   c.PreviousSourceCode,
		PreviousSourceSha256: c.PreviousSourceSHA256,
		SourceDiff:           diff,
		CreatedAt:            parseProtoTimestamp(c.CreatedAt),
		UpdatedAt:            parseProtoTimestamp(c.UpdatedAt),
		RevisionCount:        int32(c.RevisionCount),
	}
	if c.LastTestSourceSHA256 != "" && xtoolrt.EqualSHA256(c.LastTestSourceSHA256, c.SourceSHA256) {
		summary := &turingv1.XToolTestSummary{
			SourceSha256:    c.LastTestSourceSHA256,
			Passed:          c.LastTestPassed,
			PassedCount:     int32(c.LastTestPassedCount),
			FailedCount:     int32(c.LastTestFailedCount),
			ExitCode:        int32(c.LastTestExitCode),
			DurationMs:      c.LastTestDurationMS,
			OutputPreview:   c.LastTestOutputPreview,
			SandboxMode:     c.LastTestSandboxMode,
			NetworkIsolated: c.LastTestNetworkIsolated,
		}
		if c.LastTestAt.Valid {
			summary.TestedAt = parseProtoTimestamp(c.LastTestAt.String)
		}
		out.LastTestSummary = summary
	}
	if c.ApprovedAt.Valid {
		out.ApprovedAt = parseProtoTimestamp(c.ApprovedAt.String)
	}
	if c.RejectedAt.Valid {
		out.RejectedAt = parseProtoTimestamp(c.RejectedAt.String)
	}
	if c.ProposedBySessionID.Valid {
		out.ProposedBySessionId = c.ProposedBySessionID.String
	}
	if c.ProposedByRunID.Valid {
		out.ProposedByRunId = c.ProposedByRunID.String
	}
	return out
}
