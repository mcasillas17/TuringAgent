package automations

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

// maxFiresPerTick bounds one pass over the due list. Without it, a database
// holding a hundred overdue automations would queue a hundred runs before the
// loop next looked at its context — including its cancellation.
const maxFiresPerTick = 20

// Dispatcher is the runtime service, narrowed to the one thing the scheduler
// needs from it: telling a worker there is work.
type Dispatcher interface {
	DispatchPending(context.Context) error
	RefreshPendingRoutingState(context.Context, string) error
	RoutableDefaultModel(string, string) string
}

// Scheduler creates the runs nobody asked for.
//
// It owns no schedule state of its own. Everything it needs is the automations
// table's next_due_at, which is why restarting the process cannot re-fire
// something that already ran, and why two of these ticking at once still
// produce one run each time: the claim advances the row inside the same
// transaction that queues the run, so the second tick's read no longer sees it
// as due.
// LifecycleGate enforces TUR-022 gate G6: scheduled automations firing while
// the database is LOCKED, MIGRATING, RETIRING, or RETIRED record a typed
// durable failure and execute nothing — never buffering or replaying work.
// AcquireScheduledAutomation holds the shared database lifecycle gate lock for
// the duration of one Tick so DetachDB/Close can never race with Tick's SQLite
// queries.
type LifecycleGate interface {
	AcquireScheduledAutomation() (release func(), allowed bool, state string, reason string)
	RecordLockedAutomationFailure(at time.Time, state, reason string) error
}

type Scheduler struct {
	repo          *repository.Repository
	bus           *events.Bus
	dispatcher    Dispatcher
	defaults      repository.AutomationRunDefaults
	healthMu      sync.Mutex
	healthWriter  *health.Writer
	quietCorrupt  bool
	enabled       bool
	lifecycleGate LifecycleGate
	// now is injectable so a test can put the clock where it needs it instead
	// of sleeping through a real interval.
	now func() time.Time
}

func NewScheduler(repo *repository.Repository, bus *events.Bus, dispatcher Dispatcher, defaults repository.AutomationRunDefaults) *Scheduler {
	return &Scheduler{repo: repo, bus: bus, dispatcher: dispatcher, defaults: defaults, enabled: true, now: time.Now}
}

// SetLifecycleGate attaches the TUR-022 database encryption lifecycle gate so
// ticks during LOCKED, MIGRATING, or RETIRING record typed durable failures
// without opening SQLite or buffering runs.
func (s *Scheduler) SetLifecycleGate(gate LifecycleGate) {
	s.healthMu.Lock()
	s.lifecycleGate = gate
	s.healthMu.Unlock()
}

// AttachHealth claims health.ComponentScheduler for the automations package.
// An owner-disabled scheduler or one held by the quiet switch reports paused
// (never masking an active error). A corrupt quiet setting is an incident that
// needs an operator to repair — never reported as paused.
func (s *Scheduler) AttachHealth(ctx context.Context, tracker *health.Tracker, enabled bool) error {
	if tracker == nil {
		return nil
	}
	writer, err := tracker.Claim(health.ComponentScheduler, health.OwnerAutomations, health.ComponentOptions{Required: false})
	if err != nil {
		return err
	}
	s.healthMu.Lock()
	s.healthWriter = writer
	s.enabled = enabled
	s.healthMu.Unlock()
	if !enabled {
		writer.SetPaused(true, health.ReasonOwnerDisabled)
		return nil
	}
	if s.repo == nil || s.repo.CurrentDB() == nil {
		// Database is LOCKED/RETIRING at startup; scheduler health will update
		// once the database opens.
		return nil
	}
	if quiet, err := s.repo.GetUnattendedQuiet(ctx); err == nil {
		s.applyQuietHealth(quiet)
		if !quiet.Unavailable {
			writer.MarkReadyIfStarting()
		}
	} else {
		writer.RecordFailure(health.FailureTransient, health.ReasonSchedulerTickFailed)
	}
	return nil
}

func (s *Scheduler) applyQuietHealth(quiet repository.UnattendedQuiet) {
	s.healthMu.Lock()
	writer := s.healthWriter
	enabled := s.enabled
	wasCorrupt := s.quietCorrupt
	if quiet.Unavailable {
		s.quietCorrupt = true
	} else {
		s.quietCorrupt = false
	}
	s.healthMu.Unlock()
	if writer == nil || !enabled {
		return
	}
	if quiet.Unavailable {
		// A corrupt quiet row is an incident, never an owner pause (F19).
		writer.SetPaused(false, "")
		writer.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonQuietSettingCorrupt)
		return
	}
	writer.SetPaused(quiet.Quiet, health.ReasonOwnerQuiet)
	if wasCorrupt {
		// Repairing the corrupt setting clears only the corrupt-setting error.
		writer.RecordSuccess()
	}
}

// RefreshQuietHealth immediately updates the scheduler's owner-pause state
// when the owner toggles or repairs the quiet switch.
func (s *Scheduler) RefreshQuietHealth(quiet bool) {
	s.applyQuietHealth(repository.UnattendedQuiet{Quiet: quiet})
}

// SetClock overrides the wall clock used by Tick, for deterministic testing.
func (s *Scheduler) SetClock(now func() time.Time) {
	if now == nil {
		s.now = time.Now
		return
	}
	s.now = now
}

