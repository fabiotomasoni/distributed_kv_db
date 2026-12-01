# M13 Fase M — Revisione del modello astratto snapshot/namespace

[Indice](README.md) · [English](../en/milestone-m13-snapshot-namespace-crash-model.md) · [Evidenze L.3](milestone-m13-compaction-trigger-implementation.md)

1 dicembre 2026. **MODEL SPECIFICATION APPROVAL REQUIRED.** Gate 1 non superato; **Gate 2 NOT STARTED**. Nessun modello implementato o nuova prova di crash eseguita. M13 resta **PARTIALLY COMPLETED**. Le regole candidate sotto sono **PROPOSED**, non modificano decisioni ACCEPTED e non descrivono il comportamento dimostrato di APFS.

## Baseline, mandato e requisiti originali

`git status --short` iniziale vuoto. Ultimi cinque commit: `cea50ad`, `f6e2b05`, `abd3dcf`, `7f1a1d6`, `4dd9d9b`. Il responsabile ha registrato L.3 in `cea50ad` (`feat(snapshot): implement controlled threshold compaction trigger`): l'indicazione f6e2b05/modifiche locali nell'incarico è storica, non una baseline mancante. Nessuna modifica preesistente da attribuire o sovrascrivere. Nessun reset, clean o commit effettuato.

La roadmap IT/EN assegna M13 a generazioni, snapshot/installazione, compaction, quote e picco storage; M14 conserva checker e verifica generale delle proprietà. M01–M12 e A–K/L.3 mantengono le rispettive evidenze limitate. H.1/J/L.2 ACCEPTED, I PROPOSED, trigger soltanto controllato, GC runtime disabilitata e GC offline soltanto nell'harness; startup ordinaria e v2 invariati.

Testo ufficiale [T-016](testing-strategy.md): «Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» Evidenza richiesta: «CURRENT e generazione recuperata per caso.» [AC-016](acceptance-criteria.md): «Crash a ogni fase lascia almeno una generazione recuperabile.» La [matrice L](milestone-m13-completion-gap-matrix.md) identifica separatamente il residuo SystemCrashModel snapshot/namespace; L.3 conferma che i suoi ProcessCrash non lo soddisfano. Questi testi e criteri non sono modificati.

Letti integralmente roadmap IT/EN, strategie test IT/EN, fault IT/EN, ADR-005/ADR-010 con emendamenti, relazioni B/C/D/G/H.1/K/L.3 e matrici residui IT/EN. Esaminati i contratti originali C-01/C-02/C-03, codec e recovery, codice/test di internal/faultsim, publisher B/G, installazione e cleanup H.1. Riferimenti decisivi:

| Fonte esaminata | Regola già stabilita | Cosa non stabilisce |
|---|---|---|
| [Fault injection, modelli distinti](fault-injection.md#modelli-distinti-di-crash-e-sopravvivenza-io) | ProcessCrash conserva write/rename completati; SystemCrashModel varia effetti non sincronizzati rispettando dipendenze | Relazione completa fra immagini ammesse dei diversi inode, dentry e rename non sincronizzati |
| [Contratto macOS C-02](macos-storage-contract.md#ordinamento-errori-e-pubblicazione) | File.Sync, fsync directory separato, ordine di pubblicazione, errore incerto e nessun rollback | Atomicità del rename nell'immagine dopo SystemCrash e granularità delle sopravvivenze parziali |
| [ADR-005](adr/ADR-005-persistence-strategy.md), parti adottate e H.1/J ACCEPTED | CURRENT sola autorità; barriere; eliminazione singola G e quarantena | Un’algebra approvata di persistenza namespace/dati per enumerare tutte le immagini astratte |
| [ADR-010](adr/ADR-010-session-profile.md) | Identità/config v2; sessioni e risultati originari, nessun fallback B | Nessuna proprietà filesystem aggiuntiva che chiuda il gap |
| [Audit, sezione E](architecture-review.md#e-questioni-ancora-aperte) | C-01 byte/fixture; C-02 lock/Sync/rename; C-03 backlog/handoff/dedup/checker ai propri gate | Nessuna accettazione implicita di durabilità fisica o crash-atomicità dei namespace |
| [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [G](milestone-m13-live-switch.md), [H.1](pre-m13-gc-policy-review.md), [K](milestone-m13-offline-gc-integration.md), [L.3](milestone-m13-compaction-trigger-implementation.md) | Ordine reale e prove file/processo; limiti OS/power loss espliciti | I test con kernel vivo non scelgono la semantica SystemCrashModel mancante |

## Esito Gate 1 e ambiguità sostanziali

**MODEL SPECIFICATION APPROVAL REQUIRED**, secondo la sezione 10 dell'incarico: se manca una proprietà fondamentale, proporre l'emendamento e fermarsi prima dell'implementazione. Non è rilevato un conflitto certo fra decisioni ACCEPTED; manca una specificazione sufficiente delle immagini astratte. Le primitive e i PASS precedenti non vengono revocati.

Tre **DECISION GAP**, strettamente relativi al modello:

1. Quali porzioni di contenuto/lunghezza non sincronizzati possono persistere indipendentemente, e quale relazione esatta impongono File.Sync e directory Sync tra contenuto, inode e raggiungibilità? I due casi M12 all/synced non definiscono questa relazione multifile.
2. Il rename completato ma non sincronizzato nel parent è crash-atomico, quindi post-crash soltanto prima/dopo, oppure può lasciare anche un namespace intermedio? «Sostituzione atomica» durante l'esecuzione e pubblicazione durevole dopo fsync non risolvono esplicitamente questa domanda per SystemCrashModel.
3. Come combinare persistenza facoltativa di create/unlink/rmdir e risultati incerti, mantenendo le assenze già sincronizzate e le dipendenze tra directory? Il protocollo di cleanup è fissato; la sua relazione di sopravvivenza non lo è.

Esempio diagnostico **non eseguito**, non affermazione sul vero filesystem: CURRENT vecchio e G nuova sono durevoli; CURRENT.tmp è scritto e sincronizzato; rename su CURRENT completato; fsync root non ancora completato. Un modello crash-atomico può ammettere CURRENT vecchio/nuovo. Un modello che non assume crash-atomicità deve specificare se la rimozione del vecchio nome e l'installazione del nuovo possono persistere separatamente, producendo anche CURRENT assente. Nel secondo caso una generazione valida può restare presente mentre l'avvio autorevole fallisce. Non è lecito scegliere il primo modello tacitamente per ottenere PASS, né attribuire il secondo ad APFS senza un contratto.

F_FULLFSYNC non chiude il gap: il contratto locale descrive File.Sync sui file regolari nella toolchain ispezionata e fsync directory distinto; non conferisce una transazione multifile o una prova fisica. Non sono state introdotte nuove affermazioni di piattaforma o reinterpretazioni delle fonti esterne.

## Emendamento candidato ad ADR-005 — PROPOSED

Questo testo è una proposta separata contenuta nella relazione: **ADR-005 e ADR-010 non sono modificati**, inclusi H.1/J. Le etichette M-NS-01–03 sono locali al registro, non nuovi ADR, requisiti o test ufficiali. Il responsabile può scegliere APPROVE, REVISE o REJECT per ogni riga; nessuna decisione viene presunta approvata.

| Decisione locale | Opzioni e raccomandazione PROPOSED | Regola candidata precisa e dipendenze | Rischio / prova richiesta dopo approvazione |
|---|---|---|---|
| M-NS-01 — dati e barriere | Solo all/synced; soli prefissi; sopravvivenze indipendenti con parziali. Raccomandata la terza, con granularità esplicita e senza promettere copertura byte-per-byte | Separare byte visibili, lunghezza visibile e versione sincronizzata per inode. File.Sync riuscita fissa byte/lunghezza scritti prima del ritorno; non rende durevole il nome. DirSync riuscita fissa il namespace della directory, non sincronizza implicitamente i file figli. Per scritture non garantite includere perdita, sopravvivenza completa, prefissi parziali e frammenti non contigui rappresentativi; mai perdere byte già garantiti. La relazione completa ammette variazioni per oggetto, non una scelta globale. M-NS-02/03 ne usano le dipendenze | Una suite finita di frammenti non è tutte le scritture hardware possibili. Registrare confini dei frammenti e classi omesse; ogni riduzione necessita equivalenza motivata rispetto agli oracle, altrimenti copertura incompleta/inconclusive |
| M-NS-02 — rename e autorità | Atomicità solo visibile; crash-atomicità condizionata; pretesa hardware. Raccomandata crash-atomicità **come ipotesi astratta esplicita**, con analisi di sensibilità separata | Nel profilo condizionato ogni rename stesso-parent completa un'unica trasformazione indivisibile dei nomi: prima della barriera può sopravvivere prima oppure dopo, dopo DirSync riuscita soltanto dopo. I byte dell'inode non sono riscritti dal rename. La scelta dopo richiede esistenza dell'inode e dipendenze dei contenuti già sincronizzati; la scelta prima non può annullare una barriera namespace precedente. DirSync root dopo gen rename precede la possibile nuova selezione CURRENT. Dipende da M-NS-01. Un profilo di sensibilità senza tale ipotesi mantiene espliciti gli intermedi, incluso CURRENT assente, e li riporta separatamente | Ipotesi non dimostrata sul vero APFS. Se non approvata, niente modello binario old/new implicito. Gli eventuali failure autorevoli del profilo più debole non diventano PASS o «immagini impossibili» senza una decisione motivata |
| M-NS-03 — unlink, directory ed errori | Eliminazioni subito durevoli; annullamento di ogni effetto non Sync; perdita/sopravvivenza causale. Raccomandata la terza | Unlink/rmdir riusciti cambiano il namespace visibile; prima di Sync parent ammettere presenza precedente oppure assenza, dopo Sync riuscita l'assenza è obbligatoria e non viene annullata da operazioni successive non garantite. La rimozione root di G non risuscita figli già eliminati e sincronizzati. Le scelte formano stati coerenti per identità di directory/inode, senza path impossibili. Errore prima di syscall provato: nessun effetto di quella syscall; risultato incerto: nessuna nuova garanzia e tutte le alternative compatibili con le barriere precedenti. Dipende da M-NS-01/02 | Non è una transazione della serie unlink. Provare residui a ogni passaggio, conservazione A/B, nessuna ripresa automatica e nessuna assenza durevole che ricompare. Errori di Sync possono lasciare effetti sopravvissuti: non forzare rollback |

Precisazione candidata M-NS-01 per i file nuovi e WAL append-only realmente usati: sia `n` la lunghezza dell'ultima versione sincronizzata, `m` quella effettivamente scritta e `w` i byte visibili. L'universo astratto proposto consente `n<=length<=m`, conserva esattamente `w[0:n]` e, per ogni byte non garantito prima di length, ammette il byte scritto oppure zero. Comprende perdita completa della coda, sopravvivenza intera, prefissi e buchi non contigui, senza promettere che queste siano le unità fisiche del dispositivo. Per un file nuovo non sincronizzato `n=0`; dopo File.Sync riuscita `n=m`. Le scelte sono distinte dalla sopravvivenza del nome/inode raggiungibile. Sovrascritture in-place non appartengono alla sequenza attuale di pubblicazione; estenderla richiederebbe una regola esplicita.

Questo universo è una proposta conservativa, non un algoritmo di enumerazione già approvato. Enumerare ogni combinazione può essere troppo costoso: la futura implementazione deve dichiarare partizioni/equivalenze e copertura residua, senza escludere i buchi sfavorevoli. Un frame di lunghezza completa con CRC invalido prodotto da queste scelte resta un'immagine crash da controllare, non può essere riclassificato come corruzione esterna per nasconderne il rifiuto. Il recovery attuale lo rifiuta; eventuale B=false va registrato e riesaminato, senza riparazione nuova o PASS sintetico.

Condizioni comuni proposte: gli effetti di operazioni non invocate non compaiono; le dipendenze garantite non si perdono; la sopravvivenza di dati non attribuisce commit; le scelte di un oggetto non impongono all-or-nothing globale agli altri; identità, tipo e parent devono formare un albero coerente. Non si aggiungono bit flip arbitrari fuori dalla relazione proposta: le alterazioni esterne restano controlli negativi distinti. Un'immagine sfavorevole ammessa non può essere esclusa perché l'oracle la rifiuta.

L'approvazione dovrebbe specificare per M-NS-02 il profilo condizionato e la sensibilità, non soltanto la parola «atomicità». Se il profilo approvato ammettesse assenza/incoerenza di CURRENT e si richiedesse comunque disponibilità autorevole a ogni taglio, servirebbe riesame del protocollo: nessun fallback o indebolimento di AC-016 verrebbe introdotto dal simulatore. ADR-010 richiede soltanto conservazione delle regole esistenti, nessun suo emendamento applicativo è proposto.

## Stato astratto candidato e modelli distinti — NOT IMPLEMENTED

**ProcessCrash già definito:** kernel/cache vivi; tutte le write/rename completate restano visibili, anche senza Sync; write in corso può lasciare zero byte, prefisso o tutto. Nessun byte garantito sincronizzato può sparire. Unlink/rmdir completati rimangono nel namespace visibile con OS vivo; le risorse RAM e gli handle del processo cessano. Non equivale a SystemCrashModel.

**SystemCrashModel candidato:** nuovo insieme di immagini derivato dalle decisioni PROPOSED sopra, preservando tutti gli effetti garantiti e variando quelli incerti. I file e il namespace non collassano nello stesso booleano. Nessuna immagine di sistema è stata generata in questa fase.

| Componente astratto candidato | Informazioni distinte |
|---|---|
| File per identità stabile | Byte/lunghezza scritti e sincronizzati; frammenti incerti; create/close/errori; nessun successo dedotto dal solo checksum |
| Directory per identità stabile | Mappa nomi→inode visibile, vincoli namespace durevoli, parent e operazioni pendenti; root distinta da staging/G |
| Generazioni | Staging, rinominata, completa/validata; coppia snapshot+WAL e dipendenze; validazione non è Sync |
| Controlli | Vecchio CURRENT, inode CURRENT.tmp, sostituzione visibile, selezione durevole; IDENTITY/LOCK iniziali durevoli |
| Runtime | Writer vecchio, writer nuovo aperto, adozione Store, Close vecchio verificato, handoff core e terminale; token/incarnation/epoch separati dal namespace |
| Cleanup | A/B/protected set, candidata G verificata, piano/rivalidazione/retiring, rimozioni visibili/durevoli, ticket e quarantena volatili |
| Oracle esterno | Storia committed e successi confermati; stato KV/sessioni atteso, hard state e suffisso separati; non generati a partire dall'immagine crash |

Quarantena non è un nuovo marker persistente: H.1/J conservano residui e richiedono revisione; dopo crash ticket/incarnation vecchi sono invalidi. Nessun replay automatico di cleanup. Il modello non introduce un writer o registro sessioni alternativo.

## Transizioni e cutpoint ricavati dal codice — nessuna esecuzione nuova

Ordine controllato nel [publisher unico](../../internal/snapshot/persistence.go), [switch G](../../internal/raft/live_switch.go), [handoff WAL](../../internal/wal/snapshot_transition.go), [installazione](../../internal/snapshot/install.go) e [esecutore H.1](../../internal/snapshot/gc_execute_isolated.go). Ogni riga richiederebbe tagli immediatamente prima/dopo; più eventi nella riga restano distinti nella futura traccia.

| Evento reale / ordine | Visibile dopo completamento | Garanzia/dipendenza già nel protocollo; trattamento candidato dell'incerto |
|---|---|---|
| Create gen-N.tmp e file snapshot | Directory e file nuovi | Nome non dichiarato durevole prima della barriera pertinente; M-NS-01/02 |
| Write/WriteAll snapshot, anche corta/parziale | Byte effettivamente scritti | Nessun ack su prefisso fallito; variazioni M-NS-01 |
| File.Sync snapshot, Close e rilettura/validazione | Immagine leggibile e validata | Barriera file distinta; Close/validazione non sono nuova barriera namespace |
| Preparazione e create/write WAL associato | WAL da vista finale: hard state, base S, tutto S+1..N, checkpoint C | Include append/commit/termine/voto successivi alla capture; non soltanto il vecchio C |
| File.Sync WAL, Close e Replay di validazione | WAL completo validato | Stessa separazione dati/nome; nessuna applicazione C+1..N |
| Sync directory staging | Coppia presente nello staging | Dipendenze nomi della coppia fissate secondo M-NS-01, senza flush implicito dei contenuti |
| Rename gen-N.tmp→gen-N | Nuovo nome finale | M-NS-02 decide immagini prima della Sync root |
| Sync root dopo rename generazione | Generazione pronta nel parent | Deve precedere scrittura/pubblicazione della selezione nuova |
| Create/write CURRENT.tmp | Manifest temporaneo canonico | Nessuna autorità, compresi write parziali |
| File.Sync CURRENT.tmp, Close e rilettura/validazione | Manifest completo sincronizzato | Contenuto garantito, distinta durabilità del nome |
| Rename CURRENT.tmp→CURRENT | Selezione nuova visibile | M-NS-02, senza dedurre pubblicazione durevole dalla sola visibilità |
| Sync root dopo CURRENT | Selezione nuova pubblicata durevolmente nel modello approvato | I due file e gen-N erano già sincronizzati; nessun rollback |
| Apertura nuovo writer e adozione Store | Handle/token nuovi | Nessuna nuova pubblicazione; controllare errore reopen |
| Close writer vecchio verificato | Vecchio handle concluso | Errore mantiene owner inutilizzabile; non autorizza GC |
| Verifica/adozione core, pubblicazione risultato, join/terminale | Base/token nuovi; mappe/cursori G non riavvolti | Successo solo a conclusione effettiva; F sostituisce invece macchina dopo drain e con nuova epoch |
| Piano GC, rivalidazione, retirement | Solo autorità volatile su una G non protetta | Nessun effetto durevole; pin/acquisizione esclusi secondo H.1/J |
| Unlink G/wal → Sync G | WAL assente visibile, poi assenza sincronizzata | M-NS-03, A/B e controlli invariati |
| Unlink G/snapshot → Sync G | Snapshot assente visibile, poi assenza sincronizzata | Prima unlink WAL già seguito da Sync riuscita; non una transazione doppia |
| Rmdir G → Sync root | Directory vuota assente visibile, poi assenza sincronizzata | M-NS-03; parent e identità distinti dai contenuti |
| Errore/risultato incerto, stop e crash | Nessun falso successo; stato residuo | Per syscall accettata non assumere assenza di effetti; niente rollback o retry automatico |
| Recovery | Nuova macchina da selezione valida e solo suffisso committed | Non riutilizza handle/runtime morti; oracle A e B distinti sotto |

**Flush:** il writer attuale usa WriteAll direttamente sui file, senza buffer utente/Flush separato. Non è previsto un evento Flush inventato. Se si modellasse un buffer futuro, richiederebbe revisione esplicita, non modifica dell'ordine corrente. File.Sync incapsula il percorso file Go documentato, non una seconda barriera F_FULLFSYNC fittizia.

L'inventario obbligatorio pubblicazione dell'incarico è tutto mappato: inizio staging; snapshot write/Sync; WAL write/Sync; chiusura/validazione; rename gen; Sync parent; CURRENT.tmp write/Sync; rename CURRENT; Sync parent; pubblicazione; apertura writer; handoff core; completamento. Cleanup: candidato verificato, piano, rivalidazione, retirement, i due unlink e le rispettive Sync G, rmdir, Sync root, errore/crash fra passaggi. **Copertura pianificata soltanto; zero nuovi cutpoint eseguiti.**

## Oracle candidato: esistenza, autorità e conservazione

Due risultati indipendenti per ogni immagine, non un singolo booleano di successo:

- **A — esistenza:** almeno una catena generazione/identità/profilo decodificabile e recuperabile al proprio checkpoint. Un archivio B valido a C_B può soddisfare questa proprietà letterale senza rappresentare gli ultimi successi. La validità non equivale a copertura dei commit confermati.
- **B — recovery autorevole:** CURRENT presente/valido seleziona la coppia esatta snapshot/WAL valida; il recovery autorizzato ricostruisce stato e metadati preservando tutti i successi e dipendenze garantite della storia. CURRENT.tmp, gen con ordinale maggiore e archivio B non sono alternative automatiche.

AC-016 esprime l'esistenza; l'evidenza T-016 e il contratto CURRENT richiedono di controllare anche la selezione. **A=true/B=false non è un PASS di recovery autorevole.** CURRENT mancante/incoerente deve essere rifiutato dal reader: il rifiuto è corretto fail-closed, ma non una dimostrazione di recuperabilità operativa. La differenza va riportata senza riscrivere il criterio o introdurre fallback. Non è stato osservato un controesempio eseguito in M; l'esempio precedente mostra perché la scelta del contratto è sostanziale.

Riutilizzo previsto: [DecodeSnapshot](../../internal/storageformat/snapshot.go), [ValidateManifest](../../internal/storageformat/manifest.go), [wal.Replay](../../internal/wal/reader.go), [OpenSnapshotSessions](../../internal/wal/open.go) e [RecoverCommitted](../../internal/snapshot/recovery.go). Verifica A tramite adattatore diagnostico esplicitamente non autoritativo; mai riscrivere CURRENT della root sorgente per farla passare. Verifica B sui byte CURRENT effettivi. Per immagini rappresentabili, confronto con recovery reale su copie temporanee private: la sola riparazione tail consentita opera sulla copia e viene registrata, non modifica l'immagine originale. Nessuna modifica al recovery di produzione è proposta.

Storia sintetica futura piccola, indipendente dal generatore: PUT/DELETE confermati, CAS riuscita e fallita, retry con risultato originario, read/noop, capture al vero applicato S, append/commit successivi, termine/voto finali più recenti, suffisso C+1..N speculativo. Confrontare KV/presenza/byte logici, ogni client_id/sequence/fingerprint/kind/risultato/indice originale, identità nodo/config v2, base/termS, checkpoint C, A=L=C a fine recovery, tutte le entry committed e raw speculative, termine/voto non regrediti. Nessuna entry speculativa applicata, nessun doppio effetto/sessione, nessun quorum dedotto da file di un nodo. I cursori applicati non diventano nuovi file persistenti.

## Estensione futura M12, replay e limiti — NOT IMPLEMENTED

Il [framework esistente](../../internal/faultsim/types.go) valida soltanto wal.header/wal.payload/wal.sync/commit.sync. [runner.go](../../internal/faultsim/runner.go) mantiene disk/synced e usa all/synced per SystemCrashModel; Replay confronta eventi/digest, draw tape, storia e outcome finale. Non contiene un filesystem astratto o cutpoint snapshot/cleanup. I test originali controllano replay, controesempi risigillati e inconclusive; non sostituiscono il modello mancante.

Dopo approvazione: estendere lo stesso framework con un profilo/schema esplicito e versionato, preservando validazione e significato dei manifest M12 v1, seed/PRNG, ordine eventi e fixture salvata. Nessun secondo simulatore indipendente, azione snapshot inserita surrettiziamente nel parser v1 o modifica retroattiva di all/synced. Il dettaglio dello schema nuovo è lavoro implementativo successivo, non nuovo formato persistente nodo.

L'enumerazione candidata usa ordine deterministico e scelte per effetto, con chiusura delle dipendenze; esplora almeno perdita e sopravvivenza dei pendenti, combinazioni multifile e contenuti parziali. Non seleziona sempre «ultimo Sync». Una root, al massimo tre generazioni, una pubblicazione e una candidata GC per scenario, pochi record/commit/sessioni. Partizionamenti dei byte e riduzioni devono dichiarare quali immagini rappresentano e perché gli oracle sono equivalenti; immagini non esplorate restano mancanti, non escluse come impossibili. Limiti di tempo/eventi/evidenza M12 conservati; esaurimento budget → inconclusive. Nessuna enumerazione è stata avviata e nessun bound di copertura ottenuto.

Manifest candidato: versione modello/ipotesi, ID/seed deterministico, revisione, modello ProcessCrash/SystemCrashModel, sequenza ordinata eventi, taglio prima/dopo, byte e namespace garantiti, scelte di sopravvivenza, dipendenze, immagine risultante, CURRENT effettivo, generazione selezionata/errore, stato recovered/atteso, primo errore e prima divergenza. Replay usa scelte salvate senza nuova casualità; diagnostica breve nei PASS e dettaglio solo sul primo fallimento entro quota.

Controlli negativi **PLANNED / NOT RUN**: CURRENT→gen assente/incompleta; eliminazione WAL protetto; rename erroneamente promosso a durevole senza barriera; speculativa applicata; sessione/risultato CAS perso o riscritto; termine/voto regressi; fallback B automatico. Il controllo rename deve verificare anche la presenza delle alternative nel generatore, non soltanto un decoder permissivo. Nessuna mutazione intenzionale nel runtime.

## Verifiche effettive, problemi e gate finali

In M eseguiti solo audit di sorgenti/contratti, confronto semantico IT/EN, controllo link locali/tabelle/identificatori/fence, `git diff --check` e verifica del perimetro/HEAD. Nessun Go test, gofmt, vet, build, race detector, modello, fault injection, processo figlio, cluster o cleanup eseguito in M: Gate 2 non autorizzato dal risultato del Gate 1. I PASS A–L.3 citati sono storici e identificati nelle relazioni, non nuove esecuzioni o prove SystemCrashModel. Nessuna percentuale coverage nuova.

Problema individuato: specificazione incompleta della relazione di sopravvivenza, non bug runtime riprodotto. Correzione apportata: questa proposta esplicita separata e la tracciabilità delle prove mancanti. Nessuna correzione al codice, ai formati, alle soglie o agli ADR ACCEPTED; L.3 preservata integralmente.

| Stato | Esito Fase M |
|---|---|
| Gate 1 | MODEL SPECIFICATION APPROVAL REQUIRED: M-NS-01/02/03 tutte PROPOSED |
| Gate 2 | NOT STARTED; nessuna implementazione/enumerazione/test nuovo |
| Fase M | MODEL SPECIFICATION APPROVAL REQUIRED |
| M13 complessiva | PARTIALLY COMPLETED |
| C-01/OQ-05 | Conformità esistente confermata; nessun formato/fixture nuovo |
| C-02/OQ-01 | CONDITIONALLY READY complessivo; specifica del nuovo modello ancora da approvare, evidenze primitive precedenti conservate |
| C-03 | CONDITIONALLY READY; invarianti handoff/dedup/commit restano da verificare nel modello futuro; checker M14 separato |
| T-015 | Completo OPEN/PARTIAL, sottoinsiemi precedenti verificati; nessun test soddisfatto riaperto artificialmente |
| T-016 e relativo residuo astratto | OPEN/PARTIAL; il residuo astratto non è completato da una proposta |
| T-026 | Completo OPEN/PARTIAL; quote/picco ciclo e report risorse ancora dovuti, parte RAM/CPU M15 non anticipata |

Proprietà verificate ora: corrispondenza documentale e ordine del codice esaminato; nessuna proprietà di crash dimostrata ex novo. Proprietà soltanto proposte: sopravvivenza multifile/namespace, enumerazione, oracle e replay estesi. Non dimostrati: correttezza completa Raft, tutti gli interleaving, durabilità di reboot macOS, comportamento hardware APFS, perdita alimentazione o SSD. Anche il futuro modello proverebbe soltanto proprietà sotto le ipotesi approvate.

Prima di Gate 2 servono scelta esplicita sulle tre righe, registrazione di scope/ipotesi del modello e riesame di eventuali failure autorevoli consentiti; un'approvazione parziale non chiude il gate intero. Poi implementazione con test negativi/replay, concordanza recovery reale e regressioni/race richiesti dall'incarico; solo dopo riesame T-016. Restano inoltre misure del ciclo M13 e accettazione lifecycle operativo. Nessuna GC runtime o CLI aggiunta come obbligo artificiale.

Modifiche della fase: soltanto le due nuove relazioni IT/EN con emendamento candidato incorporato; ADR, codice/test M01–L.3, fixture, dipendenze, roadmap, criteri e avvio rimangono byte-identici alla baseline. Git finale HEAD `cea50ad`, working tree con i due nuovi documenti, nessun commit. Budget aggiuntivo **0 €**; lavoro offline e statico sul Mac già posseduto, nessuna API a pagamento/cloud/download, Docker/VM/GPU, dataset scritto, stress SSD o processo lasciato attivo. **Fermata al Gate 1 come richiesto; M14 non iniziata.**
