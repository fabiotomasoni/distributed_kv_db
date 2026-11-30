# M13 Fase K — Integrazione controllata della GC offline

[Indice](README.md) · [English](../en/milestone-m13-offline-gc-integration.md)

Data: 30 novembre 2026. Stato iniziale: HEAD `4dd9d9b`, repository pulito; J era una proposta, H.1 ACCEPTED, esecutore H.3 isolato verificato, I solo osservazione. Nessun commit effettuato in K.

## Autorità e perimetro

L'incarico K del responsabile ratifica individualmente tutte le sette decisioni J. Le sole appendici J di [ADR-005](adr/ADR-005-persistence-strategy.md) e [ADR-010](adr/ADR-010-session-profile.md) diventano ACCEPTED; il testo H.1 rimane invariato, le proposte I rimangono PROPOSED. L'approvazione del design precede l'implementazione; non costituisce un risultato di test.

| Decisione J approvata | Applicazione K |
|---|---|
| Confine contributo M13 | Solo cleanup offline sicuro, senza sostituire gli altri criteri |
| Insieme processi offline | Tutti e tre i nodi completamente arrestati |
| Provenienza lifecycle | Root create dal costruttore test, mai adottate da pathname |
| Sessione cluster esclusiva | Tre LOCK esistenti, ordine node-ID, rilascio inverso dopo validazione |
| Prima interfaccia | Adattatore nel solo binario test; preview predefinita, Execute esplicito |
| Adattamento e unità lavoro | Esatto esecutore H.1; una G target, massimo tre generazioni/root |
| Autorità restart dopo errore | Quarantena, residui, sola diagnosi A/B, nessun restart/ripresa |

Lo scope ufficiale resta [M13 nella roadmap](implementation-roadmap.md): generazioni atomiche/install, compaction e fixture crash, quote deterministiche e picco storage. Trigger di compaction documentato, criteri originali, integrazione operativa e misure non sono assorbiti nella manutenzione offline. [M14](implementation-roadmap.md) conserva checker e prove generali T-021/T-022/T-024/T-030/T-031; non iniziata.

## Componenti e lifecycle

Nuovi file:

- `internal/storagefs/existing_lock_darwin.go` e relativo test: AcquireExisting apre soltanto LOCK già presente, senza O_CREAT/truncate/rename; verifica APFS, permessi, regolarità, nlink, identità descriptor/nome e flock esclusivo nonblocking.
- `internal/snapshot/offline_adapter_test.go`: costruttore delle tre root, capacità non copiabile, mapping configurazioni, ownership nodi, reader reali, shutdown, tre lock, inventario, preview, recovery readonly e autorità restart.
- `internal/snapshot/offline_execute_adapter_test.go`: richiesta esplicita, ticket H.1 nuovo, singola chiamata all'esecutore esistente, fault deterministici e validazione finale.
- `internal/snapshot/offline_gate1_integration_test.go`, `offline_gate2_integration_test.go`, `offline_crash_integration_test.go`: prove con nodi/client/RPC reali, barriere e un figlio posseduto.
- Le due relazioni K in `docs/it` e `docs/en`.

Modificati: quattro ADR bilingui, indici/roadmap e nota storica J. `internal/node/node.go` aggiunge solo StartAPIWithInstallSnapshotTransportForTesting: stessa startup F e factory listener posseduta per perdere un ACK; nessuna operazione GC o modifica dell'avvio normale. Non modificati planner/esecutore H.1, formati, bootstrap, CLI, dipendenze Go.

Il costruttore crea tre directory private e conserva gli inode di nascita prima di inizializzare la storia. Il builder fidato deve restituire precisamente quei percorsi, tre node-ID distinti e la stessa configurazione v2. La variante follower arretrato crea la terza root vuota **all'origine**, senza riavvolgere uno storage usato. Non esiste un opener esecutivo da percorso arbitrario. Tutto l'adattatore GC risiede nei file `_test.go`, esclusi dal servizio compilato.

La storia sintetica usa M02/M11 e pubblicazione snapshot reali: target A=gen-3/base10, B=gen-2/base4, G=gen-1/base0, inizialmente C10/N11/term4/voto n2. Comprende CAS riuscita a indice2 e fallita a indice3 di client distinti. Le attività di elezione e client possono avanzare i metadati; la baseline è sempre lo stato reale dopo shutdown, mai un ripristino dei valori fixture.

