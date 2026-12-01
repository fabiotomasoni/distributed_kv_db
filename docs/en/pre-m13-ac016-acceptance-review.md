# M13 Phase M.4 — AC-016 acceptance clarification proposal

[Index](README.md) · [Italiano](../it/pre-m13-ac016-acceptance-review.md) · [M.3 triage](milestone-m13-crash-model-counterexample-triage.md) · [M.2 model](milestone-m13-snapshot-namespace-model-implementation.md)

**M.5 ratification — 1 December 2026: ACCEPTED.** Explicit owner approval: **AC16-01** accepts Counting (C with qualified finals only for the literal clause); **AC16-02** accepts Separation (distinct P1-material, P1-final, P2-authoritative and safety); **AC16-03** accepts Outcomes and profiles (PASS/FAIL/INCONCLUSIVE by property/domain, no fail-closed or physical promotion). Original AC-016 text check passed: no express staging-counting obligation; official text and other contracts unchanged. Diagnostic clarification/reporting only, no persistent protocol change or T-016/M13 closure. Alternatives and rationale below retained as proposal history; subsequent PROPOSED/PENDING APPROVAL wording is historical. [M.5 report](milestone-m13-ac016-acceptance-reporting.md).

1 December 2026. **AC-016 ACCEPTANCE PROPOSAL READY FOR HUMAN APPROVAL.** All additional acceptance rules below are **PROPOSED / PENDING APPROVAL**, not ACCEPTED. Official AC-016/T-016 text, M-NS decisions, model, oracles and recovery remain unchanged. M13 remains **PARTIALLY COMPLETED**.

## Baseline and authority of sources

Actual initial HEAD `e536cd6`, followed by `03c5489`, `0e77abe`, `cea50ad`, `f6e2b05`. Initially only the two untracked IT/EN M.3 reports existed: preserved byte for byte. M.2 is already in the baseline; M.3 remains **COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED**. No human approval of its clarification is present. No reset/clean or commit by this agent.

During M.4, HEAD advanced externally to `d9652a5`, `docs(storage): document crash model counterexamples and AC-016 gap`, recording those same M.3 reports. Their contents and the other preserved source documents/fixtures are unchanged, verified by hashes. This is a history update, not acceptance approval or an agent commit; no working content was overwritten.

Review sources: IT/EN roadmap, official AC-016/T-016 definitions and test/fault strategies; ADR-005/ADR-010 with ACCEPTED H.1/J, ratified M-NS-01/02/03 and MNS-COMMON-v1/MNS-A-v1/MNS-B-v1 profiles; bilingual M.2/M.3 reports, M13 residual matrix and C-01/C-02/C-03 gates. Also checked [oracle](../../internal/faultsim/namespace_oracle.go), [manifests](../../internal/storageformat/manifest.go), [snapshots](../../internal/storageformat/snapshot.go), [WAL Replay](../../internal/wal/reader.go), [actual opening](../../internal/wal/open.go), [combined recovery](../../internal/snapshot/recovery.go), [publisher](../../internal/snapshot/persistence.go) and [writer handoff](../../internal/wal/snapshot_transition.go). Accepted decisions and contracts prevail; historical notes do not revoke later amendments.

M.4 is documentary/static work: no Go test, new enumeration or replay executed. M.2/M.3 replays and real comparisons are identified prior evidence, not new runs. No instrumentation change is needed to derive the required implications.

## Official text and separate levels

[AC-016](acceptance-criteria.md), AC-016 row: “A crash at every phase leaves at least one recoverable generation.” Procedure: “FR-016 / T-016. Stop at every generation publication/cleanup cutpoint.” Evidence: “CURRENT and recovered generation for each case.” [T-016](testing-strategy.md), T-016 row, repeats the same procedure/evidence. IT: “Crash a ogni fase lascia almeno una generazione recuperabile.” These texts remain unchanged.

