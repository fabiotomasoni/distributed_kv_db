# M13 H.1 — Revisione policy retention ed eliminazione sicura

[Indice](README.md) · [English](../en/pre-m13-gc-policy-review.md)

**29 novembre 2026 — POLICY PROPOSAL READY FOR APPROVAL. Tutte le decisioni H.1 sotto: PROPOSED / PENDING PROJECT-OWNER APPROVAL.** Esecuzione H ancora BLOCKED; M13 PARTIALLY COMPLETED; M14 NOT STARTED. Revisione iniziale pulita `11298e9`. Nessuna modifica produzione, esecutore, mutazione dati persistenti o commit Git.

**Proposta H.1 storica:** stato approvazione superato dalla decisione esplicita responsabile H.3; solo gli emendamenti ADR H.1 sono ora ACCEPTED. [Evidenze H.3](milestone-m13-gc-isolated.md) registrano esecuzione isolata; GC runtime resta disabilitata. Tabella pendente sotto registra consegna H.1 originale, non stato approvazione corrente.

## Autorità esistente e blocco esatto

Rivisti entrambe le [roadmap](implementation-roadmap.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), contratti storage/APFS/CURRENT e canonici, entrambi i [report G](milestone-m13-live-switch.md), entrambi i [report H](milestone-m13-gc-preliminary.md), planner GC, switch G, recovery combinato, proprietà trasferimenti F/G e lifecycle writer WAL. M13 comprende snapshot/compaction/install/cleanup entro T-015/T-016/T-026; M14 mantiene checker generale indipendente. Nessuna modifica scope roadmap o criterio di accettazione.

H ha completato InspectGC/RevalidateGC readonly. Emette sempre AuthorizedDeletes vuoto e blocchi retention_policy_not_defined ed execution_ownership_and_pins_not_verified. Known/Epoch/Items sono dichiarazioni sintetiche, non pin reali, ownership, prova pubblicazione o capacità durevole di eliminare. G ha provato switch/replica limitati conservando vecchi file; né G né H hanno dimostrato deletion safety.

Contratti approvati richiedono eleggibilità/retention, proprietà reale e gestione cleanup parziale prima dell'esecuzione. Ordine storico pubblicazione→eliminazione necessario, non regola completa di eleggibilità. Questa proposta fornisce decisioni da rivedere; scriverla non le approva e non rimuove blocchi H. Semantica sessioni ADR-010 accettata e parti ADR-005 adottate storicamente invariate. Emendamenti aggiunti sotto STESSI identificatori ADR con stato esplicito pendente; nessun ADR o identificatore formale requisito/test nuovo assegnato.

## Alternative e scelta proposta

| Alternativa | Punto di forza | Limite | Raccomandazione |
|---|---|---|---|
| A — nessuna cancellazione automatica; solo autorizzazione esplicita | Comportamento attuale; modello errore semplice, conserva evidenze e trasferimenti. | Vecchi/staging possono raggiungere cap 32 MiB; nessuna promessa storage sostenibile. | Default operativo fino ad approvazione design E prove implementative. |
| B — conserva numero di generazioni recenti | Ordine deterministico e report semplice. | Due snapshot non implicano WAL utile, checkpoint corretto, sessioni complete o pin; conteggio/età non provano storia o recuperabilità. | Rifiutata come predicato sufficiente; numeri ordinano solo candidati già provati. |
| C — recuperabilità verificata e chiusura dipendenze | Prove esplicite stato autorevole, archivio storico, writer e trasferimenti. | Più validazioni, spazio potenzialmente non liberabile e rifiuti conservativi. | Prima policy isolata proposta sotto: generazione attiva completa più precedente coerente verificata indipendentemente, tutte le dipendenze protette, eliminazione solo generazioni intere. |

**Minimo PROPOSTO:** conservare A attiva autorevole e, quando si valuta l'eliminazione, almeno una B precedente distinta verificata con intera chiusura recovery autonoma. Una è riserva storica minima, non massimo generazioni o prova dal mantenimento di due file. Conservare tutte le generazioni aggiuntive protette da riferimenti/incertezza. Nessun TTL, sweep più vecchi, eviction per spazio o fallback last-known-good universale.

