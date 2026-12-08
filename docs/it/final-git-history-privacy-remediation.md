# QuorumKV — Bonifica privacy della cronologia Git

[Indice](README.md) · [English](../en/final-git-history-privacy-remediation.md)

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



**REV-014 — HISTORY REMEDIATION BLOCKED — EXACT ISSUE IDENTIFIED.**

`git-filter-repo` non è disponibile tramite Git, PATH o modulo Python; nessun pacchetto offline utilizzabile trovato nei percorsi accessibili controllati. Il mandato vieta contatti esterni: nessun download/installazione online eseguiti. Pertanto nessuna history riscritta o mappa old→new validata; impossibile dichiarare PREPARED o approvare l’aggiornamento remoto. Backup e inventario puntuale completati. Nessun commit, push o force-push.

## Baseline e remoto

Branch `main`; HEAD `483b57953da10189a0f8c2198437b713ff51149b`. Stato iniziale: **210 percorsi** già modificati nella precedente bonifica, inclusi quattro `.DS_Store` rimossi dall’indice e tre nuovi file. Tutto conservato; nessun reset, clean, stash o commit nascosto. Il remoto configurato è `origin`, URL senza credenziali `https://github.com/fabiotomasoni/distributed_kv_db.git`. Il riferimento locale `origin/main` coincide con HEAD e il suo reflog registra `update by push`: prova locale del push precedente, non interrogazione del server.

| Informazione | Esito verificabile |
|---|---|
| Branch/remoto memorizzato | main / origin/main, stesso hash sopra |
| Tag locali / PR ref locali | 0 / 0; non dimostra assenza sul server |
| Visibilità pubblico/privato | UNKNOWN |
| Branch/tag effettivamente pubblicati ora | UNKNOWN; sola main nota dalla cache |
| Protezioni, fork, collaboratori, PR del server | UNKNOWN; nessun servizio contattato |
| Riferimenti privati locali | Due refs/codex con tip tree, non destinati al push; conservati nel backup |

Il divieto di contattare servizi esterni è applicato anche a git ls-remote/API/browser. I comandi remoti sotto sono soltanto per il responsabile in una successiva fase esplicitamente autorizzata. La proposta di repository nuovo senza storia è annullata: il piano mantiene lo stesso origin e riscrive soltanto i riferimenti approvati del repository esistente.

## Inventario dei dati e correzione di classificazione

Confermati i tre riferimenti home nei report e i 17 path temporanei. Individuate inoltre **tre occorrenze del vero percorso del progetto in un test negativo**: la precedente classificazione come home sintetiche generiche era errata. Non sono credenziali, ma sono dati locali reali. Nessun valore privato è riprodotto qui. Il namespace pubblico del modulo e le attribuzioni deliberate degli autori non vengono alterati.

| Posizione / tipo | Occorrenze | Commit contenenti il blob | Prima introduzione | Bonifica minima |
|---|---|---|---|---|
| `internal/raft/live_switch_test.go` | 3 home | 26 | `6ccf643a370d` | Solo tre costanti sulla riga 380; stesso input assoluto non temporaneo neutro, nessun algoritmo/test assertion cambiato. |
| `docs/en/milestone-m14-final-acceptance.md` | 1 machine_temporary | 5 | `3d5e8e0a765e` | Path descrittivo, riga 82. |
| `docs/it/milestone-m14-final-acceptance.md` | 1 machine_temporary | 5 | `3d5e8e0a765e` | Path descrittivo, riga 82. |
| `docs/measurements/final-project-organization-v1.json` | 1 home, 2 machine_temporary | 2 | `0917e0eaaceb` | Metadati clone, righe 53/64/65. |
| `docs/measurements/m15-baseline-v1.json` | 4 machine_temporary | 4 | `a06fa227d2d5` | Quattro metadati path nel JSON monoriga; misure immutate. |
| `docs/measurements/m16-delivery-inventory-v1.json` | 2 home | 3 | `56b3dd738c36` | Dir/GoMod, righe 10/11. |
| `docs/measurements/m16-demo-v1.json` | 9 machine_temporary | 3 | `56b3dd738c36` | Nove path di configurazione nei report selezionati; seed/risultati/digest storici conservati. |
| `.DS_Store` | Finder | 52 | `ded0071a5d99` | Escludere esattamente questo path da tutta la history isolata; non cancellare l’originale fisico. |
| `docs/.DS_Store` | Finder | 52 | `ded0071a5d99` | Escludere esattamente questo path da tutta la history isolata; non cancellare l’originale fisico. |
| `docs/it/.DS_Store` | Finder | 52 | `ded0071a5d99` | Escludere esattamente questo path da tutta la history isolata; non cancellare l’originale fisico. |
| `internal/.DS_Store` | Finder | 47 | `d4a3f673c91b` | Escludere esattamente questo path da tutta la history isolata; non cancellare l’originale fisico. |

