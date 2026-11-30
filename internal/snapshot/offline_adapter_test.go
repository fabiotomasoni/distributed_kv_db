//go:build darwin

// This adapter and its exported bridge exist ONLY in snapshot's test binary.
// External integration tests can use real node lifecycles without introducing
// snapshot -> node -> raft -> snapshot production import cycles or a runtime API.
package snapshot

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"
	"syscall"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/committed"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type OfflineNodeForTesting interface {
	Shutdown(context.Context) error
	Done() <-chan struct{}
	Recovered() wal.State
}
type OfflineHarnessForTesting struct {
	mu                               sync.Mutex
	self                             *OfflineHarnessForTesting
	cfg                              [3]config.Config
	roots                            [3]*gcSandbox
	bound                            [3]os.FileInfo
	lockIdentity                     [3]GCFile
	nodes                            [3]OfflineNodeForTesting
	launched, stopped                [3]bool
	stopState                        [3]wal.State
	order                            []int
	users                            map[*offlineUser]bool
	active                           *OfflineSessionForTesting
	failed, finished, restartAllowed bool
	nonce                            string
	// Trusted finite, non-reentrant fault seams; no ordinary node reads these.
	Cut func(string) error
}
type offlineUser struct {
	h    *OfflineHarnessForTesting
	f    *os.File
	once sync.Once
	err  error
}

func (u *offlineUser) Read(p []byte) (int, error) { return u.f.Read(p) }
func (u *offlineUser) Close() error {
	u.once.Do(func() {
		u.err = u.f.Close()
		u.h.mu.Lock()
		defer u.h.mu.Unlock()
		if u.err == nil {
			delete(u.h.users, u)
		} else {
			u.h.failed = true
		}
	})
	return u.err
}

type OfflinePreviewForTesting struct {
	Target                                                 int
	Cluster, Root, Active, Archive, Candidate, Observation string
	Protected, Candidates, Recheck                         []string
}
type offlineChain struct {
	State   wal.State
	Logical storageformat.Snapshot
}
type OfflineSessionForTesting struct {
	result                  OfflineResultForTesting
	h                       *OfflineHarnessForTesting
	target                  int
	locks                   [3]*storagefs.Lock
	scan                    [3]gcScan
	chain                   [3]offlineChain
	engine                  *gcSession
	preview                 *OfflinePreviewForTesting
	archive                 offlineChain
	closed, executed, valid bool
}

// Builder is trusted test setup, called synchronously with roots minted here.
// It must return three static v2 configurations and no running/untracked actor.
func NewOfflineHarnessForTesting(ctx context.Context, builder func([3]string) ([3]config.Config, error), counts [3]int) (*OfflineHarnessForTesting, error) {
	return newOfflineHarness(ctx, builder, counts, false)
}

