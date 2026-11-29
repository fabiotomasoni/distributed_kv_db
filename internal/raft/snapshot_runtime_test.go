package raft

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"time"
)

func runtimeInstallService(t *testing.T, blocked ...*blockedSnapshotMachine) (*Service, *wal.Store, config.Config, string) {
	t.Helper()
	c := sessionConfiguration(t, "n1")
	root := t.TempDir()
	_ = os.Chmod(root, 0700)
	disk, e := wal.BootstrapSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = disk.Append([]byte(`{"hard_state":{"current_term":"4","voted_for":"n3"}}`)); e != nil {
		t.Fatal(e)
	}
	if e = disk.Close(); e != nil {
		t.Fatal(e)
	}
	disk, e = wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	factory := func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
		return nil, ErrUnsupported
	}
	s, e := NewService(c, disk, Options{SnapshotRecovery: true, InstallSnapshot: factory, Commit: true, Reads: true, Sessions: true, Clock: newClock(), Draw: minimum, ApplyCapacity: 1})
	if e != nil {
		t.Fatal(e)
	}
	if len(blocked) > 0 {
		_ = s.application.applier.Shutdown(context.Background())
		machine, e := snapshot.NewMachine(c)
		if e != nil {
			t.Fatal(e)
		}
		blocked[0].machine = machine
		worker, e := applier.New(blocked[0], applier.Config{Capacity: 1})
		if e != nil {
			t.Fatal(e)
		}
		s.application.applier = worker
	}
	if e = s.Start(senderFunc(func(context.Context, peerprotocol.Message) (peerprotocol.Message, error) {
		return peerprotocol.Message{}, errors.New("no simulated network")
	})); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = s.Shutdown(deadline(t)); _ = disk.Close() })
	return s, disk, c, root
}
func runtimeImage(t *testing.T, c config.Config) []byte {
	t.Helper()
	b, e := storageformat.EncodeSnapshot(storageformat.Snapshot{ClusterID: c.ClusterID(), ConfigHash: c.Hash(), Index: 4, Term: 1})
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func runtimeChunk(t *testing.T, c config.Config, b []byte, offset, end int, term uint64) peerprotocol.Message {
	t.Helper()
	h := sha256.Sum256(b)
	id := hex.EncodeToString(h[:])
	return wire(t, c, peerprotocol.Snapshot, "n2", term, map[string]any{"leader_id": "n2", "snapshot_id": id, "sha256": id, "last_included_index": "4", "last_included_term": "1", "offset": decimal(uint64(offset)), "data_b64": base64.StdEncoding.EncodeToString(b[offset:end]), "done": end == len(b), "total_bytes": decimal(uint64(len(b)))})
}
func decimal(n uint64) string { return fmt.Sprint(n) }

type waitObservedContext struct {
	context.Context
	entered chan struct{}
	once    sync.Once
}

func (c *waitObservedContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.entered) })
	return c.Context.Done()
}
func TestRuntimeInstallInvalidatesWaitersAndOldCompletions(t *testing.T) {
	s, d, c, _ := runtimeInstallService(t)
	image := runtimeImage(t, c)
	observed := &waitObservedContext{Context: deadline(t), entered: make(chan struct{})}
	waited := make(chan error, 1)
	go func() { _, e := s.WaitApplied(observed, LocalAppend{100, 1}); waited <- e }()
	select {
	case <-observed.entered:
	case <-deadline(t).Done():
		t.Fatal("waiter never entered")
	}
	res, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = peerprotocol.DecodeResponse(c, runtimeChunk(t, c, image, 0, len(image), 5), res.Bytes()); e != nil {
		t.Fatal(e)
	}
	select {
	case e = <-waited:
		if !errors.Is(e, ErrSuperseded) {
			t.Fatal(e)
		}
	case <-deadline(t).Done():
		t.Fatal("waiter not invalidated")
	}
	st := s.Status()
	if st.ApplyEpoch != 2 || st.LastApplied != 4 || st.CommitIndex != 4 || st.ScheduledApplyIndex != 4 || st.Term != 5 || d.State().HardState.Vote != "" {
		t.Fatal(st)
	}
	// The owner is stopped before direct stale completion testing, avoiding a
	// test data race. Old epoch must not decrement the new runtime's inflight.
	if e = s.Shutdown(deadline(t)); e != nil {
		t.Fatal(e)
	}
	before := s.application.inflight
	s.applyCompleted(applyCompletion{epoch: 1})
	if s.application.inflight != before {
		t.Fatal("stale completion changed new worker count")
	}
}
func TestRuntimeInstallPublicationFailuresStopWithoutAckAndRecoverCurrent(t *testing.T) {
	for _, cut := range []string{"before-generation", "generation.published", "memory.installed", "before-ack"} {
		t.Run(cut, func(t *testing.T) {
			s, d, c, root := runtimeInstallService(t)
			image := runtimeImage(t, c)
			injected := errors.New(cut)
			s.snapshots.cut = func(stage string) error {
				if stage == cut {
					return injected
				}
				return nil
			} // no events before Handle/manual clock
			res, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5))
			if e == nil || len(res.Bytes()) != 0 {
				t.Fatal("failed install acknowledged", e)
			}
			_ = s.Shutdown(deadline(t))
			_ = d.Close()
			reopened, e := wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				t.Fatal(e)
			}
			defer reopened.Close()
			want := uint64(4)
			if cut == "before-generation" {
				want = 0
			}
			if reopened.State().BaseIndex != want || reopened.State().HardState.Term != 5 {
				t.Fatal(reopened.State())
			}
		})
	}
}
func TestRuntimeInstallStorageFailureAndConcurrentRPCShutdown(t *testing.T) {
	s, _, c, root := runtimeInstallService(t)
	image := runtimeImage(t, c)
	// A selected CURRENT error must fail before publication; no fallback.
	if e := os.WriteFile(filepath.Join(root, "CURRENT"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if res, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5)); e == nil || len(res.Bytes()) != 0 {
		t.Fatal(res, e)
	}
	_ = s.Shutdown(deadline(t))
	s, _, c, _ = runtimeInstallService(t)
	image = runtimeImage(t, c)
	entered, release := make(chan struct{}), make(chan struct{})
	s.snapshots.cut = func(stage string) error {
		if stage == "before-generation" {
			close(entered)
			<-release
		}
		return nil
	}
	done := make(chan error, 1)
	go func() { _, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5)); done <- e }()
	select {
	case <-entered:
	case <-deadline(t).Done():
		t.Fatal("no handoff gate")
	}
	// Queued AppendEntries/duplicate InstallSnapshot cannot interleave with the
	// generation handoff; shutdown cancels waiters, not accepted publication.
	queued := make(chan error, 2)
	go func() { _, e := s.Handle(deadline(t), heartbeat(t, c, "n2", 5, 0, 0, 0)); queued <- e }()
	go func() { _, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5)); queued <- e }()
	shutdown := make(chan error, 1)
	go func() { shutdown <- s.Shutdown(deadline(t)) }()
	close(release)
	select {
	case <-shutdown:
	case <-deadline(t).Done():
		t.Fatal("shutdown deadlock")
	}
	<-done
	<-queued
	<-queued
}
func TestControlledCoreBacktracksBelowBaseAndDoesNotFabricateMatch(t *testing.T) {
	x := commitLeader(t, []uint64{1, 2, 3, 4})
	x.baseIndex = 2
	x.baseTerm = 2
	x.entries = x.entries[2:]
	x.terms = x.terms[2:]
	x.snapshotEnabled = true
	req := offer(t, x, "n2")
	e, err := x.Response(602, req, answer(t, x.cfg, req, x.state.Term, map[string]any{"success": false, "conflict_index": "1"}))
	if err != nil || e.Persist != nil {
		t.Fatal(e, err)
	}
	if x.progress["n2"].NextIndex != 1 || x.progress["n2"].MatchIndex != 0 {
		t.Fatal(x.Status())
	}
	if _, appendErr := x.appendRequest("n2"); !errors.Is(appendErr, ErrUnsupported) {
		t.Fatal(appendErr)
	}
	effects, err := x.broadcast()
	if err != nil {
		t.Fatal(err)
	}
	for _, req := range effects.Send {
		if req.Envelope().To == "n2" {
			t.Fatal("ordinary append before snapshot")
		}
	}
}