Se nessuna B qualificata esiste—directory con una generazione o precedente snapshot senza proprio WAL inclusi—**bloccare TUTTO il cleanup, anche temporanei/orfani**. Non ridurre minimo silenziosamente. Futuro permesso solo-temporanei potrebbe essere approvato separatamente, ma non è questa raccomandazione. A quota piena rifiuto/stop secondo riserve esistenti; mai eliminare A/B/pin per fare spazio. Due immagini massime 8 MiB più due WAL massimi 8 MiB e control possono non entrare in 32 MiB: disponibilità/rotazione possono fermarsi. Policy non garantisce reclamation prolungata limitata.

## Catene recovery e prova sufficiente concreta di eleggibilità

A selezionata solo da CURRENT valido, IDENTITY/config v2 esatta, hash/base QSN1 canonici e WAL completo. Validare termine/voto locali correnti, C,N, sequence fisica, termine confine e ogni entry committed/speculativa. Recuperare A su modello nuovo solo fino a C, con A=L=C; confrontare KV completi, byte logici, sequence/fingerprint/kind/risultato CAS riuscito o fallito cached originale di ogni sessione. Nessun commit confermato o nuovo quorum dedotto da confronto GC.

B storica deve recuperare indipendentemente il PROPRIO checkpoint usando propri snapshot/WAL completi e dipendenze identità/profilo condivise conservate. Può rappresentare C_B<C_A e termine/voto precedenti. È archivio, **non autorità per rollback CURRENT o servire stato confermato**. Mai prendere suffisso/voto di A per chiamare autonoma una B rotta. CURRENT corrotto ancora errore chiuso; selezionare archivio non corrente per recovery runtime richiederebbe protocollo ripristino separatamente approvato che preservi commit confermati e termine/voto locali correnti. Nessun protocollo del genere proposto qui.

Per il primo esecutore isolato, usare questo predicato deliberatamente sufficiente, non necessario, per dimostrare copertura di G completa e chiusa da parte di A:

```text
base_G <= S_A <= C_G <= C_A <= N_A
N_G <= N_A
term_G[S_A] = term_A[S_A]
all canonical entries G[S_A+1..N_G] equal A at those indices, speculative included
replay G's committed prefix through S_A -> complete canonical KV/session image = image_A
currentTerm_A >= currentTerm_G
if terms equal and vote_G is nonempty, vote_A = vote_G
```

Replay fino a S_A consentito nella prova solo perché S_A<=C_G: nessuna speculativa G promossa a committed per comodità. A può avere entry successive aggiuntive. Nessun voto/checkpoint vecchio riscritto. Uguaglianza byte e confronto immagine/risultati completi affiancano controlli indice/termine; uguale KV non basta. Se G non ha overlap necessario, contiene suffisso speculativo diverso/non coperto, ha metadati contraddittori o non prova copertura, conservarla. Ottimizzazione con bridge/storia richiede nuove evidenze riviste, non predicato allentato.

Candidati riserva precedente: directory gen-N canoniche complete e chiuse con ordinale allocazione inferiore ad A, recovery indipendente E prova copertura coerente sopra. Scegliere B con maggiore ordinale numerico **fra candidati già provati**. Tie-break non dimostra salute, precedente pubblicazione o autorità; generazione completa pronta non dichiarata ex-CURRENT dal solo nome. Ordinali non correnti superiori ad A, staging, prove mancanti e provenienza non supportata protetti. Nessuna qualificata: bloccare tutto cleanup. Stessa prova per ogni altra generazione valutata per rimozione. Generazioni protette non devono essere uguali fra tutti i nodi Raft.

## Protected set e contratto planner

Sia closure(X) l'insieme di ogni file necessario dagli archi dipendenza di X. La proposta definisce:

```text
P = closure({CURRENT, IDENTITY, LOCK, A, B})
    union closure(all reader/transfer/writer/publication/recovery references)
    union all incomplete, unknown, contradictory or quarantined objects
Eligible(G) = canonical_complete_closed(G)
              and independent_recovery(G) and covered_by_A(G)
              and files(G) intersect P = empty
              and actual_coordinator_revalidation(G)
              and no unresolved inventory/authority/reference blocker
```

CURRENT resta unico manifest; generazione contiene ancora solo snapshot e wal, senza segmenti WAL eliminabili indipendentemente. Proteggere coppia e directory intere, hard state, checkpoint commit e suffisso speculativo di ogni generazione protetta. CURRENT.tmp è intento non pubblicato e protegge target; staging con pubblicazione attiva e artefatti abbandonati/incerti restano in P. Nessun metadato di classificazione dipendenze rimosso prima dei file che protegge.

