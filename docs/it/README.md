# Documentazione ingegneristica

[Indice](README.md) · [English](../en/README.md)

**REV-013 — QUORUMKV — FINAL CLOSURE BLOCKED:** requisiti tecnici M01–M16 verificati e licenza Apache 2.0 adottata; privacy della history ancora da risolvere. [Controllo finale](final-release-security-and-closure.md).

**Stato corrente — REV-012: M16 COMPLETED — ACCEPTANCE VERIFIED.** [Demo, revisione bilingue e consegna](milestone-m16-acceptance.md). M13, M14 e M15 conservano l’accettazione documentata; GC runtime disabilitata. Le descrizioni datate seguenti conservano gli esiti storici.

**Aggiornamento: REV-006 — M01/M02/M03/M04/M05/M06/M07/M08/M09/M10/M11/M12 locali implementate e verificate; le specifiche distribuite restano progettuali.**

## Come leggere il progetto

M01 è implementata e verificata: [macchina a stati locale e risultati](milestone-m01.md). M02 è completata: [applier ordinato, lifecycle e test](milestone-m02.md). M03 è completata al confine WAL/recovery log locale: [risultati](milestone-m03.md). M04 è completata: [evidenze RPC/configurazione](milestone-m04.md). M05 è completata: [evidenze leader election](milestone-m05.md). M06 è completata: [evidenze replica](milestone-m06.md). M07 è completata: [evidenze commit/applicazione](milestone-m07.md). M08 è completata: [API PUT/DELETE e test client](milestone-m08.md). M09 è completata: [recovery processi/MVP interno](milestone-m09.md). M10 è completata: [evidenze GET nel log](milestone-m10.md). M11 è completata nel profilo v2 esplicito: [evidenze CAS/dedup](milestone-m11.md). M12 è completata: [fault/replay e osservabilità](milestone-m12.md). M13 è PARTIALLY COMPLETED: [Fase A](milestone-m13-preliminary.md) e [Fase B isolata](milestone-m13-persistence.md) completate; [Fase C recovery runtime](milestone-m13-runtime-recovery.md) completata con avvio esplicito. [Fase D isolata](milestone-m13-compaction-preliminary.md) e [Fase E InstallSnapshot isolato](milestone-m13-installsnapshot-preliminary.md) completate; ciclo snapshot live ancora aperto. M14 e successive non iniziate. Specifiche client distribuite complete restano proposte; avvio MVP eseguibile nella guida sviluppo; i rapporti datati REV-001 documentano la fase precedente.

Percorso rapido: panoramica → requisiti → architettura → API. Revisione safety: Raft → consistenza → storage → guasti → test. Pianificazione: roadmap → criteri → matrice. M01/M02/M03/M04/M05/M06/M07/M08/M09/M10/M11/M12 completate localmente; La prosecuzione M13 richiede un nuovo incarico e i propri gate.

## Specifiche complete

- [Audit finale: organizzazione e chiusura del progetto](final-project-organization-review.md)
- [M16: demo, revisione bilingue e accettazione finale](milestone-m16-acceptance.md)
- [M15: accettazione di misure e risorse](milestone-m15-acceptance.md)
- [M14: accettazione finale, leader compattati e ack managed verificati](milestone-m14-final-acceptance.md)
- [M14: integrazione apply/prefissi/KV/ack, obblighi residui esatti](milestone-m14-invariant-checker-integration.md)
- [M13 Fase L.3: trigger controllato completato; M13 parziale](milestone-m13-compaction-trigger-implementation.md)
- [M13 Fase L: matrice residui](milestone-m13-completion-gap-matrix.md) · [contratto trigger ACCEPTED in L.3](milestone-m13-compaction-trigger.md)
- [M13 Fase K: integrazione controllata GC offline](milestone-m13-offline-gc-integration.md)
- [M13 Fase J: pacchetto decisionale GC offline, compatibilità parziale](pre-m13-offline-gc-review.md)
- [M13 Fase I: readiness GC runtime readonly](milestone-m13-gc-runtime-readiness.md)
- [M13 H.3: GC isolata completata; runtime disabilitato](milestone-m13-gc-isolated.md)
- [M13 H.1: proposta policy pronta per approvazione](pre-m13-gc-policy-review.md)
- [M13 Fase H: planner verificato, esecuzione BLOCKED su retention](milestone-m13-gc-preliminary.md)
- [M13 Fase G: switch live controllato non distruttivo](milestone-m13-live-switch.md)
- [M13 Fase F: InstallSnapshot runtime controllato](milestone-m13-installsnapshot-runtime.md)
- [M13 Fase E: InstallSnapshot isolato e catch-up follower](milestone-m13-installsnapshot-preliminary.md)
- [M13 Fase D: compaction isolata ed equivalenza](milestone-m13-compaction-preliminary.md)
- [M13 Fase C: recovery snapshot + WAL e avvio esplicito](milestone-m13-runtime-recovery.md)
- [M13 Fase B: persistenza e recovery isolato](milestone-m13-persistence.md)
- [M13 Fase A: codec e cattura isolata completati](milestone-m13-preliminary.md)
- [Pre-M13: revisione M12 e readiness condizionata](pre-m13-review.md)
- [M12 completata: fault injection, replay e osservabilità](milestone-m12.md)
- [M11 completata: CAS HTTP e sessioni replicate limitate](milestone-m11.md)
- [M10 completata: GET nel log ed evidenze vecchio leader](milestone-m10.md)
- [M09 completata: recovery processi e MVP interno](milestone-m09.md)
- [M08 completata: PUT/DELETE, incertezza e OpenAPI](milestone-m08.md)
- [M07 completata: commit termine corrente, applicazione e replay](milestone-m07.md)

