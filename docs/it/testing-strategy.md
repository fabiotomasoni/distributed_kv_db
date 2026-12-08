# Strategia e catalogo dei test

[Indice](README.md) · [English](../en/testing-strategy.md)

**Lettura corrente — 8 dicembre 2026:** M01–M16 accettate nei perimetri documentati. [Audit finale e registro completo requisiti/evidenze](final-project-organization-review.md). Le affermazioni datate seguenti registrano design/fase originari, non lo stato implementativo attuale. Per i comandi correnti usare [operatività managed v2](milestone-m13-operational-closure.md) e [demo M16](milestone-m16-acceptance.md); contratti originali ed esiti storici conservati.

**Aggiornamento: 20 novembre 2026 — M01/M02/M03 locali implementate e verificate; le specifiche distribuite restano progettuali.**

## Livelli e modello di riferimento

Unit test della macchina a stati: tabella completa di pre/postcondizioni e quote. Unit test core: fake clock, PRNG con seed, rete e storage a eventi. Integration: tre processi reali e directory temporanee isolate. Concurrency: handler, shutdown e apply con race detector. Property-based: `testing/quick` e fuzzing standard limitato per parser, frame e sequenze di comandi; nessuna libreria Raft o servizio esterno.

Modello sequenziale indipendente, piccolo e deliberatamente diverso dalla struttura implementativa, per evitare test che ripetano lo stesso errore. Stato canonico confrontato solo allo stesso indice applicato. Invarianti INV-01–06 controllate dopo ogni transizione simulata, non soltanto a fine esecuzione.

## Catalogo test pianificati

| Test | Requisito | Procedura | Evidenza |
|---|---|---|---|
| T-001 | FR-001 | Avviare tre config distinte e tentare seconda apertura di n1. | Manifest e exit code. |
| T-002 | FR-002 | Variare membri, cluster ID e hash in config e RPC. | Fixture valide/invalide e stato prima/dopo. |
| T-003 | FR-003 | Iniettare JSON invalido, envelope errato e corpo oltre cap. | Risposte e hash stato invariato. |
| T-004 | FR-004 | Simulare split vote e crash subito dopo voto Sync; rieseguire per 20 seed. | Traccia voti/termini/leader e seed. |
| T-005 | FR-005 | Avanzare clock virtuale per 100 heartbeat senza guasti. | Conteggio elezioni e timer. |
| T-006 | FR-006 | Costruire log divergenti, inviare heartbeat e risposte obsolete, poi heal. | Prefissi, matchIndex e transizioni. |
| T-007 | FR-007 | Riprodurre caso entry vecchia su maggioranza, poi noop corrente. | Commit invariato prima e avanzato dopo. |
| T-008 | FR-008 | Applicare stessa sequenza su tre modelli, ritardando un applier. | Digest canonico e risultati per indice. |
| T-009 | FR-009 | Enumerare chiave assente, valore vuoto, input invalido e DELETE ripetuto. | Tabella fixture API e modello. |
| T-010 | FR-010 | Lanciare due CAS da sessioni diverse sullo stesso valore, new diversi. | Storia con un solo cambiamento riuscito. |
| T-011 | FR-011 | Duplicare ultima sequenza, variare payload, usare sequenza vecchia e gap. | Risultati e tabella sessioni dopo replay. |
| T-012 | FR-012 | Scartare risposta dopo apply, cambiare leader, ritentare identico. | Una sola mutazione e risultato originale. |
| T-013 | FR-013 | Tagliare frame a ogni confine; simulare short write/Sync error e CRC errato. | Immagini disco e decisione recovery. |
| T-014 | FR-014 | Riavviare tutti con suffisso non committed e checkpoint commit inferiore. | Stato ricostruito prima e dopo nuovo noop. |
| T-015 | FR-015 | Installare snapshot a follower molto arretrato con retry chunk e cambio termine. | Hash immagine, sessioni e indici finali. |
| T-016 | FR-016 | Arrestare a ogni cutpoint di pubblicazione/cleanup generazione. | CURRENT e generazione recuperata per caso. |
| T-017 | FR-017 | Eseguire elezione e timeout, ispezionare status e log senza valori utente. | Campione log redatto e snapshot metriche. |
| T-018 | FR-018 | Inviare shutdown durante RPC e persistenza; controllare worker e lock. | Durata, goroutine e recovery successivo. |
| T-019 | FR-019 | Stabilire isolamento completo e scartare messaggi pendenti; poi scrivere sulla maggioranza e invocare nuova GET sul vecchio leader. | Storia che esclude lettura stale di successo. |
| T-020 | FR-020 | Riprodurre due volte scenario con stesso seed e clock virtuale. | Tracce eventi identiche byte per byte. |
| T-021 | NFR-001 | Enumerare piccoli schedule con 3 nodi, 3 proposte e fino a 2 guasti. | Report invarianti e bound esplorato. |
| T-022 | NFR-002 | Verificare 20 storie fino a 12 operazioni con CAS, retry e failover. | Ordine testimone o controesempio ridotto. |
| T-023 | NFR-003 | Confermare dati, crash di processo su uno e poi tutti, recuperare directory intatte. | Lista successi confrontata con GET successivi. |
| T-024 | NFR-004 | Fermare follower, riavviarlo e attendere catch-up; poi fermare leader lasciando due nodi sani. | Timeline elezione e ripresa entro target locale. |
| T-025 | NFR-005 | Eseguire benchmark limitato secondo profilo risorse. | Campioni grezzi e metodologia. |
| T-026 | NFR-006 | Raggiungere quota dataset, code e disco simulato senza carico massivo. | Errori, RSS, CPU e spazio massimo. |
| T-027 | NFR-007 | Confrontare alberi linguistici, ID, blocchi tecnici e link; revisione semantica. | Rapporto revisione con limiti dichiarati. |
| T-028 | NFR-008 | Iniettare fake clock, PRNG, transport e storage nello stesso core. | Replay regressione senza rete reale. |
| T-029 | NFR-009 | Registrare go version/GOARCH e compilare sul Mac ARM64. | Output build e suite locale. |
| T-030 | NFR-010 | Provare bind 0.0.0.0, input gigante e permessi larghi. | Rifiuti e permessi effettivi. |
| T-031 | NFR-011 | Disabilitare Internet mantenendo loopback ed eseguire integrazione offline autonoma; demo presentata a M16. | Manifest dipendenze e traccia offline. |
| T-032 | NFR-012 | Revisionare dipendenze e procedura su macchina già posseduta. | Inventario licenze, costi e prerequisiti. |

