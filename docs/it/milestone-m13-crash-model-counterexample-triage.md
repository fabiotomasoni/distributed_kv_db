# M13 Fase M.3 — Triage dei controesempi e accettazione AC-016

[Indice](README.md) · [English](../en/milestone-m13-crash-model-counterexample-triage.md) · [M.2](milestone-m13-snapshot-namespace-model-implementation.md) · [Contratto M.1a ratificato](milestone-m13-snapshot-namespace-crash-model.md)

1 dicembre 2026. **COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED.** Il caso CRC è **B — Expected fail-closed recovery** nella tassonomia dell'incarico M.3. Non è confermata una violazione di safety di dati/voti garantiti, né un difetto del modello o dell'oracolo nei casi analizzati. P2 resta falso nelle immagini negative: disponibilità/recovery autorevole non superati. M13 resta **PARTIALLY COMPLETED**, T-016 completo OPEN/PARTIAL. Questo triage non modifica i risultati negativi M.2.

## Baseline, fonti e lavoro eseguito

Git iniziale pulito, HEAD effettivo `e536cd6` (`test(storage): model snapshot namespace crash outcomes`); precedenti `03c5489`, `0e77abe`, `cea50ad`, `f6e2b05`. M.2 è già committata dal responsabile: nessuna sua modifica locale pendente da correggere o sovrascrivere. L'HEAD `03c5489` del rapporto precedente è storico. Nessun reset/clean o commit eseguito qui.

Audit sui testi IT/EN di roadmap, T-016/AC-016, testing strategy, fault injection, M.1a/M.2; ADR-005/ADR-010 e rispettivi emendamenti ACCEPTED, C-02/C-03, matrice residui M13. Riesaminati generatore, stato/replay/oracolo namespace, fixture e controlli negativi, frame/Replay WAL, recovery combinato, CURRENT/manifest, publisher unico, handoff writer e vincoli H.1/J/K. I testi di roadmap/test/fault/ADR sono invariati fra `03c5489` e HEAD. Le appendici storiche non annullano gli emendamenti successivi.

M-NS-01/02/03 e MNS-COMMON-v1/MNS-A-v1/MNS-B-v1 restano ACCEPTED come specifiche astratte: prefisso sincronizzato immutabile, byte incerti scritto/zero, namespace separato, relazioni A/B esatte, barriere conservate dopo errori composti. Nessuna nuova assunzione, filtro del generatore o proprietà fisica APFS.

Eseguito il replay **prima** dell'analisi/minimizzazione; fixture originali mai riscritte. Comando repository: `go test -p=1 ./internal/faultsim -run 'NamespaceSavedReplayFixtures|NamespaceFullCRCAndIncompleteTail' -count=1 -v`, PASS. Include tail incompleta, frame completo valido, CRC completo invalido e buchi non contigui, in entrambi i profili.

Diagnostica aggiuntiva solo in un test temporaneo sotto `/tmp`, caricato con `go test -overlay=/tmp/quorumkv-m3-overlay.json -p=1 ./internal/faultsim -run '^TestM3TargetedDiagnostics$' -count=1 -v`, PASS. Nessun file Go del repository aggiunto/modificato. Riusa le API e i builder esistenti, decoder e recovery attuali; non altera la loro semantica. Ultima esecuzione: 25 record diagnostici, senza WalkNamespace né ripetizione delle 1788 assegnazioni: 23 manifest riprodotti identici, un confronto sul prefisso garantito e una sonda staging-only. Le copie materializzabili sono root private temporanee; gli alias non vengono materializzati. Output diagnostico temporaneo `/tmp/quorumkv-m3-diagnostics.json`; fatti necessari e procedura sono riportati qui, senza dipendere dalla conservazione di quei temporanei. Errori reali ENOENT sono normalizzati omettendo il pathname temporaneo.

## Registro dei casi

Identificatori locali di triage, non nuovi requisiti o ADR. Tutti gli scenari hanno seed **13**, harness **quorumkv-m13-namespace-v1**, envelope **2**, common **MNS-COMMON-v1**, crash **SystemCrashModel**. Nessuna divergenza di replay: la colonna indica il primo risultato negativo del recovery, non una divergenza dalla fixture.

