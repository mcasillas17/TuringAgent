package watches

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
)

const (
	maxConcurrentPollSlots   = 4
	maxPagesPerStream        = 3
	fixedPerPage             = 100
	maxElementBytes          = 1 << 20 // 1 MiB per JSON array element
	maxHydrationsPerPoll     = 10
	defaultRateLimitReserve  = 1000
	pacerRatePerSecond       = 5.0
	pacerBurst               = 10.0
	requestHeaderTimeout     = 30 * time.Second
	requestIdleReadTimeout   = 30 * time.Second
	requestMaxDuration       = 5 * time.Minute
	pollMaxDuration          = 10 * time.Minute
	repoNameRefreshInterval  = time.Hour
	overlapWindow            = 5 * time.Second
	retentionSweepBatchSize  = 100
	retentionSweepTickBudget = time.Second
)

// PollDueWatchesDuty is the maintenance.Loop duty that dispatches due GitHub
// watches into the bounded 4-slot FIFO poll pool without blocking the
// maintenance goroutine.
func (s *Server) PollDueWatchesDuty(ctx context.Context) error {
	due, err := s.repo.ListDueWatches(ctx, s.currentNow(), 32)
	if err != nil {
		return err
	}
	for _, watch := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if s.connectionReserveActive(watch.ConnectionID, s.currentNow()) {
			continue
		}
		s.launchPollAsync(watch.WatchID)
	}
	return nil
}

func (s *Server) launchPollAsync(watchID string) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	if _, running := s.activePolls[watchID]; running {
		s.mu.Unlock()
		return
	}
	select {
	case s.pollSlots <- struct{}{}:
	default:
		s.mu.Unlock()
		return
	}
	pollCtx, cancel := context.WithTimeout(context.Background(), pollMaxDuration)
	s.activePolls[watchID] = cancel
	s.pollWG.Add(1)
	s.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			s.mu.Lock()
			delete(s.activePolls, watchID)
			s.mu.Unlock()
			<-s.pollSlots
			s.pollWG.Done()
		}()
		if err := s.runWatchPoll(pollCtx, watchID); err != nil && pollCtx.Err() == nil {
			log.Printf("watches: poll %s: %v", watchID, err)
		}
	}()
}

// PollWatch runs one synchronous poll of watchID under ctx (used by tests and
// direct triggers). It respects the activePolls map so CancelWatchPoll and
// CancelAllPolls cancel it immediately.
func (s *Server) PollWatch(ctx context.Context, watchID string) error {
	pollCtx, cancel := context.WithTimeout(ctx, pollMaxDuration)
	defer cancel()

	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return context.Canceled
	}
	if _, running := s.activePolls[watchID]; running {
		s.mu.Unlock()
		return nil
	}
	s.activePolls[watchID] = cancel
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.activePolls, watchID)
		s.mu.Unlock()
	}()
	return s.runWatchPoll(pollCtx, watchID)
}