func TestRuntimeInstallDrainsBlockedOldWorkerBeforeGenerationSwap(t *testing.T) {
	blocked := &blockedSnapshotMachine{entered: make(chan struct{}), release: make(chan struct{})}
	s, _, c, _ := runtimeInstallService(t, blocked)
	req := wire(t, c, peerprotocol.Append, "n2", 5, map[string]any{"leader_id": "n2", "prev_log_index": "0", "prev_log_term": "0", "entries": []any{map[string]any{"index": "1", "term": "1", "kind": "noop"}}, "leader_commit": "1"})
	if _, e := s.Handle(deadline(t), req); e != nil {
		t.Fatal(e)
	}
	select {
	case <-blocked.entered:
	case <-deadline(t).Done():
		t.Fatal("old worker not entered")
	}
	oldWorker := s.application.applier
	done := make(chan error, 1)
	image := runtimeImage(t, c)
	go func() { _, e := s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 5)); done <- e }()
	timer := time.NewTicker(time.Millisecond)
	defer timer.Stop()
	wait := deadline(t)
	for !oldWorker.AdmissionFrozen() {
		select {
		case <-timer.C:
		case <-wait.Done():
			t.Fatal("old worker never fenced")
		}
	}
	if s.Status().LastApplied != 0 || s.Status().ScheduledApplyIndex != 1 {
		t.Fatal(s.Status())
	}
	select {
	case e := <-done:
		t.Fatal("installation passed blocked old worker", e)
	default:
	}
	close(blocked.release)
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-wait.Done():
		t.Fatal("drained worker did not allow install")
	}
	if s.Status().LastApplied != 4 || s.Status().ApplyEpoch != 2 {
		t.Fatal(s.Status())
	}
}

