# M13 — Accettazione finale e blocchi esatti di chiusura

[Indice](README.md) · [English](../en/milestone-m13-final-acceptance.md) · [Matrice N](milestone-m13-integrated-acceptance-matrix.md)

**5 dicembre 2026 — M13 BLOCKED — EXACT CLOSURE BLOCKERS IDENTIFIED.** La parte eseguibile già autorizzata è verificata; il blocco restante è il confine di attivazione operativa della versione con storage compattabile. Nessun nuovo difetto di recovery o safety è stato dimostrato. Non è un rinvio generico di test: le verifiche mancanti di reporting e misura sono state completate qui. Nessuna nuova policy viene approvata.

## Baseline e requisiti originali

Working tree iniziale pulito. HEAD effettivo `0dff070885bb32a2677ec4b55a9bc92dce3d4011` (`test(storage): verify integrated M13 snapshot lifecycle`): i cinque file N sono stati registrati esternamente dopo `714ae73`. Precedenti cinque commit: 0dff070,714ae73,87dbcf2,d9652a5,e536cd6. Nessun cambiamento estraneo, reset/clean o commit dell'agente.

Fonti lette e confrontate IT/EN: [roadmap, Gate e sottoinsiemi](implementation-roadmap.md), [FR-015/016 e NFR-006](requirements.md), [AC-015/016/026](acceptance-criteria.md), [T-015/016/026](testing-strategy.md), [storage/recovery](storage-and-recovery.md), [pre-M13](pre-m13-review.md), [risorse](performance-and-resources.md), N e M.2–M.5. Le ratifiche [L.3/L.2](milestone-m13-compaction-trigger.md), [ADR-005 H.1/J](adr/ADR-005-persistence-strategy.md) e [ADR-010](adr/ADR-010-session-profile.md) prevalgono sui precedenti stati PROPOSED storici; Fase I resta PROPOSED. Nessun testo normativo modificato.

Tabella essenziale della riconciliazione: ACTION REQUIRED era lavoro concretamente eseguibile in questo sprint; la freccia indica l'esito ottenuto, non una nuova fase futura.

| Requisito | Obbligatorio M13? | Evidenza disponibile / stato | Azione conclusiva |
|---|---|---|---|
| FR-015 / AC-015 / T-015 | Sì | VERIFIED nei casi ufficiali: F/E suffisso/epoch, F/K retry/cambio termine, N hash/sessioni/failover/restart | Collegamento alle prove nominate sotto e regressione completa; nessun caso mancante dimostrato |
| FR-016 / AC-016 / T-016, proprietà crash | Sì | ACTION REQUIRED → VERIFIED nel dominio finito dichiarato: finali qualificate per tutte le 1788 immagini già previste | Reporter esistente applicato a ogni immagine del walk M.2, stessa enumerazione/bound; matrice 66 tagli sotto |
| NFR-006 / AC-026 / T-026, quota/picco/install/compaction | Sì, sottoinsieme M13 | ACTION REQUIRED → VERIFIED per campioni storage, riserve e rifiuti deterministici | Ciclo N misurato e regressioni quote; campioni e limiti sotto |
| Roadmap “prima versione completa con storage limitato” e FR-014/015/016, uso supportato | Sì; non assegnato a M14/M15 | BLOCKED: percorsi F/L.3/K verificati, attivazione generale non autorizzata/disponibile; startup ordinario rifiuta base nonzero | Due blocchi operativi concreti nella tabella conclusiva, nessuna attivazione implicita |
| C-01/OQ-05 | Dipendenza M13 | VERIFIED/confermato: codec, fixture, identità/config v2 | Regressioni e confronto fonti; nessun formato nuovo |
| C-02/OQ-01 | Parte M13 sì | Primitive/recovery/ciclo controllato VERIFIED; complessivo CONDITIONALLY READY | Confine operativo ancora bloccato; niente garanzia hardware nuova |
| C-03 | Parte M13 sì | Snapshot/sessioni/epoch/ciclo controllato VERIFIED; complessivo CONDITIONALLY READY | Parte operativa M13 bloccata; checker generale resta M14 |
| T-021/022/024/030/031 generali | No | FUTURE MILESTONE — M14 esplicita | Nessun nuovo checker/suite M14 |
| T-025; parte RAM/CPU e report AC-026 | No, per la roadmap | FUTURE MILESTONE — M15 esplicita | Osservazioni leggere aggiunte senza anticipare benchmark o dichiarare completo il report generale |

