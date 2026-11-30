# M13 Fase J — Architettura GC offline e proposta di approvazione

[Indice](README.md) · [English](../en/pre-m13-offline-gc-review.md)

> Nota storica Fase K, 30 novembre 2026: il responsabile ha ratificato tutte le sette decisioni J. Le appendici J ADR-005/ADR-010 sono ora ACCEPTED. Le diciture PROPOSED/NOT RUN sotto descrivono lo stato al termine di J; per implementazione ed evidenze successive vedere la [relazione K](milestone-m13-offline-gc-integration.md). H.1 invariata; proposte I ancora PROPOSED.

**30 novembre 2026 — OFFLINE PARTIALLY COMPATIBLE. OFFLINE GC PROPOSAL READY FOR APPROVAL entro la prima integrazione limitata sotto. Tutte le decisioni nuove PROPOSED / PENDING APPROVAL.** M13 PARTIALLY COMPLETED; GC runtime BLOCKED; M14 NOT STARTED. Nessuna implementazione, mutazione storage, esecuzione test con storage o commit Git.

## Stato iniziale, autorità e perimetro

HEAD `784050e`; working tree iniziale contiene implementazione/test Fase I, relazioni, appendici ADR e indici non committati. Sono lavoro preesistente, non modifiche J. Hash file iniziali registrati prima degli interventi per verificarne conservazione. [Fase I](milestone-m13-gc-runtime-readiness.md) RUNTIME GC READINESS PHASE COMPLETED: writer attivi, censimento riferimenti incompleto e inventario cambiato causano rifiuto, non ticket runtime. [H.3](milestone-m13-gc-isolated.md) ha verificato GC isolata; emendamenti [H.1](pre-m13-gc-policy-review.md) ADR-005/ADR-010 ACCEPTED solo nello scope esistente. Raccomandazione offline I ancora PROPOSED.

Rivisti entrambe roadmap e confini originali M13/M14; A codec/cattura, B pubblicazione generazioni, C recovery committed, D compaction isolata, E installazione isolata, F RPC, G switch live, H planning/policy H.1/esecuzione H.3 e I readiness; ADR-005/ADR-010, storage/APFS, risorse, requisiti/criteri originali e implementazione lock, bootstrap, shutdown, handoff writer e CURRENT. Nessun identificatore requisito/ADR/test riassegnato. Testo accettato e proposte I restano intatti; J aggiunge emendamento proposto distinto negli stessi ADR.

La **prima implementazione proposta è un adattatore test lifecycle controllato separato (interfaccia C)**, non uno strumento operatore generale: un supervisore possiede tre root sintetiche temporanee private dalla creazione e tutte le lifetime nodi/worker. Trasferisce proprietà di una root esistente di nodo arrestato a sessione GC adattata, senza fingere che sia sandbox H.3 appena creata. Directory reali utente, adozione path arbitrari, CLI e modalità manutenzione escluse dalla prima autorizzazione. Eventuale CLI richiede design operativo/provenienza e approvazione separati. La scelta limitata rende concrete prove shutdown/assenza utilizzatori senza inventare prova portabile dell’arresto di processi host arbitrari.

## Compatibilità con requisiti ufficiali

| Fonte / autorità | Requisito esplicito o vincolo scritto | Interpretazione / limite offline |
|---|---|---|
| Roadmap, riga e sottoinsieme M13 | Generazioni atomiche/install, fixture crash; T-015/T-016/T-026; quote deterministiche, picco storage, installazione e compaction | Nessun requisito esplicito lì di GC contemporanea a Raft attivo, GC automatica o reclamation senza interruzione. M13 più ampia del cleanup |
| FR-016 / AC-016 / T-016 | Vecchio WAL solo dopo pubblicazione snapshot durevole; ogni cutpoint pubblicazione/cleanup lascia generazione recuperabile | Cleanup offline può rispettare safety dopo pubblicazione reale, con adattamento e test. Successo H.3 da solo non è accettazione |
| FR-015 / AC-015 / T-015 | Installare follower molto arretrato, retry chunk/cambio termine; hash immagine, sessioni, indici finali | Richiede prove InstallSnapshot distribuite attive **dopo** manutenzione. Sola GC a nodi fermi non basta; cancellazione concorrente al transfer non scritta come obbligatoria |
| NFR-006 / AC-026 / T-026 | Errori quote dataset/code/disco simulato più report RSS/CPU/picco | GC offline aggiunge conservazione/rifiuto e contabilità spazio; design non fornisce prove code/dataset attivi né misure risorse |
| Specifica storage, “Compaction e spazio” | Trigger 6 MiB WAL fisico o 2.000 entry, lastApplied avanza, una compaction, intervallo >=30 s; cap/riserve WAL 8 MiB e directory 32 MiB | Vincolo progettuale scritto esplicito di **compaction**, non requisito GC automatica. Specifica storica pre-implementativa; J non dichiara trigger implementato/derogato né lo converte implicitamente a manutenzione manuale |
| Contratti pre-M13/F/G/H.1 accettati | Cattura coerente, hard state/suffisso finali correnti, autorità CURRENT, handoff writer verificato, sorgenti conservate, minimo A/B e protezione ignoti | GC offline complementa pubblicazione/compaction; non sostituisce contratti né giustifica rollback/ACK anticipati |
| Contratto risorse | Rifiuto/stop sotto quota; nessuna liveness garantita a quota fisica esaurita | Interruzione offline e byte protetti non liberabili sono limiti reali; nessuna promessa reclamation sostenibile o servizio sempre attivo |
| Confini M14/M15 | Checker indipendente safety/linearizzabilità/integrazione offline M14; parte RAM/CPU/report M15 | GC offline non chiude gate. NFR-011 “offline” significa **senza Internet**, non “tutti i nodi arrestati” |

