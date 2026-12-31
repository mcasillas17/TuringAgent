package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
)

const (
	RecallMatchModeTerms  = "terms"
	RecallMatchModePhrase = "phrase"

	MaxRecallTerms        = 12
	MaxRecallTermBytes    = 256
	MaxSemanticQueryBytes = 1024
	DefaultRecallLimit    = 40
	MaxRecallLimit        = 100

	minSemanticCosine   = 0.55
	maxSemanticScanRows = 2000

	// minCJKPartialCoverage requires at least 30% of a long unspaced CJK query's
	// bigrams (and at least 2 distinct bigrams) to overlap before admitting a
	// partial match, preventing boilerplate tail overlap (e.g. "在哪里") from
	// flooding results.
	minCJKPartialCoverage = 0.30
)

var ErrInvalidRecallRequest = errors.New("invalid recall request")

// RecallMessagesInput is the validated structured recall query accepted by the
// repository for one-call server-ranked recall (MEM-004, MEM-016, MEM-013,
// MEM-015).
type RecallMessagesInput struct {
	Terms               []string
	MatchMode           string
	IncludeSessionID    string
	ExcludeSessionID    string
	CurrentSessionID    string
	Roles               []string
	ContentTypes        []string
	CreatedAfter        *time.Time
	CreatedBefore       *time.Time
	Limit               int
	SemanticQuery       string
	Embedder            embeddings.Embedder
	RunID               string
	ExcludeToolEvidence bool
}

// RecallHit is one server-ranked recall candidate.
type RecallHit struct {
	Message      Message
	Score        float64
	MatchedTerms int
	Snippet      string
	MatchSources []string
	ToolEvidence *ToolEvidence
}

type validatedRecallInput struct {
	terms               []string
	matchMode           string
	includeSessionID    string
	excludeSessionID    string
	currentSessionID    string
	roles               []string
	contentTypes        []string
	createdAfter        *time.Time
	createdBefore       *time.Time
	limit               int
	semanticQuery       string
	embedder            embeddings.Embedder
	runID               string
	excludeToolEvidence bool
}

func validateRecallInput(input RecallMessagesInput) (validatedRecallInput, error) {
	mode := input.MatchMode
	if mode == "" {
		mode = RecallMatchModeTerms
	}
	if mode != RecallMatchModeTerms && mode != RecallMatchModePhrase {
		return validatedRecallInput{}, fmt.Errorf("%w: unsupported match_mode %q", ErrInvalidRecallRequest, mode)
	}
	limit := input.Limit
	if limit == 0 {
		limit = DefaultRecallLimit
	}
	if limit < 1 || limit > MaxRecallLimit {
		return validatedRecallInput{}, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidRecallRequest, MaxRecallLimit)
	}
	if len(input.Terms) > MaxRecallTerms {
		return validatedRecallInput{}, fmt.Errorf("%w: at most %d terms allowed", ErrInvalidRecallRequest, MaxRecallTerms)
	}
	seenTerms := make(map[string]struct{}, len(input.Terms))
	terms := make([]string, 0, len(input.Terms))
	for _, raw := range input.Terms {
		if strings.ContainsRune(raw, 0) || !utf8.ValidString(raw) {
			return validatedRecallInput{}, fmt.Errorf("%w: term must be valid UTF-8 without NUL", ErrInvalidRecallRequest)
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || len(trimmed) > MaxRecallTermBytes {
			return validatedRecallInput{}, fmt.Errorf("%w: each term must be 1..%d bytes", ErrInvalidRecallRequest, MaxRecallTermBytes)
		}
		if _, dup := seenTerms[trimmed]; dup {
			continue
		}
		seenTerms[trimmed] = struct{}{}
		terms = append(terms, trimmed)
	}
	if strings.ContainsRune(input.SemanticQuery, 0) || !utf8.ValidString(input.SemanticQuery) || len(input.SemanticQuery) > MaxSemanticQueryBytes {
		return validatedRecallInput{}, fmt.Errorf("%w: semantic_query must be valid UTF-8 within %d bytes", ErrInvalidRecallRequest, MaxSemanticQueryBytes)
	}
	semanticQuery := strings.TrimSpace(input.SemanticQuery)
	if len(terms) == 0 && semanticQuery == "" {
		return validatedRecallInput{}, fmt.Errorf("%w: at least one term or semantic_query is required", ErrInvalidRecallRequest)
	}
	if input.CurrentSessionID != "" && (input.IncludeSessionID != "" || input.ExcludeSessionID != "") {
		return validatedRecallInput{}, fmt.Errorf("%w: current_session_id conflicts with include_session_id and exclude_session_id", ErrInvalidRecallRequest)
	}
	if input.CreatedAfter != nil && input.CreatedBefore != nil && input.CreatedAfter.After(*input.CreatedBefore) {
		return validatedRecallInput{}, fmt.Errorf("%w: created_after must not exceed created_before", ErrInvalidRecallRequest)
	}

	roles, err := validateRecallRoles(input.Roles)
	if err != nil {
		return validatedRecallInput{}, err
	}
	contentTypes, err := validateRecallContentTypes(input.ContentTypes)
	if err != nil {
		return validatedRecallInput{}, err
	}
	return validatedRecallInput{
		terms:               terms,
		matchMode:           mode,
		includeSessionID:    input.IncludeSessionID,
		excludeSessionID:    input.ExcludeSessionID,
		currentSessionID:    input.CurrentSessionID,
		roles:               roles,
		contentTypes:        contentTypes,
		createdAfter:        input.CreatedAfter,
		createdBefore:       input.CreatedBefore,
		limit:               limit,
		semanticQuery:       semanticQuery,
		embedder:            input.Embedder,
		runID:               strings.TrimSpace(input.RunID),
		excludeToolEvidence: input.ExcludeToolEvidence,
	}, nil
}

