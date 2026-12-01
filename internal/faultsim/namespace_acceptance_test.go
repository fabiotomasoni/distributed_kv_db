package faultsim

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"os"
	"strings"
	"testing"
)

func nsAcceptanceFixture(t *testing.T, name string) NSManifest {
	t.Helper()
	b, e := os.ReadFile("../../docs/fixtures/" + name)
	if e != nil {
		t.Fatal(e)
	}
	m, e := ReadNamespaceManifest(b)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func nsAcceptanceScope(m NSManifest, domain string) NSAcceptanceScope {
	return NSAcceptanceScope{CaseSHA: m.Case.SHA, Kind: "bounded_namespace_diagnostic", Domain: domain, DomainSource: "test harness mapping to T-016 generation publication/cleanup cut", Coverage: "one image and one explicit cut; no exhaustive or whole-criterion conclusion"}
}
func nsAcceptanceRun(t *testing.T, m NSManifest, s NSAcceptanceScope) NSAcceptanceReport {
	t.Helper()
	before, _ := json.Marshal(m)
	r, e := ReportNamespaceAcceptance(nsContext(t), m, s)
	if e != nil {
		t.Fatal(e)
	}
	after, _ := json.Marshal(m)
	if string(before) != string(after) {
		t.Fatal("reporting mutated original manifest")
	}
	if r.OriginalP1 != m.Case.Result.P1 || r.OriginalP2 != m.Case.Result.P2 {
		t.Fatal("changed original predicates")
	}
	return r
}
func nsAcceptanceValues(t *testing.T, r NSAcceptanceReport, material, final, authority bool) {
	t.Helper()
	for _, item := range []struct {
		a    NSAssessment
		want bool
	}{{r.P1Material, material}, {r.P1Final, final}, {r.P2Authoritative, authority}} {
		if item.a.Value == nil || *item.a.Value != item.want {
			t.Fatal(item, r)
		}
		want := NSAcceptFail
		if item.want {
			want = NSAcceptPass
		}
		if item.a.Status != want {
			t.Fatal(item)
		}
	}
	if r.Implications.Status != NSAcceptPass {
		t.Fatal(r.Implications)
	}
}
func TestNamespaceAcceptanceFiveCases(t *testing.T) {
	crc := nsAcceptanceFixture(t, "m13-namespace-invalid-crc.json")
	current := nsAcceptanceFixture(t, "m13-namespace-current-missing.json")
	alias := nsRun(t, current.Scenario, NSProfileB, "SystemCrashModel", 40, NSChoice{Namespace: map[uint64]uint8{30: 1, 40: 4}})
	directory := nsRun(t, current.Scenario, NSProfileB, "SystemCrashModel", 26, NSChoice{Namespace: map[uint64]uint8{2: 1, 26: 4}})
	staged := nsFixture(t)
	for j := range staged.Initial {
		if staged.Initial[j].ID == 1 {
			n := staged.Initial[j]
			delete(n.Names, "gen-1")
			delete(n.Names, "gen-2")
			delete(n.Names, "gen-3")
			n.Names["gen-3.tmp"] = 16
			staged.Initial[j] = n
		}
	}
	staging := nsRun(t, staged, NSProfileA, "SystemCrashModel", 0, NSChoice{})
	all := []NSAcceptanceReport{}
	for _, tc := range []struct {
		name             string
		m                NSManifest
		final, authority bool
		domain           string
	}{{"CRC-A13", crc, true, false, NSDomainDiagnostic}, {"CURRENT-B13", current, true, false, NSDomainCutpoint}, {"ALIAS-CURRENT-B13", alias, true, false, NSDomainCutpoint}, {"ALIAS-DIR-B13", directory, true, true, NSDomainCutpoint}, {"STAGING-ONLY", staging, false, false, NSDomainDiagnostic}} {
		t.Run(tc.name, func(t *testing.T) {
			scope := nsAcceptanceScope(tc.m, tc.domain)
			scope.Safety = NSAcceptanceEvidence{Status: NSAcceptInconclusive, CaseSHA: tc.m.Case.SHA, Source: "M.3 triage", Scope: "no safety violation confirmed; not proof of all applicable invariants"}
			if tc.name == "CRC-A13" {
				scope.CommittedHistory = NSAcceptanceEvidence{Status: NSAcceptPass, CaseSHA: tc.m.Case.SHA, Source: "M.3 guaranteed-prefix diagnostic", Scope: "history materially retained in known synchronized prefix C6/N9/term4/vote n2; not returned by ordinary recovery"}
				scope.RealRecovery = NSAcceptanceEvidence{Status: NSAcceptFail, CaseSHA: tc.m.Case.SHA, Source: "M.3 real OpenSnapshotSessions comparison", Scope: "historical complete-frame CRC rejection; no new execution"}
			}
			r := nsAcceptanceRun(t, tc.m, scope)
			nsAcceptanceValues(t, r, true, tc.final, tc.authority)
			if r.Safety.Status != NSAcceptInconclusive {
				t.Fatal("absence of bug became proof")
			}
			if tc.domain == NSDomainDiagnostic && r.LiteralAC016.Status != NSAcceptInconclusive {
				t.Fatal("diagnostic counted as official AC result")
			}
			if tc.domain == NSDomainCutpoint && r.LiteralAC016.Status != NSAcceptPass {
				t.Fatal(r.LiteralAC016)
			}
			if strings.Contains(tc.name, "ALIAS") && r.Materializability != "not_materializable_with_allowed_primitives" {
				t.Fatal(r.Materializability)
			}
			if len(r.Scope.Conditions) == 0 {
				t.Fatal("profile assumptions missing")
			}
			encoded, e := json.Marshal(r)
			if e != nil {
				t.Fatal(e)
			}
			var decoded NSAcceptanceReport
			if e = json.Unmarshal(encoded, &decoded); e != nil || decoded.ReportVersion != NSAcceptanceVersion {
				t.Fatal(e)
			}
			t.Logf("%s material=%s final=%s authority=%s literal=%s safety=%s real=%s", tc.name, r.P1Material.Status, r.P1Final.Status, r.P2Authoritative.Status, r.LiteralAC016.Status, r.Safety.Status, r.RealRecovery.Status)
			all = append(all, r)
		})
	}
	selected := NamespaceAcceptanceForProfile(all, NSProfileB)
	if len(selected) != 3 {
		t.Fatal("filter lost B reports")
	}
	negative := 0
	for _, r := range selected {
		if r.P2Authoritative.Status == NSAcceptFail {
			negative++
		}
	}
	if negative != 2 {
		t.Fatal("filter hid negative B outcomes")
	}
}

// All synthetic variants remain diagnostic-only. Official-domain membership
// is not guessed from a file name or from a successful predicate.
func nsAcceptanceSingle(t *testing.T, mutate func(*NSScenario)) NSManifest {
	t.Helper()
	s := nsFixture(t)
	for j := range s.Initial {
		if s.Initial[j].ID == 1 {
			n := s.Initial[j]
			delete(n.Names, "gen-1")
			delete(n.Names, "gen-2")
			s.Initial[j] = n
		}
	}
	mutate(&s)
	return nsRun(t, s, NSProfileA, "SystemCrashModel", 0, NSChoice{})
}
func nsAcceptanceNode(s *NSScenario, id uint64, change func(*NSInode)) {
	for j := range s.Initial {
		if s.Initial[j].ID == id {
			change(&s.Initial[j])
			return
		}
	}
	panic("unknown synthetic inode")
}
func TestNamespaceAcceptanceGenerationMatrix(t *testing.T) {
	tests := []struct {
		name                       string
		change                     func(*NSScenario)
		material, final, authority bool
	}{
		{"01-valid-final", func(*NSScenario) {}, true, true, true},
		{"02-incomplete-final", func(s *NSScenario) { nsAcceptanceNode(s, 16, func(n *NSInode) { delete(n.Names, "wal") }) }, false, false, false},
		{"03-valid-staging", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-3.tmp"] = 16 })
		}, true, false, false},
		{"04-incomplete-staging", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-3.tmp"] = 16 })
			nsAcceptanceNode(s, 16, func(n *NSInode) { delete(n.Names, "snapshot") })
		}, false, false, false},
		{"05-unreachable-orphan", func(s *NSScenario) { nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3") }) }, false, false, false},
		{"06-valid-CURRENT", func(*NSScenario) {}, true, true, true},
		{"07-missing-CURRENT", func(s *NSScenario) { nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "CURRENT") }) }, true, true, false},
		{"08-corrupt-CURRENT", func(s *NSScenario) { nsAcceptanceNode(s, 3, func(n *NSInode) { n.Data = []byte("invalid") }) }, true, true, false},
		{"09-CURRENT-missing-generation", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-4"] = 16 })
		}, true, true, false},
		{"10-valid-B-not-authority", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-2"] = 13 })
		}, true, true, false},
		{"11-incompatible-snapshot-WAL", func(s *NSScenario) { nsAcceptanceNode(s, 16, func(n *NSInode) { n.Names["wal"] = 12 }) }, false, false, false},
		{"12-incompatible-v2-identity", func(s *NSScenario) {
			nsAcceptanceNode(s, 2, func(n *NSInode) {
				var fields map[string]any
				if e := json.Unmarshal(n.Data, &fields); e != nil {
					t.Fatal(e)
				}
				delete(fields, "checksum")
				fields["node_id"] = "n2"
				b, e := storageformat.SealSessionIdentity(nsJSON(fields))
				if e != nil {
					t.Fatal(e)
				}
				n.Data = b
			})
		}, false, false, false},
		{"13-incomplete-manifest", func(s *NSScenario) {
			nsAcceptanceNode(s, 3, func(n *NSInode) { n.Data = []byte(`{"format_version":1}`) })
		}, true, true, false},
		{"14-staging-invalid-CRC", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-3.tmp"] = 16 })
			nsAcceptanceNode(s, 18, func(n *NSInode) { n.Data[24] ^= 1 })
		}, false, false, false},
		{"15-material-only", func(s *NSScenario) {
			nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "gen-3"); n.Names["gen-3.tmp"] = 16 })
		}, true, false, false},
		{"16-final-without-authority", func(s *NSScenario) { nsAcceptanceNode(s, 1, func(n *NSInode) { delete(n.Names, "CURRENT") }) }, true, true, false},
		{"17-authority-implies-both", func(*NSScenario) {}, true, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := nsAcceptanceSingle(t, tc.change)
			r := nsAcceptanceRun(t, m, nsAcceptanceScope(m, NSDomainDiagnostic))
			nsAcceptanceValues(t, r, tc.material, tc.final, tc.authority)
			if r.LiteralAC016.Status != NSAcceptInconclusive {
				t.Fatal("synthetic probe counted as official failure/pass")
			}
			if !tc.final && len(r.FinalWitnesses) != 0 {
				t.Fatal("unqualified final accepted")
			}
		})
	}
}
func TestNamespaceAcceptanceDivergenceAndIncompleteEvidence(t *testing.T) {
	m := nsAcceptanceFixture(t, "m13-namespace-invalid-crc.json")
	t.Run("13-incomplete-namespace-envelope", func(t *testing.T) {
		bad := m
		bad.SHA = ""
		r, e := ReportNamespaceAcceptance(nsContext(t), bad, nsAcceptanceScope(bad, NSDomainDiagnostic))
		if !errors.Is(e, ErrInput) || len(r.Issues) == 0 || r.P1Final.Status != NSAcceptInconclusive {
			t.Fatal("source silently resealed", r, e)
		}
	})

	t.Run("18-forged-authority", func(t *testing.T) {
		bad := m
		bad.Case.Result.P2 = true
		b, e := bad.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		bad, e = ReadNamespaceManifest(b)
		if e != nil {
			t.Fatal(e)
		}
		r, e := ReportNamespaceAcceptance(nsContext(t), bad, nsAcceptanceScope(bad, NSDomainDiagnostic))
		if !errors.Is(e, ErrDivergence) || len(r.Issues) == 0 || r.P2Authoritative.Status == NSAcceptPass {
			t.Fatal(r, e)
		}
	})
	t.Run("18-explicit-implications", func(t *testing.T) {
		yes := nsAssessed(true, "", "test")
		no := nsAssessed(false, "", "test")
		if !errors.Is(nsCheckAcceptanceImplications(yes, no, yes), ErrNSAcceptance) || !errors.Is(nsCheckAcceptanceImplications(no, yes, no), ErrNSAcceptance) {
			t.Fatal("implication violation not fatal")
		}
		if *no.Value {
			t.Fatal("predicate repaired to satisfy implication")
		}
	})
	t.Run("19-outside-official-domain", func(t *testing.T) {
		r := nsAcceptanceRun(t, m, nsAcceptanceScope(m, NSDomainDiagnostic))
		if r.P1Final.Status != NSAcceptPass || r.LiteralAC016.Status != NSAcceptInconclusive {
			t.Fatal(r)
		}
	})
	t.Run("20-insufficient-information", func(t *testing.T) {
		r := nsAcceptanceRun(t, m, NSAcceptanceScope{})
		if r.Scope.Domain != NSDomainUnknown || r.Safety.Status != NSAcceptInconclusive || r.CommittedHistory.Status != NSAcceptInconclusive || r.RealRecovery.Status != NSAcceptInconclusive || r.LiteralAC016.Status != NSAcceptInconclusive {
			t.Fatal(r)
		}
	})
	t.Run("20-unbound-external-evidence", func(t *testing.T) {
		scope := nsAcceptanceScope(m, NSDomainDiagnostic)
		scope.Safety = NSAcceptanceEvidence{Status: NSAcceptPass, Source: "unsupported", Scope: "all safety"}
		r, e := ReportNamespaceAcceptance(nsContext(t), m, scope)
		if !errors.Is(e, ErrNSAcceptance) || r.Safety.Status != NSAcceptInconclusive {
			t.Fatal(r, e)
		}
	})
	t.Run("20-official-membership-needs-source", func(t *testing.T) {
		scope := NSAcceptanceScope{Domain: NSDomainCutpoint}
		r, e := ReportNamespaceAcceptance(nsContext(t), m, scope)
		if !errors.Is(e, ErrNSAcceptance) || r.LiteralAC016.Status == NSAcceptPass {
			t.Fatal(r, e)
		}
	})
	t.Run("21-unmaterializable-not-real-PASS", func(t *testing.T) {
		original := nsAcceptanceFixture(t, "m13-namespace-current-missing.json")
		alias := nsRun(t, original.Scenario, NSProfileB, "SystemCrashModel", 40, NSChoice{Namespace: map[uint64]uint8{30: 1, 40: 4}})
		scope := nsAcceptanceScope(alias, NSDomainCutpoint)
		scope.RealRecovery = NSAcceptanceEvidence{Status: NSAcceptPass, CaseSHA: alias.Case.SHA, Source: "forged physical claim", Scope: "claimed real recovery"}
		r, e := ReportNamespaceAcceptance(nsContext(t), alias, scope)
		if !errors.Is(e, ErrNSAcceptance) || len(r.Issues) == 0 || r.RealRecovery.Status == NSAcceptPass {
			t.Fatal(r, e)
		}
	})
	t.Run("22-expired-budget", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		r, e := ReportNamespaceAcceptance(ctx, m, NSAcceptanceScope{})
		if !errors.Is(e, context.Canceled) || r.P1Final.Status != NSAcceptInconclusive || r.LiteralAC016.Status == NSAcceptPass {
			t.Fatal(r, e)
		}
	})
	t.Run("23-A-common-negative", func(t *testing.T) {
		r := nsAcceptanceRun(t, m, nsAcceptanceScope(m, NSDomainDiagnostic))
		if r.P2Authoritative.Status != NSAcceptFail || r.OriginalClassification != "FAIL" || !strings.Contains(strings.Join(r.Scope.Conditions, " "), "conditional") {
			t.Fatal(r)
		}
	})
	t.Run("24-B-sensitivity", func(t *testing.T) {
		b := nsAcceptanceFixture(t, "m13-namespace-current-missing.json")
		r := nsAcceptanceRun(t, b, nsAcceptanceScope(b, NSDomainCutpoint))
		if r.P2Authoritative.Status != NSAcceptFail || r.OriginalClassification != "SENSITIVITY_COUNTEREXAMPLE" {
			t.Fatal(r)
		}
	})
}
func TestNamespaceAcceptanceLegacyCompatibility(t *testing.T) {
	raw, e := os.ReadFile("../../docs/fixtures/m12-session-retry.json")
	if e != nil {
		t.Fatal(e)
	}
	old, e := ReadManifest(raw)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Replay(nsContext(t), old); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"m13-namespace-current-missing.json", "m13-namespace-invalid-crc.json"} {
		m := nsAcceptanceFixture(t, name)
		before, _ := json.Marshal(m)
		_ = nsAcceptanceRun(t, m, nsAcceptanceScope(m, NSDomainDiagnostic))
		after, _ := json.Marshal(m)
		if string(before) != string(after) {
			t.Fatal("legacy manifest changed")
		}
		if _, e = ReplayNamespace(nsContext(t), m); e != nil {
			t.Fatal(e)
		}
	}
}

