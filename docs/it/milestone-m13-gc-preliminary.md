# M13 Fase H — Pianificazione GC in sola lettura e gate retention

[Indice](README.md) · [English](../en/milestone-m13-gc-preliminary.md)

**29 novembre 2026 — Fase H: BLOCKED all'esecuzione; pianificatore non distruttivo implementato e verificato. M13 complessiva: PARTIALLY COMPLETED. M14 NOT STARTED.** Revisione iniziale pulita `6ccf643`. Nessun commit Git.

## Scope, revisione G e decisione autorizzativa

La [roadmap](implementation-roadmap.md) assegna generazioni snapshot, installazione, compaction e sottoinsiemi T-015/T-016/T-026 a M13; M14 mantiene checker generale indipendente. Rivisti roadmap nelle due lingue, [pre-M13](pre-m13-review.md), Fasi [A](milestone-m13-preliminary.md), [B](milestone-m13-persistence.md), [C](milestone-m13-runtime-recovery.md), [D](milestone-m13-compaction-preliminary.md), [E](milestone-m13-installsnapshot-preliminary.md), [F](milestone-m13-installsnapshot-runtime.md), [G](milestone-m13-live-switch.md), piano GC, ADR-005/ADR-010, v2 canonico, CURRENT, filesystem, WAL/recovery, writer/lettori e proprietà trasferimenti.

In ingresso C-01/OQ-05 confermato; C-02/OQ-01 e C-03 complessivamente CONDITIONALLY READY; T-015/T-016/T-026 completi aperti. G ha evidenze limitate switch/replica conservando tutti i file sorgenti; esplicitamente non prova deletion safety.

**Decisione precedente al codice: pianificatore autorizzato; esecutore non autorizzato senza decisione retention definita.** L'incarico permette espressamente solo pianificatore non distruttivo se mancano decisioni fondamentali. Il prerequisito GC di G richiede ADR/incarico approvato che definisca generazioni eleggibili e minimo di sorgenti recuperabili/installabili conservate; nessuna regola numerica/età scelta. ADR-005 e ADR-010 ribadiscono politica retention approvata ed evidenze indipendenti unlink/fsync/crash. Questo incarico H richiede policy approvata e vieta di inventarla; non fornisce quella mancante.

Il precedente procedimento storage “solo dopo eliminare la generazione precedente” specifica ordine necessario dopo pubblicazione, non eleggibilità sufficiente, last-known-good, retention sorgenti o rilascio riferimenti. Analogamente “temporanei rimovibili dopo validazione” non è protocollo abbandono/pin. Queste frasi non superano prerequisito retention irrisolto esplicito di G. **Nessuna regola TTL/conteggio/pressione disco introdotta; nessun file autorizzato all'eliminazione.** Completare pianificatore consentito non risolve gate esecuzione.

## Componenti e modifiche effettive

Creati `internal/snapshot/gc_plan.go` e `internal/snapshot/gc_plan_test.go`. Nessun sorgente produzione esistente o avvio/service/trasporto/writer/pin runtime modificato. Funzioni Go interne pubbliche InspectGC e RevalidateGC sono strumenti dormienti di sola lettura, limitati a root temporanee APFS locali private; nessun ingresso CLI/HTTP, trigger automatico, esecutore, API unlink, formato persistente, migrazione, fixture o dipendenza nuova.

InspectGC restituisce GCPlan strutturato: generazione osservata; identità root/file device/inode/mode/size/modifica; digest file completi IDENTITY/CURRENT; inventario noto completo e limitato; indici/hard state/checkpoint/sequence fisica delle generazioni; digest stato committed logico completo; archi dipendenze, motivi conservazione, blocchi irrisolti, potenziali elementi condizionali e checksum osservazione. **AuthorizedDeletes sempre vuoto.** Potenziale significa prerequisiti non provati, mai permesso eseguibile.

Aggiornati solo indici bilingui pertinenti, storage/formati/architettura/replica/fault/testing/criteri/tracciabilità/sviluppo/roadmap/ADR e questi due report. Relazioni storiche mantengono perimetro della rispettiva fase.

