# M14 — Integrazione del checker di invarianti

[Indice](README.md) · [English](../en/milestone-m14-invariant-checker-integration.md) · [Primo incremento storico](milestone-m14-initial-increment.md)

7 dicembre 2026. **M14 IN PROGRESS — EXACT REMAINING REQUIREMENTS**. Implementati eventi apply, attestazioni contestualizzate, verifica KV/sessioni, ricerca indipendente delle storie e controllo temporale di persistenza/quorum/ack. Non è un audit preventivo né la dichiarazione di chiusura M14. M13 conserva **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**; M15 non iniziata.

## Baseline e requisiti ufficiali

Prima di modificare: working tree pulito, HEAD `08ab2fc` (`test(raft): add independent committed-history invariant checker`). Seguono `3d5ea00`, `3fa2d20`, `0dff070`, `714ae73`. Il primo incremento M14 è registrato manualmente; nessuna modifica estranea da attribuire o sovrascrivere. Nessun commit, reset o clean dell'agente.

Le [roadmap IT](implementation-roadmap.md) ed [EN](../en/implementation-roadmap.md) assegnano M14 a checker indipendente e suite safety/linearizzabilità/sicurezza/integrazione offline: **T-021/T-022/T-024/T-030/T-031**, rispettivamente NFR-001/002/004/010/011 e AC-021/022/024/030/031. Fonti normative: [requisiti](requirements.md), [criteri](acceptance-criteria.md), [strategia](testing-strategy.md), [fault injection](fault-injection.md), [invarianti Raft](raft-consensus.md), [C-03](architecture-review.md#e-questioni-ancora-aperte). ADR-003/005/006/007/008/010 restano invariati. Le prove precedenti M07/M10/M11/M13 non chiudono automaticamente il checker generale C-03.

Sono stati confrontati il [primo incremento](milestone-m14-initial-increment.md), il [simulatore M12](milestone-m12.md), commit/apply, M01/M02, sessioni M11 e [chiusura operativa M13](milestone-m13-operational-closure.md). Non vengono aggiunti requisiti di power loss, GC runtime o benchmark. Le etichette APPLY/PREFIX/COMMIT nel report sono parti diagnostiche dei requisiti originali, non nuovi AC.

## Codice e compatibilità

| Componente | Intervento concreto |
|---|---|
| `internal/checktrace/trace.go` | Formato diagnostico v1 distinto dal database: eventi ordinati, contesto, risultati, KV, attestazioni, SHA di integrità, parser rigoroso; massimo 20000 eventi e 10MiB per artefatto |
| `internal/faultsim/execution.go` e runner | Modalità esplicita Execution; riusa scheduler/core/M02/v2. Copie detached e barriere `model-sync`; nessun socket o dato reale nel simulatore |
| `internal/safetycheck/execution.go` | Controlli temporali degli eventi; separa checkpoint locale, commit distribuito, apply, stato ed ack |
| `internal/safetycheck/oracle.go` | M01 riusata come oracle KV approvato; sessioni di riferimento implementate separatamente da `committed.Sessions`, senza consultarne cache o risposte |
| `internal/safetycheck/history.go` | Ricerca indipendente di ordinamenti legali, witness, riduzione dei controesempi e budget deterministico |
| `internal/safetycheck/replay.go` e CLI | ReplayDetailed aggiuntivo; il Replay originario e `-replay FILE` mantengono il comportamento precedente |
| `internal/snapshot/recovery.go` | RecoverCommittedObserved avvolge il medesimo worker/replay M13; non introduce un secondo recovery |
| `internal/snapshotinstall/receiver.go` | OpenObserved esplicito, con incarnazione del coordinatore e callback bounded. Recovery, installazione e apply producono fatti effettivamente osservati |
| M01 e macchina snapshot | Contatore volatile delle chiamate effettive a M01 e lettura diagnostica owner-only. Escluso da CopyState, WAL, snapshot, digest e risultati |
| `internal/node/m14_acceptance_test.go` e script offline | Target T-024, verifica di blocco del traffico esterno e ciclo managed completo isolato al processo di test |

Gli ingressi normali usano callback nil. La semantica Raft/HTTP, le risposte CAS, i codec, il profilo v2, CURRENT, H.1/J, la GC offline, il trigger e il fencing managed restano identici. Le ispezioni aggiuntive della macchina avvengono nel worker o nel profilo diagnostico con worker parcheggiato/drain verificato. Se un'ispezione diagnostica non riesce, manca evidenza: non cambia l'esito del database. Nessun listener, endpoint client, fault flag operativo, dipendenza o ADR nuovi. Le tracce diagnostiche contengono i dati sintetici del caso; non sono aggiunte ai log operativi redatti.

## Eventi e significato temporale

Trace.Version=1 identifica il **nuovo artefatto diagnostico**, non una versione persistente QuorumKV. Manifest_version=1 M12, fixture e significato dei vecchi eventi sono invariati. `observed` indica raccolta nel run; `replay-derived` indica rigenerazione tramite il replay M12 verificato. Il checksum non autentica un coordinatore malevolo.

Ogni evento porta sequenza, tempo del coordinatore, cluster, nodo/incarnazione; dove pertinenti indice assoluto, termine, epoch, commit/scheduled/applied, entry canonica, risultato e indice originale. I fatti distinti sono: boot/recovery, richiesta ricevuta nel modello, proposta, ricevuta di ammissione, persistenza, invio/consegna RPC, risposta peer e sua ricezione, apply-start/apply-done, risposta client, risposta persa, pubblicazione/install/restore e immagine dello stato.

L'ammissione non certifica persistenza o effetto. `unknown`, `not_admitted` e risposta persa non diventano successo. Una risposta duplicata conserva l'indice originale ma il tentativo possiede il proprio slot effettivo; non viene contato come un nuovo effetto logico. I NO_LEADER del selettore del coordinatore non vengono inventati come richieste ricevute da un nodo morto.

M12 registra `model-sync`, completamento dell'adattatore simulato. OpenObserved registra `file-sync` solo dopo il ritorno positivo dell'Append reale, nel contratto C-02 esistente. Non sono la stessa evidenza e nessuna delle due certifica hardware/power loss. Il receiver diagnostico attuale non raccoglie la catena completa di ack finali InstallSnapshot e completamento HTTP del servizio managed: quel residuo rimane esplicito.

Report.Observations conserva il conteggio delle frontiere scheduler; ExecutionEvents identifica separatamente gli eventi nuovi. Le diagnosi del nuovo stream specificano `stream=execution-v1`. Nel caso M13 il coordinatore assegna un ordine logico, non un clock di latenza; T-024 misura invece tempo monotono reale.

L’ingresso apply-start è osservato nel worker. M12 consuma il flag di ingresso dopo Future.Wait, mentre lo scheduler virtuale rimane fermo; il receiver osservato emette l’evento dal wrapper M02 prima della delega. La ricevuta di accodamento è distinta dall’avvio effettivo. Le callback possono provenire dal worker e dal coordinatore: devono essere sicure in entrambi i contesti; i test serializzano la raccolta con un mutex.

## Apply, KV e deduplicazione

APPLY verifica start/completion abbinati, sequenza contigua per incarnazione/epoch, nessun doppio apply, payload esatto rispetto al log osservato, `applied <= scheduled <= commit`, indice oltre la base solo dopo restore/install coerente, nessuna promozione del suffisso non committed. Se mancano byte immagine, vista WAL o binding, i confini sono solo condizionali e la proprietà resta INCONCLUSIVE: non viene inventata una violazione sulle entry successive. Un restore non può riavvolgere arbitrariamente la stessa incarnazione; InstallSnapshot richiede una nuova epoch. L'ordine effettivo viene osservato: LastApplied dichiarato non sostituisce gli eventi. Questi controlli sul confine committed locale devono essere letti insieme a **COMMIT**, che verifica la giustificazione distribuita del checkpoint.

L'oracle esegue PUT/DELETE/GET/CAS sulla M01 indipendente dalla risposta verificata. Per ogni completion confronta risultato, indice originale, stato KV effettivo e numero di chiamate alla macchina sottostante. Una PUT identica applicata due volte può lasciare lo stesso valore: il conteggio distingue questa violazione da un vero hit della cache. NOOP e retry/cache/reject di sessione non invocano M01; read e nuova operazione valida la invocano una volta, anche per CAS fallito o quota.

Il modello sessioni distingue client_id, sequence, digest canonico e kind, highwater, ultima risposta e indice; controlla retry identico, REQUEST_CONFLICT, STALE_SEQUENCE, SEQUENCE_GAP, cap1024 senza eviction e risultati CAS falliti/quote che consumano sequenza. Non ricava la correttezza dalla cache del nodo. Stato iniziale ignoto o conteggio/stato non osservato rende la proprietà INCONCLUSIVE. Snapshot e sessioni restaurate vengono confrontati con la storia precedente prima di usarli come baseline.

## Attestazioni e prefissi compattati

L'attestazione include cluster/config_hash, nodo, incarnazione, epoch, generazione, base/termine, commit/applied, provenienza e fingerprint di prefisso, immagine e vista WAL. Il contesto del produttore è distinto dai campi dell'evento: cambiarne nodo o incarnazione non trasferisce una prova a un altro attore. Generazioni canoniche `gen-N` restano binding diagnostici, non un'alternativa a CURRENT o un'autorizzazione GC.

Codifica del prefisso: `SHA256("QKV-DIAGNOSTIC-PREFIX-v1\0" || concat(BE64(index), BE64(term), BE64(len(raw)), raw))`, con tutte le entry canoniche contigue1..S. Non è un Merkle proof o certificato di quorum. L'immagine usa SHA256 dei byte QSN; la vista WAL usa `SHA256("QKV-DIAGNOSTIC-WALSTATE-v1\0" || json.Marshal(wal.State))`, nella struttura diagnostica v1 deterministica. I checksum dell'artefatto sono ulteriormente separati.

Il checker non si ferma agli hash: ricostruisce il prefisso dai **precedenti eventi committed osservati**, verifica termini/confini, ricalcola il fingerprint, esegue il riferimento KV/sessioni e confronta l'immagine validata. Verifica inoltre la relazione base/termine/checkpoint/suffisso e ogni entry committed del suffisso già nota. Install/restore possono riferirsi a un'immagine precedentemente verificata e byte-identica; questo lega il trasferimento materiale alla prova precedente, senza trasformarlo in consenso distribuito.

Immagine autonoma, hash autoconsistente o assenza di storia adeguata non bastano: PREFIX resta INCONCLUSIVE. I confini osservati vengono mantenuti come condizionali, evitando falsi FAIL sulle applicazioni successive solo perché manca un'attestazione. Alterazioni del contenuto sono provate anche dopo aver risigillato hash diagnostici e checksum, quindi i negativi non verificano soltanto il parser. Gli offset restano assoluti e il caso MaxUint64 del primo incremento è conservato.

## Commit e acknowledgement

COMMIT controlla ogni avanzamento osservato: sul leader richiede entry del termine corrente e risposta positiva di una replica distinta già ricevuta, con prefisso persistito compatibile; sul follower richiede propagazione effettivamente ricevuta e commit del leader precedentemente verificato, limitato al prefisso della richiesta. Controlla regressioni di termine/voto/checkpoint alle barriere. Un checkpoint recuperato al boot non viene accettato come commit distribuito se eccede la prova storica disponibile. Il registro e le correlazioni sono separati per incarnazione; un peer non può contare come il nodo stesso.

INV-06 verifica risposte positive vote/Append contro le barriere precedenti e la richiesta correlata. Per il successo client controlla risultato apply esatto, leadership, slot corrente distinto dall'indice originale, entry locale/checkpoint persistiti, commit indipendentemente giustificato e risposta peer compatibile già consegnata. Persistenza o quorum osservati più tardi non riparano un gap precedente. La sola presenza del commit index o un hash non prova queste condizioni.

Nei run M12 completi queste proprietà hanno PASS nel modello dichiarato. Una barriera non osservata, quorum insufficiente, traccia incompleta o ack snapshot non documentato resta INCONCLUSIVE. Nei test M13 isolati il checkpoint è preparato/letto realmente, ma non è una prova elettorale di maggioranza: **PREFIX/APPLY/KV possono passare mentre COMMIT/INV-06 restano INCONCLUSIVE**. Non viene attribuita a un singolo nodo una certificazione del cluster.

## Storie client e T-022

La ricerca usa precedenze `return(A) < invoke(B)`, non ordina assumendo gli indici Raft corretti. Raggruppa mutazioni con stessa identità e comando canonico; l'intervallo termina alla **prima** risposta definitiva. Retry GET ed errori di protocollo sessione rimangono osservazioni distinte. Unknown può essere omesso oppure incluso con effetto compatibile: viene provato anche il caso in cui una GET successiva ne richiede l'effetto. Not_admitted non aggiunge una mutazione.

Servono baseline vuota verificata, massimo12 operazioni logiche e budget di ricerca; deadline/esaurimento sono INCONCLUSIVE. Il massimo ammesso è100000 stati, i test usano50000. Il witness è deterministico. La riduzione rimuove tentativi solo se il medesimo checker continua a dimostrare FAIL, senza accettare candidati inconclusive.

`TestT022TwentyActualHistories`: seed1..20, due client/due chiavi,8 tentativi e7 operazioni logiche per storia; CAS riuscito/fallito, risposta persa, retry, vero crash del leader nel modello, restart, GET, PUT vuota e DELETE. Tutte trovano witness; una seconda ricerca riproduce il risultato. Il controesempio PUT completata → GET assente → retry viene rifiutato e ridotto a tentativi1/2. Rendendo il primo tentativo soltanto unknown il checker trova invece un ordine legale. La matrice separata verifica conflitto, gap, stale e retry di CAS fallito su core/sessioni reali, confrontati sia dal checker eventi sia dalla ricerca.

## Prove positive, negative e riproduzione

| Prova | Evidenza concreta |
|---|---|
| T-021 bounded |15 schedule distinti,3 nodi,3 proposte, seed7/42/117, crash1150/1250ms,0..2 fault: perdita risposta e crash processo; restart come recupero. Rete senza altri fault. INV-01/02/04/05, apply/KV/commit/ack verificati; ghost su leader futuri nei casi con crash. Il caso senza leader futuro è esplicitamente non esercitato, non trasformato in prova |
| M13 reale | WAL realmente sincronizzato, capture/pubblicazione, base4/commit10/ultimo11; InstallSnapshot tramite controller/RPC isolato, catch-up5..10 e restart con recovery effettivo. Entry11 non applicata; immagine KV/sessioni uguale. Nessun prefisso o stato sintetizzato al posto del recovery |
| Negativi apply/ack |10 casi nominali: apply prima commit, salto, doppio completion, payload sostituito, risultato/stato errati, indice originale perso, unknown promosso, ack client anticipato, risposta peer prima Sync. Inoltre seconda chiamata reale M01 su retry e stato cambiato da CAS fallito |
| Negativi commit/osservabilità | Commit di vecchio termine rifiutato; quorum tardivo non giustifica il passato. Mancanza di Sync, chiamate osservate, eventi o baseline rende INCONCLUSIVE |
| Negativi snapshot | Epoch obsoleta, replay del prefisso, suffisso speculativo, base/termine errati, digest falsificato, cluster/nodo/incarnazione sbagliati, suffisso incompatibile, KV errato e risultato CAS in cache alterato; attestazione o storia insufficienti INCONCLUSIVE |
| CLI/replay | Vecchio manifest immutato, nuovo trace serializzato/ricontrollato, input corrotti/versioni/argomenti rifiutati, nuovi report dettagliati con storia |

I FAIL delle fixture negative sono **attesi**. Ogni finding riporta proprietà, nodo, incarnazione/provenienza, primo evento/indice/termine, atteso/osservato e ReplayID. I test stampano `COUNTEREXAMPLE`, `T021_SCHEDULE`, `T022_HISTORY`, `T022_COUNTEREXAMPLE`, `M14_REAL_SNAPSHOT` e la matrice sessioni con dati riproducibili; non sono nuovi difetti osservati in produzione.

```sh
GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off \
  go build -o /tmp/quorumkv-check ./cmd/quorumkv-check
/tmp/quorumkv-check -replay docs/fixtures/m12-session-retry.json -detailed
/tmp/quorumkv-check -execution /path/diagnostic-trace-v1.json
./scripts/verify-m14-offline.sh
```

Exit0=PASS,1=FAIL,2=input invalido,3=INCONCLUSIVE. Il manifest M12 non esercita un prefisso compattato: il report globale può essere INCONCLUSIVE anche con apply/KV/commit/ack/storia PASS. Il file `-execution` viene soltanto letto; non riapre directory dati né autorizza manutenzione. Per rigenerare il caso M13 usare `go test -p=1 ./internal/snapshotinstall -run '^TestM14CheckerRealCompactionInstallAndRestart$' -count=1 -v -timeout=30s`; è replay delle evidenze serializzate e nuova prova controllata, non scheduling OS byte-identico.

## Verifiche e risorse

Go1.27.4 darwin/arm64, macOS27.2.1; M5/32GB dichiarati. GOMAXPROCS=2, package seriali, cache temporanea, GOPROXY=off/GOSUMDB=off; massimo tre nodi locali del run. Nessun download, cloud, benchmark prolungato o crash fisico. I process crash restano dei soli figli posseduti dai test storici. Ogni ispezione diagnostica è limitata e le chiamate callback non devono eseguire I/O bloccante o mutare il nodo.

| Verifica | Esito |
|---|---|
| Suite completa | `go test -p=1 ./... -count=1 -timeout=180s` PASS, senza esclusioni; anche le1788 immagini storiche M13 |
| Versione finale componenti modificati | Ripetizione safetycheck/snapshotinstall/CLI/snapshot/statemachine PASS; ultime ripetizioni dei tre componenti dopo la strumentazione worker:11.847s/2.143s/0.821s; snapshot37.554s/statemachine0.103s |
| Race nuovi componenti | PASS: safetycheck21.619s, snapshotinstall2.040s, CLI10.583s; selettore sotto |
| Race legacy rappresentativo | NamespaceAcceptanceFiveCases, FullCRCAndIncompleteTail, SavedReplayFixtures e manifest M12: PASS,5.256s; non l'enumerazione intera |
| T-024 | PASS: primo campione catch-up112.529ms, elezione+GET775.080ms; entrambe sotto3s con storage/CPU disponibili e quote non sature. Non benchmark M15 |
| T-030 | Config/public bind, payload MaxBody+1, chiavi/valori oltre cap, root0755 e permessi effettivi: PASS nella verifica dedicata |
| T-031 | PASS: processo sotto `examples/m14/offline.sb`, tentativo esterno rifiutato prima della connessione e ciclo managed completo su loopback;3.46s nel primo run positivo. Host non riconfigurato |
| Statico/formati/documenti | gofmt, vet, build ARM64, fixture canoniche e link/parità IT/EN PASS; verifica processi finale registrata sotto |

Selettore effettivo: `go test -race -p=1 ./internal/safetycheck ./internal/snapshotinstall ./cmd/quorumkv-check -run 'Test(Execution.*|HistoryFirstCompletedUnknownAndReduction|HistoryUnknownMayBeRequiredByLaterRead|M14Checker.*|DetailedAndExecutionDiagnosticInputs|SavedManifestReadOnlyAndInconclusiveExit|InvalidCheckerInput)$' -count=1 -timeout=75s`. Non include le20 storie o i15 schedule completi sotto strumentazione: usa i casi rappresentativi di apply/sessioni/ack, la storia negativa e unknown, e il caso M13 a base4 con restore/install/restart. Il sottoinsieme namespace usa `-run '^(TestNamespaceAcceptanceFiveCases|TestNamespaceFullCRCAndIncompleteTail|TestNamespaceSavedReplayFixtures|TestSavedManifestFixtureReplay)$' -timeout=45s` sul solo faultsim. Entrambi PASS.

Le ultime verifiche sui materiali parziali sono PASS nativo (snapshotinstall0.492s/checker1.006s) e race (2.097s/10.605s). Il caso `TestExecutionRecoveredCheckpointNeedsHistoricalProof` verifica esplicitamente il checkpoint recuperato senza prova pregressa: dopo l'ultima precisazione sono ripetuti tutti i test safetycheck (12.391s), il caso con race (4.202s), vet e build, tutti PASS.

La suite completa è stata eseguita una volta e i componenti interessati sono stati ripetuti sulla versione finale; gli ultimi soli campi diagnostici del report sono verificati anche da `TestDetailedAndExecutionDiagnosticInputs`, `TestExecutionActualM12ApplyKVAndDurableACK` e `TestPositiveScopedResultsAndReadOnly` (CLI0.704s/checker0.601s), seguiti da vet/build. Le aspettative statiche del validatore fixture restano distinte dai test Go dei parser/recovery, inclusi nella suite.

Il precedente race da90s resta **TIMEOUT**, non PASS: era nel walk PublicationCoverage, con stack attivo in serializzazione JSON/materializzazione del modello. Suite ordinaria completa e sottoinsieme race avanzano e terminano; evidenza compatibile soprattutto con costo dell'enumerazione strumentata, non prova matematica di assenza di stallo in ogni schedule. Questo sprint non ripete l'intero state-space sotto race né aumenta indiscriminatamente il timeout.

Primo race dello sprint: **FAIL del test harness**, contesto5s condiviso fra raccolta e più check, che produceva correttamente INCONCLUSIVE. Il caso è ridotto a tre operazioni senza aumentare quel budget. Nella prima ripetizione il selettore della fixture confondeva un CAS fallito nuovo con il suo retry cached; corretto selezionando anche l'indice originale. Non sono segnalazioni di data race o regressioni M13. Un'altra ripetizione snapshot senza accesso alle porte locali è stata rifiutata dall'ambiente (`bind: operation not permitted`): non viene contata come PASS; è ripetuta nel contesto autorizzato.

La prima prova dello script offline è fallita per il percorso relativo delle fixture, poi corretto senza cambiare policy o database. Lo script compila prima di applicare il blocco di rete al figlio, non modifica impostazioni globali. Verifica EPERM/EACCES verso192.0.2.1 e completa il ciclo reale PUT/GET/DELETE/CAS/dedup/compaction/InstallSnapshot/failover/GC offline/fencing/restart. Ultima esecuzione dello script PASS in4.48s; errore osservato del probe: `connect: operation not permitted`. Lo skip ordinario del test T-031 non è conteggiato come verifica: vale soltanto l'esecuzione esplicita dello script.

Log rigenerabili sotto `/tmp/quorumkv-m14-sprint-`: full, targeted, snapshot, history, schedules, availability, offline, security, race e successive correzioni, vet, build, fixtures. Il repository contiene test, scenari deterministici e comandi; la loro validità non dipende dalla permanenza dei log temporanei.

## Accettazione e obblighi realmente residui

| Requisito originale | Stato e prova ottenuta |
|---|---|
| NFR-001 / AC-021 / T-021 | PARTIALLY VERIFIED:15 schedule base zero e nuovo controllo commit/apply/ack; prefissi M13 verificati separatamente. Non chiuso il confronto ghost di tutti i leader futuri attraverso compaction nel medesimo stream Raft |
| NFR-002 / AC-022 / T-022 | VERIFIED nel dominio ufficiale delle20 storie piccole, witness, controesempio ridotto, unknown e prima risposta definitiva |
| NFR-004 / AC-024 / T-024 | VERIFIED nel target locale condizionato di3s, follower catch-up e leader stop con GET successiva |
| NFR-010 / AC-030 / T-030 | VERIFIED nella suite dedicata riportata sopra; nessuna esposizione di rete nuova |
| NFR-011 / AC-031 / T-031 | VERIFIED nell'integrazione offline autonoma con traffico esterno negato al processo e loopback funzionante |
| C-03 generale | CONDITIONALLY READY, non chiuso dalla somma di prove indipendenti non ancora correlate nel servizio completo |

| Requisito originale residuo | Evidenza già ottenuta | Intervento/prova mancante | Problema di correttezza osservato | Test conclusivo necessario |
|---|---|---|---|---|
| NFR-001 / AC-021 / T-021, ghost dopo compaction | Ghost conservato M12,15 schedule e attestazioni M13 con storia precedente, InstallSnapshot/restart reali | Alimentare lo stesso checker generale con i leader effettivi e i prefissi verificati durante compaction/install/failover managed; non basta confrontare gli attuali log troncati | Nessuna violazione runtime dimostrata; copertura congiunta INCONCLUSIVE | Tre nodi, storia committed raccolta prima del taglio, cambio leader dopo compaction e follower installato, confronto del nuovo leader contro tutto il ghost; negativo che omette/modifica un commit nel prefisso |
| C-03, correlazione completa ack/apply/snapshot | Barriere e quorum/ack M12 PASS; File.Sync, recovery e immagini/sessioni M13 verificati; i singoli test M13 storici preservano gli ack | Correlare nel servizio managed richiesta/RPC, pubblicazione durevole, ack finale InstallSnapshot, progresso leader, apply e completamento HTTP. Chunk parziale non è prova di replica; mancano questi eventi runtime nel nuovo stream | Nessuna regressione dimostrata; COMMIT/INV-06 M13 isolati INCONCLUSIVE, non certificati da un hash | Ack finale perso/cambio termine e ack anticipato rispetto a CURRENT durevole, verificati dal nuovo checker con quorum distinto e indici assoluti; produzione invariata |

Non serve una nuova decisione di formato database o una nuova garanzia fisica per questi residui: sono lavoro di integrazione/verifica ancora da completare. Non si introduce una catena di approvazioni o si sposta lavoro M13/M15. M14 resta **IN PROGRESS — EXACT REMAINING REQUIREMENTS**.

M13 resta **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**:66 tagli/1788 immagini/12 negativi P2 e CRC-A13 fail-closed conservati, nessun fallback B o promozione di P1-finale a safety globale. Relazioni storiche, ADR, fixture canoniche e dipendenze invariate. HEAD finale `08ab2fc` verificato, identico alla baseline; modifiche lasciate al responsabile senza commit. Costo aggiuntivo **0 €**; M15 non iniziata.

Controllo finale processi in sola lettura: nessun processo QuorumKV o binario di test Go residuo. Link, fence, ID, blocchi tecnici, tabelle e valori misurati IT/EN verificati; nessun placeholder. Working tree finale contiene soltanto le modifiche dello sprint e resta senza commit.
