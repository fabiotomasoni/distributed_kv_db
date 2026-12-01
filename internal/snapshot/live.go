//go:build darwin

package snapshot

import (
	"context"
	"os"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

// PublishCaptured uses the sole B writer under a borrowed stable LOCK. Capture
// is an owner-proven detached image at S; local is the FINAL synchronized view,
// including every later append/commit/term/vote. No live maps are restored.
func PublishCaptured(ctx context.Context, c config.Config, root string, owner *storagefs.Lock, local wal.State, image []byte, testCut ...func(string) error) (string, error) {
	if owner == nil {
		return "", ErrBoundary
	}
	s, e := storageformat.DecodeSnapshot(image)
	if e != nil {
		return "", e
	}
	p := &Persistence{root: root, cfg: c, lock: owner, ops: diskOps{create: func(path string) (durableFile, error) { return storagefs.OpenRegular(path, true) }, rename: os.Rename, syncDir: storagefs.SyncDirectory, usage: diskUsage}}
	if len(testCut) > 0 {
		p.ops.cut = testCut[0]
	}
	return p.publishCapturedOwned(ctx, s, local)
}
func (p *Persistence) publishCapturedOwned(ctx context.Context, s storageformat.Snapshot, local wal.State) (string, error) {
	source, e := p.recoverWithRepair(false)
	if e != nil {
		return "", e
	}
	if source.Log.Sequence != local.Sequence || source.Log.BaseIndex != local.BaseIndex || source.Log.BaseTerm != local.BaseTerm || source.Log.HardState != local.HardState || source.Log.CommitIndex != local.CommitIndex || source.Log.LastIndex() != local.LastIndex() {
		return "", ErrBoundary
	}
	// generationWAL validates term[S], C and the entire retained suffix. It does
	// not equate the current live application cursor with this earlier capture.
	return p.publishViewOwned(ctx, s, local)
}
