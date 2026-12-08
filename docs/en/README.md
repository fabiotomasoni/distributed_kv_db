# Engineering documentation

[Index](README.md) · [Italiano](../it/README.md)

**REV-015 — QUORUMKV — PROJECT COMPLETED, FINAL RELEASE VERIFIED.** [Evidence / Evidenze](final-release-security-and-closure.md). M01–M16 accepted within documented scope / accettate nel perimetro documentato.

**Current state — REV-012: M16 COMPLETED — ACCEPTANCE VERIFIED.** [Demo, bilingual review and delivery](milestone-m16-acceptance.md). M13, M14 and M15 retain documented acceptance; runtime GC disabled. Dated descriptions below retain historical outcomes.

**Updated: REV-006 — local M01/M02/M03/M04/M05/M06/M07/M08/M09/M10/M11/M12 implemented and checked; distributed specifications remain design work.**

## How to read the design

M01 is implemented and checked: [local state machine and results](milestone-m01.md). M02 is completed: [ordered applier, lifecycle and tests](milestone-m02.md). M03 is completed at the local WAL/log-recovery boundary: [results](milestone-m03.md). M04 is completed: [RPC/configuration evidence](milestone-m04.md). M05 is completed: [leader election evidence](milestone-m05.md). M06 is completed: [replication evidence](milestone-m06.md). M07 is completed: [commit/application evidence](milestone-m07.md). M08 is completed: [PUT/DELETE API and test client](milestone-m08.md). M09 is completed: [process recovery/internal MVP](milestone-m09.md). M10 is completed: [logged GET evidence](milestone-m10.md). M11 is completed in the explicit v2 profile: [CAS/dedup evidence](milestone-m11.md). M12 is completed: [fault/replay and observability](milestone-m12.md). M13 is PARTIALLY COMPLETED: [Phase A](milestone-m13-preliminary.md) and [isolated Phase B](milestone-m13-persistence.md) completed; [Phase C runtime recovery](milestone-m13-runtime-recovery.md) completed through explicit startup. [Isolated Phase D](milestone-m13-compaction-preliminary.md) and [isolated InstallSnapshot Phase E](milestone-m13-installsnapshot-preliminary.md) completed; live snapshot cycle remains open. M14 and later are not started. Full distributed client specifications remain proposals; executable MVP startup is in the development guide; reports dated REV-001 document the previous phase.

Quick path: overview → requirements → architecture → API. Safety review: Raft → consistency → storage → failures → testing. Planning: roadmap → criteria → matrix. M01/M02/M03/M04/M05/M06/M07/M08/M09/M10/M11/M12 are completed locally; Continuing M13 requires a new assignment and its own gates.

## Complete specifications

- [Final audit: project organization and completion](final-project-organization-review.md)
- [M16: demo, bilingual review and final acceptance](milestone-m16-acceptance.md)
- [M15: measurement and resource acceptance](milestone-m15-acceptance.md)
- [M14: final acceptance, verified compacted leaders and managed acknowledgments](milestone-m14-final-acceptance.md)
- [M14: apply/prefix/KV/ack integration and exact remaining obligations](milestone-m14-invariant-checker-integration.md)
- [M13 Phase L.3: controlled trigger completed; M13 partial](milestone-m13-compaction-trigger-implementation.md)
- [M13 Phase L: remaining-requirements matrix](milestone-m13-completion-gap-matrix.md) · [trigger contract ACCEPTED in L.3](milestone-m13-compaction-trigger.md)
- [M13 Phase K: controlled offline GC integration](milestone-m13-offline-gc-integration.md)
- [M13 Phase J: offline GC decision package, partial compatibility](pre-m13-offline-gc-review.md)
- [M13 Phase I: read-only runtime GC readiness](milestone-m13-gc-runtime-readiness.md)
- [M13 H.3: isolated GC completed; runtime disabled](milestone-m13-gc-isolated.md)
- [M13 H.1: policy proposal ready for approval](pre-m13-gc-policy-review.md)
- [M13 Phase H: planner verified, execution BLOCKED on retention](milestone-m13-gc-preliminary.md)
- [M13 Phase G: controlled non-destructive live switch](milestone-m13-live-switch.md)
- [M13 Phase F: controlled runtime InstallSnapshot](milestone-m13-installsnapshot-runtime.md)
- [M13 Phase E: isolated InstallSnapshot and follower catch-up](milestone-m13-installsnapshot-preliminary.md)
- [M13 Phase D: isolated compaction and equivalence](milestone-m13-compaction-preliminary.md)
- [M13 Phase C: snapshot + WAL recovery and explicit startup](milestone-m13-runtime-recovery.md)
- [M13 Phase B: persistence and isolated recovery](milestone-m13-persistence.md)
- [M13 Phase A: codec and isolated capture completed](milestone-m13-preliminary.md)
- [Pre-M13: M12 review and conditional readiness](pre-m13-review.md)
- [M12 completed: fault injection, replay and observability](milestone-m12.md)
- [M11 completed: CAS HTTP and bounded replicated sessions](milestone-m11.md)
- [M10 completed: logged GET and stale-leader evidence](milestone-m10.md)
- [M09 completed: process recovery and internal MVP](milestone-m09.md)
- [M08 completed: PUT/DELETE, uncertainty and OpenAPI](milestone-m08.md)
- [M07 completed: current-term commit, application and replay](milestone-m07.md)

