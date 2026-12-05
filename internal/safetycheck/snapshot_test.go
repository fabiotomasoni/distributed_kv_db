package safetycheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func TestM13CombinedRecoveryObservedAbsoluteSuffix(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	o := faultsim.Observation{Event: 1, Provenance: "observed"}
	for i := range o.Nodes {
		c, err := config.Parse(scenario.Configs[i])
		if err != nil {
			t.Fatal(err)
		}
		image, err := storageformat.EncodeSnapshot(storageformat.Snapshot{ClusterID: c.ClusterID(), ConfigHash: c.Hash(), Index: 10, Term: 1})
		if err != nil {
			t.Fatal(err)
		}
		// Use actual WAL frame/replay and M13 recovery: only 11 is committed;
		// speculative 12 is retained in the log and must never become lastApplied.
		tx := []byte(`{"hard_state":{"current_term":"2","voted_for":null},"commit_index":"10"}`)
		var value any
		if err := json.Unmarshal(tx, &value); err != nil {
			t.Fatal(err)
		}
		tx, err = json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		initial, err := storageformat.EncodeFrame(1, tx)
		if err != nil {
			t.Fatal(err)
		}
		tx = []byte(`{"commit_index":"11","replace_suffix":{"from_index":"11","entries":[{"index":"11","term":"2","kind":"noop"},{"index":"12","term":"2","kind":"noop"}]}}`)
		if err := json.Unmarshal(tx, &value); err != nil {
			t.Fatal(err)
		}
		tx, err = json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		next, err := storageformat.EncodeFrame(2, tx)
		if err != nil {
			t.Fatal(err)
		}
		disk := append(initial, next...)
		recovered, err := wal.Replay(bytes.NewReader(disk), 10, 1)
		if err != nil {
			t.Fatal(err)
		}
		applied, err := snapshot.RecoverCommitted(ctx, c, image, recovered.State, 1)
		if err != nil {
			t.Fatal(err)
		}
		o.Nodes[i] = faultsim.ObservedNode{Node: fmt.Sprint("n", i+1), Incarnation: 1, State: recovered.State, Status: &raft.Status{Role: raft.Follower, Term: 2, LastIndex: 12, CommitIndex: 11, LastApplied: applied.LastApplied, ScheduledApplyIndex: applied.ScheduledApplyIndex, ApplyEpoch: 1}}
	}
	e := Evidence{ReplayID: "m13-base10-commit11-speculative12", Complete: true, Frames: []faultsim.Observation{o}}
	r := Check(ctx, e)
	if finding(t, r, "INV-04/cursors").Status != Pass || r.Status != Inconclusive {
		t.Fatal(r)
	}
	e.Frames[0].Nodes[0].Status.LastApplied = 12
	f := finding(t, Check(ctx, e), "INV-04/cursors")
	if f.Status != Fail || f.Index != 12 {
		t.Fatal("speculative apply not diagnosed", f)
	}
}