1. **Literal clause:** existence of at least one recoverable generation; it does not say it must be CURRENT-selected or explicitly settle staging eligibility.
2. **Already approved recovery contracts:** CURRENT is the sole ordinary authority; identity/codec/hash/base/WAL checks, committed history/sessions, guaranteed term/vote and unapplied speculative suffix. Archive B is not fallback. Existence does not prove these contracts.
3. **Proposed additional classification:** P1-final and separate reporting of literal existence, diagnostics, safety and authoritative recovery. No new format or replacement of P1/P2.
4. **Choice requiring approval:** count only qualified final generations for the literal clause, retaining qualified staging as diagnostic evidence. This is a substantive restrictive clarification relative to the staging-inclusive reading, not an already authorized editorial correction.
5. **Potential new requirements:** demanding P2 for every SystemCrashModel image or promising physical APFS crash atomicity would be a further decision, not contained in AC-016's single sentence. Neither is introduced here.

## Reconstructed terminology

DEFINED means an existing rule; DERIVABLE a direct consequence; AMBIGUOUS needs explicit qualification. Sources are the [ratified contract](milestone-m13-snapshot-namespace-crash-model.md), [storage](storage-and-recovery.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), H.1/J and cited code.

| Term | Status | Meaning and limit |
|---|---|---|
| Generation | DEFINED | Identified directory with coherent snapshot/WAL pair and required identity/profile dependencies; name or ordinal alone proves no validity |
| Staging generation | DEFINED | Construction binding gen-N.tmp, not an ordinary startup source |
| Final generation | DEFINED | Canonical gen-N binding after rename; not equivalent to publication or selection |
| Published generation | DEFINED | Completed file/staging/rename/root protocol, CURRENT.tmp and associated Syncs, CURRENT rename and final root Sync; distinct from writer/core adoption and final operation success. Existing files or rename alone are insufficient |
| Complete generation | DERIVABLE | All required files/bytes exist; identity, schema, CRC or consistency may still fail |
| Validated generation | DEFINED | Checks passed on bytes read at a given point; implies neither Sync nor validity of a later crash image, which must be rechecked |
| Recoverable at its own checkpoint | DEFINED | Qualified reachable pair, valid Replay and recovery at its C, coherent KV/sessions and only S+1..C applied; does not prove coverage of latest external successes |
| CURRENT-selected generation | DEFINED | Name in actual valid manifest; referenced pair still needs verification. Valid manifest alone does not establish P2 |
| Authoritative generation | DERIVABLE | CURRENT selection also passing pair, metadata and required-history checks. Neither highest ordinal nor reader-selected archive B |
| Retained previous generation | DEFINED | Qualified H.1 archive B at its own checkpoint, distinct from A; may omit latest acknowledged commits. No implicit rollback/fallback |
| Orphan generation | AMBIGUOUS | Distinguish “reachable but unselected” from “inode without a reachable path.” The former can establish existence; the latter cannot establish P1. Do not use the unqualified term for acceptance |
| Necessary WAL suffix | DEFINED | Final hard-state/checkpoint metadata and raw S+1..N entries; only through C applicable, C+1..N retained but speculative. GC coverage includes suffix and sessions, not just KV |
| Authorized recovery | DEFINED | CURRENT-selected path under actual checks and required ownership; diagnosing other pairs does not authorize startup, CURRENT rewriting or arbitrary truncation |

In B, one directory inode can have both final and staging names: **binding** classes are not exclusive partitions of identities. Children remain shared. “Published” needs evidence of the barrier sequence, not inference from a name. A surviving valid CURRENT can authorize recovery even if publication had not been acknowledged before the crash; conversely a published generation can receive a later uncertain WAL append that prevents P2.

## Formal definitions and implications

For image I, let Q(p,I) qualify diagnostic generation path p: recognized/reachable, conforming v2 identity/config and attributes/inventory, exactly the necessary files, valid snapshot/WAL under existing policy, and consistent recovery at its own checkpoint. Decoding the snapshot alone is insufficient; an admitted incomplete tail remains different from a complete invalid-CRC frame. An unreachable orphan inode is not a path p.

