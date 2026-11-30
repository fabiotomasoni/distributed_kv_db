# M13 Fase I — Readiness GC runtime e coordinamento non distruttivo

[Indice](README.md) · [English](../en/milestone-m13-gc-runtime-readiness.md)

**30 novembre 2026 — RUNTIME GC READINESS PHASE COMPLETED. M13 PARTIALLY COMPLETED. Eliminazione runtime BLOCKED; M14 NOT STARTED.** Git iniziale pulito, HEAD `784050e` (GC isolata). Modifiche finali non committate: codice/test Fase I e documentazione bilingue; nessuna modifica preesistente sovrascritta e nessun commit Git.

## Gate autorizzativo e baseline esaminata

La [roadmap](implementation-roadmap.md) assegna generazioni atomiche, installazione, compaction e sottoinsieme T-015/T-016/T-026 a M13; M14 conserva checker indipendente proprietà/linearizzabilità/sicurezza/offline, M15 misure risorse. Rivisti contratto pre-M13, A codec/cattura, B pubblicazione, C recovery committed, D equivalenza isolata, E install isolato, F RPC controllato, G switch live, H inventario readonly, policy H.1 ed evidenze isolate H.3, ADR-005/ADR-010, criteri originali e percorsi reali owner/WAL/applier/transfer/lifecycle. Stati iniziali storici “non iniziato” non prevalgono su evidenze successive.

[H.1](pre-m13-gc-policy-review.md) e solo i suoi emendamenti esistenti [ADR-005](adr/ADR-005-persistence-strategy.md)/[ADR-010](adr/ADR-010-session-profile.md) restano ACCEPTED nel perimetro isolato. H.3 prova due gate isolati, venti casi e varianti quota su root sintetiche. Non concede autorità runtime. A selezionata solo da CURRENT; B archivio autonomo coerente, mai fallback automatico. Conservare dipendenze; senza B nessun cleanup anche temporanei. Predicato copertura completo, semantica sessioni/CAS, profilo/fixture v2, formati e quote invariati.

**Consentito ora:** nodi test v2 temporanei privati opt-in espliciti, osservazioni owner distaccate, inventario/replay copertura readonly, rifiuto conservativo, fault limitati e operazioni F/G non distruttive esistenti in azioni test separate. **Vietato:** retirement runtime, quiescenza writer, protocollo lease pin live, chiamata esecutore GC, unlink, trigger automatico, journal persistente nuovo o modifica bootstrap/API ordinari. Dove servono decisioni, questa fase le propone senza implementarle implicitamente.

## Diagnostica implementata e confini delle evidenze

Nuove funzioni interne `StartAPIWithGCReadinessForTesting` / `ObserveGCForTesting` richiedono capacità G/F esistenti su root private temporanee e storage v2 preparato; avvio ordinario resta disabilitato. Nessun endpoint, worker periodico, ticket eliminazione o flag eligible. Uno slot limita ogni osservazione intera. Context nullo/cancellato, osservatore concorrente, owner chiuso o capacità assente rifiutano. Codice GC in node/raft non chiama esecutore isolato né crea sessione eliminazione isolata.

Owner seriale service restituisce vista distaccata: generazione, nonce sessione processo/core, **versione osservazione** monotona, generazione/sequence/stato WAL, termine/ruolo/progresso/cursori commit/apply, byte in ricezione, preparazione switch distaccata e riferimenti transfer/RPC reali. Contatore cambia solo dopo eventi owner ordinari; overflow invalida osservazione senza alterare Raft. **Non è epoch pin unificata o token fencing persistente**. Eventi diagnostici saltano esplicitamente snapshotSend, scheduleApply ed effects: campionare non guida replica né consuma indice apply.

