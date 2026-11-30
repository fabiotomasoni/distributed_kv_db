//go:build darwin

package snapshot_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/node"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
)

func offlinePreview(t *testing.T, h *snapshot.OfflineHarnessForTesting) (*snapshot.OfflineSessionForTesting, snapshot.OfflinePreviewForTesting) {
	t.Helper()
	s, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.PreviewForTesting(offlineContext(t))
	if e != nil {
		_ = s.CloseForTesting(offlineContext(t))
		t.Fatal(e)
	}
	return s, p
}
func TestOfflineGate2ExplicitSingleCandidateAndCachedResult(t *testing.T) {
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	edited := p
	edited.Candidate = "../outside"
	if r := s.ExecuteForTesting(offlineContext(t), edited, snapshot.OfflineExecutionFaultsForTesting{}); r.Err == nil {
		t.Fatal("edited preview admitted")
	}
	r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{})
	if r.Err != nil || !r.Complete || !r.Validated || r.Quarantined || len(r.Removed) != 3 {
		t.Fatalf("execution: %+v", r)
	}
	t.Logf("J11 actions=%v removed=%v", r.Actions, r.Removed)
	want := []string{"unlink:" + p.Candidate + "/wal", "sync:" + p.Candidate, "unlink:" + p.Candidate + "/snapshot", "sync:" + p.Candidate, "rmdir:" + p.Candidate, "sync:root"}
	if !reflect.DeepEqual(r.Actions, want) {
		t.Fatalf("order %v", r.Actions)
	}
	before := offlineTree(t, h.Configurations())
	again := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{Cut: func(string) error { t.Fatal("cached execution performed IO"); return nil }})
	if !reflect.DeepEqual(r, again) || !reflect.DeepEqual(before, offlineTree(t, h.Configurations())) {
		t.Fatal("cached result changed")
	}
	for _, c := range h.Configurations() {
		if l, e := storagefs.AcquireExisting(c.DataDir()); e == nil {
			_ = l.Close()
			t.Fatal("lock released before validation")
		}
	}
	if e := s.DiagnoseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	if e := s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	if !h.RestartPermittedForTesting() {
		t.Fatal("verified restart denied")
	}
	// No second candidate exists. Fresh session may inspect, but cannot mint a plan.
	next, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = next.PreviewForTesting(offlineContext(t)); e == nil {
		t.Fatal("second generation eligible")
	}
	if e = next.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
}
func TestOfflineGate2PartialSyncQuotaAndRestartRefusal(t *testing.T) {
	injected := errors.New("owned deterministic quota/io fault")
	tests := []struct {
		name string
		f    snapshot.OfflineExecutionFaultsForTesting
	}{
		{"after-first-unlink", snapshot.OfflineExecutionFaultsForTesting{Cut: func(s string) error {
			if s == "wal-unlinked" {
				return injected
			}
			return nil
		}}},
		{"quota-before-unlink", snapshot.OfflineExecutionFaultsForTesting{UnlinkAt: 1, UnlinkError: injected}},
		{"unlink-uncertain", snapshot.OfflineExecutionFaultsForTesting{UnlinkAt: 1, UnlinkError: injected, UnlinkAfterEffect: true}},
		{"first-directory-sync", snapshot.OfflineExecutionFaultsForTesting{SyncAt: 1, SyncError: injected}},
		{"second-directory-sync", snapshot.OfflineExecutionFaultsForTesting{SyncAt: 2, SyncError: injected}},
		{"final-root-sync", snapshot.OfflineExecutionFaultsForTesting{SyncAt: 3, SyncError: injected}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			s, p := offlinePreview(t, h)
			r := s.ExecuteForTesting(offlineContext(t), p, tc.f)
			if !errors.Is(r.Err, injected) || r.Complete || r.Validated || !r.Quarantined {
				t.Fatalf("first error/result: %+v", r)
			}
			t.Logf("actions=%v removed=%v retained=%v uncertain=%v first=%v", r.Actions, r.Removed, r.Retained, r.Uncertain, r.Err)
			if e := s.DiagnoseForTesting(offlineContext(t)); e != nil {
				t.Fatal("readonly A/B:", e)
			}
			before := offlineTree(t, h.Configurations())
			if r = s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{}); r.Err == nil {
				t.Fatal("failed session resumed")
			}
			if e := s.CloseForTesting(offlineContext(t)); e == nil {
				t.Fatal("failed close reported success")
			}
			if h.RestartPermittedForTesting() {
				t.Fatal("partial restart authorized")
			}
			requireOfflineRefusal(t, h)
			if _, e := h.StartForTesting(offlineContext(t), func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
				t.Fatal("restart factory invoked")
				return nil, nil
			}); e == nil {
				t.Fatal("restart allowed")
			}
			if !reflect.DeepEqual(before, offlineTree(t, h.Configurations())) {
				t.Fatal("diagnosis/refusal mutated residue")
			}
		})
	}
}
func TestOfflineGate2AdmissionFinalAndReleaseFaults(t *testing.T) {
	for _, stage := range []string{"revalidate", "prepare.plan", "session.execute", "final.validate", "release:n2"} {
		t.Run(stage, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			s, p := offlinePreview(t, h)
			injected := errors.New(stage)
			h.Cut = func(s string) error {
				if s == stage {
					return injected
				}
				return nil
			}
			r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{})
			if stage != "release:n2" && !errors.Is(r.Err, injected) {
				t.Fatalf("fault not observed: %+v", r)
			}
			if e := s.CloseForTesting(offlineContext(t)); e == nil {
				t.Fatal("fault close succeeded")
			}
			if h.RestartPermittedForTesting() {
				t.Fatal("uncertainty cleared")
			}
			for _, c := range h.Configurations() {
				l, e := storagefs.AcquireExisting(c.DataDir())
				if e != nil {
					t.Fatal("leaked lock", e)
				}
				if e = l.Close(); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
func offlineLeader(t *testing.T, nodes []*node.Node) int {
	t.Helper()
	ctx := offlineContext(t)
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		for i, n := range nodes {
			if n != nil {
				if s, ok := n.ElectionStatus(); ok && s.Role == raft.Leader && s.CommitIndex >= 12 && s.LastApplied >= s.CommitIndex {
					return i
				}
			}
		}
		select {
		case <-ctx.Done():
			t.Fatal("no applied majority leader")
		case <-tick.C:
		}
	}
}
func offlineCall(t *testing.T, h *snapshot.OfflineHarnessForTesting, nodes []*node.Node, kind, raw string) clientapi.Response {
	t.Helper()
	i := offlineLeader(t, nodes)
	c, e := clientapi.NewClient(h.Configurations()[i])
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	var r clientapi.Response
	if kind == "GET" {
		r, _, e = c.Get(offlineContext(t), h.Configurations()[i].NodeID(), []byte(raw))
	} else {
		r, _, e = c.Write(offlineContext(t), h.Configurations()[i].NodeID(), kind, []byte(raw))
	}
	if e != nil || r.Outcome != "completed" {
		t.Fatalf("%s: %+v %v", kind, r, e)
	}
	return r
}
func TestOfflineGate2DistributedRestartMajorityAndCAS(t *testing.T) {
	h, n := offlineHarness(t, [3]int{3, 3, 3})
	nodes := n[:]
	offlineLeader(t, nodes)
	// Change x so replaying the original failed CAS could incorrectly succeed.
	offlineCall(t, h, nodes, "put", `{"client_id":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","sequence":1,"key":"x","value_b64":"QQ=="}`)
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	if r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{}); r.Err != nil {
		t.Fatal(r.Err)
	}
	if e := s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	// Start two actual members, wait for their majority, then start member three.
	var restarted []*node.Node
	_, e := h.StartForTesting(offlineContext(t), func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		if len(restarted) == 2 {
			offlineLeader(t, restarted)
		}
		n, e := node.StartAPIWithInstallSnapshot(c)
		if e == nil {
			restarted = append(restarted, n)
		}
		return n, e
	})
	if e != nil {
		t.Fatal(e)
	}
	success := offlineCall(t, h, restarted, "cas", `{"client_id":"00000000000000000000000000000002","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qg=="}`)
	failed := offlineCall(t, h, restarted, "cas", `{"client_id":"00000000000000000000000000000005","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw=="}`)
	if success.Index != "2" || success.Applied == nil || !*success.Applied || failed.Index != "3" || failed.Applied == nil || *failed.Applied {
		t.Fatalf("original CAS outcomes: %+v %+v", success, failed)
	}
	got := offlineCall(t, h, restarted, "GET", `{"key":"x"}`)
	if got.ValueB64 == nil || *got.ValueB64 != "QQ==" || got.Index == "2" || got.Index == "3" {
		t.Fatalf("fresh read: %+v", got)
	}
	offlineStopped(t, h)
	// Full per-node recovery is checked by a new locked readonly session, not KV alone.
	verify, e := h.OpenForTesting(offlineContext(t), 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = verify.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
}
func TestOfflineGate2ExternalMarkerAndReplacedLOCK(t *testing.T) {
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	outside, e := os.CreateTemp("", "quorumkv-k-outside-")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = outside.WriteString("owned external marker"); e != nil {
		t.Fatal(e)
	}
	if e = outside.Close(); e != nil {
		t.Fatal(e)
	}
	before, e := os.Stat(outside.Name())
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := os.ReadFile(outside.Name())
	lock := filepath.Join(h.Configurations()[1].DataDir(), "LOCK")
	if e = os.Rename(lock, lock+".preserved"); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(lock, nil, 0600); e != nil {
		t.Fatal(e)
	}
	r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{})
	if r.Err == nil || len(r.Actions) != 0 {
		t.Fatal("replacement admitted")
	}
	_ = s.CloseForTesting(offlineContext(t))
	after, _ := os.Stat(outside.Name())
	now, _ := os.ReadFile(outside.Name())
	if !os.SameFile(before, after) || !reflect.DeepEqual(raw, now) {
		t.Fatal("external marker touched")
	}
}