| Caso | Profilo / taglio | Primo esito negativo | P1 | P2 | Classificazione M.3 / invariante | Conseguenza T-016 |
|---|---|---|---|---|---|---|
| CRC-A13, fixture invalid-crc | A, cut 2; prima possibilità cut 1 | DecodeFrame: checksum mismatch a offset 436; Replay non restituisce stato utilizzabile | true | false | **B — Expected fail-closed recovery**; preservazione prefisso/voto/commit garantiti e nessun apply speculativo rispettati | Controesempio al recovery autorevole totale, non PASS; materiale finale disponibile altrove |
| CURRENT-B13-2 | B, cut 40/41/42, mask 2 | CURRENT assente; tmp presente | true | false | **B**, sensibilità namespace; nessuna autorità alternativa inventata | Esistenza materiale positiva; recovery ordinario negativo |
| CURRENT-B13-3 | B, cut 40/41/42, mask 3 | CURRENT e tmp assenti | true | false | **B**, sensibilità namespace; checkpoint precedente modificato solo da rename effettivamente invocata | Come sopra |
| ALIAS-CURRENT-B13 | B, cut 40/41/42, mask 4/6 | unsafe CURRENT, nlink astratto=2 | true | false | **B**, fail-closed astratto per vincolo file regolare; nessun difetto fisico dimostrato | Negativo autorevole, non materializzato |
| ALIAS-DIR-B13 | B, cut 26/27/28, mask 4 | Nessun errore; alias di directory condividono figli | true | true | Nessuna violazione dimostrata; controllo strutturale positivo solo astratto | Non è un controesempio P2; non è prova reale APFS |
| STAGING-ONLY | Sonda diagnostica, non replay di un crash della pubblicazione | CURRENT indica finale assente, resta solo gen-3.tmp completa | true | false | Decisione di accettazione pendente; reader rifiuta correttamente | Non conteggiabile automaticamente come AC-016 positivo |

Le dodici occorrenze negative B sono **tre immagini complete distinte**, verificate con hash dell'immagine, non dodici guasti diversi: mask 2 a tre cut; mask 3 a tre cut; mask 4/6 a tre cut. Hash rispettivamente `c5b4351596273a2d637e00395d9cb5aba989c68caed83222e95aa0907310aeb5`, `a0feeb1e17c60a46a88aecb58d5d8eac857d6b1e8a11f83ef4ed5eb64a6a4e7f`, `58a68ca75ce75ecffb82a1d4311e45d1d54ed95e0569555881569f4e943f9286`. Le tracce/scelte restano distinte; non si applica una riduzione retroattiva alla copertura M.2.

Altri negativi: il witness CRC con due buchi non contigui, comune A/B, ha la stessa causa ma scelta byte distinta; rimane negativo. I dodici controlli negativi dell'oracolo M.2 (WAL eliminato, floor regredito, apply speculativo, risultato CAS perso, fallback ecc.) sono input intenzionalmente falsificati per verificare il rilevamento, non dodici nuove violazioni osservate del protocollo. Le nove occorrenze M.2 non materializzabili includono **sei alias CURRENT negativi e tre alias-directory positivi**. Non risultano altre classi negative nelle otto ricerche M.2 documentate; ciò non afferma assenza in combinazioni inesplorate.

## CRC-A13: ricostruzione byte per byte

[Fixture immutata](../fixtures/m13-namespace-invalid-crc.json), case SHA `2cf014cd84e087f0fe0f884cb0defe1f5c6250374ff2676617ca1bf0bb706660`. CURRENT inode 3 è canonico, seleziona **gen-3**, snapshot inode 17 a S=6/termS=2; WAL **gen-3/wal**, inode **18**. Root: CURRENT→3, IDENTITY→2, LOCK→4, gen-1→10, gen-2→13, gen-3→16. Nessun rename/unlink o errore di barriera nella traccia minima.

Stato iniziale: WAL sincronizzato lungo **436** byte. Traccia completa della fixture: evento 1/call 1 `write.invoke` con 76 byte; evento 2/call 1 `write.result success`, Written=76. Cut 2 dopo il ritorno, prima di qualunque File.Sync del nuovo frame; nessuna primitiva attiva/incerta al taglio. Barriere riuscite: quelle della baseline iniziale; barriere fallite: nessuna; Sync successiva: **non invocata**, non fallita. Scelta `Data[18]={Length:512,Zero:[460]}`, nessuna scelta namespace.

