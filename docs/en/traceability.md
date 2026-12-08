# Traceability matrix

[Index](README.md) · [Italiano](../it/traceability.md)

**Current reading — 8 December 2026:** M01–M16 are accepted within their documented scopes. [Final audit and complete requirement/evidence register](final-project-organization-review.md). Dated statements below record their original design/phase, not current implementation status. Use [managed v2 operation](milestone-m13-operational-closure.md) and [M16 demonstration](milestone-m16-acceptance.md) for current commands; original contracts and historical outcomes are preserved.

**Updated: 20 November 2026 — local M01/M02/M03 implemented and checked; distributed specifications remain design work.**

## Normative matrix

Each row has one primary criterion and test. Cross-cutting tests in [testing](testing-strategy.md) extend coverage. All rows are open.

| Requirement | Module | ADR | Milestone | Criterion | Test |
|---|---|---|---|---|---|
| [FR-001](requirements.md) | `config` | [ADR-001](adr/README.md) | [M04](implementation-roadmap.md) | [AC-001](acceptance-criteria.md) | [T-001](testing-strategy.md) |
| [FR-002](requirements.md) | `config` | [ADR-002](adr/README.md) | [M04](implementation-roadmap.md) | [AC-002](acceptance-criteria.md) | [T-002](testing-strategy.md) |
| [FR-003](requirements.md) | `transport` | [ADR-004](adr/README.md) | [M04](implementation-roadmap.md) | [AC-003](acceptance-criteria.md) | [T-003](testing-strategy.md) |
| [FR-004](requirements.md) | `raft` | [ADR-003](adr/README.md) | [M05](implementation-roadmap.md) | [AC-004](acceptance-criteria.md) | [T-004](testing-strategy.md) |
| [FR-005](requirements.md) | `raft` | [ADR-003](adr/README.md) | [M05](implementation-roadmap.md) | [AC-005](acceptance-criteria.md) | [T-005](testing-strategy.md) |
| [FR-006](requirements.md) | `raft-log` | [ADR-003](adr/README.md) | [M06](implementation-roadmap.md) | [AC-006](acceptance-criteria.md) | [T-006](testing-strategy.md) |
| [FR-007](requirements.md) | `raft` | [ADR-003](adr/README.md) | [M07](implementation-roadmap.md) | [AC-007](acceptance-criteria.md) | [T-007](testing-strategy.md) |
| [FR-008](requirements.md) | `state-machine` | [ADR-003](adr/README.md) | [M07](implementation-roadmap.md) | [AC-008](acceptance-criteria.md) | [T-008](testing-strategy.md) |
| [FR-009](requirements.md) | `api` | [ADR-004](adr/README.md) | [M10](implementation-roadmap.md) | [AC-009](acceptance-criteria.md) | [T-009](testing-strategy.md) |
| [FR-010](requirements.md) | `state-machine` | [ADR-006](adr/README.md) | [M11](implementation-roadmap.md) | [AC-010](acceptance-criteria.md) | [T-010](testing-strategy.md) |
| [FR-011](requirements.md) | `sessions` | [ADR-007](adr/README.md) | [M11](implementation-roadmap.md) | [AC-011](acceptance-criteria.md) | [T-011](testing-strategy.md) |
| [FR-012](requirements.md) | `api` | [ADR-007](adr/README.md) | [M11](implementation-roadmap.md) | [AC-012](acceptance-criteria.md) | [T-012](testing-strategy.md) |
| [FR-013](requirements.md) | `storage` | [ADR-005](adr/README.md) | [M03](implementation-roadmap.md) | [AC-013](acceptance-criteria.md) | [T-013](testing-strategy.md) |
| [FR-014](requirements.md) | `recovery` | [ADR-005](adr/README.md) | [M09](implementation-roadmap.md) | [AC-014](acceptance-criteria.md) | [T-014](testing-strategy.md) |
| [FR-015](requirements.md) | `snapshot` | [ADR-005](adr/README.md) | [M13](implementation-roadmap.md) | [AC-015](acceptance-criteria.md) | [T-015](testing-strategy.md) |
| [FR-016](requirements.md) | `snapshot` | [ADR-005](adr/README.md) | [M13](implementation-roadmap.md) | [AC-016](acceptance-criteria.md) | [T-016](testing-strategy.md) |
| [FR-017](requirements.md) | `metrics` | [ADR-008](adr/README.md) | [M12](implementation-roadmap.md) | [AC-017](acceptance-criteria.md) | [T-017](testing-strategy.md) |
| [FR-018](requirements.md) | `node` | [ADR-005](adr/README.md) | [M09](implementation-roadmap.md) | [AC-018](acceptance-criteria.md) | [T-018](testing-strategy.md) |
| [FR-019](requirements.md) | `raft/api` | [ADR-006](adr/README.md) | [M10](implementation-roadmap.md) | [AC-019](acceptance-criteria.md) | [T-019](testing-strategy.md) |
| [FR-020](requirements.md) | `faults` | [ADR-008](adr/README.md) | [M12](implementation-roadmap.md) | [AC-020](acceptance-criteria.md) | [T-020](testing-strategy.md) |
| [NFR-001](requirements.md) | `raft` | [ADR-003](adr/README.md) | [M14](implementation-roadmap.md) | [AC-021](acceptance-criteria.md) | [T-021](testing-strategy.md) |
| [NFR-002](requirements.md) | `api` | [ADR-006](adr/README.md) | [M14](implementation-roadmap.md) | [AC-022](acceptance-criteria.md) | [T-022](testing-strategy.md) |
| [NFR-003](requirements.md) | `storage` | [ADR-005](adr/README.md) | [M14](implementation-roadmap.md) | [AC-023](acceptance-criteria.md) | [T-023](testing-strategy.md) |
| [NFR-004](requirements.md) | `raft` | [ADR-002](adr/README.md) | [M14](implementation-roadmap.md) | [AC-024](acceptance-criteria.md) | [T-024](testing-strategy.md) |
| [NFR-005](requirements.md) | `metrics` | [ADR-004](adr/README.md) | [M15](implementation-roadmap.md) | [AC-025](acceptance-criteria.md) | [T-025](testing-strategy.md) |
| [NFR-006](requirements.md) | `node/storage` | [ADR-005](adr/README.md) | [M15](implementation-roadmap.md) | [AC-026](acceptance-criteria.md) | [T-026](testing-strategy.md) |
| [NFR-007](requirements.md) | `docs` | [ADR-009](adr/README.md) | [M16](implementation-roadmap.md) | [AC-027](acceptance-criteria.md) | [T-027](testing-strategy.md) |
| [NFR-008](requirements.md) | `faults` | [ADR-008](adr/README.md) | [M12](implementation-roadmap.md) | [AC-028](acceptance-criteria.md) | [T-028](testing-strategy.md) |
| [NFR-009](requirements.md) | `build` | [ADR-001](adr/README.md) | [M04](implementation-roadmap.md) | [AC-029](acceptance-criteria.md) | [T-029](testing-strategy.md) |
| [NFR-010](requirements.md) | `config/api` | [ADR-004](adr/README.md) | [M14](implementation-roadmap.md) | [AC-030](acceptance-criteria.md) | [T-030](testing-strategy.md) |
| [NFR-011](requirements.md) | `build` | [ADR-009](adr/README.md) | [M14](implementation-roadmap.md) | [AC-031](acceptance-criteria.md) | [T-031](testing-strategy.md) |
| [NFR-012](requirements.md) | `build` | [ADR-009](adr/README.md) | [M16](implementation-roadmap.md) | [AC-032](acceptance-criteria.md) | [T-032](testing-strategy.md) |

