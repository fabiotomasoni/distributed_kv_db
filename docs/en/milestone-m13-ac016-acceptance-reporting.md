# M13 Phase M.5 — AC-016 acceptance reporting

[Index](README.md) · [Italiano](../it/milestone-m13-ac016-acceptance-reporting.md) · [Ratified decisions](pre-m13-ac016-acceptance-review.md) · [M.3 triage](milestone-m13-crash-model-counterexample-triage.md)

1 December 2026. **AC-016 ACCEPTANCE REPORTING PHASE COMPLETED.** AC16-01/02/03 ACCEPTED for clarification/reporting only. Reporting adds P1-final and separates existence, authority, safety and coverage. M13 remains **PARTIALLY COMPLETED**, full T-016 **OPEN/PARTIAL**. No new physical guarantee.

## Initial state, Git and contract check

Initial HEAD `d9652a5`; five observed commits: `d9652a5`, `e536cd6`, `03c5489`, `0e77abe`, `cea50ad`. Only two untracked IT/EN M.4 files, preserved with opening ratification notes added. During work HEAD advanced externally to `87dbcf2` (`docs(testing): propose conservative AC-016 acceptance classification`), recording M.4; their diff against that baseline contains only the new notes. No agent reset/clean or commit.

M.4 was an unapproved proposal; M.3 completed triage with an acceptance decision pending. M.2 model, P1/P2, ACCEPTED M-NS, bounded 1788-assignment M.2 evidence and 25 M.3 diagnostic records already existed. These figures are not reinterpreted as complete coverage.

Sources examined: IT/EN roadmap, original T-016/AC-016, bilingual M.4/M.3/M.2, M-NS, ADR-005/010 with pertinent ACCEPTED H.1/J/L.2 amendments, C-01/C-02/C-03, residual matrix, M12/M.2 manifests/replay, oracle, snapshot/WAL validators and CURRENT recovery. Approved decisions prevail over historical summaries.

[AC-016](acceptance-criteria.md): “A crash at every phase leaves at least one recoverable generation.” [T-016](testing-strategy.md) procedure: “Stop at every generation publication/cleanup cutpoint.” Evidence: “CURRENT and recovered generation for each case.” The text does not expressly require counting staging; the newly ratified conservative count therefore conflicts with no express obligation. **No acceptance conflict found**, no criterion rewritten. Every other recovery, safety and history-preservation obligation remains separate.

## Traced ratification

Both M.5 notes in M.4 documents record ratification without rewriting earlier alternatives or rationale:

| Decision | Status | Adopted rule and limit |
|---|---|---|
| AC16-01 — Counting | ACCEPTED | Only complete qualified finals count for the literal clause; valid staging remains diagnostic. No automatic alternative-final selection |
| AC16-02 — Separation | ACCEPTED | Distinct P1-material, P1-final, P2-authoritative and safety; P2 ⇒ P1-final ⇒ P1-material, converses not guaranteed |
| AC16-03 — Outcomes/profiles | ACCEPTED | PASS/FAIL/INCONCLUSIVE by property/profile/cut/domain; fail-closed never promotes P2; B stays visible and is not APFS evidence |

Diagnostic/acceptance classification, not a new persistent protocol. H.1/J/L.2, M-NS, official text, codecs, writer, publisher, recovery and startup unchanged. PROPOSED labels in historical M.4 paragraphs retain their historical context; the ratification note determines current status.

## Implementation and derived format

Only two new Go files: [namespace_acceptance.go](../../internal/faultsim/namespace_acceptance.go) and [targeted tests](../../internal/faultsim/namespace_acceptance_test.go). No existing M.2-model or M12 file changed. `ReportNamespaceAcceptance` is available to the test harness inside internal faultsim, without product API, operational CLI or new runtime callers.

