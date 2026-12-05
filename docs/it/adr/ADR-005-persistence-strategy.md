# WAL sincrono e generazioni snapshot

[Indice](../README.md) · [English](../../en/adr/ADR-005-persistence-strategy.md)

**Stato: progetto pre-implementativo, revisione 0.2 — 18 novembre 2026. Nessuna funzionalità o misura è verificata.**

## Identificatore e stato

**ADR-005 — WAL sincrono e generazioni snapshot**. Stato **Proposed**, 18 novembre 2026. Decisione di progetto da confermare ai gate indicati, non evidenza implementativa.

## Contesto

Crash di processo non deve cancellare successi nel modello dichiarato.

## Problema

Coordinare log, voto, commit checkpoint, snapshot e limiti disco.

## Alternative valutate

RAM-only; WAL async; WAL sync e snapshot; motore database esterno.

## Decisione

WAL frame CRC32C transazionali, Sync prima di ack, snapshot generazionali con CURRENT.

## Motivazione

Separa decisioni di consenso e durabilità locale, permette cutpoint riproducibili.

## Conseguenze

Snapshot include sessioni; errore storage ferma il nodo; checkpoint commit locale.

## Svantaggi e limiti

Latenza Sync, picco temporaneo e semantica power loss APFS non provata.

## Requisiti collegati

FR-013, FR-014, FR-015, FR-016, FR-018, NFR-003, NFR-006. Vedere [matrice](../traceability.md).

## Validazione e questioni aperte

M03/M13: sync directory, lock, formato finale e cutpoint; power loss resta garanzia separata. Se i gate falliscono, aggiornare o sostituire questo ADR in entrambe le lingue; conservare ID e storia della decisione.

## Riferimenti

[Specifica correlata](../storage-and-recovery.md); [fonti REF-08/09](../references.md); [roadmap](../implementation-roadmap.md).

## Rivalutazione audit 0.2

WAL sincrono confermato, non atomicità fisica della write: recovery accetta soltanto transazioni complete verificate. Specificata barriera finale, hard state aggiornato, token generation_id/write_sequence e installazione coordinata con applier. Il cap 32 MiB include riserva controllo. Contratti separati per crash processo, sistema operativo e power loss; solo il primo è obiettivo verificabile v1 con test di processo. Non vengono rimosse Sync necessarie. OQ-01/OQ-05 restano gate prima dello storage durevole.

## Decisione pre-M03 — 19 novembre 2026

Conservare strategia e stato implementativo Proposed; nessun nuovo ADR necessario. I [formati canonici](../canonical-formats.md) risolvono il prerequisito progettuale C-01 con byte verificati. Il [contratto macOS](../macos-storage-contract.md) è il candidato formalmente scelto: File.Sync per file regolari sulla baseline Go ispezionata, fsync directory esplicito controllato, inode LOCK stabile con flock esclusivo non bloccante, rename/pubblicazione seriale nello stesso filesystem, errori con chiusura. Fonti/scelte riviste; test capacità NOT RUN.

C-02 è CONDITIONALLY RESOLVED per scelte documentate e OPEN per validazione implementativa, coerentemente con la fase test futuro adattatore dell’audit originale. Ammissibili all’inizio solo test isolati conformità/capacità; integrazione writer/pubblicazione attende evidenze primitive/lock/errori/visibilità. Barriere directory non supportate richiedono revisione qui, non errore ignorato o garanzia generica Sync. T-013/T-023 e T-015/T-016 restano gate accettazione implementativa. [Relazione readiness](../pre-m03-review.md). Nessun codice M03 o claim OS/power loss.

## Validazione preliminare M03

[Evidenze](../milestone-m03-preliminary.md): GATE C-02 VERIFIED per le scelte di primitive locali Darwin/APFS provate. Adottati ownership flock stabile, File.Sync/fsync directory controllati e sostituzione CURRENT nello stesso parent con errori incerti espliciti. Strategia generazionale/WAL complessiva resta Proposed fino ai test completi di fase; non accetta recovery/snapshot non implementati o garanzie OS/power loss. M03 PARTIALLY COMPLETED, in attesa di incarico separato per il residuo.

## Decisione implementativa M03 locale — 20 novembre 2026

