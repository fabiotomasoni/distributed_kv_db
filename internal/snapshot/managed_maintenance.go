//go:build darwin

package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"

	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type ManagedPlan struct {
	Target                     int
	Active, Archive, Candidate string
	Protected                  []string
}
type ManagedResult struct {
	Complete         bool
	Actions, Removed []string
	Err              error
}
type managedCertificate struct {
	Plan    ManagedPlan
	Files   [3][]GCFile
	Chains  [3]string
	Archive string
}
type ManagedMaintenance struct {
	admin            *managedfs.Admin
	engine           *gcSession
	certificate      managedCertificate
	scans            [3]gcScan
	closed, executed bool
	Cut              func(string) error
}

// OpenManagedMaintenance accepts only the new-root OP-M13 capability with an
// exclusive cluster flock AND all three existing node locks, never a path.
func OpenManagedMaintenance(ctx context.Context, a *managedfs.Admin, target int) (m *ManagedMaintenance, err error) {
	if ctx == nil || ctx.Err() != nil || a.Validate() != nil || a.Record().Mode != "ready" || target < 0 || target > 2 {
		return nil, managedfs.ErrManaged
	}
	m = &ManagedMaintenance{admin: a}
	defer func(owned *ManagedMaintenance) {
		if err != nil && owned.engine != nil {
			err = errors.Join(err, owned.Close())
		}
	}(m)
	m.certificate.Plan.Target = target
	cs := a.Configurations()
	for i, c := range cs {
		plan, e := InspectGC(ctx, c.DataDir(), c, GCReferences{Known: true, Epoch: "managed-offline"})
		if e != nil {
			return nil, e
		}
		for _, b := range plan.Blockers {
			if b != "retention_policy_not_defined" && b != "execution_ownership_and_pins_not_verified" {
				return nil, managedfs.ErrManaged
			}
		}
		if len(plan.Generations) > 3 {
			return nil, managedfs.ErrManaged
		}
		for _, f := range plan.Files {
			if f.Path == "CURRENT.tmp" {
				return nil, managedfs.ErrManaged
			}
		}
		box := &gcSandbox{path: c.DataDir(), cfg: c}
		scan, e := offlineScan(ctx, box)
		if e != nil {
			return nil, e
		}
		if !managedBudget(scan) {
			return nil, wal.ErrLimit
		}
		if _, exists := scan.Data["FENCE"]; exists {
			return nil, managedfs.ErrManaged
		}
		m.scans[i] = scan
		m.certificate.Files[i] = scan.Files
		chain, e := offlineRead(ctx, c, scan, plan.ObservedGeneration)
		if e != nil {
			return nil, e
		}
		m.certificate.Chains[i] = managedfs.DigestMust(chain)
		if i == target {
			root, e := os.OpenRoot(c.DataDir())
			if e != nil {
				return nil, e
			}
			bound, e := root.Stat(".")
			if e != nil {
				_ = root.Close()
				return nil, e
			}
			m.engine = &gcSession{box: box, root: root, bound: bound, lock: a.RootLock(i), states: map[string]string{}, refs: map[*gcHandle]bool{}, epoch: 1, tickets: map[*gcTicket]string{}}
			for _, g := range plan.Generations {
				m.engine.states[g.Name] = "live"
			}
		}
	}
	t, e := m.engine.plan(ctx)
	if e != nil {
		return m, e
	}
	delete(m.engine.tickets, t)
	m.certificate.Plan.Active = t.a
	m.certificate.Plan.Archive = t.b
	m.certificate.Plan.Candidate = t.g
	m.certificate.Plan.Protected = append([]string(nil), t.result.Retained...)
	archive, e := offlineRead(ctx, cs[target], m.scans[target], t.b)
	if e != nil {
		return m, e
	}
	m.certificate.Archive = managedfs.DigestMust(archive)
	return m, nil
}
func (m *ManagedMaintenance) Plan() ManagedPlan {
	p := m.certificate.Plan
	p.Protected = append([]string(nil), p.Protected...)
	return p
}
func (m *ManagedMaintenance) Close() error {
	if m == nil || m.closed || m.engine == nil {
		return nil
	}
	m.closed = true
	return m.engine.root.Close()
} // node locks belong to Admin until AFTER this close

