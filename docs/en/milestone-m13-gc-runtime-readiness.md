# M13 Phase I — Runtime GC readiness and non-destructive coordination

[Index](README.md) · [Italiano](../it/milestone-m13-gc-runtime-readiness.md)

**30 November 2026 — RUNTIME GC READINESS PHASE COMPLETED. M13 PARTIALLY COMPLETED. Runtime deletion BLOCKED; M14 NOT STARTED.** Entry Git clean, HEAD `784050e` (isolated GC). Final changes are uncommitted Phase I code/tests and bilingual documentation; no pre-existing changes overwritten and no Git commit.

## Authorization gate and reviewed baseline

The [roadmap](implementation-roadmap.md) assigns atomic generations, install, compaction and the T-015/T-016/T-026 subset to M13; M14 retains the independent property/linearizability/security/offline checker, M15 resource measurement. Reviewed the pre-M13 contract, A codec/capture, B publication, C committed recovery, D isolated equivalence, E isolated install, F controlled RPC, G live switch, H read-only inventory, H.1 policy and H.3 isolated evidence, plus ADR-005/ADR-010, original criteria and actual owner/WAL/applier/transfer/lifecycle paths. Historical early “not started” statements do not override later evidence.

[H.1](pre-m13-gc-policy-review.md) and only its existing [ADR-005](adr/ADR-005-persistence-strategy.md)/[ADR-010](adr/ADR-010-session-profile.md) amendments remain ACCEPTED in their isolated scope. H.3 proves two isolated gates, the twenty-case matrix and quota variants on synthetic roots. It grants no runtime authority. A is selected solely by CURRENT; B is an autonomous coherent archive, never automatic fallback. Preserve all dependencies; no B means no cleanup even of temporaries. The full coverage predicate, session/CAS semantics, v2 profile/fixtures, formats and quotas are unchanged.

**Allowed now:** explicitly opted-in private temporary v2 test nodes, detached owner observations, read-only inventory/coverage replay, conservative denial, bounded faults and existing non-destructive F/G operations in separate test actions. **Not allowed:** runtime retirement, writer quiescence, live pin-lease protocol, GC executor invocation, unlink, automatic trigger, new persistent journal or ordinary bootstrap/API changes. Where those require decisions, this phase proposes them instead of silently implementing them.

## Implemented diagnostic and evidence boundaries

New internal `StartAPIWithGCReadinessForTesting` / `ObserveGCForTesting` require the existing private-temporary-root G/F capabilities and prepared v2 storage; ordinary startup remains disabled. There is no endpoint, periodic worker, deletion ticket or eligible flag. One slot bounds each entire observation. Nil/cancelled context, competing observer, closed owner or missing capability refuse. GC code in node/raft never calls the isolated executor or creates an isolated deletion session.

The serial service owner returns a detached view: generation, process/core session nonce, monotonic **observation version**, WAL generation/sequence/status, term/role/progress/commit/apply cursors, incoming byte count, detached switch preparation and actual transfer/RPC references. This counter changes after ordinary owner events only; overflow invalidates observation rather than altering Raft. It is **not a unified pin epoch or persistent fencing token**. Diagnostic events explicitly skip snapshotSend, scheduleApply and effects: sampling does not drive replication or consume an apply index.

Outside the owner and all Raft/application locks, InspectGC inventories bytes and dependency identities twice. The new read-only ObserveGCRetention revalidates those bytes and reuses the exact accepted gcCovered predicate, committed replay and canonical full KV/session/result image comparison. It reports A, a qualifying B and covered historical views, never executable G eligibility. It checks every committed/speculative raw entry and index/term, snapshot boundary, local term/vote and original successful/failed CAS results. Unknown/corrupt/incomplete metadata blocks evidence; unchanged filenames or equal KV do not prove coverage.

