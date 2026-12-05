# Profilo applicativo versionato per sessioni replicate

[Indice](../README.md) · [English](../../en/adr/ADR-010-session-profile.md)

**ADR-010 — Progetto M11 accettato, 22 novembre 2026; evidenze implementazione registrate nella relazione M11.**

## Problema

M08–M10 persistevano client_id/sequence come metadati senza deduplicazione. Replay degli stessi byte committed con regole sessioni può rimuovere effetti già confermati. Abilitare silenziosamente sessioni su directory v1 è insicuro. Cache solo leader non risolve.

## Decisione e compatibilità

Aggiungere configurazione v2 esplicita che richiede application_version=2, includendo campo nel config_hash condiviso. Nodo v2 usa IDENTITY con checksum format_version=2 e stessi campi identità; versione denota semantica sessioni dall’origine vuota. Configurazione v1 e IDENTITY v1 esistenti conservano byte esatti e semantica M10. Eseguibile nodo esistente seleziona profilo dalla configurazione; niente negoziazione rolling o conversione automatica.

M11 richiede cluster nuovo/directory private vuote con bootstrap esplicito e tutti tre membri v2. Apertura di qualunque profilo identità con l’altro fallisce prima di riparazione WAL/replay/listener; hash condivisi impediscono anche RPC peer con profili misti. Conservare directory v1 esistenti e usarle solo come profilo legacy M10. Nessuna migrazione in-place, copia dati attivi o reset silenzioso. Migrazione export/import offline richiederebbe progetto separato e qui non implementata.

Frame/transazioni WAL, comandi/digest, CURRENT e snapshot vuoto restano codifiche v1 approvate. Nessun nuovo campo replicato necessario: identità e sequence già presenti. Mutazioni nel profilo v2 richiedono inoltre header HTTP `X-QuorumKV-Application-Version: 2`; v1 rifiuta tale header e v2 rifiuta versione assente/diversa prima di ammissione. Test client lo deriva dalla configurazione. Risposte mutanti v2 confermano stesso header versione e client M11 rifiuta conferma assente/diversa come unknown. Binari storici possono ignorare header richiesta sconosciuti, quindi nessun completamento tra versioni viene considerato affidabile. GET invariata. Evita che vecchio client tratti silenziosamente sequenza ripetuta come operazione nuova su endpoint riusato. Nuova versione identità cambia esplicitamente contratto applicativo, anziché modificare silenziosamente significato vecchi byte. Snapshot vuoto v2 senza sessioni; snapshot completi/compaction restano M13.

## Ownership e risultati

Envelope comando committed privato porta metadati entry canonica limitati attraverso worker M02 invariato a wrapper sessioni attorno a M01 invariata. Wrapper controlla atomicamente identità/digest, applica al massimo una volta e conserva sequence/digest/ultimo risultato compatto/indice originale. Solo lavoro committed lo raggiunge. Replay nuovo ricostruisce mappa e sessioni insieme; nessun secondo database persistente sessioni. Entry duplicate avanzano comunque indici apply effettivi. Controlli completamento/leadership usano indice/termine nuovo tentativo committed; HTTP riporta indice risultato originale conservato.

## Limiti e validazione

Massimo 1024 sessioni, niente TTL/eviction, solo ultimo risultato <=512 byte ciascuno; sequenze vecchie mai riapplicate. Risultato compatto senza valori precedenti. Esiti unknown ancora possibili e ogni retry attraversa nuovo tentativo leader/quorum/apply. Testare rifiuto vecchio/nuovo senza modifiche file, vettori canonici identità/configurazione v2, CAS duplicati concorrenti, conflitti payload, errori ordinati, failover e recovery tutti processi. Preservare fixture originali. Nessuna garanzia universale exactly-once, OS/alimentazione o M12/M13.

## Decisione progettuale pre-M13 — 22 novembre 2026

La [revisione pre-M13](../pre-m13-review.md) conferma snapshot QSN1/payload v1 con sessioni complete e identità/config v2 per il runtime stateful futuro; nessuna migrazione v1 o modifica ai vettori. Scelti capture dopo drain/parking del worker e copia atomica KV/sessioni, barriera finale distinta con hard state aggiornato, CURRENT autorevole senza fallback, riserva picco e InstallSnapshot come parte M13. Contratto progettuale precisato; writer/codec generale/install/recovery snapshot non implementati e proprietà T-015/T-016/T-026 non validate. C-01 design RESOLVED, estensione C-02 e C-03 snapshot CONDITIONALLY READY; nessuna accettazione durabilità OS/alimentazione. M13 NON INIZIATA.

