# Implementation roadmap

[Index](README.md) · [Italiano](../it/implementation-roadmap.md)

**Updated: 8 December 2026 — M01–M16 completed within documented scopes.**

## Capacity and dependencies

Indicative 24-week (~6-month) plan, 6–8 hours/week for one part-time student, providing 144–192 available hours, which is not a validated estimate of required effort; this is an uncertain estimate, not a commitment. Four months requires more hours or cutting optional goals, never removing correctness gates. Recover delays by dropping optimizations first, then extending the calendar. No completion date is guaranteed.

M01 is **COMPLETED** as of 19 November 2026 after explicit authorization: [report and evidence](milestone-m01.md). M02 is **COMPLETED**: [report and evidence](milestone-m02.md). M03 is **COMPLETED** within the local storage scope: [WAL/recovery report](milestone-m03.md). M04 is **COMPLETED**: [RPC/configuration report](milestone-m04.md). M05 is **COMPLETED**: [leader election report](milestone-m05.md). M06 is **COMPLETED**: [replication report](milestone-m06.md). M07 is **COMPLETED**: [commit/application report](milestone-m07.md). M08 is **COMPLETED**: [API subset and evidence](milestone-m08.md). M09 is **COMPLETED**: [process recovery/MVP evidence](milestone-m09.md). M10 is **COMPLETED**: [logged GET and evidence](milestone-m10.md). M11 is **COMPLETED** in the explicit v2 session profile: [CAS/dedup evidence](milestone-m11.md). M12 is **COMPLETED**: [fault/replay and diagnostics](milestone-m12.md). M13 is **COMPLETED** within managed v2/offline OP-M13-01/02 scope: [operational acceptance](milestone-m13-operational-closure.md). M14 is **COMPLETED**: [final acceptance](milestone-m14-final-acceptance.md). M15 is **COMPLETED**: [measurements/resources](milestone-m15-acceptance.md). M16 is **COMPLETED**: [demo and delivery](milestone-m16-acceptance.md). Design activities in the table mean reviewing the corresponding contract before writing its module; deliverable means a future artifact.

| ID / objective | Prerequisites | Weeks | Design, implementation and deliverable | Tests / completion | Risk | Complexity |
|---|---|---|---|---|---|---|
| M01 — KV state machine (**COMPLETED**) | — | 1–2 | Map, semantics and fixtures; operation/quota table. | T-008/T-009 within the phase subset defined below; evidence saved. | ambiguous semantics | Low |
| M02 — Ownership and concurrency (**COMPLETED**) | M01 | 3 | Events, applier and backpressure; ownership contract. | T-008/T-018 within the phase subset defined below; evidence saved. | data races | Medium |
| M03 — Local persistence (**COMPLETED**) | M01 | 4–5 | Frames, hard state and lock; binary specification and cutpoints. | T-013 within the phase subset defined below; evidence saved. | macOS Sync | High |
| M04 — RPC and configuration (**COMPLETED**) | M02,M03 | 6 | Envelope and validation; canonical configuration fixtures. | T-001/T-002/T-003/T-029 within the phase subset defined below; evidence saved. | parsing and identity | Medium |
| M05 — Leader election (**COMPLETED**) | M03,M04 | 7–8 | Timers and persistent votes; election simulator. | T-004/T-005 within the phase subset defined below; evidence saved. | incorrect timer resets | High |
| M06 — Log replication (**COMPLETED**) | M05 | 9 | AppendEntries and conflicts; divergent-log traces. | T-006 within the phase subset defined below; evidence saved. | incorrect truncation | High |
| M07 — Distributed commit (**COMPLETED**) | M06 | 10 | Current-term rule and apply; commit traces. | T-007/T-008 within the phase subset defined below; evidence saved. | old-term commit | High |
| M08 — API and test client (**COMPLETED**) | M07 | 11 | PUT/DELETE, deadlines, derive OpenAPI; HTTP fixtures. | T-009/T-012 within the phase subset defined below; evidence saved. | unstable contract | Medium |
| M09 — Crash recovery / internal MVP (**COMPLETED**) | M08,M03 | 12–13 | Committed replay and restart; limited MVP report. | T-014/T-018/T-023 within the phase subset defined below; evidence saved. | speculative replay | High |
| M10 — Linearizable GET (**COMPLETED**) | M09 | 14 | Logged read barrier; stale-leader history. | T-019 within the phase subset defined below; evidence saved. | reading outside its slot | High |
| M11 — CAS and deduplication (**COMPLETED**) | M10 | 15–16 | CAS and persisted sessions; retry matrix. | T-010/T-011/T-012 within the phase subset defined below; evidence saved. | ABA and sessions | High |
| M12 — Fault injection and observability (**COMPLETED**) | M11 | 17–18 | Scenarios and replay, logs/metrics; reproducible manifest. | T-017/T-020/T-028 within the phase subset defined below; evidence saved. | nondeterminism | High |
| M13 — Snapshots and compaction (**COMPLETED**) | M12 | 19–20 | Atomic generations and install; snapshot crash fixtures. | T-015/T-016/T-026 within the phase subset defined below; evidence saved. | peak space and lost dedup | High |
| M14 — Property verification (**COMPLETED**) | M13 | 21–22 | Independent checker and safety suite; AC report. | T-021/T-022/T-024/T-030/T-031 within the phase subset defined below; evidence saved. | incomplete checker | High |
| M15 — Bounded measurements (**COMPLETED**) | M14 | 23 | Latency/resource baseline; sample and limitations report. | T-025/T-026 within the phase subset defined below; evidence saved. | premature optimization | Medium |
| M16 — Demo and delivery (**COMPLETED**) | M15 | 24 | Experiments, bilingual review and portfolio; evidence package. | T-027/T-032 within the phase subset defined below; evidence saved. | claims beyond evidence | Medium |

