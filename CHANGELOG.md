# Changelog

All notable changes to StudyLoop are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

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
