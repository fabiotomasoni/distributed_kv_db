package raft

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var ErrSnapshotSource = errors.New("raft: selected snapshot unavailable; restart after storage repair")

// SnapshotTransfer is the Phase E controller, injected only in controlled mode.
// It owns an immutable published image, never an unpublished capture.
type SnapshotTransfer interface {
	NextSnapshot(uint64, string) (peerprotocol.Message, error)
	Observe(uint64, string, peerprotocol.Message) error
	Coordinates() (next, match uint64, finished bool)
}
type SnapshotFactory func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error)
type snapshotStorage interface {
	Storage
	SnapshotImage() []byte
	PublishedSnapshot() (string, []byte, error)
	TransitionSnapshot(func(string, *storagefs.Lock, wal.State) error) error
}
type snapshotFlight struct {
	transfer         SnapshotTransfer
	term             uint64
	generation       string
	activeGeneration string // approved owner switch may retain this pinned old transfer
}
type snapshotRuntime struct {
	factory  SnapshotFactory
	incoming snapshot.Chunks
	flights  map[string]*snapshotFlight
	cut      func(string) error // package-private finite fault injection
}

func (x *Service) snapshotCut(stage string) error {
	if x.snapshots.cut != nil {
		return x.snapshots.cut(stage)
	}
	return nil
}
func (x *Service) snapshotReply(req peerprotocol.Message, fields map[string]any) (peerprotocol.Message, error) {
	e, err := x.core.respond(req, fields)
	if err != nil {
		return peerprotocol.Message{}, err
	}
	return *e.Reply, nil
}
func (x *Service) snapshotObsolete(req peerprotocol.Message, index uint64) (peerprotocol.Message, error) {
	if index < x.core.baseIndex {
		index = x.core.baseIndex
	}
	term, ok := x.core.term(index)
	if !ok || term == 0 {
		return peerprotocol.Message{}, ErrInput
	}
	x.snapshots.incoming.Reset()
	return x.snapshotReply(req, map[string]any{"accepted": false, "next_offset": "0", "reason": "obsolete", "resume_index": fmt.Sprint(index), "resume_term": fmt.Sprint(term)})
}

