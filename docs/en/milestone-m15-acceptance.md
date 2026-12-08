# M15 — Bounded measurement and resource acceptance

[Index](README.md) · [Italiano](../it/milestone-m15-acceptance.md)

8 December 2026. **M15 COMPLETED — ACCEPTANCE VERIFIED**, within the original NFR-005/AC-025/T-025 and NFR-006/AC-026/T-026 scope. M13 and M14 retain their documented acceptance. M16 has not started. Additional cost **€0**. No performance optimization or production-code change.

## Baseline and deliverables

Initially clean tree; owner-recorded M14 closure at HEAD `3d5e8e0a765e9d3ca9a0ebea49835088d94298c0`. Previous five entries checked:3d5e8e0/a25fa91/08ab2fc/3d5ea00/3fa2d20. No reset/clean/commit. Reads covered both roadmaps/testing strategies, original requirements/criteria, resource profile, applicable persistence/session/offline ADRs, M13/M14 final and operational reports, managed startup, independent checker, trigger, offline GC and fencing. Historical statuses remain historical.

Official sources: [roadmap](implementation-roadmap.md), [requirements](requirements.md), [acceptance criteria](acceptance-criteria.md), [testing](testing-strategy.md), [resource contract](performance-and-resources.md), [M13 operational closure](milestone-m13-operational-closure.md), [M14 checker/acceptance](milestone-m14-final-acceptance.md). M15 delivers a latency/resource baseline and sample/limitation report, not a new consensus design.

| M15 requirement | Evidence at entry | Work/status | Closing test |
|---|---|---|---|
| NFR-005 / AC-025 / T-025 | No operational performance baseline | ACTION REQUIRED → VERIFIED: actual managed samples, errors, throughput, mean/p95/p99 | Nine bounded windows and independent raw-statistic recomputation |
| NFR-006 / AC-026 / T-026 logical/queue/disk caps | VERIFIED M01/M02/M13 deterministic limits and admission | VERIFIED, original cases rerun with native CPU/RSS evidence | Exact key/byte limits, blocked queue, simulated directory/control-reserve refusal |
| T-026 RAM/CPU and full report | ACTION REQUIRED; M13 explicitly deferred this part | VERIFIED: three real processes, idle/load measurements, heap and storage | Recorded resource samples and original quota tests |
| T-026 compaction/install/retention/cleanup | VERIFIED M13 safety/peak reservations | VERIFIED; additional bounded measured managed lifecycle, offline GC and full state/session comparison | TestM15ManagedLifecycleResources |
| NFR-007 / T-027 milestone maintenance | Required at each milestone | VERIFIED: paired reports, links/IDs/technical blocks | Bilingual validation |
| M16 demonstration/inventory; runtime GC; physical crash | OUT OF SCOPE | OUT OF SCOPE; not activated or reassigned | Original later gates unchanged |

No new safety decision was needed. No remaining BLOCKED item in the official M15 scope.

## Method and environment

Go1.27.4, darwin/arm64, macOS27.2.1/26B131, declared MacBook Pro M5/32GB. Battery power at35% at start. Warm OS cache; no cache flush/reboot. Each node uses GOMAXPROCS=2 and the documented soft GOMEMLIMIT=192MiB target. No extra dependency/cloud/account/container/GPU. All workload endpoints are literal loopback. Each of the three native `quorumkv managed node` processes inherits the existing external-network-denial profile; a separate denied192.0.2.1 probe verifies enforcement. The parent monitor uses only owned PIDs/local commands/loopback; it must stay outside that profile to read macOS process statistics.

The selected [versioned evidence](../measurements/m15-baseline-v1.json) retains exact three-node v2 configurations, ports/directories, toolchain/revision, power/swap/thermal observations, all raw KV attempts, RSS/CPU/file samples, quota assertions and lifecycle measurements. It is about434KB, separate from database formats and canonical fixtures. Repetitive operational diagnostic histories were omitted from metric snapshots; necessary heap/cursor fields remain. The full temporary source SHA is recorded for integrity, not authentication. Dirty=true refers only to the new M15 harness/test/document work; production sources match HEAD.

