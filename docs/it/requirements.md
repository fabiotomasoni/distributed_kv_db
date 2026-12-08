# Requisiti verificabili

[Indice](README.md) · [English](../en/requirements.md)

**Lettura corrente — 8 dicembre 2026:** M01–M16 accettate nei perimetri documentati. [Audit finale e registro completo requisiti/evidenze](final-project-organization-review.md). Le affermazioni datate seguenti registrano design/fase originari, non lo stato implementativo attuale. Per i comandi correnti usare [operatività managed v2](milestone-m13-operational-closure.md) e [demo M16](milestone-m16-acceptance.md); contratti originali ed esiti storici conservati.

**Stato: progetto pre-implementativo, revisione 0.2 — 18 novembre 2026. Nessuna funzionalità o misura è verificata.**

## Regole normative

“Deve” identifica un requisito verificabile; “obiettivo” un valore ancora da misurare. Tutti i requisiti sono **Must** per la prima versione completa, salvo NFR-005 (Should: report obbligatorio, soglie da fissare dopo baseline). L'assegnazione a una milestone non è un risultato. I test e i criteri seguenti sono pianificati, non eseguiti.

La motivazione è esplicitata dal problema nella seconda colonna: identità evita alias di voto; ordine e quorum evitano divergenze; storage sostiene il modello crash; limiti e offline rendono il progetto realizzabile sull'hardware disponibile. Dettagli operativi: [API](api-specification.md), [Raft](raft-consensus.md), [storage](storage-and-recovery.md).