Futuro planning produce dipendenze ordinate deterministicamente, motivi keep/deny, evidenze validazione, identità esatte root/file e fingerprint contenuti, descriptor A/B protetti, epoch generazione/riferimenti, target preciso limitato e ricontrolli immediati. Checksum osservazione H non è autenticazione o permesso. Solo capacità esecuzione isolata nuova esplicitamente approvata può consumare prove validate; modificare AuthorizedDeletes in valore Go non concede nulla. Incognite bloccano esecuzione, non vengono riparate o nascoste con rename.

## Pin, writer e ordine lock proposti

Primo perimetro implementativo dopo approvazione: **un processo, root temporanea privata esplicitamente creata, nessun service Raft attivo, nessuna mutazione WAL o pubblicazione attiva**. Coordinatore solo test possiede LOCK stabile esistente e descriptor root confinati; valida IDENTITY/CURRENT prima di mutare. Writer attivo ovunque nella root o consumatore non tracciato/multiprocesso causano busy/rifiuto GC, non sospensione commit live. Capacità offline isolata, non opzione runtime o mutex aggiunto al commit ordinario.

Registro generazioni della root traccia handle reali per kind e stati live, retiring, retired, quarantined. Sotto STESSO mutex registro acquisire protezione prima di scegliere/aprire/accodare uso immagine. Retiring/quarantined rifiutano acquisizione. Errori apertura/validazione rilasciano solo dopo chiusura riuscita di ogni descriptor/risorsa aperta. Fine lettore significa Close/completamento worker reali, non cancellazione chiamante.

InstallSnapshot conserva identità originale generazione/immagine occupata dall'acquisizione sorgente durante ogni operazione pendente/retry fino a completamento protocollo finale e nessun worker/handler risposta ancora utilizzatore. ACK perso, timeout e chiamante che abbandona attesa non rilasciano protezione. Stop/join espliciti del lavoro trasporto e ownership risolta prima del rilascio; obsolete/resume conserva riferimento fino al completamento della prosecuzione correlata necessaria o abbandono definitivo di tutto il lavoro. Vecchia immagine pinned attraverso switch G resta protetta. Deadline o timer scaduto da soli non certificano rilascio.

Pin writer parte prima dell'apertura in mutazione. Retirement vecchio writer richiede append accettate drenate, risultati flush/Sync obbligatori, CURRENT nuovo selezionato, writer/token nuovi validati e **Close vecchio verificato**. Store.TransitionSnapshot già rende inutilizzabile su errori callback/riapertura/Close; nessun rilascio GC deducibile dal nome generazione aggiornato. Close fallito/incerto conserva protezione/quarantena. Coppia attiva sempre protetta anche con writer chiuso per sessione isolata.

Ordine lock/ammissione: proprietà LOCK root esistente → sessione mutazioni/ammissione root → mutex registro breve → handle generazione/file. Mai lock service/core/applier acquisiti dal registro; nessuna chiamata rientrante Store mentre possiede WAL.mu. Sotto mutex breve rivalidare epoch/identità piano e zero riferimenti target, poi marcare atomicamente UNA G retiring. Rilasciare mutex prima dell'I/O filesystem. Sessione mutazioni root esclusiva impedisce cambi CURRENT/namespace/WAL; retiring impedisce nuovi pin target nella finestra check→unlink. Ricontrollare prima di OGNI unlink/rmdir; vietata semplice rilettura refcount seguita da rilascio di tutte le esclusioni.

Scenario piano→nuovo pin→delete ha due esiti leciti: pin vince ed esecuzione rifiuta/ripianifica; oppure retiring vince e acquisizione pin rifiuta, scegliendo sorgente approvata ancora live. Nessuna apertura intermedia non protetta lecita. Switch/nuovo termine/commit/riferimenti cambiati fra osservazione e ammissione mutazione invalidano ticket; primo esecutore isolato mai concorrente a queste mutazioni.

Handle volatili sufficienti SOLO in questa sessione limitata, singolo processo e cooperativa: morte processo termina descriptor/lavoro; restart acquisisce LOCK/identità sessione nuovi, invalida vecchi ticket e riconcilia prima di nuovo lavoro. Partecipanti sopravvissuti ignoti bloccano GC. Non significa che contatori RAM bastino a futura GC multiprocesso/RPC live; lease durevoli o restart fencing più forte richiedono design runtime e test separati.