## Storie e checker di linearizzabilità

Un coordinatore registra con clock monotono unico: history_version, event_id, client_id, sequence, attempt_id, operation, key, input sintetico, invoke_time, return_time, code, outcome, result, server_term/index e scenario seed. Input/output di valore solo nelle fixture sintetiche, mai log operativi. Lo storico mantiene ogni tentativo; il checker raggruppa retry della stessa mutazione in una sola operazione logica, con intervallo dalla prima invocazione alla **prima** risposta definitiva osservata; retry successivi non estendono tale intervallo. Retry GET rimane operazione distinta.

Il checker costruisce precedenze reali (`return(A) < invoke(B)`), esplora ordinamenti topologici e applica il modello per verificare risultati. Operazioni con risposta unknown o senza risposta possono essere escluse o inserite con effetto compatibile, mai automaticamente considerate fallite. Controlla separatamente che retry restituiscano risultato originale e non cambino stato due volte. Un witness viene salvato; un controesempio conserva la storia ridotta. Timeout del checker è **inconclusive**, non successo.

Limiti iniziali: 20 storie, massimo 12 operazioni logiche per storia, due client e due chiavi, budget checker 5 s/storia. Non partizionare ingenuamente per chiave se quote e sessioni condividono stato globale. Eseguire prima casi di validazione del checker: storia nota legale, storia impossibile, timeout e pendenti.

## Riproducibilità, limiti e gate

Manifest: revisione Git futura, versione Go/macOS, architettura, configurazione e hash, PRNG e sua versione, seed iniziale (1..20 per suite ordinaria), eventi ordinati, fault plan, history e cutpoint. Clock virtuale e ordine degli eventi determinano la simulazione. Nei processi reali seed uguale non determina scheduling OS: salvare tracce e ridurre il caso in simulazione.

