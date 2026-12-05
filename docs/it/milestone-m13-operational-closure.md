# M13 — Chiusura operativa v2

[Indice](README.md) · [English](../en/milestone-m13-operational-closure.md) · [Accettazione precedente](milestone-m13-final-acceptance.md)

5 dicembre 2026. **M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**. OP-M13-01 e OP-M13-02 sono approvate dal mandato del responsabile; questa relazione registra implementazione ed evidenze, senza approvare altre opzioni runtime. GC runtime disabilitata. M14/M15 non iniziate.

## Baseline e decisioni ratificate

Working tree iniziale pulito, HEAD `3fa2d20` (`docs(storage): record M13 acceptance results and operational blockers`), seguito nello storico osservato da `0dff070`, `714ae73`, `87dbcf2`, `d9652a5`. Sprint conclusivo e N già registrati e preservati. Nessun reset/clean o commit dell'agente.

- **OP-M13-01 — ACCEPTED:** ingresso operativo v2 esplicito, con bootstrap, CURRENT/base nonzero, C/F/G/L.3 e trigger L.2 esistenti. Il percorso WAL-only storico resta disponibile su root non gestite; nessuna migrazione v1→v2.
- **OP-M13-02 — ACCEPTED:** una manutenzione offline di un cluster locale gestito, tre nodi cooperativi completamente drenati, ownership/lock verificati e una sola G. Include il fencing amministrativo durevole minimo autorizzato dal mandato. H.1/J restano identici nella policy; non sono autorizzate GC live, adozione arbitraria o auto-resume.

Confronto ADR-005/010, H.1, J/K e L.2: il nuovo registro amministrativo è separato da snapshot/WAL/CURRENT, non cambia autorità, significato di Sync/commit/voto o risultati client. A/B e copertura completa rimangono obbligatorie. La precedente limitazione “serve approvazione per startup/manutenzione operativa e fencing host” è estesa espressamente da OP-M13, non ignorata. Le appendici OP nei due ADR registrano solo questo ampliamento; Fase I resta PROPOSED.

## Componenti collegati

| Collegamento operativo | Implementazione riutilizzata e garanzia |
|---|---|
| `quorumkv managed init` | Config.Parse v2, BootstrapSessions, snapshot iniziale e identità esistenti; tre root nuove private, nessuna adozione |
| `quorumkv managed node` / node.StartManaged | Lease cluster condiviso, OpenManaged→reader snapshot-aware C, servizio Raft esistente e RPC F; nessun runtime parallelo |
| Trigger operativo | Stessa macchina N/P/W/R/D/X e worker G/L.3, default 6291456 byte/2000 entry applicate/30000ms; una admission, progresso reale, cooldown dalla fine, Evaluate/Rearm distinti, nessun ticker aggiunto |
| Pubblicazione/handoff | Publisher B/G, suffisso e hard state aggiornati, CURRENT durevole, writer/core coerenti; nessun unlink dalla compaction |
| InstallSnapshot | Factory F esistente, digest/offset/epoch/ACK e catch-up; nessun progresso dal solo chunk |
| Piano/manutenzione | InspectGC, gcCovered, planner e **unico executor H.1**; adattatore gestito acquisisce capability nuova senza duplicare il loop di unlink |
| Recovery readonly amministrativo | offlineRead/offlineScan estratti dal test K in helper comuni; Replay senza repair e PrepareCompaction/RecoverCommitted esistenti, con C e sessioni per nodo |

I nomi ForTesting di alcuni adattatori interni storici non sono flag operativi: l'ingresso managed è reale e usa i valori prodotto. L'override privato per clock/soglia dei test non è raggiungibile da CLI/config ed è rifiutato fuori dalle root temporanee storiche. Un test separato avvia il percorso con default veri su directory gestite **fuori** da tali root. Il test CLI lancia tre processi reali dello stesso Run usato dal binario, senza override.

## Utilizzo operativo v2

Compilare con il comando di build già previsto (`go build -o /tmp/quorumkv ./cmd/quorumkv`). Preparare tre file JSON v2 privati, partendo dagli [esempi M11](../../examples/m11/n1.json), con stesso cluster/membri/hash, node_id distinti e `data_dir` assolute **HOME_CLUSTER/n1**, **HOME_CLUSTER/n2**, **HOME_CLUSTER/n3**. HOME_CLUSTER deve essere un percorso canonico APFS ancora inesistente, sotto un padre già presente; i file di configurazione restano fuori da HOME_CLUSTER. Non passare il contenitore della fixture `configuration-v2-sessions.json` come configurazione.

