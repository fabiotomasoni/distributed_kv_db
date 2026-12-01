# M13 Phase M — Abstract snapshot/namespace model review

[Index](README.md) · [Italiano](../it/milestone-m13-snapshot-namespace-crash-model.md) · [L.3 evidence](milestone-m13-compaction-trigger-implementation.md)

**M.2 ratification — 1 December 2026: ACCEPTED.** The owner individually approves M-NS-01, M-NS-02, M-NS-03 and MNS-COMMON-v1/MNS-A-v1/MNS-B-v1 exactly within the verified M.1a revision. Subsequent PROPOSED/PENDING APPROVAL wording is historical. Code Gate 1: **MODEL CONTRACT VERIFIED**; byte/namespace relations, compound primitives, dependencies and oracle are implementable as a versioned internal/faultsim extension without new node formats. Gate 2 authorized only in the test simulator. Design approval is separate from implementation outcomes; no hardware guarantee or change to H.1/J/L.3/ACCEPTED ADRs. [M.2 report and verification limits](milestone-m13-snapshot-namespace-model-implementation.md).

**M.1a update — 1 December 2026: MODEL PROPOSAL READY FOR HUMAN APPROVAL.** All three decisions remain **PROPOSED / PENDING APPROVAL**. The M.1a revision below closes the M-NS-02/M-NS-03 and oracle proposal gaps; it supersedes their earlier incomplete descriptions without changing ACCEPTED ADRs or M-NS-01. Phase M Gate 1 remains **MODEL SPECIFICATION APPROVAL REQUIRED** pending human approval; Gate 2 **NOT STARTED**. The following M report is historical.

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

## M.1a revision — Complete specification for approval, 1 December 2026

### Authority, baseline and revision boundaries

Verified clean baseline `0e77abe`, preceded by `cea50ad`, `f6e2b05`, `abd3dcf`, `7f1a1d6`. M.1 is the conversational register: technical APPROVE for 01 and REVISE for 02/03, not owner approval. Reexamined the full IT/EN M, fault, testing and roadmap texts, ADR-005/010 with amendments, C-02/C-03, T-016/AC-016, actual adapter and publication/CURRENT/recovery/GC H.1/J/K/M12 paths. Initial-section references remain applicable; no ACCEPTED contract is changed.

This appendix is the **PROPOSED revision** of M-NS-02 and M-NS-03 and oracle composition, not ratification. M-NS-01, including `n<=length<=m`, `w[0:n]`, written-byte/zero alternatives and new-file/append-only limits, remains byte-identical in the original text above. Only identity/reachability and the fact that successful barriers survive failed Close/validation are clarified here. No in-place overwrite, new primitive or physical guarantee.

Local proposal versions: **MNS-COMMON-v1**, **MNS-A-v1** (conditional crash atomicity), **MNS-B-v1** (sensitivity). These are not versions of existing node formats or M12 manifests. After approval, the M12 extension must record them explicitly without changing v1 events.

### Common state and image construction — MNS-COMMON-v1

Each scenario has a finite domain: one already-initialized private v2 root; at most three generation identities, including the constructed one; one publication and one GC candidate in serial phases; literal control/candidate names; few records and finite bytes. Primitives may fail or be interrupted. Capture may be followed by actual append/commit/term/vote updates before the final fence; no writer or publisher runs concurrently with authorized cleanup. Objects/operations outside the trace are not invented.

For each inode `i`: immutable type, declared private attributes, visible bytes/length, M-NS-01 synchronized prefix; for each directory `d`: visible name-to-inode-or-`-` map `V_d`, latest guaranteed namespace checkpoint `D_d`, ordered list of subsequent changes. File.Sync updates only guaranteed inode content; DirSync updates only the relevant directory's name checkpoint. Validation/Close/adoption are not implicit synchronization. Every actual preflight/recovery File.Sync must be recorded even when its caller is described as a reader: primitives cannot be inferred from function names.

