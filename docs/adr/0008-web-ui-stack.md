# ADR-0008: Server-rendered UI with html/template and htmx

- Status: accepted
- Date: 2026-12-22
- Decides: how the web UI is built and how it relates to the JSON API

## Context

Recruiters and non-technical reviewers do not run curl; the project
needed a clickable interface. The team (one developer) wanted to stay
in Go, keep one deployable binary, and avoid a Node build chain.

## Options considered

1. **React/Vue SPA + JSON API** — familiar UX, but a second toolchain,
   a second deploy target, and CORS/token handling between the two.
2. **Server-rendered html/template + htmx** — one language, one binary,
   partial updates without a framework; the JSON API stays as-is.
3. **Full server-rendered, no JS** — simplest, but every click is a
   full page load; the planner/filter interactions would feel dated.

## Decision

The UI lives in `web/`: Go `html/template` pages, `htmx` (vendored,
embedded) for partial swaps, one small CSS file — all embedded into the
binary with `go:embed`. Handlers in `web.Handler` call the **same
services** the JSON API uses; the UI is just another client of the
domain, not a parallel stack.

- Forms post `application/x-www-form-urlencoded`; mutations re-render
  the affected fragment (task list, planner, activity) via htmx.
- Row buttons (`start`/`complete`/`archive`) go through
  `domain.ApplyUpdate`, so the state machine and version bump stay in
  one place.
- Auth reuses the existing session cookie. The middleware's browser
  branch now redirects to `/login` with a `Location` header; the JSON
  branch keeps returning 401.

**Cookie hardening alongside the UI:** session cookies are now
host-only (no `Domain` attribute) and `SameSite=Lax`. Host-only means
logout reliably clears the login cookie; `SameSite=Lax` blocks
cross-site POSTs, which is the CSRF exposure of a cookie-authenticated
form app. Formal CSRF tokens are unnecessary while all mutations are
same-origin htmx form posts; revisit if the API ever serves foreign
origins. `COOKIE_DOMAIN` was removed from the configuration as a
result.

## Consequences

- No CORS, no token storage in JS, no build step; the UI ships in the
  same binary and the same container.
- htmx requests that hit an expired session follow the 303 to the login
  page and swap it into the fragment target — a full-page login would
  be nicer; acceptable for v0.5.
- The JSON API remains the primary interface for the worker (v0.6) and
  any future mobile client; UI handlers never bypass services.
- Inline title editing is deferred; status transitions + add/delete
  cover the v0.5 demo flows.
