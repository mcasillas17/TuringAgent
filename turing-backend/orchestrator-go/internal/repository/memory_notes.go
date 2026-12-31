package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// Note statuses mirror the CHECK constraint on memory_notes.status. 'managed'
// notes were written by Turing and may be rewritten by it, 'unmanaged' notes
// were hand-written in the vault and are read-only to Turing, and 'withdrawn'
// marks a note whose supporting evidence is gone.
const (
	MemoryNoteStatusManaged   = string(memoryfiles.NoteStatusManaged)
	MemoryNoteStatusUnmanaged = string(memoryfiles.NoteStatusUnmanaged)
	MemoryNoteStatusWithdrawn = "withdrawn"
)

const (
	// maxMemorySearchLimit caps one search page. Search is discovery over the
	// user's own memory, not an export of it.
	maxMemorySearchLimit = 50
	// maxMemorySearchQueryBytes bounds the query text before it reaches FTS5.
	maxMemorySearchQueryBytes = 512
)

var (
	// ErrMemoryNoteNotFound reports a note identity with no row in the index.
	ErrMemoryNoteNotFound = errors.New("memory note not found")
	// ErrMemoryNoteWithdrawn refuses a read of a note the index does not
	// answer from. It is the read-side half of the withdrawal search already
	// performs: a note whose conversations were deleted is kept, because the
	// user accepted it, but nothing may answer with it as if it were still
	// grounded — including a caller that still holds its identity from before
	// the withdrawal.
	ErrMemoryNoteWithdrawn = errors.New("memory note is not in a state a read answers from")

	// ErrMemorySearchQuery refuses a search whose bounds are outside what this
	// repository will run. A refusal is deliberate: silently clamping a limit
	// makes a caller believe it saw everything.
	ErrMemorySearchQuery = errors.New("memory search query is not valid")
	// ErrMemorySensitivityBlocked refuses a belief read whose sensitivity class
	// excludes the destination (and no explicit allow override applies).
	ErrMemorySensitivityBlocked = errors.New("memory note sensitivity excludes this destination")
	// ErrMemoryNoteSuperseded refuses a current-belief read of a note that has
	// been superseded by a newer belief.
	ErrMemoryNoteSuperseded = errors.New("memory note has been superseded by another belief")
	// ErrMemoryRevisionNotFound reports a revision id with no matching row on
	// the requested note.
	ErrMemoryRevisionNotFound = errors.New("memory note revision not found")
	// ErrMemoryRevisionInvalid refuses a malformed revision or supersession
	// request (missing CAS token, empty replacement, over-long reason, or
	// self-supersession).
	ErrMemoryRevisionInvalid = errors.New("memory note revision request is not valid")
)

// MemoryNote is one row of the note index: a copy of what a file said the last
// time a pass read it, plus the identity, sensitivity, and status the sidecar
// owns. It is deliberately disposable — the file is the memory, and this can
// be rebuilt from the vault at any time.
type MemoryNote struct {
	NoteID             string
	Path               string
	Content            string
	ContentHash        string
	Status             string
	Sensitivity        string
	CurrentRevisionID  string
	SupersededByNoteID string
	SupersededAt       string
	CreatedAt          string
	UpdatedAt          string
}

func (n MemoryNote) IsSuperseded() bool {
	return n.SupersededAt != "" || n.SupersededByNoteID != ""
}

// MemorySearchScope identifies where search/read results may travel. Empty
// DestinationKind defaults to local. When NoteOverridesBound is true, an
// explicit destination override may widen access only for note IDs present in
// AllowedNoteOverrides (the exact set frozen when egress consent was granted).
type MemorySearchScope struct {
	DestinationKind      string
	Destination          string
	NoteOverridesBound   bool
	AllowedNoteOverrides []string
}

// MemorySearchHit pairs a matched note with retrieval provenance and whether
// an explicit destination sensitivity override was required to include it.
type MemorySearchHit struct {
	Note         MemoryNote
	OverrideUsed bool
	MatchSource  string
	Score        float64
}

// SuppressedMemoryNote identifies a belief note that matched a search query
// lexically but was excluded by lifecycle status (withdrawn/superseded) or
// destination sensitivity policy. Strictly content-free for MEM-012 traces.
type SuppressedMemoryNote struct {
	NoteID      string
	Reason      string
	Sensitivity string
}

// SearchMemoryNotes searches accepted memory for local use.
func (r *Repository) SearchMemoryNotes(ctx context.Context, query string, limit int) ([]MemoryNote, error) {
	hits, err := r.SearchMemoryNotesScoped(ctx, query, limit, MemorySearchScope{
		DestinationKind: backendegress.DestinationLocal,
	})
	if err != nil {
		return nil, err
	}
	notes := make([]MemoryNote, len(hits))
	for index, hit := range hits {
		notes[index] = hit.Note
	}
	return notes, nil
}

// SearchMemoryNotesScoped searches accepted memory filtered by destination
// sensitivity rules and explicit destination overrides. Unknown destinations
// fail closed to an empty result.
func (r *Repository) SearchMemoryNotesScoped(ctx context.Context, query string, limit int, scope MemorySearchScope) ([]MemorySearchHit, error) {
	return r.SearchMemoryNotesHybrid(ctx, query, limit, scope, nil)
}

