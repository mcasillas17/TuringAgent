package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

// Orchestrator-owned runtime settings groups (OPS-002 / F22).
//
// Each group is stored as one JSON row in `settings` with its own monotonic
// `revision` column (added in 0033). A missing row means the startup `.env`
// baseline at revision 0. Host-owned secrets, ports, API keys, TLS settings,
// and local engine configuration stay strictly in `.env` (OPS-001).
const (
	ServerSettingsGroupDelegation = "delegation"
	ServerSettingsGroupApprovals  = "approvals"
	ServerSettingsGroupStreaming  = "streaming"
	ServerSettingsGroupQueue      = "queue"
	ServerSettingsGroupRetention  = "retention"

	serverSettingsKeyPrefix     = "ops_settings."
	serverSettingsKeyDelegation = serverSettingsKeyPrefix + ServerSettingsGroupDelegation
	serverSettingsKeyApprovals  = serverSettingsKeyPrefix + ServerSettingsGroupApprovals
	serverSettingsKeyStreaming  = serverSettingsKeyPrefix + ServerSettingsGroupStreaming
	serverSettingsKeyQueue      = serverSettingsKeyPrefix + ServerSettingsGroupQueue
	serverSettingsKeyRetention  = serverSettingsKeyPrefix + ServerSettingsGroupRetention

	MaxServerApprovalTTLMS       = 24 * 60 * 60 * 1000
	MaxServerDeltaFlushInterval  = 5000
	MaxServerDeltaFlushMaxBytes  = 256 * 1024
	MaxServerQueueWaitMS         = int64(30 * 24 * 60 * 60 * 1000)
	DefaultServerApprovalTTLMS   = 65000
	DefaultServerDeltaIntervalMS = 50
	DefaultServerDeltaMaxBytes   = 4096
	DefaultServerQueueNoWorkerMS = int64(15 * 60 * 1000)
	DefaultServerQueueMaxWaitMS  = int64(12 * 60 * 60 * 1000)
	DefaultServerJobMaxAttempts  = 3
)

var (
	// ErrServerSettingsStale refuses a settings save whose expected_revision
	// or dependency_revisions no longer match the committed revisions (F22).
	// Nothing is written; the current snapshot is returned beside the error.
	ErrServerSettingsStale = errors.New("server settings changed since they were loaded")
	// ErrServerSettingsInvalid reports a validation or cross-group invariant
	// failure on an incoming settings update.
	ErrServerSettingsInvalid = errors.New("invalid server settings")

	errServerSettingsRevisionExhausted = errors.New("server settings group has no next revision")
)

type DelegationServerSettings struct {
	AgentTeamEnabled         bool  `json:"agentTeamEnabled"`
	MaxDelegationsPerRun     int   `json:"maxDelegationsPerRun"`
	DelegationResultMaxBytes int   `json:"delegationResultMaxBytes"`
	Revision                 int64 `json:"-"`
	Unavailable              bool  `json:"-"`
}

func (s DelegationServerSettings) equalValues(other DelegationServerSettings) bool {
	return s.AgentTeamEnabled == other.AgentTeamEnabled &&
		s.MaxDelegationsPerRun == other.MaxDelegationsPerRun &&
		s.DelegationResultMaxBytes == other.DelegationResultMaxBytes
}

func (s DelegationServerSettings) changedFields(other DelegationServerSettings) []string {
	var fields []string
	if s.AgentTeamEnabled != other.AgentTeamEnabled {
		fields = append(fields, "agent_team_enabled")
	}
	if s.MaxDelegationsPerRun != other.MaxDelegationsPerRun {
		fields = append(fields, "max_delegations_per_run")
	}
	if s.DelegationResultMaxBytes != other.DelegationResultMaxBytes {
		fields = append(fields, "delegation_result_max_bytes")
	}
	return fields
}

type ApprovalsServerSettings struct {
	ApprovalTimeoutMS int   `json:"approvalTimeoutMs"`
	Revision          int64 `json:"-"`
	Unavailable       bool  `json:"-"`
}

