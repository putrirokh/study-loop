# ADR-0004: Pluggable storage — bbolt and PostgreSQL behind one interface

- Status: accepted
- Date: 2026-12-21
- Decides: how the persistence backend is structured and selected

## Context

The original assignment ran on GORM/PostgreSQL; the adapted version ran
on an embedded bbolt file so the grader could run without services.
Both code paths existed but the repositories were bound to the concrete
bbolt type, so neither could be chosen at runtime, and the Postgres code
was dead.

## Options considered

1. **Postgres only** — loses the zero-dependency local dev and fast
   unit-test story.
2. **Two repository layers** (one per backend) — duplicates every query
   twice and doubles the maintenance surface.
3. **One storage interface, two drivers** — repositories keep their
   shape; drivers implement the contract.

## Decision

`db.Storage` is the full persistence contract (users, tasks, categories,
lifecycle), with two implementations:

- `db/filebased.Data` — bbolt, zero-dependency default for development
  and the entire test suite (each spec rebuilds a fresh `file.db`, which
  makes specs hermetic and fast).
- `db.PostgresStorage` — GORM with `AutoMigrate` at startup, selected
  with `DB_DRIVER=postgres` + `DATABASE_URL`.

Both drivers return the shared `db.ErrRecordNotFound` sentinel; missing
users map to an empty `model.User` with no error in both drivers,
preserving the service layer's duplicate-check semantics.

## Consequences

- The Postgres driver is exercised by a real database only via
  `docker compose` (integration coverage with testcontainers is future
  work; the e2e suite deliberately stays driver-independent).
- bbolt remains single-writer; the reminder worker (v0.6) must target
  Postgres in deployment.
- GORM's `AutoMigrate` is acceptable at this scale; a real migration
  tool (goose/atlas) becomes right when destructive changes appear (v0.4
  state machine columns).
- The unique index on `users.email` moves the duplicate-account guard
  into the schema as well as the service.
