# M13 Fase M.4 — Proposta di chiarimento dell'accettazione AC-016

[Indice](README.md) · [English](../en/pre-m13-ac016-acceptance-review.md) · [Triage M.3](milestone-m13-crash-model-counterexample-triage.md) · [Modello M.2](milestone-m13-snapshot-namespace-model-implementation.md)

**Ratifica M.5 — 1 dicembre 2026: ACCEPTED.** Approvazione esplicita del responsabile: **AC16-01** accetta la riga Conteggio (C con sole finali qualificate per la clausola letterale); **AC16-02** accetta Separazione (P1-materiale, P1-finale, P2-autorevole e safety distinti); **AC16-03** accetta Esiti e profili (PASS/FAIL/INCONCLUSIVE per proprietà e dominio, senza promozioni fail-closed o fisiche). Verifica sul testo originale AC-016 positiva: nessun obbligo espresso di contare staging; testo ufficiale e altri contratti invariati. Solo chiarimento/reporting diagnostico, nessuna modifica al protocollo persistente o chiusura T-016/M13. Alternative e motivazioni seguenti conservate come storia della proposta; le diciture PROPOSED/PENDING APPROVAL sotto sono storiche. [Relazione M.5](milestone-m13-ac016-acceptance-reporting.md).

1 dicembre 2026. **AC-016 ACCEPTANCE PROPOSAL READY FOR HUMAN APPROVAL.** Tutte le regole di accettazione aggiuntive sotto sono **PROPOSED / PENDING APPROVAL**, non ACCEPTED. Testo ufficiale AC-016/T-016, decisioni M-NS, modello, oracoli e recovery invariati. M13 resta **PARTIALLY COMPLETED**.

## Baseline e autorità delle fonti

HEAD iniziale effettivo `e536cd6`, seguito da `03c5489`, `0e77abe`, `cea50ad`, `f6e2b05`. All'ingresso esistono soltanto i due documenti M.3 non tracciati, IT/EN: preservati byte per byte. M.2 è già nella baseline; il triage M.3 resta **COUNTEREXAMPLE TRIAGE COMPLETED — ACCEPTANCE DECISION REQUIRED**. Nessuna approvazione umana del chiarimento M.3 è presente. Nessun reset/clean o commit.

Durante M.4 HEAD è avanzato esternamente a `d9652a5`, `docs(storage): document crash model counterexamples and AC-016 gap`, registrando gli stessi documenti M.3. Contenuti e altre fonti/fixture preservate sono invariati, verificati tramite hash. È un aggiornamento della cronologia, non un’approvazione del chiarimento né un commit dell’agente; nessun contenuto di lavoro sovrascritto.

Fonti del riesame: roadmap IT/EN, definizioni ufficiali AC-016/T-016 e strategie test/fault IT/EN; ADR-005/ADR-010 con H.1/J ACCEPTED, M-NS-01/02/03 ratificate e profili MNS-COMMON-v1/MNS-A-v1/MNS-B-v1; relazioni M.2/M.3 nelle due lingue, matrice residui M13 e gate C-01/C-02/C-03. Verificati anche [oracolo](../../internal/faultsim/namespace_oracle.go), [manifest](../../internal/storageformat/manifest.go), [snapshot](../../internal/storageformat/snapshot.go), [Replay WAL](../../internal/wal/reader.go), [apertura reale](../../internal/wal/open.go), [recovery combinato](../../internal/snapshot/recovery.go), [publisher](../../internal/snapshot/persistence.go) e [handoff writer](../../internal/wal/snapshot_transition.go). Prevalgono decisioni approvate e contratti; le note storiche non revocano gli emendamenti successivi.

Lavoro M.4 documentale/statico: nessun test Go, nuova enumerazione o replay eseguito. I replay M.2/M.3 e il loro confronto reale sono evidenze pregresse identificate, non nuove esecuzioni. Non serve cambiare strumentazione per ricavare le implicazioni richieste.

## Testo ufficiale e livelli da non fondere

