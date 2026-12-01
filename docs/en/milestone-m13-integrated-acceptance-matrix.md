# M13 Phase N — Integrated acceptance matrix

[Index](README.md) · [Italiano](../it/milestone-m13-integrated-acceptance-matrix.md) · [M.5 reporting](milestone-m13-ac016-acceptance-reporting.md)

1 December 2026. **Gate 1: INTEGRATED ACCEPTANCE TESTING AUTHORIZED**, for the controlled subset defined below. Matrix written before new N code/scenarios. Neither full M13 acceptance nor permission to change recovery/models.

## Baseline and sources

Initially clean Git; HEAD `714ae73` (`test(storage): add multi-axis AC-016 acceptance reporting`), preceded by `87dbcf2`, `d9652a5`, `e536cd6`, `03c5489`. M.5 recorded and verifiable; no unrelated changes. M.2/M.3/M.4/M.5 and fixtures retained; no agent reset, clean or commit.

Normative sources: [roadmap](implementation-roadmap.md), [requirements](requirements.md), [criteria](acceptance-criteria.md), [tests](testing-strategy.md), [failure model](failure-model.md), [storage/recovery](storage-and-recovery.md), [macOS contract](macos-storage-contract.md), [fault injection](fault-injection.md), [C-01/C-02/C-03 audit](architecture-review.md), ADR-005/010 with ACCEPTED H.1/J and clarifications. Evidence sources: bilingual A–K, L.3, M.2–M.5 reports, L matrix, snapshot/InstallSnapshot/node/trigger/K lifecycle/MNS/reporting code and tests. Historical L statements “trigger unimplemented”/“model missing” are superseded by L.3/M.2, not reopened obligations.

## CRC-A13: eight eligibility answers

1. Saved cut2 is an active-WAL write, not itself a publication/cleanup sequence or entire-cycle stop. It is nevertheless relevant to the official **rejection subcase**: failure-model **F-13 — Restart; CRC error**, linked to **T-013/T-016**, and pre-m13-review **T-015/T-016 checksum/truncation → rejection without partial state**. This mapping is not normal-recovery PASS from a published generation.
2. Complete invalid frame is admitted by M-NS-01 in SystemCrashModel A/B: zero in an uncertain byte, not external bit rot invented to exclude the image. It is not nominal ProcessCrash with completed original-byte write retained.
3. AC-016's literal clause, clarified by AC16-01, requires a qualified final: P1-final true through gen-1/gen-2. Positive image existence, not full criterion completion.
4. Authoritative recovery/history preservation are separate contracts: storage-and-recovery “Recovery”, FR-013/014, NFR-003/AC-023 and C-02/C-03. P1-final replaces none.
5. **Rejection is prescribed** for a complete invalid-CRC frame: storage-and-recovery WAL sections and F-13. No record skipping/repair/fallback; availability only through healthy peers where present. Successful startup of that corrupt directory is not required. Tested durability concerns ProcessCrash with recoverable durable majority/intact directories, not universal P2 over SystemCrashModel images.
6. Intact `[0,436)`, uncertain `[436,512)`, byte460 0x7b→0, CRC 0x9120ae07 versus 0x6315c9ea; unguaranteed term5/vote n3 hard-state frame. C6/N9/term4/vote n2 and KV/sessions materially retained (M.3). Sufficient only for an existence witness, not ordinary recovery.
7. **P2 remains false**, ordinary recovery unavailable on that image, FAIL for that property. Rejection control is positive; no confirmed safety violation is not recoverability PASS. History is neither served nor promoted from an archive. No global Raft/quorum loss inferred from one root.
8. No express obligation requires ignoring CRC to close T-016, and no synchronized guarantee is demonstrably violated: no correctness blocker preventing an intact-directory cycle. Stronger “P2 always true for every A/B image” remains contradicted, unaccepted and not a new physical guarantee requirement. Requiring it later would need a separate decision/design; N tests do not resolve it.

M.5 reporting defaults CRC-A13 to diagnostics without supplied membership: here F-13 explicitly maps the **error reaction**, not reporter/manifest modification. Rejection and nominal-cycle domains remain separate.

## Original requirements still open before Gate 2

VERIFIED concerns the named subset, PARTIAL/OPEN the whole requirement; BLOCKED requires a missing prerequisite. Each row retains its original identifier.

