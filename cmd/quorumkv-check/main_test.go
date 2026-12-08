package main

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/safetycheck"
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestDetailedAndExecutionDiagnosticInputs(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := run([]string{"-replay", "../../docs/fixtures/m12-session-retry.json", "-detailed"}, &out, &diagnostic); code != 3 {
		t.Fatal(code, diagnostic.String(), out.String())
	}
	var report safetycheck.Report
	if json.Unmarshal(out.Bytes(), &report) != nil || report.History == nil || report.History.Status != safetycheck.Pass || report.ExecutionEvents == 0 {
		t.Fatal("history not checked", out.String())
	}
	for _, property := range []string{"APPLY", "KV/dedup", "INV-06"} {
		found := false
		for _, f := range report.Findings {
			if f.Property == property {
				found = true
				if f.Status != safetycheck.Pass {
					t.Fatal(f)
				}
			}
		}
		if !found {
			t.Fatal(property)
		}
	}
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, trace, err := faultsim.Execution(ctx, scenario, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := trace.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "diagnostic.json")
	if err = os.WriteFile(path, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diagnostic.Reset()
	if run([]string{"-execution", path}, &out, &diagnostic) != 3 {
		t.Fatal(out.String(), diagnostic.String())
	}
	encoded[len(encoded)/2] ^= 1
	if err = os.WriteFile(path, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diagnostic.Reset()
	if run([]string{"-execution", path}, &out, &diagnostic) != 2 {
		t.Fatal("corrupted diagnostic accepted")
	}
	if run([]string{"-execution", path, "-replay", "x"}, &out, &diagnostic) != 2 {
		t.Fatal("mixed sources accepted")
	}
}
