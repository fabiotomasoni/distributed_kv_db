# M14 Fase A — Primo incremento del checker indipendente

[Indice](README.md) · [English](../en/milestone-m14-initial-increment.md)

5 dicembre 2026. **M14 FIRST INCREMENT COMPLETED**. Primo componente utilizzabile di NFR-001/AC-021/T-021; M14 complessiva **PARTIALLY COMPLETED**, C-03 **CONDITIONALLY READY**. Questo stato riguarda il deliverable, non significa che ogni proprietà esaminata sia PASS. M13 conserva **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**.

## Baseline e perimetro ufficiale

Prima delle modifiche: `git status --short` vuoto, HEAD `3d5ea00` (`feat(storage): complete managed v2 snapshot operations and fenced offline gc`). Seguono `3fa2d20`, `0dff070`, `714ae73`, `87dbcf2`. Il commit manuale M13 richiesto dal mandato esiste: non è stato necessario modificare o registrare la baseline. Nessun reset/clean o commit dell'agente.

Le [roadmap IT](implementation-roadmap.md) ed [EN](../en/implementation-roadmap.md) assegnano M14 a **checker indipendente e suite safety; report AC**, dopo M13. Test ufficiali T-021/T-022/T-024/T-030/T-031. Il gate C-03 nella [revisione architetturale](architecture-review.md#e-questioni-ancora-aperte) richiede checker e controesempi; non si chiude con la sola accettazione snapshot M13. Riferimenti: [requisiti](requirements.md), [criteri](acceptance-criteria.md), [strategia](testing-strategy.md), [invarianti Raft](raft-consensus.md), [fault/replay](fault-injection.md), [architettura M12](milestone-m12.md), [accettazione storica M13](milestone-m13-final-acceptance.md) e [chiusura operativa corrente](milestone-m13-operational-closure.md). ADR-003/005/006/007/008/010 rimangono invariati; non è necessaria una nuova scelta architetturale.

Il primo incremento affronta **NFR-001/AC-021/T-021, sottoinsieme osservativo**. Non introduce nuovi requisiti normativi: i suffissi `/prefix` e `/cursors` sono etichette diagnostiche delle parti di INV-04, `KV/dedup` identifica una verifica non ancora disponibile. T-022 resta il futuro checker indipendente delle storie client, con intervallo chiuso alla prima risposta definitiva, unknown non equiparato a fallimento e modello completo sessioni/quote.

## Architettura e uso

- `internal/safetycheck`: confronto indipendente di evidenze detached. Non chiama gli assert del runner, il core Raft, il recovery o il modello KV per decidere gli invarianti. Usa i tipi esistenti `wal.State`, `raft.Status` e `storageformat.LogEntry`.
- `internal/faultsim/observation.go`: ingressi espliciti `RunObserved`/`ReplayObserved`. Raccolgono una vista iniziale e una dopo ogni evento dello scheduler, **prima** dell'oracolo M12. Copie di slice/raw entry/status; modificare la copia non modifica il core. Nessuna osservazione si inserisce nel normale nodo/server.
- `cmd/quorumkv-check`: legge un manifest M12 sintetico, verifica schema/checksum/versioni originali e rigenera viste mediante il replay esistente. Non apre le directory dati indicate dalle configurazioni. Report JSON su stdout; nessun file dati o manifest viene scritto.

```sh
GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off \
  go build -o /tmp/quorumkv-check ./cmd/quorumkv-check
/tmp/quorumkv-check -replay docs/fixtures/m12-session-retry.json
```

Exit code: 0 PASS, 1 controesempio FAIL, 2 argomenti/input invalidi, 3 INCONCLUSIVE. **Con questo incremento il report globale ordinario è INCONCLUSIVE (exit 3)**: INV-06 e semantica KV/dedup non hanno le evidenze necessarie. I controlli supportati possono essere PASS individualmente; non esiste un'opzione per trasformare inconclusive in successo. Un FAIL concreto prevale sulle proprietà inconclusive, anche con raccolta incompleta.

`Evidence.Complete` attesta soltanto fine della raccolta/replay nel dominio dichiarato. Le etichette `observed` e `replay-derived` distinguono misurazioni del run osservativo da stati **rigenerati** dal replay: questi ultimi non erano salvati nel vecchio manifest. Il report espone tale provenienza. Event è l'ordinale della frontiera scheduler (iniziale 0), At il tempo virtuale; non è l'ID di un pacchetto o l'indice della vecchia lista Trace. Gli SHA della trace M12 da soli non rivelano log/termini/cursori: senza rigenerazione non vengono promossi a evidenza safety.

Le viste sono campioni alle frontiere, non eventi di ciascun enqueue/apply/ack/Sync interno. `State` è l'ultimo checkpoint accettato dall'adattatore storage, non una deduzione sulla sopravvivenza di I/O incerto. Il runner M12 conserva anche i propri oracoli storici, alcuni interni allo step: questo incremento non rende indipendente il generatore né sostiene che esso esponga ogni possibile stato scorretto.

## Controlli e limiti per proprietà

| Proprietà | Verifica effettiva | Evidenza insufficiente / limite |
|---|---|---|
| INV-01 | Nessun leader distinto osservato nello stesso termine, registro conservato attraverso restart | Nessun leader osservato: INCONCLUSIVE; nessuna prova di transizioni non campionate |
| INV-02 | Stesso indice/termine implica prefisso identico nel tratto disponibile; diagnosi al primo indice divergente | Prefisso compattato assente: INCONCLUSIVE anche se base/termine coincidono; divergenza concreta nel suffisso resta FAIL |
| INV-03 | Registro ghost delle entry precedentemente osservate committed; ogni leader con termine maggiore di quello della prima osservazione del commit deve contenerle | Entry sotto/al confine snapshot non provata dai soli metadati: INCONCLUSIVE; termine del confine incompatibile: FAIL; nessun confronto qualificato: INCONCLUSIVE |
| INV-04/prefix | Comandi committed osservati immutabili allo stesso indice e checkpoint fra base e ultimo indice | Non verifica risultati KV né identità dello stato nascosto nello snapshot; prefisso mancante: INCONCLUSIVE |
| INV-04/cursors | `base <= applied <= scheduled <= commit <= last`, commit non oltre checkpoint storage e ultimo indice coerente | Non dimostra esattamente-once/ordine dei singoli eventi apply: servono eventi di scheduling/completamento |
| INV-05 | Termine/commit persistenti non regrediscono; voto non cambia né si azzera nello stesso termine; cursori live monotoni nella stessa incarnation/epoch | Reset apply durante ricostruzione consentito; commit persistente non può regredire al restart. matchIndex e generazioni leader non verificati qui |
| INV-06 | Nessuna verifica positiva | Mancano correlazioni ack/I/O durevoli: INCONCLUSIVE |
| KV/dedup | Nessuna verifica positiva | Mancano modello e history consumata dal checker: INCONCLUSIVE; non dedurre preservazione delle risposte dalla sola uguaglianza dei comandi |

Il ghost conserva anche il termine della prima osservazione committed: il solo termine dell’entry non identifica quando è diventata committed. Un vecchio leader di termine intermedio non viene scambiato per un leader futuro (`TestOldLeaderIsNotAFutureLeaderForLateCommit`). Il termine effettivo del commit può essere precedente a quello osservato: il confronto è conservativo, non ricostruisce transizioni mancanti. Questa precisazione è stata corretta e verificata nel nuovo checker, senza modifiche alla produzione.

Il ghost viene aggiornato **dopo** il confronto dei leader con i commit delle frontiere precedenti, ordinando gli indici per una diagnosi deterministica. Non viene perso quando il log corrente si accorcia. Gli offset sono `indice-base-1`; nessun presupposto base zero. Il caso `MaxUint64` senza suffisso è verificato e non esegue un ciclo che avvolge a zero. Il checker richiede tre identità ordinate n1/n2/n3, incarnation positiva, log contiguo e raw entry disponibili; input strutturalmente incompleto o provenienza sconosciuta produce INCONCLUSIVE.

Ogni FAIL contiene proprietà, nodi, evento, indice, termine pertinente, atteso, osservato, prima divergenza e ReplayID. I conflitti di entry riportano fingerprint SHA-256, non valori utente. La prima divergenza è conservata per proprietà in ordine frontiera/nodo/indice; non è una minimizzazione del fault plan o della storia client. Le fixture negative sono piccole ed esplicite, non nuove anomalie osservate nel cluster.

## Test riproducibili

| Test | Evidenza |
|---|---|
| TestPositiveScopedResultsAndReadOnly | Sei proprietà/subproprietà PASS su due frontiere legali, INV-06/KV INCONCLUSIVE, input byte-identico dopo Check, report deterministico |
| TestConcreteCounterexamples | 12 negativi: due leader, log matching, leader senza ghost, rewrite committed, apply non committed, scheduled inferiore ad applied, checkpoint oltre log, termine regressivo, voto cambiato/azzerato, apply regressivo, perdita commit al restart. Ogni caso asserisce FAIL dell'invariante e diagnosi esatta |
| TestInsufficientTraceAndCancellation | Vuoto, ID assente, eventi non ordinati, provenienza ignota, incompleto, indici malformati, contesto cancellato, >10000 frontiere; nessun PASS. FAIL concreto non nascosto dall'incompletezza |
| TestSnapshotAbsoluteIndicesGhostAndRestart | Compaction non scambiata per prova di prefisso, ghost preservato, confine incompatibile rilevato, MaxUint64 senza overflow |
| TestObservedM12ReplayCompatibilityAndNegatives | Seed 7/42/117; leader identificato dalla fase preliminare e poi realmente crashato/riavviato nel simulatore. Tre proposte CAS/retry/read, tre core reali/M02; 528/512/513 frontiere. Manifest osservato identico al run ordinario; diagnosi riprodotte dal replay. Copia con apply oltre commit rifiutata. Trace alterata e risigillata rende replay incompleto |
| TestObserverCannotAliasCoreAndLimit | Modifica delle copie incapace di cambiare il manifest; esaurimento budget dell'observer INCONCLUSIVE con cleanup |
| TestM13CombinedRecoveryObservedAbsoluteSuffix | Codec snapshot e frame WAL/replay originali; tre recovery M13 effettivi con base10, commit11, ultimo12. Cursori ricostruiti a11 PASS; copia con apply12 FAIL. Non riscrive l'oracolo recovery |
| TestSavedManifestReadOnlyAndInconclusiveExit / TestInvalidCheckerInput | CLI sul manifest storico invariato; exit3/report INCONCLUSIVE, trace alterata non PASS, input invalidi exit2 |

Il test con seed42 inizialmente non raggiungeva il confronto con un leader futuro perché il nodo fisso crashato non era il leader: il checker riportava correttamente INCONCLUSIVE per INV-03. La fixture ora identifica il leader prima del guasto, come i test M12 originali. Nel nuovo test M13 il primo payload WAL non era ordinato canonicamente ed è stato corretto nella sola fixture; nessuna modifica al codec. Nessun difetto concreto di M13 o di produzione dimostrato.

## Verifiche e accettazione

Ambiente Go1.27.4 darwin/arm64; GOMAXPROCS=2, cache temporanea, GOPROXY=off/GOSUMDB=off. Comandi seriali per i package; nessun cluster aggiuntivo concorrente. Budget evidenze 10MiB, massimo10000 frontiere; CLI timeout5s, test del checker timeout40s. Esaurimento/cancellazione/rifiuto replay non equivalgono a PASS. La raccolta si ferma prima di trattenere evidenze oltre il budget.

Le verifiche effettivamente eseguite e i risultati finali sono registrati nella tabella seguente.

| Verifica | Comando / risultato |
|---|---|
| Unitari/negativi/replay/M13 isolato | `go test -p=1 ./internal/safetycheck ./cmd/quorumkv-check -count=1 -v -timeout=40s` — PASS |
| Regressioni complete M01–M13 | `go test -p=1 ./... -count=1 -timeout=180s` — PASS; nessun filtro di esclusione |
| Race mirato | Checker/CLI completi: `go test -race -p=1 ./internal/safetycheck ./cmd/quorumkv-check -count=1 -timeout=90s` — PASS; faultsim con il filtro sotto — PASS |
| Statico e build | `gofmt`, `go vet -p=1 ./...`, `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` — PASS |
| Fixture | `python3 docs/fixtures/verify_canonical_v1.py` — PASS; aspettative statiche distinte da esecuzione dei parser/recovery Go |
| Documentazione/Git/lifecycle | Link/parità IT/EN, diff whitespace, stato finale e assenza processi — PASS |


Filtro race faultsim effettivo: `go test -race -p=1 ./internal/faultsim -run 'Test(T020|T028|WALHeader|SavedManifest|ScenarioValidation|NamespaceAcceptance|NamespaceSavedReplayFixtures|NamespaceFullCRC)' -count=1 -timeout=90s`: PASS,82.648s. Checker36.817s/CLI4.627s. La prima esecuzione race senza filtro sul package faultsim ha raggiunto il timeout90s in `TestNamespacePublicationCoverage`, senza una segnalazione race: non viene dichiarata PASS. Le due enumerazioni storiche **sono passate nella suite nativa completa**, faultsim16.164s, senza esclusioni. Non è stato ampliato il loro dominio per ripeterle sotto race.

Dopo le ultime precisazioni del checker (termine dell'osservazione committed, provenienza e campione committed singolo insufficiente), rieseguiti tutti i test checker/CLI nativi, vet/build e race del componente; l'ultima verifica aggiuntiva `go test -race -p=1 ./internal/safetycheck -run 'Test(OneCommittedSample|PositiveScoped|ConcreteCounterexamples|OldLeader)' -count=1 -timeout=20s` è PASS,1.354s. `TestOneCommittedSampleCannotProvePrefixImmutability` verifica che una sola entry committed senza confronto non produca PASS della sua immutabilità. Suite completa eseguita una volta e componenti interessati rieseguiti dopo queste modifiche; nessun test di produzione indebolito. Nessuna verifica obbligatoria di questo incremento rimane da eseguire; i requisiti M14 interi elencati sotto restano aperti.

Log locali rigenerabili: `/tmp/quorumkv-m14-unit.log`, `…-full.log`, `…-race.log` (timeout iniziale), `…-race-final.log` e `…-race-last.log` (PASS), `…-vet.log`, `…-build.log`. Le prove non dipendono dalla permanenza di questi log: test/scenari e comandi restano nel repository.

**C-03 CONDITIONALLY READY**: acquisisce controesempi indipendenti e confronti di metadati osservati, resta aperto per checker completo safety/ack/apply, prefissi snapshot autenticati e storie KV/sessioni. NFR-001/AC-021/T-021 interi restano OPEN: i tre seed sono un primo dominio, non l'enumerazione generale degli schedule ufficiali. NFR-002/AC-022/T-022, T-024, T-030 e T-031 restano OPEN per accettazione M14. Le relative regressioni precedenti non sostituiscono le nuove evidenze complete. Prossimo incremento minimo: alimentare il checker con eventi apply e attestazioni dei prefissi compattati, conservando il ghost, e completare il dominio finito T-021; checker storie T-022 distinto con primo-completed e unknown.

M13 resta **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**; non sono alterati i 66 tagli/1788 immagini/12 negativi P2 o CRC-A13 fail-closed. Nessun PASS di safety globale deriva dalle finali recuperabili. Codec WAL/snapshot, CURRENT, GC, retention, recovery e logica Raft/applier/client di produzione sono invariati; l'unico file preesistente modificato nel codice è il runner del profilo sintetico. Nuovi moduli checker/CLI/test e relazione bilingue, nessuna dipendenza aggiunta o ADR nuova. Git finale HEAD `3d5ea00` invariato, modifiche M14 lasciate da registrare al responsabile. M15 non iniziata. Costo aggiuntivo **0 €**, nessun servizio esterno o crash fisico.
