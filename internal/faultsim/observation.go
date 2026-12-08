package faultsim

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// Observation is a detached view at a scheduler boundary, not a wire/Sync trace.
// State is the last successfully accepted storage checkpoint (not uncertain I/O).
// Offline nodes carry no volatile status. No snapshot prefix is reconstructed.
type Observation struct {
	Event, At  uint64
	Provenance string
	Nodes      [3]ObservedNode
}
type ObservedNode struct {
	Node        string
	Incarnation int
	State       wal.State
	Status      *raft.Status
}

// Observer runs synchronously outside the core and owns its detached argument.
// It must bound retained evidence and return ErrLimit on exhaustion.
type Observer func(Observation) error

func RunObserved(ctx context.Context, s Scenario, observe Observer) (Manifest, error) {
	if observe == nil {
		return Manifest{}, ErrInput
	}
	return execute(ctx, s, nil, observe, nil)
}
func ReplayObserved(ctx context.Context, m Manifest, observe Observer) (Manifest, error) {
	if observe == nil {
		return Manifest{}, ErrInput
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return Manifest{}, err
	}
	checked, err := ReadManifest(raw)
	if err != nil {
		return Manifest{}, err
	}
	return execute(ctx, checked.Scenario, &checked, observe, nil)
}
func (r *runner) observe(observer Observer, event uint64) error {
	o := Observation{Event: event, At: r.now, Provenance: "observed"}
	if r.replay != nil {
		o.Provenance = "replay-derived"
	}
	for i, n := range r.nodes {
		state := n.state
		state.Entries = append([]storageformat.LogEntry(nil), n.state.Entries...)
		for j := range state.Entries {
			state.Entries[j].Raw = bytes.Clone(state.Entries[j].Raw)
		}
		v := ObservedNode{Node: n.cfg.NodeID(), Incarnation: n.incarnation, State: state}
		if n.core != nil {
			status := n.core.Status()
			v.Status = &status
		}
		o.Nodes[i] = v
	}
	return observer(o)
}
