# M13 Phase J — Offline GC architecture and approval proposal

[Index](README.md) · [Italiano](../it/pre-m13-offline-gc-review.md)

> Historical Phase K note, 30 November 2026: the owner ratified all seven J decisions. The J appendices of ADR-005/ADR-010 are now ACCEPTED. PROPOSED/NOT RUN statements below describe the state at the end of J; see the [K report](milestone-m13-offline-gc-integration.md) for subsequent implementation and evidence. H.1 unchanged; I proposals still PROPOSED.

**30 November 2026 — OFFLINE PARTIALLY COMPATIBLE. OFFLINE GC PROPOSAL READY FOR APPROVAL within the bounded first integration below. All new decisions PROPOSED / PENDING APPROVAL.** M13 PARTIALLY COMPLETED; runtime GC BLOCKED; M14 NOT STARTED. No implementation, storage mutation, test execution involving storage or Git commit.

## Entry state, authority and scope

HEAD `784050e`; entry working tree contains the uncommitted Phase I implementation/tests, reports, ADR appendices and indices. Those are pre-existing work, not Phase J changes. Entry file hashes were recorded before editing to verify preservation. [Phase I](milestone-m13-gc-runtime-readiness.md) is RUNTIME GC READINESS PHASE COMPLETED: active writers, incomplete reference census and changing inventory cause denial, not a runtime ticket. [H.3](milestone-m13-gc-isolated.md) verified isolated GC; [H.1](pre-m13-gc-policy-review.md) amendments of ADR-005/ADR-010 are ACCEPTED only within their existing scope. Phase I's offline recommendation remains PROPOSED.

Reviewed both roadmaps and original M13/M14 boundaries; A codec/capture, B generation publication, C committed recovery, D isolated compaction, E isolated installation, F RPC, G live switch, H planning/H.1 policy/H.3 execution and I readiness; ADR-005/ADR-010, storage/APFS, resources, original requirements/criteria and implementation of locks, bootstrap, shutdown, writer handoff and CURRENT. No requirement/ADR/test identifier is reallocated. Existing accepted text and Phase I proposals remain intact; J appends a distinct proposed amendment under the same ADRs.

The **first proposed implementation is a separate controlled lifecycle test adapter (interface C)**, not a general operator tool: one supervisor owns three synthetic private temporary roots from their creation and all node/worker lifetimes. It transfers ownership of an existing stopped-node root to an adapted GC session, instead of pretending it is a newly seeded H.3 sandbox. Real user directories, arbitrary path adoption, a CLI and a maintenance mode are excluded from that first authorization. An eventual CLI requires a separate operational/provenance design and approval. This bounded choice makes shutdown/no-user proofs concrete without inventing a portable proof that arbitrary host processes have stopped.

## Official requirement compatibility

| Source / authority | Explicit requirement or written constraint | Interpretation / offline limitation |
|---|---|---|
| Roadmaps, M13 row and subset | Atomic generations/install, crash fixtures; T-015/T-016/T-026; deterministic quotas, peak storage, install and compaction | No explicit requirement there for simultaneous GC and active Raft, automatic GC, or uninterrupted reclamation. M13 is broader than cleanup |
| FR-016 / AC-016 / T-016 | Old WAL only after durable snapshot publication; every publication/cleanup cutpoint leaves a recoverable generation | Offline cleanup can meet this safety property after genuine publication, with adaptation and tests. It cannot merely reuse H.3 success as acceptance |
| FR-015 / AC-015 / T-015 | Install on a far-behind follower, chunk retries/term change; image hash, sessions and final indices | Requires active distributed InstallSnapshot testing **after** maintenance. Stopped-node GC alone cannot pass it; concurrent deletion during transfer is not stated as mandatory |
| NFR-006 / AC-026 / T-026 | Dataset/queue/simulated-disk quota errors plus RSS/CPU/peak report | Offline GC can add preservation/refusal and space accounting; it cannot supply active queue/dataset proofs or resource measurements merely by design |
| Storage specification, “Compaction and space” | Trigger at 6 MiB physical WAL or 2,000 entries, advancing lastApplied, one compaction, >=30 s interval; 8 MiB WAL and 32 MiB directory caps/reserves | Explicit written **compaction** design constraint, not an automatic GC requirement. Historical specification is pre-implementation; J neither declares this implemented/waived nor silently converts its trigger to manual maintenance |
| Accepted pre-M13/F/G/H.1 contracts | Coherent capture, final current hard state/suffix, CURRENT authority, checked writer handoff, retained sources, minimum A/B and unknown protection | Offline GC complements publication/compaction; cannot replace these contracts or justify rollback/early acknowledgment |
| Resource contract | Refuse/stop under quota; no liveness guarantee if physical quota exhausted | Offline interruption and unreclaimable protected bytes are real limitations; no promise of sustainable reclamation or always-on service |
| M14/M15 boundaries | Independent safety/linearizability/offline integration checker in M14; RAM/CPU/report portion at M15 | Offline GC does not close those gates. NFR-011 “offline” means **without Internet**, not “all nodes stopped” |