| Frame | Offset / dimensione | Contenuto originale | Garanzia al taglio |
|---|---|---|---|
| seq 1 | 0 / 95 byte | C=6, hard state term=4/vote=n2 | Interamente sincronizzato |
| seq 2 | 95 / 341 byte | Entry 7 PUT speculative=BAD, 8 read, 9 noop; C=6 | Interamente sincronizzato, entry 7..9 non committed |
| seq 3 | 436 / 76 byte | Solo hard_state term=5/vote=n3 | Tutti i 76 byte scritti, nessuno garantito da nuova Sync |

Intervalli zero-based half-open: garantito `[0,436)`, incerto `[436,512)`. Header seq3 `[436,460)`, payload `[460,512)`, CRC memorizzato `[456,460)`. Header esadecimale originale e sopravvissuto:

`5157414c000100010000003400000000000000039120ae07`

Magic QWAL, versione 1, tipo 1, payload dichiarato **0x34=52** byte, sequence **3**, frame **24+52=76** byte. Payload originale: `{"hard_state":{"current_term":"5","voted_for":"n3"}}`. Dopo crash tutti i 512 byte di lunghezza sopravvivono; l'unico cambiamento è offset **460**, relativo frame **24**, da **0x7b** (`{`) a **0x00**. Restano 75 byte originali del nuovo frame e un byte zero. Nessun byte del prefisso garantito cambia.

CRC32C su header[:20]+payload, calcolato anche indipendentemente con polinomio riflesso Castagnoli 0x82f63b78: memorizzato **0x9120ae07**, ricalcolato sull'originale **0x9120ae07**, ricalcolato sul sopravvissuto **0x6315c9ea**. Il CRC memorizzato è intatto; è il payload a differire. Frame1/2 mantengono CRC **0x86ff60d2** e **0x748ea0d7**. Non manca alcun byte dichiarato: **frame completo invalido**, non incomplete tail.

Decoder reale: `storageformat: checksum mismatch`; `wal.Replay`: `wal: corrupt or inconsistent persistent state` più checksum mismatch, con State.Sequence=0 nella risposta d'errore: il reader non espone il prefisso come stato utilizzabile. `OpenSnapshotSessions` sulla copia intatta dell'immagine negativa rifiuta con lo stesso errore; RecoverCommitted non riceve uno stato autorevole valido e non applica nulla. Il caso con tail fisicamente incompleta, verificato separatamente dal test esistente, segue invece la riparazione limitata già prevista. Nessun rietichettamento della corruzione completa come tail incompleta.

Il primo taglio che **può** produrre la medesima immagine è cut 1: write attiva con sopravvivenza di tutti i byte effettivamente scritti. Riprodotto espressamente in A e B; il caso salvato cut 2 prova anche il ritorno write riuscito. L'errore non dipende da crash-atomicità del rename e non è degradato a sensibilità B.

### Storia garantita e conclusione di safety

Floor esterno al cut: **term=4, vote=n2, C=6, N=9**. Il nuovo frame non contiene entry né checkpoint commit: solo metadati term=5/vote=n3 **non sincronizzati**, senza token di successo/risposta di voto garantita nella traccia. Non è corretto chiamarlo entry committed o speculativa: è una transazione hard-state incerta rispetto alla persistenza. Il suffisso log speculativo 7..9 è nel frame2, già sincronizzato ma non applicabile perché C=6.

Snapshot S=6 e prefisso `[0,436)` conservano la storia richiesta: PUT, DELETE, CAS riuscita/fallita e retry CAS con risultato originale. Diagnosi separata su una **nuova copia del solo prefisso noto garantito**: Replay e recovery reali ricostruiscono esattamente il riferimento, C=6/N=9, term=4/vote=n2, LastApplied=ScheduledApplyIndex=6; confronto canonico KV/sessioni completo uguale, x=D/y assente, nessuna entry 7..9 applicata. Non è un repair della fixture, una policy di startup o autorizzazione a troncare CRC invalidi. Il confine 436 è noto all'esperimento, **non** un nuovo marker persistente disponibile al recovery ordinario.

Dunque la storia confirmed è **materialmente conservata**, ma **non restituita dal percorso autorevole sull'intero WAL negativo**. P1=true anche tramite gen-1/gen-2 complete; P2=false per gen-3 selezionata. Non sono dimostrate perdita di dati committed dell'intero cluster, regressione di un voto garantito o apply errato: non esiste prova quorum da questa root. Classificazione **B — Expected fail-closed recovery**, non A/C/D/E. Rimane un controesempio reale del modello alla proprietà più forte “recovery autorevole sempre disponibile su tutte le immagini SystemCrashModel ammesse”; non è un PASS automatico AC-016.

