package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// Closed memory trace vocabularies mirroring the SQLite CHECK constraints on
// memory_traces (migration 0055). Every field is strictly content-free: no
// memory prose, message bodies, search queries, or tool payloads may ever be
// stored here.
const (
	MemoryTraceEventRetrieved  = "retrieved"
	MemoryTraceEventInjected   = "injected"
	MemoryTraceEventSuppressed = "suppressed"
	MemoryTraceEventExtracted  = "extracted"
	MemoryTraceEventPromoted   = "promoted"
	MemoryTraceEventRejected   = "rejected"
	MemoryTraceEventSuperseded = "superseded"
	MemoryTraceEventReverted   = "reverted"
	MemoryTraceEventDeleted    = "deleted"

	MemoryTraceSourcePinned       = "pinned"
	MemoryTraceSourceLexical      = "lexical"
	MemoryTraceSourceCJK          = "cjk"
	MemoryTraceSourceSemantic     = "semantic"
	MemoryTraceSourceToolEvidence = "tool_evidence"
	MemoryTraceSourceVault        = "vault"

	MemoryTraceScoreHigh   = "high"
	MemoryTraceScoreMedium = "medium"
	MemoryTraceScoreLow    = "low"
	MemoryTraceScorePinned = "pinned"

	MemoryTraceTierPersona      = "persona"
	MemoryTraceTierProfile      = "profile"
	MemoryTraceTierBelief       = "belief"
	MemoryTraceTierRecall       = "recall"
	MemoryTraceTierToolEvidence = "tool_evidence"

	MemoryTraceReasonPinnedPersona         = "pinned_persona"
	MemoryTraceReasonPinnedProfile         = "pinned_profile"
	MemoryTraceReasonMemorySearch          = "memory_search"
	MemoryTraceReasonMemoryRead            = "memory_read"
	MemoryTraceReasonConversationRecall    = "conversation_recall"
	MemoryTraceReasonToolEvidenceRecall    = "tool_evidence_recall"
	MemoryTraceReasonSessionSummary        = "session_summary"
	MemoryTraceReasonSessionSummaryOmitted = "session_summary_omitted"
	MemoryTraceReasonMemoryDisabled        = "memory_disabled"
	MemoryTraceReasonTierDisabled          = "tier_disabled"
	MemoryTraceReasonSessionControlOff     = "session_control_off"
	MemoryTraceReasonTurnControlOff        = "turn_control_off"
	MemoryTraceReasonSensitivityLocalOnly  = "sensitivity_local_only"
	MemoryTraceReasonSensitivityRemoteOK   = "sensitivity_remote_ok"
	MemoryTraceReasonSensitivityBlocked    = "sensitivity_blocked"
	MemoryTraceReasonRemoteEgressExcluded  = "remote_egress_excluded"
	MemoryTraceReasonContextBudgetOmitted  = "context_budget_omitted"
	MemoryTraceReasonWithdrawn             = "withdrawn"
	MemoryTraceReasonSuperseded            = "superseded"
	MemoryTraceReasonContentUnreadable     = "content_unreadable"
	MemoryTraceReasonAutoExtract           = "auto_extract"
	MemoryTraceReasonMemoryRemember        = "memory_remember"
	MemoryTraceReasonUserPromoted          = "user_promoted"
	MemoryTraceReasonProfileApplied        = "profile_applied"
	MemoryTraceReasonUserRejected          = "user_rejected"
	MemoryTraceReasonUserSuperseded        = "user_superseded"
	MemoryTraceReasonSupersededByNewer     = "superseded_by_newer"
	MemoryTraceReasonUserReverted          = "user_reverted"
	MemoryTraceReasonUserDeleted           = "user_deleted"
	MemoryTraceReasonExpiredAutoExtract    = "expired_auto_extract"
)

const (
	DefaultMemoryTraceLimit = 50
	MaxMemoryTraceLimit     = 100
	MaxRuntimeTraceBatch    = 32
)