## Cleanup parziale: stop conservativo, nessun journal persistente nuovo

Confrontati journal intento GC persistente riprendibile ed esecutore iniziale che pulisce una generazione chiusa conservando ogni residuo interrotto. **Raccomandato inizialmente il secondo**: nessun record durevole, namespace o profilo/versione nuovi; nessuna ripresa automatica dopo crash. Policy errori conservativa completa, con costo di residui che possono bloccare GC e consumare quota. Ripresa durevole richiederebbe codifica canonica, fixture C-01, autorità e regole Sync/restart proprie approvate; non implicitamente approvata dalla proposta retention.

Solo dopo tutte le precondizioni/prove protette e ammissione retiring atomica, ordine proposto:

1. Rivalidare root/directory target vincolate, CURRENT e A/B, identità/contenuto file snapshot/WAL esatti e zero riferimenti target. Tenere protezioni lettura A/B. Nessun writer/pubblicazione attivo.
2. Unlink solo G/wal tramite handle directory validata; verificare esito e Sync directory G. Mai segmento A/B o scarto speculativo indipendente.
3. Rivalidare sessione, sorgenti protette e file rimanente atteso; unlink G/snapshot; Sync directory G.
4. Richiedere stessa directory G ora vuota senza figli ignoti; rimuoverla relativamente alla root vincolata; Sync root. Solo ora rimozione completa; conteggiare file sopravvissuti senza dichiarare blocchi SSD fisici liberati.

Ogni namespace intermedio conserva A/B completi e sorgenti pinned. G condannata, fuori P, senza reader/writer e mai target recovery. G/wal assente dopo step 2 non viene riparato o accettato come generazione valida. CURRENT/IDENTITY/LOCK mai riscritti o rimossi dalla GC. Serie unlink non trattata come transazione.

| Interruzione | Esito proposto e comportamento restart |
|---|---|
| Prima primo unlink o rifiuto ammissione | Nessun file rimosso; scartare ticket obsoleto, conservare tutto e ripianificare solo su prove nuove. |
| Errore unlink o dopo una rimozione riuscita | Stop immediato, conservare residuo esatto, quarantena G e blocco ulteriore GC. A/B sole chiusure recovery testate; mai inventare dati mancanti. |
| Unlink riuscito, Sync directory fallito | Durabilità namespace incerta, nessuna dichiarazione successo completo/spazio; niente rollback o ripetizione cieca; verificare CURRENT/residuo reali dopo restart. |
| Shutdown/cancellazione durante syscall | Stop nuove ammissioni, join operazione reale ed esito incompleto/incerto; nessun rilascio protezione con I/O ancora in corso. Nessun altro stage eliminazione. |
| File candidato già assente nella validazione iniziale | Rifiuto stale/invalido. Dati attivi/conservati mancanti sono errore recovery, mai successo GC. |
| Richiesta completata ripetuta nella stessa sessione | Risultato terminale cached senza nuova azione filesystem. Richiesta parziale/fallita non prosegue automaticamente. |
| Restart processo dopo cleanup parziale | Coordinatore/ticket nuovi; residuo incompleto noto o sconosciuto conservato e GC bloccata. Validare/recuperare CURRENT e B conservata senza fallback. Nessun cleanup bootstrap ordinario. |
| Switch o nuovi pin durante batch ammesso | Sessione mutazioni root rifiuta/differisce mutazione; registro rifiuta pin target. Ammissione rilasciata solo dopo completamento verificato o terminazione in quarantena. |

Nessun rollback dati: G non protetta eliminata non ricostruita, CURRENT mai riportato a B. Rollback operativo significa disabilitare GC, conservare evidenze rimaste e recuperare esplicitamente A. Futura procedura smaltimento residui autorizzata manualmente deve fornire nuove prove, non rinominare corruzione come cleanup vecchio riuscito. Test cleanup parziale devono provare reader/recovery attivi invariati anche quando planner H conservativo segnala directory vecchia incompleta.

## Confinamento percorsi e gate capacità proposti

