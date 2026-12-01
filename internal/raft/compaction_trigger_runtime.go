package raft

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// CompactionTimerForTesting is one shot; no ticker drives compaction.
type CompactionTimerForTesting interface {
	C() <-chan time.Time
	Stop() bool
}
type CompactionClockForTesting interface {
	Now() uint64
	NewTimer(uint64) CompactionTimerForTesting
}

// CompactionTriggerTesting is accepted ONLY with the explicit private temporary
// v2 G capability. Zero limits select the approved 6 MiB / 2000 / 30000 ms.
// Smaller values are synthetic test parameters, never config/hash/persistent data.
type CompactionTriggerTesting struct {
	WALBytes                   int64
	AppliedEntries, CooldownMS uint64
	Clock                      CompactionClockForTesting
	// Trusted finite test seams, not faults exposed by runtime HTTP.
	Check      func(string) error
	SwitchHook func(context.Context, string) error
}
type triggerTimer struct{ *time.Timer }

func (t triggerTimer) C() <-chan time.Time { return t.Timer.C }

type triggerRealClock struct{ clock Clock }

func (c triggerRealClock) Now() uint64 { return c.clock.Now() }
func (c triggerRealClock) NewTimer(ms uint64) CompactionTimerForTesting {
	return triggerTimer{time.NewTimer(time.Duration(ms) * time.Millisecond)}
}

// The reservation and slot are owned by the serial admission, not its waiter.
type compactionStorage interface {
	CompactionAdmission() (wal.Status, error)
	ReserveCompactionForTesting() error
	ReleaseCompactionForTesting()
}

type triggerRequest struct {
	ctx     context.Context
	op, inc string
	version uint64
	reply   chan triggerResponse
}
type triggerResponse struct {
	view CompactionTriggerViewForTesting
	err  error
}
type triggerSignature struct {
	basis                 triggerBasis
	a, l, c, n, seq, term uint64
	bytes                 int64
	role                  Role
	incoming              int
	busy, failed, closed  bool
}
type compactionTriggerRuntime struct {
	opt      CompactionTriggerTesting
	machine  *triggerMachine
	clock    CompactionClockForTesting
	requests chan triggerRequest
	slot     chan struct{}
	timer    CompactionTimerForTesting
	armed    triggerWake
	last     triggerSignature
	observed bool
	serial   uint64
}

