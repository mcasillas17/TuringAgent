package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
)

// AcceptWatchProposalInput confirms a two-step Start on an open watch proposal.
type AcceptWatchProposalInput struct {
	ThreadID        string
	ExcerptRevision string
	AutomationID    string
	RunDefaults     AutomationRunDefaults
}

// AcceptWatchProposalResult is the attended run started by Confirm.
type AcceptWatchProposalResult struct {
	SessionID           string
	RunID               string
	JobID               string
	TraceID             string
	SessionUpdatedEvent Event
	QueuedEvent         Event
	RoutingEvents       []Event
}

// SetProactiveAutoEnabled controls whether TURING_PROACTIVE_AUTO_ENABLED is
// active for watch mode changes, direct auto fires, and pending-fire hooks.
func (r *Repository) SetProactiveAutoEnabled(enabled bool) {
	r.proactiveAutoEnabled = enabled
}

// ProactiveAutoEnabled reports whether TURING_PROACTIVE_AUTO_ENABLED is on.
func (r *Repository) ProactiveAutoEnabled() bool {
	return r.proactiveAutoEnabled
}

// IsWatchThreadSession reports whether sessionID is currently attached to a
// proactive GitHub watch thread.
func (r *Repository) IsWatchThreadSession(ctx context.Context, sessionID string) (bool, error) {
	return isWatchThreadSessionTx(ctx, r.db, sessionID)
}

// ListWatchProposals lists open, undismissed watch proposals (optionally
// filtered to one watchID).
func (r *Repository) ListWatchProposals(ctx context.Context, watchID string) ([]WatchProposal, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	query := `
		SELECT t.id
		FROM watch_threads t
		JOIN watches w ON w.id = t.watch_id
		WHERE t.proposal_status = 'open'
		  AND t.dismissed_at IS NULL
		  AND w.deleting = 0`
	var args []any
	if strings.TrimSpace(watchID) != "" {
		query += ` AND t.watch_id = ?`
		args = append(args, strings.TrimSpace(watchID))
	}
	query += ` ORDER BY COALESCE(t.proposal_opened_at, t.updated_at) DESC, t.id ASC LIMIT 100`
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	var threadIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		threadIDs = append(threadIDs, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	proposals := make([]WatchProposal, 0, len(threadIDs))
	for _, tid := range threadIDs {
		p, err := getWatchProposalTx(ctx, tx, tid)
		if errors.Is(err, ErrWatchThreadNotFound) || errors.Is(err, ErrWatchProposalNotOpen) {
			continue
		}
		if err != nil {
			return nil, err
		}
		proposals = append(proposals, p)
	}
	return proposals, tx.Commit()
}

// GetWatchProposal reads one open proposal's preview, including its bounded
// plain-text excerpt, revision hash, and matched event automations annotated
// with unconfined-MCP startability checks.
func (r *Repository) GetWatchProposal(ctx context.Context, threadID string) (WatchProposal, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return WatchProposal{}, err
	}
	defer func() { _ = tx.Rollback() }()
	p, err := getWatchProposalTx(ctx, tx, threadID)
	if err != nil {
		return WatchProposal{}, err
	}
	return p, tx.Commit()
}

func getWatchProposalTx(ctx context.Context, tx *sql.Tx, threadID string) (WatchProposal, error) {
	thread, err := watchThreadByIDTx(ctx, tx, threadID)
	if err != nil {
		return WatchProposal{}, err
	}
	if thread.ProposalStatus != WatchProposalOpen || thread.DismissedAt != "" {
		return WatchProposal{}, ErrWatchProposalNotOpen
	}
	watch, err := watchByIDTx(ctx, tx, thread.WatchID)
	if err != nil {
		return WatchProposal{}, err
	}
	if watch.Deleting {
		return WatchProposal{}, ErrWatchNotFound
	}
	event, err := watchEventByIDTx(ctx, tx, thread.ProposalEventID)
	if err != nil {
		return WatchProposal{}, ErrWatchProposalNotOpen
	}
	if !event.ExcerptHeld || event.DismissGeneration < thread.DismissGeneration {
		return WatchProposal{}, ErrWatchProposalNotOpen
	}
	repoName := thread.RepoDisplayName
	for _, repo := range watch.Repositories {
		if repo.RepoID == thread.RepoID {
			repoName = repo.DisplayName
			break
		}
	}
	matches := make([]WatchProposalMatch, 0, len(thread.MatchedAutomations))
	for _, autoID := range thread.MatchedAutomations {
		auto, err := automationByIDTx(ctx, tx, autoID)
		if err != nil || !auto.Enabled {
			continue
		}
		confined, err := automationToolsConfinedTx(ctx, tx, auto.AllowedTools)
		if err != nil {
			return WatchProposal{}, err
		}
		match := WatchProposalMatch{
			AutomationID:   auto.AutomationID,
			AutomationName: auto.Name,
			AllowedTools:   auto.AllowedTools,
			Startable:      confined,
		}
		if !confined {
			match.UnstartableReason = WatchReasonUnconfinedMCPTool
		}
		matches = append(matches, match)
	}
	return WatchProposal{
		ThreadID:        thread.ThreadID,
		WatchID:         watch.WatchID,
		WatchName:       watch.Name,
		RepoID:          thread.RepoID,
		Repository:      repoName,
		IssueNumber:     thread.IssueNumber,
		EventID:         event.EventID,
		EventKind:       event.EventKind,
		AuthorLogin:     event.AuthorLogin,
		AuthorIsBot:     event.AuthorIsBot,
		Labels:          event.Labels,
		Excerpt:         event.Excerpt,
		ExcerptRevision: event.ExcerptRevision,
		ObserveOnly:     event.ObserveOnly,
		Status:          thread.ProposalStatus,
		Reason:          thread.ProposalReason,
		SessionID:       thread.SessionID,
		Matches:         matches,
		OpenedAt:        thread.ProposalOpenedAt,
		DismissedAt:     thread.DismissedAt,
	}, nil
}

