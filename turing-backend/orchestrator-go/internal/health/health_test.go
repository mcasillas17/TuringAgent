package health

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func findComponent(t *testing.T, snap Snapshot, id ComponentID) ComponentSnapshot {
	t.Helper()
	for _, comp := range snap.Components {
		if comp.ID == id {
			return comp
		}
	}
	t.Fatalf("component %q not found in snapshot %+v", id, snap.Components)
	return ComponentSnapshot{}
}

func TestSecondClaimForSameComponentFails(t *testing.T) {
	tracker := NewTracker()
	if _, err := tracker.Claim(ComponentDatabase, OwnerRepository, ComponentOptions{Required: true}); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if _, err := tracker.Claim(ComponentDatabase, OwnerRepository, ComponentOptions{Required: true}); !errors.Is(err, ErrComponentAlreadyClaimed) {
		t.Fatalf("second claim err = %v, want ErrComponentAlreadyClaimed", err)
	}
	if _, err := tracker.Claim(ComponentWorker, OwnerRepository, ComponentOptions{Required: true}); !errors.Is(err, ErrWrongOwner) {
		t.Fatalf("wrong owner err = %v, want ErrWrongOwner", err)
	}
	if _, err := tracker.Claim(ComponentID("bogus"), OwnerRepository, ComponentOptions{}); !errors.Is(err, ErrInvalidComponentID) {
		t.Fatalf("invalid id err = %v, want ErrInvalidComponentID", err)
	}
}