func verifyManagedCertificate(ctx context.Context, a *managedfs.Admin, cert managedCertificate, allowRemoved bool) error {
	if e := a.Validate(); e != nil {
		return e
	}
	cs := a.Configurations()
	p := cert.Plan
	if p.Target < 0 || p.Target > 2 || p.Candidate == "" || p.Active == "" || p.Archive == "" {
		return managedfs.ErrManaged
	}
	for i, c := range cs {
		scan, e := offlineScan(ctx, &gcSandbox{path: c.DataDir(), cfg: c})
		if e != nil {
			return e
		}
		expected := map[string]GCFile{}
		for _, f := range cert.Files[i] {
			expected[f.Path] = f
		}
		for _, f := range scan.Files {
			if f.Path == "FENCE" {
				if !a.Resolving() && a.Record().Mode != "fenced" {
					return managedfs.ErrManaged
				}
				continue
			}
			if f.Path == "FENCE.next" {
				if !a.Resolving() {
					return managedfs.ErrManaged
				}
				continue
			}
			want, ok := expected[f.Path]
			if !ok {
				return managedfs.ErrManaged
			}
			delete(expected, f.Path)
			if i == p.Target && f.Path == p.Candidate {
				f.ModifiedNS = want.ModifiedNS
				f.Size = want.Size
			}
			if !reflect.DeepEqual(f, want) {
				return managedfs.ErrManaged
			}
		}
		for path := range expected {
			if !allowRemoved || i != p.Target || path != p.Candidate && path != p.Candidate+"/wal" && path != p.Candidate+"/snapshot" {
				return managedfs.ErrManaged
			}
		}
		var current currentManifest
		if storageformat.ValidateManifest("CURRENT", scan.Data["CURRENT"]) != nil || json.Unmarshal(scan.Data["CURRENT"], &current) != nil {
			return managedfs.ErrManaged
		}
		chain, e := offlineRead(ctx, c, scan, current.Generation)
		if e != nil || managedfs.DigestMust(chain) != cert.Chains[i] {
			return errors.Join(managedfs.ErrManaged, e)
		}
		if i == p.Target {
			archive, e := offlineRead(ctx, c, scan, p.Archive)
			if e != nil || managedfs.DigestMust(archive) != cert.Archive {
				return errors.Join(managedfs.ErrManaged, e)
			}
		}
	}
	return nil
}
func (m *ManagedMaintenance) Execute(ctx context.Context, p ManagedPlan) ManagedResult {
	fail := func(e error) ManagedResult { return ManagedResult{Err: e} }
	if m == nil || m.closed || m.executed || !reflect.DeepEqual(p, m.Plan()) {
		return fail(managedfs.ErrManaged)
	}
	if e := verifyManagedCertificate(ctx, m.admin, m.certificate, false); e != nil {
		return fail(e)
	}
	raw, e := json.Marshal(m.certificate)
	if e != nil {
		return fail(e)
	}
	if _, e = m.admin.Begin(raw); e != nil {
		return fail(e)
	}
	if e = m.admin.Fenced(); e != nil {
		return fail(e)
	}
	if e = verifyManagedCertificate(ctx, m.admin, m.certificate, false); e != nil {
		return fail(e)
	}
	t, e := m.engine.plan(ctx)
	if e != nil {
		return fail(e)
	}
	if t.a != p.Active || t.b != p.Archive || t.g != p.Candidate {
		return fail(managedfs.ErrManaged)
	}
	m.executed = true
	r := m.engine.execute(ctx, t, gcExecutionOps{cut: func(stage string) error {
		if m.Cut != nil {
			if e := m.Cut(stage); e != nil {
				return e
			}
		}
		if e := m.admin.Fenced(); e != nil {
			return e
		}
		return verifyManagedCertificate(ctx, m.admin, m.certificate, true)
	}})
	result := ManagedResult{Complete: r.Complete, Actions: r.Actions, Removed: r.Removed, Err: r.Err}
	if r.Err != nil || !r.Complete {
		return result
	}
	if e = verifyManagedCertificate(ctx, m.admin, m.certificate, true); e != nil {
		result.Complete = false
		result.Err = e
		return result
	}
	// Close all execution/reader descriptors before releasing the durable fences.
	if e = m.Close(); e == nil {
		e = m.admin.Release()
	}
	if e != nil {
		result.Complete = false
		result.Err = e
	}
	return result
}