The pool contains only initial inodes or ones allocated by actually-entered create/mkdir. A post-crash reference requires survival of its inode allocation and matching type. This dependency does **not** force survival of the old source name. A synchronized inode may remain orphaned: retained bytes without a recoverable path. A name cannot reference a nonexistent inode or change its bytes through rename.

Referential coherence clarified for sensitivity: directories are acyclic and each directory identity has one parent-inode; the two names in a same-parent rename may alias the same identity in B. Children belong to directory identity, not separate pathname copies: two aliases expose identical children. This makes the earlier “coherent tree” condition structurally explicit for sensitivity images. It authorizes no runtime hardlinks. For regular files, image link count derives from distinct directory entries naming the inode; violation of runtime nlink=1 is checked and may fail recovery, **not** removed from the generator. No directory nlink check absent from the reader is invented. Directory aliases are abstract objects: no claim that APFS produces them or permits creating them in a real test.

Images derive from the latest `D_d` and only subsequent operations on that directory. A known-successful DirSync freezes **the entire visible map** of that directory at that point, absorbing earlier choices on its names. Later operations may change only the names they touch: no return to an older checkpoint or undoing guaranteed effects on unrelated names. Previously synchronized presence may be removed by a later actually-invoked unlink/rename: this is a new mutation rather than loss of the old barrier. No effects from never-invoked syscalls.

Successful create/mkdir makes `s->u` visible. Without subsequent parent DirSync the dentry may survive or disappear; with successful DirSync it is fixed. If create entered but its result is unknown, branch between unallocated and allocated/visible, without executing the following rename before a known-successful create result. Proven failure before entry allocates/creates nothing. No extra DirSync is inserted into the real trace to simplify proof.

**ProcessCrash** retains visible namespace and completed-operation bytes even without Sync. An in-progress write permits none/prefix/all; an in-progress rename branches before/after the logically atomic operation, never B fragments. **SystemCrashModel** applies M-NS-01 and the A/B relation below to unguaranteed changes. No content choice imposes global all/synced on other files. Arbitrary bit flips, type-changing inodes, symlink/mount/traversal and foreign-actor mutations are outside this cooperative model, not images discarded because recovery fails; previous security negatives remain separate.

### Revised M-NS-02 — Complete name–inode relation

Notation for one same-parent rename: `s` source, `t` destination, `u` source inode, `v` old destination inode or `-`. Visible before invocation: `(s,t)=(u,v)`. `u!=v` when v exists. For generations: `s=gen-N.tmp`, `t=gen-N`, `v=-`. For selection: `s=CURRENT.tmp`, `t=CURRENT`, `v` is the old manifest. The generation reference inside CURRENT bytes is a logical edge separate from the CURRENT dentry to its inode.

Let `q` be source-dentry survival before rename: `q=1` if fixed in `D_d`; otherwise `q` may be 0 or 1 for the preceding create. It is not inferred merely from rename invocation. Inode u must still have been allocated; when chosen as destination its allocation survives even if the create's dentry does not.

**MNS-A-v1.** If rename never entered, no rename effect. If it entered without a subsequent known-successful DirSync, choose `r=0` or `r=1`: r=0 yields `(q?u:-,v)`, r=1 yields `(-,u)`. The two-name transformation is indivisible **as an abstract assumption**. This also applies to an interrupted invocation or uncertain result; no kernel branch is presumed. After successful return ordinary visible namespace is always `(-,u)`, but SystemCrash survival remains optional until the barrier.

**MNS-B-v1.** If rename never entered, none of its effects. If entered without a subsequent known-successful DirSync, choose three independent survival effects `a,b,c`: source removal a; old-destination removal b (b=0 when v is absent); installation of u at destination c. The relation is:

```text
src = u if q=1 and a=0 else -
dst = u if c=1 else (- if b=1 else v)
```

c=1 replaces any v binding regardless; it does not write u's bytes. The c=1 branch requires surviving u allocation, not q=1. These choices are abstract survival effects, **not three new syscalls or visible runtime intermediates**. Ordinary rename remains atomically before/after. B is a declared sensitivity envelope, not a claim that every state is reachable on APFS.

