# M13 H.3 — Isolated garbage collection

[Index](README.md) · [Italiano](../it/milestone-m13-gc-isolated.md)

**29 November 2026 — ISOLATED GC PHASE COMPLETED. M13 PARTIALLY COMPLETED; runtime GC BLOCKED; M14 NOT STARTED.** Clean entry revision `39d04fb`. The project owner's H.3 assignment explicitly approves all eight H.1 decisions and separately authorizes the two implementation gates on synthetic data. No substantial divergence from the approved amendments was found. No Git commit.

## Approval record and authority

The [H.1 package](pre-m13-gc-policy-review.md) remains the historical proposal. Only the H.1 amendments of [ADR-005](adr/ADR-005-persistence-strategy.md) and [ADR-010](adr/ADR-010-session-profile.md) are now **ACCEPTED**, by explicit H.3 owner approval. Earlier ADR decisions/history, M11 semantics, all canonical encodings and v2 fixtures remain unchanged. Approval of design does not enable runtime GC or certify deletion safety outside the tested isolated scope.

| H.1 decision | Owner disposition in H.3 | Applied contract |
|---|---|---|
| Retention | APPROVE | Authoritative A, autonomous coherent prior B, all protected dependencies; no B means no cleanup, even temporary artifacts. |
| Recoverability/coverage | APPROVE | Full H.1 predicate: KV, sessions/results, boundaries, committed and speculative suffix, current term/vote. |
| Pins | APPROVE | Actual handles acquired before opening/use; release after actual work/checked close, not timeout. |
| WAL writer | APPROVE | Active/pending/uncertain writer blocks; verified Sync/Close before retirement. |
| Revalidation | APPROVE | Registered session capability, fresh identities/epochs, exclusive root lease, atomic retiring vs pin. |
| Partial cleanup | APPROVE | Stop/quarantine at first error; preserve residue; no journal, rollback or automatic resume. |
| Unknown files | APPROVE | Preserve and block, including CURRENT.tmp, extra metadata and incomplete publications. |
| Future runtime | APPROVE | Separate future design/activation; no service, CLI, bootstrap, HTTP or automatic trigger changes. |

Original [C-02/C-03](architecture-review.md), [platform contract](macos-storage-contract.md), [recovery contract](storage-and-recovery.md), [T-015/T-016/T-026](testing-strategy.md), [acceptance criteria](acceptance-criteria.md) and both roadmaps were reviewed without weakening them. No new official ADR/test/requirement identifiers.

## Architecture and exact authorization boundary

The historical InspectGC/RevalidateGC API remains read-only and always emits empty AuthorizedDeletes; its legacy blockers still describe its lack of execution authority. A separate **package-private** coordinator in internal/snapshot/gc_isolated.go creates a fresh private temporary sandbox itself, runs a trusted synchronous synthetic fixture builder, then owns stable LOCK and root descriptors. There is no exported constructor accepting an existing user/project directory and no ordinary node/service caller. Restart tests transfer only a sandbox minted by their parent to one owned child; parent storage access waits for child exit.

The coordinator inventories every root/generation child. The real generation schema is exactly snapshot + wal; no per-generation manifest is silently assumed absent or deleted. Additional manifest/metadata, CURRENT.tmp, unknown directories/files, incomplete/corrupt objects or unsafe identities block admission. At most three generations and one candidate are supported. APFS and same device are checked; file permissions, regular type, link count, device/inode, size, modification time and content fingerprint are validated. Identity/config v2 and authoritative CURRENT must match before eligibility.

A recovers its checkpoint, never speculation. B is the greatest numeric ordinal below A among already proved complete, closed, autonomous and coherently covered generations. It is an archive at its own checkpoint, **not a runtime fallback**. Invalid CURRENT fails closed; no selection of another generation, regression of acknowledged commit or local term/vote. The H.1 coverage predicate is implemented with exact suffix index/term/raw entry comparisons and real committed replay/capture at A's snapshot boundary; canonical full-image equality includes KV, logical bytes, client/sequence/digest/kind and original successful/failed CAS results. Missing overlap, newer/conflicting metadata or uncovered speculation preserves the generation.

