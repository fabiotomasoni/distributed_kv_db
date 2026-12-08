# M16 — Pacchetto di consegna locale e accettazione

[Indice](README.md) · [English](../en/milestone-m16-acceptance.md)

8 dicembre 2026. **M16 COMPLETED — ACCEPTANCE VERIFIED**. Implementazione, artefatti di consegna ed esecuzione integrata finale dell’ultimo launcher verificati nel perimetro originale della demo locale. Nessuna milestone successiva iniziata; costo aggiuntivo **€0**; nessun commit Git.

## Baseline e perimetro ufficiale

Working tree iniziale pulita; M15 registrata dal responsabile nel commit HEAD `a06fa227d2d520fa1c5da9b7d1681711fab107ae`. Verificate a06fa22/3d5e8e0/a25fa91/08ab2fc/3d5ea00. Nessun reset/clean o modifica a lavoro locale preesistente.

Fonti: [roadmap](implementation-roadmap.md), [strategia test](testing-strategy.md)/[fault injection](fault-injection.md) bilingui, [requisiti](requirements.md)/[criteri](acceptance-criteria.md), [demo originale D-01–D-09](demo-and-evaluation.md), [inventario consegna](delivery-report.md), ADR pertinenti, relazioni [M13](milestone-m13-operational-closure.md), [M14](milestone-m14-final-acceptance.md), [M15](milestone-m15-acceptance.md). M16 riguarda demo, revisione bilingue e portfolio/evidenze: T-027/T-032 e presentazione finale T-031. Non autorizza GC runtime, fallback, retention diversa, nuova durabilità o pubblicazione esterna.

| Requisito originale | Evidenza precedente | Lavoro e stato attuale | Test di accettazione |
|---|---|---|---|
| NFR-007 / AC-027 / T-027 | Documentazione parallela precedente | ACTION REQUIRED → VERIFIED: revisione completa file/ID/link/esempi e fixture negative; nuove relazioni incluse nel controllo finale | verify-m16-docs.py |
| NFR-012 / AC-032 / T-032 | Modulo solo standard library, hardware posseduto | ACTION REQUIRED → VERIFIED: inventario effettivo moduli/tool/licenze/costi/file, rifiuto modulo esterno inatteso | inventory-m16.py |
| NFR-011 / AC-031 / T-031, demo finale | Integrazione offline M14 e processi con rete negata M15 | D-01–D-09 VERIFIED nell’esecuzione finale del launcher corrente | demo-m16.py con nuovo output privato |
| M16 esperimenti/evidenze/portfolio riproducibili | Piano storico D-01–D-09, componenti M12–M15 accettati | Implementati launcher, quattro test presentazione, evidenza selezionata e traccia narrativa; accettazione combinata finale VERIFIED | Un run del launcher corrente entro i limiti |

## Implementazione e profili

Nessuna modifica a sorgenti Go produttivi, formati persistenti, decisioni Raft, KV/CAS/sessioni, checker M14 o definizioni metriche M15. Nuovi file: coordinatore presentazione, verificatore documentazione, inventario dipendenze/file e quattro helper `_test.go`. Riutilizzati avvio managed, lifecycle processi nativi, transport/WAL/Service/API reali, fixture recovery M13, scenario/manifest M12, checker indipendente e integrazione managed M14.

D-01–D-05/D-07 usano tre eseguibili managed v2 reali con default produttivi. D-02 li ferma a checkpoint comune, poi usa lease/LOCK managed e recovery validato per confrontare immagini canoniche KV/sessioni col valore noto A. D-06 dichiara un profilo diverso: tre servizi socket/WAL/API reali in un processo di test Go. Un decoratore dell'interfaccia Sender esistente scarta richieste/risposte del nodo isolato, comprese risposte che rientrano dopo l'isolamento. Nessun flag fault nel prodotto o seconda implementazione Raft.

D-08 usa tre processi nativi M13 posseduti e fixture snapshot v2 realmente pubblicata a S=2 con suffisso committed. Termina soltanto PID figli registrati, riapre le stesse directory, verifica dati confermati del suffisso e GET del prefisso snapshot, preservando indice1 del CAS riuscito, indice4 del CAS fallito e indice PUT in cache. È il profilo recovery controllato esistente: non si dichiara snapshot prodotto naturalmente dalla CLI managed. L'integrazione managed M14 invariata prova separatamente compaction/InstallSnapshot/pubblicazione/ack reali e 23 varianti negative/parziali.

D-09 raccoglie otto tentativi effettivi modellati, seed 7, due client/due chiavi, CAS, risposta persa, failover, retry e letture. Modello M12 ProcessCrash col core reale, non latenza socket o crash fisico. Ricerca indipendente: witness `[1,2,4,5,6,7,8]`. Il controesempio sintetico PUT completed → GET assente → retry è respinto e ridotto a `[1,2]`; prima divergenza n1/term1/index 2, atteso valore 1 visibile, osservato KEY_NOT_FOUND. Baseline indipendente assente: INCONCLUSIVE. Replay della storia canonica salvata restituisce lo stesso risultato; replay completo del core verificato separatamente con CLI esistente.

