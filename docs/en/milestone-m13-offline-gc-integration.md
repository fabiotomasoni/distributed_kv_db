# M13 Phase K — Controlled offline GC integration

[Index](README.md) · [Italiano](../it/milestone-m13-offline-gc-integration.md)

Date: 30 November 2026. Initial state: clean repository at HEAD `4dd9d9b`; J was a proposal, H.1 ACCEPTED, isolated H.3 executor verified, I observation only. No commit made in K.

## Authority and scope

The owner's K assignment individually ratifies all seven J decisions. Only the J appendices of [ADR-005](adr/ADR-005-persistence-strategy.md) and [ADR-010](adr/ADR-010-session-profile.md) become ACCEPTED; H.1 text is unchanged and I proposals remain PROPOSED. Design approval precedes implementation and is not test evidence.

| Approved J decision | K application |
|---|---|
| M13 contribution boundary | Safe offline cleanup only, without replacing other criteria |
| Offline process set | All three nodes fully stopped |
| Lifecycle provenance | Roots created by the test constructor, never adopted by pathname |
| Exclusive cluster session | Three existing LOCKs, node-ID order, reverse release after validation |
| First interface | Adapter in the test binary only; default preview and explicit Execute |
| Adaptation and work unit | Exact H.1 executor; one target G, at most three generations/root |
| Restart authority after failure | Quarantine, residue, read-only A/B diagnosis, no restart/resume |

Official scope remains [roadmap M13](implementation-roadmap.md): atomic generations/install, compaction and crash fixtures, deterministic quotas and storage peak. The documented compaction trigger, original criteria, operational integration and measurements are not replaced by offline maintenance. [M14](implementation-roadmap.md) retains the general checker and T-021/T-022/T-024/T-030/T-031; not started.

## Components and lifecycle

New files:

- `internal/storagefs/existing_lock_darwin.go` and its test: AcquireExisting opens only a pre-existing LOCK, without O_CREAT/truncate/rename; checks APFS, permissions, regularity, nlink, descriptor/name identity and nonblocking exclusive flock.
- `internal/snapshot/offline_adapter_test.go`: three-root constructor, noncopyable capability, configuration mapping, node ownership, real readers, shutdown, three locks, inventory, preview, read-only recovery and restart authority.
- `internal/snapshot/offline_execute_adapter_test.go`: explicit request, fresh H.1 ticket, single call to the existing executor, deterministic faults and final validation.
- `internal/snapshot/offline_gate1_integration_test.go`, `offline_gate2_integration_test.go`, `offline_crash_integration_test.go`: real node/client/RPC tests, barriers and one owned child.
- The two K reports under `docs/it` and `docs/en`.

Changed: four bilingual ADR files, indexes/roadmap and historical J note. `internal/node/node.go` adds only StartAPIWithInstallSnapshotTransportForTesting: the same Phase F startup with an owned listener factory to lose an ACK; no GC operation or change to normal startup. H.1 planner/executor, formats, bootstrap, CLI and Go dependencies are unchanged.

The constructor creates three private directories and retains their birth inodes before seeding history. Its trusted builder must return exactly those paths, three distinct node IDs and the same v2 configuration. The lagging-follower variant creates root three empty **at birth**, without rewinding used storage. There is no executable opener accepting arbitrary paths. The entire GC adapter lives in `_test.go` files, excluded from the compiled service.

Synthetic history uses actual M02/M11 and snapshot publication: target A=gen-3/base10, B=gen-2/base4, G=gen-1/base0, initially C10/N11/term4/vote n2. It includes successful CAS at index2 and failed CAS at index3 for distinct clients. Election/client activity may advance metadata; the baseline is always the real post-shutdown state, never a restoration of fixture values.

The supervisor starts at most three nodes. Shutdown must return without error and Done must close before a node is marked stopped; the certificate includes listener, worker, applier and storage drain from the existing node path. Any uncertain error/Close makes the supervisor unusable for restart. A barrier retains a real open WAL writer during stop completion: session admission and a second flock are denied until Close. This delays authorization to Close, not the kernel syscall. Diagnostic readers are registered **before** opening and removed only after checked Close. Node transfers/publishers must terminate with Shutdown; they do not become H.1 pins merely by declaration.

The supervisor mutex is not a Raft lock; test callbacks are trusted, finite and nonreentrant. Open refuses during an ongoing lifecycle operation. Tests do not turn unknown client outcomes into definitive failures: M08/M11 semantics are preserved. Writes used as acknowledged-history oracles return completed; missing responses are not interpreted as failure.

