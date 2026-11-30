# M13 Phase L — Compaction trigger contract

[Index](README.md) · [Italiano](../it/milestone-m13-compaction-trigger.md) · [Remaining-requirements matrix](milestone-m13-completion-gap-matrix.md)

30 November 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** **PROPOSED** decision document, not an ACCEPTED amendment. It provides a concrete proposal to resolve ambiguities in the existing contract; none of the new rules below is implemented or automatically approved by assignment L.

## Contract found and classification

Exact source: [storage-and-recovery, “Compaction and space”](storage-and-recovery.md#compaction-and-space), first paragraph (line 56 at baseline `7f1a1d6`):

> Trigger at 6 MiB physical WAL or 2,000 entries since the last snapshot, only if lastApplied advances; one active compaction, minimum 30 s interval.

The Italian section/line has the same meaning. [Pre-M13, “Publication, failures and quotas”](pre-m13-review.md) line 73 and the [J review](pre-m13-offline-gc-review.md) compatibility table line 25 confirm the values, without defining retry/restart semantics. MiB means 1,048,576 bytes: 6 MiB = 6,291,456 bytes. OR is explicit and must not become AND. The [v1/v2 schema](configuration.md) has no configurable threshold; defaults for a new field are not authorized.

**Classification B — described but underspecified trigger.** The numerical threshold exists. Counter definitions and evaluation points, interval semantics, eligible roles and retry/restart rules remain ambiguous. No unavoidable incompatibility with G was established, so this is not case C. L authorizes implementation conditionally on a sufficiently defined contract: the agent must not choose a policy and thereby declare case A.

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
| Evaluation and request: polling; events; one request per sample | Evaluate in the serial owner after durable WAL updates, apply completion, completed install/switch and wake-up of an already-due cooldown. No periodic compaction timer. At most one coalesced volatile intent, always revalidated at admission; invalid measurement yields error/no request, never invented zero | Events may coalesce; only one cancellable timer for a due wait and no unbounded queue. Test duplicate/event/cooldown schedules and idle inactivity |
| Role and safety: leader only; every role; leader/follower | New attempts only on a healthy leader or follower in the explicit v2 path; candidate, failure, shutdown, pending incoming reception bytes or occupied slot deny admission. Outgoing flights from an already-published immutable image continue under G, without new pins or GC fences. Role/term may change during preparation: use G fences and current final hard state, never cancel accepted storage effects solely because role changed | Local persistence is not commit proof. Test election, stale epoch, ACK/match/nextIndex and cancellation; depends on the first two decisions |
| Interval: start→start; completion→start; successes only | At least 30,000 monotonic ms **from completion of every admitted attempt**, successful or failed, to the next start. After explicit startup of a new instance wait 30,000 ms first. Tests use a manual clock rather than a real 30 s wait | More conservative; proposal admission may hit the cap before cooldown. Never bypass reserves/caps; test exact 29,999/30,000 ms boundaries and overflow |
| Failure and retry: immediate; automatic backoff; explicit rearm | Busy/cooldown/insufficient-progress non-admission retains at most one intent, without creating an attempt. A failed admitted attempt disarms further admission until explicit test-supervisor rearm and expired cooldown. Storage/Close/Sync/uncertain-effect errors use existing fail-closed behavior and require stop/authoritative recovery, not simple rearm | Compaction may stop after a transient failure; preferred over loops. Rearm cannot heal a poisoned writer or alter CURRENT; test pre/post-publication faults |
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
