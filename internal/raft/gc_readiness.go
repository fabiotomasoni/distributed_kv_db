package raft

import (
	"context"
	"errors"
	"reflect"
	"sort"

	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var ErrGCReadiness = errors.New("raft: GC read-only readiness unavailable or interrupted")

// These detached observations are NOT pins, retirement leases or deletion
// tickets. Unknown consumers remain unknown; every generation is preserved.
type GCReferenceObservation struct {
	Kind, Peer, Generation string
	RegisteredGCPin        bool
}
type GCOwnerObservation struct {
	OwnerVersion        uint64
	VersionExhausted    bool
	Status              Status
	Generation, Session string
	Sequence            uint64
	Writer              wal.Status
	IncomingBytes       int
	Publishing          bool
	References          []GCReferenceObservation
}
type GCReadiness struct {
	Retention                         snapshot.GCRetentionObservation
	Conditions                        []string
	GenerationStates                  map[string]string
	Before, After                     GCOwnerObservation
	Inventory                         snapshot.GCPlan
	OwnerStable, InventoryCoherent    bool
	WriterActive, ReferencesComplete  bool
	Blockers, Unobservable, Protected []string
	InventoryError                    string
	// No eligible flag, executable ticket or deletion paths exist in this type.
}
type gcReadinessRequest struct {
	ctx   context.Context
	reply chan GCOwnerObservation
}
type gcReadinessRuntime struct {
	version   uint64
	exhausted bool
	root      string
	requests  chan gcReadinessRequest
	slot      chan struct{}
}

func (x *Service) gcReadinessChannel() <-chan gcReadinessRequest {
	if x.gcReadiness == nil {
		return nil
	}
	return x.gcReadiness.requests
}

// Called ONLY by the serial owner. No filesystem I/O, publication, scheduling,
// progress acknowledgment or application action. The owner event skips effects.
func (x *Service) gcOwnerObservation() GCOwnerObservation {
	st := x.storage.Status()
	view := GCOwnerObservation{OwnerVersion: x.gcReadiness.version, VersionExhausted: x.gcReadiness.exhausted, Status: x.core.Status(), Generation: x.core.generation, Session: x.core.epoch, Sequence: x.core.sequence, Writer: st}
	view.References = append(view.References, GCReferenceObservation{Kind: "writer", Generation: st.Generation})
	if x.liveSwitch != nil {
		view.Publishing = x.liveSwitch.active != nil
	}
	if x.snapshots != nil {
		view.IncomingBytes = x.snapshots.incoming.Bytes()
		for id, f := range x.snapshots.flights {
			view.References = append(view.References, GCReferenceObservation{Kind: "transfer_memory_source", Peer: id, Generation: f.generation})
		}
	}
	for id, p := range x.peers {
		if p.busy {
			view.References = append(view.References, GCReferenceObservation{Kind: "rpc_worker_unclassified", Peer: id})
		}
	}
	if view.IncomingBytes != 0 {
		view.References = append(view.References, GCReferenceObservation{Kind: "incoming_memory_image"})
	}
	if view.Publishing {
		view.References = append(view.References, GCReferenceObservation{Kind: "switch_preparation", Generation: view.Generation})
	}
	sort.Slice(view.References, func(i, j int) bool {
		a, b := view.References[i], view.References[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Peer < b.Peer
	})
	return view
}
func (x *Service) gcSample(ctx context.Context) (GCOwnerObservation, error) {
	if ctx == nil || ctx.Err() != nil {
		return GCOwnerObservation{}, ErrGCReadiness
	}
	req := gcReadinessRequest{ctx: ctx, reply: make(chan GCOwnerObservation, 1)}
	x.mu.Lock()
	if x.closed || !x.started {
		x.mu.Unlock()
		return GCOwnerObservation{}, ErrClosed
	}
	select {
	case x.gcReadiness.requests <- req:
		x.mu.Unlock()
	default:
		x.mu.Unlock()
		return GCOwnerObservation{}, ErrFull
	}
	select {
	case view := <-req.reply:
		return view, nil
	case <-ctx.Done():
		return GCOwnerObservation{}, ctx.Err()
	case <-x.done:
		return GCOwnerObservation{}, ErrClosed
	}
}

// ObserveGCForTesting is explicitly enabled only on prepared private temporary
// v2 test roots. At most one observation (including filesystem reads) per owner.
// Inventory scanning/replay occurs OUTSIDE the event owner and all Raft locks.
// Changes or interruption yield uncertainty, never an authorization or retry loop.
func (x *Service) ObserveGCForTesting(ctx context.Context) (GCReadiness, error) {
	return x.observeGCForTesting(ctx, nil)
}
func (x *Service) observeGCForTesting(ctx context.Context, between func() error) (GCReadiness, error) {
	if x.gcReadiness == nil || ctx == nil {
		return gcDenied(), ErrGCReadiness
	}
	select {
	case x.gcReadiness.slot <- struct{}{}:
		defer func() { <-x.gcReadiness.slot }()
	default:
		return gcDenied(), ErrFull
	}
	before, e := x.gcSample(ctx)
	if e != nil {
		return gcDenied(), e
	}
	result := gcDenied()
	result.Before = before
	result.WriterActive = !before.Writer.Closed
	result.Conditions = []string{"explicit_temporary_v2_test_capability", "no_executor_or_retirement_capability"}
	// Known=false is deliberate: runtime references are NOT registered H.3 pins.
	result.Inventory, e = snapshot.InspectGC(ctx, x.gcReadiness.root, x.cfg, snapshot.GCReferences{Known: false, Epoch: before.Session})
	if e == nil {
		result.Retention, e = snapshot.ObserveGCRetention(ctx, x.cfg, result.Inventory)
	}
	if e != nil {
		result.InventoryError = e.Error()
	}
	if between != nil {
		if err := between(); err != nil {
			result.Blockers = append(result.Blockers, "observation_interrupted")
			return result, err
		}
	}
	after, afterErr := x.gcSample(ctx)
	result.After = after
	result.OwnerStable = afterErr == nil && !before.VersionExhausted && !after.VersionExhausted && gcOwnerEqual(before, after)
	result.InventoryCoherent = e == nil && result.Inventory.Observation != "" && result.OwnerStable
	if result.Inventory.ObservedGeneration != before.Generation {
		result.InventoryCoherent = false
		result.Blockers = append(result.Blockers, "manifest_owner_mismatch")
	} else {
		result.Conditions = append(result.Conditions, "current_selection_matches_owner")
	}
	result.GenerationStates = map[string]string{}
	for _, g := range result.Inventory.Generations {
		state := "retained_no_runtime_certificate"
		if !g.Valid || g.Staging {
			state = "incomplete_or_corrupt_preserve"
		} else if g.Name == before.Generation {
			state = "selected_writer_protected"
		}
		result.GenerationStates[g.Name] = state
	}
	result.Blockers = append(result.Blockers, "runtime_reference_registry_not_implemented")
	if result.WriterActive {
		result.Blockers = append(result.Blockers, "writer_active_busy")
	}
	if !result.OwnerStable {
		result.Blockers = append(result.Blockers, "owner_changed_or_unavailable")
	}
	if !result.InventoryCoherent {
		result.Blockers = append(result.Blockers, "inventory_not_proven_coherent")
	}
	if before.Publishing || before.IncomingBytes != 0 {
		result.Blockers = append(result.Blockers, "publication_or_install_in_progress")
	}
	result.Blockers = append(result.Blockers, result.Inventory.Blockers...)
	result.Blockers = append(result.Blockers, result.Retention.Blockers...)
	result.Unobservable = []string{"unified_runtime_pin_epoch", "old_writer_close_certificate", "quarantine_registry", "untracked_external_consumers", "publication_during_owner_io", "atomic_runtime_retiring_fence"}
	for _, f := range result.Inventory.Files {
		result.Protected = append(result.Protected, f.Path)
	}
	sort.Strings(result.Blockers)
	if afterErr != nil {
		return result, afterErr
	}
	if e != nil {
		return result, e
	}
	return result, nil
}
func gcOwnerEqual(a, b GCOwnerObservation) bool {
	// Timer deadlines are not authority/reference changes. Progress, term, role,
	// generation, WAL sequence, apply epoch/cursors and actual busy refs ARE.
	a.Status.ElectionDeadline = 0
	b.Status.ElectionDeadline = 0
	a.Status.HeartbeatDeadline = 0
	b.Status.HeartbeatDeadline = 0
	return reflect.DeepEqual(a, b)
}

func gcDenied() GCReadiness {
	return GCReadiness{Blockers: []string{"runtime_deletion_not_authorized"}, Protected: []string{"."}}
}