// SearchMemoryNotesHybrid searches accepted memory using FTS5, explicit CJK
// bigrams (MEM-016), and optional strictly local semantic cosine retrieval
// (MEM-013) under the exact same destination sensitivity and override policy.
// When embedder is nil, fails, or times out, it returns lexical matches only.
func (r *Repository) SearchMemoryNotesHybrid(
	ctx context.Context,
	query string,
	limit int,
	scope MemorySearchScope,
	embedder embeddings.Embedder,
) ([]MemorySearchHit, error) {
	if limit <= 0 || limit > maxMemorySearchLimit {
		return nil, fmt.Errorf("%w: limit is outside 1..%d", ErrMemorySearchQuery, maxMemorySearchLimit)
	}
	if len(query) > maxMemorySearchQueryBytes {
		return nil, fmt.Errorf("%w: query exceeds %d bytes", ErrMemorySearchQuery, maxMemorySearchQueryBytes)
	}
	// NUL bytes cannot reach FTS5, and a query with no token at all matches
	// nothing — that is an empty result, not a failure.
	sanitized := strings.ReplaceAll(query, "\x00", " ")
	if !hasFTS5Token(sanitized) {
		return []MemorySearchHit{}, nil
	}
	destKind := scope.DestinationKind
	if destKind == "" {
		destKind = backendegress.DestinationLocal
	}
	if destKind != backendegress.DestinationLocal && !backendegress.ValidSensitivityDestinationKind(destKind) {
		return []MemorySearchHit{}, nil
	}
	normDest := strings.TrimSpace(scope.Destination)
	if destKind == backendegress.DestinationRemoteModel {
		normDest = strings.ToLower(normDest)
	}

	hits, err := r.searchMemoryNotesFTS(ctx, sanitized, limit, destKind, normDest, scope)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(hits))
	for _, hit := range hits {
		seen[hit.Note.NoteID] = struct{}{}
	}

	if containsCJK(sanitized) && len(hits) < limit {
		cjkHits, err := r.searchMemoryNotesCJK(ctx, sanitized, limit-len(hits), destKind, normDest, scope, seen)
		if err != nil {
			return nil, err
		}
		for _, hit := range cjkHits {
			seen[hit.Note.NoteID] = struct{}{}
			hits = append(hits, hit)
		}
	}

	if embedder != nil && len(hits) < limit {
		semanticHits := r.searchMemoryNotesSemantic(ctx, sanitized, limit-len(hits), destKind, normDest, scope, seen, embedder)
		hits = append(hits, semanticHits...)
	}

	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

func noteSensitivityClause(destKind string, scope MemorySearchScope) (string, []any, error) {
	sensitivityPredicate := `n.sensitivity = 'agent_shareable'`
	if destKind == backendegress.DestinationRemoteModel {
		sensitivityPredicate = `n.sensitivity IN ('remote_ok', 'agent_shareable')`
	}
	if !scope.NoteOverridesBound {
		return `(ov.allowed = 1 OR (ov.allowed IS NULL AND ` + sensitivityPredicate + `))`, nil, nil
	}
	allowed := scope.AllowedNoteOverrides
	if allowed == nil {
		allowed = []string{}
	}
	allowedJSON, err := json.Marshal(allowed)
	if err != nil {
		return "", nil, err
	}
	return `((ov.allowed = 1 AND n.id IN (SELECT value FROM json_each(?))) OR ((ov.allowed IS NULL OR ov.allowed = 1) AND ` + sensitivityPredicate + `))`, []any{string(allowedJSON)}, nil
}

