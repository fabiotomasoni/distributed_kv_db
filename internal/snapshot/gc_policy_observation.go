//go:build darwin

package snapshot

import (
	"context"
	"errors"
	"os"
	"reflect"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
)

// GCRetentionObservation reports H.1 mathematical evidence on unchanged bytes,
// never eligibility, a reference census, ownership, a lease or deletion paths.
type GCRetentionObservation struct {
	Active, Archive string
	Covered         []string
	Blockers        []string
}

func ObserveGCRetention(ctx context.Context, c config.Config, plan GCPlan) (out GCRetentionObservation, err error) {
	if ctx == nil || plan.Observation == "" || gcPlanDigest(plan) != plan.Observation {
		return out, ErrGCObservation
	}
	fresh, e := RevalidateGC(ctx, plan.Root, c, plan.References, plan)
	if e != nil {
		return out, e
	}
	for _, b := range fresh.Blockers {
		switch b {
		case "retention_policy_not_defined", "execution_ownership_and_pins_not_verified", "reference_inventory_unknown":
		default:
			out.Blockers = append(out.Blockers, b)
		}
	}
	for _, f := range fresh.Files {
		if f.Path == "CURRENT.tmp" {
			out.Blockers = append(out.Blockers, "unpublished_intent_preserve")
		}
	}
	if len(out.Blockers) != 0 {
		return out, nil
	}
	root, e := os.OpenRoot(fresh.Root)
	if e != nil {
		return out, e
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	bound, e := root.Stat(".")
	if e != nil {
		return out, e
	}
	dev, ino := gcIdentity(bound)
	if dev != fresh.RootDevice || ino != fresh.RootInode {
		return out, ErrGCObservation
	}
	scan, e := gcInventory(ctx, root)
	if e != nil || !reflect.DeepEqual(fresh.Files, bareGCFiles(fresh, scan.Files)) {
		return out, ErrGCObservation
	}
	out.Active = fresh.ObservedGeneration
	activeN, _, _ := gcNumber(out.Active)
	var highest uint64
	for _, g := range fresh.Generations {
		if g.Name == out.Active {
			continue
		}
		if g.Valid && !g.Staging && g.Number < activeN && gcCovered(ctx, c, scan, g.Name, out.Active) == nil {
			out.Covered = append(out.Covered, g.Name)
			if g.Number > highest {
				highest = g.Number
				out.Archive = g.Name
			}
		} else {
			out.Blockers = append(out.Blockers, "coverage_unproved_preserve:"+g.Name)
		}
	}
	if out.Archive == "" {
		out.Blockers = append(out.Blockers, "no_qualified_archive_no_cleanup")
	}
	// This inventory is optimistic, not exclusion: detect changes across replay.
	after, e := gcInventory(ctx, root)
	if e != nil || !reflect.DeepEqual(scan, after) {
		return GCRetentionObservation{}, ErrGCObservation
	}
	named, e := os.Lstat(fresh.Root)
	if e != nil || !os.SameFile(bound, named) {
		return GCRetentionObservation{}, ErrGCObservation
	}
	return out, nil
}