func (s *Server) runWatchPoll(pollCtx context.Context, watchID string) error {
	pollStart := s.currentNow()
	snap, err := s.repo.ReadWatchPollSnapshot(pollCtx, watchID)
	if err != nil {
		if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
			if snap.Watch.WatchID != "" && snap.Watch.Enabled && !snap.Watch.Deleting {
				s.suspendWatchAndHint(context.WithoutCancel(pollCtx), snap.Watch.WatchID, snap.Watch.Generation, repository.WatchSuspendConnectionUnavail)
			}
			return nil
		}
		if errors.Is(err, repository.ErrWatchPollFenced) || errors.Is(err, repository.ErrWatchNotFound) {
			return nil
		}
		return err
	}
	if snap.UnattendedQuiet {
		// TUR-028b: quiet is on or draining -> zero requests, cursors untouched.
		return nil
	}
	watch := snap.Watch
	if len(watch.Repositories) == 0 {
		return nil
	}
	if s.connectionReserveActive(watch.ConnectionID, pollStart) {
		return nil
	}
	if s.sealer == nil || !s.sealer.SealedWithThisKey(snap.SealedCiphertext) {
		s.suspendWatchAndHint(context.WithoutCancel(pollCtx), watch.WatchID, watch.Generation, repository.WatchSuspendConnectionUnavail)
		return nil
	}
	credential, err := s.sealer.Open(snap.SealedCiphertext, []byte(watch.ConnectionID))
	if err != nil {
		s.suspendWatchAndHint(context.WithoutCancel(pollCtx), watch.WatchID, watch.Generation, repository.WatchSuspendConnectionUnavail)
		return nil
	}
	defer func() {
		for i := range credential {
			credential[i] = 0
		}
	}()

	// Index existing stream states by (repo_id, stream).
	streamMap := make(map[streamKey]repository.WatchStreamStatus, len(watch.Streams))
	for _, st := range watch.Streams {
		streamMap[streamKey{repoID: st.RepoID, stream: st.Stream}] = st
	}

	numRepos := len(watch.Repositories)
	startIdx := (watch.LastRepositoryBegun + 1) % numRepos
	if startIdx < 0 || startIdx >= numRepos {
		startIdx = 0
	}

	lastRepoBegun := watch.LastRepositoryBegun
	begunAny := false
	hydrationsUsed := 0
	stopped := false
	rateLimited := false
	var rateLimitReset time.Time
	proposalsChanged := false
	var directFires []repository.AutomationFire

	// Write rotation & next_poll_at at most once when poll ends or stops.
	defer func() {
		finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if !stopped && !rateLimited && begunAny {
			nextPoll := s.currentNow().Add(time.Duration(watch.PollIntervalSeconds) * time.Second)
			_ = s.repo.CommitWatchRotation(finishCtx, watch.WatchID, watch.Generation, lastRepoBegun, nextPoll, true)
		} else if begunAny && lastRepoBegun != watch.LastRepositoryBegun {
			_ = s.repo.CommitWatchRotation(finishCtx, watch.WatchID, watch.Generation, lastRepoBegun, time.Time{}, false)
		}
		if len(directFires) > 0 {
			for _, fire := range directFires {
				s.publishFireEvents(fire.SessionUpdatedEvent, fire.QueuedEvent, fire.RoutingEvents)
			}
			s.dispatchPending(finishCtx, "proactive watch auto fire")
		}
		if proposalsChanged {
			s.hintAttention()
		}
	}()

	httpClient := s.pollHTTPClient()
	runDefaults := repository.AutomationRunDefaults{
		AgentID:             "general_assistant",
		ModelProvider:       backendegress.LocalProvider,
		Model:               s.opts.LocalModel,
		ValidateRouting:     s.opts.ValidateRouting,
		ResolveCapabilities: s.opts.ResolveCapabilities,
	}

	for step := 0; step < numRepos; step++ {
		repoIdx := (startIdx + step) % numRepos
		repo := watch.Repositories[repoIdx]
		if pollCtx.Err() != nil {
			// Poll deadline or external cancellation: remaining streams are unreached (behind).
			if errors.Is(pollCtx.Err(), context.DeadlineExceeded) {
				s.markUnreachedStreamsBehind(watch, snap.SealedCiphertext, streamMap, startIdx, step)
			}
			stopped = true
			return nil
		}
		// Per-request fence before beginning this repository.
		if err := s.checkFenceBeforeRequest(pollCtx, watch, snap.SealedCiphertext); err != nil {
			stopped = true
			return nil
		}
		lastRepoBegun = repoIdx
		begunAny = true

		// Read issue stream BEFORE comment stream so comment labels come from
		// this poll's issue page whenever possible without extra hydrations.
		threadLabels := make(map[int][]string)
		nameRefreshedThisPoll := false

		for _, streamName := range []string{repository.WatchStreamIssues, repository.WatchStreamComments} {
			if pollCtx.Err() != nil {
				if errors.Is(pollCtx.Err(), context.DeadlineExceeded) {
					if streamName == repository.WatchStreamComments {
						s.markStreamBehind(watch, snap.SealedCiphertext, streamMap, repo.RepoID, repository.WatchStreamComments)
					} else {
						s.markStreamBehind(watch, snap.SealedCiphertext, streamMap, repo.RepoID, repository.WatchStreamIssues)
						s.markStreamBehind(watch, snap.SealedCiphertext, streamMap, repo.RepoID, repository.WatchStreamComments)
					}
					s.markUnreachedStreamsBehind(watch, snap.SealedCiphertext, streamMap, startIdx, step+1)
				}
				stopped = true
				return nil
			}
			state := streamMap[streamKey{repoID: repo.RepoID, stream: streamName}]
			if state.WatchID == "" {
				state = repository.WatchStreamStatus{
					WatchID:   watch.WatchID,
					RepoID:    repo.RepoID,
					Stream:    streamName,
					Since:     repository.FormatWatchCursor(pollStart),
					StartedAt: watch.EnabledAt,
				}
			}

			outcome := s.pollOneStream(pollCtx, httpClient, watch, repo, state, credential, snap.SealedCiphertext, pollStart, threadLabels, &hydrationsUsed, runDefaults)
			if outcome.updatedDisplayName != "" {
				repo.DisplayName = outcome.updatedDisplayName
				nameRefreshedThisPoll = true
				s.markRepoNameChecked(watch.WatchID, repo.RepoID, s.currentNow())
			}
			if outcome.proposalsChanged {
				proposalsChanged = true
			}
			if len(outcome.directFires) > 0 {
				directFires = append(directFires, outcome.directFires...)
			}
			if outcome.suspendedCause != "" {
				s.suspendWatchAndHint(context.WithoutCancel(pollCtx), watch.WatchID, watch.Generation, outcome.suspendedCause)
				stopped = true
				return nil
			}
			if outcome.deadlineCut {
				if streamName == repository.WatchStreamIssues {
					s.markStreamBehind(watch, snap.SealedCiphertext, streamMap, repo.RepoID, repository.WatchStreamComments)
				}
				s.markUnreachedStreamsBehind(watch, snap.SealedCiphertext, streamMap, startIdx, step+1)
				stopped = true
				return nil
			}
			if outcome.stopped {
				stopped = true
				return nil
			}
			if outcome.rateLimited {
				rateLimited = true
				rateLimitReset = outcome.rateLimitReset
				nextBackoff := watch.RateLimitBackoffCount + 1
				if rateLimitReset.IsZero() {
					backoff := time.Minute << min(nextBackoff-1, 6)
					rateLimitReset = s.currentNow().Add(backoff)
				}
				_ = s.repo.SetWatchRateLimitBackoff(context.WithoutCancel(pollCtx), watch.WatchID, watch.Generation, rateLimitReset, nextBackoff)
				return nil
			}
			if outcome.reserveHit {
				return nil
			}
		}

		// Optional unconditional repository display-name refresh (at most 1/hour
		// when no issue object or successful repo request checked it in the last hour).
		if !nameRefreshedThisPoll && s.repoNameCheckDue(watch.WatchID, repo.RepoID, s.currentNow()) {
			if err := s.checkFenceBeforeRequest(pollCtx, watch, snap.SealedCiphertext); err != nil {
				stopped = true
				return nil
			}
			repoRes := s.refreshRepoDisplayName(pollCtx, httpClient, watch, repo, credential, snap.SealedCiphertext)
			if repoRes.suspendedCause != "" {
				s.suspendWatchAndHint(context.WithoutCancel(pollCtx), watch.WatchID, watch.Generation, repoRes.suspendedCause)
				stopped = true
				return nil
			}
			if repoRes.stopped {
				stopped = true
				return nil
			}
		}
	}
	return nil
}

type streamKey struct {
	repoID int64
	stream string
}

type streamPollOutcome struct {
	updatedDisplayName string
	proposalsChanged   bool
	directFires        []repository.AutomationFire
	suspendedCause     string
	stopped            bool
	deadlineCut        bool
	rateLimited        bool
	rateLimitReset     time.Time
	reserveHit         bool
}