Fuori owner e da tutti lock Raft/applicazione, InspectGC inventaria due volte byte e identità dipendenze. Nuova ObserveGCRetention readonly rivalida byte e riusa esattamente predicato gcCovered approvato, replay committed e confronto immagine canonica KV/sessioni/risultati intera. Riporta A, B qualificata e viste storiche coperte, mai eleggibilità G eseguibile. Controlla ogni entry raw committed/speculativa e indice/termine, confine snapshot, termine/voto locali e risultati CAS originali riusciti/falliti. Metadati ignoti/corrotti/incompleti bloccano evidenza; nomi invariati o KV uguali non provano copertura.

Secondo campione owner racchiude lavoro filesystem. Cambi versione/sessione/generazione/sequence/termine/riferimenti owner, selezione diversa dall’owner o errore I/O/context rendono coerenza non provata. Inventario ripetuto stabile è **evidenza ottimistica sotto ownership cooperativa**, non esclusione namespace o permesso futuro di eliminare. Nomi copertura da campione invalidato restano solo evidenza storica. `Before/After`, `OwnerStable`, `InventoryCoherent`, `Conditions`, `Blockers`, `Unobservable`, classificazioni generazioni ed errori rendono esplicite distinzioni.

Ogni risultato nega eliminazione runtime. WAL aperto implica writer_active_busy, ReferencesComplete resta false e osservazione protetta include root intera più ogni oggetto inventariato. Vecchie generazioni conservate senza certificato runtime; incomplete/corrotte solo da preservare, non assegnate silenziosamente a quarantena reale. Registro quarantena runtime, certificato Close vecchio writer, censimento pin unificato o fence retiring atomico non osservabili. Errori non rimuovono blocker.

## Differenze di concorrenza e decisioni richieste

| Dimensione | Protezione H.1 isolata | Rischio runtime attivo / protezione esistente | Protezione mancante / decisione | Evidenza necessaria |
|---|---|---|---|---|
| Root/namespace | Coordinatore unico possiede root privata e sessione mutazioni esclusiva | LOCK stabile esclude owner storage esterni cooperanti; F/G mutano namespace | Ammissione comune a publisher/reader; modello esplicito attori same-UID non tracciati | Test sostituzione/esclusione namespace prima unlink live |
| Append/commit WAL | Nessun writer attivo; Sync/Close verificati | Owner seriale e WAL.mu preservano ordine, writer aperto durante diagnosi | Decisione distinta retirement/ammissione writer runtime; impossibile allentare implicitamente busy H.1 | Drain/Close incerti, token writer nuovi, impatto client limitato |
| Reader/sorgente | Registro handle reali prima uso | PublishedSnapshot legge CURRENT/immagine sotto Store.mu; Transfer possiede copie byte/log | Nessun pin GC comune a selezione/lettura/prosecuzione RPC | Acquire prima uso e rilascio ultimo worker contro retirement reale |
| Retry InstallSnapshot | Handle fino join lavoro effettivo | Controller peer più worker/backoff, sorgente immutabile attraverso switch G | Lifetime flight e worker diverse; rimozione mappa non prova fine lavoro | ACK perso, obsolete/resume, timeout/termine e prosecuzione finale |
| Pubblicazione/switch | Nessuna pubblicazione concorrente | G rilascia applier prima encoding; pubblicazione finale seriale owner/WAL.mu | Nessuna ammissione namespace/epoch compatibile con executor | Publisher contro diagnosi/retirement prima/dopo selezione CURRENT |
| Elezione/leadership | Nessuna elezione servizio | Termini superiori persistiti M05; flight possono essere scartate | Perdita leadership non rilascia riferimenti worker vivi; decisione fencing sessioni | Schedule reply termine superiore e completion obsoleta |
| Applier/risultati client | Modelli isolati quiescenti | M02 possiede KV/sessioni; M07 applica slot committed; M11 conserva risultato originale | Pausa futura deve preservare not_admitted/unknown, slot GET nuovi e fence risultati | Backlog, retry/risultato CAS, commit/apply monotoni in pausa |
| Shutdown | Coordinatore fa join handle prima rilascio LOCK | Service cancella/join peer e worker G, drena apply; Node chiude storage alla fine | Cancellazione attesa diagnostica non certifica rilascio writer/pin | I/O/transfer/shutdown pendenti e rifiuto sessione nuova |
| Restart | Sessione RAM termina; LOCK nuovo invalida ticket; residui bloccano | Recovery CURRENT ed epoch processo esistenti autorevoli | Design restart lease/cleanup parziale runtime assente; nessun journal nuovo approvato | Crash dopo ogni fence/unlink parziale futuri, nessun fallback |
| Diagnostica | Handle riferimenti posseduti | Nuovo observer apre descriptor readonly indipendenti fuori owner; slot limitato | Handle non registrati in censimento futuro GC runtime | Gate osservazione/retirement prima eliminazione; nessuna autorizzazione attuale |
| Quota | Protegge A/B, rifiuta anziché sacrificare | Cap 32 MiB/riserve conteggiano trattenuti/staging | Picco/latenza GC live sostenuta e residui parziali non provati | Piccoli casi quota combinati e report RSS/CPU/picco successivo |

