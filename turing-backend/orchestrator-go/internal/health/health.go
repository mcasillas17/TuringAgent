// Package health maintains the orchestrator's in-memory per-component
// readiness model (TUR-014 / F19).
//
// Every component has a single claimed Writer. No other component or package
// can set or clear its state. An error surfaces only after FailureThreshold
// (3) consecutive failures — or immediately on a definitive failure such as an
// HTTP 401 authentication failure or an unexpected redirect — and clears only
// on the component's own subsequent success.
//
// Owner-initiated pauses (such as the quiet switch or disabling a component)
// are strictly separated from incidents: a source or dependency error is never
// masked as paused, even while quiet is on.
//
// Every detail is a closed-vocabulary ReasonCode plus bounded numeric Metrics.
// Raw peer, provider, or error text is never accepted or stored.
package health

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// FailureThreshold is the number of consecutive non-definitive failures before
// a component enters StateError (F19).
const FailureThreshold = 3

var (
	// ErrInvalidComponentID reports an unrecognized or malformed component id.
	ErrInvalidComponentID = errors.New("invalid health component id")
	// ErrWrongOwner reports a claim whose owner does not match the component's
	// declared single owning package.
	ErrWrongOwner = errors.New("wrong owner for health component")
	// ErrComponentAlreadyClaimed reports a second writer attempting to claim a
	// component that already has an active writer.
	ErrComponentAlreadyClaimed = errors.New("health component already claimed")
)

// ComponentID uniquely names a tracked dependency or subsystem.
type ComponentID string

const (
	ComponentDatabase    ComponentID = "database"
	ComponentWorker      ComponentID = "worker"
	ComponentLocalEngine ComponentID = "local_engine"
	ComponentMCPFiles    ComponentID = "mcp_files"
	ComponentMCPSystem   ComponentID = "mcp_system"
	ComponentScheduler   ComponentID = "scheduler"
	ComponentMaintenance ComponentID = "maintenance"
	ComponentBlindRelay  ComponentID = "blind_relay"

	watchComponentPrefix = "watch:"
)

// Owner names the single Go package permitted to own a component's writer.
type Owner string

const (
	OwnerRepository  Owner = "repository"
	OwnerRuntime     Owner = "runtime"
	OwnerMCPRegistry Owner = "mcpregistry"
	OwnerAutomations Owner = "automations"
	OwnerMaintenance Owner = "maintenance"
	OwnerWatches     Owner = "watches"
	OwnerRelayBridge Owner = "relaybridge"
)

var fixedComponentOrder = []ComponentID{
	ComponentDatabase,
	ComponentWorker,
	ComponentLocalEngine,
	ComponentMCPFiles,
	ComponentMCPSystem,
	ComponentScheduler,
	ComponentMaintenance,
	ComponentBlindRelay,
}

var canonicalOwners = map[ComponentID]Owner{
	ComponentDatabase:    OwnerRepository,
	ComponentWorker:      OwnerRuntime,
	ComponentLocalEngine: OwnerRuntime,
	ComponentMCPFiles:    OwnerMCPRegistry,
	ComponentMCPSystem:   OwnerMCPRegistry,
	ComponentScheduler:   OwnerAutomations,
	ComponentMaintenance: OwnerMaintenance,
	ComponentBlindRelay:  OwnerRelayBridge,
}

// WatchComponentID validates and constructs a watch poller's component id.
func WatchComponentID(watchID string) (ComponentID, error) {
	if !validWatchSlug(watchID) {
		return "", fmt.Errorf("%w: watch id %q", ErrInvalidComponentID, watchID)
	}
	return ComponentID(watchComponentPrefix + watchID), nil
}

func validWatchSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 64 {
		return false
	}
	for i := 0; i < len(slug); i++ {
		c := slug[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLower && !isDigit {
			return false
		}
		if !isLower && !isDigit && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func expectedOwner(id ComponentID) (Owner, bool) {
	if owner, ok := canonicalOwners[id]; ok {
		return owner, true
	}
	if slug, ok := strings.CutPrefix(string(id), watchComponentPrefix); ok && validWatchSlug(slug) {
		return OwnerWatches, true
	}
	return "", false
}

// State is one of F19's five closed per-component health states.
type State string

const (
	StateStarting State = "starting"
	StateReady    State = "ready"
	StatePaused   State = "paused"
	StateDegraded State = "degraded"
	StateError    State = "error"
)

// Readiness is the aggregate readiness derived from all claimed components.
type Readiness string

const (
	ReadinessReady     Readiness = "ready"
	ReadinessStarting  Readiness = "starting"
	ReadinessDegraded  Readiness = "degraded"
	ReadinessUnhealthy Readiness = "unhealthy"
)

// Remedy classifies who can resolve a degraded or failing component.
type Remedy string

const (
	RemedyNone          Remedy = "none"
	RemedyRestartMayFix Remedy = "restart_may_fix"
	RemedyNeedsPerson   Remedy = "needs_person"
)

// FailureClass classifies how a component failure counts toward StateError and
// which Remedy it requires.
type FailureClass int

const (
	// FailureTransient counts toward the consecutive failure streak and produces
	// RemedyRestartMayFix at FailureThreshold.
	FailureTransient FailureClass = iota
	// FailureNeedsPersonAfterThreshold counts toward both the total consecutive
	// failure streak and the needs-person streak (e.g. HTTP 404 polls): any 3
	// consecutive failures surface StateError, and 3 needs-person failures in
	// that streak upgrade the remedy to RemedyNeedsPerson.
	FailureNeedsPersonAfterThreshold
	// FailureDefinitiveNeedsPerson skips the threshold and immediately enters
	// StateError with RemedyNeedsPerson (e.g. HTTP 401/403 or unexpected 301).
	FailureDefinitiveNeedsPerson
	// FailureDefinitiveRestart skips the threshold and immediately enters
	// StateError with RemedyRestartMayFix (e.g. a closed database handle).
	FailureDefinitiveRestart
)

// ReasonCode is a closed static code explaining a component's current state.
// Peer, provider, and raw error strings are never allowed.
type ReasonCode string

const (
	ReasonOK                        ReasonCode = "ok"
	ReasonStarting                  ReasonCode = "starting"
	ReasonOwnerQuiet                ReasonCode = "owner_quiet"
	ReasonOwnerDisabled             ReasonCode = "owner_disabled"
	ReasonDatabaseUnavailable       ReasonCode = "database_unavailable"
	ReasonDatabaseClosed            ReasonCode = "database_closed"
	ReasonNoConnectedWorker         ReasonCode = "no_connected_worker"
	ReasonWorkerDiscoveryFailed     ReasonCode = "worker_discovery_failed"
	ReasonWorkerLeaseExpired        ReasonCode = "worker_lease_expired"
	ReasonLocalModelNotAdvertised   ReasonCode = "local_model_not_advertised"
	ReasonAuthFailed                ReasonCode = "auth_failed"
	ReasonProviderUnconfigured      ReasonCode = "provider_unconfigured"
	ReasonProviderUnavailable       ReasonCode = "provider_unavailable"
	ReasonProviderTimeout           ReasonCode = "provider_timeout"
	ReasonProviderRequestFailed     ReasonCode = "provider_request_failed"
	ReasonToolsUnavailable          ReasonCode = "tools_unavailable"
	ReasonToolInfrastructureFailure ReasonCode = "tool_infrastructure_failure"
	ReasonSchedulerTickFailed       ReasonCode = "scheduler_tick_failed"
	ReasonQuietSettingCorrupt       ReasonCode = "quiet_setting_corrupt"
	ReasonMaintenanceDutyFailed     ReasonCode = "maintenance_duty_failed"
	ReasonUnexpectedRedirect        ReasonCode = "unexpected_redirect"
	ReasonSourceNotFound            ReasonCode = "source_not_found"
	ReasonSourceTransientFailure    ReasonCode = "source_transient_failure"
	ReasonRelayDegraded             ReasonCode = "relay_degraded"
	ReasonRelayOutage               ReasonCode = "relay_outage"
	ReasonRelayRevoked              ReasonCode = "relay_revoked"
	ReasonUnknownFailure            ReasonCode = "unknown_failure"
)

var reasonSummaries = map[ReasonCode]string{
	ReasonOK:                        "Component is ready.",
	ReasonStarting:                  "Component is starting.",
	ReasonOwnerQuiet:                "Paused while the owner quiet switch is on.",
	ReasonOwnerDisabled:             "Paused because the owner disabled this component.",
	ReasonDatabaseUnavailable:       "Database connectivity check failed.",
	ReasonDatabaseClosed:            "Database connection is closed.",
	ReasonNoConnectedWorker:         "No runtime worker is currently connected.",
	ReasonWorkerDiscoveryFailed:     "Runtime worker tool discovery failed.",
	ReasonWorkerLeaseExpired:        "Runtime worker heartbeat lease expired.",
	ReasonLocalModelNotAdvertised:   "No connected worker advertises the configured local model.",
	ReasonAuthFailed:                "Authentication with the provider or source failed.",
	ReasonProviderUnconfigured:      "Model provider is not configured.",
	ReasonProviderUnavailable:       "Model provider is temporarily unavailable.",
	ReasonProviderTimeout:           "Model provider request timed out.",
	ReasonProviderRequestFailed:     "Model provider rejected the request.",
	ReasonToolsUnavailable:          "Bundled MCP tools are not currently available from any connected worker.",
	ReasonToolInfrastructureFailure: "Bundled MCP server call failed due to a transport or server error.",
	ReasonSchedulerTickFailed:       "Automation scheduler tick failed.",
	ReasonQuietSettingCorrupt:       "Unattended quiet setting is unreadable and requires operator repair.",
	ReasonMaintenanceDutyFailed:     "Background maintenance duty failed.",
	ReasonUnexpectedRedirect:        "Source returned an unexpected redirect.",
	ReasonSourceNotFound:            "Source returned not found.",
	ReasonSourceTransientFailure:    "Source poll failed with a transient error.",
	ReasonRelayDegraded:             "Blind relay poll failed; retrying with backoff.",
	ReasonRelayOutage:               "Blind relay is unreachable after consecutive poll failures.",
	ReasonRelayRevoked:              "Blind relay rejected this hub or peer credential as revoked or expired.",
	ReasonUnknownFailure:            "Component reported an unclassified failure.",
}

// ReasonSummary returns the static human-readable summary for code. An unknown
// code fails closed to ReasonUnknownFailure's summary.
func ReasonSummary(code ReasonCode) string {
	if summary, ok := reasonSummaries[code]; ok {
		return summary
	}
	return reasonSummaries[ReasonUnknownFailure]
}

func sanitizeReason(code ReasonCode) ReasonCode {
	if _, ok := reasonSummaries[code]; ok {
		return code
	}
	return ReasonUnknownFailure
}

func sanitizePauseReason(code ReasonCode) ReasonCode {
	switch code {
	case ReasonOwnerQuiet, ReasonOwnerDisabled:
		return code
	default:
		return ReasonOwnerDisabled
	}
}

// MetricKey is a closed static name for a bounded numeric component detail.
type MetricKey string

const (
	MetricConnectedWorkers       MetricKey = "connected_workers"
	MetricDiscoveredTools        MetricKey = "discovered_tools"
	MetricHTTPStatus             MetricKey = "http_status"
	MetricFailedDuties           MetricKey = "failed_duties"
	MetricConsecutiveNeedsPerson MetricKey = "consecutive_needs_person"
	MetricLastPollUnix           MetricKey = "last_poll_unix"
	MetricEnvelopesReceived      MetricKey = "envelopes_received"
	MetricEnvelopesSent          MetricKey = "envelopes_sent"
	MetricActivePeers            MetricKey = "active_peers"
)

var allowedMetricKeys = map[MetricKey]struct{}{
	MetricConnectedWorkers:       {},
	MetricDiscoveredTools:        {},
	MetricHTTPStatus:             {},
	MetricFailedDuties:           {},
	MetricConsecutiveNeedsPerson: {},
	MetricLastPollUnix:           {},
	MetricEnvelopesReceived:      {},
	MetricEnvelopesSent:          {},
	MetricActivePeers:            {},
}

// Metric is one bounded numeric detail attached to a component entry.
type Metric struct {
	Key   MetricKey
	Value int64
}

func sanitizeMetrics(metrics []Metric) []Metric {
	if len(metrics) == 0 {
		return nil
	}
	byKey := make(map[MetricKey]int64, len(metrics))
	for _, metric := range metrics {
		if _, ok := allowedMetricKeys[metric.Key]; !ok {
			continue
		}
		byKey[metric.Key] = metric.Value
	}
	if len(byKey) == 0 {
		return nil
	}
	out := make([]Metric, 0, len(byKey))
	for k, v := range byKey {
		out = append(out, Metric{Key: k, Value: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// ComponentOptions configures a newly claimed component entry.
type ComponentOptions struct {
	Required bool
}

// ComponentSnapshot is a read-only copy of one component's current health.
type ComponentSnapshot struct {
	ID                  ComponentID
	Required            bool
	State               State
	Remedy              Remedy
	ReasonCode          ReasonCode
	Summary             string
	ConsecutiveFailures int
	Metrics             []Metric
	UpdatedAt           time.Time
}

// Snapshot is an immutable point-in-time health report across all claimed
// components.
type Snapshot struct {
	OK         bool
	Readiness  Readiness
	Components []ComponentSnapshot
	CheckedAt  time.Time
}

type componentEntry struct {
	id                  ComponentID
	owner               Owner
	required            bool
	hasSucceeded        bool
	ownerPaused         bool
	pauseReason         ReasonCode
	degraded            bool
	degradedReason      ReasonCode
	degradedRemedy      Remedy
	consecutiveFailures int
	needsPersonFailures int
	definitiveError     bool
	definitiveRemedy    Remedy
	errorReason         ReasonCode
	metrics             []Metric
	updatedAt           time.Time
}

func (e *componentEntry) snapshot() ComponentSnapshot {
	snap := ComponentSnapshot{
		ID:                  e.id,
		Required:            e.required,
		ConsecutiveFailures: e.consecutiveFailures,
		Metrics:             slices.Clone(e.metrics),
		UpdatedAt:           e.updatedAt,
	}

	inError := e.definitiveError || e.consecutiveFailures >= FailureThreshold
	switch {
	case inError:
		snap.State = StateError
		snap.ReasonCode = sanitizeReason(e.errorReason)
		if e.definitiveError && e.definitiveRemedy == RemedyNeedsPerson {
			snap.Remedy = RemedyNeedsPerson
		} else if e.needsPersonFailures >= FailureThreshold {
			snap.Remedy = RemedyNeedsPerson
		} else if e.definitiveError && e.definitiveRemedy != RemedyNone {
			snap.Remedy = e.definitiveRemedy
		} else {
			snap.Remedy = RemedyRestartMayFix
		}
	case e.ownerPaused:
		snap.State = StatePaused
		snap.Remedy = RemedyNone
		snap.ReasonCode = sanitizePauseReason(e.pauseReason)
	case e.degraded:
		snap.State = StateDegraded
		snap.Remedy = e.degradedRemedy
		if snap.Remedy == RemedyNone || snap.Remedy == "" {
			snap.Remedy = RemedyRestartMayFix
		}
		snap.ReasonCode = sanitizeReason(e.degradedReason)
	case e.hasSucceeded:
		snap.State = StateReady
		snap.Remedy = RemedyNone
		snap.ReasonCode = ReasonOK
	default:
		snap.State = StateStarting
		snap.Remedy = RemedyNone
		snap.ReasonCode = ReasonStarting
	}
	snap.Summary = ReasonSummary(snap.ReasonCode)
	return snap
}

// Tracker owns the live in-memory health table for one orchestrator instance.
type Tracker struct {
	mu      sync.RWMutex
	entries map[ComponentID]*componentEntry
	now     func() time.Time
}

// NewTracker builds an empty health tracker using wall-clock UTC timestamps.
func NewTracker() *Tracker {
	return &Tracker{
		entries: make(map[ComponentID]*componentEntry),
		now:     func() time.Time { return time.Now().UTC() },
	}
}

// NewTrackerWithClock builds a tracker with a deterministic clock for tests.
func NewTrackerWithClock(now func() time.Time) *Tracker {
	if now == nil {
		return NewTracker()
	}
	return &Tracker{
		entries: make(map[ComponentID]*componentEntry),
		now:     now,
	}
}

// Claim registers the sole Writer for component id. A second claim for the
// same id returns ErrComponentAlreadyClaimed; a mismatched owner returns
// ErrWrongOwner.
func (t *Tracker) Claim(id ComponentID, owner Owner, opts ComponentOptions) (*Writer, error) {
	wantOwner, ok := expectedOwner(id)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrInvalidComponentID, id)
	}
	if owner != wantOwner {
		return nil, fmt.Errorf("%w: %s belongs to %s, not %s", ErrWrongOwner, id, wantOwner, owner)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, exists := t.entries[id]; exists {
		return nil, fmt.Errorf("%w: %s", ErrComponentAlreadyClaimed, id)
	}
	entry := &componentEntry{
		id:        id,
		owner:     owner,
		required:  opts.Required,
		updatedAt: t.now(),
	}
	t.entries[id] = entry
	return &Writer{tracker: t, entry: entry}, nil
}

// Snapshot returns a deterministic, immutable health report for all claimed
// components.
func (t *Tracker) Snapshot() Snapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()

	checkedAt := t.now()
	components := make([]ComponentSnapshot, 0, len(t.entries))
	seen := make(map[ComponentID]struct{}, len(t.entries))
	for _, id := range fixedComponentOrder {
		if entry, ok := t.entries[id]; ok {
			components = append(components, entry.snapshot())
			seen[id] = struct{}{}
		}
	}
	var dynamicIDs []ComponentID
	for id := range t.entries {
		if _, ok := seen[id]; !ok {
			dynamicIDs = append(dynamicIDs, id)
		}
	}
	sort.Slice(dynamicIDs, func(i, j int) bool { return dynamicIDs[i] < dynamicIDs[j] })
	for _, id := range dynamicIDs {
		components = append(components, t.entries[id].snapshot())
	}

	ok := true
	hasRequiredError := false
	hasRequiredDegraded := false
	hasRequiredStarting := false
	hasOptionalProblem := false
	for _, comp := range components {
		switch comp.State {
		case StateError:
			if comp.Required {
				hasRequiredError = true
				ok = false
			} else {
				hasOptionalProblem = true
			}
		case StateDegraded:
			if comp.Required {
				hasRequiredDegraded = true
				ok = false
			} else {
				hasOptionalProblem = true
			}
		case StateStarting:
			if comp.Required {
				hasRequiredStarting = true
			}
		}
	}

	readiness := ReadinessReady
	switch {
	case hasRequiredError:
		readiness = ReadinessUnhealthy
	case hasRequiredDegraded || hasOptionalProblem:
		readiness = ReadinessDegraded
	case hasRequiredStarting:
		readiness = ReadinessStarting
	}

	return Snapshot{
		OK:         ok,
		Readiness:  readiness,
		Components: components,
		CheckedAt:  checkedAt,
	}
}

// Writer is the exclusive handle through which one owning package mutates its
// claimed component's health.
type Writer struct {
	tracker *Tracker
	entry   *componentEntry
}

// ID returns the component id owned by this writer.
func (w *Writer) ID() ComponentID {
	if w == nil || w.entry == nil {
		return ""
	}
	return w.entry.id
}

// RecordSuccess clears any active failure streak, error, or degradation for
// this component and marks it ready (or paused if an owner pause is active).
func (w *Writer) RecordSuccess(metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	e.hasSucceeded = true
	e.degraded = false
	e.degradedReason = ""
	e.degradedRemedy = RemedyNone
	e.consecutiveFailures = 0
	e.needsPersonFailures = 0
	e.definitiveError = false
	e.definitiveRemedy = RemedyNone
	e.errorReason = ""
	e.metrics = sanitizeMetrics(metrics)
	e.updatedAt = w.tracker.now()
}

// MarkReadyIfStarting transitions a clean starting component to ready without
// clearing any active failure streak, degradation, or error. Use this for
// indirect readiness signals (such as a worker advertising a local model) that
// must never clear a component's own recorded error.
func (w *Writer) MarkReadyIfStarting(metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	if e.hasSucceeded || e.degraded || e.definitiveError || e.consecutiveFailures > 0 {
		return
	}
	e.hasSucceeded = true
	e.metrics = sanitizeMetrics(metrics)
	e.updatedAt = w.tracker.now()
}

// RecordFailure records a failure for this component according to class.
// Non-definitive failures transition to StateError only after FailureThreshold
// consecutive failures; definitive failures transition immediately.
func (w *Writer) RecordFailure(class FailureClass, reason ReasonCode, metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	safeReason := sanitizeReason(reason)
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	e.consecutiveFailures++
	switch class {
	case FailureNeedsPersonAfterThreshold:
		e.needsPersonFailures++
	case FailureDefinitiveNeedsPerson:
		e.needsPersonFailures++
		e.definitiveError = true
		e.definitiveRemedy = RemedyNeedsPerson
	case FailureDefinitiveRestart:
		e.definitiveError = true
		if e.definitiveRemedy != RemedyNeedsPerson {
			e.definitiveRemedy = RemedyRestartMayFix
		}
	}
	// Preserve a definitive needs-person reason against a later transient error
	// so a root auth/redirect cause is never overwritten before recovery.
	if !e.definitiveError || e.definitiveRemedy != RemedyNeedsPerson || class != FailureTransient {
		e.errorReason = safeReason
	}
	e.metrics = sanitizeMetrics(metrics)
	e.updatedAt = w.tracker.now()
}

// SetDegraded marks the component as degraded with an explicit remedy. It
// never downgrades an active StateError.
func (w *Writer) SetDegraded(reason ReasonCode, remedy Remedy, metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	safeReason := sanitizeReason(reason)
	if remedy != RemedyNeedsPerson {
		remedy = RemedyRestartMayFix
	}
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	e.degraded = true
	e.degradedReason = safeReason
	e.degradedRemedy = remedy
	e.metrics = sanitizeMetrics(metrics)
	e.updatedAt = w.tracker.now()
}

// ClearDegraded removes an explicit degraded flag without clearing any active
// error or failure streak.
func (w *Writer) ClearDegraded(metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	e.degraded = false
	e.degradedReason = ""
	e.degradedRemedy = RemedyNone
	if len(metrics) > 0 {
		e.metrics = sanitizeMetrics(metrics)
	}
	e.updatedAt = w.tracker.now()
}

// SetPaused records an owner-initiated pause (quiet switch or component
// disabled). It accepts only owner-act reason codes and never masks or clears
// an active StateError.
func (w *Writer) SetPaused(paused bool, reason ReasonCode, metrics ...Metric) {
	if w == nil || w.tracker == nil || w.entry == nil {
		return
	}
	w.tracker.mu.Lock()
	defer w.tracker.mu.Unlock()
	e := w.entry
	e.ownerPaused = paused
	if paused {
		e.pauseReason = sanitizePauseReason(reason)
	} else {
		e.pauseReason = ""
	}
	if len(metrics) > 0 {
		e.metrics = sanitizeMetrics(metrics)
	}
	e.updatedAt = w.tracker.now()
}