type blockedSnapshotMachine struct {
	machine          applier.Machine
	entered, release chan struct{}
}

func (m *blockedSnapshotMachine) Apply(c statemachine.Command) statemachine.Result {
	close(m.entered)
	<-m.release
	return m.machine.Apply(c)
}

func TestRuntimeInstallPartialRetryNewTermAndTimeout(t *testing.T) {
	s, _, c, _ := runtimeInstallService(t)
	image := runtimeImage(t, c)
	first := runtimeChunk(t, c, image, 0, 64, 5)
	for i := 0; i < 2; i++ {
		reply, e := s.Handle(deadline(t), first)
		if e != nil || !bytes.Contains(reply.Bytes(), []byte(`"next_offset":"64"`)) {
			t.Fatal(string(reply.Bytes()), e)
		}
	}
	vote := voteRequest(t, c, "n3", 6, 100, 5)
	if _, e := s.Handle(deadline(t), vote); e != nil {
		t.Fatal(e)
	}
	old := runtimeChunk(t, c, image, 64, len(image), 5)
	reply, e := s.Handle(deadline(t), old)
	if e != nil || !bytes.Contains(reply.Bytes(), []byte(`"accepted":false`)) || s.Status().Term != 6 || s.Status().Vote != "n3" {
		t.Fatal(string(reply.Bytes()), s.Status(), e)
	}
	// A new leader in the current term starts from zero, with the current local
	// vote preserved. Expire volatile progress before a resumed suffix chunk.
	if _, e = s.Handle(deadline(t), runtimeChunk(t, c, image, 0, 64, 6)); e != nil {
		t.Fatal(e)
	}
	s.clock.(*manualClock).now.Store(5001)
	reply, e = s.Handle(deadline(t), runtimeChunk(t, c, image, 64, len(image), 6))
	if e != nil || !bytes.Contains(reply.Bytes(), []byte(`"next_offset":"0"`)) {
		t.Fatal(string(reply.Bytes()), e)
	}
	reply, e = s.Handle(deadline(t), runtimeChunk(t, c, image, 0, len(image), 6))
	if e != nil || !bytes.Contains(reply.Bytes(), []byte(`"installed_index":"4"`)) || s.Status().Vote != "n3" {
		t.Fatal(string(reply.Bytes()), s.Status(), e)
	}
}

type unavailableSnapshotStorage struct{ *sessionStorage }

func (s *unavailableSnapshotStorage) SnapshotImage() []byte { return nil }
func (s *unavailableSnapshotStorage) PublishedSnapshot() (string, []byte, error) {
	return "", nil, os.ErrNotExist
}
func (s *unavailableSnapshotStorage) TransitionSnapshot(func(string, *storagefs.Lock, wal.State) error) error {
	return ErrUnsupported
}
func TestSnapshotSourceUnavailableNeverDispatchesOrAdvancesProgress(t *testing.T) {
	core := commitLeader(t, []uint64{1, 2, 3, 4})
	core.snapshotEnabled = true
	core.baseIndex = 2
	core.baseTerm = 2
	core.entries = core.entries[2:]
	core.terms = core.terms[2:]
	p := core.progress["n2"]
	p.NextIndex = 1
	core.progress["n2"] = p
	delete(core.active, "n2")
	peer := &peerState{jobs: make(chan peerprotocol.Message, 1)}
	s := &Service{cfg: core.cfg, core: core, clock: newClock(), storage: &unavailableSnapshotStorage{}, peers: map[string]*peerState{"n2": peer}, snapshots: &snapshotRuntime{flights: map[string]*snapshotFlight{}}}
	if e := s.snapshotSend(); !errors.Is(e, ErrSnapshotSource) {
		t.Fatal(e)
	}
	if len(peer.jobs) != 0 || peer.busy || core.progress["n2"] != p {
		t.Fatal("invented transfer progress")
	}
}
