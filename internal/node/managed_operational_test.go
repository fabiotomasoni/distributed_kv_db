//go:build darwin

package node

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var managedFixtureParent string

func managedFixture(t *testing.T) (string, string, [3]config.Config) {
	t.Helper()
	parent, e := filepath.EvalSymlinks(t.TempDir())
	if managedFixtureParent != "" {
		parent, e = filepath.EvalSymlinks(managedFixtureParent)
	}
	if e != nil {
		t.Fatal(e)
	}
	home := filepath.Join(parent, "cluster")
	b, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct{ Configuration map[string]any }
	if json.Unmarshal(b, &fixture) != nil {
		t.Fatal("fixture")
	}
	var ls []net.Listener
	members := []config.Member{}
	for i := 0; i < 3; i++ {
		p, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		c, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		ls = append(ls, p, c)
		members = append(members, config.Member{ID: fmt.Sprint("n", i+1), Peer: p.Addr().String(), Client: c.Addr().String()})
	}
	defer func() {
		for _, l := range ls {
			_ = l.Close()
		}
	}()
	var raw [3]json.RawMessage
	var cs [3]config.Config
	for i, m := range members {
		v := fixture.Configuration
		v["members"] = members
		v["node_id"] = m.ID
		v["peer_addr"] = m.Peer
		v["client_addr"] = m.Client
		v["data_dir"] = filepath.Join(home, m.ID)
		raw[i], e = json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		cs[i], e = config.Parse(raw[i])
		if e != nil {
			t.Fatal(e)
		}
	}
	auth, e := managedfs.Create(home, raw, func(c config.Config) error {
		w, e := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
		if e != nil {
			return e
		}
		return w.Close()
	})
	if e != nil {
		t.Fatal(e)
	}
	return home, auth, cs
}
func managedHTTP(t *testing.T, n *Node, c config.Config, kind, raw string) clientapi.Response {
	t.Helper()
	client, e := clientapi.NewClient(c)
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	var r clientapi.Response
	if kind == "GET" {
		r, _, e = client.Get(ctx(t), c.NodeID(), []byte(raw))
	} else {
		r, _, e = client.Write(ctx(t), c.NodeID(), kind, []byte(raw))
	}
	if e != nil || r.Outcome != "completed" {
		t.Fatal(r, e)
	}
	s, _ := n.ElectionStatus()
	if s.LastApplied > s.ScheduledApplyIndex || s.ScheduledApplyIndex > s.CommitIndex {
		t.Fatal(s)
	}
	return r
}