A second owner sample brackets filesystem work. Owner version/session/generation/sequence/term/references changing, selection differing from the owner or an I/O/context error makes coherence unproven. Stable repeated inventory is **optimistic evidence under cooperative ownership**, not namespace exclusion or future deletion permission. Coverage names from an invalidated sample remain historical evidence only. `Before/After`, `OwnerStable`, `InventoryCoherent`, `Conditions`, `Blockers`, `Unobservable`, generation classifications and errors keep these distinctions explicit.

Every result denies runtime deletion. A live WAL means writer_active_busy, ReferencesComplete stays false, and the protected observation includes the entire root plus every inventoried object. Old generations are retained without a runtime certificate; incomplete/corrupt generations are preserve-only, not silently assigned a real quarantine state. No runtime quarantine registry, old-writer Close certificate, unified pin census or atomic retiring fence is observable. Failure never removes these blockers.

## Concurrency differences and required decisions

| Dimension | Isolated H.1 protection | Active runtime risk / existing protection | Missing protection / decision | Necessary evidence |
|---|---|---|---|---|
| Root/namespace | One coordinator owns private root and exclusive mutation session | Stable LOCK excludes cooperating external storage owners; F/G also mutate namespace | Common admission with all publishers/readers; explicit threat model for untracked same-UID actors | Namespace replacement and exclusion tests before live unlink |
| WAL append/commit | No active writer; checked Sync/Close | Serial owner and WAL.mu preserve ordering, but writer is open during diagnosis | Distinct runtime writer retirement/admission decision; H.1 busy rule cannot be relaxed implicitly | Drain/Close uncertainty, new writer tokens, bounded client impact |
| Reader/source | Real handle registry before use | PublishedSnapshot reads CURRENT/image under Store.mu; Transfer owns copied bytes/log | No common GC pin for source selection/read/RPC continuation | Acquire-before-use and last-worker release against real retirement |
| InstallSnapshot retry | Handle held until actual work joins | Per-peer controller plus worker/backoff, immutable source across G switch | Flights and worker lifetime differ; map removal is not proof all work stopped | Lost ACK, obsolete/resume, timeout/term change and final continuation |
| Publication/switch | No concurrent publication | G capture releases applier before encoding; final publication serialized by owner/WAL.mu | No executor-compatible namespace/epoch admission fence | Publisher vs diagnosis/retirement before and after CURRENT selection |
| Election/leadership | No service election | Higher terms persist through M05; flights can be dropped | Leadership loss cannot release live worker references; session fencing decision | Higher-term reply and stale completion schedules |
| Applier/client results | Quiescent isolated models | M02 owns KV/sessions; M07 applies committed slots; M11 caches original result | Future pause must preserve not_admitted/unknown, fresh GET slots and result fences | Backlog, CAS retry/result, commit/apply monotonicity while paused |
| Shutdown | Coordinator joins handles before LOCK release | Service cancels/joins peer and G workers, drains apply; Node closes storage last | Diagnostic wait cancellation is not a writer/pin release certificate | Pending I/O/transfer/shutdown and fresh-session rejection |
| Restart | RAM session dies; fresh LOCK invalidates tickets; residues block | Existing CURRENT recovery and process epoch remain authoritative | Runtime lease/partial-cleanup restart design absent; no new journal approved | Crash after each future fence/partial unlink, no fallback |
| Diagnosis | Owned reference handles | New observer opens independent read-only descriptors outside owner; bounded slot | Its handles are not registered in a future runtime GC census | Observe vs retirement gate required before deletion; no current authorization |
| Quota | Protect A/B, refuse instead of sacrifice | Existing 32 MiB cap/reserves charge retained/staging data | Sustained live GC/partial residue peak and latency not proved | Small combined quota cases and later RSS/CPU/peak report |

## Lock and owner audit

