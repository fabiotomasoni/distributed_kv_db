# M13 Phase L — Remaining-requirements matrix

[Index](README.md) · [Italiano](../it/milestone-m13-completion-gap-matrix.md) · [Trigger contract and proposal](milestone-m13-compaction-trigger.md)

30 November 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED. M13 PARTIALLY COMPLETED.** This matrix separates original requirements, controlled-profile results and overall acceptance. Names of future activities are organizational labels inside M13, not new milestones or normative identifiers.

## Baseline, authority and method

Initial `git status --short` is empty; HEAD `7f1a1d6` (`feat(storage): integrate controlled offline snapshot garbage collection`), preceded by `4dd9d9b`, `d826386`, `784050e`. The required Git baseline exists and predates assignment L. No pre-existing changes to overwrite; no unwanted tracked log, real database, binary or temporary artifact found. Synthetic fixtures/manifests under docs/fixtures are intentional evidence. No commit made in L.

Local primary sources: [roadmap](implementation-roadmap.md), [requirements](requirements.md), [criteria](acceptance-criteria.md), [original tests](testing-strategy.md), [architectural audit: C-01/C-02/C-03](architecture-review.md#e-remaining-open-questions), [pre-M13 mandatory matrix](pre-m13-review.md), [storage](storage-and-recovery.md), [macOS contract](macos-storage-contract.md), [resources](performance-and-resources.md), [faults and crash models](fault-injection.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), A–K reports and corresponding implementations/tests. Normative text takes precedence over historical summaries.

A–G and H.3/I/K are completed in their assigned scopes. H was initially BLOCKED at execution; H.1 was a proposal and J a review without new tests: listing A–K does not make each a separately completed implementation phase. H.3 and K supply subsequent evidence. H.1/J ACCEPTED and I PROPOSED remain unchanged. L expands no GC authorization.

VERIFIED means positive evidence within the stated scope, not exhaustive proof; PARTIAL means the requirement exceeds available evidence; OPEN means verification/acceptance is unfinished; BLOCKED means work depends on a missing decision/prerequisite. Gates also retain existing CONDITIONALLY READY terminology. No ID is reassigned.

## A–K evidence inventory

| Phase / report | Available evidence and limit |
|---|---|
| [A](milestone-m13-preliminary.md) | Canonical QSN1 v1/v2, atomic KV/session capture after M02 drain, restore and caps; no runtime writer |
| [B](milestone-m13-persistence.md) | Generations, Sync/rename/CURRENT, failures and cutpoints/process exits; initially isolated publication |
| [C](milestone-m13-runtime-recovery.md) | Snapshot + committed suffix only, fresh machine and explicit v2 startup under LOCK; ordinary startup separate |
| [D](milestone-m13-compaction-preliminary.md) | Equivalence at committed boundaries/full suffix, non-destructive compact publication; no trigger |
| [E](milestone-m13-installsnapshot-preliminary.md) | Chunks/receiver, current term/vote, suffix, epoch/handoff, isolated errors/recovery |
| [F](milestone-m13-installsnapshot-runtime.md) | Actual three-node RPC, lost ACK, failover, restart and dedup; explicit activation |
| [G](milestone-m13-live-switch.md) | Applied S capture, concurrent preparation, final current-WAL barrier, switch preserving maps/cursors; no deletion |
| [H](milestone-m13-gc-preliminary.md), [H.1](pre-m13-gc-policy-review.md), [H.3](milestone-m13-gc-isolated.md) | Read-only planner followed by approved policy/isolated executor: twenty cases and quotas; no runtime activation |
| [I](milestone-m13-gc-runtime-readiness.md) | Coherent observation/refusal with uncertain writer/transfer/namespace; runtime alternatives only proposed |
| [J](pre-m13-offline-gc-review.md), [K](milestone-m13-offline-gc-integration.md) | Design approved in K; owned lifecycle, three stopped nodes/LOCKs, one G, A/B diagnosis, partial/quarantine, restart/election and post-GC InstallSnapshot |

A component's existence does not close its similarly named requirement. Successful SwitchGenerationForTesting does not prove threshold scheduling; successful offline GC does not prove concurrent deletion.

## Official requirements still partial or open

Original IDs remain separate even when sharing an oracle; unnumbered specification clauses use document/section references, not invented IDs. “Recommended phase” identifies potentially authorizable future work, not work begun in L.

| ID / precise reference and requirement | Component | Available evidence | Missing evidence / state | Technical dependencies | Gate | Recommended phase |
|---|---|---|---|---|---|---|
| FR-015, requirements: include map, sessions, index, term and configuration; recover peers without old log | Snapshot/InstallSnapshot | A–G/K: complete image/restore in controlled paths | PARTIAL for overall M13 integration; image contents VERIFIED. Connect future threshold-cycle sources to the chosen operational install path | Trigger decision; valid CURRENT source; epoch/ACK | C-01/C-03 | M13-cycle acceptance after trigger |
| AC-015, acceptance-criteria: InstallSnapshot restores same state/dedup; hash/sessions/final indexes | Distributed installation | E/F/G/K: retries, terms, image and session results | PARTIAL in overall register; explicitly verify/record approved operational scope without conflating isolated/RPC tests | Same sources; authorized snapshot-aware startup | C-02/C-03 | Installation acceptance review |
| T-015, testing-strategy: “Install snapshot on a very lagging follower with chunk retry and term change.” Oracle: image hash, sessions and final indexes | Install/catch-up suite | E/F/K literally cover chunks/terms; G covers apply/epoch and held source | PARTIAL; full criterion OPEN under K register. Literal cases have evidence and are not claimed missing. Consolidate pre-M13 mapping/selected-cycle acceptance; future threshold test is additional integration, not a rewritten T-015 | Case traceability below; no dependency on concurrent GC | C-03 | T-015 review and later trigger integration |
| FR-016, requirements: delete old WAL only after durable snapshot; bound growth without losing recovery | Compaction/cleanup | D/G non-destructive publication; H.3/K safe one-G deletion | PARTIAL: no implemented trigger or accepted operational bounded-storage cycle. Offline cleanup VERIFIED in its scope | Trigger decisions; quotas/peak; H.1/J policy | C-02/C-03 | Trigger, then compaction/cleanup acceptance |
| AC-016, acceptance-criteria: crash at every phase leaves a recoverable generation | Generations/recovery | B–G, H.3/K: files/errors/barriers/process exits; CURRENT sole authority | PARTIAL: abstract SystemCrashModel snapshot/namespace coverage missing, plus authorized trigger→publication→switch→cleanup cycle with per-cutpoint manifests | I/O-survival model; no fallback | C-02 | M13 faults, then AC-016 acceptance |
| T-016, testing-strategy: “Stop at every generation publication/cleanup cutpoint.” Oracle: CURRENT and recovered generation per case | Snapshot fault harness | Real cutpoints/diagnosis B–K; M12 models only WAL/commit | PARTIAL; full criterion OPEN. Extend/trace abstract snapshot/rename/cleanup model; distinguish errors, ProcessCrash and SystemCrashModel | [fault-injection](fault-injection.md), pre-M13 matrix, trigger decisions | C-02/C-03 | Bounded M13 fault adapter, not M14 checker |
| NFR-006, requirements: respect logical/queue/disk caps and measure RAM/CPU targets | Admission/resources | M01–M12 and A–K: caps/reserves, one attempt, simulated quotas | PARTIAL: aggregate peak during full cycle, admission when cleanup is impossible, repeated progress; RAM/CPU unmeasured | Stable behavior, unchanged caps | C-02/C-03 | M13 quotas/peak; M15 comparative measurements |
| AC-026, acceptance-criteria: deterministic quota error and recorded resource/peak-space profile | Resource report | Isolated errors/reserves and runtime subsets verified | PARTIAL: measured before/peak/after inventory of approved cycle; RSS/CPU report still due, not inferred from test timings | Logical bytes versus APFS allocated space | C-03 | M13 space evidence; M15 full report |
| T-026, testing-strategy: “Reach dataset, queue and simulated disk quotas without massive load.” Oracle: errors, RSS, CPU and maximum space | Quota suite | M01/M02/M03 and A–K, including H.1/K quota variants | PARTIAL; full criterion OPEN. Combine chosen-cycle admission/backpressure with quotas/residue and report; never actually fill SSD | Approved trigger; install/compaction lifecycle | C-02/C-03 | M13 cycle quotas; M15 measurements |
| storage-and-recovery, “Compaction and space”, first paragraph: 6 MiB or 2,000 entries, applied progress, one compaction, >=30 s | Trigger/scheduler | Numerical contract exists; G offers manual request only | BLOCKED at implementation: incomplete measurement/events/interval/retry/restart contract; separate PROPOSED document | Approve eight local decisions in trigger document | C-03 | Decision first; controlled implementation later |
| implementation-roadmap, M13 + “Gates” and “Test subsets”: complete first version with bounded storage; generations/install/compaction, quotas/peak | Integration/operational startup | C/F/G explicit entry points; K in test binary only | PARTIAL: select/validate a supported full-lifecycle path; roadmap does not mandate a specific new CLI flag. L does not modify ordinary startup | Future operational-startup authorization/gates; v2 without migration | C-02/C-03 | After controlled acceptance, separate activation |
| C-02/OQ-01, architecture-review “E. Remaining open questions”: choose/verify macOS lock/Sync/rename | Storage/recovery | M03 primitives VERIFIED; A–K extend generations/cleanup evidence | PARTIAL / overall CONDITIONALLY READY: final M13 lifecycle matrix and remaining abstract model; no new physical OS/power-loss requirement | AC-016/T-016; chosen path | C-02 | M13 review with named evidence |
| C-03, same table: backlog/handoff/dedup/stale leader/checker at M07/M10/M11/M13/M14 | Coordination/acceptance | M02/M07/M10/M11 and A–K: cursors/epoch/dedup/proven progress | PARTIAL / CONDITIONALLY READY: M13 scheduling/retry/integrated acceptance; general checker remains M14, not implemented in L | Trigger decisions and T-015/T-016/T-026 | C-03 | M13 portion first; checker only M14 |

### Already verified areas or outside new obligations

- **C-01/OQ-05:** VERIFIED for existing conformance, design RESOLVED; no new format/config_hash. Fixtures unchanged. L decisions do not become ACCEPTED.
- **Snapshot publication and recovery:** VERIFIED in B–G/K profiles with LOCK, CURRENT, current hard state and raw suffix; these components need no rewrite. FR-008/FR-011/FR-013/FR-014/FR-018, T-008/T-011/T-013/T-014/T-018/T-023 remain regression dependencies, not reopened M01–M12 milestones.
- **Offline GC:** VERIFIED H.3/K on synthetic roots, three stopped/locked nodes, one G. **Runtime GC:** unimplemented/unauthorized; J identifies no normative concurrent-unlink requirement. It is not added as a mandatory M13 requirement. Real offline operation would need a separate lifecycle/authorization.
- **Catch-up/failover:** VERIFIED for finite F/G/K cases, without claiming all interleavings. General M14 safety/linearizability/availability/offline tests (T-021/T-022/T-024/T-030/T-031) remain out of scope; T-025 benchmarks at M15, demo/delivery at M16.

## Audit of mandatory pre-M13 cases

The rows follow the fifteen [pre-M13 matrix](pre-m13-review.md#mandatory-future-m13-matrix) cases in order, without allocating new IDs. Names refer to existing tests, not trigger tests. Go paths: [snapshot](../../internal/snapshot), [raft](../../internal/raft), [snapshotinstall](../../internal/snapshotinstall), [node](../../internal/node).

| Original case | Identifiable A–K evidence | Relevant remaining work |
|---|---|---|
| T-015/T-008 backlog/capture boundary | TestCaptureDrainsAtomicCASSessionAndExactReadBoundary; TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix | VERIFIED controlled; future threshold request must reuse this barrier |
| T-015/T-011 successful/failed/quota CAS, 1024 sessions/retry | TestRestoreSessionCapacityAndCachedQuotaResult; TestInstallActualSessionCapAndRetryWithoutEviction; TestOfflineGate2DistributedRestartMajorityAndCAS | VERIFIED through isolated/RPC test composition; record scope without claiming 1024 sessions in the small RPC case |
| T-015/T-019 read/noop and fresh GET | TestCombinedRecoveryOnlyCommittedSuffixAndRepeatedFreshState; TestOfflineGate2DistributedRestartMajorityAndCAS | VERIFIED controlled; fresh GET is not an old replayed result |
| T-015 cancellation/copies/determinism | TestCaptureCancellationAndProjectedIndexMismatch; A capture/codec tests | VERIFIED isolated; no trigger exists |
| T-015/T-016 corruption/profile/limits | TestSnapshotRejectsCorruptionCanonicalAndSemanticErrors; TestDiskRecoveryRejectsCorruptionWithoutFallback | VERIFIED controlled |
| T-016 snapshot.sync/file errors | TestGenerationIOErrorsAndSuccessfulShortWrites; TestCapturedLiveGenerationFileFailuresAndInvalidManifestNeverPublish | VERIFIED injected I/O on actual files; not an OS-crash model |
| T-016 generation.rename | TestGenerationPublicationCutMatrix; TestGenerationProcessExitBoundary | VERIFIED ProcessCrash/errors; abstract namespace survival still missing |
| T-016 current.rename | Same B tests and TestLiveSwitchProcessExitBeforeAfterPublicationAndWriter | VERIFIED ProcessCrash; snapshot SystemCrashModel unavailable |
| T-016/AU-003 final vote/no double vote | TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix; TestOfflineGate2NoDoubleVoteAfterMaintenance | VERIFIED controlled |
| T-016 cleanup/writer-RAM window | TestGCIsolatedH1Matrix; TestOfflineGate2OwnedCrashReadonlyRecovery; TestLiveSwitchPostPublicationFailuresRequireSelectedRecovery | VERIFIED in separate scenarios; consolidate manifests/abstract model, do not claim concurrent cleanup |
| T-015/AU-001 obsolete/applyEpoch/token | TestInstallRechecksAppliedAfterActualWorkerDrain; TestRuntimeInstallInvalidatesWaitersAndOldCompletions; TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix | VERIFIED at respective layers; old service completion tested after owner stop to avoid a data race |
| T-015 lagging follower/chunks/term/ACK | TestChunkOrderingDuplicatesConflictsAndSingleTransferBound; TestRuntimeInstallPartialRetryNewTermAndTimeout; TestOfflineGate2LaggingFollowerLostACKAndTermChange | VERIFIED service/RPC; K checks hash/sessions/indexes |
| T-015/T-014 committed/speculative suffix/mismatch | TestCombinedRecoveryOnlyCommittedSuffixAndRepeatedFreshState; TestInstallRejectsMismatchWithinCommittedAfterApplyDrain | VERIFIED controlled |
| T-016/T-023 one/all crashes and acknowledged history | TestLiveSwitchThreeNodesWritesLaggingFollowerAndAllRestart; TestLiveSwitchChildCrashAfterPublicationInThreeNodeCluster; C process tests | VERIFIED process and normal/kill restarts within respective tests; no new simultaneous three-process kill in L |
| T-026/AU-007 peak/reserves/blocked cleanup | TestCapturedLiveQuotaBoundaryAndBorrowedOwnerValidation; TestGCIsolatedQuotaVariants; TestOfflineGate2HardStateSpeculativeSuffixAndQuota | PARTIAL: accounting/refusals verified, full-cycle peak/report still open |

A concrete gap against the original models is confirmed in `internal/faultsim/types.go`: storage cutpoints accept only wal.header/wal.payload/wal.sync/commit.sync. [fault-injection](fault-injection.md) also requires abstract SystemCrashModel unsynchronized-effect and namespace survival for T-016; B–K process-exit tests keep the kernel alive and do not replace it. Extending an abstract model neither requires nor authorizes actual Mac crashes, power interruption or the M14 checker.

No infinite new suite is invented to keep T-015 open: literal cases have named evidence. Full T-015/T-016/T-026 remain OPEN/PARTIAL in the register, separating final review of already-tested cases from missing code (trigger and snapshot model) and measurements. Component existence alone never automatically closes acceptance.

## Minimal sequence to complete M13

1. **Trigger decision:** approve/revise/reject eight PROPOSED choices in compaction-trigger; 6 MiB/2,000/30 s remain original values. No new milestone.
2. **Controlled implementation:** when authorized, bounded observable attempt/state in the test path, reusing G capture/B publisher; sixteen contractual unit tests first. No deletion or ordinary startup change.
3. **End-to-end evidence:** after isolated tests, four small A–D scenarios from trigger document; consolidate T-015 mapping, test T-016 boundaries and missing snapshot-crash model. Owned processes and supported abstract faults only.
4. **M13 quotas/peak:** only after stable behavior, dataset/queue/simulated-disk errors and logical/allocated before/peak/after space, including residue and ineligible cleanup. M15 retains complete comparative RAM/CPU/latency measurements.
5. **Gate review/supported startup:** assess M13 portion of C-02/C-03 and T-015/T-016/T-026 acceptance, then separately authorize/test selected operational startup. Do not infer a mandatory new CLI command; no autonomous activation.
6. **Later boundaries:** M14 only under a new assignment and satisfied prerequisites; M14 retains the checker, M15 measurements and M16 the demo in their respective gates. Full T-026 may stay open for its M15 portion even after its M13 subset is accepted.

## Phase L checks and delivery

Documentation only. No new trigger, configuration, goroutine, endpoint, publication or deletion introduced. Existing A–K regressions may delete only their synthetic copies under already-approved tests; no new deletion procedure. Actual L results, including race/vet/build/fixtures, are in the [trigger document](milestone-m13-compaction-trigger.md#checks-executed-in-l). Additional budget **€0**, no benchmark, real data, cloud or leftover cluster.

**Phase L: AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** Not BLOCKED by missing Git: the baseline exists. Trigger implementation requires a decision; the audit is complete. M13 PARTIALLY COMPLETED; C-01 existing conformance confirmed, C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 OPEN. H.1/J ACCEPTED and I PROPOSED unchanged; no Git commit or M14 start.