Sources for the distinction above: [requirements](requirements.md), [acceptance criteria](acceptance-criteria.md), [test catalog](testing-strategy.md), [storage specification](storage-and-recovery.md), [resource contract](performance-and-resources.md), [original audit gates](architecture-review.md). Letter labels are local: Phase I alternative A means offline GC; J process option B means all nodes stopped; J interface C means the controlled test adapter.

**Judgment: OFFLINE PARTIALLY COMPATIBLE.** No identified official cleanup criterion requires concurrent runtime unlink. The offline module could close the missing cleanup contribution to T-016 and add post-maintenance T-015/T-026 evidence. It cannot alone close M13, the documented threshold compaction path, complete distributed installation/fault coverage, stable operational startup or resource reports. Claiming that offline maintenance replaces the entire snapshot/compaction design would conflict with the written constraints; that substitution is **not proposed**. Earlier I reports' lists of absent live-deletion evidence are not new normative requirements for concurrent GC.

## Process model and proof of offline state

| Option | Benefit | Risk / relation to Raft | Recommendation |
|---|---|---|---|
| A: only target node stopped, other two may run | Majority may retain service | In-flight requests, sender retry/InstallSnapshot and catch-up evolve; membership/quorum, unknown references and restart races need analysis not covered by H.1 | Defer; no permission in first version |
| B: all three nodes stopped | No live election/replication/publication; simpler reference closure | Whole service unavailable; shutdown outcomes can be unknown; no durable quorum is inferred while stopped | PROPOSED first version, one maintenance operation only |

Offline B means all three client/peer listeners closed, service stopped, accepted storage and apply drained, G preparation and RPC workers joined, every owned reader/transfer/diagnostic finished, checked Store.Close/old-writer errors resolved and Node.Done observed. For owned subprocesses, also wait for exact child exit, not a PID-name search or signal return. A timeout or caller cancellation proves none of this. No automatic restart may compete. Stopping clients does not undo accepted commands; keep known client successes and unknown outcomes distinct.

The first adapter's supervisor created the roots and retains their original device/inode/configuration identities and actual lifecycle handles, plus an exhaustive roster of permitted consumers. No untracked backup/diagnostic/second node may access them; inability to establish this cooperative ownership means refusal. Node IDs/cluster/config hashes must match the three explicit configurations; canonical root identities must be distinct, non-overlapping, non-nested and on supported local APFS. Different legitimate C/term/vote across nodes are allowed; never demand identical local maps or fabricate catch-up offline.

## Exclusive ownership and confinement contract

After verified stop, acquire **all three existing stable LOCK inodes** with nonblocking exclusive flock in sorted node-ID order, bind descriptors/device/inode, and retain every lock through final validation and GC worker/handle termination. On failure acquiring any lock release earlier acquisitions in reverse order without planning deletion. A missing, linked, replaced, unsafe LOCK is an error: do not create/remove/truncate/rotate it. The current generic storagefs.Acquire can create LOCK; the future adapter must not use that behavior unreviewed and needs an existing-inode-only verified acquisition path. This is a required adapter change, not executed now.

