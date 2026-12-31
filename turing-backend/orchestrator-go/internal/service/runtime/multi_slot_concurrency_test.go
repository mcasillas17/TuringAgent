package runtime

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc"
)

// Regression test for multi-slot lock-order inversion #1: dispatchToWorker used
// to hold worker.mu across a blocking send to worker.commands, while sendCommand
// (the only goroutine draining worker.commands) needs worker.mu via
// assignmentForRun. With a saturated command buffer, that closed a lock cycle.
func TestDispatchToWorkerSurvivesSaturatedCommandBuffer(t *testing.T) {
	const workerID = "worker-dispatch-saturated"
	h := newHarnessWithDispatch(t, DispatchConfig{
		MaxConcurrentRuns:    4,
		AttendedReserveSlots: 1,
		LeaseDuration:        time.Minute,
	})
	enqueued := h.enqueueRun(t, "dispatch behind saturated buffer")

	commands := make(chan workerCommand, 2)
	connected := &worker{
		commands:      commands,
		done:          make(chan struct{}),
		capabilities:  testWorkerCapabilities(4),
		maxConcurrent: 4,
		assignments:   map[string]assignment{},
		lastHeartbeat: time.Now().UTC(),
	}
	h.service.mu.Lock()
	h.service.workers[workerID] = connected
	h.service.mu.Unlock()

	stream := &parkingCommandStream{
		ctx:    context.Background(),
		parked: make(chan struct{}, 1),
		resume: make(chan struct{}),
	}
	// First command parks the command loop inside Send; remaining slots hold
	// unheld assignments that require worker.mu (and updateMu) when drained.
	commands <- workerCommand{command: &turingv1.RuntimeCommand{
		Command: &turingv1.RuntimeCommand_WorkerAccepted{
			WorkerAccepted: &turingv1.RuntimeWorkerAccepted{WorkerId: workerID},
		},
	}}
	commands <- unheldAssignmentCommand()

	var delivered atomic.Int32
	drainDone := make(chan struct{})
	go func() {
		defer close(drainDone)
		for {
			select {
			case <-connected.done:
				return
			case queued := <-commands:
				if err := h.service.sendCommand(context.Background(), stream, queued, connected, workerID); err != nil {
					return
				}
				if queued.command.GetRunAssigned().GetRunId() == enqueued.RunID {
					delivered.Add(1)
				}
			}
		}
	}()
	t.Cleanup(func() {
		close(connected.done)
		select {
		case <-drainDone:
		case <-time.After(time.Second):
		}
	})

	select {
	case <-stream.parked:
	case <-time.After(5 * time.Second):
		t.Fatal("command loop never parked inside stream.Send")
	}
	// Refill the freed slot so commands is 100% full when DispatchPending runs.
	commands <- unheldAssignmentCommand()

	dispatchDone := make(chan error, 1)
	go func() {
		dispatchDone <- h.service.DispatchPending(context.Background())
	}()

	// Wait until dispatchToWorker has claimed the job and entered the wait on
	// worker.commands. Polling with TryLock guarantees that if dispatchToWorker
	// ever regressed to holding worker.mu while blocked, this loop fails cleanly
	// at the deadline instead of hanging until go test's package timeout.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if connected.mu.TryLock() {
			_, assigned := connected.assignments[enqueued.RunID]
			connected.mu.Unlock()
			if assigned {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("dispatchToWorker never claimed or held worker.mu while blocked on commands")
		}
		time.Sleep(time.Millisecond)
	}

	// Unpark the command loop: sendCommand takes worker.mu to drain the
	// unheld assignments and then delivers our newly dispatched run.
	close(stream.resume)

	select {
	case err := <-dispatchDone:
		if err != nil {
			t.Fatalf("DispatchPending = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("DispatchPending deadlocked against saturated command buffer")
	}

	deadline = time.Now().Add(5 * time.Second)
	for delivered.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("dispatched run was never delivered by command loop")
		}
		time.Sleep(time.Millisecond)
	}
}

