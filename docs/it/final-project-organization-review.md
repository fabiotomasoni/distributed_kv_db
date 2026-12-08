# QuorumKV — Audit finale: organizzazione e completamento del progetto

[Indice](README.md) · [English](../en/final-project-organization-review.md)

**REV-013 — QUORUMKV — FINAL CLOSURE BLOCKED:** requisiti tecnici M01–M16 verificati e licenza Apache 2.0 adottata; privacy della history ancora da risolvere. [Controllo finale](final-release-security-and-closure.md).

REV-012. **A tecnico: READY. B organizzativo: READY WITH MINOR ACTIONS. C consegna: READY WITH MINOR ACTIONS.** Nessun P0. Una sola attività obbligatoria residua, amministrativa: revisione e registrazione Git manuale di questo audit e delle piccole correzioni. M01–M16 tecnicamente concluse nei perimetri approvati; nessuna nuova milestone o funzionalità richiesta.

## Baseline e integrità

Branch `main`, HEAD `56b3dd738c36837f8876da4de7aeed33de377007` (`test(demo): complete M16 final acceptance`). `git status --short` iniziale vuoto; letti gli ultimi 10 commit e la sequenza completa. M16 già registrata manualmente, dopo M15 `a06fa22`; le revisioni incrementali M13/M14 sono antenati coerenti, non milestone mancanti. Nessuna modifica locale preesistente. Stato finale sporco soltanto per i file documentali/indice, `.gitignore` ed evidenza di questo audit; elenco esatto nell’[evidenza audit](../measurements/final-project-organization-v1.json). Nessun commit/push/tag/reset/clean o cancellazione automatica.

Baseline: 461 file tracciati, 221 file Go, 126 file test Go, 22 package interni, tre comandi. Quattro `.DS_Store` erano già tracciati: conservati; esclusione aggiunta impedisce nuovi ingressi ma non rimuove quelli storici. Nessun binario, WAL, snapshot operativo, CURRENT/STATE/LOCK, log o bytecode tracciato rilevato. Scansione locale dei pattern chiave privata/token comuni negativa; nessun campo authorization/password/token/secret nelle evidenze misurate. Client ID, payload, PID, percorsi temporanei e hardware nei report sono dati sintetici/provenienza dichiarata. Scansione euristica, non certificazione di assenza di ogni segreto o metadato privato.

## Componenti e artefatti

| Area | Scopo, dipendenze e valutazione |
|---|---|
| `cmd/` | quorumkv: server/managed; quorumkv-sim: scenario/replay; quorumkv-check: checker. CLI sottili; librerie interne e stdlib. |
| `statemachine`, `applier`, `committed` | Semantica KV, singolo worker/ownership, replay e sessioni v2 separati. Test diretti, backlog e modelli indipendenti. |
| `storageformat`, `storagefs`, `wal` | Codec senza stato, primitive Darwin/APFS, log/hard state. Test canonici/errori; niente migrazione o garanzie fisiche nuove. |
| `raft`, `config`, `peerprotocol`, `transport` | Core ad eventi, config statica e adapter HTTP. Build/go list senza cicli import; owner seriale e Sync prima degli output dipendenti. |
| `node`, `server`, `clientapi` | Lifecycle, ingresso managed e HTTP separati da decisioni Raft; nessuna superficie CLI per fault/clock test-only. |
| `snapshot`, `snapshotinstall`, `managedfs` | Cattura/pubblicazione, trasferimento e proprietà/fencing; un esecutore H.1 riusato. GC solo offline e managed. |
| `diagnostics`, `checktrace`, `safetycheck`, `faultsim`, `strictjson` | Osservazioni limitate, oracle/checker indipendenti e modelli fault, parsing rigoroso. Non un secondo runtime di produzione. |
| `scripts/`, `examples/` | 7 script: misure/verificatori/demo/offline; 8 esempi JSON/profilo locale. ROOT risolto dal file, nessun /Users hardcoded indispensabile. |
| `docs/fixtures/`, `docs/measurements/`, `docs/{it,en}/` | Fixture canoniche versionate, campioni M15 e sintesi M16; specifiche/ADR/report storici. Ripetizione storica intenzionale, non duplicazione da rimuovere automaticamente. |