func (s *Server) pollOneStream(
	pollCtx context.Context,
	client *http.Client,
	watch repository.Watch,
	repo repository.WatchRepository,
	state repository.WatchStreamStatus,
	credential []byte,
	expectedCiphertext []byte,
	pollStart time.Time,
	threadLabels map[int][]string,
	hydrationsUsed *int,
	runDefaults repository.AutomationRunDefaults,
) streamPollOutcome {
	var outcome streamPollOutcome

	// Backlog clamp (spec §3.2): ONLY when stream is already in_backlog.
	// Keep the pre-clamp state so a failed page 1 never persists a moved since
	// without deleting pending fires.
	origSince := state.Since
	origSkippedFrom := state.LastSkippedFrom
	origSkippedTo := state.LastSkippedTo
	clampedFrom, clampedTo := "", ""
	effectiveSince := state.Since
	if state.InBacklog {
		floor24h := pollStart.Add(-repository.WatchStaleEventWindow).Truncate(time.Hour)
		storedSinceTime, parseErr := time.Parse(time.RFC3339Nano, state.Since)
		if parseErr != nil || floor24h.After(storedSinceTime) {
			clampedFrom = state.Since
			clampedTo = repository.FormatWatchCursor(floor24h)
			effectiveSince = clampedTo
			state.Since = effectiveSince
			state.Validators = nil
			state.LastSkippedFrom = clampedFrom
			state.LastSkippedTo = clampedTo
		}
	}

	sinceParam := formatGitHubSinceParam(effectiveSince)
	existingValidators := make(map[int]repository.WatchPageValidator, len(state.Validators))
	for _, v := range state.Validators {
		existingValidators[v.Page] = v
	}

	var newValidators []repository.WatchPageValidator
	var newestUpdated time.Time
	var page1LastValid time.Time
	pagesWalked := 0
	answered := false
	endedShortPage := false
	behindStop := false
	failed := false
	accessFailure := false
	lastStatus := state.LastStatusCode

	for page := 1; page <= maxPagesPerStream; page++ {
		if err := s.checkFenceBeforeRequest(pollCtx, watch, expectedCiphertext); err != nil {
			if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
				outcome.suspendedCause = repository.WatchSuspendConnectionUnavail
			} else {
				outcome.stopped = true
			}
			return outcome
		}
		if err := s.waitForPacer(pollCtx); err != nil {
			if errors.Is(pollCtx.Err(), context.DeadlineExceeded) {
				behindStop = true
				outcome.deadlineCut = true
				break
			}
			outcome.stopped = true
			return outcome
		}

		reqURL := buildStreamURL(repo.RepoID, state.Stream, sinceParam, page)
		etag := ""
		if v, ok := existingValidators[page]; ok {
			etag = v.ETag
		}

		reqCtx, reqCancel := context.WithTimeout(pollCtx, requestMaxDuration)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
		if err != nil {
			reqCancel()
			failed = true
			break
		}
		setGitHubHeaders(req, credential, etag)

		resp, err := client.Do(req)
		if err != nil {
			reqCancel()
			var redirectErr *backendegress.RedirectBlockedError
			if errors.As(err, &redirectErr) {
				outcome.suspendedCause = repository.WatchSuspendUnexpectedRedirect
				return outcome
			}
			if pollCtx.Err() != nil {
				if errors.Is(pollCtx.Err(), context.DeadlineExceeded) {
					behindStop = true
					outcome.deadlineCut = true
					break
				}
				outcome.stopped = true
				return outcome
			}
			failed = true
			break
		}

		lastStatus = resp.StatusCode
		if s.observeRateLimitHeaders(watch.ConnectionID, resp.Header, s.currentNow()) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			outcome.reserveHit = true
			return outcome
		}

		// Classify HTTP status per F10 spec §3 & §13.
		if isRedirectStatus(resp.StatusCode) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			outcome.suspendedCause = repository.WatchSuspendUnexpectedRedirect
			return outcome
		}
		if resp.StatusCode == http.StatusUnauthorized {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			outcome.suspendedCause = repository.WatchSuspendHTTP401
			return outcome
		}
		if isRateLimitResponse(resp.StatusCode, resp.Header) {
			outcome.rateLimited = true
			outcome.rateLimitReset = parseRateLimitReset(resp.Header, s.currentNow())
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			return outcome
		}
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			failed = true
			accessFailure = true
			break
		}
		if resp.StatusCode == http.StatusNotModified {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			answered = true
			pagesWalked = page
			prev := existingValidators[page]
			newValidators = append(newValidators, prev)
			if page == 1 && prev.Page1LastUpdatedAt != "" {
				if parsed, pErr := time.Parse(time.RFC3339Nano, prev.Page1LastUpdatedAt); pErr == nil {
					page1LastValid = parsed
				}
			}
			if !prev.Full {
				endedShortPage = true
				break
			}
			if page == maxPagesPerStream {
				behindStop = true
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			reqCancel()
			failed = true
			break
		}

		// Stream-decode page via boundedjson.DecodeArray (at most 100 elements, 1 MiB each)
		// wrapped in an idle read timeout reader.
		idleBody := newIdleTimeoutReader(resp.Body, requestIdleReadTimeout)
		var pageItems []repository.WatchPolledItem
		rawCount := 0
		malformedCount := 0
		var pageLastValid time.Time
		var pageNewest time.Time
		var pageObservedName string
		hydrationBudgetExhausted := false

		decodeErr := boundedjson.DecodeArray[githubStreamItem](idleBody, boundedjson.ArrayLimits{
			MaxElements:     fixedPerPage,
			MaxElementBytes: maxElementBytes,
		}, func(raw githubStreamItem) error {
			rawCount++
			if hydrationBudgetExhausted {
				return nil
			}
			item, ok, observedName, validUpdatedAt := parseGitHubStreamItem(repo.RepoID, state.Stream, raw, credential)
			if observedName != "" && repository.ValidateGitHubFullName(observedName) {
				if len(credential) == 0 || !strings.Contains(observedName, string(credential)) {
					pageObservedName = observedName
				}
			}
			// F10: even a malformed item (e.g. null author) contributes its
			// valid updated_at so the cursor can advance past it instead of
			// stalling the stream in error.
			if !validUpdatedAt.IsZero() {
				if validUpdatedAt.After(pageNewest) {
					pageNewest = validUpdatedAt
				}
				pageLastValid = validUpdatedAt
			}
			if !ok {
				malformedCount++
				return nil
			}

			if state.Stream == repository.WatchStreamIssues {
				threadLabels[item.IssueNumber] = append([]string(nil), item.Labels...)
			} else {
				// Comment labels: prefer same poll's issue page; otherwise hydrate (capped at 10/poll).
				if cached, found := threadLabels[item.IssueNumber]; found {
					item.Labels = append([]string(nil), cached...)
				} else {
					if *hydrationsUsed >= maxHydrationsPerPoll {
						hydrationBudgetExhausted = true
						return nil
					}
					*hydrationsUsed++
					labels, hydName, skipComment, hydErr := s.hydrateIssueLabels(pollCtx, client, watch, repo.RepoID, item.IssueNumber, credential, expectedCiphertext)
					if hydName != "" {
						pageObservedName = hydName
					}
					if hydErr != nil {
						return hydErr
					}
					if skipComment {
						return nil
					}
					threadLabels[item.IssueNumber] = labels
					item.Labels = labels
				}
			}
			pageItems = append(pageItems, item)
			return nil
		})
		idleBody.stop()
		_ = resp.Body.Close()
		reqCancel()

		if decodeErr != nil {
			if errors.Is(decodeErr, repository.ErrWatchPollFenced) {
				outcome.stopped = true
				return outcome
			}
			if errors.Is(decodeErr, repository.ErrConnectionNotFound) || errors.Is(decodeErr, repository.ErrConnectionNotUsable) {
				outcome.suspendedCause = repository.WatchSuspendConnectionUnavail
				return outcome
			}
			if pollCtx.Err() != nil {
				if errors.Is(pollCtx.Err(), context.DeadlineExceeded) {
					behindStop = true
					outcome.deadlineCut = true
					break
				}
				outcome.stopped = true
				return outcome
			}
			failed = true
			break
		}

		// Page 1 holding items with NO valid timestamp is a malformed response (spec §3.2).
		if page == 1 && rawCount > 0 && pageLastValid.IsZero() {
			failed = true
			break
		}

		answered = true
		pagesWalked = page
		if pageObservedName != "" {
			outcome.updatedDisplayName = pageObservedName
		}
		prevNewest := newestUpdated
		if pageNewest.After(newestUpdated) {
			newestUpdated = pageNewest
		}
		if page == 1 && !pageLastValid.IsZero() {
			page1LastValid = pageLastValid
		}

		pageFull := rawCount >= fixedPerPage
		isLastPage := !pageFull || page == maxPagesPerStream || hydrationBudgetExhausted

		// Compute tentative next stream state if this is the final page of the walk.
		var finalState *repository.WatchStreamStatus
		if isLastPage && !hydrationBudgetExhausted {
			tentative := computeNextStreamState(state, effectiveSince, pagesWalked, newestUpdated, page1LastValid,
				newValidators, resp.Header.Get("ETag"), page, pageFull, !pageFull, pageFull && page == maxPagesPerStream, false, false, lastStatus)
			finalState = &tentative
		}

		commitRes, commitErr := s.repo.CommitWatchPollPage(pollCtx, repository.WatchPageCommitInput{
			WatchID:                watch.WatchID,
			Generation:             watch.Generation,
			ExpectedCiphertext:     expectedCiphertext,
			RepoID:                 repo.RepoID,
			RepoDisplayName:        repo.DisplayName,
			UpdatedRepoDisplayName: pageObservedName,
			Stream:                 state.Stream,
			PollStart:              pollStart,
			PageReadAt:             s.currentNow(),
			ClampedFrom:            clampedFrom,
			ClampedTo:              clampedTo,
			Items:                  pageItems,
			MalformedSkipped:       malformedCount,
			FinalStreamState:       finalState,
			RunDefaults:            runDefaults,
		})
		if commitErr != nil {
			if errors.Is(commitErr, repository.ErrWatchPollFenced) {
				outcome.stopped = true
				return outcome
			}
			if errors.Is(commitErr, repository.ErrConnectionNotFound) || errors.Is(commitErr, repository.ErrConnectionNotUsable) {
				outcome.suspendedCause = repository.WatchSuspendConnectionUnavail
				return outcome
			}
			newestUpdated = prevNewest
			failed = true
			break
		}
		// Only clear clamp markers after page 1 commits them.
		clampedFrom, clampedTo = "", ""
		if commitRes.ProposalsChanged {
			outcome.proposalsChanged = true
		}
		if len(commitRes.DirectFires) > 0 {
			outcome.directFires = append(outcome.directFires, commitRes.DirectFires...)
		}
		if commitRes.ReceiptCapHit || hydrationBudgetExhausted {
			// Hold since before this incomplete page so unread items are never
			// skipped; drop validators for this page and mark stream behind.
			newestUpdated = prevNewest
			if page == 1 {
				newestUpdated = time.Time{}
				page1LastValid = time.Time{}
			}
			behindStop = true
			break
		}

		val := repository.WatchPageValidator{
			Page: page,
			ETag: resp.Header.Get("ETag"),
			Full: pageFull,
		}
		if page == 1 && !page1LastValid.IsZero() {
			val.Page1LastUpdatedAt = repository.FormatWatchCursor(page1LastValid)
		}
		newValidators = append(newValidators, val)

		if !pageFull {
			// Final state was already committed with this page.
			return outcome
		}
		if page == maxPagesPerStream {
			// Final state was already committed with this page.
			return outcome
		}
	}

	// Never persist a backlog clamp when page 1 failed before committing.
	stateForSave := state
	sinceForSave := effectiveSince
	deletePendingForClamp := clampedFrom != "" && clampedTo != "" && clampedFrom != clampedTo
	if failed && deletePendingForClamp {
		stateForSave.Since = origSince
		stateForSave.LastSkippedFrom = origSkippedFrom
		stateForSave.LastSkippedTo = origSkippedTo
		sinceForSave = origSince
		deletePendingForClamp = false
	}

	// Persist stream state when not already committed on the final 200 page
	// (304 steady-state, failure, deadline cut, or mid-page budget stop).
	nextState := computeNextStreamState(stateForSave, sinceForSave, pagesWalked, newestUpdated, page1LastValid,
		newValidators, "", 0, false, endedShortPage, behindStop, failed, accessFailure, lastStatus)

	if accessFailure && nextState.AccessFailures >= repository.WatchFailureThreshold {
		outcome.suspendedCause = suspensionCauseForStatus(lastStatus)
		return outcome
	}

	if answered || failed || behindStop {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(pollCtx), 5*time.Second)
		defer cancel()
		if err := s.repo.CommitWatchStreamState(saveCtx, watch.WatchID, watch.Generation, expectedCiphertext, nextState, deletePendingForClamp); err != nil {
			if errors.Is(err, repository.ErrWatchPollFenced) {
				outcome.stopped = true
			} else if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
				outcome.suspendedCause = repository.WatchSuspendConnectionUnavail
			}
		}
	}
	return outcome
}

