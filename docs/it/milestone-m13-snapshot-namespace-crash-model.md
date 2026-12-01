# M13 Fase M — Revisione del modello astratto snapshot/namespace

[Indice](README.md) · [English](../en/milestone-m13-snapshot-namespace-crash-model.md) · [Evidenze L.3](milestone-m13-compaction-trigger-implementation.md)

**Ratifica M.2 — 1 dicembre 2026: ACCEPTED.** Il responsabile approva individualmente M-NS-01, M-NS-02, M-NS-03 e MNS-COMMON-v1/MNS-A-v1/MNS-B-v1 esattamente nella revisione M.1a verificata. Le diciture PROPOSED/PENDING APPROVAL seguenti restano storiche. Gate 1 sul codice: **MODEL CONTRACT VERIFIED**; relazioni byte/namespace, primitive composte, dipendenze e oracle sono implementabili come estensione versionata di internal/faultsim, senza nuovi formati nodo. Gate 2 autorizzato nel solo simulatore di test. Approvazione design distinta dagli esiti implementativi; nessuna garanzia hardware o modifica H.1/J/L.3/ADR ACCEPTED. [Relazione M.2 e limiti delle verifiche](milestone-m13-snapshot-namespace-model-implementation.md).

**Aggiornamento M.1a — 1 dicembre 2026: MODEL PROPOSAL READY FOR HUMAN APPROVAL.** Le tre decisioni restano **PROPOSED / PENDING APPROVAL**. La revisione M.1a in fondo chiude le lacune della proposta M-NS-02/M-NS-03 e dell'oracolo; prevale sulle precedenti descrizioni incomplete di quelle proposte, senza cambiare ADR ACCEPTED o M-NS-01. Gate 1 della Fase M resta **MODEL SPECIFICATION APPROVAL REQUIRED** in attesa di approvazione umana; Gate 2 **NOT STARTED**. Il resoconto M seguente è storico.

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

## Revisione M.1a — Specifica completa per approvazione, 1 dicembre 2026

### Autorità, baseline e limiti della revisione

Baseline verificata pulita `0e77abe`, preceduta da `cea50ad`, `f6e2b05`, `abd3dcf`, `7f1a1d6`. M.1 è il registro nella conversazione: giudizi tecnici APPROVE per 01 e REVISE per 02/03, non approvazioni del responsabile. Riesaminati integralmente i testi IT/EN M, fault, test e roadmap, ADR-005/010 con emendamenti, C-02/C-03, T-016/AC-016, adapter e percorsi effettivi publication/CURRENT/recovery/GC H.1/J/K/M12. I riferimenti della sezione iniziale restano validi; nessun contratto ACCEPTED è modificato.

Questa appendice è la **revisione PROPOSED** di M-NS-02 e M-NS-03 e la composizione dell'oracolo, non una ratifica. M-NS-01, inclusa la relazione `n<=length<=m`, `w[0:n]`, alternative byte scritto/zero e limiti new-file/append-only, rimane byte-identica nel testo originale sopra. Qui si precisano soltanto identità/raggiungibilità e il fatto che una barriera riuscita non viene annullata da Close o validazione fallite. Nessuna sovrascrittura in-place, nuova primitiva o garanzia fisica.

Versioni locali della proposta: **MNS-COMMON-v1**, **MNS-A-v1** (crash-atomicità condizionata), **MNS-B-v1** (sensibilità). Non sono versioni dei formati nodo o manifest M12 esistenti. Dopo approvazione, l'estensione M12 dovrà registrarle esplicitamente senza cambiare gli eventi v1.

### Stato comune e costruzione delle immagini — MNS-COMMON-v1

Il dominio di ogni scenario è finito: una root privata già inizializzata v2; al massimo tre identità di generazione, inclusa quella costruita; una pubblicazione e una candidata GC, in fasi seriali; nomi controlli/candidati letterali; pochi record e byte finiti. Le primitive possono fallire o essere interrotte. Capture può essere seguita da append/commit/termine/voto reali prima del fence finale; nessun writer o publisher è concorrente al cleanup autorizzato. Oggetti e operazioni non appartenenti alla traccia non vengono inventati.

