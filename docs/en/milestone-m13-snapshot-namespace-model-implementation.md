# M13 Phase M.2 — Abstract snapshot/namespace model

[Index](README.md) · [Italiano](../it/milestone-m13-snapshot-namespace-model-implementation.md) · [Ratified M.1a contract](milestone-m13-snapshot-namespace-crash-model.md)

1 December 2026. **SNAPSHOT/NAMESPACE MODEL PHASE COMPLETED**, meaning model implementation and the bounded verification below. **This does not mean P1/P2 hold for every admitted image**: negative authoritative counterexamples are retained. Overall M13 is **PARTIALLY COMPLETED**; full T-016 has not passed. No macOS/APFS certification.

## Initial state, audit and ratification

The assignment cited `0e77abe`; the baseline actually verified is `03c5489`, `docs(storage): finalize proposed snapshot namespace crash semantics`, already including M.1a. Its predecessors are `0e77abe`, `cea50ad`, `f6e2b05`, `abd3dcf`. The resumed context still described two local M.1a documents: the diff against the actual baseline distinguishes those pre-existing appendices from the M.2 ratification additions alone. No reset/clean or overwrite of unrelated work. PROPOSED/PENDING APPROVAL labels in the historical M/M.1a account remain historical, as the new opening note explains.

Reviewed the IT/EN M.1a documents, roadmap, fault injection, testing strategy, original requirements and acceptance criteria, ADR-005/ADR-010 with ACCEPTED amendments, C-01/C-02/OQ-01/C-03, M13 residual matrix and B–L.3 contracts. Examined M12, codecs, macOS adapter, CURRENT selection and combined recovery, InstallSnapshot, compaction/live switch G, H.1/J, K and trigger L.3. Historical evidence is not counted as new model testing.

The project owner's explicit ratification is recorded in both contract documents and here, without rewriting accepted ADRs:

| Decision | Individual status | Ratified content |
|---|---|---|
| M-NS-01 | **ACCEPTED** | Immutable synchronized prefix; length `n..m`; uncertain bytes written/zero, independent per object; new-file/append-only |
| M-NS-02 | **ACCEPTED** | Exact M.1a A/B relations, create q, interrupted/uncertain rename, name–inode aliases and parent checkpoints |
| M-NS-03 | **ACCEPTED** | Separate primitives and aggregate outcome; checkpoints survive Close/validation errors; causal H.1/J cleanup and quarantine |
| MNS-COMMON-v1 / MNS-A-v1 / MNS-B-v1 | **Approved abstract specifications** | No new persistent version, physical guarantee or policy change |

**Gate 1: MODEL CONTRACT VERIFIED**, before implementation. Complete byte relation; implementable A/B; distinguishable invocation/results; successful Sync not hidden; defined parent/inode/alias dependencies; verifiable P1/P2; explicit contractual exclusions; no UNSPECIFIED within the approved domain; versioned extension possible without reinterpreting M12 events or adding node formats. None of the three ratified choices needed changing.

## Architecture and M12 compatibility

The extension is in `internal/faultsim/`: [types](../../internal/faultsim/namespace_types.go), [state and crash](../../internal/faultsim/namespace_state.go), [execution/replay](../../internal/faultsim/namespace_runner.go), [witness search](../../internal/faultsim/namespace_explore.go), [oracle](../../internal/faultsim/namespace_oracle.go) and [tests](../../internal/faultsim/namespace_test.go).

It reuses Trace, digest, strict JSON decoding, source identification, errors/bounds and M12 first-divergence comparison. The only `runner.go` change extracts that comparison into a shared function, retaining its error text and index. WAL v1 events, PRNG/draw tape, seed, ordering, parser, CLI and M12 fixture remain unchanged. New `manifest_version=2` envelope, harness `quorumkv-m13-namespace-v1`, explicit profiles, no APFS default. The seed is recorded; new choices are explicit deterministic assignments, not new draws from the v1 PRNG.

