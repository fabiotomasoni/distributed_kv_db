# M16 — Local delivery and acceptance package

[Index](README.md) · [Italiano](../it/milestone-m16-acceptance.md)

8 December 2026. **M16 COMPLETED — ACCEPTANCE VERIFIED**. Implementation, delivery artifacts and final integrated execution of the latest launcher are verified within the original local demonstration scope. No later milestone started; additional cost **€0**; no Git commit.

## Baseline and official scope

Initially clean tree, owner-recorded M15 at HEAD `a06fa227d2d520fa1c5da9b7d1681711fab107ae`. Last five commits checked: a06fa22/3d5e8e0/a25fa91/08ab2fc/3d5ea00. No reset/clean or modification of pre-existing local work.

Sources: bilingual [roadmap](implementation-roadmap.md), [testing strategy](testing-strategy.md)/[fault injection](fault-injection.md), [requirements](requirements.md)/[criteria](acceptance-criteria.md), [original demo D-01–D-09](demo-and-evaluation.md), [delivery inventory](delivery-report.md), applicable ADRs, [M13](milestone-m13-operational-closure.md), [M14](milestone-m14-final-acceptance.md) and [M15](milestone-m15-acceptance.md). M16 is demo, bilingual review and portfolio/evidence delivery: T-027/T-032 and the final demonstration part of T-031. It does not authorize runtime GC, fallback, retention changes, a new durability guarantee or public publication.

| Original requirement | Existing evidence | Work and current status | Acceptance test |
|---|---|---|---|
| NFR-007 / AC-027 / T-027 | Prior paired documentation | ACTION REQUIRED → VERIFIED by full-tree file/ID/link/example review plus negative fixtures; new reports included in final check | verify-m16-docs.py |
| NFR-012 / AC-032 / T-032 | Standard-library-only module, existing hardware | ACTION REQUIRED → VERIFIED: actual module/tool/license/cost/file inventory, unexpected external module refused | inventory-m16.py |
| NFR-011 / AC-031 / T-031, final demo | M14 offline integration and M15 denied-network processes | D-01–D-09 VERIFIED in final current-launcher execution | demo-m16.py on fresh private output |
| M16 reproducible experiments/evidence/portfolio | Historical D-01–D-09 plan, M12–M15 accepted components | Implemented launcher, four presentation tests, small selected evidence and presentation narrative; final combined acceptance VERIFIED | One current-launcher run within bounds |

## Implementation and profiles

No production Go source, persistence format, Raft decision, KV/CAS/session semantics, M14 checker or M15 measurement definition changed. New files are a presentation coordinator, documentation verifier, dependency/file inventory and four `_test.go` helpers. Existing managed startup, native process lifecycle, real transport/WAL/Service/API, M13 recovery fixture, M12 scenario/manifest, independent history checker and M14 managed integration are reused.

D-01–D-05/D-07 use three actual managed v2 executable processes with product defaults. D-02 stops them at a common checkpoint and uses existing managed leases/LOCK and validated recovery to compare canonical KV/session images against the known value A. D-06 is explicitly a different test profile: three real socket/WAL/API services in one Go test process. A decorator on the existing Sender seam drops requests and replies involving the isolated node, including replies returning after isolation. No product fault flag or second Raft implementation.

D-08 uses three native owned M13 recovery-test processes and a genuinely published v2 snapshot fixture at S=2 with committed suffix. It kills only registered child PIDs, restarts the same directories, checks acknowledged suffix data and snapshot-prefix GET, and preserves original successful CAS index 1, failed CAS index 4 and cached PUT index. This is the existing controlled recovery profile, not a claim that the managed CLI produced that snapshot naturally. The complementary unchanged M14 managed test covers real managed compaction/InstallSnapshot/publication/ack correlation and its 23 negative/partial variants.

D-09 collects eight actual modeled attempts using seed 7, two clients/two keys, CAS, lost reply, failover, retry and reads. It is the M12 real-core ProcessCrash model, not socket latency or a physical crash. Independent search returns witness `[1,2,4,5,6,7,8]`. A synthetic completed PUT → absent GET → retry is rejected and reduced to attempts `[1,2]`; first divergence is n1/term1/index 2, expected visible value1, observed KEY_NOT_FOUND. Missing independently verified baseline is INCONCLUSIVE. Canonical saved-history replay yields the same search result; full real-core replay is separately checked by the existing CLI.