Per ogni inode `i`: tipo immutabile, attributi privati dichiarati, byte/lunghezza visibili, prefisso sincronizzato M-NS-01; per ogni directory `d`: mappa visibile `V_d` da nome a inode o `-`, ultimo checkpoint namespace garantito `D_d`, lista ordinata delle modifiche successive. File.Sync aggiorna soltanto il contenuto garantito dell'inode; DirSync aggiorna soltanto il checkpoint dei nomi della directory interessata. Validazione/Close/adozione non sono sincronizzazioni implicite. Ogni File.Sync effettiva del preflight/recovery va registrata anche se il chiamante è descritto come lettura: non si deducono primitive dal nome della funzione.

Il pool contiene solo inode iniziali o allocati da create/mkdir effettivamente entrate. La presenza di un riferimento post-crash richiede la sopravvivenza dell'allocazione del suo inode e la corrispondenza del tipo. Questa dipendenza **non** forza la sopravvivenza del vecchio nome sorgente. Un inode sincronizzato può restare orfano: byte conservati ma nessun percorso recuperabile. Un nome non può riferire un inode inesistente o cambiare i suoi byte tramite rename.

Coerenza referenziale precisata per il profilo di sensibilità: le directory non hanno cicli e ogni identità di directory ha un solo parent-inode; i due nomi coinvolti nel rename stesso-parent possono essere alias della medesima identità in B. I figli appartengono all'identità della directory, non a copie indipendenti per pathname: due alias espongono gli stessi figli. Questo esplicita il significato strutturale del precedente «albero coerente» per le immagini di sensibilità. Non autorizza hardlink nel runtime. Per file regolari il link count nell'immagine deriva dalle directory-entry distinte che li nominano; la violazione del requisito runtime nlink=1 viene controllata e può far fallire il recovery, **non** eliminata dal generatore. Per directory non si inventa un controllo nlink che il reader non esegue. Alias di directory sono oggetti astratti: nessuna pretesa che APFS li produca o consenta di crearli per un test reale.

Le immagini si derivano dall'ultimo `D_d` e dalle sole operazioni su quella directory successive al checkpoint. Una DirSync conosciuta riuscita congela **l'intera mappa visibile** di quella directory a quel punto e assorbe le precedenti scelte sui suoi nomi. Operazioni successive possono cambiare solo i nomi che toccano: non si torna a un checkpoint più vecchio, non si annullano effetti garantiti su nomi estranei. Una presenza prima sincronizzata può essere rimossa da un unlink/rename successivo realmente invocato; ciò è una nuova mutazione, non perdita della vecchia barriera. Nessun effetto di una syscall mai invocata.

Create/mkdir restituita con successo rende `s->u` visibile. Senza successiva DirSync del parent la dentry può sopravvivere oppure mancare; con DirSync riuscita è fissata. Se la create è entrata ma il risultato è ignoto, ramificare fra non allocata e allocata/visibile, senza eseguire il rename successivo prima di un risultato di create conosciuto riuscito. Un errore provato prima dell'ingresso non alloca né crea. Non si inseriscono DirSync aggiuntive nella traccia reale per facilitare la prova.

**ProcessCrash** conserva il namespace visibile e i byte delle operazioni completate, anche senza Sync. Una write in corso ammette zero/prefisso/tutto; un rename in corso ramifica prima/dopo dell'operazione logicamente atomica, mai nei frammenti di B. **SystemCrashModel** applica M-NS-01 e la relazione A/B sotto alle modifiche non garantite. Nessuna scelta di contenuto impone un all/synced globale sugli altri file. Bit flip arbitrari, inode di tipo diverso, symlink/mount/traversal e modifiche di attori estranei sono fuori da questo modello cooperativo, non immagini scartate perché falliscono il recovery; i negativi di sicurezza precedenti restano separati.

### M-NS-02 revisionata — Relazione nome–inode completa

Notazione per una singola rename stesso-parent: `s` sorgente, `t` destinazione, `u` inode sorgente, `v` vecchio inode destinazione oppure `-`. Prima dell'invocazione visibile: `(s,t)=(u,v)`. `u!=v` quando v esiste. Per generazione: `s=gen-N.tmp`, `t=gen-N`, `v=-`. Per selezione: `s=CURRENT.tmp`, `t=CURRENT`, `v` è il vecchio manifest. Il riferimento a una generazione dentro i byte CURRENT è un arco logico distinto dalla dentry CURRENT verso il suo inode.

Sia `q` la sopravvivenza della dentry sorgente prima della rename: `q=1` se fissata in `D_d`; altrimenti `q` può essere 0 oppure 1 per la create precedente. Non è dedotta dal solo fatto che la rename sia invocata. L'inode u deve comunque essere allocato; se scelto come destinazione, l'allocazione sopravvive anche quando la dentry della create non sopravvive.

