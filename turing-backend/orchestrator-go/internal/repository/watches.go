package repository

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// CreateWatchInput creates a new disabled observe-first GitHub watch whose
// repositories and listed actors have already been resolved to numeric GitHub
// ids by the service layer.
type CreateWatchInput struct {
	Name                string
	ConnectionID        string
	Repositories        []WatchRepository
	EventKinds          []string
	ActorScope          string
	ListedActors        []WatchActor
	PollIntervalSeconds int
	MaxAdmittedPerHour  int
}

// UpdateWatchInput updates a watch's name, scope, cadence, and rate cap.
type UpdateWatchInput struct {
	Name                string
	Repositories        []WatchRepository
	EventKinds          []string
	ActorScope          string
	ListedActors        []WatchActor
	PollIntervalSeconds int
	MaxAdmittedPerHour  int
}

// WatchPollSnapshot is the state a poller reads before beginning a watch poll.
type WatchPollSnapshot struct {
	Watch            Watch
	SealedCiphertext []byte
	UnattendedQuiet  bool
}

// WatchPolledItem is one decoded, credential-redacted item from a GitHub
// issues or comments stream page.
type WatchPolledItem struct {
	RepoID              int64
	IssueNumber         int
	CommentID           int64
	EventKind           string
	AuthorID            int64
	AuthorLogin         string
	AuthorIsBot         bool
	Labels              []string
	RawBodySHA256       string // SHA-256 of decoded body BEFORE credential redaction (for Turing-authored match)
	RedactedBody        string // Credential-redacted decoded body
	RedactedBodySHA256  string // SHA-256 of credential-redacted decoded body (for excerpt_revision)
	SourceCreatedAt     string
	SourceCreatedAtTime time.Time
	SourceUpdatedAt     string
	SourceUpdatedAtTime time.Time
}

// WatchPageCommitInput is one downloaded, decoded page ready for a single short
// write transaction.
type WatchPageCommitInput struct {
	WatchID                string
	Generation             int64
	ExpectedCiphertext     []byte
	RepoID                 int64
	RepoDisplayName        string
	UpdatedRepoDisplayName string
	Stream                 string
	PollStart              time.Time
	// PageReadAt is the wall-clock time this page was read, used for the
	// 15-minute delayed-read rule so a slow poll never under-counts event age.
	PageReadAt       time.Time
	ClampedFrom      string
	ClampedTo        string
	Items            []WatchPolledItem
	MalformedSkipped int
	// FinalStreamState, when non-nil, is persisted in this same transaction
	// (only if any field changed).
	FinalStreamState *WatchStreamStatus
	// RunDefaults provides routing defaults when an auto watch fires directly
	// inside this page transaction.
	RunDefaults AutomationRunDefaults
}

// WatchPageCommitResult reports what a page commit recorded.
type WatchPageCommitResult struct {
	Admitted         int
	Refused          int
	StaleSkipped     int
	ExcerptsReplaced int
	ReceiptCapHit    bool
	ProposalsChanged bool
	DirectFires      []AutomationFire
}

func validateAndNormalizeWatchInput(
	name string,
	connectionID string,
	repos []WatchRepository,
	eventKinds []string,
	actorScope string,
	actors []WatchActor,
	pollInterval int,
	maxAdmitted int,
	requireConnection bool,
) (string, string, []WatchRepository, []string, string, []WatchActor, int, int, error) {
	name = strings.TrimSpace(name)
	connectionID = strings.TrimSpace(connectionID)
	switch {
	case name == "":
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchNameEmpty
	case len([]rune(name)) > MaxWatchNameRunes:
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchNameTooLong
	case requireConnection && connectionID == "":
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchConnectionRequired
	}
	if len(repos) == 0 {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchRepositoriesRequired
	}
	if len(repos) > MaxWatchRepositories {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchTooManyRepositories
	}
	seenRepos := make(map[int64]struct{}, len(repos))
	normRepos := make([]WatchRepository, 0, len(repos))
	for i, repo := range repos {
		if repo.RepoID <= 0 || !ValidateGitHubFullName(repo.DisplayName) {
			return "", "", nil, nil, "", nil, 0, 0, ErrWatchRepositoryInvalid
		}
		if _, dup := seenRepos[repo.RepoID]; dup {
			return "", "", nil, nil, "", nil, 0, 0, ErrWatchDuplicateRepository
		}
		seenRepos[repo.RepoID] = struct{}{}
		normRepos = append(normRepos, WatchRepository{
			RepoID:      repo.RepoID,
			DisplayName: repo.DisplayName,
			Position:    i,
			AddedAt:     repo.AddedAt,
		})
	}
	if len(eventKinds) == 0 {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchEventKindsInvalid
	}
	seenKinds := map[string]struct{}{}
	normKinds := make([]string, 0, len(eventKinds))
	for _, kind := range eventKinds {
		kind = strings.TrimSpace(kind)
		if !isValidWatchEventKind(kind) {
			return "", "", nil, nil, "", nil, 0, 0, ErrWatchEventKindsInvalid
		}
		if _, dup := seenKinds[kind]; !dup {
			seenKinds[kind] = struct{}{}
			normKinds = append(normKinds, kind)
		}
	}
	slices.Sort(normKinds)
	if actorScope == "" {
		actorScope = WatchActorScopeListed
	}
	if actorScope != WatchActorScopeListed && actorScope != WatchActorScopeAnyone {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchActorScopeInvalid
	}
	if len(actors) > MaxWatchListedActors {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchTooManyActors
	}
	seenActors := map[int64]struct{}{}
	normActors := make([]WatchActor, 0, len(actors))
	for _, actor := range actors {
		if actor.UserID <= 0 {
			continue
		}
		if _, dup := seenActors[actor.UserID]; dup {
			continue
		}
		seenActors[actor.UserID] = struct{}{}
		normActors = append(normActors, WatchActor{
			UserID: actor.UserID,
			Login:  strings.TrimSpace(actor.Login),
			IsBot:  actor.IsBot,
		})
	}
	if pollInterval == 0 {
		pollInterval = DefaultWatchPollInterval
	}
	if pollInterval < MinWatchPollInterval || pollInterval > MaxWatchPollInterval {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchPollIntervalInvalid
	}
	if maxAdmitted == 0 {
		maxAdmitted = DefaultWatchAdmitPerHour
	}
	if maxAdmitted < 1 || maxAdmitted > MaxWatchAdmitPerHour {
		return "", "", nil, nil, "", nil, 0, 0, ErrWatchRateCapInvalid
	}
	return name, connectionID, normRepos, normKinds, actorScope, normActors, pollInterval, maxAdmitted, nil
}

