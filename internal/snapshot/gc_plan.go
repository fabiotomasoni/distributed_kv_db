//go:build darwin

package snapshot

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

var ErrGCObservation = errors.New("snapshot: invalid, changed or unsafe GC observation")

const gcInventoryLimit = 256 // resource bound, NEVER a retention rule
// GCReferences describes a synthetic scenario, NOT runtime ownership/pin proof.
// Known says the caller enumerated its scenario; no lock/pin is acquired here.
type GCReferences struct {
	Known bool
	Epoch string
	Items []GCReference
}
type GCReference struct{ Kind, Generation, Owner string }
type GCFile struct {
	Path, Kind, SHA256 string
	Device, Inode      uint64
	Size, ModifiedNS   int64
	Mode               uint32
	KeepReasons        []string
}
type GCGeneration struct {
	Name                                                        string
	Number                                                      uint64
	Staging, Valid                                              bool
	BaseIndex, BaseTerm, CommitIndex, LastIndex, Sequence, Term uint64
	Vote, ImageSHA256, LogicalSHA256                            string
}
type GCDependency struct{ From, To, Reason string }
type GCPotential struct {
	Generation string
	Pending    []string
}

// GCPlan is an observation, never an executable deletion capability. The
// historical Phase H API does not acquire execution ownership. AuthorizedDeletes
// remains ALWAYS empty, including a successfully revalidated plan. H.3 uses a
// separate package-private synthetic sandbox capability with the accepted policy.
type GCPlan struct {
	Root, ObservedGeneration, IdentitySHA256, CurrentSHA256 string
	RootDevice, RootInode                                   uint64
	References                                              GCReferences
	Files                                                   []GCFile
	Generations                                             []GCGeneration
	Dependencies                                            []GCDependency
	Potential                                               []GCPotential
	AuthorizedDeletes                                       []string
	Blockers                                                []string
	Observation                                             string
}
type gcScan struct {
	Files    []GCFile
	Data     map[string][]byte
	Problems []string
}