// Called only by the service owner after real Request/Durable M05 effects.
func (x *Service) receiveSnapshot(ctx context.Context, req peerprotocol.Message) (peerprotocol.Message, error) {
	st := x.core.Status()
	env := req.Envelope()
	if st.Term != env.Term || st.Leader != env.From {
		return x.snapshotReply(req, map[string]any{"accepted": false, "next_offset": "0"})
	}
	var body struct {
		Index string `json:"last_included_index"`
	}
	_ = json.Unmarshal(req.Bytes(), &body)
	var index uint64
	_, _ = fmt.Sscan(body.Index, &index)
	if index <= st.LastApplied {
		return x.snapshotObsolete(req, index)
	}
	if managed, ok := x.storage.(interface{ ManagedGenerationRoom() error }); ok {
		if e := managed.ManagedGenerationRoom(); e != nil {
			x.snapshots.incoming.Reset()
			return x.snapshotReply(req, map[string]any{"accepted": false, "next_offset": "0"})
		}
	}
	receipt := x.snapshots.incoming.Offer(x.cfg, req, x.clock.Now(), st.ApplyEpoch)
	if !receipt.Ready {
		return x.snapshotReply(req, map[string]any{"accepted": receipt.Accepted, "next_offset": fmt.Sprint(receipt.Next)})
	}
	// Park drains accepted work. Collector completion buffering is bounded at 64,
	// so worker drain cannot deadlock behind the owner waiting for this barrier.
	a := x.application
	barrier, err := a.applier.Park(ctx)
	if err != nil {
		return peerprotocol.Message{}, err
	}
	defer barrier.Release(context.Background())
	for a.inflight > 0 {
		x.applyCompleted(<-a.completions)
	}
	st = x.core.Status()
	if st.Failure != nil {
		return peerprotocol.Message{}, st.Failure
	}
	if st.LastApplied != barrier.Index() || st.ScheduledApplyIndex != barrier.Index() {
		return peerprotocol.Message{}, ErrInput
	}
	if receipt.Index <= st.LastApplied {
		return x.snapshotObsolete(req, receipt.Index)
	}
	if st.Term != env.Term || st.Leader != env.From || x.ctx.Err() != nil {
		return peerprotocol.Message{}, ErrClosed
	}
	store := x.storage.(snapshotStorage)
	plan, err := snapshot.PlanInstallation(x.cfg, receipt.Image, store.State(), st.LastApplied, st.Term)
	if err != nil {
		x.snapshots.incoming.Reset()
		return peerprotocol.Message{}, err
	}
	if plan.LastIndex() == math.MaxUint64 || st.ApplyEpoch == math.MaxUint64 {
		return peerprotocol.Message{}, ErrInput
	}
	if err = ctx.Err(); err != nil {
		return peerprotocol.Message{}, err
	}
	if err = barrier.Release(context.Background()); err != nil {
		return peerprotocol.Message{}, err
	}
	// From here accepted installation must complete or fail closed, regardless of
	// a disconnected RPC waiter. No core mutex is held across filesystem I/O.
	close(a.tickets)
	<-a.done
	a.collecting = false
	if err = a.applier.Shutdown(context.Background()); err != nil {
		return x.installFailed(err)
	}
	if err = x.snapshotCut("before-generation"); err != nil {
		return x.installFailed(err)
	}
	x.executionPublication("begin")
	err = store.TransitionSnapshot(func(root string, owner *storagefs.Lock, local wal.State) error {
		_, e := snapshot.PublishReceived(context.Background(), x.cfg, root, owner, local, receipt.Image, st.LastApplied, st.Term, x.executionPublication)
		return e
	})
	if err != nil {
		x.storageFailed.Store(true)
		return x.installFailed(err)
	}
	x.executionPublication("writer-active")
	if !bytes.Equal(store.SnapshotImage(), receipt.Image) {
		return x.installFailed(ErrInput)
	}
	if err = x.snapshotCut("generation.published"); err != nil {
		return x.installFailed(err)
	}
	machine, point, err := snapshot.Restore(x.cfg, store.SnapshotImage(), store.State().HardState.Term)
	if err != nil {
		return x.installFailed(err)
	}
	if point.Index != receipt.Index || point.Term != receipt.Term {
		return x.installFailed(ErrInput)
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return x.installFailed(err)
	}
	core, err := New(x.cfg, store.State(), store.Status().Generation, hex.EncodeToString(nonce[:]), x.core.draw, x.clock.Now())
	if err != nil {
		return x.installFailed(err)
	}
	if err = core.EnableReplication(x.core.batchSize); err != nil {
		return x.installFailed(err)
	}
	if err = core.EnableRecoveredCommit(point.Index, st.ApplyEpoch+1); err != nil {
		return x.installFailed(err)
	}
	// Restore recognition of this current leader after the fresh-core startup.
	core.state.Leader = env.From
	worker, err := applier.New(diagnosticMachine{x.executionWrap(machine, point.Index), x.diagnostic}, applier.Config{Capacity: x.applyCapacity, InitialIndex: point.Index})
	if err != nil {
		return x.installFailed(err)
	}
	core.snapshotEnabled = true
	x.core = core
	// Keep the application pointer stable: public waiters never race a pointer
	// swap. Version invalidates old waiters even if an index/term is later reused.
	a.mu.Lock()
	a.version++
	a.results = [64]AppliedResult{}
	a.resultIndices = [64]uint64{}
	a.last = point.Index
	a.closed = false
	a.failure = nil
	a.applier = worker
	a.tickets = make(chan applyTicket, 64)
	a.completions = make(chan applyCompletion, 64)
	a.done = make(chan struct{})
	a.collecting = true
	close(a.changed)
	a.changed = make(chan struct{})
	a.mu.Unlock()
	go a.collect()
	x.snapshots.incoming.Reset()
	x.snapshots.flights = map[string]*snapshotFlight{}
	x.walBytes.Store(store.Status().WALBytes)
	if err = x.snapshotCut("memory.installed"); err != nil {
		return x.installFailed(err)
	}
	x.executionSnapshot("install")
	x.executionPublication("complete")
	for x.core.state.LastApplied < x.core.state.CommitIndex {
		if err = x.scheduleApply(); err != nil {
			return x.installFailed(err)
		}
		if a.inflight == 0 {
			return x.installFailed(ErrInput)
		}
		x.applyCompleted(<-a.completions)
		if x.core.state.Failure != nil {
			return x.installFailed(x.core.state.Failure)
		}
	}
	x.publish()
	if err = x.snapshotCut("before-ack"); err != nil {
		return x.installFailed(err)
	}
	return x.snapshotReply(req, map[string]any{"accepted": true, "next_offset": fmt.Sprint(receipt.Total), "installed_index": fmt.Sprint(receipt.Index)})
}
func (x *Service) installFailed(err error) (peerprotocol.Message, error) {
	_, e := x.core.fail(err)
	x.publish()
	return peerprotocol.Message{}, e
}

