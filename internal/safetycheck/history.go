package safetycheck

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// HistoryResult is an independent bounded search. It does not sort by Raft
// indices to assume linearizability, and never uses production session state.
type HistoryResult struct {
	Status                  Status
	ReplayID, Reason        string
	Witness, Counterexample []int
	Explored                int
}
type logicalOperation struct {
	invoke, end uint64
	entry       storageformat.LogEntry
	required    bool
	responses   []checktrace.Result
	attempts    []int
}

func cloneReference(r *reference) *reference {
	kv, err := statemachine.FromState(r.kv.CopyState())
	if err != nil {
		panic(err)
	}
	next := &reference{kv: kv, sessions: map[string]referenceSession{}}
	for k, v := range r.sessions {
		next.sessions[k] = v
	}
	return next
}

// CheckHistory requires an independently established empty initial state. A
// partial history cannot establish it by merely asserting snapshot equality.
// maxSearch is a deterministic state budget; context supplies the wall bound.
func CheckHistory(ctx context.Context, id string, history []faultsim.Attempt, emptyVerified bool, maxSearch int) HistoryResult {
	result := HistoryResult{Status: Inconclusive, ReplayID: id}
	if ctx == nil || ctx.Err() != nil || id == "" || !emptyVerified || len(history) == 0 || len(history) > 128 || maxSearch < 1 || maxSearch > 100000 {
		result.Reason = "missing verified initial state, bounded history or budget"
		return result
	}
	ops := []logicalOperation{}
	groups := map[string]int{}
	type origin struct {
		key     string
		attempt int
	}
	origins := map[uint64]origin{}
	var horizon uint64
	ids := map[int]bool{}
	for _, a := range history {
		if a.Return > horizon {
			horizon = a.Return
		}
		if a.Invoke > horizon {
			horizon = a.Invoke
		}
	}
	for _, a := range history {
		if a.ID < 1 || ids[a.ID] || a.Return < a.Invoke || (a.Outcome != "completed" && a.Outcome != "unknown" && a.Outcome != "not_admitted") {
			result.Reason = "invalid/incomplete attempt identity, interval or outcome"
			return result
		}
		ids[a.ID] = true
		if a.Outcome == "not_admitted" {
			continue
		}
		index := a.Index
		if a.Outcome == "completed" {
			if a.OriginalIndex == 0 || a.Index < a.OriginalIndex {
				result.Status = Fail
				result.Counterexample = []int{a.ID}
				result.Reason = "original index exceeds admitted slot or is absent"
				return result
			}
			index = a.OriginalIndex
		}
		if index == 0 || a.Term == 0 {
			result.Reason = "unknown attempt lacks admitted entry identity"
			return result
		}
		var command any
		if json.Unmarshal(a.Command, &command) != nil {
			result.Reason = "invalid command"
			return result
		}
		raw, err := json.Marshal(map[string]any{"index": fmt.Sprint(index), "term": fmt.Sprint(a.Term), "kind": a.Kind, "command": command})
		if err != nil || storageformat.ValidateEntry(raw) != nil {
			result.Reason = "unsupported command"
			return result
		}
		entry := storageformat.LogEntry{Index: index, Term: a.Term, Raw: raw}
		var c struct {
			Client   string `json:"client_id"`
			Sequence uint64 `json:"sequence"`
		}
		_ = json.Unmarshal(a.Command, &c)
		digest, err := storageformat.CommandDigest(raw)
		if err != nil {
			result.Reason = "missing canonical command digest"
			return result
		}
		identity := fmt.Sprintf("%s/%d/%x", c.Client, c.Sequence, digest)
		stable := a.Outcome == "completed" && (a.Code == "OK" || a.Code == "COMPARE_FAILED" || a.Code == "RESOURCE_LIMIT")
		key := identity
		if a.Kind == "read" || (a.Outcome == "completed" && !stable) {
			key = fmt.Sprintf("attempt/%d", a.ID)
		}
		position, known := groups[key]
		if !known {
			end := horizon
			if a.Outcome == "completed" {
				end = a.Return
			}
			position = len(ops)
			groups[key] = position
			ops = append(ops, logicalOperation{invoke: a.Invoke, end: end, entry: entry})
		}
		op := &ops[position]
		op.attempts = append(op.attempts, a.ID)
		if a.Invoke < op.invoke {
			op.invoke = a.Invoke
		}
		if a.Outcome == "completed" {
			if !op.required || a.Return < op.end {
				op.end = a.Return
			}
			op.required = true
			op.entry = entry // stable result points to the original logical mutation slot.
			response := checktrace.Result{Original: a.OriginalIndex, Value: statemachine.Result{Code: statemachine.Code(a.Code), Value: a.Value, Exists: a.Exists, Applied: a.Applied, Deleted: a.Deleted}}
			op.responses = append(op.responses, response)
			if old, exists := origins[a.OriginalIndex]; exists && old.key != key {
				result.Status = Fail
				result.Counterexample = append([]int{old.attempt}, op.attempts...)
				result.Reason = "distinct logical operations claim one original Raft slot"
				return result
			}
			if _, exists := origins[a.OriginalIndex]; !exists {
				origins[a.OriginalIndex] = origin{key, a.ID}
			}
		}
	}
	if len(ops) == 0 {
		result.Reason = "no admitted operations"
		return result
	}
	if len(ops) > 12 {
		result.Reason = "more than twelve logical operations"
		return result
	}
	sort.SliceStable(ops, func(i, j int) bool {
		if ops[i].invoke == ops[j].invoke {
			return ops[i].attempts[0] < ops[j].attempts[0]
		}
		return ops[i].invoke < ops[j].invoke
	})
	limitReached := false
	var search func(*reference, uint16, []int) ([]int, bool)
	all := uint16(1<<len(ops)) - 1
	search = func(state *reference, done uint16, order []int) ([]int, bool) {
		result.Explored++
		if result.Explored > maxSearch || ctx.Err() != nil {
			limitReached = true
			return nil, false
		}
		if done == all {
			return append([]int(nil), order...), true
		}
		for i, op := range ops {
			bit := uint16(1 << i)
			if done&bit != 0 {
				continue
			}
			// Unknown may be omitted, never assumed to have failed. Omitting it removes
			// its ordering edges; including it still has to match the complete model.
			if !op.required {
				if witness, ok := search(state, done|bit, order); ok {
					return witness, true
				}
			}
			ready := true
			for j, prior := range ops {
				if i != j && done&uint16(1<<j) == 0 && prior.end < op.invoke {
					ready = false
					break
				}
			}
			if !ready {
				continue
			}
			next := cloneReference(state)
			got, err := next.apply(op.entry)
			if err != nil {
				continue
			}
			valid := true
			for _, response := range op.responses {
				if !equalResult(got, response) {
					valid = false
					break
				}
			}
			if !valid {
				continue
			}
			if witness, ok := search(next, done|bit, append(order, op.attempts[0])); ok {
				return witness, true
			}
		}
		return nil, false
	}
	witness, ok := search(newReference(), 0, nil)
	if ok {
		result.Status = Pass
		result.Witness = witness
		return result
	}
	if limitReached {
		result.Reason = "search/context budget exhausted"
		return result
	}
	result.Status = Fail
	result.Reason = "no legal order respects real time, original responses and session semantics"
	for _, op := range ops {
		result.Counterexample = append(result.Counterexample, op.attempts...)
	}
	sort.Ints(result.Counterexample)
	return result
}
func equalResult(a, b checktrace.Result) bool {
	// nil and empty result bytes represent the same zero-length GET value; Exists
	// and Code retain the distinction between absence and a present empty value.
	return a.Original == b.Original && a.Value.Code == b.Value.Code && a.Value.Applied == b.Value.Applied && a.Value.Deleted == b.Value.Deleted && a.Value.Exists == b.Value.Exists && string(a.Value.Value) == string(b.Value.Value)
}

// ReduceHistory removes attempts only when the SAME checker still proves FAIL.
// It shares the caller's deadline; inconclusive candidates are never retained.
func ReduceHistory(ctx context.Context, id string, h []faultsim.Attempt, emptyVerified bool, maxSearch int) HistoryResult {
	result := CheckHistory(ctx, id, h, emptyVerified, maxSearch)
	if result.Status != Fail {
		return result
	}
	current := append([]faultsim.Attempt(nil), h...)
	for i := 0; i < len(current) && ctx.Err() == nil; {
		candidate := append(append([]faultsim.Attempt(nil), current[:i]...), current[i+1:]...)
		checked := CheckHistory(ctx, id, candidate, emptyVerified, maxSearch)
		if checked.Status == Fail {
			current = candidate
			result = checked
		} else {
			i++
		}
	}
	result.Counterexample = nil
	for _, a := range current {
		result.Counterexample = append(result.Counterexample, a.ID)
	}
	return result
}
