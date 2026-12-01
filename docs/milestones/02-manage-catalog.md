# Milestone 2: Protect accounts and manage the schedule

## Outcome

A guest can become a customer. Staff can publish a schedule without selling tickets to two movies in the same room at the same time. Builds on the public schedule in [milestone 1](01-browse-showtimes.md).

## Account contract

- Register with email and password. Uniqueness uses trimmed, case-insensitive email; reject duplicate registration. Store an adaptive password hash, never the password. Never accept a role in a registration payload.
- Log in with valid credentials; return the same unauthorized response for an unknown account and an incorrect password. Issue an expiring, revocable opaque session, never credentials in a URL. Log out invalidates that session. For browser cookie transport require HttpOnly, Secure in production, SameSite and CSRF protection on state-changing requests.
- A repeatable bootstrap seeds the first admin using externally supplied credentials. Running it again must not reset a password or elevate an unrelated existing customer. Only a signed-in admin may promote a customer. Enforce roles on every privileged operation; no client-side role is authoritative.

## Catalog and schedule contract

- Admins can create, edit and delete movies with a nonempty title, description, poster URL, positive runtime and at least one genre. Do not fetch an arbitrary poster URL server-side. A movie may have multiple genres; different movies may share a genre.
- Create a showtime by selecting a movie, seeded auditorium and start instant. Derive the end from the current runtime and persist it. Reject an unknown or archived movie, unknown auditorium, past start, or conflict. Compare half-open intervals: a show ending exactly when another starts is allowed. Cancelled shows do not occupy the room.
- Admins may edit or remove unbooked future shows. A live hold or confirmed booking blocks edits/removal; explicit screening cancellation is a different action ([milestone 4](04-payments-and-cancellations.md)). Keep references needed for history. Reject movie removal while an active future screening remains. Otherwise archive linked movies, excluding them from future scheduling; deletion must not cascade through bookings.

## Acceptance checks

1. Anonymous admin writes fail as unauthenticated; signed-in customers fail as forbidden. An admin promotion succeeds; a forged signup role does not.
2. Two requests register equivalent emails concurrently: only one account exists. A logged-out or expired session no longer authorizes a write.
3. Race two overlapping show creations in one room on separate database connections: exactly one commits. Both may commit in different rooms. Adjacent shows in the same room both succeed.
4. Changing runtime does not move an existing screening. Editing a show cannot race a new hold and silently move the customer. A rejected edit leaves the public schedule unchanged.

Not included: password recovery, social login, or room-layout editing.
