# Indice ADR

[Indice](../README.md) · [English](../../en/adr/README.md)

**Nota corrente al registro — 8 dicembre 2026:** tabella e proposte datate seguenti sono storiche. Le appendici effettive ADR-005/ADR-010 registrano accettazione H.1 in H.3, ratifica J in K e accettazione operativa OP-M13-01/02. Le distinte proposte I sulla GC runtime restano PROPOSED. Design sessioni ADR-010 Accepted M11; ADR-008 Accepted M12. La correzione dell’indice non ratifica gli ADR originari ancora Proposed né cambia policy accettate. [Audit finale](../final-project-organization-review.md).

**Stato: progetto pre-implementativo, revisione 0.1 — 18 novembre 2026. Nessuna funzionalità o misura è verificata.**

## Registro delle decisioni

Tutte le decisioni sono Proposed: forniscono una baseline concreta senza fingere che l'implementazione le abbia validate. Gli obblighi dell'incarico (zero spese, bilinguismo, niente codice in questa fase) restano vincoli, non opzioni da mettere ai voti. Accettazione futura richiede motivazione e gate; sostituzione usa stato Superseded e nuovo ADR, non riuso dell'identificatore.

| ID | Decisione | Stato |
|---|---|---|
| ADR-001 | [Usare Go e libreria standard](ADR-001-use-go.md) | Proposed |
| ADR-002 | [Tre membri statici](ADR-002-static-three-node-cluster.md) | Proposed |
| ADR-003 | [Implementare direttamente Raft](ADR-003-raft-consensus.md) | Proposed |
| ADR-004 | [Trasporto HTTP/JSON locale](ADR-004-network-transport.md) | Proposed |
| ADR-005 | [WAL sincrono e generazioni snapshot](ADR-005-persistence-strategy.md) | Proposed |
| ADR-006 | [Letture con barriera nel log](ADR-006-linearizable-reads.md) | Proposed |
| ADR-007 | [Sequenze client e deduplicazione limitata](ADR-007-client-retry-semantics.md) | Proposed |
| ADR-008 | [Fault injection locale deterministica](ADR-008-fault-injection.md) | Accepted M12 |
| ADR-009 | [Sviluppo offline e zero spese](ADR-009-offline-first-development.md) | Proposed |

- [ADR-010: profilo applicativo sessioni versionato](ADR-010-session-profile.md)

## Emendamenti H.1 — approvazione H.3

Il registro storico sopra conserva identificatori e storia decisionale. Il responsabile ha approvato esplicitamente tutte le otto decisioni H.1 in H.3: **solo gli emendamenti H.1 ad ADR-005 e ADR-010 sono ACCEPTED**. Profilo M11 accettato conservato. Vedere [pacchetto decisionale originale](../pre-m13-gc-policy-review.md) ed [evidenze implementazione isolata](../milestone-m13-gc-isolated.md). Entrambi gate isolati superati; nessuna GC runtime, trigger, eliminazione dati reali o accettazione complessiva M13 ne discende.

## Proposte Fase I

Emendamenti confine runtime separati ADR-005/ADR-010 **PROPOSED / PENDING APPROVAL**; scope H.1 ACCEPTED invariato. [Readiness e alternative](../milestone-m13-gc-runtime-readiness.md) raccomandano solo offline come opzione design, senza autorizzare manutenzione dati reali o eliminazione runtime.

## Proposte offline Fase J

[Decisioni lifecycle offline](../pre-m13-offline-gc-review.md) aggiungono appendici **PROPOSED** separate ADR-005/ADR-010; testo H.1 accettato e proposte I invariati. OFFLINE PARTIALLY COMPATIBLE; prima interfaccia C proposta usa tre nodi controllati fermi, non directory reali arbitrarie. Sette decisioni pendenti; nessuna implementazione/approvazione o completamento M13.