## Audit lock e owner

Ordine isolato accettato LOCK root → sessione mutazioni/ammissione → mutex registro breve → handle. **Runtime non possiede sessione/registro condivisi corrispondenti.** Core posseduto da un event loop, non mutex core globale. Service.mu copre ammissione/start/stop, rilasciato prima processing/I/O. WAL.mu serializza append, lettura sorgente, TransitionSnapshot e Close; TransitionSnapshot presta LOCK stabile a callback publisher non rientrante. Rientrare in Store dal callback causerebbe deadlock e resta vietato.

G parcheggia/drena applier, cattura tramite owner e rilascia prima encoding distaccato. Pubblicazione finale blocca eventi owner mentre WAL.mu possiede transizione storage, senza Service.mu/lock core/metadati globale. F drena apply accettato e fa join collector/worker prima pubblicazione storage e sostituzione memoria/epoch. Mutex risultati applicazione e Applier.mu proteggono metadati brevi, rilasciati prima attese/callback copia; nessun percorso inverso osservato acquisisce WAL sotto lock risultati. Shutdown cancella, join worker, drena applicazione, poi Node chiude WAL/LOCK.

Nessun ciclo lock nuovo rilevato nel percorso aggiunto: chiamante prende brevemente Service.mu per accodare; owner usa WAL.mu solo per Status in memoria; letture filesystem/replay dopo risposta senza lock owner. Richiesta diagnostica pendente durante pubblicazione bloccante esistente può scadere, non ottenere vista coerente durante pubblicazione. Non sospende commit per scansione né cancella I/O storage accettato. Latenza commit globalmente limitata non dichiarata. Acquisire futuro registro isolato da callback WAL o attendere eventi owner possedendo registro creerebbe rischio inversione; non implementato.

## Riferimenti, passaggio writer e retirement simulato

Rilievo audit: riferimenti runtime **non sono pin H.3**. PublishedSnapshot seleziona/legge sotto WAL.mu; factory sender copia poi immagine/log interi nel trasferimento. generation/activeGeneration delle flight mantengono vecchia sorgente utile attraverso G, ma nessun registro generazioni condiviso protegge ogni selezione/apertura. Byte richiesta RPC in volo possono sopravvivere rimozione entry mappa flight; worker busy senza sorgente classificabile segnalato ignoto. Chunk in ricezione sono memoria volatile, non generazione pubblicata o ACK replica. Preparazione è riferimento memoria distaccata, non nuovo manifest pubblicato.

Successo, timeout, cancellazione chiamante, errore I/O, cambio termine/leader e shutdown distinti: cancellare non fa join worker; rimuovere flight non è rilascio GC reale. Sicurezza attuale dipende da **nessuna cancellazione runtime e conservazione di ogni sorgente**. Observer non inventa registrazioni né modifica semantica sender/receiver. Recovery prima listener; nessun handle recovery runtime concorrente presunto. Descriptor diagnostici chiusi tramite helper readonly esistenti, ma senza fence retiring futuro.

