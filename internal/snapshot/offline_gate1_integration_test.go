//go:build darwin

package snapshot_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/node"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var offlineDeadlines sync.Map

func offlineContext(t *testing.T) context.Context {
	t.Helper()
	if v, ok := offlineDeadlines.Load(t); ok {
		return v.(context.Context)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	actual, loaded := offlineDeadlines.LoadOrStore(t, ctx)
	if loaded {
		cancel()
		return actual.(context.Context)
	}
	t.Cleanup(func() { cancel(); offlineDeadlines.Delete(t) })
	return ctx
}

func offlineHarness(t *testing.T, counts [3]int, lagging ...bool) (*snapshot.OfflineHarnessForTesting, [3]*node.Node) {
	t.Helper()
	ctx := offlineContext(t)
	var reserved []net.Listener
	constructor := snapshot.NewOfflineHarnessForTesting
	if len(lagging) > 0 && lagging[0] {
		constructor = snapshot.NewOfflineHarnessWithLaggingFollowerForTesting
	}
	h, e := constructor(ctx, func(paths [3]string) ([3]config.Config, error) {
		var out [3]config.Config
		raw, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
		if e != nil {
			return out, e
		}
		var fixture struct{ Configuration map[string]any }
		if e = json.Unmarshal(raw, &fixture); e != nil {
			return out, e
		}
		var members [3]config.Member
		for i := range members {
			peer, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				return out, e
			}
			reserved = append(reserved, peer)
			client, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				return out, e
			}
			reserved = append(reserved, client)
			members[i] = config.Member{ID: fmt.Sprint("n", i+1), Peer: peer.Addr().String(), Client: client.Addr().String()}
		}
		for i := range out {
			c := fixture.Configuration
			c["members"] = members
			c["node_id"] = members[i].ID
			c["peer_addr"] = members[i].Peer
			c["client_addr"] = members[i].Client
			c["data_dir"] = paths[i]
			raw, e = json.Marshal(c)
			if e != nil {
				return out, e
			}
			out[i], e = config.Parse(raw)
			if e != nil {
				return out, e
			}
		}
		return out, nil
	}, counts)
	for _, l := range reserved {
		_ = l.Close()
	}
	if e != nil {
		t.Fatal(e)
	}
	t.Log("owned roots:", h.Configurations()[0].DataDir(), h.Configurations()[1].DataDir(), h.Configurations()[2].DataDir())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = h.FinishForTesting(ctx)
	})
	nodes, e := h.StartForTesting(ctx, func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		return node.StartAPIWithInstallSnapshot(c)
	})
	if e != nil {
		t.Fatal(e)
	}
	var out [3]*node.Node
	for i, n := range nodes {
		out[i] = n.(*node.Node)
	}
	return h, out
}
func offlineTree(t *testing.T, roots [3]config.Config) map[string]string {
	t.Helper()
	out := map[string]string{}
	for i, c := range roots {
		e := filepath.WalkDir(c.DataDir(), func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			rel, _ := filepath.Rel(c.DataDir(), path)
			key := fmt.Sprint(i, "/", rel)
			v := info.Mode().String() + info.ModTime().String()
			if info.Mode().IsRegular() {
				raw, e := os.ReadFile(path)
				if e != nil {
					return e
				}
				sum := sha256.Sum256(raw)
				v += hex.EncodeToString(sum[:])
			}
			out[key] = v
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	return out
}
func offlineStopped(t *testing.T, h *snapshot.OfflineHarnessForTesting) {
	t.Helper()
	if e := h.StopForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
}
func requireOfflineRefusal(t *testing.T, h *snapshot.OfflineHarnessForTesting) {
	t.Helper()
	s, e := h.OpenForTesting(offlineContext(t), 0)
	if e == nil {
		_ = s.CloseForTesting(offlineContext(t))
		t.Fatal("unsafe offline session admitted")
	}
}
func TestOfflineGate1ThreeNodesStopPreviewAndThreeLocks(t *testing.T) {
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	requireOfflineRefusal(t, h)
	if e := h.StopNodeForTesting(offlineContext(t), 0); e != nil {
		t.Fatal(e)
	}
	requireOfflineRefusal(t, h)
	offlineStopped(t, h)
	before := offlineTree(t, h.Configurations())
	s, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	first, e := s.PreviewForTesting(offlineContext(t))
	if e != nil {
		t.Fatal(e)
	}
	second, e := s.PreviewForTesting(offlineContext(t))
	if e != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("nondeterministic preview", first, second, e)
	}
	if first.Cluster != "three_stopped_locked" || first.Active != "gen-3" || first.Archive != "gen-2" || first.Candidate != "gen-1" || len(first.Candidates) != 3 || len(first.Protected) != 9 {
		t.Fatal(first)
	}
	for _, c := range h.Configurations() {
		l, e := storagefs.AcquireExisting(c.DataDir())
		if e == nil {
			_ = l.Close()
			t.Fatal("one of three locks not held")
		}
	}
	if _, e := h.StartForTesting(offlineContext(t), func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		return node.StartAPIWithInstallSnapshot(c)
	}); e == nil {
		t.Fatal("restart while locked")
	}
	if e = s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(before, offlineTree(t, h.Configurations())) {
		t.Fatal("preview changed persistent files")
	}
	for _, c := range h.Configurations() {
		l, e := storagefs.AcquireExisting(c.DataDir())
		if e != nil {
			t.Fatal("lock leaked", e)
		}
		if e = l.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
func TestOfflineGate1LockContentionMissingAndActiveWriter(t *testing.T) {
	for _, index := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			cs := h.Configurations()
			l, e := storagefs.AcquireExisting(cs[index].DataDir())
			if e != nil {
				t.Fatal(e)
			}
			requireOfflineRefusal(t, h)
			for i, c := range cs {
				if i == index {
					continue
				}
				other, e := storagefs.AcquireExisting(c.DataDir())
				if e != nil {
					t.Fatal("partial acquisition leaked", e)
				}
				_ = other.Close()
			}
			_ = l.Close()
		})
	}
	t.Run("missing", func(t *testing.T) {
		h, _ := offlineHarness(t, [3]int{3, 3, 3})
		offlineStopped(t, h)
		root := h.Configurations()[1].DataDir()
		if e := os.Rename(filepath.Join(root, "LOCK"), filepath.Join(root, "LOCK-preserved")); e != nil {
			t.Fatal(e)
		}
		requireOfflineRefusal(t, h)
		if _, e := os.Lstat(filepath.Join(root, "LOCK")); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("missing LOCK created", e)
		}
	})
	t.Run("writer", func(t *testing.T) {
		h, _ := offlineHarness(t, [3]int{3, 3, 3})
		offlineStopped(t, h)
		c := h.Configurations()[0]
		writer, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
		if e != nil {
			t.Fatal(e)
		}
		requireOfflineRefusal(t, h)
		if e = writer.Close(); e != nil {
			t.Fatal(e)
		}
	})
}
func TestOfflineGate1ProvenanceReferencesAndShutdownError(t *testing.T) {
	zero := &snapshot.OfflineHarnessForTesting{}
	requireOfflineRefusal(t, zero)
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	reader, e := h.ReaderForTesting(0, "gen-1")
	if e != nil {
		t.Fatal(e)
	}
	offlineStopped(t, h)
	requireOfflineRefusal(t, h)
	if e = reader.Close(); e != nil {
		t.Fatal(e)
	}
	s, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.PreviewForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	if e = s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	h2, _ := offlineHarness(t, [3]int{3, 3, 3})
	h2.Cut = func(stage string) error {
		if stage == "shutdown:n2" {
			return errors.New("uncertain close certificate")
		}
		return nil
	}
	if e = h2.StopForTesting(offlineContext(t)); e == nil {
		t.Fatal("shutdown error ignored")
	}
	requireOfflineRefusal(t, h2)
}
func TestOfflineGate1MetadataPublicationAndNoReserve(t *testing.T) {
	for _, name := range []string{"IDENTITY", "CURRENT", "CURRENT.tmp", "gen-1/manifest"} {
		t.Run(name, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			path := filepath.Join(h.Configurations()[0].DataDir(), name)
			if e := os.WriteFile(path, []byte("incomplete"), 0600); e != nil {
				t.Fatal(e)
			}
			before := offlineTree(t, h.Configurations())
			requireOfflineRefusal(t, h)
			if !reflect.DeepEqual(before, offlineTree(t, h.Configurations())) {
				t.Fatal("preflight repaired evidence")
			}
		})
	}
	h, _ := offlineHarness(t, [3]int{1, 3, 3})
	offlineStopped(t, h)
	s, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.PreviewForTesting(offlineContext(t)); e == nil {
		t.Fatal("no B accepted")
	}
	if e = s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
}
func TestOfflineGate1RevalidationRootReplacementAndFaultRelease(t *testing.T) {
	t.Run("changed-after-preview", func(t *testing.T) {
		h, _ := offlineHarness(t, [3]int{3, 3, 3})
		offlineStopped(t, h)
		s, e := h.OpenForTesting(offlineContext(t), 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.PreviewForTesting(offlineContext(t)); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(h.Configurations()[2].DataDir(), "extra"), []byte("preserve"), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PreviewForTesting(offlineContext(t)); e == nil {
			t.Fatal("stale inventory")
		}
		if e = s.CloseForTesting(offlineContext(t)); e == nil {
			t.Fatal("invalid final validation accepted")
		}
		if h.RestartPermittedForTesting() {
			t.Fatal("restart on mismatch")
		}
	})
	t.Run("root-replacement", func(t *testing.T) {
		h, _ := offlineHarness(t, [3]int{3, 3, 3})
		offlineStopped(t, h)
		root := h.Configurations()[0].DataDir()
		if e := os.Rename(root, root+"-held"); e != nil {
			t.Fatal(e)
		}
		if e := os.Mkdir(root, 0700); e != nil {
			t.Fatal(e)
		}
		requireOfflineRefusal(t, h)
	})
	for _, stage := range []string{"lock.before:n1", "lock.acquired:n2", "preflight:n3"} {
		t.Run(stage, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			h.Cut = func(at string) error {
				if at == stage {
					return errors.New(stage)
				}
				return nil
			}
			requireOfflineRefusal(t, h)
			for _, c := range h.Configurations() {
				l, e := storagefs.AcquireExisting(c.DataDir())
				if e != nil {
					t.Fatal("fault leaked lock", e)
				}
				_ = l.Close()
			}
		})
	}
}