// CreateWatch creates a new disabled observe-first GitHub watch.
func (r *Repository) CreateWatch(ctx context.Context, input CreateWatchInput) (Watch, error) {
	name, connID, repos, kinds, actorScope, actors, pollInterval, maxAdmitted, err := validateAndNormalizeWatchInput(
		input.Name, input.ConnectionID, input.Repositories, input.EventKinds,
		input.ActorScope, input.ListedActors, input.PollIntervalSeconds, input.MaxAdmittedPerHour, true,
	)
	if err != nil {
		return Watch{}, err
	}
	kindsJSON, err := json.Marshal(kinds)
	if err != nil {
		return Watch{}, err
	}
	actorsJSON, err := json.Marshal(actors)
	if err != nil {
		return Watch{}, err
	}
	createdAt := now()
	watchID := ids.New("watch")
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO watches (
			id, name, connection_id, enabled, mode, actor_scope,
			event_kinds_json, listed_actors_json, poll_interval_seconds,
			max_admitted_per_hour, max_receipts_per_hour, generation,
			last_repository_begun, created_at, updated_at
		) VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, 1, -1, ?, ?)
	`, watchID, name, connID, WatchModeObserve, actorScope,
		string(kindsJSON), string(actorsJSON), pollInterval,
		maxAdmitted, DefaultWatchReceiptsHour, createdAt, createdAt); err != nil {
		if isUniqueViolation(err) {
			return Watch{}, ErrWatchNameTaken
		}
		return Watch{}, err
	}
	for _, repo := range repos {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO watch_repositories (watch_id, repo_id, display_name, position, added_at)
			VALUES (?, ?, ?, ?, ?)
		`, watchID, repo.RepoID, repo.DisplayName, repo.Position, createdAt); err != nil {
			return Watch{}, err
		}
	}
	payload, err := json.Marshal(map[string]any{"repoCount": len(repos), "actorScope": actorScope})
	if err != nil {
		return Watch{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.created", watchID, string(payload)); err != nil {
		return Watch{}, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if err := tx.Commit(); err != nil {
		return Watch{}, err
	}
	return watch, nil
}

// UpdateWatch replaces a watch's scope, cadence, and rate cap. Any scope edit
// increments generation and resets last_repository_begun to -1 so in-flight
// polls commit nothing across the change; on an enabled watch newly added
// repositories get fresh stream cursors seeded at commit time, and removed
// repositories lose their stream state rows.
func (r *Repository) UpdateWatch(ctx context.Context, watchID string, input UpdateWatchInput) (Watch, error) {
	name, _, repos, kinds, actorScope, actors, pollInterval, maxAdmitted, err := validateAndNormalizeWatchInput(
		input.Name, "", input.Repositories, input.EventKinds,
		input.ActorScope, input.ListedActors, input.PollIntervalSeconds, input.MaxAdmittedPerHour, false,
	)
	if err != nil {
		return Watch{}, err
	}
	kindsJSON, err := json.Marshal(kinds)
	if err != nil {
		return Watch{}, err
	}
	actorsJSON, err := json.Marshal(actors)
	if err != nil {
		return Watch{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if existing.Deleting {
		return Watch{}, ErrWatchDeleting
	}
	// Switching to anyone actor scope is forbidden while in auto mode.
	if actorScope == WatchActorScopeAnyone && existing.Mode == WatchModeAuto {
		return Watch{}, ErrWatchAutoRequiresListed
	}
	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE watches
		SET name = ?, actor_scope = ?, event_kinds_json = ?, listed_actors_json = ?,
			poll_interval_seconds = ?, max_admitted_per_hour = ?,
			generation = generation + 1, last_repository_begun = -1, updated_at = ?
		WHERE id = ? AND deleting = 0
	`, name, actorScope, string(kindsJSON), string(actorsJSON),
		pollInterval, maxAdmitted, updatedAt, watchID); err != nil {
		if isUniqueViolation(err) {
			return Watch{}, ErrWatchNameTaken
		}
		return Watch{}, err
	}
	oldRepos := make(map[int64]WatchRepository, len(existing.Repositories))
	for _, repo := range existing.Repositories {
		oldRepos[repo.RepoID] = repo
	}
	newRepoSet := make(map[int64]struct{}, len(repos))
	for _, repo := range repos {
		newRepoSet[repo.RepoID] = struct{}{}
	}
	// Remove deleted repositories and their stream states.
	for oldID := range oldRepos {
		if _, kept := newRepoSet[oldID]; !kept {
			if _, err := tx.ExecContext(ctx, `DELETE FROM watch_repositories WHERE watch_id = ? AND repo_id = ?`, watchID, oldID); err != nil {
				return Watch{}, err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM watch_stream_states WHERE watch_id = ? AND repo_id = ?`, watchID, oldID); err != nil {
				return Watch{}, err
			}
		}
	}
	// Insert or update kept/added repositories.
	sinceCursor := FormatWatchCursor(time.Now().UTC())
	for _, repo := range repos {
		if prev, existed := oldRepos[repo.RepoID]; existed {
			if _, err := tx.ExecContext(ctx, `
				UPDATE watch_repositories SET display_name = ?, position = ? WHERE watch_id = ? AND repo_id = ?
			`, repo.DisplayName, repo.Position, watchID, repo.RepoID); err != nil {
				return Watch{}, err
			}
			_ = prev
		} else {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO watch_repositories (watch_id, repo_id, display_name, position, added_at)
				VALUES (?, ?, ?, ?, ?)
			`, watchID, repo.RepoID, repo.DisplayName, repo.Position, updatedAt); err != nil {
				return Watch{}, err
			}
			if existing.Enabled {
				if err := seedWatchRepoStreamsTx(ctx, tx, watchID, repo.RepoID, sinceCursor, updatedAt); err != nil {
					return Watch{}, err
				}
			}
		}
	}
	payload, err := json.Marshal(map[string]any{"repoCount": len(repos), "actorScope": actorScope})
	if err != nil {
		return Watch{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.updated", watchID, string(payload)); err != nil {
		return Watch{}, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if err := tx.Commit(); err != nil {
		return Watch{}, err
	}
	return watch, nil
}

// SetWatchEnabled turns a watch on or off. Enabling seeds fresh stream cursors
// at enabled_at so nothing created before enable is ever backfilled. Disabling
// drops stream cursors and ETags and clears any suspension. Both increment
// generation to fence any in-flight poll.
func (r *Repository) SetWatchEnabled(ctx context.Context, watchID string, enabled bool) (Watch, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if existing.Deleting {
		return Watch{}, ErrWatchDeleting
	}
	atTime := time.Now().UTC()
	at := FormatTimestamp(atTime)
	if enabled {
		sinceCursor := FormatWatchCursor(atTime)
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches
			SET enabled = 1, enabled_at = ?, next_poll_at = ?,
				suspended = 0, suspended_cause = '', suspended_at = NULL,
				rate_limit_backoff_count = 0,
				generation = generation + 1, updated_at = ?
			WHERE id = ? AND deleting = 0
		`, at, at, at, watchID); err != nil {
			return Watch{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_stream_states WHERE watch_id = ?`, watchID); err != nil {
			return Watch{}, err
		}
		for _, repo := range existing.Repositories {
			if err := seedWatchRepoStreamsTx(ctx, tx, watchID, repo.RepoID, sinceCursor, at); err != nil {
				return Watch{}, err
			}
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches
			SET enabled = 0, next_poll_at = NULL,
				suspended = 0, suspended_cause = '', suspended_at = NULL,
				rate_limit_backoff_count = 0,
				generation = generation + 1, updated_at = ?
			WHERE id = ? AND deleting = 0
		`, at, watchID); err != nil {
			return Watch{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_stream_states WHERE watch_id = ?`, watchID); err != nil {
			return Watch{}, err
		}
	}
	action := "watch.disabled"
	if enabled {
		action = "watch.enabled"
	}
	payload, err := json.Marshal(map[string]any{
		"connectionId": existing.ConnectionID,
		"destination":  GitHubIntegrationEndpoint,
		"enabled":      enabled,
	})
	if err != nil {
		return Watch{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", action, watchID, string(payload)); err != nil {
		return Watch{}, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if err := tx.Commit(); err != nil {
		return Watch{}, err
	}
	return watch, nil
}

// SetWatchMode switches a watch between observe and auto. Switching to auto is
// refused unless TURING_PROACTIVE_AUTO_ENABLED is on, actor_scope is listed,
// and autoAcknowledged is true, and writes watch.auto.enabled in the same tx.
func (r *Repository) SetWatchMode(ctx context.Context, watchID string, mode string, autoAcknowledged bool) (Watch, error) {
	if mode != WatchModeObserve && mode != WatchModeAuto {
		return Watch{}, ErrWatchModeInvalid
	}
	if mode == WatchModeAuto {
		if !r.proactiveAutoEnabled {
			return Watch{}, ErrWatchAutoDisabled
		}
		if !autoAcknowledged {
			return Watch{}, ErrWatchAutoRequiresAck
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if existing.Deleting {
		return Watch{}, ErrWatchDeleting
	}
	if mode == WatchModeAuto && existing.ActorScope != WatchActorScopeListed {
		return Watch{}, ErrWatchAutoRequiresListed
	}
	at := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE watches SET mode = ?, updated_at = ? WHERE id = ? AND deleting = 0
	`, mode, at, watchID); err != nil {
		return Watch{}, err
	}
	action := "watch.mode.changed"
	if mode == WatchModeAuto {
		action = "watch.auto.enabled"
	}
	payload, err := json.Marshal(map[string]any{"mode": mode, "acknowledged": autoAcknowledged})
	if err != nil {
		return Watch{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", action, watchID, string(payload)); err != nil {
		return Watch{}, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if err := tx.Commit(); err != nil {
		return Watch{}, err
	}
	return watch, nil
}

// ResumeWatch clears a source-failure suspension on an enabled watch while
// keeping its stored stream cursors (under the 24-hour stale skip and
// 15-minute delayed-read rules).
func (r *Repository) ResumeWatch(ctx context.Context, watchID string) (Watch, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	existing, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if existing.Deleting {
		return Watch{}, ErrWatchDeleting
	}
	if !existing.Suspended {
		return Watch{}, ErrWatchNotSuspended
	}
	at := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE watches
		SET suspended = 0, suspended_cause = '', suspended_at = NULL,
			rate_limit_backoff_count = 0, next_poll_at = ?, updated_at = ?
		WHERE id = ? AND deleting = 0
	`, at, at, watchID); err != nil {
		return Watch{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE watch_stream_states
		SET failed_polls = 0, access_failures = 0, updated_at = ?
		WHERE watch_id = ?
	`, at, watchID); err != nil {
		return Watch{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.resumed", watchID, `{}`); err != nil {
		return Watch{}, err
	}
	watch, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if err := tx.Commit(); err != nil {
		return Watch{}, err
	}
	return watch, nil
}

// BeginDeleteWatch marks a watch deleting and disabled, increments its
// generation to stop any in-flight poll immediately, and lets the bounded
// maintenance sweep withdraw its sessions and remove its rows.
func (r *Repository) BeginDeleteWatch(ctx context.Context, watchID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `
		UPDATE watches
		SET enabled = 0, deleting = 1, next_poll_at = NULL,
			suspended = 0, suspended_cause = '', suspended_at = NULL,
			generation = generation + 1, updated_at = ?
		WHERE id = ? AND deleting = 0
	`, now(), watchID)
	if err != nil {
		return err
	}
	if err := expectOneRowErr(res, ErrWatchNotFound); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM watch_pending_fires WHERE watch_id = ?`, watchID); err != nil {
		return err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "watch.deleted", watchID, `{}`); err != nil {
		return err
	}
	return tx.Commit()
}

// GetWatch reads one non-deleting watch with its repositories and stream states.
func (r *Repository) GetWatch(ctx context.Context, watchID string) (Watch, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Watch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	w, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return Watch{}, err
	}
	if w.Deleting {
		return Watch{}, ErrWatchNotFound
	}
	return w, tx.Commit()
}

// ListWatches returns every non-deleting watch ordered by name.
func (r *Repository) ListWatches(ctx context.Context) ([]Watch, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, watchSelect+` WHERE deleting = 0 ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	watches, err := scanWatches(rows)
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range watches {
		if err := hydrateWatchChildrenTx(ctx, tx, &watches[i]); err != nil {
			return nil, err
		}
	}
	return watches, tx.Commit()
}

// ListDueWatches returns enabled, unsuspended, non-deleting watches whose
// next_poll_at is due at or before at, ordered FIFO by due time. Returns empty
// while the owner's quiet switch or quiet drain is active (TUR-028b).
func (r *Repository) ListDueWatches(ctx context.Context, at time.Time, limit int) ([]Watch, error) {
	if limit <= 0 {
		limit = 32
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	if fenced {
		return nil, tx.Commit()
	}
	rows, err := tx.QueryContext(ctx, watchSelect+`
		WHERE enabled = 1 AND suspended = 0 AND deleting = 0
		  AND (next_poll_at IS NULL OR next_poll_at <= ?)
		ORDER BY COALESCE(next_poll_at, '') ASC, id ASC
		LIMIT ?
	`, FormatTimestamp(at.UTC()), limit)
	if err != nil {
		return nil, err
	}
	watches, err := scanWatches(rows)
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range watches {
		if err := hydrateWatchChildrenTx(ctx, tx, &watches[i]); err != nil {
			return nil, err
		}
	}
	return watches, tx.Commit()
}

// ReadWatchPollSnapshot reads a watch, its quiet fence status, and its sealed
// GitHub credential ciphertext in one read transaction before starting a poll.
func (r *Repository) ReadWatchPollSnapshot(ctx context.Context, watchID string) (WatchPollSnapshot, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return WatchPollSnapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return WatchPollSnapshot{}, err
	}
	w, err := watchByIDTx(ctx, tx, watchID)
	if err != nil {
		return WatchPollSnapshot{}, err
	}
	if !w.Enabled || w.Deleting || w.Suspended {
		return WatchPollSnapshot{Watch: w, UnattendedQuiet: fenced}, ErrWatchPollFenced
	}
	if fenced {
		return WatchPollSnapshot{Watch: w, UnattendedQuiet: true}, tx.Commit()
	}
	ciphertext, err := readSealedGitHubCiphertextTx(ctx, tx, w.ConnectionID)
	if err != nil {
		return WatchPollSnapshot{Watch: w}, err
	}
	if err := tx.Commit(); err != nil {
		return WatchPollSnapshot{}, err
	}
	return WatchPollSnapshot{Watch: w, SealedCiphertext: ciphertext}, nil
}

// CheckWatchPollFence verifies outside an open transaction that the watch is
// still enabled/unsuspended/non-deleting at generation, quiet is not fenced,
// and its GitHub connection is still connected with byte-identical ciphertext.
func (r *Repository) CheckWatchPollFence(ctx context.Context, watchID string, generation int64, expectedCiphertext []byte) error {
	return checkWatchPollFenceTx(ctx, r.db, watchID, generation, expectedCiphertext)
}

func checkWatchPollFenceTx(ctx context.Context, q rowQuerier, watchID string, generation int64, expectedCiphertext []byte) error {
	fenced, err := unattendedWorkFencedTx(ctx, q)
	if err != nil {
		return err
	}
	if fenced {
		return ErrWatchPollFenced
	}
	var enabled, suspended, deleting int
	var currentGen int64
	var connectionID string
	err = q.QueryRowContext(ctx, `
		SELECT enabled, suspended, deleting, generation, connection_id
		FROM watches WHERE id = ?
	`, watchID).Scan(&enabled, &suspended, &deleting, &currentGen, &connectionID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWatchPollFenced
	}
	if err != nil {
		return err
	}
	if enabled != 1 || suspended != 0 || deleting != 0 || currentGen != generation {
		return ErrWatchPollFenced
	}
	ciphertext, err := readSealedGitHubCiphertextTx(ctx, q, connectionID)
	if err != nil {
		return err
	}
	if !bytes.Equal(ciphertext, expectedCiphertext) {
		return ErrConnectionNotUsable
	}
	return nil
}

func readSealedGitHubCiphertextTx(ctx context.Context, q rowQuerier, connectionID string) ([]byte, error) {
	var status string
	var ciphertext []byte
	err := q.QueryRowContext(ctx, `
		SELECT status, credential_ciphertext
		FROM integration_connections
		WHERE id = ? AND provider = 'github'
	`, connectionID).Scan(&status, &ciphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrConnectionNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != ConnectionStatusConnected || len(ciphertext) == 0 {
		return nil, ErrConnectionNotUsable
	}
	return append([]byte(nil), ciphertext...), nil
}

// CommitWatchPollPage gates and persists one downloaded page in a single short
// write transaction, re-running the full poll fence inside the transaction
// before writing anything. On an auto watch, eligible direct fires commit in
// this exact same transaction.
func (r *Repository) CommitWatchPollPage(ctx context.Context, input WatchPageCommitInput) (WatchPageCommitResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return WatchPageCommitResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := checkWatchPollFenceTx(ctx, tx, input.WatchID, input.Generation, input.ExpectedCiphertext); err != nil {
		return WatchPageCommitResult{}, err
	}
	watch, err := watchByIDTx(ctx, tx, input.WatchID)
	if err != nil {
		return WatchPageCommitResult{}, err
	}
	pollStart := input.PollStart.UTC()
	if pollStart.IsZero() {
		pollStart = time.Now().UTC()
	}
	at := FormatTimestamp(pollStart)
	var out WatchPageCommitResult

	// If backlog clamp moved since, delete all pending fires for this watch
	// because edits inside the skipped interval can no longer disarm them.
	if input.ClampedFrom != "" && input.ClampedTo != "" && input.ClampedFrom != input.ClampedTo {
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_pending_fires WHERE watch_id = ?`, input.WatchID); err != nil {
			return WatchPageCommitResult{}, err
		}
	}

	// Read stream started_at to skip anything created before enable/add.
	var streamStartedAt string
	err = tx.QueryRowContext(ctx, `
		SELECT started_at FROM watch_stream_states
		WHERE watch_id = ? AND repo_id = ? AND stream = ?
	`, input.WatchID, input.RepoID, input.Stream).Scan(&streamStartedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return WatchPageCommitResult{}, err
	}
	streamStartedTime, _ := time.Parse(time.RFC3339Nano, streamStartedAt)

	allowedRepoIDs := make([]int64, 0, len(watch.Repositories))
	repoDisplayName := input.RepoDisplayName
	for _, repo := range watch.Repositories {
		allowedRepoIDs = append(allowedRepoIDs, repo.RepoID)
		if repo.RepoID == input.RepoID && repoDisplayName == "" {
			repoDisplayName = repo.DisplayName
		}
	}
	if input.UpdatedRepoDisplayName != "" && ValidateGitHubFullName(input.UpdatedRepoDisplayName) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watch_repositories
			SET display_name = ?
			WHERE watch_id = ? AND repo_id = ? AND display_name <> ?
		`, input.UpdatedRepoDisplayName, input.WatchID, input.RepoID, input.UpdatedRepoDisplayName); err != nil {
			return WatchPageCommitResult{}, err
		}
		repoDisplayName = input.UpdatedRepoDisplayName
	}

	// Load enabled event automations for this watch once per page (at most 20).
	eventAutomations, err := loadEnabledWatchAutomationsTx(ctx, tx, input.WatchID)
	if err != nil {
		return WatchPageCommitResult{}, err
	}

	// Two indexed range seeks over idx_watch_events_watch_hourly(watch_id, outcome, created_at)
	// so the hourly cap never scans the watch's full historical event ledger.
	hourAgo := FormatTimestamp(pollStart.Add(-time.Hour))
	var admittedHour, receiptsHour int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM watch_events
		WHERE watch_id = ? AND outcome = 'admitted' AND created_at >= ?
	`, input.WatchID, hourAgo).Scan(&admittedHour); err != nil {
		return WatchPageCommitResult{}, err
	}
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM watch_events
		WHERE watch_id = ? AND outcome = 'refused' AND created_at >= ?
	`, input.WatchID, hourAgo).Scan(&receiptsHour); err != nil {
		return WatchPageCommitResult{}, err
	}

	pageReadAt := input.PageReadAt.UTC()
	if pageReadAt.IsZero() {
		pageReadAt = pollStart
	}

	excerptBytes := watch.ExcerptBytes
	thirtyDaysAgo := FormatTimestamp(pollStart.Add(-WatchExcerptRetention))
	staleCutoff := pollStart.Add(-WatchStaleEventWindow)

	for _, item := range input.Items {
		resourceID := WatchResourceID(item.RepoID, item.EventKind, item.IssueNumber, item.CommentID)
		platformEventID := resourceID + ":created"
		threadKey := WatchThreadKey(item.RepoID, item.IssueNumber)

		// Check whether this platform event is already in watch_events.
		var existingID, existingOutcome, existingRev, existingLabelsJSON, existingCreatedAt string
		var existingHeld, existingBytes int
		var existingDismissGen int64
		err := tx.QueryRowContext(ctx, `
			SELECT id, outcome, excerpt_revision, labels_json, excerpt_held, excerpt_bytes, dismiss_generation, created_at
			FROM watch_events
			WHERE watch_id = ? AND platform_event_id = ?
		`, input.WatchID, platformEventID).Scan(
			&existingID, &existingOutcome, &existingRev, &existingLabelsJSON,
			&existingHeld, &existingBytes, &existingDismissGen, &existingCreatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return WatchPageCommitResult{}, err
		}
		if err == nil {
			// F10: re-listed existing event — replace stored excerpt only if
			// still held, under 30 days old, not dismissed, and body hash changed.
			if existingOutcome == WatchEventOutcomeAdmitted && existingHeld == 1 &&
				existingCreatedAt >= thirtyDaysAgo && item.RedactedBodySHA256 != existingRev {
				thread, hasThread, tErr := watchThreadByKeyTx(ctx, tx, input.WatchID, threadKey)
				if tErr != nil {
					return WatchPageCommitResult{}, tErr
				}
				dismissed := hasThread && (thread.DismissedAt != "" || existingDismissGen < thread.DismissGeneration)
				if !dismissed {
					newExcerpt := TruncateWatchExcerpt(item.RedactedBody)
					newTotalBytes := len(newExcerpt) + len(existingLabelsJSON)
					delta := int64(newTotalBytes - existingBytes)
					if excerptBytes+delta <= MaxWatchTotalExcerptBytes {
						if _, err := tx.ExecContext(ctx, `
							UPDATE watch_events
							SET excerpt = ?, excerpt_revision = ?, excerpt_bytes = ?,
								observe_only = 1, source_updated_at = ?
							WHERE id = ?
						`, newExcerpt, item.RedactedBodySHA256, newTotalBytes, item.SourceUpdatedAt, existingID); err != nil {
							return WatchPageCommitResult{}, err
						}
						excerptBytes += delta
					} else {
						// Replacement does not fit budget: clear old excerpt and labels.
						if _, err := tx.ExecContext(ctx, `
							UPDATE watch_events
							SET excerpt = '', excerpt_revision = '', labels_json = '[]',
								excerpt_held = 0, excerpt_bytes = 0, observe_only = 1, source_updated_at = ?
							WHERE id = ?
						`, item.SourceUpdatedAt, existingID); err != nil {
							return WatchPageCommitResult{}, err
						}
						excerptBytes -= int64(existingBytes)
						if excerptBytes < 0 {
							excerptBytes = 0
						}
					}
					if _, err := tx.ExecContext(ctx, `DELETE FROM watch_pending_fires WHERE watch_event_id = ?`, existingID); err != nil {
						return WatchPageCommitResult{}, err
					}
					out.ExcerptsReplaced++
				}
			}
			continue
		}

		// New item: skip items created before stream.started_at (never backfill).
		if !streamStartedTime.IsZero() && !item.SourceCreatedAtTime.IsZero() && item.SourceCreatedAtTime.Before(streamStartedTime) {
			continue
		}
		// Stale skip: items created > 24h before poll are skipped and counted.
		if !item.SourceCreatedAtTime.IsZero() && item.SourceCreatedAtTime.Before(staleCutoff) {
			out.StaleSkipped++
			continue
		}

		turingAuthored := false
		if item.EventKind == WatchEventKindComment {
			turingAuthored, err = IsTuringAuthoredGitHubCommentTx(ctx, tx, item.CommentID, item.IssueNumber, item.RawBodySHA256)
			if err != nil {
				return WatchPageCommitResult{}, err
			}
		}
		thread, hasThread, err := watchThreadByKeyTx(ctx, tx, input.WatchID, threadKey)
		if err != nil {
			return WatchPageCommitResult{}, err
		}
		threadDismissed := hasThread && thread.DismissedAt != ""
		dismissGen := int64(0)
		if hasThread {
			dismissGen = thread.DismissGeneration
		}

		labels := item.Labels
		if labels == nil {
			labels = []string{}
		}
		labelsJSONBytes, err := json.Marshal(labels)
		if err != nil {
			return WatchPageCommitResult{}, err
		}
		excerpt := TruncateWatchExcerpt(item.RedactedBody)
		decision := AdmitWatchEvent(WatchGateInput{
			WatchEnabled:       watch.Enabled,
			WatchDeleting:      watch.Deleting,
			WatchSuspended:     watch.Suspended,
			AllowedRepoIDs:     allowedRepoIDs,
			AllowedEventKinds:  watch.EventKinds,
			ActorScope:         watch.ActorScope,
			ListedActors:       watch.ListedActors,
			MaxAdmittedPerHour: watch.MaxAdmittedPerHour,
			WatchExcerptBytes:  excerptBytes,
			RepoID:             item.RepoID,
			EventKind:          item.EventKind,
			AuthorID:           item.AuthorID,
			AuthorIsBot:        item.AuthorIsBot,
			TuringAuthored:     turingAuthored,
			ThreadDismissed:    threadDismissed,
			Duplicate:          false,
			AdmittedInLastHour: admittedHour,
			EventLabelBytes:    len(labelsJSONBytes),
			EventExcerptBytes:  len(excerpt),
		})
		eventID := ids.New("wevt")
		if !decision.Admitted {
			if receiptsHour >= watch.MaxReceiptsPerHour {
				out.ReceiptCapHit = true
				break
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO watch_events (
					id, watch_id, repo_id, resource_id, platform_event_id, thread_key,
					issue_number, event_kind, outcome, refusal_reason,
					source_created_at, source_updated_at, created_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`, eventID, input.WatchID, item.RepoID, resourceID, platformEventID, threadKey,
				item.IssueNumber, item.EventKind, WatchEventOutcomeRefused, decision.RefusalReason,
				item.SourceCreatedAt, item.SourceUpdatedAt, at); err != nil {
				return WatchPageCommitResult{}, err
			}
			receiptsHour++
			out.Refused++
			continue
		}

		// Admitted event!
		observeOnly := false
		if !item.SourceUpdatedAtTime.IsZero() && !item.SourceCreatedAtTime.IsZero() && item.SourceUpdatedAtTime.After(item.SourceCreatedAtTime) {
			observeOnly = true
		}
		if !item.SourceCreatedAtTime.IsZero() && pageReadAt.Sub(item.SourceCreatedAtTime) > WatchDelayedReadWindow {
			observeOnly = true
		}
		eventBytes := len(excerpt) + len(labelsJSONBytes)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO watch_events (
				id, watch_id, repo_id, resource_id, platform_event_id, thread_key,
				issue_number, event_kind, outcome, refusal_reason,
				author_id, author_login, author_is_bot, labels_json,
				excerpt, excerpt_revision, excerpt_held, excerpt_bytes,
				observe_only, dismiss_generation, source_created_at, source_updated_at, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?)
		`, eventID, input.WatchID, item.RepoID, resourceID, platformEventID, threadKey,
			item.IssueNumber, item.EventKind, WatchEventOutcomeAdmitted,
			item.AuthorID, item.AuthorLogin, boolToInt(item.AuthorIsBot), string(labelsJSONBytes),
			excerpt, item.RedactedBodySHA256, eventBytes,
			boolToInt(observeOnly), dismissGen, item.SourceCreatedAt, item.SourceUpdatedAt, at); err != nil {
			return WatchPageCommitResult{}, err
		}
		excerptBytes += int64(eventBytes)
		admittedHour++
		out.Admitted++

		// Ensure watch_threads row exists.
		thread, err = upsertWatchThreadTx(ctx, tx, input.WatchID, item.RepoID, item.IssueNumber, threadKey, repoDisplayName, at)
		if err != nil {
			return WatchPageCommitResult{}, err
		}

		// Evaluate deterministic event automation predicates (already sorted by id ASC).
		var matched []Automation
		for _, auto := range eventAutomations {
			if auto.EventPredicate != nil && auto.EventPredicate.Matches(item.RepoID, item.EventKind, item.AuthorID, labels) {
				matched = append(matched, auto)
			}
		}

		directFired := false
		proposalReason := ""
		if watch.Mode == WatchModeAuto && r.proactiveAutoEnabled && !observeOnly && len(matched) > 0 {
			for _, candidate := range matched {
				if candidate.EventPredicate != nil && MayFireUnattended(*candidate.EventPredicate) {
					fireRes, coalesced, reason, fErr := r.fireEventAutomationTx(ctx, tx, watch, thread, WatchEvent{
						EventID:           eventID,
						WatchID:           input.WatchID,
						RepoID:            item.RepoID,
						IssueNumber:       item.IssueNumber,
						EventKind:         item.EventKind,
						AuthorID:          item.AuthorID,
						AuthorLogin:       item.AuthorLogin,
						Excerpt:           excerpt,
						ExcerptRevision:   item.RedactedBodySHA256,
						ObserveOnly:       observeOnly,
						DismissGeneration: dismissGen,
						CreatedAt:         at,
					}, candidate, input.RunDefaults)
					if fErr != nil {
						return WatchPageCommitResult{}, fErr
					}
					if reason != "" {
						proposalReason = reason
					} else if !coalesced && fireRes.RunID != "" {
						directFired = true
						out.DirectFires = append(out.DirectFires, fireRes)
					}
					// If coalesced into watch_pending_fires, leave directFired=false so the
					// thread's open proposal is also updated (never lost if quiet/narrowing
					// drops the pending fire before the active run finishes).
					break
				}
			}
		}

		if !directFired {
			// Record/update observe proposal when rules matched, OR on an
			// observe watch with no separate event automations attached yet.
			if len(matched) > 0 || (len(eventAutomations) == 0 && watch.Mode == WatchModeObserve) {
				matchedIDs := make([]string, 0, len(matched))
				for _, m := range matched {
					matchedIDs = append(matchedIDs, m.AutomationID)
				}
				matchedJSON, err := json.Marshal(matchedIDs)
				if err != nil {
					return WatchPageCommitResult{}, err
				}
				if _, err := tx.ExecContext(ctx, `
					UPDATE watch_threads
					SET proposal_status = ?, proposal_event_id = ?,
						proposal_matched_automation_ids_json = ?,
						proposal_reason = ?, proposal_opened_at = ?,
						repo_display_name = ?, updated_at = ?
					WHERE id = ?
				`, WatchProposalOpen, eventID, string(matchedJSON), proposalReason, at, repoDisplayName, at, thread.ThreadID); err != nil {
					return WatchPageCommitResult{}, err
				}
				out.ProposalsChanged = true
			}
		}
	}

	// Update watch byte & skip counters only if they changed.
	if excerptBytes != watch.ExcerptBytes || out.StaleSkipped > 0 || input.MalformedSkipped > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches
			SET excerpt_bytes = ?,
				stale_skipped_count = stale_skipped_count + ?,
				malformed_skipped_count = malformed_skipped_count + ?,
				updated_at = ?
			WHERE id = ?
		`, excerptBytes, out.StaleSkipped, input.MalformedSkipped, at, input.WatchID); err != nil {
			return WatchPageCommitResult{}, err
		}
	}

	// Persist final stream state if supplied and not stopped mid-page by receipt cap.
	if input.FinalStreamState != nil && !out.ReceiptCapHit {
		if err := writeWatchStreamStateIfChangedTx(ctx, tx, *input.FinalStreamState, at); err != nil {
			return WatchPageCommitResult{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return WatchPageCommitResult{}, err
	}
	return out, nil
}

// CommitWatchStreamState persists a stream's state row (when changed) in its
// own short fenced transaction — used after 304 streak resets, deadline cuts,
// budget stops, or failures. When deletePendingFires is true (a backlog clamp
// advanced since without a page commit), pending fires for the watch are
// cleared in the exact same transaction.
func (r *Repository) CommitWatchStreamState(ctx context.Context, watchID string, generation int64, expectedCiphertext []byte, state WatchStreamStatus, deletePendingFires bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := checkWatchPollFenceTx(ctx, tx, watchID, generation, expectedCiphertext); err != nil {
		return err
	}
	if deletePendingFires {
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_pending_fires WHERE watch_id = ?`, watchID); err != nil {
			return err
		}
	}
	if err := writeWatchStreamStateIfChangedTx(ctx, tx, state, now()); err != nil {
		return err
	}
	return tx.Commit()
}

// CommitWatchRotation records last_repository_begun at most once at poll end
// or stop, only when the value differs and generation still matches. Also
// schedules next_poll_at when nextPollAt is non-zero.
func (r *Repository) CommitWatchRotation(ctx context.Context, watchID string, generation int64, lastRepoBegun int, nextPollAt time.Time, resetBackoff bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var currentGen int64
	var currentIdx int
	err = tx.QueryRowContext(ctx, `SELECT generation, last_repository_begun FROM watches WHERE id = ?`, watchID).Scan(&currentGen, &currentIdx)
	if errors.Is(err, sql.ErrNoRows) || currentGen != generation {
		return nil
	}
	if err != nil {
		return err
	}
	if lastRepoBegun == currentIdx && nextPollAt.IsZero() && !resetBackoff {
		return tx.Commit()
	}
	if !nextPollAt.IsZero() {
		backoffSQL := `rate_limit_backoff_count`
		if resetBackoff {
			backoffSQL = `0`
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches
			SET last_repository_begun = ?, next_poll_at = ?, rate_limit_backoff_count = `+backoffSQL+`
			WHERE id = ? AND generation = ?
		`, lastRepoBegun, FormatTimestamp(nextPollAt.UTC()), watchID, generation); err != nil {
			return err
		}
	} else if lastRepoBegun != currentIdx {
		if _, err := tx.ExecContext(ctx, `
			UPDATE watches
			SET last_repository_begun = ?
			WHERE id = ? AND generation = ?
		`, lastRepoBegun, watchID, generation); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CommitWatchRepoDisplayName updates one repository's last-seen display name
// in one short fenced transaction (after an unconditional GET /repositories/{id}).
func (r *Repository) CommitWatchRepoDisplayName(ctx context.Context, watchID string, generation int64, expectedCiphertext []byte, repoID int64, displayName string) (bool, error) {
	if !ValidateGitHubFullName(displayName) {
		return false, ErrWatchRepositoryInvalid
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := checkWatchPollFenceTx(ctx, tx, watchID, generation, expectedCiphertext); err != nil {
		return false, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE watch_repositories
		SET display_name = ?
		WHERE watch_id = ? AND repo_id = ? AND display_name <> ?
	`, displayName, watchID, repoID, displayName)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return changed > 0, nil
}

// SuspendWatch suspends an enabled watch with a closed content-free cause.
// Its predicate requires only generation unchanged (quiet does not block a
// suspension, while a concurrent disable/delete/scope-edit writes nothing).
func (r *Repository) SuspendWatch(ctx context.Context, watchID string, generation int64, cause string) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	at := now()
	res, err := tx.ExecContext(ctx, `
		UPDATE watches
		SET suspended = 1, suspended_cause = ?, suspended_at = ?, updated_at = ?
		WHERE id = ? AND generation = ? AND enabled = 1 AND deleting = 0 AND suspended = 0
	`, cause, at, at, watchID, generation)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 1 {
		payload, _ := json.Marshal(map[string]any{"cause": cause})
		if err := recordAuditTx(ctx, tx, "", "system", watchID, "watch.suspended", watchID, string(payload)); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return n == 1, nil
}

// SetWatchRateLimitBackoff updates next_poll_at and backoff count after a
// GitHub rate limit response (no failure counted, no suspension).
func (r *Repository) SetWatchRateLimitBackoff(ctx context.Context, watchID string, generation int64, nextPollAt time.Time, backoffCount int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE watches
		SET next_poll_at = ?, rate_limit_backoff_count = ?, updated_at = ?
		WHERE id = ? AND generation = ? AND enabled = 1 AND deleting = 0
	`, FormatTimestamp(nextPollAt.UTC()), backoffCount, now(), watchID, generation)
	return err
}

// FormatWatchCursor formats a GitHub REST `since` cursor at one-second UTC
// resolution using the repository's canonical timestamp formatter.
func FormatWatchCursor(t time.Time) string {
	return FormatTimestamp(t.UTC().Truncate(time.Second))
}

func seedWatchRepoStreamsTx(ctx context.Context, tx *sql.Tx, watchID string, repoID int64, sinceCursor string, at string) error {
	for _, stream := range []string{WatchStreamIssues, WatchStreamComments} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO watch_stream_states (watch_id, repo_id, stream, since, started_at, validators_json, updated_at)
			VALUES (?, ?, ?, ?, ?, '[]', ?)
			ON CONFLICT(watch_id, repo_id, stream) DO UPDATE SET
				since = excluded.since, started_at = excluded.started_at,
				validators_json = '[]', failed_polls = 0, access_failures = 0,
				consecutive_behind = 0, in_backlog = 0, last_status_code = 0,
				last_skipped_from = '', last_skipped_to = '', updated_at = excluded.updated_at
		`, watchID, repoID, stream, sinceCursor, at, at); err != nil {
			return err
		}
	}
	return nil
}

func writeWatchStreamStateIfChangedTx(ctx context.Context, tx *sql.Tx, state WatchStreamStatus, at string) error {
	validators := state.Validators
	if validators == nil {
		validators = []WatchPageValidator{}
	}
	valJSON, err := json.Marshal(validators)
	if err != nil {
		return err
	}
	var curSince, curVal, curSkipFrom, curSkipTo string
	var curFailed, curAccess, curBehind, curBacklog, curStatus int
	var curBehindTotal int64
	err = tx.QueryRowContext(ctx, `
		SELECT since, validators_json, failed_polls, access_failures,
			consecutive_behind, in_backlog, last_status_code,
			last_skipped_from, last_skipped_to, behind_polls_total
		FROM watch_stream_states
		WHERE watch_id = ? AND repo_id = ? AND stream = ?
	`, state.WatchID, state.RepoID, state.Stream).Scan(
		&curSince, &curVal, &curFailed, &curAccess, &curBehind, &curBacklog,
		&curStatus, &curSkipFrom, &curSkipTo, &curBehindTotal,
	)
	if err == nil {
		if curSince == state.Since && curVal == string(valJSON) &&
			curFailed == state.FailedPolls && curAccess == state.AccessFailures &&
			curBehind == state.ConsecutiveBehind && curBacklog == boolToInt(state.InBacklog) &&
			curStatus == state.LastStatusCode && curSkipFrom == state.LastSkippedFrom &&
			curSkipTo == state.LastSkippedTo && curBehindTotal == state.BehindPollsTotal {
			// Quiet 304 steady state: nothing changed, write nothing!
			return nil
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	startedAt := state.StartedAt
	if startedAt == "" {
		startedAt = at
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO watch_stream_states (
			watch_id, repo_id, stream, since, started_at, validators_json,
			failed_polls, access_failures, consecutive_behind, in_backlog,
			last_status_code, last_skipped_from, last_skipped_to, behind_polls_total, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(watch_id, repo_id, stream) DO UPDATE SET
			since = excluded.since,
			validators_json = excluded.validators_json,
			failed_polls = excluded.failed_polls,
			access_failures = excluded.access_failures,
			consecutive_behind = excluded.consecutive_behind,
			in_backlog = excluded.in_backlog,
			last_status_code = excluded.last_status_code,
			last_skipped_from = excluded.last_skipped_from,
			last_skipped_to = excluded.last_skipped_to,
			behind_polls_total = excluded.behind_polls_total,
			updated_at = excluded.updated_at
	`, state.WatchID, state.RepoID, state.Stream, state.Since, startedAt, string(valJSON),
		state.FailedPolls, state.AccessFailures, state.ConsecutiveBehind, boolToInt(state.InBacklog),
		state.LastStatusCode, state.LastSkippedFrom, state.LastSkippedTo, state.BehindPollsTotal, at)
	return err
}

const watchSelect = `
	SELECT id, name, connection_id, enabled, mode, actor_scope,
		event_kinds_json, listed_actors_json, poll_interval_seconds,
		max_admitted_per_hour, max_receipts_per_hour, excerpt_bytes,
		COALESCE(enabled_at, ''), generation, last_repository_begun,
		COALESCE(next_poll_at, ''), rate_limit_backoff_count,
		suspended, suspended_cause, COALESCE(suspended_at, ''),
		stale_skipped_count, malformed_skipped_count, deleting,
		created_at, updated_at
	FROM watches`

func watchByIDTx(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, watchID string) (Watch, error) {
	rows, err := q.QueryContext(ctx, watchSelect+` WHERE id = ?`, watchID)
	if err != nil {
		return Watch{}, err
	}
	watches, err := scanWatches(rows)
	_ = rows.Close()
	if err != nil {
		return Watch{}, err
	}
	if len(watches) == 0 {
		return Watch{}, ErrWatchNotFound
	}
	if err := hydrateWatchChildrenTx(ctx, q, &watches[0]); err != nil {
		return Watch{}, err
	}
	return watches[0], nil
}

func scanWatches(rows *sql.Rows) ([]Watch, error) {
	var out []Watch
	for rows.Next() {
		var w Watch
		var enabled, suspended, deleting int
		var kindsJSON, actorsJSON string
		if err := rows.Scan(
			&w.WatchID, &w.Name, &w.ConnectionID, &enabled, &w.Mode, &w.ActorScope,
			&kindsJSON, &actorsJSON, &w.PollIntervalSeconds,
			&w.MaxAdmittedPerHour, &w.MaxReceiptsPerHour, &w.ExcerptBytes,
			&w.EnabledAt, &w.Generation, &w.LastRepositoryBegun,
			&w.NextPollAt, &w.RateLimitBackoffCount,
			&suspended, &w.SuspendedCause, &w.SuspendedAt,
			&w.StaleSkippedCount, &w.MalformedSkippedCount, &deleting,
			&w.CreatedAt, &w.UpdatedAt,
		); err != nil {
			return nil, err
		}
		w.Enabled = enabled == 1
		w.Suspended = suspended == 1
		w.Deleting = deleting == 1
		_ = json.Unmarshal([]byte(kindsJSON), &w.EventKinds)
		_ = json.Unmarshal([]byte(actorsJSON), &w.ListedActors)
		out = append(out, w)
	}
	return out, rows.Err()
}

func hydrateWatchChildrenTx(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, w *Watch) error {
	repoRows, err := q.QueryContext(ctx, `
		SELECT repo_id, display_name, position, added_at
		FROM watch_repositories
		WHERE watch_id = ?
		ORDER BY position ASC, repo_id ASC
	`, w.WatchID)
	if err != nil {
		return err
	}
	for repoRows.Next() {
		var repo WatchRepository
		if err := repoRows.Scan(&repo.RepoID, &repo.DisplayName, &repo.Position, &repo.AddedAt); err != nil {
			return errors.Join(err, repoRows.Close())
		}
		w.Repositories = append(w.Repositories, repo)
	}
	if err := errors.Join(repoRows.Err(), repoRows.Close()); err != nil {
		return err
	}
	streamRows, err := q.QueryContext(ctx, `
		SELECT repo_id, stream, since, started_at, validators_json,
			failed_polls, access_failures, consecutive_behind, in_backlog,
			last_status_code, last_skipped_from, last_skipped_to, behind_polls_total, updated_at
		FROM watch_stream_states
		WHERE watch_id = ?
		ORDER BY repo_id ASC, stream ASC
	`, w.WatchID)
	if err != nil {
		return err
	}
	for streamRows.Next() {
		var st WatchStreamStatus
		var valJSON string
		var backlog int
		st.WatchID = w.WatchID
		if err := streamRows.Scan(
			&st.RepoID, &st.Stream, &st.Since, &st.StartedAt, &valJSON,
			&st.FailedPolls, &st.AccessFailures, &st.ConsecutiveBehind, &backlog,
			&st.LastStatusCode, &st.LastSkippedFrom, &st.LastSkippedTo, &st.BehindPollsTotal, &st.UpdatedAt,
		); err != nil {
			return errors.Join(err, streamRows.Close())
		}
		st.InBacklog = backlog == 1
		_ = json.Unmarshal([]byte(valJSON), &st.Validators)
		w.Streams = append(w.Streams, st)
	}
	return errors.Join(streamRows.Err(), streamRows.Close())
}