Fonti per la distinzione sopra: [requisiti](requirements.md), [criteri di accettazione](acceptance-criteria.md), [catalogo test](testing-strategy.md), [specifica storage](storage-and-recovery.md), [contratto risorse](performance-and-resources.md), [gate audit originali](architecture-review.md). Lettere locali: alternativa A di I significa GC offline; opzione processi B di J significa tutti nodi fermi; interfaccia C di J indica adattatore test controllato.

**Giudizio: OFFLINE PARTIALLY COMPATIBLE.** Nessun criterio ufficiale cleanup individuato richiede unlink runtime concorrente. Modulo offline può chiudere contributo cleanup mancante a T-016 e aggiungere evidenze T-015/T-026 post-manutenzione. Non può da solo chiudere M13, percorso compaction a soglia documentato, copertura install/fault distribuita completa, avvio operativo stabile o report risorse. Dichiarare che manutenzione offline sostituisca intero design snapshot/compaction contrasterebbe con vincoli scritti; tale sostituzione **non è proposta**. Liste I di evidenze eliminazione live assenti non diventano nuovi requisiti normativi GC concorrente.

## Modello processi e prova stato offline

| Opzione | Beneficio | Rischio / relazione Raft | Raccomandazione |
|---|---|---|---|
| A: solo target arrestato, altri due attivi | Maggioranza può conservare servizio | Richieste in volo, retry sender/InstallSnapshot e catch-up evolvono; membership/quorum, riferimenti ignoti e race restart da analizzare oltre H.1 | Rimandare; nessun permesso nella prima versione |
| B: tutti tre arrestati | Nessuna elezione/replica/pubblicazione live; chiusura riferimenti più semplice | Servizio interamente indisponibile; esiti shutdown possono essere unknown; nessun quorum durevole dedotto da nodi fermi | Prima versione PROPOSED, una sola operazione manutenzione |

Offline B significa listener client/peer chiusi su tutti tre, service fermo, storage/apply accettati drenati, preparazione G e worker RPC joined, ogni reader/transfer/diagnostica posseduto terminato, errori Store.Close/vecchio writer verificati risolti e Node.Done osservato. Con subprocessi posseduti attendere anche uscita figlio esatto, non ricerca per nome PID o solo ritorno segnale. Timeout o cancellazione chiamante non provano nulla di questo. Nessun riavvio automatico concorrente. Fermare client non annulla comandi accettati; distinguere successi client noti ed esiti unknown.

Supervisore primo adattatore ha creato root e conserva identità originali device/inode/configurazioni e handle lifecycle reali, più elenco esaustivo consumatori ammessi. Nessun backup/diagnostico/secondo nodo non tracciato può accedere; impossibilità di stabilire ownership cooperativa significa rifiuto. ID nodo/cluster/config hash devono corrispondere alle tre configurazioni esplicite; root canoniche distinte, non sovrapposte/nidificate, su APFS locale supportato. C/termine/voto legittimamente diversi fra nodi ammessi; mai pretendere mappe locali identiche o inventare catch-up offline.

## Contratto ownership esclusiva e confinamento

Dopo stop verificato, acquisire **tutti tre inode LOCK esistenti stabili** con flock esclusivo non bloccante in ordine node-ID, vincolare descriptor/device/inode e mantenerli fino validazione finale e termine effettivo worker/handle GC. Fallimento qualsiasi lock rilascia acquisizioni precedenti in ordine inverso senza pianificare eliminazioni. LOCK assente, collegato, sostituito o insicuro è errore: non crearlo/rimuoverlo/troncarlo/ruotarlo. storagefs.Acquire generico attuale può creare LOCK; adattatore futuro non può usarne comportamento senza revisione e necessita acquisizione verificata solo inode esistente. Modifica adattatore necessaria, non eseguita ora.