Unit test deadline 10 s/caso, integration 30 s/caso, suite ordinaria massimo 120 s; concurrency massima 8 client, 1 000 operazioni. Fuzzing opzionale 10 s per target, due worker, non nella suite ordinaria. Fermare su superamento risorse; no soak test notturni. Directory uniche per run; rimuovere soltanto artefatti del run riuscito, conservare fallimenti entro quota evidenze 10 MiB fuori directory dati attive.

Comandi locali ora disponibili per M01/M02: `go test ./...` e `go vet ./...`; `go test -race -timeout=30s ./internal/applier` è superato per M02. Race detector trova data race nelle esecuzioni osservate; non dimostra quorum, linearizzabilità o assenza di deadlock in ogni schedule. Test e vet di entrambi i package locali e race mirato M02 sono eseguiti, come riportato nelle evidenze locali; le verifiche distribuite restano future.

Il gate M14 richiede tutti i test obbligatori e AC associati, risultati riproducibili e zero violazioni note. I test di power loss fisico restano esclusi: non colmare la lacuna con risultati di kill del processo.

## Controesempi obbligatori e oracle indipendente

T-022/checker: storia sintetica PUT(x,1) completata, poi GET(x)=0, poi retry identico della PUT già completata. Il checker deve rifiutarla: il retry non può spostare la prima PUT dopo la GET. Se il primo tentativo ha solo timeout e nessuna risposta definitiva, l'intervallo resta pendente fino al primo completed o alla fine della storia; non assumere l'assenza dell'effetto.

Raggruppare soltanto tentativi con stessa identità **e stesso comando canonico**. REQUEST_CONFLICT, STALE_SEQUENCE e SEQUENCE_GAP sono osservazioni del protocollo di sessione, non duplicati riusciti; il modello completo include sessioni, esito originale, sequenza consumata e quote. Confrontare tutte le risposte definitive duplicate con il risultato originale, senza introdurre nuovi effetti. Per i risultati completed senza modifica (CAS fallita, quota), modellare anche l'avanzamento di sequenza ove previsto.

T-008/apply-backlog: commit 5 con lastApplied 0; prima di qualunque completamento, commit 7. La sequenza schedulata deve essere esattamente 1..7, una volta; saturare inoltre la coda e verificarne ripresa. T-015/snapshot-epoch e T-016/hard-state-handoff controllano le barriere specificate nello storage. T-021 conserva un registro ghost globale delle entry diventate committed e confronta tutti i leader futuri con quel prefisso, anche dopo compaction; verificare soltanto l'uguaglianza dei log correnti non prova Leader Completeness.

Ogni criterio mantiene il test primario nella matrice; questi sottocasi sono obbligatori nello stesso identificatore. Tutti restano **Not run**. I limiti di 20 storie e 120 s sono budget massimi: se il budget globale termina, casi mancanti sono inconclusive, mai pass implicito.

## Evidenze locali M01

T-008/M01 e T-009/M01 sono eseguiti e passano nel sottoinsieme della roadmap: 12 test principali, 44 sottocasi, tre ripetizioni aggiuntive e 100% statement coverage del package locale. Modello oracle a lista/stringhe indipendente dalla mappa di produzione, seed fisso 19 e confronto dopo ogni passo. Vedere [comandi e limiti](milestone-m01.md). Alla consegna M01 i test distribuiti, il backlog apply, il checker di linearizzabilità, la race detection e la fault injection erano Not run. Seguono le evidenze M02.

## Evidenze locali M02

T-008/M02 e T-018/M02 Passed: 20 nuovi test; suite completa ripetuta tre volte, race detector mirato superato una volta senza race segnalate. Copertura: applier 99,3%, statemachine 100%. TestT008ApplyBacklogExactlyOnce esercita la separazione dei cursori schedulato/completato; TestT008QueueFullAndBlockingBackpressure esercita saturazione e ripresa. TestT018ShutdownDuringApplyAndConcurrentWaiters e TestT018ShutdownWakesBlockedProducers esercitano il lifecycle. TestT028FakeBoundariesAndControlledDelay fornisce fondamenta clock/transport/storage solo nei test. Vedere [scenari completi, comandi e limiti](milestone-m02.md). AC-008, AC-018 e AC-028 completi restano aperti ai gate finali; nessun risultato distribuito o di replay completo dichiarato.