[WAL locale M03](../milestone-m03.md) adotta questo ADR per append con frame della generazione iniziale, recovery hard-state/log/commit, lock e bootstrap esplicito. Evidenze T-013 locali superate; token generazione/sequence seguono contratto esistente. Riutilizzate stesse barriere File.Sync/directory e PublishCurrent. Parte snapshot/rotazione completa resta Proposed fino a M13, durabilità end-to-end fino a M09; nessuna garanzia OS/power loss accettata. Nessun formato persistente nuovo o cursore applied ridondante.

## Implementazione elettorale M05 — 20 novembre 2026

[M05](../milestone-m05.md) adotta la decisione per ruoli/timer deterministici, un voto persistente per termine, completamento esatto generazione/sequenza e noop elettorale locale. Un adattatore storage sincrono seriale sospende avanzamento core senza mutex globale; nessun output dipendente positivo prima di Sync. Shutdown conserva errori I/O e ownership fino al drain. Superati oracolo elettorale 20 seed, 100 round heartbeat sani e race mirate. Replica/commit/apply/snapshot completi e garanzie guasti fisici restano ai gate originali; non rende tutto Raft o rotazione generazioni Accepted.

## Decisione implementativa M06

[M06](../milestone-m06.md) conserva questo ADR: sostituzione suffisso canonica sopra confine committed noto, completamento sincronizzato con token esatto e progresso peer limitato. Byte/primitive WAL esistenti riusati; proposte locali conservano riserva con AppendProposal. RPC lecite grandi possono attraversare transazioni WAL limitate con un ack finale e prefisso recuperabile sicuro all’interruzione. Commit/quorum termine corrente/apply e semantica snapshot completa restano gate successivi. Nessuna accettazione Raft completo o durabilità OS/alimentazione inferita.

## Evidenze implementazione M07

[M07](../milestone-m07.md) conserva decisione per prova quorum termine corrente, commit_index sincronizzato, replay stato volatile nuovo tramite M02 invariato e cursori completamento espliciti. Superati oracoli committed/risultati indipendenti, backlog bloccato, tagli checkpoint e test loopback complementari. Nessun checkpoint aggiuntivo, byte persistente nuovo o goroutine per entry. Evidenze C-03 M07 non chiudono gate successivi snapshot/sessioni/read/checker o garanzie guasti fisici.

## Durabilità condizionata processi M09 — 22 novembre 2026

[M09](../milestone-m09.md) fornisce evidenza reale kill/restart singolo/tutti processi per MVP interno, con byte storia confermata e ispezione stato applicato nuovo. Conservare protocollo WAL/checkpoint sincrono esistente; nessun nuovo cursore applied o formato storage. Test richiedono directory integre e maggioranza recuperabile. Accetta solo sottoinsieme roadmap crash processi: evidenza GET HTTP resta dopo M10 e snapshot generali M13. Nessuna accettazione OS/perdita alimentazione o prova completa guasti.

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

## Emendamento H.1 proposto — retention ed eliminazione, 29 novembre 2026

**ACCEPTED — 29 novembre 2026, approvazione esplicita del responsabile nell’incarico H.3 delle otto decisioni H.1. Solo design isolato; nessuna GC runtime autorizzata.** Il [pacchetto decisionale H.1](../pre-m13-gc-policy-review.md) contiene alternative complete, predicato copertura sufficiente, protected set, contratti concorrenza/errori, otto decisioni e venti casi PLANNED/NOT RUN. Estende questo ADR esistente; nessun identificatore ADR o formato persistente nuovo assegnato.

Policy isolata proposta: conservare A valida selezionata da CURRENT e almeno una B precedente distinta, autonoma, coerente e verificata con tutte le dipendenze; massimo ordinale numerico solo fra candidati già verificati in recovery/copertura. Archivio precedente non è fallback automatico e può non contenere tutti i commit confermati correnti. Nessuna B qualificata: bloccare TUTTO cleanup, temporanei inclusi. Conservare ogni dipendenza pinned/writer/reader/pubblicazione/ignota; nessun TTL, eviction per spazio o eliminazione solo conteggio.

Prerequisiti esecuzione proposti: sessione root nuova, cooperativa, singolo processo, con LOCK esistente in directory sintetica temporanea APFS privata, nessuna mutazione/writer/pubblicazione attiva, identità descriptor/file esatta e registro riferimenti reali. Acquisizione pin e retiring di una sola generazione completa non protetta sotto stesso mutex breve; ammissione mutazioni esclusiva attraverso rivalidazione/unlink e pin target sempre rifiutati. Nessun mutex service/core sull'I/O eliminazione; nessuna attivazione runtime ordinaria.