func (r *Repository) searchMemoryNotesFTS(
	ctx context.Context,
	sanitized string,
	limit int,
	destKind string,
	normDest string,
	scope MemorySearchScope,
) ([]MemorySearchHit, error) {
	if destKind == backendegress.DestinationLocal {
		rows, err := r.db.QueryContext(ctx, `
			SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
			       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
			       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at,
			       bm25(memory_notes_fts)
			FROM memory_notes_fts
			JOIN memory_notes n ON n.rowid = memory_notes_fts.rowid
			WHERE memory_notes_fts MATCH ?
			  AND n.status IN (?, ?)
			  AND n.superseded_at IS NULL
			  AND n.superseded_by_note_id IS NULL
			  AND n.path LIKE ? ESCAPE '\'
			ORDER BY bm25(memory_notes_fts), n.id
			LIMIT ?
		`,
			fts5Phrase(sanitized),
			MemoryNoteStatusManaged,
			MemoryNoteStatusUnmanaged,
			memoryfiles.BeliefsDirName+"/%",
			limit,
		)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		hits := make([]MemorySearchHit, 0, limit)
		for rows.Next() {
			var (
				note     MemoryNote
				rawScore float64
			)
			if err := rows.Scan(
				&note.NoteID, &note.Path, &note.Content, &note.ContentHash,
				&note.Status, &note.Sensitivity,
				&note.CurrentRevisionID, &note.SupersededByNoteID,
				&note.SupersededAt, &note.CreatedAt, &note.UpdatedAt,
				&rawScore,
			); err != nil {
				return nil, err
			}
			norm, _ := normalizeSearchScore(rawScore)
			hits = append(hits, MemorySearchHit{
				Note:        note,
				MatchSource: MemoryTraceSourceLexical,
				Score:       norm,
			})
		}
		return hits, rows.Err()
	}

	clause, clauseArgs, err := noteSensitivityClause(destKind, scope)
	if err != nil {
		return nil, err
	}
	querySQL := `
		SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
		       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
		       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at,
		       COALESCE(ov.allowed, -1), bm25(memory_notes_fts)
		FROM memory_notes_fts
		JOIN memory_notes n ON n.rowid = memory_notes_fts.rowid
		LEFT JOIN memory_sensitivity_overrides ov
		  ON ov.target_kind = 'note'
		 AND ov.target_id = n.id
		 AND ov.destination_kind = ?
		 AND ov.destination = ?
		 AND ? <> ''
		WHERE memory_notes_fts MATCH ?
		  AND n.status IN (?, ?)
		  AND n.superseded_at IS NULL
		  AND n.superseded_by_note_id IS NULL
		  AND n.path LIKE ? ESCAPE '\'
		  AND ` + clause + `
		ORDER BY bm25(memory_notes_fts), n.id
		LIMIT ?
	`
	queryArgs := []any{
		destKind,
		normDest,
		normDest,
		fts5Phrase(sanitized),
		MemoryNoteStatusManaged,
		MemoryNoteStatusUnmanaged,
		memoryfiles.BeliefsDirName + "/%",
	}
	queryArgs = append(queryArgs, clauseArgs...)
	queryArgs = append(queryArgs, limit)
	rows, err := r.db.QueryContext(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	hits := make([]MemorySearchHit, 0, limit)
	for rows.Next() {
		var (
			note            MemoryNote
			overrideAllowed int
			rawScore        float64
		)
		if err := rows.Scan(
			&note.NoteID, &note.Path, &note.Content, &note.ContentHash,
			&note.Status, &note.Sensitivity,
			&note.CurrentRevisionID, &note.SupersededByNoteID,
			&note.SupersededAt, &note.CreatedAt, &note.UpdatedAt,
			&overrideAllowed, &rawScore,
		); err != nil {
			return nil, err
		}
		norm, _ := normalizeSearchScore(rawScore)
		overrideUsed := overrideAllowed == 1 && !backendegress.SensitivityPermitsDestination(note.Sensitivity, destKind)
		hits = append(hits, MemorySearchHit{
			Note:         note,
			OverrideUsed: overrideUsed,
			MatchSource:  MemoryTraceSourceLexical,
			Score:        norm,
		})
	}
	return hits, rows.Err()
}

func (r *Repository) searchMemoryNotesCJK(
	ctx context.Context,
	sanitized string,
	remaining int,
	destKind string,
	normDest string,
	scope MemorySearchScope,
	seen map[string]struct{},
) ([]MemorySearchHit, error) {
	grams := cjkBigrams(sanitized)
	if len(grams) == 0 || remaining <= 0 {
		return nil, nil
	}
	placeholders := make([]string, len(grams))
	args := make([]any, 0, len(grams)+10)
	for i, gram := range grams {
		placeholders[i] = "?"
		args = append(args, gram)
	}

	var sb strings.Builder
	if destKind == backendegress.DestinationLocal {
		sb.WriteString(`
			SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
			       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
			       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at, -1
			FROM memory_note_cjk_bigrams b
			JOIN memory_notes n ON n.id = b.note_id
			WHERE b.gram IN (` + strings.Join(placeholders, ",") + `)
			  AND n.status IN (?, ?)
			  AND n.superseded_at IS NULL
			  AND n.superseded_by_note_id IS NULL
			  AND n.path LIKE ? ESCAPE '\'`)
		args = append(args, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged, memoryfiles.BeliefsDirName+"/%")
	} else {
		clause, clauseArgs, err := noteSensitivityClause(destKind, scope)
		if err != nil {
			return nil, err
		}
		sb.WriteString(`
			SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
			       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
			       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at,
			       COALESCE(ov.allowed, -1)
			FROM memory_note_cjk_bigrams b
			JOIN memory_notes n ON n.id = b.note_id
			LEFT JOIN memory_sensitivity_overrides ov
			  ON ov.target_kind = 'note'
			 AND ov.target_id = n.id
			 AND ov.destination_kind = ?
			 AND ov.destination = ?
			 AND ? <> ''
			WHERE b.gram IN (` + strings.Join(placeholders, ",") + `)
			  AND n.status IN (?, ?)
			  AND n.superseded_at IS NULL
			  AND n.superseded_by_note_id IS NULL
			  AND n.path LIKE ? ESCAPE '\'
			  AND ` + clause)
		// Prepend override join args before the WHERE IN placeholders.
		joinArgs := []any{destKind, normDest, normDest}
		args = append(joinArgs, args...)
		args = append(args, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged, memoryfiles.BeliefsDirName+"/%")
		args = append(args, clauseArgs...)
	}
	for _, tok := range nonCJKTokens(sanitized) {
		sb.WriteString(` AND instr(lower(n.content), lower(?)) > 0`)
		args = append(args, tok)
	}
	sb.WriteString(`
		GROUP BY n.id
		HAVING COUNT(DISTINCT b.gram) = ?
		ORDER BY SUM(b.tf) DESC, length(n.content) ASC, n.id ASC
		LIMIT ?`)
	args = append(args, len(grams), max(remaining*4, 100))

	rows, err := r.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	hits := make([]MemorySearchHit, 0, remaining)
	for rows.Next() {
		var note MemoryNote
		var overrideAllowed int
		if err := rows.Scan(
			&note.NoteID, &note.Path, &note.Content, &note.ContentHash,
			&note.Status, &note.Sensitivity,
			&note.CurrentRevisionID, &note.SupersededByNoteID,
			&note.SupersededAt, &note.CreatedAt, &note.UpdatedAt,
			&overrideAllowed,
		); err != nil {
			return nil, err
		}
		if _, exists := seen[note.NoteID]; exists {
			continue
		}
		if !cjkPhraseMatches(note.Content, sanitized) {
			continue
		}
		overrideUsed := destKind != backendegress.DestinationLocal &&
			overrideAllowed == 1 && !backendegress.SensitivityPermitsDestination(note.Sensitivity, destKind)
		hits = append(hits, MemorySearchHit{
			Note:         note,
			OverrideUsed: overrideUsed,
			MatchSource:  MemoryTraceSourceCJK,
			Score:        10.0,
		})
		if len(hits) >= remaining {
			break
		}
	}
	return hits, rows.Err()
}

func (r *Repository) searchMemoryNotesSemantic(
	ctx context.Context,
	query string,
	remaining int,
	destKind string,
	normDest string,
	scope MemorySearchScope,
	seen map[string]struct{},
	embedder embeddings.Embedder,
) []MemorySearchHit {
	if remaining <= 0 || embedder == nil {
		return nil
	}
	model := strings.TrimSpace(embedder.Model())
	if model == "" {
		return nil
	}
	embedCtx, embedCancel := boundedEmbedContext(ctx)
	queryVec, err := embeddings.EmbedQueryText(embedCtx, embedder, query)
	embedCancel()
	if err != nil {
		return nil
	}
	_, queryNorm, err := embeddings.EncodeVector(queryVec)
	if err != nil || queryNorm <= 0 {
		return nil
	}

	var (
		sqlQuery string
		args     []any
	)
	if destKind == backendegress.DestinationLocal {
		sqlQuery = `
			SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
			       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
			       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at,
			       -1, e.dimensions, e.content_hash, e.vector_blob, e.norm
			FROM memory_embeddings e
			JOIN memory_notes n ON n.id = e.note_id
			WHERE e.model = ?
			  AND n.status IN (?, ?)
			  AND n.superseded_at IS NULL
			  AND n.superseded_by_note_id IS NULL
			  AND n.path LIKE ? ESCAPE '\'
			ORDER BY n.updated_at DESC, n.id ASC
			LIMIT ?`
		args = []any{model, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged, memoryfiles.BeliefsDirName + "/%", maxSemanticScanRows}
	} else {
		clause, clauseArgs, err := noteSensitivityClause(destKind, scope)
		if err != nil {
			return nil
		}
		sqlQuery = `
			SELECT n.id, n.path, n.content, n.content_hash, n.status, n.sensitivity,
			       COALESCE(n.current_revision_id, ''), COALESCE(n.superseded_by_note_id, ''),
			       COALESCE(n.superseded_at, ''), n.created_at, n.updated_at,
			       COALESCE(ov.allowed, -1), e.dimensions, e.content_hash, e.vector_blob, e.norm
			FROM memory_embeddings e
			JOIN memory_notes n ON n.id = e.note_id
			LEFT JOIN memory_sensitivity_overrides ov
			  ON ov.target_kind = 'note'
			 AND ov.target_id = n.id
			 AND ov.destination_kind = ?
			 AND ov.destination = ?
			 AND ? <> ''
			WHERE e.model = ?
			  AND n.status IN (?, ?)
			  AND n.superseded_at IS NULL
			  AND n.superseded_by_note_id IS NULL
			  AND n.path LIKE ? ESCAPE '\'
			  AND ` + clause + `
			ORDER BY n.updated_at DESC, n.id ASC
			LIMIT ?`
		args = []any{
			destKind, normDest, normDest,
			model, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged,
			memoryfiles.BeliefsDirName + "/%",
		}
		args = append(args, clauseArgs...)
		args = append(args, maxSemanticScanRows)
	}

	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	type scoredNote struct {
		hit   MemorySearchHit
		score float64
	}
	var candidates []scoredNote
	for rows.Next() {
		var (
			note            MemoryNote
			overrideAllowed int
			dims            int
			storedHash      string
			blob            []byte
			norm            float64
		)
		if err := rows.Scan(
			&note.NoteID, &note.Path, &note.Content, &note.ContentHash,
			&note.Status, &note.Sensitivity,
			&note.CurrentRevisionID, &note.SupersededByNoteID,
			&note.SupersededAt, &note.CreatedAt, &note.UpdatedAt,
			&overrideAllowed, &dims, &storedHash, &blob, &norm,
		); err != nil {
			return nil
		}
		if _, exists := seen[note.NoteID]; exists {
			continue
		}
		if dims != len(queryVec) || storedHash != embeddings.ContentHash(note.Content) {
			continue
		}
		vec, err := embeddings.DecodeVector(blob, dims)
		if err != nil {
			continue
		}
		sim := embeddings.CosineSimilarity(queryVec, queryNorm, vec, norm)
		if sim < minSemanticCosine {
			continue
		}
		overrideUsed := destKind != backendegress.DestinationLocal &&
			overrideAllowed == 1 && !backendegress.SensitivityPermitsDestination(note.Sensitivity, destKind)
		candidates = append(candidates, scoredNote{
			hit: MemorySearchHit{
				Note:         note,
				OverrideUsed: overrideUsed,
				MatchSource:  MemoryTraceSourceSemantic,
				Score:        sim,
			},
			score: sim,
		})
	}
	if rows.Err() != nil || len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].hit.Note.NoteID < candidates[j].hit.Note.NoteID
	})
	if len(candidates) > remaining {
		candidates = candidates[:remaining]
	}
	out := make([]MemorySearchHit, len(candidates))
	for i, c := range candidates {
		out[i] = c.hit
	}
	return out
}

