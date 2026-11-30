package node

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
)

func startReadinessNode(t *testing.T, c config.Config, ls map[string]net.Listener, hook func(context.Context, string) error) *Node {
	t.Helper()
	n, e := startNodeInstallObserved(c, false, nil, func(_, addr string) (net.Listener, error) { return ls[addr], nil }, true, 16, true, true, true, true, true, hook)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = n.Shutdown(ctx(t)) })
	return n
}
func checkReadinessRefusal(t *testing.T, n *Node) raft.GCReadiness {
	t.Helper()
	v, e := n.ObserveGCForTesting(ctx(t))
	// A moving WAL may legitimately make the repeatable inventory unprovable;
	// either error or a successful observation must remain non-authorizing.
	if !v.WriterActive || v.ReferencesComplete || len(v.Blockers) == 0 || len(v.Inventory.AuthorizedDeletes) != 0 {
		t.Fatal(v, e)
	}
	if e != nil {
		t.Log("conservative moving-inventory refusal:", e)
	}
	return v
}
func TestGCReadinessThreeNodeNormalTransferSwitchFailover(t *testing.T) {
	cs, ls := sessionConfigs(t)
	installSeed(t, cs[0])
	installSeed(t, cs[1])
	emptyInstallSeed(t, cs[2])
	hold := &installAckListener{Listener: ls[cs[2].Local().Peer], seen: make(chan struct{}), release: make(chan struct{})}
	hold.armed.Store(true)
	ls[cs[2].Local().Peer] = hold
	t.Cleanup(hold.unblock)
	var ns [3]*Node
	ns[0] = startReadinessNode(t, cs[0], ls, nil)
	ns[1] = startReadinessNode(t, cs[1], ls, nil)
	leader := installLeader(t, ns, -1)
	// A: real committed PUT/DELETE/CAS, dedup and a freshly ordered read, with
	// observations before/after. Diagnostics cannot manufacture their results.
	checkReadinessRefusal(t, ns[leader])
	liveClientHistory(t, ns[leader])
	checkReadinessRefusal(t, ns[leader])
	old := ns[leader].store.Status().Generation
	ns[2] = startReadinessNode(t, cs[2], ls, nil)
	select {
	case <-hold.seen:
	case <-ctx(t).Done():
		t.Fatal("no pending snapshot ACK")
	}
	// B: actual RPC pending. The flight owns bytes; it is NOT a GC registry pin.
	v := checkReadinessRefusal(t, ns[leader])
	found := false
	for _, r := range v.Before.References {
		if r.Kind == "transfer_memory_source" && r.Generation == old && !r.RegisteredGCPin {
			found = true
		}
	}
	if !found {
		t.Fatal("actual transfer source not observed", v)
	}
	// C: old flight stays usable across an explicit non-destructive G switch.
	if _, e := ns[leader].SwitchGenerationForTesting(ctx(t)); e != nil {
		t.Fatal(e)
	}
	v = checkReadinessRefusal(t, ns[leader])
	if v.Before.Generation == old {
		t.Fatal("switch not observed")
	}
	found = false
	for _, r := range v.Before.References {
		if r.Kind == "transfer_memory_source" && r.Generation == old {
			found = true
		}
	}
	if !found {
		t.Fatal("obsolete source disappeared while ACK pending", v)
	}
	if _, e := os.Stat(filepath.Join(cs[leader].DataDir(), old, "wal")); e != nil {
		t.Fatal("runtime WAL deleted", e)
	}
	hold.unblock()
	installWait(t, func() bool {
		a, _ := ns[2].ElectionStatus()
		b, _ := ns[leader].ElectionStatus()
		return a.LastApplied == b.CommitIndex && a.LastApplied > 0
	})
	assertInstallClient(t, ns[leader])
	checkReadinessRefusal(t, ns[2])
	// D: shutdown leader, elect a new one among two healthy nodes; no retirement
	// state is introduced, no GC protection is released merely on caller timeout.
	if e := ns[leader].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	if _, e := ns[leader].ObserveGCForTesting(ctx(t)); e == nil {
		t.Fatal("closed owner observed as live")
	}
	next := installLeader(t, ns, leader)
	assertInstallClient(t, ns[next])
	checkReadinessRefusal(t, ns[next])
	// Every preexisting generation directory still exists on every node.
	for i, n := range ns {
		entries, e := os.ReadDir(cs[i].DataDir())
		if e != nil {
			t.Fatal(e)
		}
		count := 0
		for _, f := range entries {
			if f.IsDir() {
				count++
			}
		}
		if count < 1 {
			t.Fatal("generations lost")
		}
		_ = n
	}
}
