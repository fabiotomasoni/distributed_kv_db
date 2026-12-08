# QuorumKV

**REV-013 — QUORUMKV — FINAL CLOSURE BLOCKED.** Technical acceptance is complete; historical privacy prevents final publication readiness / accettazione tecnica completa; privacy storica da risolvere prima della consegna pubblicabile. [Report EN](docs/en/final-release-security-and-closure.md) · [Relazione IT](docs/it/final-release-security-and-closure.md).

A distributed key-value database project in Go. Its deterministic local state machine, ordered applier, local WAL/log recovery and validated loopback RPC/configuration are implemented. Leader election, log replication, distributed commit and ordered committed application are implemented. PUT/DELETE and linearizable GET are available; explicit session profile v2 adds CAS HTTP and bounded replicated deduplication.

Un progetto di database key-value distribuito in Go. Sono implementati macchina a stati locale deterministica, applier ordinato, WAL/recovery log locale e RPC loopback/configurazione validati. Leader election, replica log, commit distribuito e applicazione committed ordinata implementati. Disponibili PUT/DELETE e GET linearizzabile; il profilo sessioni v2 esplicito aggiunge CAS HTTP e deduplicazione replicata limitata.

## License

QuorumKV is licensed under the Apache License, Version 2.0.

See the [LICENSE](LICENSE) file for details.

## Quick start / Avvio rapido

