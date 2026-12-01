# M13 Fase M.2 — Modello astratto snapshot/namespace

[Indice](README.md) · [English](../en/milestone-m13-snapshot-namespace-model-implementation.md) · [Contratto ratificato M.1a](milestone-m13-snapshot-namespace-crash-model.md)

1 dicembre 2026. **SNAPSHOT/NAMESPACE MODEL PHASE COMPLETED**, nel significato di implementazione del modello e verifica limitata descritta sotto. **Non significa che P1/P2 siano vere per tutte le immagini ammesse**: sono conservati controesempi autorevoli negativi. M13 complessiva **PARTIALLY COMPLETED**; T-016 completo non superato. Nessuna certificazione macOS/APFS.

## Stato iniziale, audit e ratifica

L'incarico citava `0e77abe`; la baseline effettivamente verificata è `03c5489`, `docs(storage): finalize proposed snapshot namespace crash semantics`, con M.1a già inclusa. Seguono `0e77abe`, `cea50ad`, `f6e2b05`, `abd3dcf`. Il contesto di ripresa riportava ancora i due documenti M.1a locali: il diff rispetto alla baseline effettiva distingue quelle appendici preesistenti dalle sole aggiunte di ratifica M.2. Nessun reset/clean o sovrascrittura di lavoro estraneo. Gli stati PROPOSED/PENDING APPROVAL nel resoconto storico M/M.1a restano storici, come indicato dalla nuova nota iniziale.

Riesaminati i documenti IT/EN M.1a, roadmap, fault injection, testing strategy, requisiti e criteri originali, ADR-005/ADR-010 con emendamenti ACCEPTED, C-01/C-02/OQ-01/C-03, matrice residui M13 e contratti B–L.3. Verificati M12, codec, adapter macOS, selezione CURRENT e recovery combinato, InstallSnapshot, compaction/switch G, H.1/J, K e trigger L.3. Le evidenze storiche non sono contate come nuove prove del modello.

La ratifica esplicita del responsabile è registrata nei due documenti del contratto e qui, senza riscrivere gli ADR approvati:

| Decisione | Stato individuale | Contenuto ratificato |
|---|---|---|
| M-NS-01 | **ACCEPTED** | Prefisso sincronizzato invariabile; lunghezza `n..m`; byte non garantiti scritto/zero, indipendenti per oggetto; new-file/append-only |
| M-NS-02 | **ACCEPTED** | Relazioni esatte A/B della revisione M.1a, create q, rename interrotte/incerte, alias nome–inode e checkpoint parent |
| M-NS-03 | **ACCEPTED** | Primitive e composto separati; checkpoint non annullati da Close/validazione; cleanup causale H.1/J e quarantena |
| MNS-COMMON-v1 / MNS-A-v1 / MNS-B-v1 | **Specifiche astratte approvate** | Nessuna versione persistente nuova, garanzia fisica o modifica della policy |

**Gate 1: MODEL CONTRACT VERIFIED**, prima dell'implementazione. Relazione byte completa; A/B implementabili; ingressi/esiti distinguibili; Sync riuscita non nascosta; parent/inode/alias definiti; P1/P2 verificabili; esclusioni contrattuali esplicite; nessun UNSPECIFIED nel dominio approvato; estensione versionata possibile senza reinterpretare eventi M12 e senza nuovi formati nodo. Non è stato necessario cambiare le tre scelte ratificate.

## Architettura e compatibilità M12

L'estensione è in `internal/faultsim/`: [tipi](../../internal/faultsim/namespace_types.go), [stato e crash](../../internal/faultsim/namespace_state.go), [esecuzione/replay](../../internal/faultsim/namespace_runner.go), [witness search](../../internal/faultsim/namespace_explore.go), [oracolo](../../internal/faultsim/namespace_oracle.go) e [test](../../internal/faultsim/namespace_test.go).

