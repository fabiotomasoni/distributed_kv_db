//go:build darwin

package server

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/node"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// RunManaged is a local administrative CLI, never an HTTP endpoint. Managed
// directories are minted by init; no arbitrary adoption operation exists.
func RunManaged(ctx context.Context, args []string, out, errOut io.Writer) int {
	fail := func() int { fmt.Fprintln(errOut, "managed_operation_refused"); return 1 }
	if ctx == nil || len(args) == 0 {
		return fail()
	}
	op := args[0]
	fs := flag.NewFlagSet("managed", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	home := fs.String("home", "", "new private cluster directory")
	configs := fs.String("configs", "", "three v2 configuration files")
	id := fs.String("node", "", "member ID")
	auth := fs.String("authorization", "", "current local restart permission")
	target := fs.String("target", "", "one target member ID")
	candidate := fs.String("candidate", "", "exact generation confirmed from plan")
	session := fs.String("session", "", "fenced session for explicit resolution")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *home == "" {
		return fail()
	}
	if ctx.Err() != nil {
		return 0
	}
	emit := func(v any) int {
		if json.NewEncoder(out).Encode(v) != nil {
			return 1
		}
		return 0
	}
	if op == "init" {
		paths := strings.Split(*configs, ",")
		if len(paths) != 3 {
			return fail()
		}
		var raw [3]json.RawMessage
		for i, p := range paths {
			b, e := storagefs.ReadPrivate(p, config.MaxBytes)
			if e != nil {
				return fail()
			}
			raw[i] = b
		}
		permission, e := managedfs.Create(*home, raw, func(c config.Config) error {
			s, e := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				return e
			}
			return s.Close()
		})
		if e != nil {
			return fail()
		}
		return emit(map[string]any{"authorization": permission})
	}
	if op == "node" {
		n, e := node.StartManaged(*home, *id, *auth)
		if e != nil {
			return fail()
		}
		if _, e = fmt.Fprintln(out, "node_started", *id); e != nil {
			_ = n.Shutdown(context.Background())
			return fail()
		}
		select {
		case <-ctx.Done():
		case <-n.Done():
		}
		stop, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
		defer cancel()
		if e = n.Shutdown(stop); e != nil {
			return fail()
		}
		fmt.Fprintln(out, "node_stopped", *id)
		return 0
	}
	var a *managedfs.Admin
	var e error
	if op == "resolve" || op == "diagnose" {
		a, e = managedfs.OpenResolution(*home)
	} else {
		a, e = managedfs.OpenAdmin(*home)
	}
	if e != nil {
		return fail()
	}
	defer a.Close()
	if op == "diagnose" {
		r := a.Record()
		_, stageError := os.Lstat(filepath.Join(*home, "STATE.next"))
		return emit(map[string]any{"mode": r.Mode, "fence": r.Fence, "roots_locked": 3, "ownership_verified": a.Validate() == nil, "unpublished_control": stageError == nil, "recovery_verified": snapshot.VerifyManagedRecovery(ctx, a) == nil, "gc_authorized": false})
	}
	if op == "resolve" {
		if e = snapshot.ResolveManaged(ctx, a, *session); e != nil {
			return fail()
		}
		if e = a.Close(); e != nil {
			return fail()
		}
		permission, e := a.PermissionAfterClose()
		if e != nil {
			return fail()
		}
		return emit(map[string]any{"authorization": permission, "verified_resolution": true})
	}
	if op != "plan" && op != "gc" {
		return fail()
	}
	index := -1
	for i, c := range a.Configurations() {
		if c.NodeID() == *target {
			index = i
		}
	}
	m, e := snapshot.OpenManagedMaintenance(ctx, a, index)
	if e != nil {
		return fail()
	}
	defer m.Close()
	p := m.Plan()
	if op == "plan" {
		if e = m.Close(); e != nil {
			return fail()
		}
		if e = a.Close(); e != nil {
			return fail()
		}
		return emit(p)
	}
	if p.Candidate != *candidate || *candidate == "" {
		return fail()
	}
	r := m.Execute(ctx, p)
	if r.Err != nil || !r.Complete {
		return fail()
	}
	if e = a.Close(); e != nil {
		return fail()
	}
	permission, e := a.PermissionAfterClose()
	if e != nil {
		return fail()
	}
	return emit(map[string]any{"authorization": permission, "plan": p, "actions": r.Actions, "removed": r.Removed, "complete": true})
}

// Configurations returns only the static three members of a registered cluster.
func ManagedConfigurations(home string) ([3]config.Config, error) {
	r, e := managedfs.Read(home)
	if e != nil {
		return [3]config.Config{}, e
	}
	return managedfs.Configs(r)
}

// No management command starts a node after maintenance. Restart is a separate,
// explicit managed node command using the permission returned after checked Close.
