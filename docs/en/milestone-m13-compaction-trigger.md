# M13 Phase L — Compaction trigger contract

[Index](README.md) · [Italiano](../it/milestone-m13-compaction-trigger.md) · [Remaining-requirements matrix](milestone-m13-completion-gap-matrix.md)

**L.3 ratification — 1 December 2026: ACCEPTED.** The owner individually approves all eight decisions, N/P/W/R/D/X, all 24 transitions, timer/pending, Evaluate/Rearm, A–H classes and V01–V24 exactly within verified L.2 scope against this baseline. PROPOSED/PENDING APPROVAL wording below preserves L/L.2 history and is superseded only in status by this ratification. Design approval is distinct from outcomes: subsequent implementation/checks are in the [L.3 report](milestone-m13-compaction-trigger-implementation.md). H.1/J ACCEPTED and I PROPOSED unchanged.

**L.2 revision — 1 December 2026: TRIGGER PROPOSAL READY FOR HUMAN APPROVAL.** All eight decisions remain PROPOSED / PENDING APPROVAL. Phase L text/checks below are retained as historical baseline; the final L.2 section completes scheduling rules, without implementation.

30 November 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** **PROPOSED** decision document, not an ACCEPTED amendment. It provides a concrete proposal to resolve ambiguities in the existing contract; none of the new rules below is implemented or automatically approved by assignment L.

## Contract found and classification

