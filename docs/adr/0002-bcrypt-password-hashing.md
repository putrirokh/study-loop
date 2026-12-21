# ADR-0002: bcrypt password hashing

- Status: accepted
- Date: 2026-12-21
- Decides: how passwords are stored and verified

## Context

Registration stored the raw password string, and login compared the
submitted password directly against the stored one. Anyone with read
access to `file.db` — or to a leaked backup — had every user's
credential, and password reuse made the leak worse than local.

## Options considered

1. **bcrypt** — battle-tested, deliberately slow, the default answer for
   password storage in Go (`golang.org/x/crypto/bcrypt`, already an
   indirect dependency).
2. **argon2id** — stronger memory hardness, more configuration surface;
   overkill for this project's threat model today.
3. **SHA-256 (fast hash)** — rejected outright: passwords are not data,
   fast hashes defeat the point.

## Decision

- **Register:** hash with `bcrypt.GenerateFromPassword` at
  `DefaultCost` (10) before persisting; the plaintext never reaches the
  database.
- **Login:** `bcrypt.CompareHashAndPassword`; a missing user and a wrong
  password return the same `wrong email or password` error so account
  existence is not disclosed.
- The API error mapping lives behind the `service.ErrInvalidCredentials`
  sentinel; the handler translates it to `401` (previously `500`).

## Test-suite note

One pre-existing assertion in the e2e suite required the stored password
to equal the plaintext — it asserted the very behavior this ADR removes.
That assertion was rewritten to verify the stored hash *corresponds* to
the registration password. The test's intent (the right credential is
persisted and retrievable) is unchanged; its security expectation is
inverted.

## Consequences

- Existing dev databases holding plaintext passwords: dev-only data;
  delete `file.db` rather than migrating.
- Login is now CPU-bound by design (~50ms at cost 10); fine at portfolio
  scale. Rate limiting on `/user/login` is noted as future work.
- Cost 10 is revisited if this ever runs where latency budgets are
  tight; cost should rise with hardware, not stay frozen.
