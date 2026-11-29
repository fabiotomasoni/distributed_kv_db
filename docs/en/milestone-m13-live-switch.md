# M13 Phase G — Controlled non-destructive live switch

[Index](README.md) · [Italiano](../it/milestone-m13-live-switch.md)

**29 November 2026 — CONTROLLED LIVE SWITCH PHASE COMPLETED. Overall M13: PARTIALLY COMPLETED. M14 NOT STARTED.** Clean entry revision `b9b1008`, with Phase F already recorded by the owner. No commit performed in this assignment.

## Official scope, Phase F review and authorization

The [roadmap](implementation-roadmap.md), read in both languages, assigns atomic snapshot generations, installation and compaction to M13 with T-015/T-016/T-026 subsets. M14 retains the independent general checker/property gate. Reviewed both [pre-M13 reviews](pre-m13-review.md), Phases [A](milestone-m13-preliminary.md), [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [E](milestone-m13-installsnapshot-preliminary.md), [F](milestone-m13-installsnapshot-runtime.md), ADR-005/ADR-010, canonical v2/wire, filesystem/CURRENT, applier, WAL, Raft/session and M12 contracts.

Phase F provides actual controlled RPC, term persistence, paired handoff, replication and process-restart evidence; it leaves deletion/live compaction unactivated. The approved pre-M13 contract already defines a detached S capture, a distinct final I/O barrier, final local hard state/suffix, unchanged live maps and generation tokens. Thus no new format or fundamental decision is required. This assignment authorizes testing that exact non-destructive switch after isolated proofs. **Pre-code decision: controlled temporary-directory implementation permitted**, first local barrier/fault verification, then three-node tests. No gate is silently closed. Initial C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open.

## Components, files and effective activation

New production files: `internal/raft/live_switch.go`, `internal/snapshot/live.go`. Modified `internal/raft/service.go`, `application.go`, `snapshot_runtime.go`, `internal/snapshot/memory.go`, `internal/wal/snapshot_source.go`, `internal/node/node.go`; comments in `internal/snapshot/persistence.go`, `internal/wal/snapshot_transition.go`. New tests: `internal/raft/live_switch_test.go`, `internal/snapshot/live_test.go`, `internal/node/m13_live_switch_test.go`; extended the existing `internal/node/m13_process_test.go` child helper. B publisher, WAL codec/replay, M01/M02 semantics, protocol fixtures, public HTTP/configuration/CLI and dependencies unchanged.

Activation requires **node.StartAPIWithLiveSwitchForTesting(v2)** and an explicit **SwitchGenerationForTesting(ctx)** request. New service options require the configured directory, storage-owned directory and explicit test root to resolve to the same descendant of a permitted temporary root. Resolve symlinks before checking; reject the temporary root itself, workspace/user roots, absent recovery/install/profile capabilities or an observer without G activation. No implicit bootstrap, migration, public HTTP endpoint, periodic trigger or automatic threshold. StartAPI, F-only InstallSnapshot startup and C-only recovery do not enable G. Empty-snapshot/base-zero v2 WAL-only storage is supported; legacy v1 is not reinterpreted.

One request slot, one detached preparation and one result buffer bound admission. A finite trusted test observer can gate named stages only in this explicitly guarded mode; it is not a production fault switch. All earlier generations, source WALs, snapshots and failed staging/control files remain. CURRENT is still the sole manifest, atomically replaced by the existing approved protocol; IDENTITY is unchanged and no third per-generation manifest or historical-manifest format is invented.

## Capture barrier and concurrent preparation

The service owner parks the SAME M02 worker and consumes every real completion already accepted, proving **A=ScheduledApplyIndex=worker cursor=S**, with S<=C and actual term[S]. Commit alone is not a capture cursor. Capture copies KV and complete sessions together inside that parked owner, including client/sequence/fingerprint/kind/original CAS results. A narrow transparent diagnostic wrapper exposes the same snapshot Machine only inside trusted parked inspection; it does not create a second worker or map owner.

Release the barrier before encoding. A single finite background preparation operates only on detached rows, encodes canonically and decodes its own output. The service resumes normal append/replication/commit/apply/vote/timer events during this preparation. Tests explicitly hold capture.released, then execute PUT, DELETE, successful CAS, deduplicated CAS retry and logged GET, advancing C/A/N beyond S. No file is published from an arbitrarily timed WAL copy.

The capture's Phase A machine-domain epoch remains 1 for a fresh/restored Machine. Separately remember/check the core's logical applyEpoch before the final barrier. F installation increments that epoch because it replaces the machine; G does **not**, because its live machine is preserved. Incoming InstallSnapshot and G are mutually exclusive: reject a G request during staged receipt, and refuse snapshot effects while G is active, after still processing valid real M05 term effects. Partial/stale work cannot swap a new machine under an old capture.

## Final WAL barrier, suffix and hard state

Before publication the owner rechecks cancellation/lifecycle/failure, no pending persistent effect, current boundary/term, actual applied progress and remembered epoch. A term/role change during preparation does not itself invalidate a committed capture: final current local term/vote must be published, not those from capture time.

The serial service has completed every previous synchronous effect. It stops processing new persistent events; Store.TransitionSnapshot takes WAL.mu across final State cloning, publication and writer adoption while retaining the SAME stable LOCK. This is a distinct final storage barrier after capture. Freeze updated term, vote, C,N and all canonical entries. Queued requests have not been acknowledged as persisted and later append on the new writer. The existing live worker may finish accepted entries during file I/O; those entries are all retained above S and completions are consumed afterward.

B's generationWAL validates term[S] and builds exactly base S/termS, initial sequence 1 with **current** local hard state/commit S, every S+1..N transaction and final checkpoint C. S+1..C remains committed replay; C+1..N stays available and speculative. Logical indices/terms do not move; physical generation/sequence may change. Main local proof captures S=3, then advances A=C=8,N=9 and term/vote to 6/n3 before publication, retaining every suffix byte and original successful/failed CAS row. Another actual-core election during preparation transitions follower→candidate→leader and commits a new-term noop before switching; updated term/vote/role/cursors survive.

## Publication states, live adoption and lock order

States are distinct: detached capture → encoded/validated candidate → synchronized generation → CURRENT-selected generation → adopted writer/core, with old generation retained. PublishCaptured borrows LOCK and rereads the selected source without WAL repair, checking final sequence/base/hard state/C/N. It invokes the **sole existing B publication protocol**: peak reservation; new gen-N.tmp; complete snapshot/WAL writes, Sync, Close and reread; staging fsync; generation rename/root fsync; canonical CURRENT.tmp write/Sync/Close/reread; CURRENT rename/root fsync. gen-N still contains only snapshot and wal. No alternate writer, format or highest-generation fallback.

After publication Store adopts the selected descriptor/state/tokens and checks old-writer Close. The owner verifies actual image/base/hash-equivalent bytes, C,N and local hard state. Then updates only core base/suffix lookup and generation/sequence. **Role, term/vote, proven replication progress, LastApplied, ScheduledApplyIndex, applyEpoch, live worker/maps and result waiters stay intact.** Never restore maps to S or replay their prefix. Subsequent ordinary writes, reads and completion fences use the new writer with unchanged quorum/apply requirements.

Lock order is serial service owner → bounded applier Park/inspection/Release (capture only), then later serial owner → WAL.mu/stable LOCK → single borrowed publisher. No Raft/map/global mutex spans encoding, waits or filesystem calls; no unlock/relock ownership gap. Publication pauses event advancement on the existing serial I/O adapter rather than claiming concurrent writes to both files. Syscalls can block; this is not a universal bounded-latency or cancellable-I/O guarantee. No busy waiting.

Before CURRENT rename old selection is authoritative; afterward actual surviving CURRENT selects new. Failed Sync/Close/rename/reopen/adoption poisons/stops participation, retains evidence and returns no success; no memory rollback or old-state serving after uncertain publication. Pre-barrier/capture/preparation/cancellation errors leave old selection and can return safely. Accepted publication runs to completion or failure even if the caller/shutdown stops waiting. Shutdown joins the finite preparation, networking and accepted apply/I/O before releasing ownership; a deadline reports incomplete waiting. Recovery C still completes before listeners.

## Transfers, readers and replication safety

Existing metadata readers receive detached immutable State/image copies or serialize behind WAL.mu. A live switch invalidates old ordinary AppendEntries active correlation; delayed higher-term replies still use M05 persistence, but an obsolete append cannot prove new progress. Preserve match already proven; never advance it because a local snapshot exists. nextIndex<=new base requires actual InstallSnapshot.

An already-started snapshot flight pins its **original** immutable image/ID/source generation. G explicitly authorizes that same flight against the new active generation without changing its content. Term and exact RPC correlation still apply; an unrelated generation change has no such authorization. Old final ACK proves only the old boundary; obsolete/resume still requires verified append before match. If the old transfer ends below the new base, the next required transfer uses the newly published generation, followed by ordinary suffix replication. All old files remain physically available throughout; no reference-count GC is implemented.

The three-node pin test holds and drops the old installed response, switches the leader to a later boundary, verifies the pinned file remains byte-identical and no premature remote match, releases the old flight and observes the follower install the required newer image and converge. This establishes bounded switch/replication evidence, **not deletion safety**.

## Tests, recovery equivalence and faults

Fourteen new top-level functions, including one crash child helper: seven Raft, three snapshot and four node tests, with finite table cases. Channel barriers/explicit events establish ordering; ticker polling has deadlines and is not the only synchronization. Tiny synthetic histories, at most three ordinary nodes or one isolated child at a time.

| Test group | Observed evidence |
|---|---|
| Capture/preparation | Real applied S, later PUT/DELETE/CAS/read/retry and WAL append/commit/apply, updated term/vote; same worker/app object/cursors/epoch after switch. |
| Recovery comparison | Direct previous generation vs published compact generation: all KV bytes, session rows/sequence/digest/kind/cached results/indexes, C/A/scheduled, hard state, boundary, N and byte-exact committed/speculative suffix. Repeated reopen gives identical logical rows; speculative key excluded until legitimate commit. |
| Admission/lifecycle | Concurrent second switch ErrFull; G disabled in F/default; temporary-root guard; cancellation/shutdown during preparation, capture/pre-storage errors, no changed CURRENT. |
| Publication | All 16 B cutpoints through PublishCaptured, checking old/new selection and intact sources; 12 snapshot/WAL/CURRENT.tmp partial ENOSPC/Sync/Close/corrupt-reread faults; corrupt CURRENT, stale final view, profile and reserved-quota refusal. |
| Runtime failure | generation.published/writer.active errors produce no acknowledged generation, stop and recover selected new CURRENT with local term/vote/commit. |
| Isolated process exits | Owned child exits before-storage, generation.published or writer.active; old/new selection correct; original files and full KV/session recovery preserved. |
| Distributed A/B | Two active nodes prepare/switch while confirmed operations continue; third lagging node joins and actually installs the needed image via RPC; all three restart and preserve read/CAS results. |
| Pinned transfer | Actual pending old HTTP install response across leader switch; immutable old image, lost ACK, required newer transfer and ordinary catch-up. |
| Distributed C | Shutdown/permanent loss of leader while preparation is gated; canceled generation never selected, remaining pair elects and preserves committed/session state. |
| Distributed D | Two parent nodes plus follower child; actual RPC recovery, explicit child switch and exit after publication; inspect/reopen CURRENT, restart, continue replication and original CAS/fresh GET. |
| New election | Actual core/service election and durable local noop/commit during preparation; local switch preserves new leadership/hard state. |

G extends B–F seams rather than inventing M12 snapshot manifest actions. Existing M12 saved-seed replays and first-divergence checks remain regressions. New fixed-input traces use named cuts/observable event order, not fresh random fault choices. Comparisons fail at their first differing row/metadata assertion; unknown/canceled wait is never treated as proof of non-publication or failed client mutation. Client operations retain ordinary completed/not_admitted/unknown semantics and fresh quorum/fence for retries. Full combinations of arbitrary faults/interleavings are unproved.

## Executed checks, race and coverage

Targeted G barrier/publication/process and three-node suites passed, then full M01–M12/M13 A–G regression passed with coverage, GOMAXPROCS=2, serial packages and 90 s/package timeout. Full times: node 28.776 s, raft 1.567 s, snapshot 9.909 s, snapshotinstall 1.966 s, wal 1.069 s and server 8.524 s. Logs/profile are temporary: /tmp/quorumkv-m13g-full.log and /tmp/quorumkv-m13g.cover. All fourteen new top-level functions/table cases were included; the child helper runs only under its private environment.

Complete targeted race passed: raft 7.855 s, node 32.284 s, snapshot 18.029 s, snapshotinstall 5.308 s, wal 3.253 s, applier 1.218 s, committed 2.227 s, storagefs 2.424 s, transport 1.573 s. Gofmt, go vet, darwin/arm64 build, canonical checker, dependency/scope checks and git diff --check passed. Existing Go codec/reader/wire tests verify fixtures separately; the Python arithmetic checker is not itself a recovery proof. go list -m all returns only this module; no go.mod/fixture/config/CLI change, new dependency or go.sum. HEAD remains b9b1008.

Union statement coverage deduplicating blocks imported across packages: raft 86.3%, node 83.2%, snapshot 88.4%, snapshotinstall 82.8%, wal 83.8%, applier 95.1%. New live_switch.go 78.6% (136/173), snapshot/live.go 92.9% (13/14). Coverage measures executed statements, not formal safety or untested deletion behavior.

Bilingual structural check: 150 Markdown files, 74 language pairs, 2297 relative links, 142 tables, 44 identical non-Mermaid technical examples; no links/fences/table/section-count/ID/technical-block parity error. Inventory 63 internal production Go files and 85 test files. Semantic review aligns effective activation, official criteria, failure models, status and GC prerequisites. Existing caps remain 4 MiB dataset, 10000 keys, 16 KiB value, 1024 sessions, 8 MiB image/WAL including 512 KiB consensus reserve and 32 MiB directory including 64 KiB control reserve. No RSS/CPU/physical SSD-space or sustained-cleanup measurement is claimed.

## Gates and official criteria

| Criterion / original objective | A–F evidence plus G addition | Final classification |
|---|---|---|
| T-015 / FR-015 / AC-015: far-behind follower installation with chunk retries and term change; image hash, sessions, final indexes | A–F codec/capture/persistence/suffix/reconciliation/controlled RPC. G adds live base change, pinned old transfer, newer image catch-up, real restart/session continuation and term changes while preparing. | Controlled switch/replication subset verified; **full OPEN** for the complete combined failure/snapshot cycle acceptance. GC is not required for these transfers. |
| T-016 / FR-016 / AC-016: stop at every publication/cleanup cutpoint; recoverable generation after each | B–F isolated/runtime publication/process evidence; G actual live writer/core switch, final hard state, 16 publisher cuts, I/O faults, service and process boundaries. | **OPEN**: deletion/cleanup/GC not implemented or tested. Successful switch does not authorize removing old sources. |
| T-026 / NFR-006 / AC-026: dataset/queue/simulated-disk quotas with deterministic errors, RSS, CPU, peak-space evidence | A–F logical caps/reserve/bounded flights; G single preparation/request bound, old+new+staging reservation and pre-write refusal with all residues retained. | **OPEN**: complete runtime quota/blocked-cleanup matrix and measured RSS/CPU/physical peak report remain. Retaining everything does not prove sustainable space usage. |

C-01/OQ-05 **confirmed/RESOLVED**: no version/fixture changes. C-02/OQ-01 gains verified temporary live publication/LOCK/writer/process-recovery subset; overall **CONDITIONALLY READY**, cleanup and stronger fault models unverified. C-03 gains actual capture/final barrier, preserved live maps/cursors, hard state and pinned-transfer evidence; overall **CONDITIONALLY READY** for full cycle/deletion safety. Codec, isolated/runtime recovery, isolated compaction/install and F RPC remain distinct from G switch, and all are distinct from unimplemented deletion/GC. No formal proof follows from finite tests.

## Verifiable future garbage-collection plan — no deletion

Three separate invariants: **switch safety** preserves recoverable state across selection/adoption; **replication safety** preserves the ability to catch up lagging followers; **deletion safety** proves that removing a specific file cannot invalidate either property. G has bounded evidence for the first two only. Every old generation remains retained; “not CURRENT” is never sufficient evidence of deletability.

| Future prerequisite | Evidence/decision required before any delete |
|---|---|
| Authoritative recoverable selection | Validate CURRENT/identity/profile and every referenced image/WAL; repeat committed/session recovery, no fallback from corruption. |
| Retention policy | Explicit approved ADR/assignment must define eligible generations and minimum retained recoverable/installable sources. No new numeric/age rule is chosen here. |
| No old writer | Final switch/adoption and checked Close complete; no pending old generation token can authorize I/O/ack. |
| No active reader/transfer dependency | Enumerate synchronized pins/references or prove complete immutable disconnection; prevent new acquisitions while deciding; prove source availability and identity throughout transfer. No GC reference implementation added now. |
| Raft suffix and follower recovery | Preserve sentinel and every necessary committed/speculative entry; remote match is not inferred from local presence; retain installable source for lagging peers. |
| Failure-safe cleanup | Future temporary-directory tests at before/after unlink and parent fsync, EIO/ENOSPC/Close/shutdown and process exits; recovered selection and follower catch-up must still pass without rollback. |
| Space and uncertainty | Count all active/pinned/old/staging/control bytes; stop/refuse when capped; a cleanup error never permits deleting active data or claiming physical APFS space reclaimed. |

A future authorized phase must first specify and review these decisions, then test publication→reader release→eligibility→deletion→directory sync cutpoints and repeated recovery/client results in small directories. OS/power faults remain outside the verified process-crash model. This is a plan with observable passing conditions, not permission, a collector or proof that an old file is removable.

## Issues, guarantees, budget and decision

Phase F review found no blocking defect in its recorded scope. G adds the required transparent parked capture wrapper, final local-view publication and opt-in generation binding for pinned old transfers; it does not silently relax F correlation for unrelated generation changes. Initial local tests correctly rejected nonprivate test-directory permissions; their owned roots were set to 0700, preserving the storage check. No fixture or older requirement was changed to mask an error.

Verified within executed bounds: actual same-prefix KV/session capture, later suffix/hard-state preservation, checked recoverable publication/adoption, no live rewind/reapply, retained sources, continued quorum/client semantics, follower catch-up and process recovery. Not demonstrated: deletion safety/GC, automatic compaction, arbitrary liveness/interleavings, independent M14 checker, complete resource/performance report, OS crash/reboot, physical power-loss durability or shared-SSD failure. File.Sync/rename/APFS and process exits do not prove those physical models.

Additional budget **€0**, existing Go 1.27.4 darwin/arm64 standard library/Homebrew installation, offline module settings and temporary caches. Owned M5/32 GB Mac, GOMAXPROCS=2, serial packages, 90 s/package cap, short operation/child deadlines, very few switches/small snapshots and generations. No cloud/download/payment/GPU/mandatory Docker/VM, stress, massive SSD writes, OS crash, power experiment or leftover cluster. Only temporary private directories may activate G.

**Phase G: CONTROLLED LIVE SWITCH PHASE COMPLETED. M13: PARTIALLY COMPLETED.** C-01 confirmed; C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open. Explicit temporary test startup/request enables live switch and F transfer; defaults, automatic triggers, WAL prefix deletion and GC remain disabled. Switch and follower-recovery safety have bounded evidence; deletion safety remains unproved. No known blocker within the completed scope. Next work requires new authorization for the GC/retention/deletion plan and remaining acceptance evidence; M14 not started. No Git commit.
