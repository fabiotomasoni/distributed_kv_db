//go:build darwin

// Package managedfs owns the OP-M13 administrative capability, not WAL/CURRENT.
// A permission is rotated before effects and withheld until all barriers AND
// descriptor closes succeed. A crashed administrator cannot accidentally grant it.
package managedfs

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storagefs"
)

var ErrManaged = errors.New("managed cluster: refused; verified administrative resolution required")

const MaxRecord = 65536

type Identity struct{ Device, Inode uint64 }
type Binding struct {
	Config     json.RawMessage
	Root, Lock Identity
}
type Fence struct {
	ID       string
	Evidence json.RawMessage
}
type Record struct {
	Version    int
	Home, Lock Identity
	Nodes      [3]Binding
	Permission string
	Mode       string
	Fence      *Fence
}
type envelope struct {
	Payload json.RawMessage
	SHA     string
}
type marker struct {
	Version    int
	Home       string
	Identity   Identity
	Node       string
	Root, Lock Identity
}

func Digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func Secret() (string, error) {
	var b [32]byte
	_, e := rand.Read(b[:])
	return hex.EncodeToString(b[:]), e
}
func seal(v any) ([]byte, error) {
	p, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	return json.Marshal(envelope{p, Digest(p)})
}
func decode(b []byte, v any) error {
	var e envelope
	if len(b) > MaxRecord || json.Unmarshal(b, &e) != nil || Digest(e.Payload) != e.SHA {
		return ErrManaged
	}
	return json.Unmarshal(e.Payload, v)
}
func identity(path string, dir bool) (Identity, error) {
	s, e := os.Lstat(path)
	if e != nil {
		return Identity{}, e
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !ok || s.Mode().Perm()&0077 != 0 || s.Mode()&os.ModeSymlink != 0 || dir != s.IsDir() || !dir && (!s.Mode().IsRegular() || st.Nlink != 1) {
		return Identity{}, ErrManaged
	}
	return Identity{uint64(st.Dev), st.Ino}, nil
}
func read(path string, v any) error {
	b, e := storagefs.ReadPrivate(path, MaxRecord)
	if e != nil {
		return e
	}
	return decode(b, v)
}

// All writes are exclusive, private, immutable staging -> File.Sync/Close ->
// rename -> directory fsync. No failed staging file is removed automatically.
func Publish(dir, name string, v any, cut func(string) error) error {
	b, e := seal(v)
	if e != nil || len(b) > MaxRecord {
		return errors.Join(ErrManaged, e)
	}
	hook := func(s string) error {
		if cut != nil {
			return cut(s)
		}
		return nil
	}
	if e = hook(name + ".before-write"); e != nil {
		return e
	}
	f, e := storagefs.OpenRegular(filepath.Join(dir, name+".next"), true)
	if e != nil {
		return e
	}
	e = storagefs.WriteAll(f, b)
	if e == nil {
		e = hook(name + ".before-sync")
	}
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e == nil {
		e = hook(name + ".closed")
	}
	if e != nil {
		return e
	}
	if e = os.Rename(filepath.Join(dir, name+".next"), filepath.Join(dir, name)); e != nil {
		return e
	}
	if e = hook(name + ".before-directory-sync"); e != nil {
		return e
	}
	if e = storagefs.SyncDirectory(dir); e != nil {
		return e
	}
	return hook(name + ".synced")
}
func Read(home string) (Record, error) { return readRecord(home, false) }
func readRecord(home string, allowStaging bool) (Record, error) {
	var r Record
	id, e := identity(home, true)
	if e != nil {
		return r, e
	}
	if _, e = os.Lstat(filepath.Join(home, "STATE.next")); !allowStaging && !errors.Is(e, os.ErrNotExist) {
		return r, ErrManaged
	}
	if e = read(filepath.Join(home, "STATE"), &r); e != nil {
		return r, e
	}
	lock, e := identity(filepath.Join(home, "LOCK"), false)
	if e != nil || r.Version != 1 || r.Home != id || r.Lock != lock || len(r.Permission) != 64 || (r.Mode != "ready" && r.Mode != "fenced") {
		return r, ErrManaged
	}
	seen := map[string]bool{}
	for _, b := range r.Nodes {
		c, e := config.Parse(b.Config)
		if e != nil || !c.Sessions() || seen[c.NodeID()] || c.DataDir() != filepath.Join(home, c.NodeID()) {
			return r, ErrManaged
		}
		seen[c.NodeID()] = true
	}
	cs, e := Configs(r)
	if e != nil {
		return r, e
	}
	for i := 1; i < 3; i++ {
		if cs[i].Hash() != cs[0].Hash() || cs[i].ClusterID() != cs[0].ClusterID() {
			return r, ErrManaged
		}
	}
	if r.Mode == "fenced" && r.Fence == nil {
		return r, ErrManaged
	}
	if r.Fence != nil && (len(r.Fence.ID) != 64 || !json.Valid(r.Fence.Evidence)) {
		return r, ErrManaged
	}
	entries, e := os.ReadDir(home)
	if e != nil || len(entries) > 6 {
		return r, ErrManaged
	}
	allowed := map[string]bool{"LOCK": true, "STATE": true}
	if allowStaging {
		allowed["STATE.next"] = true
	}
	for _, c := range cs {
		allowed[c.NodeID()] = true
	}
	for _, entry := range entries {
		if !allowed[entry.Name()] {
			return r, ErrManaged
		}
	}
	return r, nil
}
func Configs(r Record) (out [3]config.Config, e error) {
	for i, b := range r.Nodes {
		out[i], e = config.Parse(b.Config)
		if e != nil {
			return out, e
		}
	}
	return out, nil
}
func binding(home string, r Record, i int) error {
	cs, e := Configs(r)
	if e != nil {
		return e
	}
	c := cs[i]
	b := r.Nodes[i]
	root, e := identity(c.DataDir(), true)
	if e != nil || root != b.Root {
		return ErrManaged
	}
	lock, e := identity(filepath.Join(c.DataDir(), "LOCK"), false)
	if e != nil || lock != b.Lock {
		return ErrManaged
	}
	var m marker
	if e = read(filepath.Join(c.DataDir(), "MANAGED"), &m); e != nil {
		return e
	}
	if m.Version != 1 || m.Home != home || m.Identity != r.Home || m.Node != c.NodeID() || m.Root != b.Root || m.Lock != b.Lock {
		return ErrManaged
	}
	volume, e := storagefs.Inspect(c.DataDir())
	if e != nil || volume.Filesystem != "apfs" {
		return ErrManaged
	}
	return nil
}
func Controls(root string) error {
	var m marker
	if e := read(filepath.Join(root, "MANAGED"), &m); e != nil {
		return e
	}
	r, e := Read(m.Home)
	if e != nil {
		return e
	}
	cs, e := Configs(r)
	if e != nil {
		return e
	}
	for i, c := range cs {
		if c.DataDir() == root {
			return binding(m.Home, r, i)
		}
	}
	return ErrManaged
}
func ControlFile(name string, b []byte) error {
	if name == "MANAGED" {
		var m marker
		if e := decode(b, &m); e != nil || m.Version != 1 || m.Home == "" || m.Node == "" {
			return ErrManaged
		}
		return nil
	}
	if name == "FENCE" {
		var f struct{ ID string }
		if e := decode(b, &f); e != nil || len(f.ID) != 64 {
			return ErrManaged
		}
		return nil
	}
	return ErrManaged
}
func Unmanaged(root string) error {
	for _, n := range []string{"MANAGED", "MANAGED.next", "FENCE", "FENCE.next"} {
		if _, e := os.Lstat(filepath.Join(root, n)); !errors.Is(e, os.ErrNotExist) {
			return ErrManaged
		}
	}
	return nil
}
func flock(home string, exclusive bool) (*os.File, error) {
	volume, e := storagefs.Inspect(home)
	if e != nil || volume.Filesystem != "apfs" {
		return nil, ErrManaged
	}
	if _, e := identity(home, true); e != nil {
		return nil, e
	}
	f, e := storagefs.OpenRegular(filepath.Join(home, "LOCK"), false)
	if e != nil {
		return nil, e
	}
	mode := syscall.LOCK_SH
	if exclusive {
		mode = syscall.LOCK_EX
	}
	for {
		e = syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB)
		if !errors.Is(e, syscall.EINTR) {
			break
		}
	}
	if e != nil {
		return nil, errors.Join(e, f.Close())
	}
	named, e := identity(filepath.Join(home, "LOCK"), false)
	st, se := f.Stat()
	if e != nil || se != nil || named.Inode != st.Sys().(*syscall.Stat_t).Ino {
		return nil, errors.Join(ErrManaged, e, se, f.Close())
	}
	return f, nil
}

