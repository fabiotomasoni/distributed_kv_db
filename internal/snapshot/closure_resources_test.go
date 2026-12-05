//go:build darwin

package snapshot_test

import (
	"encoding/json"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// Native process observations, not per-node attribution or a benchmark. Darwin
// getrusage(2) documents ru_maxrss in bytes; it is lifetime high-water, not delta.
func closureResources(t *testing.T) func() {
	t.Helper()
	start := time.Now()
	var before syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &before); e != nil {
		t.Fatal(e)
	}
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	goroutines := runtime.NumGoroutine()
	return func() {
		var after syscall.Rusage
		if e := syscall.Getrusage(syscall.RUSAGE_SELF, &after); e != nil {
			t.Fatal(e)
		}
		var memAfter runtime.MemStats
		runtime.ReadMemStats(&memAfter)
		seconds := func(v syscall.Timeval) float64 { return float64(v.Sec) + float64(v.Usec)/1e6 }
		wall := time.Since(start).Seconds()
		user, system := seconds(after.Utime)-seconds(before.Utime), seconds(after.Stime)-seconds(before.Stime)
		if wall <= 0 || user < 0 || system < 0 || after.Maxrss < before.Maxrss {
			t.Fatal("invalid resource observation")
		}
		row := map[string]any{"version": "quorumkv-m13-closure-resources-v1", "scope": "one Go test process containing three node services; includes harness/HTTP/test overhead; not three production processes", "wall_seconds": wall, "user_seconds": user, "system_seconds": system, "cpu_one_core_percent": 100 * (user + system) / wall, "rss_high_water_before_bytes": before.Maxrss, "rss_high_water_after_bytes": after.Maxrss, "heap_alloc_before_bytes": memBefore.HeapAlloc, "heap_alloc_after_bytes": memAfter.HeapAlloc, "go_sys_after_bytes": memAfter.Sys, "goroutines_before": goroutines, "goroutines_after_stopped": runtime.NumGoroutine(), "limits": "endpoint heap observations; lifetime RSS high-water; not steady-state, idle CPU, or M15 report"}
		raw, e := json.Marshal(row)
		if e != nil {
			t.Fatal(e)
		}
		t.Log("CLOSURE_RESOURCES " + string(raw))
	}
}
