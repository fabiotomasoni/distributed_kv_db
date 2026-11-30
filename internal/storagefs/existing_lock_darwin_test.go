//go:build darwin

package storagefs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineExistingLockGate1NeverCreatesAndExcludes(t *testing.T) {
	root, e := os.MkdirTemp("", "quorumkv-existing-lock-")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = AcquireExisting(root); !errors.Is(e, os.ErrNotExist) {
		t.Fatal(e)
	}
	if _, e = os.Lstat(filepath.Join(root, "LOCK")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("created missing LOCK", e)
	}
	if e = os.WriteFile(filepath.Join(root, "LOCK"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	before, e := os.Lstat(filepath.Join(root, "LOCK"))
	if e != nil {
		t.Fatal(e)
	}
	l, e := AcquireExisting(root)
	if e != nil {
		t.Fatal(e)
	}
	if other, e := AcquireExisting(root); !errors.Is(e, ErrLocked) {
		if other != nil {
			_ = other.Close()
		}
		t.Fatal("no exclusive lock", e)
	}
	if e = l.Close(); e != nil {
		t.Fatal(e)
	}
	after, e := os.Lstat(filepath.Join(root, "LOCK"))
	if e != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) || before.Mode() != after.Mode() {
		t.Fatal("LOCK changed", e)
	}
}
func TestOfflineExistingLockGate1RejectsLinks(t *testing.T) {
	for _, kind := range []string{"symlink", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			root, e := os.MkdirTemp("", "quorumkv-existing-link-")
			if e != nil {
				t.Fatal(e)
			}
			source := filepath.Join(root, "preserved")
			if e = os.WriteFile(source, nil, 0600); e != nil {
				t.Fatal(e)
			}
			if kind == "symlink" {
				e = os.Symlink("preserved", filepath.Join(root, "LOCK"))
			} else {
				e = os.Link(source, filepath.Join(root, "LOCK"))
			}
			if e != nil {
				t.Fatal(e)
			}
			if l, e := AcquireExisting(root); e == nil {
				_ = l.Close()
				t.Fatal("unsafe inode admitted")
			}
		})
	}
}