// Regression test for multi-slot lock-order inversion #2: ConnectWorker's
// receive loop used to call DispatchPending while holding connectedWorker.updateMu
// (both on terminal updates and on WorkerCapabilitiesUpdated). With a full
// command buffer, DispatchPending waited for space while sendCommand waited for
// updateMu to drain the buffer.
func TestTerminalUpdateDispatchSurvivesSaturatedCommandBuffer(t *testing.T) {
	const workerID = "worker-terminal-saturated"
	h := newHarnessWithDispatch(t, DispatchConfig{
		MaxConcurrentRuns:    2,
		AttendedReserveSlots: 1,
		LeaseDuration:        time.Minute,
	})

	stream := newScriptedWorkerStream(context.Background())
	connectDone := make(chan error, 1)
	go func() {
		connectDone <- h.service.ConnectWorker(stream)
	}()

	// Register a 2-slot modern worker.
	stream.pushRecv(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            workerID,
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   2,
				RegistrationId:      "reg-terminal-saturated",
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "llama3.2",
						MaxContextTokens: 32768,
					}},
					AgentIds:            []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns:   2,
					TeamProtocolVersion: 1,
				},
			},
		},
	})
	accepted := stream.awaitCommand(t)
	if accepted.GetWorkerAccepted() == nil {
		t.Fatalf("first command = %+v, want WorkerAccepted", accepted)
	}

	// Enqueue 3 attended runs; first 2 dispatch immediately.
	r1 := h.enqueueRun(t, "run 1")
	r2 := h.enqueueRun(t, "run 2")
	r3 := h.enqueueRun(t, "run 3")
	if err := h.service.DispatchPending(context.Background()); err != nil {
		t.Fatal(err)
	}
	assigned1 := stream.awaitCommand(t).GetRunAssigned()
	assigned2 := stream.awaitCommand(t).GetRunAssigned()
	if assigned1 == nil || assigned2 == nil {
		t.Fatalf("expected 2 initial assignments, got %+v / %+v", assigned1, assigned2)
	}

	// Park stream.Send and saturate the worker's commands channel with unheld
	// assignments so the next DispatchPending MUST wait for sendCommand to drain.
	connected := h.service.registeredWorker(workerID)
	if connected == nil {
		t.Fatal("worker registration missing")
	}
	stream.parkNextSend()
	connected.commands <- workerCommand{command: &turingv1.RuntimeCommand{
		Command: &turingv1.RuntimeCommand_WorkerAccepted{
			WorkerAccepted: &turingv1.RuntimeWorkerAccepted{WorkerId: workerID},
		},
	}}
	stream.awaitParked(t)
	for len(connected.commands) < cap(connected.commands) {
		connected.commands <- unheldAssignmentCommand()
	}

	// Send RunCompleted for assigned1 while commands is completely full!
	stream.pushRecv(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                assigned1.GetRunId(),
				AssistantMessageId:   assigned1.GetAssistantMessageId(),
				Content:              "Done 1.",
				ExpectedStateVersion: assigned1.GetExpectedStateVersion(),
			},
		},
	})

	// Wait until assigned1 is durably completed (meaning the recv loop finished
	// applying the update, released updateMu, and entered DispatchPending).
	waitForRunLifecycle(t, h, assigned1.GetRunId(), "completed")

	// Unpark the command loop: because updateMu was released before
	// DispatchPending, sendCommand drains commands without deadlocking and
	// delivers r3!
	stream.resumeSend()

	var sawR3 bool
	deadline := time.Now().Add(5 * time.Second)
	for !sawR3 && time.Now().Before(deadline) {
		cmd := stream.awaitCommand(t)
		if cmd.GetRunAssigned().GetRunId() == r3.RunID {
			sawR3 = true
		}
	}
	if !sawR3 {
		t.Fatalf("r3 (%s) was never dispatched after r1 (%s) completed behind saturated buffer (r2=%s)", r3.RunID, r1.RunID, r2.RunID)
	}

	stream.closeRecv()
	select {
	case <-connectDone:
	case <-time.After(5 * time.Second):
		t.Fatal("ConnectWorker did not exit cleanly")
	}
}