- [M06 completata: replica, conflitti e perimetro risolto](milestone-m06.md)

- [M05 completata: elezione persistente e simulatore](milestone-m05.md)

- [M04 completata: RPC/configurazione ed evidenze](milestone-m04.md)
- [Configurazione statica v1 e hash canonico](configuration.md)

- [M03 completata: WAL locale, recovery ed evidenze](milestone-m03.md)

- [M03 preliminare: C-02 VERIFIED, milestone parziale](milestone-m03-preliminary.md)

- [Revisione pre-M03: CONDITIONALLY READY](pre-m03-review.md)
- [Formati storage canonici v1 e fixture](canonical-formats.md)
- [Contratto storage macOS e test C-02 pendenti](macos-storage-contract.md)

- [M01 completata: interfacce, test ed evidenze](milestone-m01.md)
- [M02 completata: applier ordinato, code e shutdown](milestone-m02.md)
- [Audit architetturale: APPROVED WITH CONDITIONS](architecture-review.md)
- [Panoramica di QuorumKV](overview.md)
- [Ambito, assunzioni e limiti](scope.md)
- [Requisiti verificabili](requirements.md)
- [Matrice di tracciabilità](traceability.md)
- [Architettura e concorrenza](architecture.md)
- [Modello dei dati e transizioni](data-model.md)
- [Specifica API client v1](api-specification.md)
- [Protocollo peer e trasporto](network-protocol.md)
- [Specifica del core Raft](raft-consensus.md)
- [Consistenza e linearizzabilità](consistency-model.md)
- [Persistenza, snapshot e crash recovery](storage-and-recovery.md)
- [Modello e scenari di guasto](failure-model.md)
- [Strategia e catalogo dei test](testing-strategy.md)
- [Criteri oggettivi di accettazione](acceptance-criteria.md)
- [Fault injection riproducibile](fault-injection.md)
- [Log, metriche e diagnosi](observability.md)
- [Prestazioni e protezione delle risorse](performance-and-resources.md)
- [Modello di sicurezza locale](security.md)
- [Guida al futuro sviluppo](development-guide.md)
- [Roadmap di implementazione](implementation-roadmap.md)
- [Rischi e trade-off](risks-and-tradeoffs.md)
- [Demo tecnica e valutazione](demo-and-evaluation.md)
- [Glossario bilingue](glossary.md)
- [Fonti primarie e stato della verifica](references.md)
- [Revisione progettuale e questioni aperte](design-review.md)
- [Relazione di consegna e inventario](delivery-report.md)
- [Decisioni architetturali: dieci ADR](adr/README.md)
- [Nove diagrammi Mermaid](diagrams/README.md)

## Manutenzione

Modificare entrambe le lingue nello stesso cambiamento. Stessi nomi file, ID, formule ed esempi tecnici; non riusare ID ritirati. Requisiti e criteri sono normativi; diagrammi ed esempi sono illustrativi. Una decisione modificata aggiorna ADR, API, test e matrice prima di cambiare le garanzie pubblicizzate.

## Stato corrente M13 Fase E

