package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

var (
	// ErrToolEvidenceNotAllowed refuses capturing tool evidence for any tool
	// outside the configured strictly read-only, non-secret allowlist.
	ErrToolEvidenceNotAllowed = errors.New("tool is not allowlisted for attributed tool evidence")
	// ErrToolEvidenceCallNotAuthorized refuses runtime-submitted evidence whose
	// tool_call_id does not match an authorized call on that run.
	ErrToolEvidenceCallNotAuthorized = errors.New("tool_call_id is not an authorized call for this run")
)

// ToolEvidence is one bounded, attributed, untrusted external tool output
// stored for recall (MEM-015). It is never a trusted belief and never enters
// MEM-009 local candidate extraction.
type ToolEvidence struct {
	EvidenceID  string
	SessionID   string
	RunID       string
	ToolCallID  string
	ServerName  string
	ToolName    string
	SourceLabel string
	TrustClass  string
	Content     string
	ContentHash string
	CreatedAt   string
}

// RecordToolEvidenceInput describes one read-only tool output to persist as
// attributed untrusted evidence.
type RecordToolEvidenceInput struct {
	RunID                string
	ApprovalID           string
	ToolCallID           string
	ServerName           string
	ToolName             string
	SourceLabel          string
	Content              string
	RequireToolCallProof bool
}

// SetToolEvidencePolicy configures the allowlist and per-excerpt byte ceiling
// for MEM-015 tool evidence capture. Any ineligible tool name is dropped so
// mutating or secret-bearing tools can never be enabled even programmatically.
func (r *Repository) SetToolEvidencePolicy(allowlist []string, maxBytes int) {
	cleaned := make([]string, 0, len(allowlist))
	seen := make(map[string]struct{}, len(allowlist))
	for _, entry := range allowlist {
		server, tool, ok := strings.Cut(strings.ToLower(strings.TrimSpace(entry)), "/")
		if !ok || !backendegress.IsEligibleToolEvidenceTool(server, tool) {
			continue
		}
		key := backendegress.CanonicalToolEvidenceKey(server, tool)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, key)
	}
	sort.Strings(cleaned)
	if maxBytes <= 0 || maxBytes > backendegress.MaxToolEvidenceBytes {
		maxBytes = backendegress.DefaultToolEvidenceMaxBytes
	}
	r.toolEvidenceMu.Lock()
	r.toolEvidenceAllowlist = cleaned
	r.toolEvidenceMaxBytes = maxBytes
	r.toolEvidenceMu.Unlock()
}

// ToolEvidencePolicy returns a copy of the active allowlist and byte cap.
func (r *Repository) ToolEvidencePolicy() ([]string, int) {
	r.toolEvidenceMu.RLock()
	defer r.toolEvidenceMu.RUnlock()
	out := make([]string, len(r.toolEvidenceAllowlist))
	copy(out, r.toolEvidenceAllowlist)
	maxBytes := r.toolEvidenceMaxBytes
	if maxBytes <= 0 || maxBytes > backendegress.MaxToolEvidenceBytes {
		maxBytes = backendegress.DefaultToolEvidenceMaxBytes
	}
	return out, maxBytes
}

// ToolEvidenceAllowed reports whether (serverName, toolName) is currently
// allowlisted for MEM-015 evidence capture.
func (r *Repository) ToolEvidenceAllowed(serverName string, toolName string) bool {
	allowlist, _ := r.ToolEvidencePolicy()
	return backendegress.ToolEvidenceAllowed(allowlist, serverName, toolName)
}

