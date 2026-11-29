# M13 H.3 — Garbage collection isolata

[Indice](README.md) · [English](../en/milestone-m13-gc-isolated.md)

**29 novembre 2026 — ISOLATED GC PHASE COMPLETED. M13 PARTIALLY COMPLETED; GC runtime BLOCKED; M14 NOT STARTED.** Revisione iniziale pulita `39d04fb`. Il responsabile nell’incarico H.3 approva esplicitamente tutte le otto decisioni H.1 e autorizza separatamente i due gate implementativi su dati sintetici. Nessuna divergenza sostanziale rispetto agli emendamenti approvati rilevata. Nessun commit Git.

## Registro approvazioni e autorità

Il [pacchetto H.1](pre-m13-gc-policy-review.md) resta proposta storica. Solo gli emendamenti H.1 di [ADR-005](adr/ADR-005-persistence-strategy.md) e [ADR-010](adr/ADR-010-session-profile.md) sono ora **ACCEPTED**, su approvazione esplicita H.3 del responsabile. Decisioni/storia ADR precedenti, semantica M11, codifiche canoniche e fixture v2 invariate. Approvare il design non abilita GC runtime né certifica deletion safety oltre il perimetro isolato provato.

| Decisione H.1 | Disposizione responsabile in H.3 | Contratto applicato |
|---|---|---|
| Retention | APPROVE | A autorevole, B precedente autonoma coerente, dipendenze protette; senza B nessun cleanup, anche temporanei. |
| Recuperabilità/copertura | APPROVE | Predicato H.1 completo: KV, sessioni/risultati, confini, suffisso committed/speculativo, termine/voto correnti. |
| Pin | APPROVE | Handle reali acquisiti prima apertura/uso; rilascio dopo lavoro reale/chiusura verificata, non timeout. |
| Writer WAL | APPROVE | Writer attivo/pendente/incerto blocca; Sync/Close verificati prima retirement. |
| Rivalidazione | APPROVE | Capacità sessione registrata, identità/epoch aggiornate, lease root esclusivo, retiring atomico rispetto pin. |
| Cleanup parziale | APPROVE | Stop/quarantena al primo errore; conserva residui; nessun journal, rollback o ripresa automatica. |
| File sconosciuti | APPROVE | Conservare e bloccare, inclusi CURRENT.tmp, metadati extra e pubblicazioni incomplete. |
| Futuro runtime | APPROVE | Design/attivazione futuri separati; nessuna modifica service, CLI, bootstrap, HTTP o trigger automatici. |

Rivisti [C-02/C-03](architecture-review.md) originali, [contratto piattaforma](macos-storage-contract.md), [recovery](storage-and-recovery.md), [T-015/T-016/T-026](testing-strategy.md), [criteri](acceptance-criteria.md) ed entrambe le roadmap senza indebolirli. Nessun identificatore ufficiale ADR/test/requisito nuovo.

## Architettura e confine esatto autorizzazione

API storica InspectGC/RevalidateGC resta readonly con AuthorizedDeletes sempre vuoto; i suoi blocker legacy descrivono ancora l’assenza di autorità esecutiva. Coordinatore separato **privato al package** in internal/snapshot/gc_isolated.go crea esso stesso una sandbox temporanea privata nuova, esegue builder fidato sincrono di fixture sintetiche, poi possiede LOCK stabile e descriptor root. Nessun costruttore esportato che accetti directory utente/progetto esistente né chiamante node/service ordinario. Test restart trasferiscono solo sandbox creata dal parent del run a un figlio posseduto; accesso storage parent attende uscita figlio.

Coordinatore inventaria ogni figlio root/generazione. Schema reale generazione esattamente snapshot + wal; nessun manifest per-generazione implicitamente presunto assente o eliminato. Manifest/metadati aggiuntivi, CURRENT.tmp, directory/file ignoti, oggetti incompleti/corrotti o identità insicure bloccano ammissione. Supportati massimo tre generazioni e una candidata. APFS e stesso device verificati; permessi, tipo regolare, link count, device/inode, dimensione, modifica e fingerprint contenuto validati. Identità/config v2 e CURRENT autorevole devono corrispondere prima eleggibilità.

A recupera proprio checkpoint, mai speculative. B è massimo ordinale numerico inferiore ad A fra generazioni già provate complete, chiuse, autonome e coerentemente coperte. È archivio al proprio checkpoint, **non fallback runtime**. CURRENT invalido fallisce chiuso; nessuna selezione altra generazione o regressione commit confermati/termine/voto locali. Predicato copertura H.1 implementato con confronto esatto indice/termine/entry raw del suffisso e replay/cattura committed reali al confine snapshot A; uguaglianza intera immagine canonica include KV, byte logici, client/sequence/digest/kind e risultati CAS originali riusciti/falliti. Overlap mancante, metadati nuovi/discordi o speculative non coperte conservano generazione.

