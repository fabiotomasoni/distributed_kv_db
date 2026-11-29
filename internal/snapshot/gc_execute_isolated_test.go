//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func gcOracle(t *testing.T, b *gcSandbox) storageformat.Snapshot {
	t.Helper()
	image := readBytes(t, filepath.Join(b.path, "gen-1/snapshot"))
	im, e := storageformat.DecodeSnapshot(image)
	if e != nil {
		t.Fatal(e)
	}
	r, e := wal.Replay(bytes.NewReader(readBytes(t, filepath.Join(b.path, "gen-1/wal"))), im.Index, im.Term)
	if e != nil {
		t.Fatal(e)
	}
	return fullReplayReference(t, r.State)
}
func gcRecoverAB(t *testing.T, b *gcSandbox, want storageformat.Snapshot) {
	t.Helper()
	current := readBytes(t, filepath.Join(b.path, "CURRENT"))
	if storageformat.ValidateManifest("CURRENT", current) != nil || !bytes.Contains(current, []byte("gen-3")) {
		t.Fatal("authority changed")
	}
	for _, name := range []string{"gen-3", "gen-2"} {
		image := readBytes(t, filepath.Join(b.path, name, "snapshot"))
		im, e := storageformat.DecodeSnapshot(image)
		if e != nil {
			t.Fatal(e)
		}
		r, e := wal.Replay(bytes.NewReader(readBytes(t, filepath.Join(b.path, name, "wal"))), im.Index, im.Term)
		if e != nil || r.TailBytes != 0 {
			t.Fatal(e)
		}
		if r.State.HardState != (storageformat.HardState{Term: 4, Vote: "n2"}) || r.State.CommitIndex != 10 || r.State.LastIndex() != 11 || !bytes.Equal(r.State.Entries[len(r.State.Entries)-1].Raw, history()[10].Raw) {
			t.Fatal("Raft metadata/speculation changed", r.State)
		}
		for attempt := 0; attempt < 2; attempt++ {
			logical, e := PrepareCompaction(gcContext(t), b.cfg, image, r.State, 10)
			if e != nil {
				t.Fatal(e)
			}
			assertLogicalRows(t, want, logical)
		}
	}
	// The ordinary authoritative storage reader must work with incomplete OLD G.
	p, e := OpenPersistence(b.path, b.cfg)
	if e != nil {
		t.Fatal(e)
	}
	assertLogicalRows(t, want, recoveredImage(t, p))
	if e = p.Close(); e != nil {
		t.Fatal(e)
	}
}
func gcLogResult(t *testing.T, ticket *gcTicket, r gcResult) {
	t.Helper()
	t.Logf("A=%s B=%s G=%s epoch=%d protected=%v actions=%v removed=%v retained=%v uncertain=%v complete=%v first_error=%v", ticket.a, ticket.b, ticket.g, ticket.epoch, ticket.result.Retained, r.Actions, r.Removed, r.Retained, r.Uncertain, r.Complete, r.Err)
}
func gcExecuteSuccess(t *testing.T) (*gcSandbox, storageformat.Snapshot) {
	t.Helper()
	b := gcFixture(t, 3)
	want := gcOracle(t, b)
	s := gcSessionFor(t, b)
	ticket := gcPlanFor(t, s)
	r := s.execute(gcContext(t), ticket, gcExecutionOps{})
	gcLogResult(t, ticket, r)
	if r.Err != nil || !r.Complete || len(r.Removed) != 3 || len(r.Actions) != 6 {
		t.Fatal(r)
	}
	if s.states["gen-1"] != "retired" {
		t.Fatal("not retired")
	}
	twice := s.execute(gcContext(t), ticket, gcExecutionOps{cut: func(string) error { t.Fatal("cached execution performed I/O"); return nil }})
	if !reflect.DeepEqual(r, twice) {
		t.Fatal("duplicate result differs")
	}
	if e := s.close(); e != nil {
		t.Fatal(e)
	}
	gcRecoverAB(t, b, want)
	return b, want
}