Accepted isolated order is LOCK root → mutation/admission session → short registry mutex → handles. **Runtime has no corresponding shared session/registry.** The core is owned by one event loop, not a global core mutex. Service.mu covers admission/start/stop and is released before event processing/I/O. WAL.mu serializes append, source read, TransitionSnapshot and Close; TransitionSnapshot lends stable LOCK to a non-reentrant publisher callback. Reentering Store from that callback would deadlock and remains forbidden.

G parks/drains the applier, captures through its owner and releases before detached encoding. Its final publication blocks owner events while WAL.mu owns the storage transition, without holding Service.mu/core/global metadata locks. F drains accepted apply and joins the collector/worker before storage publication and fresh-memory/epoch replacement. Application result mutex and Applier.mu protect short metadata operations, released before waits/copy callbacks; no observed reverse path acquires WAL under those result locks. Shutdown cancels, joins workers, drains application and only then lets Node close WAL/LOCK.

No new lock cycle was found in the added path: caller briefly takes Service.mu to enqueue; owner takes WAL.mu only for in-memory Status; filesystem reads/replay occur after the reply without owner locks. One diagnostic request pending during existing blocking publication may time out, not obtain a coherent in-publication view. It neither pauses commits for the scan nor cancels accepted storage I/O. Full bounded commit latency is not claimed. Future acquisition of an isolated registry from a WAL callback or waiting for owner events while holding that registry would create inversion risk; it is not implemented.

## References, writer handoff and simulated retirement

Audit finding: runtime references are **not H.3 pins**. PublishedSnapshot selects/reads under WAL.mu; the sender factory then copies complete image and log into a transfer. Flight generation/activeGeneration keep an old source usable across G, but no shared generation registry protects every selection/open. In-flight RPC request bytes may outlive a removed flight map entry, and a busy worker without a classifiable source is reported unknown. Incoming chunks are volatile memory, not a published generation or replication acknowledgment. Preparation likewise is a detached-memory reference, not a new published manifest.

Success, timeout, caller cancellation, I/O error, term/leader change and shutdown must be distinguished: cancellation does not join a worker; dropping a flight is not an actual GC release. Current safety relies on **no runtime deletion and retention of every source**. The new observer does not manufacture registration or change sender/receiver semantics. Recovery runs before listeners; no concurrent runtime recovery handle is assumed. Diagnostic read descriptors close through the existing read-only helpers, but still have no future retiring fence.

G writer handoff drains accepted effects by serial ownership, publishes final local term/vote/C/N and entire suffix, validates new storage, swaps generation/sequence and checks old Close. Callback/reopen/Close error poisons the owner. Store.Status with a changed name is not an independent old-Close release certificate; those uncertain historical handles are not centrally enumerated. Writer open anywhere means denial under H.1.

For plan→new reference→retirement, **all active-node attempts are denied**: writer present, incomplete reference census and no accepted runtime retirement protocol. The existing H.3 real-handle Gate 1 regression separately verifies pin-first rejects retirement and valid isolated-retiring-first rejects pin, then safely cancels only that isolated simulation. It is not a valid runtime retirement and never fences the node. A new registry/protocol requires approval; creating it just to pass the second schedule would extend H.1 without authority.

## Controlled tests, faults and non-interference

New tests use small private temporary roots, explicit 5 s operation deadlines, <=45 s focused test commands, a manual clock and channels rather than sleep-only scheduling. One three-node in-process cluster exercises four scenarios. No Phase I process crash, runtime unlink, OS crash or power interruption was performed; earlier process-crash evidence remains historical/regression evidence.