func validateRecallRoles(raw []string) ([]string, error) {
	if len(raw) > 4 {
		return nil, fmt.Errorf("%w: too many role filters", ErrInvalidRecallRequest)
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		switch r {
		case "user", "assistant", "system", "tool":
		default:
			return nil, fmt.Errorf("%w: invalid role filter %q", ErrInvalidRecallRequest, r)
		}
		if _, dup := seen[r]; !dup {
			seen[r] = struct{}{}
			out = append(out, r)
		}
	}
	return out, nil
}

func validateRecallContentTypes(raw []string) ([]string, error) {
	if len(raw) > 8 {
		return nil, fmt.Errorf("%w: too many content_type filters", ErrInvalidRecallRequest)
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, ct := range raw {
		if ct == "" || len(ct) > 64 {
			return nil, fmt.Errorf("%w: invalid content_type filter", ErrInvalidRecallRequest)
		}
		for i := 0; i < len(ct); i++ {
			b := ct[i]
			valid := (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_' || b == '-' || b == '.'
			if !valid {
				return nil, fmt.Errorf("%w: invalid content_type filter %q", ErrInvalidRecallRequest, ct)
			}
		}
		if _, dup := seen[ct]; !dup {
			seen[ct] = struct{}{}
			out = append(out, ct)
		}
	}
	return out, nil
}

// RecallMessages runs a single server-ranked recall request supporting
// repeated validated terms, CJK lexical bigrams, role/content-type filters
// (preserving attributed delegation_results by default), time bounds, and
// optional strictly local cosine semantic retrieval with automatic lexical
// fallback.
func (r *Repository) RecallMessages(ctx context.Context, input RecallMessagesInput) ([]RecallHit, error) {
	return r.recallMessages(ctx, input, rand.Reader)
}

func (r *Repository) recallMessages(
	ctx context.Context,
	input RecallMessagesInput,
	entropy io.Reader,
) ([]RecallHit, error) {
	validated, err := validateRecallInput(input)
	if err != nil {
		return nil, err
	}

	// Precompute the optional local semantic query vector once per RPC so
	// dual-scope recall (earlier + current session) embeds the query once.
	var (
		queryVec  []float32
		queryNorm float64
		embedMod  string
	)
	if validated.embedder != nil && validated.matchMode == RecallMatchModeTerms {
		semanticText := validated.semanticQuery
		if semanticText == "" {
			semanticText = strings.Join(validated.terms, " ")
		}
		if semanticText != "" {
			embedCtx, embedCancel := boundedEmbedContext(ctx)
			vec, embedErr := embeddings.EmbedQueryText(embedCtx, validated.embedder, semanticText)
			embedCancel()
			if embedErr == nil {
				if _, norm, encErr := embeddings.EncodeVector(vec); encErr == nil && norm > 0 {
					queryVec = vec
					queryNorm = norm
					embedMod = strings.TrimSpace(validated.embedder.Model())
				}
			}
		}
	}

	start, end, err := newSearchSnippetMarkers(entropy)
	if err != nil {
		return nil, err
	}

	toolEvidenceAllowed := !validated.excludeToolEvidence
	destKind := backendegress.DestinationLocal
	traceSessionID := ""
	remoteToolEvidenceBlocked := false
	if validated.runID != "" {
		allowed, remote, dk, sid, allowErr := r.RunAllowsToolEvidenceRecall(ctx, validated.runID)
		if allowErr != nil {
			return nil, allowErr
		}
		destKind = dk
		traceSessionID = sid
		if !allowed {
			toolEvidenceAllowed = false
			// Record remote_egress_excluded whenever a remote run is barred
			// from recalling matching tool evidence (even if the runtime also
			// sent ExcludeToolEvidence as defense-in-depth).
			remoteToolEvidenceBlocked = remote
		}
	}

	var (
		allHits                []RecallHit
		suppressedToolEvidence []RecallHit
	)
	runScope := func(includeSessionID, excludeSessionID string) ([]RecallHit, error) {
		msgHits, scopeErr := r.recallScope(ctx, validated, includeSessionID, excludeSessionID, queryVec, queryNorm, embedMod, start, end)
		if scopeErr != nil {
			return nil, scopeErr
		}
		if toolEvidenceAllowed {
			evHits, evErr := r.recallToolEvidenceScope(ctx, validated, includeSessionID, excludeSessionID, start, end)
			if evErr != nil {
				return nil, evErr
			}
			return mergeRecallWithToolEvidence(msgHits, evHits, validated.limit), nil
		}
		if remoteToolEvidenceBlocked && traceSessionID != "" {
			if evHits, evErr := r.recallToolEvidenceScope(ctx, validated, includeSessionID, excludeSessionID, start, end); evErr == nil && len(evHits) > 0 {
				suppressedToolEvidence = append(suppressedToolEvidence, evHits...)
			}
		}
		return msgHits, nil
	}

	if validated.currentSessionID != "" {
		earlier, err := runScope("", validated.currentSessionID)
		if err != nil {
			return nil, err
		}
		current, err := runScope(validated.currentSessionID, "")
		if err != nil {
			return nil, err
		}
		allHits = append(earlier, current...)
	} else {
		allHits, err = runScope(validated.includeSessionID, validated.excludeSessionID)
		if err != nil {
			return nil, err
		}
	}

	// Fail-closed flow taint propagation: recalling files.* tool evidence into
	// a run taints that run identically to a direct files.read call so private
	// sandbox data cannot be brokered to an egress-capable specialist via
	// team.ask. If taint recording fails, drop all files.* evidence hits.
	if validated.runID != "" {
		hasFileEvidence := false
		for _, hit := range allHits {
			if hit.ToolEvidence != nil && hit.ToolEvidence.ServerName == "files" {
				hasFileEvidence = true
				break
			}
		}
		if hasFileEvidence {
			if taintErr := r.RecordRunFlowTaint(ctx, validated.runID, backendegress.FlowTaintLocalSandboxFiles); taintErr != nil {
				filtered := make([]RecallHit, 0, len(allHits))
				for _, hit := range allHits {
					if hit.ToolEvidence != nil && hit.ToolEvidence.ServerName == "files" {
						continue
					}
					filtered = append(filtered, hit)
				}
				allHits = filtered
			}
		}
	}

	if validated.runID != "" && traceSessionID != "" {
		r.recordRecallTracesBestEffort(ctx, traceSessionID, validated.runID, destKind, allHits, suppressedToolEvidence)
	}
	return allHits, nil
}

// mergeRecallWithToolEvidence preserves msgHits' exact server-ranked order
// (including MEM-003 recency tie-breaks and exact-vs-partial CJK tiers) and
// appends bounded attributed tool evidence without ever re-sorting conversation
// messages against each other or letting evidence crowd out conversation hits.
func mergeRecallWithToolEvidence(msgHits []RecallHit, evHits []RecallHit, limit int) []RecallHit {
	if len(evHits) == 0 {
		return msgHits
	}
	if len(msgHits) == 0 {
		if len(evHits) > limit {
			return evHits[:limit]
		}
		return evHits
	}
	// Reserve at most 5 slots (and never more than half of limit) for tool
	// evidence when conversation hits are present, while giving leftover slots
	// to evidence when fewer conversation hits matched.
	maxEvReserve := min(5, max(1, limit/2))
	evKeep := min(len(evHits), maxEvReserve)
	msgKeep := len(msgHits)
	if msgKeep+evKeep > limit {
		msgKeep = max(0, limit-evKeep)
	}
	if msgKeep+len(evHits) <= limit {
		evKeep = len(evHits)
	} else {
		evKeep = min(len(evHits), limit-msgKeep)
	}
	merged := make([]RecallHit, 0, msgKeep+evKeep)
	merged = append(merged, msgHits[:msgKeep]...)
	merged = append(merged, evHits[:evKeep]...)
	return merged
}

func (r *Repository) recordRecallTracesBestEffort(
	ctx context.Context,
	sessionID string,
	runID string,
	destKind string,
	hits []RecallHit,
	suppressedEvidence []RecallHit,
) {
	const maxLoggedHits = 12
	inputs := make([]MemoryTraceInput, 0, min(len(hits), maxLoggedHits)+min(len(suppressedEvidence), 6))
	for i, hit := range hits {
		if i >= maxLoggedHits {
			break
		}
		rank := i + 1
		if hit.ToolEvidence != nil {
			inputs = append(inputs, MemoryTraceInput{
				SessionID:       sessionID,
				RunID:           runID,
				EventKind:       MemoryTraceEventRetrieved,
				SourceKind:      MemoryTraceSourceToolEvidence,
				Reason:          MemoryTraceReasonToolEvidenceRecall,
				ScoreBucket:     MemoryTraceScoreBucketFor(MemoryTraceSourceToolEvidence, hit.Score, rank),
				Rank:            rank,
				ToolEvidenceID:  hit.ToolEvidence.EvidenceID,
				TargetTier:      MemoryTraceTierToolEvidence,
				DestinationKind: destKind,
			})
			continue
		}
		sourceKind := primaryRecallSourceKind(hit.MatchSources)
		inputs = append(inputs, MemoryTraceInput{
			SessionID:       sessionID,
			RunID:           runID,
			EventKind:       MemoryTraceEventRetrieved,
			SourceKind:      sourceKind,
			Reason:          MemoryTraceReasonConversationRecall,
			ScoreBucket:     MemoryTraceScoreBucketFor(sourceKind, hit.Score, rank),
			Rank:            rank,
			MessageID:       hit.Message.MessageID,
			TargetTier:      MemoryTraceTierRecall,
			DestinationKind: destKind,
		})
	}
	for i, hit := range suppressedEvidence {
		if i >= 6 || hit.ToolEvidence == nil {
			break
		}
		inputs = append(inputs, MemoryTraceInput{
			SessionID:       sessionID,
			RunID:           runID,
			EventKind:       MemoryTraceEventSuppressed,
			SourceKind:      MemoryTraceSourceToolEvidence,
			Reason:          MemoryTraceReasonRemoteEgressExcluded,
			ToolEvidenceID:  hit.ToolEvidence.EvidenceID,
			TargetTier:      MemoryTraceTierToolEvidence,
			DestinationKind: destKind,
		})
	}
	if len(inputs) == 0 {
		return
	}
	_ = r.RecordMemoryTracesBatch(ctx, inputs)
}

func primaryRecallSourceKind(sources []string) string {
	for _, want := range []string{MemoryTraceSourceToolEvidence, MemoryTraceSourceCJK, MemoryTraceSourceSemantic, MemoryTraceSourceLexical} {
		for _, src := range sources {
			if src == want {
				return want
			}
		}
	}
	return MemoryTraceSourceLexical
}

type recallCandidate struct {
	message             Message
	createdAt           time.Time
	matchedTerms        map[int]struct{}
	exactTerms          map[int]struct{}
	partialMatchedGrams int
	lexicalScore        float64
	semanticScore       float64
	sources             map[string]struct{}
	needle              string
}

func (r *Repository) recallScope(
	ctx context.Context,
	validated validatedRecallInput,
	includeSessionID string,
	excludeSessionID string,
	queryVec []float32,
	queryNorm float64,
	embedModel string,
	markerStart string,
	markerEnd string,
) ([]RecallHit, error) {
	if includeSessionID != "" && includeSessionID == excludeSessionID {
		return []RecallHit{}, nil
	}

	filterSQL, filterArgs := recallVisibilityFilterSQL(
		includeSessionID, excludeSessionID, validated.roles, validated.contentTypes,
		validated.createdAfter, validated.createdBefore,
	)
	perTermLimit := max(validated.limit*4, 160)
	candidates := make(map[string]*recallCandidate)

	recordHit := func(msg Message, termIdx int, exact bool, partialGrams int, scorePart float64, source string, needle string) bool {
		msgTime, ok := withinRecallTimeBounds(msg.CreatedAt, validated.createdAfter, validated.createdBefore)
		if !ok {
			return false
		}
		entry, exists := candidates[msg.MessageID]
		if !exists {
			entry = &recallCandidate{
				message:      msg,
				createdAt:    msgTime,
				matchedTerms: make(map[int]struct{}),
				exactTerms:   make(map[int]struct{}),
				sources:      make(map[string]struct{}),
				needle:       needle,
			}
			candidates[msg.MessageID] = entry
		}
		if termIdx >= 0 {
			entry.matchedTerms[termIdx] = struct{}{}
			if exact {
				entry.exactTerms[termIdx] = struct{}{}
			}
		}
		if partialGrams > entry.partialMatchedGrams {
			entry.partialMatchedGrams = partialGrams
		}
		if scorePart > 0 {
			entry.lexicalScore += scorePart
		}
		if source != "" {
			entry.sources[source] = struct{}{}
		}
		if entry.needle == "" && needle != "" {
			entry.needle = needle
		}
		return true
	}

	// In multi-term PHRASE mode, push the remaining terms into the SQL predicate
	// BEFORE LIMIT so a message matching all phrases is never crowded out by
	// single-term matches above perTermLimit.
	phraseFilterSQL := filterSQL
	phraseFilterArgs := filterArgs
	termsToQuery := validated.terms
	if validated.matchMode == RecallMatchModePhrase && len(validated.terms) > 1 {
		conjSQL, conjArgs := recallPhraseConjunctionSQL(validated.terms[1:])
		phraseFilterSQL += conjSQL
		phraseFilterArgs = append(append([]any(nil), filterArgs...), conjArgs...)
		termsToQuery = validated.terms[:1]
	}

	// 1. Lexical + CJK retrieval for each validated term. Every term is bound as
	// a literal parameter; FTS5 operators cannot be injected.
	for termIdx, term := range termsToQuery {
		hasCJK := containsCJK(term)
		if hasFTS5Token(term) {
			query := `
				SELECT
					m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
					m.content_type, m.sequence, m.created_at,
					bm25(messages_fts)
				FROM messages_fts
				JOIN messages m ON m.rowid = messages_fts.rowid
				JOIN sessions s
				  ON s.id = m.session_id
				 AND s.deletion_state = 'active'
				 AND s.status IN ('active', 'archived')
				 AND s.kind = 'chat'
				WHERE messages_fts MATCH ?` + phraseFilterSQL + `
				ORDER BY bm25(messages_fts), m.id
				LIMIT ?`
			args := make([]any, 0, len(phraseFilterArgs)+2)
			args = append(args, fts5Phrase(term))
			args = append(args, phraseFilterArgs...)
			args = append(args, perTermLimit)

			rows, err := r.db.QueryContext(ctx, query, args...)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var (
					msg      Message
					rawScore float64
				)
				if err := rows.Scan(
					&msg.MessageID, &msg.SessionID, &msg.RunID,
					&msg.Role, &msg.Content, &msg.ContentType,
					&msg.Sequence, &msg.CreatedAt, &rawScore,
				); err != nil {
					_ = rows.Close()
					return nil, err
				}
				if validated.matchMode == RecallMatchModePhrase && !allRecallPhrasesMatch(msg.Content, validated.terms) {
					continue
				}
				norm, err := normalizeSearchScore(rawScore)
				if err != nil {
					_ = rows.Close()
					return nil, err
				}
				bonus := norm
				if hasCJK {
					// Prefer exact whole-token CJK hits over longer substring hits.
					bonus += 2.0
				}
				recordHit(msg, termIdx, true, 0, bonus, "lexical", term)
				if validated.matchMode == RecallMatchModePhrase {
					for extraIdx := 1; extraIdx < len(validated.terms); extraIdx++ {
						recordHit(msg, extraIdx, true, 0, 0, "lexical", "")
					}
				}
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, err
			}
			_ = rows.Close()
		}

		if hasCJK {
			if err := r.recallCJKTerm(ctx, term, termIdx, validated.matchMode, validated.terms, phraseFilterSQL, phraseFilterArgs, perTermLimit, recordHit); err != nil {
				return nil, err
			}
		}
	}

	// In PHRASE mode with multiple terms, every supplied phrase must match.
	if validated.matchMode == RecallMatchModePhrase && len(validated.terms) > 0 {
		for id, candidate := range candidates {
			if len(candidate.matchedTerms) < len(validated.terms) {
				delete(candidates, id)
			}
		}
	}

	// 2. Optional strictly local semantic retrieval (MEM-013), never running in
	// literal PHRASE mode and always respecting the exact same visibility,
	// session-scope, role/content-type, and time-bound predicates.
	if len(queryVec) > 0 && embedModel != "" {
		if err := r.recallSemantic(ctx, queryVec, queryNorm, embedModel, filterSQL, filterArgs, validated.createdAfter, validated.createdBefore, candidates); err != nil {
			// Semantic failures never break lexical recall.
			_ = err
		}
	}

	ordered := make([]*recallCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		ordered = append(ordered, candidate)
	}
	sort.Slice(ordered, func(i, j int) bool {
		ei := len(ordered[i].exactTerms)
		ej := len(ordered[j].exactTerms)
		if ei != ej {
			return ei > ej
		}
		if ei > 0 {
			// Exact lexical/CJK tier: preserve MEM-003 recency tie-break after
			// distinct exact-matched terms, then hybrid score, then ID.
			if !ordered[i].createdAt.Equal(ordered[j].createdAt) {
				return ordered[i].createdAt.After(ordered[j].createdAt)
			}
			si := ordered[i].lexicalScore + 0.5*ordered[i].semanticScore
			sj := ordered[j].lexicalScore + 0.5*ordered[j].semanticScore
			if si != sj {
				return si > sj
			}
			return ordered[i].message.MessageID < ordered[j].message.MessageID
		}
		// Partial CJK bigram-overlap tier: rank by bigram coverage (distinct
		// matched grams) BEFORE recency so newer boilerplate cannot outrank a
		// high-overlap answer.
		li := len(ordered[i].matchedTerms)
		lj := len(ordered[j].matchedTerms)
		if li != lj {
			return li > lj
		}
		if li > 0 {
			if ordered[i].partialMatchedGrams != ordered[j].partialMatchedGrams {
				return ordered[i].partialMatchedGrams > ordered[j].partialMatchedGrams
			}
			if !ordered[i].createdAt.Equal(ordered[j].createdAt) {
				return ordered[i].createdAt.After(ordered[j].createdAt)
			}
			if ordered[i].lexicalScore != ordered[j].lexicalScore {
				return ordered[i].lexicalScore > ordered[j].lexicalScore
			}
			return ordered[i].message.MessageID < ordered[j].message.MessageID
		}
		// Pure semantic tier: highest cosine similarity first, then recency, then ID.
		if ordered[i].semanticScore != ordered[j].semanticScore {
			return ordered[i].semanticScore > ordered[j].semanticScore
		}
		if !ordered[i].createdAt.Equal(ordered[j].createdAt) {
			return ordered[i].createdAt.After(ordered[j].createdAt)
		}
		return ordered[i].message.MessageID < ordered[j].message.MessageID
	})

	hits := make([]RecallHit, 0, min(len(ordered), validated.limit))
	for _, candidate := range ordered {
		if len(hits) >= validated.limit {
			break
		}
		score := candidate.semanticScore
		if len(candidate.matchedTerms) > 0 {
			score = float64(len(candidate.exactTerms))*10.0 + float64(candidate.partialMatchedGrams) + candidate.lexicalScore + candidate.semanticScore
		}
		if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
			return nil, ErrInvalidSearchScore
		}
		snippet, err := buildAnchoredMarkedSnippet(candidate.message.Content, candidate.needle, markerStart, markerEnd)
		if err != nil {
			// A pure semantic hit (for example a legacy whitespace-only row)
			// must never fail a lexical recall request; skip it gracefully.
			if len(candidate.matchedTerms) == 0 {
				continue
			}
			return nil, err
		}
		sources := make([]string, 0, len(candidate.sources))
		for src := range candidate.sources {
			sources = append(sources, src)
		}
		sort.Strings(sources)
		hits = append(hits, RecallHit{
			Message:      candidate.message,
			Score:        score,
			MatchedTerms: len(candidate.matchedTerms),
			Snippet:      snippet,
			MatchSources: sources,
		})
	}
	return hits, nil
}

