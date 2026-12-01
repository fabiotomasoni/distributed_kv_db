package raft

import (
	"errors"
	"math"
)

// L.2 state is volatile and owned by the service event loop. This machine does
// no I/O, scheduling, consensus or application. Admission is only a request to
// the existing G path; successful publication is reported separately.
const triggerWALBytes int64 = 6291456
const triggerAppliedEntries uint64 = 2000
const triggerCooldownMS uint64 = 30000

var ErrCompactionTrigger = errors.New("raft: controlled compaction trigger unavailable or invalid")

type triggerBasis struct {
	Generation  string
	Epoch, Base uint64
}
type triggerSample struct {
	Basis                               triggerBasis
	Applied, Scheduled, Committed, Last uint64
	Bytes                               int64
	Role                                Role
	Busy, QuotaBlocked, Invalid, Fatal  bool
}
type triggerWake struct {
	Incarnation      string
	Serial, Deadline uint64
	Basis            triggerBasis
}

// CompactionTriggerViewForTesting contains bounded detached metadata only.
// A-H are harness reasons, never new HTTP outcomes or Raft commit evidence.
type CompactionTriggerViewForTesting struct {
	Incarnation                                                      string
	State, Reason                                                    string
	Pending                                                          bool
	NotBefore, Attempt, Completed, Failed, DisarmVersion, WakeSerial uint64
	TimerArmed                                                       bool
	Generation                                                       string
	Base, Applied                                                    uint64
	LastGeneration                                                   string
	FirstError                                                       string
}
type triggerMachine struct {
	view                       CompactionTriggerViewForTesting
	basis                      triggerBasis
	wake                       triggerWake
	bytes                      int64
	entries, cooldown, lastNow uint64
	watermarks                 [8]uint64
}

