# ADR index

[Index](../README.md) · [Italiano](../../it/adr/README.md)

**Current register note — 8 December 2026:** the table and dated proposals below are historical. The actual appendices in ADR-005/ADR-010 record H.1 acceptance in H.3, J ratification in K, and OP-M13-01/02 operational acceptance. The separate Phase I runtime GC proposals remain PROPOSED. ADR-010 session design is Accepted M11; ADR-008 is Accepted M12. This index correction neither ratifies remaining original Proposed ADRs nor changes an accepted policy. [Final audit](../final-project-organization-review.md).

**Status: pre-implementation design, revision 0.1 — 18 November 2026. No functionality or measurement has been verified.**

## Decision register

All decisions are Proposed: a concrete baseline without pretending implementation has validated it. Assignment obligations (zero spending, bilingual documentation, no code in this phase) remain constraints rather than optional votes. Future acceptance requires rationale and a gate; replacement uses Superseded status and a new ADR rather than reusing the identifier.

| ID | Decision | Status |
|---|---|---|
| ADR-001 | [Use Go and the standard library](ADR-001-use-go.md) | Proposed |
| ADR-002 | [Three static members](ADR-002-static-three-node-cluster.md) | Proposed |
| ADR-003 | [Implement Raft directly](ADR-003-raft-consensus.md) | Proposed |
| ADR-004 | [Local HTTP/JSON transport](ADR-004-network-transport.md) | Proposed |
| ADR-005 | [Synchronous WAL and snapshot generations](ADR-005-persistence-strategy.md) | Proposed |
| ADR-006 | [Reads through logged barriers](ADR-006-linearizable-reads.md) | Proposed |
| ADR-007 | [Client sequences and bounded deduplication](ADR-007-client-retry-semantics.md) | Proposed |
| ADR-008 | [Local deterministic fault injection](ADR-008-fault-injection.md) | Accepted M12 |
| ADR-009 | [Offline development and zero additional cost](ADR-009-offline-first-development.md) | Proposed |

- [ADR-010: versioned session application profile](ADR-010-session-profile.md)

## H.1 amendments — H.3 approval

The historical register above retains its identifiers and decision history. The owner explicitly approved all eight H.1 decisions in H.3: **only the H.1 amendments to ADR-005 and ADR-010 are ACCEPTED**. The accepted M11 profile is preserved. See the [original decision package](../pre-m13-gc-policy-review.md) and [isolated implementation evidence](../milestone-m13-gc-isolated.md). Both isolated gates passed; no runtime GC, trigger, real-data deletion or overall M13 acceptance follows.

## Phase I proposals

Separate runtime-boundary amendments to ADR-005/ADR-010 are **PROPOSED / PENDING APPROVAL**; H.1 ACCEPTED scope is unchanged. [Readiness evidence and alternatives](../milestone-m13-gc-runtime-readiness.md) recommend offline-only as a design option, without authorizing real-data maintenance or runtime deletion.

## Phase J offline proposals

[Offline lifecycle decisions](../pre-m13-offline-gc-review.md) add separate **PROPOSED** appendices to ADR-005/ADR-010; accepted H.1 text and I proposals remain unchanged. OFFLINE PARTIALLY COMPATIBLE; first proposed interface C uses all three stopped controlled nodes, not arbitrary real directories. Seven decisions pending; no implementation/approval or M13 completion.