## Executed presentation and measurements

The selected [run evidence](../measurements/m16-demo-v1.json) retains exact configurations, hashes, node incarnations/PIDs, requests/results, monotonic timings, role/term/commit/apply snapshots, resources, material metadata, witness and counterexample. Private raw manifests/logs/synthetic WAL/snapshot inspection material are at `/private/tmp/quorumkv-m16-resumed-final`; database directories are not copied into repository/public evidence. The completed run took 14.475s including build and retained about 553200 bytes before its summary.

| Experiment | Completed rehearsal wall time | Observed result |
|---|---|---|
| D-01 | 0.860s | PASS |
| D-02 | 1.204s | PASS |
| D-03 | 0.403s | PASS |
| D-04 | 0.412s | PASS |
| D-05 | 0.501s | PASS |
| D-06 | 1.854s | PASS |
| D-07 | 0.298s | PASS |
| D-08 | 2.090s | PASS |
| D-09 | 0.570s | PASS |

D-02 canonical state/session SHA matches across three replicas at checkpoint 3. D-03 records successful majority PUT and follower catch-up. D-04 uses a bounded test-only client proxy: it forwards a real PUT, withholds the actual backend reply, stops the leader and observes a client timeout/unknown; a subsequent direct call to the stopped endpoint records its distinct transport failure. A backend receipt is not presented as a client acknowledgment. D-05 retries through the actual successor and preserves the original index; loss→confirmed resumption was 0.743s in this sample, not just time spent in the D-05 function. D-07 shows exactly one concurrent CAS success, a compare failure, matching retry index and final value. A follower GET is explicitly not_admitted.

D-06 captures a real HTTP504/unknown from the isolated old leader, successful majority progress and equal healed committed-prefix hashes/KV at a common index. D-08 records selected CURRENT, snapshot boundary, original cached outcomes, six native incarnations and actual controlled crash/restart. D-09 shows positive witness, expected FAIL counterexample and expected INCONCLUSIVE missing evidence. These expected negative classifications are not production violations.

All experiments use synthetic data, at most two concurrent application requests and fewer than 100 KV operations each, 30s per experiment, session budget 600s. Status/metric probes are separately bounded. Native processes deny external traffic using the existing local profile; the denied192.0.2.1 probe verifies enforcement. The parent accesses only owned PIDs/local tools/loopback. Go1.27.4, darwin/arm64, macOS27.2.1, declared M5/32GB, GOMAXPROCS=2; no download/cloud/paid API/Docker/VM. No performance benchmark repeated. Socket scheduling/election draws are not claimed byte-reproducible; seed 7 controls synthetic scenario inputs where applicable.

Native-step RSS/CPU/file samples and Go-test `/usr/bin/time -lp` output remain in the evidence. Their scopes differ: three native servers versus one test process with services/harness versus model execution. Do not compare them as one benchmark or reuse M15 latency claims. M15 raw statistics were independently rechecked without changing/repeating its workload.

## Presentation narrative and reproduction

Open with the static 2/3 quorum, shared-host/SSD limitation and actual acceptance scope. Show the common leader and three statuses, then PUT/GET and the offline equal-checkpoint digest proof. Stop/restart the follower before stopping the leader. Explain that timeout/lost response does not imply non-execution; show the successor's cached original index. Demonstrate isolation, majority progress and heal. Present two competing CAS and one cached retry. Show CURRENT-selected snapshot recovery and successful/failed cached outcomes. Finish with the legal witness, impossible history and missing-evidence classification. Cite M15 samples only with their bounded offered load and uncertainty; do not promise production capacity or physical power-loss safety.