Presenza LOCK, assenza PID, richiesta stop riuscita o flock da solo non censiscono tutti consumatori. Prova lifecycle e proprietà descriptor esclusiva entrambe obbligatorie. Nodo/writer attivo, Close incerta ovunque, elenco incompleto, transfer/pubblicazione/riferimento vivo bloccano intera sessione. Ogni observer manutenzione acquisisce protezione handle reale prima uso e chiude/join prima rilascio. Ordine isolato accettato ancora LOCK root → sessione mutazioni/ammissione root → mutex registro breve → handle; nessun service Raft vivo in questa fase.

Vincolare descriptor root canonica/generazione; controllare device/inode/tipo/permessi privati/link count, nomi figli letterali riconosciuti, fingerprint contenuti esatti e stesso filesystem. Rifiutare traversal, symlink/hardlink, metadati ignoti/extra, CURRENT.tmp anche valido, mount non supportato e sostituzione identità. Operazioni relative ai descriptor no-follow e ammissione esclusiva namespace cooperativo obbligatorie; prefisso stringa e os.Root da soli non provano unlink su identità sicura. Mutazioni namespace same-UID ostili/non tracciate non supportate e rifiuto se modello cooperativo non stabilibile. Mai dichiarare che stat chiuda TOCTOU.

Tutti tre inventari devono avere A autorevole valida e storage coerente riconosciuto prima piano target. Solo target necessita B per cleanup proposto; altri nodi possono avere legittimamente una generazione, non essendo oggetto cleanup. Nessuna root oltre limite tre generazioni ereditato in primo adattatore. Una G su un target per invocazione; nessun ciclo sulle root o batch automatico per spazio. Più generazioni, directory vecchie arbitrarie o provenienza produzione richiedono estensione rivista separatamente, non controlli allentati.

## Lifecycle sessione — solo proposta

| Fase | Precondizioni / postcondizione | Rifiuto, gate restart ed evidenze |
|---|---|---|
| 1 richiesta esplicita | Supervisore seleziona nodo target e anteprima readonly; esecuzione reale richiede azione esplicita separata nella sessione corrente | Nessun trigger pianificato/HTTP. Registrare richiesta, identità root, config hash, nonce run; niente valori KV nei diagnostici |
| 2 precondizioni | Elenco consumatori completo, tre shutdown/Done riusciti ed eventuali Wait figli, nessun auto-restart | Unknown/errore/timeout blocca GC, niente close forzato silenzioso. Registrare primo errore e lavoro pendente |
| 3 acquisizione esclusiva | Tre LOCK solo inode esistenti acquisiti in ordine stabile, root vincolate invariate | Fallimento rilascia handle acquisiti dopo completamento verificato; nessuna azione dati. Registrare identità/contendente lock |
| 4 profilo | IDENTITY v2/cluster/nodo/config corrispondono su tutte root, niente migrazione/bootstrap/repair | Identità mancante/profilo discordante blocca job e restart workflow root invalida |
| 5 inventario | Enumerare ogni control/figlio generazione reale e conteggiare byte; solo schema esatto riconosciuto | Ignoto/incompleto/staging/CURRENT.tmp blocca job intero; conserva evidenza, nessun cleanup per nascondere errori |
| 6 scelta A/B/G | CURRENT seleziona A; target ha B coerente indipendente; al massimo G eleggibile fuori chiusura protetta | Senza B/G o conteggio non supportato nessun cleanup, temporanei inclusi. Registrare motivi keep/deny esatti |
| 7 prova recovery | Recovery committed pura A su tutti nodi; B indipendente al proprio checkpoint e copertura H.1 completa target | Vietati tail repair, voto vecchio sostituito e apply speculativo. Registrare metadati ed evidenza confronto stato completo |
| 8 piano | Capacità privata sessione vincolata a handle, epoch, identità, G e inventario atteso esatti | Report/hash salvato o GCPlan H/I non eseguibili; altra invocazione richiede proprietà/prove nuove |
| 9 rivalidazione | Ricontrollare root/lock/lifetime consumatori/profilo/CURRENT/inventario completo; zero-ref→retiring atomico | Nuovo riferimento/identità cambiata invalida piano; nessuna finestra check/unlink senza esclusione |
| 10 esecuzione futura | Solo dopo approvazione e precedenti test adattatore senza unlink; conserva handle A/B e tre lock | Solo ordine H.1 esatto; primo errore/incertezza/cancel ferma, quarantena e residui conservati; nessuna seconda candidata |
| 11 validazione finale | CURRENT/IDENTITY/LOCK/A/B stessi byte/identità; recovery A/B indipendenti, invarianti stato/suffisso Raft e contabilità azioni/residui esatta | Errore/barriera incerta impedisce successo completo e restart automatico; conserva primo errore/insieme incerto |
| 12 rilascio | Join I/O/reader effettivi, Close verificati; nessuna operazione viva può riusare risorse | Timeout non rilascia ownership. Errori Close mantengono job fallito; lock rilasciati solo dopo fine lavoro reale, in ordine inverso |
| 13 restart | Richiesta supervisore esplicita dopo validazione successo completo, ownership/correlazione startup nuove | Prima harness usa capacità recovery v2 C/F esplicita esistente. CLI ordinaria resta solo WAL; niente bootstrap/reset/rollback CURRENT per farla partire |