LOCK presence, PID absence, a successful request to stop or flock alone is not a complete consumer census. Both lifecycle proof and exclusive descriptor ownership are mandatory. An active node/writer/uncertain Close anywhere, incomplete roster, live transfer/publication or reference blocks the whole session. Each observer opened by maintenance must acquire its actual handle protection before use and close/join before release. Accepted isolated order remains root LOCK ownership → root mutation/admission session → short registry mutex → handles; no Raft service is alive during this phase.

Bind canonical root and generation descriptors; check device/inode/type/private permissions/link count, literal recognized child names, exact content fingerprints and same-filesystem membership. Reject traversal, symlink/hardlink, unknown/extra metadata, CURRENT.tmp even if valid, unsupported mount and identity replacement. Descriptor-relative no-follow operations and exclusive cooperative namespace admission are required; neither textual prefix nor os.Root alone proves identity-safe unlink. Untracked/hostile same-UID namespace mutation is unsupported and causes refusal if the cooperative model cannot be established. Never claim stat closes TOCTOU.

All three inventories must have valid authoritative A and recognized coherent storage before target planning. Only the selected target needs B for its proposed cleanup; other nodes may legitimately have one generation, since no cleanup is requested there. No root may exceed the inherited three-generation bound in this first adapter. One G on one target per invocation; no loop over roots or automatic batch to make space. More generations, arbitrary old directories or production provenance require separately reviewed extension, not relaxed checks.

## Session lifecycle — proposal only

| Stage | Preconditions / postcondition | Refusal, restart gate and evidence |
|---|---|---|
| 1 explicit request | Supervisor selects target node and read-only preview; actual execution requires a separate explicit action on the current session | No scheduled trigger/HTTP. Record request, root identities, config hashes, run nonce; no KV values in diagnostics |
| 2 preconditions | Complete consumer roster, all three successful shutdown/Done and any child Wait results, no auto-restart | Unknown/error/timeout blocks GC, not silent forced close. Record first failure and outstanding work |
| 3 exclusive acquisition | Three existing-inode LOCK descriptors acquired in stable order, bound roots unchanged | Any failure releases acquired handles after checked completion; no data action. Record lock identity/contender |
| 4 profile | Match v2 IDENTITY/cluster/node/config on all roots, no migration/bootstrap/repair | Missing identity/profile mismatch blocks job and workflow restart of affected invalid root |
| 5 inventory | Enumerate every actual control/generation child and charge bytes; recognize only exact schema | Unknown/incomplete/staging/CURRENT.tmp blocks whole job; preserve evidence, no cleanup to silence errors |
| 6 A/B/G selection | CURRENT selects A; target has independent coherent B; at most one eligible G outside protected closure | No B/no G/unsupported count means no cleanup, including temporary files. Record exact keep/deny reasons |
| 7 recovery proof | Pure committed recovery A on all nodes; B independently at own checkpoint and full H.1 coverage on target | Tail repair, old vote substitution and speculative application forbidden. Record metadata and full-state comparison evidence |
| 8 plan | Session-private capability bound to actual handles, epoch, identities, exact G and expected inventory | A saved report/hash or H/I GCPlan is not executable; later invocation needs fresh ownership and proof |
| 9 revalidation | Recheck roots/locks/consumer lifetimes/profile/CURRENT/full expected inventory; atomic zero-ref→retiring | New reference or changed identity invalidates plan; no check/unlink exclusion gap |
| 10 future execution | Only after approval and earlier non-unlink adapter tests; retain A/B handles and three locks | Exact H.1 order only; first uncertain/error/cancel stops, quarantines, preserves residue; no second candidate |
| 11 final validation | Same CURRENT/IDENTITY/LOCK/A/B bytes/identities; independent A/B recovery, Raft suffix/state invariant and exact action/residue accounting | Error or uncertain barrier prevents complete success and automatic restart; preserve first error/uncertain set |
| 12 release | Join actual I/O and readers, checked close; no live operation can reuse resources | Timeout does not release ownership. Close errors keep job failed; release locks only when work actually ended, reverse order |
| 13 restart | Explicit supervisor request after complete-success validation, fresh startup ownership/correlation | Use existing explicit v2 C/F recovery capability in the first harness. Ordinary CLI remains WAL-only; no bootstrap/reset/CURRENT rollback to make it start |

