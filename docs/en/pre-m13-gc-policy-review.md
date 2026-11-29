# M13 H.1 — Retention and safe deletion policy review

[Index](README.md) · [Italiano](../it/pre-m13-gc-policy-review.md)

**29 November 2026 — POLICY PROPOSAL READY FOR APPROVAL. All H.1 decisions below: PROPOSED / PENDING PROJECT-OWNER APPROVAL.** Phase H execution remains BLOCKED; M13 PARTIALLY COMPLETED; M14 NOT STARTED. Clean entry revision `11298e9`. No production change, executor, persistent-data mutation or Git commit.

**Historical H.1 proposal:** superseded for approval status by the explicit H.3 owner decision; only the H.1 ADR amendments are now ACCEPTED. [H.3 evidence](milestone-m13-gc-isolated.md) records isolated execution; runtime GC remains disabled. The pending table below records the original H.1 delivery, not current approval status.

## Existing authority and exact block

Reviewed both [roadmaps](implementation-roadmap.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), storage/APFS/CURRENT and canonical contracts, both [G reports](milestone-m13-live-switch.md), both [H reports](milestone-m13-gc-preliminary.md), the GC planner, G live switch, combined recovery, F/G transfer ownership and WAL writer lifecycle. M13 owns snapshots/compaction/install/cleanup within T-015/T-016/T-026; M14 retains the general independent checker. No roadmap scope or acceptance criterion changes.

H completed read-only InspectGC/RevalidateGC. It always emits an empty AuthorizedDeletes and the blockers retention_policy_not_defined and execution_ownership_and_pins_not_verified. Known/Epoch/Items are synthetic declarations, not actual pins, ownership, publication provenance or a durable deletion capability. G proved bounded non-destructive switching/replication with old files retained; neither G nor H proved deletion safety.

The approved contracts require eligibility/retention, actual ownership and partial-cleanup behavior before execution. The old publication→delete ordering is a necessary order, not a complete eligibility rule. This proposal supplies decisions for review; merely writing it does not approve them or remove H's blockers. Existing accepted ADR-010 session semantics and all historically adopted ADR-005 portions remain unchanged. Amendments are appended under the SAME ADR identifiers with explicit pending status; no new ADR or formal requirement/test IDs are allocated.

## Alternatives and proposed choice

| Alternative | Strength | Limitation | Recommendation |
|---|---|---|---|
| A — no automatic deletion; explicit authorization only | Matches today's behavior; simplest failure model, preserves evidence and transfers. | Retained/staging bytes can reach the 32 MiB cap; cannot promise sustainable storage. | Keep as the operational default until design approval AND implementation evidence. |
| B — retain a recent generation count | Deterministic ordering and easy reporting. | Two snapshots need not include usable WAL, correct checkpoint, complete sessions or live pins; count/age does not establish lineage or recoverability. | Reject as a sufficient deletion predicate; numbers only order already-proved candidates. |
| C — verified recoverability plus dependency closure | Explicit proofs for authoritative state, historical archive, writers and transfers. | More validation, potentially unreclaimable space and conservative refusals. | Proposed first isolated policy below: active complete generation plus one independently verified coherent prior generation, all other protected dependencies, and whole-generation deletion only. |

**PROPOSED minimum:** preserve authoritative active A and, when deletion is contemplated, at least one distinct prior verified generation B with its entire autonomous recovery closure. One is a minimum historical reserve, not a maximum retained count or a proof from keeping two files. Keep every additional reference/uncertainty-protected generation. No TTL, oldest-file sweep, size-pressure eviction or universal last-known-good fallback.

If no qualifying B exists—including a single-generation directory or a previous snapshot lacking its own WAL—**block all cleanup, including temporary/orphan artifacts**. Do not silently lower the minimum. A later separately approved policy could allow proved temporary-only cleanup; it is not this recommendation. Under quota pressure refuse/stop according to existing reserve rules; never delete A/B/pins to create space. Two maximal 8 MiB images plus two maximal 8 MiB WALs and controls may not fit 32 MiB: availability/rotation can therefore stop. This policy does not guarantee bounded long-run reclamation.