Cinque versioni Finder uniche. Due path toolchain standard già segnalati come metadati ambientali restano distinti dai dati personali; non aggiunti alla riscrittura minima senza necessità. Nessun nuovo segreto reale/messaggio Git privato rilevato; nessuna rotazione obbligatoria di credenziali identificata. Autore unico deliberato, nessuna email derivata dal dispositivo o URL remoto con password; nessuna modifica a name/email/date Git prevista.

Gli hash completi e l’elenco dei commit coinvolti per ciascun blob/path sono nell’[evidenza redatta](../measurements/git-history-privacy-remediation-v1.json). Controllati 52 commit e tutti gli oggetti raggiungibili locali, inclusi i tree privati; l’inventario corrente comprende 464 tree e 1630 blob. Reflog/oggetti irraggiungibili sono preservati nel backup, non certificati come riferimenti pubblicabili. Copie esterne non osservate.

## Backup e copie isolate

Backup privato fuori dal progetto/pubblicazione, identificato localmente da `<PRIVATE_BACKUP>`. Copia integrale `.git` + working tree: **1155 file**, digest/contenuti confrontati; HEAD, tutti i riferimenti, indice e 210 modifiche conservati; `git fsck --full --no-reflogs` exit0, nessun object alternate esterno. Directory/eseguibili 0700, file ordinari 0600; manifest privato con hash e mode originari. Nessun percorso privato del backup nei report pubblicabili.

`trial-unrewritten` è una clone locale senza hardlink, pulita al vecchio HEAD, mai riscritta. `expected-working-tree-private` conserva i file correnti non committati e propone soltanto la sostituzione puntuale delle tre costanti del test con `/workspace/quorumkv`; non è una history bonificata e non è pronta al push. Backup completo e payload sensibili di trasformazione restano privati e fuori da Git. Il repository attivo e il suo indice non sono stati riscritti.

## Metodo minimo e stato delle verifiche

La sostituzione globale --replace-text è stata respinta nel preflight: il valore home reale dei report coincide con tre stringhe Go. Preparati payload di sostituzione vincolati ai **sette blob originali esatti** e ai soli path autorizzati; nessuna sostituzione indiscriminata in Go/fixture/protocolli. L’eccezione del test riguarda dati privati, non logica, e va inclusa esplicitamente nella revisione della patch. La copia proiettata supera il test negativo originale.

Quando il tool sarà disponibile, validare la sua interfaccia callback e applicare quei payload nella sola clone, con rimozione dei quattro path Finder. Non è stato inventato/eseguito un callback non verificato per sostituire git-filter-repo. Conservare commit/parent/messaggi/attribuzioni/date non sensibili; verificare il commit-map e la corrispondenza dei tree protetti. La rimozione Finder parte dal primo commit: tutti i 52 identificatori dei commit pubblicabili attuali possono cambiare anche senza cambiamenti al codice. **Nessun nuovo hash generato ora.** Zero commit firmati e zero tag locali; eventuali tag/firme del remoto ancora UNKNOWN. I ref privati refs/codex non devono essere pubblicati.