func recallPhraseConjunctionSQL(extraTerms []string) (string, []any) {
	var sb strings.Builder
	var args []any
	for _, term := range extraTerms {
		if containsCJK(term) {
			grams := cjkBigrams(term)
			if len(grams) > 0 {
				ph := make([]string, len(grams))
				for i, gram := range grams {
					ph[i] = "?"
					args = append(args, gram)
				}
				sb.WriteString(` AND (SELECT COUNT(DISTINCT b2.gram) FROM message_cjk_bigrams b2 WHERE b2.message_id = m.id AND b2.gram IN (` + strings.Join(ph, ",") + `)) = ?`)
				args = append(args, len(grams))
			} else if hasFTS5Token(term) {
				sb.WriteString(` AND m.rowid IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)`)
				args = append(args, fts5Phrase(term))
			}
			for _, tok := range nonCJKTokens(term) {
				sb.WriteString(` AND instr(lower(m.content), lower(?)) > 0`)
				args = append(args, tok)
			}
		} else if hasFTS5Token(term) {
			sb.WriteString(` AND m.rowid IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)`)
			args = append(args, fts5Phrase(term))
		}
	}
	return sb.String(), args
}

func allRecallPhrasesMatch(content string, phrases []string) bool {
	for _, phrase := range phrases {
		if containsCJK(phrase) {
			if !cjkPhraseMatches(content, phrase) {
				return false
			}
		}
	}
	return true
}

