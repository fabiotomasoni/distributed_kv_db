package faultsim

import (
	"context"
	"fmt"
	"sort"
)

// NSCoverage reports an explicitly bounded witness search. Equivalent images are
// NOT discarded. Byte witnesses do not exhaust the approved byte relation.
type NSCoverage struct {
	Profile, Model                                                     string
	PlannedCuts, CoveredCuts, Generated, Examined, EquivalentDiscarded int
	CandidateAssignments, BudgetOmitted, NotMaterializable, Negative   int
	ByteUniverse                                                       string
	Counts                                                             map[string]int
}

func nsCopyChoice(c NSChoice) NSChoice {
	out := NSChoice{Namespace: map[uint64]uint8{}, Data: map[uint64]NSDataChoice{}, Unknown: map[uint64]bool{}, Written: map[uint64]int{}}
	for k, v := range c.Namespace {
		out.Namespace[k] = v
	}
	for k, v := range c.Data {
		v.Zero = append([]int(nil), v.Zero...)
		out.Data[k] = v
	}
	for k, v := range c.Unknown {
		out.Unknown[k] = v
	}
	for k, v := range c.Written {
		out.Written[k] = v
	}
	return out
}

// WalkNamespace emits complete replay evidence for each examined image. The
// callback controls retention; enumeration does not retain large image sets.
// A positive bound is applied independently to EVERY cut, avoiding starvation.
func WalkNamespace(ctx context.Context, s NSScenario, profile, model string, perCut int, visit func(NSManifest) error) (NSCoverage, error) {
	out := NSCoverage{Profile: profile, Model: model, PlannedCuts: len(s.Events) + 1, Counts: map[string]int{}, ByteUniverse: "not_exhaustive: independent length/prefix/zero-byte relations, sampled witnesses only"}
	if ctx == nil || perCut < 1 || perCut > 64 || visit == nil {
		return out, ErrInput
	}
	if e := nsValidate(s, profile, model); e != nil {
		return out, e
	}
	for cut := 0; cut <= len(s.Events); cut++ {
		if e := ctx.Err(); e != nil {
			return out, e
		}
		base := nsCopyChoice(NSChoice{})
		v, _, e := nsBuild(s, cut, base, model)
		if e != nil {
			return out, e
		}
		choices := []NSChoice{base}
		// Single-axis coverage retains every local namespace alternative, plus a
		// combined all-effects witness. Cartesian combinations beyond these are open.
		all := nsCopyChoice(base)
		for _, p := range v.Pending {
			max := uint8(1)
			if p.Op == "rename" && profile == NSProfileB {
				max = 7
			}
			all.Namespace[p.Call] = max
			if p.Op == "rename" && profile == NSProfileB && p.V == 0 {
				all.Namespace[p.Call] = 5
			}
			for mask := uint8(0); mask <= max; mask++ {
				if p.Op == "rename" && profile == NSProfileB && p.V == 0 && mask&2 != 0 {
					continue
				}
				c := nsCopyChoice(base)
				c.Namespace[p.Call] = mask
				if p.Op == "rename" {
					for _, create := range v.Pending {
						if create.Op == "create" && create.U == p.U {
							c.Namespace[create.Call] = 1
						}
					}
				}
				choices = append(choices, c)
			}
		}
		choices = append(choices, all)
		ids := make([]uint64, 0, len(v.Image.Inodes))
		for id := range v.Image.Inodes {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })
		combined := nsCopyChoice(all)
		for _, id := range ids {
			n := v.Image.Inodes[id]
			floor := v.Synced[id]
			if n.Kind != "file" || floor == len(n.Data) {
				continue
			}
			tail := len(n.Data) - floor
			picks := []NSDataChoice{{Length: floor}, {Length: floor + tail/2}, {Length: len(n.Data), Zero: []int{floor}}, {Length: len(n.Data), Zero: []int{len(n.Data) - 1}}}
			if tail > 2 {
				picks = append(picks, NSDataChoice{Length: len(n.Data), Zero: []int{floor, len(n.Data) - 1}})
			}
			for _, pick := range picks {
				c := nsCopyChoice(all)
				c.Data[id] = pick
				choices = append(choices, c)
			}
			combined.Data[id] = NSDataChoice{Length: floor}
		}
		choices = append(choices, combined)
		// Unknown invocation/results branch independently of survival masks.
		for _, ev := range s.Events[:cut] {
			if ev.Phase != "invoke" {
				continue
			}
			unknown := v.Active != nil && v.Active.Call == ev.Call
			for _, r := range s.Events[:cut] {
				if r.Phase == "result" && r.Call == ev.Call && r.Result == "unknown" {
					unknown = true
				}
			}
			if !unknown {
				continue
			}
			c := nsCopyChoice(all)
			c.Unknown[ev.Call] = true
			choices = append(choices, c)
			if ev.Op == "write" {
				for _, length := range []int{0, len(ev.Data) / 2} {
					c := nsCopyChoice(all)
					c.Written[ev.Call] = length
					choices = append(choices, c)
				}
			}
		}
		out.CandidateAssignments += len(choices)
		limit := len(choices)
		if limit > perCut {
			out.BudgetOmitted += limit - perCut
			limit = perCut
		}
		for _, choice := range choices[:limit] {
			m, e := RunNamespace(ctx, s, profile, model, cut, choice)
			if e != nil {
				return out, fmt.Errorf("cut %d: %w", cut, e)
			}
			out.Generated++
			out.Examined++
			r := m.Case.Result
			out.Counts[r.Classification]++
			if !r.P2 {
				out.Negative++
			}
			if r.Materialization == "not_materializable_with_allowed_primitives" {
				out.NotMaterializable++
			}
			if e = visit(m); e != nil {
				return out, e
			}
		}
		out.CoveredCuts++
	}
	return out, nil
}