Consentita solo root APFS temporanea sintetica privata appena creata dal coordinatore. Vincolare descriptor root/directory generazione e confrontare device/inode con nomi previsti, profilo e piano approvato esatto; rifiutare escape assoluto/relativo, `..`, nomi non canonici, symlink, hardlink, figli inattesi, speciali, identità cambiate e mismatch filesystem/mount. Operazioni relative ai descriptor no-follow su nomi letterali snapshot/wal e directory generazione validata, non path del chiamante o test prefisso stringa. os.Root Go 1.27.4 offre operazioni confinate, ma segue symlink interni e non vieta mount; né esso né unlink ordinario costituiscono primitiva atomica “unlink solo questo inode”.

Garanzia identità check→unlink richiede quindi anche esclusione **cooperativa delle mutazioni namespace** dell'intero target ammesso, imposta da sessione/registro e proprietà privata del test. Nessun mutatore filesystem same-UID ostile/non tracciato supportato. Se esclusione, posizione root, appartenenza target o capacità piattaforma non dimostrabili, rifiuto prima delle mutazioni. Test devono forzare sostituzioni attorno all'ammissione e provare rifiuto/blocco serializzato, senza fingere che stat finale chiuda TOCTOU. Esecutore che non soddisfa modello confinamento resta bloccato. Nessuna operazione filesystem/prova capacità eseguita in H.1.

## Decisioni per approvazione esplicita del responsabile

Tutte le righe **PENDING APPROVAL**, indipendentemente dalla readiness del report.

| Decisione | Opzioni considerate | Proposta raccomandata | Motivo | Rischio residuo | Conseguenza codice | Evidenze richieste | Stato |
|---|---|---|---|---|---|---|---|
| Retention | A conserva tutto; B conteggio; C prove | C, A attiva + una B precedente autonoma qualificata + protected set; senza B blocco TUTTO cleanup | Salute prima conteggio; determinismo dopo prove | Rifiuto spazio/storie vecchie non provabili | Nuovo predicato policy; planner H invariato ora | Matrice 1–5, 13–15 | PENDING APPROVAL |
| Recuperabilità/copertura | Solo KV; stato/suffisso completi esatti; rollback archivio | Predicato sufficiente esatto; B solo al proprio C, niente fallback automatico | Commit, voto, CAS/dedup conservati | Garbage sicura talvolta conservata | Modello prove readonly, nessun quorum inventato | Matrice 2–5, 13–15 | PENDING APPROVAL |
| Pin | Dichiarazioni sintetiche; registro reale; lease persistenti | Registro handle singolo processo reale, gate retiring; lease runtime più forti rimandati | Acquire vs delete atomici; scope iniziale limitato | Attori ignoti/multiprocesso non supportati | Coordinatore/handle isolati nuovi, non fiducia in Known=true | Matrice 6–7, 20 | PENDING APPROVAL |
| Writer WAL | Nome non referenziato; drain/Sync/Close provati | Tutte mutazioni quiescenti nel run isolato; nessun errore vecchio Close ignorato | Nessuna append su generazione eliminata | Nessuna promessa disponibilità GC live | Certificato owner e rifiuto busy | Matrice 4–5, 8–9 | PENDING APPROVAL |
| Rivalidazione | Solo rilettura hash; epoch più esclusione | Epoch/identità reali aggiornate + sessione root + retiring atomico | Nessuna finestra piano→pin→unlink | Assunzione namespace cooperativo | Esecutore accetta capacità nuova, non GCPlan editato | Matrice 7–9, 16–18 | PENDING APPROVAL |
| Cleanup parziale | Journal/ripresa automatica; stop/quarantena | Una generazione, Sync verificato ogni step, residui conservati; nessuna ripresa automatica/journal nuovo | Ogni intermedio protegge A/B; nessun formato extra | Residui possono bloccare GC/quote future | Stato risultato/ticket terminale ed errori espliciti | Matrice 10–12, 19–20 | PENDING APPROVAL |
| File sconosciuti | Rimozione età/nome; conservazione evidenze | Conservare ignoti/corrotti/incompleti; bloccare cleanup | Appartenenza/abbandono non provati | Intervento amministrativo | Nessun RemoveAll generico o repair silenzioso | Matrice 3, 13, 16–18 | PENDING APPROVAL |
| Runtime futuro | Abilitare con policy approvata; fase separata | Nessuna attivazione; gate service/pin/recovery/latenza separato dopo prove isolate | Approvazione policy non è accettazione implementativa | GC runtime ancora assente | Nessuna modifica CLI/bootstrap/HTTP/trigger | Evidenze complete C-02/C-03 e T-015/T-016/T-026 | PENDING APPROVAL |