```sh
umask 077
/tmp/quorumkv managed init -home /percorso/cluster -configs /percorso/n1.json,/percorso/n2.json,/percorso/n3.json
/tmp/quorumkv managed node -home /percorso/cluster -node n1 -authorization "$AUTH"
/tmp/quorumkv managed node -home /percorso/cluster -node n2 -authorization "$AUTH"
/tmp/quorumkv managed node -home /percorso/cluster -node n3 -authorization "$AUTH"
```

Init restituisce JSON `{"authorization":"…"}` soltanto dopo tutte le barriere/chiusure. Conservare il valore privatamente fuori dalle directory dati e assegnarlo ad AUTH; i tre comandi node vanno eseguiti in terminali/processi distinti. Non è un account o servizio di autenticazione: è il permesso locale di riavvio controllato dal supervisore. La sua disponibilità non implica sicurezza contro il proprietario malevolo del filesystem. Non pubblicarlo nei log applicativi. Tutti gli endpoint restano quelli HTTP/RPC loopback esistenti; nessun HTTP amministrativo nuovo.

L'avvio non esegue bootstrap implicito: init crea solo root nuove. Non copiare root, alterare marker o adottare directory M11/v1 già esistenti. Il comando storico `quorumkv node -config FILE [-bootstrap]` conserva il comportamento sulle root non gestite; una root managed rifiuta quel percorso e gli opener legacy prima di aprire writer. Sul percorso gestito il bootstrap è v2; una root v1 non viene convertita.

La prima compaction attende almeno 30 s dal boot e richiede `(B>=6MiB OR A-b>=2000) AND A>b`; l'intervallo successivo parte dal terminale reale, anche fallito. Default e hash config non cambiano. Un latch D non viene cancellato da un semplice Evaluate; correzione della causa e nuovo avvio verificato oppure Rearm nel contratto proprietario, mai retry a ciclo. La CLI non espone parametri sintetici né un endpoint di riarmo. Se quote/riserve o inventario non consentono il lavoro, rifiuto/disarmo/fail-closed secondo L.2, senza cancellare dati. Il perimetro operativo K mantiene al massimo tre generazioni per root: il modo managed rifiuta una quarta pubblicazione come limite di ammissione, prima degli effetti. Il guard è applicato al trigger, alle nuove ricezioni InstallSnapshot e al publisher finale; i retry obsoleti conservano le risposte F già previste. Alla terza generazione occorre manutenzione offline. Non è una nuova retention: se G/B non sono qualificate, il cleanup resta vietato e il progresso può essere limitato dalla quota, senza forzare cancellazioni.

## Manutenzione offline e provenienza

Il primo perimetro supportato è **solo creazione**, non adozione. Init minta tre directory sotto il nuovo home, registra configurazioni e identità reali device/inode di home, LOCK cluster, root e LOCK dei nodi; pubblica MANAGED privato in ogni root. Configurazioni/identità/hash, tipo/nlink/permessi, APFS, radice canonica e inventario sono rivalidati. Un marker copiato o una root con inode diverso non è una capability valida. Il registro non prova da solo assenza di processi: i nodi trattengono un **flock condiviso cluster** fino a drain/Close; l'amministratore richiede **flock esclusivo** e poi tre LOCK esistenti in ordine NodeID. Reader/RPC/applier/writer cooperativi devono essere terminati prima del rilascio del lease. Close incerta del writer conserva il lease fino all'uscita del processo. Non si pretende un censimento kernel di consumatori estranei.

Fermare tutti e tre i nodi con SIGTERM e attenderne l'uscita. Poi:

```sh
/tmp/quorumkv managed diagnose -home /percorso/cluster
/tmp/quorumkv managed plan -home /percorso/cluster -target n1
/tmp/quorumkv managed gc -home /percorso/cluster -target n1 -candidate gen-N
```

Plan è dry-run sotto esclusione reale, senza fence/write/unlink. Il candidato esatto deve essere ripetuto nel comando gc; il piano viene ricostruito e rivalidato, non accettato da JSON modificato. Se B o G non sono eleggibili, **rifiuto senza delete**. Una G sola, nessuna TTL/soglia disco o cleanup generalizzato. Occorre la copertura H.1 del checkpoint e di **tutto** il suffisso, incluse speculative; B rimane archivio al proprio checkpoint, mai fallback degli ultimi successi.

GC restituisce JSON con piano, sei azioni, percorsi rimossi e **nuova authorization**, dopo le verifiche e le chiusure. Il vecchio valore è revocato: sostituire AUTH prima di riavviare esplicitamente i tre comandi node. Nessun comando amministrativo riavvia nodi automaticamente. I file sconosciuti, CURRENT.tmp, corruzione, quota o identità/inventario cambiati bloccano l'operazione. Il registro è un home esclusivo del cluster: non inserirvi file extra di configurazione/log.