// AcceptWatchProposal executes the two-step Start Confirm: validates the
// proposal is open, undismissed, revision-matched, and confined, closes the
// proposal, and enqueues an attended local-only run into the thread's current
// session (or a new one titled "owner/repo#number").
func (r *Repository) AcceptWatchProposal(ctx context.Context, input AcceptWatchProposalInput) (AcceptWatchProposalResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	thread, err := watchThreadByIDTx(ctx, tx, input.ThreadID)
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if thread.ProposalStatus != WatchProposalOpen || thread.DismissedAt != "" {
		return AcceptWatchProposalResult{}, ErrWatchProposalNotOpen
	}
	watch, err := watchByIDTx(ctx, tx, thread.WatchID)
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if watch.Deleting {
		return AcceptWatchProposalResult{}, ErrWatchDeleting
	}
	if !watch.Enabled || watch.Suspended {
		return AcceptWatchProposalResult{}, ErrWatchProposalNotOpen
	}
	event, err := watchEventByIDTx(ctx, tx, thread.ProposalEventID)
	if err != nil || !event.ExcerptHeld || event.DismissGeneration < thread.DismissGeneration {
		return AcceptWatchProposalResult{}, ErrWatchProposalNotOpen
	}
	// Spec §5.2: re-check current watch scope & actor eligibility at Confirm.
	if !watchScopeStillAdmitsEvent(watch, event) {
		return AcceptWatchProposalResult{}, ErrWatchProposalNotOpen
	}
	if strings.TrimSpace(input.ExcerptRevision) == "" || input.ExcerptRevision != event.ExcerptRevision {
		return AcceptWatchProposalResult{}, ErrWatchProposalStaleRevision
	}

	var promptPrefix string
	var selectedTools []string
	if len(thread.MatchedAutomations) > 0 {
		chosenID := strings.TrimSpace(input.AutomationID)
		if chosenID == "" && len(thread.MatchedAutomations) == 1 {
			chosenID = thread.MatchedAutomations[0]
		}
		if !slices.Contains(thread.MatchedAutomations, chosenID) {
			return AcceptWatchProposalResult{}, ErrWatchProposalAutomationBad
		}
		auto, err := automationByIDTx(ctx, tx, chosenID)
		if err != nil || !auto.Enabled || auto.Schedule.Kind != ScheduleEvent || auto.WatchID != watch.WatchID {
			return AcceptWatchProposalResult{}, ErrWatchProposalAutomationBad
		}
		if auto.EventPredicate == nil || !auto.EventPredicate.Matches(event.RepoID, event.EventKind, event.AuthorID, event.Labels) {
			return AcceptWatchProposalResult{}, ErrWatchProposalAutomationBad
		}
		confined, err := automationToolsConfinedTx(ctx, tx, auto.AllowedTools)
		if err != nil {
			return AcceptWatchProposalResult{}, err
		}
		if !confined {
			return AcceptWatchProposalResult{}, ErrWatchProposalUnconfinedTool
		}
		promptPrefix = auto.Prompt
		for _, t := range auto.AllowedTools {
			selectedTools = append(selectedTools, t.ServerName+"/"+t.ToolName)
		}
	} else if strings.TrimSpace(input.AutomationID) != "" {
		return AcceptWatchProposalResult{}, ErrWatchProposalAutomationBad
	}

	repoName := thread.RepoDisplayName
	for _, repo := range watch.Repositories {
		if repo.RepoID == thread.RepoID {
			repoName = repo.DisplayName
			break
		}
	}
	at := now()
	sessionID, err := ensureWatchThreadSessionTx(ctx, tx, &thread, repoName, event.CreatedAt, at)
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	framedEvent, err := backendegress.FrameWatchEvent(event.Excerpt)
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	jobUserText := framedEvent
	if promptPrefix != "" {
		jobUserText = promptPrefix + "\n\n" + framedEvent
	}
	modelProvider := input.RunDefaults.ModelProvider
	if modelProvider == "" {
		modelProvider = backendegress.LocalProvider
	}
	if modelProvider != backendegress.LocalProvider {
		return AcceptWatchProposalResult{}, ErrWatchThreadLocalOnly
	}
	agentID := input.RunDefaults.AgentID
	if agentID == "" {
		agentID = "general_assistant"
	}
	disableAll := watchThreadMemoryControl()
	enqueued, err := r.enqueueUserMessageTx(ctx, tx, EnqueueUserMessageInput{
		SessionID:            sessionID,
		Content:              event.Excerpt,
		ContentType:          backendegress.WatchEventContentType,
		JobUserText:          jobUserText,
		AgentID:              agentID,
		ModelProvider:        backendegress.LocalProvider,
		Model:                input.RunDefaults.Model,
		ResolveLocalModel:    input.RunDefaults.ResolveLocalModel,
		SelectedTools:        selectedTools,
		EnforceSelectedTools: true,
		watchInternalTools:   true,
		EnforceAllowedSkills: true,
		AllowedSkillFolders:  nil,
		MemoryControl:        &disableAll,
		Unattended:           false, // Attended: the owner confirmed Start.
		ValidateRouting:      input.RunDefaults.ValidateRouting,
		ResolveCapabilities:  input.RunDefaults.ResolveCapabilities,
	})
	if err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if err := recordWatchEventExpiryTx(ctx, tx, enqueued.UserMessageID, enqueued.JobID, event.CreatedAt); err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_events SET started_run_at = COALESCE(started_run_at, ?) WHERE id = ?
	`, at, event.EventID); err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads
		SET proposal_status = ?, proposal_reason = '', updated_at = ?
		WHERE id = ?
	`, WatchProposalAccepted, at, thread.ThreadID); err != nil {
		return AcceptWatchProposalResult{}, err
	}
	auditPayload, _ := json.Marshal(map[string]any{
		"watchId":      watch.WatchID,
		"threadId":     thread.ThreadID,
		"eventId":      event.EventID,
		"automationId": input.AutomationID,
		"runId":        enqueued.RunID,
	})
	if err := recordAuditTx(ctx, tx, enqueued.RunID, "client", "", "watch.proposal.accepted", thread.ThreadID, string(auditPayload)); err != nil {
		return AcceptWatchProposalResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AcceptWatchProposalResult{}, err
	}
	return AcceptWatchProposalResult{
		SessionID:           sessionID,
		RunID:               enqueued.RunID,
		JobID:               enqueued.JobID,
		TraceID:             enqueued.TraceID,
		SessionUpdatedEvent: enqueued.SessionUpdatedEvent,
		QueuedEvent:         enqueued.QueuedEvent,
		RoutingEvents:       enqueued.RoutingEvents,
	}, nil
}

// DismissWatchProposal implements F17 sticky dismissal in ONE bounded
// transaction: closes the open proposal, sets dismissed_at, increments
// dismiss_generation, marks dismiss_sweep_pending = 1, and records a
// content-free audit row. It NEVER updates watch_events inline (the bounded
// maintenance sweep clears pre-Dismiss unused excerpts asynchronously).
func (r *Repository) DismissWatchProposal(ctx context.Context, threadID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var watchID string
	err = tx.QueryRowContext(ctx, `SELECT watch_id FROM watch_threads WHERE id = ?`, threadID).Scan(&watchID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWatchThreadNotFound
	}
	if err != nil {
		return err
	}
	at := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads
		SET proposal_status = ?, proposal_reason = '',
			dismissed_at = ?, dismiss_generation = dismiss_generation + 1,
			dismiss_sweep_pending = 1, updated_at = ?
		WHERE id = ?
	`, WatchProposalDismissed, at, at, threadID); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{"watchId": watchID, "threadId": threadID})
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.proposal.dismissed", threadID, string(payload)); err != nil {
		return err
	}
	return tx.Commit()
}

// ListWatchThreads lists tracked threads for a watch (including dismissed ones
// so the owner can choose "Watch this thread again").
func (r *Repository) ListWatchThreads(ctx context.Context, watchID string) ([]WatchThread, error) {
	rows, err := r.db.QueryContext(ctx, watchThreadSelect+`
		WHERE watch_id = ?
		ORDER BY updated_at DESC, id ASC
		LIMIT 200
	`, watchID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanWatchThreads(rows)
}

// RewatchThread clears dismissed_at while preserving dismiss_generation so
// pre-Dismiss events stay permanently dismissed and only new events propose.
func (r *Repository) RewatchThread(ctx context.Context, threadID string) (WatchThread, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchThread{}, err
	}
	defer func() { _ = tx.Rollback() }()
	thread, err := watchThreadByIDTx(ctx, tx, threadID)
	if err != nil {
		return WatchThread{}, err
	}
	at := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads SET dismissed_at = NULL, updated_at = ? WHERE id = ?
	`, at, threadID); err != nil {
		return WatchThread{}, err
	}
	payload, _ := json.Marshal(map[string]any{"watchId": thread.WatchID, "threadId": threadID})
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.thread.rewatched", threadID, string(payload)); err != nil {
		return WatchThread{}, err
	}
	updated, err := watchThreadByIDTx(ctx, tx, threadID)
	if err != nil {
		return WatchThread{}, err
	}
	if err := tx.Commit(); err != nil {
		return WatchThread{}, err
	}
	return updated, nil
}

