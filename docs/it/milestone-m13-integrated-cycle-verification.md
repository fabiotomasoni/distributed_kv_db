# M13 Fase N — Verifica del ciclo integrato controllato

[Indice](README.md) · [English](../en/milestone-m13-integrated-cycle-verification.md) · [Matrice Gate 1](milestone-m13-integrated-acceptance-matrix.md)

1 dicembre 2026. **M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED.** Gate 1 **INTEGRATED ACCEPTANCE TESTING AUTHORIZED**; Gate 2 verificato nel perimetro descritto. M13 complessiva **PARTIALLY COMPLETED**. La nuova prova non dimostra P2 universale, crash fisici o accettazione integrale T-015/T-016/T-026.

## Configurazione e attivazione

Baseline pulita HEAD `714ae73`, con M.5 già registrata. Nuovo solo `internal/snapshot/integrated_cycle_test.go`, package esterno snapshot_test, build darwin. Usa l'harness K esistente, servizi node/Raft reali, HTTP e trasporto loopback, cattura/publisher/switch G, trigger L.3, RPC F e recovery C. Nessuna seconda implementazione di tali componenti. Nessun file esistente modificato.

Tre root sintetiche possedute da K, profilo v2, inventario iniziale [2,2,1] generazioni: primi due nodi S=4/C=10/N=11, terzo vuoto alla nascita e avviato soltanto dopo la compaction. Nessun WAL rimosso per causare lag. Massimo tre servizi contemporanei nello stesso processo di test; questa nuova prova usa shutdown/join controllati, **non** kill del processo. I process crash reali appartengono alle regressioni distinte sotto indicate. Nessuna porta pubblica, cloud, benchmark o crash OS.

Timeout ciclo 25 s e cleanup indipendente 5 s; Go 1.27.4 darwin/arm64, GOMAXPROCS=2, pacchetti seriali. Clock di compaction manuale, soglia test AppliedEntries=1; cooldown prodotto 30.000 ms e normale clock elettorale invariati. Nessun ticker di compaction aggiunto: il polling appartiene esclusivamente alle attese del test. Seed scenario **73** identifica il carico fisso; non controlla elezioni, porte effimere o scheduling del sistema operativo.

Riproduzione: `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=2 -v`. Il test emette JSON `INTEGRATED_EVIDENCE`, versione `quorumkv-m13-integrated-N-v1`: seed, hash configurazione effettiva, operazioni/risposte, slot committed, term/C/A/N/S, fasi publisher, misure, retention e risultato GC. Il confronto è semantico; non si promettono identiche trace fra esecuzioni. Il replay deterministico byte-per-byte resta quello dei manifest M12/M.2, rieseguito dalle regressioni senza cambiarli.

## Storia confermata e deduplicazione

Esempio delle due ripetizioni native: leader iniziale n2/term5, snapshot S=10, C=N=18 al terminale. Lo slot11 inizialmente speculativo può diventare committed per il noop del nuovo leader allo slot12; non viene dichiarato scartato o applicato prima del commit. Il suffisso ricevuto durante la preparazione è conservato dal percorso G.

| Operazione reale durante capture staccata | Slot committed dell'esempio | Risultato |
|---|---:|---|
| PUT x=A, client e… seq1 | 13 | completed |
| Retry CAS originaria fallita, client 00…05 seq1 | 14 | applied=false, **indice originale3**, anche se x ora A |
| PUT y=A, client a… seq1 | 15 | completed |
| DELETE y, client a… seq2 | 16 | deleted=true |
| CAS x: A→Q, client d… seq1 | 17 | applied=true |
| CAS x: Z→R, client f… seq1 | 18 | applied=false |