Sorgenti e fixture restano nel repository. Trace native, database sintetici, log e binari sono output temporanei rigenerabili con comandi/seed. L’inventario M16 è una fotografia storica della sua consegna, non un hash manifest aggiornato di questo audit; non è stato riscritto. I percorsi temporanei nelle prove non sono prerequisiti della build. Non emergono refactoring o riorganizzazioni strutturali necessari.

## Milestone: obiettivo, prova e cronologia

Ogni riga è VERIFIED nel proprio perimetro originale, con test e relazione collegati; il commit è un riferimento concreto nella storia, non sempre l’unico commit della milestone. I sottoinsiemi iniziali dipendono dai gate successivi, tutti arrivati alla chiusura M16.

| ID | Obiettivo / fonte finale | Git | Test effettivi / criterio |
|---|---|---|---|
| M01 | [KV deterministica / deterministic KV](milestone-m01.md) | `e131688` | [T-008/T-009](../../internal/statemachine/machine_test.go) |
| M02 | [Ownership/applier](milestone-m02.md) | `9a73963` | [T-008/T-018](../../internal/applier/lifecycle_test.go) |
| M03 | [WAL/recovery locale / local](milestone-m03.md) | `79d24f0` | [T-013](../../internal/wal/store_test.go) |
| M04 | [Configurazione/RPC / Configuration/RPC](milestone-m04.md) | `05898d7` | [T-001/T-002/T-003/T-029](../../internal/node/m04_test.go) |
| M05 | [Elezioni/heartbeat / Elections/heartbeat](milestone-m05.md) | `19703fd` | [T-004/T-005](../../internal/raft/simulation_test.go) |
| M06 | [Replica/conflitti / Replication/conflicts](milestone-m06.md) | `937ec79` | [T-006](../../internal/node/m06_test.go) |
| M07 | [Commit/apply](milestone-m07.md) | `be097f4` | [T-007/T-008](../../internal/node/m07_test.go) |
| M08 | [HTTP/client](milestone-m08.md) | `6e30675` | [T-009/T-012](../../internal/clientapi/contract_test.go) |
| M09 | [Runtime/process recovery](milestone-m09.md) | `4062142` | [T-014/T-018/T-023](../../internal/node/m09_test.go) |
| M10 | [GET nel log / Logged GET](milestone-m10.md) | `3dd071a` | [T-019/T-009](../../internal/node/m10_test.go) |
| M11 | [CAS/sessioni / CAS/sessions](milestone-m11.md) | `18a2932` | [T-010/T-011/T-012](../../internal/node/m11_test.go) |
| M12 | [Fault/replay/diagnostica / diagnostics](milestone-m12.md) | `dbafd18` | [T-017/T-020/T-028](../../internal/faultsim/runner_test.go) |
| M13 | [Snapshot/compaction/GC offline/fencing](milestone-m13-operational-closure.md) | `3d5ea00` | [T-015/T-016/T-026](../../internal/node/managed_operational_test.go) |
| M14 | [Checker indipendente / Independent checker](milestone-m14-final-acceptance.md) | `3d5e8e0` | [T-021/T-022/T-024/T-030/T-031](../../internal/node/m14_closure_test.go) |
| M15 | [Misure limitate / Bounded measurements](milestone-m15-acceptance.md) | `a06fa22` | [T-025/T-026](../../internal/node/m15_resources_test.go) |
| M16 | [Demo/revisione/consegna / Demo/review/delivery](milestone-m16-acceptance.md) | `56b3dd7` | [T-027/T-032/T-031](../../internal/node/m16_partition_test.go) |

## Registro completo dei requisiti

Inventario normativo: 20 FR + 12 NFR, 32 AC e 32 test primari. Fonti: [requisiti](requirements.md), [criteri](acceptance-criteria.md), [matrice](traceability.md), [catalogo test](testing-strategy.md). Tutte le righe seguenti VERIFIED nel dominio approvato. PARTIAL/BLOCKED: nessun requisito obbligatorio residuo dimostrato; NOT APPLICABLE non usato per chiudere requisiti. FUTURE IMPROVEMENT si applica soltanto alle estensioni escluse sotto. La colonna prova è un punto d’ingresso concreto; la relazione include gli altri sottocasi e limiti.