## Evidenze revisione pre-M03

19 novembre 2026: [riesame M02](pre-m03-review.md) riprodotto l’unico return scoperto di cancellazione dopo copia e aggiunto test deterministico. Ora 21 test applier passano con 100,0% statement coverage; M01 resta 12 test/44 sottocasi, 100,0%. Un run race mirato superato. Vettori statici formato superano aritmetica/checksum, non esecuzione recovery. Il [piano finito C-02](macos-storage-contract.md) definisce futuri test isolati piattaforma; nessun test M03 o esperimento OS/power loss eseguito.

## Evidenze successive M03 preliminare

[Relazione di fase](milestone-m03-preliminary.md): GATE C-02 VERIFIED per primitive locali, M03 PARTIALLY COMPLETED. Passano 7 test storageformat/18 sottocasi e 13 funzioni test storagefs/16 sottocasi; superati race mirato e regressioni M01/M02 invariate. Ambito codec: frame/entry/digest/manifest senza stato; nessun motore WAL/replay o chiusura completa AC-013/AC-014/AC-023. Gate snapshot e successivi aperti. Cifre/stati precedenti descrivono la fase storica pertinente.

## Chiusura M03 locale

[Evidenze finali](milestone-m03.md): M03 COMPLETED; T-013/parte storage AC-013 locali Passed. WAL con 17 funzioni principali/25 sottocasi, 82,9% statement coverage locale; passano regressioni M01/M02, codec/adattatore e race mirato WAL/adattatore/applier. Tutte le 18 aspettative recovery canoniche coperte al confine byte/namespace pertinente. Integrazione risposte Raft FR-013 completa, restart server AC-014 e AC-023 end-to-end dipendono da milestone successive; accettazione snapshot AC-015/AC-016 a M13. Copertura/race/test processo non certificano resilienza a guasti fisici. Nessun ID requisito/AC primario o gate distribuito finale rimosso.

## Evidenze finite M04

[Test e risultati M04](milestone-m04.md) implementano sottoinsiemi locali T-001/T-002/T-003/T-029: tre avvii libreria/identità/lock-prima-bind, fixture configurazione/protocollo canoniche, rifiuto input/dimensione prima del processor, scambio HTTP, cancellazione/timeout 300 ms, cap connessioni, errore/shutdown e build ARM64 nativa. 12 nuove funzioni test M04 più una regressione sequenza coda WAL; race verificata su node/transport/wal/storagefs/applier. Canali/contesti sincronizzano i test; listener loopback dinamici mantenuti e cartelle temporanee private piccole evitano gare sulle porte/file personali. Evidenze exit code CLI, safety Raft e applicazione/durabilità end-to-end restano gate successivi.

## Suite elettorale deterministica M05

[M05](milestone-m05.md) aggiunge 17 funzioni test: 16 raft, una integrazione nodo reale. T-004 usa seed 0–19, split forzato, perdita/ritardo/duplicazione/riordino messaggi, crash dopo Sync modello prima della callback, riavvio follower e rifiuto secondo voto; oracoli indipendenti voto/quorum/leader e [tracce salvate](../fixtures/election-v1-results.json) devono riprodursi due volte. T-005 avanza separatamente 100 round heartbeat senza elezione spuria. Testati partizione/heal, risposte vecchie termine maggiore, regole timer, token/Sync/errore/overflow, admission limitata, cancellazione e shutdown con join. Gate disco/canali servizio e clock virtuali evitano sincronizzazione sleep. Riapertura WAL effettiva e tre nodi loopback provano adattatori; nessun nuovo crash OS/alimentazione o operazione client. Race verificata raft/node/transport/wal/storagefs/applier; regressione originale sequenza-coda WAL conservata.

## Suite replica M06

