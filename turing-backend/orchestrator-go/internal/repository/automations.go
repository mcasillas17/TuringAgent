package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// The prompt is resent verbatim on every fire and travels into a local model's
// finite context, so it is bounded here rather than in whichever client
// happens to be editing it.
const (
	maxAutomationNameRunes   = 120
	maxAutomationPromptRunes = 8000
	// An allowlist long enough to be unreadable is not consent. The number is a
	// bound on a list a person is expected to check before saving, not on
	// anything the storage cares about.
	maxAutomationAllowedTools = 32

	// Owner-controlled outward result push policy (F14.2, PRS-001).
	AutomationResultPushNever        = "never"
	AutomationResultPushFailuresOnly = "failures_only"
	AutomationResultPushAlways       = "always"
)

var ErrAutomationResultPushPolicyInvalid = errors.New("automation result push policy is invalid")

var (
	ErrAutomationNotFound                   = errors.New("automation not found")
	ErrAutomationNameTaken                  = errors.New("an automation with that name already exists")
	ErrAutomationNameEmpty                  = errors.New("automation name is required")
	ErrAutomationNameTooLong                = errors.New("automation name is too long")
	ErrAutomationNoPrompt                   = errors.New("automation prompt is required")
	ErrAutomationPromptLong                 = errors.New("automation prompt is too long")
	ErrAutomationToolInvalid                = errors.New("an allowed tool needs both a server and a tool name")
	ErrAutomationTooManyTools               = errors.New("too many allowed tools")
	ErrAutomationIntegrationToolUnsupported = errors.New("integration tools are not available to automations")
	ErrAutomationWebhookToolUnsupported     = errors.New("webhook tools are not available to automations")
	// ErrAutomationMemoryToolUnsupported refuses an allowlist entry for a
	// non-read-only memory tool (such as memory.remember). Read-only memory
	// tools (memory.search and memory.read) may be explicitly allowlisted.
	ErrAutomationMemoryToolUnsupported = errors.New("only read-only memory tools (memory.search, memory.read) are available to automations")
	// ErrAutomationTeamToolUnsupported refuses an allowlist entry for a team
	// tool. Delegation is offered only to attended runs: nobody is present on
	// an unattended one to see what a specialist was asked to do.
	ErrAutomationTeamToolUnsupported = errors.New("team tools are not available to automations")
	// ErrAutomationSkillProposalToolUnsupported refuses an allowlist entry for
	// SKL-003/SKL-004 skill proposal tools on unattended automations.
	ErrAutomationSkillProposalToolUnsupported = errors.New("skill proposal tools are not available to automations")
	// ErrAutomationWebToolUnsupported refuses an allowlist entry for a web
	// tool. Web search and fetch require per-run interactive remote-egress
	// consent, which an unattended automation cannot grant.
	ErrAutomationWebToolUnsupported = errors.New("web tools are not available to automations")
	// ErrAutomationXToolUnsupported refuses an allowlist entry for a custom
	// executable tool. Sandboxed executable tools require interactive TUR-021
	// argument- and hash-bound approval on every invocation.
	ErrAutomationXToolUnsupported = errors.New("custom executable tools are not available to automations")
	// ErrAutomationA2AToolUnsupported refuses an allowlist entry for an
	// outbound A2A peer tool, which sends data off-machine under per-run
	// interactive egress consent.
	ErrAutomationA2AToolUnsupported = errors.New("A2A peer tools are not available to automations")
	// ErrAutomationGrantRevoked is an unattended run's consent withdrawn after
	// it fired: its automation was deleted or disabled, or the pair it is
	// about to use has left the automation's current allowlist.
	ErrAutomationGrantRevoked = errors.New("automation grant revoked")
	// ErrAutomationToolNotAllowlisted is a pair the run's frozen grant never
	// held. Adding it to the automation afterwards does not add it here.
	ErrAutomationToolNotAllowlisted = errors.New("tool is not on the automation's allowlist")
	// ErrUnattendedRepeatBlocked is an unattended run asking to pre-approve a
	// call it already made: it has spent an approval on the same server, tool
	// and arguments. Every approval-required tool counts, a third-party read
	// included, because nothing marks one read-only; a tool the owner marks
	// safe needs no approval and is never refused this way.
	ErrUnattendedRepeatBlocked = errors.New("unattended repeat of a call the run already spent an approval on")
	// ErrRunNotUnattended is a run no automation started, so it has no grant
	// an unattended approval could rest on.
	ErrRunNotUnattended = errors.New("run was not started by an automation")
)

// AutomationTool names a tool by the same (server, tool) pair the
// orchestrator's policy lookup uses, so an allowlist entry cannot match a
// same-named tool served by something else.
type AutomationTool struct {
	ServerName string `json:"serverName"`
	ToolName   string `json:"toolName"`
}

type Automation struct {
	AutomationID string
	Name         string
	Prompt       string
	Schedule     Schedule
	Enabled      bool
	AllowedTools []AutomationTool
	// Empty when disabled.
	NextDueAt string
	LastRunAt string
	LastRunID string
	// Empty until the automation has fired once.
	SessionID string
	// The outcome of LastRunID, joined from agent_runs so "what happened while
	// I was asleep" is answerable without opening the conversation.
	LastRunStatus string
	// Kept for protobuf compatibility. Raw run diagnostics are never projected.
	LastRunError              string
	LastOccurrenceFailureCode string
	LastOccurrenceFailedAt    string
	WatchID                   string
	EventPredicate            *WatchEventPredicate
	ResultPushPolicy          string
	ResultChannelBindingID    string
	CreatedAt                 string
	UpdatedAt                 string
}

type AutomationInput struct {
	Name                   string
	Prompt                 string
	Schedule               Schedule
	Enabled                bool
	AllowedTools           []AutomationTool
	WatchID                string
	EventPredicate         *WatchEventPredicate
	ResultPushPolicy       string
	ResultChannelBindingID string
}

// AutomationRunGrant is what an unattended run was permitted to do, as frozen
// at the moment it fired.
//
// The frozen set only ever narrows: adding a tool to the automation later
// adds nothing to a run already underway, while deleting or disabling the
// automation, or removing a pair from its allowlist, withdraws that consent at
// the run's next tool call (UnattendedGrantState).
type AutomationRunGrant struct {
	AutomationID   string
	AutomationName string
	AllowedTools   []AutomationTool
}

// Allows is the frozen half of an unattended run's grant check: whether the
// run was ever granted the pair. UnattendedGrantState.Revoked is the current
// half. There is no wildcard branch, and adding one would have to be written
// here on purpose.
func (g AutomationRunGrant) Allows(serverName string, toolName string) bool {
	for _, tool := range g.AllowedTools {
		if tool.ServerName == serverName && tool.ToolName == toolName {
			return true
		}
	}
	return false
}

// AutomationRunDefaults is the routing an automation's run inherits. The
// scheduler has no user in front of it to pick a provider, so the process
// defaults stand in.
type AutomationRunDefaults struct {
	AgentID             string
	ModelProvider       string
	Model               string
	ValidateRouting     func(context.Context, RoutingRequirements) error
	ResolveCapabilities func(RoutingRequirements) *ProviderCapabilityRecord
	ResolveLocalModel   func(localEngineID string, configuredModel string) string
}

