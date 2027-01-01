package approvals

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	turingv1.UnimplementedApprovalServiceServer
	repo                 *repository.Repository
	bus                  *events.Bus
	audit                *audit.Server
	notifier             Notifier
	runControl           RunControl
	jwtSecret            string
	approvalTTL          atomic.Int64
	previewBaseURL       string
	xtoolEnabled         func() bool
	xtoolNetworkIsolated func() bool
	xtoolSandboxMode     func() string
	xtoolMaxTimeoutMS    int
	xtoolMaxOutputBytes  int
}

type PublicServer struct {
	turingv1.UnimplementedApprovalServiceServer
	service *Server
}

type InternalServer struct {
	turingv1.UnimplementedApprovalServiceServer
	service *Server
}

type Notifier interface {
	NotifyApprovalUpdated(ctx context.Context, runID string, approvalID string, status string, approvalToken string) error
}

// RunControl is the part of the runtime an approval decision's consequences
// need. A decision that ends a delegated task can queue its parent's
// continuation, which no worker has ever held, so nothing else would dispatch
// it; and one that fails a turn stops the tasks it started, which their
// workers have to be told.
type RunControl interface {
	DispatchPending(context.Context) error
	CancelRun(ctx context.Context, runID string, reason string)
}

const (
	defaultApprovalTTL        = 65 * time.Second
	postCommitTimeout         = 5 * time.Second
	maxDecisionRationaleBytes = 4096
	maxAuditRationaleBytes    = 512
)

func New(repo *repository.Repository, bus *events.Bus, jwtSecret string, approvalTTLs ...time.Duration) *Server {
	approvalTTL := defaultApprovalTTL
	if len(approvalTTLs) > 0 && approvalTTLs[0] > 0 {
		approvalTTL = approvalTTLs[0]
	}
	server := &Server{repo: repo, bus: bus, audit: audit.New(repo), jwtSecret: jwtSecret}
	server.approvalTTL.Store(int64(approvalTTL))
	return server
}

// ApprovalTTL returns the live approval expiry duration.
func (s *Server) ApprovalTTL() time.Duration {
	if s == nil {
		return defaultApprovalTTL
	}
	if ttl := time.Duration(s.approvalTTL.Load()); ttl > 0 {
		return ttl
	}
	return defaultApprovalTTL
}

// SetApprovalTTL updates the approval expiry duration live for newly created
// approvals (OPS-002).
func (s *Server) SetApprovalTTL(ttl time.Duration) {
	if s == nil || ttl <= 0 {
		return
	}
	s.approvalTTL.Store(int64(ttl))
}

func NewPublicServer(service *Server) *PublicServer {
	return &PublicServer{service: service}
}

func NewInternalServer(service *Server) *InternalServer {
	return &InternalServer{service: service}
}

func (s *PublicServer) ApproveApproval(ctx context.Context, req *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return s.service.ApproveApproval(ctx, req)
}

func (s *PublicServer) DenyApproval(ctx context.Context, req *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return s.service.DenyApproval(ctx, req)
}

func (*PublicServer) GetApprovalForRuntime(context.Context, *turingv1.GetApprovalForRuntimeRequest) (*turingv1.RuntimeApprovalState, error) {
	return nil, status.Error(codes.PermissionDenied, "runtime approval method is internal")
}

func (*PublicServer) ConsumeApproval(context.Context, *turingv1.ConsumeApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "runtime approval method is internal")
}

func (*PublicServer) FinalizeSandboxArtifact(context.Context, *turingv1.FinalizeSandboxArtifactRequest) (*turingv1.FinalizeSandboxArtifactResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "sandbox artifact finalization is internal")
}

func (*PublicServer) CheckSessionCapability(context.Context, *turingv1.CheckSessionCapabilityRequest) (*turingv1.SessionCapabilityState, error) {
	return nil, status.Error(codes.PermissionDenied, "session capability checks are internal")
}

func (*InternalServer) ApproveApproval(context.Context, *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "human approval method is public")
}

func (*InternalServer) DenyApproval(context.Context, *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return nil, status.Error(codes.PermissionDenied, "human approval method is public")
}

func (s *InternalServer) GetApprovalForRuntime(ctx context.Context, req *turingv1.GetApprovalForRuntimeRequest) (*turingv1.RuntimeApprovalState, error) {
	return s.service.GetApprovalForRuntime(ctx, req)
}

func (s *InternalServer) ConsumeApproval(ctx context.Context, req *turingv1.ConsumeApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return s.service.ConsumeApproval(ctx, req)
}

func (s *InternalServer) FinalizeSandboxArtifact(ctx context.Context, req *turingv1.FinalizeSandboxArtifactRequest) (*turingv1.FinalizeSandboxArtifactResponse, error) {
	return s.service.FinalizeSandboxArtifact(ctx, req)
}

func (s *InternalServer) CheckSessionCapability(ctx context.Context, req *turingv1.CheckSessionCapabilityRequest) (*turingv1.SessionCapabilityState, error) {
	return s.service.CheckSessionCapability(ctx, req)
}

func (s *Server) SetNotifier(notifier Notifier) {
	s.notifier = notifier
}

func (s *Server) SetRunControl(runControl RunControl) {
	s.runControl = runControl
}

