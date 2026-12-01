package wal

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
)

// PublishedSnapshot rereads the selected durable image under continuous ownership.
// It never publishes, repairs, chooses an orphan or deletes a pinned generation.
func (s *Store) PublishedSnapshot() (string, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", nil, ErrClosed
	}
	if s.failure != nil {
		return "", nil, ErrFailed
	}
	if s.applicationVersion != 2 || s.state.BaseIndex == 0 {
		return "", nil, ErrSnapshot
	}
	return s.selectedSnapshotOwned()
}

// selectedSnapshotOwned also supports base zero for readonly admission.
// Caller holds Store.mu; it never repairs, creates or selects another authority.
func (s *Store) selectedSnapshotOwned() (string, []byte, error) {
	current, e := storagefs.ReadPrivate(filepath.Join(s.root, "CURRENT"), storageformat.MaxManifest)
	if e != nil {
		return "", nil, e
	}
	if e = storageformat.ValidateManifest("CURRENT", current); e != nil {
		return "", nil, e
	}
	var m struct {
		Generation string
		BaseIndex  string `json:"base_index"`
		BaseTerm   string `json:"base_term"`
	}
	if e = json.Unmarshal(current, &m); e != nil {
		return "", nil, e
	}
	if m.Generation != s.generation || m.BaseIndex != fmt.Sprint(s.state.BaseIndex) || m.BaseTerm != fmt.Sprint(s.state.BaseTerm) {
		return "", nil, ErrCorrupt
	}
	raw, e := storagefs.ReadPrivate(filepath.Join(s.root, s.generation, "snapshot"), storageformat.MaxSnapshot)
	if e != nil {
		return "", nil, e
	}
	// The immutable startup/adoption image was checked against CURRENT's digest.
	// Require exact CURRENT/image bytes too, including its checksum/digest binding.
	var digest struct {
		SHA string `json:"snapshot_sha256"`
	}
	_ = json.Unmarshal(current, &digest)
	if !bytes.Equal(raw, s.snapshotImage) {
		return "", nil, ErrCorrupt
	}
	image, e := storageformat.DecodeSnapshot(raw)
	if e != nil {
		return "", nil, e
	}
	if image.Index != s.state.BaseIndex || image.Term != s.state.BaseTerm || image.ClusterID != s.identity.ClusterID || image.ConfigHash != s.identity.ConfigHash || digest.SHA != snapshotDigest(raw) {
		return "", nil, ErrCorrupt
	}
	return s.generation, raw, nil
}

func snapshotDigest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// Directory is immutable ownership metadata for the temporary-only G guard.
func (s *Store) Directory() string { return s.root }
