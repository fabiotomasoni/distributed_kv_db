# QuorumKV — Final project organization and completion audit

[Index](README.md) · [Italiano](../it/final-project-organization-review.md)

**REV-015 — QUORUMKV — PROJECT COMPLETED, FINAL RELEASE VERIFIED.** [Evidence / Evidenze](final-release-security-and-closure.md). M01–M16 accepted within documented scope / accettate nel perimetro documentato.

REV-012. **A technical: READY. B organizational: READY WITH MINOR ACTIONS. C delivery: READY WITH MINOR ACTIONS.** No P0. One mandatory administrative remainder: review and manually record this audit and its small corrections in Git. M01–M16 technically complete within approved scopes; no new milestone or feature required.

## Baseline and integrity

Branch `main`, HEAD `56b3dd738c36837f8876da4de7aeed33de377007` (`test(demo): complete M16 final acceptance`). Initial `git status --short` empty; last 10 commits and complete sequence inspected. M16 already manually recorded after M15 `a06fa22`; incremental M13/M14 revisions are coherent ancestors, not missing milestones. No pre-existing local changes. Final tree dirty only for this audit’s documents/indexes, `.gitignore` and evidence; exact list in [audit evidence](../measurements/final-project-organization-v1.json). No commit/push/tag/reset/clean or automatic deletion.

Baseline: 461 tracked files, 221 Go files, 126 Go test files, 22 internal packages, three commands. Four `.DS_Store` files were already tracked: retained; the new ignore rule prevents additions but does not remove historical files. No tracked executable, operational WAL/snapshot, CURRENT/STATE/LOCK, log or bytecode found. Local common private-key/token pattern scan negative; no authorization/password/token/secret fields in measurement evidence. Client IDs, payloads, PIDs, temporary paths and hardware are declared synthetic data/provenance. Heuristic scan, not certification that every possible secret or private metadata item is absent.

## Components and artifacts

| Area | Purpose, dependencies and assessment |
|---|---|
| `cmd/` | quorumkv: server/managed; quorumkv-sim: scenario/replay; quorumkv-check: checker. Thin CLIs; internal libraries and stdlib. |
| `statemachine`, `applier`, `committed` | Separated KV semantics, worker/ownership, replay and v2 sessions. Direct tests, backlog and independent models. |
| `storageformat`, `storagefs`, `wal` | Stateless codec, Darwin/APFS primitives, log/hard state. Canonical/error tests; no migration or new physical guarantees. |
| `raft`, `config`, `peerprotocol`, `transport` | Event core, static configuration and HTTP adapter. Build/go list have no import cycles; serialized owner and Sync before dependent output. |
| `node`, `server`, `clientapi` | Lifecycle, managed entry and HTTP separated from Raft decisions; no CLI surface for test-only faults/clocks. |
| `snapshot`, `snapshotinstall`, `managedfs` | Capture/publication, transfer and ownership/fencing; one reused H.1 executor. GC only offline and managed. |
| `diagnostics`, `checktrace`, `safetycheck`, `faultsim`, `strictjson` | Bounded observations, independent oracle/checker and fault models, strict parsing. Not a second production runtime. |
| `scripts/`, `examples/` | 7 scripts: measurements/verifiers/demo/offline; 8 JSON examples/local profile. ROOT resolved from file, no required hardcoded /Users path. |
| `docs/fixtures/`, `docs/measurements/`, `docs/{it,en}/` | Versioned canonical fixtures, M15 samples and M16 summaries; specifications/ADRs/historical reports. Intentional historical repetition, not duplication to delete automatically. |

Sources and fixtures remain in the repository. Native traces, synthetic databases, logs and binaries are temporary outputs regenerable from commands/seeds. The M16 inventory is its historical delivery snapshot, not an updated hash manifest for this audit; it was not rewritten. Temporary evidence paths are not build prerequisites. No required refactor or structural reorganization identified.

## Milestones: objective, evidence and history

Every row is VERIFIED within its original scope, with linked tests/report; the commit is a concrete history anchor, not necessarily the milestone’s sole commit. Early subsets depend on later gates, all reached by M16 closure.