// AutomationFire describes what one claim did. A claim either queues a run or
// deliberately declines to, and the caller has to tell those apart without
// mistaking "declined" for "nothing was due" — the latter is how it knows to
// stop looping.
type AutomationFire struct {
	AutomationID        string
	Name                string
	SessionID           string
	RunID               string
	JobID               string
	TraceID             string
	SessionUpdatedEvent Event
	QueuedEvent         Event
	RoutingEvents       []Event

	// Set when the occurrence was passed over rather than run. The schedule
	// still moved on, so the automation is not stuck; SkippedReason says why.
	Skipped       bool
	SkippedReason string
	Failed        bool
	FailureCode   string
}

// Reasons an occurrence is passed over.
const (
	// The previous run has not finished. Firing anyway would queue work faster
	// than it drains, and a queued automation job sits ahead of whatever the
	// user types next — so a slow automation would quietly stop the user's own
	// conversations from running at all.
	SkippedPreviousRunUnfinished = "previous_run_unfinished"
	// The stored schedule could not be read. Nothing can compute a next due
	// time from it, so the automation is disabled rather than left to be
	// re-selected by every future tick, which would block every automation
	// behind it forever.
	SkippedScheduleUnreadable                               = "schedule_unreadable"
	SkippedRoutingUnavailable                               = "routing_unavailable"
	AutomationFailureRemoteEgressRequiresInteractiveConsent = "remote_egress_requires_interactive_consent"
	AutomationFailureRemoteEgressConfigurationInvalid       = "remote_egress_configuration_invalid"
)

func validateAutomation(input AutomationInput) (AutomationInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Prompt = strings.TrimSpace(input.Prompt)
	switch {
	case input.Name == "":
		return AutomationInput{}, ErrAutomationNameEmpty
	case len([]rune(input.Name)) > maxAutomationNameRunes:
		return AutomationInput{}, ErrAutomationNameTooLong
	case input.Prompt == "":
		return AutomationInput{}, ErrAutomationNoPrompt
	case len([]rune(input.Prompt)) > maxAutomationPromptRunes:
		return AutomationInput{}, ErrAutomationPromptLong
	}
	if err := input.Schedule.Validate(); err != nil {
		return AutomationInput{}, err
	}
	if input.Schedule.Kind == ScheduleEvent {
		input.WatchID = strings.TrimSpace(input.WatchID)
		if input.WatchID == "" || input.EventPredicate == nil {
			return AutomationInput{}, ErrWatchPredicateInvalid
		}
		if err := input.EventPredicate.Validate(); err != nil {
			return AutomationInput{}, err
		}
		norm := input.EventPredicate.Normalize()
		input.EventPredicate = &norm
	} else {
		input.WatchID = ""
		input.EventPredicate = nil
	}
	tools, err := normalizeAllowedTools(input.AllowedTools)
	if err != nil {
		return AutomationInput{}, err
	}
	input.AllowedTools = tools
	policy := strings.TrimSpace(strings.ToLower(input.ResultPushPolicy))
	if policy == "" {
		policy = AutomationResultPushFailuresOnly
	}
	switch policy {
	case AutomationResultPushNever, AutomationResultPushFailuresOnly, AutomationResultPushAlways:
		input.ResultPushPolicy = policy
	default:
		return AutomationInput{}, ErrAutomationResultPushPolicyInvalid
	}
	input.ResultChannelBindingID = strings.TrimSpace(input.ResultChannelBindingID)
	return input, nil
}

const (
	AutomationRunPushStateLegacy     = ""
	AutomationRunPushStatePending    = "pending"
	AutomationRunPushStateEnqueued   = "enqueued"
	AutomationRunPushStateSuppressed = "suppressed"
	AutomationRunPushStateIneligible = "ineligible"
)

func initialAutomationRunPushState(policy, bindingID string) string {
	if strings.TrimSpace(bindingID) == "" || normalizeAutomationResultPushPolicy(policy) == AutomationResultPushNever {
		return AutomationRunPushStateIneligible
	}
	return AutomationRunPushStatePending
}

func normalizeAutomationResultPushPolicy(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case AutomationResultPushNever:
		return AutomationResultPushNever
	case AutomationResultPushAlways:
		return AutomationResultPushAlways
	default:
		return AutomationResultPushFailuresOnly
	}
}

func validateActiveChannelBindingTx(ctx context.Context, tx *sql.Tx, bindingID string) error {
	if bindingID == "" {
		return nil
	}
	var status string
	err := tx.QueryRowContext(ctx, `SELECT status FROM channel_bindings WHERE id = ?`, bindingID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrChannelBindingNotFound
	}
	if err != nil {
		return err
	}
	if status != ChannelBindingStatusActive {
		return ErrChannelBindingRevoked
	}
	return nil
}

// normalizeAllowedTools trims, de-duplicates and orders the allowlist so the
// sentence the UI shows before saving and the set the scheduler freezes are
// the same set, in the same order, every time.
func normalizeAllowedTools(tools []AutomationTool) ([]AutomationTool, error) {
	seen := make(map[AutomationTool]struct{}, len(tools))
	normalized := make([]AutomationTool, 0, len(tools))
	for _, tool := range tools {
		tool.ServerName = strings.TrimSpace(tool.ServerName)
		tool.ToolName = strings.TrimSpace(tool.ToolName)
		if tool.ServerName == "" || tool.ToolName == "" {
			return nil, ErrAutomationToolInvalid
		}
		if tool.ServerName == "integrations" {
			return nil, ErrAutomationIntegrationToolUnsupported
		}
		if tool.ServerName == "webhooks" {
			return nil, ErrAutomationWebhookToolUnsupported
		}
		if tool.ServerName == "memory" && !IsAutomationAllowedMemoryTool(tool.ToolName) {
			return nil, ErrAutomationMemoryToolUnsupported
		}
		if tool.ServerName == "team" {
			return nil, ErrAutomationTeamToolUnsupported
		}
		if tool.ServerName == "skills" && strings.HasPrefix(strings.ToLower(tool.ToolName), "skills.") {
			return nil, ErrAutomationSkillProposalToolUnsupported
		}
		if tool.ServerName == "web" {
			return nil, ErrAutomationWebToolUnsupported
		}
		if tool.ServerName == XToolServerName {
			return nil, ErrAutomationXToolUnsupported
		}
		if tool.ServerName == A2AServerName {
			return nil, ErrAutomationA2AToolUnsupported
		}
		if _, duplicate := seen[tool]; duplicate {
			continue
		}
		seen[tool] = struct{}{}
		normalized = append(normalized, tool)
	}
	if len(normalized) > maxAutomationAllowedTools {
		return nil, ErrAutomationTooManyTools
	}
	sort.Slice(normalized, func(i int, j int) bool {
		if normalized[i].ServerName == normalized[j].ServerName {
			return normalized[i].ToolName < normalized[j].ToolName
		}
		return normalized[i].ServerName < normalized[j].ServerName
	})
	return normalized, nil
}

