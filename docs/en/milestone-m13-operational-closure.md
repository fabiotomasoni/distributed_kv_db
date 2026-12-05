# M13 — Operational v2 closure

[Index](README.md) · [Italiano](../it/milestone-m13-operational-closure.md) · [Previous acceptance](milestone-m13-final-acceptance.md)

5 December 2026. **M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**. OP-M13-01/02 are approved by the project-owner mandate; this report records implementation/evidence without approving further runtime options. Runtime GC disabled. M14/M15 not started.

## Baseline and ratified decisions

Initially clean tree, HEAD `3fa2d20` (`docs(storage): record M13 acceptance results and operational blockers`), followed in observed history by `0dff070`, `714ae73`, `87dbcf2`, `d9652a5`. Previous closure sprint/N already committed and preserved. No agent reset/clean/commit.

- **OP-M13-01 — ACCEPTED:** explicit supported v2 entry with bootstrap, CURRENT/nonzero base and existing C/F/G/L.3/L.2 trigger. Historical WAL-only remains available on unmanaged roots; no v1→v2 migration.
- **OP-M13-02 — ACCEPTED:** one offline maintenance on a local managed cluster, three fully drained cooperative nodes, verified ownership/locks and one G. Includes mandate-authorized minimum durable administrative fencing. H.1/J policy unchanged; no live GC, arbitrary adoption or auto-resume.

ADR-005/010, H.1, J/K and L.2 compatibility: separate administrative record does not change snapshot/WAL/CURRENT, authority, Sync/commit/vote or client results. A/B and complete coverage remain mandatory. Previous “operational startup/maintenance and host fencing need approval” limitation is explicitly extended by OP-M13, not ignored. OP appendices in existing ADRs record only this extension; Phase I remains PROPOSED.

## Connected components

| Operational connection | Existing implementation/guarantee reused |
|---|---|
| `quorumkv managed init` | Existing v2 Config.Parse, BootstrapSessions/initial snapshot/identity; three new private roots, no adoption |
| `quorumkv managed node` / node.StartManaged | Shared cluster lease, OpenManaged→C snapshot-aware reader, existing Raft service/F RPC; no parallel runtime |
| Operational trigger | Same N/P/W/R/D/X machine and G/L.3 worker, defaults 6291456 bytes/2000 applied entries/30000ms; one admission, actual progress, terminal-based cooldown, distinct Evaluate/Rearm, no added ticker |
| Publication/handoff | B/G publisher, current suffix/hard state, durable CURRENT and coherent writer/core; no compaction unlink |
| InstallSnapshot | Existing F factory/digest/offset/epoch/ACK/catch-up; chunks alone never establish progress |
| Planning/maintenance | InspectGC, gcCovered/planner and **single H.1 executor**; managed adapter acquires new capability without duplicating unlink loop |
| Administrative read-only recovery | offlineRead/offlineScan extracted from K tests into shared helpers; existing Replay without repair/PrepareCompaction/RecoverCommitted, per-node C/sessions |

Historical internal ForTesting names are not operational flags: managed entry is real and uses product values. Private test clock/threshold override has no CLI/config route and is rejected outside historical temporary roots. Separate test starts real defaults on managed directories **outside** those roots. CLI test launches three real processes through the same Run as executable, without override.

## Operational v2 usage

Build using existing command (`go build -o /tmp/quorumkv ./cmd/quorumkv`). Prepare three private v2 JSON files from [M11 examples](../../examples/m11/n1.json), sharing cluster/members/hash, distinct node_id, absolute `data_dir` values **CLUSTER_HOME/n1**, **CLUSTER_HOME/n2**, **CLUSTER_HOME/n3**. CLUSTER_HOME must be a canonical, nonexistent APFS path under an existing parent; config files stay outside CLUSTER_HOME. Do not pass wrapped `configuration-v2-sessions.json` fixture as configuration.

```sh
umask 077
/tmp/quorumkv managed init -home /path/cluster -configs /path/n1.json,/path/n2.json,/path/n3.json
/tmp/quorumkv managed node -home /path/cluster -node n1 -authorization "$AUTH"
/tmp/quorumkv managed node -home /path/cluster -node n2 -authorization "$AUTH"
/tmp/quorumkv managed node -home /path/cluster -node n3 -authorization "$AUTH"
```

Init returns `{"authorization":"…"}` JSON only after all barriers/closes. Keep value privately outside data directories and assign AUTH; run the three node commands in separate terminals/processes. It is the supervisor-controlled local restart permission, not an account/authentication service. Possession implies no security against a malicious filesystem owner. Do not place it in application logs. Only existing loopback HTTP/RPC endpoints; no new administrative HTTP.