| ID | Objective / final source | Git | Actual tests / criterion |
|---|---|---|---|
| M01 | [KV deterministica / deterministic KV](milestone-m01.md) | `e131688` | [T-008/T-009](../../internal/statemachine/machine_test.go) |
| M02 | [Ownership/applier](milestone-m02.md) | `9a73963` | [T-008/T-018](../../internal/applier/lifecycle_test.go) |
| M03 | [WAL/recovery locale / local](milestone-m03.md) | `79d24f0` | [T-013](../../internal/wal/store_test.go) |
| M04 | [Configurazione/RPC / Configuration/RPC](milestone-m04.md) | `05898d7` | [T-001/T-002/T-003/T-029](../../internal/node/m04_test.go) |
| M05 | [Elezioni/heartbeat / Elections/heartbeat](milestone-m05.md) | `19703fd` | [T-004/T-005](../../internal/raft/simulation_test.go) |
| M06 | [Replica/conflitti / Replication/conflicts](milestone-m06.md) | `937ec79` | [T-006](../../internal/node/m06_test.go) |
| M07 | [Commit/apply](milestone-m07.md) | `be097f4` | [T-007/T-008](../../internal/node/m07_test.go) |
| M08 | [HTTP/client](milestone-m08.md) | `6e30675` | [T-009/T-012](../../internal/clientapi/contract_test.go) |
| M09 | [Runtime/process recovery](milestone-m09.md) | `4062142` | [T-014/T-018/T-023](../../internal/node/m09_test.go) |
| M10 | [GET nel log / Logged GET](milestone-m10.md) | `3dd071a` | [T-019/T-009](../../internal/node/m10_test.go) |
| M11 | [CAS/sessioni / CAS/sessions](milestone-m11.md) | `18a2932` | [T-010/T-011/T-012](../../internal/node/m11_test.go) |
| M12 | [Fault/replay/diagnostica / diagnostics](milestone-m12.md) | `dbafd18` | [T-017/T-020/T-028](../../internal/faultsim/runner_test.go) |
| M13 | [Snapshot/compaction/GC offline/fencing](milestone-m13-operational-closure.md) | `3d5ea00` | [T-015/T-016/T-026](../../internal/node/managed_operational_test.go) |
| M14 | [Checker indipendente / Independent checker](milestone-m14-final-acceptance.md) | `3d5e8e0` | [T-021/T-022/T-024/T-030/T-031](../../internal/node/m14_closure_test.go) |
| M15 | [Misure limitate / Bounded measurements](milestone-m15-acceptance.md) | `a06fa22` | [T-025/T-026](../../internal/node/m15_resources_test.go) |
| M16 | [Demo/revisione/consegna / Demo/review/delivery](milestone-m16-acceptance.md) | `56b3dd7` | [T-027/T-032/T-031](../../internal/node/m16_partition_test.go) |

## Complete requirement register

Normative inventory: 20 FR + 12 NFR, 32 AC and 32 primary tests. Sources: [requirements](requirements.md), [criteria](acceptance-criteria.md), [matrix](traceability.md), [test catalog](testing-strategy.md). All following rows VERIFIED within the approved domain. PARTIAL/BLOCKED: no demonstrated mandatory remainder; NOT APPLICABLE is not used to close requirements. FUTURE IMPROVEMENT applies only to excluded extensions below. Evidence column is a concrete entry point; the report includes other subcases and limitations.