| Requested non-destructive case | Evidence / conservative limitation |
|---|---|
| 1 WAL activity | Actual WAL owner status/sequence sampled; real committed client activity before/after observation |
| 2 active-writer refusal | writer_active_busy and absent deletion capability on every live node |
| 3 InstallSnapshot | Real final ACK held by a channel-controlled listener; source flight and busy worker observed; partial receiver chunks also tested |
| 4 reference before evaluation | Real pending transfer observed before evaluation; marked memory ownership, not a registered GC pin; H.3 handle schedule regressed separately |
| 5 stale observation/new reference | Owner version/session/reference comparison invalidates event-changed views; no runtime plan/ticket minted |
| 6 live switch | Detached capture held by channel while owner remains observable; old/new generation invalidates bracketed sample |
| 7 CURRENT change | Real G switch plus exact metadata comparison; invalid CURRENT and incomplete CURRENT.tmp refuse |
| 8 term change | Real RequestVote persists a higher term during diagnostic interval and fences incoming bytes |
| 9 leadership loss | Real three-node leader shutdown/failover; continued CAS/read and denied diagnostics on closed leader |
| 10 shutdown | Closed owner refuses; diagnostic cancellation releases only its bounded observation slot |
| 11 inventory/read failure | Invalid authority/unknown paths and interrupted scan/cancel return blockers/errors, no repair or authorization |
| 12 incomplete manifest | Malformed and valid-but-unpublished CURRENT.tmp preserved; both block retention evidence, no publication by diagnostic |
| 13 quarantine | No runtime quarantine registry is invented: incomplete old generation classified preserve-only, quarantine remains unobservable; actual isolated quarantine covered by H regressions |
| 14 unclassified reference | Busy RPC worker and absent unified registry explicitly retain whole-root protection; ReferencesComplete false |
| 15 repetition | Three stable manual-clock observations leave core, WAL and file tree unchanged |
| 16 read-only files | Mode/mtime/content/tree comparisons; no observer write/Sync/rename/unlink path; fault injection mutations are separate explicit test actions |

Distributed A: committed PUT/DELETE/CAS, retry dedup and fresh logged GET remain correct. B: a real snapshot ACK is held, the immutable source is observed; G switches while the old flight remains, no old WAL disappears. C: the new generation/owner version is observed and follower catch-up completes after release. D: the leader shuts down, two healthy nodes elect another and original cached successful/failed CAS plus fresh reads remain correct. Busy/error results during moving inventory are valid conservative outcomes, not evidence of eligibility.

Fault seams reuse M02/M12 manual clock, finite dependency injection and F/G channel-controlled capture/RPC barriers. A bounded observer is held after its filesystem pass: a higher-term RequestVote still completes, then the diagnostic returns stale evidence. Competing diagnostics fail fast, interruption frees the slot, and another observation succeeds. No M12 scenario/manifest format or periodic production fault switch was added. First mismatch/error fails each test with detached before/after evidence.

## Runtime alternatives — PROPOSED, not accepted

| Alternative | Benefit / complexity | Client and Raft impact / risk | Evidence and H.1 compatibility |
|---|---|---|---|
| A — offline only, RECOMMENDED | Lowest complexity: stop service, drain/join, close writers and hold exclusive root | Temporary node unavailability; preserve quorum operationally; quota may still stop service | Closest to H.1, but H.3 authorizes synthetic roots only. Real-node offline maintenance still needs separate provenance/ownership authorization, restart/residue and catch-up tests |
| B — explicit quiescence | Could expose a closed-writer window; considerably more lifecycle work | Suspend new proposals and storage-dependent vote/replica processing; never ack early. Queues/timeouts can cause unknown results or elections; filesystem calls cannot promise bounded wall time | Proposed admission budget no more than one configured heartbeat, with exact bound requiring approval. Timeout before admission cancels safely; after uncertain I/O stop/fail closed and recover CURRENT, never reopen prematurely. Requires actor handoff, tokens, pin/namespace exclusion and tests before implementation |
| C — concurrent fencing/pins | Highest availability potential and highest complexity | Keep A writing while deleting only proved old G; stale views/new acquisitions/partial GC may violate recovery or replication | Requires explicit runtime exception to H.1's active-writer denial, complete acquire-before-use registry, scoped retiring/epoch/root fence, RPC joins, publication coordination, restart and live error/quota proofs. No such exception approved |

