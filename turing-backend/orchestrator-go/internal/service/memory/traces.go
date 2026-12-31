package memory

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxMemoryTraceCursorBytes = 2048
	maxMemoryTraceFilterBytes = 128
	memoryTraceCursorVersion  = 1
)

type memoryTraceCursorPayload struct {
	Version   int    `json:"v"`
	SessionID string `json:"sid,omitempty"`
	RunID     string `json:"rid,omitempty"`
	NoteID    string `json:"nid,omitempty"`
	EventKind string `json:"kind,omitempty"`
	CreatedAt string `json:"ts"`
	TraceID   string `json:"id"`
	MAC       string `json:"mac"`
}

func (s *Server) encodeMemoryTraceCursor(payload memoryTraceCursorPayload) (string, error) {
	payload.Version = memoryTraceCursorVersion
	payload.MAC = s.signMemoryTraceCursor(payload)
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (s *Server) decodeMemoryTraceCursor(
	token string,
	sessionID string,
	runID string,
	noteID string,
	eventKind string,
) (*repository.MemoryTraceCursor, error) {
	if len(token) > maxMemoryTraceCursorBytes {
		return nil, errors.New("cursor too long")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var payload memoryTraceCursorPayload
	if err := dec.Decode(&payload); err != nil {
		return nil, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, errors.New("trailing cursor data")
	}
	if payload.Version != memoryTraceCursorVersion ||
		payload.CreatedAt == "" ||
		payload.TraceID == "" ||
		payload.SessionID != sessionID ||
		payload.RunID != runID ||
		payload.NoteID != noteID ||
		payload.EventKind != eventKind {
		return nil, errors.New("cursor filter mismatch")
	}
	want := s.signMemoryTraceCursor(payload)
	if !hmac.Equal([]byte(payload.MAC), []byte(want)) {
		return nil, errors.New("cursor signature mismatch")
	}
	return &repository.MemoryTraceCursor{
		CreatedAt: payload.CreatedAt,
		TraceID:   payload.TraceID,
	}, nil
}

func (s *Server) signMemoryTraceCursor(payload memoryTraceCursorPayload) string {
	mac := hmac.New(sha256.New, s.cursorKey[:])
	_, _ = mac.Write([]byte("memory-trace-cursor:v1\x00"))
	_, _ = mac.Write([]byte(payload.SessionID))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(payload.RunID))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(payload.NoteID))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(payload.EventKind))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(payload.CreatedAt))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(payload.TraceID))
	return hex.EncodeToString(mac.Sum(nil))
}

// ListMemoryTraces serves the public, cursor-paginated, strictly content-free
// memory lifecycle inspector (MEM-012).
func (s *Server) ListMemoryTraces(
	ctx context.Context,
	req *turingv1.ListMemoryTracesRequest,
) (*turingv1.ListMemoryTracesResponse, error) {
	if req == nil {
		req = &turingv1.ListMemoryTracesRequest{}
	}
	sessionID := strings.TrimSpace(req.GetSessionId())
	runID := strings.TrimSpace(req.GetRunId())
	noteID := strings.TrimSpace(req.GetNoteId())
	for _, field := range []struct {
		name  string
		value string
	}{
		{"session_id", sessionID},
		{"run_id", runID},
		{"note_id", noteID},
	} {
		if len(field.value) > maxMemoryTraceFilterBytes || !utf8.ValidString(field.value) || strings.ContainsRune(field.value, 0) {
			return nil, status.Errorf(codes.InvalidArgument, "%s is invalid", field.name)
		}
	}

	eventKind, err := traceEventKindFromProto(req.GetEventKind(), true)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	limit := repository.DefaultMemoryTraceLimit
	if page := req.GetPage(); page != nil {
		if page.GetLimit() < 0 || page.GetLimit() > repository.MaxMemoryTraceLimit {
			return nil, status.Errorf(codes.InvalidArgument, "page.limit must be between 1 and %d", repository.MaxMemoryTraceLimit)
		}
		if page.GetLimit() > 0 {
			limit = int(page.GetLimit())
		}
	}

	var after *repository.MemoryTraceCursor
	if cursor := req.GetPage().GetCursor(); cursor != "" {
		decoded, decErr := s.decodeMemoryTraceCursor(cursor, sessionID, runID, noteID, eventKind)
		if decErr != nil {
			return nil, status.Error(codes.InvalidArgument, "page.cursor is invalid")
		}
		after = decoded
	}

	rows, err := s.repo.ListMemoryTraces(ctx, repository.ListMemoryTracesInput{
		SessionID: sessionID,
		RunID:     runID,
		NoteID:    noteID,
		EventKind: eventKind,
		After:     after,
		Limit:     limit + 1,
	})
	if err != nil {
		if errors.Is(err, repository.ErrInvalidMemoryTrace) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "list memory traces failed")
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	out := make([]*turingv1.MemoryTrace, 0, len(rows))
	for _, row := range rows {
		out = append(out, memoryTraceProto(row))
	}

	pageResp := &turingv1.PageResponse{}
	if hasMore {
		last := rows[len(rows)-1]
		nextCursor, encErr := s.encodeMemoryTraceCursor(memoryTraceCursorPayload{
			SessionID: sessionID,
			RunID:     runID,
			NoteID:    noteID,
			EventKind: eventKind,
			CreatedAt: last.CreatedAt,
			TraceID:   last.TraceID,
		})
		if encErr != nil {
			return nil, status.Error(codes.Internal, "encode memory trace cursor failed")
		}
		pageResp.NextCursor = nextCursor
	}
	return &turingv1.ListMemoryTracesResponse{
		Traces: out,
		Page:   pageResp,
	}, nil
}

