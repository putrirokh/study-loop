# ADR-0003: session-scoped data access (partial)

- Status: accepted (scope intentionally partial)
- Date: 2026-12-21
- Decides: which resources are bound to the authenticated user in v0.2,
  and what is deferred

## Context

Tasks carry a `user_id`, but nothing enforced it: any logged-in user
could create tasks attributed to other users, read, update and delete
anyone's tasks, and `GET /user/tasks` returned *every* user's email,
name and tasks to anyone who could log in. The ownership data existed;
the enforcement did not.

## Decision (v0.2)

- `POST /task/add` takes the owner from the session (`middleware` sets
  `id` from the JWT); client-supplied `user_id` is ignored.
- `GET /task/get/:id`, `PUT /task/update/:id`, `DELETE /task/delete/:id`
  load the task and compare ownership with the session user. Other
  users' tasks answer `404 task not found` — not `403` — so the
  existence of another user's resource is not disclosed.
- `GET /user/tasks` is scoped to the session user through the whole
  stack (the storage layer now takes the user ID). This was the direct
  privacy leak: full name, email and task contents of every account.

## Deferred to v0.3 (with the test-suite rewrite)

- `GET /task/list` and `GET /task/category/:id` still return all users'
  tasks. The current e2e suite asserts global lists against fixtures
  deliberately spread across four users; changing those assertions is
  bundled with replacing the course-provided suite with our own, not
  scattered through a security commit.
- Categories are global; whether they become per-user is decided in
  v0.4 together with collaboration (ADR to follow).

## Consequences

- The e2e fixture for task 1 was moved to the test user so ownership
  checks are exercised by existing update/delete specs.
- Errors are translated at the service boundary
  (`service.ErrTaskNotFound`), keeping storage details out of handlers.
- Full scoping lands with per-user list filtering in v0.3; the handlers
  already extract the session user, so the change is a filter argument,
  not a redesign.