// A single owned transport drops the final InstallSnapshot ACK after the real
// receiver publishes it. The old leader is then stopped, forcing a higher-term
// election and retry through the same Phase F path after offline maintenance.
type offlineLostACKListener struct {
	net.Listener
	armed         atomic.Bool
	seen, release chan struct{}
	once          sync.Once
}
type offlineLostACKConn struct {
	net.Conn
	owner *offlineLostACKListener
}

func (l *offlineLostACKListener) Accept() (net.Conn, error) {
	c, e := l.Listener.Accept()
	if e != nil {
		return nil, e
	}
	return &offlineLostACKConn{c, l}, nil
}
func (l *offlineLostACKListener) unblock() { l.once.Do(func() { close(l.release) }) }
func (c *offlineLostACKConn) Write(b []byte) (int, error) {
	if bytes.Contains(b, []byte(`"installed_index"`)) && c.owner.armed.CompareAndSwap(true, false) {
		close(c.owner.seen)
		<-c.owner.release
		_ = c.Conn.Close()
		return 0, io.ErrClosedPipe
	}
	return c.Conn.Write(b)
}
func TestOfflineGate2LaggingFollowerLostACKAndTermChange(t *testing.T) {
	h, n := offlineHarness(t, [3]int{3, 3, 1}, true)
	ctx := offlineContext(t)
	if e := h.StopNodeForTesting(ctx, 2); e != nil {
		t.Fatal(e)
	}
	nodes := []*node.Node{n[0], n[1]}
	offlineLeader(t, nodes)
	offlineCall(t, h, nodes, "put", `{"client_id":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","sequence":1,"key":"x","value_b64":"QQ=="}`)
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	if r := s.ExecuteForTesting(ctx, p, snapshot.OfflineExecutionFaultsForTesting{}); r.Err != nil {
		t.Fatal(r.Err)
	}
	if e := s.CloseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	var ns []*node.Node
	var loss *offlineLostACKListener
	old := -1
	_, e := h.StartForTesting(ctx, func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		if len(ns) == 2 {
			old = offlineLeader(t, ns)
		}
		node, e := node.StartAPIWithInstallSnapshotTransportForTesting(c, func(network, addr string) (net.Listener, error) {
			l, e := net.Listen(network, addr)
			if e == nil && c.NodeID() == "n3" && addr == c.Local().Peer {
				loss = &offlineLostACKListener{Listener: l, seen: make(chan struct{}), release: make(chan struct{})}
				loss.armed.Store(true)
				return loss, nil
			}
			return l, e
		})
		if e == nil {
			ns = append(ns, node)
		}
		return node, e
	})
	if e != nil {
		t.Fatal(e)
	}
	defer loss.unblock()
	select {
	case <-loss.seen:
	case <-ctx.Done():
		t.Fatal("InstallSnapshot ACK not observed")
	}
	oldStatus, _ := ns[old].ElectionStatus()
	for _, p := range oldStatus.Progress {
		if p.ID == "n3" && p.MatchIndex >= 10 {
			t.Fatal("lost ACK advanced match")
		}
	}
	if e = h.StopNodeForTesting(ctx, old); e != nil {
		t.Fatal(e)
	}
	loss.unblock()
	live := append([]*node.Node(nil), ns...)
	live[old] = nil
	next := offlineLeader(t, live)
	status, _ := ns[next].ElectionStatus()
	if status.Term <= oldStatus.Term {
		t.Fatal("no higher term")
	}
	got := offlineCall(t, h, live, "GET", `{"key":"x"}`)
	if got.ValueB64 == nil || *got.ValueB64 != "QQ==" {
		t.Fatal(got)
	}
	success := offlineCall(t, h, live, "cas", `{"client_id":"00000000000000000000000000000002","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qg=="}`)
	failed := offlineCall(t, h, live, "cas", `{"client_id":"00000000000000000000000000000005","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw=="}`)
	if success.Index != "2" || success.Applied == nil || !*success.Applied || failed.Index != "3" || failed.Applied == nil || *failed.Applied {
		t.Fatal("session image changed", success, failed)
	}
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		l, _ := ns[next].ElectionStatus()
		f, _ := ns[2].ElectionStatus()
		if f.LastApplied == l.CommitIndex && f.CommitIndex == l.CommitIndex {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("follower did not converge")
		case <-tick.C:
		}
	}
	if ns[2].Recovered().BaseIndex != 10 {
		t.Fatal("follower did not install snapshot boundary")
	}
	// The transferred snapshot payload must match the authoritative source byte
	// for byte, including the canonical session table, not merely its base index.
	source, e := os.ReadFile(filepath.Join(h.Configurations()[0].DataDir(), "gen-3/snapshot"))
	if e != nil {
		t.Fatal(e)
	}
	manifest, e := os.ReadFile(filepath.Join(h.Configurations()[2].DataDir(), "CURRENT"))
	if e != nil {
		t.Fatal(e)
	}
	var current struct {
		Generation string `json:"generation"`
	}
	if e = json.Unmarshal(manifest, &current); e != nil {
		t.Fatal(e)
	}
	installed, e := os.ReadFile(filepath.Join(h.Configurations()[2].DataDir(), current.Generation, "snapshot"))
	if e != nil || !bytes.Equal(source, installed) {
		t.Fatal("installed canonical image/hash/session table diverged", e)
	}

	offlineStopped(t, h)
	// Fresh readonly recovery comparison uses complete canonical state and sessions.
	verify, e := h.OpenForTesting(ctx, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = verify.CloseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
}