func (r *Repository) recallCJKTerm(
	ctx context.Context,
	term string,
	termIdx int,
	matchMode string,
	allTerms []string,
	filterSQL string,
	filterArgs []any,
	perTermLimit int,
	recordHit func(Message, int, bool, int, float64, string, string) bool,
) error {
	grams := cjkBigrams(term)
	if len(grams) == 0 {
		return nil
	}

	// Exact CJK substring match (all bigrams present + exact contiguous check).
	// In TERMS mode on a long CJK query (>= 4 chars / >= 3 distinct bigrams),
	// also admit messages meeting both >= 2 matched bigrams and >= 30% coverage
	// (for example a Chinese/Japanese question or Korean eojeol with particle).
	allowPartialOverlap := matchMode == RecallMatchModeTerms && len(grams) >= 3 && len(nonCJKTokens(term)) == 0
	minGrams := len(grams)
	if allowPartialOverlap {
		minGrams = max(2, int(math.Ceil(float64(len(grams))*minCJKPartialCoverage)))
	}

	placeholders := make([]string, len(grams))
	args := make([]any, 0, len(grams)+len(filterArgs)+6)
	for i, gram := range grams {
		placeholders[i] = "?"
		args = append(args, gram)
	}

	var sb strings.Builder
	sb.WriteString(`
		SELECT
			m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
			m.content_type, m.sequence, m.created_at,
			COUNT(DISTINCT b.gram) AS matched_grams,
			SUM(b.tf) AS total_tf
		FROM message_cjk_bigrams b
		JOIN messages m ON m.id = b.message_id
		JOIN sessions s
		  ON s.id = m.session_id
		 AND s.deletion_state = 'active'
		 AND s.status IN ('active', 'archived')
		 AND s.kind = 'chat'
		WHERE b.gram IN (`)
	sb.WriteString(strings.Join(placeholders, ","))
	sb.WriteString(`)`)
	sb.WriteString(filterSQL)
	args = append(args, filterArgs...)
	for _, tok := range nonCJKTokens(term) {
		sb.WriteString(` AND instr(lower(m.content), lower(?)) > 0`)
		args = append(args, tok)
	}
	sb.WriteString(`
		GROUP BY m.id
		HAVING COUNT(DISTINCT b.gram) >= ?
		ORDER BY matched_grams DESC, total_tf DESC, length(m.content) ASC, m.id ASC
		LIMIT ?`)
	args = append(args, minGrams, perTermLimit)

	rows, err := r.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			msg          Message
			matchedGrams int
			totalTF      int
		)
		if err := rows.Scan(
			&msg.MessageID, &msg.SessionID, &msg.RunID,
			&msg.Role, &msg.Content, &msg.ContentType,
			&msg.Sequence, &msg.CreatedAt, &matchedGrams, &totalTF,
		); err != nil {
			return err
		}
		exact := matchedGrams == len(grams) && cjkPhraseMatches(msg.Content, term)
		if !exact && !allowPartialOverlap {
			continue
		}
		if matchMode == RecallMatchModePhrase && !allRecallPhrasesMatch(msg.Content, allTerms) {
			continue
		}
		runeLen := utf8.RuneCountInString(msg.Content)
		coverage := float64(matchedGrams) / float64(len(grams))
		score := coverage * float64(totalTF) / math.Log2(float64(runeLen)+2.0)
		if exact {
			score += 1.0
		}
		partialGrams := 0
		if !exact {
			partialGrams = matchedGrams
		}
		recordHit(msg, termIdx, exact, partialGrams, score, "cjk", term)
		if matchMode == RecallMatchModePhrase {
			for extraIdx := 1; extraIdx < len(allTerms); extraIdx++ {
				recordHit(msg, extraIdx, true, 0, 0, "cjk", "")
			}
		}
	}
	return rows.Err()
}