func (s ApprovalsServerSettings) equalValues(other ApprovalsServerSettings) bool {
	return s.ApprovalTimeoutMS == other.ApprovalTimeoutMS
}

func (s ApprovalsServerSettings) changedFields(other ApprovalsServerSettings) []string {
	if s.ApprovalTimeoutMS != other.ApprovalTimeoutMS {
		return []string{"approval_timeout_ms"}
	}
	return nil
}

type StreamingServerSettings struct {
	DeltaFlushIntervalMS int   `json:"deltaFlushIntervalMs"`
	DeltaFlushMaxBytes   int   `json:"deltaFlushMaxBytes"`
	Revision             int64 `json:"-"`
	Unavailable          bool  `json:"-"`
}

func (s StreamingServerSettings) equalValues(other StreamingServerSettings) bool {
	return s.DeltaFlushIntervalMS == other.DeltaFlushIntervalMS &&
		s.DeltaFlushMaxBytes == other.DeltaFlushMaxBytes
}

func (s StreamingServerSettings) changedFields(other StreamingServerSettings) []string {
	var fields []string
	if s.DeltaFlushIntervalMS != other.DeltaFlushIntervalMS {
		fields = append(fields, "delta_flush_interval_ms")
	}
	if s.DeltaFlushMaxBytes != other.DeltaFlushMaxBytes {
		fields = append(fields, "delta_flush_max_bytes")
	}
	return fields
}

type QueueServerSettings struct {
	QueueMaxWaitMS         int64  `json:"queueMaxWaitMs"`
	QueueNoWorkerTimeoutMS int64  `json:"queueNoWorkerTimeoutMs"`
	QueueTimeoutPolicy     string `json:"queueTimeoutPolicy"`
	JobMaxAttempts         int    `json:"jobMaxAttempts"`
	Revision               int64  `json:"-"`
	Unavailable            bool   `json:"-"`
}

func (s QueueServerSettings) equalValues(other QueueServerSettings) bool {
	return s.QueueMaxWaitMS == other.QueueMaxWaitMS &&
		s.QueueNoWorkerTimeoutMS == other.QueueNoWorkerTimeoutMS &&
		s.QueueTimeoutPolicy == other.QueueTimeoutPolicy &&
		s.JobMaxAttempts == other.JobMaxAttempts
}

func (s QueueServerSettings) changedFields(other QueueServerSettings) []string {
	var fields []string
	if s.QueueMaxWaitMS != other.QueueMaxWaitMS {
		fields = append(fields, "queue_max_wait_ms")
	}
	if s.QueueNoWorkerTimeoutMS != other.QueueNoWorkerTimeoutMS {
		fields = append(fields, "queue_no_worker_timeout_ms")
	}
	if s.QueueTimeoutPolicy != other.QueueTimeoutPolicy {
		fields = append(fields, "queue_timeout_policy")
	}
	if s.JobMaxAttempts != other.JobMaxAttempts {
		fields = append(fields, "job_max_attempts")
	}
	return fields
}

type ServerSettingsDefaults struct {
	Delegation       DelegationServerSettings
	Approvals        ApprovalsServerSettings
	Streaming        StreamingServerSettings
	Queue            QueueServerSettings
	Retention        RetentionServerSettings
	JobReaperEnabled bool
}

type ServerSettingsSnapshot struct {
	Delegation       DelegationServerSettings
	Approvals        ApprovalsServerSettings
	Streaming        StreamingServerSettings
	Queue            QueueServerSettings
	Retention        RetentionServerSettings
	JobReaperEnabled bool
}

func (s ServerSettingsSnapshot) groupRevision(group string) (int64, bool) {
	switch group {
	case ServerSettingsGroupDelegation:
		return s.Delegation.Revision, true
	case ServerSettingsGroupApprovals:
		return s.Approvals.Revision, true
	case ServerSettingsGroupStreaming:
		return s.Streaming.Revision, true
	case ServerSettingsGroupQueue:
		return s.Queue.Revision, true
	case ServerSettingsGroupRetention:
		return s.Retention.Revision, true
	default:
		return 0, false
	}
}

