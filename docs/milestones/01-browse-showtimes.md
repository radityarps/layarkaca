# Milestone 1: Browse a cinema day

A guest choosing what to watch needs one schedule for the date printed on the cinema calendar. Deliver one public read endpoint backed by seeded PostgreSQL data. The learning goal is to trace one request from HTTP through a parameterized SQL join and back, and explain which rows belong to the requested day.

## Proposed HTTP contract

`GET /showtimes?date=2026-12-05` requires no account. Accept exactly one real calendar date in `YYYY-MM-DD` format. Return `400` for a missing, repeated or invalid date; never silently fall back to today. On success return `200` with a JSON array (empty `[]` if nothing matches). Database failure is a server error, not an empty schedule.

Return one item per non-cancelled showtime, sorted by start instant then showtime ID. Include showtime ID, movie ID and title, auditorium name, and start and end timestamps with offsets. Two screenings of the same movie are two items. This is a schedule, not an assertion that tickets are still available.

## Date rule and acceptance examples

Use the configured cinema timezone, not the guest's timezone or database session timezone. Select starts at or after local midnight and strictly before the next local midnight. Compute the next calendar day rather than adding 24 hours. A screening crossing midnight belongs only to its start date.

Example fixture timezone: `Asia/Jakarta` (UTC+07:00), not a deployment decision. For December 5 the UTC start interval is `[2026-12-04 17:00Z, 2026-12-05 17:00Z)`.

| Seeded screening or request | Expected result for December 5 |
| --- | --- |
| Starts December 4 at 23:50 local, ends December 5 | Excluded |
| Starts exactly December 5 at 00:00 local | Included, even though its UTC date is December 4 |
| Same movie starts December 5 at 23:50 local and ends after midnight | Included as a separate item |
| Starts exactly December 6 at 00:00 local | Excluded |
| Cancelled screening on December 5 | Excluded |
| Valid date with no screenings; invalid date `2026-02-30` | `200` with `[]`; `400`, respectively |

## Build and verify

1. Verify the existing Go health test. Deliver the Dockerfile and Compose services specified by the [runtime decision](../adr/0003-docker-compose.md). Verify `/health` and the seeded public schedule from host Postman, then run integration checks against an isolated Compose database. Set up a repeatable migration for movies, auditoriums and showtimes, and a small development seed. Store screening instants with timezone-aware timestamps and link each screening to its movie and auditorium with foreign keys.
2. Exercise the HTTP handler anonymously against that database using the boundary fixtures above. Start with a failing example. Use handwritten SQL with bound interval endpoints; inspect which movie and auditorium each returned row actually refers to.
3. Wire the read through the existing HTTP adapter, an application use case, and a PostgreSQL adapter in the monolith. Keep the SQL out of the handler. Verify filtering, ordering, empty results and invalid input at the HTTP boundary; keep the health check green.
4. Document how to start from an empty database, migrate, seed, run the tests, and request the schedule. Done means another learner can reproduce the result and explain why filtering by UTC date alone loses the midnight screening.

No admin writes, authentication, frontend, seat maps, payments, pricing or booking concurrency in this slice. Those rules remain in the [PRD](../PRD.md).
