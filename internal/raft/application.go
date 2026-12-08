package raft

import (
	"bytes"
	"context"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/diagnostics"
	"sync"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/committed"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

var ErrResultExpired = errors.New("raft: applied result outside bounded retention")
var ErrSuperseded = errors.New("raft: applied entry differs from local receipt")

type AppliedResult struct {
	Index, Term uint64
	Result      statemachine.Result
}
type applyTicket struct {
	future      *applier.Future
	epoch, term uint64
}
type applyCompletion struct {
	outcome     applier.Outcome
	epoch, term uint64
	err         error
}
type applicationRuntime struct {
	version       uint64
	applier       *applier.Applier
	tickets       chan applyTicket
	completions   chan applyCompletion
	done          chan struct{}
	collecting    bool
	inflight      int // service owner only
	mu            sync.Mutex
	results       [64]AppliedResult
	resultIndices [64]uint64
	last          uint64
	failure       error
	closed        bool
	changed       chan struct{}
}

func (x *Service) initApplication(opt Options) error {
	if !opt.Commit {
		return nil
	}
	if opt.Reads {
		if err := x.core.EnableLoggedReads(); err != nil {
			return err
		}
	}
	if err := x.core.enableCommit(opt.SnapshotRecovery); err != nil {
		return err
	}
	for _, e := range x.core.entries {
		if _, err := x.project(e); err != nil {
			return err
		}
	}
	capacity := opt.ApplyCapacity
	if capacity == 0 {
		capacity = 64
	}
	if capacity < 1 || capacity > 64 {
		return ErrInput
	}
	if opt.SnapshotRecovery {
		source, ok := x.storage.(interface{ SnapshotImage() []byte })
		if !ok {
			return ErrInput
		}
		var recovered snapshot.CombinedRecovery
		var err error
		if x.execution != nil {
			recovered, err = snapshot.RecoverCommittedObserved(context.Background(), x.cfg, source.SnapshotImage(), x.storage.State(), capacity, x.executionRecovery)
		} else {
			recovered, err = snapshot.RecoverCommitted(context.Background(), x.cfg, source.SnapshotImage(), x.storage.State(), capacity)
		}
		if err != nil {
			return err
		}
		if recovered.Snapshot.Index != x.core.baseIndex || recovered.Snapshot.Term != x.core.baseTerm || recovered.LastApplied != x.core.state.CommitIndex {
			return ErrInput
		}
		a, err := applier.New(diagnosticMachine{x.executionWrap(recovered.Machine, recovered.LastApplied), x.diagnostic}, applier.Config{Capacity: capacity, InitialIndex: recovered.LastApplied})
		if err != nil {
			return err
		}
		x.application = &applicationRuntime{applier: a, tickets: make(chan applyTicket, 64), completions: make(chan applyCompletion, 64), done: make(chan struct{}), changed: make(chan struct{}), last: recovered.LastApplied}
		// Every index below C was actually completed by the isolated recovery
		// worker. Reconstruct core cursors in order; leave old result ring empty.
		for _, e := range x.core.entries {
			if e.Index > recovered.LastApplied {
				break
			}
			if err = x.core.Scheduled(e.Index); err == nil {
				err = x.core.Applied(1, e.Index, nil)
			}
			if err != nil {
				_ = a.Shutdown(context.Background())
				return err
			}
		}
		return nil
	}
	var machine applier.Machine = statemachine.New()
	if opt.MachineFactory != nil {
		machine = opt.MachineFactory()
		if machine == nil {
			return ErrInput
		}
	}
	if opt.Sessions {
		machine = committed.NewSessions(machine)
	}
	machine = diagnosticMachine{machine, x.diagnostic}
	a, err := applier.New(committed.Wrap(machine), applier.Config{Capacity: capacity})
	if err != nil {
		return err
	}
	app := &applicationRuntime{applier: a, tickets: make(chan applyTicket, 64), completions: make(chan applyCompletion, 64), done: make(chan struct{}), changed: make(chan struct{})}
	x.application = app
	// Replay uses a brand-new machine before timers/listeners; never apply the
	// uncommitted suffix or layer replay onto a previously mutated instance.
	for index := uint64(1); index <= x.core.state.CommitIndex; index++ {
		entry := x.core.entry(index)
		command, err := x.project(entry)
		if err != nil {
			_ = a.Shutdown(context.Background())
			return err
		}
		f, err := a.TrySubmit(applier.Entry{Index: index, Command: command})
		if err != nil {
			_ = a.Shutdown(context.Background())
			return err
		}
		if err = x.core.Scheduled(index); err != nil {
			_ = a.Shutdown(context.Background())
			return err
		}
		outcome, err := f.Wait(context.Background())
		result, original, decodeErr := committed.DecodeSessionResult(outcome.Result, index)
		if err == nil {
			err = decodeErr
		}
		if err = x.core.Applied(1, index, err); err != nil {
			_ = a.Shutdown(context.Background())
			return err
		}
		app.recordIndex(AppliedResult{index, entry.Term, result}, original)
	}
	return nil
}
func (a *applicationRuntime) collect() {
	defer close(a.done)
	for ticket := range a.tickets {
		outcome, err := ticket.future.Wait(context.Background())
		a.completions <- applyCompletion{outcome, ticket.epoch, ticket.term, err}
	}
}
func (a *applicationRuntime) record(r AppliedResult) { a.recordIndex(r, r.Index) }
func (a *applicationRuntime) recordIndex(r AppliedResult, original uint64) {
	r.Result.Value = bytes.Clone(r.Result.Value)
	a.mu.Lock()
	a.results[r.Index%64] = r
	a.resultIndices[r.Index%64] = original
	a.last = r.Index
	close(a.changed)
	a.changed = make(chan struct{})
	a.mu.Unlock()
}
func (x *Service) completionChannel() <-chan applyCompletion {
	if x.application == nil {
		return nil
	}
	return x.application.completions
}
func (x *Service) scheduleApply() error {
	a := x.application
	if a == nil || x.core.state.Failure != nil {
		return nil
	}
	for x.core.state.ScheduledApplyIndex < x.core.state.CommitIndex && a.inflight < 64 {
		index := x.core.state.ScheduledApplyIndex + 1
		entry := x.core.entry(index)
		command, err := x.project(entry)
		if err != nil {
			_, err = x.core.fail(err)
			return err
		}
		x.executionSchedule(entry)
		f, err := a.applier.TrySubmit(applier.Entry{Index: index, Command: command})
		if errors.Is(err, applier.ErrFull) {
			return nil
		}
		if err != nil {
			_, err = x.core.fail(err)
			return err
		}
		if err = x.core.Scheduled(index); err != nil {
			_, err = x.core.fail(err)
			return err
		}
		a.inflight++
		a.tickets <- applyTicket{f, x.core.state.ApplyEpoch, entry.Term}
	}
	return nil
}
func (x *Service) applyCompleted(c applyCompletion) {
	a := x.application
	if c.epoch != x.core.state.ApplyEpoch {
		return
	}
	a.inflight--
	if x.core.state.Failure == nil {
		result, original, decodeErr := committed.DecodeSessionResult(c.outcome.Result, c.outcome.Index)
		if c.err == nil {
			c.err = decodeErr
		}
		if err := x.core.Applied(c.epoch, c.outcome.Index, c.err); err == nil {
			// Publish progress before notifying result waiters. Diagnostics may
			// run between these events without exposing an older applied cursor.
			x.publish()
			x.diagnostic.Inc("applied")
			if original < c.outcome.Index {
				x.diagnostic.Inc("dedup_hits")
			}
			x.diagnostic.Log(diagnostics.Record{Event: diagnostics.Applied, Term: c.term, Index: c.outcome.Index, Commit: x.core.Status().CommitIndex, Applied: c.outcome.Index, Code: string(result.Code)})
			a.recordIndex(AppliedResult{c.outcome.Index, c.term, result}, original)
		}
	}
	x.published.Store(x.core.Status())
}
func (x *Service) finishApplication() {
	a := x.application
	if a == nil {
		return
	}
	if a.collecting {
		for x.core.state.Failure == nil && x.core.state.LastApplied < x.core.state.CommitIndex {
			if err := x.scheduleApply(); err != nil {
				break
			}
			if a.inflight == 0 {
				_, _ = x.core.fail(ErrInput)
				break
			}
			x.applyCompleted(<-a.completions)
		}
		for a.inflight > 0 {
			x.applyCompleted(<-a.completions)
		}
		close(a.tickets)
	}
	if err := a.applier.Shutdown(context.Background()); err != nil && x.core.state.Failure == nil {
		_, _ = x.core.fail(err)
	}
	if a.collecting {
		<-a.done
	}
	a.mu.Lock()
	a.closed = true
	a.failure = x.core.state.Failure
	close(a.changed)
	a.changed = make(chan struct{})
	a.mu.Unlock()
}

// WaitApplied is internal result delivery, not a client success or read API.
// Cancellation abandons the wait; it cannot revoke a committed application.
func (x *Service) WaitApplied(ctx context.Context, receipt LocalAppend) (AppliedResult, error) {
	if ctx == nil || receipt.Index == 0 || receipt.Term == 0 {
		return AppliedResult{}, ErrInput
	}
	a := x.application
	if a == nil {
		return AppliedResult{}, ErrUnsupported
	}
	a.mu.Lock()
	version := a.version
	a.mu.Unlock()
	for {
		a.mu.Lock()
		if a.version != version {
			a.mu.Unlock()
			return AppliedResult{}, ErrSuperseded
		}
		if receipt.Index <= a.last {
			r := a.results[receipt.Index%64]
			a.mu.Unlock()
			if r.Index != receipt.Index {
				return AppliedResult{}, ErrResultExpired
			}
			if r.Term != receipt.Term {
				return AppliedResult{}, ErrSuperseded
			}
			r.Result.Value = bytes.Clone(r.Result.Value)
			return r, nil
		}
		if a.closed {
			err := a.failure
			if err == nil {
				err = ErrClosed
			}
			a.mu.Unlock()
			return AppliedResult{}, err
		}
		changed := a.changed
		a.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return AppliedResult{}, ctx.Err()
		}
	}
}