func computeNextStreamState(
	prev repository.WatchStreamStatus,
	effectiveSince string,
	pagesWalked int,
	newestUpdated time.Time,
	page1LastValid time.Time,
	validators []repository.WatchPageValidator,
	currentPageETag string,
	currentPage int,
	currentPageFull bool,
	endedShortPage bool,
	behindStop bool,
	failed bool,
	accessFailure bool,
	lastStatus int,
) repository.WatchStreamStatus {
	next := prev
	next.Since = effectiveSince
	next.LastStatusCode = lastStatus

	if failed {
		next.FailedPolls++
		if accessFailure {
			next.AccessFailures++
		}
		next.Validators = nil
		return next
	}

	// Answered without failure: reset both streaks!
	if pagesWalked > 0 {
		next.FailedPolls = 0
		next.AccessFailures = 0
	}

	if currentPage > 0 {
		val := repository.WatchPageValidator{
			Page: currentPage,
			ETag: currentPageETag,
			Full: currentPageFull,
		}
		if currentPage == 1 && !page1LastValid.IsZero() {
			val.Page1LastUpdatedAt = repository.FormatWatchCursor(page1LastValid)
		}
		validators = append(validators, val)
	}

	// Cursor rule (spec §3.2):
	// 1 page: next = max(N - 5s, since)
	// >1 page: next = max(since, min(N - 5s, P - 1s))
	storedSince, _ := time.Parse(time.RFC3339Nano, effectiveSince)
	newSince := storedSince
	if !newestUpdated.IsZero() {
		candidate := newestUpdated.Add(-overlapWindow).Truncate(time.Second)
		if pagesWalked > 1 && !page1LastValid.IsZero() {
			pBound := page1LastValid.Add(-time.Second).Truncate(time.Second)
			if pBound.Before(candidate) {
				candidate = pBound
			}
		}
		if candidate.After(newSince) {
			newSince = candidate
		}
	}
	newSinceStr := repository.FormatWatchCursor(newSince)
	if !newSince.IsZero() && newSinceStr != effectiveSince {
		next.Since = newSinceStr
		next.Validators = nil // Drop validators whenever since moves!
	} else {
		next.Validators = validators
	}

	if endedShortPage {
		next.ConsecutiveBehind = 0
		next.InBacklog = false
	} else if behindStop {
		next.ConsecutiveBehind++
		next.BehindPollsTotal++
		if next.ConsecutiveBehind >= repository.WatchFailureThreshold {
			next.InBacklog = true
		}
	}
	return next
}

