package faultsim

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/committed"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func nsContext(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	return c
}
func nsJSON(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return b
}
func nsFrame(t *testing.T, seq uint64, v any) []byte {
	t.Helper()
	b, e := storageformat.EncodeFrame(seq, nsJSON(v))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func nsEntry(t *testing.T, index uint64, kind, key, value string, client int, expected any) json.RawMessage {
	t.Helper()
	o := map[string]any{"index": fmt.Sprint(index), "term": "2", "kind": kind}
	cmd := map[string]any{"key": key}
	if kind != "read" && kind != "noop" {
		cmd["client_id"] = fmt.Sprintf("%032x", client)
		cmd["sequence"] = 1
	}
	if kind == "put" {
		cmd["value_b64"] = base64.StdEncoding.EncodeToString([]byte(value))
	}
	if kind == "cas" {
		cmd["expected"] = expected
		cmd["new_value_b64"] = base64.StdEncoding.EncodeToString([]byte(value))
	}
	if kind != "noop" {
		o["command"] = cmd
	}
	b := nsJSON(o)
	if e := storageformat.ValidateEntry(b); e != nil {
		t.Fatal(e)
	}
	return b
}
func nsFixture(t *testing.T) NSScenario {
	t.Helper()
	raw, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Configuration json.RawMessage
		Identity      string `json:"identity_json"`
	}
	if e = json.Unmarshal(raw, &f); e != nil {
		t.Fatal(e)
	}
	c, e := config.Parse(f.Configuration)
	if e != nil {
		t.Fatal(e)
	}
	entries := []json.RawMessage{
		nsEntry(t, 1, "put", "y", "A", 1, nil),
		nsEntry(t, 2, "cas", "x", "A", 2, map[string]any{"exists": false}),
		nsEntry(t, 3, "cas", "x", "B", 3, map[string]any{"exists": true, "value_b64": "Wg=="}),
		nsEntry(t, 4, "delete", "y", "", 4, nil),
		nsEntry(t, 5, "put", "x", "D", 5, nil),
		nsEntry(t, 6, "cas", "x", "A", 2, map[string]any{"exists": false}),
		nsEntry(t, 7, "put", "speculative", "BAD", 6, nil),
		nsEntry(t, 8, "read", "x", "", 0, nil),
		nsEntry(t, 9, "noop", "", "", 0, nil),
	}
	empty, e := storageformat.EncodeSnapshot(storageformat.Snapshot{ClusterID: c.ClusterID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	// The independently fixed operation history is encoded by production codecs.
	// Snapshot expectation has no dependence on inode/survival choices.
	log := append(nsFrame(t, 1, map[string]any{"hard_state": map[string]any{"current_term": "4", "voted_for": "n2"}, "commit_index": "0"}), nsFrame(t, 2, map[string]any{"replace_suffix": map[string]any{"from_index": "1", "entries": entries}, "commit_index": "6"})...)
	replay, e := wal.Replay(bytes.NewReader(log), 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	images := map[uint64]storageformat.Snapshot{}
	bytesAt := map[uint64][]byte{0: empty}
	for _, index := range []uint64{4, 6, 8} {
		state := replay.State
		state.CommitIndex = index
		im, e := nsRecover(nsContext(t), c, empty, state)
		if e != nil {
			t.Fatal(e)
		}
		images[index] = im
		b, e := storageformat.EncodeSnapshot(im)
		if e != nil {
			t.Fatal(e)
		}
		bytesAt[index] = b
	}
	if len(images[6].KV) != 1 || images[6].KV[0].Key != "x" || string(images[6].KV[0].Value) != "D" || len(images[6].Sessions) != 5 {
		t.Fatal("independent KV/session golden")
	}
	success, failed, deleted := false, false, false
	for _, s := range images[6].Sessions {
		if s.ClientID == fmt.Sprintf("%032x", 2) {
			success = s.Kind == "cas" && s.Sequence == 1 && s.CommandSHA256 == "43f85599124445c97aecc2d0b9da8b7d972bca1f2167cea6d01dac31c17ca33e" && s.Result.Applied && s.Result.Index == 2
		}
		if s.ClientID == fmt.Sprintf("%032x", 3) {
			failed = s.Kind == "cas" && !s.Result.Applied && s.Result.Index == 3
		}
		if s.ClientID == fmt.Sprintf("%032x", 4) {
			deleted = s.Result.Deleted && s.Result.Index == 4
		}
	}
	if !success || !failed || !deleted {
		t.Fatal("independent original CAS/DELETE outcomes")
	}
	s := NSScenario{Version: 1, ID: "snapshot-publication-small", Seed: 13, Root: 1, ReferencesKnown: true, Reference: NSReference{Config: f.Configuration, Entries: entries, Expected: images, Floors: []NSFloor{{After: 0, Term: 4, Vote: "n2", Commit: 6, Last: 9}}}}
	root := NSInode{ID: 1, Kind: "directory", Mode: 0700, Names: map[string]uint64{"IDENTITY": 2, "CURRENT": 3, "LOCK": 4}}
	s.Initial = []NSInode{root, {ID: 2, Parent: 1, Kind: "file", Mode: 0600, Data: []byte(f.Identity)}, {ID: 4, Parent: 1, Kind: "file", Mode: 0600}}
	for g, index := range []uint64{0, 4, 6} {
		id := uint64(10 + g*3)
		name := fmt.Sprint("gen-", g+1)
		root.Names[name] = id
		var w []byte
		if index == 0 {
			w = log
		} else {
			w = nsFrame(t, 1, map[string]any{"hard_state": map[string]any{"current_term": "4", "voted_for": "n2"}, "commit_index": fmt.Sprint(index)})
			w = append(w, nsFrame(t, 2, map[string]any{"replace_suffix": map[string]any{"from_index": fmt.Sprint(index + 1), "entries": entries[index:]}, "commit_index": "6"})...)
		}
		s.Initial = append(s.Initial, NSInode{ID: id, Parent: 1, Kind: "directory", Mode: 0700, Names: map[string]uint64{"snapshot": id + 1, "wal": id + 2}}, NSInode{ID: id + 1, Parent: id, Kind: "file", Mode: 0600, Data: bytesAt[index]}, NSInode{ID: id + 2, Parent: id, Kind: "file", Mode: 0600, Data: w})
	}
	hash := sha256.Sum256(bytesAt[6])
	cur, e := storageformat.SealManifest("CURRENT", nsJSON(map[string]any{"format_version": 1, "generation": "gen-3", "snapshot_sha256": fmt.Sprintf("%x", hash), "base_index": "6", "base_term": "2"}))
	if e != nil {
		t.Fatal(e)
	}
	s.Initial = append(s.Initial, NSInode{ID: 3, Parent: 1, Kind: "file", Mode: 0600, Data: cur})
	s.Protected = []uint64{1, 2, 3, 4, 13, 14, 15, 16, 17, 18}
	return s
}
func nsCall(s *NSScenario, op string, inode, dir uint64, name, to string, data []byte, result string) {
	call := uint64(len(s.Events) + 1)
	label := fmt.Sprintf("%s-%d", op, call)
	s.Events = append(s.Events, NSEvent{Call: call, Op: op, Phase: "invoke", Label: label, Inode: inode, Dir: dir, Name: name, To: to, Data: data}, NSEvent{Call: call, Op: op, Phase: "result", Label: label + "-result", Result: result, Written: len(data)})
}
func nsState(s *NSScenario, op string, id uint64) {
	s.Events = append(s.Events, NSEvent{Op: op, Phase: "state", Label: op, Inode: id})
}
func nsRun(t *testing.T, s NSScenario, profile, model string, cut int, c NSChoice) NSManifest {
	t.Helper()
	m, e := RunNamespace(nsContext(t), s, profile, model, cut, c)
	if e != nil {
		t.Fatal(e)
	}
	if m.Case.Result.P2 && !m.Case.Result.P1 {
		t.Fatal("P2 => P1")
	}
	return m
}

func TestNamespaceOracleAndReplay(t *testing.T) {
	s := nsFixture(t)
	nsCall(&s, "create", 30, 1, "scratch", "", nil, "success")
	nsCall(&s, "write", 30, 0, "", "", []byte{9, 8, 7}, "success")
	for _, profile := range []string{NSProfileA, NSProfileB} {
		for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
			for cut := 0; cut <= len(s.Events); cut++ {
				m := nsRun(t, s, profile, model, cut, NSChoice{})
				if !m.Case.Result.P2 {
					t.Fatal(m.Case.Result)
				}
				b, e := m.Bytes()
				if e != nil {
					t.Fatal(e)
				}
				parsed, e := ReadNamespaceManifest(b)
				if e != nil {
					t.Fatal(e)
				}
				got, e := ReplayNamespace(nsContext(t), parsed)
				if e != nil || got.Case.SHA != m.Case.SHA {
					t.Fatal(e)
				}
				bad := parsed
				bad.Case.Trace = append([]Trace(nil), parsed.Case.Trace...)
				if len(bad.Case.Trace) > 0 {
					bad.Case.Trace[0].Detail = "altered"
					if _, e = ReplayNamespace(nsContext(t), bad); !errors.Is(e, ErrDivergence) {
						t.Fatal("missing first divergence", e)
					}
				}
			}
		}
	}
}
func TestNamespaceBytesAndBarriers(t *testing.T) {
	s := nsFixture(t)
	nsCall(&s, "create", 30, 1, "scratch", "", nil, "success")
	nsCall(&s, "write", 30, 0, "", "", []byte{9, 8, 7}, "success")
	v, _, e := nsBuild(s, len(s.Events), NSChoice{}, "SystemCrashModel")
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	for length := 0; length <= 3; length++ {
		for mask := 0; mask < 1<<length; mask++ {
			z := []int{}
			for j := 0; j < length; j++ {
				if mask&(1<<j) != 0 {
					z = append(z, j)
				}
			}
			im, e := nsCrash(v, NSChoice{Data: map[uint64]NSDataChoice{30: {Length: length, Zero: z}}}, NSProfileA, "SystemCrashModel")
			if e != nil || len(im.Inodes[30].Data) != length {
				t.Fatal(e)
			}
			count++
		}
	}
	if count != 15 {
		t.Fatal(count)
	} // exact enumeration only for this three-byte tail
	nsCall(&s, "file_sync", 30, 0, "", "", nil, "success")
	m := nsRun(t, s, NSProfileA, "SystemCrashModel", len(s.Events), NSChoice{})
	if m.Case.Image.Inodes[1].Names["scratch"] != 0 || !bytes.Equal(m.Case.Image.Inodes[30].Data, []byte{9, 8, 7}) {
		t.Fatal("File.Sync synthesized a name checkpoint")
	}
	nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
	nsCall(&s, "write", 30, 0, "", "", []byte{6, 5}, "success")
	m = nsRun(t, s, NSProfileA, "SystemCrashModel", len(s.Events), NSChoice{Data: map[uint64]NSDataChoice{30: {Length: 5, Zero: []int{3}}}})
	if m.Case.Image.Inodes[1].Names["scratch"] != 30 || !bytes.Equal(m.Case.Image.Inodes[30].Data, []byte{9, 8, 7, 0, 5}) {
		t.Fatal("directory sync changed file barrier")
	}
	if _, e = RunNamespace(nsContext(t), s, NSProfileA, "SystemCrashModel", len(s.Events), NSChoice{Data: map[uint64]NSDataChoice{30: {Length: 2}}}); e == nil {
		t.Fatal("lost synchronized bytes")
	}
	nsCall(&s, "create", 31, 1, "other", "", nil, "success")
	nsCall(&s, "write", 31, 0, "", "", []byte{4, 3}, "success")
	m = nsRun(t, s, NSProfileA, "SystemCrashModel", len(s.Events), NSChoice{Data: map[uint64]NSDataChoice{30: {Length: 3}, 31: {Length: 2, Zero: []int{1}}}})
	if len(m.Case.Image.Inodes[30].Data) != 3 || !bytes.Equal(m.Case.Image.Inodes[31].Data, []byte{4, 0}) {
		t.Fatal("coupled file survival")
	}
}
func TestNamespaceRenameProfiles(t *testing.T) {
	for _, preexisting := range []bool{false, true} {
		for _, q := range []bool{false, true} {
			s := nsFixture(t)
			nsCall(&s, "create", 30, 1, "source", "", nil, "success")
			if preexisting {
				nsCall(&s, "create", 31, 1, "dest", "", nil, "success")
			}
			if q {
				nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
			}
			nsCall(&s, "rename", 0, 1, "source", "dest", nil, "success")
			rename := s.Events[len(s.Events)-2].Call
			for _, profile := range []string{NSProfileA, NSProfileB} {
				max := 2
				if profile == NSProfileB {
					max = 8
				}
				for mask := 0; mask < max; mask++ {
					if profile == NSProfileB && !preexisting && mask&2 != 0 {
						continue
					}
					for source := 0; source < 2; source++ {
						if q && source == 0 {
							continue
						}
						c := NSChoice{Namespace: map[uint64]uint8{rename: uint8(mask), 1: uint8(source)}}
						if preexisting && !q {
							c.Namespace[3] = 1
						}
						m := nsRun(t, s, profile, "SystemCrashModel", len(s.Events), c)
						names := m.Case.Image.Inodes[1].Names
						var wantS, wantT uint64
						if q || source == 1 {
							wantS = 30
						}
						if preexisting {
							wantT = 31
						}
						if profile == NSProfileA {
							if mask == 1 {
								wantS = 0
								wantT = 30
							}
						} else {
							if mask&1 != 0 {
								wantS = 0
							}
							if mask&4 != 0 {
								wantT = 30
							} else if mask&2 != 0 {
								wantT = 0
							}
						}
						if names["source"] != wantS || names["dest"] != wantT {
							t.Fatalf("relation %s q%v m%d %#v", profile, q, mask, names)
						}
					}
				}
			}
			nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
			m := nsRun(t, s, NSProfileB, "SystemCrashModel", len(s.Events), NSChoice{})
			if m.Case.Image.Inodes[1].Names["dest"] != 30 || m.Case.Image.Inodes[1].Names["source"] != 0 {
				t.Fatal("postrename checkpoint")
			}
		}
	}
}
func TestNamespacePrimitiveMatrix(t *testing.T) {
	for _, kind := range []string{"A", "B-close-failure", "B-close-unknown", "C", "D", "E", "H"} {
		t.Run(kind, func(t *testing.T) {
			s := nsFixture(t)
			nsCall(&s, "write", 18, 0, "", "", []byte{1, 2, 3}, "success")
			if kind != "E" {
				result := "success"
				if kind == "C" {
					result = "failure"
				}
				if kind == "D" {
					result = "unknown"
				}
				nsCall(&s, "file_sync", 18, 0, "", "", nil, result)
			} else {
				nsCall(&s, "validate", 18, 0, "", "", nil, "failure")
			}
			if kind != "C" && kind != "D" && kind != "E" {
				result := "success"
				if kind == "B-close-failure" {
					result = "failure"
				}
				if kind == "B-close-unknown" {
					result = "unknown"
				}
				nsCall(&s, "close", 18, 0, "", "", nil, result)
				if kind == "H" {
					nsCall(&s, "validate", 18, 0, "", "", nil, "failure")
				}
			}
			for _, unknown := range []bool{false, true} {
				choice := NSChoice{Unknown: map[uint64]bool{3: unknown}}
				v, _, e := nsBuild(s, len(s.Events), choice, "SystemCrashModel")
				if e != nil {
					t.Fatal(e)
				}
				want := len(v.Image.Inodes[18].Data)
				guaranteed := kind == "A" || strings.HasPrefix(kind, "B") || kind == "H" || kind == "D" && unknown
				if guaranteed && v.Synced[18] != want || !guaranteed && v.Synced[18] == want {
					t.Fatal("Sync/Close checkpoint", kind)
				}
				if kind != "A" && !v.Failed {
					t.Fatal("operation success synthesized")
				}
			}
		})
	}
}

func nsCleanupScenario(t *testing.T) NSScenario {
	s := nsFixture(t)
	s.ID = "cleanup-small"
	for _, op := range []string{"gc_plan", "gc_revalidate", "gc_retire"} {
		nsState(&s, op, 10)
	}
	nsCall(&s, "unlink", 0, 10, "wal", "", nil, "success")
	nsCall(&s, "dir_sync", 10, 0, "", "", nil, "success")
	nsCall(&s, "unlink", 0, 10, "snapshot", "", nil, "success")
	nsCall(&s, "dir_sync", 10, 0, "", "", nil, "success")
	nsCall(&s, "rmdir", 0, 1, "gen-1", "", nil, "success")
	nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
	return s
}
func TestNamespaceCleanupAndRetirement(t *testing.T) {
	s := nsCleanupScenario(t)
	for cut := 0; cut <= len(s.Events); cut++ {
		for mask := 0; mask < 8; mask++ {
			c := NSChoice{Namespace: map[uint64]uint8{4: uint8(mask & 1), 8: uint8((mask >> 1) & 1), 12: uint8((mask >> 2) & 1)}}
			m := nsRun(t, s, NSProfileA, "SystemCrashModel", cut, c)
			if !m.Case.Result.P2 {
				t.Fatal(m.Case.Result)
			}
			g := m.Case.Image.Inodes[10]
			if cut >= 7 && g.Names["wal"] != 0 {
				t.Fatal("durable absence resurrected")
			}
			if cut >= 11 && len(g.Names) != 0 {
				t.Fatal("generation not durably empty")
			}
			if cut == 15 && m.Case.Image.Inodes[1].Names["gen-1"] != 0 {
				t.Fatal("root barrier")
			}
		}
	}
	// F/G: returned unlink failure before Sync; successful Sync followed by error.
	for _, after := range []int{5, 7} {
		v := s
		v.Events = append([]NSEvent(nil), s.Events[:after]...)
		v.Events = append(v.Events, NSEvent{Op: "aggregate", Phase: "state", Result: "failure", Label: "aggregate-failure"})
		state, _, e := nsBuild(v, len(v.Events), NSChoice{}, "SystemCrashModel")
		if e != nil || !state.Quarantined {
			t.Fatal("F/G quarantine", e)
		}
		for mask := uint8(0); mask < 2; mask++ {
			im, e := nsCrash(state, NSChoice{Namespace: map[uint64]uint8{4: mask}}, NSProfileA, "SystemCrashModel")
			if e != nil {
				t.Fatal(e)
			}
			if after == 7 && im.Inodes[10].Names["wal"] != 0 {
				t.Fatal("G lost barrier")
			}
		}
	}
	for _, op := range []string{"pin", "writer_acquire", "publication_acquire"} {
		bad := s
		bad.Events = append([]NSEvent(nil), s.Events[:1]...)
		nsState(&bad, op, 10)
		bad.Events = append(bad.Events, s.Events[1:3]...)
		if _, _, e := nsBuild(bad, len(bad.Events), NSChoice{}, "SystemCrashModel"); e == nil {
			t.Fatal("stale plan admitted", op)
		}
	}
	bad := s
	bad.Events = append([]NSEvent(nil), s.Events[:3]...)
	nsState(&bad, "pin", 10)
	if _, _, e := nsBuild(bad, len(bad.Events), NSChoice{}, "SystemCrashModel"); e == nil {
		t.Fatal("retired pin admitted")
	}
	bad = s
	bad.Protected = append(append([]uint64(nil), s.Protected...), 12)
	if _, _, e := nsBuild(bad, 3, NSChoice{}, "SystemCrashModel"); e == nil {
		t.Fatal("protected WAL retirement")
	}
	bad = s
	bad.Events = append([]NSEvent(nil), s.Events[:5]...)
	bad.Events = append(bad.Events, s.Events[7:9]...)
	if _, _, e := nsBuild(bad, len(bad.Events), NSChoice{}, "SystemCrashModel"); e == nil {
		t.Fatal("second unlink without first barrier")
	}
}
func nsPublication(t *testing.T) NSScenario {
	s := nsFixture(t)
	s.ID = "publication-small"
	byID := nsInitial(s).Image.Inodes
	rawSnap := byID[17].Data
	rawWAL := byID[18].Data
	current := byID[3].Data
	s.Initial = nil
	for id, n := range byID {
		if id >= 16 && id <= 18 {
			continue
		}
		if id == 1 {
			delete(n.Names, "gen-3")
		}
		if id == 3 {
			hash := sha256.Sum256(byID[14].Data)
			n.Data, _ = storageformat.SealManifest("CURRENT", nsJSON(map[string]any{"format_version": 1, "generation": "gen-2", "snapshot_sha256": fmt.Sprintf("%x", hash), "base_index": "4", "base_term": "2"}))
		}
		s.Initial = append(s.Initial, n)
	}
	// Deterministic initial ordering is part of evidence, never Go map iteration.
	for i := range s.Initial {
		for j := i + 1; j < len(s.Initial); j++ {
			if s.Initial[j].ID < s.Initial[i].ID {
				s.Initial[i], s.Initial[j] = s.Initial[j], s.Initial[i]
			}
		}
	}
	nsState(&s, "capture", 0)
	nsCall(&s, "mkdir", 30, 1, "gen-3.tmp", "", nil, "success")
	nsCall(&s, "create", 31, 30, "snapshot", "", nil, "success")
	nsCall(&s, "write", 31, 0, "", "", rawSnap, "success")
	nsCall(&s, "file_sync", 31, 0, "", "", nil, "success")
	nsCall(&s, "close", 31, 0, "", "", nil, "success")
	nsCall(&s, "validate", 31, 0, "", "", nil, "success")
	nsCall(&s, "create", 32, 30, "wal", "", nil, "success")
	nsCall(&s, "write", 32, 0, "", "", rawWAL, "success")
	nsCall(&s, "file_sync", 32, 0, "", "", nil, "success")
	nsCall(&s, "close", 32, 0, "", "", nil, "success")
	nsCall(&s, "validate", 32, 0, "", "", nil, "success")
	nsCall(&s, "dir_sync", 30, 0, "", "", nil, "success")
	nsCall(&s, "rename", 0, 1, "gen-3.tmp", "gen-3", nil, "success")
	nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
	nsCall(&s, "create", 33, 1, "CURRENT.tmp", "", nil, "success")
	nsCall(&s, "write", 33, 0, "", "", current, "success")
	nsCall(&s, "file_sync", 33, 0, "", "", nil, "success")
	nsCall(&s, "close", 33, 0, "", "", nil, "success")
	nsCall(&s, "validate", 33, 0, "", "", nil, "success")
	nsCall(&s, "rename", 0, 1, "CURRENT.tmp", "CURRENT", nil, "success")
	nsCall(&s, "dir_sync", 1, 0, "", "", nil, "success")
	for _, op := range []string{"publication", "writer_open", "writer_adopt", "old_closed", "core_handoff", "terminal"} {
		nsState(&s, op, 0)
	}
	return s
}

// One image is written only into a fresh private temporary tree. No alias is
// synthesized with hard links, no manifest is rewritten to force recovery.
func nsMaterialize(t *testing.T, s NSScenario, m NSManifest) {
	t.Helper()
	_, alias, e := nsLayout(m.Case.Image)
	if e != nil {
		t.Fatal(e)
	}
	if alias {
		t.Fatal("attempt to materialize alias")
	}
	root := t.TempDir()
	if e = os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	var walk func(uint64, string)
	walk = func(id uint64, path string) {
		n := m.Case.Image.Inodes[id]
		if n.Kind == "file" {
			if e := os.WriteFile(path, n.Data, os.FileMode(n.Mode)); e != nil {
				t.Fatal(e)
			}
			return
		}
		if path != root {
			if e := os.Mkdir(path, os.FileMode(n.Mode)); e != nil {
				t.Fatal(e)
			}
		}
		for name, kid := range n.Names {
			walk(kid, filepath.Join(path, name))
		}
	}
	walk(m.Case.Image.Root, root)
	c, _ := config.Parse(s.Reference.Config)
	store, e := wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		if m.Case.Result.P2 {
			t.Fatal("real recovery rejects abstract PASS", e)
		}
		return
	}
	defer store.Close()
	im := store.SnapshotImage()
	state := store.State()
	logical, e := nsRecover(nsContext(t), c, im, state)
	if e != nil {
		if m.Case.Result.P2 {
			t.Fatal(e)
		}
		return
	}
	decoded, _ := storageformat.DecodeSnapshot(im)
	realP2 := nsCheckHistory(s, m.Case.Cut, nsPair{Image: im, Snapshot: decoded, State: state, Logical: logical}) == nil
	if realP2 != m.Case.Result.P2 {
		t.Fatal("real/abstract authoritative predicate mismatch")
	}
	if m.Case.Result.P2 {
		if store.Status().RepairedTailBytes != m.Case.Result.TailBytes {
			t.Fatal("tail repair policy mismatch")
		}
		a, _ := storageformat.EncodeSnapshot(logical)
		b, _ := storageformat.EncodeSnapshot(m.Case.Result.Logical)
		if !bytes.Equal(a, b) || state.CommitIndex != m.Case.Result.Commit || state.LastIndex() != m.Case.Result.Last || state.HardState.Term != m.Case.Result.Term || state.HardState.Vote != m.Case.Result.Vote {
			t.Fatal("real/abstract mismatch")
		}
	}
}
func TestNamespaceOracleNegativeControls(t *testing.T) {
	s := nsFixture(t)
	initial := nsInitial(s).Image
	for _, kind := range []string{"01-missing-generation", "02-incomplete-generation", "03-required-WAL", "04-hard-state-regression", "10-speculative-apply", "11-CAS-result-loss", "12-fallback"} {
		t.Run(kind, func(t *testing.T) {
			s := s
			s.Reference.Floors = append([]NSFloor(nil), s.Reference.Floors...)
			im := nsClone(initial)
			switch kind {
			case "01-missing-generation":
				n := im.Inodes[1]
				delete(n.Names, "gen-3")
				im.Inodes[1] = n
			case "02-incomplete-generation":
				n := im.Inodes[16]
				delete(n.Names, "snapshot")
				im.Inodes[16] = n
			case "03-required-WAL":
				n := im.Inodes[16]
				delete(n.Names, "wal")
				im.Inodes[16] = n
			case "04-hard-state-regression":
				s.Reference.Floors = append(append([]NSFloor(nil), s.Reference.Floors...), NSFloor{After: 0, Term: 5, Vote: "n3", Commit: 6, Last: 9})
			case "10-speculative-apply", "11-CAS-result-loss":
				c, _ := config.Parse(s.Reference.Config)
				links, _, _ := nsLayout(im)
				p, e := nsPairAt(nsContext(t), c, im, "gen-3", links)
				if e != nil {
					t.Fatal(e)
				}
				if kind == "10-speculative-apply" {
					state := p.State
					state.CommitIndex = 7
					p.Logical, e = nsRecover(nsContext(t), c, p.Image, state)
					if e != nil {
						t.Fatal(e)
					}
				} else {
					p.Logical.Sessions = p.Logical.Sessions[:len(p.Logical.Sessions)-1]
				}
				if nsCheckHistory(s, 0, p) == nil {
					t.Fatal("oracle accepted corrupt application")
				}
				return
			case "12-fallback":
				n := im.Inodes[1]
				delete(n.Names, "gen-3")
				im.Inodes[1] = n
				if p, e := nsRead(im, 1, "gen-2"); e != nil || p.ID != 13 {
					t.Fatal("missing valid B")
				}
			}
			out := nsOracle(nsContext(t), s, 0, im)
			if out.P2 || !out.P1 {
				t.Fatal(out)
			}
			m := NSManifest{Case: NSCase{Image: im, Result: out}}
			nsMaterialize(t, s, m)
		})
	}
	t.Run("05-rename-without-barrier", func(t *testing.T) {
		v := nsFixture(t)
		nsCall(&v, "rename", 0, 1, "CURRENT", "old-current", nil, "success")
		m := nsRun(t, v, NSProfileA, "SystemCrashModel", 2, NSChoice{})
		if _, e := nsRead(m.Case.Image, 1, "CURRENT"); e != nil {
			t.Fatal("rename forced durable")
		}
		m.Case.Image.Inodes[1].Names["CURRENT"] = 0
		if _, e := ReplayNamespace(nsContext(t), m); !errors.Is(e, ErrDivergence) {
			t.Fatal(e)
		}
	})
	t.Run("06-resurrect-durable-absence", func(t *testing.T) {
		v := nsCleanupScenario(t)
		m := nsRun(t, v, NSProfileA, "SystemCrashModel", 7, NSChoice{})
		m.Case.Image.Inodes[10].Names["wal"] = 12
		if _, e := ReplayNamespace(nsContext(t), m); !errors.Is(e, ErrDivergence) {
			t.Fatal(e)
		}
	})
	for _, test := range []struct{ name, op string }{{"07-file-sync-is-not-dir-sync", "file_sync"}, {"08-dir-sync-is-not-file-sync", "dir_sync"}, {"09-close-failure-preserves-sync", "close"}} {
		t.Run(test.name, func(t *testing.T) {
			v := nsFixture(t)
			nsCall(&v, "create", 30, 1, "unsynced", "", nil, "success")
			nsCall(&v, "write", 30, 0, "", "", []byte{1, 2, 3}, "success")
			if test.op == "file_sync" || test.op == "close" {
				nsCall(&v, "file_sync", 30, 0, "", "", nil, "success")
			} else {
				nsCall(&v, "dir_sync", 1, 0, "", "", nil, "success")
			}
			if test.op == "close" {
				nsCall(&v, "close", 30, 0, "", "", nil, "failure")
			}
			choice := NSChoice{}
			if test.op == "dir_sync" {
				choice.Data = map[uint64]NSDataChoice{30: {Length: 0}}
			}
			m := nsRun(t, v, NSProfileA, "SystemCrashModel", len(v.Events), choice)
			if test.op == "file_sync" {
				m.Case.Image.Inodes[1].Names["unsynced"] = 30
			} else {
				n := m.Case.Image.Inodes[30]
				n.Data = []byte{}
				if test.op == "dir_sync" {
					n.Data = []byte{1, 2, 3}
				}
				m.Case.Image.Inodes[30] = n
			}
			if _, e := ReplayNamespace(nsContext(t), m); !errors.Is(e, ErrDivergence) {
				t.Fatal(e)
			}
		})
	}
}
func TestNamespaceFullCRCAndIncompleteTail(t *testing.T) {
	s := nsFixture(t)
	delta := nsFrame(t, 3, map[string]any{"hard_state": map[string]any{"current_term": "5", "voted_for": "n3"}})
	nsCall(&s, "write", 18, 0, "", "", delta, "success")
	v, _, _ := nsBuild(s, 2, NSChoice{}, "SystemCrashModel")
	n := v.Synced[18]
	for _, test := range []struct {
		name string
		pick NSDataChoice
		pass bool
	}{{"tail", NSDataChoice{Length: n + len(delta)/2}, true}, {"full-surviving", NSDataChoice{Length: n + len(delta)}, true}, {"full-CRC-invalid", NSDataChoice{Length: n + len(delta), Zero: []int{n + 24}}, false}, {"non-contiguous", NSDataChoice{Length: n + len(delta), Zero: []int{n + 24, n + 28}}, false}} {
		t.Run(test.name, func(t *testing.T) {
			for _, profile := range []string{NSProfileA, NSProfileB} {
				m := nsRun(t, s, profile, "SystemCrashModel", 2, NSChoice{Data: map[uint64]NSDataChoice{18: test.pick}})
				if m.Case.Result.P2 != test.pass || !test.pass && m.Case.Result.Classification != "FAIL" {
					t.Fatal(m.Case.Result)
				}
				nsMaterialize(t, s, m)
				if _, e := ReplayNamespace(nsContext(t), m); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
	nsCall(&s, "file_sync", 18, 0, "", "", nil, "success")
	s.Reference.Floors = append(s.Reference.Floors, NSFloor{After: 4, Term: 5, Vote: "n3", Commit: 6, Last: 9})
	m := nsRun(t, s, NSProfileA, "SystemCrashModel", 4, NSChoice{})
	if !m.Case.Result.P2 || m.Case.Result.Term != 5 || m.Case.Result.Vote != "n3" {
		t.Fatal(m.Case.Result)
	}
}

// This independent use of committed projection keeps its import and the
// reference-history profile checked, without creating an alternate interpreter.
func TestNamespaceReferenceProjection(t *testing.T) {
	s := nsFixture(t)
	for i, raw := range s.Reference.Entries {
		if _, e := committed.ProjectWithSessions(storageformat.LogEntry{Index: uint64(i + 1), Term: 2, Raw: raw}); e != nil {
			t.Fatal(e)
		}
	}
	c, _ := config.Parse(s.Reference.Config)
	if _, e := snapshot.NewMachine(c); e != nil {
		t.Fatal(e)
	}
}

func TestNamespacePublicationCoverage(t *testing.T) {
	s := nsPublication(t)
	materialized := 0
	aliases := 0
	seen := map[string]bool{}
	for _, profile := range []string{NSProfileA, NSProfileB} {
		for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
			coverage, e := WalkNamespace(nsContext(t), s, profile, model, 64, func(m NSManifest) error {
				if m.Case.Cut == 0 || m.Case.Cut == len(s.Events) {
					if !m.Case.Result.P2 {
						t.Fatal("stable boundary", m.Case.Result)
					}
				}
				key := digest(m.Case.Image)
				if !seen[key] {
					seen[key] = true
					_, alias, e := nsLayout(m.Case.Image)
					if e != nil {
						return e
					}
					if alias {
						aliases++
					} else {
						nsMaterialize(t, s, m)
						materialized++
					}
				}
				if _, e := ReplayNamespace(nsContext(t), m); e != nil {
					return e
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if coverage.CoveredCuts != coverage.PlannedCuts || coverage.Generated != coverage.Examined || coverage.EquivalentDiscarded != 0 {
				t.Fatal(coverage)
			}
			t.Logf("COVERAGE %s", nsJSON(coverage))
		}
	}
	t.Logf("MATERIALIZATION unique full images=%d aliases=%d", materialized, aliases)
	// The complete but unselected staging is P1, never a new recovery authority.
	im := nsInitial(nsFixture(t)).Image
	n := im.Inodes[1]
	delete(n.Names, "gen-1")
	delete(n.Names, "gen-2")
	delete(n.Names, "gen-3")
	n.Names["gen-3.tmp"] = 16
	im.Inodes[1] = n
	out := nsOracle(nsContext(t), s, 0, im)
	if !out.P1 || out.P2 || len(out.Staging) != 1 || out.AC016 != "acceptance_question_staging" {
		t.Fatal(out)
	}
	// Abstract directory alias shares children and remains in the abstract model.
	n = im.Inodes[1]
	n.Names["gen-3"] = 16
	im.Inodes[1] = n
	out = nsOracle(nsContext(t), s, 0, im)
	if !out.P2 || out.Materialization != "not_materializable_with_allowed_primitives" {
		t.Fatal(out)
	}
}

func TestNamespacePostCaptureCommitAndHardState(t *testing.T) {
	s := nsPublication(t)
	delta := nsFrame(t, 3, map[string]any{"hard_state": map[string]any{"current_term": "5", "voted_for": "n3"}, "commit_index": "8"})
	// The reference ack floor is fixed by the known successful source WAL Sync;
	// it is not inferred from survival flags or the recovered CURRENT.
	original := s.Events
	s.Events = append([]NSEvent(nil), original[:1]...)
	nsCall(&s, "write", 15, 0, "", "", delta, "success")
	nsCall(&s, "file_sync", 15, 0, "", "", nil, "success")
	s.Reference.Floors = append(s.Reference.Floors, NSFloor{After: 5, Term: 5, Vote: "n3", Commit: 8, Last: 9})
	// Renumber the appended publication trace; append the same real transaction
	// to its final WAL input. This models final-view preparation, not stale S.
	for _, ev := range original[1:] {
		if ev.Call != 0 {
			ev.Call += 4
		}
		if ev.Op == "write" && ev.Inode == 32 && ev.Phase == "invoke" {
			ev.Data = append(bytes.Clone(ev.Data), delta...)
		}
		s.Events = append(s.Events, ev)
	}
	for j := range s.Events {
		if s.Events[j].Op == "write" && s.Events[j].Phase == "invoke" && j+1 < len(s.Events) {
			s.Events[j+1].Written = len(s.Events[j].Data)
		}
	}
	for _, profile := range []string{NSProfileA, NSProfileB} {
		for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
			for cut := 0; cut <= len(s.Events); cut++ {
				m := nsRun(t, s, profile, model, cut, NSChoice{})
				if !m.Case.Result.P2 {
					t.Fatal(cut, m.Case.Result)
				}
				if cut >= 5 && (m.Case.Result.Commit != 8 || m.Case.Result.Term != 5 || m.Case.Result.Vote != "n3" || m.Case.Result.Applied != 8 || m.Case.Result.Scheduled != 8) {
					t.Fatal(cut, m.Case.Result)
				}
			}
		}
	}
	nsMaterialize(t, s, nsRun(t, s, NSProfileA, "SystemCrashModel", len(s.Events), NSChoice{}))
}
func TestNamespaceUnknownOperationsAndLimits(t *testing.T) {
	s := nsFixture(t)
	nsCall(&s, "create", 30, 1, "new", "", nil, "unknown")
	for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
		for _, allocated := range []bool{false, true} {
			m := nsRun(t, s, NSProfileA, model, 2, NSChoice{Unknown: map[uint64]bool{1: allocated}, Namespace: map[uint64]uint8{1: 1}})
			_, ok := m.Case.Image.Inodes[30]
			if ok != allocated {
				t.Fatal("unknown allocation dependency")
			}
		}
	}
	bad := s
	nsCall(&bad, "close", 30, 0, "", "", nil, "success")
	if _, e := RunNamespace(nsContext(t), bad, NSProfileA, "ProcessCrash", 4, NSChoice{}); e == nil {
		t.Fatal("new IO on unresolved call")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := RunNamespace(ctx, s, NSProfileA, "SystemCrashModel", 0, NSChoice{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	cov, e := WalkNamespace(nsContext(t), nsPublication(t), NSProfileB, "SystemCrashModel", 1, func(NSManifest) error { return nil })
	if e != nil || cov.BudgetOmitted == 0 || cov.CoveredCuts != cov.PlannedCuts {
		t.Fatal(cov, e)
	}
	im := nsInitial(nsFixture(t)).Image
	for id, n := range im.Inodes {
		if n.Kind == "file" && id != 2 && id != 3 && id != 4 {
			n.Data = []byte{0}
			im.Inodes[id] = n
		}
	}
	out := nsOracle(nsContext(t), s, 0, im)
	if out.P1 || out.P2 {
		t.Fatal(out)
	}
	im = nsInitial(nsFixture(t)).Image
	n := im.Inodes[2]
	n.Data = []byte("invalid")
	im.Inodes[2] = n
	out = nsOracle(nsContext(t), s, 0, im)
	if out.P1 || out.P2 {
		t.Fatal("P1 identity dependency", out)
	}
}

func TestNamespaceCleanupCoverageAndRestart(t *testing.T) {
	s := nsCleanupScenario(t)
	seen := map[string]bool{}
	materialized := 0
	for _, profile := range []string{NSProfileA, NSProfileB} {
		for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
			cov, e := WalkNamespace(nsContext(t), s, profile, model, 64, func(m NSManifest) error {
				if !m.Case.Result.P2 {
					return fmt.Errorf("cleanup P2: %s", m.Case.Result.First)
				}
				key := digest(m.Case.Image)
				if !seen[key] {
					seen[key] = true
					nsMaterialize(t, s, m)
					materialized++
				}
				_, e := ReplayNamespace(nsContext(t), m)
				return e
			})
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("CLEANUP COVERAGE %s", nsJSON(cov))
		}
	}
	t.Logf("CLEANUP MATERIALIZATION unique full images=%d", materialized)
	crash := nsRun(t, s, NSProfileA, "SystemCrashModel", 7, NSChoice{})
	restart := s
	restart.Initial = nil
	for _, n := range crash.Case.Image.Inodes {
		restart.Initial = append(restart.Initial, n)
	}
	restart.Events = nil
	nsState(&restart, "gc_retire", 10)
	if _, _, e := nsBuild(restart, 1, NSChoice{}, "SystemCrashModel"); e == nil {
		t.Fatal("old retirement survived restart")
	}
}
func TestNamespaceChildPinProtectsWholeGeneration(t *testing.T) {
	s := nsCleanupScenario(t)
	events := s.Events
	s.Events = nil
	nsState(&s, "pin", 12)
	s.Events = append(s.Events, events[:3]...)
	if _, _, e := nsBuild(s, len(s.Events), NSChoice{}, "SystemCrashModel"); e == nil {
		t.Fatal("reader WAL pin ignored during retirement")
	}
}

func TestNamespaceInterruptedAndUnknownRename(t *testing.T) {
	for _, result := range []string{"unknown", "success"} {
		s := nsFixture(t)
		nsCall(&s, "rename", 0, 1, "gen-3", "gen-4", nil, result)
		for _, model := range []string{"ProcessCrash", "SystemCrashModel"} {
			for _, profile := range []string{NSProfileA, NSProfileB} {
				for _, cut := range []int{1, 2} {
					for _, complete := range []bool{false, true} {
						max := 2
						if profile == NSProfileB && model == "SystemCrashModel" {
							max = 8
						}
						for mask := 0; mask < max; mask++ {
							if max == 8 && mask&2 != 0 {
								continue
							}
							m := nsRun(t, s, profile, model, cut, NSChoice{Unknown: map[uint64]bool{1: complete}, Namespace: map[uint64]uint8{1: uint8(mask)}})
							names := m.Case.Image.Inodes[1].Names
							if model == "ProcessCrash" && names["gen-3"] == 16 && names["gen-4"] == 16 {
								t.Fatal("B fragments leaked into ProcessCrash")
							}
						}
					}
				}
			}
		}
	}
}

func TestNamespaceSavedReplayFixtures(t *testing.T) {
	for _, name := range []string{"m13-namespace-current-missing.json", "m13-namespace-invalid-crc.json"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join("../../docs/fixtures", name))
			if e != nil {
				t.Fatal(e)
			}
			m, e := ReadNamespaceManifest(b)
			if e != nil {
				t.Fatal(e)
			}
			got, e := ReplayNamespace(nsContext(t), m)
			if e != nil || got.Case.Result.P2 || !got.Case.Result.P1 {
				t.Fatal(got.Case.Result, e)
			}
			if got.Profile != m.Profile || got.Model != m.Model || got.Case.SHA != m.Case.SHA {
				t.Fatal("saved namespace replay drift")
			}
		})
	}
}
