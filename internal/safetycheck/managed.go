package safetycheck

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// managedChecks extends the same execution checker, never calling the Raft
// implementation. Prefixes used here are admitted only by the independent
// snapshot/history checks in CheckExecution.
type managedChecks struct {
	publicationID         map[string]string
	publicationGeneration map[string]string

	trace       checktrace.Trace
	findings    []Finding
	leaders     map[uint64]string
	knownTerm   map[uint64]uint64
	publication map[string]map[string]uint64
	admissions  map[string]checktrace.Event
	sent        map[string]checktrace.Event
	received    map[string]bool
	counts      map[string]int
}

func newManagedChecks(t checktrace.Trace, _ func(string, Status, checktrace.Event, string, string)) *managedChecks {
	if t.Profile != "managed-v1" {
		return nil
	}
	m := &managedChecks{publicationID: map[string]string{}, publicationGeneration: map[string]string{}, trace: t, leaders: map[uint64]string{}, knownTerm: map[uint64]uint64{}, publication: map[string]map[string]uint64{}, admissions: map[string]checktrace.Event{}, sent: map[string]checktrace.Event{}, received: map[string]bool{}, counts: map[string]int{}}
	for _, p := range []string{"LEADERS", "PUBLICATION", "HTTP"} {
		m.findings = append(m.findings, Finding{Property: p, Status: Pass, Scope: "managed-v1 bounded actual runtime events; verified compacted history, causal publication and HTTP", ReplayID: t.ReplayID})
	}
	return m
}
func (m *managedChecks) mark(p string, status Status, e checktrace.Event, want, got string) {
	for i := range m.findings {
		f := &m.findings[i]
		if f.Property != p || f.Status == Fail || f.Status == Inconclusive && status != Fail {
			continue
		}
		f.Status = status
		f.Event = e.Sequence
		f.Index = e.Index
		f.Term = e.Term
		f.Nodes = []string{e.Node}
		f.Expected = want
		f.Observed = got
		f.FirstDivergence = fmt.Sprintf("stream=managed-v1 event=%d node=%s incarnation=%d index=%d", e.Sequence, e.Node, e.Incarnation, e.Index)
	}
}
func (m *managedChecks) event(e checktrace.Event, n *executionNode, nodes map[string]*executionNode, ghost map[uint64]storageformat.LogEntry, proofs map[string][]peerProof) bool {
	key := fmt.Sprintf("%s/%d", e.Node, e.Incarnation)
	switch e.Kind {
	case "status":
		if e.State == nil || !validState(*e.State) {
			m.mark("LEADERS", Inconclusive, e, "actual validated owner view", "missing status state")
			return true
		}
		if e.Applied > e.Scheduled || e.Scheduled > e.Commit || e.Commit > e.State.LastIndex() {
			m.mark("LEADERS", Fail, e, "ordered absolute owner cursors", "inconsistent progress")
		}
		if e.Role == "leader" {
			m.counts["LEADERS"]++
			if prior, ok := m.leaders[e.Term]; ok && prior != e.Node {
				m.mark("LEADERS", Fail, e, "one actual elected leader per term", prior+" and "+e.Node)
			}
			m.leaders[e.Term] = e.Node
			for k := uint64(1); k <= uint64(len(ghost)); k++ {
				g, ok := ghost[k]
				if !ok {
					m.mark("LEADERS", Inconclusive, e, "continuous committed ghost", "gap")
					break
				}
				if e.Term <= m.knownTerm[k] && k > e.Commit {
					continue
				}
				actual, exists := executionEntry(n, *e.State, k)
				if !exists {
					if k <= e.State.BaseIndex {
						m.mark("LEADERS", Inconclusive, e, "verified compacted prefix", "missing prefix evidence")
					} else {
						e.Index = k
						m.mark("LEADERS", Fail, e, "future leader contains earlier committed ghost", "guaranteed entry absent")
					}
				} else if !sameEntry(g, actual) {
					e.Index = k
					m.mark("LEADERS", Fail, e, "leader compatible with entire earlier committed history", "committed identity changed")
				}
			}
		}
		// Log Matching: compare every available common index/term, including the
		// retained prefix, without requiring speculative suffixes to be equal.
		for _, id := range []string{"n1", "n2", "n3"} {
			other := nodes[id]
			if other == nil || id == e.Node {
				continue
			}
			limit := e.State.LastIndex()
			if other.state.LastIndex() < limit {
				limit = other.state.LastIndex()
			}
			firstDifference := uint64(0)
			missing := false
			for k := uint64(1); k <= limit; k++ {
				a, ok := executionEntry(n, *e.State, k)
				b, exists := executionEntry(other, other.state, k)
				if !ok || !exists {
					missing = true
					continue
				}
				if !sameEntry(a, b) && firstDifference == 0 {
					firstDifference = k
				}
				if a.Term == b.Term {
					if firstDifference != 0 {
						e.Index = firstDifference
						m.mark("LEADERS", Fail, e, "Log Matching at every common index/term", "different prefix")
						break
					}
					if missing {
						m.mark("LEADERS", Inconclusive, e, "full matched-log prefix", "missing compacted witness")
					}
				}
			}
		}
		return true
	case "publication":
		if e.Barrier == "begin" {
			m.publication[key] = map[string]uint64{}
			m.publicationID[key] = e.RequestID
			delete(m.publicationGeneration, key)
			n.publicationComplete = false
			return true
		}
		stages := m.publication[key]
		if stages == nil {
			m.mark("PUBLICATION", Inconclusive, e, "publication begin", "missing publication context")
			return true
		}
		if e.RequestID == "" || e.RequestID != m.publicationID[key] {
			m.mark("PUBLICATION", Fail, e, "same publication identity", "mixed publication attempts")
		}
		if e.Generation != "" {
			if old := m.publicationGeneration[key]; old != "" && old != e.Generation {
				m.mark("PUBLICATION", Fail, e, "same selected generation", "generation changed")
			}
			m.publicationGeneration[key] = e.Generation
		}
		stages[e.Barrier] = e.Sequence
		if e.Barrier == "writer-active" {
			m.publicationOrder(e, stages, []string{"snapshot.synced", "wal.synced", "generation.before-rename", "generation.renamed", "current.before-publication", "current.synced", "current.renamed", "current.directory-synced", "writer-active"})
		}
		if e.Barrier == "complete" {
			m.counts["PUBLICATION"]++
			m.publicationOrder(e, stages, []string{"current.directory-synced", "writer-active", "complete"})
			n.publicationComplete = m.publicationReady(stages)
		}
		return true
	case "snapshot-progress":
		m.counts["PUBLICATION"]++
		// A real progress event must follow receipt of a final installed/obsolete
		// response, not merely a chunk receipt. Check exact peer, term and boundary.
		found := false
		for _, p := range proofs[e.Node] {
			if p.Snapshot && p.Node == e.Peer && p.Term == e.Term && p.Index == e.Index {
				found = true
				break
			}
		}
		if !found {
			m.mark("PUBLICATION", Inconclusive, e, "matching final InstallSnapshot response before progress", "no eligible final response")
		}
		return true
	case "snapshot", "install":
		if e.RequestID != m.publicationID[key] || e.Generation != m.publicationGeneration[key] {
			m.mark("PUBLICATION", Fail, e, "snapshot material from same published generation/attempt", "publication/material identity mismatch")
		}
		return false
	case "admission":
		if e.RequestID != "" {
			if e.Code == "read" {
				e.Code = "get"
			}
			m.admissions[e.RequestID] = e
		}
		return false
	case "http":
		m.counts["HTTP"]++
		if e.RequestID == "" {
			m.mark("HTTP", Inconclusive, e, "request correlation ID", "missing ID")
			return false
		}
		var wire struct {
			RequestID                string `json:"request_id"`
			Outcome                  string `json:"outcome"`
			Index                    string `json:"index"`
			Code                     string `json:"code"`
			Applied, Deleted, Exists *bool
			ValueB64                 *string `json:"value_b64"`
		}
		if json.Unmarshal(e.Wire, &wire) != nil || wire.RequestID != e.RequestID || wire.Outcome != e.Outcome {
			m.mark("HTTP", Fail, e, "encoded request ID and outcome classification", "HTTP body contradicts diagnostic classification")
		}
		if e.Outcome == "not_admitted" && e.Index != 0 {
			m.mark("HTTP", Fail, e, "not_admitted without successful admission receipt", "not_admitted claims an admitted/applied slot")
		}
		if e.Outcome == "completed" {
			admission, ok := m.admissions[e.RequestID]
			if !ok {
				m.mark("HTTP", Inconclusive, e, "actual admission for request ID", "unseen request")
			} else if admission.Node != e.Node || admission.Incarnation != e.Incarnation || admission.Index != e.Index || admission.Term != e.Term || !bytes.Equal(admission.Request, e.Request) || admission.Code != e.Code {
				m.mark("HTTP", Fail, e, "same admission/request/slot/term/command", "misattributed completion")
			}
			if e.Role != "leader" || e.ObservedTerm != e.Term {
				m.mark("HTTP", Fail, e, "current leadership at existing final response check", "term changed or old leader")
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(append([]byte(e.Code+"\x00"), e.Request...)))
			if digest != e.Fingerprint {
				m.mark("HTTP", Fail, e, "request fingerprint binding", "different request")
			}

			if e.Result == nil {
				m.mark("HTTP", Fail, e, "encoded HTTP identity and result", "invalid HTTP response")
			} else {
				r := e.Result.Value
				if e.Code == "get" && (wire.Exists == nil || r.Code == "OK" && wire.ValueB64 == nil) || (e.Code == "put" || e.Code == "cas") && (r.Code == "OK" || r.Code == "COMPARE_FAILED") && wire.Applied == nil || e.Code == "delete" && r.Code == "OK" && wire.Deleted == nil {
					m.mark("HTTP", Fail, e, "required HTTP result fields", "missing result field")
				}
				if wire.Index != strconv.FormatUint(e.Result.Original, 10) || wire.Code != string(r.Code) {
					m.mark("HTTP", Fail, e, "original M11 index/code", "changed HTTP result")
				}
				if wire.Applied != nil && *wire.Applied != r.Applied || wire.Deleted != nil && *wire.Deleted != r.Deleted || wire.Exists != nil && *wire.Exists != r.Exists || wire.ValueB64 != nil && *wire.ValueB64 != base64.StdEncoding.EncodeToString(r.Value) {
					m.mark("HTTP", Fail, e, "HTTP value/flags from exact original M01 result", "result substituted")
				}
			}
		}
		m.sent[e.RequestID] = e
		return false
	case "http-received":
		prior, ok := m.sent[e.RequestID]
		if !ok {
			m.mark("HTTP", Inconclusive, e, "server encoding before client receipt", "missing server event")
		} else {
			var a, b any
			_ = json.Unmarshal(prior.Wire, &a)
			_ = json.Unmarshal(e.Wire, &b)
			if !reflect.DeepEqual(a, b) {
				m.mark("HTTP", Fail, e, "received HTTP identical to encoded response", "different response")
			}
			m.received[e.RequestID] = true
		}
		return true
	}
	return false
}
func (m *managedChecks) publicationReady(stages map[string]uint64) bool {
	for _, s := range []string{"snapshot.synced", "wal.synced", "generation.before-rename", "generation.renamed", "current.before-publication", "current.synced", "current.renamed", "current.directory-synced", "writer-active"} {
		if stages[s] == 0 {
			return false
		}
	}
	return true
}
func (m *managedChecks) publicationOrder(e checktrace.Event, stages map[string]uint64, required []string) {
	last := uint64(0)
	for _, s := range required {
		at := stages[s]
		if at == 0 {
			// Later evidence proves an actual early acknowledgement. An event absent
			// from the entire attempt is missing evidence, not an invented violation.
			future := false
			for _, v := range m.trace.Events {
				if v.Sequence <= e.Sequence || v.Node != e.Node || v.Incarnation != e.Incarnation || v.Kind != "publication" {
					continue
				}
				if v.Barrier == "begin" {
					break
				}
				if v.Barrier == s {
					future = true
					break
				}
			}
			status := Inconclusive
			if future {
				status = Fail
			}
			m.mark("PUBLICATION", status, e, "completed "+s+" before "+e.Barrier, "barrier absent or later")
			return
		}
		if at <= last {
			m.mark("PUBLICATION", Fail, e, "publication barriers before CURRENT and writer handoff", "reversed causal dependency")
			return
		}
		last = at
	}
}
func (m *managedChecks) finish() []Finding {
	if !m.trace.Complete {
		for _, p := range []string{"LEADERS", "PUBLICATION", "HTTP"} {
			m.mark(p, Inconclusive, checktrace.Event{}, "complete bounded evidence", "collection incomplete")
		}
	}
	for _, p := range []string{"LEADERS", "PUBLICATION", "HTTP"} {
		if m.counts[p] == 0 {
			m.mark(p, Inconclusive, checktrace.Event{}, "property-relevant actual events", "unexercised")
		}
	}
	for _, e := range m.trace.Events {
		if e.Kind == "http" && e.Outcome == "completed" && !m.received[e.RequestID] {
			m.mark("HTTP", Inconclusive, e, "client-observed completed HTTP or explicit lost classification", "completion delivery not observed")
		}
	}
	distinct := map[string]bool{}
	for _, id := range m.leaders {
		distinct[id] = true
	}
	if len(m.leaders) < 2 || len(distinct) < 2 {
		m.mark("LEADERS", Inconclusive, checktrace.Event{}, "actual leadership in at least two terms", "failover unobserved")
	}
	if len(m.received) == 0 {
		m.mark("HTTP", Inconclusive, checktrace.Event{}, "client-observed HTTP completion", "only server encoding observed")
	}
	return m.findings
}

func (m *managedChecks) committed(e checktrace.Event, index uint64) {
	if m == nil {
		return
	}
	if _, ok := m.knownTerm[index]; !ok {
		m.knownTerm[index] = e.State.HardState.Term
	}
}