func TestOfflineGate1RejectsGenerationLinksAndTraversal(t *testing.T) {
	for _, kind := range []string{"symlink", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			root := h.Configurations()[0].DataDir()
			if kind == "symlink" {
				if e := os.Rename(filepath.Join(root, "gen-1"), filepath.Join(root, "preserved-generation")); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink("preserved-generation", filepath.Join(root, "gen-1")); e != nil {
					t.Fatal(e)
				}
			} else {
				if e := os.Link(filepath.Join(root, "gen-1/snapshot"), filepath.Join(root, "preserved-image")); e != nil {
					t.Fatal(e)
				}
			}
			requireOfflineRefusal(t, h)
		})
	}
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	offlineStopped(t, h)
	if r, e := h.ReaderForTesting(0, "../gen-1"); e == nil {
		_ = r.Close()
		t.Fatal("reader traversal")
	}
}

func TestOfflineGate1PendingOwnedWriterClose(t *testing.T) {
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	cs := h.Configurations()
	ctx := offlineContext(t)
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	h.Cut = func(stage string) error {
		if stage != "shutdown.joined:n2" {
			return nil
		}
		c := cs[1]
		w, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
		if e != nil {
			return e
		}
		close(held)
		// The actual writer remains open and owns its flock until the finite test
		// barrier authorizes Close. Done alone must not mint the cluster capability.
		select {
		case <-release:
		case <-ctx.Done():
			return errors.Join(ctx.Err(), w.Close())
		}
		return w.Close()
	}
	go func() { done <- h.StopForTesting(ctx) }()
	select {
	case <-held:
	case <-ctx.Done():
		t.Fatal("writer barrier not reached")
	}
	requireOfflineRefusal(t, h)
	if l, e := storagefs.AcquireExisting(cs[1].DataDir()); e == nil {
		_ = l.Close()
		t.Fatal("pending writer released lock")
	}
	close(release)
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("shutdown did not join")
	}
	s, e := h.OpenForTesting(ctx, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CloseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
}