**MNS-A-v1.** Se la rename non è entrata, nessun effetto rename. Se è entrata e non vi è successiva DirSync conosciuta riuscita, scegliere `r=0` oppure `r=1`: con r=0 il risultato è `(q?u:-,v)`, con r=1 è `(-,u)`. La trasformazione dei due nomi è indivisibile **come ipotesi astratta**. Vale anche per invocazione interrotta o risultato incerto; non si presume quale ramo abbia raggiunto il kernel. Dopo ritorno riuscito il namespace visibile ordinario è sempre `(-,u)`, ma la sopravvivenza SystemCrash resta facoltativa fino alla barriera.

**MNS-B-v1.** Se la rename non è entrata, nessun suo effetto. Se è entrata e non è stata seguita da DirSync conosciuta riuscita, scegliere tre effetti elementari di sopravvivenza `a,b,c` indipendenti: rimozione sorgente a; rimozione vecchia destinazione b (b=0 se v manca); installazione u in destinazione c. La relazione è:

```text
src = u if q=1 and a=0 else -
dst = u if c=1 else (- if b=1 else v)
```

c=1 sostituisce comunque l'eventuale binding v; non scrive i byte di u. Il ramo c=1 richiede allocazione u sopravvissuta, non q=1. Le scelte sono sopravvivenze astratte, **non tre syscall nuove o intermedi visibili nel runtime**. La rename ordinaria resta atomicamente prima/dopo. B è un inviluppo di sensibilità dichiarato, non l'affermazione che ogni suo stato sia raggiungibile su APFS.

| Destinazione precedente | Coppie post-crash A, prima della barriera | Coppie post-crash B, prima della barriera |
|---|---|---|
| `v=-`, q non garantito | `(u,-)`, `(-,-)`, `(-,u)` | `(u,-)`, `(-,-)`, `(-,u)`, `(u,u)` |
| `v=-`, q=1 garantito | `(u,-)`, `(-,u)` | Le stesse quattro coppie B: la rimozione sorgente può sopravvivere senza installazione |
| `v` presente, q non garantito | `(u,v)`, `(-,v)`, `(-,u)` | `(u,v)`, `(-,v)`, `(u,-)`, `(-,-)`, `(u,u)`, `(-,u)` |
| `v` presente, q=1 garantito | `(u,v)`, `(-,u)` | Le stesse sei coppie B |
| DirSync parent conosciuta riuscita dopo ritorno rename riuscito | Soltanto `(-,u)` | Soltanto `(-,u)` |

Se q=0 in un ramo, nessuna coppia di quel ramo può avere src=u. Le tabelle mostrano l'unione dei rami; la traccia conserva q/a/b/c/r e le dipendenze, non soltanto la coppia finale. `(u,u)` è un alias dello stesso inode, non due contenuti che possono divergere; mantenerlo evita di assumere tacitamente che solo la perdita, e mai la duplicazione dei nomi, possa sopravvivere senza crash-atomicità.

Sono escluse esattamente: coppie fuori dalle tabelle per il ramo scelto; src riferito a un inode diverso da u; dst diverso da v/u/-; nomi ulteriori; riferimenti a inode non allocati, tipo errato, ciclo o parent differente; mutazione dei byte causata dal rename; qualunque regressione oltre l'ultimo checkpoint non giustificata da una successiva operazione realmente invocata. Le motivazioni sono la relazione scelta, il dominio dei nomi/inode e le dipendenze comuni, **mai** l'esito favorevole dell'oracolo. Combinazioni coerenti delle tabelle che provocano rifiuto restano ammesse.

Una rename provata non invocata usa r=a=b=c=0. Una rename invocata ma non conclusa, o con ritorno incerto, usa l'intera relazione pertinente; nessuna barriera successiva viene inventata. Un errore composto dopo una rename conosciuta riuscita non annulla il suo effetto visibile e non la rende durevole da solo. Dopo una DirSync conosciuta riuscita, un errore Close/validazione mantiene `(-,u)` garantito. Se l'esito della Sync è ignoto si ramifica come descritto in M-NS-03, conservando i checkpoint precedenti.

### Matrice create/rename/Sync: associazioni e dipendenze

`O` è il vecchio CURRENT verso la vecchia generazione autorevole; `T->v` il suo binding; `x/y` i due file della generazione u. Tutte le mappe non nominate rimangono invariate. Ogni riga richiede tagli prima/dopo, non soltanto al ritorno dell'operazione composta.