// NewOfflineHarnessWithLaggingFollowerForTesting mints root three empty at birth,
// never rewinds a node or replaces durable history after service use.
func NewOfflineHarnessWithLaggingFollowerForTesting(ctx context.Context, builder func([3]string) ([3]config.Config, error), counts [3]int) (*OfflineHarnessForTesting, error) {
	return newOfflineHarness(ctx, builder, counts, true)
}
func newOfflineHarness(ctx context.Context, builder func([3]string) ([3]config.Config, error), counts [3]int, lagging bool) (*OfflineHarnessForTesting, error) {
	if ctx == nil || ctx.Err() != nil || builder == nil {
		return nil, errIsolatedGC
	}
	parent, e := os.MkdirTemp("", "quorumkv-offline-owned-")
	if e != nil {
		return nil, e
	}
	parent, e = filepath.EvalSymlinks(parent)
	if e != nil {
		return nil, e
	}
	h := &OfflineHarnessForTesting{users: map[*offlineUser]bool{}}
	h.self = h
	var nonce [16]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return nil, e
	}
	h.nonce = hex.EncodeToString(nonce[:])
	var paths [3]string
	for i := range paths {
		paths[i] = filepath.Join(parent, fmt.Sprint("root-", i))
		if e = os.Mkdir(paths[i], 0700); e != nil {
			return nil, e
		}
		h.bound[i], e = os.Lstat(paths[i])
		if e != nil {
			return nil, e
		}
	}
	h.cfg, e = builder(paths)
	if e != nil {
		return nil, e
	}
	ids := map[string]bool{}
	for i, c := range h.cfg {
		if !c.Valid() || !c.Sessions() || c.DataDir() != paths[i] || ids[c.NodeID()] || i > 0 && (c.Hash() != h.cfg[0].Hash() || c.ClusterID() != h.cfg[0].ClusterID()) {
			return nil, errIsolatedGC
		}
		ids[c.NodeID()] = true
		if counts[i] < 1 || counts[i] > 3 {
			return nil, errIsolatedGC
		}
		h.roots[i] = &gcSandbox{path: paths[i], cfg: c} // minted here, NEVER adopted from a path argument
		if lagging && i == 2 {
			if counts[i] != 1 {
				return nil, errIsolatedGC
			}
			w, err := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			e = err
			if e == nil {
				e = w.Close()
			}
		} else {
			e = seedOfflineHistory(ctx, c, counts[i])
		}
		if e != nil {
			return nil, e
		}
		r, e := os.OpenRoot(paths[i])
		if e != nil {
			return nil, e
		}
		f, _, e := gcRead(r, "LOCK", storageformat.MaxManifest)
		e = errors.Join(e, r.Close())
		if e != nil {
			return nil, e
		}
		h.lockIdentity[i] = f
		h.order = append(h.order, i)
	}
	for _, m := range h.cfg[0].Members() {
		if !ids[m.ID] {
			return nil, errIsolatedGC
		}
	}
	sort.Slice(h.order, func(i, j int) bool { return h.cfg[h.order[i]].NodeID() < h.cfg[h.order[j]].NodeID() })
	return h, nil
}
func (h *OfflineHarnessForTesting) Configurations() [3]config.Config { return h.cfg }
func (h *OfflineHarnessForTesting) cut(stage string) error {
	if h.Cut != nil {
		return h.Cut(stage)
	}
	return nil
}
func (h *OfflineHarnessForTesting) minted() bool {
	return h != nil && h.self == h && len(h.order) == 3 && !h.finished
}
func (h *OfflineHarnessForTesting) rootCheck(i int) error {
	st, e := os.Lstat(h.roots[i].path)
	if e != nil || !gcPrivate(st, true) || !os.SameFile(st, h.bound[i]) {
		return errIsolatedGC
	}
	volume, e := storagefs.Inspect(h.roots[i].path)
	if e != nil || volume.Filesystem != "apfs" {
		return errIsolatedGC
	}
	r, e := os.OpenRoot(h.roots[i].path)
	if e != nil {
		return e
	}
	f, _, e := gcRead(r, "LOCK", storageformat.MaxManifest)
	e = errors.Join(e, r.Close())
	if e != nil || f.Device != h.lockIdentity[i].Device || f.Inode != h.lockIdentity[i].Inode {
		return errIsolatedGC
	}
	return nil
}
func (h *OfflineHarnessForTesting) StartForTesting(ctx context.Context, factory func(config.Config) (OfflineNodeForTesting, error)) ([3]OfflineNodeForTesting, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.minted() || h.failed || h.active != nil || len(h.users) != 0 || factory == nil || ctx == nil || ctx.Err() != nil {
		return h.nodes, errIsolatedGC
	}
	for i := range h.nodes {
		if h.launched[i] && (!h.stopped[i] || !h.restartAllowed) {
			return h.nodes, errIsolatedGC
		}
		if e := h.rootCheck(i); e != nil {
			return h.nodes, e
		}
	}
	for i, c := range h.cfg {
		n, e := factory(c)
		if e != nil {
			h.failed = true
			return h.nodes, e
		}
		if n == nil {
			h.failed = true
			return h.nodes, errIsolatedGC
		}
		h.nodes[i] = n
		h.launched[i] = true
		h.stopped[i] = false
	}
	h.restartAllowed = false
	return h.nodes, nil
}
func (h *OfflineHarnessForTesting) stop(ctx context.Context, i int) error {
	if !h.launched[i] || h.nodes[i] == nil {
		return errIsolatedGC
	}
	e := h.cut("shutdown:" + h.cfg[i].NodeID())
	actual := h.nodes[i].Shutdown(ctx)
	if actual == nil {
		actual = h.cut("shutdown.joined:" + h.cfg[i].NodeID())
	}
	e = errors.Join(e, actual)
	if e == nil {
		select {
		case <-h.nodes[i].Done():
			h.stopped[i] = true
			h.stopState[i] = h.nodes[i].Recovered()
		case <-ctx.Done():
			e = ctx.Err()
		}
	}
	if e != nil {
		h.failed = true
	}
	return e
}
func (h *OfflineHarnessForTesting) StopNodeForTesting(ctx context.Context, i int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.minted() || i < 0 || i > 2 || ctx == nil {
		return errIsolatedGC
	}
	return h.stop(ctx, i)
}
func (h *OfflineHarnessForTesting) StopForTesting(ctx context.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.minted() || ctx == nil {
		return errIsolatedGC
	}
	var err error
	for _, i := range h.order {
		err = errors.Join(err, h.stop(ctx, i))
	}
	return err
}

