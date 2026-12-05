//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"sync"
	"syscall"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var errIsolatedGC = errors.New("snapshot: isolated GC refused")

// The original isolated constructor mints ONLY a fresh synthetic sandbox.
// OP-M13 adds a separate ManagedMaintenance entry accepting an Admin capability
// with verified creation provenance, cluster exclusion and all three existing
// node locks. No executor constructor accepts an arbitrary caller path.
// Its seed callback is a trusted, synchronous test fixture builder; after it
// returns, all cooperative users must use the session registry/admission lock.
// Hostile/untracked same-UID filesystem mutation is outside this approved scope.
type gcSandbox struct {
	path string
	cfg  config.Config
}

func newGCSandbox(c config.Config, seed func(string) error) (*gcSandbox, error) {
	if !c.Valid() || !c.Sessions() || seed == nil {
		return nil, errIsolatedGC
	}
	path, e := os.MkdirTemp("", "quorumkv-gc-isolated-")
	if e != nil {
		return nil, e
	}
	box := &gcSandbox{path, c}
	if e = seed(path); e != nil {
		return box, e
	} // preserve evidence even on failure
	return box, nil
}

type gcSession struct {
	budget                     int64      // test-only simulated cap; zero uses the existing physical logical cap
	admission                  sync.Mutex // root mutations/Close; never acquired from registry
	registry                   sync.Mutex
	box                        *gcSandbox
	root                       *os.Root
	lock                       *storagefs.Lock
	bound                      os.FileInfo
	states                     map[string]string
	refs                       map[*gcHandle]bool
	epoch                      uint64
	closed, poisoned, mutating bool
	tickets                    map[*gcTicket]string // identity, not caller-editable hashes
}
type gcTicket struct {
	owner       *gcSession
	observation GCPlan
	epoch       uint64
	a, b, g     string
	result      gcResult
	terminal    bool
}
type gcResult struct {
	Removed, Retained, Uncertain, Actions []string
	Complete                              bool
	Err                                   error
}
type gcHandle struct {
	syncWriter func(*os.File) error // finite fault/barrier seam for isolated tests
	session    *gcSession
	gen, kind  string
	file       *os.File
	directory  *os.Root
	once       sync.Once
	err        error
}

func (b *gcSandbox) open(ctx context.Context) (_ *gcSession, err error) {
	if b == nil || ctx == nil || ctx.Err() != nil {
		return nil, errIsolatedGC
	}
	// Before flock/create, require an existing exact regular LOCK and root identity.
	path, e := gcRoot(b.path)
	if e != nil {
		return nil, e
	}
	volume, e := storagefs.Inspect(path)
	if e != nil || volume.Filesystem != "apfs" {
		return nil, errIsolatedGC
	}
	root, e := os.OpenRoot(path)
	if e != nil {
		return nil, e
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, root.Close())
		}
	}()
	bound, e := root.Stat(".")
	if e != nil {
		return nil, e
	}
	if _, _, e = gcRead(root, "LOCK", storageformat.MaxManifest); e != nil {
		return nil, e
	}
	lock, e := storagefs.Acquire(path)
	if e != nil {
		return nil, e
	}
	s := &gcSession{box: b, root: root, lock: lock, bound: bound, states: map[string]string{}, refs: map[*gcHandle]bool{}, epoch: 1, tickets: map[*gcTicket]string{}}
	defer func() {
		if err != nil {
			err = errors.Join(err, lock.Close())
		}
	}()
	scan, e := s.scan(ctx)
	if e != nil {
		return nil, e
	}
	for _, f := range scan.Files {
		if f.Kind == "generation_directory" {
			s.states[f.Path] = "live"
		}
	}
	return s, nil
}
func (s *gcSession) checkRoot() error {
	named, e := os.Lstat(s.box.path)
	if e != nil || !gcPrivate(named, true) || !os.SameFile(named, s.bound) {
		return errIsolatedGC
	}
	bound, e := s.root.Stat(".")
	if e != nil || !os.SameFile(bound, s.bound) {
		return errIsolatedGC
	}
	return nil
}
func (s *gcSession) scan(ctx context.Context) (gcScan, error) {
	if ctx == nil || ctx.Err() != nil {
		return gcScan{}, errIsolatedGC
	}
	if e := s.checkRoot(); e != nil {
		return gcScan{}, e
	}
	scan, e := gcInventory(ctx, s.root)
	if e != nil {
		return scan, e
	}
	dev, _ := gcIdentity(s.bound)
	for _, f := range scan.Files {
		if f.Device != dev {
			return scan, errIsolatedGC
		}
	}
	return scan, nil
}
func (s *gcSession) close() error {
	s.admission.Lock()
	defer s.admission.Unlock()
	s.registry.Lock()
	defer s.registry.Unlock()
	if s.closed {
		return nil
	}
	if len(s.refs) != 0 {
		return errIsolatedGC
	} // never release LOCK under live work
	s.closed = true
	s.epoch++
	return errors.Join(s.root.Close(), s.lock.Close())
}