## Grafo dipendenze e modello storage reale

CURRENT è unico manifest checksummed autorevole e riferisce gen-N con snapshot/hash/base. IDENTITY vincola nodo/cluster/config v2; LOCK è inode cooperativo stabile, la cui presenza non prova chi lo possieda. Generazione contiene esattamente snapshot e wal, non segmenti WAL fisici separati o manifest storici per generazione. WAL contiene termine/voto locali correnti, sequence fisica, checkpoint commit, suffisso contiguo e speculative. Nome o numero generazione precedente da soli non provano eliminabilità.

Pianificatore registra archi CURRENT→generazione selezionata→snapshot/WAL. CURRENT.tmp valido ha arco separato **intento non pubblicato, non autorità**; target protetto. gen-N.tmp riconosciuto resta evidenza incompleta/non pubblicata anche con due file validi; nessuna selezione generazione massima/fallback. File/directory sconosciuti, nomi non canonici, figli extra, control corrotti/mancanti, snapshot/WAL danneggiati e riferimenti irrisolti conservati e bloccano analisi utile di eleggibilità.

Riferimenti sintetici dichiarati distinguono writer, reader, InstallSnapshot, recovery, retention e publication. Aggiungono motivi/archi di protezione a generazioni/file. Kind/target ignoti bloccanti. Generazione attiva conserva sempre immagine, hard state, suffisso committed e **speculativo**. Generazione non selezionata con base/commit/ultimo indice successivi a CURRENT riceve motivo storia non coperta, non candidatura basata sull'età. Altre generazioni valide non selezionate senza riferimenti possono apparire soltanto come potenziali condizionali con retention, prova inclusione storia committed/suffisso, rivalidazione riferimenti coordinata e protocollo eliminazione/fsync approvato ancora richiesti.

## Retention e riferimenti: evidenze e assenze

**Non esiste policy retention approvata sufficientemente definita** da applicare. Comportamento corrente conserva tutto in attesa della decisione: risultato conservativo, non nuova regola retention permanente inventata. Nessun minimo generazioni, TTL, fallback last-known-good, cancellazione automatica evidenze corrotte o eviction per pressione dedotti. CURRENT corrotto non seleziona immagine precedente anche se conservata.

GCReferences.Known/Epoch/Items descrivono **scenario sintetico dichiarato dal chiamante**, non proprietà lock runtime o registro pin durevole. Pianificatore non certifica rilascio di tutti i lettori/writer/trasferimenti F/G. execution_ownership_and_pins_not_verified resta quindi bloccante anche con Known=true. Nuovi pin/rilasci/epoch dichiarati invalidano osservazioni; nessuna politica pin persistenti inventata. Flight G reali continuano con byte immutabili occupati e tutte le generazioni sorgenti conservate; H non modifica acquisizione/rilascio/timeout/shutdown.

RevalidateGC riuscito resta osservazione bloccata e non autorizza operazioni. Futuro esecutore deve chiudere race con owner/riferimenti reali coordinati a ogni eliminazione, non fidarsi soltanto di fotografia in sola lettura/checksum. Checksum rileva osservazioni cambiate/modifiche accidentali del piano, non proprietà autenticata o capacità non falsificabile.

## Algoritmo readonly, determinismo e validazione

