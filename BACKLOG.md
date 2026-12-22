# Backlog

Deferred work, in rough priority order. None of it blocks the app.

## Public demo deployment (go-live)

The code path is ready ([docs/deploy.md](docs/deploy.md), Dockerfile,
`render.yaml`); only account/setup work remains. Chosen direction:
**Render manual web-service form** (free; requires screen-reader
focus-mode for the Language dropdown — see notes below) or **Koyeb**
(free, GitHub deploy, Dockerfile auto-detected — simplest a11y path).
GCP Cloud Run is the fallback (always-free tier, needs a card at
signup). Render's Blueprint and API-key features moved to paid plans
in 2025, so `render.yaml` stays in the repo for future paid use only.

Steps: create service with `DB_DRIVER=postgres`, Neon `DATABASE_URL`,
generated `JWT_SECRET`, `COOKIE_SECURE=true`,
`REMINDERS_ENABLED=false` → verify URL → add demo link to README.

## Product features

- Per-user categories (today the category list is global — every user
  sees and manages the same shared list)
- Task search (Postgres full-text + UI search box)
- Collaboration: shared categories/projects, roles, comments — also
  forces the categories "global vs per-user" decision
- Password reset / change, profile editing
- Login rate limiting; CSRF tokens if ever serving foreign origins
- Charts over time for the stats page

## Developer experience

- Split bbolt test database (part of v0.7) and the same for Postgres
  integration tests (testcontainers)
