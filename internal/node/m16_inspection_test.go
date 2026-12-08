//go:build darwin

package node

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// Offline validated inspection only after the presentation's managed processes stop.
// This helper does not expose a product endpoint or authorize adoption/GC.
func TestM16InspectNativePresentation(t *testing.T) {
	home := os.Getenv("QUORUMKV_M16_HOME")
	if home == "" {
		t.Skip("explicit owned presentation only")
	}
	record, err := managedfs.Read(home)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := managedfs.Configs(record)
	if err != nil {
		t.Fatal(err)
	}
	hashes := []string{}
	checkpoints := []uint64{}
	for _, c := range cs {
		s := managedState(t, home, os.Getenv("QUORUMKV_M16_AUTH"), c)
		if len(s.KV) != 1 || s.KV[0].Key != "config/theme" || string(s.KV[0].Value) != "A" {
			t.Fatal("replica differs from independent known value", s.KV)
		}
		raw, err := storageformat.EncodeSnapshot(s)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		hashes = append(hashes, fmt.Sprintf("%x", sum))
		checkpoints = append(checkpoints, s.Index)
	}
	if hashes[0] != hashes[1] || hashes[1] != hashes[2] {
		t.Fatal("canonical KV/session snapshots differ at common checkpoint", hashes, checkpoints)
	}
	m16Write(t, "replicas.json", map[string]any{"experiment": "D-02", "profile": "validated recovery of actual stopped managed native roots under their existing lease/LOCK; complete WAL fixture", "checkpoint": checkpoints, "canonical_state_sha256": hashes, "known_value": "A", "state_and_sessions_equal": true, "status": "PASS"})
}
