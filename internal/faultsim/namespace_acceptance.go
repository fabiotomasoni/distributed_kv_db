package faultsim

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

const NSAcceptanceVersion = "quorumkv-m13-acceptance-report-v1"
const NSAcceptPass = "PASS"
const NSAcceptFail = "FAIL"
const NSAcceptInconclusive = "INCONCLUSIVE"
const NSDomainCutpoint = "declared_official_cutpoint"
const NSDomainDiagnostic = "diagnostic_only"
const NSDomainUnknown = "unknown"

var ErrNSAcceptance = errors.New("namespace acceptance: evidence or oracle divergence")

// A value is absent when the property has not been established. Original M.2
// booleans are retained separately; incomplete validation never makes them proof.
type NSAssessment struct {
	Value                  *bool `json:"value,omitempty"`
	Status, Reason, Source string
}

// External observations are supplied by the test harness, NOT inferred from
// absence of a bug. A decisive observation requires exact case binding and a
// reviewable source/scope. This is provenance, not authentication or a new oracle.
type NSAcceptanceEvidence struct {
	Status, CaseSHA, Source, Scope string
}
type NSAcceptanceScope struct {
	CaseSHA                                string
	Kind, Domain, DomainSource             string
	Conditions                             []string
	Coverage                               string // explicit cut/image bounds and omitted cases; no global PASS
	Safety, CommittedHistory, RealRecovery NSAcceptanceEvidence
}
type NSFinalWitness struct {
	Name                                      string
	Inode, Base, BaseTerm, Commit, Last, Term uint64
	Vote                                      string
}
type NSAcceptanceReport struct {
	ReportVersion                                      string
	ID                                                 string
	Seed                                               uint64
	ModelVersion, Common, Profile, CrashModel          string
	Cut                                                int
	ManifestSHA, CaseSHA, SourceRevision               string
	Scope                                              NSAcceptanceScope
	OriginalP1, OriginalP2                             bool
	OriginalClassification                             string
	P1Material, P1Final, P2Authoritative, LiteralAC016 NSAssessment
	Safety, CommittedHistory, RealRecovery             NSAssessment
	Implications                                       NSAssessment
	FinalWitnesses                                     []NSFinalWitness
	RejectedFinals                                     map[string]string
	Materializability, CoverageLimitation              string
	Issues                                             []string
}

func nsUnknown(reason string) NSAssessment {
	return NSAssessment{Status: NSAcceptInconclusive, Reason: reason}
}
func nsAssessed(value bool, reason, source string) NSAssessment {
	status := NSAcceptFail
	if value {
		status = NSAcceptPass
	}
	return NSAssessment{Value: &value, Status: status, Reason: reason, Source: source}
}
func nsExternal(e NSAcceptanceEvidence, sha string) (NSAssessment, error) {
	if e.Status == "" {
		return nsUnknown("no case-bound external observation supplied"), nil
	}
	if e.Status != NSAcceptPass && e.Status != NSAcceptFail && e.Status != NSAcceptInconclusive {
		return nsUnknown("invalid evidence status"), ErrInput
	}
	if e.CaseSHA != sha || e.Source == "" || e.Scope == "" {
		return nsUnknown("external evidence lacks exact case binding/source/scope"), ErrNSAcceptance
	}
	if e.Status == NSAcceptInconclusive {
		a := nsUnknown(e.Scope)
		a.Source = e.Source
		return a, nil
	}
	return nsAssessed(e.Status == NSAcceptPass, e.Scope, e.Source), nil
}