## Gates

M09 is the first internal MVP: three nodes, PUT/DELETE, durable replication and recovery; do not yet advertise linearizable GET, CAS, safe retries or compactable storage. Unit tests may already design these semantics without exposing them. M10–M11 close the final client contract. M13 is necessary for the complete first version with bounded storage; M14 is the correctness gate, M15–M16 the evaluation gate.

For every milestone: (1) review the specification and open questions, (2) implement only ready dependencies, (3) run associated tests and relevant regressions, (4) record evidence and residual risks, (5) update both languages. T-027 applies at every milestone; T-021 grows from the first core tests rather than starting only at the end. Do not defer all verification to month six.

If M03 does not validate sync/locking, block every durability claim; incomplete M05 blocks replication; incomplete M07 blocks successful API responses; incomplete M13 blocks snapshot claims. No benchmark precedes the safety gate. Advanced features require new estimates rather than silently entering the schedule.

## Test subsets and gates without circular dependencies

| Milestone | Allowed subset completion | Full criteria still open |
|---|---|---|
| M01 | T-008/T-009 on the local sequential model and fixtures, including quotas and CAS semantics; no networking. | Distributed AC-008 at M07; complete API AC-009 at M10. |
| M02 | No duplicate scheduling, saturated queue, workers closed in the harness; define fake clock/transport/storage here. | Server shutdown AC-018 at M09; full replay AC-028 at M12. |
| M08 | PUT/DELETE HTTP, unknown/not_admitted classification, subset OpenAPI. | GET AC-009 at M10; dedup/failover AC-012 at M11. |
| M09 | Recovery/durability through controlled model/applier inspection; no client GET needed by the test. | End-to-end AC-023 with GET after M10; snapshots at M13. |
| M13 | Deterministic quotas, storage peak, installation and compaction. | RAM/CPU and report part of AC-026 at M15. |
| M14 | Safety/linearizability/security suite and offline integration, before the final presentation. | Performance report at M15, presentable demo and final inventory at M16. |

Other gates require their full tests once all dependencies exist. Passing a subset neither closes the full AC nor authorizes an unavailable feature. M14 closes correctness ACs; M15–M16 close measurement/delivery ACs. T-031 uses an independent offline integration procedure at M14 without depending on completion of the M16 demo. The matrix identifies the final requirement gate; the roadmap may introduce fixtures/subsets earlier.

M12 completes fault injection rather than starting its foundations: introduce fake clock/scheduler at M02, storage cutpoints at M03 and election oracles at M05. Reforecast after M03; 4–6 months is a desired horizon, prioritizing the internal MVP. Snapshots and the checker may need more time without introducing expenses or weakening correctness.

