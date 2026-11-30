# M13 Fase L — Contratto del trigger di compaction

[Indice](README.md) · [English](../en/milestone-m13-compaction-trigger.md) · [Matrice dei requisiti residui](milestone-m13-completion-gap-matrix.md)

30 novembre 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** Documento decisionale **PROPOSED**, non emendamento ACCEPTED. Contiene una proposta concreta per colmare ambiguità del contratto esistente; nessuna delle regole nuove sotto è implementata o approvata automaticamente dall'incarico L.

## Contratto trovato e classificazione

Fonte esatta: [storage-and-recovery, “Compaction e spazio”](storage-and-recovery.md#compaction-e-spazio), primo paragrafo (riga 56 della baseline `7f1a1d6`):

> Trigger a 6 MiB WAL fisico o 2 000 entry dopo ultimo snapshot, solo se lastApplied avanza; una compaction attiva, intervallo minimo 30 s.

Stesso contenuto in inglese alla stessa sezione/riga. [Pre-M13, “Pubblicazione, errori e quote”](pre-m13-review.md) riga 73 e [revisione J](pre-m13-offline-gc-review.md) tabella compatibilità riga 25 confermano i valori, non aggiungono semantica di retry/restart. MiB significa 1.048.576 byte: 6 MiB = 6.291.456 byte. L'OR fra le condizioni è esplicito; non va trasformato in AND. Non esiste un valore configurabile di soglia nello schema [v1/v2](configuration.md), e i default di un nuovo campo non sono autorizzati.

**Classificazione B — trigger descritto ma sottospecificato.** La soglia numerica non manca. Mancano invece una definizione univoca dei contatori e dei momenti di valutazione, dell'intervallo, dei ruoli ammessi e di retry/restart. Non è dimostrata un'incompatibilità inevitabile con G; non è quindi il caso C. L'autorizzazione implementativa L è condizionata a un contratto sufficientemente definito: non si sceglie autonomamente una policy per farlo apparire caso A.

| Aspetto richiesto | Già scritto / limite | Gap effettivo |
|---|---|---|
| Grandezza e soglia | WAL fisico 6 MiB **oppure** 2.000 entry dopo snapshot | WAL selezionato vs totale generazioni; entry N−base, C−base o A−base |
| Unità | Byte fisici del file WAL; entry; secondi, non MB decimali | File size/logical bytes non sono blocchi APFS allocati; precisare osservazione |
| Momento e superamento | “Trigger a”, con applied che avanza | `>=` vs `>` non formalizzato; dopo quali eventi osservare, non dedurre polling periodico |
| Stato/eliggibilità | lastApplied avanza; installazione e compaction mutuamente esclusive; riserve | Ruoli; confronto rispetto a snapshot durevole o precedente campione; rifiuti e misure incoerenti |
| Frequenza | Una compaction attiva; intervallo minimo 30 s | Dall'inizio o dalla fine, tentativi falliti inclusi?, prima operazione dopo boot? |
| Retry e coda | Nessuna regola esplicita | Auto-retry vs riarmo esplicito, coalescenza, errore prima/dopo pubblicazione |
| Snapshot/compaction | Cattura applicata, pubblicazione durevole e handoff finale già definiti | Coordinamento del nuovo trigger con G; rilevazione non equivale a successo |
| Restart | CURRENT unica autorità, nessun fallback; nessun metadato trigger persistente approvato | Ricostruzione del progresso e cooldown senza riusare clock monotono del vecchio processo |
| Risorse/configurazione | Cap originali WAL 8 MiB con 512 KiB riserva; snapshot 8 MiB; directory 32 MiB con 64 KiB riserva | Parametri ridotti soltanto test; nessuna nuova opzione prodotto, nessuna GC per ammettere lavoro |

## Registro delle otto decisioni proposte

Le righe sono decisioni **locali alla proposta L**, senza nuovi ID ADR/requisito/test. Per ciascuna il responsabile può scegliere **APPROVE**, **REVISE** o **REJECT**. L'approvazione deve nominare le righe: approvare solo i tre numeri non risolve le altre scelte. ADR-005/ADR-010, H.1/J e proposta I non sono modificati.

| Decisione / opzioni considerate | Soluzione raccomandata PROPOSED e regola precisa | Rischio residuo / verifica prima dell'adozione |
|---|---|---|
| Misura e confronto: somma WAL vecchi; WAL CURRENT; byte nuovi; entry persisted/committed/applied | Usare `B` = lunghezza fisica del solo WAL selezionato e posseduto, inclusi header/frame/hard state; `b` = base snapshot durevole CURRENT; `A` = LastApplied osservato dall'owner. Condizione `(B >= 6291456 OR A-b >= 2000) AND A>b`. Non contare WAL archiviati/staging; non applicare entry per raggiungere soglia | Un grande suffisso speculativo può mantenere B alto; A>b e rate limit impediscono ripetere la medesima storia. Provare casi con N>C>A e generazioni vecchie grandi |
| Valutazione e richiesta: polling; evento; richiesta per ogni campione | Valutare nell'owner seriale dopo aggiornamenti durevoli WAL, completion apply, install/switch completati e risveglio di cooldown già dovuto. Nessun timer periodico di compaction. Un solo intento volatile coalescente, sempre rivalidato all'ammissione; misura invalida produce errore/nessuna richiesta, mai zero inventato | Eventi possono coalescere; un solo timer cancellabile per attesa dovuta e nessuna coda illimitata. Provare duplica/evento/cooldown e zero attività a riposo |
| Ruolo e safety: solo leader; ogni ruolo; leader/follower | Nuovi tentativi solo leader o follower sano nel percorso esplicito v2; candidate, failure, shutdown, ricezione incoming con byte pendenti o slot occupato negano ammissione. I flight outgoing da immagine immutabile già pubblicata continuano secondo G, senza nuovi pin o blocchi GC. Ruolo/termine possono cambiare durante preparazione: applicare fence G ed hard state finale corrente, senza cancellare per il solo cambio ruolo un effetto storage già accettato | Non si ottiene prova di commit da persistenza locale. Provare elezione, stale epoch, ACK/match/nextIndex e cancellazione; dipende dalle prime due decisioni |
| Intervallo: start→start; fine→start; solo successi | Minimo 30.000 ms monotoni **dalla fine di ogni tentativo ammesso**, riuscito o fallito, al prossimo inizio. Al primo avvio esplicito della nuova istanza attendere 30.000 ms. Nessuna attesa reale di 30 s richiesta nei test: clock manuale | Più conservativo, possibile rifiuto proposte al cap prima del cooldown. Non derogare a riserva/cap; provare esatti confini 29.999/30.000 ms e nessuna aritmetica overflow |
| Errori e retry: retry immediato; backoff automatico; riarmo esplicito | Non ammissione per busy/cooldown/progresso insufficiente conserva al più un intento, senza un nuovo tentativo. Un tentativo ammesso fallito disarma nuove ammissioni fino a riarmo esplicito del supervisore test e cooldown scaduto. Errori storage/Close/Sync/effetto incerto seguono fail-closed esistente e richiedono stop/recovery autorevole, non semplice riarmo | Può cessare compaction dopo un errore transitorio; preferito a loop. Riarmo non sana un writer avvelenato e non cambia CURRENT; provare fault prima/dopo publication |
| Restart e identità: timestamp persistente; ripresa vecchio job; nuova istanza | Nessun formato/metadato nuovo. Leggere `b` da CURRENT validato dopo recovery; nuova incarnation e ordinali volatili, scartare intenti/job vecchi. Identità stabile `(incarnation, ordinal)` assegnata all'ammissione; registrare generation/applyEpoch osservate e aggiungere S solo dopo capture, senza cambiare identità; dopo boot applicare il cooldown sopra e rivalutare solo stato reale | Nessuna continuità del vecchio clock; non attestare successo da file snapshot/orfani. Provare pre/post rename, replay C-only, sessioni e assenza di tempesta; dipende da intervallo/retry |
| Serializzazione e successo: un contatore eventi; più job; un tentativo fino ad handoff | Riutilizzare slot/worker singoli G e registrarne gli otto stadi sotto, con primo errore. “Completato” soltanto dopo CURRENT sincronizzato, writer riaperto e core coerente. Risultato uncertain se il chiamante smette di attendere; lock/ownership restano fino alla fine reale. Una sola richiesta pendente, nessuna goroutine per evento | CURRENT può essere pubblicato prima di errore adozione; non rollback. Provare finestra generation.published→writer.active, Shutdown e join; dipende da tutte le scelte lifecycle |
| Attivazione, quote e valori test: nuovo default/config; percorso esplicito | Solo harness esplicitamente autorizzato su directory temporanee private v2, default ordinario disabilitato, nessun endpoint/CLI. Riutilizzare riserva old+new+staging+control; rifiutare prima di effetti se non entra, senza unlink. Valori ridotti byte/entry/tempo solo parametri del test etichettati e non persistiti né inclusi nello schema/hash di prodotto | Conservazione generazioni può esaurire spazio; non promettere manutenzione continua. Provare cap/residui e ordinary WAL-only invariato. Nessuna spesa/dipendenza nuova |

Il rifiuto dei valori operativi 6 MiB/2.000/30 s richiederebbe una revisione esplicita della specifica originale: non è una modifica proposta qui. Le otto righe precisano solo la semantica mancante, e rimangono tutte PROPOSED.

## Otto stadi distinti del futuro tentativo

1. **Soglia rilevata:** campione valido owner-only, non pubblicazione.
2. **Richiesta registrata:** intento coalescente, senza accesso alla mappa o file mutati.
3. **Ammessa:** ruolo/progresso/cooldown/slot/quote/riferimenti rivalidati; assegnare identità.
4. **Cattura:** drain/parking M02; S realmente applicato, `A=W=L=S<=C<=N`, term[S] e KV/sessioni stesso punto. ScheduledApplyIndex o commitIndex non sostituiscono S.
5. **Costruzione:** copia immutabile e codifica G/B, con un solo worker; owner torna a elaborare eventi durante preparazione.
6. **Pubblicazione durevole:** barriera finale seriale, hard state e suffisso S+1..N correnti, Sync/rename/CURRENT secondo B. “Snapshot scritto” non equivale a CURRENT selezionato e sincronizzato.
7. **Switch completato:** TransitionSnapshot riapre writer e G verifica base/term/voto/C/N, aggiorna core senza ripristinare mappe/cursori. Solo qui successo; nessun ack prematuro o progresso follower inventato.
8. **Cancellazione eventuale:** fuori scope; nessun collegamento automatico al planner/esecutore H.1/K.

[Capture](../../internal/snapshot/memory.go), [switch G](../../internal/raft/live_switch.go), [publisher](../../internal/snapshot/live.go), [TransitionSnapshot](../../internal/wal/snapshot_transition.go) e [InstallSnapshot](../../internal/raft/snapshot_runtime.go) sono i percorsi da riusare, non nuovi algoritmi. `Service.Options` non possiede un trigger; SwitchGenerationForTesting è richiesta esplicita, non scheduler. L non aggiunge opzioni o chiamanti.

G non trattiene un mutex Raft globale durante encoding/I/O: l'owner sospende la propria elaborazione nella barriera storage finale e il WAL serializza sotto il suo lock. Ciò non garantisce latenza arbitrariamente breve. Pending effect, apply epoch, trasferimenti, quote e shutdown restano fence esistenti da rispettare. Misure diagnostiche distaccate (`Metrics`, WALBytes atomico) non sono prova di admission né snapshot coerente.

## Prevenzione loop e compatibilità

La somma fisica di vecchie generazioni può restare sopra soglia dopo ogni successo: usarla come livello senza progresso provoca pubblicazioni ripetute inutili. La proposta usa solo il WAL autorevole, un confine durevole `b` e `A>b`; dopo successo S è il nuovo b. Senza nuovo apply non c'è nuovo tentativo anche con vecchi file o suffisso speculativo grandi. Nuovo progresso può giustificare un nuovo tentativo soltanto dopo rate limit, quota e ammissione. Un errore non aggiorna artificialmente b né diventa successo per fermare il loop; il latch error/recovery è una decisione esplicita sopra, non codice già presente.

CURRENT rimane l'unica autorità dopo crash. Il riavvio proposto riparte follower come già previsto, ripristina KV/sessioni e applica solo il suffisso committed provato una volta per nuova macchina. Termini/voti, CAS originali, nuova GET e limiti v2 non cambiano. Non si persiste il tempo monotono e non si riutilizza l'identità di un vecchio tentativo. L'intervallo di 30 s al boot è una raccomandazione nuova **da approvare**, non una garanzia esistente.

Avvio normale WAL-only, F/G espliciti, CLI, profilo v2/config_hash, fixture e formati sono invariati. Un ruolo leader non rende committed una entry solo persistita; nessuna regola quorum, matchIndex o nextIndex viene modificata. Installazione/compaction incompatibili non possono essere avviate insieme. Nessun file viene cancellato per liberare una riserva.

## Piano di verifica dopo approvazione — NOT RUN per il trigger

La tabella traduce i sedici casi richiesti in invarianti osservabili, non in semplici conteggi. Parametri piccoli solo test, clock manuale, deadline esplicite e pochi dati. Zero nuovi test implementati in L: nessuna riga sotto è presentata come PASS.

| Caso richiesto | Oracolo previsto |
|---|---|
| 1 soglia non raggiunta | B e A−b sotto limite: nessun intento/ticket/pubblicazione; byte e CURRENT invariati |
| 2 soglia raggiunta | Uguaglianza byte oppure entry con A>b: un intento; successo solo allo stadio7 |
| 3 soglia superata | OR, non AND; cap e protected set non aggirati |
| 4 misura invalida | B impossibile, A<b, campione/generazione incoerenti: rifiuto e primo campo divergente |
| 5 stato non eleggibile | Candidate/failure/install/shutdown o nessun prefisso: nessuna admission |
| 6 tentativo attivo | Secondo tentativo negato, slot/worker unici, nessun secondo CURRENT |
| 7 evento duplicato | Stessa storia e stesso intento non generano un'altra pubblicazione |
| 8 nuovo progresso | A avanza oltre b: rivalutazione lecita solo dopo cooldown e ammissione |
| 9 nessun progresso | Vecchi WAL/suffisso grande sopra soglia ma A=b: nessun loop o timer periodico |
| 10 successo | Recovery CURRENT, hard state/suffisso/sessioni esatti, checkpoint di completamento RAM aggiornato solo allo stadio7; la base durevole segue CURRENT allo stadio6 |
| 11 fallimento | Distinguere old CURRENT, new CURRENT incerto e writer fail-closed; niente successo sintetico |
| 12 retry | Latch, riarmo esplicito e cooldown, nuova identità; mai riprendere writer avvelenato |
| 13 shutdown | Niente nuova admission, worker e I/O accettati joined prima rilascio LOCK |
| 14 restart | CURRENT autorevole, nuova incarnation, nessun vecchio intento/timestamp o storm |
| 15 confine snapshot | A=W=L=S<=C<=N, term[S], raw suffix e sessioni coerenti; speculative non applicate |
| 16 backpressure | Al più un intento/worker/timer dovuto; cap/riserve invariati e rifiuto misurabile |

Fault richiesti prima di chiudere la futura fase implementativa: soglia ma non ammessa; duplicato; capture fallita; snapshot/WAL write fallita; Sync; manifest; CURRENT; switch; Shutdown durante preparazione; ProcessCrash prima e dopo pubblicazione; elezione durante tentativo. Salvare primo errore/campo, stadio, identità, CURRENT osservato e recovery; non reinterpretare unknown come fallimento definitivo. Riusare cutpoint G/B e clock M02/M05. Il simulatore M12 non supporta snapshot/namespace: futura estensione test M13 deve dichiarare ProcessCrash/SystemCrashModel e le sopravvivenze, senza promettere durabilità contro crash OS o alimentazione reali.

Dopo i test isolati, scenari distribuiti **PLANNED / NOT RUN**:

- **A — soglia:** tre nodi nella futura modalità esplicita, poche operazioni con parametri test, osservare stadi1/3/6/7, suffisso e restart autorevole; nessun delete.
- **B — scritture concorrenti:** PUT/DELETE/GET/CAS mentre G prepara; successi, indici e risultati originali preservati dopo recovery, no doppio apply.
- **C — failover:** barriera finita durante preparazione, nuova elezione reale, hard state finale e suffisso conservati, ACK correlati; nessuna forzatura di commit.
- **D — follower arretrato:** fixture sintetica prevista all'origine, AppendEntries/InstallSnapshot e immagine/sessioni/indici finali; nessuna cancellazione WAL per creare ritardo.

Limiti proposti per questi test: massimo tre nodi, poche generazioni e dataset minimi, unit <=10 s, integration <=30 s, un figlio posseduto alla volta con deadline <=8 s, nessun cluster residuo; soglie temporali con clock virtuale. Nessun benchmark o scrittura di 6 MiB reale per dimostrare la rilevazione.

## Verifiche eseguite in L

Ambiente osservato: Go 1.27.4 darwin/arm64, macOS 27.2.1; hardware M5/32 GB dichiarato dal responsabile. Impostazioni locali: `GOCACHE=/tmp/quorumkv-go-cache GOMAXPROCS=2 GOPROXY=off GOSUMDB=off`, package seriali. Nessuna dipendenza scaricata.

| Verifica realmente eseguita | Esito L |
|---|---|
| `git status --short`, `git log -4 --oneline`, controllo file tracciati | PASS: baseline pulita `7f1a1d6`, nessun commit L |
| `gofmt -l` su tutti i Go tracciati | PASS: nessun file da formattare, nessun Go modificato |
| `go vet -p=1 ./...` | PASS |
| `GOOS=darwin GOARCH=arm64 go build -p=1 ./...` | PASS |
| `go test -p=1 ./... -count=1 -timeout=180s` | PASS: 18 package testati e due senza test; M01–M12/M13 A–K, H.1/K inclusi. node 31.039 s, snapshot 30.651 s, raft 1.952 s |
| `go test -race -p=1 ./internal/snapshot ./internal/raft ./internal/node -run '^TestLiveSwitch\|^TestCapturedLive\|^TestCapture\|^TestRuntimeInstall\|^TestOfflineGate2\|^TestGCIsolated(H1Matrix\|QuotaVariants)$' -count=1 -timeout=120s` | PASS: snapshot 33.782 s, raft 2.514 s, node 8.515 s; nessuna data race segnalata |
| `python3 docs/fixtures/verify_canonical_v1.py` | PASS: sei comandi/digest, sei risultati, due frame WAL, due snapshot, due manifest, CAS massimo e mutazioni selezionate. Le 18 aspettative recovery/sei JSON invalidi sono specifiche, non test implementativi; questi ultimi sono verificati separatamente dalla suite Go |
| `go list -m all` | PASS: solo il modulo del progetto, nessuna dipendenza nuova |
| Link/anchor, coppie IT/EN, ID, tabelle e revisione semantica | PASS: quattro documenti nuovi paralleli, nessun link locale pendente; numeri/stati/decisioni equivalenti. Controllo meccanico non è traduzione certificata esterna |
| `git diff --check`; confronto codice, moduli, fixture e ADR con HEAD | PASS: solo documentazione L/indici, ADR-005/ADR-010 e H.1/J/I byte-identici alla baseline |

Log locali: `/tmp/quorumkv-l-regression.log`, `/tmp/quorumkv-l-race.log`, `/tmp/quorumkv-l-vet.log`, `/tmp/quorumkv-l-build.log`. Nuovi file: le due coppie completion-gap-matrix e compaction-trigger; aggiornati soltanto gli indici README e la nota append-only roadmap nelle due lingue. Nessun test nuovo scritto, nessuna prova di carico e nessuna misura RSS/CPU eseguita. Problemi trovati: lacune semantiche del trigger e modello snapshot/namespace M12 assente; corretti solo tracciabilità e distinzione fra evidenza e proposta, non comportamento software.

Le regressioni esistenti verificano baseline M01–M13 A–K, non un trigger nuovo. Test trigger, sedici casi, nuovi fault/restart del trigger e scenari A–D: **NOT RUN / NOT IMPLEMENTED**, perché richiedono approvazione. Non è dichiarata una misura risorse o una nuova prova GC runtime.

## Gate, costi e decisione finale

Il [registro residui](milestone-m13-completion-gap-matrix.md) mantiene C-01/OQ-05 confermato, C-02/OQ-01 e C-03 CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN/PARTIAL. Publication, switch, recovery, install e GC offline hanno prove distinte; nessun criterio viene ristretto per chiudere M13. Il sottoinsieme RAM/CPU/report completo AC-026 rimane M15; spazio/picco e quote ciclo sono ancora M13. Avvio operativo richiede incarico e gate propri, non una nuova CLI introdotta qui.

Nessun codice modificato, componente implementato o attivazione nuova. Nessuna nuova cancellazione, GC runtime, endpoint, flag, default, migrazione, dipendenza o M14. Budget aggiuntivo **0 €**: MacBook M5/32 GB dichiarato, macOS ARM64, solo strumenti locali già disponibili; nessun cloud, API a pagamento, GPU, VM/Docker obbligatorio o benchmark intensivo. I test esistenti terminano le proprie risorse; non sono utilizzate directory reali del progetto come dati.

**Fase L: AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED. M13: PARTIALLY COMPLETED.** Per proseguire serve la disposizione del responsabile sulle otto righe PROPOSED, poi un'autorizzazione all'implementazione del contratto risultante. Non si richiede un commit iniziale: la baseline Git esiste già. Nessun commit Git effettuato da L. La consegna termina con questi documenti, senza iniziare implementazione o M14.