// DetachWatchThreadSession ("Treat as normal conversation") detaches a chat
// session from its watch thread so future turns run with normal persona,
// profile, skills, and search visibility, while existing watch_event messages
// still keep their independent 30-day watch_event_expiries copy cuts.
func (r *Repository) DetachWatchThreadSession(ctx context.Context, sessionID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var threadID, watchID string
	err = tx.QueryRowContext(ctx, `
		SELECT id, watch_id FROM watch_threads WHERE session_id = ?
	`, sessionID).Scan(&threadID, &watchID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWatchThreadNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads
		SET session_id = NULL, session_withdraw_at = NULL, updated_at = ?
		WHERE id = ?
	`, now(), threadID); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{"watchId": watchID, "threadId": threadID, "sessionId": sessionID})
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.thread.detached", sessionID, string(payload)); err != nil {
		return err
	}
	return tx.Commit()
}

// IsWatchThreadSessionTx reports whether sessionID is currently attached to a
// watch thread (one probe of unique idx_watch_threads_session_id).
func isWatchThreadSessionTx(ctx context.Context, q rowQuerier, sessionID string) (bool, error) {
	var attached bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watch_threads WHERE session_id = ?)`, sessionID).Scan(&attached)
	return attached, err
}

func watchThreadMemoryControl() MemoryControl {
	f := false
	return MemoryControl{
		Enabled:        &f,
		PersonaEnabled: &f,
		ProfileEnabled: &f,
		BeliefEnabled:  &f,
		RecallEnabled:  &f,
	}
}

// fireEventAutomationTx runs inside the caller's open transaction (either the
// poller's page tx or applyRunTransitionTx's terminal hook). It enforces quiet,
// eligibility, unattended read-only tool ceiling, per-thread 500-run cap, and
// per-(session, automation) coalescing via watch_pending_fires.
//
// Returns (fire, coalesced, fallbackProposalReason, err).
func (r *Repository) fireEventAutomationTx(
	ctx context.Context,
	tx *sql.Tx,
	watch Watch,
	thread WatchThread,
	event WatchEvent,
	auto Automation,
	defaults AutomationRunDefaults,
) (AutomationFire, bool, string, error) {
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return AutomationFire{}, false, "", err
	}
	if fenced {
		return AutomationFire{}, false, "", ErrWatchPollFenced
	}
	if !r.proactiveAutoEnabled || !watch.Enabled || watch.Deleting || watch.Suspended || watch.Mode != WatchModeAuto {
		return AutomationFire{}, false, "watch_not_auto", nil
	}
	if event.ObserveOnly || !auto.Enabled || auto.EventPredicate == nil || !MayFireUnattended(*auto.EventPredicate) {
		return AutomationFire{}, false, "not_auto_eligible", nil
	}
	if thread.DismissedAt != "" || event.DismissGeneration < thread.DismissGeneration {
		return AutomationFire{}, false, "thread_dismissed", nil
	}

	// Check whether an active watch-fired run of this automation is already
	// underway in the thread's current active session (spec §6.1: coalescing
	// counts only runs whose automation_runs row has a watch_event_id).
	currentSessionActive := false
	if thread.SessionID != "" {
		currentSessionActive, err = automationSessionActiveTx(ctx, tx, thread.SessionID)
		if err != nil {
			return AutomationFire{}, false, "", err
		}
	}
	if currentSessionActive {
		var hasActiveWatchRun bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1
				FROM automation_runs ar
				JOIN agent_runs r ON r.id = ar.run_id
				WHERE ar.automation_id = ?
				  AND ar.watch_event_id IS NOT NULL
				  AND r.session_id = ?
				  AND r.status IN ('queued', 'running', 'recovering', 'waiting_approval')
			)
		`, auto.AutomationID, thread.SessionID).Scan(&hasActiveWatchRun); err != nil {
			return AutomationFire{}, false, "", err
		}
		if hasActiveWatchRun {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO watch_pending_fires (session_id, automation_id, watch_id, thread_id, watch_event_id, created_at)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT(session_id, automation_id) DO UPDATE SET
					watch_event_id = excluded.watch_event_id,
					created_at = excluded.created_at
			`, thread.SessionID, auto.AutomationID, watch.WatchID, thread.ThreadID, event.EventID, now()); err != nil {
				return AutomationFire{}, false, "", err
			}
			return AutomationFire{}, true, "", nil
		}
		if thread.SessionAutoRuns >= MaxWatchThreadAutoRuns {
			payload, _ := json.Marshal(map[string]any{"watchId": watch.WatchID, "threadId": thread.ThreadID, "reason": WatchReasonThreadSessionFull})
			if err := recordAuditTx(ctx, tx, "", "automation", auto.AutomationID, "watch.thread.session_full", thread.ThreadID, string(payload)); err != nil {
				return AutomationFire{}, false, "", err
			}
			return AutomationFire{}, false, WatchReasonThreadSessionFull, nil
		}
	}

	// Intersect automation allowlist with the fixed fail-closed UnattendedReadTools ceiling.
	var frozenTools []AutomationTool
	var selectedTools []string
	for _, t := range auto.AllowedTools {
		if toolpolicy.IsUnattendedReadTool(t.ServerName, t.ToolName) {
			frozenTools = append(frozenTools, t)
			selectedTools = append(selectedTools, t.ServerName+"/"+t.ToolName)
		}
	}
	modelProvider := defaults.ModelProvider
	if modelProvider == "" {
		modelProvider = backendegress.LocalProvider
	}
	if modelProvider != backendegress.LocalProvider {
		return AutomationFire{}, false, SkippedRoutingUnavailable, nil
	}
	agentID := defaults.AgentID
	if agentID == "" {
		agentID = "general_assistant"
	}
	if defaults.ValidateRouting != nil {
		req := RoutingRequirements{
			AgentID:                    agentID,
			ModelProvider:              backendegress.LocalProvider,
			Model:                      defaults.Model,
			SelectedTools:              selectedTools,
			MinimumTeamProtocolVersion: 1,
		}
		if err := defaults.ValidateRouting(ctx, req); err != nil {
			return AutomationFire{}, false, SkippedRoutingUnavailable, nil
		}
	}

	repoName := thread.RepoDisplayName
	for _, repo := range watch.Repositories {
		if repo.RepoID == thread.RepoID {
			repoName = repo.DisplayName
			break
		}
	}
	at := now()
	sessionID, err := ensureWatchThreadSessionTx(ctx, tx, &thread, repoName, event.CreatedAt, at)
	if err != nil {
		return AutomationFire{}, false, "", err
	}
	framedEvent, err := backendegress.FrameWatchEvent(event.Excerpt)
	if err != nil {
		return AutomationFire{}, false, "", err
	}
	jobUserText := auto.Prompt + "\n\n" + framedEvent
	disableAll := watchThreadMemoryControl()
	enqueued, err := r.enqueueUserMessageTx(ctx, tx, EnqueueUserMessageInput{
		SessionID:            sessionID,
		Content:              event.Excerpt,
		ContentType:          backendegress.WatchEventContentType,
		JobUserText:          jobUserText,
		AgentID:              agentID,
		ModelProvider:        backendegress.LocalProvider,
		Model:                defaults.Model,
		ResolveLocalModel:    defaults.ResolveLocalModel,
		SelectedTools:        selectedTools,
		EnforceSelectedTools: true,
		watchInternalTools:   true,
		EnforceAllowedSkills: true,
		AllowedSkillFolders:  nil,
		MemoryControl:        &disableAll,
		Unattended:           true, // Unattended: its automation_runs row is inserted below in this tx!
		ResolveCapabilities:  defaults.ResolveCapabilities,
	})
	if err != nil {
		return AutomationFire{}, false, "", err
	}
	if frozenTools == nil {
		frozenTools = []AutomationTool{}
	}
	toolsJSON, err := json.Marshal(frozenTools)
	if err != nil {
		return AutomationFire{}, false, "", err
	}
	pushState := initialAutomationRunPushState(auto.ResultPushPolicy, auto.ResultChannelBindingID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at, watch_event_id, result_push_state)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, enqueued.RunID, auto.AutomationID, auto.Name, string(toolsJSON), at, event.EventID, pushState); err != nil {
		if isUniqueViolation(err) {
			return AutomationFire{}, false, "", nil
		}
		return AutomationFire{}, false, "", err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE automations SET last_run_id = ?, last_run_at = ?, updated_at = ? WHERE id = ?
	`, enqueued.RunID, at, at, auto.AutomationID); err != nil {
		return AutomationFire{}, false, "", err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_events SET started_run_at = COALESCE(started_run_at, ?) WHERE id = ?
	`, at, event.EventID); err != nil {
		return AutomationFire{}, false, "", err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads SET session_auto_runs = session_auto_runs + 1, updated_at = ? WHERE id = ?
	`, at, thread.ThreadID); err != nil {
		return AutomationFire{}, false, "", err
	}
	if err := recordWatchEventExpiryTx(ctx, tx, enqueued.UserMessageID, enqueued.JobID, event.CreatedAt); err != nil {
		return AutomationFire{}, false, "", err
	}
	return AutomationFire{
		AutomationID:        auto.AutomationID,
		Name:                auto.Name,
		SessionID:           sessionID,
		RunID:               enqueued.RunID,
		JobID:               enqueued.JobID,
		TraceID:             enqueued.TraceID,
		SessionUpdatedEvent: enqueued.SessionUpdatedEvent,
		QueuedEvent:         enqueued.QueuedEvent,
		RoutingEvents:       enqueued.RoutingEvents,
	}, false, "", nil
}

// ClearWatchPendingFires removes any queued coalesced pending fires (used at
// startup when TURING_PROACTIVE_AUTO_ENABLED is false).
func (r *Repository) ClearWatchPendingFires(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM watch_pending_fires`)
	return err
}

