package raft

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var ErrLiveSwitch = errors.New("raft: live switch unavailable, stale or not in a private temporary test root")

type switchResult struct {
	generation string
	err        error
}
type switchAttempt struct {
	triggerID  uint64
	triggerInc string

	ctx                context.Context
	reply              chan switchResult
	epoch, index, term uint64
}
type preparedSwitch struct {
	attempt *switchAttempt
	image   []byte
	err     error
}
type liveSwitchRuntime struct {
	starts   chan *switchAttempt
	prepared chan preparedSwitch
	slot     chan struct{}
	active   *switchAttempt // service owner only
	workers  sync.WaitGroup
	cut      func(context.Context, string) error // private finite test seams
}

// temporarySwitchRoot resolves symlinks before checking the allowed temporary
// roots. It never permits the root itself or a configured/existing user cluster.
func temporarySwitchRoot(root, configured, owned string) bool {
	r, e := filepath.EvalSymlinks(root)
	if e != nil {
		return false
	}
	c, e := filepath.EvalSymlinks(configured)
	if e != nil || c != r {
		return false
	}
	d, e := filepath.EvalSymlinks(owned)
	if e != nil || d != r {
		return false
	}
	for _, base := range []string{os.TempDir(), "/private/tmp"} {
		b, e := filepath.EvalSymlinks(base)
		if e == nil && r != b && strings.HasPrefix(r, b+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}
func (x *Service) switchCut(ctx context.Context, stage string) error {
	if x.liveSwitch.cut != nil {
		return x.liveSwitch.cut(ctx, stage)
	}
	return nil
}

// SwitchGenerationForTesting is a single explicit request, never an automatic
// trigger or HTTP API. Caller cancellation abandons an uncertain publication;
// accepted I/O still owns LOCK until completion. No generation is ever deleted.
func (x *Service) SwitchGenerationForTesting(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", ErrInput
	}
	if x.liveSwitch == nil {
		return "", ErrLiveSwitch
	}
	if x.compactionTrigger != nil {
		return "", ErrCompactionTrigger
	} // Evaluate is the shared serial admission in this opt-in mode.
	if err := ctx.Err(); err != nil {
		return "", err
	}
	select {
	case x.liveSwitch.slot <- struct{}{}:
	default:
		return "", ErrFull
	}
	a := &switchAttempt{ctx: ctx, reply: make(chan switchResult, 1)}
	x.mu.Lock()
	if x.closed || !x.started {
		x.mu.Unlock()
		<-x.liveSwitch.slot
		return "", ErrClosed
	}
	x.liveSwitch.starts <- a
	x.mu.Unlock()
	select {
	case result := <-a.reply:
		return result.generation, result.err
	case <-ctx.Done():
		return "", ctx.Err()
	case <-x.done:
		return "", x.terminal()
	}
}
func (x *Service) finishSwitch(a *switchAttempt, generation string, err error) {
	x.liveSwitch.workers.Wait() // prepared worker must actually terminate before slot/cooldown release
	x.liveSwitch.active = nil
	<-x.liveSwitch.slot
	x.triggerTerminal(a, generation, err)
	a.reply <- switchResult{generation, err}
}
func (x *Service) switchStartChannel() <-chan *switchAttempt {
	if x.liveSwitch == nil {
		return nil
	}
	return x.liveSwitch.starts
}
func (x *Service) switchPreparedChannel() <-chan preparedSwitch {
	if x.liveSwitch == nil {
		return nil
	}
	return x.liveSwitch.prepared
}
func (x *Service) startSwitch(a *switchAttempt) {
	x.liveSwitch.active = a
	x.executionPublication("begin")
	fail := func(err error) { x.finishSwitch(a, "", err) }
	if x.core.state.Failure != nil {
		fail(x.core.state.Failure)
		return
	}
	if x.snapshots.incoming.Bytes() != 0 {
		fail(ErrBusy)
		return
	}
	if err := x.switchCut(a.ctx, "before-capture"); err != nil {
		fail(err)
		return
	}
	b, err := x.application.applier.Park(a.ctx)
	if err != nil {
		fail(err)
		return
	}
	app := x.application
	for app.inflight > 0 {
		x.applyCompleted(<-app.completions)
	}
	st := x.core.Status()
	if st.Failure != nil {
		_ = b.Release(context.Background())
		fail(st.Failure)
		return
	}
	if st.LastApplied != b.Index() || st.ScheduledApplyIndex != b.Index() || st.LastApplied <= x.core.baseIndex {
		_ = b.Release(context.Background())
		fail(ErrLiveSwitch)
		return
	}
	image, err := snapshot.Capture(a.ctx, b, snapshot.Proof{LastApplied: st.LastApplied, ScheduledApplyIndex: st.ScheduledApplyIndex, CommitIndex: st.CommitIndex, ApplyEpoch: 1, TermAt: func(index uint64) (uint64, error) {
		term, ok := x.core.term(index)
		if !ok {
			return 0, ErrInput
		}
		return term, nil
	}})
	err = errors.Join(err, b.Release(context.Background()))
	if err != nil {
		fail(err)
		return
	}
	a.epoch = st.ApplyEpoch
	a.index = image.Index
	a.term = image.Term
	// Detached arrays only: encoding has no access to the core, WAL or live maps.
	// While this ONE bounded worker prepares, the owner resumes normal events.
	x.liveSwitch.workers.Add(1)
	go func() {
		defer x.liveSwitch.workers.Done()
		ctx, cancel := context.WithCancel(a.ctx)
		stop := context.AfterFunc(x.ctx, cancel)
		defer stop()
		defer cancel()
		err := x.switchCut(ctx, "capture.released")
		var raw []byte
		if err == nil {
			err = ctx.Err()
		}
		if err == nil {
			raw, err = storageformat.EncodeSnapshot(image)
		}
		if err == nil {
			_, err = storageformat.DecodeSnapshot(raw)
		}
		if err == nil {
			err = x.switchCut(ctx, "prepared")
		}
		if err == nil {
			err = ctx.Err()
		}
		x.liveSwitch.prepared <- preparedSwitch{a, raw, err}
	}()
}
func (x *Service) publishSwitch(result preparedSwitch) {
	a := result.attempt
	if x.liveSwitch.active != a {
		return
	}
	x.liveSwitch.workers.Wait()
	if result.err != nil {
		x.finishSwitch(a, "", result.err)
		return
	}
	err := a.ctx.Err()
	if err == nil {
		err = x.ctx.Err()
	}
	if err != nil {
		x.finishSwitch(a, "", err)
		return
	}
	term, ok := x.core.term(a.index)
	if x.core.state.Failure != nil || x.core.pending != nil || a.epoch != x.core.state.ApplyEpoch || a.index <= x.core.baseIndex || a.index > x.core.state.LastApplied || !ok || term != a.term {
		x.finishSwitch(a, "", ErrLiveSwitch)
		return
	}
	if err = x.switchCut(a.ctx, "before-storage"); err != nil {
		x.finishSwitch(a, "", err)
		return
	}
	if err = a.ctx.Err(); err == nil {
		err = x.ctx.Err()
	}
	if err != nil {
		x.finishSwitch(a, "", err)
		return
	}
	// FINAL storage barrier: serial owner has no pending effect; Transition holds
	// WAL.mu across final view, B publication and reopen. Queued Raft events wait
	// and later persist to the new writer. The SAME live worker/maps keep running.
	store := x.storage.(snapshotStorage)
	var generation string
	publish := func(root string, owner *storagefs.Lock, local wal.State) error {
		var e error
		generation, e = snapshot.PublishCaptured(context.Background(), x.cfg, root, owner, local, result.image, func(stage string) error {
			x.executionPublication(stage)
			return x.switchCut(context.Background(), "publish."+stage)
		})
		return e
	}
	if x.compactionTrigger != nil {
		observed, ok := x.storage.(interface {
			TransitionSnapshotForTesting(func(string, *storagefs.Lock, wal.State) error, func(string) error) error
		})
		if !ok {
			err = ErrCompactionTrigger
		} else {
			err = observed.TransitionSnapshotForTesting(publish, func(stage string) error {
				x.executionPublication("handoff." + stage)
				return x.switchCut(context.Background(), "handoff."+stage)
			})
		}
	} else {
		err = store.TransitionSnapshot(publish)
	}
	fatal := func(e error) { _, _ = x.core.fail(e); x.publish(); x.finishSwitch(a, "", e) }
	if err != nil {
		x.storageFailed.Store(true)
		fatal(err)
		return
	}
	if err = x.switchCut(context.Background(), "generation.published"); err != nil {
		fatal(err)
		return
	}
	x.executionPublication("writer-active")
	state := store.State()
	if state.BaseIndex != a.index || state.BaseTerm != a.term || !bytes.Equal(store.SnapshotImage(), result.image) || state.LastIndex() != x.core.state.LastIndex || state.CommitIndex != x.core.state.CommitIndex || state.HardState.Term != x.core.state.Term || state.HardState.Vote != x.core.state.Vote {
		fatal(ErrLiveSwitch)
		return
	}
	x.core.baseIndex = state.BaseIndex
	x.core.baseTerm = state.BaseTerm
	x.core.entries = state.Entries
	x.core.terms = nil
	for _, entry := range state.Entries {
		x.core.terms = append(x.core.terms, entry.Term)
	}
	x.core.generation = store.Status().Generation
	x.core.sequence = state.Sequence
	// Current roles, proven progress, apply/scheduled cursors, epoch, live machine
	// and result waiters are deliberately preserved. Old append flights lose their
	// active correlation; higher-term replies still take the real M05 path.
	x.core.active = map[string]peerprotocol.Message{}
	for _, f := range x.snapshots.flights {
		f.activeGeneration = x.core.generation
	}
	x.walBytes.Store(store.Status().WALBytes)
	if err = x.switchCut(context.Background(), "writer.active"); err != nil {
		fatal(err)
		return
	}
	x.executionSnapshot("snapshot")
	x.publish()
	x.executionPublication("complete")
	x.finishSwitch(a, generation, nil)
}
func (x *Service) finishSwitchLifecycle() {
	if x.liveSwitch == nil {
		return
	}
	// run's defer cancels x.ctx first. The finite preparation worker observes it;
	// its result channel has room even while this owner is shutting down.
	x.liveSwitch.workers.Wait()
	if x.liveSwitch.active != nil {
		x.finishSwitch(x.liveSwitch.active, "", ErrClosed)
	}
	select {
	case a := <-x.liveSwitch.starts:
		x.finishSwitch(a, "", ErrClosed)
	default:
	}
}