## Incremental coverage and audit

The matrix milestone is the final requirement gate; NFR-007 is checked at every change and closes with the M16 package. Mandatory [acceptance](acceptance-criteria.md) subcases belong to existing primary tests without artificially increasing the requirement count. The [audit](architecture-review.md) links findings, fixes and gates; an unexecuted test remains open.

## M01 subset progress

T-008/M01 and T-009/M01 are Passed for the local sequential core; see [tests, files and evidence](milestone-m01.md). FR-008/FR-009/FR-010 and NFR-006 have local-component evidence only: the matrix retains original final gates for consensus, API, concurrency and complete resources. M02 local evidence follows.

## M02 subset progress

M02 COMPLETED: T-008/M02 (ordered single ownership, no duplicate scheduling, bounded queue/backpressure) and T-018/M02 (worker shutdown/cancellation) Passed; T-028 fake foundations present. [Evidence and limitations](milestone-m02.md). FR-008/FR-018 and NFR-008 have local subset evidence only. The primary matrix still points to full AC-008 at M07, AC-018 at M09 and AC-028 at M12; none is closed early.

## Storage gate evidence before M03

C-01/OQ-05: [fixed schemas and static vectors](canonical-formats.md), design prerequisite resolved; future T-013/T-015/T-016 conformance still required. C-02/OQ-01: [documented candidate and missing evidence](macos-storage-contract.md), conditional choice, implementation validation open. [Review](pre-m03-review.md) links FR-013–FR-016 and NFR-003/NFR-006 to these decisions; original final matrix gates and all full ACs are retained.