| Controllo | Esito / limite |
|---|---|
| Backup/digest/fsck | PASS; originale e modifiche conservati. |
| Inventario/collisione | PASS: rilevata e impedita sostituzione globale sui sorgenti. |
| Test proiezione | PASS 2.130s: TestLiveSwitchGuardAndDefaultDisabled; soltanto copia privata, non prova history. |
| git-filter-repo | BLOCKED: strumento non disponibile offline. |
| Riscrittura / commit-map / scan nuova history | NOT RUN / NOT GENERATED. |
| Build, suite completa, vet, race, fixture nella history riscritta | NOT RUN: nessuna copia riscritta esiste. PASS precedenti non sostituiti a questo gate. |
| Licenza/implementazione originale | Invariati; Apache 2.0 e M01–M16 conservate. |
| Documentazione corrente | Nuovi report paralleli e verifica IT/EN eseguita; nessuna conclusione di remoto bonificato. |

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2 go test -p=1 ./internal/raft -run '^TestLiveSwitchGuardAndDefaultDisabled$' -count=1 -v -timeout=30s
```

Prima di ogni push serviranno nella copia realmente riscritta: suite ufficiale completa timeout120s, vet, build darwin/arm64, race mirato, fixture, licenza, README/demo e verifica bilingue; ripetere scan di tutti i nuovi commit/tree/blob/tag/ref pubblicabili, con assenza di tutti i valori privati noti e di qualsiasi versione Finder. Confrontare codice di produzione/fixture/valori sperimentali e tre sole stringhe di test autorizzate contro il tree atteso. TIMEOUT storico namespace90s conservato; nessuna enumerazione massiva aggiunta.

## Completamento successivo: comandi NON eseguiti

**Precondizione bloccante:** rendere disponibile una copia verificata di git-filter-repo tramite artefatto offline affidabile, oppure autorizzare separatamente il suo reperimento. Non è stato installato nulla. Occorre poi completare la prova isolata, mappa commit e tutti i gate sopra. I placeholder seguenti vanno sostituiti da percorsi locali privati; non copiare il backup o i payload in Git.

1. Nel repository attivo, soltanto dopo revisione del pacchetto: registrazione manuale dei documenti. Se si crea un nuovo commit, aggiornare backup/input della prova e rigenerare il commit-map: non applicare una mappa precedente al nuovo HEAD.

```sh
git status --short
git diff --stat
git diff --cached --stat
# Only after review of the exact final package / Solo dopo revisione del pacchetto esatto
git add -u -- .
git add -- docs/it/final-release-security-and-closure.md docs/en/final-release-security-and-closure.md docs/measurements/final-release-check-v1.json docs/it/final-git-history-privacy-remediation.md docs/en/final-git-history-privacy-remediation.md docs/measurements/git-history-privacy-remediation-v1.json
git diff --cached --check
git diff --cached --stat
git commit -m "docs(privacy): record final closure and history remediation review"
```

2. Nella copia riscritta e validata, con rete autorizzata dal responsabile: verificare stesso remoto e assenza di nuove ref. Questa guardia rifiuta qualsiasi avanzamento, branch o tag non inventariato; non disabilitare protezioni. Le PR ref richiedono revisione separata, non push forzato.

```sh
QKV_CLEAN_REPO='<VALIDATED_REWRITTEN_COPY>'
QKV_REVIEW_DIR='<PRIVATE_REVIEW_DIRECTORY>'
QKV_EXPECTED_OLD='483b57953da10189a0f8c2198437b713ff51149b'
cd "$QKV_CLEAN_REPO"
# Restore this exact remote locally if filter-repo removed it; no network here.
if git remote get-url origin >/dev/null 2>&1; then
  git remote set-url origin https://github.com/fabiotomasoni/distributed_kv_db.git
else
  git remote add origin https://github.com/fabiotomasoni/distributed_kv_db.git