Riusa Trace, digest, decoder JSON rigoroso, identificazione della revisione, errori/bound e confronto della prima divergenza M12. La sola modifica a `runner.go` estrae quel confronto in una funzione comune, conservando il testo e l'indice dell'errore. Gli eventi WAL v1, PRNG/draw tape, seed, ordinamento, parser, CLI e fixture M12 restano invariati. Nuovo envelope `manifest_version=2`, harness `quorumkv-m13-namespace-v1`, profili espliciti, nessun default APFS. Il seed è registrato; le scelte nuove sono assegnazioni esplicite deterministiche, non nuovi draw nel PRNG v1.

Ogni inode ha identità/tipo/parent/permessi e dati visibili propri; ogni directory ha mappa visibile, checkpoint durevole e operazioni pendenti ordinate. Separati lunghezza sincronizzata, namespace, syscall attiva, errori noti/incerti, pubblicazione, apertura/adozione writer, chiusura vecchio writer, handoff core, terminale, piano/rivalidazione/retirement e pin/writer/pubblicazioni sintetici. Gli oggetti iniziali sono sincronizzati. Le acquisizioni sono eventi seriali dell'harness, non prova di un fence runtime né di quorum.

Il modello non apre listener e non invoca l'esecutore GC. Non implementa un nuovo Store, codec o interprete dei comandi. I filesystem reali compaiono solo nelle copie temporanee per confronto; il resto avviene in memoria.

## Byte, namespace e primitive

`SystemCrashModel`: per file `n<=length<=m`, prefisso `w[:n]` conservato; ogni byte successivo conservato oppure zero. Scelte di lunghezza e buchi indipendenti per inode; nessuna sovrascrittura in-place. Anche una rappresentazione completa con CRC invalido viene decodificata e registrata negativa. Una tail incompleta ammessa da Replay è distinta e può essere riparata soltanto sulla copia reale, dalla policy esistente; nessun repair del frame completo invalido.

File.Sync fissa solo byte/lunghezza. DirSync fissa l'intera mappa visibile della directory e assorbe le operazioni precedenti su quel parent; non sincronizza i figli. Le successive operazioni toccano solo i loro nomi. Close e validazione non aggiungono barriere. Il pool può conservare inode orfani: non bastano per P1.

Per rename stesso-parent `s=u,t=v`, q proviene dal checkpoint o dalla create pendente. In A, r=0 dà `(q?u:-,v)`, r=1 dà `(-,u)`. In B: `src=u` soltanto se q=1 e a=0; `dst=u` se c=1, altrimenti `-` se b=1, altrimenti v; b=0 se v manca. Dopo DirSync riuscita resta soltanto `(-,u)`. Un'installazione della destinazione non richiede la sopravvivenza del vecchio nome sorgente. Nessun inode o byte viene inventato dal rename.

Alias di directory condividono figli e unico parent-inode; non sono copie. Il link count dei regolari conta dentry distinte, mentre quota e visita dei percorsi contano anche i pathname attraverso alias. Il reader non riceve un nuovo vincolo nlink sulle directory. Alias astratti non sono materializzati con hardlink: il risultato lo dichiara espressamente.

`ProcessCrash` conserva byte/nomi delle operazioni completate senza imporre Sync; write attiva zero/prefisso/tutto e rename attiva prima/dopo. Non usa i frammenti B. Create incerta ramifica allocazione/non allocazione; un riferimento sopravvissuto richiede un inode allocato. Sync ignota ramifica checkpoint completato/non completato come fatto condizionato, senza renderlo una conferma del chiamante. Nessuna nuova I/O dopo esito incerto; Close di rilascio ammessa dopo errore noto.

La traccia distingue invoke/result/state, call ID, Sync, Close, validazione e risultato aggregato. Il risultato di recovery resta distinto dall'esito operativo: può esserci CURRENT durevole con composto fallito e owner inutilizzabile.

