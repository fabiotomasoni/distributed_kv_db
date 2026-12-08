// Package safetycheck checks detached evidence without invoking the Raft core,
// production invariant functions, recovery or the KV implementation. PASS is
// scoped to supplied observations, never to unobserved intermediate transitions.
package safetycheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

type Status string

const (
	Pass         Status = "PASS"
	Fail         Status = "FAIL"
	Inconclusive Status = "INCONCLUSIVE"
)

type Finding struct {
	Property           string
	Status             Status
	Scope              string
	Nodes              []string `json:",omitempty"`
	Event, Index, Term uint64
	Expected, Observed string
	FirstDivergence    string
	ReplayID           string
}
type Report struct {
	ExecutionEvents int            `json:",omitempty"`
	History         *HistoryResult `json:",omitempty"`
	Provenance      string
	Status          Status
	ReplayID        string
	Observations    int
	Findings        []Finding
}
type Evidence struct {
	ReplayID string
	// Complete means collection and replay reached their declared finite end.
	Complete bool
	Frames   []faultsim.Observation
}

var properties = []string{"INV-01", "INV-02", "INV-03", "INV-04/prefix", "INV-04/cursors", "INV-05", "INV-06", "KV/dedup"}
var scopes = []string{
	"leader uniqueness in observed terms",
	"log matching at observed boundaries; compacted prefixes require evidence",
	"previously observed committed ghost entries in leaders newer than their observation term",
	"immutable observed committed commands; not KV result equivalence",
	"base <= applied <= scheduled <= commit <= last at observed boundaries",
	"persistent term/vote/commit; live apply within one incarnation and epoch; not matchIndex",
	"persist-before-ack requires correlated I/O and acknowledgment events",
	"KV semantics and original deduplicated responses require operation/result history",
}