// SetXToolPreviewConfig wires the orchestrator's XTOOL-001 runtime enablement,
// verified network-isolation status, and ceiling bounds so TUR-021 approval
// previews disclose honest sandbox boundaries and fail closed while
// TURING_XTOOLS_ENABLED is off.
func (s *Server) SetXToolPreviewConfig(enabled func() bool, networkIsolated func() bool, sandboxMode func() string, maxTimeoutMS, maxOutputBytes int) {
	s.xtoolEnabled = enabled
	s.xtoolNetworkIsolated = networkIsolated
	s.xtoolSandboxMode = sandboxMode
	s.xtoolMaxTimeoutMS = maxTimeoutMS
	s.xtoolMaxOutputBytes = maxOutputBytes
}

// ConsumeApprovalForXTool enforces that a custom executable tool approval was
// reviewed via a READY TUR-021 preview bound to the exact approved
// source_sha256 before consuming the single-use approval.
func (s *Server) ConsumeApprovalForXTool(
	ctx context.Context,
	approvalID string,
	runID string,
	toolName string,
	expectedSourceSHA256 string,
	args map[string]any,
) error {
	if approvalID == "" {
		return status.Error(codes.FailedPrecondition, "approval is required for custom executable tool execution")
	}
	preview, err := s.repo.GetApprovalPreview(ctx, approvalID)
	if err != nil {
		return status.Error(codes.FailedPrecondition, "custom executable tool approval has no reviewed preview")
	}
	var snapshot approvalpreview.Snapshot
	if json.Unmarshal([]byte(preview.SnapshotJSON), &snapshot) != nil ||
		snapshot.State != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY ||
		snapshot.XTool == nil ||
		snapshot.XTool.ToolName != toolName ||
		!xtools.EqualSHA256(snapshot.XTool.SourceSha256, expectedSourceSHA256) {
		return status.Error(codes.FailedPrecondition, "custom executable tool approval preview does not match current tool revision")
	}
	currentNetIso := s.xtoolNetworkIsolated != nil && s.xtoolNetworkIsolated()
	currentSandboxMode := string(xtools.SandboxModeSubprocess)
	if s.xtoolSandboxMode != nil {
		if m := strings.TrimSpace(s.xtoolSandboxMode()); m != "" {
			currentSandboxMode = m
		}
	}
	snapshotMode := strings.TrimSpace(snapshot.XTool.SandboxMode)
	if snapshotMode == "" {
		snapshotMode = string(xtools.SandboxModeSubprocess)
	}
	if snapshot.XTool.NetworkDisabled != currentNetIso || snapshotMode != currentSandboxMode {
		return status.Error(codes.FailedPrecondition, "custom executable tool approval preview no longer matches active sandbox isolation mode")
	}
	return s.ConsumeApprovalForThirdParty(ctx, approvalID, runID, repository.XToolServerName, "", toolName, args)
}

// publishDelegation publishes what an approval decision did to delegation,
// tells the workers of any tasks it stopped, and dispatches a continuation it
// queued.
func (s *Server) publishDelegation(ctx context.Context, transition repository.ApprovalTerminalization) {
	for _, event := range transition.DelegationEvents {
		s.publishEvent(event)
	}
	if s.runControl == nil {
		return
	}
	for _, runID := range transition.StoppedTasks {
		s.runControl.CancelRun(context.WithoutCancel(ctx), runID, runoutcome.CodeParentRunEnded)
	}
	if transition.ContinuationRunID == "" {
		return
	}
	if err := s.runControl.DispatchPending(context.WithoutCancel(ctx)); err != nil {
		log.Printf("approvals: dispatch continuation %s: %v", transition.ContinuationRunID, err)
	}
}

// AuthorizeToolCallWithApproval atomically checks active run/session/version
// fencing, frozen tool selection, records the tool call + started event, and
// creates the approval + running->waiting_approval transition in one SQLite
// transaction (TUR-025). Post-commit side effects (bus publish, audit) run
// only after the transaction commits.
func (s *Server) AuthorizeToolCallWithApproval(ctx context.Context, input repository.ToolCallApprovalAuthInput) (repository.ToolCallApprovalAuthResult, error) {
	if input.ToolCall.RunID == "" || input.ToolCall.ToolCallID == "" || input.AgentID == "" || input.ToolName == "" {
		return repository.ToolCallApprovalAuthResult{}, status.Error(codes.InvalidArgument, "approval tool context is required")
	}
	if input.ExpiresAt == "" {
		input.ExpiresAt = repository.FormatTimestamp(approvalExpiry(time.Now(), s.ApprovalTTL()))
	}
	input.CheckToolSelection = true
	res, err := s.repo.AuthorizeToolCallWithApproval(ctx, input)
	if err != nil {
		if errors.Is(err, repository.ErrToolNotSelected) {
			return repository.ToolCallApprovalAuthResult{}, status.Error(codes.PermissionDenied, "tool is not selected for this run")
		}
		return repository.ToolCallApprovalAuthResult{}, err
	}
	for _, event := range res.Events {
		s.publishEvent(event)
	}
	if res.ApprovalCreated {
		_, _ = s.audit.RecordForExistingRun(ctx, res.Approval.RunID, "runtime", "", "approval.requested", res.Approval.ApprovalID, map[string]any{"toolName": res.Approval.ToolName})
	}
	return res, nil
}