Approvazione deve identificare esplicitamente **emendamenti H.1 proposti ad ADR-005/ADR-010** e righe/condizioni scelte da parte del responsabile. Approvazione parziale/ambigua non deroga altre righe. Approvazione permetterebbe incarico implementativo isolato separato subordinato a test capacità/conformità; non rende H completata o abilita GC runtime. Nessuna approvazione ricevuta in questa fase.

## Matrice test eseguibile solo dopo approvazione

Fixture comune minima: A=gen-3 a S=4,C=6,N=7; B=gen-2 a base 2,C=6,N=7; candidata G=gen-1 a base 0,C=6,N=7. Identità/config v2 condivise, confini validi corrispondenti, CAS riuscito/fallito, read/noop e retry duplicato nella storia committed; indice 7 PUT speculativa. Storia/immagini byte esatte complete registrate col futuro test, non inventate come prove già eseguite. Casi variano baseline. Salvo specifiche diverse: processo singolo/copia temporanea privata, canali/barriere, deadline <=10 s/caso, una candidata e massimo tre generazioni; nessuno stress/riempimento SSD. Un figlio posseduto limitato solo per crash; nessun nuovo cluster necessario nella prima matrice isolata.

| Caso / criterio esistente | Variazione iniziale | Invariante ed esito atteso | Metodo dopo approvazione | Stato evidenza |
|---|---|---|---|---|
| 1 — corrente, T-016 | Piano include erroneamente A/control | Rifiuto target intero; CURRENT/IDENTITY/LOCK/A invariati | Piano/capacità negativo e inventario byte completo | PLANNED / NOT RUN |
| 2 — precedente valida, T-016 | B sana, tutti controlli copertura G passano | Conserva B completa; rimuove solo G col protocollo approvato; A/B recuperabili indipendentemente | Confronti stato/file completi a store chiusi | PLANNED / NOT RUN |
| 3 — precedente inutilizzabile, T-016 | Snapshot B presente ma WAL mancante/corrotto; variante generazione singola | Non conta B; blocca TUTTO cleanup inclusi temporanei; nessun repair | Copie sintetiche corrotte, zero rimozioni | PLANNED / NOT RUN |
| 4 — WAL necessario, T-016 | G contiene entry/checkpoint committed senza prova copertura A | Rifiuta copertura; conserva G/metadati | Varia C/termine/suffisso raw, oracolo replay dettagliato | PLANNED / NOT RUN |
| 5 — WAL speculativo, T-016 | Indice 7 G assente/diverso in A | Conserva G; mai applicare speculative per ottenere KV uguale | Entry raw e macchina nuova solo committed | PLANNED / NOT RUN |
| 6 — trasferimento pinned, T-015 | Handle registro reale occupa G su risposta persa/retry | G non passa retiring; sorgente immutabile utilizzabile | Driver trasferimento finito + lifetime worker/handle espliciti, nessuna GC live | PLANNED / NOT RUN |
| 7 — nuovo pin contro vecchio piano, T-015/T-016 | Pausa fra piano e ammissione retiring | Pin vince→rifiuto GC; retiring vince→rifiuto pin; mai apertura non protetta | Due schedule con canali, coordinatore reale non Known sintetico | PLANNED / NOT RUN |
| 8 — writer attivo, T-016 | Writer o Sync/Close pendente su qualsiasi generazione root | Rifiuto busy; commit non attende GC; Close fallito conserva protezione | Writer fake/reale piccolo bloccato con token esatti generazione | PLANNED / NOT RUN |
| 9 — switch dopo piano, T-016 | CURRENT/sequence WAL/termine/commit nuovi dopo osservazione | Ticket vecchio invalido; protected set nuovo richiesto | Switch limitato stile G prima ammissione mutazione | PLANNED / NOT RUN |
| 10 — cleanup parziale, T-016 | Stop dopo ciascuno stage WAL/snapshot/dir | A/B recuperabili; residuo esatto conservato/quarantinato; nessuna prosecuzione automatica | Cut nominati, log namespace/byte e recovery dettagliato | PLANNED / NOT RUN |
| 11 — unlink fallito, T-016 | EACCES/EIO/ENOENT prima/dopo possibile effetto syscall | Nessun falso successo completo; stop primo effetto incerto, conserva resto | Seam filesystem finito, report rimossi reali/incerti | PLANNED / NOT RUN |
| 12 — Sync directory fallito, T-016 | Unlink riuscito, barriera directory successiva fallisce | Durabilità incerta, nessun rollback/spazio rivendicato; A/B invariati | Fault barriera verificata e recovery CURRENT nuovo | PLANNED / NOT RUN |
| 13 — autorità invalida, T-016 | CURRENT checksum/hash/base o IDENTITY discordi | Nessun fallback/cleanup; conserva tutte evidenze | Inventari esatti prima/dopo e reader invariati | PLANNED / NOT RUN |
| 14 — recovery dopo GC, T-016 | Rimozione G eleggibile riuscita | KV/byte logici/sessioni/sequence/digest/risultati CAS, C/A/L, termine/voto/base/N e speculative intere preservati | Recovery A nuova due volte e B autonoma verificata | PLANNED / NOT RUN |
| 15 — retry dopo recovery, T-015 | CAS riuscito/fallito originali conservati; KV poi diverso | Retry committed mantiene risultato/indice originali; risultato read nel proprio slot | Entry retry/read committed isolate nuove dopo chiusura sessione GC; accettazione quorum live separata | PLANNED / NOT RUN |
| 16 — traversal, T-016 | Escape assoluto/relativo o path piano alterato | Rifiuto prima mutazioni; marker esterno sintetico byte identico | Negativi capacità descriptor confinati | PLANNED / NOT RUN |
| 17 — link/sostituzione, T-016 | Symlink/hardlink/root o generazione sostituiti | Rifiuto o serializzazione prima unlink; nessuna identità non verificata/cross-mount | Canali attorno ammissione/handle e primitive piattaforma verificate | PLANNED / NOT RUN |
| 18 — figlio ignoto, T-016 | File inatteso, figlio extra o pubblicazione incompleta | Conserva oggetto e blocca batch; nessuna eliminazione ricorsiva cieca | Fixture nomi opachi, ogni azione prevista/reale ispezionata | PLANNED / NOT RUN |
| 19 — cleanup ripetuto, T-016 | Ticket successo duplicato; target mancante ticket nuovo; errore parziale | Successo cached senza azioni nuove; assenza nuova/stato parziale rifiutano | Ripete stessa sessione poi coordinatore nuovo, confronta log azioni | PLANNED / NOT RUN |
| 20 — crash/restart, T-016 | Uscita prima unlink, fra unlink/Sync o stage | Recovery CURRENT A, conserva B/residuo; sessione nuova rifiuta vecchi ticket e non pulisce automaticamente | Figlio posseduto, timeout <=8 s, join, directory sintetiche intatte | PLANNED / NOT RUN |