type Permit struct {
	mu         sync.Mutex
	file       *os.File
	home, root string
	record     Record
	self       *Permit
}

func Enter(home, node, permission string) (*Permit, config.Config, error) {
	var zero config.Config
	f, e := flock(home, false)
	if e != nil {
		return nil, zero, e
	}
	fail := func(e error) (*Permit, config.Config, error) { return nil, zero, errors.Join(e, f.Close()) }
	r, e := Read(home)
	if e != nil || r.Mode != "ready" || Digest([]byte(permission)) != r.Permission {
		return fail(ErrManaged)
	}
	cs, _ := Configs(r)
	for i, c := range cs {
		if c.NodeID() != node {
			continue
		}
		if e = binding(home, r, i); e != nil {
			return fail(e)
		}
		for _, name := range []string{"FENCE", "FENCE.next"} {
			if _, e = os.Lstat(filepath.Join(c.DataDir(), name)); !errors.Is(e, os.ErrNotExist) {
				return fail(ErrManaged)
			}
		}
		p := &Permit{file: f, home: home, root: c.DataDir(), record: r}
		p.self = p
		return p, c, nil
	}
	return fail(ErrManaged)
}
func (p *Permit) Validate(root string) error {
	if p == nil {
		return ErrManaged
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.self != p || p.file == nil || root != p.root {
		return ErrManaged
	}
	r, e := Read(p.home)
	if e != nil || r.Permission != p.record.Permission || r.Mode != "ready" {
		return ErrManaged
	}
	return Controls(root)
}
func (p *Permit) Close() error {
	if p == nil {
		return nil
	}
	if p.self != p {
		return ErrManaged
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.file == nil {
		return nil
	}
	e := p.file.Close()
	p.file = nil
	return e
}

type Admin struct {
	resolving bool
	failure   error
	file      *os.File
	locks     [3]*storagefs.Lock
	home      string
	record    Record
	self      *Admin
	pending   string
	Cut       func(string) error
}

func OpenAdmin(home string) (*Admin, error) { return openAdmin(home, false) }

// OpenResolution is only for the explicit read-only-verify/resolve command.
func OpenResolution(home string) (*Admin, error) { return openAdmin(home, true) }
func openAdmin(home string, resolving bool) (*Admin, error) {
	f, e := flock(home, true)
	if e != nil {
		return nil, e
	}
	a := &Admin{file: f, home: home, resolving: resolving}
	a.self = a
	a.record, e = readRecord(home, resolving)
	if e != nil {
		return nil, errors.Join(e, a.Close())
	}
	cs, _ := Configs(a.record)
	order := []int{0, 1, 2}
	sort.Slice(order, func(i, j int) bool { return cs[order[i]].NodeID() < cs[order[j]].NodeID() })
	for _, i := range order {
		if e = binding(home, a.record, i); e != nil {
			return nil, errors.Join(e, a.Close())
		}
		a.locks[i], e = storagefs.AcquireExisting(cs[i].DataDir())
		if e != nil {
			return nil, errors.Join(e, a.Close())
		}
	}
	return a, nil
}
func (a *Admin) Validate() error {
	if a == nil || a.self != a || a.file == nil {
		return ErrManaged
	}
	r, e := readRecord(a.home, a.resolving)
	if e != nil {
		return e
	}
	if DigestMust(r) != DigestMust(a.record) {
		return ErrManaged
	}
	for i, l := range a.locks {
		if l == nil || l.Check() != nil {
			return ErrManaged
		}
		if e = binding(a.home, r, i); e != nil {
			return e
		}
	}
	return nil
}
func DigestMust(v any) string { b, _ := json.Marshal(v); return Digest(b) }
func (a *Admin) Record() Record {
	b, _ := json.Marshal(a.record)
	var r Record
	_ = json.Unmarshal(b, &r)
	return r
}
func (a *Admin) Configurations() [3]config.Config { c, _ := Configs(a.record); return c }
func (a *Admin) RootLock(i int) *storagefs.Lock {
	if a.Validate() != nil || i < 0 || i > 2 {
		return nil
	}
	return a.locks[i]
}
func (a *Admin) Begin(evidence json.RawMessage) (string, error) {
	if e := a.Validate(); e != nil {
		return "", e
	}
	if a.record.Mode != "ready" {
		return "", ErrManaged
	}
	secret, e := Secret()
	if e != nil {
		return "", e
	}
	id, e := Secret()
	if e != nil {
		return "", e
	}
	a.pending = secret
	a.record.Permission = Digest([]byte(secret))
	a.record.Mode = "fenced"
	a.record.Fence = &Fence{id, evidence}
	if e = Publish(a.home, "STATE", a.record, a.Cut); e != nil {
		return "", e
	}
	for _, c := range a.Configurations() {
		if e = Publish(c.DataDir(), "FENCE", struct{ ID string }{id}, a.Cut); e != nil {
			return "", e
		}
	}
	return id, a.Fenced()
}
func (a *Admin) Fenced() error {
	if e := a.Validate(); e != nil {
		return e
	}
	if a.record.Mode != "fenced" || a.record.Fence == nil {
		return ErrManaged
	}
	for _, c := range a.Configurations() {
		var f struct{ ID string }
		if e := read(filepath.Join(c.DataDir(), "FENCE"), &f); e != nil || f.ID != a.record.Fence.ID {
			return ErrManaged
		}
	}
	return nil
}

// Resolve permission is issued only by an explicit, successfully verified caller.
// The old permission remains revoked even if release crashes or Close fails.
func (a *Admin) Release() (err error) {
	defer func() {
		if err != nil {
			a.failure = errors.Join(a.failure, err)
		}
	}()
	if e := a.Validate(); e != nil {
		return e
	}
	if a.record.Fence == nil {
		return ErrManaged
	}
	if a.resolving {
		if e := os.Remove(filepath.Join(a.home, "STATE.next")); e != nil && !errors.Is(e, os.ErrNotExist) {
			return e
		}
		if e := storagefs.SyncDirectory(a.home); e != nil {
			return e
		}
	}
	if a.pending == "" {
		secret, e := Secret()
		if e != nil {
			return e
		}
		a.pending = secret
		a.record.Permission = Digest([]byte(secret))
		if e = Publish(a.home, "STATE", a.record, a.Cut); e != nil {
			return e
		}
	}
	for _, c := range a.Configurations() {
		for _, name := range []string{"FENCE", "FENCE.next"} {
			p := filepath.Join(c.DataDir(), name)
			if e := os.Remove(p); e != nil && !errors.Is(e, os.ErrNotExist) {
				return e
			}
		}
		if a.Cut != nil {
			if e := a.Cut("fence.release.before-sync"); e != nil {
				return e
			}
		}
		if e := storagefs.SyncDirectory(c.DataDir()); e != nil {
			return e
		}
	}
	a.record.Mode = "ready"
	return Publish(a.home, "STATE", a.record, a.Cut)
}
func (a *Admin) Close() error {
	if a == nil {
		return nil
	}
	if a.self != a {
		return ErrManaged
	}
	var e error
	cs := a.Configurations()
	order := []int{0, 1, 2}
	sort.Slice(order, func(i, j int) bool { return cs[order[i]].NodeID() > cs[order[j]].NodeID() })
	for _, i := range order {
		if a.locks[i] != nil {
			e = errors.Join(e, a.locks[i].Close())
			a.locks[i] = nil
		}
	}
	if a.file != nil {
		e = errors.Join(e, a.file.Close())
		a.file = nil
	}
	if a.Cut != nil {
		e = errors.Join(e, a.Cut("admin.closed"))
	}
	a.failure = errors.Join(a.failure, e)
	return a.failure
}
func (a *Admin) PermissionAfterClose() (string, error) {
	if a == nil || a.self != a {
		return "", ErrManaged
	}
	if a.failure != nil || a.file != nil || a.pending == "" || a.record.Mode != "ready" {
		return "", ErrManaged
	}
	return a.pending, nil
}

// Create supports NEW roots only. There is deliberately no arbitrary adoption.
func Create(home string, raw [3]json.RawMessage, initialize func(config.Config) error) (string, error) {
	if !filepath.IsAbs(home) || initialize == nil {
		return "", ErrManaged
	}
	parent, e := filepath.EvalSymlinks(filepath.Dir(home))
	if e != nil || filepath.Join(parent, filepath.Base(home)) != home {
		return "", ErrManaged
	}
	var cs [3]config.Config
	seen := map[string]bool{}
	for i, b := range raw {
		cs[i], e = config.Parse(b)
		c := cs[i]
		if e != nil || !c.Sessions() || filepath.Base(c.NodeID()) != c.NodeID() || c.DataDir() != filepath.Join(home, c.NodeID()) || seen[c.NodeID()] {
			return "", ErrManaged
		}
		seen[c.NodeID()] = true
		if i > 0 && (c.Hash() != cs[0].Hash() || c.ClusterID() != cs[0].ClusterID()) {
			return "", ErrManaged
		}
	}
	if e = os.Mkdir(home, 0700); e != nil {
		return "", e
	}
	f, e := storagefs.OpenRegular(filepath.Join(home, "LOCK"), true)
	if e != nil {
		return "", e
	}
	e = errors.Join(f.Sync(), f.Close(), storagefs.SyncDirectory(home))
	if e != nil {
		return "", e
	}
	owner, e := flock(home, true)
	if e != nil {
		return "", e
	}
	closed := false
	defer func() {
		if !closed {
			_ = owner.Close()
		}
	}()
	id, e := identity(home, true)
	if e != nil {
		return "", e
	}
	lock, e := identity(filepath.Join(home, "LOCK"), false)
	if e != nil {
		return "", e
	}
	secret, e := Secret()
	if e != nil {
		return "", e
	}
	r := Record{Version: 1, Home: id, Lock: lock, Mode: "ready", Permission: Digest([]byte(secret))}
	for i, c := range cs {
		if e = os.Mkdir(c.DataDir(), 0700); e != nil {
			return "", e
		}
		if e = initialize(c); e != nil {
			return "", e
		}
		ri, e := identity(c.DataDir(), true)
		if e != nil {
			return "", e
		}
		li, e := identity(filepath.Join(c.DataDir(), "LOCK"), false)
		if e != nil {
			return "", e
		}
		r.Nodes[i] = Binding{append(json.RawMessage(nil), raw[i]...), ri, li}
		if e = Publish(c.DataDir(), "MANAGED", marker{1, home, id, c.NodeID(), ri, li}, nil); e != nil {
			return "", e
		}
	}
	if e = Publish(home, "STATE", r, nil); e != nil {
		return "", e
	}
	if e = storagefs.SyncDirectory(filepath.Dir(home)); e != nil {
		return "", e
	}
	e = owner.Close()
	closed = true
	if e != nil {
		return "", e
	}
	return secret, nil
}

func (a *Admin) Resolving() bool { return a != nil && a.resolving }

// AbortUnpublished is only reachable after explicit read-only verification.
// A published READY state and absent root fences prove unlink never started.
func (a *Admin) AbortUnpublished() (err error) {
	defer func() {
		if err != nil {
			a.failure = errors.Join(a.failure, err)
		}
	}()
	if !a.resolving || a.record.Mode != "ready" || a.Validate() != nil {
		return ErrManaged
	}
	if _, err = identity(filepath.Join(a.home, "STATE.next"), false); err != nil {
		return err
	}
	for _, c := range a.Configurations() {
		for _, n := range []string{"FENCE", "FENCE.next"} {
			if _, e := os.Lstat(filepath.Join(c.DataDir(), n)); !errors.Is(e, os.ErrNotExist) {
				return ErrManaged
			}
		}
	}
	secret, err := Secret()
	if err != nil {
		return err
	}
	a.pending = secret
	a.record.Permission = Digest([]byte(secret))
	if err = os.Remove(filepath.Join(a.home, "STATE.next")); err != nil {
		return err
	}
	if err = storagefs.SyncDirectory(a.home); err != nil {
		return err
	}
	return Publish(a.home, "STATE", a.record, a.Cut)
}

var ErrGenerationCapacity = errors.New("managed cluster: offline maintenance required at three generations")

// K's three-generation operational envelope is admission capacity, not retention.
// Never publish a fourth generation that the supported maintenance cannot adopt.
func GenerationRoom(root string) error {
	if e := Controls(root); e != nil {
		return e
	}
	entries, e := os.ReadDir(root)
	if e != nil {
		return e
	}
	count := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "gen-") {
			count++
		}
	}
	if count >= 3 {
		return ErrGenerationCapacity
	}
	return nil
}