## Fencing durevole e perché non basta un marker

Formato amministrativo v1 bounded: STATE nell'home, MANAGED e FENCE nelle root. Envelope JSON con Payload e SHA-256; limite STATE 64 KiB, controlli per-root 4 KiB. Nessuna modifica dei formati QWAL/QSN1, identità/config v2 o selezione CURRENT. STATE contiene tre binding, hash del permesso e, durante manutenzione, session ID/certificato statico delle identità/hash protetti e dello stato autorevole per nodo/B. Non memorizza avanzamento dei passi di GC: **nessun journal o auto-resume**.

Ordine prima del primo unlink:

1. Esclusione cluster, tre lock esistenti, prova di provenienza, inventario/recovery e quota riservata per fence/control.
2. Generazione di un nuovo permesso casuale, tenuto solo in memoria; revoca durevole di quello vecchio in STATE, modo fenced, certificato preoperazione.
3. Pubblicazione FENCE su **tutte tre** le root: file nuovo `.next`, WriteAll, File.Sync, Close verificata, rename, fsync/Close directory tramite adapter approvato. Anche STATE usa questo ordine. Staging su errore conservato.
4. Rilettura/rivalidazione dei tre fence, lock/identità e protected set, poi ticket H.1 nuovo e rivalidato.
5. Unico loop esistente: unlink G/wal → Sync G → unlink G/snapshot → Sync G → rmdir G → Sync root.

Prima di rimuovere i fence: piena verifica CURRENT/A, B indipendente, dipendenze, raw WAL/hard state e KV/sessioni uguali al certificato, chiusura dei descrittori dell'executor. Rimozione dei fence e Sync delle tre root, poi STATE ready sincronizzato. **Il nuovo permesso viene consegnato solo dopo Close di tutti i lock e del supervisore senza errori.** Se il processo muore o Close fallisce anche dopo Sync riuscita, il nuovo valore non è stato consegnato; il vecchio non apre alcun nodo. Questo copre anche il caso in cui ready sia materialmente visibile ma l'esito finale sia incerto: il solo marker/rename non autorizza il restart.

Lo startup verifica checksum/versione, staging/incompletezza, modalità, permesso, root/lock/MANAGED e FENCE **prima** dei writer/listener. Le root gestite sono rifiutate anche dagli opener WAL-only e dal generic Acquire. Gli operatori cooperativi non possono aggirare l'esclusione scegliendo il vecchio flag di startup. File/inode corrotti o non verificabili producono rifiuto conservativo.

## Errore, quarantena e risoluzione esplicita

Dopo un errore/parziale/exit del supervisore: nessun altro unlink, rollback, scelta di B o riavvio automatico; root e residui G restano. Il registro fenced, il permesso revocato e i fence per-root conservano il blocco dopo l'uscita del processo. Non cancellarli a mano.

```sh
/tmp/quorumkv managed diagnose -home /percorso/cluster
/tmp/quorumkv managed resolve -home /percorso/cluster -session ID_DALLA_DIAGNOSI
```

Resolve è un'autorizzazione amministrativa **esplicita**: riacquisisce tutti i lock, confronta file/identità/hash protetti e recovery autorevole/B con il certificato pre-unlink. Ammette solo l'assenza del sottoinsieme conosciuto di G; nessuna ricostruzione o ripresa delle cancellazioni. Se qualcosa di protetto è cambiato o non valido, rifiuta e lascia il blocco. Dopo verifica riuscita ruota nuovamente il permesso, completa durevolmente l'uscita, chiude e restituisce il nuovo valore. Il residuo G parziale resta in quarantena; può disarmare una futura compaction per inventario incompleto, non viene normalizzato per far ripartire il trigger.

Se STATE.next è rimasto **prima** della pubblicazione del fence centrale, la diagnosi mostra `unpublished_control=true` e modo ready: usare solo allora `-session abort-unpublished-fence`. Questa via verifica inventari/recovery e assenza di fence nelle tre root prima di eliminare lo staging **amministrativo** non pubblicato e ruotare il permesso. Non tocca WAL/snapshot. STATE illeggibile/corrotto o root/provenienza non verificabili non sono riparati da questa procedura: restano fail-closed. Smarrimento di un permesso fuori da una manutenzione attestata non autorizza un reset delle directory.

## Evidenze eseguite