func (s *Server) hydrateIssueLabels(
	pollCtx context.Context,
	client *http.Client,
	watch repository.Watch,
	repoID int64,
	issueNumber int,
	credential []byte,
	expectedCiphertext []byte,
) (labels []string, observedName string, skip bool, err error) {
	if err := s.checkFenceBeforeRequest(pollCtx, watch, expectedCiphertext); err != nil {
		return nil, "", false, err
	}
	if err := s.waitForPacer(pollCtx); err != nil {
		return nil, "", false, err
	}
	reqURL := fmt.Sprintf("%s/repositories/%d/issues/%d", repository.GitHubIntegrationEndpoint, repoID, issueNumber)
	reqCtx, cancel := context.WithTimeout(pollCtx, requestMaxDuration)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, "", false, err
	}
	setGitHubHeaders(req, credential, "")
	resp, err := client.Do(req)
	if err != nil {
		// Spec §3.2: redirect on label hydration skips only that comment (never suspends).
		var redirectErr *backendegress.RedirectBlockedError
		if errors.As(err, &redirectErr) {
			return nil, "", true, nil
		}
		return nil, "", false, err
	}
	defer func() { _ = resp.Body.Close() }()
	s.observeRateLimitHeaders(watch.ConnectionID, resp.Header, s.currentNow())
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone || isRedirectStatus(resp.StatusCode) {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, "", true, nil
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, "", false, fmt.Errorf("hydration HTTP %d", resp.StatusCode)
	}
	issue, err := boundedjson.DecodeValue[githubStreamItem](resp.Body, maxElementBytes)
	if err != nil {
		return nil, "", false, err
	}
	observedName = extractRepoFullNameFromURL(issue.RepositoryURL)
	if len(credential) > 0 && strings.Contains(observedName, string(credential)) {
		observedName = ""
	}
	out := make([]string, 0, len(issue.Labels))
	for _, l := range issue.Labels {
		if l.Name != "" {
			out = append(out, redactString(l.Name, credential))
		}
	}
	return out, observedName, false, nil
}

