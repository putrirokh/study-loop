# Changelog

All notable changes to StudyLoop are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.2.0] - planned

### Changed
- Module renamed to `github.com/putrirokh/studyloop`; grader artifacts removed.

### Security (planned for this release)
- Passwords hashed with bcrypt (were stored in plaintext).
- Single JWT signing key and `user_id` claim shared by login and middleware.
- Session middleware returns `401` for JSON requests without a cookie.
- Task ownership enforced from the session; user task list scoped to the
  logged-in user.

### Added (planned for this release)
- Previously stubbed endpoints: task update/delete/list/list-by-category and
  category update/delete/list.
- Request validation (required fields, priority range, deadline format).
- Unit tests for the user service.