// A handle owns the actual descriptor from before use until checked Close.
// A transfer driver keeps this handle across cancellation/ACK loss/retries and
// calls close only after its last worker/response handler has joined.
func (s *gcSession) pin(gen, kind string) (*gcHandle, error) {
	s.registry.Lock()
	defer s.registry.Unlock()
	if s.closed || s.poisoned || s.states[gen] != "live" || s.mutating && (kind == "writer" || kind == "publication") {
		return nil, errIsolatedGC
	}
	switch kind {
	case "reader", "install_snapshot", "recovery", "writer", "publication":
	default:
		return nil, errIsolatedGC
	}
	h := &gcHandle{session: s, gen: gen, kind: kind}
	s.refs[h] = true
	s.epoch++ // pin BEFORE opening any source
	fail := func(e error) (*gcHandle, error) {
		var ce error
		if h.file != nil {
			ce = h.file.Close()
		}
		if h.directory != nil {
			ce = errors.Join(ce, h.directory.Close())
		}
		if ce == nil {
			delete(s.refs, h)
		} else {
			s.poisoned = true
			s.states[gen] = "quarantined"
		}
		return nil, errors.Join(e, ce)
	}
	if e := s.checkRoot(); e != nil {
		return fail(e)
	}
	info, e := s.root.Lstat(gen)
	if e != nil || !gcPrivate(info, true) {
		return fail(errIsolatedGC)
	}
	h.directory, e = s.root.OpenRoot(gen)
	if e != nil {
		return fail(e)
	}
	st, e := h.directory.Stat(".")
	if e != nil || !os.SameFile(info, st) {
		return fail(errIsolatedGC)
	}
	name := "snapshot"
	flags := os.O_RDONLY
	if kind == "writer" {
		name = "wal"
		flags = os.O_RDWR
	}
	f, _, e := gcRead(h.directory, name, wal.MaxWALBytes)
	if e != nil {
		return fail(e)
	}
	h.file, e = h.directory.OpenFile(name, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return fail(e)
	}
	st, e = h.file.Stat()
	if e != nil {
		return fail(e)
	}
	d, i := gcIdentity(st)
	if d != f.Device || i != f.Inode {
		return fail(errIsolatedGC)
	}
	return h, nil
}
func (h *gcHandle) close() error {
	h.once.Do(func() {
		// Call only after actual users stop; ambiguous Sync/Close poisons admission.
		if h.kind == "writer" {
			if h.syncWriter != nil {
				h.err = h.syncWriter(h.file)
			} else {
				h.err = h.file.Sync()
			}
		}
		h.err = errors.Join(h.err, h.file.Close(), h.directory.Close())
		s := h.session
		s.registry.Lock()
		defer s.registry.Unlock()
		s.epoch++
		if h.err != nil {
			s.states[h.gen] = "quarantined"
			s.poisoned = true
		} else {
			delete(s.refs, h)
		}
	})
	return h.err
}