| # / operazione | Namespace durevole / visibile precedente e precondizioni | Syscall / barriera completata | Effetti incerti | Associazioni ammesse dopo SystemCrash | Esclusioni e motivo |
|---|---|---|---|---|---|
| 1 mkdir staging | D: s/t assenti; V idem; nome N nuovo, root posseduta | Create riuscita; parent non Sync | Dentry s | s=u oppure assente; t assente; T->v invariato | t=u prima di rename non invocata escluso |
| 2 create sorgente non durevole | D: s assente; V: s=u; u realmente allocato | Nessuna parent Sync | q=0/1 | Conserve/loss della dentry indipendente dai byte di u | Presenza u in V non forza q=1 |
| 3 Sync staging | D root: s ancora non garantito; V s=u con x/y; file già Sync | DirSync u riuscita | Solo dentry s nella root | Se u raggiungibile, x/y garantiti; s può mancare | DirSync u non sincronizza il nome u nella root né contenuti non Sync |
| 4 rename staging→finale | D root s/t assenti; V s=u,t=-; u completo | Rename entrata/riuscita; root non Sync | r oppure q/a/c | Relazioni della tabella con v=- | Nessun inode sconosciuto o byte riscritto |
| 5 crash prima Sync root | V dopo successo s=-,t=u; D root precedente | Root Sync non ancora entrata | Stesse alternative riga4 | A tre coppie se q incerto; B quattro; T->v vecchio | Non presumere s durevole perché rename invocata |
| 6 root Sync dopo gen rename | V s=-,t=u e T->v; file e u Sync | DirSync root conosciuta riuscita | Nessuno su quei nomi fino a nuova mutazione | s=-,t=u; x/y garantiti | Perdita nome finale esclusa dalla barriera, non dal numero N |
| 7 create CURRENT.tmp | D root: tmp assente,T->v,t=u; V idem | Create riuscita; parent non Sync | Dentry tmp e byte non Sync | tmp=z oppure assente; T->v,t=u invariati | CURRENT non cambia con create tmp |
| 8 File.Sync CURRENT.tmp | V tmp=z con nuovi byte; D root tmp assente | File.Sync z riuscita, Close separata | Solo nome tmp, non byte z | Se presente, z ha i byte sincronizzati; T->v resta | File.Sync non forza tmp nella root |
| 9 rename tmp→CURRENT | D: tmp assente,T->v; V tmp=z,T->v; nuova G già pronta | Rename entrata; root non Sync | q/r oppure q/a/b/c | A/B con u=z e v vecchio manifest | Nuovo CURRENT non può riferire una G mai costruita/sincronizzata nella traccia |
| 10 crash prima Sync CURRENT parent | V dopo successo tmp=-,T=z; D T->v | Nessuna nuova root Sync riuscita | Come riga9 | A T=v/z; B T=v/z/assente, con coppie esatte sopra | CURRENT.tmp mai selettore alternativo; gli alias B non vengono scartati |
| 11 Sync parent CURRENT | V tmp=-,T=z; D nuova G già pronta | DirSync root conosciuta riuscita | Nessuno sul binding pubblicato | tmp=-,T=z, G completa | Vecchio T o T assente esclusi dalla barriera |
| 12 rename interrotta | Prima visibile (u,v), ingresso registrato; nessun ritorno conosciuto | Nessuna parent Sync successiva | A r; B a/b/c; create q | Intera relazione pertinente; normale visibilità pre/post separata | Se ingresso assente, nessun effetto rename |
| 13 rename con risultato incerto | Stesse precondizioni; stop senza nuovo lavoro | Non attribuita barriera ulteriore | Come riga12 | Stesse coppie; byte e checkpoint precedenti conservati | Errore non forza né perdita totale né completamento durevole |
| 14 errore dopo barriera riuscita | V e D comprendono la rename pubblicata | fsync riuscita, poi Close/validazione fallita | Esito operativo negativo, non binding sincronizzato | Rimane mappa garantita, writer può non essere adottato | L'adozione RAM non è condizione di sopravvivenza del rename |

### M-NS-03 revisionata — Primitive, osservazioni e risultato composto

Ogni operazione composta registra separatamente: ingresso Sync, ritorno Sync (success/failure/unknown), ingresso Close, ritorno Close, eventuale validazione readonly e risultato aggregato. Un ingresso mancante non produce la relativa primitiva. Close di risorse già aperte può essere eseguita per rilascio dopo un errore: non è autorizzazione a continuare unlink/pubblicazione. Non si inventa un evento Flush: WriteAll opera direttamente sui file; eventuali Sync effettive sono eventi propri.