## Pre-M03 readiness after M02 review

[Review dated 19 November 2026](pre-m03-review.md): CONDITIONALLY READY. C-01 storage schema/fixtures resolved; C-02 platform-source review complete, implementation validation still open. A future M03 assignment may start only format conformance and isolated local adapter tests under the [finite resource plan](macos-storage-contract.md). Require primitive/lock/error/visibility evidence before integrating a storage writer/publication path. Failed or unsupported barriers block that path and require ADR revision; no silent downgrade. T-013 remains the M03 acceptance gate; T-023 M09 durability and M13 snapshot tests remain open. At that pre-M03 review M03 was Not started; no benchmark, cluster or durable-success claim is authorized by this design review.

## Preliminary M03 outcome

[Local evidence](milestone-m03-preliminary.md): GATE C-02 VERIFIED for the tested Darwin/APFS primitives; M03 PARTIALLY COMPLETED. Stateless frame/manifest/entry-digest conformance and isolated locking/barrier/publication tests pass. No full WAL writer/recovery engine implemented. A new assignment may authorize the remaining bounded WAL/hard-state/bootstrap and T-013 work; later milestones and full durability acceptance remain blocked. Stop at this phase.

## Final local M03 outcome — 20 November 2026

[M03 COMPLETED](milestone-m03.md): framed WAL, persistent hard-state/log/commit validation, streaming recovery, explicit bootstrap, authoritative CURRENT, quota/reserve enforcement and fault/process evidence. C-01/C-02 preserved. Recovery exposes log state only; it neither applies commands nor establishes consensus. M09 server/durability and M13 snapshot/compaction gates remain open. At the M03 handoff, M04 storage prerequisites were ready for review, while M04 was Not started and required a new assignment; prior partial-status entries are historical.

## M04 final local outcome — 20 November 2026

[M04 COMPLETED](milestone-m04.md): immutable static configuration/hash fixtures, strict RPC envelopes/three schemas, bounded loopback HTTP transport and storage-before-listener lifecycle. T-001/T-002/T-003/T-029 pass within the M04 phase boundary. M03 tail-sequence integrity regression fixed; C-01 configuration/protocol fixtures fulfilled, C-02 local limits preserved. No Raft election, replication or snapshot installation. At the M04 handoff M05 was NOT STARTED; the next assignment reviewed and consumed these interfaces.

## Final M05 outcome — 20 November 2026

[M05 COMPLETED](milestone-m05.md): deterministic follower/candidate/leader elections, synchronized term/vote, local election noop, empty heartbeats, bounded service/node integration. T-004: 20 saved seeds replayed twice with split vote and crash after vote Sync; independent vote/quorum/leader oracle passes. T-005: 100 fault-free heartbeat rounds without spurious elections. M01–M04 regressions and targeted race pass; C-01/C-02 limits retained, C-03 later gates unchanged. No replication/commit/apply or M06 implementation. M06 NOT STARTED.

## Historical M06 preliminary scope gate

[Preliminary report](milestone-m06.md): M05 regression and targeted resource-release tests passed. At the preliminary handoff M06 implementation remained NOT STARTED pending the clarification explicitly required by section 3 of the new assignment: M06 is replication/T-006, M07 is distributed commit/apply/T-007/T-008. No roadmap reassignment or later implementation. The block concerns scope, not a detected M05 correctness defect.

## M06 final outcome — 20 November 2026

[M06 COMPLETED](milestone-m06.md): scope clarification RESOLVED by confirming the unchanged roadmap. AppendEntries entry replication, first-conflict suffix reconciliation, synchronized WAL effects and bounded correlated nextIndex/matchIndex pass FR-006/AC-006/T-006. Five replayed replication seeds, WAL cutpoints, follower restart/loopback and previous regressions/race pass. Known commit checkpoints are preserved and frozen. M07 commit/current-term rule/apply are NOT STARTED.

## M07 final outcome — 20 November 2026

[M07 COMPLETED](milestone-m07.md): current-term quorum commit with synchronized M03 checkpoint, verified-prefix follower propagation, unchanged M02 worker plus noop/mutation adapter, separate scheduled/completed cursors and fresh committed-prefix replay. T-007/T-008 and the M07 C-03 backlog obligation pass; old-term-majority counterexample, 5→7 blocked apply, committed ghost/three models, checkpoint cuts and real failover/CAS have evidence. M08 NOT STARTED. M09 retains complete server/process recovery/MVP; this phase implements only the fresh-machine library reconstruction required for committed application.