Ogni caso registra piano/protected set iniziali, epoch, operazioni reali, primo errore iniettato/campo divergente, insiemi rimossi/conservati/incerti e recovery ripetuto. Budget tempo/risorse esaurito significa inconclusive, non pass. Piccola variante quote dei casi 3/10/12 sotto T-026 deve simulare limiti vecchio+nuovo+staging/control/protetti e rifiutare senza sacrificare A/B; report RSS/CPU/picco completo resta al gate roadmap. Nessun identificatore ufficiale T/AC nuovo o condizione indebolita.

## Gate, evidenze esistenti e accettazione prima del codice

| Gate / obiettivo ufficiale | Evidenze A–H esistenti | Collegamento decisioni/test H.1 e prove mancanti | Stato |
|---|---|---|---|
| C-01 / OQ-05 — conformità identità/formati canonici | Profilo v2, QSN1/payload v1, CURRENT/fixture verificati; H non cambia codifica | Scope iniziale senza journal proposto conserva byte; intento durevole futuro richiede approvazione schema/versione/fixture separata | Confermato solo per formati esistenti; nessuna accettazione nuova |
| C-02 / OQ-01 — barriere storage/autorità/errori verificati | Primitive locali, pubblicazione/recovery/switch A–G e osservazioni H | Casi 1–5, 8–14, 16–20 devono provare ordine delete, confinamento esatto, namespace parziale e Sync/Close falliti; approvazione policy insufficiente | CONDITIONALLY READY complessivamente |
| C-03 — safety applicazione/log/sessioni/lifecycle | Drain M02, recovery solo committed, epoch/waiter/trasferimento occupato F/G; riferimenti dichiarati H | Casi 4–9, 14–15, 19–20 richiedono riferimenti reali, no token obsoleti, confronto stato/dedup/slot completi | CONDITIONALLY READY |
| T-015 / FR-015 / AC-015 — installazione follower molto arretrato con retry chunk/cambio termine; hash, sessioni, indici finali | Catch-up/switch isolati e RPC controllati A–G; H protegge sorgenti dichiarate | Casi 6–7, 9, 15 e futura integrazione runtime reale devono preservare sorgenti dopo rimozioni reali; nessuna prova eliminazione oggi | Completo APERTO |
| T-016 / FR-016 / AC-016 — ogni cutpoint pubblicazione/cleanup lascia generazione recuperabile | Pubblicazione/file/processi B–G; H nessuna eliminazione | Casi 1–14, 16–20 aggiungono unlink/Sync/cleanup parziale/restart senza fallback mancanti; accettazione runtime separata | Completo APERTO |
| T-026 / NFR-006 / AC-026 — quote dataset/code/disco simulato; errori, RSS, CPU, picco spazio | Cap/riserve A–G; planner readonly limitato H | Protected set può superare picco disponibile; rifiuto simulato e residui conteggiati richiesti; evidenze sostenute runtime/GC/RSS/CPU/picco assenti | Completo APERTO |

