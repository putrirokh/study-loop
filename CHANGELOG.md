# Changelog

All notable changes to StudyLoop are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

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
- Module renamed to `github.com/putrirokh/studyloop`; grader artifacts
  and assignment config removed; product README introduced.
- Duplicate registration returns `409 Conflict` (was `500`).
- Decisions recorded in [ADRs](docs/adr/): JWT session cookie (0001),
  bcrypt hashing (0002), session-scoped data access (0003).

[0.2.0]: https://github.com/putrirokh/web-assignment2-v2/releases/tag/v0.2.0
