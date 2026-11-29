//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var gcCaseContexts sync.Map

func gcContext(t *testing.T) context.Context {
	t.Helper()
	if found, ok := gcCaseContexts.Load(t); ok {
		return found.(context.Context)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	actual, loaded := gcCaseContexts.LoadOrStore(t, ctx)
	if loaded {
		cancel()
		return actual.(context.Context)
	}
	t.Cleanup(func() { cancel(); gcCaseContexts.Delete(t) })
	return ctx
}
func gcFixture(t *testing.T, count int) *gcSandbox {
	t.Helper()
	_ = gcContext(t)
	first, second := gcCaptures(t)
	c := cfg(t)
	box, e := newGCSandbox(c, func(path string) error {
		w, e := wal.BootstrapSessions(path, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
		if e != nil {
			return e
		}
		rows := []json.RawMessage{}
		for _, v := range gcHistory() {
			rows = append(rows, v.Raw)
		}
		tx, _ := json.Marshal(map[string]any{"hard_state": map[string]any{"current_term": "4", "voted_for": "n2"}, "replace_suffix": map[string]any{"from_index": "1", "entries": rows}, "commit_index": "10"})
		_, e = w.Append(tx)
		e = errors.Join(e, w.Close())
		if e != nil {
			return e
		}
		if count == 1 {
			return nil
		}
		p, e := OpenPersistence(path, c)
		if e != nil {
			return e
		}
		_, e = p.Publish(gcContext(t), first)
		if e == nil && count == 3 {
			_, e = p.Publish(gcContext(t), second)
		}
		return errors.Join(e, p.Close())
	})
	if e != nil {
		t.Fatal(e)
	}
	// Gate 1 deliberately leaves synthetic roots intact: even teardown performs
	// no unlink until the Gate 1 command has independently succeeded.
	t.Log("synthetic root:", box.path)
	return box
}
func gcSessionFor(t *testing.T, b *gcSandbox) *gcSession {
	t.Helper()
	s, e := b.open(gcContext(t))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := s.close(); e != nil {
			t.Error(e)
		}
	})
	return s
}
func gcPlanFor(t *testing.T, s *gcSession) *gcTicket {
	t.Helper()
	ticket, e := s.plan(gcContext(t))
	if e != nil {
		t.Fatal(e)
	}
	return ticket
}
func gcRefuse(t *testing.T, s *gcSession) {
	t.Helper()
	if _, e := s.plan(gcContext(t)); e == nil {
		t.Fatal("unsafe plan accepted")
	}
}

