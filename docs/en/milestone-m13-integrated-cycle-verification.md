# M13 Phase N — Controlled integrated cycle verification

[Index](README.md) · [Italiano](../it/milestone-m13-integrated-cycle-verification.md) · [Gate 1 matrix](milestone-m13-integrated-acceptance-matrix.md)

1 December 2026. **M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED.** Gate 1 **INTEGRATED ACCEPTANCE TESTING AUTHORIZED**; Gate 2 verified within the scope below. Overall M13 **PARTIALLY COMPLETED**. The new test establishes neither universal P2, physical crash behavior, nor full T-015/T-016/T-026 acceptance.

## Configuration and activation

Clean baseline HEAD `714ae73`, with M.5 already committed. Only new Go file: `internal/snapshot/integrated_cycle_test.go`, external snapshot_test package, darwin build. It reuses existing K ownership/lifecycle harness, real node/Raft services, HTTP and loopback transport, G capture/publisher/switch, L.3 trigger, F RPC and C recovery. No second implementation of these components. No existing file changed.

Three synthetic K-owned roots, v2 profile, initial inventory [2,2,1] generations: first two nodes S=4/C=10/N=11, third empty at birth and started only after compaction. No WAL removed to force lag. At most three simultaneous services in one test process; this new test performs controlled shutdown/join, **not** a process kill. Real process crashes belong to separate regressions listed below. No public ports, cloud, benchmark or OS crash.

Cycle timeout 25 s, independent cleanup 5 s; Go 1.27.4 darwin/arm64, GOMAXPROCS=2, serial packages. Manual compaction clock, test threshold AppliedEntries=1; production cooldown 30,000 ms and ordinary election clock unchanged. No new compaction ticker: polling only belongs to test waits. Scenario seed **73** identifies the fixed workload; it does not control elections, ephemeral ports or OS scheduling.

Reproduce: `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=2 -v`. The test emits `INTEGRATED_EVIDENCE` JSON, version `quorumkv-m13-integrated-N-v1`: seed, actual configuration hash, operations/responses, committed slots, term/C/A/N/S, publisher stages, measurements, retention and GC result. Repetition compares semantics; identical traces across runs are not promised. Deterministic byte-for-byte replay remains the existing M12/M.2 manifest replay, rerun unchanged in regressions.

## Confirmed history and deduplication

Example from the two native repetitions: initial leader n2/term5, snapshot S=10, C=N=18 at terminal. Initially speculative slot11 can legitimately become committed through the new leader's noop at slot12; it is neither declared discarded nor applied before commitment. The suffix received during preparation is retained by G.

| Real operation during detached capture | Example committed slot | Result |
|---|---:|---|
| PUT x=A, client e… seq1 | 13 | completed |
| Retry original failed CAS, client 00…05 seq1 | 14 | applied=false, **original index3**, even though x is now A |
| PUT y=A, client a… seq1 | 15 | completed |
| DELETE y, client a… seq2 | 16 | deleted=true |
| CAS x: A→Q, client d… seq1 | 17 | applied=true |
| CAS x: Z→R, client f… seq1 | 18 | applied=false |

After catch-up, failover and each of the two restarts: GET x=Q, GET y absent, retry original successful CAS index2/applied=true and failed CAS index3/applied=false. Example slots for these four groups: 19–22, 24–27, 29–32, 34–37; election noops occupy23/28/33. Every response must be completed and tied to a real log entry in the newly committed range, even when a deduplicated result has an earlier index. Unknown never becomes success. The trace retains command and slot separately from result index.

Recovery comparisons read only actual CURRENT, validate manifest, snapshot digest/base, WAL and checkpoint, then reuse PrepareCompaction/RecoverCommitted for canonical state at C. KV, LogicalBytes and **all sessions** are compared in full after restarts: client/sequence/digest/kind/result/index, not just x or two CAS booleans. No result beyond C. Terms never regress; a vote remains identical within an unchanged term. Recovery does not promote C+1..N. Specific regressions also preserve a still-speculative suffix, which the N example alone does not establish because it ends with C=N.