// FindSuppressedMemoryNotes returns bounded, content-free suppression reasons
// for beliefs that lexically matched query but were excluded from hits by
// withdrawn status, supersession, or destination sensitivity rules (MEM-012).
func (r *Repository) FindSuppressedMemoryNotes(
	ctx context.Context,
	query string,
	limit int,
	scope MemorySearchScope,
	returnedIDs map[string]struct{},
) ([]SuppressedMemoryNote, error) {
	if limit <= 0 || limit > maxMemorySearchLimit {
		limit = 10
	}
	if len(query) > maxMemorySearchQueryBytes {
		return nil, nil
	}
	sanitized := strings.ReplaceAll(query, "\x00", " ")
	if !hasFTS5Token(sanitized) {
		return nil, nil
	}
	destKind := scope.DestinationKind
	if destKind == "" {
		destKind = backendegress.DestinationLocal
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT n.id, n.status, n.sensitivity,
		       COALESCE(n.superseded_by_note_id, ''), COALESCE(n.superseded_at, '')
		FROM memory_notes_fts
		JOIN memory_notes n ON n.rowid = memory_notes_fts.rowid
		WHERE memory_notes_fts MATCH ?
		  AND n.path LIKE ? ESCAPE '\'
		ORDER BY bm25(memory_notes_fts), n.id
		LIMIT ?
	`, fts5Phrase(sanitized), memoryfiles.BeliefsDirName+"/%", max(limit*3, 30))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	suppressed := make([]SuppressedMemoryNote, 0, limit)
	for rows.Next() {
		var (
			noteID, status, sensitivity, supersededBy, supersededAt string
		)
		if err := rows.Scan(&noteID, &status, &sensitivity, &supersededBy, &supersededAt); err != nil {
			return nil, err
		}
		if _, returned := returnedIDs[noteID]; returned {
			continue
		}
		normSens := backendegress.NormalizeSensitivity(sensitivity)
		var reason string
		switch {
		case status == MemoryNoteStatusWithdrawn:
			reason = MemoryTraceReasonWithdrawn
		case supersededBy != "" || supersededAt != "":
			reason = MemoryTraceReasonSuperseded
		case destKind != backendegress.DestinationLocal:
			reason = MemorySensitivitySuppressionReason(normSens)
		default:
			continue
		}
		suppressed = append(suppressed, SuppressedMemoryNote{
			NoteID:      noteID,
			Reason:      reason,
			Sensitivity: normSens,
		})
		if len(suppressed) >= limit {
			break
		}
	}
	return suppressed, rows.Err()
}

// MemoryNoteByID reads one index row.
func (r *Repository) MemoryNoteByID(ctx context.Context, noteID string) (MemoryNote, error) {
	return memoryNoteByID(ctx, r.db, noteID)
}

// ReadMemoryBelief serves a belief's current bytes.
//
// There is no path argument and no scope argument. The caller names a stable
// identity; this resolves it through the index it owns, and the vault re-checks
// whatever path comes back against its own beliefs gate before opening
// anything. The bytes come from the file, never from the projection, because
// the user may have edited the note since the last pass.
//
// The index row also decides *whether* there is anything to serve. Search
// already answers only from notes that are managed or unmanaged; a read has to
// hold the same line, because a model that saw a belief before its conversation
// was deleted still has the identity in its context and could hand it straight
// back here. Withdrawing a memory from discovery and leaving it readable by id
// is not withdrawing it. The check is stated as "this is a status a read
// answers from" rather than "this is not withdrawn", so a status this build
// does not recognise fails closed too.
func (r *Repository) ReadMemoryBelief(ctx context.Context, noteID string) (memoryfiles.BeliefDocument, error) {
	vault, err := r.memoryVaultOrError()
	if err != nil {
		return memoryfiles.BeliefDocument{}, err
	}
	if strings.TrimSpace(noteID) == "" {
		return memoryfiles.BeliefDocument{}, fmt.Errorf("%w: a belief is read by identity", ErrMemoryNoteNotFound)
	}
	note, err := memoryNoteByID(ctx, r.db, noteID)
	if err != nil {
		return memoryfiles.BeliefDocument{}, err
	}
	if !memoryNoteStatusIsReadable(note.Status) {
		return memoryfiles.BeliefDocument{}, fmt.Errorf("%w: %s", ErrMemoryNoteWithdrawn, note.Status)
	}
	if note.IsSuperseded() {
		return memoryfiles.BeliefDocument{}, fmt.Errorf("%w: %s", ErrMemoryNoteSuperseded, note.SupersededByNoteID)
	}
	return vault.ReadBeliefByID(ctx, noteID, func(requested string) (string, bool) {
		return resolveMemoryBeliefPath(noteID, note.Path, requested)
	})
}

// ReadMemoryBeliefScoped serves a belief's current bytes only if the freshly
// read file's sensitivity (plus any explicit destination override) permits
// disclosure to scope.
func (r *Repository) ReadMemoryBeliefScoped(ctx context.Context, noteID string, scope MemorySearchScope) (memoryfiles.BeliefDocument, bool, error) {
	doc, err := r.ReadMemoryBelief(ctx, noteID)
	if err != nil {
		return memoryfiles.BeliefDocument{}, false, err
	}
	destKind := scope.DestinationKind
	if destKind == "" || destKind == backendegress.DestinationLocal {
		return doc, false, nil
	}
	effective := string(doc.Sensitivity.EffectiveForBelief())
	allowed, overrideUsed, err := r.EvaluateMemorySensitivity(
		ctx, MemorySensitivityTargetNote, noteID, effective, destKind, scope.Destination,
	)
	if err != nil {
		return memoryfiles.BeliefDocument{}, false, err
	}
	if !allowed {
		return memoryfiles.BeliefDocument{}, false, fmt.Errorf("%w: %s", ErrMemorySensitivityBlocked, effective)
	}
	if overrideUsed && scope.NoteOverridesBound && !slices.Contains(scope.AllowedNoteOverrides, noteID) {
		return memoryfiles.BeliefDocument{}, false, fmt.Errorf("%w: override not bound to run consent", ErrMemorySensitivityBlocked)
	}
	return doc, overrideUsed, nil
}

// SetMemoryNoteSensitivity updates a belief's frontmatter sensitivity class in
// place (byte-preserving) and synchronizes its index row with a content-free
// audit record in one transaction.
//
// Serialized under memoryVaultMutex like reconcile rewrites, compare-and-set
// against the note's indexed content hash, and rolled back on disk if the
// audited database transaction fails so a failed audit can never leave a
// widened file behind.
func (r *Repository) SetMemoryNoteSensitivity(ctx context.Context, noteID string, sensitivity string) (MemoryNote, error) {
	if !backendegress.ValidSensitivity(sensitivity) {
		return MemoryNote{}, fmt.Errorf("%w: %q", ErrMemorySensitivityInvalid, sensitivity)
	}
	if strings.TrimSpace(noteID) == "" {
		return MemoryNote{}, ErrMemoryNoteNotFound
	}
	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	vault, err := r.memoryVaultOrError()
	if err != nil {
		return MemoryNote{}, err
	}
	note, err := memoryNoteByID(ctx, r.db, noteID)
	if err != nil {
		return MemoryNote{}, err
	}
	if !memoryNoteStatusIsReadable(note.Status) {
		return MemoryNote{}, fmt.Errorf("%w: %s", ErrMemoryNoteWithdrawn, note.Status)
	}
	previousSensitivity := backendegress.NormalizeSensitivity(note.Sensitivity)
	rewritten, err := vault.RewriteFrontmatterRefs(ctx, memoryfiles.RewriteFrontmatterRefsRequest{
		RelPath:             note.Path,
		Sensitivity:         memoryfiles.NoteSensitivity(sensitivity),
		ExpectedContentHash: note.ContentHash,
	})
	if err != nil {
		return MemoryNote{}, err
	}
	rollbackFile := func() {
		if !rewritten.Changed {
			return
		}
		restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, restoreErr := vault.RewriteFrontmatterRefs(restoreCtx, memoryfiles.RewriteFrontmatterRefsRequest{
			RelPath:             note.Path,
			Sensitivity:         memoryfiles.NoteSensitivity(previousSensitivity),
			ExpectedContentHash: rewritten.ContentHash,
		}); restoreErr != nil {
			log.Printf("restore sensitivity frontmatter on %s after failed commit: %v", noteID, restoreErr)
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	defer func() { _ = tx.Rollback() }()
	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE memory_notes
		SET content = ?, content_hash = ?, sensitivity = ?, updated_at = ?
		WHERE id = ?
	`, rewritten.Content, rewritten.ContentHash, sensitivity, updatedAt, noteID); err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	payload, err := json.Marshal(map[string]any{
		"targetKind":  MemorySensitivityTargetNote,
		"sensitivity": sensitivity,
	})
	if err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "memory.sensitivity.changed", noteID, string(payload)); err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	updated, err := memoryNoteByID(ctx, tx, noteID)
	if err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	if err := tx.Commit(); err != nil {
		rollbackFile()
		return MemoryNote{}, err
	}
	if r.memoryScanCache != nil {
		r.memoryScanCache.Drop(note.Path)
	}
	return updated, nil
}

