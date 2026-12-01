# M13 Fase M.5 — Reporting di accettazione AC-016

[Indice](README.md) · [English](../en/milestone-m13-ac016-acceptance-reporting.md) · [Decisioni ratificate](pre-m13-ac016-acceptance-review.md) · [Triage M.3](milestone-m13-crash-model-counterexample-triage.md)

1 dicembre 2026. **AC-016 ACCEPTANCE REPORTING PHASE COMPLETED.** AC16-01/02/03 ACCEPTED per chiarimento/reporting soltanto. Il report aggiunge P1-finale e mantiene separati esistenza, autorità, safety e copertura. M13 resta **PARTIALLY COMPLETED**, T-016 completo **OPEN/PARTIAL**. Nessuna nuova garanzia fisica.

## Stato iniziale, Git e verifica contrattuale

All'ingresso HEAD `d9652a5`; cinque commit osservati: `d9652a5`, `e536cd6`, `03c5489`, `0e77abe`, `cea50ad`. Due soli file M.4 IT/EN non tracciati, preservati con aggiunta della ratifica in testa. Durante il lavoro HEAD è avanzato esternamente a `87dbcf2` (`docs(testing): propose conservative AC-016 acceptance classification`), registrando M.4; il diff dei due testi rispetto a quella baseline contiene soltanto le nuove note. Nessun reset/clean o commit dell'agente.

M.4 era una proposta non approvata; M.3 aveva triage completato con decisione di accettazione pendente. Modello M.2, P1/P2, M-NS ACCEPTED, evidenze limitate 1788 assegnazioni M.2 e 25 record diagnostici M.3 preesistevano. Questi numeri non vengono reinterpretati come copertura completa.

Fonti esaminate: roadmap IT/EN, T-016/AC-016 originali, M.4/M.3/M.2 IT/EN, M-NS, ADR-005/010 con emendamenti H.1/J/L.2 pertinenti, C-01/C-02/C-03, matrice residui, manifest/replay M12 e M.2, oracolo, validator snapshot/WAL e recovery CURRENT. Le decisioni approvate prevalgono sui riepiloghi storici.

[AC-016](acceptance-criteria.md): «Crash a ogni fase lascia almeno una generazione recuperabile.» Procedura [T-016](testing-strategy.md): «Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» Evidenza: «CURRENT e generazione recuperata per caso.» Il testo non impone espressamente il conteggio dello staging; il conteggio conservativo appena ratificato è quindi applicabile senza contraddire un obbligo espresso. **Nessun conflitto di accettazione rilevato**, nessuna riscrittura del criterio. Restano separati tutti gli altri obblighi di recovery, safety e conservazione della storia.

## Ratifica tracciata

Le due note M.5 nei documenti M.4 registrano la ratifica senza riscrivere alternative o motivazioni precedenti:

| Decisione | Stato | Regola adottata e limite |
|---|---|---|
| AC16-01 — Conteggio | ACCEPTED | Per la sola clausola letterale contano finali complete qualificate; staging valido resta diagnostica. Nessuna scelta automatica di altra finale |
| AC16-02 — Separazione | ACCEPTED | P1-materiale, P1-finale, P2-autorevole e safety distinti; P2 ⇒ P1-finale ⇒ P1-materiale, converse non garantite |
| AC16-03 — Esiti/profili | ACCEPTED | PASS/FAIL/INCONCLUSIVE per proprietà, profilo, taglio e dominio; fail-closed non promuove P2; B resta visibile e non è prova APFS |

È una classificazione diagnostica/di accettazione, non un protocollo persistente nuovo. H.1/J/L.2, M-NS, testo ufficiale, codec, writer, publisher, recovery e startup non cambiano. Le etichette PROPOSED nei paragrafi storici M.4 restano tali nel loro contesto temporale; la nota di ratifica prevale sullo stato corrente.

## Implementazione e formato derivato