## Trigger, installation, failover and recovery

29,999 ms: zero attempts. At30,000 ms: one attempt in R; pause at capture.released, concurrent operations, release, Completed=1/Failed=0 and actual terminal. Two Evaluate calls at the same time admit no second attempt. A future pending request in cooldown is legitimate after entries arrive beyond S; it is not a second active worker.

Existing stages are sampled before/after writes and Sync, generation/CURRENT rename, root Sync and writer handoff. The image transferred to follower3 is compared **byte for byte** with the leader's selected image, alongside base and apply/commit progress. StopNodeForTesting stops the leader: its replacement has a higher term and preserves confirmations and CAS. StopForTesting joins all workers; K verifies durable state and three LOCKs before allowing explicit, never automatic, restart.

Native example1: after first restart all term7/C=A=N32, bases [4,10,10]; after maintenance and second restart term8/C=A=N37, same bases. Votes checked against local durable floors. ScheduledApplyIndex and LastApplied converge to live C before final stop; canonical disk replay ends at C. Final CURRENT selections [gen-2,gen-3,gen-2], not the globally highest ordinal. No fallback, rewind or old-map restore during handoff.

## Conditional offline GC and file ownership

Both native repetitions qualified **A=gen-3, B=gen-2, G=gen-1** on the former leader through K. No metadata were added or modified to force eligibility: S=10, G.C=10, exact coverage of suffix11; B remains independently recoverable at its own checkpoint and is never proposed as fallback for latest successes.

Existing Open/Preview/Execute verify: three services stopped+Done, drained workers/RPC/writers/readers, owned roots, existing LOCKs in NodeID order, identity/inventory/epoch/CURRENT, no unknown files/quarantine, valid A/B, dependency closure and raw coverage through N, one candidate, quotas and revalidated ticket. The test additionally attempts external acquisition of every LOCK, which must fail. Dry-run leaves the whole tree unchanged.

Explicit execution, one generation: `unlink:G/wal → sync:G → unlink:G/snapshot → sync:G → rmdir:G → sync:root`. Exact order, Complete/Validated, no quarantine and three removed paths checked. All protected paths and other roots remain byte/metadata identical; only G and target-root mtime may change. K Diagnose/Close recompare chains and history; subsequent restart requires RestartPermitted, followed by full distributed and canonical checks.

If Preview refuses under another schedule, the test **never** calls Execute: it preserves the exact tree and reports reason/GC inadmissibility; that subscenario remains OPEN/PARTIAL. If Execute fails or is uncertain, the test fails before Start, closes the session retaining restart denial/quarantine, and leaves all nodes stopped. Partial errors, idempotency, diagnostics and denied restart are covered by existing K/H.1 tests, not reinjected into every nominal-cycle repetition. Runtime GC and ordinary startup remain unchanged.

## AC-016 cutpoints and axes: separate evidence

The rows below map **individual named subcases** of rerun B/G tests: `TestGenerationPublicationCutMatrix/<cut>` and `TestCapturedLivePublicationCutMatrixRetainsBothGenerations/<cut>`. These are seam faults with a live kernel and owner close, neither SystemCrashModel nor kills. Valid old CURRENT/gen-1 form the initial state; new snapshot/WAL form the candidate. Allowed image here = effects actually completed on the temporary filesystem; no abstract enumeration of lost bytes. Cycle N observes the same stages without interrupting them.

For every row P1-material/P1-final PASS follows from the recovered final pair; P2 PASS is **at the B/G subcase's own checkpoint and reference**, neither universal P2 nor the N history. Local safety checks pass (no staging/fallback/old-state selection), global Raft safety INCONCLUSIVE. PASS concerns that subcase's reaction/recovery, not all T-016. Names below omit the publish. prefix used by N stages.