func TestTwoFailuresStayReadyAndThirdIsError(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	tracker := NewTrackerWithClock(func() time.Time { return now })
	db, err := tracker.Claim(ComponentDatabase, OwnerRepository, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	db.RecordSuccess()

	db.RecordFailure(FailureTransient, ReasonDatabaseUnavailable)
	got := findComponent(t, tracker.Snapshot(), ComponentDatabase)
	if got.State != StateReady || got.Remedy != RemedyNone || got.ConsecutiveFailures != 1 {
		t.Fatalf("after 1 failure = %+v, want ready with streak 1", got)
	}

	db.RecordFailure(FailureTransient, ReasonDatabaseUnavailable)
	got = findComponent(t, tracker.Snapshot(), ComponentDatabase)
	if got.State != StateReady || got.Remedy != RemedyNone || got.ConsecutiveFailures != 2 {
		t.Fatalf("after 2 failures = %+v, want ready with streak 2", got)
	}

	db.RecordFailure(FailureTransient, ReasonDatabaseUnavailable)
	snap := tracker.Snapshot()
	got = findComponent(t, snap, ComponentDatabase)
	if got.State != StateError || got.Remedy != RemedyRestartMayFix || got.ReasonCode != ReasonDatabaseUnavailable || got.ConsecutiveFailures != 3 {
		t.Fatalf("after 3 failures = %+v, want error restart_may_fix", got)
	}
	if snap.OK || snap.Readiness != ReadinessUnhealthy {
		t.Fatalf("overall snapshot = ok:%v readiness:%s, want ok:false unhealthy", snap.OK, snap.Readiness)
	}

	db.RecordSuccess()
	snap = tracker.Snapshot()
	got = findComponent(t, snap, ComponentDatabase)
	if got.State != StateReady || got.Remedy != RemedyNone || got.ConsecutiveFailures != 0 || !snap.OK || snap.Readiness != ReadinessReady {
		t.Fatalf("after own success = comp:%+v snap:ok=%v readiness=%s", got, snap.OK, snap.Readiness)
	}
}

func TestAnotherComponentsSuccessClearsNothing(t *testing.T) {
	tracker := NewTracker()
	db, err := tracker.Claim(ComponentDatabase, OwnerRepository, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := tracker.Claim(ComponentWorker, OwnerRuntime, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	db.RecordSuccess()
	for i := 0; i < FailureThreshold; i++ {
		db.RecordFailure(FailureTransient, ReasonDatabaseUnavailable)
	}

	worker.RecordSuccess(Metric{Key: MetricConnectedWorkers, Value: 1})

	gotDB := findComponent(t, tracker.Snapshot(), ComponentDatabase)
	if gotDB.State != StateError || gotDB.ConsecutiveFailures != FailureThreshold {
		t.Fatalf("database cleared by another component's success: %+v", gotDB)
	}
}

func TestMarkReadyIfStartingNeverClearsExistingError(t *testing.T) {
	tracker := NewTracker()
	engine, err := tracker.Claim(ComponentLocalEngine, OwnerRuntime, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	engine.RecordFailure(FailureDefinitiveNeedsPerson, ReasonAuthFailed, Metric{Key: MetricHTTPStatus, Value: 401})
	engine.MarkReadyIfStarting()

	got := findComponent(t, tracker.Snapshot(), ComponentLocalEngine)
	if got.State != StateError || got.Remedy != RemedyNeedsPerson || got.ReasonCode != ReasonAuthFailed {
		t.Fatalf("MarkReadyIfStarting cleared existing error: %+v", got)
	}

	// Clean starting component transitions cleanly.
	worker, err := tracker.Claim(ComponentWorker, OwnerRuntime, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	worker.MarkReadyIfStarting(Metric{Key: MetricConnectedWorkers, Value: 1})
	gotWorker := findComponent(t, tracker.Snapshot(), ComponentWorker)
	if gotWorker.State != StateReady {
		t.Fatalf("clean starting component = %+v, want ready", gotWorker)
	}
}

func TestWatchDefinitive401AndRedirectSurfaceImmediatelyWithNeedsPerson(t *testing.T) {
	tracker := NewTracker()
	watch401ID, err := WatchComponentID("github-auth")
	if err != nil {
		t.Fatal(err)
	}
	watch401, err := tracker.Claim(watch401ID, OwnerWatches, ComponentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	watch401.RecordSuccess()
	watch401.RecordFailure(FailureDefinitiveNeedsPerson, ReasonAuthFailed, Metric{Key: MetricHTTPStatus, Value: 401})

	got401 := findComponent(t, tracker.Snapshot(), watch401ID)
	if got401.State != StateError || got401.Remedy != RemedyNeedsPerson || got401.ReasonCode != ReasonAuthFailed {
		t.Fatalf("first 401 = %+v, want immediate error needs_person", got401)
	}

	watch301ID, err := WatchComponentID("github-redirect")
	if err != nil {
		t.Fatal(err)
	}
	watch301, err := tracker.Claim(watch301ID, OwnerWatches, ComponentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	watch301.RecordSuccess()
	watch301.RecordFailure(FailureDefinitiveNeedsPerson, ReasonUnexpectedRedirect, Metric{Key: MetricHTTPStatus, Value: 301})

	got301 := findComponent(t, tracker.Snapshot(), watch301ID)
	if got301.State != StateError || got301.Remedy != RemedyNeedsPerson || got301.ReasonCode != ReasonUnexpectedRedirect {
		t.Fatalf("301 stream redirect = %+v, want immediate error needs_person unexpected_redirect", got301)
	}
}

func TestWatch404ThresholdAndAlternatingFailureClasses(t *testing.T) {
	tracker := NewTracker()
	watch404ID, err := WatchComponentID("github-404")
	if err != nil {
		t.Fatal(err)
	}
	w404, err := tracker.Claim(watch404ID, OwnerWatches, ComponentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	w404.RecordSuccess()
	w404.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	w404.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	if got := findComponent(t, tracker.Snapshot(), watch404ID); got.State != StateReady {
		t.Fatalf("2x 404 = %+v, want ready", got)
	}
	w404.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	if got := findComponent(t, tracker.Snapshot(), watch404ID); got.State != StateError || got.Remedy != RemedyNeedsPerson {
		t.Fatalf("3x 404 = %+v, want error needs_person", got)
	}

	// F19 round-17 acceptance: 404, timeout, 404 -> error without needs_person;
	// after another timeout and a third 404 -> adds needs_person.
	mixedID, err := WatchComponentID("github-mixed")
	if err != nil {
		t.Fatal(err)
	}
	mixed, err := tracker.Claim(mixedID, OwnerWatches, ComponentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	mixed.RecordSuccess()
	mixed.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	mixed.RecordFailure(FailureTransient, ReasonSourceTransientFailure)
	if got := findComponent(t, tracker.Snapshot(), mixedID); got.State != StateReady {
		t.Fatalf("404 + timeout = %+v, want ready", got)
	}
	mixed.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	if got := findComponent(t, tracker.Snapshot(), mixedID); got.State != StateError || got.Remedy != RemedyRestartMayFix {
		t.Fatalf("404 + timeout + 404 = %+v, want error restart_may_fix (not needs_person)", got)
	}
	mixed.RecordFailure(FailureTransient, ReasonSourceTransientFailure)
	if got := findComponent(t, tracker.Snapshot(), mixedID); got.State != StateError || got.Remedy != RemedyRestartMayFix {
		t.Fatalf("404 + timeout + 404 + timeout = %+v, want error restart_may_fix", got)
	}
	mixed.RecordFailure(FailureNeedsPersonAfterThreshold, ReasonSourceNotFound, Metric{Key: MetricHTTPStatus, Value: 404})
	if got := findComponent(t, tracker.Snapshot(), mixedID); got.State != StateError || got.Remedy != RemedyNeedsPerson {
		t.Fatalf("third 404 after timeouts = %+v, want error needs_person", got)
	}
}

func TestPausedIsOwnerActOnlyAndNeverMasksErrorEvenWhileQuiet(t *testing.T) {
	tracker := NewTracker()
	watchID, err := WatchComponentID("github-quiet")
	if err != nil {
		t.Fatal(err)
	}
	watch, err := tracker.Claim(watchID, OwnerWatches, ComponentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	watch.RecordSuccess()
	watch.SetPaused(true, ReasonOwnerQuiet)
	if got := findComponent(t, tracker.Snapshot(), watchID); got.State != StatePaused || got.ReasonCode != ReasonOwnerQuiet || got.Remedy != RemedyNone {
		t.Fatalf("quiet healthy watch = %+v, want paused owner_quiet", got)
	}

	// A 401 while quiet is on must surface error with needs_person, never paused.
	watch.RecordFailure(FailureDefinitiveNeedsPerson, ReasonAuthFailed, Metric{Key: MetricHTTPStatus, Value: 401})
	if got := findComponent(t, tracker.Snapshot(), watchID); got.State != StateError || got.Remedy != RemedyNeedsPerson || got.ReasonCode != ReasonAuthFailed {
		t.Fatalf("401 while quiet = %+v, want error needs_person (never paused)", got)
	}

	// Re-asserting quiet still never masks the error.
	watch.SetPaused(true, ReasonOwnerQuiet)
	if got := findComponent(t, tracker.Snapshot(), watchID); got.State != StateError || got.Remedy != RemedyNeedsPerson {
		t.Fatalf("quiet re-asserted over 401 = %+v, want error needs_person", got)
	}

	// Only its own success clears the error; if still quiet, it returns to paused.
	watch.RecordSuccess()
	if got := findComponent(t, tracker.Snapshot(), watchID); got.State != StatePaused || got.ReasonCode != ReasonOwnerQuiet || got.Remedy != RemedyNone {
		t.Fatalf("after own success while quiet = %+v, want paused owner_quiet", got)
	}

	// Passing an incident code to SetPaused fails closed to owner_disabled.
	watch.SetPaused(true, ReasonAuthFailed)
	if got := findComponent(t, tracker.Snapshot(), watchID); got.State != StatePaused || got.ReasonCode != ReasonOwnerDisabled {
		t.Fatalf("incident code in SetPaused = %+v, want sanitized owner_disabled", got)
	}
}

func TestPeerTextSentinelNeverAppearsInAnyDetail(t *testing.T) {
	const sentinel = "PEER_SECRET_RAW_ERROR_SENTINEL_98765"
	tracker := NewTracker()
	engine, err := tracker.Claim(ComponentLocalEngine, OwnerRuntime, ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	engine.RecordFailure(
		FailureDefinitiveNeedsPerson,
		ReasonCode(sentinel),
		Metric{Key: MetricKey(sentinel), Value: 401},
		Metric{Key: MetricHTTPStatus, Value: 401},
	)

	got := findComponent(t, tracker.Snapshot(), ComponentLocalEngine)
	if strings.Contains(string(got.ReasonCode), sentinel) || strings.Contains(got.Summary, sentinel) {
		t.Fatalf("peer sentinel leaked into reason/summary: %+v", got)
	}
	if got.ReasonCode != ReasonUnknownFailure {
		t.Fatalf("unrecognized reason code = %q, want %q", got.ReasonCode, ReasonUnknownFailure)
	}
	for _, metric := range got.Metrics {
		if strings.Contains(string(metric.Key), sentinel) {
			t.Fatalf("peer sentinel leaked into metric key: %+v", metric)
		}
	}
	if len(got.Metrics) != 1 || got.Metrics[0].Key != MetricHTTPStatus || got.Metrics[0].Value != 401 {
		t.Fatalf("sanitized metrics = %+v, want only http_status=401", got.Metrics)
	}
}

func TestOverallReadinessDegradesForUnavailableRequiredDependencies(t *testing.T) {
	tracker := NewTracker()
	db, _ := tracker.Claim(ComponentDatabase, OwnerRepository, ComponentOptions{Required: true})
	worker, _ := tracker.Claim(ComponentWorker, OwnerRuntime, ComponentOptions{Required: true})
	files, _ := tracker.Claim(ComponentMCPFiles, OwnerMCPRegistry, ComponentOptions{Required: true})
	sched, _ := tracker.Claim(ComponentScheduler, OwnerAutomations, ComponentOptions{Required: false})

	// Database ready, worker/files still starting -> starting (ok: true).
	db.RecordSuccess()
	sched.SetPaused(true, ReasonOwnerQuiet)
	if snap := tracker.Snapshot(); !snap.OK || snap.Readiness != ReadinessStarting {
		t.Fatalf("starting snapshot = ok:%v readiness:%s, want ok:true starting", snap.OK, snap.Readiness)
	}

	// Owner-paused required component (files disabled) + worker ready -> ready (ok: true).
	worker.RecordSuccess()
	files.SetPaused(true, ReasonOwnerDisabled)
	if snap := tracker.Snapshot(); !snap.OK || snap.Readiness != ReadinessReady {
		t.Fatalf("ready with owner-paused files = ok:%v readiness:%s, want ok:true ready", snap.OK, snap.Readiness)
	}

	// Required component degraded (worker disconnected) -> degraded (ok: false).
	worker.SetDegraded(ReasonNoConnectedWorker, RemedyRestartMayFix)
	if snap := tracker.Snapshot(); snap.OK || snap.Readiness != ReadinessDegraded {
		t.Fatalf("required degraded = ok:%v readiness:%s, want ok:false degraded", snap.OK, snap.Readiness)
	}

	// Worker recovers, optional scheduler errors -> degraded (ok: true).
	worker.RecordSuccess()
	for i := 0; i < FailureThreshold; i++ {
		sched.RecordFailure(FailureTransient, ReasonSchedulerTickFailed)
	}
	if snap := tracker.Snapshot(); !snap.OK || snap.Readiness != ReadinessDegraded {
		t.Fatalf("optional error = ok:%v readiness:%s, want ok:true degraded", snap.OK, snap.Readiness)
	}

	// Required database definitive close -> unhealthy (ok: false).
	db.RecordFailure(FailureDefinitiveRestart, ReasonDatabaseClosed)
	if snap := tracker.Snapshot(); snap.OK || snap.Readiness != ReadinessUnhealthy {
		t.Fatalf("required error = ok:%v readiness:%s, want ok:false unhealthy", snap.OK, snap.Readiness)
	}
}