func gcCovered(ctx context.Context, c config.Config, scan gcScan, g, a string) error {
	decode := func(n string) (storageformat.Snapshot, wal.State, error) {
		image, e := storageformat.DecodeSnapshot(scan.Data[n+"/snapshot"])
		if e != nil {
			return image, wal.State{}, e
		}
		r, e := wal.Replay(bytes.NewReader(scan.Data[n+"/wal"]), image.Index, image.Term)
		if e != nil || r.TailBytes != 0 {
			return image, r.State, errIsolatedGC
		}
		return image, r.State, nil
	}
	ai, as, e := decode(a)
	if e != nil {
		return e
	}
	_, gs, e := decode(g)
	if e != nil {
		return e
	}
	if gs.BaseIndex > ai.Index || ai.Index > gs.CommitIndex || gs.CommitIndex > as.CommitIndex || gs.LastIndex() > as.LastIndex() || as.HardState.Term < gs.HardState.Term {
		return errIsolatedGC
	}
	if as.HardState.Term == gs.HardState.Term && gs.HardState.Vote != "" && as.HardState.Vote != gs.HardState.Vote {
		return errIsolatedGC
	}
	term := gs.BaseTerm
	if ai.Index > gs.BaseIndex {
		term = gs.Entries[ai.Index-gs.BaseIndex-1].Term
	}
	if term != ai.Term {
		return errIsolatedGC
	}
	for offset := ai.Index - gs.BaseIndex; offset < uint64(len(gs.Entries)); offset++ {
		old := gs.Entries[offset]
		now := as.Entries[old.Index-as.BaseIndex-1]
		if old.Index != now.Index || old.Term != now.Term || !bytes.Equal(old.Raw, now.Raw) {
			return errIsolatedGC
		}
	}
	candidate, e := PrepareCompaction(ctx, c, scan.Data[g+"/snapshot"], gs, ai.Index)
	if e != nil {
		return e
	}
	raw, e := storageformat.EncodeSnapshot(candidate)
	if e != nil || !bytes.Equal(raw, scan.Data[a+"/snapshot"]) {
		return errIsolatedGC
	}
	return nil
}

// plan implements the accepted policy, leaving the historical H observation API
// non-authorizing. Tickets are registered object capabilities scoped to s.
func (s *gcSession) plan(ctx context.Context) (*gcTicket, error) {
	s.admission.Lock()
	defer s.admission.Unlock()
	s.registry.Lock()
	if s.closed || s.poisoned {
		s.registry.Unlock()
		return nil, errIsolatedGC
	}
	epoch := s.epoch
	refs := GCReferences{Known: true, Epoch: fmt.Sprint(epoch)}
	for h := range s.refs {
		if h.kind == "writer" || h.kind == "publication" {
			s.registry.Unlock()
			return nil, errIsolatedGC
		}
		refs.Items = append(refs.Items, GCReference{h.kind, h.gen, fmt.Sprintf("%p", h)})
	}
	s.registry.Unlock()
	p, e := InspectGC(ctx, s.box.path, s.box.cfg, refs)
	if e != nil {
		return nil, e
	}
	for _, b := range p.Blockers {
		if b != "retention_policy_not_defined" && b != "execution_ownership_and_pins_not_verified" {
			return nil, fmt.Errorf("%w: %s", errIsolatedGC, b)
		}
	}
	scan, e := s.scan(ctx)
	if e != nil {
		return nil, e
	}
	if !reflect.DeepEqual(p.Files, bareGCFiles(p, scan.Files)) {
		return nil, errIsolatedGC
	}
	limit := s.budget
	if limit == 0 {
		limit = wal.MaxDirectoryBytes
	}
	if !gcBudget(scan, 0, limit) {
		return nil, wal.ErrLimit
	}
	if _, exists := scan.Data["CURRENT.tmp"]; exists {
		return nil, errIsolatedGC
	}
	if len(p.Generations) > 3 {
		return nil, errIsolatedGC
	}
	currentN, _, _ := gcNumber(p.ObservedGeneration)
	var qualified []GCGeneration
	protected := map[string]bool{p.ObservedGeneration: true}
	for _, f := range p.Files {
		if f.Kind == "control" {
			protected[f.Path] = true
		}
	}
	for _, ref := range refs.Items {
		protected[ref.Generation] = true
	}
	for _, g := range p.Generations {
		if !g.Valid || g.Staging {
			return nil, errIsolatedGC
		}
		if g.Name == p.ObservedGeneration {
			continue
		}
		if g.Number >= currentN || gcCovered(ctx, s.box.cfg, scan, g.Name, p.ObservedGeneration) != nil {
			protected[g.Name] = true
			continue
		}
		qualified = append(qualified, g)
	}
	if len(qualified) == 0 {
		return nil, errIsolatedGC
	}
	sort.Slice(qualified, func(i, j int) bool { return qualified[i].Number > qualified[j].Number })
	b := qualified[0].Name
	protected[b] = true
	g := ""
	for _, q := range qualified[1:] {
		if !protected[q.Name] {
			g = q.Name
			break
		}
	}
	if g == "" {
		return nil, errIsolatedGC
	}
	t := &gcTicket{owner: s, observation: p, epoch: epoch, a: p.ObservedGeneration, b: b, g: g}
	for _, f := range p.Files {
		if f.Path != g && f.Path != g+"/wal" && f.Path != g+"/snapshot" {
			t.result.Retained = append(t.result.Retained, f.Path)
		}
	}
	s.registry.Lock()
	defer s.registry.Unlock()
	if s.epoch != epoch || s.closed || s.poisoned {
		return nil, errIsolatedGC
	}
	s.tickets[t] = ticketSeal(t)
	return t, nil
}

