# Failure model and scenarios

[Index](README.md) · [Italiano](../it/failure-model.md)

**Status: pre-implementation design, revision 0.2 — 18 November 2026. No functionality or measurement has been verified.**

## Model

The model covers non-Byzantine crash-stop and crash-recovery. Networking is asynchronous for safety and partially synchronous for liveness. Byzantine faults, false Sync acknowledgments, malicious peers, corrupted RAM and complete loss of the shared SSD are excluded. Detectable corruption causes conservative unavailability, not guaranteed recovery.

In the table, “GET/write” means new linearizable client operations. An already-completed retry never authorizes a follower to serve cached data. Each scenario initially uses three nodes with committed data unless a different initial state is shown. Invariant identifiers are defined in [Raft](raft-consensus.md).

| Scenario / initial state and fault | Expected reaction | Availability | Invariants | Recovery | Test |
|---|---|---|---|---|---|
| F-01 — Healthy cluster; follower crash | Leader continues with the other peer. | GET/write on majority. | INV-02/04/06 | Restart and log or snapshot catch-up. | T-024 |
| F-02 — Healthy cluster; leader crash | Timeout, election on two nodes; pending outcomes uncertain. | Pause then majority service. | INV-01/03 | Old leader returns as follower. | T-004/T-024 |
| F-03 — Healthy cluster; two crashes | No quorum; no new commit. | No new GET/write; local status. | INV-03/04 | Restart at least two intact directories. | T-019/T-023 |
| F-04 — Active replication; slow network | Correlated timeout and retry; elections possible. | Progress only with timely delivery. | INV-01/05 | Remove delay; reelect if needed. | T-020 |
| F-05 — RPC in flight; message loss | Retransmission does not change logical effect. | Reduced; no guarantee without delivery. | INV-02/06 | Restore network and catch up. | T-003/T-020 |
| F-06 — RPC in flight; duplication | Votes, appends and chunks are idempotent. | Normal if majority communicates. | INV-01/02 | Ignore duplicates using correlation and indices. | T-006/T-015 |
| F-07 — Leader change; reordered response | Ignore obsolete progress, observe a higher term. | Normal on the new majority. | INV-05 | New attempt with current generation. | T-006 |
| F-08 — Three nodes; 1 versus 2 partition | Side 2 elects/continues; isolated node cannot complete new barriers started after isolation. | Majority only. | INV-01/03/04 | Heal and replace uncommitted suffix. | T-019/T-021 |
| F-09 — Stopped node; restart | Follower recovery; no local client reads. | Other two available. | INV-04/06 | Replay committed then sync from leader. | T-014 |
| F-10 — Isolated leader; returns after election | Step down on higher term; no committed overwrite. | New majority. | INV-02/03 | Reconcile log. | T-006/T-019 |
| F-11 — Persistence active; write/Sync fails | Node enters fatal-storage; no positive ack. | Only if other two operate. | INV-06 | Fix cause and restart with recovery. | T-013 |
| F-12 — WAL near cap; ENOSPC | Local physical quota; stop without deleting committed data. | Majority if two directories are healthy and host space remains available. | INV-04/06 | Free only verified inactive artifacts. | T-026 |
| F-13 — Restart; incorrect CRC | Fail closed; quarantine directory. | Two healthy peers if available. | INV-04/06 | Verified manual restore, never skip records. | T-013/T-016 |
| F-14 — Admitted request; client disconnects | Remove waiter, never cancel command. | Cluster continues. | INV-04 | Retry same identity and payload. | T-012 |
| F-15 — Commit/apply; response lost | Uncertain client outcome, retained session result. | Cluster available. | INV-04/06 | Retry recovers latest result without another effect. | T-011/T-012 |
| F-16 — Three processes on one Mac; host failure | All unavailable; no physical independence. | None. | INV-06 (conditional) | Recovery only with intact persistent data; power loss unverified. | T-023 |

## Separate safety and progress

A node may believe it is leader during a partition but cannot acknowledge new operations without a quorum. Two leaders in the same term are forbidden; leaders of different terms may temporarily coexist as local beliefs. Test the first fact through complete traces and the second through failed barriers on the isolated side. No deadline authorizes applying an uncommitted write.

## Implemented local storage fault evidence