External reports may be retained by the test supervisor outside the storage roots, with requested target, baseline/final hashes/identities, resource/byte counts, applied/committed metadata, protected dependencies, operations, first error and observed removed/remaining/uncertain paths. They are diagnostics, not a new persistent authority, GC journal or resumable ticket. Record interruption/capacity exhaustion as inconclusive, never success.

## H.1 reuse and exact recovery predicate

A is authoritative CURRENT; keep B as the greatest lower ordinal **among already proven** independent coherent candidates, with every snapshot/WAL/hard-state/checkpoint/speculative dependency. Include CURRENT/IDENTITY/LOCK, A/B and all reader/transfer/writer/publication/recovery references and unknown/quarantined objects in the transitively protected set. No TTL, age/ordinal-only deletion, pressure eviction or temporary-only exception. No B means no cleanup. Never count a broken archive by borrowing A's WAL or vote.

Use the accepted sufficient predicate unchanged:

```text
base_G <= S_A <= C_G <= C_A <= N_A
N_G <= N_A
term_G[S_A] = term_A[S_A]
all canonical entries G[S_A+1..N_G] equal A at those indices, speculative included
replay G's committed prefix through S_A -> complete canonical KV/session image = image_A
currentTerm_A >= currentTerm_G
if terms equal and vote_G is nonempty, vote_A = vote_G
```

Replay to S_A is legal only within G's committed checkpoint. Full canonical image equality includes logical bytes, every KV row, client/sequence/fingerprint/kind/original result index and successful/failed CAS result. Validate physical WAL sequence, base/boundary term, C/N and current local hard state. The active chain's full replay finishes LastApplied=ScheduledApplyIndex=C; no persistent applied cursor is added. The WAL speculative suffix is preserved and not applied. Compare pre/post A and B separately; B may stop before current committed state and must never become automatic recovery authority. Invalid CURRENT fails closed.

Reusable unchanged: codecs/fixtures, read-only inventory and exact coverage/recovery functions, zero-ref/retiring registry logic, descriptor checks, per-step error accounting and H.1 tests. **Not directly reusable as an integration:** H.3's fresh-sandbox constructor, temporary-path string guard, in-memory registered ticket, single-root owner assumption or “no writers” statement without real lifecycle proof. Add a separately reviewed stopped-cluster capability adapter; never forge gcSandbox around an existing path, reseed/copy active data, borrow another owner’s lock or call execute on a live node. Pure replay must not call ordinary openers that Sync/repair tails or create LOCK; such side effects are not preflight validation.

## Partial cleanup and restart policy

Exact authorized future order: revalidate → unlink only G/wal → checked fsync G directory → revalidate → unlink G/snapshot → checked fsync G → require same directory genuinely empty → rmdir G → checked fsync root. Actual generation schema is two files, not an assumption: extra manifest/metadata blocks, never gets removed implicitly. A/B and their dependency closures remain recoverable in every permitted intermediate namespace. CURRENT/IDENTITY/LOCK never change.

Unlink is not transactional. Any I/O/Sync/Close uncertainty stops further deletes; quarantine is a volatile job state plus preserved actual residue, not a new disk marker/rename/journal. Partial or failed tickets never resume. A complete duplicate in the same valid session can return its cached historical result without I/O; a fresh session's missing file is not general proof of success. Process death invalidates capabilities; preserved incomplete/unknown directories block new GC. Even if the entire G directory is gone after an uncertain root Sync, no further target is attempted and no historical success is invented.

**Additional proposed operational rule:** after partial/error/uncertain cleanup the supervisor keeps all three nodes stopped and denies automatic restart; read-only recovery of A and independent B verification remains possible and required as evidence. Resolve I/O/closure and residue provenance through a separate explicit review before authorizing a new launch. This does not modify the existing storage reader, which may already recover A despite a partial non-current G; recoverability is distinct from permission to resume the maintenance workflow. There is no durable startup prohibition: the first supervisor controls launch in memory; if it dies, a new invocation lacks a valid lifecycle capability and refuses adoption. Enforcing a persistent host-wide restart barrier would need a separate approved format/lifecycle design. Existing ordinary startup is not silently changed.