Dopo catch-up, failover e ciascuno dei due restart: GET x=Q, GET y assente, retry CAS riuscita originale indice2/applied=true e fallita originale indice3/applied=false. Nell'esempio gli slot di questi quattro gruppi sono rispettivamente 19–22, 24–27, 29–32, 34–37; noop elettorali occupano23/28/33. Ogni risposta deve essere completed e associata a una entry effettiva del log nell'intervallo appena committed, anche quando il risultato dedup ha indice precedente. Un unknown non diventa successo. La trace conserva comando e slot distinti dall'indice del risultato.

I confronti di recovery leggono esclusivamente CURRENT effettivo, validano manifest, digest/base dello snapshot, WAL e checkpoint, quindi riusano PrepareCompaction/RecoverCommitted per lo stato canonico a C. KV, LogicalBytes e **tutte le sessioni** sono confrontati integralmente dopo i restart: client/sequence/digest/kind/risultato/indice, non soltanto x o due booleani CAS. Nessun risultato oltre C. Termini non regrediscono; a termine invariato il voto resta identico. Il recovery non promuove C+1..N. Le regressioni specifiche preservano inoltre un suffisso ancora speculativo, non garantito dal solo esempio N che conclude con C=N.

## Trigger, installazione, failover e recovery

29.999 ms: zero tentativi. A 30.000 ms: un tentativo in R; pausa al seam capture.released, operazioni concorrenti, rilascio, Completed=1/Failed=0 e terminale effettivo. Due Evaluate allo stesso tempo non avviano un secondo tentativo. Un pending futuro in cooldown è legittimo quando sono arrivate nuove entry dopo S; non è un secondo worker attivo.

Le fasi esistenti sono campionate prima/dopo scrittura e Sync, rename generazione/CURRENT, root Sync e handoff writer. L'immagine trasferita al follower3 è confrontata **byte per byte** con quella selezionata dal leader, oltre a base e avanzamento apply/commit. Il leader viene fermato con StopNodeForTesting: il nuovo leader ha termine maggiore, conserva conferme e CAS. StopForTesting attende tutti i worker; K verifica stato durevole e tre LOCK prima di consentire restart esplicito, non automatico.

Esempio nativo1: dopo il primo restart tutti term7/C=A=N32, basi [4,10,10]; dopo manutenzione e secondo restart term8/C=A=N37, stesse basi. Voti verificati secondo il floor locale. ScheduledApplyIndex e LastApplied convergono al C vivo prima dello stop finale; sul disco il replay canonico termina a C. CURRENT finali [gen-2,gen-3,gen-2], non il massimo ordinale globale. Nessun fallback, rewind o restore di una vecchia mappa durante handoff.

## GC offline condizionale e proprietà dei file

Nelle due ripetizioni native il piano K ha qualificato **A=gen-3, B=gen-2, G=gen-1** sul vecchio leader. Non sono stati aggiunti o alterati metadati per forzarne l'eleggibilità: S=10, G.C=10, suffisso11 coperto esattamente; B resta indipendentemente recuperabile al proprio checkpoint, senza essere proposta come fallback degli ultimi successi.

Open/Preview/Execute esistenti verificano: tre servizi stopped+Done, worker/RPC/writer/reader drenati, root possedute, LOCK esistenti in ordine NodeID, identità/inventario/epoch/CURRENT, assenza file ignoti/quarantena, A/B valide, closure e copertura raw fino a N, unico candidato, quote e ticket rivalidati. Il test tenta anche di acquisire ogni LOCK dall'esterno: deve essere rifiutato. Il dry-run lascia l'intero albero immutato.

Esecuzione esplicita, una sola generazione: `unlink:G/wal → sync:G → unlink:G/snapshot → sync:G → rmdir:G → sync:root`. Verificati ordine esatto, Complete/Validated, nessuna quarantena e tre percorsi rimossi. Tutti i percorsi protetti e le altre root restano byte/metadati identici; solo G e mtime della root target possono cambiare. Diagnose/Close K riconfrontano catene e storia; restart successivo solo se RestartPermitted, poi controlli distribuiti e canonici completi.