[M03](milestone-m03.md) verifies partial writes, Sync/read/close/inspection errors, torn final frames, complete corruption, failed bootstrap publication and process termination around write/Sync. Unknown append outcomes remain unknown; complete surviving bytes can be recovered without proving prior acknowledgment. No local recovery applies speculative entries or falls back on corruption. These are process-crash/live-OS observations, not OS crash or power-loss tests; full distributed scenarios stay open.

## Implemented M05 election faults

[M05 evidence](milestone-m05.md) exercises split votes, message loss/delay/duplicates/reordering, partition/heal with an isolated old leader, model crash after vote Sync/before reply, restart and incompatible second-vote rejection. Storage failures stop voting, including when discovered during shutdown; workers/LOCK are not abandoned to hide a failed wait. Higher terms from old valid replies are still persisted. Healthy heartbeat progress and same-term Election Safety are finite observations. The broad GET/write/replication scenarios above remain later work; no OS/power fault or physical availability guarantee is added.

## M06 replication failure evidence

[M06 tests](milestone-m06.md) cover loss/delay/duplication/reordering, divergent tails, restart after suffix Sync before acknowledgment and real WAL frame cuts. The oracle checks durable disk prefixes, not merely messages sent. Old-generation progress is ignored but valid higher terms persist. Sync/uncertain storage failure is fatal without a replica ack; known pre-write proposal quota rejection is retriable. Complete unacknowledged surviving frames can recover, with no inferred commit or application. OS/power faults remain outside this evidence.

## M07 commit/apply failure evidence

[M07](milestone-m07.md) tests isolated old leader without new quorum commit, majority election with retained ghost prefix, checkpoint Sync errors, blocked apply with newer commits, canceled delivery, application panic and fresh restart. Domain-negative CAS advances LastApplied; infrastructure failure does not authorize retries on an uncertain live map. A complete unacknowledged checkpoint may recover; only its covered prefix is rebuilt. Normal stop drains known committed work, fatal stop rejects admission before waiting for accepted effects. No external exactly-once/OS/power-fault guarantee.

## M08 HTTP uncertainty

[M08](milestone-m08.md) distinguishes proven pre-record exclusion from possible append. Timeout/disconnect after that boundary cannot cancel replication or committed apply, nor prove failure. Observed leadership loss before completion authorization is unknown. Isolated leaders cannot confirm new writes without quorum. A response can be lost after apply; the single-attempt test client reports unknown and does not retry. Repeated DELETE is a new effect/result until M11; later sessions remain required. HTTP shutdown cancels bounded waiters before the existing committed drain and lock release. No new process-crash, OS-crash or power-loss guarantee.

## M09 process-crash boundary

[M09](milestone-m09.md) exercises abrupt follower kill, continued majority writes, follower restart/catch-up, abrupt leader kill/new election, then killing all three and restarting intact directories. A separate SIGTERM interrupts a pending write after WAL growth without quorum: its response is unknown, safe committed state replays and the speculative key is absent before a later legal commit. Startup rejects duplicate ownership, repeated bootstrap and complete corruption without reset or fallback. These are non-Byzantine process crashes with the OS/filesystem alive, not independent machines, OS crash or power loss. Missing a durable majority or losing the shared SSD invalidates preservation assumptions. No unknown request is automatically retried.

## M10 stale-reader and delayed-result evidence

[M10](milestone-m10.md) tests a fully isolated old leader after dropping pending traffic, a newer majority write/read, and a new old-leader read that never commits/applies/completes. Healing demotes and supersedes its receipt. A separate already-committed pre-isolation result may still complete; the legal past quorum is not revoked. Gated apply tests delay a read while a later write commits, proving exact-slot result capture; cancellation/higher-term loss gives unknown while committed apply still finishes. Proposal/checkpoint storage failures cannot expose values. Real HTTP minority GET times out unknown, follower GET is not_admitted, and post-crash reads use new quorum barriers. No local fallback, lease, safe mutation retry or physical-host independence.

## M11 response loss, duplicates and profile mismatch

