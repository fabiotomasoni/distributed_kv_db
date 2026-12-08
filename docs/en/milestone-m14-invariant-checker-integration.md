# M14 — Invariant checker integration

[Index](README.md) · [Italiano](../it/milestone-m14-invariant-checker-integration.md) · [Historical first increment](milestone-m14-initial-increment.md)

7 December 2026. **M14 IN PROGRESS — EXACT REMAINING REQUIREMENTS**. Apply events, contextual attestations, KV/session verification, independent history search and temporal persistence/quorum/ack checks are implemented. This is neither a preliminary audit nor an M14 closure declaration. M13 remains **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**; M15 not started.

## Baseline and official requirements

Before editing: clean working tree, HEAD `08ab2fc` (`test(raft): add independent committed-history invariant checker`). Followed by `3d5ea00`, `3fa2d20`, `0dff070`, `714ae73`. The first M14 increment was manually recorded; no unrelated edits needed attribution or replacement. No agent commit, reset or clean.

The [IT roadmap](../it/implementation-roadmap.md) and [EN roadmap](implementation-roadmap.md) assign M14 to an independent checker and safety/linearizability/security/offline integration suite: **T-021/T-022/T-024/T-030/T-031**, respectively NFR-001/002/004/010/011 and AC-021/022/024/030/031. Normative references: [requirements](requirements.md), [criteria](acceptance-criteria.md), [strategy](testing-strategy.md), [fault injection](fault-injection.md), [Raft invariants](raft-consensus.md), [C-03](architecture-review.md). ADR-003/005/006/007/008/010 remain unchanged. Earlier M07/M10/M11/M13 tests do not automatically close the general C-03 checker gate.

The [first increment](milestone-m14-initial-increment.md), [M12 simulator](milestone-m12.md), commit/apply, M01/M02, M11 sessions and [M13 operational closure](milestone-m13-operational-closure.md) were compared. No power-loss, runtime-GC or benchmark requirements are added. APPLY/PREFIX/COMMIT report labels identify diagnostic parts of existing requirements, not new ACs.

## Code and compatibility

| Component | Concrete change |
|---|---|
| `internal/checktrace/trace.go` | Diagnostic v1 format separate from database storage: ordered events, context, results, KV, attestations, integrity SHA and strict parser; maximum20000 events and10MiB per artifact |
| `internal/faultsim/execution.go` and runner | Explicit Execution mode reuses scheduler/core/M02/v2. Detached copies and `model-sync` barriers; simulation never opens sockets or real data |
| `internal/safetycheck/execution.go` | Temporal event checks separating local checkpoint, distributed commit, apply, state and acknowledgments |
| `internal/safetycheck/oracle.go` | Approved M01 reused as KV oracle; reference session logic separate from `committed.Sessions`, without consulting its cache or replies |
| `internal/safetycheck/history.go` | Independent legal-order search, witness, counterexample reduction and deterministic search budget |
| `internal/safetycheck/replay.go` and CLI | Additive ReplayDetailed; original Replay and `-replay FILE` preserve previous behavior |
| `internal/snapshot/recovery.go` | RecoverCommittedObserved wraps the same M13 worker/replay, without introducing another recovery implementation |
| `internal/snapshotinstall/receiver.go` | Explicit OpenObserved, coordinator-assigned incarnation and bounded callback. Recovery, install and apply emit actual observed facts |
| M01 and snapshot machine | Volatile count of actual M01 calls and owner-only diagnostic state read. Excluded from CopyState, WAL, snapshots, digests and results |
| `internal/node/m14_acceptance_test.go` and offline script | T-024 target, external-network denial probe and complete managed cycle scoped to the test process |

Normal entry points use nil callbacks. Raft/HTTP semantics, CAS replies, codecs, v2 profile, CURRENT, H.1/J, offline GC, trigger and managed fencing remain identical. Additional machine inspections run inside the worker or in the diagnostic profile with verified parking/drain. Failed diagnostic inspection loses evidence without changing the database outcome. No new listener, client endpoint, operational fault flag, dependency or ADR. Diagnostic traces contain synthetic case data and are not added to redacted operational logs.

## Events and temporal meaning

Trace.Version=1 identifies the **new diagnostic artifact**, not a QuorumKV persistent version. M12 Manifest_version=1, fixtures and old event meaning are unchanged. `observed` means collected during a run; `replay-derived` means regenerated through validated M12 replay. The checksum does not authenticate a malicious coordinator.