## CURRENT assente e alias: sequenza causale minima

[Fixture CURRENT assente](../fixtures/m13-namespace-current-missing.json), case SHA `a4fece005d4e41961d740386de758f57b6d16d0659c3ef5dd06c1add8a58f271`. Prima della nuova pubblicazione CURRENT→inode 3 seleziona gen-2, S=4/C=6/N=9, ed è durevole. Nuova gen-3 usa inode directory 30, snapshot 31, WAL 32; entrambi File.Sync/Close/validate riusciti e DirSync staging call24 riuscita. Rename gen call26 riesce, root Sync call28 riesce al cut29: gen-3 finale e completa è garantita, CURRENT vecchio ancora autorevole.

Da quel checkpoint, sequenza residua esatta: create CURRENT.tmp call30; write call32; File.Sync call34; Close call36; validate call38, tutti invoke/result success; rename CURRENT.tmp→CURRENT call40 invocata. CURRENT.tmp inode **33**, byte completi 237 sincronizzati; il nome nella root non è ancora garantito. Cut40 è l'invocazione attiva; cut41 include risultato rename success; cut42 include solo invocazione della successiva root DirSync call42, il cui ramo non completato è usato. Nessun esito noto fallito. Al cut40 non è stata invocata root Sync finale; al cut42 è incerta, non conosciuta riuscita. Il successo operativo/pubblicazione/writer handoff non è raggiunto a nessuno dei tre tagli.

q=1 è scelto dalla create pendente con `Namespace[30]=1`, non dedotto da File.Sync. Per call40 B usa mask `a+2b+4c`:

| Mask | a,b,c | Namespace CURRENT.tmp / CURRENT | Conseguenza |
|---|---|---|---|
| 2 | 0,1,0 | 33 / assente | Sorgente sopravvive, vecchio CURRENT rimosso, nuovo non installato |
| 3 | 1,1,0 | assente / assente | Entrambi i nomi assenti |
| 4 o 6 | 0,0,1 oppure 0,1,1 | 33 / 33 | Due dentry verso **lo stesso** manifest, non due contenuti |

CURRENT assente: oracle `missing CURRENT`; reader reale `ErrNotInitialized`/ENOENT, senza bootstrap o fallback. Il vecchio manifest inode3 è orfano nel pool; gen-2 e gen-3 sono entrambe recuperabili al loro C=6, oltre a gen-1. Nessuna generazione viene scelta automaticamente. P1=true/P2=false.

Alias CURRENT: byte del manifest nominalmente diretti a gen-3, immutati; due dentry regolari distinte danno nlink=2. L'oracolo fallisce `unsafe CURRENT` **prima** di valorizzare Selected; campo Selected vuoto, non un recupero riuscito da gen-3. Il controllo coincide con `storagefs.regular` per i file regolari. Nessun hardlink creato, nessun recovery reale su questo layout dichiarato; verifica soltanto astratta. P1=true/P2=false.

In A, con gli stessi fatti pre-crash e senza barriera finale, rename è prima/dopo: vecchio CURRENT oppure nuovo CURRENT valido; non assenza né alias del selettore. Le immagini aggiuntive sono quindi sensibilità B, non controesempi A né guasti APFS osservati. Riprodotti anche i quattro mask a cut43, dopo **risultato root Sync success**: tutti P1/P2 veri, CURRENT→33 senza tmp. La barriera assorbe le precedenti alternative, non si annulla un checkpoint già riuscito.

Alias directory: create call2 q=1 e rename gen call26 mask4 ai tagli26/27/28 producono gen-3.tmp→30 e gen-3→30, parent inode1, figli condivisi snapshot31/WAL32. Ogni file figlio ha una sola dentry, pur essendo raggiungibile per due percorsi; quota percorre entrambi i pathname. CURRENT rimane il vecchio inode3, seleziona gen-2 valida: **P1=true/P2=true**. Nessun controllo nlink directory inventato; immagine coerente con B, non materializzabile con le primitive consentite. L'assenza di verifica fisica resta esplicita, anche per questo esito astratto positivo.

## AC-016: testo, termini e proposta non ratificata

