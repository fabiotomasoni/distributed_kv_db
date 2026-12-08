# QuorumKV — Privacy, rilascio e chiusura finale

[Indice](README.md) · [English](../en/final-release-security-and-closure.md)

**REV-015 — QUORUMKV — PROJECT COMPLETED, FINAL RELEASE VERIFIED.**

M01–M16 completate nel perimetro approvato. Le sezioni REV-013/REV-014 sotto conservano gli esiti storici BLOCKED e i vincoli dei mandati precedenti; il mandato operativo successivo ha autorizzato strumenti, commit e aggiornamento selettivo del medesimo remoto.

## Esito operativo verificato

git-filter-repo **v2.47.0**, source `https://github.com/newren/git-filter-repo`, commit `6f79afc8c90c592a3052e6cc53c2ca8907515bca`, SHA-256 `67447413e273fc76809289111748870b6f6072f08b17efe94863a92d810b7d94`; installazione isolata, nessuna dipendenza Go aggiunta.

Riscritti e confrontati **53 commit**, conservando tutti i parent, messaggi, autori, date e mode. Sette blob originali autorizzati: rimossi sei riferimenti home reali, 17 path temporanei del sistema e due path toolchain non necessari (**25 occorrenze nei blob originari**); tre dei riferimenti home erano costanti del test negativo, sostituite con `/workspace/quorumkv` senza modificare logica/assertion. Rimossi quattro path Finder e tutte le cinque versioni storiche. Tree finale uguale al tree atteso; nessun cambiamento a codice produttivo, codec, fixture, misure o policy.

Filtro riproducibile: [history-privacy-filter-v1.py](../../scripts/history-privacy-filter-v1.py), whitelist per SHA originale; verificato byte per byte contro tutti i sette payload realmente applicati. File non autorizzati restituiti invariati; nessuna sostituzione globale. Eseguito nella sola clone privata con git-filter-repo, --no-fetch, --prune-empty never, --prune-degenerate never, --replace-refs delete-no-add, --preserve-commit-hashes, quattro --path espliciti e --invert-paths. Guardia fresh-clone rispettata con clone --no-local; nessun --force sul controllo locale. Mappa completa old→new verificata e conservata nel backup privato, digest nell’[evidenza finale](../measurements/final-history-verification-v1.json).

| Gate | Esito | Durata |
|---|---|---|
| Go suite | PASS | 94.012s |
| Race runtime/Raft/snapshot/checker | PASS | 86.078s |
| Demo M16 D-01–D-09 | PASS | 15.180s |
| vet | PASS | 1.009s |
| build | PASS | 0.539s |
| gofmt | PASS | 0.059s |
| fixtures | PASS | 0.027s |
| m15_statistics | PASS | 0.024s |
| documentation | PASS | 0.093s |
| modules | PASS | 0.007s |

Suite completa senza esclusioni arbitrarie, race con casi snapshot effettivi, checker M14 e demo reale; nessun benchmark nuovo. Model PREFIX non esercitato resta INCONCLUSIVE e History PASS distinto; enumerazione namespace race storica90s resta TIMEOUT. Nessun processo residuo. Licenza Apache 2.0 byte-identica; fixture e tutti i valori sperimentali originali preservati. Comandi esatti, durate e risultati nel JSON evidenza.

Repository GitHub pubblico, unico branch main, zero tag/PR/fork e solo proprietario collaboratore; branch non protetto, nessuna protezione disabilitata. Verifiche API e ls-remote effettuate prima e dopo l’aggiornamento. Push limitato a refs/heads/main con --force-with-lease sul vecchio SHA esatto; nessun altro riferimento modificato. SHA remoto verificato prima del commit documentale conclusivo: `1cc5d1a5cd2aea00af4723bcaf09fc1981902b48`. Il commit documentale successivo è un discendente della medesima storia pulita, verificato con checkout remota nuova prima della consegna.

Nessun percorso privato confermato o Finder nei riferimenti pubblicati controllati. Vecchi cloni, fork esterni e cache/oggetti interni della piattaforma non sono dichiarati cancellati: un force-push non è una cancellazione universale. Nessuna API pubblica di purge indiscriminato usata; esito dell’osservazione degli oggetti storici riportato nell’evidenza. Backup originale e copia precedente della checkout restano privati, mai ripubblicati.

Costo aggiuntivo **0 €**. Nessuna nuova milestone, funzionalità, migrazione, retention o GC runtime. Nessuna certificazione production-ready o fisica.