Se Preview rifiuta in un'altra schedulazione, il test **non** chiama Execute: conserva l'albero esatto e registra ragione/GC non ammissibile; quel sottoscenario rimane OPEN/PARTIAL. Se Execute fallisce o è incerto, la prova fallisce prima di Start, chiude la sessione conservando blocco/quarantena e lascia tutti i nodi arrestati. Errori parziali, idempotenza, diagnostica e restart negato sono verificati dai test K/H.1 esistenti, non reiniettati in ogni ripetizione del ciclo nominale. GC runtime e startup ordinario restano invariati.

## Cutpoint e assi AC-016: evidenze distinte

Le seguenti righe mappano **singoli sottocasi nominati** dei test B/G rieseguiti: `TestGenerationPublicationCutMatrix/<cut>` e `TestCapturedLivePublicationCutMatrixRetainsBothGenerations/<cut>`. Sono fault di seam con kernel vivo e chiusura dell'owner, non SystemCrashModel o kill. Vecchio CURRENT/gen-1 validi sono lo stato iniziale; nuovo snapshot/WAL è il candidato. Immagine consentita qui = effetti realmente completati sul filesystem temporaneo; nessuna enumerazione astratta di byte persi. Il ciclo N osserva le stesse fasi senza interromperle.

Per ogni riga P1-materiale/P1-finale sono PASS dalla coppia finale recuperata; P2 è PASS **al checkpoint e riferimento del sottocaso B/G**, non P2 universale o storia N; safety locale verificata (nessuna scelta di staging/fallback/vecchio stato), safety Raft globale INCONCLUSIVE. Esito PASS della reazione/recovery del sottocaso, non di tutto T-016. Nomi seguenti senza prefisso publish. nel test B/G; le fasi N lo antepongono.

| Cut esatto | Operazione interrotta / barriere già completate per il candidato | CURRENT / immagine effettivamente verificata |
|---|---|---|
| generation.before-create | Prima creazione, nessuna barriera nuova | Vecchio, base iniziale |
| snapshot.before-create | Staging creato, nessun file Sync | Vecchio; staging non selezionato |
| snapshot.written | Write snapshot completata, prima Sync | Vecchio; byte candidati non autorevoli |
| snapshot.synced | File.Sync snapshot completata | Vecchio; WAL ancora non completa |
| wal.before-create | Snapshot Sync/Close/validate completati | Vecchio |
| wal.written | Write WAL completata, prima WAL Sync | Vecchio |
| wal.synced | File.Sync WAL completata | Vecchio |
| generation.before-rename | Coppia validata e staging DirSync completata | Vecchio |
| generation.renamed | Rename finale completata, prima root Sync | Vecchio; finale non selezionata |
| current.before-publication | Root Sync della finale completata | Vecchio |
| current.before-create | Prima creazione CURRENT.tmp | Vecchio |
| current.written | Write manifest completata, prima Sync | Vecchio |
| current.synced | File.Sync manifest completata | Vecchio |
| current.before-rename | Close/validate manifest completati | Vecchio |
| current.renamed | Rename CURRENT completata, root Sync non ancora completata | Nuovo; owner incerto, nessun ack/rollback |
| current.directory-synced | Root Sync CURRENT completata | Nuovo durevole |


Ulteriori seam e barriere della stessa accettazione, rieseguiti con riferimento locale:

| Punto / sottocaso esatto | Stato precedente, operazione e barriera | Immagine verificata / esito e limite |
|---|---|---|
| B `TestGenerationIOErrorsAndSuccessfulShortWrites/sync-generation` | File snapshot/WAL Sync riuscite, DirSync staging in errore | Vecchio CURRENT recuperabile; nessun ack, PASS reazione locale |
| B `…/sync-root-generation` | Rename finale riuscita, root Sync in errore | Vecchio CURRENT; nuova finale non scelta, PASS locale |
| B `…/sync-root-current` | Rename CURRENT riuscita, root Sync in errore | Nuovo CURRENT osservato su kernel vivo, owner incerto; PASS rifiuto ack/recovery, non power loss |
| L.3 `TestCompactionTriggerPublicationFaultsPreserveAuthoritativeRecovery/handoff.before-reopen` | CURRENT root Sync completata, prima riapertura writer | Nuova autorità, X/Completed0/Failed1, recovery C3 e risultati conservati |
| L.3 `…/handoff.before-old-close` | Nuovo writer aperto, prima chiusura vecchio | Nuova autorità, nessun successo del tentativo faulted |
| L.3 `…/generation.published` | Pubblicazione/handoff del writer raggiunti | CURRENT e metadati/suffisso/sessioni verificati al recovery |
| L.3 `…/writer.active` | Writer nuovo attivo, prima completamento del tentativo | Recovery coerente, nessuna cancellazione vecchi file |

In queste righe P1-materiale/finale e P2 sono positivi soltanto per l'immagine reale recuperata e storia locale, safety globale INCONCLUSIVE. Modello: fault sintetico I/O/seam con kernel vivo, profilo A/B non applicabile; nessuna enumerazione delle possibili immagini SystemCrashModel. Il test di suffisso L.3 separato verifica inoltre voto aggiornato e N>C, non ricavati da un semplice successo del publisher.

Due kill reali distinti L.3 `TestCompactionTriggerOwnedProcessCrashBeforeAfterPublication`: publish.current.before-rename → gen-1/base0, publish.current.directory-synced → gen-2/base3. Entrambi ProcessCrash con kernel vivo, C3/N4 e hard state/sessioni/suffisso confrontati, speculative4 non applicata: P1-materiale/finale e recovery autorevole PASS in quel perimetro; nessuna conclusione SystemCrashModel. `TestLiveSwitchChildCrashAfterPublicationInThreeNodeCluster` aggiunge crash figlio dopo pubblicazione e failover/retry.

Cleanup H.1 `TestGCIsolatedH1Matrix/10_partial_cleanup/<cut>` e test K parziali verificano individualmente:

| Cut | Barriera raggiunta / stato G | Autorità e risultato locale |
|---|---|---|
| before-unlink | Nessuna cancellazione | A/B valide, rifiuto senza delete |
| wal-unlinked | unlink WAL riuscita, Sync G pendente | G parziale conservata; A selezionata |
| wal-synced | Prima Sync G completata | WAL assente stabilmente nel perimetro della prova |
| snapshot-unlinked | unlink snapshot riuscita, seconda Sync pendente | G parziale; nessun ulteriore delete dopo errore |
| snapshot-synced | Seconda Sync G completata | G vuota, A/B protette |
| directory-removed | rmdir G riuscita, root Sync pendente | Possibile incertezza finale, niente restart automatico |
| root-synced | Root Sync completata | Protocollo delete completato; diagnosi ancora obbligatoria |

Questi fault sintetici preservano A/B e verificano recovery/storia al proprio checkpoint: P1/P1-finale positivi, P2 locale positivo quando diagnosticato, rifiuto/quarantena separati dal successo Execute. I tre errori sync-1/2/3 e EACCES/EIO/ENOENT hanno propri sottocasi. I test crash child H.1/K sono evidenza ProcessCrash distinta. Nessuna percentuale globale di safety o di copertura dal loro PASS.

Per **SystemCrashModel**, fonte della matrice per immagine è il manifest/trace M.2, non la tabella nominale: 50 tagli pubblicazione e16 cleanup, A/B × ProcessCrash/SystemCrashModel, 1788 assegnazioni bounded rieseguite, senza aumento di copertura. M.5 ricalcola P1-finale sui casi mirati, non retroattivamente su tutti i1788. CRC-A13, CURRENT-B13, ALIAS-CURRENT-B13, ALIAS-DIR-B13, STAGING-ONLY mantengono gli esiti della matrice Gate1 (true/true/false; true/true/false; true/true/false; true/true/true; true/false/false). Safety globale INCONCLUSIVE, non FAIL desunto da P2. Per i casi non riportati sull'asse finale non si inventa PASS: evidenza finale specifica ancora da consolidare. Copertura combinatoria completa non dimostrata; B resta sensibilità astratta, non comportamento APFS osservato.