Do not choose C for space reclamation alone. Current code does not convincingly support B/C, so recommend A as the next **design option**, not permission to run H.3 on real data. Before any runtime implementation the owner must decide: admission/actor ownership; complete source/reader/diagnostic/RPC reference lifetime; whether immutable copy evidence can discharge a file dependency; checked writer retirement certificate; pin-vs-retiring atomicity and epoch scope; explicit namespace threat/exclusion; quiescence/latency and client outcomes; leader-loss/shutdown joins; live partial-error policy; restart/session fencing; whether durable metadata is necessary. New durable records would require format/C-01 review; none is proposed as already necessary or implemented now.

For a future live partial cleanup, preserving A/B is necessary but insufficient to promise continued service. The proposal is to stop GC immediately, retain evidence, refuse further affected namespace operations and fail closed if writer/authority uncertainty exists; exact allowed service continuation needs approval and tests. No rollback to B, silent residue disposal, automatic resumption or old-ticket resurrection. External noncooperative namespace mutation remains unsupported until a credible confinement model is approved; LOCK is advisory.

## Crash analysis and unchanged client/recovery semantics

Crash during a plan discards an observation only. Crash after a runtime reference or during transfer ends local memory/work but does not prove a remote completion; restart starts a fresh process/core epoch, revalidates CURRENT and uses normal correlated replication. Crash after G selects CURRENT uses the surviving selected generation and final hard state, not B. No “resume this observation” API exists. A future crash during writer quiescence or partial live deletion is outside Phase I evidence and requires new authority/handoff/fencing decisions; neither H.3 RAM tickets nor its cooperative mutex transfer automatically.

PUT/DELETE/CAS still require durable majority, legal committed checkpoint and M02 apply before Completed. M11 returns original cached result/index, including failed CAS, without TTL/eviction; GET uses its own fresh committed read slot. Cancellation/leader loss retain existing not_admitted versus unknown/completed classification. Diagnostic events cannot advance nextIndex, matchIndex, CommitIndex, LastApplied or ScheduledApplyIndex. Optimistic inventory/replay supplies neither an ACK nor a quorum proof. The ordinary bootstrap, formats, fixture bytes and HTTP responses are unchanged.

## Verification and official gates

| Check actually executed | Result / scope |
|---|---|
| gofmt and empty gofmt -l on changed Go files | PASS |
| go vet ./... | PASS |
| GOOS=darwin GOARCH=arm64 go build ./... | PASS |
| go test ./internal/raft -run ^TestGCReadiness -count=1 -timeout=45s | PASS, 0.568 s |
| go test ./internal/snapshot ./internal/raft -run ^TestGCReadiness -count=1 -timeout=45s | PASS, read-only H.1 predicate and runtime diagnosis |
| Focused three-node diagnostic/transfer/switch/failover test | PASS; subsequently included in full and race suites |
| go test -p=1 ./... -count=1 -timeout=120s | PASS, all M01–M12 and M13 A–H regressions including canonical/profile fixtures |
| go test -race -p=1 ./internal/snapshot ./internal/raft ./internal/node -run '^TestGCReadiness\|^TestGCIsolatedGate1PinsAndAdmission$' -count=1 -timeout=60s | PASS: snapshot 2.124 s, raft 1.691 s, node 3.830 s; no races |
| Bilingual Markdown/links/IDs/tables/examples | PASS: 158 files, 78 language pairs, 2,443 relative links, 174 tables, 47 technical examples; zero errors |
| git diff --check and authorization/approved-text/dependency/fixture checks | PASS; accepted H.1, WAL, isolated executor, roadmap and criteria unchanged |