[M11](milestone-m11.md) drops a real successful CAS response only after the production handler authorizes it, then changes leader and retries the same logical identity. The new leader returns the original result/index without another effect. Concurrent duplicates, incompatible reuse, cached failed CAS after state changes, cancellation during committed apply and shutdown/replay are checked. A fully isolated leader cannot answer even a locally cached retry without a new quorum. Seeded partition/heal/replay oracles preserve committed history; real child processes exercise follower, leader and all-process kills. Profile mismatches fail before replay or HTTP admission; absence of a v2 response acknowledgment is unknown, not evidence of exclusion. No cache can resolve a request without an available committed path, no session eviction is used to fake retention, and OS/power/host-loss limitations remain unchanged.

## M12 fault evidence

[M12](milestone-m12.md) adds local diagnostics and an explicit simulator separate from the server. Observations/logs never authorize commit, apply or client responses and do not change the algorithms. V2 sessions, exact-slot GET, atomic CAS and fresh-quorum retry remain unchanged; no v1 migration. Simulation uses actual core/M02/WAL codecs, a permanent committed ghost and per-index result comparison; replay checks every event against saved choices. ProcessCrash retains completed unsynchronized writes; SystemCrashModel explores all/synced survival only in memory. Incomplete traces are inconclusive. No actual OS/power crash, snapshots or compaction; M13/M14 gates retained. Operational specifications are in [faults](fault-injection.md) and [diagnostics](observability.md).

## Planned, unexecuted snapshot faults

The [pre-M13 matrix](pre-m13-review.md) assigns capture errors, header/payload/Sync, bad digest/version, generation/CURRENT rename, directory fsync, RAM/writer handoff, cleanup, stale epochs, updated vote, lagging followers and dedup restart to T-015/T-016/T-026. All snapshot rows are NOT RUN. ProcessCrash/SystemCrashModel remain separate; no actual OS/power crash. If CURRENT rename succeeds but its barrier fails, retain both generations, no acknowledgment/rollback; corrupt authority fails explicitly. M12 remains a finite model rather than a general linearizability proof.

## M13 Phase A isolated errors

[Phase A](milestone-m13-preliminary.md) tests truncated/corrupt snapshot framing, invalid lengths/counts/versions, nonaliasing copies, inconsistent metadata, freeze before completion, copy cancellation/shutdown and control panic. No write/delete/install effect. Worker never interrupts accepted Apply/callback work to fake shutdown completion; expired waits do not transfer ownership. Trusted calls must terminate like Machine.Apply. Actual generation/CURRENT/cleanup crash and runtime token/epoch tests remain future T-015/T-016. No new OS/power guarantee.

## M13 Phase B — 23 November 2026

The [Phase B checks](milestone-m13-persistence.md) distinguish partial writes/errors, ready gen-N and CURRENT selection, uncertainty after rename attempt and process exit with OS alive. Errors never return success; failed owner, candidates and previous generations retained; no recovery fallback. Only a structurally incomplete final WAL tail is repairable after validation; complete corruption is fatal. Cleanup/switch/installation and OS/power crashes unverified. T-015/T-016/T-026 remain open.

## M13 Phase C — 23 November 2026

[Phase C](milestone-m13-runtime-recovery.md) is RUNTIME RECOVERY PHASE COMPLETED: RecoverCommitted restores S and applies only S+1..C through M02, then drains/closes the isolated worker before a fresh applier at C. WAL and snapshot validated under continuous LOCK. Startup is explicit through node.StartAPIWithSnapshotRecovery for v2; ordinary StartAPI/CLI retain the base-zero guard. No fallback on corrupt CURRENT/snapshot. KV/sessions, hard state and A=L=C verified with follower/leader/all-process crash/restarts. C-01/OQ-05 confirmed; recovery C-02/OQ-01 subset verified, overall C-02/C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open: compaction, cleanup and InstallSnapshot unimplemented. M13 PARTIALLY COMPLETED, M14 not started.

## M13 Phase D — 23 November 2026

[Phase D](milestone-m13-compaction-preliminary.md) is ISOLATED COMPACTION PHASE COMPLETED: approved base-S representation, candidate from actual isolated apply and field-by-field proof against full replay. Publication/recovery reuse B/C in test directories; sources and previous generations retained, no WAL repair in D proofs. PrepareCompaction is memory-only; private orchestration has no runtime callers. StartAPIWithSnapshotRecovery unchanged. C-01/OQ-05 confirmed, isolated C-02/OQ-01 evidence added; overall C-02/C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016, T-026/AC-026/NFR-006 open. InstallSnapshot, live compaction, GC and prefix deletion unimplemented; M13 PARTIALLY COMPLETED, M14 not started.