func (r *Repository) recallSemantic(
	ctx context.Context,
	queryVec []float32,
	queryNorm float64,
	embedModel string,
	filterSQL string,
	filterArgs []any,
	createdAfter *time.Time,
	createdBefore *time.Time,
	candidates map[string]*recallCandidate,
) error {
	query := `
		SELECT
			m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
			m.content_type, m.sequence, m.created_at,
			e.dimensions, e.content_hash, e.vector_blob, e.norm
		FROM message_embeddings e
		JOIN messages m ON m.id = e.message_id
		JOIN sessions s
		  ON s.id = m.session_id
		 AND s.deletion_state = 'active'
		 AND s.status IN ('active', 'archived')
		 AND s.kind = 'chat'
		WHERE e.model = ?` + filterSQL + `
		ORDER BY m.created_at DESC, m.id ASC
		LIMIT ?`
	args := make([]any, 0, len(filterArgs)+2)
	args = append(args, embedModel)
	args = append(args, filterArgs...)
	args = append(args, maxSemanticScanRows)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			msg         Message
			dims        int
			contentHash string
			blob        []byte
			norm        float64
		)
		if err := rows.Scan(
			&msg.MessageID, &msg.SessionID, &msg.RunID,
			&msg.Role, &msg.Content, &msg.ContentType,
			&msg.Sequence, &msg.CreatedAt,
			&dims, &contentHash, &blob, &norm,
		); err != nil {
			return err
		}
		if dims != len(queryVec) || contentHash != embeddings.ContentHash(msg.Content) {
			continue
		}
		msgTime, ok := withinRecallTimeBounds(msg.CreatedAt, createdAfter, createdBefore)
		if !ok {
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
		entry, exists := candidates[msg.MessageID]
		if !exists {
			entry = &recallCandidate{
				message:      msg,
				createdAt:    msgTime,
				matchedTerms: make(map[int]struct{}),
				sources:      make(map[string]struct{}),
			}
			candidates[msg.MessageID] = entry
		}
		if sim > entry.semanticScore {
			entry.semanticScore = sim
		}
		entry.sources["semantic"] = struct{}{}
	}
	return rows.Err()
}