// All generations are produced naturally by the supported StartManaged path.
// First capture stays detached while writes progress; the following capture can
// equal the old closed G checkpoint, satisfying H.1 without fabricated files.
func managedPrepared(t *testing.T) (string, string, [3]config.Config, int) {
	t.Helper()
	home, auth, cs := managedFixture(t)
	var ns [3]*Node
	var clocks [3]*nodeCompactionClock
	for i := range clocks {
		clocks[i] = &nodeCompactionClock{}
	}
	entered, release := make(chan struct{}), make(chan struct{})
	held := false
	for i := 0; i < 2; i++ {
		i := i
		managedTriggerOverride = &raft.CompactionTriggerTesting{AppliedEntries: 1, Clock: clocks[i], SwitchHook: func(ctx context.Context, stage string) error {
			if stage == "capture.released" && !held {
				held = true
				close(entered)
				select {
				case <-release:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		}}
		n, e := StartManaged(home, cs[i].NodeID(), auth)
		if e != nil {
			t.Fatal(e)
		}
		ns[i] = n
	}
	managedTriggerOverride = nil
	t.Cleanup(func() {
		managedTriggerOverride = nil
		select {
		case <-release:
		default:
			close(release)
		}
		for _, n := range ns {
			if n != nil {
				_ = n.Shutdown(context.Background())
			}
		}
	})
	leader := installLeader(t, ns, -1)
	installWait(t, func() bool {
		s, _ := ns[leader].ElectionStatus()
		return s.CommitIndex >= 1 && s.LastApplied == s.CommitIndex
	})
	if a, e := managedfs.OpenAdmin(home); e == nil {
		_ = a.Close()
		t.Fatal("active runtime admitted maintenance")
	}
	clocks[leader].advance(29999)
	v, e := ns[leader].ObserveCompactionTriggerForTesting(ctx(t))
	if e != nil || v.Attempt != 0 {
		t.Fatal("cooldown", v, e)
	}
	clocks[leader].advance(30000)
	select {
	case <-entered:
	case <-ctx(t).Done():
		t.Fatal("capture")
	}
	// A detached capture worker is still owned: maintenance must refuse it.
	if a, e := managedfs.OpenAdmin(home); e == nil {
		_ = a.Close()
		t.Fatal("undrained worker admitted")
	}
	conn, e := net.Dial("tcp", cs[leader].Local().Client)
	if e != nil {
		t.Fatal(e)
	}
	_ = conn.SetDeadline(time.Now().Add(time.Second))
	_, e = fmt.Fprintf(conn, "POST /v1/kv/get HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: 16\r\nExpect: 100-continue\r\n\r\n", cs[leader].Local().Client)
	if e != nil {
		_ = conn.Close()
		t.Fatal(e)
	}
	line, e := bufio.NewReader(conn).ReadString('\n')
	if e != nil || !strings.Contains(line, "100 Continue") {
		_ = conn.Close()
		t.Fatal("RPC not held", line, e)
	}
	if a, e := managedfs.OpenAdmin(home); e == nil {
		_ = a.Close()
		_ = conn.Close()
		t.Fatal("in-flight RPC admitted maintenance")
	}
	_ = conn.Close()
	ops := []struct{ k, r string }{{"put", `{"key":"live","value_b64":"QQ==","client_id":"ffffffffffffffffffffffffffffffff","sequence":1}`}, {"delete", `{"key":"live","client_id":"ffffffffffffffffffffffffffffffff","sequence":2}`}, {"cas", `{"key":"live","expected":{"exists":false},"new_value_b64":"Qg==","client_id":"ffffffffffffffffffffffffffffffff","sequence":3}`}, {"cas", `{"key":"live","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw==","client_id":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","sequence":1}`}}
	for _, op := range ops {
		managedHTTP(t, ns[leader], cs[leader], op.k, op.r)
	}
	close(release)
	nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.Completed == 1 })
	clocks[leader].advance(60000)
	nodeTriggerView(t, ns[leader], func(v raft.CompactionTriggerViewForTesting) bool { return v.Completed == 2 })
	if ns[leader].Recovered().BaseIndex == 0 {
		t.Fatal("nonzero base missing")
	}
	n, e := StartManaged(home, cs[2].NodeID(), auth)
	if e != nil {
		t.Fatal(e)
	}
	ns[2] = n
	installWait(t, func() bool {
		s, _ := ns[2].ElectionStatus()
		l, _ := ns[leader].ElectionStatus()
		return s.LastApplied == l.CommitIndex && ns[2].Recovered().BaseIndex == ns[leader].Recovered().BaseIndex
	})
	r := managedHTTP(t, ns[leader], cs[leader], "GET", `{"key":"live"}`)
	if r.ValueB64 == nil || *r.ValueB64 != "Qg==" {
		t.Fatal(r)
	}
	retry := managedHTTP(t, ns[leader], cs[leader], "cas", ops[2].r)
	if retry.Applied == nil || !*retry.Applied {
		t.Fatal(retry)
	}
	negative := managedHTTP(t, ns[leader], cs[leader], "cas", ops[3].r)
	if negative.Applied == nil || *negative.Applied {
		t.Fatal(negative)
	}
	clocks[leader].advance(90000)
	third, e := ns[leader].EvaluateCompactionTriggerForTesting(ctx(t), v.Incarnation)
	if e != nil || third.Attempt != 2 || third.State != "P" {
		t.Fatal("managed fourth generation must be refused before admission", third, e)
	}
	oldTerm, _ := ns[leader].ElectionStatus()
	if e = ns[leader].Shutdown(ctx(t)); e != nil {
		t.Fatal(e)
	}
	ns[leader] = nil
	next := installLeader(t, ns, leader)
	newTerm, _ := ns[next].ElectionStatus()
	if newTerm.Term <= oldTerm.Term {
		t.Fatal("failover")
	}
	again := managedHTTP(t, ns[next], cs[next], "cas", ops[2].r)
	negativeAgain := managedHTTP(t, ns[next], cs[next], "cas", ops[3].r)
	if negativeAgain.Index != negative.Index || negativeAgain.Applied == nil || *negativeAgain.Applied {
		t.Fatal("negative CAS dedup", negativeAgain)
	}
	if again.Index != retry.Index {
		t.Fatal("dedup", again, retry)
	}
	ns[leader], e = StartManaged(home, cs[leader].NodeID(), auth)
	if e != nil {
		t.Fatal(e)
	}
	installWait(t, func() bool {
		l, _ := ns[next].ElectionStatus()
		for _, n := range ns {
			s, _ := n.ElectionStatus()
			if s.LastApplied != l.CommitIndex {
				return false
			}
		}
		return true
	})
	for _, n := range ns {
		if e = n.Shutdown(ctx(t)); e != nil {
			t.Fatal(e)
		}
	}
	return home, auth, cs, leader
}
func TestManagedOperationalLifecycleAndGC(t *testing.T) {
	home, old, cs, target := managedPrepared(t)
	var before [3]storageformat.Snapshot
	for i, c := range cs {
		before[i] = managedState(t, home, old, c)
	}
	a, e := managedfs.OpenAdmin(home)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	shadow := *a
	if shadow.Close() == nil || a.Validate() != nil {
		t.Fatal("copied capability released original ownership")
	}
	m, e := snapshot.OpenManagedMaintenance(ctx(t), a, target)
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	p := m.Plan()
	t.Logf("managed natural plan=%+v", p)
	r := m.Execute(ctx(t), p)
	if r.Err != nil || !r.Complete || len(r.Actions) != 6 || len(r.Removed) != 3 {
		t.Fatal(r)
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	permission, e := a.PermissionAfterClose()
	if e != nil {
		t.Fatal(e)
	}
	if n, e := StartManaged(home, cs[0].NodeID(), old); e == nil {
		_ = n.Shutdown(ctx(t))
		t.Fatal("revoked authorization accepted")
	}
	for i, c := range cs {
		after := managedState(t, home, permission, c)
		if !reflect.DeepEqual(before[i].KV, after.KV) || !reflect.DeepEqual(before[i].Sessions, after.Sessions) || before[i].LogicalBytes != after.LogicalBytes {
			t.Fatal("complete state/session changed after GC")
		}
	}
	var ns [3]*Node
	for i, c := range cs {
		ns[i], e = StartManaged(home, c.NodeID(), permission)
		if e != nil {
			t.Fatal(e)
		}
		defer ns[i].Shutdown(context.Background())
	}
	leader := installLeader(t, ns, -1)
	rget := managedHTTP(t, ns[leader], cs[leader], "GET", `{"key":"live"}`)
	if rget.ValueB64 == nil || *rget.ValueB64 != "Qg==" {
		t.Fatal(rget)
	}
	t.Logf("managed GC actions=%v; restart authorized", r.Actions)
}

func TestManagedPreflightRefusals(t *testing.T) {
	home, _, cs, target := managedPrepared(t)
	held, e := storagefs.AcquireExisting(cs[target].DataDir())
	if e != nil {
		t.Fatal(e)
	}
	if a, e := managedfs.OpenAdmin(home); e == nil {
		_ = a.Close()
		_ = held.Close()
		t.Fatal("occupied node lock admitted")
	}
	if e = held.Close(); e != nil {
		t.Fatal(e)
	}
	if a, e := managedfs.OpenAdmin(filepath.Dir(home)); e == nil {
		_ = a.Close()
		t.Fatal("unknown root adopted")
	}
	for _, tc := range []struct {
		name, file string
		data       []byte
	}{{"unknown-file", "unknown", []byte("x")}, {"invalid-current", "CURRENT", []byte("bad")}, {"bad-archive", "gen-2/snapshot", []byte("bad")}, {"provenance", "MANAGED", []byte("bad")}} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(cs[target].DataDir(), tc.file)
			original, e := os.ReadFile(path)
			existed := e == nil
			if e = os.WriteFile(path, tc.data, 0600); e != nil {
				t.Fatal(e)
			}
			defer func() {
				if existed {
					_ = os.WriteFile(path, original, 0600)
				} else {
					_ = os.Remove(path)
				}
			}()
			a, e := managedfs.OpenAdmin(home)
			if e == nil {
				m, err := snapshot.OpenManagedMaintenance(ctx(t), a, target)
				if err == nil {
					_ = m.Close()
					t.Fatal("unsafe inventory admitted")
				}
				_ = a.Close()
			}
			for _, c := range cs {
				if _, e = os.Stat(filepath.Join(c.DataDir(), "gen-1/wal")); e != nil {
					t.Fatal("preflight removed data", e)
				}
			}
		})
	}
	a, e := managedfs.OpenAdmin(home)
	if e != nil {
		t.Fatal(e)
	}
	m, e := snapshot.OpenManagedMaintenance(ctx(t), a, target)
	if e != nil {
		t.Fatal(e)
	}
	marker := filepath.Join(cs[(target+1)%3].DataDir(), "changed-after-plan")
	if e = os.WriteFile(marker, []byte("x"), 0600); e != nil {
		t.Fatal(e)
	}
	if r := m.Execute(ctx(t), m.Plan()); r.Err == nil || len(r.Removed) != 0 {
		t.Fatal("stale inventory", r)
	}
	_ = os.Remove(marker)
	_ = m.Close()
	_ = a.Close()
}