On the validated macOS ARM64 host, use installed Go 1.27.4, Python 3 standard library and local Git. No paid account or external service. Run from the repository root. / Sul sistema macOS ARM64 verificato servono Go 1.27.4, Python 3 standard library e Git locali. Nessun account a pagamento o servizio esterno. Eseguire dalla root del repository.

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=/tmp/quorumkv-go-cache
# Compile / Compilazione
go build -p=1 -o /tmp/quorumkv ./cmd/quorumkv
# Nine experiments; choose a NEW output path / Nove esperimenti; scegliere un output NUOVO
python3 scripts/demo-m16.py --output /tmp/my-quorumkv-demo
```

The demo builds its own temporary executables, starts at most three nodes at a time, denies external network access, prints D-01–D-09 results and saves `demo.json` plus evidence in the selected directory. It stops/waits for its owned children automatically. Inspect `result`, per-experiment profiles, unknown outcomes and scoped checker findings; INCONCLUSIVE is not PASS. A failure returns a nonzero exit and retains diagnostics. Do not reuse/delete an existing data directory to resolve failure. / La demo compila eseguibili temporanei propri, avvia al massimo tre nodi per volta, nega la rete esterna, stampa D-01–D-09 e salva `demo.json` ed evidenze nell’output scelto. Ferma e attende automaticamente i figli posseduti. Leggere `result`, profili, esiti incerti e risultati circoscritti del checker; INCONCLUSIVE non è PASS. Un errore produce exit nonzero e conserva la diagnostica. Non riusare/eliminare directory dati esistenti per risolverlo.

For an interactive cluster, configuration preparation, private restart permission, separate terminals, shutdown/restart and offline maintenance, follow [managed v2 instructions EN](docs/en/milestone-m13-operational-closure.md#operational-v2-usage) / [istruzioni managed v2 IT](docs/it/milestone-m13-operational-closure.md#utilizzo-operativo-v2). Keep configurations outside the new cluster home; never copy/adopt existing roots. Use the actual elected leader for [HTTP API EN](docs/en/api-specification.md) / [API HTTP IT](docs/it/api-specification.md); `/v1/status` identifies its role, and v2 mutations require `X-QuorumKV-Application-Version: 2` with client ID/sequence. [Development/troubleshooting EN](docs/en/development-guide.md) / [sviluppo/diagnostica IT](docs/it/development-guide.md).

[Final project audit EN](docs/en/final-project-organization-review.md) · [Audit finale IT](docs/it/final-project-organization-review.md). Tests are below; bounded performance methodology and limitations are in M15. All nodes share one Mac/SSD; trusted loopback prototype, no production certification or physical power-loss guarantee.

Test più sotto; metodo e limiti delle misure controllate in M15. I nodi condividono Mac/SSD: prototipo su loopback fidato, nessuna certificazione produttiva o garanzia su interruzioni fisiche dell’alimentazione.

**Status / Stato — REV-012:** **M01 COMPLETED**. Local PUT/GET/DELETE/CAS and quota tests pass / operazioni locali e test quote superati. **M02 COMPLETED**: ordered applier, bounded queue and worker lifecycle verified / applier ordinato, coda limitata e lifecycle worker verificati. **M03 COMPLETED**: local WAL and log recovery verified / WAL e recovery log locali verificati. **M04 COMPLETED**: validated peer RPC/configuration and storage-first startup / RPC peer, configurazione e avvio dopo validazione storage verificati. **M05 COMPLETED**: persistent voting, election and empty heartbeats verified / voto persistente, elezione e heartbeat vuoti verificati. **M06 COMPLETED**: durable log replication, conflict resolution and progress tracking / replica log durevole, risoluzione conflitti e tracking. **M07 COMPLETED**: current-term quorum commit and ordered application/replay / commit quorum del termine corrente e applicazione/replay ordinati. **M08 COMPLETED**: PUT/DELETE HTTP, explicit uncertain outcomes, single-attempt test client and OpenAPI subset / HTTP PUT/DELETE, esiti incerti espliciti, test client a singolo tentativo e sottoinsieme OpenAPI. **M09 COMPLETED**: executable process-recovery MVP / MVP eseguibile con recovery processi. **M10 COMPLETED**: logged linearizable GET / GET linearizzabile nel log. **M11 COMPLETED**: CAS HTTP and replicated bounded sessions / CAS HTTP e sessioni replicate limitate. **M12 COMPLETED**: reproducible fault scenarios/replay and local diagnostics / scenari fault/replay riproducibili e diagnostica locale. **M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**: explicit managed v2 startup, snapshot/compaction/InstallSnapshot and fenced offline maintenance / avvio managed v2, snapshot/compaction/InstallSnapshot e manutenzione offline con fencing. [Usage/evidence EN](docs/en/milestone-m13-operational-closure.md) · [Utilizzo/evidenze IT](docs/it/milestone-m13-operational-closure.md). Runtime GC disabled / GC runtime disabilitata; **M14 COMPLETED — ACCEPTANCE VERIFIED**: [final acceptance EN](docs/en/milestone-m14-final-acceptance.md) · [accettazione finale IT](docs/it/milestone-m14-final-acceptance.md). **M15 COMPLETED — ACCEPTANCE VERIFIED**: [measurements EN](docs/en/milestone-m15-acceptance.md) · [misure IT](docs/it/milestone-m15-acceptance.md). **M16 COMPLETED — ACCEPTANCE VERIFIED**: [demo and delivery EN](docs/en/milestone-m16-acceptance.md) · [demo e consegna IT](docs/it/milestone-m16-acceptance.md). Earlier reports retain historical scope and outcomes / le relazioni precedenti mantengono perimetri ed esiti storici.

Distributed architecture / Architettura distribuita:

```mermaid
flowchart LR
  C[Client] --> L[Leader]
  L <--> F1[Follower n2]
  L <--> F2[Follower n3]
  L --> W1[WAL + snapshot]
  F1 --> W2[WAL + snapshot]
  F2 --> W3[WAL + snapshot]
