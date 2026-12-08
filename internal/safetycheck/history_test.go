package safetycheck

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
)

func TestHistoryFirstCompletedUnknownAndReduction(t *testing.T) {
	command := json.RawMessage(`{"key":"x","value_b64":"MQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`)
	history := []faultsim.Attempt{
		{ID: 1, Node: "n1", Kind: "put", Command: command, Invoke: 10, Return: 20, Index: 1, OriginalIndex: 1, Term: 1, Outcome: "completed", Code: "OK", Applied: true},
		{ID: 2, Node: "n1", Kind: "read", Command: json.RawMessage(`{"key":"x"}`), Invoke: 21, Return: 25, Index: 2, OriginalIndex: 2, Term: 1, Outcome: "completed", Code: "KEY_NOT_FOUND"},
		{ID: 3, Node: "n2", Kind: "put", Command: command, Invoke: 30, Return: 35, Index: 3, OriginalIndex: 1, Term: 2, Outcome: "completed", Code: "OK", Applied: true},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := CheckHistory(ctx, "first-completed-negative", history, true, 50000)
	if r.Status != Fail {
		t.Fatal("late retry extended first definitive interval", r)
	}
	reduced := ReduceHistory(ctx, "first-completed-negative", history, true, 50000)
	if reduced.Status != Fail || !reflect.DeepEqual(reduced.Counterexample, []int{1, 2}) {
		t.Fatal("counterexample not reduced", reduced)
	}
	t.Logf("T022_COUNTEREXAMPLE invariant=NFR-002 node=n1 attempt=2 index=2 term=1 expected=OK_exists_value1 observed=KEY_NOT_FOUND source=synthetic_monotonic_history replay=%s reduced=%v", reduced.ReplayID, reduced.Counterexample)
	history[0].Outcome = "unknown"
	history[0].OriginalIndex = 0
	history[0].Code = "TIMEOUT"
	history[0].Applied = false
	r = CheckHistory(ctx, "unknown-is-optional-not-failure", history, true, 50000)
	if r.Status != Pass || !reflect.DeepEqual(r.Witness, []int{2, 1}) {
		t.Fatal("unknown effect not explored", r)
	}
	if CheckHistory(ctx, "unproven-initial-state", history, false, 50000).Status != Inconclusive {
		t.Fatal("initial state assumed")
	}
	if CheckHistory(ctx, "budget", history, true, 1).Status != Inconclusive {
		t.Fatal("budget promoted")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if CheckHistory(canceled, "canceled", history, true, 50000).Status != Inconclusive {
		t.Fatal("canceled promoted")
	}
}
func historyScenario(t *testing.T, seed uint64) faultsim.Scenario {
	t.Helper()
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	s.Seed = seed
	s.ID = fmt.Sprintf("m14-history-%d", seed)
	s.Deadline = 3500
	network := s.Events[0]
	network.Delay = 0
	network.DuplicateEvery = 0
	first := s.Events[1]
	first.At = 1050
	failed := first
	failed.At = 1100
	failed.LoseResponse = false
	var c map[string]any
	if json.Unmarshal(first.Command, &c) != nil {
		t.Fatal("command")
	}
	c["client_id"] = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	c["new_value_b64"] = "Qg=="
	failed.Command, _ = json.Marshal(c)
	prefix := s
	prefix.Deadline = 1250
	prefix.Events = []faultsim.Action{network, first, failed}
	old := ""
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = faultsim.RunObserved(ctx, prefix, func(o faultsim.Observation) error {
		for _, n := range o.Nodes {
			if n.Status != nil && n.Status.Role == raft.Leader {
				old = n.Node
			}
		}
		return nil
	})
	if err != nil || old == "" {
		t.Fatal("leader precondition", seed, err)
	}
	retry := s.Events[3]
	retry.At = 2300
	read := s.Events[5]
	read.At = 2700
	put := faultsim.Action{At: 2800, Action: "propose", Node: "leader", Kind: "put", Command: json.RawMessage(`{"key":"y","value_b64":"","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":2}`), Timeout: 300}
	del := faultsim.Action{At: 2900, Action: "propose", Node: "leader", Kind: "delete", Command: json.RawMessage(`{"key":"x","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":2}`), Timeout: 300}
	absent := read
	absent.At = 3000
	empty := read
	empty.At = 3150
	empty.Command = json.RawMessage(`{"key":"y"}`)
	s.Events = []faultsim.Action{network, first, failed, {At: 1300, Action: "crash", Node: old}, retry, {At: 2500, Action: "restart", Node: old}, read, put, del, absent, empty}
	return s
}
func TestT022TwentyActualHistories(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	for seed := uint64(1); seed <= 20; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			s := historyScenario(t, seed)
			m, trace, err := faultsim.Execution(ctx, s, nil, nil)
			if err != nil {
				t.Fatal(seed, err)
			}
			stream := CheckExecution(ctx, trace)
			for _, p := range []string{"APPLY", "KV/dedup", "INV-06", "COMMIT"} {
				if f := finding(t, stream, p); f.Status != Pass {
					t.Fatal(seed, f)
				}
			}
			r := CheckHistory(ctx, m.SHA, m.History, true, 50000)
			if r.Status != Pass || len(r.Witness) < 5 {
				t.Fatal(seed, r, m.History)
			}
			again := CheckHistory(ctx, m.SHA, m.History, true, 50000)
			if !reflect.DeepEqual(r, again) {
				t.Fatal("search not deterministic")
			}
			t.Logf("T022_HISTORY seed=%d attempts=%d witness=%v explored=%d replay=%s", seed, len(m.History), r.Witness, r.Explored, m.SHA)
		})
	}
}
func TestHistoryUnknownMayBeRequiredByLaterRead(t *testing.T) {
	h := []faultsim.Attempt{
		{ID: 1, Kind: "put", Command: json.RawMessage(`{"key":"x","value_b64":"MQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`), Invoke: 10, Return: 20, Index: 1, Term: 1, Outcome: "unknown", Code: "TIMEOUT"},
		{ID: 2, Kind: "read", Command: json.RawMessage(`{"key":"x"}`), Invoke: 21, Return: 25, Index: 2, Term: 1, OriginalIndex: 2, Outcome: "completed", Code: "OK", Exists: true, Value: []byte("1")},
	}
	r := CheckHistory(context.Background(), "unknown-required-effect", h, true, 50000)
	if r.Status != Pass || !reflect.DeepEqual(r.Witness, []int{1, 2}) {
		t.Fatal(r)
	}
}