| ID / source | Property and milestone | Existing evidence | Missing evidence / counterexample | Initial status | Next check / exact closure condition |
|---|---|---|---|---|---|
| FR-015 / requirements | Map/sessions/S/term/config snapshot, M13 | A–G/K codec/capture/restore/RPC/catch-up | Trigger→published source→installation in selected cycle | PARTIAL | Bind image/suffix to real acknowledgements; coherent state/sessions/hash after catch-up |
| AC-015 / acceptance-criteria | Same state/dedup via InstallSnapshot, M13 | E/F/G/K chunks/lost ACK/term/epoch | Named integrated acceptance; no WAL deletion to force lag | PARTIAL | Compare hash/sessions/indices and original CAS retries on controlled path |
| T-015 / testing-strategy | Far-behind follower, chunk retries and term change, M13 | E/F/K literal cases; G apply/epoch; L.3 threshold catch-up | Literal cases not artificially missing; cycle consolidation outstanding | PARTIAL / full OPEN | Map every pre-M13 subcase to named evidence, run pertinent regressions, declare operational scope |
| FR-016 / requirements | Old WAL deleted only after durable snapshot; bounded storage, M13 | D/G publication, H.1/K cleanup, L.3 trigger | Whole lifecycle/space and G eligibility after new compaction | PARTIAL | Prove order/suffix/caps; delete only genuinely eligible G, otherwise refuse; bounded-storage acceptance remains separate |
| AC-016 / acceptance-criteria + AC16-01/02/03 | Qualified final existence at required cuts, separate P2, M13 | B–K, M.2 witnesses, M.5 axes/domains | Bounded coverage; negative authoritative CRC/B retained | PARTIAL / full OPEN | Per-cut/model/image matrix, final witnesses and separate recovery/safety checks; no global cycle-only verdict |
| T-016 / testing-strategy | Every publication/cleanup cut; CURRENT/generation per case, M13 | B/G/H/K cuts, L.3 process exit, M.2/M.3/M.5 | Unexplored combinations, integrated cuts/cycle and A/B limits | PARTIAL / full OPEN | Specific evidence per cut; retain false P2; close only verified scope, not universal SystemCrashModel |
| NFR-006 / requirements | Logical/queue/disk caps; RAM/CPU, M13/M15 | M01–M12/A–K caps, L.3 reserves/quotas | Cycle space and cleanup admissibility to verify; general resources unmeasured | PARTIAL | M13 quotas/storage peak; M15 RAM/CPU report, no early benchmark |
| AC-026 / acceptance-criteria | Deterministic errors and resource/space profile, M13/M15 | Component reserves/caps, H/K/L.3 quotas | Before/during/after cycle and full report | PARTIAL | Record observable logical bytes/refusals; not SSD allocation or RSS/CPU |
| T-026 / testing-strategy | Dataset/queue/simulated disk; errors/RSS/CPU/max space | Component/K/L.3 quota suites | Cycle interactions and later measures | PARTIAL / full OPEN | Pertinent finite quota regressions; separate available/missing measurements |
| C-02/OQ-01 / architecture-review E | Lock/Sync/rename/local recovery, M13 | M03 primitives, A–K, M.2 models/reporting | Final lifecycle; no OS/power-loss hardware proof | PARTIAL / CONDITIONALLY READY | Named evidence within declared contract; neither impose excluded physical tests nor claim they passed |
| C-03 / architecture-review E | Handoff/backlog/sessions/epoch and later gates | M07/M10/M11, A–K/L.3, M.2–M.5 | Integrated M13 acceptance; M14 general checker | PARTIAL / CONDITIONALLY READY | Cycle without rewind/double apply; leave M14 obligations at own gate |
| storage-and-recovery, Compaction and space | Threshold/applied progress/single attempt/cooldown, M13 | ACCEPTED L.2/implemented verified L.3 | Combined-cycle interaction | Component VERIFIED / integrated PARTIAL | Existing reduced overrides, controlled clock, terminal and no improper second admission |
| implementation-roadmap M13/Gates | Complete bounded-storage version and supported lifecycle | Explicit C/F/G/L.3, test-only K | Operational acceptance/aggregate measures not inferred from test-only | PARTIAL | Accept supported scope with complete evidence; no invented CLI/concurrent GC requirement |

C-01/OQ-05: existing conformance VERIFIED/confirmed, no new-format requirement. FR-008/011/013/014 and T-008/011/013/014/018/023 remain verified dependencies in prior scopes, not reopened milestones; N checks their snapshot/recovery subsets. General NFR-001/002 and T-021/022/024/030/031 remain M14; T-025 comparative and complete RAM/CPU measures remain M15.

