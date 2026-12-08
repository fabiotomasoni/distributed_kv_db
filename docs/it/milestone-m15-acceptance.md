# M15 — Accettazione delle misure limitate e delle risorse

[Indice](README.md) · [English](../en/milestone-m15-acceptance.md)

8 dicembre 2026. **M15 COMPLETED — ACCEPTANCE VERIFIED**, nel perimetro originale NFR-005/AC-025/T-025 e NFR-006/AC-026/T-026. M13 e M14 conservano l'accettazione documentata. M16 non iniziata. Costo aggiuntivo **€0**. Nessuna ottimizzazione o modifica al codice di produzione.

## Baseline e deliverable

Working tree iniziale pulita; chiusura M14 registrata dal responsabile nel commit HEAD `3d5e8e0a765e9d3ca9a0ebea49835088d94298c0`. Verificate le cinque revisioni3d5e8e0/a25fa91/08ab2fc/3d5ea00/3fa2d20. Nessun reset/clean/commit. Lette roadmap/strategie bilingui, requisiti/criteri originali, profilo risorse, ADR applicabili persistenza/sessioni/offline, relazioni finali/operative M13/M14, avvio managed, checker, trigger, GC offline e fencing. Gli esiti storici rimangono tali.

Fonti ufficiali: [roadmap](implementation-roadmap.md), [requisiti](requirements.md), [criteri](acceptance-criteria.md), [test](testing-strategy.md), [contratto risorse](performance-and-resources.md), [chiusura operativa M13](milestone-m13-operational-closure.md), [checker/accettazione M14](milestone-m14-final-acceptance.md). M15 consegna baseline latenza/risorse e report campioni/limiti, senza un nuovo progetto di consenso.

| Requisito M15 | Evidenza all'ingresso | Lavoro/stato | Test conclusivo |
|---|---|---|---|
| NFR-005 / AC-025 / T-025 | Nessuna baseline prestazionale operativa | ACTION REQUIRED → VERIFIED: campioni managed reali, errori, throughput, media/p95/p99 | Nove finestre limitate e ricalcolo indipendente dei campioni |
| NFR-006 / AC-026 / T-026 quote logiche/code/disco | VERIFIED: limiti e admission deterministici M01/M02/M13 | VERIFIED, casi originali rieseguiti con CPU/RSS nativi | Confini chiavi/byte, coda bloccata, rifiuto simulato directory/riserva controllo |
| T-026 RAM/CPU e report completo | ACTION REQUIRED; parte esplicitamente rinviata da M13 | VERIFIED: tre processi reali, idle/carico, heap e storage | Campioni risorse e test quota originali |
| T-026 compaction/install/retention/cleanup | VERIFIED: safety/prenotazioni picco M13 | VERIFIED; ulteriore ciclo managed misurato, GC offline e confronto completo stato/sessioni | TestM15ManagedLifecycleResources |
| NFR-007 / T-027 manutenzione della milestone | Richiesta a ogni milestone | VERIFIED: relazioni parallele, link/ID/blocchi tecnici | Validazione bilingue |
| Demo/inventario M16; GC runtime; crash fisico | OUT OF SCOPE | OUT OF SCOPE; non attivati o riassegnati | Gate successivi originali invariati |

Nessuna nuova decisione di safety necessaria. Nessun elemento BLOCKED nel perimetro ufficiale M15.

## Metodo e ambiente

Go1.27.4, darwin/arm64, macOS27.2.1/26B131, MacBook Pro M5/32GB dichiarati. Alimentazione a batteria al35% iniziale. Cache OS calda; nessun flush/reboot. Ogni nodo usa GOMAXPROCS=2 e target morbido GOMEMLIMIT=192MiB documentato. Nessuna dipendenza/cloud/account/container/GPU aggiuntiva. Endpoint del carico letteralmente loopback. I tre processi nativi `quorumkv managed node` ereditano il profilo esistente che nega rete esterna; un probe separato negato192.0.2.1 verifica l'enforcement. Il supervisore usa soltanto PID posseduti/comandi locali/loopback; rimane fuori dal profilo per leggere le statistiche macOS.

L'[evidenza versionata selezionata](../measurements/m15-baseline-v1.json) conserva configurazioni v2 esatte dei tre nodi, porte/directory, toolchain/revisione, alimentazione/swap/thermal, tentativi KV grezzi, campioni RSS/CPU/file, assert quota e misure lifecycle. Circa434KB, separati da formati database e fixture canoniche. Omesse soltanto le cronologie diagnostiche ripetute dagli snapshot metriche; conservati heap/cursori necessari. Lo SHA della sorgente temporanea completa attesta integrità, non autenticazione. Dirty=true riguarda esclusivamente il nuovo lavoro M15; i sorgenti di produzione corrispondono a HEAD.