## Recovery chains and a concrete sufficient eligibility proof

A is selected only by valid CURRENT, exact v2 IDENTITY/config, canonical QSN1 hash/base and complete WAL. Validate current local term/vote, C,N, physical sequence, boundary term and every committed/speculative entry. Recover A into a fresh model through C only, with A=L=C; compare full KV, logical bytes, every session sequence/fingerprint/kind/original cached successful or failed CAS result. No acknowledged commit or new quorum is inferred from a GC comparison.

A historical B must independently recover its OWN checkpoint using its own complete snapshot/WAL and retained shared identity/profile dependencies. It may represent C_B<C_A and an older term/vote. That makes it an archive, **not authority to roll back CURRENT or serve acknowledged state**. Never borrow A's suffix/vote to call a broken B autonomous. A corrupt CURRENT still fails closed; selecting any non-current archive for runtime recovery would require a separate approved restoration protocol preserving current acknowledged commits and local term/vote. No such protocol is proposed here.

For the first isolated executor, use this deliberately sufficient, not necessary, predicate for a closed complete generation G to be covered by A:

```text
base_G <= S_A <= C_G <= C_A <= N_A
N_G <= N_A
term_G[S_A] = term_A[S_A]
all canonical entries G[S_A+1..N_G] equal A at those indices, speculative included
replay G's committed prefix through S_A -> complete canonical KV/session image = image_A
currentTerm_A >= currentTerm_G
if terms equal and vote_G is nonempty, vote_A = vote_G
```

Replay through S_A is allowed in this proof only because S_A<=C_G: no speculative G entry is promoted to committed for convenience. A may have additional later entries. No raw old vote/checkpoint is written back. Byte equality and full image/result comparison complement index/term checks; KV equality alone is insufficient. If G lacks the required overlap, contains a different/uncovered speculative suffix, has contradictory metadata or cannot prove coverage, preserve it. A bridge/lineage optimization would need new reviewed evidence, not a relaxed predicate.

Qualifying prior reserve candidates are complete closed canonical gen-N directories with allocation ordinal below A, independent recovery AND the above coherent-coverage proof. Choose B with the greatest numeric ordinal **among already-proved candidates**. This tie-break does not establish health, publication history or authority; a complete ready generation is not asserted to have formerly been CURRENT merely from its name. Non-current ordinals above A, staging, missing evidence and unsupported provenance remain protected. If none qualifies, block all cleanup. The same proof is required for every other generation considered for removal. Protected generations need not have the same set on every Raft node.

## Protected set and planner contract

Let closure(X) contain every file required by the dependency edges of X. The proposal defines:

```text
P = closure({CURRENT, IDENTITY, LOCK, A, B})
    union closure(all reader/transfer/writer/publication/recovery references)
    union all incomplete, unknown, contradictory or quarantined objects
Eligible(G) = canonical_complete_closed(G)
              and independent_recovery(G) and covered_by_A(G)
              and files(G) intersect P = empty
              and actual_coordinator_revalidation(G)
              and no unresolved inventory/authority/reference blocker
```

CURRENT remains the only manifest; a generation still contains only snapshot and wal, with no independently deletable WAL segments. Protect the entire pair and directory, hard state, commit checkpoint and speculative suffix whenever a generation is protected. CURRENT.tmp is unpublished intent and protects its target; publication-active staging and abandoned/uncertain artifacts stay in P. No metadata that classifies dependencies is removed before the files it protects.

Future planning must produce deterministic sorted dependencies, keep/deny reasons, validation evidence, exact root/file identities and content fingerprints, protected A/B descriptors, generation and reference epochs, an exact bounded target and immediate recheck conditions. H's existing observation checksum is neither authentication nor permission. Only a new explicitly approved isolated execution capability may consume validated evidence; changing AuthorizedDeletes in a Go value grants nothing. Unknowns block execution rather than being repaired or renamed away.

## Proposed pins, writer and lock order

First implementation scope after approval: **one process, one explicitly created private temporary root, no running Raft service, no active WAL mutation or publication**. A test-only coordinator owns existing stable LOCK and scoped root descriptors; it validates IDENTITY/CURRENT before any mutation. An active writer anywhere or an untracked/multiprocess consumer causes GC to return busy/refuse, not pause live commit. This is an offline isolated capability, not a runtime option or a new mutex added to ordinary commit.