func gcDigest(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func gcNumber(name string) (uint64, bool, bool) {
	staging := strings.HasSuffix(name, ".tmp")
	s := strings.TrimSuffix(name, ".tmp")
	if !strings.HasPrefix(s, "gen-") {
		return 0, false, false
	}
	n, e := strconv.ParseUint(strings.TrimPrefix(s, "gen-"), 10, 64)
	return n, staging, e == nil && n > 0 && s == "gen-"+strconv.FormatUint(n, 10)
}
func gcIdentity(info os.FileInfo) (uint64, uint64) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0
	}
	return uint64(st.Dev), st.Ino
}
func gcPrivate(info os.FileInfo, dir bool) bool {
	if info.Mode().Perm()&0077 != 0 || info.Mode()&os.ModeSymlink != 0 || info.IsDir() != dir {
		return false
	}
	if dir {
		return true
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return info.Mode().IsRegular() && ok && st.Nlink == 1
}
func gcRoot(path string) (string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", ErrGCObservation
	}
	st, e := os.Lstat(path)
	if e != nil || !gcPrivate(st, true) {
		return "", ErrGCObservation
	}
	root, e := filepath.EvalSymlinks(path)
	if e != nil {
		return "", e
	}
	for _, base := range []string{os.TempDir(), "/private/tmp"} {
		b, e := filepath.EvalSymlinks(base)
		if e == nil && root != b && strings.HasPrefix(root, b+string(os.PathSeparator)) {
			return root, nil
		}
	}
	if managedfs.Controls(root) == nil {
		return root, nil
	}
	return "", ErrGCObservation
}
func gcList(root *os.Root) ([]os.DirEntry, error) {
	f, e := root.Open(".")
	if e != nil {
		return nil, e
	}
	rows, e := f.ReadDir(gcInventoryLimit + 1)
	if errors.Is(e, io.EOF) {
		e = nil
	}
	e = errors.Join(e, f.Close())
	if len(rows) > gcInventoryLimit {
		return nil, ErrGCObservation
	}
	return rows, e
}
func gcRead(root *os.Root, name string, limit int64) (GCFile, []byte, error) {
	info, e := root.Lstat(name)
	if e != nil {
		return GCFile{}, nil, e
	}
	dev, ino := gcIdentity(info)
	record := GCFile{Path: name, Device: dev, Inode: ino, Size: info.Size(), ModifiedNS: info.ModTime().UnixNano(), Mode: uint32(info.Mode())}
	if !gcPrivate(info, false) || info.Size() > limit {
		return record, nil, ErrGCObservation
	}
	// Read-only, nonblocking, no-follow descriptor. Root prevents ancestor escape;
	// fstat and Lstat bind the exact inode before/after bounded reading.
	f, e := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return record, nil, e
	}
	before, e := f.Stat()
	if e == nil && (!gcPrivate(before, false) || !os.SameFile(info, before)) {
		e = ErrGCObservation
	}
	var raw []byte
	if e == nil {
		raw, e = io.ReadAll(io.LimitReader(f, limit+1))
	}
	after, statErr := f.Stat()
	e = errors.Join(e, statErr, f.Close())
	named, nameErr := root.Lstat(name)
	if e != nil || nameErr != nil || int64(len(raw)) > limit || !os.SameFile(info, after) || !os.SameFile(info, named) || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
		return record, nil, ErrGCObservation
	}
	record.SHA256 = gcDigest(raw)
	return record, raw, nil
}
func gcInventory(ctx context.Context, root *os.Root) (gcScan, error) {
	result := gcScan{Data: map[string][]byte{}}
	var used int64
	add := func(path, kind string, base *os.Root, name string, limit int64) {
		f, raw, e := gcRead(base, name, limit)
		f.Path = path
		f.Kind = kind
		if e != nil {
			f.KeepReasons = []string{"unsafe_or_unreadable"}
			result.Problems = append(result.Problems, "unsafe_or_unreadable:"+path)
		} else {
			result.Data[path] = raw
		}
		used += max(f.Size, 0)
		result.Files = append(result.Files, f)
	}
	entries, e := gcList(root)
	if e != nil {
		return result, e
	}
	for _, entry := range entries {
		if e = ctx.Err(); e != nil {
			return result, e
		}
		name := entry.Name()
		switch name {
		case "MANAGED", "FENCE":
			add(name, "control", root, name, storageformat.MaxManifest)
			if e := managedfs.ControlFile(name, result.Data[name]); e != nil {
				result.Problems = append(result.Problems, "invalid_managed_control:"+name)
			}
			continue
		case "IDENTITY", "CURRENT", "CURRENT.tmp", "LOCK":
			add(name, "control", root, name, storageformat.MaxManifest)
			continue
		}
		info, e := root.Lstat(name)
		if e != nil {
			return result, e
		}
		dev, ino := gcIdentity(info)
		record := GCFile{Path: name, Kind: "unknown", Device: dev, Inode: ino, Size: info.Size(), ModifiedNS: info.ModTime().UnixNano(), Mode: uint32(info.Mode()), KeepReasons: []string{"unrecognized_path"}}
		_, staging, canonical := gcNumber(name)
		if !canonical || !gcPrivate(info, true) {
			if info.Mode().IsRegular() {
				used += max(info.Size(), 0)
			}
			result.Files = append(result.Files, record)
			result.Problems = append(result.Problems, "unrecognized_or_unsafe_path:"+name)
			continue
		}
		record.Kind = "generation_directory"
		record.KeepReasons = nil
		result.Files = append(result.Files, record)
		gen, e := root.OpenRoot(name)
		if e != nil {
			return result, e
		}
		observed, e := gen.Stat(".")
		if e != nil || !os.SameFile(info, observed) {
			_ = gen.Close()
			return result, ErrGCObservation
		}
		children, e := gcList(gen)
		if e == nil {
			for _, child := range children {
				if ctx.Err() != nil {
					e = ctx.Err()
					break
				}
				path := name + "/" + child.Name()
				kind := "unknown"
				limit := int64(storageformat.MaxManifest)
				switch child.Name() {
				case "snapshot":
					kind = "snapshot"
					limit = storageformat.MaxSnapshot
				case "wal":
					kind = "wal"
					limit = wal.MaxWALBytes
				}
				if kind == "unknown" {
					result.Problems = append(result.Problems, "unexpected_generation_file:"+path)
				}
				add(path, kind, gen, child.Name(), limit)
			}
		}
		e = errors.Join(e, gen.Close())
		if e != nil {
			return result, e
		}
		if len(children) != 2 || children[0].Name() != "snapshot" || children[1].Name() != "wal" { // ReadDir order is not assumed.
			names := make([]string, len(children))
			for i, v := range children {
				names[i] = v.Name()
			}
			sort.Strings(names)
			if len(names) != 2 || names[0] != "snapshot" || names[1] != "wal" {
				if !staging {
					result.Problems = append(result.Problems, "incomplete_generation:"+name)
				}
			}
		}
		if len(result.Files) > gcInventoryLimit || used > wal.MaxDirectoryBytes {
			return result, ErrGCObservation
		}
	}
	if len(result.Files) > gcInventoryLimit || used > wal.MaxDirectoryBytes {
		return result, ErrGCObservation
	}
	if _, fenced := result.Data["FENCE"]; fenced {
		if _, managed := result.Data["MANAGED"]; !managed {
			result.Problems = append(result.Problems, "fence_without_managed_provenance")
		}
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].Path < result.Files[j].Path })
	sort.Strings(result.Problems)
	return result, nil
}