// Regression test for multi-slot lock-order inversion #3:
// WorkerCapabilitiesUpdated used to call replaceWorkerCapabilities -> DispatchPending
// while holding connectedWorker.updateMu (and registryMu.RLock). With a full
// command buffer, that closed a lock cycle with sendCommand.
func TestCapabilitiesUpdateDispatchSurvivesSaturatedCommandBuffer(t *testing.T) {
	const workerID = "worker-caps-saturated"
	h := newHarnessWithDispatch(t, DispatchConfig{
		MaxConcurrentRuns:    2,
		AttendedReserveSlots: 1,
		LeaseDuration:        time.Minute,
	})

	stream := newScriptedWorkerStream(context.Background())
	connectDone := make(chan error, 1)
	go func() {
		connectDone <- h.service.ConnectWorker(stream)
	}()

	// Register initially with 1 slot, then enqueue a run requiring min concurrency 2.
	stream.pushRecv(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            workerID,
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   1,
				RegistrationId:      "reg-caps-saturated",
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "llama3.2",
						MaxContextTokens: 32768,
					}},
					AgentIds:            []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns:   1,
					TeamProtocolVersion: 1,
				},
			},
		},
	})
	if cmd := stream.awaitCommand(t); cmd.GetWorkerAccepted() == nil {
		t.Fatalf("first command = %+v, want WorkerAccepted", cmd)
	}

	// Queue a run that only becomes claimable once the worker advertises 2 slots.
	sess, err := h.repo.CreateSession(context.Background(), "Needs 2 slots")
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := h.repo.EnqueueUserMessage(context.Background(), repository.EnqueueUserMessageInput{
		SessionID:                      sess.SessionID,
		Content:                        "wait for 2 slots",
		AgentID:                        "general_assistant",
		ModelProvider:                  "ollama",
		Model:                          "llama3.2",
		MinimumWorkerMaxConcurrentRuns: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	connected := h.service.registeredWorker(workerID)
	if connected == nil {
		t.Fatal("worker registration missing")
	}
	stream.parkNextSend()
	connected.commands <- workerCommand{command: &turingv1.RuntimeCommand{
		Command: &turingv1.RuntimeCommand_WorkerAccepted{
			WorkerAccepted: &turingv1.RuntimeWorkerAccepted{WorkerId: workerID},
		},
	}}
	stream.awaitParked(t)
	for len(connected.commands) < cap(connected.commands) {
		connected.commands <- unheldAssignmentCommand()
	}

	// Send WorkerCapabilitiesUpdated raising capacity to 2 while commands is full!
	stream.pushRecv(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerCapabilitiesUpdated{
			WorkerCapabilitiesUpdated: &turingv1.RuntimeWorkerCapabilitiesUpdated{
				WorkerId:       workerID,
				RegistrationId: "reg-caps-saturated",
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "llama3.2",
						MaxContextTokens: 32768,
					}},
					AgentIds:            []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns:   2,
					TeamProtocolVersion: 1,
				},
			},
		},
	})

	// Wait until the capability update took effect (maxConcurrent == 2) and
	// updateMu was released before DispatchPending.
	deadline := time.Now().Add(5 * time.Second)
	for {
		connected.mu.Lock()
		mc := connected.maxConcurrent
		connected.mu.Unlock()
		if mc == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("WorkerCapabilitiesUpdated never applied")
		}
		time.Sleep(time.Millisecond)
	}

	// Unpark the command loop: sendCommand acquires updateMu cleanly, drains
	// the saturated buffer, and delivers the newly eligible run.
	stream.resumeSend()

	var sawWaiting bool
	deadline = time.Now().Add(5 * time.Second)
	for !sawWaiting && time.Now().Before(deadline) {
		cmd := stream.awaitCommand(t)
		if cmd.GetRunAssigned().GetRunId() == waiting.RunID {
			sawWaiting = true
		}
	}
	if !sawWaiting {
		t.Fatalf("run %s was never dispatched after WorkerCapabilitiesUpdated behind saturated buffer", waiting.RunID)
	}

	stream.closeRecv()
	select {
	case <-connectDone:
	case <-time.After(5 * time.Second):
		t.Fatal("ConnectWorker did not exit cleanly")
	}
}