[AC-016](acceptance-criteria.md), riga AC-016: «Crash a ogni fase lascia almeno una generazione recuperabile.» Procedura: «FR-016 / T-016. Arrestare a ogni cutpoint di pubblicazione/cleanup generazione.» Evidenza: «CURRENT e generazione recuperata per caso.» [T-016](testing-strategy.md), riga T-016, riporta la stessa procedura e la stessa evidenza. EN: “A crash at every phase leaves at least one recoverable generation.” Questi testi restano invariati.

1. **Clausola letterale:** esistenza di almeno una generazione recuperabile; non dice che debba essere quella selezionata né definisce esplicitamente se staging conti.
2. **Contratti di recovery già approvati:** CURRENT unica autorità ordinaria; controlli identità/codec/hash/base/WAL, storia committed e sessioni, termine/voto garantiti e suffisso speculativo non applicato. Archivio B non è fallback. Provare l'esistenza non dimostra questi contratti.
3. **Classificazione aggiuntiva proposta:** P1-finale e un report separato di esistenza letterale, diagnostica, safety e recovery autorevole. Non è un nuovo formato né sostituisce P1/P2.
4. **Scelta che richiede approvazione:** contare soltanto finali qualificate per la clausola letterale, lasciando staging qualificato nella diagnostica. È una precisazione restrittiva sostanziale rispetto alla lettura che include staging, non una correzione editoriale già autorizzata.
5. **Eventuali requisiti nuovi:** pretendere P2 vero per ogni immagine SystemCrashModel o promettere crash-atomicità fisica APFS sarebbe una decisione ulteriore, non contenuta nella sola frase AC-016. Non viene introdotta qui.

## Terminologia ricostruita

DEFINITO indica regola già presente; DERIVABILE una conseguenza diretta; AMBIGUO richiede qualificazione esplicita. Le fonti sono [contratto ratificato](milestone-m13-snapshot-namespace-crash-model.md), [storage](storage-and-recovery.md), [ADR-005](adr/ADR-005-persistence-strategy.md), [ADR-010](adr/ADR-010-session-profile.md), H.1/J e codice citato.

| Voce | Stato | Significato e limite |
|---|---|---|
| Generazione | DEFINITO | Directory identificata con coppia snapshot/WAL coerente e dipendenze identità/profilo; il solo nome o ordinale non prova validità |
| Generazione staging | DEFINITO | Binding gen-N.tmp di costruzione, non sorgente di startup ordinario |
| Generazione finale | DEFINITO | Binding canonico gen-N dopo rename; non equivale a pubblicazione o selezione |
| Generazione pubblicata | DEFINITO | Protocollo file/staging/rename/root, CURRENT.tmp e relative Sync, rename CURRENT e Sync root finale completati; distinto da adozione writer/core e successo operativo finale. File presenti o solo rename non bastano |
| Generazione completa | DERIVABILE | Sono presenti tutti i file/byte necessari; può ancora fallire identità, schema, CRC o coerenza |
| Generazione validata | DEFINITO | Controlli superati sui byte letti a un dato punto; non implica Sync né validità di una successiva immagine crash, da rivalutare |
| Recuperabile al proprio checkpoint | DEFINITO | Coppia raggiungibile qualificata, Replay valido e recovery al suo C, con KV/sessioni coerenti e soli S+1..C applicati; non prova copertura degli ultimi successi esterni |
| Generazione selezionata da CURRENT | DEFINITO | Nome indicato dal manifest effettivo valido; coppia referenziata ancora da verificare. Manifest valido da solo non dà P2 |
| Generazione autorevole | DERIVABILE | Selezione CURRENT che supera anche coppia, metadati e storia richiesta. Non è il massimo ordinale né B scelta dal reader |
| Generazione precedente conservata | DEFINITO | Archivio B qualificato H.1 al proprio checkpoint, distinto da A; può non coprire gli ultimi commit confermati. Nessun rollback/fallback implicito |
| Generazione orfana | AMBIGUO | Distinguere “raggiungibile ma non selezionata” da “inode senza percorso raggiungibile”. La prima può soddisfare esistenza; il secondo non soddisfa P1. Non usare il termine non qualificato per accettazione |
| Suffisso WAL necessario | DEFINITO | Metadati hard state/checkpoint finali e entry raw S+1..N; solo fino a C applicabili, C+1..N conservate ma speculative. Copertura GC comprende anche suffisso e sessioni, non solo KV |
| Recovery autorizzato | DEFINITO | Percorso selezionato da CURRENT sotto i controlli reali e ownership previste; diagnosi di altre coppie non autorizza startup, riscrittura CURRENT o troncamento arbitrario |