// RecordToolEvidence persists an allowlisted read-only tool output with full
// provenance and trust_class = 'external_tool_evidence'.
//
// Returns (evidence, true, nil) when a new row was inserted, (existing/zero,
// false, nil) when content was empty, the session is no longer an active chat,
// or the exact (run_id, tool_call_id) was already recorded, and a typed error
// when the tool is not allowlisted or fails tool-call proof.
func (r *Repository) RecordToolEvidence(ctx context.Context, input RecordToolEvidenceInput) (ToolEvidence, bool, error) {
	runID := strings.TrimSpace(input.RunID)
	serverName := strings.ToLower(strings.TrimSpace(input.ServerName))
	toolName := strings.ToLower(strings.TrimSpace(input.ToolName))
	toolCallID := strings.TrimSpace(input.ToolCallID)
	if runID == "" || serverName == "" || toolName == "" {
		return ToolEvidence{}, false, ErrToolEvidenceNotAllowed
	}

	allowlist, maxBytes := r.ToolEvidencePolicy()
	if !backendegress.ToolEvidenceAllowed(allowlist, serverName, toolName) {
		return ToolEvidence{}, false, ErrToolEvidenceNotAllowed
	}
	if serverName == "files" && backendegress.IsSensitiveToolEvidencePath(input.SourceLabel) {
		return ToolEvidence{}, false, nil
	}

	sanitized := backendegress.SanitizeToolEvidenceContent(input.Content, maxBytes)
	if sanitized == "" {
		return ToolEvidence{}, false, nil
	}
	label := backendegress.SanitizeToolEvidenceSourceLabel(input.SourceLabel)
	if label == "" {
		label = backendegress.CanonicalToolEvidenceKey(serverName, toolName)
	}
	sum := sha256.Sum256([]byte(sanitized))
	contentHash := "sha256:" + hex.EncodeToString(sum[:])

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ToolEvidence{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	// Only active chat sessions retain recallable tool evidence; hidden
	// delegation sessions and deleting sessions never accumulate it.
	var sessionID string
	err = tx.QueryRowContext(ctx, `
		SELECT r.session_id
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		WHERE r.id = ?
		  AND s.kind = 'chat'
		  AND s.deletion_state = 'active'
	`, runID).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return ToolEvidence{}, false, nil
	}
	if err != nil {
		return ToolEvidence{}, false, err
	}

	if input.RequireToolCallProof {
		if toolCallID == "" {
			return ToolEvidence{}, false, ErrToolEvidenceCallNotAuthorized
		}
		var valid int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM tool_calls
			WHERE id = ?
			  AND run_id = ?
			  AND lower(server_name) = ?
			  AND lower(tool_name) = ?
			  AND status IN ('allowed', 'approval_required', 'completed')
		`, toolCallID, runID, serverName, toolName).Scan(&valid); err != nil {
			return ToolEvidence{}, false, err
		}
		if valid != 1 {
			return ToolEvidence{}, false, ErrToolEvidenceCallNotAuthorized
		}
	} else if toolCallID == "" {
		// Resolve the exact tool_call_id deterministically:
		// 1. When approval_id is present (default for web.fetch, web.search,
		//    github.get_issue), read approvals.tool_call_id directly so
		//    multiple calls of the same tool in one run never collide.
		// 2. Otherwise (policy = 'safe'), bind to the latest open non-terminal
		//    tool_calls row for this run/tool that has not already recorded
		//    evidence — never guessing from a previously completed call.
		if approvalID := strings.TrimSpace(input.ApprovalID); approvalID != "" {
			_ = tx.QueryRowContext(ctx, `
				SELECT tool_call_id
				FROM approvals
				WHERE id = ? AND run_id = ?
			`, approvalID, runID).Scan(&toolCallID)
		}
		if toolCallID == "" {
			_ = tx.QueryRowContext(ctx, `
				SELECT tc.id
				FROM tool_calls tc
				WHERE tc.run_id = ?
				  AND lower(tc.server_name) = ?
				  AND lower(tc.tool_name) = ?
				  AND tc.status IN ('allowed', 'approval_required')
				  AND NOT EXISTS (
					SELECT 1 FROM tool_evidence te2
					WHERE te2.run_id = tc.run_id AND te2.tool_call_id = tc.id
				  )
				ORDER BY tc.created_at DESC, tc.id DESC
				LIMIT 1
			`, runID, serverName, toolName).Scan(&toolCallID)
		}
	}

	ev := ToolEvidence{
		EvidenceID:  ids.New("toolev"),
		SessionID:   sessionID,
		RunID:       runID,
		ToolCallID:  toolCallID,
		ServerName:  serverName,
		ToolName:    toolName,
		SourceLabel: label,
		TrustClass:  backendegress.TrustClassExternalToolEvidence,
		Content:     sanitized,
		ContentHash: contentHash,
		CreatedAt:   now(),
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO tool_evidence (
			id, session_id, run_id, tool_call_id, server_name, tool_name,
			source_label, trust_class, content, content_hash, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(run_id, tool_call_id) WHERE tool_call_id <> '' DO NOTHING
	`,
		ev.EvidenceID,
		ev.SessionID,
		ev.RunID,
		ev.ToolCallID,
		ev.ServerName,
		ev.ToolName,
		ev.SourceLabel,
		ev.TrustClass,
		ev.Content,
		ev.ContentHash,
		ev.CreatedAt,
	)
	if err != nil {
		return ToolEvidence{}, false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ToolEvidence{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return ToolEvidence{}, false, err
	}
	if affected == 0 {
		return ToolEvidence{}, false, nil
	}
	return ev, true, nil
}

// RecordToolEvidenceIfAllowed is the non-intrusive capture helper for
// orchestrator-owned read-only tools (service/web, service/integrations): it
// silently skips tools outside the configured allowlist and resolves the exact
// tool_call_id via approvalID (for approval-gated calls) or the open call row.
func (r *Repository) RecordToolEvidenceIfAllowed(
	ctx context.Context,
	runID string,
	approvalID string,
	serverName string,
	toolName string,
	args map[string]any,
	content string,
) (ToolEvidence, bool, error) {
	if !r.ToolEvidenceAllowed(serverName, toolName) {
		return ToolEvidence{}, false, nil
	}
	return r.RecordToolEvidence(ctx, RecordToolEvidenceInput{
		RunID:       runID,
		ApprovalID:  approvalID,
		ServerName:  serverName,
		ToolName:    toolName,
		SourceLabel: backendegress.ToolEvidenceSourceLabel(serverName, toolName, args),
		Content:     content,
	})
}

// RunAllowsToolEvidenceRecall evaluates whether runID may receive attributed
// external tool evidence during RecallMessages.
//
// Local runs are permitted by default. Remote runs (remote model provider,
// external agent, or non-local memory destination such as channel/MCP/A2A) are
// STRICTLY EXCLUDED unless the run's persisted run_egress_decisions explicitly
// authorizes the "tool_evidence" egress category.
func (r *Repository) RunAllowsToolEvidenceRecall(ctx context.Context, runID string) (allowed bool, remote bool, destinationKind string, sessionID string, err error) {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return true, false, backendegress.DestinationLocal, "", nil
	}
	var (
		modelProvider     string
		externalAgentName sql.NullString
		categoriesJSON    sql.NullString
	)
	err = r.db.QueryRowContext(ctx, `
		SELECT
			r.session_id,
			r.model_provider,
			r.external_agent_name,
			d.data_categories_json
		FROM agent_runs r
		LEFT JOIN run_egress_decisions d ON d.run_id = r.id
		WHERE r.id = ?
	`, runID).Scan(&sessionID, &modelProvider, &externalAgentName, &categoriesJSON)
	if errors.Is(err, sql.ErrNoRows) {
		// Fail closed on unknown run IDs.
		return false, false, "", "", nil
	}
	if err != nil {
		return false, false, "", "", err
	}

	dest, err := r.RunMemoryDestination(ctx, runID)
	if err != nil {
		return false, false, "", sessionID, err
	}
	destKind := dest.DestinationKind
	if destKind == "" {
		destKind = backendegress.DestinationLocal
	}
	isRemote := modelProvider != backendegress.LocalProvider ||
		strings.TrimSpace(externalAgentName.String) != "" ||
		destKind != backendegress.DestinationLocal
	if !isRemote {
		return true, false, backendegress.DestinationLocal, sessionID, nil
	}
	if destKind == backendegress.DestinationLocal {
		destKind = backendegress.DestinationRemoteModel
	}
	if !categoriesJSON.Valid || strings.TrimSpace(categoriesJSON.String) == "" {
		return false, true, destKind, sessionID, nil
	}
	var categories []string
	if json.Unmarshal([]byte(categoriesJSON.String), &categories) != nil {
		return false, true, destKind, sessionID, nil
	}
	return backendegress.AllowsToolEvidenceRemoteEgress(categories), true, destKind, sessionID, nil
}