Startup never implicitly bootstraps: init creates new roots only. Never copy roots, alter markers or adopt existing M11/v1 directories. Historical `quorumkv node -config FILE [-bootstrap]` retains behavior on unmanaged roots; managed roots reject that path and legacy openers before writers. Managed bootstrap is v2; v1 roots are not converted.

First compaction waits at least 30 s after boot and requires `(B>=6MiB OR A-b>=2000) AND A>b`; next interval starts at actual terminal, including failure. Defaults/config hash unchanged. Evaluate does not clear a D latch; correct cause and perform verified fresh startup or owner-contract Rearm, never retry loops. CLI exposes neither synthetic parameters nor rearm endpoint. Quota/reservation/inventory refusal/disarm/fail-closed follows L.2 without deleting data. K operational scope retains at most three generations/root: managed mode refuses fourth publication as admission capacity before effects. Guard applies to trigger/new InstallSnapshot receives/final publisher; obsolete retries retain existing F responses. At three generations offline maintenance is needed. This is no new retention rule: unqualified G/B still forbids cleanup, and quotas may limit progress without forced deletion.

## Offline maintenance and provenance

Initial supported scope is **creation only**, not adoption. Init mints three directories under new home, records configs/actual device+inode identities for home, cluster LOCK, roots and node LOCKs; publishes private MANAGED per root. Config/identity/hash, type/nlink/permissions, APFS, canonical root and inventory revalidated. Copied marker/different inode is no valid capability. Record alone does not prove process absence: nodes retain **shared cluster flock** through drain/Close; administrator requires **exclusive flock**, then three existing LOCKs in NodeID order. Cooperative readers/RPC/appliers/writers must finish before lease release. Uncertain writer Close retains lease until process exit. No claimed kernel census of foreign consumers.

SIGTERM all three nodes and await exit. Then:

```sh
/tmp/quorumkv managed diagnose -home /path/cluster
/tmp/quorumkv managed plan -home /path/cluster -target n1
/tmp/quorumkv managed gc -home /path/cluster -target n1 -candidate gen-N
```

Plan is a dry-run under real exclusion, without fence/write/unlink. Repeat exact candidate in gc; plan is rebuilt/revalidated, not accepted from edited JSON. Ineligible B/G means **refusal without delete**. One G, no TTL/disk-pressure policy/general cleanup. H.1 checkpoint and **entire suffix**, including speculation, must be covered; B remains archive at own checkpoint, never fallback for latest successes.

GC returns JSON with plan, six actions, removed paths and **new authorization** after verification/closes. Old value revoked: replace AUTH before explicitly restarting the three node commands. No admin command automatically restarts nodes. Unknown files, CURRENT.tmp, corruption, quotas or changed identity/inventory block operation. Home is exclusive cluster storage: no extra config/log files there.

## Durable fencing and why a marker alone is insufficient

Bounded administrative v1 format: STATE in home, MANAGED/FENCE in roots. JSON Payload/SHA-256 envelope; STATE 64 KiB, per-root controls 4 KiB. QWAL/QSN1, v2 identity/config and CURRENT selection unchanged. STATE contains three bindings, permission hash and maintenance session ID/static certificate of protected identities/hashes and per-node authoritative/B state. It records no GC step progress: **no journal/auto-resume**.

Before first unlink:

1. Cluster exclusion, three existing locks, provenance/inventory/recovery proof and fence/control quota reservation.
2. Generate new random permission, memory only; durably revoke old one in STATE, fenced mode, preoperation certificate.
3. Publish FENCE on **all three** roots: new `.next`, WriteAll, File.Sync, checked Close, rename, directory fsync/Close through approved adapter. STATE uses same order. Failed staging retained.
4. Reread/revalidate three fences, locks/identities/protected set, then fresh revalidated H.1 ticket.
5. Single existing loop: unlink G/wal → Sync G → unlink G/snapshot → Sync G → rmdir G → Sync root.

Before removing fences: fully verify CURRENT/A, independent B, dependencies, raw WAL/hard state and KV/sessions against certificate; close executor descriptors. Remove fences/Sync all roots, then synchronized STATE ready. **New permission is handed out only after successful Close of all locks/supervisor.** If process dies or Close fails even after successful Sync, new value was not handed out; old one opens no node. This also covers physically visible ready with uncertain final outcome: marker/rename alone never authorizes restart.

