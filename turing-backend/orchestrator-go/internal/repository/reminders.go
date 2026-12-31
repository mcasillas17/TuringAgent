package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
)

const (
	ReminderStatusPending   = "pending"
	ReminderStatusDue       = "due"
	ReminderStatusDelivered = "delivered"
	ReminderStatusSnoozed   = "snoozed"
	ReminderStatusCompleted = "completed"
	ReminderStatusCancelled = "cancelled"

	ReminderDeliveryNone         = "none"
	ReminderDeliveryInAppOnly    = "in_app_only"
	ReminderDeliveryQueued       = "queued"
	ReminderDeliverySent         = "sent"
	ReminderDeliveryMissed       = "missed"
	ReminderDeliveryRefused      = "refused"
	ReminderDeliverySkippedQuiet = "skipped_quiet"

	maxReminderTitleRunes         = 200
	maxReminderBodyRunes          = 4000
	maxReminderTimezoneBytes      = 128
	defaultReminderListLimit      = 100
	maxReminderListLimit          = 200
	defaultReminderChannelMaxByte = 3000
)

var (
	ErrReminderNotFound             = errors.New("reminder not found")
	ErrReminderTitleEmpty           = errors.New("reminder title is required")
	ErrReminderTitleTooLong         = errors.New("reminder title is too long")
	ErrReminderBodyTooLong          = errors.New("reminder body is too long")
	ErrReminderTimezoneInvalid      = errors.New("reminder timezone must be a valid IANA timezone name")
	ErrReminderDueInvalid           = errors.New("reminder due time is invalid")
	ErrReminderStatusInvalid        = errors.New("reminder status is invalid")
	ErrReminderTerminalImmutable    = errors.New("completed or cancelled reminders cannot be modified")
	ErrReminderSnoozeInvalid        = errors.New("snooze target must be a future time")
	ErrReminderLinkSessionInvalid   = errors.New("linked session not found or not active")
	ErrReminderLinkChannelInvalid   = errors.New("linked channel binding not found or not active")
	ErrReminderLinkAutomationAbsent = errors.New("linked automation not found")
)

// Reminder is a structured prospective-memory item (PRS-001). It is stored in
// its own relational domain table — never prose hidden in beliefs — and never
// grants or triggers unattended tool calls.
type Reminder struct {
	ReminderID           string
	Title                string
	Body                 string
	DueAt                string
	DueAtNanos           int64
	Timezone             string
	LocalDueWall         string
	Status               string
	StateVersion         int64
	LastDeliveredVersion int64
	LastDeliveredAt      string
	DeliveryStatus       string
	DeliveryReasonCode   string
	SnoozedUntil         string
	CompletedAt          string
	CancelledAt          string
	SessionID            string
	AutomationID         string
	ChannelBindingID     string
	CreatedAt            string
	UpdatedAt            string
}

type CreateReminderInput struct {
	Title            string
	Body             string
	DueAt            *time.Time
	Timezone         string
	LocalDueWall     string
	SessionID        string
	AutomationID     string
	ChannelBindingID string
}

type UpdateReminderInput struct {
	Title                 string
	Body                  string
	DueAt                 *time.Time
	Timezone              string
	LocalDueWall          string
	PreserveWallTime      bool
	SessionID             string
	AutomationID          string
	ChannelBindingID      string
	ClearSessionID        bool
	ClearAutomationID     bool
	ClearChannelBindingID bool
}

type ListRemindersInput struct {
	Statuses        []string
	IncludeTerminal bool
	Limit           int
}

// DueReminderOutcome describes one due reminder processed by
// ProcessNextDueReminder.
type DueReminderOutcome struct {
	Reminder         Reminder
	Found            bool
	AttentionChanged bool
	ChannelEnqueued  bool
	QuietFenced      bool
}

// LoadReminderLocation loads and validates an IANA timezone name. Empty
// defaults to "UTC"; "Local" is explicitly refused so the server host's local
// timezone can never silently shift persisted reminder semantics.
func LoadReminderLocation(raw string) (string, *time.Location, error) {
	tz := strings.TrimSpace(raw)
	if tz == "" {
		tz = "UTC"
	}
	if len(tz) > maxReminderTimezoneBytes || !utf8.ValidString(tz) || strings.EqualFold(tz, "local") {
		return "", nil, ErrReminderTimezoneInvalid
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return "", nil, ErrReminderTimezoneInvalid
	}
	return tz, loc, nil
}