// memoryNoteStatusIsReadable is the allowlist, not a denylist. Two statuses are
// memory the user has: one Turing wrote and may rewrite, and one they wrote
// themselves. Everything else — a withdrawal, a status from a newer build, a
// damaged row — is something a read must not answer from.
func memoryNoteStatusIsReadable(status string) bool {
	return status == MemoryNoteStatusManaged || status == MemoryNoteStatusUnmanaged
}

// resolveMemoryBeliefPath answers the vault's path question for exactly one
// identity: the one that was looked up and so authorised by this read.
// Anything else means the vault asked a different question than the one that
// was authorised, and the answer to that is nothing at all.
func resolveMemoryBeliefPath(authorisedID string, authorisedPath string, requested string) (string, bool) {
	if requested != authorisedID {
		return "", false
	}
	return authorisedPath, true
}

// MemoryNoteEvidence is one conversation's support for a note, and how many
// times that conversation cited it. The count is what the vault page shows
// under a belief: "one message said this once" and "five messages said it over
// a year" are different reasons to keep believing something.
type MemoryNoteEvidence struct {
	SessionID string
	Count     int
}

// MemoryNoteEvidence lists the sessions still supporting a note together with
// how much each one supports it. Rows are deleted with their session, so a note
// whose conversations are all gone comes back empty rather than stale.
func (r *Repository) MemoryNoteEvidence(ctx context.Context, noteID string) ([]MemoryNoteEvidence, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT session_id, COUNT(*)
		FROM memory_evidence
		WHERE note_id = ?
		GROUP BY session_id
		ORDER BY session_id
	`, noteID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var evidence []MemoryNoteEvidence
	for rows.Next() {
		var row MemoryNoteEvidence
		if err := rows.Scan(&row.SessionID, &row.Count); err != nil {
			return nil, err
		}
		evidence = append(evidence, row)
	}
	return evidence, rows.Err()
}

// MemoryNoteEvidenceSessions lists the sessions still supporting a note, which
// is the sidecar's answer and the one a frontmatter rewrite is derived from.
func (r *Repository) MemoryNoteEvidenceSessions(ctx context.Context, noteID string) ([]string, error) {
	return memoryNoteEvidenceSessions(ctx, r.db, noteID)
}

func memoryNoteEvidenceSessions(ctx context.Context, q contextQuerier, noteID string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT DISTINCT session_id
		FROM memory_evidence
		WHERE note_id = ?
		ORDER BY session_id
	`, noteID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var sessions []string
	for rows.Next() {
		var sessionID string
		if err := rows.Scan(&sessionID); err != nil {
			return nil, err
		}
		sessions = append(sessions, sessionID)
	}
	return sessions, rows.Err()
}