Sync conosciuta riuscita aggiorna n=m o D_d=V_d, anche se Close/validazione dopo falliscono. Sync conosciuta fallita **non aggiunge una garanzia**: rimangono le scelte di sopravvivenza degli effetti pendenti compatibili con le barriere precedenti, anche la sopravvivenza completa; non viene dichiarata certamente completata. Per risultato Sync ignoto si conserva nel replay un ramo completata/non completata: nel primo si applica il checkpoint di quella primitiva soltanto come fatto condizionato del ramo, non come prova posseduta dal chiamante; nel secondo restano le alternative pendenti. Nessuna delle due possibilità viene forzata dal solo errore aggregato. Se il kernel sta ancora operando, nessun evento successivo usa la risorsa come rilasciata.

Questa distinzione corrisponde al codice: syncDirectoryFile combina syscall.Fsync e Close con errors.Join; Persistence.write combina File.Sync, eventuale hook successivo e Close; GC combina fsync root e Close. Un errore del wrapper non permette di riscrivere la storia della primitiva. Non si modificano questi sorgenti o il loro fail-closed.

| Caso | Sync / Close / validazione | Garanzie nel modello | Esito composto e prosecuzione |
|---|---|---|---|
| A | Sync success, Close success, validazione assente/success | Nuovo checkpoint garantito | Success del composto; solo se tutte le altre precondizioni passano si procede |
| B | Sync success, Close failure/unknown | Checkpoint riuscito conservato | Failure/unknown, stop/quarantena previsti; non diventa Sync failure |
| C | Sync failure; Close può essere tentata per rilascio | Nessun nuovo checkpoint garantito; pendenti possono sopravvivere | Failure; Close success non sana la Sync né autorizza nuovo unlink |
| D | Sync entered, risultato unknown | Unione dei rami completata/non completata con relative dipendenze | Unknown, stop/join; nessun ack o retry cieco |
| E | Errore provato prima dell'ingresso Sync | Nessun effetto attribuito a quella Sync; pendenti di syscall precedenti restano variabili | Failure; non si inventa Sync; Close solo se risorsa già aperta |
| F | Unlink success, errore prima dell'ingresso Sync | Rimozione visibile ma presenza/assenza SystemCrash entrambe ammesse | Failure; niente secondo unlink |
| G | DirSync success, poi errore | Assenze sincronizzate restano garantite | Failure; nessun rollback, nessun success completo |
| H | Sync e Close success, validazione failure | Checkpoint conservato; dati/identità non dichiarati validi dalla sola Sync | Failure; rifiuto, niente nuova pubblicazione/eliminazione |

Per rename/WriteAll si applica la stessa distinzione fra primitiva conosciuta riuscita ed errore successivo. Il risultato composto è success soltanto se tutte le primitive e validazioni richieste sono note riuscite; failure se un errore è noto, unknown se manca un esito necessario. Può contenere errore noto **e** effetti incerti: il campo di incertezza non è cancellato dalla classificazione failure. Primo errore conservato, operazioni completate/durevoli registrate separatamente. Una pubblicazione durevole precede adozione Store/Close vecchio/core; un errore in questi ultimi non cambia CURRENT ma impedisce successo operativo.

### Cleanup: composizione completa fra G e root

Precondizioni H.1/J immutate: A selezionata valida, archivio B qualificato e dipendenze complete, G sola candidata coperta/non protetta, identità verificate, zero pin/writer/pubblicazione incompatibile, retirement sotto esclusione. In K tre nodi fermi/joined, tre LOCK esistenti e una root target. Protected set, CURRENT, IDENTITY e LOCK non sono toccati. Lo stato iniziale di G è sincronizzato e completo. Notazione `W=wal`, `S=snapshot`, `G` binding directory nella root.