Handoff writer G drena effetti accettati tramite proprietà seriale, pubblica termine/voto/C/N finali e suffisso intero, valida nuovo storage, cambia generazione/sequence e verifica Close vecchio. Errore callback/riapertura/Close rende inutilizzabile owner. Store.Status con nome cambiato non è certificato indipendente rilascio Close vecchio; handle storici incerti non enumerati centralmente. Writer aperto ovunque significa rifiuto H.1.

Per piano→riferimento nuovo→retirement, **ogni tentativo su nodo attivo è negato**: writer presente, censimento incompleto e nessun protocollo retirement runtime accettato. Regressione Gate 1 H.3 separata con handle reali verifica prima pin rifiuta retirement e prima retiring isolato valido rifiuta pin, poi annulla in sicurezza solo simulazione isolata. Non è retirement runtime valido e non applica fence al nodo. Nuovo registro/protocollo richiede approvazione; crearlo solo per superare secondo schedule estenderebbe H.1 senza autorità.

## Test controllati, fault e non interferenza

Test nuovi con root temporanee private piccole, deadline esplicite 5 s per operazione, comandi mirati <=45 s, clock manuale e canali anziché sola sleep. Un cluster in-process a tre nodi esercita quattro scenari. Nessun crash processo Fase I, unlink runtime, crash OS o perdita alimentazione eseguiti; prove crash processo precedenti restano evidenze storiche/regressioni.

| Caso non distruttivo richiesto | Evidenza / limite conservativo |
|---|---|
| 1 attività WAL | Stato/sequence owner WAL reale campionati; attività client committed reale prima/dopo osservazione |
| 2 rifiuto writer attivo | writer_active_busy e capacità cancellazione assente su ogni nodo vivo |
| 3 InstallSnapshot | ACK finale reale trattenuto da listener controllato via canale; osservati flight sorgente e worker busy; testati anche chunk parziali ricevente |
| 4 riferimento prima valutazione | Trasferimento reale pendente osservato prima valutazione; marcato proprietà memoria, non pin GC registrato; schedule handle H.3 regredito separatamente |
| 5 osservazione obsoleta/riferimento nuovo | Confronto versione/sessione/riferimenti owner invalida viste cambiate da eventi; nessun piano/ticket runtime creato |
| 6 switch live | Cattura distaccata bloccata via canale mentre owner osservabile; vecchia/nuova generazione invalida campione racchiuso |
| 7 cambio CURRENT | Switch G reale e confronto metadati esatti; CURRENT invalido e CURRENT.tmp incompleto rifiutano |
| 8 cambio termine | RequestVote reale persiste termine maggiore nell’intervallo diagnostico e invalida byte in ricezione |
| 9 perdita leadership | Shutdown/failover leader reale a tre nodi; CAS/read continuano e diagnostica leader chiuso rifiuta |
| 10 shutdown | Owner chiuso rifiuta; cancellazione diagnostica libera solo slot osservazione limitato |
| 11 errore inventario/lettura | Autorità invalida/path ignoti e scansione interrotta/cancel restituiscono blocker/errori, nessun repair o autorizzazione |
| 12 manifest incompleto | CURRENT.tmp malformato e valido-ma-non-pubblicato conservati; entrambi bloccano evidenza retention, nessuna pubblicazione dal diagnostico |
| 13 quarantena | Nessun registro quarantena runtime inventato: vecchia generazione incompleta solo da preservare, quarantena non osservabile; quarantena isolata reale coperta regressioni H |
| 14 riferimento non classificato | Worker RPC busy e registro unificato assente mantengono esplicitamente protezione root intera; ReferencesComplete false |
| 15 ripetizione | Tre osservazioni stabili con clock manuale lasciano core, WAL e albero file invariati |
| 16 file readonly | Confronti mode/mtime/contenuti/albero; nessun percorso write/Sync/rename/unlink nell’observer; mutazioni fault sono azioni test esplicite separate |

