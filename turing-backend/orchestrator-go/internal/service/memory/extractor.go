package memory

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	// maxExtractedCandidatesPerRun bounds how many proposals one completed turn
	// may file into memory/inbox/ (MEM-009 bounded transaction budget).
	maxExtractedCandidatesPerRun = 3
	// maxPendingAutoExtractedPerSession caps unreviewed auto-extracted proposals
	// per conversation so long chats never flood the user's inbox.
	maxPendingAutoExtractedPerSession = 20
	// postRunExtractQueueCapacity bounds queued asynchronous run IDs so
	// backpressure drops gracefully rather than growing unboundedly.
	postRunExtractQueueCapacity = 64
	// minClauseRunes and maxClauseRunes bound extracted declarative statements.
	minClauseRunes = 12
	maxClauseRunes = 480
)

// ExtractionInput is the sole input handed to a LocalCandidateExtractor.
// Strictly user-authored message prose ONLY: assistant replies, tool results,
// delegation output, and recalled excerpts are structurally excluded.
type ExtractionInput struct {
	UserMessage string
}

// ExtractedCandidate is one proposed inert inbox candidate produced locally.
type ExtractedCandidate struct {
	Kind  string
	Title string
	Body  string
}

// LocalCandidateExtractor derives zero or more candidate proposals strictly
// locally from user-authored prose. Implementations must perform zero remote
// network egress.
type LocalCandidateExtractor interface {
	Extract(ctx context.Context, input ExtractionInput) ([]ExtractedCandidate, error)
}

// DeterministicLocalExtractor is Turing's default zero-egress, in-process
// post-run candidate extractor. It never touches the network and never calls
// any remote provider, extracting high-precision explicit preferences,
// remember directives, and biographical/working-context statements from
// user-authored messages only.
type DeterministicLocalExtractor struct{}

var (
	rememberPrefixes = []string{
		"please remember that ",
		"remember that ",
		"keep in mind that ",
		"please note that ",
		"note that ",
		"don't forget that ",
		"do not forget that ",
	}
	profilePrefixes = []string{
		"my name is ",
		"call me ",
		"i work as ",
		"i work at ",
		"i live in ",
		"i am based in ",
		"i'm based in ",
		"my timezone is ",
		"my time zone is ",
		"my role is ",
		"i am a ",
		"i'm a ",
		"i am an ",
		"i'm an ",
	}
	transientRoleExclusions = []string{
		"trying ", "sorry", "tired", "confused", "looking ", "getting ",
		"having ", "working on ", "running into ", "seeing ", "testing ",
		"debugging ", "bit ", "little ", "fan of ",
	}
	beliefPrefixes = []string{
		"i prefer ",
		"i always prefer ",
		"i always use ",
		"i never use ",
		"i like to ",
		"i dislike ",
		"i hate ",
		"i avoid ",
		"my favorite ",
		"my favourite ",
		"my primary ",
		"my default ",
		"i use ",
		"we use ",
		"our stack is ",
		"my stack is ",
	}
	nonDeclarativePrefixes = []string{
		"can you ", "could you ", "would you ", "will you ",
		"please fix", "please help", "please write", "please show",
		"help me ", "how do ", "how can ", "what is ", "why ", "where ",
		"when ", "who ", "which ", "did you ", "do you ", "are you ",
	}
)

func (DeterministicLocalExtractor) Extract(ctx context.Context, input ExtractionInput) ([]ExtractedCandidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cleaned := stripNonUserAuthorBlocks(input.UserMessage)
	clauses := splitCandidateClauses(cleaned)
	out := make([]ExtractedCandidate, 0, maxExtractedCandidatesPerRun)
	seen := make(map[string]struct{}, maxExtractedCandidatesPerRun)

	for _, clause := range clauses {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(out) >= maxExtractedCandidatesPerRun {
			break
		}
		cand, ok := classifyUserClause(clause)
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimRight(strings.Join(strings.Fields(cand.Body), " "), ".!;:"))
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, cand)
	}
	return out, nil
}