var (
	ErrInvalidMemoryTrace = errors.New("memory trace is not valid")

	validMemoryTraceEvents = map[string]struct{}{
		MemoryTraceEventRetrieved:  {},
		MemoryTraceEventInjected:   {},
		MemoryTraceEventSuppressed: {},
		MemoryTraceEventExtracted:  {},
		MemoryTraceEventPromoted:   {},
		MemoryTraceEventRejected:   {},
		MemoryTraceEventSuperseded: {},
		MemoryTraceEventReverted:   {},
		MemoryTraceEventDeleted:    {},
	}

	validMemoryTraceSources = map[string]struct{}{
		"":                            {},
		MemoryTraceSourcePinned:       {},
		MemoryTraceSourceLexical:      {},
		MemoryTraceSourceCJK:          {},
		MemoryTraceSourceSemantic:     {},
		MemoryTraceSourceToolEvidence: {},
		MemoryTraceSourceVault:        {},
	}

	validMemoryTraceScoreBuckets = map[string]struct{}{
		"":                     {},
		MemoryTraceScoreHigh:   {},
		MemoryTraceScoreMedium: {},
		MemoryTraceScoreLow:    {},
		MemoryTraceScorePinned: {},
	}

	validMemoryTraceTiers = map[string]struct{}{
		"":                          {},
		MemoryTraceTierPersona:      {},
		MemoryTraceTierProfile:      {},
		MemoryTraceTierBelief:       {},
		MemoryTraceTierRecall:       {},
		MemoryTraceTierToolEvidence: {},
	}

	validMemoryTraceDestinations = map[string]struct{}{
		"":                                   {},
		backendegress.DestinationLocal:       {},
		backendegress.DestinationRemoteModel: {},
		backendegress.DestinationChannel:     {},
		backendegress.DestinationMCPExport:   {},
		backendegress.DestinationA2A:         {},
	}

	validMemoryTraceReasons = map[string]struct{}{
		"":                                     {},
		MemoryTraceReasonPinnedPersona:         {},
		MemoryTraceReasonPinnedProfile:         {},
		MemoryTraceReasonMemorySearch:          {},
		MemoryTraceReasonMemoryRead:            {},
		MemoryTraceReasonConversationRecall:    {},
		MemoryTraceReasonToolEvidenceRecall:    {},
		MemoryTraceReasonSessionSummary:        {},
		MemoryTraceReasonSessionSummaryOmitted: {},
		MemoryTraceReasonMemoryDisabled:        {},
		MemoryTraceReasonTierDisabled:          {},
		MemoryTraceReasonSessionControlOff:     {},
		MemoryTraceReasonTurnControlOff:        {},
		MemoryTraceReasonSensitivityLocalOnly:  {},
		MemoryTraceReasonSensitivityRemoteOK:   {},
		MemoryTraceReasonSensitivityBlocked:    {},
		MemoryTraceReasonRemoteEgressExcluded:  {},
		MemoryTraceReasonContextBudgetOmitted:  {},
		MemoryTraceReasonWithdrawn:             {},
		MemoryTraceReasonSuperseded:            {},
		MemoryTraceReasonContentUnreadable:     {},
		MemoryTraceReasonAutoExtract:           {},
		MemoryTraceReasonMemoryRemember:        {},
		MemoryTraceReasonUserPromoted:          {},
		MemoryTraceReasonProfileApplied:        {},
		MemoryTraceReasonUserRejected:          {},
		MemoryTraceReasonUserSuperseded:        {},
		MemoryTraceReasonSupersededByNewer:     {},
		MemoryTraceReasonUserReverted:          {},
		MemoryTraceReasonUserDeleted:           {},
		MemoryTraceReasonExpiredAutoExtract:    {},
	}
)

// MemoryTrace is one content-free memory lifecycle trace entry (MEM-012).
type MemoryTrace struct {
	TraceID         string
	SessionID       string
	RunID           string
	EventKind       string
	SourceKind      string
	Reason          string
	ScoreBucket     string
	Rank            int
	NoteID          string
	CandidateID     string
	RevisionID      string
	MessageID       string
	ToolEvidenceID  string
	TargetTier      string
	Sensitivity     string
	DestinationKind string
	CreatedAt       string
}

// MemoryTraceInput carries one trace entry to persist.
type MemoryTraceInput struct {
	SessionID       string
	RunID           string
	EventKind       string
	SourceKind      string
	Reason          string
	ScoreBucket     string
	Rank            int
	NoteID          string
	CandidateID     string
	RevisionID      string
	MessageID       string
	ToolEvidenceID  string
	TargetTier      string
	Sensitivity     string
	DestinationKind string
	CreatedAt       string
}

// MemoryTraceCursor is the keyset pagination bookmark over (created_at DESC, id DESC).
type MemoryTraceCursor struct {
	CreatedAt string
	TraceID   string
}