| ID | Requisito e motivazione | Priorità | Accettazione oggettiva | Verifica |
|---|---|---|---|---|
| FR-001 | **Avvio e identità**. Validare node_id univoco e directory esclusiva prima di aprire listener. **Motivo:** Evitare alias e accessi concorrenti allo stesso storage. | Must | Tre directory e tre identità distinte; seconda istanza rifiutata. | AC-001 / T-001 | 
| FR-002 | **Configurazione statica**. Accettare solo tre membri e stesso cluster_id e config_hash. **Motivo:** Evitare cluster incompatibili e maggioranze diverse. | Must | Manifest divergente o membro duplicato impedisce avvio. | AC-002 / T-002 | 
| FR-003 | **RPC peer**. Scambiare RPC versionate con identità validata e limiti. **Motivo:** Contenere input errati prima del consenso. | Must | Payload malformati respinti senza mutare stato. | AC-003 / T-003 | 
| FR-004 | **Elezione**. Eleggere con maggioranza e voto persistente unico per termine. **Motivo:** Impedire leader concorrenti nello stesso termine. | Must | Nessun termine con due leader in traccia, inclusi crash dopo voto. | AC-004 / T-004 | 
| FR-005 | **Heartbeat**. Inviare AppendEntries vuoti e timer senza busy loop. **Motivo:** Mantenere leadership stabile a riposo. | Must | Leader stabile non produce elezioni spurie nel simulatore senza guasti. | AC-005 / T-005 | 
| FR-006 | **Replica e conflitti**. Riconciliare suffissi non committed preservando prefissi. **Motivo:** Riparare divergenze senza perdere decisioni. | Must | Log divergenti convergono senza sovrascrivere entry committed. | AC-006 / T-006 | 
| FR-007 | **Commit**. Committare mediante matchIndex di maggioranza e termine corrente. **Motivo:** Impedire commit non sicuri dopo elezione. | Must | Entry vecchia non committed soltanto contando repliche. | AC-007 / T-007 | 
| FR-008 | **Apply ordinato**. Applicare una volta per indice il prefisso committed in ciascuna ricostruzione della macchina a stati; replay dopo restart non è un nuovo effetto logico. **Motivo:** Ottenere repliche deterministiche. | Must | Stessa sequenza produce stesso stato e risultato su tre nodi. | AC-008 / T-008 | 
| FR-009 | **PUT/GET/DELETE**. Esporre operazioni complete su chiavi e valori validi. **Motivo:** Offrire un contratto client non ambiguo. | Must | Assenza, valore vuoto e DELETE ripetuto rispettano la tabella API. | AC-009 / T-009 | 
| FR-010 | **CAS atomico**. Valutare confronto e aggiornamento come singolo comando applicato. **Motivo:** Evitare lost update su una chiave. | Must | Due CAS concorrenti stesso expected: al massimo uno cambia il valore. | AC-010 / T-010 | 
| FR-011 | **Sessioni client**. Serializzare sequenze client e conservare ultimo risultato replicato. **Motivo:** Evitare effetti duplicati. | Must | Retry identico non applica nuovamente; cambio payload è errore. | AC-011 / T-011 | 
| FR-012 | **Deadline e retry**. Classificare timeout dopo ammissione come esito incerto. **Motivo:** Non confondere assenza di risposta e rollback. | Must | Risposta persa dopo commit risolta da retry con stesso identificatore. | AC-012 / T-012 | 
| FR-013 | **WAL durevole**. Sincronizzare hard state e log prima di risposte Raft positive. **Motivo:** Rendere affidabili i voti e le repliche confermate. | Must | Cutpoint prima/dopo Sync preservano voto e prefisso confermato. | AC-013 / T-013 | 
| FR-014 | **Restart**. Ripartire follower ricostruendo soltanto stato committed provato. **Motivo:** Non esporre comandi speculativi dopo crash. | Must | Crash e restart non espongono suffisso non committed. | AC-014 / T-014 | 
| FR-015 | **Snapshot**. Includere mappa, sessioni, indice, termine e configurazione. **Motivo:** Recuperare anche peer senza il vecchio log. | Must | InstallSnapshot ripristina lo stesso stato e dedup. | AC-015 / T-015 | 
| FR-016 | **Compaction**. Eliminare vecchio WAL solo dopo pubblicazione durevole snapshot. **Motivo:** Limitare crescita senza eliminare dati necessari. | Must | Crash a ogni fase lascia almeno una generazione recuperabile. | AC-016 / T-016 | 
| FR-017 | **Diagnostica**. Esporre ruolo, indici e log senza dati utente. **Motivo:** Rendere i guasti spiegabili senza divulgare valori. | Must | Status e log correlano elezione e richiesta senza valori. | AC-017 / T-017 | 
| FR-018 | **Shutdown**. Fermare ammissione, chiudere worker e sincronizzare storage. **Motivo:** Evitare risorse orfane e arresti incoerenti. | Must | Arresto entro 5 s o terminazione segnalata con recovery successivo. | AC-018 / T-018 | 
| FR-019 | **Letture linearizzabili**. Completare GET solo dopo barrier corrente committed e applicata. **Motivo:** Bloccare letture obsolete dalla minoranza. | Must | Leader isolato non restituisce lettura locale come successo. | AC-019 / T-019 | 
| FR-020 | **Fault injection**. Riprodurre eventi rete, storage e processo con seed e traccia. **Motivo:** Riprodurre guasti rari. | Must | Due replay simulati hanno stessa sequenza di transizioni. | AC-020 / T-020 | 
| NFR-001 | **Safety**. Preservare Election Safety, Log Matching, Leader Completeness e State Machine Safety. **Motivo:** Proteggere il significato del consenso. | Must | Zero violazioni in suite deterministica finita; nessuna pretesa di prova esaustiva. | AC-021 / T-021 | 
| NFR-002 | **Linearizzabilità**. Rispettare ordine reale delle operazioni completate. **Motivo:** Rispettare ordine reale percepito dai client. | Must | Checker trova ordinamento legale per tutte le storie piccole previste. | AC-022 / T-022 | 
| NFR-003 | **Durabilità condizionata**. Conservare successi con maggioranza persistente recuperabile. **Motivo:** Conservare successi entro il modello dichiarato. | Must | Nessun successo perso nei test crash di processo del modello. | AC-023 / T-023 | 
| NFR-004 | **Tolleranza a un crash**. Progredire con due nodi sani e rete tempestiva. **Motivo:** Dimostrare disponibilità con una replica guasta. | Must | Dopo stabilizzazione, con storage/CPU disponibili e quote non sature, ripresa entro il target locale di 3 s. | AC-024 / T-024 | 
| NFR-005 | **Performance misurabile**. Misurare throughput, media, p95/p99 senza soglie inventate. **Motivo:** Confrontare modifiche usando evidenze. | Should | Report contiene campioni, errori, hardware e intervallo di misura. | AC-025 / T-025 | 
| NFR-006 | **Risorse limitate**. Rispettare cap logici, code e disco; misurare obiettivi RAM/CPU. **Motivo:** Proteggere il Mac già posseduto. | Must | Quota produce errore deterministico; profilo risorse e spazio di picco registrati. | AC-026 / T-026 | 
| NFR-007 | **Manutenibilità bilingue**. Mantenere documenti paralleli e decisioni tracciabili. **Motivo:** Permettere manutenzione senza divergenze linguistiche. | Must | Parità di file, identificatori e link verificata a ogni revisione. | AC-027 / T-027 | 
| NFR-008 | **Testabilità**. Iniettare tempo, random, rete e storage senza servizi esterni. **Motivo:** Separare core e ambiente reale. | Must | Una regressione si riproduce da manifest e seed salvati. | AC-028 / T-028 | 
| NFR-009 | **Portabilità ARM64**. Usare Go e libreria standard su darwin/arm64. **Motivo:** Evitare toolchain o hardware aggiuntivi. | Must | Build e test locali documentano toolchain e architettura. | AC-029 / T-029 | 
| NFR-010 | **Sicurezza locale**. Limitare bind a loopback, input e permessi. **Motivo:** Limitare esposizione accidentale e input ostili. | Must | Bind pubblico rifiutato, file privati, payload eccessivi respinti. | AC-030 / T-030 | 
| NFR-011 | **Offline**. Eseguire cluster e suite senza Internet dopo bootstrap. **Motivo:** Non dipendere da servizi esterni per funzionare. | Must | Con rete esterna disabilitata l’integrazione offline delle operazioni previste riesce; la presentazione finale è separata. | AC-031 / T-031 | 
| NFR-012 | **Zero spese**. Non richiedere servizi, acquisti o infrastrutture a pagamento. **Motivo:** Rispettare il vincolo economico assoluto. | Must | Inventario dipendenze e procedura non richiedono pagamenti né account obbligatori. | AC-032 / T-032 | 

