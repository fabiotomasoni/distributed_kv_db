package main

import (
	"bytes"
	"encoding/json"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/safetycheck"
	"os"
	"path/filepath"
	"testing"
)

func TestSavedManifestReadOnlyAndInconclusiveExit(t *testing.T) {
	path := "../../docs/fixtures/m12-session-retry.json"
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	if code := run([]string{"-replay", path}, &out, &diagnostic); code != 3 {
		t.Fatal(code, diagnostic.String())
	}
	var r safetycheck.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Status != safetycheck.Inconclusive || r.ReplayID == "" {
		t.Fatal(r, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("manifest changed", err)
	}
	if diagnostic.Len() != 0 {
		t.Fatal(diagnostic.String())
	}
	// Replay integrity failure cannot produce a safety PASS, even when re-sealed.
	m, err := faultsim.ReadManifest(before)
	if err != nil {
		t.Fatal(err)
	}
	m.Trace[5].StateSHA = "altered"
	raw, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(bad, raw, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diagnostic.Reset()
	if run([]string{"-replay", bad}, &out, &diagnostic) != 3 || diagnostic.String() != "replay_incomplete\n" {
		t.Fatal(out.String(), diagnostic.String())
	}
}
func TestInvalidCheckerInput(t *testing.T) {
	for _, args := range [][]string{nil, {"-unknown"}, {"-replay", "missing"}, {"-replay", "x", "extra"}} {
		var out, err bytes.Buffer
		if run(args, &out, &err) != 2 || out.Len() != 0 {
			t.Fatal(args, out.String())
		}
	}
}
