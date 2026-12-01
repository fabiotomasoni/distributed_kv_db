package faultsim

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type nsPair struct {
	Tail     int64
	Image    []byte
	Snapshot storageformat.Snapshot
	State    wal.State
	Logical  storageformat.Snapshot
}

// Capture uses the real recovered machine and the M02 owner barrier. No expected
// state or survival choice participates in decoding or committed application.
func nsRecover(ctx context.Context, c config.Config, image []byte, state wal.State) (storageformat.Snapshot, error) {
	r, e := snapshot.RecoverCommitted(ctx, c, image, state, 1)
	if e != nil {
		return storageformat.Snapshot{}, e
	}
	a, e := applier.New(r.Machine, applier.Config{Capacity: 1, InitialIndex: r.LastApplied})
	if e != nil {
		return storageformat.Snapshot{}, e
	}
	defer a.Shutdown(context.Background())
	b, e := a.Park(ctx)
	if e != nil {
		return storageformat.Snapshot{}, e
	}
	defer b.Release(context.Background())
	term := state.BaseTerm
	if r.LastApplied > state.BaseIndex {
		term = state.Entries[r.LastApplied-state.BaseIndex-1].Term
	}
	return snapshot.Capture(ctx, b, snapshot.Proof{LastApplied: r.LastApplied, ScheduledApplyIndex: r.ScheduledApplyIndex, CommitIndex: state.CommitIndex, ApplyEpoch: 1, TermAt: func(uint64) (uint64, error) { return term, nil }})
}
func nsGeneration(name string) bool {
	name = strings.TrimSuffix(name, ".tmp")
	if !strings.HasPrefix(name, "gen-") {
		return false
	}
	n, e := strconv.ParseUint(strings.TrimPrefix(name, "gen-"), 10, 64)
	return e == nil && n > 0 && name == fmt.Sprint("gen-", n)
}

