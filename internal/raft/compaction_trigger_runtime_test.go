package raft

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type manualCompactionClock struct {
	mu      sync.Mutex
	now     uint64
	timers  []*manualCompactionTimer
	created int
}
type manualCompactionTimer struct {
	owner    *manualCompactionClock
	deadline uint64
	ch       chan time.Time
	active   bool
}

func (c *manualCompactionClock) Now() uint64 { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *manualCompactionClock) NewTimer(ms uint64) CompactionTimerForTesting {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &manualCompactionTimer{c, c.now + ms, make(chan time.Time, 1), true}
	c.timers = append(c.timers, t)
	c.created++
	return t
}
func (t *manualCompactionTimer) C() <-chan time.Time { return t.ch }
func (t *manualCompactionTimer) Stop() bool {
	t.owner.mu.Lock()
	defer t.owner.mu.Unlock()
	old := t.active
	t.active = false
	return old
}
func (c *manualCompactionClock) advance(now uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
	for _, t := range c.timers {
		if t.active && t.deadline <= now {
			t.active = false
			t.ch <- time.Time{}
		}
	}
}
func (c *manualCompactionClock) timerCount() int { c.mu.Lock(); defer c.mu.Unlock(); return c.created }
func triggerRealService(t *testing.T, opt CompactionTriggerTesting) (*Service, *wal.Store, config.Config) {
	t.Helper()
	c := liveConfig(t, t.TempDir())
	liveSeed(t, c)
	disk, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	s, e := NewService(c, disk, Options{SnapshotRecovery: true, InstallSnapshot: func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
		return nil, ErrUnsupported
	}, LiveSwitchTestRoot: c.DataDir(), LiveSwitchTestHook: opt.SwitchHook, Commit: true, Reads: true, Sessions: true, Clock: newClock(), Draw: minimum, ApplyCapacity: 2, CompactionTriggerForTesting: &opt})
	if e != nil {
		_ = disk.Close()
		t.Fatal(e)
	}
	if e := s.Start(senderFunc(func(context.Context, peerprotocol.Message) (peerprotocol.Message, error) {
		return peerprotocol.Message{}, ErrClosed
	})); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = s.Shutdown(ctx)
		_ = disk.Close()
	})
	return s, disk, c
}
func triggerWait(t *testing.T, s *Service, predicate func(CompactionTriggerViewForTesting) bool) CompactionTriggerViewForTesting {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		v, e := s.ObserveCompactionTriggerForTesting(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if predicate(v) {
			return v
		}
		select {
		case <-ctx.Done():
			t.Fatalf("trigger condition: %+v", v)
		case <-tick.C:
		}
	}
}
func TestCompactionTriggerRealPublicationQuotaRearmAndRecovery(t *testing.T) {
	clock := &manualCompactionClock{}
	var quota atomic.Bool
	quota.Store(true)
	s, disk, c := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock, Check: func(string) error {
		if quota.Load() {
			return wal.ErrLimit
		}
		return nil
	}})
	v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "P" })
	before, e := os.ReadFile(filepath.Join(c.DataDir(), "CURRENT"))
	if e != nil {
		t.Fatal(e)
	}
	clock.advance(30000)
	if clock.timerCount() != 0 {
		t.Fatal("quota scheduled timer")
	}
	if _, e := s.RearmCompactionTriggerForTesting(deadline(t), v.Incarnation, v.DisarmVersion); e == nil {
		t.Fatal("quota rearm accepted")
	}
	quota.Store(false)
	// No reliable runtime event announces outside quota changes. Observe is inert.
	v, _ = s.ObserveCompactionTriggerForTesting(deadline(t))
	if v.State != "P" || v.Attempt != 0 {
		t.Fatal(v)
	}
	if _, e := s.EvaluateCompactionTriggerForTesting(deadline(t), v.Incarnation); e != nil {
		t.Fatal(e)
	}
	v = triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
	if v.State != "N" || v.Base != 3 || v.NotBefore != 60000 || v.LastGeneration != "gen-2" || disk.State().BaseIndex != 3 {
		t.Fatal(v, disk.State())
	}
	after, e := os.ReadFile(filepath.Join(c.DataDir(), "CURRENT"))
	if e != nil || reflect.DeepEqual(before, after) {
		t.Fatal("not published", e)
	}
	for _, name := range []string{"wal", "snapshot"} {
		if _, e = os.Stat(filepath.Join(c.DataDir(), "gen-1", name)); e != nil {
			t.Fatal("old generation deleted", e)
		}
	}
	image := liveLogical(t, c, disk.SnapshotImage(), disk.State())
	if len(image.Sessions) != 2 || image.Sessions[0].Result.Index != 1 || image.Sessions[1].Result.Index != 2 {
		t.Fatal("session results changed", image.Sessions)
	}
	for i := 0; i < 20; i++ {
		if _, e := s.EvaluateCompactionTriggerForTesting(deadline(t), v.Incarnation); e != nil {
			t.Fatal(e)
		}
	}
	clock.advance(90000)
	again, _ := s.ObserveCompactionTriggerForTesting(deadline(t))
	if again.Attempt != 1 || again.TimerArmed {
		t.Fatal("same history retriggered", again)
	}
	if e := s.Shutdown(deadline(t)); e != nil {
		t.Fatal(e)
	}
	if e = disk.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	if reopened.State().BaseIndex != 3 || !reflect.DeepEqual(liveLogical(t, c, reopened.SnapshotImage(), reopened.State()), image) {
		t.Fatal("authoritative recovery changed")
	}
}
func TestCompactionTriggerActualInitialWakeAndWaiterShutdown(t *testing.T) {
	clock := &manualCompactionClock{}
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	s, disk, c := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock, SwitchHook: func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}})
	v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
	if _, e := s.SwitchGenerationForTesting(deadline(t)); !errors.Is(e, ErrCompactionTrigger) {
		t.Fatal("manual G bypass", e)
	}
	clock.advance(29999)
	v, _ = s.ObserveCompactionTriggerForTesting(deadline(t))
	if v.Attempt != 0 || clock.timerCount() != 1 {
		t.Fatal(v)
	}
	clock.advance(30000)
	select {
	case <-entered:
	case <-deadline(t).Done():
		t.Fatal("initial timer did not start G")
	}
	v = triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "R" })
	for i := 0; i < 20; i++ {
		if _, e := s.EvaluateCompactionTriggerForTesting(deadline(t), v.Incarnation); e != nil {
			t.Fatal(e)
		}
	}
	v, _ = s.ObserveCompactionTriggerForTesting(deadline(t))
	if v.Attempt != 1 || !v.Pending || v.TimerArmed {
		t.Fatal(v)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := s.EvaluateCompactionTriggerForTesting(ctx, v.Incarnation); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if lock, e := storagefs.AcquireExisting(c.DataDir()); e == nil {
		_ = lock.Close()
		t.Fatal("active attempt lost LOCK")
	}
	// Shutdown cancels the real G worker; the canceled waiter alone did not.
	if e := s.Shutdown(deadline(t)); e != nil {
		t.Fatal(e)
	}
	select {
	case <-s.Done():
	default:
		t.Fatal("worker not joined")
	}
	if s.compactionTrigger.machine.view.State != "X" {
		t.Fatal(s.compactionTrigger.machine.view)
	}
	if e := disk.Close(); e != nil {
		t.Fatal(e)
	}
	lock, e := storagefs.AcquireExisting(c.DataDir())
	if e != nil {
		t.Fatal("lock leak", e)
	}
	_ = lock.Close()
}
func TestCompactionTriggerValidationAndAdmittedFailureRequireDistinctRearm(t *testing.T) {
	for _, stage := range []string{"admission.preflight", "before-capture", "capture.released", "prepared", "before-storage"} {
		t.Run(stage, func(t *testing.T) {
			clock := &manualCompactionClock{}
			var inject atomic.Bool
			inject.Store(true)
			fault := errors.New("owned " + stage)
			opt := CompactionTriggerTesting{AppliedEntries: 1, Clock: clock}
			if stage == "admission.preflight" {
				opt.Check = func(string) error {
					if inject.Load() {
						return fault
					}
					return nil
				}
			} else {
				opt.SwitchHook = func(_ context.Context, s string) error {
					if inject.Load() && s == stage {
						return fault
					}
					return nil
				}
			}
			s, _, c := triggerRealService(t, opt)
			v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" || v.State == "D" })
			before, e := os.ReadFile(filepath.Join(c.DataDir(), "CURRENT"))
			if e != nil {
				t.Fatal(e)
			}
			if stage != "admission.preflight" {
				clock.advance(30000)
				v = triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "D" })
			}
			if v.FirstError != fault.Error() {
				t.Fatal("first error lost", v)
			}
			inject.Store(false)
			after, e := os.ReadFile(filepath.Join(c.DataDir(), "CURRENT"))
			if e != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("pre-storage fault published", e)
			}
			old := v
			if _, e := s.EvaluateCompactionTriggerForTesting(deadline(t), v.Incarnation); e != nil {
				t.Fatal(e)
			}
			v, _ = s.ObserveCompactionTriggerForTesting(deadline(t))
			if v.State != "D" || v.Attempt != old.Attempt {
				t.Fatal("Evaluate cleared error", v)
			}
			if _, e := s.RearmCompactionTriggerForTesting(deadline(t), v.Incarnation, v.DisarmVersion+1); e == nil {
				t.Fatal("old/wrong rearm")
			}
			if _, e := s.RearmCompactionTriggerForTesting(deadline(t), v.Incarnation, v.DisarmVersion); e != nil {
				t.Fatal(e)
			}
			v = triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
			if v.NotBefore != old.NotBefore {
				t.Fatal("rearm reset deadline")
			}
			clock.advance(v.NotBefore)
			triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
		})
	}
}
func TestCompactionTriggerControlledModeGuards(t *testing.T) {
	c := liveConfig(t, t.TempDir())
	liveSeed(t, c)
	disk, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	defer disk.Close()
	if _, e = NewService(c, disk, Options{Sessions: true, Reads: true, Commit: true, CompactionTriggerForTesting: &CompactionTriggerTesting{}}); e == nil {
		t.Fatal("ordinary startup enabled trigger")
	}
	s, e := NewService(c, disk, Options{Sessions: true, Reads: true, Commit: true, Clock: newClock()})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := s.ObserveCompactionTriggerForTesting(deadline(t)); !errors.Is(e, ErrCompactionTrigger) {
		t.Fatal(e)
	}
	_ = s.Shutdown(deadline(t))
}

