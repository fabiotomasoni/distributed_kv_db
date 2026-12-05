package safetycheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func frames() Evidence {
	e := Evidence{ReplayID: "synthetic-negative-seed-7", Complete: true}
	for f := 0; f < 2; f++ {
		o := faultsim.Observation{Event: uint64(f + 1), At: uint64(f), Provenance: "observed"}
		for i := range o.Nodes {
			entry := storageformat.LogEntry{Index: 1, Term: 1, Raw: []byte(`{"index":"1","term":"1","kind":"noop"}`)}
			state := wal.State{HardState: storageformat.HardState{Term: uint64(f + 1), Vote: "n1"}, CommitIndex: 1, Entries: []storageformat.LogEntry{entry}}
			status := &raft.Status{Role: raft.Follower, Term: uint64(f + 1), CommitIndex: 1, ScheduledApplyIndex: 1, LastApplied: 1, LastIndex: 1, ApplyEpoch: 1}
			if i == 0 {
				status.Role = raft.Leader
			}
			o.Nodes[i] = faultsim.ObservedNode{Node: fmt.Sprint("n", i+1), Incarnation: 1, State: state, Status: status}
		}
		e.Frames = append(e.Frames, o)
	}
	return e
}
func finding(t *testing.T, r Report, p string) Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.Property == p {
			return f
		}
	}
	t.Fatal("missing property", p)
	return Finding{}
}
func TestPositiveScopedResultsAndReadOnly(t *testing.T) {
	e := frames()
	before, _ := json.Marshal(e)
	r := Check(context.Background(), e)
	after, _ := json.Marshal(e)
	if !bytes.Equal(before, after) || r.Status != Inconclusive {
		t.Fatal("mutation or unsupported property promoted", r)
	}
	for _, p := range properties[:6] {
		if f := finding(t, r, p); f.Status != Pass {
			t.Fatal(f)
		}
	}
	for _, p := range properties[6:] {
		if finding(t, r, p).Status != Inconclusive {
			t.Fatal(p)
		}
	}
	again, _ := json.Marshal(Check(context.Background(), e))
	first, _ := json.Marshal(r)
	if !bytes.Equal(first, again) {
		t.Fatal("nondeterministic report")
	}
}
func TestConcreteCounterexamples(t *testing.T) {
	cases := []struct {
		name, property string
		index          uint64
		mutate         func(*Evidence)
	}{
		{"two-leaders", "INV-01", 0, func(e *Evidence) { e.Frames[1].Nodes[1].Status.Role = raft.Leader }},
		{"log-matching", "INV-02", 1, func(e *Evidence) {
			e.Frames[1].Nodes[1].State.Entries[0].Raw = []byte(`{"index":"1","term":"1","kind":"read","command":{"key":"x"}}`)
		}},
		{"leader-forgets-committed", "INV-03", 1, func(e *Evidence) {
			n := &e.Frames[1].Nodes[0]
			n.State.Entries = nil
			n.State.CommitIndex = 0
			n.Status.LastIndex = 0
			n.Status.CommitIndex = 0
			n.Status.LastApplied = 0
			n.Status.ScheduledApplyIndex = 0
		}},
		{"committed-rewrite", "INV-04/prefix", 1, func(e *Evidence) {
			e.Frames[1].Nodes[1].State.Entries[0].Raw = []byte(`{"index":"1","term":"1","kind":"read","command":{"key":"x"}}`)
		}},
		{"uncommitted-apply", "INV-04/cursors", 1, func(e *Evidence) { e.Frames[1].Nodes[0].Status.CommitIndex = 0 }},
		{"scheduled-out-of-order", "INV-04/cursors", 1, func(e *Evidence) { e.Frames[1].Nodes[0].Status.ScheduledApplyIndex = 0 }},
		{"commit-beyond-log", "INV-04/prefix", 2, func(e *Evidence) { e.Frames[1].Nodes[0].State.CommitIndex = 2 }},
		{"term-regression", "INV-05", 1, func(e *Evidence) { e.Frames[1].Nodes[0].State.HardState.Term = 0 }},
		{"vote-change", "INV-05", 0, func(e *Evidence) {
			n := &e.Frames[1].Nodes[0]
			n.State.HardState.Term = 1
			n.State.HardState.Vote = "n2"
		}},
		{"vote-cleared", "INV-05", 0, func(e *Evidence) { n := &e.Frames[1].Nodes[0]; n.State.HardState.Term = 1; n.State.HardState.Vote = "" }},
		{"apply-regression", "INV-05", 0, func(e *Evidence) { e.Frames[1].Nodes[0].Status.LastApplied = 0 }},
		{"restart-commit-loss", "INV-05", 0, func(e *Evidence) {
			n := &e.Frames[1].Nodes[0]
			n.Incarnation++
			n.State.CommitIndex = 0
			n.Status = nil
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := frames()
			c.mutate(&e)
			r := Check(context.Background(), e)
			f := finding(t, r, c.property)
			if r.Status != Fail || f.Status != Fail || f.Event != 2 || f.Index != c.index || len(f.Nodes) == 0 || f.Expected == "" || f.Observed == "" || f.FirstDivergence == "" || f.ReplayID != e.ReplayID {
				t.Fatal("counterexample not diagnosed", r, f)
			}
			t.Logf("COUNTEREXAMPLE %+v", f)
		})
	}
}
func TestInsufficientTraceAndCancellation(t *testing.T) {
	for _, kind := range []string{"empty", "missing-id", "unordered", "provenance", "incomplete", "malformed", "canceled", "budget"} {
		t.Run(kind, func(t *testing.T) {
			e := frames()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "empty":
				e.Frames = nil
			case "missing-id":
				e.ReplayID = ""
			case "unordered":
				e.Frames[1].Event = 1
			case "provenance":
				e.Frames[0].Provenance = "guessed"
			case "incomplete":
				e.Complete = false
			case "malformed":
				e.Frames[0].Nodes[0].State.Entries[0].Index = 3
			case "canceled":
				cancel()
			case "budget":
				e.Frames = make([]faultsim.Observation, 10001)
			}
			r := Check(ctx, e)
			if r.Status != Inconclusive {
				t.Fatal(r)
			}
			for _, f := range r.Findings {
				if f.Status != Inconclusive {
					t.Fatal("unsupported PASS", f)
				}
			}
		})
	}
	e := frames()
	e.Complete = false
	e.Frames[1].Nodes[0].Status.CommitIndex = 0
	if Check(context.Background(), e).Status != Fail {
		t.Fatal("incomplete collection masked concrete violation")
	}
}
func TestSnapshotAbsoluteIndicesGhostAndRestart(t *testing.T) {
	e := frames()
	// All nodes compact away the observed committed prefix. Equality of snapshot
	// index/term is not equality of command history; neither matching nor leader
	// completeness may claim PASS using only this metadata.
	for i := range e.Frames[1].Nodes {
		n := &e.Frames[1].Nodes[i]
		n.State.BaseIndex = 1
		n.State.BaseTerm = 1
		n.State.Entries = nil
		n.Incarnation++
		n.Status.ApplyEpoch++
	}
	r := Check(context.Background(), e)
	for _, p := range []string{"INV-02", "INV-03", "INV-04/prefix"} {
		if finding(t, r, p).Status != Inconclusive {
			t.Fatal(p, r)
		}
	}
	if finding(t, r, "INV-04/cursors").Status != Pass {
		t.Fatal(r)
	}
	e.Frames[1].Nodes[0].State.BaseTerm = 2
	if finding(t, Check(context.Background(), e), "INV-03").Status != Fail {
		t.Fatal("ghost snapshot boundary mismatch ignored")
	}
	// Exact max boundary with no suffix must not wrap or index from zero.
	e = frames()
	for f := range e.Frames {
		for i := range e.Frames[f].Nodes {
			n := &e.Frames[f].Nodes[i]
			n.State.BaseIndex = math.MaxUint64
			n.State.BaseTerm = 1
			n.State.Entries = nil
			n.State.CommitIndex = math.MaxUint64
			n.Status.LastIndex = math.MaxUint64
			n.Status.CommitIndex = math.MaxUint64
			n.Status.LastApplied = math.MaxUint64
			n.Status.ScheduledApplyIndex = math.MaxUint64
		}
	}
	if finding(t, Check(context.Background(), e), "INV-04/cursors").Status != Pass {
		t.Fatal("max absolute boundary")
	}
}
func TestObservedM12ReplayCompatibilityAndNegatives(t *testing.T) {
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, seed := range []uint64{7, 42, 117} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			s, err := faultsim.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			s.Seed = seed
			prefix := s
			prefix.Deadline = 1100
			prefix.Events = prefix.Events[:2]
			pre, err := faultsim.Run(ctx, prefix)
			if err != nil || len(pre.History) != 1 {
				t.Fatal("leader precondition", err)
			}
			s.Events[2].Node = pre.History[0].Node
			s.Events[4].Node = pre.History[0].Node
			ordinary, err := faultsim.Run(ctx, s)
			if err != nil {
				t.Fatal(err)
			}
			e := Evidence{ReplayID: ordinary.SHA, Complete: true}
			observed, err := faultsim.RunObserved(ctx, s, func(o faultsim.Observation) error { e.Frames = append(e.Frames, o); return nil })
			if err != nil {
				t.Fatal(err)
			}
			a, _ := ordinary.Bytes()
			b, _ := observed.Bytes()
			if !bytes.Equal(a, b) {
				t.Fatal("observation changed M12 manifest")
			}
			r := Check(ctx, e)
			if r.Status == Fail {
				t.Fatal(r)
			}
			for _, p := range properties[:6] {
				if finding(t, r, p).Status != Pass {
					t.Fatal("missing M12 comparison", p, r)
				}
			}
			replay, err := Replay(ctx, ordinary)
			if err != nil {
				t.Fatal(err)
			}
			if r.Provenance != "observed" || replay.Provenance != "replay-derived" {
				t.Fatal("provenance lost", r.Provenance, replay.Provenance)
			}
			a, _ = json.Marshal(r.Findings)
			b, _ = json.Marshal(replay.Findings)
			if !bytes.Equal(a, b) {
				t.Fatal("replay diagnostic changed")
			}
			// Corrupt detached evidence only, never the simulated node or its storage.
			last := len(e.Frames) - 1
			e.Frames[last].Nodes[0].Status.LastApplied = e.Frames[last].Nodes[0].Status.CommitIndex + 1
			if finding(t, Check(ctx, e), "INV-04/cursors").Status != Fail {
				t.Fatal("real trace negative not detected")
			}
			ordinary.Trace[5].StateSHA = "altered"
			sealed, _ := ordinary.Bytes()
			ordinary, err = faultsim.ReadManifest(sealed)
			if err != nil {
				t.Fatal(err)
			}
			partial, err := Replay(ctx, ordinary)
			if !errors.Is(err, faultsim.ErrDivergence) || partial.Status != Inconclusive {
				t.Fatal("divergent replay promoted", partial, err)
			}
			t.Logf("seed=%d observations=%d report=%s", seed, len(e.Frames), r.Status)
		})
	}
}
func TestObserverCannotAliasCoreAndLimit(t *testing.T) {
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a, err := faultsim.Run(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := faultsim.RunObserved(ctx, s, func(o faultsim.Observation) error {
		for _, n := range o.Nodes {
			if n.Status != nil {
				n.Status.Term = 999
			}
			for _, e := range n.State.Entries {
				if len(e.Raw) > 0 {
					e.Raw[0] = '!'
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ar, _ := a.Bytes()
	br, _ := b.Bytes()
	if !bytes.Equal(ar, br) {
		t.Fatal("observer aliases core")
	}
	limited, err := faultsim.RunObserved(ctx, s, func(faultsim.Observation) error { return faultsim.ErrLimit })
	if !errors.Is(err, faultsim.ErrLimit) || limited.Outcome != "inconclusive" {
		t.Fatal(limited.Outcome, err)
	}
}

func TestOldLeaderIsNotAFutureLeaderForLateCommit(t *testing.T) {
	e := frames()
	for f := range e.Frames {
		for i := range e.Frames[f].Nodes {
			n := &e.Frames[f].Nodes[i]
			n.State.HardState.Term = 3
			n.Status.Term = 3
			if i == 1 {
				n.State.HardState.Term = 2
				n.State.HardState.Vote = "n2"
				n.State.CommitIndex = 0
				n.State.Entries = nil
				n.Status.Term = 2
				n.Status.LastIndex = 0
				n.Status.CommitIndex = 0
				n.Status.LastApplied = 0
				n.Status.ScheduledApplyIndex = 0
				if f == 1 {
					n.Status.Role = raft.Leader
				}
			}
		}
	}
	// Entry term1 is first observed committed in term3. A lingering term2 leader
	// is not a FUTURE leader relative to that commit, regardless of entry term.
	r := Check(context.Background(), e)
	if f := finding(t, r, "INV-03"); f.Status != Inconclusive {
		t.Fatal("entry term confused with commit-observation term", f)
	}
}

func TestOneCommittedSampleCannotProvePrefixImmutability(t *testing.T) {
	e := frames()
	e.Frames = e.Frames[:1]
	for i := 1; i < 3; i++ {
		n := &e.Frames[0].Nodes[i]
		n.State.Entries = nil
		n.State.CommitIndex = 0
		n.Status = nil
	}
	if f := finding(t, Check(context.Background(), e), "INV-04/prefix"); f.Status != Inconclusive {
		t.Fatal("single sample promoted", f)
	}
}