Actual environment: Go 1.27.4 darwin/arm64, macOS 27.2.1 (26B131), APFS private local roots. Commands used GOCACHE=/tmp/quorumkv-go-cache and final validation GOMAXPROCS=2. Local-network permission was used only for existing loopback runtime regressions and the three-node tests; no external service/download. Local run evidence: /tmp/quorumkv-i-readonly.log, /tmp/quorumkv-i-unit.log, /tmp/quorumkv-i-distributed.log, /tmp/quorumkv-i-regressions.log, /tmp/quorumkv-i-race.log, /tmp/quorumkv-i-vet.log and /tmp/quorumkv-i-build.log. These are session artifacts, not permanent CI evidence. No test skipped as an environmental pass and no pending verification counted as executed.


| Gate / precise objective | A–H evidence, added I evidence and remaining work | State |
|---|---|---|
| C-01/OQ-05 | Existing codec/identity/QSN1/CURRENT conformance preserved; no new format/profile/migration | Existing conformance CONFIRMED |
| C-02/OQ-01 | B–G publication/recovery/LOCK, H isolated unlink/barriers/process cuts; I adds read-only metadata/authority coherence/refusal. No live unlink/recovery or OS/power-loss proof | Overall CONDITIONALLY READY |
| C-03 | M02/M07/M11 and A–H ownership/session evidence; I adds bounded owner observation, no-effects diagnostic events, live transfer/switch/failover refusal. Unified live pins and retiring/partial lifecycle still missing | CONDITIONALLY READY |
| T-015/FR-015/AC-015 | Install far-behind follower with chunk retries/term changes; compare image hash, sessions, final indices. A–H supply codec/recovery/controlled RPC and isolated pins; I observes real retained source across ACK/switch and client continuation | Full OPEN: complete combined faults and actual live-deletion transfer/recovery safety absent; runtime reference design pending |
| T-016/FR-016/AC-016 | Every publication/cleanup cutpoint must leave recoverable generation. B–G publication, H synthetic cleanup/process recovery; I detects changed/corrupt CURRENT without repair | Full OPEN: runtime cleanup, failed live barriers and recovery after actual live deletion NOT RUN/NOT AUTHORIZED |
| T-026/NFR-006/AC-026 | Deterministic dataset/queue/simulated-disk quotas plus errors, RSS/CPU/peak. A–H bounded images/reserves/isolated refusal; I bounds observation concurrency and adds no deletion-for-space | Full OPEN: combined live quota/cleanup, sustained resource/peak report still due; no measurements claimed |

Distinct evidence: codec, snapshot recovery, isolated compaction/install, controlled RPC, live switch, isolated GC and Phase I read-only coordination have bounded tests. Runtime GC deletion/WAL removal and recovery after live deletion have none. No OS crash, power-loss, shared-SSD fault or general Raft/checker guarantee follows. Coverage percentage not measured.

## Delivery and next authorization boundary

Final Git diff includes only Phase I implementation/tests, reports/index links and separate **PROPOSED Phase I ADR amendments**; accepted H.1 text, roadmaps, official criteria, fixtures, dependencies, WAL and isolated executor remain unchanged. See the separate ADR proposal; no new ADR identifier or accepted runtime choice was allocated.

**RUNTIME GC READINESS PHASE COMPLETED** means the authorized diagnostic/refusal path is verified and missing runtime contracts identified. It does not mean real runtime pin acquisition, writer quiescence or retiring was implemented/verified. M13 PARTIALLY COMPLETED; full T-015/T-016/T-026 open; runtime GC BLOCKED; M14 NOT STARTED. Maximum next scope is review/explicit approval of offline maintenance design or a separate memory-only/runtime reference-fencing prototype with no unlink; deletion requires a later explicit assignment and its own gates.

Budget **€0**, existing M5/32 GB/macOS ARM64 and standard library, GOMAXPROCS=2, serial packages for regressions, tiny synthetic roots, bounded local scenarios and joined shutdown. No cloud/download/paid API/GPU/Docker/VM, stress/SSD filling, real-data GC, process left active or Git commit.
