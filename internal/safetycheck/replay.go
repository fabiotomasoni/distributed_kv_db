package safetycheck

import (
	"context"
	"encoding/json"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
)

// Replay regenerates state observations from the existing M12 manifest and
// verifies its original trace before labeling evidence complete. Regenerated
// observations are explicitly replay-derived, not historical raw measurements.
func Replay(ctx context.Context, m faultsim.Manifest) (Report, error) {
	e := Evidence{ReplayID: m.SHA}
	used := 0
	_, err := faultsim.ReplayObserved(ctx, m, func(o faultsim.Observation) error {
		raw, err := json.Marshal(o)
		if err != nil {
			return err
		}
		used += len(raw)
		if used > faultsim.MaxEvidence-1024 || len(e.Frames) >= 10000 {
			return faultsim.ErrLimit
		}
		e.Frames = append(e.Frames, o)
		return nil
	})
	e.Complete = err == nil
	return Check(ctx, e), err
}

// ReplayDetailed preserves Replay's original report contract, opting into the
// additive event format only through this explicit diagnostic entry point.
func ReplayDetailed(ctx context.Context, m faultsim.Manifest) (Report, error) {
	evidence := Evidence{ReplayID: m.SHA}
	used := 0
	_, execution, err := faultsim.Execution(ctx, m.Scenario, &m, func(o faultsim.Observation) error {
		raw, e := json.Marshal(o)
		if e != nil {
			return e
		}
		used += len(raw)
		if used > faultsim.MaxEvidence-4096 || len(evidence.Frames) >= 10000 {
			return faultsim.ErrLimit
		}
		evidence.Frames = append(evidence.Frames, o)
		return nil
	})
	evidence.Complete = err == nil
	r := Check(ctx, evidence)
	details := CheckExecution(ctx, execution)
	r.ExecutionEvents = len(execution.Events)
	if err == nil {
		initialEmpty := len(evidence.Frames) > 0
		if initialEmpty {
			for _, n := range evidence.Frames[0].Nodes {
				if n.State.BaseIndex != 0 || n.State.CommitIndex != 0 || len(n.State.Entries) != 0 {
					initialEmpty = false
				}
			}
		}
		history := CheckHistory(ctx, m.SHA, m.History, initialEmpty, 50000)
		r.History = &history
	}
	for _, next := range details.Findings {
		replaced := false
		for i, old := range r.Findings {
			if old.Property == next.Property {
				r.Findings[i] = next
				replaced = true
				break
			}
		}
		if !replaced {
			r.Findings = append(r.Findings, next)
		}
	}
	r.Status = Pass
	if r.History != nil {
		r.Status = r.History.Status
	}
	for _, f := range r.Findings {
		if f.Status == Fail {
			r.Status = Fail
			break
		}
		if f.Status == Inconclusive && r.Status != Fail {
			r.Status = Inconclusive
		}
	}
	return r, err
}
