package safetycheck

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func executionFixture(t *testing.T) (faultsim.Manifest, checktrace.Trace) {
	t.Helper()
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	m, trace, err := faultsim.Execution(ctx, s, nil, nil)
	if err != nil {
		t.Fatal(err, m.Failure)
	}
	return m, trace
}
func TestExecutionActualM12ApplyKVAndDurableACK(t *testing.T) {
	m, trace := executionFixture(t)
	r := CheckExecution(context.Background(), trace)
	for _, p := range []string{"APPLY", "KV/dedup", "INV-06", "COMMIT"} {
		if f := finding(t, r, p); f.Status != Pass {
			t.Fatalf("%s %+v", p, f)
		}
	}
	raw, err := trace.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := checktrace.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(CheckExecution(context.Background(), parsed))
	b, _ := json.Marshal(r)
	if !bytes.Equal(a, b) {
		t.Fatal("serialization changed check")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	replay, replayed, err := faultsim.Execution(ctx, m.Scenario, &m, nil)
	if err != nil {
		t.Fatal(err)
	}
	ma, _ := m.Bytes()
	mb, _ := replay.Bytes()
	if !bytes.Equal(ma, mb) {
		t.Fatal("legacy manifest changed")
	}
	if replayed.Provenance != "replay-derived" {
		t.Fatal("provenance")
	}
	rr := CheckExecution(ctx, replayed)
	a, _ = json.Marshal(r.Findings)
	b, _ = json.Marshal(rr.Findings)
	// Provenance appears in first-divergence diagnostics only for unresolved PREFIX.
	for _, p := range []string{"APPLY", "KV/dedup", "INV-06", "COMMIT"} {
		if finding(t, rr, p).Status != Pass {
			t.Fatal(rr)
		}
	}
	t.Logf("execution events=%d replay=%s", len(trace.Events), m.SHA)
}
func cloneTrace(t *testing.T, v checktrace.Trace) checktrace.Trace {
	t.Helper()
	raw, err := v.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	out, err := checktrace.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func TestExecutionConcreteNegativeEvents(t *testing.T) {
	_, base := executionFixture(t)
	first := func(v *checktrace.Trace, kind string) int {
		for i, e := range v.Events {
			if e.Kind == kind {
				return i
			}
		}
		t.Fatal(kind)
		return 0
	}
	tests := []struct {
		name, p string
		change  func(*checktrace.Trace)
	}{
		{"apply-before-commit", "APPLY", func(v *checktrace.Trace) { i := first(v, "apply-start"); v.Events[i].Commit = 0 }},
		{"skipped-index", "APPLY", func(v *checktrace.Trace) { i := first(v, "apply-start"); v.Events[i].Index++ }},
		{"double-apply", "APPLY", func(v *checktrace.Trace) {
			i := first(v, "apply-done")
			v.Events = append(v.Events[:i+1], append([]checktrace.Event{v.Events[i]}, v.Events[i+1:]...)...)
			for j := range v.Events {
				v.Events[j].Sequence = uint64(j + 1)
			}
		}},
		{"payload-substitution", "APPLY", func(v *checktrace.Trace) {
			i := first(v, "apply-start")
			v.Events[i].Entry.Raw = []byte(`{"command":{"key":"another"},"index":"1","kind":"read","term":"1"}`)
		}},
		{"wrong-result", "KV/dedup", func(v *checktrace.Trace) { i := first(v, "apply-done"); v.Events[i].Result.Original++ }},
		{"wrong-KV", "KV/dedup", func(v *checktrace.Trace) { i := first(v, "apply-done"); v.Events[i].KV.LogicalBytes++ }},
		{"dedup-loses-original", "KV/dedup", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "apply-done" && e.Result.Original < e.Index {
					v.Events[i].Result.Original = e.Index
					return
				}
			}
			t.Fatal("retry not exercised")
		}},
		{"unknown-is-not-success", "INV-06", func(v *checktrace.Trace) { i := first(v, "response-lost"); v.Events[i].Acknowledged = true }},
		{"early-client-ack", "INV-06", func(v *checktrace.Trace) {
			i := first(v, "client")
			for v.Events[i].Outcome != "completed" {
				i++
			}
			e := v.Events[i]
			v.Events = append(v.Events[:i], v.Events[i+1:]...)
			v.Events = append(v.Events[:3], append([]checktrace.Event{e}, v.Events[3:]...)...)
			for j := range v.Events {
				v.Events[j].Sequence = uint64(j + 1)
				v.Events[j].At = uint64(j)
			}
		}},
		{"peer-ack-before-sync", "INV-06", func(v *checktrace.Trace) {
			for i, e := range v.Events {
				if e.Kind == "peer-response" {
					early := e
					v.Events = append(v.Events[:i], v.Events[i+1:]...)
					v.Events = append(v.Events[:3], append([]checktrace.Event{early}, v.Events[3:]...)...)
					for j := range v.Events {
						v.Events[j].Sequence = uint64(j + 1)
						v.Events[j].At = uint64(j)
					}
					return
				}
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := cloneTrace(t, base)
			tt.change(&v)
			r := CheckExecution(context.Background(), v)
			f := finding(t, r, tt.p)
			if f.Status != Fail || f.FirstDivergence == "" || f.ReplayID == "" || f.Expected == "" || f.Observed == "" {
				t.Fatal("negative not diagnosed", f, r)
			}
			t.Logf("COUNTEREXAMPLE %+v", f)
		})
	}
	v := cloneTrace(t, base)
	for i := range v.Events {
		if v.Events[i].Kind == "peer-received" {
			v.Events[i].Kind = "admission"
		}
	}
	if f := finding(t, CheckExecution(context.Background(), v), "INV-06"); f.Status != Inconclusive {
		t.Fatal("missing quorum promoted", f)
	}
	v = cloneTrace(t, base)
	v.Complete = false
	if CheckExecution(context.Background(), v).Status != Inconclusive {
		t.Fatal("partial trace")
	}
}
func TestExecutionFailedCASAndDuplicateInvocation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	var command map[string]any
	if json.Unmarshal(s.Events[1].Command, &command) != nil {
		t.Fatal("command")
	}
	command["expected"] = map[string]any{"exists": true, "value_b64": "QQ=="}
	failedCommand, _ := json.Marshal(command)
	s.Events[1].Command = failedCommand
	s.Events[3].Command = failedCommand
	_, base, err := faultsim.Execution(ctx, s, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	failed, duplicate := -1, -1
	for i, e := range base.Events {
		if e.Kind == "apply-done" && e.Result != nil {
			if e.Result.Value.Code == "COMPARE_FAILED" && e.Result.Original == e.Index {
				failed = i
			}
			if e.Result.Original < e.Index {
				duplicate = i
			}
		}
	}
	if failed < 0 || duplicate < 0 || base.Events[failed].KVCalls == nil || *base.Events[failed].KVCalls != 1 || base.Events[duplicate].KVCalls == nil || *base.Events[duplicate].KVCalls != 0 {
		t.Fatal("required calls not observed", failed, duplicate)
	}
	v := cloneTrace(t, base)
	v.Events[duplicate].KVCalls = new(uint64)
	*v.Events[duplicate].KVCalls = 1
	if f := finding(t, CheckExecution(ctx, v), "KV/dedup"); f.Status != Fail {
		t.Fatal("second actual M01 invocation not detected", f)
	} else {
		t.Logf("COUNTEREXAMPLE %+v", f)
	}
	v = cloneTrace(t, base)
	v.Events[failed].KV.Records = []statemachine.Record{{Key: "x", Value: []byte("wrong")}}
	v.Events[failed].KV.LogicalBytes = 6
	if f := finding(t, CheckExecution(ctx, v), "KV/dedup"); f.Status != Fail {
		t.Fatal("failed CAS changed state", f)
	} else {
		t.Logf("COUNTEREXAMPLE %+v", f)
	}
	v = cloneTrace(t, base)
	for i, e := range v.Events {
		if e.Kind == "persist" {
			v.Events[i].Barrier = "not-observed"
		}
	}
	if f := finding(t, CheckExecution(ctx, v), "INV-06"); f.Status != Inconclusive {
		t.Fatal("missing sync evidence is not an observed early sync", f)
	}
}
func TestExecutionCommitAndMissingEvidenceAreDistinct(t *testing.T) {
	_, base := executionFixture(t)
	v := cloneTrace(t, base)
	changed := false
	for i, e := range v.Events {
		if e.Kind == "persist" && e.Role == "leader" && e.State.CommitIndex > 0 {
			v.Events[i].State.HardState.Term++
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("leader checkpoint not observed")
	}
	f := finding(t, CheckExecution(context.Background(), v), "COMMIT")
	if f.Status != Fail || f.Index == 0 || f.Term == 0 {
		t.Fatal("old-term commit not diagnosed", f)
	}
	t.Logf("COUNTEREXAMPLE %+v", f)
	v = cloneTrace(t, base)
	late := []checktrace.Event{}
	kept := []checktrace.Event{}
	for _, e := range v.Events {
		if e.Kind == "peer-received" {
			late = append(late, e)
		} else {
			kept = append(kept, e)
		}
	}
	v.Events = append(kept, late...)
	for i := range v.Events {
		v.Events[i].Sequence = uint64(i + 1)
		v.Events[i].At = uint64(i)
	}
	r := CheckExecution(context.Background(), v)
	if finding(t, r, "COMMIT").Status != Inconclusive || finding(t, r, "INV-06").Status != Inconclusive {
		t.Fatal("late quorum retroactively justified early commit/ack", r)
	}
	v = cloneTrace(t, base)
	for i := range v.Events {
		if v.Events[i].Kind == "apply-done" {
			v.Events[i].KVCalls = nil
			break
		}
	}
	if finding(t, CheckExecution(context.Background(), v), "KV/dedup").Status != Inconclusive {
		t.Fatal("missing mutation-call witness promoted")
	}
	v = cloneTrace(t, base)
	v.Events[4].Sequence++
	if CheckExecution(context.Background(), v).Status != Inconclusive {
		t.Fatal("event gap promoted")
	}
}
func TestExecutionActualSessionConflictGapStaleAndFailedCASRetry(t *testing.T) {
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	s.ID = "m14-session-matrix"
	s.Deadline = 2300
	s.Events = nil
	operations := []struct{ kind, command, code string }{
		{"cas", `{"key":"x","expected":{"exists":false},"new_value_b64":"QQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`, "OK"},
		{"put", `{"key":"x","value_b64":"Qg==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`, "REQUEST_CONFLICT"},
		{"put", `{"key":"x","value_b64":"Qg==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":3}`, "SEQUENCE_GAP"},
		{"put", `{"key":"y","value_b64":"Qg==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":2}`, "OK"},
		{"cas", `{"key":"x","expected":{"exists":false},"new_value_b64":"QQ==","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":1}`, "STALE_SEQUENCE"},
		{"cas", `{"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"Qw==","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":1}`, "OK"},
		{"cas", `{"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"RA==","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":2}`, "COMPARE_FAILED"},
		{"cas", `{"key":"x","expected":{"exists":true,"value_b64":"QQ=="},"new_value_b64":"RA==","client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sequence":2}`, "COMPARE_FAILED"},
		{"read", `{"key":"x"}`, "OK"},
		{"delete", `{"key":"x","client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","sequence":3}`, "OK"},
		{"read", `{"key":"x"}`, "KEY_NOT_FOUND"},
	}
	for i, o := range operations {
		s.Events = append(s.Events, faultsim.Action{At: 1050 + uint64(i)*100, Action: "propose", Node: "leader", Kind: o.kind, Command: json.RawMessage(o.command), Timeout: 200})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	m, trace, err := faultsim.Execution(ctx, s, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.History) != len(operations) {
		t.Fatal(m.History)
	}
	for i, a := range m.History {
		if a.Outcome != "completed" || a.Code != operations[i].code {
			t.Fatal(i, a)
		}
	}
	r := CheckExecution(ctx, trace)
	for _, p := range []string{"APPLY", "KV/dedup", "COMMIT", "INV-06"} {
		if f := finding(t, r, p); f.Status != Pass {
			t.Fatal(f)
		}
	}
	h := CheckHistory(ctx, m.SHA, m.History, true, 50000)
	if h.Status != Pass {
		t.Fatal(h)
	}
	if m.History[6].OriginalIndex != m.History[7].OriginalIndex {
		t.Fatal("failed CAS retry lost original index")
	}
	t.Logf("M11_MATRIX conflict/gap/stale/failed-CAS-retry checked by event oracle and history search replay=%s", m.SHA)
}
func TestExecutionRecoveredCheckpointNeedsHistoricalProof(t *testing.T) {
	_, trace := executionFixture(t)
	var state *wal.State
	for _, e := range trace.Events {
		if e.Kind == "persist" && e.State.CommitIndex > 0 {
			copy := *e.State
			state = &copy
			break
		}
	}
	if state == nil {
		t.Fatal("checkpoint fixture")
	}
	first := trace.Events[0]
	first.State = state
	first.Node = "n1"
	first.Kind = "boot"
	first.Sequence = 1
	first.Incarnation = 1
	first.Epoch = 1
	trace.Events = []checktrace.Event{first}
	f := finding(t, CheckExecution(context.Background(), trace), "COMMIT")
	if f.Status != Inconclusive || f.Observed != "recovered checkpoint exceeds observed commit evidence" {
		t.Fatal("checkpoint trusted without proof", f)
	}
}
