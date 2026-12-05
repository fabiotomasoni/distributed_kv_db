//go:build darwin

package storagefs

import (
	"errors"
	"os"
	"syscall"
)

// AcquireExisting never creates, truncates or replaces LOCK. Callers still need
// a complete cooperative lifecycle/namespace ownership proof; flock is advisory.
// Descriptor and named identities must agree before and after acquisition.
func AcquireExisting(path string) (_ *Lock, err error) {
	if err = privateDirectory(path); err != nil {
		return nil, err
	}
	named, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if root != nil {
			err = errors.Join(err, root.Close())
		}
	}()
	bound, err := root.Stat(".")
	if err != nil || !os.SameFile(named, bound) {
		return nil, errors.Join(ErrUnsafe, err)
	}
	before, err := root.Lstat("LOCK")
	if err != nil {
		return nil, err
	}
	f, err := root.OpenFile("LOCK", os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	fail := func(e error) (*Lock, error) { return nil, errors.Join(e, f.Close()) }
	if err = regular(f); err != nil {
		return fail(err)
	}
	st, err := f.Stat()
	if err != nil || !os.SameFile(before, st) {
		return fail(errors.Join(ErrUnsafe, err))
	}
	if err = interrupted(func() error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = errors.Join(ErrLocked, err)
		}
		return fail(err)
	}
	after, err := root.Lstat("LOCK")
	if err != nil || !os.SameFile(st, after) {
		return fail(errors.Join(ErrUnsafe, err))
	}
	final, err := os.Lstat(path)
	if err != nil || !os.SameFile(bound, final) {
		return fail(errors.Join(ErrUnsafe, err))
	}
	// Close the directory before returning ownership: a failed close must not leak
	// the newly acquired flock through a discarded result.
	if err = root.Close(); err != nil {
		return fail(err)
	}
	root = nil
	return &Lock{file: f, root: path}, nil
}

// Check verifies the still-owned descriptor and stable named inode. The lock
// constructor establishes flock; the descriptor is private and Close serialized.
func (l *Lock) Check() error {
	if l == nil {
		return ErrClosed
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return ErrClosed
	}
	if e := privateDirectory(l.root); e != nil {
		return e
	}
	if e := regular(l.file); e != nil {
		return e
	}
	st, e := l.file.Stat()
	if e != nil {
		return e
	}
	named, e := os.Lstat(l.root + "/LOCK")
	if e != nil || !os.SameFile(st, named) {
		return ErrUnsafe
	}
	return nil
}
