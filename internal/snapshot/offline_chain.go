//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"os"
)

type offlineChain struct {
	State   wal.State
	Logical storageformat.Snapshot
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
