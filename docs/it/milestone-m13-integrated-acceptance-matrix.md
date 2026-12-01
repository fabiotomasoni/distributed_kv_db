# M13 Fase N — Matrice di accettazione integrata

[Indice](README.md) · [English](../en/milestone-m13-integrated-acceptance-matrix.md) · [Reporting M.5](milestone-m13-ac016-acceptance-reporting.md)

1 dicembre 2026. **Gate 1: INTEGRATED ACCEPTANCE TESTING AUTHORIZED**, per il sottoinsieme controllato sotto definito. Matrice redatta prima di nuovo codice/scenari N. Non è accettazione integrale M13 o autorizzazione a modificare recovery/modelli.

## Baseline e fonti

Git iniziale pulito; HEAD `714ae73` (`test(storage): add multi-axis AC-016 acceptance reporting`), preceduto da `87dbcf2`, `d9652a5`, `e536cd6`, `03c5489`. M.5 è registrata e verificabile; nessuna modifica estranea. M.2/M.3/M.4/M.5 e relative fixture preservati; nessun reset, clean o commit dell'agente.

Fonti normative: [roadmap](implementation-roadmap.md), [requisiti](requirements.md), [criteri](acceptance-criteria.md), [test](testing-strategy.md), [modello guasti](failure-model.md), [storage/recovery](storage-and-recovery.md), [contratto macOS](macos-storage-contract.md), [fault injection](fault-injection.md), [audit C-01/C-02/C-03](architecture-review.md), ADR-005/010 con H.1/J e chiarimenti ACCEPTED. Fonti d'evidenza: relazioni A–K, L.3, M.2–M.5 IT/EN, matrice L IT/EN, test/codice snapshot, InstallSnapshot, node, trigger, lifecycle K, MNS e reporting. Le righe storiche L “trigger non implementato”/“modello mancante” sono superate da L.3/M.2; non sono obblighi riaperti.

## CRC-A13: otto risposte di ammissibilità

1. La fixture salvata cut2 è una write sulla WAL attiva, non contiene da sola una sequenza pubblicazione/cleanup. Non prova un arresto dell'intero ciclo. È però pertinente al **sottocaso di rifiuto** ufficiale: failure-model **F-13 — Restart; CRC errato**, collegato a **T-013/T-016**, e pre-m13-review, matrice **T-015/T-016: checksum/troncamento → rifiuto senza stato parziale**. Questa mappatura non è un PASS del normale recovery da generazione pubblicata.
2. Il frame completo invalido è ammesso da M-NS-01 nel SystemCrashModel A e B: zero in byte non garantito, non bit rot esterno introdotto per escludere l'immagine. Non è immagine della normale ProcessCrash con write completa e byte originali conservati.
3. La sola clausola letterale AC-016, chiarita AC16-01, richiede finale qualificata: P1-finale vera tramite gen-1/gen-2. Esistenza positiva per l'immagine; nessun completamento del criterio dal solo caso.
4. Recovery autorevole e conservazione della storia sono contratti distinti: storage-and-recovery, “Recovery”, FR-013/014, NFR-003/AC-023 e C-02/C-03. P1-finale non li sostituisce.
5. **Il rifiuto è prescritto** per il frame completo con CRC errato: storage-and-recovery “Directory… WAL” e “WAL e recovery locali”, F-13. Nessun salto-record/repair/fallback; disponibilità soltanto con altri peer sani ove presenti. Non è richiesto startup riuscito di quella directory corrotta. La garanzia di durabilità testata riguarda ProcessCrash con maggioranza persistente recuperabile/directory integre, non P2 universale su immagini SystemCrashModel.
6. Prefisso `[0,436)` intatto, `[436,512)` incerto, byte460 0x7b→0, CRC 0x9120ae07 contro 0x6315c9ea; frame hard-state term5/voto n3 non garantiti. C6/N9/term4/voto n2 e KV/sessioni sono materialmente conservati (M.3). Ciò è sufficiente al solo testimone di esistenza, non prova del percorso ordinario.
7. **P2 resta falsa**, recovery ordinario non disponibile su quell'immagine, FAIL per quella proprietà. Il controllo del rifiuto è positivo; assenza di safety violation confermata non è un PASS di recuperabilità. La storia non viene servita né promossa da un archivio. Nessuna perdita globale Raft/quorum inferita da una root.
8. Nessun obbligo espresso richiede ignorare il CRC per chiudere T-016 e nessuna violazione di garanzia sincronizzata è dimostrata: non emerge un blocker di correctness che vieti il ciclo con directory integre. La proprietà più forte “P2 sempre vera per ogni immagine A/B” resta contraddetta, non accettata né necessaria come nuova garanzia fisica. Se fosse richiesta in futuro, servirebbe una decisione/design distinta; i test N non la risolvono.