Non sono richiesti né inventati una nuova CLI specifica, GC concorrente/runtime, progresso infinito sotto quota o crash fisici. Il blocco riguarda la disponibilità/supporto della funzione M13 fuori dalla capability di test; un hard cap che rifiuta nuove scritture non prova da solo il ciclo operativo di compaction/manutenzione.

## T-015: evidenze chiuse senza casi artificialmente riaperti

| Obbligo ufficiale | Evidenza concreta, rieseguita nella suite finale |
|---|---|
| Follower molto arretrato, hash e indici | `TestControlledInstallRPCAndLostFinalAck`; `TestM13IntegratedControlledCycle`: follower vuoto alla nascita, immagine identica byte per byte, convergenza di C/A/S |
| Retry chunk e ACK finale perso | `TestRuntimeInstallPartialRetryNewTermAndTimeout`, `TestControlledInstallRPCAndLostFinalAck`, `TestOfflineGate2LaggingFollowerLostACKAndTermChange`; chunk non prova match, obsolete seguito da AppendEntries verificata |
| Cambio termine/failover/epoch | `TestControlledInstallFailoverWhileFinalRPCIsPending`, `TestRuntimeInstallDrainsBlockedOldWorkerBeforeGenerationSwap`, `TestCompactionTriggerThreeNodesFailoverDuringPreparation` |
| Suffisso committed/speculativo e voto | Test E/F di installazione, `TestCompactionTriggerPreservesCurrentTermVoteAndRawSpeculativeSuffix`, `TestOfflineGate2HardStateSpeculativeSuffixAndQuota`, `TestOfflineGate2NoDoubleVoteAfterMaintenance` |
| Recovery e sessioni/CAS | `TestControlledInstallProcessCrashRestartAndClientRetry`, N e K restart reale; confronto integrale KV/sessioni/fingerprint/risultato/indice e retry CAS originali riusciti/falliti |

**T-015 M13 VERIFIED nei percorsi espliciti autorizzati.** Nessun nuovo test di trasferimento duplicato: le prove letterali esistevano già. Ciò non abilita InstallSnapshot attraverso StartAPI/CLI ordinario né chiude il checker globale M14.

## T-016 e CRC-A13: decisione finale nel contratto vigente

AC-016: «Crash a ogni fase lascia almeno una generazione recuperabile.» AC16-01/02/03 ACCEPTED contano finali complete qualificate, separano P1-materiale/P1-finale/P2/safety e conservano negativi/profili. T-016 richiede CURRENT e generazione per caso; il nuovo reporting registra CURRENT effettivo, selezione o errore, tutti i testimoni finali con checkpoint, scelta del modello e hash caso/manifest. Non sostituisce CURRENT con un archivio.

**CRC-A13 = comportamento consentito dal contratto di rifiuto F-13/T-013/T-016, non fallimento della sola esistenza finale AC-016.** La fixture cut2 è write WAL attiva, non un taglio di pubblicazione/cleanup completo. `[0,436)` sincronizzato intatto; frame hard-state `[436,512)` non garantito, completo ma CRC invalido. P1-materiale=true, P1-finale=true tramite finali precedenti qualificate ai propri checkpoint, **P2=false e recovery ordinario FAIL**. F-13 prescrive fail-closed/quarantena; il reader non espone un prefisso parziale. Nessuna violazione di storia sincronizzata o safety di quorum confermata, né disponibilità globale dimostrata da una root.