| Previous destination | Post-crash A pairs before barrier | Post-crash B pairs before barrier |
|---|---|---|
| `v=-`, q not guaranteed | `(u,-)`, `(-,-)`, `(-,u)` | `(u,-)`, `(-,-)`, `(-,u)`, `(u,u)` |
| `v=-`, guaranteed q=1 | `(u,-)`, `(-,u)` | The same four B pairs: source removal may survive without installation |
| `v` present, q not guaranteed | `(u,v)`, `(-,v)`, `(-,u)` | `(u,v)`, `(-,v)`, `(u,-)`, `(-,-)`, `(u,u)`, `(-,u)` |
| `v` present, guaranteed q=1 | `(u,v)`, `(-,u)` | The same six B pairs |
| Known-successful parent DirSync after successful rename return | Only `(-,u)` | Only `(-,u)` |

When q=0 in a branch, no pair in that branch can have src=u. Tables show branch unions; the trace retains q/a/b/c/r and dependencies rather than only the final pair. `(u,u)` aliases one inode rather than two independently varying contents; retaining it avoids silently assuming that only name loss, never duplication, can survive without crash atomicity.

Exactly excluded: pairs outside the tables for the chosen branch; src referring to an inode other than u; dst outside v/u/-; extra names; references to unallocated inodes, wrong type, cycle or different parent; rename-caused byte mutation; any regression beyond the latest checkpoint not justified by a subsequent actually-invoked operation. Reasons are the chosen relation, name/inode domain and common dependencies, **never** favorable oracle outcomes. Coherent table combinations causing rejection remain admitted.

A proven uninvoked rename uses r=a=b=c=0. Entered but unfinished rename, or uncertain return, uses the entire relevant relation; no later barrier is invented. A compound error after known-successful rename does not undo its visible effect or itself make it durable. After known-successful DirSync, failed Close/validation retains guaranteed `(-,u)`. Unknown Sync outcome branches as specified in M-NS-03 while retaining previous checkpoints.

### Create/rename/Sync matrix: bindings and dependencies

`O` is old CURRENT referencing the previous authoritative generation; `T->v` its binding; `x/y` generation u's two files. All unnamed maps remain unchanged. Every row requires before/after cuts rather than only compound-operation return.

| # / operation | Previous durable / visible namespace and preconditions | Completed syscall / barrier | Uncertain effects | Admitted post-SystemCrash bindings | Exclusions and reason |
|---|---|---|---|---|---|
| 1 mkdir staging | D: s/t absent; V same; fresh N, owned root | Successful create; parent not Sync | Dentry s | s=u or absent; t absent; T->v unchanged | t=u before an uninvoked rename excluded |
| 2 nondurable source create | D: s absent; V: s=u; u actually allocated | No parent Sync | q=0/1 | Dentry retention/loss independent of u bytes | Visible u does not force q=1 |
| 3 staging Sync | Root D: s still unguaranteed; V s=u with x/y; files already Sync | Successful directory u DirSync | Only root dentry s | If u reachable, x/y guaranteed; s may be absent | DirSync u does not synchronize u's root name or unsynchronized content |
| 4 staging→final rename | Root D s/t absent; V s=u,t=-; complete u | Entered/successful rename; root not Sync | r or q/a/c | Table relations with v=- | No unknown inode or rewritten bytes |
| 5 crash before root Sync | After success V s=-,t=u; earlier root D | Root Sync not yet entered | Same alternatives as row4 | A three pairs for uncertain q; B four; old T->v | Do not presume durable s merely because rename entered |
| 6 root Sync after generation rename | V s=-,t=u and T->v; files and u Sync | Known-successful root DirSync | None on these names until a new mutation | s=-,t=u; guaranteed x/y | Lost final name excluded by barrier, not N |
| 7 create CURRENT.tmp | Root D: tmp absent,T->v,t=u; V same | Successful create; parent not Sync | tmp dentry and unsynchronized bytes | tmp=z or absent; T->v,t=u unchanged | Creating tmp does not change CURRENT |
| 8 CURRENT.tmp File.Sync | V tmp=z with new bytes; root D tmp absent | Successful z File.Sync, separate Close | Only tmp name, not z bytes | If present, z has synchronized bytes; T->v remains | File.Sync does not force tmp into root |
| 9 tmp→CURRENT rename | D: tmp absent,T->v; V tmp=z,T->v; new G ready | Rename entered; root not Sync | q/r or q/a/b/c | A/B with u=z and v old manifest | New CURRENT cannot reference G never built/synchronized in trace |
| 10 crash before CURRENT-parent Sync | After success V tmp=-,T=z; D T->v | No new successful root Sync | Same as row9 | A T=v/z; B T=v/z/absent, with exact pairs above | CURRENT.tmp never alternative selector; B aliases not discarded |
| 11 CURRENT-parent Sync | V tmp=-,T=z; D new G already ready | Known-successful root DirSync | None on published binding | tmp=-,T=z, complete G | Old T or absent T excluded by barrier |
| 12 interrupted rename | Visible before (u,v), entry recorded; no known return | No subsequent parent Sync | A r; B a/b/c; create q | Entire relevant relation; ordinary pre/post visibility separate | No entry means no rename effect |
| 13 uncertain-result rename | Same preconditions; stop without new work | No extra barrier attributed | Same as row12 | Same pairs; retained bytes/earlier checkpoints | Error forces neither total loss nor durable completion |
| 14 error after successful barrier | V/D include published rename | Successful fsync then failed Close/validation | Negative operational outcome, not synchronized binding | Guaranteed map remains, writer may not be adopted | RAM adoption is not a condition for rename survival |

