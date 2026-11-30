# M13 Fase L — Matrice dei requisiti residui

[Indice](README.md) · [English](../en/milestone-m13-completion-gap-matrix.md) · [Contratto trigger e proposta](milestone-m13-compaction-trigger.md)

30 novembre 2026. **AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED. M13 PARTIALLY COMPLETED.** Questa matrice distingue requisiti originali, risultati dei profili controllati e accettazione complessiva. Le etichette delle attività successive sono organizzative interne a M13, non nuove milestone o nuovi identificatori normativi.

## Baseline, autorità e metodo

All'ingresso `git status --short` è vuoto; HEAD `7f1a1d6` (`feat(storage): integrate controlled offline snapshot garbage collection`), preceduto da `4dd9d9b`, `d826386`, `784050e`. Esiste quindi la baseline Git richiesta, creata prima dell'incarico L. Nessuna modifica preesistente da sovrascrivere; nessun log, database reale, binario o temporaneo indesiderato individuato fra i file tracciati. Fixture e manifest sintetici sotto docs/fixtures sono evidenze intenzionali. Nessun commit eseguito in L.

Fonti primarie locali: [roadmap](implementation-roadmap.md), [requisiti](requirements.md), [criteri](acceptance-criteria.md), [test originali](testing-strategy.md), [audit architetturale: C-01/C-02/C-03](architecture-review.md#e-questioni-ancora-aperte), [pre-M13: matrice obbligatoria](pre-m13-review.md), [storage](storage-and-recovery.md), [contratto macOS](macos-storage-contract.md), [risorse](performance-and-resources.md), [fault e modelli crash](fault-injection.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), relazioni A–K e implementazioni/test corrispondenti. I testi normativi prevalgono sui riepiloghi storici.

A–G e H.3/I/K sono completati nei rispettivi confini. H inizialmente fu BLOCKED all'esecutore; H.1 era una proposta e J era una revisione senza test nuovi: non sono fasi implementative autonomamente completate per semplice enumerazione A–K. H.3 e K forniscono le evidenze successive. H.1 e J ACCEPTED, I PROPOSED restano invariati. L non amplia alcuna autorizzazione GC.

VERIFIED significa evidenza positiva nel perimetro dichiarato, non prova esaustiva; PARTIAL significa requisito più ampio delle evidenze disponibili; OPEN indica prova/accettazione non conclusa; BLOCKED indica attività dipendente da decisione o prerequisito mancante. I gate mantengono inoltre la convenzione esistente CONDITIONALLY READY. Non viene riassegnato alcun ID.

## Inventario delle evidenze A–K

| Fase / relazione | Evidenza disponibile e limite |
|---|---|
| [A](milestone-m13-preliminary.md) | QSN1 v1/v2 canonico, cattura atomica KV/sessioni dopo drain M02, restore e cap; nessun writer runtime |
| [B](milestone-m13-persistence.md) | Generazioni, Sync/rename/CURRENT, errori e cutpoint/processi; pubblicazione inizialmente isolata |
| [C](milestone-m13-runtime-recovery.md) | Snapshot + solo suffisso committed, macchina nuova e startup esplicita v2 sotto LOCK; startup ordinaria distinta |
| [D](milestone-m13-compaction-preliminary.md) | Equivalenza per confine committed e suffisso completo, pubblicazione compatta non distruttiva; nessun trigger |
| [E](milestone-m13-installsnapshot-preliminary.md) | Chunk/ricezione, termine/voto aggiornati, suffisso, epoch/handoff, errori e recovery isolati |
| [F](milestone-m13-installsnapshot-runtime.md) | RPC reali a tre nodi, ACK perso, failover, restart e dedup; attivazione esplicita |
| [G](milestone-m13-live-switch.md) | Cattura S applicato, preparazione concorrente, barriera finale WAL corrente, switch conservando mappe/cursori; nessun delete |
| [H](milestone-m13-gc-preliminary.md), [H.1](pre-m13-gc-policy-review.md), [H.3](milestone-m13-gc-isolated.md) | Planner readonly e poi policy approvata/esecutore isolato: venti casi e quote; nessuna attivazione runtime |
| [I](milestone-m13-gc-runtime-readiness.md) | Osservazione coerente e rifiuto con writer/transfer/namespace incerti; alternative runtime solo proposte |
| [J](pre-m13-offline-gc-review.md), [K](milestone-m13-offline-gc-integration.md) | Design approvato in K; lifecycle posseduto, stop tre nodi, tre LOCK, una G, diagnosi A/B, parziali/quarantena, restart/elezione e InstallSnapshot post-GC |

La presenza del componente non chiude il requisito omonimo. In particolare il successo del metodo SwitchGenerationForTesting non prova scheduling a soglia, e il successo GC offline non prova cancellazione concorrente.

## Matrice dei requisiti ufficiali ancora parziali o aperti

Ogni ID originale è mantenuto separato anche quando rimanda allo stesso oracolo; le righe di specifica senza ID sono identificate con documento e sezione, non con un ID inventato. “Fase consigliata” descrive attività future autorizzabili, non lavoro avviato in L.

| ID / riferimento preciso e requisito | Componente | Evidenza disponibile | Evidenza mancante / stato | Dipendenze tecniche | Gate | Fase consigliata |
|---|---|---|---|---|---|---|
| FR-015, requirements: includere mappa, sessioni, indice, termine, configurazione; recuperare peer senza vecchio log | Snapshot/InstallSnapshot | A–G/K: immagine e restore completi verificati nei percorsi controllati | PARTIAL per integrazione M13 complessiva; contenuto immagine VERIFIED. Collegare sorgenti del futuro ciclo a soglia al percorso install operativo scelto | Decisione trigger; sorgente CURRENT valida; epoch/ACK | C-01/C-03 | Accettazione ciclo M13 dopo trigger |
| AC-015, acceptance-criteria: InstallSnapshot ripristina stesso stato e dedup; hash/sessioni/indici finali | Installazione distribuita | E/F/G/K: retry, termine, immagine e risultati sessioni | PARTIAL nel registro complessivo; verificare e registrare esplicitamente il perimetro operativo ammesso, senza confondere prove isolate e RPC | Stesse fonti; startup snapshot-aware autorizzata | C-02/C-03 | Riesame di accettazione install |
| T-015, testing-strategy: «Installare snapshot a follower molto arretrato con retry chunk e cambio termine.» Oracolo: hash immagine, sessioni e indici finali | Suite install/catch-up | E/F/K coprono letteralmente chunk/termine; G copre apply/epoch e sorgente occupata | PARTIAL; completo OPEN secondo registro K. I casi letterali hanno evidenze: non sono dichiarati mancanti. Serve consolidamento della matrice pre-M13 e accettazione del ciclo selezionato; test a soglia futuro è integrazione aggiuntiva, non riscrittura di T-015 | Tracciabilità dei casi sotto; nessuna dipendenza da GC concorrente | C-03 | Riesame T-015 e successiva integrazione trigger |
| FR-016, requirements: vecchio WAL eliminabile solo dopo snapshot durevole; crescita limitata senza perdere recovery | Compaction/cleanup | D/G pubblicazione non distruttiva; H.3/K delete singola G sicuro | PARTIAL: trigger non implementato e ciclo operativo bounded-storage non accettato. Cleanup offline VERIFIED nel suo confine | Decisioni trigger; quote/picco; policy H.1/J | C-02/C-03 | Trigger, poi accettazione compaction/cleanup |
| AC-016, acceptance-criteria: crash a ogni fase lascia almeno una generazione recuperabile | Generazioni/recovery | B–G, H.3/K: file/errori/barriere e process exit; CURRENT unica autorità | PARTIAL: manca copertura snapshot/namespace nel SystemCrashModel astratto e ciclo trigger→pubblicazione→switch→cleanup autorizzato, con manifest per cutpoint | Modello sopravvivenza I/O; nessun fallback | C-02 | Fault M13, poi accettazione AC-016 |
| T-016, testing-strategy: «Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» Oracolo: CURRENT e generazione recuperata per caso | Fault harness snapshot | Cutpoint reali e diagnosi B–K; M12 modella soltanto WAL/commit | PARTIAL; completo OPEN. Estendere/rendere tracciabile modello astratto snapshot/rename/cleanup e distinguere errore, ProcessCrash e SystemCrashModel | [fault-injection](fault-injection.md), matrice pre-M13, decisioni trigger | C-02/C-03 | Adattatore fault M13 limitato, non checker M14 |
| NFR-006, requirements: rispettare cap logici/code/disco e misurare obiettivi RAM/CPU | Admission/risorse | M01–M12 e A–K: cap, riserve, limite tentativo singolo e quote simulate | PARTIAL: picco aggregato durante ciclo completo, ammissione con cleanup impossibile e progressione ripetuta; RAM/CPU non misurate | Comportamento stabile e cap invariati | C-02/C-03 | Quote/picco M13; misure comparative M15 |
| AC-026, acceptance-criteria: errore quota deterministico e profilo risorse/spazio picco registrati | Report risorse | Errori/riserve isolati e sottoinsiemi runtime verificati | PARTIAL: inventario misurato prima/picco/dopo del ciclo approvato; report RSS/CPU resta dovuto, non deducibile dai tempi dei test | Distinzione byte logici/allocati APFS | C-03 | Evidenze spazio M13; report completo M15 |
| T-026, testing-strategy: «Raggiungere quota dataset, code e disco simulato senza carico massivo.» Oracolo: errori, RSS, CPU e spazio massimo | Suite quote | M01/M02/M03 e A–K, incluse varianti quota H.1/K | PARTIAL; completo OPEN. Combinare admission/backpressure del ciclo scelto con quote/residui e report; nessuna saturazione SSD reale | Trigger approvato; lifecycle install/compaction | C-02/C-03 | Quote ciclo M13; misure M15 |
| storage-and-recovery, “Compaction e spazio”, primo paragrafo: 6 MiB o 2.000 entry, progresso applied, una compaction, >=30 s | Trigger/scheduler | Contratto numerico presente; G offre solo richiesta manuale | BLOCKED all'implementazione: contratto incompleto su misura/eventi/intervallo/retry/restart; proposta separata PROPOSED | Approvare le otto decisioni locali del documento trigger | C-03 | Decisione prima; implementazione controllata dopo |
| implementation-roadmap, M13 + “Gate” e “Sottoinsiemi”: prima versione completa con storage limitato; generazioni/install/compaction, quote/picco | Integrazione/avvio operativo | C/F/G sono entry point espliciti; K è nel solo test binary | PARTIAL: selezione e validazione di un percorso supportato per l'intero lifecycle; la roadmap non impone uno specifico nuovo flag CLI. L non modifica avvio ordinario | Gate e autorizzazione futura per startup operativo; v2 senza migrazione | C-02/C-03 | Dopo accettazione controllata, distinta attivazione |
| C-02/OQ-01, architecture-review “E. Questioni ancora aperte”: scelta/verifica lock/Sync/rename macOS | Storage/recovery | Primitive M03 VERIFIED; A–K estendono prove di generazioni e cleanup | PARTIAL / CONDITIONALLY READY complessivo: matrice finale del lifecycle M13 e modello astratto residuo; nessun nuovo obbligo crash fisico OS/power loss | AC-016/T-016; percorso scelto | C-02 | Riesame M13 con evidenze nominate |
| C-03, stessa tabella: backlog/handoff/dedup/stale leader/checker ai gate M07/M10/M11/M13/M14 | Coordinamento e accettazione | M02/M07/M10/M11 e A–K: cursori/epoch/dedup/progresso provato | PARTIAL / CONDITIONALLY READY: scheduling/retry M13 e accettazione integrata; checker generale rimane M14, non implementato in L | Decisioni trigger e T-015/T-016/T-026 | C-03 | Parte M13 prima; checker solo M14 |

### Aree già verificate o fuori da nuovi obblighi

- **C-01/OQ-05:** VERIFIED per conformità esistente, design RESOLVED; nessun formato/config_hash nuovo. Fixture immutate. Le decisioni L non diventano ACCEPTED.
- **Snapshot publication e recovery:** VERIFIED nei profili B–G/K con LOCK, CURRENT, hard state aggiornato e suffisso raw; non sono componenti da riscrivere. FR-008/FR-011/FR-013/FR-014/FR-018, T-008/T-011/T-013/T-014/T-018/T-023 restano dipendenze di regressione, non milestone M01–M12 riaperte.
- **GC offline:** VERIFIED H.3/K entro root sintetiche, tre nodi fermi/lock, una G. **GC runtime:** non implementata/non autorizzata; J non trova un obbligo normativo di unlink concorrente. Non viene aggiunta come requisito necessario a M13. Eventuale operatività offline reale richiede lifecycle e autorizzazione separati.
- **Catch-up/failover:** VERIFIED in F/G/K nei casi finiti; nessuna pretesa di tutti gli interleaving. Le prove generali di safety/linearizzabilità/disponibilità/offline di M14 (T-021/T-022/T-024/T-030/T-031) restano fuori scope; benchmark T-025 a M15 e demo/consegna M16.

## Audit dei casi obbligatori pre-M13

Le righe seguenti seguono nell'ordine i quindici casi della [matrice pre-M13](pre-m13-review.md#matrice-obbligatoria-per-la-futura-m13), senza creare nuovi ID. I nomi sono test esistenti, non prove del trigger. Per i percorsi Go usare [snapshot](../../internal/snapshot), [raft](../../internal/raft), [snapshotinstall](../../internal/snapshotinstall), [node](../../internal/node).

| Caso originale | Evidenza identificabile A–K | Residuo pertinente |
|---|---|---|
| T-015/T-008 backlog e confine cattura | TestCaptureDrainsAtomicCASSessionAndExactReadBoundary; TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix | VERIFIED controllato; futura richiesta a soglia deve riusare la stessa barriera |
| T-015/T-011 CAS riuscito/fallito/quota, 1024 sessioni e retry | TestRestoreSessionCapacityAndCachedQuotaResult; TestInstallActualSessionCapAndRetryWithoutEviction; TestOfflineGate2DistributedRestartMajorityAndCAS | VERIFIED per composizione di test isolati/RPC; registrarne scope senza pretendere 1024 sessioni nel caso RPC piccolo |
| T-015/T-019 read/noop e GET nuova | TestCombinedRecoveryOnlyCommittedSuffixAndRepeatedFreshState; TestOfflineGate2DistributedRestartMajorityAndCAS | VERIFIED controllato; GET nuova non è vecchio risultato replay |
| T-015 cancellazione, copie e determinismo | TestCaptureCancellationAndProjectedIndexMismatch; test capture/codec A | VERIFIED isolato; trigger non esiste |
| T-015/T-016 corruzione/profilo/limiti | TestSnapshotRejectsCorruptionCanonicalAndSemanticErrors; TestDiskRecoveryRejectsCorruptionWithoutFallback | VERIFIED controllato |
| T-016 snapshot.sync e errori file | TestGenerationIOErrorsAndSuccessfulShortWrites; TestCapturedLiveGenerationFileFailuresAndInvalidManifestNeverPublish | VERIFIED I/O simulato su file reali; non modello crash OS |
| T-016 generation.rename | TestGenerationPublicationCutMatrix; TestGenerationProcessExitBoundary | VERIFIED ProcessCrash/errori; sopravvivenze namespace astratte da aggiungere |
| T-016 current.rename | Stesse prove B e TestLiveSwitchProcessExitBeforeAfterPublicationAndWriter | VERIFIED ProcessCrash; SystemCrashModel snapshot non disponibile |
| T-016/AU-003 voto finale e no doppio voto | TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix; TestOfflineGate2NoDoubleVoteAfterMaintenance | VERIFIED controllato |
| T-016 cleanup e finestra writer/RAM | TestGCIsolatedH1Matrix; TestOfflineGate2OwnedCrashReadonlyRecovery; TestLiveSwitchPostPublicationFailuresRequireSelectedRecovery | VERIFIED in scenari distinti; aggregare manifest e modello astratto, non affermare cleanup concorrente |
| T-015/AU-001 obsolete/applyEpoch/token | TestInstallRechecksAppliedAfterActualWorkerDrain; TestRuntimeInstallInvalidatesWaitersAndOldCompletions; TestLiveSwitchRetainsPostCaptureCommitApplyVoteAndSpeculativeSuffix | VERIFIED nei rispettivi livelli; vecchia completion service testata dopo stop owner per evitare data race |
| T-015 follower arretrato/chunk/termine/ACK | TestChunkOrderingDuplicatesConflictsAndSingleTransferBound; TestRuntimeInstallPartialRetryNewTermAndTimeout; TestOfflineGate2LaggingFollowerLostACKAndTermChange | VERIFIED service/RPC; hash/sessioni/indici controllati in K |
| T-015/T-014 suffisso committed/speculativo e mismatch | TestCombinedRecoveryOnlyCommittedSuffixAndRepeatedFreshState; TestInstallRejectsMismatchWithinCommittedAfterApplyDrain | VERIFIED controllato |
| T-016/T-023 crash uno/tutti e successi client | TestLiveSwitchThreeNodesWritesLaggingFollowerAndAllRestart; TestLiveSwitchChildCrashAfterPublicationInThreeNodeCluster; test processi C | VERIFIED per processi e restart normali/kill nei rispettivi test; non tre kill simultanei nuovi in L |
| T-026/AU-007 picco/riserve/cleanup bloccato | TestCapturedLiveQuotaBoundaryAndBorrowedOwnerValidation; TestGCIsolatedQuotaVariants; TestOfflineGate2HardStateSpeculativeSuffixAndQuota | PARTIAL: contabilità e rifiuti verificati, picco ciclo completo/report ancora aperti |

Un gap concreto rispetto ai modelli originali è confermato da `internal/faultsim/types.go`: ammette storage cutpoint solo wal.header/wal.payload/wal.sync/commit.sync. [fault-injection](fault-injection.md) richiede per T-016 anche SystemCrashModel con sopravvivenze non sincronizzate e namespace; i test process exit B–K mantengono vivo il kernel e non lo sostituiscono. Estendere un modello astratto non richiede né autorizza crash reali del Mac, perdita alimentazione o checker M14.

Non si inventa una nuova suite infinita per mantenere T-015 aperto: i casi letterali hanno prove nominate. Il registro completo T-015/T-016/T-026 resta OPEN/PARTIAL, distinguendo riesame finale dei casi già verificati da nuovo codice mancante (trigger e modello snapshot) e misure mancanti. Nessuna chiusura automatica sulla sola presenza di componenti.

## Sequenza minima per completare M13

1. **Decisione trigger:** approvare/rivedere/rifiutare le otto scelte PROPOSED nel documento compaction-trigger; valori 6 MiB/2.000/30 s restano quelli originali. Non serve una nuova milestone.
2. **Implementazione controllata:** su autorizzazione, stato/tentativo bounded e osservabile nel percorso test, riuso capture G e publisher B; prima sedici unit test contrattuali. Nessuna cancellazione o avvio ordinario.
3. **Evidenze end-to-end:** dopo test isolati, quattro piccoli scenari A–D descritti nel documento trigger; consolidare mapping T-015, testare confini T-016 e modello crash snapshot mancante. Solo processi posseduti e guasti astratti supportati.
4. **Quote e picco M13:** solo su comportamento stabile, errori dataset/code/disco simulato e spazio logico/allocato prima/picco/dopo, includendo residui e cleanup non ammissibile. M15 conserva misure comparative RAM/CPU/latency complete.
5. **Riesame gate e startup supportato:** valutare il sottoinsieme M13 di C-02/C-03 e accettazione T-015/T-016/T-026, quindi autorizzare separatamente il percorso operativo scelto e provarlo. Non dedurre un nuovo comando CLI obbligatorio dalla roadmap; nessuna attivazione autonoma.
6. **Confini successivi:** M14 soltanto con nuovo incarico e prerequisiti soddisfatti; M14 conserva il checker, M15 le misure e M16 la demo nei rispettivi gate. T-026 completo può rimanere aperto per la parte M15 anche con sottoinsieme M13 accettato.

## Verifiche della Fase L e consegna

Solo documentazione modificata. Nessun nuovo trigger, configurazione, goroutine, endpoint, pubblicazione o delete introdotto. Le regressioni esistenti A–K possono cancellare solo le proprie copie sintetiche secondo i test già approvati; nessuna nuova procedura di eliminazione. Gli esiti eseguiti in L, inclusi race/vet/build/fixture, sono registrati nel [documento trigger](milestone-m13-compaction-trigger.md#verifiche-eseguite-in-l). Budget aggiuntivo **0 €**, nessun benchmark, dato reale, cloud o cluster lasciato attivo.

**Fase L: AUDIT COMPLETED — TRIGGER APPROVAL REQUIRED.** Non BLOCKED per assenza Git: la baseline esiste. È l'implementazione del trigger a richiedere la decisione, non l'audit. M13 PARTIALLY COMPLETED; C-01 conformità confermata, C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi OPEN. H.1/J ACCEPTED e I PROPOSED invariati; nessun commit Git o avvio M14.