| ID / status | AC / T | Implementation and evidence | Report / limit |
|---|---|---|---|
| FR-001 VERIFIED | AC-001 / T-001 | `config`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): startup/identity |
| FR-002 VERIFIED | AC-002 / T-002 | `config`; [test](../../internal/config/session_profile_test.go) | [M04](milestone-m04.md): static 3 |
| FR-003 VERIFIED | AC-003 / T-003 | `peerprotocol, strictjson, transport`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): JSON/size/identity |
| FR-004 VERIFIED | AC-004 / T-004 | `raft, wal`; [test](../../internal/raft/simulation_test.go) | [M05](milestone-m05.md): 20 seeds |
| FR-005 VERIFIED | AC-005 / T-005 | `raft`; [test](../../internal/raft/simulation_test.go) | [M05](milestone-m05.md): 100 heartbeat rounds |
| FR-006 VERIFIED | AC-006 / T-006 | `raft, wal`; [test](../../internal/raft/replication_simulation_test.go) | [M06](milestone-m06.md): prefix/conflict/restart |
| FR-007 VERIFIED | AC-007 / T-007 | `raft, wal`; [test](../../internal/raft/commit_simulation_test.go) | [M07](milestone-m07.md): current-term quorum |
| FR-008 VERIFIED | AC-008 / T-008 | `applier, committed`; [test](../../internal/raft/application_test.go) | [M07](milestone-m07.md): backlog/ghost/replay |
| FR-009 VERIFIED | AC-009 / T-009 | `clientapi`; [test](../../internal/clientapi/contract_test.go) | [M10](milestone-m10.md): absent/empty/delete/GET |
| FR-010 VERIFIED | AC-010 / T-010 | `statemachine, clientapi`; [test](../../internal/node/m11_test.go) | [M11](milestone-m11.md): concurrent CAS |
| FR-011 VERIFIED | AC-011 / T-011 | `committed, applier`; [test](../../internal/committed/sessions_test.go) | [M11](milestone-m11.md): v2 / 1024 / no eviction |
| FR-012 VERIFIED | AC-012 / T-012 | `clientapi, raft`; [test](../../internal/node/m11_test.go) | [M11](milestone-m11.md): unknown / retry / original index |
| FR-013 VERIFIED | AC-013 / T-013 | `wal, storagefs`; [test](../../internal/wal/store_test.go) | [M03](milestone-m03.md): Sync / cuts / M05–M14 integration |
| FR-014 VERIFIED | AC-014 / T-014 | `wal, node`; [test](../../internal/node/m09_test.go) | [M09](milestone-m09.md): committed only / M13 snapshot |
| FR-015 VERIFIED | AC-015 / T-015 | `snapshot, snapshotinstall, node`; [test](../../internal/node/m13_install_test.go) | [M13](milestone-m13-operational-closure.md): chunks / term / epoch / sessions |
| FR-016 VERIFIED | AC-016 / T-016 | `snapshot, managedfs`; [test](../../internal/faultsim/namespace_closure_test.go) | [M13](milestone-m13-operational-closure.md): AC16-01/02/03 / finite / fail-closed |
| FR-017 VERIFIED | AC-017 / T-017 | `diagnostics, clientapi`; [test](../../internal/node/m12_test.go) | [M12](milestone-m12.md): redacted status/logs |
| FR-018 VERIFIED | AC-018 / T-018 | `node, server, applier`; [test](../../internal/server/process_test.go) | [M09](milestone-m09.md): drain / 5s / unknown |
| FR-019 VERIFIED | AC-019 / T-019 | `raft, clientapi`; [test](../../internal/node/m10_test.go) | [M10](milestone-m10.md): new isolated GET / exact slot |
| FR-020 VERIFIED | AC-020 / T-020 | `faultsim`; [test](../../internal/faultsim/runner_test.go) | [M12](milestone-m12.md): seed / manifest / bounded models |
| NFR-001 VERIFIED | AC-021 / T-021 | `safetycheck, checktrace`; [test](../../internal/safetycheck/schedules_test.go) | [M14](milestone-m14-final-acceptance.md): 15 schedules + actual managed chain |
| NFR-002 VERIFIED | AC-022 / T-022 | `safetycheck`; [test](../../internal/safetycheck/history_test.go) | [M14](milestone-m14-final-acceptance.md): 20 histories / <=12 ops / counterexample |
| NFR-003 VERIFIED | AC-023 / T-023 | `wal, node, snapshot`; [test](../../internal/node/m13_process_test.go) | [M14](milestone-m14-final-acceptance.md): process crash / recoverable majority |
| NFR-004 VERIFIED | AC-024 / T-024 | `raft, node`; [test](../../internal/node/m14_acceptance_test.go) | [M14](milestone-m14-final-acceptance.md): healthy local stabilization / 3s target |
| NFR-005 VERIFIED | AC-025 / T-025 | `scripts, clientapi`; [test](../../internal/node/m15_resources_test.go) | [M15](milestone-m15-acceptance.md): 9 windows / no saturation SLO |
| NFR-006 VERIFIED | AC-026 / T-026 | `statemachine, applier, wal, snapshot`; [test](../../internal/node/m15_resources_test.go) | [M15](milestone-m15-acceptance.md): logical/queue/disk + sampled RAM/CPU |
| NFR-007 VERIFIED | AC-027 / T-027 | `docs, scripts`; [test](../../scripts/verify-m16-docs.py) | [M16](milestone-m16-acceptance.md): IDs/links/examples + semantic review |
| NFR-008 VERIFIED | AC-028 / T-028 | `faultsim`; [test](../../internal/faultsim/review_test.go) | [M12](milestone-m12.md): fake clock / storage / replay |
| NFR-009 VERIFIED | AC-029 / T-029 | `build, storagefs`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): darwin/arm64 only |
| NFR-010 VERIFIED | AC-030 / T-030 | `config, strictjson, storagefs`; [test](../../internal/node/m14_acceptance_test.go) | [M14](milestone-m14-final-acceptance.md): loopback / permissions / hostile input |
| NFR-011 VERIFIED | AC-031 / T-031 | `scripts, node`; [test](../../internal/node/m14_acceptance_test.go) | [M16](milestone-m16-acceptance.md): external-network denial / D-01–D-09 |
| NFR-012 VERIFIED | AC-032 / T-032 | `scripts, go.mod`; [test](../../scripts/inventory-m16.py) | [M16](milestone-m16-acceptance.md): no external modules / EUR0 |

