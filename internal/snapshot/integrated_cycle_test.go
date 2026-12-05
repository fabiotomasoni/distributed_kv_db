//go:build darwin

package snapshot_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/node"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// Only a clock fixture: all admission, capture, persistence and recovery remain
// the existing L.3/G/F/C implementations. No periodic trigger is added.
type integratedClock struct {
	mu     sync.Mutex
	now    uint64
	timers []*integratedTimer
}
type integratedTimer struct {
	owner    *integratedClock
	deadline uint64
	ch       chan time.Time
	active   bool
}

func (c *integratedClock) Now() uint64 { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *integratedClock) NewTimer(ms uint64) raft.CompactionTimerForTesting {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &integratedTimer{c, c.now + ms, make(chan time.Time, 1), true}
	c.timers = append(c.timers, t)
	return t
}
func (t *integratedTimer) C() <-chan time.Time { return t.ch }
func (t *integratedTimer) Stop() bool {
	t.owner.mu.Lock()
	defer t.owner.mu.Unlock()
	old := t.active
	t.active = false
	return old
}
func (c *integratedClock) advance(now uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
	for _, t := range c.timers {
		if t.active && t.deadline <= now {
			t.active = false
			t.ch <- time.Time{}
		}
	}
}

type integratedSpace struct {
	Total                int64
	WAL, Snapshot        map[string]int64
	Generations, Staging int
	Current              string
}

func integratedUsage(root string) (integratedSpace, error) {
	out := integratedSpace{WAL: map[string]int64{}, Snapshot: map[string]int64{}}
	e := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if !strings.Contains(rel, string(os.PathSeparator)) && strings.HasPrefix(rel, "gen-") {
				out.Generations++
				if strings.HasSuffix(rel, ".tmp") {
					out.Staging++
				}
			}
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		out.Total += info.Size()
		switch d.Name() {
		case "wal":
			out.WAL[rel] = info.Size()
		case "snapshot":
			out.Snapshot[rel] = info.Size()
		case "CURRENT":
			b, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			var m struct{ Generation string }
			if e = json.Unmarshal(b, &m); e != nil {
				return e
			}
			out.Current = m.Generation
		}
		return nil
	})
	return out, e
}

type integratedEvent struct {
	Sequence                          int
	Phase, Node                       string
	Term, Commit, Applied, Last, Base uint64 `json:",omitempty"`
	Vote                              string `json:",omitempty"`
	Scheduled                         uint64 `json:",omitempty"`
	Slot                              uint64
	Command                           json.RawMessage
	Response                          *clientapi.Response
	Storage                           *integratedSpace
}
type integratedTrace struct {
	mu     sync.Mutex
	Events []integratedEvent
}