Preparazione distinta da1000 richieste,25.967s:1000 chiavi con valori128 byte,133000 byte logici per copia. È esclusa da latenze/finestre e non nascosta nel limite720 dei trial. Ogni trial riapre il medesimo dataset managed:2s warm-up più10s di completamenti, massimo720 tentativi fra i due intervalli, fino a15s compresi drain/monitoraggio. L'ammissione si ferma a12s anche se il client non sostiene il carico offerto. Nessun retry o riclassificazione: esiti diversi da completed/OK invalidano il run. GET confronta i byte con il valore noto; PUT usa client distinti e sequenze crescenti.

Nove trial: GET-only, PUT-only,80% GET/20% PUT a concorrenza1, poi4, poi8 soltanto dopo i controlli risorse precedenti. Una ripetizione iniziale per profilo, input/sequenza chiavi14 fissi; elezioni di produzione e scheduling OS non sono inizializzati da seed. Carico offerto limitato deliberatamente a60 tentativi/s con pianificazione sincronizzata dei client. Sono **baseline a carico imposto, non throughput di saturazione**. Concorrenza massima8,462 o720 richieste/trial, totale5706 tentativi fra misura/warm-up più1000 preload distinti. Nessun benchmark ripetuto dopo l'esperimento valido.

Throughput: completamenti in[2,12) divisi per10 secondi monotoni; può includere un'operazione che attraversa il confine del warm-up. Media/p95/p99 sul medesimo sottoinsieme, nearest-rank. Invocazione→risposta comprende attese HTTP/Raft/Sync/apply effettive. Disponibili latenze grezze di ogni tentativo ammesso; errori=0 e unknown=0 in tutte le finestre valide, nessun effetto logico di duplicazione/retry. Qui latenze di successo e tutti i tentativi coincidono. Il verificatore rifiuta p99 alterato, errori falsificati e trial mancanti.

Diagnostica execution M14 disabilitata nei nodi benchmark; metriche ordinarie di produzione attive. Il monitor campiona RSS/tempo CPU cumulativo dei PID posseduti e metriche/file circa ogni secondo. Il delta CPU comprende warm-up/campionamento, non esattamente i dieci secondi; idle è un intervallo distinto di circa un secondo prima di ogni trial. Avvio processo→primo status dopo replay completato misurato separatamente con polling25ms: non è latenza pura del worker recovery. Nessun test/build intensivo avviato durante le finestre valide.

## Campioni effettivi di latenza

Tutte le righe: errori0/unknown0, una finestra ciascuna. Latenze ms; RSS somma dei picchi campionati dei tre processi, MB decimali. Nessuna soglia arbitraria di latenza/throughput.

| Mix | Client | n | completed/s | media ms | p95 ms | p99 ms | RSS MB |
|---|---|---|---|---|---|---|---|
| get | 1 | 384 | 38.4 | 26.011 | 26.924 | 27.738 | 61.34 |
| put | 1 | 386 | 38.6 | 25.888 | 26.727 | 27.949 | 62.11 |
| mixed | 1 | 384 | 38.4 | 26.040 | 27.193 | 28.835 | 64.03 |
| get | 4 | 598 | 59.8 | 53.502 | 98.260 | 110.478 | 66.90 |
| put | 4 | 601 | 60.1 | 53.816 | 98.883 | 107.839 | 69.48 |
| mixed | 4 | 604 | 60.4 | 52.934 | 98.397 | 105.041 | 75.40 |
| get | 8 | 596 | 59.6 | 85.270 | 179.622 | 201.722 | 78.46 |
| put | 8 | 599 | 59.9 | 86.768 | 177.664 | 199.928 | 81.10 |
| mixed | 8 | 600 | 60.0 | 84.972 | 170.210 | 190.483 | 86.64 |

A concorrenza1 il client realizza circa38/s; con4/8 il limite imposto60/s domina il throughput. Non dimostrano capacità massima o concorrenza ottimale. n=384..604 lascia soltanto circa4..7 osservazioni nell'ultimo1%; p99 poco affidabile. Nessun intervallo di confidenza/significatività da una sola ripetizione. Storia WAL/sessioni/replay cresce fra trial: i confronti sono descrittivi, non esperimenti causali controllati. Batteria/carico esterno/cache/driver/monitoraggio limitano ulteriormente i confronti.

## CPU, RAM, storage e recovery