Chiusura protetta comprende CURRENT/IDENTITY/LOCK, A/B e coppia snapshot/WAL intera, hard state/checkpoint/speculative, riferimenti reali reader/recovery/transfer/writer/pubblicazione e oggetti incerti. Ticket valido identifica solo G fuori chiusura. A/B conservate ricevono handle recovery reali per tutta esecuzione. Capacità puntatore registrata più sigillo privato impediscono ticket alterati/copiati/di altra sessione; sigillo non è unica autorizzazione. Inventario attuale, proprietà e riferimenti reali ricontrollati.

## Gate 1 — verificato prima di qualsiasi unlink GC

Gate 1 eseguito e superato **prima che esistesse il file esecutore o venisse invocata cancellazione GC**. Creazione/pubblicazione fixture e fsync directory verificato consentiti; teardown fixture Gate 1 deliberatamente senza unlink. Rieseguito dopo affinamenti safety, sempre separatamente da Gate 2. Superati copertura policy e confronti negativi stato/termine/voto/speculative completi, inventario esatto, B mancante, metadati ignoti/CURRENT.tmp, schedule acquire pin/retiring, Sync writer pendente, Close incerta, contesa LOCK, epoch mutazioni, sostituzione root/generazione, hardlink/symlink/traversal e capacità fsync directory.

Ordine lock: LOCK stabile root → lease ammissione/mutazioni root → mutex breve registro → handle generazione/file. Acquire pin inserisce riferimento reale prima apertura; retiring e acquire condividono mutex. Pin target rifiutati durante eliminazione. Reader generazioni conservate possono proseguire; writer/pubblicazioni ovunque causano rifiuto e non entrano durante ammissione mutazioni. Mutazioni namespace usano ammissione root e invalidano epoch; shutdown non può liberare LOCK con handle pendenti. Nessun mutex service/core/applier sull’I/O eliminazione.

Lifetime handle cooperativa: driver trasferimento conserva descriptor durante risposta persa/retry e fa join prima Close. Cancellazione da sola non rilascia. Riferimento writer permane durante Sync/Close pendenti; errore verificato mette quarantena e conserva protezione. Nessuna integrazione writer WAL live o lease durevole multiprocesso dichiarata. Drain/switch writer runtime ordinario conservato e coperto regressioni A–G esistenti; owner attivo impedisce acquisizione LOCK sessione isolata.

Confinamento combina operazioni relative ai descriptor su nomi letterali, verifiche no-follow/private/link/identità, sandbox creata dal coordinatore, lease root e **namespace cooperativo**. os.Root da solo o prefisso pathname insufficienti. Test rifiutano identità root/generazione cambiate e mutazioni iniettate immediatamente prima unlink; richieste mutazione root serializzano dietro ammissione. Attori same-UID ostili non tracciati o mount arbitrari restano non supportati, non magicamente esclusi da stat. Partecipante/capacità ignota o non supportata richiede rifiuto, non alternativa più debole.

## Gate 2 — cleanup sintetico e comportamento terminale verificati

Solo dopo Gate 1 superato, internal/snapshot/gc_execute_isolated.go introduce esecutore privato. Ammette un piano registrato, marca G retiring atomicamente, acquisisce protezioni A/B e tiene esclusione root fino completamento/quarantena. Prima di ogni cancellazione confronta inventario/autorità/identità esatti con stato atteso; dopo rimozioni proprie verificate ammesse solo variazioni path corrispondenti e dimensione/mtime directory. Metadati ignoti impediscono rimozione directory.

Ordine verificato: unlink G/wal → fsync descriptor G → rivalidazione → unlink G/snapshot → fsync descriptor G → rivalidazione directory esatta vuota e identità → rimozione G relativa a root vincolata → fsync root. Descriptor rilevanti chiusi verificando errori. CURRENT/IDENTITY/LOCK e A/B mai modificati. Risultato terminale restituito registra azioni, rimozioni note, inventario residuo osservato ed effetti incerti; nessuna dichiarazione spazio SSD fisico liberato.

Primo errore/cancellazione/incertezza ferma ulteriori delete, mette G in quarantena e rende inutilizzabile ammissione successiva. Errori unlink possono seguire effetto reale: segnalati incerti senza retry cieco. Barriera namespace fallita non riporta CURRENT indietro. Duplicato ticket completato nella stessa sessione restituisce risultato storico cached senza I/O; fallimento non ripreso. Close/restart invalidano tutti ticket. Residui parziali/ignoti bloccano pianificazione nuova; nessun cleanup startup o journal persistente aggiunto. Se interruzione lascia generazione originale interamente intatta, nuova prova richiesta separatamente può essere valida; aprire sessione non prosegue mai automaticamente lavoro vecchio. Distinzione corregge aspettativa iniziale test troppo restrittiva.

