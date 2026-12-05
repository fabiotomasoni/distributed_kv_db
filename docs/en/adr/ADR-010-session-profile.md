# Versioned application profile for replicated sessions

[Index](../README.md) · [Italiano](../../it/adr/ADR-010-session-profile.md)

**ADR-010 — Accepted M11 design, 22 November 2026; implementation evidence is recorded in the M11 report.**

## Problem

M08–M10 persisted client_id/sequence as metadata without deduplication. Replaying those same committed bytes with session rules can remove previously acknowledged effects. Silently enabling sessions over a v1 directory is unsafe. A leader-only cache cannot fix this.

## Decision and compatibility

Add an explicit configuration v2 requiring application_version=2, binding that field into the shared config_hash. A v2 node uses checksummed IDENTITY format_version=2 with the same identity fields; its version denotes session semantics from the empty origin. Existing configuration v1 and IDENTITY v1 retain their exact bytes and M10 semantics. The existing node executable selects the profile from configuration; no rolling negotiation or automatic conversion.

M11 requires a new cluster/private empty directories with explicit bootstrap and all three v2 members. Opening either identity profile with the other fails before WAL repair/replay/listeners; shared hashes also prevent mixed-profile peer RPC. Preserve existing v1 directories and operate them only as the legacy M10 profile. No in-place migration, copying of active data or silent reset. An offline export/import migration would need a separate design and is not implemented here.

WAL frames/transactions, commands/digests, CURRENT and empty snapshot remain approved v1 encodings. No new replicated field is necessary: identity and sequence already exist. Mutations in profile v2 additionally require HTTP header `X-QuorumKV-Application-Version: 2`; v1 rejects that header, and v2 rejects an absent/other version before admission. The test client derives it from configuration. V2 mutation responses acknowledge the same version header and the M11 client rejects a missing/mismatched acknowledgment as unknown. Historical binaries may ignore unknown request headers, so no cross-version completion is trusted. GET remains unchanged. This prevents an old client from silently treating a repeated sequence as a new operation on a reused endpoint. The new identity version changes the application contract explicitly, rather than changing old byte meanings silently. A v2 empty snapshot has no sessions; full snapshots/compaction remain M13.

## Ownership and results

A private committed-command envelope carries bounded canonical entry metadata through the unchanged M02 worker to a session wrapper around unchanged M01. The wrapper atomically checks identity/digest, applies at most once and stores sequence/digest/latest compact result/original index. Only committed work reaches it. Fresh replay rebuilds map and sessions together; there is no second persistent session database. Duplicate entries still advance actual apply indices. Completion/leadership fences use the new committed attempt index/term; HTTP reports the original cached result index.

## Limits and validation

At most 1024 sessions, no TTL/eviction, one latest result <=512 bytes each; stale sequences never reapply. The compact result contains no old values. Unknown outcomes remain possible and every retry goes through a fresh leader/quorum/apply attempt. Test old/new rejection without file changes, canonical v2 identity/configuration vectors, concurrent duplicate CAS, payload conflicts, ordered errors, failover and all-process recovery. Preserve all original fixtures. No universal exactly-once, OS/power-loss or M12/M13 claim.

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

## H.1 proposed preservation contract — 29 November 2026

**ACCEPTED — 29 November 2026, explicit H.3 approval; accepted M11 decisions above remain unchanged. Isolated design only; no runtime GC.** The [H.1 package](../pre-m13-gc-policy-review.md) proposes the retention/deletion contract under ADR-005 while preserving explicit v2 identity/configuration, QSN1/CURRENT existing encodings, no v1 migration and no parallel session store. Recovery/coverage compares every client/sequence/fingerprint/kind/original success or failed CAS result and committed/speculative boundary, not only equal KV. A previous generation is an autonomous historical archive at its own checkpoint, never implicit permission to lose acknowledged commits or regress local term/vote. Fresh retry/read semantics and completion fences remain unchanged.

Policy approval and future isolated tests must precede any removal; no session TTL/eviction, runtime GC or automatic fallback is proposed. Full T-015/T-016/T-026 and overall C-02/C-03 remain open/conditional. No new acceptance or implementation follows from this proposed section.

## H.3 isolated implementation evidence

[H.3](../milestone-m13-gc-isolated.md) records the explicit eight owner approvals and **ISOLATED GC PHASE COMPLETED** after Gate 1 without unlink and Gate 2 on synthetic private APFS roots. The accepted H.1 amendment is design authority only; actual reference coordination, checked per-step deletion/barriers, process-restart and full-state recovery have isolated evidence. Ordinary runtime GC/CLI/bootstrap/triggers remain disabled. M13 PARTIALLY COMPLETED; C-01 existing conformance confirmed, overall C-02/C-03 CONDITIONALLY READY, full T-015/T-016/T-026 OPEN. No new format, migration or OS/power-loss acceptance.

## Phase I runtime preservation amendment — PROPOSED, 30 November 2026

**PROPOSED / PENDING APPROVAL; ACCEPTED M11 and H.1 text above unchanged.** The [Phase I proposal](../milestone-m13-gc-runtime-readiness.md) keeps original cached successful/failed CAS results, sequence/digest/kind/index, fresh GET slots and existing client not_admitted/unknown/completed fences through any future maintenance. Runtime references/copies are not automatically H.3 pins. No rollback to B, session eviction, new format or runtime deletion is accepted. Review the separate ADR-005 runtime alternative and evidence gates before implementing quiescence or retirement.

## Phase J offline preservation amendment — ACCEPTED, 30 November 2026

**ACCEPTED — 30 November 2026, explicit owner Phase K ratification; existing ACCEPTED M11/H.1 unchanged. Design approval only, not evidence that K tests passed.** The [J lifecycle package](../pre-m13-offline-gc-review.md) requires per-node authoritative committed KV and complete session/sequence/fingerprint/kind/original CAS result/index preservation, plus local term/vote/C/N/base and unapplied speculation. Archive B recovers only its own checkpoint, never automatic authority. Post-maintenance proofs include fresh ordered reads and original successful/failed CAS retries after actual three-node restart/catch-up; matching one node's KV is insufficient. No migration, TTL/eviction, result rewrite, automatic recovery fallback, new persistent format or client semantics change is proposed. Only the seven named J decisions may be approved explicitly; explicit approval recorded by the owner in Phase K.

## OP-M13-01/02 operational preservation — ACCEPTED, 5 December 2026

Explicit FINAL OPERATIONAL CLOSURE mandate: [managed entry/maintenance](../milestone-m13-operational-closure.md) preserve KV/sessions together, sequence/fingerprint/kind, original successful/failed CAS result/index, per-node hard state/C/N/base. Administrative certificate retains identity/hash/recovery proof, not another session table or migration. Before exiting fencing/after explicit resolve compare full authoritative state and B at own checkpoint. No fallback/TTL/eviction/result rewriting/new HTTP outcomes. Snapshot/WAL/v2 formats unchanged; separate admin record approved by OP-M13-02. Existing ACCEPTED H.1/J and separate proposal I unchanged. Overall C-03 remains conditional on M14; M13 part verified in operational report.