// ReportNamespaceAcceptance consumes a sealed M.2 envelope. It verifies replay
// without writing it, independently validates final pairs and adds diagnostics.
// It never repairs an image, chooses a recovery authority or declares full T-016.
func ReportNamespaceAcceptance(ctx context.Context, m NSManifest, scope NSAcceptanceScope) (NSAcceptanceReport, error) {
	r := NSAcceptanceReport{ReportVersion: NSAcceptanceVersion, ID: m.Scenario.ID, Seed: m.Scenario.Seed, ModelVersion: m.Harness, Common: m.Common, Profile: m.Profile, CrashModel: m.Model, Cut: m.Case.Cut, ManifestSHA: m.SHA, CaseSHA: m.Case.SHA, SourceRevision: m.SourceRevision, Scope: scope, OriginalP1: m.Case.Result.P1, OriginalP2: m.Case.Result.P2, OriginalClassification: m.Case.Result.Classification, RejectedFinals: map[string]string{}, Materializability: "not_checked", CoverageLimitation: scope.Coverage}
	r.P1Material = nsUnknown("manifest not yet verified")
	r.P1Final = r.P1Material
	r.P2Authoritative = r.P1Material
	r.LiteralAC016 = nsUnknown("official-cutpoint membership not established")
	r.Safety = nsUnknown("no independent safety evidence")
	r.CommittedHistory = nsUnknown("required history not independently established")
	r.RealRecovery = nsUnknown("no real recovery observation")
	r.Implications = nsUnknown("predicates not established")
	stop := func(e error) (NSAcceptanceReport, error) { r.Issues = append(r.Issues, e.Error()); return r, e }
	if ctx == nil {
		return stop(ErrInput)
	}
	if e := ctx.Err(); e != nil {
		return stop(e)
	}
	// Marshal, do not call Bytes: reporting must not re-seal changed evidence.
	raw, e := json.Marshal(m)
	if e != nil {
		return stop(e)
	}
	checked, e := ReadNamespaceManifest(raw)
	if e != nil {
		return stop(e)
	}
	if _, e = ReplayNamespace(ctx, checked); e != nil {
		return stop(e)
	}
	if scope.Domain == "" {
		r.Scope.Domain = NSDomainUnknown
	}
	if r.Scope.Kind == "" {
		r.Scope.Kind = "unspecified"
	}
	if r.Scope.Domain != NSDomainCutpoint && r.Scope.Domain != NSDomainDiagnostic && r.Scope.Domain != NSDomainUnknown {
		return stop(ErrInput)
	}
	if r.Scope.Domain == NSDomainCutpoint && (scope.DomainSource == "" || scope.Coverage == "" || scope.Kind == "" || scope.CaseSHA != m.Case.SHA) {
		return stop(fmt.Errorf("%w: official domain needs case binding, provenance and declared coverage", ErrNSAcceptance))
	}
	if r.CoverageLimitation == "" {
		r.CoverageLimitation = "coverage not supplied; no overall acceptance conclusion"
	}
	r.Scope.Conditions = append([]string(nil), scope.Conditions...)
	if m.Profile == NSProfileA {
		r.Scope.Conditions = append(r.Scope.Conditions, "MNS-A-v1 conditional crash-atomic rename assumption; no physical APFS proof")
	} else {
		r.Scope.Conditions = append(r.Scope.Conditions, "MNS-B-v1 abstract sensitivity envelope; negative results retained, not physical APFS evidence")
	}
	// A positive existential witness remains proof even if P2's later history
	// check is inconclusive. Do not poison independent axes with a global outcome.
	if m.Case.Result.P1 || m.Case.Result.Classification != "INCONCLUSIVE" {
		r.P1Material = nsAssessed(m.Case.Result.P1, "unchanged M.2 material predicate, replay verified", m.Case.SHA)
	} else {
		r.P1Material = nsUnknown("M.2 material validation incomplete; original boolean is not conclusive")
	}
	if m.Case.Result.P2 || m.Case.Result.Classification != "INCONCLUSIVE" {
		r.P2Authoritative = nsAssessed(m.Case.Result.P2, m.Case.Result.Classification+": "+m.Case.Result.First, m.Case.SHA)
	} else {
		r.P2Authoritative = nsUnknown("M.2 authoritative validation incomplete; original boolean is not conclusive")
	}

	witnesses, rejected, material, complete, reason, e := nsValidateFinals(ctx, m)
	r.FinalWitnesses = witnesses
	r.RejectedFinals = rejected
	r.Materializability = material
	if e != nil {
		return stop(e)
	}
	if !complete {
		r.P1Final = nsUnknown(reason)
		if !m.Case.Result.P1 {
			r.P1Material = nsUnknown("material validation incomplete within bound; original boolean retained separately")
		}
	}
	if complete {
		r.P1Final = nsAssessed(len(witnesses) > 0, reason, "independent final-path validation using existing codecs/recovery")
	}
	if e = nsCheckAcceptanceImplications(r.P1Material, r.P1Final, r.P2Authoritative); e != nil {
		r.Implications = nsAssessed(false, e.Error(), m.Case.SHA)
		return stop(e)
	}
	if nsImplicationKnown(r.P2Authoritative, r.P1Final) && nsImplicationKnown(r.P1Final, r.P1Material) {
		r.Implications = nsAssessed(true, "P2 => P1-final => P1-material", m.Case.SHA)
	}
	if r.Scope.Domain == NSDomainCutpoint {
		r.LiteralAC016 = r.P1Final
		r.LiteralAC016.Reason = "per-image final existence only; not full AC-016/T-016 acceptance"
	} else {
		r.LiteralAC016 = nsUnknown("diagnostic/unknown domain: predicate result is not an official AC-016 verdict")
	}
	for _, item := range []struct {
		e    NSAcceptanceEvidence
		dest *NSAssessment
	}{{scope.Safety, &r.Safety}, {scope.CommittedHistory, &r.CommittedHistory}, {scope.RealRecovery, &r.RealRecovery}} {
		a, e := nsExternal(item.e, m.Case.SHA)
		*item.dest = a
		if e != nil {
			return stop(e)
		}
	}
	if r.RealRecovery.Status == NSAcceptPass && material == "not_materializable_with_allowed_primitives" {
		r.RealRecovery = nsUnknown("external physical claim contradicts unmaterializable layout; hard evidence divergence")
		return stop(fmt.Errorf("%w: real recovery claimed for an unmaterialized alias layout", ErrNSAcceptance))
	}
	// Successful replay of P2 establishes this narrow history check, not global
	// Raft safety, hardware durability or a real-filesystem recovery run.
	if scope.CommittedHistory.Status == "" && r.P2Authoritative.Status == NSAcceptPass {
		r.CommittedHistory = nsAssessed(true, "required history checked by existing P2 oracle for this model image", m.Case.SHA)
	}
	return r, nil
}
func nsCheckAcceptanceImplications(material, final, authority NSAssessment) error {
	if authority.Value != nil && *authority.Value && final.Value != nil && !*final.Value {
		return fmt.Errorf("%w: P2 true with P1-final false", ErrNSAcceptance)
	}
	if final.Value != nil && *final.Value && material.Value != nil && !*material.Value {
		return fmt.Errorf("%w: P1-final true with P1-material false", ErrNSAcceptance)
	}
	return nil
}