Protocollo parziale proposto: unlink G/wal eleggibile + Sync directory, poi unlink G/snapshot + Sync directory, poi rimozione directory G stessa identità vuota + Sync root, rivalidando ogni passo. CURRENT, A, B e altri protetti invariati in ogni intermedio. Stop/quarantena a errore/incertezza; dopo crash conservare residui incompleti senza ripresa automatica. Nessun journal cleanup persistente nuovo; niente rollback a B o ricreazione file eliminati. Smaltimento riprendibile richiede decisione formato/protocollo separata rivista. Mai cancellare ignoti per nascondere corruzione.

Approvazione emendamento approverebbe design per implementazione isolata e test capacità separatamente autorizzati, non esecutore, cancellazioni reali, GC runtime, gate risolti o M13 completata. H resta BLOCKED; C-02/C-03 CONDITIONALLY READY e T-015/T-016/T-026 completi aperti. Approvazione design registrata in H.3; evidenze implementative e gate restano separati.

## Evidenze implementazione isolata H.3

[H.3](../milestone-m13-gc-isolated.md) registra otto approvazioni esplicite responsabile e **ISOLATED GC PHASE COMPLETED** dopo Gate 1 senza unlink e Gate 2 su root APFS sintetiche private. Emendamento H.1 accettato autorità di design soltanto; coordinamento riferimenti reali, delete/barriere verificati ogni passo, restart processo e recovery stato completo hanno evidenze isolate. GC runtime/CLI/bootstrap/trigger ordinari restano disabilitati. M13 PARTIALLY COMPLETED; C-01 conformità esistente confermata, C-02/C-03 complessivi CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN. Nessun formato, migrazione o accettazione OS/power loss nuovi.

## Emendamento confine runtime Fase I — PROPOSED, 30 novembre 2026

**PROPOSED / PENDING PROJECT-OWNER APPROVAL. Separato dal perimetro isolato H.1 ACCEPTED, che non modifica.** La [revisione Fase I](../milestone-m13-gc-runtime-readiness.md) confronta manutenzione solo offline, quiescenza esplicita limitata e fencing/pin concorrenti. Raccomandato solo offline come prossima opzione progettuale poiché writer attivo e coordinamento pin/namespace runtime incompleto bloccano eliminazione. H.3 resta solo root sintetiche; proposta non autorizza manutenzione offline nodi reali.

Prima design eliminazione runtime: decidere lifetime completo riferimenti acquire-prima-uso (incluse copie sender, worker RPC obsoleti, reader e diagnostica), certificato Close writer verificato, ammissione root e fence epoch/retiring, minaccia namespace, comportamento client/leadership/shutdown, prosecuzione errori parziali e fencing restart. Budget ammissione quiescenza non oltre heartbeat configurato solo se approvato esplicitamente; I/O accettato incerto richiede fail-closed, non ripresa per timeout. GC concorrente richiederebbe eccezione runtime approvata esplicitamente al rifiuto writer attivo H.1, non reinterpretazione. Metadati durevoli, se giustificati, richiedono decisione separata formati canonici/C-01. Conservare recovery solo CURRENT, B archivio autonomo senza fallback, copertura completa e protezione ignoti/residui.

Fase I implementa solo osservazioni readonly e rifiuto conservativo, senza esecutore o sessione retirement live. Campione ottimistico coerente non autorizza eliminazione. Nessuna opzione proposta o garanzia runtime diventa ACCEPTED qui; C-02/C-03 e T-015/T-016/T-026 completi restano condizionali/aperti. Nuova implementazione/eliminazione richiede incarico esplicito separato e gate safety.

## Emendamento lifecycle offline Fase J — ACCEPTED, 30 novembre 2026

**ACCEPTED — 30 novembre 2026, ratifica esplicita responsabile Fase K di tutte le sette decisioni J. H.1 ACCEPTED e testo Fase I separato PROPOSED sopra invariati. Solo approvazione design; gate implementativi ancora obbligatori.** Il [pacchetto decisionale offline](../pre-m13-offline-gc-review.md) valuta OFFLINE PARTIALLY COMPATIBLE: cleanup offline sicuro può contribuire a M13, ma non sostituisce trigger compaction scritto, accettazione install distribuita o lavoro risorse/startup operativo. Sette decisioni nominate approvate esplicitamente in K; nessun identificatore ADR nuovo.