Each inode has stable identity/type/parent/permissions and its own visible bytes; each directory has a visible map, durable checkpoint and ordered pending operations. Synchronized length, namespace, active syscall, known/uncertain errors, publication, writer opening/adoption, old-writer closure, core handoff, terminal state, planning/revalidation/retirement and synthetic pins/writers/publications are separate. Initial objects are synchronized. Acquisitions are serial harness events, not evidence of a runtime fence or quorum.

The model opens no listener and invokes no GC executor. It adds no Store, codec or command interpreter. Real filesystems appear only in temporary comparison copies; everything else runs in memory.

## Bytes, namespace and primitives

`SystemCrashModel`: each file has `n<=length<=m`, preserving `w[:n]`; each remaining byte is written data or zero. Length and hole choices are independent per inode; no in-place overwrite. A full representation with an invalid CRC is still decoded and recorded negative. An incomplete tail admitted by Replay is separate and may be repaired only on the real copy by the existing policy; a complete invalid frame is never repaired.

File.Sync guarantees bytes/length only. DirSync guarantees the directory's whole visible map and absorbs preceding operations on that parent; it does not synchronize children. Subsequent operations affect only their names. Close and validation add no barriers. The pool may retain orphan inodes: they do not establish P1.

For same-parent rename `s=u,t=v`, q comes from a checkpoint or pending create. In A, r=0 yields `(q?u:-,v)`, r=1 yields `(-,u)`. In B: `src=u` only if q=1 and a=0; `dst=u` if c=1, otherwise `-` if b=1, otherwise v; b=0 when v is absent. After successful DirSync only `(-,u)` remains. Installing the destination does not require the old source name to survive. Rename invents no inode or bytes.

Directory aliases share children and a single parent-inode; they are not copies. Regular-file link counts use distinct directory entries, whereas quotas and path traversal also count paths through aliases. The reader receives no new directory nlink restriction. Abstract aliases are not materialized with hard links: the result explicitly records this limitation.

`ProcessCrash` preserves bytes/names of completed operations without requiring Sync; active writes allow none/prefix/all and active rename allows before/after. It does not use B fragments. An uncertain create branches allocated/not allocated; a surviving reference requires an allocated inode. Unknown Sync branches checkpoint completed/not completed as a conditional fact, never a caller acknowledgement. No new I/O after an uncertain outcome; release Close is allowed after a known failure.

The trace separates invoke/result/state, call ID, Sync, Close, validation and aggregate result. Recovery outcome is separate from operation outcome: CURRENT can be durable while the aggregate failed and its owner is unusable.

| Matrix | Executed check |
|---|---|
| A | Successful Sync/Close, checkpoint retained |
| B | Successful Sync + failed or unknown Close; checkpoint retained, negative/uncertain operation |
| C | Failed Sync: no new guaranteed floor, optional survival still possible |
| D | Unknown Sync: both branches; no continuation |
| E | Error before Sync, no invented Sync |
| F | Successful unlink, error before barrier; presence/absence admitted |
| G | Successful DirSync, later error; guaranteed absence and quarantine |
| H | Successful Sync/Close, failed validation; checkpoint retained, no aggregate success |

## Cleanup and protection

The abstract predicate implements H.1 mathematical conditions: valid CURRENT-selected A, highest qualified earlier B, covered G, reconstructed-snapshot comparison, hard state and raw suffix including speculative entries, no incomplete tail, existing controls, no staging/unknown names/aliases, at most three generations. No new B fallback.

Planning requires known reference inventory and no incompatible writer/publication. Revalidation compares image and references; retirement repeats checks and excludes the protected set and pins on the generation **or its files**. A pin acquired after planning invalidates the plan; retirement prevents acquiring the candidate or its children, including already unlinked ones. No real deletion capability is produced.