1. Rifiuta contesti nil/cancellati, profilo invalido/non sessioni, root pericolose/relative/non canoniche, root symlink, directory non private e non APFS/non temporanee. Risolve root temporanee consentite, vincola descriptor root e controlla identità inode nominata/aperta prima di leggere.
2. Inventaria tramite descriptor os.Root confinati, massimo 256 elementi/riferimenti come limite risorse osservazione, mai retention. Immagine/WAL singoli 8 MiB, control 4 KiB e contabilità byte riconosciuti entro cap directory esistente. Sottoalberi sconosciuti restano opachi/protetti, non attraversati ricorsivamente o presentati come misura fisica completa.
3. Descriptor file readonly, nonblocking, no-follow; controlli regular privati/link singolo; confronto identità descriptor/nome, size/mtime prima/dopo lettura. Root confinate impediscono escape; nessun create, flock, Sync, repair tail, rename, unlink o pubblicazione. Identità directory generazione controllata prima dei figli. Sicurezza mount/deletion race non certificata da tali controlli di lettura.
4. Valida IDENTITY v2 esatta, CURRENT/hash/base canonici, ogni snapshot/profilo noto e Replay WAL completo senza riparare tail incompleta. Riusa PrepareCompaction D puro per ricostruire/applicare committed su worker M02 nuovi limitati e ottenere digest KV/sessioni completo. Speculative validate/conservate ma mai applicate.
5. Aggiunge dipendenze/protezioni e blocchi policy/proprietà. Ordina generazioni per uint64 numerico (gen-2 prima di gen-10), riferimenti/archi/motivi deterministicamente. Nessun clock o età autorizza eliminazione; mtime solo evidenza cambiamento.
6. Ripete inventario confinato, confronta byte/metadati, ricontrolla pathname root contro directory vincolata. Pubblicazione/append/sostituzione cambiati producono ErrGCObservation. Osservazione finale include dichiarazioni/classificazioni. Rivalidazione ricalcola e rifiuta input obsoleti/alterati; non sblocca retention.

Solo osservazioni readonly create in memoria. Riutilizzo D non è secondo reader/repair filesystem: replay in memoria D riceve byte validati; H non chiama OpenPersistence o Sync/repair recovery durante pianificazione.

## Test, concorrenza ed evidenze reali

Sette nuovi test principali con tabelle piccole; nessun cluster, figlio o scenario GC distruttiva nuovo. Mutazioni di costruzione/fault appartengono a fixture temporanee possedute dai test, non al pianificatore. Namespace/inode/mode/mtime e hash byte completi prima/dopo provano che il pianificatore non li modifica. Atime non è input retention né attributo dichiarato invariato.

| Gruppo | Casi realmente eseguiti / risultato osservabile |
|---|---|
| Layout validi | Una/due/tre generazioni valide; CURRENT corretto e metadati C=10,N=11,term=4,vote=n2 completi; oracolo KV/sessioni/CAS del prefisso completo concorda dopo planning. Piani ripetuti e rivalidazione deterministici. |
| Protezione | Sorgenti dichiarate writer, reader, recovery/retention precedenti e InstallSnapshot conservate; ordine inverso riferimenti produce stessa osservazione. Ordine numerico gen-1/gen-2/gen-10 verificato. |
| Stato invalido/incerto | CURRENT/IDENTITY/snapshot corrente o vecchio/WAL corrotti, tail WAL incompleta, file referenziato mancante, staging incompleto, CURRENT.tmp valido, directory sconosciuta/nome non canonico, ref mancante/pin sconosciuto, LOCK mancante. Byte danneggiati esatti conservati; mai creato LOCK o troncata tail. |
| Piano obsoleto | Nuovo pin dichiarato, rilascio pin/epoch, nuova pubblicazione, append termine WAL reale, sostituzione inode con stesso contenuto e alterazione piano rifiutano riuso obsoleto, senza mutazioni. |
| Interleaving | Canali fermano dopo osservazione; altro owner test pubblica o sostituisce directory root; osservazioni miste rifiutate e nessun deadlock/eliminazione. |
| Percorsi | Relativo/traversal/root symlink, generazione/immagine symlink, hardlink/FIFO sconosciuti e traversal in riferimento dichiarato. Solo marker esterni sintetici, byte intatti. File speciali non bloccano letture. |
| Cancellazione/fault | Contesto precancellato e fault dopo osservazione interrompono senza modifiche; inventari riferimenti ignoti conservano ogni vecchia sorgente senza potenziale eleggibilità. |

Confronto recovery dettagliato riusa righe riferimento M02/M11 del prefisso committed diretto e recovery generazioni vecchie/nuove esistente; controlla byte KV, sequence/fingerprint/kind/risultato CAS riuscito/fallito originale, hard state, C, base, N e suffisso speculativo conservato. **È recovery prima/dopo pianificazione, non prima/dopo GC.** Nessun file eliminato dal componente nuovo: recovery GC parziale non rivendicabile.

