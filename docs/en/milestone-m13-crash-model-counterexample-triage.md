# M13 Phase M.3 — Counterexample triage and AC-016 acceptance

[Index](README.md) · [Italiano](../it/milestone-m13-crash-model-counterexample-triage.md) · [M.2](milestone-m13-snapshot-namespace-model-implementation.md) · [Ratified M.1a contract](milestone-m13-snapshot-namespace-crash-model.md)

1 December 2026. **COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED.** The CRC case is **B — Expected fail-closed recovery** in the M.3 assignment taxonomy. No safety violation of guaranteed data/votes, model defect or oracle defect is confirmed in the analyzed cases. P2 remains false in negative images: availability/authoritative recovery has not passed. M13 remains **PARTIALLY COMPLETED**, full T-016 OPEN/PARTIAL. This triage does not change M.2 negative results.

## Baseline, sources and executed work

Initially clean Git, actual HEAD `e536cd6` (`test(storage): model snapshot namespace crash outcomes`); predecessors `03c5489`, `0e77abe`, `cea50ad`, `f6e2b05`. The owner has already committed M.2: no pending local M.2 changes to fix or overwrite. The previous report's `03c5489` HEAD is historical. No reset/clean or commit here.

Audit of IT/EN roadmap, T-016/AC-016, testing strategy, fault injection, M.1a/M.2; ADR-005/ADR-010 and ACCEPTED amendments, C-02/C-03, M13 residual matrix. Re-examined namespace generator/state/replay/oracle, fixtures and negative controls, WAL frames/Replay, combined recovery, CURRENT/manifests, single publisher, writer handoff and H.1/J/K constraints. Roadmap/test/fault/ADR texts are unchanged between `03c5489` and HEAD. Historical appendices do not revoke later amendments.

M-NS-01/02/03 and MNS-COMMON-v1/MNS-A-v1/MNS-B-v1 remain ACCEPTED as abstract specifications: immutable synchronized prefix, uncertain bytes written/zero, separate namespace, exact A/B relations, barriers retained after aggregate errors. No new assumption, generator filtering or physical APFS property.

Replay executed **before** analysis/minimization; original fixtures never rewritten. Repository command: `go test -p=1 ./internal/faultsim -run 'NamespaceSavedReplayFixtures|NamespaceFullCRCAndIncompleteTail' -count=1 -v`, PASS. Includes incomplete tail, complete valid frame, complete invalid CRC and non-contiguous holes in both profiles.

Additional diagnostics only in a temporary `/tmp` test loaded with `go test -overlay=/tmp/quorumkv-m3-overlay.json -p=1 ./internal/faultsim -run '^TestM3TargetedDiagnostics$' -count=1 -v`, PASS. No repository Go file added/modified. Reuses existing APIs/builders and current decoders/recovery without changing semantics. Final execution: 25 diagnostic records, without WalkNamespace or re-running the 1788 assignments: 23 manifests replayed identically, one guaranteed-prefix comparison and one staging-only probe. Materializable copies use private temporary roots; aliases are not materialized. Temporary diagnostic output `/tmp/quorumkv-m3-diagnostics.json`; required facts and procedure are recorded here without depending on retaining those temporary files. Actual ENOENT errors are normalized by omitting the temporary pathname.

## Case register

Local triage labels, not new requirements or ADRs. All scenarios use seed **13**, harness **quorumkv-m13-namespace-v1**, envelope **2**, common **MNS-COMMON-v1**, crash **SystemCrashModel**. No replay divergence: the column records the first negative recovery result, not a divergence from the fixture.

| Case | Profile / cut | First negative result | P1 | P2 | M.3 classification / invariant | T-016 consequence |
|---|---|---|---|---|---|---|
| CRC-A13, invalid-crc fixture | A, cut 2; earliest possible cut 1 | DecodeFrame: checksum mismatch at offset 436; Replay returns no usable state | true | false | **B — Expected fail-closed recovery**; guaranteed prefix/vote/commit preservation and no speculative apply respected | Counterexample to total authoritative recovery, not PASS; material final generation remains elsewhere |
| CURRENT-B13-2 | B, cut 40/41/42, mask 2 | Missing CURRENT; tmp present | true | false | **B**, namespace sensitivity; no alternative authority invented | Positive material existence; negative ordinary recovery |
| CURRENT-B13-3 | B, cut 40/41/42, mask 3 | Both CURRENT and tmp absent | true | false | **B**, namespace sensitivity; previous checkpoint changed only by an actually invoked rename | As above |
| ALIAS-CURRENT-B13 | B, cut 40/41/42, mask 4/6 | unsafe CURRENT, abstract nlink=2 | true | false | **B**, abstract fail-closed regular-file constraint; no physical defect demonstrated | Authoritative-negative, not materialized |
| ALIAS-DIR-B13 | B, cut 26/27/28, mask 4 | No error; directory aliases share children | true | true | No demonstrated violation; positive structural control, abstract only | Not a P2 counterexample; not real APFS evidence |
| STAGING-ONLY | Diagnostic probe, not replay of a publication crash | CURRENT references absent final name; only complete gen-3.tmp remains | true | false | Acceptance decision pending; reader correctly rejects | Cannot automatically count as positive AC-016 |