**Limite osservato della piattaforma:** l’API GitHub restituisce ancora un vecchio blob quando richiesto per SHA. Non è raggiungibile dai branch/tag/PR pubblicati verificati. La bonifica dei riferimenti è verificata; cancellazione delle cache e dello storage interno GitHub non è attestata né ottenuta con il force-push. Nessun contenuto privato è stato copiato nei rapporti.

## Registro storico conservato



**REV-013 — QUORUMKV — FINAL CLOSURE BLOCKED.**

M01–M16 conservano il completamento tecnico approvato. Suite, race, demo e riproducibilità correnti PASS. La chiusura finale richiesta è bloccata dalla presenza di percorsi privati nei commit raggiungibili e dalla necessità di definire il trattamento dei binari Finder storici. Bonifica dei file attuali eseguita; nessuna riscrittura della history autorizzata o effettuata. Nessuna credenziale reale rilevata nei contenuti testuali controllati.

## Baseline e perimetro

Branch `main`; HEAD `483b57953da10189a0f8c2198437b713ff51149b`. Stato iniziale pulito. M16 `56b3dd7`, audit `0917e0e`, adozione Apache 2.0 `483b579` registrati manualmente; ultimi dieci commit verificati. Controllati 465 file inizialmente tracciati, tutti i file testuali e i nuovi file destinati alla consegna. Perimetro: privacy, documentazione, numerazione, metadati e tool d’inventario, senza cambiamenti al database o ai test ufficiali. [Evidenza e lista esatta delle modifiche](../measurements/final-release-check-v1.json).

## Privacy: file attuali e cronologia

Prima della bonifica: 22 riferimenti a percorsi locali in sei file: tre riferimenti a home reale, 17 percorsi temporanei specifici del sistema e due percorsi toolchain locali non necessari. Non riprodotti qui. Tre path di home generici in `internal/raft/live_switch_test.go` sono input sintetici di rifiuto, non percorsi privati: conservati senza modificare il test. Namespace pubblico del modulo e attribuzioni degli autori deliberatamente conservati; nessun indirizzo email derivato dal dispositivo o URL remoto con password rilevato.

| File pubblicabile | Riferimenti bonificati |
|---|---|
| `docs/en/milestone-m14-final-acceptance.md` | 1 |
| `docs/it/milestone-m14-final-acceptance.md` | 1 |
| `docs/measurements/final-project-organization-v1.json` | 3 |
| `docs/measurements/m15-baseline-v1.json` | 4 |
| `docs/measurements/m16-delivery-inventory-v1.json` | 4 |
| `docs/measurements/m16-demo-v1.json` | 9 |

Usati placeholder `<PROJECT_ROOT>`, `<TEMP_DIR>`, `<TOOLCHAIN_ROOT>`; il generatore usa anche `<GO_TOOLCHAIN>`/`<PYTHON_TOOLCHAIN>`. Sono metadati descrittivi nei report selezionati, non file di replay canonici. Controllo strutturale contro HEAD: numeri misurati, risposte, operazioni, seed e digest originali invariati; solo stringhe di path cambiate in M15/M16. I digest storici restano riferiti agli originali non redatti, non al nuovo JSON. Nessuna fixture canonica o trace sorgente riproducibile modificata.

Scansione locale: chiavi PEM private, token comuni, credenziali URL, assegnazioni di password/segreti, path home/temporanei/toolchain, email e reti private; file sensibili non tracciati inventariati senza mostrarne contenuti. Nessun segreto reale confermato; nessuna revoca/rotazione di credenziali richiesta da un ritrovamento. Non è una certificazione contro ogni possibile codifica, entropia o dato nascosto.

Cronologia: tutti gli oggetti raggiungibili da tutti i riferimenti locali: **52 commit, 453 tree e 1424 blob**, circa 18,34 MB; blob testuali letti integralmente, messaggi di tutti i commit controllati, attribuzioni standard esaminate separatamente. Nessun segreto testuale reale rilevato; persistono nei vecchi blob gli stessi tre riferimenti a home e 17 percorsi temporanei privati. I due path toolchain storici sono informazioni ambientali non necessarie, non credenziali. Il controllo non comprende reflog, oggetti irraggiungibili, copie remote o backup esterni.

Binari: quattro `.DS_Store` attuali, cinque versioni uniche nella history. Firma Finder verificata e ricerche ASCII/UTF-16 negative per pattern sensibili; assenza di contenuto privato nell’intero payload binario **INCONCLUSIVE**, non dichiarata PASS. Nessuna dipendenza di sorgenti/config/script: i quattro file esatti sono stati rimossi solo dall’indice con `git rm --cached`; presenza e SHA fisici invariati. `.gitignore` già adeguato. Nessuna pulizia indiscriminata o cancellazione locale. I vecchi blob rimangono nella history.