After verified stop, root and LOCK identities are checked, **all three** existing locks acquired in node-ID order, each inventory validated and full A recovery compared with that node's real baseline. Failure releases previously acquired locks in reverse. Even valid CURRENT.tmp, staging, unknowns, links, unqualified B or insufficient coverage block cleanup. The historical read-only H observer still leaves AuthorizedDeletes empty: only the separate adapter transfers the original owned-root capability to the H.1 executor.

## Gates and execution protocol

**Gate 1 PASSED without unlink**, before introducing/exercising Gate 2: `/tmp/quorumkv-k-gate1.log` (snapshot 4.566 s). Extended rerun `/tmp/quorumkv-k-final-gate1.log` (4.881 s), including pending Close. Fixture creation/writes precede the gate; preview, inventory and close do not delete data. Synthetic roots are retained for diagnosis, without recursive adapter teardown.

Preview displays stopped/locked cluster, target root, A/B/G, nine protected files/directories, three candidates and revalidation conditions. It returns a detached copy; the ticket temporarily used by the planner is deregistered. Preview and Close do not authorize unlink. Execute requires the same session and intact preview, revalidates all storage and only then mints a fresh normal registered H.1 ticket. No new ticket semantics or second deletion algorithm.

**Gate 2 PASSED** on synthetic roots only, after Gate 1. Observed order:

`unlink:G/wal → Sync:G → unlink:G/snapshot → Sync:G → rmdir:G → Sync:root`.

H.1 checks A/B, transitive protected set, epoch, pin/retiring, complete KV/session/CAS coverage, hard state, boundaries and raw committed/speculative suffix. The adapter also checks root/LOCK identities and the other two full inventories at every cutpoint. Exclusion remains until final comparison of every protected file and A recovery for all nodes plus separate target B. CURRENT remains sole authority; B recovers its own checkpoint and cannot replace A when older. No acknowledged commit is discarded to select B.

Recorded results include ordered actions, removed/retained/uncertain paths, first error, differing identities/files and restart permission. Repeating completed execution in the same session returns the cached result without I/O; failed tickets, edited previews, old sessions and a second candidate are not resumed.

## J matrix: traceability to the original 24 rows

Numbers are local to the [J plan](pre-m13-offline-gc-review.md), not new official test identifiers. Abbreviated names below refer to `TestOffline...` tests in the three integration files; the full suite also runs all twenty `TestGCIsolatedH1Matrix` cases and `TestGCIsolatedQuotaVariants` without weakening them.

| J | Original objective / actual K test | Test / inherited evidence |
|---|---|---|
| 1 | All/one nodes active: capability refused, no actions | Gate1ThreeNodesStopPreviewAndThreeLocks |
| 2 | Real WAL writer active and Close authorized only after barrier; no premature unlock | Gate1LockContentionMissingAndActiveWriter; Gate1PendingOwnedWriterClose; H8 Close failures |
| 3 | Each of three LOCKs held/missing; acquisition rollback | Gate1LockContentionMissingAndActiveWriter; storagefs OfflineExistingLockGate1 |
| 4 | Zero/foreign capability; corrupt identity, legacy profile, divergent cluster/members, duplicate node/root and nested roots refused | Gate1ConfigurationMappingRefusals; Gate1ProvenanceReferencesAndShutdownError; Gate1MetadataPublicationAndNoReserve; H13 |
| 5 | Invalid CURRENT without fallback/repair | Gate1MetadataPublicationAndNoReserve; H13 |
| 6 | Single-generation root, missing/corrupt B WAL, no temporary cleanup | Gate1MetadataPublicationAndNoReserve; Gate2MissingArchiveAndUncoveredSuffix; H3/quota |
| 7 | G with uncovered C11 or different raw entry11 remains retained | Gate2MissingArchiveAndUncoveredSuffix; H4/H5 |
| 8 | Extra files, symlink/hardlink: refusal without recursive deletion | Gate1MetadataPublicationAndNoReserve; Gate1RejectsGenerationLinksAndTraversal; H17/H18 |
| 9 | Actual open reader denies capability; only checked Close removes reference | Gate1ProvenanceReferencesAndShutdownError; H6/H7 pin/retiring schedules |
| 10 | Valid/invalid CURRENT.tmp and uncertain shutdown: refusal | Gate1MetadataPublicationAndNoReserve; Gate1ProvenanceReferencesAndShutdownError; H18 |
| 11 | Explicit one-G job, six ordered actions, unchanged A/B and other roots | Gate2ExplicitSingleCandidateAndCachedResult |
| 12 | Error and child exit after first unlink; snapshot/dir residue, read-only A/B | Gate2PartialSyncQuotaAndRestartRefusal; Gate2OwnedCrashReadonlyRecovery |
| 13 | First/second G Sync and final root Sync failures: uncertain result | Gate2PartialSyncQuotaAndRestartRefusal |
| 14 | Quarantine denies new GC/restart; no persistent marker | Gate2PartialSyncQuotaAndRestartRefusal |
| 15 | Cached result without I/O; failed not resumed, fresh session without G cannot plan | Gate2ExplicitSingleCandidateAndCachedResult; Gate2PartialSyncQuotaAndRestartRefusal |
| 16 | Fresh F startup after validation; acknowledged write and state recovered | Gate2DistributedRestartMajorityAndCAS |
| 17 | After worker exit, new read-only A/B diagnosis only; no adoption/start/repair | Gate2OwnedCrashReadonlyRecovery; Gate2PartialSyncQuotaAndRestartRefusal |
| 18 | Original CAS retries: applied true/index2 and false/index3; changed x; fresh GET | Gate2DistributedRestartMajorityAndCAS; Gate2LaggingFollowerLostACKAndTermChange |
| 19 | Exact per-node hard state during GC; restarted n1 rejects n3 in same term and confirms n2 vote | Gate2HardStateSpeculativeSuffixAndQuota; Gate2NoDoubleVoteAfterMaintenance |
| 20 | C10/N11 and raw11 preserved; apply only10, x=D, client4 unapplied | Gate2HardStateSpeculativeSuffixAndQuota; later commit only through actual quorum |
| 21 | All roots compared with complete WAL/state/session baselines, not only KV | Adapter check/diagnose; Gate2DistributedRestartMajorityAndCAS |
| 22 | Two restarted members elect before the third is started | Gate2DistributedRestartMajorityAndCAS |
| 23 | Initially empty third follower, post-GC InstallSnapshot, lost ACK, old leader stopped, higher term, byte-identical snapshot payload (hash/sessions), indexes and convergent AppendEntries/dedup | Gate2LaggingFollowerLostACKAndTermChange; F/G regressions |
| 24 | Traversal/edited preview/replaced root/gen/link/LOCK refused; outside marker bytes/inode unchanged | Gate1RevalidationRootReplacementAndFaultRelease; Gate1RejectsGenerationLinksAndTraversal; Gate2ExternalMarkerAndReplacedLOCK; H16/H17 |