Il dominio SystemCrashModel ammette l'immagine in A/B; non viene esclusa come bit rot per comodità. Il modello di durabilità verificabile v1 riguarda ProcessCrash con kernel vivo e directory/maggioranza recuperabili: non è obbligo P2=true per ogni immagine A/B. Il verdetto letterale del reporter sulla fixture diagnostica resta INCONCLUSIVE per membership non fornita; il riferimento F-13 qui decide la **reazione richiesta**, senza risigillare il manifest o cambiare il reporter. P2 negativa è un FAIL di quel predicato, non PASS del recovery e non prova automatica di safety violata.

Nessun difetto di implementazione dimostrato richiede correzione: ignorare CRC, troncare frame completo, aggiungere fallback B o assumere noto il confine 436 sarebbero cambi di protocollo vietati. Una garanzia futura “recovery autorevole totale A/B” sarebbe contraddetta e richiederebbe una specifica distinta; non viene ratificata né imposta come requisito nuovo per chiudere questo test.

| Caso conservato | P1-materiale / P1-finale / P2 | Safety e materializzazione |
|---|---|---|
| CRC-A13 | PASS / PASS / FAIL | Nessuna violazione confermata; immagine reale rifiutata, classificazione distinta dalla safety globale |
| CURRENT-B13 | PASS / PASS / FAIL | CURRENT assente ai tagli 40–42; fail-closed, nessun fallback |
| ALIAS-CURRENT-B13 | PASS / PASS / FAIL | nlink2 astratto; non materializzato con hardlink |
| ALIAS-DIR-B13 | PASS / PASS / PASS | Alias directory positivo solo astratto; non prova APFS |
| STAGING-ONLY | PASS / FAIL / FAIL | Sonda fuori traccia ufficiale, non FAIL globale AC-016 |

## Matrice finale per ogni cutpoint

Il test già esistente WalkNamespace è rieseguito **senza ampliare** scenario, universo di scelte o limite 64 witness/taglio. ReportNamespaceAcceptance sostituisce la chiamata diretta a Replay nel callback, eseguendo quel medesimo replay sigillato e poi la validazione finale indipendente da CURRENT; assert originali, materializzazione e controlli negativi restano. Nessuna seconda implementazione dell'oracolo/recovery. Tutte le 1788 immagini hanno P1-materiale/P1-finale e clausola letterale PASS; P2 1776 PASS/12 FAIL; safety globale INCONCLUSIVE per tutte, distinta dalle relazioni byte/namespace/inode verificate.

Ogni riga sotto è un cut specifico, non un PASS collettivo senza campioni. AP=A/ProcessCrash, AS=A/SystemCrashModel, BP=B/ProcessCrash, BS=B/SystemCrashModel. “Esaminate” conta assegnazioni, non immagini fisiche uniche; niente deduplicazione delle equivalenze. La colonna P2 indica PASS/FAIL complessivi della riga; i 12 FAIL sono tutti BS a40/41/42 (quattro per cut). “Finale comune” è l'intersezione dei nomi effettivamente qualificati in ogni campione del cut, ciascuno al proprio C; non significa che contenga gli ultimi commit di un'altra generazione. ∅ significa che nessuna autorità è stata selezionata, mai scelta alternativa.

**Immagini ammesse per ciascuna riga:** relazione M-NS-01/02/03, ≤64KiB dati, ≤3 generazioni, ≤256 eventi; campionamento single-axis/combined già M.2, non prodotto cartesiano esaustivo. ProcessCrash conserva effetti completati con kernel vivo; SystemCrashModel conserva byte/barriere garantite e ammette sopravvivenze non garantite. A assume rename crash-atomico condizionato; B aggiunge assenza/alias come sensibilità astratta. Per ciascun cut restano ammesse combinazioni non campionate: numero totale non calcolato, non inventato. Non sono tutte immagini APFS possibili provate fisicamente. “Barriere” elenca quelle completate entro il cut, oltre alla baseline old/A+B.

