# M14 — Final acceptance

[Index](README.md) · [Italiano](../it/milestone-m14-final-acceptance.md)

8 December 2026. **M14 COMPLETED — ACCEPTANCE VERIFIED**. This report closes only the original M14 verification scope. M13 remains **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**; M15 has not started. Additional cost **€0**.

## Baseline and original obligations

Initial working tree clean. Actual HEAD `a25fa91e26fe78944b4869119cf5cb7116736c50`, `test(raft): verify apply history, compacted prefixes and acknowledgements`: the owner manually recorded the preceding increment. Previous revisions: `08ab2fc`, `3d5ea00`, `3fa2d20`, `0dff070`. No reset, clean or agent commit.

Read the bilingual roadmaps, requirements/criteria, testing/fault strategy, C-03, both preceding M14 reports, and the relevant Raft, M11, M13, CURRENT/fencing and managed-startup implementation. The [first increment](milestone-m14-initial-increment.md) and [integration report](milestone-m14-invariant-checker-integration.md) retain their historical results and limitations. Original references: [roadmap](implementation-roadmap.md), [NFR-001](requirements.md), [AC-021](acceptance-criteria.md), [T-021/T-022/T-024/T-030/T-031](testing-strategy.md), [C-03](architecture-review.md#e-remaining-open-questions), [storage barriers](storage-and-recovery.md), [managed/fencing](milestone-m13-operational-closure.md).

| Original remainder | Closing evidence |
|---|---|
| NFR-001 / AC-021 / T-021: retained committed history in actual leaders through compaction | The same independent execution checker consumes actual owner transitions, previously observed durable replication/checkpoints, verified snapshot material, installed prefixes, new leadership and recovery; committed history is never discarded with the WAL prefix |
| C-03: managed persistence/publication/ack/apply/HTTP correlation | Actual request IDs, slot/term/command, RPC IDs/envelopes, completed Sync/publication seams, writer activation, final InstallSnapshot response, leader progress, worker execution and encoded/client-received HTTP are correlated in one stream |

## Reused components and observational profile

`TestM14ManagedFinalClosure` calls the supported `StartManaged` path used by `quorumkv managed`, with three actual loopback services and their owned private v2 directories. It reuses managed bootstrap/lease/fencing, transport, core, WAL, the M02 worker/M01 machine, M11 sessions, compaction trigger, `PublishCaptured`, `PublishReceived`, `TransitionSnapshot`, InstallSnapshot and committed recovery. It introduces no second runtime or Raft implementation.

Only the existing temporary-root compaction override changes the threshold: 3 applied entries and a manual compaction clock advanced to30000ms. Raft timers/elections remain real. Leadership is discovered from the actual core; no node receives a fabricated role. The fixed scenario label `m14-managed-closure-seed14` identifies inputs and the controlled fault plan; it does not seed production cryptographic draws or OS scheduling. Event-driven waits have deadlines; saved-evidence replay is deterministic, rerunning sockets is not promised byte-identical.

The new optional diagnostic `managed-v1` profile remains Trace.Version=1, independent of database formats. Observer activation requires an explicit option, valid managed ownership and a private temporary root. The node override is package-private, with no flag/configuration/HTTP fault surface. Disabled observers add no persistence decision, response or outcome change. Recovery calls the existing observed wrapper of the same recovery worker; live wrappers observe actual worker entry/completion and M01-call deltas. They do not read Core or Store from the worker. Thread-safe collection copies detached events, performs no I/O inside callbacks, and stops retaining events at the existing10MiB/20000-event bound. Exhaustion means INCONCLUSIVE.

## One actual integrated scenario

1. Bootstrap/open all three managed v2 nodes; discover the elected leader and await initial apply.
2. Stop one actual follower. Complete PUT(A), DELETE, CAS(absent→B) through real HTTP and durable majority/apply; retain independent committed evidence before compaction.
3. Advance only the approved compaction clock. Await real capture, generation publication, synchronized CURRENT, writer handoff and completed trigger. Typical boundary S=4 includes the internal election NOOP and the three mutations.
4. Commit a failed CAS on a second client. Restart the lagging follower; require its actual nonzero-base InstallSnapshot and suffix catch-up. A partial chunk receipt is never replication proof.
5. Stop the actual leader; discover another elected node in a greater term. Retry successful/failed CAS and compare original indices/outcomes; commit PUT(D), then GET(D).
6. Restart the old leader and await all three applied cursors. Shut down all nodes, reopen them through managed recovery, discover leadership again, retry PUT(D) and the failed CAS, and GET(D). Require original cached indices/results and zero duplicate M01 invocations. Await all three applied cursors before final controlled shutdown.

The dataset is one key/two clients. Internal NOOPs and logged reads remain explicit entries; retries have new actual slots and old original-result indices. A typical final trace reaches index14. No speculative entry becomes committed merely because it appears in a WAL. Invariant/reference checks distinguish proposed, synchronized, independently justified committed, actually applied and internal entries.

An inspected successful final-recovery sample has502 events,507709 bytes, SHA-256 `847a34fee07d78e631ac0a3059197e9a7bcea7b6760721c746447281c8585e7a`. Observed leadership intervals, expressed as start→end event ordinals: n2/inc1/term1:18→213; n1/inc1/term2:224→337; n3/inc3/term3:403→502. The last elected leader has a verified compacted base. These are sample observations, not prescribed winners or durations. All three nodes actually apply through14 before stopping.

## Independent history and compacted prefixes

The existing COMMIT checker verifies a leader checkpoint from its synchronized current-term entry and an already-received, distinct peer response with compatible durable content. Follower advancement requires observed propagation from an independently proven leader commit. In this profile only entries covered by that proof enter the permanent ghost. A recovered checkpoint alone is insufficient; the checker compares it with earlier proof and validates its full restored prefix/suffix.

LEADERS checks actual role/term transitions, Election Safety, Log Matching and every relevant earlier committed position in future leaders. It records the term at the original commit observation. Matching index/term requires matching complete available prefixes, including independently verified compacted entries. Missing prefix proof yields INCONCLUSIVE. Different advancement or speculative suffixes are not required to be equal; conflicting committed identities or a future leader missing a guaranteed entry yield FAIL. Comparisons are deterministic and linear in each compared log length.

Existing attestations bind cluster/config, node/incarnation/epoch, generation, base/boundary term, checkpoint/applied, image, prefix and suffix. The checker recomputes the digest from previously observed committed commands, executes its independent M01/session reference and compares canonical snapshot bytes/results. The digest is not a quorum certificate. Verified transferred/restored material can reuse a previously proven image; an isolated self-reported hash cannot. Snapshot selection remains CURRENT-only, without recovery fallback or acknowledged-commit rollback.

Actual worker start/completion events prove absolute-index ordering, no prefix reapplication, no speculative apply and correct original results/call counts. Boot and InstallSnapshot have distinct incarnation/epoch handling. Final cold-recovery retries additionally exercise the restored successful and failed-result session caches; the oracle never verifies them by re-executing the mutation.

## C-03 causal dependencies

Request ID connects HTTP admission and actual slot/term/command. The fingerprint covers operation and projected canonical command, including client_id/sequence; those fields never enter operational logs. RPC ID, complete request/response bytes and actor/incarnation bind requests to real receiver responses and later leader receipt. Positive HTTP requires the matching completed apply/result, synchronized local entry/checkpoint, independently justified commit, prior distinct-replica evidence and the existing owner/final HTTP leadership checks. The HTTP observer uses the status of that existing check, rather than inventing a later fence. It runs after encoding; client receipt independently confirms the encoded body.

Publication has a separate per-incarnation attempt ID and selected generation. Required causal chain: snapshot Sync, generation-WAL Sync, generation-directory Sync, generation rename/root Sync, CURRENT-file Sync, CURRENT rename/directory Sync, actual successful writer transition, bound snapshot material, publication completion. Existing seam names `generation.before-rename` and `current.before-publication` occur **after** the preceding successful directory barriers. `writer-active` is emitted only after TransitionSnapshot returns successfully. No new total ordering is imposed on unrelated concurrent activities; sequence numbers are collection order, not a latency clock.

Final InstallSnapshot proof additionally checks matching installed_index, boundary term, image SHA/snapshot_id, done/total/next_offset, current durable term, completed publication and installed memory epoch. Only a correlated **final snapshot** receipt delivered to the leader can justify its observed snapshot-progress event; neither ordinary AppendEntries nor chunk acknowledgments substitute for it. Apply/HTTP after catch-up are checked in that same trace. Internal publication completion is distinct from a client KV success.

Missing evidence is never repaired retrospectively by later quorum/Sync. A demonstrated response before its later required evidence is FAIL; an absent durability observation is INCONCLUSIVE. `not_admitted`, `unknown`, encoded-but-lost response and definitive client receipt remain separate. A lost/unknown response can coexist with a committed effect.

## Counterexamples and replay

The same actual collected trace is copied and mutated only as checker input. No production bug/fault is introduced. There are23 checked variants:17 expected FAIL,3 expected INCONCLUSIVE and3 legal uncertainty/loss cases PASS.

| Required case | Checked result |
|---|---|
| Early positive HTTP; quorum received only later | FAIL INV-06; later proof cannot authorize the earlier reply |
| Lost response after committed effect | PASS without interpreting loss as non-execution |
| Correct unknown; unknown labeled acknowledged | PASS preserving uncertainty; FAIL INV-06 for promotion |
| Term change; old leader reply | FAIL HTTP/INV-06 |
| Apply before corresponding commit | FAIL APPLY |
| CURRENT completion before required directory barrier; premature handoff | FAIL PUBLICATION |
| Missing Sync observation | INCONCLUSIVE INV-06 |
| Changed original deduplicated result/index | FAIL INV-06 |
| Wrong actual slot, term or request ID | Three FAIL HTTP cases |
| Final install ack before publication; final ack for wrong image | FAIL INV-06 |
| Missing attestation; altered committed prefix | INCONCLUSIVE PREFIX; FAIL PREFIX after resealing diagnostic bindings |
| Future leader omits or changes an earlier committed command | Two FAIL LEADERS cases |
| Chunk receipt substituted for final installed proof | INCONCLUSIVE PUBLICATION; no snapshot progress certified |
| Lost final snapshot receipt without attributed progress | PASS safety checks; does not establish a successful final transfer from that missing receipt |

Every variant is serialized, checksum-validated and rechecked with an identical report. Diagnoses retain property, event, node/incarnation, index/term, expected/observed and first divergence. The test asserts that a committed-command mutation really changes bytes, including when a full-WAL successor begins with an internal NOOP.

Private0600 trace artifacts are retained below an owned `quorumkv-m14-final-*` temporary directory, outside active roots. The native sample above is at `<TEMP_DIR>/trace.json`; paths/winners differ between runs. Tests/commands regenerate evidence without requiring retained temporary files.

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off
go test -p=1 ./internal/node -run '^TestM14ManagedFinalClosure$' -count=1 -v -timeout=30s
go build -p=1 -o /tmp/quorumkv-m14-final-checker ./cmd/quorumkv-check
/tmp/quorumkv-m14-final-checker -execution /path/to/trace.json
```

The actual CLI recheck of the inspected sample exits0, with APPLY/PREFIX/KV-dedup/COMMIT/INV-06/LEADERS/PUBLICATION/HTTP all PASS. Old M12 replay and isolated M13 traces retain their former, potentially INCONCLUSIVE scope; this profile does not upgrade historical reports.

## Regressions and acceptance matrix

Environment: Go1.27.4, darwin/arm64, macOS27.2.1; declared M5/32GB. Serial packages, GOMAXPROCS=2, offline module settings, small private datasets, at most three owned local nodes, explicit deadlines. No cloud/dependency/download, Docker/VM requirement, physical crash or prolonged benchmark.

| Check | Evidence/result |
|---|---|
| Complete Go suite | `go test -p=1 ./... -count=1 -timeout=180s` PASS, no exclusions; node80.341s, faultsim16.763s, checker13.203s, snapshot35.551s, snapshotinstall2.165s; all historical M12/M13 cases retained |
| Strengthened final recovery scenario | Native PASS4.251s before the last chunk check; final23-variant profile PASS4.573s, checker10.181s/CLI0.813s |
| Targeted race | Node14.839s/checker25.736s/CLI11.127s PASS; later strengthened cold-recovery node16.945s PASS; final23 PASS: node17.714s/checker26.950s/CLI10.985s |
| Static/platform | gofmt, go vet and macOS ARM64 build PASS; final static rerun recorded below |
| Canonical fixtures | PASS6 commands/digests,6 results,2 WAL frames,2 snapshots,2 manifests/max-CAS/mutations;18 recovery and6 invalid-JSON vectors remain static specifications, with executable parser/recovery tests in the Go suite |
| Historical full snapshot race | TIMEOUT90s retained, not PASS; full state space not rerun under race merely to erase it |

Final race selector: `go test -race -p=1 ./internal/node ./internal/safetycheck ./cmd/quorumkv-check -run '^(TestM14ManagedFinalClosure|TestExecution.*|TestHistoryFirstCompletedUnknownAndReduction|TestHistoryUnknownMayBeRequiredByLaterRead|TestDetailedAndExecutionDiagnosticInputs|TestSavedManifestReadOnlyAndInconclusiveExit|TestInvalidCheckerInput)$' -count=1 -timeout=75s`. This covers actual managed worker/owner/HTTP/persistence/install/publication/recovery observation, the23 variants, prior execution/history negatives and CLI compatibility; it does not enumerate all1788 namespace images under race.

Initial new-parser FAILs were missing JSON tags/read-vs-get diagnostic binding, corrected only in the checker. The first complete regression run failed one new negative fixture: its chosen first entry could be an internal NOOP, so replacement changed no bytes. The positive runtime trace already passed all eight findings. The fixture now selects and asserts an actual committed command mutation; the complete suite and targeted race were rerun successfully. No production correctness violation was demonstrated. Historical negative results and the old timeout remain intact. Logs: `/tmp/quorumkv-m14-final-{full,full-verified,recovery,race,race-verified,recovery-race,checker,vet,build}.log`; scoped results do not depend on retaining them.

| Official M14 obligation | Final evidence within original scope |
|---|---|
| NFR-001 / AC-021 / T-021 | VERIFIED: original15 bounded schedules,3 nodes/3 proposals/0..2 faults, seeds7/42/117 and crash1150/1250ms; plus the joined actual managed ghost/prefix/install/failover/recovery checks. Zero observed violations; no exhaustive Raft proof |
| NFR-002 / AC-022 / T-022 | VERIFIED: original20 histories, at most12 logical operations, witnesses, reduced counterexample and proper first-definitive/unknown handling; rerun in complete suite |
| NFR-004 / AC-024 / T-024 | VERIFIED: bounded follower restart/catch-up and leader-stop/new-leader GET; complete-suite rerun. Earlier112.529ms/775.080ms samples remain conditional local measurements, not an M15 benchmark |
| NFR-010 / AC-030 / T-030 | VERIFIED: original public-bind/input-size/actual-permission evidence and complete-suite regressions; no new public diagnostic interface |
| NFR-011 / AC-031 / T-031 | VERIFIED: previous explicit process-level external-network denial with working loopback/complete managed cycle preserved; no external dependency added. An ordinary skipped offline test is not substituted for that acceptance evidence |
| C-03 | VERIFIED within the original M07/M10/M11/M13/M14 gates: backlog, handoff, dedup, stale-leader and independent counterexamples, now including the correlated managed chain |

Performance/resource reporting T-025/T-026 remains assigned to M15 where the roadmap says so; M16 retains presentation/demo/inventory. No new acceptance obligation or physical durability claim is invented.

Final Git HEAD remains `a25fa91e26fe78944b4869119cf5cb7116736c50`; changes left uncommitted for the owner. Codecs/v2/CURRENT, Raft decisions, recovery semantics, retention/GC/fencing/trigger policy, wire protocol, dependencies, canonical fixtures, historical tests and reports/ADRs remain unchanged. The only snapshot publication addition is an optional observation callback to existing seams. M13's66 cuts/1788 images/12 negative P2/CRC-A13 fail-closed and no-fallback limits remain historical acceptance evidence. M15 not started; cost **€0**.

Final checks: affected components rerun after the last refinement distinguishing final snapshot acknowledgments from chunk/AppendEntries replies;23 variants PASS in native and race tests. The complete suite was already PASS; the last checker/scenario-only refinements are covered by targeted reruns. Final gofmt, vet/build, CLI on the actual artifact (exit0), former M12 CLI (exit3 INCONCLUSIVE), fixtures, IT/EN links/parity and whitespace checked. HEAD unchanged; no run-owned residual process. No remaining M14 requirement within official scope. **M14 COMPLETED — ACCEPTANCE VERIFIED**.