CPU dei tre processi durante carico+warm-up:37.10..43.58% di **un core**, non dell'intera macchina. Idle aggregato:4.91..6.86% di un core, compreso polling metriche; prevalentemente in attesa. Picchi RSS campionati61.34..86.64MB, sotto target iniziale1000MB. Heap Go massimo campionato per nodo8170896 byte, sotto target morbido192MiB; GOMEMLIMIT non è un cap RSS. La memoria condivisa rende imperfetta la somma e il campionamento può perdere picchi brevi: misure, non garanzie rigide di memoria residente.

Nessuna crescita swap:0→0MB. pmset non riportava valori di warning thermal/performance; una successiva interrogazione non privilegiata non era disponibile. Nessuna misura di temperatura, energia o write amplification SSD. Il carico è limitato da richieste/file/RSS, senza saturazione prolungata.

Byte finali delle directory dei tre nodi6250504, inclusi6247075 WAL e966 snapshot; soltanto snapshot bootstrap. Log:320 byte/nodo,960 totali. Tutte le directory campionate sotto32MiB/nodo, aggregato sotto96MiB, dati ordinari sotto70MiB; dati+log sotto99MiB. Conservati byte logici e file allocati stat.st_blocks×512; nessuno dei due misura perfettamente l'occupazione dispositivo APFS. Avvio/status-dopo-replay31.69..431.14ms, cache calda e WAL crescente. Prima risposta client ed elezione sono distinte da tali misure di avvio.

Ogni processo benchmark viene riavviato prima del trial seguente: il cooldown iniziale30s impedisce compaction attiva nelle finestre. Nessuna soglia produttiva o barriera modificata. Effetti compaction/InstallSnapshot/GC caratterizzati separatamente sotto; il benchmark **non** quantifica latenza con compaction produttiva concorrente.

## Lifecycle managed e quote T-026

Il nuovo test diagnostico riutilizza `managedPrepared` già approvato e pubblicazione/handoff/InstallSnapshot/failover/recovery/fencing effettivi StartManaged. Dataset1 chiave/due client, override clock/soglia esistente soltanto temporaneo, tre servizi in **un processo di test Go**. Prova complementare correttezza/risorse, non intercambiabile con il benchmark a tre processi. Il campionamento disco10ms aggiunge overhead dichiarato; massimi dei contatori separati possono non essere simultanei.

Campione finale nativo isolato: ciclo2.6685s; GC managed86.996ms; elezione+prima GET successiva767.632ms. Recovery offline effettivo5.232/1.323/1.139ms; avvio/replay libreria managed1.679/1.609/1.570ms, senza spawn OS. Prova follower/failover distinta: catch-up109.578ms ed elezione+GET849.805ms contro target condizionato3s già approvato. Campioni locali sani piccoli, non garanzie temporali generali.

| Storage cluster diagnostico | Byte logici | Byte file allocati | Byte WAL | Byte snapshot |
|---|---|---|---|---|
| Conservato dopo compaction, prima della GC offline |17688|90112|9798|2858|
| Dopo GC offline autorizzata |22652|90112|8114|2536|
| Picco campionato nel ciclo diagnostico |27153|110592|9798|2858|

Sei azioni dell'esecutore esistente rimuovono tre percorsi. WAL/snapshot diminuiscono di2006 byte, ma fencing/certificato amministrativo aumentano di6970: byte logici complessivi **aumentano4964** nella fixture minima; somma dei file allocati invariata. GC garantisce eleggibilità/retention sicure, non risparmio netto con qualunque dataset. Stati autorevoli/sessioni dei tre nodi identici prima/dopo; nuovo avvio managed e GET riusciti. Nessun fallback B, GC runtime o regola retention nuova.

Il picco transitorio campionato non diventa picco filesystem esatto. Distinto bound logico214296 byte: inventario conservato più tre riserve controllo64KiB approvate; non è bound dello spazio allocato. High-water RSS del processo test23740416 byte; CPU0.281617 user+0.369555 system secondi. Comprendono harness/servizi/admin, senza attribuzione per nodo. Safety delle quote/prenotazioni peggiori resta nei test deterministici M13 esistenti, non sostituiti da questo piccolo ciclo.

| Test quota originali, build esclusa | Errore/assert previsto | High-water RSS nativo byte | secondi user/system |
|---|---|---|---|
| Confini M01 esatti10000 chiavi/4MiB | RESOURCE_LIMIT; nessuna mutazione ulteriore |30113792|0.02/0.01|
| Worker M02 bloccato/capacity reale | ErrFull; coda limitata e ripresa |5734400|0.00/0.00|
| Directory/riserva WAL simulate | ErrLimit; nessuna write; errore ispezione EIO resta failure |7520256|0.00/0.01|

