//go:build darwin

package node

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

type m15Disk struct{ Logical, Allocated, WAL, Snapshot int64 }

func m15Space(root string) m15Disk {
	var d m15Disk
	_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !e.Type().IsRegular() {
			return nil
		}
		s, err := e.Info()
		if err != nil {
			return nil
		}
		d.Logical += s.Size()
		if st, ok := s.Sys().(*syscall.Stat_t); ok {
			d.Allocated += st.Blocks * 512
		}
		if e.Name() == "wal" {
			d.WAL += s.Size()
		}
		if e.Name() == "snapshot" {
			d.Snapshot += s.Size()
		}
		return nil
	})
	return d
}

// Resource characterization of the existing approved complete managed cycle.
// This diagnostic fixture contains three services in ONE test process. It is
// deliberately separate from the three-process production-default benchmark.
func TestM15ManagedLifecycleResources(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	managedFixtureParent = parent
	defer func() { managedFixtureParent = "" }()
	root := filepath.Join(parent, "cluster")
	var mu sync.Mutex
	peak := m15Disk{}
	count := 0
	done := make(chan struct{})
	joined := make(chan struct{})
	go func() {
		defer close(joined)
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				d := m15Space(root)
				mu.Lock()
				if d.Logical > peak.Logical {
					peak.Logical = d.Logical
				}
				if d.Allocated > peak.Allocated {
					peak.Allocated = d.Allocated
				}
				if d.WAL > peak.WAL {
					peak.WAL = d.WAL
				}
				if d.Snapshot > peak.Snapshot {
					peak.Snapshot = d.Snapshot
				}
				count++
				mu.Unlock()
			}
		}
	}()
	defer func() { close(done); <-joined }()
	var first, last syscall.Rusage
	if err = syscall.Getrusage(syscall.RUSAGE_SELF, &first); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	home, old, cs, target := managedPrepared(t)
	cycle := time.Since(start)
	before := m15Space(home)
	var states [3]storageformat.Snapshot
	for i, c := range cs {
		states[i] = managedState(t, home, old, c)
	}
	a, err := managedfs.OpenAdmin(home)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	m, err := snapshot.OpenManagedMaintenance(ctx(t), a, target)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	start = time.Now()
	r := m.Execute(ctx(t), m.Plan())
	elapsedGC := time.Since(start)
	if r.Err != nil || !r.Complete || len(r.Removed) != 3 {
		t.Fatal(r)
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
	permission, err := a.PermissionAfterClose()
	if err != nil {
		t.Fatal(err)
	}
	after := m15Space(home)
	// Administrative fencing certificates can outweigh the tiny generation
	// removed in this fixture. Report net space; GC promises eligibility/safety,
	// not a positive total-directory saving on every dataset.
	if after.WAL+after.Snapshot >= before.WAL+before.Snapshot {
		t.Fatal("selected generation files were not removed", before, after)
	}

	var recoveries []float64
	for i, c := range cs {
		start = time.Now()
		afterState := managedState(t, home, permission, c)
		recoveries = append(recoveries, time.Since(start).Seconds())
		if !reflect.DeepEqual(states[i], afterState) {
			t.Fatal("authoritative KV/session/checkpoint changed after GC")
		}
	}
	var ns [3]*Node
	defer func() {
		for _, n := range ns {
			if n != nil {
				_ = n.Shutdown(ctx(t))
			}
		}
	}()
	var startup []float64
	for i, c := range cs {
		start = time.Now()
		ns[i], err = StartManaged(home, c.NodeID(), permission)
		startup = append(startup, time.Since(start).Seconds())
		if err != nil {
			t.Fatal(err)
		}
	}
	start = time.Now()
	leader := installLeader(t, ns, -1)
	managedHTTP(t, ns[leader], cs[leader], "GET", `{"key":"live"}`)
	firstGET := time.Since(start).Seconds()
	for i, n := range ns {
		if err = n.Shutdown(ctx(t)); err != nil {
			t.Fatal(err)
		}
		ns[i] = nil
	}
	if err = syscall.Getrusage(syscall.RUSAGE_SELF, &last); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	observedPeak, samples := peak, count
	mu.Unlock()
	seconds := func(v syscall.Timeval) float64 { return float64(v.Sec) + float64(v.Usec)/1e6 }
	// The exact transient file peak is not inferred from a 10ms sample. Keep the
	// approved per-node control reserve as a separately identified logical bound.
	bound := before.Logical + 3*64*1024
	if before.Logical > 96*1024*1024 || observedPeak.Logical > 96*1024*1024 || bound > 96*1024*1024 {
		t.Fatal("cluster file bound")
	}
	row := map[string]any{"id": "T026-managed-lifecycle", "scope": "three StartManaged services in one Go test process; diagnostic sampler/threshold/clock; not production-default benchmark", "dataset_keys": 1, "clients": 2, "cycle_seconds": cycle.Seconds(), "gc_seconds": elapsedGC.Seconds(), "recovery_seconds": recoveries, "startup_replay_seconds": startup, "election_and_first_GET_seconds": firstGET, "before_gc": before, "after_gc": after, "sampled_peak": observedPeak, "disk_samples": samples, "sample_period_ms": 10, "conservative_logical_peak_bound_bytes": bound, "peak_bound_scope": "retained generation inventory plus approved 64KiB control reserve per node; not APFS allocated-space bound", "user_cpu_seconds": seconds(last.Utime) - seconds(first.Utime), "system_cpu_seconds": seconds(last.Stime) - seconds(first.Stime), "process_lifetime_maxrss_bytes": last.Maxrss, "gc_actions": len(r.Actions), "removed_paths": len(r.Removed), "full_state_sessions_equal": true, "status": "PASS"}
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("M15_RESOURCE " + string(raw))
	if p := os.Getenv("QUORUMKV_M15_LIFECYCLE_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, writeErr := f.Write(raw)
		closeErr := f.Close()
		if writeErr != nil || closeErr != nil {
			t.Fatal(writeErr, closeErr)
		}
	}
}