## Presentazione eseguita e misure

L'[evidenza selezionata](../measurements/m16-demo-v1.json) conserva configurazioni esatte, hash, incarnazioni/PID, richieste/risultati, tempi monotoni, ruoli/termini/commit/apply, risorse, metadati materiali, witness e controesempio. Manifest/log/materiali WAL/snapshot sintetici privati sono in `/private/tmp/quorumkv-m16-resumed-final`; directory database non copiate nelle evidenze pubbliche/repository. Il run completato richiedeva 14.475s comprese build e circa 553200 byte conservati prima del riepilogo.

| Esperimento | Tempo rehearsal completata | Esito osservato |
|---|---|---|
| D-01 | 0.860s | PASS |
| D-02 | 1.204s | PASS |
| D-03 | 0.403s | PASS |
| D-04 | 0.412s | PASS |
| D-05 | 0.501s | PASS |
| D-06 | 1.854s | PASS |
| D-07 | 0.298s | PASS |
| D-08 | 2.090s | PASS |
| D-09 | 0.570s | PASS |

D-02: SHA canonico stato/sessioni uguale su tre repliche a checkpoint 3. D-03 registra PUT a maggioranza e catch-up follower. D-04 usa un proxy client limitato esclusivamente test: inoltra un PUT reale, trattiene la risposta backend effettiva, ferma il leader e osserva timeout/unknown del client; un successivo accesso diretto al vecchio endpoint registra l'errore trasporto distinto. Ricevuta backend non presentata come ack client. D-05 ritenta col successore reale e conserva l'indice originale; perdita→ripresa confermata 0.743s nel campione, non soltanto durata della funzione D-05. D-07 mostra un solo CAS concorrente riuscito, compare failure, retry con stesso indice e valore finale. GET al follower esplicitamente not_admitted.

D-06 conserva HTTP504/unknown reale dal vecchio leader isolato, progresso maggioranza e hash dei prefissi committed/KV uguali dopo heal a indice comune. D-08 registra CURRENT selezionato, confine snapshot, esiti originali in cache, sei incarnazioni native e crash/restart controllato reale. D-09 mostra witness positivo, controesempio FAIL atteso ed evidenza mancante INCONCLUSIVE attesa. Negativi previsti, non violazioni produttive.

Dati sintetici, massimo due tentativi applicativi concorrenti e meno di100 operazioni KV per esperimento,30s ciascuno, budget sessione600s. Probe status/metriche limitati separatamente. I nodi nativi negano traffico esterno col profilo locale esistente; probe192.0.2.1 negato verifica l'enforcement. Il supervisore accede solo a PID posseduti/tool locali/loopback. Go1.27.4, darwin/arm64, macOS27.2.1, M5/32GB dichiarati, GOMAXPROCS=2; nessun download/cloud/API pagata/Docker/VM. Nessun benchmark ripetuto. Scheduling socket/estrazioni elettorali non dichiarati identici in byte; seed 7 regola gli input sintetici applicabili.

Campioni RSS/CPU/file dei passi nativi e output `/usr/bin/time -lp` dei test conservati. Profili diversi: tre server nativi, processo test con servizi/harness, esecuzione modello. Non confrontarli come un unico benchmark né riutilizzare claim latenza M15. Campioni M15 ricalcolati indipendentemente senza modificare/ripetere workload.

## Traccia di presentazione e riproduzione

Aprire con quorum statico 2/3, limite host/SSD condivisi e perimetro effettivo. Mostrare leader/tre status, PUT/GET e prova digest a checkpoint uguale offline. Riavviare il follower prima di fermare il leader. Spiegare che timeout/risposta persa non significa mancata esecuzione; mostrare l'indice originale in cache del successore. Illustrare isolamento, maggioranza e heal. Presentare CAS concorrenti e retry in cache; recovery da CURRENT e risultati riusciti/falliti originali. Concludere con witness, storia impossibile e classificazione evidenza assente. Citare M15 insieme a carico imposto/limiti; non promettere capacità produttiva o resistenza a power loss fisico.

