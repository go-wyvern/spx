//go:build js && wasm

package coroutine

import (
	"slices"
	"testing"
	"time"

	"github.com/goplus/spx/v4/internal/core/clock"
)

func TestInlineLoopRoundsUntilRedraw(t *testing.T) {
	s := New(nil)
	clock.Start()
	t.Cleanup(func() { s.RunAfterStop(nil) })

	var rounds []uint64
	th := s.Create(nil, func(me Thread) {
		s.WaitYield(me)
		for range 3 {
			rounds = append(rounds, s.ScriptRound())
			s.YieldLoopFor(me)
		}
		rounds = append(rounds, s.ScriptRound())
		s.RequestRedraw()
		s.YieldLoopFor(me)
		rounds = append(rounds, s.ScriptRound())
	})
	s.JoinFirstSlice(th)
	stats, state := s.beginUpdate()
	state.workDeadline = time.Now().Add(time.Hour)
	s.runUpdateLoop(&stats, &state)
	if !slices.Equal(rounds, []uint64{0, 1, 2, 3}) {
		t.Fatalf("rounds before redraw = %v", rounds)
	}
	// Only the initial wait and the redraw should have reached the queue.
	if stats.JobCount != 2 || stats.DeferredCount != 1 {
		t.Fatalf("unexpected wait jobs: %+v", stats)
	}
	clock.Update(1.0/30, 30)
	s.Update()
	if !slices.Equal(rounds, []uint64{0, 1, 2, 3, 3}) {
		t.Fatalf("rounds after redraw = %v", rounds)
	}
}

func TestInlineLoopRequiresIdleScheduler(t *testing.T) {
	for _, test := range []struct {
		name  string
		block func(*Scheduler, Thread)
	}{
		{"outside update", func(s *Scheduler, _ Thread) { s.waitingUpdate = nil }},
		{"different frame", func(s *Scheduler, _ Thread) { s.waitingUpdate.frame++ }},
		{"out of time", func(s *Scheduler, _ Thread) { s.waitingUpdate.workDeadline = time.Time{} }},
		{"first yield", func(_ *Scheduler, me Thread) { me.firstSlice = newCompletion() }},
		{"canceled", func(_ *Scheduler, me Thread) { me.Cancel() }},
		{"stop on yield", func(_ *Scheduler, me Thread) { me.stopAtNextYield.Store(true) }},
		{"worker", func(s *Scheduler, _ Thread) { s.workerCount++ }},
		{"batch", func(s *Scheduler, _ Thread) { s.waitBatch.active = true }},
		{"pending", func(s *Scheduler, _ Thread) { s.pendingExecution[s.newThread(nil)] = struct{}{} }},
		{"wait", func(s *Scheduler, _ Thread) { s.currentJobs.pushBack(&waitJob{kind: waitYield}) }},
		{"passive", func(s *Scheduler, _ Thread) { s.roundJobs.pushBack(&waitJob{kind: waitNextRound}) }},
		{"engine", func(s *Scheduler, _ Thread) { s.mainCalls = []*mainThreadCall{{}} }},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := New(nil)
			me := s.newThread(nil)
			me.firstSlice.complete()
			s.selectedThread = me
			s.pendingExecution[me] = struct{}{}
			s.waitingUpdate = &updateState{workDeadline: time.Now().Add(time.Hour)}
			test.block(s, me)
			s.schedulerMu.Lock()
			defer s.schedulerMu.Unlock()
			if s.continueLoopLocked(me, 0) || s.ScriptRound() != 0 {
				t.Fatal("admitted a round without returning to Update")
			}
		})
	}
}