// ListMemoryTracesInput filters and paginates ListMemoryTraces.
type ListMemoryTracesInput struct {
	SessionID string
	RunID     string
	NoteID    string
	EventKind string
	After     *MemoryTraceCursor
	Limit     int
}

// MemoryTraceScoreBucketFor converts a retrieval source, raw score, and
// 1-based rank into a coarse content-free bucket using the shared egress rule.
func MemoryTraceScoreBucketFor(sourceKind string, score float64, rank int) string {
	return backendegress.MemoryTraceScoreBucket(sourceKind, score, rank)
}

// MemorySensitivitySuppressionReason maps a note/document sensitivity class to
// the exact content-free suppression reason code.
func MemorySensitivitySuppressionReason(sensitivity string) string {
	switch backendegress.NormalizeSensitivity(sensitivity) {
	case backendegress.SensitivityLocalOnly:
		return MemoryTraceReasonSensitivityLocalOnly
	case backendegress.SensitivityRemoteOK:
		return MemoryTraceReasonSensitivityRemoteOK
	default:
		return MemoryTraceReasonSensitivityBlocked
	}
}

func validateMemoryTraceInput(input MemoryTraceInput) (MemoryTraceInput, error) {
	if _, ok := validMemoryTraceEvents[input.EventKind]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported event_kind %q", ErrInvalidMemoryTrace, input.EventKind)
	}
	if _, ok := validMemoryTraceSources[input.SourceKind]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported source_kind %q", ErrInvalidMemoryTrace, input.SourceKind)
	}
	if _, ok := validMemoryTraceScoreBuckets[input.ScoreBucket]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported score_bucket %q", ErrInvalidMemoryTrace, input.ScoreBucket)
	}
	if _, ok := validMemoryTraceTiers[input.TargetTier]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported target_tier %q", ErrInvalidMemoryTrace, input.TargetTier)
	}
	if _, ok := validMemoryTraceDestinations[input.DestinationKind]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported destination_kind %q", ErrInvalidMemoryTrace, input.DestinationKind)
	}
	if _, ok := validMemoryTraceReasons[input.Reason]; !ok {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported reason %q", ErrInvalidMemoryTrace, input.Reason)
	}
	if input.Sensitivity != "" && !backendegress.ValidSensitivity(input.Sensitivity) {
		return MemoryTraceInput{}, fmt.Errorf("%w: unsupported sensitivity %q", ErrInvalidMemoryTrace, input.Sensitivity)
	}
	if input.Rank < 0 {
		input.Rank = 0
	}
	for _, id := range []string{input.NoteID, input.CandidateID, input.RevisionID} {
		if len(id) > 128 {
			return MemoryTraceInput{}, fmt.Errorf("%w: identifier exceeds 128 bytes", ErrInvalidMemoryTrace)
		}
	}
	if input.CreatedAt == "" {
		input.CreatedAt = now()
	}
	return input, nil
}