Report esterni conservabili dal supervisore test fuori root storage, con target richiesto, hash/identità iniziali/finali, conteggi risorse/byte, metadati applied/committed, dipendenze protette, operazioni, primo errore e path osservati rimossi/residui/incerti. Sono diagnostica, non nuova autorità persistente, journal GC o ticket riprendibile. Interruzione/esaurimento budget inconclusive, mai successo.

## Riutilizzo H.1 e predicato recovery esatto

A CURRENT autorevole; B massimo ordinale inferiore **fra candidati già provati** indipendenti coerenti, con ogni dipendenza snapshot/WAL/hard state/checkpoint/speculative. Protected set transitivo include CURRENT/IDENTITY/LOCK, A/B, ogni riferimento reader/transfer/writer/pubblicazione/recovery e oggetti ignoti/quarantinati. Nessun TTL, eliminazione solo età/ordinale, eviction per spazio o eccezione solo-temporanei. Senza B nessun cleanup. Mai contare archivio rotto prendendo WAL o voto di A.

Usare predicato sufficiente accettato invariato:

```text
base_G <= S_A <= C_G <= C_A <= N_A
N_G <= N_A
term_G[S_A] = term_A[S_A]
all canonical entries G[S_A+1..N_G] equal A at those indices, speculative included
replay G's committed prefix through S_A -> complete canonical KV/session image = image_A
currentTerm_A >= currentTerm_G
if terms equal and vote_G is nonempty, vote_A = vote_G
```

Replay fino S_A lecito solo entro checkpoint committed G. Uguaglianza immagine canonica intera include byte logici, ogni riga KV, client/sequence/fingerprint/kind/indice risultato originale e risultato CAS riuscito/fallito. Validare sequence WAL fisica, base/termine confine, C/N e hard state locale corrente. Replay catena attiva termina LastApplied=ScheduledApplyIndex=C; nessun cursore applied persistente aggiunto. Suffisso WAL speculativo preservato e non applicato. Confrontare A e B pre/post separatamente; B può fermarsi prima dello stato committed corrente e non diventa mai autorità recovery automatica. CURRENT invalido fallisce chiuso.

Riutilizzabili invariati: codec/fixture, inventario readonly e funzioni copertura/recovery esatte, logica registro zero-ref/retiring, controlli descriptor, contabilità errori ogni passo e test H.1. **Non direttamente riutilizzabili come integrazione:** costruttore sandbox nuova H.3, guardia path temporaneo, ticket RAM registrato, ipotesi owner root unica o dichiarazione “nessun writer” senza prova lifecycle reale. Serve adattatore capacità cluster fermo rivisto separatamente; mai costruire gcSandbox fittizia su path esistente, reseed/copia dati attivi, prestito lock altrui o chiamata execute su nodo vivo. Replay pura non chiama opener ordinari che fanno Sync/repair tail o creano LOCK: tali effetti non sono validazione preliminare.

## Cleanup parziale e policy restart

Ordine futuro autorizzato esatto: rivalida → unlink solo G/wal → fsync directory G verificato → rivalida → unlink G/snapshot → fsync G verificato → stessa directory realmente vuota → rmdir G → fsync root verificato. Schema reale generazione due file, non presunzione: manifest/metadati extra bloccano, mai rimossi implicitamente. A/B e chiusure dipendenze restano recuperabili in ogni namespace intermedio ammesso. CURRENT/IDENTITY/LOCK mai modificati.

Unlink non transazionale. Qualsiasi incertezza I/O/Sync/Close ferma ulteriori delete; quarantena è stato volatile job più residuo reale conservato, non marker/rename/journal disco nuovo. Ticket parziali/falliti mai ripresi. Duplicato completo nella stessa sessione valida può restituire risultato storico cached senza I/O; file assente in sessione nuova non prova generale successo. Morte processo invalida capacità; directory incomplete/ignote conservate bloccano nuova GC. Anche G interamente assente dopo root Sync incerto non permette altri target o successo storico inventato.

**Regola operativa aggiuntiva proposta:** dopo cleanup parziale/errore/incertezza supervisore mantiene tre nodi fermi e nega restart automatico; recovery readonly A e verifica B indipendente possibili e obbligatori come evidenza. Risolvere I/O/chiusura e provenienza residui con revisione esplicita separata prima di autorizzare nuovo avvio. Non modifica reader storage esistente, che può già recuperare A con G non corrente parziale; recuperabilità distinta da permesso ripresa workflow manutenzione. Nessun divieto startup durevole: primo supervisore controlla avvio in RAM; se termina, invocazione nuova priva di capacità lifecycle valida rifiuta adozione. Barriera restart persistente globale host richiederebbe design formati/lifecycle separato approvato. Startup ordinario non cambiato implicitamente.

