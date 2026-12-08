package safetycheck

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
)

func TestM16HistoryPresentation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	scenario := historyScenario(t, 7)
	manifest, trace, err := faultsim.Execution(ctx, scenario, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.History) > 12 {
		t.Fatal("demo history budget")
	}
	result := CheckHistory(ctx, manifest.SHA, manifest.History, true, 50000)
	if result.Status != Pass || len(result.Witness) == 0 {
		t.Fatal(result)
	}
	saved, err := manifest.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	replay, err := faultsim.ReadManifest(saved)
	if err != nil {
		t.Fatal(err)
	}
	again := CheckHistory(ctx, replay.SHA, replay.History, true, 50000)
	if !reflect.DeepEqual(result, again) {
		t.Fatal("history replay differs")
	}
	command := json.RawMessage(`{"key":"x","value_b64":"MQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`)
	bad := []faultsim.Attempt{
		{ID: 1, Node: "n1", Kind: "put", Command: command, Invoke: 10, Return: 20, Index: 1, OriginalIndex: 1, Term: 1, Outcome: "completed", Code: "OK", Applied: true},
		{ID: 2, Node: "n1", Kind: "read", Command: json.RawMessage(`{"key":"x"}`), Invoke: 21, Return: 25, Index: 2, OriginalIndex: 2, Term: 1, Outcome: "completed", Code: "KEY_NOT_FOUND"},
		{ID: 3, Node: "n2", Kind: "put", Command: command, Invoke: 30, Return: 35, Index: 3, OriginalIndex: 1, Term: 2, Outcome: "completed", Code: "OK", Applied: true}}
	rejected := CheckHistory(ctx, "m16-known-impossible", bad, true, 50000)
	if rejected.Status != Fail {
		t.Fatal("oracle accepted impossible value", rejected)
	}
	reduced := ReduceHistory(ctx, "m16-known-impossible", bad, true, 50000)
	if reduced.Status != Fail || !reflect.DeepEqual(reduced.Counterexample, []int{1, 2}) {
		t.Fatal(reduced)
	}
	incomplete := CheckHistory(ctx, "m16-unproven-baseline", manifest.History, false, 50000)
	if incomplete.Status != Inconclusive {
		t.Fatal("missing evidence promoted")
	}
	row := map[string]any{"experiment": "D-09", "profile": "M12 real-core deterministic ProcessCrash model, not socket latency", "seed": 7, "attempts": manifest.History, "legal": result, "impossible_attempts": bad, "first_divergence": map[string]any{"attempt": 2, "node": "n1", "term": 1, "index": 2, "expected": "completed PUT visible; value1", "observed": "KEY_NOT_FOUND"}, "impossible": rejected, "reduced": reduced, "incomplete": incomplete, "replay_scope": "checksum-validated saved history and independent search; full real-core replay exercised separately by CLI", "replay_identical": true, "status": "PASS"}
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("M16_EVIDENCE " + string(raw))
	if root := os.Getenv("QUORUMKV_M16_OUT"); root != "" {
		m, err := manifest.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		e, err := trace.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string][]byte{"history.json": raw, "history-manifest.json": m, "history-execution.json": e} {
			f, err := os.OpenFile(filepath.Join(root, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			_, err = f.Write(data)
			closed := f.Close()
			if err != nil || closed != nil {
				t.Fatal(err, closed)
			}
		}
	}
}
