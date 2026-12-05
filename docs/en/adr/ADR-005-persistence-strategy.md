# Synchronous WAL and snapshot generations

[Index](../README.md) · [Italiano](../../it/adr/ADR-005-persistence-strategy.md)

**Status: pre-implementation design, revision 0.2 — 18 November 2026. No functionality or measurement has been verified.**

## Identifier and status

**ADR-005 — Synchronous WAL and snapshot generations**. Status **Proposed**, 18 November 2026. Design decision to confirm at the stated gates, not implementation evidence.

## Context

Process crashes must not erase successes within the declared model.

## Problem

Coordinate log, vote, commit checkpoint, snapshots and disk caps.

## Alternatives considered

RAM-only; async WAL; sync WAL and snapshots; external database engine.

## Decision

Transactional CRC32C WAL frames, Sync before acknowledgment, generation snapshots with CURRENT.

## Rationale

Separates consensus decisions from local durability and enables reproducible cutpoints.

## Consequences

Snapshots include sessions; storage errors stop the node; local commit checkpoint.

## Drawbacks and limitations

Sync latency, temporary peak space and unproved APFS power-loss semantics.

## Linked requirements

FR-013, FR-014, FR-015, FR-016, FR-018, NFR-003, NFR-006. See the [matrix](../traceability.md).

## Validation and open questions

M03/M13: directory sync, lock, final format and cutpoints; power loss remains a separate guarantee. If gates fail, update or supersede this ADR in both languages; retain the ID and decision history.

## References

[Related specification](../storage-and-recovery.md); [sources REF-08/09](../references.md); [roadmap](../implementation-roadmap.md).

## Audit 0.2 reassessment

Synchronous WAL confirmed, not physical write atomicity: recovery accepts only verified complete transactions. Specified final barrier, updated hard state, generation_id/write_sequence tokens and installation coordinated with the applier. The 32 MiB cap includes control reserve. Separate process-, OS- and power-loss contracts; only the first is the v1 target verifiable through process tests. No required Sync is removed. OQ-01/OQ-05 remain gates before durable storage.

## Pre-M03 decision — 19 November 2026

Retain this strategy and Proposed implementation status; no new ADR is needed. [Canonical formats](../canonical-formats.md) resolve the C-01 design prerequisite with checked bytes. [macOS contract](../macos-storage-contract.md) is the formally selected candidate: File.Sync for regular files on the inspected Go baseline, explicit checked directory fsync, stable LOCK inode with nonblocking exclusive flock, serialized same-filesystem rename/publication, fail-closed errors. Sources/choices reviewed; capability tests NOT RUN.

C-02 is CONDITIONALLY RESOLVED for documented choices and OPEN for implementation validation, consistent with the original audit’s future-adapter test stage. Only isolated conformance/capability tests are eligible first; writer/publication integration waits for primitive/lock/error/visibility evidence. Unsupported directory barriers require revision here, not an ignored error or generic Sync guarantee. T-013/T-023 and T-015/T-016 remain implementation acceptance gates. [Readiness report](../pre-m03-review.md). No M03 code or OS/power-loss claim.

## Preliminary M03 validation

[Evidence](../milestone-m03-preliminary.md): GATE C-02 VERIFIED for the tested local Darwin/APFS primitive choices. Adopt stable flock ownership, checked File.Sync/directory fsync and same-parent CURRENT replacement with explicit uncertain failures. The overall generation/WAL strategy remains Proposed until its full phase tests; this does not accept unimplemented recovery, snapshots or OS/power-loss guarantees. M03 remains PARTIALLY COMPLETED, pending a separate assignment for its remaining work.

## Local M03 implementation decision — 20 November 2026

[M03 local WAL](../milestone-m03.md) adopts this ADR for initial-generation framed append, hard-state/log/commit recovery, lock and explicit bootstrap. Local T-013 evidence passes; generation/sequence tokens follow the existing contract. The same File.Sync/directory barriers and PublishCurrent are reused. The complete snapshot/rotation portion remains Proposed until M13, end-to-end durability until M09; no OS/power-loss guarantee is accepted. No new persistence format or redundant applied cursor added.

## M05 election implementation — 20 November 2026