// RecordMemoryTraces persists runtime-reported prompt-assembly traces
// (injected recall/pinned items and context-budget omissions). Internal facet
// only; session identity is resolved from agent_runs on the server.
func (s *Server) RecordMemoryTraces(
	ctx context.Context,
	req *turingv1.RecordMemoryTracesRequest,
) (*turingv1.RecordMemoryTracesResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRunId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "run_id is required")
	}
	if len(req.GetTraces()) > repository.MaxRuntimeTraceBatch {
		return nil, status.Errorf(codes.InvalidArgument, "at most %d traces per request", repository.MaxRuntimeTraceBatch)
	}
	inputs := make([]repository.MemoryTraceInput, 0, len(req.GetTraces()))
	for _, raw := range req.GetTraces() {
		eventKind, err := traceEventKindFromProto(raw.GetEventKind(), false)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		sourceKind, err := traceSourceKindFromProto(raw.GetSourceKind())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		scoreBucket, err := traceScoreBucketFromProto(raw.GetScoreBucket())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		inputs = append(inputs, repository.MemoryTraceInput{
			EventKind:      eventKind,
			SourceKind:     sourceKind,
			Reason:         strings.TrimSpace(raw.GetReason()),
			ScoreBucket:    scoreBucket,
			Rank:           int(raw.GetRank()),
			MessageID:      strings.TrimSpace(raw.GetMessageId()),
			ToolEvidenceID: strings.TrimSpace(raw.GetToolEvidenceId()),
			TargetTier:     strings.TrimSpace(raw.GetTargetTier()),
		})
	}
	recorded, err := s.repo.RecordMemoryTracesForRun(ctx, req.GetRunId(), inputs)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidMemoryTrace) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "record memory traces failed")
	}
	return &turingv1.RecordMemoryTracesResponse{RecordedCount: int32(recorded)}, nil
}

// RecordToolEvidence captures an allowlisted read-only MCP tool output (such as
// files.read) reported by the runtime after verified tool execution (MEM-015).
// Internal facet only; enforces tool_calls authorization proof and the
// orchestrator's strictly read-only allowlist.
func (s *Server) RecordToolEvidence(
	ctx context.Context,
	req *turingv1.RecordToolEvidenceRequest,
) (*turingv1.RecordToolEvidenceResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRunId()) == "" ||
		strings.TrimSpace(req.GetToolCallId()) == "" ||
		strings.TrimSpace(req.GetServerName()) == "" ||
		strings.TrimSpace(req.GetToolName()) == "" {
		return nil, status.Error(codes.InvalidArgument, "run_id, tool_call_id, server_name, and tool_name are required")
	}
	ev, recorded, err := s.repo.RecordToolEvidence(ctx, repository.RecordToolEvidenceInput{
		RunID:                req.GetRunId(),
		ToolCallID:           req.GetToolCallId(),
		ServerName:           req.GetServerName(),
		ToolName:             req.GetToolName(),
		SourceLabel:          req.GetSourceLabel(),
		Content:              req.GetContent(),
		RequireToolCallProof: true,
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrToolEvidenceNotAllowed):
			return nil, status.Error(codes.PermissionDenied, err.Error())
		case errors.Is(err, repository.ErrToolEvidenceCallNotAuthorized):
			return nil, status.Error(codes.PermissionDenied, err.Error())
		default:
			return nil, status.Error(codes.Internal, "record tool evidence failed")
		}
	}
	return &turingv1.RecordToolEvidenceResponse{
		EvidenceId: ev.EvidenceID,
		Recorded:   recorded,
	}, nil
}