La [matrice](traceability.md) associa ogni requisito a modulo, ADR, milestone e test. Nessun requisito può essere chiuso con la sola ispezione di un diagramma. Per NFR-001–003 i test costituiscono evidenza finita, non dimostrazioni universali.

## Precisazione dei contratti pre-M03

La [revisione](pre-m03-review.md) fissa [schema storage canonico](canonical-formats.md) e [contratto adattatore macOS condizionato](macos-storage-contract.md) per FR-013/FR-014/FR-015/FR-016, NFR-003/NFR-006. Nessun requisito/ID rimosso o indebolito: durabilità crash processo resta obiettivo; niente nuove garanzie crash OS o power loss. Aritmetica fixture formato è evidenza progettuale, non soddisfacimento AC-013/AC-023.

## Evidenze requisiti M05

FR-004/FR-005 dispongono di evidenze elezioni/heartbeat implementate in [M05](milestone-m05.md): AC-004/T-004 su 20 seed riproducibili split-vote/crash-dopo-Sync, AC-005/T-005 su 100 round heartbeat sani. NFR-001 e NFR-008 acquisiscono oracoli elettorali finiti/clock-storage-rete iniettati, senza chiudere tutta la safety Raft o requisiti replay futuri. NFR-009 build ARM64 nativa nuovamente superata. Nessun requisito eliminato o indebolito; elezione da sola non implica API/durabilità distribuita.