## Misure leggere e T-026

Byte = somma delle lunghezze dei file regolari ai seam osservati; non blocchi SSD, RSS/CPU o massimo globale esatto. Prima compaction sul leader: WAL attiva1247, archivio1610, snapshot991+322, totale4649 byte. Durante preparazione con sei operazioni: WAL sorgente3241; nuova snapshot1204, nuova WAL1381. Massimo campione di pubblicazione9466 byte con CURRENT.tmp; al writer attivo9229. Staging massimo osservato: una generazione/2585 byte di snapshot+WAL. Massimo campione complessivo del ciclo nativo1:12378 byte prima GC (nativo2:12132).

GC nativo1: target12378→10446 byte prima del restart, **1932 byte** liberati (=gen-1/wal1610+snapshot322), generazioni3→2, A/B/CURRENT intatte. Dopo il successivo carico di letture/retry/noop il target cresce a11621; non si confonde tale valore con lo spazio immediatamente dopo GC. Totali finali tre nodi [11557,11621,8898], zero staging. Limiti asseriti: tre generazioni e32MiB per root al punto stopped; la policy/riserve applica i propri limiti durante pubblicazione. Non è promessa di bounded-storage indefinito.

Nessun contatore inventato dei writer/worker: il nuovo ciclo prova un tentativo ammesso, stop/join reale e lock, non misura un picco numerico globale di goroutine/handle. Rifiuti quota e picco contabile provengono dalle regressioni `TestCompactionTriggerRealPublicationQuotaRearmAndRecovery`, `TestCompactionTriggerPreservesCurrentTermVoteAndRawSpeculativeSuffix`, test admission WAL, `TestGCIsolatedQuotaVariants` e K. RSS/CPU/report completo rimangono non misurati; attività generali comparative a M15.

## Verifiche e limiti finali

Verifiche realmente eseguite, tutte PASS:

| Verifica | Comando / perimetro |
|---|---|
| Due ripetizioni native + controllo finale | `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=2 -v`, poi count1 sulla versione finale con trace voti/cursori |
| Regressioni complete | `go test -p=1 ./... -count=1 -timeout=180s`: M01–M12 e M13 A–M.5, inclusi dedup M11, recovery C, switch G, RPC F, trigger L.3 e H.1/K; helper child-only saltati normalmente, richiamati dai rispettivi parent |
| Fault injection mirata | Matrici B/G/H.1/K/L.3 e processi figli posseduti inclusi nella regressione; nessun crash OS |
| Replay/counteresempi/reporting | `go test -p=1 ./internal/faultsim -run 'TestNamespace(PublicationCoverage\|CleanupCoverageAndRestart\|SavedReplayFixtures\|FullCRCAndIncompleteTail\|Acceptance)' -count=1 -v`; log dettagliato `/tmp/quorumkv-n-replay.log` |
| Race mirato | `go test -race -p=1 ./internal/snapshot ./internal/node ./internal/raft ./internal/faultsim -run 'Test(M13IntegratedControlledCycle\|OfflineGate2\|GCIsolatedH1Matrix\|GCIsolatedQuotaVariants\|CompactionTrigger\|LiveSwitch\|ControlledInstall\|NamespaceAcceptance\|NamespaceSavedReplayFixtures)' -count=1 -timeout=180s` |
| Formato/static/build | gofmt sul nuovo test, `go vet -p=1 ./...`, `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`, diff whitespace |
| Canonico/v2/dipendenze | `python3 docs/fixtures/verify_canonical_v1.py` PASS; test codec v1/v2 e sessioni della suite completa; go.mod, fixture e ogni file tracciato byte-identici a HEAD, nessuna dipendenza aggiunta |
| Documenti/lifecycle | Equivalenza semantica IT/EN, link locali e stati verificati; nessun processo di test residuo al controllo finale |