func newTriggerMachine(inc string, now uint64, bytes int64, entries, cooldown uint64) (*triggerMachine, error) {
	if inc == "" || bytes <= 0 || bytes > triggerWALBytes || entries == 0 || entries > triggerAppliedEntries || cooldown == 0 || cooldown > triggerCooldownMS || now > math.MaxUint64-cooldown {
		return nil, ErrCompactionTrigger
	}
	return &triggerMachine{view: CompactionTriggerViewForTesting{Incarnation: inc, State: "N", NotBefore: now + cooldown}, bytes: bytes, entries: entries, cooldown: cooldown, lastNow: now}, nil
}
func (m *triggerMachine) stop(reason string) {
	m.view.State = "X"
	m.view.Pending = false
	m.view.Reason = reason
	m.cancelTimer()
}
func (m *triggerMachine) cancelTimer() {
	if m.view.TimerArmed {
		m.view.TimerArmed = false
		if m.view.WakeSerial == math.MaxUint64 {
			m.view.State = "X"
			m.view.Pending = false
			m.view.Reason = "CounterExhausted"
		} else {
			m.view.WakeSerial++
		}
	}
}
func (m *triggerMachine) clock(now uint64) bool {
	if now < m.lastNow {
		m.stop("ClockRegression")
		return false
	}
	m.lastNow = now
	return true
}
func (m *triggerMachine) disarm(reason string) {
	m.cancelTimer()
	m.view.Pending = false
	if m.view.State == "X" {
		return
	}
	if m.view.DisarmVersion == math.MaxUint64 {
		m.stop("CounterExhausted")
		return
	}
	m.view.DisarmVersion++
	m.view.State = "D"
	m.view.Reason = reason
}
func (m *triggerMachine) evaluate(now uint64, s triggerSample) bool {
	if !m.clock(now) || m.view.State == "X" {
		return false
	}
	if s.Fatal {
		m.stop("RecoveryRequired")
		return false
	}
	if m.view.State == "D" {
		return false
	}
	if s.Invalid || s.Basis.Generation == "" || s.Bytes < 0 || s.Basis.Base > s.Applied || s.Applied > s.Scheduled || s.Scheduled > s.Committed || s.Committed > s.Last || s.Role != Leader && s.Role != Follower && s.Role != Candidate {
		// An active attempt keeps its slot until a real terminal event even when a
		// new observation is invalid. No scheduler error can release G ownership.
		if m.view.State == "R" {
			m.stop("InvalidActiveView")
		} else {
			m.disarm("RefusedValidation")
		}
		return false
	}
	if m.basis != s.Basis {
		m.cancelTimer()
		m.view.Pending = false
		m.basis = s.Basis
	}
	m.view.Generation = s.Basis.Generation
	m.view.Base = s.Basis.Base
	m.view.Applied = s.Applied
	reached := s.Applied > s.Basis.Base && (s.Bytes >= m.bytes || s.Applied-s.Basis.Base >= m.entries)
	if !reached {
		m.view.Pending = false
		m.cancelTimer()
		if m.view.State != "R" && m.view.State != "X" {
			m.view.State = "N"
			m.view.Reason = "BelowThreshold"
		}
		return false
	}
	m.view.Pending = true
	if m.view.State == "R" {
		m.view.Reason = "DeferredBusy"
		return false
	}
	if s.Role == Candidate || s.Busy {
		m.cancelTimer()
		if m.view.State != "X" {
			m.view.State = "P"
			m.view.Reason = "DeferredIneligible"
		}
		return false
	}
	if s.QuotaBlocked {
		m.cancelTimer()
		if m.view.State != "X" {
			m.view.State = "P"
			m.view.Reason = "RefusedQuota"
		}
		return false
	}
	if now < m.view.NotBefore {
		if !m.view.TimerArmed {
			if m.view.WakeSerial == math.MaxUint64 {
				m.stop("CounterExhausted")
				return false
			}
			m.view.WakeSerial++
			m.wake = triggerWake{m.view.Incarnation, m.view.WakeSerial, m.view.NotBefore, s.Basis}
			m.view.TimerArmed = true
		}
		m.view.State = "W"
		m.view.Reason = "DeferredCooldown"
		return false
	}
	m.cancelTimer()
	if m.view.State == "X" {
		return false
	}
	if m.view.Attempt == math.MaxUint64 {
		m.stop("CounterExhausted")
		return false
	}
	m.view.Attempt++
	m.view.State = "R"
	m.view.Pending = false
	m.view.Reason = "AttemptAdmitted"
	return true
}
func (m *triggerMachine) event(inc string, kind int, serial, now uint64, s triggerSample) bool {
	if inc != m.view.Incarnation || kind < 0 || kind >= len(m.watermarks) || serial <= m.watermarks[kind] {
		return false
	}
	m.watermarks[kind] = serial
	return m.evaluate(now, s)
}
func (m *triggerMachine) wakeup(w triggerWake, now uint64, s triggerSample) bool {
	if !m.view.TimerArmed || m.view.State != "W" || w != m.wake || w.Incarnation != m.view.Incarnation || w.Basis != m.basis {
		return false
	}
	if !m.clock(now) || now < w.Deadline {
		return false
	}
	m.cancelTimer()
	return m.evaluate(now, s)
}
func (m *triggerMachine) terminal(inc string, id, now uint64, generation string, err error, fatal bool) bool {
	if inc != m.view.Incarnation || id == 0 || id != m.view.Attempt || (m.view.State != "R" && m.view.State != "X") {
		return false
	}
	// Attempts have one terminal; X may retain an active G attempt after stop.
	if id == m.view.Completed+m.view.Failed {
		return false
	}
	wasStopped := m.view.State == "X"
	if !m.clock(now) || now > math.MaxUint64-m.cooldown {
		m.stop("ClockExhausted")
		return false
	}
	m.view.NotBefore = now + m.cooldown
	m.cancelTimer()
	if err != nil {
		m.view.Failed++
		if m.view.FirstError == "" {
			m.view.FirstError = err.Error()
		}
		if fatal || wasStopped {
			m.stop("RecoveryRequired")
		} else {
			m.view.State = "N"
			m.disarm("AttemptFailed")
		}
	} else {
		m.view.Completed++
		m.view.LastGeneration = generation
		if wasStopped {
			m.stop("Stopped")
		} else {
			m.view.State = "N"
			m.view.Reason = "AttemptCompleted"
		}
	}
	return true
}
func (m *triggerMachine) rearm(inc string, version, now uint64, s triggerSample, healthy bool) bool {
	if inc != m.view.Incarnation || m.view.State != "D" || version != m.view.DisarmVersion || !healthy {
		return false
	}
	m.view.State = "N"
	m.view.Pending = false
	return m.evaluate(now, s)
}