Events carry sequence, coordinator time and cluster/node/incarnation; where relevant, absolute index, term, epoch, commit/scheduled/applied, canonical entry, result and original index. Distinct facts are boot/recovery, request received in the model, proposal, admission receipt, persistence, RPC send/delivery, peer response and receipt, apply-start/apply-done, client response, lost response, publication/install/restore and state image.

Admission certifies neither persistence nor effect. `unknown`, `not_admitted` and lost replies never become success. Duplicate replies preserve their original index while each attempt has its own actual slot; they are not counted as new logical effects. Coordinator-selector NO_LEADER outcomes are not invented as requests received by a dead node.

M12 records `model-sync`, simulated adapter completion. OpenObserved records `file-sync` only after successful real Append under the existing C-02 contract. They are different evidence, neither certifying hardware/power loss. The current diagnostic receiver does not collect the complete final-InstallSnapshot-ack and managed-service HTTP-completion chain; that remainder stays explicit.

Report.Observations retains scheduler-boundary count; ExecutionEvents separately identifies new events. New-stream diagnoses specify `stream=execution-v1`. The M13 coordinator assigns logical order rather than a latency clock; T-024 instead measures actual monotonic time.

Apply-start is observed inside the worker. M12 consumes its entry flag after Future.Wait while the virtual scheduler remains stopped; the observed receiver emits from its M02 wrapper before delegation. Queue receipt and actual start are distinct. Callbacks can originate from worker and coordinator; they must be safe in both contexts. Tests serialize collection with a mutex.

## Apply, KV and deduplication

APPLY checks matching start/completion, contiguous order within incarnation/epoch, no duplicate apply, exact payload against the observed log, `applied <= scheduled <= commit`, absolute indices beyond the snapshot only after coherent restore/install, and no speculative-suffix promotion. Missing image bytes, WAL view or binding leave boundaries conditional and the property INCONCLUSIVE; no violation of subsequent entries is invented. Restore cannot arbitrarily rewind the same incarnation; InstallSnapshot requires a new epoch. Actual execution events are observed: reported LastApplied does not replace them. These checks on the local committed boundary must be read with **COMMIT**, which verifies the checkpoint's distributed justification.

The oracle executes PUT/DELETE/GET/CAS through M01 independently of the checked response. Each completion is compared against result, original index, actual KV state and underlying machine-call count. Reapplying an identical PUT can leave the same value: counting distinguishes that violation from a true cache hit. NOOP and cached/rejected session requests never invoke M01; reads and valid new requests invoke it once, including failed CAS and quota outcomes.

The session model distinguishes client_id, sequence, canonical digest/kind, highwater, last reply and index. It checks identical retry, REQUEST_CONFLICT, STALE_SEQUENCE, SEQUENCE_GAP, cap1024 without eviction and failed-CAS/quota results consuming sequence. Correctness is not inferred from the node's cache. Unknown initial state or missing observed call/state evidence yields INCONCLUSIVE. Restored snapshots/sessions are compared with earlier history before becoming a baseline.

## Attestations and compacted prefixes

Attestations include cluster/config_hash, node, incarnation, epoch, generation, base/term, commit/applied, provenance and fingerprints of prefix, image and WAL view. Producer context is separate from event fields: changing node/incarnation cannot transfer evidence to another actor. Canonical `gen-N` identifiers remain diagnostic bindings, never an alternative to CURRENT or GC authorization.

Prefix encoding: `SHA256("QKV-DIAGNOSTIC-PREFIX-v1\0" || concat(BE64(index), BE64(term), BE64(len(raw)), raw))`, over every canonical contiguous entry1..S. This is neither a Merkle proof nor a quorum certificate. Image fingerprint is SHA256 of QSN bytes; WAL-view fingerprint is `SHA256("QKV-DIAGNOSTIC-WALSTATE-v1\0" || json.Marshal(wal.State))` in the deterministic diagnostic v1 structure. Outer artifact checksums remain separate.

The checker goes beyond hashes: reconstructs the prefix from **earlier observed committed events**, checks terms/boundaries, recomputes the fingerprint, executes reference KV/sessions and compares the validated image. It also checks base/term/checkpoint/suffix consistency and every previously known committed suffix entry. Install/restore may refer to a previously verified byte-identical image, binding material transfer to prior evidence without turning it into distributed consensus.

An isolated image, self-consistent hash or insufficient prior history does not suffice: PREFIX remains INCONCLUSIVE. Observed boundaries are retained conditionally, preventing false later apply failures merely because an attestation is missing. Content corruptions are checked after diagnostic hashes/checksums are re-sealed; negatives therefore test more than parsing. Absolute offsets and the first increment's MaxUint64 case are preserved.