func TestCompactionTriggerPublicationFaultsPreserveAuthoritativeRecovery(t *testing.T) {
	stages := []string{"publish.wal.before-prepare", "publish.snapshot.before-write", "publish.snapshot.before-sync", "publish.wal.before-write", "publish.generation.before-sync", "publish.generation.before-rename", "publish.current.before-publication", "publish.current.before-write", "publish.current.before-rename", "publish.current.renamed", "publish.current.before-directory-sync", "handoff.before-reopen", "handoff.before-old-close", "generation.published", "writer.active"}
	for _, stage := range stages {
		t.Run(stage, func(t *testing.T) {
			clock := &manualCompactionClock{}
			fault := errors.New("owned fault " + stage)
			s, disk, c := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock, SwitchHook: func(_ context.Context, at string) error {
				if at == stage {
					return fault
				}
				return nil
			}})
			triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
			old := disk.State()
			clock.advance(30000)
			select {
			case <-s.Done():
			case <-deadline(t).Done():
				t.Fatal("fatal publication fault not joined")
			}
			v := s.compactionTrigger.machine.view
			if v.State != "X" || v.Completed != 0 || v.Failed != 1 || v.NotBefore != 60000 || v.FirstError == "" {
				t.Fatal(v)
			}
			if !errors.Is(s.core.Status().Failure, fault) {
				t.Fatal("first publication error not preserved", s.core.Status().Failure)
			}
			_ = disk.Close() // Expected poisoned Close still closes its actual descriptors.
			recovered, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				t.Fatal(e)
			}
			defer recovered.Close()
			state := recovered.State()
			if state.CommitIndex != old.CommitIndex || state.HardState != old.HardState || state.LastIndex() != old.LastIndex() {
				t.Fatal("Raft recovery changed", state, old)
			}
			image := liveLogical(t, c, recovered.SnapshotImage(), state)
			if image.Index != 3 || len(image.Sessions) != 2 || image.Sessions[0].Result.Index != 1 || image.Sessions[1].Result.Index != 2 {
				t.Fatal("full recovery/session results changed", image)
			}
			t.Logf("first=%v state=%s CURRENT=%s base=%d C=%d N=%d", s.core.Status().Failure, v.State, recovered.Status().Generation, state.BaseIndex, state.CommitIndex, state.LastIndex())
			for _, name := range []string{"wal", "snapshot"} {
				if _, e = os.Stat(filepath.Join(c.DataDir(), "gen-1", name)); e != nil {
					t.Fatal("old generation deleted", e)
				}
			}
		})
	}
}
func TestCompactionTriggerPreservesCurrentTermVoteAndRawSpeculativeSuffix(t *testing.T) {
	clock := &manualCompactionClock{}
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	s, disk, c := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock, SwitchHook: func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}})
	triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
	clock.advance(30000)
	select {
	case <-entered:
	case <-deadline(t).Done():
		t.Fatal("no capture")
	}
	rows := []any{map[string]any{"index": "4", "term": "5", "kind": "noop"}, map[string]any{"index": "5", "term": "5", "kind": "put", "command": map[string]any{"key": "speculative", "value_b64": "Wg==", "client_id": "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", "sequence": 1}}}
	req := wire(t, c, peerprotocol.Append, "n2", 5, map[string]any{"leader_id": "n2", "prev_log_index": "3", "prev_log_term": "1", "entries": rows, "leader_commit": "4"})
	if _, e := s.Handle(deadline(t), req); e != nil {
		t.Fatal(e)
	}
	if _, e := s.WaitApplied(deadline(t), LocalAppend{4, 5}); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Handle(deadline(t), voteRequest(t, c, "n3", 6, 100, 5)); e != nil {
		t.Fatal(e)
	}
	old := disk.State()
	release <- struct{}{}
	v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
	state := disk.State()
	if state.BaseIndex != 3 || state.CommitIndex != 4 || state.LastIndex() != 5 || state.HardState != old.HardState || state.HardState.Term != 6 || state.HardState.Vote != "n3" || !reflect.DeepEqual(state.Entries, old.Entries[3:]) {
		t.Fatal("final metadata/suffix changed", state, old)
	}
	logical := liveLogical(t, c, disk.SnapshotImage(), state)
	if len(logical.KV) != 1 || logical.KV[0].Key == "speculative" || len(logical.Sessions) != 2 {
		t.Fatal("speculative apply", logical)
	}
	if v.State != "W" || v.NotBefore != 60000 || v.Attempt != 1 {
		t.Fatal("new progress not coalesced", v)
	}
	// The selected WAL's length is exact; archive bytes affect only the reservation.
	status, e := disk.CompactionAdmission()
	if e != nil {
		t.Fatal(e)
	}
	selected, e := os.Stat(filepath.Join(c.DataDir(), status.Generation, "wal"))
	if e != nil || status.WALBytes != selected.Size() {
		t.Fatal(status, e)
	}
	archived, e := os.Stat(filepath.Join(c.DataDir(), "gen-1/wal"))
	if e != nil || status.WALBytes == selected.Size()+archived.Size() {
		t.Fatal("archive charged to threshold", e)
	}
}