Nel profilo B uno stesso inode-directory può avere sia nome finale sia staging: le classi di **binding** non sono partizioni esclusive delle identità. I figli rimangono condivisi. “Pubblicata” richiede evidenza della sequenza di barriere, non si inferisce dal nome. Un CURRENT sopravvissuto valido può autorizzare recovery anche se la pubblicazione non era stata confermata prima del crash; viceversa una generazione pubblicata può subire una successiva append WAL incerta che impedisce P2.

## Definizioni formali e implicazioni

Per immagine I, sia Q(p,I) la qualificazione diagnostica del percorso di generazione p: riconosciuto e raggiungibile, identità/config v2 e attributi/inventario conformi, esattamente i file necessari, snapshot valido, WAL valido secondo la policy attuale e recovery al proprio checkpoint coerente. Non basta decodificare lo snapshot; una tail incompleta ammessa resta diversa da un frame completo con CRC invalido. Un inode orfano irraggiungibile non è un percorso p.

- **P1-materiale(I) = ∃p Q(p,I)**, con p finale oppure staging, conservando nome, inode, classe e stato di pubblicazione noto/ignoto. È P1 già approvato, non modificato.
- **P1-finale(I) = ∃p [Q(p,I) e nome finale canonico gen-N]**. È la classificazione aggiuntiva **PROPOSED**. Nei risultati M.2 completi è ricavabile dalla lista `Final` non vuota, senza reinterpretare il booleano P1 o modificare il modello. Se il calcolo è INCONCLUSIVE non trattare automaticamente una lista vuota come falso.
- **P2-autorevole(I)** è P2 già approvato: CURRENT effettivo valido, coppia esatta selezionata valida, metadati e storia richiesta preservati, nessun apply speculativo/doppio, cursori applicati/schedulati a C. Nessun quorum ricavato dalla root locale.

| Relazione | Dimostrazione / stato |
|---|---|
| P2 ⇒ P1-materiale | Già approvata M.1a; la coppia autorevole soddisfa anche Q |
| P2 ⇒ P1-finale | DERIVABILE nel contratto attuale: `manifestVersion` accetta CURRENT solo con gen-N e N intero canonico >0, non gen-N.tmp; Open controlla quella directory; l'oracolo esige la coppia qualificata selezionata. Non dipende dall'approvazione del conteggio AC |
| P1-finale ⇒ P1-materiale | DERIVABILE per inclusione dei percorsi finali nel dominio diagnostico |
| P1-finale ⇏ P2 | CRC-A13 e CURRENT-B13: finali recuperabili esistono, selezione/coppia autorevole non recuperabile |
| P1-materiale ⇏ P1-finale | Le definizioni diagnostiche ammettono solo staging qualificato; la sonda STAGING-ONLY dimostra la distinzione logica, non raggiungibilità del caso nella traccia di pubblicazione M.2. Un eventuale invariante più forte sui soli stati raggiungibili richiederebbe prova separata |
| Staging completa ⇏ pubblicata | Mancano ancora almeno rename/selezione/barriere del protocollo; persino “completa” non implica Q senza validazione |

Non si afferma che esistenza di B garantisca gli ultimi commit. P2 positivo non prova una precedente risposta di pubblicazione riuscita, né P1-finale prova che il reader possa scegliere quella generazione.

## Alternative e registro decisionale — PROPOSED

**A:** AC-016 usa solo finali qualificate; staging resta diagnostica. Conservativa, ma restringe l'interpretazione e necessita ratifica. **B:** AC-016 materiale include staging qualificato; coerente con P1, ma rischia di presentare come recuperabile operativamente una root non avviabile. **C:** separa criterio letterale, diagnostica e recovery; richiede comunque scegliere esplicitamente A o B per il conteggio letterale.

**Raccomandazione M.4: C con conteggio letterale conservativo A.** M.3 raccomandava C con contributo materiale B; quella proposta non è stata approvata. Questa nuova alternativa la riesamina senza riscrivere il triage o revocare decisioni ACCEPTED. La scelta resta del responsabile.

