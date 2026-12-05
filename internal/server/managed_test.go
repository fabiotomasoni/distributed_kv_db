//go:build darwin

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
)

func TestManagedCLIRealThreeProcesses(t *testing.T) {
	cs, paths := processSessionConfigs(t)
	parent, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	home := filepath.Join(parent, "cluster")
	for i, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var raw map[string]any
		if json.Unmarshal(b, &raw) != nil {
			t.Fatal("config")
		}
		raw["data_dir"] = filepath.Join(home, cs[i].NodeID())
		b, _ = json.Marshal(raw)
		if e = os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
		cs[i], e = config.Parse(b)
		if e != nil {
			t.Fatal(e)
		}
	}
	var out, diagnostic bytes.Buffer
	if code := Run(context.Background(), []string{"managed", "init", "-home", home, "-configs", strings.Join(paths[:], ",")}, &out, &diagnostic); code != 0 {
		t.Fatal(code, diagnostic.String())
	}
	var permission struct{ Authorization string }
	if json.Unmarshal(out.Bytes(), &permission) != nil || len(permission.Authorization) != 64 {
		t.Fatal("private permission handoff")
	}
	launchManaged := func(i int) *process {
		p := &process{done: make(chan struct{})}
		p.cmd = exec.Command(os.Args[0], "-test.run=^TestNodeProcess$", "--", "managed", "node", "-home", home, "-node", cs[i].NodeID(), "-authorization", permission.Authorization)
		p.cmd.Env = append(os.Environ(), "QUORUMKV_M09_CHILD=1", "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0")
		p.cmd.Stdout = &p.log
		p.cmd.Stderr = &p.log
		if e := p.cmd.Start(); e != nil {
			t.Fatal(e)
		}
		go func() { p.err = p.cmd.Wait(); close(p.done) }()
		t.Cleanup(func() {
			select {
			case <-p.done:
				return
			default:
				_ = p.cmd.Process.Kill()
				select {
				case <-p.done:
				case <-time.After(3 * time.Second):
					t.Error("managed child remained")
				}
			}
		})
		return p
	}
	var ps [3]*process
	for i := range ps {
		ps[i] = launchManaged(i)
	}
	current := leader(t, cs, ps)
	client, e := clientapi.NewClient(cs[0])
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	raw := []byte(`{"client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1,"key":"x","expected":{"exists":false},"new_value_b64":"Qg=="}`)
	first, _, e := client.Write(testContext(t), cs[current].NodeID(), "cas", raw)
	if e != nil || first.Outcome != "completed" || first.Applied == nil || !*first.Applied {
		t.Fatal(first, e)
	}
	retry, _, e := client.Write(testContext(t), cs[current].NodeID(), "cas", raw)
	if e != nil || retry.Index != first.Index {
		t.Fatal(retry, e)
	}
	get, _, e := client.Get(testContext(t), cs[current].NodeID(), []byte(`{"key":"x"}`))
	if e != nil || get.ValueB64 == nil || *get.ValueB64 != "Qg==" {
		t.Fatal(get, e)
	}
	out.Reset()
	diagnostic.Reset()
	if code := Run(context.Background(), []string{"managed", "plan", "-home", home, "-target", cs[current].NodeID()}, &out, &diagnostic); code == 0 {
		t.Fatal("live managed cluster admitted offline admin")
	}
	for _, p := range ps {
		p.stop(t, true)
	}
	before := directoryImage(t, home)
	out.Reset()
	diagnostic.Reset()
	if code := Run(context.Background(), []string{"managed", "diagnose", "-home", home}, &out, &diagnostic); code != 0 {
		t.Fatal(code, diagnostic.String())
	}
	var view struct {
		RecoveryVerified bool `json:"recovery_verified"`
		GCAuthorized     bool `json:"gc_authorized"`
	}
	if json.Unmarshal(out.Bytes(), &view) != nil || !view.RecoveryVerified || view.GCAuthorized {
		t.Fatal("readonly diagnosis", out.String())
	}
	after := directoryImage(t, home)
	if len(before) != len(after) {
		t.Fatal("diagnosis mutated inventory")
	}
	for key, value := range before {
		if after[key] != value {
			t.Fatal("diagnosis wrote", key)
		}
	}
	for i := range ps {
		ps[i] = launchManaged(i)
	}
	current = leader(t, cs, ps)
	retry, _, e = client.Write(testContext(t), cs[current].NodeID(), "cas", raw)
	if e != nil || retry.Index != first.Index {
		t.Fatal("managed CLI restart dedup", retry, e)
	}
	for _, p := range ps {
		p.stop(t, true)
	}
	t.Log("same documented CLI entry, three real processes, production thresholds; quorum/CAS/GET/dedup/restart PASS")
}
