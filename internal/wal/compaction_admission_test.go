package wal

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

func compactionAdmissionStore(t *testing.T, root string) (*Store, error) {
	t.Helper()
	s, e := BootstrapSessions(root, testIdentity)
	if e != nil {
		return nil, e
	}
	if e = s.Close(); e != nil {
		return nil, e
	}
	return OpenSnapshotSessions(root, testIdentity)
}

func TestCompactionAdmissionReadonlyReservationAndAppend(t *testing.T) {
	root := tempRoot(t)
	s, e := compactionAdmissionStore(t, root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	inventory := func() map[string]string {
		files := make(map[string]string)
		e := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			b, err := os.ReadFile(path)
			files[path] = string(b)
			return err
		})
		if e != nil {
			t.Fatal(e)
		}
		return files
	}
	before := inventory()
	status, e := s.CompactionAdmission()
	if e != nil || status != s.Status() {
		t.Fatal(status, e)
	}
	if e = s.ReserveCompactionForTesting(); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(before, inventory()) {
		t.Fatal("admission/reservation changed files")
	}
	if e = s.ReserveCompactionForTesting(); !errors.Is(e, ErrTransition) {
		t.Fatal("duplicate reservation", e)
	}
	payload := []byte(`{"hard_state":{"current_term":"1","voted_for":"n2"}}`)
	frame, e := storageformat.EncodeFrame(s.state.Sequence+1, payload)
	if e != nil {
		t.Fatal(e)
	}
	usage := s.usage
	s.usage = func(string) (int64, error) { return MaxDirectoryBytes - ControlReserve - int64(len(frame)), nil }
	if _, e = s.Append(payload); !errors.Is(e, ErrLimit) {
		t.Fatal("append consumed compaction reserve", e)
	}
	if s.Status() != status || !reflect.DeepEqual(before, inventory()) {
		t.Fatal("quota refusal had effects")
	}
	s.ReleaseCompactionForTesting()
	if _, e = s.Append(payload); e != nil {
		t.Fatal("release failed to restore writer budget", e)
	}
	s.usage = usage
	if _, e = s.CompactionAdmission(); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s.ReleaseCompactionForTesting()
	if e = s.ReserveCompactionForTesting(); !errors.Is(e, ErrFailed) {
		t.Fatal("release healed closed writer", e)
	}
}

func TestCompactionAdmissionQuotaAndUnknownInventoryRefuseWithoutRepair(t *testing.T) {
	root := tempRoot(t)
	s, e := compactionAdmissionStore(t, root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	original := s.usage
	s.usage = func(string) (int64, error) { return MaxDirectoryBytes, nil }
	if _, e = s.CompactionAdmission(); !errors.Is(e, ErrLimit) {
		t.Fatal(e)
	}
	if e = s.ReserveCompactionForTesting(); !errors.Is(e, ErrLimit) || s.compactionReserve != 0 {
		t.Fatal(e)
	}
	s.usage = original
	residue := filepath.Join(root, "CURRENT.tmp")
	if e = os.WriteFile(residue, []byte("unpublished"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.CompactionAdmission(); !errors.Is(e, ErrCompactionInventory) {
		t.Fatal(e)
	}
	if e = s.ReserveCompactionForTesting(); !errors.Is(e, ErrCompactionInventory) || s.compactionReserve != 0 {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(residue); e != nil || string(b) != "unpublished" {
		t.Fatal("admission cleaned residue", e)
	}
}