type UpdateServerSettingsInput struct {
	Group               string
	ExpectedRevision    int64
	DependencyRevisions map[string]int64
	Delegation          *DelegationServerSettings
	Approvals           *ApprovalsServerSettings
	Streaming           *StreamingServerSettings
	Queue               *QueueServerSettings
	Retention           *RetentionServerSettings
}

type UpdateServerSettingsResult struct {
	Snapshot ServerSettingsSnapshot
	Changed  bool
}

func ValidateDelegationServerSettings(s DelegationServerSettings) error {
	if s.MaxDelegationsPerRun <= 0 {
		return fmt.Errorf("%w: max_delegations_per_run must be greater than 0", ErrServerSettingsInvalid)
	}
	if s.DelegationResultMaxBytes <= 0 {
		return fmt.Errorf("%w: delegation_result_max_bytes must be greater than 0", ErrServerSettingsInvalid)
	}
	if !egress.DelegationResultsFit(s.MaxDelegationsPerRun, s.DelegationResultMaxBytes) {
		return fmt.Errorf(
			"%w: max_delegations_per_run * (delegation_result_max_bytes + %d) + %d must be at most %d",
			ErrServerSettingsInvalid,
			egress.DelegationResultHeaderBytes,
			egress.DelegationResultsIntroBytes,
			egress.DelegationResultsFrameMaxBytes,
		)
	}
	return nil
}

func ValidateApprovalsServerSettings(s ApprovalsServerSettings) error {
	if s.ApprovalTimeoutMS <= 0 || s.ApprovalTimeoutMS > MaxServerApprovalTTLMS {
		return fmt.Errorf("%w: approval_timeout_ms must be between 1 and %d", ErrServerSettingsInvalid, MaxServerApprovalTTLMS)
	}
	return nil
}

func ValidateStreamingServerSettings(s StreamingServerSettings) error {
	if s.DeltaFlushIntervalMS < 0 || s.DeltaFlushIntervalMS > MaxServerDeltaFlushInterval {
		return fmt.Errorf("%w: delta_flush_interval_ms must be between 0 and %d", ErrServerSettingsInvalid, MaxServerDeltaFlushInterval)
	}
	if s.DeltaFlushMaxBytes < 0 || s.DeltaFlushMaxBytes > MaxServerDeltaFlushMaxBytes {
		return fmt.Errorf("%w: delta_flush_max_bytes must be between 0 and %d", ErrServerSettingsInvalid, MaxServerDeltaFlushMaxBytes)
	}
	return nil
}

func ValidateQueueServerSettings(s QueueServerSettings) error {
	if s.QueueMaxWaitMS < 0 || s.QueueMaxWaitMS > MaxServerQueueWaitMS {
		return fmt.Errorf("%w: queue_max_wait_ms must be between 0 and %d", ErrServerSettingsInvalid, MaxServerQueueWaitMS)
	}
	if s.QueueNoWorkerTimeoutMS < 0 || s.QueueNoWorkerTimeoutMS > MaxServerQueueWaitMS {
		return fmt.Errorf("%w: queue_no_worker_timeout_ms must be between 0 and %d", ErrServerSettingsInvalid, MaxServerQueueWaitMS)
	}
	if !runoutcome.KnownQueueTimeoutPolicy(s.QueueTimeoutPolicy) {
		return fmt.Errorf("%w: queue_timeout_policy must be %q or %q",
			ErrServerSettingsInvalid,
			runoutcome.QueueTimeoutPolicyFail,
			runoutcome.QueueTimeoutPolicyCancel,
		)
	}
	if s.JobMaxAttempts < 1 || s.JobMaxAttempts > runoutcome.MaxNoticeAttempts {
		return fmt.Errorf("%w: job_max_attempts must be between 1 and %d", ErrServerSettingsInvalid, runoutcome.MaxNoticeAttempts)
	}
	return nil
}