### Revised M-NS-03 — Primitives, observations and compound result

Every compound operation separately records Sync entry, Sync return (success/failure/unknown), Close entry, Close return, any readonly validation and aggregate result. Missing entry produces no corresponding primitive. Close of already-open resources may run for release after error: this does not authorize further unlink/publication. No invented Flush event: WriteAll writes directly to files; any actual Sync is its own event.

Known-successful Sync updates n=m or D_d=V_d even if later Close/validation fails. Known-failed Sync **adds no guarantee**: pending effects retain survival choices compatible with earlier barriers, including complete survival; it is not declared certainly completed. For an unknown Sync outcome replay retains completed/not-completed branches: the former applies that primitive's checkpoint only as a conditional branch fact, not caller-held proof; the latter retains pending alternatives. Neither is forced by aggregate error alone. While the kernel still operates, no later event treats the resource as released.

This distinction matches the code: syncDirectoryFile combines syscall.Fsync and Close through errors.Join; Persistence.write combines File.Sync, any later hook and Close; GC combines root fsync and Close. Wrapper errors cannot rewrite primitive history. These sources and their fail-closed behavior are unchanged.

| Case | Sync / Close / validation | Model guarantees | Compound result and continuation |
|---|---|---|---|
| A | Sync success, Close success, validation absent/success | New checkpoint guaranteed | Compound success; proceed only if all other preconditions hold |
| B | Sync success, Close failure/unknown | Successful checkpoint retained | Failure/unknown, required stop/quarantine; not Sync failure |
| C | Sync failure; Close may run for release | No new guaranteed checkpoint; pending effects may survive | Failure; successful Close neither heals Sync nor authorizes new unlink |
| D | Sync entered, outcome unknown | Union of completed/not-completed branches and dependencies | Unknown, stop/join; no ack or blind retry |
| E | Proven error before Sync entry | No effect attributed to that Sync; earlier syscalls' pending effects remain variable | Failure; no invented Sync; Close only if resource already open |
| F | Unlink success, error before Sync entry | Visible removal, both SystemCrash presence/absence admitted | Failure; no second unlink |
| G | DirSync success then error | Synchronized absences remain guaranteed | Failure; no rollback or complete success |
| H | Sync and Close success, validation failure | Checkpoint retained; Sync alone does not declare valid data/identity | Failure; refusal, no new publication/deletion |

