//go:build darwin

package snapshot

import (
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"testing"
)

func TestManagedFenceReservationBoundary(t *testing.T) {
	for _, delta := range []int64{-1, 0, 1} {
		scan := gcScan{Files: []GCFile{{Path: "wal", Kind: "wal", Size: wal.MaxDirectoryBytes - wal.ControlReserve - int64(storageformat.MaxManifest) + delta}}}
		if managedBudget(scan) != (delta <= 0) {
			t.Fatal("fence/control reservation boundary", delta)
		}
	}
}