Distribuito A: PUT/DELETE/CAS committed, retry dedup e GET logged nuova corretti. B: ACK snapshot reale trattenuto, sorgente immutabile osservata; G cambia generazione mantenendo vecchia flight, nessun WAL vecchio scompare. C: osservata nuova generazione/versione owner e catch-up follower completato dopo rilascio. D: leader termina, due nodi sani eleggono altro e CAS originali riuscito/fallito cached più read nuove corretti. Busy/errori con inventario in movimento sono esiti conservativi validi, non evidenza eleggibilità.

Seam fault riusano clock manuale M02/M12, dependency injection finita e barriere cattura/RPC F/G controllate via canali. Observer limitato trattenuto dopo passaggio filesystem: RequestVote termine superiore completa comunque, poi diagnostica restituisce evidenza obsoleta. Diagnostiche concorrenti rifiutano subito, interruzione libera slot e altra osservazione riesce. Nessun formato scenario/manifest M12 o fault switch periodico produzione aggiunto. Prima divergenza/errore fallisce ogni test con evidenza before/after distaccata.

## Alternative runtime — PROPOSED, non accettate

| Alternativa | Beneficio / complessità | Impatto client e Raft / rischio | Evidenza e compatibilità H.1 |
|---|---|---|---|
| A — solo offline, RACCOMANDATA | Complessità minima: arrestare servizio, drain/join, chiudere writer e mantenere root esclusiva | Indisponibilità temporanea nodo; preservare quorum operativamente; quota può fermare servizio | Più vicina H.1, ma H.3 autorizza solo root sintetiche. Manutenzione offline nodo reale richiede ancora autorizzazione provenienza/ownership distinta, prove restart/residui/catch-up |
| B — quiescenza esplicita | Potrebbe offrire finestra writer chiuso; lifecycle molto più complesso | Sospendere proposte nuove e processing voto/replica dipendente storage; mai ACK anticipato. Code/timeout possono produrre unknown o elezioni; syscall filesystem non garantiscono durata limitata | Budget ammissione proposto non oltre heartbeat configurato, limite esatto da approvare. Timeout pre-ammissione cancella sicuro; dopo I/O incerto stop/fail-closed e recovery CURRENT, mai riapertura prematura. Handoff attori, token, esclusione pin/namespace e test prima implementazione |
| C — fencing/pin concorrenti | Disponibilità potenzialmente maggiore, massima complessità | A continua scrivere mentre si elimina solo G vecchia provata; viste obsolete/acquisizioni nuove/GC parziale rischiano recovery/replica | Richiede eccezione runtime esplicita al rifiuto writer attivo H.1, registro acquire-prima-uso completo, fence retiring/epoch/root mirato, join RPC, coordinamento pubblicazione, prove restart/errori/quote live. Nessuna eccezione approvata |

Non scegliere C per solo spazio. Codice attuale non supporta B/C convincentemente, quindi raccomandata A come prossima **opzione progettuale**, non permesso di usare H.3 su dati reali. Prima implementazione runtime il responsabile deve decidere: ammissione/ownership attori; lifetime completo riferimenti sorgente/reader/diagnostica/RPC; se prove copia immutabile possano assolvere dipendenza file; certificato retirement writer verificato; atomicità pin-retiring e scope epoch; minaccia/esclusione namespace esplicite; quiescenza/latenza/esiti client; join su perdita leader/shutdown; policy errori parziali live; fencing restart/sessioni; eventuale necessità metadati durevoli. Record durevoli nuovi richiederebbero revisione formati/C-01; nessuno dichiarato già necessario o implementato ora.