func (s *Server) CreateApprovalForTool(ctx context.Context, runID string, toolCallID string, agentID string, toolName string, args map[string]any) (string, error) {
	if runID == "" || toolCallID == "" || agentID == "" || toolName == "" {
		return "", status.Error(codes.InvalidArgument, "approval tool context is required")
	}
	// Checked before an existing approval is returned too: a run that enforces
	// its frozen set holds no approval for a tool outside it.
	allowed, err := s.repo.RunAllowsToolCall(ctx, runID, toolCallID, toolName)
	if err != nil {
		return "", status.Error(codes.Internal, "read run tool selection failed")
	}
	if !allowed {
		return "", status.Error(codes.PermissionDenied, "tool is not selected for this run")
	}
	if existing, err := s.repo.GetApprovalByToolCall(ctx, runID, toolCallID); err == nil {
		return existing.ApprovalID, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	argsJSON, argsHash, err := canonicalArgs(args)
	if err != nil {
		return "", status.Error(codes.InvalidArgument, "tool args are not valid JSON")
	}
	approval, events, err := s.repo.CreateApprovalWithEvents(ctx, runID, toolCallID, agentID, toolName, argsJSON, argsHash, repository.FormatTimestamp(approvalExpiry(time.Now(), s.ApprovalTTL())))
	if err != nil {
		return "", err
	}
	if len(events) > 0 {
		for _, event := range events {
			s.publishEvent(event)
		}
		_, _ = s.audit.RecordForExistingRun(ctx, approval.RunID, "runtime", "", "approval.requested", approval.ApprovalID, map[string]any{"toolName": approval.ToolName})
	}
	return approval.ApprovalID, nil
}

func (s *Server) ApproveApproval(ctx context.Context, req *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error) {
	if req == nil || req.ApprovalId == "" {
		return nil, status.Error(codes.InvalidArgument, "approval_id is required")
	}
	if err := validateDecisionRationale("comment", req.Comment); err != nil {
		return nil, err
	}
	approval, err := s.repo.GetApproval(ctx, req.ApprovalId)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	if (approval.Status == "pending" || approval.Status == "approved") && expired(approval.ExpiresAt) {
		if _, err := s.expireApproval(ctx, approval.ApprovalID); err != nil {
			return nil, mapApprovalError(err)
		}
		return nil, status.Error(codes.FailedPrecondition, "approval expired")
	}
	if req.PreviewHash == "" || req.ArgsHash == "" {
		return nil, status.Error(codes.FailedPrecondition, "review details and send preview_hash and args_hash; older clients cannot approve")
	}
	details, err := s.GetApprovalDetails(ctx, &turingv1.GetApprovalDetailsRequest{ApprovalId: req.ApprovalId})
	if err != nil {
		return nil, err
	}
	validDecision := details.CanApprove || (details.Status == turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED &&
		(details.PreviewState == turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY || details.PreviewState == turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_UNSUPPORTED))
	if details.PreviewHash != req.PreviewHash || details.ArgsHash != req.ArgsHash || !validDecision {
		return nil, status.Error(codes.FailedPrecondition, "preview changed or unavailable; review a refreshed pending preview")
	}
	approval, err = s.repo.GetApproval(ctx, req.ApprovalId)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	if approval.Status != "pending" {
		if approval.Status == "approved" {
			if expired(approval.ExpiresAt) {
				if _, err := s.expireApproval(ctx, req.ApprovalId); err != nil {
					return nil, mapApprovalError(err)
				}
				return nil, status.Error(codes.FailedPrecondition, "approval expired")
			}
			return &turingv1.ApprovalResponse{ApprovalId: approval.ApprovalID, Status: turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED}, nil
		}
		return nil, status.Error(codes.FailedPrecondition, "approval is not pending")
	}
	if expired(approval.ExpiresAt) {
		if _, err := s.expireApproval(ctx, req.ApprovalId); err != nil {
			return nil, mapApprovalError(err)
		}
		return nil, status.Error(codes.FailedPrecondition, "approval expired")
	}
	scope, err := s.repo.GetApprovalPreviewContext(ctx, approval.ApprovalID)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	token, err := s.signApprovalToken(approval, previewBinding(details, scope.Generation))
	if err != nil {
		return nil, err
	}
	transition, err := s.repo.ApproveApprovalWithEvent(
		ctx,
		req.ApprovalId,
		token,
		sql.NullString{String: req.Comment, Valid: true},
		"",
		req.PreviewHash,
	)
	if errors.Is(err, repository.ErrApprovalExpired) {
		if _, expireErr := s.expireApproval(ctx, req.ApprovalId); expireErr != nil {
			return nil, mapApprovalError(expireErr)
		}
		return nil, status.Error(codes.FailedPrecondition, "approval expired")
	}
	if err != nil {
		return nil, mapApprovalError(err)
	}
	approved := transition.Approval
	actorType, actorID := auth.ActorFromContext(ctx)
	s.runChangedApprovalPostCommitEffectsWithActor(transition, actorType, actorID)
	return &turingv1.ApprovalResponse{ApprovalId: approved.ApprovalID, Status: turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED}, nil
}

func (s *Server) runChangedApprovalPostCommitEffects(transition repository.ApprovalTerminalization) {
	s.runChangedApprovalPostCommitEffectsWithActor(transition, "client", "")
}

func (s *Server) runChangedApprovalPostCommitEffectsWithActor(transition repository.ApprovalTerminalization, actorType string, actorID string) {
	if !transition.Changed {
		return
	}
	approved := transition.Approval
	if transition.ApprovalEvent.EventID != "" {
		s.publishEvent(transition.ApprovalEvent)
	}
	for _, event := range transition.DelegationEvents {
		s.publishEvent(event)
	}
	s.finishPostCommitWithActor(approved, actorType, actorID, "approval.approved", "approved", approved.ApprovalToken)
}

func (s *Server) DenyApproval(ctx context.Context, req *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error) {
	if req == nil || req.ApprovalId == "" {
		return nil, status.Error(codes.InvalidArgument, "approval_id is required")
	}
	if err := validateDecisionRationale("reason", req.Reason); err != nil {
		return nil, err
	}
	transition, err := s.repo.DenyApprovalWithEvent(
		ctx,
		req.ApprovalId,
		sql.NullString{String: req.Reason, Valid: true},
		"",
	)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	denied := transition.Approval
	if !transition.Changed {
		return &turingv1.ApprovalResponse{ApprovalId: denied.ApprovalID, Status: turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED}, nil
	}
	if transition.ApprovalEvent.EventID != "" {
		s.publishEvent(transition.ApprovalEvent)
	}
	if transition.ToolEvent.EventID != "" {
		s.publishEvent(transition.ToolEvent)
	}
	if transition.RunFailedEvent.EventID != "" {
		s.publishEvent(transition.RunFailedEvent)
	}
	s.publishDelegation(ctx, transition)
	if denied.Status == "expired" {
		s.finishPostCommit(denied, "system", "approval.expired", "expired", "")
		return nil, status.Error(codes.FailedPrecondition, "approval expired")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	s.finishPostCommitWithActor(denied, actorType, actorID, "approval.denied", "denied", "")
	return &turingv1.ApprovalResponse{ApprovalId: denied.ApprovalID, Status: turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED}, nil
}

func (s *Server) GetApprovalForRuntime(ctx context.Context, req *turingv1.GetApprovalForRuntimeRequest) (*turingv1.RuntimeApprovalState, error) {
	if req == nil || req.ApprovalId == "" {
		return nil, status.Error(codes.InvalidArgument, "approval_id is required")
	}
	approval, err := s.repo.GetApproval(ctx, req.ApprovalId)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	if (approval.Status == "pending" || approval.Status == "approved") && expired(approval.ExpiresAt) {
		approval, err = s.expireApproval(ctx, req.ApprovalId)
		if err != nil {
			if isPostCommitExpirationError(err) {
				return nil, err
			}
			approval, err = recoverExpirationConflict(ctx, err, func(ctx context.Context) (repository.ApprovalRecord, error) {
				return s.repo.GetApproval(ctx, req.ApprovalId)
			})
			if err != nil {
				return nil, mapApprovalError(err)
			}
		}
	}
	return &turingv1.RuntimeApprovalState{
		ApprovalId:    approval.ApprovalID,
		Status:        mapApprovalStatus(approval.Status),
		ApprovalToken: approval.ApprovalToken,
	}, nil
}

func recoverExpirationConflict(
	ctx context.Context,
	expirationErr error,
	getCurrent func(context.Context) (repository.ApprovalRecord, error),
) (repository.ApprovalRecord, error) {
	current, currentErr := getCurrent(ctx)
	if currentErr != nil {
		return repository.ApprovalRecord{}, currentErr
	}
	if current.Status == "pending" || current.Status == "approved" {
		return repository.ApprovalRecord{}, expirationErr
	}
	return current, nil
}

type postCommitExpirationError struct {
	err error
}

func (e *postCommitExpirationError) Error() string {
	return e.err.Error()
}

func (e *postCommitExpirationError) Unwrap() error {
	return e.err
}

func isPostCommitExpirationError(err error) bool {
	var postCommitErr *postCommitExpirationError
	return errors.As(err, &postCommitErr)
}

func (s *Server) expireApproval(ctx context.Context, approvalID string) (repository.ApprovalRecord, error) {
	transition, err := s.repo.ExpireApprovalWithEvent(ctx, approvalID, "")
	if err != nil {
		return repository.ApprovalRecord{}, err
	}
	expiredApproval := transition.Approval
	if !transition.Changed {
		return expiredApproval, nil
	}
	if transition.ApprovalEvent.EventID != "" {
		s.publishEvent(transition.ApprovalEvent)
	}
	if transition.ToolEvent.EventID != "" {
		s.publishEvent(transition.ToolEvent)
	}
	if transition.RunFailedEvent.EventID != "" {
		s.publishEvent(transition.RunFailedEvent)
	}
	s.publishDelegation(ctx, transition)
	s.finishPostCommit(expiredApproval, "system", "approval.expired", "expired", "")
	return expiredApproval, nil
}

// ExpireDueApprovals expires pending or approved approvals whose deadline has
// passed so waiting runs do not depend on worker 1-second polling to observe
// expiry (TUR-012 / TUR-024). Registered on the maintenance loop.
func (s *Server) ExpireDueApprovals(ctx context.Context) error {
	ids, err := s.repo.ListExpiredApprovalIDs(ctx, time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := s.expireApproval(ctx, id); err != nil {
			// Concurrent approval/cancellation/consumption is benign.
			if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not pending") || strings.Contains(err.Error(), "not found for approval") {
				continue
			}
			log.Printf("expire due approval %s: %v", id, err)
		}
	}
	return nil
}

func (s *Server) finishPostCommit(approval repository.ApprovalRecord, actorType string, action string, approvalStatus string, approvalToken string) {
	s.finishPostCommitWithActor(approval, actorType, "", action, approvalStatus, approvalToken)
}

func (s *Server) finishPostCommitWithActor(approval repository.ApprovalRecord, actorType string, actorID string, action string, approvalStatus string, approvalToken string) {
	auditCtx, cancelAudit := context.WithTimeout(context.Background(), postCommitTimeout)
	if _, err := s.audit.RecordForExistingRun(auditCtx, approval.RunID, actorType, actorID, action, approval.ApprovalID, approvalAuditPayload(approval, action)); err != nil {
		log.Printf("record %s audit for %s: %v", action, approval.ApprovalID, err)
	}
	cancelAudit()
	s.notifyPostCommit(approval, approvalStatus, approvalToken)
}

func validateDecisionRationale(fieldName string, value string) error {
	if !utf8.ValidString(value) {
		return status.Errorf(codes.InvalidArgument, "%s must be valid UTF-8", fieldName)
	}
	if len(value) > maxDecisionRationaleBytes {
		return status.Errorf(codes.InvalidArgument, "%s must be at most %d bytes", fieldName, maxDecisionRationaleBytes)
	}
	return nil
}

func approvalAuditPayload(approval repository.ApprovalRecord, action string) map[string]any {
	payload := map[string]any{"toolName": approval.ToolName}
	switch action {
	case "approval.approved":
		if approval.ApprovalComment.Valid {
			comment, truncated := boundedAuditRationale(approval.ApprovalComment.String)
			payload["comment"] = comment
			if truncated {
				payload["commentTruncated"] = true
			}
		}
	case "approval.denied":
		if approval.DenialReason.Valid {
			reason, truncated := boundedAuditRationale(approval.DenialReason.String)
			payload["reason"] = reason
			if truncated {
				payload["reasonTruncated"] = true
			}
		}
	}
	return payload
}

func boundedAuditRationale(value string) (string, bool) {
	if len(value) <= maxAuditRationaleBytes {
		return value, false
	}
	prefix := value[:maxAuditRationaleBytes-3]
	for !utf8.ValidString(prefix) {
		prefix = prefix[:len(prefix)-1]
	}
	return prefix + "...", true
}

func (s *Server) notifyPostCommit(approval repository.ApprovalRecord, approvalStatus string, approvalToken string) {
	if s.notifier == nil {
		return
	}
	notifyCtx, cancelNotify := context.WithTimeout(context.Background(), postCommitTimeout)
	if err := s.notifier.NotifyApprovalUpdated(notifyCtx, approval.RunID, approval.ApprovalID, approvalStatus, approvalToken); err != nil {
		log.Printf("notify %s approval %s: %v", approvalStatus, approval.ApprovalID, err)
	}
	cancelNotify()
}

// errAutomationGrantRevoked is how GrantUnattendedApproval refuses a grant the
// owner has withdrawn. It answers as a gRPC PermissionDenied like the other
// refusals, and also matches repository.ErrAutomationGrantRevoked under
// errors.Is, which is what lets the runtime fail the run as
// automation_grant_revoked rather than the generic automation_approval_failed.
var errAutomationGrantRevoked error = unattendedRefusal{repository.ErrAutomationGrantRevoked}

// errUnattendedRepeatBlocked is how GrantUnattendedApproval refuses a call the
// run already spent an approval on. It matches
// repository.ErrUnattendedRepeatBlocked under errors.Is, so the runtime fails
// the run as unattended_repeat_blocked.
var errUnattendedRepeatBlocked error = unattendedRefusal{repository.ErrUnattendedRepeatBlocked}

// unattendedRefusal is a refusal the runtime fails an automation's run with
// under its own code: a gRPC PermissionDenied that still unwraps to the
// repository error naming it.
type unattendedRefusal struct{ cause error }

func (r unattendedRefusal) Error() string {
	return r.cause.Error()
}

func (r unattendedRefusal) GRPCStatus() *status.Status {
	return status.New(codes.PermissionDenied, r.cause.Error())
}

func (r unattendedRefusal) Unwrap() error {
	return r.cause
}

// unattendedGrantError maps the repository's refusals of an unattended grant
// to what GrantUnattendedApproval reports; anything else is an approval error
// like any other.
func unattendedGrantError(err error) error {
	switch {
	case errors.Is(err, repository.ErrAutomationGrantRevoked):
		return errAutomationGrantRevoked
	case errors.Is(err, repository.ErrUnattendedRepeatBlocked):
		return errUnattendedRepeatBlocked
	case errors.Is(err, repository.ErrAutomationToolNotAllowlisted):
		return status.Error(codes.PermissionDenied, "tool is not on the automation's allowlist")
	case errors.Is(err, repository.ErrRunNotUnattended):
		return status.Error(codes.PermissionDenied, "run was not started by an automation")
	case errors.Is(err, repository.ErrUnattendedApprovalUnrecorded):
		return status.Error(codes.Internal, "unattended approval could not be recorded")
	}
	return mapApprovalError(err)
}

// GrantUnattendedApproval approves a pending approval on the strength of an
// automation's allowlist rather than a person deciding in the moment.
//
// It deliberately takes the SAME path a human approval takes:
// signApprovalToken mints the same short-lived HS256 token carrying the same
// tool and args_hash, and ApproveUnattendedApprovalWithEvent performs
// ApproveApprovalWithEvent's own pending -> approved transition and emits the
// same lifecycle event. mcp-files
// verifies and consumes it exactly as before, so the token remains single-use
// and bound to these arguments. What is weakened is who decided and when —
// not what a decision is worth, and not the token.
//
// serverName and toolName are the pair the policy lookup just used, passed in
// rather than parsed back out of the approval, so the check here is against
// the same identity the decision was made about.
//
// The grant itself is re-read from storage rather than accepted from the
// caller. That is what makes this the last gate: a caller cannot widen an
// automation's permissions by handing in an allowlist of its own, and a run
// that is not an automation's has no grant to find, so it cannot be approved
// through this door at all.
//
// It is read twice. Once up front, against the automation as it stands, so a
// grant the owner has already withdrawn costs no preview I/O; and again in
// the transaction that flips the approval (ApproveUnattendedApprovalWithEvent),
// which is the check that binds: a revocation landing during the preview
// refresh or the signing still refuses it. Either refusal for a withdrawn
// grant is an error matching repository.ErrAutomationGrantRevoked, which the
// runtime turns into the run's automation_grant_revoked failure. That
// transaction also refuses a call the run already spent an approval on,
// with an error matching repository.ErrUnattendedRepeatBlocked, which the
// runtime turns into unattended_repeat_blocked.
func (s *Server) GrantUnattendedApproval(ctx context.Context, approvalID string, serverName string, toolName string) error {
	if approvalID == "" {
		return status.Error(codes.InvalidArgument, "approval_id is required")
	}
	approval, err := s.repo.GetApproval(ctx, approvalID)
	if err != nil {
		return mapApprovalError(err)
	}
	state, unattended, err := s.repo.GetUnattendedGrantState(ctx, approval.RunID, serverName, toolName)
	if err != nil {
		return status.Error(codes.Internal, "read automation grant failed")
	}
	if !unattended {
		return unattendedGrantError(repository.ErrRunNotUnattended)
	}
	if err := state.Check(serverName, toolName); err != nil {
		return unattendedGrantError(err)
	}
	if approval.ToolName != toolName || approval.ServerName != serverName {
		return status.Error(codes.FailedPrecondition, "approval does not match the tool being allowed")
	}
	if approval.Status == "approved" {
		return nil
	}
	if approval.Status != "pending" {
		return status.Error(codes.FailedPrecondition, "approval is not pending")
	}
	if expired(approval.ExpiresAt) {
		if _, expireErr := s.expireApproval(ctx, approvalID); expireErr != nil {
			return mapApprovalError(expireErr)
		}
		return status.Error(codes.FailedPrecondition, "approval expired")
	}
	// Unattended authorization remains an allowlist grant, not human review.
	// It must nevertheless prepare and bind the exact same write precondition.
	details, err := s.GetApprovalDetails(ctx, &turingv1.GetApprovalDetailsRequest{ApprovalId: approvalID, RefreshPreview: true})
	if err != nil {
		return status.Error(codes.Internal, "unattended approval context unavailable")
	}
	if !details.CanApprove {
		return status.Error(codes.FailedPrecondition, "unattended mutation preview unavailable")
	}
	scope, err := s.repo.GetApprovalPreviewContext(ctx, approvalID)
	if err != nil {
		return mapApprovalError(err)
	}
	token, err := s.signApprovalToken(approval, previewBinding(details, scope.Generation))
	if err != nil {
		return err
	}
	// The automation's approval.approved audit row is written inside this
	// commit, not before it. That row is the only witness that nobody was
	// asked, so an unrecordable grant is still not granted — the transaction
	// rolls back — and a grant the commit refuses, a revocation included,
	// leaves no row claiming an approval that never happened.
	committed, err := s.repo.ApproveUnattendedApprovalWithEvent(ctx, approvalID, token, details.PreviewHash)
	switch {
	case errors.Is(err, repository.ErrApprovalExpired):
		if _, expireErr := s.expireApproval(ctx, approvalID); expireErr != nil {
			return mapApprovalError(expireErr)
		}
		return status.Error(codes.FailedPrecondition, "approval expired")
	case err != nil:
		return unattendedGrantError(err)
	}
	// Already approved by a grant that raced this one: that grant wrote the
	// audit row, the notice and the notification, and this one wrote nothing.
	if !committed.Changed {
		return nil
	}
	grant := state.Grant
	approved := committed.Approval
	if committed.ApprovalEvent.EventID != "" {
		s.publishEvent(committed.ApprovalEvent)
	}
	// The approval event itself is byte-identical to a person's, so without
	// this the conversation shows an approval card appearing and resolving
	// with nothing to say nobody was asked. The audit row records it too, and
	// is now readable through the redacted audit API — but that is an
	// operator-grade query surface, not something a person reading this
	// conversation will go looking at. This notice is the in-conversation
	// surface, and the only place the user sees it in context.
	notice, err := s.repo.AppendRunNotice(ctx, approved.RunID, fmt.Sprintf(
		"Approved automatically: %s is on %q's allowlist, so nobody was asked.",
		approved.ToolName, grant.AutomationName), map[string]any{
		"unattended":     true,
		"automationId":   grant.AutomationID,
		"automationName": grant.AutomationName,
		"toolName":       approved.ToolName,
	})
	if err != nil {
		log.Printf("record unattended approval notice for %s: %v", approved.ApprovalID, err)
	} else {
		s.publishEvent(notice)
	}
	s.notifyPostCommit(approved, "approved", approved.ApprovalToken)
	return nil
}

func (s *Server) ConsumeApproval(ctx context.Context, req *turingv1.ConsumeApprovalRequest) (*turingv1.ApprovalResponse, error) {
	if req == nil || req.ApprovalId == "" {
		return nil, status.Error(codes.InvalidArgument, "approval_id is required")
	}
	approval, err := s.repo.GetApproval(ctx, req.ApprovalId)
	if err != nil {
		return nil, mapApprovalError(err)
	}
	var artifact repository.SandboxArtifact
	reservedHere := false
	if strings.HasPrefix(approval.ToolName, "files.") {
		p, err := s.repo.GetApprovalPreview(ctx, approval.ApprovalID)
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "file approval has no reviewed precondition")
		}
		var snapshot approvalpreview.Snapshot
		if json.Unmarshal([]byte(p.SnapshotJSON), &snapshot) != nil ||
			snapshot.State != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY ||
			snapshot.File == nil || snapshot.File.PhysicalPath != req.PhysicalPath {
			return nil, status.Error(codes.FailedPrecondition, "file approval target differs from preview")
		}
		// Reserved before a file approval is spent, because the reservation is
		// the only step that can still refuse. Other approval-gated tools have
		// no sandbox artifact to reserve.
		artifact, reservedHere, err = s.reserveArtifactForConsume(ctx, approval, req.GetProvenanceToken(), req.GetPhysicalPath())
		if err != nil {
			return nil, err
		}
	}
	transition, err := s.repo.ConsumeApprovalWithEvent(ctx, req.ApprovalId, "")
	if errors.Is(err, repository.ErrApprovalExpired) {
		s.releaseReservationAfterFailedConsume(ctx, artifact, reservedHere)
		expiredApproval := transition.Approval
		if transition.ApprovalEvent.EventID != "" {
			s.publishEvent(transition.ApprovalEvent)
		}
		if transition.ToolEvent.EventID != "" {
			s.publishEvent(transition.ToolEvent)
		}
		if transition.RunFailedEvent.EventID != "" {
			s.publishEvent(transition.RunFailedEvent)
		}
		s.publishDelegation(ctx, transition)
		s.finishPostCommit(expiredApproval, "system", "approval.expired", "expired", "")
		return nil, status.Error(codes.FailedPrecondition, "approval expired")
	}
	if err != nil {
		if errors.Is(err, repository.ErrApprovalAlreadyConsumed) &&
			artifact.ArtifactID != "" &&
			!reservedHere {
			return &turingv1.ApprovalResponse{
				ApprovalId: approval.ApprovalID,
				Status:     turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED,
				Reservation: &turingv1.SandboxArtifactReservation{
					ArtifactId:         artifact.ArtifactID,
					PhysicalPath:       artifact.PhysicalPath,
					Policy:             artifact.Policy,
					DeletionGeneration: artifact.DeletionGeneration,
				},
			}, nil
		}
		s.releaseReservationAfterFailedConsume(ctx, artifact, reservedHere)
		return nil, mapApprovalError(err)
	}
	consumed := transition.Approval
	if transition.ApprovalEvent.EventID != "" {
		s.publishEvent(transition.ApprovalEvent)
	}
	_, _ = s.audit.RecordForExistingRun(ctx, consumed.RunID, "mcp", "", "approval.consumed", consumed.ApprovalID, map[string]any{"toolName": consumed.ToolName})
	return &turingv1.ApprovalResponse{
		ApprovalId: consumed.ApprovalID,
		Status:     turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED,
		Reservation: &turingv1.SandboxArtifactReservation{
			ArtifactId:         artifact.ArtifactID,
			PhysicalPath:       artifact.PhysicalPath,
			Policy:             artifact.Policy,
			DeletionGeneration: artifact.DeletionGeneration,
		},
	}, nil
}