Within that root, a generation registry records actual reference handles by kind and states live, retiring, retired or quarantined. Under the SAME registry mutex, acquire protection before choosing/opening/queuing use of the image. Retiring/quarantined rejects acquisition. Open/validation failures release only after all opened descriptors/resources are closed successfully. Reader completion means actual Close/worker completion, not caller cancellation.

InstallSnapshot keeps the original generation/image identity pinned from source acquisition through every pending/retry operation until final protocol completion and no worker/response handler can still use it. Lost ACK, timeout and abandoned caller wait do not release protection. Explicitly stop/join transport work and resolve ownership before release; obsolete/resume retains the reference until the required correlated continuation completes or all work is definitively abandoned. An old image pinned across a G switch remains protected. A deadline or expired timer alone is not a release certificate.

Writer pin starts before opening the file for mutation. Old-writer retirement requires drained accepted appends, all required flush/Sync results, selected new CURRENT, validated new writer/tokens and **checked old Close**. Store.TransitionSnapshot already poisons on callback/reopen/Close failure; no GC release may be inferred from its updated generation name alone. Failed/uncertain close keeps protection/quarantine. The active pair remains protected even if its writer is closed for the isolated session.

Lock/admission order: existing root LOCK ownership → root mutation/admission session → short registry mutex → generation/file handles. Never acquire service/core/applier locks from the registry; no reentrant calls into Store while it holds WAL.mu. Under the short registry mutex revalidate plan epochs/identities and zero target references, then atomically mark ONE G retiring. Release that mutex before filesystem I/O. The exclusive root mutation session prevents CURRENT/namespace/WAL changes, and retiring state prevents new target pins across the check→unlink gap. Recheck before EVERY unlink/rmdir; merely rereading a refcount then releasing all exclusion is forbidden.

Scenario plan→new pin→delete has two legal outcomes: pin wins and execution refuses/replans; or retiring wins and the pin acquisition refuses and must choose a still-live approved source. No intermediate unpinned open is legal. Switch/new term/commit/reference changes between observation and mutation admission invalidate the ticket; the first isolated executor never runs concurrently with those mutations.

Volatile handles are sufficient ONLY under this bounded single-process, cooperative session: process death ends all of its descriptors/work; restart acquires fresh LOCK/session identity, invalidates all old tickets and reconciles state before considering new work. Unknown surviving participants block GC. This is not a claim that in-memory counters suffice for future multiprocess/live RPC GC; durable leases or stronger restart fencing would require a separate runtime design and tests.

## Partial cleanup: conservative stop, no new persistent journal

Compare a resumable persistent GC-intent journal with a first executor that performs one closed-generation cleanup and preserves every interrupted residue. **Recommend the latter initially**: no new durable record, namespace or profile/version; no automatic crash resumption. This is a complete conservative error policy, with the trade-off that partial debris can block later GC and consume quota. Durable resumability would require its own approved canonical encoding, C-01 fixtures, authority and Sync/restart rules; it is not implicitly approved by the retention proposal.

Only after all preconditions/protected proofs and atomic retiring admission, proposed order is:

1. Revalidate bound root/target directory, CURRENT and A/B, exact snapshot/WAL file identity, content and zero target references. Hold read protections for A/B. No writer/publication is active.
2. Unlink only G/wal through the validated directory handle; check result and Sync G directory. Never unlink a segment of A/B or discard speculation independently.
3. Revalidate the session, protected sources and remaining expected file; unlink G/snapshot; Sync G directory.
4. Require the same G directory now empty with no unknown children, remove it relative to the bound root; Sync root. Only now report complete removal; account actual surviving files without claiming physical SSD blocks freed.

Every intermediate namespace retains complete A and B and all pinned sources. G is condemned, outside P, reader/writer-free and never a recovery target. Missing G/wal after step 2 is not repaired or accepted as a valid generation. CURRENT/IDENTITY/LOCK are never rewritten or removed by GC. No series of unlinks is treated as a transaction.