| Matrice | Verifica eseguita |
|---|---|
| A | Sync/Close riuscite, checkpoint conservato |
| B | Sync riuscita + Close fallita o ignota; checkpoint conservato, operazione negativa/incerta |
| C | Sync fallita: nessun nuovo minimo garantito, sopravvivenza facoltativa ancora possibile |
| D | Sync ignota: entrambi i rami; niente prosecuzione |
| E | Errore prima della Sync, nessuna Sync inventata |
| F | Unlink riuscito, errore prima della barriera; presenza/assenza ammesse |
| G | DirSync riuscita, errore seguente; assenza garantita e quarantena |
| H | Sync/Close riuscite, validazione fallita; checkpoint conservato, nessun successo composto |

## Cleanup e protezioni

Il predicato astratto riproduce le condizioni matematiche H.1: A da CURRENT valida, B più alta qualificata precedente, G coperta, confronto di snapshot ricostruito, hard state e suffisso raw anche speculativo, nessuna tail incompleta, controlli presenti, niente staging/nomi sconosciuti/alias, al massimo tre generazioni. Nessun nuovo fallback B.

Il piano richiede inventario dei riferimenti conosciuto e assenza di writer/pubblicazione incompatibili. Rivalidazione confronta immagine e riferimenti; retirement ripete il controllo, esclude protected set e pin della generazione **o dei suoi file**. Pin acquisiti dopo il piano invalidano il piano; dopo retirement non possono acquisire la candidata o i figli, anche già unlinked. Nessuna capacità di cancellazione reale viene prodotta.

Ordine obbligatorio: `unlink G/wal → Sync G → unlink G/snapshot → Sync G → rmdir G → Sync root`. Il secondo unlink richiede l'assenza WAL già sincronizzata; rmdir richiede contenuto vuoto anche nel checkpoint. Prima delle barriere sopravvive presenza/assenza pertinente; dopo non ricompaiono WAL, snapshot o G. Se rmdir non sopravvive, G riappare vuota. A/B e controlli restano integri. Errore stop/quarantena; dopo restart nessun vecchio retirement è riutilizzabile e nessuna ripresa automatica viene avviata. Le condizioni K dei tre nodi fermi/tre LOCK restano nel codice esistente: una root astratta non le prova nuovamente.

## P1, P2 e oracolo indipendente

P1 richiede identità/config v2 e almeno una generazione finale o staging riconosciuta e raggiungibile, coppia completa privata, codec/Replay e recovery al proprio checkpoint. Non richiede copertura degli ultimi successi. Finali e staging sono elencati separatamente. P2 legge **CURRENT effettivo**, checksum/hash/base/termS e coppia selezionata; nessuna riscrittura del manifest, scelta del massimo ordinale o fallback.

L'oracolo riceve immagine e storia esterna, non q/r/a/b/c. Usa `ValidateManifest`, `SealSessionIdentity`, `DecodeSnapshot`, `wal.Replay`, `snapshot.RecoverCommitted`, applier M02 e Capture/EncodeSnapshot. La storia nota contiene PUT, DELETE, CAS riuscita/fallita, retry CAS con risultato originale, read/noop e suffisso speculativo. KV, byte logici, ogni client/sequence/fingerprint/kind/risultato/indice sono confrontati sull'immagine canonica; un golden manuale verifica x=D, y assente, cinque sessioni, CAS e DELETE originali e fingerprint CAS fissato indipendentemente. Il replay applica solo fino a C, con `LastApplied=ScheduledApplyIndex=C`; confronto raw del suffisso C+1..N, niente doppio apply o quorum inferito.

Un secondo scenario cattura S=6 e poi rende noti tramite Sync termine 5/voto n3 e C=8/N=9 prima della preparazione finale. Il minimo esterno è fissato al ritorno di quella Sync e non dalle scelte di crash. Testati 54 tagli per ciascuna coppia profilo/modello; la nuova generazione include quei fatti, non soltanto lo stato a S.

`P2=>P1` è controllato. P1=true/P2=false resta negativo autorevole; P1=false/P2=false resta negativo materiale. Budget scaduto o storia attesa mancante è INCONCLUSIVE. Il replay controlla separatamente errori delle generazioni e primo errore; una fixture CRC non viene mascherata dalla sola dicitura generazione indisponibile.