Report version **quorumkv-m13-acceptance-report-v1**, distinct from M.2 `manifest_version=2` and M12 v1 manifests. It is not authoritative storage or a new node format. It includes ID/seed/version/profile/crash/cut, manifest/case SHA, original revision, scenario kind, declared official-domain membership/source, conditions, coverage limits, three predicates, literal clause, safety, committed history, real recovery, materializability, final witnesses/rejections and divergences. No global passed boolean.

Input verification marshals the original seal without `Bytes`/resealing, then uses `ReadNamespaceManifest` and existing replay. Replay comparison detects re-sealed result changes. Original booleans/classification are retained separately; no manifest is written, normalized or repaired.

`P1-material` and `P2-authoritative` derive from replay-verified M.2 results with unchanged semantics. Reporting adds no second recovery implementation. A positive material existential remains proved even when P2's later history check is INCONCLUSIVE; a negative boolean from incomplete verification is not proof of falsity.

## P1-final independent of CURRENT

New validation enumerates only reachable canonical final bindings in deterministic order, never selecting the highest ordinal or reading CURRENT to decide P1-final. Checks exact v2 configuration/IDENTITY, layout/permissions/nlink/quotas, then reuses `nsPairAt` per candidate: exact snapshot/WAL pair, DecodeSnapshot, cluster/config binding, wal.Replay and actual RecoverCommitted/Capture at its own checkpoint. Neither name, standalone snapshot nor stored `Final` list suffices. No assembling files from different generations.

Each witness records name/inode/S/termS/C/N/term/vote; rejected candidates retain errors. Incomplete tails follow only existing policy; complete invalid-CRC frames do not pass. Validation is memory-only and never opens an operational WAL or truncates/rewrites bytes.

- Qualified complete staging: P1-material can be true, P1-final false.
- Incomplete/incompatible final: no final witness.
- Unreachable directory/inode: does not count despite retained pool bytes.
- Reachable unselected final: may count at own C; never authorizes fallback or proves latest successes.
- B directory alias: shared inode/children, distinct final/staging names, regular nlink per entry and quota per pathname as modeled; positive outcome remains abstract.

Implications are checked explicitly without forcing values. `P2=true/P1-final=false` or `P1-final=true/P1-material=false` yields `ErrNSAcceptance`, never warning or PASS. A re-sealed false manifest result yields `ErrDivergence`. Original SHAs and Issues remain in the returned report for diagnosis; **a non-nil error invalidates using the report as acceptance evidence**. No predicate is artificially corrected. Implication evaluation also respects unknown values: an already true consequent can prove an implication without inventing its antecedent.

## Axes, domain and provenance

Each axis has PASS/FAIL/INCONCLUSIVE, reason, source and optional value; absent value means unestablished property. Safety is inferred neither from P1-final nor merely from no error. Without pertinent independent evidence it remains INCONCLUSIVE, consistent with triage's “no confirmed violation.” This is not a new safety-failure finding.

External safety/history/real-recovery observations require exact case SHA, reviewable source and explicit scope; the report distinguishes this **test-harness-declared provenance** from model validation. It authenticates no external attestations and secretly runs no real tests. Claimed physical PASS for an unmaterializable alias layout produces an explicit error and does not remain PASS. Proven P2 can establish the narrow required-history check for that model image, not global Raft safety or physical recovery.

Domains: `declared_official_cutpoint`, `diagnostic_only`, `unknown`. Official membership requires matching case SHA, mapping source, kind and declared coverage; it is not guessed from a scenario name. This is a case-bound harness declaration, not global T-016 approval. In the latter two domains, the official literal verdict is INCONCLUSIVE even with determined P1-final: a probe can verify the classifier without representing an official cutpoint.

| Property | PASS | FAIL | INCONCLUSIVE |
|---|---|---|---|
| P1-material | Already verified material witness | Model-verified false without incomplete validation | Insufficient proof |
| P1-final | At least one qualified final | No qualified final after completed verification | Canceled/incomplete validation or inconclusive bound |
| P2-authoritative | CURRENT/pair/history/metadata verified | Existing determined model-negative | Insufficient authoritative history/verification |
| Per-case literal clause | P1-final PASS and documented official membership | P1-final FAIL within declared official domain | Outside domain, unknown membership or inconclusive predicate |
| External safety/history/recovery | Positive case/scope-bound evidence | Negative case/scope-bound evidence | Missing/insufficient observation; no invented PASS |

