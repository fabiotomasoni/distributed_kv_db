# M13 Phase L.3 — Controlled compaction trigger

[Index](README.md) · [Italiano](../it/milestone-m13-compaction-trigger-implementation.md) · [Ratified L/L.2 contract](milestone-m13-compaction-trigger.md) · [Historical L gap matrix](milestone-m13-completion-gap-matrix.md)

1 December 2026. **CONTROLLED COMPACTION TRIGGER PHASE COMPLETED. M13 PARTIALLY COMPLETED.** This outcome covers only the explicit v2 harness on private temporary roots. It does not authorize operational startup, runtime GC, WAL deletion or M14. L/L.2 sections marked PROPOSED/NOT RUN are historical records; this report records subsequent approval and L.3 evidence.

## Baseline and ratification

The working tree was initially clean, HEAD `f6e2b05` (`docs(snapshot): finalize proposed compaction trigger semantics`), preceded by `abd3dcf`, `7f1a1d6`, `4dd9d9b`, `d826386`. The manually recorded L.2 baseline already exists: no baseline was recreated and the agent made no commit. The IT/EN documents were compared with the assignment: no material divergence in the eight decisions, states, transitions, categories or matrix.

The owner's assignment individually ratifies the following register, now **ACCEPTED**, together with all 24 L.2 transitions. Approval precedes and remains distinct from implementation evidence. H.1 policy and J appendices ACCEPTED, I PROPOSED and ADR texts remain unchanged.

| Local L.2 decision | Status and implemented rule |
|---|---|
| 1 Measurement and comparison | ACCEPTED: only selected/owned WAL and LastApplied progress relative to CURRENT |
| 2 Evaluation and request | ACCEPTED: relevant events, serial owner, one coalesced pending intent and one-shot timer |
| 3 Role and safety | ACCEPTED: healthy leader/follower; G fences during role/term changes |
| 4 Interval | ACCEPTED: 30,000 monotonic ms from BootReady and every actual admitted terminal |
| 5 Errors and retry | ACCEPTED: refusal, admitted failure, uncertainty and waiter distinguished; Evaluate differs from Rearm |
| 6 Restart and identity | ACCEPTED: new incarnation, CURRENT base, no resumption of old jobs |
| 7 Serialization and success | ACCEPTED: atomic slot/reservation/ID; success only after durable publication, active writer and coherent core |
| 8 Activation, quotas and test values | ACCEPTED: temporary v2 harness only; reservations before effects; ordinary startup unchanged |

## Implemented contract

The complete contract, including all partitions of the 24 transitions and categories A–H, is the [ratified L.2 revision](milestone-m13-compaction-trigger.md). No new threshold, substantive state, retention rule or persistent format replaces it.

Condition: **`(B >= 6291456 OR A-b >= 2000) AND A>b`**, with `b<=A<=L<=C<=N`: A LastApplied, L ScheduledApplyIndex, C CommitIndex, N last index, b authoritative boundary. B includes the header and every frame of the current WAL, including hard state, commit and speculative suffix: not previous generations or staging. The open handle must match the named file, with physical size equal to the owned count. CURRENT, identity, image/digest and generation are reread and checked. Unknown measurements are not replaced with zero; underflow, overflow and clock regression are checked. Speculative suffixes are not applied to manufacture progress. Following success the new base is resampled; A=b does not start another attempt.

| State | Operational rule |
|---|---|
| N | No intent/timer; a false threshold invalidates pending |
| P | One intent, obstacle other than cooldown alone; no timer |
| W | Cooldown is the only obstacle; one pending intent and one timer at the exact future deadline |
| R | One G attempt; at most one pending intent for later reevaluation; no timer |
| D | Versioned latch after validation/failure; no admission without valid Rearm |
| X | Stop/fatality/uncertainty; no pending/timer/retry, existing work remains owned until joined |

Evaluation order: identity/health/coherence; threshold; R coalescing; non-temporal guards; cooldown; atomic accounting reservation and G slot acquisition with unique ID. A guard changing at acquisition causes only a pre-admission refusal. No capture or persistent construction precedes admission.

