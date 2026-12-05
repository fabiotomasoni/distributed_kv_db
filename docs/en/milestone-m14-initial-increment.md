# M14 Phase A — First independent checker increment

[Index](README.md) · [Italiano](../it/milestone-m14-initial-increment.md)

5 December 2026. **M14 FIRST INCREMENT COMPLETED**. First usable NFR-001/AC-021/T-021 component; overall M14 **PARTIALLY COMPLETED**, C-03 **CONDITIONALLY READY**. This describes the deliverable, not a PASS for every examined property. M13 remains **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**.

## Baseline and official scope

Before changes: empty `git status --short`, HEAD `3d5ea00` (`feat(storage): complete managed v2 snapshot operations and fenced offline gc`). Followed by `3fa2d20`, `0dff070`, `714ae73`, `87dbcf2`. The required manual M13 commit exists; no baseline changes or recording were necessary. No agent reset/clean or commit.

The [IT roadmap](../it/implementation-roadmap.md) and [EN roadmap](implementation-roadmap.md) assign M14 to **independent checker and safety suite; AC report**, after M13. Official tests T-021/T-022/T-024/T-030/T-031. C-03 in the [architecture review](architecture-review.md) requires checker counterexamples; snapshot acceptance alone does not close it. References: [requirements](requirements.md), [criteria](acceptance-criteria.md), [strategy](testing-strategy.md), [Raft invariants](raft-consensus.md), [fault/replay](fault-injection.md), [M12 architecture](milestone-m12.md), [historical M13 acceptance](milestone-m13-final-acceptance.md) and [current operational closure](milestone-m13-operational-closure.md). ADR-003/005/006/007/008/010 remain unchanged; no new architectural decision is needed.

This increment addresses **NFR-001/AC-021/T-021, observational subset**. No new normative requirements: `/prefix` and `/cursors` are diagnostic labels for parts of INV-04; `KV/dedup` identifies an unavailable check. T-022 remains the future independent client-history checker, closing intervals at the first definitive response, keeping unknown distinct from failure and including complete session/quota semantics.

## Architecture and usage

- `internal/safetycheck`: independent comparison of detached evidence. Does not invoke runner assertions, the Raft core, recovery or the KV implementation to decide invariants. Reuses `wal.State`, `raft.Status` and `storageformat.LogEntry` types.
- `internal/faultsim/observation.go`: explicit `RunObserved`/`ReplayObserved` entry points. Collect an initial view and one after each scheduler event, **before** the M12 oracle. Detached slices/raw entries/status; modifying copies cannot change the core. No observation is added to ordinary nodes/servers.
- `cmd/quorumkv-check`: reads a synthetic M12 manifest, validates its original schema/checksum/versions and regenerates views through existing replay. Never opens configured data directories. JSON report on stdout; no data or manifest writes.

```sh
GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off \
  go build -o /tmp/quorumkv-check ./cmd/quorumkv-check
/tmp/quorumkv-check -replay docs/fixtures/m12-session-retry.json
```

Exit codes: 0 PASS, 1 concrete FAIL, 2 invalid arguments/input, 3 INCONCLUSIVE. **The ordinary overall report in this increment is INCONCLUSIVE (exit 3)**: INV-06 and KV/dedup lack required evidence. Supported checks may individually PASS; there is no override turning inconclusive into success. Concrete FAIL takes precedence over inconclusive properties, including incomplete collection.

`Evidence.Complete` attests only completion of collection/replay within the declared finite domain. `observed` and `replay-derived` distinguish measurements from an observed run and states **regenerated** by replay, which were not saved in the old manifest. Reports expose that provenance. Event is the scheduler-boundary ordinal (initial 0), At virtual time; neither a packet ID nor the index in the old Trace list. M12 trace hashes alone do not reveal logs/terms/cursors and are never promoted to safety evidence without regeneration.

Views sample scheduler boundaries, not every internal enqueue/apply/ack/Sync event. `State` is the latest checkpoint accepted by the storage adapter, not an inference about uncertain I/O survival. M12 retains its historical oracles, including some inside a step: this increment neither makes the generator independent nor claims it exposes every possible incorrect state.

## Checks and property limits