```

Three local processes; majority 2/3. Roles change through elections. All processes share one Mac and SSD, so physical high availability is outside the guarantee.

Tre processi locali; maggioranza 2/3. I ruoli cambiano con le elezioni. Tutti condividono Mac e SSD: nessuna garanzia di alta disponibilità fisica.

| English | Italiano |
|---|---|
| **Engineering goals:** verifiable Raft safety, linearizability, crash recovery, deterministic testing and explicit trade-offs. | **Obiettivi ingegneristici:** safety Raft verificabile, linearizzabilità, crash recovery, test deterministici e trade-off espliciti. |
| **Planned features:** PUT, GET, DELETE, atomic CAS, durable replication, bounded deduplication, WAL, snapshots and local diagnostics. | **Funzioni previste:** PUT, GET, DELETE, CAS atomico, replica durevole, deduplicazione limitata, WAL, snapshot e diagnostica locale. |
| **Stack:** Go + standard library, HTTP/JSON over TCP, local filesystem, Git, Markdown and Mermaid. No external Raft library. | **Stack:** Go + libreria standard, HTTP/JSON su TCP, filesystem locale, Git, Markdown e Mermaid. Nessuna libreria Raft esterna. |
| **Constraints:** €0 additional spending, existing MacBook Pro M5/32 GB, loopback, offline after tool installation, short bounded tests. | **Vincoli:** 0 € aggiuntivi, MacBook Pro M5/32 GB già disponibile, loopback, offline dopo installazione strumenti, test brevi e limitati. |

## Documentation / Documentazione

| Italiano | English |
|---|---|
| [M13 J: proposta GC offline](docs/it/pre-m13-offline-gc-review.md) | [M13 J: offline GC proposal](docs/en/pre-m13-offline-gc-review.md) |
| [M13 I: readiness GC runtime readonly](docs/it/milestone-m13-gc-runtime-readiness.md) | [M13 I: read-only runtime GC readiness](docs/en/milestone-m13-gc-runtime-readiness.md) |
| [M13 H.3: GC isolata completata](docs/it/milestone-m13-gc-isolated.md) | [M13 H.3: isolated GC completed](docs/en/milestone-m13-gc-isolated.md) |
| [M13 H.1: proposta retention da approvare](docs/it/pre-m13-gc-policy-review.md) | [M13 H.1: retention proposal for approval](docs/en/pre-m13-gc-policy-review.md) |
| [M13 Fase H: planner e blocco retention](docs/it/milestone-m13-gc-preliminary.md) | [M13 Phase H: planner and retention block](docs/en/milestone-m13-gc-preliminary.md) |
| [M13 Fase G: switch live non distruttivo](docs/it/milestone-m13-live-switch.md) | [M13 Phase G: non-destructive live switch](docs/en/milestone-m13-live-switch.md) |
| [M13 Fase F: InstallSnapshot runtime controllato](docs/it/milestone-m13-installsnapshot-runtime.md) | [M13 Phase F: controlled runtime InstallSnapshot](docs/en/milestone-m13-installsnapshot-runtime.md) |
| [M13 Fase E: InstallSnapshot isolato](docs/it/milestone-m13-installsnapshot-preliminary.md) | [M13 Phase E: isolated InstallSnapshot](docs/en/milestone-m13-installsnapshot-preliminary.md) |
| [M13 Fase D: compaction isolata](docs/it/milestone-m13-compaction-preliminary.md) | [M13 Phase D: isolated compaction](docs/en/milestone-m13-compaction-preliminary.md) |
| [M13 Fase C: recovery snapshot + WAL](docs/it/milestone-m13-runtime-recovery.md) | [M13 Phase C: snapshot + WAL recovery](docs/en/milestone-m13-runtime-recovery.md) |
| [M13 Fase B: persistenza e recovery isolato](docs/it/milestone-m13-persistence.md) | [M13 Phase B: persistence and isolated recovery](docs/en/milestone-m13-persistence.md) |
| [M13 Fase A: codec e cattura isolata](docs/it/milestone-m13-preliminary.md) | [M13 Phase A: codec and isolated capture](docs/en/milestone-m13-preliminary.md) |
| [Pre-M13: revisione e readiness condizionata](docs/it/pre-m13-review.md) | [Pre-M13: review and conditional readiness](docs/en/pre-m13-review.md) |
| [M12 completata: fault, replay e osservabilità](docs/it/milestone-m12.md) | [M12 completed: faults, replay and observability](docs/en/milestone-m12.md) |
| [M11 completata: CAS HTTP e deduplicazione](docs/it/milestone-m11.md) | [M11 completed: CAS HTTP and deduplication](docs/en/milestone-m11.md) |
| [M10 completata: GET nel log](docs/it/milestone-m10.md) | [M10 completed: logged GET](docs/en/milestone-m10.md) |
| [M09 completata: recovery processi e MVP](docs/it/milestone-m09.md) | [M09 completed: process recovery and MVP](docs/en/milestone-m09.md) |
| [M08 completata: API e test client](docs/it/milestone-m08.md) | [M08 completed: API and test client](docs/en/milestone-m08.md) |
| [M07 completata: commit e applicazione](docs/it/milestone-m07.md) | [M07 completed: commit and application](docs/en/milestone-m07.md) |
| [M06 completata: replica e conflitti](docs/it/milestone-m06.md) | [M06 completed: replication and conflicts](docs/en/milestone-m06.md) |
| [M05 completata: elezione leader](docs/it/milestone-m05.md) | [M05 completed: leader election](docs/en/milestone-m05.md) |
| [M04 completata: RPC e configurazione](docs/it/milestone-m04.md) | [M04 completed: RPC and configuration](docs/en/milestone-m04.md) |
| [M03 completata: WAL e recovery](docs/it/milestone-m03.md) | [M03 completed: WAL and recovery](docs/en/milestone-m03.md) |
| [M03 preliminare: gate C-02 verificato](docs/it/milestone-m03-preliminary.md) | [Preliminary M03: C-02 verified](docs/en/milestone-m03-preliminary.md) |
| [Revisione pre-M03: readiness condizionata](docs/it/pre-m03-review.md) | [Pre-M03 review: conditional readiness](docs/en/pre-m03-review.md) |
| [M02: applier, test e risultati](docs/it/milestone-m02.md) | [M02: applier, tests and results](docs/en/milestone-m02.md) |
| [M01: implementazione e risultati](docs/it/milestone-m01.md) | [M01: implementation and results](docs/en/milestone-m01.md) |
| [Documentazione completa](docs/it/README.md) | [Complete documentation](docs/en/README.md) |
| [Requisiti e tracciabilità](docs/it/traceability.md) | [Requirements and traceability](docs/en/traceability.md) |
| [Audit: approvato con condizioni](docs/it/architecture-review.md) | [Audit: approved with conditions](docs/en/architecture-review.md) |
| [Architettura](docs/it/architecture.md) | [Architecture](docs/en/architecture.md) |
| [Roadmap 4–6 mesi](docs/it/implementation-roadmap.md) | [4–6 month roadmap](docs/en/implementation-roadmap.md) |
| [Decisioni ADR](docs/it/adr/README.md) | [Architecture decisions](docs/en/adr/README.md) |
| [Revisione e questioni aperte](docs/it/design-review.md) | [Review and open questions](docs/en/design-review.md) |
| [Consegna e inventario file](docs/it/delivery-report.md) | [Delivery and file inventory](docs/en/delivery-report.md) |

M01 provides a sequential, in-memory package with no external dependency. Its 12 tests and 44 subcases pass, including three repeated runs; the implemented package has 100% statement coverage. This is not evidence of distributed correctness. This repository is an educational portfolio project, not production-ready software.

M01 offre un package sequenziale in memoria senza dipendenze esterne. Passano 12 test e 44 sottocasi, anche in tre ripetizioni; il package implementato ha copertura delle istruzioni del 100%. Non è una verifica della correttezza distribuita. Questo è un progetto didattico e di portfolio, non software pronto per produzione.

**License / Licenza:** Apache License 2.0; see [LICENSE](LICENSE) / vedere [LICENSE](LICENSE).

## Local checks / Verifiche locali

Go 1.27.4; no running cluster is required / non serve un cluster avviato.

```sh
go test -p=2 ./... -count=1 -timeout=120s
go vet ./...
go test -race -timeout=30s ./internal/wal ./internal/storagefs ./internal/applier
```

M11 requires new v2 cluster directories; no in-place v1 migration. See the development guide and ADR-010. / M11 richiede nuove directory cluster v2; nessuna migrazione v1 in-place. Vedere guida sviluppo e ADR-010.

**REV-007 — M13 Phase / Fase F: CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED.** Explicit node.StartAPIWithInstallSnapshot(v2) enables tested RPC catch-up; ordinary startup/CLI unchanged. M13 PARTIALLY COMPLETED; C-02/C-03 conditional, full T-015/T-016/T-026 open. No live compaction, prefix deletion or GC. / Avvio esplicito node.StartAPIWithInstallSnapshot(v2) abilita catch-up RPC verificato; avvio/CLI ordinari invariati. M13 PARTIALLY COMPLETED; C-02/C-03 condizionali, T-015/T-016/T-026 completi aperti. Nessuna compaction live, eliminazione prefissi o GC.

**REV-007 — M13 Phase / Fase G: CONTROLLED LIVE SWITCH PHASE COMPLETED.** Explicit private temporary test startup/request only; live maps, final WAL suffix and pinned transfers preserved. Automatic triggers, WAL deletion and GC disabled. / Solo avvio/richiesta test temporanei privati espliciti; mappe live, suffisso WAL finale e trasferimenti occupati conservati. Trigger automatici, eliminazione WAL e GC disabilitati. M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; full / completi T-015/T-016/T-026 open / aperti.

**REV-007 — M13 Phase / Fase H: BLOCKED at execution / all’esecuzione.** Read-only planner verified; approved retention/eligibility still missing. No executor, deletion or runtime GC. / Planner readonly verificato; retention/eleggibilità approvate ancora mancanti. Nessun esecutore, eliminazione o GC runtime. M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; full / completi T-015/T-016/T-026 open / aperti.

**REV-007 — H.1: POLICY PROPOSAL READY FOR APPROVAL.** Proposed ADR-005/ADR-010 amendments only; no approval or GC execution. / Solo emendamenti ADR-005/ADR-010 proposti; nessuna approvazione o esecuzione GC. H BLOCKED; M13 PARTIALLY COMPLETED.

**REV-007 — H.3: ISOLATED GC PHASE COMPLETED.** Explicit H.1 design approval, both isolated gates and 20-case matrix passed. / Design H.1 approvato esplicitamente, entrambi gate isolati e matrice 20 casi superati. Runtime GC BLOCKED; M13 PARTIALLY COMPLETED; C-02/C-03 conditional / condizionali; full / completi T-015/T-016/T-026 OPEN. No real-data deletion or Git commit. / Nessuna eliminazione dati reali o commit Git.

**REV-008 — Phase / Fase I: RUNTIME GC READINESS PHASE COMPLETED.** Read-only observation/refusal verified; no runtime pins/retirement/deletion authorized. / Osservazione/rifiuto readonly verificati; nessun pin/retirement/eliminazione runtime autorizzato. H.1 ACCEPTED unchanged / invariato; runtime proposals PROPOSED / proposte runtime PROPOSED. M13 PARTIALLY COMPLETED; runtime GC BLOCKED; M14 NOT STARTED.

**REV-008 — Phase / Fase J: OFFLINE GC PROPOSAL READY FOR APPROVAL; OFFLINE PARTIALLY COMPATIBLE.** Seven proposed decisions, no approval/implementation; first scope is a controlled stopped-cluster test adapter. / Sette decisioni proposte, nessuna approvazione/implementazione; primo scope adattatore test cluster controllato fermo. H.1 ACCEPTED unchanged / invariato. M13 PARTIALLY COMPLETED; runtime GC BLOCKED; M14 NOT STARTED.
