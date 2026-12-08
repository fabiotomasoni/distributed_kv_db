# QuorumKV — Final release, privacy and project closure

[Index](README.md) · [Italiano](../it/final-release-security-and-closure.md)

**REV-015 — Operational verification in progress.** Subsequent mandate authorizes tools, commits and selective update of the same remote. Following REV-013/REV-014 sections retain historical BLOCKED results. Three private test constants replaced exactly without logic changes; rewrite and final gates are in progress.



**REV-013 — QUORUMKV — FINAL CLOSURE BLOCKED.**

M01–M16 retain approved technical completion. Current suite, race, demo and reproducibility PASS. Requested final closure is blocked by private paths in reachable commits and the need to determine treatment of historical Finder binaries. Current files sanitized; no history rewrite authorized or performed. No real credential detected in inspected text content.

## Baseline and scope

Branch `main`; HEAD `483b57953da10189a0f8c2198437b713ff51149b`. Initially clean. M16 `56b3dd7`, audit `0917e0e`, Apache 2.0 adoption `483b579` manually recorded; last ten commits checked. Inspected 465 initially tracked files, text files and new delivery files. Scope: privacy, documentation, numbering, metadata and inventory tool, without database or official test changes. [Evidence and exact change list](../measurements/final-release-check-v1.json).

## Privacy: current files and history

Before sanitization: 22 local path references in six files: three actual home references, 17 machine-specific temporary paths and two unnecessary local toolchain paths. Values are not reproduced here. Three generic home paths in `internal/raft/live_switch_test.go` are synthetic rejection inputs, not private paths: retained without changing the test. Public module namespace and author attribution deliberately retained; no device-derived author email or password-bearing remote URL found.

| Publishable file | References sanitized |
|---|---|
| `docs/en/milestone-m14-final-acceptance.md` | 1 |
| `docs/it/milestone-m14-final-acceptance.md` | 1 |
| `docs/measurements/final-project-organization-v1.json` | 3 |
| `docs/measurements/m15-baseline-v1.json` | 4 |
| `docs/measurements/m16-delivery-inventory-v1.json` | 4 |
| `docs/measurements/m16-demo-v1.json` | 9 |

Used `<PROJECT_ROOT>`, `<TEMP_DIR>`, `<TOOLCHAIN_ROOT>`; generator also uses `<GO_TOOLCHAIN>`/`<PYTHON_TOOLCHAIN>`. These are descriptive metadata in selected reports, not canonical replay inputs. Structural comparison against HEAD: numeric measurements, responses, operations, seeds and original digests unchanged; only path strings changed in M15/M16. Historical digests still refer to unredacted originals, not the new JSON. No canonical fixture or reproducible source trace changed.

Local scan: private PEM keys, common tokens, credential URLs, assigned passwords/secrets, home/temporary/toolchain paths, emails and private networks; sensitive untracked files inventoried without displaying contents. No real secret confirmed; no credential revocation/rotation required by a finding. Not certification against every possible encoding, entropy pattern or hidden datum.

History: all objects reachable from all local refs: **52 commits, 453 trees and 1424 blobs**, about 18.34 MB; text blobs read completely, all commit messages scanned, standard attribution reviewed separately. No real text secret detected; old blobs retain the same three home references and 17 private temporary paths. Two historical toolchain paths are unnecessary environment information, not credentials. Scan excludes reflogs, unreachable objects, remote copies and external backups.

Binaries: four current `.DS_Store` files, five unique historical versions. Finder signatures checked and ASCII/UTF-16 sensitive-pattern searches negative; absence of private content throughout binary payload **INCONCLUSIVE**, not PASS. No source/config/script dependency: exactly four files removed only from index with `git rm --cached`; physical presence and SHA unchanged. Existing `.gitignore` sufficient. No broad cleanup or local deletion. Old blobs remain in history.

## Stable numbering and preserved dates

Replaced **581 organizational text references** and updated **1 date-based link fragment**: **582 references total**. Twelve pre-existing revision batches ordered by documentary evidence become REV-001…REV-012; this audit is REV-013, successor of the assigned maximum, not a number computed from today’s date. Each ID denotes a documentary batch, not a new milestone or decision. M01–M16, M13 phases, ADR, AC, T, C and NFR unchanged. One bilingual register: repeated IDs reference the same batch, not duplicate decisions.

| ID | Documentary batch |
|---|---|
| REV-001 | Initial design and inventory |
| REV-002 | Local machine, applier and storage preparation |
| REV-003 | Storage, RPC and early Raft gates |
| REV-004 | Initial API |
| REV-005 | Recovery, reads, sessions and faults |
| REV-006 | Early persistent snapshot phases |
| REV-007 | Installation, switch and isolated retention |
| REV-008 | Offline coordination and trigger proposal |
| REV-009 | Trigger contract and namespace model |
| REV-010 | Operational acceptance and final verification |
| REV-011 | Verification evidence consolidation |
| REV-012 | M14–M16 closure and organization audit |
| REV-013 | Current privacy and final release check |

Preserved legal/copyright text and Apache 2.0 month/year, two bibliography access dates, external versions, experimental timestamps/dates, durations, timeouts and replay intervals. Protocol/log, fixture and commit timestamps not replaced. In the previous audit JSON only its organizational date became `document_revision: REV-012`; experimental results unchanged. No structural reordering or semantic change to accepted ADRs.

## License, dependencies and generated files