func memoryTraceProto(tr repository.MemoryTrace) *turingv1.MemoryTrace {
	return &turingv1.MemoryTrace{
		TraceId:         tr.TraceID,
		SessionId:       tr.SessionID,
		RunId:           tr.RunID,
		EventKind:       traceEventKindProto(tr.EventKind),
		SourceKind:      traceSourceKindProto(tr.SourceKind),
		Reason:          tr.Reason,
		ScoreBucket:     traceScoreBucketProto(tr.ScoreBucket),
		Rank:            int32(tr.Rank),
		NoteId:          tr.NoteID,
		CandidateId:     tr.CandidateID,
		RevisionId:      tr.RevisionID,
		MessageId:       tr.MessageID,
		ToolEvidenceId:  tr.ToolEvidenceID,
		TargetTier:      tr.TargetTier,
		Sensitivity:     sensitivityProto(tr.Sensitivity),
		DestinationKind: tr.DestinationKind,
		CreatedAt:       timestampProto(tr.CreatedAt),
	}
}

func traceEventKindFromProto(v turingv1.MemoryTraceEventKind, allowEmpty bool) (string, error) {
	switch v {
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_UNSPECIFIED:
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("event_kind is required")
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_RETRIEVED:
		return repository.MemoryTraceEventRetrieved, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED:
		return repository.MemoryTraceEventInjected, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED:
		return repository.MemoryTraceEventSuppressed, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_EXTRACTED:
		return repository.MemoryTraceEventExtracted, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_PROMOTED:
		return repository.MemoryTraceEventPromoted, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_REJECTED:
		return repository.MemoryTraceEventRejected, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPERSEDED:
		return repository.MemoryTraceEventSuperseded, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_REVERTED:
		return repository.MemoryTraceEventReverted, nil
	case turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_DELETED:
		return repository.MemoryTraceEventDeleted, nil
	default:
		return "", errors.New("event_kind is invalid")
	}
}

func traceEventKindProto(v string) turingv1.MemoryTraceEventKind {
	switch v {
	case repository.MemoryTraceEventRetrieved:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_RETRIEVED
	case repository.MemoryTraceEventInjected:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED
	case repository.MemoryTraceEventSuppressed:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED
	case repository.MemoryTraceEventExtracted:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_EXTRACTED
	case repository.MemoryTraceEventPromoted:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_PROMOTED
	case repository.MemoryTraceEventRejected:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_REJECTED
	case repository.MemoryTraceEventSuperseded:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPERSEDED
	case repository.MemoryTraceEventReverted:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_REVERTED
	case repository.MemoryTraceEventDeleted:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_DELETED
	default:
		return turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_UNSPECIFIED
	}
}

func traceSourceKindFromProto(v turingv1.MemoryTraceSourceKind) (string, error) {
	switch v {
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED:
		return "", nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED:
		return repository.MemoryTraceSourcePinned, nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_LEXICAL:
		return repository.MemoryTraceSourceLexical, nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_CJK:
		return repository.MemoryTraceSourceCJK, nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_SEMANTIC:
		return repository.MemoryTraceSourceSemantic, nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE:
		return repository.MemoryTraceSourceToolEvidence, nil
	case turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_VAULT:
		return repository.MemoryTraceSourceVault, nil
	default:
		return "", errors.New("source_kind is invalid")
	}
}

func traceSourceKindProto(v string) turingv1.MemoryTraceSourceKind {
	switch v {
	case repository.MemoryTraceSourcePinned:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED
	case repository.MemoryTraceSourceLexical:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_LEXICAL
	case repository.MemoryTraceSourceCJK:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_CJK
	case repository.MemoryTraceSourceSemantic:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_SEMANTIC
	case repository.MemoryTraceSourceToolEvidence:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE
	case repository.MemoryTraceSourceVault:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_VAULT
	default:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED
	}
}

func traceScoreBucketFromProto(v turingv1.MemoryTraceScoreBucket) (string, error) {
	switch v {
	case turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED:
		return "", nil
	case turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_HIGH:
		return repository.MemoryTraceScoreHigh, nil
	case turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_MEDIUM:
		return repository.MemoryTraceScoreMedium, nil
	case turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_LOW:
		return repository.MemoryTraceScoreLow, nil
	case turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_PINNED:
		return repository.MemoryTraceScorePinned, nil
	default:
		return "", errors.New("score_bucket is invalid")
	}
}

func traceScoreBucketProto(v string) turingv1.MemoryTraceScoreBucket {
	switch v {
	case repository.MemoryTraceScoreHigh:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_HIGH
	case repository.MemoryTraceScoreMedium:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_MEDIUM
	case repository.MemoryTraceScoreLow:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_LOW
	case repository.MemoryTraceScorePinned:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_PINNED
	default:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED
	}
}
