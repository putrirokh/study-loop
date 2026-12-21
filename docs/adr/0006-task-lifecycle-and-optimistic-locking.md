# ADR-0006: Task lifecycle state machine and optimistic locking

- Status: accepted
- Date: 2026-12-22
- Decides: how task status changes are governed, and how concurrent
  edits are handled

## Context

Any update could set any status: a completed task could silently reopen
or an archived one resurrect, and two tabs editing the same task would
last-writer-win without either knowing.

## Decision

**State machine.** Canonical statuses are `Todo`, `In Progress`,
`Completed`, `Archived`, with legal moves:

```
todo ──> in progress ──> completed ──> archived (terminal)
  ^          |    ^---------|            (only done tasks archive)
  └──────────┘   (restart clears completed_at)
```

- Free-form client input is normalized (`"done"`, `"IN_PROGRESS"`,
  empty → canonical form; unknown → 400).
- Illegal moves answer `409 Conflict` with the offending transition;
  keeping the same status is always allowed.
- `completed_at` is stamped when a task completes and cleared on
  restart — analytics (7/30-day completion rates) depend on it.

The rules live in `internal/domain` as pure functions
(`NormalizeStatus`, `CanTransition`) with unit tests; the handler only
orchestrates.

**Optimistic locking.** `Task.Version` increments on every update.
Clients may send the version they based their edit on; a mismatch
answers `409 Conflict` ("modified by someone else, reload and retry").
Omitting the version (0) skips the check — a deliberate compatibility
choice for simple clients. No retries are attempted server-side.

## Consequences

- Conflict detection depends on clients *sending* the version; the API
  documents the field, and the v0.5 UI will send it.
- `domain.ErrInvalidTransition` is the single sentinel handlers map to
  409, keeping storage details out of HTTP.
- Audit entries (activity log) capture every accepted mutation, so
  "who changed what" is answerable after the fact.
- Update preserves ownership: a client-supplied body can no longer
  wipe `user_id` (a latent bug this change fixed).