`/usr/bin/time -lp` osserva processi test nativi già compilati; high-water RSS Darwin in byte. Precisione CPU0.01s:0.00 stampato non significa costo nullo. La quota chiavi usa10000 chiavi in memoria, non10000 write HTTP; quota byte4MiB raggiunta con meno di300 transizioni. Disco vicino al cap simulato, senza riempire SSD. Test originali code/disco/logica invariati.

## Riproduzione, regressioni e limiti

Dalla root del progetto, con output nuovi:

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off
go build -p=1 -o /tmp/quorumkv-m15 ./cmd/quorumkv
python3 scripts/measure-m15.py --binary /tmp/quorumkv-m15 --output /tmp/new-m15-result.json
python3 scripts/verify-m15-results.py /tmp/new-m15-result.json
python3 scripts/measure-m15-quotas.py --output /tmp/new-m15-quota.json
go test -p=1 ./internal/node -run '^TestM15ManagedLifecycleResources$' -count=1 -v -timeout=30s
```


Gli output non devono esistere. Build/setup escluse dalle finestre. Harness ferma soltanto figli registrati, attende SIGTERM e termina forzatamente soltanto un proprio figlio non drenato dopo5s invalidando il run. Solo il proprietario esplicito può rimuovere root dei run riusciti; nessuna pulizia dati attivi/utente, adozione o GC automatica. Configurazioni di output prive di autorizzazione al riavvio.

Verifiche effettive: `go test -p=2 ./... -count=1 -timeout=120s` completa PASS,90.372s totali, nessuna esclusione; massimo due package concorrenti. Ultimo M15 nativo isolato PASS3.836s dopo aggiunta dei picchi per contatore. Race mirato PASS: node21.958s/applier1.216s/statemachine1.317s/wal1.308s, selettore sotto. Compatibilità completa M13 recovery/managed/fencing e M14 checker/trace/replay conservata. gofmt, vet, build ARM64, fixture canoniche, diff formati/sorgenti produttivi e validazione bilingue PASS. Il vecchio snapshot completo sotto race90s resta **TIMEOUT**, non PASS; intera enumerazione namespace non rieseguita sotto race.

Selettore race: `go test -race -p=1 ./internal/node ./internal/applier ./internal/statemachine ./internal/wal -run '^(TestM15ManagedLifecycleResources|TestM14ManagedFinalClosure|TestT008QueueFullAndBlockingBackpressure|TestT009KeyQuota|TestT009LogicalByteQuota|TestDirectoryQuotaAndInspectionFailure|TestCompactionAdmissionQuotaAndUnknownInventoryRefuseWithoutRepair)$' -count=1 -timeout=45s`. Copre concorrenza sampler/worker/proprietario, prova managed M14/23 varianti e quote; non misure prestazionali sotto race.

Esiti pilota conservati: il primo observer non poteva eseguire ps nel profilo rete; spostato fuori, lasciando i nodi isolati. Secondo pilota: richiesta impropria di720 operazioni nonostante la finestra fissa, scadenza raggiunta; ora l'ammissione si ferma a12s. Primo probe lifecycle: assunto impropriamente un calo netto dopo GC, rimosso l'assert estraneo al contratto dopo aver contabilizzato il certificato. Nessun difetto di correttezza della produzione o ottimizzazione dimostrato. Log/manifest pilota temporanei mantenuti; esperimento finale validato distinto. Log rigenerabili `/tmp/quorumkv-m15-{measure-final,statistics,quotas,lifecycle-final,full,race,vet,build}.log`.

NFR-005/AC-025/T-025 finale **VERIFIED**: campioni limitati reali e metodo, senza SLO inventato. NFR-006/AC-026/T-026 finale **VERIFIED**: errori deterministici dei cap originali più RAM/CPU/profilo file misurati e limiti del picco espliciti. Formati/codec/CURRENT/Raft/WAL/HTTP/recovery/retention/GC/fencing/policy trigger invariati; nessuna dipendenza, test storico/relazione/ADR cambiati. Accettazione M13/M14 conservata. Nessuna prova generale Raft, garanzia crash fisico, capacità produzione, conteggio write dispositivo, picco non campionato esatto o SLO di compaction concorrente.

HEAD finale ancora `3d5e8e0a765e9d3ca9a0ebea49835088d94298c0`, soltanto script/test/risultati/documentazione M15 lasciati senza commit. Nessun processo posseduto residuo al controllo finale. Budget **€0**. **M15 COMPLETED — ACCEPTANCE VERIFIED**. M16 non iniziata.

Controllo finale readonly: managed diagnose ready, recovery/provenance verificati e tre LOCK acquisibili; nessun processo residuo. Rimossi soltanto i dati del run benchmark riuscito dopo conservazione e verifica dei campioni selezionati; i comandi generano nuove directory.