## Conformità isolata M13 Fase A — 22 novembre 2026

[Fase A](../milestone-m13-preliminary.md) implementa il formato QSN1/payload v1 e copie owner-only KV/sessioni, con v2 binding e restore esclusivamente nuovo/isolato. Nessuna versione o migrazione aggiunta; vettori precedenti immutati. Confermato controllo worker separato dai comandi indexed, drain B e proof coerente prima di copiare, encoding dopo Release. C-01 conformance isolata verificata; nessuna accettazione delle generazioni, InstallSnapshot, compaction o crash consistency runtime. C-02/C-03 e T-015/T-016/T-026 completi restano aperti.

## Persistenza isolata M13 Fase B — 23 novembre 2026

La [Fase B](../milestone-m13-persistence.md) verifica build/pubblicazione/recovery isolato QSN1 e CURRENT, voto finale aggiornato e conservazione completa sessioni v2. Confermati formato e protocollo esistenti, senza terzo manifest o migrazione. Nuove evidenze C-02 isolate VERIFIED; integrazione C-02/C-03 CONDITIONALLY READY. Cleanup, switch runtime, replay suffisso, compaction e InstallSnapshot non implementati; T-015/T-016/T-026 completi aperti, nessun claim OS/alimentazione.

## Recovery runtime M13 Fase C — 23 novembre 2026

La [Fase C](../milestone-m13-runtime-recovery.md) adotta il recovery base-S e il replay del solo suffisso committed su KV/sessioni nuovi prima dei listener, tramite capability esplicita v2 e LOCK continuo. Termine/voto da WAL finale, cursori A=L=C, nuova epoca iniziale, nessun result ring storico. Percorso predefinito base zero invariato; nessun nuovo formato/configurazione o migrazione. C-02 recovery runtime verificato soltanto nel sottoinsieme; C-02/C-03 restano CONDITIONALLY READY per ciclo live, compaction/installazione ed epoche. T-015/T-016/T-026 completi aperti, nessuna garanzia OS/alimentazione.

## Compaction isolata M13 Fase D — 23 novembre 2026

La [Fase D](../milestone-m13-compaction-preliminary.md) adotta la rappresentazione già approvata senza nuovi campi: snapshot QSN1 e WAL base-S, hard state finale, suffisso completo e CURRENT v1 con identità v2. Il nuovo incarico consente la verifica isolata non distruttiva; nessuna ulteriore decisione di formato necessaria. Cattura derivata da apply effettivo, confronto KV/sessioni/indici/suffisso prima e dopo pubblicazione B/C. Reader senza repair soltanto nella prova D; comportamento ordinario invariato. C-02/C-03 complessivi CONDITIONALLY READY e T-015/T-016/T-026 aperti. Nessuna attivazione live, GC, cancellazione o InstallSnapshot autorizzata dalla sola equivalenza.

## M13 Fase E installazione isolata — 23 novembre 2026

La [Fase E](../milestone-m13-installsnapshot-preliminary.md) è **ISOLATED INSTALLSNAPSHOT PHASE COMPLETED**: ricevente/controller dormienti, chunk M04 esistenti, persistenza reale M05 di termine/voto, suffisso locale coerente, pubblicazione B sotto LOCK continuo, KV/sessioni nuovi e apply epoch, ACK finale correlato e catch-up deterministico del suffisso verificati in isolamento. Nessuna integrazione ordinaria node/service/server/transport. C-01/OQ-05 confermato; aggiunte evidenze isolate C-02/OQ-01 e C-03, entrambi complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. InstallSnapshot runtime, compaction live, GC ed eliminazione prefissi non attivati; M13 PARTIALLY COMPLETED, M14 non iniziata.