// Count regular links by distinct directory entry, not by paths through a
// directory alias. Account quota by paths, as the real WalkDir does.
func nsLayout(i NSImage) (map[uint64]int, bool, error) {
	if e := nsCoherent(i); e != nil {
		return nil, false, e
	}
	links := map[uint64]int{}
	dirs := map[uint64]bool{}
	aliases := false
	total := 0
	var walk func(uint64) error
	walk = func(id uint64) error {
		n := i.Inodes[id]
		if n.Mode&0077 != 0 {
			return fmt.Errorf("unsafe mode")
		}
		if n.Kind == "file" {
			total += len(n.Data)
			if total > int(wal.MaxDirectoryBytes) {
				return ErrLimit
			}
			return nil
		}
		fresh := !dirs[id]
		if !fresh {
			aliases = true
		}
		dirs[id] = true
		keys := make([]string, 0, len(n.Names))
		for k := range n.Names {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			kid := n.Names[k]
			if fresh && i.Inodes[kid].Kind == "file" {
				links[kid]++
			}
			if e := walk(kid); e != nil {
				return e
			}
		}
		return nil
	}
	e := walk(i.Root)
	for _, n := range links {
		if n > 1 {
			aliases = true
		}
	}
	return links, aliases, e
}
func nsPairAt(ctx context.Context, c config.Config, i NSImage, name string, links map[uint64]int) (nsPair, error) {
	var p nsPair
	g, e := nsRead(i, i.Root, name)
	if e != nil {
		return p, e
	}
	if !nsGeneration(name) || g.Kind != "directory" || g.Mode&0077 != 0 || len(g.Names) != 2 {
		return p, ErrInput
	}
	f, e := nsRead(i, g.ID, "snapshot")
	if e != nil {
		return p, e
	}
	w, e := nsRead(i, g.ID, "wal")
	if e != nil {
		return p, e
	}
	if f.Kind != "file" || w.Kind != "file" || links[f.ID] != 1 || links[w.ID] != 1 || f.Mode&0077 != 0 || w.Mode&0077 != 0 {
		return p, fmt.Errorf("unsafe generation files")
	}
	p.Image = f.Data
	p.Snapshot, e = storageformat.DecodeSnapshot(f.Data)
	if e != nil {
		return p, e
	}
	if p.Snapshot.ClusterID != c.ClusterID() || p.Snapshot.ConfigHash != c.Hash() {
		return p, snapshot.ErrProfile
	}
	r, e := wal.Replay(bytes.NewReader(w.Data), p.Snapshot.Index, p.Snapshot.Term)
	if e != nil {
		return p, e
	}
	p.State = r.State
	p.Tail = r.TailBytes
	p.Logical, e = nsRecover(ctx, c, f.Data, r.State)
	return p, e
}
func nsCheckHistory(s NSScenario, cut int, p nsPair) error {
	for _, f := range s.Reference.Floors {
		if f.After > cut {
			continue
		}
		if p.State.HardState.Term < f.Term || p.State.HardState.Term == f.Term && f.Vote != "" && p.State.HardState.Vote != f.Vote || p.State.CommitIndex < f.Commit || p.State.LastIndex() < f.Last {
			return fmt.Errorf("authoritative hard-state/commit/suffix floor after %d", f.After)
		}
	}
	for _, entry := range p.State.Entries {
		if entry.Index == 0 || entry.Index > uint64(len(s.Reference.Entries)) || !bytes.Equal(entry.Raw, s.Reference.Entries[entry.Index-1]) {
			return fmt.Errorf("reference suffix at %d", entry.Index)
		}
	}
	expected, ok := s.Reference.Expected[p.State.CommitIndex]
	if !ok {
		return fmt.Errorf("INCONCLUSIVE: no independent history at commit %d", p.State.CommitIndex)
	}
	a, e := storageformat.EncodeSnapshot(expected)
	if e != nil {
		return e
	}
	b, e := storageformat.EncodeSnapshot(p.Logical)
	if e != nil {
		return e
	}
	if !bytes.Equal(a, b) {
		return fmt.Errorf("logical KV/session/result/application mismatch")
	}
	return nil
}
func nsOracle(ctx context.Context, s NSScenario, cut int, i NSImage) NSResult {
	out := NSResult{Materialization: "not_executed", AC016: "not_closed", GenerationErrors: map[string]string{}}
	fail := func(e error) NSResult {
		out.First = e.Error()
		out.Classification = "FAIL"
		if strings.Contains(e.Error(), "INCONCLUSIVE") || ctx.Err() != nil {
			out.Classification = "INCONCLUSIVE"
		}
		return out
	}
	c, e := config.Parse(s.Reference.Config)
	if e != nil {
		return fail(e)
	}
	links, aliases, e := nsLayout(i)
	if e != nil {
		return fail(e)
	}
	if aliases {
		out.Materialization = "not_materializable_with_allowed_primitives"
	}
	id, e := nsRead(i, i.Root, "IDENTITY")
	if e != nil {
		return fail(e)
	}
	raw, _ := json.Marshal(map[string]any{"format_version": 2, "cluster_id": c.ClusterID(), "node_id": c.NodeID(), "config_hash": c.Hash()})
	want, e := storageformat.SealSessionIdentity(raw)
	if e != nil {
		return fail(e)
	}
	if id.Kind != "file" || links[id.ID] != 1 || !bytes.Equal(want, id.Data) {
		return fail(fmt.Errorf("v2 identity/profile"))
	}
	pairs := map[string]nsPair{}
	keys := make([]string, 0, len(i.Inodes[i.Root].Names))
	for k := range i.Inodes[i.Root].Names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !nsGeneration(k) {
			continue
		}
		p, e := nsPairAt(ctx, c, i, k, links)
		if e != nil {
			out.GenerationErrors[k] = e.Error()
			continue
		}
		pairs[k] = p
		out.P1 = true
		if strings.HasSuffix(k, ".tmp") {
			out.Staging = append(out.Staging, k)
		} else {
			out.Final = append(out.Final, k)
		}
	}
	if len(out.Final) == 0 && len(out.Staging) > 0 {
		out.AC016 = "acceptance_question_staging"
	}

	cur, e := nsRead(i, i.Root, "CURRENT")
	if e != nil {
		return fail(e)
	}
	out.Current = string(cur.Data)
	if cur.Kind != "file" || links[cur.ID] != 1 {
		return fail(fmt.Errorf("unsafe CURRENT"))
	}
	if e = storageformat.ValidateManifest("CURRENT", cur.Data); e != nil {
		return fail(e)
	}
	var m struct {
		Generation string
		SHA        string `json:"snapshot_sha256"`
		BaseIndex  string `json:"base_index"`
		BaseTerm   string `json:"base_term"`
	}
	_ = json.Unmarshal(cur.Data, &m)
	out.Selected = m.Generation
	p, ok := pairs[m.Generation]
	if !ok {
		return fail(fmt.Errorf("CURRENT selects unavailable generation %s: %s", m.Generation, out.GenerationErrors[m.Generation]))
	}
	hash := sha256.Sum256(p.Image)
	if m.SHA != hex.EncodeToString(hash[:]) || m.BaseIndex != fmt.Sprint(p.Snapshot.Index) || m.BaseTerm != fmt.Sprint(p.Snapshot.Term) {
		return fail(fmt.Errorf("CURRENT binding"))
	}
	out.TailBytes = p.Tail
	out.Commit = p.State.CommitIndex
	out.Last = p.State.LastIndex()
	out.Term = p.State.HardState.Term
	out.Vote = p.State.HardState.Vote
	out.Base = p.Snapshot.Index
	out.Applied = p.Logical.Index
	out.Scheduled = p.Logical.Index
	out.Logical = p.Logical
	if e = nsCheckHistory(s, cut, p); e != nil {
		return fail(e)
	}
	out.P2 = true
	out.Classification = "PASS_UNDER_DECLARED_ASSUMPTIONS"
	return out
}