Preparation is a separate1000-request run,25.967s, preloading1000 keys with128-byte values. Logical content is133000 bytes per copy. It is outside measured latency/windows and is not hidden within their720-request cap. Each benchmark trial reopens the same managed dataset:2s warm-up plus10s completion window, at most720 attempts across both intervals, up to15s including drain/monitoring. A new admission stops at12s even when a client cannot sustain the offered load. No retry or response reclassification; any non-completed/non-OK result invalidates the run. GET bytes are checked against the known value. PUT uses distinct client IDs and increasing sequences.

Nine trials: GET-only, PUT-only,80% GET/20% PUT at concurrency1, then4, then8 only after previous resource guards passed. One initial repetition per profile, fixed input/key schedule14; production elections/OS scheduling are not seeded. Offered rate is deliberately capped at60 attempts/s, with synchronized per-client scheduling. Consequently these are **offered-load baselines, not saturation throughput**. Maximum concurrency8, requests per trial462 or720, total5706 measured/warm-up attempts plus1000 separate preload. No benchmark was repeated after the valid nine-window experiment.

Throughput counts completions in[2,12) divided by10 monotonic seconds; an operation crossing the warm-up boundary may be included. Mean/p95/p99 use that same completed subset, nearest-rank percentiles. Invocation→response includes actual HTTP/Raft/Sync/apply waiting. Raw latencies for every admitted attempt remain available; errors=0 and unknown=0 in every valid window, with no logical duplicate/retry effects. Success-only and all-attempt latencies coincide here. The verifier rejects changed p99, falsified error counts and missing trials.

M14 execution diagnostics are disabled in benchmark nodes; ordinary production metrics remain enabled. The monitor samples owned-PID RSS and cumulative CPU time plus metrics/file sizes about once per second. CPU delta includes warm-up and sampling, not exactly the ten-second window; idle is a separate approximately one-second interval before each trial. Process startup→first status after completed replay is measured separately with25ms polling. This is not a pure replay-worker latency. No CPU-intensive test/build ran during the valid workload windows.

## Actual latency samples

All rows: errors0/unknown0, one window each. Latency units ms; RSS is summed three-process sampled peak, decimal MB. No latency/throughput pass threshold is invented.

| Mix | Clients | n | completed/s | mean ms | p95 ms | p99 ms | RSS MB |
|---|---|---|---|---|---|---|---|
| get | 1 | 384 | 38.4 | 26.011 | 26.924 | 27.738 | 61.34 |
| put | 1 | 386 | 38.6 | 25.888 | 26.727 | 27.949 | 62.11 |
| mixed | 1 | 384 | 38.4 | 26.040 | 27.193 | 28.835 | 64.03 |
| get | 4 | 598 | 59.8 | 53.502 | 98.260 | 110.478 | 66.90 |
| put | 4 | 601 | 60.1 | 53.816 | 98.883 | 107.839 | 69.48 |
| mixed | 4 | 604 | 60.4 | 52.934 | 98.397 | 105.041 | 75.40 |
| get | 8 | 596 | 59.6 | 85.270 | 179.622 | 201.722 | 78.46 |
| put | 8 | 599 | 59.9 | 86.768 | 177.664 | 199.928 | 81.10 |
| mixed | 8 | 600 | 60.0 | 84.972 | 170.210 | 190.483 | 86.64 |

At concurrency1 the client realizes about38/s; at4/8 the imposed60/s limit dominates throughput. These results do not establish maximum capacity or an optimal concurrency. n=384..604 gives only about4..7 observations in the last1%; p99 has limited reliability. No confidence interval/significance claim from one repetition. WAL/session/replay history grows between trials, so concurrency comparisons are descriptive and not controlled causal experiments. Battery/background scheduling/cache/driver/monitor overhead also limit comparison.

## CPU, RAM, storage and recovery

Three-process CPU over load+warm-up:37.10..43.58% of **one core**, not percent of the whole machine. Aggregate idle CPU:4.91..6.86% of one core, including metrics polling; mostly waiting. RSS sampled peaks61.34..86.64MB, below the initial1000MB target. Largest sampled per-node Go heap8170896 bytes, below soft192MiB; GOMEMLIMIT is not an RSS cap. Shared code/RSS accounting is imperfect and samples can miss brief peaks; these are measurements, not hard resident-memory guarantees.

