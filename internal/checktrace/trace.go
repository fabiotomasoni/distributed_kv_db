// Package checktrace defines bounded diagnostic evidence, never database storage.
package checktrace

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/strictjson"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

const Version = 1
const MaxBytes = 10 * 1024 * 1024
const MaxEvents = 20000

var ErrEvidence = errors.New("checktrace: invalid or exhausted diagnostic evidence")

type Trace struct {
	Version                                            int
	ClusterID, ConfigHash, ReplayID, Model, Provenance string
	Profile                                            string `json:",omitempty"`
	Complete                                           bool
	Events                                             []Event
	SHA                                                string
}
type Event struct {
	RequestID, Fingerprint, Code            string             `json:",omitempty"`
	ObservedTerm                            uint64             `json:",omitempty"`
	Progress                                map[string]uint64  `json:",omitempty"`
	Attestation                             *PrefixAttestation `json:",omitempty"`
	KVCalls                                 *uint64            `json:",omitempty"`
	Role                                    string
	Sequence, At                            uint64
	Kind, Node, ClusterID                   string
	Incarnation, Epoch                      uint64
	Index, Term, Commit, Scheduled, Applied uint64
	Generation, PrefixSHA, Barrier, Outcome string
	Entry                                   *storageformat.LogEntry  `json:",omitempty"`
	State                                   *wal.State               `json:",omitempty"`
	Snapshot                                []byte                   `json:",omitempty"`
	Result                                  *Result                  `json:",omitempty"`
	KV                                      *statemachine.StateImage `json:",omitempty"`
	Wire, Request                           []byte                   `json:",omitempty"`
	RPC, Peer                               string
	Attempt                                 int
	Acknowledged                            bool
}
type Result struct {
	Original uint64
	Value    statemachine.Result
}

func (t Trace) Bytes() ([]byte, error) {
	if t.Version != Version || len(t.Events) > MaxEvents {
		return nil, ErrEvidence
	}
	t.SHA = ""
	raw, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(raw)
	t.SHA = hex.EncodeToString(h[:])
	raw, err = json.Marshal(t)
	if len(raw) > MaxBytes {
		return nil, ErrEvidence
	}
	return raw, err
}
func Read(raw []byte) (Trace, error) {
	var t Trace
	if len(raw) > MaxBytes {
		return t, ErrEvidence
	}
	if _, err := strictjson.Decode(raw, MaxBytes); err != nil {
		return t, ErrEvidence
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&t) != nil {
		return t, ErrEvidence
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return t, ErrEvidence
	}
	original := t.SHA
	b, err := t.Bytes()
	if err != nil {
		return t, err
	}
	var sealed Trace
	_ = json.Unmarshal(b, &sealed)
	if original == "" || original != sealed.SHA {
		return t, ErrEvidence
	}
	return t, nil
}

// PrefixDigest uses domain QKV-DIAGNOSTIC-PREFIX-v1, then for each canonical
// entry big-endian uint64 index, term, raw length, and raw bytes. It is not a
// quorum certificate. Missing or noncontiguous input cannot be hashed as proof.
func PrefixDigest(entries []storageformat.LogEntry, base uint64) (string, error) {
	if base != uint64(len(entries)) {
		return "", ErrEvidence
	}
	h := sha256.New()
	_, _ = h.Write([]byte("QKV-DIAGNOSTIC-PREFIX-v1\x00"))
	var b [8]byte
	for i, e := range entries {
		if e.Index != uint64(i)+1 || storageformat.ValidateEntry(e.Raw) != nil {
			return "", ErrEvidence
		}
		for _, v := range []uint64{e.Index, e.Term, uint64(len(e.Raw))} {
			binary.BigEndian.PutUint64(b[:], v)
			_, _ = h.Write(b[:])
		}
		_, _ = h.Write(e.Raw)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// PrefixAttestation binds a diagnostic claim to its producer context. Neither
// these checksums nor the outer trace checksum authenticate a malicious source.
type PrefixAttestation struct {
	ClusterID, ConfigHash, Node, Generation, Provenance string
	Incarnation, Epoch, Base, Term, Commit, Applied     uint64
	PrefixSHA, ImageSHA, StateSHA                       string
}

func StateDigest(state *wal.State) string {
	raw, _ := json.Marshal(state)
	h := sha256.New()
	_, _ = h.Write([]byte("QKV-DIAGNOSTIC-WALSTATE-v1\x00"))
	_, _ = h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}
func Attest(e Event, hash, provenance string) *PrefixAttestation {
	image := sha256.Sum256(e.Snapshot)
	return &PrefixAttestation{ClusterID: e.ClusterID, ConfigHash: hash, Node: e.Node, Generation: e.Generation, Provenance: provenance, Incarnation: e.Incarnation, Epoch: e.Epoch, Base: e.Index, Term: e.Term, Commit: e.Commit, Applied: e.Applied, PrefixSHA: e.PrefixSHA, ImageSHA: hex.EncodeToString(image[:]), StateSHA: StateDigest(e.State)}
}

// RequestID is diagnostic context only; it never enters a replicated command.
type requestKey struct{}

func WithRequest(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}
func Request(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	s, _ := ctx.Value(requestKey{}).(string)
	return s
}