// maybeFirePendingWatchTx is the terminal-transition hook inside
// applyRunTransitionTx (spec §6.1). One primary-key probe of automation_runs
// per terminal transition; ordinary turns miss and stop immediately.
func maybeFirePendingWatchTx(ctx context.Context, tx *sql.Tx, runID string, sessionID string) (string, []Event, error) {
	var automationID string
	var watchEventID sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT automation_id, watch_event_id FROM automation_runs WHERE run_id = ?
	`, runID).Scan(&automationID, &watchEventID)
	if errors.Is(err, sql.ErrNoRows) || !watchEventID.Valid || watchEventID.String == "" {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	var watchID, threadID, pendingEventID string
	err = tx.QueryRowContext(ctx, `
		SELECT watch_id, thread_id, watch_event_id
		FROM watch_pending_fires
		WHERE session_id = ? AND automation_id = ?
	`, sessionID, automationID).Scan(&watchID, &threadID, &pendingEventID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	// Always consume/delete the pending row stamped with this session.
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM watch_pending_fires WHERE session_id = ? AND automation_id = ?
	`, sessionID, automationID); err != nil {
		return "", nil, err
	}
	// Session fence: only fire while the session is still active and still the
	// thread's current session (so deletions/detaches never fail or fire into
	// a withdrawing/detached session).
	active, err := automationSessionActiveTx(ctx, tx, sessionID)
	if err != nil || !active {
		return "", nil, err
	}
	thread, err := watchThreadByIDTx(ctx, tx, threadID)
	if err != nil || thread.SessionID != sessionID || thread.DismissedAt != "" {
		return "", nil, nil
	}
	if thread.SessionAutoRuns >= MaxWatchThreadAutoRuns {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watch_threads SET proposal_reason = ?, updated_at = ? WHERE id = ?
		`, WatchReasonThreadSessionFull, now(), threadID); err != nil {
			return "", nil, err
		}
		payload, _ := json.Marshal(map[string]any{"watchId": watchID, "threadId": threadID, "reason": WatchReasonThreadSessionFull})
		_ = recordAuditTx(ctx, tx, "", "automation", automationID, "watch.thread.session_full", threadID, string(payload))
		return "", nil, nil
	}
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil || fenced {
		return "", nil, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil || !watch.Enabled || watch.Deleting || watch.Suspended || watch.Mode != WatchModeAuto {
		return "", nil, nil
	}
	auto, err := automationByIDTx(ctx, tx, automationID)
	if err != nil || !auto.Enabled || auto.WatchID != watchID || auto.EventPredicate == nil || !MayFireUnattended(*auto.EventPredicate) {
		return "", nil, nil
	}
	event, err := watchEventByIDTx(ctx, tx, pendingEventID)
	if err != nil || !event.ExcerptHeld || event.ObserveOnly || event.DismissGeneration < thread.DismissGeneration {
		return "", nil, nil
	}
	if !watchEventStillEligible(watch, event, *auto.EventPredicate) {
		return "", nil, nil
	}
	var modelProvider, modelName string
	if err := tx.QueryRowContext(ctx, `SELECT model_provider, model_name FROM agent_runs WHERE id = ?`, runID).Scan(&modelProvider, &modelName); err != nil {
		return "", nil, err
	}
	if modelProvider != backendegress.LocalProvider {
		return "", nil, nil
	}
	var localEngineID string
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(json_extract(payload_json, '$.localEngineId'), '') FROM jobs WHERE run_id = ?`, runID).Scan(&localEngineID)
	var frozenTools []AutomationTool
	var selectedTools []string
	for _, t := range auto.AllowedTools {
		if toolpolicy.IsUnattendedReadTool(t.ServerName, t.ToolName) {
			frozenTools = append(frozenTools, t)
			selectedTools = append(selectedTools, t.ServerName+"/"+t.ToolName)
		}
	}
	if frozenTools == nil {
		frozenTools = []AutomationTool{}
	}
	if selectedTools == nil {
		selectedTools = []string{}
	}
	framedEvent, err := backendegress.FrameWatchEvent(event.Excerpt)
	if err != nil {
		return "", nil, err
	}
	nextRunID := ids.New("run")
	anchor, err := insertSessionAnchorTx(ctx, tx, sessionID, nextRunID, "user", backendegress.WatchEventContentType, event.Excerpt)
	if err != nil {
		return "", nil, err
	}
	disabledMemoryPolicy := EffectiveMemoryPolicy{}
	followUpPayload := map[string]any{
		"userText":                   auto.Prompt + "\n\n" + framedEvent,
		"requestedTools":             []string{},
		"requiredContextTokens":      0,
		"skills":                     []SkillSnapshot{},
		"externalAgent":              nil,
		"egressDecision":             nil,
		"selectedTools":              selectedTools,
		"enforceSelectedTools":       true,
		"skipAutomaticRecall":        true,
		"memoryPolicy":               disabledMemoryPolicy,
		"pinnedPersona":              nil,
		"pinnedProfile":              nil,
		"minimumTeamProtocolVersion": 1,
	}
	if trimmedEngine := strings.TrimSpace(localEngineID); trimmedEngine != "" {
		followUpPayload["localEngineId"] = trimmedEngine
	}
	jobID, queuedEvent, err := insertQueuedRunWithJobTx(ctx, tx, queuedRun{
		runID:         nextRunID,
		sessionID:     sessionID,
		anchor:        anchor,
		modelProvider: backendegress.LocalProvider,
		model:         modelName,
		unattended:    true,
		payload:       followUpPayload,
	})
	if err != nil {
		return "", nil, err
	}
	toolsJSON, err := json.Marshal(frozenTools)
	if err != nil {
		return "", nil, err
	}
	at := anchor.CreatedAt
	pushState := initialAutomationRunPushState(auto.ResultPushPolicy, auto.ResultChannelBindingID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at, watch_event_id, result_push_state)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, nextRunID, auto.AutomationID, auto.Name, string(toolsJSON), at, event.EventID, pushState); err != nil {
		if isUniqueViolation(err) {
			return "", nil, nil
		}
		return "", nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE automations SET last_run_id = ?, last_run_at = ?, updated_at = ? WHERE id = ?
	`, nextRunID, at, at, auto.AutomationID); err != nil {
		return "", nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_events SET started_run_at = COALESCE(started_run_at, ?) WHERE id = ?
	`, at, event.EventID); err != nil {
		return "", nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads
		SET session_auto_runs = session_auto_runs + 1,
			proposal_status = CASE WHEN proposal_event_id = ? AND proposal_status = 'open' THEN ? ELSE proposal_status END,
			proposal_reason = CASE WHEN proposal_event_id = ? AND proposal_status = 'open' THEN '' ELSE proposal_reason END,
			updated_at = ?
		WHERE id = ?
	`, event.EventID, WatchProposalAccepted, event.EventID, at, thread.ThreadID); err != nil {
		return "", nil, err
	}
	if err := recordWatchEventExpiryTx(ctx, tx, anchor.MessageID, jobID, event.CreatedAt); err != nil {
		return "", nil, err
	}
	return nextRunID, []Event{queuedEvent}, nil
}

// validateWatchGrantTx revalidates a watch-fired run's watch, scope, actor,
// and rule predicate on every unattended tool call (PRO-001d / TUR-026).
// Returns true if the watch grant still holds, false -> watch_grant_revoked.
func validateWatchGrantTx(ctx context.Context, q rowQuerier, automationID string, watchEventID string) (bool, error) {
	if watchEventID == "" {
		return true, nil
	}
	var watchID string
	var repoID, authorID int64
	var eventKind, labelsJSON string
	var authorIsBot int
	err := q.QueryRowContext(ctx, `
		SELECT watch_id, repo_id, event_kind, author_id, author_is_bot, labels_json
		FROM watch_events WHERE id = ?
	`, watchEventID).Scan(&watchID, &repoID, &eventKind, &authorID, &authorIsBot, &labelsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var enabled, deleting, suspended int
	var mode, actorScope, kindsJSON, actorsJSON string
	err = q.QueryRowContext(ctx, `
		SELECT enabled, deleting, suspended, mode, actor_scope, event_kinds_json, listed_actors_json
		FROM watches WHERE id = ?
	`, watchID).Scan(&enabled, &deleting, &suspended, &mode, &actorScope, &kindsJSON, &actorsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if enabled != 1 || deleting != 0 || suspended != 0 || mode != WatchModeAuto {
		return false, nil
	}
	var repoInScope bool
	if err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM watch_repositories WHERE watch_id = ? AND repo_id = ?)
	`, watchID, repoID).Scan(&repoInScope); err != nil {
		return false, err
	}
	if !repoInScope {
		return false, nil
	}
	var watchKinds []string
	var watchActors []WatchActor
	var eventLabels []string
	_ = json.Unmarshal([]byte(kindsJSON), &watchKinds)
	_ = json.Unmarshal([]byte(actorsJSON), &watchActors)
	_ = json.Unmarshal([]byte(labelsJSON), &eventLabels)

	var autoWatchID sql.NullString
	var predJSON string
	err = q.QueryRowContext(ctx, `
		SELECT watch_id, predicate_json FROM automations WHERE id = ? AND enabled = 1 AND schedule_kind = 'event'
	`, automationID).Scan(&autoWatchID, &predJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !autoWatchID.Valid || autoWatchID.String != watchID {
		return false, nil
	}
	var pred WatchEventPredicate
	if err := json.Unmarshal([]byte(predJSON), &pred); err != nil {
		return false, nil
	}
	if !MayFireUnattended(pred) {
		return false, nil
	}
	w := Watch{
		Enabled:      true,
		Mode:         mode,
		ActorScope:   actorScope,
		EventKinds:   watchKinds,
		ListedActors: watchActors,
		Repositories: []WatchRepository{{RepoID: repoID}},
	}
	ev := WatchEvent{
		RepoID:      repoID,
		EventKind:   eventKind,
		AuthorID:    authorID,
		AuthorIsBot: authorIsBot == 1,
		Labels:      eventLabels,
	}
	return watchEventStillEligible(w, ev, pred), nil
}