## Interfaces and operational limits

| Interface | Access/accident/complexity/testability | Assessment |
|---|---|---|
| A explicit offline CLI | Useful stable operator interface, but must establish provenance, complete process/consumer proof, stop/restart coordination and all existing locks without bootstrap | Possible later; arbitrary paths and user claims cannot mint capabilities. No executable/name/flags are implemented or approved here |
| B existing binary maintenance mode | Could reuse parsing, but shared startup/bootstrap/listener branches make accidental activation and WAL repair more likely | Defer; needs strictly separated administrative startup, no listeners, checked root before any mutating opener |
| C separate controlled test executor | Supervisor owns root creation/config/Node.Done or exact child handles, can prevent restart and transfer descriptors; smallest verifiable extension from H.3 | **Recommended first integration**. Default preview, explicit single-operation execute action only after future gate approval; no stable operator interface or real-data access |

All interfaces need identical confinement and exact file membership. C is a lifecycle integration test path, not evidence that an operational CLI exists. Do not expand synthetic capability to user storage by merely removing the temporary-root guard. Automatic compaction/threshold handling and general v2 snapshot startup remain separate work; GC does not publish or compact a new generation when B/G are unavailable.

## Post-maintenance cluster invariants

Success preserves each node's CURRENT and full committed state/session/sequence/fingerprint/result history, local term/vote/C, snapshot base/term, N and all required speculation. A stopped follower may have a lower legal checkpoint; validate its own baseline rather than equalizing replicas or declaring a majority from files. Keep the pre-stop acknowledged client history in the harness. After release, start only with the existing explicit snapshot-aware v2 entry point and fresh ownership; never rebootstrap or fall back to B. Start enough validated nodes to form the original static majority, then the third; do not serve success from one recovered map. Validate elections, legal new-term commit, ordered GET, unchanged original CAS results, no duplicate effect, AppendEntries and far-behind InstallSnapshot catch-up/retries/term changes.

Ordinary server Run uses StartAPI rather than the C/F snapshot-aware entry points; nonzero-base adoption cannot be assumed to work through its WAL-only path. The first harness uses existing explicit capabilities; operational CLI startup support remains an explicit limitation, not an invisible change requested by J. Single-node recovery equality is necessary but not distributed safety; unresolved corruption, missing authority, resource failure or partial maintenance blocks supervisor restart. No OS/power-loss/SSD-failure guarantee follows from process tests.

## Future executable matrix — no tests run in J

Rows 1–24 are local row numbers requested for this plan, not new formal test IDs. H references the already verified H.1 matrix; all **new lifecycle/distributed evidence is PLANNED / NOT RUN**. Common tiny fixture: three supervisor-created v2 roots, target A=gen-3/base 10, B=gen-2/base 4, G=gen-1/base 0, C=10,N=11, term 4/vote n2, separate successful/failed CAS sessions and speculative entry 11 from H.3. Other nodes may be legally behind. These numbers seed the history, not a forced stopped-state value: capture actual A term/vote/C/N after real activity/drain and preserve it, never rewind metadata to the fixture. At most three generations per root, one target G; adapt the existing H oracle instead of duplicating test bodies.