[M06](milestone-m06.md) aggiunge 11 funzioni test finali (10 raft, una nodo), conservando due test preliminari lifecycle e ogni fixture elettorale/WAL originale. T-006 copre riconciliazione suffisso, duplicati/heartbeat corto, conflitto committed, correlazione invio effettivo, hint/vecchie generazioni, quota locale/errore Sync, split wire/WAL massimo, tagli frame/riapertura e riavvio follower tre nodi reali. Cinque seed deterministici riprodotti due volte contro [risultati salvati](../fixtures/replication-v1-results.json) e invarianti indipendenti vista disco. M05 20 seed/100 round ancora superati. Nessun test commit/applier riportato impropriamente come comportamento M07 implementato.

## Suite finita commit/applicazione M07

[M07](milestone-m07.md) aggiunge 14 test: commit corrente e controesempio vecchio termine; cap prefisso follower/checkpoint fallito; cursori schedulato/applicato distinti; backlog M02 reale capacità 1 5→7 con ghost committed; percorsi panic/negativo dominio/cancellazione/conservazione risultati; tagli checkpoint reali/replay CAS nuovo; tre [tracce commit](../fixtures/commit-v1-results.json) riprodotte due volte con partizione/elezione/riavvio e oracoli indipendenti committed/risultati/stato; CAS concorrenti/failover/replay loopback reali. Fixture/suite precedenti superate. Simulatore controlla eventi core, backlog runtime verifica separatamente scheduling asincrono; nessuno prova ogni schedule OS.

## Evidenze di fase M08

[Relazione M08](milestone-m08.md): FR-009/FR-012, AC-009/AC-012 e T-009/T-012 superati solo per sottoinsieme roadmap PUT/DELETE, validazione HTTP rigorosa, deadline, unknown/not_admitted e OpenAPI. Test includono cancellazione con disco/apply bloccati, perdita osservata a termine maggiore, ammissione limitata con capacità peer separata, tre nodi reali con scritture concorrenti/elezione/minoranza, risposta persa senza retry automatico e DELETE ripetuta con nuovo risultato. Checker schema/fixture HTTP include controlli negativi ed estensioni canoniche runtime. Regressioni M01–M07 e race mirato superati. GET AC-009 completa resta M10; retry dedup/failover AC-012 resta M11, con snapshot/checker storie ai gate successivi. Obbligo artefatto/fixture sottoinsieme M08 C-01 soddisfatto; nessuna stabilità v1 completa dichiarata. C-02 e obblighi successivi C-03 mantengono limiti originali.

## Evidenze MVP interno M09

[M09](milestone-m09.md) soddisfa FR-014/AC-014/T-014 e FR-018/AC-018/T-018, più sottoinsieme roadmap NFR-003/AC-023/T-023. Nuovo test startup controllato verifica replay solo follower a commit 1 con suffisso 2, poi applicazione legale noop nuovo termine. Test reali processi figli uccidono un follower, leader, tutti, riavviano storage integro, confrontano byte confermati/valori realmente ricostruiti e riprendono PUT/DELETE. SIGTERM scrittura pendente verifica unknown, esclusione suffisso e rilascio risorse. Test CLI/errori coprono input limitato/redatto, inizializzazione mancante, lock duplicato, bootstrap ripetuto, corruzione, cancellazione prima di avvio e coerenza configurazioni esempio. Rieseguite regressioni M01–M08 e race. Test usano un cluster temporaneo a tre nodi per volta, attese limitate e dati piccoli; nessun benchmark o guasto fisico. Variante GET HTTP AC-023 resta M10, snapshot M13, checker completo M14. OpenAPI/fixture M08 e gate successivi C-01/C-02/C-03 invariati.

## Evidenze gate letture M10

[M10](milestone-m10.md): superati FR-019/AC-019/T-019 e porzione GET FR-009/AC-009/T-009. T-019 esegue seed 42/117/203 due volte con ordinamento eventi esplicito, isolamento dopo scarto messaggi in volo, ghost committed e oracolo read per slot indipendente. Superati test disco/apply/checkpoint bloccati, fixture GET HTTP/OpenAPI rigorose, storia HTTP cinque operazioni con ricerca ordini/controesempio indipendente e verifiche reali follower/failover/minoranza. Crash/restart tre processi verifica inoltre recovery dati confermati tramite GET, complementando AC-023/T-023 senza snapshot. Regressione completa M01–M09 e race mirato registrati nella relazione. M11 CAS/dedup/AC-012 e snapshot M13 restano aperti; checker generale AC-022/T-022 resta M14. C-03 acquisisce solo evidenze M10 lettore obsoleto/slot, non chiusura di ogni condizione.