func memoryNoteByID(ctx context.Context, q rowQuerier, noteID string) (MemoryNote, error) {
	note, err := scanMemoryNote(q.QueryRowContext(ctx, `
		SELECT id, path, content, content_hash, status, sensitivity,
		       COALESCE(current_revision_id, ''), COALESCE(superseded_by_note_id, ''),
		       COALESCE(superseded_at, ''), created_at, updated_at
		FROM memory_notes
		WHERE id = ?
	`, noteID))
	if errors.Is(err, sql.ErrNoRows) {
		return MemoryNote{}, ErrMemoryNoteNotFound
	}
	return note, err
}

func scanMemoryNote(scanner rowScanner) (MemoryNote, error) {
	var note MemoryNote
	if err := scanner.Scan(
		&note.NoteID,
		&note.Path,
		&note.Content,
		&note.ContentHash,
		&note.Status,
		&note.Sensitivity,
		&note.CurrentRevisionID,
		&note.SupersededByNoteID,
		&note.SupersededAt,
		&note.CreatedAt,
		&note.UpdatedAt,
	); err != nil {
		return MemoryNote{}, err
	}
	return note, nil
}

// upsertMemoryNoteTx writes one note's projection. Identity is the key, not the
// path: a note the user renamed in Obsidian is the same memory at a new name,
// and keying on the path would delete it and take its evidence with it.
func upsertMemoryNoteTx(ctx context.Context, tx *sql.Tx, note MemoryNote) error {
	timestamp := now()
	sensitivity := backendegress.NormalizeSensitivity(note.Sensitivity)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			path = excluded.path,
			content = excluded.content,
			content_hash = excluded.content_hash,
			status = excluded.status,
			sensitivity = excluded.sensitivity,
			updated_at = excluded.updated_at
	`, note.NoteID, note.Path, note.Content, note.ContentHash, note.Status, sensitivity, timestamp, timestamp)
	return err
}

// withdrawMemoryNotesLosingLastEvidenceTx marks every belief the session being
// deleted was the last support for, inside the transaction that removes it.
//
// The vault pass already does this, and doing it here as well is not
// duplication — it is the difference between a promise the database keeps and
// one it owes to a filesystem walk. `memory_evidence` cascades with the
// session, so the moment this transaction commits the citations are gone; the
// pass that would notice runs afterwards, outside the transaction, and refuses
// outright on a vault that is unreadable, past the scan bound or simply not
// attached. Between those two facts sits a claim about the user whose every
// conversation they deleted, still `managed` in the index, still returned by
// search, and still readable by identity — which is not a withdrawal at all.
//
// Only the index status is written here. The file in the vault keeps its own
// frontmatter until a pass can rewrite it, because that is a write into the
// user's folder and it is not something to hold a deletion open for. The index
// is what search and reads answer from, and it is the half that can be made
// true transactionally.
//
// "No surviving evidence from another session" is asked of the rows rather than
// of the file: a note two conversations support does not lose its grounding
// because one of them was deleted, and withdrawing it early would take a
// belief the user accepted away over a conversation they were entitled to
// remove.
// It returns the notes it withdrew, which is what the deletion transaction's
// test barrier is handed: a barrier that could only say "something ran" would
// leave the atomicity claim resting on a rollback that looks identical whether
// this ran at all.
func withdrawMemoryNotesLosingLastEvidenceTx(ctx context.Context, tx *sql.Tx, sessionID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT evidence.note_id
		FROM memory_evidence evidence
		JOIN memory_notes note ON note.id = evidence.note_id
		WHERE evidence.session_id = ?
			AND note.status <> ?
			AND NOT EXISTS (
				SELECT 1 FROM memory_evidence surviving
				WHERE surviving.note_id = evidence.note_id
					AND surviving.session_id <> ?
			)
		ORDER BY evidence.note_id
	`, sessionID, MemoryNoteStatusWithdrawn, sessionID)
	if err != nil {
		return nil, err
	}
	var noteIDs []string
	for rows.Next() {
		var noteID string
		if err := rows.Scan(&noteID); err != nil {
			_ = rows.Close()
			return nil, err
		}
		noteIDs = append(noteIDs, noteID)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// Collected first and written second so the audit says exactly what
	// changed. A retry after an unfinished completion re-enters with the
	// evidence already cascaded away, matches nothing, and writes nothing —
	// a log that counted attempts as withdrawals would be one nobody could
	// read the real events out of.
	for _, noteID := range noteIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE memory_notes SET status = ?, updated_at = ? WHERE id = ?
		`, MemoryNoteStatusWithdrawn, now(), noteID); err != nil {
			return nil, err
		}
		if err := recordMemoryReconcileTx(ctx, tx, memoryNoteWithdrawnAction, noteID, "evidence_gone"); err != nil {
			return nil, err
		}
	}
	return noteIDs, nil
}

// still exist. A ref naming a deleted session is dropped here rather than
// attempted: a foreign key failure would abort a heal that is trying to rescue
// a note the user accepted.
func liveSessionRefsTx(ctx context.Context, tx *sql.Tx, refs []string) ([]string, error) {
	live := make([]string, 0, len(refs))
	for _, ref := range sortedUniqueStrings(refs) {
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM sessions WHERE id = ?`, ref).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		live = append(live, ref)
	}
	return live, nil
}

