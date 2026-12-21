# ADR-0007: The study planner algorithm

- Status: accepted
- Date: 2026-12-22
- Decides: how study time is distributed across the horizon

## Context

The product premise is helping students plan study time before
deadlines, but until v0.4 nothing scheduled anything. The planner must
be explainable, deterministic, and honest about what does not fit.

## Options considered

1. **Linear programming / constraint solver** — optimal but heavy, hard
   to explain, and overkill for per-day minute budgets.
2. **Calendar-honest greedy** — sort by urgency, fill days in order,
   respect deadlines and capacity, report overflow.
3. **Client-side scheduling** — pushes the hard part to the UI; the API
   should own its core domain logic.

## Decision

`internal/scheduler.Generate` is a pure function:

1. Order unfinished tasks by deadline (earliest first), higher priority
   as tiebreaker.
2. Walk days from the start date; each day offers `daily_minutes`
   capacity.
3. For each task in order: skip if fully planned, skip if today is past
   its deadline, otherwise allocate `min(remaining, capacity)` as one
   block.
4. Anything left after the horizon — or squeezed out by deadlines — is
   returned as `unplanned_task_ids`. Nothing is silently dropped.

Tasks carry `estimate_minutes` (default 60 when unset). Generation
**replaces** the user's previous plan in one storage transaction;
`GET /task/planner/blocks` returns the stored schedule.

## Consequences

- Deterministic: same tasks + clock produce the same plan, which makes
  it unit-testable (ordering, capacity, deadline clamping, zero
  capacity all covered).
- Greedy is not optimal — a far-future high-priority task can starve if
  urgent low-priority tasks eat early days. Acceptable at student
  scale; the unplanned report makes starvation visible rather than
  hidden.
- Blocks have no fixed day-times (a student decides when within the
  day); the v0.5 calendar view renders dates, not times.
- Completed/archived tasks are excluded from scheduling at the service
  layer, so finishing work shrinks the next plan naturally.