[AC-016](acceptance-criteria.md) dice «Crash a ogni fase lascia almeno una generazione recuperabile»; [T-016](testing-strategy.md) richiede CURRENT e generazione per ogni caso. Il testo non decide espressamente se uno staging completo soddisfi AC-016: `acceptance_question_staging`, **questione di accettazione irrisolta**. Staging-only è P1=true/P2=false; nessun conteggio automatico come successo ufficiale e nessuna modifica al criterio.

## Replay, cutpoint e copertura

Il manifest contiene scenario/seed, versione/profili/piattaforma/toolchain/revisione, storia attesa e minimi esterni, trace con hash per evento, cut, primitive invocate/esiti, stato prima del crash con checkpoint byte/namespace e pendenti, scelte, immagine, CURRENT, P1/P2, stato logico, errori, esito operativo e hash. Replay non compie nuove scelte; prima divergenza di evento, poi confronto immagine/oracolo. Le fixture nuove sono [CURRENT assente B](../fixtures/m13-namespace-current-missing.json) e [CRC invalido A](../fixtures/m13-namespace-invalid-crc.json), entrambe P1=true/P2=false, risigillate e riprodotte nei test. Come M12, sono vincolate alla toolchain/piattaforma registrata; non sono formati del nodo.

Witness search deterministica per ciascun taglio, bound indipendente per taglio, callback con evidenza completa di ogni immagine. Non elimina duplicati come riduzione dello spazio; il confronto reale può riusare l'esito su un'immagine completa byte-identica. Nessuna equivalenza è presunta fra frammenti diversi.

| Scenario | Profilo / crash | Tagli previsti/coperti | Generate/esaminate | P2 negative | Non materializzabili |
|---|---|---:|---:|---:|---:|
| Pubblicazione | A / Process | 50/50 | 366/366 | 0 | 0 |
| Pubblicazione | A / System | 50/50 | 370/370 | 0 | 0 |
| Pubblicazione | B / Process | 50/50 | 382/382 | 0 | 0 |
| Pubblicazione | B / System | 50/50 | 394/394 | 12 | 9 |
| Cleanup | A / Process | 16/16 | 66/66 | 0 | 0 |
| Cleanup | A / System | 16/16 | 72/72 | 0 | 0 |
| Cleanup | B / Process | 16/16 | 66/66 | 0 | 0 |
| Cleanup | B / System | 16/16 | 72/72 | 0 | 0 |

Totale di queste otto ricerche: **1788 immagini/assegnazioni esaminate**, 264 configurazioni di taglio coperte, 0 eliminate per equivalenza, 0 witness pianificati omessi dal bound. I contatori includono duplicati: **non** sono 1788 stati distinti o l'universo completo. Pubblicazione: 46 immagini complete distinte materializzate e 2 immagini alias distinte solo astratte; cleanup: 4 immagini complete distinte materializzate. Le 9 occorrenze non materializzabili includono alias-directory con esito astratto positivo e alias di CURRENT rifiutati per nlink.

Bound: root unica, ≤3 identità generazione, ≤24 inode iniziali, ≤256 eventi, dati iniziali+write ≤64 KiB, riferimento ≤64 KiB, ≤32 entry, ≤16 immagini attese, ≤32 minimi esterni, profondità ≤8, visita ≤4096 percorsi, manifest ≤10 MiB. Search ≤64 witness/taglio; timeout test 45 s per contesto. Ricerca di assi singoli e alcune combinazioni multifile, **non prodotto cartesiano esaustivo**: tutte le combinazioni non campionate restano inesplorate, senza cardinalità globale dichiarata. Un test a bound 1 registra witness omessi, senza trasformarli in PASS. Solo il piccolo tail di tre byte non-zero è enumerato esattamente: 15 alternative di lunghezza/zero.

## Controesempi e controlli negativi