Testo ufficiale IT, [AC-016](acceptance-criteria.md): «Crash a ogni fase lascia almeno una generazione recuperabile.» Procedura: fermare ogni cutpoint pubblicazione/cleanup; evidenza CURRENT e generazione recuperata per caso. [T-016](testing-strategy.md): «Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» EN: “A crash at every phase leaves at least one recoverable generation”; T-016 “Stop at every generation publication/cleanup cutpoint.” Nessun testo modificato.

| Termine | Significato nei contratti esistenti |
|---|---|
| Generazione | Identità directory con coppia snapshot/WAL coerente, identità/profilo e dipendenze richieste; il solo nome non prova validità |
| Staging | gen-N.tmp di costruzione, non pubblicata tramite CURRENT |
| Finale | gen-N dopo rename; nome finale da solo non dà autorità né prova Sync |
| Completa | Tutti i file/byte necessari presenti; può ancora fallire codec/identità/CRC |
| Validata | Controlli superati sui byte letti; validazione non è una barriera |
| Materialmente recuperabile | Coppia raggiungibile che supera codec e recovery al proprio checkpoint: P1 include finale e staging completa qualificata |
| Selezionata | Nome indicato dal CURRENT effettivo valido; una coppia indicata ma invalida non diventa recuperabile |
| Autorizzata per recovery | Solo selezione CURRENT valida con tutti i vincoli/storia richiesti: P2, non staging o archivio B per iniziativa del reader |

**A — solo finali qualificate:** coerente con nomi selezionabili dal reader, ma la frase materiale di AC-016 non esclude espressamente staging. **B — staging completa qualificata come esistenza materiale:** coerente con P1 approvato e codec comuni; non implica pubblicazione o recovery ordinario. **C — due proprietà distinte:** meglio supportata dall'insieme M.1a/ADR/T-016, preserva P1 e P2 senza equivalenze indebite. Non decide da sola il conteggio ufficiale staging.

**Chiarimento proposto — PROPOSED / PENDING APPROVAL**, un unico pacchetto di accettazione, nessun nuovo ADR/ID normativo: «Registrare separatamente esistenza materiale (P1) e recovery autorevole (P2). Per la sola clausola materiale AC-016, contare una generazione finale **o staging** soltanto se completa, raggiungibile e qualificata con tutte le dipendenze al proprio checkpoint, specificandone la classe. Per l'accettazione integrale T-016 verificare separatamente CURRENT e la storia garantita; P1 non sostituisce P2 e fail-closed non trasforma un P2 negativo in PASS. Documentare espressamente ambito dei modelli di crash e i controesempi, senza dedurne garanzie fisiche.» Raccomandazione: **C con contributo materiale B esplicitato**. Il responsabile può approvare, rivedere verso sole finali A o respingere. Fino alla ratifica, staging-only rimane questione irrisolta e non evidenza ufficiale positiva.

La sonda staging-only di M.2/M.3 verifica questa distinzione, **non** prova che le generazioni finali durevoli spariscano nella pubblicazione reale: è un'immagine diagnostica costruita togliendo i nomi finali, non un crash riprodotto della traccia approvata. Il replay della pubblicazione mantiene finali precedenti garantite. Nei casi CRC/CURRENT negativi effettivi esistono finali qualificate, quindi il problema staging **non cambia** il loro P1 vero né il loro P2 falso. La proprietà materiale è soddisfatta per queste immagini; l'accettazione integrale T-016 resta aperta.

## Opzioni tecniche valutate, senza implementazione

| Opzione | Giudizio circoscritto alle evidenze |
|---|---|
| Aggiungere/spostare Sync WAL | Il writer già fa write→Sync→successo; resta il taglio prima di Sync. Non basta aggiungere la stessa barriera dopo la write né spostare barriere namespace per il caso CRC |
| Cambiare pubblicazione CURRENT | Non corregge il CRC della WAL attiva dopo pubblicazione. In B il taglio prima della root Sync resta da valutare; niente soluzione fisica inventata |
| Layout persistente o separazione della tail incerta | Possibile oggetto di nuovo design per recuperabilità più forte; richiederebbe confine durevole verificabile, regole hard state/ack/crash e compatibilità. Nessuna scelta di formato qui |
| Ignorare CRC / troncare frame completo | **Non raccomandato**. Dopo restart il reader non conosce n=436 del modello; potrebbe eliminare voto/commit già garantiti. La diagnosi del prefisso non autorizza questa policy |
| Rifiuto conservativo | Già corretto e mantenuto; protegge safety, non soddisfa da solo disponibilità/recovery autorevole |
| Chiarimento del contratto di accettazione | Prioritario: distinguere proprietà ed evidenze richieste, non eliminare immagini o restringere il generatore |
| Correggere solo l'oracolo | Nessun difetto dimostrato: false P2 e distinzione FAIL/sensibilità sono coerenti. La tassonomia M.3 è analitica aggiuntiva, non modifica del risultato |