## Commit and acknowledgments

COMMIT checks each observed advancement: a leader requires a current-term entry and an already-received positive response from a distinct replica with a compatible durable prefix; a follower requires actual propagation from a previously verified leader commit, bounded by the request prefix. Persistent term/vote/checkpoint regressions are checked at barriers. A recovered boot checkpoint is not accepted as distributed commit when it exceeds available historical proof. Registries/correlation are separated by incarnation; a peer cannot count as the node itself.

INV-06 checks positive vote/Append responses against preceding barriers and correlated requests. Client success requires exact completed apply result, leadership, current attempt slot distinct from original result index, locally persisted entry/checkpoint, independently justified commit and an already-delivered compatible peer reply. Later persistence/quorum cannot repair an earlier gap. Commit index or hash alone does not establish those conditions.

Complete M12 runs PASS these properties within their declared model. Unobserved barriers, insufficient quorum, partial traces and undocumented snapshot acknowledgments remain INCONCLUSIVE. M13 isolated tests prepare/read actual checkpoints, but these are not electoral majority proofs: **PREFIX/APPLY/KV can PASS while COMMIT/INV-06 stay INCONCLUSIVE**. No individual node is credited with cluster certification.

## Client histories and T-022

Search uses real-time precedences `return(A) < invoke(B)`, without sorting by assumed-correct Raft indices. Mutations with matching identity/canonical command are grouped; their interval ends at the **first** definitive reply. GET retries and session protocol errors remain separate observations. Unknown may be omitted or included with a compatible effect; a later GET requiring that effect is also tested. Not_admitted adds no mutation.

A verified empty baseline, at most12 logical operations and a bounded search are required; deadlines/exhaustion mean INCONCLUSIVE. Maximum accepted budget100000 states; tests use50000. Witnesses are deterministic. Reduction removes attempts only if the same checker still proves FAIL, never retaining inconclusive candidates.

`TestT022TwentyActualHistories`: seeds1..20, two clients/two keys,8 attempts and7 logical operations per history; successful/failed CAS, lost response, retry, actual modeled leader crash, restart, GET, empty PUT and DELETE. Every history obtains a witness and a second search reproduces it. The completed PUT → absent GET → retry counterexample is rejected and reduced to attempts1/2. Making the first attempt only unknown instead yields a legal order. A separate real-core/session matrix verifies conflict, gap, stale and failed-CAS retry against both event checking and history search.

## Positive/negative cases and reproduction

| Test | Concrete evidence |
|---|---|
| T-021 bounded |15 distinct schedules,3 nodes,3 proposals, seeds7/42/117, crash1150/1250ms,0..2 faults: lost response and process crash; restart as recovery. No additional network faults. INV-01/02/04/05, apply/KV/commit/ack checked; future-leader ghost checked in crash cases. No-future-leader case explicitly unexercised, never promoted to proof |
| Actual M13 | Actually synchronized WAL, capture/publication, base4/commit10/last11; isolated controller/RPC InstallSnapshot, catch-up5..10 and real restart/recovery. Entry11 never applied; identical KV/session image. No invented prefix/state replacing recovery |
| Apply/ack negatives |10 named cases: pre-commit apply, skipped index, duplicate completion, substituted payload, wrong result/state, lost original index, unknown promoted, early client ack, peer reply before Sync. Additionally, second actual M01 call on retry and state changed by failed CAS |
| Commit/observability negatives | Old-term commit rejected; late quorum never justifies the past. Missing Sync, observed calls, events or baseline yields INCONCLUSIVE |
| Snapshot negatives | Obsolete epoch, prefix reapply, speculative suffix, wrong base/term, forged digest, wrong cluster/node/incarnation, incompatible suffix, wrong KV and modified cached CAS result; insufficient attestation/history INCONCLUSIVE |
| CLI/replay | Unchanged old manifest, serialized/rechecked new trace, rejected corrupt input/versions/arguments, detailed reports with history |

Negative-fixture FAILs are **expected**. Findings contain property, node, incarnation/provenance, first event/index/term, expected/observed and ReplayID. Tests print `COUNTEREXAMPLE`, `T021_SCHEDULE`, `T022_HISTORY`, `T022_COUNTEREXAMPLE`, `M14_REAL_SNAPSHOT` and session-matrix data for reproduction. These are not newly observed production defects.

