# M13 Fase L.3 — Trigger di compaction controllato

[Indice](README.md) · [English](../en/milestone-m13-compaction-trigger-implementation.md) · [Contratto L/L.2 ratificato](milestone-m13-compaction-trigger.md) · [Matrice residui storica L](milestone-m13-completion-gap-matrix.md)

1 dicembre 2026. **CONTROLLED COMPACTION TRIGGER PHASE COMPLETED. M13 PARTIALLY COMPLETED.** Questo esito riguarda soltanto l'harness esplicito v2 su root temporanee private. Non autorizza l'avvio operativo, GC runtime, cancellazione dei WAL o M14. Le sezioni L/L.2 marcate PROPOSED/NOT RUN sono registri storici; questa relazione registra la successiva approvazione e le prove L.3.

## Baseline e ratifica

All'ingresso working tree pulito, HEAD `f6e2b05` (`docs(snapshot): finalize proposed compaction trigger semantics`), preceduto da `abd3dcf`, `7f1a1d6`, `4dd9d9b`, `d826386`. La baseline L.2 esiste già, registrata manualmente: nessuna baseline ricreata e nessun commit eseguito dall'agente. Confrontati i documenti IT/EN con l'incarico: nessuna divergenza materiale nelle otto decisioni, stati, transizioni, categorie e matrice.

L'incarico del responsabile ratifica individualmente il seguente registro, ora **ACCEPTED**, insieme alle 24 transizioni L.2. L'approvazione precede e resta distinta dalle evidenze implementative. Policy H.1 e appendici J ACCEPTED, I PROPOSED e testi ADR rimangono invariati.

| Decisione locale L.2 | Stato e regola applicata |
|---|---|
| 1 Misura e confronto | ACCEPTED: soltanto WAL selezionato/posseduto e progresso LastApplied rispetto a CURRENT |
| 2 Valutazione e richiesta | ACCEPTED: eventi pertinenti, owner seriale, un pending coalescente e timer monouso |
| 3 Ruolo e safety | ACCEPTED: leader/follower sani; fence G durante cambi di ruolo/termine |
| 4 Intervallo | ACCEPTED: 30.000 ms monotoni da BootReady e da ogni terminale effettivo ammesso |
| 5 Errori e retry | ACCEPTED: rifiuto, fallimento ammesso, incertezza e waiter distinti; Evaluate diverso da Rearm |
| 6 Restart e identità | ACCEPTED: nuova incarnation, base CURRENT, nessuna ripresa dei vecchi job |
| 7 Serializzazione e successo | ACCEPTED: slot/riserva/ID atomici; successo solo dopo pubblicazione durevole, writer e core coerenti |
| 8 Attivazione, quote e valori test | ACCEPTED: solo harness v2 temporaneo; riserve prima degli effetti; avvio ordinario invariato |

## Contratto implementato

