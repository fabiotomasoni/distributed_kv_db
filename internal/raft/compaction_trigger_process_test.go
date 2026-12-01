package raft

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

func TestCompactionTriggerOwnedCrashChild(t *testing.T) {
	root := os.Getenv("QUORUMKV_L3_CHILD_ROOT")
	if root == "" {
		t.Skip("owned child only")
	}
	c := liveConfig(t, root)
	disk, e := wal.OpenSnapshotSessions(root, wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
	if e != nil {
		t.Fatal(e)
	}
	clock := &manualCompactionClock{}
	opt := CompactionTriggerTesting{AppliedEntries: 1, Clock: clock}
	hook := func(_ context.Context, stage string) error {
		if stage == os.Getenv("QUORUMKV_L3_CHILD_CUT") {
			os.Exit(73)
		}
		return nil
	}
	s, e := NewService(c, disk, Options{Sessions: true, Reads: true, Commit: true, SnapshotRecovery: true, InstallSnapshot: func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
		return nil, ErrUnsupported
	}, LiveSwitchTestRoot: root, LiveSwitchTestHook: hook, Clock: newClock(), Draw: minimum, CompactionTriggerForTesting: &opt})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Start(senderFunc(func(context.Context, peerprotocol.Message) (peerprotocol.Message, error) {
		return peerprotocol.Message{}, ErrClosed
	})); e != nil {
		t.Fatal(e)
	}
	v := triggerWait(t, s, func(v CompactionTriggerViewForTesting) bool { return v.State == "W" })
	fmt.Printf("OWNED_TRIGGER_INC=%s\n", v.Incarnation)
	clock.advance(30000)
	<-s.Done()
	t.Fatal("owned process cut not reached")
}
func TestCompactionTriggerOwnedProcessCrashBeforeAfterPublication(t *testing.T) {
	for _, stage := range []string{"publish.current.before-rename", "publish.current.directory-synced"} {
		t.Run(stage, func(t *testing.T) {
			c := liveConfig(t, t.TempDir())
			liveSeed(t, c)
			owned, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				t.Fatal(e)
			}
			raw := []byte(`{"replace_suffix":{"entries":[{"command":{"client_id":"cccccccccccccccccccccccccccccccc","key":"speculative","sequence":1,"value_b64":"WA=="},"index":"4","kind":"put","term":"4"}],"from_index":"4"}}`)
			if _, e = owned.Append(raw); e != nil {
				t.Fatal(e)
			}
			before := owned.State()
			if e = owned.Close(); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCompactionTriggerOwnedCrashChild$", "-test.timeout=8s")
			cmd.Env = append(os.Environ(), "QUORUMKV_L3_CHILD_ROOT="+c.DataDir(), "QUORUMKV_L3_CHILD_CUT="+stage)
			out, e := cmd.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(e, &exit) || exit.ExitCode() != 73 {
				t.Fatalf("owned child: %v %s", e, out)
			}
			var oldInc string
			for _, line := range strings.Split(string(out), "\n") {
				if strings.HasPrefix(line, "OWNED_TRIGGER_INC=") {
					oldInc = strings.TrimPrefix(line, "OWNED_TRIGGER_INC=")
				}
			}
			if oldInc == "" {
				t.Fatal("missing owned child identity")
			}
			recovered, e := wal.OpenSnapshotSessions(c.DataDir(), wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()})
			if e != nil {
				t.Fatal(e)
			}
			defer recovered.Close()
			state := recovered.State()
			if state.CommitIndex != 3 || state.LastIndex() != 4 || state.HardState != before.HardState || !reflect.DeepEqual(state.Entries, before.Entries[state.BaseIndex:]) {
				t.Fatal("crash metadata/suffix diverged", state, before)
			}
			wantBase := uint64(0)
			if stage == "publish.current.directory-synced" {
				wantBase = 3
			}
			if state.BaseIndex != wantBase {
				t.Fatal("wrong CURRENT authority", state.BaseIndex)
			}
			logical := liveLogical(t, c, recovered.SnapshotImage(), state)
			if logical.Index != 3 || len(logical.Sessions) != 2 || len(logical.KV) != 1 || logical.KV[0].Key == "speculative" {
				t.Fatal("crash recovery speculative/dedup", logical)
			}
			for _, name := range []string{"wal", "snapshot"} {
				if _, e = os.Stat(filepath.Join(c.DataDir(), "gen-1", name)); e != nil {
					t.Fatal("old files deleted", e)
				}
			}
			opts := CompactionTriggerTesting{AppliedEntries: 1, Clock: &manualCompactionClock{}}
			service, e := NewService(c, recovered, Options{Sessions: true, Reads: true, Commit: true, SnapshotRecovery: true, InstallSnapshot: func(config.Config, string, string, []byte, wal.State, uint64, uint64, int) (SnapshotTransfer, error) {
				return nil, ErrUnsupported
			}, LiveSwitchTestRoot: c.DataDir(), Clock: newClock(), Draw: minimum, CompactionTriggerForTesting: &opts})
			if e != nil {
				t.Fatal(e)
			}
			if e = service.Start(senderFunc(func(context.Context, peerprotocol.Message) (peerprotocol.Message, error) {
				return peerprotocol.Message{}, ErrClosed
			})); e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = service.Shutdown(deadline(t)) })
			fresh := triggerWait(t, service, func(v CompactionTriggerViewForTesting) bool { return v.Incarnation != "" })
			if fresh.Incarnation == oldInc || fresh.Attempt != 0 || fresh.Completed != 0 {
				t.Fatal("old job recreated", fresh)
			}
			if _, e = service.RearmCompactionTriggerForTesting(deadline(t), oldInc, 1); e == nil {
				t.Fatal("old rearm accepted")
			}
			if wantBase == 3 && fresh.State != "N" {
				t.Fatal("same history after successful publication", fresh)
			}
			if wantBase == 0 && fresh.State != "D" {
				t.Fatal("publication residue not preserved/refused", fresh)
			}
			if e = service.Shutdown(deadline(t)); e != nil {
				t.Fatal(e)
			}
			t.Logf("cut=%s CURRENT=%s base=%d C=%d N=%d restart=%s", stage, recovered.Status().Generation, state.BaseIndex, state.CommitIndex, state.LastIndex(), fresh.State)
		})
	}
}