// Multi-slot runtime dispatch + attended reserve test across concurrency 2, 4,
// and 8: verifies unattended automations fill only N-1 slots while an arriving
// interactive owner chat turn immediately claims the reserved Nth slot.
func TestRuntimeMultiSlotDispatchEnforcesAttendedReserve(t *testing.T) {
	for _, concurrency := range []int{2, 4, 8} {
		reserve := 1
		t.Run(fmt.Sprintf("concurrency_%d_reserve_%d", concurrency, reserve), func(t *testing.T) {
			h := newHarnessWithDispatch(t, DispatchConfig{
				MaxConcurrentRuns:    concurrency,
				AttendedReserveSlots: reserve,
				LeaseDuration:        time.Minute,
			})
			ctx := context.Background()
			workerID := fmt.Sprintf("worker-reserve-%d", concurrency)

			stream := newScriptedWorkerStream(ctx)
			connectDone := make(chan error, 1)
			go func() {
				connectDone <- h.service.ConnectWorker(stream)
			}()

			stream.pushRecv(&turingv1.RuntimeUpdate{
				Update: &turingv1.RuntimeUpdate_WorkerReady{
					WorkerReady: &turingv1.RuntimeWorkerReady{
						WorkerId:            workerID,
						AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
						MaxConcurrentRuns:   int32(concurrency),
						RegistrationId:      fmt.Sprintf("reg-%d", concurrency),
						ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
						Capabilities: &turingv1.WorkerCapabilities{
							Models: []*turingv1.ModelCapability{{
								Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
								Model:            "llama3.2",
								MaxContextTokens: 32768,
							}},
							AgentIds:            []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
							MaxConcurrentRuns:   int32(concurrency),
							TeamProtocolVersion: 1,
						},
					},
				},
			})
			if cmd := stream.awaitCommand(t); cmd.GetWorkerAccepted() == nil {
				t.Fatalf("expected WorkerAccepted, got %+v", cmd)
			}

			// Fire concurrency+2 unattended automations.
			autoRuns := make(map[string]bool, concurrency+2)
			for i := range concurrency + 2 {
				fire := h.claimAutomation(t, h.createAutomation(t, fmt.Sprintf("Auto-%d-%d", concurrency, i)))
				autoRuns[fire.RunID] = true
			}

			if err := h.service.DispatchPending(ctx); err != nil {
				t.Fatal(err)
			}

			// Exactly concurrency-reserve unattended runs should be dispatched.
			assignedAutos := make([]*turingv1.AgentJob, 0, concurrency-reserve)
			for range concurrency - reserve {
				job := stream.awaitCommand(t).GetRunAssigned()
				if job == nil || !autoRuns[job.GetRunId()] {
					t.Fatalf("expected unattended RunAssigned, got %+v", job)
				}
				assignedAutos = append(assignedAutos, job)
			}
			// No additional unattended job may be sent into the reserved slot!
			stream.assertNoCommand(t, 40*time.Millisecond)

			// Now an interactive owner chat turn arrives and claims the reserved slot immediately.
			owner := h.enqueueRun(t, "owner urgent question")
			dispatchStart := time.Now()
			if err := h.service.DispatchPending(ctx); err != nil {
				t.Fatal(err)
			}
			ownerJob := stream.awaitCommand(t).GetRunAssigned()
			attendedDispatchLatency := time.Since(dispatchStart)
			if ownerJob == nil || ownerJob.GetRunId() != owner.RunID {
				t.Fatalf("expected owner run %q in reserved slot, got %+v", owner.RunID, ownerJob)
			}
			t.Logf("runtime attended dispatch into reserved slot [concurrency=%d]: %s", concurrency, attendedDispatchLatency)

			// Complete all active runs and drain the remaining 3 queued unattended runs.
			stream.pushRecv(&turingv1.RuntimeUpdate{
				Update: &turingv1.RuntimeUpdate_RunCompleted{
					RunCompleted: &turingv1.RuntimeRunCompleted{
						RunId:                ownerJob.GetRunId(),
						AssistantMessageId:   ownerJob.GetAssistantMessageId(),
						Content:              "Answered owner.",
						ExpectedStateVersion: ownerJob.GetExpectedStateVersion(),
					},
				},
			})
			waitForRunLifecycle(t, h, ownerJob.GetRunId(), "completed")

			remainingToComplete := append([]*turingv1.AgentJob{}, assignedAutos...)
			completedAutos := 0
			for len(remainingToComplete) > 0 {
				job := remainingToComplete[0]
				remainingToComplete = remainingToComplete[1:]
				stream.pushRecv(&turingv1.RuntimeUpdate{
					Update: &turingv1.RuntimeUpdate_RunCompleted{
						RunCompleted: &turingv1.RuntimeRunCompleted{
							RunId:                job.GetRunId(),
							AssistantMessageId:   job.GetAssistantMessageId(),
							Content:              "Auto done.",
							ExpectedStateVersion: job.GetExpectedStateVersion(),
						},
					},
				})
				waitForRunLifecycle(t, h, job.GetRunId(), "completed")
				completedAutos++
				if completedAutos+len(remainingToComplete) < len(autoRuns) {
					nextJob := stream.awaitCommand(t).GetRunAssigned()
					if nextJob == nil || !autoRuns[nextJob.GetRunId()] {
						t.Fatalf("expected next unattended run, got %+v", nextJob)
					}
					remainingToComplete = append(remainingToComplete, nextJob)
				}
			}
			if completedAutos != len(autoRuns) {
				t.Fatalf("completed automations = %d, want %d", completedAutos, len(autoRuns))
			}

			stream.closeRecv()
			select {
			case <-connectDone:
			case <-time.After(5 * time.Second):
				t.Fatal("ConnectWorker did not exit cleanly")
			}
		})
	}
}