- **P1-material(I) = ∃p Q(p,I)**, with p final or staging, retaining name, inode, class and known/unknown publication status. This is already approved P1, unchanged.
- **P1-final(I) = ∃p [Q(p,I) and canonical final name gen-N]**. Additional **PROPOSED** classification. In completed M.2 results it can be derived from a nonempty `Final` list without reinterpreting P1 or changing the model. If calculation is INCONCLUSIVE, an empty list must not automatically mean false.
- **P2-authoritative(I)** is already approved P2: actual valid CURRENT, exact valid selected pair, preserved required metadata/history, no speculative/double apply, applied/scheduled cursors at C. No quorum inferred from the local root.

| Relation | Proof / status |
|---|---|
| P2 ⇒ P1-material | Already approved in M.1a; authoritative pair also satisfies Q |
| P2 ⇒ P1-final | DERIVABLE under the current contract: `manifestVersion` accepts CURRENT only with gen-N and canonical integer N>0, not gen-N.tmp; Open checks that directory; oracle requires its qualified selected pair. Independent of approval of AC counting |
| P1-final ⇒ P1-material | DERIVABLE by inclusion of final paths in diagnostic domain |
| P1-final ⇏ P2 | CRC-A13 and CURRENT-B13: recoverable finals exist, authoritative selection/pair cannot recover |
| P1-material ⇏ P1-final | Diagnostic definitions admit qualified staging alone; STAGING-ONLY probe demonstrates the logical distinction, not reachability in the M.2 publication trace. A stronger invariant restricted to reachable states would need separate proof |
| Complete staging ⇏ published | At least protocol rename/selection/barriers remain; even “complete” does not imply Q without validation |

Archive B existence does not guarantee latest commits. Positive P2 proves neither a preceding successful publication response nor reader permission to choose any P1-final witness.

## Alternatives and decision register — PROPOSED

**A:** AC-016 counts only qualified finals; staging remains diagnostic. Conservative, but narrows interpretation and requires ratification. **B:** material AC-016 includes qualified staging; consistent with P1, but risks portraying an unstartable root as operationally recoverable. **C:** separates literal criterion, diagnostics and recovery; still needs an explicit A/B choice for literal counting.

**M.4 recommendation: C with conservative A literal counting.** M.3 recommended C with B material contribution; that proposal was not approved. This alternative re-examines it without rewriting triage or revoking ACCEPTED decisions. The owner retains the choice.

The three rows are one coherent package: the owner can choose **APPROVE / REVISE / REJECT** for each; separation uses the adopted count and outcomes depend on both. Row names are local, not new normative IDs.

| Decision for approval | Alternatives | Recommended rule | Contract source | P1/P2 implications | Effect on five cases | AC-016 consequence | Residual risk | Future test | Status |
|---|---|---|---|---|---|---|---|---|---|
| Counting | Finals A / material with staging B | Only final Q for literal clause; staging Q diagnostic only | AC-016 ambiguity; ADR-005/M.1a CURRENT names | Additional P1-final; P1-material and P2 unchanged | CRC/CURRENT/CURRENT alias/directory alias have final Q; STAGING-ONLY does not | Existence PASS for first four in model; staging-only FAIL only after approval | Substantive restriction; proves neither coverage nor startup | Five cases and invalid/orphan staging, path-based counting | PROPOSED |
| Separation | Existence as global success / impose P2 on AC text / vector C | Separately report literal existence, diagnostics, P2, safety and real concordance | AC/T-016; ADR-005/010, M-NS | P1-final never replaces P2; P2 not imposed as the meaning of AC's single sentence | First three retain negative P2; directory alias positive abstractly only; staging not authoritative | Clause PASS does not close T-016/recovery | Misreading partial PASS | Valid finals with missing CURRENT/CRC, archive with old checkpoint | PROPOSED |
| Outcomes and profiles | Hide fail-closed/B / single boolean / separate outcomes | PASS/FAIL/INCONCLUSIVE by property/scope; retain every counterexample and cut | Fault/M.1a; M.2/M.3; test obligations | False P2 remains false; safety is not recoverability | All five retain data/results; no physical promotion of aliases | No closure from green negative tests or ignored B | Bounds and non-materializability | Negative cases, budgets, before/after Sync, profile labels | PROPOSED |