From the repository root, using a fresh output directory:

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
python3 scripts/demo-m16.py --output /tmp/new-quorumkv-m16-demo
python3 scripts/verify-m16-docs.py
python3 scripts/inventory-m16.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
```


The launcher builds existing commands/tests into an owned temporary build directory and removes only those build products. It writes private artifacts and validates mandatory per-case JSON, so a zero-test match cannot certify a demo. Final code also runs `quorumkv-check -replay history-manifest.json -detailed`: overall INCONCLUSIVE/exit3 is expected because compacted-prefix evidence is unexercised, while History is PASS. This exact CLI check was executed both separately and inside the final integrated run. It is not mislabeled as global safety PASS.

## Bilingual review and dependency/cost inventory

[Full inventory](../measurements/m16-delivery-inventory-v1.json) lists repository files with sizes/hashes, self-entry exclusion, actual module graph and locally installed toolchain license locations. No external Go modules, runtime service/account/subscription or mandatory cloud/container dependency. Go and standard library are the runtime; Python standard library is presentation/report tooling; Git supplies provenance only. Go's BSD license was located in the Homebrew package parent rather than GOROOT; Python's local license file is recorded. No toolchain or third-party license is invented or redistributed.

QuorumKV has no selected root LICENSE/NOTICE. OQ-04 reserves the owner's choice before public distribution: this package is local delivery, not publication approval or an inferred open-source grant. No license was chosen on the owner's behalf. This does not require payment or prevent the T-032 dependency/cost inventory.

T-027 checks the complete language trees, matching identifiers, existing relative-link targets, fenced technical examples and Mermaid edge structures. The initial96 pairs passed; the final97-pair package is checked after writing these reports. Three inherited M13 command blocks differ only in translated path/session placeholders; equivalence is explicitly limited to that document and sources remain unchanged. Narrative/changed-document semantics were manually reviewed; no external translation certification, live external-link validation or Mermaid rendering claimed. Positive validator fixture passes; missing counterpart/link, changed ID and changed command each fail. An unexpected external module is refused without auto-approval.

## Regressions, corrected harness issue and final acceptance

Complete Go suite without exclusions PASS: `go test -p=2 ./... -count=1 -timeout=120s`, 92.387s. M12–M15 compatibility retained. The complete suite preceded the last presentation-only wrapper/metadata refinements; the final integrated run and final targeted checks cover those refinements. gofmt, vet, ARM64 build, canonical fixtures and production/persistent-format diff checks pass. Canonical-vector arithmetic is distinct from the actual Go parser/recovery tests in the complete suite. No large benchmark or full snapshot state-space repetition under race; the historical 90s enumeration remains TIMEOUT.

Targeted race node subrun PASS 27.461s, covering the new partition/snapshot tests, M14 managed integration and M15 resources. Its initial safetycheck subrun FAILed at the new wrapper's8s shared deadline while repeating a second full model execution. No data race or production violation was reported. Redundant model rerun was separated from saved-history checking, keeping8s unchanged; final safetycheck race PASS 6.256s and native PASS 0.525s. Full model replay via CLI independently produced the expected scoped result above. Test bounds/checker semantics were not weakened.

The earlier fresh-run attempt was **NOT RUN** because automatic approval review temporarily reached its usage limit, before starting any command or node. After availability returned, the same authorized final live action was approved and executed: all nine experiments, the full-core replay with expected scoped classifications and the unchanged managed checker passed together. No bypass or budget increase was used.

| Original final gate | Final evidence | Result |
|---|---|---|
| M16 demonstration / NFR-011–AC-031–T-031 | Current launcher completed all nine experiments with external network denial, expected scoped CLI classifications and managed integration | VERIFIED |
| NFR-007–AC-027–T-027 | Final paired reports/indexes, complete-tree verifier and positive/negative fixtures | VERIFIED |
| NFR-012–AC-032–T-032 | Final offline module/license/cost/file inventory and unexpected-dependency rejection | VERIFIED |

Completed runs record owned-child waits and three-root offline ownership/recovery checks. A successful independent final OS process listing found no QuorumKV server/checker/presentation-test executable or demo launcher left active. The earlier denied listing is not counted as evidence; the successful final census is retained with the selected run.

M13/M14/M15 acceptance and historical negative results remain intact. HEAD remains `a06fa227d2d520fa1c5da9b7d1681711fab107ae`; only M16 tests/scripts/evidence/reports/index links are uncommitted. No Git commit, public publication, subsequent milestone, fallback/retention/runtime-GC change or physical durability claim. **M16 COMPLETED — ACCEPTANCE VERIFIED**; no original M16 acceptance obligation remains open within the declared scope; cost **€0**.