The twelve negative B occurrences are **three distinct complete images**, checked by image hashes, not twelve different failures: mask 2 at three cuts; mask 3 at three cuts; masks 4/6 at three cuts. Their hashes are respectively `c5b4351596273a2d637e00395d9cb5aba989c68caed83222e95aa0907310aeb5`, `a0feeb1e17c60a46a88aecb58d5d8eac857d6b1e8a11f83ef4ed5eb64a6a4e7f`, `58a68ca75ce75ecffb82a1d4311e45d1d54ed95e0569555881569f4e943f9286`. Traces/choices remain distinct; no retrospective reduction of M.2 coverage.

Other negatives: the CRC witness with two non-contiguous holes, common to A/B, has the same cause but a distinct byte choice; it remains negative. M.2's twelve oracle negative controls (deleted WAL, regressed floor, speculative apply, lost CAS result, fallback, etc.) deliberately forge inputs to verify detection; they are not twelve new observed protocol violations. M.2's nine non-materializable occurrences include **six negative CURRENT aliases and three positive directory aliases**. No other negative class appears in the eight documented M.2 searches; this asserts nothing about unexplored combinations.

## CRC-A13: byte-level reconstruction

[Unchanged fixture](../fixtures/m13-namespace-invalid-crc.json), case SHA `2cf014cd84e087f0fe0f884cb0defe1f5c6250374ff2676617ca1bf0bb706660`. Canonical CURRENT inode 3 selects **gen-3**, snapshot inode 17 at S=6/termS=2; WAL **gen-3/wal**, inode **18**. Root: CURRENT→3, IDENTITY→2, LOCK→4, gen-1→10, gen-2→13, gen-3→16. No rename/unlink or barrier failure in the minimal trace.

Initial state: synchronized WAL length **436** bytes. Complete fixture trace: event 1/call 1 `write.invoke` with 76 bytes; event 2/call 1 `write.result success`, Written=76. Cut 2 follows the return, before any File.Sync of the new frame; no active/uncertain primitive at this cut. Successful barriers: initial baseline barriers; failed barriers: none; following Sync: **not invoked**, not failed. Choice `Data[18]={Length:512,Zero:[460]}`, no namespace choice.

| Frame | Offset / size | Original content | Guarantee at cut |
|---|---|---|---|
| seq 1 | 0 / 95 bytes | C=6, hard state term=4/vote=n2 | Fully synchronized |
| seq 2 | 95 / 341 bytes | Entry 7 PUT speculative=BAD, 8 read, 9 noop; C=6 | Fully synchronized, entries 7..9 not committed |
| seq 3 | 436 / 76 bytes | Only hard_state term=5/vote=n3 | All 76 bytes written, none guaranteed by a new Sync |

Zero-based half-open ranges: guaranteed `[0,436)`, uncertain `[436,512)`. Seq3 header `[436,460)`, payload `[460,512)`, stored CRC `[456,460)`. Original and surviving hexadecimal header:

`5157414c000100010000003400000000000000039120ae07`

Magic QWAL, version 1, kind 1, declared payload **0x34=52** bytes, sequence **3**, frame **24+52=76** bytes. Original payload: `{"hard_state":{"current_term":"5","voted_for":"n3"}}`. Post-crash length remains all 512 bytes; the only change is offset **460**, frame-relative **24**, from **0x7b** (`{`) to **0x00**. Seventy-five original bytes of the new frame and one zero remain. No guaranteed-prefix byte changes.