Due soli file Go nuovi: [namespace_acceptance.go](../../internal/faultsim/namespace_acceptance.go) e [test mirati](../../internal/faultsim/namespace_acceptance_test.go). Nessun file esistente del modello M.2 o M12 viene modificato. `ReportNamespaceAcceptance` è accessibile al test harness dentro il package interno faultsim, senza API di prodotto, CLI operativa o chiamanti runtime nuovi.

Il report ha versione **quorumkv-m13-acceptance-report-v1**, distinta dall'envelope M.2 `manifest_version=2` e dai manifest M12 v1. Non è un file autorevole né un nuovo formato dei nodi. Contiene ID/seed/versione/profilo/crash/cut, SHA del manifest e del caso, revisione originale, tipo di scenario, appartenenza dichiarata al dominio ufficiale e relativa fonte, condizioni, limiti di copertura, tre predicati, clausola letterale, safety, storia committed, recovery reale, materializzabilità, testimoni finali/rifiuti e divergenze. Non contiene un booleano globale passed.

La lettura controlla il sigillo originale tramite marshal senza `Bytes`/risigillatura, poi usa `ReadNamespaceManifest` e il replay già esistente. Una modifica risigillata del risultato viene rilevata confrontando il replay. Il report conserva separatamente i booleani e la classificazione originali; nessun manifest viene scritto, normalizzato o riparato.

`P1-materiale` e `P2-autorevole` derivano dai risultati M.2 verificati tramite replay, con la stessa semantica. Il reporting non introduce una seconda implementazione del recovery. Un risultato esistenziale materiale positivo resta dimostrato anche se il successivo controllo della storia di P2 è INCONCLUSIVE; un booleano negativo prodotto da una verifica incompleta non diventa invece prova di falsità.

## P1-finale indipendente da CURRENT

La nuova validazione enumera soltanto i binding finali canonici raggiungibili, in ordine deterministico, senza scegliere il massimo ordinale e senza leggere CURRENT per decidere P1-finale. Verifica configurazione e IDENTITY v2 esatte, layout/permessi/nlink/quote e, per ogni candidato, riusa `nsPairAt`: coppia esatta snapshot/WAL, DecodeSnapshot, binding cluster/config, wal.Replay e RecoverCommitted/Capture reali al proprio checkpoint. Non è sufficiente il nome, uno snapshot isolato o una lista `Final` memorizzata. Non si assemblano file da generazioni diverse.

Il testimone contiene nome/inode/S/termS/C/N/termine/voto; i candidati rifiutati conservano l'errore. Una tail incompleta segue soltanto la policy già esistente; un frame completo con CRC invalido non passa. Questa validazione è in memoria e non apre il WAL operativo né tronca/riscrive byte.

- Staging completa qualificata: P1-materiale può essere vera, P1-finale falsa.
- Finale incompleta o incompatibile: non è un testimone finale.
- Directory/inode irraggiungibile: non conta, anche se il pool conserva i byte.
- Finale raggiungibile non selezionata: può contare al proprio C; non autorizza fallback e non prova gli ultimi successi.
- Alias-directory B: stesso inode/figli, nomi finale/staging distinti, nlink regolari contato per dentry e quota per pathname come nel modello; esito positivo resta astratto.

Le implicazioni vengono verificate esplicitamente senza forzare valori. `P2=true/P1-finale=false` o `P1-finale=true/P1-materiale=false` produce errore `ErrNSAcceptance`, non warning o PASS. Un esito falso risigillato del manifest produce `ErrDivergence`. SHA originali e Issues restano nel report restituito per diagnosi; **un errore non nullo invalida l'uso del report come evidenza di accettazione**. Non si corregge artificialmente un predicato. La valutazione delle implicazioni rispetta anche valori ignoti: un conseguente già vero può provarne una senza inventare il valore dell'antecedente.

## Assi, dominio e provenienza

