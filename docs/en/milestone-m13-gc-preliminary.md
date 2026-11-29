# M13 Phase H — Read-only GC planning and retention gate

[Index](README.md) · [Italiano](../it/milestone-m13-gc-preliminary.md)

**29 November 2026 — Phase H: BLOCKED at execution; non-destructive planner implemented and verified. Overall M13: PARTIALLY COMPLETED. M14 NOT STARTED.** Clean entry revision `6ccf643`. No Git commit.

## Scope, Phase G review and authorization decision

The [roadmap](implementation-roadmap.md) assigns snapshot generations, installation, compaction and T-015/T-016/T-026 subsets to M13; M14 retains the general independent checker. Reviewed both roadmaps, [pre-M13 review](pre-m13-review.md), Phases [A](milestone-m13-preliminary.md), [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [E](milestone-m13-installsnapshot-preliminary.md), [F](milestone-m13-installsnapshot-runtime.md), [G](milestone-m13-live-switch.md), its GC plan, ADR-005/ADR-010, canonical v2, CURRENT, filesystem, WAL/recovery, writer/readers and transfer ownership.

Initial C-01/OQ-05 confirmed; overall C-02/OQ-01 and C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open. G has bounded switch/replication evidence with all source files retained; it explicitly does not prove deletion safety.

**Pre-code decision: planner authorized; executor not authorized without a defined retention decision.** The assignment explicitly allows only the non-destructive planner when fundamental decisions are missing. G's GC prerequisite says an approved ADR/assignment must define eligible generations and minimum retained recoverable/installable sources; no numeric/age rule was chosen. ADR-005 and ADR-010 repeat that GC/deletion require an approved retention policy and independent unlink/fsync/crash evidence. This H assignment requires using the approved policy and forbids inventing one; it does not supply that missing policy.

The older storage procedure's “only then delete the previous generation” specifies necessary ordering after publication, not sufficient eligibility, last-known-good treatment, source retention or reference-release rules. Likewise “temporaries can be removed after validation” is not an abandonment/pin protocol. These statements cannot override G's explicit unresolved policy prerequisite. **No TTL/count/disk-pressure rule is introduced; no file is authorized for deletion.** Completing the allowed planner does not resolve the execution gate.

## Components and actual changes

Created `internal/snapshot/gc_plan.go` and `internal/snapshot/gc_plan_test.go`. No existing production source or runtime startup/service/transport/writer/pin code changed. Public internal Go functions InspectGC and RevalidateGC are dormant read-only tools, restricted to private local APFS temporary roots; no CLI/HTTP entry point, automatic trigger, executor, unlink API, new persistent format, migration, fixture or dependency.

InspectGC returns structured GCPlan: observed generation; root/file device/inode/mode/size/modification identity; IDENTITY/CURRENT whole-file digests; complete bounded known inventory; decoded generation indexes/hard state/checkpoint/physical sequence; full logical committed-state digest; explicit dependency edges, keep reasons, unresolved blockers, conditional potential items and an observation checksum. **AuthorizedDeletes is always empty.** Potential means prerequisites remain unproved, never executable permission.

Updated only pertinent bilingual indexes, storage/formats/architecture/replication/failure/testing/criteria/traceability/development/roadmap/ADR status and these two reports. Historical reports remain scoped to their phases.

## Dependency graph and actual storage model

CURRENT is the sole checksummed authoritative manifest and references one gen-N with snapshot/hash/base. IDENTITY binds v2 node/cluster/config; LOCK is a stable cooperative inode, whose presence does not establish who owns it. A generation has exactly snapshot and wal, not separate physical WAL segments or historical per-generation manifests. The WAL contains local current term/vote, physical sequence, commit checkpoint, contiguous suffix and speculative entries. A filename or older generation number alone proves nothing about dispensability.

The planner records CURRENT→selected generation→snapshot/WAL edges. CURRENT.tmp, when valid, has a separate **unpublished intent, not authority** edge; its target is protected. Recognized gen-N.tmp is incomplete/unpublished evidence, even if its two files parse; no highest-generation selection or fallback. Unknown files/directories, noncanonical names, extra children, corrupt/missing control files, damaged snapshots/WAL and unresolved references are preserved and block useful eligibility analysis.

Declared synthetic references distinguish writer, reader, InstallSnapshot, recovery, retention and publication. They add protection reasons/edges to the relevant generation and files. Unknown kinds/targets are blockers. The active generation always retains its image, hard state, committed and **speculative** suffix. A nonselected generation with later base/commit/last data than CURRENT receives an uncovered-history reason, not an age-based candidate. Other valid nonselected unreferenced generations can be listed only as conditional potential items requiring retention, committed-history/suffix inclusion proof, coordinated reference revalidation and an approved deletion/fsync protocol.

## Retention and references: what is and is not established

There is **no sufficiently defined approved retention policy** to apply. Current behavior preserves everything pending that decision; this is a conservative outcome, not a newly invented permanent retention rule. No minimum generation count, TTL, last-known-good fallback, automatic evidence quarantine deletion or pressure-based eviction is inferred. Corrupt CURRENT never selects an older image even when retained.

GCReferences.Known/Epoch/Items describe a **caller-declared synthetic scenario**, not actual runtime lock ownership or durable pin registration. The planner cannot certify all F/G readers/writers/transfers are released. Thus execution_ownership_and_pins_not_verified remains a blocker even with Known=true. New declared pin/release/epoch changes invalidate observations; no persistent pin policy is invented. Actual G flights still use immutable pinned bytes with all source generations retained; no acquisition/release/timeout/shutdown behavior was modified by H.

A successful RevalidateGC is still a blocked observation and authorizes no operation. A future executor must close the race with actual coordinated owners/references at every deletion, not merely trust this read-only snapshot or its checksum. The checksum detects changed observations/accidental plan edits, not authenticated ownership or an unforgeable capability.

## Read-only algorithm, determinism and validation

1. Reject nil/canceled contexts, invalid/non-session profile, unsafe/relative/noncanonical roots, root symlinks, nonprivate directories and non-APFS/non-temporary roots. Resolve permitted temporary roots, bind the root descriptor and check named/bound inode identity before reading.
2. Inventory through scoped os.Root descriptors, with at most 256 entries/references as an observation resource bound, never retention. Bound individual image/WAL to 8 MiB, controls to 4 KiB and recognized-byte accounting to the existing directory cap. Unknown directory subtrees stay opaque and protected rather than being recursively followed or claiming complete physical usage.
3. Use read-only, nonblocking, no-follow file descriptors, private regular-file and single-hardlink checks; compare descriptor/named identity, size and mtime before/after reads. Scoped roots prevent path escape; no create, flock, Sync, tail repair, rename, unlink or publication. Generation-directory identity is checked before opening children. Mount-boundary/deletion-race safety is not certified by these read checks.
4. Validate exact v2 IDENTITY, canonical CURRENT/hash/base, every known snapshot/profile and complete WAL Replay without repairing an incomplete tail. Reuse pure D PrepareCompaction to reconstruct/apply committed history on fresh bounded M02 workers and obtain the full logical KV/session digest. Speculative entries are validated and retained but never applied.
5. Add dependencies/protection and policy/ownership blockers. Sort generations by parsed uint64 value (gen-2 before gen-10), references/edges/reasons deterministically. No wall clock or file age authorizes deletion; mtime is only change evidence.
6. Repeat the scoped inventory, compare bytes/metadata, then recheck the root pathname still denotes the bound directory. Changed publication/append/replacement produces ErrGCObservation. Final observation includes declarations and all classifications. Revalidate recomputes it and rejects stale/tampered inputs; it never unlocks the retention gate.

Only read-only observations are created in memory. Reusing D is not a second filesystem reader/repair protocol: D's in-memory replay is supplied validated bytes; H never calls OpenPersistence or recovery's Sync/repair path while planning.

## Tests, concurrency and actual evidence

Seven new top-level tests with small table cases; no new cluster, child or destructive GC scenario. All mutations used to construct/inject faults belong to test-owned temporary fixtures, not planner operations. Before/after namespace, inode, mode, mtime and full file-byte hashes prove the planner does not modify them. Read access times are not a retention input or a claimed unchanged attribute.

| Group | Cases actually executed / observable result |
|---|---|
| Valid layouts | One/two/three valid generations; correct CURRENT and complete C=10,N=11,term=4,vote=n2 metadata; full-prefix KV/session/CAS oracle agrees after planning. Repeated plans and revalidation deterministic. |
| Protection | Declared writer, reader, prior recovery/retention and InstallSnapshot sources preserved; reverse reference input order yields the same observation. Numeric gen-1/gen-2/gen-10 order checked. |
| Invalid/uncertain state | Bad CURRENT/IDENTITY/current or old snapshot/WAL, incomplete WAL tail, missing referenced file, incomplete staging, valid CURRENT.tmp, unknown directory/noncanonical name, missing reference/unknown pin, missing LOCK. Preserve exact damaged bytes; never create LOCK or truncate tail. |
| Plan becoming stale | New declared pin, released pin/epoch, new publication, real WAL term append, same-content inode replacement and plan tampering all reject stale reuse, without mutations. |
| Interleavings | Channels pause after observation; another test owner publishes, or replaces the root directory; mixed observations are rejected and no deadlock/deletion occurs. |
| Paths | Relative/traversal/root symlink, symlinked generation/image, unknown hardlink/FIFO and traversal in a declared reference. Only synthetic external markers are used; their bytes remain intact. Special files do not block reads. |
| Cancellation/fault | Pre-canceled context and injected after-observation fault abort without changed storage; unknown reference inventories keep every old source and produce no potential eligibility. |

Detailed recovery comparison reuses direct full committed-prefix M02/M11 reference rows and existing old/new generation recovery; checks KV bytes, session sequence/fingerprint/kind/original successful/failed CAS result, hard state, C, base, N and retained speculative suffix. **This is recovery before/after planning, not before/after GC.** No file was deleted by the new component, so partial-GC recovery cannot be advertised.

## Executor and fault checks deliberately not run

No execution algorithm or deletion order is implemented. Required future checks remain NOT RUN: revalidation protected through each unlink; active runtime pin acquire/release and writer shutdown; directory/file replacement during deletion; absent/permission/EIO cases under the approved idempotency rule; directory Sync errors; crash between removals; repeated partial cleanup; true before/after-GC equivalence; lagging follower catch-up after removal; GC-trigger/queue/quota interactions. Existing A–G fault/replication/process tests remain regressions, not new deletion evidence.

M12 saved-seed replay/first-divergence regressions are rerun unchanged; H adds deterministic named observation faults and channel interleavings rather than unsupported snapshot/GC manifest actions. There are no “actually removed” files to report. Calling corruption repair or ordinary test-directory teardown a successful GC would be incorrect.

## Executed checks, race and coverage

Seven new planner tests and their bounded table cases passed (targeted initial run 1.940 s). Complete offline M01–M12/M13 A–G regression plus H tests passed with `-p 1 -count=1 -coverpkg=./... -timeout=90s`, GOMAXPROCS=2. Full-run times: node 28.854 s, raft 1.769 s, snapshot 11.394 s, snapshotinstall 2.228 s, wal 1.038 s, server 9.067 s. After the final pre-read root-identity check, the whole snapshot suite passed again in 12.187 s. This adds no executor evidence.

Targeted planner race passed in 4.957 s, including concurrent observation/publication and root replacement. Gofmt, go vet, darwin/arm64 build, canonical fixture checker, dependency/scope checks and git diff --check passed. Existing Go tests verify reader/codec/wire behavior; the Python fixture arithmetic checker is not a deletion/recovery proof. go list -m all lists only the project; no go.mod/go.sum/dependency/fixture/config/CLI changes. HEAD remains 6ccf643.

Union statement coverage, deduplicating cross-package blocks and using the final snapshot profile for the new source: gc_plan.go 89.7% (312/348), snapshot 88.8%, wal 83.8%, raft 86.3%, node 83.2%, applier 95.1%. Temporary merged profile /tmp/quorumkv-m13h-final.cover combines the full run and final snapshot run; it does not count a prospective executor. Per-binary cross-coverage lines are different percentages. No formal safety conclusion from coverage/race alone.

Bilingual structural check: 152 Markdown files, 75 language pairs, 2353 relative links, 146 tables, 45 identical non-Mermaid technical examples; no broken links, fences, table/section-count/ID/technical-block parity errors. Inventory: 64 internal production Go files and 86 test files. Semantic review keeps BLOCKED execution, actual evidence and full criteria aligned. Observation resource limits do not establish RSS/CPU, total bytes in opaque unknown subtrees, physical APFS space or runtime quota/GC acceptance.

## Official criteria and gate reassessment

| Criterion / original requirement | A–G evidence and H addition | Status / missing evidence |
|---|---|---|
| T-015 / FR-015 / AC-015: far-behind follower, chunk retries and term change; image hash, sessions, final indexes | A–G capture/persistence/recovery/isolated and RPC install/live switch/pinned transfers. H identifies/protects declared transfer dependencies and required suffixes; no files removed. | **OPEN**. No catch-up-after-deletion or runtime GC evidence added; full combined snapshot acceptance still pending. |
| T-016 / FR-016 / AC-016: stop at every publication/cleanup cutpoint; recoverable generation after each | A–G publication/file/service/process cuts and selected-generation recovery. H validates observations and retains corrupt/uncertain sources. | **OPEN and execution BLOCKED**. Retention/eligibility decision and unlink/fsync/partial-cleanup/process-recovery matrix absent. |
| T-026 / NFR-006 / AC-026: dataset/queue/simulated-disk quota errors, RSS, CPU and peak space | A–G logical caps/peak reservations/bounded switch/transfer; H finite read-only inventory limits, no deletion for space. | **OPEN**. Runtime GC quota interactions, sustainable retention/cleanup and complete resource report unverified. |

C-01/OQ-05 **confirmed/RESOLVED**: no format/profile/vector changes. C-02/OQ-01 and C-03 remain **CONDITIONALLY READY overall**, with H execution specifically blocked. Codec, generation persistence, isolated/runtime recovery, D compaction, E/F installation and G live switch retain their recorded evidence. H verifies non-destructive planning only, not GC isolation/runtime, actual WAL removal, recovery after removal or physical crash consistency.

## Problems, next decisions and limits

The missing approved retention/eligibility policy is the blocking design prerequisite, not a reproduced A–G safety defect. No baseline production fix was required. Review ensured CURRENT.tmp targets remain protected, inventory comparisons use detached classifications, empty staging directories are handled without repair, and root identity is rechecked before/after descriptor observations. No criterion or fixture was changed to make tests pass.

Before authorizing execution, define/review an ADR decision for eligible generations and retained installable/recoverable sources, last-known-good/error evidence, abandonment of incomplete publications, actual pin/reader/writer coordination across retries/shutdown/crash, exact deletion/revalidation/fsync order and idempotent partial-cleanup recovery. The decision must preserve CURRENT authority and required committed/speculative suffixes. Then implement a test-only executor and run the missing matrix on synthetic copies. Runtime GC requires a separate later activation decision and actual service ownership integration.

Verified: deterministic bounded dependency observations, conservative protection, rejection of stale/corrupt/unsafe inputs and no planner file mutation. Unproved: deletion safety even in isolation, runtime GC, complete concurrent reference enumeration, crash-safe pin persistence, arbitrary TOCTOU/deletion/mount scenarios, full resource usage or formal consensus/deletion correctness. Process-restart A–G evidence never establishes OS reboot, power-loss, shared-SSD failure or reclaimed physical blocks.

Additional budget **€0**, offline standard-library Go 1.27.4 darwin/arm64, existing installation/caches, M5/32 GB Mac. Small synthetic directories with a few generations, finite single-process planner cases and explicit deadlines; prior regression clusters use at most three temporary nodes. No new cluster/cloud/API/software/hardware payment/GPU/VM/Docker/stress/massive writes/OS or power crash. No user/project data touched and no process left active.

## Final decision

**Phase H: BLOCKED at isolated execution; authorized non-destructive planner completed. Overall M13: PARTIALLY COMPLETED.** C-01 confirmed; C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open. Deletion safety has no new removal evidence. No executor, actual WAL deletion, runtime GC or automatic trigger; M14 not started; no Git commit. Readiness: only retention/eligibility and ownership-protocol design plus further read-only verification can proceed before execution is authorized.