[M05](../milestone-m05.md) adopts this decision for deterministic roles/timers, one persistent vote per term, exact generation/sequence completion and the local election noop. One serial synchronous storage adapter suspends core advancement without holding a global mutex; no positive dependent output before Sync. Shutdown preserves I/O failures and ownership until drain. The 20-seed election oracle, 100 healthy heartbeat rounds and targeted race pass. Full replication/commit/apply/snapshot and physical-fault claims remain at their original gates; this does not mark all Raft or generation rotation Accepted.

## M06 implementation decision

[M06](../milestone-m06.md) retains this ADR: canonical suffix replacement above the known committed boundary, synchronized exact-token completion and bounded peer progress. Existing WAL bytes/primitives are reused; local proposals preserve reserve through AppendProposal. Legal large RPCs can span bounded WAL transactions with a single final ack and safe recoverable prefix on interruption. Commit/current-term quorum/apply and full snapshot semantics remain later gates. No complete-Raft or OS/power durability acceptance is inferred.

## M07 implementation evidence

[M07](../milestone-m07.md) retains this decision for current-term quorum proof, synchronized commit_index, fresh volatile-state replay through unchanged M02 and explicit completion cursors. Independent committed/result oracles, gated backlog, checkpoint cuts and complementary loopback tests pass. No extra checkpoint, new persistence bytes or per-entry goroutine. C-03 M07 evidence does not close later snapshots/sessions/read/checker gates or physical-fault guarantees.

## M09 conditional process durability — 22 November 2026

[M09](../milestone-m09.md) supplies actual single/all-process kill/restart evidence for the internal MVP, with acknowledged-history bytes and fresh applied-state inspection. Retain the existing synchronous WAL/checkpoint protocol; no new applied cursor or storage format. Tests require intact directories and a recoverable majority. This accepts only the roadmap's process-crash subset: HTTP GET evidence remains after M10 and general snapshots at M13. No OS/power-loss acceptance or complete fault proof.

## Pre-M13 design decision — 22 November 2026

The [pre-M13 review](../pre-m13-review.md) retains QSN1/payload v1 with complete sessions and v2 identity/config for future stateful runtime; no v1 migration or vector changes. Select capture after worker drain/parking and atomic KV/session copy, a separate final barrier with updated hard state, authoritative CURRENT without fallback, peak reservation and InstallSnapshot within M13. Design contract clarified; general writer/codec/install/snapshot recovery unimplemented and T-015/T-016/T-026 unvalidated. C-01 design RESOLVED, C-02 extension and C-03 snapshot CONDITIONALLY READY; no OS/power-durability acceptance. M13 NOT STARTED.

## M13 Phase A isolated conformance — 22 November 2026

[Phase A](../milestone-m13-preliminary.md) implements QSN1/payload v1 and owner-only KV/session copies with v2 binding and fresh/isolated-only restore. No added version/migration; earlier vectors unchanged. Confirm separate worker control rather than indexed commands, B drain/coherent proof before copy, encoding after Release. Isolated C-01 conformance verified; no acceptance of runtime generations, InstallSnapshot, compaction or crash consistency. Complete C-02/C-03 and T-015/T-016/T-026 remain open.

## M13 Phase B isolated persistence — 23 November 2026

[Phase B](../milestone-m13-persistence.md) verifies isolated QSN1/CURRENT build/publication/recovery, updated final vote and complete v2 sessions. Existing format/protocol retained without third manifest or migration. New isolated C-02 evidence VERIFIED; integration C-02/C-03 CONDITIONALLY READY. Cleanup, runtime switch, suffix replay, compaction and InstallSnapshot unimplemented; full T-015/T-016/T-026 open, no OS/power claim.

## M13 Phase C runtime recovery — 23 November 2026

[Phase C](../milestone-m13-runtime-recovery.md) adopts base-S recovery and committed-suffix-only replay on fresh KV/sessions before listeners, through explicit v2 capability and continuous LOCK. Final-WAL term/vote, A=L=C cursors, fresh initial epoch, no historical result ring. Default base-zero path unchanged; no new format/configuration or migration. C-02 runtime recovery verified only within its subset; C-02/C-03 remain CONDITIONALLY READY for live cycle, compaction/installation and epochs. Full T-015/T-016/T-026 open, no OS/power guarantee.

## M13 Phase D isolated compaction — 23 November 2026