func watchScopeStillAdmitsEvent(w Watch, ev WatchEvent) bool {
	if !w.Enabled || w.Deleting || w.Suspended {
		return false
	}
	repoFound := false
	for _, repo := range w.Repositories {
		if repo.RepoID == ev.RepoID {
			repoFound = true
			break
		}
	}
	if !repoFound || !slices.Contains(w.EventKinds, ev.EventKind) {
		return false
	}
	if ev.AuthorIsBot {
		return actorListedByID(w.ListedActors, ev.AuthorID, true)
	}
	if w.ActorScope == WatchActorScopeListed {
		return actorListedByID(w.ListedActors, ev.AuthorID, false)
	}
	return true
}

func watchEventStillEligible(w Watch, ev WatchEvent, pred WatchEventPredicate) bool {
	return watchScopeStillAdmitsEvent(w, ev) && pred.Matches(ev.RepoID, ev.EventKind, ev.AuthorID, ev.Labels)
}

func automationToolsConfinedTx(ctx context.Context, tx *sql.Tx, tools []AutomationTool) (bool, error) {
	for _, tool := range tools {
		if tool.ServerName == "skills" && (tool.ToolName == "skills_list" || tool.ToolName == "skill_view") {
			continue
		}
		var tier string
		err := tx.QueryRowContext(ctx, `SELECT tier FROM mcp_servers WHERE name = ?`, tool.ServerName).Scan(&tier)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if MCPServerTier(tier) != MCPServerTierBundled {
			return false, nil
		}
	}
	return true, nil
}

