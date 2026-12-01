package faultsim

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

const NSCommon = "MNS-COMMON-v1"
const NSProfileA = "MNS-A-v1"
const NSProfileB = "MNS-B-v1"
const NSVersion = "quorumkv-m13-namespace-v1"
const NSMaxBytes = 64 * 1024

// NSInode separates stable identity, file data and directory bindings. Initial
// scenario objects are synchronized; subsequent barriers are explicit events.
type NSInode struct {
	ID, Parent uint64
	Kind       string // file or directory; no symlinks, mounts or in-place overwrites
	Mode       uint32
	Data       []byte
	Names      map[string]uint64
}
type NSEvent struct {
	Call                     uint64
	Op, Phase, Result, Label string // invoke/result/state; success/failure/unknown
	Inode, Dir               uint64
	Name, To                 string
	Data                     []byte
	Written                  int // result of write, including a known partial write with failure
}
type NSFloor struct {
	After              int
	Term, Commit, Last uint64
	Vote               string
}

// Reference history is external to namespace choices. Expected contains complete
// logical images at legal checkpoints, generated from the independent history.
type NSReference struct {
	Config   json.RawMessage
	Entries  []json.RawMessage
	Expected map[uint64]storageformat.Snapshot
	Floors   []NSFloor
}
type NSScenario struct {
	Version         int
	ID              string
	Seed            uint64
	Initial         []NSInode
	Events          []NSEvent
	Root            uint64
	Protected       []uint64
	ReferencesKnown bool
	Reference       NSReference
}
type NSDataChoice struct {
	Length int
	Zero   []int
}
type NSChoice struct {
	Namespace map[uint64]uint8
	Data      map[uint64]NSDataChoice
	Unknown   map[uint64]bool
	Written   map[uint64]int
}
type NSImage struct {
	Root   uint64
	Inodes map[uint64]NSInode
}
type NSResult struct {
	GenerationErrors                                                 map[string]string
	TailBytes                                                        int64
	P1, P2                                                           bool
	Final, Staging                                                   []string
	Selected, Current, First, Classification, Materialization, AC016 string
	Commit, Last, Term, Base, Applied, Scheduled                     uint64
	Vote                                                             string
	Operational, PrimitiveError                                      string
	Quarantined, Uncertain                                           bool
	Logical                                                          storageformat.Snapshot
}
type NSCase struct {
	Cut        int
	Checkpoint json.RawMessage
	Invariants map[string]bool
	Choice     NSChoice
	Image      NSImage
	Trace      []Trace
	Result     NSResult
	SHA        string
}

// Separate envelope: old M12 v1 JSON, seed/draw semantics and fixtures retain
// their exact meaning. No ordinary node or existing CLI enables this profile.
type NSManifest struct {
	Version                                            int `json:"manifest_version"`
	Harness, Common, Profile, Model, Runtime, Platform string
	SourceRevision, SourceModified                     string
	Scenario                                           NSScenario
	Case                                               NSCase
	SHA                                                string
}

func (m NSManifest) Bytes() ([]byte, error) {
	m.Case.SHA = ""
	m.Case.SHA = digest(m.Case)
	m.SHA = ""
	m.SHA = digest(m)
	b, e := json.Marshal(m)
	if len(b) > MaxEvidence {
		return nil, ErrLimit
	}
	return b, e
}
func ReadNamespaceManifest(b []byte) (NSManifest, error) {
	var m NSManifest
	if e := decode(b, &m); e != nil {
		return m, e
	}
	caseCopy := m.Case
	caseCopy.SHA = ""
	if m.Case.Cut < 0 || m.Case.Cut > len(m.Scenario.Events) || len(m.Case.Trace) != m.Case.Cut || m.Case.SHA != digest(caseCopy) {
		return m, ErrInput
	}
	sha := m.SHA
	m.SHA = ""
	if sha != digest(m) || m.Version != 2 || m.Harness != NSVersion || m.Common != NSCommon || m.Runtime != runtime.Version() || m.Platform != runtime.GOOS+"/"+runtime.GOARCH || nsValidate(m.Scenario, m.Profile, m.Model) != nil {
		return m, ErrInput
	}
	m.SHA = sha
	return m, nil
}

// Shared event comparison with M12: first divergence, no new replay choices.
func compareTrace(saved []Trace, at int, t Trace) error {
	if at >= len(saved) || saved[at] != t {
		return fmt.Errorf("%w at event %d", ErrDivergence, at+1)
	}
	return nil
}
