//go:build darwin

package snapshot

import (
	"context"
	"errors"
	"os"
	"reflect"
	"syscall"
)

// Fault seams are private and used only by bounded synthetic tests. Production
// unlink and fsync are descriptor-relative; no caller path reaches Remove.
type gcExecutionOps struct {
	cut    func(string) error
	remove func(*os.Root, string) error
	sync   func(*os.File) error
}

func (s *gcSession) execute(ctx context.Context, t *gcTicket, ops gcExecutionOps) gcResult {
	// Cached complete result is valid ONLY for the exact registered ticket/session.
	s.admission.Lock()
	s.registry.Lock()
	cached := !s.closed && t != nil && t.owner == s && s.tickets[t] != "" && s.tickets[t] == ticketSeal(t) && t.terminal && t.result.Complete
	s.registry.Unlock()
	if cached {
		r := cloneGCResult(t.result)
		s.admission.Unlock()
		return r
	}
	s.admission.Unlock()
	release, e := s.admit(ctx, t)
	if e != nil {
		return gcResult{Err: e}
	}
	failed := true
	defer func() { release(failed) }()
	r := cloneGCResult(t.result)
	var holds []*gcHandle
	finish := func(e error) gcResult {
		for _, h := range holds {
			e = errors.Join(e, h.close())
		}
		// Record observed residues separately from known/uncertain unlink effects.
		if scan, se := s.scan(ctx); se == nil {
			r.Retained = nil
			for _, f := range scan.Files {
				r.Retained = append(r.Retained, f.Path)
			}
		} else {
			e = errors.Join(e, se)
			r.Uncertain = append(r.Uncertain, "inventory")
		}
		r.Err = e
		r.Complete = e == nil
		t.result = cloneGCResult(r)
		t.terminal = true
		s.registry.Lock()
		if e == nil {
			s.states[t.g] = "retired"
		} else {
			s.states[t.g] = "quarantined"
		}
		s.registry.Unlock()
		failed = e != nil
		return cloneGCResult(r)
	}
	cut := func(stage string) error {
		if ops.cut != nil {
			return ops.cut(stage)
		}
		return nil
	}
	remove := ops.remove
	if remove == nil {
		remove = func(root *os.Root, name string) error { return root.Remove(name) }
	}
	barrier := ops.sync
	if barrier == nil {
		barrier = func(f *os.File) error {
			for {
				e := syscall.Fsync(int(f.Fd()))
				if !errors.Is(e, syscall.EINTR) {
					return e
				}
			}
		}
	}
	expected := map[string]GCFile{}
	for _, f := range t.observation.Files {
		f.KeepReasons = nil
		expected[f.Path] = f
	}
	check := func() error {
		s.registry.Lock()
		valid := s.mutating && !s.closed && !s.poisoned && s.states[t.g] == "retiring"
		for h := range s.refs {
			if h.gen == t.g || h.kind == "writer" || h.kind == "publication" {
				valid = false
			}
		}
		s.registry.Unlock()
		if !valid {
			return errIsolatedGC
		}
		scan, e := s.scan(ctx)
		if e != nil {
			return e
		}
		if len(scan.Files) != len(expected) {
			return errIsolatedGC
		}
		for _, f := range scan.Files {
			want, ok := expected[f.Path]
			if !ok {
				return errIsolatedGC
			}
			f.KeepReasons = nil
			if f.Kind == "generation_directory" {
				f.ModifiedNS = want.ModifiedNS
				f.Size = want.Size
			} // our own checked unlinks change these
			if !reflect.DeepEqual(f, want) {
				return errIsolatedGC
			}
		}
		return nil
	}
	// Real generation-scoped read protections for BOTH retained chains live
	// through every filesystem stage; their handles close before lease release.
	for _, name := range []string{t.a, t.b} {
		h, err := s.pin(name, "recovery")
		if err != nil {
			return finish(err)
		}
		holds = append(holds, h)
	}
	if e = cut("before-unlink"); e != nil {
		return finish(e)
	}
	if e = check(); e != nil {
		return finish(e)
	}
	gen, e := s.root.OpenRoot(t.g)
	if e != nil {
		return finish(e)
	}
	directory, e := gen.Open(".")
	if e != nil {
		return finish(errors.Join(e, gen.Close()))
	}
	// All descriptors close before releasing ownership, including on failure.
	closeHandles := func(e error) error { return errors.Join(e, directory.Close(), gen.Close()) }
	st, e := directory.Stat()
	if e != nil {
		return finish(closeHandles(e))
	}
	d, i := gcIdentity(st)
	wanted := expected[t.g]
	if d != wanted.Device || i != wanted.Inode || !gcPrivate(st, true) {
		return finish(closeHandles(errIsolatedGC))
	}
	for _, name := range []string{"wal", "snapshot"} {
		if e = check(); e != nil {
			return finish(closeHandles(e))
		}
		path := t.g + "/" + name
		if e = cut("before-" + name); e != nil {
			return finish(closeHandles(e))
		}
		// Fault hooks may inject a namespace mutation; revalidate after the hook too.
		if e = check(); e != nil {
			return finish(closeHandles(e))
		}
		r.Actions = append(r.Actions, "unlink:"+path)
		if e = remove(gen, name); e != nil {
			r.Uncertain = append(r.Uncertain, path)
			return finish(closeHandles(e))
		}
		r.Removed = append(r.Removed, path)
		delete(expected, path)
		if e = cut(name + "-unlinked"); e != nil {
			r.Uncertain = append(r.Uncertain, path)
			return finish(closeHandles(e))
		}
		r.Actions = append(r.Actions, "sync:"+t.g)
		if e = barrier(directory); e != nil {
			r.Uncertain = append(r.Uncertain, path)
			return finish(closeHandles(e))
		}
		if e = cut(name + "-synced"); e != nil {
			return finish(closeHandles(e))
		}
	}
	if e = check(); e != nil {
		return finish(closeHandles(e))
	}
	children, e := gcList(gen)
	if e != nil || len(children) != 0 {
		return finish(closeHandles(errors.Join(e, errIsolatedGC)))
	}
	if e = cut("before-rmdir"); e != nil {
		return finish(closeHandles(e))
	}
	if e = check(); e != nil {
		return finish(closeHandles(e))
	}
	r.Actions = append(r.Actions, "rmdir:"+t.g)
	if e = remove(s.root, t.g); e != nil {
		r.Uncertain = append(r.Uncertain, t.g)
		return finish(closeHandles(e))
	}
	r.Removed = append(r.Removed, t.g)
	delete(expected, t.g)
	if e = cut("directory-removed"); e != nil {
		r.Uncertain = append(r.Uncertain, t.g)
		return finish(closeHandles(e))
	}
	if e = closeHandles(nil); e != nil {
		return finish(e)
	}
	rootDir, e := s.root.Open(".")
	if e != nil {
		return finish(e)
	}
	r.Actions = append(r.Actions, "sync:root")
	e = barrier(rootDir)
	e = errors.Join(e, rootDir.Close())
	if e != nil {
		r.Uncertain = append(r.Uncertain, t.g)
		return finish(e)
	}
	if e = cut("root-synced"); e != nil {
		return finish(e)
	}
	if e = check(); e != nil {
		return finish(e)
	}
	return finish(nil)
}
func cloneGCResult(r gcResult) gcResult {
	r.Actions = append([]string(nil), r.Actions...)
	r.Removed = append([]string(nil), r.Removed...)
	r.Retained = append([]string(nil), r.Retained...)
	r.Uncertain = append([]string(nil), r.Uncertain...)
	return r
}
