# ADR-0005: Environment-driven configuration

- Status: accepted
- Date: 2026-12-22
- Decides: where runtime settings live and how they reach the app

## Context

Before v0.3 the app hardcoded its port (`:8080`), the JWT signing key
(`model.JwtKey`), the cookie domain (`localhost`) and the bbolt path.
Everything was compile-time constant: no container could be configured,
no secret could differ per environment, and the tests had to share the
production values.

## Options considered

1. **Struct passed through constructors everywhere** — most type-safe,
   but threads a config value through every layer for settings only
   entrypoints use.
2. **Global config read at call sites** — hides dependencies; hard to
   test.
3. **Environment variables loaded once into a `config.Config`, passed
   to `main`/`RunServer`** — 12-factor standard, one read point, tests
   pass `nil` for defaults.

## Decision

`internal/config` reads `PORT`, `JWT_SECRET`, `DB_DRIVER`,
`DATABASE_URL`, `FILE_DB_PATH`, `COOKIE_DOMAIN`, `COOKIE_SECURE` over
development defaults that exactly match the previous hardcoded values.
`RunServer` accepts the config (nil → defaults, which the tests use) and
applies the JWT key and cookie attributes where they are consumed. The
storage driver selection also keys off `DB_DRIVER` (ADR-0004).

Secrets stay out of the repo: `.env.example` documents the variables,
`.env` is gitignored, Docker Compose sets them per environment.

## Consequences

- The development default for `JWT_SECRET` (`secret-key`) remains
  intentionally — it equals the value every existing token was signed
  with and what the tests expect; production must override it
  (compose sets a placeholder; the deploy step in v0.6 sets a real one).
- New settings must be added to `Config`, `Defaults`, `Load`,
  `.env.example` and compose in the same change — a deliberate checklist
  until (and unless) the count justifies a library like viper.
- Cookie `Secure` defaults to false for localhost HTTP; deployments
  behind TLS must set `COOKIE_SECURE=true`.
