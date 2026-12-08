package faultsim

import (
	"context"
	"encoding/json"
	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
)

type captureMachine struct {
	started  bool
	delegate applier.Machine
	kv       *statemachine.Machine
	image    statemachine.StateImage
	calls    uint64
}

func (m *captureMachine) Apply(c statemachine.Command) statemachine.Result {
	m.started = true
	before := m.kv.CallsForDiagnostics()
	r := m.delegate.Apply(c)
	m.calls = m.kv.CallsForDiagnostics() - before
	m.image = m.kv.CopyState()
	return r
}

// Execution is additive diagnostic evidence. The legacy M12 manifest is unchanged.
func Execution(ctx context.Context, s Scenario, replay *Manifest, observe Observer) (Manifest, checktrace.Trace, error) {
	if replay != nil {
		raw, err := replay.Bytes()
		if err != nil {
			return Manifest{}, checktrace.Trace{}, err
		}
		checked, err := ReadManifest(raw)
		if err != nil || replay.SHA != checked.SHA {
			return Manifest{}, checktrace.Trace{}, ErrInput
		}
		replay = &checked
		s = checked.Scenario
	}
	c, err := config.Parse(s.Configs[0])
	if err != nil {
		return Manifest{}, checktrace.Trace{}, err
	}
	t := checktrace.Trace{Version: checktrace.Version, ClusterID: c.ClusterID(), ConfigHash: c.Hash(), Model: s.Model, Provenance: "observed", ReplayID: s.ID}
	if replay != nil {
		t.Provenance = "replay-derived"
		t.ReplayID = replay.SHA
	}
	m, err := execute(ctx, s, replay, observe, &t)
	t.Complete = err == nil
	return m, t, err
}
func (r *runner) emit(e checktrace.Event) {
	if r.detailed == nil {
		return
	}
	if len(r.detailed.Events) >= checktrace.MaxEvents {
		r.failure = ErrLimit
		return
	}
	e.Sequence = uint64(len(r.detailed.Events) + 1)
	e.At = r.now
	e.ClusterID = r.detailed.ClusterID
	if member(e.Node) {
		n := r.nodes[index(e.Node)]
		if n != nil {
			e.Incarnation = uint64(n.incarnation)
			if n.core != nil {
				e.Role = string(n.core.Status().Role)
			}
		}
	}
	// Copies detach mutable state and payloads before the next scheduler step.
	raw, err := json.Marshal(e)
	if err != nil {
		r.failure = ErrInput
		return
	}
	r.detailedBytes += len(raw)
	if r.detailedBytes > checktrace.MaxBytes-4096 {
		r.failure = ErrLimit
		return
	}
	var copied checktrace.Event
	if json.Unmarshal(raw, &copied) != nil {
		r.failure = ErrInput
		return
	}
	r.detailed.Events = append(r.detailed.Events, copied)
}