### Pubblicazione

| Cut | Ultimo evento / last event | Barriere / barriers | Esaminate / examined AP,AS,BP,BS | P1 / P1-finale | P2 PASS/FAIL | Safety | CURRENT selezionabile / selectable | Finale comune / common final |
|---|---|---|---|---|---|---|---|---|
| 0 | initial.boundary | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 1 | capture.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 2 | mkdir.invoke gen-3.tmp | old/A+B | 4,4,4,4 | PASS/PASS (16) | 16/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 3 | mkdir.result | old/A+B | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 4 | create.invoke snapshot | old/A+B | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 5 | create.result | old/A+B | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 6 | write.invoke snapshot | old/A+B | 15,15,15,15 | PASS/PASS (60) | 60/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 7 | write.result | old/A+B | 12,12,12,12 | PASS/PASS (48) | 48/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 8 | file_sync.invoke snapshot | old/A+B | 13,13,13,13 | PASS/PASS (52) | 52/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 9 | file_sync.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 10 | close.invoke snapshot | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 11 | close.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 12 | validate.invoke snapshot | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 13 | validate.result | old/A+B + snapshot | 7,7,7,7 | PASS/PASS (28) | 28/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 14 | create.invoke wal | old/A+B + snapshot | 8,8,8,8 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 15 | create.result | old/A+B + snapshot | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 16 | write.invoke wal | old/A+B + snapshot | 17,17,17,17 | PASS/PASS (68) | 68/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 17 | write.result | old/A+B + snapshot | 14,14,14,14 | PASS/PASS (56) | 56/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 18 | file_sync.invoke wal | old/A+B + snapshot | 15,15,15,15 | PASS/PASS (60) | 60/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 19 | file_sync.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 20 | close.invoke wal | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 21 | close.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 22 | validate.invoke wal | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 23 | validate.result | old/A+B + snapshot + WAL | 9,9,9,9 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 24 | dir_sync.invoke gen-3.tmp | old/A+B + snapshot + WAL | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 25 | dir_sync.result | old/A+B + snapshot + WAL + staging | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 26 | rename.invoke gen-3.tmp→gen-3 | old/A+B + snapshot + WAL + staging | 6,8,6,10 | PASS/PASS (30) | 30/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 27 | rename.result | old/A+B + snapshot + WAL + staging | 7,7,9,9 | PASS/PASS (32) | 32/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 28 | dir_sync.invoke root | old/A+B + snapshot + WAL + staging | 8,8,10,10 | PASS/PASS (36) | 36/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2 |
| 29 | dir_sync.result | old/A+B + snapshot + WAL + staging + root(gen) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 30 | create.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 4,4,4,4 | PASS/PASS (16) | 16/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 31 | create.result | old/A+B + snapshot + WAL + staging + root(gen) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 32 | write.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 13,13,13,13 | PASS/PASS (52) | 52/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 33 | write.result | old/A+B + snapshot + WAL + staging + root(gen) | 10,10,10,10 | PASS/PASS (40) | 40/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 34 | file_sync.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) | 11,11,11,11 | PASS/PASS (44) | 44/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 35 | file_sync.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 36 | close.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 37 | close.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 38 | validate.invoke CURRENT.tmp | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 39 | validate.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-2 | gen-1,gen-2,gen-3 |
| 40 | rename.invoke CURRENT.tmp→CURRENT | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 6,8,6,14 | PASS/PASS (34) | 30/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 41 | rename.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 7,7,13,13 | PASS/PASS (40) | 36/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 42 | dir_sync.invoke root | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp | 8,8,14,14 | PASS/PASS (44) | 40/4 | INCONCLUSIVE | gen-2/gen-3/∅ | gen-1,gen-2,gen-3 |
| 43 | dir_sync.result | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 44 | publication.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 45 | writer_open.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 46 | writer_adopt.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 47 | old_closed.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 48 | core_handoff.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 49 | terminal.state | old/A+B + snapshot + WAL + staging + root(gen) + CURRENT.tmp + root(CURRENT) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |

### Cleanup

| Cut | Ultimo evento / last event | Barriere / barriers | Esaminate / examined AP,AS,BP,BS | P1 / P1-finale | P2 PASS/FAIL | Safety | CURRENT selezionabile / selectable | Finale comune / common final |
|---|---|---|---|---|---|---|---|---|
| 0 | initial.boundary | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 1 | gc_plan.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 2 | gc_revalidate.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 3 | gc_retire.state | old/A+B | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-1,gen-2,gen-3 |
| 4 | unlink.invoke wal | old/A+B | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 5 | unlink.result | old/A+B | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 6 | dir_sync.invoke | old/A+B | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 7 | dir_sync.result | old/A+B + G(wal) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 8 | unlink.invoke snapshot | old/A+B + G(wal) | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 9 | unlink.result | old/A+B + G(wal) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 10 | dir_sync.invoke | old/A+B + G(wal) | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 11 | dir_sync.result | old/A+B + G(wal) + G(snapshot) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 12 | rmdir.invoke gen-1 | old/A+B + G(wal) + G(snapshot) | 4,6,4,6 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 13 | rmdir.result | old/A+B + G(wal) + G(snapshot) | 5,5,5,5 | PASS/PASS (20) | 20/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 14 | dir_sync.invoke | old/A+B + G(wal) + G(snapshot) | 6,6,6,6 | PASS/PASS (24) | 24/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |
| 15 | dir_sync.result | old/A+B + G(wal) + G(snapshot) + root(rmdir) | 3,3,3,3 | PASS/PASS (12) | 12/0 | INCONCLUSIVE | gen-3 | gen-2,gen-3 |


Il PASS della clausola AC-016 è **per tutte le immagini effettivamente esaminate** dei tagli approvati, non una dimostrazione matematica di tutte le combinazioni ammesse. Questo completa il residuo concreto di N sull'asse finale. Non viene promossa P2 negativa né dichiarata safety globale. Il dossier per caso si rigenera con `go test -p=1 ./internal/faultsim -run 'TestNamespace(PublicationCoverage|CleanupCoverageAndRestart)$' -count=1 -v`: righe CLOSURE_CASE contengono seed/choice/cut/operazione, CURRENT, hash caso/manifest, testimoni e tutti gli assi. Log della verifica: `/tmp/quorumkv-closure-model.log`; i documenti non dipendono dalla permanenza di quel file.