func TestOfflineGate2HardStateSpeculativeSuffixAndQuota(t *testing.T) {
	for _, delta := range []int64{-1, 0, 1} {
		t.Run(fmt.Sprint(delta), func(t *testing.T) {
			h, n := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			var states [3]wal.State
			for i, node := range n {
				states[i] = node.Recovered()
				if states[i].CommitIndex != 10 || states[i].LastIndex() != 11 || states[i].HardState.Term != 4 || states[i].HardState.Vote != "n2" {
					t.Fatal("fixture did not preserve C<N", states[i])
				}
			}
			s, e := h.OpenForTesting(offlineContext(t), 0)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.LimitAtCurrentUsageForTesting(delta); e != nil {
				t.Fatal(e)
			}
			p, e := s.PreviewForTesting(offlineContext(t))
			if delta < 0 {
				if e == nil {
					t.Fatal("one byte over cap admitted")
				}
				if e = s.CloseForTesting(offlineContext(t)); e != nil {
					t.Fatal(e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{}); r.Err != nil {
				t.Fatal(r.Err)
			}
			for i, c := range h.Configurations() {
				image, e := os.ReadFile(filepath.Join(c.DataDir(), "gen-3/snapshot"))
				if e != nil {
					t.Fatal(e)
				}
				im, e := storageformat.DecodeSnapshot(image)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := os.ReadFile(filepath.Join(c.DataDir(), "gen-3/wal"))
				if e != nil {
					t.Fatal(e)
				}
				replay, e := wal.Replay(bytes.NewReader(raw), im.Index, im.Term)
				if e != nil || !reflect.DeepEqual(replay.State, states[i]) {
					t.Fatal("per-node hardstate/raw suffix changed", i, e)
				}
				logical, e := snapshot.PrepareCompaction(offlineContext(t), c, image, replay.State, 10)
				if e != nil {
					t.Fatal(e)
				}
				if len(logical.KV) != 1 || string(logical.KV[0].Value) != "D" {
					t.Fatal("speculative PUT applied")
				}
				for _, session := range logical.Sessions {
					if session.ClientID == "00000000000000000000000000000004" {
						t.Fatal("speculative session applied")
					}
				}
			}
			if e = s.CloseForTesting(offlineContext(t)); e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestOfflineGate2MissingArchiveAndUncoveredSuffix(t *testing.T) {
	for _, variant := range []string{"missing-B", "corrupt-B", "committed-G", "speculative-G"} {
		t.Run(variant, func(t *testing.T) {
			h, _ := offlineHarness(t, [3]int{3, 3, 3})
			offlineStopped(t, h)
			root := h.Configurations()[0].DataDir()
			switch variant {
			case "missing-B":
				if e := os.Rename(filepath.Join(root, "gen-2/wal"), filepath.Join(root, "gen-2/preserved-wal")); e != nil {
					t.Fatal(e)
				}
			case "corrupt-B":
				if e := os.WriteFile(filepath.Join(root, "gen-2/wal"), []byte("corrupt"), 0600); e != nil {
					t.Fatal(e)
				}
			default:
				w, e := wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: h.Configurations()[0].ClusterID(), NodeID: "n1", ConfigHash: h.Configurations()[0].Hash()})
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Close(); e != nil {
					t.Fatal(e)
				}
				// Modify the old generation only, using the existing WAL format codec.
				raw, e := os.ReadFile(filepath.Join(root, "gen-1/wal"))
				if e != nil {
					t.Fatal(e)
				}
				r, e := wal.Replay(bytes.NewReader(raw), 0, 0)
				if e != nil {
					t.Fatal(e)
				}
				var tx map[string]any
				if variant == "committed-G" {
					tx = map[string]any{"commit_index": "11"}
				} else {
					var entry map[string]any
					if e = json.Unmarshal(r.State.Entries[10].Raw, &entry); e != nil {
						t.Fatal(e)
					}
					command := entry["command"].(map[string]any)
					command["value_b64"] = "ZGlmZmVyZW50"
					tx = map[string]any{"replace_suffix": map[string]any{"from_index": "11", "entries": []any{entry}}}
				}
				b, _ := json.Marshal(tx)
				record, e := storageformat.EncodeFrame(r.State.Sequence+1, b)
				if e != nil {
					t.Fatal(e)
				}
				f, e := os.OpenFile(filepath.Join(root, "gen-1/wal"), os.O_WRONLY|os.O_APPEND, 0)
				if e != nil {
					t.Fatal(e)
				}
				_, e = f.Write(record)
				e = errors.Join(e, f.Close())
				if e != nil {
					t.Fatal(e)
				}
			}
			before := offlineTree(t, h.Configurations())
			s, e := h.OpenForTesting(offlineContext(t), 0)
			if e == nil {
				if _, e = s.PreviewForTesting(offlineContext(t)); e == nil {
					t.Fatal("uncovered generation admitted")
				}
				_ = s.CloseForTesting(offlineContext(t))
			}
			if !reflect.DeepEqual(before, offlineTree(t, h.Configurations())) {
				t.Fatal("refusal changed evidence")
			}
		})
	}
}

func TestOfflineGate2NoDoubleVoteAfterMaintenance(t *testing.T) {
	h, _ := offlineHarness(t, [3]int{3, 3, 3})
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	if r := s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{}); r.Err != nil {
		t.Fatal(r.Err)
	}
	if e := s.CloseForTesting(offlineContext(t)); e != nil {
		t.Fatal(e)
	}
	restarted, e := h.StartForTesting(offlineContext(t), func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		return node.StartAPIWithInstallSnapshot(c)
	})
	if e != nil {
		t.Fatal(e)
	}
	cfg := h.Configurations()
	for _, source := range []int{2, 1} {
		c := cfg[source]
		raw, _ := json.Marshal(map[string]any{"protocol_version": 1, "cluster_id": c.ClusterID(), "config_hash": c.Hash(), "from": c.NodeID(), "to": "n1", "rpc_id": fmt.Sprint("k-vote-", source), "term": "4", "candidate_id": c.NodeID(), "last_log_index": "11", "last_log_term": "2"})
		msg, e := peerprotocol.DecodeRequest(c, peerprotocol.Vote, raw, "n1")
		if e != nil {
			t.Fatal(e)
		}
		reply, e := restarted[source].(*node.Node).Peer().Send(offlineContext(t), msg)
		if e != nil {
			t.Fatal(e)
		}
		var result struct {
			Granted bool `json:"vote_granted"`
		}
		if e = json.Unmarshal(reply.Bytes(), &result); e != nil {
			t.Fatal(e)
		}
		if result.Granted != (source == 1) {
			t.Fatal("durable vote not preserved", source, result)
		}
	}
	offlineStopped(t, h)
}