// ValidateServerSettingsInput validates one update request completely outside
// any SQLite transaction (F22).
func ValidateServerSettingsInput(input UpdateServerSettingsInput) error {
	if input.ExpectedRevision < 0 {
		return fmt.Errorf("%w: expected_revision must be non-negative", ErrServerSettingsInvalid)
	}
	for depGroup, depRev := range input.DependencyRevisions {
		if !isKnownServerSettingsGroup(depGroup) {
			return fmt.Errorf("%w: unknown dependency group %q", ErrServerSettingsInvalid, depGroup)
		}
		if depRev < 0 {
			return fmt.Errorf("%w: dependency revision for %q must be non-negative", ErrServerSettingsInvalid, depGroup)
		}
	}
	switch input.Group {
	case ServerSettingsGroupDelegation:
		if input.Delegation == nil {
			return fmt.Errorf("%w: delegation settings payload is required", ErrServerSettingsInvalid)
		}
		return ValidateDelegationServerSettings(*input.Delegation)
	case ServerSettingsGroupApprovals:
		if input.Approvals == nil {
			return fmt.Errorf("%w: approvals settings payload is required", ErrServerSettingsInvalid)
		}
		return ValidateApprovalsServerSettings(*input.Approvals)
	case ServerSettingsGroupStreaming:
		if input.Streaming == nil {
			return fmt.Errorf("%w: streaming settings payload is required", ErrServerSettingsInvalid)
		}
		return ValidateStreamingServerSettings(*input.Streaming)
	case ServerSettingsGroupQueue:
		if input.Queue == nil {
			return fmt.Errorf("%w: queue settings payload is required", ErrServerSettingsInvalid)
		}
		return ValidateQueueServerSettings(*input.Queue)
	case ServerSettingsGroupRetention:
		if input.Retention == nil {
			return fmt.Errorf("%w: retention settings payload is required", ErrServerSettingsInvalid)
		}
		return ValidateRetentionServerSettings(*input.Retention)
	default:
		return fmt.Errorf("%w: unknown settings group %q", ErrServerSettingsInvalid, input.Group)
	}
}

func isKnownServerSettingsGroup(group string) bool {
	switch group {
	case ServerSettingsGroupDelegation, ServerSettingsGroupApprovals, ServerSettingsGroupStreaming, ServerSettingsGroupQueue, ServerSettingsGroupRetention:
		return true
	default:
		return false
	}
}

func normalizeServerSettingsDefaults(defaults ServerSettingsDefaults) ServerSettingsDefaults {
	if defaults.Delegation.MaxDelegationsPerRun <= 0 {
		defaults.Delegation.MaxDelegationsPerRun = 3
	}
	if defaults.Delegation.DelegationResultMaxBytes <= 0 {
		defaults.Delegation.DelegationResultMaxBytes = egress.DefaultDelegationResultMaxBytes
	}
	if defaults.Approvals.ApprovalTimeoutMS <= 0 {
		defaults.Approvals.ApprovalTimeoutMS = DefaultServerApprovalTTLMS
	}
	if defaults.Queue.QueueTimeoutPolicy == "" {
		defaults.Queue.QueueTimeoutPolicy = string(runoutcome.QueueTimeoutPolicyFail)
	}
	if defaults.Queue.JobMaxAttempts <= 0 {
		defaults.Queue.JobMaxAttempts = DefaultServerJobMaxAttempts
	}
	if defaults.Retention.BatchLimit <= 0 {
		defaults.Retention.BatchLimit = DefaultRetentionBatchLimit
	}
	return defaults
}