fi
git ls-remote --heads --tags origin > "$QKV_REVIEW_DIR/remote-refs.before"
git ls-remote origin 'refs/pull/*' > "$QKV_REVIEW_DIR/pull-refs.before"
python3 - "$QKV_REVIEW_DIR/remote-refs.before" "$QKV_EXPECTED_OLD" <<'CHECK'
import pathlib, sys
rows=pathlib.Path(sys.argv[1]).read_text().splitlines()
assert rows == [sys.argv[2]+'\trefs/heads/main'], 'STOP: remote changed or additional branches/tags require inventory'
CHECK
git for-each-ref --format='%(refname) %(objectname) %(objecttype)' refs/heads/ refs/tags/
git fsck --full
```

3. **Solo dopo approvazione umana esplicita** della mappa old→new, del nuovo SHA main, dei test e del piano privacy della piattaforma. Un unico riferimento, lease sul vecchio SHA esatto: niente --force --mirror, niente --all, niente tag non inventariati. Se il remoto cambia, fermarsi e rifare l’inventario, non sostituire alla cieca il valore atteso.

```sh
# HUMAN APPROVAL REQUIRED. NOT EXECUTED BY THIS AUDIT.
QKV_NEW_MAIN=$(git rev-parse refs/heads/main)
printf '%s\n' "$QKV_NEW_MAIN"
# Review commit-map, scans, tests, branch protection and PR/cache/fork exposure first.
git push --force-with-lease="refs/heads/main:$QKV_EXPECTED_OLD" origin "$QKV_NEW_MAIN:refs/heads/main"
git ls-remote --heads origin refs/heads/main > "$QKV_REVIEW_DIR/remote-main.after"
python3 - "$QKV_REVIEW_DIR/remote-main.after" "$QKV_NEW_MAIN" <<'CHECK'
import pathlib, sys
assert pathlib.Path(sys.argv[1]).read_text().splitlines() == [sys.argv[2]+'\trefs/heads/main']
CHECK
```

4. Verifica server in nuova clone; ripetere scansione e gate. Il solo SHA aggiornato non dimostra eliminazione dei vecchi oggetti dalla piattaforma.

```sh
QKV_VERIFY_DIR='<NEW_REMOTE_VERIFICATION_CHECKOUT>'
git clone --no-tags --single-branch --branch main https://github.com/fabiotomasoni/distributed_kv_db.git "$QKV_VERIFY_DIR"
git -C "$QKV_VERIFY_DIR" fsck --full
# Repeat all-object privacy scan and the documented regression gates in this clone.
```

PR chiuse/aperte, cache, oggetti raggiungibili per SHA, release/tag/fork e cloni possono conservare dati. Il responsabile dovrà verificare con la piattaforma l’eventuale trattamento dei riferimenti/cache residui e con i titolari dei fork/cloni le copie; nessun contatto eseguito dall’agente. Avvisare i collaboratori solo tramite azione umana autorizzata: riclonare, non fare merge/rebase o push di vecchi branch/tag. Tenere backup privato come copia contaminata, mai come remoto da ripubblicare; impedire workflow automatici che reinseriscano vecchi oggetti. Nessuna cancellazione esterna dichiarata.

## Attività residue e verdetto

1. Tool disponibile e verificato; nessun download implicito.
2. Prova git-filter-repo isolata con trasformazioni puntuali, correzione delle tre stringhe test, mappa SHA, scan e regressioni complete.
3. Verifica remota autorizzata e approvazione umana prima dell’unico aggiornamento main; eventuali altri ref richiedono estensione esplicita del piano.

Originale preservato e non riscritto; modifiche precedenti intatte, soltanto questo dossier/evidenza aggiunti. Nessun commit, push, force-push, tag, pubblicazione o modifica della configurazione globale. Costo aggiuntivo **0 €**.

**HISTORY REMEDIATION BLOCKED — EXACT ISSUE IDENTIFIED:** manca git-filter-repo utilizzabile offline; la riscrittura, i nuovi hash e la validazione della nuova history non sono stati eseguiti. Il remoto non è dichiarato bonificato.