Le tre righe sono un pacchetto coerente: il responsabile può scegliere **APPROVE / REVISE / REJECT** per ciascuna; la separazione usa il conteggio deliberato e gli esiti usano entrambe. I nomi delle righe sono locali, non nuovi ID normativi.

| Decisione da approvare | Alternative | Regola raccomandata | Fonte contrattuale | Implicazioni P1/P2 | Effetto sui cinque casi | Conseguenza AC-016 | Rischio residuo | Test futuro | Stato |
|---|---|---|---|---|---|---|---|---|---|
| Conteggio | Finali A / materiale con staging B | Solo Q finale per clausola letterale; staging Q solo diagnostica | Ambiguità AC-016; nomi CURRENT ADR-005/M.1a | P1-finale aggiuntivo; P1-materiale e P2 invariati | CRC/CURRENT/alias CURRENT/alias dir hanno finale Q; STAGING-ONLY no | PASS esistenza per primi quattro nel modello; FAIL staging-only solo dopo approvazione | Restrizione sostanziale; non prova copertura o startup | Cinque casi e staging invalido/orfano, conteggio per percorso | PROPOSED |
| Separazione | Esistenza come successo globale / imporre P2 al testo AC / vettore C | Registrare separatamente esistenza letterale, diagnostica, P2, safety e concordanza reale | AC/T-016; ADR-005/010, M-NS | P1-finale non sostituisce P2; P2 non imposto come significato della sola frase AC | Primi tre conservano P2 negativo; alias dir positivo solo astratto; staging non autorevole | Un PASS della clausola non chiude T-016/recovery | Lettura ingannevole del PASS parziale | Finali valide ma CURRENT assente/CRC, archivio con checkpoint vecchio | PROPOSED |
| Esiti e profili | Nascondere fail-closed/B / unico booleano / esiti distinti | PASS/FAIL/INCONCLUSIVE per proprietà e scope; conservare ogni controesempio e taglio | Fault/M.1a; M.2/M.3; obblighi test | P2 falso resta falso; safety non è recuperabilità | Tutti e cinque mantengono dati/esiti; nessuna promozione fisica degli alias | Nessuna chiusura da test negativi verdi o da B ignorato | Bound e non materializzabilità | Casi negativi, budget, confronto prima/dopo Sync, etichette profilo | PROPOSED |

## Regole verificabili di valutazione proposte

Per immagine e profilo, dopo l'eventuale approvazione del conteggio:

| Asse | PASS | FAIL | INCONCLUSIVE |
|---|---|---|---|
| Esistenza letterale AC-016 proposta | Almeno una Q finale provata | Inventario/calcolo completo prova nessuna Q finale | Nessuna Q finale provata e inventario/calcolo/evidenza insufficienti |
| Diagnostica materiale | Almeno una Q finale o staging provata | Nessuna Q nel dominio esaminato con verifica completa | Nessuna prova positiva e verifica incompleta |
| P2-autorevole | CURRENT/coppia/storia/metadati superano tutti i controlli | CURRENT manca/invalido, coppia rifiutata o storia richiesta non preservata, con esito determinato | Timeout, storia esterna insufficiente o verifica non conclusa |
| Safety del caso | Invarianti pertinenti effettivamente verificati | Apply improprio, stato restituito errato o garanzia persistente violata | Nessun bug osservato ma prova pertinente insufficiente |
| Concordanza fisica | Recovery reale eseguito sulla copia e risultato concorde, entro quel confronto | Divergenza dimostrata adattatore/reader | Immagine non materializzata/non materializzabile o verifica assente |

Una proprietà esistenziale può essere vera con un testimone positivo anche se altri candidati restano ignoti; per dichiararla falsa occorre escludere tutti i candidati pertinenti. Il mancato completamento non è falsità logica. Liste booleane del modello vanno lette insieme alla sua classificazione INCONCLUSIVE. Input fuori relazione del generatore è difetto del test/modello, non controesempio accettabile da eliminare silenziosamente.