| Interruption | Proposed result and restart behavior |
|---|---|
| Before first unlink or admission refusal | No removed files; discard stale ticket, preserve everything and replan only from fresh evidence. |
| Any unlink error or after one successful removal | Stop immediately, preserve exact residue, quarantine G and block further GC. A/B remain the only tested recovery closures; do not infer missing data. |
| Unlink succeeds, directory Sync fails | Uncertain namespace durability, no complete-success/space claim; do not roll back or blindly repeat; preserve/check actual CURRENT and residue after restart. |
| Shutdown/cancellation during a syscall | Stop new admissions, join the actual operation and surface incomplete/uncertain outcome; do not release protection while I/O may still run. No further deletion stage. |
| Candidate file already missing at initial validation | Refuse as stale/invalid. Missing active/retained data is recovery failure, never GC success. |
| Repeated completed request in the same session | Return the cached terminal result with no new filesystem action. A partial/failed request is not automatically continued. |
| Process restart after partial cleanup | Fresh coordinator/ticket; known incomplete or unknown residue is preserved and blocks GC. Validate/recover CURRENT and retained B without fallback. No ordinary startup cleanup. |
| Switch or new pin requests during the admitted batch | Root mutation session refuses/defer mutation; registry refuses target pins. Release admission only after checked completion or quarantined termination. |

There is no data rollback: deleted unprotected G is not reconstructed, and CURRENT never moves back to B. Operational rollback means disable GC, retain remaining evidence and explicitly recover A. A future manually authorized residue-disposal procedure must supply new proof; it cannot relabel corruption as an old successful cleanup. Cleanup-partial tests must show the unchanged active reader/recovery remains correct even when H's conservative planner flags an incomplete old directory.

## Proposed path confinement and capability gate

Only the coordinator's freshly created synthetic private APFS temporary root is allowed. Bind root and generation directory descriptors and compare device/inode with the intended names, profile and exact approved plan; reject absolute/relative escape, `..`, noncanonical names, symlinks, hardlinks, unexpected children, special files, changed identities and filesystem/mount mismatches. Use descriptor-relative no-follow operations on literal snapshot/wal and the validated generation directory, not user-supplied paths or a textual prefix test. Go 1.27.4 os.Root offers scoped operations, but follows internal symlinks and does not itself forbid mounts; neither it nor ordinary unlink is an atomic “unlink this inode only” primitive.

The check→unlink identity guarantee therefore also requires exclusive **cooperative namespace mutation** for the entire admitted target, enforced by the session/registry and private test ownership. No unsupported adversarial same-UID/untracked filesystem mutator is admitted. If that exclusion, root location, target membership or platform capability cannot be established, refuse before mutation. Tests must force replacement around admission and demonstrate refusal/serialized blocking, not pretend a last-minute stat alone closes TOCTOU. An executor that cannot meet the confinement model remains blocked. No filesystem operation or capability test is executed in H.1.

## Decisions for explicit project-owner approval

All rows are **PENDING APPROVAL**, independently of this report's readiness.

