package node

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
)

func startLiveNode(t *testing.T, c config.Config, ls map[string]net.Listener, hook func(context.Context, string) error) *Node {
	t.Helper()
	n, e := startNodeInstall(c, false, nil, func(_, addr string) (net.Listener, error) { return ls[addr], nil }, true, 16, true, true, true, true, hook)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	return n
}
func liveClientHistory(t *testing.T, n *Node) {
	t.Helper()
	client := "ffffffffffffffffffffffffffffffff"
	ops := []struct{ kind, command string }{
		{"put", `{"key":"live","value_b64":"QQ==","client_id":"` + client + `","sequence":1}`},
		{"delete", `{"key":"live","client_id":"` + client + `","sequence":2}`},
		{"cas", `{"key":"live","expected":{"exists":false},"new_value_b64":"Qg==","client_id":"` + client + `","sequence":3}`},
	}
	var original uint64
	for _, op := range ops {
		result, e := n.election.Write(ctx(t), op.kind, json.RawMessage(op.command))
		if e != nil || result.Outcome != raft.Completed {
			t.Fatal(result, e)
		}
		original = result.ResultIndex
	}
	retry, e := n.election.Write(ctx(t), ops[2].kind, json.RawMessage(ops[2].command))
	if e != nil || retry.Outcome != raft.Completed || retry.ResultIndex != original || !retry.Applied.Result.Applied {
		t.Fatal(retry, e)
	}
	checkLiveValue(t, n)
}
func checkLiveValue(t *testing.T, n *Node) {
	t.Helper()
	read, e := n.election.Read(ctx(t), json.RawMessage(`{"key":"live"}`))
	if e != nil || read.Outcome != raft.Completed || !bytes.Equal(read.Applied.Result.Value, []byte("B")) {
		t.Fatal(read, e)
	}
}
func TestLiveSwitchThreeNodesWritesLaggingFollowerAndAllRestart(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	captured, release := make(chan struct{}), make(chan struct{})
	hook := func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(captured)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}
	var ns [3]*Node
	ns[0] = startLiveNode(t, cs[0], ls, hook)
	ns[1] = startLiveNode(t, cs[1], ls, hook)
	leader := installLeader(t, ns, -1)
	old := ns[leader].Recovered()
	oldGeneration := ns[leader].store.Status().Generation
	result := make(chan error, 1)
	go func() { _, e := ns[leader].SwitchGenerationForTesting(ctx(t)); result <- e }()
	select {
	case <-captured:
	case <-ctx(t).Done():
		t.Fatal("no capture")
	}
	liveClientHistory(t, ns[leader])
	applied, _ := ns[leader].ElectionStatus()
	close(release)
	select {
	case e := <-result:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx(t).Done():
		t.Fatal("switch blocked")
	}
	switched := ns[leader].Recovered()
	if switched.BaseIndex <= old.BaseIndex || switched.CommitIndex < applied.CommitIndex || switched.LastIndex() < applied.LastIndex {
		t.Fatal(switched, applied)
	}
	if _, e := os.Stat(filepath.Join(cs[leader].DataDir(), oldGeneration, "wal")); e != nil {
		t.Fatal("old WAL removed", e)
	}
	ns[2] = startLiveNode(t, cs[2], ls, nil)
	installWait(t, func() bool {
		st, _ := ns[2].ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return ns[2].Recovered().BaseIndex == switched.BaseIndex && st.LastApplied == l.CommitIndex
	})
	checkLiveValue(t, ns[leader])
	assertInstallClient(t, ns[leader])
	installWait(t, func() bool {
		l, _ := ns[leader].ElectionStatus()
		for _, n := range ns {
			st, _ := n.ElectionStatus()
			if st.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	for _, n := range ns {
		if e := n.Shutdown(ctx(t)); e != nil {
			t.Fatal(e)
		}
	}
	for i, c := range cs {
		n, e := StartAPIWithLiveSwitchForTesting(c)
		if e != nil {
			t.Fatal(e)
		}
		ns[i] = n
		t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	}
	leader = installLeader(t, ns, -1)
	checkLiveValue(t, ns[leader])
	assertInstallClient(t, ns[leader])
}
func TestLiveSwitchKeepsPinnedInstallSnapshotAcrossNewGeneration(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	hold := &installAckListener{Listener: ls[cs[2].Local().Peer], seen: make(chan struct{}), release: make(chan struct{})}
	hold.armed.Store(true)
	ls[cs[2].Local().Peer] = hold
	t.Cleanup(hold.unblock)
	var ns [3]*Node
	ns[0] = startLiveNode(t, cs[0], ls, nil)
	ns[1] = startLiveNode(t, cs[1], ls, nil)
	leader := installLeader(t, ns, -1)
	gen := ns[leader].store.Status().Generation
	image, e := os.ReadFile(filepath.Join(cs[leader].DataDir(), gen, "snapshot"))
	if e != nil {
		t.Fatal(e)
	}
	ns[2] = startLiveNode(t, cs[2], ls, nil)
	select {
	case <-hold.seen:
	case <-ctx(t).Done():
		t.Fatal("no pinned snapshot flight")
	}
	if _, e = ns[leader].SwitchGenerationForTesting(ctx(t)); e != nil {
		t.Fatal(e)
	}
	base := ns[leader].Recovered().BaseIndex
	if base <= 2 {
		t.Fatal("no new generation")
	}
	before, _ := ns[leader].ElectionStatus()
	for _, p := range before.Progress {
		if p.ID == "n3" && p.MatchIndex >= 2 {
			t.Fatal("unacknowledged image proved match")
		}
	}
	again, e := os.ReadFile(filepath.Join(cs[leader].DataDir(), gen, "snapshot"))
	if e != nil || !bytes.Equal(image, again) {
		t.Fatal("pinned generation changed", e)
	}
	hold.unblock() // old final response is lost; retry still uses old immutable ID
	installWait(t, func() bool {
		l, _ := ns[leader].ElectionStatus()
		f, _ := ns[2].ElectionStatus()
		return ns[2].Recovered().BaseIndex == base && f.LastApplied == l.CommitIndex
	})
	assertInstallClient(t, ns[leader])
}
func TestLiveSwitchLeadershipLossDuringPreparation(t *testing.T) {
	cs, ls := sessionConfigs(t)
	for _, c := range cs {
		installSeed(t, c)
	}
	captured := make(chan struct{})
	hook := func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(captured)
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}
	var ns [3]*Node
	for i, c := range cs {
		ns[i] = startLiveNode(t, c, ls, hook)
	}
	old := installLeader(t, ns, -1)
	gen := ns[old].store.Status().Generation
	done := make(chan error, 1)
	go func() { _, e := ns[old].SwitchGenerationForTesting(ctx(t)); done <- e }()
	select {
	case <-captured:
	case <-ctx(t).Done():
		t.Fatal("preparation missing")
	}
	if e := ns[old].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("canceled switch succeeded")
		}
	case <-ctx(t).Done():
		t.Fatal("canceled switch stuck")
	}
	next := installLeader(t, ns, old)
	assertInstallClient(t, ns[next])
	p, e := snapshot.OpenPersistence(cs[old].DataDir(), cs[old])
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	d, e := p.Recover(ctx(t))
	if e != nil || d.Generation != gen {
		t.Fatal("canceled preparation changed selection", d, e)
	}
}
func TestLiveSwitchChildCrashAfterPublicationInThreeNodeCluster(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	_ = ls[cs[2].Local().Peer].Close()
	_ = ls[cs[2].Local().Client].Close()
	var ns [3]*Node
	ns[0] = startLiveNode(t, cs[0], ls, nil)
	ns[1] = startLiveNode(t, cs[1], ls, nil)
	leader := installLeader(t, ns, -1)
	child := launchSnapshotMode(t, cs[2], "G", "generation.published")
	installWait(t, func() bool { st := child.status(t); return st.LastApplied >= 7 && st.LastApplied == st.CommitIndex })
	if _, e := io.WriteString(child.in, "switch\n"); e != nil {
		t.Fatal(e)
	}
	select {
	case <-child.done:
		if child.err == nil {
			t.Fatal("no process crash")
		}
	case <-ctx(t).Done():
		t.Fatal("child did not exit at publication")
	}
	p, e := snapshot.OpenPersistence(cs[2].DataDir(), cs[2])
	if e != nil {
		t.Fatal(e)
	}
	d, e := p.Recover(ctx(t))
	if e != nil || d.Log.BaseIndex < 7 || d.Log.HardState.Term < 4 {
		t.Fatal(d, e)
	}
	_ = p.Close()
	restarted := launchSnapshotMode(t, cs[2], "G", "")
	installWait(t, func() bool {
		st := restarted.status(t)
		l, _ := ns[leader].ElectionStatus()
		return st.LastApplied == l.CommitIndex
	})
	assertInstallClient(t, ns[leader])
	restarted.stop(t)
}
