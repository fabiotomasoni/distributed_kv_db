//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"syscall"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func gcSet(t *testing.T, count int) string {
	t.Helper()
	root := seededRoot(t)
	if count == 1 {
		return root
	}
	first, second := diskCaptures(t)
	p := diskOwner(t, root)
	for i := 1; i < count; i++ {
		image := first
		if i > 1 {
			image = second
		}
		if _, e := p.Publish(deadline(t), image); e != nil {
			t.Fatal(e)
		}
	}
	if e := p.Close(); e != nil {
		t.Fatal(e)
	}
	return root
}
func gcTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	e := filepath.WalkDir(root, func(path string, entry os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := entry.Info()
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(root, path)
		dev, ino := gcIdentity(info)
		key := rel + ":" + strconv.FormatUint(dev, 10) + ":" + strconv.FormatUint(ino, 10) + ":" + info.Mode().String() + ":" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
		if info.Mode().IsRegular() {
			raw, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			out[key] = gcDigest(raw)
		} else {
			out[key] = info.Mode().String()
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func gcReasons(t *testing.T, p GCPlan, path string, want ...string) {
	t.Helper()
	for _, f := range p.Files {
		if f.Path == path {
			for _, r := range want {
				found := false
				for _, v := range f.KeepReasons {
					if v == r {
						found = true
					}
				}
				if !found {
					t.Fatal(path, r, f.KeepReasons)
				}
			}
			return
		}
	}
	t.Fatal("missing inventory file", path)
}
func gcBlocked(t *testing.T, p GCPlan) {
	t.Helper()
	if len(p.AuthorizedDeletes) != 0 {
		t.Fatal("undefined retention authorized deletion")
	}
	if len(p.Blockers) < 2 || p.Observation == "" {
		t.Fatal("missing blocked observation", p.Blockers)
	}
	for _, f := range p.Files {
		if len(f.KeepReasons) == 0 {
			t.Fatal("unclassified file", f.Path)
		}
	}
}
func TestGCPlannerDeterministicGraphAndNoFilesystemWrites(t *testing.T) {
	for _, count := range []int{1, 2, 3} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			root := gcSet(t, count)
			before := gcTree(t, root)
			refs := GCReferences{Known: true, Epoch: "closed-test-1"}
			p, e := InspectGC(deadline(t), root, cfg(t), refs)
			if e != nil {
				t.Fatal(e)
			}
			gcBlocked(t, p)
			if len(p.Generations) != count || p.ObservedGeneration != "gen-"+strconv.Itoa(count) {
				t.Fatal(p.Generations, p.ObservedGeneration)
			}
			gcReasons(t, p, p.ObservedGeneration+"/wal", "active_recovery_source", "required_committed_and_speculative_suffix")
			last := p.Generations[count-1]
			if !last.Valid || last.CommitIndex != 10 || last.LastIndex != 11 || last.Term != 4 || last.Vote != "n2" || last.LogicalSHA256 == "" {
				t.Fatal(last)
			}
			again, e := InspectGC(deadline(t), root, cfg(t), refs)
			if e != nil || !reflect.DeepEqual(p, again) {
				t.Fatal("nondeterministic plan", e)
			}
			fresh, e := RevalidateGC(deadline(t), root, cfg(t), refs, p)
			if e != nil || fresh.Observation != p.Observation {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(before, gcTree(t, root)) {
				t.Fatal("planner changed namespace/bytes/mode/mtime/inode")
			}
			// Detailed original full-prefix oracle includes sessions/digests/CAS results;
			// planning does not substitute equal KV for equivalent Raft/session state.
			owner := diskOwner(t, root)
			d, e := owner.Recover(deadline(t))
			if e != nil {
				t.Fatal(e)
			}
			if d.Log.CommitIndex != 10 || d.Log.LastIndex() != 11 {
				t.Fatal(d.Log)
			}
			assertLogicalRows(t, fullReplayReference(t, fullSourceState(t, root)), recoveredImage(t, owner))
			_ = owner.Close()
		})
	}
}
func fullSourceState(t *testing.T, root string) wal.State {
	t.Helper()
	raw := readBytes(t, filepath.Join(root, "gen-1", "wal"))
	r, e := wal.Replay(bytes.NewReader(raw), 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	return r.State
}
func TestGCPlannerNumericGenerationOrderAndDeclaredProtection(t *testing.T) {
	root := gcSet(t, 3)
	if e := os.Rename(filepath.Join(root, "gen-3"), filepath.Join(root, "gen-10")); e != nil {
		t.Fatal(e)
	}
	raw := readBytes(t, filepath.Join(root, "CURRENT"))
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	delete(m, "checksum")
	m["generation"] = "gen-10"
	raw, _ = json.Marshal(m)
	raw, e := storageformat.SealManifest("CURRENT", raw)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "CURRENT"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	refs := GCReferences{Known: true, Epoch: "pins-1", Items: []GCReference{{"install_snapshot", "gen-2", "transfer-1"}, {"reader", "gen-1", "reader-1"}, {"retention", "gen-1", "protected-1"}, {"writer", "gen-10", "writer-1"}, {"recovery", "gen-1", "recovery-1"}}}
	p, e := InspectGC(deadline(t), root, cfg(t), refs)
	if e != nil {
		t.Fatal(e)
	}
	gcBlocked(t, p)
	got := []string{}
	for _, g := range p.Generations {
		got = append(got, g.Name)
	}
	if !reflect.DeepEqual(got, []string{"gen-1", "gen-2", "gen-10"}) {
		t.Fatal(got)
	}
	gcReasons(t, p, "gen-2/snapshot", "declared_install_snapshot")
	gcReasons(t, p, "gen-1/wal", "declared_reader", "declared_retention", "declared_recovery")
	gcReasons(t, p, "gen-10/wal", "declared_writer")
	if len(p.Potential) != 0 {
		t.Fatal("protected sources became potential", p.Potential)
	}
	for i, j := 0, len(refs.Items)-1; i < j; i, j = i+1, j-1 {
		refs.Items[i], refs.Items[j] = refs.Items[j], refs.Items[i]
	}
	again, e := InspectGC(deadline(t), root, cfg(t), refs)
	if e != nil || again.Observation != p.Observation {
		t.Fatal("reference map/order affects decision", e)
	}
}
func TestGCPlannerCorruptionUnknownsAndIncompletePublicationsPreserved(t *testing.T) {
	for _, mode := range []string{"current", "identity", "current-snapshot", "old-snapshot", "wal", "tail", "missing", "staging", "current-tmp", "unknown", "noncanonical", "unresolved", "unknown-pin", "missing-lock"} {
		t.Run(mode, func(t *testing.T) {
			root := gcSet(t, 2)
			refs := GCReferences{Known: true, Epoch: "test-1"}
			write := func(name string, b []byte) {
				t.Helper()
				if e := os.WriteFile(filepath.Join(root, name), b, 0600); e != nil {
					t.Fatal(e)
				}
			}
			switch mode {
			case "current":
				write("CURRENT", []byte("bad"))
			case "identity":
				write("IDENTITY", []byte("bad"))
			case "current-snapshot":
				write("gen-2/snapshot", []byte("bad"))
			case "old-snapshot":
				write("gen-1/snapshot", []byte("bad"))
			case "wal":
				write("gen-2/wal", []byte("bad"))
			case "tail":
				raw := readBytes(t, filepath.Join(root, "gen-2/wal"))
				write("gen-2/wal", append(raw, []byte{1, 2, 3}...))
			case "missing":
				if e := os.Remove(filepath.Join(root, "gen-2/snapshot")); e != nil {
					t.Fatal(e)
				}
			case "staging":
				if e := os.Mkdir(filepath.Join(root, "gen-3.tmp"), 0700); e != nil {
					t.Fatal(e)
				}
				write("gen-3.tmp/snapshot", []byte("partial"))
			case "current-tmp":
				write("CURRENT.tmp", readBytes(t, filepath.Join(root, "CURRENT")))
			case "unknown":
				if e := os.Mkdir(filepath.Join(root, "unrecognized"), 0700); e != nil {
					t.Fatal(e)
				}
				write("unrecognized/protected", []byte("do not inspect recursively"))
			case "noncanonical":
				if e := os.Mkdir(filepath.Join(root, "gen-01"), 0700); e != nil {
					t.Fatal(e)
				}
			case "unresolved":
				refs.Items = []GCReference{{"install_snapshot", "gen-99", "transfer"}}
			case "unknown-pin":
				refs.Items = []GCReference{{"unspecified", "gen-1", "unknown"}}
			case "missing-lock":
				if e := os.Remove(filepath.Join(root, "LOCK")); e != nil {
					t.Fatal(e)
				}
			}
			before := gcTree(t, root)
			p, e := InspectGC(deadline(t), root, cfg(t), refs)
			if e != nil {
				t.Fatal(e)
			}
			gcBlocked(t, p)
			if mode == "current-tmp" {
				gcReasons(t, p, "gen-2/wal", "unpublished_manifest_reference")
			} else if len(p.Blockers) == 2 {
				t.Fatal("corruption/uncertainty not recorded", mode, p.Blockers)
			}
			if !reflect.DeepEqual(before, gcTree(t, root)) {
				t.Fatal("invalid evidence repaired or removed")
			}
		})
	}
}
func TestGCPlannerRevalidationDetectsPinReleaseSwitchAppendAndTampering(t *testing.T) {
	for _, mode := range []string{"new-pin", "release-pin", "publication", "append", "replacement", "tamper"} {
		t.Run(mode, func(t *testing.T) {
			root := gcSet(t, 2)
			refs := GCReferences{Known: true, Epoch: "refs-1"}
			if mode == "release-pin" {
				refs.Items = []GCReference{{"install_snapshot", "gen-1", "transfer"}}
			}
			old, e := InspectGC(deadline(t), root, cfg(t), refs)
			if e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "new-pin":
				refs.Items = []GCReference{{"install_snapshot", "gen-1", "new-transfer"}}
			case "release-pin":
				refs.Items = nil
				refs.Epoch = "refs-2"
			case "publication":
				p := diskOwner(t, root)
				_, image := diskCaptures(t)
				if _, e = p.Publish(deadline(t), image); e != nil {
					t.Fatal(e)
				}
				_ = p.Close()
			case "append":
				c := cfg(t)
				s, e := wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
				if e != nil {
					t.Fatal(e)
				}
				if _, e = s.Append([]byte(`{"hard_state":{"current_term":"5","voted_for":null}}`)); e != nil {
					t.Fatal(e)
				}
				_ = s.Close()
			case "replacement":
				path := filepath.Join(root, "gen-1/snapshot")
				raw := readBytes(t, path)
				if e = os.Rename(path, path+".held"); e != nil {
					t.Fatal(e)
				}
				if e = os.WriteFile(path, raw, 0600); e != nil {
					t.Fatal(e)
				}
			case "tamper":
				old.AuthorizedDeletes = []string{"gen-1/wal"}
			}
			before := gcTree(t, root)
			if _, e = RevalidateGC(deadline(t), root, cfg(t), refs, old); !errors.Is(e, ErrGCObservation) {
				t.Fatal("stale plan accepted", e)
			}
			if !reflect.DeepEqual(before, gcTree(t, root)) {
				t.Fatal("revalidation changed files")
			}
		})
	}
}
func TestGCPlannerDetectsConcurrentPublicationAndRootReplacement(t *testing.T) {
	for _, mode := range []string{"publication", "root-replacement"} {
		t.Run(mode, func(t *testing.T) {
			root := gcSet(t, 1)
			entered, release := make(chan struct{}), make(chan struct{})
			done := make(chan error, 1)
			go func() {
				_, e := inspectGC(deadline(t), root, cfg(t), GCReferences{Known: true}, func() error { close(entered); <-release; return nil })
				done <- e
			}()
			select {
			case <-entered:
			case <-deadline(t).Done():
				t.Fatal("no planning seam")
			}
			if mode == "publication" {
				p := diskOwner(t, root)
				image, _ := diskCaptures(t)
				if _, e := p.Publish(deadline(t), image); e != nil {
					t.Fatal(e)
				}
				_ = p.Close()
			} else {
				if e := os.Rename(root, root+"-original"); e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { _ = os.RemoveAll(root + "-original") })
				if e := os.Mkdir(root, 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(filepath.Join(root, "marker"), []byte("replacement"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			close(release)
			select {
			case e := <-done:
				if !errors.Is(e, ErrGCObservation) {
					t.Fatal("mixed observation accepted", e)
				}
			case <-deadline(t).Done():
				t.Fatal("planning deadlock")
			}
		})
	}
}
func TestGCPlannerPathConfinementSymlinksHardlinksAndSpecialFiles(t *testing.T) {
	for _, mode := range []string{"relative", "traversal", "root-link", "generation-link", "file-link", "hardlink", "fifo", "reference-traversal"} {
		t.Run(mode, func(t *testing.T) {
			root := gcSet(t, 1)
			outside := t.TempDir()
			_ = os.Chmod(outside, 0700)
			marker := filepath.Join(outside, "marker")
			if e := os.WriteFile(marker, []byte("outside-marker"), 0600); e != nil {
				t.Fatal(e)
			}
			path := root
			refs := GCReferences{Known: true}
			switch mode {
			case "relative":
				path = "relative/root"
			case "traversal":
				path = root + "/../" + filepath.Base(root)
			case "root-link":
				path = root + "-link"
				if e := os.Symlink(root, path); e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { _ = os.Remove(path) })
			case "generation-link":
				if e := os.Symlink(outside, filepath.Join(root, "gen-2")); e != nil {
					t.Fatal(e)
				}
			case "file-link":
				if e := os.Remove(filepath.Join(root, "gen-1/snapshot")); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(marker, filepath.Join(root, "gen-1/snapshot")); e != nil {
					t.Fatal(e)
				}
			case "hardlink":
				if e := os.Link(marker, filepath.Join(root, "unknown-hardlink")); e != nil {
					t.Fatal(e)
				}
			case "fifo":
				if e := syscall.Mkfifo(filepath.Join(root, "unknown-fifo"), 0600); e != nil {
					t.Fatal(e)
				}
			case "reference-traversal":
				refs.Items = []GCReference{{"reader", "../../outside", "reader"}}
			}
			p, e := InspectGC(deadline(t), path, cfg(t), refs)
			if mode == "relative" || mode == "traversal" || mode == "root-link" {
				if e == nil {
					t.Fatal("unsafe root accepted")
				}
			} else {
				if e != nil {
					t.Fatal(e)
				}
				gcBlocked(t, p)
				if len(p.Blockers) == 2 {
					t.Fatal("unsafe/unknown reference unrecorded")
				}
			}
			if string(readBytes(t, marker)) != "outside-marker" {
				t.Fatal("external marker changed")
			}
		})
	}
}
func TestGCPlannerCancellationFaultAndUnknownReferences(t *testing.T) {
	root := gcSet(t, 2)
	before := gcTree(t, root)
	unknown, e := InspectGC(deadline(t), root, cfg(t), GCReferences{})
	if e != nil {
		t.Fatal(e)
	}
	gcBlocked(t, unknown)
	gcReasons(t, unknown, "gen-1/wal", "unknown_active_references")
	if len(unknown.Potential) != 0 {
		t.Fatal("unknown pins treated as released")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = InspectGC(ctx, root, cfg(t), GCReferences{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	injected := errors.New("after-plan observation fault")
	if _, e = inspectGC(deadline(t), root, cfg(t), GCReferences{Known: true}, func() error { return injected }); !errors.Is(e, injected) {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(before, gcTree(t, root)) {
		t.Fatal("cancellation/fault changed storage")
	}
}