CRC32C over header[:20]+payload, also independently calculated with reflected Castagnoli polynomial 0x82f63b78: stored **0x9120ae07**, recomputed original **0x9120ae07**, recomputed survivor **0x6315c9ea**. Stored CRC is intact; payload differs. Frames1/2 retain CRC **0x86ff60d2** and **0x748ea0d7**. No declared byte is missing: **complete invalid frame**, not an incomplete tail.

Real decoder: `storageformat: checksum mismatch`; `wal.Replay`: `wal: corrupt or inconsistent persistent state` plus checksum mismatch, with State.Sequence=0 in the error response: the reader exposes no usable prefix state. `OpenSnapshotSessions` on the unmodified negative-image copy rejects with the same error; RecoverCommitted receives no valid authoritative state and applies nothing. A physically incomplete tail, checked separately by the existing test, follows the existing limited repair policy instead. No relabeling of complete corruption as incomplete tail.

The earliest cut that **can** produce the same image is cut 1: an active write with survival of all actually written bytes. Explicitly reproduced in A and B; saved cut 2 also proves successful write return. The error does not depend on rename crash atomicity and is not downgraded to B sensitivity.

### Guaranteed history and safety conclusion

External floor at cut: **term=4, vote=n2, C=6, N=9**. The new frame contains no entry or commit checkpoint: only **unsynchronized** term=5/vote=n3 metadata, with no guaranteed success token/vote response in the trace. Calling it a committed or speculative entry is incorrect: it is a hard-state transaction with uncertain persistence. Speculative log suffix 7..9 is in already-synchronized frame2, but is not applicable because C=6.

Snapshot S=6 and prefix `[0,436)` retain required history: PUT, DELETE, successful/failed CAS and CAS retry with original result. Separate diagnosis on a **fresh copy containing only the known guaranteed prefix**: real Replay and recovery reconstruct the exact reference, C=6/N=9, term=4/vote=n2, LastApplied=ScheduledApplyIndex=6; complete canonical KV/session comparison matches, x=D/y absent, no entry 7..9 applied. This is not fixture repair, startup policy or permission to truncate invalid CRCs. Boundary 436 is known to the experiment, **not** a new persistent marker available to ordinary recovery.

Thus confirmed history is **materially retained**, but **not returned by the authoritative path on the entire negative WAL**. P1=true also through complete gen-1/gen-2; P2=false for selected gen-3. No cluster-wide committed-data loss, regression of a guaranteed vote or wrong apply is demonstrated: this root proves no quorum. Classification **B — Expected fail-closed recovery**, not A/C/D/E. It remains an actual model counterexample to the stronger property “authoritative recovery is always available for every admitted SystemCrashModel image”; not an automatic AC-016 PASS.

## Missing CURRENT and aliases: minimal causal sequence

[Missing-CURRENT fixture](../fixtures/m13-namespace-current-missing.json), case SHA `a4fece005d4e41961d740386de758f57b6d16d0659c3ef5dd06c1add8a58f271`. Before publication, durable CURRENT→inode 3 selects gen-2, S=4/C=6/N=9. New gen-3 uses directory inode 30, snapshot 31, WAL 32; both File.Sync/Close/validate succeed and staging DirSync call24 succeeds. Generation rename call26 succeeds, root Sync call28 succeeds at cut29: complete final gen-3 is guaranteed, old CURRENT still authoritative.

From that checkpoint, exact remaining sequence: create CURRENT.tmp call30; write call32; File.Sync call34; Close call36; validate call38, all invoke/result success; rename CURRENT.tmp→CURRENT call40 invoked. CURRENT.tmp inode **33**, 237 complete synchronized bytes; its root name is not yet guaranteed. Cut40 is the active invocation; cut41 includes successful rename return; cut42 includes only invocation of following root DirSync call42, using its not-completed branch. No known failed result. At cut40 final root Sync is uninvoked; at cut42 it is uncertain, not known successful. Operation/publication success/writer handoff is not reached at any of the three cuts.

q=1 is selected from pending create with `Namespace[30]=1`, not inferred from File.Sync. Call40 in B uses mask `a+2b+4c`:

| Mask | a,b,c | Namespace CURRENT.tmp / CURRENT | Consequence |
|---|---|---|---|
| 2 | 0,1,0 | 33 / absent | Source survives, old CURRENT removed, new one not installed |
| 3 | 1,1,0 | absent / absent | Both names absent |
| 4 or 6 | 0,0,1 or 0,1,1 | 33 / 33 | Two entries to **one** manifest, not two contents |

