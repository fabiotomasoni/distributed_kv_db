# M13 — Final acceptance and exact closure blockers

[Index](README.md) · [Italiano](../it/milestone-m13-final-acceptance.md) · [N matrix](milestone-m13-integrated-acceptance-matrix.md)

**5 December 2026 — M13 BLOCKED — EXACT CLOSURE BLOCKERS IDENTIFIED.** The already authorized executable scope is verified; the remaining blocker is operational activation of the version with compactable storage. No new recovery/safety defect demonstrated. This is not a generic testing deferral: missing reporting and measurement checks were completed here. No new policy is approved.

## Baseline and original requirements

Initially clean working tree. Actual HEAD `0dff070885bb32a2677ec4b55a9bc92dce3d4011` (`test(storage): verify integrated M13 snapshot lifecycle`): N's five files were committed externally after714ae73. Five observed commits:0dff070,714ae73,87dbcf2,d9652a5,e536cd6. No unrelated change, reset/clean or agent commit.

Bilingual sources read/compared: [roadmap gates/subsets](implementation-roadmap.md), [FR-015/016 and NFR-006](requirements.md), [AC-015/016/026](acceptance-criteria.md), [T-015/016/026](testing-strategy.md), [storage/recovery](storage-and-recovery.md), [pre-M13](pre-m13-review.md), [resources](performance-and-resources.md), N and M.2–M.5. Ratified [L.3/L.2](milestone-m13-compaction-trigger.md), [ADR-005 H.1/J](adr/ADR-005-persistence-strategy.md) and [ADR-010](adr/ADR-010-session-profile.md) supersede historical PROPOSED labels; Phase I remains PROPOSED. No normative text changed.

Essential reconciliation: ACTION REQUIRED meant work executable in this sprint; the arrow denotes its actual outcome, not another future phase.

| Requirement | Mandatory for M13? | Available evidence / state | Closing action |
|---|---|---|---|
| FR-015 / AC-015 / T-015 | Yes | VERIFIED official cases: F/E suffix/epoch, F/K retry/term, N hash/sessions/failover/restart | Link named evidence below and full regression; no demonstrated missing case |
| FR-016 / AC-016 / T-016, crash property | Yes | ACTION REQUIRED → VERIFIED in declared finite domain: qualified finals for all 1788 existing images | Existing reporter applied to each M.2 walk image, same enumeration/bound;66-cut matrix below |
| NFR-006 / AC-026 / T-026, quota/peak/install/compaction | Yes, M13 subset | ACTION REQUIRED → VERIFIED storage samples, reservations and deterministic refusals | Measured N cycle/quota regressions; samples and limits below |
| Roadmap complete first bounded-storage version and FR-014/015/016, supported use | Yes; not assigned to M14/M15 | BLOCKED: F/L.3/K paths verified, general activation unavailable/unauthorized; ordinary startup rejects nonzero base | Two concrete operational blockers in final table, no implicit activation |
| C-01/OQ-05 | M13 dependency | VERIFIED/confirmed: codecs, fixtures, v2 identity/config | Regressions/source comparison, no new format |
| C-02/OQ-01 | M13 part yes | Primitives/recovery/controlled cycle VERIFIED; overall CONDITIONALLY READY | Operational boundary blocked; no new hardware guarantee |
| C-03 | M13 part yes | Snapshot/sessions/epoch/controlled cycle VERIFIED; overall CONDITIONALLY READY | Operational M13 part blocked; general checker remains M14 |
| General T-021/022/024/030/031 | No | FUTURE MILESTONE — explicit M14 | No new M14 checker/suite |
| T-025; RAM/CPU/full AC-026 report | No, per roadmap | FUTURE MILESTONE — explicit M15 | Lightweight observations added without early benchmarks or claiming complete general report |

No particular new CLI, concurrent/runtime GC, infinite progress under quota or physical crashes are required/invented. The blocker concerns availability/support of M13 functionality outside the test capability; a hard cap rejecting proposals alone does not establish operational compaction/maintenance.

## T-015: closed evidence without artificial reopening

