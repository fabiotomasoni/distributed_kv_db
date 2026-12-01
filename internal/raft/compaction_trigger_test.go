package raft

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func triggerFixture(t *testing.T) (*triggerMachine, triggerSample) {
	t.Helper()
	m, e := newTriggerMachine("owned-i", 0, triggerWALBytes, 2000, 30000)
	if e != nil {
		t.Fatal(e)
	}
	return m, triggerSample{Basis: triggerBasis{"gen-1", 1, 0}, Applied: 2000, Scheduled: 2000, Committed: 2000, Last: 2001, Bytes: 100, Role: Follower}
}
func triggerRunning(t *testing.T) (*triggerMachine, triggerSample) {
	t.Helper()
	m, s := triggerFixture(t)
	if !m.evaluate(30000, s) {
		t.Fatal(m.view)
	}
	return m, s
}
func TestCompactionTriggerV01ToV24(t *testing.T) {
	cases := []struct {
		name string
		run  func(*testing.T)
	}{
		{"V01_BootReady", func(t *testing.T) {
			m, s := triggerFixture(t)
			if m.evaluate(0, s) || m.view.State != "W" || m.wake.Deadline != 30000 {
				t.Fatal(m.view)
			}
		}},
		{"V02_false_and_threshold_boundaries", func(t *testing.T) {
			for _, n := range []int64{triggerWALBytes - 1, triggerWALBytes, triggerWALBytes + 1} {
				m, s := triggerFixture(t)
				s.Applied = 1
				s.Bytes = n
				m.evaluate(0, s)
				if (m.view.State == "W") != (n >= triggerWALBytes) {
					t.Fatal(n, m.view)
				}
			}
			for _, n := range []uint64{1999, 2000, 2001} {
				m, s := triggerFixture(t)
				s.Applied = n
				s.Scheduled = n
				s.Committed = n
				s.Last = n + 9
				m.evaluate(0, s)
				if (m.view.State == "W") != (n >= 2000) {
					t.Fatal(n, m.view)
				}
			}
			m, s := triggerFixture(t)
			s.Applied = 1
			s.Scheduled = 2000
			s.Committed = 2000
			s.Last = 5000
			m.evaluate(30000, s)
			if m.view.State != "N" {
				t.Fatal("scheduled/committed substituted for applied")
			}
		}},
		{"V03_atomic_admission", func(t *testing.T) {
			m, s := triggerFixture(t)
			if !m.evaluate(30000, s) || m.view.State != "R" || m.view.Attempt != 1 || m.view.Pending || m.view.TimerArmed {
				t.Fatal(m.view)
			}
			if m.evaluate(30000, s) {
				t.Fatal("duplicate admission")
			}
		}},
		{"V04_29999_and_stable_deadline", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.evaluate(0, s)
			w := m.wake
			if m.evaluate(29999, s) || m.wake != w {
				t.Fatal(m.view)
			}
			if m.wakeup(w, 29999, s) || !m.view.TimerArmed {
				t.Fatal("early wake consumed wait")
			}
			if !m.evaluate(30000, s) {
				t.Fatal(m.view)
			}
		}},
		{"V05_exact_wakeup_once", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.evaluate(0, s)
			w := m.wake
			if !m.wakeup(w, 30000, s) {
				t.Fatal(m.view)
			}
			if m.wakeup(w, 30000, s) {
				t.Fatal("double wake")
			}
		}},
		{"V06_ineligible_or_false_at_expiry", func(t *testing.T) {
			for _, kind := range []string{"candidate", "quota", "false"} {
				m, s := triggerFixture(t)
				m.evaluate(0, s)
				w := m.wake
				if kind == "candidate" {
					s.Role = Candidate
				}
				if kind == "quota" {
					s.QuotaBlocked = true
				}
				if kind == "false" {
					s.Applied = 0
				}
				if m.wakeup(w, 30000, s) || m.view.TimerArmed {
					t.Fatal(m.view)
				}
				want := "P"
				if kind == "false" {
					want = "N"
				}
				if m.view.State != want {
					t.Fatal(m.view)
				}
				for i := 0; i < 100; i++ {
					if m.wakeup(w, 40000+uint64(i), s) {
						t.Fatal("periodic wake")
					}
				}
			}
		}},
		{"V07_duplicate_bounded", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.event("owned-i", 0, 1, 0, s)
			want := m.view
			alloc := testing.AllocsPerRun(100, func() { m.event("owned-i", 0, 1, 30000, s) })
			if alloc != 0 || m.view != want {
				t.Fatal("duplicate allocated/changed", alloc, m.view)
			}
			if !m.event("owned-i", 0, 2, 30000, s) {
				t.Fatal("fresh evaluation lost")
			}
		}},
		{"V08_active_pending", func(t *testing.T) {
			m, s := triggerRunning(t)
			for i := 0; i < 1000; i++ {
				if m.evaluate(30000, s) {
					t.Fatal("second worker")
				}
			}
			if !m.view.Pending || m.view.TimerArmed || m.view.Attempt != 1 {
				t.Fatal(m.view)
			}
		}},
		{"V09_success_terminal_then_new_basis", func(t *testing.T) {
			m, s := triggerRunning(t)
			if !m.terminal("owned-i", 1, 31000, "gen-2", nil, false) {
				t.Fatal(m.view)
			}
			s.Basis = triggerBasis{"gen-2", 1, 2000}
			m.evaluate(31000, s)
			if m.view.State != "N" || m.view.NotBefore != 61000 || m.view.Completed != 1 {
				t.Fatal(m.view)
			}
			s.Applied = 4000
			s.Scheduled = 4000
			s.Committed = 4000
			s.Last = 4001
			m.evaluate(31001, s)
			if m.view.State != "W" {
				t.Fatal(m.view)
			}
		}},
		{"V10_install_basis_epoch", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.evaluate(0, s)
			w := m.wake
			s.Basis = triggerBasis{"gen-2", 2, 2000}
			m.evaluate(1, s)
			if m.view.State != "N" || m.view.Pending || m.wakeup(w, 30000, s) {
				t.Fatal(m.view)
			}
		}},
		{"V11_role_change", func(t *testing.T) {
			m, s := triggerFixture(t)
			s.Role = Candidate
			m.evaluate(30000, s)
			if m.view.State != "P" {
				t.Fatal(m.view)
			}
			s.Role = Follower
			if !m.evaluate(30001, s) {
				t.Fatal(m.view)
			}
			s.Role = Candidate
			m.evaluate(30002, s)
			if m.view.State != "R" {
				t.Fatal("role revoked accepted work")
			}
		}},
		{"V12_quota_no_effect", func(t *testing.T) {
			m, s := triggerFixture(t)
			s.QuotaBlocked = true
			m.evaluate(0, s)
			if m.view.State != "P" || m.view.TimerArmed || m.view.Attempt != 0 || m.view.NotBefore != 30000 {
				t.Fatal(m.view)
			}
		}},
		{"V13_quota_fresh_evaluate_not_rearm", func(t *testing.T) {
			m, s := triggerFixture(t)
			s.QuotaBlocked = true
			m.evaluate(0, s)
			if m.rearm("owned-i", 0, 30000, s, true) {
				t.Fatal("quota rearm")
			}
			s.QuotaBlocked = false
			if !m.evaluate(30000, s) {
				t.Fatal(m.view)
			}
		}},
		{"V14_invalid_measurement", func(t *testing.T) {
			for _, kind := range []string{"negative", "underflow", "scheduled", "unknown"} {
				m, s := triggerFixture(t)
				switch kind {
				case "negative":
					s.Bytes = -1
				case "underflow":
					s.Basis.Base = 2001
				case "scheduled":
					s.Applied = s.Scheduled + 1
				case "unknown":
					s.Invalid = true
				}
				if m.evaluate(30000, s) || m.view.State != "D" || m.view.Attempt != 0 || m.view.TimerArmed {
					t.Fatal(kind, m.view)
				}
			}
		}},
		{"V15_admitted_failure", func(t *testing.T) {
			m, s := triggerRunning(t)
			e := errors.New("capture failed")
			m.terminal("owned-i", 1, 31000, "", e, false)
			v := m.view
			if m.view.State != "D" || m.view.NotBefore != 61000 || m.view.FirstError != e.Error() || m.evaluate(99999, s) {
				t.Fatal(m.view)
			}
			if m.terminal("owned-i", 1, 40000, "", e, false) || m.view != v {
				t.Fatal("duplicate terminal")
			}
		}},
		{"V16_uncertain_writer", func(t *testing.T) {
			m, s := triggerRunning(t)
			s.Fatal = true
			m.evaluate(30001, s)
			if m.view.State != "X" || m.rearm("owned-i", 0, 99999, s, true) {
				t.Fatal(m.view)
			}
			m.terminal("owned-i", 1, 31000, "", errors.New("uncertain"), true)
			if m.view.State != "X" {
				t.Fatal(m.view)
			}
		}},
		{"V17_rearm_tokens_and_cooldown", func(t *testing.T) {
			m, s := triggerRunning(t)
			m.terminal("owned-i", 1, 31000, "", errors.New("failed"), false)
			v := m.view.DisarmVersion
			if m.rearm("old", v, 40000, s, true) || m.rearm("owned-i", v+1, 40000, s, true) {
				t.Fatal("stale rearm")
			}
			m.rearm("owned-i", v, 40000, s, true)
			if m.view.State != "W" || m.view.NotBefore != 61000 {
				t.Fatal(m.view)
			}
			if m.rearm("owned-i", v, 61000, s, true) {
				t.Fatal("duplicate rearm")
			}
			if !m.evaluate(61000, s) {
				t.Fatal(m.view)
			}
			m.terminal("owned-i", 2, 62000, "", errors.New("second"), false)
			if m.rearm("owned-i", v, 100000, s, true) || m.view.State != "D" {
				t.Fatal("old version cleared new failure")
			}
		}},
		{"V18_waiter_is_not_terminal", func(t *testing.T) {
			m, s := triggerRunning(t)
			before := m.view // Waiter cancellation deliberately has no state-machine event.
			if m.event("old", 7, 1, 30000, s) || m.view != before {
				t.Fatal("observer changed owner")
			}
			if m.view.Completed+m.view.Failed != 0 {
				t.Fatal("false terminal")
			}
		}},
		{"V19_shutdown_retains_attempt", func(t *testing.T) {
			m, s := triggerRunning(t)
			m.stop("Stopping")
			if m.view.State != "X" || m.view.Attempt != 1 || m.view.Completed != 0 || m.evaluate(60000, s) {
				t.Fatal(m.view)
			}
			m.terminal("owned-i", 1, 61000, "gen-2", nil, false)
			if m.view.State != "X" || m.view.Completed != 1 {
				t.Fatal(m.view)
			}
		}},
		{"V20_restart_new_incarnation", func(t *testing.T) {
			old, s := triggerRunning(t)
			old.stop("Stopped")
			fresh, e := newTriggerMachine("new-i", 50000, triggerWALBytes, 2000, 30000)
			if e != nil {
				t.Fatal(e)
			}
			s.Basis = triggerBasis{"gen-2", 1, 2000}
			fresh.evaluate(50000, s)
			if fresh.view.State != "N" || fresh.view.Attempt != 0 || fresh.view.NotBefore != 80000 {
				t.Fatal(fresh.view)
			}
			if fresh.terminal("owned-i", 1, 80000, "gen-2", nil, false) {
				t.Fatal("old result reused")
			}
		}},
		{"V21_old_wakeup", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.evaluate(0, s)
			w := m.wake
			old := w
			old.Incarnation = "old"
			if m.wakeup(old, 30000, s) {
				t.Fatal("old incarnation")
			}
			m.cancelTimer()
			m.evaluate(1, s)
			if m.wakeup(w, 30000, s) {
				t.Fatal("old same-incarnation token")
			}
		}},
		{"V22_completion_event_orders", func(t *testing.T) {
			var views []CompactionTriggerViewForTesting
			for _, first := range []bool{false, true} {
				m, s := triggerRunning(t)
				s.Applied = 4000
				s.Scheduled = 4000
				s.Committed = 4000
				s.Last = 4001
				if first {
					m.evaluate(30001, s)
				}
				m.terminal("owned-i", 1, 31000, "gen-2", nil, false)
				s.Basis = triggerBasis{"gen-2", 1, 2000}
				m.evaluate(31001, s)
				if !first {
					m.evaluate(31002, s)
				}
				views = append(views, m.view)
			}
			if !reflect.DeepEqual(views[0], views[1]) {
				t.Fatal(views)
			}
		}},
		{"V23_initial_expiry_without_events", func(t *testing.T) {
			m, s := triggerFixture(t)
			m.evaluate(0, s)
			if !m.wakeup(m.wake, 30000, s) || m.view.Attempt != 1 {
				t.Fatal(m.view)
			}
		}},
		{"V24_no_progress_archived_or_speculative", func(t *testing.T) {
			m, s := triggerFixture(t)
			s.Basis.Base = 2000
			s.Applied = 2000
			s.Scheduled = 2000
			s.Committed = 2000
			s.Last = 9000
			s.Bytes = triggerWALBytes + 100
			m.evaluate(30000, s)
			if m.view.State != "N" || m.view.TimerArmed || m.view.Attempt != 0 {
				t.Fatal("speculation/old history triggered", m.view)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
func TestCompactionTriggerClockCounterAndDefaults(t *testing.T) {
	m, s := triggerFixture(t)
	m.evaluate(10, s)
	m.evaluate(9, s)
	if m.view.State != "X" {
		t.Fatal("clock regressed")
	}
	m, s = triggerFixture(t)
	m.view.Attempt = math.MaxUint64
	if m.evaluate(30000, s) || m.view.State != "X" {
		t.Fatal("attempt wrapped")
	}
	if _, e := newTriggerMachine("i", math.MaxUint64, 1, 1, 30000); e == nil {
		t.Fatal("deadline overflow")
	}
	o, e := triggerSettings(CompactionTriggerTesting{})
	if e != nil || o.WALBytes != 6291456 || o.AppliedEntries != 2000 || o.CooldownMS != 30000 {
		t.Fatal(o, e)
	}
	for _, o := range []CompactionTriggerTesting{{WALBytes: -1}, {AppliedEntries: 2001}, {CooldownMS: 30001}} {
		if _, e := triggerSettings(o); e == nil {
			t.Fatal("invalid test override")
		}
	}
}
