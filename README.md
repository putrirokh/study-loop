# StudyLoop

A task & study-schedule API for students, written in Go. Track tasks, organize
them into categories, and — coming soon — let the planner distribute your study
time across your week automatically.

> **Origin:** StudyLoop started as the "Task Tracker Plus" assignment for a Go
> web-application course. It is being deliberately grown from that starting
> point into a production-grade project — see the [roadmap](#roadmap) and the
> [ADRs](docs/adr) for how and why.

## Stack

- **Go 1.18+** with the [Gin](https://github.com/gin-gonic/gin) web framework
- **JWT** auth (HS256) delivered in an httpOnly session cookie
- **bcrypt** password hashing
- **bbolt** embedded key-value database (`file.db`, created on first run);
  PostgreSQL via GORM is planned for v0.3

## Quick start

```bash
go run main.go          # serves on http://localhost:8080
```

```bash
# register, then login (stores a session cookie)
curl -X POST localhost:8080/api/v1/user/register -H 'Content-Type: application/json' \
  -d '{"fullname":"Ada","email":"ada@mail.com","password":"s3cret!"}'

curl -X POST localhost:8080/api/v1/user/login -H 'Content-Type: application/json' \
  -c cookies.txt -d '{"email":"ada@mail.com","password":"s3cret!"}'

# authenticated calls reuse the cookie
curl localhost:8080/api/v1/task/list -b cookies.txt
```

## API

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/user/register` | — | create an account |
| POST | `/api/v1/user/login` | — | login, sets `session_token` cookie |
| GET | `/api/v1/user/tasks` | ✓ | the logged-in user's tasks with categories |
| POST | `/api/v1/task/add` | ✓ | create a task (owner taken from the session) |
| GET | `/api/v1/task/get/:id` | ✓ | task by ID (owner only) |
| PUT | `/api/v1/task/update/:id` | ✓ | update a task (owner only) |
| DELETE | `/api/v1/task/delete/:id` | ✓ | delete a task (owner only) |
| GET | `/api/v1/task/list` | ✓ | all tasks |
| GET | `/api/v1/task/api/v1/category/:id` | ✓ | tasks of one category, with its name |
| POST | `/api/v1/category/add` | ✓ | create a category |
| GET | `/api/v1/category/get/:id` | ✓ | category by ID |
| PUT | `/api/v1/category/update/:id` | ✓ | update a category |
| DELETE | `/api/v1/category/delete/:id` | ✓ | delete a category |
| GET | `/api/v1/category/list` | ✓ | all categories |

Errors use `{"error": "..."}`; successes use `{"message": "..."}` or the
resource payload. Task fields: `title`, `deadline` (`YYYY-MM-DD`), `priority`
(1–5), `status`, `category_id`.

## Tests

```bash
go test ./...
```

The Ginkgo suite in `main_test.go` covers middleware, repositories, services
and the HTTP API end-to-end (43 specs).

## Roadmap

- **v0.3** — PostgreSQL via GORM behind the repository interfaces, Docker
  Compose, CI, OpenAPI docs, graceful shutdown
- **v0.4** — task state machine, analytics, optimistic locking, **study
  planner** (auto-distributes study blocks before deadlines), activity log
- **v0.5** — web UI (server-rendered Go + htmx): dashboard, planner calendar,
  stats
- **v0.6** — deadline-reminder worker, live updates, metrics, deployed demo