func (r *Repository) CreateAutomation(ctx context.Context, input AutomationInput) (Automation, error) {
	input, err := validateAutomation(input)
	if err != nil {
		return Automation{}, err
	}
	createdAt := now()
	automationID := ids.New("auto")
	nextDue := ""
	if input.Enabled && input.Schedule.Kind != ScheduleEvent {
		due, err := input.Schedule.FirstDueAfter(time.Now())
		if err != nil {
			return Automation{}, err
		}
		nextDue = FormatTimestamp(due)
	}
	predicateJSON := ""
	if input.EventPredicate != nil {
		raw, err := json.Marshal(input.EventPredicate)
		if err != nil {
			return Automation{}, err
		}
		predicateJSON = string(raw)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Automation{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if input.Schedule.Kind == ScheduleEvent {
		var watchExists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watches WHERE id = ? AND deleting = 0)`, input.WatchID).Scan(&watchExists); err != nil {
			return Automation{}, err
		}
		if !watchExists {
			return Automation{}, ErrWatchNotFound
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM automations WHERE watch_id = ? AND schedule_kind = 'event'`, input.WatchID).Scan(&count); err != nil {
			return Automation{}, err
		}
		if count >= MaxWatchEventAutomations {
			return Automation{}, ErrWatchEventAutomationLimit
		}
	}
	if err := validateActiveChannelBindingTx(ctx, tx, input.ResultChannelBindingID); err != nil {
		return Automation{}, err
	}
	intervalSeconds, dailyMinute := scheduleColumns(input.Schedule)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO automations (id, name, prompt, schedule_kind, interval_seconds, daily_minute_utc, enabled, next_due_at, watch_id, predicate_json, result_push_policy, result_channel_binding_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, automationID, input.Name, input.Prompt, string(input.Schedule.Kind), intervalSeconds, dailyMinute,
		boolToInt(input.Enabled), nullableText(nextDue), nullableText(input.WatchID), predicateJSON,
		input.ResultPushPolicy, nullableText(input.ResultChannelBindingID), createdAt, createdAt); err != nil {
		if isUniqueViolation(err) {
			return Automation{}, ErrAutomationNameTaken
		}
		return Automation{}, err
	}
	if err := replaceAllowedToolsTx(ctx, tx, automationID, input.AllowedTools); err != nil {
		return Automation{}, err
	}
	automation, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

func (r *Repository) UpdateAutomation(ctx context.Context, automationID string, input AutomationInput) (Automation, error) {
	input, err := validateAutomation(input)
	if err != nil {
		return Automation{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Automation{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	// The next due time is only recomputed when the schedule itself changed.
	// Renaming an automation or narrowing its allowlist should not silently
	// push its next run forward — that would be an edit quietly cancelling a
	// run the user was expecting.
	nextDue := existing.NextDueAt
	if input.Schedule.Kind == ScheduleEvent {
		nextDue = ""
		var watchExists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watches WHERE id = ? AND deleting = 0)`, input.WatchID).Scan(&watchExists); err != nil {
			return Automation{}, err
		}
		if !watchExists {
			return Automation{}, ErrWatchNotFound
		}
		if existing.WatchID != input.WatchID {
			var count int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM automations WHERE watch_id = ? AND schedule_kind = 'event'`, input.WatchID).Scan(&count); err != nil {
				return Automation{}, err
			}
			if count >= MaxWatchEventAutomations {
				return Automation{}, ErrWatchEventAutomationLimit
			}
		}
	} else if existing.Enabled && (existing.Schedule != input.Schedule || nextDue == "") {
		due, err := input.Schedule.FirstDueAfter(time.Now())
		if err != nil {
			return Automation{}, err
		}
		nextDue = FormatTimestamp(due)
	}
	predicateJSON := ""
	if input.EventPredicate != nil {
		raw, err := json.Marshal(input.EventPredicate)
		if err != nil {
			return Automation{}, err
		}
		predicateJSON = string(raw)
	}
	if err := validateActiveChannelBindingTx(ctx, tx, input.ResultChannelBindingID); err != nil {
		return Automation{}, err
	}
	intervalSeconds, dailyMinute := scheduleColumns(input.Schedule)
	result, err := tx.ExecContext(ctx, `
		UPDATE automations
		SET name = ?, prompt = ?, schedule_kind = ?, interval_seconds = ?, daily_minute_utc = ?, next_due_at = ?, watch_id = ?, predicate_json = ?, result_push_policy = ?, result_channel_binding_id = ?, updated_at = ?
		WHERE id = ?
	`, input.Name, input.Prompt, string(input.Schedule.Kind), intervalSeconds, dailyMinute, nullableText(nextDue), nullableText(input.WatchID), predicateJSON, input.ResultPushPolicy, nullableText(input.ResultChannelBindingID), now(), automationID)
	if err != nil {
		if isUniqueViolation(err) {
			return Automation{}, ErrAutomationNameTaken
		}
		return Automation{}, err
	}
	if err := expectOneRowErr(result, ErrAutomationNotFound); err != nil {
		return Automation{}, err
	}
	if err := replaceAllowedToolsTx(ctx, tx, automationID, input.AllowedTools); err != nil {
		return Automation{}, err
	}
	automation, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

// SetAutomationEnabled is the only place next_due_at is armed or cleared
// wholesale. Disabling clears it rather than remembering it: a disabled
// automation has no next run, and re-enabling one after a month should not
// fire it immediately for every occurrence it slept through.
func (r *Repository) SetAutomationEnabled(ctx context.Context, automationID string, enabled bool) (Automation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Automation{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	nextDue := ""
	if enabled && existing.Schedule.Kind != ScheduleEvent {
		if existing.Enabled && existing.NextDueAt != "" {
			nextDue = existing.NextDueAt
		} else {
			due, err := existing.Schedule.FirstDueAfter(time.Now())
			if err != nil {
				return Automation{}, err
			}
			nextDue = FormatTimestamp(due)
		}
	}
	result, err := tx.ExecContext(ctx,
		`UPDATE automations SET enabled = ?, next_due_at = ?, updated_at = ? WHERE id = ?`,
		boolToInt(enabled), nullableText(nextDue), now(), automationID)
	if err != nil {
		return Automation{}, err
	}
	if err := expectOneRowErr(result, ErrAutomationNotFound); err != nil {
		return Automation{}, err
	}
	automation, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

// DeleteAutomation stops future fires and withdraws the consent of any run
// still underway. It deliberately keeps that run, its automation_runs record
// and the conversation the automation produced: the record of what it did
// while nobody was watching outlives the schedule that caused it. What the run
// loses is its authority: its next tool call finds the automation gone and
// fails with automation_grant_revoked (UnattendedGrantState).
//
// This reverses the choice recorded in migration 0009's comment on
// automation_runs ("does not retract consent already given to a run
// underway"). The migration stays as applied; this comment is current.
func (r *Repository) DeleteAutomation(ctx context.Context, automationID string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM automations WHERE id = ?`, automationID)
	if err != nil {
		return err
	}
	return expectOneRowErr(result, ErrAutomationNotFound)
}

func (r *Repository) GetAutomation(ctx context.Context, automationID string) (Automation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Automation{}, err
	}
	defer func() { _ = tx.Rollback() }()
	automation, err := automationByIDTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	return automation, tx.Commit()
}

// ListAutomations orders by name so the list reads the same way every visit.
func (r *Repository) ListAutomations(ctx context.Context) ([]Automation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, automationSelect+` ORDER BY a.name COLLATE NOCASE, a.id`)
	if err != nil {
		return nil, err
	}
	automations, err := scanAutomations(rows)
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	for index := range automations {
		tools, err := allowedToolsTx(ctx, tx, automations[index].AutomationID)
		if err != nil {
			return nil, err
		}
		automations[index].AllowedTools = tools
	}
	return automations, tx.Commit()
}

// GetAutomationByRunID looks up the owning automation's current result-push
// policy and explicit channel binding for an automation run (F14.2).
// Returns (zero, false, nil) when runID is not an automation run or its
// automation was deleted.
func (r *Repository) GetAutomationByRunID(ctx context.Context, runID string) (Automation, bool, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Automation{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	var automationID string
	if err := tx.QueryRowContext(ctx, `SELECT automation_id FROM automation_runs WHERE run_id = ?`, runID).Scan(&automationID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Automation{}, false, tx.Commit()
		}
		return Automation{}, false, err
	}
	automation, err := automationByIDTx(ctx, tx, automationID)
	if errors.Is(err, ErrAutomationNotFound) {
		return Automation{}, false, tx.Commit()
	}
	if err != nil {
		return Automation{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Automation{}, false, err
	}
	return automation, true, nil
}

// IsUnattendedWorkFenced reports whether the owner's quiet switch or quiet
// drain currently fences unattended work and outward unattended delivery.
func (r *Repository) IsUnattendedWorkFenced(ctx context.Context) (bool, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return true, err
	}
	defer func() { _ = tx.Rollback() }()
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return true, err
	}
	return fenced, tx.Commit()
}

// ClaimDueAutomation fires at most one due automation, and does the claiming
// and the queueing in a single transaction.
//
// That single transaction is the anti-duplication argument:
//   - Two ticks racing cannot both fire one automation. The first commits an
//     advanced next_due_at, and the second's select — inside its own
//     transaction, after the first's — no longer sees the row as due.
//   - A crash cannot fire one twice, because the run and the advanced
//     next_due_at commit together or not at all. There is no window where the
//     schedule says "already fired" but no run exists, or the reverse.
//
// The compare-and-set on next_due_at in the claiming UPDATE is a second guard
// rather than the load-bearing one: SQLite serialises writers here, so the
// select already cannot observe a stale value. It is written anyway because
// the correctness of the claim should not depend on a pool setting made
// elsewhere for another reason — the same argument the enqueue path makes for
// its untitled-session check.
//
// It returns found=false when nothing is due, which is also how the caller
// knows to stop looping. It also claims nothing while the owner's quiet
// switch is on or its drain is pending (TUR-028a), so next_due_at stays where
// it was and a due automation fires once, at a tick after quiet ends. The
// fence is read inside this transaction, so a claim racing the switch either
// fires nothing or queues a run the drain then cancels.
// SkipOverdueAutomationsForLockWindow advances next_due_at past at for every
// enabled scheduled automation that came due while the database was LOCKED or
// MIGRATING, and records one content-free `automation.blocked.database_locked`
// audit entry per skipped automation so unlocking NEVER silently replays
// occurrences that missed their window (TUR-022 G6).
func (r *Repository) SkipOverdueAutomationsForLockWindow(ctx context.Context, at time.Time) (int, error) {
	curDB := r.CurrentDB()
	if curDB == nil {
		return 0, nil
	}
	nowUTC := at.UTC()
	nowStr := FormatTimestamp(nowUTC)
	tx, err := curDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, name, schedule_kind, interval_seconds, daily_minute_utc, next_due_at
		FROM automations
		WHERE enabled = 1
		  AND schedule_kind <> 'event'
		  AND next_due_at IS NOT NULL
		  AND next_due_at <= ?
		ORDER BY next_due_at ASC, id ASC
	`, nowStr)
	if err != nil {
		return 0, err
	}
	type overdueRow struct {
		id, name, scheduleKind, dueAt string
		intervalSeconds, dailyMinute  sql.NullInt64
	}
	var overdue []overdueRow
	for rows.Next() {
		var item overdueRow
		if err := rows.Scan(&item.id, &item.name, &item.scheduleKind, &item.intervalSeconds, &item.dailyMinute, &item.dueAt); err != nil {
			_ = rows.Close()
			return 0, err
		}
		overdue = append(overdue, item)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(overdue) == 0 {
		return 0, nil
	}

	skipped := 0
	for _, item := range overdue {
		schedule, sErr := scheduleFromColumns(item.scheduleKind, item.intervalSeconds, item.dailyMinute)
		firedDue, pErr := time.Parse(time.RFC3339Nano, item.dueAt)
		if sErr != nil || pErr != nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE automations SET enabled = 0, next_due_at = NULL, updated_at = ? WHERE id = ?
			`, nowStr, item.id); err != nil {
				return 0, err
			}
			continue
		}
		nextDue, err := schedule.NextDueAfterFiring(firedDue, nowUTC)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE automations
			SET next_due_at = ?, updated_at = ?
			WHERE id = ?
		`, FormatTimestamp(nextDue), nowStr, item.id); err != nil {
			return 0, err
		}
		payload, _ := json.Marshal(map[string]any{
			"status": "blocked",
			"reason": "automation_blocked_database_locked",
		})
		if err := recordAuditTx(ctx, tx, "", "system", "scheduler", "automation.blocked.database_locked", item.id, string(payload)); err != nil {
			return 0, err
		}
		skipped++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return skipped, nil
}

// ClaimDueAutomation finds the earliest enabled automation whose next_due_at
// is at or before at and claims it.
func (r *Repository) ClaimDueAutomation(ctx context.Context, at time.Time, defaults AutomationRunDefaults) (AutomationFire, bool, error) {
	at = at.UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AutomationFire{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return AutomationFire{}, false, err
	}
	if fenced {
		return AutomationFire{}, false, nil
	}

	var automationID, name, prompt, scheduleKind, dueAt string
	var resultPushPolicy, resultChannelBindingID string
	var intervalSeconds, dailyMinute sql.NullInt64
	var sessionID, lastRunStatus sql.NullString
	// next_due_at is compared and ordered as plain text rather than through
	// sqliteTimestampNanos: every value in this column is written by
	// FormatTimestamp, whose layout is fixed-width and zero-padded, so lexical
	// order IS chronological order — and only a bare column can use the
	// automations_due index.
	dueQuery := automationDueSelect + `
		WHERE a.enabled = 1
			AND a.schedule_kind <> 'event'
			AND a.next_due_at IS NOT NULL
			AND a.next_due_at <= ?
		ORDER BY a.next_due_at, a.id
		LIMIT 1`
	err = tx.QueryRowContext(ctx, dueQuery, FormatTimestamp(at)).Scan(
		&automationID, &name, &prompt, &scheduleKind, &intervalSeconds, &dailyMinute, &dueAt, &sessionID, &lastRunStatus,
		&resultPushPolicy, &resultChannelBindingID)
	if errors.Is(err, sql.ErrNoRows) {
		return AutomationFire{}, false, nil
	}
	if err != nil {
		return AutomationFire{}, false, err
	}
	firedAt := FormatTimestamp(at)
	schedule, scheduleErr := scheduleFromColumns(scheduleKind, intervalSeconds, dailyMinute)
	firedDue, parseErr := time.Parse(time.RFC3339Nano, dueAt)
	if scheduleErr != nil || parseErr != nil {
		// Disabled rather than skipped: there is no next due time to advance
		// to, so leaving it enabled would re-select this same row on every
		// tick and starve every automation behind it. Disabling shows up on
		// the card, which is where a person can act on it.
		if _, err := tx.ExecContext(ctx,
			`UPDATE automations SET enabled = 0, next_due_at = NULL, updated_at = ? WHERE id = ?`,
			firedAt, automationID); err != nil {
			return AutomationFire{}, false, err
		}
		if err := tx.Commit(); err != nil {
			return AutomationFire{}, false, err
		}
		return AutomationFire{
			AutomationID: automationID, Name: name,
			Skipped: true, SkippedReason: SkippedScheduleUnreadable,
		}, true, nil
	}
	nextDue, err := schedule.NextDueAfterFiring(firedDue, at)
	if err != nil {
		return AutomationFire{}, false, err
	}

	// An automation whose previous run has not finished passes this occurrence
	// by. The schedule still advances, so it is neither stuck nor primed to
	// fire the instant the run ends: it simply runs no more often than it can
	// finish.
	if lastRunStatus.Valid && !isTerminalRunStatus(lastRunStatus.String) {
		result, err := tx.ExecContext(ctx, `
			UPDATE automations
			SET next_due_at = ?, updated_at = ?
			WHERE id = ? AND enabled = 1 AND next_due_at = ?
		`, FormatTimestamp(nextDue), firedAt, automationID, dueAt)
		if err != nil {
			return AutomationFire{}, false, err
		}
		skipped, err := result.RowsAffected()
		if err != nil {
			return AutomationFire{}, false, err
		}
		if skipped != 1 {
			return AutomationFire{}, false, nil
		}
		if err := tx.Commit(); err != nil {
			return AutomationFire{}, false, err
		}
		return AutomationFire{
			AutomationID: automationID, Name: name,
			Skipped: true, SkippedReason: SkippedPreviousRunUnfinished,
		}, true, nil
	}
	requirements := RoutingRequirements{
		AgentID: defaults.AgentID, ModelProvider: defaults.ModelProvider, Model: defaults.Model,
	}
	if sessionID.Valid {
		active, activeErr := automationSessionActiveTx(ctx, tx, sessionID.String)
		if activeErr != nil {
			return AutomationFire{}, false, activeErr
		}
		if active {
			resolved, resolveErr := resolveEnqueueRouteTx(ctx, tx, EnqueueUserMessageInput{
				SessionID: sessionID.String, AgentID: defaults.AgentID,
				ModelProvider: defaults.ModelProvider, Model: defaults.Model,
			})
			if resolveErr != nil {
				if errors.Is(resolveErr, ErrExternalAgentBaseURLInsecure) ||
					errors.Is(resolveErr, ErrExternalAgentBaseURLInvalid) ||
					errors.Is(resolveErr, ErrAgentHarnessDisabled) {
					result, updateErr := tx.ExecContext(ctx, `
						UPDATE automations
						SET next_due_at = ?, updated_at = ?
						WHERE id = ? AND enabled = 1 AND next_due_at = ?
					`, FormatTimestamp(nextDue), firedAt, automationID, dueAt)
					if updateErr != nil {
						return AutomationFire{}, false, updateErr
					}
					advanced, rowsErr := result.RowsAffected()
					if rowsErr != nil {
						return AutomationFire{}, false, rowsErr
					}
					if advanced != 1 {
						return AutomationFire{}, false, nil
					}
					payload, marshalErr := json.Marshal(map[string]any{
						"code":       AutomationFailureRemoteEgressConfigurationInvalid,
						"firedDueAt": dueAt,
						"nextDueAt":  FormatTimestamp(nextDue),
					})
					if marshalErr != nil {
						return AutomationFire{}, false, marshalErr
					}
					if auditErr := recordAuditTx(
						ctx, tx, "", "automation", automationID,
						"automation.remote_egress_blocked", automationID, string(payload),
					); auditErr != nil {
						return AutomationFire{}, false, auditErr
					}
					if commitErr := tx.Commit(); commitErr != nil {
						return AutomationFire{}, false, commitErr
					}
					return AutomationFire{
						AutomationID: automationID, Name: name, Failed: true,
						FailureCode: AutomationFailureRemoteEgressConfigurationInvalid,
					}, true, nil
				}
				return AutomationFire{}, false, resolveErr
			}
			requirements = resolved.requirements
		}
	}
	if requirements.ModelProvider == "openai_compatible" || requirements.AgentHarness {
		result, updateErr := tx.ExecContext(ctx, `
			UPDATE automations
			SET next_due_at = ?, updated_at = ?
			WHERE id = ? AND enabled = 1 AND next_due_at = ?
		`, FormatTimestamp(nextDue), firedAt, automationID, dueAt)
		if updateErr != nil {
			return AutomationFire{}, false, updateErr
		}
		advanced, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return AutomationFire{}, false, rowsErr
		}
		if advanced != 1 {
			return AutomationFire{}, false, nil
		}
		payload, marshalErr := json.Marshal(map[string]any{
			"code":       AutomationFailureRemoteEgressRequiresInteractiveConsent,
			"provider":   requirements.ModelProvider,
			"firedDueAt": dueAt,
			"nextDueAt":  FormatTimestamp(nextDue),
		})
		if marshalErr != nil {
			return AutomationFire{}, false, marshalErr
		}
		if auditErr := recordAuditTx(
			ctx,
			tx,
			"",
			"automation",
			automationID,
			"automation.remote_egress_blocked",
			automationID,
			string(payload),
		); auditErr != nil {
			return AutomationFire{}, false, auditErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return AutomationFire{}, false, commitErr
		}
		return AutomationFire{
			AutomationID: automationID,
			Name:         name,
			Failed:       true,
			FailureCode:  AutomationFailureRemoteEgressRequiresInteractiveConsent,
		}, true, nil
	}
	if defaults.ValidateRouting != nil {
		routingErr := defaults.ValidateRouting(ctx, requirements)
		if routingErr != nil {
			result, err := tx.ExecContext(ctx, `
				UPDATE automations
				SET next_due_at = ?, updated_at = ?
				WHERE id = ? AND enabled = 1 AND next_due_at = ?
			`, FormatTimestamp(nextDue), firedAt, automationID, dueAt)
			if err != nil {
				return AutomationFire{}, false, err
			}
			skipped, err := result.RowsAffected()
			if err != nil {
				return AutomationFire{}, false, err
			}
			if skipped != 1 {
				return AutomationFire{}, false, nil
			}
			payload, err := json.Marshal(map[string]any{
				"error":      routingErr.Error(),
				"firedDueAt": dueAt,
				"nextDueAt":  FormatTimestamp(nextDue),
				"reason":     SkippedRoutingUnavailable,
			})
			if err != nil {
				return AutomationFire{}, false, err
			}
			if err := recordAuditTx(
				ctx,
				tx,
				"",
				"automation",
				automationID,
				"automation.routing_unavailable",
				automationID,
				string(payload),
			); err != nil {
				return AutomationFire{}, false, err
			}
			if err := tx.Commit(); err != nil {
				return AutomationFire{}, false, err
			}
			return AutomationFire{
				AutomationID: automationID, Name: name,
				Skipped: true, SkippedReason: SkippedRoutingUnavailable,
			}, true, nil
		}
	}
	// The compare-and-set described above: next_due_at must still be the value
	// this transaction read.
	result, err := tx.ExecContext(ctx, `
		UPDATE automations
		SET next_due_at = ?, last_run_at = ?, updated_at = ?
		WHERE id = ? AND enabled = 1 AND next_due_at = ?
	`, FormatTimestamp(nextDue), firedAt, firedAt, automationID, dueAt)
	if err != nil {
		return AutomationFire{}, false, err
	}
	claimed, err := result.RowsAffected()
	if err != nil {
		return AutomationFire{}, false, err
	}
	if claimed != 1 {
		return AutomationFire{}, false, nil
	}

	runSessionID, err := automationSessionTx(ctx, tx, automationID, name, sessionID)
	if err != nil {
		return AutomationFire{}, false, err
	}
	enqueued, err := r.enqueueUserMessageTx(ctx, tx, EnqueueUserMessageInput{
		SessionID:           runSessionID,
		Content:             prompt,
		AgentID:             defaults.AgentID,
		ModelProvider:       defaults.ModelProvider,
		Model:               defaults.Model,
		ResolveCapabilities: defaults.ResolveCapabilities,
		ResolveLocalModel:   defaults.ResolveLocalModel,
		// Its automation_runs row is written below, in this transaction.
		Unattended: true,
	})
	if err != nil {
		return AutomationFire{}, false, err
	}
	tools, err := allowedToolsTx(ctx, tx, automationID)
	if err != nil {
		return AutomationFire{}, false, err
	}
	// Frozen here rather than read live when a tool asks: editing the
	// allowlist while this run is in flight must not change what it may
	// already be doing.
	toolsJSON, err := json.Marshal(tools)
	if err != nil {
		return AutomationFire{}, false, err
	}
	pushState := initialAutomationRunPushState(resultPushPolicy, resultChannelBindingID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at, result_push_state)
		VALUES (?, ?, ?, ?, ?, ?)
	`, enqueued.RunID, automationID, name, string(toolsJSON), firedAt, pushState); err != nil {
		return AutomationFire{}, false, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE automations SET last_run_id = ? WHERE id = ?`, enqueued.RunID, automationID); err != nil {
		return AutomationFire{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return AutomationFire{}, false, err
	}
	return AutomationFire{
		AutomationID:        automationID,
		Name:                name,
		SessionID:           runSessionID,
		RunID:               enqueued.RunID,
		JobID:               enqueued.JobID,
		TraceID:             enqueued.TraceID,
		SessionUpdatedEvent: enqueued.SessionUpdatedEvent,
		QueuedEvent:         enqueued.QueuedEvent,
		RoutingEvents:       enqueued.RoutingEvents,
	}, true, nil
}

// automationSessionTx returns the conversation this automation's runs land in,
// creating it on the first fire. One conversation per automation rather than
// one per run: "the conversation this thing produced" should be a single place
// to read, not a new row in the sidebar every five minutes.
//
// A conversation the user deleted leaves session_id NULL, and the next fire
// makes a fresh one rather than resurrecting what was withdrawn.
func automationSessionTx(ctx context.Context, tx *sql.Tx, automationID string, name string, existing sql.NullString) (string, error) {
	if existing.Valid && existing.String != "" {
		active, err := automationSessionActiveTx(ctx, tx, existing.String)
		if err != nil {
			return "", err
		}
		if active {
			return existing.String, nil
		}
	}
	createdAt := now()
	sessionID := ids.New("sess")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, created_at, updated_at)
		VALUES (?, ?, 'explicit', ?, ?)
	`, sessionID, name, createdAt, createdAt); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE automations SET session_id = ? WHERE id = ?`, sessionID, automationID); err != nil {
		return "", err
	}
	return sessionID, nil
}

func automationSessionActiveTx(ctx context.Context, tx *sql.Tx, sessionID string) (bool, error) {
	var active bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM sessions
			WHERE id = ? AND deletion_state = 'active'
		)
	`, sessionID).Scan(&active)
	return active, err
}

// GetAutomationRunGrant reports what an unattended run was permitted to do.
// found=false means the run was started by a person, and the ordinary "stop
// and ask" path applies unchanged.
func (r *Repository) GetAutomationRunGrant(ctx context.Context, runID string) (AutomationRunGrant, bool, error) {
	var grant AutomationRunGrant
	var toolsJSON string
	err := r.db.QueryRowContext(ctx, `
		SELECT automation_id, automation_name, allowed_tools_json
		FROM automation_runs
		WHERE run_id = ?
	`, runID).Scan(&grant.AutomationID, &grant.AutomationName, &toolsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return AutomationRunGrant{}, false, nil
	}
	if err != nil {
		return AutomationRunGrant{}, false, err
	}
	if err := json.Unmarshal([]byte(toolsJSON), &grant.AllowedTools); err != nil {
		return AutomationRunGrant{}, false, err
	}
	return grant, true, nil
}

// UnattendedGrantState is an unattended run's frozen grant read beside the
// automation as it stands now, for one (server, tool) pair.
type UnattendedGrantState struct {
	Grant AutomationRunGrant
	// AutomationActive is false when the automation is disabled, and when it
	// has been deleted: the run's automation_runs row has no foreign key and
	// outlives it.
	AutomationActive bool
	// PairAllowedNow is whether the pair is on the automation's current
	// allowlist, as opposed to the frozen one in Grant.
	PairAllowedNow bool
	// WatchEventID is non-empty for a PRO-001 auto watch run.
	WatchEventID string
}

// Revoked reports whether the owner has withdrawn consent this run could
// still be relying on for the pair: the automation is gone or disabled, which
// ends the run's authority over every tool, or the pair was frozen into the
// grant and has since left the current allowlist.
//
// It never widens. A pair the frozen grant never held is not revoked here,
// whatever the current allowlist says; Grant.Allows refuses it on its own.
func (s UnattendedGrantState) Revoked(serverName string, toolName string) bool {
	if !s.AutomationActive {
		return true
	}
	return s.Grant.Allows(serverName, toolName) && !s.PairAllowedNow
}

// Check is the whole grant check for pre-approving the pair:
// ErrAutomationGrantRevoked when the owner has withdrawn the consent,
// ErrAutomationToolNotAllowlisted when the frozen grant never held the pair,
// and nil when the run may be pre-approved for it.
func (s UnattendedGrantState) Check(serverName string, toolName string) error {
	if s.Revoked(serverName, toolName) {
		return ErrAutomationGrantRevoked
	}
	if !s.Grant.Allows(serverName, toolName) {
		return ErrAutomationToolNotAllowlisted
	}
	return nil
}

// GetUnattendedGrantState reads a run's frozen grant and its automation's
// current state for one pair, in one statement: the automation_runs primary
// key, which misses for an attended run (found=false), then the automations
// and automation_allowed_tools primary keys.
func (r *Repository) GetUnattendedGrantState(ctx context.Context, runID string, serverName string, toolName string) (UnattendedGrantState, bool, error) {
	return unattendedGrantState(ctx, r.db, runID, serverName, toolName)
}

// The codes an unattended run's tool call is refused with. All but
// AutomationToolUnsupportedCode fail the run under the automation-policy
// origin; that one is a refusal the model reads as a tool error, and the run
// carries on.
const (
	// AutomationToolNotAllowlistedCode is a tool the run's frozen allowlist
	// never held, a safe read included. Adding it to the automation afterwards
	// does not add it to a run already underway.
	AutomationToolNotAllowlistedCode = "automation_tool_not_allowlisted"
	// AutomationGrantRevokedCode is consent the owner withdrew after the run
	// fired: the automation was deleted or disabled, or the tool left its
	// allowlist.
	AutomationGrantRevokedCode = "automation_grant_revoked"
	// AutomationToolUnsupportedCode is a team tool or a non-read-only memory
	// tool (such as memory.remember), which no automation may use and no
	// allowlist may hold, so its refusal cannot be something the owner fixes by
	// adding the tool.
	AutomationToolUnsupportedCode = "automation_tool_unsupported"
	// UnattendedRepeatBlockedCode is a call the run already spent an approval
	// on, refused at the approval commit (ErrUnattendedRepeatBlocked).
	UnattendedRepeatBlockedCode = "unattended_repeat_blocked"
)

// UnattendedCall is unattendedGrantCheck's answer for one tool call.
type UnattendedCall struct {
	// Unattended is false for a run no automation started, which the check
	// leaves alone; nothing else is set then.
	Unattended bool
	// Grant is the run's frozen grant, for the refusal's audit row.
	Grant AutomationRunGrant
	// Refusal is empty when the call may go ahead, else one of the codes
	// above.
	Refusal string
}

// Fatal reports whether the refusal fails the run.
func (c UnattendedCall) Fatal() bool {
	return c.Refusal != "" && c.Refusal != AutomationToolUnsupportedCode
}

// CheckUnattendedCall runs unattendedGrantCheck for one tool call: one
// primary-key read of automation_runs, which misses for an attended run, then
// the automation and its allowlist by primary key.
func (r *Repository) CheckUnattendedCall(ctx context.Context, runID string, serverName string, toolName string) (UnattendedCall, error) {
	return unattendedGrantCheck(ctx, r.db, runID, serverName, toolName)
}

// unattendedGrantCheck is the one check every tool call of an unattended run
// passes, at the beacon and at registered-MCP dispatch: the automation's
// frozen allowlist is a ceiling on every tool, safe reads included, and the
// automation as it stands now may only narrow it.
//
// Two kinds of tool are decided before the allowlist:
//   - the skill loaders, skills/skills_list and skills/skill_view, which read
//     only the owner-granted skills already pinned on the job and change
//     nothing, are exempt;
//   - team tools and non-read-only memory tools (such as memory.remember) are
//     refused with AutomationToolUnsupportedCode, without failing the run,
//     because no allowlist may hold one; read-only memory tools
//     (memory.search, memory.read) fall through to the allowlist ceiling below.
//
// Everything else is held to UnattendedGrantState.Check, the same verdict the
// approval commit reaches: AutomationGrantRevokedCode when the owner withdrew
// consent the run could rely on (the automation gone or disabled, or a frozen
// pair off its current allowlist), and AutomationToolNotAllowlistedCode when
// the frozen allowlist never held it.
func unattendedGrantCheck(ctx context.Context, q rowQuerier, runID string, serverName string, toolName string) (UnattendedCall, error) {
	state, unattended, err := unattendedGrantState(ctx, q, runID, serverName, toolName)
	if err != nil || !unattended {
		return UnattendedCall{}, err
	}
	call := UnattendedCall{Unattended: true, Grant: state.Grant}
	switch {
	case serverName == "skills" && (toolName == "skills_list" || toolName == "skill_view"):
	case serverName == "skills" && strings.HasPrefix(strings.ToLower(toolName), "skills."):
		call.Refusal = AutomationToolUnsupportedCode
	case serverName == "team" || serverName == A2AServerName || (serverName == "memory" && !IsAutomationAllowedMemoryTool(toolName)):
		call.Refusal = AutomationToolUnsupportedCode
	case serverName == XToolServerName:
		collision, colErr := xtoolNameCollision(ctx, q)
		if colErr != nil {
			return UnattendedCall{}, colErr
		}
		if !collision {
			call.Refusal = AutomationToolUnsupportedCode
		} else {
			switch err := state.Check(serverName, toolName); {
			case errors.Is(err, ErrAutomationGrantRevoked):
				call.Refusal = AutomationGrantRevokedCode
			case errors.Is(err, ErrAutomationToolNotAllowlisted):
				call.Refusal = AutomationToolNotAllowlistedCode
			}
		}
	case serverName == "web":
		// Only refuse the orchestrator's web pseudo-server; a pre-upgrade
		// user MCP server named "web" continues through the ordinary allowlist.
		collision, colErr := webNameCollision(ctx, q)
		if colErr != nil {
			return UnattendedCall{}, colErr
		}
		if collision == "" {
			call.Refusal = AutomationToolUnsupportedCode
		} else {
			switch err := state.Check(serverName, toolName); {
			case errors.Is(err, ErrAutomationGrantRevoked):
				call.Refusal = AutomationGrantRevokedCode
			case errors.Is(err, ErrAutomationToolNotAllowlisted):
				call.Refusal = AutomationToolNotAllowlistedCode
			}
		}
	default:
		switch err := state.Check(serverName, toolName); {
		case errors.Is(err, ErrAutomationGrantRevoked):
			call.Refusal = AutomationGrantRevokedCode
		case errors.Is(err, ErrAutomationToolNotAllowlisted):
			call.Refusal = AutomationToolNotAllowlistedCode
		}
		if call.Refusal == "" && state.WatchEventID != "" {
			valid, wErr := validateWatchGrantTx(ctx, q, state.Grant.AutomationID, state.WatchEventID)
			if wErr != nil {
				return UnattendedCall{}, wErr
			}
			if !valid {
				call.Refusal = WatchGrantRevokedCode
			}
		}
	}
	return call, nil
}

func unattendedGrantState(ctx context.Context, q rowQuerier, runID string, serverName string, toolName string) (UnattendedGrantState, bool, error) {
	var state UnattendedGrantState
	var toolsJSON string
	var watchEventID sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT ar.automation_id, ar.automation_name, ar.allowed_tools_json,
			COALESCE(a.enabled, 0) = 1,
			EXISTS(
				SELECT 1 FROM automation_allowed_tools t
				WHERE t.automation_id = ar.automation_id AND t.server_name = ? AND t.tool_name = ?
			),
			ar.watch_event_id
		FROM automation_runs ar
		LEFT JOIN automations a ON a.id = ar.automation_id
		WHERE ar.run_id = ?
	`, serverName, toolName, runID).Scan(
		&state.Grant.AutomationID, &state.Grant.AutomationName, &toolsJSON,
		&state.AutomationActive, &state.PairAllowedNow, &watchEventID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return UnattendedGrantState{}, false, nil
	}
	if err != nil {
		return UnattendedGrantState{}, false, err
	}
	if err := json.Unmarshal([]byte(toolsJSON), &state.Grant.AllowedTools); err != nil {
		return UnattendedGrantState{}, false, err
	}
	state.WatchEventID = watchEventID.String
	return state, true, nil
}