The same distinction between known-successful primitive and subsequent error applies to rename/WriteAll. Compound result is success only if all required primitives/validations are known successful; failure for a known error, unknown for a missing necessary outcome. It may contain a known error **and** uncertain effects: the uncertainty field is not erased by failure classification. First error retained, completed/durable operations recorded separately. Durable publication precedes Store adoption/old Close/core; failures there do not change CURRENT but prevent operational success.

### Cleanup: complete G/root composition

H.1/J preconditions unchanged: valid selected A, qualified archive B and complete dependencies, one covered/unprotected candidate G, checked identities, no incompatible pin/writer/publication, retirement under exclusion. K additionally requires three stopped/joined nodes, three existing LOCKs and one target root. Protected set, CURRENT, IDENTITY and LOCK untouched. G starts complete and synchronized. Notation `W=wal`, `S=snapshot`, `G` directory binding in root.

| Reached step | Visible namespace | Guaranteed namespace | Admitted SystemCrash images / error |
|---|---|---|---|
| Verified candidate, plan, revalidation, retirement | G with W,S | G with W,S; protected A/B | No namespace effect; tickets/pins volatile only |
| Successful W unlink before G Sync | G with S | Baseline still G with W,S | W present or absent, S present; error stops here |
| Known-successful first G Sync | G with S | G with S, absent W | W cannot reappear even if later Close/check fails |
| Successful S unlink before second G Sync | Empty G | W absent; S still in checkpoint | S present or absent, W always absent |
| Known-successful second G Sync | Empty G | Empty G, absent W/S | Both absent; no reconstruction of valid generation G |
| Successful G rmdir before root Sync | G absent | Root G binding still in previous checkpoint; guaranteed empty contents | G absent or same-identity empty G; never resurrected children |
| Known-successful root Sync | G absent | Guaranteed absent G | G cannot reappear after failed Close/validation |
| Uncertain unlink/rmdir outcome | Before or after the single entered operation | Every earlier checkpoint retained | That step's before/after union; never uninvoked later steps |
| Failed/unknown Sync | V of reached step | Failure adds no guarantee; explicit branches for unknown | Only relevant-row alternatives compatible with checkpoints; stop |

W present with S absent is excluded: second unlink cannot be invoked before successful first G Sync. The unlink series is not a transaction. Removing G's root dentry does not retroactively destroy child checkpoints: if G reappears because an unsynchronized rmdir is lost, it is empty. After crash old handles/tickets invalid, residue retained, no automatic resume. Quarantine is volatile state/supervisor behavior; no new durable marker or universal host restart fence claim.

### T-016 oracle: P1, P2 and acceptance without fallback

For image I, **P1(I)** is true if at least one snapshot/WAL pair in a recognized reachable generation directory (final or complete staging, reported separately), with identity/profile dependencies, passes codecs/Replay and reconstruction at its own checkpoint. It need not be selected by CURRENT and does not prove coverage of latest successes. Unreachable orphan inodes do not suffice; incomplete pairs or full invalid CRC fail. This diagnoses existence, never authorizes startup or independently proves AC-016 passed.

**P2(I)** is true only if actual CURRENT is readable/valid under real checks, selects the exact valid pair and authorized combined recovery reconstructs required committed state without losing guaranteed successes, hard state or M11 results. V2 identity/configuration, hash/base/termS, legal ordered WAL, suffix and all invariants below must pass. No other manifest is synthesized for P2. CURRENT.tmp, archive B, staging and highest ordinal are not fallbacks. P2 implies P1 by definition.

The external reference retains acknowledged successes, legally established commit facts and known local barriers independently of crash choices. Expected state is evaluated at the legal recovered commit checkpoint, including any unknown operations legitimately covered, without applying C+1..N or requiring equality with pre-crash LastApplied alone. Fresh recovery has A=L=C before return; snapshot <=S is not reapplied. Guaranteed final term/vote do not regress; every client/sequence/fingerprint/kind/original CAS result/index, KV/presence/logical bytes and required raw suffix are compared. No quorum inferred from one node's files. Actual inventory/quota/permission/nlink/tail policies remain conditions, never weakened for generator aliases/fragments.