func triggerSettings(o CompactionTriggerTesting) (CompactionTriggerTesting, error) {
	if o.WALBytes == 0 {
		o.WALBytes = triggerWALBytes
	}
	if o.AppliedEntries == 0 {
		o.AppliedEntries = triggerAppliedEntries
	}
	if o.CooldownMS == 0 {
		o.CooldownMS = triggerCooldownMS
	}
	_, e := newTriggerMachine("validate", 0, o.WALBytes, o.AppliedEntries, o.CooldownMS)
	return o, e
}
func (x *Service) triggerRequestChannel() <-chan triggerRequest {
	if x.compactionTrigger == nil {
		return nil
	}
	return x.compactionTrigger.requests
}
func (x *Service) triggerWakeChannel() <-chan time.Time {
	if x.compactionTrigger == nil || x.compactionTrigger.timer == nil {
		return nil
	}
	return x.compactionTrigger.timer.C()
}
func (x *Service) triggerSyncTimer() {
	t := x.compactionTrigger
	m := t.machine
	if t.timer != nil && (!m.view.TimerArmed || m.wake != t.armed) {
		t.timer.Stop()
		t.timer = nil
	}
	if m.view.TimerArmed && t.timer == nil {
		now := t.clock.Now()
		if !m.clock(now) {
			return
		}
		if now >= m.wake.Deadline {
			w := m.wake
			s := x.triggerSample()
			if m.wakeup(w, now, s) {
				x.triggerStart()
			}
			return
		}
		t.armed = m.wake
		t.timer = t.clock.NewTimer(m.wake.Deadline - now)
	}
}
func (x *Service) triggerSignature() triggerSignature {
	st := x.core.state
	disk := x.storage.Status()
	return triggerSignature{triggerBasis{x.core.generation, st.ApplyEpoch, x.core.baseIndex}, st.LastApplied, st.ScheduledApplyIndex, st.CommitIndex, st.LastIndex, disk.Sequence, st.Term, disk.WALBytes, st.Role, x.snapshots.incoming.Bytes(), x.core.pending != nil || x.liveSwitch.active != nil || len(x.liveSwitch.slot) != 0, st.Failure != nil || disk.Failed || x.storageFailed.Load(), disk.Closed}
}
func (x *Service) triggerSample() triggerSample {
	t := x.compactionTrigger
	sig := x.triggerSignature()
	s := triggerSample{Basis: sig.basis, Applied: sig.a, Scheduled: sig.l, Committed: sig.c, Last: sig.n, Bytes: sig.bytes, Role: sig.role, Busy: sig.busy || sig.incoming != 0, Fatal: sig.failed || sig.closed}
	if len(x.liveSwitch.slot) != 0 && x.liveSwitch.active == nil {
		s.Invalid = true
		if t.machine.view.FirstError == "" {
			t.machine.view.FirstError = "trigger: occupied G slot without an owned attempt"
		}
		return s
	}
	if s.Fatal {
		return s
	}
	if t.opt.Check != nil {
		if e := t.opt.Check("admission.preflight"); e != nil {
			if errors.Is(e, wal.ErrLimit) {
				s.QuotaBlocked = true
			} else {
				s.Invalid = true
			}
			if !errors.Is(e, wal.ErrLimit) && t.machine.view.FirstError == "" {
				t.machine.view.FirstError = e.Error()
			}
			return s
		}
	}
	owned := x.storage.(compactionStorage)
	status, e := owned.CompactionAdmission()
	if e != nil {
		if errors.Is(e, wal.ErrLimit) {
			s.QuotaBlocked = true
		} else if errors.Is(e, wal.ErrFailed) || errors.Is(e, wal.ErrCorrupt) || errors.Is(e, storagefs.ErrUnsafe) {
			s.Fatal = true
		} else {
			s.Invalid = true
		}
		if !errors.Is(e, wal.ErrLimit) && t.machine.view.FirstError == "" {
			t.machine.view.FirstError = e.Error()
		}
	} else if status.Generation != sig.basis.Generation || status.Sequence != sig.seq || status.WALBytes != sig.bytes {
		s.Invalid = true
		if t.machine.view.FirstError == "" {
			switch {
			case status.Generation != sig.basis.Generation:
				t.machine.view.FirstError = "trigger: generation changed during admission sample"
			case status.Sequence != sig.seq:
				t.machine.view.FirstError = "trigger: sequence changed during admission sample"
			default:
				t.machine.view.FirstError = "trigger: WAL byte count changed during admission sample"
			}
		}
	}
	return s
}
func (x *Service) triggerBoot() {
	t := x.compactionTrigger
	if t == nil {
		return
	}
	t.clock = t.opt.Clock
	if t.clock == nil {
		t.clock = triggerRealClock{x.clock}
	}
	var id [16]byte
	_, e := rand.Read(id[:])
	if e != nil {
		_, _ = x.core.fail(e)
		return
	}
	t.machine, e = newTriggerMachine(hex.EncodeToString(id[:]), t.clock.Now(), t.opt.WALBytes, t.opt.AppliedEntries, t.opt.CooldownMS)
	if e != nil {
		_, _ = x.core.fail(e)
		return
	}
	x.triggerEvaluate()
}
func (x *Service) triggerEvaluate() {
	t := x.compactionTrigger
	if t == nil || t.machine == nil {
		return
	}
	if x.ctx.Err() != nil {
		t.machine.stop("Stopping")
		x.triggerSyncTimer()
		return
	}
	s := x.triggerSample()
	if t.machine.evaluate(t.clock.Now(), s) {
		x.triggerStart()
	}
	x.triggerSyncTimer()
	if s.Fatal && x.core.state.Failure == nil {
		_, _ = x.core.fail(ErrFatal)
	}
	x.triggerEnforceFailure()
	t.last = x.triggerSignature()
	t.observed = true
}
func (x *Service) triggerEnforceFailure() {
	t := x.compactionTrigger
	if t != nil && t.machine != nil && t.machine.view.State == "X" && x.ctx.Err() == nil && x.core.state.Failure == nil {
		_, _ = x.core.fail(ErrFatal)
	}
}
func (x *Service) triggerObserve() {
	t := x.compactionTrigger
	if t == nil || t.machine == nil {
		return
	}
	x.triggerEnforceFailure()
	// This scalar comparison schedules nothing on unchanged Raft ticker/metrics.
	// Only actual durable/apply/eligibility/basis changes perform a fresh preflight.
	sig := x.triggerSignature()
	if t.observed && sig == t.last {
		return
	}
	if t.serial == math.MaxUint64 {
		t.machine.stop("CounterExhausted")
		x.triggerSyncTimer()
		return
	}
	t.serial++
	t.last = sig
	t.observed = true
	s := x.triggerSample()
	if t.machine.event(t.machine.view.Incarnation, 0, t.serial, t.clock.Now(), s) {
		x.triggerStart()
	}
	x.triggerSyncTimer()
	if s.Fatal && x.core.state.Failure == nil {
		_, _ = x.core.fail(ErrFatal)
	}
	x.triggerEnforceFailure()
}
func (x *Service) triggerStart() {
	t := x.compactionTrigger
	m := t.machine
	owned := x.storage.(compactionStorage)
	if e := owned.ReserveCompactionForTesting(); e != nil {
		// evaluate proposed this admission in the same owner step; it is not
		// externally visible until both volatile reservation and slot are acquired.
		m.view.Attempt--
		m.view.State = "N"
		sample := x.triggerSample()
		if errors.Is(e, wal.ErrLimit) {
			sample.QuotaBlocked = true
		} else if errors.Is(e, wal.ErrFailed) || errors.Is(e, wal.ErrCorrupt) || errors.Is(e, storagefs.ErrUnsafe) {
			sample.Fatal = true
		} else {
			sample.Invalid = true
		}
		if !errors.Is(e, wal.ErrLimit) && m.view.FirstError == "" {
			m.view.FirstError = e.Error()
		}
		m.evaluate(t.clock.Now(), sample)
		x.triggerEnforceFailure()
		return
	}
	select {
	case x.liveSwitch.slot <- struct{}{}:
	default:
		// In trigger mode all manual requests are routed to this serial admission.
		// A conflicting, unowned slot is an integrity failure, never a second job.
		owned.ReleaseCompactionForTesting()
		m.stop("UnownedSlot")
		_, _ = x.core.fail(ErrFatal)
		return
	}
	a := &switchAttempt{ctx: x.ctx, reply: make(chan switchResult, 1), triggerID: m.view.Attempt, triggerInc: m.view.Incarnation}
	x.startSwitch(a)
}
func (x *Service) triggerTerminal(a *switchAttempt, generation string, e error) {
	t := x.compactionTrigger
	if t == nil || t.machine == nil || a.triggerID == 0 {
		return
	}
	m := t.machine
	if a.triggerInc != m.view.Incarnation || a.triggerID != m.view.Attempt || a.triggerID == m.view.Completed+m.view.Failed {
		return // stale/duplicate terminals cannot release another admission's reserve
	}
	x.storage.(compactionStorage).ReleaseCompactionForTesting()
	if e == nil && generation == "" {
		e = ErrInput
	}
	fatal := x.core.Status().Failure != nil || x.storage.Status().Failed || x.storageFailed.Load()
	t.machine.terminal(a.triggerInc, a.triggerID, t.clock.Now(), generation, e, fatal)
	if x.ctx.Err() != nil {
		t.machine.stop("Stopping")
	}
	if t.machine.view.State != "D" && t.machine.view.State != "X" {
		x.triggerEvaluate()
	} else {
		x.triggerSyncTimer()
	}
}
func (x *Service) triggerHandle(r triggerRequest) {
	t := x.compactionTrigger
	m := t.machine
	if e := r.ctx.Err(); e != nil {
		x.triggerEnforceFailure()
		r.reply <- triggerResponse{m.view, e}
		return
	}
	var e error
	switch r.op {
	case "observe":
	case "evaluate":
		if r.inc != m.view.Incarnation {
			e = ErrCompactionTrigger
		} else {
			x.triggerEvaluate()
		}
	case "rearm":
		if r.inc != m.view.Incarnation || m.view.State != "D" || r.version != m.view.DisarmVersion {
			e = ErrCompactionTrigger
			break
		}
		sample := x.triggerSample()
		healthy := !sample.Fatal && !sample.Invalid && !x.storage.Status().Closed && x.liveSwitch.active == nil
		if !healthy {
			e = ErrCompactionTrigger
			if sample.Fatal {
				m.stop("RecoveryRequired")
				if x.core.state.Failure == nil {
					_, _ = x.core.fail(ErrFatal)
				}
			}
		} else {
			if m.rearm(r.inc, r.version, t.clock.Now(), sample, true) {
				x.triggerStart()
			}
		}
		x.triggerSyncTimer()
		t.last = x.triggerSignature()
		t.observed = true
	default:
		e = ErrCompactionTrigger
	}
	x.triggerEnforceFailure()
	r.reply <- triggerResponse{m.view, e}
}
func (x *Service) triggerCall(ctx context.Context, op, inc string, version uint64) (CompactionTriggerViewForTesting, error) {
	t := x.compactionTrigger
	if t == nil || ctx == nil {
		return CompactionTriggerViewForTesting{}, ErrCompactionTrigger
	}
	if e := ctx.Err(); e != nil {
		return CompactionTriggerViewForTesting{}, e
	}
	select {
	case t.slot <- struct{}{}:
	default:
		return CompactionTriggerViewForTesting{}, ErrFull
	}
	defer func() { <-t.slot }()
	r := triggerRequest{ctx, op, inc, version, make(chan triggerResponse, 1)}
	x.mu.Lock()
	if !x.started || x.closed {
		x.mu.Unlock()
		return CompactionTriggerViewForTesting{}, ErrClosed
	}
	select {
	case t.requests <- r:
		x.mu.Unlock()
	default:
		x.mu.Unlock()
		return CompactionTriggerViewForTesting{}, ErrFull
	}
	select {
	case answer := <-r.reply:
		return answer.view, answer.err
	case <-ctx.Done():
		return CompactionTriggerViewForTesting{}, ctx.Err()
	case <-x.done:
		return CompactionTriggerViewForTesting{}, x.terminal()
	}
}
func (x *Service) ObserveCompactionTriggerForTesting(ctx context.Context) (CompactionTriggerViewForTesting, error) {
	return x.triggerCall(ctx, "observe", "", 0)
}
func (x *Service) EvaluateCompactionTriggerForTesting(ctx context.Context, inc string) (CompactionTriggerViewForTesting, error) {
	return x.triggerCall(ctx, "evaluate", inc, 0)
}
func (x *Service) RearmCompactionTriggerForTesting(ctx context.Context, inc string, version uint64) (CompactionTriggerViewForTesting, error) {
	return x.triggerCall(ctx, "rearm", inc, version)
}