| Prova | Risultato concreto |
|---|---|
| Ingresso supportato | TestManagedCLIRealThreeProcesses: init e tre processi reali attraverso server.Run/managed node, valori prodotto; leader/quorum/CAS/GET/retry e restart, manutenzione rifiutata con runtime attivo |
| Ciclo completo | TestManagedOperationalLifecycleAndGC: StartManaged supportato, clock/soglia sintetici solo nel test; 29999/30000 ms, due compaction naturali, follower vuoto alla nascita/InstallSnapshot, failover term maggiore, restart base nonzero, originale CAS riuscito/fallito e confronto completo KV/sessioni prima/dopo GC |
| Limite operativo | Regressione quarta generazione: prima della correzione il ciclo ammetteva attempt3/gen-4 e usciva dall'inventario K; ora rifiuto P/Quota con attempt2, nessun quarto file. Soglie L.2 e policy H.1 invariate |
| Retention naturale | Prima capture staccata mentre le scritture avanzano; seconda capture al checkpoint della G chiusa, senza alterare file/metadati per forzare eleggibilità. A=gen-3, B=gen-2, G=gen-1; sei azioni esatte e tre percorsi rimossi |
| Fuori dal vecchio perimetro temporaneo | TestManagedProductionDefaultsOutsideTemporaryRoots: startup e inventario con default reali su nuove root private sotto il progetto, non sotto os.TempDir |
| Attori e lock | Test con worker capture sospeso, HTTP realmente in corso (100-continue/body non completato), nodo attivo, cluster lease e LOCK nodo occupato: rifiuto senza unlink |
| Preflight negativo | TestManagedPreflightRefusals: root sconosciuta, MANAGED non verificabile, CURRENT invalido, B corrotta, file ignoti, inventario cambiato dopo plan |
| Fence/errori | TestManagedFencingFaultsAndExplicitResolution: STATE prima Sync, FENCE prima Sync anche sulla terza root, errore Sync directory dopo rename, errore Close riportato dopo Sync, rimozione fence incompleta, Close supervisore, primo unlink riuscito; nessun permesso dopo incertezza, vecchio permesso rifiutato sui tre nodi, risoluzione verificata e GET preservata |
| Crash supervisore | TestManagedSupervisorCrashFencesAllNodes: figli posseduti con exit73 prima unlink e dopo primo unlink, parent riapre dopo vera perdita dei lock; entrambi gli ingressi gestito/legacy rifiutati, poi verifica esplicita e recovery |
| Corruzione/quota | TestManagedCorruptAdministrativeStateIsFailClosed; TestManagedFenceReservationBoundary ai confini−1/0/+1, più test quota H.1/K e admission L.3 rieseguiti |

Le prove storiche su suffisso ancora speculativo, doppio voto, chunk/ACK perso e cambio epoch restano i test nominati nel [pacchetto finale precedente](milestone-m13-final-acceptance.md), rieseguiti nelle regressioni pertinenti. I nuovi clock/test seam non sono disponibili come configurazione operativa. Gli scenari reali OS conservano scheduling non deterministico; seed/trace N e manifest MNS mantengono il proprio significato, non si dichiara replay byte-identico di tre processi OS.

Verifiche realmente eseguite su Go 1.27.4 darwin/arm64, macOS 27.2.1, GOMAXPROCS=2, cache temporanea, GOPROXY=off/GOSUMDB=off; nessun download. Tutte PASS:

| Verifica | Comando / evidenza |
|---|---|
| Nuovi ingressi/GC/fencing | `go test -p=1 ./internal/node ./internal/server ./internal/snapshot -run '^TestManaged' -count=1 -v -timeout=120s`; log `/tmp/quorumkv-operational-native.log` |
| Regressioni | `go test -p=1 ./... -count=1 -timeout=180s -skip '^TestNamespace(PublicationCoverage\|CleanupCoverageAndRestart)$'`; log `/tmp/quorumkv-operational-full.log`, inclusi recovery, dedup, InstallSnapshot, trigger, H.1/K, primitive e compatibilità v1/v2 |
| Modello/reporting storico | Escluse **solo le due enumerazioni** del walk da 1788 immagini già verificate e non modificate, come richiesto. Restanti test faultsim, replay fixture, CRC/tail, controlli negativi e reporting M.5 eseguiti. Modello/reporter/fixture byte-identici alla baseline |
| Race mirato | Sei package node/server/snapshot/wal/storagefs/raft, filtro Managed/CompactionTrigger/ControlledInstall/OfflineGate2PartialSyncQuotaAndRestartRefusal/CompactionAdmission/AcquireExisting; log `/tmp/quorumkv-operational-race.log` |
| Ultimi controlli mirati | Race sui nuovi casi terzo fence/Sync directory e CLI readonly (`operational-final-targeted.log`), poi ciclo completo/capability non copiabile (`operational-capability.log`), sotto `/tmp/quorumkv-…` |
| Statico/build/formato | gofmt; `go vet -p=1 ./...`; `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; `git diff --check` |
| Fixture/dipendenze | `python3 docs/fixtures/verify_canonical_v1.py` PASS; go.mod, fixture e codec invariati, nessuna dipendenza aggiunta |
| Lingue e lifecycle | Parità semantica/link/ID/contratti verificati; nessun processo di test residuo al controllo finale |

Il filtro race effettivo è `Test(Managed|CompactionTrigger|ControlledInstall|OfflineGate2PartialSyncQuotaAndRestartRefusal|CompactionAdmission|AcquireExisting)`, count 1/timeout 180 s. Il package storagefs non aveva test con quei nomi nel filtro, quindi non viene dichiarato un suo caso race autonomo eseguito: i suoi lock sono strumentati e usati dai test gestiti, e la suite completa esegue le prove primitive. I figli helper saltano normalmente senza env dedicato; i parent hanno eseguito i crash reali sopra indicati.

La prima prova fuori dai temporanei con parametri sintetici è stata correttamente rifiutata dal guard esistente: il test finale fuori TempDir usa i default veri, senza indebolire quel guard. Gli errori iniziali di costruzione della richiesta HTTP di test sono stati corretti usando l'Host previsto dal contratto; nessuna modifica degli outcome per accettare richieste invalide. Un piccolo fixture fallito posseduto dal test è conservato fuori dal repository sotto `/private/tmp/quorumkv-managed-failed-fixture-1703499450`, non adottato o riutilizzato come root operativa. La regressione della quarta generazione è stata eseguita prima e dopo la correzione (`/tmp/quorumkv-operational-generation-red.log` FAIL previsto, `…-green.log` PASS); poi sono state ripetute regressioni e race della versione finale. Nessuna relazione storica riscritta per nascondere risultati negativi.

## Accettazione, storia preservata e Git

| Obbligo | Stato finale nel perimetro M13 |
|---|---|
| Ingresso operativo v2, compaction/install/restart | VERIFIED attraverso CLI/API supportate; storico WAL-only e v1 conservati |
| Offline managed + fencing persistente | VERIFIED nel solo cluster locale creato/registrato, tre nodi cooperativi, una G e risoluzione esplicita |
| FR-015/AC-015/T-015 | Obblighi M13 VERIFIED; prove install/epoch/retry precedenti più nuovo ingresso |
| FR-016/AC-016/T-016 | Obblighi M13 VERIFIED nel dominio finito dichiarato e nuovi test amministrativi; P2 totale e safety globale non dedotte |
| NFR-006/AC-026/T-026 | Sottoinsieme M13 quote/picco/install/compaction VERIFIED; parte RAM/CPU/report completo resta M15 |
| C-01/OQ-05 | Confermato; formato snapshot/WAL e fixture invariati, formato amministrativo distinto documentato |
| C-02/OQ-01 | Obblighi locali M13 verificati; limiti hardware/OS/power loss invariati, nessuna certificazione APFS |
| C-03 | Parte M13 verificata; complessivo CONDITIONALLY READY per il checker e le attività esplicitamente M14 |
| M14 / M15 | NOT STARTED; nessun checker generale/benchmark anticipato |

I precedenti 66 tagli, 1788 immagini, 12 P2 negative, CRC-A13 fail-closed, assi P1-materiale/P1-finale/P2 e limiti A/B sono preservati senza risigillare fixture o modificare modello/reporting. P1-finale non sostituisce recovery autorevole; nessuna trasformazione di FAIL in PASS. Restano le misure precedenti e l'evidenza dei 1932 byte liberati del ciclo N. I nuovi test dimostrano l'operatività e il fencing, non aggiungono immagini all'esplorazione MNS né prove di power loss fisico.

**M13 COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED.** I due blocchi operativi precedenti sono risolti entro OP-M13-01/02. Nessun obbligo M13 residuo nel perimetro approvato; GC runtime, root arbitrarie, operatori ostili/non cooperativi, adozione/migrazione, autoriparazione e resistenza fisica non sono funzionalità accettate.

Git finale HEAD 3fa2d20 invariato; modifiche limitate a collegamenti node/server/Raft/WAL, lease/fencing, adapter GC e helper K comuni, test e documentazione bilingue. Le vecchie relazioni conservano gli esiti storici. Nessun commit, reset/clean, dipendenza nuova o processo residuo. Budget aggiuntivo **0 €**; nessun cloud/servizio a pagamento, Docker/VM o stress disco.