| Official obligation | Concrete evidence, rerun in final suite |
|---|---|
| Far-behind follower, hash/indices | `TestControlledInstallRPCAndLostFinalAck`; `TestM13IntegratedControlledCycle`: follower empty at birth, byte-identical image, C/A/S convergence |
| Chunk retry and lost final ACK | `TestRuntimeInstallPartialRetryNewTermAndTimeout`, `TestControlledInstallRPCAndLostFinalAck`, `TestOfflineGate2LaggingFollowerLostACKAndTermChange`; chunks do not establish match, obsolete followed by verified AppendEntries |
| Term change/failover/epoch | `TestControlledInstallFailoverWhileFinalRPCIsPending`, `TestRuntimeInstallDrainsBlockedOldWorkerBeforeGenerationSwap`, `TestCompactionTriggerThreeNodesFailoverDuringPreparation` |
| Committed/speculative suffix and vote | E/F install tests, `TestCompactionTriggerPreservesCurrentTermVoteAndRawSpeculativeSuffix`, `TestOfflineGate2HardStateSpeculativeSuffixAndQuota`, `TestOfflineGate2NoDoubleVoteAfterMaintenance` |
| Recovery and sessions/CAS | `TestControlledInstallProcessCrashRestartAndClientRetry`, N and K real restart; full KV/session/fingerprint/result/index comparisons and original successful/failed CAS retries |

**M13 T-015 VERIFIED through authorized explicit paths.** No duplicate new transfer test: literal-case evidence already existed. This neither enables InstallSnapshot through ordinary StartAPI/CLI nor closes M14's global checker.

## T-016 and CRC-A13: final decision under current contract

AC-016: “A crash at every phase leaves at least one recoverable generation.” ACCEPTED AC16-01/02/03 count qualified complete finals, separate P1-material/P1-final/P2/safety, and retain negatives/profiles. T-016 requires CURRENT and recovered generation per case; new reporting records actual CURRENT, selection/error, all final witnesses/checkpoints, model choice and case/manifest hashes. It does not replace CURRENT with an archive.

**CRC-A13 = permitted behavior under F-13/T-013/T-016 rejection contract, not failure of AC-016 final existence alone.** Saved cut2 is an active-WAL write, not a complete publication/cleanup cut. Synced `[0,436)` intact; unguaranteed hard-state frame `[436,512)`, complete but invalid CRC. P1-material=true, P1-final=true through qualified earlier finals at their own checkpoints, **P2=false and ordinary recovery FAIL**. F-13 requires fail-closed/quarantine; reader exposes no partial prefix. No confirmed synchronized-history/quorum-safety violation, nor global availability proved from one root.

SystemCrashModel admits this image in A/B; it is not conveniently excluded as bit rot. The verifiable v1 durability model concerns ProcessCrash with a live kernel and recoverable directories/majority, not P2=true for every A/B image. Reporter literal verdict on diagnostic fixture remains INCONCLUSIVE without supplied domain membership; F-13 here determines the **required reaction**, without resealing manifest/changing reporter. Negative P2 is FAIL of that predicate, neither recovery PASS nor automatic safety failure.

No demonstrated implementation defect requires a fix: ignoring CRC, truncating a complete frame, B fallback or assuming known boundary 436 would be forbidden protocol changes. A future “total A/B authoritative recovery” guarantee would be contradicted and need a separate specification; it is neither ratified nor imposed as a new requirement for this test.

| Retained case | P1-material / P1-final / P2 | Safety and materialization |
|---|---|---|
| CRC-A13 | PASS / PASS / FAIL | No confirmed violation; real image refused, distinct from global safety |
| CURRENT-B13 | PASS / PASS / FAIL | Missing CURRENT at cuts40–42; fail-closed, no fallback |
| ALIAS-CURRENT-B13 | PASS / PASS / FAIL | Abstract nlink2; not materialized with hard links |
| ALIAS-DIR-B13 | PASS / PASS / PASS | Abstract directory-alias positive only, no APFS proof |
| STAGING-ONLY | PASS / FAIL / FAIL | Probe outside official trace, not global AC-016 FAIL |

## Final matrix for every cutpoint

Existing WalkNamespace is rerun **without extending** scenario, choice universe or64-witness/cut bound. ReportNamespaceAcceptance replaces the callback's direct Replay call, performing that same sealed replay followed by final validation independent of CURRENT; original assertions, materialization and negative controls remain. No second oracle/recovery implementation. All1788 images have P1-material/P1-final/literal clause PASS; P2 1776 PASS/12 FAIL; global safety INCONCLUSIVE throughout, distinct from checked byte/namespace/inode relations.