C-01/OQ-05 VERIFIED: fixtures/codec/v2/config (M03/M04/M11/M13). C-02/OQ-01 VERIFIED within local Darwin/APFS contract and managed path (operational M13): no hardware certification. C-03 VERIFIED within M07 backlog, M10 reads, M11 sessions, M13 handoff and M14 checker gates. CONDITIONALLY READY in earlier reports is historical. ADR-005/ADR-010: H.1 accepted in H.3, J ratified in K and OP-M13-01/02 accepted; Phase I runtime GC proposals remain PROPOSED. Other original Proposed ADRs are not ratified by this audit.

**AC-016 qualification:** ratified AC16-01/02/03 and [multi-axis report](milestone-m13-ac016-acceptance-reporting.md) distinguish safety, P1-material, P1-final and P2. The 66 cuts/1788 images do not establish total recoverability or automatic B selection; CRC-A13 is fail-closed. No arbitrary criterion change to declare PASS. [Operational closure](milestone-m13-operational-closure.md) and [finite final evidence](milestone-m13-final-acceptance.md) define the approved qualification.

## Build, demo and quality gates

Go 1.27.4 darwin/arm64, macOS 27.2.1 host, declared MacBook Pro M5/32 GB. One module, stdlib only, no external `require`: `go.sum` absent because unnecessary. Python 3 stdlib/Git/macOS tools documented for demo/tests, not runtime services. No account, cloud, container, payment or external secret needed; managed permission is locally generated by init, kept privately and rotated, not preinstalled.