[Phase D](../milestone-m13-compaction-preliminary.md) adopts the existing representation without new fields: QSN1 snapshot/base-S WAL, final hard state, complete suffix and CURRENT v1 with v2 identity. The new assignment permits non-destructive isolated verification; no further format decision needed. Capture derives from actual apply; KV/sessions/indexes/suffix compared before/after B/C publication. Non-repairing reader only for D proof; ordinary behavior unchanged. Overall C-02/C-03 CONDITIONALLY READY and T-015/T-016/T-026 open. Equivalence alone authorizes no live activation, GC, deletion or InstallSnapshot.

## M13 Phase E isolated installation — 23 November 2026

[Phase E](../milestone-m13-installsnapshot-preliminary.md) is **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: dormant receiver/controller, existing M04 chunks, real M05 term/vote persistence, coherent local suffix, B publication under continuous LOCK, fresh KV/sessions and apply epoch, correlated final ACK and deterministic suffix catch-up verified in isolation. No ordinary node/service/server/transport integration. C-01/OQ-05 confirmed; isolated C-02/OQ-01 and C-03 evidence added, overall both CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. Runtime InstallSnapshot, live compaction, GC and prefix deletion remain unactivated; M13 PARTIALLY COMPLETED, M14 not started.

Existing decisions apply unchanged: one canonical publication protocol, updated **local** term/vote, matched-boundary suffix preservation, atomic KV/session restore after CURRENT, no partial ACK as replication proof. Stable LOCK is lent without release; old apply completes before replacement, fresh epoch rejects stale completions. No runtime compaction/GC authorization and no v1 migration.

## M13 Phase F controlled runtime — 29 November 2026

[Phase F](../milestone-m13-installsnapshot-runtime.md) is **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Only node.StartAPIWithInstallSnapshot(v2) enables RPC installation/fallback on prepared directories; ordinary startup/CLI and Phase C recovery remain unchanged. Actual temporary three-node RPC catch-up, lost final ACK, pending-RPC failover, single-child crash/restart, session retries and concurrent worker/lifecycle handoff are verified. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. M13 PARTIALLY COMPLETED; M14 not started. No live compaction, WAL prefix deletion or GC; all generations retained.

Retain the same publication, term/vote, suffix and session contracts. Explicit F activation adopts their service/RPC integration only within the tested bounded scope; no automatic rotation/deletion authority or stronger physical-fault claim follows.

## M13 Phase G non-destructive switch — 29 November 2026

[Phase G](../milestone-m13-live-switch.md) is **CONTROLLED LIVE SWITCH PHASE COMPLETED** in private temporary test directories only. Explicit StartAPIWithLiveSwitchForTesting plus SwitchGenerationForTesting captures actual S, prepares detached rows while events continue, then publishes the final current hard state and full S+1..N suffix under continuous ownership. Live maps/worker/cursors/epoch are preserved, not restored to S. All generations remain retained. Defaults, automatic triggers, prefix deletion and GC stay disabled. C-01/OQ-05 confirmed; C-02/OQ-01 and C-03 overall CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

Adopt the already-approved detached capture/final storage barrier for explicitly guarded temporary live switching: preserve actual live state, final local term/vote/C/N and every needed suffix entry; no extra persistent format/applied cursor. Retained immutable source generations protect transfers, but GC/deletion still need an approved retention policy and independent unlink/fsync/crash evidence. No deletion authority follows from CURRENT selection alone.

## M13 Phase H retention gate — 29 November 2026

[Phase H](../milestone-m13-gc-preliminary.md) is **BLOCKED at execution; the authorized read-only planner is implemented and verified**. G and ADR-005/ADR-010 still require an approved retention/eligibility policy; this assignment forbids inventing it. InspectGC/RevalidateGC inventory dependencies, protect declared references and detect stale/corrupt/unsafe observations, but AuthorizedDeletes is always empty. No executor, actual WAL removal, GC runtime or trigger. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

The G prerequisite remains unresolved: an approved policy must specify eligible generations, retained recoverable/installable sources and treatment of last-known-good/incomplete/error evidence. H supplies no such policy and must not invent one. Read-only dependency planning is allowed; executor, physical WAL removal and runtime GC remain blocked pending that decision plus owner/pin/deletion/fsync tests. No new retention decision is accepted by this note.