## Five cases and models: retained facts

| Case | Domain and assumptions | P1-material / P1-final / P2 | Safety / materializability | Diagnostic value and limit |
|---|---|---|---|---|
| CRC-A13 | F-13 rejection T-013/T-016; SystemCrashModel A/B, not nominal ProcessCrash | true / true / false | No confirmed violation; M.3 real copy rejected | Final exists, ordinary recovery blocked; no repair |
| CURRENT-B13 | B current.rename cuts, extra associations before root Sync | true / true / false | Real fail-closed on copied image; physical APFS possibility unproved | Neither demonstrated cluster loss nor startup success |
| ALIAS-CURRENT-B13 | Same B cuts; regular nlink2 | true / true / false | Abstract only; no materialized hard links | Correct rejection, retained authoritative-negative |
| ALIAS-DIR-B13 | B generation.rename; shared children | true / true / true | Abstract-positive, layout not materialized | Not every alias is negative; no APFS proof |
| STAGING-ONLY | Probe outside official trace, reachable crash not demonstrated | true / false / false | No newly returned wrong state; bounded evidence | Classifier check, not global AC-016 FAIL |

P2 ⇒ P1-final ⇒ P1-material; no converse implication. Fail-closed verification positively checks rejection, not recoverability. Kernel-alive process exit is not power loss; controlled shutdown is not even process kill. Evidence types remain separate.

## Gate 1 decision and authorized plan

**INTEGRATED ACCEPTANCE TESTING AUTHORIZED.** Verifiable M.5 baseline, no unrelated changes, subset properties/error reactions defined by contracts. Only new controlled-cycle tests on intact v2 roots, at most three K-harness-owned nodes, existing L.3 trigger/InstallSnapshot, failover and C/F shutdown/restart. Finite integration, no substitution for SystemCrashModel cuts or negatives.

Before any delete verify H.1/J/K: three stopped/joined nodes, no residual RPC/writer/reader, three existing LOCKs, valid A/B and covered G, revalidated dependencies/inventory. **No qualified G or B means no deletion**: GC subscenario OPEN/PARTIAL with documented refusal. Never construct generations/rewrite metadata to force eligibility. Existing K suite remains separate successful-cleanup/error/quarantine evidence.

Retain per-cut pre-M13 components/primitives: snapshot/WAL write-Sync-Close-validation, staging DirSync, generation.rename/rootSync, CURRENT.tmp/Syncs, current.rename/rootSync, handoff, six cleanup steps. N cycle report will distinguish new data from regressions and M.2's 1788 assignments. No unproved collective cutpoint PASS.

Additional budget **€0**, no cloud/benchmark/stress/OS crash; small data, controlled clock, deadlines, workload seed and observation trace. No codec/WAL/recovery/publisher/trigger/GC-policy/model/reporting change. M13 stays PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY, full T-015/T-016/T-026 OPEN/PARTIAL. Gate 2 result and final Git are recorded below and in the linked cycle report.

## Subsequent Gate 2 outcome — N evidence

[Cycle report](milestone-m13-integrated-cycle-verification.md). **M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED.** Two native repetitions, final verification and targeted race passed: trigger→publication→handoff→InstallSnapshot/catch-up→failover→shutdown/recovery→actually admissible K GC→restart. Full KV/sessions and original CAS results preserved, six GC operations checked with intact A/B; no promotion of negative counterexamples.

Rows above remain the **pre-Gate2** matrix: their named integrated subsets are now VERIFIED, whereas full FR-015/AC-015/T-015, FR-016/AC-016/T-016, NFR-006/AC-026/T-026 remain OPEN/PARTIAL for the report's stated obligations. C-01 confirmed; C-02/C-03 CONDITIONALLY READY; M13 PARTIALLY COMPLETED. Per-image/cut final-axis consolidation, remaining combinations and operational acceptance are still missing; exact global peak/full resource report unmeasured. No new correctness blocker in the subset.

Full regressions, existing fault/process-crash cases, M12/M.2 replay, M.5 reporting, targeted race, vet, darwin/arm64 build, gofmt and canonical fixtures passed. Final Git HEAD714ae73 unchanged, five new files (four IT/EN documents and one test), no prior file/dependency/fixture/ADR changed; no commit. Next priority: T-016 dossier per image/cut and final axis, with explicit operational scope. Additional budget €0, no residual process or M14.