- [M06 completed: replication, conflicts and resolved scope](milestone-m06.md)

- [M05 completed: persistent election and simulator](milestone-m05.md)

- [M04 completed: RPC/configuration and evidence](milestone-m04.md)
- [Static configuration v1 and canonical hash](configuration.md)

- [M03 completed: local WAL, recovery and evidence](milestone-m03.md)

- [Preliminary M03: C-02 VERIFIED, milestone partial](milestone-m03-preliminary.md)

- [Pre-M03 review: CONDITIONALLY READY](pre-m03-review.md)
- [Canonical storage formats v1 and fixtures](canonical-formats.md)
- [macOS storage contract and pending C-02 tests](macos-storage-contract.md)

- [M01 completed: interfaces, tests and evidence](milestone-m01.md)
- [M02 completed: ordered applier, queues and shutdown](milestone-m02.md)
- [Architecture audit: APPROVED WITH CONDITIONS](architecture-review.md)
- [QuorumKV overview](overview.md)
- [Scope, assumptions and limitations](scope.md)
- [Verifiable requirements](requirements.md)
- [Traceability matrix](traceability.md)
- [Architecture and concurrency](architecture.md)
- [Data model and transitions](data-model.md)
- [Client API v1 specification](api-specification.md)
- [Peer protocol and transport](network-protocol.md)
- [Raft core specification](raft-consensus.md)
- [Consistency and linearizability](consistency-model.md)
- [Persistence, snapshots and crash recovery](storage-and-recovery.md)
- [Failure model and scenarios](failure-model.md)
- [Testing strategy and catalog](testing-strategy.md)
- [Objective acceptance criteria](acceptance-criteria.md)
- [Reproducible fault injection](fault-injection.md)
- [Logs, metrics and diagnostics](observability.md)
- [Performance and resource protection](performance-and-resources.md)
- [Local security model](security.md)
- [Future development guide](development-guide.md)
- [Implementation roadmap](implementation-roadmap.md)
- [Risks and trade-offs](risks-and-tradeoffs.md)
- [Technical demo and evaluation](demo-and-evaluation.md)
- [Bilingual glossary](glossary.md)
- [Primary references and verification status](references.md)
- [Design review and open questions](design-review.md)
- [Delivery report and inventory](delivery-report.md)
- [Architecture decisions: ten ADRs](adr/README.md)
- [Nine Mermaid diagrams](diagrams/README.md)

## Maintenance

Update both languages in the same change. Keep filenames, IDs, formulas and technical examples aligned; never reuse retired IDs. Requirements and criteria are normative; diagrams and examples are illustrative. A changed decision updates its ADR, API, tests and matrix before changing advertised guarantees.

## M13 Phase E current status

