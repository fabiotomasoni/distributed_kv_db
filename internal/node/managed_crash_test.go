//go:build darwin

package node

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
)

func TestManagedMaintenanceOwnedChild(t *testing.T) {
	home := os.Getenv("QUORUMKV_OP_HOME")
	if home == "" {
		t.Skip("owned child only")
	}
	target, e := strconv.Atoi(os.Getenv("QUORUMKV_OP_TARGET"))
	if e != nil {
		t.Fatal(e)
	}
	a, e := managedfs.OpenAdmin(home)
	if e != nil {
		t.Fatal(e)
	}
	m, e := snapshot.OpenManagedMaintenance(context.Background(), a, target)
	if e != nil {
		t.Fatal(e)
	}
	m.Cut = func(stage string) error {
		if stage == os.Getenv("QUORUMKV_OP_CUT") {
			os.Exit(73)
		}
		return nil
	}
	m.Execute(context.Background(), m.Plan())
	t.Fatal("owned crash not reached")
}
func TestManagedSupervisorCrashFencesAllNodes(t *testing.T) {
	for _, cut := range []string{"before-unlink", "wal-unlinked"} {
		t.Run(cut, func(t *testing.T) {
			home, old, cs, target := managedPrepared(t)
			deadline, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(deadline, os.Args[0], "-test.run=^TestManagedMaintenanceOwnedChild$", "-test.timeout=8s")
			cmd.Env = append(os.Environ(), "QUORUMKV_OP_HOME="+home, "QUORUMKV_OP_TARGET="+strconv.Itoa(target), "QUORUMKV_OP_CUT="+cut, "GORACE=atexit_sleep_ms=0")
			out, e := cmd.CombinedOutput()
			var exit *exec.ExitError
			if deadline.Err() != nil || !errors.As(e, &exit) || exit.ExitCode() != 73 {
				t.Fatalf("owned child %v %s", e, out)
			}
			for _, c := range cs {
				if n, e := StartManaged(home, c.NodeID(), old); e == nil {
					_ = n.Shutdown(ctx(t))
					t.Fatal("restart after supervisor exit")
				}
				if n, e := StartAPI(c, false); e == nil {
					_ = n.Shutdown(ctx(t))
					t.Fatal("legacy path bypassed fence")
				}
			}
			r, e := managedfs.Read(home)
			if e != nil || r.Mode != "fenced" {
				t.Fatal(r.Mode, e)
			}
			a, e := managedfs.OpenResolution(home)
			if e != nil {
				t.Fatal(e)
			}
			if e = snapshot.ResolveManaged(ctx(t), a, r.Fence.ID); e != nil {
				t.Fatal(e)
			}
			if e = a.Close(); e != nil {
				t.Fatal(e)
			}
			auth, e := a.PermissionAfterClose()
			if e != nil {
				t.Fatal(e)
			}
			var ns [3]*Node
			for i, c := range cs {
				ns[i], e = StartManaged(home, c.NodeID(), auth)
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
			t.Logf("supervisor exit at %s: all startup paths fenced; explicit read-only verification and recovery PASS", cut)
		})
	}
}