// GetServerSettings reads all orchestrator-owned settings groups consistently.
func (r *Repository) GetServerSettings(ctx context.Context, defaults ServerSettingsDefaults) (ServerSettingsSnapshot, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ServerSettingsSnapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()
	snapshot, err := readServerSettingsTx(ctx, tx, normalizeServerSettingsDefaults(defaults))
	if err != nil {
		return ServerSettingsSnapshot{}, err
	}
	if err := tx.Commit(); err != nil {
		return ServerSettingsSnapshot{}, err
	}
	return snapshot, nil
}

// UpdateServerSettingsGroup persists one orchestrator-owned settings group
// atomically with compare-and-set on its revision (and any named dependency
// group revisions) inside a single transaction that also writes a content-free
// audit entry (OPS-002 / F22).
//
// Stale revisions are refused before equal-value no-op checks, write nothing,
// and return the current snapshot beside ErrServerSettingsStale. Equal-value
// saves at the current revision write nothing, bump no revision, and record no
// audit row.
func (r *Repository) UpdateServerSettingsGroup(
	ctx context.Context,
	defaults ServerSettingsDefaults,
	input UpdateServerSettingsInput,
) (UpdateServerSettingsResult, error) {
	if err := ValidateServerSettingsInput(input); err != nil {
		return UpdateServerSettingsResult{}, err
	}
	defaults = normalizeServerSettingsDefaults(defaults)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return UpdateServerSettingsResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := readServerSettingsTx(ctx, tx, defaults)
	if err != nil {
		return UpdateServerSettingsResult{}, err
	}

	// Compare expected revision first (F22: stale writes are refused before
	// equal-value no-ops).
	currentRev, ok := current.groupRevision(input.Group)
	if !ok {
		return UpdateServerSettingsResult{}, fmt.Errorf("%w: unknown settings group %q", ErrServerSettingsInvalid, input.Group)
	}
	if input.ExpectedRevision != currentRev {
		return UpdateServerSettingsResult{Snapshot: current}, ErrServerSettingsStale
	}

	// Verify every named dependency group revision inside the write transaction.
	depKeys := make([]string, 0, len(input.DependencyRevisions))
	for depGroup := range input.DependencyRevisions {
		depKeys = append(depKeys, depGroup)
	}
	slices.Sort(depKeys)
	for _, depGroup := range depKeys {
		depCurrentRev, depOK := current.groupRevision(depGroup)
		if !depOK {
			return UpdateServerSettingsResult{}, fmt.Errorf("%w: unknown dependency group %q", ErrServerSettingsInvalid, depGroup)
		}
		if input.DependencyRevisions[depGroup] != depCurrentRev {
			return UpdateServerSettingsResult{Snapshot: current}, ErrServerSettingsStale
		}
	}

	// Cross-group invariants checked against the live transactional state.
	switch input.Group {
	case ServerSettingsGroupDelegation:
		if input.Delegation.AgentTeamEnabled {
			if !defaults.JobReaperEnabled {
				return UpdateServerSettingsResult{}, fmt.Errorf(
					"%w: enabling specialist delegation requires TURING_JOB_REAPER_INTERVAL_MS > 0 on the host",
					ErrServerSettingsInvalid,
				)
			}
			if current.Queue.QueueMaxWaitMS == 0 {
				return UpdateServerSettingsResult{}, fmt.Errorf(
					"%w: enabling specialist delegation requires queue_max_wait_ms > 0",
					ErrServerSettingsInvalid,
				)
			}
		}
	case ServerSettingsGroupQueue:
		if input.Queue.QueueMaxWaitMS == 0 {
			if current.Delegation.AgentTeamEnabled {
				return UpdateServerSettingsResult{}, fmt.Errorf(
					"%w: queue_max_wait_ms must stay above 0 while specialist delegation is enabled",
					ErrServerSettingsInvalid,
				)
			}
			waiting, err := delegationsWaitingForConsentTx(ctx, tx)
			if err != nil {
				return UpdateServerSettingsResult{}, err
			}
			if waiting > 0 {
				return UpdateServerSettingsResult{}, fmt.Errorf(
					"%w: %d delegated task(s) wait for consent, so queue_max_wait_ms must stay above 0",
					ErrServerSettingsInvalid, waiting,
				)
			}
		}
	}

	var (
		storageKey    string
		payloadBytes  []byte
		changedFields []string
		noOp          bool
		updated       = current
	)
	if currentRev == math.MaxInt64 {
		return UpdateServerSettingsResult{}, errServerSettingsRevisionExhausted
	}
	nextRev := currentRev + 1

	switch input.Group {
	case ServerSettingsGroupDelegation:
		storageKey = serverSettingsKeyDelegation
		next := *input.Delegation
		if !current.Delegation.Unavailable && current.Delegation.equalValues(next) {
			noOp = true
			break
		}
		changedFields = current.Delegation.changedFields(next)
		if current.Delegation.Unavailable && len(changedFields) == 0 {
			changedFields = []string{"repaired"}
		}
		payloadBytes, err = json.Marshal(next)
		if err != nil {
			return UpdateServerSettingsResult{}, err
		}
		next.Revision = nextRev
		updated.Delegation = next
	case ServerSettingsGroupApprovals:
		storageKey = serverSettingsKeyApprovals
		next := *input.Approvals
		if !current.Approvals.Unavailable && current.Approvals.equalValues(next) {
			noOp = true
			break
		}
		changedFields = current.Approvals.changedFields(next)
		if current.Approvals.Unavailable && len(changedFields) == 0 {
			changedFields = []string{"repaired"}
		}
		payloadBytes, err = json.Marshal(next)
		if err != nil {
			return UpdateServerSettingsResult{}, err
		}
		next.Revision = nextRev
		updated.Approvals = next
	case ServerSettingsGroupStreaming:
		storageKey = serverSettingsKeyStreaming
		next := *input.Streaming
		if !current.Streaming.Unavailable && current.Streaming.equalValues(next) {
			noOp = true
			break
		}
		changedFields = current.Streaming.changedFields(next)
		if current.Streaming.Unavailable && len(changedFields) == 0 {
			changedFields = []string{"repaired"}
		}
		payloadBytes, err = json.Marshal(next)
		if err != nil {
			return UpdateServerSettingsResult{}, err
		}
		next.Revision = nextRev
		updated.Streaming = next
	case ServerSettingsGroupQueue:
		storageKey = serverSettingsKeyQueue
		next := *input.Queue
		next.QueueTimeoutPolicy = strings.TrimSpace(next.QueueTimeoutPolicy)
		if !current.Queue.Unavailable && current.Queue.equalValues(next) {
			noOp = true
			break
		}
		changedFields = current.Queue.changedFields(next)
		if current.Queue.Unavailable && len(changedFields) == 0 {
			changedFields = []string{"repaired"}
		}
		payloadBytes, err = json.Marshal(next)
		if err != nil {
			return UpdateServerSettingsResult{}, err
		}
		next.Revision = nextRev
		updated.Queue = next
	case ServerSettingsGroupRetention:
		storageKey = serverSettingsKeyRetention
		next := *input.Retention
		if !current.Retention.Unavailable && current.Retention.equalValues(next) {
			noOp = true
			break
		}
		changedFields = current.Retention.changedFields(next)
		if current.Retention.Unavailable && len(changedFields) == 0 {
			changedFields = []string{"repaired"}
		}
		payloadBytes, err = json.Marshal(next)
		if err != nil {
			return UpdateServerSettingsResult{}, err
		}
		next.Revision = nextRev
		updated.Retention = next
	}

	if noOp {
		if err := tx.Commit(); err != nil {
			return UpdateServerSettingsResult{}, err
		}
		return UpdateServerSettingsResult{Snapshot: current, Changed: false}, nil
	}

	at := now()
	result, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, revision, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value_json = excluded.value_json,
			revision = excluded.revision,
			updated_at = excluded.updated_at
		WHERE settings.revision = ?
	`, storageKey, string(payloadBytes), nextRev, at, currentRev)
	if err != nil {
		return UpdateServerSettingsResult{}, err
	}
	if err := expectOneRowErr(result, ErrServerSettingsStale); err != nil {
		return UpdateServerSettingsResult{Snapshot: current}, err
	}

	auditPayload, err := json.Marshal(map[string]any{
		"group":         input.Group,
		"revision":      nextRev,
		"changedFields": changedFields,
	})
	if err != nil {
		return UpdateServerSettingsResult{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "server.settings.updated", input.Group, string(auditPayload)); err != nil {
		return UpdateServerSettingsResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return UpdateServerSettingsResult{}, err
	}
	return UpdateServerSettingsResult{Snapshot: updated, Changed: true}, nil
}

func readServerSettingsTx(ctx context.Context, tx *sql.Tx, defaults ServerSettingsDefaults) (ServerSettingsSnapshot, error) {
	snapshot := ServerSettingsSnapshot(defaults)
	rows, err := tx.QueryContext(ctx, `
		SELECT key, value_json, revision
		FROM settings
		WHERE key IN (?, ?, ?, ?, ?)
	`, serverSettingsKeyDelegation, serverSettingsKeyApprovals, serverSettingsKeyStreaming, serverSettingsKeyQueue, serverSettingsKeyRetention)
	if err != nil {
		return ServerSettingsSnapshot{}, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var key, valueJSON string
		var revision int64
		if err := rows.Scan(&key, &valueJSON, &revision); err != nil {
			return ServerSettingsSnapshot{}, err
		}
		switch key {
		case serverSettingsKeyDelegation:
			var parsed DelegationServerSettings
			if decodeStrictJSON(valueJSON, &parsed) != nil || ValidateDelegationServerSettings(parsed) != nil {
				snapshot.Delegation = defaults.Delegation
				snapshot.Delegation.Revision = revision
				snapshot.Delegation.Unavailable = true
				continue
			}
			parsed.Revision = revision
			snapshot.Delegation = parsed
		case serverSettingsKeyApprovals:
			var parsed ApprovalsServerSettings
			if decodeStrictJSON(valueJSON, &parsed) != nil || ValidateApprovalsServerSettings(parsed) != nil {
				snapshot.Approvals = defaults.Approvals
				snapshot.Approvals.Revision = revision
				snapshot.Approvals.Unavailable = true
				continue
			}
			parsed.Revision = revision
			snapshot.Approvals = parsed
		case serverSettingsKeyStreaming:
			var parsed StreamingServerSettings
			if decodeStrictJSON(valueJSON, &parsed) != nil || ValidateStreamingServerSettings(parsed) != nil {
				snapshot.Streaming = defaults.Streaming
				snapshot.Streaming.Revision = revision
				snapshot.Streaming.Unavailable = true
				continue
			}
			parsed.Revision = revision
			snapshot.Streaming = parsed
		case serverSettingsKeyQueue:
			var parsed QueueServerSettings
			if decodeStrictJSON(valueJSON, &parsed) != nil || ValidateQueueServerSettings(parsed) != nil {
				snapshot.Queue = defaults.Queue
				snapshot.Queue.Revision = revision
				snapshot.Queue.Unavailable = true
				continue
			}
			parsed.Revision = revision
			snapshot.Queue = parsed
		case serverSettingsKeyRetention:
			var parsed RetentionServerSettings
			if decodeStrictJSON(valueJSON, &parsed) != nil || ValidateRetentionServerSettings(parsed) != nil {
				snapshot.Retention = defaults.Retention
				snapshot.Retention.Revision = revision
				snapshot.Retention.Unavailable = true
				continue
			}
			parsed.Revision = revision
			snapshot.Retention = parsed
		}
	}
	if err := rows.Err(); err != nil {
		return ServerSettingsSnapshot{}, err
	}
	return snapshot, nil
}

func decodeStrictJSON(raw string, target any) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err == nil {
		return errors.New("trailing JSON data")
	}
	return nil
}