In futuro cleanup parziale live, preservare A/B necessario ma insufficiente a promettere servizio continuativo. Proposta: stop GC immediato, conserva evidenze, rifiuta ulteriori operazioni namespace interessate e fail-closed con incertezza writer/autorità; prosecuzione esatta servizio da approvare/testare. Nessun rollback B, smaltimento silenzioso residui, ripresa automatica o resurrezione vecchi ticket. Mutazione namespace esterna non cooperativa non supportata fino a modello confinamento credibile approvato; LOCK advisory.

## Analisi crash e semantica client/recovery invariata

Crash durante piano scarta solo osservazione. Crash dopo riferimento runtime o durante trasferimento termina memoria/lavoro locali ma non prova completamento remoto; restart parte con epoch processo/core nuova, rivalida CURRENT e usa replica correlata ordinaria. Crash dopo selezione CURRENT G usa generazione selezionata sopravvissuta e hard state finale, non B. Nessuna API “riprendi osservazione”. Crash futuro durante quiescenza writer o eliminazione parziale live fuori evidenze I e richiede decisioni autorità/handoff/fencing nuove; ticket RAM H.3 e mutex cooperativo non si trasferiscono automaticamente.

PUT/DELETE/CAS richiedono ancora maggioranza durevole, checkpoint committed legale e apply M02 prima Completed. M11 restituisce risultato/indice cached originale, incluso CAS fallito, senza TTL/eviction; GET usa proprio slot read committed nuovo. Cancellazione/perdita leader preservano classificazione not_admitted rispetto unknown/completed. Eventi diagnostici non avanzano nextIndex, matchIndex, CommitIndex, LastApplied o ScheduledApplyIndex. Inventario/replay ottimistico non fornisce ACK o prova quorum. Bootstrap ordinario, formati, byte fixture e risposte HTTP invariati.

## Verifiche e gate ufficiali

| Verifica realmente eseguita | Esito / perimetro |
|---|---|
| gofmt e gofmt -l vuoto sui file Go modificati | PASS |
| go vet ./... | PASS |
| GOOS=darwin GOARCH=arm64 go build ./... | PASS |
| go test ./internal/raft -run ^TestGCReadiness -count=1 -timeout=45s | PASS, 0,568 s |
| go test ./internal/snapshot ./internal/raft -run ^TestGCReadiness -count=1 -timeout=45s | PASS, predicato H.1 readonly e diagnosi runtime |
| Test mirato tre nodi diagnostica/transfer/switch/failover | PASS; poi incluso suite complete e race |
| go test -p=1 ./... -count=1 -timeout=120s | PASS, tutte regressioni M01–M12 e M13 A–H incluse fixture canoniche/profilo |
| go test -race -p=1 ./internal/snapshot ./internal/raft ./internal/node -run '^TestGCReadiness\|^TestGCIsolatedGate1PinsAndAdmission$' -count=1 -timeout=60s | PASS: snapshot 2,124 s, raft 1,691 s, node 3,830 s; nessuna race |
| Markdown/link/ID/tabelle/esempi bilingui | PASS: 158 file, 78 coppie linguistiche, 2.443 link relativi, 174 tabelle, 47 esempi tecnici; zero errori |
| git diff --check e controlli autorizzazione/testo approvato/dipendenze/fixture | PASS; H.1 accettato, WAL, esecutore isolato, roadmap e criteri invariati |

Ambiente reale: Go 1.27.4 darwin/arm64, macOS 27.2.1 (26B131), root APFS locali private. Comandi con GOCACHE=/tmp/quorumkv-go-cache e validazione finale GOMAXPROCS=2. Permesso rete locale usato solo per regressioni runtime loopback esistenti e test tre nodi; nessun servizio esterno/download. Evidenze run locali: /tmp/quorumkv-i-readonly.log, /tmp/quorumkv-i-unit.log, /tmp/quorumkv-i-distributed.log, /tmp/quorumkv-i-regressions.log, /tmp/quorumkv-i-race.log, /tmp/quorumkv-i-vet.log e /tmp/quorumkv-i-build.log. Artefatti sessione, non evidenza CI permanente. Nessun test saltato contato come successo ambientale e nessuna verifica pendente contata eseguita.