## Proposed verifiable evaluation rules

Per image/profile, following any approval of counting:

| Axis | PASS | FAIL | INCONCLUSIVE |
|---|---|---|---|
| Proposed literal AC-016 existence | At least one final Q proved | Complete inventory/calculation proves no final Q | No final Q proved and insufficient inventory/calculation/evidence |
| Material diagnostics | At least one final or staging Q proved | No Q in examined domain after complete verification | No positive witness and incomplete verification |
| P2-authoritative | CURRENT/pair/history/metadata pass every check | Missing/invalid CURRENT, rejected pair or unpreserved required history, with determined result | Timeout, insufficient external history or unfinished verification |
| Case safety | Pertinent invariants actually checked | Improper apply, wrong returned state or violated persistent guarantee | No observed bug but insufficient pertinent evidence |
| Physical concordance | Real recovery on copy executed and agreeing within that comparison | Demonstrated adapter/reader divergence | Image not materialized/not materializable or missing verification |

An existential property can be true with a positive witness even while other candidates remain unknown; declaring it false requires excluding every pertinent candidate. Non-completion is not logical falsity. Model boolean lists must be read with its INCONCLUSIVE classification. Input outside the generator relation is a test/model defect, not an admissible counterexample to silently discard.

**Fail-closed:** correctly rejecting a complete invalid frame, absent manifest or nlink violation positively checks rejection; it does not make P2 true or determine P1-final by itself. **B sensitivity:** remains a negative abstract property outcome when false; platform status is unverified, not “PASS.” A common A/B violation is not downgraded to sensitivity. **Coverage:** no fewer cutpoints, no exclusion of unfavorable A images or B negatives, no removed negative tests; intervals, bounds and unexplored combinations remain visible.

**Full T-016/recovery acceptance:** this is not an AND silently inserted into AC-016's literal text. It requires the original cut/evidence matrix and verification of existing recovery/safety obligations within their respective failure scope. Where successful recovery is required, false P2 remains unmet. Where conservative rejection is permitted, checking rejection does not become successful recovery. AC-016's sentence does not establish universal P2 for every SystemCrashModel image: adding that needs a distinct formal revision. No negative P2 can disappear from reporting or be declared resolved without a traced conclusion consistent with those contracts. Full T-016 remains OPEN/PARTIAL here.

Until approval, the new rule is inactive: staging-only official counting is **PENDING APPROVAL**, neither official FAIL nor PASS. Images with qualified finals provide positive existence in both A/B readings without closing the whole criterion.

## Consolidated five-case matrix

P1-final values derive from witnesses already documented in M.3, not new code. “Existence PASS” is proposed per-image classification, **not** overall AC-016 passing. All use SystemCrashModel; staging-only is a diagnostic probe without demonstrated admitted crash trace.

| Case / profile / cut | Safety | P1-material | P1-final | P2-authoritative | Proposed AC existence / current status | Other contracts and positive evidence | Negative evidence / reasoned status |
|---|---|---|---|---|---|---|---|
| CRC-A13 / A, common B / 2, possible 1 | No confirmed violation; rejection checked | true | true, gen-1/gen-2 | false | Existence PASS / positive final witness | C=6/N=9 term4/vote n2 history materially retained; real reader rejects invalid frame | CURRENT-selected gen-3 recovery blocked; fail-closed, no P2 PASS or demonstrated global Raft loss |
| CURRENT-B13 / B / 40–42 mask2/3 | No confirmed violation; real rejection | true | true, gen-2/gen-3 | false | Existence PASS / positive final witness | Complete finals; sole CURRENT authority respected through rejection | Missing CURRENT; authoritative-negative sensitivity, no APFS evidence |
| ALIAS-CURRENT-B13 / B / 40–42 mask4/6 | Consistent abstract rejection; physical evidence absent | true | true | false | Model existence PASS / abstract final witness | Shared inode33 identity, valid gen-2/gen-3 | Regular nlink=2, unsafe CURRENT; not materialized; negative P2 unchanged |
| ALIAS-DIR-B13 / B / 26–28 mask4 | No violation in abstract case | true | true | true | Model existence PASS / abstract final witness | Shared directory inode30, children31/32, old CURRENT selects valid gen-2 | No real concordance for this layout; abstract positive does not certify APFS |
| STAGING-ONLY / probe / — | No wrong state returned in test; no global proof | true | false | false | Proposed existence FAIL / official PENDING APPROVAL | Qualified gen-3.tmp at own C; positive material diagnosis | Selected final absent; no startup, no proof of protocol reachability |