The protected closure includes CURRENT/IDENTITY/LOCK, A/B and their full snapshot/WAL pair, hard state/checkpoint/speculation, all actual reader/recovery/transfer/writer/publication references and uncertain objects. A valid ticket identifies only G outside that closure. Retained A/B get real recovery handles for the entire execution. Registered pointer capability + private seal prevents edited/copy/foreign-session tickets; the seal is not the sole authorization. Live inventory, ownership and actual references are rechecked.

## Gate 1 — verified before any GC unlink

Gate 1 was run and passed **before the executor file existed or any GC deletion was invoked**. Fixture generation/publication and checked directory fsync were allowed; Gate 1 fixture teardown intentionally performed no unlink. It was rerun after safety refinements, still separately from Gate 2. Policy coverage and negative full-state/term/vote/speculation comparisons, exact inventory, missing B, unknown metadata/CURRENT.tmp, pin acquire/retiring schedules, pending writer Sync, uncertain Close, root lock contention, mutation epochs, root/generation replacement, hardlinks/symlinks/traversal and directory fsync capability passed.

Lock order: stable root LOCK → root admission/mutation lease → short registry mutex → generation/file handles. Pin acquisition inserts a real reference before opening; retiring and acquisition share the mutex. Target pins are refused throughout deletion. Readers of retained generations may continue; writers/publications anywhere cause refusal and cannot enter during mutation admission. Namespace mutations use root admission and invalidate epochs; shutdown cannot release LOCK beneath outstanding handles. No service/core/applier mutex is held over deletion I/O.

Handle lifetime is cooperative: the transfer driver retains its descriptor through lost response/retry and joins before Close. Cancellation alone does not release it. Writer reference survives pending Sync/Close; checked error quarantines and keeps protection. No live WAL writer integration or durable multiprocess leases is claimed. Ordinary runtime writer drain/switch behavior is preserved and covered by existing A–G regressions; an active owner prevents the isolated session from acquiring LOCK.

Confinement combines descriptor-relative literal-name operations, no-follow/private/link/identity checks, a coordinator-minted sandbox, root lease and a **cooperative namespace**. os.Root alone or a pathname prefix is insufficient. Tests reject changed root/generation identities and injected changes immediately before unlink; root mutation requests serialize behind admission. Hostile untracked same-UID actors or arbitrary mount injection remain unsupported, not magically fenced by stat. An unsupported/unknown participant or capability failure requires refusal, not a weaker fallback.

## Gate 2 — verified synthetic cleanup and terminal behavior

Only after Gate 1 passed, internal/snapshot/gc_execute_isolated.go introduced the private executor. It admits one registered plan, marks G retiring atomically, acquires A/B protections and holds root exclusion through completion or quarantine. Before every deletion it compares exact inventory/authority/identities against expected state; after its own checked removals only corresponding paths and directory size/mtime changes are allowed. Unknown metadata prevents directory removal.

Checked order: G/wal unlink → fsync G descriptor → revalidate → G/snapshot unlink → fsync G descriptor → revalidate exact empty directory and identity → remove G relative to bound root → fsync root. Relevant descriptors close with errors checked. CURRENT/IDENTITY/LOCK and A/B are never changed. The returned terminal result records actions, known removals, observed remaining inventory and uncertain effects; no physical SSD reclamation claim.

The first error/cancellation/uncertainty stops further deletes, quarantines G and poisons further admission. Unlink errors may have happened after a real effect: they are reported uncertain rather than blindly retried. A failed namespace barrier never rolls CURRENT back. A completed duplicate ticket in the same session returns its historical cached result without I/O; failure is not resumed. Closing/restarting invalidates all tickets. Partial/unknown residues block new planning; no startup cleanup or persistent journal was added. If an interruption left the entire original generation intact, a separately requested fresh proof can be valid; opening a session never continues old work automatically. This distinction corrected an overly strict initial test expectation.