Prima integrazione raccomandata interfaccia C, adattatore lifecycle sintetico controllato, con tutti tre nodi fermi/drenati/joined, provenienza consumatori nota completa e tutti tre inode LOCK esistenti stabili acquisiti senza creazione in ordine node-ID. Nessuna adozione root arbitraria, operazione dati utente, CLI/modalità manutenzione o eliminazione runtime. Costruttore sandbox nuova e Acquire generico create-if-missing attuali non bastano per integrazione nodo fermo. Gate adattatore/capacità separato deve validare root esistenti senza bootstrap/tail repair prima di test unlink.

Conservare policy H.1 esatta A/B/copertura completa/dipendenze/pin/path/ordine/errori. Ogni job una G su un target e massimo tre generazioni/root; ignoti/intento pubblicazione/Close incerta bloccano job intero. Altre root richiedono A valida, non B se nessun cleanup richiesto lì. Dopo errore/parziale/incertezza, gate restart supervisore proposto mantiene tre nodi fermi fino revisione esplicita; non è marker persistente nuovo o modifica recovery ordinario. Dopo successo necessari startup v2 C/F esplicito nuovo e test distribuiti dedup/termine/voto/suffisso/elezione/catch-up. Nessun fallback B o ripresa automatica. Blocco restart durevole host, prova lifecycle CLI indipendente e adozione root reali richiedono design/approvazione successivi.

Approvare decisioni J autorizza solo implementazione con incarico separato: prima test lifecycle/descriptor/provenienza senza unlink, poi cleanup sintetici subordinati a gate esplicito. Matrice 24 righe collega evidenze H.1 ereditate a prove lifecycle/distribuite nuove; nessuna eseguita in J. C-02/C-03 CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN; M13 PARTIALLY COMPLETED. Accettazione copre solo design controllato J; nessuna modifica roadmap/criteri/formati/budget.

## Estensione operativa OP-M13-01/02 — ACCEPTED, 5 dicembre 2026

Approvazione esplicita nel mandato FINAL OPERATIONAL CLOSURE. OP-M13-01 abilita ingresso managed v2 C/F/G/L.3 supportato; OP-M13-02 estende offline H.1/J ai soli cluster locali creati dal lifecycle gestito. [Implementazione/evidenze/uso](../milestone-m13-operational-closure.md). Nessuna adozione arbitraria, migrazione, GC runtime o ratifica della proposta I.

Fencing amministrativo v1 separato: STATE/MANAGED/FENCE checksummed e bounded, file Sync/Close→rename→directory Sync/Close secondo adapter già approvato. Binding root/LOCK reali, lease cluster condivisi dei nodi ed esclusivo amministrativo, tre LOCK esistenti in ordine NodeID prima di effetti. Rotazione durevole del permesso prima degli unlink; tutti tre fence verificati; nuovo permesso tenuto in memoria e consegnato solo dopo verifica completa e tutte le Close riuscite. Fallimento/exit revoca startup anche quando un ready è materialmente visibile ma il nuovo permesso non è stato consegnato. Il registro conserva un certificato statico pre-unlink, non un journal di progresso o auto-resume.

Policy/copertura A/B, protezione dipendenze/ignoti, sei operazioni H.1, CURRENT unica autorità, no fallback/repair invariati. Un errore conserva quarantena e impedisce startup; solo resolve esplicito, sotto esclusione e confronto identità/hash/stato autorevole/B, può completare uscita e rilasciare un nuovo permesso. Residui G preservati, nessuna ripresa automatica delle eliminazioni. Codec WAL/snapshot/config v2 invariati. Formato amministrativo aggiuntivo espressamente autorizzato dal presente mandato, senza modificare semantica commit/voto. Prove ProcessCrash e fault locali, nessuna nuova garanzia power loss/APFS.

Il perimetro K di massimo tre generazioni/root è mantenuto come capacità di ammissione del managed: quarta pubblicazione rifiutata prima degli effetti, con controllo su compaction/InstallSnapshot/publisher. Il limite non sceglie file da eliminare e non modifica H.1; quando non esiste G qualificata resta rifiuto conservativo, non garanzia di progresso sotto quota.