No swap growth:0→0MB. pmset recorded no thermal/performance warning values; a later unprivileged query was unavailable. No temperature, energy or SSD device-write-amplification claim. The run is bounded by request/file/RSS checks, not a prolonged saturation experiment.

Final benchmark directory bytes across three node roots6250504, including6247075 WAL bytes and966 snapshot bytes; bootstrap snapshots only. Logs:320 bytes/node,960 total. All sampled per-node directories stay below32MiB, aggregate below96MiB, and ordinary data below70MiB; active data+logs remain below99MiB. Logical file bytes and stat.st_blocks×512 allocated-file observations are both saved; neither is an exact measure of APFS device occupancy. Restart/status-after-replay observations span31.69..431.14ms, with warm cache and growing WAL. First client response and election are distinct from these startup observations.

Each benchmark process is restarted before a new window; the initial30s compaction cooldown therefore prevents active compaction in those windows. No changed product threshold or persistence barrier. Compaction/InstallSnapshot/GC effects are separately characterized below; the benchmark does **not** quantify production-default concurrent-compaction latency.

## Managed lifecycle and T-026 quota evidence

The new diagnostic test reuses the already approved `managedPrepared` cycle and actual StartManaged publication/handoff/InstallSnapshot/failover/recovery/fencing. Dataset1 key/two clients, existing temporary-only trigger/clock override, all three services in **one Go test process**. It is a correctness/resource companion, not interchangeable with the three-process benchmark. Diagnostic disk sampling every10ms adds declared overhead; maxima of separate counters need not be simultaneous.

Isolated final native sample: cycle2.6685s; managed GC86.996ms; subsequent election+first GET767.632ms. Actual offline recovery5.232/1.323/1.139ms; library managed startup/replay1.679/1.609/1.570ms, excluding OS process spawn. Separate actual follower/failover test measured catch-up109.578ms and election+GET849.805ms against the already approved conditional3s target. These are small healthy-local samples, not general timing guarantees.

| Diagnostic cluster storage | Logical bytes | Allocated file bytes | WAL bytes | Snapshot bytes |
|---|---|---|---|---|
| Retained after compactions, before offline GC |17688|90112|9798|2858|
| After authorized offline GC |22652|90112|8114|2536|
| Sampled peak across the diagnostic cycle |27153|110592|9798|2858|

Six existing executor actions remove three paths. WAL/snapshot bytes decrease by2006, while administrative fencing/certificate bytes increase by6970: total logical bytes **increase4964** for this tiny fixture; allocated-file sum is unchanged. GC guarantees safe eligibility/retention, not net saving for every dataset. All three authoritative states/sessions remain identical before/after maintenance; fresh managed startup and GET succeed. No B recovery fallback, runtime GC or new retention rule.

The sampled transient peak is not promoted to an exact filesystem peak. Separately report the approved retained-inventory+three64KiB control-reserve logical upper bound214296 bytes; it is not an allocated-space bound. Test-process lifetime RSS high-water23740416 bytes; CPU0.281617 user+0.369555 system seconds. Those include harness/services/admin, not per-node attribution. Worst-case quota/reservation safety remains the existing deterministic M13 tests; this small lifecycle does not replace them.

| Original quota tests, build excluded | Expected error/assertion | Native RSS high-water bytes | user/system seconds |
|---|---|---|---|
| M01 exact10000-key and4MiB bounds | RESOURCE_LIMIT; no extra mutation |30113792|0.02/0.01|
| M02 real blocked worker/capacity | ErrFull; bounded queue and resumption |5734400|0.00/0.00|
| WAL simulated directory/control reserve | ErrLimit; no bytes written; inspection EIO remains failure |7520256|0.00/0.01|

