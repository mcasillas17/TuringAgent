package memory

import (
	"context"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetMemoryAutoExtractEnabled toggles opt-in strictly local post-run candidate
// extraction from user-authored chat turns (MEM-009).
func (s *Server) SetMemoryAutoExtractEnabled(ctx context.Context, req *turingv1.SetMemoryAutoExtractEnabledRequest) (*turingv1.MemorySettings, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	changed, err := s.repo.SetMemoryAutoExtractEnabled(ctx, req.GetEnabled())
	if err != nil {
		return nil, memoryError(err, "write memory auto-extract setting failed")
	}
	if changed {
		s.record(ctx, "memory.auto_extract.changed", ServerName, map[string]any{"enabled": req.GetEnabled()})
	}
	return s.settings(ctx)
}

// ListMemoryNoteRevisions returns the immutable revision and supersession
// timeline for one belief note (MEM-010), newest revision first.
func (s *Server) ListMemoryNoteRevisions(ctx context.Context, req *turingv1.ListMemoryNoteRevisionsRequest) (*turingv1.ListMemoryNoteRevisionsResponse, error) {
	if req == nil || strings.TrimSpace(req.GetNoteId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "note_id is required")
	}
	revisions, currentRevisionID, err := s.repo.ListMemoryNoteRevisions(ctx, req.GetNoteId(), int(req.GetLimit()))
	if err != nil {
		return nil, memoryError(err, "list memory note revisions failed")
	}
	sessionIDs := make([]string, 0)
	for _, rev := range revisions {
		for _, ev := range rev.Evidence {
			sessionIDs = append(sessionIDs, ev.SessionID)
		}
	}
	resolved, err := s.repo.ResolveMemoryProvenanceSessions(ctx, sessionIDs)
	if err != nil {
		return nil, memoryError(err, "resolve revision provenance failed")
	}
	out := make([]*turingv1.MemoryNoteRevision, 0, len(revisions))
	for _, rev := range revisions {
		out = append(out, noteRevisionProto(rev, resolved))
	}
	return &turingv1.ListMemoryNoteRevisionsResponse{
		Revisions:         out,
		CurrentRevisionId: currentRevisionID,
	}, nil
}

// SupersedeMemoryNote records a new immutable revision replacing an active
// belief's prose (optionally consuming a pending contradiction/update
// candidate and/or superseding another active belief).
func (s *Server) SupersedeMemoryNote(ctx context.Context, req *turingv1.SupersedeMemoryNoteRequest) (*turingv1.SupersedeMemoryNoteResponse, error) {
	if req == nil || strings.TrimSpace(req.GetNoteId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "note_id is required")
	}
	if strings.TrimSpace(req.GetExpectedContentHash()) == "" {
		return nil, status.Error(codes.InvalidArgument, "expected_content_hash is required")
	}
	note, rev, err := s.repo.SupersedeMemoryNote(ctx, repository.SupersedeMemoryNoteInput{
		NoteID:                req.GetNoteId(),
		ExpectedContentHash:   req.GetExpectedContentHash(),
		NewContent:            req.GetNewContent(),
		Reason:                req.GetReason(),
		CandidateID:           req.GetCandidateId(),
		ExpectedCandidateHash: req.GetExpectedCandidateHash(),
		SupersedesNoteID:      req.GetSupersedesNoteId(),
	})
	if err != nil {
		return nil, memoryError(err, "supersede memory note failed")
	}
	return &turingv1.SupersedeMemoryNoteResponse{
		Note:     s.indexedNoteProto(ctx, note),
		Revision: s.singleRevisionProto(ctx, rev),
	}, nil
}

// RevertMemoryNoteRevision restores a belief to an earlier immutable revision
// by appending a new 'reverted' revision without rewriting history.
func (s *Server) RevertMemoryNoteRevision(ctx context.Context, req *turingv1.RevertMemoryNoteRevisionRequest) (*turingv1.RevertMemoryNoteRevisionResponse, error) {
	if req == nil || strings.TrimSpace(req.GetNoteId()) == "" || strings.TrimSpace(req.GetTargetRevisionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "note_id and target_revision_id are required")
	}
	if strings.TrimSpace(req.GetExpectedContentHash()) == "" {
		return nil, status.Error(codes.InvalidArgument, "expected_content_hash is required")
	}
	note, rev, err := s.repo.RevertMemoryNoteRevision(ctx, repository.RevertMemoryNoteRevisionInput{
		NoteID:              req.GetNoteId(),
		TargetRevisionID:    req.GetTargetRevisionId(),
		ExpectedContentHash: req.GetExpectedContentHash(),
		Reason:              req.GetReason(),
	})
	if err != nil {
		return nil, memoryError(err, "revert memory note revision failed")
	}
	return &turingv1.RevertMemoryNoteRevisionResponse{
		Note:     s.indexedNoteProto(ctx, note),
		Revision: s.singleRevisionProto(ctx, rev),
	}, nil
}