| Passaggio raggiunto | Namespace visibile | Namespace garantito | Immagini SystemCrash ammesse / errore |
|---|---|---|---|
| Candidato verificato, piano, rivalidazione, retirement | G con W,S | G con W,S; A/B protetti | Nessun effetto namespace; ticket/pin solo volatili |
| Unlink W riuscito, prima Sync G | G con S | Baseline ancora G con W,S | W presente oppure assente, S presente; errore ferma qui |
| Prima Sync G conosciuta riuscita | G con S | G con S, W assente | W non ricompare neppure se Close/controllo successivo falliscono |
| Unlink S riuscito, prima seconda Sync G | G vuota | W assente; S ancora presente nel checkpoint | S presente oppure assente, W sempre assente |
| Seconda Sync G conosciuta riuscita | G vuota | G vuota, W/S assenti | Entrambi assenti; niente ricostruzione di una generazione valida G |
| Rmdir G riuscita, prima Sync root | G assente | Binding root G ancora garantito dal checkpoint precedente; contenuto garantito vuoto | G assente oppure G stessa identità vuota; mai figli risuscitati |
| Sync root conosciuta riuscita | G assente | Assenza G garantita | G non ricompare dopo Close/validazione fallite |
| Unlink/rmdir risultato incerto | Prima oppure dopo l'unica operazione entrata | Tutti i checkpoint precedenti intatti | Unione prima/dopo di quel passo; mai effetti di passaggi non invocati |
| Sync fallita/ignota | V del passo già raggiunto | Nessuna garanzia aggiunta da failure; rami espliciti per unknown | Solo alternative della riga pertinente compatibili con i checkpoint; stop |

Il ritorno a W presente con S assente è escluso: il secondo unlink non può essere invocato prima della prima Sync G riuscita. Una serie unlink non è una transazione. La rimozione della dentry root di G non distrugge retroattivamente il checkpoint dei suoi figli: se G ricompare per perdita della rmdir non sincronizzata, è vuota. Dopo crash handle/ticket vecchi invalidi, residui conservati, nessuna ripresa automatica. Quarantena è stato volatile e comportamento del supervisore; nessun marker durevole nuovo o pretesa di fence globale host.

### Oracolo T-016: P1, P2 e accettazione senza fallback

Per immagine I, **P1(I)** è vero se almeno una coppia snapshot/WAL di una directory generazione riconosciuta e raggiungibile (finale o staging completo, etichetta riportata), con dipendenze identità/profilo, supera codec/Replay e ricostruzione al proprio checkpoint. Non richiede che sia selezionata da CURRENT e non prova che copra gli ultimi successi. Inode orfani non raggiungibili non bastano; coppia incompleta o CRC completo invalido non passa. Questa è diagnosi di esistenza, mai autorizzazione all'avvio o prova isolata del superamento AC-016.

**P2(I)** è vero soltanto se CURRENT effettivo è leggibile/valido con i controlli reali, seleziona la coppia esatta valida e il recovery combinato autorizzato ricostruisce il committed richiesto senza perdere successi garantiti, hard state o risultati M11. Devono passare identità/config v2, hash/base/termS, ordine e legalità WAL, suffisso e tutti gli invarianti sotto. Nessun altro manifest viene sintetizzato per P2. CURRENT.tmp, archivio B, staging e massimo ordinale non sono fallback. Per definizione P2 implica P1.

Il riferimento esterno conserva successi confermati, fatti di commit legalmente stabiliti e barriere locali note, indipendentemente dalle scelte di crash. Lo stato atteso si valuta al checkpoint committed recuperato legale, includendo eventuali operazioni unknown legittimamente coperte, non applicando C+1..N e non imponendo uguaglianza con il solo LastApplied pre-crash. Prima del ritorno recovery nuovo A=L=C; snapshot <=S non riapplicato. Termine/voto finali garantiti non regrediscono; ogni client/sequence/fingerprint/kind/risultato/indice CAS originale, KV/presenza/byte logici e raw suffix necessario sono confrontati. Nessun quorum dedotto da file di un nodo. Inventario/quote/permessi/nlink e policy tail reali restano condizioni, non vengono allentati per gli alias o i frammenti del generatore.

| Risultato | Classificazione obbligatoria |
|---|---|
| P1=true, P2=true, invarianti verificati | Evidenza positiva per quell'immagine/profilo; non chiude da sola T-016 |
| P1=true, P2=false | Esistenza positiva, recovery/durabilità autorevole **non superati**; il rifiuto corretto è solo fail-closed |
| P1=false, P2=false | Nessuna generazione recuperabile nell'immagine: proprietà letterale AC-016 non soddisfatta per il profilo/caso |
| P1=false, P2=true | Contraddizione dell'oracolo: errore del test/adattatore, mai risultato lecito |
| Calcolo non terminato/budget esaurito/concordanza non verificata | INCONCLUSIVE, non PASS; motivo e immagine conservati, nessuna semantica lasciata indefinita |

