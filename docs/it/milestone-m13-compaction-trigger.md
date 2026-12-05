# M13 Fase L — Contratto del trigger di compaction

[Indice](README.md) · [English](../en/milestone-m13-compaction-trigger.md) · [Matrice dei requisiti residui](milestone-m13-completion-gap-matrix.md)

**Ratifica L.3 — 1 dicembre 2026: ACCEPTED.** Il responsabile approva individualmente tutte le otto decisioni, N/P/W/R/D/X, le 24 transizioni, timer/pending, Evaluate/Rearm, categorie A–H e V01–V24 esattamente nel perimetro L.2 verificato contro questa baseline. Le diciture PROPOSED/PENDING APPROVAL sotto conservano la storia L/L.2 e sono superate solo nello stato della presente ratifica. Approvazione design distinta dagli esiti: implementazione e verifiche successive sono nella [relazione L.3](milestone-m13-compaction-trigger-implementation.md). H.1/J ACCEPTED e I PROPOSED invariati.

**Revisione L.2 — 1 dicembre 2026: TRIGGER PROPOSAL READY FOR HUMAN APPROVAL.** Le otto decisioni restano PROPOSED / PENDING APPROVAL. Il testo e le verifiche della Fase L sotto sono conservati come baseline storica; la sezione finale L.2 completa le regole di scheduling, senza implementazione.

30 novembre 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** Documento decisionale **PROPOSED**, non emendamento ACCEPTED. Contiene una proposta concreta per colmare ambiguità del contratto esistente; nessuna delle regole nuove sotto è implementata o approvata automaticamente dall'incarico L.

## Contratto trovato e classificazione