| ID / stato | AC / T | Implementazione e prova | Relazione / limite |
|---|---|---|---|
| FR-001 VERIFIED | AC-001 / T-001 | `config`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): startup/identity |
| FR-002 VERIFIED | AC-002 / T-002 | `config`; [test](../../internal/config/session_profile_test.go) | [M04](milestone-m04.md): static 3 |
| FR-003 VERIFIED | AC-003 / T-003 | `peerprotocol, strictjson, transport`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): JSON/size/identity |
| FR-004 VERIFIED | AC-004 / T-004 | `raft, wal`; [test](../../internal/raft/simulation_test.go) | [M05](milestone-m05.md): 20 seeds |
| FR-005 VERIFIED | AC-005 / T-005 | `raft`; [test](../../internal/raft/simulation_test.go) | [M05](milestone-m05.md): 100 heartbeat rounds |
| FR-006 VERIFIED | AC-006 / T-006 | `raft, wal`; [test](../../internal/raft/replication_simulation_test.go) | [M06](milestone-m06.md): prefix/conflict/restart |
| FR-007 VERIFIED | AC-007 / T-007 | `raft, wal`; [test](../../internal/raft/commit_simulation_test.go) | [M07](milestone-m07.md): current-term quorum |
| FR-008 VERIFIED | AC-008 / T-008 | `applier, committed`; [test](../../internal/raft/application_test.go) | [M07](milestone-m07.md): backlog/ghost/replay |
| FR-009 VERIFIED | AC-009 / T-009 | `clientapi`; [test](../../internal/clientapi/contract_test.go) | [M10](milestone-m10.md): absent/empty/delete/GET |
| FR-010 VERIFIED | AC-010 / T-010 | `statemachine, clientapi`; [test](../../internal/node/m11_test.go) | [M11](milestone-m11.md): concurrent CAS |
| FR-011 VERIFIED | AC-011 / T-011 | `committed, applier`; [test](../../internal/committed/sessions_test.go) | [M11](milestone-m11.md): v2 / 1024 / no eviction |
| FR-012 VERIFIED | AC-012 / T-012 | `clientapi, raft`; [test](../../internal/node/m11_test.go) | [M11](milestone-m11.md): unknown / retry / original index |
| FR-013 VERIFIED | AC-013 / T-013 | `wal, storagefs`; [test](../../internal/wal/store_test.go) | [M03](milestone-m03.md): Sync / cuts / M05–M14 integration |
| FR-014 VERIFIED | AC-014 / T-014 | `wal, node`; [test](../../internal/node/m09_test.go) | [M09](milestone-m09.md): committed only / M13 snapshot |
| FR-015 VERIFIED | AC-015 / T-015 | `snapshot, snapshotinstall, node`; [test](../../internal/node/m13_install_test.go) | [M13](milestone-m13-operational-closure.md): chunks / term / epoch / sessions |
| FR-016 VERIFIED | AC-016 / T-016 | `snapshot, managedfs`; [test](../../internal/faultsim/namespace_closure_test.go) | [M13](milestone-m13-operational-closure.md): AC16-01/02/03 / finite / fail-closed |
| FR-017 VERIFIED | AC-017 / T-017 | `diagnostics, clientapi`; [test](../../internal/node/m12_test.go) | [M12](milestone-m12.md): redacted status/logs |
| FR-018 VERIFIED | AC-018 / T-018 | `node, server, applier`; [test](../../internal/server/process_test.go) | [M09](milestone-m09.md): drain / 5s / unknown |
| FR-019 VERIFIED | AC-019 / T-019 | `raft, clientapi`; [test](../../internal/node/m10_test.go) | [M10](milestone-m10.md): new isolated GET / exact slot |
| FR-020 VERIFIED | AC-020 / T-020 | `faultsim`; [test](../../internal/faultsim/runner_test.go) | [M12](milestone-m12.md): seed / manifest / bounded models |
| NFR-001 VERIFIED | AC-021 / T-021 | `safetycheck, checktrace`; [test](../../internal/safetycheck/schedules_test.go) | [M14](milestone-m14-final-acceptance.md): 15 schedules + actual managed chain |
| NFR-002 VERIFIED | AC-022 / T-022 | `safetycheck`; [test](../../internal/safetycheck/history_test.go) | [M14](milestone-m14-final-acceptance.md): 20 histories / <=12 ops / counterexample |
| NFR-003 VERIFIED | AC-023 / T-023 | `wal, node, snapshot`; [test](../../internal/node/m13_process_test.go) | [M14](milestone-m14-final-acceptance.md): process crash / recoverable majority |
| NFR-004 VERIFIED | AC-024 / T-024 | `raft, node`; [test](../../internal/node/m14_acceptance_test.go) | [M14](milestone-m14-final-acceptance.md): healthy local stabilization / 3s target |
| NFR-005 VERIFIED | AC-025 / T-025 | `scripts, clientapi`; [test](../../internal/node/m15_resources_test.go) | [M15](milestone-m15-acceptance.md): 9 windows / no saturation SLO |
| NFR-006 VERIFIED | AC-026 / T-026 | `statemachine, applier, wal, snapshot`; [test](../../internal/node/m15_resources_test.go) | [M15](milestone-m15-acceptance.md): logical/queue/disk + sampled RAM/CPU |
| NFR-007 VERIFIED | AC-027 / T-027 | `docs, scripts`; [test](../../scripts/verify-m16-docs.py) | [M16](milestone-m16-acceptance.md): IDs/links/examples + semantic review |
| NFR-008 VERIFIED | AC-028 / T-028 | `faultsim`; [test](../../internal/faultsim/review_test.go) | [M12](milestone-m12.md): fake clock / storage / replay |
| NFR-009 VERIFIED | AC-029 / T-029 | `build, storagefs`; [test](../../internal/node/m04_test.go) | [M04](milestone-m04.md): darwin/arm64 only |
| NFR-010 VERIFIED | AC-030 / T-030 | `config, strictjson, storagefs`; [test](../../internal/node/m14_acceptance_test.go) | [M14](milestone-m14-final-acceptance.md): loopback / permissions / hostile input |
| NFR-011 VERIFIED | AC-031 / T-031 | `scripts, node`; [test](../../internal/node/m14_acceptance_test.go) | [M16](milestone-m16-acceptance.md): external-network denial / D-01–D-09 |
| NFR-012 VERIFIED | AC-032 / T-032 | `scripts, go.mod`; [test](../../scripts/inventory-m16.py) | [M16](milestone-m16-acceptance.md): no external modules / EUR0 |