func TestNamespaceAcceptanceIncompleteValidation(t *testing.T) {
	s := nsFixture(t)
	delete(s.Reference.Expected, 6)
	m := nsRun(t, s, NSProfileA, "SystemCrashModel", 0, NSChoice{})
	if m.Case.Result.Classification != "INCONCLUSIVE" {
		t.Fatal(m.Case.Result)
	}
	r := nsAcceptanceRun(t, m, nsAcceptanceScope(m, NSDomainDiagnostic))
	if r.P1Material.Status != NSAcceptPass || r.P2Authoritative.Status != NSAcceptInconclusive || r.Implications.Status != NSAcceptPass || r.LiteralAC016.Status != NSAcceptInconclusive {
		t.Fatal(r)
	}
	if r.P1Final.Status != NSAcceptPass {
		t.Fatal("independently validated final witness lost")
	}
}

func TestNamespaceAcceptanceBoundObservations(t *testing.T) {
	m := nsAcceptanceSingle(t, func(*NSScenario) {})
	for _, status := range []string{NSAcceptPass, NSAcceptFail, NSAcceptInconclusive} {
		scope := nsAcceptanceScope(m, NSDomainDiagnostic)
		scope.Safety = NSAcceptanceEvidence{Status: status, CaseSHA: m.Case.SHA, Source: "synthetic classifier observation, not a production correctness finding", Scope: "one diagnostic observation; no global or physical guarantee"}
		r := nsAcceptanceRun(t, m, scope)
		if r.Safety.Status != status {
			t.Fatal("external scoped observation lost", r.Safety)
		}
		if r.LiteralAC016.Status != NSAcceptInconclusive || r.RealRecovery.Status != NSAcceptInconclusive {
			t.Fatal("observation promoted unrelated axes")
		}
	}
}