// recallVisibilityFilterSQL builds the parameterized scope, role/content-type,
// and coarse SQL time-bound fragment shared identically by FTS5, CJK bigram,
// and semantic queries BEFORE LIMIT. Go's withinRecallTimeBounds then applies
// exact nanosecond comparison using persisttime.ParseLegacy.
func recallVisibilityFilterSQL(
	includeSessionID string,
	excludeSessionID string,
	roles []string,
	contentTypes []string,
	createdAfter *time.Time,
	createdBefore *time.Time,
) (string, []any) {
	var sb strings.Builder
	var args []any

	// PRO-001: third-party GitHub watch excerpts and attached watch-thread
	// sessions never enter recall until explicitly detached by the owner.
	sb.WriteString(` AND m.content_type <> 'watch_event' AND NOT EXISTS (SELECT 1 FROM watch_threads wt WHERE wt.session_id = s.id)`)

	if includeSessionID != "" {
		sb.WriteString(` AND m.session_id = ?`)
		args = append(args, includeSessionID)
	}
	if excludeSessionID != "" {
		sb.WriteString(` AND m.session_id <> ?`)
		args = append(args, excludeSessionID)
	}
	if createdAfter != nil {
		// 1-second safety margin preserves exact sub-second boundary checks in Go
		// while still eliminating out-of-range rows before SQL LIMIT.
		sb.WriteString(` AND julianday(m.created_at) >= julianday(?) - (1.0 / 86400.0)`)
		args = append(args, FormatTimestamp(createdAfter.UTC()))
	}
	if createdBefore != nil {
		sb.WriteString(` AND julianday(m.created_at) <= julianday(?) + (1.0 / 86400.0)`)
		args = append(args, FormatTimestamp(createdBefore.UTC()))
	}

	if len(roles) == 0 && len(contentTypes) == 0 {
		// Default fail-closed recallable set: ordinary user/assistant turns plus
		// Wave 1 attributed specialist delegation_results.
		sb.WriteString(` AND ((m.role IN ('user', 'assistant') AND m.content_type IN ('', 'text')) OR (m.role = 'system' AND m.content_type = ?))`)
		args = append(args, backendegress.DelegationResultsContentType)
		return sb.String(), args
	}

	if len(roles) > 0 {
		ph := make([]string, len(roles))
		for i, role := range roles {
			ph[i] = "?"
			args = append(args, role)
		}
		sb.WriteString(` AND m.role IN (` + strings.Join(ph, ",") + `)`)
	}
	if len(contentTypes) > 0 {
		expanded := make([]string, 0, len(contentTypes)+1)
		for _, ct := range contentTypes {
			expanded = append(expanded, ct)
			if ct == "text" {
				expanded = append(expanded, "")
			}
		}
		ph := make([]string, len(expanded))
		for i, ct := range expanded {
			ph[i] = "?"
			args = append(args, ct)
		}
		sb.WriteString(` AND m.content_type IN (` + strings.Join(ph, ",") + `)`)
	} else {
		// Explicit roles without content_types still fail closed on unattributed
		// system rows (preserving only text turns and delegation_results).
		sb.WriteString(` AND (m.role <> 'system' OR m.content_type = ?)`)
		args = append(args, backendegress.DelegationResultsContentType)
	}
	return sb.String(), args
}

// boundedEmbedContext reserves at least half of any caller deadline for lexical
// SQL work without capping a caller's configured LocalEmbeddingsTimeoutMS when
// the caller supplies a generous deadline (or no deadline).
func boundedEmbedContext(parent context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := parent.Deadline()
	if !ok {
		return parent, func() {}
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return context.WithTimeout(parent, 0)
	}
	return context.WithTimeout(parent, remaining/2)
}

func withinRecallTimeBounds(createdAtText string, after, before *time.Time) (time.Time, bool) {
	parsed, err := persisttime.ParseLegacy(createdAtText)
	if err != nil {
		if after != nil || before != nil {
			return time.Time{}, false
		}
		return time.Time{}, true
	}
	if after != nil && parsed.Before(*after) {
		return time.Time{}, false
	}
	if before != nil && !parsed.Before(*before) {
		return time.Time{}, false
	}
	return parsed, true
}