## Subsequent preliminary M03 evidence

[Phase report](milestone-m03-preliminary.md): GATE C-02 VERIFIED for local primitives, M03 PARTIALLY COMPLETED. 7 storageformat tests/18 subcases and 13 storagefs test functions/16 subcases pass; targeted race and unchanged M01/M02 regressions pass. Codec scope is stateless frames/entries/digests/manifests; no WAL/replay engine or complete AC-013/AC-014/AC-023 closure. Full snapshot and later gates remain open. Earlier figures/statuses describe their historical phase.

## Local M03 closure

[Final evidence](milestone-m03.md): M03 COMPLETED; local T-013/storage AC-013 portion Passed. WAL has 17 top-level functions/25 subcases, 82.9% local statement coverage; M01/M02, codec/adapter regressions and targeted WAL/adapter/applier race checks pass. All 18 canonical recovery expectations covered at the appropriate byte/namespace boundary. Full FR-013 Raft-response integration, AC-014 server restart and AC-023 end-to-end remain dependent on later milestones; AC-015/AC-016 snapshot acceptance is M13. Coverage/race/process tests do not certify physical-fault resilience. No primary requirement/AC ID or final distributed gate removed.

## M04 implementation mapping

FR-001 → internal/node + wal identity/LOCK → AC-001/T-001. FR-002 → internal/config + configuration-v1.json + peer envelope → AC-002/T-002. FR-003 → internal/strictjson + peerprotocol + transport + peer-v1.json → AC-003/T-003. NFR-009 → native darwin/arm64 build and bounded suite → AC-029/T-029. [M04 evidence](milestone-m04.md) records results/limits; no later requirement is closed by these tests.

## M05 implementation mapping

FR-004 → internal/raft Core + M03 Append/Durable barrier → AC-004/T-004. FR-005 → injected Tick/Draw and empty AppendEntries + Service/transport → AC-005/T-005. INV-01/INV-05/INV-06 election evidence → independent persistent vote/quorum/leader oracle; NFR-008 finite replay → election-v1-results.json. [M05 report](milestone-m05.md) preserves NFR-001 later full safety gate and all M06+ obligations; no app/client requirement is closed.

## M06 implementation mapping

FR-006 → internal/raft/replication.go + existing WAL replace_suffix + transport/service → AC-006/T-006. Sent/Failed/Response and copied progress establish actual-request correlation; WAL frame cuts and seeded disk-view oracle cover known prefix preservation/recovery. [M06 evidence](milestone-m06.md) preserves all later FR-007/FR-008 gates: no quorum commit, checkpoint advancement or apply.

## M07 implementation mapping

FR-007 → internal/raft/commit.go + M06 proof correlation + M03 checkpoint → AC-007/T-007. FR-008 → core cursors + application.go + internal/committed + unchanged M02/M01 → AC-008/T-008. C-03 M07 → gated backlog and permanent ghost oracle. [M07 evidence](milestone-m07.md) retains M08 API/OpenAPI, M09 complete server recovery, M10 read, M11 session/dedup, M13 snapshot and final NFR-001/history gates.

## M08 phase evidence

[M08 report](milestone-m08.md): FR-009/FR-012, AC-009/AC-012 and T-009/T-012 pass only for the roadmap's PUT/DELETE, strict HTTP validation, deadlines, unknown/not_admitted and OpenAPI subset. Tests include gated disk/apply cancellation, observed higher-term loss, bounded admission with separate peer capacity, real three-node concurrent writes/election/minority, lost response without automatic retry and repeated DELETE with a new result. The schema/HTTP fixture checker includes negative controls and runtime canonical extensions. M01–M07 regressions and targeted race pass. Full GET AC-009 remains M10; dedup/failover retry AC-012 remains M11, with snapshots/history checks at later gates. C-01's M08 subset artifact/fixture obligation is satisfied; full v1 stability is not claimed. C-02 and later C-03 obligations retain their original bounds.

## M09 internal MVP evidence