Missing CURRENT: oracle `missing CURRENT`; real reader `ErrNotInitialized`/ENOENT, without bootstrap or fallback. Old manifest inode3 is orphaned in the pool; gen-2 and gen-3 are both recoverable at their C=6, as is gen-1. No generation is automatically selected. P1=true/P2=false.

CURRENT alias: unchanged manifest bytes nominally reference gen-3; two distinct regular-file entries give nlink=2. Oracle fails `unsafe CURRENT` **before** setting Selected; Selected is empty, not successful recovery from gen-3. This matches `storagefs.regular` for regular files. No hard link created, no real recovery claimed for this layout; abstract verification only. P1=true/P2=false.

In A, with identical pre-crash facts and no final barrier, rename is before/after: valid old CURRENT or valid new CURRENT; neither missing selector nor selector alias. Additional images are B sensitivity, not A counterexamples or observed APFS failures. The four masks were also reproduced at cut43, after **successful root Sync result**: all P1/P2 true, CURRENT→33 without tmp. The barrier absorbs preceding alternatives; no successful checkpoint is undone.

Directory alias: create call2 q=1 and generation rename call26 mask4 at cuts26/27/28 produce gen-3.tmp→30 and gen-3→30, parent inode1, shared snapshot31/WAL32 children. Each child file has one entry despite two reachable paths; quota traverses both paths. CURRENT remains old inode3 selecting valid gen-2: **P1=true/P2=true**. No invented directory nlink check; B-coherent image, not materializable with allowed primitives. Missing physical verification remains explicit even for this abstract-positive outcome.

## AC-016: text, terminology and unratified proposal

Official IT [AC-016](../it/acceptance-criteria.md): “Crash a ogni fase lascia almeno una generazione recuperabile.” Procedure: stop every publication/cleanup cutpoint; evidence CURRENT and recovered generation per case. [T-016](../it/testing-strategy.md): “Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.” EN [AC-016](acceptance-criteria.md): “A crash at every phase leaves at least one recoverable generation”; [T-016](testing-strategy.md): “Stop at every generation publication/cleanup cutpoint.” No text changed.

| Term | Meaning in existing contracts |
|---|---|
| Generation | Directory identity with coherent snapshot/WAL pair, required identity/profile/dependencies; name alone proves no validity |
| Staging | Construction gen-N.tmp, not published through CURRENT |
| Final | gen-N after rename; final name alone gives neither authority nor Sync proof |
| Complete | All necessary files/bytes present; codecs/identity/CRC may still fail |
| Validated | Checks pass on read bytes; validation is not a barrier |
| Materially recoverable | Reachable pair passing codecs/recovery at its own checkpoint: P1 includes final and qualified complete staging |
| Selected | Name in actual valid CURRENT; referencing an invalid pair does not make it recoverable |
| Authorized for recovery | Only valid CURRENT selection with all required constraints/history: P2, never staging or archive B at reader discretion |

**A — qualified finals only:** consistent with reader-selectable names, but AC-016's material statement does not expressly exclude staging. **B — qualified complete staging as material existence:** consistent with approved P1 and common codecs; implies neither publication nor ordinary recovery. **C — two distinct properties:** best supported by M.1a/ADRs/T-016 together, preserving P1/P2 without unjustified equivalence. It does not by itself settle official staging counting.

**Proposed clarification — PROPOSED / PENDING APPROVAL**, one acceptance package, no new ADR/normative ID: “Record material existence (P1) and authoritative recovery (P2) separately. For AC-016's material clause alone, count a final **or staging** generation only if complete, reachable and qualified with every dependency at its own checkpoint, recording its class. For full T-016 acceptance, independently check CURRENT and guaranteed history; P1 never replaces P2 and fail-closed never turns negative P2 into PASS. Explicitly document crash-model scope and counterexamples without inferring physical guarantees.” Recommendation: **C with explicit B material contribution**. The owner may approve, revise toward finals-only A or reject. Until ratified, staging-only remains unresolved and not official positive evidence.

The M.2/M.3 staging-only probe checks this distinction; it **does not** prove durable final generations disappear during actual publication: final names were removed to construct a diagnostic image, not replay a crash of the approved trace. Publication replay retains guaranteed previous finals. Actual negative CRC/CURRENT cases contain qualified finals, so the staging question **changes neither** their true P1 nor false P2. The material property is satisfied for those images; full T-016 acceptance remains open.

## Technical options considered, without implementation