// Copy inventory observation reasons onto raw fresh file identities for equality.
func bareGCFiles(p GCPlan, fs []GCFile) []GCFile {
	out := append([]GCFile(nil), fs...)
	for i := range out {
		for _, old := range p.Files {
			if out[i].Path == old.Path {
				out[i].KeepReasons = old.KeepReasons
			}
		}
	}
	return out
}

// admit returns an exclusive root mutation lease. Gate 1 may release this
// without filesystem mutation; Gate 2 must hold it through terminal outcome.
func (s *gcSession) admit(ctx context.Context, t *gcTicket) (func(bool), error) {
	s.admission.Lock()
	fail := func(e error) (func(bool), error) { s.admission.Unlock(); return nil, e }
	s.registry.Lock()
	valid := !s.closed && !s.poisoned && t != nil && t.owner == s && s.tickets[t] != "" && s.tickets[t] == ticketSeal(t) && !t.terminal && t.epoch == s.epoch && s.states[t.g] == "live"
	if valid {
		for h := range s.refs {
			if h.gen == t.g || h.kind == "writer" || h.kind == "publication" {
				valid = false
			}
		}
	}
	s.registry.Unlock()
	if !valid {
		return fail(errIsolatedGC)
	}
	fresh, e := RevalidateGC(ctx, s.box.path, s.box.cfg, t.observation.References, t.observation)
	if e != nil || fresh.ObservedGeneration != t.a {
		return fail(errIsolatedGC)
	}
	if _, e = s.scan(ctx); e != nil {
		return fail(e)
	}
	s.registry.Lock()
	if s.epoch != t.epoch || s.closed || s.poisoned {
		s.registry.Unlock()
		return fail(errIsolatedGC)
	}
	s.states[t.g] = "retiring"
	s.mutating = true
	s.epoch++
	s.registry.Unlock()
	return func(quarantine bool) {
		s.registry.Lock()
		s.mutating = false
		if quarantine {
			s.states[t.g] = "quarantined"
			s.poisoned = true
		} else if s.states[t.g] == "retiring" {
			s.states[t.g] = "live"
		}
		s.registry.Unlock()
		s.admission.Unlock()
	}, nil
}

func ticketSeal(t *gcTicket) string {
	return fmt.Sprintf("%s/%s/%s/%s/%d", gcPlanDigest(t.observation), t.a, t.b, t.g, t.epoch)
}

// All cooperative namespace/WAL changes use root admission and invalidate plans.
// No caller in the ordinary service is connected to this isolated coordinator.
func (s *gcSession) mutate(fn func(*os.Root) error) error {
	s.admission.Lock()
	defer s.admission.Unlock()
	s.registry.Lock()
	if s.closed || s.poisoned || len(s.refs) != 0 {
		s.registry.Unlock()
		return errIsolatedGC
	}
	s.epoch++
	s.registry.Unlock()
	return fn(s.root)
}

// Count all retained/staging/control bytes plus the unchanged control reserve.
// Simulated limits only tighten the approved cap, never authorize eviction.
func gcBudget(scan gcScan, additional, limit int64) bool {
	if limit < 0 || limit > wal.MaxDirectoryBytes || additional < 0 || additional > limit {
		return false
	}
	used := additional
	for _, f := range scan.Files {
		if f.Kind != "generation_directory" {
			if f.Size < 0 || f.Size > limit-used {
				return false
			}
			used += f.Size
		}
	}
	return wal.ControlReserve <= limit-used
}
