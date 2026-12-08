//go:build darwin

package node

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/transport"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type m16Network struct {
	mu       sync.Mutex
	isolated string
}

func (g *m16Network) set(id string) { g.mu.Lock(); g.isolated = id; g.mu.Unlock() }
func (g *m16Network) blocked(m peerprotocol.Message) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	e := m.Envelope()
	return g.isolated != "" && (e.From == g.isolated || e.To == g.isolated)
}

type m16Sender struct {
	under raft.Sender
	gate  *m16Network
}

func (s m16Sender) Send(ctx context.Context, m peerprotocol.Message) (peerprotocol.Message, error) {
	if s.gate.blocked(m) {
		return peerprotocol.Message{}, context.DeadlineExceeded
	}
	r, e := s.under.Send(ctx, m)
	if s.gate.blocked(m) {
		return peerprotocol.Message{}, context.DeadlineExceeded
	}
	return r, e
}

// D-06 uses the existing Sender seam, actual loopback transport, synchronous WAL,
// production Service and API. Three services share ONE test process; no network
// fault flag or policy is added to the managed executable.
func TestM16PartitionPresentation(t *testing.T) {
	cs, listeners := sessionConfigs(t)
	gate := &m16Network{}

	var nodes [3]*Node
	var machines [3]*statemachine.Machine
	defer func() {
		gate.set("")
		for _, n := range nodes {
			if n != nil {
				_ = n.Shutdown(ctx(t))
			}
		}
	}()
	for i, c := range cs {
		store, err := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		machine := statemachine.New()
		machines[i] = machine
		service, err := raft.NewService(c, store, raft.Options{Commit: true, Reads: true, Sessions: true, BatchSize: 16, MachineFactory: func() applier.Machine { return machine }})
		if err != nil {
			t.Fatal(err)
		}
		peer, err := transport.New(c, service.Handle)
		if err != nil {
			t.Fatal(err)
		}
		api, err := clientapi.New(c, service)
		if err != nil {
			t.Fatal(err)
		}
		if err = service.Start(m16Sender{peer, gate}); err != nil {
			t.Fatal(err)
		}
		n := &Node{client: api, clientServed: make(chan error, 1), peer: peer, store: store, election: service, done: make(chan struct{}), served: make(chan error, 1)}
		nodes[i] = n
		go func() { n.served <- peer.Serve(listeners[c.Local().Peer]) }()
		go func() { n.clientServed <- api.Serve(listeners[c.Local().Client]) }()
	}
	client, err := clientapi.NewClient(cs[0])
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	history := []map[string]any{}
	phase := []map[string]any{}
	observe := func(name string) {
		rows := []raft.Status{}
		for _, n := range nodes {
			s, _ := n.ElectionStatus()
			rows = append(rows, s)
		}
		phase = append(phase, map[string]any{"phase": name, "status": rows})
	}
	write := func(i, seq int, value string) {
		raw, _ := json.Marshal(map[string]any{"key": "x", "value_b64": value, "client_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "sequence": seq})
		r, code, e := client.Write(ctx(t), cs[i].NodeID(), "put", raw)
		if e != nil || code != 200 || r.Outcome != raft.Completed {
			t.Fatal(r, e)
		}
		history = append(history, map[string]any{"operation": "put", "client_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "sequence": seq, "response": r})
	}
	old := installLeader(t, nodes, -1)
	write(old, 1, "eA==")
	observe("before-partition")
	gate.set(cs[old].NodeID())
	raw := []byte(`{"key":"x","timeout_ms":50}`)
	begin := time.Now()
	r, code, err := client.Get(ctx(t), cs[old].NodeID(), raw)
	if err != nil || code != 504 || r.Outcome != raft.Unknown || r.ValueB64 != nil {
		t.Fatal("isolated leader falsely completed", r, code, err)
	}
	history = append(history, map[string]any{"operation": "isolated-get", "response": r, "elapsed_seconds": time.Since(begin).Seconds()})
	next := installLeader(t, nodes, old)
	write(next, 2, "eQ==")
	r, code, err = client.Get(ctx(t), cs[next].NodeID(), []byte(`{"key":"x"}`))
	if err != nil || code != 200 || r.ValueB64 == nil || *r.ValueB64 != "eQ==" {
		t.Fatal("majority did not progress", r, err)
	}
	history = append(history, map[string]any{"operation": "majority-get", "response": r})
	observe("partition-majority")
	gate.set("")
	installWait(t, func() bool {
		s, _ := nodes[next].ElectionStatus()
		for _, n := range nodes {
			x, _ := n.ElectionStatus()
			if x.LastApplied != s.CommitIndex {
				return false
			}
		}
		return true
	})
	observe("healed")
	for _, n := range nodes {
		if err = n.Shutdown(ctx(t)); err != nil {
			t.Fatal(err)
		}
	}
	expected := statemachine.StateImage{Records: []statemachine.Record{{Key: "x", Value: []byte("y")}}, LogicalBytes: 2}
	for i, m := range machines {
		if !reflect.DeepEqual(expected, m.CopyState()) {
			t.Fatal("healed oracle differs", i, m.CopyState())
		}
	}
	image, _ := json.Marshal(expected)
	digest := sha256.Sum256(image)
	cfgRows := []map[string]any{}
	hashes := []string{}
	for i, c := range cs {
		var shared map[string]any
		_ = json.Unmarshal(c.SharedBytes(), &shared)
		shared["node_id"] = c.NodeID()
		shared["data_dir"] = c.DataDir()
		shared["client_addr"] = c.Local().Client
		shared["peer_addr"] = c.Local().Peer
		h, min, max := c.Timing()
		shared["config_version"] = 2
		shared["heartbeat_ms"] = h
		shared["election_min_ms"] = min
		shared["election_max_ms"] = max
		cfgRows = append(cfgRows, map[string]any{"configuration": shared, "config_hash": c.Hash()})
		state := nodes[i].Recovered()
		hash, err := checktrace.PrefixDigest(state.Entries[:state.CommitIndex], state.CommitIndex)
		if err != nil {
			t.Fatal(err)
		}
		hashes = append(hashes, hash)
	}
	if hashes[0] != hashes[1] || hashes[1] != hashes[2] {
		t.Fatal("healed committed logs differ", hashes)
	}
	row := map[string]any{"committed_prefix_sha256": hashes, "experiment": "D-06", "profile": "three real loopback Service/API/WAL instances in one test process; Sender decorator drops traffic/replies involving isolated node; no product fault endpoint", "seed": 7, "configurations": cfgRows, "isolated_node": cs[old].NodeID(), "successor": cs[next].NodeID(), "phases": phase, "history": history, "oracle_sha256": fmt.Sprintf("%x", digest), "oracle_equal_at_healed_checkpoint": true, "status": "PASS"}
	m16Write(t, "partition.json", row)
}

func m16Write(t *testing.T, name string, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("M16_EVIDENCE " + string(raw))
	if root := os.Getenv("QUORUMKV_M16_OUT"); root != "" {
		f, err := os.OpenFile(filepath.Join(root, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.Write(raw)
		closed := f.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
}