func TestManagedFencingFaultsAndExplicitResolution(t *testing.T) {
	for _, cut := range []string{"STATE.before-sync", "FENCE.before-sync", "FENCE.third-root-before-sync", "FENCE.before-directory-sync", "FENCE.closed", "fence.release.before-sync", "admin.closed", "wal-unlinked"} {
		t.Run(cut, func(t *testing.T) {
			home, old, cs, target := managedPrepared(t)
			a, e := managedfs.OpenAdmin(home)
			if e != nil {
				t.Fatal(e)
			}
			m, e := snapshot.OpenManagedMaintenance(ctx(t), a, target)
			if e != nil {
				t.Fatal(e)
			}
			fault := fmt.Errorf("owned fault %s", cut)
			if cut == "wal-unlinked" {
				m.Cut = func(stage string) error {
					if stage == cut {
						return fault
					}
					return nil
				}
			} else {
				hits := 0
				a.Cut = func(stage string) error {
					if cut == "FENCE.third-root-before-sync" && stage == "FENCE.before-sync" {
						hits++
						if hits == 3 {
							return fault
						}
					}
					if stage == cut {
						return fault
					}
					return nil
				}
			}
			originalWal, e := os.ReadFile(filepath.Join(cs[target].DataDir(), m.Plan().Candidate, "wal"))
			if e != nil {
				t.Fatal(e)
			}
			r := m.Execute(ctx(t), m.Plan())
			if strings.HasPrefix(cut, "FENCE.") || strings.HasPrefix(cut, "STATE.") {
				retained, e := os.ReadFile(filepath.Join(cs[target].DataDir(), m.Plan().Candidate, "wal"))
				if e != nil || !bytes.Equal(originalWal, retained) {
					t.Fatal("unlink before complete fencing", e)
				}
			}
			if cut != "admin.closed" && r.Err == nil {
				t.Fatal("fault not observed", r)
			}
			_ = m.Close()
			closeErr := a.Close()
			if cut == "admin.closed" && closeErr == nil {
				t.Fatal("Close fault missing")
			}
			if _, e = a.PermissionAfterClose(); e == nil {
				t.Fatal("permission disclosed after uncertainty")
			}
			for _, c := range cs {
				if n, e := StartManaged(home, c.NodeID(), old); e == nil {
					_ = n.Shutdown(ctx(t))
					t.Fatal("unauthorized restart")
				}
			}
			record, e := managedfs.Read(home)
			if cut != "STATE.before-sync" && e != nil {
				t.Fatal(e)
			}
			resolution, e := managedfs.OpenResolution(home)
			if e != nil {
				t.Fatal(e)
			}
			session := "abort-unpublished-fence"
			if cut != "STATE.before-sync" {
				session = record.Fence.ID
			}
			if e = snapshot.ResolveManaged(ctx(t), resolution, session); e != nil {
				t.Fatal("verified resolution", e)
			}
			if e = resolution.Close(); e != nil {
				t.Fatal(e)
			}
			permission, e := resolution.PermissionAfterClose()
			if e != nil {
				t.Fatal(e)
			}
			var ns [3]*Node
			for i, c := range cs {
				ns[i], e = StartManaged(home, c.NodeID(), permission)
				if e != nil {
					t.Fatal(e)
				}
				defer ns[i].Shutdown(context.Background())
			}
			leader := installLeader(t, ns, -1)
			get := managedHTTP(t, ns[leader], cs[leader], "GET", `{"key":"live"}`)
			if get.ValueB64 == nil || *get.ValueB64 != "Qg==" {
				t.Fatal(get)
			}
			t.Logf("%s: old permission rejected on all three nodes; explicit resolution/recovery PASS; actions=%v", cut, r.Actions)
		})
	}
}