Il supervisore avvia al massimo tre nodi. Shutdown deve ritornare senza errore e Done deve essere chiuso prima di marcare un nodo fermo; il certificato comprende drain di listener, worker, applier e storage del percorso nodo esistente. Un errore/Close incerto rende il supervisore inutilizzabile per restart. Una barriera trattiene un writer WAL reale ancora aperto durante il completamento dello stop: sessione e secondo flock sono negati fino a Close. La prova ritarda l'autorizzazione a Close, non il syscall del kernel. I reader diagnostici sono registrati **prima** dell'apertura e rimossi solo dopo Close verificato. Transfer/publisher del nodo devono terminare con Shutdown, non diventano pin H.1 per semplice dichiarazione.

Il mutex del supervisore non è un lock Raft; le callback test sono fidate, finite e non rientranti. Open rifiuta se il lifecycle è in corso. Il test non converte esiti client unknown in fallimenti definitivi: conserva il contratto M08/M11. Le scritture usate come oracolo di conferma hanno risposta completed; non si deduce il fallimento di richieste senza risposta.

Dopo stop verificato, si controllano root e inode LOCK, si acquisiscono **tutti e tre** in ordine node-ID, si verifica l'inventario di ogni root e il recovery A completo contro la propria baseline reale. Un errore rilascia inversamente i lock già acquisiti. CURRENT.tmp anche valido, staging, ignoti, link, B non qualificata o copertura insufficiente bloccano il cleanup. Il controllo readonly storico H mantiene AuthorizedDeletes vuoto: soltanto l'adattatore separato trasferisce la capacità originale della root posseduta all'esecutore H.1.

## Gate e protocollo esecutivo

**Gate 1 PASSED senza unlink**, prima di introdurre/esercitare Gate 2: log `/tmp/quorumkv-k-gate1.log` (snapshot 4.566 s). Ripetizione ampliata `/tmp/quorumkv-k-final-gate1.log` (4.881 s), inclusa Close pendente. Creazione e scritture fixture avvengono prima del gate; preview, inventario e chiusura non cancellano dati. Le root sintetiche sono conservate per diagnosi, senza teardown ricorsivo dell'adattatore.

La preview mostra cluster fermo/locked, root target, A/B/G, nove file/directory protetti, tre candidati e condizioni da rivalidare. Restituisce una copia distaccata; il ticket temporaneamente usato dal planner viene deregistrato. Preview e Close non autorizzano unlink. Execute richiede la stessa sessione e preview integra; rivalida tutti gli storage e genera un normale ticket H.1 registrato solo allora. Nessuna nuova semantica ticket o secondo algoritmo di delete.

**Gate 2 PASSED** su sole root sintetiche, dopo Gate 1. Ordine osservato:

`unlink:G/wal → Sync:G → unlink:G/snapshot → Sync:G → rmdir:G → Sync:root`.

H.1 controlla A/B, protected set transitivo, epoch, pin/retiring, copertura completa di stato KV/sessioni/CAS, hard state, confini e suffisso raw committed/speculativo. L'adattatore controlla anche root/LOCK e inventari delle altre due root a ogni cutpoint. Si mantiene l'esclusione fino a confronto finale di ogni file protetto e recovery A di tutti i nodi più B separata del target. CURRENT resta unica autorità; B recupera il proprio checkpoint e non può sostituire A se più vecchia. Nessun commit confermato viene eliminato per scegliere B.

Risultati registrati: azioni ordinate, rimossi/conservati/incerti, primo errore, identità/file divergenti e possibilità di restart. Ripetere un'esecuzione completata nella stessa sessione restituisce il risultato cached senza I/O; un ticket fallito, preview alterata, vecchia sessione o seconda candidata non vengono ripresi.

## Matrice J: tracciabilità delle 24 righe originali

I numeri sono quelli locali del [piano J](pre-m13-offline-gc-review.md), non nuovi identificatori ufficiali. Nomi abbreviati sotto riferiti ai test `TestOffline...` nei tre file integration; la suite completa esegue anche i 20 casi `TestGCIsolatedH1Matrix` e `TestGCIsolatedQuotaVariants` senza indebolirli.