## Executed H.1 matrix and recovery evidence

The exact synthetic history is gcHistory/gcCaptures: G=gen-1 base 0, B=gen-2 base 4, A=gen-3 base 10; C=10, N=11, hard state term 4/vote n2. Index 11 is speculative. Committed history includes successful CAS at 2 and failed CAS at 3 in distinct sessions (so both original results remain cached), read/noop, delete, later PUT, duplicate/stale retries. This records the exact fixture where H.1 left future bytes to the implementation; the approved predicate is unchanged. No fourth complete generation is created.

| H.1 case | Actual isolated evidence | Result |
|---|---|---|
| 1 current | Edited target A rejected; no inventory change | PASS |
| 2 valid prior | Only G removed; complete A/B preserved | PASS |
| 3 invalid/absent prior | Missing B WAL, one/two generations, temporaries and extra metadata refuse | PASS |
| 4 required WAL | G committed checkpoint beyond A refuses without mutation | PASS |
| 5 speculative WAL | Divergent uncommitted raw entry refuses; never applied to compare | PASS |
| 6 InstallSnapshot pin | Real source descriptor survives denied GC, lost response and finite worker retry/join | PASS |
| 7 pin vs retiring | Pin-first rejects GC; retiring-first rejects target pin; root mutation waits | PASS |
| 8 writer | Actual WAL descriptor, pending Sync, uncertain Close and lock contention refuse | PASS |
| 9 changed authority | Valid changed CURRENT plus mutation epoch invalidates old ticket | PASS |
| 10 interrupted cleanup | Stops before first unlink and after every unlink/Sync/rmdir stage | PASS |
| 11 unlink errors | EACCES/EIO/ENOENT before and after actual syscall effect; no blind continuation | PASS |
| 12 directory barrier errors | Each of two G barriers and final root barrier injected to fail | PASS |
| 13 invalid authority | Corrupt CURRENT/IDENTITY and changed source identities preserve evidence | PASS |
| 14 fresh recovery | A recovered twice, B verified separately with full rows/results and hard state/suffix | PASS |
| 15 retry/read | Fresh committed attempts return failed CAS index 3, successful CAS index 2, PUT index 6; new read at its own index 14 | PASS |
| 16 traversal | Edited absolute/relative targets rejected; separate external synthetic marker unchanged | PASS |
| 17 links/replacement | Symlink/hardlink/root/generation replacement refused; extra pre-unlink mutation tests pass | PASS |
| 18 unknown objects | Opaque files, extra generation metadata and CURRENT.tmp block cleanup | PASS |
| 19 repetition | Same-session success cached without I/O; fresh absence and failed tickets rejected | PASS |
| 20 process crash/restart | One joined child per cut, before unlink and between unlink/barriers/stages; fresh A recovery, separate B, no automatic cleanup | PASS |

Tests compare full logical rows and original result metadata against a direct full-prefix application oracle, not only matching KV. They separately check term/vote, snapshot base, C/N, original raw speculative suffix and repeated recovery. The unchanged ordinary authoritative reader also succeeds with a partially removed old G. The retry continuation is explicitly synthetic committed work after GC closes, not proof of a fresh quorum or live GC replication safety.

Quota variants for cases 3/10/12 account all old/current/control bytes, simulated staging/additional bytes and the unchanged control reserve. Exact boundary passes; one byte over refuses without removing protected data. Cases 10/12 separately verify residue preservation and subsequent refusal after partial cleanup. No SSD filling; no measured RSS/CPU/physical peak-space acceptance. Test contexts share a <=10 s deadline per case; at most one owned child at a time, <=8 s including join. No Raft server runs in a GC sandbox. Full pre-existing regressions use their own separate temporary runtime roots.

## Verification results and corrections