Ogni asse ha stato PASS/FAIL/INCONCLUSIVE, motivazione, fonte e valore opzionale; assenza del valore significa proprietà non stabilita. Safety non viene dedotta da P1-finale o dalla sola assenza di errori. Senza evidenza indipendente pertinente resta INCONCLUSIVE, compatibile con «nessuna violazione confermata» del triage. Non è una nuova segnalazione di safety failure.

Le osservazioni esterne di safety/storia/recovery reale richiedono SHA esatto del caso, fonte consultabile e scope esplicito; il report distingue questa **provenienza dichiarata dal test harness** dalla validazione del modello. Non autentica attestazioni esterne né esegue di nascosto nuovi test reali. Un PASS fisico dichiarato su layout alias non materializzabile produce errore esplicito e non resta PASS. Se P2 è provata, il solo controllo della storia richiesta nell'immagine del modello può essere positivo; non diventa safety Raft globale o recovery fisico.

Domini: `declared_official_cutpoint`, `diagnostic_only`, `unknown`. Appartenenza ufficiale richiede SHA caso corrispondente, fonte della mappatura, tipo e copertura dichiarati; non è indovinata dal nome dello scenario. È dichiarazione vincolata del harness, non approvazione globale di T-016. Nei due ultimi domini il verdetto letterale ufficiale è INCONCLUSIVE anche quando P1-finale è determinata: una sonda può verificare il classificatore senza rappresentare un cutpoint ufficiale.

| Proprietà | PASS | FAIL | INCONCLUSIVE |
|---|---|---|---|
| P1-materiale | Testimone materiale già verificato | Falso verificato dal modello, senza validazione incompleta | Mancanza di prova sufficiente |
| P1-finale | Almeno una finale qualificata | Nessuna finale qualificata con verifica conclusa | Validazione cancellata/incompleta o bound non conclusivo |
| P2-autorevole | CURRENT/coppia/storia/metadati verificati | Negativo determinato già presente nel modello | Storia o verifica autorevole insufficienti |
| Clausola letterale per caso | P1-finale PASS e membership ufficiale documentata | P1-finale FAIL nel dominio ufficiale dichiarato | Fuori dominio, membership ignota o predicato non conclusivo |
| Safety/storia/recovery esterni | Evidenza positiva vincolata al caso e allo scope | Evidenza negativa vincolata al caso e allo scope | Osservazione assente/insufficiente; non si inventa PASS |

Il filtro `NamespaceAcceptanceForProfile` restituisce tutti i report del profilo richiesto, negativi inclusi. Aggiunte automaticamente le condizioni A (crash-atomicità condizionata) oppure B (sensibilità astratta). Un P2 negativo comune in A/B resta FAIL; il risultato originale SENSITIVITY_COUNTEREXAMPLE resta visibile quando pertinente. Nessuna condizione equivale a prova hardware.

## I cinque casi: risultati effettivi

Valori raccolti dai test mirati M.5; i dati M.2/M.3 non sono cambiati. PASS/FAIL sono per asse e immagine, non esito dell'intero AC-016.

| Caso / profilo / cut | P1-materiale | P1-finale | P2 | Clausola letterale nel test | Safety | Recovery reale riportato / materializzabilità |
|---|---|---|---|---|---|---|
| CRC-A13 / A / 2 | PASS | PASS | FAIL | INCONCLUSIVE: traccia diagnostica WAL, nessuna mappatura automatica a pubblicazione/cleanup | INCONCLUSIVE: nessuna violazione confermata, prova globale non fornita | FAIL storico M.3: decoder rifiuta; materializzabile, non rieseguito dal reporter |
| CURRENT-B13 / B / 40 | PASS | PASS | FAIL | PASS solo esistenza, nel cut di pubblicazione dichiarato | INCONCLUSIVE | Evidenza reale non fornita a questo report; materializzabile strutturalmente |
| ALIAS-CURRENT-B13 / B / 40 mask4 | PASS | PASS | FAIL | PASS solo esistenza nel modello | INCONCLUSIVE | INCONCLUSIVE reale; non materializzato con primitive consentite |
| ALIAS-DIR-B13 / B / 26 mask4 | PASS | PASS | PASS | PASS solo esistenza nel modello | INCONCLUSIVE | INCONCLUSIVE reale; non materializzato con primitive consentite |
| STAGING-ONLY / sonda / 0 sintetico | PASS | FAIL | FAIL | INCONCLUSIVE: diagnostica fuori dominio, non failure ufficiale del criterio | INCONCLUSIVE | Nessuna nuova osservazione reale; nessuna finale qualificata |