// ResolveReminderWallTime resolves a local wall-clock timestamp
// ("YYYY-MM-DDTHH:MM" or "YYYY-MM-DDTHH:MM:SS") in loc to a deterministic UTC
// instant across DST transitions:
//   - Fall-back fold (ambiguous local time occurring twice): picks the FIRST
//     (earlier UTC / DST) occurrence deterministically.
//   - Spring-forward gap (non-existent local time skipped by DST): shifts
//     forward by the pre-transition offset (RFC 5545 / POSIX convention), so
//     e.g. 2026-03-08T02:30:00 in America/New_York resolves deterministically
//     to 2026-03-08T07:30:00Z (03:30 EDT).
func ResolveReminderWallTime(rawWall string, loc *time.Location) (time.Time, string, error) {
	if loc == nil {
		return time.Time{}, "", ErrReminderTimezoneInvalid
	}
	parsed, canonicalWall, err := persisttime.ParseWallClock(strings.TrimSpace(rawWall))
	if err != nil {
		return time.Time{}, "", ErrReminderDueInvalid
	}
	y, m, d := parsed.Date()
	h, min, sec := parsed.Clock()

	candidate := time.Date(y, m, d, h, min, sec, 0, loc)
	// Fall-back fold: if one hour earlier produces the exact same wall clock
	// in loc, select the earlier (first) occurrence deterministically.
	if earlier := candidate.Add(-time.Hour); persisttime.FormatWallClock(earlier, loc) == canonicalWall {
		return earlier.UTC(), canonicalWall, nil
	}
	// Normal unambiguous wall time.
	if persisttime.FormatWallClock(candidate, loc) == canonicalWall {
		return candidate.UTC(), canonicalWall, nil
	}
	// Spring-forward gap: resolve by applying the pre-gap zone offset from 2h
	// earlier to the naive wall clock (forward-shift by the DST jump).
	before := candidate.Add(-2 * time.Hour).In(loc)
	_, preGapOffsetSec := before.Zone()
	naiveUTC := time.Date(y, m, d, h, min, sec, 0, time.UTC)
	resolved := naiveUTC.Add(-time.Duration(preGapOffsetSec) * time.Second).UTC()
	return resolved, canonicalWall, nil
}

// maxReminderDueTime keeps all due_at_ns UnixNano timestamps safely inside
// int64 range (Go's time.UnixNano wraps past 2262-04-11).
var (
	minReminderDueTime = time.Date(1970, 1, 1, 0, 0, 0, 1, time.UTC)
	maxReminderDueTime = time.Date(2260, 1, 1, 0, 0, 0, 0, time.UTC)
)

func validReminderDueUTC(t time.Time) bool {
	if t.IsZero() {
		return false
	}
	u := t.UTC()
	return !u.Before(minReminderDueTime) && u.Before(maxReminderDueTime)
}

func resolveReminderDue(dueAt *time.Time, wall string, loc *time.Location) (time.Time, string, error) {
	trimmedWall := strings.TrimSpace(wall)
	if dueAt != nil && !dueAt.IsZero() {
		utc := dueAt.UTC().Truncate(time.Microsecond)
		if !validReminderDueUTC(utc) {
			return time.Time{}, "", ErrReminderDueInvalid
		}
		if trimmedWall != "" {
			// Verify wall string is well-formed if explicitly supplied alongside dueAt.
			if _, normWall, err := ResolveReminderWallTime(trimmedWall, loc); err != nil {
				return time.Time{}, "", err
			} else {
				return utc, normWall, nil
			}
		}
		return utc, persisttime.FormatWallClock(utc, loc), nil
	}
	if trimmedWall == "" {
		return time.Time{}, "", ErrReminderDueInvalid
	}
	resolved, normWall, err := ResolveReminderWallTime(trimmedWall, loc)
	if err != nil {
		return time.Time{}, "", err
	}
	if !validReminderDueUTC(resolved) {
		return time.Time{}, "", ErrReminderDueInvalid
	}
	return resolved, normWall, nil
}

func validateReminderText(title, body string) (string, string, error) {
	t := strings.TrimSpace(title)
	b := strings.TrimSpace(body)
	if t == "" {
		return "", "", ErrReminderTitleEmpty
	}
	if !utf8.ValidString(t) || utf8.RuneCountInString(t) > maxReminderTitleRunes {
		return "", "", ErrReminderTitleTooLong
	}
	if !utf8.ValidString(b) || utf8.RuneCountInString(b) > maxReminderBodyRunes {
		return "", "", ErrReminderBodyTooLong
	}
	return t, b, nil
}