## Evidenze gate letture M10

[M10](milestone-m10.md): superati FR-019/AC-019/T-019 e porzione GET FR-009/AC-009/T-009. T-019 esegue seed 42/117/203 due volte con ordinamento eventi esplicito, isolamento dopo scarto messaggi in volo, ghost committed e oracolo read per slot indipendente. Superati test disco/apply/checkpoint bloccati, fixture GET HTTP/OpenAPI rigorose, storia HTTP cinque operazioni con ricerca ordini/controesempio indipendente e verifiche reali follower/failover/minoranza. Crash/restart tre processi verifica inoltre recovery dati confermati tramite GET, complementando AC-023/T-023 senza snapshot. Regressione completa M01–M09 e race mirato registrati nella relazione. M11 CAS/dedup/AC-012 e snapshot M13 restano aperti; checker generale AC-022/T-022 resta M14. C-03 acquisisce solo evidenze M10 lettore obsoleto/slot, non chiusura di ogni condizione.

## Evidenze gate CAS/sessioni M11

[M11](milestone-m11.md) soddisfa FR-010/AC-010/T-010, FR-011/AC-011/T-011 e FR-012/AC-012/T-012 per profilo sessioni v2 esplicito. Evidenze includono modelli indipendenti risultati/highwater ordinati, cap 1024 sessioni senza eviction, CAS canonico massimo, duplicato committed/cancellazione/shutdown bloccati, esclusione suffisso speculativo, tre seed riprodotti due volte, retry reale risposta persa/nuovo leader, CAS/duplicati concorrenti e recovery crash follower/leader/tutti processi. Nuovi vettori configurazione/identità/header testano confine compatibilità senza cambiare fixture vecchie. Conservati slot/partizione/replay GET e tutti test M01–M10. Evidenza dedup M11 C-03 soddisfatta; snapshot M13 e checker generale M14 aperti. Infrastruttura guasti/osservabilità/metriche M12 non implementata. Nessuna suite finita o race costituisce prova formale.

## Evidenze M12 e revisione M11

[M12](milestone-m12.md) soddisfa FR-017/AC-017/T-017, FR-020/AC-020/T-020 e NFR-008/AC-028/T-028: log redatti correlano elezione e timeout HTTP, metriche locali restano disponibili senza quorum, replay da manifest salvato è identico e rileva prima divergenza. Seed 7/42/117, partizione/heal, delay/drop/duplicate, crash/restart, short write/ENOSPC/Sync failure, modelli distinti e limiti inconclusive verificati. Revisione M11 controlla sequenze 12/11/13, gap/conflitto, cap 1024 e replay su macchina nuova. Regressioni profilo v1/v2/failover/recovery/GET/CAS mantenute; M13 snapshot e M14 checker generale restano aperti.

## Tracciabilità pre-M13

[Revisione](pre-m13-review.md): FR-015/AC-015/T-015, FR-016/AC-016/T-016 e sottoinsieme NFR-006/AC-026/T-026 restano requisiti M13 NON implementati; definita la matrice futura con dipendenze FR-011/FR-013/FR-014. C-01/OQ-05 chiuso soltanto nel design; nuovo percorso C-02/OQ-01 e C-03 snapshot CONDITIONALLY READY. M14 T-021/T-022/T-024/T-030/T-031 invariati.

## Stato requisiti M13 dopo Fase A

FR-015/AC-015/T-015 e FR-016/AC-016/T-016 restano parziali, NFR-006/AC-026/T-026 verificato soltanto per quote/copertura isolata della fase; nessun requisito rimosso. Copia e restore conservano FR-008/FR-011, ma non provano consenso o recovery end-to-end. [Relazione e limiti](milestone-m13-preliminary.md). M13 PARTIALLY COMPLETED; M14 non avviata.
