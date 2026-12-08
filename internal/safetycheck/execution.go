package safetycheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/strictjson"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type executionNode struct {
	installedSHA        string
	prefix              map[uint64]storageformat.LogEntry // independently verified compacted entries only
	installed           uint64
	publicationComplete bool

	unknownState        bool
	provenCommit        uint64
	bootRestore         bool
	unknownDurable      bool
	inc, epoch, applied uint64
	state               wal.State
	durable             *wal.State
	pending             *storageformat.LogEntry
	reference           *reference
	results             map[uint64]checktrace.Result
}

func sameEntry(a, b storageformat.LogEntry) bool {
	return a.Index == b.Index && a.Term == b.Term && bytes.Equal(a.Raw, b.Raw)
}
func validEntry(e storageformat.LogEntry) bool {
	if storageformat.ValidateEntry(e.Raw) != nil {
		return false
	}
	var o struct{ Index, Term string }
	if json.Unmarshal(e.Raw, &o) != nil {
		return false
	}
	return o.Index == strconv.FormatUint(e.Index, 10) && o.Term == strconv.FormatUint(e.Term, 10)
}
func stateEntry(s wal.State, index uint64) (storageformat.LogEntry, bool) {
	if index <= s.BaseIndex || index-s.BaseIndex > uint64(len(s.Entries)) {
		return storageformat.LogEntry{}, false
	}
	return s.Entries[index-s.BaseIndex-1], true
}
func validState(s wal.State) bool {
	if s.BaseIndex > math.MaxUint64-uint64(len(s.Entries)) || s.CommitIndex < s.BaseIndex || s.CommitIndex > s.LastIndex() || (s.BaseIndex == 0) != (s.BaseTerm == 0) {
		return false
	}
	term := s.BaseTerm
	for j, e := range s.Entries {
		if e.Index != s.BaseIndex+uint64(j)+1 || e.Term < term || e.Term > s.HardState.Term || !validEntry(e) {
			return false
		}
		term = e.Term
	}
	return true
}