const automationDueSelect = `
	SELECT a.id, a.name, a.prompt, a.schedule_kind, a.interval_seconds, a.daily_minute_utc,
		a.next_due_at, a.session_id, r.status,
		COALESCE(a.result_push_policy, 'failures_only'), COALESCE(a.result_channel_binding_id, '')
	FROM automations a
	LEFT JOIN agent_runs r ON r.id = a.last_run_id`

const automationSelect = `
	SELECT a.id, a.name, a.prompt, a.schedule_kind, a.interval_seconds, a.daily_minute_utc, a.enabled,
		a.next_due_at, a.last_run_at, a.last_run_id, a.session_id,
		COALESCE(r.status, ''), '',
		COALESCE(CASE WHEN json_valid(blocked.payload_json) THEN json_extract(blocked.payload_json, '$.code') END, ''),
		COALESCE(blocked.created_at, ''),
		COALESCE(a.watch_id, ''), COALESCE(a.predicate_json, ''),
		COALESCE(a.result_push_policy, 'failures_only'), COALESCE(a.result_channel_binding_id, ''),
		a.created_at, a.updated_at
	FROM automations a
	LEFT JOIN agent_runs r ON r.id = a.last_run_id
	LEFT JOIN audit_logs blocked ON blocked.rowid = ` + latestRemoteEgressBlockRowID