`/usr/bin/time -lp` observes compiled native test processes; Darwin RSS high-water is bytes. CPU precision0.01s means printed0.00 is not zero cost. Key quota setup is a small in-memory10000-key test, not10000 HTTP writes; byte quota reaches4MiB with fewer than300 transitions. Disk near-cap is simulated; the SSD is never filled. Original queue/disk/logical tests remain unchanged.

## Reproduction, regressions and limitations

From the project root, using new output paths:

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off
go build -p=1 -o /tmp/quorumkv-m15 ./cmd/quorumkv
python3 scripts/measure-m15.py --binary /tmp/quorumkv-m15 --output /tmp/new-m15-result.json
python3 scripts/verify-m15-results.py /tmp/new-m15-result.json
python3 scripts/measure-m15-quotas.py --output /tmp/new-m15-quota.json
go test -p=1 ./internal/node -run '^TestM15ManagedLifecycleResources$' -count=1 -v -timeout=30s
```


Outputs must not already exist. Build/setup are excluded from benchmark windows. The harness stops only registered children, awaits SIGTERM, and kills only a non-draining owned child after5s while invalidating that run. Successful data roots can be removed only by their explicit run owner; no active/user-root cleanup, adoption or automatic GC. Output configurations contain no restart authorization.

Actual checks: complete `go test -p=2 ./... -count=1 -timeout=120s` PASS,90.372s total, no exclusions; at most two packages concurrently. Final isolated M15 native test PASS3.836s after adding per-counter disk peaks. Targeted race PASS: node21.958s/applier1.216s/statemachine1.317s/wal1.308s, selector below. Full M13 recovery/managed/fencing and M14 checker/trace/replay compatibility retained. gofmt, vet, ARM64 build, canonical vectors, persistent-format/production-source diff and bilingual validation PASS. Old complete snapshot-under-race90s result remains **TIMEOUT**, not PASS; no whole namespace enumeration rerun under race.

Race selector: `go test -race -p=1 ./internal/node ./internal/applier ./internal/statemachine ./internal/wal -run '^(TestM15ManagedLifecycleResources|TestM14ManagedFinalClosure|TestT008QueueFullAndBlockingBackpressure|TestT009KeyQuota|TestT009LogicalByteQuota|TestDirectoryQuotaAndInspectionFailure|TestCompactionAdmissionQuotaAndUnknownInventoryRefuseWithoutRepair)$' -count=1 -timeout=45s`. It covers resource sampler/worker/owner concurrency, actual M14 managed evidence/23 variants and quotas, not performance samples under race.

Pilot results are not hidden: first observer process could not execute ps inside the network restriction; monitor moved outside while nodes remain denied. Second pilot incorrectly required720 requests despite the fixed time window and hit its deadline; final admission stops at12s. First lifecycle probe incorrectly assumed net directory shrink after GC; removed that extra non-contractual assertion after accounting for the certificate. No production correctness issue or optimization was demonstrated. Raw pilot logs/manifests remain temporary; final validated experiment is separately labeled. Logs `/tmp/quorumkv-m15-{measure-final,statistics,quotas,lifecycle-final,full,race,vet,build}.log` are regenerable.

Final NFR-005/AC-025/T-025 **VERIFIED**: actual bounded samples and method, no invented SLO. NFR-006/AC-026/T-026 **VERIFIED**: deterministic original cap errors plus measured RAM/CPU/file profile and explicit peak limitations. Source formats/codecs/CURRENT/Raft/WAL/HTTP/recovery/retention/GC/fencing/trigger policies unchanged; no dependencies or historical tests/reports/ADRs changed. M13/M14 acceptance preserved. No general Raft proof, physical-crash guarantee, production capacity, device write count, exact unsampled peak or concurrent-compaction SLO.

Final HEAD remains `3d5e8e0a765e9d3ca9a0ebea49835088d94298c0`, with only M15 scripts/test/results/documentation left uncommitted. No residual owned process at final inspection. Budget **€0**. **M15 COMPLETED — ACCEPTANCE VERIFIED**. M16 not started.

Final read-only inspection: managed diagnose ready, recovery/provenance verified and all three LOCKs available; no residual process. Only the successful benchmark run data was removed after retaining and validating selected samples; commands generate fresh directories.