Non è confermata una correzione di produzione necessaria per safety nei casi studiati. Se si richiedesse recovery autorevole totale anche per tutti questi SystemCrashModel, i controesempi escluderebbero una semplice accettazione: occorrerebbe un successivo design specifico. Nessun fallback B proposto.

## Copertura e matrice residua aggiornata

I numeri M.2 restano **storici e non rieseguiti integralmente**: pubblicazione 50 tagli × quattro profili/modelli, cleanup 16 × quattro; 1788 assegnazioni (1512 pubblicazione +276 cleanup), nessuna eliminata per equivalenza, nessun witness della lista pianificata omesso. Non è il prodotto cartesiano dei byte/namespace; i bound ≤64 KiB dati, ≤3 generazioni, ≤256 eventi, ≤64 witness/taglio e ≤10 MiB manifest restano. I 46+4 confronti reali su immagini distinte e i test negativi M.2 non diventano esaustività. I replay M.3 coprono solo i casi mirati sopra, non nuove percentuali di copertura generale.

| Elemento | Evidenza conservata / residuo dopo M.3 |
|---|---|
| Residuo astratto T-016 | Modello implementato, casi riprodotti e classificati; P1/P2 distinti, CRC e namespace negativi conservati. Restano combinazioni non esplorate/equivalenze non provate e criteri di accettazione da ratificare |
| T-016/AC-016 integrale | OPEN/PARTIAL: decidere chiarimento, verificare matrice completa del lifecycle M13 e ambito crash sostenuto. Rifiuto sicuro non è prova di recovery operativo |
| C-01/OQ-05 | Conformità esistente confermata; nessuna codifica o fixture originale cambiata |
| C-02/OQ-01 | CONDITIONALLY READY: primitive/processo storiche non invalidate; chiudere evidenze/limiti del lifecycle M13 senza trasformare A/B in fatti APFS |
| C-03 | CONDITIONALLY READY: conservazione KV/sessioni e hard state studiata, nessun apply improprio; accettazione integrata trigger/handoff/install/cleanup e casi combinati ancora distinta |
| T-015 | OPEN/PARTIAL complessivo; preservate evidenze A–K/L.3/M.2, riesame integrato installazione follower arretrato/retry chunk/cambio termine/epoch ancora necessario |
| T-026 | OPEN/PARTIAL; quote/picco/lifecycle M13 ancora da accettare, report RAM/CPU e misure limitate restano a M15, nessun benchmark anticipato |
| M13 | PARTIALLY COMPLETED; non richiede inventare GC concorrente. H.1/J/K controllati conservati; trigger L.3 già implementato, non da riaprire come “non implementato” della matrice storica L |
| M14 / M15 | Checker/safety/linearizzabilità generale e offline rimangono M14; misure comparative/report rimangono M15. Nessuna attività avviata |

**Unico prossimo intervento minimo prioritario:** decisione umana sul chiarimento AC-016/T-016 proposto sopra. Determina che cosa accettare, preserva i fatti già verificati e impedisce di cambiare decoder/writer senza una necessità dimostrata. Non è proposta simultanea di interventi su più sottosistemi.

## Stato finale e perimetro

**COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED.** Nessun correctness issue confermato nel contratto di safety applicabile ai casi analizzati; recovery autorevole negativo ancora aperto nelle immagini elencate. Rimangono decisione staging/accettazione, ulteriori evidenze nel dominio limitato e limiti di piattaforma non verificati; nessuna garanzia fisica nuova.

Git finale HEAD **e536cd6**, invariato; due sole nuove relazioni IT/EN, nessuna modifica a codice, test/fixture tracciati, oracoli, generatore, M.2, ADR ACCEPTED, criteri, roadmap, GC o startup. Diagnostica solo temporanea fuori dal repository; nessun commit. Budget aggiuntivo **0 €**, offline, Go 1.27.4 darwin/arm64, GOMAXPROCS=2, dati piccoli, nessun cluster, servizio, cloud, stress, WAL grande, crash OS o power loss; nessun processo lasciato attivo.