| Row | Initial condition / operation | Expected invariant and method | Reuse / new scope |
|---|---|---|---|
| 1 active node | One of three Node.Done not reached; request session | Refuse before execute, zero GC actions; legitimate client work may continue | I writer denial; new lifecycle |
| 2 active writer | Real writer/Sync/Close still pending after stop requested | No capability, no premature lock release; channel-block close | H8; new lifecycle |
| 3 lock conflict | Another owned process/handle holds any one LOCK | Refuse entire job, release prior locks, stable LOCK unchanged | H lock evidence; new three-lock acquisition |
| 4 identity | Wrong v2 profile/node/config or duplicate/nested root | Refuse before mutation/repair; inventory unchanged | H13; new cluster mapping |
| 5 CURRENT | Bad checksum/base/hash, absent or inconsistent authority | No fallback/rebootstrap/GC; preserve all evidence | H13; lifecycle |
| 6 no B | Target single generation or B missing/corrupt WAL | Block all cleanup, temporaries included | H3; lifecycle |
| 7 required suffix | G committed history or speculation absent/different in A | Retain G; no speculative replay to force equality | H4/5; exact predicate |
| 8 unknown file | Extra generation manifest, hardlink/symlink or opaque child | Keep object and refuse; exact file set, no recursive delete | H17/18; lifecycle confinement |
| 9 active pin | Owned reader/transfer/diagnostic handle has not joined | Refuse; pin-first/retiring-first isolated schedules retain exclusion | H6/7; new closed-runtime census |
| 10 uncertain publication | CURRENT.tmp valid/invalid or staging/Close uncertainty | Preserve and block entire job; no publish/repair during GC | H18, I valid intent; lifecycle |
| 11 valid job | Three stopped controlled nodes, all locks; one eligible G | Remove only target G using approved order; A/B and other roots byte-identical | H2; new capability transfer |
| 12 first unlink cut | Inject owned worker exit/error after G/wal unlink | A/B recover diagnostically, exact residue; no more delete/restart | H10/20; lifecycle |
| 13 directory Sync | Fail either G barrier or final root barrier | Uncertain outcome, no success/rollback or next target | H12; lifecycle |
| 14 quarantine | Failure with surviving partial or unknown residue | New GC refuses, supervisor restart denied; no persistent repair marker | H10–12; new restart gate |
| 15 repeat session | Repeat complete ticket, failed ticket, then fresh session | Cached same-session result without I/O; failed/stale/absent target not resumed | H19/20; capability lifecycle |
| 16 complete restart | Successful GC and final A/B proofs on all roots | Fresh C/F startup, no duplicate application or committed regression | H14; new lifecycle |
| 17 partial restart | Worker/coordinator interruption leaves residue | Fresh read-only A proof, B separate; no automatic GC or node launch; explicit review required | H20; new supervisor behavior |
| 18 dedup | Retry original successful/failed CAS after actual cluster restart | Same original result/index; changed KV does not re-evaluate CAS; new GET own slot | H15, F/I client oracle; distributed |
| 19 term/vote | Persist a vote/term before graceful stop and maintenance | Each node's exact local hard state survives; no double vote | H14, G handoff; distributed |
| 20 speculation | C<N with exact raw suffix before maintenance | Preserve every needed entry; apply only through C until legal later commit | H5/14; lifecycle + Raft |
| 21 all recovery | All three roots restart after target GC | Own baseline states and acknowledged history preserved, not mere KV equality | C/F/G recovery; distributed |
| 22 election | Restart two validated nodes then third | Original static majority elects correctly; diagnostic/file comparisons are not quorum proofs | M05/F/I; distributed |
| 23 catch-up | One follower behind after restart; chunk ACK lost/term changes | AppendEntries or InstallSnapshot reaches correct hash/sessions/final indices | F/G T-015; distributed |
| 24 confinement | External synthetic marker, traversal/plan edit, root/gen/LOCK replacement | Refuse or serialize before unlink; external bytes/inodes unchanged | H16/17; new three-root ownership |

Also vary quota around actual old/current/staging/control/protected bytes on rows 6/11–14: one byte beyond cap refuses without sacrificing A/B; account partial residue. Simulate limits, do not fill SSD. Preserve both per-node 32 MiB and aggregate accounting; resource report remains separate. New tests use explicit <=10 s per small case; at most one owned child per crash case with <=8 s including join, one three-node cluster per distributed scenario, bounded channel barriers (no sleep-only synchronization). A larger scenario must be split, not silently exceed limits. Record actions, first error/divergent field, identities, known/remaining/uncertain paths and repeated recovery. Exhausted budget is inconclusive. New destructive-in-copy/lifecycle tests need explicit approval/assignment; real-data operation needs an additional operational authorization beyond C.