## Matrice H.1 eseguita ed evidenze recovery

Storia sintetica esatta gcHistory/gcCaptures: G=gen-1 base 0, B=gen-2 base 4, A=gen-3 base 10; C=10, N=11, hard state termine 4/voto n2. Indice 11 speculativo. Storia committed include CAS riuscito a 2 e fallito a 3 in sessioni distinte (entrambi risultati originali restano cached), read/noop, delete, PUT successivo, retry duplicato/stale. Registra fixture esatta dove H.1 lasciava byte futuri all’implementazione; predicato approvato invariato. Nessuna quarta generazione completa creata.

| Caso H.1 | Evidenza isolata reale | Esito |
|---|---|---|
| 1 corrente | Target A alterato rifiutato; inventario invariato | PASS |
| 2 precedente valida | Rimossa solo G; A/B complete conservate | PASS |
| 3 precedente invalida/assente | WAL B mancante, una/due generazioni, temporanei e metadati extra rifiutati | PASS |
| 4 WAL necessario | Checkpoint committed G oltre A rifiutato senza mutazioni | PASS |
| 5 WAL speculativo | Entry raw non committed divergente rifiutata; mai applicata per confronto | PASS |
| 6 pin InstallSnapshot | Descriptor sorgente reale sopravvive GC negata, risposta persa e retry/join worker finito | PASS |
| 7 pin contro retiring | Prima pin rifiuta GC; prima retiring rifiuta pin target; mutazione root attende | PASS |
| 8 writer | Descriptor WAL reale, Sync pendente, Close incerta e contesa LOCK rifiutano | PASS |
| 9 autorità cambiata | CURRENT cambiato valido più epoch mutazione invalida ticket vecchio | PASS |
| 10 cleanup interrotto | Stop prima unlink e dopo ogni stage unlink/Sync/rmdir | PASS |
| 11 errori unlink | EACCES/EIO/ENOENT prima/dopo effetto syscall reale; nessuna prosecuzione cieca | PASS |
| 12 errori barriera directory | Iniettato fallimento di entrambe barriere G e barriera root finale | PASS |
| 13 autorità invalida | CURRENT/IDENTITY corrotti e identità sorgenti cambiate conservano evidenze | PASS |
| 14 recovery nuova | A recuperata due volte, B verificata separatamente con righe/risultati e hard state/suffisso completi | PASS |
| 15 retry/read | Nuovi tentativi committed restituiscono CAS fallito indice 3, riuscito indice 2, PUT indice 6; read nuova al proprio indice 14 | PASS |
| 16 traversal | Target assoluti/relativi alterati rifiutati; marker sintetico esterno separato invariato | PASS |
| 17 link/sostituzione | Symlink/hardlink/sostituzione root/generazione rifiutati; passano test extra mutazione pre-unlink | PASS |
| 18 oggetti ignoti | File opachi, metadati generazione extra e CURRENT.tmp bloccano cleanup | PASS |
| 19 ripetizione | Successo stessa sessione cached senza I/O; assenza nuova e ticket falliti rifiutati | PASS |
| 20 crash processo/restart | Un figlio joined per cut, prima unlink e fra unlink/barriere/stage; nuova recovery A, B separata, nessun cleanup automatico | PASS |

Test confrontano righe logiche complete e metadati risultati originali con oracolo applicazione diretta prefisso intero, non solo KV coincidenti. Separatamente verificano termine/voto, base snapshot, C/N, suffisso raw speculativo originale e recovery ripetuto. Anche reader autorevole ordinario invariato riesce con G vecchia rimossa parzialmente. Prosecuzione retry esplicitamente committed sintetica dopo Close GC, non prova di quorum nuovo o safety replica GC live.

Varianti quota casi 3/10/12 conteggiano tutti byte vecchi/correnti/control, byte staging/aggiuntivi simulati e riserva controllo invariata. Confine esatto passa; un byte oltre rifiuta senza rimuovere protetti. Casi 10/12 verificano separatamente conservazione residui e rifiuto successivo dopo cleanup parziale. Nessun riempimento SSD; nessuna accettazione RSS/CPU/picco fisico misurato. Context test condividono deadline <=10 s per caso; massimo un figlio posseduto alla volta, <=8 s incluso join. Nessun server Raft nella sandbox GC. Regressioni complete preesistenti usano proprie root runtime temporanee separate.

## Esiti verifiche e correzioni