**Fail-closed:** rifiuto corretto di frame completo invalido, manifest assente o vincolo nlink violato è evidenza positiva del controllo di rifiuto; non rende P2 vero e non decide da solo P1-finale. **Sensibilità B:** resta esito negativo della proprietà astratta quando falso; la piattaforma è non verificata, non “PASS”. Una violazione comune A/B non viene degradata a sensibilità. **Copertura:** nessuna riduzione di cutpoint, nessuna esclusione delle immagini A sfavorevoli o dei negativi B, nessun test negativo rimosso; intervalli, bound e combinazioni non esplorate restano visibili.

**Accettazione integrale T-016/recovery:** non è l'AND introdotto surrettiziamente nel testo letterale di AC-016. Occorre la matrice originale di tagli/evidenze e la verifica delle obbligazioni di recovery/safety già richieste nel rispettivo ambito di guasto. Dove è richiesto recovery riuscito, P2 falso resta mancato soddisfacimento. Dove è ammesso rifiuto conservativo, la verifica del rifiuto non diventa recovery riuscito. Non è stabilita dalla frase AC-016 una garanzia universale P2 per qualsiasi immagine SystemCrashModel: aggiungerla richiederebbe revisione formale distinta. Nessun P2 negativo può sparire dal report o essere dichiarato risolto senza una conclusione tracciata coerente con quei contratti. In questa fase T-016 completo rimane OPEN/PARTIAL.

Fino all'approvazione, la nuova regola non è attiva: per staging-only il conteggio ufficiale è **PENDING APPROVAL**, non FAIL ufficiale e non PASS. Le immagini con finali qualificate forniscono esistenza positiva in entrambe le letture A/B, senza chiudere l'intero criterio.

## Matrice consolidata dei cinque casi

Valori di P1-finale derivati dai testimoni già documentati M.3, non da nuovo codice. “PASS esistenza” è l'esito proposto per immagine, **non** AC-016 complessivamente passato. Tutti usano SystemCrashModel; staging-only è una sonda diagnostica senza traccia crash ammessa dimostrata.

| Caso / profilo / taglio | Safety | P1-materiale | P1-finale | P2-autorevole | Esistenza AC proposta / oggi | Altri contratti ed evidenza positiva | Evidenza negativa / stato motivato |
|---|---|---|---|---|---|---|---|
| CRC-A13 / A, comune B / 2, possibile 1 | Nessuna violazione confermata; rifiuto verificato | true | true, gen-1/gen-2 | false | PASS esistenza / testimone finale positivo | Storia C=6/N=9 term4/voto n2 preservata materialmente; reader reale rifiuta frame invalido | Recovery da CURRENT gen-3 bloccato; fail-closed, nessun PASS P2 o perdita Raft globale dimostrata |
| CURRENT-B13 / B / 40–42 mask2/3 | Nessuna violazione confermata; rifiuto reale | true | true, gen-2/gen-3 | false | PASS esistenza / testimone finale positivo | Finali complete; CURRENT unica autorità rispettata tramite rifiuto | CURRENT assente; negativo autorevole di sensibilità, non prova APFS |
| ALIAS-CURRENT-B13 / B / 40–42 mask4/6 | Rifiuto astratto coerente; prova fisica assente | true | true | false | PASS esistenza nel modello / testimone astratto finale | Identità inode33 condivisa, gen-2/gen-3 valide | nlink regolare=2, unsafe CURRENT; non materializzato; P2 negativo immutato |
| ALIAS-DIR-B13 / B / 26–28 mask4 | Nessuna violazione nel caso astratto | true | true | true | PASS esistenza nel modello / testimone astratto finale | Directory inode30 condivisa, figli31/32, CURRENT vecchio seleziona gen-2 valida | Nessuna concordanza reale di questo layout; positivo astratto non certifica APFS |
| STAGING-ONLY / sonda / — | Nessuno stato scorretto restituito nel test; nessuna prova globale | true | false | false | FAIL esistenza proposto / PENDING APPROVAL ufficiale | gen-3.tmp qualificata al proprio C; diagnosi materiale positiva | Finale selezionata assente; no startup, non prova raggiungibilità del caso nel protocollo |

### CRC-A13 preservato senza reinterpretazione