## Decisions for explicit approval

No individual repository decision IDs are assigned; use these exact names. Every row is **PROPOSED**, with APPROVE / REVISE / REJECT available. H.1 retention/error decisions are constraints, not reopened choices.

| Decision / problem | Alternatives | Recommended rule | Residual risk | Required tests / dependencies |
|---|---|---|---|---|
| M13 contribution boundary | Replace all compaction with manual maintenance; add offline cleanup only | Add cleanup only; retain documented compaction trigger and all original criteria, claim partial compatibility | No complete M13/operational availability claim | Rows16–23 and original gates; governs all rows |
| Offline process set | Target stopped with peers live; all three stopped | All three fully drained/joined; any live or uncertain participant blocks | Full downtime, unknown client outcomes | Rows1/2/9/21–23; ownership proof |
| Lifecycle provenance | Arbitrary path/PID assertion; owned controlled roots/lifetimes | First version accepts only original synthetic root capabilities from supervisor with complete actor roster and checked shutdown; no adoption by path | No arbitrary/real-root support; noncooperative actors excluded | Rows1–4/9/10/24; process set and interface |
| Exclusive cluster session | Lock target only; lock all three | Existing-inode noncreating locks for all roots, fixed order, all-or-none preflight; keep through final proof | No global hostile-process fence; unsupported primitive must block | Rows3/4/10/24; provenance, C-02 capability |
| First interface | A standalone CLI; B binary maintenance mode; C controlled test executor | C first: preview by default, explicit execute within live verified session; no CLI/mode/HTTP now | No stable user-facing maintenance or ordinary CLI snapshot startup | Rows11/15/16; provenance and locks |
| Adaptation and work unit | Reuse fresh sandbox unchecked; verified stopped-root adapter; multi-root sweep | Separate adapter preserving H.1 proofs/order; one G on one node, <=3 generations/root; no automatic publication or extra-file removal | Conservative refusal and space exhaustion may persist | H matrix + rows6–13/20/24; previous decisions |
| Post-error restart authority | Restart healthy subset automatically; keep all stopped pending review | After partial/error/uncertainty deny supervisor restart/GC; preserve residue, diagnose A/B read-only, require fresh explicit review. Success restarts via existing C/F capability | No durable host-wide startup fence; crashed/lost supervisor cannot adopt old job; production adoption deferred | Rows12–23; lifecycle ownership and unchanged CURRENT authority |

Approval must explicitly name the J appendices of ADR-005/ADR-010 and dispositions/conditions for these rows. Approval of C would allow a **separate implementation assignment**, first pure lifecycle/non-unlink tests, then explicitly gated destructive tests on synthetic stopped-cluster roots. It would not authorize a CLI, a user storage path, concurrent runtime deletion, trigger, bootstrap change, larger inventory or relaxed H.1 policy.

## Official gates and potential closure