| J | Obiettivo originale / prova K effettiva | Test / evidenza ereditata |
|---|---|---|
| 1 | Nodi tutti/uno attivi: capacità rifiutata, nessuna azione | Gate1ThreeNodesStopPreviewAndThreeLocks |
| 2 | Writer WAL reale attivo e Close autorizzata solo oltre barriera; nessun lock prematuro | Gate1LockContentionMissingAndActiveWriter; Gate1PendingOwnedWriterClose; H8 errori Close |
| 3 | Ciascuno dei tre LOCK occupato/mancante; rollback acquisizioni | Gate1LockContentionMissingAndActiveWriter; storagefs OfflineExistingLockGate1 |
| 4 | Capacità nulla/estranea; identità, profilo legacy, cluster/membri divergenti, node-ID/root duplicate e root nidificate rifiutati | Gate1ConfigurationMappingRefusals; Gate1ProvenanceReferencesAndShutdownError; Gate1MetadataPublicationAndNoReserve; H13 |
| 5 | CURRENT invalido e nessun fallback/repair | Gate1MetadataPublicationAndNoReserve; H13 |
| 6 | Root singola, WAL B mancante/corrotto, nessun cleanup temporanei | Gate1MetadataPublicationAndNoReserve; Gate2MissingArchiveAndUncoveredSuffix; H3/quota |
| 7 | G con C11 non coperto o entry11 raw diversa resta conservata | Gate2MissingArchiveAndUncoveredSuffix; H4/H5 |
| 8 | File extra, link simbolici/hardlink: rifiuto senza delete ricorsivo | Gate1MetadataPublicationAndNoReserve; Gate1RejectsGenerationLinksAndTraversal; H17/H18 |
| 9 | Reader reale aperto nega capacità; solo Close verificato rimuove riferimento | Gate1ProvenanceReferencesAndShutdownError; H6/H7 ordini pin/retiring |
| 10 | CURRENT.tmp valido/invalido e shutdown incerto: rifiuto | Gate1MetadataPublicationAndNoReserve; Gate1ProvenanceReferencesAndShutdownError; H18 |
| 11 | Job esplicito singola G, ordine sei azioni, A/B e altre root invariati | Gate2ExplicitSingleCandidateAndCachedResult |
| 12 | Errore e uscita figlio dopo primo unlink; residuo snapshot/dir, A/B readonly | Gate2PartialSyncQuotaAndRestartRefusal; Gate2OwnedCrashReadonlyRecovery |
| 13 | Prima/seconda Sync G e ultima Sync root fallite: esito incerto | Gate2PartialSyncQuotaAndRestartRefusal |
| 14 | Quarantena nega nuova GC/restart; nessun marker persistente | Gate2PartialSyncQuotaAndRestartRefusal |
| 15 | Risultato cached senza I/O; fallito non ripreso, nuova sessione senza G non pianifica | Gate2ExplicitSingleCandidateAndCachedResult; Gate2PartialSyncQuotaAndRestartRefusal |
| 16 | Nuova startup F dopo validazione; scrittura confermata e stato recuperati | Gate2DistributedRestartMajorityAndCAS |
| 17 | Dopo uscita worker solo diagnosi nuova A/B, nessuna adozione/start/repair | Gate2OwnedCrashReadonlyRecovery; Gate2PartialSyncQuotaAndRestartRefusal |
| 18 | Retry CAS originali: applied true/index2 e false/index3; x cambiato; GET nuova | Gate2DistributedRestartMajorityAndCAS; Gate2LaggingFollowerLostACKAndTermChange |
| 19 | Hard state esatto per nodo durante GC; dopo restart n1 nega n3 nello stesso termine e conferma voto n2 | Gate2HardStateSpeculativeSuffixAndQuota; Gate2NoDoubleVoteAfterMaintenance |
| 20 | C10/N11 e raw11 preservati; apply solo10, x=D, client4 non applicato | Gate2HardStateSpeculativeSuffixAndQuota; commit successivo solo tramite quorum reale |
| 21 | Tutte le root confrontate con baseline completa WAL/stato/sessioni, non solo KV | Adattatore check/diagnose; Gate2DistributedRestartMajorityAndCAS |
| 22 | Due membri riavviati eleggono leader prima di avviare il terzo | Gate2DistributedRestartMajorityAndCAS |
| 23 | Terzo follower inizialmente vuoto, post-GC InstallSnapshot, ACK perso, vecchio leader fermato, termine nuovo, payload snapshot byte-identico (hash/sessioni), indici e AppendEntries/dedup convergenti | Gate2LaggingFollowerLostACKAndTermChange; regressioni F/G |
| 24 | Traversal/preview alterata/root/gen/link/LOCK sostituiti: rifiuto; marker esterno byte/inode invariati | Gate1RevalidationRootReplacementAndFaultRelease; Gate1RejectsGenerationLinksAndTraversal; Gate2ExternalMarkerAndReplacedLOCK; H16/H17 |

