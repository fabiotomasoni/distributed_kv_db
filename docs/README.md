# QuorumKV — Documentation / Documentazione

**REV-015 — QUORUMKV — PROJECT COMPLETED, FINAL RELEASE VERIFIED.** [Evidence / Evidenze](en/final-release-security-and-closure.md). M01–M16 accepted within documented scope / accettate nel perimetro documentato.

**Stato corrente / Current state — REV-012: M01–M16 COMPLETED nei perimetri documentati / within documented scopes.** [M16 IT](it/milestone-m16-acceptance.md) · [M16 EN](en/milestone-m16-acceptance.md). Le sezioni datate seguenti conservano la storia / Dated sections below retain historical outcomes.
GC runtime disabilitata / Runtime GC disabled.

**M01–M12 COMPLETED — REV-007. M13 PARTIALLY COMPLETED: A–F verified within their scope / A–F verificate nel rispettivo perimetro. InstallSnapshot requires explicit F startup / richiede avvio F esplicito. Automatic compaction and GC disabled / disabilitati.**

[Italiano: documentazione completa](it/README.md) · [English: complete documentation](en/README.md)

Due percorsi equivalenti, con specifiche, requisiti, ADR, diagrammi, test previsti e roadmap. Sono implementati la macchina a stati locale, l’applier ordinato, WAL/recovery log, RPC/configurazione, elezione leader, replica log, commit e applicazione ordinata; sono disponibili PUT/DELETE e GET linearizzabile; CAS HTTP/deduplicazione richiedono il nuovo profilo sessioni v2.

Two equivalent paths with specifications, requirements, ADRs, diagrams, planned tests and a roadmap. The local state machine, ordered applier, WAL/log recovery, RPC/configuration, leader election, log replication, commit and ordered application are implemented; PUT/DELETE and linearizable GET are available; CAS HTTP/deduplication require the new v2 session profile.

[README del progetto / Project README](../README.md)

[M01: relazione italiana](it/milestone-m01.md) · [M01: English report](en/milestone-m01.md)

[M02: relazione italiana](it/milestone-m02.md) · [M02: English report](en/milestone-m02.md)

[Revisione pre-M03: CONDITIONALLY READY](it/pre-m03-review.md) · [Pre-M03 review: CONDITIONALLY READY](en/pre-m03-review.md)

[M03 preliminare: C-02 VERIFIED, milestone parziale](it/milestone-m03-preliminary.md) · [Preliminary M03: C-02 VERIFIED, milestone partial](en/milestone-m03-preliminary.md)

[M03 completata: WAL/recovery](it/milestone-m03.md) · [M03 completed: WAL/recovery](en/milestone-m03.md)

[M04 completata: RPC/configurazione](it/milestone-m04.md) · [M04 completed: RPC/configuration](en/milestone-m04.md)

[M05 completata: leader election](it/milestone-m05.md) · [M05 completed: leader election](en/milestone-m05.md)

[M06 completata: replica, conflitti e revisione preliminare](it/milestone-m06.md) · [M06 completed: replication, conflicts and preliminary review](en/milestone-m06.md)

[M07 completata: commit e applicazione](it/milestone-m07.md) · [M07 completed: commit and application](en/milestone-m07.md)

[M11 completata: CAS e sessioni](it/milestone-m11.md) · [M11 completed: CAS and sessions](en/milestone-m11.md)

[M12 completata: fault/replay e diagnostica](it/milestone-m12.md) · [M12 completed: fault/replay and diagnostics](en/milestone-m12.md)

[Revisione pre-M13: CONDITIONALLY READY](it/pre-m13-review.md) · [Pre-M13 review: CONDITIONALLY READY](en/pre-m13-review.md)

[M13 Fase E: InstallSnapshot isolato](it/milestone-m13-installsnapshot-preliminary.md) · [M13 Phase E: isolated InstallSnapshot](en/milestone-m13-installsnapshot-preliminary.md)

[M13 Fase F: InstallSnapshot runtime controllato](it/milestone-m13-installsnapshot-runtime.md) · [M13 Phase F: controlled runtime InstallSnapshot](en/milestone-m13-installsnapshot-runtime.md)

REV-007: explicit F RPC integration verified / integrazione RPC F esplicita verificata. Ordinary startup unchanged / avvio ordinario invariato. M13 PARTIALLY COMPLETED; live compaction, deletion and GC disabled / disabilitati.

[M13 Fase G: switch live non distruttivo](it/milestone-m13-live-switch.md) · [M13 Phase G: non-destructive live switch](en/milestone-m13-live-switch.md)

G enables explicit switching only in private temporary test directories / G abilita switch esplicito solo in directory test temporanee private. All previous generations retained / tutte le generazioni precedenti conservate. M13 PARTIALLY COMPLETED; deletion safety unverified / sicurezza eliminazione non verificata.

[M13 Fase H: pianificatore GC, esecuzione bloccata](it/milestone-m13-gc-preliminary.md) · [M13 Phase H: GC planner, execution blocked](en/milestone-m13-gc-preliminary.md)

H: retention policy still undefined / policy retention ancora indefinita. Only read-only planning implemented / implementata solo pianificazione readonly. No file deletion / nessuna eliminazione. M13 PARTIALLY COMPLETED.

[H.1: proposta retention italiana](it/pre-m13-gc-policy-review.md) · [H.1: English retention proposal](en/pre-m13-gc-policy-review.md)

POLICY PROPOSAL READY FOR APPROVAL; ADR amendments PROPOSED / emendamenti ADR PROPOSED. No deletion or code change / nessuna eliminazione o modifica codice. H BLOCKED; M13 PARTIALLY COMPLETED.

**H.3 — ISOLATED GC PHASE COMPLETED:** [Italiano](it/milestone-m13-gc-isolated.md) · [English](en/milestone-m13-gc-isolated.md). H.1 amendments explicitly approved; runtime GC BLOCKED, M13 PARTIALLY COMPLETED. / Emendamenti H.1 approvati esplicitamente; GC runtime BLOCKED, M13 PARTIALLY COMPLETED.

**Phase / Fase I — RUNTIME GC READINESS PHASE COMPLETED:** [Italiano](it/milestone-m13-gc-runtime-readiness.md) · [English](en/milestone-m13-gc-runtime-readiness.md). Diagnostic only; runtime deletion BLOCKED, M13 PARTIALLY COMPLETED. / Solo diagnostica; eliminazione runtime BLOCKED, M13 PARTIALLY COMPLETED.

**Phase / Fase J — OFFLINE GC PROPOSAL READY FOR APPROVAL:** [Italiano](it/pre-m13-offline-gc-review.md) · [English](en/pre-m13-offline-gc-review.md). OFFLINE PARTIALLY COMPATIBLE; new decisions PROPOSED / decisioni nuove PROPOSED. No implementation / nessuna implementazione; M13 PARTIALLY COMPLETED.

[Audit finale IT](it/final-project-organization-review.md) · [Final audit EN](en/final-project-organization-review.md).