// linkMemoryEvidenceTx records what a note is grounded in, keeping only a hash
// of what each citation supports — never the excerpt itself. It must run after
// the note row exists: evidence is owned by the note, and the foreign key says
// so.
//
// excerptHash digests the content the citation stands behind. It is
// deliberately not a digest of the session id: that would be a fingerprint of
// the conversation, which is already stored in plain text in the column beside
// it, and would say nothing at all about the claim the citation is supposed to
// support. Hashing the note's own bytes keeps the row non-reversible and makes
// it mean something — it names which version of the claim was cited.
//
// Linking is idempotent per (note, session). Two writers legitimately reach the
// same citation — an index refresh healing a belief in the window between a
// promotion moving the file and the transaction that records it, and then the
// promotion itself — and a second row for the same conversation would inflate
// every count of what a memory rests on. The schema has no unique constraint to
// lean on, so the check is stated in the same statement as the insert rather
// than in a read the other writer could interleave with.
func linkMemoryEvidenceTx(ctx context.Context, tx *sql.Tx, noteID string, excerptHash string, liveRefs []string) error {
	return linkMemoryEvidenceWithMessageTx(ctx, tx, noteID, excerptHash, liveRefs, "")
}

func linkMemoryEvidenceWithMessageTx(ctx context.Context, tx *sql.Tx, noteID string, excerptHash string, liveRefs []string, sourceMessageID string) error {
	var msgID sql.NullString
	if trimmed := strings.TrimSpace(sourceMessageID); trimmed != "" {
		msgID = sql.NullString{String: trimmed, Valid: true}
	}
	for _, ref := range liveRefs {
		// Only attach source_message_id if that message actually exists in ref.
		rowMsg := sql.NullString{}
		if msgID.Valid {
			var exists int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE id = ? AND session_id = ?`, msgID.String, ref).Scan(&exists); err != nil {
				return err
			}
			if exists == 1 {
				rowMsg = msgID
			}
		}
		// Deduplicate per (note, session, source_message_id) so a second
		// message in the same conversation that supersedes a belief records
		// its own independent message-level evidence link, while keeping at
		// most one NULL-message legacy link per (note, session).
		if rowMsg.Valid {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO memory_evidence (id, note_id, session_id, source_message_id, excerpt_hash, created_at)
				SELECT ?, ?, ?, ?, ?, ?
				WHERE NOT EXISTS (
					SELECT 1 FROM memory_evidence
					WHERE note_id = ? AND session_id = ? AND source_message_id = ?
				)
			`, ids.New("memev"), noteID, ref, rowMsg, excerptHash, now(), noteID, ref, rowMsg.String); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO memory_evidence (id, note_id, session_id, source_message_id, excerpt_hash, created_at)
				SELECT ?, ?, ?, NULL, ?, ?
				WHERE NOT EXISTS (
					SELECT 1 FROM memory_evidence
					WHERE note_id = ? AND session_id = ?
				)
			`, ids.New("memev"), noteID, ref, excerptHash, now(), noteID, ref); err != nil {
				return err
			}
		}
	}
	return nil
}

// updateMemoryNoteContentTx catches the projection up with a file this pass
// rewrote, without touching the status the same pass just decided.
func updateMemoryNoteContentTx(ctx context.Context, tx *sql.Tx, noteID string, content string, contentHash string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE memory_notes
		SET content = ?, content_hash = ?, updated_at = ?
		WHERE id = ?
	`, content, contentHash, now(), noteID)
	return err
}

func sortedUniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	sort.Strings(unique)
	return unique
}

func equalStringSets(first []string, second []string) bool {
	left := sortedUniqueStrings(first)
	right := sortedUniqueStrings(second)
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