// Check is deterministic, bounded and read-only. Unknown evidence, canceled
// contexts and budgets produce INCONCLUSIVE. Concrete violations retain FAIL
// even if other properties lack evidence. Findings are ordered by property;
// each retains its earliest counterexample in frame/node/index order.
func Check(ctx context.Context, e Evidence) Report {
	r := Report{Status: Inconclusive, ReplayID: e.ReplayID, Observations: len(e.Frames)}
	for i, p := range properties {
		r.Findings = append(r.Findings, Finding{Property: p, Status: Pass, Scope: scopes[i], ReplayID: e.ReplayID})
	}
	mark := func(p string, status Status, event, index, term uint64, nodes []string, expected, observed string) {
		for i := range r.Findings {
			f := &r.Findings[i]
			if f.Property != p || f.Status == Fail || (f.Status == Inconclusive && status != Fail) {
				continue
			}
			f.Status = status
			f.Event = event
			f.Index = index
			f.Term = term
			f.Nodes = nodes
			f.Expected = expected
			f.Observed = observed
			f.FirstDivergence = fmt.Sprintf("event=%d index=%d", event, index)
		}
	}
	unknown := func(reason string) {
		for _, p := range properties {
			mark(p, Inconclusive, 0, 0, 0, nil, "sufficient bounded evidence", reason)
		}
	}
	mark("INV-06", Inconclusive, 0, 0, 0, nil, "correlated durable I/O and ack events", "scheduler-boundary state only")
	mark("KV/dedup", Inconclusive, 0, 0, 0, nil, "operation and result history", "state metadata only")
	if ctx == nil || ctx.Err() != nil || e.ReplayID == "" || len(e.Frames) == 0 || len(e.Frames) > 10000 {
		unknown("missing input, cancellation or frame budget")
		return r
	}
	// Marshal only after the frame bound; callers also cap collection at 10 MiB.
	raw, err := json.Marshal(e)
	if err != nil || len(raw) > faultsim.MaxEvidence {
		unknown("invalid or oversized evidence")
		return r
	}
	r.Provenance = e.Frames[0].Provenance
	for _, f := range e.Frames {
		if f.Provenance != r.Provenance {
			r.Provenance = "mixed"
			break
		}
	}
	type committedObservation struct {
		Entry     storageformat.LogEntry
		KnownTerm uint64
	}
	ghost := map[uint64]committedObservation{}
	leaders := map[uint64]string{}
	previous := map[string]faultsim.ObservedNode{}
	votes := map[string]string{}
	leadersSeen, anchors, ghostCompared, commits, live, comparisons := 0, 0, 0, 0, 0, 0
	for fi, frame := range e.Frames {
		if ctx.Err() != nil {
			unknown("checker canceled")
			break
		}
		if (frame.Provenance != "observed" && frame.Provenance != "replay-derived") || (fi > 0 && (frame.Event <= e.Frames[fi-1].Event || frame.At < e.Frames[fi-1].At)) {
			unknown("unordered or unknown observation provenance")
			break
		}
		// Validate all three inputs before comparing a frame. Do not treat malformed
		// evidence as a counterexample to the implementation.
		valid := true
		for i, n := range frame.Nodes {
			if n.Node != fmt.Sprint("n", i+1) || n.Incarnation < 1 || n.State.BaseIndex > math.MaxUint64-uint64(len(n.State.Entries)) {
				valid = false
				break
			}
			for j, entry := range n.State.Entries {
				if entry.Index != n.State.BaseIndex+uint64(j)+1 || len(entry.Raw) == 0 {
					valid = false
					break
				}
			}
		}
		if !valid {
			unknown("malformed node identity, log index or raw entry")
			break
		}
		// Check future leaders against the ghost from PREVIOUS frames, before adding
		// current commits. The ghost survives log truncation, compaction and restart.
		for _, n := range frame.Nodes {
			s := n.State
			st := n.Status
			nodes := []string{n.Node}
			issue := func(p string, index, term uint64, expected, observed string) {
				mark(p, Fail, frame.Event, index, term, nodes, expected, observed)
			}
			if s.BaseIndex > 0 {
				mark("INV-04/prefix", Inconclusive, frame.Event, s.BaseIndex, s.BaseTerm, nodes, "full committed prefix evidence", "snapshot command prefix unavailable")
			}
			if st != nil && st.Failure == nil {
				live++
				if !(s.BaseIndex <= st.LastApplied && st.LastApplied <= st.ScheduledApplyIndex && st.ScheduledApplyIndex <= st.CommitIndex && st.CommitIndex <= st.LastIndex && st.CommitIndex <= s.CommitIndex && st.LastIndex == s.LastIndex()) {
					issue("INV-04/cursors", st.LastApplied, st.Term, "base <= applied <= scheduled <= commit <= last; commit <= checkpoint; matching last", fmt.Sprintf("base=%d applied=%d scheduled=%d commit=%d last=%d checkpoint=%d durableLast=%d", s.BaseIndex, st.LastApplied, st.ScheduledApplyIndex, st.CommitIndex, st.LastIndex, s.CommitIndex, s.LastIndex()))
				}
				if st.Role == raft.Leader {
					leadersSeen++
					if old := leaders[st.Term]; old != "" && old != n.Node {
						mark("INV-01", Fail, frame.Event, 0, st.Term, []string{old, n.Node}, "one leader per term", "distinct leaders")
					}
					leaders[st.Term] = n.Node
					keys := make([]uint64, 0, len(ghost))
					for k := range ghost {
						keys = append(keys, k)
					}
					sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
					for _, k := range keys {
						record := ghost[k]
						g := record.Entry
						if record.KnownTerm >= st.Term {
							continue
						}
						if k <= s.BaseIndex {
							if k == s.BaseIndex && g.Term != s.BaseTerm {
								issue("INV-03", k, st.Term, "ghost term at snapshot boundary", fmt.Sprint(s.BaseTerm))
							} else {
								mark("INV-03", Inconclusive, frame.Event, k, st.Term, nodes, "committed prefix witness below snapshot base", "snapshot metadata cannot prove command bytes")
							}
							continue
						}
						ghostCompared++
						if k > s.LastIndex() || !bytes.Equal(g.Raw, s.Entries[k-s.BaseIndex-1].Raw) {
							issue("INV-03", k, st.Term, "previously observed committed entry in future leader", fmt.Sprintf("expected sha256=%x; observed %s", sha256.Sum256(g.Raw), entryAt(s.Entries, s.BaseIndex, k)))
						}
					}
				}
			}
			if s.CommitIndex < s.BaseIndex || s.CommitIndex > s.LastIndex() {
				issue("INV-04/prefix", s.CommitIndex, s.HardState.Term, "base <= durable commit <= last", fmt.Sprintf("base=%d commit=%d last=%d", s.BaseIndex, s.CommitIndex, s.LastIndex()))
			}
			if old, ok := previous[n.Node]; ok {
				comparisons++
				if s.HardState.Term < old.State.HardState.Term || s.CommitIndex < old.State.CommitIndex {
					issue("INV-05", s.CommitIndex, s.HardState.Term, "nondecreasing persistent term and commit", fmt.Sprintf("previous term=%d commit=%d; current term=%d commit=%d", old.State.HardState.Term, old.State.CommitIndex, s.HardState.Term, s.CommitIndex))
				}
				if st != nil && old.Status != nil && st.Failure == nil && old.Status.Failure == nil && n.Incarnation == old.Incarnation && st.ApplyEpoch == old.Status.ApplyEpoch && (st.LastApplied < old.Status.LastApplied || st.ScheduledApplyIndex < old.Status.ScheduledApplyIndex || st.Term < old.Status.Term || st.CommitIndex < old.Status.CommitIndex) {
					issue("INV-05", st.LastApplied, st.Term, "nondecreasing live cursors within incarnation/epoch", "live cursor regression")
				}
			}
			voteKey := fmt.Sprintf("%s/%d", n.Node, s.HardState.Term)
			if old := votes[voteKey]; old != "" && s.HardState.Vote != old {
				issue("INV-05", 0, s.HardState.Term, "persistent vote retained within term", fmt.Sprintf("%s -> %s", old, s.HardState.Vote))
			}
			if s.HardState.Vote != "" {
				votes[voteKey] = s.HardState.Vote
			}
			previous[n.Node] = n
		}
		// Compare available overlapping prefixes, never slice by an absolute index.
		for i, a := range frame.Nodes {
			for _, b := range frame.Nodes[i+1:] {
				start := max(a.State.BaseIndex, b.State.BaseIndex) + 1
				end := min(a.State.LastIndex(), b.State.LastIndex())
				var divergent uint64
				for k := start; k <= end && k != 0; k++ {
					x := a.State.Entries[k-a.State.BaseIndex-1]
					y := b.State.Entries[k-b.State.BaseIndex-1]
					if !bytes.Equal(x.Raw, y.Raw) && divergent == 0 {
						divergent = k
					}
					if x.Term == y.Term {
						anchors++
						if divergent != 0 {
							mark("INV-02", Fail, frame.Event, divergent, x.Term, []string{a.Node, b.Node}, "identical prefix at matching index/term", fmt.Sprintf("matching anchor=%d; prefix sha256 %s != %s", k, entryAt(a.State.Entries, a.State.BaseIndex, divergent), entryAt(b.State.Entries, b.State.BaseIndex, divergent)))
						}
						if start > 1 {
							mark("INV-02", Inconclusive, frame.Event, k, x.Term, []string{a.Node, b.Node}, "complete prefix evidence", "compacted prefix unavailable")
						}
					}
				}
				if a.State.BaseIndex > 0 || b.State.BaseIndex > 0 {
					mark("INV-02", Inconclusive, frame.Event, 0, 0, []string{a.Node, b.Node}, "complete prefix evidence", "compacted prefix unavailable")
				}
			}
		}
		for _, n := range frame.Nodes {
			for _, entry := range n.State.Entries {
				if entry.Index > n.State.CommitIndex {
					break
				}
				if _, seen := ghost[entry.Index]; seen {
					commits++
				}
				if old, ok := ghost[entry.Index]; ok && !bytes.Equal(old.Entry.Raw, entry.Raw) {
					mark("INV-04/prefix", Fail, frame.Event, entry.Index, entry.Term, []string{n.Node}, "immutable previously observed committed command", fmt.Sprintf("expected sha256=%x; observed sha256=%x", sha256.Sum256(old.Entry.Raw), sha256.Sum256(entry.Raw)))
				} else if !ok {
					ghost[entry.Index] = committedObservation{Entry: entry, KnownTerm: n.State.HardState.Term}
				}
			}
		}
	}
	for _, v := range []struct {
		p string
		n int
	}{{"INV-01", leadersSeen}, {"INV-02", anchors}, {"INV-03", ghostCompared}, {"INV-04/prefix", commits}, {"INV-04/cursors", live}, {"INV-05", comparisons}} {
		if v.n == 0 {
			mark(v.p, Inconclusive, 0, 0, 0, nil, "property-relevant observations", "no qualifying comparison")
		}
	}
	if !e.Complete {
		unknown("incomplete collection or replay")
	}
	r.Status = Pass
	for _, f := range r.Findings {
		if f.Status == Fail {
			r.Status = Fail
			break
		}
		if f.Status == Inconclusive {
			r.Status = Inconclusive
		}
	}
	return r
}

func entryAt(entries []storageformat.LogEntry, base, index uint64) string {
	if index <= base || index-base > uint64(len(entries)) {
		return "absent"
	}
	return fmt.Sprintf("%x", sha256.Sum256(entries[index-base-1].Raw))
}