| Decision | Options considered | Recommended proposal | Reason | Residual risk | Code consequence | Required evidence | Status |
|---|---|---|---|---|---|---|---|
| Retention | A retain all; B count; C proofs | C, active A + one qualifying autonomous prior B + full protected closure; no B blocks ALL cleanup | Health before count; deterministic after proofs | Space refusal/unprovable older histories | New policy predicate; H planner unchanged now | Matrix 1–5, 13–15 | PENDING APPROVAL |
| Recoverability/coverage | KV-only; exact full state/suffix; rollback to archive | Exact sufficient predicate; B at own C only, no automatic fallback | Preserve commits, vote and CAS/dedup | Some safe garbage retained | Read-only proof/evidence model, no quorum invention | Matrix 2–5, 13–15 | PENDING APPROVAL |
| Pins | Synthetic declarations; actual registry; persistent leases | Actual single-process handle registry, retiring gate; stronger runtime leases deferred | Atomic acquire vs deletion; bounded initial scope | Unknown/multiprocess actors unsupported | New isolated coordinator/ref handles, not Known=true trust | Matrix 6–7, 20 | PENDING APPROVAL |
| WAL writer | Unreferenced name; verified drain/Sync/Close | All mutation quiescent for isolated run; no old Close error ignored | No append into deleted generation | No live GC availability claim | Owner certificate and busy refusal | Matrix 4–5, 8–9 | PENDING APPROVAL |
| Revalidation | Hash reread only; epoch + exclusion | Fresh actual epochs/identities + root session + atomic retiring | No plan→pin→unlink window | Cooperative-namespace assumption | Executor accepts new capability, not edited GCPlan | Matrix 7–9, 16–18 | PENDING APPROVAL |
| Partial cleanup | Journal+automatic resume; stop/quarantine | One generation, checked per-step Sync, preserve residue; no automatic resume or new journal | Each intermediate protects A/B; no format expansion | Debris can stop future GC/quota progress | Terminal result/ticket state, explicit failure handling | Matrix 10–12, 19–20 | PENDING APPROVAL |
| Unknown files | Age/name-based removal; evidence retention | Preserve unknown/corrupt/incomplete objects; block cleanup | Cannot prove membership or abandonment | Administrative intervention | No generic RemoveAll or silent repair | Matrix 3, 13, 16–18 | PENDING APPROVAL |
| Future runtime | Enable on policy approval; separate phase | No activation; separate service/pin/recovery/latency gate after isolated evidence | Policy approval is not implementation acceptance | Runtime GC still absent | No CLI/bootstrap/HTTP/trigger change | Full C-02/C-03 and T-015/T-016/T-026 evidence | PENDING APPROVAL |

Approval must explicitly identify the ADR-005/ADR-010 **H.1 proposed amendments** and the chosen rows/conditions, by the responsible owner. A partial or ambiguous approval does not waive other rows. Approval would permit a separately assigned isolated implementation subject to capability/conformance tests; it would not change H to completed or enable runtime GC. No approval has been received in this phase.

## Test matrix executable only after approval

Common tiny fixture: A=gen-3 at S=4,C=6,N=7; B=gen-2 at base 2,C=6,N=7; candidate G=gen-1 at base 0,C=6,N=7. Shared v2 identity/config, valid matching boundaries, successful/failed CAS, read/noop and duplicate retry in the committed history; index 7 is a speculative PUT. The complete exact history/byte images will be recorded with the future test, not invented as already-run evidence. Cases vary this baseline. Unless specified, one process/private temporary copy, channels/barriers, explicit <=10 s case deadline, one candidate and at most three generations; no stress/SSD filling. One bounded owned child only for crash cases; no new cluster required for the first isolated matrix.