Il reporting M.5 di default lascia CRC-A13 diagnostico in assenza di membership fornita: qui la fonte F-13 è esplicitata per la **reazione di errore**, non si modifica il reporter né si riscrive il manifest. Si mantengono separati dominio di rifiuto e dominio del ciclo nominale.

## Requisiti originali ancora aperti prima del Gate 2

VERIFIED riguarda il sottoinsieme nominato, PARTIAL/OPEN il requisito completo; BLOCKED è riservato a prerequisito mancante. Ogni riga mantiene il proprio identificatore originale.

| ID / fonte | Proprietà e milestone | Evidenza già disponibile | Mancanza / controesempio | Stato iniziale | Prossima verifica / condizione precisa di chiusura |
|---|---|---|---|---|---|
| FR-015 / requirements | Snapshot mappa/sessioni/S/term/config, M13 | A–G/K: codec, cattura/restore, RPC e catch-up | Collegamento trigger→sorgente pubblicata→installazione nel ciclo scelto | PARTIAL | Collegare immagine e suffisso a conferme reali; stato/sessioni e hash coerenti dopo catch-up |
| AC-015 / acceptance-criteria | Stesso stato e dedup via InstallSnapshot, M13 | E/F/G/K: chunk, ACK perso, termine/epoch | Accettazione integrata nominata; non cancellare WAL per forzare lag | PARTIAL | Confrontare hash/sessioni/indici, retry CAS originali nel percorso controllato |
| T-015 / testing-strategy | Follower molto arretrato, retry chunk e cambio termine, M13 | E/F/K casi letterali; G apply/epoch, L.3 catch-up da soglia | Casi letterali non mancanti artificialmente; manca consolidamento ciclo | PARTIAL / completo OPEN | Mappare ogni sottocaso pre-M13 a prove nominate e rieseguire regressioni pertinenti; dichiarare scope operativo |
| FR-016 / requirements | Eliminare vecchio WAL solo dopo snapshot durevole, storage limitato, M13 | D/G pubblicazione, H.1/K cleanup, L.3 trigger | Lifecycle completo/spazio e ammissibilità di G dopo nuova compaction | PARTIAL | Provare ordine/suffisso e cap; cancellare solo G effettivamente eleggibile, rifiuto altrimenti; accettazione bounded-storage ancora separata |
| AC-016 / acceptance-criteria + AC16-01/02/03 | Esistenza finale qualificata ai tagli richiesti, distinta da P2, M13 | B–K, M.2 witness, M.5 tre assi e domini | Copertura limitata; CRC e B negativi autorevoli non cancellati | PARTIAL / completo OPEN | Matrice per taglio/modello/immagine, testimoni finali e separate verifiche recovery/safety; nessun verdetto globale dal solo ciclo |
| T-016 / testing-strategy | Ogni taglio pubblicazione/cleanup; CURRENT e generazione per caso, M13 | B/G/H/K cut, L.3 process exit, M.2/M.3/M.5 | Combinazioni non esplorate, ciclo/cut integrati e limiti A/B | PARTIAL / completo OPEN | Documentare ogni evidenza specifica; preservare falsi P2; chiudere soltanto il dominio verificato, non SystemCrashModel universale |
| NFR-006 / requirements | Cap logici/code/disco; RAM/CPU, M13/M15 | Cap M01–M12/A–K, riserve e quote L.3 | Spazio nel ciclo e ammissibilità cleanup da verificare; risorse generali non misurate | PARTIAL | Quote e picco storage M13; report RAM/CPU M15, nessun benchmark anticipato |
| AC-026 / acceptance-criteria | Errori deterministici e profilo risorse/spazio, M13/M15 | Cap/riserve/varianti quota H/K/L.3 | Prima/durante/dopo ciclo e report completo | PARTIAL | Registrare byte logici ai punti osservabili e rifiuti; non chiamarli allocazione SSD o RSS/CPU |
| T-026 / testing-strategy | Dataset/code/disco simulato; errori/RSS/CPU/spazio massimo | Suite quote componenti/K/L.3 | Interazioni ciclo e misure successive | PARTIAL / completo OPEN | Rieseguire quote finite pertinenti, riportare misure disponibili e mancanti separatamente |
| C-02/OQ-01 / architecture-review E | Lock/Sync/rename e recovery locale, M13 | Primitive M03, A–K, modelli M.2 e reporting | Lifecycle finale; nessuna prova hardware OS/power loss | PARTIAL / CONDITIONALLY READY | Evidenze nominate per contratto dichiarato; non imporre test fisici esclusi né dichiararli superati |
| C-03 / architecture-review E | Handoff/backlog/sessioni/epoch e gate successivi | M07/M10/M11, A–K/L.3, M.2–M.5 | Accettazione integrata M13; checker generale M14 | PARTIAL / CONDITIONALLY READY | Verificare ciclo senza rewind/doppio apply; lasciare obblighi M14 al loro gate |
| storage-and-recovery, Compaction e spazio | Soglia, progresso applied, un tentativo, cooldown, M13 | L.2 ACCEPTED/L.3 implementato/verificato | Interazione in ciclo combinato | VERIFIED componente / PARTIAL integrato | Override ridotti già consentiti, clock controllato, terminale e no seconda admission indebita |
| implementation-roadmap M13/Gate | Versione completa con storage limitato e lifecycle supportato | C/F/G/L.3 espliciti, K test-only | Accettazione operativa e misura aggregata non inferibili da test-only | PARTIAL | Accettare perimetro supportato con evidenze complete; nessun nuovo flag/GC runtime imposto |