func (tr *integratedTrace) add(e integratedEvent) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	e.Sequence = len(tr.Events) + 1
	tr.Events = append(tr.Events, e)
}
func integratedWait(t *testing.T, ctx context.Context, predicate func() bool) {
	t.Helper()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !predicate() {
		select {
		case <-ctx.Done():
			t.Fatal("integrated deadline", ctx.Err())
		case <-tick.C:
		}
	}
}
func integratedLeader(t *testing.T, ctx context.Context, nodes []*node.Node) int {
	t.Helper()
	found := -1
	integratedWait(t, ctx, func() bool {
		for i, n := range nodes {
			if n == nil {
				continue
			}
			s, ok := n.ElectionStatus()
			if ok && s.Failure != nil {
				t.Fatal(s.Failure)
			}
			if ok && s.Role == raft.Leader && s.LastApplied == s.CommitIndex {
				found = i
				return true
			}
		}
		return false
	})
	return found
}
func integratedCall(t *testing.T, ctx context.Context, tr *integratedTrace, c config.Config, n *node.Node, kind, raw string) clientapi.Response {
	t.Helper()
	before, _ := n.ElectionStatus()
	client, e := clientapi.NewClient(c)
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	var r clientapi.Response
	if kind == "GET" {
		r, _, e = client.Get(ctx, c.NodeID(), []byte(raw))
	} else {
		r, _, e = client.Write(ctx, c.NodeID(), kind, []byte(raw))
	}
	if e != nil || r.Outcome != "completed" {
		t.Fatalf("confirmed operation %s: %+v %v", kind, r, e)
	}
	after, _ := n.ElectionStatus()
	resultIndex, e := strconv.ParseUint(r.Index, 10, 64)
	if e != nil || resultIndex > after.CommitIndex || after.LastApplied < resultIndex || after.LastApplied > after.ScheduledApplyIndex || after.ScheduledApplyIndex > after.CommitIndex || after.CommitIndex <= before.CommitIndex {
		t.Fatal("unproven ordered completion", r, before, after)
	}
	// A retry response contains the original result index, not its new slot.
	// Verify a matching actual committed log entry in the new completion range.
	var command struct {
		ClientID string `json:"client_id"`
		Sequence uint64 `json:"sequence"`
		Key      string `json:"key"`
	}
	_ = json.Unmarshal([]byte(raw), &command)
	var matched uint64
	for _, entry := range n.Recovered().Entries {
		if entry.Index <= before.CommitIndex || entry.Index > after.CommitIndex {
			continue
		}
		var row struct {
			Kind    string
			Command struct {
				ClientID string `json:"client_id"`
				Sequence uint64 `json:"sequence"`
				Key      string `json:"key"`
			}
		}
		if json.Unmarshal(entry.Raw, &row) != nil {
			t.Fatal("invalid actual log")
		}
		wantKind := kind
		if kind == "GET" {
			wantKind = "read"
		}
		if row.Kind == wantKind && row.Command.ClientID == command.ClientID && row.Command.Sequence == command.Sequence && row.Command.Key == command.Key {
			matched = entry.Index
		}
	}
	if matched == 0 {
		t.Fatal("no committed entry for HTTP completion", kind, r)
	}
	tr.add(integratedEvent{Phase: "client." + kind, Node: c.NodeID(), Term: after.Term, Vote: after.Vote, Scheduled: after.ScheduledApplyIndex, Commit: after.CommitIndex, Applied: after.LastApplied, Last: after.LastIndex, Base: n.Recovered().BaseIndex, Slot: matched, Command: json.RawMessage(raw), Response: &r})
	return r
}
func integratedAssertClients(t *testing.T, ctx context.Context, tr *integratedTrace, c config.Config, n *node.Node) {
	t.Helper()
	value := integratedCall(t, ctx, tr, c, n, "GET", `{"key":"x"}`)
	if value.ValueB64 == nil || *value.ValueB64 != "UQ==" {
		t.Fatal("confirmed x lost", value)
	}
	absent := integratedCall(t, ctx, tr, c, n, "GET", `{"key":"y"}`)
	if absent.Exists == nil || *absent.Exists {
		t.Fatal("DELETE lost", absent)
	}
	success := integratedCall(t, ctx, tr, c, n, "cas", `{"client_id":"00000000000000000000000000000002","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qg=="}`)
	failed := integratedCall(t, ctx, tr, c, n, "cas", `{"client_id":"00000000000000000000000000000005","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw=="}`)
	if success.Index != "2" || success.Applied == nil || !*success.Applied || failed.Index != "3" || failed.Applied == nil || *failed.Applied {
		t.Fatal("original CAS result lost", success, failed)
	}
}
func integratedDisk(t *testing.T, ctx context.Context, c config.Config) (wal.State, storageformat.Snapshot) {
	t.Helper()
	cur, e := os.ReadFile(filepath.Join(c.DataDir(), "CURRENT"))
	if e != nil || storageformat.ValidateManifest("CURRENT", cur) != nil {
		t.Fatal("CURRENT invalid", e)
	}
	var m struct {
		Generation string
		SHA        string `json:"snapshot_sha256"`
	}
	var fields map[string]any
	if json.Unmarshal(cur, &m) != nil || json.Unmarshal(cur, &fields) != nil {
		t.Fatal("CURRENT parse")
	}
	image, e := os.ReadFile(filepath.Join(c.DataDir(), m.Generation, "snapshot"))
	if e != nil {
		t.Fatal(e)
	}
	im, e := storageformat.DecodeSnapshot(image)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(image)
	if fmt.Sprintf("%x", sum) != m.SHA || fields["base_index"] != fmt.Sprint(im.Index) || fields["base_term"] != fmt.Sprint(im.Term) {
		t.Fatal("CURRENT binding")
	}
	raw, e := os.ReadFile(filepath.Join(c.DataDir(), m.Generation, "wal"))
	if e != nil {
		t.Fatal(e)
	}
	r, e := wal.Replay(bytes.NewReader(raw), im.Index, im.Term)
	if e != nil || r.TailBytes != 0 {
		t.Fatal("real selected WAL", e)
	}
	logical, e := snapshot.PrepareCompaction(ctx, c, image, r.State, r.State.CommitIndex)
	if e != nil {
		t.Fatal(e)
	}
	seenX := false
	for _, kv := range logical.KV {
		if kv.Key == "x" {
			seenX = string(kv.Value) == "Q"
		}
		if kv.Key == "y" {
			t.Fatal("deleted key resurrected")
		}
		if string(kv.Value) == "speculative" {
			t.Fatal("speculative apply")
		}
	}
	if !seenX {
		t.Fatal("recovered KV differs")
	}
	success, failed := false, false
	for _, s := range logical.Sessions {
		if s.ClientID == "00000000000000000000000000000002" {
			success = s.Result.Index == 2 && s.Result.Applied
		}
		if s.ClientID == "00000000000000000000000000000005" {
			failed = s.Result.Index == 3 && !s.Result.Applied
		}
		if s.Result.Index > r.State.CommitIndex {
			t.Fatal("session beyond recovered commit applied")
		}
		if s.ClientID == "00000000000000000000000000000004" && (r.State.CommitIndex < 11 || s.Result.Index != 11) {
			t.Fatal("uncommitted initial suffix applied")
		}
	}
	if !success || !failed || logical.Index != r.State.CommitIndex {
		t.Fatal("recovered sessions/cursors differ")
	}
	return r.State, logical
}