func ensureWatchThreadSessionTx(
	ctx context.Context,
	tx *sql.Tx,
	thread *WatchThread,
	repoDisplayName string,
	eventCreatedAt string,
	at string,
) (string, error) {
	expiry := computeWatchExpiry(eventCreatedAt)
	if thread.SessionID != "" {
		active, err := automationSessionActiveTx(ctx, tx, thread.SessionID)
		if err != nil {
			return "", err
		}
		if active {
			// Lower session_withdraw_at if this event expires earlier.
			if thread.SessionWithdrawAt == "" || expiry < thread.SessionWithdrawAt {
				if _, err := tx.ExecContext(ctx, `
					UPDATE watch_threads SET session_withdraw_at = ?, updated_at = ? WHERE id = ?
				`, expiry, at, thread.ThreadID); err != nil {
					return "", err
				}
				thread.SessionWithdrawAt = expiry
			}
			return thread.SessionID, nil
		}
	}
	sessionID := ids.New("sess")
	title := fmt.Sprintf("%s#%d", repoDisplayName, thread.IssueNumber)
	if repoDisplayName == "" {
		title = fmt.Sprintf("repo:%d#%d", thread.RepoID, thread.IssueNumber)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, created_at, updated_at)
		VALUES (?, ?, 'explicit', ?, ?)
	`, sessionID, title, at, at); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_threads
		SET session_id = ?, session_auto_runs = 0, session_withdraw_at = ?, updated_at = ?
		WHERE id = ?
	`, sessionID, expiry, at, thread.ThreadID); err != nil {
		return "", err
	}
	thread.SessionID = sessionID
	thread.SessionAutoRuns = 0
	thread.SessionWithdrawAt = expiry
	return sessionID, nil
}

func computeWatchExpiry(eventCreatedAt string) string {
	parsed, err := time.Parse(time.RFC3339Nano, eventCreatedAt)
	if err != nil {
		parsed = time.Now().UTC()
	}
	return FormatTimestamp(parsed.UTC().Add(WatchExcerptRetention))
}

func recordWatchEventExpiryTx(ctx context.Context, tx *sql.Tx, messageID, jobID, eventCreatedAt string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO watch_event_expiries (message_id, job_id, expires_at)
		VALUES (?, ?, ?)
		ON CONFLICT(message_id) DO NOTHING
	`, messageID, jobID, computeWatchExpiry(eventCreatedAt))
	return err
}

// --- Retention sweeps (bounded <= 100 rows per transaction) ---

// SweepExpiredWatchReceipts deletes at most limit refusal receipts older than
// cutoff (24 hours).
func (r *Repository) SweepExpiredWatchReceipts(ctx context.Context, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `
		DELETE FROM watch_events
		WHERE id IN (
			SELECT id FROM watch_events
			WHERE outcome = 'refused' AND created_at < ?
			ORDER BY created_at ASC, id ASC
			LIMIT ?
		)
	`, FormatTimestamp(cutoff.UTC()), limit)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(n), tx.Commit()
}

// SweepDismissedWatchExcerpts clears pre-Dismiss unused excerpts (and label
// names) in batches of at most limit via idx_watch_events_dismiss_sweep,
// decrementing watches.excerpt_bytes and clearing dismiss_sweep_pending once
// none remain for that thread (F17).
func (r *Repository) SweepDismissedWatchExcerpts(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var threadID, watchID, threadKey string
	var dismissGen int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, watch_id, thread_key, dismiss_generation
		FROM watch_threads
		WHERE dismiss_sweep_pending = 1
		LIMIT 1
	`).Scan(&threadID, &watchID, &threadKey, &dismissGen)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, tx.Commit()
	}
	if err != nil {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, excerpt_bytes
		FROM watch_events
		WHERE watch_id = ? AND thread_key = ? AND dismiss_generation < ?
		  AND outcome = 'admitted' AND excerpt_held = 1 AND started_run_at IS NULL
		ORDER BY dismiss_generation ASC, id ASC
		LIMIT ?
	`, watchID, threadKey, dismissGen, limit)
	if err != nil {
		return 0, err
	}
	type victim struct {
		id    string
		bytes int
	}
	var victims []victim
	var totalFreed int64
	for rows.Next() {
		var v victim
		if err := rows.Scan(&v.id, &v.bytes); err != nil {
			return 0, errors.Join(err, rows.Close())
		}
		victims = append(victims, v)
		totalFreed += int64(v.bytes)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	for _, v := range victims {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watch_events
			SET excerpt = '', excerpt_revision = '', labels_json = '[]',
				excerpt_held = 0, excerpt_bytes = 0
			WHERE id = ?
		`, v.id); err != nil {
			return 0, err
		}
	}
	if totalFreed > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches SET excerpt_bytes = MAX(0, excerpt_bytes - ?) WHERE id = ?
		`, totalFreed, watchID); err != nil {
			return 0, err
		}
	}
	if len(victims) < limit {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watch_threads SET dismiss_sweep_pending = 0 WHERE id = ?
		`, threadID); err != nil {
			return 0, err
		}
	}
	return len(victims), tx.Commit()
}

// DueWatchThreadWithdrawals finds up to limit watch threads whose
// session_withdraw_at is due at or before at via idx_watch_threads_withdraw.
// Threads whose session is already gone or no longer active have
// session_withdraw_at cleared immediately; active session IDs are returned for
// the caller to begin durable session withdrawal before their source excerpts
// are cleared.
func (r *Repository) DueWatchThreadWithdrawals(ctx context.Context, at time.Time, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT t.id, COALESCE(t.session_id, ''), COALESCE(s.deletion_state, '')
		FROM watch_threads t
		LEFT JOIN sessions s ON s.id = t.session_id
		WHERE t.session_withdraw_at IS NOT NULL
		  AND t.session_withdraw_at <= ?
		ORDER BY t.session_withdraw_at ASC, t.id ASC
		LIMIT ?
	`, FormatTimestamp(at.UTC()), limit)
	if err != nil {
		return nil, err
	}
	var activeSessions []string
	var clearThreadIDs []string
	for rows.Next() {
		var threadID, sessionID, deletionState string
		if err := rows.Scan(&threadID, &sessionID, &deletionState); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		if sessionID != "" && deletionState == "active" {
			activeSessions = append(activeSessions, sessionID)
		} else {
			clearThreadIDs = append(clearThreadIDs, threadID)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	for _, tid := range clearThreadIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE watch_threads SET session_withdraw_at = NULL WHERE id = ?`, tid); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return activeSessions, nil
}