C-01/OQ-05 VERIFIED: fixture/codec/v2/config (M03/M04/M11/M13). C-02/OQ-01 VERIFIED nel contratto locale Darwin/APFS e percorso managed (M13 operativo): non certificazione hardware. C-03 VERIFIED nei gate backlog M07, read M10, sessioni M11, handoff M13 e checker M14. Le etichette CONDITIONALLY READY nelle relazioni anteriori sono storiche. ADR-005/ADR-010: H.1 accettata in H.3, J ratificata in K e OP-M13-01/02 accettate; proposte I sulla GC runtime restano PROPOSED. Stati originari Proposed di altri ADR non ratificati dall’audit.

**Precisazione AC-016:** AC16-01/02/03 ratificate e [report multi-asse](milestone-m13-ac016-acceptance-reporting.md) distinguono safety, P1-material, P1-final e P2. Le 66 cut/1788 immagini non dimostrano recuperabilità totale né selezione automatica di B; CRC-A13 è fail-closed. Nessun aggiornamento arbitrario del criterio per dichiarare PASS. [Chiusura operativa](milestone-m13-operational-closure.md) e [prova finale finita](milestone-m13-final-acceptance.md) definiscono la qualificazione approvata.

## Build, demo e quality gate

Go 1.27.4 darwin/arm64, host macOS 27.2.1, MacBook Pro M5/32 GB dichiarati. Modulo unico, solo standard library, nessun `require` esterno: `go.sum` assente perché non necessario. Python 3 standard library/Git/strumenti macOS documentati per demo e prove, non servizi runtime. Nessun account, cloud, container, pagamento o segreto esterno richiesto; la permission managed è generata localmente da init, conservata privatamente e ruotata, non preinstallata.