## Evidenze gate CAS/sessioni M11

[M11](milestone-m11.md) soddisfa FR-010/AC-010/T-010, FR-011/AC-011/T-011 e FR-012/AC-012/T-012 per profilo sessioni v2 esplicito. Evidenze includono modelli indipendenti risultati/highwater ordinati, cap 1024 sessioni senza eviction, CAS canonico massimo, duplicato committed/cancellazione/shutdown bloccati, esclusione suffisso speculativo, tre seed riprodotti due volte, retry reale risposta persa/nuovo leader, CAS/duplicati concorrenti e recovery crash follower/leader/tutti processi. Nuovi vettori configurazione/identità/header testano confine compatibilità senza cambiare fixture vecchie. Conservati slot/partizione/replay GET e tutti test M01–M10. Evidenza dedup M11 C-03 soddisfatta; snapshot M13 e checker generale M14 aperti. Infrastruttura guasti/osservabilità/metriche M12 non implementata. Nessuna suite finita o race costituisce prova formale.

## Evidenze M12 e revisione M11

[M12](milestone-m12.md) soddisfa FR-017/AC-017/T-017, FR-020/AC-020/T-020 e NFR-008/AC-028/T-028: log redatti correlano elezione e timeout HTTP, metriche locali restano disponibili senza quorum, replay da manifest salvato è identico e rileva prima divergenza. Seed 7/42/117, partizione/heal, delay/drop/duplicate, crash/restart, short write/ENOSPC/Sync failure, modelli distinti e limiti inconclusive verificati. Revisione M11 controlla sequenze 12/11/13, gap/conflitto, cap 1024 e replay su macchina nuova. Regressioni profilo v1/v2/failover/recovery/GET/CAS mantenute; M13 snapshot e M14 checker generale restano aperti.

## Piano verificabile pre-M13

La [revisione pre-M13](pre-m13-review.md) contiene la matrice futura T-015/T-016/T-026 e distingue design/prove mancanti. Test snapshot/compaction/install sono NOT RUN; simulatore M12 attuale non implementa quei cutpoint. Primi lavori proponibili in un futuro incarico: codec stateless e vettori, handshake capture in memoria, oracoli e prove isolate delle barriere, prima di integrare writer/recovery attivi. Conservare ghost committed anche dopo compaction, risultati sessioni originali e voto finale; nessuna modifica al gate checker M14. Questa revisione aggiunge solo regressioni dei due bug M12 documentati.

## Evidenze parziali M13 Fase A

[Relazione M13 Fase A](milestone-m13-preliminary.md): PRELIMINARY PHASE COMPLETED, M13 complessiva PARTIALLY COMPLETED. T-015/AC-015: codec, copia atomica e restore isolato/sessioni verificati, non trasferimento a follower o cambio termine durante install. T-016/AC-016: integrità immagini e rifiuti verificati; nessuna nuova pubblicazione, generazione, switch o crash recovery, criterio aperto. T-026/AC-026: limiti logici 4 MiB/10000 chiavi/16 KiB valori/1024 sessioni, immagine <=8 MiB e controllo copia a capacità uno verificati in memoria; picco directory, riserve fisiche, RAM/CPU/SSD non misurati. C-01 design RESOLVED e conformance codec isolata verificata; estensione C-02/OQ-01 e C-03 snapshot CONDITIONALLY READY. Nessun gate completo chiuso dal solo sottoinsieme; M14 non iniziata.

## M13 Fase B — 23 novembre 2026

