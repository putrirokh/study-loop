# ADR-0009: Reminder worker and live updates (SSE)

- Status: accepted
- Date: 2026-12-22
- Decides: how background work and real-time pushes are built

## Context

The app knew deadlines but never told anyone, and two open tabs showed
stale data until reloaded. Both need the server to act without an
incoming request — the first real background work in the project.

## Decision

**Reminders.** `internal/worker` runs a ticker goroutine (interval
configurable, 60s default). Each tick selects tasks that are
unfinished, due within 24 hours (deadline = end of that day), and
never reminded, then emails the owner via plain stdlib SMTP
(MailHog-compatible, no dependency). A successful send stamps
`reminded_at`; failed sends stay unstamped and retry next tick — a
lost email is recoverable, a duplicate is worse. The worker depends on
a **narrow interface** (four methods), so both storage drivers satisfy
it implicitly and tests use a small fake.

**Live updates.** `internal/events` is an in-process pub/sub hub.
Task/category mutations publish a `refresh` event from the service
layer; `GET /api/v1/events` streams Server-Sent Events with a 15s
heartbeat; the dashboard's EventSource handler re-fetches its four
fragments with htmx.ajax. Publishing is **non-blocking** — a slow
subscriber is skipped, never allowed to stall a mutation.

Both jobs stop through the server's signal context: worker first
(bounded wait), then the HTTP drain, then storage close.

## Options considered

1. **cron + external queue (asynq/river)** — right at larger scale;
   heavy for one reminder pass and one broadcast.
2. **WebSocket** — bidirectional, but the UI only listens; SSE is
   simpler, auto-reconnects, and works over plain HTTP.
3. **Polling from the client** — simplest, but constant requests and
   visibly delayed updates.

## Consequences

- **Single instance:** the hub is in-process. Render free tier runs
  one instance, so this is fine today; horizontal scaling would need
  Redis pub/sub or Postgres LISTEN/NOTIFY — a documented seam, not a
  blocker.
- **Reminder timing granularity** is per-minute ticks against
  day-granularity deadlines — first reminder can arrive up to the
  interval late. Acceptable; second-precision reminders would need a
  queue.
- **No event payload** in SSE: clients re-fetch fragments, which keeps
  the wire simple and reuses the existing HTML endpoints.