func validateReminderLinksTx(ctx context.Context, tx *sql.Tx, sessionID, automationID, channelBindingID string) error {
	if sessionID != "" {
		var exists int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sessions WHERE id = ? AND deletion_state = 'active' AND kind = 'chat'`,
			sessionID,
		).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrReminderLinkSessionInvalid
		}
	}
	if automationID != "" {
		var exists int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM automations WHERE id = ?`,
			automationID,
		).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrReminderLinkAutomationAbsent
		}
	}
	if channelBindingID != "" {
		var status string
		err := tx.QueryRowContext(ctx,
			`SELECT status FROM channel_bindings WHERE id = ?`,
			channelBindingID,
		).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && status != ChannelBindingStatusActive) {
			return ErrReminderLinkChannelInvalid
		}
		if err != nil {
			return err
		}
	}
	return nil
}

const reminderSelectColumns = `
	id, title, body, due_at, due_at_ns, timezone, local_due_wall,
	status, state_version, last_delivered_version, COALESCE(last_delivered_at, ''),
	delivery_status, delivery_reason_code, COALESCE(snoozed_until, ''),
	COALESCE(completed_at, ''), COALESCE(cancelled_at, ''),
	COALESCE(session_id, ''), COALESCE(automation_id, ''), COALESCE(channel_binding_id, ''),
	created_at, updated_at`

func scanReminder(row scanRow) (Reminder, error) {
	var rem Reminder
	err := row.Scan(
		&rem.ReminderID, &rem.Title, &rem.Body, &rem.DueAt, &rem.DueAtNanos,
		&rem.Timezone, &rem.LocalDueWall, &rem.Status, &rem.StateVersion,
		&rem.LastDeliveredVersion, &rem.LastDeliveredAt, &rem.DeliveryStatus,
		&rem.DeliveryReasonCode, &rem.SnoozedUntil, &rem.CompletedAt, &rem.CancelledAt,
		&rem.SessionID, &rem.AutomationID, &rem.ChannelBindingID,
		&rem.CreatedAt, &rem.UpdatedAt,
	)
	return rem, err
}

func reminderDeliveryKey(reminderID string, stateVersion int64) string {
	return fmt.Sprintf("reminder:%s:v%d", reminderID, stateVersion)
}

// withdrawReminderDeliveriesTx enforces F14.3: a replaced, snoozed, completed,
// cancelled, or deleted reminder withdraws any unsent or in-flight channel
// delivery as content-free dropped and bumps its generation so any racing
// gateway outcome is fenced out, while leaving already-sent/uncertain records
// intact.
func withdrawReminderDeliveriesTx(ctx context.Context, tx *sql.Tx, reminderID, reasonCode, ts string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, payload_text = '', terminal_reason_code = ?,
		    generation = generation + 1,
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE subject_id = ?
		  AND reason = ?
		  AND status IN ('queued', 'deferred', 'in_flight')
	`, ChannelDeliveryStatusDropped, reasonCode, ts, reminderID, ChannelDeliveryReasonDueReminder)
	return err
}

// CreateReminder persists a new structured prospective-memory reminder.
func (r *Repository) CreateReminder(ctx context.Context, input CreateReminderInput) (Reminder, error) {
	title, body, err := validateReminderText(input.Title, input.Body)
	if err != nil {
		return Reminder{}, err
	}
	tz, loc, err := LoadReminderLocation(input.Timezone)
	if err != nil {
		return Reminder{}, err
	}
	dueUTC, wall, err := resolveReminderDue(input.DueAt, input.LocalDueWall, loc)
	if err != nil {
		return Reminder{}, err
	}
	sessionID := strings.TrimSpace(input.SessionID)
	automationID := strings.TrimSpace(input.AutomationID)
	channelBindingID := strings.TrimSpace(input.ChannelBindingID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Reminder{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := validateReminderLinksTx(ctx, tx, sessionID, automationID, channelBindingID); err != nil {
		return Reminder{}, err
	}
	reminderID := ids.New("rem")
	ts := now()
	dueStr := FormatTimestamp(dueUTC)
	dueNS := dueUTC.UnixNano()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO reminders (
			id, title, body, due_at, due_at_ns, timezone, local_due_wall,
			status, state_version, last_delivered_version, delivery_status,
			delivery_reason_code, session_id, automation_id, channel_binding_id,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, 0, ?, '', ?, ?, ?, ?, ?)
	`, reminderID, title, body, dueStr, dueNS, tz, wall,
		ReminderStatusPending, ReminderDeliveryNone,
		nullableText(sessionID), nullableText(automationID), nullableText(channelBindingID),
		ts, ts); err != nil {
		return Reminder{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "reminder.created", reminderID, auditPayload(map[string]any{
		"timezone":          tz,
		"hasChannelTarget":  channelBindingID != "",
		"hasAutomationLink": automationID != "",
		"stateVersion":      1,
	})); err != nil {
		return Reminder{}, err
	}
	created, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if err != nil {
		return Reminder{}, err
	}
	if err := tx.Commit(); err != nil {
		return Reminder{}, err
	}
	return created, nil
}