La [Fase E](milestone-m13-installsnapshot-preliminary.md) è **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: ricevente/controller dormienti, chunk M04 esistenti, persistenza reale M05 di termine/voto, suffisso locale coerente, pubblicazione B sotto LOCK continuo, KV/sessioni nuovi e apply epoch, ACK finale correlato e catch-up deterministico del suffisso verificati in isolamento. Nessuna integrazione ordinaria node/service/server/transport. C-01/OQ-05 confermato; aggiunte evidenze isolate C-02/OQ-01 e C-03, entrambi complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. InstallSnapshot runtime, compaction live, GC ed eliminazione prefissi non attivati; M13 PARTIALLY COMPLETED, M14 non iniziata.

## Stato corrente M13 Fase F

La [Fase F](milestone-m13-installsnapshot-runtime.md) è **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Solo node.StartAPIWithInstallSnapshot(v2) abilita installazione/fallback RPC su directory preparate; avvio/CLI ordinari e recovery C invariati. Verificati catch-up RPC reale a tre nodi temporanei, ACK finale perso, failover con RPC pendente, crash/restart di un figlio, retry sessioni e handoff worker/lifecycle concorrente. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. M13 PARTIALLY COMPLETED; M14 non iniziata. Nessuna compaction live, eliminazione prefissi WAL o GC; tutte le generazioni conservate.

## Stato corrente M13 Fase G

La [Fase G](milestone-m13-live-switch.md) è **CONTROLLED LIVE SWITCH PHASE COMPLETED** soltanto in directory test temporanee private. StartAPIWithLiveSwitchForTesting più SwitchGenerationForTesting espliciti catturano S reale, preparano righe separate durante l'attività e pubblicano poi hard state corrente e suffisso completo S+1..N sotto proprietà continua. Mappe/worker/cursori/epoch live conservati, non ripristinati a S. Tutte le generazioni conservate. Default, trigger automatici, eliminazione prefissi e GC disabilitati. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

## Stato corrente M13 Fase H

La [Fase H](milestone-m13-gc-preliminary.md) è **BLOCKED all'esecuzione; pianificatore readonly autorizzato implementato e verificato**. G e ADR-005/ADR-010 richiedono ancora policy retention/eleggibilità approvata; l'incarico vieta di inventarla. InspectGC/RevalidateGC inventariano dipendenze, proteggono riferimenti dichiarati e rilevano osservazioni obsolete/corrotte/pericolose, ma AuthorizedDeletes sempre vuoto. Nessun esecutore, rimozione WAL effettiva, GC runtime o trigger. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

## Stato proposta M13 H.1

[H.1](pre-m13-gc-policy-review.md): **POLICY PROPOSAL READY FOR APPROVAL**. Retention, pin/writer reali, rivalidazione atomica e cleanup parziale documentati come emendamenti ADR-005/ADR-010 proposti; nessuna approvazione, modifica codice/dati o esecutore. H resta BLOCKED; M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi aperti.

## Stato corrente M13 H.3

[ISOLATED GC PHASE COMPLETED](milestone-m13-gc-isolated.md): otto decisioni H.1 approvate esplicitamente; solo emendamenti H.1 ADR-005/ADR-010 ACCEPTED. Entrambi gate isolati e matrice 20 casi superati. GC runtime ancora BLOCKED, M13 PARTIALLY COMPLETED, M14 NOT STARTED; C-02/C-03 complessivi condizionali e T-015/T-016/T-026 completi aperti.

## Registro storico M13 Fase I

[RUNTIME GC READINESS PHASE COMPLETED](milestone-m13-gc-runtime-readiness.md): diagnostico esplicito solo temporanei osserva writer, generazioni e riferimenti transfer senza pin/retirement/eliminazione runtime. Proposte runtime restano PROPOSED; H.1 ACCEPTED. M13 PARTIALLY COMPLETED, GC runtime BLOCKED, M14 NOT STARTED; C-02/C-03 condizionali e T-015/T-016/T-026 completi aperti.

## Registro storico M13 Fase J

[OFFLINE GC PROPOSAL READY FOR APPROVAL](pre-m13-offline-gc-review.md), OFFLINE PARTIALLY COMPATIBLE. Prima integrazione lifecycle proposta: interfaccia C, tre nodi sintetici supervisionati fermi e tre lock esistenti; sette decisioni pendenti. Nessuna implementazione offline, unlink runtime, CLI o decisione J accettata. M13 PARTIALLY COMPLETED; C-02/C-03 condizionali; T-015/T-016/T-026 completi aperti; M14 non iniziata.