func integratedClose(s *snapshot.OfflineSessionForTesting) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.CloseForTesting(ctx)
}
func integratedSameLogical(t *testing.T, a, b storageformat.Snapshot) {
	t.Helper()
	if a.LogicalBytes != b.LogicalBytes || !reflect.DeepEqual(a.KV, b.KV) || !reflect.DeepEqual(a.Sessions, b.Sessions) {
		t.Fatal("complete KV/session state changed across maintenance")
	}
}

func TestM13IntegratedControlledCycle(t *testing.T) {
	finishResources := closureResources(t)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	const seed = 73
	tr := &integratedTrace{}
	var reserved []net.Listener
	h, e := snapshot.NewOfflineHarnessWithLaggingFollowerForTesting(ctx, func(paths [3]string) ([3]config.Config, error) {
		var out [3]config.Config
		b, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
		if e != nil {
			return out, e
		}
		var f struct{ Configuration map[string]any }
		if e = json.Unmarshal(b, &f); e != nil {
			return out, e
		}
		members := []config.Member{}
		for i := 0; i < 3; i++ {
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
			members = append(members, config.Member{ID: fmt.Sprint("n", i+1), Peer: peer.Addr().String(), Client: client.Addr().String()})
		}
		for i := range out {
			f.Configuration["members"] = members
			f.Configuration["node_id"] = members[i].ID
			f.Configuration["peer_addr"] = members[i].Peer
			f.Configuration["client_addr"] = members[i].Client
			f.Configuration["data_dir"] = paths[i]
			b, e = json.Marshal(f.Configuration)
			if e != nil {
				return out, e
			}
			out[i], e = config.Parse(b)
			if e != nil {
				return out, e
			}
		}
		return out, nil
	}, [3]int{2, 2, 1})
	for _, l := range reserved {
		_ = l.Close()
	}
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if e := h.FinishForTesting(cleanup); e != nil {
			t.Error("owned cleanup", e)
		}
	})
	cs := h.Configurations()
	nodes := []*node.Node{}
	var clocks [2]*integratedClock
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	oldLeader := -1
	var compacted wal.State
	started, e := h.StartForTesting(ctx, func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		i := len(nodes)
		if i == 2 {
			oldLeader = integratedLeader(t, ctx, nodes)
			leader := nodes[oldLeader]
			clock := clocks[oldLeader]
			v, e := leader.ObserveCompactionTriggerForTesting(ctx)
			if e != nil {
				t.Fatal(e)
			}
			clock.advance(29999)
			v, e = leader.EvaluateCompactionTriggerForTesting(ctx, v.Incarnation)
			if e != nil || v.Attempt != 0 {
				t.Fatal("cooldown bypass", v, e)
			}
			v, e = leader.ObserveCompactionTriggerForTesting(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if v.Attempt != 0 {
				t.Fatal("early trigger", v)
			}
			clock.advance(30000)
			select {
			case <-entered:
			case <-ctx.Done():
				t.Fatal("capture not reached")
			}
			v, e = leader.ObserveCompactionTriggerForTesting(ctx)
			if e != nil || v.Attempt != 1 || v.State != "R" {
				t.Fatal("single admission", v, e)
			}
			integratedCall(t, ctx, tr, cs[oldLeader], leader, "put", `{"client_id":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","sequence":1,"key":"x","value_b64":"QQ=="}`)
			cached := integratedCall(t, ctx, tr, cs[oldLeader], leader, "cas", `{"client_id":"00000000000000000000000000000005","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw=="}`)
			if cached.Applied == nil || *cached.Applied || cached.Index != "3" {
				t.Fatal("failed CAS reapplied", cached)
			}
			integratedCall(t, ctx, tr, cs[oldLeader], leader, "put", `{"client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1,"key":"y","value_b64":"QQ=="}`)
			deleted := integratedCall(t, ctx, tr, cs[oldLeader], leader, "delete", `{"client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":2,"key":"y"}`)
			if deleted.Deleted == nil || !*deleted.Deleted {
				t.Fatal("DELETE not applied")
			}
			applied := integratedCall(t, ctx, tr, cs[oldLeader], leader, "cas", `{"client_id":"dddddddddddddddddddddddddddddddd","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"UQ=="}`)
			if applied.Applied == nil || !*applied.Applied {
				t.Fatal("CAS not applied")
			}
			no := integratedCall(t, ctx, tr, cs[oldLeader], leader, "cas", `{"client_id":"ffffffffffffffffffffffffffffffff","sequence":1,"key":"x","expected":{"exists":true,"value_b64":"Wg=="},"new_value_b64":"Ug=="}`)
			if no.Applied == nil || *no.Applied {
				t.Fatal("CAS failure lost")
			}
			once.Do(func() { close(release) })
			integratedWait(t, ctx, func() bool {
				v, e = leader.ObserveCompactionTriggerForTesting(ctx)
				if e != nil {
					t.Fatal(e)
				}
				return v.Completed == 1
			})
			if v.Attempt != 1 || v.Failed != 0 || v.State == "R" {
				t.Fatal("terminal not final", v)
			}
			for j := 0; j < 2; j++ {
				again, e := leader.EvaluateCompactionTriggerForTesting(ctx, v.Incarnation)
				if e != nil || again.Attempt != 1 {
					t.Fatal("duplicate admission", again, e)
				}
			}
			compacted = leader.Recovered()
			terminal, _ := leader.ElectionStatus()
			tr.add(integratedEvent{Phase: "trigger.terminal", Node: cs[oldLeader].NodeID(), Commit: terminal.CommitIndex, Applied: terminal.LastApplied, Scheduled: terminal.ScheduledApplyIndex, Last: compacted.LastIndex(), Base: compacted.BaseIndex, Term: terminal.Term, Vote: terminal.Vote})
			n, e := node.StartAPIWithInstallSnapshot(c)
			if e == nil {
				nodes = append(nodes, n)
			}
			return n, e
		}
		clocks[i] = &integratedClock{}
		n, e := node.StartAPIWithCompactionTriggerForTesting(c, raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: clocks[i], SwitchHook: func(ctx context.Context, stage string) error {
			space, e := integratedUsage(c.DataDir())
			if e != nil {
				return e
			}
			tr.add(integratedEvent{Phase: stage, Node: c.NodeID(), Storage: &space})
			if stage == "capture.released" {
				close(entered)
				select {
				case <-release:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		}})
		if e == nil {
			nodes = append(nodes, n)
		}
		return n, e
	})
	if e != nil {
		t.Fatal(e)
	}
	_ = started
	integratedWait(t, ctx, func() bool {
		s, _ := nodes[2].ElectionStatus()
		l, _ := nodes[oldLeader].ElectionStatus()
		return nodes[2].Recovered().BaseIndex == compacted.BaseIndex && s.LastApplied == l.CommitIndex
	})
	// Exact transferred bytes, not just a reported replication index.
	source, e := integratedUsage(cs[oldLeader].DataDir())
	if e != nil {
		t.Fatal(e)
	}
	dest, e := integratedUsage(cs[2].DataDir())
	if e != nil {
		t.Fatal(e)
	}
	a, _ := os.ReadFile(filepath.Join(cs[oldLeader].DataDir(), source.Current, "snapshot"))
	b, _ := os.ReadFile(filepath.Join(cs[2].DataDir(), dest.Current, "snapshot"))
	if !bytes.Equal(a, b) || len(a) == 0 {
		t.Fatal("InstallSnapshot image mismatch")
	}
	integratedAssertClients(t, ctx, tr, cs[oldLeader], nodes[oldLeader])
	oldStatus, _ := nodes[oldLeader].ElectionStatus()
	if e = h.StopNodeForTesting(ctx, oldLeader); e != nil {
		t.Fatal(e)
	}
	nodes[oldLeader] = nil
	next := integratedLeader(t, ctx, nodes)
	newStatus, _ := nodes[next].ElectionStatus()
	if newStatus.Term <= oldStatus.Term {
		t.Fatal("no failover term")
	}
	tr.add(integratedEvent{Phase: "failover", Node: cs[next].NodeID(), Term: newStatus.Term, Vote: newStatus.Vote, Scheduled: newStatus.ScheduledApplyIndex, Last: newStatus.LastIndex, Base: nodes[next].Recovered().BaseIndex, Commit: newStatus.CommitIndex, Applied: newStatus.LastApplied})
	integratedAssertClients(t, ctx, tr, cs[next], nodes[next])
	if e = h.StopForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	before := [3]wal.State{}
	beforeLogical := [3]storageformat.Snapshot{}
	for i, c := range cs {
		before[i], beforeLogical[i] = integratedDisk(t, ctx, c)
	}
	// K-owned read-only validation allows explicit restart; no cleanup yet.
	session, e := h.OpenForTesting(ctx, oldLeader)
	if e != nil {
		t.Fatal(e)
	}
	defer integratedClose(session)
	if e = session.DiagnoseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	if e = session.CloseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	if !h.RestartPermittedForTesting() {
		t.Fatal("restart not authorized")
	}
	nodes = nil
	_, e = h.StartForTesting(ctx, func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		n, e := node.StartAPIWithInstallSnapshot(c)
		if e == nil {
			nodes = append(nodes, n)
		}
		return n, e
	})
	if e != nil {
		t.Fatal(e)
	}
	next = integratedLeader(t, ctx, nodes)
	integratedAssertClients(t, ctx, tr, cs[next], nodes[next])
	integratedWait(t, ctx, func() bool {
		l, _ := nodes[next].ElectionStatus()
		for _, n := range nodes {
			s, _ := n.ElectionStatus()
			if s.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	if e = h.StopForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	spaces := []integratedSpace{}
	for i, c := range cs {
		st, logical := integratedDisk(t, ctx, c)
		integratedSameLogical(t, beforeLogical[i], logical)
		if st.CommitIndex < before[i].CommitIndex || st.HardState.Term < before[i].HardState.Term || st.HardState.Term == before[i].HardState.Term && before[i].HardState.Vote != "" && st.HardState.Vote != before[i].HardState.Vote {
			t.Fatal("local durable floor regressed")
		}
		space, e := integratedUsage(c.DataDir())
		if e != nil {
			t.Fatal(e)
		}
		if space.Generations > 3 || space.Total > wal.MaxDirectoryBytes {
			t.Fatal("quota/generation bound")
		}
		spaces = append(spaces, space)
		tr.add(integratedEvent{Phase: "stopped.recovered", Node: c.NodeID(), Term: st.HardState.Term, Vote: st.HardState.Vote, Scheduled: logical.Index, Commit: st.CommitIndex, Applied: logical.Index, Last: st.LastIndex(), Base: st.BaseIndex, Storage: &space})
	}
	// Do not manufacture a covered G: the old closed generation can lack
	// checkpoint or exact speculative-suffix coverage for the new active view.
	target := cs[oldLeader]
	plan, e := snapshot.InspectGC(ctx, target.DataDir(), target, snapshot.GCReferences{Known: true, Epoch: "integrated-N-stopped"})
	if e != nil {
		t.Fatal(e)
	}
	retention, e := snapshot.ObserveGCRetention(ctx, target, plan)
	if e != nil {
		t.Fatal(e)
	}
	tree := offlineTree(t, cs)
	session, e = h.OpenForTesting(ctx, oldLeader)
	if e != nil {
		t.Fatal(e)
	}
	defer integratedClose(session)
	preview, previewErr := session.PreviewForTesting(ctx)
	gcResult, previewError := "not_admissible_no_deletion", ""
	var gcActions []string
	if !reflect.DeepEqual(tree, offlineTree(t, cs)) {
		t.Fatal("dry-run changed files")
	}
	if previewErr == nil {
		if preview.Cluster != "three_stopped_locked" || preview.Target != oldLeader || preview.Active != spaces[oldLeader].Current || preview.Archive == "" || preview.Candidate == "" || !reflect.DeepEqual(preview.Candidates, []string{preview.Candidate, preview.Candidate + "/snapshot", preview.Candidate + "/wal"}) {
			t.Fatalf("unqualified plan: %+v", preview)
		}
		for _, c := range cs {
			if lock, err := storagefs.AcquireExisting(c.DataDir()); err == nil {
				_ = lock.Close()
				t.Fatal("maintenance lock missing")
			}
		}
		r := session.ExecuteForTesting(ctx, preview, snapshot.OfflineExecutionFaultsForTesting{})
		if r.Err != nil || !r.Complete || !r.Validated || r.Quarantined || len(r.Removed) != 3 {
			t.Fatalf("GC uncertain; no restart: %+v", r)
		}
		want := []string{"unlink:" + preview.Candidate + "/wal", "sync:" + preview.Candidate, "unlink:" + preview.Candidate + "/snapshot", "sync:" + preview.Candidate, "rmdir:" + preview.Candidate, "sync:root"}
		if !reflect.DeepEqual(r.Actions, want) {
			t.Fatalf("GC barriers: %v", r.Actions)
		}
		gcActions = r.Actions
		afterTree := offlineTree(t, cs)
		prefix := fmt.Sprint(oldLeader, "/", preview.Candidate)
		for key, value := range tree {
			if key == fmt.Sprint(oldLeader, "/.") {
				continue
			}
			if key == prefix || strings.HasPrefix(key, prefix+"/") {
				if _, exists := afterTree[key]; exists {
					t.Fatal("G not removed", key)
				}
			} else if afterTree[key] != value {
				t.Fatal("protected path changed", key)
			}
		}
		after, err := integratedUsage(target.DataDir())
		if err != nil {
			t.Fatal(err)
		}
		prior := spaces[oldLeader]
		removed := prior.WAL[preview.Candidate+"/wal"] + prior.Snapshot[preview.Candidate+"/snapshot"]
		if after.Generations != prior.Generations-1 || prior.Total-after.Total != removed || after.Current != prior.Current {
			t.Fatal("GC storage accounting mismatch")
		}
		tr.add(integratedEvent{Phase: "gc.executed.validated", Node: target.NodeID(), Storage: &after})
		spaces[oldLeader] = after
		gcResult = "executed_validated_authorized_restart"
	} else {
		previewError = previewErr.Error()
	}
	if e = session.DiagnoseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	if e = session.CloseForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	if previewErr != nil && !reflect.DeepEqual(tree, offlineTree(t, cs)) {
		t.Fatal("refusal changed protected files")
	}
	if !h.RestartPermittedForTesting() {
		t.Fatal("verified maintenance restart denied")
	}
	// An uncertain execution has already failed above and never reaches Start.
	nodes = nil
	_, e = h.StartForTesting(ctx, func(c config.Config) (snapshot.OfflineNodeForTesting, error) {
		n, err := node.StartAPIWithInstallSnapshot(c)
		if err == nil {
			nodes = append(nodes, n)
		}
		return n, err
	})
	if e != nil {
		t.Fatal(e)
	}
	next = integratedLeader(t, ctx, nodes)
	integratedAssertClients(t, ctx, tr, cs[next], nodes[next])
	integratedWait(t, ctx, func() bool {
		l, _ := nodes[next].ElectionStatus()
		for _, n := range nodes {
			st, _ := n.ElectionStatus()
			if st.LastApplied != l.CommitIndex || st.ScheduledApplyIndex != st.LastApplied {
				return false
			}
		}
		return true
	})
	if e = h.StopForTesting(ctx); e != nil {
		t.Fatal(e)
	}
	for i, c := range cs {
		st, logical := integratedDisk(t, ctx, c)
		integratedSameLogical(t, beforeLogical[i], logical)
		if st.CommitIndex < before[i].CommitIndex || st.HardState.Term < before[i].HardState.Term || st.HardState.Term == before[i].HardState.Term && before[i].HardState.Vote != "" && st.HardState.Vote != before[i].HardState.Vote {
			t.Fatal("post-maintenance durable floor regression")
		}
		space, err := integratedUsage(c.DataDir())
		if err != nil {
			t.Fatal(err)
		}
		spaces[i] = space
		tr.add(integratedEvent{Phase: "post.maintenance.recovered", Node: c.NodeID(), Term: st.HardState.Term, Vote: st.HardState.Vote, Scheduled: logical.Index, Commit: st.CommitIndex, Applied: logical.Index, Last: st.LastIndex(), Base: st.BaseIndex, Storage: &space})
	}
	tr.mu.Lock()
	events := append([]integratedEvent(nil), tr.Events...)
	tr.mu.Unlock()
	evidence := map[string]any{"evidence_version": "quorumkv-m13-integrated-N-v1", "seed": seed, "configuration_hash": cs[0].Hash(), "old_leader": oldLeader, "failover_leader": next, "events": events, "final_space": spaces, "gc": gcResult, "gc_retention": retention, "gc_preview_error": previewError, "gc_actions": gcActions, "limits": "three in-process nodes; controlled shutdown, not OS/process crash; semantic repeatability, not identical OS timing"}
	raw, e := json.Marshal(evidence)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("INTEGRATED_EVIDENCE " + string(raw))
	finishResources()
}