La [Fase B](milestone-m13-persistence.md) aggiunge evidenze isolate su scrittura/rilettura, CURRENT, generazioni conservate, recovery nuovo senza replay del suffisso, 16 cutpoint e due uscite processo pre/post rename. T-015/AC-015/FR-015: persistenza e dedup, non trasferimento/installazione. T-016/AC-016/FR-016: pubblicazione isolata, non cleanup/compaction/switch live. T-026/AC-026/NFR-006: riserva old+new+staging e quote simulate, non report RSS/CPU o ammissione runtime. C-01/OQ-05 RESOLVED; C-02/OQ-01 isolato VERIFIED ma integrazione e C-03 CONDITIONALLY READY. M13 PARTIALLY COMPLETED, criteri completi aperti, M14 non iniziata.

## M13 Fase C — 23 novembre 2026

La [Fase C](milestone-m13-runtime-recovery.md) è RUNTIME RECOVERY PHASE COMPLETED: RecoverCommitted ripristina S e applica soltanto S+1..C con M02, poi drena/chiude il worker isolato prima del nuovo applier a C. WAL e snapshot sono validati sotto LOCK continuo. L'avvio è esplicito via node.StartAPIWithSnapshotRecovery per v2; StartAPI/CLI ordinari mantengono il guard base zero. Nessun fallback con CURRENT/snapshot corrotti. KV/sessioni, hard state e A=L=C verificati con crash/restart follower/leader/tutti processi. C-01/OQ-05 confermato; sottoinsieme recovery C-02/OQ-01 verificato, C-02/C-03 complessivi CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti: compaction, cleanup e InstallSnapshot non implementati. M13 PARTIALLY COMPLETED, M14 non iniziata.

## M13 Fase D — 23 novembre 2026

La [Fase D](milestone-m13-compaction-preliminary.md) è ISOLATED COMPACTION PHASE COMPLETED: rappresentazione base-S approvata, candidata da apply reale isolato e prova campo per campo contro replay completo. Pubblicazione/recovery riusano B/C in directory dei test; sorgenti e generazioni precedenti conservate, nessuna riparazione del WAL nella prova D. PrepareCompaction è solo in memoria; orchestrazione privata senza chiamanti runtime. StartAPIWithSnapshotRecovery invariato. C-01/OQ-05 confermato, evidenze isolate C-02/OQ-01 aggiunte; C-02/C-03 complessivi CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016, T-026/AC-026/NFR-006 completi aperti. InstallSnapshot, compaction live, GC e cancellazione prefissi non implementati; M13 PARTIALLY COMPLETED, M14 non iniziata.

## M13 Fase E — 23 novembre 2026

La [Fase E](milestone-m13-installsnapshot-preliminary.md) è **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: ricevente/controller dormienti, chunk M04 esistenti, persistenza reale M05 di termine/voto, suffisso locale coerente, pubblicazione B sotto LOCK continuo, KV/sessioni nuovi e apply epoch, ACK finale correlato e catch-up deterministico del suffisso verificati in isolamento. Nessuna integrazione ordinaria node/service/server/transport. C-01/OQ-05 confermato; aggiunte evidenze isolate C-02/OQ-01 e C-03, entrambi complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. InstallSnapshot runtime, compaction live, GC ed eliminazione prefissi non attivati; M13 PARTIALLY COMPLETED, M14 non iniziata.

Definizioni ufficiali complete invariate: T-015 richiede installazione follower molto arretrato con retry chunk/cambio termine; T-016 cutpoint pubblicazione **e cleanup**; T-026 errori quote dataset/code/disco con evidenze RSS, CPU e spazio di picco. E aggiunge trasferimento/epoch/suffisso/dedup isolati e guasti persistenza/handoff alle evidenze A–D. Restano integrazione RPC/replica ordinaria, compaction/eliminazione/GC live, interazioni quote runtime e report risorse misurato. Stato logico compattato abilita il trasferimento; GC non serve alla ricezione isolata, ma cleanup deve esistere prima di superarne il criterio di sicurezza. Matrice dettagliata e risultati reali nel report E.

## M13 Fase F — 29 novembre 2026

La [Fase F](milestone-m13-installsnapshot-runtime.md) è **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Solo node.StartAPIWithInstallSnapshot(v2) abilita installazione/fallback RPC su directory preparate; avvio/CLI ordinari e recovery C invariati. Verificati catch-up RPC reale a tre nodi temporanei, ACK finale perso, failover con RPC pendente, crash/restart di un figlio, retry sessioni e handoff worker/lifecycle concorrente. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. M13 PARTIALLY COMPLETED; M14 non iniziata. Nessuna compaction live, eliminazione prefissi WAL o GC; tutte le generazioni conservate.