Clone locale pulita di HEAD senza hardlink: status vuoto, build di tutti i package, controllo documenti/fixture e grafo moduli PASS. Nessuna dipendenza da file personali o output storici. L’audit corrente cambia solo documenti e ignore; i sorgenti compilati coincidono con HEAD. Go ha inizialmente segnalato una scrittura cache negata dal contenimento, pur con exit0: build ricontrollata senza warning con cache moduli temporanea esplicita, senza cambiare configurazione utente.

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=/tmp/quorumkv-go-cache GOMODCACHE=/tmp/quorumkv-final-audit-modcache
go test -p=2 ./... -count=1 -timeout=120s
go vet -p=1 ./...
GOOS=darwin GOARCH=arm64 go build -p=1 ./...
go test -race -p=1 ./internal/node ./internal/safetycheck ./cmd/quorumkv-check -run '^(TestM16.*|TestM14ManagedFinalClosure|TestM15ManagedLifecycleResources|TestExecution.*|TestHistoryFirstCompletedUnknownAndReduction|TestHistoryUnknownMayBeRequiredByLaterRead|TestDetailedAndExecutionDiagnosticInputs|TestSavedManifestReadOnlyAndInconclusiveExit|TestInvalidCheckerInput)$' -count=1 -timeout=75s
python3 docs/fixtures/verify_canonical_v1.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
python3 scripts/verify-m16-docs.py
```

| Gate | Esito e perimetro |
|---|---|
| Go suite | PASS: intera suite, nessuna esclusione; test helper esplicitamente inattivi non contati come casi autonomi. |
| Race mirato / targeted | PASS: node 26.292s; safetycheck 30.710s; checker CLI 10.756s. |
| gofmt / vet / ARM64 build | PASS: nessun file gofmt, vet exit0, build exit0. |
| Fixture / M15 | PASS: vettori canonici e ricalcolo nove finestre, nessun benchmark ripetuto. Parser/recovery effettivi nella suite Go. |
| Checkout / moduli / processi | PASS: clone pulita, solo modulo principale, nessun nodo/test residuo nel censimento finale. |
| IT/EN | PASS: verifica finale interi alberi, link locali/ID/esempi e revisione semantica dei documenti cambiati. |
| Demo M16 | PASS storico recente: nove esperimenti, 14.475s; non ripetuta inutilmente. |
| Enumerazione namespace race | TIMEOUT storico 90s conservato; non rieseguito. |
| CLI modello / evidenza assente | INCONCLUSIVE atteso per PREFIX non esercitato / input incompleto; History PASS distinto. Negativi checker FAIL attesi, non difetti produttivi. |

Demo riproducibile con `python3 scripts/demo-m16.py --output /tmp/new-quorumkv-demo` da una checkout Git e output nuovo: compila, avvia al massimo tre nodi, nega rete esterna, conserva manifest e risultati, ferma/attende i figli. [M16](milestone-m16-acceptance.md) distingue socket, processi recovery e modello; osservare JSON/log e non promuovere unknown/INCONCLUSIVE a successo. Il README ora collega preparazione/config/auth privata/terminali, API del leader, arresto/restart e diagnosi; manutenzione soltanto col [runbook managed](milestone-m13-operational-closure.md). Conservare artefatti per ispezione; rimozione manuale solo dell’output sintetico scelto dopo verifica dei processi, mai directory sconosciute.

## Correzioni, documentazione e limiti

Correzioni applicate: README con quick start/build/demo e percorsi API/cluster operativo; timeout suite obsoleto 30s sostituito col comando M16 120s (la suite snapshot nativa corrente richiede 39.426s). Note di lettura corrente in overview/architettura/requisiti/criteri/matrice/test/guida/demo, senza cancellare la storia. Indice ADR chiarisce ratifiche H.1/J/OP e proposta I separata, senza ratificarla. Indici IT/EN/shared collegano il dossier. `.gitignore` aggiunge solo Finder/bytecode. Nessun codice, test ufficiale, fixture, policy o report storico di accettazione modificato.

Controllati README/overview/architettura, installazione/avvio/config/API/errori/recovery/snapshot/compaction/manutenzione/sicurezza/test/misure/demo/troubleshooting: esistono specifiche e runbook collegati, con limiti storici espliciti. Nessun link Markdown locale assoluto rilevato; path temporanei nei report sono provenienza, non requisiti. Parità tecnica automatica non certifica traduzione esterna o rendering Mermaid; tre equivalenze storiche di placeholder M13 restano eccezioni esplicite del verifier.

Invarianti operativi conservati: IP loopback espliciti; gruppo statico 3 e quorum 2; v1/v2 separati, nessuna migrazione; CURRENT unica autorità, niente fallback B; compaction pubblica prima dello switch, mappe non riavvolte; GC runtime disabilitata. GC offline H.1 su home managed creata dal prodotto, tre nodi completamente drenati/lock/lease/provenienza verificati; A/B protetti e G eleggibile solo con copertura integrale; fencing durevole e permission ruotata prima di ripartenza esplicita. File/root sconosciuti o errori incerti: rifiuto/quarantena, niente auto-resume o rimozione manuale marker. Nessuna autentificazione contro il proprietario malevolo, alta disponibilità fisica, garanzia APFS universale o prova formale generale. Risorse M15 sono campioni, non capacità di saturazione o picchi fisici esatti.

Licenza di progetto non selezionata: OQ-04 riserva la scelta al responsabile prima di pubblicazione/distribuzione pubblica. Nessun LICENSE inventato né pubblicazione eseguita. Licenze Go/Python e assenza moduli esterni inventariate in M16; strumenti non redistribuiti. Consegna tecnica/accademica locale pronta con limiti dichiarati, non certificazione produttiva.

## Che cosa manca esattamente

| Priorità | Attività mancante | Perché è necessaria | Bloccante? | Intervento minimo | Verifica conclusiva |
|---|---|---|---|---|---|
| P0 | Nessuna | Nessun obbligo tecnico contraddetto dalle prove | No | Nessuno | Gate sopra |
| P1 | Registrare manualmente audit e correzioni | Consegna finale riproducibile da una revisione pulita | Sì, per chiusura organizzativa; non tecnica | Responsabile rivede i file elencati nell’evidenza e crea il commit finale | git status --short vuoto e commit contenente dossier/correzioni |
| P2 | Decidere licenza se si pubblica | OQ-04: condizione prima di distribuzione pubblica | Solo se si decide di pubblicare | Scelta del responsabile, poi LICENSE coerente; nessuna pubblicazione ora | Decisione esplicita prima della distribuzione |
| P2 | Rimuovere eventualmente i quattro .DS_Store tracciati | Metadati Finder non necessari al sorgente | No | Pulizia manuale facoltativa; audit non elimina file | Nessun sorgente/fixture rimosso; nuove aggiunte ignorate |

Ordine/dipendenze: la sola P1 viene dopo la revisione del dossier e delle evidenze; tutti i file coinvolti sono elencati nell’evidenza audit. Completamento in un unico intervento manuale, senza nuovo sviluppo o nuovo ciclo di milestone. Le P2 non dipendono dalla chiusura tecnica e non impediscono READY; la licenza diventa condizione prima di una pubblicazione futura. I log di audit/clone sono temporanei previsti e rigenerabili, non file locali indispensabili; digest/esiti conservati nel repository. Budget aggiuntivo **0 €**. HEAD finale invariato, modifiche lasciate al responsabile.

**Per concludere QuorumKV manca esattamente 1 attività obbligatoria: registrare manualmente il pacchetto di audit finale. Nessun requisito tecnico M01–M16 resta aperto nel perimetro approvato.**
