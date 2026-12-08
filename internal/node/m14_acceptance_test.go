//go:build darwin

package node

import (
	"context"
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
)

func TestM14ManagedCatchupAndFailoverWithinTarget(t *testing.T) {
	home, authorization, cs := managedFixture(t)
	var nodes [3]*Node
	for i := range nodes {
		n, err := StartManaged(home, cs[i].NodeID(), authorization)
		if err != nil {
			t.Fatal(err)
		}
		nodes[i] = n
	}
	defer func() {
		for _, n := range nodes {
			if n != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_ = n.Shutdown(ctx)
				cancel()
			}
		}
	}()
	leader := installLeader(t, nodes, -1)
	client, err := clientapi.NewClient(cs[leader])
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	response, _, err := client.Write(ctx(t), cs[leader].NodeID(), "put", []byte(`{"key":"m14","value_b64":"QQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`))
	if err != nil || response.Outcome != raft.Completed {
		t.Fatal(response, err)
	}
	follower := (leader + 1) % 3
	if err := nodes[follower].Shutdown(ctx(t)); err != nil {
		t.Fatal(err)
	}
	nodes[follower] = nil
	response, _, err = client.Write(ctx(t), cs[leader].NodeID(), "put", []byte(`{"key":"m14","value_b64":"Qg==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":2}`))
	if err != nil || response.Outcome != raft.Completed {
		t.Fatal(response, err)
	}
	status, _ := nodes[leader].ElectionStatus()
	target := status.CommitIndex
	start := time.Now()
	nodes[follower], err = StartManaged(home, cs[follower].NodeID(), authorization)
	if err != nil {
		t.Fatal(err)
	}
	deadline := start.Add(3 * time.Second)
	for {
		s, _ := nodes[follower].ElectionStatus()
		if s.LastApplied >= target {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("catch-up exceeded local3s", s)
		}
		time.Sleep(5 * time.Millisecond)
	}
	catchup := time.Since(start)
	start = time.Now()
	if err := nodes[leader].Shutdown(ctx(t)); err != nil {
		t.Fatal(err)
	}
	nodes[leader] = nil
	deadline = start.Add(3 * time.Second)
	next := -1
	for next < 0 {
		for i, n := range nodes {
			if n != nil {
				s, _ := n.ElectionStatus()
				if s.Role == raft.Leader && s.CommitIndex == s.LastIndex {
					next = i
					break
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("election/resumption exceeded local3s")
		}
		if next < 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
	remaining, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	readClient, err := clientapi.NewClient(cs[next])
	if err != nil {
		t.Fatal(err)
	}
	defer readClient.Close()
	read, _, err := readClient.Get(remaining, cs[next].NodeID(), []byte(`{"key":"m14"}`))
	if err != nil || read.Outcome != raft.Completed || read.ValueB64 == nil || *read.ValueB64 != "Qg==" {
		t.Fatal(read, err)
	}
	resumed := time.Since(start)
	if resumed > 3*time.Second {
		t.Fatal(resumed)
	}
	t.Logf("T024_ACCEPTANCE catchup=%s election_and_GET=%s target=3s conditional=healthy_storage_CPU_unsaturated_quotas", catchup, resumed)
}
func TestM14OfflineIntegrationUnderDeniedExternalNetwork(t *testing.T) {
	if os.Getenv("QUORUMKV_OFFLINE_ACCEPTANCE") != "1" {
		t.Skip("explicit per-process external-network denial required")
	}
	conn, err := net.DialTimeout("tcp4", "192.0.2.1:9", 100*time.Millisecond)
	if conn != nil {
		_ = conn.Close()
	}
	if !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EACCES) {
		t.Fatalf("external traffic was not proven denied before connection: %v", err)
	}
	// The existing owned managed cycle covers PUT/GET/DELETE, successful/failed
	// CAS, dedup, InstallSnapshot, compaction, offline GC, fencing and restart.
	if !t.Run("managed-complete-cycle", TestManagedOperationalLifecycleAndGC) {
		t.FailNow()
	}
	t.Logf("T031_ACCEPTANCE external_connect_denied=%v loopback_managed_cycle=PASS no_external_services", err)
}