// InspectGC only opens READ-ONLY descriptors; no flock/create/Sync/tail repair,
// publication, runtime attachment or filesystem mutation. Incomplete or corrupt
// authority is recorded as a blocking observation, never repaired or bypassed.
func InspectGC(ctx context.Context, path string, c config.Config, refs GCReferences) (GCPlan, error) {
	return inspectGC(ctx, path, c, refs, nil)
}
func inspectGC(ctx context.Context, path string, c config.Config, refs GCReferences, between func() error) (plan GCPlan, err error) {
	if ctx == nil || !c.Valid() || !c.Sessions() || len(refs.Items) > gcInventoryLimit {
		return plan, ErrGCObservation
	}
	if e := ctx.Err(); e != nil {
		return plan, e
	}
	resolved, e := gcRoot(path)
	if e != nil {
		return plan, e
	}
	if _, e := os.Lstat(filepath.Join(resolved, "MANAGED")); e == nil {
		if e = managedfs.Controls(resolved); e != nil {
			return plan, e
		}
	}
	volume, e := storagefs.Inspect(resolved)
	if e != nil || volume.Filesystem != "apfs" {
		return plan, ErrGCObservation
	}
	root, e := os.OpenRoot(resolved)
	if e != nil {
		return plan, e
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	bound, e := root.Stat(".")
	if e != nil {
		return plan, e
	}
	namedBefore, checkErr := os.Lstat(resolved)
	if checkErr != nil || !gcPrivate(namedBefore, true) || !os.SameFile(bound, namedBefore) {
		return plan, ErrGCObservation
	}
	plan.RootDevice, plan.RootInode = gcIdentity(bound)
	plan.Root = resolved
	scan, e := gcInventory(ctx, root)
	if e != nil {
		return plan, e
	}
	plan.Files = append([]GCFile(nil), scan.Files...)
	for i := range plan.Files {
		plan.Files[i].KeepReasons = append([]string(nil), plan.Files[i].KeepReasons...)
	}
	refs.Items = append([]GCReference(nil), refs.Items...)
	sort.Slice(refs.Items, func(i, j int) bool {
		a, b := refs.Items[i], refs.Items[j]
		if a.Generation != b.Generation {
			return a.Generation < b.Generation
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Owner < b.Owner
	})
	plan.References = refs
	plan.Blockers = append(plan.Blockers, "retention_policy_not_defined", "execution_ownership_and_pins_not_verified")
	plan.Blockers = append(plan.Blockers, scan.Problems...)
	if _, exists := scan.Data["LOCK"]; !exists {
		plan.Blockers = append(plan.Blockers, "lock_identity_missing")
	}
	if !refs.Known {
		plan.Blockers = append(plan.Blockers, "reference_inventory_unknown")
	}
	identity := scan.Data["IDENTITY"]
	plan.IdentitySHA256 = gcDigest(identity)
	expected, _ := json.Marshal(map[string]any{"format_version": 2, "cluster_id": c.ClusterID(), "node_id": c.NodeID(), "config_hash": c.Hash()})
	expected, e = storageformat.SealSessionIdentity(expected)
	if e != nil || storageformat.ValidateSessionIdentity(identity) != nil || !bytes.Equal(identity, expected) {
		plan.Blockers = append(plan.Blockers, "invalid_identity_or_profile")
	}
	current := scan.Data["CURRENT"]
	plan.CurrentSHA256 = gcDigest(current)
	var manifest currentManifest
	if storageformat.ValidateManifest("CURRENT", current) != nil {
		plan.Blockers = append(plan.Blockers, "invalid_current")
	} else {
		_ = json.Unmarshal(current, &manifest)
		plan.ObservedGeneration = manifest.Generation
		plan.Dependencies = append(plan.Dependencies, GCDependency{"CURRENT", manifest.Generation, "authoritative_selection"})
	}
	if raw, exists := scan.Data["CURRENT.tmp"]; exists {
		if storageformat.ValidateManifest("CURRENT", raw) != nil {
			plan.Blockers = append(plan.Blockers, "invalid_current_tmp")
		} else {
			var m currentManifest
			_ = json.Unmarshal(raw, &m)
			plan.Dependencies = append(plan.Dependencies, GCDependency{"CURRENT.tmp", m.Generation, "unpublished_intent_not_authority"})
		}
	}
	names := []string{}
	for _, f := range plan.Files {
		if f.Kind == "generation_directory" {
			names = append(names, f.Path)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		a, at, _ := gcNumber(names[i])
		b, bt, _ := gcNumber(names[j])
		if a != b {
			return a < b
		}
		return !at && bt
	})
	known := map[string]bool{}
	for _, name := range names {
		n, staging, _ := gcNumber(name)
		g := GCGeneration{Name: name, Number: n, Staging: staging}
		known[name] = true
		raw, walBytes := scan.Data[name+"/snapshot"], scan.Data[name+"/wal"]
		image, e := storageformat.DecodeSnapshot(raw)
		if e == nil && (image.ClusterID != c.ClusterID() || image.ConfigHash != c.Hash()) {
			e = ErrProfile
		}
		var state wal.State
		if e == nil {
			replay, replayErr := wal.Replay(bytes.NewReader(walBytes), image.Index, image.Term)
			e = replayErr
			state = replay.State
			if replay.TailBytes != 0 {
				e = ErrGCObservation
			}
		}
		if e == nil {
			// Actual isolated committed-prefix recovery/capture; speculative entries
			// remain validated but unapplied. Pure D code performs no filesystem I/O.
			logical, proofErr := PrepareCompaction(ctx, c, raw, state, state.CommitIndex)
			e = proofErr
			if e == nil {
				encoded, encodeErr := storageformat.EncodeSnapshot(logical)
				e = encodeErr
				g.LogicalSHA256 = gcDigest(encoded)
			}
		}
		if e == nil {
			g.Valid = true
			g.BaseIndex = image.Index
			g.BaseTerm = image.Term
			g.CommitIndex = state.CommitIndex
			g.LastIndex = state.LastIndex()
			g.Sequence = state.Sequence
			g.Term = state.HardState.Term
			g.Vote = state.HardState.Vote
			g.ImageSHA256 = gcDigest(raw)
		} else {
			plan.Blockers = append(plan.Blockers, "invalid_or_incomplete_generation:"+name)
		}
		if name == plan.ObservedGeneration && (!g.Valid || g.Staging || manifest.SHA != g.ImageSHA256 || manifest.Index != strconv.FormatUint(g.BaseIndex, 10) || manifest.Term != strconv.FormatUint(g.BaseTerm, 10)) {
			plan.Blockers = append(plan.Blockers, "selected_generation_mismatch")
		}
		plan.Generations = append(plan.Generations, g)
		plan.Dependencies = append(plan.Dependencies, GCDependency{name, name + "/snapshot", "base_and_kv_sessions"}, GCDependency{name, name + "/wal", "local_term_vote_checkpoint_and_entire_suffix"})
	}
	if !known[plan.ObservedGeneration] {
		plan.Blockers = append(plan.Blockers, "selected_generation_missing")
	}
	protected := map[string][]string{}
	for _, edge := range plan.Dependencies {
		if edge.From == "CURRENT.tmp" {
			protected[edge.To] = append(protected[edge.To], "unpublished_manifest_reference")
		}
	}
	for _, ref := range refs.Items {
		reason := "declared_" + ref.Kind
		switch ref.Kind {
		case "writer", "reader", "install_snapshot", "recovery", "retention", "publication":
		default:
			plan.Blockers = append(plan.Blockers, "unknown_reference_kind")
			reason = "unknown_reference"
		}
		if !known[ref.Generation] || ref.Owner == "" {
			plan.Blockers = append(plan.Blockers, "unresolved_reference:"+ref.Generation)
		}
		protected[ref.Generation] = append(protected[ref.Generation], reason)
		plan.Dependencies = append(plan.Dependencies, GCDependency{"reference:" + ref.Owner, ref.Generation, reason})
	}
	for _, edge := range plan.Dependencies {
		if edge.From == "CURRENT.tmp" && !known[edge.To] {
			plan.Blockers = append(plan.Blockers, "unresolved_unpublished_intent:"+edge.To)
		}
	}
	sound := true
	for _, b := range plan.Blockers {
		if b != "retention_policy_not_defined" && b != "execution_ownership_and_pins_not_verified" {
			sound = false
		}
	}
	var currentGen GCGeneration
	for _, g := range plan.Generations {
		if g.Name == plan.ObservedGeneration {
			currentGen = g
		}
	}
	for _, g := range plan.Generations {
		uncovered := g.CommitIndex > currentGen.CommitIndex || g.LastIndex > currentGen.LastIndex || g.BaseIndex > currentGen.BaseIndex
		reasons := []string{"retention_decision_required"}
		if uncovered {
			reasons = append(reasons, "history_or_suffix_not_covered_by_current")
		}
		if !g.Valid {
			reasons = append(reasons, "invalid_or_incomplete_preserve_evidence")
		}
		if g.Staging {
			reasons = append(reasons, "incomplete_publication_or_orphan_unproven")
		}
		if g.Name == plan.ObservedGeneration {
			reasons = append(reasons, "active_recovery_source", "required_committed_and_speculative_suffix")
		}
		reasons = append(reasons, protected[g.Name]...)
		if !refs.Known {
			reasons = append(reasons, "unknown_active_references")
		}
		if sound && !uncovered && g.Valid && !g.Staging && g.Name != plan.ObservedGeneration && refs.Known && len(protected[g.Name]) == 0 {
			plan.Potential = append(plan.Potential, GCPotential{g.Name, []string{"retention_decision", "committed_history_and_suffix_coverage_proof", "coordinated_reference_revalidation", "approved_delete_and_directory_sync_protocol"}})
		}
		for i := range plan.Files {
			f := &plan.Files[i]
			if f.Path == g.Name || strings.HasPrefix(f.Path, g.Name+"/") {
				f.KeepReasons = append(f.KeepReasons, reasons...)
			}
		}
	}
	for i := range plan.Files {
		f := &plan.Files[i]
		if !strings.Contains(f.Path, "/") && f.Kind == "control" {
			f.KeepReasons = append(f.KeepReasons, "control_or_unpublished_intent_preserved")
			if f.Path == "LOCK" {
				f.KeepReasons = append(f.KeepReasons, "inode_does_not_prove_lock_ownership")
			}
		}
		sort.Strings(f.KeepReasons)
	}
	sort.Strings(plan.Blockers)
	plan.Blockers = uniqueGC(plan.Blockers)
	sort.Slice(plan.Dependencies, func(i, j int) bool {
		a, b := plan.Dependencies[i], plan.Dependencies[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.To != b.To {
			return a.To < b.To
		}
		return a.Reason < b.Reason
	})
	if between != nil {
		if e = between(); e != nil {
			return plan, e
		}
	}
	after, e := gcInventory(ctx, root)
	if e != nil {
		return plan, e
	}
	if !reflect.DeepEqual(scan, after) {
		return plan, ErrGCObservation
	}
	named, e := os.Lstat(resolved)
	if e != nil || !os.SameFile(bound, named) {
		return plan, ErrGCObservation
	}
	plan.Observation = gcPlanDigest(plan)
	return plan, nil
}
func uniqueGC(values []string) []string {
	out := values[:0]
	for _, v := range values {
		if len(out) == 0 || out[len(out)-1] != v {
			out = append(out, v)
		}
	}
	return out
}
func gcPlanDigest(plan GCPlan) string {
	plan.Observation = ""
	raw, _ := json.Marshal(plan)
	return gcDigest(raw)
}

// RevalidateGC detects changed files, inode identity, CURRENT, WAL, declarations
// or plan tampering. A matching observation remains BLOCKED and authorizes no I/O.
func RevalidateGC(ctx context.Context, path string, c config.Config, refs GCReferences, prior GCPlan) (GCPlan, error) {
	if prior.Observation == "" || gcPlanDigest(prior) != prior.Observation {
		return GCPlan{}, ErrGCObservation
	}
	fresh, e := InspectGC(ctx, path, c, refs)
	if e != nil {
		return fresh, e
	}
	if fresh.Observation != prior.Observation {
		return fresh, ErrGCObservation
	}
	return fresh, nil
}