| Option | Assessment limited to available evidence |
|---|---|
| Add/move WAL Sync | Writer already performs write→Sync→success; the pre-Sync cut remains. Adding the same barrier after write or moving namespace barriers does not fix CRC |
| Change CURRENT publication | Does not fix active-WAL CRC after publication. B's pre-root-Sync cut still needs assessment; no invented physical solution |
| Persistent layout or uncertain-tail separation | Possible future design for stronger recoverability; needs a verifiable durable boundary, hard-state/ack/crash rules and compatibility. No format choice here |
| Ignore CRC / truncate complete frame | **Not recommended**. Restart reader lacks model n=436; it could remove a guaranteed vote/commit. Prefix diagnosis does not authorize this policy |
| Conservative rejection | Already correct and retained; protects safety, does not alone satisfy availability/authoritative recovery |
| Clarify acceptance contract | Priority: distinguish properties and required evidence, never remove images or narrow the generator |
| Oracle-only correction | No demonstrated defect: false P2 and FAIL/sensitivity distinction are consistent. M.3 taxonomy is additional analysis, not a result change |

No production safety correction is confirmed necessary for the studied cases. If total authoritative recovery for all these SystemCrashModel images were required, the counterexamples would prevent simple acceptance: a later specific design would be needed. No B fallback proposed.

## Coverage and updated residual analysis

M.2 figures remain **historical and not fully re-run**: publication 50 cuts × four profiles/models, cleanup 16 × four; 1788 assignments (1512 publication +276 cleanup), none eliminated for equivalence, no scheduled-list witness omitted. Not the byte/namespace Cartesian product; ≤64 KiB data, ≤3 generations, ≤256 events, ≤64 witnesses/cut, ≤10 MiB manifest bounds remain. M.2's 46+4 real comparisons of distinct images and negative tests do not become exhaustiveness. M.3 replays cover only the targeted cases above, not new general coverage percentages.

| Item | Retained evidence / residual after M.3 |
|---|---|
| Abstract T-016 residual | Implemented model, reproduced/classified cases; separate P1/P2, negative CRC/namespace cases retained. Unexplored combinations/unproved equivalences and acceptance criteria still pending |
| Full T-016/AC-016 | OPEN/PARTIAL: decide clarification, verify complete M13 lifecycle matrix and supported crash scope. Safe rejection is no proof of operational recovery |
| C-01/OQ-05 | Existing conformance confirmed; no original encoding/fixture changed |
| C-02/OQ-01 | CONDITIONALLY READY: historical primitive/process evidence not invalidated; close M13 lifecycle evidence/limits without treating A/B as APFS facts |
| C-03 | CONDITIONALLY READY: studied KV/session/hard-state retention, no improper apply; integrated trigger/handoff/install/cleanup acceptance and combined cases remain separate |
| T-015 | Overall OPEN/PARTIAL; prior A–K/L.3/M.2 evidence retained, integrated lagging-follower/chunk-retry/term-change/epoch review still required |
| T-026 | OPEN/PARTIAL; M13 quota/peak/lifecycle acceptance outstanding, RAM/CPU report and limited measurements remain M15, no early benchmark |
| M13 | PARTIALLY COMPLETED; concurrent GC is not invented as a requirement. Controlled H.1/J/K retained; L.3 trigger already implemented, not reopened as “unimplemented” from historical L matrix |
| M14 / M15 | General checker/safety/linearizability and offline work remain M14; comparative measurements/reports remain M15. Neither started |

**One minimum priority next intervention:** human decision on the proposed AC-016/T-016 clarification above. It determines acceptance, retains verified facts and prevents decoder/writer changes without demonstrated necessity. It is not a simultaneous proposal to change multiple subsystems.

## Final status and scope

**COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED.** No correctness issue confirmed under the safety contract applicable to analyzed cases; negative authoritative recovery remains open in the listed images. Outstanding: staging/acceptance decision, further evidence within the bounded domain and unverified platform limits; no new physical guarantee.

Final Git HEAD **e536cd6**, unchanged; only two new IT/EN reports, no change to code, tracked tests/fixtures, oracles, generator, M.2, ACCEPTED ADRs, criteria, roadmap, GC or startup. Diagnostics only in temporary files outside the repository; no commit. Additional budget **€0**, offline, Go 1.27.4 darwin/arm64, GOMAXPROCS=2, small data, no cluster, service, cloud, stress, large WAL, OS crash or power loss; no process left running.