Allowed events: BootReady/recovery; actual durable WAL/hard state/commit change; apply completion including read/noop; role/eligibility and receiving/busy changes; completed install/switch; actual terminal; valid wake; explicit Evaluate; valid Rearm. A scalar signature of owned state avoids reevaluation on unchanged ticks, heartbeats or metrics. There is no compaction ticker or presumed external-space notification. Notifications do not apply old samples: they reread the owner's current state. Watermarks and pending have fixed size.

`notBefore=BootReady+30000`; subsequently `actualTerminal+30000`, including admitted failures. Evaluate, Rearm, duplicates and waiter cancellation do not move the deadline. The wake token is `(incarnation, serial, deadline, generation/epoch/base)`: a replaced basis or exit from W invalidates it. Expiry reevaluates once; quota/ineligibility → P, false threshold → N, with no periodic timer on an elapsed deadline. BootReady evaluates even without subsequent events.

`Evaluate(incarnation)` resamples quota and time without removing D/X. `Rearm(incarnation, disarmVersion)` belongs to the test supervisor: D only, current token, healthy storage/owner and no residual attempt; it removes that latch and reevaluates without resetting time. X requires stop/join/authoritative recovery and a new incarnation. Old/duplicate tokens have no effects. These remain test methods, with no HTTP endpoint.

## Components, admission and lifecycle

- `internal/raft/compaction_trigger.go`: pure deterministic machine, checked counters, V01–V24, no I/O.
- `internal/raft/compaction_trigger_runtime.go` and `service.go`: existing owner integration, controllable one-shot clock/timer, scalar signature, capacity-one command channel and slot; no goroutine per event.
- `internal/wal/compaction_admission.go`, `store.go`, `snapshot_source.go`: readonly identity/authority/handle/inventory/quota preflight; volatile accounting reservation protected by the same mutex as Append/Close. Reread of the selected image also at base zero; the original PublishedSnapshot transfer guard remains unchanged.
- `internal/raft/live_switch.go`, `internal/wal/snapshot_transition.go`, `internal/snapshot/live.go` and `persistence.go`: reuse of G/B, actual join before terminal, rejection of stale prepared results and finite fault seams in the same publisher/handoff.
- `internal/node/node.go`: explicit `StartAPIWithCompactionTriggerForTesting` capability; no new flag/configuration/CLI/client.
- New tests: `internal/raft/compaction_trigger{,_runtime,_process}_test.go`, `internal/wal/compaction_admission_test.go`, `internal/node/m13_compaction_trigger_test.go`. Documentation: this report and IT version, ratification in both L/L.2 contracts and links in both indexes. No other normative document or fixture changed.

Preflight checks bounded inventory membership: only known control files and complete canonical generations. Unknown files, CURRENT.tmp or incomplete staging remain untouched and disarm the trigger; they are neither publications nor cleanup suggestions. The 256-member read limit is a classification resource guard, not a retention choice.

Conservative reservation: existing maximum snapshot (8 MiB) + maximum WAL (8 MiB) + maximum manifest (4 KiB), plus existing ControlReserve (64 KiB), against the existing 32 MiB directory cap. Old generations count toward quota, never toward B. Acquisition rechecks under WAL.mu and holds the volatile reservation until the joined terminal; Append includes it in admission. Publisher B rechecks actual sizes under the final barrier. This is accounting, not reserved APFS blocks: ENOSPC remains possible and follows admitted-error handling. The maximum bound can refuse earlier than a small candidate requires; during publication it can conservatively also count space already materialized. It changes no cap, promises no indefinite progress without maintenance and frees no files.

G captures after M02 drain/barrier: map and sessions are atomic at applied S, with term S. One worker prepares the detached image while the owner resumes ordinary operations. The final barrier reconstructs the raw suffix from the current WAL, preserving hard state, vote, commit and speculative entries received after capture. Persist/Sync/rename/CURRENT and writer transition reuse continuous LOCK ownership. Only after core/writer checks and join does the terminal release slot/reservation, increment completed and update cooldown. No global Raft lock is held through long serialization; the established G and WAL serial barriers remain.

Incoming InstallSnapshot and G are incompatible and retain existing fences; candidates cannot start attempts. Role/term changes during R do not arbitrarily revoke accepted effects. Immutable outgoing images and previous generations remain available. Epoch/base/generation invalidate the observation, without replacing the live machine during G. M11 dedup and result indexes survive; quorum, Raft algorithm and M02 order do not change.