func (s *Server) refreshRepoDisplayName(
	pollCtx context.Context,
	client *http.Client,
	watch repository.Watch,
	repo repository.WatchRepository,
	credential []byte,
	expectedCiphertext []byte,
) streamPollOutcome {
	if err := s.waitForPacer(pollCtx); err != nil {
		return streamPollOutcome{stopped: true}
	}
	reqURL := fmt.Sprintf("%s/repositories/%d", repository.GitHubIntegrationEndpoint, repo.RepoID)
	reqCtx, cancel := context.WithTimeout(pollCtx, requestMaxDuration)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
	if err != nil {
		return streamPollOutcome{}
	}
	setGitHubHeaders(req, credential, "")
	resp, err := client.Do(req)
	if err != nil {
		// Failed repository request leaves name_checked_at and stored name unchanged, no streak touched.
		return streamPollOutcome{}
	}
	defer func() { _ = resp.Body.Close() }()
	s.observeRateLimitHeaders(watch.ConnectionID, resp.Header, s.currentNow())
	if resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return streamPollOutcome{suspendedCause: repository.WatchSuspendHTTP401}
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return streamPollOutcome{}
	}
	payload, err := boundedjson.DecodeValue[struct {
		FullName string `json:"full_name"`
	}](resp.Body, maxLookupResponseBytes)
	if err != nil || !repository.ValidateGitHubFullName(payload.FullName) {
		return streamPollOutcome{}
	}
	if len(credential) > 0 && strings.Contains(payload.FullName, string(credential)) {
		return streamPollOutcome{}
	}
	if payload.FullName == repo.DisplayName {
		// Unchanged name: commit ZERO transactions, advance in-memory timer.
		s.markRepoNameChecked(watch.WatchID, repo.RepoID, s.currentNow())
		return streamPollOutcome{}
	}
	if _, err := s.repo.CommitWatchRepoDisplayName(pollCtx, watch.WatchID, watch.Generation, expectedCiphertext, repo.RepoID, payload.FullName); err != nil {
		if errors.Is(err, repository.ErrWatchPollFenced) {
			return streamPollOutcome{stopped: true}
		}
		if errors.Is(err, repository.ErrConnectionNotFound) || errors.Is(err, repository.ErrConnectionNotUsable) {
			return streamPollOutcome{suspendedCause: repository.WatchSuspendConnectionUnavail}
		}
		return streamPollOutcome{}
	}
	s.markRepoNameChecked(watch.WatchID, repo.RepoID, s.currentNow())
	return streamPollOutcome{updatedDisplayName: payload.FullName}
}

func (s *Server) markUnreachedStreamsBehind(
	watch repository.Watch,
	expectedCiphertext []byte,
	streamMap map[streamKey]repository.WatchStreamStatus,
	startIdx int,
	fromStep int,
) {
	numRepos := len(watch.Repositories)
	for step := fromStep; step < numRepos; step++ {
		repo := watch.Repositories[(startIdx+step)%numRepos]
		s.markStreamBehind(watch, expectedCiphertext, streamMap, repo.RepoID, repository.WatchStreamIssues)
		s.markStreamBehind(watch, expectedCiphertext, streamMap, repo.RepoID, repository.WatchStreamComments)
	}
}

func (s *Server) markStreamBehind(
	watch repository.Watch,
	expectedCiphertext []byte,
	streamMap map[streamKey]repository.WatchStreamStatus,
	repoID int64,
	streamName string,
) {
	st, ok := streamMap[streamKey{repoID: repoID, stream: streamName}]
	if !ok {
		return
	}
	st.ConsecutiveBehind++
	st.BehindPollsTotal++
	if st.ConsecutiveBehind >= repository.WatchFailureThreshold {
		st.InBacklog = true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.repo.CommitWatchStreamState(ctx, watch.WatchID, watch.Generation, expectedCiphertext, st, false)
}

func (s *Server) checkFenceBeforeRequest(ctx context.Context, watch repository.Watch, expectedCiphertext []byte) error {
	if ctx.Err() != nil {
		return repository.ErrWatchPollFenced
	}
	return s.repo.CheckWatchPollFence(ctx, watch.WatchID, watch.Generation, expectedCiphertext)
}

func (s *Server) suspendWatchAndHint(ctx context.Context, watchID string, generation int64, cause string) {
	suspended, err := s.repo.SuspendWatch(ctx, watchID, generation, cause)
	if err == nil && suspended {
		s.hintAttention()
	}
}

// --- Retention sweep duty (maintenance.Loop, bounded <= 100 rows/tx, <= 1s/tick) ---

// SweepRetentionDuty enforces F20 and PRO-001 retention bounds in bounded
// batches of at most 100 rows per transaction, stopping once due work finishes
// or 1 second has elapsed in this tick.
func (s *Server) SweepRetentionDuty(ctx context.Context) error {
	deadline := time.Now().Add(retentionSweepTickBudget)
	now := s.currentNow()
	receiptCutoff := now.Add(-repository.WatchRefusalReceiptRetention)
	thirtyDayCutoff := now.Add(-repository.WatchExcerptRetention)

	proposalsChanged := false
	defer func() {
		if proposalsChanged {
			s.hintAttention()
		}
	}()

	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		didWork := false

		// 1. Deadline-bound thread-session withdrawals (30-day expiry and
		// deleting watches) MUST begin before source excerpts or watch_threads
		// rows are cleared so no stranger-derived session outlives its watch.
		if s.withdrawer != nil {
			dueSessions, err := s.repo.DueWatchThreadWithdrawals(ctx, now, retentionSweepBatchSize)
			if err != nil {
				return err
			}
			for _, sid := range dueSessions {
				if time.Now().After(deadline) || ctx.Err() != nil {
					break
				}
				if err := s.withdrawer(ctx, sid); err != nil {
					log.Printf("watches: withdraw expired thread session %s: %v", sid, err)
					continue
				}
				_ = s.repo.ClearWatchThreadWithdrawAt(ctx, sid)
				didWork = true
			}
			deletingSessions, err := s.repo.DeletingWatchThreadSessions(ctx, retentionSweepBatchSize)
			if err != nil {
				return err
			}
			for _, sid := range deletingSessions {
				if time.Now().After(deadline) || ctx.Err() != nil {
					break
				}
				if err := s.withdrawer(ctx, sid); err != nil {
					log.Printf("watches: withdraw deleting-watch thread session %s: %v", sid, err)
					continue
				}
				didWork = true
			}
		}

		if n, err := s.repo.SweepExpiredIntegrationWrites(ctx, thirtyDayCutoff, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
		}
		if n, err := s.repo.SweepExpiredWatchReceipts(ctx, receiptCutoff, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
		}
		if n, err := s.repo.SweepExpiredWatchEventCopies(ctx, now, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
		}
		if n, changed, err := s.repo.SweepExpiredWatchExcerpts(ctx, thirtyDayCutoff, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
			if changed {
				proposalsChanged = true
			}
		}
		if time.Now().After(deadline) {
			break
		}
		if n, err := s.repo.SweepDismissedWatchExcerpts(ctx, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
		}
		if n, err := s.repo.SweepDeletingWatches(ctx, retentionSweepBatchSize); err != nil {
			return err
		} else if n > 0 {
			didWork = true
		}
		if !didWork {
			break
		}
	}
	return nil
}