Each row below is a particular cut, not collective PASS without samples. AP=A/ProcessCrash, AS=A/SystemCrashModel, BP=B/ProcessCrash, BS=B/SystemCrashModel. Examined counts assignments, not unique physical images; no equivalence discarded. P2 column totals PASS/FAIL per row; all 12 FAIL are BS at40/41/42 (four/cut). Common final is the intersection of actually qualified names across every cut sample, each at its own C; it does not mean latest commits from another generation are present. ∅ means no authority selected, never alternate selection.

**Allowed images for every row:** M-NS-01/02/03 relation, ≤64KiB data, ≤3 generations, ≤256 events; original M.2 single-axis/combined sampling, not exhaustive Cartesian product. ProcessCrash retains completed effects with a live kernel; SystemCrashModel retains guaranteed bytes/barriers and admits uncertain survival. A conditionally assumes crash-atomic rename; B adds absence/aliases as abstract sensitivity. Each cut still admits unsampled combinations: total count uncomputed, not invented. These are not physically proved possible APFS images. Barriers column lists completed barriers by that cut, in addition to old/A+B baseline.

### Publication

| Cut | Ultimo evento / last event | Barriere / barriers | Esaminate / examined AP,AS,BP,BS | P1 / P1-finale | P2 PASS/FAIL | Safety | CURRENT selezionabile / selectable | Finale comune / common final |
|---|---|---|---|---|---|---|---|---|
| 0 | initial.boundary | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 1 | capture.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 2 | mkdir.invoke gen-3.tmp | old/A+B | 4,4,4,4 | PASS/PASS (16) | 16/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 3 | mkdir.result | old/A+B | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 4 | create.invoke snapshot | old/A+B | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 5 | create.result | old/A+B | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 6 | write.invoke snapshot | old/A+B | 15,15,15,15 | PASS/PASS (60) | 60/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 7 | write.result | old/A+B | 12,12,12,12 | PASS/PASS (48) | 48/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 8 | file_sync.invoke snapshot | old/A+B | 13,13,13,13 | PASS/PASS (52) | 52/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 9 | file_sync.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 10 | close.invoke snapshot | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 11 | close.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 12 | validate.invoke snapshot | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 13 | validate.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 14 | create.invoke wal | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 15 | create.result | old/A+B + snapshot | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 16 | write.invoke wal | old/A+B + snapshot | 17,17,17,17 | PASS/PASS (68) | 68/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 17 | write.result | old/A+B + snapshot | 14,14,14,14 | PASS/PASS (56) | 56/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 18 | file_sync.invoke wal | old/A+B + snapshot | 15,15,15,15 | PASS/PASS (60) | 60/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 19 | file_sync.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 20 | close.invoke wal | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 21 | close.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 22 | validate.invoke wal | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 23 | validate.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 24 | dir_sync.invoke gen-3.tmp | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 25 | dir_sync.result | old/A+B + snapshot + WAL + staging | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 26 | rename.invoke gen-3.tmp→gen-3 | old/A+B + snapshot + WAL + staging | 6,8,6,10 | PASS/PASS (30) | 30/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 27 | rename.result | old/A+B + snapshot + WAL + staging | 7,7,9,9 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 28 | dir_sync.invoke root | old/A+B + snapshot + WAL + staging | 8,8,10,10 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 29 | dir_sync.result | old/A+B + snapshot + WAL + staging + root(gen) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 30 | create.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 4,4,4,4 | PASS/PASS (16) | 16/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 31 | create.result | old/A+B + snapshot + WAL + staging + root(gen) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 32 | write.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 13,13,13,13 | PASS/PASS (52) | 52/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 33 | write.result | old/A+B + snapshot + WAL + staging + root(gen) | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 34 | file_sync.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 11,11,11,11 | PASS/PASS (44) | 44/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 35 | file_sync.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 36 | close.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 37 | close.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 38 | validate.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 39 | validate.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 40 | rename.invoke CURRENT.tmp→CURRENT | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,8,6,14 | PASS/PASS (34) | 30/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 41 | rename.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 7,7,13,13 | PASS/PASS (40) | 36/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 42 | dir_sync.invoke root | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 8,8,14,14 | PASS/PASS (44) | 40/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 43 | dir_sync.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 44 | publication.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 45 | writer_open.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 46 | writer_adopt.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 47 | old_closed.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 48 | core_handoff.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 49 | terminal.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |

### Cleanup

| Cut | Ultimo evento / last event | Barriere / barriers | Esaminate / examined AP,AS,BP,BS | P1 / P1-finale | P2 PASS/FAIL | Safety | CURRENT selezionabile / selectable | Finale comune / common final |
|---|---|---|---|---|---|---|---|---|
| 0 | initial.boundary | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 1 | gc_plan.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 2 | gc_revalidate.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 3 | gc_retire.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 4 | unlink.invoke wal | old/A+B | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 5 | unlink.result | old/A+B | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 6 | dir_sync.invoke | old/A+B | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 7 | dir_sync.result | old/A+B + G(wal) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 8 | unlink.invoke snapshot | old/A+B + G(wal) | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 9 | unlink.result | old/A+B + G(wal) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 10 | dir_sync.invoke | old/A+B + G(wal) | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 11 | dir_sync.result | old/A+B + G(wal) + G(snapshot) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 12 | rmdir.invoke gen-1 | old/A+B + G(wal) + G(snapshot) | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 13 | rmdir.result | old/A+B + G(wal) + G(snapshot) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 14 | dir_sync.invoke | old/A+B + G(wal) + G(snapshot) | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 15 | dir_sync.result | old/A+B + G(wal) + G(snapshot) + root(rmdir) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |


AC-016 clause PASS concerns **all actually examined images** at approved cuts, not mathematical proof of all allowed combinations. This closes N's concrete missing final-axis reporting. Negative P2 is not promoted, nor global safety declared. Regenerate per-case dossier: `go test -p=1 ./internal/faultsim -run 'TestNamespace(PublicationCoverage|CleanupCoverageAndRestart)$' -count=1 -v`; CLOSURE_CASE rows contain seed/choice/cut/operation, CURRENT, case/manifest hashes, witnesses and all axes. Verification log `/tmp/quorumkv-closure-model.log`; documents do not depend on its retention.