## M08 final outcome — 21 November 2026

[M08 COMPLETED](milestone-m08.md): PUT/DELETE HTTP, bounded admission, deadlines with proven not_admitted versus unknown, exact applied-result/leadership authorization, single-attempt test client and checked OpenAPI 3.1/HTTP fixtures. M07 review/regression found no blocking defect. Only the official T-009/T-012 subset is closed; GET remains M10, sessions/CAS M11. C-01 subset fulfilled, later gates unchanged. M09 NOT STARTED; no CLI/process-recovery MVP, measurements or Git commit.

## M09 final outcome — 22 November 2026

[M09 COMPLETED](milestone-m09.md): executable three-process PUT/DELETE MVP, explicit bootstrap/restart, signal/terminal lifecycle, real follower/leader/all-process crash recovery and committed-only reconstruction. FR-014/AC-014/T-014 and FR-018/AC-018/T-018 pass, plus the NFR-003/AC-023/T-023 roadmap subset. M08 review found no blocker; canonical/HTTP formats unchanged. GET-based full durability evidence remains after M10, snapshot gates M13. M10 NOT STARTED; no GET, CAS, deduplication or ReadIndex.

## M10 final outcome — 22 November 2026

[M10 COMPLETED](milestone-m10.md): current-term logged GET, exact-slot result capture through unchanged M02, existing durable quorum/checkpoint and owner completion fence, strict HTTP/Client.Get and extended OpenAPI/GET fixtures. FR-019/AC-019/T-019 and GET FR-009/AC-009/T-009 pass with seeded stale-leader/committed-ghost histories, gated application, independent small-history counterexample checking and real failover/minority/process-restart GETs. M09 review found no blocker; original formats/fixtures preserved. M11 NOT STARTED: CAS HTTP and replicated sessions/dedup remain there. General checker/snapshot/measurement gates unchanged.

## M11 final outcome — 22 November 2026

[M11 COMPLETED](milestone-m11.md): atomic CAS HTTP and M02-owned bounded sessions, deterministic committed-prefix replay, original-result retry through a fresh quorum/fence, tested lost response/failover/concurrency/all-process recovery. FR-010/AC-010/T-010, FR-011/AC-011/T-011 and FR-012/AC-012/T-012 pass. Explicit v2 configuration/identity/application header preserves historical v1 meaning; new directories required, no migration. Original fixtures and M10 GET remain valid. M10 review found no blocker. C-03 later snapshot/checker gates remain open. M12 NOT STARTED; only its preliminary input readiness was reviewed.

## M12 final outcome — 22 November 2026

[M12 COMPLETED](milestone-m12.md): explicit simulator with actual core/M02, versioned scenario/manifest and replay without fresh choices plus first-divergence detection, separate crash models and bounded network/storage faults; redacted JSON logs, local metrics and optional rotation separate from data. FR-017/AC-017/T-017, FR-020/AC-020/T-020 and NFR-008/AC-028/T-028 satisfied. M11 review confirms sessions/CAS/v2; progress-publication-before-notification window corrected without algorithm or fixture changes. M13 NOT STARTED: snapshot/session handoff, generations and installation require the next gate; M14 checker and M15 measurements unchanged.

## Pre-M13 readiness — 22 November 2026

[M12 review and snapshot gates](pre-m13-review.md): CONDITIONALLY READY. C-01/OQ-05 RESOLVED in design; existing C-02/OQ-01 contract/primitives confirmed, new generation path CONDITIONALLY READY; C-03 snapshot CONDITIONALLY READY, T-015/T-016/T-026 still NOT RUN. Two M12 metrics/replay bugs reproduced/fixed; progress-publication order retained. A future assignment may start codec/vectors, in-memory capture and isolated barrier checks; active writer/compaction/install/stateful-recovery integration requires the listed evidence. This review neither starts M13 nor closes its tests. M13 and M14 NOT STARTED.

## M13 Phase A — 22 November 2026

