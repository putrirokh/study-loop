# Changelog

All notable changes to StudyLoop are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

- Public demo deployment (Render + Neon) — parked in
  [BACKLOG.md](BACKLOG.md) with the account/setup steps in
  [docs/deploy.md](docs/deploy.md).

## [1.0.0] - 2026-12-22

UI completeness: every management action is now clickable in the
browser — the original roadmap is complete.

### Added
- Category management page: create, inline-rename and delete
  categories; duplicate names rejected case-insensitively.
- Inline task editing (title, deadline, priority, category, estimate)
  via a prefilled row form; lifecycle status and ownership never
  change through it.
- "Back to todo" button on in-progress tasks.
- Optional start date on the planner; past dates rejected with a
  clear message.
- Activity page with a limit selector (25–200) and dashboard nav
  links to Categories and Activity.

### Changed
- The test suite runs on its own bbolt file (`test-study.db`) — test
  runs no longer wipe a manually-run server's data, and tests can run
  while the server is up.

### Known limitation
- Categories remain **global**: every user sees and manages the same
  shared list (per-user categories is a backlog decision).

[1.0.0]: https://github.com/putrirokh/study-loop/releases/tag/v1.0.0

## [0.6.0] - 2026-12-22

The "alive" release: background work, real-time updates, and a
deployment path.

### Added
- Deadline reminder worker: tasks due within 24h get one email
  (stdlib SMTP, MailHog in dev); `reminded_at` makes reminders
  idempotent; failed sends retry on the next tick (ADR-0009).
- Live updates: `GET /api/v1/events` streams Server-Sent Events on
  task/category mutations with a 15s heartbeat; the dashboard
  auto-refreshes its fragments via htmx — two tabs stay in sync
  without reloading (ADR-0009).