func (r *Repository) GetReminder(ctx context.Context, reminderID string) (Reminder, error) {
	rem, err := scanReminder(r.db.QueryRowContext(ctx,
		`SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, strings.TrimSpace(reminderID)))
	if errors.Is(err, sql.ErrNoRows) {
		return Reminder{}, ErrReminderNotFound
	}
	return rem, err
}

func (r *Repository) ListReminders(ctx context.Context, input ListRemindersInput) ([]Reminder, error) {
	limit := input.Limit
	if limit <= 0 {
		limit = defaultReminderListLimit
	}
	if limit > maxReminderListLimit {
		limit = maxReminderListLimit
	}
	var where []string
	var args []any
	if len(input.Statuses) > 0 {
		cleaned := make([]string, 0, len(input.Statuses))
		for _, s := range input.Statuses {
			s = strings.TrimSpace(strings.ToLower(s))
			switch s {
			case ReminderStatusPending, ReminderStatusDue, ReminderStatusDelivered,
				ReminderStatusSnoozed, ReminderStatusCompleted, ReminderStatusCancelled:
				cleaned = append(cleaned, s)
			default:
				return nil, ErrReminderStatusInvalid
			}
		}
		placeholders, inArgs := sqlInClause(cleaned)
		where = append(where, `status IN (`+placeholders+`)`)
		args = append(args, inArgs...)
	} else if !input.IncludeTerminal {
		where = append(where, `status IN ('pending', 'due', 'delivered', 'snoozed')`)
	}
	query := `SELECT ` + reminderSelectColumns + ` FROM reminders`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY CASE status
		WHEN 'due' THEN 1
		WHEN 'pending' THEN 2
		WHEN 'snoozed' THEN 3
		WHEN 'delivered' THEN 4
		WHEN 'completed' THEN 5
		ELSE 6
	END ASC, due_at_ns ASC, id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]Reminder, 0)
	for rows.Next() {
		rem, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rem)
	}
	return out, rows.Err()
}

// UpdateReminder updates an active reminder, bumps state_version, handles
// deterministic timezone re-anchoring (preserve_wall_time vs exact UTC), and
// withdraws any unsent older channel delivery (F14.3).
func (r *Repository) UpdateReminder(ctx context.Context, reminderID string, input UpdateReminderInput) (Reminder, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Reminder{}, err
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if errors.Is(err, sql.ErrNoRows) {
		return Reminder{}, ErrReminderNotFound
	}
	if err != nil {
		return Reminder{}, err
	}
	if existing.Status == ReminderStatusCompleted || existing.Status == ReminderStatusCancelled {
		return Reminder{}, ErrReminderTerminalImmutable
	}

	titleIn := input.Title
	if strings.TrimSpace(titleIn) == "" {
		titleIn = existing.Title
	}
	bodyIn := input.Body
	title, body, err := validateReminderText(titleIn, bodyIn)
	if err != nil {
		return Reminder{}, err
	}
	tzIn := strings.TrimSpace(input.Timezone)
	if tzIn == "" {
		tzIn = existing.Timezone
	}
	tz, loc, err := LoadReminderLocation(tzIn)
	if err != nil {
		return Reminder{}, err
	}

	var dueUTC time.Time
	var wall string
	switch {
	case input.DueAt != nil && !input.DueAt.IsZero(), strings.TrimSpace(input.LocalDueWall) != "":
		dueUTC, wall, err = resolveReminderDue(input.DueAt, input.LocalDueWall, loc)
		if err != nil {
			return Reminder{}, err
		}
	case input.PreserveWallTime && existing.LocalDueWall != "":
		dueUTC, wall, err = ResolveReminderWallTime(existing.LocalDueWall, loc)
		if err != nil {
			return Reminder{}, err
		}
	default:
		dueUTC = time.Unix(0, existing.DueAtNanos).UTC()
		wall = persisttime.FormatWallClock(dueUTC, loc)
	}

	sessionID := existing.SessionID
	if input.ClearSessionID {
		sessionID = ""
	} else if s := strings.TrimSpace(input.SessionID); s != "" {
		sessionID = s
	}
	automationID := existing.AutomationID
	if input.ClearAutomationID {
		automationID = ""
	} else if a := strings.TrimSpace(input.AutomationID); a != "" {
		automationID = a
	}
	channelBindingID := existing.ChannelBindingID
	if input.ClearChannelBindingID {
		channelBindingID = ""
	} else if c := strings.TrimSpace(input.ChannelBindingID); c != "" {
		channelBindingID = c
	}
	if err := validateReminderLinksTx(ctx, tx, sessionID, automationID, channelBindingID); err != nil {
		return Reminder{}, err
	}

	nextVersion := existing.StateVersion + 1
	ts := now()
	if err := withdrawReminderDeliveriesTx(ctx, tx, reminderID, "reminder_superseded", ts); err != nil {
		return Reminder{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET title = ?, body = ?, due_at = ?, due_at_ns = ?, timezone = ?, local_due_wall = ?,
		    status = ?, state_version = ?, delivery_status = ?, delivery_reason_code = '',
		    snoozed_until = NULL, snoozed_until_ns = NULL,
		    session_id = ?, automation_id = ?, channel_binding_id = ?, updated_at = ?
		WHERE id = ?
	`, title, body, FormatTimestamp(dueUTC), dueUTC.UnixNano(), tz, wall,
		ReminderStatusPending, nextVersion, ReminderDeliveryNone,
		nullableText(sessionID), nullableText(automationID), nullableText(channelBindingID),
		ts, reminderID); err != nil {
		return Reminder{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "reminder.updated", reminderID, auditPayload(map[string]any{
		"timezone":     tz,
		"stateVersion": nextVersion,
	})); err != nil {
		return Reminder{}, err
	}
	updated, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if err != nil {
		return Reminder{}, err
	}
	if err := tx.Commit(); err != nil {
		return Reminder{}, err
	}
	return updated, nil
}

// SnoozeReminder pushes an active reminder forward to snoozeUntil, increments
// state_version, withdraws any unsent older channel delivery, and clears
// Needs-you until the new due time arrives.
func (r *Repository) SnoozeReminder(ctx context.Context, reminderID string, snoozeUntil time.Time, nowTime time.Time) (Reminder, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	target := snoozeUntil.UTC().Truncate(time.Microsecond)
	if !validReminderDueUTC(target) || !target.After(nowTime.UTC()) {
		return Reminder{}, ErrReminderSnoozeInvalid
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Reminder{}, err
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if errors.Is(err, sql.ErrNoRows) {
		return Reminder{}, ErrReminderNotFound
	}
	if err != nil {
		return Reminder{}, err
	}
	if existing.Status == ReminderStatusCompleted || existing.Status == ReminderStatusCancelled {
		return Reminder{}, ErrReminderTerminalImmutable
	}
	_, loc, err := LoadReminderLocation(existing.Timezone)
	if err != nil {
		loc = time.UTC
	}
	wall := persisttime.FormatWallClock(target, loc)
	nextVersion := existing.StateVersion + 1
	ts := FormatTimestamp(nowTime.UTC())
	targetStr := FormatTimestamp(target)
	targetNS := target.UnixNano()

	if err := withdrawReminderDeliveriesTx(ctx, tx, reminderID, "reminder_snoozed", ts); err != nil {
		return Reminder{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET due_at = ?, due_at_ns = ?, local_due_wall = ?,
		    status = ?, state_version = ?, delivery_status = ?, delivery_reason_code = '',
		    snoozed_until = ?, snoozed_until_ns = ?, updated_at = ?
		WHERE id = ?
	`, targetStr, targetNS, wall, ReminderStatusSnoozed, nextVersion, ReminderDeliveryNone,
		targetStr, targetNS, ts, reminderID); err != nil {
		return Reminder{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "reminder.snoozed", reminderID, auditPayload(map[string]any{
		"stateVersion": nextVersion,
	})); err != nil {
		return Reminder{}, err
	}
	updated, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if err != nil {
		return Reminder{}, err
	}
	if err := tx.Commit(); err != nil {
		return Reminder{}, err
	}
	return updated, nil
}

// CompleteReminder marks a reminder completed, bumps state_version, and
// withdraws any unsent channel delivery.
func (r *Repository) CompleteReminder(ctx context.Context, reminderID string) (Reminder, error) {
	return r.terminalizeReminder(ctx, reminderID, ReminderStatusCompleted, "reminder_completed", "reminder.completed")
}

// CancelReminder marks a reminder cancelled, bumps state_version, and
// withdraws any unsent channel delivery.
func (r *Repository) CancelReminder(ctx context.Context, reminderID string) (Reminder, error) {
	return r.terminalizeReminder(ctx, reminderID, ReminderStatusCancelled, "reminder_cancelled", "reminder.cancelled")
}

func (r *Repository) terminalizeReminder(ctx context.Context, reminderID, targetStatus, dropReason, auditAction string) (Reminder, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Reminder{}, err
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if errors.Is(err, sql.ErrNoRows) {
		return Reminder{}, ErrReminderNotFound
	}
	if err != nil {
		return Reminder{}, err
	}
	if existing.Status == targetStatus {
		return existing, tx.Commit()
	}
	if existing.Status == ReminderStatusCompleted || existing.Status == ReminderStatusCancelled {
		return Reminder{}, ErrReminderTerminalImmutable
	}
	nextVersion := existing.StateVersion + 1
	ts := now()
	if err := withdrawReminderDeliveriesTx(ctx, tx, reminderID, dropReason, ts); err != nil {
		return Reminder{}, err
	}
	if targetStatus == ReminderStatusCompleted {
		_, err = tx.ExecContext(ctx, `
			UPDATE reminders
			SET status = ?, state_version = ?, completed_at = ?, updated_at = ?
			WHERE id = ?
		`, targetStatus, nextVersion, ts, ts, reminderID)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE reminders
			SET status = ?, state_version = ?, cancelled_at = ?, updated_at = ?
			WHERE id = ?
		`, targetStatus, nextVersion, ts, ts, reminderID)
	}
	if err != nil {
		return Reminder{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", auditAction, reminderID, auditPayload(map[string]any{
		"stateVersion": nextVersion,
	})); err != nil {
		return Reminder{}, err
	}
	updated, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if err != nil {
		return Reminder{}, err
	}
	if err := tx.Commit(); err != nil {
		return Reminder{}, err
	}
	return updated, nil
}

// DeleteReminder removes a reminder and withdraws any unsent channel delivery.
func (r *Repository) DeleteReminder(ctx context.Context, reminderID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	ts := now()
	if err := withdrawReminderDeliveriesTx(ctx, tx, reminderID, "reminder_deleted", ts); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM reminders WHERE id = ?`, reminderID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrReminderNotFound
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "reminder.deleted", reminderID, "{}"); err != nil {
		return err
	}
	return tx.Commit()
}

// ProcessNextDueReminder claims at most one due reminder in a single SQLite
// transaction and enforces every PRS-001 / F14 / TUR-028a invariant:
//   - At most ONE outward delivery per (reminder, state_version).
//   - Unattended channel delivery checks unattendedWorkFencedTx INSIDE the
//     same transaction; when fenced, nothing leaves Turing and the reminder
//     remains status='due', delivery_status='skipped_quiet' in Needs-you.
//   - Single explicit channel target with zero fallback to other bindings; a
//     missing/revoked binding leaves status='due', delivery_status='missed'.
//   - Oversize deliverables obey F14 pointer-or-refusal (never silent cut/split).
//   - Reminders NEVER execute tools or start unattended automation runs.
func (r *Repository) ProcessNextDueReminder(ctx context.Context, nowTime time.Time, maxPayloadBytes int) (DueReminderOutcome, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	explicitLimit := maxPayloadBytes > 0
	if !explicitLimit {
		maxPayloadBytes = defaultReminderChannelMaxByte
	}
	nowUTC := nowTime.UTC()
	nowNS := nowUTC.UnixNano()
	ts := FormatTimestamp(nowUTC)

	curDB := r.CurrentDB()
	if curDB == nil {
		return DueReminderOutcome{}, nil
	}
	tx, err := curDB.BeginTx(ctx, nil)
	if err != nil {
		return DueReminderOutcome{}, err
	}
	defer func() { _ = tx.Rollback() }()

	rem, err := scanReminder(tx.QueryRowContext(ctx, `
		SELECT `+reminderSelectColumns+`
		FROM reminders
		WHERE status IN ('pending', 'snoozed') AND due_at_ns <= ?
		ORDER BY due_at_ns ASC, id ASC
		LIMIT 1
	`, nowNS))
	if errors.Is(err, sql.ErrNoRows) {
		return DueReminderOutcome{}, tx.Commit()
	}
	if err != nil {
		return DueReminderOutcome{}, err
	}

	// Already delivered for this exact state_version: transition to due
	// without re-sending (F14 at-most-once per state_version).
	if rem.LastDeliveredVersion >= rem.StateVersion {
		return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, AttentionChanged: true},
			`UPDATE reminders SET status = ?, updated_at = ? WHERE id = ?`,
			ReminderStatusDue, ts, rem.ReminderID)
	}

	// No channel target configured: in-app Needs-you reminder only.
	if rem.ChannelBindingID == "" {
		return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, AttentionChanged: true},
			`UPDATE reminders
			 SET status = ?, delivery_status = ?, delivery_reason_code = '',
			     last_delivered_version = state_version, last_delivered_at = ?, updated_at = ?
			 WHERE id = ?`,
			ReminderStatusDue, ReminderDeliveryInAppOnly, ts, ts, rem.ReminderID)
	}

	// Unattended outward channel delivery: check the owner's quiet switch
	// inside the transaction that would enqueue the send (TUR-028a).
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return DueReminderOutcome{}, err
	}
	if fenced {
		return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, AttentionChanged: true, QuietFenced: true},
			`UPDATE reminders
			 SET status = ?, delivery_status = ?, delivery_reason_code = 'owner_quiet', updated_at = ?
			 WHERE id = ?`,
			ReminderStatusDue, ReminderDeliverySkippedQuiet, ts, rem.ReminderID)
	}

	// Single explicit destination only — zero fallback to any other binding (F14.5).
	binding, err := getChannelBindingTx(ctx, tx, rem.ChannelBindingID)
	if errors.Is(err, ErrChannelBindingNotFound) || (err == nil && binding.Status != ChannelBindingStatusActive) {
		return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, AttentionChanged: true},
			`UPDATE reminders
			 SET status = ?, delivery_status = ?, delivery_reason_code = 'channel_binding_unavailable', updated_at = ?
			 WHERE id = ?`,
			ReminderStatusDue, ReminderDeliveryMissed, ts, rem.ReminderID)
	}
	if err != nil {
		return DueReminderOutcome{}, err
	}

	// Withdraw any unsent/in-flight delivery from an earlier version without
	// ever overwriting previously sent or uncertain ledger rows (F14.3).
	if err := withdrawReminderDeliveriesTx(ctx, tx, rem.ReminderID, "reminder_superseded", ts); err != nil {
		return DueReminderOutcome{}, err
	}

	payloadText := formatReminderDeliveryText(rem)
	oversize := ExceedsChannelPlatformPayloadLimit(binding.Platform, payloadText, maxPayloadBytes, explicitLimit)
	deliveryKey := reminderDeliveryKey(rem.ReminderID, rem.StateVersion)
	expiresAt := nowUTC.Add(DefaultChannelRetention)

	// F14.4 oversize handling: pointer or content-free refusal, never silent cut/split.
	if oversize && !binding.AllowPointerFallback {
		if _, err := recordDroppedChannelDeliveryTx(ctx, tx, RecordDroppedChannelDeliveryInput{
			BindingID:          binding.BindingID,
			SessionID:          binding.SessionID,
			DeliveryKey:        deliveryKey,
			SubjectID:          rem.ReminderID,
			Reason:             ChannelDeliveryReasonDueReminder,
			StateVersion:       rem.StateVersion,
			TerminalReasonCode: "payload_oversize_refused",
			ExpiresAt:          expiresAt,
			Now:                nowUTC,
		}); err != nil {
			return DueReminderOutcome{}, err
		}
		return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, AttentionChanged: true},
			`UPDATE reminders
			 SET status = ?, delivery_status = ?, delivery_reason_code = 'payload_oversize_refused',
			     last_delivered_version = state_version, last_delivered_at = ?, updated_at = ?
			 WHERE id = ?`,
			ReminderStatusDue, ReminderDeliveryRefused, ts, ts, rem.ReminderID)
	}

	isPointer := false
	if oversize {
		payloadText = fmt.Sprintf("Reminder due in Turing (%s). Open the Turing app to view full details.", binding.DisplayName)
		isPointer = true
	}

	if _, err := enqueueChannelDeliveryTx(ctx, tx, EnqueueChannelDeliveryInput{
		BindingID:     binding.BindingID,
		SessionID:     binding.SessionID,
		DeliveryKey:   deliveryKey,
		SubjectID:     rem.ReminderID,
		Reason:        ChannelDeliveryReasonDueReminder,
		StateVersion:  rem.StateVersion,
		PayloadText:   payloadText,
		IsPointerOnly: isPointer,
		MaxAttempts:   DefaultChannelDeliveryMaxAttempts,
		ExpiresAt:     expiresAt,
		Now:           nowUTC,
	}); err != nil {
		return DueReminderOutcome{}, err
	}
	return commitReminderUpdateTx(ctx, tx, rem.ReminderID, DueReminderOutcome{Found: true, ChannelEnqueued: true},
		`UPDATE reminders
		 SET status = ?, delivery_status = ?, delivery_reason_code = '',
		     last_delivered_version = state_version, last_delivered_at = ?, updated_at = ?
		 WHERE id = ?`,
		ReminderStatusDelivered, ReminderDeliveryQueued, ts, ts, rem.ReminderID)
}

func commitReminderUpdateTx(ctx context.Context, tx *sql.Tx, reminderID string, outcome DueReminderOutcome, query string, args ...any) (DueReminderOutcome, error) {
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return DueReminderOutcome{}, err
	}
	updated, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderSelectColumns+` FROM reminders WHERE id = ?`, reminderID))
	if err != nil {
		return DueReminderOutcome{}, err
	}
	if err := tx.Commit(); err != nil {
		return DueReminderOutcome{}, err
	}
	outcome.Reminder = updated
	return outcome, nil
}

func formatReminderDeliveryText(rem Reminder) string {
	var b strings.Builder
	b.WriteString("Reminder due: ")
	b.WriteString(rem.Title)
	if rem.LocalDueWall != "" && rem.Timezone != "" {
		b.WriteString("\nScheduled: ")
		b.WriteString(rem.LocalDueWall)
		b.WriteString(" (")
		b.WriteString(rem.Timezone)
		b.WriteString(")")
	}
	if rem.Body != "" {
		b.WriteString("\n\n")
		b.WriteString(rem.Body)
	}
	return b.String()
}

// syncReminderDeliveryOutcomeTx keeps reminders aligned with terminal
// due_reminder channel delivery outcomes: sent marks delivery_status='sent';
// dropped/gone/expired/uncertain transitions the reminder back to status='due',
// delivery_status='missed' so missed deliveries ALWAYS remain explicitly
// visible in Needs-you. Guarded by state_version so a stale outcome never
// overwrites a snoozed/edited/completed reminder.
func syncReminderDeliveryOutcomeTx(ctx context.Context, tx *sql.Tx, delivery ChannelDelivery, ts string) (bool, error) {
	if delivery.Reason != ChannelDeliveryReasonDueReminder || delivery.SubjectID == "" {
		return false, nil
	}
	switch delivery.Status {
	case ChannelDeliveryStatusSent:
		_, err := tx.ExecContext(ctx, `
			UPDATE reminders
			SET delivery_status = ?, delivery_reason_code = '', updated_at = ?
			WHERE id = ? AND state_version = ? AND status NOT IN ('completed', 'cancelled')
		`, ReminderDeliverySent, ts, delivery.SubjectID, delivery.StateVersion)
		return false, err
	case ChannelDeliveryStatusDropped, ChannelDeliveryStatusGone, ChannelDeliveryStatusExpired, ChannelDeliveryStatusUncertain:
		code := delivery.TerminalReasonCode
		if code == "" {
			code = delivery.Status
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE reminders
			SET status = ?, delivery_status = ?, delivery_reason_code = ?, updated_at = ?
			WHERE id = ? AND state_version = ? AND status NOT IN ('completed', 'cancelled')
		`, ReminderStatusDue, ReminderDeliveryMissed, code, ts, delivery.SubjectID, delivery.StateVersion)
		if err != nil {
			return false, err
		}
		affected, _ := res.RowsAffected()
		return affected > 0, nil
	default:
		return false, nil
	}
}
