# StudyLoop

A task & study-schedule app for students, written in Go. Track tasks,
organize them into categories, and let the planner distribute your study
time across your week automatically — through a built-in web UI or the
JSON API.

[![CI](https://github.com/putrirokh/study-loop/actions/workflows/ci.yml/badge.svg)](https://github.com/putrirokh/study-loop/actions/workflows/ci.yml)

> **Origin:** StudyLoop started as the "Task Tracker Plus" assignment for a Go
> web-application course. It is being deliberately grown from that starting
> point into a production-grade project — see the [roadmap](#roadmap) and the
> [ADRs](docs/adr) for how and why.

## Stack

- **Go** with the [Gin](https://github.com/gin-gonic/gin) web framework
- **JWT** auth (HS256) delivered in an httpOnly session cookie; **bcrypt**
  password hashing
- **Swappable storage** behind one interface ([ADR-0004](docs/adr/0004-pluggable-storage.md)):
  - `file` — bbolt embedded key-value database, zero dependencies (default)
  - `postgres` — PostgreSQL via GORM, schema auto-migrated at startup
- **Docker Compose** for one-command startup, **GitHub Actions** CI
- **Built-in web UI** — server-rendered Go templates + htmx, embedded in
  the binary (login, dashboard, planner calendar, stats, activity)
- **Alive**: deadline reminder emails (worker + SMTP), live updates via
  Server-Sent Events — two tabs stay in sync
- Interactive **OpenAPI docs** at `/swagger/index.html` (swaggo)

## Quick start

Zero dependencies (bbolt file database):

```bash
go run .
```

Then open **http://localhost:8080** — register an account and start
planning. The JSON API lives under `/api/v1` ([docs](#api)).

With PostgreSQL (and MailHog) via Docker:

```bash
docker compose up --build   # API on :8080, Postgres on the compose network
```

Then:

```bash
# register, then login (stores a session cookie)
curl -X POST localhost:8080/api/v1/user/register -H 'Content-Type: application/json' \
  -d '{"fullname":"Ada","email":"ada@mail.com","password":"s3cret!"}'

curl -X POST localhost:8080/api/v1/user/login -H 'Content-Type: application/json' \
  -c cookies.txt -d '{"email":"ada@mail.com","password":"s3cret!"}'

# authenticated calls reuse the cookie
curl localhost:8080/api/v1/task/list -b cookies.txt
```

## Configuration (environment variables)

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `DB_DRIVER` | `file` | `file` (bbolt) or `postgres` |
| `DATABASE_URL` | — | Postgres DSN (required when `DB_DRIVER=postgres`) |
| `FILE_DB_PATH` | `file.db` | bbolt file location |
| `JWT_SECRET` | `secret-key` | session signing key — **override outside development** |
| `COOKIE_DOMAIN` | `localhost` | session cookie domain |
| `COOKIE_SECURE` | `false` | set `Secure` on the cookie (use `true` behind TLS) |

See [.env.example](.env.example).

## API

Interactive docs: **`/swagger/index.html`**.

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/user/register` | — | create an account |
| POST | `/api/v1/user/login` | — | login, sets `session_token` cookie |
| GET | `/api/v1/user/tasks` | ✓ | the logged-in user's tasks with categories |
| POST | `/api/v1/task/add` | ✓ | create a task (owner taken from the session) |
| GET | `/api/v1/task/get/:id` | ✓ | task by ID (owner only) |
| PUT | `/api/v1/task/update/:id` | ✓ | update a task (owner only) |
| DELETE | `/api/v1/task/delete/:id` | ✓ | delete a task (owner only) |
| GET | `/api/v1/task/list` | ✓ | the logged-in user's tasks |
| GET | `/api/v1/task/stats` | ✓ | totals, by-status, overdue, completion rates, priorities |
| GET | `/api/v1/task/category/:id` | ✓ | the user's tasks of one category, with its name |
| POST | `/api/v1/task/planner/generate` | ✓ | build a study schedule (daily minutes + horizon) |
| GET | `/api/v1/task/planner/blocks` | ✓ | the current generated study blocks |
| POST | `/api/v1/category/add` | ✓ | create a category |
| GET | `/api/v1/category/get/:id` | ✓ | category by ID |
| PUT | `/api/v1/category/update/:id` | ✓ | update a category |
| DELETE | `/api/v1/category/delete/:id` | ✓ | delete a category |
| GET | `/api/v1/category/list` | ✓ | all categories |
| GET | `/api/v1/activity/list` | ✓ | the user's audit trail, newest first |
| GET | `/api/v1/events` | ✓ | SSE stream — `refresh` event on every change |

Errors use `{"error": "..."}`; successes use `{"message": "..."}` or the
resource payload. Task fields: `title`, `deadline` (`YYYY-MM-DD`),
`priority` (1–5), `status`, `category_id`, `estimate_minutes`, `version`.
All task data is scoped to the session user
([ADR-0003](docs/adr/0003-session-scoped-data-access.md)).

Task status follows a lifecycle ([ADR-0006](docs/adr/0006-task-lifecycle-and-optimistic-locking.md)):
`todo → in progress → completed → archived`. Illegal moves (e.g. reopening
a completed task) answer `409 Conflict`, as does an update sent with a
stale `version` (optimistic locking).

## Tests

```bash
go test -count=1 ./...    # or: make test
golangci-lint run         # or: make lint
```

The Ginkgo suite in `main_test.go` covers middleware, repositories, services
and the HTTP API end-to-end (43 specs); the user service has unit tests
against an in-memory fake repository. CI runs format, vet, build, tests and
lint on every push.

## Roadmap

- ~~**v0.3** — PostgreSQL via GORM, Docker Compose, CI, OpenAPI docs,
  graceful shutdown, full session scoping~~ ✅
- ~~**v0.4** — task state machine, analytics, optimistic locking,
  **study planner** (auto-distributes study blocks before deadlines),
  activity log~~ ✅
- ~~**v0.5** — web UI (server-rendered Go + htmx): dashboard, planner
  calendar, stats~~ ✅
- ~~**v0.6** — deadline reminder worker, live updates (SSE), deployment
  path~~ ✅ (public demo link parked in [BACKLOG.md](BACKLOG.md))
- ~~**v0.7** — UI completeness: category management page, task editing,
  restart-to-todo, planner start date, isolated test database~~ ✅
- **1.x backlog** — task search, collaboration, per-user categories,
  password reset, charts (see [BACKLOG.md](BACKLOG.md))