func TestManagedProductionDefaultsOutsideTemporaryRoots(t *testing.T) {
	outside, e := os.MkdirTemp(".", ".managed-operational-")
	if e != nil {
		t.Fatal(e)
	}
	absolute, e := filepath.Abs(outside)
	if e != nil {
		t.Fatal(e)
	}
	managedFixtureParent = absolute
	t.Cleanup(func() {
		managedFixtureParent = ""
		if !t.Failed() {
			_ = os.RemoveAll(absolute)
		} else {
			t.Log("owned failed fixture retained", absolute)
		}
	})
	home, auth, cs := managedFixture(t)
	var ns [3]*Node
	for i, c := range cs {
		ns[i], e = StartManaged(home, c.NodeID(), auth)
		if e != nil {
			t.Fatal(e)
		}
		defer ns[i].Shutdown(context.Background())
	}
	leader := installLeader(t, ns, -1)
	managedHTTP(t, ns[leader], cs[leader], "put", `{"key":"live","value_b64":"Qg==","client_id":"ffffffffffffffffffffffffffffffff","sequence":1}`)
	for _, n := range ns {
		if e = n.Shutdown(ctx(t)); e != nil {
			t.Fatal(e)
		}
	}
	a, e := managedfs.OpenAdmin(home)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	for _, c := range cs {
		plan, e := snapshot.InspectGC(ctx(t), c.DataDir(), c, snapshot.GCReferences{Known: true, Epoch: "outside-temp-managed"})
		if e != nil || plan.ObservedGeneration != "gen-1" {
			t.Fatal("managed root outside temp unavailable", plan, e)
		}
	}
	t.Log("supported startup and managed inventory outside temp; production thresholds, no synthetic override")
}