## H.1 proposed amendment — retention and deletion, 29 November 2026

**ACCEPTED — 29 November 2026, explicit project-owner H.3 approval of all eight H.1 decisions. Isolated design only; no runtime GC authorized.** The [H.1 decision package](../pre-m13-gc-policy-review.md) contains the complete alternatives, sufficient coverage predicate, protected set, concurrency/failure contracts, eight approval decisions and twenty PLANNED/NOT RUN cases. It elaborates this existing ADR; no new ADR identifier or persistent format is allocated.

Proposed isolated policy: preserve valid CURRENT-selected A and at least one distinct autonomous, coherent verified prior B with all dependencies; choose the highest numeric ordinal only among candidates already passing recovery/coverage checks. Prior archive is not automatic fallback and may not contain all current acknowledged commits. If no B qualifies, block ALL cleanup, including temporaries. Preserve every pinned/writer/reader/publication/unknown dependency; no TTL, pressure eviction or count-only deletion.

Proposed execution prerequisites: fresh single-process cooperative root session owning existing LOCK in a private synthetic temporary APFS directory, no active mutation/writer/publication, exact descriptor/file identity and actual reference registry. Pin acquisition and marking a single unprotected complete generation retiring share one short mutex; mutation admission remains exclusive across revalidation/unlink and target pins remain refused. No service/core mutex over deletion I/O; no ordinary runtime activation.

Proposed partial protocol: eligible G/wal unlink + directory Sync, then G/snapshot unlink + directory Sync, then empty same-identity G directory removal + root Sync, revalidating every step. CURRENT, A, B and other protected files unchanged in every intermediate state. Stop/quarantine on any error/uncertainty; after crash preserve incomplete residues and do not resume automatically. No new persistent cleanup journal; no rollback to B or recreation of deleted files. Further resumable disposal needs a separate reviewed format/protocol decision. Unknowns are never erased to silence corruption.

Approving this amendment would approve a design for a separately authorized isolated implementation and its capability tests, not an executor, actual deletions, runtime GC, gate closure or completed M13. Phase H remains BLOCKED; C-02/C-03 CONDITIONALLY READY and full T-015/T-016/T-026 open. Design approval recorded in H.3; implementation evidence and gates remain separate.

## H.3 isolated implementation evidence

[H.3](../milestone-m13-gc-isolated.md) records the explicit eight owner approvals and **ISOLATED GC PHASE COMPLETED** after Gate 1 without unlink and Gate 2 on synthetic private APFS roots. The accepted H.1 amendment is design authority only; actual reference coordination, checked per-step deletion/barriers, process-restart and full-state recovery have isolated evidence. Ordinary runtime GC/CLI/bootstrap/triggers remain disabled. M13 PARTIALLY COMPLETED; C-01 existing conformance confirmed, overall C-02/C-03 CONDITIONALLY READY, full T-015/T-016/T-026 OPEN. No new format, migration or OS/power-loss acceptance.

## Phase I runtime boundary amendment — PROPOSED, 30 November 2026

**PROPOSED / PENDING PROJECT-OWNER APPROVAL. Separate from and does not amend the ACCEPTED H.1 isolated scope.** The [Phase I review](../milestone-m13-gc-runtime-readiness.md) compares offline-only maintenance, explicit bounded quiescence and concurrent fencing/pins. Recommend offline-only as the next design option because active writer and incomplete runtime pin/namespace coordination currently block deletion. H.3 remains synthetic-root-only; no real-node offline maintenance is authorized by this proposal.

Before any runtime deletion design: decide full acquire-before-use reference lifetime (including sender copies, stale RPC workers, readers and diagnostics), checked writer Close certificate, root admission and epoch/retiring fence, namespace threat model, client/leadership/shutdown behavior, partial-error continuation and restart fencing. Quiescence admission may be budgeted no longer than one configured heartbeat only if explicitly approved; uncertain accepted I/O must fail closed, not resume by timeout. Concurrent GC would require an explicitly approved runtime exception to H.1's active-writer refusal, not reinterpretation. Durable metadata, if justified, requires a separate canonical-format/C-01 decision. Preserve CURRENT-only recovery, autonomous archive B without fallback, full coverage and unknown/residue protection.

