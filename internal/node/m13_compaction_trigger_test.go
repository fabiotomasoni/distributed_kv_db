package node

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
)

type nodeCompactionClock struct {
	mu     sync.Mutex
	now    uint64
	timers []*nodeCompactionTimer
}
type nodeCompactionTimer struct {
	owner    *nodeCompactionClock
	deadline uint64
	ch       chan time.Time
	active   bool
}

func (c *nodeCompactionClock) Now() uint64 { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *nodeCompactionClock) NewTimer(ms uint64) raft.CompactionTimerForTesting {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &nodeCompactionTimer{c, c.now + ms, make(chan time.Time, 1), true}
	c.timers = append(c.timers, t)
	return t
}
func (t *nodeCompactionTimer) C() <-chan time.Time { return t.ch }
func (t *nodeCompactionTimer) Stop() bool {
	t.owner.mu.Lock()
	defer t.owner.mu.Unlock()
	old := t.active
	t.active = false
	return old
}
func (c *nodeCompactionClock) advance(now uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
	for _, timer := range c.timers {
		if timer.active && timer.deadline <= now {
			timer.active = false
			timer.ch <- time.Time{}
		}
	}
}
func startTriggerNode(t *testing.T, c config.Config, ls map[string]net.Listener, opt raft.CompactionTriggerTesting) *Node {
	t.Helper()
	n, e := startNodeTrigger(c, false, nil, func(_, addr string) (net.Listener, error) { return ls[addr], nil }, true, 16, true, true, true, true, false, &opt)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	return n
}
func nodeTriggerView(t *testing.T, n *Node, check func(raft.CompactionTriggerViewForTesting) bool) raft.CompactionTriggerViewForTesting {
	t.Helper()
	var v raft.CompactionTriggerViewForTesting
	installWait(t, func() bool {
		var e error
		v, e = n.ObserveCompactionTriggerForTesting(ctx(t))
		if e != nil {
			t.Fatal(e)
		}
		return check(v)
	})
	return v
}
func TestCompactionTriggerThreeNodesThresholdWritesCatchupAndRestart(t *testing.T) {
	// A/B/D plus explicit all-node restart: two prepared members form the real
	// quorum; the third starts empty by construction and must install the new base.
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	var ns [3]*Node
	var clocks [3]*nodeCompactionClock
	var entered [3]chan struct{}
	var release [3]chan struct{}
	var once [3]sync.Once
	for i := 0; i < 2; i++ {
		clocks[i] = &nodeCompactionClock{}
		entered[i] = make(chan struct{})
		release[i] = make(chan struct{})
		i := i
		t.Cleanup(func() { once[i].Do(func() { close(release[i]) }) })
		ns[i] = startTriggerNode(t, cs[i], ls, raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: clocks[i], SwitchHook: func(ctx context.Context, stage string) error {
			if stage == "capture.released" {
				close(entered[i])
				select {
				case <-release[i]:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		}})
	}
	leader := installLeader(t, ns, -1)
	old := ns[leader].Recovered()
	oldGeneration := ns[leader].store.Status().Generation
	nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.State == "W" })
	clocks[leader].advance(30000)
	select {
	case <-entered[leader]:
	case <-ctx(t).Done():
		t.Fatal("threshold did not capture")
	}
	v := nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.State == "R" })
	inc := v.Incarnation
	// Actual committed client operations run while snapshot encoding is held.
	liveClientHistory(t, ns[leader])
	assertInstallClient(t, ns[leader])
	applied, _ := ns[leader].ElectionStatus()
	once[leader].Do(func() { close(release[leader]) })
	v = nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
	compacted := ns[leader].Recovered()
	if compacted.BaseIndex <= old.BaseIndex || compacted.CommitIndex < applied.CommitIndex || compacted.LastIndex() < applied.LastIndex || compacted.HardState.Term < old.HardState.Term || v.Attempt != 1 {
		t.Fatal(v, compacted, old)
	}
	if _, e := os.Stat(filepath.Join(cs[leader].DataDir(), oldGeneration, "wal")); e != nil {
		t.Fatal("WAL deleted", e)
	}
	// The late third member uses the existing F path, not a deletion-induced lag.
	ns[2] = startInstallTest(t, cs[2], ls)
	installWait(t, func() bool {
		st, _ := ns[2].ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return ns[2].Recovered().BaseIndex == compacted.BaseIndex && st.LastApplied == l.CommitIndex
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
	// C/F recovery is reused through the new explicit constructor. No old timer
	// or attempt survives; all clocks start at a fresh BootReady.
	for i, c := range cs {
		n, e := StartAPIWithCompactionTriggerForTesting(c, raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: &nodeCompactionClock{}})
		if e != nil {
			t.Fatal(e)
		}
		ns[i] = n
		t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
		fresh := nodeTriggerView(t, n, func(v raft.CompactionTriggerViewForTesting) bool { return v.Incarnation != "" })
		if fresh.Incarnation == inc || fresh.Attempt != 0 || fresh.Completed != 0 {
			t.Fatal("old attempt reused", fresh)
		}
		if _, e = n.RearmCompactionTriggerForTesting(ctx(t), inc, 1); e == nil {
			t.Fatal("old incarnation rearm accepted")
		}
	}
	leader = installLeader(t, ns, -1)
	checkLiveValue(t, ns[leader])
	assertInstallClient(t, ns[leader])
}
func TestCompactionTriggerThreeNodesFailoverDuringPreparation(t *testing.T) {
	// C: old leader stops while G prepares, then F recovers its unchanged CURRENT.
	cs, ls := sessionConfigs(t)
	for _, c := range cs {
		installSeed(t, c)
	}
	var ns [3]*Node
	var clocks [3]*nodeCompactionClock
	var captured [3]chan struct{}
	for i, c := range cs {
		clocks[i] = &nodeCompactionClock{}
		captured[i] = make(chan struct{})
		i := i
		ns[i] = startTriggerNode(t, c, ls, raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: clocks[i], SwitchHook: func(ctx context.Context, stage string) error {
			if stage == "capture.released" {
				close(captured[i])
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		}})
	}
	old := installLeader(t, ns, -1)
	before, e := os.ReadFile(filepath.Join(cs[old].DataDir(), "CURRENT"))
	if e != nil {
		t.Fatal(e)
	}
	nodeTriggerView(t, ns[old], func(v raft.CompactionTriggerViewForTesting) bool { return v.State == "W" })
	clocks[old].advance(30000)
	select {
	case <-captured[old]:
	case <-ctx(t).Done():
		t.Fatal("no threshold capture")
	}
	oldStatus, _ := ns[old].ElectionStatus()
	if e = ns[old].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	next := installLeader(t, ns, old)
	status, _ := ns[next].ElectionStatus()
	if status.Term <= oldStatus.Term {
		t.Fatal("no new term")
	}
	assertInstallClient(t, ns[next])
	after, e := os.ReadFile(filepath.Join(cs[old].DataDir(), "CURRENT"))
	if e != nil || string(before) != string(after) {
		t.Fatal("cancelled preparation published", e)
	}
	recovered, e := StartAPIWithCompactionTriggerForTesting(cs[old], raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: &nodeCompactionClock{}})
	if e != nil {
		t.Fatal(e)
	}
	ns[old] = recovered
	t.Cleanup(func() { _ = recovered.Shutdown(ctx(t)) })
	installWait(t, func() bool {
		f, _ := recovered.ElectionStatus()
		l, _ := ns[next].ElectionStatus()
		return f.LastApplied == l.CommitIndex
	})
	v := nodeTriggerView(t, recovered, func(v raft.CompactionTriggerViewForTesting) bool { return v.Incarnation != "" })
	if v.Attempt != 0 {
		t.Fatal("restart storm", v)
	}
	// Committed retry semantics after real failover remain those of M11.
	client := ns[next].election
	out, e := client.Read(ctx(t), json.RawMessage(`{"key":"x"}`))
	if e != nil || out.Outcome != raft.Completed {
		t.Fatal(out, e)
	}
}