Non si riduce AC-016. Nei due profili si riportano gli stessi predicati: un controesempio non viene convertito in PASS cambiando etichetta. **Profilo A:** un'immagine ammessa con P1/P2 falso o invariante violato è un controesempio alla proprietà sotto le ipotesi A; blocca la relativa accettazione. PASS vale solo per copertura e ipotesi registrate, mai per APFS fisico. **Profilo B:** un controesempio dovuto alle associazioni aggiuntive B evidenzia dipendenza dalla crash-atomicità non dimostrata; è esplorativo rispetto all'hardware, ma resta P1/P2 negativo nel report, non evidenza positiva T-016. Se la stessa violazione è ammessa anche in A o viola invarianti comuni, non viene degradata a semplice sensibilità.

Distinguere inoltre: generatore che produce un'immagine fuori relazione/checkpoint → failure del contratto del modello; oracle che accetta fallback/speculative/perdita CAS → failure dell'oracolo; test negativo che rileva correttamente una violazione → test oracle positivo **ma proprietà dell'immagine negativa**. Il caso noto previsto in B «CURRENT assente con vecchia generazione valida» ha P1=true/P2=false: mostra il limite della garanzia condizionata, non un guasto APFS provato. Nessuna futura chiusura T-016 può essere dedotta ignorando tali risultati o sommando i PASS dei soli controlli negativi. Accettazione integrale resta riesame separato sui requisiti originali, scope e risultati; qui non si sceglie un nuovo guasto fisico supportato.

L'oracolo non usa r/a/b/c/q per decidere validità o dati attesi: legge solo l'immagine, i controlli di recovery effettivi e la storia esterna. Riutilizza ValidateManifest/DecodeSnapshot/wal.Replay/RecoverCommitted. Un adattatore di lettura deve conservare rigorosamente identità, permessi, nlink, enumerazione per pathname e contabilità effettive; il namespace viene percorso per nomi, senza deduplicare silenziosamente gli alias per rientrare nella quota. Confronto con OpenSnapshotSessions reale su copie temporanee per tutte le immagini materializzabili, registrando eventuale sola tail repair ammessa sulla copia. Per alias-directory astratti non materializzabili si usa la stessa semantica tramite adattatore verificato sui casi materializzabili, dichiarando che manca la prova reale di quel layout: nessuna costruzione vietata sul Mac, nessun esito hardware inventato. Mancata verifica di concordanza resta evidenza mancante, non esclusione dal dominio.

### Matrice dei test futuri e copertura — PLANNED / NOT RUN

Ogni caso salva profilo/versione, baseline, trace ordinate con ingressi/esiti primitivi, cut prima/dopo, checkpoint, scelte di sopravvivenza, mappa nome–inode, CURRENT osservato, P1/P2, stato atteso/recovered e prima divergenza. Replay non compie nuove scelte. Numero cutpoint, combinazioni considerate/ammesse/escluse con ragione, immagini distinte e byte-varianti esplorati sono contatori separati. Gli alias e gli errori composti non sono riduzioni implicite.

| Caso locale (non nuovo ID T) | Procedura futura / oracolo richiesto |
|---|---|
| Relazione dati | M-NS-01: n/m, zero/full/prefissi/buchi, CRC completo invalido mantenuto; nome assente con inode sincronizzato |
| Create/rename A/B | Tutte le coppie della tabella per q garantito/non garantito, v presente/assente; operazioni non entrate, interrotte, incerte |
| Composizione namespace | Tutte le 14 righe create/rename/Sync; immagini derivate dalla create, non scelta rename isolata |
| Primitive composte | Casi A–H Sync/Close/validazione; fsync success + Close failure non perde checkpoint |
| Cleanup | Ogni riga matrice, prima/dopo sei azioni; A/B/protected set identici; ticket/restart/stop/quarantena |
| CURRENT mancante | P1=true/P2=false con vecchia generazione valida, nessuna selezione B |
| CURRENT→generazione incompleta | P2=false, conteggio P1 indipendente dalle altre coppie valide |
| WAL necessario eliminato | Rifiuto e proprietà negativa; nessun repair/fallback che nasconda il danno |
| Hard state vecchio dopo barriera nuova | Termine/voto garantiti mancanti rilevati come controesempio |
| Rename promosso senza Sync | Rilevare alternative mancanti nel generatore, non soltanto decoder permissivo |
| Assenza sincronizzata risuscitata | Rifiuto dell'immagine fuori relazione; nessun PASS da errore generatore |
| File.Sync scambiata per DirSync | Negativo su nome perdibile nonostante byte garantiti |
| DirSync scambiata per File.Sync | Negativo su contenuto non garantito nonostante nome garantito |
| Close failure scambiata per Sync failure | Negativo sul checkpoint già acquisito, esito composto comunque fallito |
| Speculativa applicata | Rilevare KV/sessione extra oltre C, non attribuire commit dalla presenza |
| Risultato CAS perso | Differenza client/sequence/fingerprint/kind/risultato/indice anche se KV uguale |
| Fallback automatico B | Rilevare selezione vietata con CURRENT invalido; non sostituire P2 con P1 |
| Replay/limiti/concordanza | Prima divergenza, stessi risultati/scelte, budget inconclusive, reader reale su copie, alias astratti dichiarati |