Complete Apache 2.0 `LICENSE` checked against installed CUPS canonical copy: text matches after normalizing whitespace, HTML-rendered list labels and appendix heading punctuation. Nine sections and appendix present; license bytes unchanged against HEAD. Corrected inherited README “license unselected” notice. No NOTICE added: no new redistributed dependency/third-party content requiring one identified; no invented copyright holder. One module, Go stdlib, no external module; `go.sum` unnecessary.

Only `scripts/inventory-m16.py` corrected: checkout-relative module metadata, neutral toolchain-license paths and detection of now-present license. Regenerated output verified without private paths; unexpected external module refused. No measurement, workload or database change. Retained M16 inventory remains a redacted historical snapshot with historical digests, not a current all-file manifest after this revision.

## Current tests and reproducibility

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=/tmp/quorumkv-go-cache GOMODCACHE=/tmp/quorumkv-final-release-modcache
go test -p=2 ./... -count=1 -timeout=120s
go vet -p=1 ./...
GOOS=darwin GOARCH=arm64 go build -p=1 ./...
python3 docs/fixtures/verify_canonical_v1.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
python3 scripts/demo-m16.py --output /tmp/new-quorumkv-release-demo
python3 scripts/verify-m16-docs.py
```

| Gate | Result | Duration | Notes |
|---|---|---|---|
| Go suite | PASS | 94.038s | All packages, no arbitrary exclusions; package list in evidence JSON. |
| Race runtime/Raft/checker | PASS | 78.747s | Actual node/Raft/checker PASS; snapshot had no match in first selector and is not counted as evidence. |
| Race snapshot mirato | PASS | 3.166s | Three actual tests: nonzero compaction, corruption without fallback, unlink/cancel race PASS. |
| Demo M16 in checkout separata | PASS | 16.510s | Nine experiments PASS; manifest, external-network denial and owned-child shutdown verified. |
| gofmt / vet / build ARM64 | PASS | gofmt 0.048s; vet 0.178s; darwin_arm64_build 0.392s | No Go changes needed; exit0. |
| Fixture / M15 / inventario | PASS | canonical_fixtures 0.021s; m15_recomputation 0.019s | Vectors, statistics and metadata rechecked; no new benchmark. |
| Namespace race storico | TIMEOUT | 90s | Retained, not rerun. |
| Model CLI PREFIX | INCONCLUSIVE | — | Property unexercised; independent History PASS distinct. |
| Privacy binari storici | INCONCLUSIVE | — | Pattern scan is not full payload decoding/certification. |

Exact race commands, durations, exit codes and packages retained in evidence JSON. First anchored selector `TestM16.*|TestM14ManagedFinalClosure|TestM15ManagedLifecycleResources|TestCompactionTrigger.*|TestExecution.*` plus evidence-listed history/CLI cases; 90s timeout. Second exact selector `TestIsolatedCompactionRepeatedNonzeroBaseAndImmutableGenerations|TestGCIsolatedMutationAtUnlinkAndCancellation|TestCompactedGenerationCorruptionNeverFallsBackOrRepairsSource`, 30s timeout. No massive namespace race enumeration; historical TIMEOUT does not become PASS.

Separate local Git copy without hardlinks, populated with exact uncommitted candidate files: all-package build, config/codec tests, fixtures, docs and demo PASS without original development-path dependencies. Not described as clean checkout of a nonexistent final commit: owner must record candidate commit. Fixtures/config/scripts run from root; Go 1.27.4 darwin/arm64, macOS 27.2.1, declared M5/32 GB environment. No global configuration changed. Synthetic data, at most three nodes per experiment, €0 budget, no cloud/container or prolonged stress.

Demo manifest, nine-experiment details and full replay retained in expected private local output; only nonsensitive summary in repository. Fresh checkout does not guarantee identical process scheduling. Cleanup uses only registered children, stop/wait and managed offline diagnosis; final OS census checked separately. Expected private temporary outputs are regenerable, not distributed prerequisites.

## Changed files and final state

Exact per-file list with reason in evidence JSON: IT/EN/README numbering, one anchor link, two M14 reports and four JSON path metadata, inventory generator privacy/license, final-status indexes; two new reports and one final JSON. Four index removals already staged; other changes left to owner. `.gitignore` and LICENSE unchanged. No Go source, official test, canonical fixture, Raft/WAL/snapshot/recovery/API/GC/fencing change; no local deletion, commit, push, tag or publication.

## Blockers and sole remaining actions

| Priority / requirement | File or component | Evidence | Severity | Minimum action | Closing verification |
|---|---|---|---|---|---|
| P0 — history privacy | Git: six files above and five Finder versions | Confirmed private paths in commits; binary payload not certified | Blocks requested publication readiness, not a database defect | Owner authorizes history treatment: separate remediation or history-free source delivery with explicit scope; assess/exclude old binaries. Audit does not rewrite commits | Scan actual distribution material free of unauthorized private data; full new-history scan if remediation chosen |
| P1 — final recording | Current revision package | Final changes uncommitted by mandate | Administrative, after P0 | Owner reviews and manually commits | Clean status and verifiable final-revision checkout |
| P2 | No new development needed | M01–M16 technically complete | Nonblocking | No new feature/milestone proposed | Not applicable |

No mandatory credential rotation identified: if binary review found a secret, revocation/rotation must precede publication and working-tree removal is insufficient. No absolute security, total recoverability, hardware/APFS certification or production-readiness claim. Licensing does not authorize exposing private data.

**QUORUMKV — FINAL CLOSURE BLOCKED. QuorumKV cannot yet be declared closed because of confirmed historical private paths and unresolved treatment of binary metadata in history.** Manual commit follows separately from technical requirements. Additional cost **€0**.