| Gate / obiettivo preciso | Evidenze A–H, aggiunta I e lavoro residuo | Stato |
|---|---|---|
| C-01/OQ-05 | Conformità codec/identità/QSN1/CURRENT conservata; nessun formato/profilo/migrazione nuovo | Conformità esistente CONFIRMED |
| C-02/OQ-01 | Pubblicazione/recovery/LOCK B–G, unlink/barriere/cut processo isolati H; I aggiunge coerenza/rifiuto metadati/autorità readonly. Nessuna prova unlink/recovery live o OS/power loss | Complessivo CONDITIONALLY READY |
| C-03 | Ownership/sessioni M02/M07/M11 e A–H; I aggiunge osservazione owner limitata, eventi diagnostici senza effetti, rifiuto transfer/switch/failover live. Pin live unificati e retiring/lifecycle parziale mancanti | CONDITIONALLY READY |
| T-015/FR-015/AC-015 | Install follower arretrato con retry chunk/cambio termine; confrontare hash, sessioni, indici finali. A–H codec/recovery/RPC controllato/pin isolati; I osserva sorgente trattenuta reale attraverso ACK/switch e prosecuzione client | Completo OPEN: fault combinati completi e safety trasferimento/recovery con eliminazione live reale assenti; design riferimenti runtime pendente |
| T-016/FR-016/AC-016 | Ogni cutpoint pubblicazione/cleanup deve lasciare generazione recuperabile. Pubblicazione B–G, cleanup/recovery processo sintetici H; I rileva CURRENT cambiato/corrotto senza repair | Completo OPEN: cleanup runtime, barriere live fallite e recovery dopo eliminazione live reale NOT RUN/NOT AUTHORIZED |
| T-026/NFR-006/AC-026 | Quote dataset/code/disco simulato deterministiche più errori, RSS/CPU/picco. A–H immagini/riserve/rifiuto isolato limitati; I limita concorrenza osservazione e non elimina per spazio | Completo OPEN: quota/cleanup live combinati, report risorse/picco sostenuto ancora dovuti; nessuna misura dichiarata |

Distinte evidenze: codec, recovery snapshot, compaction/install isolati, RPC controllato, switch live, GC isolata e coordinamento readonly I hanno test limitati. GC runtime con eliminazione/rimozione WAL e recovery dopo eliminazione live nessuna prova. Nessuna garanzia crash OS, power loss, SSD condiviso o Raft/checker generale dedotta. Percentuale copertura non misurata.

## Consegna e prossimo confine autorizzativo

Diff Git finale comprende solo implementazione/test I, report/indici ed **emendamenti Fase I PROPOSED** separati; testo H.1 accettato, roadmap, criteri ufficiali, fixture, dipendenze, WAL ed esecutore isolato invariati. Vedere proposta ADR separata; nessun nuovo identificatore ADR o scelta runtime accettata assegnati.

**RUNTIME GC READINESS PHASE COMPLETED** significa percorso diagnostico/rifiuto autorizzato verificato e contratti runtime mancanti identificati. Non significa acquisizione pin runtime reale, quiescenza writer o retiring implementati/verificati. M13 PARTIALLY COMPLETED; T-015/T-016/T-026 completi aperti; GC runtime BLOCKED; M14 NOT STARTED. Scope massimo successivo: revisione/approvazione esplicita design manutenzione offline o prototipo separato riferimenti/fencing runtime solo memoria senza unlink; eliminazione richiede incarico esplicito successivo e propri gate.

Budget **0 €**, M5/32 GB/macOS ARM64 esistenti e libreria standard, GOMAXPROCS=2, package seriali regressioni, root sintetiche minime, scenari locali limitati e shutdown con join. Nessun cloud/download/API a pagamento/GPU/Docker/VM, stress/riempimento SSD, GC dati reali, processo attivo residuo o commit Git.