type toolEvidenceRecallCandidate struct {
	evidence     ToolEvidence
	createdAt    time.Time
	matchedTerms map[int]struct{}
	lexicalScore float64
	sources      map[string]struct{}
	needle       string
}

func recallFiltersAllowToolEvidence(roles []string, contentTypes []string) bool {
	if len(roles) > 0 {
		hasTool := false
		for _, r := range roles {
			if r == "tool" {
				hasTool = true
				break
			}
		}
		if !hasTool {
			return false
		}
	}
	if len(contentTypes) > 0 {
		hasToolEvidence := false
		for _, ct := range contentTypes {
			if ct == backendegress.ToolEvidenceContentType {
				hasToolEvidence = true
				break
			}
		}
		if !hasToolEvidence {
			return false
		}
	}
	return true
}

func (r *Repository) recallToolEvidenceScope(
	ctx context.Context,
	validated validatedRecallInput,
	includeSessionID string,
	excludeSessionID string,
	markerStart string,
	markerEnd string,
) ([]RecallHit, error) {
	if includeSessionID != "" && includeSessionID == excludeSessionID {
		return nil, nil
	}
	if !recallFiltersAllowToolEvidence(validated.roles, validated.contentTypes) {
		return nil, nil
	}
	if len(validated.terms) == 0 {
		return nil, nil
	}

	var (
		filterSQL  strings.Builder
		filterArgs []any
	)
	if includeSessionID != "" {
		filterSQL.WriteString(` AND te.session_id = ?`)
		filterArgs = append(filterArgs, includeSessionID)
	}
	if excludeSessionID != "" {
		filterSQL.WriteString(` AND te.session_id <> ?`)
		filterArgs = append(filterArgs, excludeSessionID)
	}
	if validated.createdAfter != nil {
		filterSQL.WriteString(` AND julianday(te.created_at) >= julianday(?) - (1.0 / 86400.0)`)
		filterArgs = append(filterArgs, FormatTimestamp(validated.createdAfter.UTC()))
	}
	if validated.createdBefore != nil {
		filterSQL.WriteString(` AND julianday(te.created_at) <= julianday(?) + (1.0 / 86400.0)`)
		filterArgs = append(filterArgs, FormatTimestamp(validated.createdBefore.UTC()))
	}

	perTermLimit := max(validated.limit*2, 80)
	candidates := make(map[string]*toolEvidenceRecallCandidate)

	recordHit := func(ev ToolEvidence, termIdx int, scorePart float64, source string, needle string) {
		evTime, ok := withinRecallTimeBounds(ev.CreatedAt, validated.createdAfter, validated.createdBefore)
		if !ok {
			return
		}
		entry, exists := candidates[ev.EvidenceID]
		if !exists {
			entry = &toolEvidenceRecallCandidate{
				evidence:     ev,
				createdAt:    evTime,
				matchedTerms: make(map[int]struct{}),
				sources: map[string]struct{}{
					MemoryTraceSourceToolEvidence: {},
				},
				needle: needle,
			}
			candidates[ev.EvidenceID] = entry
		}
		entry.matchedTerms[termIdx] = struct{}{}
		if scorePart > 0 {
			entry.lexicalScore += scorePart
		}
		if source != "" {
			entry.sources[source] = struct{}{}
		}
		if entry.needle == "" && needle != "" {
			entry.needle = needle
		}
	}

	for termIdx, term := range validated.terms {
		hasCJK := containsCJK(term)
		if hasFTS5Token(term) {
			query := `
				SELECT
					te.id, te.session_id, te.run_id, te.tool_call_id,
					te.server_name, te.tool_name, te.source_label, te.trust_class,
					te.content, te.content_hash, te.created_at,
					bm25(tool_evidence_fts)
				FROM tool_evidence_fts
				JOIN tool_evidence te ON te.rowid = tool_evidence_fts.rowid
				JOIN sessions s
				  ON s.id = te.session_id
				 AND s.deletion_state = 'active'
				 AND s.status IN ('active', 'archived')
				 AND s.kind = 'chat'
				WHERE tool_evidence_fts MATCH ?` + filterSQL.String() + `
				ORDER BY bm25(tool_evidence_fts), te.id
				LIMIT ?`
			args := make([]any, 0, len(filterArgs)+2)
			args = append(args, fts5Phrase(term))
			args = append(args, filterArgs...)
			args = append(args, perTermLimit)

			rows, err := r.db.QueryContext(ctx, query, args...)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var (
					ev       ToolEvidence
					rawScore float64
				)
				if err := rows.Scan(
					&ev.EvidenceID, &ev.SessionID, &ev.RunID, &ev.ToolCallID,
					&ev.ServerName, &ev.ToolName, &ev.SourceLabel, &ev.TrustClass,
					&ev.Content, &ev.ContentHash, &ev.CreatedAt, &rawScore,
				); err != nil {
					_ = rows.Close()
					return nil, err
				}
				norm, err := normalizeSearchScore(rawScore)
				if err != nil {
					_ = rows.Close()
					return nil, err
				}
				recordHit(ev, termIdx, norm, MemoryTraceSourceLexical, term)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, err
			}
			_ = rows.Close()
		}

		if hasCJK {
			grams := cjkBigrams(term)
			allowPartial := validated.matchMode == RecallMatchModeTerms && len(grams) >= 3 && len(nonCJKTokens(term)) == 0
			var (
				cjkWhere strings.Builder
				cjkArgs  []any
			)
			if allowPartial {
				// Natural-language CJK query: admit rows matching at least one
				// query bigram in SQL (bounded scan), then enforce the exact
				// >= max(2, ceil(30%)) bigram coverage rule in Go.
				cjkWhere.WriteString(`(`)
				for i, g := range grams {
					if i > 0 {
						cjkWhere.WriteString(` OR `)
					}
					cjkWhere.WriteString(`instr(te.content, ?) > 0`)
					cjkArgs = append(cjkArgs, g)
				}
				cjkWhere.WriteString(`)`)
			} else {
				cjkWhere.WriteString(`instr(te.content, ?) > 0`)
				cjkArgs = append(cjkArgs, term)
			}
			query := `
				SELECT
					te.id, te.session_id, te.run_id, te.tool_call_id,
					te.server_name, te.tool_name, te.source_label, te.trust_class,
					te.content, te.content_hash, te.created_at
				FROM tool_evidence te
				JOIN sessions s
				  ON s.id = te.session_id
				 AND s.deletion_state = 'active'
				 AND s.status IN ('active', 'archived')
				 AND s.kind = 'chat'
				WHERE ` + cjkWhere.String() + filterSQL.String() + `
				ORDER BY te.created_at DESC, te.id ASC
				LIMIT ?`
			args := make([]any, 0, len(cjkArgs)+len(filterArgs)+1)
			args = append(args, cjkArgs...)
			args = append(args, filterArgs...)
			args = append(args, perTermLimit)

			rows, err := r.db.QueryContext(ctx, query, args...)
			if err != nil {
				return nil, err
			}
			minGrams := max(2, int(math.Ceil(float64(len(grams))*minCJKPartialCoverage)))
			for rows.Next() {
				var ev ToolEvidence
				if err := rows.Scan(
					&ev.EvidenceID, &ev.SessionID, &ev.RunID, &ev.ToolCallID,
					&ev.ServerName, &ev.ToolName, &ev.SourceLabel, &ev.TrustClass,
					&ev.Content, &ev.ContentHash, &ev.CreatedAt,
				); err != nil {
					_ = rows.Close()
					return nil, err
				}
				exact := cjkPhraseMatches(ev.Content, term)
				if exact {
					recordHit(ev, termIdx, 2.5, MemoryTraceSourceCJK, term)
					continue
				}
				if !allowPartial {
					continue
				}
				matched := 0
				firstGram := ""
				for _, g := range grams {
					if strings.Contains(ev.Content, g) {
						matched++
						if firstGram == "" {
							firstGram = g
						}
					}
				}
				if matched >= minGrams {
					coverage := float64(matched) / float64(len(grams))
					recordHit(ev, termIdx, coverage*1.5, MemoryTraceSourceCJK, firstGram)
				}
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, err
			}
			_ = rows.Close()
		}
	}

	if validated.matchMode == RecallMatchModePhrase && len(validated.terms) > 0 {
		for id, candidate := range candidates {
			if len(candidate.matchedTerms) < len(validated.terms) || !allRecallPhrasesMatch(candidate.evidence.Content, validated.terms) {
				delete(candidates, id)
			}
		}
	}

	ordered := make([]*toolEvidenceRecallCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		ordered = append(ordered, candidate)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if len(ordered[i].matchedTerms) != len(ordered[j].matchedTerms) {
			return len(ordered[i].matchedTerms) > len(ordered[j].matchedTerms)
		}
		if !ordered[i].createdAt.Equal(ordered[j].createdAt) {
			return ordered[i].createdAt.After(ordered[j].createdAt)
		}
		if ordered[i].lexicalScore != ordered[j].lexicalScore {
			return ordered[i].lexicalScore > ordered[j].lexicalScore
		}
		return ordered[i].evidence.EvidenceID < ordered[j].evidence.EvidenceID
	})

	hits := make([]RecallHit, 0, min(len(ordered), validated.limit))
	for _, candidate := range ordered {
		if len(hits) >= validated.limit {
			break
		}
		score := float64(len(candidate.matchedTerms))*10.0 + candidate.lexicalScore
		if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
			return nil, ErrInvalidSearchScore
		}
		snippet, err := buildAnchoredMarkedSnippet(candidate.evidence.Content, candidate.needle, markerStart, markerEnd)
		if err != nil {
			return nil, err
		}
		sources := make([]string, 0, len(candidate.sources))
		for src := range candidate.sources {
			sources = append(sources, src)
		}
		sort.Strings(sources)
		evCopy := candidate.evidence
		hits = append(hits, RecallHit{
			Message: Message{
				MessageID:   evCopy.EvidenceID,
				SessionID:   evCopy.SessionID,
				RunID:       evCopy.RunID,
				Role:        "tool",
				Content:     evCopy.Content,
				ContentType: backendegress.ToolEvidenceContentType,
				CreatedAt:   evCopy.CreatedAt,
			},
			Score:        score,
			MatchedTerms: len(candidate.matchedTerms),
			Snippet:      snippet,
			MatchSources: sources,
			ToolEvidence: &evCopy,
		})
	}
	return hits, nil
}

// ToolEvidenceCounts reports how many rows in tool_evidence and matches in
// tool_evidence_fts contain token (used by erasure verification tests).
func (r *Repository) ToolEvidenceCounts(ctx context.Context, token string) (rows int, fts int, err error) {
	if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tool_evidence WHERE instr(content, ?) > 0`, token).Scan(&rows); err != nil {
		return 0, 0, err
	}
	quoted := `"` + strings.ReplaceAll(token, `"`, `""`) + `"`
	if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tool_evidence_fts WHERE tool_evidence_fts MATCH ?`, quoted).Scan(&fts); err != nil {
		return 0, 0, err
	}
	return rows, fts, nil
}