| Case / existing criterion | Initial variation | Invariant and expected result | Method after approval | Evidence status |
|---|---|---|---|---|
| 1 — current, T-016 | Plan mistakenly includes A or its control files | Reject entire target; CURRENT/IDENTITY/LOCK/A unchanged | Negative plan/capability and complete byte inventory | PLANNED / NOT RUN |
| 2 — valid prior, T-016 | Healthy B, all G coverage checks pass | Preserve complete B; remove only G under approved protocol; A and B independently recover | Closed-store full-state and file comparisons | PLANNED / NOT RUN |
| 3 — unusable prior, T-016 | B snapshot present but WAL missing/corrupt; also one-generation variant | Do not count B; block ALL cleanup including temps; no repair | Corrupt synthetic copies, inspect zero removals | PLANNED / NOT RUN |
| 4 — required WAL, T-016 | G contains committed entry/checkpoint not proved covered by A | Refuse coverage; retain G and metadata | Vary C/term/raw suffix, detailed replay oracle | PLANNED / NOT RUN |
| 5 — speculative WAL, T-016 | G index 7 absent/different in A | Retain G; never apply speculation to obtain matching KV | Compare raw entries and fresh committed-only machine | PLANNED / NOT RUN |
| 6 — pinned transfer, T-015 | Actual registry handle pins G through lost response/retry | G cannot retire; immutable source remains usable | Finite transfer driver + explicit worker/handle lifetime, no live GC | PLANNED / NOT RUN |
| 7 — new pin vs old plan, T-015/T-016 | Pause between plan and retiring admission | Pin wins→refuse GC; retiring wins→refuse pin; never unprotected open | Two channel-controlled schedules, actual coordinator not synthetic Known flag | PLANNED / NOT RUN |
| 8 — active writer, T-016 | Writer or pending Sync/Close on any root generation | Busy refusal; no commit path waits on GC; failed Close retains protection | Gated fake/real tiny writer with exact generation tokens | PLANNED / NOT RUN |
| 9 — switch after plan, T-016 | New CURRENT/WAL sequence/term/commit after observation | Old ticket invalid; new protected set required | G-style bounded switch before mutation admission | PLANNED / NOT RUN |
| 10 — partial cleanup, T-016 | Stop after each of WAL/snapshot/dir stages | A/B recover; exact residue retained/quarantined; no automatic continuation | Named cutpoints, namespace/byte log and detailed recovery | PLANNED / NOT RUN |
| 11 — unlink failure, T-016 | EACCES/EIO/ENOENT injected before/after possible syscall effect | No false complete success; stop at first uncertain effect, preserve rest | Finite filesystem seam, report actual/uncertain removed set | PLANNED / NOT RUN |
| 12 — directory Sync failure, T-016 | Unlink succeeds, next directory barrier fails | Uncertain durability, no rollback/space claim; A/B unchanged | Checked barrier injection and fresh CURRENT recovery | PLANNED / NOT RUN |
| 13 — invalid authority, T-016 | CURRENT checksum/hash/base or IDENTITY mismatch | No fallback/cleanup; preserve all evidence | Before/after exact inventories and unchanged readers | PLANNED / NOT RUN |
| 14 — after-GC recovery, T-016 | Successful eligible G removal | Full KV/logical bytes/sessions/sequence/digest/CAS results, C/A/L, term/vote/base/N and entire speculation preserved | Fresh A recovery twice and autonomous B verification | PLANNED / NOT RUN |
| 15 — retry after recovery, T-015 | Original successful and failed CAS retained; current KV later differs | Committed retry retains original result/index; read result belongs to its own slot | Fresh isolated committed retry/read entries after GC session closes; live quorum acceptance separate | PLANNED / NOT RUN |
| 16 — traversal, T-016 | Absolute/relative escape or edited plan path | Refuse before mutation; external synthetic marker byte-identical | Scoped descriptor capability negatives | PLANNED / NOT RUN |
| 17 — links/replacement, T-016 | Symlink/hardlink/root or generation replacement | Refuse or serialize before unlink; no unverified identity/mount crossing | Channels around admission/handles and checked platform primitives | PLANNED / NOT RUN |
| 18 — unknown child, T-016 | Unexpected file, extra gen child or incomplete publication | Preserve object and block batch; no recursive blind deletion | Opaque-name fixtures; inspect every intended/actual action | PLANNED / NOT RUN |
| 19 — repeated cleanup, T-016 | Duplicate success ticket; missing target on fresh ticket; partial failure | Cached success no new action; fresh absence or partial state refuses | Repeat in same session then fresh coordinator, compare action logs | PLANNED / NOT RUN |
| 20 — crash/restart, T-016 | Exit before unlink, between unlink/Sync or between stages | Recover CURRENT A, retain B and residue; new session rejects old tickets and performs no automatic cleanup | One owned child, <=8 s timeout, join, intact synthetic directories | PLANNED / NOT RUN |

All cases record initial plan/protected closure, epochs, actual operations, first injected error/divergent field, removed/retained/uncertain set and repeated recovery. Exhausted time/resource budget means inconclusive, not pass. A small separate quota variation of cases 3/10/12 under T-026 must simulate old+new+staging/control/protected-byte limits and show refusal without sacrificing A/B; full RSS/CPU/peak report stays at its roadmap gate. No new official T/AC identifiers or weakened pass conditions.

## Gates, existing evidence and acceptance before implementation