Startup checks checksum/version, staging/incompleteness, mode, permission, root/LOCK/MANAGED/FENCE **before** writers/listeners. Managed roots also rejected by WAL-only openers/generic Acquire. Cooperative operators cannot bypass exclusion with old startup flags. Corrupt/unverifiable files/inodes fail conservatively.

## Errors, quarantine and explicit resolution

After error/partial result/supervisor exit: no further unlink, rollback, B selection or automatic restart; roots/G residues retained. Fenced record/revoked permission/per-root fences retain startup denial after process loss. Do not remove them manually.

```sh
/tmp/quorumkv managed diagnose -home /path/cluster
/tmp/quorumkv managed resolve -home /path/cluster -session ID_FROM_DIAGNOSIS
```

Resolve is **explicit** administrative authorization: reacquire all locks, compare protected identities/file hashes/authoritative/B recovery to pre-unlink certificate. Only known missing G subset allowed; no reconstruction/resumed deletion. Changed/invalid protected data refuses and leaves fencing. After successful verification rotate permission again, durably finish exit, close and return new value. Partial G residue stays quarantined; it may disarm future compaction due to incomplete inventory, never normalized to restart trigger.

If STATE.next remains **before** central-fence publication, diagnose shows `unpublished_control=true`, ready mode: only then use `-session abort-unpublished-fence`. This checks inventories/recovery/absent fences on all roots before deleting unpublished **administrative** staging/rotating permission. WAL/snapshot untouched. Unreadable/corrupt STATE or unverifiable roots/provenance are not repaired: remain fail-closed. Lost permission outside attested maintenance never authorizes directory reset.

## Executed evidence

| Test | Concrete result |
|---|---|
| Supported entry | TestManagedCLIRealThreeProcesses: init/three real processes through server.Run/managed node, product values; leader/quorum/CAS/GET/retry/restart, offline admin refused during active runtime |
| Complete cycle | TestManagedOperationalLifecycleAndGC: supported StartManaged, synthetic clock/threshold only in test;29999/30000 ms, two natural compactions, follower empty at birth/InstallSnapshot, higher-term failover, nonzero-base restart, original successful/failed CAS/full KV/session comparison before/after GC |
| Operational limit | Fourth-generation regression: before fix cycle admitted attempt3/gen-4 outside K inventory; now P/Quota refusal with attempt2/no fourth file. L.2 thresholds/H.1 policy unchanged |
| Natural retention | First detached capture while writes advance; next capture at closed G checkpoint, no file/metadata manipulation forcing eligibility. A=gen-3/B=gen-2/G=gen-1, exact six actions/three removed paths |
| Outside old temporary scope | TestManagedProductionDefaultsOutsideTemporaryRoots: real-default startup/inventory on new private managed roots under project, outside os.TempDir |
| Actors/locks | Suspended capture worker, actual in-flight HTTP (100-continue/incomplete body), live node, cluster lease/occupied node LOCK: refusal without unlink |
| Negative preflight | TestManagedPreflightRefusals: unknown root, unverifiable MANAGED, invalid CURRENT, corrupt B, unknown files, inventory changed after plan |
| Fencing/errors | TestManagedFencingFaultsAndExplicitResolution: STATE before Sync, FENCE before Sync including third root, directory Sync error after rename, reported Close error after Sync, incomplete fence removal, supervisor Close, successful first unlink; no permission after uncertainty, old permission rejected on three nodes, verified resolution/preserved GET |
| Supervisor crash | TestManagedSupervisorCrashFencesAllNodes: owned exit73 children before unlink/after first unlink, parent reopens after actual lock loss; managed/legacy startup refused, then explicit verification/recovery |
| Corruption/quota | TestManagedCorruptAdministrativeStateIsFailClosed; TestManagedFenceReservationBoundary at−1/0/+1, plus rerun H.1/K quotas/L.3 admission |

Historical still-speculative suffix/double vote/chunk/lost ACK/epoch tests remain those named in [previous final package](milestone-m13-final-acceptance.md), rerun in pertinent regressions. New clocks/test seams unavailable as operational configuration. Real OS scenarios retain nondeterministic scheduling; N seed/trace and MNS manifests keep their meaning, no claimed byte-identical replay of three OS processes.

Actual checks on Go 1.27.4 darwin/arm64, macOS 27.2.1, GOMAXPROCS=2, temporary cache, GOPROXY=off/GOSUMDB=off; no downloads. All PASS:

| Check | Command / evidence |
|---|---|
| New entries/GC/fencing | `go test -p=1 ./internal/node ./internal/server ./internal/snapshot -run '^TestManaged' -count=1 -v -timeout=120s`; `/tmp/quorumkv-operational-native.log` |
| Regressions | `go test -p=1 ./... -count=1 -timeout=180s -skip '^TestNamespace(PublicationCoverage\|CleanupCoverageAndRestart)$'`; `/tmp/quorumkv-operational-full.log`, including recovery/dedup/InstallSnapshot/trigger/H.1/K/primitives/v1-v2 compatibility |
| Historical model/reporting | **Only two walk enumerations** covering already verified unchanged 1788 images excluded as requested. Remaining faultsim/fixture replay/CRC-tail/negative controls/M.5 tests executed. Model/reporter/fixtures byte-identical to baseline |
| Targeted race | Six node/server/snapshot/wal/storagefs/raft packages, Managed/CompactionTrigger/ControlledInstall/OfflineGate2PartialSyncQuotaAndRestartRefusal/CompactionAdmission/AcquireExisting filter; `/tmp/quorumkv-operational-race.log` |
| Final targeted checks | Race on third fence/directory Sync/readonly CLI (`operational-final-targeted.log`), then complete cycle/noncopyable capability (`operational-capability.log`), under `/tmp/quorumkv-…` |
| Static/build/format | gofmt; `go vet -p=1 ./...`; `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; `git diff --check` |
| Fixtures/dependencies | `python3 docs/fixtures/verify_canonical_v1.py` PASS; go.mod/fixtures/codecs unchanged, no added dependency |
| Languages/lifecycle | Semantic/link/ID/contract parity checked; no remaining test process at final inspection |

Actual race filter `Test(Managed|CompactionTrigger|ControlledInstall|OfflineGate2PartialSyncQuotaAndRestartRefusal|CompactionAdmission|AcquireExisting)`, count 1/timeout 180 s. Storagefs had no independently matching test names, so no standalone case claimed: its locks are instrumented/used by managed tests, and full suite runs primitive tests. Child helpers normally skip without dedicated env; parents executed the real crashes above.

First outside-temporary test with synthetic parameters was correctly refused by existing guard: final outside-TempDir test uses real defaults without weakening guard. Initial HTTP test-request construction errors were corrected with contract-required Host; no outcome change to accept invalid requests. Small owned failed fixture retained outside repository at `/private/tmp/quorumkv-managed-failed-fixture-1703499450`, never adopted/reused operationally. Fourth-generation regression run before/after fix (`/tmp/quorumkv-operational-generation-red.log` expected FAIL, `…-green.log` PASS); final-version regressions/race then rerun. No historical report rewritten to hide negative results.

## Acceptance, retained history and Git

| Obligation | Final M13 state |
|---|---|
| Operational v2 entry/compaction/install/restart | VERIFIED through supported CLI/API; historical WAL-only/v1 retained |
| Managed offline/persistent fencing | VERIFIED only for local created/registered cooperative three-node cluster, one G/explicit resolution |
| FR-015/AC-015/T-015 | M13 obligations VERIFIED; prior install/epoch/retry evidence plus new entry |
| FR-016/AC-016/T-016 | M13 obligations VERIFIED in declared finite domain/new admin tests; total P2/global safety not inferred |
| NFR-006/AC-026/T-026 | M13 quota/peak/install/compaction subset VERIFIED; complete RAM/CPU/resource report remains M15 |
| C-01/OQ-05 | Confirmed; snapshot/WAL formats/fixtures unchanged, separate admin format documented |
| C-02/OQ-01 | Local M13 obligations verified; hardware/OS/power-loss limits unchanged, no APFS certification |
| C-03 | M13 part verified; overall CONDITIONALLY READY for checker/explicit M14 work |
| M14 / M15 | NOT STARTED; no early general checker/benchmark |

Previous 66 cuts/1788 images/12 negative P2/CRC-A13 fail-closed/P1-material/P1-final/P2 axes/A/B limits retained, without resealing fixtures or changing model/reporter. P1-final never replaces authoritative recovery; no FAIL→PASS conversion. Previous measurements and N's 1932 freed bytes remain evidence. New tests prove operation/fencing without adding MNS images or physical power-loss proof.

**M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED.** Both previous operational blockers resolved within OP-M13-01/02. No remaining M13 obligation in approved scope; runtime GC, arbitrary roots, hostile/noncooperative operators, adoption/migration, auto-repair and physical durability are not accepted functionality.

Final HEAD 3fa2d20 unchanged; changes limited to node/server/Raft/WAL connections, leases/fencing, GC adapter/shared K helpers, tests/bilingual docs. Previous reports retain historical outcomes. No commit/reset/clean/new dependency/residual process. Additional budget **€0**, no cloud/paid service/Docker/VM/disk stress.
