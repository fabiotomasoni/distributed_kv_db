package node

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// Only test-owned closed stores are compacted. PrepareCompaction proves the
// Phase D representation before B publishes it; no active-node compaction.
func installSeed(t *testing.T, c config.Config) {
	t.Helper()
	snapshotSeed(t, c)
	p, e := snapshot.OpenPersistence(c.DataDir(), c)
	if e != nil {
		t.Fatal(e)
	}
	d, e := p.Recover(ctx(t))
	if e != nil {
		t.Fatal(e)
	}
	image, e := os.ReadFile(filepath.Join(c.DataDir(), d.Generation, "snapshot"))
	if e != nil {
		t.Fatal(e)
	}
	candidate, e := snapshot.PrepareCompaction(ctx(t), c, image, d.Log, 2)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = p.Publish(ctx(t), candidate); e != nil {
		t.Fatal(e)
	}
	if e = p.Close(); e != nil {
		t.Fatal(e)
	}
}
func emptyInstallSeed(t *testing.T, c config.Config) {
	t.Helper()
	s, e := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func installWait(t *testing.T, check func() bool) {
	t.Helper()
	deadline, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !check() {
		select {
		case <-deadline.Done():
			t.Fatal("controlled InstallSnapshot deadline")
		case <-tick.C:
		}
	}
}
func installLeader(t *testing.T, ns [3]*Node, excluded int) int {
	t.Helper()
	leader := -1
	installWait(t, func() bool {
		for i, n := range ns {
			if n == nil || i == excluded {
				continue
			}
			s, _ := n.ElectionStatus()
			if s.Failure != nil {
				t.Fatal(s.Failure)
			}
			if s.Role == raft.Leader && s.LastApplied == s.CommitIndex {
				leader = i
				return true
			}
		}
		return false
	})
	return leader
}

type installAckListener struct {
	net.Listener
	armed   atomic.Bool
	seen    chan struct{}
	release chan struct{}
	once    sync.Once
}
type installAckConn struct {
	net.Conn
	owner *installAckListener
}

func (l *installAckListener) Accept() (net.Conn, error) {
	c, e := l.Listener.Accept()
	if e != nil {
		return nil, e
	}
	return &installAckConn{c, l}, nil
}
func (c *installAckConn) Write(b []byte) (int, error) {
	if bytes.Contains(b, []byte(`"installed_index"`)) && c.owner.armed.CompareAndSwap(true, false) {
		close(c.owner.seen)
		if c.owner.release != nil {
			<-c.owner.release
		}
		_ = c.Conn.Close()
		return 0, io.ErrClosedPipe
	}
	return c.Conn.Write(b)
}
func (l *installAckListener) unblock() {
	if l.release != nil {
		l.once.Do(func() { close(l.release) })
	}
}
func startInstallTest(t *testing.T, c config.Config, ls map[string]net.Listener) *Node {
	t.Helper()
	n, e := startNodeInstall(c, false, nil, func(_, addr string) (net.Listener, error) { return ls[addr], nil }, true, 16, true, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	return n
}
func assertInstallClient(t *testing.T, n *Node) {
	t.Helper()
	// Retry after installation must report the cached successful CAS at slot 1,
	// not compare its expected absence against today's present value.
	result, e := n.election.Write(ctx(t), "cas", json.RawMessage(`{"client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1,"key":"x","expected":{"exists":false},"new_value_b64":"QQ=="}`))
	if e != nil || result.Outcome != raft.Completed || !result.Applied.Result.Applied || result.ResultIndex != 1 {
		t.Fatal(result, e)
	}
	failed, e := n.election.Write(ctx(t), "cas", json.RawMessage(`{"client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"Qg=="},"new_value_b64":"Qw=="}`))
	if e != nil || failed.Outcome != raft.Completed || failed.Applied.Result.Applied || failed.ResultIndex != 4 {
		t.Fatal(failed, e)
	}
	read, e := n.election.Read(ctx(t), json.RawMessage(`{"key":"x"}`))
	if e != nil || read.Outcome != raft.Completed || !bytes.Equal(read.Applied.Result.Value, []byte("A")) || read.ResultIndex != read.Applied.Index {
		t.Fatal(read, e)
	}
}
func TestControlledInstallRPCAndLostFinalAck(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	loss := &installAckListener{Listener: ls[cs[2].Local().Peer], seen: make(chan struct{})}
	loss.armed.Store(true)
	ls[cs[2].Local().Peer] = loss
	var ns [3]*Node
	ns[0] = startInstallTest(t, cs[0], ls)
	ns[1] = startInstallTest(t, cs[1], ls)
	leader := installLeader(t, ns, -1)
	ns[2] = startInstallTest(t, cs[2], ls)
	select {
	case <-loss.seen:
	case <-ctx(t).Done():
		t.Fatal("no actual InstallSnapshot RPC")
	}
	installWait(t, func() bool {
		s, _ := ns[2].ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return ns[2].Recovered().BaseIndex == 2 && s.LastApplied == l.CommitIndex && s.LastApplied >= 7
	})
	installWait(t, func() bool {
		s, _ := ns[leader].ElectionStatus()
		for _, p := range s.Progress {
			if p.ID == "n3" {
				return p.MatchIndex >= s.CommitIndex
			}
		}
		return false
	})
	assertInstallClient(t, ns[leader])
	// Stop/reopen the installed follower; later normal AppendEntries continues
	// using adopted generation/sequence tokens and retained session state.
	if e := ns[2].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	restarted, e := StartAPIWithInstallSnapshot(cs[2])
	if e != nil {
		t.Fatal(e)
	}
	ns[2] = restarted
	t.Cleanup(func() { _ = restarted.Shutdown(ctx(t)) })
	installWait(t, func() bool {
		s, _ := restarted.ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return s.LastApplied == l.CommitIndex
	})
	assertInstallClient(t, ns[leader])
	if _, e = os.Stat(filepath.Join(cs[2].DataDir(), "gen-1", "wal")); e != nil {
		t.Fatal("old generation removed", e)
	}
}
func TestControlledInstallFailoverWhileFinalRPCIsPending(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	hold := &installAckListener{Listener: ls[cs[2].Local().Peer], seen: make(chan struct{}), release: make(chan struct{})}
	hold.armed.Store(true)
	ls[cs[2].Local().Peer] = hold
	t.Cleanup(hold.unblock)
	var ns [3]*Node
	ns[0] = startInstallTest(t, cs[0], ls)
	ns[1] = startInstallTest(t, cs[1], ls)
	old := installLeader(t, ns, -1)
	ns[2] = startInstallTest(t, cs[2], ls)
	select {
	case <-hold.seen:
	case <-ctx(t).Done():
		t.Fatal("no installed RPC held")
	}
	st, _ := ns[old].ElectionStatus()
	for _, p := range st.Progress {
		if p.ID == "n3" && p.MatchIndex >= 2 {
			t.Fatal("unacknowledged installation advanced match", p)
		}
	}
	if e := ns[old].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	next := installLeader(t, ns, old)
	hold.unblock()
	assertInstallClient(t, ns[next])
	installWait(t, func() bool {
		l, _ := ns[next].ElectionStatus()
		for i, n := range ns {
			if i == old {
				continue
			}
			s, _ := n.ElectionStatus()
			if s.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	if ns[2].Recovered().BaseIndex != 2 {
		t.Fatal("installed boundary regressed")
	}
}

func TestControlledInstallProcessCrashRestartAndClientRetry(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	// Release only the child's reserved sockets; at most the two parent nodes and
	// this one owned child run concurrently. Other listeners are still reserved.
	_ = ls[cs[2].Local().Peer].Close()
	_ = ls[cs[2].Local().Client].Close()
	var ns [3]*Node
	ns[0] = startInstallTest(t, cs[0], ls)
	ns[1] = startInstallTest(t, cs[1], ls)
	leader := installLeader(t, ns, -1)
	p := launchSnapshot(t, cs[2], true)
	installWait(t, func() bool { st := p.status(t); return st.LastApplied >= 7 && st.LastApplied == st.CommitIndex })
	p.kill(t)
	// Inspect CURRENT with no process owning this directory, then reopen with
	// Phase F and confirm ordinary replication and session retries continue.
	owner, e := snapshot.OpenPersistence(cs[2].DataDir(), cs[2])
	if e != nil {
		t.Fatal(e)
	}
	recovered, e := owner.Recover(ctx(t))
	if e != nil || recovered.Log.BaseIndex != 2 || recovered.Log.HardState.Term < 4 {
		t.Fatal(recovered, e)
	}
	if e = owner.Close(); e != nil {
		t.Fatal(e)
	}
	restarted := launchSnapshot(t, cs[2], true)
	installWait(t, func() bool {
		st := restarted.status(t)
		l, _ := ns[leader].ElectionStatus()
		return st.LastApplied == l.CommitIndex
	})
	assertInstallClient(t, ns[leader])
	restarted.stop(t)
	// Disabling the transfer capability preserves data: Phase C recovery alone
	// can still open an installed generation without rebootstrap or deletion.
	n, e := StartAPIWithSnapshotRecovery(cs[2])
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	st, _ := n.ElectionStatus()
	if st.LastApplied < 7 {
		t.Fatal(st)
	}
}
func TestPublishedTransferSourceRejectsMissingAndCorruptSelection(t *testing.T) {
	for _, mode := range []string{"missing", "corrupt", "manifest"} {
		t.Run(mode, func(t *testing.T) {
			cs, ls := sessionConfigs(t)
			for _, l := range ls {
				_ = l.Close()
			}
			c := cs[0]
			installSeed(t, c)
			store, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				t.Fatal(e)
			}
			defer store.Close()
			gen, image, e := store.PublishedSnapshot()
			if e != nil || len(image) == 0 {
				t.Fatal(gen, e)
			}
			path := filepath.Join(c.DataDir(), gen, "snapshot")
			switch mode {
			case "missing":
				e = os.Remove(path)
			case "corrupt":
				e = os.WriteFile(path, []byte("bad"), 0600)
			case "manifest":
				e = os.WriteFile(filepath.Join(c.DataDir(), "CURRENT"), []byte("bad"), 0600)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, _, e = store.PublishedSnapshot(); e == nil {
				t.Fatal("unusable published source accepted")
			}
		})
	}
}