## Interfacce e limiti operativi

| Interfaccia | Accesso/incidente/complessità/testabilità | Valutazione |
|---|---|---|
| A CLI offline esplicita | Utile interfaccia stabile operatore, ma deve stabilire provenienza, prova completa processi/consumatori, stop/restart e tutti lock esistenti senza bootstrap | Possibile dopo; path arbitrari e dichiarazioni utente non creano capacità. Nessun eseguibile/nome/flag implementato o approvato qui |
| B modalità manutenzione binario esistente | Riusa parsing, ma rami startup/bootstrap/listener comuni favoriscono attivazione accidentale e repair WAL | Rimandare; serve startup amministrativo nettamente separato, senza listener, root verificata prima opener mutanti |
| C esecutore test controllato separato | Supervisore possiede creazione root/config/Node.Done o handle figli esatti, può impedire restart e trasferire descriptor; minima estensione verificabile H.3 | **Prima integrazione raccomandata**. Anteprima default, azione esplicita esegui singola operazione solo dopo gate futuro approvato; nessuna interfaccia operatore stabile o accesso dati reali |

Tutte interfacce richiedono stesso confinamento e insieme file esatto. C è percorso test integrazione lifecycle, non prova CLI operativa esistente. Non estendere capacità sintetica a storage utente eliminando soltanto guardia root temporanea. Compaction automatica/gestione soglie e avvio snapshot v2 operativo generale restano lavoro separato; GC non pubblica né compatta generazione nuova quando B/G non disponibili.

## Invarianti cluster post-manutenzione

Successo preserva CURRENT e interi stato/sessioni/sequence/fingerprint/risultati committed di ciascun nodo, termine/voto/C locali, base/termine snapshot, N e speculative necessarie. Follower fermo può avere checkpoint legale inferiore; validare propria baseline senza equalizzare repliche o dichiarare maggioranza da file. Harness conserva storia client confermati pre-stop. Dopo rilascio avviare solo tramite entry point v2 snapshot-aware esplicito esistente e ownership nuova; mai rebootstrap o fallback B. Avviare abbastanza nodi validati per maggioranza statica originale, poi terzo; nessun successo servito da sola mappa recuperata. Validare elezioni, commit legale nuovo termine, GET ordinata, risultati CAS originali invariati, nessuna doppia mutazione, AppendEntries e catch-up InstallSnapshot arretrato/retry/cambio termine.

Run server ordinario usa StartAPI anziché entry point snapshot-aware C/F; adozione base nonzero non presunta attraverso percorso solo WAL. Primo harness usa capacità esplicite esistenti; supporto startup CLI operativa resta limite esplicito, non modifica invisibile richiesta J. Uguaglianza recovery singolo nodo necessaria ma non safety distribuita; corruzione irrisolta, autorità mancante, errore risorse o manutenzione parziale bloccano restart supervisore. Nessuna garanzia OS/power loss/guasto SSD dedotta da test processo.

## Matrice futura eseguibile — nessun test eseguito in J

Righe 1–24 numeri locali richiesti per questo piano, non identificatori test formali nuovi. H richiama matrice H.1 già verificata; tutte **evidenze lifecycle/distribuite nuove PLANNED / NOT RUN**. Fixture comune minima: tre root v2 create dal supervisore, target A=gen-3/base 10, B=gen-2/base 4, G=gen-1/base 0, C=10,N=11, termine 4/voto n2, sessioni distinte CAS riuscito/fallito ed entry speculativa 11 H.3. Altri nodi possono essere legalmente arretrati. Numeri inizializzano storia, non impongono stato fermo: catturare termine/voto/C/N A reali dopo attività/drain e preservarli, mai riportare metadati ai valori fixture. Massimo tre generazioni/root, una G target; adattare oracolo H esistente anziché duplicare corpi test.

