//go:build darwin

package node

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/safetycheck"
)

// Three real managed services, actual loopback RPC/HTTP and synchronized files.
// The only clock override is the existing approved compaction test seam.
func TestM14ManagedFinalClosure(t *testing.T) {
	home, auth, cs := managedFixture(t)
	trace := checktrace.Trace{Version: 1, Profile: "managed-v1", ClusterID: cs[0].ClusterID(), ConfigHash: cs[0].Hash(), ReplayID: "m14-managed-closure-seed14", Model: "ObservedProcess", Provenance: "observed"}
	var mu sync.Mutex
	size := 0
	exhausted := false
	emit := func(e checktrace.Event) {
		mu.Lock()
		defer mu.Unlock()
		raw, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		size += len(raw)
		if size > checktrace.MaxBytes-4096 || len(trace.Events) >= checktrace.MaxEvents {
			exhausted = true
			return
		}
		var detached checktrace.Event
		if json.Unmarshal(raw, &detached) != nil {
			panic("diagnostic copy")
		}
		detached.Sequence = uint64(len(trace.Events) + 1)
		detached.At = detached.Sequence
		trace.Events = append(trace.Events, detached)
	}
	var ns [3]*Node
	var clocks [3]*nodeCompactionClock
	var incarnations [3]uint64
	start := func(i int) {
		incarnations[i]++
		clocks[i] = &nodeCompactionClock{}
		managedTriggerOverride = &raft.CompactionTriggerTesting{AppliedEntries: 3, Clock: clocks[i]}
		managedExecutionOverride = &raft.ExecutionObserver{Incarnation: incarnations[i], Observe: emit}
		var err error
		ns[i], err = StartManaged(home, cs[i].NodeID(), auth)
		managedTriggerOverride = nil
		managedExecutionOverride = nil
		if err != nil {
			t.Fatal(err)
		}
	}
	stop := func(i int) {
		if ns[i] != nil {
			if err := ns[i].Shutdown(ctx(t)); err != nil {
				t.Fatal(err)
			}
			ns[i] = nil
		}
	}
	t.Cleanup(func() {
		managedTriggerOverride = nil
		managedExecutionOverride = nil
		for _, n := range ns {
			if n != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				_ = n.Shutdown(ctx)
				cancel()
			}
		}
	})
	for i := range ns {
		start(i)
	}
	leader := installLeader(t, ns, -1)
	installWait(t, func() bool {
		for _, n := range ns {
			s, _ := n.ElectionStatus()
			if s.LastApplied < 1 {
				return false
			}
		}
		return true
	})
	lag := (leader + 1) % 3
	stop(lag)
	call := func(i int, kind, raw string) clientapi.Response {
		c, err := clientapi.NewClient(cs[i])
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		var r clientapi.Response
		if kind == "get" {
			r, _, err = c.Get(ctx(t), cs[i].NodeID(), []byte(raw))
		} else {
			r, _, err = c.Write(ctx(t), cs[i].NodeID(), kind, []byte(raw))
		}
		if err != nil || r.Outcome != raft.Completed {
			t.Fatal(r, err)
		}
		wire, _ := json.Marshal(r)
		emit(checktrace.Event{Kind: "http-received", Node: cs[i].NodeID(), ClusterID: cs[i].ClusterID(), Incarnation: incarnations[i], RequestID: r.RequestID, Wire: wire, Outcome: r.Outcome})
		return r
	}
	put := `{"key":"m14","value_b64":"QQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`
	del := `{"key":"m14","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":2}`
	cas := `{"key":"m14","expected":{"exists":false},"new_value_b64":"Qg==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":3}`
	failed := `{"key":"m14","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw==","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":1}`
	call(leader, "put", put)
	call(leader, "delete", del)
	original := call(leader, "cas", cas)
	clocks[leader].advance(30000)
	nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
	if ns[leader].Recovered().BaseIndex < 4 {
		t.Fatal("real compaction not completed")
	}
	failedOriginal := call(leader, "cas", failed)
	start(lag)
	installWait(t, func() bool {
		s, _ := ns[lag].ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return s.LastApplied == l.CommitIndex && ns[lag].Recovered().BaseIndex == ns[leader].Recovered().BaseIndex
	})
	old, _ := ns[leader].ElectionStatus()
	stop(leader)
	next := installLeader(t, ns, leader)
	failoverNode := next
	fresh, _ := ns[next].ElectionStatus()
	if fresh.Term <= old.Term {
		t.Fatal("actual term did not advance")
	}
	if got := call(next, "cas", cas); got.Index != original.Index || got.Applied == nil || !*got.Applied {
		t.Fatal("original successful CAS lost", got)
	}
	if got := call(next, "cas", failed); got.Index != failedOriginal.Index || got.Applied == nil || *got.Applied {
		t.Fatal("original failed CAS lost", got)
	}
	lastWrite := call(next, "put", `{"key":"m14","value_b64":"RA==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":4}`)
	r := call(next, "get", `{"key":"m14"}`)
	if r.ValueB64 == nil || *r.ValueB64 != "RA==" {
		t.Fatal(r)
	}
	start(leader)
	installWait(t, func() bool {
		l, _ := ns[next].ElectionStatus()
		for _, n := range ns {
			s, _ := n.ElectionStatus()
			if s.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	for i := range ns {
		stop(i)
	}
	// The supported managed recovery and the SAME observed recovery worker, no
	// expected image synthesized from the final values.
	for i := range ns {
		start(i)
	}
	next = installLeader(t, ns, -1)
	recoveredRetry := call(next, "put", `{"key":"m14","value_b64":"RA==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":4}`)
	recoveredFailed := call(next, "cas", failed)
	if recoveredRetry.Index != lastWrite.Index || recoveredFailed.Index != failedOriginal.Index || recoveredFailed.Applied == nil || *recoveredFailed.Applied {
		t.Fatal("cold recovery changed original session results", recoveredRetry, recoveredFailed)
	}
	r = call(next, "get", `{"key":"m14"}`)
	if r.ValueB64 == nil || *r.ValueB64 != "RA==" {
		t.Fatal(r)
	}
	installWait(t, func() bool {
		l, _ := ns[next].ElectionStatus()
		for _, n := range ns {
			s, _ := n.ElectionStatus()
			if s.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	for i := range ns {
		stop(i)
	}
	mu.Lock()
	trace.Complete = !exhausted
	mu.Unlock()
	raw, err := trace.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	// Retain a bounded failure/replay artifact outside active data directories.
	artifact, err := os.MkdirTemp("", "quorumkv-m14-final-")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(artifact, "trace.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("M14_TRACE path=%s bytes=%d events=%d leaders=%s(term%d),%s(term%d) lag=%s", filepath.Join(artifact, "trace.json"), len(raw), len(trace.Events), cs[leader].NodeID(), old.Term, cs[failoverNode].NodeID(), fresh.Term, cs[lag].NodeID())
	checked := safetycheck.CheckExecution(ctx(t), trace)
	for _, f := range checked.Findings {
		t.Logf("M14_FINDING %+v", f)
	}
	if checked.Status != safetycheck.Pass {
		t.Fatalf("managed integrated evidence %s", checked.Status)
	}
	parsed, err := checktrace.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(checked)
	b, _ := json.Marshal(safetycheck.CheckExecution(ctx(t), parsed))
	if !bytes.Equal(a, b) {
		t.Fatal("saved evidence replay diverged")
	}
	if !reflect.DeepEqual(trace.Events, parsed.Events) {
		t.Fatal("trace changed")
	}
	closureNegatives(t, trace)
}

func closureNegatives(t *testing.T, original checktrace.Trace) {
	clone := func() checktrace.Trace {
		raw, err := original.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		out, err := checktrace.Read(raw)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	find := func(v checktrace.Trace, predicate func(checktrace.Event) bool) int {
		for i, e := range v.Events {
			if predicate(e) {
				return i
			}
		}
		t.Fatal("required real evidence absent")
		return -1
	}
	http := func(e checktrace.Event) bool { return e.Kind == "http" && e.Outcome == raft.Completed }
	move := func(v *checktrace.Trace, from, to int) {
		e := v.Events[from]
		v.Events = append(v.Events[:from], v.Events[from+1:]...)
		if from < to {
			to--
		}
		v.Events = append(v.Events, checktrace.Event{})
		copy(v.Events[to+1:], v.Events[to:])
		v.Events[to] = e
	}
	check := func(t *testing.T, name string, v checktrace.Trace, want safetycheck.Status, property string) {
		t.Helper()
		for i := range v.Events {
			v.Events[i].Sequence = uint64(i + 1)
			v.Events[i].At = uint64(i + 1)
		}
		r := safetycheck.CheckExecution(ctx(t), v)
		if r.Status != want {
			t.Fatalf("%s want=%s got=%+v", name, want, r)
		}
		if property != "" {
			found := false
			for _, f := range r.Findings {
				if f.Property == property && f.Status == want {
					found = true
					t.Logf("M14_COUNTEREXAMPLE %s %+v", name, f)
				}
			}
			if !found {
				t.Fatalf("%s missing %s %s: %+v", name, property, want, r)
			}
		}
		raw, err := v.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		replayed, err := checktrace.Read(raw)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := json.Marshal(r)
		b, _ := json.Marshal(safetycheck.CheckExecution(ctx(t), replayed))
		if !bytes.Equal(a, b) {
			t.Fatal("negative replay diverged", name)
		}
	}
	t.Run("early-http", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		e := v.Events[i]
		j := find(v, func(x checktrace.Event) bool { return x.Kind == "apply-done" && x.Node == e.Node && x.Index == e.Index })
		move(&v, i, j)
		check(t, "01-early-http", v, safetycheck.Fail, "INV-06")
	})
	t.Run("late-quorum", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		e := v.Events[i]
		var moved []checktrace.Event
		kept := v.Events[:0]
		for j, x := range v.Events {
			var res struct {
				Success bool
				Match   string `json:"match_index"`
			}
			_ = json.Unmarshal(x.Wire, &res)
			if j < i && x.Kind == "peer-received" && x.Node == e.Node && x.Term == e.Term && res.Success && res.Match != "0" {
				moved = append(moved, x)
			} else {
				kept = append(kept, x)
			}
		}
		v.Events = kept
		i = find(v, http)
		tail := append([]checktrace.Event(nil), v.Events[i+1:]...)
		v.Events = append(v.Events[:i+1], moved...)
		v.Events = append(v.Events, tail...)
		check(t, "02-positive-without-prior-quorum", v, safetycheck.Fail, "INV-06")
	})
	t.Run("lost-http-is-not-no-effect", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		e := &v.Events[i]
		id := e.RequestID
		e.Kind = "response-lost"
		e.Outcome = raft.Unknown
		e.Acknowledged = false
		kept := v.Events[:0]
		for _, x := range v.Events {
			if x.Kind == "http-received" && x.RequestID == id {
				continue
			}
			kept = append(kept, x)
		}
		v.Events = kept
		check(t, "03-lost-after-commit", v, safetycheck.Pass, "")
	})
	t.Run("unknown-preserves-uncertainty", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		e := &v.Events[i]
		e.Outcome = raft.Unknown
		e.Acknowledged = false
		var body map[string]any
		_ = json.Unmarshal(e.Wire, &body)
		body["outcome"] = raft.Unknown
		body["code"] = "TIMEOUT"
		for _, key := range []string{"index", "applied", "deleted", "exists", "value_b64"} {
			delete(body, key)
		}
		e.Wire, _ = json.Marshal(body)
		for j := range v.Events {
			if v.Events[j].Kind == "http-received" && v.Events[j].RequestID == e.RequestID {
				v.Events[j].Wire = append([]byte(nil), e.Wire...)
				v.Events[j].Outcome = raft.Unknown
			}
		}
		check(t, "unknown-does-not-revoke-committed-effect", v, safetycheck.Pass, "")
	})

	t.Run("unknown-promoted", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		v.Events[i].Outcome = raft.Unknown
		check(t, "04-unknown-not-success", v, safetycheck.Fail, "INV-06")
	})
	t.Run("changed-term", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		v.Events[i].ObservedTerm++
		check(t, "05-term-before-response", v, safetycheck.Fail, "HTTP")
	})
	t.Run("old-leader", func(t *testing.T) {
		v := clone()
		i := find(v, http)
		v.Events[i].Role = "follower"
		check(t, "06-old-leader", v, safetycheck.Fail, "HTTP")
	})
	t.Run("apply-before-commit", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return e.Kind == "apply-start" && e.Index > 1 })
		v.Events[i].Commit = v.Events[i].Index - 1
		check(t, "07-uncommitted-apply", v, safetycheck.Fail, "APPLY")
	})
	t.Run("early-current", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool {
			return e.Kind == "publication" && e.Barrier == "current.directory-synced"
		})
		node := v.Events[i].Node
		j := find(v, func(e checktrace.Event) bool {
			return e.Kind == "publication" && e.Node == node && e.Barrier == "writer-active"
		})
		move(&v, i, j+1)
		check(t, "08-current-completion-before-barrier", v, safetycheck.Fail, "PUBLICATION")
	})
	t.Run("early-handoff", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return e.Kind == "publication" && e.Barrier == "writer-active" })
		node := v.Events[i].Node
		j := find(v, func(e checktrace.Event) bool {
			return e.Kind == "publication" && e.Node == node && e.Barrier == "current.renamed"
		})
		move(&v, i, j)
		check(t, "09-premature-writer", v, safetycheck.Fail, "PUBLICATION")
	})
	t.Run("missing-sync", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return e.Kind == "persist" })
		v.Events[i].Barrier = ""
		check(t, "10-missing-durability", v, safetycheck.Inconclusive, "INV-06")
	})
	t.Run("dedup-original-lost", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return http(e) && e.Result != nil && e.Result.Original < e.Index })
		v.Events[i].Result.Original = v.Events[i].Index
		check(t, "11-dedup-original", v, safetycheck.Fail, "INV-06")
	})
	for _, field := range []string{"index", "term", "request-id"} {
		t.Run("incompatible-"+field, func(t *testing.T) {
			v := clone()
			i := find(v, http)
			e := &v.Events[i]
			switch field {
			case "index":
				e.Index++
			case "term":
				e.Term++
			case "request-id":
				j := find(v, func(x checktrace.Event) bool { return http(x) && x.RequestID != e.RequestID })
				e.RequestID = v.Events[j].RequestID
			}
			check(t, "12-incompatible-"+field, v, safetycheck.Fail, "HTTP")
		})
	}
	t.Run("early-final-install-ack", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool {
			return e.Kind == "peer-response" && bytes.Contains(e.Wire, []byte(`"installed_index"`))
		})
		node := v.Events[i].Node
		j := find(v, func(e checktrace.Event) bool {
			return e.Node == node && e.Kind == "publication" && e.Barrier == "begin"
		})
		move(&v, i, j)
		check(t, "final-install-ack-before-publication", v, safetycheck.Fail, "INV-06")
	})
	t.Run("missing-prefix", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return e.Kind == "snapshot" })
		v.Events[i].Attestation = nil
		check(t, "missing-prefix-proof", v, safetycheck.Inconclusive, "PREFIX")
	})
	t.Run("modified-committed-prefix", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool { return e.Kind == "snapshot" })
		v.Events[i].PrefixSHA = "forged"
		v.Events[i].Attestation = checktrace.Attest(v.Events[i], v.ConfigHash, v.Provenance)
		check(t, "modified-committed-prefix", v, safetycheck.Fail, "PREFIX")
	})
	t.Run("future-leader-loses-commit", func(t *testing.T) {
		v := clone()
		first := find(v, func(e checktrace.Event) bool { return e.Kind == "status" && e.Role == "leader" })
		term := v.Events[first].Term
		i := find(v, func(e checktrace.Event) bool {
			return e.Kind == "status" && e.Role == "leader" && e.Term > term && e.State != nil && e.State.CommitIndex > e.State.BaseIndex
		})
		e := &v.Events[i]
		lost := e.State.CommitIndex
		e.State.Entries = e.State.Entries[:lost-e.State.BaseIndex-1]
		e.State.CommitIndex = lost - 1
		e.Commit = lost - 1
		if e.Scheduled > e.Commit {
			e.Scheduled = e.Commit
		}
		if e.Applied > e.Commit {
			e.Applied = e.Commit
		}
		check(t, "future-leader-missing-committed-entry", v, safetycheck.Fail, "LEADERS")
	})
	t.Run("future-leader-modifies-commit", func(t *testing.T) {
		v := clone()
		first := find(v, func(e checktrace.Event) bool { return e.Kind == "status" && e.Role == "leader" })
		term := v.Events[first].Term
		i := find(v, func(e checktrace.Event) bool {
			return e.Kind == "status" && e.Role == "leader" && e.Term > term && e.State != nil && e.State.CommitIndex > e.State.BaseIndex
		})
		changed := false
		for j := range v.Events[i].State.Entries {
			entry := &v.Events[i].State.Entries[j]
			if entry.Index <= v.Events[i].State.CommitIndex && bytes.Contains(entry.Raw, []byte(`"key":"m14"`)) {
				entry.Raw = bytes.ReplaceAll(entry.Raw, []byte(`"key":"m14"`), []byte(`"key":"bad"`))
				changed = true
				break
			}
		}
		if !changed {
			t.Fatal("required committed command not found; no no-op mutation allowed")
		}
		check(t, "future-leader-altered-committed-entry", v, safetycheck.Fail, "LEADERS")
	})
	t.Run("final-ack-wrong-image", func(t *testing.T) {
		v := clone()
		i := find(v, func(e checktrace.Event) bool {
			return e.Kind == "peer-response" && bytes.Contains(e.Wire, []byte(`"installed_index"`))
		})
		var req map[string]any
		_ = json.Unmarshal(v.Events[i].Request, &req)
		req["sha256"] = "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
		req["snapshot_id"] = req["sha256"]
		v.Events[i].Request, _ = json.Marshal(req)
		check(t, "final-install-ack-wrong-image", v, safetycheck.Fail, "INV-06")
	})

	t.Run("chunk-ack-is-not-final-proof", func(t *testing.T) {
		v := clone()
		for i := range v.Events {
			e := &v.Events[i]
			if (e.Kind == "peer-response" || e.Kind == "peer-received") && bytes.Contains(e.Wire, []byte(`"installed_index"`)) {
				var wire map[string]any
				_ = json.Unmarshal(e.Wire, &wire)
				delete(wire, "installed_index")
				e.Wire, _ = json.Marshal(wire)
			}
		}
		check(t, "chunk-receipt-cannot-authorize-matchIndex", v, safetycheck.Inconclusive, "PUBLICATION")
	})

	t.Run("lost-final-install-ack", func(t *testing.T) {
		v := clone()
		kept := v.Events[:0]
		for _, e := range v.Events {
			if e.Kind == "snapshot-progress" || e.Kind == "peer-received" && bytes.Contains(e.Wire, []byte(`"installed_index"`)) {
				continue
			}
			kept = append(kept, e)
		}
		v.Events = kept
		check(t, "lost-final-install-ack-no-progress", v, safetycheck.Pass, "")
	})
}