Required order: `unlink G/wal → Sync G → unlink G/snapshot → Sync G → rmdir G → Sync root`. The second unlink requires already synchronized WAL absence; rmdir requires the checkpoint to be empty too. Before each barrier the relevant presence/absence can survive; afterward WAL, snapshot or G cannot reappear. If rmdir does not survive, G returns empty. A/B and controls remain intact. Error means stop/quarantine; after restart no old retirement can be reused and no automatic resumption starts. K's stopped/joined three-node/three-LOCK conditions remain in existing code: one abstract root does not prove them again.

## P1, P2 and independent oracle

P1 requires v2 identity/config and at least one recognized, reachable final or staging generation, a complete private pair, codecs/Replay and recovery at its own checkpoint. It need not cover the latest acknowledgements. Final and staging generations are listed separately. P2 reads **actual CURRENT**, checksum/hash/base/termS and its selected pair; no manifest rewriting, highest-ordinal selection or fallback.

The oracle receives image and external history, not q/r/a/b/c. It uses `ValidateManifest`, `SealSessionIdentity`, `DecodeSnapshot`, `wal.Replay`, `snapshot.RecoverCommitted`, the M02 applier and Capture/EncodeSnapshot. Known history contains PUT, DELETE, successful/failed CAS, CAS retry retaining its original result, read/noop and speculative suffix. KV, logical bytes and every client/sequence/fingerprint/kind/result/index are compared through the canonical image; a manual golden checks x=D, absent y, five sessions, original CAS/DELETE results and an independently fixed CAS fingerprint. Replay applies through C only, with `LastApplied=ScheduledApplyIndex=C`; raw C+1..N suffix comparison, no double apply or inferred quorum.

A second scenario captures S=6, then makes term 5/vote n3 and C=8/N=9 known through Sync before final preparation. The external floor is fixed at that Sync return, not from crash choices. Tested 54 cuts per profile/model combination; the new generation includes these facts, not just state at S.

`P2=>P1` is checked. P1=true/P2=false remains authoritative-negative; P1=false/P2=false remains material-negative. Expired budget or missing expected history is INCONCLUSIVE. Replay separately checks generation errors and the first error; a CRC fixture is not hidden behind a generic unavailable-generation message alone.

[AC-016](acceptance-criteria.md) says “Crash at every phase leaves at least one recoverable generation”; [T-016](testing-strategy.md) requires CURRENT and recovered generation per case. The text does not expressly decide whether complete staging satisfies AC-016: `acceptance_question_staging`, **unresolved acceptance question**. Staging-only is P1=true/P2=false; no automatic official success count and no criterion change.

## Replay, cutpoints and coverage

Each manifest contains scenario/seed, version/profiles/platform/toolchain/source, expected history and external floors, per-event hashed trace, cut, primitive invocations/results, pre-crash state with byte/namespace checkpoints and pending effects, choices, image, CURRENT, P1/P2, logical state, errors, operation outcome and hashes. Replay makes no new choices; first event divergence, then image/oracle comparison. New fixtures are [missing CURRENT B](../fixtures/m13-namespace-current-missing.json) and [invalid CRC A](../fixtures/m13-namespace-invalid-crc.json), both P1=true/P2=false, sealed and replayed in tests. Like M12, they are tied to the recorded toolchain/platform; they are not node formats.

Deterministic witness search at every cut, with an independent budget per cut and a callback emitting full evidence per image. It discards no duplicates as a state-space reduction; real comparison may reuse a result on a byte-identical complete image. No equivalence between different fragments is assumed.

| Scenario | Profile / crash | Planned/covered cuts | Generated/examined | P2 negative | Not materializable |
|---|---|---:|---:|---:|---:|
| Publication | A / Process | 50/50 | 366/366 | 0 | 0 |
| Publication | A / System | 50/50 | 370/370 | 0 | 0 |
| Publication | B / Process | 50/50 | 382/382 | 0 | 0 |
| Publication | B / System | 50/50 | 394/394 | 12 | 9 |
| Cleanup | A / Process | 16/16 | 66/66 | 0 | 0 |
| Cleanup | A / System | 16/16 | 72/72 | 0 | 0 |
| Cleanup | B / Process | 16/16 | 66/66 | 0 | 0 |
| Cleanup | B / System | 16/16 | 72/72 | 0 | 0 |