func (x *Service) project(e storageformat.LogEntry) (statemachine.Command, error) {
	if x.sessions {
		return committed.ProjectWithSessions(e)
	}
	if x.core.readsEnabled {
		return committed.ProjectWithReads(e)
	}
	return committed.Project(e)
}

func (x *Service) resultIndex(r LocalAppend) (uint64, error) {
	a := x.application
	a.mu.Lock()
	defer a.mu.Unlock()
	stored := a.results[r.Index%64]
	if stored.Index != r.Index {
		return 0, ErrResultExpired
	}
	if stored.Term != r.Term {
		return 0, ErrSuperseded
	}
	return a.resultIndices[r.Index%64], nil
}

type diagnosticMachine struct {
	machine  applier.Machine
	recorder *diagnostics.Recorder
}

func (m diagnosticMachine) Apply(c statemachine.Command) statemachine.Result {
	start := time.Now()
	defer func() { m.recorder.Observe("apply", time.Since(start).Microseconds()) }()
	return m.machine.Apply(c)
}

// SnapshotMachine is used only by Capture inside the parked owner worker.
func (m diagnosticMachine) SnapshotMachine() *snapshot.Machine {
	owned, _ := m.machine.(*snapshot.Machine)
	if wrapped, ok := m.machine.(*executionMachine); ok {
		owned = wrapped.machine
	}
	return owned
}
