# M13 Fase G — Switch live controllato non distruttivo

[Indice](README.md) · [English](../en/milestone-m13-live-switch.md)

**29 novembre 2026 — CONTROLLED LIVE SWITCH PHASE COMPLETED. M13 complessiva: PARTIALLY COMPLETED. M14 NOT STARTED.** Revisione iniziale pulita `b9b1008`, con Fase F già registrata dal proprietario. Nessun commit eseguito in questo incarico.

## Scope ufficiale, revisione F e autorizzazione

La [roadmap](implementation-roadmap.md), letta nelle due lingue, assegna a M13 generazioni snapshot atomiche, installazione e compaction con sottoinsiemi T-015/T-016/T-026. M14 mantiene gate checker generale indipendente/proprietà. Rivisti entrambi i [pre-M13](pre-m13-review.md), Fasi [A](milestone-m13-preliminary.md), [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [E](milestone-m13-installsnapshot-preliminary.md), [F](milestone-m13-installsnapshot-runtime.md), ADR-005/ADR-010, v2/wire canonici, filesystem/CURRENT, applier, WAL, Raft/sessioni e contratti M12.

F fornisce prove RPC controllate reali, persistenza termini, handoff accoppiato, replica e restart processo; lascia eliminazione/compaction live non attivate. Il contratto pre-M13 approvato definisce già copia separata a S, barriera I/O finale distinta, hard state/suffisso locali finali, mappe live invariate e token generazione. Nessun formato o decisione fondamentale nuovi. Questo incarico autorizza la verifica di quello switch non distruttivo dopo prove isolate. **Decisione precedente al codice: implementazione controllata su directory temporanee consentita**, prima barriere/fault locali, poi tre nodi. Nessuna chiusura implicita gate. In ingresso C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/T-016/T-026 completi aperti.

## Componenti, file e attivazione effettiva

Nuovi sorgenti: `internal/raft/live_switch.go`, `internal/snapshot/live.go`. Modificati `internal/raft/service.go`, `application.go`, `snapshot_runtime.go`, `internal/snapshot/memory.go`, `internal/wal/snapshot_source.go`, `internal/node/node.go`; commenti in `internal/snapshot/persistence.go`, `internal/wal/snapshot_transition.go`. Nuovi test: `internal/raft/live_switch_test.go`, `internal/snapshot/live_test.go`, `internal/node/m13_live_switch_test.go`; esteso helper figlio esistente `internal/node/m13_process_test.go`. Publisher B, codec/replay WAL, semantica M01/M02, fixture protocollo, HTTP/config/CLI pubblici e dipendenze invariati.

Attivazione richiede **node.StartAPIWithLiveSwitchForTesting(v2)** e richiesta esplicita **SwitchGenerationForTesting(ctx)**. Nuove opzioni service richiedono directory configurata, directory posseduta dallo storage e root test esplicita risolte allo stesso discendente di una root temporanea consentita. Symlink risolti prima del controllo; rifiutati root temporanea stessa, workspace/root utente, assenza capacità recovery/install/profilo o observer senza attivazione G. Nessun bootstrap implicito, migrazione, endpoint HTTP pubblico, trigger periodico o soglia automatica. StartAPI, avvio InstallSnapshot solo F e recovery solo C non abilitano G. Supportato storage v2 WAL-only con snapshot vuoto/base zero; legacy v1 non reinterpretato.

Uno slot richiesta, una preparazione separata e un buffer risultato limitano ammissione. Observer di test fidato e finito può bloccare stage nominati soltanto in questa modalità controllata; non è fault switch di produzione. Tutte le vecchie generazioni, WAL sorgenti, snapshot e staging/control falliti conservati. CURRENT resta unico manifest, sostituito atomicamente dal protocollo approvato esistente; IDENTITY invariato e nessun terzo manifest per generazione o formato archivio manifest inventato.

## Barriera di cattura e preparazione concorrente

Owner service parcheggia lo STESSO worker M02 e consuma ogni completamento reale già accettato, provando **A=ScheduledApplyIndex=cursore worker=S**, con S<=C e termine[S] reale. Commit da solo non è cursore capture. Cattura copia insieme KV e sessioni complete dentro quel worker parcheggiato, inclusi client/sequence/fingerprint/kind/risultati CAS originali. Un wrapper diagnostico trasparente e ristretto espone la stessa snapshot Machine solo nell'ispezione fidata parcheggiata; non crea secondo worker o owner mappe.

Barriera rilasciata prima della codifica. Una preparazione background finita opera soltanto su righe separate, codifica canonicamente e decodifica il proprio risultato. Service riprende normali eventi append/replica/commit/apply/voto/timer durante preparazione. Test trattengono capture.released ed eseguono PUT, DELETE, CAS riuscito, retry CAS deduplicato e GET nel log, avanzando C/A/N oltre S. Nessun file pubblicato copiando WAL in un istante arbitrario.

Epoch del dominio macchina Fase A resta 1 per una Machine nuova/ripristinata. Separatamente si ricorda/controlla applyEpoch logica core prima della barriera finale. F incrementa epoch perché sostituisce macchina; G **no**, perché conserva macchina live. InstallSnapshot entrante e G mutuamente esclusivi: G rifiutato con ricezione staged, effetti snapshot rifiutati mentre G attivo, dopo aver comunque elaborato effetti termini M05 reali validi. Lavoro parziale/obsoleto non sostituisce una macchina nuova sotto cattura vecchia.

## Barriera WAL finale, suffisso e hard state

Prima di pubblicare owner ricontrolla cancellazione/lifecycle/failure, assenza effetto persistente pendente, confine/termine correnti, progresso applicato reale ed epoch ricordata. Cambio termine/ruolo durante preparazione non invalida da solo cattura committed: deve essere pubblicato termine/voto locale finale, non quello della cattura.

Service seriale ha completato ogni effetto sincrono precedente. Sospende elaborazione nuovi eventi persistenti; Store.TransitionSnapshot acquisisce WAL.mu su clone State finale, pubblicazione e adozione writer conservando STESSO LOCK stabile. Barriera storage finale distinta dalla cattura. Congela termine, voto, C,N aggiornati e tutte le entry canoniche. Richieste in coda non già confermate come persistite scriveranno poi sul writer nuovo. Worker live esistente può completare entry accettate durante I/O file: tutte conservate oltre S, completamenti consumati dopo.

generationWAL B valida termine[S] e costruisce esattamente base S/termS, sequence iniziale 1 con hard state locale **corrente**/commit S, tutte le transazioni S+1..N e checkpoint finale C. S+1..C resta replay committed; C+1..N disponibile e speculativo. Indici/termini logici invariati, generazione/sequence fisiche possono cambiare. Prova locale principale cattura S=3, poi A=C=8,N=9 e termine/voto 6/n3 prima di pubblicare, conservando ogni byte suffisso e righe CAS riuscite/fallite originali. Altra elezione core reale durante preparazione passa follower→candidate→leader e committa noop nuovo termine prima dello switch; leadership/hard state/cursori aggiornati sopravvivono.

## Stati di pubblicazione, adozione live e ordine lock

Stati distinti: cattura separata → candidato codificato/validato → generazione sincronizzata → selezione CURRENT → adozione writer/core, con vecchia generazione conservata. PublishCaptured presta LOCK e rilegge sorgente selezionata senza repair WAL, verificando sequence/base/hard state/C/N finali. Invoca **solo protocollo B esistente**: riserva picco; gen-N.tmp nuovo; scritture complete snapshot/WAL, Sync, Close e rilettura; fsync staging; rename generazione/fsync root; scrittura/Sync/Close/rilettura CURRENT.tmp canonico; rename CURRENT/fsync root. gen-N contiene ancora solo snapshot e wal. Nessun writer/formato alternativo o fallback alla generazione massima.

Dopo pubblicazione Store adotta descriptor/stato/token selezionati e verifica Close vecchio writer. Owner verifica immagine/base/byte equivalenti all'hash reali, C,N e hard state locale. Aggiorna poi solo base/lookup suffisso core e generazione/sequence. **Ruolo, termine/voto, progresso replica provato, LastApplied, ScheduledApplyIndex, applyEpoch, worker/mappe live e waiter risultati restano intatti.** Mai restore mappe a S o replay del prefisso. Scritture/read/fence ordinari successivi usano writer nuovo con requisiti quorum/apply invariati.

Ordine lock: owner service seriale → Park/ispezione/Release applier limitati (solo cattura), poi owner seriale → WAL.mu/LOCK stabile → publisher unico prestato. Nessun mutex Raft/mappe/globale durante codifica, attese o chiamate filesystem; nessuna finestra rilascio/riacquisizione ownership. Pubblicazione sospende avanzamento eventi sull'adattatore I/O seriale esistente, senza pretendere scritture concorrenti su entrambi i file. Syscall possono bloccarsi: nessuna garanzia universale di latenza limitata/I/O cancellabile. Nessun busy waiting.

Prima rename CURRENT selezione vecchia autorevole; dopo CURRENT effettivamente sopravvissuto seleziona nuova. Sync/Close/rename/riapertura/adozione falliti rendono inutilizzabile/arrestano partecipazione, conservano evidenze e non restituiscono successo; nessun rollback memoria o servizio stato vecchio dopo pubblicazione incerta. Errori pre-barriera/cattura/preparazione/cancellazione lasciano vecchia selezione e possono rientrare in sicurezza. Pubblicazione accettata completa o fallisce anche se chiamante/shutdown smettono di attendere. Shutdown attende preparazione finita, rete e apply/I/O accettati prima di rilasciare proprietà; deadline segnala attesa incompleta. Recovery C ancora completo prima dei listener.

## Trasferimenti, lettori e sicurezza replica

Lettori metadati esistenti ricevono copie State/immagine separate e immutabili oppure serializzano dietro WAL.mu. Switch live invalida correlazione active AppendEntries ordinari vecchi; risposte tardive con termine superiore passano ancora da persistenza M05, ma append obsoleta non prova progresso nuovo. Match già provato conservato; mai avanzato perché snapshot locale esiste. nextIndex<=base nuova richiede InstallSnapshot reale.

Flight snapshot già iniziato mantiene immagine/ID/generazione sorgente **originali** immutabili. G autorizza esplicitamente quello stesso flight rispetto alla nuova generazione attiva senza cambiarne contenuto. Restano termine e correlazione RPC esatta; un cambio generazione estraneo non riceve autorizzazione. Vecchio ACK finale prova solo vecchio confine; obsolete/resume richiede ancora append verificata prima di match. Se vecchio trasferimento finisce prima della nuova base, quello successivo necessario usa generazione nuova pubblicata, poi replica ordinaria suffisso. File vecchi disponibili fisicamente sempre; nessun refcount GC implementato.

Test pin a tre nodi trattiene/scarta vecchia risposta installata, porta leader a confine successivo, verifica file occupato byte identico e nessun match remoto prematuro, rilascia flight vecchio e osserva installazione immagine nuova necessaria e convergenza. Evidenza limitata di switch/replica, **non sicurezza eliminazione**.

## Test, equivalenza recovery e fault

Quattordici nuove funzioni principali, incluso helper figlio crash: sette Raft, tre snapshot e quattro node, con tabelle finite. Canali/eventi espliciti stabiliscono ordine; polling ticker con deadline non è unica sincronizzazione. Storie sintetiche minime, massimo tre nodi ordinari oppure un figlio isolato alla volta.

| Gruppo test | Evidenza osservata |
|---|---|
| Cattura/preparazione | S realmente applicato, successivi PUT/DELETE/CAS/read/retry e append/commit/apply WAL, termine/voto aggiornati; stesso worker/oggetto app/cursori/epoch dopo switch. |
| Confronto recovery | Generazione precedente diretta vs compatta pubblicata: ogni byte KV, righe sessioni/sequence/digest/kind/risultati cached/indici, C/A/scheduled, hard state, confine, N e suffisso committed/speculativo byte esatto. Riaperture ripetute identiche; chiave speculativa esclusa fino a commit legittimo. |
| Ammissione/lifecycle | Secondo switch concorrente ErrFull; G disabilitato in F/default; guard root temporanea; cancellazione/shutdown durante preparazione, errori cattura/pre-storage, CURRENT invariato. |
| Pubblicazione | Tutti 16 cutpoint B tramite PublishCaptured, selezione vecchia/nuova e sorgenti intatte; 12 guasti snapshot/WAL/CURRENT.tmp ENOSPC parziale/Sync/Close/rilettura corrotta; CURRENT corrotto, vista finale stale, profilo e rifiuto riserva quota. |
| Errore runtime | Errori generation.published/writer.active senza conferma generazione, stop e recovery CURRENT nuovo selezionato con termine/voto/commit locali. |
| Uscite processo isolate | Figlio posseduto esce before-storage, generation.published o writer.active; selezione corretta vecchia/nuova; file originali e recovery KV/sessioni completi conservati. |
| Distribuiti A/B | Due nodi attivi preparano/switchano durante operazioni confermate; terzo arretrato avviato installa davvero immagine necessaria via RPC; tutti tre riavviati conservano risultati read/CAS. |
| Trasferimento occupato | Vecchia risposta installazione HTTP pendente attraverso switch leader; immagine vecchia immutabile, ACK perso, trasferimento nuovo necessario e catch-up ordinario. |
| Distribuito C | Shutdown/perdita permanente leader durante preparazione bloccata; generazione cancellata mai selezionata, coppia rimasta elegge e conserva committed/sessioni. |
| Distribuito D | Due nodi parent più follower figlio; recovery RPC reale, switch esplicito figlio e uscita dopo pubblicazione; ispezione/riapertura CURRENT, restart, prosecuzione replica e CAS originale/GET nuovo. |
| Nuova elezione | Elezione core/service reale e noop/commit locale durevole durante preparazione; switch locale conserva nuova leadership/hard state. |

G estende seam B–F senza inventare azioni snapshot manifest M12. Replay M12 con seed salvati e controlli prima divergenza restano regressioni. Nuove tracce a input fissi usano cut nominati/ordine eventi osservabile, non scelte fault casuali nuove. Confronti falliscono alla prima riga/assert metadati divergente; attesa unknown/cancellata mai prova di mancata pubblicazione o mutazione client fallita. Client mantiene completed/not_admitted/unknown e nuovo quorum/fence per retry. Combinazioni complete di fault/interleaving arbitrari non dimostrate.

## Verifiche eseguite, race e copertura

Superati test G mirati barriere/pubblicazione/processi e tre nodi, poi regressione completa M01–M12/M13 A–G con copertura, GOMAXPROCS=2, package seriali e timeout 90 s/package. Tempi completi: node 28.776 s, raft 1.567 s, snapshot 9.909 s, snapshotinstall 1.966 s, wal 1.069 s e server 8.524 s. Log/profilo temporanei: /tmp/quorumkv-m13g-full.log e /tmp/quorumkv-m13g.cover. Incluse tutte le quattordici nuove funzioni principali/tabelle; helper figlio eseguito solo con environment privato.

Race mirato completo superato: raft 7.855 s, node 32.284 s, snapshot 18.029 s, snapshotinstall 5.308 s, wal 3.253 s, applier 1.218 s, committed 2.227 s, storagefs 2.424 s, transport 1.573 s. Gofmt, go vet, build darwin/arm64, checker canonico, controlli dipendenze/scope e git diff --check superati. Test Go codec/reader/wire esistenti verificano fixture separatamente; checker aritmetico Python non è da solo prova di recovery. go list -m all restituisce solo questo modulo; nessuna modifica go.mod/fixture/config/CLI, dipendenza nuova o go.sum. HEAD resta b9b1008.

Copertura istruzioni unione deduplicando blocchi importati da più package: raft 86.3%, node 83.2%, snapshot 88.4%, snapshotinstall 82.8%, wal 83.8%, applier 95.1%. Nuovi live_switch.go 78.6% (136/173), snapshot/live.go 92.9% (13/14). Copertura misura istruzioni eseguite, non safety formale o eliminazione non testata.

Controllo strutturale bilingue: 150 Markdown, 74 coppie, 2297 link relativi, 142 tabelle, 44 esempi tecnici non Mermaid identici; nessun errore link/fence/tabelle/conteggio sezioni/ID/blocchi tecnici. Inventario 63 file Go interni produzione e 85 test. Revisione semantica allinea attivazione effettiva, criteri ufficiali, modelli fault, stato e prerequisiti GC. Cap esistenti: dataset 4 MiB, 10000 chiavi, valore 16 KiB, 1024 sessioni, immagine/WAL 8 MiB inclusa riserva consenso 512 KiB e directory 32 MiB inclusa riserva controllo 64 KiB. Nessuna misura RSS/CPU/spazio SSD fisico o cleanup sostenuto dichiarata.

## Gate e criteri ufficiali

| Criterio / obiettivo originale | Evidenze A–F e aggiunta G | Classificazione finale |
|---|---|---|
| T-015 / FR-015 / AC-015: installazione follower molto arretrato con retry chunk/cambio termine; hash, sessioni, indici finali | A–F codec/cattura/persistenza/suffisso/riconciliazione/RPC controllato. G aggiunge cambio base live, trasferimento vecchio occupato, catch-up immagine nuova, restart/sessioni reali e cambio termine durante preparazione. | Sottoinsieme switch/replica controllato verificato; **completo APERTO** per accettazione ciclo snapshot/failure combinati completo. GC non serve a questi trasferimenti. |
| T-016 / FR-016 / AC-016: arresto a ogni cutpoint pubblicazione/cleanup; generazione recuperabile dopo ciascuno | B–F pubblicazione/processi isolati/runtime; G switch writer/core live reale, hard state finale, 16 cut publisher, fault I/O, confini service/processo. | **APERTO**: eliminazione/cleanup/GC non implementati o provati. Switch riuscito non autorizza rimuovere vecchie sorgenti. |
| T-026 / NFR-006 / AC-026: quote dataset/code/disco simulato con errori deterministici, RSS, CPU, spazio picco | A–F cap logici/riserva/flight limitati; G limite preparazione/richiesta singola, riserva vecchio+nuovo+staging e rifiuto pre-write con residui conservati. | **APERTO**: matrice completa quote runtime/cleanup bloccato e report misurato RSS/CPU/picco fisico. Conservare tutto non prova spazio sostenibile. |

C-01/OQ-05 **confermato/RESOLVED**: nessuna modifica versione/fixture. C-02/OQ-01 aggiunge sottoinsieme verificato pubblicazione live temporanea/LOCK/writer/recovery processo; complessivamente **CONDITIONALLY READY**, cleanup e modelli più forti non verificati. C-03 aggiunge cattura/barriera finale reali, mappe/cursori live conservati, hard state e trasferimento occupato; complessivamente **CONDITIONALLY READY** per ciclo completo/sicurezza eliminazione. Codec, recovery isolato/runtime, compaction/install isolate e RPC F distinti da switch G, e tutti distinti da eliminazione/GC non implementati. Test finiti non costituiscono prova formale.

## Piano verificabile della futura garbage collection — nessuna eliminazione

Tre invarianti distinti: **switch safety** conserva stato recuperabile tra selezione/adozione; **replication safety** conserva capacità di recuperare follower arretrati; **deletion safety** prova che rimuovere un file preciso non invalida le prime due. G fornisce evidenze limitate solo per le prime due. Ogni generazione vecchia resta conservata; “non CURRENT” non basta mai a dichiararla eliminabile.

| Prerequisito futuro | Evidenza/decisione richiesta prima di eliminare |
|---|---|
| Selezione autorevole recuperabile | Validare CURRENT/identità/profilo e ogni immagine/WAL referenziato; ripetere recovery committed/sessioni, nessun fallback da corruzione. |
| Politica retention | ADR/incarico esplicitamente approvati devono definire generazioni eleggibili e minimo di sorgenti recuperabili/installabili conservate. Nessuna regola numerica/età scelta qui. |
| Nessun vecchio writer | Switch/adozione e Close verificato completi; nessun token vecchia generazione pendente autorizza I/O/ACK. |
| Nessuna dipendenza lettore/trasferimento attiva | Enumerare pin/riferimenti sincronizzati o provare disaccoppiamento immutabile completo; impedire nuove acquisizioni durante decisione; provare sorgente disponibile/identica per trasferimento. Nessun refcount GC aggiunto ora. |
| Suffisso Raft e recovery follower | Conservare sentinella e ogni entry committed/speculativa necessaria; match remoto non dedotto da presenza locale; sorgente installabile conservata per arretrati. |
| Cleanup sicuro ai guasti | Futuri test temporanei prima/dopo unlink e fsync parent, EIO/ENOSPC/Close/shutdown e uscite processo; selezione recuperata e catch-up devono passare senza rollback. |
| Spazio e incertezza | Conteggiare attivi/occupati/vecchi/staging/control; stop/rifiuto al cap; errore cleanup non permette eliminare attivi o dichiarare spazio fisico APFS liberato. |

Una futura fase autorizzata deve prima specificare/rivedere queste decisioni, poi provare cutpoint pubblicazione→rilascio lettori→eleggibilità→eliminazione→sync directory e recovery/risultati client ripetuti in directory piccole. OS/alimentazione restano fuori dal modello processo verificato. È piano con condizioni osservabili di superamento, non permesso, collector o prova di eliminabilità di file vecchio.

## Problemi, garanzie, budget e decisione

Revisione F senza difetti bloccanti nel suo perimetro registrato. G aggiunge wrapper capture parcheggiato trasparente necessario, pubblicazione della vista locale finale e vincolo generazione opt-in per trasferimenti vecchi occupati; non allenta silenziosamente correlazione F per cambi generazione estranei. Primi test locali hanno correttamente rifiutato permessi non privati delle directory test; impostate root possedute a 0700, conservando controllo storage. Nessuna fixture o requisito precedente modificato per mascherare errori.

Verificati nei limiti eseguiti: cattura KV/sessioni stesso prefisso reale, suffisso/hard state successivi conservati, pubblicazione/adozione recuperabili verificate, nessun rewind/reapply live, sorgenti conservate, semantica quorum/client continua, catch-up follower e recovery processo. Non dimostrati: deletion safety/GC, compaction automatica, liveness/interleaving arbitrari, checker indipendente M14, report risorse/prestazioni completo, crash/reboot OS, durabilità da power loss fisico o guasto SSD condiviso. File.Sync/rename/APFS e uscite processo non provano tali modelli fisici.

Budget aggiuntivo **0 €**, Go 1.27.4 darwin/arm64/libreria standard/Homebrew esistenti, moduli offline e cache temporanee. Mac M5/32 GB già posseduto, GOMAXPROCS=2, package seriali, cap 90 s/package, deadline brevi operazioni/figli, pochissimi switch/snapshot/generazioni piccoli. Nessun cloud/download/pagamento/GPU/Docker/VM obbligatorio, stress, scritture SSD massive, crash OS, esperimento alimentazione o cluster lasciato attivo. Solo directory temporanee private attivano G.

**Fase G: CONTROLLED LIVE SWITCH PHASE COMPLETED. M13: PARTIALLY COMPLETED.** C-01 confermato; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi aperti. Avvio/richiesta test temporanei espliciti abilitano switch live e trasferimento F; default, trigger automatici, eliminazione prefissi WAL e GC disabilitati. Switch e recovery follower hanno evidenze limitate; sicurezza eliminazione non dimostrata. Nessun blocco noto nel perimetro completato. Attività successive richiedono nuova autorizzazione per piano GC/retention/eliminazione e accettazione rimanente; M14 non iniziata. Nessun commit Git.