// ConsumeApprovalForThirdParty enforces the cooperative approval invariant at
// the caller when the destination server cannot verify or consume Turing's JWT.
// The guarantee is intentionally narrower than mcp-files: it holds because the
// orchestrator is the only component with the registered endpoint and bearer.
//
// serverID is the caller's own current, live-resolved server identity —
// mcpregistry.CallTool passes the mcp_servers.id it just re-read the
// server row by (never a cached/earlier value), and the integrations
// package passes "" (it has no mcp_servers row at all; see
// repository.recordToolCallBeforeTx). It must equal approval.MCPServerID
// (the id the underlying tool_calls row was actually bound to at insert
// time — see ApprovalRecord's own doc comment) exactly, in addition to
// the existing run/name/tool/args match: a server name can be reused
// after its original row is deleted (DeleteMcpServer) and a different
// server registered under that same name, and comparing names alone
// would let an approval created and approved against the *original*
// server still be silently consumed against the *new* one. Comparing
// this immutable id instead closes that gap — including the case where
// approval.MCPServerID is empty (either a legacy tool_calls row that
// predates this column and could never be backfilled to a specific
// current server — see schema/0018_mcp_approval_identity.sql — or one
// whose original server has since been deleted, which ON DELETE SET
// NULL leaves in the identical state): an empty binding can only ever
// equal a caller-supplied serverID that is itself empty (the
// integrations/skills pseudo-server path), so a live third-party call
// naming any real, currently-resolved server id is refused rather than
// silently allowed to consume an approval nothing can actually vouch for
// anymore.
func (s *Server) ConsumeApprovalForThirdParty(
	ctx context.Context,
	approvalID string,
	runID string,
	serverName string,
	serverID string,
	toolName string,
	args map[string]any,
) error {
	if approvalID == "" {
		return status.Error(codes.FailedPrecondition, "approval is required")
	}
	approval, err := s.repo.GetApproval(ctx, approvalID)
	if err != nil {
		return mapApprovalError(err)
	}
	_, argsHash, err := canonicalArgs(args)
	if err != nil {
		return status.Error(codes.InvalidArgument, "tool args are not valid JSON")
	}
	if approval.RunID != runID ||
		approval.ServerName != serverName ||
		approval.MCPServerID != serverID ||
		approval.ToolName != toolName ||
		approval.ArgsHash != argsHash {
		return status.Error(codes.FailedPrecondition, "approval does not match this tool call")
	}
	transition, err := s.repo.ConsumeApprovalWithEvent(ctx, approvalID, "")
	if errors.Is(err, repository.ErrApprovalExpired) {
		if transition.ApprovalEvent.EventID != "" {
			s.publishEvent(transition.ApprovalEvent)
		}
		if transition.ToolEvent.EventID != "" {
			s.publishEvent(transition.ToolEvent)
		}
		if transition.RunFailedEvent.EventID != "" {
			s.publishEvent(transition.RunFailedEvent)
		}
		s.publishDelegation(ctx, transition)
		s.finishPostCommit(transition.Approval, "system", "approval.expired", "expired", "")
		return status.Error(codes.FailedPrecondition, "approval expired")
	}
	if err != nil {
		return mapApprovalError(err)
	}
	if transition.ApprovalEvent.EventID != "" {
		s.publishEvent(transition.ApprovalEvent)
	}
	_, _ = s.audit.RecordForExistingRun(
		ctx,
		transition.Approval.RunID,
		"mcp",
		"",
		"approval.consumed",
		transition.Approval.ApprovalID,
		map[string]any{"toolName": transition.Approval.ToolName},
	)
	return nil
}