[M09](milestone-m09.md) satisfies FR-014/AC-014/T-014 and FR-018/AC-018/T-018, plus the NFR-003/AC-023/T-023 roadmap subset. New controlled startup test checks follower-only replay at commit 1 with suffix 2, then legal new-term noop application. Real child-process tests kill one follower, kill the leader, kill all, restart intact storage, compare acknowledged bytes/actual replayed values and resume PUT/DELETE. Pending-write SIGTERM checks unknown, suffix exclusion and resource release. CLI/error tests cover bounded/redacted input, missing initialization, duplicate lock, repeated bootstrap, corruption, pre-start cancellation and example configuration coherence. Previous M01–M08 regression and race evidence is rerun. The tests use one temporary three-node cluster at a time, bounded waits and small data; no benchmark or physical fault. AC-023's HTTP GET variant stays at M10, snapshots at M13, complete checker at M14. Existing M08 OpenAPI/fixtures and C-01/C-02/C-03 later gates are unchanged.

## M10 read-gate evidence

[M10](milestone-m10.md): FR-019/AC-019/T-019 and the FR-009/AC-009/T-009 GET portion pass. T-019 runs seeds 42/117/203 twice with explicit event ordering, isolation after dropping in-flight messages, a committed ghost and an independent per-slot read oracle. Gated disk/apply/checkpoint tests, strict HTTP/OpenAPI GET fixtures, a five-operation HTTP history with independent ordering search/counterexample and real follower/failover/minority checks pass. Three-process crash/restart additionally verifies GET-based acknowledged-data recovery, complementing AC-023/T-023 without snapshots. Full M01–M09 regression and targeted race are recorded in the report. M11 CAS/dedup/AC-012 and M13 snapshots remain open; the general AC-022/T-022 checker remains M14. C-03 gains the M10 stale-reader/slot evidence only, not closure of every condition.

## M11 CAS/session gate evidence

[M11](milestone-m11.md) satisfies FR-010/AC-010/T-010, FR-011/AC-011/T-011 and FR-012/AC-012/T-012 for the explicit v2 session profile. Evidence includes independent ordered result/highwater models, 1024-session cap without eviction, canonical maximum CAS, gated committed duplicate/cancel/shutdown, speculative suffix exclusion, three replayed seeds run twice, real lost-response/new-leader retry, concurrent CAS/duplicates and follower/leader/all-process crash recovery. New configuration/identity/header vectors test the compatibility boundary without changing old fixtures. GET slot/partition/replay and all M01–M10 tests are retained. C-03 M11 dedup evidence is satisfied; M13 snapshots and M14 general checker remain open. M12 fault-observability infrastructure/metrics are not implemented. No finite suite or race run is a formal proof.

## M12 evidence and M11 review

[M12](milestone-m12.md) satisfies FR-017/AC-017/T-017, FR-020/AC-020/T-020 and NFR-008/AC-028/T-028: redacted logs correlate election and HTTP timeout, local metrics remain available without quorum, saved-manifest replay is identical and detects the first divergence. Seeds 7/42/117, partition/heal, delay/drop/duplicate, crash/restart, short write/ENOSPC/Sync failure, separate models and inconclusive budgets are tested. M11 review checks sequences 12/11/13, gap/conflict, 1024 cap and fresh-machine replay. V1/v2/failover/recovery/GET/CAS regressions retained; M13 snapshots and M14 general checker remain open.

## Pre-M13 traceability

[Review](pre-m13-review.md): FR-015/AC-015/T-015, FR-016/AC-016/T-016 and NFR-006/AC-026/T-026 subset remain UNIMPLEMENTED M13 requirements; future matrix defined with FR-011/FR-013/FR-014 dependencies. C-01/OQ-05 closed in design only; new C-02/OQ-01 path and C-03 snapshot CONDITIONALLY READY. M14 T-021/T-022/T-024/T-030/T-031 unchanged.

## M13 Phase A partial evidence

[M13 Phase A report](milestone-m13-preliminary.md): PRELIMINARY PHASE COMPLETED, overall M13 PARTIALLY COMPLETED. T-015/AC-015: codec/atomic copy/isolated restore/sessions verified, not follower transfer or term change during install. T-016/AC-016: image integrity/rejection verified; no new publication/generation/switch/crash recovery, criterion open. T-026/AC-026: in-memory 4 MiB/10000-key/16 KiB-value/1024-session limits, <=8 MiB image and single-capacity copy control verified; directory peak, physical reserves, RAM/CPU/SSD not measured. C-01 design RESOLVED with verified isolated codec conformance; C-02/OQ-01 extension and C-03 snapshot CONDITIONALLY READY. No complete gate closed from a subset; M14 not started.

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