// Run ticks until the context is cancelled, mirroring the recovery loop's
// shape so there is one pattern for background work in this process.
func (s *Scheduler) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.Tick(ctx); err != nil {
				log.Printf("automation tick: %v", err)
			}
		}
	}
}

// Tick works through every automation that has come due, one at a time.
//
// One at a time rather than in a batch because each claim is its own
// transaction: a failure part-way through leaves the automations that already
// fired fired, and the rest still due, which is the state a later tick can
// finish from.
//
// Not every due automation produces a run — one whose previous run is still
// going passes the occurrence by. That still counts against the per-tick
// bound, because the work of claiming it is what the bound is protecting.
func (s *Scheduler) Tick(ctx context.Context) error {
	s.healthMu.Lock()
	gate := s.lifecycleGate
	s.healthMu.Unlock()
	if gate != nil {
		release, allowed, state, reason := gate.AcquireScheduledAutomation()
		if !allowed {
			if err := gate.RecordLockedAutomationFailure(s.now().UTC(), state, reason); err != nil {
				log.Printf("record automation lock failure (%s): %v", state, err)
			}
			return nil
		}
		defer release()
	}
	quietUnavailable := false
	if s.healthWriter != nil && s.enabled {
		quiet, err := s.repo.GetUnattendedQuiet(ctx)
		if err != nil {
			if ctx.Err() == nil {
				s.healthWriter.RecordFailure(health.FailureTransient, health.ReasonSchedulerTickFailed)
			}
			return err
		}
		quietUnavailable = quiet.Unavailable
		s.applyQuietHealth(quiet)
	}
	for fired := 0; fired < maxFiresPerTick; fired++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		defaults := s.defaults
		if s.dispatcher != nil {
			defaults.Model = s.dispatcher.RoutableDefaultModel(defaults.ModelProvider, defaults.Model)
			if engineModelResolver, ok := s.dispatcher.(interface {
				RoutableDefaultModelForEngine(string, string, string) string
			}); ok {
				defaults.ResolveLocalModel = func(engineID, configured string) string {
					return engineModelResolver.RoutableDefaultModelForEngine(defaults.ModelProvider, engineID, configured)
				}
			}
		}
		fire, found, err := s.repo.ClaimDueAutomation(ctx, s.now(), defaults)
		if err != nil {
			if s.healthWriter != nil && ctx.Err() == nil {
				s.healthWriter.RecordFailure(health.FailureTransient, health.ReasonSchedulerTickFailed)
			}
			return err
		}
		if !found {
			if s.healthWriter != nil && !quietUnavailable {
				s.healthWriter.RecordSuccess()
			}
			return nil
		}
		// What the Needs-you queue lists for this automation changed: a block
		// raises a row (and writes only an audit record), a queued run takes
		// a failure's place, and an unreadable schedule disables it. An
		// occurrence passed by changes nothing.
		if s.bus != nil && (fire.Failed || fire.RunID != "" || fire.SkippedReason == repository.SkippedScheduleUnreadable) {
			s.bus.PublishAttentionChanged()
		}
		if fire.Skipped {
			// Logged rather than swallowed: an automation that keeps skipping
			// is running slower than its schedule, and the only place that is
			// currently legible is here and on its card.
			log.Printf("automation %s (%s) skipped an occurrence: %s",
				fire.Name, fire.AutomationID, fire.SkippedReason)
			continue
		}
		if fire.Failed {
			log.Printf("automation %s (%s) failed an occurrence: %s",
				fire.Name, fire.AutomationID, fire.FailureCode)
			continue
		}
		if s.bus != nil {
			if fire.SessionUpdatedEvent.EventID != "" {
				s.bus.Publish(busEvent(fire.SessionUpdatedEvent))
			}
			if fire.QueuedEvent.EventID != "" {
				s.bus.Publish(busEvent(fire.QueuedEvent))
			}
			for _, event := range fire.RoutingEvents {
				s.bus.Publish(busEvent(event))
			}
		}
		if s.dispatcher != nil {
			if err := s.dispatcher.DispatchPending(ctx); err != nil {
				// The run is queued and durable; a worker will pick it up on
				// the next dispatch either way. Reported, not fatal, so one
				// failing dispatch does not stop the remaining automations.
				log.Printf("dispatch automation run %s: %v", fire.RunID, err)
			}
			if err := s.dispatcher.RefreshPendingRoutingState(ctx, "automation enqueued"); err != nil {
				log.Printf("refresh automation routing state for run %s: %v", fire.RunID, err)
			}
		}
	}
	if s.healthWriter != nil && !quietUnavailable && ctx.Err() == nil {
		s.healthWriter.RecordSuccess()
	}
	return nil
}

func busEvent(event repository.Event) events.Event {
	runID := ""
	if event.RunID.Valid {
		runID = event.RunID.String
	}
	return events.Event{
		EventID:     event.EventID,
		SessionID:   event.SessionID,
		RunID:       runID,
		TraceID:     event.TraceID,
		Sequence:    event.Sequence,
		Type:        event.Type,
		CreatedAt:   event.CreatedAt,
		PayloadJSON: event.PayloadJSON,
	}
}