| Gate / official objective | Existing A–H evidence | H.1 decision/test connection and missing evidence | Status |
|---|---|---|---|
| C-01 / OQ-05 — canonical identity/format conformance | v2 profile, QSN1/payload v1, CURRENT and fixtures verified; H changes no encoding | Proposed no-journal first scope keeps bytes unchanged; any later durable-intent extension needs separate schema/version/fixture approval | Confirmed only for existing formats; no new acceptance |
| C-02 / OQ-01 — checked storage barriers/authority/failure behavior | Local primitives and A–G publication/recovery/switch plus H read observations | Cases 1–5, 8–14, 16–20 must prove deletion order, exact confinement, partial namespace and failed Sync/Close; policy approval alone is insufficient | CONDITIONALLY READY overall |
| C-03 — application/log/session/lifecycle safety | M02 drain, committed-only recovery, F/G epochs/waiters/pinned transfer; H declared references | Cases 4–9, 14–15, 19–20 need actual reference coordination, no stale tokens, full state/dedup/slot comparison | CONDITIONALLY READY |
| T-015 / FR-015 / AC-015 — install on far-behind follower with chunk retries and term change; image hash, sessions, final indexes | Isolated and controlled RPC catch-up/switch evidence A–G; H protects declared sources | Cases 6–7, 9, 15 plus later real-runtime integration must preserve usable transfer sources after actual removal; no deletion evidence yet | Full OPEN |
| T-016 / FR-016 / AC-016 — every publication/cleanup cutpoint leaves a recoverable generation | B–G publication/file/process checks; H no deletions | Cases 1–14, 16–20 add missing unlink/Sync/partial-cleanup/restart evidence without fallback; runtime acceptance remains separate | Full OPEN |
| T-026 / NFR-006 / AC-026 — dataset/queue/simulated-disk quotas; errors, RSS, CPU, peak space | A–G caps/reservations; H bounded read-only planner | Protected set may exceed available peak; simulated refusal and residual accounting required; sustained runtime/GC/RSS/CPU/peak evidence still absent | Full OPEN |

Before implementing deletion: explicit owner approval of the proposed ADR amendments/decision rows, a separate isolated implementation assignment, exact small-fixture/capability plan and review of unchanged CURRENT authority. First implement and pass policy/coordinator/descriptor conformance tests **without unlink**; only then introduce the isolated executor and run destructive-in-test-copy matrix under its authorized gate. Passing those tests would not automatically enable runtime GC or close M13. No claims of physical power-loss durability or general Raft proof follow.

## Checks and delivery in this phase

H.1 changes documentation only. Checked proposal/translation consistency, exact existing API/source behavior, dependency and lock-order reasoning, the 20-case matrix against existing T/AC objectives, relative links, tables, technical blocks and status labels. No Go build/test/benchmark, cluster, test subprocess, persistent-data setup, unlink, CURRENT rewrite or planner invocation was needed/run in H.1; H's recorded test results remain historical evidence. No new deletion-safety evidence or coverage percentage is claimed.

Static checks passed: 154 Markdown files, 76 language pairs, 2,381 relative links, 156 tables and 47 matching technical examples; no errors. `git diff --check` passed. The change set contains only these two new reports and ten existing documentation/index files. Production Go files (64), Go test files (86), dependencies, fixtures, roadmaps and acceptance criteria are unchanged.

## Final state and owner handoff

**POLICY PROPOSAL READY FOR APPROVAL.** ADR-005/ADR-010 H.1 amendments stay PROPOSED/PENDING APPROVAL; earlier accepted decisions unchanged. **Phase H remains BLOCKED at execution; M13 PARTIALLY COMPLETED.** C-01 existing conformance confirmed; C-02/C-03 CONDITIONALLY READY; full T-015/T-016/T-026 open. Explicit approval is required for retention/coverage, actual pins, writer retirement, atomic revalidation, partial cleanup/no-journal choice, unknown-file protection and separate runtime gating.

No executor, file deletion, bootstrap/API/fixture/production change, automatic trigger, runtime activation or M14. Operational behavior still retains every generation. Additional budget €0; existing offline standard-library project and M5/32 GB Mac, static checks only, no cloud/paid API/new software/hardware/GPU/VM/Docker, stress or intensive writes; no process left active. A new assignment after approval may start isolated conformance/coordination work; it may not treat this proposal as already accepted or authorize data deletion by implication. No Git commit.