func TestOfflineGate1ConfigurationMappingRefusals(t *testing.T) {
	for _, variant := range []string{"duplicate-root", "nested-root", "foreign-root", "duplicate-node", "legacy-profile", "different-cluster", "different-members"} {
		t.Run(variant, func(t *testing.T) {
			built := false
			h, e := snapshot.NewOfflineHarnessForTesting(offlineContext(t), func(paths [3]string) ([3]config.Config, error) {
				var out [3]config.Config
				for i := range out {
					name := "configuration-v2-sessions.json"
					if variant == "legacy-profile" && i == 1 {
						name = "configuration-v1.json"
					}
					raw, e := os.ReadFile(filepath.Join("../../docs/fixtures", name))
					if e != nil {
						return out, e
					}
					var fixture struct{ Configuration map[string]any }
					if e = json.Unmarshal(raw, &fixture); e != nil {
						return out, e
					}
					c := fixture.Configuration
					var members [3]config.Member
					for j := range members {
						members[j] = config.Member{ID: fmt.Sprint("n", j+1), Client: fmt.Sprint("127.0.0.1:", 19401+j), Peer: fmt.Sprint("127.0.0.1:", 19501+j)}
					}
					local := i
					dir := paths[i]
					if i == 1 {
						switch variant {
						case "duplicate-root":
							dir = paths[0]
						case "nested-root":
							dir = filepath.Join(paths[0], "nested")
						case "foreign-root":
							dir = filepath.Dir(paths[0])
						case "duplicate-node":
							local = 0
						case "different-cluster":
							c["cluster_id"] = "33333333333333333333333333333333"
						case "different-members":
							members[2].Peer = "127.0.0.1:19603"
						}
					}
					c["members"] = members
					c["node_id"] = members[local].ID
					c["client_addr"] = members[local].Client
					c["peer_addr"] = members[local].Peer
					c["data_dir"] = dir
					raw, e = json.Marshal(c)
					if e != nil {
						return out, e
					}
					out[i], e = config.Parse(raw)
					if e != nil {
						return out, e
					}
				}
				built = true
				return out, nil
			}, [3]int{3, 3, 3})
			if !built {
				t.Fatal("test configuration invalid before admission", e)
			}
			if e == nil || h != nil {
				t.Fatal("incompatible configuration/root adopted")
			}
		})
	}
}