[Phase E](milestone-m13-installsnapshot-preliminary.md) is **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: dormant receiver/controller, existing M04 chunks, real M05 term/vote persistence, coherent local suffix, B publication under continuous LOCK, fresh KV/sessions and apply epoch, correlated final ACK and deterministic suffix catch-up verified in isolation. No ordinary node/service/server/transport integration. C-01/OQ-05 confirmed; isolated C-02/OQ-01 and C-03 evidence added, overall both CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. Runtime InstallSnapshot, live compaction, GC and prefix deletion remain unactivated; M13 PARTIALLY COMPLETED, M14 not started.

## M13 Phase F current status

[Phase F](milestone-m13-installsnapshot-runtime.md) is **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Only node.StartAPIWithInstallSnapshot(v2) enables RPC installation/fallback on prepared directories; ordinary startup/CLI and Phase C recovery remain unchanged. Actual temporary three-node RPC catch-up, lost final ACK, pending-RPC failover, single-child crash/restart, session retries and concurrent worker/lifecycle handoff are verified. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. M13 PARTIALLY COMPLETED; M14 not started. No live compaction, WAL prefix deletion or GC; all generations retained.

## M13 Phase G current status

[Phase G](milestone-m13-live-switch.md) is **CONTROLLED LIVE SWITCH PHASE COMPLETED** in private temporary test directories only. Explicit StartAPIWithLiveSwitchForTesting plus SwitchGenerationForTesting captures actual S, prepares detached rows while events continue, then publishes the final current hard state and full S+1..N suffix under continuous ownership. Live maps/worker/cursors/epoch are preserved, not restored to S. All generations remain retained. Defaults, automatic triggers, prefix deletion and GC stay disabled. C-01/OQ-05 confirmed; C-02/OQ-01 and C-03 overall CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

## M13 Phase H current status

[Phase H](milestone-m13-gc-preliminary.md) is **BLOCKED at execution; the authorized read-only planner is implemented and verified**. G and ADR-005/ADR-010 still require an approved retention/eligibility policy; this assignment forbids inventing it. InspectGC/RevalidateGC inventory dependencies, protect declared references and detect stale/corrupt/unsafe observations, but AuthorizedDeletes is always empty. No executor, actual WAL removal, GC runtime or trigger. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

## M13 H.1 proposal status

[H.1](pre-m13-gc-policy-review.md): **POLICY PROPOSAL READY FOR APPROVAL**. Retention, actual pins/writers, atomic revalidation and partial cleanup documented as proposed ADR-005/ADR-010 amendments; no approval, source/data change or executor. H remains BLOCKED; M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open.

## M13 H.3 current status

[ISOLATED GC PHASE COMPLETED](milestone-m13-gc-isolated.md): eight H.1 decisions explicitly approved; only ADR-005/ADR-010 H.1 amendments ACCEPTED. Both isolated gates and 20-case matrix passed. Runtime GC remains BLOCKED, M13 PARTIALLY COMPLETED, M14 NOT STARTED; overall C-02/C-03 conditional and full T-015/T-016/T-026 open.

## M13 Phase I historical record

[RUNTIME GC READINESS PHASE COMPLETED](milestone-m13-gc-runtime-readiness.md): explicit temporary-only diagnostic observes writer, generations and transfer references without runtime pins/retirement/deletion. Runtime proposals remain PROPOSED; H.1 stays ACCEPTED. M13 PARTIALLY COMPLETED, runtime GC BLOCKED, M14 NOT STARTED; C-02/C-03 conditional and full T-015/T-016/T-026 open.

## M13 Phase J historical record

[OFFLINE GC PROPOSAL READY FOR APPROVAL](pre-m13-offline-gc-review.md), OFFLINE PARTIALLY COMPATIBLE. Proposed first lifecycle integration: interface C, three stopped supervised synthetic nodes and three existing locks; seven pending decisions. No offline implementation, runtime unlink, CLI or accepted J decision. M13 PARTIALLY COMPLETED; C-02/C-03 conditional; full T-015/T-016/T-026 open; M14 not started.