func managedState(t *testing.T, home, auth string, c config.Config) storageformat.Snapshot {
	t.Helper()
	permit, _, e := managedfs.Enter(home, c.NodeID(), auth)
	if e != nil {
		t.Fatal(e)
	}
	w, e := wal.OpenManaged(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()}, permit)
	if e != nil {
		_ = permit.Close()
		t.Fatal(e)
	}
	result, e := snapshot.PrepareCompaction(ctx(t), c, w.SnapshotImage(), w.State(), w.State().CommitIndex)
	if e != nil {
		_ = w.Close()
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return result
}

func TestManagedCorruptAdministrativeStateIsFailClosed(t *testing.T) {
	home, auth, cs := managedFixture(t)
	for _, tc := range []struct{ name, path string }{{"corrupt-state", filepath.Join(home, "STATE")}, {"incomplete-state", filepath.Join(home, "STATE.next")}, {"corrupt-root-fence", filepath.Join(cs[0].DataDir(), "FENCE")}} {
		t.Run(tc.name, func(t *testing.T) {
			original, e := os.ReadFile(tc.path)
			exists := e == nil
			if e = os.WriteFile(tc.path, []byte("incomplete"), 0600); e != nil {
				t.Fatal(e)
			}
			defer func() {
				if exists {
					_ = os.WriteFile(tc.path, original, 0600)
				} else {
					_ = os.Remove(tc.path)
				}
			}()
			if n, e := StartManaged(home, cs[0].NodeID(), auth); e == nil {
				_ = n.Shutdown(ctx(t))
				t.Fatal("invalid administrative state started writer")
			}
			if n, e := StartAPI(cs[0], false); e == nil {
				_ = n.Shutdown(ctx(t))
				t.Fatal("legacy startup bypass")
			}
		})
	}
}