| Riga | Stato iniziale / operazione | Invariante atteso e metodo | Riutilizzo / scope nuovo |
|---|---|---|---|
| 1 nodo attivo | Uno dei tre Node.Done non raggiunto; richiedere sessione | Rifiuto prima execute, zero azioni GC; lavoro client legittimo può continuare | Rifiuto writer I; lifecycle nuovo |
| 2 writer attivo | Writer/Sync/Close reale ancora pendente dopo richiesta stop | Nessuna capacità o rilascio prematuro lock; Close bloccato via canale | H8; lifecycle nuovo |
| 3 conflitto lock | Altro processo/handle posseduto trattiene uno qualsiasi LOCK | Rifiuta job intero, rilascia lock precedenti, LOCK stabile invariato | Evidenze lock H; acquisizione tre lock nuova |
| 4 identità | Profilo v2/nodo/config errati o root duplicate/nidificate | Rifiuto prima mutazione/repair; inventario invariato | H13; mapping cluster nuovo |
| 5 CURRENT | Checksum/base/hash errati, autorità assente/incoerente | Nessun fallback/rebootstrap/GC; conserva tutte evidenze | H13; lifecycle |
| 6 nessuna B | Target generazione singola o WAL B mancante/corrotto | Blocca ogni cleanup, temporanei inclusi | H3; lifecycle |
| 7 suffisso necessario | Storia committed/speculative G assenti/diverse in A | Conserva G; niente replay speculativo per forzare uguaglianza | H4/5; predicato esatto |
| 8 file ignoto | Manifest generazione extra, hardlink/symlink o figlio opaco | Conserva e rifiuta; insieme file esatto, nessun delete ricorsivo | H17/18; confinamento lifecycle |
| 9 pin attivo | Handle reader/transfer/diagnostica posseduto non joined | Rifiuto; schedule isolati pin-prima/retiring-prima mantengono esclusione | H6/7; censimento runtime chiuso nuovo |
| 10 pubblicazione incerta | CURRENT.tmp valido/invalido o staging/Close incerta | Conserva e blocca job intero; niente publish/repair durante GC | H18, intento valido I; lifecycle |
| 11 job valido | Tre nodi controllati fermi, tutti lock; una G eleggibile | Rimuove solo G target nell’ordine approvato; A/B e altre root byte identiche | H2; trasferimento capacità nuovo |
| 12 cut primo unlink | Uscita/errore worker posseduto dopo unlink G/wal | Recovery A/B diagnostici, residuo esatto; nessun altro delete/restart | H10/20; lifecycle |
| 13 Sync directory | Fallire una barriera G o barriera finale root | Esito incerto, nessun successo/rollback o target successivo | H12; lifecycle |
| 14 quarantena | Fallimento con residuo parziale/ignoto sopravvissuto | GC nuova rifiuta, restart supervisore negato; nessun marker repair persistente | H10–12; gate restart nuovo |
| 15 ripetere sessione | Ticket completo ripetuto, fallito, poi sessione nuova | Risultato stessa sessione cached senza I/O; fallito/stale/target assente non ripresi | H19/20; lifecycle capacità |
| 16 restart completo | GC riuscita e prove finali A/B su tutte root | Startup C/F nuovo, nessuna doppia applicazione o regressione committed | H14; lifecycle nuovo |
| 17 restart parziale | Interruzione worker/coordinatore lascia residuo | Prova A readonly nuova, B separata; nessuna GC/avvio nodo automatici; revisione esplicita richiesta | H20; comportamento supervisore nuovo |
| 18 dedup | Retry CAS originali riuscito/fallito dopo restart cluster reale | Stesso risultato/indice originali; KV cambiato non rivaluta CAS; GET nuova nel proprio slot | H15, oracolo client F/I; distribuito |
| 19 termine/voto | Persistenza voto/termine prima stop normale e manutenzione | Hard state locale esatto di ogni nodo sopravvive; nessun doppio voto | H14, handoff G; distribuito |
| 20 speculative | C<N con suffisso raw esatto prima manutenzione | Preserva ogni entry necessaria; apply solo fino C prima commit successivo legale | H5/14; lifecycle + Raft |
| 21 recovery tutti | Tre root riavviate dopo GC target | Baseline proprie e storia confermati preservate, non sola uguaglianza KV | Recovery C/F/G; distribuito |
| 22 elezione | Riavviare due nodi validati poi terzo | Maggioranza statica originale elegge correttamente; diagnostica/file non provano quorum | M05/F/I; distribuito |
| 23 catch-up | Follower arretrato dopo restart; ACK chunk perso/cambio termine | AppendEntries o InstallSnapshot raggiunge hash/sessioni/indici corretti | F/G T-015; distribuito |
| 24 confinamento | Marker sintetico esterno, traversal/piano alterato, sostituzione root/gen/LOCK | Rifiuta o serializza prima unlink; byte/inode esterni invariati | H16/17; ownership tre root nuova |

Variare inoltre quota attorno byte reali vecchi/correnti/staging/control/protetti in righe 6/11–14: un byte oltre cap rifiuta senza sacrificare A/B; conteggiare residuo parziale. Simulare limiti senza riempire SSD. Conservare cap 32 MiB/nodo e contabilità aggregata; report risorse separato. Test nuovi con deadline esplicite <=10 s per piccolo caso; massimo un figlio posseduto per crash con <=8 s incluso join, un cluster tre nodi per scenario distribuito, barriere canali limitate (non sola sleep). Scenario maggiore suddiviso, non limiti superati silenziosamente. Registrare azioni, primo errore/campo divergente, identità, path noti/residui/incerti e recovery ripetuta. Budget esaurito inconclusive. Test distruttivi-solo-copie/lifecycle nuovi richiedono approvazione/incarico espliciti; operazioni dati reali necessitano autorizzazione operativa aggiuntiva oltre C.