func TestGCIsolatedH1Matrix(t *testing.T) {
	cases := []struct {
		name string
		run  func(*testing.T)
	}{
		{"01_current", func(t *testing.T) {
			s := gcSessionFor(t, gcFixture(t, 3))
			ticket := gcPlanFor(t, s)
			before := gcTree(t, s.box.path)
			ticket.g = ticket.a
			r := s.execute(gcContext(t), ticket, gcExecutionOps{})
			if r.Err == nil || !reflect.DeepEqual(before, gcTree(t, s.box.path)) {
				t.Fatal(r)
			}
		}},
		{"02_valid_prior", func(t *testing.T) { gcExecuteSuccess(t) }},
		{"03_invalid_or_absent_prior", TestGCIsolatedGate1MissingReserveAndUnknowns},
		{"04_required_wal", func(t *testing.T) { gcUncovered(t, true) }},
		{"05_speculative_wal", func(t *testing.T) { gcUncovered(t, false) }},
		{"06_transfer_retry_pin", func(t *testing.T) {
			s := gcSessionFor(t, gcFixture(t, 3))
			ticket := gcPlanFor(t, s)
			h, e := s.pin("gen-1", "install_snapshot")
			if e != nil {
				t.Fatal(e)
			}
			retry := make(chan struct{})
			done := make(chan []byte, 1)
			go func() { <-retry; raw := make([]byte, 4); _, _ = h.file.ReadAt(raw, 0); done <- raw }()
			r := s.execute(gcContext(t), ticket, gcExecutionOps{})
			if r.Err == nil {
				t.Fatal("pinned transfer removed")
			}
			close(retry)
			select {
			case raw := <-done:
				if string(raw) != "QSN1" {
					t.Fatal("retry source lost")
				}
			case <-gcContext(t).Done():
				t.Fatal("worker stuck")
			}
			if e = h.close(); e != nil {
				t.Fatal(e)
			}
			if r = s.execute(gcContext(t), gcPlanFor(t, s), gcExecutionOps{}); r.Err != nil {
				t.Fatal(r)
			}
		}},
		{"07_pin_retiring_schedules", TestGCIsolatedGate1PinsAndAdmission},
		{"08_active_writer", TestGCIsolatedGate1WritersEpochLockAndClose},
		{"09_switch_after_plan", func(t *testing.T) {
			s := gcSessionFor(t, gcFixture(t, 3))
			ticket := gcPlanFor(t, s)
			// A valid older CURRENT is still a changed authority, not a recovery fallback.
			raw := readBytes(t, filepath.Join(s.box.path, "gen-2/snapshot"))
			im, _ := storageformat.DecodeSnapshot(raw)
			data, _ := json.Marshal(map[string]any{"format_version": 1, "generation": "gen-2", "snapshot_sha256": gcDigest(raw), "base_index": fmt.Sprint(im.Index), "base_term": fmt.Sprint(im.Term)})
			manifest, e := storageformat.SealManifest("CURRENT", data)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.mutate(func(root *os.Root) error { return root.WriteFile("CURRENT", manifest, 0600) }); e != nil {
				t.Fatal(e)
			}
			if r := s.execute(gcContext(t), ticket, gcExecutionOps{}); r.Err == nil {
				t.Fatal("stale authority accepted")
			}
		}},
		{"10_partial_cleanup", func(t *testing.T) {
			for _, cut := range []string{"before-unlink", "wal-unlinked", "wal-synced", "snapshot-unlinked", "snapshot-synced", "directory-removed", "root-synced"} {
				t.Run(cut, func(t *testing.T) { gcFault(t, cut, false, nil) })
			}
		}},
		{"11_unlink_errors", func(t *testing.T) {
			for _, fault := range []error{syscall.EACCES, syscall.EIO, syscall.ENOENT} {
				for _, after := range []bool{false, true} {
					t.Run(fmt.Sprint(fault, after), func(t *testing.T) { gcFault(t, "", after, fault) })
				}
			}
		}},
		{"12_directory_sync", func(t *testing.T) {
			for _, stage := range []string{"sync-1", "sync-2", "sync-3"} {
				t.Run(stage, func(t *testing.T) { gcFault(t, stage, false, nil) })
			}
		}},
		{"13_invalid_authority", TestGCIsolatedGate1ConfinementIdentityAndBarriers},
		{"14_fresh_recovery", func(t *testing.T) { gcExecuteSuccess(t) }},
		{"15_deduplicated_retry", gcRetryAfterRemoval},
		{"16_traversal", func(t *testing.T) {
			s := gcSessionFor(t, gcFixture(t, 3))
			markerFile, e := os.CreateTemp("", "quorumkv-gc-h3-external-marker-")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = markerFile.Write([]byte("outside-root")); e != nil {
				t.Fatal(e)
			}
			if e = markerFile.Close(); e != nil {
				t.Fatal(e)
			}
			markerPath := markerFile.Name()
			marker := readBytes(t, markerPath)
			for _, path := range []string{"../IDENTITY", markerPath, "gen-1/../gen-3"} {
				ticket := gcPlanFor(t, s)
				ticket.g = path
				if r := s.execute(gcContext(t), ticket, gcExecutionOps{}); r.Err == nil {
					t.Fatal("escape accepted")
				}
			}
			if !bytes.Equal(marker, readBytes(t, markerPath)) {
				t.Fatal("marker changed")
			}
		}},
		{"17_links_and_replacement", TestGCIsolatedGate1ConfinementIdentityAndBarriers},
		{"18_unknown_files", TestGCIsolatedGate1MissingReserveAndUnknowns},
		{"19_repeated_cleanup", func(t *testing.T) { b, _ := gcExecuteSuccess(t); gcRefuse(t, gcSessionFor(t, b)) }},
		{"20_crash_restart", gcCrashMatrix},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ctx := gcContext(t)
			test.run(t)
			if ctx.Err() != nil {
				t.Fatal("case exceeded 10 seconds", ctx.Err())
			}
		})
	}
}
func gcUncovered(t *testing.T, committed bool) {
	b := gcFixture(t, 3)
	s := gcSessionFor(t, b)
	e := s.mutate(func(root *os.Root) error {
		im, _ := storageformat.DecodeSnapshot(readBytes(t, filepath.Join(b.path, "gen-1/snapshot")))
		r, e := wal.Replay(bytes.NewReader(readBytes(t, filepath.Join(b.path, "gen-1/wal"))), im.Index, im.Term)
		if e != nil {
			return e
		}
		if committed {
			r.State.CommitIndex = 11
		} else {
			r.State.Entries[10] = entry(11, "put", 4, 1, "different", nil)
		}
		raw, e := generationWAL(r.State, im)
		if e != nil {
			return e
		}
		return root.WriteFile("gen-1/wal", raw, 0600)
	})
	if e != nil {
		t.Fatal(e)
	}
	before := gcTree(t, b.path)
	gcRefuse(t, s)
	if !reflect.DeepEqual(before, gcTree(t, b.path)) {
		t.Fatal("uncovered history changed")
	}
}
func gcFault(t *testing.T, stage string, after bool, fault error) {
	b := gcFixture(t, 3)
	want := gcOracle(t, b)
	s := gcSessionFor(t, b)
	ticket := gcPlanFor(t, s)
	injected := errors.New("injected " + stage)
	ops := gcExecutionOps{cut: func(at string) error {
		if at == stage {
			return injected
		}
		return nil
	}}
	if strings.HasPrefix(stage, "sync-") {
		n := 0
		ops.sync = func(f *os.File) error {
			n++
			if stage == fmt.Sprint("sync-", n) {
				return injected
			}
			return syscall.Fsync(int(f.Fd()))
		}
	}
	if fault != nil {
		ops.remove = func(root *os.Root, name string) error {
			if after {
				if e := root.Remove(name); e != nil {
					return e
				}
			}
			return fault
		}
	}
	r := s.execute(gcContext(t), ticket, ops)
	gcLogResult(t, ticket, r)
	if r.Err == nil || r.Complete || s.states["gen-1"] != "quarantined" {
		t.Fatal("uncertain success", r)
	}
	if next := s.execute(gcContext(t), ticket, gcExecutionOps{}); next.Err == nil {
		t.Fatal("partial request resumed")
	}
	if e := s.close(); e != nil {
		t.Fatal(e)
	}
	gcRecoverAB(t, b, want)
	next := gcSessionFor(t, b)
	if len(r.Removed) > 0 || after {
		gcRefuse(t, next)
	} // intact roots may be explicitly reproved, never automatically executed
	if r := next.execute(gcContext(t), ticket, gcExecutionOps{}); r.Err == nil {
		t.Fatal("old session ticket reused")
	}
}
func gcRetryAfterRemoval(t *testing.T) {
	b, _ := gcExecuteSuccess(t)
	image := readBytes(t, filepath.Join(b.path, "gen-3/snapshot"))
	im, _ := storageformat.DecodeSnapshot(image)
	replay, e := wal.Replay(bytes.NewReader(readBytes(t, filepath.Join(b.path, "gen-3/wal"))), im.Index, im.Term)
	if e != nil {
		t.Fatal(e)
	}
	r, e := RecoverCommitted(gcContext(t), b.cfg, image, replay.State, 1)
	if e != nil {
		t.Fatal(e)
	}
	a := worker(t, r.Machine, 10)
	// Synthetic committed continuation replaces speculation at 11; no quorum claim.
	success, idx := applied(t, submit(t, a, entry(11, "cas", 5, 1, "C", map[string]any{"exists": true, "value_b64": "QQ=="})))
	if success.Code != "COMPARE_FAILED" || idx != 3 {
		t.Fatal(success, idx)
	}
	success, idx = applied(t, submit(t, a, entry(12, "cas", 2, 1, "B", map[string]any{"exists": true, "value_b64": "QQ=="})))
	if success.Code != "OK" || !success.Applied || idx != 2 {
		t.Fatal(success, idx)
	}
	// The last successful result of client 1 remains at original index 6.
	result, idx := applied(t, submit(t, a, entry(13, "put", 1, 2, "D", nil)))
	if result.Code != "OK" || idx != 6 {
		t.Fatal(result, idx)
	}
	result, idx = applied(t, submit(t, a, entry(14, "read", 0, 0, "", nil)))
	if result.Code != "OK" || idx != 14 || string(result.Value) != "D" {
		t.Fatal(result, idx)
	}
}
func TestGCIsolatedCrashChild(t *testing.T) {
	path := os.Getenv("QUORUMKV_GC_H3_CHILD_ROOT")
	if path == "" {
		t.Skip("owned child only")
	}
	// Test-only transfer of a sandbox minted by this run's parent. The parent
	// does not open it concurrently; the ordinary package exposes no path opener.
	box := &gcSandbox{path: path, cfg: cfg(t)}
	s, e := box.open(gcContext(t))
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := s.plan(gcContext(t))
	if e != nil {
		t.Fatal(e)
	}
	stage := os.Getenv("QUORUMKV_GC_H3_CHILD_CUT")
	s.execute(gcContext(t), ticket, gcExecutionOps{cut: func(at string) error {
		if at == stage {
			os.Exit(73)
		}
		return nil
	}})
	t.Fatal("cut not reached")
}
func gcCrashMatrix(t *testing.T) {
	for _, stage := range []string{"before-unlink", "wal-unlinked", "wal-synced", "snapshot-unlinked", "snapshot-synced", "directory-removed"} {
		t.Run(stage, func(t *testing.T) {
			b := gcFixture(t, 3)
			want := gcOracle(t, b)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGCIsolatedCrashChild$", "-test.timeout=8s")
			cmd.Env = append(os.Environ(), "QUORUMKV_GC_H3_CHILD_ROOT="+b.path, "QUORUMKV_GC_H3_CHILD_CUT="+stage)
			output, e := cmd.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(e, &exit) || exit.ExitCode() != 73 {
				t.Fatalf("child: %v %s", e, output)
			}
			before := gcTree(t, b.path)
			gcRecoverAB(t, b, want)
			s := gcSessionFor(t, b)
			if stage != "before-unlink" {
				gcRefuse(t, s)
			} // intact pre-unlink is a fresh valid plan, never automatic execution
			if !reflect.DeepEqual(before, gcTree(t, b.path)) {
				t.Fatal("restart silently cleaned residue")
			}
		})
	}
}
func TestGCIsolatedQuotaVariants(t *testing.T) {
	// Arithmetic quota seams, no SSD filling. Protected old+new+staging/control
	// bytes may exceed the hard cap; refusal is independent of reclaimable G.
	for _, caseNo := range []int{3, 10, 12} {
		t.Run(fmt.Sprint(caseNo), func(t *testing.T) {
			b := gcFixture(t, 3)
			s := gcSessionFor(t, b)
			scan, e := s.scan(gcContext(t))
			if e != nil {
				t.Fatal(e)
			}
			before := gcTree(t, b.path)
			var used int64
			for _, f := range scan.Files {
				if f.Kind != "generation_directory" {
					used += f.Size
				}
			}
			if !gcBudget(scan, 0, used+wal.ControlReserve) || gcBudget(scan, 1, used+wal.ControlReserve) {
				t.Fatal("peak reservation arithmetic")
			}
			s.budget = used + wal.ControlReserve - 1
			gcRefuse(t, s)
			if !reflect.DeepEqual(before, gcTree(t, b.path)) {
				t.Fatal("quota sacrificed protected files")
			}
			if caseNo == 3 {
				gcRefuse(t, gcSessionFor(t, gcFixture(t, 1)))
				return
			}
			stage := "wal-unlinked"
			if caseNo == 12 {
				stage = "sync-1"
			}
			gcFault(t, stage, false, nil)
		})
	}
}