`NamespaceAcceptanceForProfile` retains every report for the requested profile, including negatives. A conditions (conditional crash atomicity) or B conditions (abstract sensitivity) are added automatically. Common negative P2 in A/B remains FAIL; original SENSITIVITY_COUNTEREXAMPLE stays visible where applicable. No condition proves hardware behavior.

## Five cases: actual results

Values from targeted M.5 tests; M.2/M.3 data unchanged. PASS/FAIL are per axis/image, not the result of all AC-016.

| Case / profile / cut | P1-material | P1-final | P2 | Literal clause in test | Safety | Reported real recovery / materializability |
|---|---|---|---|---|---|---|
| CRC-A13 / A / 2 | PASS | PASS | FAIL | INCONCLUSIVE: diagnostic WAL trace, no automatic publication/cleanup mapping | INCONCLUSIVE: no confirmed violation, no global proof supplied | Historical M.3 FAIL: decoder rejects; materializable, not rerun by reporter |
| CURRENT-B13 / B / 40 | PASS | PASS | FAIL | Existence-only PASS at declared publication cut | INCONCLUSIVE | Real observation not supplied to this report; structurally materializable |
| ALIAS-CURRENT-B13 / B / 40 mask4 | PASS | PASS | FAIL | Model existence-only PASS | INCONCLUSIVE | Real INCONCLUSIVE; not materialized with allowed primitives |
| ALIAS-DIR-B13 / B / 26 mask4 | PASS | PASS | PASS | Model existence-only PASS | INCONCLUSIVE | Real INCONCLUSIVE; not materialized with allowed primitives |
| STAGING-ONLY / probe / synthetic0 | PASS | FAIL | FAIL | INCONCLUSIVE: out-of-domain diagnostics, not official criterion failure | INCONCLUSIVE | No new real observation; no qualified final |

CRC-A13 retains guaranteed `[0,436)`, uncertain `[436,512)`, byte460 changed 0x7b to zero; CRC 0x9120ae07 versus 0x6315c9ea. Unguaranteed term5/vote n3 hard state, materially retained C=6/N=9 term4/vote n2; new P1-final does not repair P2. Positive material history in the CRC report is declared case-bound external M.3 evidence, not successful ordinary recovery. Missing CURRENT/alias B stays negative; directory alias stays model-positive only. No hard links created.

## Tests, replay and compatibility

Six top-level tests and 33 named subcases (39 RUN lines), plus loop checks: five cases; minimum matrix 1–17; forgery/implications; domains; provenance; aliases; budgets; A/B; compatibility; incomplete validation; three observation outcomes. Required matrix 1–24 covered, with extra negatives for unbound evidence or impossible physical claims.

Checked valid/incomplete finals/staging, unreachable orphans, valid/missing/corrupt/dangling CURRENT, valid non-authoritative B, incompatible snapshot/WAL pair, **valid v2 IDENTITY with incompatible node_id**, incomplete manifest, invalid staging CRC, pertinent P1/P2 combinations, forged re-sealed true P2, insufficient information, canceled context and missing expected external history. The latter leaves P1-material/P1-final proved and P2 INCONCLUSIVE: missing history does not poison established axes.

Original M12 v1 manifest read/replayed with original APIs/unchanged fixture; never treated as namespace image. Both saved M.2 manifests read, identically replayed, derived reporting and before/after byte comparison of representation. Synthetic tests use existing model without changing rules; diagnostics, not new official cuts. New JSON report is versioned and round-tripped; it never rewrites source evidence.