// RecordMemoryTrace writes one content-free trace entry outside an existing
// transaction. If the owning session is absent or deleting, it is a safe no-op.
func (r *Repository) RecordMemoryTrace(ctx context.Context, input MemoryTraceInput) (MemoryTrace, error) {
	if strings.TrimSpace(input.SessionID) == "" {
		return MemoryTrace{}, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MemoryTrace{}, err
	}
	defer func() { _ = tx.Rollback() }()

	trace, err := insertMemoryTraceTx(ctx, tx, input)
	if err != nil {
		return MemoryTrace{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryTrace{}, err
	}
	return trace, nil
}

// RecordMemoryTracesBatch writes a slice of content-free trace entries in a
// single SQLite transaction to avoid N+1 transaction overhead on search/recall.
func (r *Repository) RecordMemoryTracesBatch(ctx context.Context, inputs []MemoryTraceInput) error {
	if len(inputs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, item := range inputs {
		if strings.TrimSpace(item.SessionID) == "" {
			continue
		}
		if _, err := insertMemoryTraceTx(ctx, tx, item); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RecordMemoryTracesForRun persists a bounded batch of runtime-reported
// content-free trace entries (for example prompt injection or context-budget
// omission). Session identity is resolved strictly from agent_runs on the
// server — callers never supply session_id.
func (r *Repository) RecordMemoryTracesForRun(ctx context.Context, runID string, inputs []MemoryTraceInput) (int, error) {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return 0, fmt.Errorf("%w: run_id is required", ErrInvalidMemoryTrace)
	}
	if len(inputs) == 0 {
		return 0, nil
	}
	if len(inputs) > MaxRuntimeTraceBatch {
		return 0, fmt.Errorf("%w: at most %d traces per batch", ErrInvalidMemoryTrace, MaxRuntimeTraceBatch)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var sessionID string
	err = tx.QueryRowContext(ctx, `
		SELECT r.session_id
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		WHERE r.id = ? AND s.deletion_state = 'active'
	`, runID).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	recorded := 0
	for _, raw := range inputs {
		// Runtime may only report prompt-level retrieval/injection/suppression
		// decisions, never vault mutation decisions (promote/reject/delete).
		switch raw.EventKind {
		case MemoryTraceEventRetrieved, MemoryTraceEventInjected, MemoryTraceEventSuppressed:
		default:
			return 0, fmt.Errorf("%w: runtime may not report %q trace", ErrInvalidMemoryTrace, raw.EventKind)
		}
		item := raw
		item.SessionID = sessionID
		item.RunID = runID
		item.CandidateID = ""
		item.RevisionID = ""
		// Verify referenced message or tool_evidence belongs to an active
		// visible session so a stale ID from a racing delete never fails the
		// batch with an FK violation.
		if item.MessageID != "" {
			var exists int
			if err := tx.QueryRowContext(ctx, `
				SELECT COUNT(*)
				FROM messages m
				JOIN sessions s ON s.id = m.session_id
				WHERE m.id = ? AND s.deletion_state = 'active'
			`, item.MessageID).Scan(&exists); err != nil {
				return 0, err
			}
			if exists == 0 {
				item.MessageID = ""
			}
		}
		if item.ToolEvidenceID != "" {
			var exists int
			if err := tx.QueryRowContext(ctx, `
				SELECT COUNT(*)
				FROM tool_evidence te
				JOIN sessions s ON s.id = te.session_id
				WHERE te.id = ? AND s.deletion_state = 'active'
			`, item.ToolEvidenceID).Scan(&exists); err != nil {
				return 0, err
			}
			if exists == 0 {
				item.ToolEvidenceID = ""
			}
		}
		trace, err := insertMemoryTraceTx(ctx, tx, item)
		if err != nil {
			return 0, err
		}
		if trace.TraceID != "" {
			recorded++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return recorded, nil
}

// insertMemoryTraceTx inserts one validated content-free row into memory_traces
// inside the caller's transaction. Returns zero MemoryTrace with nil error if
// the owning session does not exist or is already deleting.
func insertMemoryTraceTx(ctx context.Context, tx *sql.Tx, raw MemoryTraceInput) (MemoryTrace, error) {
	if strings.TrimSpace(raw.SessionID) == "" {
		return MemoryTrace{}, nil
	}
	input, err := validateMemoryTraceInput(raw)
	if err != nil {
		return MemoryTrace{}, err
	}
	var sessionActive int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sessions WHERE id = ? AND deletion_state = 'active'
	`, input.SessionID).Scan(&sessionActive); err != nil {
		return MemoryTrace{}, err
	}
	if sessionActive == 0 {
		return MemoryTrace{}, nil
	}

	var runNullable, msgNullable, evNullable sql.NullString
	if input.RunID != "" {
		runNullable = sql.NullString{String: input.RunID, Valid: true}
	}
	if input.MessageID != "" {
		msgNullable = sql.NullString{String: input.MessageID, Valid: true}
	}
	if input.ToolEvidenceID != "" {
		evNullable = sql.NullString{String: input.ToolEvidenceID, Valid: true}
	}

	trace := MemoryTrace{
		TraceID:         ids.New("memtr"),
		SessionID:       input.SessionID,
		RunID:           input.RunID,
		EventKind:       input.EventKind,
		SourceKind:      input.SourceKind,
		Reason:          input.Reason,
		ScoreBucket:     input.ScoreBucket,
		Rank:            input.Rank,
		NoteID:          input.NoteID,
		CandidateID:     input.CandidateID,
		RevisionID:      input.RevisionID,
		MessageID:       input.MessageID,
		ToolEvidenceID:  input.ToolEvidenceID,
		TargetTier:      input.TargetTier,
		Sensitivity:     input.Sensitivity,
		DestinationKind: input.DestinationKind,
		CreatedAt:       input.CreatedAt,
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO memory_traces (
			id, session_id, run_id, event_kind, source_kind, reason,
			score_bucket, rank, note_id, candidate_id, revision_id,
			message_id, tool_evidence_id, target_tier, sensitivity,
			destination_kind, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		trace.TraceID,
		trace.SessionID,
		runNullable,
		trace.EventKind,
		trace.SourceKind,
		trace.Reason,
		trace.ScoreBucket,
		trace.Rank,
		trace.NoteID,
		trace.CandidateID,
		trace.RevisionID,
		msgNullable,
		evNullable,
		trace.TargetTier,
		trace.Sensitivity,
		trace.DestinationKind,
		trace.CreatedAt,
	); err != nil {
		return MemoryTrace{}, err
	}
	return trace, nil
}

// latestEvidenceSessionForNoteTx returns the most recent active session ID
// supporting noteID in memory_evidence, or "" for hand-authored/unevidenced
// beliefs.
func latestEvidenceSessionForNoteTx(ctx context.Context, q rowQuerier, noteID string) (string, error) {
	var sessionID string
	err := q.QueryRowContext(ctx, `
		SELECT ev.session_id
		FROM memory_evidence ev
		JOIN sessions s ON s.id = ev.session_id
		WHERE ev.note_id = ? AND s.deletion_state = 'active'
		ORDER BY ev.created_at DESC, ev.session_id ASC
		LIMIT 1
	`, noteID).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return sessionID, err
}

func candidateTargetTier(kind string) string {
	if kind == MemoryCandidateKindProfileEdit {
		return MemoryTraceTierProfile
	}
	return MemoryTraceTierBelief
}

// recordPinnedMemoryTracesTx emits content-free policy suppression traces for
// pinned persona, pinned profile, and recall controls frozen at run enqueue.
//
// Pinned 'injected' traces are emitted by the runtime only AFTER prompt
// context-budget admission succeeds, so a queued run that never runs or whose
// pinned memory is omitted for budget is never falsely reported as injected.
func recordPinnedMemoryTracesTx(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	runID string,
	destKind string,
	global MemoryTierSettings,
	sessionCtrl MemoryControl,
	turnCtrl *MemoryControl,
	policy EffectiveMemoryPolicy,
	snapshot MemoryEgressSnapshot,
	createdAt string,
) error {
	if destKind == "" {
		destKind = backendegress.DestinationLocal
	}
	recordDoc := func(
		tier string,
		globalTierOn bool,
		effectiveTierOn bool,
		sessionTierPtr *bool,
		turnTierPtr *bool,
		doc MemoryPinnedDocument,
	) error {
		if doc.Available {
			return nil
		}
		reason := ""
		if !effectiveTierOn {
			switch {
			case !global.Enabled:
				reason = MemoryTraceReasonMemoryDisabled
			case !globalTierOn:
				reason = MemoryTraceReasonTierDisabled
			case turnCtrl != nil && ((turnCtrl.Enabled != nil && !*turnCtrl.Enabled) || (turnTierPtr != nil && !*turnTierPtr)):
				reason = MemoryTraceReasonTurnControlOff
			case (sessionCtrl.Enabled != nil && !*sessionCtrl.Enabled) || (sessionTierPtr != nil && !*sessionTierPtr):
				reason = MemoryTraceReasonSessionControlOff
			default:
				reason = MemoryTraceReasonTierDisabled
			}
		} else {
			switch doc.Reason {
			case memoryUnavailableSensitivityBlocked:
				reason = MemorySensitivitySuppressionReason(doc.Sensitivity)
			case memoryUnavailableVaultMissing:
				// Optional absent profile.md / persona.md is ordinary first-run
				// state rather than a policy suppression; do not emit noise.
				return nil
			default:
				reason = MemoryTraceReasonContentUnreadable
			}
		}
		_, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:       sessionID,
			RunID:           runID,
			EventKind:       MemoryTraceEventSuppressed,
			SourceKind:      MemoryTraceSourcePinned,
			Reason:          reason,
			TargetTier:      tier,
			Sensitivity:     doc.Sensitivity,
			DestinationKind: destKind,
			CreatedAt:       createdAt,
		})
		return err
	}
	var turnPersona, turnProfile, turnRecall *bool
	if turnCtrl != nil {
		turnPersona = turnCtrl.PersonaEnabled
		turnProfile = turnCtrl.ProfileEnabled
		turnRecall = turnCtrl.RecallEnabled
	}
	if err := recordDoc(MemoryTraceTierPersona, global.Persona, policy.Persona, sessionCtrl.PersonaEnabled, turnPersona, snapshot.Persona); err != nil {
		return err
	}
	if err := recordDoc(MemoryTraceTierProfile, global.Profile, policy.Profile, sessionCtrl.ProfileEnabled, turnProfile, snapshot.Profile); err != nil {
		return err
	}
	if !policy.Recall {
		recallReason := MemoryTraceReasonSessionControlOff
		if turnCtrl != nil && ((turnCtrl.Enabled != nil && !*turnCtrl.Enabled) || (turnRecall != nil && !*turnRecall)) {
			recallReason = MemoryTraceReasonTurnControlOff
		}
		if _, err := insertMemoryTraceTx(ctx, tx, MemoryTraceInput{
			SessionID:       sessionID,
			RunID:           runID,
			EventKind:       MemoryTraceEventSuppressed,
			SourceKind:      MemoryTraceSourcePinned,
			Reason:          recallReason,
			TargetTier:      MemoryTraceTierRecall,
			DestinationKind: destKind,
			CreatedAt:       createdAt,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ListMemoryTraces returns content-free memory lifecycle traces ordered newest
// first by (created_at DESC, id DESC) with keyset cursor pagination.
//
// When no session_id or run_id filter is supplied, it also surfaces content-free
// note lifecycle audit tombstones (superseded/reverted/deleted) for hand-authored
// vault notes that had no originating session in memory_traces.
func (r *Repository) ListMemoryTraces(ctx context.Context, input ListMemoryTracesInput) ([]MemoryTrace, error) {
	limit := input.Limit
	if limit <= 0 {
		limit = DefaultMemoryTraceLimit
	}
	if limit > MaxMemoryTraceLimit+1 {
		limit = MaxMemoryTraceLimit + 1
	}
	if input.EventKind != "" {
		if _, ok := validMemoryTraceEvents[input.EventKind]; !ok {
			return nil, fmt.Errorf("%w: unsupported event_kind %q", ErrInvalidMemoryTrace, input.EventKind)
		}
	}

	includeStandaloneVaultAudit := input.SessionID == "" && input.RunID == "" &&
		(input.EventKind == "" ||
			input.EventKind == MemoryTraceEventSuperseded ||
			input.EventKind == MemoryTraceEventReverted ||
			input.EventKind == MemoryTraceEventDeleted)

	var (
		sb   strings.Builder
		args []any
	)

	if includeStandaloneVaultAudit {
		sb.WriteString(`SELECT * FROM (`)
	}

	sb.WriteString(`
		SELECT
			mt.id,
			mt.session_id,
			COALESCE(mt.run_id, '') AS run_id,
			mt.event_kind,
			mt.source_kind,
			mt.reason,
			mt.score_bucket,
			mt.rank,
			mt.note_id,
			mt.candidate_id,
			mt.revision_id,
			COALESCE(mt.message_id, '') AS message_id,
			COALESCE(mt.tool_evidence_id, '') AS tool_evidence_id,
			mt.target_tier,
			mt.sensitivity,
			mt.destination_kind,
			mt.created_at
		FROM memory_traces mt
		JOIN sessions s ON s.id = mt.session_id AND s.deletion_state = 'active'
		WHERE 1=1
	`)
	if input.SessionID != "" {
		sb.WriteString(` AND mt.session_id = ?`)
		args = append(args, input.SessionID)
	}
	if input.RunID != "" {
		sb.WriteString(` AND mt.run_id = ?`)
		args = append(args, input.RunID)
	}
	if input.NoteID != "" {
		// Explicit mt.note_id <> '' lets SQLite use partial index
		// idx_memory_traces_note_created (WHERE note_id <> '').
		sb.WriteString(` AND mt.note_id <> '' AND mt.note_id = ?`)
		args = append(args, input.NoteID)
	}
	if input.EventKind != "" {
		sb.WriteString(` AND mt.event_kind = ?`)
		args = append(args, input.EventKind)
	}
	if !includeStandaloneVaultAudit && input.After != nil {
		sb.WriteString(` AND (mt.created_at < ? OR (mt.created_at = ? AND mt.id < ?))`)
		args = append(args, input.After.CreatedAt, input.After.CreatedAt, input.After.TraceID)
	}

	if includeStandaloneVaultAudit {
		sb.WriteString(`
		UNION ALL
		SELECT
			'memtr_audit_' || a.id AS id,
			'' AS session_id,
			'' AS run_id,
			CASE a.action
				WHEN 'memory.note.superseded' THEN 'superseded'
				WHEN 'memory.note.reverted' THEN 'reverted'
				WHEN 'memory.note.deleted' THEN 'deleted'
			END AS event_kind,
			'vault' AS source_kind,
			CASE a.action
				WHEN 'memory.note.superseded' THEN 'user_superseded'
				WHEN 'memory.note.reverted' THEN 'user_reverted'
				WHEN 'memory.note.deleted' THEN 'user_deleted'
			END AS reason,
			'' AS score_bucket,
			0 AS rank,
			COALESCE(a.target, '') AS note_id,
			'' AS candidate_id,
			'' AS revision_id,
			'' AS message_id,
			'' AS tool_evidence_id,
			'belief' AS target_tier,
			'' AS sensitivity,
			'' AS destination_kind,
			a.created_at
		FROM audit_logs a
		WHERE a.action IN ('memory.note.superseded', 'memory.note.reverted', 'memory.note.deleted')
		  AND COALESCE(a.payload_json, '') <> ?
		  AND NOT EXISTS (
			SELECT 1 FROM memory_traces mt2
			WHERE mt2.note_id = COALESCE(a.target, '')
			  AND mt2.created_at = a.created_at
			  AND mt2.event_kind = CASE a.action
				WHEN 'memory.note.superseded' THEN 'superseded'
				WHEN 'memory.note.reverted' THEN 'reverted'
				WHEN 'memory.note.deleted' THEN 'deleted'
			  END
		  )
		`)
		args = append(args, scrubbedAuditPayload)
		if input.NoteID != "" {
			sb.WriteString(` AND a.target = ?`)
			args = append(args, input.NoteID)
		}
		if input.EventKind != "" {
			var auditAction string
			switch input.EventKind {
			case MemoryTraceEventSuperseded:
				auditAction = "memory.note.superseded"
			case MemoryTraceEventReverted:
				auditAction = "memory.note.reverted"
			case MemoryTraceEventDeleted:
				auditAction = "memory.note.deleted"
			}
			sb.WriteString(` AND a.action = ?`)
			args = append(args, auditAction)
		}
		sb.WriteString(`) combined WHERE 1=1`)
		if input.After != nil {
			sb.WriteString(` AND (combined.created_at < ? OR (combined.created_at = ? AND combined.id < ?))`)
			args = append(args, input.After.CreatedAt, input.After.CreatedAt, input.After.TraceID)
		}
		sb.WriteString(` ORDER BY combined.created_at DESC, combined.id DESC LIMIT ?`)
	} else {
		sb.WriteString(` ORDER BY mt.created_at DESC, mt.id DESC LIMIT ?`)
	}
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]MemoryTrace, 0, min(limit, DefaultMemoryTraceLimit))
	for rows.Next() {
		var tr MemoryTrace
		if err := rows.Scan(
			&tr.TraceID,
			&tr.SessionID,
			&tr.RunID,
			&tr.EventKind,
			&tr.SourceKind,
			&tr.Reason,
			&tr.ScoreBucket,
			&tr.Rank,
			&tr.NoteID,
			&tr.CandidateID,
			&tr.RevisionID,
			&tr.MessageID,
			&tr.ToolEvidenceID,
			&tr.TargetTier,
			&tr.Sensitivity,
			&tr.DestinationKind,
			&tr.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Enrich standalone vault audit rows with content-free revision/candidate
	// IDs from their non-scrubbed JSON payload (if present).
	for i := range out {
		if !strings.HasPrefix(out[i].TraceID, "memtr_audit_") {
			continue
		}
		auditID := strings.TrimPrefix(out[i].TraceID, "memtr_audit_")
		var payloadJSON string
		if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(payload_json, '') FROM audit_logs WHERE id = ?`, auditID).Scan(&payloadJSON); err != nil || payloadJSON == "" {
			continue
		}
		var parsed map[string]any
		if json.Unmarshal([]byte(payloadJSON), &parsed) != nil {
			continue
		}
		if revID, ok := parsed["revisionId"].(string); ok && len(revID) <= 128 {
			out[i].RevisionID = revID
		}
		if candID, ok := parsed["candidateId"].(string); ok && len(candID) <= 128 {
			out[i].CandidateID = candID
		}
		if _, ok := parsed["supersededByNoteId"].(string); ok && out[i].EventKind == MemoryTraceEventSuperseded {
			out[i].Reason = MemoryTraceReasonSupersededByNewer
		}
	}
	return out, nil
}

// ListInboundMCPClientMemoryTraces returns content-free MEM-012 memory
// observability traces strictly owned by clientID's own external_mcp runs
// inside its active allowed sessions. Never exposes desktop user turns, other
// MCP clients' runs, disallowed sessions, or standalone vault audit tombstones.
func (r *Repository) ListInboundMCPClientMemoryTraces(
	ctx context.Context,
	clientID string,
	allowedSessionIDs []string,
	input ListMemoryTracesInput,
) ([]MemoryTrace, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" || len(allowedSessionIDs) == 0 {
		return []MemoryTrace{}, nil
	}
	limit := input.Limit
	if limit <= 0 {
		limit = DefaultMemoryTraceLimit
	}
	if limit > MaxMemoryTraceLimit+1 {
		limit = MaxMemoryTraceLimit + 1
	}
	if input.EventKind != "" {
		if _, ok := validMemoryTraceEvents[input.EventKind]; !ok {
			return nil, fmt.Errorf("%w: unsupported event_kind %q", ErrInvalidMemoryTrace, input.EventKind)
		}
	}

	targetSessions := allowedSessionIDs
	if input.SessionID != "" {
		if !slices.Contains(allowedSessionIDs, input.SessionID) {
			return []MemoryTrace{}, nil
		}
		targetSessions = []string{input.SessionID}
	}

	placeholders := make([]string, len(targetSessions))
	args := make([]any, 0, len(targetSessions)+6)
	for i, sid := range targetSessions {
		placeholders[i] = "?"
		args = append(args, sid)
	}

	var sb strings.Builder
	sb.WriteString(`
		SELECT
			mt.id,
			mt.session_id,
			COALESCE(mt.run_id, '') AS run_id,
			mt.event_kind,
			mt.source_kind,
			mt.reason,
			mt.score_bucket,
			mt.rank,
			mt.note_id,
			mt.candidate_id,
			mt.revision_id,
			COALESCE(mt.message_id, '') AS message_id,
			COALESCE(mt.tool_evidence_id, '') AS tool_evidence_id,
			mt.target_tier,
			mt.sensitivity,
			mt.destination_kind,
			mt.created_at
		FROM memory_traces mt
		JOIN sessions s ON s.id = mt.session_id AND s.deletion_state = 'active'
		JOIN agent_runs r ON r.id = mt.run_id
		JOIN jobs j ON j.run_id = r.id
		WHERE mt.session_id IN (` + strings.Join(placeholders, ",") + `)
		  AND mt.run_id IS NOT NULL
		  AND r.trigger_origin = ?
		  AND json_extract(j.payload_json, '$.memoryDestination.destinationKind') = ?
		  AND json_extract(j.payload_json, '$.memoryDestination.destination') = ?
		  AND NOT (
			mt.event_kind = 'suppressed' AND (
				mt.target_tier = 'belief' OR
				mt.reason IN (
					'sensitivity_local_only',
					'sensitivity_remote_ok',
					'sensitivity_blocked',
					'withdrawn',
					'superseded'
				)
			)
		  )
	`)
	args = append(args, RunTriggerOriginExternalMCP, backendegress.DestinationMCPExport, clientID)

	if input.RunID != "" {
		sb.WriteString(` AND mt.run_id = ?`)
		args = append(args, input.RunID)
	}
	if input.EventKind != "" {
		sb.WriteString(` AND mt.event_kind = ?`)
		args = append(args, input.EventKind)
	}
	sb.WriteString(` ORDER BY mt.created_at DESC, mt.id DESC LIMIT ?`)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]MemoryTrace, 0, min(limit, DefaultMemoryTraceLimit))
	for rows.Next() {
		var tr MemoryTrace
		if err := rows.Scan(
			&tr.TraceID,
			&tr.SessionID,
			&tr.RunID,
			&tr.EventKind,
			&tr.SourceKind,
			&tr.Reason,
			&tr.ScoreBucket,
			&tr.Rank,
			&tr.NoteID,
			&tr.CandidateID,
			&tr.RevisionID,
			&tr.MessageID,
			&tr.ToolEvidenceID,
			&tr.TargetTier,
			&tr.Sensitivity,
			&tr.DestinationKind,
			&tr.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