| Check actually run | Outcome |
|---|---|
| gofmt, followed by empty gofmt -l | PASS |
| go vet ./... | PASS |
| GOOS=darwin GOARCH=arm64 go build ./... | PASS |
| Gate 1: TestGCIsolatedGate1, separate command before Gate 2 | PASS, final 1.413 s |
| Gate 2: H1Matrix, QuotaVariants, MutationAtUnlinkAndCancellation | PASS, 5.433 s |
| go test ./... -count=1 -timeout=180s | PASS, M01–M12 and M13 A–G regressions, canonical fixtures included |
| go test -race ./internal/snapshot -run ^TestGCIsolated -count=1 -timeout=120s | PASS, 20.728 s, no race report |
| Bilingual Markdown/link/table/example check | PASS: 156 files, 77 pairs, 2,417 relative links, 164 tables, 47 technical examples; zero errors |
| git diff --check; fixture/dependency/roadmap/criteria diff | PASS; protected artifacts unchanged |

Actual environment: macOS 27.2.1 (26B131), Go 1.27.4 darwin/arm64; each sandbox validates APFS locally. Commands used GOCACHE=/tmp/quorumkv-go-cache to keep the build cache in the authorized temporary area. Gate 1/2 and race tests ran without network. Run logs are /tmp/quorumkv-h3-gate1-final.log, /tmp/quorumkv-h3-gate2-final.log, /tmp/quorumkv-h3-race-final.log and /tmp/quorumkv-h3-regressions-final.log; these are local session evidence, not committed fixture or permanent CI artifacts.


Initial full regressions could not bind loopback in the restricted execution environment; the identical requested suite was rerun with local-network permission and passed. No product fix was inferred from that environment error. Corrected test construction to use canonical CURRENT bytes, kept successful/failed CAS results in distinct sessions, distinguished intact pre-unlink interruption from persistent partial residue, and tightened shared per-case deadlines and actual A/B handle lifetime. Existing ordinary production behavior was not changed; the old planner comment now clarifies its historical non-authorizing boundary.

All new test roots are synthetic coordinator-created private temporary directories; Gate 1 and failure residues remain evidence, with no background process. No real user/project storage directory was opened for GC. No coverage percentage was measured. No stress, system crash, reboot, power-loss test, cloud, Docker/VM or paid service. Additional budget **€0** on the existing M5/32 GB Mac.

## Gates, limits and final state

| Gate/objective | H.3 evidence and residual requirement | Current state |
|---|---|---|
| C-01/OQ-05 | Existing canonical v2/QSN1/CURRENT fixtures pass, no encoding change | Existing conformance confirmed |
| C-02/OQ-01 | Isolated unlink/directory fsync/identity/partial-process-recovery evidence added; no OS/power-loss guarantee | Isolated subset VERIFIED; overall CONDITIONALLY READY |
| C-03 | Actual isolated references, retiring, owner lifetime, dedup/full-state recovery verified; live lifecycle integration still absent | Overall CONDITIONALLY READY |
| T-015/FR-015/AC-015 | Source pin/retry and isolated continuation added; full combined far-behind RPC/term-change behavior after actual runtime deletion still needs evidence | Full OPEN |
| T-016/FR-016/AC-016 | Isolated cleanup cutpoints/errors/process restarts now verified alongside earlier publication evidence; full runtime cleanup integration absent | Full OPEN |
| T-026/NFR-006/AC-026 | Small simulated quota/refusal/residue accounting added; runtime RSS/CPU/peak-space report remains due | Full OPEN |

**ISOLATED GC PHASE COMPLETED.** Both implementation gates passed. Phase H read-only planning plus H.3 isolated execution are verified within this boundary; runtime execution remains BLOCKED. M13 remains PARTIALLY COMPLETED; M14 NOT STARTED. Future runtime requires a new design/assignment for service ownership, transfer/reader/writer integration, mutation/epoch/fencing, quota/latency and combined original acceptance tests; no enabling flag or trigger is supplied here. No automatic cleanup, bootstrap/API change, persistent format change, v1 migration, real-data deletion or Git commit.