Obiettivi ufficiali invariati: T-015 installazione molto arretrata con retry chunk/cambio termine; T-016 ogni cutpoint pubblicazione/cleanup; T-026 rifiuto deterministico dataset/code/disco ed evidenze RSS/CPU/spazio picco. F aggiunge RPC controllato, handoff concorrente, recovery processo reale e prosecuzione CAS originale/GET nuovo alle prove A–E. Restano aperti fault runtime combinati più estesi, compaction/eliminazione/cleanup live ed evidenze risorse complete. GC non serve per trasferire immagine preparata, ma la sua safety cleanup non passa prima dell'implementazione. Report distingue test rete reali da regressioni fault isolate.

## M13 Fase G — 29 novembre 2026

La [Fase G](milestone-m13-live-switch.md) è **CONTROLLED LIVE SWITCH PHASE COMPLETED** soltanto in directory test temporanee private. StartAPIWithLiveSwitchForTesting più SwitchGenerationForTesting espliciti catturano S reale, preparano righe separate durante l'attività e pubblicano poi hard state corrente e suffisso completo S+1..N sotto proprietà continua. Mappe/worker/cursori/epoch live conservati, non ripristinati a S. Tutte le generazioni conservate. Default, trigger automatici, eliminazione prefissi e GC disabilitati. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

Obiettivi ufficiali invariati: T-015 follower arretrato/retry chunk/cambio termine; T-016 ogni cutpoint pubblicazione E cleanup; T-026 errori quote più RSS/CPU/spazio picco. Evidenze A–F estese con metadati/suffisso barriera live finale, mappe non riavvolte, trasferimento occupato, restart tutti nodi e confronti fault processo. Criteri completi aperti per accettazione combinata, eliminazione/cleanup e report risorse. Report G separa switch safety, replication safety e deletion safety non verificata, fornendo prerequisiti osservabili/matrice test per futura GC autorizzata senza scegliere retention nuova.

## M13 Fase H — 29 novembre 2026

La [Fase H](milestone-m13-gc-preliminary.md) è **BLOCKED all'esecuzione; pianificatore readonly autorizzato implementato e verificato**. G e ADR-005/ADR-010 richiedono ancora policy retention/eleggibilità approvata; l'incarico vieta di inventarla. InspectGC/RevalidateGC inventariano dipendenze, proteggono riferimenti dichiarati e rilevano osservazioni obsolete/corrotte/pericolose, ma AuthorizedDeletes sempre vuoto. Nessun esecutore, rimozione WAL effettiva, GC runtime o trigger. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

T-015 ufficiale richiede ancora installazione molto arretrata con retry chunk/cambio termine; T-016 ogni cutpoint pubblicazione/cleanup; T-026 errori quote più RSS/CPU/spazio picco. H aggiunge pianificazione deterministica limitata, protezione dipendenze dichiarate e test osservazioni obsolete alle prove A–G. Cleanup/eliminazione/recovery GC parziale e coordinamento pin runtime NOT RUN; nessun criterio completo chiuso. Primo prerequisito successivo è protocollo retention/eleggibilità/proprietà approvato, non planner verde o regola numerica dedotta dalla pressione disco.

## Accettazione operativa M13 — 5 dicembre 2026

**M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**, nei limiti del [pacchetto conclusivo operativo](milestone-m13-operational-closure.md). T-015/AC-015 M13 verificati, T-016/AC-016 verificati nel dominio finito dichiarato e nuovi test fencing/startup/GC offline; T-026/AC-026 sottoinsieme M13 quote/picco/install/compaction verificato. Parte RAM/CPU e report completo T-026/AC-026 restano OPEN a M15 secondo roadmap. Le definizioni originali sopra non cambiano. Preservati66 tagli/1788 immagini/12 P2 negative e CRC-A13 fail-closed; nessun PASS della recuperabilità totale dedotto da P1-finale. Runtime GC, root arbitrarie, garanzie fisiche e checker generale M14 non sono accettati qui.