## Decisioni per approvazione esplicita

Nessun ID decisionale repository individuale assegnato; usare nomi esatti sotto. Ogni riga **PROPOSED**, selezionabile APPROVE / REVISE / REJECT. Decisioni retention/errori H.1 sono vincoli, non scelte riaperte.

| Decisione / problema | Alternative | Regola raccomandata | Rischio residuo | Test necessari / dipendenze |
|---|---|---|---|---|
| Confine contributo M13 | Sostituire tutta compaction con manutenzione manuale; solo cleanup offline aggiuntivo | Solo cleanup; conservare trigger compaction documentato e criteri originali, compatibilità parziale | Nessuna promessa M13 completa/disponibilità operativa | Righe16–23 e gate originali; governa tutte righe |
| Insieme processi offline | Target fermo con peer vivi; tutti tre fermi | Tutti tre completamente drenati/joined; partecipante vivo/incerto blocca | Downtime totale, esiti client unknown | Righe1/2/9/21–23; prova ownership |
| Provenienza lifecycle | Path arbitrario/dichiarazione PID; root/lifetime controllate possedute | Prima versione solo capacità root sintetiche originali da supervisore con elenco attori completo e shutdown verificato; nessuna adozione per path | Nessun supporto root arbitrarie/reali; attori non cooperanti esclusi | Righe1–4/9/10/24; insieme processi e interfaccia |
| Sessione cluster esclusiva | Lock solo target; tutti tre | Lock solo inode esistenti non creati per tutte root, ordine fisso, preflight tutto-o-niente; fino prova finale | Nessun fence globale processi ostili; primitiva non supportata blocca | Righe3/4/10/24; provenienza, capacità C-02 |
| Prima interfaccia | A CLI separata; B modalità manutenzione binario; C executor test controllato | C iniziale: anteprima default, esegui esplicito nella sessione verificata viva; niente CLI/modalità/HTTP ora | Nessuna manutenzione stabile utente o startup snapshot CLI ordinaria | Righe11/15/16; provenienza e lock |
| Adattamento e unità lavoro | Sandbox nuova riusata senza verifica; adattatore root ferma verificato; sweep multi-root | Adattatore distinto mantiene prove/ordine H.1; una G su un nodo, <=3 generazioni/root; nessuna pubblicazione automatica/rimozione file extra | Rifiuto conservativo e spazio esaurito possono permanere | Matrice H + righe6–13/20/24; decisioni precedenti |
| Autorità restart dopo errore | Restart automatico sottoinsieme sano; tutti fermi fino revisione | Dopo parziale/errore/incertezza nega restart supervisore/GC; conserva residuo, diagnosi A/B readonly, revisione esplicita nuova. Successo riavvia via capacità C/F esistente | Nessun fence startup durevole host; supervisore perso non adotta job vecchio; produzione rimandata | Righe12–23; ownership lifecycle e CURRENT invariato |

Approvazione deve nominare esplicitamente appendici J ADR-005/ADR-010 e disposizioni/condizioni righe. Approvare C permette **incarico implementativo separato**, prima test lifecycle puri/senza unlink, poi test distruttivi esplicitamente subordinati al gate su root sintetiche cluster fermo. Non autorizza CLI, path storage utente, eliminazione runtime concorrente, trigger, modifica bootstrap, inventario maggiore o policy H.1 allentata.

## Gate ufficiali e possibilità chiusura