Phase I implements read-only observations and conservative refusal only, with no executor or live retirement session. A coherent optimistic sample is not deletion authority. No proposed option or runtime guarantee becomes ACCEPTED here; C-02/C-03 and full T-015/T-016/T-026 remain conditional/open. New implementation/deletion requires a separate explicit assignment and safety gates.

## Phase J offline lifecycle amendment — ACCEPTED, 30 November 2026

**ACCEPTED — 30 November 2026, explicit owner Phase K ratification of all seven J decisions. ACCEPTED H.1 and the separate PROPOSED Phase I text above unchanged. Design approval only; implementation gates remain required.** The [offline decision package](../pre-m13-offline-gc-review.md) judges OFFLINE PARTIALLY COMPATIBLE: safe offline cleanup can contribute to M13, but does not replace the written compaction trigger, distributed install acceptance or resource/operational startup work. Seven named decisions were explicitly approved in K; no new ADR identifier is allocated.

Recommended first integration is interface C, a controlled synthetic lifecycle adapter, with all three nodes stopped/drained/joined, complete known-consumer provenance and all three existing stable LOCK inodes acquired noncreating in node-ID order. No arbitrary root adoption, user-data operation, CLI/maintenance mode or runtime deletion. The current fresh-sandbox constructor and generic create-if-missing Acquire are not sufficient stopped-node integration. A separate adapter/capability gate must validate existing roots without bootstrap/tail repair before any unlink test.

Preserve H.1 exact A/B/full-coverage/dependency/pin/path/order/failure policy. Limit each job to one G on one target and at most three generations per root; unknowns/publication intent/uncertain Close block the whole job. Other roots need valid A, not B if no cleanup is requested there. After an error/partial/uncertain operation, the proposed supervisor restart gate keeps all three stopped pending explicit review; it is not a new persistent marker or change to ordinary recovery. After success, fresh explicit v2 C/F startup and distributed dedup/term/vote/suffix/election/catch-up tests are required. No fallback to B or automatic resume. Durable host-wide restart enforcement, independent CLI lifecycle proof and real-root adoption require later design/approval.

Approving these J decisions authorizes only a separately assigned implementation: first lifecycle/descriptor/provenance tests without unlink, then explicitly gated synthetic cleanup tests. The 24-row matrix links inherited H.1 evidence to new lifecycle/distributed proofs; none was executed in J. C-02/C-03 remain CONDITIONALLY READY, full T-015/T-016/T-026 OPEN; M13 PARTIALLY COMPLETED. This acceptance covers the J controlled design only; no roadmap/criterion/format or budget change.

## OP-M13-01/02 operational extension — ACCEPTED, 5 December 2026

Explicit approval in FINAL OPERATIONAL CLOSURE mandate. OP-M13-01 enables supported managed v2 C/F/G/L.3 entry; OP-M13-02 extends offline H.1/J only to local clusters created through managed lifecycle. [Implementation/evidence/usage](../milestone-m13-operational-closure.md). No arbitrary adoption/migration/runtime GC or ratification of proposal I.

Separate bounded checksummed v1 administrative STATE/MANAGED/FENCE: file Sync/Close→rename→directory Sync/Close through approved adapter. Actual root/LOCK bindings, shared node cluster leases/exclusive administrative lease, three existing LOCKs in NodeID order before effects. Durable permission rotation before unlink; all three fences verified; new permission remains memory-only until full verification/all successful Closes. Failure/exit denies startup even with physically visible ready whose new permission was never handed out. Record retains static pre-unlink certificate, not progress journal/auto-resume.

A/B coverage/policy, dependency/unknown protection, six H.1 actions, sole CURRENT authority/no fallback/repair unchanged. Error retains quarantine/startup denial; only explicit resolve under exclusion and identity/hash/authoritative/B comparison may complete exit/issue new permission. G residues retained, no automatic resumed deletion. WAL/snapshot/v2-config codecs unchanged. Additional admin format expressly authorized by mandate without commit/vote semantics change. ProcessCrash/local faults tested, no new power-loss/APFS guarantee.

K's at-most-three-generations/root scope is retained as managed admission capacity: fourth publication refused before effects across compaction/InstallSnapshot/publisher. Limit selects no files for deletion and does not change H.1; absent qualified G remains conservative refusal, not progress guarantee under quota.