// stripNonUserAuthorBlocks removes fenced code blocks, Markdown blockquotes,
// and BEGIN/END untrusted framing blocks so pasted tool outputs, retrieved
// excerpts, or quoted third-party messages inside a user turn cannot become
// candidate evidence.
func stripNonUserAuthorBlocks(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	inCodeFence := false
	inFrameBlock := false
	exactFrameEnd := ""
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCodeFence = !inCodeFence
			continue
		}
		if inCodeFence {
			continue
		}
		if inFrameBlock {
			if exactFrameEnd != "" {
				if trimmed == exactFrameEnd {
					inFrameBlock = false
					exactFrameEnd = ""
				}
				continue
			}
			if strings.HasPrefix(trimmed, "END ") ||
				strings.HasPrefix(trimmed, "-----END ") ||
				strings.HasPrefix(trimmed, "<<<END ") {
				inFrameBlock = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "BEGIN TURING_RETRIEVED_") {
			inFrameBlock = true
			exactFrameEnd = "END " + strings.TrimPrefix(trimmed, "BEGIN ")
			continue
		}
		if (strings.HasPrefix(trimmed, "BEGIN ") && strings.Contains(trimmed, "UNTRUSTED")) ||
			strings.HasPrefix(trimmed, "-----BEGIN ") ||
			strings.HasPrefix(trimmed, "<<<BEGIN ") {
			inFrameBlock = true
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func splitCandidateClauses(text string) []string {
	var clauses []string
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimLeft(rawLine, "-*• "))
		if line == "" {
			continue
		}
		// Split simple sentence boundaries (`. `, `! `, `? `).
		start := 0
		for i := 0; i < len(line); i++ {
			ch := line[i]
			if (ch == '.' || ch == '!' || ch == '?') && (i+1 == len(line) || line[i+1] == ' ') {
				part := strings.TrimSpace(line[start : i+1])
				if part != "" {
					clauses = append(clauses, part)
				}
				start = i + 1
			}
		}
		if start < len(line) {
			if tail := strings.TrimSpace(line[start:]); tail != "" {
				clauses = append(clauses, tail)
			}
		}
	}
	return clauses
}

func classifyUserClause(clause string) (ExtractedCandidate, bool) {
	trimmed := strings.TrimSpace(clause)
	runes := utf8.RuneCountInString(trimmed)
	if runes < minClauseRunes || runes > maxClauseRunes {
		return ExtractedCandidate{}, false
	}
	if strings.HasSuffix(trimmed, "?") {
		return ExtractedCandidate{}, false
	}
	lower := strings.ToLower(trimmed)
	for _, bad := range nonDeclarativePrefixes {
		if strings.HasPrefix(lower, bad) {
			return ExtractedCandidate{}, false
		}
	}

	for _, prefix := range rememberPrefixes {
		if strings.HasPrefix(lower, prefix) {
			body := strings.TrimSpace(trimmed[len(prefix):])
			if utf8.RuneCountInString(body) < 8 {
				return ExtractedCandidate{}, false
			}
			body = capitalizeSentence(ensureSentencePunctuation(body))
			return ExtractedCandidate{
				Kind:  repository.MemoryCandidateKindBelief,
				Title: buildCandidateTitle("Remembered", body),
				Body:  body,
			}, true
		}
	}

	for _, prefix := range profilePrefixes {
		if strings.HasPrefix(lower, prefix) {
			rest := strings.TrimSpace(lower[len(prefix):])
			if len(rest) < 2 {
				return ExtractedCandidate{}, false
			}
			if prefix == "i am a " || prefix == "i'm a " || prefix == "i am an " || prefix == "i'm an " {
				for _, excl := range transientRoleExclusions {
					if strings.HasPrefix(rest, excl) {
						return ExtractedCandidate{}, false
					}
				}
			}
			body := ensureSentencePunctuation(trimmed)
			return ExtractedCandidate{
				Kind:  repository.MemoryCandidateKindProfileEdit,
				Title: buildCandidateTitle("Profile", body),
				Body:  body,
			}, true
		}
	}

	for _, prefix := range beliefPrefixes {
		if strings.HasPrefix(lower, prefix) {
			// "i use X" / "we use X" require enough context ("for ..." or >= 3 words)
			// so fleeting remarks like "I use this." are ignored.
			if (prefix == "i use " || prefix == "we use ") && len(strings.Fields(trimmed)) < 4 {
				return ExtractedCandidate{}, false
			}
			body := ensureSentencePunctuation(trimmed)
			return ExtractedCandidate{
				Kind:  repository.MemoryCandidateKindBelief,
				Title: buildCandidateTitle("Preference", body),
				Body:  body,
			}, true
		}
	}

	return ExtractedCandidate{}, false
}

