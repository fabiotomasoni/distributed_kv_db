package raft

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/applier"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshot"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func liveConfig(t *testing.T, root string) config.Config {
	t.Helper()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct{ Configuration map[string]any }
	_ = json.Unmarshal(raw, &fixture)
	fixture.Configuration["data_dir"] = root
	raw, _ = json.Marshal(fixture.Configuration)
	c, e := config.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func liveSeed(t *testing.T, c config.Config) {
	t.Helper()
	s, e := wal.BootstrapSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	entries := []json.RawMessage{
		json.RawMessage(`{"command":{"client_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","expected":{"exists":false},"key":"x","new_value_b64":"QQ==","sequence":1},"index":"1","kind":"cas","term":"1"}`),
		json.RawMessage(`{"command":{"client_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected":{"exists":true,"value_b64":"Wg=="},"key":"x","new_value_b64":"Qg==","sequence":1},"index":"2","kind":"cas","term":"1"}`),
		json.RawMessage(`{"command":{"key":"x"},"index":"3","kind":"read","term":"1"}`),
	}
	raw, _ := json.Marshal(map[string]any{"hard_state": map[string]any{"current_term": "4", "voted_for": "n3"}, "replace_suffix": map[string]any{"from_index": "1", "entries": entries}, "commit_index": "3"})
	if _, e = s.Append(raw); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func liveService(t *testing.T, c config.Config, cut func(context.Context, string) error, send ...Sender) (*Service, *wal.Store) {
	t.Helper()
	disk, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	factory := func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
		return nil, ErrUnsupported
	}
	s, e := NewService(c, disk, Options{SnapshotRecovery: true, InstallSnapshot: factory, LiveSwitchTestRoot: c.DataDir(), Commit: true, Reads: true, Sessions: true, Clock: newClock(), Draw: minimum, ApplyCapacity: 2})
	if e != nil {
		_ = disk.Close()
		t.Fatal(e)
	}
	s.liveSwitch.cut = cut
	var sender Sender = senderFunc(func(context.Context, peerprotocol.Message) (peerprotocol.Message, error) {
		return peerprotocol.Message{}, ErrClosed
	})
	if len(send) > 0 {
		sender = send[0]
	}
	if e = s.Start(sender); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = s.Shutdown(deadline(t)); _ = disk.Close() })
	return s, disk
}
func liveLogical(t *testing.T, c config.Config, image []byte, log wal.State) storageformat.Snapshot {
	t.Helper()
	r, e := snapshot.RecoverCommitted(deadline(t), c, image, log, 1)
	if e != nil {
		t.Fatal(e)
	}
	a, e := applier.New(r.Machine, applier.Config{Capacity: 1, InitialIndex: r.LastApplied})
	if e != nil {
		t.Fatal(e)
	}
	b, e := a.Park(deadline(t))
	if e != nil {
		t.Fatal(e)
	}
	term := log.BaseTerm
	if log.CommitIndex > log.BaseIndex {
		term = log.Entries[log.CommitIndex-log.BaseIndex-1].Term
	}
	result, e := snapshot.Capture(deadline(t), b, snapshot.Proof{LastApplied: log.CommitIndex, ScheduledApplyIndex: log.CommitIndex, CommitIndex: log.CommitIndex, ApplyEpoch: 1, TermAt: func(uint64) (uint64, error) { return term, nil }})
	_ = b.Release(context.Background())
	_ = a.Shutdown(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	return result
}
func TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix(t *testing.T) {
	c := liveConfig(t, t.TempDir())
	liveSeed(t, c)
	captured, release := make(chan struct{}), make(chan struct{})
	s, disk := liveService(t, c, func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(captured)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	originalWorker := s.application.applier
	originalApp := s.application
	switched := make(chan switchResult, 1)
	go func() { g, e := s.SwitchGenerationForTesting(deadline(t)); switched <- switchResult{g, e} }()
	select {
	case <-captured:
	case <-deadline(t).Done():
		t.Fatal("no capture")
	}
	if _, e := s.SwitchGenerationForTesting(deadline(t)); !errors.Is(e, ErrFull) {
		t.Fatal("unbounded concurrent switches", e)
	}
	entries := []any{
		map[string]any{"index": "4", "term": "5", "kind": "put", "command": map[string]any{"key": "x", "value_b64": "Qw==", "client_id": "cccccccccccccccccccccccccccccccc", "sequence": 1}},
		map[string]any{"index": "5", "term": "5", "kind": "delete", "command": map[string]any{"key": "x", "client_id": "dddddddddddddddddddddddddddddddd", "sequence": 1}},
		map[string]any{"index": "6", "term": "5", "kind": "cas", "command": map[string]any{"key": "x", "expected": map[string]any{"exists": false}, "new_value_b64": "RA==", "client_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "sequence": 2}},
		map[string]any{"index": "7", "term": "5", "kind": "cas", "command": map[string]any{"key": "x", "expected": map[string]any{"exists": false}, "new_value_b64": "RA==", "client_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "sequence": 2}},
		map[string]any{"index": "8", "term": "5", "kind": "read", "command": map[string]any{"key": "x"}},
		map[string]any{"index": "9", "term": "5", "kind": "put", "command": map[string]any{"key": "speculative", "value_b64": "Wg==", "client_id": "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", "sequence": 1}},
	}
	req := wire(t, c, peerprotocol.Append, "n2", 5, map[string]any{"leader_id": "n2", "prev_log_index": "3", "prev_log_term": "1", "entries": entries, "leader_commit": "8"})
	if _, e := s.Handle(deadline(t), req); e != nil {
		t.Fatal(e)
	}
	applied, e := s.WaitApplied(deadline(t), LocalAppend{8, 5})
	if e != nil || !bytes.Equal(applied.Result.Value, []byte("D")) {
		t.Fatal(applied, e)
	}
	if _, e = s.Handle(deadline(t), voteRequest(t, c, "n3", 6, 100, 5)); e != nil {
		t.Fatal(e)
	}
	old := disk.State()
	oldImage := disk.SnapshotImage()
	want := liveLogical(t, c, oldImage, old)
	close(release)
	var result switchResult
	select {
	case result = <-switched:
	case <-deadline(t).Done():
		t.Fatal("switch timeout")
	}
	if result.err != nil || result.generation != "gen-2" {
		t.Fatal(result)
	}
	st := s.Status()
	if st.LastApplied != 8 || st.ScheduledApplyIndex != 8 || st.CommitIndex != 8 || st.LastIndex != 9 || st.Term != 6 || st.Vote != "n3" || st.ApplyEpoch != 1 || s.application != originalApp || s.application.applier != originalWorker {
		t.Fatal(st)
	}
	now := disk.State()
	if now.BaseIndex != 3 || now.HardState != old.HardState || now.CommitIndex != old.CommitIndex || now.LastIndex() != old.LastIndex() || !reflect.DeepEqual(now.Entries, old.Entries[3:]) {
		t.Fatal(now)
	}
	if got := liveLogical(t, c, disk.SnapshotImage(), now); !reflect.DeepEqual(want, got) {
		t.Fatal("KV/session/fingerprint/result recovery mismatch", want, got)
	}
	if e = s.Shutdown(deadline(t)); e != nil {
		t.Fatal(e)
	}
	_ = disk.Close()
	oldBytes, e := os.ReadFile(filepath.Join(c.DataDir(), "gen-1", "wal"))
	if e != nil {
		t.Fatal(e)
	}
	replay, e := wal.Replay(bytes.NewReader(oldBytes), 0, 0)
	if e != nil || !reflect.DeepEqual(liveLogical(t, c, oldImage, replay.State), want) {
		t.Fatal("old generation changed", e)
	}
	for i := 0; i < 2; i++ {
		p, e := snapshot.OpenPersistence(c.DataDir(), c)
		if e != nil {
			t.Fatal(e)
		}
		d, e := p.Recover(deadline(t))
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(filepath.Join(c.DataDir(), d.Generation, "snapshot"))
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(want, liveLogical(t, c, raw, d.Log)) {
			t.Fatal("repeated recovery differs")
		}
		_ = p.Close()
	}
}
func TestLiveSwitchCancellationAndShutdownLeaveOldSelection(t *testing.T) {
	for _, mode := range []string{"cancel", "shutdown", "capture-error", "storage-error"} {
		t.Run(mode, func(t *testing.T) {
			c := liveConfig(t, t.TempDir())
			liveSeed(t, c)
			captured := make(chan struct{})
			injected := errors.New(mode)
			s, disk := liveService(t, c, func(ctx context.Context, stage string) error {
				if stage == "before-capture" && mode == "capture-error" {
					return injected
				}
				if stage == "capture.released" {
					close(captured)
					if mode == "storage-error" {
						return nil
					}
					<-ctx.Done()
					return ctx.Err()
				}
				if stage == "before-storage" && mode == "storage-error" {
					return injected
				}
				return nil
			})
			ctx, cancel := context.WithCancel(deadline(t))
			defer cancel()
			done := make(chan error, 1)
			go func() { _, e := s.SwitchGenerationForTesting(ctx); done <- e }()
			if mode == "cancel" || mode == "shutdown" {
				select {
				case <-captured:
				case <-deadline(t).Done():
					t.Fatal("capture deadline")
				}
				if mode == "cancel" {
					cancel()
				} else {
					if e := s.Shutdown(deadline(t)); e != nil {
						t.Fatal(e)
					}
				}
			}
			select {
			case e := <-done:
				if e == nil {
					t.Fatal("failure acknowledged")
				}
			case <-deadline(t).Done():
				t.Fatal("lifecycle deadlock")
			}
			_ = s.Shutdown(deadline(t))
			if disk.Status().Generation != "gen-1" {
				t.Fatal(disk.Status())
			}
		})
	}
}
func TestLiveSwitchPostPublicationFailuresRequireSelectedRecovery(t *testing.T) {
	for _, cut := range []string{"generation.published", "writer.active"} {
		t.Run(cut, func(t *testing.T) {
			c := liveConfig(t, t.TempDir())
			liveSeed(t, c)
			injected := errors.New(cut)
			s, disk := liveService(t, c, func(ctx context.Context, stage string) error {
				if stage == cut {
					return injected
				}
				return nil
			})
			if g, e := s.SwitchGenerationForTesting(deadline(t)); e == nil || g != "" {
				t.Fatal("uncertain switch acknowledged", g, e)
			}
			_ = s.Shutdown(deadline(t))
			_ = disk.Close()
			p, e := snapshot.OpenPersistence(c.DataDir(), c)
			if e != nil {
				t.Fatal(e)
			}
			defer p.Close()
			d, e := p.Recover(deadline(t))
			if e != nil || d.Generation != "gen-2" || d.Log.HardState.Term != 4 || d.Log.HardState.Vote != "n3" || d.Log.CommitIndex != 3 {
				t.Fatal(d, e)
			}
		})
	}
}
func TestLiveSwitchCrashChild(t *testing.T) {
	raw := os.Getenv("QUORUMKV_M13G_CHILD")
	if raw == "" {
		return
	}
	c, e := config.Parse([]byte(raw))
	if e != nil {
		t.Fatal(e)
	}
	cut := os.Getenv("QUORUMKV_M13G_CUT")
	s, _ := liveService(t, c, func(ctx context.Context, stage string) error {
		if stage == cut {
			os.Exit(77)
		}
		return nil
	})
	_, _ = s.SwitchGenerationForTesting(deadline(t))
	t.Fatal("child missed crash point")
}
func TestLiveSwitchProcessExitBeforeAfterPublicationAndWriter(t *testing.T) {
	for _, cut := range []string{"before-storage", "generation.published", "writer.active"} {
		t.Run(cut, func(t *testing.T) {
			c := liveConfig(t, t.TempDir())
			liveSeed(t, c)
			before, e := os.ReadFile(filepath.Join(c.DataDir(), "gen-1", "snapshot"))
			if e != nil {
				t.Fatal(e)
			}
			rawFixture, _ := os.ReadFile("../../docs/fixtures/configuration-v2-sessions.json")
			var fixture struct{ Configuration map[string]any }
			_ = json.Unmarshal(rawFixture, &fixture)
			fixture.Configuration["data_dir"] = c.DataDir()
			raw, _ := json.Marshal(fixture.Configuration)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLiveSwitchCrashChild$")
			cmd.Env = append(os.Environ(), "QUORUMKV_M13G_CHILD="+string(raw), "QUORUMKV_M13G_CUT="+cut, "GORACE=atexit_sleep_ms=0", "GOMAXPROCS=2")
			out, e := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(e, &exit) || exit.ExitCode() != 77 {
				t.Fatal(string(out), e)
			}
			oldWal, e := os.ReadFile(filepath.Join(c.DataDir(), "gen-1", "wal"))
			if e != nil {
				t.Fatal(e)
			}
			replay, e := wal.Replay(bytes.NewReader(oldWal), 0, 0)
			if e != nil {
				t.Fatal(e)
			}
			want := liveLogical(t, c, before, replay.State)
			p, e := snapshot.OpenPersistence(c.DataDir(), c)
			if e != nil {
				t.Fatal(e)
			}
			defer p.Close()
			d, e := p.Recover(deadline(t))
			if e != nil {
				t.Fatal(e)
			}
			gen := "gen-2"
			if cut == "before-storage" {
				gen = "gen-1"
			}
			if d.Generation != gen {
				t.Fatal(d.Generation)
			}
			image, e := os.ReadFile(filepath.Join(c.DataDir(), gen, "snapshot"))
			if e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(want, liveLogical(t, c, image, d.Log)) {
				t.Fatal("process crash lost session/KV state")
			}
		})
	}
}
func TestLiveSwitchGuardAndDefaultDisabled(t *testing.T) {
	if temporarySwitchRoot("/Users/fabio/Progetti/distributed_kv_db", "/Users/fabio/Progetti/distributed_kv_db", "/Users/fabio/Progetti/distributed_kv_db") {
		t.Fatal("real workspace accepted")
	}
	s, _, _, _ := runtimeInstallService(t)
	if _, e := s.SwitchGenerationForTesting(deadline(t)); !errors.Is(e, ErrLiveSwitch) {
		t.Fatal("F implicitly enabled G", e)
	}
}

func TestLiveSwitchPreservesNewElectionWhilePreparationRuns(t *testing.T) {
	c := liveConfig(t, t.TempDir())
	liveSeed(t, c)
	captured, release := make(chan struct{}), make(chan struct{})
	sender := senderFunc(func(ctx context.Context, req peerprotocol.Message) (peerprotocol.Message, error) {
		if req.Kind() == peerprotocol.Vote {
			return answer(t, c, req, req.Envelope().Term, map[string]any{"vote_granted": true}), nil
		}
		var body struct {
			Prev    string            `json:"prev_log_index"`
			Entries []json.RawMessage `json:"entries"`
		}
		_ = json.Unmarshal(req.Bytes(), &body)
		var index uint64
		_, _ = fmt.Sscan(body.Prev, &index)
		return answer(t, c, req, req.Envelope().Term, map[string]any{"success": true, "match_index": fmt.Sprint(index + uint64(len(body.Entries)))}), nil
	})
	s, disk := liveService(t, c, func(ctx context.Context, stage string) error {
		if stage == "capture.released" {
			close(captured)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}, sender)
	done := make(chan error, 1)
	go func() { _, e := s.SwitchGenerationForTesting(deadline(t)); done <- e }()
	select {
	case <-captured:
	case <-deadline(t).Done():
		t.Fatal("capture missing")
	}
	clock := s.clock.(*manualClock)
	clock.tick(1000)
	wait := deadline(t)
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for s.Status().Role != Leader {
		select {
		case <-tick.C:
		case <-wait.Done():
			t.Fatal("no real-core election", s.Status())
		}
	}
	clock.tick(1100)
	for s.Status().LastApplied < 4 {
		select {
		case <-tick.C:
		case <-wait.Done():
			t.Fatal("new noop not committed/applied", s.Status())
		}
	}
	close(release)
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-wait.Done():
		t.Fatal("switch not finished")
	}
	st := s.Status()
	if st.Role != Leader || st.Term != 5 || st.Vote != "n1" || st.CommitIndex != 4 || st.LastApplied != 4 || disk.State().BaseIndex != 3 || disk.State().HardState.Vote != "n1" {
		t.Fatal(st, disk.State())
	}
}