Cache temporanea, GOPROXY=off/GOSUMDB=off, nessun download. Log transitori `/tmp/quorumkv-n-{cycle,cycle-final,regression,race,replay,vet,build}.log`; le trace si rigenerano col comando sopra. Hash configurazioni dei due esempi nativi: `b3833ff4cb2e54db6e04727907c53f6066771cb0f5a2863bb343a8132f6fb771` e `d2f577d60c0a58bde65f15960576d6d01232bdd9396092c6c15a9e909d62d657`; differiscono per indirizzi temporanei. Nella verifica finale term8/voto n1 e C=A=L=N37 su tutti i nodi.

Replay M.2 effettivo: pubblicazione [366,370,382,394] assegnazioni nell'ordine A/Process,A/System,B/Process,B/System; cleanup [66,72,66,72], totale1788. Dodici occorrenze negative B/System e nove occorrenze non materializzabili restano; 46 immagini complete distinte materializzate per pubblicazione e4 cleanup. Il reporting M.5 e le fixture CRC/CURRENT hanno superato le proprie asserzioni **conservando** gli assi negativi, senza dichiarare recovery riuscito su immagini rifiutate.

Correzioni esclusivamente nel nuovo test durante sviluppo: pending futuro in cooldown ammesso dopo successo; entry11 può essere legittimamente committed dal noop12; preview può risultare davvero eleggibile; Candidates comprende directory e due file, pur essendo una sola generazione G. Nessuna modifica ai componenti per cambiare questi esiti.

| Gate / requisito | Stato dopo N e residuo |
|---|---|
| Gate1 | INTEGRATED ACCEPTANCE TESTING AUTHORIZED |
| Gate2 / Fase N | M13 INTEGRATED ACCEPTANCE SUBSET VERIFIED nel perimetro controllato |
| FR-015/AC-015/T-015 | Sottoinsiemi nominati VERIFIED; requisito/test completo OPEN/PARTIAL. Retry chunk/ACK perso/cambio termine/epoch hanno prove F/K rieseguite; l'unico ciclo N non contiene ogni interleaving |
| FR-016/AC-016/T-016 | Ciclo e cleanup ammesso VERIFIED; completo OPEN/PARTIAL. Matrice per immagine finale, combinazioni residue e accettazione operativa non sostituite dal ciclo; P2 negative restano |
| NFR-006/AC-026/T-026 | Campioni storage/quote/lifecycle VERIFIED; completo OPEN/PARTIAL. Picco globale esatto e report risorse completi mancanti |
| C-01 | Confermato nel perimetro esistente |
| C-02/OQ-01 | CONDITIONALLY READY, nessuna validazione hardware nuova |
| C-03 | CONDITIONALLY READY, checker generale M14 non eseguito |
| M13 | PARTIALLY COMPLETED |

Nessun blocker nuovo di correctness nel sottoinsieme; non dimostrate recuperabilità autorevole totale A/B, linearizzabilità generale, durabilità fisica o copertura esaustiva. **Prossimo intervento prioritario:** completare il dossier di accettazione T-016 per singola immagine/taglio e asse finale, esplicitando combinazioni residue e perimetro operativo da sottoporre al responsabile. Non richiede o autorizza cambiare recovery, attivare GC runtime o iniziare M14.

Git finale HEAD714ae73 invariato: cinque nuovi file (quattro relazioni IT/EN e un test), nessuna sorgente precedente, fixture, ADR, requisito, modello/reporter, dipendenza o startup modificati. Nessun commit, processo residuo o dataset reale coinvolto. Budget aggiuntivo **0 €**.