Exact source: [storage-and-recovery, “Compaction and space”](storage-and-recovery.md#compaction-and-space), first paragraph (line 56 at baseline `7f1a1d6`):

> Trigger at 6 MiB physical WAL or 2,000 entries since the last snapshot, only if lastApplied advances; one active compaction, minimum 30 s interval.

The Italian section/line has the same meaning. [Pre-M13, “Publication, failures and quotas”](pre-m13-review.md) line 73 and the [J review](pre-m13-offline-gc-review.md) compatibility table line 25 confirm the values, without defining retry/restart semantics. MiB means 1,048,576 bytes: 6 MiB = 6,291,456 bytes. OR is explicit and must not become AND. The [v1/v2 schema](configuration.md) has no configurable threshold; defaults for a new field are not authorized.

**Classification at the L handoff: B — described but underspecified trigger.** The numerical threshold exists. Counter definitions and evaluation points, interval semantics, eligible roles and retry/restart rules remain ambiguous. No unavoidable incompatibility with G was established, so this is not case C. L authorizes implementation conditionally on a sufficiently defined contract: the agent must not choose a policy and thereby declare case A.

| Required aspect | Existing rule / bound | Actual gap |
|---|---|---|
| Quantity and threshold | 6 MiB physical WAL **or** 2,000 entries since snapshot | Selected WAL versus all generations; entries N−base, C−base or A−base |
| Units | Physical WAL file bytes; entries; seconds, not decimal MB | File size/logical bytes are not allocated APFS blocks; define observation |
| Evaluation and crossing | “Trigger at”, with advancing applied index | `>=` versus `>` not formalized; which events cause evaluation, without inferring periodic polling |
| State/eligibility | lastApplied advances; install and compaction mutually exclusive; reservations | Roles; comparison with durable snapshot or prior sample; refusals and incoherent measurements |
| Frequency | One active compaction; minimum 30 s interval | Since start or completion, failed attempts included?, first action after boot? |
| Retry and queue | No explicit rule | Automatic retry versus explicit rearm, coalescing, pre/post-publication error |
| Snapshot/compaction | Applied capture, durable publication and final handoff already defined | Coordinate the new trigger with G; detection is not completion |
| Restart | CURRENT sole authority, no fallback; no approved persistent trigger metadata | Reconstruct progress/cooldown without reusing the old process's monotonic clock |
| Resources/configuration | Original caps: 8 MiB WAL with 512 KiB reserve; 8 MiB snapshot; 32 MiB directory with 64 KiB reserve | Reduced parameters only in tests; no new product option, no GC to admit work |

## Register of eight proposed decisions

These are **local L proposal decisions**, not new ADR/requirement/test IDs. The owner may choose **APPROVE**, **REVISE** or **REJECT** for each row. Approval must name the rows: approving only the three numbers leaves the other choices unresolved. ADR-005/ADR-010, H.1/J and proposal I are unchanged.

| Decision / alternatives considered | Recommended PROPOSED solution and exact rule | Residual risk / verification before adoption |
|---|---|---|
| Measurement and comparison: sum old WALs; CURRENT WAL; new bytes; persisted/committed/applied entries | `B` is physical length of the selected owned WAL only, including header/frames/hard state; `b` is durable CURRENT snapshot base; `A` is owner-observed LastApplied. Condition `(B >= 6291456 OR A-b >= 2000) AND A>b`. Exclude archived/staging WALs; never apply entries to reach threshold | A large speculative suffix may keep B high; A>b and rate limiting prevent repeating identical history. Test N>C>A and large old generations |
| Evaluation and request: polling; events; one request per sample | Evaluate in the serial owner after durable WAL updates, apply completion, completed install/switch and wake-up of an already-due cooldown. No periodic compaction timer. At most one coalesced volatile intent, always revalidated at admission; invalid measurement yields error/no request, never invented zero  **L.2 PROPOSED:** apply final-revision states, closed events, Eval and timer tokens; no implicit retry.| Events may coalesce; only one cancellable timer for a due wait and no unbounded queue. Test duplicate/event/cooldown schedules and idle inactivity |
| Role and safety: leader only; every role; leader/follower | New attempts only on a healthy leader or follower in the explicit v2 path; candidate, failure, shutdown, pending incoming reception bytes or occupied slot deny admission. Outgoing flights from an already-published immutable image continue under G, without new pins or GC fences. Role/term may change during preparation: use G fences and current final hard state, never cancel accepted storage effects solely because role changed | Local persistence is not commit proof. Test election, stale epoch, ACK/match/nextIndex and cancellation; depends on the first two decisions |
| Interval: start→start; completion→start; successes only | At least 30,000 monotonic ms **from completion of every admitted attempt**, successful or failed, to the next start. After explicit startup of a new instance wait 30,000 ms first. Tests use a manual clock rather than a real 30 s wait | More conservative; proposal admission may hit the cap before cooldown. Never bypass reserves/caps; test exact 29,999/30,000 ms boundaries and overflow |
| Failure and retry: immediate; automatic backoff; explicit rearm | Busy/cooldown/insufficient-progress non-admission retains at most one intent, without creating an attempt. A failed admitted attempt disarms further admission until explicit test-supervisor rearm and expired cooldown. Storage/Close/Sync/uncertain-effect errors use existing fail-closed behavior and require stop/authoritative recovery, not simple rearm  **L.2 PROPOSED:** apply A–H classes and distinguish Evaluate from tokenized Rearm; quota P, failures D/X under final revision.| Compaction may stop after a transient failure; preferred over loops. Rearm cannot heal a poisoned writer or alter CURRENT; test pre/post-publication faults |
| Restart and identity: persistent timestamp; old-job resume; fresh instance | No new format/metadata. Read `b` from validated CURRENT after recovery; new incarnation and volatile ordinals, discard old intents/jobs. Stable identity `(incarnation, ordinal)` assigned at admission; record observed generation/applyEpoch and add S only after capture without changing identity; after boot use the cooldown above and reevaluate only actual state | No continuity of the old clock; snapshot/orphan presence is not success evidence. Test pre/post rename, C-only replay, sessions and no storm; depends on interval/retry |
| Serialization and success: event count; multiple jobs; one attempt through handoff | Reuse G's single slot/worker and record the eight stages below with first error. Complete only after synchronized CURRENT, reopened writer and consistent core. Caller abandonment is uncertain; locks/ownership remain until actual completion. At most one pending request, no goroutine per event | CURRENT may be published before adoption fails; no rollback. Test generation.published→writer.active, Shutdown and join; depends on lifecycle decisions |
| Activation, quotas and test values: new default/config; explicit path | Only explicitly authorized harness on private temporary v2 roots, ordinary default disabled, no endpoint/CLI. Reuse old+new+staging+control reservation; refuse before effects if it cannot fit, without unlink. Reduced byte/entry/time values only as labelled test parameters, neither persisted nor added to product schema/hash | Retained generations may exhaust space; no promise of uninterrupted maintenance. Test caps/residue and unchanged ordinary WAL-only startup. No new dependency or cost |

Rejecting the operational values 6 MiB/2,000/30 s would require an explicit revision to the original specification; this document does not propose changing them. These eight rows only complete missing semantics and all remain PROPOSED.

## Eight distinct stages of a future attempt

1. **Threshold detected:** valid owner-only sample, not publication.
2. **Request recorded:** coalesced intent, without accessing live maps or mutating files.
3. **Admitted:** role/progress/cooldown/slot/quota/reference revalidation; assign identity.
4. **Capture:** M02 drain/parking; S actually applied, `A=W=L=S<=C<=N`, term[S] and KV/sessions at the same point. ScheduledApplyIndex or commitIndex cannot replace S.
5. **Build:** immutable G/B copy and encoding with one worker; owner resumes event processing during preparation.
6. **Durable publication:** final serial barrier, current hard state and S+1..N suffix, B Sync/rename/CURRENT sequence. Written snapshot is not selected and synchronized CURRENT.
7. **Switch completed:** TransitionSnapshot reopens writer; G checks base/term/vote/C/N and updates core without restoring maps/cursors. Only now success; no premature ACK or invented follower progress.
8. **Possible deletion:** out of scope; no automatic connection to H.1/K planner/executor.

[Capture](../../internal/snapshot/memory.go), [G switch](../../internal/raft/live_switch.go), [publisher](../../internal/snapshot/live.go), [TransitionSnapshot](../../internal/wal/snapshot_transition.go) and [InstallSnapshot](../../internal/raft/snapshot_runtime.go) are the paths to reuse, not new algorithms. `Service.Options` has no trigger; SwitchGenerationForTesting is an explicit request, not a scheduler. L adds no option or caller.

G does not hold a global Raft mutex throughout encoding/I/O: the owner suspends its own processing during the final storage barrier and the WAL serializes under its lock. This does not guarantee arbitrarily short latency. Pending effects, apply epoch, transfers, quotas and shutdown retain their existing fences. Detached diagnostics (`Metrics`, atomic WALBytes) do not prove admission or a coherent snapshot.

## Loop prevention and compatibility

Total physical old-generation size can remain above threshold after every success: using that level without progress causes repeated useless publications. The proposal uses the authoritative WAL only, durable boundary `b` and `A>b`; successful S becomes the new b. Without new apply, no new attempt occurs even with large old files/speculative suffix. New progress can justify an attempt only after rate limit, quota and admission. Failure never artificially advances b or becomes success to stop a loop; the error/recovery latch is an explicit decision above, not existing code.

CURRENT remains sole crash-recovery authority. Proposed restart begins as follower under the existing contract, restores KV/sessions and applies only the proven committed suffix once per fresh machine. Terms/votes, original CAS, fresh GET and v2 limits are unchanged. Monotonic time is not persisted and old attempt identity is not reused. The 30 s boot interval is a new recommendation **requiring approval**, not an existing guarantee.

Ordinary WAL-only startup, explicit F/G, CLI, v2/config_hash, fixtures and formats remain unchanged. Being leader does not make a merely persisted entry committed; quorum, matchIndex and nextIndex rules are unchanged. Incompatible installation/compaction cannot start together. No file is deleted to make a reservation fit.

## Post-approval verification plan — NOT RUN for the trigger

The table translates the sixteen requested cases into observable invariants rather than event counts. Small test-only parameters, manual clock, explicit deadlines and tiny data. No new tests implemented in L: no row below is claimed PASS.

| Required case | Planned oracle |
|---|---|
| 1 below threshold | B and A−b below limits: no intent/ticket/publication; bytes/CURRENT unchanged |
| 2 threshold reached | Equality of bytes or entries with A>b: one intent; success only at stage7 |
| 3 threshold exceeded | OR rather than AND; caps/protected set not bypassed |
| 4 invalid measurement | Impossible B, A<b or inconsistent sample/generation: refusal and first differing field |
| 5 ineligible state | Candidate/failure/install/shutdown or no compactable prefix: no admission |
| 6 active attempt | Second attempt denied, single slot/worker and no second CURRENT |
| 7 duplicate event | Same history/intent does not produce another publication |
| 8 new progress | A advances beyond b: lawful reevaluation only after cooldown/admission |
| 9 no progress | Old WALs/large suffix above threshold but A=b: no loop or periodic timer |
| 10 success | CURRENT recovery, exact hard state/suffix/sessions, update RAM completion checkpoint only at stage7; durable base follows CURRENT at stage6 |
| 11 failure | Distinguish old CURRENT, uncertain new CURRENT and fail-closed writer; no synthetic success |
| 12 retry | Latch, explicit rearm and cooldown, fresh identity; never resume poisoned writer |
| 13 shutdown | No new admission, join worker/accepted I/O before releasing LOCK |
| 14 restart | Authoritative CURRENT, fresh incarnation, no old intent/timestamp or storm |
| 15 snapshot boundary | A=W=L=S<=C<=N, term[S], consistent raw suffix/sessions; no speculative apply |
| 16 backpressure | At most one intent/worker/due timer; unchanged caps/reserves and observable refusal |

Required faults before closing a future implementation phase: threshold reached but not admitted; duplicate; capture failure; snapshot/WAL write failure; Sync; manifest; CURRENT; switch; Shutdown during preparation; ProcessCrash before and after publication; election during attempt. Save first error/field, stage, identity, observed CURRENT and recovery; never reinterpret unknown as definitive failure. Reuse G/B cutpoints and M02/M05 clocks. M12 does not support snapshot/namespace: a future M13 test extension must declare ProcessCrash/SystemCrashModel and survival choices, without promising real OS/power-loss durability.

After isolated tests, distributed scenarios **PLANNED / NOT RUN**:

- **A — threshold:** three nodes in the future explicit mode, few operations using test parameters; observe stages1/3/6/7, suffix and authoritative restart; no deletion.
- **B — concurrent writes:** PUT/DELETE/GET/CAS during G preparation; preserve successes, indexes and original outcomes after recovery, no double apply.
- **C — failover:** bounded preparation barrier, real new election, preserve final hard state/suffix and correlated ACKs; never force commit.
- **D — lagging follower:** synthetic fixture planned at birth, AppendEntries/InstallSnapshot and final image/sessions/indexes; never delete WAL to create lag.

Proposed test limits: at most three nodes, few generations and tiny datasets, unit <=10 s, integration <=30 s, one owned child at a time with <=8 s deadline, no leftover cluster; virtual clock for timing thresholds. No benchmark or actual 6 MiB write to prove detection.

## Checks executed in L

Observed environment: Go 1.27.4 darwin/arm64, macOS 27.2.1; M5/32 GB hardware as stated by the owner. Local settings: `GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off`, serial packages. No dependency download.

| Actually executed check | L result |
|---|---|
| `git status --short`, `git log -4 --oneline`, tracked-file inspection | PASS: clean `7f1a1d6` baseline, no L commit |
| `gofmt -l` on every tracked Go file | PASS: nothing to format, no Go file changed |
| `go vet -p=1 ./...` | PASS |
| `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` | PASS |
| `go test -p=1 ./... -count=1 -timeout=180s` | PASS: 18 tested packages, two without tests; M01–M12/M13 A–K, including H.1/K. node 31.039 s, snapshot 30.651 s, raft 1.952 s |
| `go test -race -p=1 ./internal/snapshot ./internal/raft ./internal/node -run '^TestLiveSwitch\|^TestCapturedLive\|^TestCapture\|^TestRuntimeInstall\|^TestOfflineGate2\|^TestGCIsolated(H1Matrix\|QuotaVariants)$' -count=1 -timeout=120s` | PASS: snapshot 33.782 s, raft 2.514 s, node 8.515 s; no data race reported |
| `python3 docs/fixtures/verify_canonical_v1.py` | PASS: six commands/digests, six results, two WAL frames, two snapshots, two manifests, maximum CAS and selected mutations. Its 18 recovery/six invalid-JSON expectations are specifications rather than implementation tests; the latter are separately checked by Go tests |
| `go list -m all` | PASS: this module only, no new dependency |
| Links/anchors, IT/EN pairs, IDs, tables and semantic review | PASS: four new parallel documents, no missing local link; equivalent numbers/states/decisions. Mechanical checks are not an external certified translation |
| `git diff --check`; code/module/fixture/ADR comparison with HEAD | PASS: only L documentation/indexes; ADR-005/ADR-010 and H.1/J/I byte-identical to baseline |

Local logs: `/tmp/quorumkv-l-regression.log`, `/tmp/quorumkv-l-race.log`, `/tmp/quorumkv-l-vet.log`, `/tmp/quorumkv-l-build.log`. New files: the completion-gap-matrix and compaction-trigger pairs; only README indexes and append-only roadmap notes updated in both languages. No new test written, load test or RSS/CPU measurement performed. Findings: semantic trigger gaps and absent M12 snapshot/namespace model; only traceability/evidence-versus-proposal distinctions corrected, not software behavior.

Existing regressions verify baseline M01–M13 A–K, not a new trigger. Trigger tests, sixteen cases, new trigger fault/restart tests and scenarios A–D: **NOT RUN / NOT IMPLEMENTED**, pending approval. No resource measurement or new runtime-GC evidence is claimed.

## Gates, costs and final decision

The [gap register](milestone-m13-completion-gap-matrix.md) keeps C-01/OQ-05 confirmed, C-02/OQ-01 and C-03 CONDITIONALLY READY, full T-015/T-016/T-026 OPEN/PARTIAL. Publication, switch, recovery, install and offline GC have distinct evidence; no criterion is narrowed to close M13. The RAM/CPU/full-report part of AC-026 remains M15; cycle space/peak and quotas remain M13. Operational startup needs its own assignment/gates, not a new CLI introduced here.

No code changed, component implemented or new activation. No new deletion, runtime GC, endpoint, flag, default, migration, dependency or M14. Additional budget **€0**: declared M5/32 GB MacBook, macOS ARM64, existing local tools only; no cloud, paid API, GPU, mandatory VM/Docker or intensive benchmark. Existing tests terminate their own resources; real project directories are not used as data.

**Phase L: AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED. M13: PARTIALLY COMPLETED.** Further work requires the owner's disposition on the eight PROPOSED rows, then authorization to implement the resulting contract. No initial commit is requested: a Git baseline already exists. No Git commit made by L. Delivery ends with these documents, without starting implementation or M14.

## L.2 revision — 1 December 2026: complete PROPOSED volatile contract

**TRIGGER PROPOSAL READY FOR HUMAN APPROVAL. All eight decisions remain PROPOSED / PENDING APPROVAL.** This section resolves both L.1 gaps and supersedes earlier incomplete scheduling/retry descriptions, not ACCEPTED contracts. The L.1 review is in the conversation; no standalone repository document was found. L.2 baseline: HEAD `abd3dcf`, initially clean working tree. L.2 implies no approval, implementation, executable test or activation.

### State, volatile data and event ordering

Six control states; one intent representation, no job list:

| State | Meaning | Intent / attempt / timer |
|---|---|---|
| N — No intent | Healthy scheduler without valid requested work | No pending, attempt or timer |
| P — Pending intent | Threshold true, at least one obstacle other than cooldown alone | One pending; no timer or new attempt |
| W — Cooldown wait | Threshold true, all other guards satisfied, deadline in future | One pending and one one-shot timer; no attempt |
| R — Active attempt | G slot owned until actual terminal completion | One attempt; at most one pending for later reevaluation; no timer |
| D — Disarmed | Nonfatal admitted failure or unreliable pre-admission validation | No pending/timer/new admission; cause and disarm version |
| X — Shutdown/unusable | Stop requested, fatal failure, uncertain storage or poisoned writer | Pending/timer cancelled; any previous attempt remains owned until joined |

Pending is a bit with observed basis `(incarnation, generation, applyEpoch, b)` and a bounded refusal reason, not a copy of every event. The owner rereads `A`, B size, role and quota on each evaluation: an old sample cannot authorize work. Duplicate events coalesce without allocating requests/workers. Identity `(incarnation, attemptOrdinal)` exists only at admission; `S` is added after capture. Disarm version is a separate volatile counter incremented on entry to D.

Separate wakeup identity: `(incarnation, wakeSerial, deadline, basis)`. Cancellation/invalidation changes the token; no ordinal/token reuse. Monotonic arithmetic and counters are checked: clock regression or overflow deny admission and enter X, without wrapping, silent reset or persistent timestamp. Counter bounds are not new compaction thresholds.

A single owner processes events in a total order using a volatile receive sequence. Concurrent events follow that observed order, recordable by future tests; identical OS scheduling is not assumed. No reentrant callback. Only BootReady/Restart changes incarnation: old wakeups, rearm commands, results and notifications are ignored before any guard. Notifications for superseded state never apply stale payloads; discard them or sample current owner state. A timer never mutates Raft. A duplicate is redelivery of an already-consumed event (source serial), not a fresh Evaluate with identical payload. Retain only watermarks for the finite source kinds, not an event list. Every fresh Evaluate, even with identical arguments, samples now again; a consumed duplicate stays ignored and never shifts the deadline.

### Single evaluation and admission point

Relevant events, closed list: BootReady after recovery; actual durable WAL/hard-state/commit update; apply completion including read/noop; role/eligibility change including reception start/end/abort/expiry and cleared busy/pending-persistence state; actually completed install/switch; actual attempt terminal; valid wakeup; explicit supervisor Evaluate; valid Rearm. Unchanged heartbeat, periodic tick, status/metrics reads and assumed external space changes are not trigger events. An unlisted event is ignored and creates no retry.

For every event allowed to evaluate, deterministic order:

1. X refuses; D refuses except valid Rearm. Check identity, owner health and sample coherence; an actual violation is category E below. Never substitute zero for invalid data.
2. Check `(B >= 6291456 OR A-b >= 2000) AND A>b`, with `b<=A<=L<=C<=N`. False invalidates pending/timer: N, or R without pending if an attempt is active. Insufficient progress does not retain obsolete intent.
3. In R, coalesce at most one pending, without another slot or timer. Pending does not duplicate the attempt; reevaluate against the new b at termination.
4. Outside R, check nontemporal guards in this order: role/lifecycle; no incompatible incoming reception/busy/transition; available G slot with known owner; inventory/references and quota/reservation proof. Temporary obstacle or insufficient quota means P without timer and an observable reason. An incoherent sample is not ordinary insufficient quota. Quota checks are read-only and do not reserve APFS blocks.
5. Only after all previous guards pass: if `now < notBefore`, W with one timer at the exact deadline; otherwise consume pending/cancel timer token, atomically acquire slot/accounting reservation and assign identity: R. Revalidation/acquisition is serialized with other G users and existing storage admission; a guard changed before the atomic point causes only pre-admission refusal. No capture or persistent construction before this point.

Manual compaction requests in a future trigger-enabled harness share admission/slot and terminal notifications, without bypass. Ordinary G/F outside this mode remain unchanged. A slot conflict must refer to a known owned admitted attempt; an unverifiable slot owner is E incoherence, not justification for indefinite waiting.

No global Raft lock spans encoding/I/O. Owner decision checks do not replace G/B/M02 barriers or actual final quota enforcement; ENOSPC after admission is attempt failure, not retroactively pre-admission category D.

### Timer, boot, pending and rearm

`notBefore = bootReadyTime + 30000 ms` in a fresh incarnation. After every actually terminated admitted attempt, successful or failed, set `terminalTime + 30000 ms`. Pre-admission refusal, Evaluate, Rearm, duplicates and waiter cancellation never move it. Actual termination means G worker/I/O ended and the slot can be released with an owner-known outcome; it does not mean the caller stopped waiting. X may retain ownership if a syscall does not terminate: no timeout fabricates a successful join.

BootReady always performs an initial coherent evaluation, even without events after replay. If threshold is true and cooldown alone blocks, enter W; its timer guarantees one deadline reevaluation without further events. False threshold gives N without timer; another obstacle gives P without timer and its documented reevaluation route. No periodic startup timer.

A timer exists **only in W**, for a strictly future deadline and valid pending. Repeating evaluation with identical token/basis/deadline retains the timer rather than resetting it. A new obstacle, changed basis or state N/R/D/X cancels it. A wakeup is usable only with matching incarnation/token/basis/deadline and state=W. Before deadline it admits nothing and preserves the original wait; a valid due wakeup consumes the timer and reevaluates once. Ineligibility/insufficient quota gives P without rearming; false gives N; eligible gives R. Never schedule a timer for a past deadline. A wakeup in R is stale by construction and neither starts nor terminates work.

Generation/applyEpoch/base change invalidates pending/token, then reevaluates actual new authority, never file presence alone. A switch may therefore make threshold false and yield N. Incoming installation/reception remains mutually exclusive with G; immutable outgoing transfers follow G. Installation cannot replace the machine during R's G operation; incompatible requests receive the existing G refusal. Role change during R does not revoke committed capture: G's owner performs finalization and reports its errors.

**Evaluate(incarnation)** is explicit reevaluation only: no persistent effects, cooldown reset or clearing D/X. It also handles external quota changes, for which a reliable runtime notification is not assumed. Listed relevant events can reevaluate P but must repeat actual measurement: notification is not evidence that space exists. Without changes/events/supervisor, P may remain pending without consuming CPU or promising progress.

**Rearm(incarnation, disarmVersion)** acts only in D after explicit supervisor validation of healthy owner/storage, no uncertain effects or residual mutable handles and coherent sample. It clears that latch only, invalidates old pending and performs a fresh evaluation; notBefore is not reset. Old/duplicate token, N/P/W/R or X means refusal without evaluation/actions. Insufficient quota in P uses Evaluate, not Rearm. Poisoned writer/fatality/uncertainty in X requires stop/join and authoritative recovery in a new incarnation, never reopening through Rearm.

After admitted failure, the same history not yet published may be retried only through Rearm/cooldown: required progress is relative to authoritative b, not an artificial increment after every failure. After success without new apply `A=b`, pending is not recreated. Existing decision-5 explicit retry is not prohibited; automatic retry is not promised.

### A–H classification of refusals and outcomes

Letters are local review categories, not new HTTP/client outcomes. Reasons/outcomes below are future harness observations; client completed/not_admitted/unknown semantics remain unchanged. Each refusal records the first evaluation reason, never discards committed entries or publishes data.

| Category | Observable outcome / intent | Slot / cooldown | Reevaluation and supervisor | Forbidden actions | Future test |
|---|---|---|---|---|---|
| A cooldown | DeferredCooldown; pending W if sole obstacle, otherwise P | No new slot; unchanged deadline | One future wakeup only W; relevant event or Evaluate | Starting before 30 s or resetting on each event | V04–V06,V23 |
| B occupied slot | DeferredBusy; R with at most one pending and known owned slot | No second slot; deadline only at actual terminal | Owner AttemptTerminal event; Evaluate does not duplicate | Second worker or freeing slot on waiter timeout | V08,V22 |
| C temporarily ineligible | DeferredIneligible; P, or R with updated guards without revocation | No new slot; cancel timer; unchanged deadline | EligibilityChanged or Evaluate; no polling | Start as candidate or during incompatible install | V06,V10,V11 |
| D quota/reservation | RefusedQuota before effects; pending P, no error latch | No new slot/cooldown; no timer | Relevant event repeating actual check, or Evaluate; supervisor needed for purely external space change | GC/unlink, assumed space or Rearm bypass | V12,V13 |
| E measurement/inventory | RefusedValidation; D(validation), pending invalidated; X if authority/writer integrity compromised or unverifiable | No new slot; cancel timer; unchanged deadline | D: supervisor validation/Rearm token; X: stop/recovery | Zero/default substitution, file repair or ordinary quota classification | V14,V17 |
| F failed admitted attempt | AttemptFailed only at actual terminal; D(failed), or X if G/storage reports fatality | Retain slot until terminal; then terminalTime cooldown; invalidate pending | D: explicit Rearm/cooldown; X: recovery | Automatic retry, false success, confusing refusal with admitted failure | V15,V17 |
| G uncertain storage | StorageUncertain; X, pending cancelled; effect outcome remains uncertain | Retain slot/ownership until actual termination; no reopen/new admission | Supervisor stop/join/CURRENT recovery, fresh incarnation | B rollback, automatic retry or converting uncertainty into certain failure | V16,V20 |
| H cancelled waiter | Before its admission an unprocessed explicit request may be cancelled; after admission waiter outcome unknown, scheduler unchanged | Cancellation alone never releases slot, terminates work or changes cooldown | Owner later emits actual AttemptTerminal; supervisor may observe it | Inferring rollback, removing accepted work or claiming termination | V18,V22 |

If the same context also cancels G preparation, cancellation may later yield F/G according to actual outcome; H alone does not do so. An existing automatic intent does not belong to the waiter and is not removed when the waiter cancels an explicit request. An event rejected for stale identity is not E: ignore it without state change.

### Complete L.2 transition table

V01–V24 are local labels for **future NOT RUN / NOT IMPLEMENTED tests**, not official T IDs. `Eval` applies the complete order above: uniquely X/D if invalid, N if false, R if admitted, W if time alone blocks, P for another obstacle. Guards within a row partition cases; they are not discretionary choices. For non-admission rows, persistent-action columns do not describe independent ordinary Raft work: the trigger does not alter it.

| Previous state | Event | Conditions and guards | Next state | Intent | Timer | Admitted? | Observable result | Persistent actions allowed by trigger | Test |
|---|---|---|---|---|---|---|---|---|---|
| Fresh instance | BootReady/bootstrap or recovery | Validated authority; now=boot; deadline=boot+30000 | Eval: N/P/W; X/D if invalid | Created only for true threshold | Only W at initial deadline | No: future cooldown | InitialEvaluation | None | V01 |
| N/P/W | Evaluation | Valid sample, false threshold | N | Invalidated | Cancelled | No | BelowThreshold | None | V02 |
| N/P/W | Relevant event/Evaluate | True threshold, valid guards, now>=deadline | R | Atomically consumed | Cancel/token invalidate | Yes | AttemptAdmitted with ID | Existing G/B only after admission; no deletion | V03 |
| N/P/W | Relevant event | True threshold; only now<deadline blocks | W | Created/coalesced | Create/retain, never reset | No | DeferredCooldown | None | V04 |
| W | Valid due wakeup | True threshold; eligible, valid quota | R | Consumed | Consumed/invalidated | Yes | AttemptAdmitted | G/B, no deletion | V05 |
| W | Valid due wakeup | False threshold or another obstacle | N if false; P if blocked; D/X if invalid sample | Invalidate N/D/X; retain P | Consumed, no rearm | No | BelowThreshold/Deferred/Refused | None | V06 |
| N/P/W/R | Duplicate event | Same already-consumed source serial; a fresh Evaluate is not this case | Unchanged | Coalesced/not duplicated | Retain W, absent R; never reset | No | Coalesced/StaleIgnored | No new action | V07 |
| R | WAL/apply/Evaluate with true threshold | Owned slot; current identity | R | At most one, to reevaluate | None | No second | DeferredBusy | Already accepted attempt only | V08 |
| R | Successful AttemptTerminal | Active ID; CURRENT Sync, verified writer/core, work terminated | Eval after deadline=end+30000: N/P/W | Old consumed; new only from current sample | Invalidate old; new W only | No in same event | AttemptCompleted with actual base | No new action; G ended | V09 |
| N/P/W | Completed InstallSnapshot/basis change or changed incoming busy | Actual owner transition; no concurrent G | Eval on new state | Invalidate old; possibly new | Invalidate old; W only if sole obstacle | Only if Eval permits | BasisChanged/Deferred | No trigger-started install; G only after admission | V10 |
| N/P/W/R | Role/term changed | Owner event; G invariants | Eval outside R; retain active R | Reevaluate/coalesce; owner retains active capture | W only outside R; otherwise cancel | Only if not R and all guards pass | EligibilityChanged | No trigger vote/commit; admitted G may finish | V11 |
| N/P/W | Quota check | True threshold, insufficient quota/reservation | P | Retained, reason=quota | Cancelled | No | RefusedQuota | None | V12 |
| P(quota) | Evaluate or relevant event | Remeasure quota; never trust “available” payload | Eval: P if insufficient, W/R if valid, N if false, D/X if invalid | According to Eval | Future W only | Only if Eval permits | RefusedQuota/Deferred/Admitted | G only if admitted | V13 |
| N/P/W | Invalid preflight | Incoherent measurement; or compromised or unverifiable authority/writer | D(validation); X for fatality | Invalidated | Cancelled | No | RefusedValidation | No repair/rebootstrap | V14 |
| R | Failed AttemptTerminal | Active ID, worker/I/O ended | D; X if fatal owner/storage | Invalidated | Cancel; deadline=end+30000 | No new | AttemptFailed | No new action; retain effects/residue | V15 |
| Any, including R | Poisoned writer/uncertain storage/fatal failure | Current owner evidence | X | Cancelled | Cancelled | No | RecoveryRequired/StorageUncertain | Safe completion of accepted work only; no retry/rollback | V16 |
| D / others | Rearm(i,version) | In D exact token and healthy validated owner; otherwise refuse | D→Eval if valid; others unchanged | Invalidate old, new only Eval | Never reset deadline; W if future | Only if Eval permits | Rearmed or RearmRejected | No repair; G only if admitted | V17 |
| Any | Waiter cancel | Owner ordering determines before/after request admission | Scheduler unchanged unless subsequent actual G terminal | Retain automatic intent | Unchanged | Not because of cancel | CallerNotAdmitted or unknown; separate owner terminal | No new action; accepted work remains owned | V18 |
| N/P/W/R/D | Shutdown | Atomic admission stop; drain any R | X, then stopped after join | Cancelled | Cancel/token invalidate | No | Stopping/Stopped or recovery required | Already accepted G I/O only; no cleanup | V19 |
| X/stopped | Explicit restart | Prior instance joined; valid CURRENT recovery | Fresh incarnation/BootReady; refuse invalid startup | Discard old jobs | Discard old tokens; new boot deadline | Not before fresh deadline | RecoveryReady or StartupRefused | Already-authorized recovery only; no job resume | V20 |
| Any | Old incarnation/wake token/basis/terminal ID | Not current, or wake outside W | Unchanged | Unchanged | No new timer | No | StaleIgnored | None | V21 |
| R | Concurrent completion and new event | Total owner order; exact terminal ID once | First R with pending then Eval; or Eval then new-event Eval | Always <=1, fresh relative to new b | None R; at most one afterwards | Never two; none before terminal cooldown | Ordered trace, unique terminal result | Accepted G only; no double effect | V22 |
| Initial W | Expiry without new events | Valid due token, freshly sampled guards | R/N/P/D/X under Eval | Consume/invalidate/retain according to state | Consumed once | Only if valid/eligible | Single reevaluation outcome | Admitted G only, if any | V23 |
| After success / N | Evaluation without new LastApplied | A=b even with large old WALs | N | None | None | No | NoNewAppliedProgress | None | V24 |

Ordered exceptions make the table total: X absorbs everything except drain/actual result and explicit restart after join; D absorbs evaluation/role/measurement events without Rearm, except shutdown/fatality; R admits no new attempt. Threshold becoming false in R removes pending only, not the attempt. Early wakeup neither consumes the valid wait nor admits; stale wakeup is V21. Duplicate terminal never updates deadline twice. Unknown event is ignored, never “retry when appropriate”.

### Eight-decision revision register

Each full original recommendation remains in the initial L register, before the explicitly marked L.2 addition. Literal fragments below identify the original text; no original threshold/alternative is removed. Every addition, including points 4/6/7, is PROPOSED / PENDING APPROVAL.

| Decision | Identifying original text | Addition and rationale | Implications / risk and tests | Dependencies | State |
|---|---|---|---|---|---|
| 1 Measurement and comparison | “physical length of the selected owned WAL only” | Unchanged formula; invalidate pending when A=b; exclude old WALs | No attempt on same published history; V02,V03,V24; L1–L4,L8,L9,L15 cases | 6,7,8 | PROPOSED / PENDING APPROVAL |
| 2 Evaluation and request | “At most one coalesced volatile intent, always revalidated at admission” | Closed event list, ordered Eval, N/P/W/R/D/X and one-shot timer resolve gap 1 | Bounded pending/stale-token rejection; no assumed space notification; V01–V14,V21–V24 | 1,3–8 | PROPOSED / PENDING APPROVAL |
| 3 Role and safety | “New attempts only on a healthy leader or follower in the explicit v2 path” | Unchanged guards; explicit EligibilityChanged and incoming refusal in R | New election does not revoke committed history; V06,V10,V11; reuse G/F safety tests | 1,2,7 | PROPOSED / PENDING APPROVAL |
| 4 Interval | “from completion of every admitted attempt” | Actual owner termination, BootReady and token; pre-refusal/Rearm do not shift notBefore | Unchanged risk of cap during waiting; V04–V06,V09,V15,V17,V23 | 2,5,6,7 | PROPOSED / PENDING APPROVAL |
| 5 Failure and retry | “A failed admitted attempt disarms further admission until explicit test-supervisor rearm and expired cooldown” | A–H classes; Evaluate distinct from tokenized Rearm; quota→P, validation→D/X, failure→D/X, uncertain→X resolve gap 2 | No automatic retry/false unknown classification; V12–V20; persistent unavailability has no liveness guarantee | 2,4,6,7,8 | PROPOSED / PENDING APPROVAL |
| 6 Restart and identity | “Stable identity `(incarnation, ordinal)` assigned at admission” | Separate wake token, fresh incarnation/BootReady, old results/rearms ignored | No persistent timestamp/job; V01,V20,V21,V23 | 2,4,5,7 | PROPOSED / PENDING APPROVAL |
| 7 Serialization and success | “Complete only after synchronized CURRENT, reopened writer and consistent core” | Common slot; consume intent on admission; unique joined terminal; no timer R | Waiter cancellation is not terminal; V07–V09,V15–V19,V22 | 1–6,8 | PROPOSED / PENDING APPROVAL |
| 8 Activation, quotas and test values | “refuse before effects if it cannot fit, without unlink” | Fresh read-only quota on Evaluate; no required reliable notification; no new configuration | Retained generations/caps may block work; V12–V14,V17; unchanged ordinary path | 1–7 | PROPOSED / PENDING APPROVAL |

“L1–L16” means only the sixteen local cases in report L, not new phases/official IDs. Preserved mapping: L1→V02; L2/L3→V03/V05; L4→V14; L5→V06/V10/V11; L6→V08; L7→V07; L8→V03/V09/V22; L9→V24; L10→V09; L11→V15/V16; L12→V17; L13→V19; L14→V20/V21/V23; L15→V09/V10 with capture oracle; L16→V04/V08/V12/V22. No original requirement removed.

### Future matrix and checkable invariants — no L.2 test executed

Every V requires manual clock, controlled events/barriers, incarnation and transition trace. V04/V05 exercise 29,999/30,000 ms and exact deadline without duplicate events moving it; V06 stays ineligible beyond expiry, has no repeated timer and covers false threshold; V13 external space availability without an event must stay P until Evaluate. V17 also checks early rearm, old token, unchanged cooldown and Rearm refusal in P/X. V18 separates pre/post-admission cancellation and still-owned I/O. V21 includes cancelled timer from the same incarnation, early clock and old terminals. V22 explores both completion/event orders.

Safety oracles beyond counts: one slot/attempt, no speculative apply, capture at actual S with KV/sessions of the same prefix; `b<=A<=W<=L<=C<=N` before drain and `A=W=L=S` at capture; intact G final hard state/suffix, no invented match/next, no double effect, no CURRENT fallback, retained WALs and GC never invoked. Reuse G/B/M02, not a second snapshot implementation. Completed only after writer/core validation; post-publication error remains recoverable through CURRENT without undoing publication.

Bounded liveness: with fairly scheduled owner, finite events and terminating I/O, eligible pending with sufficient quota is admitted on the first relevant event/Evaluate, or its single wakeup when cooldown alone blocked it. No promise when quota changes without event/supervisor, writer is uncertain, role stays ineligible or a syscall never returns. No self-generated work after blocked wakeup; at most one pending, timer and attempt/worker. Infinite external input or repeated manual rearms are not an autonomous loop and prove no sustainable maintenance. Coalescing does not promise one compaction per event.

### Separate T-016 and L.2 documentation checks

Snapshot/namespace residue remains **OPEN/PARTIAL**, independent of trigger approval. Specify/review admitted images and durable dependencies in ProcessCrash/SystemCrashModel, then an isolated adapter reusing codec, publisher and CURRENT recovery. Missing cutpoints are snapshot.sync, generation.rename, current.rename, directory.sync and cleanup, beyond M12 WAL/commit. Never add “everything lost”/“everything survives” assumptions to make the model pass. Later implementation needs an explicit model contract, isolated authorization, reproducible manifests and committed-history oracle; trigger implementation is not its prerequisite. Trigger→publication cycle is a later combined test. No actual OS/power-loss crash authorized or demonstrated.

L.2 performed reading/semantic review, link/anchor, table, IT/EN parity, ID and scope-diff checks only. L-section PASS results are historical: no Go regression, compaction, deletion, new V/L test or T-016 model executed in L.2. Only the two compaction-trigger documents changed; code/core/fixtures/ADRs/roadmap and gap matrix unchanged; no new L.1 document needed.

**L.2 outcome: TRIGGER PROPOSAL READY FOR HUMAN APPROVAL.** Both gaps closed in the proposal; no remaining DECISION GAP within the defined test scope, no ACCEPTED rule changed. Eight decisions still PROPOSED / PENDING APPROVAL; implementation conditional on approval/resulting authorization. M13 PARTIALLY COMPLETED; C-01 conformance confirmed, C-02/C-03 CONDITIONALLY READY, full T-015/T-016/T-026 OPEN/PARTIAL. Runtime GC inactive; M14 not started. Additional budget €0, no Git commit.

## Decision 8 operational extension — 5 December 2026

**OP-M13-01 ACCEPTED**, explicit FINAL OPERATIONAL CLOSURE mandate: supported managed v2 reuses L.2 without changing thresholds/states/transitions/cooldown/Evaluate-Rearm/quotas/serialization. Activation extends beyond harness only to roots created/registered by new leased/fenced OP-M13-02 lifecycle. Reduced values/faults/synthetic clocks remain test-only; CLI defaults6MiB/2000/30000ms. Compaction remains nondestructive, no runtime GC. [Evidence/usage](milestone-m13-operational-closure.md). Previous L/L.2 sections remain historical records.

K's at-most-three-generations/root scope is retained as managed admission capacity: fourth publication refused before effects across compaction/InstallSnapshot/publisher. Limit selects no files for deletion and does not change H.1; absent qualified G remains conservative refusal, not progress guarantee under quota.
