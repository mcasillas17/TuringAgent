package repository

import (
	"context"
	"io"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxCJKQueryBigrams = 64

// isCJKRune matches the exact Unicode code point ranges indexed by the SQLite
// triggers in 0047_cjk_and_local_embeddings.sql: Ideographic Iteration Mark
// (U+3005 々), Hiragana, Katakana (plus prolonged sound mark U+30FC), CJK
// Unified/Compatibility Ideographs, and Hangul Syllables/Jamo.
func isCJKRune(r rune) bool {
	switch {
	case r == 0x3005:
		return true
	case r >= 0x3041 && r <= 0x3096:
		return true
	case r >= 0x30A1 && r <= 0x30FA, r == 0x30FC:
		return true
	case r >= 0x3400 && r <= 0x4DBF:
		return true
	case r >= 0x4E00 && r <= 0x9FFF:
		return true
	case r >= 0xF900 && r <= 0xFAFF:
		return true
	case r >= 0xAC00 && r <= 0xD7AF:
		return true
	case r >= 0x1100 && r <= 0x11FF:
		return true
	case r >= 0x3130 && r <= 0x318F:
		return true
	case r >= 0x20000 && r <= 0x2FA1F:
		return true
	default:
		return false
	}
}

func containsCJK(s string) bool {
	for _, r := range s {
		if isCJKRune(r) {
			return true
		}
	}
	return false
}

// cjkRuns returns maximal contiguous runs of CJK runes of length >= 2.
func cjkRuns(s string) []string {
	var runs []string
	var current []rune
	flush := func() {
		if len(current) >= 2 {
			runs = append(runs, string(current))
		}
		current = current[:0]
	}
	for _, r := range s {
		if isCJKRune(r) {
			current = append(current, r)
		} else {
			flush()
		}
	}
	flush()
	return runs
}

// cjkBigrams extracts distinct adjacent 2-rune CJK grams in stable order,
// bounded by maxCJKQueryBigrams so pathological input cannot inflate SQL args.
func cjkBigrams(s string) []string {
	runs := cjkRuns(s)
	if len(runs) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	grams := make([]string, 0, 16)
	for _, run := range runs {
		runes := []rune(run)
		for i := 0; i+1 < len(runes); i++ {
			gram := string(runes[i : i+2])
			if _, exists := seen[gram]; exists {
				continue
			}
			seen[gram] = struct{}{}
			grams = append(grams, gram)
			if len(grams) >= maxCJKQueryBigrams {
				return grams
			}
		}
	}
	return grams
}

// nonCJKTokens extracts maximal non-CJK letter/number tokens so mixed queries
// like "部署工单 CN402" preserve exact unicode61 FTS5 matching for ASCII/IDs.
func nonCJKTokens(s string) []string {
	var tokens []string
	var current []rune
	flush := func() {
		if len(current) > 0 {
			tokens = append(tokens, string(current))
			current = current[:0]
		}
	}
	for _, r := range s {
		if !isCJKRune(r) && (unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.In(r, unicode.Co)) {
			current = append(current, r)
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

// normalizeForPhraseCheck collapses runs of non-word separators into single
// spaces and lowercases non-CJK letters so phrase containment matches FTS5
// phrase boundaries without dropping exact CJK characters.
func normalizeForPhraseCheck(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pendingSpace := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.In(r, unicode.Co) || isCJKRune(r) {
			if pendingSpace && b.Len() > 0 {
				b.WriteByte(' ')
			}
			pendingSpace = false
			b.WriteRune(unicode.ToLower(r))
		} else {
			pendingSpace = true
		}
	}
	return b.String()
}

// cjkPhraseMatches verifies exact contiguous phrase presence for a query
// containing CJK text, eliminating false positives from separated bigrams.
func cjkPhraseMatches(content, query string) bool {
	for _, run := range cjkRuns(query) {
		if !strings.Contains(content, run) {
			return false
		}
	}
	normQuery := normalizeForPhraseCheck(query)
	if normQuery == "" {
		return false
	}
	normContent := normalizeForPhraseCheck(content)
	idx := strings.Index(normContent, normQuery)
	if idx < 0 {
		return false
	}
	// If the phrase begins or ends with an ASCII/non-CJK word character, enforce
	// a word boundary on that edge so exact IDs like "CN402" never match "CN4020".
	firstQueryRune, _ := utf8.DecodeRuneInString(normQuery)
	lastQueryRune, _ := utf8.DecodeLastRuneInString(normQuery)
	for offset := 0; offset <= len(normContent)-len(normQuery); {
		pos := strings.Index(normContent[offset:], normQuery)
		if pos < 0 {
			return false
		}
		start := offset + pos
		end := start + len(normQuery)
		leftOK := true
		if !isCJKRune(firstQueryRune) && start > 0 {
			prev, _ := utf8.DecodeLastRuneInString(normContent[:start])
			if prev != ' ' && !isCJKRune(prev) {
				leftOK = false
			}
		}
		rightOK := true
		if !isCJKRune(lastQueryRune) && end < len(normContent) {
			next, _ := utf8.DecodeRuneInString(normContent[end:])
			if next != ' ' && !isCJKRune(next) {
				rightOK = false
			}
		}
		if leftOK && rightOK {
			return true
		}
		_, step := utf8.DecodeRuneInString(normContent[start:])
		if step <= 0 {
			step = 1
		}
		offset = start + step
	}
	return false
}

// buildAnchoredMarkedSnippet builds a sanitized, bounded plain-text snippet
// centered around needle (or an opening excerpt when needle is empty or absent)
// using the exact marker-validation and sanitization pipeline from search_hits.go.
// It slices only a bounded window around the match so working memory stays O(1)
// regardless of content length.
func buildAnchoredMarkedSnippet(content, needle, start, end string) (string, error) {
	if err := rejectSearchSnippetMarkerCollision(content, start, end); err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return "", ErrInvalidSearchSnippet
	}

	matchStart, matchEnd := findSnippetNeedleRange(content, needle)
	if matchStart < 0 {
		// Unmarked excerpt: take a bounded prefix covering searchSnippetWindowRunes
		// scalars plus a small indicator tail so cut-edge detection stays exact.
		prefix, truncated := sliceLeadingRunes(content, searchSnippetWindowRunes+2)
		if truncated {
			prefix += string(searchSnippetEllipsis)
		}
		return sanitizeMarkedSearchSnippet(prefix, start, end)
	}

	// Slice at most searchSnippetWindowRunes scalars before and after the match.
	windowStart, cutLeft := stepBackRunes(content, matchStart, searchSnippetWindowRunes)
	windowEnd, cutRight := stepForwardRunes(content, matchEnd, searchSnippetWindowRunes)

	var marked strings.Builder
	marked.Grow((windowEnd - windowStart) + len(start) + len(end) + 6)
	if cutLeft {
		marked.WriteRune(searchSnippetEllipsis)
	}
	marked.WriteString(content[windowStart:matchStart])
	marked.WriteString(start)
	marked.WriteString(content[matchStart:matchEnd])
	marked.WriteString(end)
	marked.WriteString(content[matchEnd:windowEnd])
	if cutRight {
		marked.WriteRune(searchSnippetEllipsis)
	}
	return sanitizeMarkedSearchSnippet(marked.String(), start, end)
}

func findSnippetNeedleRange(content, needle string) (int, int) {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return -1, -1
	}
	if idx := strings.Index(content, needle); idx >= 0 {
		return idx, idx + len(needle)
	}
	// Case-insensitive match only when byte lengths stay aligned (ASCII fold).
	lowerContent := strings.ToLower(content)
	lowerNeedle := strings.ToLower(needle)
	if len(lowerContent) == len(content) {
		if idx := strings.Index(lowerContent, lowerNeedle); idx >= 0 {
			return idx, idx + len(lowerNeedle)
		}
	}
	// Fallback to the first matching CJK run or bigram in needle.
	for _, run := range cjkRuns(needle) {
		if idx := strings.Index(content, run); idx >= 0 {
			return idx, idx + len(run)
		}
	}
	for _, gram := range cjkBigrams(needle) {
		if idx := strings.Index(content, gram); idx >= 0 {
			return idx, idx + len(gram)
		}
	}
	return -1, -1
}

func sliceLeadingRunes(s string, maxRunes int) (string, bool) {
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i], true
		}
		count++
	}
	return s, false
}