Decisioni esistenti invariate: un protocollo canonico di pubblicazione, termine/voto **locali** aggiornati, conservazione suffisso con confine corrispondente, restore atomico KV/sessioni dopo CURRENT, ACK parziale mai prova di replica. LOCK stabile prestato senza rilascio; vecchio apply completa prima della sostituzione, epoch nuova rifiuta completamenti obsoleti. Nessuna autorizzazione compaction/GC runtime e nessuna migrazione v1.

## M13 Fase F runtime controllato — 29 novembre 2026

La [Fase F](../milestone-m13-installsnapshot-runtime.md) è **CONTROLLED RUNTIME INSTALLSNAPSHOT PHASE COMPLETED**. Solo node.StartAPIWithInstallSnapshot(v2) abilita installazione/fallback RPC su directory preparate; avvio/CLI ordinari e recovery C invariati. Verificati catch-up RPC reale a tre nodi temporanei, ACK finale perso, failover con RPC pendente, crash/restart di un figlio, retry sessioni e handoff worker/lifecycle concorrente. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY. T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi restano aperti. M13 PARTIALLY COMPLETED; M14 non iniziata. Nessuna compaction live, eliminazione prefissi WAL o GC; tutte le generazioni conservate.

Conservati stessi contratti pubblicazione, termine/voto, suffisso e sessioni. Attivazione F esplicita ne adotta integrazione service/RPC soltanto nel perimetro limitato verificato; nessuna autorità automatica di rotazione/eliminazione o garanzia fisica più forte.

## M13 Fase G switch non distruttivo — 29 novembre 2026

La [Fase G](../milestone-m13-live-switch.md) è **CONTROLLED LIVE SWITCH PHASE COMPLETED** soltanto in directory test temporanee private. StartAPIWithLiveSwitchForTesting più SwitchGenerationForTesting espliciti catturano S reale, preparano righe separate durante l'attività e pubblicano poi hard state corrente e suffisso completo S+1..N sotto proprietà continua. Mappe/worker/cursori/epoch live conservati, non ripristinati a S. Tutte le generazioni conservate. Default, trigger automatici, eliminazione prefissi e GC disabilitati. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

Adottata cattura separata/barriera storage finale già approvata per switch live temporaneo esplicitamente controllato: conservare stato live reale, termine/voto/C/N locali finali e tutte le entry suffisso necessarie; nessun formato persistente/cursore applied extra. Generazioni sorgenti immutabili conservate proteggono trasferimenti, ma GC/eliminazione richiedono politica retention approvata ed evidenze indipendenti unlink/fsync/crash. Selezione CURRENT da sola non autorizza eliminazione.

## M13 Fase H gate retention — 29 novembre 2026

La [Fase H](../milestone-m13-gc-preliminary.md) è **BLOCKED all'esecuzione; pianificatore readonly autorizzato implementato e verificato**. G e ADR-005/ADR-010 richiedono ancora policy retention/eleggibilità approvata; l'incarico vieta di inventarla. InspectGC/RevalidateGC inventariano dipendenze, proteggono riferimenti dichiarati e rilevano osservazioni obsolete/corrotte/pericolose, ma AuthorizedDeletes sempre vuoto. Nessun esecutore, rimozione WAL effettiva, GC runtime o trigger. C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/AC-015/FR-015, T-016/AC-016/FR-016 e T-026/AC-026/NFR-006 completi aperti. M13 PARTIALLY COMPLETED; M14 non iniziata.

Prerequisito G irrisolto: policy approvata deve specificare generazioni eleggibili, sorgenti recuperabili/installabili conservate e trattamento last-known-good/pubblicazioni incomplete/evidenze errore. H non fornisce tale policy e non deve inventarla. Consentita pianificazione dipendenze readonly; esecutore, rimozione WAL fisica e GC runtime bloccati fino a decisione e test owner/pin/eliminazione/fsync. Nessuna decisione retention nuova accettata da questa nota.

## H.1 contratto conservazione proposto — 29 novembre 2026

