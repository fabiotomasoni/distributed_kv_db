package raft

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/committed"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// ExecutionObserver is a trusted, finite, thread-safe sink, restricted to opted-in
// managed temporary test roots. It must copy input, perform no I/O, never call
// the service and never block. Its absence preserves the ordinary runtime.
type ExecutionObserver struct {
	Incarnation uint64
	Observe     func(checktrace.Event)
}

func (x *Service) executionBase(kind string) checktrace.Event {
	s := x.core.Status()
	return checktrace.Event{Kind: kind, Node: x.cfg.NodeID(), ClusterID: x.cfg.ClusterID(), Incarnation: x.execution.Incarnation, Epoch: s.ApplyEpoch, Role: string(s.Role), Term: s.Term, ObservedTerm: s.Term, Commit: s.CommitIndex, Scheduled: s.ScheduledApplyIndex, Applied: s.LastApplied}
}
func (x *Service) executionEvent(kind string) {
	if x.execution == nil {
		return
	}
	e := x.executionBase(kind)
	state := x.storage.State()
	e.State = &state
	x.execution.Observe(e)
}
func (x *Service) executionPersist() {
	if x.execution == nil {
		return
	}
	state := x.storage.State()
	for _, e := range state.Entries {
		x.executionHistory[e.Index] = e
	}
	e := x.executionBase("persist")
	e.State = &state
	e.Barrier = "file-sync"
	x.execution.Observe(e)
}
func (x *Service) executionRecovery(e checktrace.Event) {
	e.Node = x.cfg.NodeID()
	e.ClusterID = x.cfg.ClusterID()
	e.Incarnation = x.execution.Incarnation
	if e.State != nil {
		for _, v := range e.State.Entries {
			x.executionHistory[v.Index] = v
		}
	}
	if e.Kind == "restore" {
		e.Generation = x.storage.Status().Generation
		e.Attestation = checktrace.Attest(e, x.cfg.Hash(), "observed")
	}
	x.execution.Observe(e)
}
func (x *Service) executionRPC(kind string, req, res peerprotocol.Message) {
	if x.execution == nil {
		return
	}
	e := x.executionBase(kind)
	env := req.Envelope()
	e.RPC = env.RPCID
	e.Request = req.Bytes()
	e.Peer = env.To
	if kind == "rpc-deliver" || kind == "peer-response" {
		e.Peer = env.From
	}
	if kind == "peer-response" || kind == "peer-received" {
		e.Wire = res.Bytes()
		e.Term = res.Envelope().Term
	}
	x.execution.Observe(e)
}
func (x *Service) executionPublication(stage string) {
	if x.execution == nil {
		return
	}
	if stage == "begin" {
		x.executionPublicationCounter++
		x.executionPublicationGeneration = ""
	}
	if stage == "writer-active" {
		x.executionPublicationGeneration = x.storage.Status().Generation
	}
	e := x.executionBase("publication")
	e.RequestID = fmt.Sprintf("publication-%d-%d", x.execution.Incarnation, x.executionPublicationCounter)
	e.Generation = x.executionPublicationGeneration
	e.Barrier = stage
	x.execution.Observe(e)
}
func (x *Service) executionSnapshot(kind string) {
	if x.execution == nil {
		return
	}
	store := x.storage.(snapshotStorage)
	e := x.executionBase(kind)
	e.RequestID = fmt.Sprintf("publication-%d-%d", x.execution.Incarnation, x.executionPublicationCounter)
	state := store.State()
	e.State = &state
	e.Snapshot = store.SnapshotImage()
	e.Generation = store.Status().Generation
	e.Index = state.BaseIndex
	e.Term = state.BaseTerm
	prefix := make([]storageformat.LogEntry, 0, e.Index)
	for i := uint64(1); i <= e.Index; i++ {
		v, ok := x.executionHistory[i]
		if !ok {
			prefix = nil
			break
		}
		prefix = append(prefix, v)
	}
	e.PrefixSHA, _ = checktrace.PrefixDigest(prefix, e.Index)
	e.Attestation = checktrace.Attest(e, x.cfg.Hash(), "observed")
	x.execution.Observe(e)
}
func (x *Service) executionProgress(peer string, match uint64) {
	if x.execution == nil {
		return
	}
	e := x.executionBase("snapshot-progress")
	e.Peer = peer
	e.Index = match
	x.execution.Observe(e)
}

// Contexts are detached before TrySubmit; only the real owner worker consumes
// them. No worker reads Core, Store or a live coordinator clock.
type executionMachine struct {
	machine *snapshot.Machine
	observe func(checktrace.Event)
	mu      sync.Mutex
	entries map[uint64]checktrace.Event
	next    uint64
}

func (x *Service) executionWrap(m *snapshot.Machine, next uint64) applier.Machine {
	if x.execution == nil {
		return m
	}
	o := &executionMachine{machine: m, observe: x.execution.Observe, entries: map[uint64]checktrace.Event{}, next: next}
	x.executionMachine = o
	return o
}
func (x *Service) executionSchedule(entry storageformat.LogEntry) {
	if x.execution == nil {
		return
	}
	e := x.executionBase("apply-start")
	e.Entry = &entry
	e.Index = entry.Index
	e.Term = entry.Term
	e.Scheduled = entry.Index
	e.Applied = entry.Index - 1
	o := x.executionMachine
	o.mu.Lock()
	o.entries[entry.Index] = e
	o.mu.Unlock()
}
func (o *executionMachine) Apply(c statemachine.Command) statemachine.Result {
	index := o.next + 1
	o.mu.Lock()
	e := o.entries[index]
	delete(o.entries, index)
	o.mu.Unlock()
	o.observe(e)
	before := o.machine.CallsForDiagnostics()
	actual := o.machine.Apply(c)
	calls := o.machine.CallsForDiagnostics() - before
	value, original, err := committed.DecodeSessionResult(actual, index)
	if err == nil {
		image := o.machine.KVForDiagnostics()
		e.Kind = "apply-done"
		e.Applied = index
		e.KV = &image
		e.KVCalls = &calls
		e.Result = &checktrace.Result{Original: original, Value: value}
		o.observe(e)
	}
	o.next = index
	return actual
}

// ObserveHTTP is called with the status used by the existing final HTTP check,
// after encoding the response. It neither fences nor changes the outcome.
func (x *Service) ObserveHTTP(ctx context.Context, checked Status, result WriteOutcome, kind string, command, response []byte, writeErr error) {
	if x.execution == nil {
		return
	}
	e := checktrace.Event{Kind: "http", Node: x.cfg.NodeID(), ClusterID: x.cfg.ClusterID(), Incarnation: x.execution.Incarnation, RequestID: checktrace.Request(ctx), Role: string(checked.Role), ObservedTerm: checked.Term, Term: result.Applied.Term, Index: result.Applied.Index, Commit: checked.CommitIndex, Applied: checked.LastApplied, Request: command, Wire: response, Outcome: result.Outcome, Code: kind}
	if writeErr != nil {
		e.Kind = "response-lost"
		e.Outcome = Unknown
	}
	e.Acknowledged = e.Outcome == Completed && writeErr == nil
	if result.Applied.Index > 0 {
		e.Result = &checktrace.Result{Original: result.ResultIndex, Value: result.Applied.Result}
	}
	e.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(append([]byte(kind+"\x00"), command...)))
	x.execution.Observe(e)
}

func (x *Service) ExecutionObserved() bool { return x.execution != nil }
