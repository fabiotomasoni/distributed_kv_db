//go:build darwin

package snapshot

import (
	"context"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"os"
	"reflect"
	"syscall"
)

type OfflineResultForTesting struct {
	Complete, Validated, Quarantined      bool
	Actions, Removed, Retained, Uncertain []string
	Err                                   error
}
type OfflineExecutionFaultsForTesting struct {
	Cut               func(string) error // named H.1 cutpoints; trusted finite test callbacks only
	UnlinkAt          int
	UnlinkError       error
	UnlinkAfterEffect bool
	SyncAt            int
	SyncError         error
}

func offlineResult(r gcResult) OfflineResultForTesting {
	return OfflineResultForTesting{Complete: r.Complete, Actions: append([]string(nil), r.Actions...), Removed: append([]string(nil), r.Removed...), Retained: append([]string(nil), r.Retained...), Uncertain: append([]string(nil), r.Uncertain...), Err: r.Err}
}
func cloneOfflineResult(r OfflineResultForTesting) OfflineResultForTesting {
	r.Actions = append([]string(nil), r.Actions...)
	r.Removed = append([]string(nil), r.Removed...)
	r.Retained = append([]string(nil), r.Retained...)
	r.Uncertain = append([]string(nil), r.Uncertain...)
	return r
}

// ExecuteForTesting is the explicit request, never called by Preview/Close,
// runtime or a CLI. It mints a normal H.1 registered ticket only after proving
// the current owned session and all three roots unchanged. No deletion loop is
// duplicated here: the existing H.1 executor performs the only unlinks.
func (s *OfflineSessionForTesting) ExecuteForTesting(ctx context.Context, p OfflinePreviewForTesting, fault OfflineExecutionFaultsForTesting) OfflineResultForTesting {
	h := s.h
	h.mu.Lock()
	defer h.mu.Unlock()
	deny := func(e error) OfflineResultForTesting { return OfflineResultForTesting{Err: e} }
	if !h.minted() || h.active != s || h.failed || s.closed || s.preview == nil || !reflect.DeepEqual(*s.preview, p) {
		return deny(errIsolatedGC)
	}
	if s.executed {
		if s.result.Complete && s.result.Validated {
			return cloneOfflineResult(s.result)
		}
		return deny(errIsolatedGC)
	}
	if e := s.check(ctx, false); e != nil {
		h.failed = true
		s.result.Err = e
		return deny(e)
	}
	if e := h.cut("prepare.plan"); e != nil {
		h.failed = true
		s.result.Err = e
		return deny(e)
	}
	t, e := s.engine.plan(ctx)
	if e != nil {
		h.failed = true
		s.result.Err = e
		return deny(e)
	}
	if t.a != p.Active || t.b != p.Archive || t.g != p.Candidate || t.observation.Observation != p.Observation {
		s.engine.registry.Lock()
		delete(s.engine.tickets, t)
		s.engine.registry.Unlock()
		return deny(errIsolatedGC)
	}
	s.executed = true
	fail := func(r OfflineResultForTesting) OfflineResultForTesting {
		h.failed = true
		r.Complete = false
		r.Validated = false
		r.Quarantined = true
		s.engine.registry.Lock()
		s.engine.poisoned = true
		s.engine.states[t.g] = "quarantined"
		s.engine.registry.Unlock()
		s.result = cloneOfflineResult(r)
		return cloneOfflineResult(r)
	}
	if e = h.cut("session.execute"); e != nil {
		return fail(deny(e))
	}
	ops := gcExecutionOps{cut: func(stage string) error {
		if fault.Cut != nil {
			if e := fault.Cut(stage); e != nil {
				return e
			}
		}
		// Other roots remain entirely protected at EVERY executor cutpoint; actual
		// target identities and zero-ref/retiring admission are enforced by H.1.
		for i, b := range h.roots {
			if e := h.rootCheck(i); e != nil {
				return e
			}
			if i == s.target {
				continue
			}
			scan, e := offlineScan(ctx, b)
			if e != nil || !reflect.DeepEqual(scan, s.scan[i]) {
				return errors.Join(errIsolatedGC, e)
			}
		}
		return nil
	}}
	if fault.UnlinkError != nil {
		calls := 0
		ops.remove = func(root *os.Root, name string) error {
			calls++
			if calls == fault.UnlinkAt {
				if fault.UnlinkAfterEffect {
					if e := root.Remove(name); e != nil {
						return e
					}
				}
				return fault.UnlinkError
			}
			return root.Remove(name)
		}
	}
	if fault.SyncError != nil {
		calls := 0
		ops.sync = func(f *os.File) error {
			calls++
			if calls == fault.SyncAt {
				return fault.SyncError
			}
			for {
				e := syscall.Fsync(int(f.Fd()))
				if !errors.Is(e, syscall.EINTR) {
					return e
				}
			}
		}
	}
	result := offlineResult(s.engine.execute(ctx, t, ops))
	if result.Err != nil || !result.Complete {
		return fail(result)
	}
	if e = h.cut("final.validate"); e == nil {
		e = s.check(ctx, true)
	}
	if e == nil {
		e = s.diagnose(ctx)
	}
	if e != nil {
		result.Err = e
		return fail(result)
	}
	result.Validated = true
	s.valid = true
	s.result = cloneOfflineResult(result)
	return cloneOfflineResult(result)
}

// LimitAtCurrentUsageForTesting exercises exact quota arithmetic without filling
// the disk. It only reduces the existing cap around the owned inventory.
func (s *OfflineSessionForTesting) LimitAtCurrentUsageForTesting(delta int64) error {
	h := s.h
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != s || s.closed || s.executed || delta < -1 || delta > 1 {
		return errIsolatedGC
	}
	var used int64
	for _, f := range s.scan[s.target].Files {
		if f.Kind != "generation_directory" {
			used += f.Size
		}
	}
	limit := used + wal.ControlReserve + delta
	if limit <= 0 || limit > 32*1024*1024 {
		return errIsolatedGC
	}
	s.engine.budget = limit
	return nil
}