// ClearWatchThreadWithdrawAt clears session_withdraw_at once the sweep has
// begun withdrawing sessionID.
func (r *Repository) ClearWatchThreadWithdrawAt(ctx context.Context, sessionID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE watch_threads SET session_withdraw_at = NULL WHERE session_id = ?`, sessionID)
	return err
}

// DeletingWatchThreadSessions returns up to limit still-active thread session
// IDs belonging to watches marked deleting so the sweep withdraws every thread
// session BEFORE deleting any watch_threads row.
func (r *Repository) DeletingWatchThreadSessions(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.session_id
		FROM watch_threads t
		JOIN watches w ON w.id = t.watch_id
		JOIN sessions s ON s.id = t.session_id
		WHERE w.deleting = 1
		  AND t.session_id IS NOT NULL
		  AND s.deletion_state = 'active'
		ORDER BY t.id ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			return nil, err
		}
		out = append(out, sid)
	}
	return out, rows.Err()
}

// SweepExpiredWatchExcerpts clears admitted excerpts & labels older than
// cutoff (30 days) in batches of at most limit and expires any open proposal
// pointing to them. An event whose thread session is still active and due for
// withdrawal waits until that withdrawal has begun so no copy outlives its source.
func (r *Repository) SweepExpiredWatchExcerpts(ctx context.Context, cutoff time.Time, limit int) (int, bool, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT e.id, e.watch_id, e.excerpt_bytes
		FROM watch_events e
		LEFT JOIN watch_threads t ON t.watch_id = e.watch_id AND t.thread_key = e.thread_key
		LEFT JOIN sessions s ON s.id = t.session_id
		WHERE e.outcome = 'admitted' AND e.excerpt_held = 1 AND e.created_at < ?
		  AND NOT (t.session_id IS NOT NULL AND s.deletion_state = 'active' AND t.session_withdraw_at IS NOT NULL)
		ORDER BY e.created_at ASC, e.id ASC
		LIMIT ?
	`, FormatTimestamp(cutoff.UTC()), limit)
	if err != nil {
		return 0, false, err
	}
	type expired struct {
		id      string
		watchID string
		bytes   int
	}
	var list []expired
	for rows.Next() {
		var e expired
		if err := rows.Scan(&e.id, &e.watchID, &e.bytes); err != nil {
			return 0, false, errors.Join(err, rows.Close())
		}
		list = append(list, e)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, false, err
	}
	freedByWatch := map[string]int64{}
	proposalsChanged := false
	for _, e := range list {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watch_events
			SET excerpt = '', excerpt_revision = '', labels_json = '[]',
				excerpt_held = 0, excerpt_bytes = 0
			WHERE id = ?
		`, e.id); err != nil {
			return 0, false, err
		}
		freedByWatch[e.watchID] += int64(e.bytes)
		res, err := tx.ExecContext(ctx, `
			UPDATE watch_threads
			SET proposal_status = ?, proposal_reason = '', updated_at = ?
			WHERE proposal_event_id = ? AND proposal_status = 'open'
		`, WatchProposalExpired, now(), e.id)
		if err != nil {
			return 0, false, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			proposalsChanged = true
		}
	}
	for wid, freed := range freedByWatch {
		if freed > 0 {
			if _, err := tx.ExecContext(ctx, `
				UPDATE watches SET excerpt_bytes = MAX(0, excerpt_bytes - ?) WHERE id = ?
			`, freed, wid); err != nil {
				return 0, false, err
			}
		}
	}
	return len(list), proposalsChanged, tx.Commit()
}

// SweepExpiredWatchEventCopies cuts due watch_event messages and their jobs'
// userText to "[removed: third-party excerpt expired on YYYY-MM-DD]" and
// deletes each processed watch_event_expiries row.
func (r *Repository) SweepExpiredWatchEventCopies(ctx context.Context, at time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT e.message_id, COALESCE(m.session_id, ''), e.job_id, e.expires_at, COALESCE(s.deletion_state, 'deleted')
		FROM watch_event_expiries e
		LEFT JOIN messages m ON m.id = e.message_id
		LEFT JOIN sessions s ON s.id = m.session_id
		WHERE e.expires_at <= ?
		ORDER BY e.expires_at ASC, e.message_id ASC
		LIMIT ?
	`, FormatTimestamp(at.UTC()), limit)
	if err != nil {
		return 0, err
	}
	type dueCopy struct {
		messageID     string
		sessionID     string
		jobID         string
		expiresAt     string
		deletionState string
	}
	var list []dueCopy
	for rows.Next() {
		var d dueCopy
		if err := rows.Scan(&d.messageID, &d.sessionID, &d.jobID, &d.expiresAt, &d.deletionState); err != nil {
			return 0, errors.Join(err, rows.Close())
		}
		list = append(list, d)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	for _, d := range list {
		if d.deletionState == "active" {
			dateStr := d.expiresAt
			if len(dateStr) >= 10 {
				dateStr = dateStr[:10]
			}
			placeholder := fmt.Sprintf("[removed: third-party excerpt expired on %s]", dateStr)
			// MEM-014: invalidate and audit any derived session summary citing
			// this watch excerpt BEFORE the UPDATE (so rows are observed and
			// audited cleanly ahead of the AFTER UPDATE trigger).
			if d.sessionID != "" {
				if _, err := deleteDerivedSessionSummariesWithAuditTx(ctx, tx, d.sessionID, []string{d.messageID}, "system", "watch_excerpt_expired"); err != nil {
					return 0, err
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE messages SET content = ? WHERE id = ?`, placeholder, d.messageID); err != nil {
				return 0, err
			}
			var payloadJSON string
			if err := tx.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE id = ?`, d.jobID).Scan(&payloadJSON); err == nil {
				var payload map[string]any
				if json.Unmarshal([]byte(payloadJSON), &payload) == nil {
					payload["userText"] = placeholder
					if rewritten, mErr := json.Marshal(payload); mErr == nil {
						if _, err := tx.ExecContext(ctx, `UPDATE jobs SET payload_json = ? WHERE id = ?`, string(rewritten), d.jobID); err != nil {
							return 0, err
						}
					}
				}
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_event_expiries WHERE message_id = ?`, d.messageID); err != nil {
			return 0, err
		}
	}
	return len(list), tx.Commit()
}

// SweepDeletingWatches removes rows of watches marked deleting in bounded
// batches of at most limit and removes the watch row ONLY once every attached
// thread session has begun withdrawal (or is gone) and no watch_threads or
// watch_events rows remain.
func (r *Repository) SweepDeletingWatches(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var watchID string
	err = tx.QueryRowContext(ctx, `SELECT id FROM watches WHERE deleting = 1 LIMIT 1`).Scan(&watchID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, tx.Commit()
	}
	if err != nil {
		return 0, err
	}
	// Never remove a watch_threads row while its session is still active —
	// doing so would un-confine that session into an ordinary searchable chat!
	res, err := tx.ExecContext(ctx, `
		DELETE FROM watch_events
		WHERE id IN (
			SELECT e.id
			FROM watch_events e
			LEFT JOIN watch_threads t ON t.watch_id = e.watch_id AND t.thread_key = e.thread_key
			LEFT JOIN sessions s ON s.id = t.session_id
			WHERE e.watch_id = ?
			  AND (t.session_id IS NULL OR s.id IS NULL OR s.deletion_state <> 'active')
			LIMIT ?
		)
	`, watchID, limit)
	if err != nil {
		return 0, err
	}
	deletedEvents, _ := res.RowsAffected()
	if deletedEvents > 0 {
		return int(deletedEvents), tx.Commit()
	}
	res, err = tx.ExecContext(ctx, `
		DELETE FROM watch_threads
		WHERE id IN (
			SELECT t.id
			FROM watch_threads t
			LEFT JOIN sessions s ON s.id = t.session_id
			WHERE t.watch_id = ?
			  AND (t.session_id IS NULL OR s.id IS NULL OR s.deletion_state <> 'active')
			LIMIT ?
		)
	`, watchID, limit)
	if err != nil {
		return 0, err
	}
	deletedThreads, _ := res.RowsAffected()
	if deletedThreads > 0 {
		return int(deletedThreads), tx.Commit()
	}
	var remaining int
	if err := tx.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM watch_threads WHERE watch_id = ?) +
		       (SELECT COUNT(*) FROM watch_events WHERE watch_id = ?)
	`, watchID, watchID).Scan(&remaining); err != nil {
		return 0, err
	}
	if remaining > 0 {
		// Active thread sessions are still awaiting withdrawal begin.
		return 0, tx.Commit()
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM watches WHERE id = ?`, watchID); err != nil {
		return 0, err
	}
	return 1, tx.Commit()
}

// --- Internal helpers ---

const watchThreadSelect = `
	SELECT id, watch_id, repo_id, issue_number, thread_key, repo_display_name,
		COALESCE(session_id, ''), session_auto_runs, COALESCE(session_withdraw_at, ''),
		proposal_status, proposal_event_id, proposal_matched_automation_ids_json,
		proposal_reason, COALESCE(proposal_opened_at, ''), COALESCE(dismissed_at, ''),
		dismiss_generation, dismiss_sweep_pending, created_at, updated_at
	FROM watch_threads`

func watchThreadByIDTx(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, threadID string) (WatchThread, error) {
	rows, err := q.QueryContext(ctx, watchThreadSelect+` WHERE id = ?`, threadID)
	if err != nil {
		return WatchThread{}, err
	}
	list, err := scanWatchThreads(rows)
	_ = rows.Close()
	if err != nil {
		return WatchThread{}, err
	}
	if len(list) == 0 {
		return WatchThread{}, ErrWatchThreadNotFound
	}
	return list[0], nil
}

func watchThreadByKeyTx(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, watchID, threadKey string) (WatchThread, bool, error) {
	rows, err := q.QueryContext(ctx, watchThreadSelect+` WHERE watch_id = ? AND thread_key = ?`, watchID, threadKey)
	if err != nil {
		return WatchThread{}, false, err
	}
	list, err := scanWatchThreads(rows)
	_ = rows.Close()
	if err != nil {
		return WatchThread{}, false, err
	}
	if len(list) == 0 {
		return WatchThread{}, false, nil
	}
	return list[0], true, nil
}

func upsertWatchThreadTx(ctx context.Context, tx *sql.Tx, watchID string, repoID int64, issueNumber int, threadKey, repoDisplayName, at string) (WatchThread, error) {
	existing, found, err := watchThreadByKeyTx(ctx, tx, watchID, threadKey)
	if err != nil {
		return WatchThread{}, err
	}
	if found {
		if repoDisplayName != "" && existing.RepoDisplayName != repoDisplayName {
			if _, err := tx.ExecContext(ctx, `UPDATE watch_threads SET repo_display_name = ?, updated_at = ? WHERE id = ?`, repoDisplayName, at, existing.ThreadID); err != nil {
				return WatchThread{}, err
			}
			existing.RepoDisplayName = repoDisplayName
		}
		return existing, nil
	}
	threadID := ids.New("wthr")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO watch_threads (id, watch_id, repo_id, issue_number, thread_key, repo_display_name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, threadID, watchID, repoID, issueNumber, threadKey, repoDisplayName, at, at); err != nil {
		return WatchThread{}, err
	}
	return WatchThread{
		ThreadID:        threadID,
		WatchID:         watchID,
		RepoID:          repoID,
		IssueNumber:     issueNumber,
		ThreadKey:       threadKey,
		RepoDisplayName: repoDisplayName,
		ProposalStatus:  WatchProposalNone,
		CreatedAt:       at,
		UpdatedAt:       at,
	}, nil
}

func scanWatchThreads(rows *sql.Rows) ([]WatchThread, error) {
	var out []WatchThread
	for rows.Next() {
		var t WatchThread
		var matchedJSON string
		var sweepPending int
		if err := rows.Scan(
			&t.ThreadID, &t.WatchID, &t.RepoID, &t.IssueNumber, &t.ThreadKey, &t.RepoDisplayName,
			&t.SessionID, &t.SessionAutoRuns, &t.SessionWithdrawAt,
			&t.ProposalStatus, &t.ProposalEventID, &matchedJSON,
			&t.ProposalReason, &t.ProposalOpenedAt, &t.DismissedAt,
			&t.DismissGeneration, &sweepPending, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.DismissSweepPending = sweepPending == 1
		_ = json.Unmarshal([]byte(matchedJSON), &t.MatchedAutomations)
		out = append(out, t)
	}
	return out, rows.Err()
}

func watchEventByIDTx(ctx context.Context, q rowQuerier, eventID string) (WatchEvent, error) {
	var e WatchEvent
	var labelsJSON string
	var isBot, held, obsOnly int
	var started sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT id, watch_id, repo_id, resource_id, platform_event_id, thread_key,
			issue_number, event_kind, outcome, refusal_reason,
			author_id, author_login, author_is_bot, labels_json,
			excerpt, excerpt_revision, excerpt_held, excerpt_bytes,
			observe_only, dismiss_generation, source_created_at, source_updated_at,
			started_run_at, created_at
		FROM watch_events
		WHERE id = ?
	`, eventID).Scan(
		&e.EventID, &e.WatchID, &e.RepoID, &e.ResourceID, &e.PlatformEventID, &e.ThreadKey,
		&e.IssueNumber, &e.EventKind, &e.Outcome, &e.RefusalReason,
		&e.AuthorID, &e.AuthorLogin, &isBot, &labelsJSON,
		&e.Excerpt, &e.ExcerptRevision, &held, &e.ExcerptBytes,
		&obsOnly, &e.DismissGeneration, &e.SourceCreatedAt, &e.SourceUpdatedAt,
		&started, &e.CreatedAt,
	)
	if err != nil {
		return WatchEvent{}, err
	}
	e.AuthorIsBot = isBot == 1
	e.ExcerptHeld = held == 1
	e.ObserveOnly = obsOnly == 1
	e.StartedRunAt = started.String
	_ = json.Unmarshal([]byte(labelsJSON), &e.Labels)
	return e, nil
}

func loadEnabledWatchAutomationsTx(ctx context.Context, tx *sql.Tx, watchID string) ([]Automation, error) {
	rows, err := tx.QueryContext(ctx, automationSelect+`
		WHERE a.watch_id = ? AND a.schedule_kind = 'event' AND a.enabled = 1
		ORDER BY a.id ASC
	`, watchID)
	if err != nil {
		return nil, err
	}
	autos, err := scanAutomations(rows)
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range autos {
		tools, err := allowedToolsTx(ctx, tx, autos[i].AutomationID)
		if err != nil {
			return nil, err
		}
		autos[i].AllowedTools = tools
	}
	return autos, nil
}