### CRC-A13 retained without reinterpretation

Guaranteed intact prefix `[0,436)`; uncertain `[436,512)`, complete write before Sync. Byte460 changes 0x7b to zero. Stored CRC **0x9120ae07**, recomputed **0x6315c9ea**; complete hard-state frame for unguaranteed term5/vote n3, not a committed entry. Ordinary decoder rejects. The experiment's known prefix alone reconstructs C=6/N=9 term4/vote n2 and exact KV/sessions; that diagnosis authorizes no repair/truncation of fixture or operational WAL. Gen-1/gen-2 provide independent final witnesses; no confirmed safety violation, P2 remains false. Rejection is not availability and material recoverability is not ordinary recovery.

Twelve negative B occurrences remain three distinct images; nine non-materializable occurrences comprise six negative CURRENT aliases and three positive directory aliases. No count is recalculated to declare new PASS results. M.2's 1788 assignments remain bounded, non-exhaustive and insufficient alone for acceptance.

## Minimum plan after decision and residuals

| Intervention type | Current assessment and condition |
|---|---|
| A — acceptance reporting/oracle | Justified by classification gap, not selected to avoid fixes: read existing results, add P1-final classification and separate axes without touching P1/P2/generator |
| B — additional tests | Reporting scope only: five cases, implications, invalid/orphan staging, old B history, budget and barriers. Integrated M13 evidence remains separately due |
| C — recovery correctness | Triage confirms no safety defect. If a case requiring successful recovery has false P2, open the relevant issue and separate assignment; never resolve by relabeling |
| D — model | No inconsistency proved in cases; any image losing guaranteed bytes/checkpoints requires a separate model correction, not filtering admitted negatives |
| E — platform | A is an assumption and B sensitivity, not APFS facts. Copies/abstract aliases alone support no new physical guarantee; OS crash/power loss remain outside authorized tests |

**One priority next intervention after approval:** separate acceptance reporting that reads existing manifests, derives additional P1-final classification and displays existence/P1/P2/safety/concordance, tested against the five cases. No new decoder, writer, publisher, recovery or operational CLI; separate implementation authorization, not granted by this document.

C-01 confirmed; C-02/OQ-01 and C-03 overall **CONDITIONALLY READY**. T-015 **OPEN/PARTIAL** for integrated installation/epoch/fault acceptance; T-016 **OPEN/PARTIAL** for coverage/full acceptance; T-026 **OPEN/PARTIAL** for M13 quota/peak/lifecycle and the M15 resource report. M13 **PARTIALLY COMPLETED**; M14 not started. H.1/J/K and L.3 trigger retained; concurrent GC is not invented as a requirement. Integrated evidence and unexplored combinations remain; no proposal automatically closes a gate.

## Documentary verification and final state

Checked official text, CURRENT restrictions, implications, five-case witnesses, IT/EN consistency, links and scope; no new Go execution or test-dataset writes. M.3 CRC/fail-closed and P1/P2 statuses retained. No new correctness issue confirmed; authoritative recovery and acceptance limits remain.

**AC-016 ACCEPTANCE PROPOSAL READY FOR HUMAN APPROVAL.** Three decisions remain PROPOSED: approval is required to adopt conservative counting/reporting, never claimed received. Final Git HEAD `d9652a5`: externally recorded M.3, preserved byte-identical; only two new M.4 reports, no other file changed and no agent commit. AC-016, official tests, ACCEPTED ADRs, M-NS and M.2 model unchanged. Additional budget **€0**, offline static work, no cluster/process started, stress test, OS crash or power loss.