## M13 Phase E — 23 November 2026

[Phase E](milestone-m13-installsnapshot-preliminary.md) is **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: dormant receiver/controller, existing M04 chunks, real M05 term/vote persistence, coherent local suffix, B publication under continuous LOCK, fresh KV/sessions and apply epoch, correlated final ACK and deterministic suffix catch-up verified in isolation. No ordinary node/service/server/transport integration. C-01/OQ-05 confirmed; isolated C-02/OQ-01 and C-03 evidence added, overall both CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. Runtime InstallSnapshot, live compaction, GC and prefix deletion remain unactivated; M13 PARTIALLY COMPLETED, M14 not started.

E distinguishes memory-only receipt, validated image, durable generation, CURRENT selection, adopted writer, installed memory and final ACK. Tests inject all 16 B publication cutpoints, 12 partial-write/Sync/Close/corrupt-reread combinations, four handoff errors and three actual child exits before/after publication/memory. Restart respects CURRENT, never falls back on corruption, and preserves local term and session results. A partially received image disappears on restart; a published image with lost ACK is resolved idempotently. No cleanup/GC, OS reboot or power interruption is exercised.

## M13 Phase F — 29 November 2026

[Phase F](milestone-m13-installsnapshot-runtime.md) is **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Only node.StartAPIWithInstallSnapshot(v2) enables RPC installation/fallback on prepared directories; ordinary startup/CLI and Phase C recovery remain unchanged. Actual temporary three-node RPC catch-up, lost final ACK, pending-RPC failover, single-child crash/restart, session retries and concurrent worker/lifecycle handoff are verified. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY. Full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 remain open. M13 PARTIALLY COMPLETED; M14 not started. No live compaction, WAL prefix deletion or GC; all generations retained.

F exercises real RPC loss after installed response generation, failover with that response pending, one follower process kill/restart and deterministic service errors before generation, after publication, after memory and before ACK. A blocked real old worker must drain before publication. Corrupt selected CURRENT or source image fails closed; no fallback. Accepted disk work outlives canceled waiters; shutdown cannot release ownership before completion. File/namespace cutpoints from B–E remain separate regressions, not claims of every fault over HTTP or physical OS/power durability.

## M13 Phase G — 29 November 2026

[Phase G](milestone-m13-live-switch.md) is **CONTROLLED LIVE SWITCH PHASE COMPLETED** in private temporary test directories only. Explicit StartAPIWithLiveSwitchForTesting plus SwitchGenerationForTesting captures actual S, prepares detached rows while events continue, then publishes the final current hard state and full S+1..N suffix under continuous ownership. Live maps/worker/cursors/epoch are preserved, not restored to S. All generations remain retained. Defaults, automatic triggers, prefix deletion and GC stay disabled. C-01/OQ-05 confirmed; C-02/OQ-01 and C-03 overall CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

G tests 16 publication cutpoints through the shared writer, 12 file failure combinations, service errors around adoption, three isolated process exits and an actual follower-child exit after publication in a three-node cluster. Cancellation before publication preserves old selection; an uncertain accepted publication is resolved by CURRENT. Process-crash evidence is not OS/power/SSD durability. No cleanup error is simulated as proof of a collector that does not exist.

## M13 Phase H — 29 November 2026

[Phase H](milestone-m13-gc-preliminary.md) is **BLOCKED at execution; the authorized read-only planner is implemented and verified**. G and ADR-005/ADR-010 still require an approved retention/eligibility policy; this assignment forbids inventing it. InspectGC/RevalidateGC inventory dependencies, protect declared references and detect stale/corrupt/unsafe observations, but AuthorizedDeletes is always empty. No executor, actual WAL removal, GC runtime or trigger. C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/AC-015/FR-015, T-016/AC-016/FR-016 and T-026/AC-026/NFR-006 open. M13 PARTIALLY COMPLETED; M14 not started.

H exercises observation faults, changed CURRENT/WAL/inode/root, unknown references, corruption and path/symlink/hardlink/special-file refusal in synthetic temporary roots. It does not inject unlink, partial deletion, directory Sync or crash-after-GC faults because no executor is authorized. Read-only planning/recovery-before-after-planning is not deletion safety; A–G process-crash regressions do not prove OS/power behavior.