- Deployment: multi-container compose verified end-to-end (Postgres
  driver's first live run), Render blueprint + `docs/deploy.md` for
  the free-tier demo (Render + Neon).

### Changed
- Storage gains `GetUsers`/`GetUserByID`; tasks gain `reminded_at`.
- Task and category services accept an events hub (nil-safe).

[0.6.0]: https://github.com/putrirokh/study-loop/releases/tag/v0.6.0

## [0.5.0] - 2026-12-22

The UI release: a clickable, server-rendered interface that ships in
the same binary.

### Added
- Web UI in `web/` (html/template + vendored htmx, all embedded):
  login/register pages, dashboard with stat cards, add-task form,
  task table with status filter tabs and per-row lifecycle buttons,
  study-planner panel with day-grouped blocks and unplanned warnings,
  recent-activity feed.
- Status-only updates flow through `domain.ApplyUpdate`, keeping the
  state machine and version bump in one place.
- Five e2e specs cover login redirect, dashboard rendering, form task
  creation, row transitions and filtered fragments.

### Security
- Session cookies are now host-only with `SameSite=Lax` — logout
  reliably clears them and cross-site POSTs are blocked (the form-app
  CSRF exposure). `COOKIE_DOMAIN` configuration was removed as a
  result; the auth middleware redirects browsers to `/login` with a
  `Location` header (ADR-0008).

### Fixed
- Embedded static assets 404'd without an `fs.Sub` prefix strip.

[0.5.0]: https://github.com/putrirokh/study-loop/releases/tag/v0.5.0

## [0.4.0] - 2026-12-22

The product release: behavior over time — lifecycle rules, analytics,
a study planner, conflict detection and an audit trail.

### Added
- Task lifecycle state machine (`internal/domain`): canonical statuses,
  enforced transitions (completed tasks cannot reopen; archived is
  terminal), free-form status normalization, `completed_at` tracking.
  Illegal moves answer `409 Conflict` (ADR-0006).
- Optimistic locking: updates may carry the `version` they were based
  on; mismatched versions answer `409 Conflict` (ADR-0006).
- `GET /api/v1/task/stats`: totals, by-status counts, overdue count,
  7/30-day completion rates, priority distribution — computed by a
  pure, unit-tested domain function.
- **Study planner**: `POST /api/v1/task/planner/generate` greedily
  schedules unfinished tasks into daily study blocks (earliest deadline
  first, priority tiebreaker, day capacity, deadline clamping) and
  reports unplanned tasks; `GET /api/v1/task/planner/blocks` returns
  the stored plan. Pure algorithm with unit tests (ADR-0007).
- Activity log: every task/category mutation appends an audit entry;
  `GET /api/v1/activity/list` returns the user's trail, newest first
  (`?limit` 1–200, default 50).

### Fixed
- Updating a task with a client body no longer wipes its owner.

### Changed
- `Task` gains `estimate_minutes`, `version` and `completed_at`;
  task/category service methods take the acting user's ID for the
  audit trail.

[0.4.0]: https://github.com/putrirokh/study-loop/releases/tag/v0.4.0

## [0.3.0] - 2026-12-22

Production-ready release: swappable storage, Postgres driver, Docker,
CI, configuration, and full session scoping.

### Added
- `db.Storage` interface; repositories depend on the contract, not a
  concrete driver (ADR-0004).
- PostgreSQL driver via GORM with startup AutoMigrate, selected by
  `DB_DRIVER=postgres`; bbolt remains the zero-dependency default.
- Environment configuration (`PORT`, `JWT_SECRET`, `DB_DRIVER`,
  `DATABASE_URL`, `FILE_DB_PATH`, `COOKIE_DOMAIN`, `COOKIE_SECURE`)
  with development defaults (ADR-0005).
- Graceful shutdown: SIGINT/SIGTERM drains in-flight requests and
  closes storage.
- Structured request logging via `log/slog`.
- Dockerfile (static, non-root), docker-compose (postgres 16 +
  MailHog, health-gated startup), Makefile, `.env.example`.
- GitHub Actions CI: gofmt check, vet, build, tests, golangci-lint.
- OpenAPI docs: swaggo annotations on every endpoint, interactive UI
  at `/swagger/index.html`.
- API versioning: all routes under `/api/v1`.

### Security
- `GET /task/list` and `GET /task/category/:id` now return only the
  session user's tasks, completing the scope of ADR-0003.

### Changed
- `db.ErrRecordNotFound` is the shared missing-record sentinel; both
  drivers return it.

[0.3.0]: https://github.com/putrirokh/study-loop/releases/tag/v0.3.0

## [0.2.0] - 2026-12-21

Hardening release: security fixes, API completion, and a fully green
e2e suite (43/43) plus new user-service unit tests.

### Security
- Passwords are bcrypt-hashed on register; login verifies hashes
  (previously stored and compared in plaintext). One suite assertion
  that required plaintext storage was rewritten to verify the hash.
- Login JWTs are signed with the same key the middleware verifies
  (`model.JwtKey`) and carry the `user_id` claim the middleware parses;
  previously issued tokens could never pass their own auth.
- Wrong credentials now return `401` (was `500`) with a message that
  does not reveal whether the account exists.
- `POST /task/add` takes the owner from the session; client-supplied
  `user_id` is ignored.
- Task get/update/delete enforce ownership; other users' tasks answer
  `404` (no existence leak).
- `GET /user/tasks` is scoped to the logged-in user; previously it
  returned every account's email and tasks to any authenticated user.
- JSON requests without a session cookie get `401` from the auth
  middleware; browser navigations keep the `303` redirect.

### Added
- The seven stubbed endpoints: task update/delete/list and
  list-by-category, category update/delete/list.
- Request validation: required fields, `YYYY-MM-DD` deadline format,
  priority range 1–5.
- Unit tests for the user service against an in-memory fake repository.

### Fixed
- Repository `Store` methods silently discarded storage errors.
- Test fixture ordering created services before their repositories, so
  every service spec used the previous spec's closed database; this had
  stopped the suite at spec 13 since the initial commit.

### Changed
- Module renamed to `github.com/putrirokh/study-loop`; grader artifacts
  and assignment config removed; product README introduced.
- Duplicate registration returns `409 Conflict` (was `500`).
- Decisions recorded in [ADRs](docs/adr/): JWT session cookie (0001),
  bcrypt hashing (0002), session-scoped data access (0003).

[0.2.0]: https://github.com/putrirokh/study-loop/releases/tag/v0.2.0