## Progressivi e date preservate

Sostituiti **581 riferimenti testuali organizzativi**; aggiornato anche **1 frammento di link** basato su data: **582 riferimenti complessivi**. Dodici gruppi di revisioni preesistenti ordinati secondo le evidenze documentali diventano REV-001…REV-012; questo audit è REV-013, successore del massimo già assegnato, non numero calcolato dalla data corrente. Ogni ID identifica un gruppo documentale, non una nuova milestone o decisione. M01–M16, fasi M13, ADR, AC, T, C e NFR invariati. Registro bilingue unico: le ricorrenze dello stesso ID sono riferimenti allo stesso gruppo, non decisioni duplicate.

| ID | Gruppo documentale |
|---|---|
| REV-001 | Design iniziale e inventario |
| REV-002 | Macchina locale, applier e preparazione storage |
| REV-003 | Storage, RPC e primi gate Raft |
| REV-004 | API iniziale |
| REV-005 | Recovery, letture, sessioni e fault |
| REV-006 | Prime fasi snapshot persistenti |
| REV-007 | Installazione, switch e retention isolata |
| REV-008 | Coordinamento offline e proposta trigger |
| REV-009 | Contratto trigger e modello namespace |
| REV-010 | Accettazione operativa e verifica finale |
| REV-011 | Consolidamento delle prove di verifica |
| REV-012 | Chiusure M14–M16 e audit organizzativo |
| REV-013 | Privacy e controllo finale di rilascio corrente |

Preservati testo legale/copyright e mese/anno di Apache 2.0, due date di consultazione bibliografica, versioni esterne, timestamp e date sperimentali nei dati, durate, timeout e intervalli di replay. Non sostituiti timestamp di protocolli/log, fixture o commit. Nel vecchio audit JSON la sola data organizzativa è diventata `document_revision: REV-012`; i risultati sperimentali non sono stati alterati. Nessun riordino strutturale o cambiamento semantico di ADR accettate.

## Licenza, dipendenze e file generati

`LICENSE` Apache 2.0 integrale verificata contro copia canonica locale CUPS: testo coincidente normalizzando whitespace, etichette elenco rese da HTML e punteggiatura del titolo appendice. Nove sezioni e appendice presenti, byte della licenza invariati rispetto a HEAD. Corretto un vecchio avviso “licenza non selezionata” nel README. Nessun NOTICE aggiunto: nessuna nuova dipendenza/contenuto terzo redistribuito che lo richieda è emerso; nessun copyright holder inventato. Modulo unico, standard library Go, nessun modulo esterno e `go.sum` non necessario.

Corretto solo `scripts/inventory-m16.py`: metadati modulo relativi alla checkout, path licenza toolchain neutri e rilevamento della licenza ora presente. Verificati output rigenerato senza path privati e rifiuto di un modulo esterno inatteso. Nessuna modifica alle misure, al carico o al database. L’inventario M16 conservato resta fotografia storica redatta, con digest storici, non manifest corrente di tutti i file dopo questa revisione.