Dalla root del repository, con output nuovo:

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
python3 scripts/demo-m16.py --output /tmp/new-quorumkv-m16-demo
python3 scripts/verify-m16-docs.py
python3 scripts/inventory-m16.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
```


Launcher compila comandi/test esistenti in directory build temporanea posseduta, poi rimuove soltanto tali prodotti. Salva artefatti privati e valida JSON obbligatori per caso: zero test corrispondenti non certificano la demo. Codice finale esegue anche `quorumkv-check -replay history-manifest.json -detailed`: overall INCONCLUSIVE/exit3 atteso perché prefissi compattati non esercitati, History PASS. Questo controllo CLI esatto è stato eseguito sia separatamente sia nel run integrato finale. Non diventa un falso PASS safety globale.

## Revisione bilingue e inventario dipendenze/costi

L'[inventario completo](../measurements/m16-delivery-inventory-v1.json) elenca file con dimensioni/hash, esclusione autoreferenziale, grafo moduli effettivo e percorsi licenze locali. Nessun modulo Go esterno, servizio/account/abbonamento runtime o dipendenza obbligatoria cloud/container. Runtime Go/standard library; Python standard library per presentazione/report; Git soltanto provenienza. Licenza BSD Go trovata nella directory Homebrew superiore a GOROOT; licenza Python locale registrata. Nessuna licenza toolchain/terzi inventata o redistribuita.

QuorumKV non ha LICENSE/NOTICE scelto alla root. OQ-04 riserva la scelta al proprietario prima della distribuzione pubblica: consegna locale, non approvazione pubblicazione o concessione open source implicita. Nessuna licenza scelta per conto del proprietario. Non richiede pagamenti né impedisce inventario dipendenze/costi T-032.

T-027 verifica interi alberi linguistici, ID, destinazioni relative esistenti, esempi tecnici fenced e struttura archi Mermaid. 96 coppie iniziali PASS; 97 coppie del pacchetto finale controllate dopo questa scrittura. Tre blocchi storici M13 differiscono solo per placeholder tradotti di percorsi/sessione: equivalenza limitata esplicitamente al documento, byte sorgenti invariati. Revisione manuale della semantica narrativa/documenti cambiati; nessuna certificazione esterna, verifica live URL esterni o rendering Mermaid. Fixture positiva PASS; controparte/link mancanti, ID e comando modificati FAIL. Modulo esterno inatteso rifiutato senza auto-approvazione.

## Regressioni, correzione harness e accettazione finale

Suite Go completa senza esclusioni PASS: `go test -p=2 ./... -count=1 -timeout=120s`, 92.387s. Compatibilità M12–M15 conservata. La suite completa precede gli ultimi ritocchi al solo wrapper/metadati di presentazione; il run integrato finale e le verifiche mirate finali coprono tali ritocchi. gofmt, vet, build ARM64, fixture canoniche e diff formati/sorgenti produttivi PASS. Aritmetica vettori distinta dai test Go parser/recovery della suite completa. Nessun benchmark massivo o ripetizione intero state space sotto race; enumerazione storica 90s resta TIMEOUT.

Sottorun node race PASS 27.461s: nuove partizione/snapshot, integrazione managed M14 e risorse M15. Sottorun safetycheck iniziale FAIL al budget condiviso 8s del nuovo wrapper che ripeteva una seconda simulazione completa. Nessun data race o violazione produttiva segnalati. Ripetizione ridondante separata dal controllo storia salvata, mantenendo 8s; safetycheck race finale PASS 6.256s e nativo PASS 0.525s. Replay completo core tramite CLI produce indipendentemente l'esito circoscritto sopra. Nessun indebolimento di checker o limiti.

Il precedente tentativo di run fresco era **NOT RUN**: revisione automatica temporaneamente al limite d’uso, prima di avviare comandi o nodi. Ripristinata la disponibilità, la stessa azione live finale autorizzata è stata approvata ed eseguita: nove esperimenti, replay completo con classificazioni circoscritte attese e checker managed invariato PASS insieme. Nessun aggiramento o aumento di budget.

| Gate originale finale | Evidenza finale | Esito |
|---|---|---|
| Demo M16 / NFR-011–AC-031–T-031 | Launcher corrente completa nove esperimenti con rete esterna negata, classificazioni CLI attese e integrazione managed | VERIFIED |
| NFR-007–AC-027–T-027 | Report/indici finali nelle due lingue, verifier sull’intero albero e fixture positive/negative | VERIFIED |
| NFR-012–AC-032–T-032 | Inventario finale offline moduli/licenze/costi/file e rifiuto dipendenza inattesa | VERIFIED |

I run completati registrano attesa dei figli posseduti e verifiche offline proprietà/recovery delle tre root. Il listing OS indipendente finale eseguito con successo non rileva server/checker/eseguibili test di presentazione QuorumKV o launcher demo rimasti attivi. Il precedente listing negato non è evidenza; il censimento finale riuscito è conservato con il run selezionato.

Accettazione M13/M14/M15 ed esiti negativi storici conservati. HEAD ancora `a06fa227d2d520fa1c5da9b7d1681711fab107ae`; soltanto test/script/evidenze/report/link indici M16 senza commit. Nessun commit, pubblicazione esterna, milestone successiva, fallback/retention/GC runtime o promessa fisica nuova. **M16 COMPLETED — ACCEPTANCE VERIFIED**; nessun obbligo originale M16 aperto nel perimetro dichiarato; costo **€0**.
