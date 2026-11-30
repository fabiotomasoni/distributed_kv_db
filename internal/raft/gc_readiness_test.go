package raft

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func readinessService(t *testing.T, cut func(context.Context, string) error) (*Service, *wal.Store) {
	t.Helper()
	c := liveConfig(t, t.TempDir())
	liveSeed(t, c)
	disk, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	factory := func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
		return nil, ErrUnsupported
	}
	x, e := NewService(c, disk, Options{SnapshotRecovery: true, InstallSnapshot: factory, LiveSwitchTestRoot: c.DataDir(), GCReadinessTestRoot: c.DataDir(), LiveSwitchTestHook: cut, Commit: true, Reads: true, Sessions: true, Clock: newClock(), Draw: minimum, ApplyCapacity: 2})
	if e != nil {
		t.Fatal(e)
	}
	if e = x.Start(senderFunc(noNetwork)); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = x.Shutdown(deadline(t)); _ = disk.Close() })
	return x, disk
}
func readinessTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(root, p)
		value := info.Mode().String() + info.ModTime().String()
		if info.Mode().IsRegular() {
			raw, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			h := sha256.Sum256(raw)
			value += hex.EncodeToString(h[:])
		}
		out[rel] = value
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func hasGCReason(v GCReadiness, reason string) bool {
	for _, s := range v.Blockers {
		if s == reason {
			return true
		}
	}
	return false
}
func TestGCReadinessOwnerSnapshotDoesNotDriveRaftOrMutateFiles(t *testing.T) {
	x, d := readinessService(t, nil)
	// The initial recovery drain is complete before Start; the manual clock never
	// ticks. Thus ANY changed WAL/core field here would come from diagnostics.
	before := x.Status()
	files := readinessTree(t, d.Directory())
	state := d.State()
	for i := 0; i < 3; i++ {
		v, e := x.ObserveGCForTesting(deadline(t))
		if e != nil {
			t.Fatal(e)
		}
		if !v.OwnerStable || !v.InventoryCoherent || !v.WriterActive || v.ReferencesComplete || len(v.Inventory.AuthorizedDeletes) != 0 || !hasGCReason(v, "writer_active_busy") {
			t.Fatal(v)
		}
		if !reflect.DeepEqual(before, x.Status()) || !reflect.DeepEqual(state, d.State()) || !reflect.DeepEqual(files, readinessTree(t, d.Directory())) {
			t.Fatal("diagnostic changed state/namespace")
		}
	}
	if _, e := x.ObserveGCForTesting(nil); e == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	v, e := x.ObserveGCForTesting(ctx)
	if e == nil || len(v.Blockers) == 0 {
		t.Fatal("cancellation authorized observation", v, e)
	}
	if e = x.Shutdown(deadline(t)); e != nil {
		t.Fatal(e)
	}
	if v, e = x.ObserveGCForTesting(deadline(t)); e == nil || len(v.Blockers) == 0 {
		t.Fatal("shutdown accepted", v, e)
	}
}
func TestGCReadinessManifestFailuresUnknownAndSourceChanges(t *testing.T) {
	for _, variant := range []string{"CURRENT", "CURRENT.tmp", "extra", "missing_wal"} {
		t.Run(variant, func(t *testing.T) {
			x, d := readinessService(t, nil)
			if variant == "missing_wal" {
				// Existing nondestructive G switch supplies an old generation; rename its
				// file to an unknown retained name, never unlink any runtime file.
				if _, e := x.SwitchGenerationForTesting(deadline(t)); e != nil {
					t.Fatal(e)
				}
				if e := os.Rename(filepath.Join(d.Directory(), "gen-1/wal"), filepath.Join(d.Directory(), "preserved-wal")); e != nil {
					t.Fatal(e)
				}
			} else {
				if e := os.WriteFile(filepath.Join(d.Directory(), variant), []byte("incomplete"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := readinessTree(t, d.Directory())
			v, _ := x.ObserveGCForTesting(deadline(t))
			if !hasGCReason(v, "runtime_reference_registry_not_implemented") || len(v.Inventory.Blockers) < 3 || len(v.Inventory.AuthorizedDeletes) != 0 {
				t.Fatal(v)
			}
			if !reflect.DeepEqual(before, readinessTree(t, d.Directory())) {
				t.Fatal("diagnostic repaired/removed evidence")
			}
		})
	}
}
func TestGCReadinessSwitchAndEpochInvalidation(t *testing.T) {
	captured, release := make(chan struct{}), make(chan struct{})
	x, d := readinessService(t, func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(captured)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	done := make(chan error, 1)
	go func() { _, e := x.SwitchGenerationForTesting(deadline(t)); done <- e }()
	select {
	case <-captured:
	case <-deadline(t).Done():
		t.Fatal("no capture")
	}
	v, e := x.ObserveGCForTesting(deadline(t))
	if e != nil || !v.Before.Publishing || !hasGCReason(v, "publication_or_install_in_progress") {
		t.Fatal(v, e)
	}
	old := d.Status().Generation
	changed, e := x.observeGCForTesting(deadline(t), func() error {
		close(release)
		select {
		case e := <-done:
			return e
		case <-deadline(t).Done():
			return ErrBusy
		}
	})
	if e != nil || changed.OwnerStable || changed.InventoryCoherent || changed.After.Generation == old {
		t.Fatal(changed, e)
	}
	if _, e = os.Stat(filepath.Join(d.Directory(), old, "wal")); e != nil {
		t.Fatal("old source removed", e)
	}
	// A term advance during the observational interval invalidates the sample.
	oldTerm := x.Status().Term
	changed, e = x.observeGCForTesting(deadline(t), func() error { _, e := x.Handle(deadline(t), voteRequest(t, x.cfg, "n2", oldTerm+1, 3, 1)); return e })
	if e != nil || changed.OwnerStable || changed.After.Status.Term <= oldTerm {
		t.Fatal(changed, e)
	}
}
func TestGCReadinessFaultInterruptionAndBoundedAdmission(t *testing.T) {
	x, _ := readinessService(t, nil)
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := x.observeGCForTesting(deadline(t), func() error { close(entered); <-release; return errors.New("injected read interruption") })
		done <- e
	}()
	select {
	case <-entered:
	case <-deadline(t).Done():
		t.Fatal("no observation cut")
	}
	if v, e := x.ObserveGCForTesting(deadline(t)); !errors.Is(e, ErrFull) || len(v.Blockers) == 0 {
		t.Fatal(v, e)
	}
	close(release)
	if e := <-done; e == nil {
		t.Fatal("fault ignored")
	}
	if _, e := x.ObserveGCForTesting(deadline(t)); e != nil {
		t.Fatal("slot leaked", e)
	}
	// Runtime retirement is deliberately not exposed: these observed references
	// cannot be promoted to registry pins or an isolated ticket by a caller.
	if x.gcReadiness == nil {
		t.Fatal("missing opt in")
	}
}
func TestGCReadinessMissingCapability(t *testing.T) {
	d := &memoryStorage{s: initial()}
	x := service(t, d, newClock())
	v, e := x.ObserveGCForTesting(deadline(t))
	if !errors.Is(e, ErrGCReadiness) || len(v.Blockers) == 0 {
		t.Fatal(v, e)
	}
}

func TestGCReadinessOwnerContinuesAndIncomingReferencesInvalidate(t *testing.T) {
	x, _ := readinessService(t, nil)
	image := runtimeImage(t, x.cfg)
	req := runtimeChunk(t, x.cfg, image, 0, 44, 5)
	if _, e := x.Handle(deadline(t), req); e != nil {
		t.Fatal(e)
	}
	view, e := x.ObserveGCForTesting(deadline(t))
	if e != nil || view.Before.IncomingBytes != 44 || !hasGCReason(view, "publication_or_install_in_progress") {
		t.Fatal(view, e)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan GCReadiness, 1)
	go func() {
		v, _ := x.observeGCForTesting(deadline(t), func() error { close(entered); <-release; return nil })
		done <- v
	}()
	select {
	case <-entered:
	case <-deadline(t).Done():
		t.Fatal("no diagnostic cut")
	}
	// The owner can persist a real higher term while the diagnostic slot is held.
	if _, e := x.Handle(deadline(t), voteRequest(t, x.cfg, "n2", 6, 3, 1)); e != nil {
		t.Fatal(e)
	}
	close(release)
	select {
	case changed := <-done:
		if changed.OwnerStable || changed.Before.OwnerVersion == changed.After.OwnerVersion || changed.After.IncomingBytes != 0 {
			t.Fatal(changed)
		}
	case <-deadline(t).Done():
		t.Fatal("diagnostic blocked owner")
	}
}