Small quota variants use a simulated limit at actual inventory + ControlReserve −1/0/+1: refuse one byte over cap, succeed at boundary, preserve missing B, inject unlink/Sync errors and account for residue. Physical cap remains 32 MiB/node; no SSD filling or sacrifice of protected files. The three-root aggregate is a bounded fixture set, not RSS/CPU measurement or runtime admission evidence.

## Errors, recovery and limitations

Deterministic faults cover shutdown, locks before/after acquisition, preflight/metadata reads through fixture corruption, CURRENT, inventory, revalidation, planning, execution admission, unlink before/after effect, all directory Syncs, final validation and release. The first operational error retains failure/quarantine and denies restart. A release error does not prevent closing remaining descriptors. No second G, B rollback or automatic resume.

One child per crash test, 8 s deadline including wait/join: the child creates and owns the cluster, stops all nodes, acquires the three LOCKs, writes its diagnostic manifest to the parent and exits73 after G/wal unlink. The parent checks only protected files and read-only A/B replay/PrepareCompaction; it does not reconstruct executable capabilities from that manifest. No OS crash or physical power-loss simulation. Small scenarios share a 10 s deadline per case; no parallel tests in the new harness, small datasets and few commands.

After success, existing explicit C/F startup is used. Before/after GC, comparisons include terms, votes, C/N/base, sequence, every raw entry and canonical KV/session image. With a later election, speculative entry11 can legitimately become committed: tests do not require rewinding metadata to initial values. Fresh GET occupies its own slot and original CAS retries retain results even when re-evaluation against current KV would differ.

There is no persistent global startup fence after supervisor loss. Another program could manually open a root after kernel lock release: K **does not** prove universal prevention. Provenance and complete consumer census hold only in the cooperative controlled test; they do not protect against unknown same-user actors. No guarantee of deletion while Raft is active, operational CLI or power-loss durability.

Problems corrected in K: session Close initially lost the GC error when diagnosis succeeded; it now returns the original error too and leaves restart denied. Reader descriptor opening, partial three-flock release, defensive preview/result copies and immediate refusal during pending lifecycle were strengthened. Initial test-request mistakes (HTTP schema/kind/outcome) were corrected against the existing contract, without protocol changes.

## Reproducible checks

Environment: owner's specified M5/32 GB MacBook; observed Darwin arm64, macOS 27.2.1, Go 1.27.4, APFS. Additional budget **€0**; no new external dependencies, cloud, VM, Docker, GPU, intensive benchmark or additional hardware.

Commands use `GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2` and serial packages:

- `gofmt` on all added/changed Go files; `git diff --check`.
- `go vet -p=1 ./...`.
- `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`.
- `go test -p=1 ./internal/storagefs ./internal/snapshot -run '^TestOffline.*Gate1|^TestOfflineGate1' -count=1 -timeout=90s -v`: Gate 1 PASS before Gate 2, later extended rerun.
- `go test -p=1 ./... -count=1 -timeout=180s`: M01–M12/M13 A–I regressions, H.1 twenty cases/quotas and K.
- `go test -race -p=1 ./internal/storagefs ./internal/snapshot -run '^TestOffline|^TestGCIsolated(H1Matrix|QuotaVariants)$' -count=1 -timeout=180s -v` and additional race run `^TestOfflineGate1ConfigurationMappingRefusals$`.
- `python3 docs/fixtures/verify_canonical_v1.py`; local links, 24 rows per language, ADR H.1/I prefixes byte-identical against HEAD and dependencies through `go list -m all`.

**Final results: all PASS.** Full regression: 18 tested packages, one without tests and the main command without tests; snapshot 32.788 s, node 30.764 s. Targeted race: snapshot 38.841 s, no reports; additional configuration race 1.907 s. H.1: every row 01–20 and the three quota variants PASS. J matrix: all 24 rows mapped to the new/inherited tests above, none claimed executed from design alone. Vet, ARM64 build, gofmt and diff check PASS. Canonical checker: six commands/digests, six results, two WAL frames, two snapshots, two manifests, maximum CAS length and selected mutations PASS; its 18 recovery/six invalid-JSON expectations are specifications, not implementation tests: the latter are covered separately by Go tests. Links and bilingual consistency PASS; no new dependency (`go list -m all` shows only this module). Earlier local K logs are `/tmp/quorumkv-k-*.log`; they are not user data. One initial regression encountered a compilation error because an import was being added while the build was already running: that execution was discarded and repeated on stable sources, without claiming a PASS.

## Official gates and remaining work

| Gate | Inherited A–J evidence | K contribution / overall state |
|---|---|---|
| C-01 / OQ-05 | Canonical contract, v2 profile and codec already verified | No new format; existing conformance CONFIRMED |
| C-02 / OQ-01 | Local macOS/LOCK/Sync/rename primitives and A–G publication/recovery; H isolated deletion; I/J observation/protocol | Three existing LOCKs and offline cleanup/recovery with failures/barriers/process exit checked; overall CONDITIONALLY READY, no OS/power-loss extension |
| C-03 | Ownership/apply/sessions, A–G capture/handoff, H isolated pins, I observation and J proposed lifecycle | Controlled ownership/shutdown, post-maintenance dedup/suffix/vote/replication; overall CONDITIONALLY READY, runtime GC references not implemented |
| T-015 / FR-015 / AC-015 | Exact requirement: “Install snapshot on a very lagging follower with chunk retry and term change.” Oracle: image hash, sessions and final indexes. A–E codec/capture/restore/receiver, F/G RPC/switch/failover, H pins, I observation, J plan | K adds post-cleanup catch-up, lost ACK, leader/term change and CAS/GET; full criterion OPEN pending combined install/fault acceptance and overall operational path |
| T-016 / FR-016 / AC-016 | Exact requirement: “Stop at every generation publication/cleanup cutpoint.” Oracle: CURRENT and recovered generation per case. A–G publication/recovery and H isolated cutpoints, I/J detection/protocol | K adds cluster-lifecycle cleanup, unlink/Sync errors, child crash and A/B diagnosis; full criterion OPEN: original threshold-compaction/publication/cleanup cycle and operational acceptance are not replaced by offline GC |
| T-026 / NFR-006 / AC-026 | Exact requirement: “Reach dataset, queue and simulated disk quotas without massive load.” Oracle: errors, RSS, CPU and maximum space. A–H isolated caps/reservations, I bounded observation, J plan | K adds inventory quota and preservation under failure/residue; full criterion OPEN: combined dataset/queue/runtime quotas and resource report; RAM/CPU AC-026 part remains M15 under the roadmap |

Historical I lists of missing live-GC evidence do not create new normative requirements: J explains that no identified cleanup criterion mandates concurrent deletion. K adds its authorized offline contribution without changing original requirements.

**Phase K state: CONTROLLED OFFLINE GC INTEGRATION COMPLETED. M13: PARTIALLY COMPLETED.** C-01 confirmed; C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 OPEN; runtime GC not activated; M14 NOT STARTED. Later assignments may complete outstanding original evidence or propose an operational lifecycle: no real-root, CLI, trigger, persistent-fence or runtime-execution authorization follows from K. Repository has local changes, no Git commit.
