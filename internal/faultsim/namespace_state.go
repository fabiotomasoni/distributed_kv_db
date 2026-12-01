package faultsim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

type nsEffect struct {
	Call      uint64
	Op        string
	Dir, U, V uint64
	Name, To  string
}
type nsView struct {
	Image                                                             NSImage
	Synced                                                            map[uint64]int
	Durable                                                           map[uint64]map[string]uint64
	Pending                                                           []nsEffect
	Active                                                            *NSEvent
	Failed, Quarantined, Uncertain, KnownFailure                      bool
	First                                                             string
	WriterOpened, WriterAdopted, OldClosed, Core, Published, Terminal bool
	Planned, Revalidated, Retired                                     bool
	Target                                                            uint64
	Pins                                                              map[uint64]int
	Writers, Publications                                             int
	PlanSHA                                                           string
}

func nsNames(m map[string]uint64) map[string]uint64 {
	v := map[string]uint64{}
	for k, x := range m {
		v[k] = x
	}
	return v
}
func nsClone(i NSImage) NSImage {
	v := NSImage{i.Root, map[uint64]NSInode{}}
	for id, n := range i.Inodes {
		n.Data = bytes.Clone(n.Data)
		if n.Names != nil {
			n.Names = nsNames(n.Names)
		}
		v.Inodes[id] = n
	}
	return v
}
func nsName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00") && len(s) <= 64
}
func nsValidate(s NSScenario, profile, model string) error {
	if s.Version != 1 || s.ID == "" || len(s.ID) > 64 || s.Seed == 0 || len(s.Initial) > 24 || len(s.Events) > 256 || s.Root == 0 || (profile != NSProfileA && profile != NSProfileB) || (model != "ProcessCrash" && model != "SystemCrashModel") {
		return ErrInput
	}
	c, e := config.Parse(s.Reference.Config)
	if e != nil || !c.Sessions() {
		return ErrInput
	}
	used := 0
	ids := map[uint64]bool{}
	gens := map[uint64]bool{}
	publications := 0
	for _, n := range s.Initial {
		for name, id := range n.Names {
			if nsGeneration(name) {
				gens[id] = true
			}
		}
	}
	for _, ev := range s.Events {
		if ev.Op == "mkdir" && ev.Phase == "invoke" && nsGeneration(ev.Name) {
			gens[ev.Inode] = true
		}
		if ev.Op == "publication" && ev.Phase == "state" {
			publications++
		}
	}
	if len(gens) > 3 || publications > 1 {
		return ErrLimit
	}
	for _, n := range s.Initial {
		if n.ID == 0 || ids[n.ID] || (n.Kind != "file" && n.Kind != "directory") || n.Mode&0077 != 0 {
			return ErrInput
		}
		ids[n.ID] = true
		used += len(n.Data)
		if len(n.Names) > 32 {
			return ErrLimit
		}
		for name := range n.Names {
			if !nsName(name) {
				return ErrInput
			}
		}
	}
	for _, ev := range s.Events {
		used += len(ev.Data)
		if ev.Label == "" || len(ev.Label) > 96 {
			return ErrInput
		}
	}
	if used > NSMaxBytes || len(s.Reference.Entries) > 32 || len(s.Reference.Expected) > 16 || len(s.Reference.Floors) > 32 {
		return ErrLimit
	}
	referenceBytes := len(s.Reference.Config)
	for j, entry := range s.Reference.Entries {
		if storageformat.ValidateEntry(entry) != nil {
			return ErrInput
		}
		var fields struct{ Index string }
		if json.Unmarshal(entry, &fields) != nil || fields.Index != fmt.Sprint(j+1) {
			return ErrInput
		}
		referenceBytes += len(entry)
	}
	for _, floor := range s.Reference.Floors {
		if floor.After < 0 || floor.After > len(s.Events) || floor.Commit > floor.Last || floor.Last > uint64(len(s.Reference.Entries)) {
			return ErrInput
		}
		if floor.Vote != "" {
			if _, ok := c.Member(floor.Vote); !ok || floor.Term == 0 {
				return ErrInput
			}
		}
	}
	for index, image := range s.Reference.Expected {
		if image.Index != index || index > uint64(len(s.Reference.Entries)) {
			return ErrInput
		}
		b, e := storageformat.EncodeSnapshot(image)
		if e != nil {
			return ErrInput
		}
		referenceBytes += len(b)
	}
	if referenceBytes > NSMaxBytes {
		return ErrLimit
	}
	if !ids[s.Root] {
		return ErrInput
	}
	return nsCoherent(nsInitial(s).Image)
}
func nsInitial(s NSScenario) *nsView {
	v := &nsView{Image: NSImage{s.Root, map[uint64]NSInode{}}, Pins: map[uint64]int{}, Synced: map[uint64]int{}, Durable: map[uint64]map[string]uint64{}}
	for _, n := range s.Initial {
		n.Data = bytes.Clone(n.Data)
		n.Names = nsNames(n.Names)
		v.Image.Inodes[n.ID] = n
		v.Synced[n.ID] = len(n.Data)
		if n.Kind == "directory" {
			v.Durable[n.ID] = nsNames(n.Names)
		}
	}
	return v
}
func (v *nsView) fail(s string) {
	if v.First == "" {
		v.First = s
	}
	v.Failed = true
	v.KnownFailure = true
	if v.Retired {
		v.Quarantined = true
	}
}
func (v *nsView) effect(ev NSEvent, written int) error {
	n, ok := v.Image.Inodes[ev.Inode]
	switch ev.Op {
	case "create", "mkdir":
		if ok || ev.Inode == 0 || !nsName(ev.Name) {
			return ErrInput
		}
		d, yes := v.Image.Inodes[ev.Dir]
		if !yes || d.Kind != "directory" || d.Names[ev.Name] != 0 {
			return ErrInput
		}
		kind := "file"
		mode := uint32(0600)
		if ev.Op == "mkdir" {
			kind = "directory"
			mode = 0700
		}
		n = NSInode{ID: ev.Inode, Parent: ev.Dir, Kind: kind, Mode: mode, Names: map[string]uint64{}}
		v.Image.Inodes[n.ID] = n
		v.Synced[n.ID] = 0
		if kind == "directory" {
			v.Durable[n.ID] = map[string]uint64{}
		}
		d.Names[ev.Name] = n.ID
		v.Image.Inodes[d.ID] = d
		v.Pending = append(v.Pending, nsEffect{Call: ev.Call, Op: "create", Dir: ev.Dir, U: n.ID, Name: ev.Name})
	case "write":
		if !ok || n.Kind != "file" || written < 0 || written > len(ev.Data) || len(n.Data)+written > NSMaxBytes {
			return ErrInput
		}
		n.Data = append(n.Data, ev.Data[:written]...)
		v.Image.Inodes[n.ID] = n
	case "file_sync":
		if !ok || n.Kind != "file" {
			return ErrInput
		}
		v.Synced[n.ID] = len(n.Data)
	case "dir_sync":
		if !ok || n.Kind != "directory" {
			return ErrInput
		}
		v.Durable[n.ID] = nsNames(n.Names)
		rest := v.Pending[:0]
		for _, p := range v.Pending {
			if p.Dir != n.ID {
				rest = append(rest, p)
			}
		}
		v.Pending = rest
	case "rename":
		d, yes := v.Image.Inodes[ev.Dir]
		if !yes || d.Kind != "directory" || !nsName(ev.Name) || !nsName(ev.To) || ev.Name == ev.To {
			return ErrInput
		}
		u := d.Names[ev.Name]
		old := d.Names[ev.To]
		if u == 0 || old == u {
			return ErrInput
		}
		delete(d.Names, ev.Name)
		d.Names[ev.To] = u
		v.Image.Inodes[d.ID] = d
		v.Pending = append(v.Pending, nsEffect{ev.Call, "rename", d.ID, u, old, ev.Name, ev.To})
	case "unlink", "rmdir":
		d, yes := v.Image.Inodes[ev.Dir]
		if !yes || d.Kind != "directory" || !nsName(ev.Name) {
			return ErrInput
		}
		u := d.Names[ev.Name]
		target, yes := v.Image.Inodes[u]
		if !yes {
			return ErrInput
		}
		if !v.Retired || v.Target == 0 {
			return fmt.Errorf("%w: cleanup not retired", ErrInput)
		}
		if ev.Op == "unlink" && (ev.Dir != v.Target || (ev.Name != "wal" && ev.Name != "snapshot")) {
			return ErrInput
		}
		if ev.Op == "rmdir" && (u != v.Target || len(target.Names) != 0 || len(v.Durable[u]) != 0 || target.Kind != "directory") {
			return ErrInput
		}
		if ev.Name == "snapshot" && v.Durable[v.Target]["wal"] != 0 {
			return fmt.Errorf("%w: first cleanup barrier missing", ErrInput)
		}
		delete(d.Names, ev.Name)
		v.Image.Inodes[d.ID] = d
		v.Pending = append(v.Pending, nsEffect{Call: ev.Call, Op: ev.Op, Dir: d.ID, U: u, Name: ev.Name})
	case "close", "validate": // no implicit file or namespace synchronization
	default:
		return ErrInput
	}
	return nil
}
func (v *nsView) state(ev NSEvent, s NSScenario) error {
	switch ev.Op {
	case "capture":
	case "publication":
		root := v.Image.Inodes[v.Image.Root]
		if !nsMapEqual(root.Names, v.Durable[root.ID]) {
			return ErrInput
		}
		result := nsOracle(context.Background(), s, len(s.Events), v.Image)
		if !result.P2 {
			return ErrInput
		}
		cur, e := nsRead(v.Image, v.Image.Root, "CURRENT")
		if e != nil || v.Synced[cur.ID] != len(cur.Data) {
			return ErrInput
		}
		g, e := nsRead(v.Image, v.Image.Root, result.Selected)
		if e != nil || !nsMapEqual(g.Names, v.Durable[g.ID]) {
			return ErrInput
		}
		for _, id := range g.Names {
			if v.Synced[id] != len(v.Image.Inodes[id].Data) {
				return ErrInput
			}
		}
		v.Published = true
	case "writer_open":
		if !v.Published {
			return ErrInput
		}
		v.WriterOpened = true
	case "writer_adopt":
		if !v.WriterOpened {
			return ErrInput
		}
		v.WriterAdopted = true
	case "old_closed":
		if !v.WriterAdopted {
			return ErrInput
		}
		v.OldClosed = true
	case "core_handoff":
		if !v.OldClosed {
			return ErrInput
		}
		v.Core = true
	case "terminal":
		if !v.Core || v.Failed {
			return ErrInput
		}
		v.Terminal = true
	case "pin":
		if v.Retired && (ev.Inode == v.Target || v.Image.Inodes[ev.Inode].Parent == v.Target) {
			return ErrInput
		}
		v.Pins[ev.Inode]++
	case "unpin":
		if v.Pins[ev.Inode] < 1 {
			return ErrInput
		}
		v.Pins[ev.Inode]--
		if v.Pins[ev.Inode] == 0 {
			delete(v.Pins, ev.Inode)
		}
	case "writer_acquire":
		if v.Retired {
			return ErrInput
		}
		v.Writers++
	case "writer_release":
		if v.Writers < 1 {
			return ErrInput
		}
		v.Writers--
	case "publication_acquire":
		if v.Retired {
			return ErrInput
		}
		v.Publications++
	case "publication_release":
		if v.Publications < 1 {
			return ErrInput
		}
		v.Publications--
	case "gc_plan":
		if !s.ReferencesKnown || v.Writers != 0 || v.Publications != 0 || v.Retired {
			return ErrInput
		}
		if e := nsCleanupProof(s, v.Image, ev.Inode); e != nil {
			return e
		}
		v.Planned = true
		v.PlanSHA = v.inventorySHA()
	case "gc_revalidate":
		if !v.Planned || v.PlanSHA != v.inventorySHA() {
			return ErrInput
		}
		v.Revalidated = true
	case "gc_retire":
		if !v.Revalidated || v.Retired || v.PlanSHA != v.inventorySHA() || v.pinned(ev.Inode) {
			return ErrInput
		}
		for _, id := range s.Protected {
			if id == ev.Inode {
				return ErrInput
			}
		}
		if e := nsCleanupProof(s, v.Image, ev.Inode); e != nil {
			return e
		}
		v.Retired = true
		v.Target = ev.Inode
	case "aggregate":
		if ev.Result != "success" {
			v.fail(ev.Label)
		}
	default:
		return ErrInput
	}
	return nil
}
func nsMapEqual(a, b map[string]uint64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
func nsBuild(s NSScenario, cut int, choice NSChoice, model string) (*nsView, []Trace, error) {
	if cut < 0 || cut > len(s.Events) {
		return nil, nil, ErrInput
	}
	v := nsInitial(s)
	seen := map[uint64]bool{}
	trace := []Trace{}
	for j, ev := range s.Events[:cut] {
		switch ev.Phase {
		case "state":
			if v.Active != nil {
				return nil, nil, ErrInput
			}
			if v.Failed && ev.Op != "aggregate" {
				return nil, nil, ErrInput
			}
			if e := v.state(ev, s); e != nil {
				return nil, nil, e
			}
		case "invoke":
			if ev.Call == 0 || seen[ev.Call] || v.Active != nil || v.Uncertain || v.Failed && ev.Op != "close" {
				return nil, nil, ErrInput
			}
			seen[ev.Call] = true
			c := ev
			v.Active = &c
		case "result":
			if v.Active == nil || v.Active.Call != ev.Call || v.Active.Op != ev.Op {
				return nil, nil, ErrInput
			}
			call := *v.Active
			v.Active = nil
			switch ev.Result {
			case "success":
				n := len(call.Data)
				if call.Op == "write" {
					n = ev.Written
				}
				if e := v.effect(call, n); e != nil {
					return nil, nil, e
				}
			case "failure":
				if call.Op == "write" && ev.Written > 0 {
					if e := v.effect(call, ev.Written); e != nil {
						return nil, nil, e
					}
				}
				v.fail(ev.Label)
			case "unknown":
				if e := v.uncertain(call, choice, model); e != nil {
					return nil, nil, e
				}
				wasKnown := v.KnownFailure
				v.Uncertain = true
				v.fail(ev.Label)
				v.KnownFailure = wasKnown
			default:
				return nil, nil, ErrInput
			}
		default:
			return nil, nil, ErrInput
		}
		trace = append(trace, Trace{At: uint64(j), Sequence: uint64(j + 1), Event: ev.Op + "." + ev.Phase, Node: "namespace", Detail: ev.Label, StateSHA: digest(v)})
	}
	if v.Active != nil {
		if e := v.uncertain(*v.Active, choice, model); e != nil {
			return nil, nil, e
		}
	}
	return v, trace, nil
}
func (v *nsView) uncertain(ev NSEvent, c NSChoice, model string) error {
	switch ev.Op {
	case "file_sync", "dir_sync":
		if c.Unknown[ev.Call] {
			return v.effect(ev, 0)
		}
		return nil
	case "write":
		n, ok := c.Written[ev.Call]
		if !ok {
			n = len(ev.Data)
		}
		return v.effect(ev, n)
	case "create", "mkdir":
		if c.Unknown[ev.Call] {
			return v.effect(ev, 0)
		}
		return nil
	case "rename", "unlink", "rmdir":
		if model == "SystemCrashModel" || c.Unknown[ev.Call] {
			return v.effect(ev, 0)
		}
		return nil
	case "close", "validate":
		return nil
	default:
		return ErrInput
	}
}
func nsCrash(v *nsView, choice NSChoice, profile, model string) (NSImage, error) {
	out := nsClone(v.Image)
	if model == "ProcessCrash" {
		return out, nsCoherent(out)
	}
	for id, n := range out.Inodes {
		if n.Kind == "directory" {
			n.Names = nsNames(v.Durable[id])
			out.Inodes[id] = n
		}
	}
	for _, p := range v.Pending {
		d := out.Inodes[p.Dir]
		mask := choice.Namespace[p.Call]
		switch p.Op {
		case "create":
			if mask > 1 {
				return out, ErrInput
			}
			if mask == 1 {
				d.Names[p.Name] = p.U
			}
		case "rename":
			q := d.Names[p.Name] == p.U
			if profile == NSProfileA {
				if mask > 1 {
					return out, ErrInput
				}
				if mask == 1 {
					delete(d.Names, p.Name)
					d.Names[p.To] = p.U
				}
			} else {
				if mask > 7 || p.V == 0 && mask&2 != 0 {
					return out, ErrInput
				}
				if !q || mask&1 != 0 {
					delete(d.Names, p.Name)
				}
				if mask&4 != 0 {
					d.Names[p.To] = p.U
				} else if mask&2 != 0 {
					delete(d.Names, p.To)
				}
			}
		case "unlink", "rmdir":
			if mask > 1 {
				return out, ErrInput
			}
			if mask == 1 {
				delete(d.Names, p.Name)
			}
		default:
			return out, ErrInput
		}
		out.Inodes[d.ID] = d
	}
	for id, n := range out.Inodes {
		if n.Kind != "file" {
			continue
		}
		synced := v.Synced[id]
		pick, ok := choice.Data[id]
		if !ok {
			pick.Length = len(n.Data)
		}
		if pick.Length < synced || pick.Length > len(n.Data) {
			return out, ErrInput
		}
		n.Data = bytes.Clone(n.Data[:pick.Length])
		seen := map[int]bool{}
		for _, at := range pick.Zero {
			if at < synced || at >= pick.Length || seen[at] {
				return out, ErrInput
			}
			seen[at] = true
			n.Data[at] = 0
		}
		out.Inodes[id] = n
	}
	return out, nsCoherent(out)
}
func nsCoherent(i NSImage) error {
	root, ok := i.Inodes[i.Root]
	if !ok || root.Kind != "directory" {
		return ErrInput
	}
	visits := 0
	var walk func(uint64, map[uint64]bool, int) error
	walk = func(id uint64, anc map[uint64]bool, depth int) error {
		visits++
		if visits > 4096 {
			return ErrLimit
		}
		if depth > 8 || anc[id] {
			return ErrInput
		}
		n, ok := i.Inodes[id]
		if !ok {
			return ErrInput
		}
		if n.Kind == "file" {
			return nil
		}
		if n.Kind != "directory" {
			return ErrInput
		}
		anc[id] = true
		defer delete(anc, id)
		keys := make([]string, 0, len(n.Names))
		for k := range n.Names {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			kid, ok := i.Inodes[n.Names[k]]
			if !nsName(k) || !ok || kid.Kind == "directory" && kid.Parent != id {
				return ErrInput
			}
			if e := walk(kid.ID, anc, depth+1); e != nil {
				return e
			}
		}
		return nil
	}
	return walk(i.Root, map[uint64]bool{}, 0)
}
func nsRead(i NSImage, dir uint64, name string) (NSInode, error) {
	d, ok := i.Inodes[dir]
	if !ok || d.Kind != "directory" {
		return NSInode{}, ErrInput
	}
	n, ok := i.Inodes[d.Names[name]]
	if !ok {
		return n, fmt.Errorf("missing %s", name)
	}
	return n, nil
}
func (v *nsView) inventorySHA() string {
	return digest([]any{v.Image, v.Pins, v.Writers, v.Publications})
}

func (v *nsView) pinned(target uint64) bool {
	if v.Pins[target] != 0 {
		return true
	}
	for _, id := range v.Image.Inodes[target].Names {
		if v.Pins[id] != 0 {
			return true
		}
	}
	return false
}
