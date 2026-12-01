# M13 Phase M — Abstract snapshot/namespace model review

[Index](README.md) · [Italiano](../it/milestone-m13-snapshot-namespace-crash-model.md) · [L.3 evidence](milestone-m13-compaction-trigger-implementation.md)

1 December 2026. **MODEL SPECIFICATION APPROVAL REQUIRED.** Gate 1 has not passed; **Gate 2 NOT STARTED**. No model implemented or new crash test executed. M13 remains **PARTIALLY COMPLETED**. Candidate rules below are **PROPOSED**, do not amend ACCEPTED decisions and do not describe demonstrated APFS behavior.

## Baseline, assignment and original requirements

Initial `git status --short` empty. Last five commits: `cea50ad`, `f6e2b05`, `abd3dcf`, `7f1a1d6`, `4dd9d9b`. The owner recorded L.3 in `cea50ad` (`feat(snapshot): implement controlled threshold compaction trigger`): the assignment's f6e2b05/local-changes statement is historical, not a missing baseline. No pre-existing changes to attribute or overwrite. No reset, clean or commit performed.

The IT/EN roadmap assigns M13 generations, snapshots/installation, compaction, quotas and storage peak; M14 retains the checker and general property verification. M01–M12 and A–K/L.3 retain their bounded evidence. H.1/J/L.2 ACCEPTED, I PROPOSED, controlled-only trigger, runtime GC disabled and offline GC confined to the harness; ordinary startup and v2 unchanged.

Official [T-016](testing-strategy.md): “Stop at every generation publication/cleanup cutpoint.” Required evidence: “CURRENT and recovered generation for each case.” [AC-016](acceptance-criteria.md): “A crash at every phase leaves at least one recoverable generation.” The [L matrix](milestone-m13-completion-gap-matrix.md) separately identifies the remaining abstract SystemCrashModel snapshot/namespace work; L.3 confirms its ProcessCrash tests do not satisfy it. These definitions and criteria are unchanged.

Read in full: IT/EN roadmap, IT/EN testing strategies, IT/EN fault documents, ADR-005/ADR-010 with amendments, B/C/D/G/H.1/K/L.3 reports and IT/EN gap matrices. Examined original C-01/C-02/C-03 contracts, codecs and recovery, internal/faultsim code/tests, B/G publisher, installation and H.1 cleanup. Decisive references:

| Examined source | Established rule | What it does not establish |
|---|---|---|
| [Fault injection, separate models](fault-injection.md#separate-crash-models-and-io-survival) | ProcessCrash retains completed writes/renames; SystemCrashModel varies unsynchronized effects while respecting dependencies | Complete relation between allowed images of different inodes, dentries and unsynchronized renames |
| [macOS C-02 contract](macos-storage-contract.md#ordering-errors-and-publication) | File.Sync, separate directory fsync, publication order, uncertainty and no rollback | Rename atomicity in a post-SystemCrash image and granularity of partial survival |
| [ADR-005](adr/ADR-005-persistence-strategy.md), adopted portions and ACCEPTED H.1/J | CURRENT sole authority; barriers; single-G deletion and quarantine | Approved data/namespace persistence algebra for enumerating all abstract images |
| [ADR-010](adr/ADR-010-session-profile.md) | V2 identity/configuration; original sessions/results, no B fallback | No extra filesystem property closing the gap |
| [Audit, section E](architecture-review.md#e-remaining-open-questions) | C-01 bytes/fixtures; C-02 lock/Sync/rename; C-03 backlog/handoff/dedup/checker at their gates | No implicit acceptance of physical durability or namespace crash atomicity |
| [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [G](milestone-m13-live-switch.md), [H.1](pre-m13-gc-policy-review.md), [K](milestone-m13-offline-gc-integration.md), [L.3](milestone-m13-compaction-trigger-implementation.md) | Actual order and file/process evidence; explicit OS/power-loss limits | Tests with a live kernel do not choose the missing SystemCrashModel semantics |

## Gate 1 outcome and substantive ambiguities

**MODEL SPECIFICATION APPROVAL REQUIRED**, under assignment section 10: propose an amendment and stop before implementation when a fundamental property is missing. No definite conflict between ACCEPTED decisions was found; the abstract-image specification is insufficient. Existing primitives and PASS results are not revoked.

Three **DECISION GAP** items, strictly about the model:

1. Which unsynchronized portions of content/length can persist independently, and what exact relation do File.Sync and directory Sync impose between content, inode and reachability? M12's all/synced cases do not define this multifile relation.
2. Is a completed rename not yet synchronized in its parent crash-atomic, permitting only before/after images, or can it leave an intermediate namespace? Runtime “atomic replacement” and durable publication after fsync do not explicitly answer this for SystemCrashModel.
3. How do optional create/unlink/rmdir persistence and uncertain outcomes combine while retaining already-synchronized absences and directory dependencies? Cleanup order is fixed; its survival relation is not.

Diagnostic example **not executed**, not a claim about the actual filesystem: old CURRENT and new G are durable; CURRENT.tmp is written and synchronized; rename onto CURRENT completed; root fsync has not completed. A crash-atomic model can admit old/new CURRENT. A model without crash atomicity must specify whether old-name removal and new-name installation can persist separately, also allowing missing CURRENT. In that case a valid generation can remain while authoritative startup fails. Neither silently choosing the first model to obtain PASS nor attributing the second to APFS without a contract is legitimate.

F_FULLFSYNC does not close this gap: the local contract describes File.Sync on regular files in the inspected toolchain and separate directory fsync; it supplies neither a multifile transaction nor physical proof. No new platform claims or reinterpretations of external sources were introduced.

## Candidate ADR-005 amendment — PROPOSED

This is a separate proposal embedded in the report: **ADR-005 and ADR-010 are unchanged**, including H.1/J. M-NS-01–03 are local register labels, not new ADRs, requirements or official tests. The owner can choose APPROVE, REVISE or REJECT for each row; no decision is presumed approved.

| Local decision | Options and PROPOSED recommendation | Precise candidate rule and dependencies | Risk / evidence required after approval |
|---|---|---|---|
| M-NS-01 — data and barriers | Only all/synced; prefixes only; independent survival including partials. Recommend the third, with explicit granularity and no byte-by-byte coverage claim | Separate visible bytes, visible length and synchronized version per inode. Successful File.Sync fixes bytes/length written before return; it does not make the name durable. Successful DirSync fixes that directory's namespace without implicitly synchronizing child files. Unguaranteed writes include loss, complete survival, partial prefixes and representative noncontiguous fragments; never lose guaranteed bytes. The complete relation allows per-object variation, not one global choice. M-NS-02/03 use these dependencies | A finite fragment suite is not every possible hardware write. Record fragment boundaries and omitted classes; every reduction needs justified equivalence relative to the oracles, otherwise coverage is incomplete/inconclusive |
| M-NS-02 — rename and authority | Visible atomicity only; conditional crash atomicity; hardware claim. Recommend crash atomicity **as an explicit abstract assumption**, plus separate sensitivity analysis | In the conditional profile each same-parent rename is one indivisible name transformation: before the barrier either before or after can survive; after successful DirSync only after. Rename does not rewrite inode bytes. Choosing after requires inode existence and already-synchronized content dependencies; choosing before cannot undo an earlier namespace barrier. Root DirSync after generation rename precedes possible new CURRENT selection. Depends on M-NS-01. A sensitivity profile without that assumption explicitly retains intermediates, including absent CURRENT, and reports them separately | Assumption not demonstrated on actual APFS. If not approved, no implicit binary old/new model. Authoritative failures in the weaker profile do not become PASS or “impossible images” without a reasoned decision |
| M-NS-03 — unlink, directories and errors | Immediately durable deletion; undo every non-Sync effect; causal loss/survival. Recommend the third | Successful unlink/rmdir changes visible namespace; before parent Sync admit prior presence or absence, after successful Sync absence is mandatory and later unguaranteed operations cannot undo it. Removing G from root does not resurrect already-deleted synchronized children. Choices form coherent directory/inode identity states without impossible paths. Proven pre-syscall failure: no effect from that syscall; uncertain outcome: no new guarantee and all alternatives compatible with earlier barriers. Depends on M-NS-01/02 | The unlink series is not a transaction. Test residue at each step, retained A/B, no automatic resume and no durable absence reappearing. Failed Sync can leave surviving effects: do not force rollback |

Candidate M-NS-01 detail for the actual new files and append-only WALs: let `n` be the length of the last synchronized version, `m` the actually written length and `w` the visible bytes. The proposed abstract universe allows `n<=length<=m`, preserves exactly `w[0:n]` and, for each unguaranteed byte before length, allows the written byte or zero. This includes complete tail loss, full survival, prefixes and noncontiguous holes, without claiming these are the device's physical units. A new unsynchronized file has `n=0`; after successful File.Sync `n=m`. These choices are separate from survival of the reachable name/inode. In-place overwrites are outside the current publication sequence; extending it would require an explicit rule.

This universe is a conservative proposal, not an already-approved enumeration algorithm. Enumerating every combination can be too expensive: future implementation must declare partitions/equivalences and residual coverage without excluding unfavorable holes. A full-length frame with invalid CRC produced by these choices remains a crash image to check; it cannot be reclassified as external corruption to hide rejection. Current recovery rejects it; any B=false must be recorded/reviewed, without new repair or synthetic PASS.

Common proposed conditions: uninvoked operations do not appear; guaranteed dependencies are not lost; data survival does not confer commit; choices for one object do not force global all-or-nothing on others; identities, types and parents form a coherent tree. Arbitrary bit flips outside the proposed relation are not added: external alterations remain separate negative testing. An admitted unfavorable image cannot be excluded because the oracle rejects it.

Approval should identify both the conditional profile and sensitivity for M-NS-02, not just the word “atomicity.” If an approved profile admits absent/incoherent CURRENT while requiring authoritative availability at every cut, protocol review would be necessary: the simulator would introduce neither fallback nor weakened AC-016. ADR-010 only requires preservation of existing rules; no application amendment to it is proposed.

## Candidate abstract state and separate models — NOT IMPLEMENTED

**Already-defined ProcessCrash:** live kernel/cache; completed writes/renames remain visible even without Sync; an in-progress write may leave no bytes, a prefix or everything. Guaranteed synchronized bytes cannot disappear. Completed unlink/rmdir remain reflected in visible namespace with a live OS; process RAM and handles cease. It is not SystemCrashModel.

**Candidate SystemCrashModel:** a new image set derived from the PROPOSED decisions above, retaining every guaranteed effect and varying uncertain ones. Files and namespace do not collapse into one boolean. No system image has been generated in this phase.

| Candidate abstract component | Separate information |
|---|---|
| File by stable identity | Written/synchronized bytes and length; uncertain fragments; create/close/errors; no success inferred from checksum alone |
| Directory by stable identity | Visible name→inode map, durable namespace constraints, parent and pending operations; root distinct from staging/G |
| Generations | Staging, renamed, complete/validated; snapshot+WAL pair and dependencies; validation is not Sync |
| Control files | Old CURRENT, CURRENT.tmp inode, visible replacement, durable selection; initially durable IDENTITY/LOCK |
| Runtime | Old writer, opened new writer, Store adoption, checked old Close, core handoff and terminal; token/incarnation/epoch separate from namespace |
| Cleanup | A/B/protected set, verified candidate G, plan/revalidation/retiring, visible/durable removals, volatile ticket/quarantine |
| External oracle | Committed history and acknowledged successes; expected KV/sessions, hard state and separate suffix; not generated from the crash image |

Quarantine is not a new persistent marker: H.1/J preserve residues and require review; after crash old tickets/incarnations are invalid. No automatic cleanup replay. The model introduces no alternative writer or session store.

## Transitions and cutpoints derived from code — no new execution

Order checked in the [sole publisher](../../internal/snapshot/persistence.go), [G switch](../../internal/raft/live_switch.go), [WAL handoff](../../internal/wal/snapshot_transition.go), [installation](../../internal/snapshot/install.go) and [H.1 executor](../../internal/snapshot/gc_execute_isolated.go). Each row would require immediate before/after cuts; multiple events in a row remain distinct in the future trace.

| Actual event / order | Visible after completion | Existing protocol guarantee/dependency; candidate uncertainty handling |
|---|---|---|
| Create gen-N.tmp and snapshot file | New directory/file | Name not declared durable before its relevant barrier; M-NS-01/02 |
| Write/WriteAll snapshot, including short/partial write | Actually written bytes | No ack on failed prefix; M-NS-01 variations |
| Snapshot File.Sync, Close and reread/validation | Readable validated image | Separate file barrier; Close/validation are not new namespace barriers |
| Prepare and create/write associated WAL | WAL from final view: hard state, base S, all S+1..N, checkpoint C | Includes post-capture append/commit/term/vote, not merely old C |
| WAL File.Sync, Close and validating Replay | Complete validated WAL | Same data/name separation; no C+1..N application |
| Staging directory Sync | Pair present in staging | Pair-name dependencies fixed under M-NS-01, without implicit content flush |
| Rename gen-N.tmp→gen-N | New final name | M-NS-02 decides images before root Sync |
| Root Sync after generation rename | Generation ready in parent | Must precede writing/publishing new selection |
| Create/write CURRENT.tmp | Canonical temporary manifest | No authority, including partial writes |
| CURRENT.tmp File.Sync, Close and reread/validation | Complete synchronized manifest | Guaranteed content, separate name durability |
| Rename CURRENT.tmp→CURRENT | Visible new selection | M-NS-02, without inferring durable publication from visibility alone |
| Root Sync after CURRENT | New selection durably published in approved model | Both files and gen-N were already synchronized; no rollback |
| Open new writer and Store adoption | New handle/token | No new publication; check reopen failure |
| Checked old-writer Close | Old handle finished | Failure leaves owner unusable; does not authorize GC |
| Core verification/adoption, publish result, join/terminal | New base/tokens; G maps/cursors not rewound | Success only at actual completion; F instead replaces the machine after drain with a new epoch |
| GC plan, revalidation, retirement | Only volatile authority over one unprotected G | No durable effect; pin/acquisition excluded under H.1/J |
| Unlink G/wal → Sync G | Visible absent WAL, then synchronized absence | M-NS-03, A/B/control files unchanged |
| Unlink G/snapshot → Sync G | Visible absent snapshot, then synchronized absence | WAL unlink already followed by successful Sync; not a double-unlink transaction |
| Rmdir G → root Sync | Visible absent empty directory, then synchronized absence | M-NS-03; parent and identity distinct from contents |
| Error/uncertain result, stop and crash | No false success; residual state | For accepted syscalls do not assume no effects; no rollback or automatic retry |
| Recovery | Fresh machine from valid selection and committed suffix only | Dead handles/runtime not reused; separate A/B oracles below |

**Flush:** the current writer uses WriteAll directly on files, without a separate userspace buffer/Flush. No invented Flush event. Modeling a future buffer would require explicit review rather than changing current order. File.Sync encapsulates the documented Go file path, not a fictitious second F_FULLFSYNC barrier.

The assignment's mandatory publication inventory is fully mapped: start staging; snapshot write/Sync; WAL write/Sync; close/validation; generation rename; parent Sync; CURRENT.tmp write/Sync; CURRENT rename; parent Sync; publication; writer open; core handoff; completion. Cleanup: verified candidate, plan, revalidation, retirement, both unlinks and their respective G Syncs, rmdir, root Sync, intervening error/crash. **Planned coverage only; zero new cutpoints executed.**

## Candidate oracle: existence, authority and preservation

Two independent outcomes per image rather than one success boolean:

- **A — existence:** at least one generation/identity/profile chain decodable and recoverable at its own checkpoint. Valid archive B at C_B may satisfy the literal property without representing the latest successes. Validity does not imply acknowledged-commit coverage.
- **B — authoritative recovery:** present/valid CURRENT selects the exact valid snapshot/WAL pair; authorized recovery reconstructs state/metadata while preserving every guaranteed success and dependency of the history. CURRENT.tmp, a higher generation ordinal and archive B are not automatic alternatives.

AC-016 expresses existence; T-016 evidence and the CURRENT contract also require checking selection. **A=true/B=false is not authoritative-recovery PASS.** Missing/incoherent CURRENT must be rejected by the reader: rejection correctly fails closed but does not demonstrate operational recoverability. Report this distinction without rewriting the criterion or adding fallback. No executed counterexample was observed in M; the preceding example shows why choosing the contract matters.

Planned reuse: [DecodeSnapshot](../../internal/storageformat/snapshot.go), [ValidateManifest](../../internal/storageformat/manifest.go), [wal.Replay](../../internal/wal/reader.go), [OpenSnapshotSessions](../../internal/wal/open.go) and [RecoverCommitted](../../internal/snapshot/recovery.go). A uses an explicitly non-authoritative diagnostic adapter; never rewrite source-root CURRENT to make it pass. B uses actual CURRENT bytes. For representable images compare with actual recovery on private temporary copies: permitted tail repair operates on the copy and is recorded, without changing the original image. No production recovery change proposed.

Future small synthetic history independent of the generator: acknowledged PUT/DELETE, successful/failed CAS, original-result retry, read/noop, capture at actual applied S, later append/commit, newer final term/vote, speculative C+1..N suffix. Compare KV/presence/logical bytes, every client_id/sequence/fingerprint/kind/result/original index, node identity/config v2, base/termS, checkpoint C, A=L=C after recovery, all committed entries and raw speculation, nonregressing term/vote. No speculative application, duplicate application/session effect or quorum inferred from one node's files. Applied cursors do not become new persistent files.

## Future M12 extension, replay and bounds — NOT IMPLEMENTED

The [existing framework](../../internal/faultsim/types.go) validates only wal.header/wal.payload/wal.sync/commit.sync. [runner.go](../../internal/faultsim/runner.go) retains disk/synced and uses all/synced for SystemCrashModel; Replay compares events/digests, draw tape, history and final outcome. It has no abstract filesystem or snapshot/cleanup cutpoints. Original tests check replay, resealed counterexamples and inconclusive outcomes; they do not replace the missing model.

After approval: extend the same framework with an explicit versioned profile/schema, preserving validation/meaning of M12 v1 manifests, seed/PRNG, event order and saved fixture. No second independent simulator, snapshot action silently inserted into the v1 parser or retrospective change to all/synced. New schema details are subsequent implementation work, not a new node persistence format.

Candidate enumeration uses deterministic order and per-effect choices with dependency closure; it explores at least loss/survival of pending effects, multifile combinations and partial content. It does not always select “last Sync.” One root, at most three generations, one publication and one GC candidate per scenario, few records/commits/sessions. Byte partitions/reductions must state the represented images and why oracles are equivalent; unexplored images remain missing rather than excluded as impossible. Existing M12 time/event/evidence limits retained; exhausted budgets → inconclusive. No enumeration started and no coverage bound achieved.

Candidate manifest: model/assumption version, deterministic ID/seed, revision, ProcessCrash/SystemCrashModel, ordered events, before/after cut, guaranteed bytes/namespace, survival choices, dependencies, resulting image, actual CURRENT, selected generation/error, recovered/expected state, first error/divergence. Replay consumes saved choices without new randomness; brief PASS diagnostics, detail only for the first failure within quota.

Negative controls **PLANNED / NOT RUN**: CURRENT→absent/incomplete generation; protected WAL removed; rename wrongly promoted to durable without a barrier; speculative application; lost/rewritten CAS session/result; regressed term/vote; automatic B fallback. Rename control must also check alternatives are present in the generator rather than only testing a permissive decoder. No intentional runtime mutation.

## Actual checks, findings and final gates

M performed only source/contract audit, IT/EN semantic comparison, local link/table/identifier/fence checks, `git diff --check` and scope/HEAD verification. No Go test, gofmt, vet, build, race detector, model, fault injection, child process, cluster or cleanup executed in M: Gate 2 was not authorized by the Gate 1 result. A–L.3 PASS references are historical and identified in their reports, not new runs or SystemCrashModel evidence. No new coverage percentage.

Finding: incomplete survival-relation specification, not a reproduced runtime bug. Correction: this explicit separate proposal and missing-evidence traceability. No correction to code, formats, thresholds or ACCEPTED ADRs; L.3 preserved in full.

| Status | Phase M outcome |
|---|---|
| Gate 1 | MODEL SPECIFICATION APPROVAL REQUIRED: M-NS-01/02/03 all PROPOSED |
| Gate 2 | NOT STARTED; no implementation/enumeration/new test |
| Phase M | MODEL SPECIFICATION APPROVAL REQUIRED |
| Overall M13 | PARTIALLY COMPLETED |
| C-01/OQ-05 | Existing conformity confirmed; no new format/fixture |
| C-02/OQ-01 | Overall CONDITIONALLY READY; new model specification needs approval, previous primitive evidence retained |
| C-03 | CONDITIONALLY READY; handoff/dedup/commit invariants await the future model; M14 checker separate |
| T-015 | Full OPEN/PARTIAL, previous subsets verified; no satisfied test artificially reopened |
| T-016 and its abstract remainder | OPEN/PARTIAL; a proposal does not complete the abstract remainder |
| T-026 | Full OPEN/PARTIAL; cycle quotas/peak and resource report still due, M15 RAM/CPU work not brought forward |

Properties verified now: documentary correspondence and examined code order; no newly demonstrated crash property. Only proposed properties: multifile/namespace survival, enumeration, extended oracle/replay. Not demonstrated: full Raft correctness, every interleaving, macOS-reboot durability, APFS hardware behavior, power or SSD loss. Even the future model would establish properties only under approved assumptions.

Before Gate 2: explicit selection on all three rows, recorded model scope/assumptions and review of any admitted authoritative failures; partial approval does not pass the entire gate. Then implementation with negative/replay tests, actual-recovery agreement and the assignment's regression/race checks; only afterward reassess T-016. M13-cycle measurements and operational lifecycle acceptance also remain. No runtime GC or CLI added as an artificial requirement.

Phase changes: only the two new IT/EN reports with an embedded candidate amendment; ADRs, M01–L.3 code/tests, fixtures, dependencies, roadmap, criteria and startup remain byte-identical to baseline. Final Git HEAD `cea50ad`, working tree containing the two new documents, no commit. Additional budget **€0**; offline static work on the already-owned Mac, no paid API/cloud/download, Docker/VM/GPU, written dataset, SSD stress or leftover process. **Stopped at Gate 1 as required; M14 not started.**