Quote piccole: limite simulato a inventario reale + ControlReserve −1/0/+1, rifiuto per un byte oltre cap, successo al confine, preservazione B mancante, errori unlink/Sync e contabilità del residuo. Il cap fisico resta 32 MiB/nodo; nessun riempimento SSD o sacrificio del protected set. L'aggregato delle tre root resta un insieme limitato di fixture, non una misura RSS/CPU o una prova di ammissione runtime.

## Errori, recovery e limiti

Fault deterministici coprono shutdown, lock prima/dopo acquisizione, preflight/letture metadati mediante corruzione fixture, CURRENT, inventario, revalidation, preparazione piano, ingresso execute, unlink prima/dopo effetto, tutte le directory Sync, validazione finale e rilascio. Al primo errore operativo la sessione mantiene errore/quarantena e nega restart. Un errore di rilascio non impedisce di chiudere gli altri descriptor. Nessuna seconda G, rollback B o ripresa automatica.

Un solo figlio per prova crash, deadline 8 s inclusa attesa/join: il figlio crea e possiede il cluster, ferma tutti i nodi, acquisisce i tre LOCK, scrive il proprio manifesto diagnostico al padre e termina con exit73 dopo G/wal unlink. Il padre verifica soltanto file protetti e replay/PrepareCompaction A/B; non ricostruisce capacità esecutive dal manifesto. Nessun crash OS o simulazione fisica di alimentazione. I piccoli scenari condividono deadline 10 s per caso; niente test paralleli nel nuovo harness, dataset piccoli e pochi comandi.

Dopo successo, startup esplicita C/F esistente. Prima/dopo GC vengono confrontati termini, voti, C/N/base, sequence, tutte le entry raw e immagine canonica KV/sessioni. Nei casi con elezione successiva, la entry11 speculativa può legittimamente diventare committed: non si richiede un riavvolgimento ai valori iniziali. Le nuove GET occupano il proprio slot e i retry CAS conservano i risultati originali anche quando rivalutarli sul KV corrente darebbe risposta diversa.

Dopo perdita del supervisore non esiste un fence startup globale persistente. Un altro programma potrebbe aprire manualmente una root dopo rilascio kernel dei lock: K **non** dimostra che ciò sia universalmente impedito. Provenienza e censimento completo sono validi soltanto nel test cooperativo controllato; non proteggono da attori sconosciuti dello stesso utente. Nessuna garanzia di delete concorrente a Raft attivo, operational CLI o durabilità power loss.

Problemi corretti durante K: Close della sessione inizialmente perdeva l'errore GC se la diagnosi riusciva; ora restituisce anche l'errore originale e lascia restart negato. Rafforzati apertura descriptor del reader, rilascio parziale dei tre flock, copie difensive preview/risultati e rifiuto immediato durante lifecycle pendente. Errori iniziali nelle richieste test (schema/kind/outcome HTTP) corretti sul contratto esistente, senza cambiare il protocollo.

## Verifiche riproducibili

Ambiente: MacBook indicato dal responsabile, M5/32 GB; sistema osservato Darwin arm64, macOS 27.2.1, Go 1.27.4, APFS. Budget aggiuntivo **0 €**; nessuna dipendenza esterna nuova, cloud, VM, Docker, GPU, benchmark intensivo o hardware aggiuntivo.

Comandi con `GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2` e pacchetti seriali:

- `gofmt` su tutti i file Go aggiunti/modificati; `git diff --check`.
- `go vet -p=1 ./...`.
- `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`.
- `go test -p=1 ./internal/storagefs ./internal/snapshot -run '^TestOffline.*Gate1|^TestOfflineGate1' -count=1 -timeout=90s -v`: Gate 1 PASS prima di Gate 2, poi ripetuto ampliato.
- `go test -p=1 ./... -count=1 -timeout=180s`: regressioni M01–M12/M13 A–I, H.1 venti casi/quote e K.
- `go test -race -p=1 ./internal/storagefs ./internal/snapshot -run '^TestOffline|^TestGCIsolated(H1Matrix|QuotaVariants)$' -count=1 -timeout=180s -v` e race aggiuntiva `^TestOfflineGate1ConfigurationMappingRefusals$`.
- `python3 docs/fixtures/verify_canonical_v1.py`; controllo link locali, 24 righe per lingua, prefissi ADR H.1/I byte-identici rispetto a HEAD e dipendenze tramite `go list -m all`.