| Result | Mandatory classification |
|---|---|
| P1=true, P2=true, invariants verified | Positive evidence for that image/profile; does not alone close T-016 |
| P1=true, P2=false | Positive existence, authoritative recovery/durability **not passed**; correct rejection is fail-closed only |
| P1=false, P2=false | No recoverable generation in image: literal AC-016 property unsatisfied for profile/case |
| P1=false, P2=true | Oracle contradiction: test/adapter error, never a legitimate result |
| Unfinished calculation/exhausted budget/unverified agreement | INCONCLUSIVE, not PASS; preserve reason/image, no undefined semantics |

AC-016 is not weakened. Both profiles report the same predicates: relabeling never turns a counterexample into PASS. **Profile A:** an admitted image with false P1/P2 or violated invariant is a property counterexample under A assumptions and blocks corresponding acceptance. PASS is limited to recorded coverage/assumptions, never physical APFS. **Profile B:** counterexamples due to extra B bindings expose dependency on unproved crash atomicity; exploratory regarding hardware, but remain negative P1/P2 in the report, not positive T-016 evidence. A violation also admitted in A or violating common invariants is not downgraded to mere sensitivity.

Also distinguish: generator producing an image outside relation/checkpoint → model-contract failure; oracle accepting fallback/speculation/CAS loss → oracle failure; negative test correctly detecting a violation → positive oracle test **but negative image property**. The known expected B case “missing CURRENT with valid previous generation” has P1=true/P2=false: it exposes the conditional guarantee's limit, not a demonstrated APFS fault. No future T-016 closure follows from ignoring these outcomes or summing only negative-test PASS results. Integral acceptance remains a separate review against original requirements, scope and results; no new supported physical fault is selected here.

The oracle does not use r/a/b/c/q to decide validity or expected data: it reads only the image, actual recovery checks and external history. Reuse ValidateManifest/DecodeSnapshot/wal.Replay/RecoverCommitted. A read adapter must strictly preserve identity, permission, nlink, pathname enumeration and accounting semantics; walk namespace by names without silently deduplicating aliases to fit quota. Compare with actual OpenSnapshotSessions on private temporary copies for every materializable image, recording only permitted tail repair on the copy. For nonmaterializable abstract directory aliases, use the same semantics through an adapter checked against materializable cases, declaring missing real-layout evidence: no forbidden Mac construction or fabricated hardware result. Unverified agreement remains missing evidence, not exclusion from the domain.

### Future test matrix and coverage — PLANNED / NOT RUN

Each case records profile/version, baseline, ordered primitive entry/outcome trace, before/after cut, checkpoints, survival choices, name–inode map, observed CURRENT, P1/P2, expected/recovered state and first divergence. Replay makes no new choices. Cutpoints, considered/admitted/excluded combinations with reasons, distinct images and explored byte variants have separate counters. Aliases and compound errors are not implicit reductions.

| Local case (not a new T ID) | Future procedure / required oracle |
|---|---|
| Data relation | M-NS-01: n/m, zero/full/prefixes/holes, retained full invalid CRC; absent name with synchronized inode |
| Create/rename A/B | Every table pair for guaranteed/nonguaranteed q and present/absent v; unentered/interrupted/uncertain operations |
| Namespace composition | All 14 create/rename/Sync rows; images derived from create, not isolated rename choice |
| Compound primitives | Sync/Close/validation A–H; fsync success + Close failure retains checkpoint |
| Cleanup | Every matrix row, before/after six actions; identical A/B/protected set; tickets/restart/stop/quarantine |
| Missing CURRENT | P1=true/P2=false with valid previous generation, no B selection |
| CURRENT→incomplete generation | P2=false, P1 counted independently from other valid pairs |
| Necessary WAL removed | Rejection and negative property; no repair/fallback concealing damage |
| Old hard state after new barrier | Missing guaranteed term/vote detected as counterexample |
| Rename promoted without Sync | Detect missing generator alternatives, not merely permissive decoder |
| Synchronized absence resurrected | Reject image outside relation; no PASS from generator error |
| File.Sync confused with DirSync | Negative: name may be lost despite guaranteed bytes |
| DirSync confused with File.Sync | Negative: unguaranteed content despite guaranteed name |
| Close failure confused with Sync failure | Negative on acquired checkpoint, compound outcome still failed |
| Speculative application | Detect extra KV/session beyond C; presence does not confer commit |
| Lost CAS result | Different client/sequence/fingerprint/kind/result/index even with equal KV |
| Automatic B fallback | Detect forbidden selection with invalid CURRENT; do not replace P2 with P1 |
| Replay/bounds/agreement | First divergence, identical results/choices, inconclusive budget, actual reader on copies, declared abstract aliases |