Il contratto completo, incluse tutte le partizioni delle 24 transizioni e le categorie A–H, è la [revisione L.2 ratificata](milestone-m13-compaction-trigger.md#revisione-l2--1-dicembre-2026-contratto-volatile-completo-proposed). Nessuna nuova soglia, stato sostanziale, regola di retention o formato persistente lo sostituisce.

Condizione: **`(B >= 6291456 OR A-b >= 2000) AND A>b`**, con `b<=A<=L<=C<=N`: A LastApplied, L ScheduledApplyIndex, C CommitIndex, N ultimo indice, b confine autorevole. B comprende header e tutti i frame del WAL corrente, anche hard state, commit e suffisso speculativo: non vecchie generazioni o staging. L'handle aperto deve corrispondere al file nominato, con dimensione fisica uguale al conteggio posseduto. CURRENT, identità, immagine/digest e generazione sono riletti e verificati. Non si sostituiscono misure ignote con zero; underflow, overflow e regressione del clock sono controllati. Il suffisso speculativo non viene applicato per creare progresso. Dopo successo la nuova base viene ricampionata; con A=b non parte un altro tentativo.

| Stato | Regola operativa |
|---|---|
| N | Nessun intento/timer; soglia falsa invalida il pending |
| P | Un intento, ostacolo diverso dal solo cooldown; nessun timer |
| W | Solo cooldown ostacola; un pending e un timer alla scadenza futura esatta |
| R | Un solo tentativo G; al più un pending per successiva rivalutazione; nessun timer |
| D | Blocco versionato da validazione/fallimento; nessuna admission senza Rearm valido |
| X | Stop/fatalità/incertezza; niente pending/timer/retry, eventuale lavoro ancora posseduto fino al join |

Ordine della valutazione: identità/salute/coerenza; soglia; coalescenza R; guardie non temporali; cooldown; acquisizione atomica della riserva contabile e slot G con ID univoco. Una guardia cambiata al punto di acquisizione produce solo rifiuto pre-ammissione. Nessuna cattura o costruzione persistente prima dell'ammissione.

Eventi ammessi: BootReady/recovery; reale cambiamento durevole WAL/hard state/commit; completion apply incluse read/noop; ruolo/eleggibilità e ricezione/busy; install/switch conclusi; terminale reale; wake valido; Evaluate esplicito; Rearm valido. La firma scalare dello stato posseduto evita rivalutazioni su tick, heartbeat o metriche immutati. Non esiste un ticker di compaction né una notifica presunta dello spazio esterno. Le notifiche non applicano campioni vecchi: rileggono lo stato attuale dell'owner. I watermark e il pending hanno dimensione fissa.

`notBefore=BootReady+30000`; successivamente `terminaleEffettivo+30000`, anche dopo fallimento ammesso. Evaluate, Rearm, duplicati e cancellazione del waiter non spostano la scadenza. Il token wake è `(incarnation, serial, deadline, generation/epoch/base)`: sostituzione della base o uscita da W lo invalida. Alla scadenza si rivaluta una volta; quota/ineleggibilità → P, soglia falsa → N, nessun timer periodico su deadline passata. BootReady valuta anche in assenza di nuovi eventi.

`Evaluate(incarnation)` ricampiona anche quota e tempo, senza rimuovere D/X. `Rearm(incarnation, disarmVersion)` è riservato al supervisore di test: solo D, token corrente, storage/owner sani e nessun tentativo residuo; rimuove quel latch e rivaluta senza reset temporale. X richiede stop/join/recovery autorevole e nuova incarnation. Token vecchi/duplicati non producono effetti. Le operazioni restano metodi di test, senza endpoint HTTP.

## Componenti, ammissione e lifecycle

- `internal/raft/compaction_trigger.go`: macchina pura deterministica, contatori controllati, V01–V24, nessun I/O.
- `internal/raft/compaction_trigger_runtime.go` e `service.go`: integrazione nell'owner esistente, clock/timer monouso controllabili, firma scalare, canale e slot comandi di capacità uno; nessuna goroutine per evento.
- `internal/wal/compaction_admission.go`, `store.go`, `snapshot_source.go`: preflight readonly, identità/autorità/handle/inventario e quote; riserva contabile volatile protetta dallo stesso mutex di Append/Close. Rilettura dell'immagine selezionata anche con base zero; il guard originale PublishedSnapshot per trasferimenti rimane invariato.
- `internal/raft/live_switch.go`, `internal/wal/snapshot_transition.go`, `internal/snapshot/live.go` e `persistence.go`: riuso del percorso G/B, join reale prima del terminale, scarto di prepared obsoleti e seam di fault finiti sullo stesso publisher/handoff.
- `internal/node/node.go`: capability esplicita `StartAPIWithCompactionTriggerForTesting`; nessun flag/configurazione/CLI/client nuovo.
- Test nuovi: `internal/raft/compaction_trigger{,_runtime,_process}_test.go`, `internal/wal/compaction_admission_test.go`, `internal/node/m13_compaction_trigger_test.go`. Documentazione: questa relazione e versione EN, ratifica nei due contratti L/L.2 e collegamenti nei due indici. Nessun altro documento normativo o fixture modificato.

Il preflight verifica appartenenza bounded dell'inventario: solo controlli noti e generazioni complete canoniche. File ignoti, CURRENT.tmp o staging incompleto restano intatti e disarmano il trigger; non diventano pubblicazioni né suggerimenti di cleanup. Il limite di lettura 256 membri è una guardia di risorse della classificazione, non una scelta di retention.

Riserva conservativa: massimo snapshot esistente (8 MiB) + massimo WAL (8 MiB) + massimo manifest (4 KiB), oltre alla ControlReserve esistente (64 KiB), contro il cap directory già fissato a 32 MiB. Vecchie generazioni contano alla quota, mai alla soglia B. L'acquisizione ricontrolla sotto WAL.mu e trattiene la riserva volatile fino al terminale joined; Append la include nella propria admission. Il publisher B ricontrolla le dimensioni effettive sotto la barriera finale. È una riserva contabile, non blocchi APFS prenotati: ENOSPC rimane possibile e segue il percorso di errore ammesso. Il bound massimo può rifiutare prima di un candidato piccolo; durante la pubblicazione può contare conservativamente anche spazio già materializzato. Non cambia cap, non promette progresso infinito senza manutenzione, non libera file.

Cattura G dopo drain/barriera M02: mappa e sessioni sono atomiche a S applicato, con termine S. Un solo worker prepara l'immagine staccata; l'owner continua le operazioni. Alla barriera finale si ricostruisce il suffisso raw dal WAL corrente, preservando hard state, voto, commit e speculative ricevuti dopo capture. Si riusano persist/Sync/rename/CURRENT e passaggio writer sotto LOCK continuo. Solo dopo verifica core/writer e join il terminale rilascia slot e riserva, incrementa completed e aggiorna il cooldown. Nessun lock Raft globale viene mantenuto attraverso serializzazioni lunghe; restano le barriere seriali G e WAL previste.

InstallSnapshot entrante e G sono incompatibili e conservano i fence esistenti; un candidate non avvia tentativi. Cambio ruolo/termine durante R non revoca arbitrariamente effetti accettati. Immagini outgoing immutabili e generazioni precedenti restano disponibili. Epoch/base/generazione invalidano l'osservazione, senza sostituire la macchina viva durante G. Dedup e indici di risultato M11 sono preservati; non cambia quorum, algoritmo Raft o ordine M02.

| Categoria L.2 | Implementazione/esito |
|---|---|
| A cooldown | W soltanto se unico ostacolo; deadline invariata |
| B slot | R coalescente, mai secondo worker; slot senza owner verificabile → fail-closed |
| C ineleggibilità | P senza timer; rivalutazione da evento pertinente/Evaluate |
| D quota | RefusedQuota prima degli effetti; P, attempt/cooldown invariati |
| E misura/inventario | D con versione; X se autorità/writer compromessi o non attestabili |
| F fallimento ammesso | Terminale reale, primo errore, cooldown; D oppure X secondo errore G/storage |
| G storage incerto | X, stop/join e recovery; nessun rollback CURRENT o riarmo aggirante |
| H waiter | Cancel richiesta non elaborata; dopo admission non termina il tentativo posseduto dal servizio |

La prima causa viene conservata. Shutdown cancella il lavoro di preparazione, cancella il timer e attende il worker; nessun timeout finge un join. La chiusura del WAL libera LOCK solo dopo lifecycle posseduto. Un errore dopo CURRENT può avere pubblicato: recovery seleziona esclusivamente CURRENT, mai fallback alla generazione precedente con possibile perdita di commit confermati.

## Matrice eseguita V01–V24 e casi originari

**PASS**: `TestCompactionTriggerV01ToV24`, 24 sottocasi con clock manuale e oracoli di stato, identità, tentativi, pending e scadenza. Sono prove della macchina pura; i test runtime/storage/RPC successivi verificano gli effetti reali, non sono sostituiti da questa tabella.

| ID | Proprietà verificata |
|---|---|
| V01 | BootReady e deadline iniziale |
| V02 | Byte/entry limite−1, uguaglianza, limite+1; OR e A distinto da L/C |
| V03 | Ammissione unica e consumo pending |
| V04 | 29.999 ms, timer stabile e wake anticipato |
| V05 | 30.000 ms, consumo unico del wake |
| V06 | Alla scadenza: quota/ineleggibilità o soglia falsa; nessun riarmo periodico |
| V07 | Duplicati scartati, stato invariato e zero allocazioni nel percorso duplicato puro |
| V08 | Mille eventi in R: un tentativo e un pending |
| V09 | Successo, terminale, cooldown e nuova base/progresso |
| V10 | Cambio generation/applyEpoch invalida osservazione/wake |
| V11 | Cambio ruolo e ritorno eleggibile |
| V12 | Quota: rifiuto pre-ammissione senza attempt/cooldown |
| V13 | Quota disponibile: Evaluate; Rearm non applicabile a P |
| V14 | Byte negativi, underflow, A>L e campione incoerente |
| V15 | Fallimento ammesso, latch e terminale duplicato |
| V16 | Writer incerto/fatale, X non riarmabile |
| V17 | Token/versione Rearm e cooldown non azzerato |
| V18 | Cancel waiter distinto dal terminale |
| V19 | Shutdown trattiene identità del lavoro fino al terminale |
| V20 | Restart, nuova incarnation e vecchi riarmi/risultati |
| V21 | Wake precedente/obsoleto senza effetti |
| V22 | Entrambi gli ordini completion/evento producono stato coerente |
| V23 | Scadenza iniziale senza nuovi eventi |
| V24 | A=b con byte vecchi/speculativi: nessun tentativo |

`TestCompactionTriggerClockCounterAndDefaults` aggiunge valori prodotto 6291456/2000/30000, override test validi, regressione/overflow del clock e saturazione contatori. I limiti dei contatori non sono soglie di prodotto nuove. L'assenza di allocazioni riguarda il duplicato puro V07; i comandi espliciti del supervisore possono allocare, con ammissione e coda bounded.

Mapping approvato dei sedici casi originali, **tutti verificati senza eliminarne requisiti**: L1→V02; L2/L3→V03/V05; L4→V14; L5→V06/V10/V11; L6→V08; L7→V07; L8→V03/V09/V22; L9→V24; L10→V09; L11→V15/V16; L12→V17; L13→V19; L14→V20/V21/V23; L15→V09/V10 con oracle capture reale; L16→V04/V08/V12/V22. L1–L16 sono casi locali storici, non ID normativi nuovi.

## Prove di effetti reali e fault

**PASS** gli otto test `TestCompactionTrigger` runtime in raft: pubblicazione/quota/Rearm/recovery; scadenza iniziale reale e waiter/shutdown; validazione e fallimenti ammessi con riarmo distinto; guardie di attivazione; fault di pubblicazione; preservazione hard state/suffisso. Si controllano CURRENT e vecchi file, sessioni/risultati, conteggi e lock realmente acquisibile soltanto dopo shutdown/close. Il test quota inizialmente rifiuta senza file/timer, poi Evaluate pubblica; senza nuovo apply non ricrea lavoro.

Il test suffisso pausa dopo capture a S=3, riceve realmente AppendEntries con noop committed a 4 e PUT speculativa a 5, poi voto/termine aggiornati. Dopo switch: b=3, C=4, N=5, termine/voto correnti e suffisso raw esatto; il PUT speculativo è assente dalla mappa. B è confrontato con la dimensione del WAL selezionato, escludendo il vecchio WAL conservato.

**PASS** due test WAL readonly/riserva: nessuna modifica ai byte in preflight/acquisizione; acquisizione doppia rifiutata; Append non consuma la riserva; rilascio ripristina il budget senza sanare writer chiuso; quota simulata e residui ignoti non provocano riparazioni o cleanup.

Errori ammessi prima della pubblicazione: `before-capture`, `capture.released`, `prepared`, `before-storage`. Fault di pubblicazione/handoff, 15 casi: `publish.wal.before-prepare`, `publish.snapshot.before-write`, `publish.snapshot.before-sync`, `publish.wal.before-write`, `publish.generation.before-sync`, `publish.generation.before-rename`, `publish.current.before-publication`, `publish.current.before-write`, `publish.current.before-rename`, `publish.current.renamed`, `publish.current.before-directory-sync`, `handoff.before-reopen`, `handoff.before-old-close`, `generation.published`, `writer.active`. Ogni caso controlla primo errore, X/nessun successo, terminale/cooldown e recovery autorevole old/new CURRENT con hard state, commit e sessioni invariati; nessun vecchio file eliminato. La regressione B/G copre inoltre errori effettivi file/short write/Sync e manifest invalido, sullo stesso publisher. Le seam sono finite e fidate, non API fault operative.

**PASS ProcessCrash**, due processi figli posseduti eseguiti uno alla volta con timeout 8 s: uscita codice 73 prima del rename CURRENT e dopo directory Sync. Il parent riapre davvero il WAL: rispettivamente gen-1/base0 e gen-2/base3, C=3/N=4, suffisso speculativo non applicato, sessioni e voto conservati. Il riavvio ha nuova incarnation e rifiuta il vecchio Rearm. Prima del rename il residuo CURRENT.tmp disarma la nuova admission, senza pulizia automatica; dopo pubblicazione A=b non ricrea il job. Non sono crash OS, perdita alimentazione o SystemCrashModel.

M12 resta la regressione del simulatore deterministico WAL/commit: nessuna sua estensione snapshot/namespace è stata simulata o dichiarata. Le prove L.3 riusano core/M02 e cutpoint G/B reali; il filone astratto T-016 rimane separato.

## Distribuito autorizzato

Solo dopo i PASS isolati, **PASS** due test con massimo tre nodi temporanei, trasporto/HTTP reali e clock di compaction manuale distinto dal clock elettorale:

| Scenario | Evidenza |
|---|---|
| A soglia | `TestCompactionTriggerThreeNodesThresholdWritesCatchupAndRestart`: leader, wake, cattura e pubblicazione reali, vecchia generazione conservata |
| B operazioni concorrenti | Nello stesso test PUT/DELETE/GET nel log/CAS e retry durante preparazione; risultato CAS e dedup conservati |
| C failover | `TestCompactionTriggerThreeNodesFailoverDuringPreparation`: stop del leader in preparazione, nuova elezione/termine, risultati preservati e vecchio leader riavviato/catch-up |
| D arretrato | Terzo membro vuoto alla nascita, avviato dopo switch: InstallSnapshot reale e convergenza di indici/stato; nessun file rimosso per renderlo arretrato |
| E restart | Arresto ordinato e restart di tutti e tre, nuova incarnation senza vecchi job/riarmi e risultati confermati conservati; i due ProcessCrash sopra sono prove distinte sul singolo servizio |

Dataset piccolo, soglia entry ridotta solo nella capability test; nessuna modifica al profilo persistente o ai valori prodotto. Non si pretende copertura di tutti gli interleaving o prova formale Raft.

## Verifiche finali e correzioni

Ambiente Go 1.27.4, darwin/arm64, macOS 27.2.1 APFS. Cache di build temporanea, `GOMAXPROCS=2`, `GOPROXY=off`, `GOSUMDB=off`, pacchetti seriali `-p=1`. Nessuna dipendenza esterna aggiunta; go.mod invariato. Log transitori sotto `/tmp/quorumkv-l3-*.log`, non artefatti tracciati.

| Verifica | Esito |
|---|---|
| gofmt e git diff --check | PASS |
| V01–V24, clock/default/contatori, runtime/fault/processi e admission WAL | PASS |
| Due scenari RPC a tre nodi | PASS |
| `go test -p=1 ./... -count=1 -timeout=180s` | PASS, regressioni M01–M12 e M13 A–K incluse |
| `go vet ./...` | PASS |
| `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` | PASS |
| Race detector mirato trigger/G/WAL/snapshot/node | PASS; anche suite raft completa sotto race e controllo finale trigger/G/tre nodi dopo le correzioni |
| `python3 docs/fixtures/verify_canonical_v1.py` | PASS: digest/risultati/frame/snapshot/manifest canonici; aspettative recovery statiche non sono test runtime |
| Fixture, ADR, go.mod e dipendenze | Invariati; nessun formato/config_hash nuovo |
| Parità IT/EN, link e perimetro | PASS |

Correzioni emerse durante L.3: (1) un secondo fail generico poteva sovrascrivere la prima causa storage: ora si conserva quella originale, con assert errors.Is; (2) il solo preflight non tratteneva la riserva contro Append concorrenti: aggiunta riserva contabile volatile fino al terminale, testata senza riempire il disco; (3) invio comandi reso non bloccante sotto il mutex lifecycle, così waiter cancellati non bloccano Shutdown; (4) un test shutdown usava un timestamp terminale retrogrado, corretto mantenendo il guard di regressione; (5) fixture WAL admission aperta con recovery snapshot per ottenere l'immagine posseduta, senza allentare la verifica. (6) con overflow del clock a BootReady, l’owner ora termina prima di accettare comandi: test reale senza timer, file nuovi o admission. (7) uno slot senza tentativo posseduto poteva apparire come normale busy: ora produce D con prima causa esplicita, senza timer né admission; test dedicato. Nessun requisito indebolito per ottenere PASS.

## Gate, requisiti residui e attivazione

| Riferimento ufficiale | Evidenze precedenti e aggiunta L.3 | Stato finale / residuo |
|---|---|---|
| C-01/OQ-05 | Conformità M03/A–K, fixture canoniche e profilo v2 invariati | Confermato VERIFIED; design RESOLVED |
| C-02/OQ-01 | Primitive/barriere B–K; ora trigger→pubblicazione→handoff→recovery con fault/processi controllati | CONDITIONALLY READY complessivo: modello astratto snapshot/namespace e accettazione lifecycle M13 aperti |
| C-03 | M02/M07/M10/M11, F/G/K; ora scheduling/retry bounded, dedup durante switch e catch-up/failover controllati | CONDITIONALLY READY complessivo; nessun checker M14 anticipato |
| T-015 / FR-015 / AC-015 | Originale: installare snapshot a follower molto arretrato con retry chunk e cambio termine, verificando hash/sessioni/indici. F/G/K già provano i casi; L.3 aggiunge catch-up dopo switch automatico, operazioni/CAS/retry e restart | Sottoinsiemi controllati VERIFIED, requisito completo OPEN/PARTIAL: consolidamento e accettazione lifecycle supportato ancora necessari, non nuova suite infinita |
| T-016 / FR-016 / AC-016 | Originale: arrestare a ogni cutpoint di pubblicazione/cleanup e verificare CURRENT/generazione. B–K coprono publication/cleanup nei loro profili; L.3 aggiunge 15 fault e due ProcessCrash del trigger | Completo OPEN/PARTIAL: modello astratto snapshot/rename/namespace/sopravvivenze non sincronizzate separato e ancora mancante; non coperto dai process exit |
| T-026 / NFR-006 / AC-026 | Originale: quote dataset/code/disco simulato, oracolo errori/RSS/CPU/spazio massimo. A–K e M01–M12 già verificano cap isolati; L.3 aggiunge quota preflight e riserva/Append, pending bounded e nessun polling | Completo OPEN/PARTIAL: picco aggregato prima/durante/dopo ciclo approvato, residui/cleanup impossibile e report risorse ancora aperti; report RAM/CPU pertinente M15 non anticipato |

Criteri M13, roadmap e confine M13/M14 non sono riscritti. **Fase L.3 completata nel perimetro controllato; M13 complessiva PARTIALLY COMPLETED.** La matrice L è storica e va letta con questo aggiornamento: il trigger ora è approvato/verificato, gli altri residui non diventano chiusi.

Attivazione effettiva soltanto da capability di test esplicita con recovery snapshot v2, sessioni, InstallSnapshot e G, directory posseduta che risolve a root privata sotto directory temporanea; guardie già esistenti di proprietà/permessi. Valori zero scelgono le soglie prodotto; override positivi non superiori ai valori prodotto sono ammessi solo nell'harness e non sono serializzati. Avvio normale WAL-only, StartAPI, CLI, HTTP/config/schema rimangono invariati. SwitchGenerationForTesting diretto viene rifiutato con trigger attivo: le richieste passano da Evaluate e dalla medesima admission.

Restano vietati GC runtime, cancellazione WAL/generazioni, attivazione ordinaria o operativa, M14 e commit Git. I test di regressione H/K mantengono soltanto i cleanup sintetici già autorizzati; L.3 non introduce un esecutore/delete nuovo. Vecchie generazioni non sono fallback di recovery.

Prossima attività autorizzabile, con nuovo incarico: modello astratto snapshot/namespace T-016 e raccolta finita delle misure spazio/quote del ciclo M13; poi riesame dei gate e selezione/accettazione del lifecycle supportato. Non è avviata qui. Nessuna GC runtime aggiunta come obbligo artificiale di M13.

Budget aggiuntivo **0 €**; niente cloud, Docker, VM, GPU, benchmark prolungati o carico SSD massivo. Un solo figlio crash posseduto alla volta, massimo tre nodi e dataset piccoli, timeout espliciti; tutti i servizi e figli dei test sono chiusi/joined. Git finale: modifiche locali di implementazione/test/documentazione, HEAD invariato `f6e2b05`, nessun commit, reset o clean.