// --- GitHub JSON item parsing & redaction ---

type githubStreamItem struct {
	ID            int64           `json:"id"`
	Number        int             `json:"number"`
	Body          string          `json:"body"`
	HTMLURL       string          `json:"html_url"`
	IssueURL      string          `json:"issue_url"`
	RepositoryURL string          `json:"repository_url"`
	CreatedAt     string          `json:"created_at"`
	UpdatedAt     string          `json:"updated_at"`
	PullRequest   json.RawMessage `json:"pull_request"`
	User          *struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"user"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func parseGitHubStreamItem(repoID int64, stream string, raw githubStreamItem, credential []byte) (repository.WatchPolledItem, bool, string, time.Time) {
	observedName := extractRepoFullNameFromURL(raw.RepositoryURL)
	var validUpdated time.Time
	if parsed, err := time.Parse(time.RFC3339, raw.UpdatedAt); err == nil {
		validUpdated = parsed.UTC()
	}
	if raw.ID <= 0 || raw.User == nil || raw.User.ID <= 0 || strings.TrimSpace(raw.HTMLURL) == "" {
		return repository.WatchPolledItem{}, false, observedName, validUpdated
	}
	createdTime, err1 := time.Parse(time.RFC3339, raw.CreatedAt)
	if err1 != nil || validUpdated.IsZero() {
		return repository.WatchPolledItem{}, false, observedName, validUpdated
	}
	updatedTime := validUpdated
	issueNumber := raw.Number
	var commentID int64
	eventKind := repository.WatchEventKindIssue
	if stream == repository.WatchStreamComments {
		eventKind = repository.WatchEventKindComment
		commentID = raw.ID
		if issueNumber <= 0 {
			issueNumber = extractIssueNumberFromURL(raw.IssueURL)
		}
	} else if len(raw.PullRequest) > 0 && string(raw.PullRequest) != "null" {
		eventKind = repository.WatchEventKindPullRequest
	}
	if issueNumber <= 0 {
		return repository.WatchPolledItem{}, false, observedName, validUpdated
	}

	// Hash raw decoded body BEFORE credential redaction for F20 Turing-authored check;
	// redact decoded strings BEFORE storing or computing excerpt_revision.
	rawHash := repository.HashGitHubCommentBody(raw.Body)
	redactedBody := redactString(raw.Body, credential)
	redactedLogin := redactString(raw.User.Login, credential)
	labels := make([]string, 0, len(raw.Labels))
	for _, l := range raw.Labels {
		if l.Name != "" {
			labels = append(labels, redactString(l.Name, credential))
		}
	}

	return repository.WatchPolledItem{
		RepoID:              repoID,
		IssueNumber:         issueNumber,
		CommentID:           commentID,
		EventKind:           eventKind,
		AuthorID:            raw.User.ID,
		AuthorLogin:         redactedLogin,
		AuthorIsBot:         strings.EqualFold(raw.User.Type, "Bot") || strings.HasSuffix(strings.ToLower(raw.User.Login), "[bot]"),
		Labels:              labels,
		RawBodySHA256:       rawHash,
		RedactedBody:        redactedBody,
		RedactedBodySHA256:  repository.HashWatchExcerpt(redactedBody),
		SourceCreatedAt:     repository.FormatTimestamp(createdTime.UTC()),
		SourceCreatedAtTime: createdTime.UTC(),
		SourceUpdatedAt:     repository.FormatTimestamp(updatedTime),
		SourceUpdatedAtTime: updatedTime,
	}, true, observedName, validUpdated
}

func redactString(value string, credential []byte) string {
	if len(credential) == 0 || value == "" {
		return value
	}
	cred := string(credential)
	if !strings.Contains(value, cred) {
		return value
	}
	replacement := strings.Repeat("\n", len(cred))
	return strings.ReplaceAll(value, cred, replacement)
}

func extractRepoFullNameFromURL(repoURL string) string {
	if repoURL == "" {
		return ""
	}
	parsed, err := url.Parse(repoURL)
	if err != nil {
		return ""
	}
	trimmed := strings.TrimPrefix(parsed.Path, "/repos/")
	if trimmed == parsed.Path {
		return ""
	}
	trimmed = strings.Trim(trimmed, "/")
	if !repository.ValidateGitHubFullName(trimmed) {
		return ""
	}
	return trimmed
}

func extractIssueNumberFromURL(issueURL string) int {
	if issueURL == "" {
		return 0
	}
	idx := strings.LastIndex(issueURL, "/issues/")
	if idx < 0 {
		return 0
	}
	rest := issueURL[idx+len("/issues/"):]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func buildStreamURL(repoID int64, stream, sinceParam string, page int) string {
	values := url.Values{}
	values.Set("sort", "updated")
	values.Set("direction", "asc")
	values.Set("per_page", strconv.Itoa(fixedPerPage))
	values.Set("page", strconv.Itoa(page))
	if sinceParam != "" {
		values.Set("since", sinceParam)
	}
	if stream == repository.WatchStreamIssues {
		values.Set("state", "all")
		return fmt.Sprintf("%s/repositories/%d/issues?%s", repository.GitHubIntegrationEndpoint, repoID, values.Encode())
	}
	return fmt.Sprintf("%s/repositories/%d/issues/comments?%s", repository.GitHubIntegrationEndpoint, repoID, values.Encode())
}

func formatGitHubSinceParam(stored string) string {
	if stored == "" {
		return ""
	}
	parsed, err := time.Parse(time.RFC3339Nano, stored)
	if err != nil {
		return stored
	}
	return parsed.UTC().Truncate(time.Second).Format(time.RFC3339)
}

func isRedirectStatus(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func isRateLimitResponse(statusCode int, header http.Header) bool {
	if statusCode == http.StatusTooManyRequests {
		return true
	}
	if statusCode == http.StatusForbidden {
		if strings.TrimSpace(header.Get("x-ratelimit-remaining")) == "0" {
			return true
		}
		if strings.TrimSpace(header.Get("retry-after")) != "" {
			return true
		}
	}
	return false
}

func parseRateLimitReset(header http.Header, now time.Time) time.Time {
	if retryAfter := strings.TrimSpace(header.Get("retry-after")); retryAfter != "" {
		if secs, err := strconv.Atoi(retryAfter); err == nil && secs > 0 {
			return now.Add(time.Duration(secs) * time.Second)
		}
		if dt, err := http.ParseTime(retryAfter); err == nil && dt.After(now) {
			return dt.UTC()
		}
	}
	if reset := strings.TrimSpace(header.Get("x-ratelimit-reset")); reset != "" {
		if unixSecs, err := strconv.ParseInt(reset, 10, 64); err == nil && unixSecs > 0 {
			t := time.Unix(unixSecs, 0).UTC()
			if t.After(now) {
				return t
			}
		}
	}
	return time.Time{}
}

func suspensionCauseForStatus(code int) string {
	switch code {
	case http.StatusUnauthorized:
		return repository.WatchSuspendHTTP401
	case http.StatusForbidden:
		return repository.WatchSuspendHTTP403
	case http.StatusNotFound:
		return repository.WatchSuspendHTTP404
	case http.StatusGone:
		return repository.WatchSuspendHTTP410
	default:
		return fmt.Sprintf("http_%d", code)
	}
}

func (s *Server) pollHTTPClient() *http.Client {
	if client := s.getHTTPClient(); client != nil {
		// Copy without whole-request Timeout so slow streaming pages can finish
		// under the per-request 5m context deadline and 30s idle read timeout.
		cp := *client
		cp.Timeout = 0
		return backendegress.NoRedirectClient(&cp)
	}
	return backendegress.NoRedirectClient(&http.Client{
		Transport: s.newSafeTransport(),
	})
}

func (s *Server) observeRateLimitHeaders(connectionID string, header http.Header, now time.Time) bool {
	remStr := strings.TrimSpace(header.Get("x-ratelimit-remaining"))
	if remStr == "" {
		return false
	}
	rem, err := strconv.Atoi(remStr)
	if err != nil {
		return false
	}
	if rem >= s.rateLimitReserve {
		return false
	}
	resetAt := parseRateLimitReset(header, now)
	if resetAt.IsZero() {
		resetAt = now.Add(time.Minute)
	}
	s.mu.Lock()
	s.connReserveResetAt[connectionID] = resetAt
	s.mu.Unlock()
	return true
}

func (s *Server) connectionReserveActive(connectionID string, now time.Time) bool {
	s.mu.Lock()
	resetAt, ok := s.connReserveResetAt[connectionID]
	s.mu.Unlock()
	return ok && now.Before(resetAt)
}

func (s *Server) repoNameCheckDue(watchID string, repoID int64, now time.Time) bool {
	s.mu.Lock()
	checkedAt, ok := s.repoNameCheckedAt[repoCheckKey{watchID: watchID, repoID: repoID}]
	s.mu.Unlock()
	if !ok {
		return true
	}
	return now.Sub(checkedAt) >= repoNameRefreshInterval
}

func (s *Server) markRepoNameChecked(watchID string, repoID int64, at time.Time) {
	s.mu.Lock()
	s.repoNameCheckedAt[repoCheckKey{watchID: watchID, repoID: repoID}] = at
	s.mu.Unlock()
}

func (s *Server) waitForPacer(ctx context.Context) error {
	p := s.getPacer()
	if p == nil {
		return nil
	}
	return p.Wait(ctx)
}

// --- Process-local token bucket pacer (300 req/min, burst 10) ---

type tokenBucket struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newTokenBucket(rate, burst float64) *tokenBucket {
	return &tokenBucket{rate: rate, burst: burst, tokens: burst, last: time.Now()}
}

func (b *tokenBucket) Wait(ctx context.Context) error {
	for {
		b.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(b.last).Seconds()
		b.last = now
		b.tokens += elapsed * b.rate
		if b.tokens > b.burst {
			b.tokens = b.burst
		}
		if b.tokens >= 1.0 {
			b.tokens -= 1.0
			b.mu.Unlock()
			return nil
		}
		waitDur := time.Duration(((1.0 - b.tokens) / b.rate) * float64(time.Second))
		if waitDur < time.Millisecond {
			waitDur = time.Millisecond
		}
		b.mu.Unlock()

		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// --- Idle read timeout reader (30s between consecutive body reads) ---

type idleTimeoutReader struct {
	src      io.ReadCloser
	timeout  time.Duration
	timer    *time.Timer
	timedOut bool
	mu       sync.Mutex
}

func newIdleTimeoutReader(src io.ReadCloser, timeout time.Duration) *idleTimeoutReader {
	r := &idleTimeoutReader{src: src, timeout: timeout}
	r.timer = time.AfterFunc(timeout, func() {
		r.mu.Lock()
		r.timedOut = true
		r.mu.Unlock()
		_ = src.Close()
	})
	return r
}

func (r *idleTimeoutReader) Read(p []byte) (int, error) {
	r.timer.Reset(r.timeout)
	n, err := r.src.Read(p)
	if err != nil {
		r.mu.Lock()
		to := r.timedOut
		r.mu.Unlock()
		if to {
			return n, errors.New("watch poller idle body read timeout")
		}
	}
	return n, err
}

func (r *idleTimeoutReader) stop() {
	r.timer.Stop()
}