| L.2 category | Implementation/outcome |
|---|---|
| A cooldown | W only when it is the sole obstacle; deadline unchanged |
| B slot | Coalesced R, never a second worker; slot without verifiable owner → fail-closed |
| C ineligibility | P without timer; relevant event/Evaluate can reevaluate |
| D quota | RefusedQuota before effects; P, attempt/cooldown unchanged |
| E measurement/inventory | Versioned D; X when authority/writer is compromised or cannot be attested |
| F admitted failure | Actual terminal, first error, cooldown; D or X according to G/storage failure |
| G uncertain storage | X, stop/join and recovery; no CURRENT rollback or bypass Rearm |
| H waiter | Cancel unprocessed request; after admission it does not terminate service-owned work |

The first cause is retained. Shutdown cancels preparation, cancels the timer and joins the worker; no timeout pretends a join occurred. WAL close releases LOCK only after the owned lifecycle. An error after CURRENT may have published: recovery selects CURRENT exclusively, never an older generation fallback that could lose acknowledged commits.

## Executed V01–V24 matrix and original cases

**PASS**: `TestCompactionTriggerV01ToV24`, 24 subcases with manual clock and state, identity, attempt, pending and deadline oracles. These prove the pure machine; subsequent runtime/storage/RPC tests verify real effects rather than being replaced by this table.

| ID | Verified property |
|---|---|
| V01 | BootReady and initial deadline |
| V02 | Byte/entry limit−1, equality, limit+1; OR and A distinct from L/C |
| V03 | Single admission and pending consumption |
| V04 | 29,999 ms, stable timer and early wake |
| V05 | 30,000 ms, one wake consumption |
| V06 | Quota/ineligibility or false threshold at expiry; no periodic rearm |
| V07 | Duplicates discarded, unchanged state and zero allocations on the pure duplicate path |
| V08 | A thousand R events: one attempt and one pending intent |
| V09 | Success, terminal, cooldown and new basis/progress |
| V10 | Generation/applyEpoch change invalidates observation/wake |
| V11 | Role change and eligibility restored |
| V12 | Quota pre-admission refusal without attempt/cooldown |
| V13 | Available quota: Evaluate; Rearm does not apply to P |
| V14 | Negative bytes, underflow, A>L and incoherent sample |
| V15 | Admitted failure, latch and duplicate terminal |
| V16 | Uncertain/fatal writer, X cannot be rearmed |
| V17 | Rearm token/version and cooldown not reset |
| V18 | Waiter cancellation distinct from terminal |
| V19 | Shutdown retains work identity until terminal |
| V20 | Restart, new incarnation and old rearm/results |
| V21 | Previous/stale wake has no effects |
| V22 | Both completion/event orders yield coherent state |
| V23 | Initial expiry without new events |
| V24 | A=b with old/speculative bytes: no attempt |

`TestCompactionTriggerClockCounterAndDefaults` adds product defaults 6291456/2000/30000, valid test overrides, clock regression/overflow and counter exhaustion. Counter bounds are not new product thresholds. The zero-allocation result concerns pure duplicate V07; explicit supervisor commands can allocate, with bounded admission and queue.

Approved mapping for the sixteen original cases, **all verified without removing requirements**: L1→V02; L2/L3→V03/V05; L4→V14; L5→V06/V10/V11; L6→V08; L7→V07; L8→V03/V09/V22; L9→V24; L10→V09; L11→V15/V16; L12→V17; L13→V19; L14→V20/V21/V23; L15→V09/V10 with real capture oracle; L16→V04/V08/V12/V22. L1–L16 are historical local cases, not new normative IDs.

## Real-effect and fault evidence

**PASS** for the eight raft runtime `TestCompactionTrigger` tests: publication/quota/Rearm/recovery; actual initial expiry and waiter/shutdown; validation and admitted failures with distinct rearm; activation guards; publication faults; hard-state/suffix preservation. They check CURRENT and old files, sessions/results, counters and LOCK actually becoming acquirable only after shutdown/close. The quota test initially refuses without files/timer, then Evaluate publishes; without new apply it creates no new work.

The suffix test pauses after capture at S=3, receives real AppendEntries with committed noop at 4 and speculative PUT at 5, followed by updated vote/term. After switching: b=3, C=4, N=5, current term/vote and exact raw suffix; the speculative PUT is absent from the map. B is compared with the selected WAL's file size, excluding the retained old WAL.

