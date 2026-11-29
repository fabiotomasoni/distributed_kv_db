//go:build darwin

package snapshot

import (
	"bytes"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
	"os"
	"path/filepath"
	"testing"
)

func TestCapturedLivePublicationCutMatrixRetainsBothGenerations(t *testing.T) {
	image, _ := diskCaptures(t)
	cuts := []string{"generation.before-create", "snapshot.before-create", "snapshot.written", "snapshot.synced", "wal.before-create", "wal.written", "wal.synced", "generation.before-rename", "generation.renamed", "current.before-publication", "current.before-create", "current.written", "current.synced", "current.before-rename", "current.renamed", "current.directory-synced"}
	for _, cut := range cuts {
		t.Run(cut, func(t *testing.T) {
			root := seededRoot(t)
			original := sourceFiles(t, root)
			p := diskOwner(t, root)
			d, e := p.Recover(deadline(t))
			if e != nil {
				t.Fatal(e)
			}
			want := fullReplayReference(t, d.Log)
			injected := errors.New("received-generation " + cut)
			p.ops.cut = func(stage string) error {
				if stage == cut {
					return injected
				}
				return nil
			}
			if generation, e := p.publishCapturedOwned(deadline(t), image, d.Log); !errors.Is(e, injected) || generation != "" {
				t.Fatal(generation, e)
			}
			_ = p.Close()
			q := diskOwner(t, root)
			selected, e := q.Recover(deadline(t))
			if e != nil {
				t.Fatal(e)
			}
			if (selected.Generation == "gen-2") != (cut == "current.renamed" || cut == "current.directory-synced") {
				t.Fatal(selected.Generation)
			}
			assertLogicalRows(t, want, recoveredImage(t, q))
			assertSourceFiles(t, root, original)
		})
	}
}
func TestCapturedLiveGenerationFileFailuresAndInvalidManifestNeverPublish(t *testing.T) {
	image, _ := diskCaptures(t)
	for _, target := range []string{"snapshot", "wal", "CURRENT.tmp"} {
		for _, mode := range []string{"partial", "sync", "close", "corrupt"} {
			t.Run(target+"/"+mode, func(t *testing.T) {
				root := seededRoot(t)
				original := sourceFiles(t, root)
				p := diskOwner(t, root)
				d, e := p.Recover(deadline(t))
				if e != nil {
					t.Fatal(e)
				}
				old := readBytes(t, filepath.Join(root, "CURRENT"))
				create := p.ops.create
				p.ops.create = func(path string) (durableFile, error) {
					f, e := create(path)
					if e != nil {
						return nil, e
					}
					if filepath.Base(path) == target {
						return &faultyDiskFile{durableFile: f, mode: mode}, nil
					}
					return f, nil
				}
				if generation, e := p.publishCapturedOwned(deadline(t), image, d.Log); e == nil || generation != "" {
					t.Fatal(generation, e)
				}
				if !bytes.Equal(old, readBytes(t, filepath.Join(root, "CURRENT"))) {
					t.Fatal("invalid received generation selected")
				}
				assertSourceFiles(t, root, original)
			})
		}
	}
	root := seededRoot(t)
	p := diskOwner(t, root)
	d, e := p.Recover(deadline(t))
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "CURRENT"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if generation, e := p.publishCapturedOwned(deadline(t), image, d.Log); e == nil || generation != "" {
		t.Fatal("invalid source manifest ignored", e)
	}
	if _, e = os.Stat(filepath.Join(root, "gen-2.tmp")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("manifest error wrote staging")
	}
}

func TestCapturedLiveQuotaBoundaryAndBorrowedOwnerValidation(t *testing.T) {
	image, _ := diskCaptures(t)
	root := seededRoot(t)
	p := diskOwner(t, root)
	d, e := p.Recover(deadline(t))
	if e != nil {
		t.Fatal(e)
	}
	old := readBytes(t, filepath.Join(root, "CURRENT"))
	p.ops.usage = func(string) (int64, error) { return wal.MaxDirectoryBytes - wal.ControlReserve, nil }
	if _, e = p.publishCapturedOwned(deadline(t), image, d.Log); !errors.Is(e, wal.ErrLimit) {
		t.Fatal(e)
	}
	if !bytes.Equal(old, readBytes(t, filepath.Join(root, "CURRENT"))) {
		t.Fatal("quota published")
	}
	raw := imageBytes(t, image)
	if _, e = PublishCaptured(deadline(t), cfg(t), root, nil, d.Log, raw); !errors.Is(e, ErrBoundary) {
		t.Fatal(e)
	}
	changed := d.Log
	changed.Sequence++
	if _, e = p.publishCapturedOwned(deadline(t), image, changed); !errors.Is(e, ErrBoundary) {
		t.Fatal("stale final WAL accepted", e)
	}
	image.ConfigHash = "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	if _, e = p.publishCapturedOwned(deadline(t), image, d.Log); !errors.Is(e, ErrProfile) {
		t.Fatal(e)
	}
}