| Gate / original meaning | A–I evidence and J design addition | Missing implementation / offline compatibility / state |
|---|---|---|
| C-01/OQ-05: canonical byte schema/fixtures before fixed storage formats | Existing v2/QSN1/CURRENT conformance; J proposes no new persistent record | Adapter compatibility/fixture regression still required after code; existing conformance CONFIRMED, no new acceptance |
| C-02/OQ-01: reviewed macOS lock/Sync/rename and lightweight adapter validation, no durability claim from Sync alone | Primitive/local WAL and B–H isolated publication/cleanup tests; I read-only denial. J specifies three-lock noncreating acquisition and exact offline stages | New primitive/adaptor/lifecycle/error/process tests needed; no OS/power-loss proof. Overall CONDITIONALLY READY |
| C-03: apply backlog/handoff/dedup/stale leader/checker at their milestone gates | M02/M07/M11 and A–I bounded tests; J separates actual shutdown ownership and cluster restart from single recovery | Closed-root ownership/restart/dedup/catch-up tests needed; M14 checker unchanged. CONDITIONALLY READY |
| T-015/FR-015/AC-015: far-behind install with chunk retries/term change; hash/sessions/indices | A–E codec/equivalence/isolated receive, F/G RPC/switch, H isolated pins, I observed pending source. Offline may prove source and client correctness after maintenance | Rows18/21–23 plus full original combined fault scenarios. GC alone cannot close; offline GC + active post-restart InstallSnapshot can potentially complete its contribution. Concurrent unlink not explicitly required. Full OPEN |
| T-016/FR-016/AC-016: each publication/cleanup cutpoint leaves recovery | B–G publication, H synthetic unlink/barrier/process cuts, I coherence/refusal; J supplies stopped-cluster integration protocol | Rows1–17/19–24 and every original publication/cleanup stage, including actual adapter failure/restart. Offline can potentially close cleanup safety alongside earlier publication evidence; no mandatory concurrent unlink inferred. Full OPEN |
| T-026/NFR-006/AC-026: dataset/queue/simulated-disk errors and RSS/CPU/peak evidence | A–H caps/reserves/refusal, I bounded observer; J proposes offline accounting and quota cutpoints | Quota variants plus active dataset/queue tests and complete resource report. Offline alone cannot close criterion; runtime admission still exists, but continuous live GC is not explicitly required. M13 subset and later M15 measurement obligations remain. Full OPEN |

Design adds **no execution evidence**. Automatic concurrent GC is not a newly discovered must-have, and “without Internet” does not excuse stopped-node availability limits. Explicit compaction threshold behavior, general operational snapshot startup, complete install/fault coverage, sustained storage behavior/measurements and M14/M15 obligations remain unsatisfied by the first adapter. No gate is resolved merely by documenting J.

## Decision gaps, checks and delivery

**No unspecified decision gap within the first controlled interface C / process option B scope:** actor/root provenance, three-node stop, noncreating locks, one-target operation, failure/restart denial and existing explicit recovery route are proposed concretely above. Approval remains pending. **Out-of-scope prerequisites, not implicitly solved:** adopting arbitrary production roots, independent CLI proof of shutdown/consumer census, persistent host-wide restart enforcement and ordinary snapshot-aware CLI startup need a separate proposal before those uses. If the owner instead requests interface A/B or replaces threshold compaction with offline-only maintenance, this package must be revised for that broader scope; it is not covered by approving C.

Static checks PASS: 160 Markdown files, 79 language pairs, 2,479 relative links, 188 tables and 48 matching technical examples; zero errors. `git diff --check` PASS. Entry-hash audit confirms all 68 production Go files and 91 Go test files, dependencies, canonical fixtures, roadmaps/criteria and pre-existing I reports unchanged. Existing ADR content (including ACCEPTED H.1 and PROPOSED I) is preserved; only J proposals appended. J creates the two language versions of this report and changes ten existing documentation files: README.md, docs/README.md, docs/en/README.md, docs/it/README.md, and each language's adr/README.md, adr/ADR-005-persistence-strategy.md, adr/ADR-010-session-profile.md. No source/test edit or persistent format change.

Final observed HEAD is `d826386` (Phase I readiness commit), advanced outside this task during review. Phase I source/report contents still match the recorded entry hashes; J did not execute a commit. Final working-tree changes are exactly these twelve J documentation files, with no staged changes.

No Go build/test/vet/race, planner/executor invocation, storage setup, cluster, restart, child process, fault experiment or deletion was run in J. A–I results are inherited evidence only; all new implementation/lifecycle/distributed cases remain NOT RUN. The decision package is complete for review, not proof that the proposed adapter is safe or implemented.


**OFFLINE GC PROPOSAL READY FOR APPROVAL; OFFLINE PARTIALLY COMPATIBLE.** H.1 stays ACCEPTED; J and I options stay PROPOSED. M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 full OPEN; runtime GC BLOCKED; M14 NOT STARTED. Next maximum scope: explicitly approved stopped-cluster lifecycle/capability adapter, initially without unlink, followed only by a separately authorized test execution gate. No implementation or approval is inferred from this report. Budget €0 on existing M5/32 GB/macOS ARM64; static document/source review only, no cloud/paid service/new hardware, stress, storage test, process left running or Git commit.