## Esecutore e prove fault deliberatamente non eseguiti

Nessun algoritmo esecuzione o ordine eliminazione implementato. Restano NOT RUN: rivalidazione protetta fino a ogni unlink; acquisizione/rilascio pin runtime e shutdown writer; sostituzione directory/file durante eliminazione; file assente/permessi/EIO secondo idempotenza approvata; errori Sync directory; crash tra rimozioni; cleanup parziale ripetuto; equivalenza reale prima/dopo GC; catch-up arretrato dopo rimozioni; interazioni trigger/code/quote GC. Fault/replica/processi A–G esistenti restano regressioni, non prove nuove di eliminazione.

Replay M12 con seed salvati/prima divergenza rieseguiti invariati; H aggiunge fault osservazione nominati e interleaving con canali, non azioni manifest snapshot/GC non supportate. Non esistono file “effettivamente rimossi” da riportare. Presentare riparazione corruzione o normale teardown delle directory test come GC riuscita sarebbe scorretto.

## Verifiche eseguite, race e copertura

Superati sette nuovi test planner e tabelle limitate (primo run mirato 1.940 s). Regressione offline completa M01–M12/M13 A–G più test H superata con `-p 1 -count=1 -coverpkg=./... -timeout=90s`, GOMAXPROCS=2. Tempi run completo: node 28.854 s, raft 1.769 s, snapshot 11.394 s, snapshotinstall 2.228 s, wal 1.038 s, server 9.067 s. Dopo ultimo controllo identità root prelettura, intera suite snapshot nuovamente superata in 12.187 s. Nessuna evidenza esecutore aggiunta.

Race mirato planner superato in 4.957 s, inclusi osservazione/pubblicazione concorrenti e sostituzione root. Gofmt, go vet, build darwin/arm64, checker fixture canoniche, controlli dipendenze/scope e git diff --check superati. Test Go esistenti verificano reader/codec/wire; checker aritmetico fixture Python non è prova eliminazione/recovery. go list -m all elenca solo progetto; nessuna modifica go.mod/go.sum/dipendenze/fixture/config/CLI. HEAD resta 6ccf643.

Copertura istruzioni unione, deduplicando blocchi cross-package e usando profilo snapshot finale per sorgente nuovo: gc_plan.go 89.7% (312/348), snapshot 88.8%, wal 83.8%, raft 86.3%, node 83.2%, applier 95.1%. Profilo unito temporaneo /tmp/quorumkv-m13h-final.cover combina run completo e snapshot finale; non conta esecutore futuro. Righe cross-coverage per binario hanno percentuali diverse. Nessuna conclusione safety formale da sola copertura/race.

Controllo strutturale bilingue: 152 Markdown, 75 coppie, 2353 link relativi, 146 tabelle, 45 esempi tecnici non Mermaid identici; zero errori link, fence, tabelle/conteggio sezioni/ID/blocchi tecnici. Inventario: 64 file Go produzione interni e 86 test. Revisione semantica mantiene allineati esecuzione BLOCKED, evidenze reali e criteri completi. Limiti risorse osservazione non dimostrano RSS/CPU, byte totali sottoalberi ignoti opachi, spazio APFS fisico o accettazione quote/GC runtime.

## Criteri ufficiali e rivalutazione gate