[Report](milestone-m13-preliminary.md): PRELIMINARY PHASE COMPLETED; codec, atomic capture and isolated restore verified. M13 PARTIALLY COMPLETED. C-01/OQ-05 isolated conformance verified; C-02/OQ-01 new generations and C-03 CONDITIONALLY READY. T-015/T-016/T-026 open. Runtime snapshot/compaction/install/recovery require a new assignment and their respective evidence; M14 NOT STARTED.

## M13 Phase B — 23 November 2026

The [Phase B](milestone-m13-persistence.md) adds isolated evidence for writing/rereading, CURRENT, retained generations, fresh recovery without suffix replay, 16 cutpoints and two process exits before/after rename. T-015/AC-015/FR-015: persistence and dedup, not transfer/installation. T-016/AC-016/FR-016: isolated publication, not cleanup/compaction/live switch. T-026/AC-026/NFR-006: old+new+staging reservation and simulated quotas, not RSS/CPU report or runtime admission. C-01/OQ-05 RESOLVED; isolated C-02/OQ-01 VERIFIED but integration and C-03 CONDITIONALLY READY. M13 PARTIALLY COMPLETED, full criteria open, M14 not started.

## M13 Phase C — 23 November 2026

[Phase C](milestone-m13-runtime-recovery.md) is RUNTIME RECOVERY PHASE COMPLETED: RecoverCommitted restores S and applies only S+1..C through M02, then drains/closes the isolated worker before a fresh applier at C. WAL and snapshot validated under continuous LOCK. Startup is explicit through node.StartAPIWithSnapshotRecovery for v2; ordinary StartAPI/CLI retain the base-zero guard. No fallback on corrupt CURRENT/snapshot. KV/sessions, hard state and A=L=C verified with follower/leader/all-process crash/restarts. C-01/OQ-05 confirmed; recovery C-02/OQ-01 subset verified, overall C-02/C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open: compaction, cleanup and InstallSnapshot unimplemented. M13 PARTIALLY COMPLETED, M14 not started.

## M13 Phase D — 23 November 2026

[Phase D](milestone-m13-compaction-preliminary.md) is ISOLATED COMPACTION PHASE COMPLETED: approved base-S representation, candidate from actual isolated apply and field-by-field proof against full replay. Publication/recovery reuse B/C in test directories; sources and previous generations retained, no WAL repair in D proofs. PrepareCompaction is memory-only; private orchestration has no runtime callers. StartAPIWithSnapshotRecovery unchanged. C-01/OQ-05 confirmed, isolated C-02/OQ-01 evidence added; overall C-02/C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016, T-026/AC-026/NFR-006 open. InstallSnapshot, live compaction, GC and prefix deletion unimplemented; M13 PARTIALLY COMPLETED, M14 not started.

## M13 Phase E — 23 November 2026

[Phase E](milestone-m13-installsnapshot-preliminary.md) is **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: dormant receiver/controller, existing M04 chunks, real M05 term/vote persistence, coherent local suffix, B publication under continuous LOCK, fresh KV/sessions and apply epoch, correlated final ACK and deterministic suffix catch-up verified in isolation. No ordinary node/service/server/transport integration. C-01/OQ-05 confirmed; isolated C-02/OQ-01 and C-03 evidence added, overall both CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. Runtime InstallSnapshot, live compaction, GC and prefix deletion remain unactivated; M13 PARTIALLY COMPLETED, M14 not started.

The full official definitions remain unchanged: T-015 requires far-behind follower installation with chunk retries/term change; T-016 publication **and cleanup** cutpoints; T-026 dataset/queue/disk quota errors with RSS, CPU and peak-space evidence. E adds isolated transfer/epoch/suffix/dedup and persistence/handoff faults to A–D evidence. Remaining: ordinary RPC/replication integration, live compaction/deletion/GC, runtime quota interactions and measured resource report. Compacted logical state enables transfer; GC is not needed for isolated receipt, but cleanup must exist before its safety criterion can pass. Detailed matrix and real results are in the E report.

## M13 Phase F — 29 November 2026

