//go:build darwin

package node

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// D-08 reuses the actual M13 owned-process helper/selected snapshot fixture.
// This controlled recovery profile is explicitly distinct from managed CLI.
func TestM16SnapshotPresentation(t *testing.T) {
	cs, listeners := sessionConfigs(t)
	for _, c := range cs {
		snapshotSeed(t, c)
	}
	for _, l := range listeners {
		_ = l.Close()
	}
	var ps [3]*snapshotProcess
	defer func() {
		for _, p := range ps {
			if p != nil {
				p.stop(t)
			}
		}
	}()
	incarnations := []map[string]any{}
	configs := []json.RawMessage{}
	start := func(i int) {
		begin := time.Now()
		ps[i] = launchSnapshot(t, cs[i])
		incarnations = append(incarnations, map[string]any{"node": cs[i].NodeID(), "pid": ps[i].cmd.Process.Pid, "startup_replay_seconds": time.Since(begin).Seconds()})
		if len(configs) < 3 {
			for _, v := range ps[i].cmd.Env {
				if strings.HasPrefix(v, "QUORUMKV_M13C_CONFIG=") {
					configs = append(configs, json.RawMessage(strings.TrimPrefix(v, "QUORUMKV_M13C_CONFIG=")))
				}
			}
		}
	}
	for i := range ps {
		start(i)
	}
	leader := func() int {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			for i, p := range ps {
				s := p.status(t)
				if s.Role == raft.Leader && s.LastApplied >= s.LastIndex && s.CommitIndex == s.LastApplied {
					return i
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("snapshot demo leader deadline")
		return -1
	}
	client, err := clientapi.NewClient(cs[0])
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	history := []map[string]any{}
	call := func(kind string, body string) clientapi.Response {
		i := leader()
		var r clientapi.Response
		var e error
		var status int
		if kind == "get" {
			r, status, e = client.Get(ctx(t), cs[i].NodeID(), []byte(body))
		} else {
			r, status, e = client.Write(ctx(t), cs[i].NodeID(), kind, []byte(body))
		}
		if e != nil || r.Outcome != raft.Completed {
			t.Fatal(r, status, e)
		}
		history = append(history, map[string]any{"operation": kind, "command": json.RawMessage(body), "response": r})
		return r
	}
	original := call("put", `{"key":"after","value_b64":"Wg==","client_id":"dddddddddddddddddddddddddddddddd","sequence":1}`)
	for i, p := range ps {
		p.kill(t)
		ps[i] = nil
	}
	for i := range ps {
		start(i)
	}
	value := call("get", `{"key":"after"}`)
	if value.ValueB64 == nil || *value.ValueB64 != "Wg==" {
		t.Fatal("acknowledged value lost", value)
	}
	prefixRead := call("get", `{"key":"x"}`)
	if prefixRead.ValueB64 == nil || *prefixRead.ValueB64 != "QQ==" {
		t.Fatal("snapshot prefix KV missing after replay", prefixRead)
	}
	successful := call("cas", `{"key":"x","expected":{"exists":false},"new_value_b64":"QQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`)
	failed := call("cas", `{"key":"x","expected":{"exists":true,"value_b64":"Qg=="},"new_value_b64":"Qw==","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":1}`)
	retry := call("put", `{"key":"after","value_b64":"Wg==","client_id":"dddddddddddddddddddddddddddddddd","sequence":1}`)
	if successful.Index != "1" || successful.Applied == nil || !*successful.Applied || failed.Index != "4" || failed.Applied == nil || *failed.Applied || retry.Index != original.Index {
		t.Fatal("snapshot/suffix original results changed", successful, failed, retry)
	}
	materials := []map[string]any{}
	states := []raft.Status{}
	for i, p := range ps {
		states = append(states, p.status(t))
		p.stop(t)
		ps[i] = nil
		raw, e := os.ReadFile(filepath.Join(cs[i].DataDir(), "CURRENT"))
		if e != nil || storageformat.ValidateManifest("CURRENT", raw) != nil {
			t.Fatal("invalid CURRENT", e)
		}
		var current map[string]any
		_ = json.Unmarshal(raw, &current)
		gen := current["generation"].(string)
		image, e := os.ReadFile(filepath.Join(cs[i].DataDir(), gen, "snapshot"))
		if e != nil {
			t.Fatal(e)
		}
		s, e := storageformat.DecodeSnapshot(image)
		if e != nil || s.Index != 2 {
			t.Fatal("selected snapshot lost", s, e)
		}
		if root := os.Getenv("QUORUMKV_M16_OUT"); root != "" {
			dir := filepath.Join(root, "snapshot-materials", cs[i].NodeID())
			if e = os.MkdirAll(filepath.Join(dir, gen), 0700); e != nil {
				t.Fatal(e)
			}
			for _, name := range []string{"IDENTITY", "CURRENT", filepath.Join(gen, "snapshot"), filepath.Join(gen, "wal")} {
				data, e := os.ReadFile(filepath.Join(cs[i].DataDir(), name))
				if e != nil {
					t.Fatal(e)
				}
				f, e := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				if e != nil {
					t.Fatal(e)
				}
				_, e = f.Write(data)
				closed := f.Close()
				if e != nil || closed != nil {
					t.Fatal(e, closed)
				}
			}
		}
		materials = append(materials, map[string]any{"node": cs[i].NodeID(), "current": current, "snapshot_index": s.Index, "snapshot_term": s.Term, "sessions": len(s.Sessions), "data_dir": cs[i].DataDir()})
	}
	row := map[string]any{"experiment": "D-08", "seed": 7, "profile": "three owned native M13 snapshot-recovery test processes; prepublished valid v2 snapshot S2 and committed suffix; actual SIGKILL/restart; not managed CLI compaction", "configurations": configs, "incarnations": incarnations, "history": history, "materials": materials, "final_status": states, "known_successes_preserved": true, "original_successful_and_failed_CAS": true, "status": "PASS"}
	m16Write(t, "snapshot.json", row)
	t.Logf("D-08 snapshot/native crash/restart original PUT index=%s CAS=1/4", original.Index)
}