Clean local HEAD clone without hardlinks: empty status, all-package build, docs/fixture checks and module graph PASS. No dependency on personal files or historical outputs. Current audit changes documents/ignore only; compiled sources equal HEAD. Go initially reported a containment-denied cache write despite exit0: build rechecked without warning using an explicit temporary module cache, without changing user configuration.

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=/tmp/quorumkv-go-cache GOMODCACHE=/tmp/quorumkv-final-audit-modcache
go test -p=2 ./... -count=1 -timeout=120s
go vet -p=1 ./...
GOOS=darwin GOARCH=arm64 go build -p=1 ./...
go test -race -p=1 ./internal/node ./internal/safetycheck ./cmd/quorumkv-check -run '^(TestM16.*|TestM14ManagedFinalClosure|TestM15ManagedLifecycleResources|TestExecution.*|TestHistoryFirstCompletedUnknownAndReduction|TestHistoryUnknownMayBeRequiredByLaterRead|TestDetailedAndExecutionDiagnosticInputs|TestSavedManifestReadOnlyAndInconclusiveExit|TestInvalidCheckerInput)$' -count=1 -timeout=75s
python3 docs/fixtures/verify_canonical_v1.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
python3 scripts/verify-m16-docs.py
```

| Gate | Result and scope |
|---|---|
| Go suite | PASS: complete suite, no exclusions; explicitly inactive helpers not counted as independent cases. |
| Race mirato / targeted | PASS: node 26.292s; safetycheck 30.710s; checker CLI 10.756s. |
| gofmt / vet / ARM64 build | PASS: no gofmt files, vet exit0, build exit0. |
| Fixture / M15 | PASS: canonical vectors and nine-window recomputation, no benchmark repeated. Actual parser/recovery in Go suite. |
| Checkout / moduli / processi | PASS: clean clone, only main module, no residual node/test in final census. |
| IT/EN | PASS: final whole-tree check, local links/IDs/examples and semantic review of changed documents. |
| Demo M16 | Recent historical PASS: nine experiments, 14.475s; not unnecessarily repeated. |
| Enumerazione namespace race | Historical 90s TIMEOUT retained; not rerun. |
| CLI modello / evidenza assente | Expected INCONCLUSIVE for unexercised PREFIX / incomplete input; History PASS separate. Expected checker-negative FAILs, not production defects. |

Reproduce demo with `python3 scripts/demo-m16.py --output /tmp/new-quorumkv-demo` from a Git checkout and fresh output: builds, starts at most three nodes, denies external network, saves manifest/results, stops/waits for children. [M16](milestone-m16-acceptance.md) separates socket, recovery-process and model profiles; inspect JSON/logs and never promote unknown/INCONCLUSIVE to success. README now links preparation/config/private auth/terminals, leader API, shutdown/restart and diagnosis; maintenance only through [managed runbook](milestone-m13-operational-closure.md). Retain inspection artifacts; manually remove only selected synthetic output after checking processes, never unknown directories.

## Corrections, documentation and limits

Applied corrections: README quick start/build/demo and API/operational cluster paths; obsolete 30s whole-suite timeout replaced with M16’s 120s command (current native snapshot package takes 39.426s). Current-reading notes in overview/architecture/requirements/criteria/matrix/testing/guide/demo without deleting history. ADR index clarifies H.1/J/OP ratifications and separate Phase I proposal without ratifying it. IT/EN/shared indexes link dossier. `.gitignore` adds only Finder/bytecode. No code, official test, fixture, policy or historical acceptance report modified.

Checked README/overview/architecture, installation/startup/config/API/errors/recovery/snapshot/compaction/maintenance/security/tests/measurements/demo/troubleshooting: linked specifications/runbooks exist with explicit historical limitations. No absolute local Markdown link found; temporary report paths are provenance, not prerequisites. Automatic technical parity does not certify external translation or Mermaid rendering; three historical M13 placeholder equivalences remain explicit verifier exceptions.

Operational invariants retained: explicit loopback IPs; static 3-member group and quorum 2; separate v1/v2, no migration; CURRENT sole authority, no B fallback; compaction publishes before switch without rewinding maps; runtime GC disabled. H.1 offline GC only on product-created managed home, three fully drained nodes with verified locks/lease/provenance; A/B protected and G eligible only with full coverage; durable fencing and rotated permission before explicit restart. Unknown files/roots or uncertain errors: refusal/quarantine, no auto-resume or manual marker removal. No authentication against malicious filesystem owner, physical high availability, universal APFS guarantee or general formal proof. M15 resources are samples, not saturation capacity or exact physical peaks.

Project license unselected: OQ-04 reserves the owner’s choice before public publication/distribution. No invented LICENSE or publication. Go/Python licenses and absence of external modules inventoried at M16; toolchains not redistributed. Local technical/academic delivery ready with stated limitations, not production certification.

## Exactly what remains

| Priority | Missing action | Why needed | Blocking? | Minimum intervention | Closing verification |
|---|---|---|---|---|---|
| P0 | None | No mandatory technical contradiction demonstrated | No | None | Gates above |
| P1 | Manually record audit and corrections | Final delivery reproducible from a clean revision | Yes, organizational closure; not technical | Owner reviews evidence-listed files and creates final commit | Empty git status --short and commit containing dossier/corrections |
| P2 | Choose license if publishing | OQ-04: prerequisite for public distribution | Only if publication chosen | Owner decision, then consistent LICENSE; no publication now | Explicit decision before distribution |
| P2 | Optionally remove four tracked .DS_Store files | Finder metadata unnecessary for source | No | Optional manual cleanup; audit deletes no files | No source/fixture removed; new additions ignored |

Order/dependencies: the sole P1 follows review of dossier/evidence; all involved files are listed in audit evidence. One manual intervention completes it, without new development or another milestone cycle. P2 items do not depend on technical closure and do not prevent READY; licensing becomes a condition before future publication. Audit logs/clone are expected temporary and regenerable outputs, not indispensable local files; digests/results retained in repository. Additional budget **€0**. Final HEAD unchanged; changes left to owner.

**Exactly 1 mandatory action remains to conclude QuorumKV: manually record the final audit package. No M01–M16 technical requirement remains open within the approved scope.**
