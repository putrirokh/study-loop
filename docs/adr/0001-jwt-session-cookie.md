# ADR-0001: JWT sessions in an httpOnly cookie

- Status: accepted
- Date: 2026-12-21
- Decides: how authenticated state travels between client and server

## Context

The API authenticates users with JWTs. The token must reach the auth
middleware on every request to task and category routes, and it must work
for both API clients (tests, curl) and a future browser UI (v0.5).

## Options considered

1. **`Authorization: Bearer <token>` header** — the conventional API
   choice, but it forces a browser UI to store the token in
   `localStorage`, which is readable by any injected script.
2. **httpOnly cookie** — the browser never exposes the token to
   JavaScript; CSRF becomes the main risk instead of theft.

## Decision

The JWT is delivered in an httpOnly cookie named `session_token`
(1-hour expiry), signed HS256 with `model.JwtKey` carrying
`model.Claims{UserID, exp}`. One key, one claim shape, shared by the
login handler that signs and the middleware that verifies — the original
code signed with a different key than it verified, and used a claim
field the middleware never read, so no token it issued could ever pass
its own auth.

The middleware distinguishes clients by `Content-Type`: JSON requests
without a cookie get `401`; browser navigations get `303` toward a login
flow. Until v0.5 there is no browser UI, so the JSON path is the one in
use.

## Consequences

- CSRF protection becomes a requirement once a browser UI ships; for a
  JSON-only API with SameSite-default cookies the exposure is small, but
  v0.5 must set `SameSite` and revisit this decision.
- The signing key is still compiled in (`model.JwtKey`); moving it to an
  environment variable is scheduled for v0.3 with the config work.
- `Secure` cookie flag is off for localhost development; it will be
  gated by configuration at deploy time (v0.6).