C-01/OQ-05: conformità esistente VERIFIED/confermata, nessun requisito di nuovo formato. FR-008/011/013/014 e T-008/011/013/014/018/023 restano dipendenze già verificate nei perimetri precedenti, non milestone riaperte; loro parti snapshot/recovery sono controllate in N. NFR-001/002 e T-021/022/024/030/031 generali restano M14; misure comparative T-025 e RAM/CPU complete M15.

## Cinque casi e modelli: dati da preservare

| Caso | Dominio e ipotesi | P1-materiale / P1-finale / P2 | Safety / materializzabilità | Valore diagnostico e limite |
|---|---|---|---|---|
| CRC-A13 | F-13 rifiuto T-013/T-016; SystemCrashModel A e B, non ProcessCrash nominale | true / true / false | Nessuna violazione confermata; copia reale rifiutata M.3 | Finale esiste, normale recovery bloccato; no repair |
| CURRENT-B13 | Tagli current.rename B, extra associazioni prima root Sync | true / true / false | Fail-closed reale su immagine copiata; possibilità fisica APFS non provata | Non è perdita dimostrata del cluster né successo startup |
| ALIAS-CURRENT-B13 | Stessi tagli B; nlink regolare2 | true / true / false | Solo astratto, nessun hardlink materializzato | Rifiuto corretto, negativo autorevole conservato |
| ALIAS-DIR-B13 | generation.rename B; figli condivisi | true / true / true | Positivo astratto, layout non materializzato | Non tutti gli alias sono negativi; nessuna prova APFS |
| STAGING-ONLY | Sonda fuori traccia ufficiale, non crash raggiungibile dimostrato | true / false / false | Nessun nuovo stato scorretto restituito; prova limitata | Verifica classificatore, non FAIL globale AC-016 |

