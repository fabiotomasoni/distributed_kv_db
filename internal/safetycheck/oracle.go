package safetycheck

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/statemachine"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// The local M01 machine is the approved sequential KV oracle. Session control
// below is independent of committed.Sessions and never reads its cache/results.
type referenceSession struct {
	Sequence, Index uint64
	Digest, Kind    string
	Result          statemachine.Result
}
type reference struct {
	calls    uint64
	kv       *statemachine.Machine
	sessions map[string]referenceSession
}

func newReference() *reference {
	return &reference{kv: statemachine.New(), sessions: map[string]referenceSession{}}
}
func (r *reference) apply(e storageformat.LogEntry) (checktrace.Result, error) {
	r.calls = 0
	if err := storageformat.ValidateEntry(e.Raw); err != nil {
		return checktrace.Result{}, err
	}
	// Explicit wire tags; node responses never enter this projection.
	var entry struct {
		Kind        string
		Index, Term string
		Command     json.RawMessage
	}
	if err := json.Unmarshal(e.Raw, &entry); err != nil {
		return checktrace.Result{}, err
	}
	var c struct {
		Key      string `json:"key"`
		Value    string `json:"value_b64"`
		New      string `json:"new_value_b64"`
		Client   string `json:"client_id"`
		Sequence uint64 `json:"sequence"`
		Expected *struct {
			Exists bool
			Value  string `json:"value_b64"`
		} `json:"expected"`
	}
	if entry.Kind != "noop" {
		if err := json.Unmarshal(entry.Command, &c); err != nil {
			return checktrace.Result{}, err
		}
	}
	index, err := strconv.ParseUint(entry.Index, 10, 64)
	if err != nil {
		return checktrace.Result{}, err
	}
	out := checktrace.Result{Original: index, Value: statemachine.Result{Code: statemachine.OK}}
	if entry.Kind == "noop" {
		return out, nil
	}
	cmd := statemachine.Command{Operation: statemachine.Operation(entry.Kind), Key: c.Key}
	if entry.Kind == "read" {
		cmd.Operation = statemachine.Get
		r.calls = 1
		out.Value = r.kv.Apply(cmd)
		return out, nil
	}
	hash, err := storageformat.CommandDigest(e.Raw)
	if err != nil {
		return out, err
	}
	digest := hex.EncodeToString(hash[:])
	old, known := r.sessions[c.Client]
	reject := func(code string) (checktrace.Result, error) {
		out.Value = statemachine.Result{Code: statemachine.Code(code)}
		return out, nil
	}
	if !known {
		if len(r.sessions) >= 1024 {
			return reject("SESSION_LIMIT")
		}
		if c.Sequence != 1 {
			return reject("SEQUENCE_GAP")
		}
	} else {
		switch {
		case c.Sequence < old.Sequence:
			return reject("STALE_SEQUENCE")
		case c.Sequence == old.Sequence:
			if old.Digest != digest || old.Kind != entry.Kind {
				return reject("REQUEST_CONFLICT")
			}
			return checktrace.Result{Original: old.Index, Value: old.Result}, nil
		case c.Sequence != old.Sequence+1:
			return reject("SEQUENCE_GAP")
		}
	}
	if entry.Kind == "put" {
		cmd.Value, _ = base64.StdEncoding.DecodeString(c.Value)
	}
	if entry.Kind == "cas" {
		cmd.Value, _ = base64.StdEncoding.DecodeString(c.New)
		cmd.Expected = &statemachine.Expectation{Exists: c.Expected.Exists}
		if c.Expected.Exists {
			cmd.Expected.Value, _ = base64.StdEncoding.DecodeString(c.Expected.Value)
		}
	}
	r.calls = 1
	out.Value = r.kv.Apply(cmd)
	out.Value.Value = nil
	r.sessions[c.Client] = referenceSession{c.Sequence, index, digest, entry.Kind, out.Value}
	return out, nil
}
func (r *reference) image(cluster, hash string, index, term uint64) storageformat.Snapshot {
	state := r.kv.CopyState()
	s := storageformat.Snapshot{ClusterID: cluster, ConfigHash: hash, Index: index, Term: term, LogicalBytes: state.LogicalBytes, KV: []storageformat.SnapshotKV{}, Sessions: []storageformat.SnapshotSession{}}
	for _, v := range state.Records {
		s.KV = append(s.KV, storageformat.SnapshotKV{Key: v.Key, Value: v.Value})
	}
	keys := make([]string, 0, len(r.sessions))
	for k := range r.sessions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := r.sessions[k]
		s.Sessions = append(s.Sessions, storageformat.SnapshotSession{ClientID: k, Sequence: v.Sequence, CommandSHA256: v.Digest, Kind: v.Kind, Result: storageformat.SnapshotResult{Code: string(v.Result.Code), Index: v.Index, Applied: v.Result.Applied, Deleted: v.Result.Deleted}})
	}
	return s
}
