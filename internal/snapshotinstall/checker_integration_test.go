//go:build darwin

package snapshotinstall

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/safetycheck"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func checkerM13Trace(t *testing.T) checktrace.Trace {
	t.Helper()
	c := cfg(t, "n1")
	trace := checktrace.Trace{Version: 1, ClusterID: c.ClusterID(), ConfigHash: c.Hash(), ReplayID: "m14-m13-real-compaction-install-restart-seed13", Model: "ObservedProcess", Provenance: "observed"}
	var mu sync.Mutex
	emit := func(e checktrace.Event) {
		mu.Lock()
		defer mu.Unlock()
		e.Sequence = uint64(len(trace.Events) + 1)
		e.At = e.Sequence
		e.ClusterID = c.ClusterID()
		raw, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		var copy checktrace.Event
		if json.Unmarshal(raw, &copy) != nil {
			panic("event copy")
		}
		trace.Events = append(trace.Events, copy)
	}
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	w, err := wal.BootstrapSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: "n1", ConfigHash: c.Hash()})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := storageformat.EncodeSnapshot(storageformat.Snapshot{ClusterID: c.ClusterID(), ConfigHash: c.Hash()})
	if err != nil {
		t.Fatal(err)
	}
	generation := "gen-1"
	inc := uint64(1)
	sourceObserver := func(e checktrace.Event) {
		e.Node = "n1"
		e.Incarnation = inc
		e.Generation = generation
		e.ClusterID = c.ClusterID()
		if e.Kind == "snapshot" {
			e.Attestation = checktrace.Attest(e, c.Hash(), "observed")
		}
		emit(e)
	}
	if _, err := snapshot.RecoverCommittedObserved(deadline(t), c, empty, w.State(), 1, sourceObserver); err != nil {
		t.Fatal(err)
	}
	rows := []json.RawMessage{}
	for _, e := range history() {
		rows = append(rows, e.Raw)
	}
	raw, _ := json.Marshal(map[string]any{"hard_state": map[string]any{"current_term": "5", "voted_for": "n1"}, "replace_suffix": map[string]any{"from_index": "1", "entries": rows}, "commit_index": "10"})
	if _, err = w.Append(raw); err != nil {
		t.Fatal(err)
	}
	full := w.State()
	sourceObserver(checktrace.Event{Kind: "persist", State: &full, Barrier: "file-sync"})
	inc = 2
	if _, err := snapshot.RecoverCommittedObserved(deadline(t), c, empty, full, 1, sourceObserver); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	// A real capture at S=4 may be older than the current applied boundary10.
	captured := makeImage(t, c, history(), 4)
	p, err := snapshot.OpenPersistence(root, c)
	if err != nil {
		t.Fatal(err)
	}
	generation, err = p.Publish(deadline(t), captured)
	if err != nil {
		t.Fatal(err)
	}
	disk, err := p.Recover(deadline(t))
	if err != nil {
		t.Fatal(err)
	}
	prefix, err := checktrace.PrefixDigest(full.Entries[:4], 4)
	if err != nil {
		t.Fatal(err)
	}
	bytes := imageBytes(t, captured)
	sourceObserver(checktrace.Event{Kind: "snapshot", State: &disk.Log, Snapshot: bytes, Index: 4, Term: 2, Commit: 10, Applied: 10, Epoch: 1, PrefixSHA: prefix})
	if err = p.Close(); err != nil {
		t.Fatal(err)
	}
	target := seed(t, nil, 0)
	r, err := OpenObserved(target, cfg(t, "n2"), 1, emit)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := NewTransfer(c, "n2", generation, bytes, disk.Log, 1, 0, 71)
	if err != nil {
		t.Fatal(err)
	}
	now := uint64(1)
	for chunk := 0; chunk < 1000 && !tr.Progress().Finished; chunk++ {
		req, err := tr.NextSnapshot(5, generation)
		if err != nil {
			t.Fatal(err)
		}
		now++
		res, err := r.Handle(deadline(t), now, req)
		if err != nil {
			t.Fatal(err)
		}
		if err := tr.Observe(5, generation, res); err != nil {
			t.Fatal(err)
		}
	}
	if !tr.Progress().Finished {
		t.Fatal("snapshot transfer bound exhausted")
	}
	req, err := tr.NextAppend(5, generation)
	if err != nil {
		t.Fatal(err)
	}
	now++
	res, err := r.Handle(deadline(t), now, req)
	if err != nil {
		t.Fatal(err)
	}
	if err = tr.Observe(5, generation, res); err != nil {
		t.Fatal(err)
	}
	view, err := r.View(deadline(t))
	if err != nil {
		t.Fatal(err)
	}
	if view.Log.BaseIndex != 4 || view.Status.Raft.LastApplied != 10 || view.Log.LastIndex() != 11 {
		t.Fatal(view.Status, view.Log)
	}
	emit(checktrace.Event{Kind: "state-image", Node: "n2", Incarnation: 1, Snapshot: imageBytes(t, view.Image), Index: 10, Applied: 10, Term: 2})
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := OpenObserved(target, cfg(t, "n2"), 2, emit)
	if err != nil {
		t.Fatal(err)
	}
	after, err := restarted.View(deadline(t))
	if err != nil {
		t.Fatal(err)
	}
	emit(checktrace.Event{Kind: "state-image", Node: "n2", Incarnation: 2, Snapshot: imageBytes(t, after.Image), Index: 10, Applied: 10, Term: 2})
	if !reflect.DeepEqual(view.Image, after.Image) {
		t.Fatal("restart changed KV/session image")
	}
	if err = restarted.Close(); err != nil {
		t.Fatal(err)
	}
	trace.Complete = true
	return trace
}
func prop(t *testing.T, r safetycheck.Report, p string) safetycheck.Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.Property == p {
			return f
		}
	}
	t.Fatal(p)
	return safetycheck.Finding{}
}
func TestM14CheckerRealCompactionInstallAndRestart(t *testing.T) {
	trace := checkerM13Trace(t)
	r := safetycheck.CheckExecution(deadline(t), trace)
	for _, p := range []string{"APPLY", "PREFIX", "KV/dedup"} {
		if f := prop(t, r, p); f.Status != safetycheck.Pass {
			t.Fatalf("%s %+v", p, f)
		}
	}
	if prop(t, r, "INV-06").Status != safetycheck.Inconclusive {
		t.Fatal("unobserved transfer ACK promoted")
	}
	partialRaw, encodeErr := trace.Bytes()
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	partial, decodeErr := checktrace.Read(partialRaw)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	for i, e := range partial.Events {
		if e.Kind == "install" {
			partial.Events[i].Attestation = nil
		}
	}
	partialReport := safetycheck.CheckExecution(deadline(t), partial)
	if partialReport.Status != safetycheck.Inconclusive || prop(t, partialReport, "PREFIX").Status != safetycheck.Inconclusive {
		t.Fatal("missing attestation manufactured a violation", partialReport)
	}
	for _, missing := range []string{"snapshot-bytes", "suffix-view"} {
		material, _ := checktrace.Read(partialRaw)
		for i, e := range material.Events {
			if e.Kind == "install" {
				if missing == "snapshot-bytes" {
					material.Events[i].Snapshot = nil
				} else {
					material.Events[i].State = nil
				}
				break
			}
		}
		result := safetycheck.CheckExecution(deadline(t), material)
		if result.Status != safetycheck.Inconclusive || prop(t, result, "PREFIX").Status != safetycheck.Inconclusive {
			t.Fatal("missing material manufactured a violation", missing, result)
		}
	}
	raw, err := trace.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	read, err := checktrace.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r, safetycheck.CheckExecution(deadline(t), read)) {
		t.Fatal("diagnostic replay changed result")
	}
	t.Logf("M14_REAL_SNAPSHOT events=%d base=4 committed=10 speculative=11 replay=%s", len(trace.Events), trace.ReplayID)
	cases := []struct {
		name, p string
		change  func(*checktrace.Trace)
	}{
		{"obsolete-apply-epoch", "APPLY", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "install" {
					v.Events[i].Epoch = 1
					return
				}
			}
		}},
		{"reapply-snapshot-prefix", "APPLY", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Node == "n2" && e.Kind == "apply-start" {
					entry := history()[3]
					v.Events[i].Index = 4
					v.Events[i].Term = 2
					v.Events[i].Entry = &entry
					return
				}
			}
		}},
		{"promote-speculative-suffix", "APPLY", func(v *checktrace.Trace) {
			entry := history()[10]
			seq := uint64(len(v.Events) + 1)
			v.Events = append(v.Events, checktrace.Event{Kind: "apply-start", Node: "n2", ClusterID: v.ClusterID, Incarnation: 2, Epoch: 1, Index: 11, Term: 2, Commit: 10, Scheduled: 11, Applied: 10, Entry: &entry, Sequence: seq, At: seq})
		}},
		{"suffix-command-conflict", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].State.Entries[0] = entry(5, 2, "read", "", 0, "", nil)
					return
				}
			}
		}},
		{"wrong-base", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].Index++
					return
				}
			}
		}},
		{"wrong-boundary-term", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].Term++
					return
				}
			}
		}},
		{"forged-prefix", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].PrefixSHA = "0000000000000000000000000000000000000000000000000000000000000000"
					return
				}
			}
		}},
		{"wrong-cluster", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					s, er := storageformat.DecodeSnapshot(e.Snapshot)
					if er != nil {
						panic(er)
					}
					s.ClusterID = "33333333333333333333333333333333"
					mutant, encodeErr := storageformat.EncodeSnapshot(s)
					if encodeErr != nil {
						t.Fatal(encodeErr)
					}
					v.Events[i].Snapshot = mutant
					return
				}
			}
		}},
		{"suffix-conflict", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].State.Entries[0].Term = 1
					return
				}
			}
		}},
		{"wrong-KV-state", "KV/dedup", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "state-image" {
					s, er := storageformat.DecodeSnapshot(e.Snapshot)
					if er != nil {
						panic(er)
					}
					s.KV[0].Value = []byte("wrong")
					s.LogicalBytes = uint64(len(s.KV[0].Key) + len(s.KV[0].Value))
					mutant, encodeErr := storageformat.EncodeSnapshot(s)
					if encodeErr != nil {
						t.Fatal(encodeErr)
					}
					v.Events[i].Snapshot = mutant
					return
				}
			}
		}},
		{"failed-CAS-cache-lost", "PREFIX", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					s, er := storageformat.DecodeSnapshot(e.Snapshot)
					if er != nil {
						panic(er)
					}
					s.Sessions[2].Result.Index = 2
					mutant, encodeErr := storageformat.EncodeSnapshot(s)
					if encodeErr != nil {
						t.Fatal(encodeErr)
					}
					v.Events[i].Snapshot = mutant
					return
				}
			}
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			v, err := checktrace.Read(raw)
			if err != nil {
				t.Fatal(err)
			}
			tt.change(&v)
			for i, e := range v.Events {
				if e.Kind == "snapshot" {
					v.Events[i].Attestation = checktrace.Attest(e, v.ConfigHash, v.Provenance)
				}
			}
			rr := safetycheck.CheckExecution(deadline(t), v)
			f := prop(t, rr, tt.p)
			if f.Status != safetycheck.Fail {
				t.Fatal("counterexample missed", f)
			}
			t.Logf("COUNTEREXAMPLE %+v", f)
		})
	}
	for _, kind := range []string{"node", "incarnation", "missing-history", "missing-independent-prefix"} {
		t.Run(kind, func(t *testing.T) {
			v, _ := checktrace.Read(raw)
			if kind == "missing-independent-prefix" {
				for i, e := range v.Events {
					if e.Kind == "persist" && e.Node == "n1" {
						v.Events[i].Kind = "admission"
					}
				}
			}
			for i := range v.Events {
				if v.Events[i].Kind == "snapshot" {
					switch kind {
					case "node":
						v.Events[i].Node = "n3"
					case "incarnation":
						v.Events[i].Incarnation = 99
					case "missing-history":
						v.Events[i].PrefixSHA = ""
						v.Events[i].Attestation = checktrace.Attest(v.Events[i], v.ConfigHash, v.Provenance)
					}
					break
				}
			}
			rr := safetycheck.CheckExecution(deadline(t), v)
			want := safetycheck.Inconclusive
			if kind == "node" || kind == "incarnation" {
				want = safetycheck.Fail
			}
			if prop(t, rr, "PREFIX").Status != want {
				t.Fatal(fmt.Sprint(rr))
			}
			if want == safetycheck.Fail {
				t.Logf("COUNTEREXAMPLE %+v", prop(t, rr, "PREFIX"))
			}
		})
	}
}