P2 ⇒ P1-finale ⇒ P1-materiale; nessuna implicazione inversa. Una verifica fail-closed è positiva per il rifiuto, non per recuperabilità. Process exit con kernel vivo non è power loss; shutdown controllato non è neppure un kill di processo. Questi tipi di evidenza rimangono separati.

## Decisione Gate 1 e piano autorizzato

**INTEGRATED ACCEPTANCE TESTING AUTHORIZED.** Base M.5 verificabile e nessuna modifica estranea; proprietà del sottoinsieme e reazioni agli errori definite dai contratti. Autorizzati soltanto test nuovi del ciclo controllato su root integre v2, massimo tre nodi posseduti dall'harness K, trigger L.3 e InstallSnapshot esistenti, failover e shutdown/restart C/F. Sono verifiche di integrazione finite, non una sostituzione dei cut SystemCrashModel o dei negativi.

Prima di qualsiasi delete, verificare H.1/J/K: stop/join tre nodi, nessuna RPC/writer/reader residua, tre LOCK esistenti, A/B valide e G coperta, dipendenze e inventario rivalidati. **Se non c'è G qualificata o B, nessuna cancellazione**: sottoscenario GC OPEN/PARTIAL, con rifiuto documentato. Non costruire generazioni o riscrivere metadati per forzare l'eleggibilità. La suite K già disponibile resta evidenza distinta del cleanup riuscito e degli errori/quarantena.

Per ogni taglio mantenere componenti e primitive della matrice pre-M13: snapshot/WAL write-Sync-Close-validation, staging DirSync, generation.rename/rootSync, CURRENT.tmp e relative Sync, current.rename/rootSync, handoff, sei passi cleanup. La relazione ciclo N distinguerà dati nuovi da regressioni e dalle 1788 assegnazioni M.2. Non è previsto un PASS collettivo non dimostrato.

Budget aggiuntivo **0 €**, nessun cloud/benchmark/stress/crash OS; dataset piccoli, clock controllato, timeout, seed del carico e trace delle osservazioni. Nessuna modifica a codec, WAL/recovery, publisher, trigger, GC policy, modelli o reporting. M13 resta PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN/PARTIAL. Esito Gate 2 e Git finale sono riportati sotto e nella relazione collegata.

## Esito successivo Gate 2 — evidenze N

[Relazione del ciclo](milestone-m13-integrated-cycle-verification.md). **M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED.** Due ripetizioni native, controllo finale e race mirato positivi: trigger→pubblicazione→handoff→InstallSnapshot/catch-up→failover→shutdown/recovery→GC K effettivamente ammissibile→restart. KV/sessioni completi e risultati CAS originali preservati, sei operazioni GC verificate e A/B intatte; nessuna promozione dei controesempi negativi.

Le righe sopra restano la matrice **precedente** al Gate2: i relativi sottoinsiemi integrati ora sono VERIFIED, mentre FR-015/AC-015/T-015, FR-016/AC-016/T-016, NFR-006/AC-026/T-026 completi rimangono OPEN/PARTIAL per i residui indicati nella relazione. C-01 confermato; C-02/C-03 CONDITIONALLY READY; M13 PARTIALLY COMPLETED. Mancano ancora consolidamento per immagine/taglio dell'asse finale, combinazioni residue e accettazione operativa; picco globale esatto/report risorse non misurati. Nessun nuovo blocco di correctness nel sottoinsieme.

Regressioni complete, fault/process crash esistenti, replay M12/M.2, reporting M.5, race mirato, vet, build darwin/arm64, gofmt e fixture canoniche positivi. Git finale HEAD714ae73 invariato, cinque file nuovi (quattro documenti IT/EN e un test), nessuna modifica a file precedenti/dipendenze/fixture/ADR; nessun commit. Primo intervento: dossier T-016 per immagine/taglio e asse finale, con perimetro operativo esplicito. Budget aggiuntivo 0 €, nessun processo residuo o M14.