```sh
GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off \
  go build -o /tmp/quorumkv-check ./cmd/quorumkv-check
/tmp/quorumkv-check -replay docs/fixtures/m12-session-retry.json -detailed
/tmp/quorumkv-check -execution /path/diagnostic-trace-v1.json
./scripts/verify-m14-offline.sh
```

Exit0=PASS,1=FAIL,2=invalid input,3=INCONCLUSIVE. The M12 manifest does not exercise a compacted prefix: its overall report may remain INCONCLUSIVE despite apply/KV/commit/ack/history PASS. `-execution` only reads an artifact; it neither reopens data directories nor authorizes maintenance. Regenerate M13 using `go test -p=1 ./internal/snapshotinstall -run '^TestM14CheckerRealCompactionInstallAndRestart$' -count=1 -v -timeout=30s`: serialized-evidence replay plus a new controlled test, not byte-identical OS scheduling.

## Verification and resources

Go1.27.4 darwin/arm64, macOS27.2.1; declared M5/32GB. GOMAXPROCS=2, serial packages, temporary cache, GOPROXY=off/GOSUMDB=off; at most three local run-owned nodes. No downloads, cloud, prolonged benchmark or physical crash. Process crashes remain confined to children owned by historical tests. Diagnostic inspections are bounded and callbacks must not block on I/O or mutate the node.

| Check | Result |
|---|---|
| Complete suite | `go test -p=1 ./... -count=1 -timeout=180s` PASS, no exclusions; including1788 historical M13 images |
| Final changed components | safetycheck/snapshotinstall/CLI/snapshot/statemachine rerun PASS; last three-component rerun after worker instrumentation:11.847s/2.143s/0.821s; snapshot37.554s/statemachine0.103s |
| New-component race | PASS: safetycheck21.619s, snapshotinstall2.040s, CLI10.583s; selector below |
| Representative legacy race | NamespaceAcceptanceFiveCases, FullCRCAndIncompleteTail, SavedReplayFixtures and M12 manifest: PASS,5.256s; not the complete enumeration |
| T-024 | PASS: first sample catch-up112.529ms, election+GET775.080ms; both below3s with available storage/CPU and unsaturated quotas. Not an M15 benchmark |
| T-030 | Config/public bind, MaxBody+1 payload, oversized keys/values, root0755 and actual permissions: PASS in the dedicated run |
| T-031 | PASS: process under `examples/m14/offline.sb`, external connection denied before connecting, complete loopback managed cycle;3.46s in the first positive run. Host settings unchanged |
| Static/formats/documents | gofmt, vet, ARM64 build, canonical fixtures and links/IT-EN parity PASS; final process inspection recorded below |

Actual selector: `go test -race -p=1 ./internal/safetycheck ./internal/snapshotinstall ./cmd/quorumkv-check -run 'Test(Execution.*|HistoryFirstCompletedUnknownAndReduction|HistoryUnknownMayBeRequiredByLaterRead|M14Checker.*|DetailedAndExecutionDiagnosticInputs|SavedManifestReadOnlyAndInconclusiveExit|InvalidCheckerInput)$' -count=1 -timeout=75s`. It does not instrument the complete20 histories or15 schedules: representative apply/session/ack cases, negative/unknown history and M13 base4 restore/install/restart are used. The namespace subset runs `-run '^(TestNamespaceAcceptanceFiveCases|TestNamespaceFullCRCAndIncompleteTail|TestNamespaceSavedReplayFixtures|TestSavedManifestFixtureReplay)$' -timeout=45s` on faultsim alone. Both PASS.

Final partial-material checks PASS natively (snapshotinstall0.492s/checker1.006s) and under race (2.097s/10.605s). `TestExecutionRecoveredCheckpointNeedsHistoricalProof` explicitly checks recovery without earlier proof: after the last refinement all safetycheck tests (12.391s), that race case (4.202s), vet and build were rerun, all PASS.

The complete suite ran once and affected components were rerun on the final version; the last report-only diagnostic fields are also checked by `TestDetailedAndExecutionDiagnosticInputs`, `TestExecutionActualM12ApplyKVAndDurableACK` and `TestPositiveScopedResultsAndReadOnly` (CLI0.704s/checker0.601s), followed by vet/build. Static fixture-validator expectations remain separate from Go parser/recovery tests included in the suite.