**PASS** for two readonly/reservation WAL tests: unchanged bytes during preflight/acquisition; duplicate acquisition refused; Append cannot consume the reservation; release restores budget without healing a closed writer; simulated quota and unknown residue cause no repairs or cleanup.

Admitted errors before publication: `before-capture`, `capture.released`, `prepared`, `before-storage`. Publication/handoff faults, 15 cases: `publish.wal.before-prepare`, `publish.snapshot.before-write`, `publish.snapshot.before-sync`, `publish.wal.before-write`, `publish.generation.before-sync`, `publish.generation.before-rename`, `publish.current.before-publication`, `publish.current.before-write`, `publish.current.before-rename`, `publish.current.renamed`, `publish.current.before-directory-sync`, `handoff.before-reopen`, `handoff.before-old-close`, `generation.published`, `writer.active`. Each case checks first error, X/no success, terminal/cooldown and authoritative old/new CURRENT recovery with preserved hard state, commit and sessions; no old file deleted. B/G regression additionally covers actual file/short-write/Sync errors and invalid manifests on the same publisher. Seams are finite and trusted, not operational fault APIs.

**PASS ProcessCrash**, two owned child processes run one at a time with an 8 s timeout: exit code 73 before CURRENT rename and after directory Sync. The parent really reopens the WAL: respectively gen-1/base0 and gen-2/base3, C=3/N=4, unapplied speculative suffix, preserved sessions and vote. Restart creates a new incarnation and rejects old Rearm. Before rename the CURRENT.tmp residue disarms new admission without automatic cleanup; after publication A=b does not recreate the job. These are not OS crashes, power loss or SystemCrashModel.

M12 remains regression of the deterministic WAL/commit simulator: no snapshot/namespace extension was simulated or claimed. L.3 tests reuse real core/M02 and G/B cutpoints; the abstract T-016 workstream remains separate.

## Authorized distributed tests

Only after isolated PASS results, **PASS** for two tests with at most three temporary nodes, real transport/HTTP and a manual compaction clock separate from the election clock:

| Scenario | Evidence |
|---|---|
| A threshold | `TestCompactionTriggerThreeNodesThresholdWritesCatchupAndRestart`: actual leader, wake, capture and publication, old generation retained |
| B concurrent operations | Same test exercises PUT/DELETE/logged GET/CAS and retries during preparation; CAS result and dedup survive |
| C failover | `TestCompactionTriggerThreeNodesFailoverDuringPreparation`: leader stopped during preparation, new election/term, preserved results and restarted/caught-up former leader |
| D lagging follower | Third member empty from birth, started after switch: real InstallSnapshot and convergence of indexes/state; no file deleted to make it lag |
| E restart | Orderly stop/restart of all three, new incarnation without old jobs/rearms and preserved acknowledged results; the two ProcessCrash cases above are separate single-service evidence |

Small dataset, reduced entry threshold only in the test capability; no change to persistent profile or product defaults. This is neither coverage of all interleavings nor a formal Raft proof.

## Final checks and corrections

Environment Go 1.27.4, darwin/arm64, macOS 27.2.1 APFS. Temporary build cache, `GOMAXPROCS=2`, `GOPROXY=off`, `GOSUMDB=off`, serial packages `-p=1`. No added external dependencies; go.mod unchanged. Transient logs under `/tmp/quorumkv-l3-*.log`, not tracked artifacts.

| Check | Outcome |
|---|---|
| gofmt and git diff --check | PASS |
| V01–V24, clock/defaults/counters, runtime/fault/processes and WAL admission | PASS |
| Two three-node RPC scenarios | PASS |
| `go test -p=1 ./... -count=1 -timeout=180s` | PASS, including M01–M12 and M13 A–K regressions |
| `go vet ./...` | PASS |
| `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` | PASS |
| Targeted race detector for trigger/G/WAL/snapshot/node | PASS; also full raft suite under race and final trigger/G/three-node checks after corrections |
| `python3 docs/fixtures/verify_canonical_v1.py` | PASS: canonical digests/results/frames/snapshots/manifests; static recovery expectations are not runtime tests |
| Fixtures, ADRs, go.mod and dependencies | Unchanged; no new format/config_hash |
| IT/EN parity, links and scope | PASS |