func automationByIDTx(ctx context.Context, tx *sql.Tx, automationID string) (Automation, error) {
	rows, err := tx.QueryContext(ctx, automationSelect+` WHERE a.id = ?`, automationID)
	if err != nil {
		return Automation{}, err
	}
	automations, err := scanAutomations(rows)
	_ = rows.Close()
	if err != nil {
		return Automation{}, err
	}
	if len(automations) == 0 {
		return Automation{}, ErrAutomationNotFound
	}
	automation := automations[0]
	automation.AllowedTools, err = allowedToolsTx(ctx, tx, automationID)
	if err != nil {
		return Automation{}, err
	}
	return automation, nil
}

func scanAutomations(rows *sql.Rows) ([]Automation, error) {
	var automations []Automation
	for rows.Next() {
		var automation Automation
		var scheduleKind string
		var intervalSeconds, dailyMinute sql.NullInt64
		var enabled int
		var nextDue, lastRunAt, lastRunID, sessionID sql.NullString
		var watchID, predicateJSON string
		var resultPushPolicy, resultChannelBindingID string
		if err := rows.Scan(&automation.AutomationID, &automation.Name, &automation.Prompt, &scheduleKind,
			&intervalSeconds, &dailyMinute, &enabled, &nextDue, &lastRunAt, &lastRunID, &sessionID,
			&automation.LastRunStatus, &automation.LastRunError,
			&automation.LastOccurrenceFailureCode, &automation.LastOccurrenceFailedAt,
			&watchID, &predicateJSON,
			&resultPushPolicy, &resultChannelBindingID,
			&automation.CreatedAt, &automation.UpdatedAt); err != nil {
			return nil, err
		}
		// A schedule that cannot be read leaves Schedule zero-valued rather
		// than failing the read. One unreadable row must not make the whole
		// library unlistable — that row is precisely the one the user needs to
		// see in order to fix or delete it, and the scheduler has already
		// switched it off.
		if schedule, err := scheduleFromColumns(scheduleKind, intervalSeconds, dailyMinute); err == nil {
			automation.Schedule = schedule
		}
		automation.Enabled = enabled == 1
		automation.NextDueAt = nullableStringValue(nextDue)
		automation.LastRunAt = nullableStringValue(lastRunAt)
		automation.LastRunID = nullableStringValue(lastRunID)
		automation.SessionID = nullableStringValue(sessionID)
		automation.WatchID = watchID
		automation.ResultPushPolicy = resultPushPolicy
		automation.ResultChannelBindingID = resultChannelBindingID
		if predicateJSON != "" {
			var pred WatchEventPredicate
			if json.Unmarshal([]byte(predicateJSON), &pred) == nil {
				automation.EventPredicate = &pred
			}
		}
		automations = append(automations, automation)
	}
	return automations, rows.Err()
}