type scriptedWorkerStream struct {
	grpc.ServerStream
	ctx      context.Context
	recvCh   chan *turingv1.RuntimeUpdate
	sentCh   chan *turingv1.RuntimeCommand
	closeMu  sync.Mutex
	closed   bool
	parkMu   sync.Mutex
	parkNext bool
	parked   chan struct{}
	resume   chan struct{}
}

func newScriptedWorkerStream(ctx context.Context) *scriptedWorkerStream {
	return &scriptedWorkerStream{
		ctx:    ctx,
		recvCh: make(chan *turingv1.RuntimeUpdate, 64),
		sentCh: make(chan *turingv1.RuntimeCommand, 256),
	}
}

func (s *scriptedWorkerStream) Context() context.Context { return s.ctx }

func (s *scriptedWorkerStream) pushRecv(u *turingv1.RuntimeUpdate) {
	s.recvCh <- u
}

func (s *scriptedWorkerStream) closeRecv() {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.recvCh)
	}
}

func (s *scriptedWorkerStream) Recv() (*turingv1.RuntimeUpdate, error) {
	u, ok := <-s.recvCh
	if !ok {
		return nil, context.Canceled
	}
	return u, nil
}

func (s *scriptedWorkerStream) parkNextSend() {
	s.parkMu.Lock()
	s.parkNext = true
	s.parked = make(chan struct{})
	s.resume = make(chan struct{})
	s.parkMu.Unlock()
}

func (s *scriptedWorkerStream) awaitParked(t *testing.T) {
	t.Helper()
	s.parkMu.Lock()
	ch := s.parked
	s.parkMu.Unlock()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("stream.Send never parked")
	}
}

func (s *scriptedWorkerStream) resumeSend() {
	s.parkMu.Lock()
	ch := s.resume
	s.parkMu.Unlock()
	close(ch)
}

func (s *scriptedWorkerStream) Send(cmd *turingv1.RuntimeCommand) error {
	s.parkMu.Lock()
	shouldPark := s.parkNext
	parked := s.parked
	resume := s.resume
	if shouldPark {
		s.parkNext = false
	}
	s.parkMu.Unlock()
	if shouldPark {
		close(parked)
		<-resume
	}
	s.sentCh <- cmd
	return nil
}

func (s *scriptedWorkerStream) awaitCommand(t *testing.T) *turingv1.RuntimeCommand {
	t.Helper()
	select {
	case cmd := <-s.sentCh:
		return cmd
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for RuntimeCommand")
		return nil
	}
}

func (s *scriptedWorkerStream) assertNoCommand(t *testing.T, wait time.Duration) {
	t.Helper()
	select {
	case cmd := <-s.sentCh:
		t.Fatalf("unexpected RuntimeCommand while slot should remain reserved: %+v", cmd)
	case <-time.After(wait):
	}
}