// nsCovered mirrors the ACCEPTED H.1 mathematical predicate on decoded views.
// This grants only synthetic retirement, never a production GC capability.
func nsCovered(ctx context.Context, c config.Config, g, a nsPair) error {
	if g.Tail != 0 || a.Tail != 0 {
		return ErrInput
	}
	gs, as := g.State, a.State
	ai := a.Snapshot
	if gs.BaseIndex > ai.Index || ai.Index > gs.CommitIndex || gs.CommitIndex > as.CommitIndex || gs.LastIndex() > as.LastIndex() || as.HardState.Term < gs.HardState.Term || as.HardState.Term == gs.HardState.Term && gs.HardState.Vote != "" && gs.HardState.Vote != as.HardState.Vote {
		return ErrInput
	}
	term := gs.BaseTerm
	if ai.Index > gs.BaseIndex {
		term = gs.Entries[ai.Index-gs.BaseIndex-1].Term
	}
	if term != ai.Term {
		return ErrInput
	}
	for off := ai.Index - gs.BaseIndex; off < uint64(len(gs.Entries)); off++ {
		old := gs.Entries[off]
		now := as.Entries[old.Index-as.BaseIndex-1]
		if old.Index != now.Index || old.Term != now.Term || !bytes.Equal(old.Raw, now.Raw) {
			return ErrInput
		}
	}
	prefix := gs
	prefix.CommitIndex = ai.Index
	image, e := nsRecover(ctx, c, g.Image, prefix)
	if e != nil {
		return e
	}
	raw, e := storageformat.EncodeSnapshot(image)
	if e != nil || !bytes.Equal(raw, a.Image) {
		return ErrInput
	}
	return nil
}
func nsCleanupProof(s NSScenario, i NSImage, target uint64) error {
	lock, e := nsRead(i, i.Root, "LOCK")
	if e != nil || lock.Kind != "file" {
		return ErrInput
	}
	ctx := context.Background()
	out := nsOracle(ctx, s, len(s.Events), i)
	if !out.P2 {
		return ErrInput
	}
	links, aliases, e := nsLayout(i)
	if e != nil || aliases || links[lock.ID] != 1 {
		return ErrInput
	}
	c, _ := config.Parse(s.Reference.Config)
	a, e := nsPairAt(ctx, c, i, out.Selected, links)
	if e != nil {
		return e
	}
	an, _ := strconv.ParseUint(strings.TrimPrefix(out.Selected, "gen-"), 10, 64)
	type candidate struct {
		name       string
		number, id uint64
	}
	var qs []candidate
	count := 0
	for name, id := range i.Inodes[i.Root].Names {
		if name == "CURRENT" || name == "IDENTITY" || name == "LOCK" {
			continue
		}
		if !nsGeneration(name) || strings.HasSuffix(name, ".tmp") {
			return ErrInput
		}
		count++
		if name == out.Selected {
			continue
		}
		g, e := nsPairAt(ctx, c, i, name, links)
		if e != nil {
			return e
		}
		n, _ := strconv.ParseUint(strings.TrimPrefix(name, "gen-"), 10, 64)
		if n >= an || nsCovered(ctx, c, g, a) != nil {
			continue
		}
		qs = append(qs, candidate{name, n, id})
	}
	if count > 3 || len(qs) < 2 {
		return ErrInput
	}
	sort.Slice(qs, func(a, b int) bool { return qs[a].number > qs[b].number })
	if target == qs[0].id {
		return ErrInput
	}
	for _, q := range qs[1:] {
		if target == q.id {
			g := i.Inodes[target]
			for _, protected := range s.Protected {
				if protected == target {
					return ErrInput
				}
				for _, id := range g.Names {
					if id == protected {
						return ErrInput
					}
				}
			}
			return nil
		}
	}
	return ErrInput
}