## Test correnti e riproducibilità

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=/tmp/quorumkv-go-cache GOMODCACHE=/tmp/quorumkv-final-release-modcache
go test -p=2 ./... -count=1 -timeout=120s
go vet -p=1 ./...
GOOS=darwin GOARCH=arm64 go build -p=1 ./...
python3 docs/fixtures/verify_canonical_v1.py
python3 scripts/verify-m15-results.py docs/measurements/m15-baseline-v1.json
python3 scripts/demo-m16.py --output /tmp/new-quorumkv-release-demo
python3 scripts/verify-m16-docs.py
```

| Gate | Esito | Durata | Note |
|---|---|---|---|
| Go suite | PASS | 94.038s | Tutti i package, nessuna esclusione arbitraria; elenco/package nel JSON evidenza. |
| Race runtime/Raft/checker | PASS | 78.747s | node/Raft/checker effettivi PASS; snapshot nel primo selettore non aveva match e non è contato come prova. |
| Race snapshot mirato | PASS | 3.166s | Tre test effettivi compaction nonzero, corruzione senza fallback, race unlink/cancel PASS. |
| Demo M16 in checkout separata | PASS | 16.510s | Nove esperimenti PASS; manifest, rete esterna negata e shutdown figli verificati. |
| gofmt / vet / build ARM64 | PASS | gofmt 0.048s; vet 0.178s; darwin_arm64_build 0.392s | Nessuna modifica Go necessaria; exit0. |
| Fixture / M15 / inventario | PASS | canonical_fixtures 0.021s; m15_recomputation 0.019s | Vettori, statistiche e metadati ricontrollati; nessun nuovo benchmark. |
| Namespace race storico | TIMEOUT | 90s | Conservato, non rieseguito. |
| Model CLI PREFIX | INCONCLUSIVE | — | Proprietà non esercitata; History PASS distinto. |
| Privacy binari storici | INCONCLUSIVE | — | Ricerca pattern non equivale a decodifica/certificazione completa. |

Comandi race esatti, durate, exit code e package conservati nel JSON evidenza. Primo filtro ancorato `TestM16.*|TestM14ManagedFinalClosure|TestM15ManagedLifecycleResources|TestCompactionTrigger.*|TestExecution.*` più i casi history/CLI elencati nell’evidenza; timeout 90s. Secondo filtro esatto `TestIsolatedCompactionRepeatedNonzeroBaseAndImmutableGenerations|TestGCIsolatedMutationAtUnlinkAndCancellation|TestCompactedGenerationCorruptionNeverFallsBackOrRepairsSource`, timeout 30s. Nessuna enumerazione namespace massiva sotto race; il TIMEOUT storico non diventa PASS.

Copia Git locale separata senza hardlink, con esatti file candidati non ancora committati: build di tutti i package, test config/codec, fixture, documentazione e demo PASS, senza dipendenze dal percorso di sviluppo originale. Non dichiarata checkout pulita di un commit finale inesistente: il commit candidato deve essere fatto dal responsabile. Fixture/config/script operano dalla root; Go 1.27.4 darwin/arm64, macOS 27.2.1, ambiente M5/32 GB dichiarato. Nessuna configurazione globale modificata. Dataset sintetici, al massimo tre nodi per esperimento, budget 0 €, nessun cloud/container o stress prolungato.

Manifest demo, dettaglio nove esperimenti e replay completo conservati in output locale privato previsto; solo sintesi non sensibile nel repository. Testare da checkout nuova non garantisce identico scheduling dei processi. Cleanup usa soltanto figli registrati, stop/wait, diagnosi offline managed; censimento OS finale controllato separatamente. Temporanei privati previsti e rigenerabili, non prerequisiti distribuiti.

## File modificati e stato finale

Lista esatta per file con motivazione nel JSON evidenza: documentazione IT/EN/README per progressivi, un link di ancoraggio, due report M14 e quattro JSON per path metadata, generator inventario per privacy/licenza, indici per lo stato finale; due nuovi report e un nuovo JSON conclusivo. Quattro rimozioni dall’indice già staged; gli altri cambiamenti restano al responsabile. `.gitignore` e LICENSE invariati. Nessuna modifica a sorgenti Go, test ufficiali, fixture canoniche, Raft/WAL/snapshot/recovery/API/GC/fencing; nessuna cancellazione locale, commit, push, tag o pubblicazione.

## Blocchi e sole attività residue

| Priorità / requisito | File o componente | Evidenza | Gravità | Intervento minimo | Verifica conclusiva |
|---|---|---|---|---|---|
| P0 — privacy history | Git: sei file sopra e cinque versioni Finder | Path privati confermati nei commit; payload binari non certificati | Bloccante per la pubblicazione richiesta, non difetto del database | Responsabile autorizza trattamento della history: bonifica separata oppure consegna di snapshot senza history con perimetro esplicito; valutare/escludere i vecchi binari. Audit non riscrive commit | Scansione del materiale realmente destinato alla distribuzione senza dati privati non autorizzati; nuova history completa se scelta la bonifica |
| P1 — registrazione finale | Pacchetto di revisione corrente | Modifiche finali non committate per mandato | Amministrativa, dopo P0 | Revisione e commit manuale del responsabile | Stato pulito e checkout della revisione finale verificabile |
| P2 | Nessun nuovo sviluppo necessario | M01–M16 tecnicamente concluse | Non bloccante | Nessuna nuova feature/milestone proposta | Non applicabile |

Nessuna rotazione obbligatoria di credenziali identificata: se la revisione dei binari trovasse un segreto, revoca/rotazione precede la pubblicazione e la rimozione dal working tree non basta. Nessuna dichiarazione di sicurezza assoluta, recuperabilità totale, certificazione hardware/APFS o production readiness. La licenza non autorizza a esporre dati privati.

**QUORUMKV — FINAL CLOSURE BLOCKED. QuorumKV non può ancora essere dichiarato concluso per i seguenti blocchi verificati: esposizione storica dei percorsi privati e trattamento non risolto dei metadati binari nella history.** Resta poi il commit manuale, distinto dai requisiti tecnici. Costo aggiuntivo **0 €**.