| Exact cut | Interrupted operation / candidate barriers already completed | Actual verified CURRENT / image |
|---|---|---|
| generation.before-create | Before creation, no new barrier | Old, initial base |
| snapshot.before-create | Staging created, no file Sync | Old; staging not selected |
| snapshot.written | Snapshot write completed, before Sync | Old; candidate bytes not authoritative |
| snapshot.synced | Snapshot File.Sync completed | Old; WAL still incomplete |
| wal.before-create | Snapshot Sync/Close/validate completed | Old |
| wal.written | WAL write completed, before WAL Sync | Old |
| wal.synced | WAL File.Sync completed | Old |
| generation.before-rename | Pair validated and staging DirSync completed | Old |
| generation.renamed | Final rename completed, before root Sync | Old; final not selected |
| current.before-publication | Final generation root Sync completed | Old |
| current.before-create | Before CURRENT.tmp creation | Old |
| current.written | Manifest write completed, before Sync | Old |
| current.synced | Manifest File.Sync completed | Old |
| current.before-rename | Manifest Close/validate completed | Old |
| current.renamed | CURRENT rename completed, root Sync not yet completed | New; uncertain owner, no ack/rollback |
| current.directory-synced | CURRENT root Sync completed | New durable |


Additional seams/barriers in the same acceptance scope, rerun with a local reference:

| Exact point / subcase | Previous state, operation and barrier | Verified image / outcome and limit |
|---|---|---|
| B `TestGenerationIOErrorsAndSuccessfulShortWrites/sync-generation` | Snapshot/WAL file Sync succeeded, staging DirSync fails | Old CURRENT recoverable; no ack, local reaction PASS |
| B `…/sync-root-generation` | Final rename succeeded, root Sync fails | Old CURRENT; new final not selected, local PASS |
| B `…/sync-root-current` | CURRENT rename succeeded, root Sync fails | New CURRENT observed with live kernel, uncertain owner; ack refusal/recovery PASS, not power loss |
| L.3 `TestCompactionTriggerPublicationFaultsPreserveAuthoritativeRecovery/handoff.before-reopen` | CURRENT root Sync completed, before writer reopen | New authority, X/Completed0/Failed1, C3 recovery/results preserved |
| L.3 `…/handoff.before-old-close` | New writer opened, before old close | New authority, no success for faulted attempt |
| L.3 `…/generation.published` | Publication/writer handoff reached | CURRENT/metadata/suffix/sessions checked at recovery |
| L.3 `…/writer.active` | New writer active, before attempt completion | Consistent recovery, no old-file deletion |

In these rows positive P1-material/final and P2 concern only the actually recovered image and local history; global safety INCONCLUSIVE. Model: synthetic I/O/seam fault with live kernel, A/B profile not applicable; no enumeration of possible SystemCrashModel images. Separate L.3 suffix test additionally checks updated vote and N>C, neither inferred from a simple publisher success.

Two separate real kills in L.3 `TestCompactionTriggerOwnedProcessCrashBeforeAfterPublication`: publish.current.before-rename → gen-1/base0, publish.current.directory-synced → gen-2/base3. Both ProcessCrash with a live kernel, C3/N4 and compared hard state/sessions/suffix, speculative4 unapplied: P1-material/final and authoritative recovery PASS within that scope; no SystemCrashModel conclusion. `TestLiveSwitchChildCrashAfterPublicationInThreeNodeCluster` adds child crash after publication and failover/retry.

H.1 cleanup `TestGCIsolatedH1Matrix/10_partial_cleanup/<cut>` and partial K tests verify individually:

| Cut | Reached barrier / G state | Authority and local result |
|---|---|---|
| before-unlink | No deletion | Valid A/B, refusal without delete |
| wal-unlinked | WAL unlink succeeded, G Sync pending | Partial G retained; A selected |
| wal-synced | First G Sync completed | WAL durably absent within the tested scope |
| snapshot-unlinked | Snapshot unlink succeeded, second Sync pending | Partial G; no further delete after error |
| snapshot-synced | Second G Sync completed | Empty G, A/B protected |
| directory-removed | G rmdir succeeded, root Sync pending | Possible final uncertainty, no automatic restart |
| root-synced | Root Sync completed | Delete protocol completed; diagnosis still mandatory |

These synthetic faults preserve A/B and check recovery/history at their own checkpoint: positive P1/P1-final, positive local P2 when diagnosed, refusal/quarantine separate from Execute success. Three sync-1/2/3 errors and EACCES/EIO/ENOENT have their own subcases. H.1/K crash-child tests are separate ProcessCrash evidence. Their PASS supplies no global safety/coverage percentage.

For **SystemCrashModel**, the per-image matrix source is M.2 manifest/trace, not the nominal table: 50 publication and16 cleanup cuts, A/B × ProcessCrash/SystemCrashModel, 1788 bounded assignments rerun without extending coverage. M.5 recalculates P1-final on targeted cases, not retroactively on all1788. CRC-A13, CURRENT-B13, ALIAS-CURRENT-B13, ALIAS-DIR-B13, STAGING-ONLY retain Gate1 outcomes (true/true/false; true/true/false; true/true/false; true/true/true; true/false/false). Global safety INCONCLUSIVE, not FAIL inferred from P2. No final-axis PASS invented for other unreported cases: specific final evidence still needs consolidation. Full combinatorial coverage unproven; B remains abstract sensitivity, not observed APFS behavior.

## Lightweight measurements and T-026

Bytes = sum of regular-file lengths at observed seams; neither SSD allocation, RSS/CPU nor exact global maximum. Before leader compaction: active WAL1247, archived WAL1610, snapshots991+322, total4649 bytes. During preparation with six operations: source WAL3241; new snapshot1204, new WAL1381. Largest publication sample9466 bytes with CURRENT.tmp; writer-active9229. Largest observed staging: one generation/2585 snapshot+WAL bytes. Largest whole-cycle sample in native1:12378 bytes before GC (native2:12132).

Native1 GC: target12378→10446 bytes before restart, **1932 bytes** freed (=gen-1/wal1610+snapshot322), generations3→2, A/B/CURRENT intact. Subsequent read/retry/noop workload grows target to11621; this is not immediate post-GC space. Final three-node totals [11557,11621,8898], zero staging. Asserted limits: three generations and32MiB per root at stopped sampling; existing policy/reservations enforce their limits during publication. No indefinite bounded-storage guarantee.

No invented writer/worker counters: the new cycle proves one admitted attempt, actual stop/join and locks, not a numerical global goroutine/handle peak. Quota refusals/accounting peaks come from regressions `TestCompactionTriggerRealPublicationQuotaRearmAndRecovery`, `TestCompactionTriggerPreservesCurrentTermVoteAndRawSpeculativeSuffix`, WAL admission tests, `TestGCIsolatedQuotaVariants` and K. RSS/CPU/full report remain unmeasured; general comparative work belongs to M15.

## Final checks and limitations

Checks actually run, all PASS:

| Check | Command / scope |
|---|---|
| Two native repetitions + final check | `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=2 -v`, then count1 on final version with vote/cursor trace |
| Full regressions | `go test -p=1 ./... -count=1 -timeout=180s`: M01–M12 and M13 A–M.5, including M11 dedup, C recovery, G switch, F RPC, L.3 trigger and H.1/K; child-only helpers normally skip and are invoked by their parents |
| Targeted fault injection | B/G/H.1/K/L.3 matrices and owned child processes included in regressions; no OS crash |
| Replay/counterexamples/reporting | `go test -p=1 ./internal/faultsim -run 'TestNamespace(PublicationCoverage\|CleanupCoverageAndRestart\|SavedReplayFixtures\|FullCRCAndIncompleteTail\|Acceptance)' -count=1 -v`; detailed log `/tmp/quorumkv-n-replay.log` |
| Targeted race | `go test -race -p=1 ./internal/snapshot ./internal/node ./internal/raft ./internal/faultsim -run 'Test(M13IntegratedControlledCycle\|OfflineGate2\|GCIsolatedH1Matrix\|GCIsolatedQuotaVariants\|CompactionTrigger\|LiveSwitch\|ControlledInstall\|NamespaceAcceptance\|NamespaceSavedReplayFixtures)' -count=1 -timeout=180s` |
| Format/static/build | gofmt on new test, `go vet -p=1 ./...`, `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`, whitespace diff |
| Canonical/v2/dependencies | `python3 docs/fixtures/verify_canonical_v1.py` PASS; full suite v1/v2 codec/session tests; go.mod, fixtures and every tracked file byte-identical to HEAD, no dependency added |
| Documents/lifecycle | IT/EN semantic equivalence, local links and states checked; no remaining test process at final inspection |

Temporary cache, GOPROXY=off/GOSUMDB=off, no downloads. Transient logs `/tmp/quorumkv-n-{cycle,cycle-final,regression,race,replay,vet,build}.log`; regenerate traces with the command above. Configuration hashes of the two native examples: `b3833ff4cb2e54db6e04727907c53f6066771cb0f5a2863bb343a8132f6fb771` and `d2f577d60c0a58bde65f15960576d6d01232bdd9396092c6c15a9e909d62d657`; ephemeral addresses differ. Final verification: term8/vote n1 and C=A=L=N37 on all nodes.

Actual M.2 replay: publication [366,370,382,394] assignments in A/Process,A/System,B/Process,B/System order; cleanup [66,72,66,72], total1788. Twelve negative B/System occurrences and nine unmaterializable occurrences retained; 46 distinct full publication images materialized and4 cleanup images. M.5 reporting and CRC/CURRENT fixtures passed their assertions **retaining** negative axes, without claiming successful recovery for refused images.

Corrections confined to the new test during development: future cooldown pending allowed after success; entry11 can legitimately commit through noop12; preview can actually be eligible; Candidates includes directory and two files despite there being only one generation G. No component modified to change these outcomes.

| Gate / requirement | State after N and remaining obligation |
|---|---|
| Gate1 | INTEGRATED ACCEPTANCE TESTING AUTHORIZED |
| Gate2 / Phase N | M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED within controlled scope |
| FR-015/AC-015/T-015 | Named subsets VERIFIED; full requirement/test OPEN/PARTIAL. Chunk retry/lost ACK/term change/epoch have rerun F/K evidence; single N cycle does not contain every interleaving |
| FR-016/AC-016/T-016 | Cycle and admissible cleanup VERIFIED; full OPEN/PARTIAL. Per-image final matrix, remaining combinations and operational acceptance not replaced by cycle; negative P2 retained |
| NFR-006/AC-026/T-026 | Storage samples/quotas/lifecycle VERIFIED; full OPEN/PARTIAL. Exact global peak and complete resource reports missing |
| C-01 | Confirmed within existing scope |
| C-02/OQ-01 | CONDITIONALLY READY, no new hardware validation |
| C-03 | CONDITIONALLY READY, general M14 checker not run |
| M13 | PARTIALLY COMPLETED |

No new correctness blocker in the subset; total A/B authoritative recoverability, general linearizability, physical durability and exhaustive coverage unproven. **Single next priority:** complete the T-016 acceptance dossier per image/cut and final axis, stating remaining combinations and supported operational scope for project-owner review. This neither requires nor authorizes recovery changes, runtime GC or M14.

Final Git HEAD714ae73 unchanged: five new files (four IT/EN documents and one test), no previous source, fixture, ADR, requirement, model/reporter, dependency or startup changed. No commit, residual process or real dataset involved. Additional budget **€0**.
