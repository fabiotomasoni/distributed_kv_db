package faultsim

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
)

// RunNamespace explores ONE explicit survival assignment. There is no implicit
// profile and no claim that a bounded caller enumerates the full byte universe.
func RunNamespace(ctx context.Context, s NSScenario, profile, model string, cut int, choice NSChoice) (NSManifest, error) {
	var m NSManifest
	if ctx == nil {
		return m, ErrInput
	}
	if e := ctx.Err(); e != nil {
		return m, e
	}
	if e := nsValidate(s, profile, model); e != nil {
		return m, e
	}
	v, trace, e := nsBuild(s, cut, choice, model)
	if e != nil {
		return m, e
	}
	im, e := nsCrash(v, choice, profile, model)
	if e != nil {
		return m, e
	}
	checkpoint, _ := json.Marshal(v)
	revision, modified := sourceVersion()
	m = NSManifest{Version: 2, Harness: NSVersion, Common: NSCommon, Profile: profile, Model: model, Runtime: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, SourceRevision: revision, SourceModified: modified, Scenario: s, Case: NSCase{Cut: cut, Checkpoint: checkpoint, Invariants: map[string]bool{"byte_floor_relation": true, "namespace_relation": true, "no_invented_inode": true}, Choice: choice, Image: im, Trace: trace, Result: nsOracle(ctx, s, cut, im)}}
	if !m.Case.Result.P2 && profile == NSProfileB && model == "SystemCrashModel" {
		// Only extra B images are sensitivity counterexamples. A-admissible images
		// keep their common FAIL classification. Never turn either result positive.
		renames := []uint64{}
		for _, p := range v.Pending {
			if p.Op == "rename" {
				renames = append(renames, p.Call)
			}
		}
		// B is additional sensitivity only if every A alternative for the same
		// non-namespace choices passes. A common byte/recovery failure stays FAIL.
		sensitivity := len(renames) > 0 && len(renames) <= 8
		if sensitivity {
			for bits := 0; bits < 1<<len(renames); bits++ {
				c := nsCopyChoice(choice)
				for j, call := range renames {
					c.Namespace[call] = uint8((bits >> j) & 1)
				}
				a, e := nsCrash(v, c, NSProfileA, model)
				if e != nil || !nsOracle(ctx, s, cut, a).P2 {
					sensitivity = false
					break
				}
			}
		}
		if sensitivity && m.Case.Result.Classification == "FAIL" {
			m.Case.Result.Classification = "SENSITIVITY_COUNTEREXAMPLE"
		}
	}
	m.Case.Result.Operational = "prefix_completed"
	if v.Terminal {
		m.Case.Result.Operational = "complete"
	}
	if v.Failed {
		m.Case.Result.Operational = "failure"
	}
	if v.Uncertain && !v.KnownFailure || v.Active != nil {
		m.Case.Result.Operational = "unknown"
	}
	m.Case.Result.PrimitiveError = v.First
	m.Case.Result.Quarantined = v.Quarantined
	m.Case.Result.Uncertain = v.Uncertain || v.Active != nil
	m.Case.Invariants["P2_implies_P1"] = !m.Case.Result.P2 || m.Case.Result.P1
	m.Case.SHA = digest(m.Case)
	m.SHA = digest(m)
	return m, nil
}
func ReplayNamespace(ctx context.Context, m NSManifest) (NSManifest, error) {
	b, e := m.Bytes()
	if e != nil {
		return NSManifest{}, e
	}
	m, e = ReadNamespaceManifest(b)
	if e != nil {
		return NSManifest{}, e
	}
	got, e := RunNamespace(ctx, m.Scenario, m.Profile, m.Model, m.Case.Cut, m.Case.Choice)
	if e != nil {
		return got, e
	}
	for j, t := range got.Case.Trace {
		if e = compareTrace(m.Case.Trace, j, t); e != nil {
			return got, e
		}
	}
	if len(m.Case.Trace) != len(got.Case.Trace) {
		return got, fmt.Errorf("%w at event %d", ErrDivergence, len(got.Case.Trace)+1)
	}
	if digest(got.Case) != digest(m.Case) {
		return got, fmt.Errorf("%w: crash image/oracle", ErrDivergence)
	}
	return got, nil
}
