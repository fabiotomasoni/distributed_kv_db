package faultsim

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Adds the missing final-generation axis to the EXISTING finite walk. It does
// not change choices, bounds, profiles, oracle, replay or production recovery.
func nsClosureReport(t *testing.T, m NSManifest, kind string) error {
	t.Helper()
	before, err := json.Marshal(m)
	if err != nil {
		return err
	}
	scope := NSAcceptanceScope{
		CaseSHA: m.Case.SHA, Kind: kind, Domain: NSDomainCutpoint,
		DomainSource: "testing-strategy T-016; pre-m13-review publication/cleanup matrix; M.2 approved trace",
		Coverage:     "existing M.2 finite witnesses, max64/cut; not Cartesian/exhaustive or physical APFS proof",
	}
	r, err := ReportNamespaceAcceptance(nsContext(t), m, scope) // Includes original sealed replay.
	if err != nil {
		return err
	}
	after, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if string(before) != string(after) || r.OriginalP1 != m.Case.Result.P1 || r.OriginalP2 != m.Case.Result.P2 {
		return fmt.Errorf("closure changed source evidence")
	}
	if r.P1Material.Status != NSAcceptPass || r.P1Final.Status != NSAcceptPass || r.LiteralAC016.Status != NSAcceptPass || r.Implications.Status != NSAcceptPass {
		return fmt.Errorf("final existence not established at %s/%s/%d: %+v", m.Profile, m.Model, m.Case.Cut, r)
	}
	if r.P2Authoritative.Value == nil || *r.P2Authoritative.Value != m.Case.Result.P2 || r.Safety.Status != NSAcceptInconclusive {
		return fmt.Errorf("authority/safety changed")
	}
	for name, value := range m.Case.Invariants {
		if !value {
			return fmt.Errorf("model relation %s", name)
		}
	}
	event := NSEvent{Op: "initial", Phase: "boundary"}
	if m.Case.Cut > 0 {
		event = m.Scenario.Events[m.Case.Cut-1]
		event.Data = nil
	}
	row := map[string]any{"kind": kind, "seed": m.Scenario.Seed, "profile": m.Profile, "model": m.Model, "cut": m.Case.Cut, "event": event, "choice": m.Case.Choice, "case_sha": m.Case.SHA, "manifest_sha": m.SHA, "selected": m.Case.Result.Selected, "current": m.Case.Result.Current, "material": r.P1Material.Status, "final": r.P1Final.Status, "authority": r.P2Authoritative.Status, "literal": r.LiteralAC016.Status, "safety": r.Safety.Status, "model_relations": m.Case.Invariants, "witnesses": r.FinalWitnesses, "materializability": r.Materializability, "first": m.Case.Result.First}
	raw, err := json.Marshal(row)
	if err != nil {
		return err
	}
	t.Log("CLOSURE_CASE " + string(raw))
	return nil
}