// The real descriptor is registered before it is opened or used. Only the
// trusted harness may add actors; unknown/untracked consumers are unsupported.
func (h *OfflineHarnessForTesting) ReaderForTesting(i int, generation string) (io.ReadCloser, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.minted() || h.failed || h.active != nil || i < 0 || i > 2 {
		return nil, errIsolatedGC
	}
	if _, staging, ok := gcNumber(generation); !ok || staging {
		return nil, errIsolatedGC
	}
	if e := h.rootCheck(i); e != nil {
		return nil, e
	}
	u := &offlineUser{h: h}
	h.users[u] = true
	r, e := os.OpenRoot(h.roots[i].path)
	var gen *os.Root
	var named os.FileInfo
	var record GCFile
	if e == nil {
		named, e = r.Lstat(generation)
	}
	if e == nil && !gcPrivate(named, true) {
		e = errIsolatedGC
	}
	if e == nil {
		gen, e = r.OpenRoot(generation)
	}
	if e == nil {
		var bound os.FileInfo
		bound, e = gen.Stat(".")
		if e == nil && !os.SameFile(named, bound) {
			e = errIsolatedGC
		}
	}
	if e == nil {
		record, _, e = gcRead(gen, "snapshot", storageformat.MaxSnapshot)
	}
	if e == nil {
		u.f, e = gen.OpenFile("snapshot", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	}
	if e == nil {
		var st os.FileInfo
		st, e = u.f.Stat()
		if e == nil {
			d, inode := gcIdentity(st)
			if d != record.Device || inode != record.Inode || !gcPrivate(st, false) {
				e = errIsolatedGC
			}
		}
	}
	if gen != nil {
		e = errors.Join(e, gen.Close())
	}
	if r != nil {
		e = errors.Join(e, r.Close())
	}
	if e != nil {
		if u.f != nil {
			e = errors.Join(e, u.f.Close())
		}
		delete(h.users, u)
		return nil, e
	}
	return u, nil
}
func offlineRead(ctx context.Context, c config.Config, scan gcScan, name string) (offlineChain, error) {
	image, e := storageformat.DecodeSnapshot(scan.Data[name+"/snapshot"])
	if e != nil {
		return offlineChain{}, e
	}
	replay, e := wal.Replay(bytes.NewReader(scan.Data[name+"/wal"]), image.Index, image.Term)
	if e != nil || replay.TailBytes != 0 {
		return offlineChain{}, errors.Join(errIsolatedGC, e)
	}
	logical, e := PrepareCompaction(ctx, c, scan.Data[name+"/snapshot"], replay.State, replay.State.CommitIndex)
	if e != nil {
		return offlineChain{}, e
	}
	return offlineChain{replay.State, logical}, nil
}
func offlineScan(ctx context.Context, b *gcSandbox) (gcScan, error) {
	r, e := os.OpenRoot(b.path)
	if e != nil {
		return gcScan{}, e
	}
	scan, e := gcInventory(ctx, r)
	return scan, errors.Join(e, r.Close())
}
func (h *OfflineHarnessForTesting) OpenForTesting(ctx context.Context, target int) (_ *OfflineSessionForTesting, err error) {
	if !h.mu.TryLock() {
		return nil, errIsolatedGC
	}
	defer h.mu.Unlock()
	if !h.minted() || h.failed || h.active != nil || target < 0 || target > 2 || len(h.users) != 0 || ctx == nil || ctx.Err() != nil {
		return nil, errIsolatedGC
	}
	for i := range h.nodes {
		if !h.launched[i] || !h.stopped[i] {
			return nil, errIsolatedGC
		}
		select {
		case <-h.nodes[i].Done():
		default:
			return nil, errIsolatedGC
		}
		if e := h.rootCheck(i); e != nil {
			return nil, e
		}
	}
	s := &OfflineSessionForTesting{h: h, target: target}
	cleanup := func(e error) (*OfflineSessionForTesting, error) {
		var closeErr error
		if s.engine != nil {
			closeErr = errors.Join(closeErr, s.engine.root.Close())
			s.engine = nil
		}
		for j := len(h.order) - 1; j >= 0; j-- {
			i := h.order[j]
			if s.locks[i] != nil {
				closeErr = errors.Join(closeErr, s.locks[i].Close())
			}
		}
		if closeErr != nil {
			h.failed = true
		}
		return nil, errors.Join(e, closeErr)
	}
	for _, i := range h.order {
		if e := h.cut("lock.before:" + h.cfg[i].NodeID()); e != nil {
			return cleanup(e)
		}
		l, e := storagefs.AcquireExisting(h.roots[i].path)
		if e != nil {
			return cleanup(e)
		}
		s.locks[i] = l
		if e = h.cut("lock.acquired:" + h.cfg[i].NodeID()); e != nil {
			return cleanup(e)
		}
	}
	for i, b := range h.roots {
		if e := h.rootCheck(i); e != nil {
			return cleanup(e)
		}
		if e := h.cut("preflight:" + h.cfg[i].NodeID()); e != nil {
			return cleanup(e)
		}
		plan, e := InspectGC(ctx, b.path, b.cfg, GCReferences{Known: true, Epoch: h.nonce})
		if e != nil {
			return cleanup(e)
		}
		for _, reason := range plan.Blockers {
			if reason != "retention_policy_not_defined" && reason != "execution_ownership_and_pins_not_verified" {
				return cleanup(fmt.Errorf("%w: %s", errIsolatedGC, reason))
			}
		}
		if len(plan.Generations) > 3 {
			return cleanup(errIsolatedGC)
		}
		for _, f := range plan.Files {
			if f.Path == "CURRENT.tmp" {
				return cleanup(errIsolatedGC)
			}
		}
		scan, e := offlineScan(ctx, b)
		if e != nil {
			return cleanup(e)
		}
		s.scan[i] = scan
		proof, e := offlineRead(ctx, b.cfg, scan, plan.ObservedGeneration)
		if e != nil {
			return cleanup(e)
		}
		if !reflect.DeepEqual(proof.State, h.stopState[i]) {
			return cleanup(errIsolatedGC)
		}
		s.chain[i] = proof
		if i == target {
			root, e := os.OpenRoot(b.path)
			if e != nil {
				return cleanup(e)
			}
			s.engine = &gcSession{box: b, root: root, lock: lAt(s, i), bound: h.bound[i], states: map[string]string{}, refs: map[*gcHandle]bool{}, epoch: 1, tickets: map[*gcTicket]string{}}
			for _, g := range plan.Generations {
				s.engine.states[g.Name] = "live"
			}
		}
	}
	h.active = s
	return s, nil
}
func lAt(s *OfflineSessionForTesting, i int) *storagefs.Lock { return s.locks[i] }
func (s *OfflineSessionForTesting) check(ctx context.Context, removed bool) error {
	h := s.h
	if !h.minted() || h.active != s || h.failed || s.closed || len(h.users) != 0 {
		return errIsolatedGC
	}
	for i := range h.nodes {
		if !h.stopped[i] {
			return errIsolatedGC
		}
		select {
		case <-h.nodes[i].Done():
		default:
			return errIsolatedGC
		}
	}
	if e := h.cut("revalidate"); e != nil {
		return e
	}
	for i, b := range h.roots {
		if e := h.rootCheck(i); e != nil {
			return e
		}
		scan, e := offlineScan(ctx, b)
		if e != nil {
			return e
		}
		expected := map[string]GCFile{}
		for _, f := range s.scan[i].Files {
			expected[f.Path] = f
		}
		if removed && i == s.target && s.preview != nil {
			for _, name := range s.preview.Candidates {
				delete(expected, name)
			}
		}
		if len(scan.Files) != len(expected) {
			return errIsolatedGC
		}
		for _, f := range scan.Files {
			want, ok := expected[f.Path]
			if !ok || !reflect.DeepEqual(f, want) {
				return fmt.Errorf("%w: node %s file %s identity/content changed", errIsolatedGC, b.cfg.NodeID(), f.Path)
			}
		}
		var m currentManifest
		if e = json.Unmarshal(scan.Data["CURRENT"], &m); e != nil {
			return e
		}
		proof, e := offlineRead(ctx, b.cfg, scan, m.Generation)
		if e != nil || !reflect.DeepEqual(proof, s.chain[i]) {
			return fmt.Errorf("%w: node %s recovered state changed: %v", errIsolatedGC, b.cfg.NodeID(), e)
		}
	}
	return nil
}
func (s *OfflineSessionForTesting) PreviewForTesting(ctx context.Context) (OfflinePreviewForTesting, error) {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if e := s.check(ctx, false); e != nil {
		return OfflinePreviewForTesting{}, e
	}
	if e := s.h.cut("prepare.plan"); e != nil {
		return OfflinePreviewForTesting{}, e
	}
	t, e := s.engine.plan(ctx)
	if e != nil {
		return OfflinePreviewForTesting{}, e
	}
	// Preview is not a registered executable ticket. Actual Execute must mint a
	// fresh ordinary H.1 ticket only after its explicit authorization/revalidation.
	s.engine.registry.Lock()
	delete(s.engine.tickets, t)
	s.engine.registry.Unlock()
	p := OfflinePreviewForTesting{Target: s.target, Cluster: "three_stopped_locked", Root: s.h.roots[s.target].path, Active: t.a, Archive: t.b, Candidate: t.g, Observation: t.observation.Observation, Protected: append([]string(nil), t.result.Retained...), Candidates: []string{t.g, t.g + "/snapshot", t.g + "/wal"}, Recheck: []string{"lifecycle", "three_locks", "root_file_identity", "CURRENT", "epoch", "actual_references", "coverage"}}
	b, e := offlineRead(ctx, s.h.cfg[s.target], s.scan[s.target], t.b)
	if e != nil {
		return OfflinePreviewForTesting{}, e
	}
	s.archive = b
	clone := p
	clone.Protected = append([]string(nil), p.Protected...)
	clone.Candidates = append([]string(nil), p.Candidates...)
	clone.Recheck = append([]string(nil), p.Recheck...)
	s.preview = &clone
	return p, nil
}

// Diagnose is allowed after failure and does not require a complete old G.
// It never repairs a tail, synchronizes storage or authorizes a restart.
func (s *OfflineSessionForTesting) DiagnoseForTesting(ctx context.Context) error {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if s.closed || s.h.active != s {
		return errIsolatedGC
	}
	return s.diagnose(ctx)
}
func (s *OfflineSessionForTesting) diagnose(ctx context.Context) error {
	for i, b := range s.h.roots {
		if e := s.h.rootCheck(i); e != nil {
			return e
		}
		scan, e := offlineScan(ctx, b)
		if e != nil {
			return e
		}
		expected := map[string]GCFile{}
		for _, f := range s.scan[i].Files {
			expected[f.Path] = f
		}
		if i == s.target && s.preview != nil {
			for _, path := range s.preview.Candidates {
				delete(expected, path)
			}
		}
		actual := map[string]GCFile{}
		for _, f := range scan.Files {
			actual[f.Path] = f
		}
		for path, want := range expected {
			if got, ok := actual[path]; !ok || !reflect.DeepEqual(got, want) {
				return errIsolatedGC
			}
		}
		var m currentManifest
		if e = storageformat.ValidateManifest("CURRENT", scan.Data["CURRENT"]); e != nil {
			return e
		}
		if e = json.Unmarshal(scan.Data["CURRENT"], &m); e != nil {
			return e
		}
		now, e := offlineRead(ctx, b.cfg, scan, m.Generation)
		if e != nil || !reflect.DeepEqual(now, s.chain[i]) {
			return errors.Join(errIsolatedGC, e)
		}
		if i == s.target && s.preview != nil {
			archive, e := offlineRead(ctx, b.cfg, scan, s.preview.Archive)
			if e != nil || !reflect.DeepEqual(archive, s.archive) {
				return errors.Join(errIsolatedGC, e)
			}
		}
	}
	return nil
}
func (s *OfflineSessionForTesting) CloseForTesting(ctx context.Context) error {
	h := s.h
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.closed {
		return nil
	}
	if h.active != s {
		return errIsolatedGC
	}
	s.engine.registry.Lock()
	busy := len(s.engine.refs) != 0
	s.engine.registry.Unlock()
	if busy {
		return errIsolatedGC
	}
	var err error
	if h.failed {
		err = errors.Join(s.result.Err, errIsolatedGC, s.diagnose(ctx))
	} else {
		err = s.check(ctx, s.executed)
		if err == nil {
			err = s.diagnose(ctx)
		}
	}
	if err != nil {
		h.failed = true
	}
	for j := len(h.order) - 1; j >= 0; j-- {
		i := h.order[j]
		cutErr := h.cut("release:" + h.cfg[i].NodeID())
		var e error
		if i == s.target {
			e = s.engine.close()
		} else {
			e = s.locks[i].Close()
		}
		err = errors.Join(err, cutErr, e)
	}
	if err != nil {
		h.failed = true
	}
	s.closed = true
	h.active = nil
	h.restartAllowed = !h.failed
	return err
}
func (h *OfflineHarnessForTesting) RestartPermittedForTesting() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.minted() && !h.failed && h.active == nil && h.restartAllowed
}
func (h *OfflineHarnessForTesting) FinishForTesting(ctx context.Context) error {
	// Harness cleanup closes only actual owned resources, never deletes fixture
	// data. It is NOT permission to restart or dispose of quarantined residue.
	h.mu.Lock()
	defer h.mu.Unlock()
	var err error
	if h.active != nil {
		return errIsolatedGC
	}
	for _, n := range h.nodes {
		if n != nil {
			err = errors.Join(err, n.Shutdown(ctx))
			select {
			case <-n.Done():
			case <-ctx.Done():
				err = errors.Join(err, ctx.Err())
			}
		}
	}
	h.finished = true
	return err
}
func seedOfflineHistory(ctx context.Context, c config.Config, count int) error {
	m, e := NewMachine(c)
	if e != nil {
		return e
	}
	worker, e := applier.New(m, applier.Config{Capacity: 2})
	if e != nil {
		return e
	}
	defer worker.Shutdown(context.Background())
	var first, last storageformat.Snapshot
	for _, entry := range gcHistory()[:10] {
		command, e := committed.ProjectWithSessions(entry)
		if e != nil {
			return e
		}
		f, e := worker.Submit(ctx, applier.Entry{Index: entry.Index, Command: command})
		if e != nil {
			return e
		}
		if _, e = f.Wait(ctx); e != nil {
			return e
		}
		if entry.Index == 4 || entry.Index == 10 {
			lease, e := worker.Park(ctx)
			if e != nil {
				return e
			}
			im, e := Capture(ctx, lease, Proof{LastApplied: entry.Index, ScheduledApplyIndex: entry.Index, CommitIndex: 10, ApplyEpoch: 1, TermAt: func(uint64) (uint64, error) { return 2, nil }})
			e = errors.Join(e, lease.Release(context.Background()))
			if e != nil {
				return e
			}
			if entry.Index == 4 {
				first = im
			} else {
				last = im
			}
		}
	}
	if e = worker.Shutdown(ctx); e != nil {
		return e
	}
	w, e := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		return e
	}
	rows := []json.RawMessage{}
	for _, entry := range gcHistory() {
		rows = append(rows, entry.Raw)
	}
	raw, _ := json.Marshal(map[string]any{"hard_state": map[string]any{"current_term": "4", "voted_for": "n2"}, "replace_suffix": map[string]any{"from_index": "1", "entries": rows}, "commit_index": "10"})
	_, e = w.Append(raw)
	e = errors.Join(e, w.Close())
	if e != nil || count == 1 {
		return e
	}
	p, e := OpenPersistence(c.DataDir(), c)
	if e != nil {
		return e
	}
	_, e = p.Publish(ctx, first)
	if e == nil && count == 3 {
		_, e = p.Publish(ctx, last)
	}
	return errors.Join(e, p.Close())
}