Dominio finito non significa enumerazione economica: il prodotto delle scelte byte di M-NS-01 può essere enorme. Riduzioni richiedono equivalenza motivata rispetto agli oracle e devono conservare ogni classe di failure pertinente; altrimenti registrare gli stati non esplorati e copertura parziale. Nessuna pretesa esaustiva se budget o riduzioni non provate lasciano casi. Restano i limiti M12 di tempo/eventi/evidenza, timeout espliciti, dati piccoli; nessun benchmark o carico SSD richiesto. Gli esperimenti di processo/file precedenti restano diversi dal modello astratto, tutti diversi da crash OS/power loss reali.

### Registro aggiornato e stato finale M.1a

| Decisione | Regola revisionata / alternative conservate | Dipendenze e rischio | Giudizio tecnico / stato |
|---|---|---|---|
| M-NS-01 | Relazione dati originale preservata, non all/synced globale; barriere e nomi distinti | Composizione 02/03 esplicita; costo combinatorio e nessuna garanzia hardware | APPROVE come proposta astratta; PROPOSED / PENDING APPROVAL |
| M-NS-02 | Profili MNS-A-v1 e MNS-B-v1; relazioni e tabella finite, create/in-flight/unknown/alias e checkpoint espliciti | 01 per contenuti/inode, 03 per primitive; B inviluppo ipotetico, non insieme certificato APFS | APPROVE tecnicamente nella revisione; PROPOSED / PENDING APPROVAL |
| M-NS-03 | Sync/Close/validazione/esito aggregato separati, cleanup causale senza undo di barriere riuscite | 01/02 e H.1/J; errore operativo può coesistere con effetti durevoli e blocca progresso | APPROVE tecnicamente nella revisione; PROPOSED / PENDING APPROVAL |

Ogni combinazione nel dominio è ammessa dalle relazioni oppure esclusa con le ragioni dichiarate; assunzioni esterne (filesystem arbitrario, operazioni non modellate, corruzioni estranee) sono fuori perimetro esplicito, non buchi nascosti. **Nessun caso UNSPECIFIED rimane nel perimetro scelto.** I tre gap M.1 sono chiusi nella **proposta**: sensibilità nome–inode, primitive composte e distinzione fra test del modello e proprietà P1/P2. Non si richiede una decisione nuova su fallback o una modifica AC-016. Resta necessaria approvazione esplicita di tutte le tre decisioni e dei profili; nessun giudizio tecnico è una ratifica umana.

**MODEL PROPOSAL READY FOR HUMAN APPROVAL.** Gate 1 M: MODEL SPECIFICATION APPROVAL REQUIRED (approvazione pendente, non lacuna di specifica); Gate 2 NOT STARTED; M13 PARTIALLY COMPLETED. C-01 conformità esistente confermata; C-02/OQ-01 e C-03 CONDITIONALLY READY. T-015/T-016/T-026 completi OPEN/PARTIAL; T-016 non superato, residuo astratto non implementato. M14 non iniziata, nessuna GC runtime o modifica L.3.

Verifiche M.1a soltanto documentali: lettura e revisione semantica, controllo link/anchor/tabelle/fence/ID/versioni/literal tecnici IT/EN, diff/perimetro e preservazione del testo M-NS-01. Non eseguiti codice di modello, enumerazioni, test crash o altri Go test, build/vet/race, cluster, benchmark, unlink o attività intensive. Le matrici sono tutte PLANNED / NOT RUN. Modificati esclusivamente questi due documenti; README, ADR, roadmap, criteri, codice, fixture e dipendenze invariati. HEAD resta `0e77abe`, nessun commit/reset/clean. Budget aggiuntivo **0 €**, offline, nessun servizio a pagamento o processo lasciato attivo. Fermata alla documentazione e al registro, senza Gate 2.
