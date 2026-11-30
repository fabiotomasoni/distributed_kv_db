//go:build darwin

package snapshot_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type offlineCrashManifest struct {
	Config    [3]json.RawMessage
	State     [3]wal.State
	Protected map[string][]byte
}

func TestOfflineGate2OwnedCrashChild(t *testing.T) {
	manifestPath := os.Getenv("QUORUMKV_K_OWNED_CHILD_MANIFEST")
	if manifestPath == "" {
		t.Skip("owned child only")
	}
	h, n := offlineHarness(t, [3]int{3, 3, 3})
	offlineStopped(t, h)
	s, p := offlinePreview(t, h)
	var m offlineCrashManifest
	m.Protected = map[string][]byte{}
	for i, c := range h.Configurations() {
		raw, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
		if e != nil {
			t.Fatal(e)
		}
		var fixture struct{ Configuration map[string]any }
		if e = json.Unmarshal(raw, &fixture); e != nil {
			t.Fatal(e)
		}
		v := fixture.Configuration
		v["members"] = c.Members()
		v["node_id"] = c.NodeID()
		v["peer_addr"] = c.Local().Peer
		v["client_addr"] = c.Local().Client
		v["data_dir"] = c.DataDir()
		m.Config[i], e = json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		m.State[i] = n[i].Recovered()
		e = filepath.WalkDir(c.DataDir(), func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				rel, _ := filepath.Rel(c.DataDir(), path)
				if i == 0 && (rel == p.Candidate+"/wal" || rel == p.Candidate+"/snapshot") {
					return nil
				}
				raw, e := os.ReadFile(path)
				if e != nil {
					return e
				}
				m.Protected[path] = raw
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(manifestPath, raw, 0600); e != nil {
		t.Fatal(e)
	}
	s.ExecuteForTesting(offlineContext(t), p, snapshot.OfflineExecutionFaultsForTesting{Cut: func(stage string) error {
		if stage == "wal-unlinked" {
			os.Exit(73)
		}
		return nil
	}})
	t.Fatal("crash cut not reached")
}
func TestOfflineGate2OwnedCrashReadonlyRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	f, e := os.CreateTemp("", "quorumkv-k-owned-child-manifest-")
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestOfflineGate2OwnedCrashChild$", "-test.timeout=8s")
	cmd.Env = append(os.Environ(), "QUORUMKV_K_OWNED_CHILD_MANIFEST="+f.Name())
	output, e := cmd.CombinedOutput()
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(e, &exit) || exit.ExitCode() != 73 {
		t.Fatalf("owned child: %v %s", e, output)
	}
	raw, e := os.ReadFile(f.Name())
	if e != nil {
		t.Fatal(e)
	}
	var m offlineCrashManifest
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	var cfg [3]config.Config
	for i, raw := range m.Config {
		cfg[i], e = config.Parse(raw)
		if e != nil {
			t.Fatal(e)
		}
	}
	before := offlineTree(t, cfg)
	for path, want := range m.Protected {
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("protected changed", path, e)
		}
	}
	if _, e = os.Lstat(filepath.Join(cfg[0].DataDir(), "gen-1/wal")); !os.IsNotExist(e) {
		t.Fatal("first unlink missing", e)
	}
	if _, e = os.Lstat(filepath.Join(cfg[0].DataDir(), "gen-1/snapshot")); e != nil {
		t.Fatal("residue lost", e)
	}
	for i, c := range cfg {
		for _, name := range []string{"gen-3", "gen-2"} {
			image, e := os.ReadFile(filepath.Join(c.DataDir(), name, "snapshot"))
			if e != nil {
				t.Fatal(e)
			}
			im, e := storageformat.DecodeSnapshot(image)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := os.ReadFile(filepath.Join(c.DataDir(), name, "wal"))
			if e != nil {
				t.Fatal(e)
			}
			r, e := wal.Replay(bytes.NewReader(raw), im.Index, im.Term)
			if e != nil || r.TailBytes != 0 {
				t.Fatal(e)
			}
			if name == "gen-3" && !reflect.DeepEqual(r.State, m.State[i]) {
				t.Fatal("authoritative state changed", i)
			}
			if _, e = snapshot.PrepareCompaction(ctx, c, image, r.State, r.State.CommitIndex); e != nil {
				t.Fatal("readonly recovery", name, e)
			}
		}
	}
	if !reflect.DeepEqual(before, offlineTree(t, cfg)) {
		t.Fatal("readonly diagnosis changed residue")
	}
	// Deliberately no adoption, startup, GC retry, repair or persistent fence.
}