| Gate / significato originale | Evidenze A–I e aggiunta progettuale J | Implementazione mancante / compatibilità offline / stato |
|---|---|---|
| C-01/OQ-05: schema byte canonico/fixture prima formati storage fissati | Conformità v2/QSN1/CURRENT esistente; J non propone record persistenti nuovi | Regressioni adattatore/fixture ancora richieste dopo codice; conformità esistente CONFIRMED, nessuna accettazione nuova |
| C-02/OQ-01: scelte macOS lock/Sync/rename riviste e validazione adattatore leggera, niente durabilità dal solo nome Sync | Primitive/WAL locali e prove isolate pubblicazione/cleanup B–H; rifiuto readonly I. J specifica acquisizione tre lock non creati e stage offline esatti | Test primitivi/adattatore/lifecycle/errori/processo nuovi; nessuna prova OS/power loss. Complessivo CONDITIONALLY READY |
| C-03: backlog apply/handoff/dedup/leader obsoleto/checker ai gate milestone | M02/M07/M11 e A–I test limitati; J distingue proprietà shutdown reale e restart cluster da recovery singola | Test ownership root chiusa/restart/dedup/catch-up necessari; checker M14 invariato. CONDITIONALLY READY |
| T-015/FR-015/AC-015: install arretrato con retry chunk/cambio termine; hash/sessioni/indici | Codec/equivalenza/ricezione isolata A–E, RPC/switch F/G, pin isolati H, sorgente pendente osservata I. Offline può provare sorgente e client dopo manutenzione | Righe18/21–23 e scenari fault combinati originali completi. Sola GC non chiude; GC offline + InstallSnapshot attivo post-restart possono completarne contributo. Unlink concorrente non esplicitamente richiesto. Completo OPEN |
| T-016/FR-016/AC-016: ogni cutpoint pubblicazione/cleanup lascia recovery | Pubblicazione B–G, unlink/barriere/cut processo sintetici H, coerenza/rifiuto I; J protocollo integrazione cluster fermo | Righe1–17/19–24 e ogni stage pubblicazione/cleanup originale, inclusi fallimento/restart adattatore reale. Offline può chiudere safety cleanup con evidenze pubblicazione precedenti; nessun obbligo unlink concorrente dedotto. Completo OPEN |
| T-026/NFR-006/AC-026: errori dataset/code/disco simulato e RSS/CPU/picco | Cap/riserve/rifiuto A–H, observer limitato I; J propone contabilità offline/cutpoint quota | Varianti quota, prove dataset/code attivi e report risorse completo. Sola offline non chiude; ammissione runtime esiste, GC live continua non esplicitamente richiesta. Sottoinsieme M13 e misure M15 successivi restano. Completo OPEN |

Design aggiunge **nessuna evidenza esecutiva**. GC concorrente automatica non diventa must-have nuovo e “senza Internet” non scusa limiti disponibilità nodo fermo. Comportamento soglia compaction esplicito, startup snapshot operativo generale, copertura install/fault completa, spazio sostenuto/misure e obblighi M14/M15 non soddisfatti dal primo adattatore. Nessun gate risolto documentando J.

## Decision gap, verifiche e consegna

**Nessun decision gap non specificato nel primo scope controllato interfaccia C / opzione processi B:** provenienza attori/root, stop tre nodi, lock non creati, operazione target unica, rifiuto dopo errore/restart e percorso recovery esplicito esistente proposti concretamente sopra. Approvazione pendente. **Prerequisiti fuori scope, non implicitamente risolti:** adozione root produzione arbitrarie, prova shutdown/censimento consumatori da CLI indipendente, blocco restart persistente host e startup CLI ordinaria snapshot-aware richiedono proposta separata prima di tali usi. Se responsabile richiede invece interfaccia A/B o sostituzione compaction a soglia con sola manutenzione offline, pacchetto da rivedere per scope maggiore; approvare C non lo copre.

Controlli statici PASS: 160 file Markdown, 79 coppie linguistiche, 2.479 link relativi, 188 tabelle e 48 esempi tecnici corrispondenti; zero errori. `git diff --check` PASS. Audit hash iniziali conferma invariati tutti 68 file Go produzione e 91 file test Go, dipendenze, fixture canoniche, roadmap/criteri e report I preesistenti. Testo ADR esistente (inclusi H.1 ACCEPTED e I PROPOSED) conservato; solo proposte J aggiunte. J crea due versioni linguistiche di questa relazione e modifica dieci documenti esistenti: README.md, docs/README.md, docs/en/README.md, docs/it/README.md, e per ogni lingua adr/README.md, adr/ADR-005-persistence-strategy.md, adr/ADR-010-session-profile.md. Nessuna modifica sorgenti/test o formato persistente.

HEAD finale osservato `d826386` (commit readiness Fase I), avanzato fuori da questa attività durante revisione. Contenuti sorgenti/report I corrispondono ancora agli hash iniziali; J non ha eseguito commit. Working tree finale contiene esattamente questi dodici documenti J, nessuna modifica staged.

Nessun build/test/vet/race Go, invocazione planner/executor, setup storage, cluster, restart, processo figlio, esperimento fault o eliminazione eseguiti in J. Risultati A–I sono solo evidenze ereditate; casi implementazione/lifecycle/distribuiti nuovi restano NOT RUN. Pacchetto decisionale completo per revisione, non prova che adattatore proposto sia sicuro o implementato.


**OFFLINE GC PROPOSAL READY FOR APPROVAL; OFFLINE PARTIALLY COMPATIBLE.** H.1 ACCEPTED invariata; opzioni J e I PROPOSED. M13 PARTIALLY COMPLETED; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi OPEN; GC runtime BLOCKED; M14 NOT STARTED. Scope massimo prossimo: adattatore lifecycle/capacità cluster fermo approvato esplicitamente, inizialmente senza unlink, poi solo gate esecutivo test separatamente autorizzato. Nessuna implementazione/approvazione dedotta da relazione. Budget 0 € su M5/32 GB/macOS ARM64 esistenti; sola revisione statica documenti/sorgenti, niente cloud/servizi a pagamento/hardware nuovo, stress, test storage, processi residui o commit Git.