| Property | Actual check | Insufficient evidence / limitation |
|---|---|---|
| INV-01 | No distinct observed leaders in the same term; registry retained across restart | No observed leader: INCONCLUSIVE; no claim about unsampled transitions |
| INV-02 | Equal index/term implies identical available prefix; first divergent index diagnosed | Missing compacted prefix: INCONCLUSIVE even with equal base/term; concrete suffix divergence remains FAIL |
| INV-03 | Ghost registry of entries previously observed committed; leaders newer than the first commit-observation term must contain them | Entries at/below snapshot boundary cannot be proved from metadata: INCONCLUSIVE; incompatible boundary term: FAIL; no qualifying comparison: INCONCLUSIVE |
| INV-04/prefix | Observed committed commands immutable at each index; checkpoint between base and last | Does not verify KV results or hidden snapshot state; missing prefix: INCONCLUSIVE |
| INV-04/cursors | `base <= applied <= scheduled <= commit <= last`, commit no higher than storage checkpoint, consistent last index | Does not prove exactly-once/ordering of individual apply events; scheduling/completion events are required |
| INV-05 | Persistent term/commit never decrease; vote neither changes nor clears within a term; live cursors monotone within incarnation/epoch | Apply reconstruction reset allowed; persistent commit cannot regress at restart. matchIndex/leader generations not checked here |
| INV-06 | No positive verification | Missing correlated durable I/O/ack events: INCONCLUSIVE |
| KV/dedup | No positive verification | Checker does not yet consume history/full model: INCONCLUSIVE; command equality alone cannot establish preservation of original responses |

The ghost also retains the term of the first committed observation: entry term alone does not establish when it became committed. A lingering intermediate-term leader is not mistaken for a future leader (`TestOldLeaderIsNotAFutureLeaderForLateCommit`). Actual commitment may predate observation: comparison is conservative and does not reconstruct missing transitions. This was corrected and tested in the new checker without production changes.

The ghost updates **after** comparing leaders against commits from previous boundaries, sorting indices for deterministic diagnoses. It survives shorter current logs. Offsets use `index-base-1`, with no base-zero assumption. `MaxUint64` with no suffix is tested without wraparound iteration. The checker requires ordered n1/n2/n3 identities, positive incarnation, contiguous logs and available raw entries; structurally incomplete input or unknown provenance yields INCONCLUSIVE.

Every FAIL includes property, nodes, event, index, relevant term, expected/observed state, first divergence and ReplayID. Entry conflicts report SHA-256 fingerprints instead of user values. First divergence is retained per property in boundary/node/index order; it is not fault-plan or client-history minimization. Negative fixtures are small and explicit, not newly observed cluster failures.

## Reproducible tests

| Test | Evidence |
|---|---|
| TestPositiveScopedResultsAndReadOnly | Six properties/subproperties PASS across two legal boundaries; INV-06/KV INCONCLUSIVE, byte-identical input after Check, deterministic report |
| TestConcreteCounterexamples | 12 negatives: two leaders, log matching, leader missing ghost, committed rewrite, uncommitted apply, scheduled below applied, checkpoint beyond log, term regression, vote change/clear, apply regression, lost commit on restart. Each asserts invariant FAIL and exact diagnosis |
| TestInsufficientTraceAndCancellation | Empty input, missing ID, unordered events, unknown provenance, incomplete collection, malformed indices, canceled context, >10000 boundaries; no PASS. Incompleteness does not hide a concrete FAIL |
| TestSnapshotAbsoluteIndicesGhostAndRestart | Compaction never mistaken for prefix proof, ghost retained, incompatible boundary detected, MaxUint64 without overflow |
| TestObservedM12ReplayCompatibilityAndNegatives | Seeds7/42/117; preliminary run identifies the leader, which is actually crashed/restarted in simulation. Three CAS/retry/read proposals, three real cores/M02;528/512/513 boundaries. Observed manifest identical to ordinary run; replay reproduces diagnoses. Detached apply-beyond-commit copy rejected; altered/re-sealed trace gives incomplete replay |
| TestObserverCannotAliasCoreAndLimit | Mutating copies cannot change manifest; exhausted observer budget yields INCONCLUSIVE and cleanup |
| TestM13CombinedRecoveryObservedAbsoluteSuffix | Original snapshot codec/WAL frame/replay; three actual M13 recoveries at base10, commit11, last12. Reconstructed cursors11 PASS; detached apply12 FAIL. No duplicate recovery oracle |
| TestSavedManifestReadOnlyAndInconclusiveExit / TestInvalidCheckerInput | CLI consumes unchanged historical manifest; exit3/INCONCLUSIVE report, altered trace not PASS, invalid input exit2 |