func TestGCIsolatedMutationAtUnlinkAndCancellation(t *testing.T) {
	for _, variant := range []string{"replace", "unknown", "cancel"} {
		t.Run(variant, func(t *testing.T) {
			b := gcFixture(t, 3)
			want := gcOracle(t, b)
			s := gcSessionFor(t, b)
			ticket := gcPlanFor(t, s)
			ctx, cancel := context.WithCancel(gcContext(t))
			defer cancel()
			r := s.execute(ctx, ticket, gcExecutionOps{cut: func(at string) error {
				if at != "before-wal" {
					return nil
				}
				switch variant {
				case "cancel":
					cancel()
				case "unknown":
					return os.WriteFile(filepath.Join(b.path, "gen-1/manifest"), []byte("unclassified"), 0600)
				case "replace":
					if e := os.Rename(filepath.Join(b.path, "gen-1"), filepath.Join(b.path, "held-original")); e != nil {
						return e
					}
					return os.Mkdir(filepath.Join(b.path, "gen-1"), 0700)
				}
				return nil
			}})
			if r.Err == nil || len(r.Removed) != 0 || len(r.Actions) != 0 {
				t.Fatal("mutation crossed revalidation", r)
			}
			if e := s.close(); e != nil {
				t.Fatal(e)
			}
			gcRecoverAB(t, b, want)
		})
	}
}