The previous90s race remains **TIMEOUT**, not PASS: it was inside the PublicationCoverage walk, with an active JSON serialization/model-materialization stack. Complete ordinary suite and representative race subsets advance and terminate, evidence consistent primarily with instrumented enumeration cost, not a mathematical exclusion of every stall. This sprint never reruns the entire state space under race or indiscriminately raises its timeout.

Initial sprint race: **test-harness FAIL**, a shared5s context covering collection and multiple checks, correctly yielding INCONCLUSIVE. The case is reduced to three operations without raising that budget. The first repetition's fixture selector confused a fresh failed CAS with its cached retry; corrected by checking original index too. These are not data-race reports or M13 regressions. Another snapshot rerun without permission to open local ports was refused by the environment (`bind: operation not permitted`): it is not claimed PASS and is repeated in the authorized context.

The first offline-script attempt failed because of relative fixture paths, then corrected without policy/database changes. The script compiles before applying network denial to the child, never changing global settings. It verifies EPERM/EACCES towards192.0.2.1 and runs actual PUT/GET/DELETE/CAS/dedup/compaction/InstallSnapshot/failover/offline-GC/fencing/restart. Final script execution PASS in4.48s; observed probe error: `connect: operation not permitted`. The ordinary T-031 test skip is not acceptance evidence; only explicit script execution counts.

Regenerable logs under `/tmp/quorumkv-m14-sprint-`: full, targeted, snapshot, history, schedules, availability, offline, security, race and corrections, vet, build, fixtures. Tests, deterministic scenarios and commands are in the repository; validity does not depend on retaining temporary logs.

## Acceptance and exact remaining obligations

| Original requirement | Status and obtained evidence |
|---|---|
| NFR-001 / AC-021 / T-021 | PARTIALLY VERIFIED:15 base-zero schedules and new commit/apply/ack checks; separately verified M13 prefixes. The same Raft stream does not yet compare all future leaders against the ghost through compaction |
| NFR-002 / AC-022 / T-022 | VERIFIED in the official20-small-history domain, with witnesses, reduced counterexample, unknown and first-definitive-response handling |
| NFR-004 / AC-024 / T-024 | VERIFIED under the conditional local3s target, follower catch-up and leader stop followed by GET |
| NFR-010 / AC-030 / T-030 | VERIFIED in the dedicated suite above; no new network exposure |
| NFR-011 / AC-031 / T-031 | VERIFIED autonomous offline integration, with external traffic denied to the process and working loopback |
| General C-03 | CONDITIONALLY READY, not closed by adding separate tests that remain uncorrelated in the complete service |

| Remaining original requirement | Evidence already obtained | Missing work/proof | Observed correctness issue | Required closing test |
|---|---|---|---|---|
| NFR-001 / AC-021 / T-021, ghost after compaction | Retained M12 ghost,15 schedules and M13 attestations with earlier history, actual InstallSnapshot/restart | Feed the same general checker actual leaders and verified prefixes through managed compaction/install/failover; comparing current truncated logs alone is insufficient | No demonstrated runtime violation; combined coverage INCONCLUSIVE | Three nodes, committed history captured before truncation, leader change after compaction and installed follower, comparison against the full ghost; negative missing/modified committed prefix |
| C-03, complete ack/apply/snapshot correlation | M12 barrier/quorum/ack PASS; actual M13 File.Sync/recovery/images/sessions; historical M13 ack assertions retained | Correlate managed-service request/RPC, durable publication, final InstallSnapshot ack, leader progress, apply and HTTP completion. Partial chunks are not replication proof; these runtime events are missing from the new stream | No demonstrated regression; isolated M13 COMMIT/INV-06 INCONCLUSIVE, never certified by a hash | Lost final ack/term change and ack before durable CURRENT, checked with distinct quorum and absolute indices; production behavior unchanged |

These remainders require neither a new database-format decision nor a new physical guarantee: integration/verification work remains. No approval chain or M13/M15 reassignment is introduced. M14 remains **IN PROGRESS — EXACT REMAINING REQUIREMENTS**.

M13 remains **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**:66 cuts/1788 images/12 negative P2 cases and CRC-A13 fail-closed retained, no B fallback or promotion of P1-final to global safety. Historical reports, ADRs, canonical fixtures and dependencies unchanged. Final HEAD `08ab2fc` verified, identical to baseline; edits left for the owner without commit. Additional cost **€0**; M15 not started.

Final read-only process inspection: no remaining QuorumKV or Go test binary. IT/EN links, fences, IDs, technical blocks, tables and measured values checked; no placeholders. Final working tree contains only sprint changes and remains uncommitted.
