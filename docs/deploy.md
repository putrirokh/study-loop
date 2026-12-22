# Deploying StudyLoop (free tier)

The demo runs on **Render** (web service, deploys this repo's
Dockerfile) with a **Neon** free PostgreSQL. Total cost: $0.

## 1. Create the database (Neon)

1. Sign up at <https://neon.tech> (free tier — no credit card).
2. Create a project named `studyloop`.
3. Open the dashboard's **Connection string** and copy it (choose
   "pooled" if asked — fine either way). It looks like:
   `postgresql://user:pass@ep-xxx.aws.neon.tech/neondb?sslmode=require`

Keep the string handy; Render needs it in step 2. The schema is
created automatically on first boot (`AutoMigrate`).

## 2. Create the web service (Render)

1. Sign up at <https://render.com> with GitHub and allow access to the
   `study-loop` repository.
2. **New → Web Service** → pick the repo.
3. Render detects the `Dockerfile` — keep that. Plan: **Free**.
4. Environment variables (or commit `render.yaml` and let the blueprint
   do it):

   | Key | Value |
   |---|---|
   | `DB_DRIVER` | `postgres` |
   | `DATABASE_URL` | *your Neon string* |
   | `JWT_SECRET` | use Render's "Generate value" |
   | `COOKIE_SECURE` | `true` (Render serves HTTPS) |
   | `REMINDERS_ENABLED` | `false` (no production SMTP yet) |

5. Deploy. The first build takes a few minutes (Go toolchain + compile).

## 3. Verify

- Open the Render URL → the StudyLoop login page appears.
- Register, add a task, generate a plan — data now lives in Neon
  (visible in the Neon dashboard's SQL editor: `SELECT * FROM tasks;`).
- `/swagger/index.html` works on the same domain.

## Known limitations (free tier)

- **Cold starts:** Render sleeps the service after ~15 minutes idle;
  the first request then takes ~30–60 s while it wakes. Mention this
  when sharing the link.
- **Reminders are off** in production until a real SMTP provider is
  connected (MailHog is dev-only).
- **Single instance:** live updates (SSE) use an in-process hub
  (ADR-0009); Render may run one instance on free tier, which is fine.