Initially seed42 did not reach a future-leader comparison because the fixed crashed node was not its leader: the checker correctly reported INV-03 INCONCLUSIVE. The fixture now identifies leadership before the fault, following existing M12 tests. The first M13 test WAL payload was not canonically ordered and was corrected only in the fixture, without changing the codec. No concrete M13 or production defect was demonstrated.

## Verification and acceptance

Go1.27.4 darwin/arm64; GOMAXPROCS=2, temporary cache, GOPROXY=off/GOSUMDB=off. Serial package execution, no additional concurrent cluster. Evidence budget10MiB, maximum10000 boundaries; CLI timeout5s, checker tests timeout40s. Exhaustion/cancellation/replay refusal never means PASS. Collection stops before retaining evidence beyond its budget.

Actual checks and final results are recorded below.

| Check | Command / result |
|---|---|
| Unit/negative/replay/isolated M13 | `go test -p=1 ./internal/safetycheck ./cmd/quorumkv-check -count=1 -v -timeout=40s` — PASS |
| Complete M01–M13 regressions | `go test -p=1 ./... -count=1 -timeout=180s` — PASS; no exclusion filter |
| Targeted race | Complete checker/CLI: `go test -race -p=1 ./internal/safetycheck ./cmd/quorumkv-check -count=1 -timeout=90s` — PASS; filtered faultsim below — PASS |
| Static/build | `gofmt`, `go vet -p=1 ./...`, `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` — PASS |
| Fixtures | `python3 docs/fixtures/verify_canonical_v1.py` — PASS; static expectations distinguished from Go parser/recovery execution |
| Documentation/Git/lifecycle | Links/IT-EN parity, diff whitespace, final status and absence of processes — PASS |


Actual faultsim race filter: `go test -race -p=1 ./internal/faultsim -run 'Test(T020|T028|WALHeader|SavedManifest|ScenarioValidation|NamespaceAcceptance|NamespaceSavedReplayFixtures|NamespaceFullCRC)' -count=1 -timeout=90s`: PASS,82.648s. Checker36.817s/CLI4.627s. The initial unfiltered faultsim race run timed out at90s in `TestNamespacePublicationCoverage`, without a race report: it is not claimed PASS. Both historical enumerations **passed in the complete native suite**, faultsim16.164s, without exclusions. Their domain was not expanded to rerun them under race.

After the final checker refinements (commit-observation term, provenance and insufficient single committed sample), all native checker/CLI tests, vet/build and component race checks were rerun; the final additional `go test -race -p=1 ./internal/safetycheck -run 'Test(OneCommittedSample|PositiveScoped|ConcreteCounterexamples|OldLeader)' -count=1 -timeout=20s` passed in1.354s. `TestOneCommittedSampleCannotProvePrefixImmutability` ensures one committed entry without comparison cannot yield immutability PASS. The complete suite ran once; affected components were rerun after these changes. No production test was weakened. No mandatory check for this increment remains unexecuted; full M14 requirements listed below remain open.

Regenerable local logs: `/tmp/quorumkv-m14-unit.log`, `…-full.log`, `…-race.log` (initial timeout), `…-race-final.log` and `…-race-last.log` (PASS), `…-vet.log`, `…-build.log`. Evidence does not depend on retaining these logs: tests/scenarios/commands remain in the repository.

**C-03 CONDITIONALLY READY**: gains independent counterexamples and observed-metadata comparisons, remains open for complete safety/ack/apply checking, authenticated snapshot prefixes and KV/session histories. Full NFR-001/AC-021/T-021 remain OPEN: three seeds are an initial domain, not the general official schedule enumeration. NFR-002/AC-022/T-022, T-024, T-030 and T-031 remain OPEN for M14 acceptance; earlier regressions do not replace their complete new evidence. Next minimum increment: feed apply events and compacted-prefix attestations while retaining the ghost, and complete the finite T-021 domain; keep the T-022 first-completed/unknown history checker distinct.

M13 remains **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**;66 cuts/1788 images/12 negative P2 cases and CRC-A13 fail-closed are unchanged. Recoverable final generations never imply global safety PASS. Production WAL/snapshot codecs, CURRENT, GC, retention, recovery and Raft/applier/client logic are unchanged; the only pre-existing modified code file is the synthetic-profile runner. New checker/CLI/tests and bilingual reports, no dependency or ADR additions. Final Git HEAD remains `3d5ea00`; M14 changes are left for the owner to record. M15 not started. Additional cost **€0**, no external service or physical crash.