Total for these eight searches: **1788 examined images/assignments**, 264 covered cut configurations, 0 eliminated for equivalence, 0 scheduled witnesses omitted by the budget. Counters include duplicates: **not** 1788 distinct states or the complete universe. Publication: 46 distinct complete images materialized and 2 distinct alias images checked abstractly only; cleanup: 4 distinct complete images materialized. The 9 non-materializable occurrences include abstract-positive directory aliases and CURRENT aliases rejected for nlink.

Bounds: one root, ≤3 generation identities, ≤24 initial inodes, ≤256 events, initial data+writes ≤64 KiB, reference ≤64 KiB, ≤32 entries, ≤16 expected images, ≤32 external floors, depth ≤8, traversal ≤4096 paths, manifest ≤10 MiB. Search ≤64 witnesses/cut; test timeout 45 s per context. Single-axis search and some multi-file combinations, **not an exhaustive Cartesian product**: all unsampled combinations remain unexplored, with no global cardinality asserted. A budget-1 test records omitted witnesses without turning them into PASS. Only the small three-nonzero-byte tail is exactly enumerated: 15 length/zero alternatives.

## Counterexamples and negative controls

- **Additional B states:** removing old CURRENT without installing the new one, or CURRENT/CURRENT.tmp aliases with nlink=2; P1=true/P2=false. All 12 occurrences remain `SENSITIVITY_COUNTEREXAMPLE`, never PASS. A must pass with the same non-namespace choices before this label is used; a common failure is not downgraded to sensitivity. Fixture: cut 40, create call 30=1, rename call 40 mask=2, seed 13.
- **Common to A/B:** unsynchronized WAL write; full length with a zero in an uncertain payload byte yields invalid CRC. P1=true from other generations, P2=false for the selected one, `FAIL`. A fixture: cut 2, inode 18, length 512, zero offset 460; no frame repaired and no rejected entry applied. The test also covers two non-contiguous holes in both profiles and distinguishes incomplete tail/full survival. This is neither invented external corruption nor an observed APFS failure.

Universal authoritative properties are not proved: the second case is a counterexample admitted even in A. Production is not patched and the approved relation is not restricted to erase it. A passing negative test checks detection, **not** the durability of its negative image.

| Required control | Detection |
|---|---|
| 1 CURRENT→missing generation | P2 false, independent P1; real reader rejects |
| 2 CURRENT→incomplete generation | Selected pair rejected |
| 3 Required WAL deleted | P2 false; protected WAL prevents retirement |
| 4 Regressed hard state | New external floor fails despite decodable files |
| 5 Rename promoted without barrier | A/B relations enumerated; forged image diverges from replay |
| 6 Synchronized absence resurrected | Checkpoint retains absence; forgery detected |
| 7 File.Sync treated as DirSync | Loss-prone name despite guaranteed bytes; forgery diverges |
| 8 DirSync treated as File.Sync | Guaranteed name with uncertain bytes; forgery diverges |
| 9 Failed Close cancels successful Sync | Checkpoint retained; forged image diverges |
| 10 Speculative entry applied | State reconstructed beyond C rejected against external history |
| 11 CAS result lost | Missing session detected despite identical KV |
| 12 Automatic B fallback | Valid B remains P1 diagnostic; invalid CURRENT cannot pass P2 |

Controls 5–9 also check the generator/replay, alongside the logical oracle: the latter alone cannot prove that an image is admitted by the survival relation. No intentional production bug.

## Executed verification and corrections

