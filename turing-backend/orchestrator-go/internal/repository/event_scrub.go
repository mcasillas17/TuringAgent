package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/eventtype"
)

const (
	// DefaultLegacyEventScrubBatchSize bounds the number of candidate event
	// rows scanned and updated per keyset batch/transaction.
	DefaultLegacyEventScrubBatchSize = 256
	// DefaultLegacyEventScrubMaxRows bounds total rows scrubbed in a single
	// pass so startup on a very large legacy database stays bounded; any
	// remaining rows drain on subsequent maintenance ticks.
	DefaultLegacyEventScrubMaxRows = 4096
)

// LegacyEventScrubResult summarizes one bounded pass of
// ScrubLegacyEventPayloads.
type LegacyEventScrubResult struct {
	Scrubbed int
	Batches  int
	HasMore  bool
}

// ScrubLegacyEventPayloads performs one bounded, idempotent pass that scrubs
// stored payloads on legacy system, error, and unrecognized event rows to "{}".
// Only rowid and type are selected (never payload_json), so arbitrarily large
// legacy payloads are scrubbed in O(1) Go memory without materializing them.
func (r *Repository) ScrubLegacyEventPayloads(ctx context.Context) (LegacyEventScrubResult, error) {
	return r.ScrubLegacyEventPayloadsWithBounds(ctx, DefaultLegacyEventScrubBatchSize, DefaultLegacyEventScrubMaxRows)
}

// ScrubLegacyEventPayloadsWithBounds executes the same idempotent keyset scrub
// with explicit per-batch and per-pass bounds.
func (r *Repository) ScrubLegacyEventPayloadsWithBounds(ctx context.Context, batchSize int, maxScrubbed int) (LegacyEventScrubResult, error) {
	if batchSize <= 0 {
		batchSize = DefaultLegacyEventScrubBatchSize
	}
	if maxScrubbed <= 0 {
		maxScrubbed = DefaultLegacyEventScrubMaxRows
	}

	preserved := eventtype.PreservedDurableTypes()
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(preserved)), ",")
	selectQuery := fmt.Sprintf(`
		SELECT rowid, type
		FROM events
		WHERE rowid > ?
		  AND payload_json <> '{}'
		  AND type NOT IN (%s)
		ORDER BY rowid
		LIMIT ?
	`, placeholders)

	var (
		cursor int64
		result LegacyEventScrubResult
	)
	for {
		remaining := maxScrubbed - result.Scrubbed
		if remaining <= 0 {
			// Check whether at least one more scrub target remains past cursor.
			hasMore, err := r.hasMoreLegacyScrubTargets(ctx, selectQuery, preserved, cursor, batchSize)
			if err != nil {
				return result, err
			}
			result.HasMore = hasMore
			return result, nil
		}

		pageLimit := batchSize
		args := make([]any, 0, len(preserved)+2)
		args = append(args, cursor)
		for _, name := range preserved {
			args = append(args, name)
		}
		args = append(args, pageLimit)

		rows, err := r.db.QueryContext(ctx, selectQuery, args...)
		if err != nil {
			return result, err
		}
		var (
			scanned   int
			lastRowID int64
			targets   []int64
			hitRowCap bool
		)
		for rows.Next() {
			var (
				rowID     int64
				eventType string
			)
			if err := rows.Scan(&rowID, &eventType); err != nil {
				_ = rows.Close()
				return result, err
			}
			scanned++
			if !eventtype.IsLegacyScrubTarget(eventType) {
				lastRowID = rowID
				continue
			}
			if len(targets) >= remaining {
				hitRowCap = true
				break
			}
			targets = append(targets, rowID)
			lastRowID = rowID
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return result, err
		}
		if err := rows.Close(); err != nil {
			return result, err
		}
		if scanned == 0 {
			return result, nil
		}
		if len(targets) > 0 {
			if err := r.scrubEventRowIDs(ctx, targets); err != nil {
				return result, err
			}
			result.Scrubbed += len(targets)
			result.Batches++
		}
		if hitRowCap {
			result.HasMore = true
			return result, nil
		}
		cursor = lastRowID
		if scanned < pageLimit {
			return result, nil
		}
	}
}

func (r *Repository) hasMoreLegacyScrubTargets(
	ctx context.Context,
	selectQuery string,
	preserved []string,
	cursor int64,
	batchSize int,
) (bool, error) {
	args := make([]any, 0, len(preserved)+2)
	args = append(args, cursor)
	for _, name := range preserved {
		args = append(args, name)
	}
	args = append(args, batchSize)

	rows, err := r.db.QueryContext(ctx, selectQuery, args...)
	if err != nil {
		return false, err
	}
	var (
		scanned int
		found   bool
	)
	for rows.Next() {
		var (
			rowID     int64
			eventType string
		)
		if err := rows.Scan(&rowID, &eventType); err != nil {
			_ = rows.Close()
			return false, err
		}
		scanned++
		if eventtype.IsLegacyScrubTarget(eventType) {
			found = true
			break
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return false, err
	}
	if err := rows.Close(); err != nil {
		return false, err
	}
	if found {
		return true, nil
	}
	// If a full page of non-canonical aliases existed past the cursor, return
	// true conservatively so the bounded startup pass never scans unboundedly;
	// the next maintenance pass will advance through them.
	return scanned == batchSize, nil
}

func (r *Repository) scrubEventRowIDs(ctx context.Context, rowIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, `UPDATE events SET payload_json = '{}' WHERE rowid = ? AND payload_json <> '{}'`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, rowID := range rowIDs {
		if _, err := stmt.ExecContext(ctx, rowID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