func TestGCIsolatedGate1PolicyCoverageInventory(t *testing.T) {
	b := gcFixture(t, 3)
	s := gcSessionFor(t, b)
	before := gcTree(t, b.path)
	ticket := gcPlanFor(t, s)
	if ticket.a != "gen-3" || ticket.b != "gen-2" || ticket.g != "gen-1" {
		t.Fatal(ticket)
	}
	if len(ticket.result.Retained) != 9 {
		t.Fatal(ticket.result.Retained)
	} // three controls and two full generations
	scan, e := s.scan(gcContext(t))
	if e != nil {
		t.Fatal(e)
	}
	for _, g := range []string{"gen-1", "gen-2"} {
		if e := gcCovered(gcContext(t), b.cfg, scan, g, "gen-3"); e != nil {
			t.Fatal(e)
		}
	}
	// Commit, vote, boundary, raw speculation, and cached CAS/session changes are
	// independently varied, not replaced by a KV-only equality oracle.
	tests := []struct {
		name   string
		change func(gcScan)
	}{
		{"speculative", func(x gcScan) {
			var st wal.State
			im, _ := storageformat.DecodeSnapshot(x.Data["gen-1/snapshot"])
			r, _ := wal.Replay(bytes.NewReader(x.Data["gen-1/wal"]), im.Index, im.Term)
			st = r.State
			st.Entries[10] = entry(11, "put", 4, 1, "different", nil)
			x.Data["gen-1/wal"], _ = generationWAL(st, im)
		}},
		{"commit", func(x gcScan) {
			im, _ := storageformat.DecodeSnapshot(x.Data["gen-1/snapshot"])
			r, _ := wal.Replay(bytes.NewReader(x.Data["gen-1/wal"]), im.Index, im.Term)
			st := r.State
			st.CommitIndex = 11
			x.Data["gen-1/wal"], _ = generationWAL(st, im)
		}},
		{"vote", func(x gcScan) {
			im, _ := storageformat.DecodeSnapshot(x.Data["gen-1/snapshot"])
			r, _ := wal.Replay(bytes.NewReader(x.Data["gen-1/wal"]), im.Index, im.Term)
			st := r.State
			st.HardState.Vote = "n3"
			x.Data["gen-1/wal"], _ = generationWAL(st, im)
		}},
		{"term", func(x gcScan) {
			im, _ := storageformat.DecodeSnapshot(x.Data["gen-1/snapshot"])
			r, _ := wal.Replay(bytes.NewReader(x.Data["gen-1/wal"]), im.Index, im.Term)
			r.State.HardState.Term = 5
			x.Data["gen-1/wal"], _ = generationWAL(r.State, im)
		}},
		{"sessions", func(x gcScan) {
			im, _ := storageformat.DecodeSnapshot(x.Data["gen-3/snapshot"])
			im.Sessions = nil
			x.Data["gen-3/snapshot"], _ = storageformat.EncodeSnapshot(im)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			x := gcScan{Data: map[string][]byte{}}
			for k, v := range scan.Data {
				x.Data[k] = bytes.Clone(v)
			}
			test.change(x)
			if e := gcCovered(gcContext(t), b.cfg, x, "gen-1", "gen-3"); e == nil {
				t.Fatal("missing coverage rejection")
			}
		})
	}
	if !reflect.DeepEqual(before, gcTree(t, b.path)) {
		t.Fatal("Gate 1 changed files")
	}
}
func TestGCIsolatedGate1MissingReserveAndUnknowns(t *testing.T) {
	for _, count := range []int{1, 2} {
		t.Run(fmt.Sprint(count), func(t *testing.T) { gcRefuse(t, gcSessionFor(t, gcFixture(t, count))) })
	}
	for _, name := range []string{"CURRENT.tmp", "unknown", "gen-2/manifest", "gen-1/extra"} {
		t.Run(name, func(t *testing.T) {
			b := gcFixture(t, 3)
			raw := []byte("opaque")
			if name == "CURRENT.tmp" {
				raw = readBytes(t, filepath.Join(b.path, "CURRENT"))
			}
			if e := os.WriteFile(filepath.Join(b.path, name), raw, 0600); e != nil {
				t.Fatal(e)
			}
			s := gcSessionFor(t, b)
			before := gcTree(t, b.path)
			gcRefuse(t, s)
			if !reflect.DeepEqual(before, gcTree(t, b.path)) {
				t.Fatal("unknown deleted")
			}
		})
	}
	b := gcFixture(t, 3)
	if e := os.Rename(filepath.Join(b.path, "gen-2/wal"), filepath.Join(b.path, "retained-missing-wal")); e != nil {
		t.Fatal(e)
	}
	gcRefuse(t, gcSessionFor(t, b))
}
func TestGCIsolatedGate1PinsAndAdmission(t *testing.T) {
	s := gcSessionFor(t, gcFixture(t, 3))
	ticket := gcPlanFor(t, s)
	h, e := s.pin("gen-1", "install_snapshot")
	if e != nil {
		t.Fatal(e)
	}
	bytesBefore := make([]byte, 4)
	if _, e = h.file.ReadAt(bytesBefore, 0); e != nil {
		t.Fatal(e)
	}
	// A lost response/cancelled caller does not release the real source handle.
	if release, e := s.admit(gcContext(t), ticket); e == nil {
		release(false)
		t.Fatal("pin lost race")
	}
	gcRefuse(t, s)
	got := make([]byte, 4)
	if _, e = h.file.ReadAt(got, 0); e != nil || !bytes.Equal(got, bytesBefore) {
		t.Fatal(e)
	}
	if e = h.close(); e != nil {
		t.Fatal(e)
	}
	ticket = gcPlanFor(t, s)
	release, e := s.admit(gcContext(t), ticket)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.pin("gen-1", "reader"); e == nil {
		t.Fatal("retiring allowed pin")
	}
	if _, e = s.pin("gen-3", "writer"); e == nil {
		t.Fatal("writer admitted during mutation lease")
	}
	done := make(chan error, 1)
	go func() { done <- s.mutate(func(*os.Root) error { return nil }) }()
	select {
	case <-done:
		t.Fatal("root mutation crossed admission")
	case <-time.After(10 * time.Millisecond):
	}
	release(false)
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-gcContext(t).Done():
		t.Fatal("mutation stuck")
	}
	if _, e = s.pin("../CURRENT", "reader"); e == nil {
		t.Fatal("traversal accepted")
	}
	// A caller-edited ticket cannot name A or an arbitrary path.
	for _, bad := range []string{"gen-3", "../outside", "/tmp/outside"} {
		ticket = gcPlanFor(t, s)
		ticket.g = bad
		if r, e := s.admit(gcContext(t), ticket); e == nil {
			r(false)
			t.Fatal("edited capability accepted")
		}
	}
}
func TestGCIsolatedGate1WritersEpochLockAndClose(t *testing.T) {
	b := gcFixture(t, 3)
	s := gcSessionFor(t, b)
	if l, e := storagefs.Acquire(b.path); e == nil {
		_ = l.Close()
		t.Fatal("second root owner")
	}
	ticket := gcPlanFor(t, s)
	w, e := s.pin("gen-3", "writer")
	if e != nil {
		t.Fatal(e)
	}
	gcRefuse(t, s)
	if e = w.close(); e != nil {
		t.Fatal(e)
	}
	if r, e := s.admit(gcContext(t), ticket); e == nil {
		r(false)
		t.Fatal("epoch stale")
	}
	ticket = gcPlanFor(t, s)
	if e = s.mutate(func(root *os.Root) error { return root.Chmod("CURRENT", 0600) }); e != nil {
		t.Fatal(e)
	}
	if r, e := s.admit(gcContext(t), ticket); e == nil {
		r(false)
		t.Fatal("mutation epoch stale")
	}
	// Error after actual Close is uncertain: never silently release the pin.
	w, e = s.pin("gen-1", "writer")
	if e != nil {
		t.Fatal(e)
	}
	if e = w.file.Close(); e != nil {
		t.Fatal(e)
	}
	if e = w.close(); e == nil {
		t.Fatal("close error ignored")
	}
	gcRefuse(t, s)
	if s.states["gen-1"] != "quarantined" || len(s.refs) != 1 {
		t.Fatal("uncertain owner released")
	}
	// Test-only teardown after the actual descriptor is known closed and no worker exists.
	s.registry.Lock()
	delete(s.refs, w)
	s.registry.Unlock()
}
func TestGCIsolatedGate1ConfinementIdentityAndBarriers(t *testing.T) {
	for _, variant := range []string{"symlink", "hardlink", "replacement", "CURRENT", "IDENTITY"} {
		t.Run(variant, func(t *testing.T) {
			b := gcFixture(t, 3)
			s := gcSessionFor(t, b)
			ticket := gcPlanFor(t, s)
			switch variant {
			case "symlink":
				if e := os.Rename(filepath.Join(b.path, "gen-1/wal"), filepath.Join(b.path, "kept-wal")); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink("../kept-wal", filepath.Join(b.path, "gen-1/wal")); e != nil {
					t.Fatal(e)
				}
			case "hardlink":
				if e := os.Link(filepath.Join(b.path, "gen-1/wal"), filepath.Join(b.path, "link")); e != nil {
					t.Fatal(e)
				}
			case "replacement":
				if e := os.Rename(filepath.Join(b.path, "gen-1"), filepath.Join(b.path, "held-generation")); e != nil {
					t.Fatal(e)
				}
				if e := os.Mkdir(filepath.Join(b.path, "gen-1"), 0700); e != nil {
					t.Fatal(e)
				}
			default:
				if e := os.WriteFile(filepath.Join(b.path, variant), []byte("invalid"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := gcTree(t, b.path)
			if r, e := s.admit(gcContext(t), ticket); e == nil {
				r(false)
				t.Fatal("identity/confinement failed")
			}
			if !reflect.DeepEqual(before, gcTree(t, b.path)) {
				t.Fatal("negative admission mutated files")
			}
		})
	}
	s := gcSessionFor(t, gcFixture(t, 3))
	// Check fsync directory on the actual bound descriptor, EINTR handled only.
	f, e := s.root.Open(".")
	if e != nil {
		t.Fatal(e)
	}
	e = syscall.Fsync(int(f.Fd()))
	e = errors.Join(e, f.Close())
	if e != nil {
		t.Fatal(e)
	}
	ticket := gcPlanFor(t, s)
	if e = s.close(); e != nil {
		t.Fatal(e)
	}
	next := gcSessionFor(t, s.box)
	if r, e := next.admit(gcContext(t), ticket); e == nil {
		r(false)
		t.Fatal("previous-session ticket accepted")
	}
}

func gcHistory() []storageformat.LogEntry {
	rows := history()
	rows[2] = entry(3, "cas", 5, 1, "C", map[string]any{"exists": true, "value_b64": "QQ=="})
	return rows
}
func gcCaptures(t *testing.T) (storageformat.Snapshot, storageformat.Snapshot) {
	t.Helper()
	m, e := NewMachine(cfg(t))
	if e != nil {
		t.Fatal(e)
	}
	a := worker(t, m, 0)
	var first storageformat.Snapshot
	for _, v := range gcHistory()[:10] {
		applied(t, submit(t, a, v))
		if v.Index == 4 {
			first = capture(t, a, 4, 2, 10)
		}
	}
	return first, capture(t, a, 10, 2, 10)
}

func TestGCIsolatedGate1PendingWriterAndRootReplacement(t *testing.T) {
	t.Run("pending-Sync", func(t *testing.T) {
		s := gcSessionFor(t, gcFixture(t, 3))
		w, e := s.pin("gen-1", "writer")
		if e != nil {
			t.Fatal(e)
		}
		entered := make(chan struct{})
		release := make(chan struct{})
		done := make(chan error, 1)
		w.syncWriter = func(f *os.File) error { close(entered); <-release; return f.Sync() }
		go func() { done <- w.close() }()
		select {
		case <-entered:
		case <-gcContext(t).Done():
			t.Fatal("writer never entered Sync")
		}
		gcRefuse(t, s)
		if e := s.close(); e == nil {
			t.Fatal("LOCK released during pending writer")
		}
		close(release)
		select {
		case e := <-done:
			if e != nil {
				t.Fatal(e)
			}
		case <-gcContext(t).Done():
			t.Fatal("close not joined")
		}
		_ = gcPlanFor(t, s)
	})
	t.Run("root-identity", func(t *testing.T) {
		b := gcFixture(t, 3)
		s := gcSessionFor(t, b)
		ticket := gcPlanFor(t, s)
		old := b.path + "-displaced"
		if e := os.Rename(b.path, old); e != nil {
			t.Fatal(e)
		}
		if e := os.Mkdir(b.path, 0700); e != nil {
			t.Fatal(e)
		}
		before := gcTree(t, old)
		if release, e := s.admit(gcContext(t), ticket); e == nil {
			release(false)
			t.Fatal("root replacement admitted")
		}
		if !reflect.DeepEqual(before, gcTree(t, old)) {
			t.Fatal("bound root mutated")
		}
	})
}