func canonicalArgs(args map[string]any) (string, string, error) {
	data, err := safejson.MarshalCanonical(args)
	if err != nil {
		return "", "", err
	}
	hash := sha256.Sum256(data)
	return string(data), "sha256:" + fmt.Sprintf("%x", hash[:]), nil
}

// ArgumentsHash is the hash an approval is bound to. A caller that records a
// tool call's arguments for later comparison uses it so the two can never
// disagree about what "the same arguments" means.
func ArgumentsHash(args map[string]any) (string, error) {
	_, hash, err := canonicalArgs(args)
	return hash, err
}

func expired(expiresAt string) bool {
	deadline, err := time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil {
		return true
	}
	return !deadline.After(time.Now())
}

func approvalExpiry(start time.Time, ttl time.Duration) time.Time {
	expiresAt := start.Add(ttl)
	if expiresAt.Nanosecond() != 0 {
		return expiresAt.Truncate(time.Second).Add(time.Second)
	}
	return expiresAt
}

func (s *Server) signApprovalToken(approval repository.ApprovalRecord, bindings ...approvalpreview.Binding) (string, error) {
	if s.jwtSecret == "" {
		return "", status.Error(codes.FailedPrecondition, "approval signing is not configured")
	}
	now := time.Now()
	expiresAt, err := time.Parse(time.RFC3339Nano, approval.ExpiresAt)
	if err != nil {
		return "", fmt.Errorf("parse approval expiry: %w", err)
	}
	header := map[string]any{"alg": "HS256", "typ": "JWT"}
	payload := map[string]any{
		"iss":       "turing.orchestrator",
		"sub":       approval.AgentID,
		"aud":       "mcp-files",
		"jti":       approval.ApprovalID,
		"iat":       now.Unix(),
		"exp":       expiresAt.Unix(),
		"tool":      approval.ToolName,
		"args_hash": approval.ArgsHash,
	}
	if len(bindings) > 0 {
		raw, _ := json.Marshal(bindings[0])
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			return "", err
		}
		for k, v := range fields {
			payload[k] = v
		}
	}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(payloadJSON)
	mac := hmac.New(sha256.New, []byte(s.jwtSecret))
	_, _ = mac.Write([]byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (s *Server) publishEvent(event repository.Event) {
	if s.bus == nil {
		return
	}
	runID := ""
	if event.RunID.Valid {
		runID = event.RunID.String
	}
	s.bus.Publish(events.Event{
		EventID:     event.EventID,
		SessionID:   event.SessionID,
		RunID:       runID,
		TraceID:     event.TraceID,
		Sequence:    event.Sequence,
		Type:        event.Type,
		CreatedAt:   event.CreatedAt,
		PayloadJSON: event.PayloadJSON,
	})
}

func mapApprovalError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return status.Error(codes.NotFound, "approval not found")
	}
	if errors.Is(err, repository.ErrApprovalAlreadyConsumed) {
		return status.Error(codes.FailedPrecondition, "approval already consumed")
	}
	if errors.Is(err, repository.ErrToolAuthorizationFenced) ||
		errors.Is(err, repository.ErrSessionDeleting) ||
		errors.Is(err, repository.ErrRunNotActive) ||
		errors.Is(err, repository.ErrRunTransitionConflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	if strings.Contains(err.Error(), "not pending") || strings.Contains(err.Error(), "not approved") || strings.Contains(err.Error(), "not waiting") || strings.Contains(err.Error(), "not found for approval") {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	return err
}

func mapApprovalStatus(value string) turingv1.ApprovalStatus {
	switch value {
	case "pending":
		return turingv1.ApprovalStatus_APPROVAL_STATUS_PENDING
	case "approved":
		return turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED
	case "denied":
		return turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED
	case "expired":
		return turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED
	case "consumed":
		return turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED
	default:
		return turingv1.ApprovalStatus_APPROVAL_STATUS_UNSPECIFIED
	}
}