// snapshotSend runs after each owner event, never alongside another flight to
// that peer. Existing one-slot peer workers and 50..400 ms backoff are reused.
func (x *Service) snapshotSend() error {
	if x.snapshots == nil {
		return nil
	}
	st := x.core.Status()
	now := x.clock.Now()
	x.snapshots.incoming.Fence(now, st.Term, st.ApplyEpoch, st.Leader)
	if st.Role != Leader {
		x.snapshots.flights = map[string]*snapshotFlight{}
		return nil
	}
	for id, p := range x.peers {
		f := x.snapshots.flights[id]
		if f != nil && (f.term != st.Term || f.activeGeneration != x.core.generation) {
			delete(x.snapshots.flights, id)
			f = nil
		}
		progress := x.core.progress[id]
		if f == nil && (progress.NextIndex > x.core.baseIndex || x.core.active[id].Envelope().RPCID != "" || p.busy) {
			continue
		}
		if p.busy || now < p.retryAt || p.attempted && p.lastAttempt == now {
			continue
		}
		if f == nil {
			source := x.storage.(snapshotStorage)
			gen, image, err := source.PublishedSnapshot()
			if err != nil {
				return errors.Join(ErrSnapshotSource, err)
			}
			if gen != x.core.generation {
				return ErrSnapshotSource
			}
			transfer, err := x.snapshots.factory(x.cfg, id, gen, image, source.State(), progress.NextIndex, progress.MatchIndex, 64*1024)
			if err != nil {
				return errors.Join(ErrSnapshotSource, err)
			}
			f = &snapshotFlight{transfer: transfer, term: st.Term, generation: gen, activeGeneration: gen}
			x.snapshots.flights[id] = f
		}
		req, err := f.transfer.NextSnapshot(st.Term, f.generation)
		if err != nil {
			return err
		}
		if !p.admit(now) {
			continue
		}
		x.executionRPC("rpc-request", req, peerprotocol.Message{})
		p.jobs <- req
	}
	return nil
}
func (x *Service) snapshotResponse(r result) error {
	// Always process valid higher terms through the existing M05 durable path,
	// including replies whose old transfer is no longer eligible for progress.
	e, err := x.core.Response(x.clock.Now(), r.request, r.response)
	if _, err = x.effects(e, err); err != nil {
		return err
	}
	f := x.snapshots.flights[r.peer]
	if f == nil || x.core.state.Role != Leader || f.term != x.core.state.Term || f.activeGeneration != x.core.generation {
		return nil
	}
	if err = f.transfer.Observe(x.core.state.Term, f.generation, r.response); err != nil {
		return err
	}
	next, match, finished := f.transfer.Coordinates()
	if finished {
		p := x.core.progress[r.peer]
		if match < p.MatchIndex || next <= match || next > x.core.state.LastIndex+1 {
			return ErrInput
		}
		p.NextIndex = next
		p.MatchIndex = match
		x.core.progress[r.peer] = p
		x.executionProgress(r.peer, match)
		delete(x.snapshots.flights, r.peer)
		e, err = x.core.maybeCommit()
		_, err = x.effects(e, err)
		return err
	}
	return nil
}