Corrections found during L.3: (1) a second generic fail could overwrite the first storage cause: the original is now preserved, asserted with errors.Is; (2) preflight alone did not hold reservation against concurrent Append: added volatile accounting reservation until terminal, tested without filling disk; (3) command send made nonblocking under the lifecycle mutex so canceled waiters cannot block Shutdown; (4) a shutdown test used a regressive terminal timestamp, corrected while retaining the regression guard; (5) the WAL admission fixture is opened with snapshot recovery to obtain the owned image, without weakening checks. (6) on BootReady clock overflow, the owner now exits before accepting commands: a real test checks no timer, new file or admission. (7) a slot without an owned attempt could appear as ordinary busy: it now produces D with an explicit first cause, no timer or admission; covered by a dedicated test. No requirement was weakened to obtain PASS.

## Gates, remaining requirements and activation

| Official reference | Previous evidence and L.3 addition | Final status / remainder |
|---|---|---|
| C-01/OQ-05 | M03/A–K conformity, canonical fixtures and v2 profile unchanged | Confirmed VERIFIED; design RESOLVED |
| C-02/OQ-01 | B–K primitives/barriers; now trigger→publication→handoff→recovery with controlled faults/processes | Overall CONDITIONALLY READY: abstract snapshot/namespace model and M13 lifecycle acceptance remain open |
| C-03 | M02/M07/M10/M11, F/G/K; now bounded scheduling/retry, dedup during switch and controlled catch-up/failover | Overall CONDITIONALLY READY; no early M14 checker |
| T-015 / FR-015 / AC-015 | Original: install snapshot on a far-behind follower with chunk retry and term change, checking hash/sessions/indexes. F/G/K already test these; L.3 adds catch-up after automatic switch, operations/CAS/retry and restart | Controlled subsets VERIFIED, full requirement OPEN/PARTIAL: consolidation and supported-lifecycle acceptance still needed, not an endless new suite |
| T-016 / FR-016 / AC-016 | Original: stop at every publication/cleanup cutpoint and check CURRENT/generation. B–K cover publication/cleanup in their profiles; L.3 adds 15 faults and two trigger ProcessCrash cases | Full OPEN/PARTIAL: separate abstract snapshot/rename/namespace/unsynced-survival model still missing; process exits do not cover it |
| T-026 / NFR-006 / AC-026 | Original: simulated dataset/queue/disk quotas with errors/RSS/CPU/maximum-space oracle. A–K and M01–M12 already test isolated caps; L.3 adds preflight quota and reservation/Append, bounded pending and no polling | Full OPEN/PARTIAL: aggregate before/during/after peak for the approved cycle, residue/impossible cleanup and resource report remain open; RAM/CPU report relevant to M15 is not brought forward |

M13 criteria, roadmap and the M13/M14 boundary are not rewritten. **L.3 completed within the controlled scope; overall M13 PARTIALLY COMPLETED.** The L matrix is historical and must be read with this update: the trigger is now approved/verified, other remainders do not become closed.

Actual activation only through the explicit test capability with v2 snapshot recovery, sessions, InstallSnapshot and G, an owned directory resolving to a private root beneath a temporary directory, and existing ownership/permission guards. Zero values select product thresholds; positive overrides no larger than product values are permitted only in the harness and are not serialized. Ordinary WAL-only startup, StartAPI, CLI and HTTP/config/schema remain unchanged. Direct SwitchGenerationForTesting is refused while the trigger is active: requests go through Evaluate and the same admission.

Runtime GC, WAL/generation deletion, ordinary or operational activation, M14 and Git commits remain prohibited. H/K regression tests retain only their already authorized synthetic cleanup; L.3 introduces no new executor/delete. Previous generations are not recovery fallbacks.

Next authorizable work, with a new assignment: abstract snapshot/namespace T-016 model and finite storage-space/quota measurements for the M13 cycle; then gate review and supported-lifecycle selection/acceptance. Not started here. Runtime GC is not added as an artificial M13 requirement.

Additional budget **€0**; no cloud, Docker, VM, GPU, extended benchmark or massive SSD workload. One owned crash child at a time, at most three nodes and small datasets, explicit timeouts; all test services and children are closed/joined. Final Git: local implementation/test/documentation changes, HEAD unchanged at `f6e2b05`, no commit, reset or clean.