- **B aggiuntivo:** rimozione vecchio CURRENT senza installazione del nuovo, oppure alias CURRENT/CURRENT.tmp con nlink=2; P1=true/P2=false. Le 12 occorrenze restano `SENSITIVITY_COUNTEREXAMPLE`, non PASS. A confronto con le stesse scelte non-namespace deve passare prima di usare questa etichetta; failure comune non degradata a sensibilità. Fixture: cut 40, create call 30=1, rename call 40 mask=2, seed 13.
- **Comune A/B:** write WAL non sincronizzata; lunghezza completa con payload zero in parte non garantita produce CRC invalido. P1=true per altre generazioni, P2=false per quella selezionata, `FAIL`. Fixture A: cut 2, inode 18, lunghezza 512, zero offset 460; nessun frame riparato e nessuna entry rifiutata applicata. Il test copre anche due buchi non contigui, entrambi profili, e distingue tail incompleta/sopravvivenza completa. Non è una corruzione esterna inventata né un guasto APFS osservato.

Le proprietà autorevoli universali non sono dimostrate: il secondo caso è un controesempio ammesso anche in A. Non viene corretta la produzione o ristretta la relazione approvata per cancellarlo. Un test negativo che passa verifica il rilevamento, **non** la durabilità dell'immagine negativa.

| Controllo obbligatorio | Rilevamento |
|---|---|
| 1 CURRENT→generazione mancante | P2 false, P1 indipendente; reale rifiuta |
| 2 CURRENT→generazione incompleta | Coppia selezionata rifiutata |
| 3 WAL necessario eliminato | P2 false; protected WAL impedisce retirement |
| 4 Hard state regredito | Minimo esterno nuovo non soddisfatto anche con file decodificabili |
| 5 Rename promosso senza barriera | Relazioni A/B enumerate; immagine falsificata diverge dal replay |
| 6 Assenza sincronizzata risuscitata | Checkpoint conserva assenza; falsificazione rilevata |
| 7 File.Sync scambiata per DirSync | Nome perdibile con byte garantiti; falsificazione diverge |
| 8 DirSync scambiata per File.Sync | Nome garantito e byte perdibili; falsificazione diverge |
| 9 Close failure annulla Sync success | Checkpoint conservato; immagine falsa diverge |
| 10 Speculativa applicata | Stato ricostruito oltre C rifiutato dal confronto con storia esterna |
| 11 Risultato CAS perso | Sessione mancante rilevata a KV identico |
| 12 Fallback automatico B | B valida resta diagnostica P1; CURRENT invalido non passa P2 |

I controlli 5–9 confrontano anche il generatore/replay, oltre all'oracolo logico: quest'ultimo da solo non può provare che un'immagine è ammessa dalla relazione di sopravvivenza. Nessun bug intenzionale nella produzione.

## Verifiche effettive e correzioni