| Criterio / requisito originale | Evidenze A–G e aggiunta H | Stato / evidenze mancanti |
|---|---|---|
| T-015 / FR-015 / AC-015: follower molto arretrato, retry chunk e cambio termine; hash, sessioni, indici finali | A–G cattura/persistenza/recovery/install isolata e RPC/switch live/trasferimenti occupati. H individua/protegge dipendenze trasferimenti dichiarate e suffissi necessari; nessun file rimosso. | **APERTO**. Nessuna evidenza catch-up dopo eliminazione o GC runtime; accettazione snapshot combinata completa pendente. |
| T-016 / FR-016 / AC-016: arresto a ogni cutpoint pubblicazione/cleanup; generazione recuperabile dopo ciascuno | A–G tagli pubblicazione/file/service/processi e recovery selezionato. H valida osservazioni e conserva sorgenti corrotte/incerte. | **APERTO ed esecuzione BLOCKED**. Mancano decisione retention/eleggibilità e matrice unlink/fsync/cleanup parziale/recovery processo. |
| T-026 / NFR-006 / AC-026: errori quote dataset/code/disco simulato, RSS, CPU e spazio picco | A–G cap logici/riserve picco/switch/trasferimenti limitati; H limiti inventario readonly finiti, nessuna eliminazione per fare spazio. | **APERTO**. Non verificati interazioni quote GC runtime, retention/cleanup sostenibili e report risorse completo. |

C-01/OQ-05 **confermato/RESOLVED**: formati/profilo/vettori invariati. C-02/OQ-01 e C-03 restano **CONDITIONALLY READY complessivamente**, con esecuzione H specificamente bloccata. Codec, persistenza generazioni, recovery isolato/runtime, compaction D, install E/F e switch G conservano evidenze registrate. H verifica solo pianificazione non distruttiva, non GC isolata/runtime, rimozione WAL effettiva, recovery dopo rimozione o crash consistency fisica.

## Problemi, decisioni successive e limiti

Policy retention/eleggibilità approvata mancante è prerequisito progettuale bloccante, non difetto safety A–G riprodotto. Nessuna correzione produzione precedente necessaria. Revisione ha assicurato protezione target CURRENT.tmp, confronto inventari con classificazioni separate, gestione staging vuoto senza repair e identità root ricontrollata prima/dopo osservazioni descriptor. Nessun criterio o fixture cambiato per far passare test.

Prima di autorizzare esecuzione servono decisioni ADR su generazioni eleggibili/sorgenti recuperabili/installabili conservate, last-known-good/evidenze errore, abbandono pubblicazioni incomplete, coordinamento pin/lettori/writer reali su retry/shutdown/crash, ordine esatto eliminazione/rivalidazione/fsync e recovery cleanup parziale idempotente. Devono conservare autorità CURRENT e suffissi committed/speculativi necessari. Poi esecutore solo test e matrice mancante su copie sintetiche. GC runtime richiede decisione attivazione successiva separata e integrazione reale proprietà service.

Verificati: osservazioni dipendenze deterministiche/limitate, protezione conservativa, rifiuto input obsoleti/corrotti/pericolosi e nessuna mutazione file del planner. Non dimostrati: deletion safety anche isolata, GC runtime, enumerazione riferimenti concorrenti completa, pin persistenti crash-safe, TOCTOU/eliminazione/mount arbitrari, risorse complete o correttezza formale consenso/eliminazione. Evidenze restart processo A–G non provano reboot OS, power loss, guasto SSD condiviso o blocchi fisici liberati.

Budget aggiuntivo **0 €**, offline Go 1.27.4 darwin/arm64/libreria standard, installazione/cache esistenti, Mac M5/32 GB. Directory sintetiche piccole con poche generazioni, casi planner finiti in un processo e deadline esplicite; cluster regressione precedenti massimo tre nodi temporanei. Nessun cluster/cloud/API/software/hardware a pagamento/GPU/VM/Docker/stress/scritture massive/crash OS o alimentazione nuovi. Nessun dato utente/progetto toccato o processo lasciato attivo.

## Decisione finale

**Fase H: BLOCKED all'esecuzione isolata; pianificatore non distruttivo autorizzato completato. M13 complessiva: PARTIALLY COMPLETED.** C-01 confermato; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi aperti. Deletion safety senza nuove evidenze di rimozione. Nessun esecutore, rimozione WAL effettiva, GC runtime o trigger automatico; M14 non iniziata; nessun commit Git. Readiness: solo design retention/eleggibilità/protocollo proprietà e ulteriori verifiche readonly prima dell'autorizzazione esecuzione.