Fonte esatta: [storage-and-recovery, “Compaction e spazio”](storage-and-recovery.md#compaction-e-spazio), primo paragrafo (riga 56 della baseline `7f1a1d6`):

> Trigger a 6 MiB WAL fisico o 2 000 entry dopo ultimo snapshot, solo se lastApplied avanza; una compaction attiva, intervallo minimo 30 s.

Stesso contenuto in inglese alla stessa sezione/riga. [Pre-M13, “Pubblicazione, errori e quote”](pre-m13-review.md) riga 73 e [revisione J](pre-m13-offline-gc-review.md) tabella compatibilità riga 25 confermano i valori, non aggiungono semantica di retry/restart. MiB significa 1.048.576 byte: 6 MiB = 6.291.456 byte. L'OR fra le condizioni è esplicito; non va trasformato in AND. Non esiste un valore configurabile di soglia nello schema [v1/v2](configuration.md), e i default di un nuovo campo non sono autorizzati.

**Classificazione alla consegna L: B — trigger descritto ma sottospecificato.** La soglia numerica non manca. Mancano invece una definizione univoca dei contatori e dei momenti di valutazione, dell'intervallo, dei ruoli ammessi e di retry/restart. Non è dimostrata un'incompatibilità inevitabile con G; non è quindi il caso C. L'autorizzazione implementativa L è condizionata a un contratto sufficientemente definito: non si sceglie autonomamente una policy per farlo apparire caso A.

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
| Valutazione e richiesta: polling; evento; richiesta per ogni campione | Valutare nell'owner seriale dopo aggiornamenti durevoli WAL, completion apply, install/switch completati e risveglio di cooldown già dovuto. Nessun timer periodico di compaction. Un solo intento volatile coalescente, sempre rivalidato all'ammissione; misura invalida produce errore/nessuna richiesta, mai zero inventato  **L.2 PROPOSED:** applicare stati, eventi chiusi, Eval e token timer della revisione finale; nessun retry implicito.| Eventi possono coalescere; un solo timer cancellabile per attesa dovuta e nessuna coda illimitata. Provare duplica/evento/cooldown e zero attività a riposo |
| Ruolo e safety: solo leader; ogni ruolo; leader/follower | Nuovi tentativi solo leader o follower sano nel percorso esplicito v2; candidate, failure, shutdown, ricezione incoming con byte pendenti o slot occupato negano ammissione. I flight outgoing da immagine immutabile già pubblicata continuano secondo G, senza nuovi pin o blocchi GC. Ruolo/termine possono cambiare durante preparazione: applicare fence G ed hard state finale corrente, senza cancellare per il solo cambio ruolo un effetto storage già accettato | Non si ottiene prova di commit da persistenza locale. Provare elezione, stale epoch, ACK/match/nextIndex e cancellazione; dipende dalle prime due decisioni |
| Intervallo: start→start; fine→start; solo successi | Minimo 30.000 ms monotoni **dalla fine di ogni tentativo ammesso**, riuscito o fallito, al prossimo inizio. Al primo avvio esplicito della nuova istanza attendere 30.000 ms. Nessuna attesa reale di 30 s richiesta nei test: clock manuale | Più conservativo, possibile rifiuto proposte al cap prima del cooldown. Non derogare a riserva/cap; provare esatti confini 29.999/30.000 ms e nessuna aritmetica overflow |
| Errori e retry: retry immediato; backoff automatico; riarmo esplicito | Non ammissione per busy/cooldown/progresso insufficiente conserva al più un intento, senza un nuovo tentativo. Un tentativo ammesso fallito disarma nuove ammissioni fino a riarmo esplicito del supervisore test e cooldown scaduto. Errori storage/Close/Sync/effetto incerto seguono fail-closed esistente e richiedono stop/recovery autorevole, non semplice riarmo  **L.2 PROPOSED:** applicare categorie A–H e distinguere Evaluate da Rearm con token; quota in P, errori D/X secondo la revisione finale.| Può cessare compaction dopo un errore transitorio; preferito a loop. Riarmo non sana un writer avvelenato e non cambia CURRENT; provare fault prima/dopo publication |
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

## Revisione L.2 — 1 dicembre 2026: contratto volatile completo PROPOSED

**TRIGGER PROPOSAL READY FOR HUMAN APPROVAL. Tutte le otto decisioni restano PROPOSED / PENDING APPROVAL.** Questa sezione risolve i due gap L.1 e prevale sulle precedenti descrizioni incomplete di scheduling/retry, non sui contratti ACCEPTED. La revisione L.1 è nella conversazione, non in un documento autonomo trovato nel repository. Baseline L.2: HEAD `abd3dcf`, working tree inizialmente pulito. Nessuna approvazione implicita, implementazione, test eseguibile o attivazione deriva da L.2.

### Stato, dati volatili e ordine degli eventi

Sei stati di controllo; una sola rappresentazione dell'intento, nessuna lista di job:

| Stato | Significato | Intento / tentativo / timer |
|---|---|---|
| N — Nessun intento | Scheduler sano senza lavoro richiesto valido | Pending assente; nessun tentativo o timer |
| P — Intento pendente | Soglia vera, almeno un ostacolo diverso dal solo cooldown | Un pending; nessun timer o nuovo tentativo |
| W — Attesa cooldown | Soglia vera, tutte le altre guardie soddisfatte, scadenza futura | Un pending e un timer monouso; nessun tentativo |
| R — Tentativo attivo | Slot G posseduto fino al terminale effettivo | Un tentativo; al più un pending per rivalutare dopo; nessun timer |
| D — Disarmato | Errore ammesso non fatale o validazione pre-ammissione non affidabile | Nessun pending/timer/nuova admission; causa e versione del blocco |
| X — Shutdown/non utilizzabile | Stop richiesto, errore fatale, storage incerto o writer avvelenato | Pending/timer annullati; eventuale tentativo precedente resta posseduto fino al join |

Il pending è un bit con base osservata `(incarnation, generation, applyEpoch, b)` e motivo finito del rifiuto, non una copia di ogni evento. `A`, dimensione B, ruolo e quote vengono riletti dall'owner a ogni valutazione: non autorizza il vecchio campione. Eventi duplicati si coalescono senza allocare richieste/worker. L'identità `(incarnation, attemptOrdinal)` nasce soltanto all'ammissione; `S` viene aggiunto al record dopo capture. La versione di disarmo è un contatore volatile distinto, incrementato entrando in D.

Identità wakeup distinta: `(incarnation, wakeSerial, deadline, basis)`. Ogni annullamento/invalidation cambia il token; nessun ordinal/token viene riusato. Calcoli monotoni e contatori sono controllati: regressione del clock o overflow rifiutano admission e rendono X, senza wrap, reset silenzioso o timestamp persistente. I limiti dei contatori non sono nuove soglie di compaction.

Un solo owner elabora eventi in un ordine totale, con sequenza volatile di ricezione. Eventi concorrenti sono valutati in quell'ordine osservato, salvabile nel futuro test; non si presume uno scheduling OS identico. Nessuna callback rientrante. Solo BootReady/Restart cambia incarnation: vecchi wakeup, riarmi, risultati e notifiche sono ignorati prima di ogni guardia. Notifiche di uno stato già sostituito non applicano il proprio payload vecchio; si scartano o si campiona lo stato attuale dell'owner. Nessuna mutazione Raft viene fatta da un timer. Un duplicato è la riconsegna del medesimo evento già consumato (seriale della sorgente), non una nuova Evaluate con payload uguale. Conservare solo i watermark dei tipi di sorgente finiti, non una lista di eventi. Ogni nuova Evaluate, anche con argomenti identici, ricampiona anche now; un duplicato già consumato resta ignorato e non sposta deadline.

### Valutazione unica e punto di ammissione

Eventi pertinenti, elenco chiuso: BootReady dopo recovery; effettivo aggiornamento durevole WAL/hard state/commit; completion apply (incluse read/noop); cambiamento di ruolo o eleggibilità (inizio/fine/abort/expiry ricezione, busy/persistenza pendente risolti); install/switch effettivamente completati; terminale effettivo di tentativo; wakeup valido; Evaluate esplicito del supervisore; Rearm valido. Heartbeat immutato, tick periodico, lettura status/metriche e presunta variazione dello spazio esterno non sono eventi trigger. Un evento non previsto è ignorato e non genera retry.

Per ogni evento ammesso a valutazione, ordine deterministico:

1. X rifiuta; D rifiuta salvo Rearm valido. Controllare identità, salute owner e coerenza del campione; una violazione attuale è E della classificazione sotto. Nessun dato invalido viene sostituito con zero.
2. Verificare `(B >= 6291456 OR A-b >= 2000) AND A>b`, con `b<=A<=L<=C<=N`. Falso invalida pending e timer: N, oppure R senza pending se un tentativo è già attivo. Progresso insufficiente non lascia un intento obsoleto.
3. Se R, coalescere al più un pending, senza altro slot o timer. Il pending non duplica il tentativo e sarà rivalutato sul nuovo b al terminale.
4. Fuori R, controllare le guardie non temporali nello stesso ordine: ruolo/lifecycle; assenza ricezione incoming e busy/transizione incompatibili; slot G disponibile con owner noto; inventario/riferimenti e prova di quota/riserva. Ostacolo temporaneo o quota insufficiente: P senza timer, causa osservabile. Un campione incoerente non è una normale mancanza di quota. Le verifiche quota sono readonly e non prenotano blocchi APFS.
5. Solo se tutte le guardie precedenti passano: se `now < notBefore`, W con un timer alla scadenza esatta; altrimenti consumare pending e cancellare il token timer, acquisire atomicamente slot/reserva contabile e assegnare ID: R. La rivalidazione/acquisizione è serializzata con gli altri utenti G e con l'admission storage esistente; una guardia cambiata prima del punto atomico produce soltanto rifiuto pre-ammissione. Nessuna cattura o costruzione persistente prima di questo punto.

Le richieste manuali di compaction nel futuro harness con trigger attivo condividono la stessa admission/slot e le notifiche terminali, senza bypass. G/F ordinari fuori da questa modalità non cambiano. Un conflitto di slot deve avere un tentativo posseduto noto; uno slot dall'owner non verificabile è incoerenza E, non una giustificazione per aspettare indefinitamente.

Nessun lock Raft globale viene mantenuto attraverso encoding/I/O. Il controllo decisionale dell'owner non sostituisce le barriere G/B/M02, né la reale quota finale; ENOSPC dopo admission è errore del tentativo, non retroattivamente categoria D pre-ammissione.

### Timer, boot, pending e riarmo

`notBefore = bootReadyTime + 30000 ms` nella nuova incarnation. Dopo ogni terminale effettivo di tentativo ammesso, riuscito o fallito, diventa `terminalTime + 30000 ms`. Non cambia per rifiuto pre-ammissione, Evaluate, Rearm, evento duplicato o cancel del waiter. Fine effettiva significa worker/I/O G terminati e slot rilasciabile con esito noto al proprietario; non significa che il chiamante abbia smesso di attendere. X può trattenere ownership se una syscall non termina: nessun timeout finge un join riuscito.

BootReady esegue sempre una prima valutazione coerente, anche senza nuovi eventi dopo replay. Se soglia vera e solo cooldown ostacola, crea W; il timer garantirà una rivalutazione alla scadenza senza altri eventi. Se soglia falsa, N senza timer; se altro ostacolo, P senza timer e via di rivalutazione documentata. Non si introduce un timer di startup periodico.

Un timer esiste **solo in W** per scadenza strettamente futura e pending valido. Ripetere una valutazione con identico token/base/scadenza mantiene quel timer, non lo resetta. Un nuovo ostacolo, base cambiata o stato N/R/D/X lo annulla. Un wakeup è utilizzabile solo se incarnation/token/base/scadenza coincidono e stato=W. Prima della scadenza non ammette nulla e lascia l'attesa originale; un wakeup valido dovuto consuma il timer e rivaluta una volta. Se trova ineleggibilità/quota insufficiente entra P senza riarmo; se falso entra N; se eleggibile ammette R. Non si programma mai un timer su scadenza già passata. Un wakeup in R è obsoleto per costruzione e non avvia né termina lavoro.

Cambio generation/applyEpoch/base invalida pending e token, poi rivaluta dalla nuova autorità effettiva; non usa solo la presenza di file. Uno switch può quindi rendere falsa la soglia e portare N. G/F restano mutuamente esclusivi per ricezione/installazione entrante; outgoing immutabili seguono G. Un'installazione non può sostituire la macchina mentre R esegue G; richieste incompatibili ricevono il rifiuto G esistente. Il cambio di ruolo durante R non revoca la cattura committed: finalizzazione e relativi errori sono dell'owner G.

**Evaluate(incarnation)** è solo una rivalutazione esplicita, senza effetti persistenti, senza reset del cooldown e senza rimozione di D/X. Serve anche dopo variazioni esterne della quota, per cui non si presume una notifica runtime affidabile. Eventi pertinenti già elencati possono rivalutare P, ma devono rifare la misura reale: la notifica non certifica spazio disponibile. Se nulla cambia e nessun evento/supervisore interviene, P può restare pendente senza consumare CPU o promettere progresso.

**Rearm(incarnation, disarmVersion)** opera solo in D, dopo verifica esplicita del supervisore che owner/storage sono sani, nessun effetto incerto o handle mutante residuo e campione coerente. Rimuove quel solo latch, invalida vecchio pending e fa una nuova valutazione; non azzera notBefore. Token vecchio/duplicato, stato N/P/W/R o X: rifiuto senza rivalutazione e senza azioni. Per insufficienza quota in P si usa Evaluate, non Rearm. Dopo writer avvelenato/fatalità/incertezza in X serve stop/join e recovery autorevole in una nuova incarnation, mai una riapertura tramite Rearm.

Dopo fallimento ammesso si può ritentare la stessa storia non ancora pubblicata, ma soltanto con Rearm e cooldown: il progresso richiesto è rispetto a b autorevole, non un incremento artificiale dopo ogni fallimento. Dopo successo senza nuovo apply `A=b` e non si ricrea pending. Non si vieta il retry esplicito già proposto in decisione 5 e non si promettono retry automatici.

### Classificazione A–H dei rifiuti e degli esiti

Le lettere sono categorie locali della revisione, non nuovi outcome HTTP/client. Esiti e motivi sono osservazioni del futuro harness: completed/not_admitted/unknown dei client rimangono invariati. Ogni rifiuto conserva il primo motivo della valutazione, non cancella entry committed e non pubblica dati.

| Categoria | Esito osservabile / intento | Slot / cooldown | Rivalutazione e supervisore | Azioni vietate | Test futuro |
|---|---|---|---|---|---|
| A cooldown | DeferredCooldown; pending in W se unico ostacolo, altrimenti P | Nessun nuovo slot; deadline invariata | Un wakeup futuro solo W; evento pertinente o Evaluate | Anticipare 30 s o reset a ogni evento | V04–V06,V23 |
| B slot occupato | DeferredBusy; R con al più un pending riferito a slot posseduto noto | Nessun secondo slot; deadline solo al terminale reale | Evento owner AttemptTerminal; Evaluate non duplica | Ammettere secondo worker o liberare slot al timeout waiter | V08,V22 |
| C ineleggibile temporaneo | DeferredIneligible; P, oppure R con aggiornamento guardie senza revoca | Nessun nuovo slot; timer annullato; deadline invariata | EligibilityChanged o Evaluate; nessun polling | Avviare da candidate o durante install incompatibile | V06,V10,V11 |
| D quota/riserva | RefusedQuota prima di effetti; pending in P, non latch errore | Nessun nuovo slot né cooldown; timer assente | Evento pertinente che ripete davvero il controllo oppure Evaluate; supervisore necessario se cambia solo spazio esterno | GC, unlink, presumere spazio o usare Rearm come bypass | V12,V13 |
| E misura/inventario | RefusedValidation; D(validation), pending invalidato; se integrità autorità/writer compromessa o non attestabile, X | Nessun nuovo slot; timer annullato; deadline invariata | D: validazione supervisore e Rearm sul token; X: stop/recovery | Usare zero/default, correggere file o dichiarare quota normale | V14,V17 |
| F tentativo fallito | AttemptFailed solo dopo terminale reale; D(failed), o X se G/storage dichiara fatalità | Slot trattenuto fino al terminale; poi cooldown da terminalTime; pending invalidato | D: Rearm esplicito più cooldown; X: recovery | Retry automatico, falso successo, confondere rifiuto con failure ammessa | V15,V17 |
| G storage incerto | StorageUncertain; X, pending annullato; esito dell'effetto resta incerto | Slot/ownership fino al termine effettivo; niente riapertura; nessuna nuova admission | Supervisore stop/join/recovery CURRENT, nuova incarnation | Rollback a B, retry automatico, conversione a fallimento certo | V16,V20 |
| H waiter cancellato | Prima della sua admission, richiesta esplicita non ancora elaborata cancellabile; dopo admission esito del waiter unknown, scheduler invariato | Nessun rilascio/terminale/cooldown per la sola cancellazione | Owner emette poi il vero AttemptTerminal; supervisore può osservarlo | Inferire rollback, rimuovere lavoro accettato o dichiarare fine | V18,V22 |

Se il medesimo context cancella anche la preparazione G, la cancellazione può produrre successivamente F/G secondo l'esito reale; non è H da sola a farlo. Un intento automatico già esistente non appartiene al waiter e non viene eliminato perché questi annulla una richiesta esplicita. Un evento non ammesso per identità obsoleta non è E: viene ignorato senza modificare stato.

### Tabella completa delle transizioni L.2

V01–V24 sono etichette locali per **test futuri NOT RUN / NOT IMPLEMENTED**, non identificatori T ufficiali. `Eval` significa applicare l'ordine completo sopra: univocamente X/D se invalido, N se falso, R se ammesso, W se solo tempo, P se altro ostacolo. Le condizioni della stessa riga sono partizioni, non una scelta discrezionale. In tutte le righe senza admission le azioni persistenti della colonna non comprendono normale lavoro Raft indipendente: il trigger non lo modifica.

| Stato precedente | Evento | Condizioni e guardie | Stato successivo | Intento | Timer | Ammesso? | Risultato osservabile | Azioni persistenti consentite dal trigger | Test |
|---|---|---|---|---|---|---|---|---|---|
| Nuova istanza | BootReady/bootstrap o recovery | Autorità validata; now=boot; deadline=boot+30000 | Eval: N/P/W; X/D se invalidità | Creato solo se soglia vera | Solo W alla scadenza iniziale | No: cooldown futuro | InitialEvaluation | Nessuna | V01 |
| N/P/W | Valutazione | Campione valido, soglia falsa | N | Invalidato | Annullato | No | BelowThreshold | Nessuna | V02 |
| N/P/W | Evento pertinente/Evaluate | Soglia vera, tutte guardie valide, now>=deadline | R | Consumato atomicamente | Annullato/token invalidato | Sì | AttemptAdmitted con ID | Solo G/B esistenti dopo admission; no delete | V03 |
| N/P/W | Evento pertinente | Soglia vera; solo now<deadline ostacola | W | Creato/coalesciuto | Creato o mantenuto, mai reset | No | DeferredCooldown | Nessuna | V04 |
| W | Wake valido dovuto | Soglia vera; eleggibile e quota valida | R | Consumato | Consumato/invalidato | Sì | AttemptAdmitted | G/B, no delete | V05 |
| W | Wake valido dovuto | Soglia falsa oppure altro ostacolo | N se falsa; P se ostacolo; D/X se campione invalido | Invalidato in N/D/X; conservato in P | Consumato, nessun riarmo | No | BelowThreshold/Deferred/Refused | Nessuna | V06 |
| N/P/W/R | Evento duplicato | Medesimo seriale sorgente già consumato; una nuova Evaluate non è questo caso | Invariato | Coalesciuto/non duplicato | Mantenuto W, assente R; mai reset | No | Coalesced/StaleIgnored | Nessuna nuova azione | V07 |
| R | WAL/apply/Evaluate con soglia vera | Slot posseduto; identità corrente | R | Al più uno, da rivalutare | Nessuno | No secondo | DeferredBusy | Solo tentativo già accettato | V08 |
| R | AttemptTerminal successo | ID attivo; CURRENT Sync, writer/core verificati e lavoro terminato | Eval dopo deadline=end+30000: N/P/W | Consumato vecchio; nuovo solo da campione corrente | Annulla vecchi; solo nuovo W | No nello stesso evento | AttemptCompleted con base reale | Nessuna nuova; G terminato | V09 |
| N/P/W | InstallSnapshot/basis change completato o incoming busy cambiato | Transizione effettiva owner; no G concorrente | Eval sul nuovo stato | Vecchio invalidato; eventualmente nuovo | Vecchio invalidato; W solo se unico ostacolo | Solo se Eval consente | BasisChanged/Deferred | Nessuna install avviata dal trigger; eventuale G solo dopo admission | V10 |
| N/P/W/R | Ruolo/termine cambiati | Evento owner; invarianti G | Eval fuori R; R preservato se attivo | Rivalutato/coalesciuto; capture attiva resta dell'owner | W solo fuori R, altrimenti annullato | Solo se non R e tutte guardie | EligibilityChanged | Nessun voto/commit dal trigger; G già ammesso può terminare | V11 |
| N/P/W | Verifica quota | Soglia vera, quota o riserva insufficiente | P | Conservato, reason=quota | Annullato | No | RefusedQuota | Nessuna | V12 |
| P(quota) | Evaluate o evento pertinente | Rileggere quota; nessuna fiducia nel payload “disponibile” | Eval: P se ancora insufficiente, W/R se valida, N se falso, D/X se invalido | Secondo Eval | Solo futuro W | Solo Eval consente | RefusedQuota/Deferred/Admitted | Solo G se ammesso | V13 |
| N/P/W | Preflight invalido | Misura incoerente; oppure autorità/writer compromessi o non attestabili | D(validation); X per fatalità | Invalidato | Annullato | No | RefusedValidation | Nessuna repair/rebootstrap | V14 |
| R | AttemptTerminal fallito | ID attivo, worker/I/O terminati | D; X se owner/storage fatale | Invalidato | Annullato; deadline=end+30000 | No nuovo | AttemptFailed | Nessuna nuova; conservare effetti/residui | V15 |
| Qualsiasi, anche R | Writer avvelenato/storage incerto/failure fatale | Prova owner corrente | X | Annullato | Annullato | No | RecoveryRequired/StorageUncertain | Solo conclusione sicura lavoro già accettato; no retry/rollback | V16 |
| D / altri | Rearm(i,versione) | In D token esatto e owner validato sano; altrimenti rifiuto | D→Eval se valido; altri invariati | Vecchio invalidato, nuovo solo Eval | Mai reset deadline; W se ancora futura | Solo Eval consente | Rearmed oppure RearmRejected | Nessuna riparazione; G solo se ammesso | V17 |
| Qualsiasi | Cancel waiter | Ordine owner determina prima/dopo admission della sua richiesta | Stato scheduler invariato salvo vero terminale G successivo | Intento automatico conservato | Invariato | Non per cancel | CallerNotAdmitted oppure unknown; terminale owner separato | Nessuna nuova; lavoro già accettato resta posseduto | V18 |
| N/P/W/R/D | Shutdown | Stop admission atomico; eventuale R da drenare | X, poi stopped dopo join | Annullato | Annullato/token invalidato | No | Stopping/Stopped o recovery required | Solo I/O già accettato secondo G, nessun cleanup | V19 |
| X/stopped | Restart esplicito | Vecchia istanza joined; recovery CURRENT valido | Nuova incarnation e BootReady; rifiuto startup se invalido | Vecchi job scartati | Vecchi token scartati; nuova deadline boot | No prima nuova deadline | RecoveryReady oppure StartupRefused | Solo recovery già autorizzato; nessun job ripreso | V20 |
| Qualsiasi | Vecchia incarnation/wake token/basis/terminale ID | Identità non corrente o wake in stato diverso da W | Invariato | Invariato | Nessun timer nuovo | No | StaleIgnored | Nessuna | V21 |
| R | Completion e nuovo evento concorrenti | Ordine totale owner; terminale con ID esatto una volta | Prima R con pending, poi Eval; oppure prima Eval e poi Eval del nuovo evento | Sempre <=1; fresco rispetto a nuovo b | Nessuno R; uno al più dopo | Mai due; nessuna admission prima cooldown terminale | Traccia ordinata, risultato terminale unico | Solo G già accettato, nessun doppio effetto | V22 |
| W iniziale | Scadenza senza nuovi eventi | Token dovuto valido, guardie campionate di nuovo | R/N/P/D/X secondo Eval | Consumato/invalidato/conservato secondo stato | Consumato una volta | Solo se valido/eleggibile | Esito singola rivalutazione | Solo eventuale G ammesso | V23 |
| Dopo successo / N | Valutazione senza nuovo LastApplied | A=b anche con vecchi WAL grandi | N | Nessuno | Nessuno | No | NoNewAppliedProgress | Nessuna | V24 |

Eccezioni ordinate che rendono la tabella totale: X assorbe tutto salvo drain/risultato effettivo e restart esplicito dopo join; D assorbe valutazioni/ruoli/misure senza Rearm, salvo shutdown/fatalità; R non ammette nuovi tentativi. Una soglia divenuta falsa durante R elimina soltanto il pending, non il tentativo. Un wakeup anticipato non consuma l'attesa valida né ammette; uno obsoleto è V21. Un terminale duplicato non aggiorna deadline due volte. Un evento sconosciuto è ignorato, non “retry quando opportuno”.

### Registro di revisione delle otto decisioni

La raccomandazione originale completa di ogni decisione resta nel registro L iniziale, prima dell'aggiunta esplicitamente marcata L.2. I frammenti qui citati sono letterali e identificano il testo originale; nessuna soglia/alternativa originale viene rimossa. Tutte le integrazioni, anche quelle ai punti 4/6/7, sono PROPOSED / PENDING APPROVAL.

| Decisione | Testo originale identificativo | Integrazione e motivazione | Implicazioni / rischio e test | Dipendenze | Stato |
|---|---|---|---|---|---|
| 1 Misura e confronto | “Usare `B` = lunghezza fisica del solo WAL selezionato e posseduto” | Formula invariata; pending invalidato quando A=b; old WAL non misurati | Nessun tentativo per stessa storia pubblicata; V02,V03,V24; casi L1–L4,L8,L9,L15 | 6,7,8 | PROPOSED / PENDING APPROVAL |
| 2 Valutazione e richiesta | “Un solo intento volatile coalescente, sempre rivalidato all'ammissione” | Elenco eventi chiuso, Eval ordinato, N/P/W/R/D/X e timer monouso: risolve gap 1 | Pending limitato e token stantii scartati; nessuna notifica spazio presunta; V01–V14,V21–V24 | 1,3–8 | PROPOSED / PENDING APPROVAL |
| 3 Ruolo e safety | “Nuovi tentativi solo leader o follower sano nel percorso esplicito v2” | Guardie invariate; esplicitato evento EligibilityChanged e rifiuto incoming durante R | Nuova elezione non revoca committed; V06,V10,V11; test G/F di safety da riusare | 1,2,7 | PROPOSED / PENDING APPROVAL |
| 4 Intervallo | “dalla fine di ogni tentativo ammesso” | Fine reale owner, BootReady e token; pre-rifiuti/Rearm non spostano notBefore | Rischio cap durante attesa invariato; V04–V06,V09,V15,V17,V23 | 2,5,6,7 | PROPOSED / PENDING APPROVAL |
| 5 Errori e retry | “Un tentativo ammesso fallito disarma nuove ammissioni fino a riarmo esplicito del supervisore test e cooldown scaduto” | Classificazione A–H; Evaluate distinto da Rearm con token; quota→P, validation→D/X, failure→D/X, uncertain→X: risolve gap 2 | Nessun retry automatico/falso unknown; V12–V20; indisponibilità persistente non garantisce liveness | 2,4,6,7,8 | PROPOSED / PENDING APPROVAL |
| 6 Restart e identità | “Identità stabile `(incarnation, ordinal)` assegnata all'ammissione” | Token wake separato, nuova incarnation/BootReady, vecchi risultati/riarmi ignorati | Nessun timestamp/job persistente; V01,V20,V21,V23 | 2,4,5,7 | PROPOSED / PENDING APPROVAL |
| 7 Serializzazione e successo | “Completato” soltanto dopo CURRENT sincronizzato, writer riaperto e core coerente | Slot comune; consumo intento all'admission; terminale unico dopo join; R non ha timer | Cancellazione waiter non è terminale; V07–V09,V15–V19,V22 | 1–6,8 | PROPOSED / PENDING APPROVAL |
| 8 Attivazione, quote e valori test | “rifiutare prima di effetti se non entra, senza unlink” | Quota readonly fresca a ogni Evaluate; nessuna notifica affidabile obbligatoria; nessuna nuova configurazione | Cap/generazioni conservati possono bloccare lavoro; V12–V14,V17; percorso ordinario invariato | 1–7 | PROPOSED / PENDING APPROVAL |

“L1–L16” nella tabella significa soltanto i sedici casi locali della relazione L, non nuove fasi/ID ufficiali. Mapping preservato: L1→V02; L2/L3→V03/V05; L4→V14; L5→V06/V10/V11; L6→V08; L7→V07; L8→V03/V09/V22; L9→V24; L10→V09; L11→V15/V16; L12→V17; L13→V19; L14→V20/V21/V23; L15→V09/V10 con oracle capture; L16→V04/V08/V12/V22. Nessun requisito originale eliminato.

### Matrice futura e invarianti verificabili — nessun test eseguito L.2

Ogni V della tabella richiede clock manuale, eventi/barriere controllati, incarnation e traccia delle transizioni. V04/V05 provano 29.999/30.000 ms e deadline esatta senza spostarla con eventi duplicati; V06 stato ineligible oltre scadenza, nessun timer ripetuto e soglia diventata falsa; V13 spazio esterno disponibile senza evento deve restare P fino a Evaluate. V17 prova anche riarmo anticipato, token vecchio, assenza reset cooldown e rifiuto Rearm in P/X. V18 distingue cancellazione prima/dopo admission e I/O ancora posseduto. V21 include timer annullato della stessa incarnation, clock anticipato e vecchi terminali. V22 esplora entrambi gli ordini completion/evento.

Oracoli di safety oltre ai contatori: un solo slot/tentativo, nessuna entry speculativa applicata, capture a S effettivo con KV/sessioni dello stesso prefisso; `b<=A<=W<=L<=C<=N` prima del drain e `A=W=L=S` al capture; hard state finale/suffisso G intatti, niente match/next inventati, niente doppio effetto, niente fallback CURRENT, WAL conservati e GC mai invocata. Riutilizzare G/B/M02, non una seconda implementazione snapshot. Esito completed solo dopo verifica writer/core; post-publication error resta recuperabile secondo CURRENT senza annullare la pubblicazione.

Liveness limitata: con owner schedulato equamente, eventi finiti e I/O terminante, un pending eleggibile con quota sufficiente viene ammesso al primo evento pertinente/Evaluate, oppure al suo unico wakeup se solo cooldown lo bloccava. Nessuna promessa se quota cambia senza evento/supervisore, writer è incerto, ruolo resta ineligible o syscall non termina. Nessun lavoro auto-generato dopo wakeup bloccato; massimo un pending, un timer, un tentativo/worker. Flussi esterni infiniti o riarmi manuali ripetuti non sono un loop autonomo e non provano manutenzione sostenibile. Coalescenza non promette una compaction per evento.

### T-016 separato e verifica documentale L.2

Il residuo snapshot/namespace rimane **OPEN/PARTIAL**, indipendente dall'approvazione del trigger. Serve specificare/rivedere le immagini ammesse e dipendenze durevoli in ProcessCrash/SystemCrashModel, poi un adattatore isolato che riusi codec, publisher e recovery CURRENT. Mancano cutpoint snapshot.sync, generation.rename, current.rename, directory.sync e cleanup rispetto al solo WAL/commit di M12. Non si introducono ipotesi “tutto perso”/“tutto sopravvive” per far passare il modello. Implementazione successiva richiede contratto del modello esplicito, autorizzazione isolata, manifest riproducibili e oracle della storia committed; non richiede prima il trigger. Il ciclo trigger→pubblicazione è invece prova combinata successiva. Nessun crash reale OS/power loss autorizzato o dimostrato.

L.2 ha effettuato soltanto lettura e revisione semantica, controllo link/anchor, tabelle, parità IT/EN, identificatori e diff del perimetro. I PASS della sezione L sono storici: nessuna regressione Go, compaction, cancellazione, nuovo test V/L o modello T-016 è stato eseguito in L.2. Modificati esclusivamente i due documenti compaction-trigger; codice/core/fixture/ADR/roadmap e matrice residui invariati, nessun documento L.1 nuovo necessario.

**Esito L.2: TRIGGER PROPOSAL READY FOR HUMAN APPROVAL.** Due gap chiusi nella proposta; nessun DECISION GAP residuo nel perimetro test definito, nessuna regola ACCEPTED modificata. Otto decisioni ancora PROPOSED / PENDING APPROVAL; implementazione subordinata all'approvazione e all'autorizzazione risultante. M13 PARTIALLY COMPLETED; C-01 conformità confermata, C-02/C-03 CONDITIONALLY READY, T-015/T-016/T-026 completi OPEN/PARTIAL. GC runtime non attivata; M14 non iniziata. Budget aggiuntivo 0 €, nessun commit Git.

## Estensione operativa della decisione 8 — 5 dicembre 2026

**OP-M13-01 ACCEPTED**, mandato esplicito FINAL OPERATIONAL CLOSURE: il percorso managed v2 supportato riusa L.2 senza cambiare soglie, stato, transizioni, cooldown, Evaluate/Rearm, quote o serializzazione. L'abilitazione non è più confinata all'harness per le sole root create/registrate dal nuovo lifecycle con lease e fencing OP-M13-02. I valori ridotti e i fault/clock sintetici restano test-only; default CLI 6MiB/2000/30000ms. La compaction resta non distruttiva, nessuna GC runtime. [Evidenze e utilizzo](milestone-m13-operational-closure.md). Le sezioni L/L.2 precedenti restano registri storici.

Il perimetro K di massimo tre generazioni/root è mantenuto come capacità di ammissione del managed: quarta pubblicazione rifiutata prima degli effetti, con controllo su compaction/InstallSnapshot/publisher. Il limite non sceglie file da eliminare e non modifica H.1; quando non esiste G qualificata resta rifiuto conservativo, non garanzia di progresso sotto quota.