Prima di implementare eliminazione: approvazione esplicita responsabile di emendamenti ADR/righe, incarico isolato separato, piano capacità/fixture piccole esatto e revisione autorità CURRENT invariata. Prima implementare/superare test policy/coordinatore/confinamento **senza unlink**; solo dopo introdurre esecutore isolato e matrice distruttiva-solo-copie-test nel gate autorizzato. Test superati non abilitano automaticamente GC runtime o chiudono M13. Nessuna promessa di power loss fisico o prova Raft generale.

## Verifiche e consegna in questa fase

H.1 modifica solo documentazione. Controllati coerenza proposta/traduzione, comportamento API/sorgenti esatti esistenti, dipendenze/ordine lock, matrice 20 casi rispetto obiettivi T/AC esistenti, link relativi, tabelle, blocchi tecnici e stati. Nessun build/test/benchmark Go, cluster, subprocess di test, setup dati persistenti, unlink, riscrittura CURRENT o invocazione planner necessario/eseguito in H.1; risultati registrati H restano storici. Nessuna evidenza deletion safety o percentuale copertura nuova dichiarata.

Verifiche statiche superate: 154 file Markdown, 76 coppie linguistiche, 2.381 link relativi, 156 tabelle e 47 esempi tecnici corrispondenti; nessun errore. `git diff --check` superato. Le modifiche comprendono solo queste due nuove relazioni e dieci file di documentazione/indice esistenti. File Go di produzione (64), file test Go (86), dipendenze, fixture, roadmap e criteri di accettazione invariati.

## Stato finale e consegna al responsabile

**POLICY PROPOSAL READY FOR APPROVAL.** Emendamenti H.1 ADR-005/ADR-010 restano PROPOSED/PENDING APPROVAL; decisioni accettate precedenti invariate. **Fase H ancora BLOCKED all'esecuzione; M13 PARTIALLY COMPLETED.** C-01 conformità esistente confermata; C-02/C-03 CONDITIONALLY READY; T-015/T-016/T-026 completi aperti. Approvazione esplicita richiesta su retention/copertura, pin reali, retirement writer, rivalidazione atomica, cleanup parziale/scelta senza journal, file ignoti e gate runtime separato.

Nessun esecutore, eliminazione, modifica bootstrap/API/fixture/produzione, trigger automatico, GC runtime o M14. Comportamento operativo conserva ogni generazione. Budget aggiuntivo 0 €; progetto offline/libreria standard e Mac M5/32 GB esistenti, sole verifiche statiche, nessun cloud/API a consumo/software/hardware/GPU/VM/Docker, stress o scrittura intensiva; nessun processo lasciato attivo. Nuovo incarico dopo approvazione può iniziare conformità/coordinamento isolati, senza trattare proposta come accettata o autorizzare implicitamente eliminazione. Nessun commit Git.
