package wal

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
)

var ErrCompactionInventory = errors.New("wal: unclassified or incomplete compaction inventory")

// CompactionAdmission is a readonly, owned-writer check used only by the explicit
// trigger. It reads CURRENT even for base zero; old WALs count only toward quota.
// The worst-case new snapshot/WAL/control reservation uses existing format caps,
// never a new product threshold. B rechecks exact sizes under the final barrier.
func (s *Store) CompactionAdmission() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.compactionAdmissionOwned()
}

func (s *Store) compactionAdmissionOwned() (Status, error) {
	status := Status{s.generation, s.state.Sequence, s.state.HardState.Term, s.state.CommitIndex, s.state.LastIndex(), s.bytes, s.repairedTail, s.closed, s.failure != nil}
	if s.closed || s.failure != nil {
		return status, errors.Join(ErrFailed, s.failure)
	}
	if s.applicationVersion != 2 {
		return status, ErrTransition
	}
	if e := compactionInventory(s.root); e != nil {
		return status, e
	}
	identity, e := storagefs.ReadPrivate(filepath.Join(s.root, "IDENTITY"), storageformat.MaxManifest)
	if e != nil {
		return status, e
	}
	expected, e := identityBytesVersion(s.identity, 2)
	if e != nil || !bytes.Equal(identity, expected) {
		return status, ErrCorrupt
	}
	if _, _, e := s.selectedSnapshotOwned(); e != nil {
		return status, e
	}
	f, ok := s.file.(interface{ Stat() (os.FileInfo, error) })
	if !ok {
		return status, storagefs.ErrUnsafe
	}
	actual, e := f.Stat()
	if e != nil {
		return status, e
	}
	named, e := os.Lstat(filepath.Join(s.root, s.generation, "wal"))
	if e != nil {
		return status, e
	}
	st, ok := actual.Sys().(*syscall.Stat_t)
	if !ok || !os.SameFile(actual, named) || !named.Mode().IsRegular() || named.Mode().Perm()&0077 != 0 || st.Nlink != 1 || actual.Size() != s.bytes || s.bytes < 0 {
		return status, storagefs.ErrUnsafe
	}
	if s.managed != nil {
		if e := managedfs.GenerationRoom(s.root); e != nil {
			if errors.Is(e, managedfs.ErrGenerationCapacity) {
				return status, ErrLimit
			}
			return status, e
		}
	}
	used, e := s.usage(s.root)
	if e != nil {
		return status, e
	}
	reserve := int64(storageformat.MaxSnapshot) + MaxWALBytes + int64(storageformat.MaxManifest) + ControlReserve
	if used < 0 || used > MaxDirectoryBytes || reserve > MaxDirectoryBytes-used {
		return status, ErrLimit
	}
	return status, nil
}

// ReserveCompactionForTesting atomically rechecks admission and protects the
// existing format upper bound from concurrent Append. Volatile only; no files.
func (s *Store) ReserveCompactionForTesting() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.compactionReserve != 0 {
		return ErrTransition
	}
	if _, e := s.compactionAdmissionOwned(); e != nil {
		return e
	}
	s.compactionReserve = int64(storageformat.MaxSnapshot) + MaxWALBytes + int64(storageformat.MaxManifest)
	return nil
}

// ReleaseCompactionForTesting belongs to the actual joined G terminal, never
// to the caller's canceled waiter. It cannot heal a failed/closed writer.
func (s *Store) ReleaseCompactionForTesting() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.compactionReserve = 0
}

// Bounded membership check, not a retention rule or GC planner. Unclassified
// residue disarms compaction and remains untouched; authority errors stay fatal.
func compactionInventory(path string) (err error) {
	root, e := os.OpenRoot(path)
	if e != nil {
		return e
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	list := func(r *os.Root) ([]os.DirEntry, error) {
		f, e := r.Open(".")
		if e != nil {
			return nil, e
		}
		v, e := f.ReadDir(257)
		if errors.Is(e, io.EOF) {
			e = nil
		}
		e = errors.Join(e, f.Close())
		if len(v) > 256 {
			return nil, ErrCompactionInventory
		}
		return v, e
	}
	rows, e := list(root)
	if e != nil {
		return e
	}
	for _, row := range rows {
		name := row.Name()
		if name == "MANAGED" {
			if e := managedfs.Controls(path); e != nil {
				return e
			}
			continue
		}
		if name == "CURRENT" || name == "IDENTITY" || name == "LOCK" {
			continue
		}
		if !strings.HasPrefix(name, "gen-") {
			return ErrCompactionInventory
		}
		number, e := strconv.ParseUint(strings.TrimPrefix(name, "gen-"), 10, 64)
		if e != nil || number == 0 || name != "gen-"+strconv.FormatUint(number, 10) {
			return ErrCompactionInventory
		}
		st, e := root.Lstat(name)
		if e != nil {
			return e
		}
		if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
			return storagefs.ErrUnsafe
		}
		gen, e := root.OpenRoot(name)
		if e != nil {
			return e
		}
		bound, e := gen.Stat(".")
		if e != nil || !os.SameFile(st, bound) {
			_ = gen.Close()
			return storagefs.ErrUnsafe
		}
		children, e := list(gen)
		e = errors.Join(e, gen.Close())
		if e != nil {
			return e
		}
		if len(children) != 2 {
			return ErrCompactionInventory
		}
		for _, child := range children {
			if child.Name() != "snapshot" && child.Name() != "wal" {
				return ErrCompactionInventory
			}
		}
	}
	return nil
}

// ManagedGenerationRoom is checked before accepting another incoming image.
func (s *Store) ManagedGenerationRoom() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.managed == nil {
		return nil
	}
	if e := s.managed.Validate(s.root); e != nil {
		return e
	}
	e := managedfs.GenerationRoom(s.root)
	if errors.Is(e, managedfs.ErrGenerationCapacity) {
		return ErrLimit
	}
	return e
}