// DeleteMemoryNote forgets one belief note completely: removes the vault file
// via descriptor-verified unlink, removes its index/FTS5/evidence/revision
// rows, and leaves only a scrubbed audit tombstone (MEM-011).
func (s *Server) DeleteMemoryNote(ctx context.Context, req *turingv1.DeleteMemoryNoteRequest) (*turingv1.DeleteMemoryNoteResponse, error) {
	if req == nil || strings.TrimSpace(req.GetNoteId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "note_id is required")
	}
	if strings.TrimSpace(req.GetExpectedContentHash()) == "" {
		return nil, status.Error(codes.InvalidArgument, "expected_content_hash is required")
	}
	deleted, err := s.repo.DeleteMemoryNote(ctx, req.GetNoteId(), req.GetExpectedContentHash())
	if err != nil {
		return nil, memoryError(err, "delete memory note failed")
	}
	return &turingv1.DeleteMemoryNoteResponse{
		NoteId:  req.GetNoteId(),
		Deleted: deleted,
	}, nil
}

func (s *Server) indexedNoteProto(ctx context.Context, note repository.MemoryNote) *turingv1.MemoryNote {
	title := ""
	if parsed, parseErr := memoryfiles.ParseNote(note.Path, note.Content); parseErr == nil {
		title = parsed.Title
	}
	counts, _ := s.repo.MemoryNoteRevisionCounts(ctx, []string{note.NoteID})
	return &turingv1.MemoryNote{
		NoteId:             note.NoteID,
		Path:               note.Path,
		Title:              title,
		Content:            note.Content,
		ContentHash:        note.ContentHash,
		Status:             noteStatusProto(note.Status),
		Tier:               turingv1.MemoryTier_MEMORY_TIER_BELIEF,
		Sensitivity:        sensitivityProto(note.Sensitivity),
		CurrentRevisionId:  note.CurrentRevisionID,
		RevisionCount:      int32(counts[note.NoteID]),
		SupersededByNoteId: note.SupersededByNoteID,
		SupersededAt:       timestampProto(note.SupersededAt),
		CreatedAt:          timestampProto(note.CreatedAt),
		UpdatedAt:          timestampProto(note.UpdatedAt),
		UnavailableReason:  turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		Provenance:         s.noteProvenanceProto(ctx, note.NoteID, note.Status == repository.MemoryNoteStatusWithdrawn),
	}
}

func (s *Server) singleRevisionProto(ctx context.Context, rev repository.MemoryNoteRevision) *turingv1.MemoryNoteRevision {
	sessionIDs := make([]string, 0, len(rev.Evidence))
	for _, ev := range rev.Evidence {
		sessionIDs = append(sessionIDs, ev.SessionID)
	}
	resolved, err := s.repo.ResolveMemoryProvenanceSessions(ctx, sessionIDs)
	if err != nil {
		resolved = map[string]repository.MemoryProvenanceSession{}
	}
	return noteRevisionProto(rev, resolved)
}

func noteRevisionProto(
	rev repository.MemoryNoteRevision,
	resolved map[string]repository.MemoryProvenanceSession,
) *turingv1.MemoryNoteRevision {
	return &turingv1.MemoryNoteRevision{
		RevisionId:       rev.RevisionID,
		NoteId:           rev.NoteID,
		RevisionNumber:   int32(rev.RevisionNumber),
		Action:           revisionActionProto(rev.Action),
		ActorType:        rev.ActorType,
		PreimageHash:     rev.PreimageHash,
		PostimageHash:    rev.PostimageHash,
		Content:          rev.Content,
		ParentRevisionId: rev.ParentRevisionID,
		SupersedesNoteId: rev.SupersedesNoteID,
		Reason:           rev.Reason,
		Provenance:       buildNoteProvenance(rev.Evidence, resolved, false),
		CreatedAt:        timestampProto(rev.CreatedAt),
	}
}

func revisionActionProto(action string) turingv1.MemoryNoteRevisionAction {
	switch action {
	case repository.MemoryRevisionActionPromoted:
		return turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_PROMOTED
	case repository.MemoryRevisionActionSuperseded:
		return turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_SUPERSEDED
	case repository.MemoryRevisionActionReverted:
		return turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_REVERTED
	case repository.MemoryRevisionActionReconciled:
		return turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_RECONCILED
	default:
		return turingv1.MemoryNoteRevisionAction_MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED
	}
}

func candidateOriginProto(origin string) turingv1.MemoryCandidateOrigin {
	switch origin {
	case repository.MemoryCandidateOriginTool:
		return turingv1.MemoryCandidateOrigin_MEMORY_CANDIDATE_ORIGIN_TOOL
	case repository.MemoryCandidateOriginAutoExtract:
		return turingv1.MemoryCandidateOrigin_MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT
	case repository.MemoryCandidateOriginExternalMCP:
		return turingv1.MemoryCandidateOrigin_MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP
	default:
		return turingv1.MemoryCandidateOrigin_MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED
	}
}