| Verifica realmente eseguita | Esito |
|---|---|
| gofmt, poi gofmt -l vuoto | PASS |
| go vet ./... | PASS |
| GOOS=darwin GOARCH=arm64 go build ./... | PASS |
| Gate 1: TestGCIsolatedGate1, comando separato prima Gate 2 | PASS, finale 1,413 s |
| Gate 2: H1Matrix, QuotaVariants, MutationAtUnlinkAndCancellation | PASS, 5,433 s |
| go test ./... -count=1 -timeout=180s | PASS, regressioni M01–M12 e M13 A–G, incluse fixture canoniche |
| go test -race ./internal/snapshot -run ^TestGCIsolated -count=1 -timeout=120s | PASS, 20,728 s, nessun race segnalato |
| Controllo Markdown/link/tabelle/esempi bilingui | PASS: 156 file, 77 coppie, 2.417 link relativi, 164 tabelle, 47 esempi tecnici; zero errori |
| git diff --check; diff fixture/dipendenze/roadmap/criteri | PASS; artefatti protetti invariati |

Ambiente reale: macOS 27.2.1 (26B131), Go 1.27.4 darwin/arm64; ogni sandbox verifica APFS locale. Comandi con GOCACHE=/tmp/quorumkv-go-cache per cache build nell’area temporanea autorizzata. Gate 1/2 e race senza rete. Log run in /tmp/quorumkv-h3-gate1-final.log, /tmp/quorumkv-h3-gate2-final.log, /tmp/quorumkv-h3-race-final.log e /tmp/quorumkv-h3-regressions-final.log; evidenze locali sessione, non fixture committate o artefatti CI permanenti.


Prime regressioni complete non potevano aprire loopback nell’ambiente di esecuzione limitato; stessa suite richiesta rieseguita con permesso rete locale e superata. Nessuna correzione prodotto dedotta dall’errore ambientale. Corretta costruzione test con byte CURRENT canonici, risultati CAS riuscito/fallito conservati in sessioni distinte, distinta interruzione pre-unlink intatta da residuo parziale persistente, rafforzate deadline condivise per caso e lifetime handle A/B reali. Comportamento produzione ordinaria non cambiato; commento vecchio planner chiarisce confine storico non autorizzante.

Tutte root test nuove sintetiche, private, temporanee e create dal coordinatore; Gate 1 e residui errore restano evidenza, senza processi in background. Nessuna directory storage reale utente/progetto aperta per GC. Nessuna percentuale copertura misurata. Nessuno stress, crash sistema, reboot, prova power loss, cloud, Docker/VM o servizio a pagamento. Budget aggiuntivo **0 €** sul Mac M5/32 GB esistente.

## Gate, limiti e stato finale

| Gate/obiettivo | Evidenze H.3 e requisito residuo | Stato corrente |
|---|---|---|
| C-01/OQ-05 | Fixture canoniche v2/QSN1/CURRENT esistenti superate, nessuna codifica cambiata | Conformità esistente confermata |
| C-02/OQ-01 | Aggiunte prove isolate unlink/fsync directory/identità/recovery processo parziale; nessuna garanzia OS/power loss | Sottoinsieme isolato VERIFIED; complessivo CONDITIONALLY READY |
| C-03 | Riferimenti reali isolati, retiring, lifetime owner, recovery dedup/stato completo verificati; integrazione lifecycle live assente | Complessivo CONDITIONALLY READY |
| T-015/FR-015/AC-015 | Aggiunti pin/retry sorgente e prosecuzione isolata; comportamento combinato RPC arretrato/cambio termine dopo eliminazione runtime reale da provare | Completo OPEN |
| T-016/FR-016/AC-016 | Ora verificati cutpoint/errori/restart processo cleanup isolati oltre prove pubblicazione precedenti; integrazione cleanup runtime completa assente | Completo OPEN |
| T-026/NFR-006/AC-026 | Aggiunti piccoli casi quota/rifiuto/residui simulati; report runtime RSS/CPU/picco resta dovuto | Completo OPEN |

**ISOLATED GC PHASE COMPLETED.** Entrambi gate implementativi superati. Pianificazione readonly H più esecuzione isolata H.3 verificate entro questo confine; esecuzione runtime ancora BLOCKED. M13 resta PARTIALLY COMPLETED; M14 NOT STARTED. Runtime futuro richiede nuovo design/incarico su proprietà service, integrazione transfer/reader/writer, mutazioni/epoch/fencing, quota/latenza e test accettazione originali combinati; nessun flag abilitazione o trigger fornito qui. Nessun cleanup automatico, modifica bootstrap/API, formato persistente, migrazione v1, eliminazione dati reali o commit Git.