func allowedToolsTx(ctx context.Context, tx *sql.Tx, automationID string) ([]AutomationTool, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT server_name, tool_name
		FROM automation_allowed_tools
		WHERE automation_id = ?
		ORDER BY server_name, tool_name
	`, automationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	tools := make([]AutomationTool, 0)
	for rows.Next() {
		var tool AutomationTool
		if err := rows.Scan(&tool.ServerName, &tool.ToolName); err != nil {
			return nil, err
		}
		tools = append(tools, tool)
	}
	return tools, rows.Err()
}

func replaceAllowedToolsTx(ctx context.Context, tx *sql.Tx, automationID string, tools []AutomationTool) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM automation_allowed_tools WHERE automation_id = ?`, automationID); err != nil {
		return err
	}
	for _, tool := range tools {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO automation_allowed_tools (automation_id, server_name, tool_name)
			VALUES (?, ?, ?)
		`, automationID, tool.ServerName, tool.ToolName); err != nil {
			return err
		}
	}
	return nil
}

func scheduleColumns(schedule Schedule) (any, any) {
	switch schedule.Kind {
	case ScheduleInterval:
		return int64(schedule.Interval / time.Second), nil
	case ScheduleDaily:
		return nil, int64(schedule.DailyMinuteUTC)
	default:
		return nil, nil
	}
}

func scheduleFromColumns(kind string, intervalSeconds sql.NullInt64, dailyMinute sql.NullInt64) (Schedule, error) {
	switch ScheduleKind(kind) {
	case ScheduleInterval:
		if !intervalSeconds.Valid {
			return Schedule{}, errScheduleColumnsInvalid
		}
		return Schedule{Kind: ScheduleInterval, Interval: time.Duration(intervalSeconds.Int64) * time.Second}, nil
	case ScheduleDaily:
		if !dailyMinute.Valid {
			return Schedule{}, errScheduleColumnsInvalid
		}
		return Schedule{Kind: ScheduleDaily, DailyMinuteUTC: int(dailyMinute.Int64)}, nil
	case ScheduleEvent:
		return Schedule{Kind: ScheduleEvent}, nil
	default:
		return Schedule{}, errScheduleColumnsInvalid
	}
}

// isTerminalRunStatus is the same set agent_runs uses everywhere else: a run
// in any other state is still capable of doing something.
func isTerminalRunStatus(runStatus string) bool {
	switch runStatus {
	case "completed", "failed", "cancelled":
		return true
	default:
		return false
	}
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