Complementary real evidence remains B/G/L.3/H.1/K from [N matrix](milestone-m13-integrated-cycle-verification.md#ac-016-cutpoints-and-axes-separate-evidence):16 publication seams, write/Sync/Close/rename errors, handoff, seven cleanup seams/six ordered actions, partial errors/quarantine and child ProcessCrash. Reread/rerun by full suite, not replaced by model. L.3 cuts before CURRENT rename and after root Sync retain C3/N4 with speculation unapplied; an exit does not simulate power loss. **M13 T-016/AC-016: VERIFIED within approved finite domain and named real cases; total P2 and physical guarantees unproved, not required as new gates.**

## T-026: final measurements and limits

N cycle behavior unchanged: seed73, three services in one process, v2, private K roots, manual compaction clock,25s deadline/5s cleanup. Configuration trace `ae47e379172b9a17dfde5d2a6f7112988a9b21191adc7a7b0ad612b9ec263ce3`. New getrusage(RUSAGE_SELF)/runtime.MemStats observations, no high-frequency sampling, additional load or benchmark. Local Darwin getrusage(2) manual specifies ru_maxrss in **bytes**.

| Isolated native observation | Value / interpretation |
|---|---|
| Selected WAL before compaction | 1247 bytes; archive 1610 |
| Source WAL after six operations during capture | 3241 bytes |
| New snapshot / WAL at writer.active | 1204 /1381 bytes; previous snapshot 991 |
| Largest observed staging | One generation;2585 snapshot+WAL bytes |
| Sampled publication peak | 9466 bytes, includes CURRENT.tmp; writer.active 9229 |
| Largest sampled per-root cycle usage | 12132 bytes before GC; not exact physical/global maximum |
| Authorized target GC | 12132→10200 bytes;1932 freed (=1610 WAL+322 snapshot),3→2 generations |
| After second restart/new reads/retries | Roots [11375,11807,8773] bytes, all2 generations, zero staging |
| Wall / user CPU / system CPU | 4.020731 /0.197699 /0.085776 seconds |
| Average CPU relative to one core | 7.0503%; includes harness/HTTP, not idle/steady-state |
| RSS high-water before/after | 11747328 /22970368 bytes; test-process lifetime maximum, not RSS delta or three separate processes |
| HeapAlloc before/after / Go Sys after | 160208 /1697840 /14076168 bytes; endpoints, not heap peak |
| Goroutines before/after stopped nodes | 2 /2; not global worker peak |

Storage bytes sum regular-file lengths at seams/stops, not APFS blocks or total SSD usage. The new test does not measure continuous global maximum: **peak cap/refusal** is separately checked by old+new+staging+control reservations and boundary tests, without pretending samples are complete. No production RAM/CPU promise inferred from 22.97MB test RSS.

Deterministic refusals: dataset/queues through `TestT009KeyQuota`, `TestT009LogicalByteQuota`, `TestT008QueueFullAndBlockingBackpressure` and M11 session regressions; simulated space via `TestPublicationAdmissionQuotaNamingAndShutdown`, `TestCapturedLiveQuotaBoundaryAndBorrowedOwnerValidation`, `TestCompactionTriggerRealPublicationQuotaRearmAndRecovery`, WAL admission tests, `TestGCIsolatedQuotaVariants`, `TestOfflineGate2PartialSyncQuotaAndRestartRefusal`, `TestOfflineGate2HardStateSpeculativeSuffixAndQuota`. Inclusive 32MiB reservation,8 MiB WAL and consensus/control reserves unchanged; no disk filled. **M13 T-026 VERIFIED for quotas, reservations and measured cycle**. RAM/CPU/full AC-026/T-026 report remains M15 by explicit roadmap assignment, not because ignored.

## Operational verification performed and missing boundary

Authorized cycle PASS: three-node quorum, PUT/DELETE/GET/CAS, dedup/original results, trigger/capture/SYNC/CURRENT/handoff, InstallSnapshot follower empty at birth, higher-term failover, stop/join/snapshot-aware recovery, qualified K GC A=gen-3/B=gen-2/G=gen-1, exact six H.1 actions, diagnose/close, restart/full comparison. No unknown success, speculative promotion or B fallback. Final C=A=L=N37/term8 in sample; other tests retain N>C and same-term vote. ProcessCrash and shutdown remain separate.

Ordinary operational code is unambiguous: [server.Run](../../internal/server/run.go) calls node.StartAPI; [node](../../internal/node/node.go) uses snapshots=false/install=false/trigger=nil; [wal.open](../../internal/wal/open.go) returns ErrSnapshot for nonzero base/term. `TestSnapshotBootstrapFailureBeforeListenAndLockRelease/default-disabled` checks pre-listener refusal and LOCK release. This is the intended approved-scope guard, not a newly introduced bug.

ACCEPTED L.2 decision 8 limits trigger to temporary v2 harness and authorizes no endpoint/default/CLI; ACCEPTED J limits adoption/cleanup to roots minted by synthetic constructor, forbids arbitrary-root adoption and leaves operational startup support separate. Leaving the harness is not an already approved option that can be enabled as a localized fix. Roadmap assigns M13 snapshot/compaction functionality for the first bounded-storage version, within the M13 gate, without assigning it to M14/M15. N explicitly left that acceptance open. Roadmap prescribes no particular CLI: the blocker is supported operational availability, whereas current approvals cover only the synthetic capability.

## Exact blockers and minimum intervention

| Missing obligation | Insufficient evidence / counterproof | Why it blocks | Minimum technical correction | Indispensable human decision | Closing test |
|---|---|---|---|---|---|
| FR-014/015/016 + M13 gate: supported snapshot-aware startup/install/compaction path | Run→StartAPI→WAL-only; default-disabled refuses nonzero base; trigger only ForTesting | F/L.3/N prove components/integration, not availability of operational compactable version | Connect existing C/F/L.3 to a supported v2 entry with validation/ownership/quotas; no new algorithm/format | Explicitly extend L.2 decision 8 and approve operational boundary/bootstrap/restart/activation; renaming method/flag insufficient | Three synthetic roots via supported entry, real thresholds with test clock, publication, lagging follower, nonzero restart and original GET/CAS; no test opt-in replacing entry |
| FR-016 +32MiB quota: recoverable maintenance outside synthetic capability | H.1/J/K delete only minted roots with three stopped/joined nodes; cannot adopt operational directories | Isolated executor cannot be credited as ordinary cleanup or have guards removed to retain its proof | Support **offline** maintenance of authorized directories with verified provenance/locks/lifecycle/restart, reusing unchanged H.1/J | Approve adoption/supervisor fencing outside synthetic roots, including restart after error/partial result; no runtime GC required | Supported startup→stop3→existing LOCK acquisition→dry-run→one G→six barriers→diagnose→restart; partial errors retain restart denial |

This is one operational boundary with two concrete effects, not further audit phases. No new persistence protocol/policy chosen here. Assignment permits fixing demonstrated defects, not implicitly exceeding these ACCEPTED limits. No extra T-015 or CRC blocker invented to justify the verdict.

## Final checks, Git and guarantees

Verified environment: Go1.27.4 darwin/arm64, macOS27.2.1 build26B131; M5/32GB hardware as stated in assignment. GOMAXPROCS=2, `/tmp/quorumkv-go-cache`, GOPROXY=off/GOSUMDB=off, serial packages. Every check below PASS; no benchmark or M.2 enumeration expansion.

| Check | Actual execution/result |
|---|---|
| Full suite | `go test -p=1 ./... -count=1 -timeout=180s`; M01–M13/named tests included, log `/tmp/quorumkv-closure-full.log` |
| Targeted model/reporting | Publication 50 cuts/1512 assignments, cleanup 16/276; reporter for all 1788 images, five M.5 cases, CRC/tail and saved fixture replay; log `/tmp/quorumkv-closure-model.log` |
| Integrated cycle/resources | `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=1 -v`; log `/tmp/quorumkv-closure-cycle.log`, INTEGRATED_EVIDENCE/CLOSURE_RESOURCES |
| Targeted race | Snapshot22.515s, node10.939s, raft2.866s, faultsim6.471s; log `/tmp/quorumkv-closure-race.log` |
| Static/build/format | `go vet -p=1 ./...`; `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; gofmt/whitespace diff |
| Fixtures/profile/dependencies | `python3 docs/fixtures/verify_canonical_v1.py` PASS; Go snapshot/v2 session/recovery tests included; fixtures/go.mod unchanged, no go.sum added, no dependency added |
| IT/EN | Same66 cuts/counts/axes/states/blockers; links/semantic parity checked |
| Lifecycle | Test-required stop/join/LOCK checks PASS; test processes terminated and final residual-process check negative |

Actual race selector: `go test -race -p=1 ./internal/snapshot ./internal/node ./internal/raft ./internal/faultsim -run 'Test(M13IntegratedControlledCycle|OfflineGate2PartialSyncQuotaAndRestartRefusal|GCIsolatedH1Matrix|CompactionTrigger|ControlledInstall|NamespaceAcceptance|NamespaceSavedReplayFixtures)' -count=1 -timeout=180s`. Targeted model: `TestNamespace(PublicationCoverage|CleanupCoverageAndRestart|AcceptanceFiveCases|SavedReplayFixtures|FullCRCAndIncompleteTail)$`. Child-only helpers normally skip in direct suite execution and are invoked by parents, not counted as independently executed scenarios. A regression asserting oracle FAIL passes without turning that predicate positive.

Reported RSS/CPU observations concern the **isolated native** run, not full/race suite. Two endpoint observations imply no absolute goroutine-leak proof. Model log about 2.26 MiB, under10MiB; regenerated by test without extra physical fixtures or retaining all images in RAM.

Changes: new `internal/faultsim/namespace_closure_test.go` helper and two namespace-test callbacks to complete final axis on existing walk; new `internal/snapshot/closure_resources_test.go` and two measurement calls in N cycle; only these two final bilingual documents. No production, algorithm, MNS model, M.5 reporter, fixture, ACCEPTED ADR, requirement, H.1/J retention, dependency or startup change. No demonstrated production bug corrected; no existing test weakened.

**Single verdict: M13 BLOCKED — EXACT CLOSURE BLOCKERS IDENTIFIED.** T-015 VERIFIED in executed M13 scope; T-016 existence/reactions VERIFIED in declared finite domain, negative P2 retained; T-026 M13 subset VERIFIED, operational quota dependent on blockers above. C-01 confirmed; overall C-02/C-03 CONDITIONALLY READY. Roadmap/official test state not updated to COMPLETED because overall closure conditions are unsatisfied. Single necessary next step: approve the concrete operational boundary above, not another audit sequence, model extension or CRC fix.

Final HEAD 0dff070 unchanged, four new/modified test files and two reports, no Git commit. M14/M15 not started; no power-loss/APFS/global-safety claim. Additional budget **€0**, no external service/network/download, real data, OS crash or SSD saturation.