Le prove reali complementari restano quelle B/G/L.3/H.1/K della [matrice N](milestone-m13-integrated-cycle-verification.md#cutpoint-e-assi-ac-016-evidenze-distinte):16 seam di pubblicazione, errori write/Sync/Close/rename, handoff, sette seam di cleanup e sei operazioni ordinate, errori parziali/quarantena e ProcessCrash figli. Riletti/rieseguiti dalla suite completa, non sostituiti dal modello. Tagli L.3 prima rename CURRENT e dopo root Sync conservano C3/N4 e speculative non applicata; un exit non simula power loss. **T-016/AC-016 M13: VERIFIED nel dominio finito approvato e nei casi reali nominati; P2 totale e garanzie fisiche non dimostrate, non richieste come nuovi gate.**

## T-026: misure conclusive e limiti

Ciclo N invariato nel comportamento: seed73, tre servizi nello stesso processo, v2, root K private, clock compaction manuale, deadline25s/cleanup5s. Trace configurazione `ae47e379172b9a17dfde5d2a6f7112988a9b21191adc7a7b0ad612b9ec263ce3`. Misure nuove con getrusage(RUSAGE_SELF) e runtime.MemStats, senza sampling ad alta frequenza, carico aggiuntivo o benchmark. Il manuale locale Darwin getrusage(2) specifica ru_maxrss in **byte**.

| Osservazione nativa isolata | Valore / interpretazione |
|---|---|
| WAL selezionato prima compaction | 1247 byte; archivio 1610 |
| WAL sorgente dopo sei operazioni durante capture | 3241 byte |
| Nuova snapshot / WAL al writer.active | 1204 /1381 byte; snapshot precedente991 |
| Staging massimo osservato | Una generazione;2585 byte snapshot+WAL |
| Picco campionato pubblicazione | 9466 byte, include CURRENT.tmp; writer.active 9229 |
| Picco campionato su una root nel ciclo | 12132 byte prima GC; non massimo globale fisico esatto |
| GC autorizzata sul target | 12132→10200 byte;1932 liberati (=1610 WAL+322 snapshot),3→2 generazioni |
| Dopo secondo restart e nuove letture/retry | Root [11375,11807,8773] byte, tutte 2 generazioni, zero staging |
| Durata / CPU user / CPU system | 4.020731 /0.197699 /0.085776 secondi |
| CPU media riferita a un core | 7.0503%; include harness/HTTP, non idle/steady-state |
| RSS high-water prima/dopo | 11747328 /22970368 byte; massimo di vita del processo di test, non differenza RSS o tre processi separati |
| HeapAlloc prima/dopo / Go Sys dopo | 160208 /1697840 /14076168 byte; endpoint, non picco heap |
| Goroutine prima/dopo nodi fermi | 2 /2; non picco worker globale |

Byte storage = somma lunghezze file regolari ai seam e stop, non blocchi APFS o uso SSD totale. Il nuovo test non misura un massimo globale continuo: il requisito di **cap/rifiuto al picco** è verificato separatamente da riserva old+new+staging+control e test di confine, senza fingere campioni completi. Nessuna promessa di RAM/CPU produzione da 22.97MB di RSS del test.

Rifiuti deterministici: dataset/code da `TestT009KeyQuota`, `TestT009LogicalByteQuota`, `TestT008QueueFullAndBlockingBackpressure` e regressioni sessioni M11; spazio simulato da `TestPublicationAdmissionQuotaNamingAndShutdown`, `TestCapturedLiveQuotaBoundaryAndBorrowedOwnerValidation`, `TestCompactionTriggerRealPublicationQuotaRearmAndRecovery`, test WAL admission, `TestGCIsolatedQuotaVariants`, `TestOfflineGate2PartialSyncQuotaAndRestartRefusal` e `TestOfflineGate2HardStateSpeculativeSuffixAndQuota`. Prenotazione 32MiB inclusiva, WAL 8 MiB, riserve consenso/controllo invariate; nessun disco riempito. **T-026 M13 VERIFIED per quote, riserve e misure del ciclo**. Parte RAM/CPU/report completo AC-026/T-026 resta M15 per assegnazione esplicita roadmap, non perché ignorata.

## Verifica operativa eseguita e confine mancante

Ciclo autorizzato PASS: quorum tre nodi, PUT/DELETE/GET/CAS, dedup e risultati originali, trigger/capture/SYNC/CURRENT/handoff, InstallSnapshot follower vuoto alla nascita, failover term maggiore, stop/join e recovery snapshot-aware, GC K qualificata A=gen-3/B=gen-2/G=gen-1, sei operazioni H.1 esatte, diagnose/close, restart e confronto completo. Nessun successo unknown, nessuna promozione del suffisso non committed, nessun fallback B. Le finali hanno C=A=L=N37/term8 nel campione; gli altri test conservano N>C e voto nello stesso termine. ProcessCrash e shutdown rimangono distinti.

Il codice operativo ordinario è invece inequivocabile: [server.Run](../../internal/server/run.go) chiama node.StartAPI; [node](../../internal/node/node.go) passa snapshots=false/install=false/trigger=nil; [wal.open](../../internal/wal/open.go) ritorna ErrSnapshot con base/term nonzero. `TestSnapshotBootstrapFailureBeforeListenAndLockRelease/default-disabled` verifica il rifiuto prima dei listener e il rilascio del LOCK. Non è un difetto introdotto qui: è il guard intenzionale del perimetro approvato.

L.2 decisione 8 ACCEPTED limita trigger a harness temporaneo v2 e non autorizza endpoint/default/CLI; J ACCEPTED limita adozione e cleanup a root possedute dal costruttore sintetico, vieta adozione root arbitrarie e rinvia supporto startup operativo. L'uscita dall'harness non è un'opzione già approvata che possa essere attivata come correzione circoscritta. La roadmap assegna a M13 la funzione snapshot/compaction della prima versione con storage limitato, nel gate M13, senza assegnarla a M14/M15. N manteneva esplicitamente aperta tale accettazione. La roadmap non prescrive una CLI specifica: il blocco è la disponibilità operativa supportata, per la quale le approvazioni attuali coprono solo la capability sintetica.

## Blocchi esatti e intervento minimo

| Obbligo mancante | Prova insufficiente / controprova | Perché blocca | Correzione minima | Decisione umana indispensabile | Test conclusivo |
|---|---|---|---|---|---|
| FR-014/015/016 + gate M13: percorso supportato di startup/install/compaction snapshot-aware | Run→StartAPI→WAL-only; default-disabled rifiuta base nonzero; trigger solo ForTesting | Le prove F/L.3/N verificano componenti e integrazione, non disponibilità della versione operativa compattabile | Collegare i C/F/L.3 esistenti a un ingresso supportato v2 con validazione/ownership/quote; nessun nuovo algoritmo/formato | Estendere esplicitamente la decisione 8 L.2 e approvare il confine operativo, bootstrap/restart e attivazione; non basta rinominare metodo/flag | Tre root sintetiche via ingresso supportato, soglie reali con clock test, pubblicazione, follower lag, restart nonzero e GET/CAS originali; nessun opt-in test a sostituire l'ingresso |
| FR-016 + quota 32 MiB: manutenzione recuperabile disponibile fuori dalla capability sintetica | H.1/J/K possono eliminare solo root mintate e tre nodi stopped/joined; non adottano directory operative | Non si può attribuire cleanup ordinario all'esecutore isolato né rimuovere i guard per mantenerne la prova | Supportare manutenzione **offline** delle directory autorizzate con provenienza/lock/lifecycle/restart verificati, riusando H.1/J invariati | Approvare adozione e fencing del supervisore fuori dalla root sintetica, incluso riavvio dopo errore/parziale; nessuna GC runtime richiesta | Ciclo avvio supportato→stop3→acquisizione LOCK esistenti→dry-run→una G→sei barriere→diagnose→restart; errori parziali mantengono restart negato |

Si tratta del solo confine operativo, articolato nei suoi due effetti concreti; non di altre fasi di audit. Nessun nuovo protocollo persistente o policy è scelto qui. L'incarico consente correggere difetti dimostrati, non superare questi limiti ACCEPTED implicitamente. Nessun altro blocco T-015 o CRC viene inventato per giustificare l'esito.

## Verifiche finali, Git e garanzie

Ambiente verificato: Go1.27.4 darwin/arm64, macOS27.2.1 build26B131, hardware M5/32GB dichiarato nell'incarico. GOMAXPROCS=2, cache `/tmp/quorumkv-go-cache`, GOPROXY=off/GOSUMDB=off, pacchetti seriali. Tutte le verifiche seguenti PASS; nessun benchmark o espansione dell'enumerazione M.2.

| Verifica | Esecuzione reale e risultato |
|---|---|
| Suite completa | `go test -p=1 ./... -count=1 -timeout=180s`; M01–M13 e test nominati inclusi, log `/tmp/quorumkv-closure-full.log` |
| Modello/reporting mirato | Pubblicazione50 tagli/1512 assegnazioni, cleanup 16/276; reporter per tutte le 1788 immagini, cinque casi M.5, CRC/tail e replay fixture; log `/tmp/quorumkv-closure-model.log` |
| Ciclo integrato e risorse | `go test -p=1 ./internal/snapshot -run '^TestM13IntegratedControlledCycle$' -count=1 -v`; log `/tmp/quorumkv-closure-cycle.log` con INTEGRATED_EVIDENCE/CLOSURE_RESOURCES |
| Race mirato | Snapshot22.515s, node10.939s, raft2.866s, faultsim6.471s; log `/tmp/quorumkv-closure-race.log` |
| Statico/build/formato | `go vet -p=1 ./...`; `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; gofmt e diff whitespace |
| Fixture/profilo/dipendenze | `python3 docs/fixtures/verify_canonical_v1.py` PASS; test Go snapshot/sessioni v2/recovery inclusi; fixture e go.mod invariati, nessun go.sum aggiunto, nessuna dipendenza aggiunta |
| IT/EN | Stessi66 tagli, conteggi, assi, stati e blocchi; link e parità semantica controllati |
| Lifecycle | Tutti gli stop/join/LOCK previsti dai test PASS; processi di test terminati e controllo finale processi residui negativo |

Selettore race effettivo: `go test -race -p=1 ./internal/snapshot ./internal/node ./internal/raft ./internal/faultsim -run 'Test(M13IntegratedControlledCycle|OfflineGate2PartialSyncQuotaAndRestartRefusal|GCIsolatedH1Matrix|CompactionTrigger|ControlledInstall|NamespaceAcceptance|NamespaceSavedReplayFixtures)' -count=1 -timeout=180s`. Modello mirato: `TestNamespace(PublicationCoverage|CleanupCoverageAndRestart|AcceptanceFiveCases|SavedReplayFixtures|FullCRCAndIncompleteTail)$`. Gli helper child-only saltano normalmente nella suite diretta e vengono richiamati dai parent: non sono conteggiati come scenari eseguiti autonomamente. L'esecuzione di un test che asserisce FAIL dell'oracolo resta positiva per la regressione, senza rendere positivo quel predicato.

Le osservazioni RSS/CPU riportate sono del run **nativo isolato**, non della suite completa o di quella race. Nessuna deduzione di assenza assoluta di goroutine leak dalle sole due misure endpoint. Il log modello è circa 2.26 MiB, sotto 10 MiB; rigenerabile dal test senza aggiungere fixture fisiche o trattenere tutte le immagini in RAM.

Modifiche: nuovo helper `internal/faultsim/namespace_closure_test.go` e due callback del test namespace per completare l'asse finale sul walk esistente; nuovo `internal/snapshot/closure_resources_test.go` e due chiamate di misura nel ciclo N; soltanto questi due documenti finali IT/EN. Nessuna modifica di produzione, algoritmo, modello MNS, reporter M.5, fixture, ADR ACCEPTED, requisiti, retention H.1/J, dipendenze o startup. Nessun bug di produzione dimostrato/corretto; nessun test esistente indebolito.

**Verdetto unico: M13 BLOCKED — EXACT CLOSURE BLOCKERS IDENTIFIED.** T-015 VERIFIED nel perimetro M13 eseguito; T-016 esistenza/reazioni VERIFIED nel dominio finito indicato, negativi P2 conservati; T-026 sottoinsieme M13 VERIFIED, quota operativa dipendente dai blocchi sopra. C-01 confermato; C-02/C-03 complessivi CONDITIONALLY READY. Roadmap e stato ufficiale test non aggiornati a COMPLETED perché le condizioni complessive non sono soddisfatte. Primo e unico passo necessario: approvare il confine operativo concreto sopra; non un'altra sequenza di audit, nessuna estensione del modello o correzione CRC.

HEAD finale 0dff070 invariato, quattro file test nuovi/modificati e due relazioni, nessun commit Git. M14/M15 non iniziate; nessuna promessa power loss/APFS o safety globale. Budget aggiuntivo **0 €**, nessun servizio esterno, rete esterna/download, dati reali, crash OS o saturazione SSD.