// ResolveManaged is explicitly requested, read-only on generation data. Known
// partial G is retained, never resumed/deleted. Unchanged A/B and per-node
// authoritative histories are proven from the durable pre-unlink certificate.
func ResolveManaged(ctx context.Context, a *managedfs.Admin, session string) error {
	r := a.Record()
	if session == "abort-unpublished-fence" && r.Mode == "ready" {
		for _, c := range a.Configurations() {
			scan, e := offlineScan(ctx, &gcSandbox{path: c.DataDir(), cfg: c})
			if e != nil || len(scan.Problems) != 0 {
				return errors.Join(managedfs.ErrManaged, e)
			}
			if _, exists := scan.Data["FENCE"]; exists {
				return managedfs.ErrManaged
			}
			var current currentManifest
			if storageformat.ValidateManifest("CURRENT", scan.Data["CURRENT"]) != nil || json.Unmarshal(scan.Data["CURRENT"], &current) != nil {
				return managedfs.ErrManaged
			}
			if _, e = offlineRead(ctx, c, scan, current.Generation); e != nil {
				return e
			}
		}
		return a.AbortUnpublished()
	}
	if r.Fence == nil || r.Fence.ID != session || session == "" {
		return managedfs.ErrManaged
	}
	var cert managedCertificate
	if e := json.Unmarshal(r.Fence.Evidence, &cert); e != nil {
		return e
	}
	if strings.Contains(cert.Plan.Candidate, "/") {
		return managedfs.ErrManaged
	}
	if e := verifyManagedCertificate(ctx, a, cert, true); e != nil {
		return e
	}
	return a.Release()
}

func managedBudget(scan gcScan) bool {
	return gcBudget(scan, storageformat.MaxManifest, wal.MaxDirectoryBytes)
}

// VerifyManagedRecovery never opens a writer or repairs a tail. For fenced
// sessions it also verifies the durable protected-state certificate, retaining G.
// This diagnostic grants no GC or startup authorization.
func VerifyManagedRecovery(ctx context.Context, a *managedfs.Admin) error {
	if e := a.Validate(); e != nil {
		return e
	}
	r := a.Record()
	if r.Mode == "fenced" {
		if r.Fence == nil {
			return managedfs.ErrManaged
		}
		var cert managedCertificate
		if e := json.Unmarshal(r.Fence.Evidence, &cert); e != nil {
			return e
		}
		return verifyManagedCertificate(ctx, a, cert, true)
	}
	for _, c := range a.Configurations() {
		scan, e := offlineScan(ctx, &gcSandbox{path: c.DataDir(), cfg: c})
		if e != nil {
			return e
		}
		var current currentManifest
		if storageformat.ValidateManifest("CURRENT", scan.Data["CURRENT"]) != nil || json.Unmarshal(scan.Data["CURRENT"], &current) != nil {
			return managedfs.ErrManaged
		}
		if _, e = offlineRead(ctx, c, scan, current.Generation); e != nil {
			return e
		}
	}
	return nil
}
