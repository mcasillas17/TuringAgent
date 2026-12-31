package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	IntegrationWritePending   = "pending"
	IntegrationWritePosted    = "posted"
	IntegrationWriteUncertain = "uncertain"
	IntegrationWriteRejected  = "rejected"

	// IntegrationWriteRetention is how long write-ahead hashes stay in the
	// loop-guard ledger before the maintenance sweep removes them.
	IntegrationWriteRetention = 30 * 24 * time.Hour
)

// IntegrationWrite is one write-ahead record for a GitHub comment POST (F20).
type IntegrationWrite struct {
	ID          string
	RunID       string
	SessionID   string
	Repository  string
	IssueNumber int
	CommentID   sql.NullInt64
	BodySHA256  string
	State       string
	CreatedAt   string
}

// HashGitHubCommentBody returns the lowercase hex SHA-256 digest of the exact
// comment body bytes before redaction or transmission.
func HashGitHubCommentBody(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// BeginIntegrationWrite commits a pending write-ahead record before the
// outbound GitHub comment POST is sent. Deleting the run or session later does
// not remove this record: its loop-guard hash lives for 30 days.
func (r *Repository) BeginIntegrationWrite(
	ctx context.Context,
	runID string,
	repoFullName string,
	issueNumber int,
	body string,
) (IntegrationWrite, error) {
	if strings.TrimSpace(runID) == "" || strings.TrimSpace(repoFullName) == "" || issueNumber <= 0 {
		return IntegrationWrite{}, errors.New("run_id, repository, and positive issue_number are required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return IntegrationWrite{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var sessionID string
	if err := tx.QueryRowContext(ctx, `SELECT session_id FROM agent_runs WHERE id = ?`, runID).Scan(&sessionID); err != nil {
		return IntegrationWrite{}, err
	}
	record := IntegrationWrite{
		ID:          ids.New("iwrite"),
		RunID:       runID,
		SessionID:   sessionID,
		Repository:  repoFullName,
		IssueNumber: issueNumber,
		BodySHA256:  HashGitHubCommentBody(body),
		State:       IntegrationWritePending,
		CreatedAt:   now(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO integration_writes (id, run_id, session_id, repository, issue_number, body_sha256, state, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, record.ID, record.RunID, record.SessionID, record.Repository, record.IssueNumber, record.BodySHA256, record.State, record.CreatedAt); err != nil {
		return IntegrationWrite{}, err
	}
	if err := tx.Commit(); err != nil {
		return IntegrationWrite{}, err
	}
	return record, nil
}

// CompleteIntegrationWritePosted marks a pending write-ahead record as posted
// after a 2xx answer from GitHub, storing the returned comment ID when known.
func (r *Repository) CompleteIntegrationWritePosted(ctx context.Context, writeID string, commentID int64) error {
	var idVal sql.NullInt64
	if commentID > 0 {
		idVal = sql.NullInt64{Int64: commentID, Valid: true}
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE integration_writes
		SET state = ?, comment_id = ?
		WHERE id = ? AND state = ?
	`, IntegrationWritePosted, idVal, writeID, IntegrationWritePending)
	return err
}

// CompleteIntegrationWriteRejected marks a pending write-ahead record as
// rejected after a definite refusal before sending or a 4xx GitHub response.
// Rejected rows are ignored by the Turing-authored loop guard.
func (r *Repository) CompleteIntegrationWriteRejected(ctx context.Context, writeID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE integration_writes
		SET state = ?
		WHERE id = ? AND state = ?
	`, IntegrationWriteRejected, writeID, IntegrationWritePending)
	return err
}

// CompleteIntegrationWriteUncertain marks a pending write-ahead record as
// uncertain (final — Turing never replays or reads back to settle it) and,
// while the originating session is still active, writes one content-free
// integration_uncertain notice carrying the path-escaped GitHub issue link.
func (r *Repository) CompleteIntegrationWriteUncertain(ctx context.Context, writeID string) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	wroteNotice, err := completeIntegrationWriteUncertainTx(ctx, tx, writeID)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return wroteNotice, nil
}

func completeIntegrationWriteUncertainTx(ctx context.Context, tx *sql.Tx, writeID string) (bool, error) {
	var sessionID, repoName, state string
	var issueNumber int
	err := tx.QueryRowContext(ctx, `
		SELECT session_id, repository, issue_number, state
		FROM integration_writes
		WHERE id = ?
	`, writeID).Scan(&sessionID, &repoName, &issueNumber, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if state != IntegrationWritePending {
		return false, nil
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE integration_writes
		SET state = ?
		WHERE id = ? AND state = ?
	`, IntegrationWriteUncertain, writeID, IntegrationWritePending)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if rows != 1 {
		return false, nil
	}
	var deletionState string
	err = tx.QueryRowContext(ctx, `SELECT deletion_state FROM sessions WHERE id = ?`, sessionID).Scan(&deletionState)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if deletionState != "active" {
		return false, nil
	}
	notice := formatIntegrationUncertainNotice(writeID, repoName, issueNumber)
	if err := insertSessionMessageTx(ctx, tx, sessionID, "system", backendegress.IntegrationUncertainContentType, notice); err != nil {
		return false, err
	}
	return true, nil
}

// formatIntegrationUncertainNotice constructs the content-free owner notice
// for an uncertain GitHub comment write. It includes only the approved
// owner/repo, issue number, record id, and path-escaped GitHub issue URL —
// never any comment body text.
func formatIntegrationUncertainNotice(writeID, repoName string, issueNumber int) string {
	link := backendegress.GitHubIssueURLFromRepository(repoName, issueNumber)
	return fmt.Sprintf(
		"Turing could not confirm whether your GitHub comment on %s#%s (record %s) was posted. "+
			"It may or may not have been published, and Turing will not post it again. "+
			"Check the issue on GitHub before trying again: %s",
		repoName, strconv.Itoa(issueNumber), writeID, link,
	)
}

// ReconcilePendingIntegrationWritesAtStartup transitions every pending
// write-ahead row left by a prior crash to uncertain and writes its notice
// into any still-active session.
func (r *Repository) ReconcilePendingIntegrationWritesAtStartup(ctx context.Context) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM integration_writes WHERE state = ? ORDER BY created_at ASC, id ASC
	`, IntegrationWritePending)
	if err != nil {
		return 0, err
	}
	var pendingIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, errors.Join(err, rows.Close())
		}
		pendingIDs = append(pendingIDs, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	for _, id := range pendingIDs {
		if _, err := completeIntegrationWriteUncertainTx(ctx, tx, id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(pendingIDs), nil
}

// IsTuringAuthoredGitHubCommentTx reports whether a polled GitHub comment
// matches a non-rejected write-ahead record by comment_id or by
// (issue_number, body_sha256). Repository name and connection are deliberately
// ignored so a rename or connection rotation never defeats the loop guard.
func IsTuringAuthoredGitHubCommentTx(
	ctx context.Context,
	q rowQuerier,
	commentID int64,
	issueNumber int,
	bodySHA256 string,
) (bool, error) {
	var matched bool
	if commentID > 0 {
		if err := q.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM integration_writes
				WHERE comment_id = ? AND state <> ?
			)
		`, commentID, IntegrationWriteRejected).Scan(&matched); err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}
	}
	if issueNumber <= 0 || bodySHA256 == "" {
		return false, nil
	}
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM integration_writes
			WHERE issue_number = ? AND body_sha256 = ? AND state <> ?
		)
	`, issueNumber, bodySHA256, IntegrationWriteRejected).Scan(&matched)
	return matched, err
}

// IsTuringAuthoredGitHubComment checks the write-ahead loop guard outside an
// explicit transaction.
func (r *Repository) IsTuringAuthoredGitHubComment(
	ctx context.Context,
	commentID int64,
	issueNumber int,
	bodySHA256 string,
) (bool, error) {
	return IsTuringAuthoredGitHubCommentTx(ctx, r.db, commentID, issueNumber, bodySHA256)
}

// SweepExpiredIntegrationWrites deletes at most limit write-ahead rows whose
// created_at is older than cutoff in one bounded transaction.
func (r *Repository) SweepExpiredIntegrationWrites(ctx context.Context, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `
		DELETE FROM integration_writes
		WHERE id IN (
			SELECT id FROM integration_writes
			WHERE created_at < ?
			ORDER BY created_at ASC, id ASC
			LIMIT ?
		)
	`, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(deleted), nil
}

// ListIntegrationWritesForRun returns every write-ahead record written by runID
// in creation order.
func (r *Repository) ListIntegrationWritesForRun(ctx context.Context, runID string) ([]IntegrationWrite, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, run_id, session_id, repository, issue_number, comment_id, body_sha256, state, created_at
		FROM integration_writes
		WHERE run_id = ?
		ORDER BY created_at ASC, id ASC
	`, runID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var writes []IntegrationWrite
	for rows.Next() {
		var w IntegrationWrite
		if err := rows.Scan(&w.ID, &w.RunID, &w.SessionID, &w.Repository, &w.IssueNumber, &w.CommentID, &w.BodySHA256, &w.State, &w.CreatedAt); err != nil {
			return nil, err
		}
		writes = append(writes, w)
	}
	return writes, rows.Err()
}