Per CRC-A13 `[0,436)` rimane garantito, `[436,512)` incerto, byte460 da 0x7b a zero; CRC 0x9120ae07 contro 0x6315c9ea. Hard state term5/voto n3 non garantiti, C=6/N=9 term4/voto n2 materialmente preservati; nuova P1-finale non sana P2. La storia materiale positiva nel report CRC è evidenza esterna M.3 dichiarata e vincolata al caso, non recovery ordinario riuscito. B assente/alias resta negativo; alias-directory resta positivo soltanto nel modello. Non si creano hardlink.

## Test, replay e compatibilità

Sei funzioni di test principali e 33 sottocasi nominali (39 righe RUN), più verifiche nei loop: cinque casi; matrice minima 1–17; falsificazione/implicazioni; domini; provenienza; alias; budget; A/B; compatibilità; validazione incompleta; tre esiti delle osservazioni. La matrice richiesta 1–24 è coperta, con ulteriori negativi per evidenze non vincolate o claim fisici impossibili.

Controllati finali/staging validi e incompleti, orfani irraggiungibili, CURRENT valido/assente/corrotto/mancante destinazione, B valida non autorevole, coppia snapshot/WAL incompatibile, **IDENTITY v2 valida ma node_id incompatibile**, manifest incompleto, staging CRC invalido, tutte le combinazioni pertinenti P1/P2, tentativo di P2 vero falso risigillato, informazioni insufficienti, contesto cancellato e riferimento esterno atteso mancante. Quest'ultimo lascia P1-materiale/P1-finale provate e P2 INCONCLUSIVE: la mancanza di storia non avvelena gli assi già dimostrati.

Manifest M12 v1 letto/riprodotto con API originali e fixture immutata; nessun tentativo di leggerlo come immagine namespace. Entrambi i manifest M.2 salvati letti, replay identico, report derivato e confronto byte della rappresentazione prima/dopo. I test sintetici usano il modello esistente senza cambiarne le regole e sono diagnostica, non nuovi cutpoint ufficiali. Il nuovo report JSON è versionato e sottoposto a round-trip; non riscrive il manifest sorgente.

Verifiche eseguite: gofmt, `go vet -p=1 ./...`, build `GOOS=darwin GOARCH=arm64 go build -p=1 ./...`; `go test -p=1 ./internal/faultsim -run NamespaceAcceptance -count=1 -v`; regressioni `go test -p=1 -count=1 ./...` M01–M12 e M13 pertinenti, poi controllo finale della versione aggiornata; race mirato `go test -race -p=1 ./internal/faultsim -run NamespaceAcceptance -count=1`; verificatore canonico Python, confronto hash fixture/fonti, dipendenze, documenti IT/EN e diff. Go 1.27.4 darwin/arm64, GOMAXPROCS=2, cache temporanea, GOPROXY/GOSUMDB off; contesti test con timeout 45 s. Le regressioni con listener usano l'ambiente loopback autorizzato.

Nessuna nuova enumerazione per il reporting. La regressione completa esegue anche i witness M.2 preesistenti, senza ampliarli né contarli come nuova copertura di accettazione. Nessun benchmark o confronto fisico nuovo; le osservazioni reali M.3 sono storiche. Corretti durante lo sviluppo del solo reporting: evidenza ufficiale vincolata al caso, rifiuto di claim fisici su alias e separazione della P1 materiale positiva da una P2 incompleta.