[Phase F](milestone-m13-installsnapshot-runtime.md) is **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Only node.StartAPIWithInstallSnapshot(v2) enables RPC installation/fallback on prepared directories; ordinary startup/CLI and Phase C recovery remain unchanged. Actual temporary three-node RPC catch-up, lost final ACK, pending-RPC failover, single-child crash/restart, session retries and concurrent worker/lifecycle handoff are verified. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. M13 PARTIALLY COMPLETED; M14 not started. No live compaction, WAL prefix deletion or GC; all generations retained.

Official objectives remain: T-015 far-behind installation with chunk retries/term change; T-016 every publication/cleanup cutpoint; T-026 deterministic dataset/queue/disk refusal plus RSS/CPU/peak-space evidence. F adds controlled RPC, concurrent handoff, real process recovery and original CAS/fresh GET continuation to A–E evidence. Broader combined runtime faults, live compaction/deletion/cleanup and full resource evidence remain open. GC is unnecessary to transfer a prepared image, but its own cleanup safety cannot pass before implementation. The phase report distinguishes real network tests from isolated fault regressions.

## M13 Phase G — 29 November 2026

[Phase G](milestone-m13-live-switch.md) is **CONTROLLED LIVE SWITCH PHASE COMPLETED** in private temporary test directories only. Explicit StartAPIWithLiveSwitchForTesting plus SwitchGenerationForTesting captures actual S, prepares detached rows while events continue, then publishes the final current hard state and full S+1..N suffix under continuous ownership. Live maps/worker/cursors/epoch are preserved, not restored to S. All generations remain retained. Defaults, automatic triggers, prefix deletion and GC stay disabled. C-01/OQ-05 confirmed; C-02/OQ-01 and C-03 overall CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

Official objectives unchanged: T-015 lagging follower/chunk retries/term change; T-016 every publication AND cleanup cutpoint; T-026 quota errors plus RSS/CPU/peak space. A–F evidence is extended with live final-barrier metadata/suffix, non-rewound maps, pinned transfer, all-node restart and process-fault comparisons. Full criteria remain open for combined acceptance, deletion/cleanup and resource reporting. The G report separates switch safety, replication safety and unverified deletion safety, and provides the observable prerequisites/test matrix for a future authorized GC phase without choosing a new retention rule.

## M13 Phase H — 29 November 2026

[Phase H](milestone-m13-gc-preliminary.md) is **BLOCKED at execution; the authorized read-only planner is implemented and verified**. G and ADR-005/ADR-010 still require an approved retention/eligibility policy; this assignment forbids inventing it. InspectGC/RevalidateGC inventory dependencies, protect declared references and detect stale/corrupt/unsafe observations, but AuthorizedDeletes is always empty. No executor, actual WAL removal, GC runtime or trigger. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

Official T-015 still requires far-behind installation with chunk retries/term change; T-016 every publication/cleanup cutpoint; T-026 quota errors plus RSS/CPU/peak-space evidence. H adds bounded deterministic planning, declared dependency protection and stale-observation tests to A–G evidence. Cleanup/deletion/partial-GC recovery and runtime pin coordination are NOT RUN; no full criterion closes. First next prerequisite is an approved retention/eligibility and ownership protocol, not a green planner test or a new numerical rule inferred from disk pressure.


## M13 Phase K — Offline GC in the test harness, 30 November 2026

The [K report](milestone-m13-offline-gc-integration.md) records the seven J approvals and the test-only adapter: three owned nodes fully stopped, three existing LOCKs retained, preview and explicit H.1 execution on one target G. Gate 1 without unlink passed before Gate 2; complete/partial cleanup, A/B diagnosis, majority restart, original CAS outcomes and lagging follower with lost ACK/term change checked. Final results and commands are in the report. H.1 unchanged; I proposals remain PROPOSED. M13 **PARTIALLY COMPLETED**, C-01 confirmed, C-02/C-03 **CONDITIONALLY READY**, full T-015/T-016/T-026 **OPEN**. Written compaction trigger, full original acceptance, operational startup and resources remain separate; no runtime GC/CLI, real-root adoption, B fallback or persistent fence authorized. M14 not started; additional budget €0, no commit.


## M13 Phase L — Audit complete, trigger approval required, 30 November 2026