**Esiti finali: tutti PASS.** Regressione completa: 18 pacchetti testati, uno senza test e comando principale senza test; snapshot 32.788 s, node 30.764 s. Race mirata: snapshot 38.841 s, nessuna segnalazione; race configurazioni aggiunta 1.907 s. H.1: tutte le righe 01–20 e le tre varianti quota PASS. Matrice J: tutte le 24 righe mappate alle prove nuove/ereditate sopra, nessuna riga dichiarata eseguita dal solo design. Vet, build ARM64, gofmt e diff check PASS. Checker canonico: sei comandi/digest, sei risultati, due frame WAL, due snapshot, due manifest, lunghezza CAS massima e mutazioni selezionate PASS; le sue 18 aspettative recovery/sei JSON invalidi sono specifiche, non test d'implementazione: questi ultimi sono coperti separatamente dai test Go. Collegamenti e coerenza bilingue PASS; nessuna nuova dipendenza (`go list -m all` mostra solo il modulo). I log locali precedenti K sono in `/tmp/quorumkv-k-*.log`; non fanno parte dei dati utente. Una prima regressione ha rilevato un errore di compilazione perché veniva aggiunto un import mentre era già in corso il build: esecuzione scartata e ripetuta sui sorgenti fermi, senza attribuirle un PASS.

## Gate ufficiali e attività residue

| Gate | Evidenze ereditate A–J | Contributo K / stato complessivo |
|---|---|---|
| C-01 / OQ-05 | Contratto canonico, profilo v2 e codec già verificati | Nessun formato nuovo; conformità esistente CONFIRMED |
| C-02 / OQ-01 | Primitive locali macOS/LOCK/Sync/rename e pubblicazione/recovery A–G; delete isolato H; osservazione I/J | Tre LOCK esistenti e cleanup/recovery offline con errori/barriere/processo verificati; complessivo CONDITIONALLY READY, nessuna estensione a OS/power loss |
| C-03 | Ownership/apply/sessioni, capture/handoff A–G, pin isolati H, osservazione I e lifecycle proposto J | Ownership e shutdown controllati, dedup/suffisso/voto/replica dopo manutenzione; complessivo CONDITIONALLY READY, riferimenti GC runtime non implementati |
| T-015 / FR-015 / AC-015 | Requisito esatto: «Installare snapshot a follower molto arretrato con retry chunk e cambio termine.» Oracolo: hash immagine, sessioni e indici finali. A–E codec/capture/restore/ricezione, F/G RPC/switch/failover, H pin, I osservazione, J piano | K aggiunge catch-up dopo cleanup, ACK perso, cambio leader/termine e CAS/GET; completo OPEN per accettazione install/fault combinata e percorso operativo complessivo ancora dovuti |
| T-016 / FR-016 / AC-016 | Requisito esatto: «Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» Oracolo: CURRENT e generazione recuperata per caso. A–G pubblicazione/recovery e H cutpoint isolati, I/J rilevazione/protocollo | K aggiunge cleanup sotto lifecycle cluster, errori unlink/Sync, crash figlio e diagnosi A/B; completo OPEN: intero ciclo originario compaction a soglia/pubblicazione/cleanup e accettazione operativa non sostituiti dalla GC offline |
| T-026 / NFR-006 / AC-026 | Requisito esatto: «Raggiungere quota dataset, code e disco simulato senza carico massivo.» Oracolo: errori, RSS, CPU e spazio massimo. A–H cap/riserve isolati, I osservazione limitata, J piano | K aggiunge quota inventario e conservazione sotto errore/residuo; completo OPEN: quote dataset/code/runtime combinate e report risorse; parte RAM/CPU AC-026 resta M15 secondo roadmap |

Le liste storiche I di prove GC live mancanti non diventano nuovi obblighi normativi: J chiarisce che nessun criterio cleanup individuato impone cancellazione concorrente. Il cleanup K aggiunge il contributo offline autorizzato, senza cambiare il testo originale dei requisiti.

**Stato Fase K: CONTROLLED OFFLINE GC INTEGRATION COMPLETED. M13: PARTIALLY COMPLETED.** C-01 confermato; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi OPEN; GC runtime non attivata; M14 NOT STARTED. Successivi incarichi possono completare le evidenze originali ancora aperte o proporre un lifecycle operativo: nessuna autorizzazione a root reali, CLI, trigger, fence persistenti o esecuzione runtime è dedotta da K. Repository con modifiche locali, nessun commit Git.
