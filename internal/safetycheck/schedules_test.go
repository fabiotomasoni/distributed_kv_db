package safetycheck

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"os"
	"testing"
	"time"
)

func TestT021BoundedThreeProposalSchedules(t *testing.T) {
	raw, err := os.ReadFile("../../examples/m12/session-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	base, err := faultsim.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	count := 0
	for _, seed := range []uint64{7, 42, 117} {
		for _, at := range []uint64{1150, 1250} {
			for faults := 0; faults <= 2; faults++ {
				if faults == 0 && at == 1250 {
					continue
				}
				s := base
				s.Seed = seed
				s.ID = fmt.Sprintf("m14-safety-%d-%d-%d", seed, at, faults)
				s.Events = append([]faultsim.Action(nil), base.Events...)
				s.Events[0].Delay = 0
				s.Events[0].DuplicateEvery = 0
				s.Events[1].LoseResponse = faults == 2
				prefix := s
				prefix.Deadline = 1100
				prefix.Events = prefix.Events[:2]
				before, err := faultsim.Run(ctx, prefix)
				if err != nil || len(before.History) != 1 || before.History[0].Node == "" {
					t.Fatal("leader precondition", seed, err)
				}
				old := before.History[0].Node
				s.Events[2].Node = old
				s.Events[2].At = at
				s.Events[4].Node = old
				if faults == 0 {
					s.Events = []faultsim.Action{s.Events[0], s.Events[1], s.Events[3], s.Events[5]}
				}
				evidence := Evidence{ReplayID: s.ID, Complete: true}
				used := 0
				m, trace, err := faultsim.Execution(ctx, s, nil, func(o faultsim.Observation) error {
					b, _ := json.Marshal(o)
					used += len(b)
					if used > faultsim.MaxEvidence {
						return faultsim.ErrLimit
					}
					evidence.Frames = append(evidence.Frames, o)
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				core := Check(ctx, evidence)
				events := CheckExecution(ctx, trace)
				if core.Status == Fail || events.Status == Fail {
					t.Fatal(s.ID, core, events)
				}
				for _, p := range []string{"INV-01", "INV-02", "INV-04/prefix", "INV-04/cursors", "INV-05"} {
					if finding(t, core, p).Status != Pass {
						t.Fatal(s.ID, p, core)
					}
				}
				if faults > 0 && finding(t, core, "INV-03").Status != Pass {
					t.Fatal("future leader not checked", s.ID, core)
				}
				for _, p := range []string{"APPLY", "KV/dedup", "INV-06", "COMMIT"} {
					if finding(t, events, p).Status != Pass {
						t.Fatal(s.ID, p, events)
					}
				}
				count++
				t.Logf("T021_SCHEDULE nodes=3 proposals=3 faults=%d seed=%d crash_ms=%d boundaries=%d events=%d replay=%s", faults, seed, at, len(evidence.Frames), len(trace.Events), m.SHA)
			}
		}
	}
	if count != 15 {
		t.Fatal(count)
	}
}