Finite domain does not mean cheap enumeration: M-NS-01 byte-choice product may be enormous. Reductions require justified oracle equivalence and retention of every relevant failure class; otherwise record unexplored states and partial coverage. No exhaustive claim when budget/unproved reductions leave cases. Existing M12 time/event/evidence limits retained, explicit timeouts and small data; no benchmark or SSD workload required. Prior process/file experiments remain distinct from the abstract model, all distinct from actual OS/power-loss crashes.

### Updated register and final M.1a status

| Decision | Revised rule / retained alternatives | Dependencies and risk | Technical judgment / status |
|---|---|---|---|
| M-NS-01 | Original data relation retained, not global all/synced; barriers and names separate | Explicit 02/03 composition; combinatorial cost, no hardware guarantee | APPROVE as abstract proposal; PROPOSED / PENDING APPROVAL |
| M-NS-02 | MNS-A-v1/MNS-B-v1; finite relations/table, explicit create/in-flight/unknown/aliases/checkpoints | 01 for data/inodes, 03 for primitives; B hypothetical envelope, not certified APFS image set | Technically APPROVE revised proposal; PROPOSED / PENDING APPROVAL |
| M-NS-03 | Separate Sync/Close/validation/aggregate result; causal cleanup without undoing successful barriers | 01/02 and H.1/J; operational failure may coexist with durable effects and blocks progress | Technically APPROVE revised proposal; PROPOSED / PENDING APPROVAL |

Every combination in the domain is admitted by the relations or excluded with stated reasons; external assumptions (arbitrary filesystems, unmodeled operations, foreign corruption) are explicitly out of scope, not hidden gaps. **No UNSPECIFIED case remains within the selected scope.** The three M.1 gaps are closed in the **proposal**: name–inode sensitivity, compound primitives and distinction between model tests and P1/P2 properties. No new fallback decision or AC-016 amendment is required. Explicit approval of all three decisions and profiles remains necessary; no technical judgment is human ratification.

**MODEL PROPOSAL READY FOR HUMAN APPROVAL.** M Gate 1: MODEL SPECIFICATION APPROVAL REQUIRED (pending approval, not incomplete specification); Gate 2 NOT STARTED; M13 PARTIALLY COMPLETED. C-01 existing conformity confirmed; C-02/OQ-01 and C-03 CONDITIONALLY READY. Full T-015/T-016/T-026 OPEN/PARTIAL; T-016 not passed, abstract remainder unimplemented. M14 not started, no runtime GC or L.3 changes.

M.1a checks are documentary only: reading/semantic review, IT/EN local links/anchors/tables/fences/IDs/versions/technical literals, diff/scope and preservation of M-NS-01 text. No model code, enumeration, crash or other Go tests, build/vet/race, cluster, benchmark, unlink or intensive activity executed. All matrices PLANNED / NOT RUN. Only these two documents changed; README, ADRs, roadmap, criteria, code, fixtures and dependencies unchanged. HEAD remains `0e77abe`, no commit/reset/clean. Additional budget **€0**, offline, no paid service or leftover process. Stopped after documentation/register, without Gate 2.