// This does not read CURRENT. Every final path is validated as a complete pair
// at its OWN checkpoint using exactly the existing decoder/recovery components.
func nsValidateFinals(ctx context.Context, m NSManifest) ([]NSFinalWitness, map[string]string, string, bool, string, error) {
	rejected := map[string]string{}
	material := "not_checked"
	negative := func(reason string) ([]NSFinalWitness, map[string]string, string, bool, string, error) {
		return nil, rejected, material, true, reason, nil
	}
	c, e := config.Parse(m.Scenario.Reference.Config)
	if e != nil || !c.Sessions() {
		return negative("invalid v2 configuration")
	}
	links, aliases, e := nsLayout(m.Case.Image)
	if e != nil {
		if errors.Is(e, ErrLimit) {
			return nil, rejected, material, false, "layout validation bound exhausted", nil
		}
		return negative("invalid layout: " + e.Error())
	}
	material = "materializable_under_test_primitives_not_executed"
	if aliases {
		material = "not_materializable_with_allowed_primitives"
	}
	identity, e := nsRead(m.Case.Image, m.Case.Image.Root, "IDENTITY")
	if e != nil {
		return negative(e.Error())
	}
	raw, _ := json.Marshal(map[string]any{"format_version": 2, "cluster_id": c.ClusterID(), "node_id": c.NodeID(), "config_hash": c.Hash()})
	want, e := storageformat.SealSessionIdentity(raw)
	if e != nil || identity.Kind != "file" || links[identity.ID] != 1 || !bytes.Equal(identity.Data, want) {
		return negative("identity/profile mismatch")
	}
	names := []string{}
	for name := range m.Case.Image.Inodes[m.Case.Image.Root].Names {
		if nsGeneration(name) && !strings.HasSuffix(name, ".tmp") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	witnesses := []NSFinalWitness{}
	for _, name := range names {
		if e = ctx.Err(); e != nil {
			return witnesses, rejected, material, false, "validation canceled", e
		}
		pair, err := nsPairAt(ctx, c, m.Case.Image, name, links)
		if err != nil {
			if ctx.Err() != nil {
				return witnesses, rejected, material, false, "validation canceled", ctx.Err()
			}
			rejected[name] = err.Error()
			continue
		}
		inode := m.Case.Image.Inodes[m.Case.Image.Root].Names[name]
		witnesses = append(witnesses, NSFinalWitness{Name: name, Inode: inode, Base: pair.Snapshot.Index, BaseTerm: pair.Snapshot.Term, Commit: pair.State.CommitIndex, Last: pair.State.LastIndex(), Term: pair.State.HardState.Term, Vote: pair.State.HardState.Vote})
	}
	return witnesses, rejected, material, true, "qualified final witnesses at own checkpoints; staging and unreachable inodes excluded", nil
}

// Profile selection retains ALL results for that profile, including negatives.
func NamespaceAcceptanceForProfile(reports []NSAcceptanceReport, profile string) []NSAcceptanceReport {
	out := []NSAcceptanceReport{}
	for _, r := range reports {
		if r.Profile == profile {
			out = append(out, r)
		}
	}
	return out
}

func nsImplicationKnown(antecedent, consequent NSAssessment) bool {
	return antecedent.Value != nil && !*antecedent.Value || consequent.Value != nil && *consequent.Value
}