The [L gap matrix](milestone-m13-completion-gap-matrix.md) reconstructs original requirements/tests, A–K evidence and minimal sequence: decisions, controlled implementation, acceptance/faults, quotas/peak, gates and separate operational activation. The [trigger proposal](milestone-m13-compaction-trigger.md) retains 6 MiB physical WAL or 2,000 entries, applied progress, one compaction and >=30 s; measurement/events/roles/interval/retry/restart need eight PROPOSED decisions, without activation. No code changed. A concrete T-016 gap also remains: M12 lacks the abstract snapshot/namespace model, separate from verified process-crash tests. A–K regressions, targeted race, vet, ARM64 build and fixtures PASS; these are not new-trigger tests. Phase L **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED**; M13 **PARTIALLY COMPLETED**, C-01 confirmed, C-02/C-03 **CONDITIONALLY READY**, full T-015/T-016/T-026 **OPEN**. No new runtime-GC/CLI requirement; ordinary startup, H.1/J ACCEPTED and I PROPOSED unchanged. M14 not started, complete measurements remain M15, budget €0, no L commit.

## M13 — Final operational closure, 5 December 2026

**M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED.** [Report/commands/evidence](milestone-m13-operational-closure.md): managed v2 bootstrap/recovery/L.2 C/F/G trigger/InstallSnapshot/nonzero-base failover-restart, offline H.1/J with provenance/locks/persistent fencing/supervisor crash/explicit resolution verified. T-015/T-016 and M13 T-026 subset satisfied within stated limits; full resource/report T-026 remains M15, general C-03/checker M14. M14/M15 not started. No runtime GC/arbitrary adoption/migration/fallback/new physical guarantee. Earlier dated partial outcomes are historical records, not current state.

## M14 Phase A — 5 December 2026

**M14 FIRST INCREMENT COMPLETED**, overall milestone **PARTIALLY COMPLETED**. [Independent checker and evidence](milestone-m14-initial-increment.md): observational NFR-001/AC-021/T-021 subset, retained committed ghost in the checker, absolute indices, diagnostic counterexamples and unchanged M12 replay. INV-06, KV/dedup and unproven snapshot prefixes remain INCONCLUSIVE. C-03 CONDITIONALLY READY; full T-021 and T-022/T-024/T-030/T-031 open. M13 COMPLETED retained; M15 not started, cost €0, no commit.

## M14 — Final acceptance, 8 December 2026

**M14 COMPLETED — ACCEPTANCE VERIFIED**. The [final report](milestone-m14-final-acceptance.md) closes both remainders: independent complete committed-history comparison in actual leaders through compaction/InstallSnapshot/failover/recovery and managed correlation between persistence, CURRENT publication, writer, final ack, Raft progress, apply and HTTP. NFR-001/AC-021/T-021, T-022/T-024/T-030/T-031 verified within original scope, and C-03 within its gates; no general formal proof or new physical guarantee. Complete suite and targeted race PASS; historical TIMEOUT90s retained. M13 remains COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED; M15 not started. Earlier M14 sections retain historical results. No agent commit; additional cost €0.

## M15 — Measurement acceptance, 8 December 2026

**M15 COMPLETED — ACCEPTANCE VERIFIED**. [Report and samples](milestone-m15-acceptance.md): NFR-005/AC-025/T-025 and NFR-006/AC-026/T-026 verified through nine actual managed windows, mean/p95/p99, CPU/RSS/heap/disk, original quota errors and separately measured compaction/InstallSnapshot/failover/recovery/offline-GC cycle. No arbitrary threshold or saturation capacity inferred from bounded offered load; sampled peaks and fencing-certificate cost explicit. Complete suite90.372s, targeted race, vet/build/fixtures/parity PASS. M13/M14 preserved; M16 not started. Production/ADRs/formats unchanged, no commit, cost €0.

## M16 — Demo and delivery acceptance, 8 December 2026

**M16 COMPLETED — ACCEPTANCE VERIFIED**. [Final package](milestone-m16-acceptance.md): local D-01–D-09 demonstration with external network denial PASS, replay and scoped independent classifications, bilingual review T-027 and dependency/license/cost inventory T-032. Final NFR-011/AC-031/T-031 presentation verified. Latest launcher completed in 14.475s; complete suite, targeted race, vet/build/fixtures and process census PASS within their scopes. Initial corrected wrapper race result and historical TIMEOUT retained. M13/M14/M15 preserved; no runtime GC or new physical guarantee. No commit, additional cost €0.