// CheckExecution checks versioned event evidence, not state cursor assertions.
// Barriers retain their model: model-sync never becomes a physical File.Sync.
func CheckExecution(ctx context.Context, t checktrace.Trace) Report {
	r := Report{Provenance: t.Provenance, ReplayID: t.ReplayID, Status: Inconclusive, Observations: len(t.Events), ExecutionEvents: len(t.Events)}
	for _, p := range []string{"APPLY", "PREFIX", "KV/dedup", "INV-06", "COMMIT"} {
		r.Findings = append(r.Findings, Finding{Property: p, Status: Pass, Scope: "execution-v1 ordered events within declared model; APPLY bounds require COMMIT proof; not a universal Raft proof", ReplayID: t.ReplayID})
	}
	mark := func(p string, status Status, e checktrace.Event, expected, observed string) {
		if p == "COMMIT" && e.State != nil {
			e.Index = e.State.CommitIndex
			e.Term = e.State.HardState.Term
		}
		for i := range r.Findings {
			f := &r.Findings[i]
			if f.Property != p || f.Status == Fail || f.Status == Inconclusive && status != Fail {
				continue
			}
			f.Status = status
			f.Nodes = []string{e.Node}
			f.Event = e.Sequence
			f.Index = e.Index
			f.Term = e.Term
			f.Expected = expected
			f.Observed = observed
			f.FirstDivergence = fmt.Sprintf("stream=execution-v1 event=%d index=%d source=%s incarnation=%d", e.Sequence, e.Index, t.Provenance, e.Incarnation)
		}
	}
	unknown := func(e checktrace.Event, reason string) {
		for _, p := range []string{"APPLY", "PREFIX", "KV/dedup", "INV-06", "COMMIT"} {
			mark(p, Inconclusive, e, "complete independent event evidence", reason)
		}
	}
	if ctx == nil || ctx.Err() != nil {
		unknown(checktrace.Event{}, "checker canceled or missing context")
		return r
	}
	raw, err := t.Bytes()
	if err != nil || len(raw) > checktrace.MaxBytes || ctx == nil || ctx.Err() != nil || t.ReplayID == "" || (t.Profile != "" && t.Profile != "managed-v1") || len(t.ClusterID) != 32 || len(t.ConfigHash) != 64 || len(t.Events) == 0 || (t.Provenance != "observed" && t.Provenance != "replay-derived") || (t.Model != "ProcessCrash" && t.Model != "SystemCrashModel" && t.Model != "ObservedProcess") {
		unknown(checktrace.Event{}, "invalid, canceled or exhausted trace")
		return r
	}
	nodes := map[string]*executionNode{}
	committed := map[uint64]storageformat.LogEntry{}
	responses := map[string]peerProof{}
	received := map[string][]peerProof{}
	requests := map[string]checktrace.Event{}
	delivered := map[string]checktrace.Event{}
	trustedImages := map[string]bool{}
	var unprovenACK []checktrace.Event
	managed := newManagedChecks(t, mark)
	applies, prefixes, results, acks, commitChecks := 0, 0, 0, 0, 0
	for i, e := range t.Events {
		if ctx.Err() != nil {
			unknown(e, "checker canceled")
			break
		}
		if e.Sequence != uint64(i)+1 || e.ClusterID != t.ClusterID || (e.Node != "n1" && e.Node != "n2" && e.Node != "n3") || e.Incarnation == 0 || i > 0 && e.At < t.Events[i-1].At {
			unknown(e, "missing, reordered or misbound event")
			break
		}
		fail := func(p, expected, observed string) { mark(p, Fail, e, expected, observed) }
		if e.Kind == "snapshot" || e.Kind == "install" || e.Kind == "restore" {
			if e.Attestation != nil {
				want := checktrace.Attest(e, t.ConfigHash, t.Provenance)
				if e.State == nil {
					want.StateSHA = e.Attestation.StateSHA
				}
				if len(e.Snapshot) == 0 {
					want.ImageSHA = e.Attestation.ImageSHA
				}
				if e.PrefixSHA == "" {
					want.PrefixSHA = e.Attestation.PrefixSHA
				}
				if !reflect.DeepEqual(want, e.Attestation) {
					mark("PREFIX", Fail, e, "attestation bound to actual actor/cluster/incarnation/generation/image/suffix", fmt.Sprintf("expected=%+v observed=%+v", *want, *e.Attestation))
					continue
				}
			}
		}
		n := nodes[e.Node]
		if e.Kind == "boot" {
			if n != nil && e.Incarnation <= n.inc {
				fail("APPLY", "new incarnation at restart", "reused incarnation")
				continue
			}
			if e.State == nil || !validState(*e.State) {
				unknown(e, "unvalidated recovery state")
				continue
			}
			previousDurable := (*wal.State)(nil)
			oldProven := uint64(0)
			if n != nil {
				previousDurable = n.durable
				if t.Profile == "managed-v1" && previousDurable != nil && (e.State.CommitIndex < previousDurable.CommitIndex || e.State.HardState.Term < previousDurable.HardState.Term || e.State.HardState.Term == previousDurable.HardState.Term && previousDurable.HardState.Vote != "" && e.State.HardState.Vote != previousDurable.HardState.Vote) {
					fail("COMMIT", "durable checkpoint/term/vote preserved at recovery", "recovered durable state regressed")
				}
				oldProven = n.provenCommit
			}
			n = &executionNode{inc: e.Incarnation, epoch: e.Epoch, state: *e.State, results: map[uint64]checktrace.Result{}, reference: newReference(), durable: previousDurable}
			if oldProven <= n.state.CommitIndex && previousDurable != nil {
				same := true
				for k := uint64(1); k <= oldProven && k != 0; k++ {
					a, ok := stateEntry(*previousDurable, k)
					b, exists := stateEntry(n.state, k)
					if !ok || !exists || !sameEntry(a, b) {
						same = false
						break
					}
				}
				if same {
					n.provenCommit = oldProven
				}
			}
			nodes[e.Node] = n
			if t.Profile == "managed-v1" && e.State.BaseIndex == 0 {
				same := true
				for k := uint64(1); k <= e.State.CommitIndex; k++ {
					a, ok := committed[k]
					b, exists := stateEntry(*e.State, k)
					if !ok || !exists || !sameEntry(a, b) {
						same = false
						break
					}
				}
				if same {
					n.provenCommit = e.State.CommitIndex
				}
			}
			if n.state.CommitIndex > n.provenCommit && !(t.Profile == "managed-v1" && e.State.BaseIndex > 0) {
				mark("COMMIT", Inconclusive, e, "historical commit proof covering recovered checkpoint", "recovered checkpoint exceeds observed commit evidence")
			}
			delete(received, e.Node)
			if e.State.BaseIndex != 0 {
				n.bootRestore = true
				n.reference = nil
				n.applied = e.State.BaseIndex

			}
			continue
		}
		if n == nil || n.inc != e.Incarnation {
			unknown(e, "missing boot or wrong incarnation")
			continue
		}
		if managed != nil && managed.event(e, n, nodes, committed, received) {
			continue
		}
		switch e.Kind {
		case "persist":
			if e.State == nil {
				n.unknownState = true
				n.unknownDurable = true
				unknown(e, "missing persistence view; no log/durability inference")
				continue
			}
			if !validState(*e.State) {
				fail("APPLY", "valid absolute log/checkpoint", "incompatible persisted suffix")
				continue
			}
			if e.Barrier != "model-sync" && e.Barrier != "file-sync" {
				n.unknownDurable = true
				n.state = *e.State
				mark("INV-06", Inconclusive, e, "explicit observed durability barrier", "missing barrier")
				continue
			}
			if e.Barrier == "model-sync" && t.Model == "ObservedProcess" || e.Barrier == "file-sync" && t.Model != "ObservedProcess" {
				unknown(e, "model barrier cannot attest real file sync")
				continue
			}
			state := *e.State
			if state.CommitIndex < n.state.CommitIndex || state.HardState.Term < n.state.HardState.Term || state.HardState.Term == n.state.HardState.Term && n.state.HardState.Vote != "" && state.HardState.Vote != n.state.HardState.Vote {
				fail("COMMIT", "persistent term/vote/commit monotonic at every barrier", "persistent control state regressed or vote changed")
			}
			if state.CommitIndex > n.state.CommitIndex {
				commitChecks++
				proved := false
				if e.Role == "leader" {
					candidate, exists := stateEntry(state, state.CommitIndex)
					if exists && candidate.Term != state.HardState.Term {
						fail("COMMIT", "leader commits by majority only at its current-term entry", "old-term majority commit")
					}
					for _, proof := range received[e.Node] {
						if proof.Node != e.Node && proof.Term == state.HardState.Term && proof.Index >= state.CommitIndex {
							other, ok := stateEntry(proof.State, state.CommitIndex)
							if exists && ok && sameEntry(candidate, other) && candidate.Term == state.HardState.Term {
								proved = true
								break
							}
						}
					}
				} else if e.Role == "follower" {
					request, seen := delivered[e.Node]
					leader := nodes[request.Peer]
					if seen && leader != nil && leader.provenCommit >= state.CommitIndex {
						body, err := strictjson.Decode(request.Request, 384*1024)
						if err == nil {
							lc, e1 := strictjson.Uint(body["leader_commit"])
							prev, e2 := strictjson.Uint(body["prev_log_index"])
							rows, ok := body["entries"].([]any)
							if e1 == nil && e2 == nil && ok && prev <= math.MaxUint64-uint64(len(rows)) && state.CommitIndex <= lc && state.CommitIndex <= prev+uint64(len(rows)) {
								proved = true
								for k := uint64(1); k <= state.CommitIndex && k != 0; k++ {
									a, ok := executionEntry(n, state, k)
									b, exists := executionEntry(leader, leader.state, k)
									if !ok || !exists || !sameEntry(a, b) {
										proved = false
										break
									}
								}
							}
						}
					}
				}
				if proved {
					n.provenCommit = state.CommitIndex
				} else {
					mark("COMMIT", Inconclusive, e, "independent current-term quorum or verified leader propagation BEFORE checkpoint/apply", "checkpoint alone is not distributed commit evidence")
				}
			}
			n.state = state
			n.unknownState = false
			n.durable = &state
			n.unknownDurable = false
			for _, v := range state.Entries {
				if v.Index > state.CommitIndex || t.Profile == "managed-v1" && v.Index > n.provenCommit {
					break
				}
				if old, ok := committed[v.Index]; ok && !sameEntry(old, v) {
					fail("APPLY", "immutable observed committed command", fmt.Sprintf("changed index=%d", v.Index))
				} else if !ok {
					committed[v.Index] = v
					managed.committed(e, v.Index)
				}
			}
		case "apply-start":
			if t.Profile == "managed-v1" && e.Index > n.provenCommit {
				mark("COMMIT", Inconclusive, e, "independent commit before actual apply", "checkpoint lacks earlier distributed justification")
			}
			if n.reference == nil {
				mark("APPLY", Inconclusive, e, "independently verified restored baseline", "prefix baseline unavailable")
			}
			if e.Entry == nil || !validEntry(*e.Entry) || e.Index != e.Entry.Index || e.Term != e.Entry.Term {
				fail("APPLY", "exact committed entry identity", "invalid or substituted entry")
				continue
			}
			if n.applied == math.MaxUint64 || n.pending != nil || e.Index != n.applied+1 || e.Epoch != n.epoch {
				fail("APPLY", fmt.Sprintf("one start at next index after %d epoch=%d", n.applied, n.epoch), "duplicate, skipped or obsolete apply")
				continue
			}
			entry, exists := stateEntry(n.state, e.Index)
			if e.Index > e.Commit || (!n.unknownState && e.Commit > n.state.CommitIndex) || e.Applied != n.applied || e.Scheduled != e.Index {
				fail("APPLY", "commit before apply; exact scheduled/completed boundaries", "speculative or inconsistent apply")
			}
			if !n.unknownState && (!exists || !sameEntry(entry, *e.Entry)) {
				fail("APPLY", "payload identical to observed committed log", "payload mismatch or missing committed entry")
			}
			value := *e.Entry
			n.pending = &value
		case "apply-done":
			applies++
			if n.pending == nil || e.Entry == nil || !sameEntry(*n.pending, *e.Entry) || e.Index != n.pending.Index || e.Epoch != n.epoch || e.Applied != e.Index || e.Scheduled < e.Applied || e.Commit < e.Scheduled || (!n.unknownState && e.Commit > n.state.CommitIndex) {
				fail("APPLY", "one completion for admitted committed entry", "duplicate, unmatched, speculative or misbound completion")
				continue
			}
			if n.reference == nil {
				mark("KV/dedup", Inconclusive, e, "independent initial state", "unknown initial KV/session state")
			} else {
				want, err := n.reference.apply(*n.pending)
				if e.KVCalls == nil || e.KV == nil {
					mark("KV/dedup", Inconclusive, e, "observed state and underlying M01 call count", "partial KV/session execution evidence")
				}
				if e.KVCalls != nil && *e.KVCalls != n.reference.calls {
					fail("KV/dedup", fmt.Sprintf("M01 calls=%d for this session decision", n.reference.calls), fmt.Sprintf("M01 calls=%d", *e.KVCalls))
				}
				if err != nil {
					unknown(e, "invalid model input")
				} else if e.Result == nil {
					mark("KV/dedup", Inconclusive, e, "actual operation result", "missing result")
				} else {
					results++
					if !reflect.DeepEqual(want, *e.Result) {
						fail("KV/dedup", fmt.Sprintf("original=%d result=%+v", want.Original, want.Value), fmt.Sprintf("original=%d result=%+v", e.Result.Original, e.Result.Value))
					}
				}
				if e.KV != nil && !reflect.DeepEqual(*e.KV, n.reference.kv.CopyState()) {
					fail("KV/dedup", "state produced by sequential M01/session reference", "observed KV state differs")
				}
			}
			n.applied = e.Index
			n.pending = nil
			if e.Result != nil {
				n.results[e.Index] = *e.Result
			}
		case "state-image":
			image, err := storageformat.DecodeSnapshot(e.Snapshot)
			if n.reference == nil {
				mark("KV/dedup", Inconclusive, e, "independent initial KV/session state", "no reference baseline")
				continue
			}
			boundary, exists := stateEntry(n.state, n.applied)
			term := n.state.BaseTerm
			if exists {
				term = boundary.Term
			}
			want := n.reference.image(t.ClusterID, t.ConfigHash, n.applied, term)
			raw, encodeErr := storageformat.EncodeSnapshot(want)
			if err != nil || encodeErr != nil || image.Index != n.applied || !bytes.Equal(raw, e.Snapshot) {
				fail("KV/dedup", "captured KV/sessions identical to independent applied reference", "actual state image differs")
			}
			results++
		case "snapshot", "install", "restore":
			prefixes++
			if len(e.Snapshot) == 0 || e.State == nil {
				mark("PREFIX", Inconclusive, e, "snapshot bytes and persisted suffix view", "missing attestation material")
				mark("APPLY", Inconclusive, e, "verified restoration baseline", "restored boundary remains conditional")
				mark("KV/dedup", Inconclusive, e, "independent restored KV/session baseline", "missing restored material")
				n.reference = nil
				if e.State != nil && validState(*e.State) {
					n.state = *e.State
					n.unknownState = false
				} else {
					n.unknownState = true
				}
				if e.Kind != "snapshot" {
					n.applied = e.Index
					n.epoch = e.Epoch
					n.bootRestore = false
					n.pending = nil
					n.results = map[uint64]checktrace.Result{}
				}
				continue
			}
			image, err := storageformat.DecodeSnapshot(e.Snapshot)
			if err != nil || e.State == nil || !validState(*e.State) || image.ClusterID != t.ClusterID || image.ConfigHash != t.ConfigHash || image.Index != e.Index || image.Term != e.Term || e.State.BaseIndex != e.Index || e.State.BaseTerm != e.Term || e.Commit != e.State.CommitIndex || e.Applied < e.Index || e.Applied > e.Commit || e.Generation == "" {
				fail("PREFIX", "validated snapshot bound to node/incarnation/base/term/current suffix", "incompatible image, boundary or suffix")
				continue
			}
			// Generation names are diagnostic bindings, not authority to choose CURRENT.
			ordinal, err := strconv.ParseUint(bytesTrimGeneration(e.Generation), 10, 64)
			if err != nil || ordinal == 0 || e.Generation != "gen-"+strconv.FormatUint(ordinal, 10) {
				fail("PREFIX", "canonical generation identity", "invalid generation")
				continue
			}
			if e.Kind == "restore" && !n.bootRestore {
				fail("APPLY", "restore only at a new recovered incarnation", "live prefix replay would reapply old state")
				continue
			}
			if e.Kind == "install" && e.Epoch <= n.epoch {
				fail("APPLY", "new apply epoch for InstallSnapshot", "reused or obsolete installation epoch")
				continue
			}
			if e.Kind == "restore" {
				n.bootRestore = false
			}
			// Preserve observed boundaries even when independent prefix evidence is
			// absent; missing proof must not create spurious later violations.
			n.state = *e.State
			if e.Kind != "snapshot" {
				n.applied = e.Index
				n.epoch = e.Epoch
				n.reference = nil
				n.results = map[uint64]checktrace.Result{}
			}
			if e.Attestation == nil {
				mark("PREFIX", Inconclusive, e, "explicit bound diagnostic attestation", "missing producer binding")
				mark("APPLY", Inconclusive, e, "bound restored prefix before application", "restored boundaries are conditional without attestation")
				continue
			}
			prefix := make([]storageformat.LogEntry, 0)
			if e.Index > uint64(len(committed)) {
				mark("APPLY", Inconclusive, e, "verified snapshot prefix before apply", "prefix witness unavailable")
				mark("PREFIX", Inconclusive, e, "earlier independently observed full prefix", "missing committed prefix witness")
				n.reference = nil
				continue
			}
			independent := true
			for k := uint64(1); k <= e.Index && k != 0; k++ {
				v, ok := committed[k]
				if !ok {
					independent = false
					break
				}
				prefix = append(prefix, v)
			}
			if !independent {
				mark("APPLY", Inconclusive, e, "verified snapshot prefix before apply", "prefix witness unavailable")
				mark("PREFIX", Inconclusive, e, "complete prior committed history", "prefix gap")
				n.reference = nil
				continue
			}
			claimedPrefix := e.PrefixSHA
			if claimedPrefix == "" && e.Attestation != nil {
				claimedPrefix = e.Attestation.PrefixSHA
			}
			digest, err := checktrace.PrefixDigest(prefix, e.Index)
			if err != nil {
				unknown(e, "invalid prefix evidence")
				continue
			}
			imageHash := fmt.Sprintf("%x", sha256.Sum256(e.Snapshot))
			if claimedPrefix == "" && !trustedImages[imageHash] {
				mark("APPLY", Inconclusive, e, "verified snapshot prefix before apply", "prefix witness unavailable")
				mark("PREFIX", Inconclusive, e, "independently bound prefix digest or prior verified transfer image", "snapshot alone is not a command-prefix attestation")
				n.reference = nil
				continue
			}
			if claimedPrefix != "" && claimedPrefix != digest {
				fail("PREFIX", digest, "altered prefix fingerprint")
				continue
			}
			ref := newReference()
			for _, v := range prefix {
				if _, err := ref.apply(v); err != nil {
					independent = false
					break
				}
			}
			want := ref.image(t.ClusterID, t.ConfigHash, e.Index, e.Term)
			encoded, err := storageformat.EncodeSnapshot(want)
			if !independent || err != nil || !bytes.Equal(encoded, e.Snapshot) || e.Index > 0 && prefix[len(prefix)-1].Term != e.Term {
				fail("PREFIX", "snapshot and sessions reconstructed from prior committed history", "boundary, KV or cached-result divergence")
				continue
			}
			suffixOK := true
			for _, v := range e.State.Entries {
				if old, ok := committed[v.Index]; ok && v.Index <= e.Commit && !sameEntry(old, v) {
					suffixOK = false
					fail("PREFIX", "suffix compatible with previous committed history", "committed suffix substitution")
				}
			}
			if !suffixOK {
				continue
			}
			if e.Kind == "snapshot" && e.Applied != n.applied {
				mark("APPLY", Inconclusive, e, "actual apply events through live publication boundary", "publication cursor alone cannot prove apply history")
			}
			trustedImages[imageHash] = true
			n.prefix = map[uint64]storageformat.LogEntry{}
			for _, entry := range prefix {
				n.prefix[entry.Index] = entry
			}
			if t.Profile == "managed-v1" {
				n.durable = e.State
				n.unknownDurable = false
				n.installed = e.Index
				n.installedSHA = imageHash
				covered := true
				for k := e.Index + 1; k <= e.Commit; k++ {
					a, ok := committed[k]
					b, exists := stateEntry(*e.State, k)
					if !ok || !exists || !sameEntry(a, b) {
						covered = false
						break
					}
				}
				if covered {
					n.provenCommit = e.Commit
				} else {
					mark("COMMIT", Inconclusive, e, "previous proven history covering restored checkpoint", "unproven restored suffix")
				}
			}
			n.state = *e.State
			if e.Kind != "snapshot" {
				if n.pending != nil {
					fail("APPLY", "drained old epoch before restore", "apply still in flight")
				}
				n.reference = ref
				n.applied = e.Index
				n.epoch = e.Epoch
				n.results = map[uint64]checktrace.Result{}
			}
		case "rpc-deliver":
			delivered[e.Node] = e
		case "rpc-request":
			requests[e.RPC] = e
		case "peer-response":
			p, positive, complete, reason := checkPeerResponse(t, e, n)
			if !complete {
				mark("INV-06", Inconclusive, e, "correlated durable response evidence", reason)
			} else if positive {
				acks++
				if reason != "" {
					fail("INV-06", "matching persistent state before positive peer response", reason)
				} else {
					responses[e.RPC] = p
				}
			}
		case "peer-received":
			p, ok := responses[e.RPC]
			req, sent := requests[e.RPC]
			if ok && sent && req.Incarnation == n.inc && req.Node == e.Node && bytes.Equal(req.Request, e.Request) && p.Node == e.Peer && p.To == e.Node && p.Term == e.Term && bytes.Equal(p.Wire, e.Wire) {
				received[e.Node] = append(received[e.Node], p)
				if t.Profile == "managed-v1" {
					for _, ack := range unprovenACK {
						if ack.Node == e.Node && ack.Term == p.Term && p.Index >= ack.Index {
							a, ok := stateEntry(p.State, ack.Index)
							if ok && a.Term == ack.Term {
								mark("INV-06", Fail, ack, "durable quorum received BEFORE HTTP completion", "correlated positive peer evidence arrived only later")
							}
						}
					}
				}
			}
		case "client", "http", "response-lost":
			if e.Outcome != "completed" && e.Outcome != "unknown" && e.Outcome != "not_admitted" {
				mark("INV-06", Inconclusive, e, "known outcome classification", "unknown client outcome")
				continue
			}
			if e.Kind == "response-lost" && (e.Acknowledged || e.Outcome == "completed") {
				fail("INV-06", "lost response is not observed client success", "lost response promoted to success")
				continue
			}
			if e.Outcome != "completed" {
				if e.Acknowledged {
					fail("INV-06", "unknown/not_admitted/lost is not definitive success", "ambiguous response labeled acknowledged")
				}
				continue
			}
			acks++
			value, applied := n.results[e.Index]
			if !applied && !t.Complete {
				mark("INV-06", Inconclusive, e, "apply completion before ack", "incomplete apply observations")
				continue
			}
			if e.Role != "leader" || !e.Acknowledged || !applied || e.Result == nil || !reflect.DeepEqual(value, *e.Result) {
				fail("INV-06", "exact completed apply result before positive client response", "early ack or changed original result")
				continue
			}
			if n.unknownDurable {
				mark("INV-06", Inconclusive, e, "observed barriers before client ack", "persistence observation unavailable")
				continue
			}
			entry, persisted := storageformat.LogEntry{}, false
			if n.durable != nil {
				entry, persisted = stateEntry(*n.durable, e.Index)
			}
			if (!persisted || n.durable == nil) && (n.unknownDurable || !t.Complete) {
				mark("INV-06", Inconclusive, e, "observed barriers before client ack", "insufficient persistence evidence")
				continue
			}
			if !persisted || n.durable.CommitIndex < e.Index || entry.Term != e.Term {
				fail("INV-06", "local current-term entry and commit checkpoint persisted before ack", "local persistence missing or too late")
				continue
			}
			if n.provenCommit < e.Index {
				mark("INV-06", Inconclusive, e, "commit independently established before apply/ack", "no earlier distributed commit proof; later persistence/quorum cannot repair an earlier gap")
			}
			quorum := false
			for _, p := range received[e.Node] {
				if p.Term == e.Term && p.Index >= e.Index && p.Node != e.Node {
					other, ok := stateEntry(p.State, e.Index)
					if !ok || !sameEntry(other, entry) {
						continue
					}
					quorum = true
					break
				}
			}
			if !quorum {
				if t.Profile == "managed-v1" {
					unprovenACK = append(unprovenACK, e)
				}
				mark("INV-06", Inconclusive, e, "correlated positive peer response delivered before client ack", "insufficient quorum evidence; commit index alone is not proof")
			}
		case "admission", "received", "proposal":
			// Admission is not a persistence, quorum, effect or success certificate.
		default:
			unknown(e, "unknown diagnostic event kind")
		}
	}
	if managed != nil {
		r.Findings = append(r.Findings, managed.finish()...)
	}
	for _, v := range []struct {
		p string
		n int
	}{{"APPLY", applies}, {"PREFIX", prefixes}, {"KV/dedup", results}, {"INV-06", acks}, {"COMMIT", commitChecks}} {
		if v.n == 0 {
			mark(v.p, Inconclusive, checktrace.Event{}, "property-relevant events", "no qualifying events")
		}
	}
	for _, node := range []string{"n1", "n2", "n3"} {
		n := nodes[node]
		if n == nil {
			continue
		}
		if n.pending != nil {
			mark("APPLY", Inconclusive, checktrace.Event{Node: node, Index: n.pending.Index}, "completion or explicit crash boundary", "unfinished apply")
		}
	}
	if !t.Complete {
		unknown(checktrace.Event{}, "incomplete collection or replay")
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
func bytesTrimGeneration(s string) string {
	if len(s) > 4 && s[:4] == "gen-" {
		return s[4:]
	}
	return ""
}

type peerProof struct {
	Snapshot bool // only a correlated final installed_index receipt

	Node, To    string
	RPC         string
	Index, Term uint64
	State       wal.State
	Wire        []byte
}

func checkPeerResponse(t checktrace.Trace, e checktrace.Event, n *executionNode) (peerProof, bool, bool, string) {
	p := peerProof{Node: e.Node, To: e.Peer, Term: e.Term, Wire: e.Wire, RPC: e.RPC}
	if e.Peer == e.Node || (e.Peer != "n1" && e.Peer != "n2" && e.Peer != "n3") {
		return p, false, false, "self response or peer outside membership"
	}
	if n.unknownDurable || !t.Complete {
		return p, false, false, "persistence trace incomplete or barrier not observed"
	}
	req, err := strictjson.Decode(e.Request, 384*1024)
	if err != nil {
		return p, false, false, "missing request"
	}
	res, err := strictjson.Decode(e.Wire, 384*1024)
	if err != nil {
		return p, false, false, "missing response"
	}
	for _, o := range []map[string]any{req, res} {
		if o["cluster_id"] != t.ClusterID || o["config_hash"] != t.ConfigHash || o["rpc_id"] != e.RPC {
			return p, false, false, "uncorrelated envelope"
		}
	}
	if req["from"] != e.Peer || req["to"] != e.Node || res["from"] != e.Node || res["to"] != e.Peer {
		return p, false, false, "wrong peer identity"
	}
	reqTerm, er := strictjson.Uint(req["term"])
	resTerm, er2 := strictjson.Uint(res["term"])
	if er != nil || er2 != nil || resTerm != e.Term {
		return p, false, false, "missing term"
	}
	positive, appendResponse := res["success"].(bool)
	if !appendResponse {
		granted, vote := res["vote_granted"].(bool)
		if !vote {
			if t.Profile == "managed-v1" {
				accepted, ok := res["accepted"].(bool)
				if !ok || !accepted {
					return p, false, true, ""
				}
				installed, final := res["installed_index"]
				if !final {
					return p, false, true, ""
				} // a chunk receipt is NEVER replication proof
				index, er := strictjson.Uint(installed)
				boundary, er2 := strictjson.Uint(req["last_included_index"])
				if er != nil || er2 != nil || index != boundary || reqTerm != resTerm {
					return p, true, true, "incompatible final snapshot acknowledgement"
				}
				p.Index = index
				p.Snapshot = true
				if n.installed < index || !n.publicationComplete {
					for _, later := range t.Events {
						if later.Sequence > e.Sequence && later.Node == e.Node && later.Incarnation == e.Incarnation && (later.Kind == "install" || later.Kind == "publication" && later.Barrier == "complete") {
							return p, true, true, "final InstallSnapshot ACK before durable publication and memory installation"
						}
					}
					return p, true, false, "missing durable publication/installation observation"
				}
				if n.durable == nil || n.durable.BaseIndex != index {
					return p, true, false, "missing durable installed image evidence"
				}
				p.State = *n.durable
				boundaryTerm, er3 := strictjson.Uint(req["last_included_term"])
				total, er4 := strictjson.Uint(req["total_bytes"])
				next, er5 := strictjson.Uint(res["next_offset"])
				if er3 != nil || er4 != nil || er5 != nil || boundaryTerm != p.State.BaseTerm || next != total || req["done"] != true || req["sha256"] != n.installedSHA || req["snapshot_id"] != n.installedSHA || p.State.HardState.Term != reqTerm {
					return p, true, true, "final snapshot ACK does not bind the installed durable image/term/total"
				}
				return p, true, true, ""
			}
			return p, false, false, "InstallSnapshot partial/final ACK needs distinct durable-image evidence"
		}
		if !granted {
			return p, false, true, ""
		}
		if n.durable == nil || n.durable.HardState.Term != reqTerm || n.durable.HardState.Vote != req["candidate_id"] {
			return p, true, true, "vote response before matching term/vote barrier"
		}
		return p, true, true, ""
	}
	if !positive {
		return p, false, true, ""
	}
	match, er := strictjson.Uint(res["match_index"])
	prev, er2 := strictjson.Uint(req["prev_log_index"])
	prevTerm, er3 := strictjson.Uint(req["prev_log_term"])
	rows, ok := req["entries"].([]any)
	if er != nil || er2 != nil || er3 != nil || !ok || prev > math.MaxUint64-uint64(len(rows)) || match != prev+uint64(len(rows)) || reqTerm != resTerm {
		return p, true, true, "positive append response has incompatible verified-prefix boundary"
	}
	p.Index = match
	if n.durable == nil || n.durable.HardState.Term != reqTerm {
		return p, true, true, "append response before durable term/log"
	}
	p.State = *n.durable
	if prev > 0 {
		entry, ok := stateEntry(p.State, prev)
		if prev == p.State.BaseIndex {
			ok = true
			entry.Term = p.State.BaseTerm
		}
		if !ok || entry.Term != prevTerm {
			return p, true, true, "previous entry not durably observed"
		}
	}
	for j, v := range rows {
		raw, err := json.Marshal(v)
		if err != nil {
			return p, true, false, "invalid request entry"
		}
		index := prev + uint64(j) + 1
		entry, exists := stateEntry(p.State, index)
		if !exists || !bytes.Equal(entry.Raw, raw) {
			return p, true, true, "entry persisted only after ACK or with different payload"
		}
	}
	return p, true, true, ""
}

func executionEntry(n *executionNode, state wal.State, index uint64) (storageformat.LogEntry, bool) {
	if e, ok := stateEntry(state, index); ok {
		return e, true
	}
	if index <= state.BaseIndex && n != nil {
		e, ok := n.prefix[index]
		return e, ok
	}
	return storageformat.LogEntry{}, false
}