func stepBackRunes(s string, bytePos, maxRunes int) (int, bool) {
	pos := bytePos
	count := 0
	for pos > 0 && count < maxRunes {
		_, size := utf8.DecodeLastRuneInString(s[:pos])
		if size <= 0 {
			break
		}
		pos -= size
		count++
	}
	return pos, pos > 0
}

func stepForwardRunes(s string, bytePos, maxRunes int) (int, bool) {
	pos := bytePos
	count := 0
	for pos < len(s) && count < maxRunes {
		_, size := utf8.DecodeRuneInString(s[pos:])
		if size <= 0 {
			break
		}
		pos += size
		count++
	}
	return pos, pos < len(s)
}

type scoredMessageCandidate struct {
	message       Message
	score         float64
	markedSnippet string
	fromFTS       bool
}

// searchMessagesCJK runs the unified CJK-aware literal phrase search shared by
// SearchMessages and SearchMessageHits so both projections return identical IDs
// in identical deterministic order.
func (r *Repository) searchMessagesCJK(
	ctx context.Context,
	input searchMessagesInput,
	needSnippet bool,
	entropy io.Reader,
) ([]SearchHit, error) {
	limit := input.limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	query := strings.ReplaceAll(input.query, "\x00", " ")
	if !hasFTS5Token(query) {
		return []SearchHit{}, nil
	}

	var start, end string
	if needSnippet {
		var err error
		start, end, err = newSearchSnippetMarkers(entropy)
		if err != nil {
			return nil, err
		}
	}

	byID := make(map[string]scoredMessageCandidate)

	// 1. Exact unicode61 FTS5 matches (exact whole CJK runs, standalone 1-char
	// CJK tokens, and exact mixed phrases). Exact token matches carry a bonus so
	// an exact match like "東京" outranks a longer message merely containing it.
	const exactFTSBonus = 1000.0
	predicate, predicateArgs, ok := searchMessagesPredicate(searchMessagesInput{
		sessionID:         input.sessionID,
		excludedSessionID: input.excludedSessionID,
		query:             query,
		limit:             limit,
	})
	if ok {
		var sqlQuery string
		var args []any
		if needSnippet {
			sqlQuery = `
				SELECT
					m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
					m.content_type, m.sequence, m.created_at,
					bm25(messages_fts),
					snippet(messages_fts, 0, ?, ?, '…', 32)` + predicate
			args = append([]any{start, end}, predicateArgs...)
		} else {
			sqlQuery = `
				SELECT
					m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
					m.content_type, m.sequence, m.created_at,
					bm25(messages_fts)` + predicate
			args = predicateArgs
		}
		rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var (
				msg      Message
				rawScore float64
				marked   string
			)
			if needSnippet {
				err = rows.Scan(
					&msg.MessageID, &msg.SessionID, &msg.RunID,
					&msg.Role, &msg.Content, &msg.ContentType,
					&msg.Sequence, &msg.CreatedAt, &rawScore, &marked,
				)
			} else {
				err = rows.Scan(
					&msg.MessageID, &msg.SessionID, &msg.RunID,
					&msg.Role, &msg.Content, &msg.ContentType,
					&msg.Sequence, &msg.CreatedAt, &rawScore,
				)
			}
			if err != nil {
				_ = rows.Close()
				return nil, err
			}
			norm, err := normalizeSearchScore(rawScore)
			if err != nil {
				_ = rows.Close()
				return nil, err
			}
			byID[msg.MessageID] = scoredMessageCandidate{
				message:       msg,
				score:         exactFTSBonus + norm,
				markedSnippet: marked,
				fromFTS:       true,
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}

	// 2. CJK bigram index lookup for substrings inside contiguous CJK runs.
	grams := cjkBigrams(query)
	if len(grams) > 0 {
		placeholders := make([]string, len(grams))
		args := make([]any, 0, len(grams)+8)
		for i, gram := range grams {
			placeholders[i] = "?"
			args = append(args, gram)
		}

		var sb strings.Builder
		sb.WriteString(`
			SELECT
				m.id, m.session_id, COALESCE(m.run_id, ''), m.role, m.content,
				m.content_type, m.sequence, m.created_at,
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
		sb.WriteString(`) AND m.content_type <> 'watch_event' AND NOT EXISTS (SELECT 1 FROM watch_threads wt WHERE wt.session_id = s.id)`)
		if input.sessionID != "" {
			sb.WriteString(` AND m.session_id = ?`)
			args = append(args, input.sessionID)
		}
		if input.excludedSessionID != "" {
			sb.WriteString(` AND m.session_id <> ?`)
			args = append(args, input.excludedSessionID)
		}
		// Prefilter any non-CJK tokens in a mixed phrase (spaced or unspaced,
		// such as "部署工单CN402") with case-insensitive instr(); cjkPhraseMatches
		// then enforces exact non-CJK word boundaries so CN402 never matches CN4020.
		for _, tok := range nonCJKTokens(query) {
			sb.WriteString(` AND instr(lower(m.content), lower(?)) > 0`)
			args = append(args, tok)
		}
		sb.WriteString(`
			GROUP BY m.id
			HAVING COUNT(DISTINCT b.gram) = ?
			ORDER BY total_tf DESC, length(m.content) ASC, m.id ASC
			LIMIT ?`)
		args = append(args, len(grams), max(limit*4, 200))

		rows, err := r.db.QueryContext(ctx, sb.String(), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var (
				msg     Message
				totalTF int
			)
			if err := rows.Scan(
				&msg.MessageID, &msg.SessionID, &msg.RunID,
				&msg.Role, &msg.Content, &msg.ContentType,
				&msg.Sequence, &msg.CreatedAt, &totalTF,
			); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if _, already := byID[msg.MessageID]; already {
				continue
			}
			if !cjkPhraseMatches(msg.Content, query) {
				continue
			}
			runeLen := utf8.RuneCountInString(msg.Content)
			score := float64(totalTF) / math.Log2(float64(runeLen)+2.0)
			if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
				_ = rows.Close()
				return nil, ErrInvalidSearchScore
			}
			byID[msg.MessageID] = scoredMessageCandidate{
				message: msg,
				score:   score,
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}

	candidates := make([]scoredMessageCandidate, 0, len(byID))
	for _, candidate := range byID {
		candidates = append(candidates, candidate)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].message.MessageID < candidates[j].message.MessageID
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	hits := make([]SearchHit, 0, len(candidates))
	for _, candidate := range candidates {
		hit := SearchHit{
			Message: candidate.message,
			Score:   candidate.score,
		}
		if needSnippet {
			var (
				snippet string
				err     error
			)
			if candidate.fromFTS {
				if err := rejectSearchSnippetMarkerCollision(candidate.message.Content, start, end); err != nil {
					return nil, err
				}
				snippet, err = sanitizeMarkedSearchSnippet(candidate.markedSnippet, start, end)
			} else {
				snippet, err = buildAnchoredMarkedSnippet(candidate.message.Content, query, start, end)
			}
			if err != nil {
				return nil, err
			}
			hit.Snippet = snippet
		}
		hits = append(hits, hit)
	}
	return hits, nil
}