**ACCEPTED — 29 novembre 2026, approvazione esplicita H.3; decisioni M11 accettate sopra invariate. Solo design isolato, nessuna GC runtime.** Il [pacchetto H.1](../pre-m13-gc-policy-review.md) propone contratto retention/eliminazione sotto ADR-005 preservando identità/config v2 esplicite, codifiche QSN1/CURRENT esistenti, nessuna migrazione v1 o archivio sessioni parallelo. Recovery/copertura confrontano ogni client/sequence/fingerprint/kind/risultato CAS riuscito o fallito originale e confine committed/speculativo, non solo KV uguale. Generazione precedente archivio storico autonomo al proprio checkpoint, mai permesso implicito di perdere commit confermati o regredire termine/voto locali. Retry/read nuovi e fence completamento invariati.

Approvazione policy e futuri test isolati prima di qualunque rimozione; nessun TTL/eviction sessioni, GC runtime o fallback automatico proposto. T-015/T-016/T-026 completi e C-02/C-03 complessivi aperti/condizionali. Nessuna accettazione nuova o implementazione discende dalla sezione proposta.

## Evidenze implementazione isolata H.3

[H.3](../milestone-m13-gc-isolated.md) registra otto approvazioni esplicite responsabile e **ISOLATED GC PHASE COMPLETED** dopo Gate 1 senza unlink e Gate 2 su root APFS sintetiche private. Emendamento H.1 accettato autorità di design soltanto; coordinamento riferimenti reali, delete/barriere verificati ogni passo, restart processo e recovery stato completo hanno evidenze isolate. GC runtime/CLI/bootstrap/trigger ordinari restano disabilitati. M13 PARTIALLY COMPLETED; C-01 conformità esistente confermata, C-02/C-03 complessivi CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN. Nessun formato, migrazione o accettazione OS/power loss nuovi.

## Emendamento conservazione runtime Fase I — PROPOSED, 30 novembre 2026

**PROPOSED / PENDING APPROVAL; testo ACCEPTED M11 e H.1 sopra invariato.** La [proposta Fase I](../milestone-m13-gc-runtime-readiness.md) conserva risultati CAS originali cached riusciti/falliti, sequence/digest/kind/indice, slot GET nuovi e fence client not_admitted/unknown/completed esistenti durante futura manutenzione. Riferimenti/copie runtime non diventano automaticamente pin H.3. Nessun rollback B, eviction sessioni, formato nuovo o eliminazione runtime accettati. Rivedere alternativa runtime separata ADR-005 e gate evidenze prima di implementare quiescenza o retirement.

## Emendamento conservazione offline Fase J — ACCEPTED, 30 novembre 2026

**ACCEPTED — 30 novembre 2026, ratifica esplicita responsabile Fase K; M11/H.1 ACCEPTED esistenti invariati. Solo approvazione design, non evidenza test K superati.** Il [pacchetto lifecycle J](../pre-m13-offline-gc-review.md) richiede conservazione per nodo di KV committed autorevoli e sessioni/sequence/fingerprint/kind/risultato-indice CAS originale completi, più termine/voto/C/N/base locali e speculative non applicate. Archivio B recupera solo proprio checkpoint, mai autorità automatica. Prove post-manutenzione includono read ordinate nuove e retry CAS originali riusciti/falliti dopo restart/catch-up reale tre nodi; KV coincidenti di un nodo non bastano. Nessuna migrazione, TTL/eviction, riscrittura risultati, fallback recovery automatico, formato persistente o semantica client nuovi proposti. Solo sette decisioni J nominate approvabili esplicitamente; approvazione esplicita responsabile registrata nella Fase K.

## Conservazione operativa OP-M13-01/02 — ACCEPTED, 5 dicembre 2026

Mandato esplicito FINAL OPERATIONAL CLOSURE: [ingresso managed e manutenzione](../milestone-m13-operational-closure.md) preservano insieme KV/sessioni, sequence/fingerprint/kind, risultato CAS riuscito/fallito e indice originali, hard state/C/N/base per nodo. Il certificato amministrativo conserva identità/hash e prova del recovery, non introduce una tabella sessioni parallela o migrazione. Prima di uscire dal fencing e dopo resolve esplicito si confronta lo stato autorevole completo e B al proprio checkpoint. Nessun fallback, TTL/eviction, riscrittura risultati o outcome HTTP nuovo. Formati snapshot/WAL/profilo v2 invariati; registro amministrativo separato approvato con OP-M13-02. H.1/J ACCEPTED e proposta I separata invariati. C-03 globale resta condizionale per M14; parte M13 verificata dalla relazione operativa.