Prefisso `[0,436)` garantito e intatto; `[436,512)` non garantito, write completa prima di Sync. Byte460 da 0x7b a zero. CRC memorizzato **0x9120ae07**, ricalcolato **0x6315c9ea**; frame completo hard-state term5/voto n3 non garantiti, non una entry committed. Decoder ordinario rifiuta. Il solo prefisso noto all'esperimento ricostruisce C=6/N=9 term4/voto n2 e KV/sessioni esatti; questa diagnosi non autorizza repair/troncamento della fixture o del WAL operativo. Gen-1/gen-2 danno testimoni finali indipendenti; nessuna safety violation confermata, P2 resta falso. Il rifiuto non è disponibilità e la recuperabilità materiale non è recovery ordinario.

Le dodici occorrenze B restano tre immagini distinte; le nove occorrenze non materializzabili comprendono sei alias CURRENT negativi e tre alias-directory positivi. Nessun numero è ricalcolato per dichiarare nuovi PASS. Le 1788 assegnazioni M.2 restano una ricerca limitata, non esaustiva e non sufficiente da sola per accettazione.

## Piano minimo dopo decisione e residui

| Tipo di intervento | Valutazione attuale e condizione |
|---|---|
| A — reporting/oracle di accettazione | Giustificato dalla lacuna di classificazione, non scelto per evitare correzioni: lettura dei risultati esistenti, P1-finale aggiuntivo e assi separati senza toccare P1/P2/generatore |
| B — test aggiuntivi | Nel solo perimetro del report: i cinque casi, implicazioni, staging invalido/orfano, storia B vecchia, budget e barriere. Prove integrate M13 restano dovute separatamente |
| C — correctness recovery | Nessun difetto di safety confermato dal triage. Se un caso con obbligo di recovery riuscito risulta P2 falso, aprire la relativa issue e un incarico separato; non risolverla cambiando l'etichetta |
| D — modello | Nessuna incoerenza provata nei casi; eventuale immagine che perda byte/checkpoint garantiti richiede correzione modello separata, non filtro dei negativi ammessi |
| E — piattaforma | A è ipotesi e B sensibilità, non fatti APFS. Nessuna nuova garanzia fisica proponibile dalle sole copie/alias astratti; crash OS/power loss restano fuori dalle prove autorizzate |

**Unico prossimo intervento prioritario dopo approvazione:** reporting di accettazione separato che legga i manifest esistenti, calcoli P1-finale come classificazione aggiuntiva e mostri esistenza/P1/P2/safety/concordanza con test sui cinque casi. Nessun nuovo decoder, writer, publisher, recovery o CLI operativa; autorizzazione implementativa separata, non concessa dal presente documento.

C-01 confermato; C-02/OQ-01 e C-03 **CONDITIONALLY READY** complessivi. T-015 **OPEN/PARTIAL** per accettazione installazione/epoch/fault combinati; T-016 **OPEN/PARTIAL** per copertura e accettazione integrale; T-026 **OPEN/PARTIAL** per quote/picco/lifecycle M13 e report risorse pertinente a M15. M13 **PARTIALLY COMPLETED**; M14 non iniziata. H.1/J/K e trigger L.3 preservati; non si inventa GC concorrente come requisito necessario. Mancano ancora evidenze integrate e combinazioni non esplorate; nessuna proposta chiude automaticamente un gate.

## Verifiche documentali e stato finale

Controllati testo ufficiale, restrizioni CURRENT, implicazioni, testimoni dei cinque casi, coerenza IT/EN, link e perimetro; nessuna nuova esecuzione Go o scrittura di dataset di test. Gli stati CRC/fail-closed e P1/P2 M.3 sono conservati. Nessun nuovo correctness issue confermato; restano limiti di recovery autorevole e accettazione.

**AC-016 ACCEPTANCE PROPOSAL READY FOR HUMAN APPROVAL.** Le tre decisioni sono PROPOSED: approvazione richiesta per adottare conteggio conservativo e reporting, non dichiarata ricevuta. Git finale HEAD `d9652a5`: M.3 registrata esternamente, preservata byte per byte; due sole nuove relazioni M.4, nessun altro file modificato e nessun commit dell’agente. AC-016, test ufficiali, ADR ACCEPTED, M-NS e modello M.2 immutati. Budget aggiuntivo **0 €**, lavoro offline e statico, nessun cluster/processo avviato, stress test, crash OS o power loss.