Executed: gofmt, `go vet -p=1 ./...`, `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; `go test -p=1 ./internal/faultsim -run NamespaceAcceptance -count=1 -v`; full M01–M12 and pertinent M13 `go test -p=1 -count=1 ./...` regressions, then final updated-version check; targeted `go test -race -p=1 ./internal/faultsim -run NamespaceAcceptance -count=1`; Python canonical verifier, fixture/source hashes, dependencies, IT/EN documents and diff. Go 1.27.4 darwin/arm64, GOMAXPROCS=2, temporary cache, GOPROXY/GOSUMDB off; test contexts have 45 s deadlines. Listener regressions use authorized loopback environment.

No new reporting enumeration. Full regressions also execute existing M.2 witnesses without expanding them or counting them as new acceptance coverage. No new benchmark or physical comparison; M.3 real observations are historical. Reporting-only development corrections: official evidence bound to its case, rejected physical claims on aliases, and positive material P1 separated from incomplete P2.

## T-016 matrix and residuals

| Original requirement / scope | Cuts and evidence | Final existence | Authoritative recovery / safety | Profile, counterexample and limit | Status |
|---|---|---|---|---|---|
| T-016: every publication/cleanup cut, CURRENT and generation per case | M.2: 50 publication and 16 cleanup cuts × four combinations; 1788 bounded witnesses. M.5: targeted40/26; diagnostic CRC2, synthetic staging0 | New axis checked on cases independently of CURRENT | Negative CRC/CURRENT/alias P2 retained; safety not automatically promoted | Separate ProcessCrash/SystemCrashModel; conditional A/sensitivity B; unexplored combinations remain | Overall OPEN/PARTIAL |
| AC-016: literal existence | AC16-01 adopts qualified finals; membership needed for official verdict | Listed local B PASS; STAGING-ONLY false predicate but not out-of-domain criterion FAIL | Replaces no other contract and proves no startup | No closure from a report or probe | Full criterion OPEN/PARTIAL |
| Preservation/recovery C-02/C-03 and ADRs | Existing P1/P2, hash/identity/sessions/suffix and replay; explicit reporting errors | Qualified B may witness own checkpoint | Guaranteed history checked separately; authoritative limits still open | No demonstrated global Raft loss/hardware defect; no fallback | CONDITIONALLY READY |

Overall T-015 OPEN/PARTIAL: prior install/epoch/retry evidence retained. T-026 OPEN/PARTIAL: M13 quota/peak/lifecycle and M15 resource measurements/report still due; no early benchmark. C-01 confirmed for existing format/conformance, no new persistent format. M13 **PARTIALLY COMPLETED**; overall C-02/C-03 **CONDITIONALLY READY**, M14 not started. Integrated acceptance, coverage and unproved required combinations remain; no physical APFS guarantee accepted.

## Outcome, scope and next intervention

**AC-016 ACCEPTANCE REPORTING PHASE COMPLETED.** Ratification recorded, reporting and targeted tests completed, negative outcomes retained. Literal clause: documented local results only, not AC-016/T-016 completion. Authoritative recovery: still FAIL in negative images. Safety: no confirmed violation in prior cases, no new global proof; absent pertinent source remains INCONCLUSIVE. No substantive divergence found in valid manifests; negative controls detect deliberately introduced test divergences.

**One priority next intervention:** review the already planned integrated M13 acceptance matrix, mapping official cuts/scopes and existing evidence to the new axes to identify the first obligation lacking proof. This authorizes neither decoder/writer/recovery changes nor universal SystemCrashModel P2.

Final Git HEAD `87dbcf2`; two new M.5 reports, two new reporter source/test files and only two M.4 ratification notes. M.3, M.2 model, M12, canonical fixtures/manifests, official criteria, already ACCEPTED ADRs, retention, GC, compaction, L.3 trigger and operational code unchanged. No agent commit, running cluster, reset or clean. Additional budget **€0**, local/offline, small in-memory data, no cloud, new dependencies, SSD stress, OS crash or power loss.