Eseguiti gofmt; `go vet -p=1 ./...`; build `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; test Namespace con output verbose; `go test -p=1 -count=1 ./...` per M01–M12 e M13 A–L.3; controlli v2, codec/snapshot/sessioni, fixture M12 salvata e due replay nuovi; verificatore canonico Python, dipendenze, diff e documenti IT/EN. Go 1.27.4, darwin/arm64; cache temporanea, GOMAXPROCS=2, rete dipendenze disabilitata. Le regressioni con listener hanno richiesto l'ambiente autorizzato per connessioni loopback; il primo tentativo limitato ha fallito `bind: operation not permitted`, non una proprietà storage.

Il primo race sull'intero faultsim ha raggiunto il timeout di 20 s della sola ricerca publication (nessuna race segnalata): non viene contato come PASS. Timeout per contesto portato a 45 s e verifica mirata `go test -race -p=1 ./internal/faultsim -run 'Namespace|SavedManifestFixtureReplay' -count=1`: **PASS**, 161,9 s. Nessuna soglia/garanzia del modello è cambiata per questo limite del test.

Confronto reale: tutte le immagini materializzabili distinte delle due witness search sono scritte in root temporanee 0700, file 0600, senza hardlink e senza riscrivere CURRENT. `OpenSnapshotSessions` più recovery/capture reali concordano su P2, stato logico, C/N/termine/voto e tail repair consentita. Le copie negative con dati CRC completi invalidi vengono rifiutate. Sono eseguiti anche confronti reali per i cinque negativi strutturali/hard-state e per i quattro witness WAL in entrambi i profili, oltre alla pubblicazione con minimi post-capture. Questo non costituisce crash del sistema: sono immagini sintetiche copiate con kernel vivo.

Problemi trovati e corretti nell'estensione: dipendenza IDENTITY anche in P1; allocazione/non allocazione di create ignota; conservazione del CRC error nella diagnostica; rifiuto delle tail incomplete nella qualificazione GC; vincolo del secondo unlink/rmdir ai checkpoint; pin sui figli oltre che sulla directory; separazione errore operativo/risultato P2; rilevamento di replay risigillato alterato. Il modello non introduce correzioni ai percorsi di produzione. Non risultano divergenze reali sulle immagini materializzate; rimangono i controesempi e i limiti dichiarati, non eliminati dalle verifiche.

## Gate finali, residui e perimetro

| Elemento | Stato finale |
|---|---|
| Gate 1 | MODEL CONTRACT VERIFIED; tre decisioni e tre profili ACCEPTED nel perimetro astratto |
| Gate 2 | Implementazione e verifiche limitate completate; risultati P1/P2 negativi conservati; nessuna prova universale di durabilità |
| Fase M.2 | SNAPSHOT/NAMESPACE MODEL PHASE COMPLETED per il modello e i controlli documentati |
| M13 complessiva | PARTIALLY COMPLETED |
| C-01/OQ-05 | Conformità esistente confermata; formati/fixture canoniche originali invariati |
| C-02/OQ-01 | CONDITIONALLY READY complessivo; nuove evidenze astratte e reali su copie, nessuna durabilità hardware verificata |
| C-03 | CONDITIONALLY READY complessivo; conservazione/sessioni e ordinamento verificati nel perimetro; nessuna nuova chiusura distribuita |
| T-015 | OPEN/PARTIAL complessivo, evidenze precedenti conservate |
| T-016/AC-016 | OPEN/PARTIAL; ricerca limitata, controesempi A/B, staging acceptance irrisolta; nessun completamento ufficiale |
| T-026 | OPEN/PARTIAL; nessuna nuova misura RAM/CPU/SSD o report benchmark sostitutivo |
| M14 | NOT STARTED |

Nessuna nuova scelta M-NS richiesta per eseguire il modello. Prima di un'eventuale accettazione integrale restano da valutare la domanda ufficiale sullo staging, i controesempi comuni e di sensibilità, ulteriori combinazioni non esplorate o equivalenze dimostrate e le evidenze fisiche mancanti. Non sono autorizzati fallback, cambi dei formati, riduzione dei guasti dichiarati supportati o garanzie APFS per risolverli automaticamente. Le attività successive richiedono un incarico distinto: qui si fermano modello, test e relazioni.

Git finale HEAD `03c5489`, nessun commit effettuato. Modifiche: sei file namespace in faultsim, confronto condiviso in runner, due nuove fixture replay, queste due relazioni IT/EN e due note di ratifica nei documenti M.1a. ADR, roadmap, criteri ufficiali, dipendenze, fixture precedenti, codec, startup, API client, H.1/J, GC runtime e trigger L.3 invariati. Nessun cluster lasciato attivo.

Budget aggiuntivo **0 €**: dati piccoli prevalentemente in memoria, copie temporanee limitate, nessun servizio, download, cloud, container/VM/GPU, benchmark massivo, crash OS o interruzione fisica dell'alimentazione. Le verifiche non misurano il comportamento fisico di APFS/SSD. Fermata dopo queste relazioni, senza commit Git.