## Matrice T-016 e residui

| Requisito originale / ambito | Tagli ed evidenze | Esistenza finale | Recovery autorevole / safety | Profilo, controesempio e limite | Stato |
|---|---|---|---|---|---|
| T-016: ogni taglio pubblicazione/cleanup, CURRENT e generazione per caso | M.2: 50 tagli pubblicazione e 16 cleanup × quattro combinazioni; 1788 witness limitati. M.5: casi mirati 40/26; CRC diagnostico2, staging sintetico0 | Nuovo asse verificato sui casi, indipendente da CURRENT | P2 negativo CRC/CURRENT/alias preservato; safety non auto-promossa | ProcessCrash e SystemCrashModel distinti; A condizionato/B sensibilità; combinazioni non esplorate restano | OPEN/PARTIAL complessivo |
| AC-016: esistenza letterale | AC16-01 accetta finali qualificate; membership richiesta per verdetto ufficiale | PASS locali B indicati; STAGING-ONLY falso come predicato ma non FAIL del criterio fuori dominio | Non sostituisce altri contratti o dimostra startup | Nessuna chiusura da report o da sonda | Criterio completo OPEN/PARTIAL |
| Conservazione/recovery C-02/C-03 e ADR | P1/P2, hash/identità/sessioni/suffisso e replay preesistenti, errori report espliciti | B qualificata può essere testimone al proprio checkpoint | Storia garantita da verificare separatamente; limiti autorevoli ancora aperti | Nessuna perdita globale Raft o difetto hardware dimostrato; no fallback | CONDITIONALLY READY |

T-015 OPEN/PARTIAL complessivo: evidenze installazione/epoch/retry precedenti preservate. T-026 OPEN/PARTIAL: quota/picco/lifecycle M13 e misure/report risorse M15 ancora dovuti; niente benchmark anticipato. C-01 confermato per formati/conformità esistenti, nessun formato persistente nuovo. M13 **PARTIALLY COMPLETED**; C-02/C-03 complessivi **CONDITIONALLY READY**, M14 non iniziata. Restano accettazione integrata, copertura e combinazioni richieste non ancora provate; nessuna garanzia fisica APFS accettata.

## Esito, perimetro e prossimo intervento

**AC-016 ACCEPTANCE REPORTING PHASE COMPLETED.** Ratifica registrata, report e test mirati completati, risultati negativi conservati. Clausola letterale: soli esiti locali documentati, non completamento AC-016/T-016. Recovery autorevole: ancora FAIL nelle immagini negative. Safety: nessuna violazione confermata dai casi precedenti, nessuna prova globale nuova; senza fonte pertinente resta INCONCLUSIVE. Nessuna divergenza sostanziale rilevata nei manifest validi; i controlli negativi rilevano quelle introdotte intenzionalmente nei test.

**Unico prossimo intervento prioritario:** riesame di accettazione della matrice integrata M13 già prevista, mappando cutpoint/ambiti ufficiali ed evidenze esistenti ai nuovi assi per identificare la prima obbligazione ancora senza prova. Non è autorizzazione a cambiare decoder/writer/recovery né a imporre P2 universale per il SystemCrashModel.

Git finale HEAD `87dbcf2`; due nuove relazioni M.5, due nuove sorgenti/test del reporter e due sole note di ratifica M.4. M.3, modello M.2, M12, fixture canoniche/manifest, criteri ufficiali, ADR già ACCEPTED, retention, GC, compaction, trigger L.3 e codice operativo invariati. Nessun commit dell'agente, cluster lasciato attivo, reset o clean. Budget aggiuntivo **0 €**, locale/offline, dati piccoli in memoria, nessun cloud, nuove dipendenze, stress SSD, crash OS o power loss.
