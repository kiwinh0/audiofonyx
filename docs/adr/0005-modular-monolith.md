# 0005 — Modular monolith

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

The feature surface (catalog, acquisition, library, streaming, tools, API, UI) is large, but the deployment target is one small self-hosted server. Microservices, a message broker or multiple runtimes would add failure modes and memory without a scaling need.

## Decision

Ship one Go process and split code by responsibility inside it (`internal/domain`, `internal/catalog`, `internal/acquisition`, `internal/library`, `internal/media`, `internal/httpapi`, …). Background work runs in-process with a **persistent job table in SQLite** and bounded concurrency. No Redis, no broker, no separate worker service initially.

Package boundaries follow ownership of data and invariants, not generic "clean architecture" layers. A new package appears when a second consumer or an invariant justifies it. Packages may not import `httpapi` or `webui`; transport depends on the domain, never the reverse. Direct imports between modules are fine while small; interfaces are introduced at a boundary that truly needs substituting (providers, metadata sources, toolchain).

## Consequences

- Positive: one binary and data directory; transactions across catalog and library are easy; deployment is copying one file; no network between components.
- Negative: a panic in a worker can take the process down unless recovered at the job boundary (recovery is added with the job runner); scaling out means redesigning the queue, which is acceptable for this target.
- When another process is introduced, it must be justified by measurement and get its own ADR.

## Alternatives considered

- Microservices or a separate worker process: operational burden without a current need.
- Event sourcing/CQRS: too much ceremony for a home server library.
- A plugin runtime in a second language for providers: defer; a JSON-over-pipe worker contract can cover the first external tools.