func TestCompactionTriggerBootClockOverflowStopsWithoutAdmission(t *testing.T) {
	clock := &manualCompactionClock{now: math.MaxUint64}
	s, disk, c := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock})
	select {
	case <-s.Done():
	case <-deadline(t).Done():
		t.Fatal("invalid boot clock left an owner running")
	}
	if !errors.Is(s.Status().Failure, ErrCompactionTrigger) || s.compactionTrigger.machine != nil || clock.timerCount() != 0 {
		t.Fatal("boot overflow did not stop before scheduling", s.Status())
	}
	if disk.Status().Generation != "gen-1" || disk.Status().Failed {
		t.Fatal(disk.Status())
	}
	rows, e := os.ReadDir(c.DataDir())
	if e != nil || len(rows) != 4 {
		t.Fatal("boot failure had persistent effects", rows, e)
	}
}

func TestCompactionTriggerUnownedSlotIsValidationFailureNotPending(t *testing.T) {
	clock := &manualCompactionClock{}
	s, disk, _ := triggerRealService(t, CompactionTriggerTesting{AppliedEntries: 1, Clock: clock})
	v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
	s.liveSwitch.slot <- struct{}{} // manufactured orphan slot, no worker or I/O owner
	defer func() { <-s.liveSwitch.slot }()
	v, e := s.EvaluateCompactionTriggerForTesting(deadline(t), v.Incarnation)
	if e != nil || v.State != "D" || v.Attempt != 0 || v.TimerArmed || v.FirstError != "trigger: occupied G slot without an owned attempt" {
		t.Fatal("unowned slot waited indefinitely or admitted work", v, e)
	}
	if disk.Status().Generation != "gen-1" {
		t.Fatal(disk.Status())
	}
}