func capitalizeSentence(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func ensureSentencePunctuation(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	last := trimmed[len(trimmed)-1]
	if last == '.' || last == '!' {
		return trimmed
	}
	return trimmed + "."
}

func buildCandidateTitle(prefix string, body string) string {
	words := strings.Fields(body)
	if len(words) > 6 {
		words = words[:6]
	}
	title := prefix + ": " + strings.TrimRight(strings.Join(words, " "), ".,!;:")
	if utf8.RuneCountInString(title) > maxMemoryTitleRunes {
		r := []rune(title)
		title = string(r[:maxMemoryTitleRunes])
	}
	return title
}

// validateExtractedBatch enforces atomic fail-closed validation across every
// candidate returned by a local extractor: if any entry is malformed or the
// batch exceeds the per-run cap, nothing from the batch is written.
func validateExtractedBatch(candidates []ExtractedCandidate) ([]ExtractedCandidate, error) {
	if len(candidates) > maxExtractedCandidatesPerRun {
		return nil, fmt.Errorf("extractor returned %d candidates, exceeding per-run limit %d",
			len(candidates), maxExtractedCandidatesPerRun)
	}
	validated := make([]ExtractedCandidate, 0, len(candidates))
	for index, cand := range candidates {
		if cand.Kind != repository.MemoryCandidateKindBelief && cand.Kind != repository.MemoryCandidateKindProfileEdit {
			return nil, fmt.Errorf("extracted candidate %d has invalid kind %q", index, cand.Kind)
		}
		if !utf8.ValidString(cand.Body) || strings.TrimSpace(cand.Body) == "" {
			return nil, fmt.Errorf("extracted candidate %d has empty or invalid body", index)
		}
		if len(cand.Body) > memoryfiles.MaxCandidateBodyBytes {
			return nil, fmt.Errorf("extracted candidate %d body exceeds %d bytes", index, memoryfiles.MaxCandidateBodyBytes)
		}
		title := strings.TrimSpace(cand.Title)
		if !utf8.ValidString(title) || utf8.RuneCountInString(title) > maxMemoryTitleRunes {
			return nil, fmt.Errorf("extracted candidate %d has invalid title", index)
		}
		if title == "" {
			title = buildCandidateTitle("Extracted", cand.Body)
		}
		validated = append(validated, ExtractedCandidate{
			Kind:  cand.Kind,
			Title: title,
			Body:  strings.TrimSpace(cand.Body),
		})
	}
	return validated, nil
}

// StartPostRunExtractor starts the bounded asynchronous post-run extraction
// worker. Safe to call once at app startup; StopPostRunExtractor drains it on
// shutdown.
func (s *Server) StartPostRunExtractor() {
	s.extractMu.Lock()
	defer s.extractMu.Unlock()
	if s.extractCh != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan string, postRunExtractQueueCapacity)
	s.extractCancel = cancel
	s.extractCh = ch
	s.extractWG.Add(1)
	go func() {
		defer s.extractWG.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case runID := <-ch:
				if ctx.Err() != nil {
					return
				}
				if _, err := s.ExtractRunSync(ctx, runID); err != nil && !errors.Is(err, context.Canceled) {
					log.Printf("post-run local memory extraction for %s skipped: %v", runID, err)
				}
			}
		}
	}()
}

// StopPostRunExtractor cancels and waits for any in-flight post-run extraction
// worker before database shutdown.
func (s *Server) StopPostRunExtractor() {
	s.extractMu.Lock()
	cancel := s.extractCancel
	s.extractCancel = nil
	s.extractCh = nil
	s.extractMu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.extractWG.Wait()
}

// SchedulePostRunExtraction enqueues runID for asynchronous local candidate
// extraction without ever blocking or failing the completed run.
func (s *Server) SchedulePostRunExtraction(runID string) {
	if strings.TrimSpace(runID) == "" {
		return
	}
	s.extractMu.Lock()
	ch := s.extractCh
	s.extractMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- runID:
	default:
		log.Printf("post-run memory extraction queue full; dropping run %s", runID)
	}
}

