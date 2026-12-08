# M14 — Accettazione finale

[Indice](README.md) · [English](../en/milestone-m14-final-acceptance.md)

8 dicembre 2026. **M14 COMPLETED — ACCEPTANCE VERIFIED**. Questa relazione chiude soltanto il perimetro originale di verifica M14. M13 conserva **COMPLETED — OPERATIONAL ACCEPTANCE VERIFIED**; M15 non è iniziata. Costo aggiuntivo **€0**.

## Baseline e obblighi originali

Working tree iniziale pulita. HEAD effettivo `a25fa91e26fe78944b4869119cf5cb7116736c50`, `test(raft): verify apply history, compacted prefixes and acknowledgements`: il responsabile ha registrato manualmente il precedente incremento. Revisioni precedenti: `08ab2fc`, `3d5ea00`, `3fa2d20`, `0dff070`. Nessun reset, clean o commit dell'agente.

Lette roadmap bilingui, requisiti/criteri, strategia test/fault, C-03, entrambe le precedenti relazioni M14 e implementazioni pertinenti Raft, M11, M13, CURRENT/fencing e avvio managed. Il [primo incremento](milestone-m14-initial-increment.md) e la [relazione d'integrazione](milestone-m14-invariant-checker-integration.md) conservano risultati e limiti storici. Riferimenti originali: [roadmap](implementation-roadmap.md), [NFR-001](requirements.md), [AC-021](acceptance-criteria.md), [T-021/T-022/T-024/T-030/T-031](testing-strategy.md), [C-03](architecture-review.md#e-questioni-ancora-aperte), [barriere storage](storage-and-recovery.md), [managed/fencing](milestone-m13-operational-closure.md).

| Obbligo originale residuo | Evidenza di chiusura |
|---|---|
| NFR-001 / AC-021 / T-021: storia committed conservata nei leader reali attraverso compaction | Lo stesso checker indipendente degli eventi consuma transizioni effettive del proprietario, precedenti repliche/checkpoint durevoli osservati, materiale snapshot verificato, prefissi installati, nuove leadership e recovery; il ghost non scompare insieme al prefisso WAL |
| C-03: correlazione managed fra persistenza/pubblicazione/ack/apply/HTTP | Request ID, slot/termine/comando, RPC ID/envelope, osservazioni dopo Sync/pubblicazione, attivazione writer, risposta finale InstallSnapshot, progresso leader, esecuzione worker e HTTP codificato/ricevuto dal client sono correlati nello stesso stream |

## Componenti riutilizzati e profilo osservativo

`TestM14ManagedFinalClosure` richiama `StartManaged`, percorso supportato di `quorumkv managed`, con tre servizi loopback reali e directory v2 private possedute dal test. Riutilizza bootstrap/lease/fencing managed, transport, core, WAL, worker M02/macchina M01, sessioni M11, trigger di compaction, `PublishCaptured`, `PublishReceived`, `TransitionSnapshot`, InstallSnapshot e recovery committed. Non introduce un secondo runtime o una nuova implementazione Raft.

Solo l'override di compaction già previsto per directory temporanee cambia la soglia: 3 entry applicate e clock della compaction avanzato manualmente a30000ms. Timer ed elezioni Raft rimangono reali. Il leader viene scoperto dal core effettivo; nessun ruolo è assegnato artificialmente. L'etichetta fissa `m14-managed-closure-seed14` identifica input e piano controllato dei guasti; non inizializza le estrazioni crittografiche di produzione o lo scheduling OS. Le attese sono guidate da condizioni con scadenza; il replay dell'evidenza salvata è deterministico, una nuova esecuzione socket non promette identità dei byte.

Il nuovo profilo diagnostico opzionale `managed-v1` mantiene Trace.Version=1, separato dai formati database. L'observer richiede opzione esplicita, proprietà managed valida e root temporanea privata. L'override node è privato al package, senza flag/configurazione/endpoint HTTP di fault. Disabilitato, non aggiunge decisioni di persistenza, risposte o modifiche degli outcome. Il recovery richiama il wrapper osservato esistente dello stesso worker; i wrapper live osservano ingresso/completamento effettivi nel worker e delta delle chiamate M01. Il worker non legge Core o Store. La raccolta concorrente copia eventi detached, non esegue I/O nei callback e smette di conservarli al limite esistente10MiB/20000 eventi. Esaurimento significa INCONCLUSIVE.

## Un solo scenario integrato reale

1. Bootstrap/apertura dei tre nodi managed v2; scoperta del leader eletto e attesa dell'apply iniziale.
2. Arresto di un follower effettivo. Completamento PUT(A), DELETE, CAS(assente→B) tramite HTTP reale e maggioranza durevole/apply; conservazione indipendente delle evidenze committed prima della compaction.
3. Avanzamento del solo clock di compaction autorizzato. Attesa di cattura reale, pubblicazione della generazione, CURRENT sincronizzato, handoff writer e completamento del trigger. Il confine tipico S=4 comprende NOOP interno dell'elezione e le tre mutazioni.
4. Commit di un CAS fallito da un secondo client. Riavvio del follower arretrato; InstallSnapshot effettivo con base non zero e catch-up del suffisso obbligatori. Un ack parziale di chunk non diventa prova di replica.
5. Arresto del leader effettivo; scoperta di un altro nodo eletto con termine maggiore. Retry dei CAS riuscito/fallito e confronto degli indici/esiti originali; commit PUT(D), poi GET(D).
6. Riavvio del vecchio leader e attesa dei cursori applicati di tutti i nodi. Arresto completo, riapertura tramite recovery managed, nuova scoperta della leadership, retry PUT(D) e CAS fallito, poi GET(D). Obbligatori indici/risultati originali in cache e zero chiamate M01 duplicate. Attesa dei cursori applicati di tutti i nodi prima dell'arresto finale controllato.

Dataset: una chiave/due client. NOOP interni e letture nel log rimangono entry esplicite; i retry hanno nuovi slot effettivi e vecchi indici del risultato originale. Una trace finale tipica raggiunge indice14. Nessuna entry speculativa diventa committed per la sola presenza nel WAL. Invarianti/oracolo distinguono proposte, sincronizzate, committed giustificate indipendentemente, applicate realmente e interne.

Un campione finale positivo dopo recovery contiene502 eventi,507709 byte, SHA-256 `847a34fee07d78e631ac0a3059197e9a7bcea7b6760721c746447281c8585e7a`. Intervalli di leadership osservati, espressi come ordinali evento inizio→fine: n2/inc1/term1:18→213; n1/inc1/term2:224→337; n3/inc3/term3:403→502. L'ultimo leader eletto ha una base compattata verificata. Sono osservazioni del campione, non vincitori o durate prescritti. Tutti i nodi applicano realmente fino a14 prima dell'arresto.

## Storia indipendente e prefissi compattati

Il checker COMMIT esistente verifica il checkpoint leader tramite entry sincronizzata del termine corrente e risposta già ricevuta da una replica distinta con contenuto durevole compatibile. L'avanzamento follower richiede propagazione osservata da un commit leader provato indipendentemente. In questo profilo solo le entry coperte da tale prova entrano nel ghost permanente. Un checkpoint recuperato non basta: viene confrontato con la prova precedente, validando l'intero prefisso/suffisso ripristinato.

LEADERS verifica transizioni effettive ruolo/termine, Election Safety, Log Matching e ogni posizione committed precedente pertinente nei leader futuri. Registra il termine dell'osservazione originale del commit. Indice/termine coincidenti richiedono prefissi completi disponibili coincidenti, comprese le entry compattate provate indipendentemente. Prova del prefisso assente: INCONCLUSIVE. Avanzamenti diversi o suffissi speculativi non devono essere uguali; identità committed incompatibili o entry garantita assente nel leader futuro producono FAIL. I confronti sono deterministici e lineari nella lunghezza di ciascun log confrontato.

Le attestazioni esistenti legano cluster/config, nodo/incarnazione/epoch, generazione, base/termine al confine, checkpoint/applied, immagine, prefisso e suffisso. Il checker ricalcola il digest dai comandi committed osservati prima, esegue il proprio oracolo M01/sessioni e confronta byte snapshot canonici/risultati. Il digest non è un certificato di quorum. Materiale trasferito/ripristinato verificato può riutilizzare un'immagine già provata; un hash isolato autodichiarato non basta. La selezione snapshot rimane soltanto CURRENT, senza fallback di recovery o rollback di commit confermati.

Gli eventi effettivi di ingresso/completamento nel worker provano ordine degli indici assoluti, nessuna riapplicazione del prefisso, nessun apply speculativo e risultati originali/conteggi corretti. Boot e InstallSnapshot distinguono incarnazioni/epoch. I retry dopo recovery a freddo esercitano anche le cache ripristinate degli esiti riusciti e falliti; l'oracolo non le verifica eseguendo nuovamente la mutazione.

## Dipendenze causali C-03

Il request ID lega ammissione HTTP e slot/termine/comando effettivi. Il fingerprint comprende operazione e comando canonico proiettato, inclusi client_id/sequence; questi campi non entrano nei log operativi. RPC ID, byte completi richiesta/risposta e attore/incarnazione legano richieste, risposte reali del ricevente e successiva ricezione del leader. HTTP positivo richiede apply/risultato corrispondenti completati, entry/checkpoint locali sincronizzati, commit giustificato indipendentemente, precedente evidenza da replica distinta e controlli leader del proprietario/HTTP finale già previsti. L'observer HTTP usa lo stato di quel controllo esistente, senza inventare una barriera successiva. Viene chiamato dopo la codifica; la ricezione del client conferma indipendentemente il corpo codificato.

La pubblicazione ha un distinto ID di tentativo per incarnazione e una generazione selezionata. Catena causale obbligatoria: Sync snapshot, Sync WAL della generazione, Sync directory generazione, rename generazione/Sync root, Sync file CURRENT, rename CURRENT/Sync directory, transizione writer realmente riuscita, materiale snapshot legato, completamento pubblicazione. I punti esistenti `generation.before-rename` e `current.before-publication` avvengono **dopo** il successo delle precedenti barriere di directory. `writer-active` viene emesso soltanto dopo il ritorno positivo di TransitionSnapshot. Nessun ordine totale è imposto ad attività concorrenti indipendenti; i numeri sequenziali rappresentano l'ordine di raccolta, non un clock di latenza.

La prova finale InstallSnapshot verifica anche installed_index, termine al confine, SHA immagine/snapshot_id, done/total/next_offset, termine durevole corrente, pubblicazione completata ed epoch installata in memoria. Soltanto una ricezione **finale snapshot** correlata, consegnata al leader, può giustificarne l'evento snapshot-progress; AppendEntries e ack di chunk non la sostituiscono. Apply/HTTP dopo il catch-up sono verificati nella stessa trace. Il completamento interno della pubblicazione resta distinto da un successo KV client.

L'evidenza mancante non viene riparata retroattivamente da quorum/Sync successivi. Una risposta dimostrata precedente alla propria evidenza necessaria successiva produce FAIL; un'osservazione di durabilità assente produce INCONCLUSIVE. Restano distinti `not_admitted`, `unknown`, risposta codificata ma persa e ricezione definitiva del client. Risposta persa/unknown può coesistere con un effetto committed.

## Controesempi e replay

La stessa trace reale raccolta viene copiata e modificata esclusivamente come input del checker. Nessun bug/fault è introdotto in produzione. Le varianti controllate sono23:17 FAIL attesi,3 INCONCLUSIVE attesi e3 casi legali di incertezza/perdita PASS.

| Caso richiesto | Risultato verificato |
|---|---|
| HTTP positivo anticipato; quorum ricevuto soltanto dopo | FAIL INV-06; la prova successiva non autorizza la risposta precedente |
| Risposta persa dopo effetto committed | PASS senza interpretare perdita come mancata esecuzione |
| Unknown corretto; unknown dichiarato acknowledged | PASS mantenendo incertezza; FAIL INV-06 per promozione |
| Cambio termine; risposta del vecchio leader | FAIL HTTP/INV-06 |
| Apply prima del relativo commit | FAIL APPLY |
| Completamento CURRENT prima della barriera directory; handoff prematuro | FAIL PUBLICATION |
| Osservazione Sync assente | INCONCLUSIVE INV-06 |
| Risultato/indice originale deduplicato modificato | FAIL INV-06 |
| Slot effettivo, termine o request ID incompatibili | Tre casi FAIL HTTP |
| Ack finale install prima della pubblicazione; ack finale per immagine diversa | FAIL INV-06 |
| Attestazione assente; prefisso committed alterato | INCONCLUSIVE PREFIX; FAIL PREFIX dopo ricalcolo dei binding diagnostici |
| Leader futuro che omette o modifica un comando già committed | Due casi FAIL LEADERS |
| Ricevuta chunk sostituita alla prova finale d'installazione | INCONCLUSIVE PUBLICATION; nessun progresso snapshot certificato |
| Ricezione finale snapshot persa senza attribuzione del progresso | PASS dei controlli safety; non prova un trasferimento finale riuscito tramite quella ricevuta mancante |

Ogni variante viene serializzata, validata tramite checksum e ricontrollata ottenendo un report identico. Le diagnosi mantengono proprietà, evento, nodo/incarnazione, indice/termine, atteso/osservato e prima divergenza. Il test assicura che la modifica di un comando committed cambi realmente i byte, anche quando il successore con WAL completo inizia con un NOOP interno.

Artefatti trace privati0600 conservati in una directory temporanea posseduta `quorumkv-m14-final-*`, esterna alle root attive. Il campione nativo sopra si trova in `<TEMP_DIR>/trace.json`; percorsi/vincitori variano fra esecuzioni. Test/comandi rigenerano l'evidenza senza dipendere dai file temporanei conservati.

```sh
export GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off
go test -p=1 ./internal/node -run '^TestM14ManagedFinalClosure$' -count=1 -v -timeout=30s
go build -p=1 -o /tmp/quorumkv-m14-final-checker ./cmd/quorumkv-check
/tmp/quorumkv-m14-final-checker -execution /path/to/trace.json
```

Il ricontrollo CLI effettivo del campione termina con exit0 e APPLY/PREFIX/KV-dedup/COMMIT/INV-06/LEADERS/PUBLICATION/HTTP tutti PASS. Replay M12 precedenti e trace M13 isolate conservano il loro perimetro, eventualmente INCONCLUSIVE; il profilo non aggiorna retroattivamente le relazioni storiche.

## Regressioni e matrice di accettazione

Ambiente: Go1.27.4, darwin/arm64, macOS27.2.1; M5/32GB dichiarati. Package seriali, GOMAXPROCS=2, moduli offline, dataset privati piccoli, massimo tre nodi locali posseduti, scadenze esplicite. Nessun cloud/dipendenza/download, obbligo Docker/VM, crash fisico o benchmark prolungato.

| Verifica | Evidenza/risultato |
|---|---|
| Suite Go completa | `go test -p=1 ./... -count=1 -timeout=180s` PASS, nessuna esclusione; node80.341s, faultsim16.763s, checker13.203s, snapshot35.551s, snapshotinstall2.165s; conservati tutti i casi storici M12/M13 |
| Scenario finale con recovery rafforzato | Nativo PASS4.251s prima dell'ultimo controllo chunk; profilo finale23 varianti PASS4.573s, checker10.181s/CLI0.813s |
| Race mirato | Node14.839s/checker25.736s/CLI11.127s PASS; successivo nodo con recovery a freddo rafforzato16.945s PASS; PASS finale23: node17.714s/checker26.950s/CLI10.985s |
| Statico/piattaforma | gofmt, go vet e build macOS ARM64 PASS; controllo statico finale riportato sotto |
| Fixture canoniche | PASS6 comandi/digest,6 risultati,2 frame WAL,2 snapshot,2 manifest/max-CAS/mutazioni;18 vettori recovery e6 invalid-JSON rimangono specifiche statiche, con test eseguibili parser/recovery nella suite Go |
| Race storico snapshot completo | TIMEOUT90s conservato, non PASS; intero state space non rieseguito sotto race soltanto per eliminarlo |

Selettore race finale: `go test -race -p=1 ./internal/node ./internal/safetycheck ./cmd/quorumkv-check -run '^(TestM14ManagedFinalClosure|TestExecution.*|TestHistoryFirstCompletedUnknownAndReduction|TestHistoryUnknownMayBeRequiredByLaterRead|TestDetailedAndExecutionDiagnosticInputs|TestSavedManifestReadOnlyAndInconclusiveExit|TestInvalidCheckerInput)$' -count=1 -timeout=75s`. Copre osservazione reale managed di worker/proprietario/HTTP/persistenza/install/pubblicazione/recovery,23 varianti, negativi execution/history precedenti e compatibilità CLI; non enumera tutte le1788 immagini namespace sotto race.

I FAIL iniziali del nuovo parser erano tag JSON mancanti/binding diagnostico read-vs-get, corretti soltanto nel checker. La prima regressione completa ha fallito una nuova fixture negativa: la prima entry scelta poteva essere un NOOP interno, quindi la sostituzione non cambiava byte. La trace positiva del runtime aveva già tutte le otto proprietà PASS. Ora la fixture seleziona un comando committed e verifica la modifica effettiva; suite completa e race mirato rieseguiti con successo. Nessuna violazione di correttezza della produzione dimostrata. Risultati negativi storici e vecchio timeout conservati. Log: `/tmp/quorumkv-m14-final-{full,full-verified,recovery,race,race-verified,recovery-race,checker,vet,build}.log`; i risultati non dipendono dalla loro permanenza.

| Obbligo M14 ufficiale | Evidenza finale nel perimetro originale |
|---|---|
| NFR-001 / AC-021 / T-021 | VERIFIED:15 schedule originali limitati,3 nodi/3 proposte/0..2 fault, seed7/42/117 e crash1150/1250ms; più verifiche congiunte reali managed ghost/prefisso/install/failover/recovery. Zero violazioni osservate; nessuna prova esaustiva Raft |
| NFR-002 / AC-022 / T-022 | VERIFIED:20 storie originali, massimo12 operazioni logiche, witness, controesempio ridotto e gestione corretta prima risposta definitiva/unknown; rieseguite nella suite completa |
| NFR-004 / AC-024 / T-024 | VERIFIED: riavvio/catch-up follower e arresto leader/GET dal nuovo leader entro il limite; riesecuzione nella suite completa. I campioni precedenti112.529ms/775.080ms restano misure locali condizionate, non benchmark M15 |
| NFR-010 / AC-030 / T-030 | VERIFIED: evidenze originali bind pubblico/dimensione input/permessi effettivi e regressioni complete; nessuna nuova interfaccia diagnostica pubblica |
| NFR-011 / AC-031 / T-031 | VERIFIED: conservata la precedente interdizione esplicita della rete esterna al processo con loopback/ciclo managed completo funzionanti; nessuna dipendenza esterna aggiunta. Lo skip ordinario del test offline non sostituisce tale accettazione |
| C-03 | VERIFIED nei gate originali M07/M10/M11/M13/M14: backlog, handoff, dedup, vecchio leader e controesempi indipendenti, ora comprendendo la catena managed correlata |

Il reporting prestazioni/risorse T-025/T-026 rimane assegnato a M15 dove previsto dalla roadmap; M16 conserva presentazione/demo/inventario. Nessun nuovo obbligo di accettazione o garanzia di durabilità fisica inventato.

HEAD Git finale ancora `a25fa91e26fe78944b4869119cf5cb7116736c50`; modifiche lasciate senza commit al responsabile. Codec/v2/CURRENT, decisioni Raft, semantica recovery, policy retention/GC/fencing/trigger, protocollo wire, dipendenze, fixture canoniche, test storici e relazioni/ADR invariati. L'unica aggiunta alla pubblicazione snapshot è un callback osservativo opzionale nei punti esistenti. I66 tagli/1788 immagini/12 negativi P2/CRC-A13 fail-closed e limiti senza fallback M13 rimangono evidenze di accettazione storiche. M15 non iniziata; costo **€0**.

Controlli finali: i componenti interessati sono stati rieseguiti dopo l'ultima precisazione che distingue ack finale snapshot da ack di chunk/AppendEntries;23 varianti PASS nel test nativo e sotto race. La suite completa era già PASS; gli ultimi affinamenti del solo checker e scenario sono coperti dalle riesecuzioni mirate. gofmt, vet/build finali, CLI sull'artefatto reale (exit0), CLI M12 precedente (exit3 INCONCLUSIVE), fixture, link/parità IT/EN e whitespace verificati. HEAD invariato; nessun processo residuo del run. Nessun requisito M14 residuo nel perimetro ufficiale. **M14 COMPLETED — ACCEPTANCE VERIFIED**.