Executed gofmt; `go vet -p=1 ./...`; `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; verbose Namespace tests; `go test -p=1 -count=1 ./...` for M01–M12 and M13 A–L.3; v2, codec/snapshot/session checks, saved M12 fixture and two new replays; Python canonical verifier, dependencies, diff and IT/EN documents. Go 1.27.4, darwin/arm64; temporary cache, GOMAXPROCS=2, dependency networking disabled. Listener regressions required the authorized environment for loopback connections; the initial restricted attempt failed `bind: operation not permitted`, not a storage property.

The first race run over all faultsim reached the publication search's 20 s timeout (no race reported): it is not counted as PASS. Per-context timeout increased to 45 s and targeted `go test -race -p=1 ./internal/faultsim -run 'Namespace|SavedManifestFixtureReplay' -count=1`: **PASS**, 161.9 s. No model threshold/guarantee changed for this test-budget limit.

Real comparison: all distinct materializable images in the two witness searches are written into temporary 0700 roots with 0600 files, without hard links or rewriting CURRENT. Actual `OpenSnapshotSessions` plus recovery/capture agree on P2, logical state, C/N/term/vote and permitted tail repair. Negative copies with full invalid CRC data are rejected. Real comparisons also cover the five structural/hard-state negative cases, four WAL witnesses in both profiles, and publication with post-capture floors. This is not a system crash: synthetic images are copied while the kernel remains alive.

Extension issues found and corrected: IDENTITY dependency in P1 too; allocated/not allocated unknown create; CRC error retained in diagnostics; incomplete tails rejected for GC qualification; second unlink/rmdir checkpoint guards; child-file pins as well as directory pins; separation of operation errors and P2; detection of altered re-sealed replay. The model introduces no fixes to production paths. No real-reader divergence was found on materialized images; declared counterexamples and limitations remain, rather than being erased by verification.

## Final gates, residuals and scope

| Item | Final status |
|---|---|
| Gate 1 | MODEL CONTRACT VERIFIED; three decisions and three profiles ACCEPTED within abstract scope |
| Gate 2 | Implementation and bounded verification completed; negative P1/P2 results retained; no universal durability proof |
| Phase M.2 | SNAPSHOT/NAMESPACE MODEL PHASE COMPLETED for the documented model and controls |
| Overall M13 | PARTIALLY COMPLETED |
| C-01/OQ-05 | Existing conformance confirmed; original canonical formats/fixtures unchanged |
| C-02/OQ-01 | Overall CONDITIONALLY READY; new abstract and real-copy evidence, no verified hardware durability |
| C-03 | Overall CONDITIONALLY READY; preservation/sessions and ordering checked within scope; no new distributed closure |
| T-015 | Overall OPEN/PARTIAL, prior evidence retained |
| T-016/AC-016 | OPEN/PARTIAL; bounded search, A/B counterexamples, unresolved staging acceptance; no official completion |
| T-026 | OPEN/PARTIAL; no new RAM/CPU/SSD measurements or replacement benchmark report |
| M14 | NOT STARTED |

No new M-NS choice is needed to run the model. Any full acceptance still requires evaluating the official staging question, common and sensitivity counterexamples, further unexplored combinations or proved equivalences, and missing physical evidence. Fallback, format changes, narrowing declared supported failures or APFS guarantees are not authorized as automatic resolutions. Further work needs a separate assignment: model, tests and reports stop here.

Final Git HEAD `03c5489`, no commit made. Changes: six faultsim namespace files, shared comparison in runner, two new replay fixtures, these IT/EN reports and two ratification notes in M.1a documents. ADRs, roadmap, official criteria, dependencies, previous fixtures, codecs, startup, client APIs, H.1/J, runtime GC and trigger L.3 unchanged. No cluster left running.

Additional budget **€0**: small mostly in-memory data, limited temporary copies, no services, downloads, cloud, containers/VM/GPU, massive benchmark, OS crash or physical power interruption. Verification does not measure physical APFS/SSD behavior. Stopped after these reports, without a Git commit.