// ExtractRunSync executes local post-run candidate extraction synchronously for
// one completed attended native-chat run and returns how many inert pending
// inbox candidates were created. External ingress origins (channel gateway,
// inbound MCP, inbound A2A), automations, delegations, continuations, and any
// timeout, extractor error, or malformed item write nothing.
func (s *Server) ExtractRunSync(ctx context.Context, runID string) (int, error) {
	if s.vault == nil || s.repo == nil || s.extractor == nil {
		return 0, nil
	}
	tierSettings, err := s.repo.MemorySettings(ctx)
	if err != nil {
		return 0, err
	}
	if !tierSettings.AutoExtractActive() {
		return 0, nil
	}
	evidence, eligible, err := s.repo.LoadUserExtractionEvidence(ctx, runID)
	if err != nil || !eligible {
		return 0, err
	}

	sessionSettings, err := s.repo.GetSessionMemorySettings(ctx, evidence.SessionID)
	if err != nil {
		return 0, err
	}
	effective := repository.ResolveEffectiveMemoryPolicy(tierSettings, sessionSettings.Control, nil)
	if evidence.HasMemoryPolicy {
		effective.Belief = effective.Belief && evidence.MemoryPolicy.Belief
		effective.Profile = effective.Profile && evidence.MemoryPolicy.Profile
	}
	if !effective.Belief && !effective.Profile {
		return 0, nil
	}

	pendingCount, err := s.repo.CountPendingAutoExtractedCandidates(ctx, evidence.SessionID)
	if err != nil {
		return 0, err
	}
	remainingBudget := maxPendingAutoExtractedPerSession - pendingCount
	if remainingBudget <= 0 {
		return 0, nil
	}

	extractCtx, cancel := context.WithTimeout(ctx, s.extractionTimeout)
	defer cancel()

	rawCandidates, err := s.extractor.Extract(extractCtx, ExtractionInput{
		UserMessage: evidence.UserContent,
	})
	if err != nil || extractCtx.Err() != nil {
		// Timed-out or failed extraction writes nothing.
		return 0, nil
	}
	validated, err := validateExtractedBatch(rawCandidates)
	if err != nil {
		// Malformed extraction output writes nothing.
		return 0, nil
	}
	if len(validated) == 0 {
		return 0, nil
	}

	claimSet, err := s.repo.LoadSessionMemoryClaimSet(extractCtx, evidence.SessionID)
	if err != nil || extractCtx.Err() != nil {
		return 0, nil
	}

	created := 0
	for _, item := range validated {
		if created >= remainingBudget {
			break
		}
		if item.Kind == repository.MemoryCandidateKindBelief && !effective.Belief {
			continue
		}
		if item.Kind == repository.MemoryCandidateKindProfileEdit && !effective.Profile {
			continue
		}
		if claimSet.Contains(item.Body) {
			continue
		}
		candidate, createErr := s.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
			SessionID:       evidence.SessionID,
			SourceMessageID: evidence.UserMessageID,
			Origin:          repository.MemoryCandidateOriginAutoExtract,
			Kind:            item.Kind,
			Title:           item.Title,
			Body:            item.Body,
			Sensitivity:     backendegress.SensitivityLocalOnly,
		})
		if createErr != nil {
			return created, createErr
		}
		claimSet.Add(item.Body)
		if auditErr := s.recordForRun(ctx, evidence.RunID, "memory.candidate.extracted", candidate.CandidateID, map[string]any{
			"kind":   candidate.Kind,
			"origin": repository.MemoryCandidateOriginAutoExtract,
		}); auditErr != nil {
			log.Printf("record auto-extract audit for %s: %v", candidate.CandidateID, auditErr)
		}
		targetTier := repository.MemoryTraceTierBelief
		if candidate.Kind == repository.MemoryCandidateKindProfileEdit {
			targetTier = repository.MemoryTraceTierProfile
		}
		_, _ = s.repo.RecordMemoryTrace(ctx, repository.MemoryTraceInput{
			SessionID:   evidence.SessionID,
			RunID:       evidence.RunID,
			EventKind:   repository.MemoryTraceEventExtracted,
			SourceKind:  repository.MemoryTraceSourceVault,
			Reason:      repository.MemoryTraceReasonAutoExtract,
			CandidateID: candidate.CandidateID,
			MessageID:   evidence.UserMessageID,
			TargetTier:  targetTier,
			Sensitivity: backendegress.SensitivityLocalOnly,
		})
		created++
	}
	return created, nil
}

// PurgeExpiredAutoExtractedCandidates enforces the documented 30-day retention
// bound for unreviewed auto-extracted inbox proposals via the maintenance loop.
func (s *Server) PurgeExpiredAutoExtractedCandidates(ctx context.Context) error {
	if s.repo == nil || s.vault == nil {
		return nil
	}
	_, err := s.repo.PurgeExpiredAutoExtractedCandidates(ctx, time.Now().UTC().Add(-repository.AutoExtractCandidateTTL))
	return err
}
